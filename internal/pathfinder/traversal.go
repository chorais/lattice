package pathfinder

import (
	"fmt"
	"sort"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Traversal of record (G-2, PF-TR-1 under PF-RIV-1).
//
// Traversal is depth-bounded deterministic breadth-first expansion over the
// participant structure of admissible FA-RELATIONSHIP records. A hop is
// admissible if and only if every one of the following holds, each disclosed
// in the traversal outcome:
//
//   - the relationship record resolves and is visible at access (B-7);
//   - its Relationship Acceptance State ranks at or above Accepted
//     (Proposed < Supposed < Accepted < Evidenced < Authorised <
//     Incontrovertible — the B-3 acceptance ranking of record);
//   - its Lifecycle is not Retirement (B-3 lifecycle of record);
//   - its Type is a member of the participation vocabulary of record
//     (PF-RIV-1); and, when a relationship-type filter is declared,
//     matches the declared filter;
//   - the destination participant resolves in the estate and is visible at
//     access (B-7).
//
// Traversal never revisits a node (deterministic closure, disclosed per
// discarded hop). A dead end — the frontier stops growing before the
// declared depth is exhausted — is a valid completion, never a failure
// (PF-NR3). Unbounded traversal is refused by design (PF-E105 beyond the
// depth bound of record).

// acceptanceRank is the B-3 Relationship Acceptance State ranking of record.
var acceptanceRank = map[string]int{
	"Proposed":         0,
	"Supposed":         1,
	"Accepted":         2,
	"Evidenced":        3,
	"Authorised":       4,
	"Incontrovertible": 5,
}

// TraversalRequest is a declared traversal request.
type TraversalRequest struct {
	StartID      string   // declared start node (FA-ASSERTION or FA-ENGRAM)
	Depth        int      // declared depth bound; required, 1..MaxTraversalDepth
	Types        []string // optional relationship-type filter (vocabulary values)
	CollectionID string   // optional membership boundary (PF-SV-1)
}

// Hop is one accepted traversal hop.
type Hop struct {
	Relationship store.RecordRef
	Rel          gen.Relationship
	From         store.RecordRef
	To           store.RecordRef
	Reason       string
}

// DiscardedHop is one rejected or discarded traversal candidate, disclosed
// with its reason — traversal explains continuation and termination with
// equal rigour.
type DiscardedHop struct {
	Relationship store.RecordRef
	From         store.RecordRef
	To           store.RecordRef
	Reason       string
}

// TraversalOutcome is the deterministic traversal result.
type TraversalOutcome struct {
	Start      store.RecordRef
	Depth      int
	Types      []string
	Collection string
	Visited    []store.RecordRef
	Hops       []Hop
	Discarded  []DiscardedHop
	DeadEnd    bool     // frontier stopped before the declared depth was exhausted
	DepthBound bool     // declared depth exhausted
	Denied     []string // content-free B-7 denials of relationship records
	Uncharted  []string // relationship records outside the ACCESS charter (consumed under B-3, disclosed)
}

// Validate checks the declared traversal request fail-closed (PF-E105).
func (r TraversalRequest) Validate() error {
	const op = "traverse"
	if r.StartID == "" {
		return newError(op, CodeInvalidQuery, "a declared start node is required — traversal never defaults its start")
	}
	if r.Depth < 1 {
		return newError(op, CodeInvalidQuery,
			fmt.Sprintf("declared depth %d is invalid — depth is a declared bound of at least 1; unbounded traversal is refused by design", r.Depth))
	}
	if r.Depth > MaxTraversalDepth {
		return newError(op, CodeInvalidQuery,
			fmt.Sprintf("declared depth %d exceeds the traversal depth bound of record (%d) — unbounded traversal is refused by design", r.Depth, MaxTraversalDepth))
	}
	for _, t := range r.Types {
		if canonicalRelationshipType(t) == "" {
			return newError(op, CodeUnknownRelationship,
				fmt.Sprintf("declared relationship-type filter value %q is outside the participation vocabulary of record (%s: %s)", t, RelationshipInterpretationVersion, VocabularyVersion))
		}
	}
	return nil
}

// Traverse executes the traversal of record over the estate.
func Traverse(st store.Store, vis *VisibilitySession, req TraversalRequest) (*TraversalOutcome, error) {
	const op = "traverse"
	if err := req.Validate(); err != nil {
		return nil, err
	}
	var boundary *CollectionSummary
	if req.CollectionID != "" {
		b, err := LoadCollection(st, vis, req.CollectionID)
		if err != nil {
			return nil, err
		}
		boundary = b
	}
	startRef, ok, err := resolveNode(st, req.StartID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, newError(op, CodeUnknownRecord,
			fmt.Sprintf("declared start node %q does not resolve in the estate as a traversal node (FA-ASSERTION or FA-ENGRAM)", req.StartID))
	}
	startDoc, err := retrieveHeldDoc(st, vis, startRef)
	if err != nil {
		return nil, err
	}
	_ = startDoc
	if boundary != nil && !boundary.IsMember(startRef) {
		return nil, newError(op, CodeScopeViolation,
			fmt.Sprintf("declared start node %s is not a member of the declared collection boundary %s (PF-SV-1); traversal narrows, never widens", startRef.String(), boundary.Ref.ID))
	}

	out := &TraversalOutcome{
		Start:      startRef,
		Depth:      req.Depth,
		Types:      req.Types,
		Collection: req.CollectionID,
	}

	relationships, err := loadRelationships(st, vis, out)
	if err != nil {
		return nil, err
	}
	filterSet := map[string]bool{}
	for _, t := range req.Types {
		filterSet[canonicalRelationshipType(t)] = true
	}

	visited := map[string]bool{startRef.String(): true}
	out.Visited = []store.RecordRef{startRef}
	frontier := []store.RecordRef{startRef}
	reachedBound := false
	for depth := 1; depth <= req.Depth; depth++ {
		var next []store.RecordRef
		sortRefSlice(frontier)
		for _, node := range frontier {
			for _, rel := range relationships {
				if rel.denied {
					continue
				}
				if !participantEquals(rel.rel.Participants, node) {
					continue
				}
				reason, ok := hopAdmissible(rel, filterSet)
				if !ok {
					out.Discarded = append(out.Discarded, DiscardedHop{
						Relationship: rel.ref,
						From:         node,
						Reason:       reason,
					})
					continue
				}
				others := otherParticipants(rel.rel.Participants, node)
				for _, to := range others {
					if visited[to.String()] {
						out.Discarded = append(out.Discarded, DiscardedHop{
							Relationship: rel.ref,
							From:         node,
							To:           to,
							Reason:       "participant already visited; traversal does not revisit (deterministic closure)",
						})
						continue
					}
					if boundary != nil && !boundary.IsMember(to) {
						out.Discarded = append(out.Discarded, DiscardedHop{
							Relationship: rel.ref,
							From:         node,
							To:           to,
							Reason:       fmt.Sprintf("destination outside the declared collection boundary %s (membership constraint, PF-SV-1)", boundary.Ref.ID),
						})
						continue
					}
					toDoc, err := retrieveHeldDoc(st, vis, to)
					if err != nil {
						if pe, ok := asPathfinderError(err); ok && pe.Code == CodeUnknownRecord {
							out.Discarded = append(out.Discarded, DiscardedHop{
								Relationship: rel.ref,
								From:         node,
								To:           to,
								Reason:       "destination does not resolve in the estate",
							})
							continue
						}
						if pe, ok := asPathfinderError(err); ok && pe.Code == CodeGovernanceRefusal {
							out.Discarded = append(out.Discarded, DiscardedHop{
								Relationship: rel.ref,
								From:         node,
								To:           to,
								Reason:       "destination not visible at access (B-7 denied; counted content-free)",
							})
							continue
						}
						return nil, fmt.Errorf("pathfinder: traversal destination evaluation for %s: %w", to.String(), err)
					}
					_ = toDoc
					visited[to.String()] = true
					out.Visited = append(out.Visited, to)
					next = append(next, to)
					out.Hops = append(out.Hops, Hop{
						Relationship: rel.ref,
						Rel:          rel.rel,
						From:         node,
						To:           to,
						Reason:       reason,
					})
				}
			}
		}
		if len(next) == 0 {
			if depth < req.Depth {
				out.DeadEnd = true
			}
			break
		}
		frontier = next
		if depth == req.Depth {
			reachedBound = true
		}
	}
	if reachedBound && len(out.Hops) > 0 {
		out.DepthBound = true
	}
	store.SortRecordRefs(out.Visited)
	sort.Slice(out.Hops, func(i, j int) bool { return hopLess(out.Hops[i], out.Hops[j]) })
	return out, nil
}

// hopLess orders hops deterministically: by relationship reference, then
// destination reference.
func hopLess(a, b Hop) bool {
	if a.Relationship.String() != b.Relationship.String() {
		return a.Relationship.String() < b.Relationship.String()
	}
	return a.To.String() < b.To.String()
}

// sortRefSlice is a thin deterministic wrapper over store ordering.
func sortRefSlice[S ~[]store.RecordRef](refs S) {
	store.SortRecordRefs(refs)
}

// relationshipRecord is one loaded relationship record with its
// participation determination.
type relationshipRecord struct {
	ref       store.RecordRef
	rel       gen.Relationship
	denied    bool // B-7 denied at access; counted content-free, never participates
	uncharted bool // no chartered ACCESS surface; consumed under B-3, disclosed
}

// loadRelationships enumerates, retrieves, evaluates and decodes every
// FA-RELATIONSHIP record in the estate in canonical order. A B-7 denial is
// recorded content-free and the record never participates in traversal. An
// uncharted record — the behaviour runtime charters no ACCESS surface for
// FA-RELATIONSHIP (closed behaviour set, ECOS-F:5:0 D-1) — is composed
// honestly: it participates under its own B-3 governance instruments
// (acceptance ranking, lifecycle, participation vocabulary), disclosed in
// the outcome, never silently treated as held or denied.
func loadRelationships(st store.Store, vis *VisibilitySession, out *TraversalOutcome) ([]relationshipRecord, error) {
	refs, err := st.Enumerate("FA-RELATIONSHIP")
	if err != nil {
		return nil, fmt.Errorf("pathfinder: enumerate FA-RELATIONSHIP: %w", err)
	}
	rels := make([]relationshipRecord, 0, len(refs))
	for _, ref := range refs {
		doc, rerr := st.Retrieve(ref)
		if rerr != nil {
			return nil, fmt.Errorf("pathfinder: retrieve %s: %w", ref.String(), rerr)
		}
		if oerr := vis.Observe(doc); oerr != nil {
			return nil, fmt.Errorf("pathfinder: corpus view build for %s: %w", ref.String(), oerr)
		}
		posture, everr := vis.EvaluatePosture(ref, doc)
		if everr != nil {
			return nil, everr
		}
		if posture == postureDenied {
			if out != nil {
				out.Denied = append(out.Denied, ref.String())
			}
			continue
		}
		rel, derr := decodeRecord[gen.Relationship](doc)
		if derr != nil {
			return nil, derr
		}
		rec := relationshipRecord{ref: ref, rel: rel}
		if posture == postureUncharted {
			rec.uncharted = true
			if out != nil {
				out.Uncharted = append(out.Uncharted, ref.String())
			}
		}
		rels = append(rels, rec)
	}
	sort.Slice(rels, func(i, j int) bool { return rels[i].ref.String() < rels[j].ref.String() })
	return rels, nil
}

// participantEquals reports whether the node is a participant of the
// relationship.
func participantEquals(participants []gen.RecordReference, node store.RecordRef) bool {
	for _, p := range participants {
		if p.TargetClass == node.Class && p.Identifier == node.ID {
			return true
		}
	}
	return false
}

// otherParticipants renders the participants other than the node, in
// canonical reference order.
func otherParticipants(participants []gen.RecordReference, node store.RecordRef) []store.RecordRef {
	var others []store.RecordRef
	for _, p := range participants {
		if p.TargetClass == node.Class && p.Identifier == node.ID {
			continue
		}
		others = append(others, store.RecordRef{Class: p.TargetClass, ID: p.Identifier})
	}
	store.SortRecordRefs(others)
	return others
}

// hopAdmissible evaluates the relationship-level admissibility rules and
// renders the continuation reason when admissible, the rejection reason when
// not.
func hopAdmissible(rel relationshipRecord, filterSet map[string]bool) (string, bool) {
	rank, ok := acceptanceRank[rel.rel.RelationshipAcceptanceState]
	if !ok {
		return fmt.Sprintf("relationship acceptance state %q is not a member of the acceptance ranking of record (B-3); hop refused", rel.rel.RelationshipAcceptanceState), false
	}
	if rank < acceptanceRank["Accepted"] {
		return fmt.Sprintf("relationship acceptance state %q ranks below Accepted (B-3 acceptance ranking); hop refused", rel.rel.RelationshipAcceptanceState), false
	}
	if rel.rel.Lifecycle == "Retirement" {
		return "relationship lifecycle is Retirement (B-3 lifecycle of record); hop refused", false
	}
	canonical := canonicalRelationshipType(rel.rel.Type)
	if canonical == "" {
		return fmt.Sprintf("relationship type %q is outside the participation vocabulary of record (%s); hop refused — reported, never silently traversed", rel.rel.Type, RelationshipInterpretationVersion), false
	}
	if len(filterSet) > 0 && !filterSet[canonical] {
		return fmt.Sprintf("relationship type %s (canonical %q) is outside the declared relationship-type filter", rel.rel.Type, canonical), false
	}
	return fmt.Sprintf("accepted: type %s (canonical %s), acceptance state %s, lifecycle %s (PF-RIV-1)",
		rel.rel.Type, canonical, rel.rel.RelationshipAcceptanceState, rel.rel.Lifecycle), true
}

// asPathfinderError unwraps a typed Pathfinder error.
func asPathfinderError(err error) (*Error, bool) {
	if pe, ok := err.(*Error); ok {
		return pe, true
	}
	return nil, false
}
