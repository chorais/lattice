// Tests for the Perspective Confidence Application stage (ECOS-F:15 WS-C,
// milestone M-C1-3; AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-04, with
// the Addendum-01 milestone acceptance gates and the Addendum-02 verification
// test matrix).
//
// Posture (mirroring the M-C1-1/M-C1-2 estates): stdlib testing only;
// failures are asserted as typed ET-1/ET-2 outcomes, never as untyped errors;
// the evaluation stage performs no store access — every refusal and every
// happy-path test additionally asserts the execution estate is untouched.
//
// The full RAT-C1-3 matrix is mandated this milestone (ADDENDUM-04 §13: all
// Golden, Dark, Failure and Integration tests must pass before the milestone
// may be marked COMPLETE · ACCEPTED):
//
//	Golden:      G1 (same corpus, different Perspective Confidence
//	             Profiles → different evaluation ordering, differences
//	             explained — the first Perspective/Confidence interaction),
//	             G2 (weighting affects selection — visible behavioural
//	             difference), G3 (replay reproduces weighted evaluation),
//	             G4 (Confidence Explanation Matrix reconstructs the
//	             weighting), G5 (profile attribution preserved)
//	Dark:        D1 (explicit None — canonical ordering retained),
//	             D2 (profile present but zero influence — no behavioural
//	             drift), D3 (conflicting weighting criteria — conflict
//	             disclosed), D4 (historical replay of weighting — weighting
//	             reproduced)
//	Failure:     F1 (canonical confidence mutation), F2 (perspective creates
//	             new confidence), F3 (promotes knowledge through
//	             confidence), F4 (confidence bypasses governance),
//	             F5 (weighting rewrites persisted records) — refused at the
//	             earliest boundary (Validate / Load / Invoke floors, the
//	             M-C1-1 posture) with the evaluation-boundary floors pinned
//	             additionally (closed carriage, closed decimal precision,
//	             canonical coverage)
//	Integration: I1 (perspective → working set → confidence evaluation),
//	             I2 (perspective → confidence → replay), I3 (perspective →
//	             confidence → explanation matrix), I4 (perspective →
//	             confidence → future lens consumption posture), I5
//	             (perspective → confidence → future engram provenance —
//	             provenance only, no engram mutation)
//
// The M-C1-3 boundary floors are additionally pinned: the Perspective
// Confidence Profile carriage is a closed surface {Class, Identifier,
// Weight} with weights bounded to [0,1] at six-fractional-digit precision
// (the derived evaluation can never exceed the canonical confidence —
// AC-C1-3-8 by construction), the canonical confidence inputs are typed,
// identified, locator-free, unique and fully covering the admitted working
// set, and the RS-3 → RS-4 → evaluation lineage is enforced on the stage.
package perspective

import (
	"fmt"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

func contains(s, sub string) bool { return strings.Contains(s, sub) }

// profileConfig returns a configuration carrying the declared Perspective
// Confidence Profile carriage (the M-C1-3 implementation posture; vocabulary
// deferred CAND-0118/CAND-0126).
func profileConfig(rules ...map[string]any) map[string]any {
	cfg := map[string]any{"note": "Configuration"}
	seq := make([]any, 0, len(rules))
	for _, rule := range rules {
		seq = append(seq, rule)
	}
	cfg[confidenceProfileCarriageKey] = seq
	return cfg
}

// mc13Canonical returns the fixed declared canonical confidence inputs of
// the M-C1-3 test estate, over mc12Corpus in declared order. The values are
// the canonical bases the weighting is derived from — declared by the caller,
// consumed read-only, never rewritten.
func mc13Canonical() []CanonicalConfidence {
	corpus := mc12Corpus()
	return []CanonicalConfidence{
		{Reference: corpus[0], Confidence: "0.86"}, // asrt-alpha-001
		{Reference: corpus[1], Confidence: "0.75"}, // asrt-beta-002
		{Reference: corpus[2], Confidence: "0.91"}, // asrt-gamma-003
		{Reference: corpus[3], Confidence: "0.98"}, // fa-engram-001
	}
}

// mc13Evaluated runs the full pipeline — load → invoke → form → evaluate —
// over a crafted perspective. The declared canonical bases are filtered to
// the admitted working set: the evaluation consumes the canonical bases of
// the items the working set admits, and any input outside the admitted set
// is refused typed by the stage itself (no unanchored evaluation).
func mc13Evaluated(t *testing.T, provider store.Store, id string, corpus []gen.RecordReference, canonical []CanonicalConfidence) *WeightedEvaluation {
	t.Helper()
	exec := mc12Executed(t, provider, id)
	ws := mc12Formed(t, exec, corpus)
	admitted := make(map[string]bool, len(ws.Items))
	for _, item := range ws.Items {
		admitted[inputKey(item.Reference)] = true
	}
	inputs := make([]CanonicalConfidence, 0, len(ws.Items))
	for _, in := range canonical {
		if admitted[inputKey(in.Reference)] {
			inputs = append(inputs, in)
		}
	}
	if len(inputs) != len(ws.Items) {
		t.Fatalf("declared canonical bases do not cover the admitted working set of %s: %d inputs over %d items", id, len(inputs), len(ws.Items))
	}
	ev, err := EvaluateWorkingSet(ws, exec, inputs)
	if err != nil {
		t.Fatalf("evaluate working set %s: %v", id, err)
	}
	return ev
}

// mc13Order returns the evaluated identifiers in weighted evaluation order.
func mc13Order(ev *WeightedEvaluation) []string {
	order := make([]string, 0, len(ev.Items))
	for _, item := range ev.Items {
		order = append(order, item.Reference.Identifier)
	}
	return order
}

// mc13MatrixRow indexes the Confidence Explanation Matrix by identifier.
func mc13MatrixRow(ev *WeightedEvaluation, identifier string) ConfidenceExplanation {
	for _, row := range ev.ExplanationMatrix() {
		if row.Reference.Identifier == identifier {
			return row
		}
	}
	return ConfidenceExplanation{}
}

// mergeConfig merges the declared carriages into one configuration mapping
// (selection M-C1-2 + profile M-C1-3 composition in the test estate).
func mergeConfig(parts ...map[string]any) map[string]any {
	cfg := map[string]any{"note": "Configuration"}
	for _, part := range parts {
		for k, v := range part {
			if k == "note" {
				continue
			}
			cfg[k] = v
		}
	}
	return cfg
}

// TestRATC13G1ProfileDrivenEvaluationDivergence — Golden G1: same corpus,
// different Perspective Confidence Profiles, different evaluation ordering —
// the first replayable, attributable and explainable interaction between
// Perspective and Confidence (ADDENDUM-04 §14) — and every difference is
// explained by the Confidence Explanation Matrix.
func TestRATC13G1ProfileDrivenEvaluationDivergence(t *testing.T) {
	provider := openProvider(t)
	// Perspective A boosts beta relative to alpha; Perspective B boosts
	// alpha and demotes the engram. Weights never exceed 1, so weighting can
	// only preserve or diminish the canonical basis — the divergence is a
	// genuine profile effect, never an amplification.
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-g1a", LifecycleActive,
		profileConfig(
			map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"},
			map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.2"},
		)))
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-g1b", LifecycleActive,
		profileConfig(
			map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.99"},
			map[string]any{"Identifier": "fa-engram-001", "Weight": "0.1"},
		)))

	corpus := mc12Corpus()
	canonical := mc13Canonical()
	orderA := mc13Order(mc13Evaluated(t, provider, "fa-perspective-c13-g1a", corpus, canonical))
	orderB := mc13Order(mc13Evaluated(t, provider, "fa-perspective-c13-g1b", corpus, canonical))
	canonicalOrder := []string{"asrt-alpha-001", "asrt-beta-002", "asrt-gamma-003", "fa-engram-001"}

	if fmt.Sprint(orderA) == fmt.Sprint(orderB) {
		t.Fatalf("different profiles produced the same evaluation ordering: %v", orderA)
	}
	if fmt.Sprint(orderA) == fmt.Sprint(canonicalOrder) || fmt.Sprint(orderB) == fmt.Sprint(canonicalOrder) {
		t.Fatalf("profile weighting did not change the evaluation ordering: A %v B %v", orderA, orderB)
	}

	// Differences explained: every re-weighted item carries its declared
	// weight and a profile-rule explanation.
	evA := mc13Evaluated(t, provider, "fa-perspective-c13-g1a", corpus, canonical)
	row := mc13MatrixRow(evA, "asrt-alpha-001")
	if row.PerspectiveWeight != "0.2" || row.DerivedEvaluation != "0.172" {
		t.Fatalf("alpha weighting not explained by the matrix: %+v", row)
	}
	if row.Explanation == "" || !contains(row.Explanation, "weighted by Perspective confidence profile rule") {
		t.Fatalf("alpha weighting explanation missing: %q", row.Explanation)
	}
	rowB := mc13MatrixRow(mc13Evaluated(t, provider, "fa-perspective-c13-g1b", corpus, canonical), "fa-engram-001")
	if rowB.PerspectiveWeight != "0.1" || rowB.DerivedEvaluation != "0.098" {
		t.Fatalf("engram weighting not explained by the matrix: %+v", rowB)
	}
}

// TestRATC13G2WeightingAffectsSelection — Golden G2: Perspective weighting
// affects selection — a visible behavioural difference. The admitted working
// set is unchanged (IWS-3: weighting lives within the admitted corpus; the
// working set may change through selection, not through weighting), but the
// weighted evaluation order — what the understanding stages consume first —
// demonstrably changes against the unweighted posture.
func TestRATC13G2WeightingAffectsSelection(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-g2", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-gamma-003", "Weight": "0.5"})))

	corpus := mc12Corpus()
	canonical := mc13Canonical()
	ev := mc13Evaluated(t, provider, "fa-perspective-c13-g2", corpus, canonical)

	// Unweighted posture: the engram leads, then gamma (0.91), alpha (0.86),
	// beta (0.75). Weighting gamma to 0.455 demotes it below alpha and beta.
	order := mc13Order(ev)
	want := []string{"fa-engram-001", "asrt-alpha-001", "asrt-beta-002", "asrt-gamma-003"}
	if fmt.Sprint(order) != fmt.Sprint(want) {
		t.Fatalf("weighting did not reorder the evaluation: got %v want %v", order, want)
	}
	row := mc13MatrixRow(ev, "asrt-gamma-003")
	if row.PerspectiveWeight != "0.5" || row.DerivedEvaluation != "0.455" {
		t.Fatalf("gamma demotion not explained: %+v", row)
	}
}

// TestRATC13G3ReplayReproducesWeightedEvaluation — Golden G3: replay
// reproduces the weighted evaluation — the full pipeline (craft → load →
// invoke → form → evaluate) run twice over the persisted record yields the
// identical evaluation digest and identical items (PC-3 determinism;
// AC-C1-3-4).
func TestRATC13G3ReplayReproducesWeightedEvaluation(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-g3", LifecycleActive,
		profileConfig(
			map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"},
			map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.2"},
		)))
	corpus := mc12Corpus()
	canonical := mc13Canonical()

	first := mc13Evaluated(t, provider, "fa-perspective-c13-g3", corpus, canonical)
	second := mc13Evaluated(t, provider, "fa-perspective-c13-g3", corpus, canonical)

	if first.Digest == "" || first.Digest != second.Digest {
		t.Fatalf("weighted evaluation replay diverged: %q vs %q", first.Digest, second.Digest)
	}
	if fmt.Sprint(mc13Order(first)) != fmt.Sprint(mc13Order(second)) {
		t.Fatalf("weighted evaluation replay reordered: %v vs %v", mc13Order(first), mc13Order(second))
	}
	matrixA, matrixB := first.ExplanationMatrix(), second.ExplanationMatrix()
	if len(matrixA) != len(matrixB) {
		t.Fatalf("weighted evaluation replay changed the matrix size: %d vs %d", len(matrixA), len(matrixB))
	}
	for i := range matrixA {
		if matrixA[i].CanonicalConfidence != matrixB[i].CanonicalConfidence ||
			matrixA[i].PerspectiveWeight != matrixB[i].PerspectiveWeight ||
			matrixA[i].DerivedEvaluation != matrixB[i].DerivedEvaluation {
			t.Fatalf("weighted evaluation replay matrix diverged at row %d", i)
		}
	}
}

// TestRATC13G4ExplanationMatrixReconstructsWeighting — Golden G4: the
// Confidence Explanation Matrix reconstructs the weighting — for every
// evaluated item the row carries the canonical confidence, the perspective
// weight and the derived evaluation, and the derivation recomputes exactly
// from the row values alone (ADDENDUM-04 §6); excluded items disclose the
// not-evaluated posture.
func TestRATC13G4ExplanationMatrixReconstructsWeighting(t *testing.T) {
	provider := openProvider(t)
	// Selection carriage (M-C1-2) and confidence profile (M-C1-3) compose:
	// the excluded item is disclosed as not evaluated; the admitted items
	// carry the weighting.
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-g4", LifecycleActive,
		mergeConfig(
			selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"}),
			profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.8"}),
		)))

	corpus := mc12Corpus()
	canonical := mc13Canonical()
	ev := mc13Evaluated(t, provider, "fa-perspective-c13-g4", corpus, canonical)

	rows := ev.ExplanationMatrix()
	if len(rows) != len(corpus) {
		t.Fatalf("matrix does not cover the declared corpus: %d rows over %d items", len(rows), len(corpus))
	}
	for i, row := range rows {
		if row.Reference != corpus[i] {
			t.Fatalf("matrix row %d out of declared corpus order", i)
		}
		if row.Reference.Identifier == "asrt-beta-002" {
			if row.Evaluated {
				t.Fatalf("excluded item evaluated: %+v", row)
			}
			if !contains(row.Explanation, "not evaluated") {
				t.Fatalf("excluded item posture not disclosed: %q", row.Explanation)
			}
			continue
		}
		if !row.Evaluated {
			t.Fatalf("included item not evaluated: %+v", row)
		}
		// The derivation recomputes exactly from the row values alone.
		canonicalNum, err := parseConfidenceDecimal("test", row.CanonicalConfidence)
		if err != nil {
			t.Fatalf("matrix row %d canonical confidence unparseable: %v", i, err)
		}
		weightNum, err := parseConfidenceDecimal("test", row.PerspectiveWeight)
		if err != nil {
			t.Fatalf("matrix row %d perspective weight unparseable: %v", i, err)
		}
		if want := renderDerived(canonicalNum * weightNum); want != row.DerivedEvaluation {
			t.Fatalf("matrix row %d does not reconstruct the weighting: %s × %s = %s, matrix carries %q",
				i, row.CanonicalConfidence, row.PerspectiveWeight, want, row.DerivedEvaluation)
		}
		if row.Explanation == "" {
			t.Fatalf("matrix row %d carries no explanation", i)
		}
	}
	row := mc13MatrixRow(ev, "asrt-alpha-001")
	if row.PerspectiveWeight != "0.8" || row.DerivedEvaluation != "0.688" {
		t.Fatalf("alpha weighting not carried onto the matrix: %+v", row)
	}
}

// TestRATC13G5ProfileAttributionPreserved — Golden G5: Perspective profile
// attribution preserved — the evaluation carries the perspective lineage
// (identity, version, RS-3 execution digest), the RS-4 working set lineage
// and the full invocation attribution onto the outcome and its replay pin
// (AC-C1-3-5).
func TestRATC13G5ProfileAttributionPreserved(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-g5", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	exec := mc12Executed(t, provider, "fa-perspective-c13-g5")
	corpus := mc12Corpus()
	canonical := mc13Canonical()
	before := enumerateCount(t, provider)

	ws := mc12Formed(t, exec, corpus)
	ev, err := EvaluateWorkingSet(ws, exec, canonical)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}

	if ev.PerspectiveID != exec.PerspectiveID || ev.PerspectiveVersion != exec.PerspectiveVersion {
		t.Fatalf("perspective lineage not carried: %s@%s != %s@%s",
			ev.PerspectiveID, ev.PerspectiveVersion, exec.PerspectiveID, exec.PerspectiveVersion)
	}
	if ev.PerspectiveExecutionDigest != exec.Digest || ev.WorkingSetDigest != ws.Digest {
		t.Fatalf("execution/working-set lineage not carried: %+v", ev)
	}
	if ev.RequestedBy != ws.RequestedBy || ev.ExecutedBy != ws.ExecutedBy ||
		ev.Provider != ws.Provider || ev.KnowledgeState != ws.KnowledgeState ||
		ev.ReasoningGoal != ws.ReasoningGoal {
		t.Fatalf("attribution not carried onto the evaluation: %+v", ev)
	}
	pin := ev.ReplayPin()
	if pin.PerspectiveID != exec.PerspectiveID || pin.PerspectiveExecutionDigest != exec.Digest ||
		pin.WorkingSetDigest != ws.Digest || !pin.ProfileApplied {
		t.Fatalf("replay pin loses profile attribution: %+v", pin)
	}
	if pin.RequestedBy != ws.RequestedBy || pin.ExecutedBy != ws.ExecutedBy ||
		pin.Provider != ws.Provider || pin.KnowledgeState != ws.KnowledgeState ||
		pin.ReasoningGoal != ws.ReasoningGoal {
		t.Fatalf("replay pin loses end-to-end attribution: %+v", pin)
	}
	if pin.Digest != ev.Digest || pin.CanonicalInputsDigest != canonicalInputsDigest(canonical) {
		t.Fatalf("replay pin loses the evaluation digest or canonical basis: %+v", pin)
	}
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("evaluation wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC13D1ExplicitNoneCanonicalOrdering — Dark D1: Explicit None
// Perspective — canonical ordering retained. No perspective executed, every
// item is carried unweighted and the evaluation order is the working set
// order (DG-06 DP-P9; honest posture, nothing fabricated).
func TestRATC13D1ExplicitNoneCanonicalOrdering(t *testing.T) {
	corpus := mc12Corpus()
	ws, err := FormInitialWorkingSet(nil, invocation(), corpus)
	if err != nil {
		t.Fatalf("form explicit-None working set: %v", err)
	}
	ev, err := EvaluateWorkingSet(ws, nil, mc13Canonical())
	if err != nil {
		t.Fatalf("evaluate explicit-None working set: %v", err)
	}
	if !ev.ExplicitNone || ev.ProfileApplied {
		t.Fatalf("explicit-None posture not disclosed: %+v", ev)
	}
	if fmt.Sprint(mc13Order(ev)) != fmt.Sprint([]string{"asrt-alpha-001", "asrt-beta-002", "asrt-gamma-003", "fa-engram-001"}) {
		t.Fatalf("explicit-None evaluation reordered the canonical ordering: %v", mc13Order(ev))
	}
	for i, item := range ev.Items {
		if item.PerspectiveWeight != ConfidenceWeightUnweighted || item.DerivedEvaluation != item.CanonicalConfidence {
			t.Fatalf("explicit-None item %d weighted: %+v", i, item)
		}
		if !contains(item.Explanation, "explicit-None posture") {
			t.Fatalf("explicit-None item %d posture not disclosed: %q", i, item.Explanation)
		}
	}
}

// TestRATC13D2ZeroInfluenceProfileNoDrift — Dark D2: profile present but
// zero influence — no behavioural drift. A profile whose declared weights are
// all "1" is disclosed (ProfileApplied) but produces exactly the unweighted
// behaviour: identical canonical confidences, identical derived evaluations
// and identical ordering (ADDENDUM-04 §9 D2).
func TestRATC13D2ZeroInfluenceProfileNoDrift(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-d2a", LifecycleActive,
		profileConfig(
			map[string]any{"Identifier": "asrt-alpha-001", "Weight": "1"},
			map[string]any{"Identifier": "fa-engram-001", "Weight": "1.0"},
		)))
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-d2b", LifecycleActive,
		map[string]any{"note": "Configuration"}))

	corpus := mc12Corpus()
	canonical := mc13Canonical()
	withProfile := mc13Evaluated(t, provider, "fa-perspective-c13-d2a", corpus, canonical)
	withoutProfile := mc13Evaluated(t, provider, "fa-perspective-c13-d2b", corpus, canonical)

	if !withProfile.ProfileApplied {
		t.Fatalf("zero-influence profile not disclosed: %+v", withProfile)
	}
	if withoutProfile.ProfileApplied {
		t.Fatalf("unweighted posture disclosed as profile-applied: %+v", withoutProfile)
	}
	a, b := mc13Order(withProfile), mc13Order(withoutProfile)
	if fmt.Sprint(a) != fmt.Sprint(b) {
		t.Fatalf("zero-influence profile drifted the ordering: %v vs %v", a, b)
	}
	for i := range withProfile.Items {
		if withProfile.Items[i].CanonicalConfidence != withoutProfile.Items[i].CanonicalConfidence ||
			withProfile.Items[i].DerivedEvaluation != withoutProfile.Items[i].DerivedEvaluation {
			t.Fatalf("zero-influence profile drifted item %d: %+v vs %+v", i, withProfile.Items[i], withoutProfile.Items[i])
		}
	}
}

// TestRATC13D3ConflictingWeightsDisclosed — Dark D3: conflicting weighting
// criteria — conflict disclosed. Two profile rules matching the same item
// resolve by declared order (first-applicable-wins) and the conflict is
// disclosed in the item explanation and the matrix (ADDENDUM-04 §9 D3).
func TestRATC13D3ConflictingWeightsDisclosed(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-d3", LifecycleActive,
		profileConfig(
			map[string]any{"Class": "FA-ASSERTION", "Weight": "0.4"},
			map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.9"},
		)))

	corpus := mc12Corpus()
	ev := mc13Evaluated(t, provider, "fa-perspective-c13-d3", corpus, mc13Canonical())

	row := mc13MatrixRow(ev, "asrt-alpha-001")
	// Rule 1 decided; rule 2 also matched — disclosed, never silently
	// resolved.
	if row.PerspectiveWeight != "0.4" || row.DerivedEvaluation != "0.344" {
		t.Fatalf("first-applicable-wins not honoured: %+v", row)
	}
	if !contains(row.Explanation, "profile rule 2 also matched") ||
		!contains(row.Explanation, "first-applicable-wins") {
		t.Fatalf("conflicting weighting criteria not disclosed: %q", row.Explanation)
	}
	// The explanation reaches the matrix row.
	if !contains(mc13MatrixRow(ev, "asrt-alpha-001").Explanation, "conflicting weighting criteria") {
		t.Fatalf("conflict disclosure missing from the matrix: %+v", mc13MatrixRow(ev, "asrt-alpha-001"))
	}
}

// TestRATC13D4HistoricalReplayWeightingReproduced — Dark D4: historical
// replay of weighting — weighting reproduced. The persisted perspective is
// re-opened through a fresh provider handle over the same root and the full
// pipeline re-derives the identical weighted evaluation from the persisted
// record alone (the derived replay posture; MC11-F4 carried forward).
func TestRATC13D4HistoricalReplayWeightingReproduced(t *testing.T) {
	root := t.TempDir() // captured explicitly — a repeat t.TempDir() call returns the same dir
	provider := openProviderAt(t, root)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-d4", LifecycleActive,
		profileConfig(
			map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"},
			map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.2"},
		)))
	corpus := mc12Corpus()
	canonical := mc13Canonical()
	first := mc13Evaluated(t, provider, "fa-perspective-c13-d4", corpus, canonical)

	// Historical replay: a fresh provider handle over the same root — the
	// weighting is reproduced from the persisted record alone.
	replayed := mc13Evaluated(t, openProviderAt(t, root), "fa-perspective-c13-d4", corpus, canonical)
	if first.Digest != replayed.Digest {
		t.Fatalf("historical replay diverged: %q vs %q", first.Digest, replayed.Digest)
	}
	if fmt.Sprint(mc13Order(first)) != fmt.Sprint(mc13Order(replayed)) {
		t.Fatalf("historical replay reordered the weighting: %v vs %v", mc13Order(first), mc13Order(replayed))
	}
	if first.ReplayPin().Digest != replayed.ReplayPin().Digest {
		t.Fatalf("historical replay pin diverged: %+v vs %+v", first.ReplayPin(), replayed.ReplayPin())
	}
}

// TestRATC13F1CanonicalMutationRefused — Failure F1: canonical confidence
// mutation — refused. Any confidence-named directive other than the exact
// M-C1-3 profile carriage key is refused typed at the earliest boundary
// (Validate / Load floor, the M-C1-1 posture); the profile key itself is
// admitted by exact-key exemption only, and near-miss keys remain refused.
func TestRATC13F1CanonicalMutationRefused(t *testing.T) {
	provider := openProvider(t)
	for i, probe := range []struct{ key, label string }{
		{"Canonical Confidence", "canonical-confidence mutation directive"},
		{"Confidence Mutation", "confidence-mutation directive"},
		{"Confidence Promotion", "confidence-promotion directive"},
		{"Confidence Governance", "confidence-governance directive"},
		{"Confidence Profile Weights", "near-miss profile key"},
	} {
		id := fmt.Sprintf("fa-perspective-c13-f1-%d", i)
		craftPerspective(t, provider, basePerspective(id, LifecycleActive,
			map[string]any{"note": "Configuration", probe.key: "0.99"}))
		_, err := Load(provider, id)
		wantET1(t, err, "load of "+probe.label)
	}

	// Positive pin: the exact profile carriage key is admitted past the
	// floor (ADDENDUM-04 §5 — the one Authority-authorised weighting
	// surface), validated, and executes weighted.
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-f1-ok", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	ev := mc13Evaluated(t, provider, "fa-perspective-c13-f1-ok", mc12Corpus(), mc13Canonical())
	if !ev.ProfileApplied {
		t.Fatalf("authorised profile carriage not applied: %+v", ev)
	}
}

// TestRATC13F2PerspectiveCreatesConfidenceRefused — Failure F2: perspective
// creates new confidence — refused. An included working set item without a
// declared canonical basis is refused (weighting cannot create confidence —
// every evaluation needs its canonical basis), and a weight above 1 —
// an amplification — is refused at the profile carriage.
func TestRATC13F2PerspectiveCreatesConfidenceRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-f2", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	exec := mc12Executed(t, provider, "fa-perspective-c13-f2")
	corpus := mc12Corpus()

	// The engram's canonical basis is withheld — the evaluation refuses
	// rather than fabricating or defaulting a confidence.
	withheld := []CanonicalConfidence{
		{Reference: corpus[0], Confidence: "0.86"},
		{Reference: corpus[1], Confidence: "0.75"},
		{Reference: corpus[2], Confidence: "0.91"},
	}
	ws := mc12Formed(t, exec, corpus)
	_, err := EvaluateWorkingSet(ws, exec, withheld)
	wantET1(t, err, "evaluation of an item without a declared canonical basis")

	// A weight above 1 is refused at the carriage — the derived evaluation
	// may preserve or diminish the canonical confidence, never amplify it.
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-f2b", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "1.5"})))
	loaded, err := Load(provider, "fa-perspective-c13-f2b")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	_, err = Invoke(loaded, invocation())
	wantET1(t, err, "amplifying weight above 1")
}

// TestRATC13F3PromotionThroughConfidenceRefused — Failure F3: perspective
// promotes knowledge through confidence — refused. Promotion reads Fact
// Status and promotion authority (ADR-0117; ADR-0118 D-4; the WS-B-5 estate
// pins confidence-blindness) and no confidence rule reaches it; the
// evaluation stage exposes no promotion surface at all, and the weight bound
// makes the derivation structurally unable to exceed the canonical basis:
// even a maximal canonical confidence under a maximal profile weight yields
// no promotion.
func TestRATC13F3PromotionThroughConfidenceRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-f3", LifecycleActive,
		profileConfig(map[string]any{"Class": "FA-ASSERTION", "Weight": "1"})))
	corpus := mc12Corpus()
	maximal := []CanonicalConfidence{
		{Reference: corpus[0], Confidence: "1"},
		{Reference: corpus[1], Confidence: "1"},
		{Reference: corpus[2], Confidence: "1"},
		{Reference: corpus[3], Confidence: "1"},
	}
	before := enumerateCount(t, provider)
	ev := mc13Evaluated(t, provider, "fa-perspective-c13-f3", corpus, maximal)
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("evaluation wrote to the execution estate: %d -> %d records", before, after)
	}

	// The derived evaluation never exceeds the canonical confidence —
	// promotion through confidence is structurally impossible (AC-C1-3-8
	// by construction).
	for i, item := range ev.Items {
		canonicalNum, err := parseConfidenceDecimal("test", item.CanonicalConfidence)
		if err != nil {
			t.Fatalf("item %d canonical unparseable: %v", i, err)
		}
		weightNum, err := parseConfidenceDecimal("test", item.PerspectiveWeight)
		if err != nil {
			t.Fatalf("item %d weight unparseable: %v", i, err)
		}
		if item.DerivedEvaluation != renderDerived(canonicalNum*weightNum) {
			t.Fatalf("item %d derived evaluation is not the exact product: %+v", i, item)
		}
		if item.DerivedEvaluation != item.CanonicalConfidence {
			t.Fatalf("item %d drifted from its canonical basis under a maximal profile: %+v", i, item)
		}
	}
	// The evaluation outcome carries no governance surface: no FA-ASSERTION,
	// FA-ENGRAM or FA-UNDERSTANDING-EVENT records were fabricated and the
	// Fact Status of the corpus is untouched (the outcome is a condition,
	// never a record).
	for _, probe := range []struct{ class, label string }{
		{"FA-ENGRAM", "engram"},
		{"FA-UNDERSTANDING-EVENT", "understanding event"},
	} {
		refs, err := provider.Enumerate(probe.class)
		if err != nil {
			t.Fatalf("enumerate %s estate: %v", probe.class, err)
		}
		if len(refs) != 0 {
			t.Fatalf("evaluation fabricated %s records: %+v", probe.label, refs)
		}
	}
}

// TestRATC13F4ConfidenceBypassesGovernanceRefused — Failure F4: confidence
// bypasses governance — refused. A confidence surface in Governance Rules is
// confidence governance and is refused at the earliest boundary (Validate /
// Load floor); a confidence-governance directive in Configuration is refused
// by the reserved-token floor.
func TestRATC13F4ConfidenceBypassesGovernanceRefused(t *testing.T) {
	provider := openProvider(t)
	p := basePerspective("fa-perspective-c13-f4a", LifecycleActive, map[string]any{"note": "Configuration"})
	p.GovernanceRules = map[string]any{"note": "Governance Rules", confidenceProfileCarriageKey: []any{
		map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"},
	}}
	craftPerspective(t, provider, p)
	_, err := Load(provider, "fa-perspective-c13-f4a")
	wantET1(t, err, "confidence profile in Governance Rules")

	craftPerspective(t, provider, basePerspective("fa-perspective-c13-f4b", LifecycleActive,
		map[string]any{"note": "Configuration", "Confidence Governance": "enabled"}))
	_, err = Load(provider, "fa-perspective-c13-f4b")
	wantET1(t, err, "confidence-governance directive")
}

// TestRATC13F5WeightingRewritesRecordsRefused — Failure F5: weighting
// rewrites persisted records — refused. The evaluation stage performs no
// store access of any kind (no store parameter exists on the stage), the
// profile carriage is a closed surface (a persistence directive inside a
// rule is refused typed), the declared canonical inputs are carried
// unchanged onto the outcome, and the working set digest is untouched by the
// evaluation.
func TestRATC13F5WeightingRewritesRecordsRefused(t *testing.T) {
	provider := openProvider(t)
	// A persistence directive inside a profile rule is refused — the carriage
	// is a closed surface. The violation carries no reserved token, so the
	// record persists and loads; the refusal lands typed at Invoke (the
	// earliest carriage-parsing boundary), and the evaluation re-derivation
	// refuses it too.
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-f5", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9", "Persist": "true"})))
	loaded, err := Load(provider, "fa-perspective-c13-f5")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	_, err = Invoke(loaded, invocation())
	wantET1(t, err, "persistence directive inside a profile rule")

	// The evaluation itself writes nothing: no store parameter exists on the
	// stage, the declared canonical inputs are carried unchanged onto the
	// outcome, and the working set digest is untouched.
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-f5-clean", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	corpus := mc12Corpus()
	canonical := mc13Canonical()
	exec := mc12Executed(t, provider, "fa-perspective-c13-f5-clean")
	ws := mc12Formed(t, exec, corpus)
	before := enumerateCount(t, provider)
	ev, err := EvaluateWorkingSet(ws, exec, canonical)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("evaluation wrote to the execution estate: %d -> %d records", before, after)
	}
	if ev.WorkingSetDigest != ws.Digest {
		t.Fatalf("evaluation disturbed the working set digest: %q vs %q", ev.WorkingSetDigest, ws.Digest)
	}
	for _, item := range ev.Items {
		for _, in := range canonical {
			if in.Reference == item.Reference && in.Confidence != item.CanonicalConfidence {
				t.Fatalf("evaluation rewrote the declared canonical basis of %s: %q vs %q",
					item.Reference.Identifier, item.CanonicalConfidence, in.Confidence)
			}
		}
	}
}

// TestRATC13I1PipelineWorkingSetToConfidence — Integration I1: perspective →
// working set → confidence evaluation. The weighting-present posture is
// carried from the RS-3 execution, the evaluation consumes exactly the RS-4
// working set lineage, and a profile-less perspective keeps the M-C1-1
// unweighted posture (WeightingPresent false).
func TestRATC13I1PipelineWorkingSetToConfidence(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-i1a", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-i1b", LifecycleActive,
		map[string]any{"note": "Configuration"}))

	corpus := mc12Corpus()
	canonical := mc13Canonical()

	execA := mc12Executed(t, provider, "fa-perspective-c13-i1a")
	if !execA.WeightingPresent {
		t.Fatalf("profile-bearing execution not disclosed as weighted: %+v", execA)
	}
	ws := mc12Formed(t, execA, corpus)
	ev, err := EvaluateWorkingSet(ws, execA, canonical)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if ev.WorkingSetDigest != ws.Digest || ev.PerspectiveExecutionDigest != execA.Digest {
		t.Fatalf("evaluation lost the RS-4 lineage: %+v", ev)
	}

	execB := mc12Executed(t, provider, "fa-perspective-c13-i1b")
	if execB.WeightingPresent {
		t.Fatalf("profile-less execution disclosed as weighted: %+v", execB)
	}
}

// TestRATC13I2PerspectiveConfidenceReplayPipeline — Integration I2:
// perspective → confidence → replay. Selection (M-C1-2) and weighting
// (M-C1-3) compose through the full pipeline, and re-running the pipeline
// over the persisted record reproduces the identical weighted evaluation.
func TestRATC13I2PerspectiveConfidenceReplayPipeline(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-i2", LifecycleActive,
		mergeConfig(
			selectionConfig(
				map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
				map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"},
			),
			profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.8"}),
		)))

	corpus := mc12Corpus()
	canonical := mc13Canonical()
	first := mc13Evaluated(t, provider, "fa-perspective-c13-i2", corpus, canonical)
	second := mc13Evaluated(t, provider, "fa-perspective-c13-i2", corpus, canonical)
	if first.Digest == "" || first.Digest != second.Digest {
		t.Fatalf("pipeline replay diverged: %q vs %q", first.Digest, second.Digest)
	}
	if len(first.Items) != 3 {
		t.Fatalf("selection exclusion not honoured through the composed pipeline: %+v", first.Items)
	}
	if row := mc13MatrixRow(first, "asrt-alpha-001"); row.PerspectiveWeight != "0.8" || row.DerivedEvaluation != "0.688" {
		t.Fatalf("profile weighting not honoured through the composed pipeline: %+v", row)
	}
}

// TestRATC13I3ExplanationMatrixCompleteness — Integration I3: perspective →
// confidence → explanation matrix. The matrix covers the declared corpus in
// declared order — evaluated rows for the admitted working set, the
// not-evaluated disclosure for excluded items (ADDENDUM-04 §6: what effect
// the Perspective had, and what effect it did not have).
func TestRATC13I3ExplanationMatrixCompleteness(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-i3", LifecycleActive,
		mergeConfig(
			selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"}),
			profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.8"}),
		)))

	corpus := mc12Corpus()
	rows := mc13Evaluated(t, provider, "fa-perspective-c13-i3", corpus, mc13Canonical()).ExplanationMatrix()
	if len(rows) != 4 {
		t.Fatalf("matrix does not cover the declared corpus: %d rows", len(rows))
	}
	want := []struct {
		identifier string
		evaluated  bool
		weight     string
	}{
		{"asrt-alpha-001", true, "0.8"},
		{"asrt-beta-002", false, ""},
		{"asrt-gamma-003", true, ConfidenceWeightUnweighted},
		{"fa-engram-001", true, ConfidenceWeightUnweighted},
	}
	for i, w := range want {
		row := rows[i]
		if row.Reference.Identifier != w.identifier || row.Evaluated != w.evaluated || row.PerspectiveWeight != w.weight {
			t.Fatalf("matrix row %d = %+v, want %+v", i, row, w)
		}
		if w.evaluated && row.DerivedEvaluation == "" {
			t.Fatalf("evaluated matrix row %d carries no derived evaluation: %+v", i, row)
		}
		if !w.evaluated && !contains(row.Explanation, "confidence weighting is not applied") {
			t.Fatalf("not-evaluated posture not disclosed at row %d: %q", i, row.Explanation)
		}
	}
}

// TestRATC13I4FutureLensConsumption — Integration I4: perspective →
// confidence → future lens consumption. The evaluation outcome is a typed
// consumable condition — every item remains a typed, identified, locator-free
// reference — and the evaluation depends only on the profile and the
// canonical inputs: two perspectives with identical selection and profile
// carriages but different lens chains produce identical evaluations, the
// lens carriage remaining on the Execution (RS-3) and never leaking into the
// evaluation.
func TestRATC13I4FutureLensConsumption(t *testing.T) {
	provider := openProvider(t)
	profile := profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})
	selection := selectionConfig(map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"})
	withChain := profile
	withChain[lensChainCarriageKey] = []any{
		map[string]any{"lens": "governance-lens", "version": "v1"},
	}
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-i4a", LifecycleActive, mergeConfig(selection, profile)))
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-i4b", LifecycleActive, mergeConfig(selection, withChain)))

	corpus := mc12Corpus()
	canonical := mc13Canonical()
	evA := mc13Evaluated(t, provider, "fa-perspective-c13-i4a", corpus, canonical)
	evB := mc13Evaluated(t, provider, "fa-perspective-c13-i4b", corpus, canonical)

	if fmt.Sprint(mc13Order(evA)) != fmt.Sprint(mc13Order(evB)) {
		t.Fatalf("lens carriage leaked into the evaluation: %v vs %v", mc13Order(evA), mc13Order(evB))
	}
	for i := range evA.Items {
		if evA.Items[i].Reference != evB.Items[i].Reference ||
			evA.Items[i].CanonicalConfidence != evB.Items[i].CanonicalConfidence ||
			evA.Items[i].PerspectiveWeight != evB.Items[i].PerspectiveWeight ||
			evA.Items[i].DerivedEvaluation != evB.Items[i].DerivedEvaluation {
			t.Fatalf("lens carriage leaked into the evaluation at item %d", i)
		}
	}
	for i, item := range evA.Items {
		if item.Reference.TargetClass == "" || item.Reference.Identifier == "" || item.Reference.Locator != nil {
			t.Fatalf("item %d is not a typed, locator-free reference: %+v", i, item.Reference)
		}
	}
}

// TestRATC13I5EngramProvenanceOnly — Integration I5: perspective →
// confidence → future engram provenance — provenance only, no engram
// mutation. The confidence pipeline fabricates no records of any kind: no
// FA-ENGRAM and no FA-UNDERSTANDING-EVENT records exist after the full
// pipeline, and the perspective estate is unchanged (the evaluation is a
// condition, never a record; MC11-F4 carried forward).
func TestRATC13I5EngramProvenanceOnly(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-i5", LifecycleActive,
		profileConfig(
			map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"},
			map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.2"},
		)))
	corpus := append(mc12Corpus(),
		gen.RecordReference{TargetClass: "FA-UNDERSTANDING-EVENT", Identifier: "fa-understanding-event-c13-i5"})
	// The extra corpus member is excluded by selection (no rule matches it,
	// so it is included... — instead it needs a canonical basis). It is
	// declared: coverage is full, nothing is fabricated.
	canonical := append(mc13Canonical(),
		CanonicalConfidence{Reference: corpus[4], Confidence: "0.5"})
	before := enumerateCount(t, provider)
	_ = mc13Evaluated(t, provider, "fa-perspective-c13-i5", corpus, canonical)

	for _, probe := range []struct{ class, label string }{
		{"FA-ENGRAM", "engram"},
		{"FA-UNDERSTANDING-EVENT", "understanding event"},
	} {
		refs, err := provider.Enumerate(probe.class)
		if err != nil {
			t.Fatalf("enumerate %s estate: %v", probe.class, err)
		}
		if len(refs) != 0 {
			t.Fatalf("confidence pipeline fabricated %s records: %+v", probe.label, refs)
		}
	}
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("confidence pipeline wrote to the perspective estate: %d -> %d records", before, after)
	}
}

// TestRATC13CarriageAndInputBoundaryRefusals — the M-C1-3 boundary floors:
// the Perspective Confidence Profile carriage is a closed surface (sequence
// of mappings over the closed key set {Class, Identifier, Weight}, every
// rule carrying at least one selector, weights bounded to [0,1] at
// six-fractional-digit precision); the canonical confidence inputs are typed,
// identified, locator-free (INV-8-20), unique and fully covering the admitted
// working set; and the RS-3 → RS-4 → evaluation lineage plus the invocation
// floors are enforced on the stage.
func TestRATC13CarriageAndInputBoundaryRefusals(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c13-floor", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	exec := mc12Executed(t, provider, "fa-perspective-c13-floor")
	corpus := mc12Corpus()
	ws := mc12Formed(t, exec, corpus)

	// Carriage surface refusals (re-derived on the evaluation stage from the
	// executed configuration — the same closed surface enforced at Invoke).
	direct := func(cfg map[string]any) *Execution {
		return &Execution{
			PerspectiveID: exec.PerspectiveID, PerspectiveVersion: exec.PerspectiveVersion, Digest: exec.Digest,
			Configuration: cfg,
		}
	}
	profile := func(rules ...map[string]any) *Execution {
		return direct(profileConfig(rules...))
	}
	eval := func(e *Execution, canonical []CanonicalConfidence) error {
		_, err := EvaluateWorkingSet(ws, e, canonical)
		return err
	}
	wantET1(t, eval(direct(map[string]any{confidenceProfileCarriageKey: "boost beta"}), mc13Canonical()),
		"profile carriage not a sequence")
	wantET1(t, eval(profile(map[string]any{"Weight": "0.9"}), mc13Canonical()),
		"profile rule without selectors")
	wantET1(t, eval(profile(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9", "Priority": "high"}), mc13Canonical()),
		"profile rule with an undeclared key")
	wantET1(t, eval(profile(map[string]any{"Identifier": "asrt-beta-002", "Weight": "1.5"}), mc13Canonical()),
		"weight above 1")
	wantET1(t, eval(profile(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.1234567"}), mc13Canonical()),
		"weight beyond six fractional digits")

	// Weight precision pins: the valid boundary forms parse, the malformed
	// forms refuse.
	for _, weight := range []string{"1", "1.0", "1.000000", "0", "0.0", "0.86", "0.750000"} {
		if _, err := parseConfidenceDecimal("test", weight); err != nil {
			t.Fatalf("valid weight %q refused: %v", weight, err)
		}
	}
	for _, weight := range []string{"", "abc", "-0.5", "+0.5", ".5", "0.8.6", "00.5", "1.0000001", "2"} {
		if _, err := parseConfidenceDecimal("test", weight); err == nil {
			t.Fatalf("malformed weight %q accepted", weight)
		} else if !store.IsET1(err) {
			t.Fatalf("weight %q refused untyped: %v", weight, err)
		}
	}

	// Canonical input boundary refusals (INV-8-20; DP-ID-A; coverage).
	locatorInput := mc13Canonical()
	locatorInput[0].Reference.Locator = &gen.RecordLocator{Scheme: "fs", Address: "elsewhere"}
	wantET1(t, eval(direct(map[string]any{"note": "Configuration"}), locatorInput), "input with persisted locator")
	untypedInput := []CanonicalConfidence{{Reference: gen.RecordReference{Identifier: "asrt-alpha-001"}, Confidence: "0.86"}}
	wantET1(t, eval(direct(map[string]any{"note": "Configuration"}), untypedInput), "untyped input")
	anonymousInput := []CanonicalConfidence{{Reference: gen.RecordReference{TargetClass: "FA-ASSERTION"}, Confidence: "0.86"}}
	wantET1(t, eval(direct(map[string]any{"note": "Configuration"}), anonymousInput), "anonymous input")
	malformed := mc13Canonical()
	malformed[0].Confidence = "abc"
	wantET1(t, eval(direct(map[string]any{"note": "Configuration"}), malformed), "malformed canonical confidence")
	duplicated := append(mc13Canonical(), mc13Canonical()[0])
	wantET1(t, eval(direct(map[string]any{"note": "Configuration"}), duplicated), "duplicate canonical basis")
	unanchored := append(mc13Canonical(), CanonicalConfidence{
		Reference: gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "asrt-elsewhere"}, Confidence: "0.5"})
	wantET1(t, eval(direct(map[string]any{"note": "Configuration"}), unanchored), "input outside the admitted working set")
	withheld := mc13Canonical()[:3]
	wantET1(t, eval(direct(map[string]any{"note": "Configuration"}), withheld), "missing canonical coverage")

	// Lineage refusals (RS-3 → RS-4 → evaluation).
	wantET1(t, eval(nil, mc13Canonical()), "evaluation without the executed perspective")
	stranger := &Execution{PerspectiveID: "fa-perspective-elsewhere", PerspectiveVersion: "v1", Digest: "other"}
	wantET1(t, eval(stranger, mc13Canonical()), "cross-perspective weighting")
	explicitNone, err := FormInitialWorkingSet(nil, invocation(), corpus)
	if err != nil {
		t.Fatalf("form explicit-None working set: %v", err)
	}
	_, err = EvaluateWorkingSet(explicitNone, exec, mc13Canonical())
	wantET1(t, err, "explicit-None working set evaluated against an executed perspective")

	// Invocation floors on the evaluation stage (carried from the formed
	// working set; DP-ID-E attribution, provider provenance, knowledge-state
	// pin).
	anonymous := *ws
	anonymous.RequestedBy = ""
	_, err = EvaluateWorkingSet(&anonymous, exec, mc13Canonical())
	wantET1(t, err, "missing Requested By")
	anonymous = *ws
	anonymous.ExecutedBy = ""
	_, err = EvaluateWorkingSet(&anonymous, exec, mc13Canonical())
	wantET1(t, err, "missing Executed By")
	anonymous = *ws
	anonymous.Provider = ""
	_, err = EvaluateWorkingSet(&anonymous, exec, mc13Canonical())
	wantET1(t, err, "missing provider provenance")
	anonymous = *ws
	anonymous.KnowledgeState = ""
	_, err = EvaluateWorkingSet(&anonymous, exec, mc13Canonical())
	wantET1(t, err, "missing knowledge-state pin")

	// A nil working set is refused.
	_, err = EvaluateWorkingSet(nil, exec, mc13Canonical())
	wantET1(t, err, "evaluation without a formed working set")
}
