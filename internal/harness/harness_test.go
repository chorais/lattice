package harness

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// conformingStore mimics the provider contract behaviour the generated
// layer mandates: validate against the generated contract layer, fail
// closed ET-1 with the first contracted rule, byte-identical round trip.
type conformingStore struct {
	docs    map[string][]byte
	seq     int
	corrupt bool // corrupt retrieved bytes (round-trip test)
}

func newConformingStore(corrupt bool) *conformingStore {
	return &conformingStore{docs: map[string][]byte{}, corrupt: corrupt}
}

func (s *conformingStore) Capabilities() store.Capabilities { return store.Capabilities{} }

func (s *conformingStore) Persist(document []byte) (store.RecordRef, error) {
	ok, violations := gen.ValidateLatticeDocument(document)
	if !ok {
		rule := ""
		if len(violations) > 0 {
			rule = violations[0].Rule
		}
		return store.RecordRef{}, store.ET1("persist", rule, "", "structural non-conformance")
	}
	s.seq++
	ref := store.RecordRef{Class: "test", ID: fmt.Sprintf("id-%04d", s.seq)}
	s.docs[ref.String()] = append([]byte(nil), document...)
	return ref, nil
}

func (s *conformingStore) Retrieve(ref store.RecordRef) ([]byte, error) {
	doc, ok := s.docs[ref.String()]
	if !ok {
		return nil, store.ET2("retrieve", "record absent")
	}
	if s.corrupt {
		return append([]byte(nil), doc[:len(doc)-1]...), nil
	}
	return append([]byte(nil), doc...), nil
}

func (s *conformingStore) Exists(ref store.RecordRef) (bool, error) {
	_, ok := s.docs[ref.String()]
	return ok, nil
}

// Enumerate is not exercised by the conformance harness surfaces; the stub
// degrades explicitly (capability undeclared → ET-2, never success-shaped).
func (s *conformingStore) Enumerate(class string) ([]store.RecordRef, error) {
	return nil, store.ET2("enumerate", "enumeration not exercised by this harness stub")
}

// permissiveStore admits everything — the canonical equivalence breach.
type permissiveStore struct{ n int }

func (s *permissiveStore) Capabilities() store.Capabilities { return store.Capabilities{} }
func (s *permissiveStore) Persist(document []byte) (store.RecordRef, error) {
	s.n++
	return store.RecordRef{Class: "test", ID: fmt.Sprintf("id-%04d", s.n)}, nil
}
func (s *permissiveStore) Retrieve(ref store.RecordRef) ([]byte, error) {
	return []byte("not the persisted document"), nil
}
func (s *permissiveStore) Exists(ref store.RecordRef) (bool, error) { return true, nil }
func (s *permissiveStore) Enumerate(class string) ([]store.RecordRef, error) {
	return nil, store.ET2("enumerate", "enumeration not exercised by this harness stub")
}

// misclassifiedStore rejects conformant documents with a non-ET-1 error —
// the taxonomy breach.
type misclassifiedStore struct{}

func (s *misclassifiedStore) Capabilities() store.Capabilities { return store.Capabilities{} }
func (s *misclassifiedStore) Persist(document []byte) (store.RecordRef, error) {
	return store.RecordRef{}, store.ET2("persist", "explicit degradation used as rejection")
}
func (s *misclassifiedStore) Retrieve(ref store.RecordRef) ([]byte, error) {
	return nil, store.ET2("retrieve", "record absent")
}
func (s *misclassifiedStore) Exists(ref store.RecordRef) (bool, error) { return false, nil }
func (s *misclassifiedStore) Enumerate(class string) ([]store.RecordRef, error) {
	return nil, store.ET2("enumerate", "enumeration not exercised by this harness stub")
}

// misrulStore rejects with ET-1 but the wrong rule identity — the rule
// identity breach.
type misrulStore struct{}

func (s *misrulStore) Capabilities() store.Capabilities { return store.Capabilities{} }
func (s *misrulStore) Persist(document []byte) (store.RecordRef, error) {
	return store.RecordRef{}, store.ET1("persist", "E-UNDECLARED", "", "wrong rule identity")
}
func (s *misrulStore) Retrieve(ref store.RecordRef) ([]byte, error) {
	return nil, store.ET2("retrieve", "record absent")
}
func (s *misrulStore) Exists(ref store.RecordRef) (bool, error) { return false, nil }
func (s *misrulStore) Enumerate(class string) ([]store.RecordRef, error) {
	return nil, store.ET2("enumerate", "enumeration not exercised by this harness stub")
}

func testCorpus(t *testing.T) Corpus {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return Corpus{
		FixturesDir: filepath.Join(root, "tests", "fixtures", "generated"),
		IndexPath:   filepath.Join(root, "tests", "fixtures", "generated", "index_gen.yaml"),
	}
}

// countIndexExpectations counts the index entries expecting acceptance so
// corpus-split assertions track the generated corpus rather than a frozen
// constant.
func countIndexExpectations(t *testing.T) int {
	t.Helper()
	idx, err := loadIndex(testCorpus(t))
	if err != nil {
		t.Fatalf("load generated index: %v", err)
	}
	want := 0
	for _, entry := range idx {
		if entry.Expected == expectedAccepted {
			want++
		}
	}
	return want
}

func TestRunCorpusConformingProviderPasses(t *testing.T) {
	run, err := RunCorpus(testCorpus(t), "fake-conforming", func(string) (store.Store, error) {
		return newConformingStore(false), nil
	})
	if err != nil {
		t.Fatalf("RunCorpus: %v", err)
	}
	if !run.Pass {
		for _, r := range run.Results {
			if !r.Pass {
				t.Errorf("fixture %s failed: %s", r.File, r.Detail)
			}
		}
		t.Fatalf("run failed: %d/%d passed", run.Total-run.Failed, run.Total)
	}
	if run.Total != len(run.Results) || run.Total == 0 {
		t.Fatalf("corpus accounting broken: total=%d results=%d", run.Total, len(run.Results))
	}
	// Positive/negative split follows the generated index (it grows as
	// cohorts are realised, ECOS-F:4:1) rather than a frozen count.
	wantAccepted := countIndexExpectations(t)
	if run.Accepted != wantAccepted {
		t.Errorf("positive fixtures admitted = %d, want %d", run.Accepted, wantAccepted)
	}
	if run.Rejected != run.Total-wantAccepted {
		t.Errorf("negative fixtures rejected = %d, want %d", run.Rejected, run.Total-wantAccepted)
	}
	for _, r := range run.Results {
		if r.ByteIdentical != (r.Expected == expectedAccepted) {
			t.Errorf("%s: byte_identical=%v for expected=%s", r.File, r.ByteIdentical, r.Expected)
		}
		if r.Expected == expectedRejected && r.Provider.Class != string(store.ClassET1Structural) {
			t.Errorf("%s: rejection class %q, want ET-1", r.File, r.Provider.Class)
		}
	}
}

func TestRunCorpusPermissiveProviderFails(t *testing.T) {
	run, err := RunCorpus(testCorpus(t), "fake-permissive", func(string) (store.Store, error) {
		return &permissiveStore{}, nil
	})
	if err != nil {
		t.Fatalf("RunCorpus: %v", err)
	}
	if run.Pass {
		t.Fatal("permissive provider passed the corpus; equivalence breach undetected")
	}
	seen := 0
	for _, r := range run.Results {
		if r.Expected == expectedRejected && r.Pass {
			t.Errorf("%s: non-conformant fixture admitted by permissive provider", r.File)
		}
		if r.Expected == expectedRejected && !r.Pass {
			seen++
		}
	}
	if seen == 0 {
		t.Error("no rejection failures recorded against permissive provider")
	}
}

func TestRunCorpusMisclassifiedRejectionFails(t *testing.T) {
	run, err := RunCorpus(testCorpus(t), "fake-misclassified", func(string) (store.Store, error) {
		return &misclassifiedStore{}, nil
	})
	if err != nil {
		t.Fatalf("RunCorpus: %v", err)
	}
	if run.Pass {
		t.Fatal("ET-2-as-rejection provider passed; taxonomy breach undetected")
	}
	found := false
	for _, r := range run.Results {
		if r.Expected == expectedRejected && strings.Contains(r.Detail, "not ET-1") {
			found = true
		}
	}
	if !found {
		t.Error("taxonomy breach detail missing; no fixture flagged non-ET-1")
	}
}

func TestRunCorpusWrongRuleIdentityFails(t *testing.T) {
	run, err := RunCorpus(testCorpus(t), "fake-misrule", func(string) (store.Store, error) {
		return &misrulStore{}, nil
	})
	if err != nil {
		t.Fatalf("RunCorpus: %v", err)
	}
	if run.Pass {
		t.Fatal("wrong-rule provider passed; rule identity breach undetected")
	}
	found := false
	for _, r := range run.Results {
		if strings.Contains(r.Detail, "disagrees with validator rule") {
			found = true
		}
	}
	if !found {
		t.Error("rule identity divergence not reported")
	}
}

func TestRunCorpusByteCorruptionFails(t *testing.T) {
	run, err := RunCorpus(testCorpus(t), "fake-corrupt", func(string) (store.Store, error) {
		return newConformingStore(true), nil
	})
	if err != nil {
		t.Fatalf("RunCorpus: %v", err)
	}
	if run.Pass {
		t.Fatal("byte-corrupting round trip passed; preservation breach undetected")
	}
	for _, r := range run.Results {
		if r.Expected == expectedAccepted && !r.Pass {
			if !strings.Contains(r.Detail, "byte-identical") {
				t.Errorf("%s: unexpected detail %q", r.File, r.Detail)
			}
			return
		}
	}
	t.Error("positive fixture not flagged for non-byte-identical round trip")
}

func TestRunCorpusMissingCorpusErrors(t *testing.T) {
	_, err := RunCorpus(Corpus{FixturesDir: "missing", IndexPath: "missing"}, "x", func(string) (store.Store, error) {
		return newConformingStore(false), nil
	})
	if err == nil {
		t.Fatal("missing corpus did not error")
	}
}

func TestAgreeIdenticalRuns(t *testing.T) {
	corpus := testCorpus(t)
	a, err := RunCorpus(corpus, "filesystem", func(string) (store.Store, error) {
		return newConformingStore(false), nil
	})
	if err != nil {
		t.Fatalf("RunCorpus a: %v", err)
	}
	b, err := RunCorpus(corpus, "other", func(string) (store.Store, error) {
		return newConformingStore(false), nil
	})
	if err != nil {
		t.Fatalf("RunCorpus b: %v", err)
	}
	ok, detail := Agree(a, b)
	if !ok {
		t.Fatalf("equivalent runs reported divergence: %s", detail)
	}
}

func TestAgreeDetectsDivergence(t *testing.T) {
	corpus := testCorpus(t)
	a, err := RunCorpus(corpus, "filesystem", func(string) (store.Store, error) {
		return newConformingStore(false), nil
	})
	if err != nil {
		t.Fatalf("RunCorpus: %v", err)
	}
	b, err := RunCorpus(corpus, "permissive", func(string) (store.Store, error) {
		return &permissiveStore{}, nil
	})
	if err != nil {
		t.Fatalf("RunCorpus: %v", err)
	}
	ok, detail := Agree(a, b)
	if ok {
		t.Fatal("divergent runs reported as equivalent")
	}
	if detail == "" {
		t.Error("divergence detail is empty")
	}
	// Divergence against the generated-validator expectations is already
	// enforced inside RunCorpus; Agree compares runs, including the
	// validator surface it carries.
	if !strings.Contains(detail, "diverge") {
		t.Errorf("divergence detail should name the diverging surface: %q", detail)
	}
}

func TestAgreeCorpusSizeMismatch(t *testing.T) {
	corpus := testCorpus(t)
	a, err := RunCorpus(corpus, "a", func(string) (store.Store, error) {
		return newConformingStore(false), nil
	})
	if err != nil {
		t.Fatalf("RunCorpus: %v", err)
	}
	b := a
	b.Results = b.Results[:len(b.Results)-1]
	ok, detail := Agree(a, b)
	if ok {
		t.Fatal("size-mismatched runs reported as equivalent")
	}
	if !strings.Contains(detail, "corpus size differs") {
		t.Errorf("unexpected detail: %q", detail)
	}
}

func TestScratchRootIsFreshPerRun(t *testing.T) {
	var roots []string
	corpus := testCorpus(t)
	for i := 0; i < 2; i++ {
		_, err := RunCorpus(corpus, "fs-rootcheck", func(root string) (store.Store, error) {
			// Fail the run if the root already contains provider state.
			entries, err := os.ReadDir(root)
			if err != nil {
				return nil, err
			}
			if len(entries) != 0 {
				return nil, errors.New("scratch root not fresh")
			}
			roots = append(roots, root)
			return newConformingStore(false), nil
		})
		if err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
	}
	if len(roots) != 2 {
		t.Fatalf("opener invoked %d times, want 2", len(roots))
	}
}
