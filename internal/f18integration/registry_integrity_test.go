package f18integration

// RI5 — F18-5 integrated registry-integrity population. These cases exercise
// the accepted F18-4 distributed registry (internal/distregistry) and mesh
// (internal/mesh) together through their real exported boundaries — node
// publication, loopback synchronisation transport, store ingest, resolution
// and discovery — to prove that SHA-256 record integrity is never confused
// with publisher authenticity, that revision state is deterministic and
// anti-rollback, and that registry presence never confers execution
// authority (commission §8, TM4-02..06, TM4-09).
//
// Assertions mirror the accepted store-level F18-4 idioms (REG4-*, SYNC-*)
// recorded in internal/distregistry/distregistry_test.go; the mesh-level
// refusal vocabulary is the closed transport disposition set (unauthenticated,
// forbidden, bad-request, ...) plus the per-record exchange outcomes
// ADMITTED / DUPLICATE / STALE / CONFLICT / TERMINAL-REVOKED / REFUSED and
// the mesh-level REFUSED-PROVENANCE / REFUSED-POLICY.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/distregistry"
	"github.com/chorais/lattice/internal/mesh"
	"github.com/chorais/lattice/internal/store"
)

// outcomeProvenanceRefused is the mesh-level per-record outcome for a
// provenance check refusal (unexported in internal/mesh; the literal is the
// wire value of record).
const outcomeProvenanceRefused = "REFUSED-PROVENANCE"

// ri5MustOutcome asserts exactly one per-record exchange outcome of the
// expected deterministic disposition over the real mesh boundary.
func ri5MustOutcome(t *testing.T, out []mesh.ExchangeOutcome, ref *mesh.Refusal, err error, want, detailPart string) {
	t.Helper()
	if err != nil || ref != nil {
		t.Fatalf("expected per-record outcome %s, got refusal %v / err %v", want, ref, err)
	}
	if len(out) != 1 {
		t.Fatalf("expected exactly one exchange outcome, got %v", out)
	}
	if out[0].Outcome != want {
		t.Fatalf("expected outcome %s, got %+v", want, out[0])
	}
	if detailPart != "" && !strings.Contains(out[0].Detail, detailPart) {
		t.Fatalf("outcome detail %q does not mention %q", out[0].Detail, detailPart)
	}
}

// ri5NoRecord asserts that no record of the identity was admitted at the
// node's registry (the store refuses unknown identities with ET-2).
func ri5NoRecord(t *testing.T, n *mesh.Node, id string) {
	t.Helper()
	if _, err := n.Registry.Get(id); err == nil || !store.IsET2(err) {
		t.Fatalf("record %s must not exist at %s, got %v", id, n.NodeID(), err)
	}
}

// RI5-01 Governed registry publication succeeds: a record published through
// the real node boundary under the governance hooks of record carries a
// computed digest, preserves provenance, verifies on every read and resolves
// valid.
func TestRI501GovernedPublicationSucceeds(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	secret := h.provision(a)

	rec := meshRecord("ri5-01-1", "node-a", 1)
	got := publishOn(t, a, secret, rec)
	if got.Digest == "" || !got.VerifyDigest() {
		t.Fatalf("published record must carry a computed, verifying digest: %+v", got)
	}
	if got.Revision != 1 || got.State != distregistry.StateActive {
		t.Fatalf("published record must be revision 1 and active: %+v", got)
	}
	if got.PublisherNode != "node-a" || got.ID != "ri5-01-1" {
		t.Fatalf("publication must preserve provenance: %+v", got)
	}
	stored, err := a.Registry.Get("ri5-01-1")
	if err != nil || !stored.VerifyDigest() || stored.PublisherNode != "node-a" {
		t.Fatalf("stored record must verify and preserve provenance: %+v / %v", stored, err)
	}
	// CAPTURED OBSERVED BEHAVIOUR (possible material conflict, commission
	// §19): resolution at the publishing node itself returns UNTRUSTED.
	// PublisherTrusted is evaluated against peer enrolment (node.go
	// publisherTrusted) and a node is never its own enrolled peer, so the
	// publisher's own freshly governed record is excluded from active
	// resolution at the publisher. Captured exactly, never worked around;
	// reported for material-conflict review.
	if got := a.Registry.Resolve("ri5-01-1", testNow()); got.State != distregistry.ResolutionUntrusted {
		t.Fatalf("captured observed behaviour changed: publisher-local resolution returned %q, expected UNTRUSTED", got.State)
	}
}

// RI5-02 Unauthorised publication refused: a publisher node outside the
// registry policy allow-list, and a record type the policy does not admit,
// are both refused with typed ET-1 refusals and leave no record.
func TestRI502UnauthorisedPublicationRefused(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	z := h.newNode("node-z", nil)
	secretZ := h.provision(z)

	// node-z is outside the closed registry policy allow-list (a/b/c only).
	_, err := z.PublishRecord("principal-node-z", secretZ, meshRecord("ri5-02-1", "node-z", 1), testNow())
	mustET1(t, err, "publisher node outside the registry policy allow-list")
	ri5NoRecord(t, z, "ri5-02-1")

	// node-a is authorised for service records only; the node record type is
	// refused under the same governance hook.
	secretA := h.provision(a)
	typeRec := meshRecord("ri5-02-2", "node-a", 1)
	typeRec.RecordType = distregistry.TypeNode
	_, err = a.PublishRecord("principal-node-a", secretA, typeRec, testNow())
	mustET1(t, err, "record type outside the registry policy allow-list")
	ri5NoRecord(t, a, "ri5-02-2")
}

// RI5-03 MANDATORY SECURITY-NEGATIVE — a valid digest is not authenticity.
// A structurally valid record with a genuine SHA-256 digest whose publisher
// is unknown/unauthorised is refused (a) at local publication under the
// registry policy, and (b) at synchronisation where the provenance check
// refuses any record whose PublisherNode is not the presenting peer. Record
// integrity is never confused with publisher authenticity (TM4-05, TM4-06).
func TestRI503DigestIsNotAuthenticity(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	b := h.newNode("node-b", nil)
	secretA := h.provision(a)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, time.Hour)

	// (a) Local publication: genuine digest, unknown publisher.
	forged := meshRecord("ri5-03-1", "node-ghost", 1)
	forged.Digest = forged.ComputeDigest()
	if !forged.VerifyDigest() {
		t.Fatal("the forged record's digest must be genuine for this case to be meaningful")
	}
	_, err := a.PublishRecord("principal-node-a", secretA, forged, testNow())
	mustET1(t, err, "unknown publisher with a valid digest must be refused at publication")
	ri5NoRecord(t, a, "ri5-03-1")

	// (b) Synchronisation: the same digest-genuine record presented over the
	// mesh by an authenticated, enrolled peer is refused at the provenance
	// check and never admitted.
	out, ref, err := pushRecords(t, b, peerSecret, "", "", forged)
	if err != nil || ref != nil {
		t.Fatalf("push must reach the per-record provenance check: %v %v", ref, err)
	}
	if out[0].Outcome != outcomeProvenanceRefused {
		t.Fatalf("expected REFUSED-PROVENANCE, got %+v", out)
	}
	if got := b.Registry.Resolve("ri5-03-1", testNow()); got.State != distregistry.ResolutionUnknown {
		t.Fatalf("provenance-refused record must not be admitted, got %q", got.State)
	}

	// Store-level ingest facet: the receiving node's registry refuses the
	// unknown publisher directly (REG4-06 idiom) even from an authenticated
	// peer principal.
	out2, ierr := b.Registry.Ingest(distregistry.IngestOptions{
		Record: forged, AuthenticatedPeer: "peer-of-node-a", Now: testNow(),
	})
	if out2 != distregistry.IngestRefused || ierr == nil || !store.IsET1(ierr) {
		t.Fatalf("unknown-publisher ingest must refuse, got %v / %v", out2, ierr)
	}
	ri5NoRecord(t, b, "ri5-03-1")
}

// RI5-04 Invalid digest refused: a record whose content is tampered after
// the digest was computed fails verification and is refused at the mesh
// exchange and at the store ingest; the local publication boundary, for its
// part, never trusts a caller-supplied digest at all.
func TestRI504InvalidDigestRefused(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	b := h.newNode("node-b", nil)
	secretA := h.provision(a)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, time.Hour)

	got := publishOn(t, a, secretA, meshRecord("ri5-04-1", "node-a", 1))

	// Tamper with the record contents after the digest was computed.
	tampered := got
	tampered.Capabilities = []string{"cap:write"}
	if tampered.VerifyDigest() {
		t.Fatal("tampered record must fail digest verification")
	}

	// Mesh facet: the exchange refuses the tampered record per-record.
	out, ref, err := pushRecords(t, b, peerSecret, "", "", tampered)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestRefused), "integrity verification")
	if got := b.Registry.Resolve("ri5-04-1", testNow()); got.State != distregistry.ResolutionUnknown {
		t.Fatalf("tampered record must never be admitted, got %q", got.State)
	}

	// Store-level ingest facet mirrors the accepted SYNC-03 idiom.
	out2, ierr := b.Registry.Ingest(distregistry.IngestOptions{
		Record: tampered, AuthenticatedPeer: "peer-of-node-a", Now: testNow(),
	})
	if out2 != distregistry.IngestRefused || ierr == nil || !store.IsET1(ierr) {
		t.Fatalf("tampered ingest must refuse with a typed refusal, got %v / %v", out2, ierr)
	}
	ri5NoRecord(t, b, "ri5-04-1")

	// Publication boundary: a caller-supplied digest is ignored and
	// recomputed, so a bogus declared digest cannot smuggle content in.
	badPub := meshRecord("ri5-04-2", "node-a", 1)
	badPub.Digest = "00"
	got2 := publishOn(t, a, secretA, badPub)
	if got2.Digest == "00" || !got2.VerifyDigest() {
		t.Fatalf("publication must store the recomputed canonical digest: %+v", got2)
	}
}

// RI5-05 Expired record excluded from active resolution: a record with a
// short real TTL resolves valid before expiry and ResolutionExpired after
// the real clock passes it; discovery no longer surfaces it at either node.
func TestRI505ExpiredRecordExcludedFromResolution(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	b := h.newNode("node-b", nil)
	secretA := h.provision(a)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, time.Hour)

	rec := meshRecord("ri5-05-1", "node-a", 1)
	rec.ExpiresAt = testNow().Add(800 * time.Millisecond)
	got := publishOn(t, a, secretA, rec)

	out, ref, err := pushRecords(t, b, peerSecret, "", "", got)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestAdmitted), "")
	// Active resolution is asserted at the receiving node, where the
	// publisher is an enrolled peer. (At the publishing node itself the
	// record resolves UNTRUSTED — see the captured observation in RI5-01.)
	if got := b.Registry.Resolve("ri5-05-1", testNow()); got.State != distregistry.ResolutionValid {
		t.Fatalf("admitted record must resolve valid before expiry, got %q", got.State)
	}

	time.Sleep(1600 * time.Millisecond)

	for _, n := range []*mesh.Node{a, b} {
		if got := n.Registry.Resolve("ri5-05-1", testNow()); got.State != distregistry.ResolutionExpired {
			t.Fatalf("expired record must resolve expired at %s, got %q", n.NodeID(), got.State)
		}
		found, derr := n.Registry.Discover(distregistry.TypeService, "svc-node-a", testNow())
		if derr != nil || len(found) != 0 {
			t.Fatalf("expired record must not be discoverable at %s, got %v / %v", n.NodeID(), found, derr)
		}
	}
}

// RI5-06 Revoked record excluded from active resolution: local revocation
// through the registry lifecycle boundary resolves revoked and is excluded
// from discovery; the revocation then propagates by synchronisation as a
// higher revoked revision and holds at the receiving node. Anonymous
// lifecycle acts are refused.
func TestRI506RevokedRecordExcludedFromResolution(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	b := h.newNode("node-b", nil)
	secretA := h.provision(a)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, time.Hour)

	got := publishOn(t, a, secretA, meshRecord("ri5-06-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, peerSecret, "", "", got)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestAdmitted), "")

	if _, rerr := a.Registry.Revoke(distregistry.LifecycleOptions{ID: "ri5-06-1", Actor: "principal-node-a", Now: testNow()}); rerr != nil {
		t.Fatalf("revoke: %v", rerr)
	}
	if got := a.Registry.Resolve("ri5-06-1", testNow()); got.State != distregistry.ResolutionRevoked {
		t.Fatalf("revoked record must resolve revoked, got %q", got.State)
	}
	found, derr := a.Registry.Discover(distregistry.TypeService, "svc-node-a", testNow())
	if derr != nil || len(found) != 0 {
		t.Fatalf("revoked record must not be discoverable, got %v / %v", found, derr)
	}
	// Anonymous lifecycle acts are refused (attribution discipline).
	if _, aerr := a.Registry.Revoke(distregistry.LifecycleOptions{ID: "ri5-06-1", Actor: "", Now: testNow()}); aerr == nil || !store.IsET1(aerr) {
		t.Fatalf("anonymous lifecycle act must be refused, got %v", aerr)
	}

	// Revocation propagates: a higher revision advertising the revoked state
	// is admitted at the receiving node and excludes the record there.
	revoked := meshRecord("ri5-06-1", "node-a", 2)
	revoked.State = distregistry.StateRevoked
	revoked.Digest = revoked.ComputeDigest()
	out, ref, err = pushRecords(t, b, peerSecret, "", "", revoked)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestAdmitted), "")
	if got := b.Registry.Resolve("ri5-06-1", testNow()); got.State != distregistry.ResolutionRevoked {
		t.Fatalf("propagated revocation must exclude the record, got %q", got.State)
	}
	found, derr = b.Registry.Discover(distregistry.TypeService, "svc-node-a", testNow())
	if derr != nil || len(found) != 0 {
		t.Fatalf("propagated revocation must remove the record from discovery, got %v / %v", found, derr)
	}
}

// RI5-07 Duplicate publication handled deterministically: identical
// republication is idempotent locally, and a second identical
// synchronisation is the DUPLICATE outcome with no state change.
func TestRI507DuplicatePublicationDeterministic(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	b := h.newNode("node-b", nil)
	secretA := h.provision(a)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, time.Hour)

	rec := meshRecord("ri5-07-1", "node-a", 1)
	first := publishOn(t, a, secretA, rec)

	out, ref, err := pushRecords(t, b, peerSecret, "", "", first)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestAdmitted), "")
	out, ref, err = pushRecords(t, b, peerSecret, "", "", first)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestDuplicate), "")

	stored, gerr := b.Registry.Get("ri5-07-1")
	if gerr != nil || stored.Revision != 1 || stored.Digest != first.Digest || !stored.VerifyDigest() {
		t.Fatalf("duplicate synchronisation must effect nothing: %+v / %v", stored, gerr)
	}

	// GENUINE ACCEPTANCE ASSERTION — converted from the captured observed
	// behaviour under AUTHORITY-ECOS-F-18-F18-5-REGISTRY-DUPLICATE-
	// CORRECTIVE-RELEASE-01 (DUP-COR-01/DUPX-02; risk of record
	// LATTICE-F18-SEC-013). The captured observation — same-revision
	// republication through the real node boundary NOT idempotent under the
	// advancing process clock, the publisher's own live record quarantined
	// as CONFLICTING — was adjudicated by the Authority as a material
	// correctness defect, and the bounded Option B correction was authorised
	// and implemented in store.Publish (semantic-identical equal-revision
	// duplicate disposition before the PublishedAt re-stamp and digest
	// recompute). This assertion is the executed acceptance evidence: the
	// same-revision republication through the real node boundary under the
	// advancing process clock MUST now be idempotent, return the stored
	// record unchanged (original PublishedAt, digest and revision), and
	// leave the publisher's own record in valid active resolution.
	again, perr := a.PublishRecord("principal-node-a", secretA, rec, testNow())
	if perr != nil {
		t.Fatalf("same-revision republication through the node boundary must be idempotent under the advancing process clock (DUP-COR-02, LATTICE-F18-SEC-013): %v", perr)
	}
	if again.Digest != first.Digest || again.Revision != first.Revision || !again.PublishedAt.Equal(first.PublishedAt) || again.State != first.State {
		t.Fatalf("duplicate publication must return the stored record unchanged (DUP-COR-03/04): %+v vs %+v", again, first)
	}
	// DUP-COR-05: the publisher's own record must never be quarantined as
	// CONFLICTING by its own duplicate publication. The recorded fail-closed
	// observation of the F18-5 STOP return stands unchanged here: this
	// harness resolves a publisher-local record against the node's local
	// trust fabric, which yields the fail-closed UNTRUSTED outcome for own
	// records — adjudicated NOT MATERIAL (no contract requires VALID
	// locally; fail-closed, never silent). The corrective requirement is
	// precisely the absence of conflict quarantine.
	if got := a.Registry.Resolve("ri5-07-1", testNow()); got.State == distregistry.ResolutionConflicting {
		t.Fatalf("publisher's own record must never be quarantined by its own duplicate publication (DUP-COR-05, LATTICE-F18-SEC-013), resolved %q", got.State)
	}
	storedLocal, gerr := a.Registry.Get("ri5-07-1")
	if gerr != nil || storedLocal.Digest != first.Digest || storedLocal.Revision != first.Revision || !storedLocal.PublishedAt.Equal(first.PublishedAt) {
		t.Fatalf("duplicate publication must preserve the original stored record (DUP-COR-03/04): %+v / %v", storedLocal, gerr)
	}
	// Synchronisation remains idempotent after the duplicate publication
	// (DUPX-12 through the real boundary): the unchanged record is still the
	// DUPLICATE outcome on the peer and effects nothing there.
	out, ref, err = pushRecords(t, b, peerSecret, "", "", again)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestDuplicate), "")
	storedPeer, gerr := b.Registry.Get("ri5-07-1")
	if gerr != nil || storedPeer.Digest != first.Digest || storedPeer.Revision != first.Revision || !storedPeer.PublishedAt.Equal(first.PublishedAt) {
		t.Fatalf("peer record must effect nothing after duplicate publication: %+v / %v", storedPeer, gerr)
	}
}

// RI5-08 Stale revision rejected: revision 0 is schema-refused fail-closed,
// a newer revision is admitted, and a subsequent older revision is the STALE
// outcome at the mesh and a typed refusal at local publication — the stored
// revision remains the newer one (anti-rollback).
func TestRI508StaleRevisionRejected(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	b := h.newNode("node-b", nil)
	secretA := h.provision(a)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, time.Hour)

	rev1 := publishOn(t, a, secretA, meshRecord("ri5-08-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, peerSecret, "", "", rev1)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestAdmitted), "")

	// Revision 0 is outside the closed schema entirely: refused, never
	// silently degraded (observed behaviour; fail-closed, not stale).
	zero := meshRecord("ri5-08-1", "node-a", 1)
	zero.Revision = 0
	zero.Digest = zero.ComputeDigest()
	out, ref, err = pushRecords(t, b, peerSecret, "", "", zero)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestRefused), "revision")

	rev2 := publishOn(t, a, secretA, meshRecord("ri5-08-1", "node-a", 2))
	out, ref, err = pushRecords(t, b, peerSecret, "", "", rev2)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestAdmitted), "")

	// An older revision never replaces the newer accepted one.
	out, ref, err = pushRecords(t, b, peerSecret, "", "", rev1)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestStale), "")
	stored, gerr := b.Registry.Get("ri5-08-1")
	if gerr != nil || stored.Revision != 2 || stored.Digest != rev2.Digest {
		t.Fatalf("anti-rollback must preserve the newer revision: %+v / %v", stored, gerr)
	}
	// The same anti-rollback holds at local publication.
	if _, perr := a.PublishRecord("principal-node-a", secretA, rev1, testNow()); perr == nil || !store.IsET1(perr) {
		t.Fatalf("stale local publication must be refused, got %v", perr)
	}
}

// RI5-09 Equal-revision conflict quarantined: the same record identity at
// the SAME revision with different content, synchronised from two different
// trusted publishers, is the CONFLICT outcome; the record is excluded from
// active resolution and discovery, and the conflict evidence is preserved.
func TestRI509EqualRevisionConflictQuarantined(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	b := h.newNode("node-b", nil)
	c := h.newNode("node-c", nil)
	secretA := h.provision(a)
	secretC := h.provision(c)
	h.provision(b)
	peerSecretA, _ := h.enrol(b, a, time.Hour)
	peerSecretC, _ := h.enrol(b, c, time.Hour)

	recA := meshRecord("ri5-09-1", "node-a", 1)
	recA.Capabilities = []string{"cap:read"}
	gotA := publishOn(t, a, secretA, recA)
	out, ref, err := pushRecords(t, b, peerSecretA, "", "", gotA)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestAdmitted), "")

	recC := meshRecord("ri5-09-1", "node-c", 1)
	recC.Capabilities = []string{"cap:write"}
	gotC := publishOn(t, c, secretC, recC)
	out, ref, err = pushRecords(t, b, peerSecretC, "", "", gotC)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestConflict), "")

	res := b.Registry.Resolve("ri5-09-1", testNow())
	if res.State != distregistry.ResolutionConflicting {
		t.Fatalf("conflicted record must be excluded from active resolution, got %q", res.State)
	}
	if res.Record == nil || res.Record.Digest != gotC.Digest {
		t.Fatalf("conflict evidence must be preserved at resolution: %+v", res)
	}
	for _, subject := range []string{"svc-node-a", "svc-node-c"} {
		found, derr := b.Registry.Discover(distregistry.TypeService, subject, testNow())
		if derr != nil || len(found) != 0 {
			t.Fatalf("conflicted record must not be discoverable, got %v / %v", found, derr)
		}
	}
	if _, serr := os.Stat(filepath.Join(b.Registry.Root(), "conflicts", "ri5-09-1.json")); serr != nil {
		t.Fatalf("conflict evidence must be preserved on the evidence surface: %v", serr)
	}
}

// RI5-10 Revoked record cannot be resurrected: after terminal revocation
// propagates, an active advertisement at an older, equal or higher revision
// is refused (STALE) or quarantined (TERMINAL-REVOKED) and the record
// remains revoked.
func TestRI510RevokedRecordCannotResurrect(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	b := h.newNode("node-b", nil)
	secretA := h.provision(a)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, time.Hour)

	rev1 := publishOn(t, a, secretA, meshRecord("ri5-10-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, peerSecret, "", "", rev1)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestAdmitted), "")

	revoked := meshRecord("ri5-10-1", "node-a", 2)
	revoked.State = distregistry.StateRevoked
	revoked.Digest = revoked.ComputeDigest()
	out, ref, err = pushRecords(t, b, peerSecret, "", "", revoked)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestAdmitted), "")
	if got := b.Registry.Resolve("ri5-10-1", testNow()); got.State != distregistry.ResolutionRevoked {
		t.Fatalf("record must be revoked before the resurrection attempts, got %q", got.State)
	}

	// An active advertisement at a higher revision cannot resurrect.
	resurrect := meshRecord("ri5-10-1", "node-a", 3)
	resurrect.Digest = resurrect.ComputeDigest()
	out, ref, err = pushRecords(t, b, peerSecret, "", "", resurrect)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestTerminalRevoked), "")

	// An active advertisement at the equal revision cannot resurrect either.
	equal := meshRecord("ri5-10-1", "node-a", 2)
	equal.Digest = equal.ComputeDigest()
	out, ref, err = pushRecords(t, b, peerSecret, "", "", equal)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestTerminalRevoked), "")

	// A stale active revision is classified stale, never resurrecting.
	stale := meshRecord("ri5-10-1", "node-a", 1)
	stale.Digest = stale.ComputeDigest()
	out, ref, err = pushRecords(t, b, peerSecret, "", "", stale)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestStale), "")

	if got := b.Registry.Resolve("ri5-10-1", testNow()); got.State != distregistry.ResolutionRevoked {
		t.Fatalf("revoked record must remain revoked, got %q", got.State)
	}
}

// RI5-11 Discovery cannot create execution authority: a record is fully
// discoverable at the receiving node, but once the presenting peer
// principal's governance grants are stripped, every subsequent protected
// mesh operation is refused with the governance disposition — registry
// presence, peer trust and membership confer nothing (WS-B-3, TM4-09).
func TestRI511DiscoveryConfersNoAuthority(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	b := h.newNode("node-b", nil)
	secretA := h.provision(a)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, time.Hour)

	got := publishOn(t, a, secretA, meshRecord("ri5-11-1", "node-a", 1))
	out, ref, err := pushRecords(t, b, peerSecret, "", "", got)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestAdmitted), "")

	// Discovery succeeds under the peer's governed authority.
	found, fref, ferr := fetchRecords(t, b, peerSecret, distregistry.TypeService, "svc-node-a")
	if ferr != nil || fref != nil {
		t.Fatalf("discovery must succeed under governed authority: %v %v", fref, ferr)
	}
	if len(found) != 1 || found[0].ID != "ri5-11-1" {
		t.Fatalf("the record must be discoverable at the receiving node, got %v", found)
	}

	// Strip the peer principal's governance grants. Trust and registry
	// presence are unchanged; authority is gone.
	delete(h.grants, "peer-of-node-a")
	_, ref, err = pushRecords(t, b, peerSecret, "", "", got)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "execution resolution refused")
	_, fref, ferr = fetchRecords(t, b, peerSecret, distregistry.TypeService, "svc-node-a")
	if ferr != nil {
		t.Fatalf("fetch: %v", ferr)
	}
	mustMeshRefusal(t, fref, "forbidden", "execution resolution refused")
	if got := b.Registry.Resolve("ri5-11-1", testNow()); got.State != distregistry.ResolutionValid {
		t.Fatalf("the refused operation must not have touched registry state, got %q", got.State)
	}

	// Restoring governance restores the operation (and the refused push
	// effected nothing): the refusal was governance, not trust.
	h.grants["peer-of-node-a"] = []string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch}
	out, ref, err = pushRecords(t, b, peerSecret, "", "", got)
	ri5MustOutcome(t, out, ref, err, string(distregistry.IngestDuplicate), "")
}

// RI5-12 Unknown publisher fails closed: an unauthenticated presenter and a
// registered-but-never-enrolled peer principal are both refused with exact
// typed dispositions, and no record is admitted at the receiving node.
func TestRI512UnknownPublisherFailsClosed(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	b := h.newNode("node-b", nil)
	secretA := h.provision(a)
	h.provision(b)

	got := publishOn(t, a, secretA, meshRecord("ri5-12-1", "node-a", 1))

	// (a) A presenter holding no credential of the receiving node's domain.
	_, ref, err := pushRecords(t, b, "not-a-credential-of-node-b", "", "", got)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustMeshRefusal(t, ref, "unauthenticated", "")
	ri5NoRecord(t, b, "ri5-12-1")

	// (b) A peer registration principal that exists in the node's identity
	// domain but was never enrolled: authentication succeeds, enrolment does
	// not — unknown peers fail closed (TM4-17).
	ghostSecret, _ := h.registerPeer(b, "node-ghost", []string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch})
	ghost := meshRecord("ri5-12-2", "node-ghost", 1)
	ghost.Digest = ghost.ComputeDigest()
	_, ref, err = pushRecords(t, b, ghostSecret, "", "", ghost)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustMeshRefusal(t, ref, "forbidden", "unknown peers fail closed")
	ri5NoRecord(t, b, "ri5-12-2")

	// Store-level facet: ingest never runs unauthenticated (SYNC-02 idiom).
	out, ierr := b.Registry.Ingest(distregistry.IngestOptions{
		Record: got, AuthenticatedPeer: "", Now: testNow(),
	})
	if out != distregistry.IngestRefused || ierr == nil || !store.IsET1(ierr) {
		t.Fatalf("unauthenticated ingest must refuse, got %v / %v", out, ierr)
	}
}
