package distregistry

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// Storage-layout and permission constants. Registry state is isolated under
// its own root and carries restrictive permissions, consistent with the
// F18-2/F18-3 posture.
const (
	recordsDir    = "records"
	conflictsDir  = "conflicts"
	auditDir      = "audit"
	auditFile     = "registry.jsonl"
	dirPerm       = 0o700
	filePerm      = 0o600
	maxRecordSize = 64 << 10 // bounded record size (TM4-13)
)

// AuditEvent is the registry audit event. The field set is CLOSED and
// accepts no secret material (SEC4-01, commission F18-4-AC-24).
type AuditEvent struct {
	At      time.Time `json:"at"`
	Op      string    `json:"op"`
	Outcome string    `json:"outcome"`
	// RecordID identifies the record concerned, never its content.
	RecordID string `json:"record_id,omitempty"`
	// PublisherNode is the node-qualified publisher; node identity is not
	// secret material.
	PublisherNode string `json:"publisher_node,omitempty"`
	// Revision is the record revision involved.
	Revision int `json:"revision,omitempty"`
	// Detail is a closed static detail string.
	Detail string `json:"detail,omitempty"`
}

const (
	auditOutcomeAdmitted = "admitted"
	auditOutcomeRefused  = "refused"
	auditOutcomeQuarant  = "quarantined"
)

// Store is the local distributed-registry lifecycle surface for one node.
// Publication is governed, integrity is verified, resolution distinguishes
// states without silent fallback, and revocation is terminal.
type Store struct {
	root string
	mu   sync.Mutex

	// PublisherAuthorised is the governance hook of record: it decides
	// whether a publisher node is authorised to publish a record type.
	// It arrives from local governance evaluation (WS-B-3), never from
	// registry state. A nil hook authorises nothing.
	PublisherAuthorised func(publisherNode, recordType string) bool

	// PublisherTrusted decides whether a publishing node identity is
	// known and trusted by this node at the declared instant. It is
	// evaluated against the local trust fabric, never against a
	// peer-asserted statement. A nil hook trusts nothing.
	PublisherTrusted func(publisherNode string, now time.Time) bool
}

// New constructs a registry store at root. The root must not be co-located
// with an identity or trust-fabric root: registry state stays separate from
// credentials, governance authority and knowledge storage (commission §10-A
// storage boundary).
func New(root string, identityRoot, trustRoot string) (*Store, error) {
	const op = "registry-new"
	if strings.TrimSpace(root) == "" {
		return nil, store.ET1(op, "F18-4-REGISTRY-ROOT", "Root", "the registry root is undeclared: there is no implicit default storage root and construction fails closed")
	}
	if coLocated(root, identityRoot) || coLocated(root, trustRoot) {
		return nil, store.ET1(op, "F18-4-REGISTRY-ROOT", "Root",
			"the registry root is co-located with an identity or trust-fabric root: registry state must remain separate from credential and governance storage")
	}
	for _, d := range []string{root, filepath.Join(root, recordsDir), filepath.Join(root, conflictsDir), filepath.Join(root, auditDir)} {
		if err := os.MkdirAll(d, dirPerm); err != nil {
			return nil, store.ET1(op, "F18-4-REGISTRY-ROOT", "Root", "registry root is not creatable: "+err.Error())
		}
	}
	return &Store{root: root}, nil
}

// Root exposes the registry storage root (observability; not a secret).
func (s *Store) Root() string { return s.root }

// AuditPath exposes the registry audit stream path (evidence surface).
func (s *Store) AuditPath() string { return filepath.Join(s.root, auditDir, auditFile) }

// PublishOptions carries the governed publication request.
type PublishOptions struct {
	// Record is the record body. Digest is computed by the store; a
	// caller-supplied digest is ignored and recomputed, so the stored
	// digest is always the verified canonical one.
	Record Record
	// AuthenticatedPublisher is the authenticated principal that presents
	// the publication. It must have been verified upstream through the
	// identity boundary of record; an empty value is refused. Identity is
	// never inferred from a record or a peer assertion.
	AuthenticatedPublisher string
	// Now is the declared evaluation instant.
	Now time.Time
}

// Publish admits a record through the governed publication boundary. The
// publication requires: an authenticated publisher (verified upstream),
// a governance-authorised publisher/record-type pair, an unexpired record
// and a declared evaluation instant. Publication creates information only —
// it returns no authority and grants no capability (REG4-09).
func (s *Store) Publish(opts PublishOptions) (Record, error) {
	const op = "registry-publish"
	if opts.Now.IsZero() {
		return Record{}, store.ET1(op, "F18-4-REGISTRY-NOW", "Now", "publication requires a declared evaluation instant")
	}
	if strings.TrimSpace(opts.AuthenticatedPublisher) == "" {
		return Record{}, store.ET1(op, "F18-4-REGISTRY-AUTH", "AuthenticatedPublisher",
			"publication requires an authenticated publisher verified through the identity boundary; anonymous or inferred publication is refused (REG4-02, TM4-01)")
	}
	r := opts.Record
	r.PublishedAt = opts.Now.UTC()
	if r.Revision < 1 {
		r.Revision = 1
	}
	if r.State == "" {
		r.State = StateActive
	}
	if err := r.validate(op); err != nil {
		return Record{}, err
	}
	if !r.ExpiresAt.After(r.PublishedAt) {
		return Record{}, store.ET1(op, "F18-4-REGISTRY-EXPIRY", "ExpiresAt", "record expiry must lie after the publication instant")
	}
	if r.State != StateActive {
		return Record{}, store.ET1(op, "F18-4-REGISTRY-STATE", "State", "publication admits active records only; withdrawal and revocation are governed lifecycle acts")
	}
	if !r.ExpiresAt.After(opts.Now) {
		return Record{}, store.ET1(op, "F18-4-REGISTRY-EXPIRY", "ExpiresAt", "an expired record is refused publication; expired records are never admissible (REG4-04)")
	}
	if s.PublisherAuthorised == nil || !s.PublisherAuthorised(r.PublisherNode, r.RecordType) {
		s.audit(opts.Now, op, auditOutcomeRefused, r.ID, r.PublisherNode, r.Revision, "publication refused: publisher is not governance-authorised for the record type")
		return Record{}, store.ET1(op, "F18-4-REGISTRY-AUTH", "PublisherNode",
			"publication refused: the publisher node is not authorised for this record type under local governance (REG4-02)")
	}
	r.Digest = r.ComputeDigest()

	s.mu.Lock()
	defer s.mu.Unlock()
	existing, err := s.read(r.ID)
	if err == nil {
		// Deterministic duplicate handling (REG4-07): an identical
		// republication at the same revision is idempotent; a lower
		// revision is stale and rejected; a different body at the same
		// revision is a conflict and quarantined.
		//
		// Bounded corrective disposition (Option B,
		// AUTHORITY-ECOS-F-18-F18-5-REGISTRY-DUPLICATE-CORRECTIVE-RELEASE-01,
		// LATTICE-F18-SEC-013): semantic identity is evaluated against the
		// stored record BEFORE the deterministic version rule, excluding only
		// the server-generated fields whose values change solely because the
		// publication was repeated — the publication instant (re-stamped
		// above from the declared evaluation instant) and the derived
		// digest. A semantic-identical equal-revision republication is
		// idempotent under any process clock: the stored record is returned
		// unchanged, with its original PublishedAt, digest and revision, and
		// no conflict or publication rewrite occurs. Materially different
		// governed content and terminal states never match and still fall
		// through to the deterministic rule below (stale rejection, equal
		// revision conflict quarantine, terminal protections).
		if existing.Revision == r.Revision && semanticBodyEqual(r, existing) {
			s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeAdmitted, RecordID: existing.ID, PublisherNode: existing.PublisherNode, Revision: existing.Revision, Detail: "duplicate publication suppressed idempotently: semantic-identical equal-revision republication returns the stored record unchanged"})
			return existing, nil
		}
		return s.admitLocked(r, existing, op, opts.Now)
	}
	if err := s.write(r); err != nil {
		return Record{}, err
	}
	s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeAdmitted, RecordID: r.ID, PublisherNode: r.PublisherNode, Revision: r.Revision, Detail: "record published under governed authority"})
	return r, nil
}

// semanticBodyEqual reports whether two records carry the same governed
// content under the accepted record contract. Only the server-generated
// fields whose values change solely because a publication was repeated are
// excluded from the comparison: the publication instant (re-stamped by
// Publish from the declared evaluation instant) and the digest (derived
// from the canonical content). Every governed field must match exactly —
// identity, publishing node, subject, record type, capabilities, expiry,
// revision, trust provenance and state — so materially different
// capabilities, subject identities, trust references or states are never
// treated as identical (DUP-COR-02..07).
func semanticBodyEqual(a, b Record) bool {
	return a.ID == b.ID &&
		a.PublisherNode == b.PublisherNode &&
		a.SubjectID == b.SubjectID &&
		a.RecordType == b.RecordType &&
		capabilitiesEqual(a.Capabilities, b.Capabilities) &&
		a.ExpiresAt.Equal(b.ExpiresAt) &&
		a.Revision == b.Revision &&
		a.TrustRef == b.TrustRef &&
		a.State == b.State
}

// capabilitiesEqual compares declared capability metadata. A nil and an
// empty declaration are the same capability set; order is significant, as
// the declared sequence is part of the canonical digested content.
func capabilitiesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Get returns a record by identity. The digest is verified on every read; a
// tampered record is refused, never delivered (REG4-03, TM4-02).
func (s *Store) Get(id string) (Record, error) {
	const op = "registry-get"
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.read(id)
	if err != nil {
		return Record{}, err
	}
	if !r.VerifyDigest() {
		return Record{}, store.ET1(op, "F18-4-REGISTRY-INTEGRITY", "Digest",
			"record "+quote(id)+" failed integrity verification and is refused (REG4-03, TM4-02)")
	}
	return r, nil
}

// ResolutionState is the typed resolution outcome. Resolution distinguishes
// states and never silently falls back to a less trusted source
// (commission §10-B resolution rule).
type ResolutionState string

const (
	ResolutionValid       ResolutionState = "VALID"
	ResolutionUnknown     ResolutionState = "UNKNOWN"
	ResolutionExpired     ResolutionState = "EXPIRED"
	ResolutionRevoked     ResolutionState = "REVOKED"
	ResolutionConflicting ResolutionState = "CONFLICTING"
	ResolutionUntrusted   ResolutionState = "UNTRUSTED"
	// ResolutionUnavailable is produced by the mesh exchange path when a
	// remote registry source cannot be reached; a local resolution never
	// fabricates availability.
	ResolutionUnavailable ResolutionState = "UNAVAILABLE"
)

// Resolution is the typed result of resolving a record identity.
type Resolution struct {
	State ResolutionState
	// Record is the record evidence where one exists locally. It is
	// populated for expired, revoked and conflicting records too:
	// resolution is honest about what it saw. It is nil for unknown.
	Record *Record
}

// Resolve resolves a record identity at the declared instant. Ordering is
// deterministic: conflicting quarantine first (a conflicted record is never
// resolvable), then terminal revocation, then expiry, then trust evaluation
// of the publisher, then validity.
func (s *Store) Resolve(id string, now time.Time) Resolution {
	const op = "registry-resolve"
	if now.IsZero() {
		return Resolution{State: ResolutionUnavailable}
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if conflicted, ok := s.readConflict(id); ok {
		return Resolution{State: ResolutionConflicting, Record: &conflicted}
	}
	r, err := s.read(id)
	if err != nil {
		return Resolution{State: ResolutionUnknown}
	}
	if !r.VerifyDigest() {
		// A locally tampered record is not trusted evidence.
		return Resolution{State: ResolutionUntrusted, Record: &r}
	}
	if r.State == StateRevoked {
		return Resolution{State: ResolutionRevoked, Record: &r}
	}
	if r.State == StateWithdrawn {
		return Resolution{State: ResolutionRevoked, Record: &r}
	}
	if !r.ExpiresAt.After(now) {
		return Resolution{State: ResolutionExpired, Record: &r}
	}
	if s.PublisherTrusted != nil && !s.PublisherTrusted(r.PublisherNode, now) {
		return Resolution{State: ResolutionUntrusted, Record: &r}
	}
	return Resolution{State: ResolutionValid, Record: &r}
}

// LifecycleOptions carries a withdrawal or revocation act.
type LifecycleOptions struct {
	// ID is the record identity.
	ID string
	// Actor is the attributed principal performing the act; empty actors
	// are refused (attribution discipline, F18-2-AC-09 lineage).
	Actor string
	// Now is the declared evaluation instant.
	Now time.Time
}

// Withdraw marks a record withdrawn. Withdrawal is a governed act performed
// by the record's own publisher node; it supersedes the active revision.
func (s *Store) Withdraw(opts LifecycleOptions) (Record, error) {
	return s.lifecycle("registry-withdraw", opts, StateWithdrawn, "record withdrawn by its publisher")
}

// Revoke marks a record revoked. Revocation is terminal: the record never
// returns to active resolution, whatever a peer later advertises.
func (s *Store) Revoke(opts LifecycleOptions) (Record, error) {
	return s.lifecycle("registry-revoke", opts, StateRevoked, "record revoked; revocation is terminal")
}

func (s *Store) lifecycle(op string, opts LifecycleOptions, state, detail string) (Record, error) {
	if strings.TrimSpace(opts.Actor) == "" {
		return Record{}, store.ET1(op, "F18-4-REGISTRY-ACTOR", "Actor", "a lifecycle act is attributed to an acting principal")
	}
	if opts.Now.IsZero() {
		return Record{}, store.ET1(op, "F18-4-REGISTRY-NOW", "Now", "a lifecycle act requires a declared evaluation instant")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.read(opts.ID)
	if err != nil {
		return Record{}, err
	}
	if !r.VerifyDigest() {
		return Record{}, store.ET1(op, "F18-4-REGISTRY-INTEGRITY", "Digest", "record failed integrity verification; lifecycle act refused")
	}
	if r.State == StateRevoked {
		return Record{}, store.ET1(op, "F18-4-REGISTRY-STATE", "State", "revocation is terminal; the record is already revoked")
	}
	if r.State == state {
		// Idempotent lifecycle act: same terminal state, no revision
		// inflation, no duplicated effect.
		return r, nil
	}
	r.State = state
	r.Revision++
	r.Digest = r.ComputeDigest()
	if err := s.write(r); err != nil {
		return Record{}, err
	}
	s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: op, Outcome: auditOutcomeAdmitted, RecordID: r.ID, PublisherNode: r.PublisherNode, Revision: r.Revision, Detail: detail})
	return r, nil
}

// Discover returns the records matching a declared type (and, optionally, a
// subject) that are VALID at the declared instant. Discovery returns
// information, never authority: the result type carries records only and no
// caller can obtain a permission from it (REG4-09, TM4-09).
func (s *Store) Discover(recordType, subjectID string, now time.Time) ([]Record, error) {
	const op = "registry-discover"
	if now.IsZero() {
		return nil, store.ET1(op, "F18-4-REGISTRY-NOW", "Now", "discovery requires a declared evaluation instant")
	}
	switch recordType {
	case TypeService, TypeCapability, TypeNode:
	default:
		return nil, store.ET1(op, "F18-4-REGISTRY-TYPE", "RecordType", "discovery requires a declared record type from the closed set")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Conflict-quarantined records are excluded from active resolution
	// everywhere, discovery included (SYNC-07, commission §10-B).
	quarantined, err := os.ReadDir(s.conflictsPath())
	if err != nil {
		return nil, store.ET1(op, "F18-4-REGISTRY-ROOT", "Root", "registry conflict estate is not readable: "+err.Error())
	}
	conflicted := make(map[string]bool, len(quarantined))
	for _, ce := range quarantined {
		if !ce.IsDir() && strings.HasSuffix(ce.Name(), ".json") {
			conflicted[strings.TrimSuffix(ce.Name(), ".json")] = true
		}
	}
	entries, err := os.ReadDir(s.recordsPath())
	if err != nil {
		return nil, store.ET1(op, "F18-4-REGISTRY-ROOT", "Root", "registry estate is not readable: "+err.Error())
	}
	var out []Record
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		r, err := s.read(strings.TrimSuffix(e.Name(), ".json"))
		if err != nil {
			continue
		}
		if !r.VerifyDigest() {
			continue
		}
		if conflicted[r.ID] {
			continue
		}
		if r.RecordType != recordType || (subjectID != "" && r.SubjectID != subjectID) {
			continue
		}
		res := s.resolveLocked(r, now)
		if res == ResolutionValid {
			out = append(out, r)
		}
	}
	return out, nil
}

// resolveLocked classifies a record at now, given it has already passed
// digest verification.
func (s *Store) resolveLocked(r Record, now time.Time) ResolutionState {
	if r.State == StateRevoked || r.State == StateWithdrawn {
		return ResolutionRevoked
	}
	if !r.ExpiresAt.After(now) {
		return ResolutionExpired
	}
	if s.PublisherTrusted != nil && !s.PublisherTrusted(r.PublisherNode, now) {
		return ResolutionUntrusted
	}
	return ResolutionValid
}

func (s *Store) recordsPath() string   { return filepath.Join(s.root, recordsDir) }
func (s *Store) conflictsPath() string { return filepath.Join(s.root, conflictsDir) }

func (s *Store) recordPath(id string) string { return filepath.Join(s.recordsPath(), id+".json") }

func (s *Store) write(r Record) error {
	b, err := json.Marshal(r)
	if err != nil {
		return store.ET1("registry-write", "F18-4-REGISTRY-SCHEMA", "Record", "record is not serialisable: "+err.Error())
	}
	if len(b) > maxRecordSize {
		return store.ET1("registry-write", "F18-4-REGISTRY-BOUNDS", "Record", "record exceeds the bounded record size and is refused before admission (TM4-13, SEC4-05)")
	}
	if err := os.WriteFile(s.recordPath(r.ID), b, filePerm); err != nil {
		return store.ET1("registry-write", "F18-4-REGISTRY-ROOT", "Root", "record is not persistable: "+err.Error())
	}
	return nil
}

func (s *Store) read(id string) (Record, error) {
	raw, err := os.ReadFile(s.recordPath(id))
	if err != nil {
		if os.IsNotExist(err) {
			return Record{}, store.ET2("registry-read", "no record "+quote(id)+" is recorded")
		}
		return Record{}, store.ET1("registry-read", "F18-4-REGISTRY-ROOT", "Root", "record is not readable: "+err.Error())
	}
	if len(raw) > maxRecordSize {
		return Record{}, store.ET1("registry-read", "F18-4-REGISTRY-BOUNDS", "Record", "record exceeds the bounded record size and is refused (TM4-13)")
	}
	return decodeRecord("registry-read", raw)
}

func (s *Store) readConflict(id string) (Record, bool) {
	raw, err := os.ReadFile(filepath.Join(s.conflictsPath(), id+".json"))
	if err != nil {
		return Record{}, false
	}
	r, err := decodeRecord("registry-read", raw)
	if err != nil {
		return Record{}, false
	}
	return r, true
}

func coLocated(a, b string) bool {
	if strings.TrimSpace(b) == "" {
		return false
	}
	return isWithin(a, b) || isWithin(b, a)
}

func isWithin(candidate, dir string) bool {
	cand, err := filepath.Abs(filepath.Clean(candidate))
	if err != nil {
		return false
	}
	root, err := filepath.Abs(filepath.Clean(dir))
	if err != nil {
		return false
	}
	if cand == root {
		return true
	}
	return strings.HasPrefix(cand, root+string(filepath.Separator))
}

func (s *Store) audit(now time.Time, op, outcome, recordID, publisher string, revision int, detail string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.appendAuditLocked(AuditEvent{At: now.UTC(), Op: op, Outcome: outcome,
		RecordID: recordID, PublisherNode: publisher, Revision: revision, Detail: detail})
}

func (s *Store) appendAuditLocked(e AuditEvent) {
	path := s.AuditPath()
	if err := os.MkdirAll(filepath.Dir(path), dirPerm); err != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePerm)
	if err != nil {
		return
	}
	defer f.Close()
	b, err := json.Marshal(e)
	if err != nil {
		return
	}
	_, _ = f.Write(append(b, '\n'))
}
