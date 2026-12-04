// Tests for Perspective Replay & Audit (ECOS-F:15 WS-C, milestone M-C1-4
// "Perspective Replay & Audit"; AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01
// ADDENDUM-06).
//
// Posture (mirroring the M-C1-1..M-C1-3 estates): stdlib testing only; typed
// ET-1/ET-2 refusals, never untyped errors; the replay battery performs no
// store writes — every refusal test additionally asserts the execution
// estate is untouched. ADDENDUM-06 §2 scope: validation of the realised
// WS-C stages (Perspective Runtime, Initial Working Set Formation,
// Perspective Confidence Profiles, Perspective-Weighted Evaluation) under
// replay and audit conditions — no new selection behaviour, no new
// confidence behaviour, no new runtime stages.
//
// RAT-C1-4 matrix (ADDENDUM-06 §8-§11):
//
//	Golden:      G1 (runtime replay), G2 (working-set replay),
//	             G3 (confidence replay), G4 (explanation replay),
//	             G5 (audit reconstruction)
//	Dark:        D1 (explicit-None replay), D2 (empty working-set replay),
//	             D3 (zero-influence profile replay),
//	             D4 (historical perspective replay)
//	Failure:     F1 (replay fabrication), F2 (replay mutation),
//	             F3 (confidence rewrite), F4 (replay creates knowledge),
//	             F5 (replay bypasses governance)
//	Integration: I1 (perspective → working set → replay),
//	             I2 (perspective → confidence → replay),
//	             I3 (perspective → attribution → replay),
//	             I4 (perspective → event provenance → replay),
//	             I5 (perspective → future lens consumption → replay)
package perspective

import (
	"fmt"
	"reflect"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// mc14AuditRow is one row of the ADDENDUM-06 §6 Perspective Audit Matrix:
// every audited execution discloses which perspective ran, who requested it,
// who executed it, under which provider, and what the working-set, weighting
// and replay outcomes were — reconstructable from persisted records alone.
type mc14AuditRow struct {
	Perspective       string
	Version           string
	RequestedBy       string
	ExecutedBy        string
	Provider          string
	WorkingSetOutcome string
	WeightingOutcome  string
	ReplayOutcome     string
}

// mc14AdmittedCanonical filters the declared canonical basis to the admitted
// working set (the M-C1-3 mc13Evaluated posture): excluded corpus members
// are outside the admitted set and their canonical inputs are not declared
// (IWS-3: weighting lives within the admitted corpus only).
func mc14AdmittedCanonical(ws *WorkingSet, canonical []CanonicalConfidence) []CanonicalConfidence {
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
	return inputs
}

// mc14Chain derives the full RS-3 → RS-4 → evaluation chain for a
// perspective over the M-C1-2 corpus and M-C1-3 canonical basis — the
// realised WS-C execution path the milestone replays and audits.
func mc14Chain(t *testing.T, provider store.Store, id string) (*Execution, *WorkingSet, *WeightedEvaluation) {
	t.Helper()
	exec := mc12Executed(t, provider, id)
	ws := mc12Formed(t, exec, mc12Corpus())
	ev, err := EvaluateWorkingSet(ws, exec, mc14AdmittedCanonical(ws, mc13Canonical()))
	if err != nil {
		t.Fatalf("evaluate %s: %v", id, err)
	}
	return exec, ws, ev
}

// TestRATC14G1PerspectiveRuntimeReplay — Golden G1: Perspective Runtime
// replay — an equivalent Perspective outcome. Re-loading the persisted
// record and re-invoking with identical attribution reproduces the execution
// digest, the replay pin, the declared lens chain, the weighting posture and
// the configuration pin (AC-C1-4-1; RAT-C1-4-G1).
func TestRATC14G1PerspectiveRuntimeReplay(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-g1", LifecycleActive,
		mergeConfig(
			selectionConfig(map[string]any{"Effect": SelectionPrioritise, "Identifier": "asrt-beta-002"}),
			profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.9"}),
			lensChainConfig(map[string]any{"lens": "governance-lens", "version": "v1"}),
		)))
	before := enumerateCount(t, provider)

	first := mc12Executed(t, provider, "fa-perspective-c14-g1")
	second := mc12Executed(t, provider, "fa-perspective-c14-g1")

	if first.Digest == "" || first.Digest != second.Digest {
		t.Fatalf("runtime replay diverged: %q vs %q", first.Digest, second.Digest)
	}
	if first.ReplayPin() != second.ReplayPin() {
		t.Fatalf("runtime replay pin diverged: %+v vs %+v", first.ReplayPin(), second.ReplayPin())
	}
	if !reflect.DeepEqual(first.LensChain, second.LensChain) {
		t.Fatalf("runtime replay lost the declared lens chain: %+v vs %+v", first.LensChain, second.LensChain)
	}
	if len(first.LensChain) != 1 || first.LensChain[0].Lens != "governance-lens" ||
		first.LensChain[0].Version != "v1" || first.LensChain[0].Position != 0 {
		t.Fatalf("declared lens chain not carried faithfully: %+v", first.LensChain)
	}
	if !first.WeightingPresent || !second.WeightingPresent {
		t.Fatalf("runtime replay lost the declared weighting posture: %+v vs %+v",
			first.WeightingPresent, second.WeightingPresent)
	}
	if first.ConfigurationDigest == "" || first.ConfigurationDigest != second.ConfigurationDigest {
		t.Fatalf("runtime replay lost the configuration pin: %q vs %q",
			first.ConfigurationDigest, second.ConfigurationDigest)
	}
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("replay wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC14G2WorkingSetReplay — Golden G2: Initial Working Set replay — an
// equivalent Working Set. Re-deriving the working set from the replayed
// execution over the same corpus reproduces the digest, the items, the
// selection matrix and the working-set replay pin (AC-C1-4-2; RAT-C1-4-G2).
func TestRATC14G2WorkingSetReplay(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-g2", LifecycleActive,
		selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"})))
	corpus := mc12Corpus()

	first := mc12Executed(t, provider, "fa-perspective-c14-g2")
	ws1 := mc12Formed(t, first, corpus)
	second := mc12Executed(t, provider, "fa-perspective-c14-g2")
	ws2 := mc12Formed(t, second, corpus)

	if ws1.Digest == "" || ws1.Digest != ws2.Digest {
		t.Fatalf("working-set replay diverged: %q vs %q", ws1.Digest, ws2.Digest)
	}
	if !reflect.DeepEqual(ws1.Items, ws2.Items) {
		t.Fatalf("working-set replay changed the admitted items: %+v vs %+v", ws1.Items, ws2.Items)
	}
	if !reflect.DeepEqual(ws1.SelectionMatrix(), ws2.SelectionMatrix()) {
		t.Fatalf("working-set replay changed the selection matrix")
	}
	if ws1.ReplayPin() != ws2.ReplayPin() {
		t.Fatalf("working-set replay pin diverged: %+v vs %+v", ws1.ReplayPin(), ws2.ReplayPin())
	}
	if ws1.PerspectiveExecutionDigest != first.Digest ||
		ws2.PerspectiveExecutionDigest != second.Digest {
		t.Fatalf("working-set replay lost the execution lineage: %q vs %q",
			ws1.PerspectiveExecutionDigest, ws2.PerspectiveExecutionDigest)
	}
}

// TestRATC14G3ConfidenceReplay — Golden G3: Perspective Confidence replay —
// an equivalent Weighting Outcome. Re-evaluating the replayed working set
// reproduces the evaluation digest, the items, the confidence explanation
// matrix and the evaluation replay pin (AC-C1-4-3; RAT-C1-4-G3).
func TestRATC14G3ConfidenceReplay(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-g3", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	corpus := mc12Corpus()
	canonical := mc13Canonical()

	first := mc12Executed(t, provider, "fa-perspective-c14-g3")
	ws1 := mc12Formed(t, first, corpus)
	ev1, err := EvaluateWorkingSet(ws1, first, canonical)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	second := mc12Executed(t, provider, "fa-perspective-c14-g3")
	ws2 := mc12Formed(t, second, corpus)
	ev2, err := EvaluateWorkingSet(ws2, second, canonical)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}

	if ev1.Digest == "" || ev1.Digest != ev2.Digest {
		t.Fatalf("confidence replay diverged: %q vs %q", ev1.Digest, ev2.Digest)
	}
	if !reflect.DeepEqual(ev1.Items, ev2.Items) {
		t.Fatalf("confidence replay changed the weighted items")
	}
	if !reflect.DeepEqual(ev1.ExplanationMatrix(), ev2.ExplanationMatrix()) {
		t.Fatalf("confidence replay changed the explanation matrix")
	}
	if ev1.ReplayPin() != ev2.ReplayPin() {
		t.Fatalf("confidence replay pin diverged: %+v vs %+v", ev1.ReplayPin(), ev2.ReplayPin())
	}
	if ev1.PerspectiveExecutionDigest != first.Digest || ev1.WorkingSetDigest != ws1.Digest {
		t.Fatalf("confidence replay lost the execution/working-set lineage: %+v", ev1.ReplayPin())
	}
}

// TestRATC14G4ExplanationReplayAnswersWhy — Golden G4: Perspective
// Explanation replay — the explanation is reconstructed. Re-running the full
// chain reproduces the selection and confidence explanation matrices
// byte-for-byte, and the matrices alone answer why each item was included,
// excluded or weighted — B14-Q5's "why did this Perspective produce this
// outcome?" is answerable from persisted records without external
// reconstruction (AC-C1-4-5; RAT-C1-4-G4).
func TestRATC14G4ExplanationReplayAnswersWhy(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-g4", LifecycleActive,
		mergeConfig(
			selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"}),
			profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.8"}),
		)))
	corpus := mc12Corpus()

	exec1 := mc12Executed(t, provider, "fa-perspective-c14-g4")
	ws1 := mc12Formed(t, exec1, corpus)
	ev1, err := EvaluateWorkingSet(ws1, exec1, mc14AdmittedCanonical(ws1, mc13Canonical()))
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	exec2 := mc12Executed(t, provider, "fa-perspective-c14-g4")
	ws2 := mc12Formed(t, exec2, corpus)
	ev2, err := EvaluateWorkingSet(ws2, exec2, mc14AdmittedCanonical(ws2, mc13Canonical()))
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}

	sel1, sel2 := ws1.SelectionMatrix(), ws2.SelectionMatrix()
	if !reflect.DeepEqual(sel1, sel2) {
		t.Fatalf("explanation replay changed the selection matrix")
	}
	conf1, conf2 := ev1.ExplanationMatrix(), ev2.ExplanationMatrix()
	if !reflect.DeepEqual(conf1, conf2) {
		t.Fatalf("explanation replay changed the confidence matrix")
	}
	for i, row := range sel1 {
		if row.Explanation == "" {
			t.Fatalf("selection matrix row %d carries no explanation", i)
		}
		if row.Reference.Identifier == "asrt-beta-002" &&
			!contains(row.Explanation, "absent — excluded by Perspective selection rule") {
			t.Fatalf("excluded posture not explainable: %q", row.Explanation)
		}
		if row.Reference.Identifier == "asrt-gamma-003" &&
			!contains(row.Explanation, "included by the default selection posture") {
			t.Fatalf("default posture not explainable: %q", row.Explanation)
		}
	}
	for i, row := range conf1 {
		if row.Explanation == "" {
			t.Fatalf("confidence matrix row %d carries no explanation", i)
		}
		if row.Reference.Identifier == "asrt-alpha-001" &&
			!contains(row.Explanation, "weighted by Perspective confidence profile rule") {
			t.Fatalf("weighted posture not explainable: %q", row.Explanation)
		}
	}
}

// TestRATC14G5AuditReconstruction — Golden G5: Perspective Audit
// reconstruction — the audit chain is complete. The ADDENDUM-06 §6 audit
// matrix is built over a weighted+selection perspective, a profile-less
// perspective and an explicit-None evaluation; every row is complete, and
// the lineage chain (execution digest → working-set lineage → evaluation
// lineage) reconstructs in both the original and the replayed runs
// (AC-C1-4-6; RAT-C1-4-G5).
func TestRATC14G5AuditReconstruction(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-g5-weighted", LifecycleActive,
		mergeConfig(
			selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"}),
			profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.9"}),
		)))
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-g5-plain", LifecycleActive,
		map[string]any{"note": "Configuration"}))
	corpus := mc12Corpus()

	// (a) Weighted + selection perspective: full chain, original and replay.
	execA, wsA, evA := mc14Chain(t, provider, "fa-perspective-c14-g5-weighted")
	execA2, wsA2, evA2 := mc14Chain(t, provider, "fa-perspective-c14-g5-weighted")
	for _, run := range []struct {
		label                          string
		exec                           *Execution
		ws                             *WorkingSet
		ev                             *WeightedEvaluation
		execDigest, wsDigest, evDigest string
	}{
		{"original", execA, wsA, evA, execA.Digest, wsA.Digest, evA.Digest},
		{"replayed", execA2, wsA2, evA2, execA2.Digest, wsA2.Digest, evA2.Digest},
	} {
		if run.exec.Digest != run.ws.PerspectiveExecutionDigest ||
			run.exec.Digest != run.ev.PerspectiveExecutionDigest {
			t.Fatalf("audit chain %s: execution lineage not reconstructable", run.label)
		}
		if run.ws.Digest != run.ev.WorkingSetDigest {
			t.Fatalf("audit chain %s: working-set lineage not reconstructable", run.label)
		}
	}
	if execA.Digest != execA2.Digest || wsA.Digest != wsA2.Digest || evA.Digest != evA2.Digest {
		t.Fatalf("weighted audit replay diverged across runs")
	}

	// (b) Profile-less perspective: the unweighted posture is disclosed.
	execB, wsB, evB := mc14Chain(t, provider, "fa-perspective-c14-g5-plain")
	if evB.ProfileApplied {
		t.Fatalf("profile-less posture disclosed as profile-applied: %+v", evB.ReplayPin())
	}

	// (c) Explicit-None evaluation: no perspective executed, honestly.
	wsC, err := FormInitialWorkingSet(nil, invocation(), corpus)
	if err != nil {
		t.Fatalf("form explicit-None working set: %v", err)
	}
	evC, err := EvaluateWorkingSet(wsC, nil, mc13Canonical())
	if err != nil {
		t.Fatalf("evaluate explicit-None working set: %v", err)
	}
	wsC2, err := FormInitialWorkingSet(nil, invocation(), corpus)
	if err != nil {
		t.Fatalf("replay explicit-None working set: %v", err)
	}
	evC2, err := EvaluateWorkingSet(wsC2, nil, mc13Canonical())
	if err != nil {
		t.Fatalf("replay explicit-None evaluation: %v", err)
	}
	if !wsC.ExplicitNone || !evC.ExplicitNone || wsC.Digest != wsC2.Digest || evC.Digest != evC2.Digest {
		t.Fatalf("explicit-None audit replay diverged: %+v vs %+v", wsC.ReplayPin(), wsC2.ReplayPin())
	}

	rows := []mc14AuditRow{
		{
			Perspective: execA.PerspectiveID, Version: execA.PerspectiveVersion,
			RequestedBy: execA.RequestedBy, ExecutedBy: execA.ExecutedBy, Provider: execA.Provider,
			WorkingSetOutcome: fmt.Sprintf("%d of %d corpus items admitted (asrt-beta-002 excluded)",
				len(wsA.Items), len(corpus)),
			WeightingOutcome: "weighted — Perspective confidence profile applied (action-scoped derivation)",
			ReplayOutcome:    "reproduced — execution, working-set and evaluation digests equal across replay",
		},
		{
			Perspective: execB.PerspectiveID, Version: execB.PerspectiveVersion,
			RequestedBy: execB.RequestedBy, ExecutedBy: execB.ExecutedBy, Provider: execB.Provider,
			WorkingSetOutcome: fmt.Sprintf("%d of %d corpus items admitted (default posture)",
				len(wsB.Items), len(corpus)),
			WeightingOutcome: "unweighted — no profile declared (DP-P6: profile absence is never inferred into influence)",
			ReplayOutcome:    "reproduced — unweighted evaluation deterministic over the persisted record",
		},
		{
			Perspective: "explicit-None (no Perspective executed)", Version: "-",
			RequestedBy: wsC.RequestedBy, ExecutedBy: wsC.ExecutedBy, Provider: wsC.Provider,
			WorkingSetOutcome: "explicit-None disclosed — the declared visible corpus is carried unmodified",
			WeightingOutcome:  "unweighted — explicit-None posture; canonical confidence carried unweighted",
			ReplayOutcome:     "reproduced — working-set and evaluation digests equal across replay",
		},
	}
	for i, row := range rows {
		for _, field := range []struct{ name, value string }{
			{"Perspective", row.Perspective}, {"Version", row.Version},
			{"Requested By", row.RequestedBy}, {"Executed By", row.ExecutedBy},
			{"Provider", row.Provider}, {"Working Set Outcome", row.WorkingSetOutcome},
			{"Weighting Outcome", row.WeightingOutcome}, {"Replay Outcome", row.ReplayOutcome},
		} {
			if field.value == "" {
				t.Fatalf("audit matrix row %d leaves %s empty — audit chain incomplete", i, field.name)
			}
		}
	}
}

// TestRATC14D1ExplicitNoneReplayPreserved — Dark D1: Explicit None replay —
// the explicit-None posture is preserved. Re-deriving the explicit-None
// working set and evaluation reproduces both digests, keeps the posture
// disclosed, retains the canonical ordering and carries every item
// unweighted (AC-C1-4-1..3 over the explicit-None path; RAT-C1-4-D1).
func TestRATC14D1ExplicitNoneReplayPreserved(t *testing.T) {
	corpus := mc12Corpus()
	canonical := mc13Canonical()

	ws1, err := FormInitialWorkingSet(nil, invocation(), corpus)
	if err != nil {
		t.Fatalf("form explicit-None working set: %v", err)
	}
	ev1, err := EvaluateWorkingSet(ws1, nil, canonical)
	if err != nil {
		t.Fatalf("evaluate explicit-None working set: %v", err)
	}
	ws2, err := FormInitialWorkingSet(nil, invocation(), corpus)
	if err != nil {
		t.Fatalf("replay explicit-None working set: %v", err)
	}
	ev2, err := EvaluateWorkingSet(ws2, nil, canonical)
	if err != nil {
		t.Fatalf("replay explicit-None evaluation: %v", err)
	}

	if ws1.Digest == "" || ws1.Digest != ws2.Digest || ev1.Digest == "" || ev1.Digest != ev2.Digest {
		t.Fatalf("explicit-None replay diverged: %q/%q vs %q/%q", ws1.Digest, ev1.Digest, ws2.Digest, ev2.Digest)
	}
	if !ws2.ExplicitNone || !ev2.ExplicitNone {
		t.Fatalf("explicit-None posture lost on replay: %+v / %+v", ws2.ReplayPin(), ev2.ReplayPin())
	}
	if fmt.Sprint(mc13Order(ev1)) != fmt.Sprint([]string{"asrt-alpha-001", "asrt-beta-002", "asrt-gamma-003", "fa-engram-001"}) {
		t.Fatalf("explicit-None replay reordered the canonical ordering: %v", mc13Order(ev1))
	}
	for i, item := range ev2.Items {
		if item.PerspectiveWeight != ConfidenceWeightUnweighted || item.DerivedEvaluation != item.CanonicalConfidence {
			t.Fatalf("explicit-None replay weighted item %d: %+v", i, item)
		}
		if !contains(item.Explanation, "explicit-None posture") {
			t.Fatalf("explicit-None replay item %d posture not disclosed: %q", i, item.Explanation)
		}
	}
	for i, row := range ws2.SelectionMatrix() {
		if row.Disposition != DispositionExplicitNone ||
			!contains(row.Explanation, "explicit-None default selection posture") {
			t.Fatalf("explicit-None replay selection row %d posture not preserved: %+v", i, row)
		}
	}
}

// TestRATC14D2EmptyWorkingSetReplayReproducible — Dark D2: empty working-set
// replay — the empty result is reproduced. An empty declared corpus is a
// valid, honest posture: the working set and evaluation carry zero items,
// empty matrices and non-empty digests, and the replay reproduces them
// exactly — nothing is fabricated into the emptiness (AC-C1-4-1..3 over the
// empty path; RAT-C1-4-D2).
func TestRATC14D2EmptyWorkingSetReplayReproducible(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-d2", LifecycleActive,
		map[string]any{"note": "Configuration"}))
	exec := mc12Executed(t, provider, "fa-perspective-c14-d2")
	empty := []gen.RecordReference{}

	ws1, err := FormInitialWorkingSet(exec, invocation(), empty)
	if err != nil {
		t.Fatalf("form empty working set: %v", err)
	}
	if len(ws1.Items) != 0 || ws1.ExplicitNone || ws1.Digest == "" {
		t.Fatalf("empty working-set posture not honest: %+v", ws1.ReplayPin())
	}
	if len(ws1.SelectionMatrix()) != 0 {
		t.Fatalf("empty working set fabricated selection rows: %+v", ws1.SelectionMatrix())
	}
	ev1, err := EvaluateWorkingSet(ws1, exec, nil)
	if err != nil {
		t.Fatalf("evaluate empty working set: %v", err)
	}
	if len(ev1.Items) != 0 || len(ev1.ExplanationMatrix()) != 0 || ev1.Digest == "" {
		t.Fatalf("empty evaluation posture not honest: %+v", ev1.ReplayPin())
	}

	ws2, err := FormInitialWorkingSet(exec, invocation(), empty)
	if err != nil {
		t.Fatalf("replay empty working set: %v", err)
	}
	ev2, err := EvaluateWorkingSet(ws2, exec, nil)
	if err != nil {
		t.Fatalf("replay empty evaluation: %v", err)
	}
	if ws1.Digest != ws2.Digest || ev1.Digest != ev2.Digest {
		t.Fatalf("empty working-set replay diverged: %q/%q vs %q/%q", ws1.Digest, ev1.Digest, ws2.Digest, ev2.Digest)
	}
}

// TestRATC14D3ZeroInfluenceProfileReplayNoDrift — Dark D3: zero-influence
// profile replay — canonical behaviour reproduced. A profile whose weights
// are all 1 is disclosed as applied but produces no behavioural drift: the
// ordering equals the profile-less evaluation and the replay reproduces the
// outcome exactly (AC-C1-4-1..3 over the zero-influence path; RAT-C1-4-D3,
// replaying the RAT-C1-3-D2 posture).
func TestRATC14D3ZeroInfluenceProfileReplayNoDrift(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-d3", LifecycleActive,
		profileConfig(
			map[string]any{"Identifier": "asrt-alpha-001", "Weight": "1"},
			map[string]any{"Identifier": "asrt-beta-002", "Weight": "1"},
			map[string]any{"Identifier": "asrt-gamma-003", "Weight": "1"},
			map[string]any{"Identifier": "fa-engram-001", "Weight": "1.0"},
		)))
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-d3-bare", LifecycleActive,
		map[string]any{"note": "Configuration"}))
	corpus := mc12Corpus()
	canonical := mc13Canonical()

	withProfile := mc13Evaluated(t, provider, "fa-perspective-c14-d3", corpus, canonical)
	withoutProfile := mc13Evaluated(t, provider, "fa-perspective-c14-d3-bare", corpus, canonical)
	if !withProfile.ProfileApplied {
		t.Fatalf("zero-influence profile not disclosed: %+v", withProfile.ReplayPin())
	}
	if fmt.Sprint(mc13Order(withProfile)) != fmt.Sprint(mc13Order(withoutProfile)) {
		t.Fatalf("zero-influence profile drifted the ordering: %v vs %v",
			mc13Order(withProfile), mc13Order(withoutProfile))
	}

	replayed := mc13Evaluated(t, provider, "fa-perspective-c14-d3", corpus, canonical)
	if withProfile.Digest != replayed.Digest || withProfile.ReplayPin() != replayed.ReplayPin() {
		t.Fatalf("zero-influence profile replay diverged: %q vs %q", withProfile.Digest, replayed.Digest)
	}
}

// TestRATC14D4HistoricalReplayFromPersistedEstate — Dark D4: historical
// Perspective replay — the historical outcome is reproduced. Over a captured
// storage root, a genuinely fresh provider open re-derives the full
// RS-3 → RS-4 → evaluation chain from the persisted record alone, with all
// three stage digests identical (AC-C1-4-1..3 over the historical path;
// RAT-C1-4-D4).
func TestRATC14D4HistoricalReplayFromPersistedEstate(t *testing.T) {
	root := t.TempDir() // captured explicitly — a repeat t.TempDir() call returns the same dir
	provider := openProviderAt(t, root)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-d4", LifecycleActive,
		mergeConfig(
			selectionConfig(map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"}),
			profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.8"}),
			lensChainConfig(map[string]any{"lens": "governance-lens", "version": "v1"}),
		)))

	exec1, ws1, ev1 := mc14Chain(t, provider, "fa-perspective-c14-d4")
	exec2, ws2, ev2 := mc14Chain(t, openProviderAt(t, root), "fa-perspective-c14-d4")

	if exec1.Digest != exec2.Digest || ws1.Digest != ws2.Digest || ev1.Digest != ev2.Digest {
		t.Fatalf("historical replay diverged across the three stages: %q/%q/%q vs %q/%q/%q",
			exec1.Digest, ws1.Digest, ev1.Digest, exec2.Digest, ws2.Digest, ev2.Digest)
	}
	if exec1.ReplayPin() != exec2.ReplayPin() || ws1.ReplayPin() != ws2.ReplayPin() ||
		ev1.ReplayPin() != ev2.ReplayPin() {
		t.Fatalf("historical replay lost a replay pin: %+v / %+v / %+v",
			exec1.ReplayPin(), ws1.ReplayPin(), ev1.ReplayPin())
	}
}

// TestRATC14F1ReplayFabricationRefused — Failure F1: replay fabrication —
// refused. A missing perspective is a typed degradation (nothing is
// substituted), a working set cannot be evaluated against a different
// executed perspective, and a fabricated execution lineage on the working
// set is refused typed (AC-C1-4-7; RAT-C1-4-F1).
func TestRATC14F1ReplayFabricationRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-f1-a", LifecycleActive,
		selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"})))
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-f1-b", LifecycleActive,
		map[string]any{"note": "Configuration"}))
	before := enumerateCount(t, provider)

	_, err := Load(provider, "fa-perspective-absent")
	wantET2(t, err, "missing perspective load")

	execA := mc12Executed(t, provider, "fa-perspective-c14-f1-a")
	wsA := mc12Formed(t, execA, mc12Corpus())
	execB := mc12Executed(t, provider, "fa-perspective-c14-f1-b")
	_, err = EvaluateWorkingSet(wsA, execB, mc13Canonical())
	wantET1(t, err, "cross-perspective replay fabrication")

	fabricated := *wsA
	fabricated.PerspectiveExecutionDigest = "fabricated-execution-digest"
	_, err = EvaluateWorkingSet(&fabricated, execA, mc13Canonical())
	wantET1(t, err, "fabricated working-set execution lineage")

	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("replay fabrication wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC14F2ReplayMutationRefused — Failure F2: replay mutation — refused.
// A mutated execution digest breaks the working-set lineage and is refused
// typed; locator-bearing corpus linkage never resolves and never enters the
// runtime (INV-8-20); the execution estate is untouched throughout
// (AC-C1-4-8; RAT-C1-4-F2).
func TestRATC14F2ReplayMutationRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-f2", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	before := enumerateCount(t, provider)

	exec := mc12Executed(t, provider, "fa-perspective-c14-f2")
	ws := mc12Formed(t, exec, mc12Corpus())

	mutated := *exec
	mutated.Digest = "mutated-execution-digest"
	_, err := EvaluateWorkingSet(ws, &mutated, mc13Canonical())
	wantET1(t, err, "mutated execution lineage")

	located := append(mc12Corpus(), gen.RecordReference{
		TargetClass: "FA-ASSERTION", Identifier: "asrt-located",
		Locator: &gen.RecordLocator{Scheme: "fs", Address: "estate/asrt-located"},
	})
	_, err = FormInitialWorkingSet(exec, invocation(), located)
	wantET1(t, err, "locator-bearing corpus replay (INV-8-20)")

	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("replay mutation wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC14F3ConfidenceRewriteRefused — Failure F3: confidence rewrite —
// refused. Locator-bearing canonical inputs are refused (INV-8-20),
// duplicated canonical bases are refused (one basis per item), inputs
// outside the admitted working set are refused (no unanchored evaluation),
// and a mutated canonical value is disclosed by divergence — the evaluation
// digest and canonical basis digest change, the rewrite is never absorbed
// (AC-C1-4-9; RAT-C1-4-F3).
func TestRATC14F3ConfidenceRewriteRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-f3", LifecycleActive,
		mergeConfig(
			selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"}),
			profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.9"}),
		)))
	before := enumerateCount(t, provider)

	exec := mc12Executed(t, provider, "fa-perspective-c14-f3")
	ws := mc12Formed(t, exec, mc12Corpus())
	canonical := mc14AdmittedCanonical(ws, mc13Canonical())

	located := append([]CanonicalConfidence{}, canonical...)
	located[0].Reference.Locator = &gen.RecordLocator{Scheme: "fs", Address: "estate/asrt-alpha-001"}
	_, err := EvaluateWorkingSet(ws, exec, located)
	wantET1(t, err, "locator-bearing canonical input (INV-8-20)")

	duplicated := append(append([]CanonicalConfidence{}, canonical...), canonical[0])
	_, err = EvaluateWorkingSet(ws, exec, duplicated)
	wantET1(t, err, "duplicated canonical basis")

	unanchored := append(append([]CanonicalConfidence{}, canonical...),
		CanonicalConfidence{
			Reference:  gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "asrt-outside"},
			Confidence: "0.5",
		})
	_, err = EvaluateWorkingSet(ws, exec, unanchored)
	wantET1(t, err, "canonical input outside the admitted working set")

	baseline, err := EvaluateWorkingSet(ws, exec, canonical)
	if err != nil {
		t.Fatalf("baseline evaluation: %v", err)
	}
	rewritten := append([]CanonicalConfidence{}, canonical...)
	rewritten[0].Confidence = "0.80"
	mutated, err := EvaluateWorkingSet(ws, exec, rewritten)
	if err != nil {
		t.Fatalf("rewritten evaluation: %v", err)
	}
	if mutated.Digest == baseline.Digest || mutated.CanonicalInputsDigest == baseline.CanonicalInputsDigest {
		t.Fatalf("canonical confidence rewrite was absorbed by the replay: %q vs %q",
			baseline.Digest, mutated.Digest)
	}

	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("confidence rewrite wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC14F4ReplayCreatesKnowledgeRefused — Failure F4: replay creates
// knowledge — refused. The full replay battery fabricates no records of any
// kind: no FA-ENGRAM and no FA-UNDERSTANDING-EVENT records exist after the
// battery, and the perspective estate is unchanged (replay is a condition,
// never a record; MC11-F4 carried forward) (AC-C1-4-7; RAT-C1-4-F4).
func TestRATC14F4ReplayCreatesKnowledgeRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-f4", LifecycleActive,
		mergeConfig(
			selectionConfig(map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"}),
			profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.9"}),
			lensChainConfig(map[string]any{"lens": "governance-lens", "version": "v1"}),
		)))
	before := enumerateCount(t, provider)

	execF4, wsF4, evF4 := mc14Chain(t, provider, "fa-perspective-c14-f4")
	execF4b, wsF4b, evF4b := mc14Chain(t, provider, "fa-perspective-c14-f4")
	if execF4.Digest != execF4b.Digest || wsF4.Digest != wsF4b.Digest || evF4.Digest != evF4b.Digest {
		t.Fatalf("replay battery diverged — the equivalence check itself is unsound")
	}

	for _, probe := range []struct{ class, label string }{
		{"FA-ENGRAM", "engram"},
		{"FA-UNDERSTANDING-EVENT", "understanding event"},
	} {
		refs, err := provider.Enumerate(probe.class)
		if err != nil {
			t.Fatalf("enumerate %s estate: %v", probe.class, err)
		}
		if len(refs) != 0 {
			t.Fatalf("replay battery fabricated %s records: %+v", probe.label, refs)
		}
	}
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("replay battery wrote to the perspective estate: %d -> %d records", before, after)
	}
}

// TestRATC14F5ReplayBypassesGovernanceRefused — Failure F5: replay bypasses
// governance — refused. A historical perspective retains its full recorded
// context for replay and audit but its execution remains governance-floored
// to the Active state (ADR-0121 D-9), and a PC-2 reserved directive in the
// Configuration is refused typed at the earliest boundary; the execution
// estate is untouched (AC-C1-4-10; RAT-C1-4-F5).
func TestRATC14F5ReplayBypassesGovernanceRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-f5", LifecycleSuperseded,
		lensChainConfig(map[string]any{"lens": "historical-lens", "version": "v0"})))
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-f5b", LifecycleActive,
		map[string]any{"note": "Configuration", "Visibility Expansion": "enabled"}))
	before := enumerateCount(t, provider)

	loaded, err := Load(provider, "fa-perspective-c14-f5")
	if err != nil {
		t.Fatalf("historical load: %v", err)
	}
	if loaded.Record.Lifecycle != LifecycleSuperseded {
		t.Fatalf("historical replay context not retained: %s", loaded.Record.Lifecycle)
	}
	_, err = Invoke(loaded, invocation())
	wantET1(t, err, "replay of a non-Active perspective (ADR-0121 D-9)")

	_, err = Load(provider, "fa-perspective-c14-f5b")
	wantET1(t, err, "visibility-expansion directive in the replayed configuration")

	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("governance-bypass attempt wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC14I1PerspectiveWorkingSetReplayChain — Integration I1:
// perspective → working set → replay. The full RS-3 → RS-4 chain is
// replayed end to end: the digests and the selection matrices are equal
// across runs and the execution lineage holds in both (AC-C1-4-1..2;
// RAT-C1-4-I1).
func TestRATC14I1PerspectiveWorkingSetReplayChain(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-i1", LifecycleActive,
		mergeConfig(
			selectionConfig(map[string]any{"Effect": SelectionExclude, "Identifier": "asrt-beta-002"}),
			profileConfig(map[string]any{"Identifier": "asrt-alpha-001", "Weight": "0.9"}),
		)))
	corpus := mc12Corpus()

	exec1 := mc12Executed(t, provider, "fa-perspective-c14-i1")
	ws1 := mc12Formed(t, exec1, corpus)
	exec2 := mc12Executed(t, provider, "fa-perspective-c14-i1")
	ws2 := mc12Formed(t, exec2, corpus)

	if exec1.Digest != exec2.Digest || ws1.Digest != ws2.Digest {
		t.Fatalf("chain replay diverged: %q/%q vs %q/%q", exec1.Digest, ws1.Digest, exec2.Digest, ws2.Digest)
	}
	if !reflect.DeepEqual(ws1.SelectionMatrix(), ws2.SelectionMatrix()) {
		t.Fatalf("chain replay changed the selection matrix")
	}
	for _, run := range []struct {
		label string
		exec  *Execution
		ws    *WorkingSet
	}{
		{"original", exec1, ws1}, {"replayed", exec2, ws2},
	} {
		if run.exec.Digest != run.ws.PerspectiveExecutionDigest {
			t.Fatalf("chain %s: execution lineage does not hold", run.label)
		}
	}
}

// TestRATC14I2PerspectiveConfidenceReplayChain — Integration I2:
// perspective → confidence → replay. The full RS-3 → RS-4 → evaluation
// chain is replayed end to end: the evaluation digest, its explanation
// matrix and the ws/ev lineage hold in both runs (AC-C1-4-1..3;
// RAT-C1-4-I2).
func TestRATC14I2PerspectiveConfidenceReplayChain(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-i2", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	corpus := mc12Corpus()
	canonical := mc13Canonical()

	exec1 := mc12Executed(t, provider, "fa-perspective-c14-i2")
	ws1 := mc12Formed(t, exec1, corpus)
	ev1, err := EvaluateWorkingSet(ws1, exec1, canonical)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	exec2 := mc12Executed(t, provider, "fa-perspective-c14-i2")
	ws2 := mc12Formed(t, exec2, corpus)
	ev2, err := EvaluateWorkingSet(ws2, exec2, canonical)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}

	if exec1.Digest != exec2.Digest || ws1.Digest != ws2.Digest || ev1.Digest != ev2.Digest {
		t.Fatalf("confidence chain replay diverged: %q/%q/%q vs %q/%q/%q",
			exec1.Digest, ws1.Digest, ev1.Digest, exec2.Digest, ws2.Digest, ev2.Digest)
	}
	if !reflect.DeepEqual(ev1.ExplanationMatrix(), ev2.ExplanationMatrix()) {
		t.Fatalf("confidence chain replay changed the explanation matrix")
	}
	for _, run := range []struct {
		label string
		exec  *Execution
		ws    *WorkingSet
		ev    *WeightedEvaluation
	}{
		{"original", exec1, ws1, ev1}, {"replayed", exec2, ws2, ev2},
	} {
		if run.ev.PerspectiveExecutionDigest != run.exec.Digest ||
			run.ev.WorkingSetDigest != run.ws.Digest {
			t.Fatalf("confidence chain %s: ws/ev lineage does not hold", run.label)
		}
	}
}

// TestRATC14I3AttributionReplayIdentity — Integration I3: perspective →
// attribution → replay. All three replay pins are structurally equal across
// an identical replay; attribution is part of the replay identity (a
// different requester yields a different execution digest); and the DP-ID-E
// floor refuses anonymous execution on every execution surface
// (AC-C1-4-4; RAT-C1-4-I3).
func TestRATC14I3AttributionReplayIdentity(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-i3", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	corpus := mc12Corpus()

	exec1, ws1, ev1 := mc14Chain(t, provider, "fa-perspective-c14-i3")
	exec2, ws2, ev2 := mc14Chain(t, provider, "fa-perspective-c14-i3")
	if exec1.ReplayPin() != exec2.ReplayPin() || ws1.ReplayPin() != ws2.ReplayPin() ||
		ev1.ReplayPin() != ev2.ReplayPin() {
		t.Fatalf("attribution replay pins diverged: %+v / %+v / %+v",
			exec1.ReplayPin(), ws1.ReplayPin(), ev1.ReplayPin())
	}

	// Attribution is replay identity: different attribution, different
	// execution — the digest cannot be replayed across requesters.
	loaded, err := Load(provider, "fa-perspective-c14-i3")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	alt := invocation()
	alt.RequestedBy = "other-requester"
	execAlt, err := Invoke(loaded, alt)
	if err != nil {
		t.Fatalf("invoke with alternate requester: %v", err)
	}
	if execAlt.Digest == exec1.Digest {
		t.Fatalf("execution digest ignored the requester attribution")
	}
	if execAlt.ReplayPin() == exec1.ReplayPin() {
		t.Fatalf("replay pin ignored the requester attribution")
	}

	// DP-ID-E: no anonymous execution on any execution surface.
	anon := invocation()
	anon.ExecutedBy = ""
	_, err = Invoke(loaded, anon)
	wantET1(t, err, "anonymous invocation (DP-ID-E)")
	_, err = FormInitialWorkingSet(exec1, anon, corpus)
	wantET1(t, err, "anonymous working-set formation (DP-ID-E)")
}

// TestRATC14I4EventProvenanceReplay — Integration I4: perspective → event
// provenance → replay. The executed perspective's lineage is carried onto an
// Understanding Event as the Driving Perspective and inside the replay
// metadata; after persistence and re-resolution, the perspective re-resolved
// from the event's persisted provenance re-invokes to the exact digest the
// event carries — the event provenance is a complete replay anchor
// (AC-C1-4-4..6; RAT-C1-4-I4).
func TestRATC14I4EventProvenanceReplay(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-i4", LifecycleActive,
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"})))
	loaded, err := Load(provider, "fa-perspective-c14-i4")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	exec, err := Invoke(loaded, invocation())
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}

	ref := loaded.Reference // consumed read-only; the event carries the typed reference
	e, err := understandingevent.NewEvent("fa-understanding-event-c14-i4")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	if e, err = understandingevent.WithAttribution(e, understandingevent.Attribution{
		RequestedBy: "requested-by",
		ExecutedBy:  "executed-by",
		ReviewedBy:  "reviewed-by",
		ApprovedBy:  "approved-by",
	}); err != nil {
		t.Fatalf("attribution: %v", err)
	}
	if e, err = understandingevent.WithUnderstandingProvider(e, map[string]any{"designation": "test-provider"}); err != nil {
		t.Fatalf("provider: %v", err)
	}
	if e, err = understandingevent.WithDeterminismProfile(e, map[string]any{"profile": "deterministic"}); err != nil {
		t.Fatalf("determinism: %v", err)
	}
	if e, err = understandingevent.WithReasoningGoal(e, map[string]any{"goal": exec.ReasoningGoal}); err != nil {
		t.Fatalf("reasoning goal: %v", err)
	}
	if e, err = understandingevent.WithUnderstandingStrategy(e, map[string]any{"strategy": "perspective-execution"}); err != nil {
		t.Fatalf("strategy: %v", err)
	}
	if e, err = understandingevent.WithProvenance(e, map[string]any{"regime": "ECOS-F:15 WS-C M-C1-4"}); err != nil {
		t.Fatalf("provenance: %v", err)
	}
	if e, err = understandingevent.WithInputStateReference(e, exec.KnowledgeState); err != nil {
		t.Fatalf("input state: %v", err)
	}
	if e, err = understandingevent.WithDrivingPerspective(e, &ref); err != nil {
		t.Fatalf("driving perspective: %v", err)
	}
	if e, err = understandingevent.WithReplayMetadataNonEmpty(e, map[string]any{
		"regime": "ECOS-F:15 WS-C M-C1-4",
		"perspective": map[string]any{
			"id": exec.PerspectiveID, "version": exec.PerspectiveVersion,
			"digest": exec.Digest,
		},
	}); err != nil {
		t.Fatalf("replay metadata: %v", err)
	}
	if err := understandingevent.ValidateConstruction(e); err != nil {
		t.Fatalf("event carrying executed perspective lineage fails construction validation: %v", err)
	}
	data, err := understandingevent.RenderEnvelope(e, testRevision)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if _, err := provider.Persist(data); err != nil {
		t.Fatalf("persist event: %v", err)
	}
	persisted, err := understandingevent.Resolve(provider, "fa-understanding-event-c14-i4")
	if err != nil {
		t.Fatalf("resolve event: %v", err)
	}
	if persisted.DrivingPerspective == nil ||
		persisted.DrivingPerspective.TargetClass != ClassPerspective ||
		persisted.DrivingPerspective.Identifier != exec.PerspectiveID {
		t.Fatalf("perspective lineage did not reach the Understanding Event: %+v", persisted.DrivingPerspective)
	}

	// Replay from the persisted event provenance alone: the driving
	// perspective re-resolves and re-invokes to the exact digest the event
	// carries in its replay metadata.
	reResolved, err := Resolve(provider, persisted.DrivingPerspective)
	if err != nil {
		t.Fatalf("re-resolve driving perspective: %v", err)
	}
	execReplay, err := Invoke(reResolved, invocation())
	if err != nil {
		t.Fatalf("re-invoke driving perspective: %v", err)
	}
	carried, ok := persisted.ReplayMetadata["perspective"].(map[string]any)
	if !ok {
		t.Fatalf("event replay metadata lost the perspective carriage: %+v", persisted.ReplayMetadata)
	}
	if execReplay.Digest != exec.Digest || fmt.Sprint(carried["digest"]) != exec.Digest {
		t.Fatalf("event provenance is not a complete replay anchor: %q vs %q vs %q",
			execReplay.Digest, exec.Digest, fmt.Sprint(carried["digest"]))
	}
}

// TestRATC14I5LensChainConsumptionReplay — Integration I5: perspective →
// future lens consumption → replay. A declared ordered two-step lens chain
// is carried faithfully through the replay (positions 1 and 2 preserved),
// leaks nothing into the working-set or evaluation outcomes (the evaluation
// equals the identical chain-free perspective), and executes no lens — the
// runtime carries the declared chain as future consumption carriage only;
// no lens execution surface exists and no records are fabricated (AC-C1-4-1
// and the ADDENDUM-06 §2 no-new-runtime-stages scope; RAT-C1-4-I5).
func TestRATC14I5LensChainConsumptionReplay(t *testing.T) {
	provider := openProvider(t)
	chain := mergeConfig(
		selectionConfig(map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"}),
		profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"}),
		lensChainConfig(
			map[string]any{"lens": "governance-lens", "version": "v1"},
			map[string]any{"lens": "historical-lens", "version": "v2"},
		))
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-i5-chain", LifecycleActive, chain))
	craftPerspective(t, provider, basePerspective("fa-perspective-c14-i5-bare", LifecycleActive,
		mergeConfig(
			selectionConfig(map[string]any{"Effect": SelectionPrioritise, "Identifier": "fa-engram-001"}),
			profileConfig(map[string]any{"Identifier": "asrt-beta-002", "Weight": "0.9"}),
		)))
	before := enumerateCount(t, provider)

	exec1, ws1, ev1 := mc14Chain(t, provider, "fa-perspective-c14-i5-chain")
	exec2, ws2, ev2 := mc14Chain(t, provider, "fa-perspective-c14-i5-chain")

	if !reflect.DeepEqual(exec1.LensChain, exec2.LensChain) {
		t.Fatalf("lens chain replay diverged: %+v vs %+v", exec1.LensChain, exec2.LensChain)
	}
	if len(exec1.LensChain) != 2 {
		t.Fatalf("declared two-step chain not carried: %+v", exec1.LensChain)
	}
	want := []LensStep{
		{Lens: "governance-lens", Version: "v1", Position: 0},
		{Lens: "historical-lens", Version: "v2", Position: 1},
	}
	for i, step := range want {
		if exec1.LensChain[i] != step {
			t.Fatalf("lens chain position %d not preserved: %+v", i, exec1.LensChain[i])
		}
	}
	if exec1.Digest != exec2.Digest || ws1.Digest != ws2.Digest || ev1.Digest != ev2.Digest {
		t.Fatalf("lens-chain consumption replay diverged across the chain stages")
	}

	// The declared lens carriage leaks nothing into selection or evaluation:
	// the chain-free perspective produces the identical items, ordering and
	// explanation matrices.
	execBare, wsBare, evBare := mc14Chain(t, provider, "fa-perspective-c14-i5-bare")
	if !reflect.DeepEqual(ws1.Items, wsBare.Items) {
		t.Fatalf("lens carriage leaked into the working-set items")
	}
	if !reflect.DeepEqual(ev1.Items, evBare.Items) {
		t.Fatalf("lens carriage leaked into the evaluation items")
	}
	if !reflect.DeepEqual(ev1.ExplanationMatrix(), evBare.ExplanationMatrix()) {
		t.Fatalf("lens carriage leaked into the confidence explanation matrix")
	}
	if execBare.LensChain == nil || len(execBare.LensChain) != 0 {
		t.Fatalf("chain-free posture must carry an explicit empty chain, got %+v", execBare.LensChain)
	}

	// No lens execution occurred: the estate is untouched and nothing was
	// fabricated into the engram or understanding-event estates.
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("lens-chain carriage wrote to the perspective estate: %d -> %d records", before, after)
	}
	for _, probe := range []struct{ class, label string }{
		{"FA-ENGRAM", "engram"},
		{"FA-UNDERSTANDING-EVENT", "understanding event"},
	} {
		refs, err := provider.Enumerate(probe.class)
		if err != nil {
			t.Fatalf("enumerate %s estate: %v", probe.class, err)
		}
		if len(refs) != 0 {
			t.Fatalf("lens-chain carriage fabricated %s records: %+v", probe.label, refs)
		}
	}
}
