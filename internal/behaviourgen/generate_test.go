package behaviourgen

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store/fs"
)

// --- GE-2 / GE-3 / OR-1 / OR-2: generation and corpus integrity gates -----

func TestGenerationDeterminism(t *testing.T) {
	a, err := Render()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	b, err := Render()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if len(a) != len(b) {
		t.Fatalf("render count diverged: %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i].File != b[i].File || a[i].Body != b[i].Body {
			t.Fatalf("artefact %d is not deterministic: %s", i, a[i].File)
		}
	}
}

func TestCorpusGateEmptyDiffZeroOrphans(t *testing.T) {
	if err := Verify(); err != nil {
		t.Fatalf("behavioural corpus gate: %v", err)
	}
	// 0 orphans in both directions: index ↔ directory agree exactly.
	idx := loadIndex(t)
	onDisk := corpusFiles(t)
	if len(idx.Fixtures) == 0 {
		t.Fatal("index is empty")
	}
	seen := map[string]bool{}
	for _, e := range idx.Fixtures {
		if !onDisk[e.File] {
			t.Fatalf("index entry %s has no corpus artefact", e.File)
		}
		seen[e.File] = true
	}
	for _, name := range onDiskNames(t) {
		if name == IndexFile {
			continue
		}
		if !seen[name] {
			t.Fatalf("orphan corpus artefact absent from index: %s", name)
		}
	}
}

func loadIndex(t *testing.T) indexDoc {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(rootDir(), CorpusDir, IndexFile))
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	var idx indexDoc
	if err := yaml.Unmarshal(data, &idx); err != nil {
		t.Fatalf("parse index: %v", err)
	}
	return idx
}

func corpusFiles(t *testing.T) map[string]bool {
	t.Helper()
	names := onDiskNames(t)
	m := map[string]bool{}
	for _, n := range names {
		m[n] = true
	}
	return m
}

func onDiskNames(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(rootDir(), CorpusDir))
	if err != nil {
		t.Fatalf("read corpus dir: %v", err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		names = append(names, e.Name())
	}
	return names
}

// --- RE-2: provenance binding ---------------------------------------------

func TestFixturesCarryProvenance(t *testing.T) {
	for _, name := range onDiskNames(t) {
		if name == IndexFile {
			continue
		}
		data, err := os.ReadFile(filepath.Join(rootDir(), CorpusDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		head := string(data)
		if !strings.Contains(head, "# Generated behavioural fixture (behaviourgen). DO NOT EDIT.") {
			t.Fatalf("%s: missing generator provenance header", name)
		}
		if !strings.Contains(head, "surface:") || !strings.Contains(head, "note:") {
			t.Fatalf("%s: missing surface/note provenance", name)
		}
	}
}

// --- L1 posture gate: every fixture matches its declared layer-1 posture --

func TestLayer1PostureMatchesDeclaration(t *testing.T) {
	idx := loadIndex(t)
	for _, e := range idx.Fixtures {
		data, err := os.ReadFile(filepath.Join(rootDir(), CorpusDir, e.File))
		if err != nil {
			t.Fatalf("read %s: %v", e.File, err)
		}
		ok, violations := gen.ValidateLatticeDocument(data)
		accepted := "rejected"
		if ok {
			accepted = "accepted"
		}
		if accepted != e.L1Expected {
			t.Fatalf("%s: layer-1 posture %q but declared %q (violations: %v)",
				e.File, accepted, e.L1Expected, violations)
		}
	}
}

// --- T-6: behavioural corpus evaluation against the declared view rules ---

func TestBehaviouralCorpusEvaluation(t *testing.T) {
	e, err := semantic.New()
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	idx := loadIndex(t)
	for _, entry := range idx.Fixtures {
		data, err := os.ReadFile(filepath.Join(rootDir(), CorpusDir, entry.File))
		if err != nil {
			t.Fatalf("read %s: %v", entry.File, err)
		}
		view := declaredView(t, e, entry.ViewRule)
		eval, err := e.Evaluate(data, view)
		if err != nil {
			t.Fatalf("evaluate %s: %v", entry.File, err)
		}
		assertExpected(t, entry, eval)
	}
}

// declaredView constructs the corpus view a fixture's view_rule declares.
func declaredView(t *testing.T, e *semantic.Engine, rule string) *semantic.CorpusView {
	t.Helper()
	switch {
	case rule == "none" || rule == "":
		return nil
	case rule == "empty":
		return semantic.NewCorpusView(e.Corpus())
	default:
		view := semantic.NewCorpusView(e.Corpus())
		for _, name := range strings.Split(rule, ",") {
			data, err := os.ReadFile(filepath.Join(rootDir(), CorpusDir, strings.TrimSpace(name)))
			if err != nil {
				t.Fatalf("declared view fixture %s: %v", name, err)
			}
			if err := view.AddDocument(data); err != nil {
				t.Fatalf("declared view fixture %s: %v", name, err)
			}
		}
		return view
	}
}

// assertExpected applies the corpus gate semantics: the fixture-declared
// headline must be demonstrably true of the evaluation (RE-3 discipline:
// expectations declared in the fixture, verified mechanically here).
func assertExpected(t *testing.T, entry indexEntry, eval *semantic.Evaluation) {
	t.Helper()
	switch entry.Expected {
	case "fail-closed":
		if eval.Held() {
			t.Fatalf("%s: expected fail-closed refusal, evaluation held", entry.File)
		}
	case "pass":
		if !eval.Held() {
			t.Fatalf("%s: expected held evaluation", entry.File)
		}
		if eval.Summary.Violation != 0 {
			t.Fatalf("%s: expected pass, got %d violations", entry.File, eval.Summary.Violation)
		}
		for _, o := range eval.Outcomes {
			if o.Rule == entry.Surface && o.Kind != semantic.OutcomePass {
				t.Fatalf("%s: surface %s evaluated %s, want PASS", entry.File, entry.Surface, o.Kind)
			}
		}
	case "violation":
		if !eval.Held() {
			t.Fatalf("%s: violation fixtures must be evaluated, not refused", entry.File)
		}
		found := false
		for _, o := range eval.Outcomes {
			if o.Rule == entry.Surface && o.Kind == semantic.OutcomeViolation {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: surface %s not violated: %+v", entry.File, entry.Surface, eval.Summary)
		}
	case "observation":
		if !eval.Held() {
			t.Fatalf("%s: observation fixtures must be evaluated, not refused", entry.File)
		}
		found := false
		for _, o := range eval.Outcomes {
			if o.Rule == entry.Surface && o.Kind == semantic.OutcomeObservation {
				found = true
			}
		}
		if !found || eval.Summary.Observation == 0 {
			t.Fatalf("%s: surface %s produced no observation: %+v", entry.File, entry.Surface, eval.Summary)
		}
	case "not-evaluable":
		if !eval.Held() {
			t.Fatalf("%s: withheld surfaces must be recorded, not refused", entry.File)
		}
		found := false
		for _, o := range eval.Outcomes {
			if o.Rule == entry.Surface && o.Kind == semantic.OutcomeNotEvaluable {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s: surface %s not withheld: %+v", entry.File, entry.Surface, eval.Summary)
		}
	default:
		t.Fatalf("%s: unknown declared expectation %q", entry.File, entry.Expected)
	}
}

// --- T-7: provider round-trip over the behavioural corpus -----------------

func TestProviderRoundTripEvaluation(t *testing.T) {
	e, err := semantic.New()
	if err != nil {
		t.Fatalf("engine: %v", err)
	}
	idx := loadIndex(t)
	for _, entry := range idx.Fixtures {
		if entry.L1Expected != "accepted" {
			continue
		}
		// A fresh provider per fixture: Persist is identity-idempotent and
		// corpus fixtures deliberately reuse identities across variants.
		provider, err := fs.Open(t.TempDir())
		if err != nil {
			t.Fatalf("open provider: %v", err)
		}
		data, err := os.ReadFile(filepath.Join(rootDir(), CorpusDir, entry.File))
		if err != nil {
			t.Fatalf("read %s: %v", entry.File, err)
		}
		ref, err := provider.Persist(data)
		if err != nil {
			t.Fatalf("persist %s: %v", entry.File, err)
		}
		back, err := provider.Retrieve(ref)
		if err != nil {
			t.Fatalf("retrieve %s: %v", entry.File, err)
		}
		if !bytes.Equal(data, back) {
			t.Fatalf("%s: provider round-trip is not byte-identical", entry.File)
		}
		direct, err := e.Evaluate(data, nil)
		if err != nil {
			t.Fatalf("evaluate %s: %v", entry.File, err)
		}
		round, err := e.Evaluate(back, nil)
		if err != nil {
			t.Fatalf("evaluate round-trip %s: %v", entry.File, err)
		}
		if direct.Evidence() != round.Evidence() {
			t.Fatalf("%s: round-trip evaluation diverges from direct evaluation", entry.File)
		}
	}
}
