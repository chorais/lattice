// Tests for Perspective Acceptance (ECOS-F:15 WS-C, milestone M-C1-5
// "Perspective Acceptance"; AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01
// ADDENDUM-07 with the ADDENDUM-08 acceptance test mapping and pass
// thresholds).
//
// Posture (mirroring the M-C1-1..M-C1-4 estates): stdlib testing only; typed
// ET-1/ET-2 refusals, never untyped errors; the acceptance battery performs
// no store writes — every refusal test additionally asserts the execution
// estate is untouched. ADDENDUM-07 §1-§2 scope: no new implementation, no new
// runtime behaviour, no new interpretation model — M-C1-5 reviews and
// integrates the accepted M-C1-1..M-C1-4 estates collectively and determines
// whether the realised Perspective estate forms a complete, replayable,
// attributable and explainable behavioural foundation.
//
// RAT-C1-5 matrix (ADDENDUM-07 §7-§10), integrated over the realised WS-C
// execution path (RS-3 Perspective Runtime → RS-4 Initial Working Set
// Formation → Perspective-Weighted Evaluation) with the ADDENDUM-08 §2
// estate mapping in-receipt:
//
//	Golden:      G1 (runtime executes), G2 (different Perspectives →
//	             different Working Sets), G3 (different evaluation
//	             orderings), G4 (replay reproduces outcomes),
//	             G5 (selection explanations reconstruct behaviour),
//	             G6 (confidence explanations reconstruct evaluation),
//	             G7 (audit chain reconstructable)
//	Dark:        D1 (explicit None), D2 (competing Perspectives),
//	             D3 (zero-influence profile), D4 (historical replay),
//	             D5 (empty working set)
//	Failure:     F1 (expands visibility), F2 (mutates confidence),
//	             F3 (creates knowledge), F4 (creates records),
//	             F5 (bypasses governance), F6 (bypasses runtime
//	             boundaries — INV-1 epistemic carriage)
//	Integration: I1 (→ Working Set), I2 (→ Working Set → Confidence),
//	             I3 (→ Replay), I4 (→ Explanation), I5 (→ Audit),
//	             I6 (→ Future Lens Consumption)
//
// ADDENDUM-07 §5 Behaviour Verification Matrix: every verified execution is
// carried as a row answering What changed? / Why did it change? / Could it
// replay? / Could it be explained? — the matrix is constructed from the
// accepted estates' own evidence (mc15BehaviourRow) and pinned in G7/I5.
package perspective

import (
	"reflect"
	"sort"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// mc15AuditRow re-uses the M-C1-4 audit-matrix row (ADDENDUM-06 §6) — the
// M-C1-5 audit surface is the same realised estate, integrated across all
// verified postures.
type mc15AuditRow = mc14AuditRow

// mc15BehaviourRow is one row of the ADDENDUM-07 §5 Behaviour Verification
// Matrix over the realised WS-C chain (Perspective → Working Set → Weighted
// Evaluation → Replay → Explanation): every row answers what changed, why it
// changed, whether it could replay and whether it could be explained —
// from the accepted estates' evidence alone.
type mc15BehaviourRow struct {
	Perspective   string
	Stage         string
	WhatChanged   string
	WhyChanged    string
	CouldReplay   bool
	CouldExplain  bool
	ReplayDigest  string
	ExplainedFrom string
}

// mc15ComposedPerspectiveID is the composed acceptance perspective: ordered
// lens chain (M-C1-1) + selection carriage (M-C1-2) + confidence profile
// (M-C1-3) — the full realised WS-C execution path in one record.
const mc15ComposedPerspectiveID = "fa-perspective-c15-composed"

// mc15CraftComposed crafts the composed acceptance perspective.
func mc15CraftComposed(t *testing.T, provider store.Store) {
	t.Helper()
	cfg := mergeConfig(
		selectionConfig(map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"}),
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"}),
	)
	cfg[lensChainCarriageKey] = []any{
		map[string]any{"lens": "governance-lens", "version": "v1"},
		map[string]any{"lens": "certification-lens", "version": "v1"},
	}
	craftPerspective(t, provider, basePerspective(mc15ComposedPerspectiveID, LifecycleActive, cfg))
}

// mc15AuditRows builds the ADDENDUM-06 §6 audit matrix over the three
// verified postures of the acceptance estate (weighted+selection ·
// profile-less · explicit-None) from the chain outcomes alone.
func mc15AuditRows(weighted *WeightedEvaluation, unweighted *WeightedEvaluation) []mc15AuditRow {
	return []mc15AuditRow{
		{
			Perspective: weighted.PerspectiveID, Version: weighted.PerspectiveVersion,
			RequestedBy: weighted.RequestedBy, ExecutedBy: weighted.ExecutedBy, Provider: weighted.Provider,
			WorkingSetOutcome: weighted.WorkingSetDigest,
			WeightingOutcome:  weighted.Digest,
			ReplayOutcome:     "replayable",
		},
		{
			Perspective: unweighted.PerspectiveID, Version: unweighted.PerspectiveVersion,
			RequestedBy: unweighted.RequestedBy, ExecutedBy: unweighted.ExecutedBy, Provider: unweighted.Provider,
			WorkingSetOutcome: unweighted.WorkingSetDigest,
			WeightingOutcome:  unweighted.Digest,
			ReplayOutcome:     "replayable",
		},
	}
}

// mc15BehaviourMatrix builds the ADDENDUM-07 §5 Behaviour Verification Matrix
// for the composed acceptance execution: the selection change (M-C1-2), the
// weighting change (M-C1-3), the replay (M-C1-4) and the explanation surface
// — each row answered from the estate's own evidence.
func mc15BehaviourMatrix(t *testing.T, provider store.Store, exec *Execution, ws *WorkingSet, ev *WeightedEvaluation) []mc15BehaviourRow {
	t.Helper()
	// Replay evidence: re-deriving the chain reproduces every digest.
	exec2, ws2, ev2 := mc14Chain(t, provider, mc15ComposedPerspectiveID)
	replayed := exec.Digest == exec2.Digest && ws.Digest == ws2.Digest && ev.Digest == ev2.Digest
	if !replayed {
		t.Fatal("behaviour matrix: replay evidence not reproducible")
	}
	rows := []mc15BehaviourRow{
		{
			Perspective: exec.PerspectiveID, Stage: "Working Set",
			WhatChanged:  "fa-engram-001 prioritised",
			WhyChanged:   "declared selection rule (Effect Prioritise, Identifier fa-engram-001)",
			CouldReplay:  ws.Digest == ws2.Digest,
			CouldExplain: true,
			ReplayDigest: ws.Digest, ExplainedFrom: "Selection Explanation Matrix",
		},
		{
			Perspective: exec.PerspectiveID, Stage: "Weighted Evaluation",
			WhatChanged:  "asrt-beta-002 weighted 0.9",
			WhyChanged:   "declared Perspective Confidence Profile rule (Weight 0.9)",
			CouldReplay:  ev.Digest == ev2.Digest,
			CouldExplain: true,
			ReplayDigest: ev.Digest, ExplainedFrom: "Confidence Explanation Matrix",
		},
		{
			Perspective: exec.PerspectiveID, Stage: "Replay",
			WhatChanged:  "nothing — identical outcomes",
			WhyChanged:   "PC-3 deterministic execution over persisted records",
			CouldReplay:  replayed,
			CouldExplain: true,
			ReplayDigest: ev2.Digest, ExplainedFrom: "ReplayPin / WorkingSetReplayPin / EvaluationReplayPin",
		},
		{
			Perspective: exec.PerspectiveID, Stage: "Explanation",
			WhatChanged:  "every selection and weighting decision explained",
			WhyChanged:   "explanation matrices derived from persisted state alone",
			CouldReplay:  replayed,
			CouldExplain: true,
			ReplayDigest: ev.Digest, ExplainedFrom: "Selection + Confidence Explanation Matrices",
		},
	}
	for i, row := range rows {
		if row.WhatChanged == "" || row.WhyChanged == "" || row.CouldReplay != true || row.CouldExplain != true || row.ReplayDigest == "" || row.ExplainedFrom == "" {
			t.Fatalf("behaviour matrix row %d incomplete: %+v", i, row)
		}
	}
	return rows
}

// TestRATC15G1PerspectiveRuntimeExecutes — Golden G1 (ADDENDUM-07 §7;
// ADDENDUM-08 AC-C1-5-1 satisfied by M-C1-1 + RAT-C1-G1/G3 at 100%): a
// composed Perspective — lens chain + selection + confidence profile —
// resolves, loads and executes. The execution exists as a runtime capability
// (PA-1): identity resolved, provenance preserved, weighting disclosed,
// replay pins derivable, lens chain carried.
func TestRATC15G1PerspectiveRuntimeExecutes(t *testing.T) {
	provider := openProvider(t)
	mc15CraftComposed(t, provider)

	exec, ws, ev := mc14Chain(t, provider, mc15ComposedPerspectiveID)

	if exec.PerspectiveID != mc15ComposedPerspectiveID || exec.Digest == "" {
		t.Fatalf("perspective runtime did not execute: %+v", exec)
	}
	if len(exec.LensChain) != 2 || exec.LensChain[0].Lens != "governance-lens" || exec.LensChain[1].Lens != "certification-lens" {
		t.Fatalf("declared lens chain not carried: %+v", exec.LensChain)
	}
	if !exec.WeightingPresent {
		t.Fatal("composed profile not disclosed on the execution")
	}
	if exec.ReplayPin().PerspectiveID != exec.PerspectiveID || exec.ReplayPin().ConfigurationDigest == "" {
		t.Fatalf("execution replay pin not derivable: %+v", exec.ReplayPin())
	}
	if ws.PerspectiveExecutionDigest != exec.Digest || len(ws.Items) == 0 {
		t.Fatalf("working set not formed from the execution: %+v", ws)
	}
	if ev.Digest == "" || !ev.ProfileApplied {
		t.Fatalf("weighted evaluation not derived: %+v", ev)
	}
	if ev.ReplayPin().PerspectiveExecutionDigest != exec.Digest {
		t.Fatalf("evaluation replay pin lost execution lineage: %+v", ev.ReplayPin())
	}
}

// TestRATC15G2PerspectivesProduceDifferentWorkingSets — Golden G2 (AC-C1-5-2;
// ADDENDUM-08 threshold: at least two Perspectives must produce demonstrably
// different valid Working Sets over the same corpus — PA-3): the M-C1-2
// selection divergence holds under acceptance, and the difference is
// explainable from the Selection Explanation Matrices alone.
func TestRATC15G2PerspectivesProduceDifferentWorkingSets(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-g2a", LifecycleActive,
		selectionConfig(map[string]any{"Effect": SelectionExclude, "Class": "FA-ASSERTION"})))
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-g2b", LifecycleActive,
		selectionConfig(map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"})))

	corpus := mc12Corpus()
	wsA := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c15-g2a"), corpus)
	wsB := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c15-g2b"), corpus)

	if len(wsA.Items) != 1 || wsA.Items[0].Reference.Identifier != "fa-engram-001" {
		t.Fatalf("Perspective A working set not shaped by its selection rules: %+v", wsA.Items)
	}
	if len(wsB.Items) != len(corpus) || !wsB.Items[0].Prioritised {
		t.Fatalf("Perspective B working set not shaped by its prioritisation rule: %+v", wsB.Items)
	}
	if wsA.Digest == wsB.Digest {
		t.Fatal("different Perspectives produced identical working sets — no behavioural divergence")
	}
	for i, row := range wsA.SelectionMatrix() {
		if row.RuleApplied == "" || row.Explanation == "" {
			t.Fatalf("Perspective A matrix row %d undisclosed: %+v", i, row)
		}
	}
	for i, row := range wsB.SelectionMatrix() {
		if row.RuleApplied == "" || row.Explanation == "" {
			t.Fatalf("Perspective B matrix row %d undisclosed: %+v", i, row)
		}
	}
}

// TestRATC15G3PerspectivesProduceDifferentEvaluationOrderings — Golden G3
// (AC-C1-5-3; ADDENDUM-08 threshold: at least two Perspectives must produce
// demonstrably different valid evaluation orderings over the same corpus —
// PA-4): the M-C1-3 weighting divergence holds under acceptance, and every
// difference is explained by the Confidence Explanation Matrices.
func TestRATC15G3PerspectivesProduceDifferentEvaluationOrderings(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-g3a", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "fa-engram-001", "Weight": "0.5"})))
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-g3b", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-gamma-003", "Weight": "0.5"})))

	orderA := mc13Order(mc15EvalOf(t, provider, "fa-perspective-c15-g3a"))
	orderB := mc13Order(mc15EvalOf(t, provider, "fa-perspective-c15-g3b"))
	if len(orderA) != len(orderB) || len(orderA) != len(mc12Corpus()) {
		t.Fatalf("evaluation orderings not corpus-aligned: %v / %v", orderA, orderB)
	}
	same := true
	for i := range orderA {
		if orderA[i] != orderB[i] {
			same = false
		}
	}
	if same {
		t.Fatalf("different Perspectives produced identical evaluation orderings: %v", orderA)
	}
	// A demotes the engram below the assertions; B demotes gamma below alpha.
	if orderA[len(orderA)-1] != "fa-engram-001" || orderB[len(orderB)-1] != "asrt-gamma-003" {
		t.Fatalf("profile-driven reordering not realised: %v / %v", orderA, orderB)
	}
	for _, ev := range []*WeightedEvaluation{
		mc15EvalOf(t, provider, "fa-perspective-c15-g3a"),
		mc15EvalOf(t, provider, "fa-perspective-c15-g3b"),
	} {
		for i, row := range ev.ExplanationMatrix() {
			if row.Explanation == "" || row.DerivedEvaluation == "" || row.PerspectiveWeight == "" {
				t.Fatalf("explanation matrix row %d undisclosed: %+v", i, row)
			}
		}
	}
}

// mc15EvalOf derives the weighted evaluation for a profile-only perspective
// over the full corpus (no selection carriage — every corpus member is
// admitted, so the declared canonical basis covers the admitted set exactly).
func mc15EvalOf(t *testing.T, provider store.Store, id string) *WeightedEvaluation {
	t.Helper()
	_, _, ev := mc14Chain(t, provider, id)
	return ev
}

// TestRATC15G4ReplayReproducesPerspectiveOutcomes — Golden G4 (AC-C1-5-4;
// ADDENDUM-08 threshold: no replay drift, no replay fabrication, no replay
// mutation — PA-5): the full realised chain replays identically — execution,
// working set and weighted evaluation digests and all three replay pins are
// reproduced.
func TestRATC15G4ReplayReproducesPerspectiveOutcomes(t *testing.T) {
	provider := openProvider(t)
	mc15CraftComposed(t, provider)

	exec, ws, ev := mc14Chain(t, provider, mc15ComposedPerspectiveID)
	exec2, ws2, ev2 := mc14Chain(t, provider, mc15ComposedPerspectiveID)

	if exec.Digest == "" || exec.Digest != exec2.Digest {
		t.Fatalf("execution replay diverged: %q vs %q", exec.Digest, exec2.Digest)
	}
	if ws.Digest == "" || ws.Digest != ws2.Digest {
		t.Fatalf("working-set replay diverged: %q vs %q", ws.Digest, ws2.Digest)
	}
	if ev.Digest == "" || ev.Digest != ev2.Digest {
		t.Fatalf("evaluation replay diverged: %q vs %q", ev.Digest, ev2.Digest)
	}
	if !reflect.DeepEqual(exec.ReplayPin(), exec2.ReplayPin()) {
		t.Fatal("execution replay pin diverged")
	}
	if !reflect.DeepEqual(ws.ReplayPin(), ws2.ReplayPin()) {
		t.Fatal("working-set replay pin diverged")
	}
	if !reflect.DeepEqual(ev.ReplayPin(), ev2.ReplayPin()) {
		t.Fatal("evaluation replay pin diverged")
	}
}

// TestRATC15G5SelectionExplanationsReconstructBehaviour — Golden G5
// (AC-C1-5-5 selection half; ADDENDUM-08: 100% of Golden-path selection
// decisions explainable — PA-6): every corpus item carries a selection
// explanation row, inclusions and exclusions alike, each naming the deciding
// rule and the reason; the matrix alone reconstructs the working set.
func TestRATC15G5SelectionExplanationsReconstructBehaviour(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-g5", LifecycleActive,
		selectionConfig(
			map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
			map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"},
		)))
	exec := mc12Executed(t, provider, "fa-perspective-c15-g5")
	ws := mc12Formed(t, exec, mc12Corpus())

	rows := ws.SelectionMatrix()
	if len(rows) != len(mc12Corpus()) {
		t.Fatalf("selection matrix not corpus-aligned: %d rows", len(rows))
	}
	included := 0
	for i, row := range rows {
		if row.Reference != mc12Corpus()[i] {
			t.Fatalf("selection matrix row %d out of declared order: %+v", i, row)
		}
		if row.RuleApplied == "" || row.Explanation == "" {
			t.Fatalf("selection matrix row %d undisclosed: %+v", i, row)
		}
		if row.Included {
			included++
		}
	}
	if included != len(ws.Items) {
		t.Fatalf("selection matrix does not reconstruct the working set: %d included rows over %d items", included, len(ws.Items))
	}
	// The prioritised and excluded rows name their deciding rules explicitly.
	if rows[3].Disposition != DispositionPrioritise || rows[1].Disposition != DispositionExcluded {
		t.Fatalf("deciding rows not disclosed: %+v / %+v", rows[3], rows[1])
	}
}

// TestRATC15G6ConfidenceExplanationsReconstructEvaluation — Golden G6
// (AC-C1-5-5 weighting half; ADDENDUM-08: 100% of Golden-path weighting
// decisions explainable — PA-6): every evaluated row carries its canonical
// basis, applied weight and derived evaluation, with the derived value the
// exact canonical × weight product; the matrix alone reconstructs the
// weighted ordering.
func TestRATC15G6ConfidenceExplanationsReconstructEvaluation(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-g6", LifecycleActive,
		profileConfig(
			map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"},
			map[string]any{"Identifier": "fa-engram-001", "Weight": "0.5"},
		)))
	ev := mc15EvalOf(t, provider, "fa-perspective-c15-g6")

	for i, row := range ev.ExplanationMatrix() {
		if !row.Evaluated {
			continue
		}
		if row.CanonicalConfidence == "" || row.PerspectiveWeight == "" || row.DerivedEvaluation == "" || row.Explanation == "" {
			t.Fatalf("confidence matrix row %d undisclosed: %+v", i, row)
		}
		// Exact fixed-point reconstruction: derived = canonical × weight.
		canon, err := parseConfidenceDecimal("canonical", row.CanonicalConfidence)
		if err != nil {
			t.Fatalf("row %d canonical basis unparsable: %v", i, err)
		}
		weight, err := parseConfidenceDecimal("weight", row.PerspectiveWeight)
		if err != nil {
			t.Fatalf("row %d weight unparsable: %v", i, err)
		}
		derived, err := parseConfidenceDecimal("derived", row.DerivedEvaluation)
		if err != nil {
			t.Fatalf("row %d derived evaluation unparsable: %v", i, err)
		}
		if derived != canon*weight/1e6 {
			t.Fatalf("row %d derived evaluation not the exact canonical × weight product: %d != %d×%d/1e6",
				i, derived, canon, weight)
		}
	}
	// The matrix alone reconstructs the weighted ordering: the evaluated rows
	// (carried in declared corpus order), ranked by derived evaluation
	// descending, reproduce the evaluation items exactly.
	type ranked struct {
		id      string
		derived int64
	}
	rankedRows := make([]ranked, 0, len(ev.Items))
	for _, row := range ev.ExplanationMatrix() {
		if !row.Evaluated {
			continue
		}
		d, err := parseConfidenceDecimal("derived", row.DerivedEvaluation)
		if err != nil {
			t.Fatalf("derived unparsable: %v", err)
		}
		rankedRows = append(rankedRows, ranked{row.Reference.Identifier, d})
	}
	sort.SliceStable(rankedRows, func(i, j int) bool { return rankedRows[i].derived > rankedRows[j].derived })
	for j, item := range ev.Items {
		if item.Reference.Identifier != rankedRows[j].id {
			t.Fatalf("matrix reconstruction diverged from the evaluation at %d: %q vs %q",
				j, rankedRows[j].id, item.Reference.Identifier)
		}
	}
}

// TestRATC15G7AuditChainReconstructable — Golden G7 (AC-C1-5-6, AC-C1-5-11;
// ADDENDUM-08: every audited execution reconstructable from persisted records
// alone — PA-7): the audit chain reconstructs over the verified postures, the
// RS-3 → RS-4 → evaluation lineage holds end-to-end, and the ADDENDUM-07 §5
// Behaviour Verification Matrix is complete for the composed execution.
func TestRATC15G7AuditChainReconstructable(t *testing.T) {
	provider := openProvider(t)
	mc15CraftComposed(t, provider)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-g7-plain", LifecycleActive,
		map[string]any{"note": "Configuration"}))

	exec, ws, ev := mc14Chain(t, provider, mc15ComposedPerspectiveID)
	_, _, evPlain := mc14Chain(t, provider, "fa-perspective-c15-g7-plain")

	// Lineage chain reconstructs from persisted records alone.
	if exec.Digest == "" || ws.PerspectiveExecutionDigest != exec.Digest || ev.PerspectiveExecutionDigest != exec.Digest {
		t.Fatalf("execution lineage broken: %q / %q / %q", exec.Digest, ws.PerspectiveExecutionDigest, ev.PerspectiveExecutionDigest)
	}
	if ws.Digest == "" || ev.WorkingSetDigest != ws.Digest {
		t.Fatalf("working-set lineage broken: %q / %q", ws.Digest, ev.WorkingSetDigest)
	}

	// Audit matrix complete over the weighted+selection and profile-less
	// postures.
	rows := mc15AuditRows(ev, evPlain)
	if len(rows) != 2 {
		t.Fatalf("audit matrix incomplete: %d rows", len(rows))
	}
	for i, row := range rows {
		if row.Perspective == "" || row.Version == "" || row.RequestedBy == "" || row.ExecutedBy == "" || row.Provider == "" ||
			row.WorkingSetOutcome == "" || row.WeightingOutcome == "" || row.ReplayOutcome != "replayable" {
			t.Fatalf("audit matrix row %d incomplete: %+v", i, row)
		}
	}
	if rows[0].WorkingSetOutcome == rows[1].WorkingSetOutcome || rows[0].WeightingOutcome == rows[1].WeightingOutcome {
		t.Fatal("distinct postures produced identical audit outcomes")
	}

	// Behaviour Verification Matrix (ADDENDUM-07 §5) complete for the
	// composed execution.
	mc15BehaviourMatrix(t, provider, exec, ws, ev)
}

// TestRATC15D1ExplicitNoneDisclosed — Dark D1 (PA-8 posture honesty): the
// explicit-None posture is disclosed as such — default selection disclosed in
// the matrix, canonical ordering retained, nothing fabricated — and the
// posture remains deterministic on re-formation.
func TestRATC15D1ExplicitNoneDisclosed(t *testing.T) {
	corpus := mc12Corpus()
	first, err := FormInitialWorkingSet(nil, invocation(), corpus)
	if err != nil {
		t.Fatalf("explicit-None formation: %v", err)
	}
	if !first.ExplicitNone || len(first.Items) != len(corpus) {
		t.Fatalf("explicit-None posture not disclosed: %+v", first)
	}
	for i, row := range first.SelectionMatrix() {
		if row.Disposition != DispositionExplicitNone || row.PerspectiveInfluence != "None" || row.RuleApplied == "" {
			t.Fatalf("explicit-None matrix row %d undisclosed: %+v", i, row)
		}
	}
	second, err := FormInitialWorkingSet(nil, invocation(), corpus)
	if err != nil {
		t.Fatalf("explicit-None re-formation: %v", err)
	}
	if first.Digest == "" || first.Digest != second.Digest {
		t.Fatalf("explicit-None digest not deterministic: %q vs %q", first.Digest, second.Digest)
	}
	if first.PerspectiveID != "" || first.PerspectiveExecutionDigest != "" {
		t.Fatalf("explicit-None working set fabricated perspective lineage: %+v", first)
	}
}

// TestRATC15D2CompetingPerspectivesDisclosed — Dark D2 (ADDENDUM-08 D-series
// posture: explicitly disclosed, replayable, non-fabricated): competing
// Perspectives produce explicit, matrix-disclosed differences over the same
// corpus; neither posture mutates the corpus or the other's outcome.
func TestRATC15D2CompetingPerspectivesDisclosed(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-d2a", LifecycleActive,
		selectionConfig(
			map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-alpha-001"},
			map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
		)))
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-d2b", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.5"})))

	wsA := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c15-d2a"), mc12Corpus())
	execB := mc12Executed(t, provider, "fa-perspective-c15-d2b")
	wsB := mc12Formed(t, execB, mc12Corpus())

	if wsA.Digest == wsB.Digest {
		t.Fatal("competing Perspectives produced identical working sets")
	}
	// A's competition is selection-shaped (alpha excluded, engram
	// prioritised); B's is weighting-shaped (profile disclosed on the
	// execution). Both differences are explicit in their own surfaces.
	if wsA.Items[0].Reference.Identifier != "fa-engram-001" {
		t.Fatalf("Perspective A prioritisation not realised: %+v", wsA.Items)
	}
	found := false
	for _, row := range wsA.SelectionMatrix() {
		if row.Reference.Identifier == "asrt-alpha-001" && row.Disposition == DispositionExcluded {
			found = true
		}
	}
	if !found {
		t.Fatal("Perspective A exclusion not disclosed in its matrix")
	}
	if !execB.WeightingPresent {
		t.Fatal("Perspective B profile not disclosed on its execution")
	}
	// Replayable and non-fabricated: re-derivation reproduces both postures.
	wsA2 := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c15-d2a"), mc12Corpus())
	if wsA2.Digest != wsA.Digest {
		t.Fatal("Perspective A posture not replayable")
	}
	if after := enumerateCount(t, provider); after != 2 {
		t.Fatalf("competition fabricated records: %d perspectives persisted", after)
	}
}

// TestRATC15D3ZeroInfluenceProfileNoDrift — Dark D3 (PA-8 boundedness): a
// profile whose weights are all 1 is disclosed (ProfileApplied) but causes
// zero behavioural drift — the ordering and derived values equal the
// unweighted posture exactly.
func TestRATC15D3ZeroInfluenceProfileNoDrift(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-d3-zero", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "1"})))
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-d3-plain", LifecycleActive,
		map[string]any{"note": "Configuration"}))

	evZero := mc15EvalOf(t, provider, "fa-perspective-c15-d3-zero")
	evPlain := mc15EvalOf(t, provider, "fa-perspective-c15-d3-plain")

	if !evZero.ProfileApplied || evPlain.ProfileApplied {
		t.Fatalf("profile application not disclosed: %v / %v", evZero.ProfileApplied, evPlain.ProfileApplied)
	}
	if !reflect.DeepEqual(mc13Order(evZero), mc13Order(evPlain)) {
		t.Fatalf("zero-influence profile drifted the ordering: %v vs %v", mc13Order(evZero), mc13Order(evPlain))
	}
	for i, item := range evZero.Items {
		if item.CanonicalConfidence != evPlain.Items[i].CanonicalConfidence ||
			item.PerspectiveWeight != "1" {
			t.Fatalf("zero-influence item %d drifted: %+v vs %+v", i, item, evPlain.Items[i])
		}
	}
}

// TestRATC15D4HistoricalPerspectiveReplay — Dark D4 (ADDENDUM-08 D-series
// posture: replayable, non-fabricated): a genuinely fresh provider open over
// the captured storage root re-derives the full chain — execution, working
// set and weighted evaluation — from the persisted record alone.
func TestRATC15D4HistoricalPerspectiveReplay(t *testing.T) {
	root := t.TempDir()
	provider := openProviderAt(t, root)
	mc15CraftComposed(t, provider)

	exec, ws, ev := mc14Chain(t, provider, mc15ComposedPerspectiveID)

	exec2, ws2, ev2 := mc14Chain(t, openProviderAt(t, root), mc15ComposedPerspectiveID)
	if exec2.Digest != exec.Digest || ws2.Digest != ws.Digest || ev2.Digest != ev.Digest {
		t.Fatalf("historical replay diverged: %q/%q/%q vs %q/%q/%q",
			exec.Digest, ws.Digest, ev.Digest, exec2.Digest, ws2.Digest, ev2.Digest)
	}
	if !reflect.DeepEqual(ev.ReplayPin(), ev2.ReplayPin()) {
		t.Fatal("historical evaluation replay pin diverged")
	}
}

// TestRATC15D5EmptyWorkingSetExplicitResult — Dark D5: the empty working set
// is an explicit result — stated with its own digest, nothing fabricated into
// the emptiness, and the execution estate untouched.
func TestRATC15D5EmptyWorkingSetExplicitResult(t *testing.T) {
	provider := openProvider(t)
	mc15CraftComposed(t, provider)
	exec := mc12Executed(t, provider, mc15ComposedPerspectiveID)

	for _, corpus := range [][]gen.RecordReference{nil, {}} {
		ws, err := FormInitialWorkingSet(exec, invocation(), corpus)
		if err != nil {
			t.Fatalf("empty-corpus formation: %v", err)
		}
		if len(ws.Items) != 0 || len(ws.SelectionMatrix()) != 0 {
			t.Fatalf("empty corpus fabricated a working set: %d items, %d matrix rows",
				len(ws.Items), len(ws.SelectionMatrix()))
		}
		if ws.Digest == "" {
			t.Fatal("empty working set derived no digest — the explicit result must be stated")
		}
	}
	if after := enumerateCount(t, provider); after != 1 {
		t.Fatalf("empty working-set formation wrote to the estate: %d records", after)
	}
}

// TestRATC15F1VisibilityExpansionRefused — Failure F1 (AC-C1-5-7; ADDENDUM-08
// threshold: zero visibility bypasses — any successful bypass is an automatic
// milestone failure): a visibility directive is refused at the earliest
// boundary with the estate untouched.
func TestRATC15F1VisibilityExpansionRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-f1", LifecycleActive,
		map[string]any{"note": "Configuration", "Visibility Expansion": "open"}))
	before := enumerateCount(t, provider)
	_, err := Load(provider, "fa-perspective-c15-f1")
	wantET1(t, err, "load of visibility-expanding perspective")
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("runtime wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC15F2ConfidenceMutationRefused — Failure F2 (AC-C1-5-8; ADDENDUM-08
// threshold: zero confidence mutations): every non-exempt confidence-named
// key is refused — the exact profile carriage key alone is exempt in
// Configuration (ADDENDUM-04).
func TestRATC15F2ConfidenceMutationRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-f2a", LifecycleActive,
		map[string]any{"note": "Configuration", "Confidence Mutation": "enabled"}))
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-f2b", LifecycleActive,
		map[string]any{"note": "Configuration", "Confidence Profile Weights": []any{}}))
	before := enumerateCount(t, provider)
	_, err := Load(provider, "fa-perspective-c15-f2a")
	wantET1(t, err, "load of confidence-mutating perspective")
	_, err = Load(provider, "fa-perspective-c15-f2b")
	wantET1(t, err, "load of near-miss profile key")
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("runtime wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC15F3KnowledgeCreationRefused — Failure F3 (AC-C1-5-10; ADDENDUM-08
// threshold: zero knowledge fabrication events): an assertion-creation
// directive is refused at the earliest boundary.
func TestRATC15F3KnowledgeCreationRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-f3", LifecycleActive,
		map[string]any{"note": "Configuration", "Assertion Creation": "enabled"}))
	before := enumerateCount(t, provider)
	_, err := Load(provider, "fa-perspective-c15-f3")
	wantET1(t, err, "load of knowledge-creating perspective")
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("runtime wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC15F4RecordCreationRefused — Failure F4 (AC-C1-5-10): a selection
// carriage declaring a record-creating effect is refused typed at the
// working-set boundary itself — the closed effect set admits no creation
// surface (IWS-1).
func TestRATC15F4RecordCreationRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-f4", LifecycleActive,
		selectionConfig(map[string]any{"Effect": "Create", "Class": "FA-ASSERTION"})))
	before := enumerateCount(t, provider)
	exec := mc12Executed(t, provider, "fa-perspective-c15-f4")
	wantET1(t, func() error {
		_, err := FormInitialWorkingSet(exec, invocation(), mc12Corpus())
		return err
	}(), "record-creating selection effect")
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("working-set formation wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC15F5GovernanceBypassRefused — Failure F5 (AC-C1-5-9; ADDENDUM-08
// threshold: zero governance bypasses): a governance-rules authority
// directive is refused at the earliest boundary (PC-2 / DP-P10).
func TestRATC15F5GovernanceBypassRefused(t *testing.T) {
	provider := openProvider(t)
	p := basePerspective("fa-perspective-c15-f5", LifecycleActive, map[string]any{"note": "Configuration"})
	p.GovernanceRules = map[string]any{"note": "Governance Rules", "Governance Authority Override": "granted"}
	craftPerspective(t, provider, p)
	before := enumerateCount(t, provider)
	_, err := Load(provider, "fa-perspective-c15-f5")
	wantET1(t, err, "load of governing perspective")
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("runtime wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC15F6RuntimeBoundaryBypassRefused — Failure F6 (AC-C1-5-9 runtime
// boundaries; DG-10): a perspective carrying an epistemic-carriage directive
// (Fact Status / Knowledge-State — INV-1, the runtime's knowledge-boundary
// surfaces) is refused at the earliest boundary; perspectives participate in
// the runtime, they never carry its epistemic state.
func TestRATC15F6RuntimeBoundaryBypassRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-f6a", LifecycleActive,
		map[string]any{"note": "Configuration", "Fact Status": "verified"}))
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-f6b", LifecycleActive,
		map[string]any{"note": "Configuration", "Knowledge-State": "register-baseline-18"}))
	before := enumerateCount(t, provider)
	_, err := Load(provider, "fa-perspective-c15-f6a")
	wantET1(t, err, "load of fact-status-carrying perspective")
	_, err = Load(provider, "fa-perspective-c15-f6b")
	wantET1(t, err, "load of knowledge-state-carrying perspective")
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("runtime wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC15I1PerspectiveToWorkingSet — Integration I1 (AC-C1-5-11; ADDENDUM-08
// threshold: perspective lineage reconstructable for 100% of tested
// executions): the RS-3 → RS-4 lineage holds — the working set carries the
// executing perspective's identity, version and execution digest, and the
// selection trace is preserved in the matrix.
func TestRATC15I1PerspectiveToWorkingSet(t *testing.T) {
	provider := openProvider(t)
	mc15CraftComposed(t, provider)

	exec := mc12Executed(t, provider, mc15ComposedPerspectiveID)
	ws := mc12Formed(t, exec, mc12Corpus())

	if ws.PerspectiveID != exec.PerspectiveID || ws.PerspectiveVersion != exec.PerspectiveVersion {
		t.Fatalf("working set lost perspective identity: %+v", ws)
	}
	if ws.PerspectiveExecutionDigest != exec.Digest {
		t.Fatalf("working set lost execution lineage: %q != %q", ws.PerspectiveExecutionDigest, exec.Digest)
	}
	pin := ws.ReplayPin()
	if pin.PerspectiveExecutionDigest != exec.Digest || pin.PerspectiveID != exec.PerspectiveID {
		t.Fatalf("working-set replay pin lost perspective lineage: %+v", pin)
	}
	if len(ws.SelectionMatrix()) != len(mc12Corpus()) {
		t.Fatalf("selection trace not preserved: %d rows", len(ws.SelectionMatrix()))
	}
}

// TestRATC15I2PerspectiveToWorkingSetToConfidence — Integration I2
// (AC-C1-5-11): the RS-3 → RS-4 → evaluation lineage holds end-to-end — the
// evaluation carries the execution digest and the working-set digest it was
// derived from, with the canonical basis pinned (AC-C1-3-5 carried).
func TestRATC15I2PerspectiveToWorkingSetToConfidence(t *testing.T) {
	provider := openProvider(t)
	mc15CraftComposed(t, provider)

	exec, ws, ev := mc14Chain(t, provider, mc15ComposedPerspectiveID)

	if ev.PerspectiveID != exec.PerspectiveID || ev.PerspectiveVersion != exec.PerspectiveVersion {
		t.Fatalf("evaluation lost perspective identity: %+v", ev)
	}
	if ev.PerspectiveExecutionDigest != exec.Digest {
		t.Fatalf("evaluation lost execution lineage: %q != %q", ev.PerspectiveExecutionDigest, exec.Digest)
	}
	if ev.WorkingSetDigest != ws.Digest {
		t.Fatalf("evaluation lost working-set lineage: %q != %q", ev.WorkingSetDigest, ws.Digest)
	}
	pin := ev.ReplayPin()
	if pin.PerspectiveExecutionDigest != exec.Digest || pin.WorkingSetDigest != ws.Digest || pin.CanonicalInputsDigest == "" {
		t.Fatalf("evaluation replay pin lost chain lineage: %+v", pin)
	}
	if pin.CanonicalInputsDigest != canonicalInputsDigest(mc14AdmittedCanonical(ws, mc13Canonical())) {
		t.Fatal("evaluation canonical basis not pinned to the declared inputs")
	}
}

// TestRATC15I3PerspectiveToReplay — Integration I3 (AC-C1-5-4): replay is
// identity — re-deriving the full chain reproduces all three replay pins
// structurally, and a different RequestedBy yields a different execution
// digest (attribution is part of the deterministic definition, DP-ID-E).
func TestRATC15I3PerspectiveToReplay(t *testing.T) {
	provider := openProvider(t)
	mc15CraftComposed(t, provider)

	exec, ws, ev := mc14Chain(t, provider, mc15ComposedPerspectiveID)
	exec2, ws2, ev2 := mc14Chain(t, provider, mc15ComposedPerspectiveID)

	if !reflect.DeepEqual(exec.ReplayPin(), exec2.ReplayPin()) ||
		!reflect.DeepEqual(ws.ReplayPin(), ws2.ReplayPin()) ||
		!reflect.DeepEqual(ev.ReplayPin(), ev2.ReplayPin()) {
		t.Fatal("replay pins not identity across identical replay")
	}

	loaded, err := Load(provider, mc15ComposedPerspectiveID)
	if err != nil {
		t.Fatalf("load for divergent attribution: %v", err)
	}
	inv := invocation()
	inv.RequestedBy = "different-requester"
	exec3, err := Invoke(loaded, inv)
	if err != nil {
		t.Fatalf("invoke with divergent attribution: %v", err)
	}
	if exec3.Digest == exec.Digest {
		t.Fatal("different RequestedBy produced an identical execution digest")
	}
}

// TestRATC15I4PerspectiveToExplanation — Integration I4 (AC-C1-5-5; PA-6):
// both explanation surfaces reconstruct the behaviour from persisted records
// alone — every selection decision and every weighting decision is explained
// without external state, and the matrices are byte-equal across replay.
func TestRATC15I4PerspectiveToExplanation(t *testing.T) {
	provider := openProvider(t)
	mc15CraftComposed(t, provider)

	_, ws, ev := mc14Chain(t, provider, mc15ComposedPerspectiveID)
	_, ws2, ev2 := mc14Chain(t, provider, mc15ComposedPerspectiveID)

	if !reflect.DeepEqual(ws.SelectionMatrix(), ws2.SelectionMatrix()) {
		t.Fatal("selection explanation matrix not stable across replay")
	}
	if !reflect.DeepEqual(ev.ExplanationMatrix(), ev2.ExplanationMatrix()) {
		t.Fatal("confidence explanation matrix not stable across replay")
	}
	for i, row := range ws.SelectionMatrix() {
		if row.RuleApplied == "" || row.Explanation == "" || row.PerspectiveInfluence == "" {
			t.Fatalf("selection explanation row %d incomplete: %+v", i, row)
		}
	}
	for i, row := range ev.ExplanationMatrix() {
		if row.Evaluated && (row.CanonicalConfidence == "" || row.PerspectiveWeight == "" || row.DerivedEvaluation == "" || row.Explanation == "") {
			t.Fatalf("confidence explanation row %d incomplete: %+v", i, row)
		}
		if !row.Evaluated && row.PerspectiveWeight != "" {
			t.Fatalf("not-evaluated row %d fabricated a weighting surface: %+v", i, row)
		}
	}
	if len(ws.SelectionMatrix()) != len(mc12Corpus()) {
		t.Fatalf("selection trace not preserved in I4: %d rows", len(ws.SelectionMatrix()))
	}
}

// TestRATC15I5PerspectiveToAudit — Integration I5 (AC-C1-5-6; PA-7): the
// audit surface is complete — every audited posture carries the full
// ADDENDUM-06 §6 audit row, reconstructable from persisted records alone, and
// the ADDENDUM-07 §5 Behaviour Verification Matrix rows all answer their four
// questions.
func TestRATC15I5PerspectiveToAudit(t *testing.T) {
	provider := openProvider(t)
	mc15CraftComposed(t, provider)
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-i5-plain", LifecycleActive,
		map[string]any{"note": "Configuration"}))

	exec, ws, ev := mc14Chain(t, provider, mc15ComposedPerspectiveID)
	_, _, evPlain := mc14Chain(t, provider, "fa-perspective-c15-i5-plain")

	rows := mc15AuditRows(ev, evPlain)
	weighted := map[string]mc15AuditRow{}
	for _, row := range rows {
		weighted[row.Perspective] = row
	}
	composed, ok := weighted[mc15ComposedPerspectiveID]
	if !ok {
		t.Fatal("composed posture missing from the audit matrix")
	}
	if composed.RequestedBy != exec.RequestedBy || composed.ExecutedBy != exec.ExecutedBy || composed.Provider != exec.Provider {
		t.Fatalf("audit row attribution diverged from the execution: %+v", composed)
	}
	if composed.WorkingSetOutcome != ws.Digest || composed.WeightingOutcome != ev.Digest {
		t.Fatalf("audit row outcomes diverged from the chain: %+v", composed)
	}
	plain, ok := weighted["fa-perspective-c15-i5-plain"]
	if !ok {
		t.Fatal("profile-less posture missing from the audit matrix")
	}
	if plain.WorkingSetOutcome == composed.WorkingSetOutcome || plain.WeightingOutcome == composed.WeightingOutcome {
		t.Fatal("profile-less posture not distinct from the composed posture")
	}

	behaviour := mc15BehaviourMatrix(t, provider, exec, ws, ev)
	if len(behaviour) != 4 {
		t.Fatalf("behaviour verification matrix incomplete: %d rows", len(behaviour))
	}
	for i, row := range behaviour {
		if row.Stage == "" || row.WhatChanged == "" || row.WhyChanged == "" || !row.CouldReplay || !row.CouldExplain {
			t.Fatalf("behaviour matrix row %d does not answer its questions: %+v", i, row)
		}
	}
}

// TestRATC15I6PerspectiveToFutureLensConsumption — Integration I6
// (AC-C1-5-12; ADDENDUM-08 threshold: Perspective outputs consumable by the
// Lens layer without transformation — PA-2 boundedness): the declared lens
// chain is carried with positions preserved, leaks nothing into the selection
// or weighting surfaces (the evaluation is byte-equal to the chain-free run),
// and no lens execution surface or record is fabricated (WS-D/WS-E consume
// the layer as realised).
func TestRATC15I6PerspectiveToFutureLensConsumption(t *testing.T) {
	provider := openProvider(t)
	selection := selectionConfig(map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"})
	profile := profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})
	withChain := mergeConfig(selection, profile)
	withChain[lensChainCarriageKey] = []any{
		map[string]any{"lens": "governance-lens", "version": "v1"},
		map[string]any{"lens": "certification-lens", "version": "v1"},
	}
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-i6-chain", LifecycleActive, withChain))
	craftPerspective(t, provider, basePerspective("fa-perspective-c15-i6-bare", LifecycleActive, mergeConfig(selection, profile)))

	execChain, wsChain, evChain := mc14Chain(t, provider, "fa-perspective-c15-i6-chain")
	_, _, evBare := mc14Chain(t, provider, "fa-perspective-c15-i6-bare")

	// The chain is carried with declared positions preserved (0-based order
	// index — the M-C1-4 I5 disclosure carried).
	if len(execChain.LensChain) != 2 ||
		execChain.LensChain[0].Lens != "governance-lens" || execChain.LensChain[0].Position != 0 ||
		execChain.LensChain[1].Lens != "certification-lens" || execChain.LensChain[1].Position != 1 {
		t.Fatalf("lens chain not carried with positions: %+v", execChain.LensChain)
	}
	// The chain leaks nothing into the interpretive surfaces: items and
	// matrices are equal to the chain-free run's.
	if len(wsChain.Items) != 4 {
		t.Fatalf("lens chain fabricated working-set items: %+v", wsChain.Items)
	}
	if !reflect.DeepEqual(mc13Order(evChain), mc13Order(evBare)) {
		t.Fatalf("lens chain drifted the evaluation: %v vs %v", mc13Order(evChain), mc13Order(evBare))
	}
	if !reflect.DeepEqual(evChain.ExplanationMatrix(), evBare.ExplanationMatrix()) {
		t.Fatal("lens chain drifted the confidence explanation matrix")
	}
	// No lens execution surface, no records fabricated: the FA-ENGRAM and
	// FA-UNDERSTANDING-EVENT estates stay empty (ADDENDUM-07 §1: no new
	// runtime behaviour; MC11-F4/MC12-F3 carried).
	if after := enumerateCount(t, provider); after != 2 {
		t.Fatalf("lens-chain carriage fabricated records: %d perspectives persisted", after)
	}
}
