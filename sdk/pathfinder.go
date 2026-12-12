// Pathfinder SDK surface (P3-2 Operator Surface Completion,
// AUTHORITY-ECOS-F-17-WS-G-OPERATOR-SURFACES-SERVICES-REALISATION-01).
// Strictly read-only: Collections, Traverse, Explore, SurveyRelationships
// and Explain close the CLI↔SDK parity gaps of record (P3-6). Discovery
// doctrine of record is preserved without amendment: Pathfinder performs
// candidate identification and presentation only — Discovery Influence
// remains NOT ESTABLISHED (P3T-6), and nothing here searches, expands,
// recommends, infers or discovers beyond the accepted Pathfinder semantics.
//
// Every exported type is an SDK-declared pure-data mirror of the accepted
// internal contract structures (SDK-C4); internal types never appear in
// exported signatures (AC-SDK-R7). Denied and uncharted relationship records
// are disclosed content-free exactly as the command surface discloses them —
// never silently dropped.
package sdk

import (
	"fmt"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/pathfinder"
	"github.com/chorais/lattice/internal/store"
)

// Collection is the SDK pure-data mirror of the FA-COLLECTION contract
// surface.
type Collection struct {
	Id                string
	Name              string
	Description       string
	Purpose           string
	Scope             string
	Stewardship       map[string]any
	GovernanceProfile map[string]any
	VisibilityPolicy  map[string]any
	BehaviourDefaults map[string]any
	MembershipRules   string
	Lifecycle         string
	Lineage           map[string]any
	Metadata          map[string]any
}

// CollectionMember discloses one collection member entry.
type CollectionMember struct {
	Class          string
	ID             string
	MembershipType string
}

// CollectionSummary discloses one enumerated collection with its declared
// members.
type CollectionSummary struct {
	Ref        RecordRef
	Collection Collection
	Members    []CollectionMember
}

// TraversalRequest is a declared traversal request. Depth is a declared
// bound of at least 1 (1..pathfinder.MaxTraversalDepth); unbounded traversal
// is refused by design.
type TraversalRequest struct {
	StartID      string
	Depth        int
	Types        []string
	CollectionID string
}

// TraversalHop is one accepted traversal hop with its full relationship
// disclosure and the admission reason of record.
type TraversalHop struct {
	Relationship RecordRef
	Rel          Relationship
	From         RecordRef
	To           RecordRef
	Reason       string
}

// DiscardedHop is one rejected or discarded traversal candidate, disclosed
// with its reason — traversal explains continuation and termination with
// equal rigour.
type DiscardedHop struct {
	Relationship RecordRef
	From         RecordRef
	To           RecordRef
	Reason       string
}

// TraversalOutcome is the deterministic traversal result: every hop, every
// rejection, every content-free denial and every uncharted relationship is
// disclosed.
type TraversalOutcome struct {
	Start      RecordRef
	Depth      int
	Types      []string
	Collection string
	Visited    []RecordRef
	Hops       []TraversalHop
	Discarded  []DiscardedHop
	DeadEnd    bool // frontier stopped before the declared depth was exhausted
	DepthBound bool // declared depth exhausted
	Denied     []string
	Uncharted  []string
}

// ExploreRequest is a declared open-ended exploration request. Depth 0
// declares the disclosed default of two (DefaultExploreDepth posture of the
// command surface).
type ExploreRequest struct {
	SeedID       string
	Depth        int
	Types        []string
	CollectionID string
}

// ExploreOutcome is the deterministic exploration result: the seed, the
// depth actually executed (with defaulting disclosed) and the traversal it
// executed.
type ExploreOutcome struct {
	Seed           RecordRef
	Depth          int
	DepthDefaulted bool
	Collection     string
	Traversal      *TraversalOutcome
}

// SurveyedRelationship discloses one surveyed relationship with the
// surveyed node's participation role rendering and its canonical
// vocabulary posture (empty Canonical when the declared type is outside the
// participation vocabulary of record).
type SurveyedRelationship struct {
	Ref         RecordRef
	Rel         Relationship
	Role        string
	Canonical   string
	Explanation string
}

// RelationshipGroup discloses one relationship-type group of a survey.
type RelationshipGroup struct {
	// Type is the canonical vocabulary entry, or the literal declared type
	// when outside the vocabulary.
	Type string
	// Outside records that the group's type is outside the participation
	// vocabulary of record.
	Outside bool
	// Relationships are the group's surveyed relationships in deterministic
	// order.
	Relationships []SurveyedRelationship
}

// RelationshipSurvey is the relationship survey of one target node: grouped
// relationships, content-free B-7 denials of relationship records, and
// relationship records outside the ACCESS charter consumed under their own
// B-3 instruments (disclosed, never silent). Filtered relationships are
// disclosed as the ShownCount/TotalCount delta, never silently dropped.
type RelationshipSurvey struct {
	Target     RecordRef
	Groups     []RelationshipGroup
	Denied     []string
	Uncharted  []string
	TotalCount int
	ShownCount int
}

// DiscoveryRecord is the SDK pure-data mirror of the FD-DISCOVERY-RESULT-
// RECORDS contract surface.
type DiscoveryRecord struct {
	Id                    string
	RequestLinkage        *Reference
	ResultReferences      []Reference
	RankingStrategy       *Reference
	VisibilityContext     map[string]any
	MaterialisationPolicy string
	Expiry                map[string]any
	Provenance            map[string]any
}

// ExplainSession is the deterministic explanation of one discovery session
// record: scope, governance admissions and content-free denials, results,
// and materialisation posture, reconstructed from the record's own content.
// The explanation never rewrites the record (VR-4 explanation posture).
type ExplainSession struct {
	SessionID string
	Record    DiscoveryRecord
	Ref       RecordRef

	ScopeClasses []string
	Enumerated   int
	Results      int
	Admissions   int
	Denials      int
	Denied       bool
	DenialReason string
	Discipline   string
	Authority    string
	Materialises string
}

// mirrorCollection converts the internal FA-COLLECTION contract record into
// the SDK mirror, field-for-field.
func mirrorCollection(c gen.Collection) Collection {
	return Collection{
		Id:                c.Id,
		Name:              c.Name,
		Description:       c.Description,
		Purpose:           c.Purpose,
		Scope:             c.Scope,
		Stewardship:       c.Stewardship,
		GovernanceProfile: c.GovernanceProfile,
		VisibilityPolicy:  c.VisibilityPolicy,
		BehaviourDefaults: c.BehaviourDefaults,
		MembershipRules:   c.MembershipRules,
		Lifecycle:         c.Lifecycle,
		Lineage:           c.Lineage,
		Metadata:          c.Metadata,
	}
}

// Pathfinder is the read-only Pathfinder facade over one opened session's
// runtime store. The facade hosts the visibility session of record and
// exposes ONLY the realised read operations; the differential evidence
// harness remains a CLI-operated instrument (justified parity absence,
// P3-D6).
type Pathfinder struct {
	st  store.Store
	vis *pathfinder.VisibilitySession
}

// Pathfinder opens the read-only Pathfinder surface over the session's
// runtime store.
func (s *Session) Pathfinder() (*Pathfinder, error) {
	vis, err := pathfinder.NewVisibilitySession()
	if err != nil {
		return nil, fmt.Errorf("sdk: pathfinder: %w", err)
	}
	return &Pathfinder{st: s.rt.Store(), vis: vis}, nil
}

// Collections lists the declared estate's FA-COLLECTION records with their
// declared members (P3-2).
func (p *Pathfinder) Collections() ([]CollectionSummary, error) {
	summaries, err := pathfinder.ListCollections(p.st, p.vis)
	if err != nil {
		return nil, fmt.Errorf("sdk: pathfinder collections: %w", err)
	}
	out := make([]CollectionSummary, 0, len(summaries))
	for _, cs := range summaries {
		members := make([]CollectionMember, 0, len(cs.Members))
		for _, m := range cs.Members {
			members = append(members, CollectionMember{Class: m.Class, ID: m.ID, MembershipType: m.MembershipType})
		}
		out = append(out, CollectionSummary{
			Ref:        mirrorRef(cs.Ref),
			Collection: mirrorCollection(cs.Collection),
			Members:    members,
		})
	}
	return out, nil
}

// Traverse executes the traversal of record over the estate: every hop and
// every rejection disclosed, deterministic order (P3-2).
func (p *Pathfinder) Traverse(req TraversalRequest) (TraversalOutcome, error) {
	out, err := pathfinder.Traverse(p.st, p.vis, pathfinder.TraversalRequest{
		StartID:      req.StartID,
		Depth:        req.Depth,
		Types:        req.Types,
		CollectionID: req.CollectionID,
	})
	if err != nil {
		return TraversalOutcome{}, fmt.Errorf("sdk: pathfinder traverse %s: %w", req.StartID, err)
	}
	return mirrorTraversal(out), nil
}

// Explore executes the open-ended posture over the traversal engine of
// record. A depth of zero declares the disclosed default of two — the
// defaulting is disclosed through DepthDefaulted, never silent (P3-2).
func (p *Pathfinder) Explore(req ExploreRequest) (ExploreOutcome, error) {
	out, err := pathfinder.Explore(p.st, p.vis, pathfinder.ExploreRequest{
		SeedID:       req.SeedID,
		Depth:        req.Depth,
		Types:        req.Types,
		CollectionID: req.CollectionID,
	})
	if err != nil {
		return ExploreOutcome{}, fmt.Errorf("sdk: pathfinder explore %s: %w", req.SeedID, err)
	}
	res := ExploreOutcome{
		Seed:           mirrorRef(out.Seed),
		Depth:          out.Depth,
		DepthDefaulted: out.DepthDefaulted,
		Collection:     out.Collection,
	}
	if out.Traversal != nil {
		t := mirrorTraversal(out.Traversal)
		res.Traversal = &t
	}
	return res, nil
}

// SurveyRelationships surveys the relationships involving one declared
// target node, optionally filtered by relationship-type vocabulary values
// (P3-2). An undeclared filter value refuses fail-closed.
func (p *Pathfinder) SurveyRelationships(targetID string, types []string) (RelationshipSurvey, error) {
	survey, err := pathfinder.SurveyRelationships(p.st, p.vis, targetID, types)
	if err != nil {
		return RelationshipSurvey{}, fmt.Errorf("sdk: pathfinder relationships %s: %w", targetID, err)
	}
	out := RelationshipSurvey{
		Target:     mirrorRef(survey.Target),
		Denied:     append([]string(nil), survey.Denied...),
		Uncharted:  append([]string(nil), survey.Uncharted...),
		TotalCount: survey.TotalCount,
		ShownCount: survey.ShownCount,
	}
	for _, g := range survey.Groups {
		group := RelationshipGroup{Type: g.Type, Outside: g.Outside}
		for _, sr := range g.Relationships {
			group.Relationships = append(group.Relationships, SurveyedRelationship{
				Ref:         mirrorRef(sr.Ref),
				Rel:         mirrorRelationship(sr.Rel),
				Role:        sr.Role,
				Canonical:   sr.Canonical,
				Explanation: sr.Explanation,
			})
		}
		out.Groups = append(out.Groups, group)
	}
	return out, nil
}

// Explain retrieves and reconstructs the explanation of one discovery
// session record (VR-4 explanation posture: denial posture DENIED is
// content-free and the record is never rewritten) (P3-2).
func (p *Pathfinder) Explain(sessionID string) (ExplainSession, error) {
	ex, err := pathfinder.Explain(p.st, p.vis, sessionID)
	if err != nil {
		return ExplainSession{}, fmt.Errorf("sdk: pathfinder explain %s: %w", sessionID, err)
	}
	rec := DiscoveryRecord{
		Id:                    ex.Record.Id,
		VisibilityContext:     ex.Record.VisibilityContext,
		MaterialisationPolicy: ex.Record.MaterialisationPolicy,
		Expiry:                ex.Record.Expiry,
		Provenance:            ex.Record.Provenance,
	}
	if ex.Record.RequestLinkage != nil {
		r := mirrorReference(*ex.Record.RequestLinkage)
		rec.RequestLinkage = &r
	}
	if ex.Record.RankingStrategy != nil {
		r := mirrorReference(*ex.Record.RankingStrategy)
		rec.RankingStrategy = &r
	}
	rec.ResultReferences = mirrorReferences(ex.Record.ResultReferences)
	return ExplainSession{
		SessionID:    ex.SessionID,
		Record:       rec,
		Ref:          mirrorRef(ex.Ref),
		ScopeClasses: append([]string(nil), ex.ScopeClasses...),
		Enumerated:   ex.Enumerated,
		Results:      ex.Results,
		Admissions:   ex.Admissions,
		Denials:      ex.Denials,
		Denied:       ex.Denied,
		DenialReason: ex.DenialReason,
		Discipline:   ex.Discipline,
		Authority:    ex.Authority,
		Materialises: ex.Materialises,
	}, nil
}

// mirrorTraversal converts the internal traversal outcome into the SDK
// mirror, disclosing every hop, rejection, denial and uncharted reference.
func mirrorTraversal(out *pathfinder.TraversalOutcome) TraversalOutcome {
	res := TraversalOutcome{
		Start:      mirrorRef(out.Start),
		Depth:      out.Depth,
		Types:      append([]string(nil), out.Types...),
		Collection: out.Collection,
		DeadEnd:    out.DeadEnd,
		DepthBound: out.DepthBound,
		Denied:     append([]string(nil), out.Denied...),
		Uncharted:  append([]string(nil), out.Uncharted...),
	}
	for _, v := range out.Visited {
		res.Visited = append(res.Visited, mirrorRef(v))
	}
	for _, h := range out.Hops {
		res.Hops = append(res.Hops, TraversalHop{
			Relationship: mirrorRef(h.Relationship),
			Rel:          mirrorRelationship(h.Rel),
			From:         mirrorRef(h.From),
			To:           mirrorRef(h.To),
			Reason:       h.Reason,
		})
	}
	for _, d := range out.Discarded {
		res.Discarded = append(res.Discarded, DiscardedHop{
			Relationship: mirrorRef(d.Relationship),
			From:         mirrorRef(d.From),
			To:           mirrorRef(d.To),
			Reason:       d.Reason,
		})
	}
	return res
}
