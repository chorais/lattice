package pathfinder

import (
	"fmt"

	"github.com/chorais/lattice/internal/store"
)

// Exploration of record (G-1 pathfinder explore, PF-EV-1).
//
// Exploration is the open-ended posture over the traversal engine of record:
// a seed concept is expanded outward through admissible relationships to a
// declared depth bound, and every discovered node carries its discovery
// reasoning — which relationship discovered it and why the hop was admitted.
// The exploration shares Traverse's admissibility rules, deterministic
// ordering, dead-end posture (PF-NR3: a frontier that stops growing is a
// valid completion, never a failure) and disclosure discipline; the only
// behavioural difference is the declared depth posture: exploration defaults
// its depth to two when undeclared, and the default is disclosed — the
// traversal surface itself never defaults (fail-closed posture, SP-5).

// DefaultExploreDepth is the disclosed exploration depth default: exploration
// defaults its depth to this value when undeclared, and the default is
// disclosed — never silent.
const DefaultExploreDepth = 2

// ExploreRequest is a declared exploration request.
type ExploreRequest struct {
	SeedID       string   // declared seed concept (FA-ASSERTION or FA-ENGRAM)
	Depth        int      // declared depth bound; 0 declares the disclosed default (2)
	Types        []string // optional relationship-type filter (vocabulary values)
	CollectionID string   // optional membership boundary (PF-SV-1)
}

// ExploreOutcome is the deterministic exploration result: the traversal
// outcome of record plus the exploration posture disclosures.
type ExploreOutcome struct {
	Seed           store.RecordRef
	Depth          int
	DepthDefaulted bool
	Collection     string
	Traversal      *TraversalOutcome
}

// Validate checks the declared exploration request fail-closed.
func (r ExploreRequest) Validate() error {
	const op = "explore"
	if r.SeedID == "" {
		return newError(op, CodeInvalidQuery, "a declared seed concept is required — exploration never defaults its seed")
	}
	if r.Depth < 0 || r.Depth > MaxTraversalDepth {
		return newError(op, CodeInvalidQuery,
			fmt.Sprintf("declared depth %d is invalid — exploration depth is 0 (declared default) or 1..%d; unbounded exploration is refused by design", r.Depth, MaxTraversalDepth))
	}
	for _, t := range r.Types {
		if canonicalRelationshipType(t) == "" {
			return newError(op, CodeUnknownRelationship,
				fmt.Sprintf("declared relationship-type filter value %q is outside the participation vocabulary of record (%s: %s)", t, RelationshipInterpretationVersion, VocabularyVersion))
		}
	}
	return nil
}

// Explore executes the exploration of record over the estate.
func Explore(st store.Store, vis *VisibilitySession, req ExploreRequest) (*ExploreOutcome, error) {
	const op = "explore"
	if err := req.Validate(); err != nil {
		return nil, err
	}
	depth := req.Depth
	defaulted := false
	if depth == 0 {
		depth = DefaultExploreDepth
		defaulted = true
	}
	out := &ExploreOutcome{
		Depth:          depth,
		DepthDefaulted: defaulted,
		Collection:     req.CollectionID,
	}
	t, err := Traverse(st, vis, TraversalRequest{
		StartID:      req.SeedID,
		Depth:        depth,
		Types:        req.Types,
		CollectionID: req.CollectionID,
	})
	if err != nil {
		if pe, ok := asPathfinderError(err); ok && pe.Code == CodeInvalidQuery {
			return nil, newError(op, pe.Code, pe.Detail)
		}
		return nil, err
	}
	out.Seed = t.Start
	out.Traversal = t
	return out, nil
}
