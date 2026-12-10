// LV-1 Lens Vocabulary Resolution verification suite (RL-1,
// AUTHORITY-ECOS-F-16-LRV2-LENS-REALISATION-01-RL1): declared vocabulary
// carriage resolves in declared order, a lens without declared vocabulary
// contributes no carriage entry (the structural-only posture of the recorded
// corpus is preserved byte-identically, RL1 §11), and every declared
// vocabulary failure is fail-closed.
package lens

import (
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

func vocabLens(id string, terms ...string) *Loaded {
	refs := make([]gen.RecordReference, 0, len(terms))
	for _, t := range terms {
		refs = append(refs, gen.RecordReference{TargetClass: VocabularyTermTargetClass, Identifier: t})
	}
	return &Loaded{Record: gen.Lens{Id: id, Vocabulary: refs}}
}

// TestLV1_ResolveDeclaredVocabulary — the resolved carriage is a canonical
// function of the declared records: one entry per vocabulary-carrying lens,
// terms in declared order, record order preserved.
func TestLV1_ResolveDeclaredVocabulary(t *testing.T) {
	records := []*Loaded{
		vocabLens("lens-governance", "authority", "stewardship", "lineage"),
		&Loaded{Record: gen.Lens{Id: "lens-iv-elevate"}}, // no declared vocabulary
		vocabLens("lens-operational", "recovery", "availability"),
	}
	vocab, err := ResolveVocabulary(records)
	if err != nil {
		t.Fatalf("resolve declared vocabulary: %v", err)
	}
	if len(vocab) != 2 {
		t.Fatalf("expected 2 carriage entries (the no-vocabulary lens contributes none), got %d: %+v", len(vocab), vocab)
	}
	if vocab[0].LensID != "lens-governance" || len(vocab[0].Terms) != 3 ||
		vocab[0].Terms[0] != "authority" || vocab[0].Terms[1] != "stewardship" || vocab[0].Terms[2] != "lineage" {
		t.Fatalf("governance carriage not resolved in declared order: %+v", vocab[0])
	}
	if vocab[1].LensID != "lens-operational" || len(vocab[1].Terms) != 2 {
		t.Fatalf("operational carriage not resolved as declared: %+v", vocab[1])
	}

	// Determinism (UR-F3 posture): identical records reproduce an identical
	// carriage.
	again, err := ResolveVocabulary(records)
	if err != nil {
		t.Fatalf("re-resolve declared vocabulary: %v", err)
	}
	if len(again) != len(vocab) {
		t.Fatalf("resolution is not deterministic: %d vs %d entries", len(vocab), len(again))
	}
	for i := range vocab {
		if vocab[i].LensID != again[i].LensID || len(vocab[i].Terms) != len(again[i].Terms) {
			t.Fatalf("resolution is not deterministic at entry %d", i)
		}
		for j := range vocab[i].Terms {
			if vocab[i].Terms[j] != again[i].Terms[j] {
				t.Fatalf("resolution is not deterministic at entry %d term %d", i, j)
			}
		}
	}
}

// TestLV1_EmptyCarriagePreserved — a lens corpus with no declared vocabulary
// resolves an empty carriage: the structural-only posture of every recorded
// lens run (RL1 §11 architecture protection).
func TestLV1_EmptyCarriagePreserved(t *testing.T) {
	vocab, err := ResolveVocabulary([]*Loaded{{Record: gen.Lens{Id: "lens-iv-elevate"}}})
	if err != nil {
		t.Fatalf("resolve no-vocabulary corpus: %v", err)
	}
	if len(vocab) != 0 {
		t.Fatalf("no-vocabulary corpus produced carriage entries: %+v", vocab)
	}
	if vocab, err := ResolveVocabulary(nil); err != nil || len(vocab) != 0 {
		t.Fatalf("nil corpus must resolve an empty carriage without error: %+v, %v", vocab, err)
	}
}

// TestLV1_FailClosed — every declared vocabulary failure is refused: a
// reference typed to any other target class, an empty declared term, and a
// nil loaded record are all VOCABULARY FAILUREs (never repaired, defaulted
// or silently dropped).
func TestLV1_FailClosed(t *testing.T) {
	cases := []struct {
		name    string
		records []*Loaded
	}{
		{
			name:    "wrong target class",
			records: []*Loaded{{Record: gen.Lens{Id: "lens-x", Vocabulary: []gen.RecordReference{{TargetClass: "FA-ASSERTION", Identifier: "authority"}}}}},
		},
		{
			name:    "empty declared term",
			records: []*Loaded{{Record: gen.Lens{Id: "lens-x", Vocabulary: []gen.RecordReference{{TargetClass: VocabularyTermTargetClass, Identifier: ""}}}}},
		},
		{
			name:    "nil loaded record",
			records: []*Loaded{nil},
		},
	}
	for _, tc := range cases {
		_, err := ResolveVocabulary(tc.records)
		if err == nil {
			t.Fatalf("%s: expected a fail-closed VOCABULARY FAILURE, got nil", tc.name)
		}
		if !store.IsET1(err) {
			t.Fatalf("%s: refusal is not a typed ET-1 structural refusal: %v", tc.name, err)
		}
	}
}
