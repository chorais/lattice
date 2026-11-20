package behaviourgen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chorais/lattice/internal/behaviour"
	"github.com/chorais/lattice/internal/semantic"
)

// --- ECOS-F:5:4 runtime fixture gate (S-2/S-3/S-4; CD-1..CD-4; T-5..T-7) ---

// behaviourCharteredClasses is the closed set of register classes carrying
// chartered behaviour surfaces (ECOS-F:5:0 D-1 inventory; ECOS-F:5:2/5:3
// commissions). Every class must be exercised by at least one runtime
// fixture in the corpus.
var behaviourCharteredClasses = []string{
	"FA-ASSERTION",
	"FA-RELATIONSHIP",
	"FA-COLLECTION",
	"FC-LIFECYCLE-STATE-RECORDS",
	"FB-TRUST-POSTURE-RECORD",
	"FE-HEALTH-RECORDS",
}

// TestBehaviourRuntimeFixtureGate executes every runtime-declared corpus
// fixture through the Layer-2 behaviour runtime. The declared runtime
// headline must be demonstrably true of the executed action (RE-3
// discipline extended to runtime surfaces):
//
//	held           — evaluation held, no behavioural violation
//	held-proposal  — held, violation-free, ≥1 governance proposal emitted
//	violation      — held evaluation carrying ≥1 behavioural violation
//	fail-closed    — the runtime refused evaluation (recorded, never silent)
func TestBehaviourRuntimeFixtureGate(t *testing.T) {
	e, err := semantic.New()
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	rt, err := behaviour.New(e)
	if err != nil {
		t.Fatalf("runtime: %v", err)
	}
	idx := loadIndex(t)
	exercised := map[string]bool{}
	for _, entry := range idx.Fixtures {
		if entry.RuntimeAction == "" {
			continue
		}
		if entry.RuntimeExpected == "" {
			t.Fatalf("%s: runtime action %q declared without a runtime expectation", entry.File, entry.RuntimeAction)
		}
		data, err := os.ReadFile(filepath.Join(rootDir(), CorpusDir, entry.File))
		if err != nil {
			t.Fatalf("read %s: %v", entry.File, err)
		}
		view := declaredView(t, e, entry.ViewRule)
		eval, err := rt.Evaluate(data, view, behaviour.Action{
			Kind:   entry.RuntimeAction,
			Params: entry.RuntimeParams,
		})
		if err != nil {
			t.Fatalf("runtime evaluate %s: %v", entry.File, err)
		}
		switch entry.RuntimeExpected {
		case "held":
			if !eval.Held() || eval.Summary.Violation != 0 {
				t.Fatalf("%s: expected held violation-free execution: %+v", entry.File, eval.Summary)
			}
		case "held-proposal":
			if !eval.Held() || eval.Summary.Violation != 0 || eval.Summary.Proposals < 1 {
				t.Fatalf("%s: expected held execution with a governance proposal: %+v", entry.File, eval.Summary)
			}
		case "violation":
			if !eval.Held() || eval.Summary.Violation < 1 {
				t.Fatalf("%s: expected held execution carrying a behavioural violation: %+v", entry.File, eval.Summary)
			}
		case "fail-closed":
			if eval.Held() {
				t.Fatalf("%s: expected fail-closed refusal, evaluation held: %+v", entry.File, eval.Summary)
			}
		default:
			t.Fatalf("%s: unknown declared runtime expectation %q", entry.File, entry.RuntimeExpected)
		}
		exercised[entry.Class] = true
	}
	for _, class := range behaviourCharteredClasses {
		if !exercised[class] {
			t.Fatalf("no runtime fixture exercises behaviour-chartered class %s", class)
		}
	}
}

// TestBehaviourRuntimeFixtureDeterminism verifies byte-identical runtime
// evidence across repeated execution of every runtime-declared fixture
// (ECOS-F:5:4 S-6; T-8): identical inputs produce identical evidence.
func TestBehaviourRuntimeFixtureDeterminism(t *testing.T) {
	e, err := semantic.New()
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	rt, err := behaviour.New(e)
	if err != nil {
		t.Fatalf("runtime: %v", err)
	}
	idx := loadIndex(t)
	first := map[string]string{}
	for _, entry := range idx.Fixtures {
		if entry.RuntimeAction == "" {
			continue
		}
		eval := evaluateRuntime(t, e, rt, entry)
		first[entry.File] = eval.Evidence()
	}
	if len(first) == 0 {
		t.Fatal("no runtime-declared fixtures in the corpus")
	}
	for _, entry := range idx.Fixtures {
		if _, ok := first[entry.File]; !ok {
			continue
		}
		eval := evaluateRuntime(t, e, rt, entry)
		if eval.Evidence() != first[entry.File] {
			t.Fatalf("%s: runtime evidence is not deterministic across executions", entry.File)
		}
	}
}

func evaluateRuntime(t *testing.T, e *semantic.Engine, rt *behaviour.Runtime, entry indexEntry) *behaviour.Evaluation {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(rootDir(), CorpusDir, entry.File))
	if err != nil {
		t.Fatalf("read %s: %v", entry.File, err)
	}
	view := declaredView(t, e, entry.ViewRule)
	eval, err := rt.Evaluate(data, view, behaviour.Action{
		Kind:   entry.RuntimeAction,
		Params: entry.RuntimeParams,
	})
	if err != nil {
		t.Fatalf("runtime evaluate %s: %v", entry.File, err)
	}
	return eval
}
