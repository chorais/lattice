package tension

// TensionContributor is one resolved record-side contribution to a scope's
// tension. A contributor is a fact about a record of record: which record,
// witnessed by which content digest, on which declared side of the opposing
// influence, with what declared weight, under which derivation driver of
// record. Contributors never carry identity of their own — no serial
// identities exist in the primitive (TDI-D1); identity is derived at
// assessment time.
type TensionContributor struct {
	// RecordType is the record class the contribution derives from (for
	// relationship tension: FA-RELATIONSHIP).
	RecordType string
	// RecordID is the record identifier of the contributing record.
	RecordID string
	// Digest is the content digest of the contributing record — the witness
	// of record (R2). It is resolved by the derivation surface through
	// DigestResolver; the assessment plane never retrieves content.
	Digest string
	// Side is the declared side of the opposing influence. Sides are a
	// closed namespace of the derivation revision (derive.go); an unknown
	// side is a typed refusal, never silently accepted (TDI-D6 matrix
	// enforcement).
	Side string
	// Weight is the declared influence magnitude of the contribution in
	// (0.0, 1.0].
	Weight float64
	// Driver is the derivation input of record (TDI-D6 accepted set). The
	// driver set is closed; an unknown driver is a typed refusal.
	Driver string
}

// TensionSignal is one derivation surface's declaration of opposing influence
// over one scope. Signals carry no assessment semantics of their own — the
// assessment plane (Assess) derives score, band, drivers and identity.
type TensionSignal struct {
	// Scope is the derivation surface's scope identity of record (for
	// relationship tension: the class-qualified participant pair of the
	// connection).
	Scope string
	// Axis is the primitive form of record (the taxonomy axis). One signal
	// carries exactly one axis.
	Axis string
	// Contributors are the resolved contributions. Order is insignificant:
	// assessment is ordering-invariant (TIT-2).
	Contributors []TensionContributor
}

// TensionAssessment is the runtime assessment artefact of record (TDI-PD-2):
// the derived, recreatable assessment of one scope. An assessment is never
// persisted as an authoritative record — it is evidence when separately
// materialised and always recomputable from its contributors (R1).
type TensionAssessment struct {
	// Revision is the derivation revision of record the assessment was
	// produced under (Policy.Revision). Revision participation is a contract
	// requirement (TDI-D1): a derivation-revision change produces a new
	// identity.
	Revision string
	// Scope and Axis are carried from the assessed signal.
	Scope string
	Axis  string
	// Score is the derived opposing-influence magnitude.
	Score TensionScore
	// Band is the declared taxonomy band of the score, after the
	// contradiction floor and provenance-only ceiling adjustments (TDI-D6).
	Band TensionBand
	// Identity is the deterministic content-scoped identity of the
	// assessment: a function of the derivation revision, scope, axis and the
	// sorted contributor set. Equivalent inputs produce an identical
	// identity; acceptable variance is none (TIT-1/TIT-2).
	Identity string
	// Contributors are the assessment's deduplicated contributions in
	// deterministic order — the complete derivation witness (R2).
	Contributors []TensionContributor
	// Drivers are the distinct derivation drivers of record, sorted.
	Drivers []string
}

// DigestResolver is the contract that keeps the store plane out of the
// primitive plane: a derivation surface resolves the content digest of a
// record through it, and the assessment plane never retrieves content. The
// canonical implementation resolves sha256 over the store's raw record bytes
// — the digest convention of record.
type DigestResolver interface {
	// RecordDigest resolves the content digest of recordType/recordID.
	// A resolution failure is a typed failure of the derivation surface,
	// never a silent empty digest.
	RecordDigest(recordType, recordID string) (string, error)
}

// Policy is the declared assessment policy of record. At revision r1 the
// policy carries only the derivation revision; the structure is the future
// extension point (ADR-0160 §10) — new policy fields participate in identity
// by extending the seed of record, never by silent revision drift.
type Policy struct {
	Revision string
}

// DefaultPolicy is the policy of record (TDI-PD-1 derivation revision r1).
// Synaptic's derivation surface declares the identical revision
// (synaptic.TensionDerivationRevision); the two are pinned together by test.
func DefaultPolicy() Policy {
	return Policy{Revision: "tension-derivation-r1"}
}

// The derivation axis namespace of record. TENSION-IMPLEMENTATION-01
// realised the relationship axis (TI-4); the Understanding Tension
// commission (AUTHORITY-ECOS-F-17-WS-G-UNDERSTANDING-TENSION-REALISATION-01)
// completes the axis declared by the TDI-D6 matrix — Input 6 maps to the
// Understanding axis — under Synthesis's derivation surface. The axis
// namespace remains closed; Governance: governance remains a future
// derivation surface.
const (
	AxisRelationship  = "relationship"
	AxisUnderstanding = "understanding"
)

// The derivation drivers of record — the TDI-D6 accepted set, closed. A
// contributor outside the set is a typed refusal (matrix enforcement). The
// understanding-divergence driver realises matrix Input 6 (Understanding
// Divergence, Valid; TR-D6-6 — engram candidates never feed derivation) and
// is consumed only by the Synthesis understanding-tension derivation surface.
const (
	DriverContradiction           = "contradiction"
	DriverBalance                 = "support-opposition-balance"
	DriverReversal                = "confidence-reversal"
	DriverProvenance              = "provenance-divergence"
	DriverUnderstandingDivergence = "understanding-divergence"
)

// driverOfRecord reports whether d is a member of the closed driver set.
func driverOfRecord(d string) bool {
	switch d {
	case DriverContradiction, DriverBalance, DriverReversal, DriverProvenance,
		DriverUnderstandingDivergence:
		return true
	}
	return false
}
