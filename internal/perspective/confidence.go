// Perspective Confidence Application — the M-C1-3 stage of the perspective
// runtime (AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-04): Perspective
// Confidence Profiles, Perspective-Weighted Evaluation, Selection Weighting,
// Evaluation Traceability and Confidence Replay.
//
// The stage realises the first replayable, attributable and explainable
// interaction between Perspective and Confidence under the core constraint
// of the milestone (ADDENDUM-04 §2):
//
//	Confidence participates. Confidence influences. Confidence proposes.
//	Confidence never decides.
//
// and the amendment rule:
//
//	Perspective amends confidence = Action-Scoped Derivation.
//	Not: Stored Confidence Mutation.
//
// The four confidence concepts of ADDENDUM-04 §5 are kept explicitly
// distinct — no collapse is authorised:
//
//	Canonical Confidence — the persisted, stored confidence of a record
//	    (FA-ASSERTION Canonical Confidence). Consumed read-only here; never
//	    mutated, never rewritten (RAT-C1-3-F1/F5).
//	Perspective Confidence Profile — the perspective's declared weighting
//	    carriage (closed surface below). A profile is a declaration of
//	    influence, never a confidence value.
//	Perspective-Weighted Confidence — the action-scoped derivation computed
//	    here: the exact product of the canonical confidence and the declared
//	    profile weight. It exists only within the evaluation outcome (a
//	    condition, never a record) and never persists anywhere.
//	Understanding Confidence — the Understanding-Layer consumptive copy
//	    (DP-UE-D; ACM-1..6) carried by Understanding Events and Engrams. It
//	    is a distinct concept, written by no surface of this stage.
//
// Because every declared weight is bounded to [0,1], the derived evaluation
// can never exceed the canonical confidence: confidence promotion is
// structurally impossible (AC-C1-3-8 by construction, RAT-C1-3-F3).
//
// The stage performs no store access of any kind — the evaluation is derived
// entirely from the executed perspective record, the formed working set and
// the caller-declared canonical confidence inputs (the derived replay
// posture, MC11-F4 carried forward). Weighting therefore cannot rewrite
// persisted records by construction (RAT-C1-3-F5).
package perspective

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// confidenceProfileCarriageKey is the M-C1-3 Configuration carriage key for
// the perspective's declared Perspective Confidence Profile (implementation
// posture, disclosed in the milestone verification report — the ratified
// configuration vocabulary is deferred; CAND-0118/CAND-0126). The key is
// admitted past the PC-2 reserved-token floor in Configuration by exact-key
// exemption only (ADDENDUM-04 is the Authority review authorising the
// declared weighting surface); every other confidence-named key, and any
// carriage in Governance Rules, remains refused — confidence governance has
// no surface (RAT-C1-3-F4).
const confidenceProfileCarriageKey = "Confidence Profile"

// ConfidenceWeightUnweighted is the disclosed no-influence weight: a working
// set item no profile rule matched is carried unweighted, and the unweighted
// derived evaluation equals the canonical confidence exactly.
const ConfidenceWeightUnweighted = "1"

// confidenceScale is the closed evaluation precision of the profile and
// canonical confidence surfaces: six fractional digits (DP-P6 action-scoped
// derivation; the derived evaluation is the exact 12-fractional-digit
// product, rendered trimmed).
const confidenceScale = 1_000_000

// ProfileRule is one declared weighting rule of the Perspective Confidence
// Profile, in declared order (first-applicable-rule-wins — the M-C1-2
// selection semantics carried forward).
type ProfileRule struct {
	Class      string // optional selector: exact target-class match
	Identifier string // optional selector: exact identifier match
	Weight     string // declared weight: decimal in [0,1], ≤ 6 fractional digits
	Index      int    // 1-based declared position
}

// applies reports whether the rule's declared selectors match the working
// set reference (every specified selector must match exactly — the
// selection-rule matching semantics, carried forward).
func (r ProfileRule) applies(ref gen.RecordReference) bool {
	if trimNonEmpty(r.Class) && r.Class != ref.TargetClass {
		return false
	}
	if trimNonEmpty(r.Identifier) && r.Identifier != ref.Identifier {
		return false
	}
	return true
}

// ruleApplied renders the explanation "rule applied" cell for a weighting
// outcome.
func (r ProfileRule) ruleApplied() string {
	selectors := make([]string, 0, 2)
	if trimNonEmpty(r.Class) {
		selectors = append(selectors, "Class="+r.Class)
	}
	if trimNonEmpty(r.Identifier) {
		selectors = append(selectors, "Identifier="+r.Identifier)
	}
	return fmt.Sprintf("Profile rule %d (weight %s; %s)", r.Index, r.Weight, strings.Join(selectors, "; "))
}

// confidenceProfileCarriage parses the declared Perspective Confidence
// Profile from the executed perspective's Configuration. Absence of the
// carriage key is a legitimate posture: the perspective exerts no weighting
// influence and every working set item is carried unweighted — never
// inferred or defaulted into a directive (DP-P6). A present carriage must be
// a sequence of mappings over the closed key set {Class, Identifier, Weight};
// every rule must carry at least one selector (an implicit whole-corpus
// weight would be an undisclosed override — the unweighted posture is the
// only whole-corpus posture, and it is disclosed as such) and a Weight that
// is a decimal in [0,1] with at most six fractional digits. Weights above 1
// are refused: the derived evaluation may preserve or diminish the canonical
// confidence, never amplify it (AC-C1-3-8; RAT-C1-3-F3).
func confidenceProfileCarriage(cfg map[string]any) ([]ProfileRule, error) {
	raw, ok := cfg[confidenceProfileCarriageKey]
	if !ok {
		return nil, nil
	}
	items, ok := raw.([]any)
	if !ok {
		return nil, store.ET1("confidence", "", "Configuration",
			"perspective confidence profile must be a sequence of weighting rules (WS-C-M3-D1; AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-04 §5)")
	}
	rules := make([]ProfileRule, 0, len(items))
	for i, item := range items {
		entry, ok := item.(map[string]any)
		if !ok {
			return nil, store.ET1("confidence", "", "Configuration",
				fmt.Sprintf("confidence profile rule %d must be a mapping (Class / Identifier / Weight)", i+1))
		}
		keys := make([]string, 0, len(entry))
		for k := range entry {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			switch k {
			case "Class", "Identifier", "Weight":
			default:
				return nil, store.ET1("confidence", "", "Configuration",
					fmt.Sprintf("confidence profile rule %d carries undeclared key %q — the M-C1-3 confidence profile is a closed surface {Class, Identifier, Weight}; refinement only under Authority review (WS-C Commission §7; vocabulary deferred CAND-0118/CAND-0126)", i+1, k))
			}
		}
		class := scalarString(entry["Class"])
		identifier := scalarString(entry["Identifier"])
		if !trimNonEmpty(class) && !trimNonEmpty(identifier) {
			return nil, store.ET1("confidence", "", "Configuration",
				fmt.Sprintf("confidence profile rule %d must carry at least one selector (Class or Identifier); an implicit whole-corpus weight would be an undisclosed override of the unweighted posture", i+1))
		}
		weight := scalarString(entry["Weight"])
		if _, err := parseConfidenceDecimal("Weight", weight); err != nil {
			return nil, err
		}
		rules = append(rules, ProfileRule{Class: class, Identifier: identifier, Weight: weight, Index: i + 1})
	}
	return rules, nil
}

// CanonicalConfidence is one caller-declared canonical confidence input: the
// stored confidence of a working set item, read from the persisted record by
// the caller and consumed read-only (the stage performs no store access).
// The declared value pins the canonical basis of the derivation in the
// evaluation digest — weighting is attributable to its canonical inputs
// (AC-C1-3-5).
type CanonicalConfidence struct {
	Reference  gen.RecordReference
	Confidence string // decimal in [0,1], ≤ 6 fractional digits
}

// EvaluatedItem is one evaluated item of the Perspective-Weighted
// Evaluation, in weighted evaluation order: descending derived evaluation,
// ties stable in working-set order.
type EvaluatedItem struct {
	Reference gen.RecordReference
	// CanonicalConfidence is the declared canonical basis of the item —
	// carried unchanged, never rewritten (AC-C1-3-3).
	CanonicalConfidence string
	// PerspectiveWeight is the declared profile weight applied to the item,
	// or the disclosed unweighted posture "1".
	PerspectiveWeight string
	// Weighted records whether a profile rule decided the item.
	Weighted bool
	// RuleIndex is the 1-based declared profile rule that decided the item,
	// or -1 for the unweighted posture.
	RuleIndex int
	// DerivedEvaluation is the Perspective-Weighted Confidence of the item:
	// the exact product of the canonical confidence and the applied weight
	// (action-scoped derivation — a condition, never a record).
	DerivedEvaluation string
	Explanation       string
}

// ConfidenceExplanation is one row of the Confidence Explanation Matrix
// (WS-C-M3-D4): for every declared corpus item — in declared corpus order —
// the matrix records the canonical confidence, the perspective weight, the
// derived evaluation and a self-contained explanation. Replay can answer
// "why was this item preferred?", "what effect did the Perspective have?"
// and "what effect did it not have?" from the matrix alone, without external
// reconstruction (ADDENDUM-04 §6).
type ConfidenceExplanation struct {
	Reference gen.RecordReference
	// Evaluated records whether the item was evaluated (an admitted working
	// set member). Excluded items are disclosed as not evaluated: the
	// profile had no effect on them — IWS-3 weighting lives within the
	// admitted corpus only.
	Evaluated bool
	// CanonicalConfidence is the declared canonical basis, unchanged.
	CanonicalConfidence string
	// PerspectiveWeight is the applied weight ("1" when unweighted), or
	// empty when the item was not evaluated.
	PerspectiveWeight string
	// DerivedEvaluation is the Perspective-Weighted Confidence, or empty
	// when the item was not evaluated.
	DerivedEvaluation string
	Explanation       string
}

// WeightedEvaluation is the outcome of Perspective-Weighted Evaluation: a
// condition, never a record. The stage performs no store reads and no store
// writes — the evaluation is derived entirely from the executed perspective,
// the formed working set and the caller-declared canonical confidence inputs
// (DG-10; the working set consumes RS-3, the evaluation consumes RS-4).
type WeightedEvaluation struct {
	PerspectiveID      string
	PerspectiveVersion string
	// PerspectiveExecutionDigest is the digest of the RS-3 execution the
	// evaluated working set was formed from (perspective lineage, RS-3 →
	// RS-4 → evaluation).
	PerspectiveExecutionDigest string
	// WorkingSetDigest is the digest of the formed working set the
	// evaluation consumed (RS-4 → evaluation lineage).
	WorkingSetDigest string
	// ExplicitNone records the explicit-None posture (DG-06 DP-P9): no
	// perspective was executed, every item is carried unweighted and
	// canonical ordering is retained.
	ExplicitNone bool
	// ProfileApplied records whether the executed perspective declared a
	// Perspective Confidence Profile. A present profile with only
	// zero-influence weights is disclosed here too — behavioural drift is
	// separately pinned (RAT-C1-3-D2).
	ProfileApplied bool
	// Items is the weighted evaluation in weighted evaluation order:
	// descending derived evaluation, ties stable in working-set order.
	Items []EvaluatedItem
	// explanations is the full Confidence Explanation Matrix over the
	// declared corpus (declared order) — evaluated and not-evaluated items
	// alike.
	explanations []ConfidenceExplanation
	// rules is the parsed Perspective Confidence Profile applied by the
	// evaluation (nil when absent — the unweighted posture).
	rules          []ProfileRule
	RequestedBy    string
	ExecutedBy     string
	Provider       string
	KnowledgeState string
	ReasoningGoal  string
	// CanonicalInputsDigest pins the declared canonical confidence inputs
	// the weighting was derived from (AC-C1-3-5: weighting attributable to
	// its canonical basis).
	CanonicalInputsDigest string
	// Digest is the canonical evaluation digest: identical perspective
	// execution, working set and declared canonical inputs always yield the
	// identical digest (PC-3 determinism; RAT-C1-3-G3/D4 replay).
	Digest string
}

// ExplanationMatrix returns the Confidence Explanation Matrix (WS-C-M3-D4):
// one row per declared corpus item, in declared corpus order, covering
// evaluated and not-evaluated items alike.
func (e *WeightedEvaluation) ExplanationMatrix() []ConfidenceExplanation {
	out := make([]ConfidenceExplanation, len(e.explanations))
	copy(out, e.explanations)
	return out
}

// EvaluationReplayPin is the replay anchor of a weighted evaluation: every
// element is recoverable from the persisted FA-PERSPECTIVE record, the
// formed working set and the declared canonical confidence inputs alone —
// no external state, no ambient context (derived replay posture; MC11-F4).
type EvaluationReplayPin struct {
	PerspectiveID              string
	PerspectiveVersion         string
	PerspectiveExecutionDigest string
	WorkingSetDigest           string
	ProfileApplied             bool
	CanonicalInputsDigest      string
	RequestedBy                string
	ExecutedBy                 string
	Provider                   string
	KnowledgeState             string
	ReasoningGoal              string
	Digest                     string
}

// ReplayPin derives the evaluation replay anchor.
func (e *WeightedEvaluation) ReplayPin() EvaluationReplayPin {
	return EvaluationReplayPin{
		PerspectiveID:              e.PerspectiveID,
		PerspectiveVersion:         e.PerspectiveVersion,
		PerspectiveExecutionDigest: e.PerspectiveExecutionDigest,
		WorkingSetDigest:           e.WorkingSetDigest,
		ProfileApplied:             e.ProfileApplied,
		CanonicalInputsDigest:      e.CanonicalInputsDigest,
		RequestedBy:                e.RequestedBy,
		ExecutedBy:                 e.ExecutedBy,
		Provider:                   e.Provider,
		KnowledgeState:             e.KnowledgeState,
		ReasoningGoal:              e.ReasoningGoal,
		Digest:                     e.Digest,
	}
}

// EvaluateWorkingSet applies the executed perspective's Perspective
// Confidence Profile to a formed Initial Working Set over the caller-declared
// canonical confidence inputs. Failures are typed ET-1 and fail closed. The
// stage performs no store access of any kind.
//
// Lineage is enforced: the evaluation consumes exactly the executed
// perspective the working set was formed from (RS-3 → RS-4 → evaluation) —
// a cross-perspective weighting is refused. An explicit-None working set
// (DG-06 DP-P9) evaluates the canonical ordering unweighted and must not be
// evaluated against an executed perspective.
func EvaluateWorkingSet(ws *WorkingSet, exec *Execution, canonical []CanonicalConfidence) (*WeightedEvaluation, error) {
	if ws == nil {
		return nil, store.ET1("confidence", "", "", "confidence evaluation requires a formed Initial Working Set (RS-4 outcome; DG-10)")
	}
	if !trimNonEmpty(ws.RequestedBy) || !trimNonEmpty(ws.ExecutedBy) {
		return nil, store.ET1("confidence", "", "Attribution", "DP-ID-E attribution roles Requested By / Executed By are mandatory on the evaluation stage; no anonymous execution")
	}
	if !trimNonEmpty(ws.Provider) {
		return nil, store.ET1("confidence", "", "Provider", "provider designation is mandatory evaluation provenance (DG-08 DP-ID-C); carried as provenance, never authority")
	}
	if !trimNonEmpty(ws.KnowledgeState) {
		return nil, store.ET1("confidence", "", "Knowledge State", "knowledge-state designation is the mandatory evaluation replay pin (R-2 replay-required input)")
	}
	if ws.ExplicitNone {
		if exec != nil {
			return nil, store.ET1("confidence", "", "Lineage", "an explicit-None working set discloses that no Perspective executed and cannot be evaluated against an executed perspective (DG-06 DP-P9)")
		}
	} else {
		if exec == nil {
			return nil, store.ET1("confidence", "", "Lineage", "confidence evaluation requires the executed perspective the working set was formed from (RS-3 → RS-4 → evaluation lineage; DG-10)")
		}
		if exec.PerspectiveID != ws.PerspectiveID || exec.PerspectiveVersion != ws.PerspectiveVersion ||
			exec.Digest != ws.PerspectiveExecutionDigest {
			return nil, store.ET1("confidence", "", "Lineage",
				fmt.Sprintf("the executed perspective %s@%s is not the perspective the working set was formed from %s@%s — cross-perspective weighting is refused (RS-3 → RS-4 → evaluation lineage)",
					exec.PerspectiveID, exec.PerspectiveVersion, ws.PerspectiveID, ws.PerspectiveVersion))
		}
	}

	e := &WeightedEvaluation{
		RequestedBy:    ws.RequestedBy,
		ExecutedBy:     ws.ExecutedBy,
		Provider:       ws.Provider,
		KnowledgeState: ws.KnowledgeState,
		ReasoningGoal:  ws.ReasoningGoal,
	}
	if exec != nil {
		e.PerspectiveID = exec.PerspectiveID
		e.PerspectiveVersion = exec.PerspectiveVersion
		e.PerspectiveExecutionDigest = exec.Digest
		var err error
		e.rules, err = confidenceProfileCarriage(exec.Configuration)
		if err != nil {
			return nil, err
		}
		e.ProfileApplied = e.rules != nil
	} else {
		e.ExplicitNone = true
	}
	e.WorkingSetDigest = ws.Digest

	// Canonical confidence inputs: reference boundary (INV-8-20; DG-08
	// DP-ID-A), closed decimal precision, no duplicates and full coverage of
	// the admitted working set — an included item without a declared
	// canonical basis is refused (weighting cannot create confidence,
	// RAT-C1-3-F2) and an input outside the admitted working set is refused
	// (no unanchored evaluation of non-selected records).
	inputs, err := canonicalConfidenceInputs(canonical, ws)
	if err != nil {
		return nil, err
	}
	e.CanonicalInputsDigest = canonicalInputsDigest(canonical)

	// Weighting: first-applicable-rule-wins over the profile (declared
	// order); unbounded weights are impossible by carriage validation, so
	// the derived evaluation can never exceed the canonical confidence
	// (AC-C1-3-8 by construction).
	type weighted struct {
		row EvaluatedItem
		num int64 // exact derived numerator, 12-fractional-digit scale
	}
	evaluated := make([]weighted, 0, len(ws.Items))
	byReference := make(map[gen.RecordReference]int, len(ws.Items))
	for _, item := range ws.Items {
		in := inputs[inputKey(item.Reference)]
		weightNum := int64(confidenceScale)
		decided := -1
		conflict := -1
		if e.rules != nil {
			for i := range e.rules {
				if e.rules[i].applies(item.Reference) {
					if decided < 0 {
						decided = i
						weightNum, _ = parseConfidenceDecimal("Weight", e.rules[i].Weight) // validated at carriage parse
					} else if conflict < 0 {
						conflict = i
					}
				}
			}
		}
		derived := weightNum * in.numerator // exact product, 12-fractional-digit scale
		row := weighted{
			num: derived,
			row: EvaluatedItem{
				Reference:           item.Reference,
				CanonicalConfidence: in.declared,
				PerspectiveWeight:   ConfidenceWeightUnweighted,
				Weighted:            decided >= 0,
				RuleIndex:           -1,
				DerivedEvaluation:   renderDerived(derived),
			},
		}
		switch {
		case e.ExplicitNone:
			row.row.Explanation = fmt.Sprintf("explicit-None posture — no Perspective executed; the canonical confidence %s is carried unweighted and canonical ordering is retained (DG-06 DP-P9; ADDENDUM-04 §9 D1)", in.declared)
		case decided >= 0:
			row.row.PerspectiveWeight = e.rules[decided].Weight
			row.row.RuleIndex = decided + 1
			row.row.Explanation = fmt.Sprintf("weighted by Perspective confidence profile rule %d (weight %s): derived evaluation = canonical %s × %s = %s (action-scoped derivation; canonical confidence unchanged — ADDENDUM-04 §2)",
				decided+1, e.rules[decided].Weight, in.declared, e.rules[decided].Weight, renderDerived(derived))
			if conflict >= 0 {
				row.row.Explanation += fmt.Sprintf("; profile rule %d also matched this item with weight %s — the conflicting weighting criteria are resolved by declared order (first-applicable-wins) and disclosed (ADDENDUM-04 §9 D3)",
					conflict+1, e.rules[conflict].Weight)
			}
		default:
			row.row.Explanation = fmt.Sprintf("no profile rule matched — the canonical confidence %s is carried unweighted (weight 1; profile absence is never inferred into influence — DP-P6)", in.declared)
		}
		byReference[item.Reference] = len(evaluated)
		evaluated = append(evaluated, row)
	}

	// Weighted evaluation order: descending derived evaluation, ties stable
	// in working-set order (deterministic; PC-3). The explicit-None posture
	// retains the working-set order — the canonical ordering is carried
	// unweighted and unchanged (DG-06 DP-P9; RAT-C1-3-D1).
	if !e.ExplicitNone {
		sort.SliceStable(evaluated, func(i, j int) bool {
			return evaluated[i].num > evaluated[j].num
		})
	}

	// Re-index the by-reference map over the evaluation order — the map
	// built during the working-set walk indexes the pre-sort slice and would
	// scramble the matrix rows after reordering.
	byReference = make(map[gen.RecordReference]int, len(evaluated))
	for i, w := range evaluated {
		byReference[w.row.Reference] = i
	}

	// Confidence Explanation Matrix over the declared corpus (declared
	// order): evaluated rows carry the derivation; excluded rows disclose
	// the not-evaluated posture.
	sel := ws.SelectionMatrix()
	matrix := make([]ConfidenceExplanation, 0, len(sel))
	for _, s := range sel {
		if !s.Included {
			matrix = append(matrix, ConfidenceExplanation{
				Reference:   s.Reference,
				Evaluated:   false,
				Explanation: "not evaluated — excluded by selection; the declared corpus member is outside the admitted working set and confidence weighting is not applied (IWS-3: weighting lives within the admitted corpus only)",
			})
			continue
		}
		idx, ok := byReference[s.Reference]
		if !ok {
			return nil, store.ET1("confidence", "", "Working Set",
				fmt.Sprintf("included working set item %s://%s is not covered by the weighted evaluation — internal evaluation inconsistency", s.Reference.TargetClass, s.Reference.Identifier))
		}
		row := evaluated[idx].row
		matrix = append(matrix, ConfidenceExplanation{
			Reference:           s.Reference,
			Evaluated:           true,
			CanonicalConfidence: row.CanonicalConfidence,
			PerspectiveWeight:   row.PerspectiveWeight,
			DerivedEvaluation:   row.DerivedEvaluation,
			Explanation:         row.Explanation,
		})
	}
	items := make([]EvaluatedItem, 0, len(evaluated))
	for _, w := range evaluated {
		items = append(items, w.row)
	}
	e.Items = items
	e.explanations = matrix
	e.Digest = evaluationDigest(e)
	return e, nil
}

// canonicalConfidenceInputs validates the declared canonical confidence
// inputs against the admitted working set: every input must be a typed,
// identified, locator-free reference (INV-8-20; DG-08 DP-ID-A) carrying a
// canonical confidence decimal; inputs are unique and fully cover the
// admitted working set. An included item without a declared canonical basis
// is refused — weighting cannot create confidence (RAT-C1-3-F2); an input
// outside the admitted working set is refused — no unanchored evaluation of
// non-selected records.
func canonicalConfidenceInputs(canonical []CanonicalConfidence, ws *WorkingSet) (map[string]canonicalInput, error) {
	inputs := make(map[string]canonicalInput, len(canonical))
	for i, in := range canonical {
		if !trimNonEmpty(in.Reference.TargetClass) {
			return nil, store.ET1("confidence", "", "TargetClass",
				fmt.Sprintf("declared canonical confidence input %d must carry a non-empty target class (typed reference boundary)", i+1))
		}
		if !trimNonEmpty(in.Reference.Identifier) {
			return nil, store.ET1("confidence", "", "Identifier",
				fmt.Sprintf("declared canonical confidence input %d must carry a non-empty identifier (DG-08 DP-ID-A)", i+1))
		}
		if in.Reference.Locator != nil {
			return nil, store.ET1("confidence", "INV-8-20", "Locator",
				fmt.Sprintf("declared canonical confidence input %d carries a persisted locator; locator-bearing linkage never resolves and never enters the runtime", i+1))
		}
		num, err := parseConfidenceDecimal("Canonical Confidence", in.Confidence)
		if err != nil {
			return nil, err
		}
		key := inputKey(in.Reference)
		if _, dup := inputs[key]; dup {
			return nil, store.ET1("confidence", "", "Reference",
				fmt.Sprintf("declared canonical confidence input %d duplicates %s://%s — one canonical basis per item, never two (AC-C1-3-5: attributable weighting)", i+1, in.Reference.TargetClass, in.Reference.Identifier))
		}
		inputs[key] = canonicalInput{numerator: num, declared: in.Confidence}
	}
	for _, item := range ws.Items {
		if _, ok := inputs[inputKey(item.Reference)]; !ok {
			return nil, store.ET1("confidence", "", "Canonical Confidence",
				fmt.Sprintf("included working set item %s://%s carries no declared canonical confidence — weighting cannot create confidence, every evaluated item needs its canonical basis (RAT-C1-3-F2)", item.Reference.TargetClass, item.Reference.Identifier))
		}
	}
	if len(canonical) > len(ws.Items) {
		return nil, store.ET1("confidence", "", "Canonical Confidence",
			"a declared canonical confidence input falls outside the admitted working set — no unanchored evaluation of non-selected records (IWS-2: selected items exist in the visible corpus before selection)")
	}
	return inputs, nil
}

// canonicalInput is one validated canonical confidence input: the exact
// numerator at the closed six-fractional-digit scale plus the declared
// rendering (carried unchanged — the canonical basis is never rewritten,
// AC-C1-3-3).
type canonicalInput struct {
	numerator int64
	declared  string
}

// inputKey is the canonical identity key of a declared input.
func inputKey(ref gen.RecordReference) string {
	return ref.TargetClass + "\x00" + ref.Identifier
}

// parseConfidenceDecimal parses a canonical confidence scalar: an unsigned
// decimal in [0,1] with a single integer digit and at most six fractional
// digits, into the exact integer numerator at the confidenceScale. The
// surface is closed and disclosed: no sign, no exponent, no leading zeros,
// no precision beyond six fractional digits (DP-P6 action-scoped
// derivation; RAT-C1-3-F2/F3 — an unbounded weight would be amplification).
func parseConfidenceDecimal(field, s string) (int64, error) {
	refuse := func(reason string) (int64, error) {
		return 0, store.ET1("confidence", "", field,
			fmt.Sprintf("%s %q is not a canonical confidence value: %s — the closed evaluation surface accepts unsigned decimals in [0,1] with at most six fractional digits (DP-P6 action-scoped; ADDENDUM-04 §3)", field, s, reason))
	}
	if !trimNonEmpty(s) {
		return refuse("the value is empty")
	}
	intPart, fracPart := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, fracPart = s[:i], s[i+1:]
	}
	if len(intPart) != 1 || intPart[0] < '0' || intPart[0] > '9' {
		return refuse("the integer part must be the single digit 0 or 1")
	}
	if intPart[0] == '1' && len(fracPart) > 0 {
		for i := 0; i < len(fracPart); i++ {
			if fracPart[i] != '0' {
				return refuse("the value exceeds 1")
			}
		}
	}
	if len(fracPart) > 6 {
		return refuse("more than six fractional digits")
	}
	for i := 0; i < len(fracPart); i++ {
		if fracPart[i] < '0' || fracPart[i] > '9' {
			return refuse("a non-digit fractional digit")
		}
	}
	num := int64(intPart[0]-'0') * confidenceScale
	for i := 0; i < len(fracPart); i++ {
		num += int64(fracPart[i]-'0') * pow10(5-i)
	}
	if num > confidenceScale {
		return refuse("the value exceeds 1")
	}
	return num, nil
}

// pow10 returns 10**n for small n.
func pow10(n int) int64 {
	out := int64(1)
	for i := 0; i < n; i++ {
		out *= 10
	}
	return out
}

// renderDerived renders the exact derived numerator (12-fractional-digit
// scale) as its canonical trimmed decimal: trailing zeros are trimmed and a
// whole value renders without a fractional part. The rendering is exact —
// the product of two ≤6-fractional-digit decimals is representable in twelve
// fractional digits, so no rounding ever occurs (PC-3 determinism;
// RAT-C1-3-G4 matrix reconstruction).
func renderDerived(num int64) string {
	const derivedScale = int64(confidenceScale) * int64(confidenceScale)
	intPart := num / derivedScale
	frac := num % derivedScale
	if frac == 0 {
		return fmt.Sprintf("%d", intPart)
	}
	digits := fmt.Sprintf("%012d", frac)
	trimmed := strings.TrimRight(digits, "0")
	return fmt.Sprintf("%d.%s", intPart, trimmed)
}

// canonicalInputsDigest is the canonical digest over the declared canonical
// confidence inputs in declared order — the canonical basis the weighting is
// attributable to (AC-C1-3-5).
func canonicalInputsDigest(canonical []CanonicalConfidence) string {
	h := sha256.New()
	for i, in := range canonical {
		writeDigestLine(h, fmt.Sprintf("input-%d-class", i+1), in.Reference.TargetClass)
		writeDigestLine(h, fmt.Sprintf("input-%d-identifier", i+1), in.Reference.Identifier)
		writeDigestLine(h, fmt.Sprintf("input-%d-confidence", i+1), in.Confidence)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// evaluationDigest derives the canonical evaluation digest: a SHA-256 over
// the perspective lineage, the explicit-None posture, the profile-applied
// posture, the attribution, the working-set digest, the canonical inputs
// digest and the weighted evaluation in weighted evaluation order. The
// derivation is deterministic — no timestamps, no ambient state, no
// map-order dependence (PC-3).
func evaluationDigest(e *WeightedEvaluation) string {
	h := sha256.New()
	writeDigestLine(h, "perspective-id", e.PerspectiveID)
	writeDigestLine(h, "perspective-version", e.PerspectiveVersion)
	writeDigestLine(h, "execution-digest", e.PerspectiveExecutionDigest)
	writeDigestLine(h, "working-set-digest", e.WorkingSetDigest)
	writeDigestLine(h, "explicit-none", fmt.Sprintf("%t", e.ExplicitNone))
	writeDigestLine(h, "profile-applied", fmt.Sprintf("%t", e.ProfileApplied))
	writeDigestLine(h, "requested-by", e.RequestedBy)
	writeDigestLine(h, "executed-by", e.ExecutedBy)
	writeDigestLine(h, "provider", e.Provider)
	writeDigestLine(h, "knowledge-state", e.KnowledgeState)
	writeDigestLine(h, "reasoning-goal", e.ReasoningGoal)
	writeDigestLine(h, "canonical-inputs-digest", e.CanonicalInputsDigest)
	for i, item := range e.Items {
		writeDigestLine(h, fmt.Sprintf("item-%d-class", i+1), item.Reference.TargetClass)
		writeDigestLine(h, fmt.Sprintf("item-%d-identifier", i+1), item.Reference.Identifier)
		writeDigestLine(h, fmt.Sprintf("item-%d-canonical", i+1), item.CanonicalConfidence)
		writeDigestLine(h, fmt.Sprintf("item-%d-weight", i+1), item.PerspectiveWeight)
		writeDigestLine(h, fmt.Sprintf("item-%d-weighted", i+1), fmt.Sprintf("%t", item.Weighted))
		writeDigestLine(h, fmt.Sprintf("item-%d-rule", i+1), fmt.Sprintf("%d", item.RuleIndex))
		writeDigestLine(h, fmt.Sprintf("item-%d-derived", i+1), item.DerivedEvaluation)
	}
	sum := h.Sum(nil)
	return hex.EncodeToString(sum)
}
