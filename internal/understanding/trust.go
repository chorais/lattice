package understanding

import (
	"errors"

	"github.com/chorais/lattice/internal/store"
)

// Layer-B trust consumption (ECOS-F:8:7 D-2 §4, consumed unchanged; the
// SP-6 settled consumption model; ADR-0157):
//
//	No Trust State → Resolution → Use-Time Evaluation → Trust Disposal
//
// The lifecycle is stateless by construction: trust is evaluated at use,
// never carried, never cached, never propagated, and never persisted. No
// trust value travels with the artefact, no trust value enters provenance,
// and no trust value survives evaluation (INV-8-26..INV-8-29). Layer-A is
// absent on this class (no Authority StructuredRecord surface exists —
// INV-8-29); Layer-B is local and sovereign: the artefact is the evaluated
// subject, never the evaluator (IP-4).

// EvaluationInputs are the five D-3 evaluation inputs consumed at the
// use-time evaluation (ECOS-F:8:7 D-2 §4): Current Context, Policy, Access,
// Compatibility, Authority Trust. The inputs belong to the consuming
// context's own use point; they are never sourced from the artefact and
// never persisted by this package.
type EvaluationInputs struct {
	CurrentContext map[string]any
	Policy         map[string]any
	Access         map[string]any
	Compatibility  map[string]any
	AuthorityTrust map[string]any
}

// Verdict is the use-time trust evaluation outcome: Exercise Permitted or
// Refused (FF-10). A verdict is a condition, never a record: it is returned
// to the caller's use frame and discarded at post-use — nothing survives
// evaluation, nothing is persisted, and no verdict is ever written onto the
// artefact, its provenance or any cache.
type Verdict struct {
	Permitted bool
	// RefusalReason carries the FF-10 refusal cause when Permitted is
	// false. It is a condition surface, not a record.
	RefusalReason string
}

// FF10 is the typed trust-refusal class (ADR-0157 D-8: "trust evaluation
// returns refusal"): a typed, loud, fail-closed refusal with no fallback.
const FF10 = "FF-10"

// ErrTrustRefusal is the typed FF-10 refusal surface returned when the
// use-time evaluation refuses. It is fail closed: the use does not proceed,
// nothing is recorded, and no fallback evaluation exists.
var ErrTrustRefusal = errors.New("FF-10: trust evaluation returned refusal")

// EvaluateAtUse performs the Layer-B use-time trust evaluation over the five
// D-3 inputs (SP-6; ECOS-F:8:7 D-2 §4). The evaluation:
//
//   - answers only from the inputs as received: missing information defaults
//     failure (fail-closed posture — an absent or empty input is a refusal
//     cause, never an implicit permit);
//   - refuses fail closed typed when any input carries a denial condition
//     (the realised denial vocabulary: a key "decision" valued "refused",
//     or a boolean key "refused" carrying true);
//   - returns Exercise Permitted only when every input answers and no input
//     carries a denial condition.
//
// The evaluation never consults stored trust state (none exists), never
// reads the artefact's provenance as trust, and never writes anything: the
// verdict is disposed of at post-use (trust disposal), and a refusal
// persists nothing (INV-8-13). Policy content itself is a consuming-side
// concern: Layer-B is local and sovereign, and this realisation evaluates
// the lifecycle posture, not any external policy regime.
func EvaluateAtUse(in EvaluationInputs) (Verdict, error) {
	inputs := []struct {
		name    string
		content map[string]any
	}{
		{"Current Context", in.CurrentContext},
		{"Policy", in.Policy},
		{"Access", in.Access},
		{"Compatibility", in.Compatibility},
		{"Authority Trust", in.AuthorityTrust},
	}
	for _, input := range inputs {
		if len(input.content) == 0 {
			return Verdict{Permitted: false, RefusalReason: "D-3 input unanswerable: " + input.name + " (missing information defaults failure)"}, ErrTrustRefusal
		}
		if reason := denialCondition(input.content); reason != "" {
			return Verdict{Permitted: false, RefusalReason: "D-3 input carries a denial condition: " + input.name + " — " + reason}, ErrTrustRefusal
		}
	}
	return Verdict{Permitted: true}, nil
}

// denialCondition detects a denial condition in a D-3 input map (the
// realised denial vocabulary). Returns the refusal cause, or "".
func denialCondition(content map[string]any) string {
	if v, ok := content["decision"]; ok {
		if s, ok := v.(string); ok && lower(s) == "refused" {
			return "decision: refused"
		}
	}
	if v, ok := content["refused"]; ok {
		if b, ok := v.(bool); ok && b {
			return "refused: true"
		}
	}
	return ""
}

// FF9AsCause realises the FF-9-as-cause posture (ECOS-F:8:7 D-2 §4; D-4
// integrated failure model): where required provenance is unanswerable at
// the evaluation point, the evaluation cannot proceed — FF-9 is the cause,
// and the trust evaluation fails closed rather than evaluating on partial
// provenance (INV-8-9; FF-9 failure model, :8:4 D-4). The condition is
// classified once: FF-9 at the provenance layer, with the trust evaluation
// refusing as a consequence.
func FF9AsCause(err error) error {
	return store.ET1("trust-evaluate", FF9, "Provenance",
		"FF-9 as cause: required provenance unanswerable at the trust evaluation point; evaluation fails closed (INV-8-9) — underlying condition: "+err.Error())
}
