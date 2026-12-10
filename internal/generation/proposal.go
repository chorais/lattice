package generation

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"

	"github.com/chorais/lattice/internal/store"
)

// RS-11 Derived Assertion Proposal Generation (ECOS-F:15 WS-D;
// AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-05).
//
// RS-11 owns exactly one transform: Understanding Result → Derived Assertion
// Proposals. It is the first stage capable of producing candidate knowledge
// artefacts, and therefore the stage where the Generation/Governance
// boundary is established and enforced:
//
//   - a proposal is Generated, Attributed, Replayable and Auditable
//     (PI-P1);
//   - a proposal is not knowledge, a candidate, an assertion or a
//     governance outcome (PI-P2) — the condition below declares no
//     governance-decision surface and exposes no promotion path;
//   - proposal production never promotes, approves, adopts or governs
//     (PI-P3);
//   - all proposal lineage is reconstructable from the Understanding Event,
//     the Perspective, the Lens Chain, the Understanding Result and the
//     Evidence References alone (PI-P4) — the estate pins the full
//     goal/strategy/working-set/result digest chain, which the event
//     carriage already persists.
//
// Proposals are conditions, never records: no store access, no new contract
// classes (register revision 18), no wall clock, byte-identical replay
// (UR-F3). Candidate construction (RS-13), Engram candidate construction
// (RS-14) and governance handoff (RS-15) are out of scope here.

// ProposalGovernanceBoundary is the disclosed Generation/Governance boundary
// carried on every proposal estate (ADDENDUM-05 §12): visible, replayable
// and enforceable.
const ProposalGovernanceBoundary = "Proposal != Candidate != Assertion — RS-11 holds conditions only: no knowledge status, no governance standing, no promotion authority; promotion occurs only through RS-13..RS-15 under governance"

// DerivedAssertionProposal is one RS-11 condition: a proposal extracted
// verbatim from the validated Understanding Result, attributed and pinned to
// the generation lineage. It is a recommendation-bearing condition — never
// knowledge, never a candidate, never an assertion, never a governance
// outcome (PI-P2).
type DerivedAssertionProposal struct {
	// Ordinal is 0-based contiguous in generation order (C2-F3 posture).
	Ordinal int
	// Class is a member of the strategy-declared proposal vocabulary
	// (WS-D-UR-01 C6).
	Class string
	// Statement is carried verbatim from the provider document — the runtime
	// never rewrites provider content.
	Statement string
	// EvidenceOrdinals cite the result's §Evidence entries by 0-based
	// ordinal; anchoring to the admitted estate was enforced at RS-10 and is
	// re-verified here (DG-09).
	EvidenceOrdinals []int
	// StatusRecommendation is a strategy-declared recommendation — a
	// recommendation, never a decision (RAT-RS11-F2 posture).
	StatusRecommendation string
	// ProducerConfidenceRecommendation is optional-means-optional
	// (DP-DA-G/ACM-4 posture): absent remains absent, never defaulted, and
	// is a recommendation — never canonical confidence.
	ProducerConfidenceRecommendation *string
	// ConfidenceFamily is the PC-02 confidence-family classification carried
	// verbatim from the validated Understanding Result (EXECUTION-01 §7):
	// a classification, never a confidence value, never a governance surface
	// (ADDENDUM-02 §6). Optional-means-optional: absent remains absent.
	ConfidenceFamily string
	// LensConditioningDigest is LV-2 (RL-2): the canonical digest of the
	// declared lens conditioning carriage of the generating execution —
	// carried verbatim as a conditioning provenance pin, never a governance
	// surface. Optional-means-optional: absent remains absent.
	LensConditioningDigest string
	// PerspectiveSetDigest is MPV-RL-1: the canonical digest of the declared
	// perspective set and conflict strategy of the generating execution —
	// carried verbatim as a conditioning provenance pin, never a governance
	// surface. Optional-means-optional: absent remains absent.
	PerspectiveSetDigest string
	// Lineage pins (PI-P4): the estate is valid for exactly this generation
	// lineage.
	ResultDigest     string
	GoalDigest       string
	StrategyDigest   string
	WorkingSetDigest string
	// RequestedBy / ExecutedBy / KnowledgeState are the DP-ID-E attribution
	// inherited from the generation chain — one attribution throughout.
	RequestedBy    string
	ExecutedBy     string
	KnowledgeState string
	// Digest is the canonical proposal digest (deterministic, UR-F3).
	Digest string
}

// ProposalEstate is the RS-11 condition bundle: the proposals generated from
// one validated Understanding Result over one pinned generation lineage,
// with the disclosed Generation/Governance boundary.
type ProposalEstate struct {
	// Proposals are 0-based contiguous in generation order.
	Proposals []DerivedAssertionProposal
	// Lineage pins (PI-P4).
	ResultDigest     string
	GoalDigest       string
	StrategyDigest   string
	WorkingSetDigest string
	// RequestedBy / ExecutedBy / KnowledgeState attribution.
	RequestedBy    string
	ExecutedBy     string
	KnowledgeState string
	// GovernanceBoundary is the disclosed boundary posture (ADDENDUM-05
	// §12) — carried, never implied.
	GovernanceBoundary string
	// Digest is the canonical estate digest (deterministic, UR-F3).
	Digest string
}

// Empty reports the disclosed no-proposals posture (RAT-RS11-D1): the result
// proposed nothing and the estate records its emptiness explicitly — nothing
// is fabricated over it.
func (e *ProposalEstate) Empty() bool {
	return len(e.Proposals) == 0
}

// Carriage renders the proposal estate into its self-explaining mapping
// (MC14-F1 posture; RAT-RS11-G5): lineage, attribution, the disclosed
// Generation/Governance boundary and per-proposal digests — the audit chain
// reconstructs the estate from these pins plus the persisted event carriage
// alone. No key names a governance-decision surface.
func (e *ProposalEstate) Carriage() map[string]any {
	digests := make([]string, len(e.Proposals))
	for i, p := range e.Proposals {
		digests[i] = p.Digest
	}
	return map[string]any{
		"Proposal Count":      strconv.Itoa(len(e.Proposals)),
		"Proposal Digests":    digests,
		"Result Digest":       e.ResultDigest,
		"Goal Digest":         e.GoalDigest,
		"Strategy Digest":     e.StrategyDigest,
		"Working Set Digest":  e.WorkingSetDigest,
		"Requested By":        e.RequestedBy,
		"Executed By":         e.ExecutedBy,
		"Knowledge State":     e.KnowledgeState,
		"Governance Boundary": e.GovernanceBoundary,
		"Digest":              e.Digest,
	}
}

// GenerateProposals generates the RS-11 Derived Assertion Proposal estate
// from one validated RS-10 Understanding Result over the pinned generation
// lineage (ADDENDUM-05 §2: extraction · validation · attribution).
//
// Refusals (all typed ET-1, fail-closed):
//
//   - nil strategy, execution or result — RS-11 consumes the RS-8 strategy
//     and the RS-10 result exactly as produced; nothing is defaulted.
//   - lineage mismatch between the strategy, the execution and the result —
//     a proposal estate is valid for exactly one generation lineage; a
//     fabricated lineage is refused (RAT-RS11-F1).
//   - a proposal whose class or status recommendation falls outside the
//     strategy-declared vocabularies — re-verified fail-closed even though
//     RS-10 already enforced membership (WS-D-UR-01 C6; RAT-RS11-F5
//     posture: provider-injected authority surfaces are structurally
//     absent and vocabulary-external values are refused).
//   - a blank statement or blank present producer-confidence recommendation
//     — carried content is never skipped, never repaired.
//   - evidence ordinals outside the result's §Evidence range — anchoring to
//     the admitted estate only (DG-09).
//
// Provider content is carried verbatim; the runtime derives only ordinals,
// lineage pins, attribution and digests.
func GenerateProposals(strategy *ResolvedStrategy, x *ProviderExecution) (*ProposalEstate, error) {
	if strategy == nil {
		return nil, store.ET1("derived-assertion-proposal", "", "Strategy",
			"nil strategy — RS-11 consumes the RS-8 Understanding Strategy exactly as produced; nothing is defaulted or re-derived")
	}
	if x == nil {
		return nil, store.ET1("derived-assertion-proposal", "", "Provider Execution",
			"nil provider execution — RS-11 consumes the RS-9 execution condition exactly as produced; nothing is defaulted")
	}
	if x.Result == nil {
		return nil, store.ET1("derived-assertion-proposal", "", "Understanding Result",
			"provider execution carries no validated Understanding Result — RS-11 generates proposals from validated results only (RAT-RS11-F1 posture)")
	}
	r := x.Result

	// Lineage floors (RAT-RS11-F1): strategy, execution and result must pin
	// one identical generation lineage. A mismatch anywhere is a fabricated
	// lineage and is refused.
	if x.StrategyDigest != strategy.Digest {
		return nil, store.ET1("derived-assertion-proposal", "", "Strategy Digest",
			"provider execution pins strategy digest "+x.StrategyDigest+" but the declared strategy resolves to "+strategy.Digest+
				" — the proposal estate is valid for exactly one generation lineage; a fabricated lineage is refused")
	}
	if r.StrategyDigest != strategy.Digest || r.GoalDigest != x.GoalDigest || r.WorkingSetDigest != x.WorkingSetDigest {
		return nil, store.ET1("derived-assertion-proposal", "", "Lineage",
			"understanding result lineage (goal "+r.GoalDigest+", strategy "+r.StrategyDigest+", working set "+r.WorkingSetDigest+
				") does not match the provider execution lineage (goal "+x.GoalDigest+", strategy "+x.StrategyDigest+", working set "+x.WorkingSetDigest+
				") — a proposal estate is generated over exactly one lineage; a fabricated lineage is refused (RAT-RS11-F1)")
	}

	// Extraction — the provider content flows verbatim into the proposal
	// estate; the runtime derives ordinals, lineage, attribution and
	// digests. Every RS-10 validation floor is re-verified fail-closed
	// (ADDENDUM-05 §2 Proposal Validation).
	proposals := make([]DerivedAssertionProposal, len(r.Output.ProposedAssertions))
	for i, p := range r.Output.ProposedAssertions {
		if p.Ordinal != i {
			return nil, store.ET1("derived-assertion-proposal", "", "Ordinals",
				"assertion proposal "+strconv.Itoa(i)+" declares ordinal "+strconv.Itoa(p.Ordinal)+
					" — proposal ordinals are 0-based contiguous in declared order (C2-F3 posture)")
		}
		if !vocabularyMember(strategy.Vocabularies.ProposalClasses, p.Class) {
			return nil, store.ET1("derived-assertion-proposal", "", "Proposal Class",
				"assertion proposal "+strconv.Itoa(i)+" declares class "+p.Class+" outside the strategy-declared proposal vocabulary — no global taxonomy exists; membership is per strategy (WS-D-UR-01 C6; RAT-RS11-F5 posture)")
		}
		if !vocabularyMember(strategy.Vocabularies.StatusRecommendationClasses, p.StatusRecommendation) {
			return nil, store.ET1("derived-assertion-proposal", "", "Status Recommendation",
				"assertion proposal "+strconv.Itoa(i)+" declares status recommendation "+p.StatusRecommendation+" outside the strategy-declared recommendation vocabulary — a recommendation, never a decision (RAT-RS11-F2 posture; WS-D-UR-01 C6)")
		}
		if !trimNonEmpty(p.Statement) {
			return nil, store.ET1("derived-assertion-proposal", "", "Statement",
				"assertion proposal "+strconv.Itoa(i)+" carries no statement — carried content is never skipped, never repaired")
		}
		for _, o := range p.EvidenceOrdinals {
			if o < 0 || o >= len(r.Output.Evidence) {
				return nil, store.ET1("derived-assertion-proposal", "", "Evidence Ordinals",
					"assertion proposal "+strconv.Itoa(i)+" cites evidence ordinal "+strconv.Itoa(o)+" outside the result's evidence range — proposals anchor to the result's admitted evidence only (DG-09)")
			}
		}
		if p.ProducerConfidenceRecommendation != nil && !trimNonEmpty(*p.ProducerConfidenceRecommendation) {
			return nil, store.ET1("derived-assertion-proposal", "", "Producer Confidence Recommendation",
				"assertion proposal "+strconv.Itoa(i)+" carries a blank producer confidence recommendation — optional-means-optional: present means non-empty, absent remains absent (DP-DA-G/ACM-4 posture)")
		}
		pr := DerivedAssertionProposal{
			Ordinal:                          i,
			Class:                            p.Class,
			Statement:                        p.Statement,
			StatusRecommendation:             p.StatusRecommendation,
			ProducerConfidenceRecommendation: p.ProducerConfidenceRecommendation,
			ConfidenceFamily:                 p.ConfidenceFamily,
			LensConditioningDigest:           x.LensConditioningDigest,
			PerspectiveSetDigest:             x.PerspectiveSetDigest,
			ResultDigest:                     r.Digest,
			GoalDigest:                       x.GoalDigest,
			StrategyDigest:                   strategy.Digest,
			WorkingSetDigest:                 x.WorkingSetDigest,
			RequestedBy:                      x.RequestedBy,
			ExecutedBy:                       x.ExecutedBy,
			KnowledgeState:                   x.KnowledgeState,
		}
		pr.EvidenceOrdinals = append([]int(nil), p.EvidenceOrdinals...)
		pr.Digest = proposalDigest(&pr)
		proposals[i] = pr
	}

	e := &ProposalEstate{
		Proposals:          proposals,
		ResultDigest:       r.Digest,
		GoalDigest:         x.GoalDigest,
		StrategyDigest:     strategy.Digest,
		WorkingSetDigest:   x.WorkingSetDigest,
		RequestedBy:        x.RequestedBy,
		ExecutedBy:         x.ExecutedBy,
		KnowledgeState:     x.KnowledgeState,
		GovernanceBoundary: ProposalGovernanceBoundary,
	}
	e.Digest = proposalEstateDigest(e)
	return e, nil
}

// ReplayProposals replays the RS-11 proposal estate against a pinned estate
// digest: the estate is regenerated deterministically from the validated
// result and the pinned lineage, and any divergence from the pinned digest
// is refused — replay drift is never silently repaired and no fabricated
// replay state is produced (RAT-RS11-D4; AC-RS11-10; UR-F3).
func ReplayProposals(strategy *ResolvedStrategy, x *ProviderExecution, pinnedDigest string) (*ProposalEstate, error) {
	e, err := GenerateProposals(strategy, x)
	if err != nil {
		return nil, err
	}
	if e.Digest != pinnedDigest {
		return nil, store.ET1("derived-assertion-proposal-replay", "", "Digest",
			"the replayed proposal estate does not reproduce the pinned digest — replay drift is refused; no fabricated replay state is produced (INV-8; UR-F3; RAT-RS11-D4)")
	}
	return e, nil
}

// proposalDigest digests one proposal: content, evidence anchoring,
// recommendation and lineage pins. Deterministic; no wall clock.
func proposalDigest(p *DerivedAssertionProposal) string {
	h := sha256.New()
	writeDigestLine(h, "ordinal", strconv.Itoa(p.Ordinal))
	writeDigestLine(h, "class", p.Class)
	writeDigestLine(h, "statement", p.Statement)
	writeDigestLine(h, "status-recommendation", p.StatusRecommendation)
	if p.ProducerConfidenceRecommendation != nil {
		writeDigestLine(h, "producer-confidence-recommendation", *p.ProducerConfidenceRecommendation)
	} else {
		writeDigestLine(h, "producer-confidence-recommendation", "absent")
	}
	// PC-02: the confidence family enters the digest only when present — the
	// unconditioned posture of record digests byte-identically to every
	// recorded run (no invariant shift; ADDENDUM-02 §6).
	if p.ConfidenceFamily != "" {
		writeDigestLine(h, "confidence-family", p.ConfidenceFamily)
	}
	// RL-2 (LV-2): the lens conditioning digest enters the proposal digest
	// only when present — the unconditioned and vocabulary-only postures of
	// record digest byte-identically (no invariant shift; RL1 §11 protection).
	if p.LensConditioningDigest != "" {
		writeDigestLine(h, "lens-conditioning-digest", p.LensConditioningDigest)
	}
	if p.PerspectiveSetDigest != "" {
		writeDigestLine(h, "perspective-set-digest", p.PerspectiveSetDigest)
	}
	writeDigestLine(h, "evidence-ordinals", ordinalList(p.EvidenceOrdinals))
	writeDigestLine(h, "result-digest", p.ResultDigest)
	writeDigestLine(h, "goal-digest", p.GoalDigest)
	writeDigestLine(h, "strategy-digest", p.StrategyDigest)
	writeDigestLine(h, "working-set-digest", p.WorkingSetDigest)
	writeDigestLine(h, "requested-by", p.RequestedBy)
	writeDigestLine(h, "executed-by", p.ExecutedBy)
	writeDigestLine(h, "knowledge-state", p.KnowledgeState)
	return hex.EncodeToString(h.Sum(nil))
}

// proposalEstateDigest digests the estate over its lineage, attribution,
// disclosed governance boundary and per-proposal digests. Deterministic; no
// wall clock.
func proposalEstateDigest(e *ProposalEstate) string {
	h := sha256.New()
	writeDigestLine(h, "result-digest", e.ResultDigest)
	writeDigestLine(h, "goal-digest", e.GoalDigest)
	writeDigestLine(h, "strategy-digest", e.StrategyDigest)
	writeDigestLine(h, "working-set-digest", e.WorkingSetDigest)
	writeDigestLine(h, "requested-by", e.RequestedBy)
	writeDigestLine(h, "executed-by", e.ExecutedBy)
	writeDigestLine(h, "knowledge-state", e.KnowledgeState)
	writeDigestLine(h, "governance-boundary", e.GovernanceBoundary)
	writeDigestLine(h, "proposal-count", strconv.Itoa(len(e.Proposals)))
	for _, p := range e.Proposals {
		writeDigestLine(h, "proposal", p.Digest)
	}
	return hex.EncodeToString(h.Sum(nil))
}
