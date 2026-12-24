// Package distregistry implements the F18-4 distributed registry record
// model, local lifecycle and bounded synchronisation ingest
// (AUTHORITY-ECOS-F-18-F18-4-DISTRIBUTED-REGISTRY-AND-POC-MESH-DIRECT-IMPLEMENTATION-COMMISSION-01,
// commission scope F18-4-A, F18-4-B and F18-4-C).
//
// The distributed registry is NOT the ECOS-F:14:1 governed meaning register
// (internal/registry, ADR-0147) and does not consult or modify the Registry
// Seam (ADR-0153). Those are protected single-estate surfaces; this package
// introduces a separate, explicitly scoped record surface for distributed
// registry operations between independently identified nodes.
//
// Governing principle (commission §8): distribution must not create authority.
// A registry record is information. No operation in this package returns or
// persists an authority grant, and publication never confers execution
// permission. Authority is consulted through governance evaluation at every
// protected boundary, never inferred from registry presence (TM4-09).
//
// Binding disciplines throughout:
//
//	closed record schema: the eleven commission-required fields are the
//	            entire field set; unknown JSON fields are refused, so no
//	            secret-bearing surface can be introduced through the record
//	            (REG4-10, TM4-14);
//	integrity:  every record carries a SHA-256 digest over its canonical
//	            non-digest content, verified at every read and at every
//	            synchronisation ingest; a record that fails verification is
//	            refused and never admitted (REG4-03, TM4-02);
//	anti-rollback: a stale revision never replaces a newer accepted
//	            revision, and a revoked record is never restored by an older
//	            peer advertisement (TM4-03, TM4-04, SYNC-05, SYNC-09);
//	no last-write-wins: where competing revisions cannot be reconciled
//	            under the deterministic revision rule, the record is
//	            quarantined as conflicting and excluded from active
//	            resolution (commission §10-C conflict rule);
//	fail closed: unknown publishers, unverifiable records and ambiguous
//	            state are refused, never silently degraded (no silent
//	            fallback, mirroring ADR-0153 D-7);
//	storage separation: registry state lives under its own isolated root,
//	            separate from identity credentials, trust-fabric state,
//	            governance authority and Lattice knowledge; co-location with
//	            an identity or trust root is refused at construction.
package distregistry

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// Record types are a closed set: the distributed registry carries only
// declared service, capability and node record classes. Any other type is
// refused, so the registry cannot become an open metadata channel.
const (
	TypeService    = "service"
	TypeCapability = "capability"
	TypeNode       = "node"
)

// Record states. Revocation is terminal for a record identity: once a record
// is revoked locally, no later ingest restores it (TM4-04).
const (
	StateActive    = "active"
	StateWithdrawn = "withdrawn"
	StateRevoked   = "revoked"
)

// Record is one distributed registry record. The field set is CLOSED: it is
// exactly the eleven fields required by commission §10-A. Digest covers the
// canonical serialisation of every other field; it is computed by the store
// and never accepted from an unverified source.
type Record struct {
	// ID is the stable record identifier.
	ID string
	// PublisherNode is the node-qualified publishing node identity.
	PublisherNode string
	// SubjectID is the subject or service identity the record describes.
	SubjectID string
	// RecordType is one of the closed record types above.
	RecordType string
	// Capabilities is the declared capability metadata. Capability
	// declarations are descriptive; they never grant authority.
	Capabilities []string
	// PublishedAt is the issuance/publication instant.
	PublishedAt time.Time
	// ExpiresAt is the mandatory expiry; an expired record is excluded
	// from active resolution.
	ExpiresAt time.Time
	// Revision is the version of record. Revisions increase monotonically
	// per record identity; a lower revision never replaces a higher one.
	Revision int
	// TrustRef names the trust provenance: the trust record in the
	// publisher's fabric under which this publication was governed.
	TrustRef string
	// Digest is the hex SHA-256 integrity digest over canonical content.
	Digest string
	// State is the withdrawal/revocation state. Only active records are
	// admissible.
	State string
}

// digestContent is the canonical digest input: the record with the Digest
// field cleared. Struct-field serialisation order is deterministic, so the
// digest is reproducible across nodes.
func (r Record) digestContent() []byte {
	c := r
	c.Digest = ""
	b, err := json.Marshal(c)
	if err != nil {
		// The record field set contains only JSON-serialisable values;
		// this is unreachable by construction and refuses rather than
		// guessing a digest.
		return nil
	}
	return b
}

// ComputeDigest returns the record's canonical integrity digest.
func (r Record) ComputeDigest() string {
	sum := sha256.Sum256(r.digestContent())
	return hex.EncodeToString(sum[:])
}

// VerifyDigest reports whether the record's declared digest matches its
// canonical content. A record with no declared digest never verifies.
func (r Record) VerifyDigest() bool {
	if r.Digest == "" {
		return false
	}
	return r.Digest == r.ComputeDigest()
}

// validate enforces the closed schema invariants on a record body (digest
// and state are enforced at admission).
func (r Record) validate(op string) error {
	if strings.TrimSpace(r.ID) == "" {
		return store.ET1(op, "F18-4-RECORD-ID", "Id", "a registry record must declare a stable identifier")
	}
	if strings.TrimSpace(r.PublisherNode) == "" {
		return store.ET1(op, "F18-4-RECORD-PUBLISHER", "PublisherNode", "a registry record must name its publishing node; anonymous publication is refused")
	}
	if strings.TrimSpace(r.SubjectID) == "" {
		return store.ET1(op, "F18-4-RECORD-SUBJECT", "SubjectId", "a registry record must name its subject identity")
	}
	switch r.RecordType {
	case TypeService, TypeCapability, TypeNode:
	default:
		return store.ET1(op, "F18-4-RECORD-TYPE", "RecordType",
			"record type must be "+TypeService+", "+TypeCapability+" or "+TypeNode+"; got "+quote(r.RecordType))
	}
	if r.ExpiresAt.IsZero() {
		return store.ET1(op, "F18-4-RECORD-EXPIRY", "ExpiresAt", "registry record expiry is mandatory; unbounded records are refused")
	}
	if r.Revision < 1 {
		return store.ET1(op, "F18-4-RECORD-REVISION", "Revision", "record revision is mandatory and starts at 1")
	}
	if strings.TrimSpace(r.TrustRef) == "" {
		return store.ET1(op, "F18-4-RECORD-TRUST", "TrustRef", "a registry record must name its trust provenance")
	}
	if strings.Contains(r.ID, "/") || strings.Contains(r.ID, "..") {
		return store.ET1(op, "F18-4-RECORD-ID", "Id", "record identifier must not contain path separators")
	}
	return nil
}

// decodeRecord decodes a record from strictly-typed JSON: unknown fields are
// refused, so a record carrying a secret-bearing surface cannot be decoded
// (REG4-10, TM4-13).
func decodeRecord(op string, raw []byte) (Record, error) {
	var r Record
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return Record{}, store.ET1(op, "F18-4-RECORD-SCHEMA", "Record",
			"registry record does not conform to the closed schema: "+err.Error())
	}
	return r, nil
}

func quote(s string) string { return fmt.Sprintf("%q", s) }
