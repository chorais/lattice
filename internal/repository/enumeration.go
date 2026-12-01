package repository

import (
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// General Enumeration (GE-1..GE-14): class-agnostic, read-only,
// deterministic, provider-neutral listing over the certified per-class
// enumeration surface (GE-11 composition). General enumeration never
// evaluates queries and never carries predicates (GE-12): query evaluation
// remains outside the repository surface.
//
// Listing disclosure (GE-8, DEL-10): the state-bearing listing surfaces
// retirement explicitly — each reference is disclosed as active, retired
// (with its retiring tombstone) or itself a tombstone (with its target).
// Register posture is disclosed with every listing (RM-11); the register is
// never mutated (RM-12).

// Posture discloses the governing register posture of a listing (RM-11).
type Posture struct {
	// RegisterRevision is the register revision in force for the layer
	// (RM-3: sourced, never invented).
	RegisterRevision int
	// RegistryMode reports whether Registry Mode constrains admission.
	RegistryMode bool
}

// RefState discloses one enumerated reference with its retirement posture
// (GE-8, DEL-10).
type RefState struct {
	// Ref is the enumerated record reference.
	Ref store.RecordRef
	// Retired reports whether the record's chain identity is retired.
	Retired bool
	// RetiredBy names the tombstone that retired the chain (set when
	// Retired).
	RetiredBy store.RecordRef
	// TombstoneFor names the target this record retires (set when the
	// record is itself a retirement record).
	TombstoneFor store.RecordRef
}

// Listing is a canonical-order state-bearing enumeration with its
// governing register posture (RM-11).
type Listing struct {
	Refs    []RefState
	Posture Posture
}

// EnumerateAll lists every persisted record reference across all declared
// contract classes in canonical order (GE-1, GE-2). Composition composes
// over the certified per-class surface; classes the provider has not
// declared contribute nothing (GE-6) rather than failing the whole listing.
// An empty repository yields a legitimate empty listing (GE-7).
func (l *Layer) EnumerateAll() ([]store.RecordRef, error) {
	if !l.st.Capabilities().SupportsGeneralEnumeration {
		return nil, store.ET2(opEnumerate, "general enumeration capability not declared by provider")
	}
	all := make([]store.RecordRef, 0)
	for _, class := range gen.ContractClassIDs() {
		refs, err := l.st.Enumerate(class)
		if err != nil {
			if store.IsET2(err) {
				continue
			}
			return nil, err
		}
		all = append(all, refs...)
	}
	store.SortRecordRefs(all)
	return all, nil
}

// EnumerateClass lists the persisted record references of one contract
// class in canonical order: a validated passthrough to the certified
// per-class surface (GE-10: the primary path is always available).
func (l *Layer) EnumerateClass(class string) ([]store.RecordRef, error) {
	if err := store.ValidateEnumerationClass(class); err != nil {
		return nil, err
	}
	return l.st.Enumerate(class)
}

// EnumerateAllState lists every persisted reference with retirement
// disclosure (GE-8) and register posture (RM-11).
func (l *Layer) EnumerateAllState() (Listing, error) {
	g, err := l.graph()
	if err != nil {
		return Listing{}, err
	}
	return g.listing(l.Posture(), "")
}

// EnumerateClassState lists one class's references with retirement
// disclosure (GE-8) and register posture (RM-11).
func (l *Layer) EnumerateClassState(class string) (Listing, error) {
	if err := store.ValidateEnumerationClass(class); err != nil {
		return Listing{}, err
	}
	g, err := l.graph()
	if err != nil {
		return Listing{}, err
	}
	return g.listing(l.Posture(), class)
}

// RetiredTargets lists the retirement targets bound by persisted tombstones
// in canonical order (DEL-10 disclosure).
func (l *Layer) RetiredTargets() ([]store.RecordRef, error) {
	g, err := l.graph()
	if err != nil {
		return nil, err
	}
	targets := make([]store.RecordRef, 0, len(g.tombstoneFor))
	for _, tombstone := range sortedKeys(g.tombstoneFor) {
		targets = append(targets, g.tombstoneFor[tombstone])
	}
	store.SortRecordRefs(targets)
	return targets, nil
}

// listing derives a state-bearing listing from a resolved graph, optionally
// filtered to one class. graph() has already refused conflicted retirement
// and supersession cycles, so chain-root resolution cannot fail here.
func (g *graph) listing(posture Posture, class string) (Listing, error) {
	states := make([]RefState, 0, len(g.refs))
	for _, ref := range g.refs {
		if class != "" && ref.Class != class {
			continue
		}
		state := RefState{Ref: ref}
		if target, isTombstone := g.tombstoneFor[ref]; isTombstone {
			state.TombstoneFor = target
		} else {
			tombstone, retired, err := g.retiredBy(ref)
			if err != nil {
				return Listing{}, err
			}
			if retired {
				state.Retired = true
				state.RetiredBy = tombstone
			}
		}
		states = append(states, state)
	}
	return Listing{Refs: states, Posture: posture}, nil
}
