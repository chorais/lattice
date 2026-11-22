// Status-evolution proposal surface (ECOS-F:7:2 S-3/S-4; charter IS-3/IS-4).
//
// The propose surface is the first governed transition of knowledge from
// "observable" to "change-proposing": it observes the stored status surface
// of a realised subject and the realised FF-EVOLUTION-EVIDENCE basis, and
// emits one STATUS-EVOLUTION-PROPOSAL — data awaiting governance, never a
// determination (Engines Propose, Governance Decides; Assessment Never
// Grants).
//
// Pipeline (each stage fails closed):
//
//	parse + validate (closed keys, register-derived subject/evidence
//	gates, register-derived ladder) → subject retrieval (absence is a
//	content-free denial) → layer-1 revalidation → evidence retrieval →
//	revalidation → evidence-subject binding (the realised evidence must
//	carry the requested subject; mismatch is E-EVIDENCE-SUBJECT-MISMATCH)
//	→ realised view build (subject + evidence) → visibility consumption
//	at access where a ratified B-7 surface exists (refusal denies
//	content-free) → Layer-2 semantic evaluation of the subject
//	(observational evidence only) → trust consumption at use (B-6 ASSESS
//	per matched posture; divergence resolves None) → transition
//	evaluation over the register-derived ladder (an identity transition
//	is E-REDUNDANT-TRANSITION: a status-evolution proposal proposes
//	change, never restatement) → one STATUS-EVOLUTION-PROPOSAL with full
//	provenance → FF-EVOLUTION-CANDIDATE record persistence with
//	round-trip verification → deterministic outcome emission.
//
// The persisted candidate record is a proposal artefact: it records the
// proposed change and never advances the subject's stored status surface
// (no runtime mutation of records, ECOS-F:7:2 E-3/E-4). Re-executing the
// same request collides fail-closed at persistence and is surfaced — the
// record is never overwritten.
package determination

import (
	"fmt"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// statusEvolutionProposalType is the chartered proposal identifier of the
// propose surface (every proposal carries governance: true).
const statusEvolutionProposalType = "STATUS-EVOLUTION-PROPOSAL"

// Kind identifies the hosted behavioural kind.
func (e *ProposeExecutor) Kind() invocation.Kind { return invocation.KindPropose }

// Execute runs the status-evolution proposal pipeline for one propose
// request document payload.
func (e *ProposeExecutor) Execute(st store.Store, payload []byte) ([]byte, error) {
	req, err := e.parse(payload)
	if err != nil {
		return nil, err
	}

	// Stage 1 — subject retrieval. The proposal target must be a realised
	// record: an absent subject denies content-free (ADR-0126 posture).
	subjectRef := store.RecordRef{Class: req.Subject.Class, ID: req.Subject.ID}
	subjectDoc, err := st.Retrieve(subjectRef)
	if err != nil {
		if store.IsET2(err) {
			return marshalProposeOutcome(proposeDenialOutcome(req, denialSubjectNotRealised, false, false, false, false))
		}
		return nil, fmt.Errorf("determination: retrieve subject %s: %w", subjectRef.String(), err)
	}

	// Stage 2 — layer-1 revalidation. Admission policy is never weakened.
	if ok, violations := gen.ValidateLatticeDocument(subjectDoc); !ok {
		return nil, fmt.Errorf("determination: subject %s failed layer-1 revalidation: %v",
			subjectRef.String(), firstViolation(violations))
	}

	// Stage 3 — evidence retrieval. The realised FF-EVOLUTION-EVIDENCE basis
	// must exist: an absent evidence record denies content-free with the
	// subject reported realised.
	evidenceRef := store.RecordRef{Class: req.Evidence.Class, ID: req.Evidence.ID}
	evidenceDoc, err := st.Retrieve(evidenceRef)
	if err != nil {
		if store.IsET2(err) {
			return marshalProposeOutcome(proposeDenialOutcome(req, denialEvidenceNotRealised, true, false, false, false))
		}
		return nil, fmt.Errorf("determination: retrieve evidence %s: %w", evidenceRef.String(), err)
	}
	if ok, violations := gen.ValidateLatticeDocument(evidenceDoc); !ok {
		return nil, fmt.Errorf("determination: evidence %s failed layer-1 revalidation: %v",
			evidenceRef.String(), firstViolation(violations))
	}
	subjectEnv, err := parseEnvelope(subjectDoc)
	if err != nil {
		return nil, fmt.Errorf("determination: subject envelope for %s: %w", subjectRef.String(), err)
	}
	evidenceEnv, err := parseEnvelope(evidenceDoc)
	if err != nil {
		return nil, fmt.Errorf("determination: evidence envelope for %s: %w", evidenceRef.String(), err)
	}

	// Stage 4 — evidence-subject binding. The realised evidence record must
	// carry the requested subject on its Subject surface (the
	// FF-EVOLUTION-CANDIDATE Evidence surface binds to the subject it
	// evidences); a mismatch is a structural violation, never a proposal.
	sc, sid, ok := subjectOf(evidenceEnv.object)
	if !ok {
		return nil, fmt.Errorf("determination: evidence %s carries no Subject surface; operational inconsistency",
			evidenceRef.String())
	}
	if sc != req.Subject.Class || sid != req.Subject.ID {
		return nil, store.ET1(etChannelPropose, "E-EVIDENCE-SUBJECT-MISMATCH", "subject",
			"the realised evidence "+evidenceRef.String()+" carries subject "+sc+"/"+sid+
				", not the requested subject "+subjectRef.String()+
				" (the FF-EVOLUTION-CANDIDATE Evidence surface binds to the subject it evidences)")
	}

	// Stage 5 — realised view build (subject + evidence; read-only). The
	// view holds only realised records (layer-1-admitted documents).
	view := semantic.NewCorpusView(e.engine.Corpus())
	if err := view.AddDocument(subjectDoc); err != nil {
		return nil, fmt.Errorf("determination: view build for subject %s: %w", subjectRef.String(), err)
	}
	if err := view.AddDocument(evidenceDoc); err != nil {
		return nil, fmt.Errorf("determination: view build for evidence %s: %w", evidenceRef.String(), err)
	}

	// Stage 6 — visibility consumption at access (charter D-4 doctrine).
	// Where a ratified B-7 ACCESS surface exists for the subject class,
	// visibility is evaluated at access through the behaviour runtime; the
	// outcome binds to this access event and nothing is cached (ADR-0133
	// D-3). A refused evaluation denies the proposal uniformly and
	// content-free (ADR-0133 D-9). Subject classes without a ratified
	// access surface have a governance-configured access posture recorded
	// as unevaluated, never resolved runtime-side.
	gated, denied, visProposals, err := evaluateVisibility(e.runtime, subjectDoc, view, req.Subject.Class)
	if err != nil {
		return nil, err
	}
	if denied {
		return marshalProposeOutcome(proposeDenialOutcome(req, denialVisibilityDenied, true, true, gated, denied))
	}

	// Stage 7 — Layer-2 semantic evaluation of the subject (observational
	// evidence only; the engine never excludes records and never applies
	// consequences — Engines Propose, Governance Decides).
	semEval, err := e.engine.Evaluate(subjectDoc, view)
	if err != nil {
		return nil, fmt.Errorf("determination: semantic evaluation for %s: %w", subjectRef.String(), err)
	}

	// Stage 8 — trust consumption at use (charter D-3 doctrine). Postures
	// are enumerated read-only, matched to the subject identity, and
	// evaluated through the behaviour runtime per execution; nothing is
	// cached (ADR-0134 D-4). Positive resolution is evidenced by the
	// TRUST-USE-DECISION proposal; divergence resolves None.
	postures, err := enumeratePostures(st, view)
	if err != nil {
		return nil, err
	}
	matched := make([]posture, 0, 1)
	for _, p := range postures {
		if p.subject == req.Subject.ID {
			matched = append(matched, p)
		}
	}
	resolved, ambiguous, trustProposals, err := resolveTrust(e.runtime, matched, view)
	if err != nil {
		return nil, err
	}
	proposals := visProposals + trustProposals

	// Stage 9 — transition evaluation over the register-derived ladder. The
	// stored status surface is observed as stored, never inferred; a
	// missing surface is an operational inconsistency; an identity
	// transition is a structural violation (a status-evolution proposal
	// proposes change, never restatement).
	rungs := e.rungs[req.Subject.Class]
	statusField := rungs.field
	current := subjectEnv.objectField(statusField)
	if current == "" {
		return nil, fmt.Errorf("determination: subject %s carries no stored %s surface; operational inconsistency",
			subjectRef.String(), statusField)
	}
	if req.TransitionTo == current {
		return nil, store.ET1(etChannelPropose, "E-REDUNDANT-TRANSITION", "transition",
			"the proposed transition to "+current+" equals the stored "+statusField+
				" surface of "+subjectRef.String()+"; a status-evolution proposal proposes change, never restatement")
	}
	curRank, toRank := rungs.rank(current), rungs.rank(req.TransitionTo)
	if curRank < 0 || toRank < 0 {
		return nil, fmt.Errorf("determination: stored surface value %s of %s is outside its register-declared ladder; operational inconsistency",
			current, subjectRef.String())
	}
	direction := "demotion"
	if toRank > curRank {
		direction = "promotion"
	}

	// Stage 10 — one STATUS-EVOLUTION-PROPOSAL with full provenance: the
	// stored status surface carried verbatim as the subject basis and the
	// realised evidence Reason/Summary carried verbatim as the evidence
	// basis (ECOS-F:7:0 D-3/D-7 — proposal provenance: origin, inputs,
	// trust posture at use).
	statusNode, ok := objectFieldNode(subjectEnv.object, statusField)
	if !ok {
		return nil, fmt.Errorf("determination: subject %s carries no stored %s node; operational inconsistency",
			subjectRef.String(), statusField)
	}
	basisEntries := []proposalBasis{
		{
			Ref:    subjectRef.String(),
			Fields: []proposalField{{Name: statusField, Node: statusNode}},
		},
	}
	evFields := make([]proposalField, 0, 2)
	for _, name := range []string{"Reason", "Summary"} {
		if node, ok := objectFieldNode(evidenceEnv.object, name); ok {
			evFields = append(evFields, proposalField{Name: name, Node: node})
		}
	}
	basisEntries = append(basisEntries, proposalBasis{Ref: evidenceRef.String(), Fields: evFields})

	detail := "B-11 status-evolution proposal observed the stored " + statusField +
		" surface of the subject and the realised FF-EVOLUTION-EVIDENCE basis " +
		"(ECOS-F:7 charter IS-3/IS-4; ECOS-F:7:0 D-3/D-4); the proposed transition is " +
		direction + " from " + current + " to " + req.TransitionTo +
		" with trust resolved " + resolved + " at use. Assessment never grants; " +
		"the runtime proposes, governance decides (ECOS-F:7 charter D-2/D-7)."

	props := []Proposal{{
		Type:       statusEvolutionProposalType,
		Subject:    subjectRef.String(),
		Governance: true,
		Inputs:     []string{subjectRef.String(), evidenceRef.String()},
		Basis:      basisEntries,
		Detail:     detail,
	}}

	// Stage 11 — FF-EVOLUTION-CANDIDATE record persistence with round-trip
	// verification (S-3: Persist → Retrieve → byte identity → layer-1
	// validity). Any round-trip failure fails the execution closed — a
	// candidate record that cannot be read back is never reported as
	// produced.
	candidateBytes, err := buildCandidateDocument(req, statusField, current, req.TransitionTo, direction)
	if err != nil {
		return nil, fmt.Errorf("determination: build %s %s: %w", candidateClass, req.RecordID, err)
	}
	recRef, err := st.Persist(candidateBytes)
	if err != nil {
		return nil, fmt.Errorf("determination: persist %s %s: %w", candidateClass, req.RecordID, err)
	}
	back, err := st.Retrieve(recRef)
	if err != nil {
		return nil, fmt.Errorf("determination: round-trip retrieve %s: %w", recRef.String(), err)
	}
	if string(back) != string(candidateBytes) {
		return nil, fmt.Errorf("determination: round-trip verification failed for %s: retrieved record is not byte-identical",
			recRef.String())
	}
	if ok, violations := gen.ValidateLatticeDocument(back); !ok {
		return nil, fmt.Errorf("determination: round-trip verification failed for %s: retrieved record is not layer-1 valid: %v",
			recRef.String(), firstViolation(violations))
	}

	out := buildProposeOutcome(req,
		transitionContext{Field: statusField, From: current, To: req.TransitionTo, Direction: direction},
		gated, resolved, ambiguous, len(matched), proposals,
		semEval.Summary.Violation, semEval.Summary.Observation,
		props, recRef.String(), sha256Hex(candidateBytes))
	return marshalProposeOutcome(out)
}

// objectFieldNode resolves one field by exact register-declared name against
// the stored object mapping, returning its value node verbatim. The last
// occurrence wins for a field name (duplicate keys are a layer-1 concern).
func objectFieldNode(object *yaml.Node, name string) (*yaml.Node, bool) {
	if object == nil || object.Kind != yaml.MappingNode {
		return nil, false
	}
	var found *yaml.Node
	for i := 0; i+1 < len(object.Content); i += 2 {
		if object.Content[i].Value == name {
			found = object.Content[i+1]
		}
	}
	return found, found != nil
}
