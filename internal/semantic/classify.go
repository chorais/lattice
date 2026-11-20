package semantic

import (
	"fmt"
	"strings"

	"github.com/chorais/lattice/internal/registergen"
)

// InvKind is the deterministic mechanical classification of a register
// invariant. The set is closed. Classification is a pure function of
// register rule text and field contracts — no sampling, no hand-maintained
// list (ECOS-F:5:1 S-1/S-2; D-2 execution-matrix discipline).
type InvKind string

const (
	// KindIdentity — "Single canonical identity" invariants (IR-1): the
	// record's register-marked identity field carries exactly one value.
	// Evaluated node-level so duplicate YAML keys are detected even though
	// layer-1 map decoding accepts them (genuine Layer-2 detection).
	KindIdentity InvKind = "IDENTITY"
	// KindRefNoEmbed — "References never embed(ed)(dings)" invariants
	// (IR-3 lineage): declared reference fields carry RecordReference
	// mappings only.
	KindRefNoEmbed InvKind = "REFERENCES-NEVER-EMBED"
	// KindEpistemicKey — invariants prohibiting an epistemic key
	// ("No Fact Status ...", "No epistemic properties ...") on a class
	// whose contract does not declare that key.
	KindEpistemicKey InvKind = "EPISTEMIC-KEY-PROHIBITION"
	// KindMinimumRefs — "Minimum surfaces" invariants: the record
	// references its declared minimum reference set.
	KindMinimumRefs InvKind = "MINIMUM-REFERENCE-SURFACES"
	// KindCorpusUnique — "One record per (…)" invariants: composite key
	// uniqueness over the supplied corpus view.
	KindCorpusUnique InvKind = "CORPUS-COMPOSITE-UNIQUENESS"
	// KindDoctrineBound — every remaining invariant: acknowledged at
	// corpus level; evaluation belongs to a later behaviour surface
	// (ECOS-F:5:2/5:3) or to governance authority. Never evaluated per
	// record at ECOS-F:5:1.
	KindDoctrineBound InvKind = "DOCTRINE-BOUND"
)

// classificationMeta carries the deterministic classification provenance.
type classificationMeta struct {
	note string
}

// classifyInvariant classifies one invariant from register data alone.
// Prefix matching is on the loaded rule text (folded `>-` rules load as a
// single string), and every pattern below was verified against the full
// Register Revision 11 population: 36 + 7 + 4 + 2 + 1 direct, 209
// doctrine-bound, 259 total.
func classifyInvariant(class registergen.Class, inv registergen.Invariant) (InvKind, classificationMeta) {
	rule := strings.TrimSpace(inv.Rule)

	switch {
	case strings.HasPrefix(rule, "Single canonical identity"):
		return KindIdentity, classificationMeta{
			note: "IR-1 identity invariant; evaluated node-level over the register-marked identity field",
		}
	case strings.HasPrefix(rule, "References never embed"):
		return KindRefNoEmbed, classificationMeta{
			note: "IR-3 lineage; declared reference fields must carry RecordReference mappings only",
		}
	case strings.HasPrefix(rule, "No Fact Status") || strings.HasPrefix(rule, "No epistemic properties"):
		return KindEpistemicKey, classificationMeta{
			note: "epistemic key prohibition; object tree scanned for the prohibited key except where the class contract declares it",
		}
	case strings.Contains(rule, "references its") && strings.Contains(rule, " at minimum"):
		return KindMinimumRefs, classificationMeta{
			note: "minimum reference surfaces; exact-match binding over declared fields, prose names without declared fields withheld (combination semantics)",
		}
	case strings.HasPrefix(rule, "One record per"):
		return KindCorpusUnique, classificationMeta{
			note: "corpus-level composite uniqueness; evaluated against the supplied CorpusView",
		}
	default:
		return KindDoctrineBound, classificationMeta{
			note: "doctrine-bound: acknowledged, not evaluated at ECOS-F:5:1 (behaviour surface or governance authority)",
		}
	}
}

// kindDisposition maps a classification kind to its corpus-level
// evaluation disposition (the D-2 matrix column). All direct kinds are
// evaluated at ECOS-F:5:1; doctrine-bound invariants are acknowledged with
// a recorded destination, never silently dropped.
func kindDisposition(kind InvKind) Disposition {
	switch kind {
	case KindIdentity, KindRefNoEmbed, KindEpistemicKey, KindMinimumRefs, KindCorpusUnique:
		return DispDirect
	case KindDoctrineBound:
		return DispDoctrineBound
	default:
		panic(fmt.Sprintf("semantic: unknown invariant kind %q", kind))
	}
}
