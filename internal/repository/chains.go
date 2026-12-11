package repository

import (
	"fmt"

	"github.com/chorais/lattice/internal/store"
)

// Supersession-chain resolution: the current-view model (UPS-6, UPS-7).
//
// Chains are built from the declared binding field within one contract
// class. The current record of a chain is its tip: a record that no other
// record supersedes and that is not itself a retirement record. Retirement
// binds the chain identity (DEL-4): a tombstone naming any member retires
// the whole chain, and retired chains contribute no current records.
//
// Read-path corruption posture (INV-11-2, INV-11-3, fail closed): if the
// raw store surface carries two records claiming the same predecessor, or
// two retirement records binding the same chain identity, the layer refuses
// the read (F11-UPS-CONFLICT / F11-DEL-CONFLICT) rather than resolving
// arbitrarily. Raw admission prevents both shapes; detection on the read
// path keeps the invariant enforceable even over surfaces written outside
// the layer.

// ChainState discloses the lifecycle state of a supersession chain.
type ChainState string

const (
	// ChainActive: the chain has an active current record.
	ChainActive ChainState = "ACTIVE"
	// ChainRetired: the chain is retired by a tombstone (terminal).
	ChainRetired ChainState = "RETIRED"
)

// graph is the resolved supersession and retirement structure of the whole
// repository at read time. It is rebuilt per read (deterministic, INV-11-9;
// single-node O(n) scans, SI-1) and holds no layer state.
type graph struct {
	refs          []store.RecordRef
	docs          map[store.RecordRef][]byte
	successors    map[store.RecordRef][]store.RecordRef
	predecessorOf map[store.RecordRef]store.RecordRef
	tombstoneFor  map[store.RecordRef]store.RecordRef // tombstone ref -> target
	retiredByRoot map[store.RecordRef]store.RecordRef // chain root -> tombstone
}

// graph resolves the repository structure. Every document is retrieved
// through the certified store path, preserving retrieval revalidation
// (IDX-8).
func (l *Layer) graph() (*graph, error) {
	refs, err := l.EnumerateAll()
	if err != nil {
		return nil, err
	}
	g := &graph{
		refs:          refs,
		docs:          make(map[store.RecordRef][]byte, len(refs)),
		successors:    make(map[store.RecordRef][]store.RecordRef),
		predecessorOf: make(map[store.RecordRef]store.RecordRef),
		tombstoneFor:  make(map[store.RecordRef]store.RecordRef),
		retiredByRoot: make(map[store.RecordRef]store.RecordRef),
	}
	for _, ref := range refs {
		doc, err := l.st.Retrieve(ref)
		if err != nil {
			return nil, err
		}
		g.docs[ref] = doc
		if target, marked, err := retirementMarkerOf(doc, opCurrent); err != nil {
			return nil, err
		} else if marked {
			g.tombstoneFor[ref] = target
			continue
		}
		sups, err := supersedesRefs(doc, opCurrent, RuleUpdateConflict)
		if err != nil {
			return nil, err
		}
		for _, prior := range sups {
			if prior.Class != ref.Class {
				continue
			}
			g.predecessorOf[ref] = prior
			g.successors[prior] = append(g.successors[prior], ref)
		}
	}
	// INV-11-2 fail-closed read: at most one successor per predecessor.
	for prior, succs := range g.successors {
		if len(succs) > 1 {
			return nil, store.ET1(opCurrent, RuleUpdateConflict, supersedesField,
				fmt.Sprintf("%d stored records claim predecessor %s; supersession must be single-current (INV-11-2)", len(succs), prior.String()))
		}
	}
	// Cycle guard: a supersession cycle is raw-surface corruption.
	for ref := range g.docs {
		if _, err := g.root(ref); err != nil {
			return nil, err
		}
	}
	// INV-11-3 fail-closed read: at most one retirement per chain identity.
	for _, tombstone := range sortedKeys(g.tombstoneFor) {
		target := g.tombstoneFor[tombstone]
		root, err := g.root(target)
		if err != nil {
			return nil, err
		}
		if existing, bound := g.retiredByRoot[root]; bound && existing != tombstone {
			return nil, store.ET1(opCurrent, RuleRetireConflict, metadataField,
				fmt.Sprintf("retirement records %s and %s bind the same chain identity; retirement must be single-current (INV-11-3)", existing.String(), tombstone.String()))
		}
		g.retiredByRoot[root] = tombstone
	}
	return g, nil
}

// root walks the predecessor spine of ref to the chain root.
func (g *graph) root(ref store.RecordRef) (store.RecordRef, error) {
	seen := make(map[store.RecordRef]bool)
	current := ref
	for {
		if seen[current] {
			return store.RecordRef{}, store.ET1(opCurrent, RuleUpdateConflict, supersedesField,
				fmt.Sprintf("supersession cycle detected at %s (INV-11-2)", current.String()))
		}
		seen[current] = true
		prior, bound := g.predecessorOf[current]
		if !bound {
			return current, nil
		}
		current = prior
	}
}

// retiredBy resolves the tombstone retiring the chain identity containing
// ref, if any (DEL-4: retirement binds the identity).
func (g *graph) retiredBy(ref store.RecordRef) (store.RecordRef, bool, error) {
	root, err := g.root(ref)
	if err != nil {
		return store.RecordRef{}, false, err
	}
	tombstone, retired := g.retiredByRoot[root]
	return tombstone, retired, nil
}

// tipOf follows the successor spine of ref to the chain tip. The
// single-successor invariant is enforced during graph resolution.
func (g *graph) tipOf(ref store.RecordRef) store.RecordRef {
	current := ref
	for {
		succs := g.successors[current]
		if len(succs) == 0 {
			return current
		}
		current = succs[0]
	}
}

// CurrentRecords returns the active current records (chain tips) of one
// contract class in canonical order (UPS-7). Retirement records and
// retired chains contribute nothing. An undeclared or empty class yields a
// legitimate, deterministic empty set (GE-7).
func (l *Layer) CurrentRecords(class string) ([]store.RecordRef, error) {
	if err := store.ValidateEnumerationClass(class); err != nil {
		return nil, err
	}
	g, err := l.graph()
	if err != nil {
		return nil, err
	}
	current := make([]store.RecordRef, 0)
	for _, ref := range g.refs {
		if ref.Class != class {
			continue
		}
		if _, isTombstone := g.tombstoneFor[ref]; isTombstone {
			continue
		}
		if len(g.successors[ref]) > 0 {
			continue
		}
		if _, retired, err := g.retiredBy(ref); err != nil {
			return nil, err
		} else if retired {
			continue
		}
		current = append(current, ref)
	}
	store.SortRecordRefs(current)
	return current, nil
}

// CurrentOf resolves the current record of the chain containing ref
// (UPS-7). An absent record is ET-2 degradation, never success-shaped. A
// retired chain reports its tip with ChainRetired. The current record of a
// retirement record is the retirement record itself, disclosed as
// ChainRetired.
func (l *Layer) CurrentOf(ref store.RecordRef) (store.RecordRef, ChainState, error) {
	g, err := l.graph()
	if err != nil {
		return store.RecordRef{}, "", err
	}
	if _, present := g.docs[ref]; !present {
		return store.RecordRef{}, "", store.ET2(opCurrent, "record is not present: "+ref.String())
	}
	if _, isTombstone := g.tombstoneFor[ref]; isTombstone {
		return ref, ChainRetired, nil
	}
	tip := g.tipOf(ref)
	if _, retired, err := g.retiredBy(ref); err != nil {
		return store.RecordRef{}, "", err
	} else if retired {
		return tip, ChainRetired, nil
	}
	return tip, ChainActive, nil
}

// SpineOf discloses the supersession spine of ref: the chain's root-to-tip
// record sequence, inclusive of ref itself, together with the chain state
// (UPS-6/UPS-7 lineage disclosure). An absent record is ET-2 degradation,
// never success-shaped. A tombstone's spine is the tombstone itself,
// disclosed as ChainRetired. The spine is read-only lineage disclosure: it
// derives nothing, admits nothing and mutates nothing.
func (l *Layer) SpineOf(ref store.RecordRef) ([]store.RecordRef, ChainState, error) {
	g, err := l.graph()
	if err != nil {
		return nil, "", err
	}
	if _, present := g.docs[ref]; !present {
		return nil, "", store.ET2(opCurrent, "record is not present: "+ref.String())
	}
	if _, isTombstone := g.tombstoneFor[ref]; isTombstone {
		return []store.RecordRef{ref}, ChainRetired, nil
	}
	root, err := g.root(ref)
	if err != nil {
		return nil, "", err
	}
	spine := make([]store.RecordRef, 0, 4)
	for current := root; ; {
		spine = append(spine, current)
		succs := g.successors[current]
		if len(succs) == 0 {
			break
		}
		current = succs[0]
	}
	if _, retired, err := g.retiredBy(ref); err != nil {
		return nil, "", err
	} else if retired {
		return spine, ChainRetired, nil
	}
	return spine, ChainActive, nil
}

// sortedKeys returns the keys of a RecordRef-keyed map in canonical order.
func sortedKeys(m map[store.RecordRef]store.RecordRef) []store.RecordRef {
	keys := make([]store.RecordRef, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	store.SortRecordRefs(keys)
	return keys
}
