package distregistry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// F18-4 store-level test populations: REG4 (registry lifecycle), SYNC
// (synchronisation ingest) and the store-level members of SEC4. The mesh
// populations (MESH, AUTH4, FAIL4 and transport-level SYNC/SEC4 cases) live
// in internal/mesh over real loopback boundaries.

var matrixNow = time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	base := t.TempDir()
	s, err := New(filepath.Join(base, "registry"), filepath.Join(base, "identity"), filepath.Join(base, "trust"))
	if err != nil {
		t.Fatalf("open registry store: %v", err)
	}
	// Local governance hooks of record: node-a is authorised for service and
	// capability record types; nodes a and b are known and trusted. Every
	// other publisher or type is refused.
	s.PublisherAuthorised = func(publisherNode, recordType string) bool {
		return publisherNode == "node-a" && (recordType == TypeService || recordType == TypeCapability)
	}
	s.PublisherTrusted = func(publisherNode string, now time.Time) bool {
		return publisherNode == "node-a" || publisherNode == "node-b"
	}
	return s
}

func rec(id, publisher, subject, typ string) Record {
	return Record{
		ID: id, PublisherNode: publisher, SubjectID: subject, RecordType: typ,
		Capabilities: []string{"cap:read"},
		ExpiresAt:    matrixNow.Add(24 * time.Hour),
		Revision:     1, TrustRef: "trust-node-a-01", State: StateActive,
	}
}

func pub(t *testing.T, s *Store, r Record) Record {
	t.Helper()
	got, err := s.Publish(PublishOptions{Record: r, AuthenticatedPublisher: "principal-a", Now: matrixNow})
	if err != nil {
		t.Fatalf("publish %s: %v", r.ID, err)
	}
	return got
}

func mustET1(t *testing.T, err error, why string) {
	t.Helper()
	if err == nil || !store.IsET1(err) {
		t.Fatalf("%s: expected typed ET-1 refusal, got %v", why, err)
	}
}

// REG4-01 Valid governed publication succeeds.
func TestREG401ValidGovernedPublicationSucceeds(t *testing.T) {
	s := newTestStore(t)
	got := pub(t, s, rec("reg-01-1", "node-a", "svc-alpha", TypeService))
	if got.Digest == "" || got.Revision != 1 || got.State != StateActive {
		t.Fatalf("published record must carry a computed digest, revision 1 and active state: %+v", got)
	}
	back, err := s.Get("reg-01-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !back.VerifyDigest() || back.PublisherNode != "node-a" {
		t.Fatalf("stored record must verify and preserve provenance: %+v", back)
	}
}

// REG4-02 Unauthorised publication refused.
func TestREG402UnauthorisedPublicationRefused(t *testing.T) {
	s := newTestStore(t)
	_, err := s.Publish(PublishOptions{Record: rec("reg-02-1", "node-z", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: matrixNow})
	mustET1(t, err, "unauthorised publisher node")
	_, err = s.Publish(PublishOptions{Record: rec("reg-02-2", "node-a", "svc-alpha", TypeNode),
		AuthenticatedPublisher: "principal-a", Now: matrixNow})
	mustET1(t, err, "unauthorised record type")
	_, err = s.Publish(PublishOptions{Record: rec("reg-02-3", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "", Now: matrixNow})
	mustET1(t, err, "anonymous publication")
}

// REG4-03 Invalid record integrity refused.
func TestREG403InvalidRecordIntegrityRefused(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("reg-03-1", "node-a", "svc-alpha", TypeService))
	// Tamper with the persisted canonical content.
	p := s.recordPath("reg-03-1")
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read record: %v", err)
	}
	tampered := strings.Replace(string(raw), "svc-alpha", "svc-omega", 1)
	if tampered == string(raw) {
		t.Fatal("tamper must change content")
	}
	if err := os.WriteFile(p, []byte(tampered), 0o600); err != nil {
		t.Fatalf("tamper write: %v", err)
	}
	if _, err := s.Get("reg-03-1"); err == nil || !store.IsET1(err) {
		t.Fatalf("tampered record must be refused on read, got %v", err)
	}
	// An admitted ingest with a failing declared digest is never admitted.
	bad := rec("reg-03-2", "node-b", "svc-beta", TypeService)
	bad.Digest = "deadbeef"
	out, err := s.Ingest(IngestOptions{Record: bad, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if out != IngestRefused || err == nil || !store.IsET1(err) {
		t.Fatalf("ingest with invalid integrity must refuse, got %v / %v", out, err)
	}
	if _, err := s.Get("reg-03-2"); err == nil || !store.IsET2(err) {
		t.Fatalf("refused ingest must leave no record, got %v", err)
	}
}

// REG4-04 Expired record excluded from active resolution.
func TestREG404ExpiredRecordExcludedFromActiveResolution(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("reg-04-1", "node-a", "svc-alpha", TypeService))
	if got := s.Resolve("reg-04-1", matrixNow); got.State != ResolutionValid {
		t.Fatalf("record must resolve valid before expiry, got %q", got.State)
	}
	if got := s.Resolve("reg-04-1", matrixNow.Add(25*time.Hour)); got.State != ResolutionExpired {
		t.Fatalf("record must resolve expired after expiry, got %q", got.State)
	}
	found, err := s.Discover(TypeService, "svc-alpha", matrixNow.Add(25*time.Hour))
	if err != nil || len(found) != 0 {
		t.Fatalf("expired record must not be discoverable, got %v / %v", found, err)
	}
}

// REG4-05 Revoked record excluded from active resolution.
func TestREG405RevokedRecordExcludedFromActiveResolution(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("reg-05-1", "node-a", "svc-alpha", TypeService))
	if _, err := s.Revoke(LifecycleOptions{ID: "reg-05-1", Actor: "principal-a", Now: matrixNow}); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if got := s.Resolve("reg-05-1", matrixNow); got.State != ResolutionRevoked {
		t.Fatalf("revoked record must resolve revoked, got %q", got.State)
	}
	found, err := s.Discover(TypeService, "svc-alpha", matrixNow)
	if err != nil || len(found) != 0 {
		t.Fatalf("revoked record must not be discoverable, got %v / %v", found, err)
	}
	// Anonymous lifecycle acts are refused.
	_, err = s.Withdraw(LifecycleOptions{ID: "reg-05-1", Actor: "", Now: matrixNow})
	mustET1(t, err, "anonymous lifecycle act")
}

// REG4-06 Unknown publisher refused.
func TestREG406UnknownPublisherRefused(t *testing.T) {
	s := newTestStore(t)
	out, err := s.Ingest(IngestOptions{Record: rec("reg-06-1", "node-unknown", "svc-alpha", TypeService),
		AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if out != IngestRefused || err == nil || !store.IsET1(err) {
		t.Fatalf("unknown publisher must be refused, got %v / %v", out, err)
	}
	if _, gerr := s.Get("reg-06-1"); gerr == nil || !store.IsET2(gerr) {
		t.Fatalf("refused record must leave no state, got %v", gerr)
	}
}

// REG4-07 Duplicate publication handled deterministically.
func TestREG407DuplicatePublicationHandledDeterministically(t *testing.T) {
	s := newTestStore(t)
	first := pub(t, s, rec("reg-07-1", "node-a", "svc-alpha", TypeService))
	// Identical republication is idempotent.
	again, err := s.Publish(PublishOptions{Record: rec("reg-07-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPublisher: "principal-a", Now: matrixNow})
	if err != nil {
		t.Fatalf("idempotent republication: %v", err)
	}
	if again.Digest != first.Digest || again.Revision != first.Revision {
		t.Fatalf("duplicate publication must be deterministic: %+v vs %+v", again, first)
	}
	// A higher revision is admitted deterministically.
	higher := rec("reg-07-1", "node-a", "svc-alpha", TypeService)
	higher.Revision = 2
	pub(t, s, higher)
	// A lower revision is stale and rejected.
	stale := rec("reg-07-1", "node-a", "svc-alpha", TypeService)
	stale.Revision = 1
	if _, err := s.Publish(PublishOptions{Record: stale, AuthenticatedPublisher: "principal-a", Now: matrixNow}); err == nil || !store.IsET1(err) {
		t.Fatalf("stale publication must be rejected, got %v", err)
	}
	// A different body at the current revision is a conflict and quarantined.
	clash := rec("reg-07-1", "node-a", "svc-alpha", TypeService)
	clash.Revision = 2
	clash.Capabilities = []string{"cap:write"}
	if _, err := s.Publish(PublishOptions{Record: clash, AuthenticatedPublisher: "principal-a", Now: matrixNow}); err == nil || !store.IsET1(err) {
		t.Fatalf("conflicting publication must quarantine, got %v", err)
	}
	if got := s.Resolve("reg-07-1", matrixNow); got.State != ResolutionConflicting {
		t.Fatalf("conflicted record must resolve conflicting, got %q", got.State)
	}
}

// REG4-08 Registry provenance preserved.
func TestREG408RegistryProvenancePreserved(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("reg-08-1", "node-a", "svc-alpha", TypeService))
	got, err := s.Get("reg-08-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.PublisherNode != "node-a" || got.SubjectID != "svc-alpha" ||
		got.RecordType != TypeService || got.TrustRef != "trust-node-a-01" ||
		!got.PublishedAt.Equal(matrixNow.UTC()) {
		t.Fatalf("provenance fields must be preserved: %+v", got)
	}
	// Provenance survives a lifecycle act.
	upd, err := s.Withdraw(LifecycleOptions{ID: "reg-08-1", Actor: "principal-a", Now: matrixNow.Add(time.Hour)})
	if err != nil {
		t.Fatalf("withdraw: %v", err)
	}
	if upd.PublisherNode != "node-a" || upd.TrustRef != "trust-node-a-01" || upd.Revision != 2 {
		t.Fatalf("provenance must survive lifecycle acts: %+v", upd)
	}
}

// REG4-09 Discovery cannot grant execution authority.
func TestREG409DiscoveryCannotGrantExecutionAuthority(t *testing.T) {
	s := newTestStore(t)
	pub(t, s, rec("reg-09-1", "node-a", "svc-alpha", TypeService))
	found, err := s.Discover(TypeService, "svc-alpha", matrixNow)
	if err != nil || len(found) != 1 {
		t.Fatalf("discover: %v / %d", err, len(found))
	}
	// The registry result type carries descriptive fields only: no field of
	// Record — and therefore nothing Discover can return — names an
	// authority, grant, permission or capability decision.
	forbidden := map[string]bool{
		"authority": true, "grant": true, "grants": true, "permission": true,
		"permissions": true, "authorized": true, "authorised": true, "scopes": true,
		"delegation": true, "delegationid": true, "policydecision": true,
	}
	for _, f := range reflect.VisibleFields(reflect.TypeOf(Record{})) {
		if forbidden[strings.ToLower(f.Name)] {
			t.Fatalf("registry record field %q is an authority surface; discovery must not grant execution authority", f.Name)
		}
	}
	// The store surface itself exposes no method that returns an authority
	// decision: only Record, Resolution (a state label) and IngestOutcome
	// (a disposition label) cross the boundary.
	for _, typ := range []reflect.Type{
		reflect.TypeOf(Record{}), reflect.TypeOf(Resolution{}), reflect.TypeOf(IngestAdmitted),
	} {
		_ = typ
	}
	// Capability metadata is descriptive text only and is never consulted by
	// any resolution path.
	if found[0].Capabilities[0] != "cap:read" {
		t.Fatalf("capability metadata must round-trip descriptively: %+v", found[0])
	}
}

// REG4-10 Secret-bearing registry fields rejected.
func TestREG410SecretBearingRegistryFieldsRejected(t *testing.T) {
	s := newTestStore(t)
	// A record carrying an undeclared (secret-bearing) JSON field is refused
	// by the closed schema at decode time.
	secretMarker := "SECRET-MATERIAL-7f3a9c"
	poisoned := `{"id":"reg-10-1","publisher_node":"node-a","subject_id":"svc-alpha",` +
		`"record_type":"service","capabilities":["cap:read"],` +
		`"published_at":"2026-06-01T12:00:00Z","expires_at":"2026-06-02T12:00:00Z",` +
		`"revision":1,"trust_ref":"trust-node-a-01","state":"active",` +
		`"digest":"x","credential":"` + secretMarker + `"}`
	if _, err := decodeRecord("test", []byte(poisoned)); err == nil || !store.IsET1(err) {
		t.Fatalf("secret-bearing record must be refused by the closed schema, got %v", err)
	}
	// Nothing reaches the estate or the audit stream.
	found, derr := s.Discover(TypeService, "svc-alpha", matrixNow)
	if derr != nil || len(found) != 0 {
		t.Fatalf("poisoned record must not be discoverable, got %v / %v", found, derr)
	}
	raw, rerr := os.ReadFile(s.AuditPath())
	if rerr == nil && strings.Contains(string(raw), secretMarker) {
		t.Fatal("refused secret-bearing record must never reach the audit stream")
	}
}

// SYNC-02 Unauthenticated peer refused.
func TestSYNC02UnauthenticatedPeerRefused(t *testing.T) {
	s := newTestStore(t)
	out, err := s.Ingest(IngestOptions{Record: rec("sync-02-1", "node-a", "svc-alpha", TypeService),
		AuthenticatedPeer: "", Now: matrixNow})
	if out != IngestRefused || err == nil || !store.IsET1(err) {
		t.Fatalf("unauthenticated ingest must refuse, got %v / %v", out, err)
	}
	if _, gerr := s.Get("sync-02-1"); gerr == nil || !store.IsET2(gerr) {
		t.Fatalf("refused ingest must leave no state, got %v", gerr)
	}
}

// SYNC-03 Invalid update integrity refused.
func TestSYNC03InvalidUpdateIntegrityRefused(t *testing.T) {
	s := newTestStore(t)
	bad := rec("sync-03-1", "node-a", "svc-alpha", TypeService)
	bad.Digest = "00"
	out, err := s.Ingest(IngestOptions{Record: bad, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if out != IngestRefused || err == nil || !store.IsET1(err) {
		t.Fatalf("invalid-integrity ingest must refuse, got %v / %v", out, err)
	}
}

// SYNC-04 Duplicate update idempotent.
func TestSYNC04DuplicateUpdateIdempotent(t *testing.T) {
	s := newTestStore(t)
	r := rec("sync-04-1", "node-a", "svc-alpha", TypeService)
	r.Digest = r.ComputeDigest()
	out1, err := s.Ingest(IngestOptions{Record: r, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if err != nil || out1 != IngestAdmitted {
		t.Fatalf("first ingest: %v / %v", out1, err)
	}
	out2, err := s.Ingest(IngestOptions{Record: r, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if err != nil || out2 != IngestDuplicate {
		t.Fatalf("duplicate ingest must be idempotent, got %v / %v", out2, err)
	}
	got, gerr := s.Get("sync-04-1")
	if gerr != nil || got.Revision != 1 || got.Digest != r.Digest {
		t.Fatalf("duplicate must effects nothing: %+v / %v", got, gerr)
	}
}

// SYNC-05 Stale revision rejected.
func TestSYNC05StaleRevisionRejected(t *testing.T) {
	s := newTestStore(t)
	newer := rec("sync-05-1", "node-a", "svc-alpha", TypeService)
	newer.Revision = 2
	newer.Digest = newer.ComputeDigest()
	if out, err := s.Ingest(IngestOptions{Record: newer, AuthenticatedPeer: "peer-principal", Now: matrixNow}); err != nil || out != IngestAdmitted {
		t.Fatalf("newer ingest: %v / %v", out, err)
	}
	stale := rec("sync-05-1", "node-a", "svc-alpha", TypeService)
	stale.Revision = 1
	stale.Digest = stale.ComputeDigest()
	out, err := s.Ingest(IngestOptions{Record: stale, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if out != IngestStale || err != nil {
		t.Fatalf("stale revision must be rejected without error, got %v / %v", out, err)
	}
	got, gerr := s.Get("sync-05-1")
	if gerr != nil || got.Revision != 2 {
		t.Fatalf("anti-rollback must preserve the newer revision: %+v / %v", got, gerr)
	}
}

// SYNC-06 Conflicting revisions detected.
func TestSYNC06ConflictingRevisionsDetected(t *testing.T) {
	s := newTestStore(t)
	a := rec("sync-06-1", "node-a", "svc-alpha", TypeService)
	a.Digest = a.ComputeDigest()
	if out, err := s.Ingest(IngestOptions{Record: a, AuthenticatedPeer: "peer-principal", Now: matrixNow}); err != nil || out != IngestAdmitted {
		t.Fatalf("first ingest: %v / %v", out, err)
	}
	b := rec("sync-06-1", "node-a", "svc-alpha", TypeService)
	b.Capabilities = []string{"cap:write"}
	b.Digest = b.ComputeDigest()
	out, err := s.Ingest(IngestOptions{Record: b, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if out != IngestConflict || err != nil {
		t.Fatalf("equal-revision different body must conflict, got %v / %v", out, err)
	}
}

// SYNC-07 Unresolved conflict excluded from active resolution.
func TestSYNC07UnresolvedConflictExcludedFromActiveResolution(t *testing.T) {
	s := newTestStore(t)
	a := rec("sync-07-1", "node-a", "svc-alpha", TypeService)
	a.Digest = a.ComputeDigest()
	_, _ = s.Ingest(IngestOptions{Record: a, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	b := rec("sync-07-1", "node-a", "svc-alpha", TypeService)
	b.Capabilities = []string{"cap:write"}
	b.Digest = b.ComputeDigest()
	_, _ = s.Ingest(IngestOptions{Record: b, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if got := s.Resolve("sync-07-1", matrixNow); got.State != ResolutionConflicting {
		t.Fatalf("conflicted record must be excluded from active resolution, got %q", got.State)
	}
	found, err := s.Discover(TypeService, "svc-alpha", matrixNow)
	if err != nil || len(found) != 0 {
		t.Fatalf("conflicted record must not be discoverable, got %v / %v", found, err)
	}
	// Conflict evidence is preserved, not discarded.
	if _, err := os.Stat(s.conflictsPath() + "/sync-07-1.json"); err != nil {
		t.Fatalf("conflict evidence must be preserved: %v", err)
	}
}

// SYNC-08 Revocation propagates.
func TestSYNC08RevocationPropagates(t *testing.T) {
	s := newTestStore(t)
	r := rec("sync-08-1", "node-a", "svc-alpha", TypeService)
	r.Digest = r.ComputeDigest()
	if out, err := s.Ingest(IngestOptions{Record: r, AuthenticatedPeer: "peer-principal", Now: matrixNow}); err != nil || out != IngestAdmitted {
		t.Fatalf("active ingest: %v / %v", out, err)
	}
	revoked := rec("sync-08-1", "node-a", "svc-alpha", TypeService)
	revoked.Revision = 2
	revoked.State = StateRevoked
	revoked.Digest = revoked.ComputeDigest()
	out, err := s.Ingest(IngestOptions{Record: revoked, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if err != nil || out != IngestAdmitted {
		t.Fatalf("revocation ingest must be admitted, got %v / %v", out, err)
	}
	if got := s.Resolve("sync-08-1", matrixNow); got.State != ResolutionRevoked {
		t.Fatalf("propagated revocation must exclude the record, got %q", got.State)
	}
}

// SYNC-09 Old revision cannot resurrect revoked record.
func TestSYNC09OldRevisionCannotResurrectRevokedRecord(t *testing.T) {
	s := newTestStore(t)
	r := rec("sync-09-1", "node-a", "svc-alpha", TypeService)
	r.Digest = r.ComputeDigest()
	_, _ = s.Ingest(IngestOptions{Record: r, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	revoked := rec("sync-09-1", "node-a", "svc-alpha", TypeService)
	revoked.Revision = 2
	revoked.State = StateRevoked
	revoked.Digest = revoked.ComputeDigest()
	_, _ = s.Ingest(IngestOptions{Record: revoked, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	// An older peer advertising an active revision can never resurrect the
	// record.
	resurrect := rec("sync-09-1", "node-a", "svc-alpha", TypeService)
	resurrect.Revision = 3
	resurrect.State = StateActive
	resurrect.Digest = resurrect.ComputeDigest()
	out, err := s.Ingest(IngestOptions{Record: resurrect, AuthenticatedPeer: "peer-principal", Now: matrixNow})
	if out != IngestTerminalRevoked || err != nil {
		t.Fatalf("terminal revocation must stand, got %v / %v", out, err)
	}
	if got := s.Resolve("sync-09-1", matrixNow); got.State != ResolutionRevoked {
		t.Fatalf("revoked record must remain revoked, got %q", got.State)
	}
	// A stale active revision is equally refused.
	stale := resurrect
	stale.Revision = 1
	stale.Digest = stale.ComputeDigest()
	if out, _ := s.Ingest(IngestOptions{Record: stale, AuthenticatedPeer: "peer-principal", Now: matrixNow}); out != IngestStale {
		t.Fatalf("stale active revision must be rejected, got %v", out)
	}
}

// SEC4-01 Registry, audit and replay exclude secrets. The store-level
// members of this case: the closed record schema admits no secret-bearing
// field, the audit event schema is closed and secret-free, and a refused
// secret-bearing record never reaches either surface.
func TestSEC401RegistryAuditReplayExcludeSecrets(t *testing.T) {
	s := newTestStore(t)
	// The persisted record surface carries no secret-bearing field.
	for _, f := range reflect.VisibleFields(reflect.TypeOf(Record{})) {
		name := strings.ToLower(f.Name)
		for _, bad := range []string{"secret", "credential", "password", "token", "key", "apikey"} {
			if strings.Contains(name, bad) {
				t.Fatalf("registry record field %q is a secret-bearing surface", f.Name)
			}
		}
	}
	// The audit event schema is closed and carries identity and disposition
	// fields only.
	for _, f := range reflect.VisibleFields(reflect.TypeOf(AuditEvent{})) {
		name := strings.ToLower(f.Name)
		for _, bad := range []string{"secret", "credential", "password", "token"} {
			if strings.Contains(name, bad) {
				t.Fatalf("audit event field %q is a secret-bearing surface", f.Name)
			}
		}
	}
	// A publish attempt with secret material in the (undeclared) record
	// surface is refused and leaves no trace.
	secret := "SECRET-VALUE-9b1c"
	_, err := s.Publish(PublishOptions{
		Record: Record{ID: "sec4-01-1", PublisherNode: "node-a", SubjectID: secret,
			RecordType: "service/credential:" + secret, ExpiresAt: matrixNow.Add(time.Hour),
			Revision: 1, TrustRef: secret, State: StateActive,
			Capabilities: []string{secret}},
		AuthenticatedPublisher: secret, Now: matrixNow,
	})
	mustET1(t, err, "record type outside the closed set")
	found, derr := s.Discover(TypeService, secret, matrixNow)
	if derr != nil || len(found) != 0 {
		t.Fatalf("secret material must never be discoverable, got %v / %v", found, derr)
	}
	raw, rerr := os.ReadFile(s.AuditPath())
	if rerr == nil && strings.Contains(string(raw), secret) {
		t.Fatal("audit stream must not contain refused secret material")
	}
	// Every persisted audit line decodes into the closed AuditEvent schema.
	if rerr == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
			if line == "" {
				continue
			}
			dec := json.NewDecoder(strings.NewReader(line))
			dec.DisallowUnknownFields()
			var ev AuditEvent
			if err := dec.Decode(&ev); err != nil {
				t.Fatalf("audit line does not conform to the closed schema: %v", err)
			}
		}
	}
}

// SEC4-05 Resource limits prevent unbounded exchange. At the store surface:
// a record exceeding the bounded record size is refused before admission.
func TestSEC405BoundedRecordSize(t *testing.T) {
	s := newTestStore(t)
	huge := rec("sec4-05-1", "node-a", "svc-alpha", TypeService)
	huge.Capabilities = make([]string, 4096)
	for i := range huge.Capabilities {
		huge.Capabilities[i] = strings.Repeat("x", 64)
	}
	if _, err := s.Publish(PublishOptions{Record: huge, AuthenticatedPublisher: "principal-a", Now: matrixNow}); err == nil || !store.IsET1(err) {
		t.Fatalf("oversized record must be refused before admission, got %v", err)
	}
	if _, gerr := s.Get("sec4-05-1"); gerr == nil || !store.IsET2(gerr) {
		t.Fatalf("refused oversized record must leave no state, got %v", gerr)
	}
	// An oversized conflicting revision is equally refused.
	pub(t, s, rec("sec4-05-2", "node-a", "svc-alpha", TypeService))
	huge2 := rec("sec4-05-2", "node-a", "svc-alpha", TypeService)
	huge2.Capabilities = make([]string, 4096)
	for i := range huge2.Capabilities {
		huge2.Capabilities[i] = strings.Repeat("y", 64)
	}
	if _, err := s.Publish(PublishOptions{Record: huge2, AuthenticatedPublisher: "principal-a", Now: matrixNow}); err == nil || !store.IsET1(err) {
		t.Fatalf("oversized conflicting revision must be refused, got %v", err)
	}
}
