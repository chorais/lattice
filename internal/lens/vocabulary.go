// Lens Vocabulary Resolution — the RL-1 runtime realisation of declared lens
// vocabulary carriage (AUTHORITY-ECOS-F-16-LRV2-LENS-REALISATION-01-RL1 §2
// RL-1; ADDENDUM-01 §2/§5), placed in the runtime per RL1-D2 decision D-L1:
// lens vocabulary semantics are a runtime concern, not a harness concern.
//
// The FA-LENS contract has always carried Vocabulary ([]RecordReference,
// DG-08 DP-ID-A), validated structurally only; the disclosed gap (lens.go,
// WS-C-2-D8 lineage) was that the field "has no WS-C-2 surface and cannot
// arise". RL-1 closes that gap at the runtime layer: a declared lens record
// may now carry a declared vocabulary term set, and this package resolves it
// into runtime vocabulary carriage that generation consumes as an actual
// understanding input (the lens equivalent of the PC-02 PI-1..PI-5 posture).
//
// Fail-closed posture: every declared vocabulary reference must be typed to
// the declared vocabulary-term target class and carry a non-empty declared
// term identifier. A lens record with no declared Vocabulary produces no
// carriage entry — the structural-only posture of every recorded lens run is
// preserved byte-identically (RL1 §11 architecture protection: present
// conditioning without lens vocabulary is unchanged).
//
// The carriage is a condition, never a record: resolution performs no store
// reads or writes of its own and mints no record fields (the WS-C-2
// discipline carried forward; register revision 18 standing rule). It is
// deterministic (UR-F3 posture): the resolved carriage is a canonical
// function of the declared lens records — vocabulary order and term order
// are exactly the declared order, never re-ordered or de-duplicated.
package lens

import (
	"fmt"

	"github.com/chorais/lattice/internal/store"
)

// VocabularyTermTargetClass is the declared target class of a lens
// vocabulary term reference. A vocabulary term is not a record: it is a
// declared conditioning designation carried on the lens record of record.
// The dedicated target class keeps the declaration explicit and refuses any
// accidental confusion with persisted-record linkage (INV-8-20 posture:
// vocabulary references carry no locator and never resolve to a record).
const VocabularyTermTargetClass = "FA-LENS-VOCABULARY"

// LensVocabulary is the resolved runtime vocabulary carriage of one declared
// lens record: the lens identity of record and its declared vocabulary terms
// in declared order. It is a declared generation input (carried on
// generation.Conditioning), never a derived or inferred posture.
type LensVocabulary struct {
	// LensID is the declared identity of the lens record that carries the
	// vocabulary — the attribution of record for the carriage.
	LensID string
	// Terms are the declared vocabulary terms in declared order. The order is
	// consumed exactly as declared: it is part of the deterministic carriage
	// and of every replayed derivation over it.
	Terms []string
}

// ResolveVocabulary resolves the declared vocabulary of the given loaded lens
// records into runtime vocabulary carriage, in declared record order. A
// record with no declared Vocabulary contributes no carriage entry (the
// structural-only posture of the recorded corpus is preserved); a record
// with declared vocabulary contributes exactly one entry carrying its terms
// in declared order.
//
// Refusals are fail-closed (RL1 §13 posture): a vocabulary reference typed to
// any other target class, or carrying an empty declared term, is a VOCABULARY
// FAILURE — the declared carriage is consumed exactly as declared, never
// repaired, defaulted or silently dropped.
func ResolveVocabulary(records []*Loaded) ([]LensVocabulary, error) {
	const op = "resolve-vocabulary"
	vocabularies := make([]LensVocabulary, 0, len(records))
	for _, record := range records {
		if record == nil {
			return nil, store.ET1(op, "", "Lens",
				"lens vocabulary resolution requires a loaded lens record — a nil record is a binding failure and is refused (VOCABULARY FAILURE)")
		}
		declared := record.Record.Vocabulary
		if len(declared) == 0 {
			continue
		}
		terms := make([]string, 0, len(declared))
		for i, ref := range declared {
			if ref.TargetClass != VocabularyTermTargetClass {
				return nil, store.ET1(op, "", "Vocabulary", fmt.Sprintf("lens %s vocabulary reference %d declares target class %q; a declared vocabulary term must be typed to %s — the declared carriage is consumed exactly as declared, never repaired or coerced (VOCABULARY FAILURE; DG-08 DP-ID-A)",
					record.Record.Id, i+1, ref.TargetClass, VocabularyTermTargetClass))
			}
			if !trimNonEmpty(ref.Identifier) {
				return nil, store.ET1(op, "", "Vocabulary", fmt.Sprintf("lens %s vocabulary reference %d declares an empty term identifier — a declared vocabulary term must be non-empty (VOCABULARY FAILURE; DG-08 DP-ID-A)",
					record.Record.Id, i+1))
			}
			terms = append(terms, ref.Identifier)
		}
		vocabularies = append(vocabularies, LensVocabulary{LensID: record.Record.Id, Terms: terms})
	}
	return vocabularies, nil
}
