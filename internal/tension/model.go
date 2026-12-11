// Package tension realises the Tension primitive of record (ADR-0160 Tension
// Primitive; AUTHORITY-ECOS-F-17-WS-G-TENSION-IMPLEMENTATION-01).
//
// Doctrine posture of record — binding, never reopened (TENSION-DEFINITION-01
// DISPOSITION-01; TENSION-IMPLEMENTATION-DESIGN-01 DISPOSITION-01):
//
//   - Tension is a Semantic Primitive (TD-2B): a derived, recreatable
//     analytical signal representing unresolved opposing influence between
//     records of record. It is not itself a record of record.
//   - Derived Only (P-2): no authoritative persistence exists. No FA-TENSION
//     record class is created, referenced or persisted anywhere in this
//     package; any materialisation is evidence only and separately
//     authorised.
//   - Derivation Without Ownership: services own derivation surfaces; no
//     service owns the primitive. This package owns the primitive's runtime
//     form — model, contract, assessment, derivation mechanics and replay —
//     and nothing else.
//   - Advisory Signal: tension informs governance; it never determines,
//     overrides, replaces, classifies or automatically triggers a governance
//     outcome. CRITICAL creates a visibility obligation only.
//   - Replay doctrine (R1 Deterministic Recompute, R2 Witnessed Disclosure):
//     equivalent inputs produce equivalent outputs. Acceptable variance is
//     none for score, band and identity.
//
// The package is deliberately stdlib-only: it imports neither the store plane
// nor the contract plane. Derivation surfaces (Synaptic, Synthesis,
// Governance) resolve record content digests through the DigestResolver
// contract and hand completed TensionSignals to the assessment plane —
// provider/plane separation (TDI-D1/TDI-D3). No wall clock, no randomness, no
// environment dependence and no provider interaction participate in any
// assessment output (TI-2).
package tension

// TensionScore is the derived opposing-influence magnitude of one scope,
// normalised to [0.0, 1.0].
type TensionScore float64

// TensionBand is the declared assessment taxonomy of record (TDI-D7 five-band
// model, accepted without amendment).
type TensionBand string

// The assessment bands of record. Bands are ordered: NONE < LOW < MODERATE <
// HIGH < CRITICAL. CRITICAL is a visibility obligation, never an escalation
// trigger and never a governance outcome (TDI-PD-5).
const (
	BandNone     TensionBand = "NONE"
	BandLow      TensionBand = "LOW"
	BandModerate TensionBand = "MODERATE"
	BandHigh     TensionBand = "HIGH"
	BandCritical TensionBand = "CRITICAL"
)

// bandRank orders the closed band set for floor/ceiling adjustments.
var bandRank = map[TensionBand]int{
	BandNone:     0,
	BandLow:      1,
	BandModerate: 2,
	BandHigh:     3,
	BandCritical: 4,
}

// BandFor maps a score to its band of record:
//
//	NONE      score == 0
//	LOW       (0, 0.20]
//	MODERATE  (0.20, 0.50]
//	HIGH      (0.50, 0.75]
//	CRITICAL  (0.75, 1.0]
//
// The mapping is a pure declared function — no configuration, no thresholds
// of record beyond these band edges (TDI-D7).
func BandFor(s TensionScore) TensionBand {
	switch {
	case s <= 0:
		return BandNone
	case s <= 0.20:
		return BandLow
	case s <= 0.50:
		return BandModerate
	case s <= 0.75:
		return BandHigh
	default:
		return BandCritical
	}
}

// bandFloor raises a to b when b ranks higher — used for the contradiction
// band floor (a contradiction contributor scope may never assess below
// MODERATE, TDI-D6).
func bandFloor(a, b TensionBand) TensionBand {
	if bandRank[b] > bandRank[a] {
		return b
	}
	return a
}

// bandCeiling lowers a to b when b ranks lower — used for the provenance-only
// band ceiling (a provenance-divergence-only scope may never assess above
// MODERATE, TDI-D6).
func bandCeiling(a, b TensionBand) TensionBand {
	if bandRank[b] < bandRank[a] {
		return b
	}
	return a
}
