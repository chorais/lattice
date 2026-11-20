package behaviour

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/semantic"
)

// loadAcceptedFixtures reads the generated fixture index and returns every
// fixture the register generator expects to be layer-1 accepted, in index
// order (deterministic).
func loadAcceptedFixtures(t *testing.T) [][]byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixturesDir, "index_gen.yaml"))
	if err != nil {
		t.Fatalf("read fixture index: %v", err)
	}
	var entries []struct {
		File     string `yaml:"file"`
		Expected string `yaml:"expected"`
	}
	if err := yaml.Unmarshal(raw, &entries); err != nil {
		t.Fatalf("parse fixture index: %v", err)
	}
	var docs [][]byte
	for _, e := range entries {
		if e.Expected != "accepted" {
			continue
		}
		b, err := os.ReadFile(filepath.Join(fixturesDir, e.File))
		if err != nil {
			t.Fatalf("read fixture %s: %v", e.File, err)
		}
		docs = append(docs, b)
	}
	if len(docs) < 42 {
		t.Fatalf("accepted fixture population too small: %d, want at least one positive fixture per realised class (42)", len(docs))
	}
	return docs
}

// declaredType extracts the envelope type of a fixture document.
func declaredType(t *testing.T, doc []byte) string {
	t.Helper()
	var root yaml.Node
	if err := yaml.Unmarshal(doc, &root); err != nil {
		t.Fatalf("parse fixture: %v", err)
	}
	env := documentRoot(&root)
	if env == nil {
		t.Fatal("fixture is not a mapping envelope")
	}
	return firstScalarValue(env, "type")
}

// behaviourAction is the integration action chartered for each behaviour
// class (ECOS-F:5:2 T-1..T-8, T-11; ECOS-F:5:3 T-12 integration validation:
// runtime integration verification with the Layer-2 engine substrate). The
// ECOS-F:5:2 action mappings are preserved unchanged; ECOS-F:5:3 adds the
// trust and estate-policy surfaces.
func behaviourAction(class string) (string, bool) {
	switch class {
	case "FA-ASSERTION":
		return "CHALLENGE", true
	case "FA-RELATIONSHIP":
		return "CHALLENGE", true
	case "FA-COLLECTION":
		return "LINEAGE-CONSISTENCY", true
	case "FC-LIFECYCLE-STATE-RECORDS":
		return "RECORD", true
	case "FB-TRUST-POSTURE-RECORD":
		return "ASSESS", true
	case "FE-HEALTH-RECORDS":
		return "ESTATE-POLICY", true
	default:
		return "", false
	}
}

// TestIntegrationWholeCorpus evaluates the integration action over every
// accepted fixture of the realised population. Integration expectations:
// observations are lawful on positive structural fixtures (placeholder
// signal keys, ghost subjects); violations are not — a violation over an
// accepted fixture means the behaviour design or the expectation is wrong.
func TestIntegrationWholeCorpus(t *testing.T) {
	rt := newTestRuntime(t)
	docs := loadAcceptedFixtures(t)

	view := semantic.NewCorpusView(rt.corpus)
	for i, doc := range docs {
		if err := view.AddDocument(doc); err != nil {
			t.Fatalf("view document %d: %v", i, err)
		}
	}

	counts := map[string]int{}
	var evidence []string
	for i, doc := range docs {
		class := declaredType(t, doc)
		actionKind, ok := behaviourAction(class)
		if !ok {
			continue
		}
		counts[class]++
		eval := mustRun(t, rt, doc, view, Action{Kind: actionKind})
		if !eval.Held() {
			t.Fatalf("fixture %d (%s): evaluation refused", i, class)
		}
		if eval.Summary.Violation != 0 {
			for _, o := range eval.Outcomes {
				if o.Kind == semantic.OutcomeViolation {
					t.Fatalf("fixture %d (%s): violation %s: %s", i, class, o.Rule, o.Detail)
				}
			}
		}
		if actionKind == "CHALLENGE" && len(eval.Proposals) == 0 {
			t.Fatalf("fixture %d (%s): challenge produced no review proposal", i, class)
		}
		evidence = append(evidence, eval.Evidence())
	}

	// Every chartered behaviour class is present in the realised
	// population (ECOS-F:5:2 S-5 integration coverage; ECOS-F:5:3 adds
	// the trust and estate-policy surfaces).
	for _, class := range []string{"FA-ASSERTION", "FA-RELATIONSHIP", "FA-COLLECTION", "FC-LIFECYCLE-STATE-RECORDS", "FB-TRUST-POSTURE-RECORD", "FE-HEALTH-RECORDS"} {
		if counts[class] == 0 {
			t.Fatalf("no accepted fixture exercised behaviour for class %s", class)
		}
	}

	// Whole-run determinism: a second identical pass renders byte-identical
	// evidence (T-9).
	var evidence2 []string
	for _, doc := range docs {
		class := declaredType(t, doc)
		actionKind, ok := behaviourAction(class)
		if !ok {
			continue
		}
		evidence2 = append(evidence2, mustRun(t, rt, doc, view, Action{Kind: actionKind}).Evidence())
	}
	if len(evidence) != len(evidence2) {
		t.Fatal("integration pass lengths diverge")
	}
	for i := range evidence {
		if evidence[i] != evidence2[i] {
			t.Fatalf("integration evidence %d is not byte-identical across runs", i)
		}
	}

	t.Logf("integration coverage: %v", counts)
}

// TestIntegrationFiveOneRuntimeContinuity verifies the ECOS-F:5:2 Runtime
// Verification Addendum: the behaviour surfaces delivered by ECOS-F:5:1
// exist as executable code and the 5:2 behaviours integrate over them —
// the same corpus, the same realised-record view, no divergence reportable
// as a defect (discrepancies are observations for the Authority, never
// self-remediated).
func TestIntegrationFiveOneRuntimeContinuity(t *testing.T) {
	rt := newTestRuntime(t)
	s := rt.corpus.Stats()
	if s.Classes != 43 || s.Implemented != 42 || s.Determined != 1 {
		t.Fatalf("corpus continuity: classes=%d implemented=%d determined=%d, want 43/42/1",
			s.Classes, s.Implemented, s.Determined)
	}
	if s.Invariants != 259 {
		t.Fatalf("corpus continuity: invariants=%d, want 259", s.Invariants)
	}
	// The behaviour runtime shares the 5:1 corpus instance (integration,
	// not duplication).
	e, err := semantic.New()
	if err != nil {
		t.Fatalf("second engine: %v", err)
	}
	rt2, err := New(e)
	if err != nil {
		t.Fatalf("second runtime: %v", err)
	}
	if rt2.corpus.Revision != rt.corpus.Revision {
		t.Fatal("behaviour runtimes observed divergent register revisions")
	}
	if !strings.Contains(rt.corpus.Classification(), "ECOS-F:5:1") {
		t.Fatal("corpus classification header lost 5:1 provenance")
	}
}

// TestIntegrationFiveThreeBehaviourContinuity verifies ECOS-F:5:3 runtime
// integration: the trust and visibility behaviours execute through the same
// Runtime.Evaluate gates over the same realised corpus and view as the
// ECOS-F:5:1 invariant engine and the ECOS-F:5:2 family behaviours — no
// isolated or disconnected execution surface is accepted by the commission
// (S-4 Layer-2 behaviour integration; T-12 integration validation).
// Integration expectations: over accepted positive fixtures the trust and
// estate-policy surfaces hold with zero violations (positive fixtures must
// not trip fail-closed branches); access determinations are proposed to
// governance, never granted; and the whole run renders byte-identical
// evidence across passes (T-13 determinism).
func TestIntegrationFiveThreeBehaviourContinuity(t *testing.T) {
	rt := newTestRuntime(t)
	docs := loadAcceptedFixtures(t)

	view := semantic.NewCorpusView(rt.corpus)
	for i, doc := range docs {
		if err := view.AddDocument(doc); err != nil {
			t.Fatalf("view document %d: %v", i, err)
		}
	}

	// Pass one: the chartered 5:3 surfaces over their owning classes.
	fiveThree := map[string]string{
		"FB-TRUST-POSTURE-RECORD": "ASSESS",
		"FE-HEALTH-RECORDS":       "ESTATE-POLICY",
		"FA-ASSERTION":            "ACCESS",
		"FA-COLLECTION":           "ACCESS",
	}
	counts := map[string]int{}
	var evidence []string
	for i, doc := range docs {
		class := declaredType(t, doc)
		kind, ok := fiveThree[class]
		if !ok {
			continue
		}
		counts[class]++
		eval := mustRun(t, rt, doc, view, Action{Kind: kind})
		if !eval.Held() {
			t.Fatalf("fixture %d (%s): 5:3 evaluation did not hold: %+v", i, class, eval.Summary)
		}
		if eval.Summary.Violation != 0 {
			for _, o := range eval.Outcomes {
				if o.Kind == semantic.OutcomeViolation {
					t.Fatalf("fixture %d (%s): violation %s: %s", i, class, o.Rule, o.Detail)
				}
			}
		}
		// Access surfaces propose; they never grant (Engines Propose,
		// Governance Decides).
		if kind == "ACCESS" && len(eval.Proposals) == 0 {
			t.Fatalf("fixture %d (%s): access produced no governance proposal", i, class)
		}
		evidence = append(evidence, eval.Evidence())
	}

	for _, class := range []string{"FB-TRUST-POSTURE-RECORD", "FE-HEALTH-RECORDS", "FA-ASSERTION", "FA-COLLECTION"} {
		if counts[class] == 0 {
			t.Fatalf("no accepted fixture exercised 5:3 behaviour for class %s", class)
		}
	}

	// Whole-run determinism: a second identical pass renders byte-identical
	// evidence (T-13).
	var evidence2 []string
	for _, doc := range docs {
		class := declaredType(t, doc)
		kind, ok := fiveThree[class]
		if !ok {
			continue
		}
		evidence2 = append(evidence2, mustRun(t, rt, doc, view, Action{Kind: kind}).Evidence())
	}
	if len(evidence) != len(evidence2) {
		t.Fatal("5:3 integration pass lengths diverge")
	}
	for i := range evidence {
		if evidence[i] != evidence2[i] {
			t.Fatalf("5:3 integration evidence %d is not byte-identical across runs", i)
		}
	}

	t.Logf("5:3 integration coverage: %v", counts)
}
