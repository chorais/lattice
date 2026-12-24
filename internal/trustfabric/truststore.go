package trustfabric

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// TrustStore is the file-backed authority/trust storage of record
// (F18-2-A/D). Delegation records, trust records, attestations and trust
// policies belong to the authority/trust domain — never to the Lattice
// knowledge store (F18-2-A: "Delegation records belong to the
// authority/trust domain, not the Lattice knowledge store"). The store is
// logically separate from both identity storage and knowledge storage by
// construction:
//
//   - it files only the closed trust-fabric class set (AT-DELEGATION,
//     AT-TRUST, AT-ATTESTATION, AT-TRUST-POLICY); knowledge (FA-*),
//     governance (FB-*) and identity (ID-*) classes are refused, so
//     knowledge relationships can never grant authority and credential
//     material can never enter trust storage (SEC2-06);
//   - EnforceTrustStorageSeparation refuses any root arrangement in which
//     trust, identity or knowledge storage nest or coincide (F18-2-AC-02);
//   - it never touches internal/store persistence: no knowledge class
//     enumeration can yield a delegation or trust record.
//
// Physical database separation is not required by the accepted F18-0
// architecture; the logical separation is enforceable and tested.
//
// Audit is an append-only JSONL stream at <root>/audit/audit.jsonl. Audit
// events are fixed-struct records carrying actor, principal, record and
// outcome attribution but no secret material — the struct has no field a
// caller could use to smuggle a secret into the audit stream (F18-2-AC-15).
type TrustStore struct {
	root string
	mu   sync.Mutex
}

// TrustAuditEvent is one append-only audit record. The struct is closed:
// there is no field that accepts credential or secret material (SEC2-06,
// F18-2-AC-15).
type TrustAuditEvent struct {
	At          time.Time `json:"at"`
	Op          string    `json:"op"`
	Outcome     string    `json:"outcome"`
	Actor       string    `json:"actor,omitempty"`
	PrincipalID string    `json:"principal,omitempty"`
	RecordID    string    `json:"record,omitempty"`
	Detail      string    `json:"detail,omitempty"`
}

const (
	dirDelegations  = "delegations"
	dirTrust        = "trust"
	dirAttestations = "attestations"
	dirPolicies     = "policies"
	dirAudit        = "audit"

	auditFile = "audit.jsonl"

	auditOutcomeAccepted = "accepted"
	auditOutcomeRefused  = "refused"
)

// Trust-fabric record classes. The store files only this closed class set;
// every other class — in particular knowledge (FA-*), governance (FB-*) and
// identity (ID-*) classes — is refused. This is the enforceable logical
// boundary between trust storage and identity/knowledge storage.
const (
	ClassDelegation  = "AT-DELEGATION"
	ClassTrust       = "AT-TRUST"
	ClassAttestation = "AT-ATTESTATION"
	ClassTrustPolicy = "AT-TRUST-POLICY"
)

var trustRecordClasses = map[string]bool{
	ClassDelegation:  true,
	ClassTrust:       true,
	ClassAttestation: true,
	ClassTrustPolicy: true,
}

// IsTrustRecordClass reports whether class belongs to the trust store's
// closed class set.
func IsTrustRecordClass(class string) bool {
	return trustRecordClasses[class]
}

// OpenTrustStore opens (creating if absent) the trust store at root.
func OpenTrustStore(root string) (*TrustStore, error) {
	if strings.TrimSpace(root) == "" {
		return nil, store.ET1("trust-store", ClassTrust, "Root", "trust store root must be non-empty")
	}
	for _, dir := range []string{dirDelegations, dirTrust, dirAttestations, dirPolicies, dirAudit} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o700); err != nil {
			return nil, store.ET1("trust-store", ClassTrust, "Root", "trust store root is not usable: "+err.Error())
		}
	}
	return &TrustStore{root: root}, nil
}

// Root returns the trust store root.
func (ts *TrustStore) Root() string { return ts.root }

// EnforceTrustStorageSeparation refuses any arrangement in which the trust
// store root, the identity store root and the knowledge store root coincide
// or nest inside one another. This is the executable form of the F18-2
// storage-separation requirement: three logically separate domains —
// identity, authority/trust, knowledge (F18-0 WS-S; F18-1-AC-02;
// F18-2-AC-02).
func EnforceTrustStorageSeparation(trustRoot, identityRoot, knowledgeRoot string) error {
	tr := filepath.Clean(trustRoot)
	id := filepath.Clean(identityRoot)
	kn := filepath.Clean(knowledgeRoot)
	if tr == id || tr == kn || id == kn {
		return store.ET1("trust-store", ClassTrust, "Root",
			"trust, identity and knowledge storage must be logically separate: no two roots may coincide (F18-2-AC-02)")
	}
	for _, pair := range [][2]string{{tr, id}, {id, tr}, {tr, kn}, {kn, tr}, {id, kn}, {kn, id}} {
		if isWithin(pair[0], pair[1]) {
			return store.ET1("trust-store", ClassTrust, "Root",
				"trust, identity and knowledge storage must be logically separate: neither root may nest inside another (F18-2-AC-02)")
		}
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

// refuseForeignClass refuses any record class outside the closed trust
// class set. Knowledge (FA-*), governance (FB-*) and identity (ID-*)
// classes are named in the refusal because they are the classes a boundary
// violation would reach for (SEC2-06, F18-2-AC-02).
func refuseForeignClass(class string) error {
	if IsTrustRecordClass(class) {
		return nil
	}
	return store.ET1("trust-store", class, "Class",
		"the trust store files only "+ClassDelegation+", "+ClassTrust+", "+ClassAttestation+" and "+ClassTrustPolicy+
			" records; class "+quote(class)+" is foreign storage — knowledge (FA-*), governance (FB-*) and identity (ID-*) records never enter the trust store (F18-2-AC-02, SEC2-06)")
}

func (ts *TrustStore) delegationsDir() string  { return filepath.Join(ts.root, dirDelegations) }
func (ts *TrustStore) trustDir() string        { return filepath.Join(ts.root, dirTrust) }
func (ts *TrustStore) attestationsDir() string { return filepath.Join(ts.root, dirAttestations) }
func (ts *TrustStore) policiesDir() string     { return filepath.Join(ts.root, dirPolicies) }

// appendAuditLocked appends one audit event to the append-only JSONL
// stream. The fixed TrustAuditEvent struct carries no secret material.
func (ts *TrustStore) appendAuditLocked(ev TrustAuditEvent) {
	if ev.At.IsZero() {
		ev.At = time.Now().UTC()
	}
	line, err := json.Marshal(ev)
	if err != nil {
		// A marshal failure of a fixed plain struct is unreachable in
		// practice; refusing silently is worse than surfacing loudly.
		panic("trustfabric: audit event marshal failure: " + err.Error())
	}
	f, err := os.OpenFile(filepath.Join(ts.root, dirAudit, auditFile), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic("trustfabric: audit stream is not appendable: " + err.Error())
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		panic("trustfabric: audit append failed: " + err.Error())
	}
}

// writeJSON persists one record with restrictive permissions.
func writeJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return store.ET1("trust-store", ClassTrust, "", "record marshal failure: "+err.Error())
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return store.ET1("trust-store", ClassTrust, "", "record directory is not usable: "+err.Error())
	}
	return os.WriteFile(path, raw, 0o600)
}

func quote(s string) string {
	return `"` + s + `"`
}
