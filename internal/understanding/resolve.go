package understanding

import (
	"fmt"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
)

// Registry Seam consumption (ECOS-F:8:7 D-1, adopted as the governing
// F:8 Seam-consumption baseline): an Understanding Artefact resolves
// exclusively through the Registry Seam under regime RG-1 (exact). This
// module adds no resolution pathway, no cached resolution state, no
// persisted locator and no second route: the seam is consumed as certified
// (ADR-0153 D-7 no silent fallback; D-5 exactness; outcomes are conditions,
// never records).

// Resolver is the Understanding-side Registry Seam consumption surface over
// a constructed seam. It realises the resolution obligations for the class:
// typed reference resolution (R-C1..R-C6 linkage, B-4/IP-2) and class
// designation resolution, both exclusively through the seam.
type Resolver struct {
	seam *registryseam.Seam
}

// NewResolver constructs the consumption surface over a constructed seam.
// The seam must be the local seam constructed from register authority; no
// alternative resolution source exists.
func NewResolver(s *registryseam.Seam) (*Resolver, error) {
	if s == nil {
		return nil, store.ET1("new", "", "", "seam must not be nil; resolution occurs exclusively through the Registry Seam")
	}
	return &Resolver{seam: s}, nil
}

// Resolve resolves a designation through the Registry Seam. Resolution
// failures are the seam's typed failures carried verbatim — FF-4 is the only
// reachable resolution failure class in the local seam (seam.go: FF-3 is
// structurally unreachable; revision divergence is a construction refusal).
// The outcome is a condition, never a record: nothing is persisted, no
// resolution state is cached and no authority is conferred by resolution
// (a designation is a name that references authority, never confers it —
// ADR-0152).
func (r *Resolver) Resolve(target string) (registryseam.Outcome, error) {
	outcome, err := r.seam.Resolve(target)
	if err != nil {
		// The seam's typed failures are values, safe to surface verbatim;
		// no retry-through-fallback exists (ADR-0153 D-7).
		return registryseam.Outcome{}, err
	}
	return outcome, nil
}

// ResolveReference resolves a carried record reference's target class
// designation through the Registry Seam. The reference must be
// boundary-preserving before it may resolve: typed (an L2 reference over an
// L1 identity) and locator-free (no persisted locator — INV-8-20). An
// untyped or locator-carrying reference is refused typed at the crossing
// (BV-6; IX-5) — such forms never resolve (ECOS-F:8:7 D-1 §5: ambiguity
// cannot resolve successfully).
func (r *Resolver) ResolveReference(ref gen.RecordReference) (registryseam.Outcome, error) {
	if ref.TargetClass == "" || ref.Identifier == "" {
		return registryseam.Outcome{}, store.ET1("resolve", "", "",
			"BV-6 (IX-5): reference is not an L2 reference over an L1 identity; untyped linkage never resolves (INV-8-18)")
	}
	if isDiscoveryExpression(ref.Identifier) {
		return registryseam.Outcome{}, store.ET1("resolve", "", "",
			"BV-6 (IX-5): reference identifier is a discovery expression form; persisted discovery expressions never resolve (INV-8-19)")
	}
	if ref.Locator != nil {
		return registryseam.Outcome{}, store.ET1("resolve", "", "",
			"BV-6 (IX-5): reference carries a persisted locator; locator-bearing linkage never resolves (INV-8-20)")
	}
	return r.Resolve(ref.TargetClass)
}

// ResolveIdentity resolves an Understanding Artefact's identity rendering
// (ecos/understanding/<name>@<version>) — the designation form carried by
// typed references to the artefact (IP-2). Resolution is exact: no wildcard,
// no case folding, no scope widening.
func (r *Resolver) ResolveIdentity(id Identity) (registryseam.Outcome, error) {
	return r.Resolve(id.String())
}

// AmbiguityNote carries the seam's structural-ambiguity guarantee for
// certification surfaces: duplicate knowledge schemes and mode/scheme
// collisions are refused at seam construction, so no resolution can ever
// silently pick between competing candidates (ADR-0153 D-4). Within this
// class's consumption, ambiguity is therefore structurally eliminated, not
// resolved — AC-8-7-3 holds by construction.
const AmbiguityNote = "AC-8-7-3: ambiguity cannot resolve successfully — duplicate schemes and mode/scheme collisions are refused at seam construction (ADR-0153 D-4); there is no ambiguous resolution outcome to classify"

// FF4Only carries the reachable-failure-class guarantee: FF-4 is the only
// resolution failure class reachable through the local seam; FF-3 is
// structurally unreachable (the consulted register is verified against the
// pinned revision at construction). Revision divergence is a construction
// concern, never a runtime resolution outcome (ECOS-F:8:7 RF-2).
const FF4Only = "FF-4 is the only reachable resolution failure class; FF-3 is structurally unreachable at Revision 17 (construction-refused drift)"

// Verbatim carries the seam failure formatting for evidence surfaces.
func Verbatim(f *registryseam.Failure) string {
	return fmt.Sprintf("kind=%s ff=%s rule=%s target=%s detail=%s", f.Kind, f.FFClass, f.Rule, f.Target, f.Detail)
}
