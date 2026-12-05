// Tests for Lens Chain Execution & Initial Interpretive Synthesis (ECOS-F:15
// WS-C-2; AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-09, realizing the
// DG-10 runtime stages RS-5 and RS-6 over the WS-C-1 Perspective estate).
//
// Posture (mirroring the WS-C-1 precedent): stdlib testing only; the
// generated layer-1 validator and the provider admission pipeline remain the
// only conformance authorities (ADR-0140 D-5); failures are asserted as
// typed ET-1/ET-2 outcomes, never as untyped errors; the runtime performs no
// store writes — every refusal test additionally asserts the execution
// estate is untouched.
//
// ADDENDUM-09 §8–§11 mandates test AREAS (Golden, Dark, Failure,
// Integration), not test identifiers; the RAT-C2 identifiers below are
// minted by the executor and mapped to the mandated areas in the WS-C-2
// execution verification report.
//
// This file carries the helpers and the Golden suite:
//
//	G1 Interpretive Eligibility Set formation
//	G2 Lens A vs Lens B behavioural divergence
//	G3 Serial flow
//	G4 Parallel flow
//	G5 Partitioned flow (the Federated flow type, value-carried)
//	G6 Engram Rehydration flow
//	G7 Hybrid flow
//	G8 Conflict resolution (six ratified modes)
//	G9 Governance threshold constraints
package lens

import (
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"gopkg.in/yaml.v3"
)

// testRevision is the register revision the test estate pins (revision 18
// standing rule — no new contract classes).
const testRevision = 18

// openProvider opens a filesystem provider over fresh storage.
func openProvider(t *testing.T) store.Store {
	t.Helper()
	provider, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return provider
}

// ---------------------------------------------------------------------------
// Perspective estate helpers (local mirrors — the perspective test helpers
// live in package perspective's test files and are not importable).
// ---------------------------------------------------------------------------

// perspectiveEnvelope is the canonical record envelope for FA-PERSPECTIVE.
type perspectiveEnvelope struct {
	Revision int             `yaml:"revision"`
	Type     string          `yaml:"type"`
	Object   gen.Perspective `yaml:"object"`
}

// craftPerspective persists a perspective document through the provider's
// validated admission path.
func craftPerspective(t *testing.T, provider store.Store, p gen.Perspective) {
	t.Helper()
	data, err := yaml.Marshal(perspectiveEnvelope{Revision: testRevision, Type: "FA-PERSPECTIVE", Object: p})
	if err != nil {
		t.Fatalf("render perspective envelope: %v", err)
	}
	if _, err := provider.Persist(data); err != nil {
		t.Fatalf("persist perspective %s: %v", p.Id, err)
	}
}

// basePerspective returns a contract-shaped perspective with the given id
// and configuration.
func basePerspective(id string, cfg map[string]any) gen.Perspective {
	return gen.Perspective{
		Id:              id,
		Version:         "v1",
		Purpose:         "WS-C-2 lens execution test perspective " + id,
		Configuration:   cfg,
		GovernanceRules: map[string]any{"note": "Governance Rules"},
		Scope:           map[string]any{"note": "Scope"},
		Lifecycle:       "Active",
		Lineage:         map[string]any{},
		Metadata:        map[string]any{},
	}
}

// lensChainConfig returns a perspective configuration carrying the declared
// ordered lens chain (element keys mirror the certified LensEntry carriage:
// lens / version).
func lensChainConfig(steps ...map[string]any) map[string]any {
	cfg := map[string]any{"note": "Configuration"}
	stepsAny := make([]any, len(steps))
	for i, s := range steps {
		stepsAny[i] = s
	}
	cfg["Lens Chain"] = stepsAny
	return cfg
}

// invocation returns a complete invocation (full DP-ID-E requester/executor
// attribution, provider provenance, knowledge-state pin).
func invocation() perspective.Invocation {
	return perspective.Invocation{
		RequestedBy:    "requested-by",
		ExecutedBy:     "executed-by",
		Provider:       "test-provider",
		KnowledgeState: "register-baseline-18",
		ReasoningGoal:  "realise lens chain execution",
	}
}

// invokePerspective loads and invokes a persisted perspective (RS-3).
func invokePerspective(t *testing.T, provider store.Store, id string) *perspective.Execution {
	t.Helper()
	loaded, err := perspective.Load(provider, id)
	if err != nil {
		t.Fatalf("load perspective %s: %v", id, err)
	}
	exec, err := perspective.Invoke(loaded, invocation())
	if err != nil {
		t.Fatalf("invoke perspective %s: %v", id, err)
	}
	return exec
}

// formWS forms the RS-4 Initial Working Set over the test corpus.
func formWS(t *testing.T, exec *perspective.Execution) *perspective.WorkingSet {
	t.Helper()
	ws, err := perspective.FormInitialWorkingSet(exec, invocation(), testCorpus())
	if err != nil {
		t.Fatalf("form initial working set: %v", err)
	}
	return ws
}

// evaluatedWS runs the M-C1-3 weighted evaluation over the working set.
func evaluatedWS(t *testing.T, ws *perspective.WorkingSet, exec *perspective.Execution) *perspective.WeightedEvaluation {
	t.Helper()
	ev, err := perspective.EvaluateWorkingSet(ws, exec, admittedCanonical(ws, testCanonical()))
	if err != nil {
		t.Fatalf("evaluate working set: %v", err)
	}
	return ev
}

// ---------------------------------------------------------------------------
// Lens estate helpers.
// ---------------------------------------------------------------------------

// lensEnvelope is the canonical record envelope for FA-LENS.
type lensEnvelope struct {
	Revision int      `yaml:"revision"`
	Type     string   `yaml:"type"`
	Object   gen.Lens `yaml:"object"`
}

// craftLens persists a lens document through the provider's validated
// admission path.
func craftLens(t *testing.T, provider store.Store, l gen.Lens) {
	t.Helper()
	data, err := yaml.Marshal(lensEnvelope{Revision: testRevision, Type: ClassLens, Object: l})
	if err != nil {
		t.Fatalf("render lens envelope: %v", err)
	}
	if _, err := provider.Persist(data); err != nil {
		t.Fatalf("persist lens %s: %v", l.Id, err)
	}
}

// baseLens returns a contract-shaped FA-LENS record: identity, version as
// part of identification in use, non-empty purpose, non-empty Configuration
// / Governance Rules / Scope mappings, lifecycle Active, empty lineage and
// metadata (contract: mapping; may be empty).
func baseLens(id string, cfg map[string]any) gen.Lens {
	return gen.Lens{
		Id:              id,
		Version:         "v1",
		Purpose:         "WS-C-2 lens chain test lens " + id,
		Configuration:   cfg,
		GovernanceRules: map[string]any{"note": "Governance Rules"},
		Scope:           map[string]any{"note": "Scope"},
		Lifecycle:       LifecycleActive,
		Lineage:         map[string]any{},
		Metadata:        map[string]any{},
	}
}

// carriageConfig returns a lens Configuration carrying the REQUIRED
// composition mode and unpacking posture, plus any declared adjustment
// rules.
func carriageConfig(composition, unpacking string, rules ...map[string]any) map[string]any {
	cfg := map[string]any{"note": "Configuration", "Composition Mode": composition, "Unpacking": unpacking}
	if len(rules) > 0 {
		rulesAny := make([]any, len(rules))
		for i, r := range rules {
			rulesAny[i] = r
		}
		cfg["Adjustments"] = rulesAny
	}
	return cfg
}

// ruleClass returns one adjustment rule selecting by target class.
func ruleClass(dimension, class, posture string) map[string]any {
	return map[string]any{"Dimension": dimension, "Class": class, "Posture": posture}
}

// ruleID returns one adjustment rule selecting by identifier.
func ruleID(dimension, identifier, posture string) map[string]any {
	return map[string]any{"Dimension": dimension, "Identifier": identifier, "Posture": posture}
}

// ruleIDMode returns one adjustment rule selecting by identifier with a
// declared field-level resolution mode.
func ruleIDMode(dimension, identifier, posture, mode string) map[string]any {
	return map[string]any{"Dimension": dimension, "Identifier": identifier, "Posture": posture, "Resolution Mode": mode}
}

// enumerateLensCount reports the number of persisted FA-LENS records.
func enumerateLensCount(t *testing.T, provider store.Store) int {
	t.Helper()
	refs, err := provider.Enumerate(ClassLens)
	if err != nil {
		t.Fatalf("enumerate lenses: %v", err)
	}
	return len(refs)
}

// lensRequest returns a lens chain execution request with the declared flow
// type and any governance threshold constraints.
func lensRequest(flow string, constraints ...ConfidenceConstraint) Request {
	req := Request{Invocation: invocation(), FlowType: flow}
	req.ConfidenceConstraints = constraints
	return req
}

// lensRequestSegments returns a Hybrid flow request with declared segments.
func lensRequestSegments(segments ...ChainSegment) Request {
	req := Request{Invocation: invocation(), FlowType: "Hybrid"}
	req.Segments = segments
	return req
}

// wantET1 asserts a typed ET-1 structural refusal.
func wantET1(t *testing.T, err error, context string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected typed refusal, got success", context)
	}
	if !store.IsET1(err) {
		t.Fatalf("%s: expected ET-1 structural refusal, got: %v", context, err)
	}
}

// ---------------------------------------------------------------------------
// Shared estate: the WS-C-1 corpus, canonical inputs and the full
// perspective chain (RS-3 → RS-4 → evaluation), consumed exactly as
// produced by the perspective runtime.
// ---------------------------------------------------------------------------

// testCorpus is the WS-C-1 test corpus: three assertions and one engram —
// every item lens-admissible (RS-6 admission set).
func testCorpus() []gen.RecordReference {
	return []gen.RecordReference{
		{TargetClass: "FA-ASSERTION", Identifier: "asrt-alpha-001"},
		{TargetClass: "FA-ASSERTION", Identifier: "asrt-beta-002"},
		{TargetClass: "FA-ASSERTION", Identifier: "asrt-gamma-003"},
		{TargetClass: "FA-ENGRAM", Identifier: "fa-engram-001"},
	}
}

// testCanonical is the declared canonical confidence basis of the corpus.
func testCanonical() []perspective.CanonicalConfidence {
	corpus := testCorpus()
	return []perspective.CanonicalConfidence{
		{Reference: corpus[0], Confidence: "0.86"}, // asrt-alpha-001
		{Reference: corpus[1], Confidence: "0.75"}, // asrt-beta-002
		{Reference: corpus[2], Confidence: "0.91"}, // asrt-gamma-003
		{Reference: corpus[3], Confidence: "0.98"}, // fa-engram-001
	}
}

// testKey renders a reference as the pairing key (class/identifier).
func testKey(ref gen.RecordReference) string {
	return ref.TargetClass + "/" + ref.Identifier
}

// admittedCanonical filters the canonical basis to the working set's
// admitted items.
func admittedCanonical(ws *perspective.WorkingSet, canonical []perspective.CanonicalConfidence) []perspective.CanonicalConfidence {
	admitted := make(map[string]bool, len(ws.Items))
	for _, item := range ws.Items {
		admitted[testKey(item.Reference)] = true
	}
	inputs := make([]perspective.CanonicalConfidence, 0, len(ws.Items))
	for _, in := range canonical {
		if admitted[testKey(in.Reference)] {
			inputs = append(inputs, in)
		}
	}
	return inputs
}

// chainOf runs the full perspective chain for one perspective: RS-3
// execution, RS-4 working set, M-C1-3 weighted evaluation.
func chainOf(t *testing.T, provider store.Store, id string) (*perspective.Execution, *perspective.WorkingSet, *perspective.WeightedEvaluation) {
	t.Helper()
	exec := invokePerspective(t, provider, id)
	ws := formWS(t, exec)
	ev := evaluatedWS(t, ws, exec)
	return exec, ws, ev
}

// executeLens runs a lens chain execution over the perspective estate and
// fails the test on any typed refusal.
func executeLens(t *testing.T, provider store.Store, req Request, ws *perspective.WorkingSet, exec *perspective.Execution, ev *perspective.WeightedEvaluation) *LensExecution {
	t.Helper()
	le, err := Execute(provider, req, ws, exec, ev)
	if err != nil {
		t.Fatalf("lens chain execution: %v", err)
	}
	return le
}

// synthesiseLens closes an executed chain with its interpretive synthesis
// and fails the test on any typed refusal.
func synthesiseLens(t *testing.T, le *LensExecution, ev *perspective.WeightedEvaluation) *Synthesis {
	t.Helper()
	s, err := Synthesise(le, ev)
	if err != nil {
		t.Fatalf("interpretive synthesis: %v", err)
	}
	return s
}

// assertNoEstateWrites asserts the runtime wrote nothing to the store: the
// lens record count is unchanged and no Engram, Understanding Event or
// Assertion record exists.
func assertNoEstateWrites(t *testing.T, provider store.Store, lensCount int) {
	t.Helper()
	if after := enumerateLensCount(t, provider); after != lensCount {
		t.Fatalf("runtime wrote to the execution estate: %d -> %d lens records", lensCount, after)
	}
	for _, class := range []string{"FA-ENGRAM", "FA-UNDERSTANDING-EVENT", "FA-ASSERTION"} {
		refs, err := provider.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s: %v", class, err)
		}
		if len(refs) != 0 {
			t.Fatalf("runtime created records in class %s: %d", class, len(refs))
		}
	}
}

// findEntry returns the eligibility entry for the given identifier.
func findEntry(t *testing.T, le *LensExecution, identifier string) IESEntry {
	t.Helper()
	for _, e := range le.Entries {
		if e.Target.Identifier == identifier {
			return e
		}
	}
	t.Fatalf("entry %s not found in executed eligibility estate", identifier)
	return IESEntry{}
}

// ---------------------------------------------------------------------------
// Golden suite.
// ---------------------------------------------------------------------------

// TestRATC2G1InterpretiveEligibilitySetFormation — Golden G1 (ADDENDUM-09
// §8): the Interpretive Eligibility Set forms from the RS-4 Initial Working
// Set exactly as produced by WS-C-1: every lens-admissible item carries the
// six-dimension aggregate attribution state at its declared initial postures,
// the unbound confidence posture, the working-set provenance, and the fixed
// determinism profile. A condition, never a record.
func TestRATC2G1InterpretiveEligibilitySetFormation(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-g1", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-g1",
		lensChainConfig(map[string]any{"lens": "lens-g1", "version": "v1"})))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-g1")
	ies, err := FormInterpretiveEligibilitySet(ws, exec, ev)
	if err != nil {
		t.Fatalf("interpretive eligibility formation: %v", err)
	}

	if len(ies.Entries) != len(ws.Items) {
		t.Fatalf("eligibility set not working-set aligned: %d entries vs %d items", len(ies.Entries), len(ws.Items))
	}
	for i, entry := range ies.Entries {
		if entry.Target.Identifier != ws.Items[i].Reference.Identifier {
			t.Fatalf("entry %d not in working-set order: %s vs %s", i, entry.Target.Identifier, ws.Items[i].Reference.Identifier)
		}
		if len(entry.Attribution) != len(dimensions) {
			t.Fatalf("entry %d carries an incomplete attribution state: %d of %d dimensions", i, len(entry.Attribution), len(dimensions))
		}
		for _, dim := range dimensions {
			if entry.Attribution[dim] != initialPosture(dim) {
				t.Fatalf("entry %s dimension %s not at its declared initial posture: %s", entry.Target.Identifier, dim, entry.Attribution[dim])
			}
		}
		if len(entry.Accretions) != 0 {
			t.Fatalf("entry %s carries accretions before execution: %d", entry.Target.Identifier, len(entry.Accretions))
		}
		if entry.ConfidenceBinding != iesConfidenceUnbound {
			t.Fatalf("entry %s confidence binding not the unbound posture: %s", entry.Target.Identifier, entry.ConfidenceBinding)
		}
		if entry.Provenance == "" {
			t.Fatalf("entry %s carries no working-set provenance", entry.Target.Identifier)
		}
	}
	if ies.ExplicitNone {
		t.Fatal("formed eligibility set carries the explicit-None posture over an executed perspective")
	}
	if ies.ExecutionState.DeterminismProfile != determinismProfile {
		t.Fatalf("determinism profile not the fixed posture: %s", ies.ExecutionState.DeterminismProfile)
	}
	if ies.Digest == "" {
		t.Fatal("formed eligibility set carries no digest")
	}
	if len(ies.AdmissionExplanations()) != len(ws.Items) {
		t.Fatalf("admission disclosure not working-set aligned: %d rows", len(ies.AdmissionExplanations()))
	}
}

// TestRATC2G2LensDivergenceOverSameCorpus — Golden G2 (ADDENDUM-09 §8):
// Lens A and Lens B produce distinct valid interpretive outcomes over the
// same corpus — the first observable lens-driven behavioural divergence
// (AC-C2-1, AC-C2-2), explainable, replayable and attributable.
func TestRATC2G2LensDivergenceOverSameCorpus(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-g2-elevate", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "fa-engram-001", PostureElevated))))
	craftLens(t, provider, baseLens("lens-g2-diminish", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "fa-engram-001", PostureDiminished))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-g2a",
		lensChainConfig(map[string]any{"lens": "lens-g2-elevate", "version": "v1"})))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-g2b",
		lensChainConfig(map[string]any{"lens": "lens-g2-diminish", "version": "v1"})))
	lensCount := enumerateLensCount(t, provider)

	for _, id := range []string{"fa-perspective-c2-g2a", "fa-perspective-c2-g2b"} {
		exec, ws, ev := chainOf(t, provider, id)
		le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)
		if le.Status != StatusCompleted {
			t.Fatalf("%s: execution not completed: %s", id, le.Status)
		}
		entry := findEntry(t, le, "fa-engram-001")
		want := PostureElevated
		if id == "fa-perspective-c2-g2b" {
			want = PostureDiminished
		}
		if entry.Attribution[DimRelevance] != want {
			t.Fatalf("%s: engram Relevance posture %s, want %s", id, entry.Attribution[DimRelevance], want)
		}
		if len(entry.Accretions) != 1 || entry.Accretions[0].Lens == "" {
			t.Fatalf("%s: divergence not attributable through the accretion register: %+v", id, entry.Accretions)
		}
		if le.Digest == "" {
			t.Fatalf("%s: execution carries no digest", id)
		}
	}
	assertNoEstateWrites(t, provider, lensCount)
}

// TestRATC2G3SerialFlowExecution — Golden G3 (ADDENDUM-09 §8): a serial
// lens chain executes in declared chain order with one stage record per
// position, each adjustment attributable to its stage.
func TestRATC2G3SerialFlowExecution(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-g3-a", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftLens(t, provider, baseLens("lens-g3-b", carriageConfig(CompositionAdditive, UnpackingPartial,
		ruleID(DimPriority, "asrt-beta-002", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-g3",
		lensChainConfig(
			map[string]any{"lens": "lens-g3-a", "version": "v1"},
			map[string]any{"lens": "lens-g3-b", "version": "v1"},
		)))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-g3")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)

	if le.Status != StatusCompleted || le.FlowType != "Serial" {
		t.Fatalf("serial execution posture: status %s flow %s", le.Status, le.FlowType)
	}
	if len(le.Stages) != 2 {
		t.Fatalf("serial execution stage register: %d records, want 2", len(le.Stages))
	}
	for i, stage := range le.Stages {
		if stage.Position != i || stage.Stage != i+1 {
			t.Fatalf("stage %d out of order: position %d stage %d", i, stage.Position, stage.Stage)
		}
		if stage.FlowType != "Serial" || stage.Partition != 0 {
			t.Fatalf("stage %d rode flow %s partition %d", i, stage.FlowType, stage.Partition)
		}
		if stage.AdjustmentsApplied != 1 {
			t.Fatalf("stage %d applied %d adjustments, want 1", i, stage.AdjustmentsApplied)
		}
	}
	if got := findEntry(t, le, "asrt-alpha-001").Attribution[DimRelevance]; got != PostureElevated {
		t.Fatalf("alpha Relevance %s, want Elevated", got)
	}
	if got := findEntry(t, le, "asrt-beta-002").Attribution[DimPriority]; got != PostureElevated {
		t.Fatalf("beta Priority %s, want Elevated", got)
	}
	s := synthesiseLens(t, le, ev)
	if len(s.Rows) != len(le.Entries) {
		t.Fatalf("synthesis rows %d, want %d", len(s.Rows), len(le.Entries))
	}
}

// TestRATC2G4ParallelFlowExecution — Golden G4 (ADDENDUM-09 §8): a parallel
// lens chain computes its stage plans concurrently and reconciles
// deterministically — snapshot semantics: the outcome is exact, repeatable
// and carries the declared flow on every stage record.
func TestRATC2G4ParallelFlowExecution(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-g4-a", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftLens(t, provider, baseLens("lens-g4-b", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimPriority, "asrt-beta-002", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-g4",
		lensChainConfig(
			map[string]any{"lens": "lens-g4-a", "version": "v1"},
			map[string]any{"lens": "lens-g4-b", "version": "v1"},
		)))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-g4")
	first := executeLens(t, provider, lensRequest("Parallel"), ws, exec, ev)
	second := executeLens(t, provider, lensRequest("Parallel"), ws, exec, ev)

	if first.Status != StatusCompleted || first.FlowType != "Parallel" {
		t.Fatalf("parallel execution posture: status %s flow %s", first.Status, first.FlowType)
	}
	if first.Digest != second.Digest {
		t.Fatalf("parallel execution not deterministic under concurrent planning: %q vs %q", first.Digest, second.Digest)
	}
	if len(first.Stages) != 2 {
		t.Fatalf("parallel execution stage register: %d records, want 2", len(first.Stages))
	}
	for _, stage := range first.Stages {
		if stage.FlowType != "Parallel" {
			t.Fatalf("stage %d rode flow %s, want Parallel", stage.Stage, stage.FlowType)
		}
	}
	if got := findEntry(t, first, "asrt-alpha-001").Attribution[DimRelevance]; got != PostureElevated {
		t.Fatalf("alpha Relevance %s, want Elevated", got)
	}
	if got := findEntry(t, first, "asrt-beta-002").Attribution[DimPriority]; got != PostureElevated {
		t.Fatalf("beta Priority %s, want Elevated", got)
	}
}

// TestRATC2G5PartitionedFlowExecution — Golden G5 (ADDENDUM-09 §8, the
// Federated flow type, value-carried): the chain executes per class
// partition — one stage record per partition, the lens resolved once per
// stage and reused, the eligibility set never reordered.
func TestRATC2G5PartitionedFlowExecution(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-g5", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleClass(DimRelevance, "FA-ASSERTION", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-g5",
		lensChainConfig(map[string]any{"lens": "lens-g5", "version": "v1"})))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-g5")
	le := executeLens(t, provider, lensRequest("Federated"), ws, exec, ev)

	if le.Status != StatusCompleted || le.FlowType != "Federated" {
		t.Fatalf("partitioned execution posture: status %s flow %s", le.Status, le.FlowType)
	}
	// Two target classes in the corpus (FA-ASSERTION, FA-ENGRAM): one stage
	// record per partition.
	if len(le.Stages) != 2 {
		t.Fatalf("partitioned execution stage register: %d records, want 2", len(le.Stages))
	}
	seen := map[int]StageRecord{}
	for _, stage := range le.Stages {
		if stage.FlowType != "Federated" || stage.Partition == 0 {
			t.Fatalf("stage %d rode flow %s partition %d", stage.Stage, stage.FlowType, stage.Partition)
		}
		if _, dup := seen[stage.Partition]; dup {
			t.Fatalf("partition %d recorded twice", stage.Partition)
		}
		seen[stage.Partition] = stage
		if stage.Lens != "lens-g5" {
			t.Fatalf("partition stage carries lens %s, want lens-g5", stage.Lens)
		}
	}
	// Partition 1 is the assertion class (first appearance in working-set
	// order): three adjustments. Partition 2 is the engram class: the rule's
	// class selector does not match it, so nothing is applied there.
	if got := seen[1].AdjustmentsApplied; got != 3 {
		t.Fatalf("partition 1 adjustments: %d, want 3", got)
	}
	if got := seen[2].AdjustmentsApplied; got != 0 {
		t.Fatalf("partition 2 adjustments: %d, want 0", got)
	}
	// The eligibility set never reorders: assertion entries elevated, the
	// engram entry (outside the class partition the rule selects) untouched.
	for i, entry := range le.Entries {
		want := PostureUnchanged
		if entry.Target.TargetClass == "FA-ASSERTION" {
			want = PostureElevated
		}
		if entry.Attribution[DimRelevance] != want {
			t.Fatalf("entry %d (%s) Relevance %s, want %s", i, entry.Target.Identifier, entry.Attribution[DimRelevance], want)
		}
		if entry.Target.Identifier != ws.Items[i].Reference.Identifier {
			t.Fatalf("entry %d not in working-set order after partitioned execution", i)
		}
	}
}

// TestRATC2G6RehydrationFlowExecution — Golden G6 (ADDENDUM-09 §8): the
// Engram Rehydration flow consumes the rehydrated substrate eligibility set
// as an executed prior estate — substrate postures carried, substrate-set
// postures disclosed in the interpretation matrix, lens execution accretes
// over the substrate.
func TestRATC2G6RehydrationFlowExecution(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-g6", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimPriority, "asrt-alpha-001", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-g6",
		lensChainConfig(map[string]any{"lens": "lens-g6", "version": "v1"})))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-g6")
	formed, err := FormInterpretiveEligibilitySet(ws, exec, ev)
	if err != nil {
		t.Fatalf("substrate formation: %v", err)
	}
	// The substrate is a prior executed estate: one posture already accreted
	// on the engram entry (consumed structurally — authenticity is provider
	// / WS-D territory, disclosed).
	formed.Entries[3].Attribution[DimRelevance] = PostureElevated

	req := lensRequest("Engram Rehydration")
	req.Rehydrated = formed
	le, err := Execute(provider, req, ws, exec, ev)
	if err != nil {
		t.Fatalf("rehydration execution: %v", err)
	}

	if le.Status != StatusCompleted || le.FlowType != "Engram Rehydration" {
		t.Fatalf("rehydration execution posture: status %s flow %s", le.Status, le.FlowType)
	}
	if len(le.Stages) != 1 || le.Stages[0].FlowType != "Engram Rehydration" {
		t.Fatalf("rehydration stage register: %+v", le.Stages)
	}
	if got := findEntry(t, le, "fa-engram-001").Attribution[DimRelevance]; got != PostureElevated {
		t.Fatalf("substrate posture not carried: engram Relevance %s, want Elevated", got)
	}
	if got := findEntry(t, le, "asrt-alpha-001").Attribution[DimPriority]; got != PostureElevated {
		t.Fatalf("lens adjustment over the substrate not applied: alpha Priority %s, want Elevated", got)
	}
	s := synthesiseLens(t, le, ev)
	found := false
	for _, row := range s.InterpretationMatrix() {
		if row.Target.Identifier == "fa-engram-001" && row.Dimension == DimRelevance {
			found = true
			if row.DecidedBy != "rehydrated substrate" {
				t.Fatalf("substrate-set posture not disclosed as substrate-decided: %q", row.DecidedBy)
			}
		}
	}
	if !found {
		t.Fatal("engram Relevance interpretation row missing")
	}
}

// TestRATC2G7HybridFlowExecution — Golden G7 (ADDENDUM-09 §8): a hybrid
// chain executes through its declared segments — each stage rides its
// segment's flow, segments cover the chain contiguously, no stage is
// skipped or duplicated.
func TestRATC2G7HybridFlowExecution(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-g7-a", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftLens(t, provider, baseLens("lens-g7-b", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimPriority, "asrt-beta-002", PostureElevated))))
	craftLens(t, provider, baseLens("lens-g7-c", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimNarrativeImportance, "asrt-gamma-003", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-g7",
		lensChainConfig(
			map[string]any{"lens": "lens-g7-a", "version": "v1"},
			map[string]any{"lens": "lens-g7-b", "version": "v1"},
			map[string]any{"lens": "lens-g7-c", "version": "v1"},
		)))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-g7")
	req := lensRequestSegments(
		ChainSegment{Positions: []int{0, 1}, FlowType: "Serial"},
		ChainSegment{Positions: []int{2}, FlowType: "Direct"},
	)
	le := executeLens(t, provider, req, ws, exec, ev)

	if le.Status != StatusCompleted || le.FlowType != "Hybrid" {
		t.Fatalf("hybrid execution posture: status %s flow %s", le.Status, le.FlowType)
	}
	if len(le.Stages) != 3 {
		t.Fatalf("hybrid stage register: %d records, want 3", len(le.Stages))
	}
	wantFlow := map[int]string{1: "Serial", 2: "Serial", 3: "Direct"}
	for _, stage := range le.Stages {
		if stage.FlowType != wantFlow[stage.Stage] {
			t.Fatalf("stage %d rode flow %s, want %s", stage.Stage, stage.FlowType, wantFlow[stage.Stage])
		}
	}
	if got := findEntry(t, le, "asrt-gamma-003").Attribution[DimNarrativeImportance]; got != PostureElevated {
		t.Fatalf("gamma Narrative Importance %s, want Elevated (Direct segment not executed)", got)
	}
}

// TestRATC2G8ConflictResolutionModes — Golden G8 (ADDENDUM-09 §8): the six
// ratified resolution modes (ADR-0123 D5) surface as declared — Override,
// Merge, Preserve at field/composition level; Escalate and Abort as
// governance values of a Protected lens; Least Privilege as the unconditional
// governance-scope mode of threshold constraints.
func TestRATC2G8ConflictResolutionModes(t *testing.T) {
	firstLens := func(protected string) gen.Lens {
		if protected != "" {
			return genLensProtected("lens-g8-first", protected)
		}
		return baseLens("lens-g8-first", carriageConfig(CompositionAdditive, UnpackingFull,
			ruleID(DimRelevance, "asrt-alpha-001", PostureElevated)))
	}
	setup := func(t *testing.T, first, second gen.Lens) store.Store {
		provider := openProvider(t)
		craftLens(t, provider, first)
		craftLens(t, provider, second)
		craftPerspective(t, provider, basePerspective("fa-perspective-c2-g8",
			lensChainConfig(
				map[string]any{"lens": "lens-g8-first", "version": "v1"},
				map[string]any{"lens": "lens-g8-second", "version": "v1"},
			)))
		return provider
	}
	run := func(t *testing.T, provider store.Store) *LensExecution {
		exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-g8")
		return executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)
	}
	conflict := func(t *testing.T, le *LensExecution) ConflictRecord {
		t.Helper()
		if len(le.Conflicts) != 1 {
			t.Fatalf("conflict register: %d records, want 1", len(le.Conflicts))
		}
		return le.Conflicts[0]
	}

	// Override: the later declared posture stands.
	provider := setup(t, firstLens(""), baseLens("lens-g8-second", carriageConfig(CompositionOverride, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureDiminished))))
	le := run(t, provider)
	rec := conflict(t, le)
	if rec.Class != conflictClassSignificance || rec.Mode != ConflictOverride || rec.Outcome != PostureDiminished {
		t.Fatalf("Override conflict: %+v", rec)
	}
	if got := findEntry(t, le, "asrt-alpha-001").Attribution[DimRelevance]; got != PostureDiminished {
		t.Fatalf("Override outcome not applied: %s", got)
	}

	// Merge: the merged posture of the dimension (Relevance merges to
	// Unchanged).
	provider = setup(t, firstLens(""), baseLens("lens-g8-second", carriageConfig(CompositionMerge, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureDiminished))))
	le = run(t, provider)
	rec = conflict(t, le)
	if rec.Class != conflictClassSignificance || rec.Mode != ConflictMerge || rec.Outcome != PostureUnchanged {
		t.Fatalf("Merge conflict: %+v", rec)
	}
	if got := findEntry(t, le, "asrt-alpha-001").Attribution[DimRelevance]; got != PostureUnchanged {
		t.Fatalf("Merge outcome not applied: %s", got)
	}

	// Preserve: the standing posture stands; the divergence is disclosed.
	provider = setup(t, firstLens(""), baseLens("lens-g8-second", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleIDMode(DimRelevance, "asrt-alpha-001", PostureDiminished, ConflictPreserve))))
	le = run(t, provider)
	rec = conflict(t, le)
	if rec.Class != conflictClassSignificance || rec.Mode != ConflictPreserve || rec.Outcome != PostureElevated {
		t.Fatalf("Preserve conflict: %+v", rec)
	}
	entry := findEntry(t, le, "asrt-alpha-001")
	if entry.Attribution[DimRelevance] != PostureElevated {
		t.Fatalf("Preserve outcome not applied: %s", entry.Attribution[DimRelevance])
	}
	if len(entry.Accretions) != 2 {
		t.Fatalf("Preserve disclosure accretion missing: %d accretions", len(entry.Accretions))
	}

	// Escalate: a Protected lens's declared governance value — the later
	// posture applies and execution continues, with the escalation disclosed.
	provider = setup(t, firstLens(ConflictEscalate), baseLens("lens-g8-second", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureDiminished))))
	le = run(t, provider)
	rec = conflict(t, le)
	if rec.Class != conflictClassGovernance || rec.Mode != ConflictEscalate || !rec.Escalated || rec.Outcome != PostureDiminished {
		t.Fatalf("Escalate conflict: %+v", rec)
	}

	// Abort: a Protected lens's declared governance value — execution halts,
	// the aborting declaration does not apply, remaining stages are skipped.
	provider = setup(t, firstLens(ConflictAbort), baseLens("lens-g8-second", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureDiminished))))
	le = run(t, provider)
	rec = conflict(t, le)
	if rec.Class != conflictClassGovernance || rec.Mode != ConflictAbort {
		t.Fatalf("Abort conflict: %+v", rec)
	}
	if le.Status != StatusAborted {
		t.Fatalf("aborted chain status: %s", le.Status)
	}
	if got := findEntry(t, le, "asrt-alpha-001").Attribution[DimRelevance]; got != PostureElevated {
		t.Fatalf("aborting declaration applied: %s", got)
	}
	if _, err := Synthesise(le, nil); err == nil {
		t.Fatal("synthesis over an aborted chain did not refuse")
	} else if !store.IsET1(err) {
		t.Fatalf("aborted-chain synthesis refusal not typed: %v", err)
	}
}

// genLensProtected returns a Protected lens with the given declared
// governance conflict value (Abort or Escalate only).
func genLensProtected(id, protected string) gen.Lens {
	cfg := carriageConfig(CompositionProtected, UnpackingFull, ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))
	return gen.Lens{
		Id:              id,
		Version:         "v1",
		Purpose:         "WS-C-2 protected governance lens " + id,
		Configuration:   cfg,
		GovernanceRules: map[string]any{"note": "Governance Rules", "Protected Conflict": protected},
		Scope:           map[string]any{"note": "Scope"},
		Lifecycle:       LifecycleActive,
		Lineage:         map[string]any{},
		Metadata:        map[string]any{},
	}
}

// TestRATC2G9GovernanceThresholdConstraints — Golden G9 (ADDENDUM-09 §8,
// carrying the M-C1-3 governance-scope constraint posture): threshold
// constraints compare the consumed derived evaluation — below threshold the
// Ineligible governance floor is imposed (cleanly at the initial posture;
// through a Threshold-class Least-Privilege conflict against a lens-held
// posture), at threshold the standing posture is disclosed unchanged, and
// canonical confidence is never mutated (AC-C2-10).
func TestRATC2G9GovernanceThresholdConstraints(t *testing.T) {
	// Scenario 1: clean floor imposition at the initial posture, and a met
	// threshold disclosed without state change.
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-g9-plain", carriageConfig(CompositionAdditive, UnpackingFull)))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-g9",
		lensChainConfig(map[string]any{"lens": "lens-g9-plain", "version": "v1"})))
	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-g9")
	digestBefore := ev.Digest
	req := lensRequest("Serial",
		ConfidenceConstraint{Identifier: "asrt-beta-002", Threshold: "0.9"},
		ConfidenceConstraint{Identifier: "asrt-gamma-003", Threshold: "0.9"})
	le := executeLens(t, provider, req, ws, exec, ev)

	if le.Status != StatusCompleted {
		t.Fatalf("constraint execution status: %s", le.Status)
	}
	if le.Stages[0].ThresholdFloors != 1 {
		t.Fatalf("threshold floor count: %d, want 1", le.Stages[0].ThresholdFloors)
	}
	beta := findEntry(t, le, "asrt-beta-002")
	if beta.Attribution[DimSelectionEligibility] != PostureIneligible {
		t.Fatalf("governance floor not imposed: beta eligibility %s", beta.Attribution[DimSelectionEligibility])
	}
	if beta.ConfidenceBinding == "" || beta.ConfidenceBinding == iesConfidenceUnbound {
		t.Fatalf("floor imposition not bound: %q", beta.ConfidenceBinding)
	}
	gamma := findEntry(t, le, "asrt-gamma-003")
	if gamma.Attribution[DimSelectionEligibility] != PostureEligible {
		t.Fatalf("met threshold changed the standing posture: gamma eligibility %s", gamma.Attribution[DimSelectionEligibility])
	}
	if ev.Digest != digestBefore {
		t.Fatal("canonical confidence mutated by constraint application")
	}

	// Scenario 2: the floor imposed through a Threshold-class
	// Least-Privilege conflict against a lens-held Eligible posture —
	// governance governs finally.
	provider = openProvider(t)
	craftLens(t, provider, baseLens("lens-g9-ineligible", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimSelectionEligibility, "asrt-alpha-001", PostureIneligible))))
	craftLens(t, provider, baseLens("lens-g9-eligible", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimSelectionEligibility, "asrt-alpha-001", PostureEligible))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-g9-conflict",
		lensChainConfig(
			map[string]any{"lens": "lens-g9-ineligible", "version": "v1"},
			map[string]any{"lens": "lens-g9-eligible", "version": "v1"},
		)))
	exec, ws, ev = chainOf(t, provider, "fa-perspective-c2-g9-conflict")
	req = lensRequest("Serial", ConfidenceConstraint{Identifier: "asrt-alpha-001", Threshold: "0.9"})
	le = executeLens(t, provider, req, ws, exec, ev)

	alpha := findEntry(t, le, "asrt-alpha-001")
	if alpha.Attribution[DimSelectionEligibility] != PostureIneligible {
		t.Fatalf("governance floor not imposed over the lens-held posture: %s", alpha.Attribution[DimSelectionEligibility])
	}
	found := false
	for _, rec := range le.Conflicts {
		if rec.Class == conflictClassThreshold && rec.Mode == ConflictLeastPrivilege && rec.Outcome == PostureIneligible {
			found = true
		}
	}
	if !found {
		t.Fatalf("Threshold-class Least-Privilege conflict not recorded: %+v", le.Conflicts)
	}
	if le.Stages[1].ThresholdFloors != 1 {
		t.Fatalf("stage 2 threshold floor count: %d, want 1", le.Stages[1].ThresholdFloors)
	}
}
