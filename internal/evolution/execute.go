// Foundation execution pipeline (ECOS-F:7:3 S-1..S-7).
//
// Pipeline (each stage fails closed):
//
//	parse + validate (closed keys, ratified candidate-class gate,
//	register-derived closed trigger gate, caller-supplied instants) →
//	candidate enumeration gate (S-1: the requested candidate must appear in
//	the canonical enumeration of the persisted candidate estate; absence
//	denies content-free) → candidate retrieval + layer-1 revalidation →
//	charter IS-3 change-type gate (StatusEvolution only) → subject
//	resolution from the candidate record (register-derived subject gate) →
//	candidate change surface (Suggested Change to/direction required; a
//	field outside the subject's register-declared status field is a
//	structural violation) → subject retrieval + status observation (absence
//	denies content-free; stored value observed as stored, never inferred;
//	lawful drift recorded, never failed) → evidence retrieval + revalidation
//	+ evidence-subject binding (absence denies content-free; mismatch is
//	E-EVIDENCE-SUBJECT-MISMATCH) → realised view build (subject + evidence)
//	→ visibility consumption at access where a ratified B-7 surface exists
//	(refusal denies content-free) → trust consumption at use (B-6 ASSESS
//	per matched posture; divergence resolves None) → B-11 assessment
//	integration (S-2: the certified assessment surface is executed fresh,
//	never reimplemented; its outcome supplies the digest, proposal count and
//	trust resolution) → governance linkage resolution (S-3: canonical
//	enumeration of FB-GOVERNANCE-RECORDS; a record links when its recorded
//	act proposal equals the candidate reference) → FD trigger-event record
//	persistence with round-trip verification (S-6: Persist → Retrieve → byte
//	identity → layer-1 validity) → deterministic outcome emission.
//
// The runtime never mutates the subject, candidate or evidence records and
// never grants authority (Engines Propose, Governance Decides; Assessment
// Never Grants). Re-executing the same request collides fail-closed at
// persistence and is surfaced — the record is never overwritten.
package evolution

import (
	"bytes"
	"fmt"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// Kind identifies the hosted behavioural kind.
func (e *FoundationExecutor) Kind() invocation.Kind { return invocation.KindFoundation }

// assessmentRequestDoc is the B-11 request document the foundation builds
// for one assessment integration (S-2). The assessment request identity
// derives from the foundation request identity and never enters the
// persisted FD record, so reproduction records stay byte-identical.
type assessmentRequestDoc struct {
	Request assessmentRequestBody `yaml:"request"`
}

type assessmentRequestBody struct {
	ID         string                  `yaml:"id"`
	Assessment string                  `yaml:"assessment"`
	Subject    assessmentRequestTarget `yaml:"subject"`
}

type assessmentRequestTarget struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
}

// assessmentOutcome is the decoded deterministic outcome of one integrated
// B-11 assessment execution. Only the content-free evidence the foundation
// records is decoded: the digest, the proposal count, the trust resolution
// and the denial posture. Proposal content is consumed by the assessment
// surface itself and never re-rendered here.
type assessmentOutcome struct {
	Request struct {
		ID         string `yaml:"id"`
		Assessment string `yaml:"assessment"`
		Subject    struct {
			TargetClass string `yaml:"target_class"`
			Identifier  string `yaml:"identifier"`
		} `yaml:"subject"`
	} `yaml:"request"`
	Subject struct {
		TargetClass string `yaml:"target_class"`
		Identifier  string `yaml:"identifier"`
		Realised    bool   `yaml:"realised"`
	} `yaml:"subject"`
	Trust struct {
		Resolved  string `yaml:"resolved"`
		Ambiguous bool   `yaml:"ambiguous"`
		Matched   int    `yaml:"matched"`
	} `yaml:"trust"`
	Visibility struct {
		Gated  bool `yaml:"gated"`
		Denied bool `yaml:"denied"`
	} `yaml:"visibility"`
	Proposals []struct {
		Type string `yaml:"type"`
	} `yaml:"proposals"`
	AssessmentDigest string `yaml:"assessment_digest"`
	Denial           bool   `yaml:"denial"`
	DenialReason     string `yaml:"denial_reason"`
}

// Execute runs the re-evaluation foundation pipeline for one foundation
// request document payload.
func (e *FoundationExecutor) Execute(st store.Store, payload []byte) ([]byte, error) {
	req, err := e.parse(payload)
	if err != nil {
		return nil, err
	}

	var signals []signal
	recordSignal := func(s signal) {
		signals = append(signals, s)
	}

	// Stage 1 — candidate enumeration gate (S-1). The requested candidate
	// must appear in the canonical enumeration of the persisted candidate
	// estate: a candidate outside the realised population denies
	// content-free (ADR-0126 posture).
	candRef := store.RecordRef{Class: req.Candidate.Class, ID: req.Candidate.ID}
	candRefs, err := st.Enumerate(candidateClass)
	if err != nil {
		return nil, fmt.Errorf("evolution: enumerate %s: %w", candidateClass, err)
	}
	candSignal := signal{Class: candidateClass, Enumerated: len(candRefs)}
	for _, r := range candRefs {
		if r == candRef {
			candSignal.Matched = 1
		}
	}
	recordSignal(candSignal)
	if candSignal.Matched == 0 {
		return marshalFoundationOutcome(foundationDenialOutcome(req, denialCandidateNotRealised,
			nil, nil, nil, signals, false, false))
	}

	// Stage 2 — candidate retrieval + layer-1 revalidation. A stored
	// candidate that fails revalidation is an operational inconsistency and
	// fails the execution closed.
	candDoc, err := st.Retrieve(candRef)
	if err != nil {
		return nil, fmt.Errorf("evolution: retrieve candidate %s: %w", candRef.String(), err)
	}
	if ok, violations := gen.ValidateLatticeDocument(candDoc); !ok {
		return nil, fmt.Errorf("evolution: candidate %s failed layer-1 revalidation: %v",
			candRef.String(), firstViolation(violations))
	}
	candEnv, err := parseEnvelope(candDoc)
	if err != nil {
		return nil, fmt.Errorf("evolution: candidate envelope for %s: %w", candRef.String(), err)
	}

	// Stage 3 — charter IS-3 change-type gate: the foundation consumes
	// StatusEvolution candidates only (the surface ECOS-F:7:2 commissions).
	// The gate is charter-scoped, never a register enumeration.
	if ct := candEnv.objectField("Change Type"); ct != statusEvolutionChangeType {
		return nil, store.ET1(etChannel, "E-CHANGE-TYPE-UNSUPPORTED", "Change Type",
			"candidate "+candRef.String()+" carries change type "+ct+"; the ECOS-F:7:3 foundation "+
				"consumes "+statusEvolutionChangeType+" candidates only (charter IS-3)")
	}

	// Stage 4 — subject resolution from the candidate record.
	sc, sid, ok := subjectOf(candEnv.object)
	if !ok {
		return nil, fmt.Errorf("evolution: candidate %s carries no Subject surface; operational inconsistency",
			candRef.String())
	}
	if !e.subjectClasses[sc] {
		return nil, store.ET1(etChannel, "E-REF-TYPING", "Subject",
			"candidate subject class "+sc+" is outside the register-derived subject set of "+
				candidateClass+" (the Subject typed targets ∩ the ratified single-status-surface classes; "+
				"ADR-0115 F1-D5; ADR-0118 D-8)")
	}
	statusField := e.statusFields[sc]
	subjectRef := store.RecordRef{Class: sc, ID: sid}
	subjectCtx := &subjectContext{TargetClass: sc, Identifier: sid, Realised: true}

	// Stage 5 — candidate change surface. The Suggested Change mapping must
	// be complete (to/direction) and its field must name the subject's
	// register-declared status surface; anything else fails closed.
	field, from, to, direction, ok, err := suggestedChangeOf(candEnv.object)
	if err != nil {
		return nil, fmt.Errorf("evolution: candidate %s: %w", candRef.String(), err)
	}
	if field != statusField {
		return nil, store.ET1(etChannel, "E-STATUS-FIELD-MISMATCH", "Suggested Change",
			"candidate "+candRef.String()+" proposes field "+field+", not the register-declared "+
				statusField+" surface of "+sc)
	}

	// Stage 6 — subject retrieval + status observation. The stored status
	// surface is observed as stored, never inferred; a missing surface is
	// an operational inconsistency. Drift between the stored value and the
	// candidate's proposed from rung is lawful: the candidate is a proposal,
	// not a lock, and drift is recorded, never failed.
	subjectDoc, err := st.Retrieve(subjectRef)
	if err != nil {
		if store.IsET2(err) {
			subjectCtx.Realised = false
			return marshalFoundationOutcome(foundationDenialOutcome(req, denialSubjectNotRealised,
				nil, subjectCtx, nil, signals, false, false))
		}
		return nil, fmt.Errorf("evolution: retrieve subject %s: %w", subjectRef.String(), err)
	}
	if ok, violations := gen.ValidateLatticeDocument(subjectDoc); !ok {
		return nil, fmt.Errorf("evolution: subject %s failed layer-1 revalidation: %v",
			subjectRef.String(), firstViolation(violations))
	}
	subjectEnv, err := parseEnvelope(subjectDoc)
	if err != nil {
		return nil, fmt.Errorf("evolution: subject envelope for %s: %w", subjectRef.String(), err)
	}
	stored := subjectEnv.objectField(statusField)
	if stored == "" {
		return nil, fmt.Errorf("evolution: subject %s carries no stored %s surface; operational inconsistency",
			subjectRef.String(), statusField)
	}
	drift := stored != from
	transition := &transitionContext{
		Field:     statusField,
		From:      from,
		To:        to,
		Stored:    stored,
		Direction: direction,
		Drift:     drift,
	}

	// Stage 7 — evidence retrieval + binding. The candidate's realised
	// FF-EVOLUTION-EVIDENCE basis must exist (absence denies content-free
	// with the subject reported realised) and must carry the candidate's
	// subject on its Subject surface (the candidate Evidence surface binds
	// to the subject it evidences).
	ec, eid, ok := refFieldOf(candEnv.object, "Evidence")
	if !ok {
		return nil, fmt.Errorf("evolution: candidate %s carries no Evidence surface; operational inconsistency",
			candRef.String())
	}
	if !e.evidenceClasses[ec] {
		return nil, store.ET1(etChannel, "E-REF-TYPING", "Evidence",
			"candidate evidence class "+ec+" is outside the register-derived Evidence typed-target set of "+
				candidateClass)
	}
	evidenceRef := store.RecordRef{Class: ec, ID: eid}
	evidenceCtx := &subjectContext{TargetClass: ec, Identifier: eid, Realised: true}
	evidenceDoc, err := st.Retrieve(evidenceRef)
	if err != nil {
		if store.IsET2(err) {
			evidenceCtx.Realised = false
			return marshalFoundationOutcome(foundationDenialOutcome(req, denialEvidenceNotRealised,
				nil, subjectCtx, evidenceCtx, signals, false, false))
		}
		return nil, fmt.Errorf("evolution: retrieve evidence %s: %w", evidenceRef.String(), err)
	}
	if ok, violations := gen.ValidateLatticeDocument(evidenceDoc); !ok {
		return nil, fmt.Errorf("evolution: evidence %s failed layer-1 revalidation: %v",
			evidenceRef.String(), firstViolation(violations))
	}
	evidenceEnv, err := parseEnvelope(evidenceDoc)
	if err != nil {
		return nil, fmt.Errorf("evolution: evidence envelope for %s: %w", evidenceRef.String(), err)
	}
	esc, esid, ok := subjectOf(evidenceEnv.object)
	if !ok {
		return nil, fmt.Errorf("evolution: evidence %s carries no Subject surface; operational inconsistency",
			evidenceRef.String())
	}
	if esc != sc || esid != sid {
		return nil, store.ET1(etChannel, "E-EVIDENCE-SUBJECT-MISMATCH", "subject",
			"the realised evidence "+evidenceRef.String()+" carries subject "+esc+"/"+esid+
				", not the candidate subject "+subjectRef.String()+
				" (the candidate Evidence surface binds to the subject it evidences)")
	}

	// Stage 8 — realised view build (subject + evidence; read-only) for the
	// foundation's own B-7/B-6 consumption. The view holds only realised
	// records (layer-1-admitted documents).
	view := semantic.NewCorpusView(e.engine.Corpus())
	if err := view.AddDocument(subjectDoc); err != nil {
		return nil, fmt.Errorf("evolution: view build for subject %s: %w", subjectRef.String(), err)
	}
	if err := view.AddDocument(evidenceDoc); err != nil {
		return nil, fmt.Errorf("evolution: view build for evidence %s: %w", evidenceRef.String(), err)
	}

	// Stage 9 — visibility consumption at access (charter D-4 doctrine),
	// mirroring the certified ECOS-F:7:1 posture. A refused evaluation
	// denies the execution uniformly and content-free (ADR-0133 D-9).
	gated, denied, visProposals, err := evaluateVisibility(e.runtime, subjectDoc, view, sc)
	if err != nil {
		return nil, err
	}
	if denied {
		return marshalFoundationOutcome(foundationDenialOutcome(req, denialVisibilityDenied,
			nil, subjectCtx, evidenceCtx, signals, gated, denied))
	}
	visibilityText := visibilityConfiguredText
	if gated {
		visibilityText = visibilityEvaluatedText
	}

	// Stage 10 — trust consumption at use (charter D-3 doctrine). Postures
	// are enumerated read-only, matched to the subject identity, and
	// evaluated through the behaviour runtime per execution; nothing is
	// cached (ADR-0134 D-4). Divergence resolves None.
	postures, err := enumeratePostures(st, view)
	if err != nil {
		return nil, err
	}
	matched := make([]posture, 0, 1)
	for _, p := range postures {
		if p.subject == sid {
			matched = append(matched, p)
		}
	}
	resolved, ambiguous, trustProposals, err := resolveTrust(e.runtime, matched, view)
	if err != nil {
		return nil, err
	}

	// Stage 11 — B-11 assessment integration (S-2). The certified
	// assessment surface executes fresh against the same store; its
	// deterministic outcome supplies the digest, the proposal count and the
	// trust resolution. A visibility denial inside the integrated
	// assessment denies the foundation execution content-free; any other
	// assessment denial is an operational inconsistency.
	assessPayload, err := buildAssessmentRequest(req.ID, sc, sid)
	if err != nil {
		return nil, fmt.Errorf("evolution: build assessment request: %w", err)
	}
	assessBytes, err := e.assessment.Execute(st, assessPayload)
	if err != nil {
		return nil, fmt.Errorf("evolution: integrated assessment execution: %w", err)
	}
	var assessOut assessmentOutcome
	if err := yaml.Unmarshal(assessBytes, &assessOut); err != nil {
		return nil, fmt.Errorf("evolution: decode assessment outcome: %w", err)
	}
	assessRequestID := req.ID + "-assessment"
	if assessOut.Request.ID != assessRequestID || assessOut.Request.Assessment != "evolution" ||
		assessOut.Request.Subject.TargetClass != sc || assessOut.Request.Subject.Identifier != sid {
		return nil, fmt.Errorf("evolution: assessment outcome echoes request %s/%s/%s, not the executed "+
			"request %s/evolution/%s/%s; operational inconsistency",
			assessOut.Request.ID, assessOut.Request.Assessment, assessOut.Request.Subject.TargetClass+
				"/"+assessOut.Request.Subject.Identifier,
			assessRequestID, sc, sid)
	}
	if assessOut.Denial {
		if strings.Contains(strings.ToLower(assessOut.DenialReason), "visibility") {
			return marshalFoundationOutcome(foundationDenialOutcome(req, denialVisibilityDenied,
				nil, subjectCtx, evidenceCtx, signals, gated, true))
		}
		return nil, fmt.Errorf("evolution: integrated assessment denied unexpectedly: %s; operational inconsistency",
			assessOut.DenialReason)
	}

	// Stage 12 — governance linkage resolution (S-3). The canonical
	// enumeration of the governance estate is resolved in order; a record
	// links when its recorded Governance Act proposal equals the candidate
	// reference. Linkage is evidence of recorded governance history, never
	// a grant (INV-6).
	govRefs, err := st.Enumerate(governanceClass)
	if err != nil {
		return nil, fmt.Errorf("evolution: enumerate %s: %w", governanceClass, err)
	}
	govSignal := signal{Class: governanceClass, Enumerated: len(govRefs)}
	detRefs := make([]string, 0, len(govRefs))
	detDecisions := make([]string, 0, len(govRefs))
	for _, r := range govRefs {
		doc, err := st.Retrieve(r)
		if err != nil {
			return nil, fmt.Errorf("evolution: retrieve %s: %w", r.String(), err)
		}
		if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
			return nil, fmt.Errorf("evolution: governance record %s failed layer-1 revalidation: %v",
				r.String(), firstViolation(violations))
		}
		env, err := parseEnvelope(doc)
		if err != nil {
			return nil, fmt.Errorf("evolution: governance envelope for %s: %w", r.String(), err)
		}
		proposal, decision, ok := governanceActOf(env.object)
		if !ok {
			continue
		}
		if proposal == candRef.String() {
			detRefs = append(detRefs, r.String())
			detDecisions = append(detDecisions, decision)
			govSignal.Matched++
		}
	}
	recordSignal(govSignal)
	linkage := &linkageContext{
		Determinations: len(detRefs),
		Refs:           detRefs,
		Decisions:      detDecisions,
	}

	// Stage 13 — FD trigger-event record persistence with round-trip
	// verification (S-6: Persist → Retrieve → byte identity → layer-1
	// validity). Any round-trip failure fails the execution closed — a
	// trigger-event record that cannot be read back is never reported as
	// produced.
	recordBytes, err := buildTriggerEventRecord(req, candRef, subjectRef, evidenceRef,
		statusField, stored, to, direction, detRefs, detDecisions,
		assessOut.AssessmentDigest, len(assessOut.Proposals), assessOut.Trust.Resolved,
		visibilityText)
	if err != nil {
		return nil, fmt.Errorf("evolution: build %s %s: %w", fdClass, req.RecordID, err)
	}
	recRef, err := st.Persist(recordBytes)
	if err != nil {
		return nil, fmt.Errorf("evolution: persist %s %s: %w", fdClass, req.RecordID, err)
	}
	back, err := st.Retrieve(recRef)
	if err != nil {
		return nil, fmt.Errorf("evolution: round-trip retrieve %s: %w", recRef.String(), err)
	}
	if string(back) != string(recordBytes) {
		return nil, fmt.Errorf("evolution: round-trip verification failed for %s: retrieved record is not byte-identical",
			recRef.String())
	}
	if ok, violations := gen.ValidateLatticeDocument(back); !ok {
		return nil, fmt.Errorf("evolution: round-trip verification failed for %s: retrieved record is not layer-1 valid: %v",
			recRef.String(), firstViolation(violations))
	}

	out := &FoundationOutcome{
		Kind:      "foundation",
		RequestID: req.ID,
		Provenance: provenance{
			Discipline: foundationDiscipline,
			Authority:  authorityDiscipline,
			Trust:      trustDiscipline,
			Visibility: visibilityDiscipline,
			Revision:   RegisterRevision,
		},
		Candidate: subjectContext{
			TargetClass: req.Candidate.Class,
			Identifier:  req.Candidate.ID,
			Realised:    true,
		},
		Subject:    subjectCtx,
		Evidence:   evidenceCtx,
		Transition: transition,
		Trigger:    req.Trigger,
		Linkage:    linkage,
		Assessment: &assessmentContext{
			Surface:       assessmentSurface,
			Request:       assessRequestID,
			Digest:        assessOut.AssessmentDigest,
			Proposals:     len(assessOut.Proposals),
			TrustResolved: assessOut.Trust.Resolved,
		},
		Trust: trustContext{
			Discipline:  trustDiscipline,
			Consumed:    true,
			Matched:     len(matched),
			Evaluations: len(matched),
			Resolved:    resolved,
			Ambiguous:   ambiguous,
		},
		Visibility: visibilityContext{
			Discipline: visibilityDiscipline,
			Gated:      gated,
		},
		Signals: signals,
		FoundationRecord: &recordContext{
			Ref:               recRef.String(),
			SHA256:            sha256Hex(recordBytes),
			RecordClass:       fdRecordClassTriggerEvent,
			RoundTripVerified: true,
		},
		GovernanceProposals: visProposals + trustProposals,
	}
	return marshalFoundationOutcome(out)
}

// foundationDenialOutcome assembles the content-free denial outcome for one
// denied foundation execution: the request echo (request-supplied identity,
// never record content), the governance provenance and the denial reason —
// never partial results, never denied content (ADR-0126 posture). Nothing
// persists for a denied execution.
func foundationDenialOutcome(
	req FoundationRequest,
	reason string,
	transition *transitionContext,
	subject, evidence *subjectContext,
	signals []signal,
	gated, denied bool,
) *FoundationOutcome {
	o := &FoundationOutcome{
		Kind:      "foundation",
		RequestID: req.ID,
		Provenance: provenance{
			Discipline: foundationDiscipline,
			Authority:  authorityDiscipline,
			Trust:      trustDiscipline,
			Visibility: visibilityDiscipline,
			Revision:   RegisterRevision,
		},
		Candidate: subjectContext{
			TargetClass: req.Candidate.Class,
			Identifier:  req.Candidate.ID,
			Realised:    true,
		},
		Subject:  subject,
		Evidence: evidence,
		Trigger:  req.Trigger,
		Trust: trustContext{
			Discipline: trustDiscipline,
			Resolved:   trustNoneLevel,
		},
		Visibility: visibilityContext{
			Discipline: visibilityDiscipline,
			Gated:      gated,
			Denied:     denied,
		},
		Signals: signals,
	}
	if text, ok := denialReasonText[reason]; ok {
		o.Denial = true
		o.DenialReason = text
	}
	return o
}

// buildAssessmentRequest renders the B-11 request document for one
// assessment integration (S-2).
func buildAssessmentRequest(foundationID, class, id string) ([]byte, error) {
	doc := assessmentRequestDoc{
		Request: assessmentRequestBody{
			ID:         foundationID + "-assessment",
			Assessment: "evolution",
			Subject: assessmentRequestTarget{
				TargetClass: class,
				Identifier:  id,
			},
		},
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return nil, err
	}
	enc.Close()
	return buf.Bytes(), nil
}

// governanceActOf extracts the recorded Governance Act proposal and
// decision of a governance record. A record whose Governance Act surface is
// absent or malformed reports not-matched — nothing is invented on the
// record's behalf.
func governanceActOf(object *yaml.Node) (proposal, decision string, ok bool) {
	if object == nil || object.Kind != yaml.MappingNode {
		return "", "", false
	}
	var actNode *yaml.Node
	for i := 0; i+1 < len(object.Content); i += 2 {
		if object.Content[i].Value == "Governance Act" {
			actNode = object.Content[i+1]
		}
	}
	if actNode == nil || actNode.Kind != yaml.MappingNode {
		return "", "", false
	}
	var p, d string
	for i := 0; i+1 < len(actNode.Content); i += 2 {
		key, val := actNode.Content[i].Value, actNode.Content[i+1]
		if val.Kind != yaml.ScalarNode {
			continue
		}
		switch key {
		case "proposal":
			p = val.Value
		case "decision":
			d = val.Value
		}
	}
	if p == "" {
		return "", "", false
	}
	return p, d, true
}
