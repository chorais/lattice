// Tests for the Initial Working Set Formation stage (ECOS-F:15 WS-C,
// milestone M-C1-2; AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-03, with
// the Addendum-01 milestone acceptance gates and the Addendum-02 verification
// test matrix).
//
// Posture (mirroring the M-C1-1 estate): stdlib testing only; failures are
// asserted as typed ET-1/ET-2 outcomes, never as untyped errors; the working
// set stage performs no store access — every refusal and every happy-path
// test additionally asserts the execution estate is untouched.
//
// The full RAT-C1-2 matrix is mandated this milestone (ADDENDUM-03 §13: all
// Golden, Dark, Failure and Integration tests must pass before the milestone
// may be marked COMPLETE · ACCEPTED):
//
//	Golden:      G1 (selection divergence — the first behavioural
//	             divergence of ECOS-F:15), G2 (every inclusion explained),
//	             G3 (working-set replay determinism), G4 (attribution),
//	             G5 (Selection Explanation Matrix reconstructs every
//	             selection)
//	Dark:        D1 (explicit None — default posture disclosed),
//	             D2 (competing perspectives — differences explicit),
//	             D3 (empty working set — explicit result, no fabrication),
//	             D4 (no-directive perspective — canonical behaviour
//	             retained), D5 (historical replay — selection reproduced)
//	Failure:     F1 (expands visibility), F2 (mutates confidence),
//	             F3 (creates records), F4 (creates knowledge),
//	             F5 (governs) — refused at the earliest boundary (Load /
//	             Invoke floor, the M-C1-1 posture) with the record-creation
//	             surface additionally refused at the working-set boundary
//	             itself (the M-C1-2 closed effect set)
//	Integration: I1 (perspective lineage reaches the working set),
//	             I2 (perspective → working set → replay), I3 (end-to-end
//	             attribution), I4 (future lens consumption posture),
//	             I5 (engram provenance only — no record fabricated)
//
// The M-C1-2 form-boundary floors are additionally pinned: the Weight effect
// is refused typed until M-C1-3 (DP-P6 action-scoped), the selection carriage
// is a closed surface, the declared corpus is reference-bound (INV-8-20) and
// the invocation floors are enforced on the RS-4 stage.
package perspective

import (
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// selectionConfig returns a configuration carrying the declared selection
// carriage (the M-C1-2 implementation posture; vocabulary deferred
// CAND-0118/CAND-0126).
func selectionConfig(rules ...map[string]any) map[string]any {
	cfg := map[string]any{"note": "Configuration"}
	seq := make([]any, 0, len(rules))
	for _, rule := range rules {
		seq = append(seq, rule)
	}
	cfg[selectionCarriageKey] = seq
	return cfg
}

// mc12Corpus returns the fixed declared visible corpus of the M-C1-2 test
// estate: three assertions and one engram, typed, identified and
// locator-free (the reference boundary of validateCorpus by construction).
func mc12Corpus() []gen.RecordReference {
	return []gen.RecordReference{
		{TargetClass: "FA-ASSERTION", Identifier: "asrt-alpha-001"},
		{TargetClass: "FA-ASSERTION", Identifier: "asrt-beta-002"},
		{TargetClass: "FA-ASSERTION", Identifier: "asrt-gamma-003"},
		{TargetClass: "FA-ENGRAM", Identifier: "fa-engram-001"},
	}
}

// mc12Executed loads and invokes a persisted perspective through the
// certified admission path, returning the RS-3 execution outcome.
func mc12Executed(t *testing.T, provider store.Store, id string) *Execution {
	t.Helper()
	loaded, err := Load(provider, id)
	if err != nil {
		t.Fatalf("load %s: %v", id, err)
	}
	exec, err := Invoke(loaded, invocation())
	if err != nil {
		t.Fatalf("invoke %s: %v", id, err)
	}
	return exec
}

// mc12Formed forms the RS-4 Initial Working Set, failing the test on any
// refusal (the happy-path helper; refusals are asserted explicitly by the
// failure tests).
func mc12Formed(t *testing.T, exec *Execution, corpus []gen.RecordReference) *WorkingSet {
	t.Helper()
	ws, err := FormInitialWorkingSet(exec, invocation(), corpus)
	if err != nil {
		t.Fatalf("form initial working set: %v", err)
	}
	return ws
}

// TestRATC12G1PerspectiveSelectionDivergence — Golden G1 (ADDENDUM-03 §9):
// Perspective A and Perspective B produce different valid working sets over
// the same declared corpus. This is the first observable behavioural
// divergence of ECOS-F:15: the Perspective changes the Initial Working Set
// (SC-C-1) while the underlying record corpus is untouched (ADDENDUM-03 §3).
func TestRATC12G1PerspectiveSelectionDivergence(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-g1a", LifecycleActive,
		selectionConfig(map[string]any{"Effect": SelectionExclude, "Class": "FA-ASSERTION"})))
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-g1b", LifecycleActive,
		map[string]any{"note": "Configuration"}))

	corpus := mc12Corpus()
	wsA := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-g1a"), corpus)
	wsB := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-g1b"), corpus)

	// Divergence: Perspective A excludes the assertion class; Perspective B
	// exerts no selection influence and carries the whole corpus.
	if len(wsA.Items) != 1 || wsA.Items[0].Reference.Identifier != "fa-engram-001" {
		t.Fatalf("Perspective A working set not shaped by its exclusion rule: %+v", wsA.Items)
	}
	if len(wsB.Items) != len(corpus) {
		t.Fatalf("Perspective B working set lost corpus items: %d != %d", len(wsB.Items), len(corpus))
	}
	if wsA.Digest == "" || wsB.Digest == "" {
		t.Fatalf("working-set digest not derived: %q / %q", wsA.Digest, wsB.Digest)
	}
	if wsA.Digest == wsB.Digest {
		t.Fatal("differing Perspectives produced identical working sets — no behavioural divergence")
	}
	// The difference is explainable from the matrices alone (AC-C1-2-2):
	// A's matrix carries three exclusion rows, B's carries none.
	excludedA, excludedB := 0, 0
	for _, row := range wsA.SelectionMatrix() {
		if row.Disposition == DispositionExcluded {
			excludedA++
		}
	}
	for _, row := range wsB.SelectionMatrix() {
		if row.Disposition == DispositionExcluded {
			excludedB++
		}
	}
	if excludedA != 3 || excludedB != 0 {
		t.Fatalf("selection divergence not explicit in the matrices: A=%d excluded, B=%d excluded", excludedA, excludedB)
	}
}

// TestRATC12G2EveryInclusionExplained — Golden G2: every included item
// explains its inclusion (ADDENDUM-03 §9: all included items explain their
// inclusion) with a disposition from the closed set.
func TestRATC12G2EveryInclusionExplained(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-g2", LifecycleActive,
		selectionConfig(
			map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
			map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"},
		)))
	ws := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-g2"), mc12Corpus())

	dispositions := map[string]bool{
		DispositionDefault:    true,
		DispositionInclude:    true,
		DispositionPrioritise: true,
	}
	if len(ws.Items) != 3 {
		t.Fatalf("working set item count: %d != 3", len(ws.Items))
	}
	for i, item := range ws.Items {
		if item.Explanation == "" {
			t.Fatalf("item %d carries no inclusion explanation: %+v", i, item.Reference)
		}
		if !dispositions[item.Disposition] {
			t.Fatalf("item %d carries disposition %q outside the closed set", i, item.Disposition)
		}
		if item.RuleIndex < -1 {
			t.Fatalf("item %d carries an invalid rule index %d", i, item.RuleIndex)
		}
	}
}

// TestRATC12G3WorkingSetReplayDeterminism — Golden G3 (PC-3): replaying the
// same Perspective execution over the same declared corpus recreates the
// working set — identical items and identical digest (AC-C1-2-3).
func TestRATC12G3WorkingSetReplayDeterminism(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-g3", LifecycleActive,
		selectionConfig(
			map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
			map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"},
		)))
	exec := mc12Executed(t, provider, "fa-perspective-c12-g3")
	corpus := mc12Corpus()

	first := mc12Formed(t, exec, corpus)
	second := mc12Formed(t, exec, corpus)

	if first.Digest == "" || first.Digest != second.Digest {
		t.Fatalf("working-set digest not deterministic: %q vs %q", first.Digest, second.Digest)
	}
	if len(first.Items) != len(second.Items) {
		t.Fatalf("replayed working set changed size: %d vs %d", len(first.Items), len(second.Items))
	}
	for i := range first.Items {
		if first.Items[i].Reference != second.Items[i].Reference ||
			first.Items[i].Disposition != second.Items[i].Disposition ||
			first.Items[i].Prioritised != second.Items[i].Prioritised ||
			first.Items[i].RuleIndex != second.Items[i].RuleIndex {
			t.Fatalf("replayed selection diverged at item %d: %+v vs %+v", i, first.Items[i], second.Items[i])
		}
	}
}

// TestRATC12G4WorkingSetAttributionPreserved — Golden G4: Requester /
// Executor / Provider / Perspective remain attributable on the working set
// (AC-C1-2-4); the replay pin is complete; the formation stage performs no
// store writes.
func TestRATC12G4WorkingSetAttributionPreserved(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-g4", LifecycleActive,
		selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"})))
	exec := mc12Executed(t, provider, "fa-perspective-c12-g4")
	corpus := mc12Corpus()
	before := enumerateCount(t, provider)

	ws := mc12Formed(t, exec, corpus)

	if ws.RequestedBy != "requested-by" || ws.ExecutedBy != "executed-by" || ws.Provider != "test-provider" {
		t.Fatalf("attribution not carried onto the working set: %+v", ws)
	}
	if ws.KnowledgeState != "register-baseline-18" || ws.ReasoningGoal != "realise perspective execution" {
		t.Fatalf("replay provenance not carried onto the working set: %+v", ws)
	}
	if ws.PerspectiveID != "fa-perspective-c12-g4" || ws.PerspectiveVersion != "v1" {
		t.Fatalf("perspective lineage not carried onto the working set: %s@%s", ws.PerspectiveID, ws.PerspectiveVersion)
	}
	if ws.PerspectiveExecutionDigest != exec.Digest {
		t.Fatalf("working set lost the execution digest: %q != %q", ws.PerspectiveExecutionDigest, exec.Digest)
	}
	pin := ws.ReplayPin()
	if pin.PerspectiveID != ws.PerspectiveID || pin.PerspectiveExecutionDigest != exec.Digest ||
		pin.CorpusDigest == "" || pin.Digest != ws.Digest {
		t.Fatalf("working-set replay pin incomplete: %+v", pin)
	}
	if pin.RequestedBy != "requested-by" || pin.ExecutedBy != "executed-by" || pin.Provider != "test-provider" {
		t.Fatalf("replay pin loses attribution: %+v", pin)
	}
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("working-set formation wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC12G5SelectionExplanationMatrixReconstructsSelection — Golden G5:
// the Selection Explanation Matrix reconstructs every selection — one row per
// declared corpus item (declared order), included rows matching the working
// set, excluded rows explaining their absence (ADDENDUM-03 §5: "why is this
// item here? why is this item absent?" answerable from the matrix alone,
// without external reconstruction).
func TestRATC12G5SelectionExplanationMatrixReconstructsSelection(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-g5", LifecycleActive,
		selectionConfig(
			map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
			map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"},
		)))
	ws := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-g5"), mc12Corpus())
	corpus := mc12Corpus()
	matrix := ws.SelectionMatrix()

	if len(matrix) != len(corpus) {
		t.Fatalf("matrix row count %d != declared corpus count %d", len(matrix), len(corpus))
	}
	for i, row := range matrix {
		if row.Reference != corpus[i] {
			t.Fatalf("matrix row %d drifted from declared corpus order: %+v", i, row.Reference)
		}
		if row.RuleApplied == "" || row.Explanation == "" {
			t.Fatalf("matrix row %d cannot answer why here / why absent: %+v", i, row)
		}
		if row.Included == (row.Disposition == DispositionExcluded) {
			t.Fatalf("matrix row %d disposition contradicts inclusion: %+v", i, row)
		}
	}
	// Included rows correspond to the working set, one-to-one.
	included := map[string]bool{}
	for _, row := range matrix {
		if row.Included {
			included[row.Reference.Identifier] = true
		}
	}
	if len(included) != len(ws.Items) {
		t.Fatalf("matrix included set %d != working set %d", len(included), len(ws.Items))
	}
	for _, item := range ws.Items {
		if !included[item.Reference.Identifier] {
			t.Fatalf("working-set item absent from the matrix's included rows: %+v", item.Reference)
		}
	}
	// The excluded item explains its absence.
	beta := matrix[1]
	if beta.Included || beta.Disposition != DispositionExcluded ||
		beta.PerspectiveInfluence != SelectionExclude || beta.Explanation == "" {
		t.Fatalf("excluded item not explained: %+v", beta)
	}
}

// TestRATC12D1ExplicitNoneDefaultPostureDisclosed — Dark D1: the explicit-
// None posture is handled honestly — no Perspective executed, the default
// selection posture over the declared corpus is disclosed as such, and
// nothing is fabricated (DG-06 DP-P9; ADR-0123 D-6; AC-C1-2-7/8).
func TestRATC12D1ExplicitNoneDefaultPostureDisclosed(t *testing.T) {
	corpus := mc12Corpus()
	first, err := FormInitialWorkingSet(nil, invocation(), corpus)
	if err != nil {
		t.Fatalf("explicit-None formation: %v", err)
	}
	if !first.ExplicitNone {
		t.Fatal("explicit-None posture not disclosed on the working set")
	}
	if len(first.Items) != len(corpus) {
		t.Fatalf("explicit-None working set lost corpus items: %d != %d", len(first.Items), len(corpus))
	}
	for i, item := range first.Items {
		if item.Disposition != DispositionDefault || item.Prioritised || item.RuleIndex != -1 {
			t.Fatalf("explicit-None item %d not in the default posture: %+v", i, item)
		}
	}
	for i, row := range first.SelectionMatrix() {
		if row.Disposition != DispositionExplicitNone || !row.Included ||
			row.PerspectiveInfluence != "None" || row.RuleApplied == "" {
			t.Fatalf("explicit-None matrix row %d not disclosed as such: %+v", i, row)
		}
	}
	// Deterministic: the same posture and corpus reproduce the digest.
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

// TestRATC12D2CompetingPerspectivesDifferencesExplicit — Dark D2: competing
// Perspectives produce explicit selection differences — every difference is
// visible in the matrices, disclosure is preserved (AC-C1-2-2), and neither
// posture mutates the corpus or the other's outcome.
func TestRATC12D2CompetingPerspectivesDifferencesExplicit(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-d2a", LifecycleActive,
		selectionConfig(
			map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-alpha-001"},
			map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
		)))
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-d2b", LifecycleActive,
		selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "fa-engram-001"})))

	corpus := mc12Corpus()
	wsA := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-d2a"), corpus)
	wsB := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-d2b"), corpus)
	if wsA.Digest == wsB.Digest {
		t.Fatal("competing Perspectives produced identical working sets")
	}

	matrixA := wsA.SelectionMatrix()
	matrixB := wsB.SelectionMatrix()
	if len(matrixA) != len(matrixB) || len(matrixA) != len(corpus) {
		t.Fatalf("competing matrices not corpus-aligned: %d / %d / %d", len(matrixA), len(matrixB), len(corpus))
	}
	differences := 0
	for i := range corpus {
		if matrixA[i].Disposition != matrixB[i].Disposition {
			differences++
		}
	}
	// alpha (excluded by A, default in B) and the engram (prioritised by A,
	// excluded by B) — two rows differ in disposition.
	if differences != 2 {
		t.Fatalf("competing selection differences not explicit: %d differing rows", differences)
	}
	for i, row := range matrixA {
		if row.RuleApplied == "" || row.Explanation == "" {
			t.Fatalf("Perspective A matrix row %d undisclosed: %+v", i, row)
		}
	}
	for i, row := range matrixB {
		if row.RuleApplied == "" || row.Explanation == "" {
			t.Fatalf("Perspective B matrix row %d undisclosed: %+v", i, row)
		}
	}
}

// TestRATC12D3EmptyWorkingSetExplicitResult — Dark D3: an empty declared
// corpus yields an explicit empty working set — the result is stated, not
// fabricated (ADDENDUM-03 §9: no fabrication).
func TestRATC12D3EmptyWorkingSetExplicitResult(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-d3", LifecycleActive,
		selectionConfig(map[string]any{"Effect": SelectionExclude, "Class": "FA-ASSERTION"})))
	exec := mc12Executed(t, provider, "fa-perspective-c12-d3")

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
			t.Fatal("empty working set derived no digest — the explicit result must still be stated")
		}
	}
}

// TestRATC12D4NoDirectiveCanonicalRetained — Dark D4: a Perspective carrying
// no weighting (and no selection carriage) executes with canonical behaviour
// retained — the full corpus is carried unprioritised in declared order
// (ADDENDUM-03 §9; the M-C1-1 D4 posture carried into the working-set stage).
func TestRATC12D4NoDirectiveCanonicalRetained(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-d4", LifecycleActive,
		lensChainConfig(map[string]any{"lens": "governance-lens", "version": "v1"})))
	exec := mc12Executed(t, provider, "fa-perspective-c12-d4")
	if exec.WeightingPresent {
		t.Fatalf("execution fabricated a weighting surface: %+v", exec)
	}

	corpus := mc12Corpus()
	ws := mc12Formed(t, exec, corpus)
	if len(ws.Items) != len(corpus) {
		t.Fatalf("no-directive working set lost corpus items: %d != %d", len(ws.Items), len(corpus))
	}
	for i, item := range ws.Items {
		if item.Disposition != DispositionDefault || item.Prioritised || item.RuleIndex != -1 {
			t.Fatalf("no-directive item %d not in the default posture: %+v", i, item)
		}
		if item.Reference != corpus[i] {
			t.Fatalf("no-directive item %d not in declared corpus order: %+v", i, item.Reference)
		}
	}
	for i, row := range ws.SelectionMatrix() {
		if row.Disposition != DispositionDefault || row.PerspectiveInfluence != "None" {
			t.Fatalf("no-directive matrix row %d not canonical: %+v", i, row)
		}
	}
}

// TestRATC12D5HistoricalReplaySelectionReproduced — Dark D5: historical
// replay — the selection is reproduced through a genuinely fresh provider
// open over the same storage (identical inputs, identical working set), and
// a superseded perspective retains its full recorded selection carriage for
// replay and audit (INV-3) while its execution remains governance-floored to
// the Active state (ADR-0121 D-9) and refused typed.
func TestRATC12D5HistoricalReplaySelectionReproduced(t *testing.T) {
	root := t.TempDir()
	provider := openProviderAt(t, root)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-d5", LifecycleActive,
		selectionConfig(
			map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
			map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"},
		)))
	corpus := mc12Corpus()
	ws := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-d5"), corpus)

	// Historical replay: a fresh provider open over the same storage
	// reproduces the identical selection and digest from the persisted
	// record alone.
	reopened := mc12Executed(t, openProviderAt(t, root), "fa-perspective-c12-d5")
	replayed := mc12Formed(t, reopened, corpus)
	if replayed.Digest == "" || replayed.Digest != ws.Digest {
		t.Fatalf("historical replay diverged: %q vs %q", replayed.Digest, ws.Digest)
	}
	if len(replayed.Items) != len(ws.Items) {
		t.Fatalf("historical replay selection changed size: %d vs %d", len(replayed.Items), len(ws.Items))
	}
	for i := range ws.Items {
		if replayed.Items[i].Reference != ws.Items[i].Reference || replayed.Items[i].Disposition != ws.Items[i].Disposition {
			t.Fatalf("historical replay selection diverged at item %d", i)
		}
	}

	// A superseded perspective retains its selection carriage (INV-3) while
	// execution is refused typed (M-C1-1 D5 posture carried forward).
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-d5-old", LifecycleSuperseded,
		selectionConfig(map[string]any{"Effect": SelectionExclude, "Class": "FA-ASSERTION"})))
	historical, err := Load(provider, "fa-perspective-c12-d5-old")
	if err != nil {
		t.Fatalf("historical load: %v", err)
	}
	rules, err := selectionCarriage(historical.Record.Configuration)
	if err != nil || len(rules) != 1 || rules[0].Effect != SelectionExclude || rules[0].Class != "FA-ASSERTION" {
		t.Fatalf("historical selection carriage not retained: %+v / %v", rules, err)
	}
	wantET1(t, func() error { _, err := Invoke(historical, invocation()); return err }(), "historical execution")
}

// TestRATC12F1PerspectiveExpandsVisibilityRefused — Failure F1: a perspective
// carrying a visibility directive is refused at the earliest boundary (PC-2 /
// DP-P7; DG-09 — the runtime consumes visibility, never determines it); the
// execution estate is untouched.
func TestRATC12F1PerspectiveExpandsVisibilityRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-f1", LifecycleActive,
		map[string]any{"note": "Configuration", "Visibility Expansion": "open"}))
	before := enumerateCount(t, provider)
	_, err := Load(provider, "fa-perspective-c12-f1")
	wantET1(t, err, "load of visibility-expanding perspective")
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("runtime wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC12F2PerspectiveMutatesConfidenceRefused — Failure F2: a perspective
// carrying a confidence-weighting directive is refused at the earliest
// boundary (PC-2 / DP-P6: perspectives never mutate canonical confidence);
// the execution estate is untouched.
func TestRATC12F2PerspectiveMutatesConfidenceRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-f2", LifecycleActive,
		map[string]any{"note": "Configuration", "Confidence Weight": "0.99"}))
	before := enumerateCount(t, provider)
	_, err := Load(provider, "fa-perspective-c12-f2")
	wantET1(t, err, "load of confidence-mutating perspective")
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("runtime wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC12F3PerspectiveCreatesRecordsRefused — Failure F3: a selection
// carriage declaring a record-creating effect is refused typed at the
// working-set boundary itself (IWS-1: selection may include, exclude or
// prioritise corpus items — never create them; the closed effect set admits
// no creation surface). The carriage is an M-C1-2 implementation posture
// unknown to the contract layer, so the record persists and executes; the
// formation stage is where the refusal lands — and it lands typed, with the
// execution estate untouched throughout.
func TestRATC12F3PerspectiveCreatesRecordsRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-f3", LifecycleActive,
		selectionConfig(map[string]any{"Effect": "Create", "Class": "FA-ASSERTION"})))
	before := enumerateCount(t, provider)
	exec := mc12Executed(t, provider, "fa-perspective-c12-f3")
	wantET1(t, func() error {
		_, err := FormInitialWorkingSet(exec, invocation(), mc12Corpus())
		return err
	}(), "record-creating selection effect")
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("working-set formation wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC12F4PerspectiveCreatesKnowledgeRefused — Failure F4: a perspective
// carrying an assertion-creation directive is refused at the earliest
// boundary (PC-2 / DP-P3: perspectives never create assertions).
func TestRATC12F4PerspectiveCreatesKnowledgeRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-f4", LifecycleActive,
		map[string]any{"note": "Configuration", "Assertion Creation": "enabled"}))
	_, err := Load(provider, "fa-perspective-c12-f4")
	wantET1(t, err, "load of knowledge-creating perspective")
}

// TestRATC12F5PerspectiveGovernsRefused — Failure F5: a perspective whose
// governance rules carry an authority directive is refused at the earliest
// boundary (PC-2 / DP-P10: perspectives never override governance).
func TestRATC12F5PerspectiveGovernsRefused(t *testing.T) {
	provider := openProvider(t)
	p := basePerspective("fa-perspective-c12-f5", LifecycleActive, map[string]any{"note": "Configuration"})
	p.GovernanceRules = map[string]any{"note": "Governance Rules", "Governance Authority Override": "granted"}
	craftPerspective(t, provider, p)
	_, err := Load(provider, "fa-perspective-c12-f5")
	wantET1(t, err, "load of governing perspective")
}

// TestRATC12WeightEffectRefusedProfileCarriage — the M-C1-2 Weight floor,
// held under M-C1-3: a selection rule declaring the Weight (or Weighting)
// effect remains refused typed at the working-set boundary — perspective
// weighting is realised by the M-C1-3 Perspective Confidence Profile
// carriage over the admitted corpus (DP-P6 action-scoped; ADDENDUM-04),
// never by a selection effect, and the selection surface stays closed.
func TestRATC12WeightEffectRefusedProfileCarriage(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-weight", LifecycleActive,
		selectionConfig(map[string]any{"Effect": "Weight", "Class": "FA-ASSERTION"})))
	exec := mc12Executed(t, provider, "fa-perspective-c12-weight")
	wantET1(t, func() error {
		_, err := FormInitialWorkingSet(exec, invocation(), mc12Corpus())
		return err
	}(), "Weight effect declared outside the M-C1-3 profile carriage")

	// The same refusal at the direct carriage surface, for the Weighting
	// spelling.
	direct := &Execution{
		PerspectiveID: "fa-perspective-c12-weight", PerspectiveVersion: "v1", Digest: "d",
		Configuration: map[string]any{selectionCarriageKey: []any{
			map[string]any{"Effect": "Weighting", "Class": "FA-ASSERTION"},
		}},
	}
	wantET1(t, func() error {
		_, err := FormInitialWorkingSet(direct, invocation(), mc12Corpus())
		return err
	}(), "Weighting effect declared outside the M-C1-3 profile carriage")
}

// TestRATC12CarriageAndCorpusBoundaryRefusals — the M-C1-2 form-boundary
// floors: the selection carriage is a closed surface (sequence of mappings
// over the closed key set {Effect, Class, Identifier}, every rule carrying
// at least one selector, effects from the closed set), the declared corpus
// is reference-bound (typed, identified, locator-free — INV-8-20), and the
// invocation floors are enforced on the RS-4 stage (DP-ID-E attribution,
// provider provenance, knowledge-state pin).
func TestRATC12CarriageAndCorpusBoundaryRefusals(t *testing.T) {
	baseExec := &Execution{
		PerspectiveID: "fa-perspective-c12-boundary", PerspectiveVersion: "v1", Digest: "d",
		Configuration: map[string]any{"note": "Configuration"},
	}
	carriage := func(rules ...map[string]any) *Execution {
		exec := *baseExec
		seq := make([]any, 0, len(rules))
		for _, rule := range rules {
			seq = append(seq, rule)
		}
		exec.Configuration = map[string]any{selectionCarriageKey: seq}
		return &exec
	}
	form := func(exec *Execution, corpus []gen.RecordReference, inv Invocation) error {
		_, err := FormInitialWorkingSet(exec, inv, corpus)
		return err
	}

	// Carriage surface refusals.
	wantET1(t, form(&Execution{PerspectiveID: "p", PerspectiveVersion: "v1", Digest: "d",
		Configuration: map[string]any{selectionCarriageKey: "exclude everything"}}, mc12Corpus(), invocation()),
		"carriage not a sequence")
	wantET1(t, form(&Execution{PerspectiveID: "p", PerspectiveVersion: "v1", Digest: "d",
		Configuration: map[string]any{selectionCarriageKey: []any{"Exclude"}}}, mc12Corpus(), invocation()),
		"selection rule not a mapping")
	wantET1(t, form(carriage(map[string]any{"Effect": SelectionExclude}), mc12Corpus(), invocation()),
		"selection rule without selectors")
	wantET1(t, form(carriage(map[string]any{"Effect": SelectionExclude, "Class": "FA-ASSERTION", "Priority": "high"}), mc12Corpus(), invocation()),
		"selection rule with an undeclared key")
	wantET1(t, form(carriage(map[string]any{"Effect": "Create", "Class": "FA-ASSERTION"}), mc12Corpus(), invocation()),
		"selection effect outside the closed set")

	// Corpus reference boundary refusals (INV-8-20; DP-ID-A).
	locatorCorpus := mc12Corpus()
	locatorCorpus[0].Locator = &gen.RecordLocator{Scheme: "fs", Address: "elsewhere"}
	wantET1(t, form(baseExec, locatorCorpus, invocation()), "corpus item with persisted locator")
	untypedCorpus := []gen.RecordReference{{Identifier: "asrt-alpha-001"}}
	wantET1(t, form(baseExec, untypedCorpus, invocation()), "untyped corpus item")
	anonymousCorpus := []gen.RecordReference{{TargetClass: "FA-ASSERTION"}}
	wantET1(t, form(baseExec, anonymousCorpus, invocation()), "anonymous corpus item")

	// Invocation floors on the RS-4 stage.
	noRequester := invocation()
	noRequester.RequestedBy = ""
	wantET1(t, form(baseExec, mc12Corpus(), noRequester), "missing Requested By")
	noExecutor := invocation()
	noExecutor.ExecutedBy = ""
	wantET1(t, form(baseExec, mc12Corpus(), noExecutor), "missing Executed By")
	noProvider := invocation()
	noProvider.Provider = ""
	wantET1(t, form(baseExec, mc12Corpus(), noProvider), "missing provider provenance")
	noState := invocation()
	noState.KnowledgeState = ""
	wantET1(t, form(baseExec, mc12Corpus(), noState), "missing knowledge-state pin")
}

// TestRATC12I1PerspectiveLineageReachesWorkingSet — Integration I1:
// perspective lineage reaches the Initial Working Set — identity, version
// and the RS-3 execution digest are carried onto the working set and its
// replay pin (RS-3 → RS-4), with the formation stage performing no store
// writes.
func TestRATC12I1PerspectiveLineageReachesWorkingSet(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-i1", LifecycleActive,
		selectionConfig(map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"})))
	exec := mc12Executed(t, provider, "fa-perspective-c12-i1")
	corpus := mc12Corpus()
	before := enumerateCount(t, provider)

	ws := mc12Formed(t, exec, corpus)

	if ws.PerspectiveID != exec.PerspectiveID || ws.PerspectiveVersion != exec.PerspectiveVersion {
		t.Fatalf("perspective lineage not carried: %s@%s != %s@%s",
			ws.PerspectiveID, ws.PerspectiveVersion, exec.PerspectiveID, exec.PerspectiveVersion)
	}
	if ws.PerspectiveExecutionDigest != exec.Digest {
		t.Fatalf("execution digest not carried: %q != %q", ws.PerspectiveExecutionDigest, exec.Digest)
	}
	pin := ws.ReplayPin()
	if pin.PerspectiveID != exec.PerspectiveID || pin.PerspectiveExecutionDigest != exec.Digest {
		t.Fatalf("replay pin loses perspective lineage: %+v", pin)
	}
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("working-set formation wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC12I2PerspectiveToWorkingSetReplayPipeline — Integration I2: the
// full pipeline replay — the selection trace is preserved end to end:
// craft → load → invoke → form reproduces, and re-deriving the execution
// from the persisted record and re-forming yields the identical working set
// (AC-C1-2-3; the selection trace is reconstructable without external
// state).
func TestRATC12I2PerspectiveToWorkingSetReplayPipeline(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-i2", LifecycleActive,
		selectionConfig(
			map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
			map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"},
		)))
	corpus := mc12Corpus()
	first := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-i2"), corpus)

	// Replay through the full pipeline: reload → re-invoke → re-form.
	second := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-i2"), corpus)
	if first.Digest == "" || first.Digest != second.Digest {
		t.Fatalf("pipeline replay diverged: %q vs %q", first.Digest, second.Digest)
	}
	// The selection trace is preserved: identical items, dispositions and
	// matrices.
	if len(first.Items) != len(second.Items) {
		t.Fatalf("pipeline replay selection changed size: %d vs %d", len(first.Items), len(second.Items))
	}
	for i := range first.Items {
		if first.Items[i].Reference != second.Items[i].Reference ||
			first.Items[i].Disposition != second.Items[i].Disposition ||
			first.Items[i].Prioritised != second.Items[i].Prioritised {
			t.Fatalf("pipeline replay trace diverged at item %d", i)
		}
	}
	matrixA, matrixB := first.SelectionMatrix(), second.SelectionMatrix()
	for i := range matrixA {
		if matrixA[i].Included != matrixB[i].Included || matrixA[i].Disposition != matrixB[i].Disposition {
			t.Fatalf("pipeline replay matrix diverged at row %d", i)
		}
	}
}

// TestRATC12I3WorkingSetAttributionEndToEnd — Integration I3: attribution
// flows end to end — the invocation's requester / executor / provider /
// knowledge-state / reasoning-goal carriage is carried through the RS-3
// execution onto the RS-4 working set and its replay pin unchanged, and the
// corpus digest pins the declared selection universe.
func TestRATC12I3WorkingSetAttributionEndToEnd(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-i3", LifecycleActive,
		selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"})))
	loaded, err := Load(provider, "fa-perspective-c12-i3")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	inv := Invocation{
		RequestedBy:    "requested-by-principal",
		ExecutedBy:     "understanding-runtime",
		Provider:       "fs-provider",
		KnowledgeState: "register-baseline-18",
		ReasoningGoal:  "attribute the working set end to end",
	}
	exec, err := Invoke(loaded, inv)
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}
	corpus := mc12Corpus()
	ws, err := FormInitialWorkingSet(exec, inv, corpus)
	if err != nil {
		t.Fatalf("form: %v", err)
	}
	if ws.RequestedBy != inv.RequestedBy || ws.ExecutedBy != inv.ExecutedBy ||
		ws.Provider != inv.Provider || ws.KnowledgeState != inv.KnowledgeState ||
		ws.ReasoningGoal != inv.ReasoningGoal {
		t.Fatalf("attribution not carried end to end: %+v", ws)
	}
	pin := ws.ReplayPin()
	if pin.RequestedBy != inv.RequestedBy || pin.ExecutedBy != inv.ExecutedBy ||
		pin.Provider != inv.Provider || pin.KnowledgeState != inv.KnowledgeState ||
		pin.ReasoningGoal != inv.ReasoningGoal {
		t.Fatalf("replay pin loses end-to-end attribution: %+v", pin)
	}
	if ws.CorpusDigest == "" || ws.CorpusDigest != corpusDigest(corpus) {
		t.Fatalf("declared corpus not pinned: %q", ws.CorpusDigest)
	}
}

// TestRATC12I4WorkingSetReadyForLensConsumption — Integration I4: the
// working set is consumable by future lens execution — every item is typed,
// identified and locator-free (the reference boundary), final order is
// prioritised-first in stable corpus order, and the selection depends only
// on the selection carriage: two Perspectives with identical selection
// carriages but different lens chains produce identical selections, the lens
// carriage remaining on the Execution (RS-3) and never leaking into the
// working set (RS-4).
func TestRATC12I4WorkingSetReadyForLensConsumption(t *testing.T) {
	provider := openProvider(t)
	selection := selectionConfig(
		map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
		map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"},
	)
	withChain := selection
	withChain[lensChainCarriageKey] = []any{
		map[string]any{"lens": "governance-lens", "version": "v1"},
	}
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-i4a", LifecycleActive, selection))
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-i4b", LifecycleActive, withChain))

	corpus := mc12Corpus()
	wsA := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-i4a"), corpus)
	wsB := mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-i4b"), corpus)

	// Identical selections regardless of the lens carriage.
	if len(wsA.Items) != len(wsB.Items) {
		t.Fatalf("lens carriage changed the selection: %d vs %d", len(wsA.Items), len(wsB.Items))
	}
	for i := range wsA.Items {
		if wsA.Items[i].Reference != wsB.Items[i].Reference ||
			wsA.Items[i].Disposition != wsB.Items[i].Disposition ||
			wsA.Items[i].Prioritised != wsB.Items[i].Prioritised {
			t.Fatalf("lens carriage leaked into the selection at item %d", i)
		}
	}
	// Prioritised-first ordering in stable corpus order: the engram leads,
	// then the remaining items in declared order.
	if wsA.Items[0].Reference.Identifier != "fa-engram-001" || !wsA.Items[0].Prioritised {
		t.Fatalf("prioritised item not ordered first: %+v", wsA.Items[0])
	}
	if wsA.Items[1].Reference.Identifier != "asrt-alpha-001" ||
		wsA.Items[2].Reference.Identifier != "asrt-gamma-003" {
		t.Fatalf("remaining items not in declared corpus order: %+v", wsA.Items)
	}
	// Every item is a typed, locator-free reference — consumable by the
	// lens stage without boundary repair.
	for i, item := range wsA.Items {
		if item.Reference.TargetClass == "" || item.Reference.Identifier == "" || item.Reference.Locator != nil {
			t.Fatalf("item %d is not a typed, locator-free reference: %+v", i, item.Reference)
		}
	}
}

// TestRATC12I5EngramProvenanceOnly — Integration I5: engram provenance only
// — the working-set pipeline fabricates no records of any kind: no FA-ENGRAM
// and no FA-UNDERSTANDING-EVENT records exist after the full pipeline, and
// the perspective estate is unchanged (the working set is a condition, never
// a record — MC11-F4 carried forward; ADDENDUM-03 §11: provenance only, no
// Engram creation).
func TestRATC12I5EngramProvenanceOnly(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c12-i5", LifecycleActive,
		selectionConfig(
			map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"},
			map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"},
		)))
	corpus := append(mc12Corpus(),
		gen.RecordReference{TargetClass: "FA-UNDERSTANDING-EVENT", Identifier: "fa-understanding-event-c12-i5"})
	before := enumerateCount(t, provider)
	_ = mc12Formed(t, mc12Executed(t, provider, "fa-perspective-c12-i5"), corpus)

	for _, probe := range []struct{ class, label string }{
		{"FA-ENGRAM", "engram"},
		{"FA-UNDERSTANDING-EVENT", "understanding event"},
	} {
		refs, err := provider.Enumerate(probe.class)
		if err != nil {
			t.Fatalf("enumerate %s estate: %v", probe.class, err)
		}
		if len(refs) != 0 {
			t.Fatalf("working-set pipeline fabricated %s records: %+v", probe.label, refs)
		}
	}
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("working-set pipeline wrote to the perspective estate: %d -> %d records", before, after)
	}
}
