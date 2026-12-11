package registry

// Registry Resolve (AUTHORITY-ECOS-F-17-WS-G-REGISTRY-RESOLVE-IMPLEMENTATION-01;
// RR-1..RR-7): deterministic resolution of registry entries into
// authoritative registry targets — the final RegistryHub Phase-1 capability.
//
// Resolve means: given an identifier, determine the authoritative registry
// target. It is not Search, not Discovery, not inference and not
// recommendation (RR-6): no Resolve path introduces Pathfinder behaviour,
// expansion, ranking or candidate generation. Ambiguity fails closed with an
// explicit structured verdict and a sorted candidate disclosure — a silent
// winner is prohibited (CE-2 discipline).
//
// Identifier grammar (RR-1, verbatim — no trimming, no inference):
//
//	CLASS/ID  qualified — exactly one separator, both segments non-empty,
//	          the class declared (RM-2 read path).
//	ID        bare — no separator, non-empty.
//	otherwise invalid — typed ET-1 (F14-1-RESOLVE-IDENTIFIER); an invalid
//	          identifier cannot produce a resolution posture.
//
// Verdict model (RR-1): INVALID is a typed ET-1 refusal (grammar,
// undeclared class, out-of-scope class). NOT_FOUND and AMBIGUOUS are
// structured, definitive verdicts carried on ResolveResult — they are
// honest resolution outcomes, not errors. This is a documented divergence
// from Query (whose absent reference is ET-2): Query performs an exact
// reference lookup, while Resolve performs identifier classification, where
// "no target" and "no unique target" are determinate classification
// outcomes of the operation itself.
//
// Found posture (RR-3, RR-4): mirrors Query exactly — tip and chain state
// from CurrentOf, retirement disclosure from the canonical listing, lineage
// from SpineOf (root→tip), and document materialisation only where the
// current record is meaningful current truth (active tip, or the named
// reference is itself the tombstone). Revision disclosure is carried on
// every result (SP-4/RM-1).
//
// Deprecated determination (RR-3): the registry lifecycle declares no
// separate deprecated state. The terminal postures are superseded-interior
// (disclosed via Superseded with the current tip) and retired (disclosed via
// State/RetiredBy with the tombstone); a resolved tombstone reference
// discloses itself as current truth of the retirement act. Resolution
// discloses posture; it never serves stale content as current truth.

import (
	"fmt"
	"strings"

	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// ResolveVerdict classifies the outcome of a Resolve operation.
type ResolveVerdict string

const (
	// ResolveFound: exactly one authoritative target resolved.
	ResolveFound ResolveVerdict = "FOUND"
	// ResolveNotFound: the identifier matches no registry target.
	ResolveNotFound ResolveVerdict = "NOT_FOUND"
	// ResolveAmbiguous: the identifier matches more than one target; no
	// silent winner is selected (CE-2).
	ResolveAmbiguous ResolveVerdict = "AMBIGUOUS"
)

// RuleResolveIdentifier: an identifier that does not satisfy the resolve
// grammar is structural non-conformance.
const RuleResolveIdentifier = "F14-1-RESOLVE-IDENTIFIER"

// ResolveResult discloses the outcome of one Resolve operation. Register
// Revision is disclosed on every verdict (SP-4/RM-1). For FOUND: Ref is the
// resolved target, State/Current/RetiredBy/TombstoneFor mirror the Query
// posture, Superseded reports a resolved interior record, Lineage is the
// root→tip spine, and Document/DerivedFrom materialise only under the Query
// current-truth rule. For AMBIGUOUS: Candidates is the sorted competing
// target set and no document is materialised. For NOT_FOUND: posture fields
// remain zero — a definitive outcome without content.
type ResolveResult struct {
	Identifier       string
	Verdict          ResolveVerdict
	RegisterRevision int
	Ref              store.RecordRef
	State            repository.ChainState
	Current          store.RecordRef
	Superseded       bool
	RetiredBy        store.RecordRef
	TombstoneFor     store.RecordRef
	Candidates       []store.RecordRef
	Lineage          []store.RecordRef
	DerivedFrom      []store.RecordRef
	Document         []byte
}

// Resolve resolves one registry identifier to its authoritative target
// (RR-1). Replay requirement (RR-4): equivalent inputs produce equivalent
// resolution outputs — the operation reads canonical listing order and
// deterministic posture only; it holds no mutable state and consults no
// wall clock, randomness or environment.
func (r *Registry) Resolve(identifier string) (ResolveResult, error) {
	return r.resolve(identifier, nil)
}

// resolve is the shared resolution path; scoped carries the family view for
// scope-constrained resolution (nil for the unscoped surface).
func (r *Registry) resolve(identifier string, scoped *FamilyRegistry) (ResolveResult, error) {
	const (
		sep  = "/"
		rule = RuleResolveIdentifier
	)
	if identifier == "" {
		return ResolveResult{}, store.ET1(opRegistry, rule, "identifier",
			"resolve identifier is empty; expected CLASS/ID or ID")
	}
	parts := strings.Split(identifier, sep)
	switch {
	case len(parts) == 1:
		// Bare identifier: candidates from the whole register, or from the
		// family's declared scope when scoped (scope constrains, never
		// empowers — REG-6/REG-7).
		return r.resolveBare(identifier, scoped)
	case len(parts) == 2:
		if parts[0] == "" || parts[1] == "" {
			return ResolveResult{}, store.ET1(opRegistry, rule, "identifier",
				fmt.Sprintf("resolve identifier %q has an empty class or identifier segment; expected CLASS/ID", identifier))
		}
		if scoped != nil {
			if err := scoped.requireScope(parts[0]); err != nil {
				return ResolveResult{}, err
			}
		} else if err := requireDeclaredClass(parts[0]); err != nil {
			return ResolveResult{}, err
		}
		return r.resolveQualified(store.RecordRef{Class: parts[0], ID: parts[1]}, identifier)
	default:
		return ResolveResult{}, store.ET1(opRegistry, rule, "identifier",
			fmt.Sprintf("resolve identifier %q carries more than one class separator; expected CLASS/ID or ID", identifier))
	}
}

// resolveQualified resolves a fully qualified reference. An absent target is
// the definitive NOT_FOUND verdict (not an error): Resolve classifies, it
// does not infer.
func (r *Registry) resolveQualified(ref store.RecordRef, identifier string) (ResolveResult, error) {
	present, err := r.layer.Store().Exists(ref)
	if err != nil {
		return ResolveResult{}, err
	}
	if !present {
		return ResolveResult{Identifier: identifier, Verdict: ResolveNotFound, RegisterRevision: RegisterRevision}, nil
	}
	return r.foundPosture(ref, identifier)
}

// resolveBare classifies a bare identifier over the candidate population:
// every declared class for the unscoped surface, the family's declared
// classes only for a scoped view. Zero matches is NOT_FOUND; more than one
// match is AMBIGUOUS with the sorted competing set disclosed; exactly one
// match resolves.
func (r *Registry) resolveBare(identifier string, scoped *FamilyRegistry) (ResolveResult, error) {
	listing, err := r.layer.EnumerateAllState()
	if err != nil {
		return ResolveResult{}, err
	}
	var scopedSet map[string]struct{}
	if scoped != nil {
		scopedSet = make(map[string]struct{})
		for _, class := range FamilyClasses(scoped.family) {
			scopedSet[class] = struct{}{}
		}
	}
	matches := make([]store.RecordRef, 0)
	for _, rs := range listing.Refs {
		if rs.Ref.ID != identifier {
			continue
		}
		if scopedSet != nil {
			if _, inScope := scopedSet[rs.Ref.Class]; !inScope {
				continue
			}
		}
		matches = append(matches, rs.Ref)
	}
	// The canonical listing is already in sorted order; matches preserve it.
	switch len(matches) {
	case 0:
		return ResolveResult{Identifier: identifier, Verdict: ResolveNotFound, RegisterRevision: RegisterRevision}, nil
	case 1:
		return r.foundPosture(matches[0], identifier)
	default:
		return ResolveResult{
			Identifier:       identifier,
			Verdict:          ResolveAmbiguous,
			RegisterRevision: RegisterRevision,
			Candidates:       matches,
		}, nil
	}
}

// foundPosture builds the FOUND posture for a present reference, mirroring
// Query: tip/state from CurrentOf, retirement disclosure from the canonical
// listing, lineage from SpineOf, and document materialisation only where the
// current record is meaningful current truth.
func (r *Registry) foundPosture(ref store.RecordRef, identifier string) (ResolveResult, error) {
	listing, err := r.layer.EnumerateAllState()
	if err != nil {
		return ResolveResult{}, err
	}
	result := ResolveResult{
		Identifier:       identifier,
		Verdict:          ResolveFound,
		RegisterRevision: RegisterRevision,
		Ref:              ref,
	}
	for _, rs := range listing.Refs {
		if rs.Ref != ref {
			continue
		}
		result.RetiredBy = rs.RetiredBy
		result.TombstoneFor = rs.TombstoneFor
		break
	}
	tip, state, err := r.layer.CurrentOf(ref)
	if err != nil {
		return ResolveResult{}, err
	}
	result.State = state
	result.Current = tip
	result.Superseded = ref != tip && result.TombstoneFor == (store.RecordRef{})
	spine, _, err := r.layer.SpineOf(ref)
	if err != nil {
		return ResolveResult{}, err
	}
	result.Lineage = spine
	// Query materialisation rule: an active tip, or a tombstone (whose
	// current record is itself). A retired chain resolves to its tip posture
	// without serving retired content as current.
	if state == repository.ChainActive || result.TombstoneFor != (store.RecordRef{}) {
		doc, err := r.layer.Store().Retrieve(tip)
		if err != nil {
			return ResolveResult{}, err
		}
		result.Document = doc
		derived, err := derivedLineageOf(doc)
		if err != nil {
			return ResolveResult{}, err
		}
		result.DerivedFrom = derived
	}
	return result, nil
}

// resolveEnvelopeShape is the disclosure-only lineage extraction shape. It
// mirrors the ParseEnvelope posture: shape extraction, never conformance
// validation — conformance remains the generated validator's exclusive
// authority (ADR-0140 D-5).
type resolveEnvelopeShape struct {
	Object struct {
		DerivedFrom []resolveWireRef `yaml:"Derived From"`
	} `yaml:"object"`
}

// resolveWireRef is the wire form of a typed reference: exactly the
// {target_class, identifier} mapping (INV-9-L6: no persisted locator).
type resolveWireRef struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
}

// derivedLineageOf extracts the Derived From lineage of a materialised
// record document. Disclosure-only: an absent lineage surface yields an
// empty (never nil-shaped-conclusive) set, and the extraction never asserts
// conformance of the reference set — that remains the generated validator's
// authority. A document that cannot be parsed as an envelope is refused
// typed (fail closed): lineage cannot be honestly disclosed from an
// unparseable shape.
func derivedLineageOf(doc []byte) ([]store.RecordRef, error) {
	var shape resolveEnvelopeShape
	if err := yaml.Unmarshal(doc, &shape); err != nil {
		return nil, store.ET1(opRegistry, RuleClass, "document",
			"record document is not parseable YAML; lineage cannot be disclosed: "+err.Error())
	}
	refs := make([]store.RecordRef, 0, len(shape.Object.DerivedFrom))
	for _, ref := range shape.Object.DerivedFrom {
		if ref.TargetClass == "" || ref.Identifier == "" {
			return nil, store.ET1(opRegistry, RuleClass, "Derived From",
				"lineage reference is not a typed reference over an L1 identity (INV-9-L6)")
		}
		refs = append(refs, store.RecordRef{Class: ref.TargetClass, ID: ref.Identifier})
	}
	return refs, nil
}
