package distregistry

// F18-5 bounded corrective test population DUPX (DUPX-01..12), executed
// under AUTHORITY-ECOS-F-18-F18-5-REGISTRY-DUPLICATE-CORRECTIVE-RELEASE-01.
//
// The corrected defect (LATTICE-F18-SEC-013, reproduced during F18-5.3 as
// the F18-5 material conflict of record): a semantic-identical republication
// of a record at its existing revision was not idempotent under the
// advancing process clock — Publish re-stamped PublishedAt and recomputed
// the digest, so admitLocked quarantined the publisher's own live record as
// conflicting at equal revision. The bounded Option B correction dispositions
// semantic-identical equal-revision duplicates in Publish before the
// deterministic version rule, excluding only the server-generated fields
// whose values change solely because the publication was repeated.
//
// Every gate of the corrective instrument maps into this population:
//
//	DUP-COR-01  defect reproduced under an advancing clock (captured
//	            observation evidence of record; TestRI507 conversion)
//	DUP-COR-02  DUPX-01, DUPX-02
//	DUP-COR-03  DUPX-03
//	DUP-COR-04  DUPX-04, DUPX-05
//	DUP-COR-05  DUPX-06
//	DUP-COR-06  DUPX-07
//	DUP-COR-07  DUPX-08
//	DUP-COR-08  DUPX-09
//	DUP-COR-09  DUPX-10, DUPX-11
//	DUP-COR-10  REG4-07, RI5-07, SYNC-04 re-execution
//	DUP-COR-11  regression and preservation runs of record
//	DUP-COR-12  corrective evidence and risk-register reconciliation

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// dupAuditEvents reads the store's registry audit stream. The stream is
// closed static-detail JSONL written by the store itself.
func dupAuditEvents(t *testing.T, s *Store) []AuditEvent {
	t.Helper()
	raw, err := os.ReadFile(s.AuditPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatalf("read registry audit stream: %v", err)
	}
	var events []AuditEvent
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var e AuditEvent
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("decode audit event: %v", err)
		}
		events = append(events, e)
	}
	return events
}

func dupCountPublished(events []AuditEvent) int {
	n := 0
	for _, e := range events {
		if e.Op == "registry-publish" && e.Outcome == auditOutcomeAdmitted &&
			strings.Contains(e.Detail, "record published under governed authority") {
			n++
		}
	}
	return n
}

// dupSameRecord reports full record equality, field by field (Record
// contains a slice, so it is not comparable with ==).
func dupSameRecord(a, b Record) bool {
	return a.ID == b.ID && a.PublisherNode == b.PublisherNode &&
		a.SubjectID == b.SubjectID && a.RecordType == b.RecordType &&
		capabilitiesEqual(a.Capabilities, b.Capabilities) &&
		a.PublishedAt.Equal(b.PublishedAt) && a.ExpiresAt.Equal(b.ExpiresAt) &&
		a.Revision == b.Revision && a.TrustRef == b.TrustRef &&
		a.Digest == b.Digest && a.State == b.State
}

// DUPX-01 Identical duplicate under fixed clock is idempotent.
func TestDUPX01IdenticalDuplicateUnderFixedClockIdempotent(t *testing.T) {
	s := newTestStore(t)
	first := pub(t, s, rec("dupx-01-1", "node-a", "svc-alpha", TypeService))
	again, err := s.Publish(PublishOptions{Record: rec("dupx-01-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: matrixNow})
	if err != nil {
		t.Fatalf("identical duplicate under the fixed clock must be idempotent: %v", err)
	}
	if !dupSameRecord(again, first) {
		t.Fatalf("duplicate must return the stored record unchanged: %+v vs %+v", again, first)
	}
}

// DUPX-02 Identical duplicate under advancing clock is idempotent. This is
// the corrected defect surface: the republishing clock advances past the
// original publication instant, and the duplicate is still idempotent.
func TestDUPX02IdenticalDuplicateUnderAdvancingClockIdempotent(t *testing.T) {
	s := newTestStore(t)
	first := pub(t, s, rec("dupx-02-1", "node-a", "svc-alpha", TypeService))
	later := matrixNow.Add(9 * time.Hour)
	again, err := s.Publish(PublishOptions{Record: rec("dupx-02-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: later})
	if err != nil {
		t.Fatalf("identical duplicate under an advancing clock must be idempotent (LATTICE-F18-SEC-013): %v", err)
	}
	if !dupSameRecord(again, first) {
		t.Fatalf("advancing-clock duplicate must return the stored record unchanged: %+v vs %+v", again, first)
	}
	if got := s.Resolve("dupx-02-1", later); got.State != ResolutionValid {
		t.Fatalf("publisher's own record must remain valid, resolved %q", got.State)
	}
}

// DUPX-03 Original PublishedAt unchanged: the advancing-clock duplicate must
// not re-stamp the stored publication instant.
func TestDUPX03OriginalPublishedAtPreserved(t *testing.T) {
	s := newTestStore(t)
	first := pub(t, s, rec("dupx-03-1", "node-a", "svc-alpha", TypeService))
	later := matrixNow.Add(9 * time.Hour)
	if _, err := s.Publish(PublishOptions{Record: rec("dupx-03-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: later}); err != nil {
		t.Fatalf("duplicate publish: %v", err)
	}
	stored, err := s.Get("dupx-03-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !stored.PublishedAt.Equal(first.PublishedAt) {
		t.Fatalf("original PublishedAt must be preserved: %+v vs %+v", stored.PublishedAt, first.PublishedAt)
	}
	if !stored.PublishedAt.Equal(matrixNow) {
		t.Fatalf("stored PublishedAt must remain the original publication instant: %v", stored.PublishedAt)
	}
}

// DUPX-04 Original digest unchanged.
func TestDUPX04OriginalDigestPreserved(t *testing.T) {
	s := newTestStore(t)
	first := pub(t, s, rec("dupx-04-1", "node-a", "svc-alpha", TypeService))
	later := matrixNow.Add(9 * time.Hour)
	if _, err := s.Publish(PublishOptions{Record: rec("dupx-04-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: later}); err != nil {
		t.Fatalf("duplicate publish: %v", err)
	}
	stored, err := s.Get("dupx-04-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if stored.Digest != first.Digest || !stored.VerifyDigest() {
		t.Fatalf("original digest must be preserved and verify: %+v vs %+v", stored.Digest, first.Digest)
	}
}

// DUPX-05 Original revision unchanged.
func TestDUPX05OriginalRevisionPreserved(t *testing.T) {
	s := newTestStore(t)
	first := pub(t, s, rec("dupx-05-1", "node-a", "svc-alpha", TypeService))
	later := matrixNow.Add(9 * time.Hour)
	again, err := s.Publish(PublishOptions{Record: rec("dupx-05-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: later})
	if err != nil {
		t.Fatalf("duplicate publish: %v", err)
	}
	if again.Revision != first.Revision || again.Revision != 1 {
		t.Fatalf("original revision must be preserved: %+v vs %+v", again.Revision, first.Revision)
	}
}

// DUPX-06 No conflict record created by an identical duplicate.
func TestDUPX06NoConflictRecordCreated(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("dupx-06-1", "node-a", "svc-alpha", TypeService))
	later := matrixNow.Add(9 * time.Hour)
	if _, err := s.Publish(PublishOptions{Record: rec("dupx-06-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: later}); err != nil {
		t.Fatalf("duplicate publish: %v", err)
	}
	entries, err := os.ReadDir(s.conflictsPath())
	if err != nil {
		if !os.IsNotExist(err) {
			t.Fatalf("read conflicts: %v", err)
		}
	} else if len(entries) != 0 {
		t.Fatalf("identical duplicate must not create a conflict record, found %d", len(entries))
	}
	if got := s.Resolve("dupx-06-1", later); got.State != ResolutionValid {
		t.Fatalf("record must not be quarantined by its own duplicate, resolved %q", got.State)
	}
}

// DUPX-07 No duplicate audit/publication side effect: the stored record is
// not rewritten, exactly one publication event remains, and the duplicate is
// recorded as a suppression, never as a second publication.
func TestDUPX07NoDuplicatePublicationSideEffect(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("dupx-07-1", "node-a", "svc-alpha", TypeService))
	before, err := os.ReadFile(s.recordPath("dupx-07-1"))
	if err != nil {
		t.Fatalf("read stored record: %v", err)
	}
	later := matrixNow.Add(9 * time.Hour)
	if _, err := s.Publish(PublishOptions{Record: rec("dupx-07-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: later}); err != nil {
		t.Fatalf("duplicate publish: %v", err)
	}
	after, err := os.ReadFile(s.recordPath("dupx-07-1"))
	if err != nil {
		t.Fatalf("re-read stored record: %v", err)
	}
	if string(before) != string(after) {
		t.Fatal("identical duplicate must not rewrite the stored record")
	}
	events := dupAuditEvents(t, s)
	if n := dupCountPublished(events); n != 1 {
		t.Fatalf("exactly one publication event must exist, found %d", n)
	}
	suppressed := 0
	for _, e := range events {
		if e.Op == "registry-publish" && strings.Contains(e.Detail, "duplicate publication suppressed idempotently") {
			suppressed++
		}
	}
	if suppressed != 1 {
		t.Fatalf("duplicate suppression must be audited once, found %d", suppressed)
	}
}

// DUPX-08 Different content at equal revision conflicts: materially
// different governed content is never treated as identical.
func TestDUPX08DifferentContentAtEqualRevisionConflicts(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("dupx-08-1", "node-a", "svc-alpha", TypeService))
	later := matrixNow.Add(9 * time.Hour)
	clash := rec("dupx-08-1", "node-a", "svc-alpha", TypeService)
	clash.Capabilities = []string{"cap:write"}
	if _, err := s.Publish(PublishOptions{Record: clash, AuthenticatedPublisher: "principal-a", Now: later}); err == nil {
		t.Fatal("different content at equal revision must be quarantined as a conflict")
	} else {
		mustET1(t, err, "conflicting publication must be a typed refusal")
	}
	if got := s.Resolve("dupx-08-1", later); got.State != ResolutionConflicting {
		t.Fatalf("conflicting content must quarantine the record, resolved %q", got.State)
	}
}

// DUPX-09 Lower revision rejected: the stale-rejection rule is untouched by
// the correction.
func TestDUPX09LowerRevisionRejected(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("dupx-09-1", "node-a", "svc-alpha", TypeService))
	higher := rec("dupx-09-1", "node-a", "svc-alpha", TypeService)
	higher.Revision = 2
	pub(t, s, higher)
	stale := rec("dupx-09-1", "node-a", "svc-alpha", TypeService)
	stale.Revision = 1
	if _, err := s.Publish(PublishOptions{Record: stale, AuthenticatedPublisher: "principal-a", Now: matrixNow.Add(9 * time.Hour)}); err == nil {
		t.Fatal("lower revision must remain rejected")
	} else {
		mustET1(t, err, "stale publication must be a typed refusal")
	}
}

// DUPX-10 Revoked record cannot be resurrected: republishing against a
// locally revoked record is refused at every revision and the terminal
// revocation stands.
func TestDUPX10RevokedRecordNotResurrected(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("dupx-10-1", "node-a", "svc-alpha", TypeService))
	if _, err := s.Revoke(LifecycleOptions{ID: "dupx-10-1", Actor: "principal-a", Now: matrixNow}); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	// The pre-revocation body at its original revision is stale against the
	// revoked revision.
	if _, err := s.Publish(PublishOptions{Record: rec("dupx-10-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: matrixNow.Add(9 * time.Hour)}); err == nil {
		t.Fatal("revoked record must not be restorable by republication")
	} else {
		mustET1(t, err, "republication against revocation must be a typed refusal")
	}
	// A higher revision is refused outright: terminal revocation stands.
	resurrect := rec("dupx-10-1", "node-a", "svc-alpha", TypeService)
	resurrect.Revision = 3
	if _, err := s.Publish(PublishOptions{Record: resurrect, AuthenticatedPublisher: "principal-a", Now: matrixNow.Add(9 * time.Hour)}); err == nil {
		t.Fatal("higher-revision republication must not restore a revoked record")
	} else {
		mustET1(t, err, "terminal resurrection must be a typed refusal")
	}
	if got := s.Resolve("dupx-10-1", matrixNow.Add(9*time.Hour)); got.State != ResolutionRevoked {
		t.Fatalf("revocation must survive republication attempts, resolved %q", got.State)
	}
}

// DUPX-11 Withdrawn record cannot be republished: the withdrawn revision is
// terminal for the recorded body and republication of it is refused.
func TestDUPX11WithdrawnRecordNotRepublished(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("dupx-11-1", "node-a", "svc-alpha", TypeService))
	if _, err := s.Withdraw(LifecycleOptions{ID: "dupx-11-1", Actor: "principal-a", Now: matrixNow}); err != nil {
		t.Fatalf("withdraw: %v", err)
	}
	if _, err := s.Publish(PublishOptions{Record: rec("dupx-11-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: matrixNow.Add(9 * time.Hour)}); err == nil {
		t.Fatal("withdrawn record must not be republished")
	} else {
		mustET1(t, err, "republication against withdrawal must be a typed refusal")
	}
	if got := s.Resolve("dupx-11-1", matrixNow.Add(9*time.Hour)); got.State != ResolutionRevoked {
		t.Fatalf("withdrawal must survive the republication attempt, resolved %q", got.State)
	}
}

// DUPX-12 Synchronisation remains idempotent after duplicate publication:
// a republication that returns the stored record unchanged produces the
// DUPLICATE outcome on a peer that already accepted the record, and the
// peer's stored record effects nothing.
func TestDUPX12SynchronisationIdempotentAfterDuplicatePublication(t *testing.T) {
	a := newTestStore(t)
	b := newTestStore(t)
	body := rec("dupx-12-1", "node-a", "svc-alpha", TypeService)
	first := pub(t, a, body)
	out, err := b.Ingest(IngestOptions{Record: first, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if err != nil || out != IngestAdmitted {
		t.Fatalf("first ingest must be admitted, got %v / %v", out, err)
	}
	later := matrixNow.Add(9 * time.Hour)
	again, err := a.Publish(PublishOptions{Record: rec("dupx-12-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: later})
	if err != nil {
		t.Fatalf("duplicate publication must be idempotent: %v", err)
	}
	if !dupSameRecord(again, first) {
		t.Fatalf("duplicate publication must return the stored record unchanged: %+v vs %+v", again, first)
	}
	out, err = b.Ingest(IngestOptions{Record: again, AuthenticatedPeer: "peer-principal", Now: later})
	if err != nil || out != IngestDuplicate {
		t.Fatalf("synchronisation after duplicate publication must remain idempotent, got %v / %v", out, err)
	}
	peerStored, err := b.Get("dupx-12-1")
	if err != nil || !dupSameRecord(peerStored, first) {
		t.Fatalf("peer record must effect nothing: %+v / %v", peerStored, err)
	}
}
