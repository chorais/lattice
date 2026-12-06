package generation

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// HandoffGovernanceBoundary is the disclosed RS-15 boundary posture (GI-2/
// GI-5; RAT-RS15-F1/F2/F3): the handoff packages the complete generation
// record and decides nothing. Carried on every GovernanceHandoff — visible,
// replayable, enforceable.
const HandoffGovernanceBoundary = "Understanding Proposes — Governance Decides — RS-15 packages the complete generation record for governance and decides nothing: no approval, no promotion, no adoption, no assertion, no knowledge status, no governance outcome; the runtime may package, and only governance may decide"

// GovernanceHandoff is the RS-15 condition: the complete generation record —
// the Engram Candidate consumed verbatim (GI-3/GI-4: nothing hidden, nothing
// modified) — packaged for governance with its full lineage, attribution and
// digest pins, under the disclosed Runtime ≠ Governance boundary (GI-5).
// The handoff is not an approval, promotion, adoption, assertion or knowledge
// status of any kind; it names no governance-decision surface, and governance
// happens only beyond it (ADDENDUM-10 §2). Condition, never record.
type GovernanceHandoff struct {
	// UnderstandingEvent is the identity of the source Understanding Event
	// (GI-3 Event Lineage) — the event the generation chain executed under.
	UnderstandingEvent string
	// Engram is the consumed RS-14 Engram Candidate, carried verbatim (GI-3/
	// GI-4): the complete Understanding Record — Perspective, Lens, Signal
	// and Confidence lineage, evidence lineage, the Derived Assertion
	// Candidates and the provider provenance — is delivered to governance
	// exactly as produced, without modification.
	Engram EngramCandidate
	// EngramDigest pins the consumed Engram Candidate — the handoff is valid
	// for exactly that record (GI-3; replay integrity).
	EngramDigest string
	// ResultDigest / GoalDigest / StrategyDigest / WorkingSetDigest pin the
	// generation lineage (GI-3; one lineage throughout).
	ResultDigest     string
	GoalDigest       string
	StrategyDigest   string
	WorkingSetDigest string
	// RequestedBy / ExecutedBy / KnowledgeState are the DP-ID-E attribution
	// inherited from the generation chain — one attribution throughout (GI-1).
	RequestedBy    string
	ExecutedBy     string
	KnowledgeState string
	// GovernanceBoundary is the disclosed boundary posture (GI-2/GI-5) —
	// carried, never implied.
	GovernanceBoundary string
	// Digest is the canonical Governance Handoff digest (deterministic,
	// UR-F3; RAT-RS15-G4).
	Digest string
}

// Carriage renders the Governance Handoff into its self-explaining mapping
// (GI-1; Gate D): governance receives the complete generation record — the
// full Engram Candidate carriage rides nested verbatim, so the Event →
// Perspective → Lens → Result → Proposal → Candidate → Engram chain
// reconstructs from the handoff carriage plus the persisted event alone
// (AC-RS15-12). Disclosed absences are disclosed ("absent"), never
// fabricated. No top-level key names a governance-decision surface.
func (h *GovernanceHandoff) Carriage() map[string]any {
	return map[string]any{
		"Understanding Event": h.UnderstandingEvent,
		"Engram Candidate":    h.Engram.Carriage(),
		"Engram Digest":       h.EngramDigest,
		"Goal Digest":         h.GoalDigest,
		"Strategy Digest":     h.StrategyDigest,
		"Result Digest":       h.ResultDigest,
		"Working Set Digest":  h.WorkingSetDigest,
		"Requested By":        h.RequestedBy,
		"Executed By":         h.ExecutedBy,
		"Knowledge State":     h.KnowledgeState,
		"Handoff Boundary":    h.GovernanceBoundary,
		"Digest":              h.Digest,
	}
}

// GenerateGovernanceHandoff packages the RS-15 Governance Handoff from the
// consumed RS-14 Engram Candidate over the lineage the source Understanding
// Event carries (ADDENDUM-10 §2/§3: Governance Handoff Package · Handoff
// Attribution · Handoff Lineage · Handoff Replay · Handoff Auditability).
//
// The fixed inputs (ADDENDUM-10 §3) are consumed exactly as produced —
// without modification (GI-3): the event supplies the source identity, the
// lineage pins and the provider provenance; the Engram Candidate supplies
// the complete generation record, carried verbatim.
//
// Refusals (all typed ET-1, fail-closed):
//
//   - nil Engram Candidate — RS-15 packages the RS-14 record exactly as
//     produced; nothing is invented over a missing record.
//   - an Engram Candidate that does not disclose the ratified RS-14 boundary
//     — injected governance semantics are refused (RAT-RS15-F4).
//   - an Engram Candidate that does not reproduce its own digest, or a
//     nested candidate that does not reproduce its pinned digest — a
//     fabricated record is refused, never packaged (RAT-RS15-F4/F1).
//   - an event that does not pin the Engram's lineage — the source
//     Understanding Event must be non-anonymous and carry the same
//     goal/strategy/working-set/result pins; a mismatched event is a
//     fabricated lineage and is refused (RAT-RS15-F4).
//   - governance metadata fabricated — an event attribution carrying
//     governance roles (Reviewed By / Approved By) is governance standing
//     fabricated inside the runtime and is refused (RAT-RS15-F4).
//   - provider authority leakage — a provider provenance mapping naming a
//     reserved governance surface is refused (RAT-RS15-F6; Provider ≠
//     Authority).
func GenerateGovernanceHandoff(event gen.UnderstandingEvent, engram *EngramCandidate) (*GovernanceHandoff, error) {
	if engram == nil {
		return nil, store.ET1("governance-handoff", "", "Engram Candidate",
			"nil Engram Candidate — RS-15 packages the RS-14 record exactly as produced; nothing is invented over a missing record (ADDENDUM-10 §3)")
	}

	// Governance boundary floor (RAT-RS15-F4): the consumed record must
	// disclose the ratified RS-14 boundary — a record claiming governance
	// semantics is fabricated governance metadata and is refused.
	if engram.GovernanceBoundary != EngramGovernanceBoundary {
		return nil, store.ET1("governance-handoff", "", "Governance Boundary",
			"the consumed Engram Candidate does not disclose the ratified RS-14 Generation/Governance boundary — fabricated governance metadata is refused (GI-2/GI-5; RAT-RS15-F4)")
	}

	// Attribution floor: the DP-ID-E attribution is inherited from the
	// generation chain — no anonymous handoff exists (GI-1).
	if !trimNonEmpty(engram.RequestedBy) || !trimNonEmpty(engram.ExecutedBy) {
		return nil, store.ET1("governance-handoff", "", "Attribution",
			"DP-ID-E attribution roles Requested By / Executed By are mandatory — no anonymous Governance Handoff (GI-1)")
	}

	// Record integrity floor: the consumed record must be the deterministic
	// function of its declared inputs — a tampered Engram digest or a
	// fabricated per-candidate digest is refused, never packaged (GI-3:
	// preserved without modification).
	if engram.Digest != engramCandidateDigest(engram) {
		return nil, store.ET1("governance-handoff", "", "Engram Digest",
			"the consumed Engram Candidate does not reproduce its own digest — a tampered record is refused; governance receives verified records only (RAT-RS15-F4)")
	}
	for i := range engram.DerivedAssertionCandidates {
		c := &engram.DerivedAssertionCandidates[i]
		if c.Digest != candidateDigest(c) {
			return nil, store.ET1("governance-handoff", "", "Candidate Digest",
				"consumed candidate "+strconv.Itoa(i)+" does not reproduce its pinned digest — a fabricated candidate is refused; governance receives verified records only (RAT-RS15-F4)")
		}
	}

	// Source Understanding Event floors: non-anonymous identity and pinned
	// lineage exactly as carried by the ratified constructors.
	if !trimNonEmpty(event.Id) {
		return nil, store.ET1("governance-handoff", "", "Understanding Event",
			"the source Understanding Event carries no identity — handoff lineage is provenance-grade (GI-3); no anonymous packaging exists")
	}
	if event.UnderstandingProvider["Result Digest"] != engram.ResultDigest ||
		event.UnderstandingProvider["Goal Digest"] != engram.GoalDigest ||
		event.UnderstandingProvider["Working Set Digest"] != engram.WorkingSetDigest {
		return nil, store.ET1("governance-handoff", "", "Understanding Event Lineage",
			"the source Understanding Event does not pin the generation lineage the Engram Candidate pins — a mismatched event is a fabricated lineage and is refused (GI-3; RAT-RS15-F4)")
	}
	if event.UnderstandingStrategy["Digest"] != engram.StrategyDigest {
		return nil, store.ET1("governance-handoff", "", "Understanding Event Strategy",
			"the source Understanding Event does not pin the resolved Understanding Strategy — a mismatched event is a fabricated lineage and is refused (GI-3; RAT-RS15-F4)")
	}

	// Governance-metadata floor (RAT-RS15-F4): an event attribution carrying
	// governance roles carries governance standing fabricated inside the
	// runtime — the runtime may package and only governance may decide
	// (GI-5); no governance decision exists at or before the handoff.
	for _, role := range []string{"Reviewed By", "Approved By"} {
		if v, ok := event.Attribution[role]; ok {
			if s, isStr := v.(string); isStr && trimNonEmpty(s) {
				return nil, store.ET1("governance-handoff", "", role,
					"the source Understanding Event carries governance attribution role "+role+" — governance metadata is fabricated inside the runtime and is refused; the runtime may package and only governance may decide (GI-2/GI-5; RAT-RS15-F4)")
			}
		}
	}

	// Provider authority floor (RAT-RS15-F6): the consumed provider
	// provenance is provenance, never authority — a mapping naming a reserved
	// governance surface is refused (Provider != Authority).
	for key := range event.UnderstandingProvider {
		if reservedGovernanceKeys[strings.ToLower(strings.TrimSpace(key))] {
			return nil, store.ET1("governance-handoff", "", "Provider Provenance",
				"the source Understanding Event's provider provenance names the reserved governance surface "+key+
					" — Provider != Authority; the provider confers nothing (RAT-RS15-F6)")
		}
	}

	// Confidence floor: the event-carried Understanding Confidence is
	// consumed as carried — present means non-empty; absent remains absent,
	// never defaulted (defence in depth over the RS-14 record).
	if event.UnderstandingConfidence != nil && !trimNonEmpty(*event.UnderstandingConfidence) {
		return nil, store.ET1("governance-handoff", "", "Understanding Confidence",
			"the source Understanding Event carries a blank Understanding Confidence — present means non-empty; absent remains absent (DP-UE-D)")
	}

	h := &GovernanceHandoff{
		UnderstandingEvent: event.Id,
		Engram:             *engram,
		EngramDigest:       engram.Digest,
		ResultDigest:       engram.ResultDigest,
		GoalDigest:         engram.GoalDigest,
		StrategyDigest:     engram.StrategyDigest,
		WorkingSetDigest:   engram.WorkingSetDigest,
		RequestedBy:        engram.RequestedBy,
		ExecutedBy:         engram.ExecutedBy,
		KnowledgeState:     engram.KnowledgeState,
		GovernanceBoundary: HandoffGovernanceBoundary,
	}
	h.Digest = handoffDigest(h)
	return h, nil
}

// ReplayGovernanceHandoff replays the RS-15 Governance Handoff against a
// pinned digest: the handoff is regenerated deterministically from the
// consumed fixed inputs, and any divergence from the pinned digest is
// refused — replay drift is never silently repaired and no fabricated
// replay state is produced (RAT-RS15-D3/F5; AC-RS15-11; UR-F3).
func ReplayGovernanceHandoff(event gen.UnderstandingEvent, engram *EngramCandidate, pinnedDigest string) (*GovernanceHandoff, error) {
	h, err := GenerateGovernanceHandoff(event, engram)
	if err != nil {
		return nil, err
	}
	if h.Digest != pinnedDigest {
		return nil, store.ET1("governance-handoff-replay", "", "Digest",
			"the replayed Governance Handoff does not reproduce the pinned digest — replay drift is refused; no fabricated replay state is produced (INV-8; UR-F3; RAT-RS15-F5)")
	}
	return h, nil
}

// handoffDigest digests the Governance Handoff over every GI-3 surface:
// the event identity, the pinned Engram digest (which canonically covers the
// complete generation record — Perspective/Lens/Signal/Confidence lineage,
// evidence lineage, consumed candidates, provider provenance and boundary),
// the lineage pins, the attribution, the knowledge state and the disclosed
// handoff boundary. Deterministic; no wall clock.
func handoffDigest(h *GovernanceHandoff) string {
	d := sha256.New()
	writeDigestLine(d, "understanding-event", h.UnderstandingEvent)
	writeDigestLine(d, "engram-digest", h.EngramDigest)
	writeDigestLine(d, "result-digest", h.ResultDigest)
	writeDigestLine(d, "goal-digest", h.GoalDigest)
	writeDigestLine(d, "strategy-digest", h.StrategyDigest)
	writeDigestLine(d, "working-set-digest", h.WorkingSetDigest)
	writeDigestLine(d, "requested-by", h.RequestedBy)
	writeDigestLine(d, "executed-by", h.ExecutedBy)
	writeDigestLine(d, "knowledge-state", h.KnowledgeState)
	writeDigestLine(d, "handoff-boundary", h.GovernanceBoundary)
	return hex.EncodeToString(d.Sum(nil))
}
