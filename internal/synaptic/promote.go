// promote.go — Stage 5 realisation of the Synaptic pipeline: persistence of
// the realised lineage chain, contradiction-entity construction and
// data-only governance routing (AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-
// IMPLEMENTATION-05 Stage 4/5; A1 Part II promotion traceability).
//
// Persistence placement determination of record (WSG-SYNP5, D8): Synaptic
// emits contract documents (FA-RELATIONSHIP, FB-GOVERNANCE-RECORDS) into the
// declared Lattice estate through the certified store admission pipeline
// (ADR-0154 D-2) — the same Construct → Ingest → Validate → Arbitrate →
// AuthorityTrustGate → Coerce path as lattice persist. There is no parallel
// store and no side-channel write path. Records are immutable: relationship
// evolution is expressed as new records in a Derived From lineage chain, never
// mutation (ADR-0118 D-7/D-8).
//
// Governance integration determination of record (WSG-SYNP1, D7; ADR-0124
// D-3): AUTO ACCEPT executes under the declared policy instrument of record
// and is recorded as an FB-GOVERNANCE-RECORDS decision (Authority Class
// Acceptance, Governing Instrument Promotion, policy-attributed — never
// role-attributed: a policy act carries no reviewer role). REVIEW REQUIRED and
// ESCALATION REQUIRED persist candidate + assertion at the Supposed rung and
// emit a data-only routing payload for the certified governance path —
// executed:false, grants:false. Synaptic proposes; Governance decides.
package synaptic

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// relationshipEnvelope is the canonical interchange envelope of record
// (understandingevent posture; envelope keys closed, ADR-0140): revision,
// type, object — in that order.
type relationshipEnvelope struct {
	Revision int              `yaml:"revision"`
	Type     string           `yaml:"type"`
	Object   gen.Relationship `yaml:"object"`
}

type governanceEnvelope struct {
	Revision int                   `yaml:"revision"`
	Type     string                `yaml:"type"`
	Object   gen.GovernanceRecords `yaml:"object"`
}

// realise persists the lineage chain the classification authorises. Called
// from Relate only for outcomes that persist something (REVIEW REQUIRED,
// ESCALATION REQUIRED, AUTO ACCEPT) — rejections and duplicates persist
// nothing (SYNP1-T2; Stage 4 deduplication).
func (p *Pipeline) realise(out *Outcome, sub Submission, canonical string, conflicts []Conflict, temporalDistinct bool, revision string) error {
	d := submissionDigest(sub)
	candID := "rel-cand-" + d[:16]
	assertID := "rel-assert-" + d[:16]

	// Stage A: candidate record (REL-CANDIDATE — FA-RELATIONSHIP at the
	// Proposed rung, Lifecycle Proposed, Classification Automatic).
	candRel := p.candidateRelationship(sub, canonical, candID)
	candDoc, err := p.relDoc(candRel)
	if err != nil {
		return err
	}
	candRef, err := p.st.Persist(candDoc)
	if err != nil {
		return store.ET1("synaptic.relate", "ET-1", "persist", fmt.Sprintf("candidate record admission failed: %v", err))
	}
	out.CandidateID = candRef.ID
	out.Persisted = append(out.Persisted, candRef)
	p.remember(candRef, candRel)

	// Stage B: assertion record (Relationship Assertion — F3-FC1
	// determination: BOTH by lifecycle stage; as a record the assertion is a
	// permanent immutable lineage artefact at the Supposed rung, derived from
	// its candidate; as a role it is the transient governance-claim object
	// that dissolves into the governance decision).
	assertRel := p.assertionRelationship(sub, canonical, assertID, candRef.ID)
	assertDoc, err := p.relDoc(assertRel)
	if err != nil {
		return err
	}
	assertRef, err := p.st.Persist(assertDoc)
	if err != nil {
		return store.ET1("synaptic.relate", "ET-1", "persist", fmt.Sprintf("assertion record admission failed: %v", err))
	}
	out.AssertionID = assertRef.ID
	out.Persisted = append(out.Persisted, assertRef)
	p.remember(assertRef, assertRel)

	// Stage C: outcome-specific realisation.
	switch out.Classification {
	case AutoAccept:
		return p.promote(out, sub, canonical, assertRef.ID, candRef.ID, d, revision)
	case EscalationRequired:
		if err := p.persistContradictionEntities(out, sub, conflicts, assertRef.ID, candRef.ID); err != nil {
			return err
		}
		out.Routing = governanceRouting(out.Classification, sub, canonical, candRef.ID, assertRef.ID, conflicts, out.Contradictions)
		return nil
	case ReviewRequired:
		out.Routing = governanceRouting(out.Classification, sub, canonical, candRef.ID, assertRef.ID, conflicts, nil)
		return nil
	default:
		// Unreachable: Relate only calls realise for the three persisting
		// classifications. Retained as fail-closed posture — an unknown
		// classification is a typed refusal, never a silent no-op.
		return store.ET1("synaptic.relate", "ET-1", "realise", fmt.Sprintf("classification %q has no realisation posture of record", out.Classification))
	}
}

// promote executes AUTO ACCEPT under the declared policy instrument of record:
// the decision record (FB-GOVERNANCE-RECORDS) first, then the accepted
// relationship — so the accepted record's Authority can reference its decision
// and any accepted relationship reconstructs its full promotion chain
// (A1 AC-11: Relationship → Decision → Assertion → Candidate → Evidence →
// Source).
func (p *Pipeline) promote(out *Outcome, sub Submission, canonical, assertID, candID, digest, revision string) error {
	decisionID := "rel-decision-" + digest[:16]
	decision := decisionRecord(sub, canonical, decisionID, assertID, candID, out.Reasons)
	decisionDoc, err := p.govDoc(decision)
	if err != nil {
		return err
	}
	decisionRef, err := p.st.Persist(decisionDoc)
	if err != nil {
		return store.ET1("synaptic.relate", "ET-1", "persist", fmt.Sprintf("governance decision record admission failed: %v", err))
	}
	out.DecisionID = decisionRef.ID
	out.Persisted = append(out.Persisted, decisionRef)

	acceptedID := "rel-act-" + digest[:16]
	accepted := p.acceptedRelationship(sub, canonical, acceptedID, assertID, candID, decisionRef.ID, revision)
	acceptedDoc, err := p.relDoc(accepted)
	if err != nil {
		return err
	}
	acceptedRef, err := p.st.Persist(acceptedDoc)
	if err != nil {
		return store.ET1("synaptic.relate", "ET-1", "persist", fmt.Sprintf("accepted relationship record admission failed: %v", err))
	}
	out.RelationshipID = acceptedRef.ID
	out.Persisted = append(out.Persisted, acceptedRef)
	p.remember(acceptedRef, accepted)
	return nil
}

// persistContradictionEntities surfaces every detected conflict as a
// first-class contradiction entity (WSG-SYNP4): an FA-RELATIONSHIP of Type
// Contradicts whose Contradictions references carry the left/right
// relationship pair and whose Metadata carries the conflict classification.
// Entities are persisted only under ESCALATION REQUIRED, are derived from the
// conflict of record and are recreatable from the pair they cross-reference.
func (p *Pipeline) persistContradictionEntities(out *Outcome, sub Submission, conflicts []Conflict, assertID, candID string) error {
	seen := map[string]bool{}
	for _, c := range conflicts {
		entity := contradictionEntity(sub, c, assertID)
		if seen[entity.ID] {
			continue
		}
		seen[entity.ID] = true
		doc, err := p.relDoc(entity.toRelationship(candID))
		if err != nil {
			return err
		}
		ref, err := p.st.Persist(doc)
		if err != nil {
			return store.ET1("synaptic.relate", "ET-1", "persist", fmt.Sprintf("contradiction entity admission failed: %v", err))
		}
		out.Persisted = append(out.Persisted, ref)
		out.Contradictions = append(out.Contradictions, entity)
	}
	return nil
}

// contradictionEntity constructs the contradiction entity of record for one
// conflict. Identity is derived from the sorted pair of relationship
// identifiers, so the same conflict pair always yields the same entity
// identity (recreatable, no fabricated uniqueness).
func contradictionEntity(sub Submission, c Conflict, assertID string) ContradictionEntity {
	pair := []string{c.ExistingID, assertID}
	sort.Strings(pair)
	sum := sha256.Sum256([]byte("synaptic-v1|contradiction|" + pair[0] + "|" + pair[1]))
	id := "rel-con-" + hex.EncodeToString(sum[:])[:16]

	subjectRef := gen.RecordReference{TargetClass: sub.SubjectClass, Identifier: sub.Subject}
	objectRef := gen.RecordReference{TargetClass: sub.ObjectClass, Identifier: sub.Object}
	return ContradictionEntity{
		ID:           id,
		LeftRef:      gen.RecordReference{TargetClass: "FA-RELATIONSHIP", Identifier: c.ExistingID},
		RightRef:     gen.RecordReference{TargetClass: "FA-RELATIONSHIP", Identifier: assertID},
		ConflictType: c.Type,
		Severity:     c.Severity,
		Participants: []gen.RecordReference{subjectRef, objectRef},
		Confidence:   sub.Confidence,
		Evidence:     evidenceRefs(sub.Evidence),
	}
}

// toRelationship renders the contradiction entity as its FA-RELATIONSHIP
// contract document body. Entity endpoints are the participant assertions
// (contract typed FA-ASSERTION/FA-ENGRAM); the conflicting relationship
// records ride the Contradictions references (typed FA-RELATIONSHIP) —
// grounded in ADR-0118 D-6 and F:10: contradictions are recorded as typed
// relationships, not deletion events.
func (e ContradictionEntity) toRelationship(candID string) gen.Relationship {
	return gen.Relationship{
		Id:                          e.ID,
		Type:                        "Contradicts",
		Participants:                e.Participants,
		RelationshipAcceptanceState: RungCandidate,
		Confidence:                  e.Confidence,
		Strength:                    "surfaced",
		Evidence:                    e.Evidence,
		Provenance: map[string]any{
			"source_class":      "Synaptic Derived",
			"source_actor":      "synaptic-contradiction-surfacing",
			"created_at":        now(),
			"pipeline":          "synaptic",
			"policy":            PolicyOfRecord,
			"derived_from_pair": e.LeftRef.Identifier + "," + e.RightRef.Identifier,
		},
		Authority: map[string]any{
			"stewardship_service": StewardshipService,
			"status":              "surfaced — governance classification required, never suppressed (F:3 §11)",
		},
		Behaviour: map[string]any{
			"disclosure": "contradiction entity: derived, first-class, both claims retained",
		},
		Lifecycle:      LifeCandidate,
		Classification: ClassAutomatic,
		DerivedFrom: []gen.RecordReference{
			{TargetClass: "FA-RELATIONSHIP", Identifier: candID},
		},
		Contradictions: []gen.RecordReference{e.LeftRef, e.RightRef},
		Metadata: map[string]any{
			"conflict_type": e.ConflictType,
			"severity":      e.Severity,
			"status":        "surfaced",
		},
	}
}

// governanceRouting is the data-only routing payload for outcomes that
// require a human/certified-governance decision (mirrors the reeval
// governanceRouting pattern of record): destination declared, nothing
// executed, nothing granted. Synaptic proposes; Governance decides
// (ADR-0124 D-3).
func governanceRouting(classification string, sub Submission, canonical, candID, assertID string, conflicts []Conflict, entities []ContradictionEntity) map[string]any {
	proposal := map[string]any{
		"stewardship_service": StewardshipService,
		"outcome":             classification,
		"policy":              PolicyOfRecord,
		"vocabulary":          VocabularyOfRecord,
		"predicate_declared":  sub.Predicate,
		"predicate_canonical": canonical,
		"candidate":           candID,
		"assertion":           assertID,
		"requested_by":        sub.SourceActor,
	}
	if len(conflicts) > 0 {
		cs := make([]map[string]any, 0, len(conflicts))
		for _, c := range conflicts {
			cs = append(cs, map[string]any{
				"type":        c.Type,
				"severity":    c.Severity,
				"existing":    c.ExistingID,
				"explanation": c.Explanation,
			})
		}
		proposal["conflicts"] = cs
	}
	if len(entities) > 0 {
		ids := make([]string, 0, len(entities))
		for _, e := range entities {
			ids = append(ids, e.ID)
		}
		proposal["contradiction_entities"] = ids
	}
	return map[string]any{
		"destination": "certified-governance-path",
		"executed":    false,
		"grants":      false,
		"executes":    false,
		"kind":        "proposal",
		"proposal":    proposal,
		"routing": map[string]any{
			"act":      ServiceRealisation,
			"grants":   false,
			"executes": false,
		},
	}
}

// remember appends a persisted record to the pipeline's in-memory graph view
// so later submissions in the same run deduplicate and classify against it
// (A1 CE-8 batch consistency posture).
func (p *Pipeline) remember(ref store.RecordRef, rel gen.Relationship) {
	p.graph = append(p.graph, graphEntry{Ref: ref, Rel: rel})
}

// — document body builders ————————————————————————————————————————————————

// submittedType is the Type carriage of record: the canonical member when
// known, the submitted spelling when the vocabulary review is pending — the
// submission is disclosed, never erased.
func submittedType(canonical string, known bool, sub Submission) string {
	if known && canonical != "" {
		return canonical
	}
	return strings.TrimSpace(sub.Predicate)
}

func (p *Pipeline) relProvenance(sub Submission) map[string]any {
	pv := map[string]any{
		"source_class":  sub.Source,
		"source_actor":  sub.SourceActor,
		"created_at":    now(),
		"pipeline":      "synaptic",
		"policy":        PolicyOfRecord,
		"vocabulary":    VocabularyOfRecord,
		"requested_by":  p.in.RequestedBy,
		"executed_by":   p.in.ExecutedBy,
		"trust_context": "declared — the trusted declaration is recorded, never converted into a verdict (ADR-0134 LD-6)",
	}
	if sub.Trusted {
		pv["declared_trusted"] = true
	}
	if sub.EffectiveFrom != "" {
		pv["effective_from"] = sub.EffectiveFrom
	}
	if sub.EffectiveTo != "" {
		pv["effective_to"] = sub.EffectiveTo
	}
	return pv
}

func (p *Pipeline) candidateRelationship(sub Submission, canonical, id string) gen.Relationship {
	return gen.Relationship{
		Id:   id,
		Type: submittedType(canonical, knownPredicate(sub), sub),
		Participants: []gen.RecordReference{
			{TargetClass: sub.SubjectClass, Identifier: sub.Subject},
			{TargetClass: sub.ObjectClass, Identifier: sub.Object},
		},
		RelationshipAcceptanceState: RungCandidate,
		Confidence:                  sub.Confidence,
		Strength:                    sub.Strength,
		Evidence:                    evidenceRefs(sub.Evidence),
		Provenance:                  p.relProvenance(sub),
		Authority: map[string]any{
			"stewardship_service": StewardshipService,
			"status":              "REL-CANDIDATE — candidate of record, never authoritative",
		},
		Behaviour: map[string]any{
			"disclosure": "relationship candidate: proposed meaning between knowledge, awaiting governance",
		},
		Lifecycle:      LifeCandidate,
		Classification: ClassAutomatic,
		Metadata: map[string]any{
			"candidate_type": "relationship-candidate",
		},
	}
}

func (p *Pipeline) assertionRelationship(sub Submission, canonical, id, candID string) gen.Relationship {
	rel := p.candidateRelationship(sub, canonical, id)
	rel.RelationshipAcceptanceState = RungAssertion
	rel.Authority = map[string]any{
		"stewardship_service": StewardshipService,
		"status":              "Relationship Assertion — governance-claim record of record (F3-FC1); permanent immutable lineage artefact, transient in governance role",
	}
	rel.Behaviour = map[string]any{
		"disclosure": "assertion: a claim that this relationship should become part of accepted meaning — not yet accepted, not yet authoritative",
	}
	rel.DerivedFrom = []gen.RecordReference{{TargetClass: "FA-RELATIONSHIP", Identifier: candID}}
	return rel
}

func (p *Pipeline) acceptedRelationship(sub Submission, canonical, id, assertID, candID, decisionID, revision string) gen.Relationship {
	rel := p.candidateRelationship(sub, canonical, id)
	rel.RelationshipAcceptanceState = RungAccepted
	rel.Lifecycle = LifeAccepted
	rel.Authority = map[string]any{
		"stewardship_service": StewardshipService,
		"decision":            "FB-GOVERNANCE-RECORDS/" + decisionID,
		"policy":              PolicyOfRecord,
		"status":              "Accepted relationship of record — promoted under the declared policy instrument",
	}
	rel.Behaviour = map[string]any{
		"disclosure": "accepted relationship: authoritative meaning between knowledge, fully promotion-traceable (A1 AC-11)",
	}
	rel.DerivedFrom = []gen.RecordReference{
		{TargetClass: "FA-RELATIONSHIP", Identifier: assertID},
		{TargetClass: "FA-RELATIONSHIP", Identifier: candID},
	}
	if revision != "" {
		rel.Lifecycle = LifeRevising
		rel.DerivedFrom = append(rel.DerivedFrom, gen.RecordReference{TargetClass: "FA-RELATIONSHIP", Identifier: revision})
		if rel.Metadata == nil {
			rel.Metadata = map[string]any{}
		}
		rel.Metadata["revision_of"] = revision
	}
	return rel
}

func decisionRecord(sub Submission, canonical, id, assertID, candID string, reasons []string) gen.GovernanceRecords {
	return gen.GovernanceRecords{
		Id: id,
		GovernanceAct: map[string]any{
			"subject":      "FA-RELATIONSHIP/" + assertID,
			"decision":     "ACCEPT",
			"outcome":      AutoAccept,
			"policy":       PolicyOfRecord,
			"vocabulary":   VocabularyOfRecord,
			"candidate":    "FA-RELATIONSHIP/" + candID,
			"reasons":      reasons,
			"requested_by": sub.SourceActor,
		},
		AuthorityClass:      "Acceptance",
		GoverningInstrument: "Promotion",
		Roles:               []map[string]any{},
		Attribution: map[string]any{
			"Approved By": "synaptic-policy:" + PolicyOfRecord,
		},
		AuditTier:     "Governed Audit",
		ActRecordedAt: now(),
		Metadata: map[string]any{
			"stewardship_service": StewardshipService,
			"subject_class":       "FA-RELATIONSHIP",
			"subject_id":          assertID,
			"candidate_id":        candID,
			"act_kind":            "policy-instrument act — no reviewer role attribution (auto policy decision)",
		},
	}
}

func evidenceRefs(evidence []string) []gen.RecordReference {
	refs := make([]gen.RecordReference, 0, len(evidence))
	for _, e := range evidence {
		refs = append(refs, gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: e})
	}
	return refs
}

// knownPredicate re-derives whether the submission's predicate is a vocabulary
// member of record (kept in step with the Stage 2 normalisation).
func knownPredicate(sub Submission) bool {
	_, _, known, retired := NormalisePredicate(sub.Predicate)
	return known && !retired
}

// — envelope renderers ————————————————————————————————————————————————————

func (p *Pipeline) relDoc(rel gen.Relationship) ([]byte, error) {
	data, err := yaml.Marshal(relationshipEnvelope{
		Revision: registryseam.RegisterRevision,
		Type:     "FA-RELATIONSHIP",
		Object:   rel,
	})
	if err != nil {
		return nil, store.ET1("synaptic.relate", "ET-1", "render", fmt.Sprintf("render relationship envelope: %v", err))
	}
	return data, nil
}

func (p *Pipeline) govDoc(rec gen.GovernanceRecords) ([]byte, error) {
	data, err := yaml.Marshal(governanceEnvelope{
		Revision: registryseam.RegisterRevision,
		Type:     "FB-GOVERNANCE-RECORDS",
		Object:   rec,
	})
	if err != nil {
		return nil, store.ET1("synaptic.relate", "ET-1", "render", fmt.Sprintf("render governance envelope: %v", err))
	}
	return data, nil
}
