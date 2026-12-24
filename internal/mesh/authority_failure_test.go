package mesh

import (
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/distregistry"
	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/trustfabric"
)

// F18-4 distributed-authority (AUTH4) and failure/recovery (FAIL4) mesh-level
// populations. These tests exercise the complete distributed-authority
// evaluation (authentication stage, execution resolution, enrolment, trust,
// scope and resource governance) and the partition/recovery behaviour of the
// loopback mesh transport over the real HTTP boundary. Store-level REG4/SYNC
// dispositions live in internal/distregistry; the mesh-establishment
// populations MESH and the mesh-level SEC4 cases live in mesh_test.go.
//
// Time posture of record mirrors the accepted F18-3 harness and mesh_test.go:
// the transport evaluates at the process clock, expiry is exercised with
// near-future expiries and the real clock, and there is no test-only clock
// hook and no test-only authentication bypass.

// mustDelegation issues a governed delegation at node and fails the test on
// any refusal; both delegation principals must already exist in node's
// identity domain.
func mustDelegation(t *testing.T, n *Node, opts trustfabric.DelegationOptions) {
	t.Helper()
	if _, err := n.Trust.IssueDelegation(n.Identity, opts); err != nil {
		t.Fatalf("issue delegation %s at %s: %v", opts.ID, n.NodeID(), err)
	}
}

// AUTH4-01 Valid cross-node delegated operation succeeds: a peer node
// executes on behalf of a delegating user of the receiving node under a
// valid, scoped, unexpired delegation, with the effective authority bounded
// by the credential, the delegation chain and the delegator's governance
// grants.
func TestAUTH01ValidCrossNodeDelegatedOperationSucceeds(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	if _, err := b.Identity.CreatePrincipal(identity.Principal{ID: "u-ops", Kind: identity.KindUser}); err != nil {
		t.Fatalf("create delegating user at node-b: %v", err)
	}
	h.grants["u-ops"] = []string{ScopeMeshExchange, ScopeMeshFetch}
	now := testNow()
	mustDelegation(t, b, trustfabric.DelegationOptions{
		ID: "del-auth01", DelegatorID: "u-ops", ActingID: "peer-of-node-a",
		Capabilities: []string{ScopeMeshExchange}, IssuedBy: "u-ops",
		IssuedAt: now, ExpiresAt: now.Add(time.Hour),
	})
	rec := publishOn(t, a, nodeSecretA, meshRecord("auth01-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, string(identity.ModeOnBehalfOfUser), "del-auth01", rec)
	if err != nil || ref != nil {
		t.Fatalf("delegated push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("expected ADMITTED, got %+v", out)
	}
	if got := b.Registry.Resolve("auth01-1", testNow()); got.State != distregistry.ResolutionValid {
		t.Fatalf("delegated synchronisation must admit the record, got %+v", got)
	}
}

// AUTH4-02 Missing delegation refused: a declared on-behalf-of-user mode
// without a delegation identifier fails closed as a bad request, and an
// unknown delegation identifier fails closed at the authorisation stage.
func TestAUTH02MissingDelegationRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("auth02-1", "node-a", 1))
	_, ref, err := pushRecords(t, b, secret, string(identity.ModeOnBehalfOfUser), "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispBadRequest, "")
	_, ref, err = pushRecords(t, b, secret, string(identity.ModeOnBehalfOfUser), "del-unknown", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "unknown to this node")
}

// AUTH4-03 Expired delegation refused on every subsequent operation.
func TestAUTH03ExpiredDelegationRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	if _, err := b.Identity.CreatePrincipal(identity.Principal{ID: "u-ops", Kind: identity.KindUser}); err != nil {
		t.Fatalf("create delegating user at node-b: %v", err)
	}
	h.grants["u-ops"] = []string{ScopeMeshExchange, ScopeMeshFetch}
	now := testNow()
	mustDelegation(t, b, trustfabric.DelegationOptions{
		ID: "del-auth03", DelegatorID: "u-ops", ActingID: "peer-of-node-a",
		Capabilities: []string{ScopeMeshExchange}, IssuedBy: "u-ops",
		IssuedAt: now, ExpiresAt: now.Add(time.Second),
	})
	rec := publishOn(t, a, nodeSecretA, meshRecord("auth03-1", "node-a", 1))
	time.Sleep(1600 * time.Millisecond)
	_, ref, err := pushRecords(t, b, secret, string(identity.ModeOnBehalfOfUser), "del-auth03", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "execution resolution refused")
}

// AUTH4-04 Revoked delegation refused on every subsequent operation.
func TestAUTH04RevokedDelegationRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	if _, err := b.Identity.CreatePrincipal(identity.Principal{ID: "u-ops", Kind: identity.KindUser}); err != nil {
		t.Fatalf("create delegating user at node-b: %v", err)
	}
	h.grants["u-ops"] = []string{ScopeMeshExchange, ScopeMeshFetch}
	now := testNow()
	mustDelegation(t, b, trustfabric.DelegationOptions{
		ID: "del-auth04", DelegatorID: "u-ops", ActingID: "peer-of-node-a",
		Capabilities: []string{ScopeMeshExchange}, IssuedBy: "u-ops",
		IssuedAt: now, ExpiresAt: now.Add(time.Hour),
	})
	rec := publishOn(t, a, nodeSecretA, meshRecord("auth04-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, string(identity.ModeOnBehalfOfUser), "del-auth04", rec)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("pre-revocation push: %v %v %v", out, ref, err)
	}
	if err := b.Trust.RevokeDelegation("del-auth04", "u-ops", testNow()); err != nil {
		t.Fatalf("revoke delegation: %v", err)
	}
	_, ref, err = pushRecords(t, b, secret, string(identity.ModeOnBehalfOfUser), "del-auth04", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "")
}

// AUTH4-05 Invalid delegation chain refused: a bounded two-link chain is
// honoured while its parent is active, and revoking the parent invalidates
// the leaf on every subsequent operation (revocation propagation).
func TestAUTH05InvalidDelegationChainRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	if _, err := b.Identity.CreatePrincipal(identity.Principal{ID: "u-ops", Kind: identity.KindUser}); err != nil {
		t.Fatalf("create delegating user at node-b: %v", err)
	}
	if _, err := b.Identity.CreatePrincipal(identity.Principal{
		ID: "svc-mid", Kind: identity.KindService, OwnerID: "owner-node-b",
		Purpose: "bounded chain intermediary",
	}); err != nil {
		t.Fatalf("create chain intermediary at node-b: %v", err)
	}
	h.grants["u-ops"] = []string{ScopeMeshExchange, ScopeMeshFetch}
	h.grants["svc-mid"] = []string{ScopeMeshExchange, ScopeMeshFetch}
	now := testNow()
	mustDelegation(t, b, trustfabric.DelegationOptions{
		ID: "del-auth05-parent", DelegatorID: "u-ops", ActingID: "svc-mid",
		Capabilities: []string{ScopeMeshExchange, ScopeMeshFetch}, IssuedBy: "u-ops",
		IssuedAt: now, ExpiresAt: now.Add(time.Hour),
	})
	mustDelegation(t, b, trustfabric.DelegationOptions{
		ID: "del-auth05-leaf", DelegatorID: "svc-mid", ActingID: "peer-of-node-a",
		Capabilities: []string{ScopeMeshExchange}, ChainParentID: "del-auth05-parent",
		IssuedBy: "svc-mid", IssuedAt: now, ExpiresAt: now.Add(time.Hour),
	})
	rec := publishOn(t, a, nodeSecretA, meshRecord("auth05-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, string(identity.ModeOnBehalfOfUser), "del-auth05-leaf", rec)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("chained push: %v %v %v", out, ref, err)
	}
	if err := b.Trust.RevokeDelegation("del-auth05-parent", "u-ops", testNow()); err != nil {
		t.Fatalf("revoke parent delegation: %v", err)
	}
	_, ref, err = pushRecords(t, b, secret, string(identity.ModeOnBehalfOfUser), "del-auth05-leaf", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "")
}

// AUTH4-06 Scope escalation refused: a peer credential that carries only the
// discovery scope may fetch but may not synchronise; the missing exchange
// scope is a scope-escalation refusal at the authorisation stage.
func TestAUTH06ScopeEscalationRefused(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.registerPeer(b, "node-a", []string{ScopeMeshFetch})
	now := testNow()
	if _, err := b.EnrolPeer("principal-node-b", PeerSpec{
		NodeID: "node-a", PrincipalID: "peer-of-node-a",
		Endpoint: a.Endpoint(), TrustID: "trust-node-b-node-a",
		TrustExpires: now.Add(time.Hour),
	}, now); err != nil {
		t.Fatalf("enrol peer: %v", err)
	}
	rec := publishOn(t, a, nodeSecretA, meshRecord("auth06-1", "node-a", 1))
	_, ref, err := pushRecords(t, b, secret, "", "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "does not include the required operation scope")
	if _, ref, err := fetchRecords(t, b, secret, distregistry.TypeService, ""); err != nil || ref != nil {
		t.Fatalf("discovery within the declared scope must succeed: %v %v", ref, err)
	}
}

// AUTH4-07 Remote registry entries cannot grant local authority: a record
// type the receiving node's resource governance does not admit to its local
// registry is refused on synchronisation regardless of the peer's trust
// relationship, and never becomes discoverable at the receiving node.
func TestAUTH07RemoteRegistryEntryCannotGrantLocalAuthority(t *testing.T) {
	h := newMeshHarness(t)
	a := h.newNode("node-a", func(c *NodeConfig) {
		c.RegistryPolicy = func(publisherNode, recordType string) bool {
			return publisherNode == "node-a" &&
				(recordType == distregistry.TypeService || recordType == distregistry.TypeCapability)
		}
	})
	b := h.newNode("node-b", func(c *NodeConfig) {
		c.ResourcePolicy = func(peerPrincipalID, op, recordType string) bool {
			return op != "exchange" || recordType == distregistry.TypeService
		}
	})
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	svc := publishOn(t, a, nodeSecretA, meshRecord("auth07-1", "node-a", 1))
	capRec := meshRecord("auth07-2", "node-a", 1)
	capRec.RecordType = distregistry.TypeCapability
	capRec = publishOn(t, a, nodeSecretA, capRec)
	out, ref, err := pushRecords(t, b, secret, "", "", svc, capRec)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("service record must be admitted, got %+v", out)
	}
	if out[1].Outcome != outcomePolicyRefused {
		t.Fatalf("capability record must be refused by local governance, got %+v", out)
	}
	found, ref2, err := fetchRecords(t, b, secret, distregistry.TypeCapability, "")
	if err != nil || ref2 != nil {
		t.Fatalf("capability discovery: %v %v", ref2, err)
	}
	if len(found) != 0 {
		t.Fatalf("a policy-refused record must never become discoverable: %+v", found)
	}
}

// AUTH4-08 Local governance refusal overrides trust: with an active trust
// relationship, a narrowed resource policy still refuses the governed
// operations — trust permits evaluation of a relationship, governance
// decides the operation.
func TestAUTH08LocalGovernanceRefusalOverridesTrust(t *testing.T) {
	h := newMeshHarness(t)
	b := h.newNode("node-b", func(c *NodeConfig) {
		c.ResourcePolicy = func(peerPrincipalID, op, recordType string) bool {
			if peerPrincipalID == "peer-of-node-a" && op == "exchange" {
				return false
			}
			if peerPrincipalID == "peer-of-node-c" && op == "fetch" {
				return false
			}
			return true
		}
	})
	a, c := h.newNode("node-a", nil), h.newNode("node-c", nil)
	nodeSecretA := h.provision(a)
	h.provision(c)
	h.provision(b)
	secretA, _ := h.enrol(b, a, time.Hour)
	secretC, _ := h.enrol(b, c, time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("auth08-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secretA, "", "", rec)
	if err != nil || ref != nil {
		t.Fatalf("push must reach per-record governance, not a trust refusal: %v %v", ref, err)
	}
	if out[0].Outcome != outcomePolicyRefused {
		t.Fatalf("exchange must be refused by local governance, got %+v", out)
	}
	_, ref, err = fetchRecords(t, b, secretC, distregistry.TypeService, "")
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "resource governance refused")
	if _, ref, err := fetchRecords(t, b, secretA, distregistry.TypeService, ""); err != nil || ref != nil {
		t.Fatalf("discovery within the permitted policy must succeed: %v %v", ref, err)
	}
}

// AUTH4-09 Service credentials cannot impersonate users: a node credential
// presented under another principal's identity is refused, and a credential
// from a foreign identity domain is refused at the authentication stage.
func TestAUTH09ServiceCredentialCannotImpersonateUser(t *testing.T) {
	h := newMeshHarness(t)
	a, b, c := h.newNode("node-a", nil), h.newNode("node-b", nil), h.newNode("node-c", nil)
	nodeSecretA := h.provision(a)
	nodeSecretC := h.provision(c)
	h.provision(b)
	rec := meshRecord("auth09-1", "node-a", 1)
	if _, err := a.PublishRecord("peer-of-node-b", nodeSecretA, rec, testNow()); err == nil || !store.IsET1(err) {
		t.Fatalf("presenting a credential under a foreign principal identity must refuse, got %v", err)
	}
	_, ref, err := pushRecords(t, b, nodeSecretC, "", "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispUnauthenticated, "")
}

// AUTH4-10 Complete cross-node attribution preserved: the receiving node's
// mesh audit stream attributes the peer node, peer principal and credential
// identity of every admitted exchange, both audit surfaces exclude secrets
// and the registry audit carries the record provenance.
func TestAUTH10CompleteCrossNodeAttributionPreserved(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("auth10-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, "", "", rec)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("push: %v %v %v", out, ref, err)
	}
	var exchangeEvent string
	for _, line := range readAuditLines(t, b.AuditPath()) {
		if strings.Contains(line, `"op":"mesh-exchange"`) && strings.Contains(line, `"outcome":"admitted"`) {
			exchangeEvent = line
			break
		}
	}
	if exchangeEvent == "" {
		t.Fatalf("no admitted mesh-exchange audit event at node-b")
	}
	for _, want := range []string{`"peer_node_id":"node-a"`, `"peer_principal":"peer-of-node-a"`, `"credential_id":"`} {
		if !strings.Contains(exchangeEvent, want) {
			t.Fatalf("exchange audit event %s does not carry %s", exchangeEvent, want)
		}
	}
	for _, surface := range []string{b.AuditPath(), b.RegistryAuditPath()} {
		for _, line := range readAuditLines(t, surface) {
			if strings.Contains(line, nodeSecretA) || strings.Contains(line, secret) {
				t.Fatalf("audit surface %s carries credential secret material: %s", surface, line)
			}
		}
	}
	var provenanceEvent string
	for _, line := range readAuditLines(t, b.RegistryAuditPath()) {
		if strings.Contains(line, "auth10-1") && strings.Contains(line, "node-a") {
			provenanceEvent = line
			break
		}
	}
	if provenanceEvent == "" {
		t.Fatalf("registry audit at node-b does not attribute record auth10-1 to node-a")
	}
}

// FAIL4-01 Partition prevents unsafe synchronisation: with the receiving
// node stopped, no exchange completes and no record is invented locally.
func TestFAIL01PartitionPreventsUnsafeSynchronisation(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("fail401-1", "node-a", 1))
	endpointB := b.Endpoint()
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	// The peer targets the last-known endpoint: the exchange attempt must
	// fail closed rather than produce any local state.
	c, cerr := NewClient(ClientConfig{Endpoint: "http://" + endpointB, Timeout: 5 * time.Second})
	if cerr != nil {
		t.Fatalf("client for partitioned node-b: %v", cerr)
	}
	if _, _, err := c.Push(secret, "", "", []distregistry.Record{rec}); err == nil || !store.IsET1(err) {
		t.Fatalf("exchange against a partitioned node must fail closed, got %v", err)
	}
	if got := b.Registry.Resolve("fail401-1", testNow()); got.State != distregistry.ResolutionUnknown {
		t.Fatalf("a partitioned node must not invent record state, got %+v", got)
	}
}

// FAIL4-02 Recovery reauthenticates the peer: after restart there is no peer
// session state — a wrong credential is refused and only the valid peer
// credential is admitted.
func TestFAIL02RecoveryReauthenticatesPeer(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("fail402-1", "node-a", 1))
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}
	_, ref, err := pushRecords(t, b, "not-the-peer-credential", "", "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispUnauthenticated, "")
	out, ref, err := pushRecords(t, b, secret, "", "", rec)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("post-recovery push with the valid credential: %v %v %v", out, ref, err)
	}
}

// FAIL4-03 Recovery reevaluates trust: a peer trust revoked during a
// partition is refused on every subsequent operation after reconnection.
func TestFAIL03RecoveryReevaluatesTrust(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("fail403-1", "node-a", 1))
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := b.RevokePeerTrust("node-a", "principal-node-b", testNow()); err != nil {
		t.Fatalf("revoke peer trust during partition: %v", err)
	}
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}
	_, ref, err := pushRecords(t, b, secret, "", "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "trust evaluation refused")
}

// FAIL4-04 Duplicate messages do not duplicate effects: a batch carrying the
// same record twice yields one ADMITTED and one DUPLICATE disposition.
func TestFAIL04DuplicateMessagesDoNotDuplicateEffects(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("fail404-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, "", "", rec, rec)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestAdmitted) || out[1].Outcome != string(distregistry.IngestDuplicate) {
		t.Fatalf("duplicate batch must be idempotent, got %+v", out)
	}
}

// FAIL4-05 Out-of-order updates cannot roll back state: a stale revision
// arriving after a newer revision is rejected and the newer state stands.
func TestFAIL05OutOfOrderUpdatesCannotRollBackState(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rev1 := publishOn(t, a, nodeSecretA, meshRecord("fail405-1", "node-a", 1))
	rev2 := publishOn(t, a, nodeSecretA, meshRecord("fail405-1", "node-a", 2))
	out, ref, err := pushRecords(t, b, secret, "", "", rev2, rev1)
	if err != nil || ref != nil {
		t.Fatalf("push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestAdmitted) || out[1].Outcome != string(distregistry.IngestStale) {
		t.Fatalf("out-of-order batch must be [ADMITTED, STALE], got %+v", out)
	}
	got := b.Registry.Resolve("fail405-1", testNow())
	if got.State != distregistry.ResolutionValid || got.Record == nil || got.Record.Revision != 2 {
		t.Fatalf("newer revision must stand after out-of-order delivery, got %+v", got)
	}
}

// FAIL4-06 Stale record rejected after reconnection: a revision published
// during a partition is admitted on recovery, and the superseded revision is
// subsequently rejected.
func TestFAIL06StaleRecordRejectedAfterReconnection(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rev1 := publishOn(t, a, nodeSecretA, meshRecord("fail406-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, secret, "", "", rev1)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("initial push: %v %v %v", out, ref, err)
	}
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	rev2 := publishOn(t, a, nodeSecretA, meshRecord("fail406-1", "node-a", 2))
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}
	out, ref, err = pushRecords(t, b, secret, "", "", rev2, rev1)
	if err != nil || ref != nil {
		t.Fatalf("post-recovery push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestAdmitted) || out[1].Outcome != string(distregistry.IngestStale) {
		t.Fatalf("post-recovery batch must be [ADMITTED, STALE], got %+v", out)
	}
	got := b.Registry.Resolve("fail406-1", testNow())
	if got.State != distregistry.ResolutionValid || got.Record == nil || got.Record.Revision != 2 {
		t.Fatalf("recovery must converge on the newer revision, got %+v", got)
	}
}

// FAIL4-07 Revocation survives partition and recovery: a revocation
// published during a partition is admitted on reconnection and excludes the
// record; a later active revision cannot resurrect it.
func TestFAIL07RevocationSurvivesPartitionAndRecovery(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rev1 := publishOn(t, a, nodeSecretA, meshRecord("fail407-1", "node-a", 1))
	if out, ref, err := pushRecords(t, b, secret, "", "", rev1); err != nil || ref != nil ||
		out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("initial push: %v %v %v", out, ref, err)
	}
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	revoked, err := a.Registry.Revoke(distregistry.LifecycleOptions{
		ID: "fail407-1", Actor: "principal-node-a", Now: testNow(),
	})
	if err != nil {
		t.Fatalf("revoke at node-a: %v", err)
	}
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}
	out, ref, err := pushRecords(t, b, secret, "", "", revoked)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("revocation propagation after recovery: %v %v %v", out, ref, err)
	}
	if got := b.Registry.Resolve("fail407-1", testNow()); got.State != distregistry.ResolutionRevoked {
		t.Fatalf("propagated revocation must exclude the record, got %+v", got)
	}
	rev3 := revoked
	rev3.State = distregistry.StateActive
	rev3.Revision = 3
	rev3.Digest = rev3.ComputeDigest()
	out, ref, err = pushRecords(t, b, secret, "", "", rev3)
	if err != nil || ref != nil {
		t.Fatalf("resurrection push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestTerminalRevoked) {
		t.Fatalf("a newer active revision must not resurrect a revoked record, got %+v", out)
	}
	if got := b.Registry.Resolve("fail407-1", testNow()); got.State != distregistry.ResolutionRevoked {
		t.Fatalf("revocation must stand after a resurrection attempt, got %+v", got)
	}
	found, derr := b.Registry.Discover(distregistry.TypeService, "svc-node-a", testNow())
	if derr != nil || len(found) != 0 {
		t.Fatalf("revoked record must not be discoverable, got %v / %v", found, derr)
	}
}

// FAIL4-08 Conflicting updates remain safely quarantined: an
// unreconcilable same-revision divergence is detected, excluded from active
// resolution, reproducibly reported, and isolated from other records.
func TestFAIL08ConflictingUpdatesRemainSafelyQuarantined(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	rev1 := publishOn(t, a, nodeSecretA, meshRecord("fail408-1", "node-a", 1))
	rev2 := publishOn(t, a, nodeSecretA, meshRecord("fail408-1", "node-a", 2))
	if out, ref, err := pushRecords(t, b, secret, "", "", rev1, rev2); err != nil || ref != nil ||
		out[0].Outcome != string(distregistry.IngestAdmitted) || out[1].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("initial push: %v %v %v", out, ref, err)
	}
	clash := rev2
	clash.Capabilities = []string{"cap:write"}
	clash.Digest = clash.ComputeDigest()
	if out, ref, err := pushRecords(t, b, secret, "", "", clash); err != nil || ref != nil ||
		out[0].Outcome != string(distregistry.IngestConflict) {
		t.Fatalf("conflicting revision must be quarantined, got %v %v %v", out, ref, err)
	}
	if got := b.Registry.Resolve("fail408-1", testNow()); got.State != distregistry.ResolutionConflicting {
		t.Fatalf("conflicted record must be excluded from active resolution, got %+v", got)
	}
	if out, ref, err := pushRecords(t, b, secret, "", "", clash); err != nil || ref != nil ||
		out[0].Outcome != string(distregistry.IngestConflict) {
		t.Fatalf("re-pushed conflict must remain deterministically reported, got %v %v %v", out, ref, err)
	}
	other := publishOn(t, a, nodeSecretA, meshRecord("fail408-other", "node-a", 1))
	if out, ref, err := pushRecords(t, b, secret, "", "", other); err != nil || ref != nil ||
		out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("unrelated record must be unaffected by the quarantine, got %v %v %v", out, ref, err)
	}
	if got := b.Registry.Resolve("fail408-other", testNow()); got.State != distregistry.ResolutionValid {
		t.Fatalf("unrelated record must resolve valid, got %+v", got)
	}
}

// FAIL4-09 Interrupted exchange leaves consistent local state: records
// admitted before the interruption persist and the undelivered record never
// appears.
func TestFAIL09InterruptedExchangeLeavesConsistentLocalState(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	secret, _ := h.enrol(b, a, time.Hour)
	r1 := publishOn(t, a, nodeSecretA, meshRecord("fail409-1", "node-a", 1))
	r2 := publishOn(t, a, nodeSecretA, meshRecord("fail409-2", "node-a", 1))
	r3 := publishOn(t, a, nodeSecretA, meshRecord("fail409-3", "node-a", 1))
	if out, ref, err := pushRecords(t, b, secret, "", "", r1, r2); err != nil || ref != nil ||
		out[0].Outcome != string(distregistry.IngestAdmitted) || out[1].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("initial push: %v %v %v", out, ref, err)
	}
	endpointB := b.Endpoint()
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	c, cerr := NewClient(ClientConfig{Endpoint: "http://" + endpointB, Timeout: 5 * time.Second})
	if cerr != nil {
		t.Fatalf("client for interrupted node-b: %v", cerr)
	}
	if _, _, err := c.Push(secret, "", "", []distregistry.Record{r3}); err == nil || !store.IsET1(err) {
		t.Fatalf("interrupted exchange must fail closed, got %v", err)
	}
	for _, id := range []string{"fail409-1", "fail409-2"} {
		if got := b.Registry.Resolve(id, testNow()); got.State != distregistry.ResolutionValid {
			t.Fatalf("record %s must survive the interruption intact, got %+v", id, got)
		}
	}
	if got := b.Registry.Resolve("fail409-3", testNow()); got.State != distregistry.ResolutionUnknown {
		t.Fatalf("the undelivered record must never appear locally, got %+v", got)
	}
}

// FAIL4-10 No authority invented during recovery: after a partition cycle a
// registered-but-never-enrolled principal remains refused, enrolment state is
// intact and only the enrolled peer is admitted.
func TestFAIL10NoAuthorityInventedDuringRecovery(t *testing.T) {
	h := newMeshHarness(t)
	a, b := h.newNode("node-a", nil), h.newNode("node-b", nil)
	nodeSecretA := h.provision(a)
	h.provision(b)
	phantomSecret, _ := h.registerPeer(b, "node-z", []string{ScopeMeshExchange, ScopeMeshFetch})
	secret, _ := h.enrol(b, a, time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("fail410-1", "node-a", 1))
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}
	_, ref, err := pushRecords(t, b, phantomSecret, "", "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustRefusal(t, ref, dispForbidden, "not an enrolled peer")
	if _, ok := b.Peer("node-z"); ok {
		t.Fatalf("a registered-but-unenrolled principal must never become a peer")
	}
	if p, ok := b.Peer("node-a"); !ok || p.PrincipalID != "peer-of-node-a" {
		t.Fatalf("enrolment state must survive recovery intact: %+v", p)
	}
	out, ref, err := pushRecords(t, b, secret, "", "", rec)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("enrolled peer must be admitted after recovery: %v %v %v", out, ref, err)
	}
}
