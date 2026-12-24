package f18integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/distregistry"
	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/mesh"
	"github.com/chorais/lattice/internal/profile"
	"github.com/chorais/lattice/internal/service"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/trustfabric"
)

// F18-5 Integrated Acceptance harness — AUTHORITY-ECOS-F-18-F18-5-FINAL-
// IMPLEMENTATION-RELEASE-01 (ISSUED / BINDING / OPERATIVE) and the four
// recorded instruments it issued. This package contains ONLY F18-5 test
// infrastructure: the accepted F18-1 through F18-4 product implementations
// (internal/identity, internal/trustfabric, internal/service,
// internal/distregistry, internal/mesh) are consumed through their real
// exported boundaries and are never modified by this milestone. An
// integrated execution that exposes a predecessor defect is a
// material-conflict STOP (commission §19), not a product edit.
//
// The harness composes the accepted foundations for the integrated
// populations IA5, E2E5, RI5, MR5, PS5, RISK5 and RREG:
//
//	profile (CLI/CI-1) → service (F18-3) → trust/delegation (F18-2) →
//	registry and Mesh (F18-4) → receiving-node governance (WS-B-3) →
//	attribution.
//
// Time posture of record mirrors the accepted F18-3/F18-4 harnesses: the
// service and mesh transports evaluate at the process clock, so
// credentials, trust records, delegations and node-principal credentials
// are created with generous future expiries; expiry is exercised by
// enrolling near-future expiries and advancing the real clock. No
// test-only clock hook and no test-only authentication bypass exist
// anywhere in this package (TM5 no-bypass posture).

func testNow() time.Time { return time.Now().UTC() }

// intgHarness wires the governance hooks of record for one integrated
// test: a grants map shared by every service and mesh node created
// through the harness (filled by provisioning and narrowed per test),
// a closed default registry policy (nodes a/b/c may publish service
// records only) and a permissive default resource policy that
// individual tests narrow.
type intgHarness struct {
	t      *testing.T
	grants map[string][]string
}

func newHarness(t *testing.T) *intgHarness {
	return &intgHarness{t: t, grants: map[string][]string{}}
}

// newNode opens and starts one F18-4 mesh node over isolated identity,
// trust, registry and audit roots, with governance and policy hooks
// bound to the harness state so per-test narrowing stays dynamic.
func (h *intgHarness) newNode(id string, mutate func(*mesh.NodeConfig)) *mesh.Node {
	t := h.t
	base := t.TempDir()
	cfg := mesh.NodeConfig{
		NodeID:       id,
		Environment:  mesh.EnvTest,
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
	n, err := mesh.OpenNode(cfg)
	if err != nil {
		t.Fatalf("open node %s: %v", id, err)
	}
	if err := n.Start(); err != nil {
		t.Fatalf("start node %s: %v", id, err)
	}
	t.Cleanup(func() { _ = n.Stop() })
	return n
}

// provision creates the node's accountable owner, node service principal
// and credential, and records the node principal's governance grants.
func (h *intgHarness) provision(n *mesh.Node) string {
	t := h.t
	now := testNow()
	pid := "principal-" + n.NodeID()
	secret, err := n.ProvisionNodePrincipal("owner-"+n.NodeID(), pid, "mesh node principal of record",
		[]string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch}, now, now.Add(48*time.Hour))
	if err != nil {
		t.Fatalf("provision node principal on %s: %v", n.NodeID(), err)
	}
	h.grants[pid] = []string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch}
	return secret
}

// registerPeer creates the peer registration principal and credential in
// the HOST node's identity domain without enrolling the peer.
func (h *intgHarness) registerPeer(host *mesh.Node, peerNodeID string, scopes []string) (string, string) {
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

// enrol performs explicit governed enrolment of peer at host and returns
// the peer registration credential secret and identifier in the host
// domain.
func (h *intgHarness) enrol(host, peer *mesh.Node, trustTTL time.Duration) (string, string) {
	t := h.t
	secret, credID := h.registerPeer(host, peer.NodeID(), []string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch})
	now := testNow()
	_, err := host.EnrolPeer("principal-"+host.NodeID(), mesh.PeerSpec{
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

// meshRecord builds an active service record of the shape used
// throughout the F18-4 populations.
func meshRecord(id, publisher string, revision int) distregistry.Record {
	now := testNow()
	return distregistry.Record{
		ID: id, PublisherNode: publisher, SubjectID: "svc-" + publisher,
		RecordType: distregistry.TypeService, Capabilities: []string{"cap:read"},
		PublishedAt: now, ExpiresAt: now.Add(24 * time.Hour),
		Revision: revision, TrustRef: "trust-" + publisher, State: distregistry.StateActive,
	}
}

func publishOn(t *testing.T, n *mesh.Node, secret string, rec distregistry.Record) distregistry.Record {
	t.Helper()
	got, err := n.PublishRecord("principal-"+n.NodeID(), secret, rec, testNow())
	if err != nil {
		t.Fatalf("publish %s on %s: %v", rec.ID, n.NodeID(), err)
	}
	return got
}

func pushRecords(t *testing.T, to *mesh.Node, secret, mode, delegationID string, recs ...distregistry.Record) ([]mesh.ExchangeOutcome, *mesh.Refusal, error) {
	t.Helper()
	c, err := mesh.NewClient(mesh.ClientConfig{Endpoint: "http://" + to.Endpoint(), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("client for %s: %v", to.NodeID(), err)
	}
	return c.Push(secret, mode, delegationID, recs)
}

func fetchRecords(t *testing.T, to *mesh.Node, secret, recordType, subjectID string) ([]distregistry.Record, *mesh.Refusal, error) {
	t.Helper()
	c, err := mesh.NewClient(mesh.ClientConfig{Endpoint: "http://" + to.Endpoint(), Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("client for %s: %v", to.NodeID(), err)
	}
	return c.Fetch(secret, "", "", recordType, subjectID)
}

// mustMeshRefusal asserts a typed mesh refusal of the expected closed
// disposition.
func mustMeshRefusal(t *testing.T, ref *mesh.Refusal, disposition, detailPart string) {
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

// mustET1 asserts a typed ET-1 refusal from a store-level operation.
func mustET1(t *testing.T, err error, why string) {
	t.Helper()
	if err == nil || !store.IsET1(err) {
		t.Fatalf("%s: expected typed ET-1 refusal, got %v", why, err)
	}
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

// svcFixture is one running F18-3 service foundation over real identity,
// trust and audit record domains. The service grants hook reads the
// harness grants map so per-test narrowing stays dynamic.
type svcFixture struct {
	svc      *service.Service
	is       *identity.IdentityStore
	ts       *trustfabric.TrustStore
	endpoint string
	auditDir string
}

// newService starts one service on 127.0.0.1:0 over fresh identity,
// trust and audit roots through the real HTTP listener. Identity and
// trust roots are always separate record domains (storage-separation
// posture). mutate may override any declared field (e.g. to wire the
// profile identity store or set ProfileIntegration); the governance
// hook defaults to the harness grants map.
func (h *intgHarness) newService(mutate func(*service.Config)) *svcFixture {
	t := h.t
	base := t.TempDir()
	identityDir := filepath.Join(base, "identity")
	trustDir := filepath.Join(base, "trust")
	auditDir := filepath.Join(base, "audit")
	is, err := identity.OpenIdentityStore(identityDir)
	if err != nil {
		t.Fatalf("open identity store: %v", err)
	}
	ts, err := trustfabric.OpenTrustStore(trustDir)
	if err != nil {
		t.Fatalf("open trust store: %v", err)
	}
	cfg := service.Config{
		Environment:   service.EnvTest,
		BindAddress:   "127.0.0.1:0",
		IdentityStore: is,
		TrustStore:    ts,
		GovernanceGrants: func(principalID string) []string {
			return h.grants[principalID]
		},
		AuditRoot: auditDir,
	}
	if mutate != nil {
		mutate(&cfg)
	}
	svc, err := service.New(cfg)
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	ln, err := net.Listen("tcp", svc.BindAddress())
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := &http.Server{Handler: svc.Handler()}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	return &svcFixture{
		svc:      svc,
		is:       is,
		ts:       ts,
		endpoint: "http://" + ln.Addr().String() + service.PathAttribution,
		auditDir: auditDir,
	}
}

func (h *intgHarness) mkPrincipal(f *svcFixture, id, kind, owner string) {
	t := h.t
	p := identity.Principal{ID: id, Kind: kind, Status: identity.StatusActive}
	if kind == identity.KindService {
		p.OwnerID = owner
		p.Purpose = "F18-5 integrated test principal"
	}
	if _, err := f.is.CreatePrincipal(p); err != nil {
		t.Fatalf("create principal %s: %v", id, err)
	}
}

// mkCredential mints a credential and returns the reveal-once secret.
func (h *intgHarness) mkCredential(f *svcFixture, principalID string, scopes []string, expiresIn time.Duration) (identity.CredentialRecord, string) {
	t := h.t
	now := testNow()
	c, secret, err := f.is.CreateCredential(identity.CredentialOptions{
		PrincipalID: principalID,
		Scopes:      scopes,
		ExpiresAt:   now.Add(expiresIn),
		Now:         now,
	})
	if err != nil {
		t.Fatalf("create credential for %s: %v", principalID, err)
	}
	return c, secret
}

func (h *intgHarness) mkUser(f *svcFixture, id string, scopes []string) (identity.CredentialRecord, string) {
	h.mkPrincipal(f, id, identity.KindUser, "")
	return h.mkCredential(f, id, scopes, 48*time.Hour)
}

func (h *intgHarness) mkService(f *svcFixture, id, ownerID string, scopes []string) (identity.CredentialRecord, string) {
	h.mkPrincipal(f, id, identity.KindService, ownerID)
	return h.mkCredential(f, id, scopes, 48*time.Hour)
}

func (h *intgHarness) mkDelegation(f *svcFixture, id, delegatorID, actingID string, capabilities []string, expiresIn time.Duration) trustfabric.DelegationRecord {
	t := h.t
	now := testNow()
	d, err := f.ts.IssueDelegation(f.is, trustfabric.DelegationOptions{
		ID:           id,
		DelegatorID:  delegatorID,
		ActingID:     actingID,
		Capabilities: capabilities,
		IssuedBy:     delegatorID,
		IssuedAt:     now,
		ExpiresAt:    now.Add(expiresIn),
	})
	if err != nil {
		t.Fatalf("issue delegation %s: %v", id, err)
	}
	return d
}

// callService executes one real authenticated call against the running
// service boundary. mode and delegationID follow the closed service
// client contract; empty delegationID means as-service.
func callService(t *testing.T, f *svcFixture, secret, mode, delegationID string) (*service.Attribution, *service.Refusal, error) {
	t.Helper()
	c, err := service.NewClient(service.ClientConfig{Endpoint: f.endpoint, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("service client: %v", err)
	}
	return c.Call(service.CallOptions{Secret: secret, Mode: mode, DelegationID: delegationID})
}

// mustSvcRefusal asserts a typed service-boundary refusal of the
// expected closed disposition at the expected HTTP stage.
func mustSvcRefusal(t *testing.T, ref *service.Refusal, httpStatus int, disposition string) {
	t.Helper()
	if ref == nil {
		t.Fatalf("expected a %s refusal at http %d, got success", disposition, httpStatus)
	}
	if ref.Status != "refused" || ref.Disposition != disposition {
		t.Fatalf("expected refusal disposition %s, got %+v", disposition, ref)
	}
	if ref.HTTPStatus != httpStatus {
		t.Fatalf("expected http %d, got %d", httpStatus, ref.HTTPStatus)
	}
}

// newProfile creates an isolated CLI/CI-1 profile through the real
// profile foundation: a fresh LATTICE_HOME override, a validated profile
// root and a created, resolved profile. It returns the root (for wiring
// the profile's own identity store into a service) and the profile
// secret of record. The secret is never printed or logged.
func newProfile(t *testing.T, name string) (profile.Root, string) {
	t.Helper()
	t.Setenv(profile.EnvHome, t.TempDir())
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root, err := profile.ResolveRoot(cwd)
	if err != nil {
		t.Fatalf("resolve profile root: %v", err)
	}
	if _, err := root.Create(name, profile.CreateOptions{
		Environment: profile.DefaultEnvironment,
		ExpiresIn:   time.Hour,
		Now:         testNow(),
	}); err != nil {
		t.Fatalf("create profile %s: %v", name, err)
	}
	_, secret, err := root.ResolveSecret(name)
	if err != nil {
		t.Fatalf("resolve profile secret %s: %v", name, err)
	}
	return root, secret
}

// profileIdentityStore opens the profile's own identity store so a
// service can be wired to authenticate the profile principal through the
// identical F18-1 boundary the profile resolution used.
func profileIdentityStore(t *testing.T, root profile.Root, name string) *identity.IdentityStore {
	t.Helper()
	is, err := identity.OpenIdentityStore(filepath.Join(root.Dir(), "identities", name))
	if err != nil {
		t.Fatalf("open profile identity store for %s: %v", name, err)
	}
	return is
}

// rawMeshEnvelope is the closed wire envelope of the mesh boundary as
// observed from outside the package, decoded defensively for tests that
// inspect exchange outcomes without weakening the boundary.
type rawMeshEnvelope struct {
	Status      string                 `json:"status"`
	Disposition string                 `json:"disposition"`
	Detail      string                 `json:"detail,omitempty"`
	Outcomes    []mesh.ExchangeOutcome `json:"outcomes,omitempty"`
}

func decodeMeshEnvelope(t *testing.T, raw []byte) rawMeshEnvelope {
	t.Helper()
	var env rawMeshEnvelope
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&env); err != nil {
		t.Fatalf("response is not a closed envelope: %v (%q)", err, string(raw))
	}
	return env
}

func readLimited(t *testing.T, body io.Reader) []byte {
	t.Helper()
	raw, err := io.ReadAll(io.LimitReader(body, 1<<20))
	if err != nil {
		t.Fatalf("response read: %v", err)
	}
	return raw
}
