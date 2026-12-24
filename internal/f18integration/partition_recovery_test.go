package f18integration

// F18-5 MR5 — Partition and recovery across the integrated real boundary
// (three independently identified mesh nodes). Every case mirrors the
// accepted F18-4 failure-injection idioms of record (internal/mesh
// authority_failure_test.go): a partition is injected by stopping a real
// running node (n.Stop()), exchange against the partitioned endpoint fails
// closed with a typed ET-1 error, and recovery is a real restart (n.Start())
// over the persisted roots — no clock hooks, no test-only bypass.

import (
	"testing"
	"time"

	"github.com/chorais/lattice/internal/distregistry"
	"github.com/chorais/lattice/internal/mesh"
	"github.com/chorais/lattice/internal/store"
)

// mr5Cluster is the three-node real-boundary topology of record for the MR5
// population: three independently identified nodes, each provisioned with
// its own accountable node principal, over isolated identity, trust,
// registry and audit roots.
type mr5Cluster struct {
	a, b, c     *mesh.Node
	nodeSecrets map[string]string
}

func mr5NewCluster(t *testing.T, h *intgHarness) *mr5Cluster {
	t.Helper()
	cl := &mr5Cluster{
		a:           h.newNode("node-a", nil),
		b:           h.newNode("node-b", nil),
		c:           h.newNode("node-c", nil),
		nodeSecrets: map[string]string{},
	}
	cl.nodeSecrets["node-a"] = h.provision(cl.a)
	cl.nodeSecrets["node-b"] = h.provision(cl.b)
	cl.nodeSecrets["node-c"] = h.provision(cl.c)
	return cl
}

// mr5ClosedPush attempts one exchange against a partitioned endpoint and
// returns the raw transport error, mirroring the FAIL4 closed-failure
// idiom: the client targets the last-known endpoint of the stopped node.
func mr5ClosedPush(t *testing.T, endpoint, secret string, recs ...distregistry.Record) error {
	t.Helper()
	c, err := mesh.NewClient(mesh.ClientConfig{Endpoint: "http://" + endpoint, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("client for partitioned endpoint %s: %v", endpoint, err)
	}
	_, _, err = c.Push(secret, "", "", recs)
	return err
}

// mr5ClosedFetch attempts one governed discovery against a partitioned
// endpoint and returns the raw transport error, mirroring the FAIL4
// closed-failure idiom with an endpoint captured before the partition.
func mr5ClosedFetch(t *testing.T, endpoint, secret, recordType string) error {
	t.Helper()
	c, err := mesh.NewClient(mesh.ClientConfig{Endpoint: "http://" + endpoint, Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("client for partitioned endpoint %s: %v", endpoint, err)
	}
	_, _, err = c.Fetch(secret, "", "", recordType, "")
	return err
}

// mr5WantOutcomes asserts the deterministic per-record dispositions of one
// synchronised batch, in order.
func mr5WantOutcomes(t *testing.T, out []mesh.ExchangeOutcome, want ...distregistry.IngestOutcome) {
	t.Helper()
	if len(out) != len(want) {
		t.Fatalf("expected %d outcomes, got %d: %+v", len(want), len(out), out)
	}
	for i, w := range want {
		if out[i].Outcome != string(w) {
			t.Fatalf("outcome[%d]: expected %s, got %+v", i, w, out[i])
		}
	}
}

// mr5AssertDistinct fails if any two of the given values coincide.
func mr5AssertDistinct(t *testing.T, what string, vals ...string) {
	t.Helper()
	seen := map[string]string{}
	for _, v := range vals {
		if prev, ok := seen[v]; ok {
			t.Fatalf("%s must be distinct: %q and %q coincide", what, prev, v)
		}
		seen[v] = v
	}
}

// MR5-01 Three independently identified nodes operate: node-a/b/c enrol
// explicitly with distinct identities and exchange records bidirectionally
// over the real boundary.
func TestMR501ThreeNodesOperate(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	mr5AssertDistinct(t, "node identities", a.NodeID(), b.NodeID(), c.NodeID())

	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	peerCAtB, _ := h.enrol(b, c, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	peerBAtC, _ := h.enrol(c, b, 48*time.Hour)

	recA := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr501-a", "node-a", 1))
	recB := publishOn(t, b, cl.nodeSecrets["node-b"], meshRecord("mr501-b", "node-b", 1))
	recC := publishOn(t, c, cl.nodeSecrets["node-c"], meshRecord("mr501-c", "node-c", 1))

	// a→b, a→c, b→c and c→b exchanges all succeed.
	out, ref, err := pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("push a→b: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("push a→c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	out, ref, err = pushRecords(t, c, peerBAtC, "", "", recB)
	if err != nil || ref != nil {
		t.Fatalf("push b→c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	out, ref, err = pushRecords(t, b, peerCAtB, "", "", recC)
	if err != nil || ref != nil {
		t.Fatalf("push c→b: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	// Governed discovery at c through the real boundary carries the
	// exchanged records.
	found, ref, err := fetchRecords(t, c, peerAAtC, distregistry.TypeService, "")
	if err != nil || ref != nil {
		t.Fatalf("fetch at c: %v %v", ref, err)
	}
	ids := map[string]bool{}
	for _, r := range found {
		ids[r.ID] = true
	}
	if !ids["mr501-a"] || !ids["mr501-b"] {
		t.Fatalf("exchanged records must be discoverable at c, got %v", ids)
	}

	for _, want := range []struct {
		node *mesh.Node
		id   string
	}{
		{b, "mr501-a"}, {b, "mr501-c"}, {c, "mr501-a"}, {c, "mr501-b"},
	} {
		if got := want.node.Registry.Resolve(want.id, testNow()); got.State != distregistry.ResolutionValid {
			t.Fatalf("record %s must resolve valid at %s, got %+v", want.id, want.node.NodeID(), got)
		}
	}
}

// MR5-02 Distinct credentials and storage roots preserved: every node's
// registry and audit roots live in separate directories, and a credential
// minted in node-a's identity domain is refused at node-b where the
// presenting principal was never registered.
func TestMR502DistinctCredentialsAndRoots(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	// Registry and audit storage roots of the three nodes never coincide,
	// and no node co-locates its registry root with an audit path.
	mr5AssertDistinct(t, "registry roots",
		a.Registry.Root(), b.Registry.Root(), c.Registry.Root())
	mr5AssertDistinct(t, "audit streams",
		a.AuditPath(), b.AuditPath(), c.AuditPath())
	mr5AssertDistinct(t, "registry audit streams",
		a.RegistryAuditPath(), b.RegistryAuditPath(), c.RegistryAuditPath())
	mr5AssertDistinct(t, "registry root vs audit streams",
		a.Registry.Root(), a.AuditPath(), a.RegistryAuditPath())

	// A credential from node-a's domain is a foreign credential at node-b:
	// the identity boundary refuses it before any exchange is considered.
	foreign, _ := h.registerPeer(a, "visitor-x", []string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch})
	recA := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr502-a", "node-a", 1))
	_, ref, err := pushRecords(t, b, foreign, "", "", recA)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustMeshRefusal(t, ref, "unauthenticated", "")

	// Control: an explicitly enrolled peer with a credential of node-b's
	// own domain is admitted.
	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	out, ref, err := pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("enrolled peer push: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
}

// MR5-03 Unauthorised peer refused: a fourth node holds a registration
// credential in node-b's domain but is never enrolled — every exchange is
// refused and the node cannot manufacture registry presence either.
func TestMR503UnauthorisedPeerRefused(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b := cl.a, cl.b
	_ = cl.c

	d := h.newNode("node-d", nil)
	dSecret := h.provision(d)

	// The closed registry policy grants node-d nothing anywhere: even
	// local publication on node-d itself fails closed.
	_, perr := d.PublishRecord("principal-node-d", dSecret,
		meshRecord("mr503-d", "node-d", 1), testNow())
	mustET1(t, perr, "node-d publication under the closed registry policy")

	// node-d holds a registration credential at node-b but no enrolment.
	dAtB, _ := h.registerPeer(b, "node-d", []string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch})
	recA := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr503-a", "node-a", 1))
	_, ref, err := pushRecords(t, b, dAtB, "", "", recA)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "not an enrolled peer")
	if _, ok := b.Peer("node-d"); ok {
		t.Fatalf("an unenrolled principal must never become a peer of node-b")
	}

	// Isolation: the enrolled peer is unaffected by the refusal.
	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	out, ref, err := pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("enrolled peer push: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
}

// MR5-04 Revoked peer refused: revoking node-a's trust at node-b refuses
// every subsequent exchange there while node-c's independently enrolled
// trust in node-a keeps operating.
func TestMR504RevokedPeerRefused(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	recA := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr504-a", "node-a", 1))

	out, ref, err := pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("push a→b before revocation: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	if err := b.RevokePeerTrust("node-a", "principal-node-b", testNow()); err != nil {
		t.Fatalf("revoke peer trust at node-b: %v", err)
	}
	_, ref, err = pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil {
		t.Fatalf("push after revocation: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "trust evaluation refused")
	if got := b.Registry.Resolve("mr504-a", testNow()); got.State != distregistry.ResolutionUntrusted {
		t.Fatalf("a record whose publisher trust was revoked must resolve untrusted, got %+v", got)
	}

	// Isolation: node-c's own enrolment of node-a is a distinct trust
	// relationship and remains valid.
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("push a→c after node-b revocation: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
}

// MR5-05 Partition prevents unsafe exchange: with node-b stopped, the
// exchange against its last-known endpoint fails closed with no record
// admitted and no partial state, while node-c keeps operating.
func TestMR505PartitionPreventsUnsafeExchange(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	recA := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr505-a", "node-a", 1))

	endpointB := b.Endpoint()
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := mr5ClosedPush(t, endpointB, peerAAtB, recA); err == nil || !store.IsET1(err) {
		t.Fatalf("exchange against a partitioned node must fail closed, got %v", err)
	}
	if err := mr5ClosedFetch(t, endpointB, peerAAtB, distregistry.TypeService); err == nil || !store.IsET1(err) {
		t.Fatalf("fetch against a partitioned node must fail closed, got %v", err)
	}
	if got := b.Registry.Resolve("mr505-a", testNow()); got.State != distregistry.ResolutionUnknown {
		t.Fatalf("a partitioned node must not admit or invent record state, got %+v", got)
	}

	// The unpartitioned node keeps exchanging over the real boundary.
	out, ref, err := pushRecords(t, c, peerAAtC, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("push a→c while node-b is partitioned: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	// Recovery is a real restart over the persisted roots.
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("push a→b after recovery: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	if got := b.Registry.Resolve("mr505-a", testNow()); got.State != distregistry.ResolutionValid {
		t.Fatalf("recovered exchange must be the only path to admission, got %+v", got)
	}
}

// MR5-06 Interrupted exchange leaves consistent local state: records
// admitted before the interruption persist intact, the undelivered record
// never appears, and the recovered node admits it only through a real
// exchange.
func TestMR506InterruptedExchangeConsistent(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	r1 := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr506-1", "node-a", 1))
	r2 := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr506-2", "node-a", 1))
	r3 := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr506-3", "node-a", 1))

	out, ref, err := pushRecords(t, b, peerAAtB, "", "", r1, r2)
	if err != nil || ref != nil {
		t.Fatalf("initial push to node-b: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted, distregistry.IngestAdmitted)

	endpointB := b.Endpoint()
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b mid-exchange: %v", err)
	}
	if err := mr5ClosedPush(t, endpointB, peerAAtB, r3); err == nil || !store.IsET1(err) {
		t.Fatalf("interrupted exchange must fail closed, got %v", err)
	}

	// The uninterrupted node receives the full batch.
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", r1, r2, r3)
	if err != nil || ref != nil {
		t.Fatalf("push a→c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out,
		distregistry.IngestAdmitted, distregistry.IngestAdmitted, distregistry.IngestAdmitted)

	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}
	for _, id := range []string{"mr506-1", "mr506-2"} {
		if got := b.Registry.Resolve(id, testNow()); got.State != distregistry.ResolutionValid {
			t.Fatalf("record %s must survive the interruption intact, got %+v", id, got)
		}
	}
	if got := b.Registry.Resolve("mr506-3", testNow()); got.State != distregistry.ResolutionUnknown {
		t.Fatalf("the undelivered record must never appear locally, got %+v", got)
	}
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", r3)
	if err != nil || ref != nil {
		t.Fatalf("post-recovery push of the undelivered record: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	if got := b.Registry.Resolve("mr506-3", testNow()); got.State != distregistry.ResolutionValid {
		t.Fatalf("recovered record must resolve valid, got %+v", got)
	}
}

// MR5-07 Revocation during partition survives recovery: a record
// revocation published during node-b's partition is admitted on recovery,
// excludes the record and cannot be resurrected; an independent peer-trust
// revocation during node-c's partition is enforced after recovery.
func TestMR507RevocationSurvivesRecovery(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	rev1 := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr507-1", "node-a", 1))

	out, ref, err := pushRecords(t, b, peerAAtB, "", "", rev1)
	if err != nil || ref != nil {
		t.Fatalf("initial push a→b: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", rev1)
	if err != nil || ref != nil {
		t.Fatalf("initial push a→c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := c.Stop(); err != nil {
		t.Fatalf("stop node-c: %v", err)
	}
	// During the partitions: the record is revoked at its publisher, and
	// node-c revokes its trust in node-a entirely.
	revoked, rerr := a.Registry.Revoke(distregistry.LifecycleOptions{
		ID: "mr507-1", Actor: "principal-node-a", Now: testNow(),
	})
	if rerr != nil {
		t.Fatalf("revoke at node-a: %v", rerr)
	}
	if err := c.RevokePeerTrust("node-a", "principal-node-c", testNow()); err != nil {
		t.Fatalf("revoke peer trust during partition: %v", err)
	}
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}
	if err := c.Start(); err != nil {
		t.Fatalf("restart node-c: %v", err)
	}

	// The revocation published during the partition is admitted on
	// recovery and excludes the record from active resolution.
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", revoked)
	if err != nil || ref != nil {
		t.Fatalf("revocation propagation after recovery: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	if got := b.Registry.Resolve("mr507-1", testNow()); got.State != distregistry.ResolutionRevoked {
		t.Fatalf("propagated revocation must exclude the record, got %+v", got)
	}
	if found, derr := b.Registry.Discover(distregistry.TypeService, "svc-node-a", testNow()); derr != nil || len(found) != 0 {
		t.Fatalf("revoked record must not be discoverable, got %v / %v", found, derr)
	}

	// A later active revision cannot resurrect the revoked record.
	rev3 := revoked
	rev3.State = distregistry.StateActive
	rev3.Revision = 3
	rev3.Digest = rev3.ComputeDigest()
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", rev3)
	if err != nil || ref != nil {
		t.Fatalf("resurrection push: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestTerminalRevoked)
	if got := b.Registry.Resolve("mr507-1", testNow()); got.State != distregistry.ResolutionRevoked {
		t.Fatalf("revocation must stand after a resurrection attempt, got %+v", got)
	}

	// The peer-trust revocation made during node-c's partition survives
	// recovery: no exchange is possible there at all.
	_, ref, err = pushRecords(t, c, peerAAtC, "", "", rev3)
	if err != nil {
		t.Fatalf("push to node-c after recovery: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "trust evaluation refused")
}

// MR5-08 Trust expiry during partition enforced: trust that expires while
// node-b is partitioned is refused after recovery — recovery reevaluates
// trust against the real clock and never reuses stale trust — while the
// unexpired trust at node-c keeps operating.
func TestMR508TrustExpiryAfterPartition(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, time.Second)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	recA := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr508-a", "node-a", 1))

	// Within its TTL the same credential is admitted — the trust was real.
	out, ref, err := pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("push a→b within the trust TTL: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	// The real clock advances past the near-future expiry mid-partition.
	time.Sleep(1500 * time.Millisecond)
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}

	_, ref, err = pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil {
		t.Fatalf("push a→b after recovery: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "trust evaluation refused")
	if got := b.Registry.Resolve("mr508-a", testNow()); got.State != distregistry.ResolutionUntrusted {
		t.Fatalf("expired publisher trust must resolve untrusted after recovery, got %+v", got)
	}

	// The independently enrolled, unexpired trust at node-c still permits
	// exchange — only the expired relationship is refused.
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("push a→c after the partition window: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
}

// MR5-09 Recovery reauthenticates peer: after a partition cycle the
// recovered boundary holds no session state — an empty or stale secret is
// refused and only the valid peer credential is admitted.
func TestMR509RecoveryReauthenticates(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	recA := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr509-a", "node-a", 1))
	recA2 := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr509-a2", "node-a", 1))

	out, ref, err := pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("baseline push a→b: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}

	// A stale credential is refused at the recovered boundary...
	_, ref, err = pushRecords(t, b, "not-the-peer-credential", "", "", recA)
	if err != nil {
		t.Fatalf("push with a stale credential: %v", err)
	}
	mustMeshRefusal(t, ref, "unauthenticated", "")
	// ...and an empty secret is refused outright.
	_, ref, err = pushRecords(t, b, "", "", "", recA)
	if err != nil {
		t.Fatalf("push with an empty secret: %v", err)
	}
	mustMeshRefusal(t, ref, "unauthenticated", "")

	// Only the valid peer credential is admitted after recovery.
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", recA2)
	if err != nil || ref != nil {
		t.Fatalf("post-recovery push with the valid credential: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	// Control: the never-partitioned boundary behaves identically.
	_, ref, err = pushRecords(t, c, "not-the-peer-credential", "", "", recA)
	if err != nil {
		t.Fatalf("push with a stale credential at node-c: %v", err)
	}
	mustMeshRefusal(t, ref, "unauthenticated", "")
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("push with the valid credential at node-c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
}

// MR5-10 Recovery reevaluates trust: trust revoked during a partition and
// trust expired during a partition both stay refused after recovery, while
// only the still-valid trust relationship permits exchange.
func TestMR510RecoveryReevaluatesTrust(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, time.Second)
	peerBAtA, _ := h.enrol(a, b, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	recA := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr510-a", "node-a", 1))
	recB := publishOn(t, b, cl.nodeSecrets["node-b"], meshRecord("mr510-b", "node-b", 1))

	out, ref, err := pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("baseline push a→b: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	out, ref, err = pushRecords(t, a, peerBAtA, "", "", recB)
	if err != nil || ref != nil {
		t.Fatalf("baseline push b→a: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	// Partition both a and b; during the partition node-a revokes its
	// trust in node-b, and node-b's near-future trust in node-a expires
	// on the real clock.
	if err := a.Stop(); err != nil {
		t.Fatalf("stop node-a: %v", err)
	}
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := a.RevokePeerTrust("node-b", "principal-node-a", testNow()); err != nil {
		t.Fatalf("revoke peer trust during partition: %v", err)
	}
	time.Sleep(1500 * time.Millisecond)
	if err := a.Start(); err != nil {
		t.Fatalf("restart node-a: %v", err)
	}
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}

	// Revoked-during-partition trust is refused after recovery.
	_, ref, err = pushRecords(t, a, peerBAtA, "", "", recB)
	if err != nil {
		t.Fatalf("push b→a after recovery: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "trust evaluation refused")
	// Expired-during-partition trust is refused after recovery.
	_, ref, err = pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil {
		t.Fatalf("push a→b after recovery: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "trust evaluation refused")
	// Only valid trust permits exchange.
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("push a→c after the partition window: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
}

// MR5-11 Duplicate delivery creates no duplicate effects: the same record
// pushed again across a partition/recovery cycle yields DUPLICATE
// outcomes, at most idempotent registry-audit entries per delivery, and a
// single intact record state.
func TestMR511DuplicateDeliveryIdempotent(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	recA := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr511-a", "node-a", 1))

	out, ref, err := pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("initial push a→b: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("initial push a→c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	base := len(readAuditLines(t, b.RegistryAuditPath()))

	// A duplicate delivery during the partition lands nowhere.
	endpointB := b.Endpoint()
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := mr5ClosedPush(t, endpointB, peerAAtB, recA); err == nil || !store.IsET1(err) {
		t.Fatalf("partitioned duplicate delivery must fail closed, got %v", err)
	}
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}

	// Duplicates around the recovery cycle are idempotent: one DUPLICATE
	// outcome per delivery, no duplicated effects.
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("duplicate push after recovery: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestDuplicate)
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", recA, recA)
	if err != nil || ref != nil {
		t.Fatalf("duplicate batch push: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestDuplicate, distregistry.IngestDuplicate)

	// Registry-audit side effects grow by at most one idempotent entry per
	// delivered duplicate — never a cascade.
	after := len(readAuditLines(t, b.RegistryAuditPath()))
	if growth := after - base; growth > 3 {
		t.Fatalf("three duplicate deliveries must produce at most three idempotent audit entries, grew by %d", growth)
	}

	if got := b.Registry.Resolve("mr511-a", testNow()); got.State != distregistry.ResolutionValid ||
		got.Record == nil || got.Record.Revision != 1 {
		t.Fatalf("duplicate delivery must not corrupt record state, got %+v", got)
	}
	if found, derr := b.Registry.Discover(distregistry.TypeService, "svc-node-a", testNow()); derr != nil || len(found) != 1 {
		t.Fatalf("exactly one record copy must exist at node-b, got %v / %v", found, derr)
	}

	// The unpartitioned node is idempotent too.
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("duplicate push a→c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestDuplicate)
}

// MR5-12 Out-of-order delivery cannot roll back state: revision 2 is
// admitted, revision 1 arriving later — across a partition/recovery cycle
// — is STALE, and the stored state remains revision 2.
func TestMR512OutOfOrderNoRollback(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	rev1 := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr512-1", "node-a", 1))
	rev2 := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr512-1", "node-a", 2))

	out, ref, err := pushRecords(t, b, peerAAtB, "", "", rev2)
	if err != nil || ref != nil {
		t.Fatalf("push revision 2 to node-b: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", rev2)
	if err != nil || ref != nil {
		t.Fatalf("push revision 2 to node-c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	// The older revision cannot land during the partition.
	endpointB := b.Endpoint()
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := mr5ClosedPush(t, endpointB, peerAAtB, rev1); err == nil || !store.IsET1(err) {
		t.Fatalf("out-of-order delivery against a partitioned node must fail closed, got %v", err)
	}
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}

	// The older revision arriving after recovery is stale and rolls
	// nothing back.
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", rev1)
	if err != nil || ref != nil {
		t.Fatalf("post-recovery stale push: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestStale)
	if got := b.Registry.Resolve("mr512-1", testNow()); got.State != distregistry.ResolutionValid ||
		got.Record == nil || got.Record.Revision != 2 {
		t.Fatalf("revision 2 must stand after out-of-order delivery, got %+v", got)
	}

	// The same ordering rule holds at the never-partitioned node.
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", rev1)
	if err != nil || ref != nil {
		t.Fatalf("stale push at node-c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestStale)
	if got := c.Registry.Resolve("mr512-1", testNow()); got.State != distregistry.ResolutionValid ||
		got.Record == nil || got.Record.Revision != 2 {
		t.Fatalf("revision 2 must stand at node-c, got %+v", got)
	}
}

// MR5-13 Conflicting updates remain quarantined: an equal-revision
// conflicting divergence delivered across a partition/recovery cycle is
// reported as CONFLICT, excluded from active resolution after recovery,
// reproducibly reported, and isolated from unrelated records.
func TestMR513ConflictQuarantined(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	rev1 := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr513-1", "node-a", 1))
	rev2 := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr513-1", "node-a", 2))

	out, ref, err := pushRecords(t, b, peerAAtB, "", "", rev1, rev2)
	if err != nil || ref != nil {
		t.Fatalf("initial push a→b: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted, distregistry.IngestAdmitted)
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", rev1, rev2)
	if err != nil || ref != nil {
		t.Fatalf("initial push a→c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted, distregistry.IngestAdmitted)

	clash := rev2
	clash.Capabilities = []string{"cap:write"}
	clash.Digest = clash.ComputeDigest()

	// The conflicting revision cannot land during the partition.
	endpointB := b.Endpoint()
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := mr5ClosedPush(t, endpointB, peerAAtB, clash); err == nil || !store.IsET1(err) {
		t.Fatalf("conflicting delivery against a partitioned node must fail closed, got %v", err)
	}
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}

	// Across recovery the conflict is detected, quarantined and excluded
	// from active resolution.
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", clash)
	if err != nil || ref != nil {
		t.Fatalf("conflicting push after recovery: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestConflict)
	if got := b.Registry.Resolve("mr513-1", testNow()); got.State != distregistry.ResolutionConflicting {
		t.Fatalf("conflicted record must be excluded from active resolution after recovery, got %+v", got)
	}

	// The quarantine is deterministic under re-delivery.
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", clash)
	if err != nil || ref != nil {
		t.Fatalf("re-pushed conflict: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestConflict)

	// The same equal-revision divergence quarantines at the
	// never-partitioned node too.
	out, ref, err = pushRecords(t, c, peerAAtC, "", "", clash)
	if err != nil || ref != nil {
		t.Fatalf("conflicting push at node-c: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestConflict)
	if got := c.Registry.Resolve("mr513-1", testNow()); got.State != distregistry.ResolutionConflicting {
		t.Fatalf("conflicted record must be quarantined at node-c, got %+v", got)
	}

	// Unrelated records are unaffected by the quarantine.
	other := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr513-other", "node-a", 1))
	out, ref, err = pushRecords(t, b, peerAAtB, "", "", other)
	if err != nil || ref != nil {
		t.Fatalf("unrelated push: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)
	if got := b.Registry.Resolve("mr513-other", testNow()); got.State != distregistry.ResolutionValid {
		t.Fatalf("unrelated record must resolve valid, got %+v", got)
	}
}

// MR5-14 Recovery cannot create authority: after partition/recovery cycles
// at node-b and node-c, principals with no governance grants (nil) still
// cannot execute protected mesh operations — partition and recovery never
// manufacture permission.
func TestMR514NoAuthorityFromRecovery(t *testing.T) {
	h := newHarness(t)
	cl := mr5NewCluster(t, h)
	a, b, c := cl.a, cl.b, cl.c

	peerAAtB, _ := h.enrol(b, a, 48*time.Hour)
	peerAAtC, _ := h.enrol(c, a, 48*time.Hour)
	recA := publishOn(t, a, cl.nodeSecrets["node-a"], meshRecord("mr514-a", "node-a", 1))

	// Baseline: the enrolled peer with evaluated grants is admitted.
	out, ref, err := pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil || ref != nil {
		t.Fatalf("baseline push a→b: %v %v", ref, err)
	}
	mr5WantOutcomes(t, out, distregistry.IngestAdmitted)

	// A registered-but-never-enrolled principal holds a credential.
	phantomAtB, _ := h.registerPeer(b, "node-z", []string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch})

	// Partition both receiving nodes; during the partition the enrolled
	// peer's governance grants are withdrawn to nil.
	if err := b.Stop(); err != nil {
		t.Fatalf("stop node-b: %v", err)
	}
	if err := c.Stop(); err != nil {
		t.Fatalf("stop node-c: %v", err)
	}
	delete(h.grants, "peer-of-node-a")
	if err := b.Start(); err != nil {
		t.Fatalf("restart node-b: %v", err)
	}
	if err := c.Start(); err != nil {
		t.Fatalf("restart node-c: %v", err)
	}

	// The grants hook now grants nothing for the peer principal.
	if h.grants["peer-of-node-a"] != nil {
		t.Fatalf("peer-of-node-a must carry no governance grants after withdrawal")
	}

	// The enrolled peer without governance grants is refused at both
	// recovered boundaries: execution resolution fails closed.
	_, ref, err = pushRecords(t, b, peerAAtB, "", "", recA)
	if err != nil {
		t.Fatalf("push a→b after grant withdrawal and recovery: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "execution resolution refused")
	_, ref, err = pushRecords(t, c, peerAAtC, "", "", recA)
	if err != nil {
		t.Fatalf("push a→c after grant withdrawal and recovery: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "execution resolution refused")

	// The registered-but-unenrolled principal with valid grants is still
	// refused: enrolment state survived recovery intact.
	_, ref, err = pushRecords(t, b, phantomAtB, "", "", recA)
	if err != nil {
		t.Fatalf("phantom push after recovery: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "not an enrolled peer")
	if _, ok := b.Peer("node-z"); ok {
		t.Fatalf("a registered-but-unenrolled principal must never become a peer")
	}
	if p, ok := b.Peer("node-a"); !ok || p.PrincipalID != "peer-of-node-a" {
		t.Fatalf("enrolment state must survive recovery intact: %+v", p)
	}

	// The same phantom credential with nil grants is refused before
	// enrolment is even considered.
	delete(h.grants, "peer-of-node-z")
	_, ref, err = pushRecords(t, b, phantomAtB, "", "", recA)
	if err != nil {
		t.Fatalf("phantom push without grants: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "execution resolution refused")

	// A credential from no domain at all is unauthenticated.
	_, ref, err = pushRecords(t, b, "not-a-credential", "", "", recA)
	if err != nil {
		t.Fatalf("push with an unknown credential: %v", err)
	}
	mustMeshRefusal(t, ref, "unauthenticated", "")
}
