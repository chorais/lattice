package identity

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// IdentityStore is the file-backed identity storage of record (F18-1-A).
// It is logically separate from knowledge storage by construction:
//
//   - it files only the closed identity class set (ClassIdentityPrincipal,
//     ClassCredentialVerifier); knowledge (FA-*) and governance (FB-*)
//     classes are refused, so credential material can never enter a
//     knowledge class namespace and authority records can never be
//     smuggled into identity storage (ID-03, ID-04, GOV-04, SEC-16);
//   - it lives under its own root directory, and
//     EnforceStorageSeparation refuses any root arrangement where identity
//     storage and knowledge storage nest or coincide;
//   - it never touches internal/store persistence: the knowledge store's
//     enumeration of any class can never yield identity or credential
//     records.
//
// Physical database separation is not required by the accepted F18-0
// architecture; the logical separation is enforceable and tested
// (F18-1-A requirement).
//
// Audit is an append-only JSONL stream at <root>/audit/audit.jsonl. Audit
// events are fixed-struct records that carry actor, credential and outcome
// attribution but no secret material — the struct has no field a caller
// could use to smuggle a secret into the audit stream.
type IdentityStore struct {
	root string
	mu   sync.Mutex
}

// AuditEvent is one append-only audit record. The struct is closed: there
// is no field that accepts credential material (GOV-03, F18-1-E).
type AuditEvent struct {
	At           time.Time `json:"at"`
	Op           string    `json:"op"`
	Outcome      string    `json:"outcome"`
	Actor        string    `json:"actor,omitempty"`
	PrincipalID  string    `json:"principal,omitempty"`
	CredentialID string    `json:"credential,omitempty"`
	Detail       string    `json:"detail,omitempty"`
}

const (
	dirPrincipals  = "principals"
	dirCredentials = "credentials"
	dirAudit       = "audit"

	auditFile = "audit.jsonl"

	auditOutcomeAccepted = "accepted"
	auditOutcomeRefused  = "refused"
)

// OpenIdentityStore opens (creating if absent) the identity store at root.
func OpenIdentityStore(root string) (*IdentityStore, error) {
	if strings.TrimSpace(root) == "" {
		return nil, store.ET1("identity-store", ClassIdentityPrincipal, "Root", "identity store root must be non-empty")
	}
	for _, dir := range []string{dirPrincipals, dirCredentials, dirAudit} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			return nil, store.ET1("identity-store", ClassIdentityPrincipal, "Root", "identity store root is not usable: "+err.Error())
		}
	}
	return &IdentityStore{root: root}, nil
}

// Root returns the identity store root (used by the storage-separation
// tests).
func (s *IdentityStore) Root() string { return s.root }

// EnforceStorageSeparation refuses any arrangement in which the identity
// store root and the knowledge store root coincide or nest inside one
// another. This is the executable form of the F18-1-A storage-separation
// requirement; the identity store never claims the boundary by itself —
// every placement decision is checked against the knowledge root it must
// stay apart from.
func EnforceStorageSeparation(identityRoot, knowledgeRoot string) error {
	id := filepath.Clean(identityRoot)
	kn := filepath.Clean(knowledgeRoot)
	if id == kn {
		return store.ET1("identity-store", ClassIdentityPrincipal, "Root",
			"identity storage and knowledge storage must be logically separate: the identity root must not equal the knowledge root (F18-1-AC-02, SEC-16)")
	}
	if isWithin(id, kn) || isWithin(kn, id) {
		return store.ET1("identity-store", ClassIdentityPrincipal, "Root",
			"identity storage and knowledge storage must be logically separate: neither root may nest inside the other (F18-1-AC-02, SEC-16)")
	}
	return nil
}

// isWithin reports whether candidate lies inside (or equals) dir.
func isWithin(candidate, dir string) bool {
	if candidate == dir {
		return true
	}
	rel, err := filepath.Rel(dir, candidate)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// refuseForeignClass refuses any record class outside the closed identity
// class set. Knowledge (FA-*) and governance (FB-*) classes are named in
// the refusal because they are the classes a boundary violation would
// reach for.
func refuseForeignClass(class string) error {
	if IsIdentityRecordClass(class) {
		return nil
	}
	return store.ET1("identity-store", class, "Class",
		"the identity store files only "+ClassIdentityPrincipal+" and "+ClassCredentialVerifier+
			" records; class "+strconvQuote(class)+" is foreign storage — knowledge (FA-*) and governance (FB-*) records never enter the identity store (F18-1-AC-02, SEC-16)")
}

// CreatePrincipal persists a new principal. The principal identifier is
// declared (DP-ID-A), never minted; a duplicate identifier is a fail-closed
// structural refusal. New principals are created StatusActive.
func (s *IdentityStore) CreatePrincipal(p Principal) (Principal, error) {
	if p.Status != "" && p.Status != StatusActive {
		return Principal{}, store.ET1("principal-create", ClassIdentityPrincipal, "Status",
			"principals are created active; lifecycle transitions happen through SetPrincipalStatus")
	}
	p.Status = StatusActive
	if err := ValidatePrincipal(p); err != nil {
		return Principal{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	path := s.principalPath(p.ID)
	if _, err := os.Stat(path); err == nil {
		return Principal{}, store.ET1("principal-create", ClassIdentityPrincipal, "Id",
			"principal "+strconvQuote(p.ID)+" already exists; declared identity is never re-minted (DP-ID-A)")
	}
	if err := writeJSON(path, p); err != nil {
		return Principal{}, err
	}
	s.appendAuditLocked(AuditEvent{At: time.Now().UTC(), Op: "principal-create", Outcome: auditOutcomeAccepted,
		PrincipalID: p.ID, Detail: "kind=" + p.Kind})
	return p, nil
}

// GetPrincipal returns the principal with the declared identifier. Absence
// is a typed ET-2 degradation — an explicit, non-success-shaped outcome the
// authentication layer folds into its uniform fail-closed refusal (no
// existence oracle).
func (s *IdentityStore) GetPrincipal(id string) (Principal, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getPrincipal(id)
}

func (s *IdentityStore) getPrincipal(id string) (Principal, error) {
	raw, err := os.ReadFile(s.principalPath(id))
	if err != nil {
		if os.IsNotExist(err) {
			return Principal{}, store.ET2("principal-read", "no principal "+strconvQuote(id)+" is recorded")
		}
		return Principal{}, store.ET1("principal-read", ClassIdentityPrincipal, "Id", "principal record is not readable: "+err.Error())
	}
	var p Principal
	if err := json.Unmarshal(raw, &p); err != nil {
		return Principal{}, store.ET1("principal-read", ClassIdentityPrincipal, "Id", "principal record is malformed: "+err.Error())
	}
	return p, nil
}

// SetPrincipalStatus applies a lifecycle transition. Deactivation is
// terminal: a deactivated principal can never be reactivated, and its
// identifier is preserved so historical provenance stays resolvable
// (F18-1-A). The transition is attributed to an acting principal in the
// audit stream.
func (s *IdentityStore) SetPrincipalStatus(id, status, actor string) (Principal, error) {
	if !isKnownStatus(status) {
		return Principal{}, store.ET1("principal-status", ClassIdentityPrincipal, "Status",
			"principal status must be active, suspended or deactivated; got "+strconvQuote(status))
	}
	if strings.TrimSpace(actor) == "" {
		return Principal{}, store.ET1("principal-status", ClassIdentityPrincipal, "Actor",
			"lifecycle transitions are attributed to an acting principal (F18-1-AC-15)")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.getPrincipal(id)
	if err != nil {
		return Principal{}, err
	}
	if p.Status == StatusDeactivated {
		return Principal{}, store.ET1("principal-status", ClassIdentityPrincipal, "Status",
			"principal "+strconvQuote(id)+" is deactivated; deactivation is terminal and identifiers are preserved for historical provenance")
	}
	if p.Status == status {
		return Principal{}, store.ET1("principal-status", ClassIdentityPrincipal, "Status",
			"principal "+strconvQuote(id)+" already holds status "+strconvQuote(status))
	}
	p.Status = status
	if err := ValidatePrincipal(p); err != nil {
		return Principal{}, err
	}
	if err := writeJSON(s.principalPath(id), p); err != nil {
		return Principal{}, err
	}
	s.appendAuditLocked(AuditEvent{At: time.Now().UTC(), Op: "principal-status", Outcome: auditOutcomeAccepted,
		Actor: actor, PrincipalID: id, Detail: "status=" + status})
	return p, nil
}

func isKnownStatus(status string) bool {
	switch status {
	case StatusActive, StatusSuspended, StatusDeactivated:
		return true
	}
	return false
}

func (s *IdentityStore) principalPath(id string) string {
	return filepath.Join(s.root, dirPrincipals, id+".json")
}

// appendAudit appends one audit event to the append-only JSONL stream. The
// fixed AuditEvent struct carries no secret material.
func (s *IdentityStore) appendAudit(ev AuditEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.appendAuditLocked(ev)
}

func (s *IdentityStore) appendAuditLocked(ev AuditEvent) {
	if ev.At.IsZero() {
		ev.At = time.Now().UTC()
	}
	line, err := json.Marshal(ev)
	if err != nil {
		// A marshal failure of a fixed plain struct is unreachable in
		// practice; refusing silently is worse than surfacing loudly.
		panic("identity: audit event marshal failure: " + err.Error())
	}
	f, err := os.OpenFile(filepath.Join(s.root, dirAudit, auditFile), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic("identity: audit stream is not appendable: " + err.Error())
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		panic("identity: audit append failed: " + err.Error())
	}
}

// writeJSON persists one record with restrictive permissions.
func writeJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return store.ET1("identity-store", ClassIdentityPrincipal, "", "record marshal failure: "+err.Error())
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return store.ET1("identity-store", ClassIdentityPrincipal, "", "record directory is not usable: "+err.Error())
	}
	return os.WriteFile(path, raw, 0o600)
}
