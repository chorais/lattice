package pathfinder

import (
	"fmt"
	"sort"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Relationship survey of record (G-3): the relationship structures in which
// a declared node participates, grouped by canonical relationship type, each
// relationship explained — why the relationship matters (its acceptance
// state, lifecycle, classification, strength and confidence of record) —
// with relationship-type filters validated against the participation
// vocabulary of record (PF-E101 outside it). A survey with zero matches is a
// valid completion, never a failure (PF-NR3).

// SurveyedRelationship is one relationship of a surveyed node.
type SurveyedRelationship struct {
	Ref         store.RecordRef
	Rel         gen.Relationship
	Role        string // the surveyed node's participation role rendering
	Canonical   string // canonical participation-vocabulary entry, "" when outside
	Explanation string
}

// RelationshipGroup is one canonical-type group of the survey.
type RelationshipGroup struct {
	Type          string // canonical vocabulary entry, or the literal type when outside
	Outside       bool   // type outside the participation vocabulary of record
	Relationships []SurveyedRelationship
}

// RelationshipSurvey is the deterministic survey result.
type RelationshipSurvey struct {
	Target     store.RecordRef
	Groups     []RelationshipGroup
	Denied     []string // content-free B-7 denials of relationship records
	Uncharted  []string // relationship records outside the ACCESS charter (consumed under B-3, disclosed)
	TotalCount int      // relationships involving the target before filtering
	ShownCount int      // relationships after the declared filter
}

// SurveyRelationships surveys the declared node's relationships.
func SurveyRelationships(st store.Store, vis *VisibilitySession, targetID string, typeFilter []string) (*RelationshipSurvey, error) {
	const op = "relationships"
	if targetID == "" {
		return nil, newError(op, CodeInvalidQuery, "a declared target node is required — the survey never defaults its target")
	}
	filterSet := map[string]bool{}
	for _, t := range typeFilter {
		c := canonicalRelationshipType(t)
		if c == "" {
			return nil, newError(op, CodeUnknownRelationship,
				fmt.Sprintf("declared relationship-type filter value %q is outside the participation vocabulary of record (%s: %s)", t, RelationshipInterpretationVersion, VocabularyVersion))
		}
		filterSet[c] = true
	}
	targetRef, ok, err := resolveNode(st, targetID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, newError(op, CodeUnknownRecord,
			fmt.Sprintf("declared target node %q does not resolve in the estate as a relationship participant (FA-ASSERTION or FA-ENGRAM)", targetID))
	}
	if _, err := retrieveHeldDoc(st, vis, targetRef); err != nil {
		return nil, err
	}

	survey := &RelationshipSurvey{Target: targetRef}
	refs, err := st.Enumerate("FA-RELATIONSHIP")
	if err != nil {
		return nil, fmt.Errorf("pathfinder: enumerate FA-RELATIONSHIP: %w", err)
	}
	groups := map[string]*RelationshipGroup{}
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
			survey.Denied = append(survey.Denied, ref.String())
			continue
		}
		if posture == postureUncharted {
			survey.Uncharted = append(survey.Uncharted, ref.String())
		}
		rel, derr := decodeRecord[gen.Relationship](doc)
		if derr != nil {
			return nil, derr
		}
		if !participantEquals(rel.Participants, targetRef) {
			continue
		}
		survey.TotalCount++
		canonical := canonicalRelationshipType(rel.Type)
		if len(filterSet) > 0 {
			if canonical == "" || !filterSet[canonical] {
				// Filtered relationships are disclosed as a count, never
				// silently dropped.
				continue
			}
		}
		groupKey := canonical
		outside := canonical == ""
		if outside {
			groupKey = rel.Type
		}
		g, exists := groups[groupKey]
		if !exists {
			g = &RelationshipGroup{Type: groupKey, Outside: outside}
			groups[groupKey] = g
		}
		g.Relationships = append(g.Relationships, SurveyedRelationship{
			Ref:         ref,
			Rel:         rel,
			Role:        participationRole(rel.Participants, targetRef),
			Canonical:   canonical,
			Explanation: relationshipExplanation(rel),
		})
		survey.ShownCount++
	}
	for _, g := range groups {
		sort.Slice(g.Relationships, func(i, j int) bool {
			return g.Relationships[i].Ref.String() < g.Relationships[j].Ref.String()
		})
		survey.Groups = append(survey.Groups, *g)
	}
	sort.Slice(survey.Groups, func(i, j int) bool { return survey.Groups[i].Type < survey.Groups[j].Type })
	return survey, nil
}

// participationRole renders the surveyed node's role in the relationship.
func participationRole(participants []gen.RecordReference, target store.RecordRef) string {
	pos := -1
	for i, p := range participants {
		if p.TargetClass == target.Class && p.Identifier == target.ID {
			pos = i
			break
		}
	}
	if pos < 0 {
		return "participant"
	}
	switch pos {
	case 0:
		return "first participant (outgoing posture)"
	default:
		return fmt.Sprintf("participant %d", pos+1)
	}
}

// relationshipExplanation renders why the relationship matters: its
// acceptance, governance classification, strength and confidence of record.
func relationshipExplanation(rel gen.Relationship) string {
	return fmt.Sprintf("acceptance state %s, lifecycle %s, classification %s, strength %s, confidence %s (B-3 of record)",
		rel.RelationshipAcceptanceState, rel.Lifecycle, rel.Classification, rel.Strength, rel.Confidence)
}
