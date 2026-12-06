// Shared estate helpers for the RS-7/RS-8 verification suites: the full
// perspective chain (RS-3 → RS-4 → evaluation), the lens chain execution
// (RS-5) and the interpretive synthesis (RS-6) are constructed through the
// exported runtime APIs only — the perspective and lens packages are
// consumed exactly as produced, never modified (WS-D commission §3).
//
// The helpers mirror the ratified WS-C-2 test construction (internal/lens
// test helpers are package-internal and not importable).
package generation

import (
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/lens"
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
// and configuration (an empty chain — no Lens Chain carriage — so the lens
// execution rides the Serial empty-chain posture).
func basePerspective(id string, cfg map[string]any) gen.Perspective {
	return gen.Perspective{
		Id:              id,
		Version:         "v1",
		Purpose:         "WS-D generation test perspective " + id,
		Configuration:   cfg,
		GovernanceRules: map[string]any{"note": "Governance Rules"},
		Scope:           map[string]any{"note": "Scope"},
		Lifecycle:       "Active",
		Lineage:         map[string]any{},
		Metadata:        map[string]any{},
	}
}

// invocation returns a complete invocation with the declared reasoning-goal
// pin (DG-06 DP-P8) — full DP-ID-E attribution, provider provenance,
// knowledge-state replay pin.
func invocation(goal string) perspective.Invocation {
	return perspective.Invocation{
		RequestedBy:    "requested-by",
		ExecutedBy:     "executed-by",
		Provider:       "test-provider",
		KnowledgeState: "register-baseline-18",
		ReasoningGoal:  goal,
	}
}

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
func testCanonical(ws *perspective.WorkingSet) []perspective.CanonicalConfidence {
	corpus := testCorpus()
	admitted := map[string]bool{}
	for _, item := range ws.Items {
		admitted[item.Reference.TargetClass+"/"+item.Reference.Identifier] = true
	}
	confidences := []perspective.CanonicalConfidence{
		{Reference: corpus[0], Confidence: "0.86"},
		{Reference: corpus[1], Confidence: "0.75"},
		{Reference: corpus[2], Confidence: "0.91"},
		{Reference: corpus[3], Confidence: "0.98"},
	}
	inputs := make([]perspective.CanonicalConfidence, 0, len(confidences))
	for _, c := range confidences {
		if admitted[c.Reference.TargetClass+"/"+c.Reference.Identifier] {
			inputs = append(inputs, c)
		}
	}
	return inputs
}

// chainOf runs the full perspective chain for one perspective: RS-3
// execution, RS-4 working set, M-C1-3 weighted evaluation (nil under the
// unweighted posture).
func chainOf(t *testing.T, provider store.Store, id string, goal string) (*perspective.Execution, *perspective.WorkingSet, *perspective.WeightedEvaluation) {
	t.Helper()
	loaded, err := perspective.Load(provider, id)
	if err != nil {
		t.Fatalf("load perspective %s: %v", id, err)
	}
	exec, err := perspective.Invoke(loaded, invocation(goal))
	if err != nil {
		t.Fatalf("invoke perspective %s: %v", id, err)
	}
	ws, err := perspective.FormInitialWorkingSet(exec, invocation(goal), testCorpus())
	if err != nil {
		t.Fatalf("form initial working set: %v", err)
	}
	ev, err := perspective.EvaluateWorkingSet(ws, exec, testCanonical(ws))
	if err != nil {
		t.Fatalf("evaluate working set: %v", err)
	}
	return exec, ws, ev
}

// executeLens runs a Serial lens chain execution over the perspective estate
// and fails the test on any typed refusal.
func executeLens(t *testing.T, provider store.Store, goal string, ws *perspective.WorkingSet, exec *perspective.Execution, ev *perspective.WeightedEvaluation) *lens.LensExecution {
	t.Helper()
	req := lens.Request{Invocation: invocation(goal), FlowType: "Serial"}
	le, err := lens.Execute(provider, req, ws, exec, ev)
	if err != nil {
		t.Fatalf("lens chain execution: %v", err)
	}
	return le
}

// synthesiseLens closes an executed chain with its interpretive synthesis
// and fails the test on any typed refusal.
func synthesiseLens(t *testing.T, le *lens.LensExecution, ev *perspective.WeightedEvaluation) *lens.Synthesis {
	t.Helper()
	s, err := lens.Synthesise(le, ev)
	if err != nil {
		t.Fatalf("interpretive synthesis: %v", err)
	}
	return s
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

// assertNoEstateWrites asserts the generation stages wrote nothing to the
// store: no Engram, Understanding Event or Assertion record exists.
func assertNoEstateWrites(t *testing.T, provider store.Store) {
	t.Helper()
	for _, class := range []string{"FA-ENGRAM", "FA-UNDERSTANDING-EVENT", "FA-ASSERTION"} {
		refs, err := provider.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s: %v", class, err)
		}
		if len(refs) != 0 {
			t.Fatalf("generation stage wrote to the estate: %d %s records exist", len(refs), class)
		}
	}
}

// testStrategyDeclaration returns a complete RS-8 strategy declaration over
// the closed vocabulary estate used across the suites.
func testStrategyDeclaration() StrategyDeclaration {
	return StrategyDeclaration{
		ID:            "wsd-generation-strategy",
		Version:       "v1",
		SchemaVersion: URSchemaVersion,
		Vocabularies: StrategyVocabularies{
			FindingClasses:              []string{"Structural", "Procedural", "Anomaly"},
			ProposalClasses:             []string{"Primary", "Supporting"},
			StatusRecommendationClasses: []string{"Adopt", "Hold", "Discard"},
			RelationshipTypes:           []string{"Supports", "Contradicts"},
		},
	}
}
