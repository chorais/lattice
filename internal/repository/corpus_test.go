// ECOS-F:11:3 repository capability corpus conformance gate: the
// hand-authored, register-pinned repository capability corpus at
// tests/fixtures/repository is executed over fresh certified providers as a
// realisation-grade conformance gate. Expectations are declared data, never
// executable logic (RE-3 posture): ET class, F11-* rule identity, canonical
// population, current view, retirement disclosure and pagination
// completeness. Every refusal additionally asserts estate atomicity
// (INV-11-5): the refused operation leaves the estate byte-identical.
// Every scenario is executed across all reachable certified providers and
// the outcomes are compared byte-for-byte (INV-11-7, INV-11-9).
//
// The corpus is deliberately outside tests/fixtures/generated/ (that tree
// is registergen/behaviourgen generated-contract territory, WP-04/GE-1).
// Pinned to Register Revision 14: a register advance is a corpus
// re-derivation event.
//
// Realised under AUTHORITY-ECOS-F-11-3-COMMISSION-01. Completion is
// realisation-grade behaviour only; M-11 remains UNACHIEVED pending
// verification, certification and independent validation.
package repository

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

const (
	repoCorpusDir  = "../../tests/fixtures/repository"
	repoCorpusIdx  = "index.yaml"
	defaultCurrent = "FA-ASSERTION"
)

type corpusSeed struct {
	File string `yaml:"file"`
	Via  string `yaml:"via"`
}

type corpusOp struct {
	Kind         string `yaml:"kind"`
	Document     string `yaml:"document"`
	Class        string `yaml:"class"`
	Scope        string `yaml:"scope"`
	Cursor       string `yaml:"cursor"`
	PageSize     *int   `yaml:"page_size"`
	RegistryMode bool   `yaml:"registry_mode"`
}

type corpusExpectation struct {
	ET             string   `yaml:"et"`
	Rule           string   `yaml:"rule"`
	Refs           []string `yaml:"refs"`
	CurrentClass   string   `yaml:"current_class"`
	Current        []string `yaml:"current"`
	RetiredTargets []string `yaml:"retired_targets"`
	PageComplete   []string `yaml:"page_complete"`
}

type corpusScenario struct {
	Fixture struct {
		ID           string   `yaml:"id"`
		Kind         string   `yaml:"kind"`
		Surface      string   `yaml:"surface"`
		Requirements []string `yaml:"requirements"`
		Note         string   `yaml:"note"`
	} `yaml:"fixture"`
	Seed   []corpusSeed      `yaml:"seed"`
	Op     corpusOp          `yaml:"op"`
	Expect corpusExpectation `yaml:"expect"`
}

type repoCorpusIndex struct {
	Estate struct {
		Tranche        string `yaml:"tranche"`
		WorkUnit       string `yaml:"work_unit"`
		Corpus         string `yaml:"corpus"`
		PinnedRegister int    `yaml:"pinned_register"`
		Note           string `yaml:"note"`
	} `yaml:"estate"`
	Documents []string `yaml:"documents"`
	Fixtures  []string `yaml:"fixtures"`
}

func loadRepoCorpusIndex(t *testing.T) repoCorpusIndex {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoCorpusDir, repoCorpusIdx))
	if err != nil {
		t.Fatalf("read corpus index: %v", err)
	}
	var idx repoCorpusIndex
	if err := yaml.Unmarshal(raw, &idx); err != nil {
		t.Fatalf("decode corpus index: %v", err)
	}
	if idx.Estate.Tranche != "ECOS-F:11" || idx.Estate.WorkUnit != "ECOS-F:11:3" || idx.Estate.Corpus != "repository" {
		t.Fatalf("corpus index provenance mismatch: %+v", idx.Estate)
	}
	if idx.Estate.PinnedRegister != 14 {
		t.Fatalf("corpus index is not pinned to Register Revision 14: %+v", idx.Estate)
	}
	if len(idx.Fixtures) == 0 || len(idx.Documents) == 0 {
		t.Fatalf("corpus index lists no fixtures or no documents")
	}
	return idx
}

// checkRepoCorpusIntegrity proves the index and the tree are orphan-free in
// both directions: every listed fixture and document exists, every tree
// file is listed, and every seed/op document reference resolves to a listed
// document (estate-integrity gate, discovery-corpus pattern).
func checkRepoCorpusIntegrity(t *testing.T, idx repoCorpusIndex) {
	t.Helper()
	listed := map[string]bool{repoCorpusIdx: true}
	for _, f := range idx.Fixtures {
		if _, err := os.Stat(filepath.Join(repoCorpusDir, f)); err != nil {
			t.Fatalf("listed fixture missing: %s", f)
		}
		listed[f] = true
	}
	for _, d := range idx.Documents {
		if _, err := os.Stat(filepath.Join(repoCorpusDir, d)); err != nil {
			t.Fatalf("listed document missing: %s", d)
		}
		listed[d] = true
	}
	entries, err := os.ReadDir(repoCorpusDir)
	if err != nil {
		t.Fatalf("read corpus dir: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		if !listed[e.Name()] {
			t.Fatalf("estate-integrity breach: unlisted corpus file %s", e.Name())
		}
	}
	for _, f := range idx.Fixtures {
		cf := loadRepoCorpusScenario(t, f)
		if cf.Fixture.ID != strings.TrimSuffix(f, ".yaml") {
			t.Fatalf("corpus fixture %s identity %q does not match its filename", f, cf.Fixture.ID)
		}
		references := make([]string, 0, len(cf.Seed)+1)
		for _, s := range cf.Seed {
			references = append(references, s.File)
		}
		if cf.Op.Document != "" {
			references = append(references, cf.Op.Document)
		}
		for _, ref := range references {
			if !listed[ref] {
				t.Fatalf("corpus fixture %s references unlisted document %s", f, ref)
			}
		}
	}
}

func loadRepoCorpusScenario(t *testing.T, file string) corpusScenario {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoCorpusDir, file))
	if err != nil {
		t.Fatalf("read corpus scenario %s: %v", file, err)
	}
	var cs corpusScenario
	if err := yaml.Unmarshal(raw, &cs); err != nil {
		t.Fatalf("decode corpus scenario %s: %v", file, err)
	}
	if cs.Fixture.ID == "" || cs.Op.Kind == "" {
		t.Fatalf("corpus scenario %s lacks identity or op kind", file)
	}
	return cs
}

func corpusDoc(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(repoCorpusDir, name))
	if err != nil {
		t.Fatalf("read corpus document %s: %v", name, err)
	}
	return raw
}

// TestRepositoryCorpus executes every declared scenario across all
// reachable certified providers with cross-provider outcome equivalence.
func TestRepositoryCorpus(t *testing.T) {
	idx := loadRepoCorpusIndex(t)
	checkRepoCorpusIntegrity(t, idx)

	for _, file := range idx.Fixtures {
		cf := loadRepoCorpusScenario(t, file)
		t.Run(cf.Fixture.ID, func(t *testing.T) {
			outcomes := make(map[string]string)
			for _, prov := range allProviders(t) {
				t.Run(prov.name, func(t *testing.T) {
					outcomes[prov.name] = runCorpusScenario(t, prov, cf)
				})
			}
			if len(outcomes) < 2 {
				t.Skipf("fewer than two provider legs executed; cross-provider equivalence not demonstrated in this run")
			}
			var first, firstName string
			for _, prov := range allProviders(t) {
				out, ok := outcomes[prov.name]
				if !ok {
					continue
				}
				if first == "" {
					first, firstName = out, prov.name
					continue
				}
				if out != first {
					t.Fatalf("INV-11-7 breach: provider %s outcome diverges from %s", prov.name, firstName)
				}
			}
		})
	}
}

// runCorpusScenario executes one scenario on one fresh provider and returns
// the canonical post-operation population as the cross-provider outcome
// currency.
func runCorpusScenario(t *testing.T, prov opener, cf corpusScenario) string {
	t.Helper()
	st := prov.open(t)
	var opts []Option
	if cf.Op.RegistryMode {
		opts = append(opts, WithRegistryMode())
	}
	l := mustLayer(t, st, opts...)

	for _, s := range cf.Seed {
		raw := corpusDoc(t, s.File)
		switch s.Via {
		case "", "persist":
			if _, err := l.Persist(raw); err != nil {
				t.Fatalf("seed persist %s refused: %v", s.File, err)
			}
		case "retire":
			if _, err := l.Retire(raw); err != nil {
				t.Fatalf("seed retire %s refused: %v", s.File, err)
			}
		default:
			t.Fatalf("unknown seed via %q in %s", s.Via, cf.Fixture.ID)
		}
	}

	before := estateDigest(t, l)
	collected, opErr := executeCorpusOp(t, l, cf)

	switch cf.Expect.ET {
	case "", "none":
		if opErr != nil {
			t.Fatalf("expected success, got: %v", opErr)
		}
	case "ET-1":
		expectET1(t, opErr, cf.Expect.Rule)
	case "ET-2":
		expectET2(t, opErr)
	default:
		t.Fatalf("unknown expect.et %q in %s", cf.Expect.ET, cf.Fixture.ID)
	}

	// INV-11-5: refused operations leave the estate byte-identical. The
	// index-divergence scenario intentionally persists mid-operation (its
	// refusal is the divergence check itself) and is scoped out.
	if (cf.Expect.ET == "ET-1" || cf.Expect.ET == "ET-2") && cf.Op.Kind != "index-divergence" {
		if after := estateDigest(t, l); after != before {
			t.Fatalf("INV-11-5 breach: refused %s mutated the estate: %s -> %s", cf.Fixture.ID, before, after)
		}
	}

	// Declared outcome expectations.
	if cf.Expect.Refs != nil {
		refs := mustEnumerateAll(t, l)
		if got := refStrings(refs); fmt.Sprint(got) != fmt.Sprint(cf.Expect.Refs) {
			t.Fatalf("population mismatch: got %v, want %v", got, cf.Expect.Refs)
		}
	}
	if cf.Expect.Current != nil {
		class := cf.Expect.CurrentClass
		if class == "" {
			class = defaultCurrent
			if cf.Op.Kind == "current" && cf.Op.Class != "" {
				class = cf.Op.Class
			}
		}
		current, err := l.CurrentRecords(class)
		if err != nil {
			t.Fatalf("current records: %v", err)
		}
		if got := refStrings(current); fmt.Sprint(got) != fmt.Sprint(cf.Expect.Current) {
			t.Fatalf("current view mismatch: got %v, want %v", got, cf.Expect.Current)
		}
	}
	if cf.Expect.RetiredTargets != nil {
		targets, err := l.RetiredTargets()
		if err != nil {
			t.Fatalf("retired targets: %v", err)
		}
		if got := refStrings(targets); fmt.Sprint(got) != fmt.Sprint(cf.Expect.RetiredTargets) {
			t.Fatalf("retired targets mismatch: got %v, want %v", got, cf.Expect.RetiredTargets)
		}
	}
	if cf.Expect.PageComplete != nil {
		if got := refStrings(collected); fmt.Sprint(got) != fmt.Sprint(cf.Expect.PageComplete) {
			t.Fatalf("pagination walk mismatch: got %v, want %v", got, cf.Expect.PageComplete)
		}
	}

	refs := mustEnumerateAll(t, l)
	return fmt.Sprint(refStrings(refs))
}

func mustEnumerateAll(t *testing.T, l *Layer) []store.RecordRef {
	t.Helper()
	refs, err := l.EnumerateAll()
	if err != nil {
		t.Fatalf("enumerate all: %v", err)
	}
	return refs
}

func refStrings(refs []store.RecordRef) []string {
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		out = append(out, ref.String())
	}
	return out
}

// executeCorpusOp executes the declared operation and returns any collected
// reference sequence (e.g. the pagination walk) alongside the operation
// error.
func executeCorpusOp(t *testing.T, l *Layer, cf corpusScenario) ([]store.RecordRef, error) {
	t.Helper()
	op := cf.Op
	switch op.Kind {
	case "none":
		return nil, nil
	case "persist":
		_, err := l.Persist(corpusDoc(t, op.Document))
		return nil, err
	case "update":
		_, err := l.Update(corpusDoc(t, op.Document))
		return nil, err
	case "retire":
		_, err := l.Retire(corpusDoc(t, op.Document))
		return nil, err
	case "current":
		refs, err := l.CurrentRecords(op.Class)
		return refs, err
	case "enumerate-all":
		refs, err := l.EnumerateAll()
		return refs, err
	case "retired-targets":
		refs, err := l.RetiredTargets()
		return refs, err
	case "indexed":
		idx, err := l.BuildIndex()
		if err != nil {
			return nil, err
		}
		refs, err := l.EnumerateAllIndexed(idx)
		return refs, err
	case "page-walk", "page":
		size := 1
		if op.PageSize != nil {
			size = *op.PageSize
		}
		scope, err := corpusScope(op.Scope)
		if err != nil {
			return nil, err
		}
		if op.Kind == "page" {
			_, err := l.Page(scope, op.Cursor, size)
			return nil, err
		}
		var all []store.RecordRef
		cursor := ""
		for i := 0; ; i++ {
			if i > 10000 {
				t.Fatal("pagination walk did not terminate")
			}
			page, err := l.Page(scope, cursor, size)
			if err != nil {
				return nil, err
			}
			all = append(all, page.Refs...)
			if page.Exhausted {
				return all, nil
			}
			cursor = page.NextCursor
		}
	case "index-divergence":
		idx, err := l.BuildIndex()
		if err != nil {
			return nil, err
		}
		if _, err := l.Persist(corpusDoc(t, op.Document)); err != nil {
			t.Fatalf("index-divergence mid-operation admission refused: %v", err)
		}
		_, err = l.EnumerateAllIndexed(idx)
		return nil, err
	default:
		t.Fatalf("unknown op kind %q in %s", op.Kind, cf.Fixture.ID)
	}
	return nil, nil
}

func corpusScope(scope string) (Scope, error) {
	if scope == "" || scope == "all" {
		return ScopeAll(), nil
	}
	return ScopeClass(scope)
}
