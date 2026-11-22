// Determination-artefact surface (ECOS-F:7:2 S-1; charter IS-2).
//
// The determine surface records governance determinations over realised
// status-evolution proposals. The governance decision arrives in the
// request as recorded content (ECOS-F:7:0 D-4 stage 5) and is transcribed
// verbatim into a clerical FB-GOVERNANCE-RECORDS artefact (stage 6) — the
// runtime records what governance decided, it never decides and never
// grants authority (Engines Propose, Governance Decides; Schema ≠
// Governance). The proposal and subject records are never mutated: a
// determination is a new governance record, nothing else (FB-GOVERNANCE-
// RECORDS INV-4; ECOS-F:7:2 E-1..E-5).
//
// Pipeline (each stage fails closed):
//
//	parse + validate (closed keys, ratified proposal class, closed
//	governance-outcome set, register-declared taxonomies, ratified
//	attribution names) → proposal retrieval (absence is a content-free
//	denial) → layer-1 revalidation → subject resolution from the
//	proposal's Subject surface (operational inconsistency when absent) →
//	subject retrieval (absence is a content-free denial with the
//	proposal reported realised) → revalidation → realised view build
//	(proposal + subject) → visibility consumption at access where a
//	ratified B-7 surface exists (refusal denies content-free) → trust
//	consumption at use (B-6 ASSESS per matched posture; divergence
//	resolves None) → FB-GOVERNANCE-RECORDS record persistence with
//	round-trip verification → deterministic outcome emission.
//
// No Layer-2 semantic evaluation executes in the determine pipeline: the
// determination records a governance act over an already-provenanced
// proposal; it re-observes nothing.
package determination

import (
	"fmt"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
)

// Kind identifies the hosted behavioural kind.
func (e *DetermineExecutor) Kind() invocation.Kind { return invocation.KindDetermine }

// Execute runs the determination pipeline for one determine request
// document payload.
func (e *DetermineExecutor) Execute(st store.Store, payload []byte) ([]byte, error) {
	req, err := e.parse(payload)
	if err != nil {
		return nil, err
	}

	// Stage 1 — proposal retrieval. The determination target must be a
	// realised status-evolution proposal: an absent proposal denies
	// content-free (ADR-0126 posture); the subject context is never
	// reported because the proposal surface was never observed.
	proposalRef := store.RecordRef{Class: e.proposalClass, ID: req.Proposal.ID}
	proposalDoc, err := st.Retrieve(proposalRef)
	if err != nil {
		if store.IsET2(err) {
			return marshalDetermineOutcome(determineDenialOutcome(req, denialProposalNotRealised, false, nil, false, false))
		}
		return nil, fmt.Errorf("determination: retrieve proposal %s: %w", proposalRef.String(), err)
	}

	// Stage 2 — layer-1 revalidation. Admission policy is never weakened.
	if ok, violations := gen.ValidateLatticeDocument(proposalDoc); !ok {
		return nil, fmt.Errorf("determination: proposal %s failed layer-1 revalidation: %v",
			proposalRef.String(), firstViolation(violations))
	}
	proposalEnv, err := parseEnvelope(proposalDoc)
	if err != nil {
		return nil, fmt.Errorf("determination: proposal envelope for %s: %w", proposalRef.String(), err)
	}

	// Stage 3 — subject resolution from the proposal's Subject surface. A
	// layer-1-valid FF-EVOLUTION-CANDIDATE always carries its Subject
	// surface; its absence is an operational inconsistency.
	sc, sid, ok := subjectOf(proposalEnv.object)
	if !ok {
		return nil, fmt.Errorf("determination: proposal %s carries no Subject surface; operational inconsistency",
			proposalRef.String())
	}
	subjectRef := store.RecordRef{Class: sc, ID: sid}

	// Stage 4 — subject retrieval. An absent subject denies content-free
	// with the proposal reported realised.
	subjectDoc, err := st.Retrieve(subjectRef)
	if err != nil {
		if store.IsET2(err) {
			return marshalDetermineOutcome(determineDenialOutcome(req, denialSubjectNotRealised, true,
				&subjectContext{TargetClass: sc, Identifier: sid, Realised: false}, false, false))
		}
		return nil, fmt.Errorf("determination: retrieve subject %s: %w", subjectRef.String(), err)
	}
	if ok, violations := gen.ValidateLatticeDocument(subjectDoc); !ok {
		return nil, fmt.Errorf("determination: subject %s failed layer-1 revalidation: %v",
			subjectRef.String(), firstViolation(violations))
	}

	// Stage 5 — realised view build (proposal + subject; read-only).
	view := semantic.NewCorpusView(e.engine.Corpus())
	if err := view.AddDocument(proposalDoc); err != nil {
		return nil, fmt.Errorf("determination: view build for proposal %s: %w", proposalRef.String(), err)
	}
	if err := view.AddDocument(subjectDoc); err != nil {
		return nil, fmt.Errorf("determination: view build for subject %s: %w", subjectRef.String(), err)
	}

	// Stage 6 — visibility consumption at access (charter D-4 doctrine).
	// Where a ratified B-7 ACCESS surface exists for the subject class,
	// visibility is evaluated at access through the behaviour runtime; the
	// outcome binds to this access event and nothing is cached (ADR-0133
	// D-3). A refused evaluation denies the determination uniformly and
	// content-free (ADR-0133 D-9). Subject classes without a ratified
	// access surface have a governance-configured access posture recorded
	// as unevaluated, never resolved runtime-side.
	gated, denied, visProposals, err := evaluateVisibility(e.runtime, subjectDoc, view, sc)
	if err != nil {
		return nil, err
	}
	if denied {
		return marshalDetermineOutcome(determineDenialOutcome(req, denialVisibilityDenied, true,
			&subjectContext{TargetClass: sc, Identifier: sid, Realised: true}, gated, denied))
	}

	// Stage 7 — trust consumption at use (charter D-3 doctrine). Postures
	// are enumerated read-only, matched to the subject identity, and
	// evaluated through the behaviour runtime per execution; nothing is
	// cached (ADR-0134 D-4). The resolved level is recorded in the
	// governance act's trust_resolved surface.
	postures, err := enumeratePostures(st, view)
	if err != nil {
		return nil, err
	}
	matched := make([]posture, 0, 1)
	for _, p := range postures {
		if p.subject == subjectRef.ID {
			matched = append(matched, p)
		}
	}
	resolved, ambiguous, trustProposals, err := resolveTrust(e.runtime, matched, view)
	if err != nil {
		return nil, err
	}
	proposals := visProposals + trustProposals

	// Stage 8 — FB-GOVERNANCE-RECORDS record persistence with round-trip
	// verification (S-1: Persist → Retrieve → byte identity → layer-1
	// validity). The record is clerical: the governance decision is
	// transcribed verbatim; the proposal and subject are never mutated
	// (FB-GOVERNANCE-RECORDS INV-4; ECOS-F:7:0 D-4 stage 6). Re-executing
	// the same request collides fail-closed at persistence and is
	// surfaced — the record is never overwritten.
	governanceBytes, err := buildGovernanceDocument(req, proposalRef, subjectRef, resolved)
	if err != nil {
		return nil, fmt.Errorf("determination: build %s %s: %w", governanceClass, req.RecordID, err)
	}
	recRef, err := st.Persist(governanceBytes)
	if err != nil {
		return nil, fmt.Errorf("determination: persist %s %s: %w", governanceClass, req.RecordID, err)
	}
	back, err := st.Retrieve(recRef)
	if err != nil {
		return nil, fmt.Errorf("determination: round-trip retrieve %s: %w", recRef.String(), err)
	}
	if string(back) != string(governanceBytes) {
		return nil, fmt.Errorf("determination: round-trip verification failed for %s: retrieved record is not byte-identical",
			recRef.String())
	}
	if ok, violations := gen.ValidateLatticeDocument(back); !ok {
		return nil, fmt.Errorf("determination: round-trip verification failed for %s: retrieved record is not layer-1 valid: %v",
			recRef.String(), firstViolation(violations))
	}

	out := buildDetermineOutcome(req,
		subjectContext{TargetClass: sc, Identifier: sid, Realised: true},
		gated, resolved, ambiguous, len(matched), proposals,
		recRef.String(), sha256Hex(governanceBytes))
	return marshalDetermineOutcome(out)
}
