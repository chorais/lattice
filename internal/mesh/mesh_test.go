package mesh

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/distregistry"
	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/trustfabric"
)

// F18-4 mesh-level test populations: MESH (PoC Mesh establishment), SYNC
// (synchronisation over the real loopback transport) and the mesh-level
// members of SEC4. The store-level populations REG4 and the remaining SYNC
// dispositions live in internal/distregistry; the distributed-authority
// populations AUTH4 and the failure populations FAIL4 live in
// authority_failure_test.go.
//
// Time posture of record mirrors the accepted F18-3 harness: the mesh
// transport evaluates at the process clock (ServeHTTP uses time.Now), so
// credentials, trust records and delegations are created with generous
// future expiries, and expiry is exercised by enrolling near-future expiries
// and advancing the real clock. No test-only clock hook, no test-only
// authentication bypass (SEC4-06).

func testNow() time.Time { return time.Now().UTC() }

// meshHarness wires the governance hooks of record for one test: a grants
// map filled by provisioning, a closed default registry policy (nodes a/b/c
// may publish service records only) and a permissive default resource policy
// that individual tests narrow.
type meshHarness struct {
	t      *testing.T
	grants map[string][]string
}

func newMeshHarness(t *testing.T) *meshHarness {
	return &meshHarness{t: t, grants: map[string][]string{}}
}

func (h *meshHarness) newNode(id string, mutate func(*NodeConfig)) *Node {
	t := h.t
	base := t.TempDir()
	cfg := NodeConfig{
		NodeID:       id,
		Environment:  EnvTest,
		BindAddress:  "127.0.0.1:0",
		IdentityRoot: filepath.Join(base, "identity"),
		TrustRoot:    filepath.Join(base, "trust"),
		RegistryRoot: filepath.Join(base, "registry"),
		AuditRoot:    filepath.Join(base, "audit"),
		GovernanceGrants: func(principalID string) []string {
			return h.grants[principalID]
		},
		RegistryPolicy: func(publisherNode, recordType string) bool {
			switch publisherNode {
			case "node-a", "node-b", "node-c":
				return recordType == distregistry.TypeService
			}
			return false
		},
		ResourcePolicy: func(peerPrincipalID, op, recordType string) bool {
			return true
		},
	}
	if mutate != nil {
		mutate(&cfg)
	}
	n, err := OpenNode(cfg)
	if err != nil {
		t.Fatalf("open node %s: %v", id, err)
	}
	if err := n.Start(); err != nil {
		t.Fatalf("start node %s: %v", id, err)
	}
	t.Cleanup(func() { _ = n.Stop() })
	return n
}

// provision creates the node's accountable owner, node service principal and
// credential, and records the node principal's governance grants.
func (h *meshHarness) provision(n *Node) string {
	t := h.t
	now := testNow()
	pid := "principal-" + n.NodeID()
	secret, err := n.ProvisionNodePrincipal("owner-"+n.NodeID(), pid, "mesh node principal of record",
		[]string{ScopeMeshExchange, ScopeMeshFetch}, now, now.Add(48*time.Hour))
	if err != nil {
		t.Fatalf("provision node principal on %s: %v", n.NodeID(), err)
	}
	h.grants[pid] = []string{ScopeMeshExchange, ScopeMeshFetch}
	return secret
}

// registerPeer creates the peer registration principal and credential in the
// HOST node's identity domain without enrolling the peer.
func (h *meshHarness) registerPeer(host *Node, peerNodeID string, scopes []string) (string, string) {
	t := h.t
	now := testNow()
	pid := "peer-of-" + peerNodeID
	if _, err := host.Identity.CreatePrincipal(identity.Principal{
		ID: pid, Kind: identity.KindService,
		OwnerID: "owner-" + host.NodeID(), Purpose: "mesh peer registration for " + peerNodeID,
	}); err != nil {
		t.Fatalf("register peer principal %s at %s: %v", pid, host.NodeID(), err)
	}
	cred, secret, err := host.Identity.CreateCredential(identity.CredentialOptions{
		PrincipalID: pid, Scopes: scopes, ExpiresAt: now.Add(48 * time.Hour), Now: now,
	})
	if err != nil {
		t.Fatalf("create peer credential at %s: %v", host.NodeID(), err)
	}
	h.grants[pid] = append([]string(nil), scopes...)
	return secret, cred.ID
}

// enrol performs explicit governed enrolment of peer at host and returns the
// peer registration credential secret and identifier in the host domain.
func (h *meshHarness) enrol(host, peer *Node, trustTTL time.Duration) (string, string) {
	t := h.t
	secret, credID := h.registerPeer(host, peer.NodeID(), []string{ScopeMeshExchange, ScopeMeshFetch})
	now := testNow()
	_, err := host.EnrolPeer("principal-"+host.NodeID(), PeerSpec{
		NodeID:       peer.NodeID(),
		PrincipalID:  "peer-of-" + peer.NodeID(),
		Endpoint:     peer.Endpoint(),
		TrustID:      "trust-" + host.NodeID() + "-" + peer.NodeID(),
		TrustExpires: now.Add(trustTTL),
	}, now)
	if err != nil {
		t.Fatalf("enrol %s at %s: %v", peer.NodeID(), host.NodeID(), err)
	}
	return secret, credID
}

func meshRecord(id, publisher string, revision int) distregistry.Record {
	now := testNow()
	return distregistry.Record{
		ID: id, PublisherNode: publisher, SubjectID: "svc-" + publisher,
		RecordType: distregistry.TypeService, Capabilities: []string{"cap:read"},
		PublishedAt: now, ExpiresAt: now.Add(24 * time.Hour),
		Revision: revision, TrustRef: "trust-" + publisher, State: distregistry.StateActive,
	}
}

func publishOn(t *testing.T, n *Node, secret string, rec distregistry.Record) distregistry.Record {
	t.Helper()
	got, err := n.PublishRecord("principal-"+n.NodeID(), secret, rec, testNow())
	if err != nil {
		t.Fatalf("publish %s on %s: %v", rec.ID, n.NodeID(), err)
	}
	return got
}

func pushRecords(t *testing.T, to *Node, secret, mode, delegationID string, recs ...distregistry.Record) ([]ExchangeOutcome, *Refusal, error) {
	t.Helper()
	c, err := NewClient(ClientConfig{Endpoint: "http://" + to.Endpoint(), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("client for %s: %v", to.NodeID(), err)
	}
	return c.Push(secret, mode, delegationID, recs)
}

func fetchRecords(t *testing.T, to *Node, secret, recordType, subjectID string) ([]distregistry.Record, *Refusal, error) {
	t.Helper()
	c, err := NewClient(ClientConfig{Endpoint: "http://" + to.Endpoint(), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("client for %s: %v", to.NodeID(), err)
	}
	return c.Fetch(secret, "", "", recordType, subjectID)
}

func mustRefusal(t *testing.T, ref *Refusal, disposition, detailPart string) {
	t.Helper()
	if ref == nil {
		t.Fatalf("expected a %s refusal, got success", disposition)
	}
	if ref.Status != "refused" || ref.Disposition != disposition {
		t.Fatalf("expected refusal disposition %s, got %+v", disposition, ref)
	}
	if detailPart != "" && !strings.Contains(ref.Detail, detailPart) {
		t.Fatalf("refusal detail %q does not mention %q", ref.Detail, detailPart)
	}
}

func mustET1(t *testing.T, err error, why string) {
	t.Helper()
	if err == nil || !store.IsET1(err) {
		t.Fatalf("%s: expected typed ET-1 refusal, got %v", why, err)
	}
}

func rawMeshRequest(t *testing.T, n *Node, method, path, secret string, body []byte) (int, meshEnvelope) {
	t.Helper()
	req, err := http.NewRequest(method, "http://"+n.Endpoint()+path, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("raw request construction: %v", err)
	}
	req.Header.Set(headerSecret, secret)
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		t.Fatalf("raw request to %s: %v", n.Endpoint(), err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxMeshBody))
	if err != nil {
		t.Fatalf("raw response read: %v", err)
	}
	var env meshEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("raw response is not a closed envelope: %v (%q)", err, string(raw))
	}
	return resp.StatusCode, env
}

func readAuditLines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read audit stream %s: %v", path, err)
	}
	var lines []string
	for _, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) != "" {
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		t.Fatalf("audit stream %s is empty", path)
	}
	return lines
}

// MESH-01 Three independently identified nodes enrol.
func TestMESH01ThreeIndependentlyIdentifiedNodesEnrol(t *testing.T) {
	h := newMeshHarness(t)
	a, b, c := h.newNode("node-a", nil), h.newNode("node-b", nil), h.newNode("node-c", nil)
	for _, n := range []*Node{a, b, c} {
		h.provision(n)
	}
	// Six pairwise enrolments over the real loopback endpoints.
	for _, pair := range [][2]*Node{{a, b}, {b, a}, {a, c}, {c, a}, {b, c}, {c, b}} {
		host, peer := pair[0], pair[1]
		h.enrol(host, peer, time.Hour)
	}
	for _, pair := range [][2]*Node{{a, b}, {a, c}, {b, c}} {
		host, peer := pair[0], pair[1]
		p, ok := host.Peer(peer.NodeID())
		if !ok || p.PrincipalID != "peer-of-"+peer.NodeID() {
			t.Fatalf("peer %s not enrolled at %s: %+v", peer.NodeID(), host.NodeID(), p)
		}
		if !strings.HasPrefix(host.Endpoint(), "127.0.0.1:") {
			t.Fatalf("node %s is not bound loopback-only: %s", host.NodeID(), host.Endpoint())
		}
	}
}

// MESH-02 Distinct node credentials verified: each node's credential is
// valid only in its own identity domain.
func TestMESH02DistinctNodeCredentialsVerified(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	secretA, secretB := h.provision(a), h.provision(b)
	if secretA == secretB {
		t.Fatalf("node credentials must be distinct per node")
	}
	// A's node credential is unknown in B's identity domain: refused.
	_, ref, err := pushRecords(t, b, secretA, "", "", meshRecord("mesh02-1", "node-a", 1))
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispUnauthenticated, "")
}

// MESH-03 Valid peer trust established through the F18-2 trust fabric.
func TestMESH03ValidPeerTrustEstablished(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	p, ok := b.Peer("node-a")
	if !ok {
		t.Fatalf("peer not enrolled")
	}
	rec, err := b.Trust.GetTrust(p.TrustRecordID)
	if err != nil {
		t.Fatalf("get trust: %v", err)
	}
	if rec.Status != trustfabric.TrustStatusActive || rec.Kind != PeerTrustKind ||
		rec.SubjectID != "peer-of-node-a" || rec.IssuerID != "principal-node-b" {
		t.Fatalf("unexpected trust record: %+v", rec)
	}
	if !rec.ExpiresAt.After(testNow()) {
		t.Fatalf("trust expiry must lie in the future: %+v", rec)
	}
	// Behavioural evidence: the trusted peer exchange succeeds.
	got := publishOn(t, a, nodeSecretA, meshRecord("mesh03-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, "", "", got)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("expected ADMITTED, got %+v", out)
	}
}

// MESH-04 Unknown/unenrolled peer refused: a valid credential in the host
// domain is not sufficient without explicit enrolment (TM4-17).
func TestMESH04UnenrolledPeerRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.registerPeer(b, "node-a", []string{ScopeMeshExchange, ScopeMeshFetch})
	rec := publishOn(t, a, nodeSecretA, meshRecord("mesh04-1", "node-a", 1))
	_, ref, err := pushRecords(t, b, secret, "", "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "not an enrolled peer")
}

// MESH-05 Revoked peer refused on every subsequent operation.
func TestMESH05RevokedPeerRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecret, meshRecord("mesh05-1", "node-a", 1))
	if err := b.RevokePeerTrust("node-a", "principal-node-b", testNow()); err != nil {
		t.Fatalf("revoke peer trust: %v", err)
	}
	_, ref, err := pushRecords(t, b, secret, "", "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "trust evaluation refused")
}

// MESH-06 Expired peer trust refused.
func TestMESH06ExpiredPeerTrustRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Second)
	rec := publishOn(t, a, nodeSecret, meshRecord("mesh06-1", "node-a", 1))
	time.Sleep(1500 * time.Millisecond)
	_, ref, err := pushRecords(t, b, secret, "", "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "trust evaluation refused")
}

// MESH-07 Node discovery succeeds under trust policy: discovery returns
// locally admitted records only.
func TestMESH07NodeDiscoveryUnderTrustPolicy(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	r1 := publishOn(t, a, nodeSecret, meshRecord("mesh07-1", "node-a", 1))
	r2 := meshRecord("mesh07-2", "node-a", 1)
	r2.SubjectID = "svc-other"
	r2 = publishOn(t, a, nodeSecret, r2)
	out, ref, err := pushRecords(t, b, secret, "", "", r1, r2)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	for _, o := range out {
		if o.Outcome != string(distregistry.IngestAdmitted) {
			t.Fatalf("expected ADMITTED, got %+v", o)
		}
	}
	recs, ref, err := fetchRecords(t, b, secret, distregistry.TypeService, "")
	if err != nil || ref != nil {
		t.Fatalf("fetch: %v %v", ref, err)
	}
	if len(recs) != 2 {
		t.Fatalf("expected 2 discovered records, got %d", len(recs))
	}
	recs, ref, err = fetchRecords(t, b, secret, distregistry.TypeService, "svc-other")
	if err != nil || ref != nil {
		t.Fatalf("fetch by subject: %v %v", ref, err)
	}
	if len(recs) != 1 || recs[0].ID != "mesh07-2" {
		t.Fatalf("subject filter failed: %+v", recs)
	}
}

// MESH-08 Real-boundary registry exchange succeeds: publication on the
// publishing node, synchronisation over the loopback transport with
// authentication headers, integrity verified at the receiving node.
func TestMESH08RealBoundaryRegistryExchangeSucceeds(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	got := publishOn(t, a, nodeSecret, meshRecord("mesh08-1", "node-a", 1))
	if got.Digest == "" {
		t.Fatalf("published record must carry a computed digest")
	}
	out, ref, err := pushRecords(t, b, secret, "", "", got)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("expected ADMITTED, got %+v", out)
	}
	stored, err := b.Registry.Get("mesh08-1")
	if err != nil {
		t.Fatalf("get at receiver: %v", err)
	}
	if !stored.VerifyDigest() || stored.PublisherNode != "node-a" || stored.SubjectID != "svc-node-a" {
		t.Fatalf("receiver record lost provenance or integrity: %+v", stored)
	}
}

// MESH-09 Node withdrawal removes active discoverability.
func TestMESH09NodeWithdrawalRemovesDiscoverability(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecret, meshRecord("mesh09-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, "", "", rec)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("push: %v %v %v", out, ref, err)
	}
	if err := b.WithdrawPeer("node-a", "principal-node-b", testNow()); err != nil {
		t.Fatalf("withdraw peer: %v", err)
	}
	if _, ok := b.Peer("node-a"); ok {
		t.Fatalf("withdrawn peer must not remain enrolled")
	}
	_, ref, err = pushRecords(t, b, secret, "", "", rec)
	if err != nil {
		t.Fatalf("push after withdrawal: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "not an enrolled peer")
	res := b.Registry.Resolve("mesh09-1", testNow())
	if res.State != distregistry.ResolutionUntrusted {
		t.Fatalf("record of a withdrawn publisher must resolve UNTRUSTED, got %s", res.State)
	}
	discovered, err := b.Registry.Discover(distregistry.TypeService, "", testNow())
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if len(discovered) != 0 {
		t.Fatalf("withdrawn publisher's records must not remain discoverable: %+v", discovered)
	}
}

// MESH-10 No public-network exposure occurs: non-loopback binds, endpoints
// and clients are refused by construction.
func TestMESH10NoPublicNetworkExposure(t *testing.T) {
	h := newMeshHarness(t)
	_, err := OpenNode(NodeConfig{NodeID: "node-x", Environment: EnvTest, BindAddress: "0.0.0.0:9099"})
	mustET1(t, err, "non-loopback bind")
	_, err = NewClient(ClientConfig{Endpoint: "https://127.0.0.1:9099", Timeout: time.Second})
	mustET1(t, err, "https endpoint")
	_, err = NewClient(ClientConfig{Endpoint: "http://203.0.113.5:8080", Timeout: time.Second})
	mustET1(t, err, "external endpoint")
	_, err = NewClient(ClientConfig{Endpoint: "http://127.0.0.1:9099", Timeout: 0})
	mustET1(t, err, "undeclared timeout")

	// A started node binds loopback only, and peer enrolment refuses
	// non-loopback peer endpoints.
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	h.provision(a)
	h.provision(b)
	if !strings.HasPrefix(b.Endpoint(), "127.0.0.1:") {
		t.Fatalf("node endpoint is not loopback: %s", b.Endpoint())
	}
	secret, _ := h.registerPeer(b, "node-a", []string{ScopeMeshExchange, ScopeMeshFetch})
	_ = secret
	now := testNow()
	_, err = b.EnrolPeer("principal-node-b", PeerSpec{
		NodeID: "node-a", PrincipalID: "peer-of-node-a",
		Endpoint: "10.0.0.9:7000", TrustID: "trust-external",
		TrustExpires: now.Add(time.Hour),
	}, now)
	mustET1(t, err, "non-loopback peer endpoint")
}

// SYNC-01 Authenticated peer synchronisation succeeds.
func TestSYNC01AuthenticatedPeerSynchronisationSucceeds(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	r1 := publishOn(t, a, nodeSecret, meshRecord("sync01-1", "node-a", 1))
	r2 := publishOn(t, a, nodeSecret, meshRecord("sync01-2", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, "", "", r1, r2)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	if len(out) != 2 || out[0].Outcome != string(distregistry.IngestAdmitted) ||
		out[1].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("expected both records ADMITTED, got %+v", out)
	}
	if _, err := b.Registry.Get("sync01-1"); err != nil {
		t.Fatalf("record 1 not present at receiver: %v", err)
	}
	if _, err := b.Registry.Get("sync01-2"); err != nil {
		t.Fatalf("record 2 not present at receiver: %v", err)
	}
}

// SYNC-02 Unauthenticated peer refused: an empty credential is a uniform
// authentication-stage refusal.
func TestSYNC02UnauthenticatedPeerRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	h.provision(a)
	h.provision(b)
	h.enrol(b, a, time.Hour)
	_, ref, err := pushRecords(t, b, "", "", "", meshRecord("sync02-1", "node-a", 1))
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispUnauthenticated, "")
}

// SYNC-03 Invalid update integrity refused: a record whose declared digest
// does not verify is never admitted.
func TestSYNC03InvalidIntegrityRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	got := publishOn(t, a, nodeSecret, meshRecord("sync03-1", "node-a", 1))
	bad := got
	bad.Digest = strings.Repeat("0", 64)
	out, ref, err := pushRecords(t, b, secret, "", "", bad)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestRefused) {
		t.Fatalf("expected REFUSED, got %+v", out)
	}
	if res := b.Registry.Resolve("sync03-1", testNow()); res.State != distregistry.ResolutionUnknown {
		t.Fatalf("refused record must not be present, got %s", res.State)
	}
}

// SYNC-04 Duplicate update idempotent.
func TestSYNC04DuplicateUpdateIdempotent(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecret, meshRecord("sync04-1", "node-a", 1))
	for i, want := range []distregistry.IngestOutcome{distregistry.IngestAdmitted, distregistry.IngestDuplicate} {
		out, ref, err := pushRecords(t, b, secret, "", "", rec)
		if err != nil || ref != nil {
			t.Fatalf("push %d: %v %v", i, ref, err)
		}
		if out[0].Outcome != string(want) {
			t.Fatalf("push %d: expected %s, got %+v", i, want, out)
		}
	}
	stored, err := b.Registry.Get("sync04-1")
	if err != nil || stored.Revision != 1 {
		t.Fatalf("duplicate must not change the accepted record: %+v %v", stored, err)
	}
}

// SYNC-05 Stale revision rejected: anti-rollback holds over the transport.
func TestSYNC05StaleRevisionRejected(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rev1 := publishOn(t, a, nodeSecret, meshRecord("sync05-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, "", "", rev1)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("rev1 push: %v %v %v", out, ref, err)
	}
	rev2 := publishOn(t, a, nodeSecret, meshRecord("sync05-1", "node-a", 2))
	out, ref, err = pushRecords(t, b, secret, "", "", rev2)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("rev2 push: %v %v %v", out, ref, err)
	}
	out, ref, err = pushRecords(t, b, secret, "", "", rev1)
	if err != nil || ref != nil {
		t.Fatalf("stale push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestStale) {
		t.Fatalf("expected STALE, got %+v", out)
	}
	if stored, gerr := b.Registry.Get("sync05-1"); gerr != nil || stored.Revision != 2 {
		t.Fatalf("stale revision must not replace rev2: %+v %v", stored, gerr)
	}
}

// SYNC-06 Conflicting revisions detected: equal revision, different body.
func TestSYNC06ConflictingRevisionsDetected(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rev1 := publishOn(t, a, nodeSecret, meshRecord("sync06-1", "node-a", 1))
	rev2 := publishOn(t, a, nodeSecret, meshRecord("sync06-1", "node-a", 2))
	out, ref, err := pushRecords(t, b, secret, "", "", rev1, rev2)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	clash := meshRecord("sync06-1", "node-a", 2)
	clash.Capabilities = []string{"cap:write"}
	clash.Digest = clash.ComputeDigest()
	out, ref, err = pushRecords(t, b, secret, "", "", clash)
	if err != nil || ref != nil {
		t.Fatalf("clash push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestConflict) {
		t.Fatalf("expected CONFLICT, got %+v", out)
	}
}

// SYNC-07 Unresolved conflict excluded from active resolution everywhere:
// discovery skips quarantined records.
func TestSYNC07ConflictExcludedFromActiveResolution(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	other := publishOn(t, a, nodeSecret, meshRecord("sync07-other", "node-a", 1))
	original := publishOn(t, a, nodeSecret, meshRecord("sync07-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, "", "", original, other)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	clash := meshRecord("sync07-1", "node-a", 1)
	clash.SubjectID = "svc-elsewhere"
	clash.Digest = clash.ComputeDigest()
	out, ref, err = pushRecords(t, b, secret, "", "", clash)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestConflict) {
		t.Fatalf("clash push: %+v %v %v", out, ref, err)
	}
	res := b.Registry.Resolve("sync07-1", testNow())
	if res.State != distregistry.ResolutionConflicting {
		t.Fatalf("conflicted record must resolve CONFLICTING, got %s", res.State)
	}
	discovered, derr := b.Registry.Discover(distregistry.TypeService, "", testNow())
	if derr != nil {
		t.Fatalf("discover: %v", derr)
	}
	for _, r := range discovered {
		if r.ID == "sync07-1" {
			t.Fatalf("quarantined record must be excluded from discovery: %+v", r)
		}
	}
	if len(discovered) != 1 || discovered[0].ID != "sync07-other" {
		t.Fatalf("unrelated records must remain discoverable: %+v", discovered)
	}
}

// SYNC-08 Revocation propagates: a revoked revision admitted by a peer
// removes the record from active resolution.
func TestSYNC08RevocationPropagates(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecret, meshRecord("sync08-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, "", "", rec)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("push: %v %v %v", out, ref, err)
	}
	revoked, rerr := a.Registry.Revoke(distregistry.LifecycleOptions{
		ID: "sync08-1", Actor: "principal-node-a", Now: testNow(),
	})
	if rerr != nil {
		t.Fatalf("revoke at publisher: %v", rerr)
	}
	if revoked.State != distregistry.StateRevoked || !revoked.VerifyDigest() {
		t.Fatalf("lifecycle act must recompute integrity: %+v", revoked)
	}
	out, ref, err = pushRecords(t, b, secret, "", "", revoked)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("revocation push: %v %v %v", out, ref, err)
	}
	if res := b.Registry.Resolve("sync08-1", testNow()); res.State != distregistry.ResolutionRevoked {
		t.Fatalf("revocation must propagate, got %s", res.State)
	}
	discovered, derr := b.Registry.Discover(distregistry.TypeService, "", testNow())
	if derr != nil {
		t.Fatalf("discover: %v", derr)
	}
	for _, r := range discovered {
		if r.ID == "sync08-1" {
			t.Fatalf("revoked record must not remain discoverable: %+v", r)
		}
	}
}

// SYNC-09 Old revision cannot resurrect revoked record: terminal revocation
// stands against active republication (TM4-04).
func TestSYNC09RevokedRecordNotResurrected(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecret, meshRecord("sync09-1", "node-a", 1))
	if out, ref, err := pushRecords(t, b, secret, "", "", rec); err != nil || ref != nil ||
		out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("push: %v %v %v", out, ref, err)
	}
	// Terminal local revocation at the receiving node.
	if _, err := b.Registry.Revoke(distregistry.LifecycleOptions{
		ID: "sync09-1", Actor: "principal-node-b", Now: testNow(),
	}); err != nil {
		t.Fatalf("local revoke: %v", err)
	}
	rePub := publishOn(t, a, nodeSecret, meshRecord("sync09-1", "node-a", 2))
	out, ref, err := pushRecords(t, b, secret, "", "", rePub)
	if err != nil || ref != nil {
		t.Fatalf("resurrection push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestTerminalRevoked) {
		t.Fatalf("expected TERMINAL-REVOKED, got %+v", out)
	}
	if res := b.Registry.Resolve("sync09-1", testNow()); res.State != distregistry.ResolutionRevoked {
		t.Fatalf("terminal revocation must stand, got %s", res.State)
	}
}

// SYNC-10 Interrupted synchronisation recovers safely: per-record
// dispositions are independent and local state stays consistent.
func TestSYNC10InterruptedSynchronisationRecoversSafely(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	g1 := publishOn(t, a, nodeSecret, meshRecord("sync10-1", "node-a", 1))
	g2 := publishOn(t, a, nodeSecret, meshRecord("sync10-2", "node-a", 1))
	bad := g1
	bad.ID = "sync10-bad"
	bad.Digest = strings.Repeat("f", 64)
	out, ref, err := pushRecords(t, b, secret, "", "", g1, bad, g2)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	want := []distregistry.IngestOutcome{
		distregistry.IngestAdmitted, distregistry.IngestRefused, distregistry.IngestAdmitted,
	}
	for i, w := range want {
		if out[i].Outcome != string(w) {
			t.Fatalf("record %d: expected %s, got %+v", i, w, out[i])
		}
	}
	if _, gerr := b.Registry.Get("sync10-1"); gerr != nil {
		t.Fatalf("good record 1 missing after interrupted batch: %v", gerr)
	}
	if _, gerr := b.Registry.Get("sync10-2"); gerr != nil {
		t.Fatalf("good record 2 missing after interrupted batch: %v", gerr)
	}
	if res := b.Registry.Resolve("sync10-bad", testNow()); res.State != distregistry.ResolutionUnknown {
		t.Fatalf("refused record must be absent, got %s", res.State)
	}
}

// SEC4-01 Registry, mesh audit and replay surfaces exclude secrets.
func TestSEC01AuditSurfacesExcludeSecrets(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecret, meshRecord("sec01-1", "node-a", 1))
	if _, ref, err := pushRecords(t, b, peerSecret, "", "", rec); err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	for _, surface := range []string{b.AuditPath(), b.RegistryAuditPath()} {
		for _, line := range readAuditLines(t, surface) {
			if strings.Contains(line, nodeSecret) || strings.Contains(line, peerSecret) {
				t.Fatalf("audit surface %s carries credential material: %s", surface, line)
			}
		}
	}
}

// SEC4-02 Trust and credential revocation fail closed at the mesh boundary.
func TestSEC02RevocationFailsClosed(t *testing.T) {
	h := newMeshHarness(t)
	a, b, c := h.newNode("node-a", nil), h.newNode("node-b", nil), h.newNode("node-c", nil)
	nodeSecretA, nodeSecretC := h.provision(a), h.provision(c)
	h.provision(b)
	secretA, credA := h.enrol(b, a, time.Hour)
	secretC, _ := h.enrol(b, c, time.Hour)
	recA := publishOn(t, a, nodeSecretA, meshRecord("sec02-a", "node-a", 1))
	recC := publishOn(t, c, nodeSecretC, meshRecord("sec02-c", "node-c", 1))
	// Credential revocation: authentication fails closed (401).
	if err := b.Identity.RevokeCredential(credA, "principal-node-b", testNow()); err != nil {
		t.Fatalf("revoke credential: %v", err)
	}
	_, ref, err := pushRecords(t, b, secretA, "", "", recA)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispUnauthenticated, "")
	// Trust revocation: authorisation fails closed (403).
	if err := b.RevokePeerTrust("node-c", "principal-node-b", testNow()); err != nil {
		t.Fatalf("revoke peer trust: %v", err)
	}
	_, ref, err = pushRecords(t, b, secretC, "", "", recC)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "trust evaluation refused")
}

// SEC4-03 Cross-node identity spoofing refused: provenance relaying is
// refused and a claimed publisher that does not match the credential owner
// is refused (TM4-05, TM4-06).
func TestSEC03CrossNodeIdentitySpoofingRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecret := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	// Provenance relaying: node-a presents a record published by node-c.
	forged := meshRecord("sec03-1", "node-c", 1)
	forged.Digest = forged.ComputeDigest()
	out, ref, err := pushRecords(t, b, secret, "", "", forged)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	if out[0].Outcome != outcomeProvenanceRefused {
		t.Fatalf("expected REFUSED-PROVENANCE, got %+v", out)
	}
	if res := b.Registry.Resolve("sec03-1", testNow()); res.State != distregistry.ResolutionUnknown {
		t.Fatalf("relayed record must not be admitted, got %s", res.State)
	}
	// A claimed publisher that does not match the credential owner.
	_, perr := a.PublishRecord("peer-of-node-b", nodeSecret, meshRecord("sec03-2", "node-a", 1), testNow())
	mustET1(t, perr, "mismatched publication principal")
}

// SEC4-04 Malformed peer messages fail safely behind closed envelopes.
func TestSEC04MalformedPeerMessagesFailSafely(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)

	code, env := rawMeshRequest(t, b, http.MethodPost, meshExchangePath, secret, []byte(`{"records":[`))
	if code != http.StatusBadRequest || env.Disposition != dispBadRequest {
		t.Fatalf("bad JSON: %d %+v", code, env)
	}
	code, env = rawMeshRequest(t, b, http.MethodPost, meshExchangePath, secret, []byte(`{"records":[],"surprise":1}`))
	if code != http.StatusBadRequest || env.Disposition != dispBadRequest {
		t.Fatalf("unknown field: %d %+v", code, env)
	}
	code, env = rawMeshRequest(t, b, http.MethodPost, meshExchangePath, secret, []byte(`{"records":[]}`))
	if code != http.StatusBadRequest || env.Disposition != dispBadRequest {
		t.Fatalf("empty records: %d %+v", code, env)
	}
	code, env = rawMeshRequest(t, b, http.MethodGet, meshExchangePath, secret, nil)
	if code != http.StatusMethodNotAllowed || env.Disposition != dispMethodNotAllowed {
		t.Fatalf("wrong method: %d %+v", code, env)
	}
	code, env = rawMeshRequest(t, b, http.MethodGet, "/v1/mesh/nope", secret, nil)
	if code != http.StatusNotFound || env.Disposition != dispUnknownEndpoint {
		t.Fatalf("unknown endpoint: %d %+v", code, env)
	}
}

// SEC4-05 Resource limits prevent unbounded exchange: bounded body size and
// bounded record count.
func TestSEC05ResourceLimitsBoundedExchange(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)

	code, env := rawMeshRequest(t, b, http.MethodPost, meshExchangePath, secret, bytes.Repeat([]byte("a"), maxMeshBody+1))
	if code != http.StatusBadRequest || env.Disposition != dispBadRequest {
		t.Fatalf("oversize body: %d %+v", code, env)
	}
	recs := make([]distregistry.Record, maxExchangeRecords+1)
	for i := range recs {
		r := meshRecord("sec05-"+strconv.Itoa(i), "node-a", 1)
		r.Digest = r.ComputeDigest()
		recs[i] = r
	}
	body, err := json.Marshal(exchangeRequest{Records: recs})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	code, env = rawMeshRequest(t, b, http.MethodPost, meshExchangePath, secret, body)
	if code != http.StatusBadRequest || env.Disposition != dispBadRequest {
		t.Fatalf("too many records: %d %+v", code, env)
	}
}

// SEC4-06 No test-only security bypass: production environments, nil
// governance hooks and nil resource policy fail closed.
func TestSEC06NoTestOnlySecurityBypass(t *testing.T) {
	h := newMeshHarness(t)
	// Production environment refused fail closed.
	_, err := OpenNode(NodeConfig{NodeID: "node-x", Environment: Environment("production"),
		BindAddress: "127.0.0.1:0"})
	mustET1(t, err, "production environment")

	// A node whose governance hook grants nothing refuses every operation.
	g, a := h.newNode("node-g", func(c *NodeConfig) { c.GovernanceGrants = nil }),
		h.newNode("node-a", nil)
	nodeSecretA := h.provision(a)
	h.provision(g)
	secret, _ := h.enrol(g, a, time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("sec06-1", "node-a", 1))
	_, ref, err := pushRecords(t, g, secret, "", "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "")

	// A node with no resource policy permits nothing: per-record refusal.
	r, c := h.newNode("node-r", func(cfg *NodeConfig) { cfg.ResourcePolicy = nil }),
		h.newNode("node-c", nil)
	nodeSecretC := h.provision(c)
	h.provision(r)
	secretC, _ := h.enrol(r, c, time.Hour)
	recC := publishOn(t, c, nodeSecretC, meshRecord("sec06-2", "node-c", 1))
	out, ref, err := pushRecords(t, r, secretC, "", "", recC)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	if out[0].Outcome != outcomePolicyRefused {
		t.Fatalf("expected REFUSED-POLICY, got %+v", out)
	}
}
