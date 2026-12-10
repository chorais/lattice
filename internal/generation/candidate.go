package generation

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// RS-13 Derived Assertion Candidate Construction (ECOS-F:15 WS-D;
// AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-06, implementation
// authorised by ADDENDUM-08).
//
// RS-13 owns exactly one transform: Derived Assertion Proposal → Derived
// Assertion Candidate, using the ratified candidate representation (DG-04 ·
// WS-B-5 · M-B5-2). It is the first runtime stage producing candidate
// knowledge artefacts, and is held to the ADDENDUM-07 acceptance gates:
//
//   - a candidate is Constructed — never Invented (ADDENDUM-08 §5): every
//     field is traceable to the consumed Proposal Content, Result Content,
//     Lineage, Attribution and Evidence through a deterministic transform;
//   - fixed inputs are consumed exactly as produced (ADDENDUM-08 §4) — no
//     re-derivation, no re-classification, no re-interpretation of upstream
//     data;
//   - Proposal ≠ Candidate ≠ Assertion is preserved structurally (CI-4):
//     the condition exposes no promotion path, performs no estate writes,
//     and names no governance-decision surface — a candidate never becomes
//     knowledge or an assertion here; promotion is governance's alone
//     (Understanding Proposes — Governance Decides);
//   - mandatory provenance-grade lineage (CI-2; DP-DA-F): source
//     Understanding Event, producer attribution and evidence references;
//   - candidates are replayable, attributable and auditable (CI-3) — the
//     estate carriage reconstructs the full chain from the persisted event
//     carriage plus the deterministic conditions alone (Gate D).
//
// The candidate shape is the ratified WS-B-5-D3 register value_rule: Content,
// Status (the proposal's status recommendation carried as a recommendation —
// the ratified field name, not a governance decision), an optional Producer
// Confidence Recommendation (present means non-empty; absent remains absent,
// DP-DA-G) and mandatory Lineage. Evidence references are mappings, never
// bare strings (INV-1; IR-3).
//
// Candidates are conditions, never records: no store access, no new contract
// classes (register revision 18), no wall clock, byte-identical replay
// (UR-F3). Engram candidate construction (RS-14) and the governance handoff
// (RS-15) are out of scope here.

// CandidateGovernanceBoundary is the disclosed Generation/Governance boundary
// carried on every candidate estate (ADDENDUM-06 §6; ADDENDUM-08 §6): the
// RS-11 boundary carried forward one stage, with the promotion path narrowed
// to the remaining WS-D stages.
const CandidateGovernanceBoundary = "Proposal != Candidate != Assertion — RS-13 constructs candidates only: no knowledge status, no assertion semantics, no promotion path; candidates enter Engram construction (RS-14) and the governance handoff (RS-15) unchanged, and only governance promotes"

// CandidateEvidence is one evidence reference carried on candidate lineage:
// the consumed result §Evidence entry resolved by the proposal's citation —
// carried verbatim, never re-derived. A mapping surface, never a bare string
// (INV-1; IR-3).
type CandidateEvidence struct {
	// Ordinal is the cited §Evidence ordinal (0-based, C2-F3 posture).
	Ordinal int
	// Reference is the admitted working-set reference the evidence anchors
	// to (DG-09) — carried verbatim from the validated result.
	Reference gen.RecordReference
	// Quote is the verbatim quotation — quotation-only evidence (WS-D-UR-01
	// §5).
	Quote string
}

// CandidateLineage is the mandatory provenance-grade lineage of a candidate
// (CI-2; DP-DA-F; WS-B-5-D3; RAT-B5-2D-1): source Understanding Event,
// producer attribution, evidence references. Every field is consumed from
// the fixed inputs exactly as produced — nothing is inferred.
type CandidateLineage struct {
	// UnderstandingEvent is the identity of the source Understanding Event —
	// the event the generation chain executed under (consumed exactly as
	// produced).
	UnderstandingEvent string
	// ProducedBy is the producer attribution — no anonymous derivation
	// (DP-ID-E posture).
	ProducedBy string
	// EvidenceReferences resolve the proposal's evidence citations to the
	// result's admitted §Evidence entries, in cited order.
	EvidenceReferences []CandidateEvidence
}

// DerivedAssertionCandidate is one RS-13 condition: a candidate knowledge
// artefact constructed from one Derived Assertion Proposal over the pinned
// generation lineage. It is candidate-bearing — never knowledge, never an
// assertion, never a governance outcome (CI-4).
type DerivedAssertionCandidate struct {
	// Ordinal is 0-based contiguous in construction order (C2-F3 posture) —
	// the consumed proposal's ordinal.
	Ordinal int
	// Content is the proposal statement carried verbatim (constructed, never
	// invented — ADDENDUM-08 §5).
	Content string
	// Status is the proposal's status recommendation carried as a
	// recommendation — the ratified WS-B-5-D3 field, never a decision.
	Status string
	// ProducerConfidenceRecommendation is optional-means-optional
	// (DP-DA-G/ACM-4): absent remains absent, never defaulted.
	ProducerConfidenceRecommendation *string
	// ConfidenceFamily is the PC-02 confidence-family classification carried
	// verbatim from the consumed proposal (EXECUTION-01 §7) — a
	// classification, never a confidence value, never a governance surface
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
	// Lineage is the mandatory provenance-grade lineage (CI-2).
	Lineage CandidateLineage
	// ResultDigest / GoalDigest / StrategyDigest / WorkingSetDigest pin the
	// generation lineage the candidate is valid for (one lineage throughout).
	ResultDigest     string
	GoalDigest       string
	StrategyDigest   string
	WorkingSetDigest string
	// RequestedBy / ExecutedBy / KnowledgeState are the DP-ID-E attribution
	// inherited from the generation chain — one attribution throughout.
	RequestedBy    string
	ExecutedBy     string
	KnowledgeState string
	// Digest is the canonical candidate digest (deterministic, UR-F3).
	Digest string
}

// Carriage renders the candidate into its self-explaining mapping (MC14-F1
// posture; Gate D): the ratified WS-B-5-D3 field names, the mandatory
// lineage, the lineage pins and the attribution — the audit chain
// reconstructs the candidate from these pins plus the persisted event
// carriage alone. "Status" is the ratified candidate field carrying the
// proposal's recommendation; the carriage names no governance-decision
// surface.
func (c *DerivedAssertionCandidate) Carriage() map[string]any {
	refs := make([]map[string]any, len(c.Lineage.EvidenceReferences))
	for i, r := range c.Lineage.EvidenceReferences {
		refs[i] = map[string]any{
			"Ordinal":   r.Ordinal,
			"Reference": r.Reference.TargetClass + "/" + r.Reference.Identifier,
			"Quote":     r.Quote,
		}
	}
	pcr := "absent"
	if c.ProducerConfidenceRecommendation != nil {
		pcr = *c.ProducerConfidenceRecommendation
	}
	carriage := map[string]any{
		"Ordinal":                            strconv.Itoa(c.Ordinal),
		"Content":                            c.Content,
		"Status":                             c.Status,
		"Producer Confidence Recommendation": pcr,
		"Understanding Event":                c.Lineage.UnderstandingEvent,
		"Produced By":                        c.Lineage.ProducedBy,
		"Evidence References":                refs,
		"Result Digest":                      c.ResultDigest,
		"Goal Digest":                        c.GoalDigest,
		"Strategy Digest":                    c.StrategyDigest,
		"Working Set Digest":                 c.WorkingSetDigest,
		"Requested By":                       c.RequestedBy,
		"Executed By":                        c.ExecutedBy,
		"Knowledge State":                    c.KnowledgeState,
		"Digest":                             c.Digest,
	}
	// PC-02: the confidence family is disclosed only when carried — the
	// unconditioned carriage of record is unchanged (no invariant shift), and
	// a present family is a classification, never a governance surface
	// (ADDENDUM-02 §6).
	if c.ConfidenceFamily != "" {
		carriage["Confidence Family"] = c.ConfidenceFamily
	}
	// RL-2 (LV-2): the lens conditioning digest is disclosed only when
	// carried — the unconditioned and vocabulary-only carriages of record are
	// unchanged (no invariant shift; RL1 §11 protection).
	if c.LensConditioningDigest != "" {
		carriage["Lens Conditioning Digest"] = c.LensConditioningDigest
	}
	if c.PerspectiveSetDigest != "" {
		carriage["Perspective Set Digest"] = c.PerspectiveSetDigest
	}
	return carriage
}

// CandidateEstate is the RS-13 condition bundle: the candidates constructed
// from one RS-11 proposal estate over one pinned generation lineage, with the
// disclosed Generation/Governance boundary.
type CandidateEstate struct {
	// Candidates are 0-based contiguous in construction order.
	Candidates []DerivedAssertionCandidate
	// ProposalEstateDigest pins the consumed RS-11 estate — the transform is
	// valid for exactly that estate.
	ProposalEstateDigest string
	// Lineage pins (CI-2).
	ResultDigest     string
	GoalDigest       string
	StrategyDigest   string
	WorkingSetDigest string
	// RequestedBy / ExecutedBy / KnowledgeState attribution.
	RequestedBy    string
	ExecutedBy     string
	KnowledgeState string
	// GovernanceBoundary is the disclosed boundary posture (ADDENDUM-06 §6)
	// — carried, never implied.
	GovernanceBoundary string
	// Digest is the canonical estate digest (deterministic, UR-F3).
	Digest string
}

// Empty reports the disclosed no-candidates posture (RAT-RS13 consumption of
// RAT-RS11-D1): the proposal estate proposed nothing and the candidate estate
// records its emptiness explicitly — nothing is fabricated over it.
func (e *CandidateEstate) Empty() bool {
	return len(e.Candidates) == 0
}

// Carriage renders the candidate estate into its self-explaining mapping
// (Gate D): the consumed proposal-estate pin, lineage, attribution, the
// disclosed Generation/Governance boundary and per-candidate digests.
func (e *CandidateEstate) Carriage() map[string]any {
	digests := make([]string, len(e.Candidates))
	for i, c := range e.Candidates {
		digests[i] = c.Digest
	}
	return map[string]any{
		"Candidate Count":        strconv.Itoa(len(e.Candidates)),
		"Candidate Digests":      digests,
		"Proposal Estate Digest": e.ProposalEstateDigest,
		"Result Digest":          e.ResultDigest,
		"Goal Digest":            e.GoalDigest,
		"Strategy Digest":        e.StrategyDigest,
		"Working Set Digest":     e.WorkingSetDigest,
		"Requested By":           e.RequestedBy,
		"Executed By":            e.ExecutedBy,
		"Knowledge State":        e.KnowledgeState,
		"Governance Boundary":    e.GovernanceBoundary,
		"Digest":                 e.Digest,
	}
}

// GenerateCandidates constructs the RS-13 Derived Assertion Candidate estate
// from one RS-11 proposal estate over the pinned generation lineage and the
// source Understanding Event (ADDENDUM-06 §2: proposal validation · candidate
// construction · attribution · lineage).
//
// The candidates are Constructed — never Invented (ADDENDUM-08 §5): Content
// is the proposal statement verbatim, Status is the proposal's status
// recommendation carried as a recommendation, the producer confidence
// recommendation is carried with absent preserved as absent, and the lineage
// resolves the proposal's evidence citations against the validated result's
// admitted §Evidence entries.
//
// Refusals (all typed ET-1, fail-closed):
//
//   - nil strategy, execution, proposal estate or event — RS-13 consumes the
//     fixed inputs exactly as produced (ADDENDUM-08 §4); nothing is
//     defaulted.
//   - a proposal estate over a fabricated or tampered lineage — the estate
//     must pin the strategy/execution/result lineage exactly, its disclosed
//     governance boundary must be the ratified RS-11 boundary, and every
//     per-proposal digest must reproduce (RAT-RS13-F1/F4).
//   - an event that does not pin the estate's lineage — the source
//     Understanding Event must be non-anonymous and carry the same
//     goal/strategy/working-set/result pins; a mismatched event is a
//     fabricated lineage and is refused (RAT-RS13-F1).
//   - a proposal whose content, vocabularies, anchoring or
//     optional-confidence floors fail — every RS-11 floor is re-verified
//     fail-closed (defence in depth, RS11-F3 posture).
func GenerateCandidates(strategy *ResolvedStrategy, x *ProviderExecution, estate *ProposalEstate, event gen.UnderstandingEvent) (*CandidateEstate, error) {
	if strategy == nil {
		return nil, store.ET1("derived-assertion-candidate", "", "Understanding Strategy",
			"nil strategy — RS-13 consumes the RS-8 Understanding Strategy exactly as produced; nothing is defaulted or re-derived")
	}
	if x == nil || x.Result == nil {
		return nil, store.ET1("derived-assertion-candidate", "", "Understanding Result",
			"nil provider execution or no validated result — RS-13 consumes the RS-9 execution and the RS-10 result exactly as produced; nothing is defaulted")
	}
	if estate == nil {
		return nil, store.ET1("derived-assertion-candidate", "", "Proposal Estate",
			"nil proposal estate — RS-13 constructs candidates from the RS-11 estate exactly as produced; nothing is invented over a missing estate")
	}

	// Governance boundary floor (RAT-RS13-F4): the consumed estate must
	// disclose the ratified RS-11 boundary — an estate claiming governance
	// semantics is injected authority and is refused.
	if estate.GovernanceBoundary != ProposalGovernanceBoundary {
		return nil, store.ET1("derived-assertion-candidate", "", "Governance Boundary",
			"the consumed proposal estate does not disclose the ratified Generation/Governance boundary — an estate carrying injected governance semantics is refused (Proposal != Candidate != Assertion; RAT-RS13-F4)")
	}

	// Lineage floors (RAT-RS13-F1): the estate must pin exactly the lineage
	// the strategy, execution and result pin.
	if x.StrategyDigest != strategy.Digest {
		return nil, store.ET1("derived-assertion-candidate", "", "Strategy Digest",
			"provider execution pins strategy digest "+x.StrategyDigest+" but the declared strategy resolves to "+strategy.Digest+
				" — candidates are constructed over exactly one generation lineage; a fabricated lineage is refused")
	}
	if estate.StrategyDigest != strategy.Digest || estate.ResultDigest != x.Result.Digest ||
		estate.GoalDigest != x.GoalDigest || estate.WorkingSetDigest != x.WorkingSetDigest {
		return nil, store.ET1("derived-assertion-candidate", "", "Lineage",
			"the proposal estate lineage (result "+estate.ResultDigest+", goal "+estate.GoalDigest+", strategy "+estate.StrategyDigest+
				", working set "+estate.WorkingSetDigest+") does not match the execution lineage (result "+x.Result.Digest+", goal "+x.GoalDigest+
				", strategy "+x.StrategyDigest+", working set "+x.WorkingSetDigest+") — candidates are constructed over exactly one lineage; a fabricated lineage is refused (RAT-RS13-F1)")
	}

	// Estate integrity floor: the consumed estate must be the deterministic
	// function of its declared proposals — a tampered estate digest or a
	// fabricated per-proposal digest is refused, never carried forward.
	if estate.Digest != proposalEstateDigest(estate) {
		return nil, store.ET1("derived-assertion-candidate", "", "Proposal Estate Digest",
			"the consumed proposal estate does not reproduce its own digest — a tampered estate is refused; candidates are constructed from verified estates only (RAT-RS13-F1)")
	}

	// Source Understanding Event floors: non-anonymous identity and pinned
	// lineage exactly as carried by the ratified constructors.
	if !trimNonEmpty(event.Id) {
		return nil, store.ET1("derived-assertion-candidate", "", "Understanding Event",
			"the source Understanding Event carries no identity — candidate lineage is provenance-grade (DP-DA-F); no anonymous derivation exists (RAT-B5-2D-1)")
	}
	if event.UnderstandingProvider["Result Digest"] != x.Result.Digest ||
		event.UnderstandingProvider["Goal Digest"] != x.GoalDigest ||
		event.UnderstandingProvider["Working Set Digest"] != x.WorkingSetDigest {
		return nil, store.ET1("derived-assertion-candidate", "", "Understanding Event Lineage",
			"the source Understanding Event does not pin the generation lineage the proposal estate pins — a mismatched event is a fabricated lineage and is refused (RAT-RS13-F1)")
	}
	if event.UnderstandingStrategy["Digest"] != strategy.Digest {
		return nil, store.ET1("derived-assertion-candidate", "", "Understanding Event Strategy",
			"the source Understanding Event does not pin the resolved Understanding Strategy — a mismatched event is a fabricated lineage and is refused (RAT-RS13-F1)")
	}

	// Construction — one candidate per proposal, in proposal order; every
	// RS-11 proposal floor is re-verified fail-closed (defence in depth,
	// RS11-F3 posture).
	candidates := make([]DerivedAssertionCandidate, len(estate.Proposals))
	for i, p := range estate.Proposals {
		if p.Ordinal != i {
			return nil, store.ET1("derived-assertion-candidate", "", "Ordinals",
				"proposal "+strconv.Itoa(i)+" declares ordinal "+strconv.Itoa(p.Ordinal)+
					" — proposal ordinals are 0-based contiguous in declared order (C2-F3 posture)")
		}
		if p.Digest != proposalDigest(&p) {
			return nil, store.ET1("derived-assertion-candidate", "", "Proposal Digest",
				"proposal "+strconv.Itoa(i)+" does not reproduce its pinned digest — a fabricated proposal is refused; candidates are constructed from verified proposals only (RAT-RS13-F1)")
		}
		if !vocabularyMember(strategy.Vocabularies.ProposalClasses, p.Class) {
			return nil, store.ET1("derived-assertion-candidate", "", "Proposal Class",
				"proposal "+strconv.Itoa(i)+" declares class "+p.Class+" outside the strategy-declared proposal vocabulary — no re-classification is authorised (ADDENDUM-08 §4; WS-D-UR-01 C6)")
		}
		if !vocabularyMember(strategy.Vocabularies.StatusRecommendationClasses, p.StatusRecommendation) {
			return nil, store.ET1("derived-assertion-candidate", "", "Status",
				"proposal "+strconv.Itoa(i)+" declares status recommendation "+p.StatusRecommendation+" outside the strategy-declared recommendation vocabulary — a recommendation carried as a recommendation, never re-classified (ADDENDUM-08 §4)")
		}
		if !trimNonEmpty(p.Statement) {
			return nil, store.ET1("derived-assertion-candidate", "", "Content",
				"proposal "+strconv.Itoa(i)+" carries no statement — candidate content is the proposal statement verbatim; blank content is refused, never repaired")
		}
		if p.ProducerConfidenceRecommendation != nil && !trimNonEmpty(*p.ProducerConfidenceRecommendation) {
			return nil, store.ET1("derived-assertion-candidate", "", "Producer Confidence Recommendation",
				"proposal "+strconv.Itoa(i)+" carries a blank producer confidence recommendation — optional-means-optional: present means non-empty, absent remains absent (DP-DA-G/ACM-4 posture)")
		}
		// Evidence references resolve the proposal's citations against the
		// result's admitted §Evidence entries — consumed, never re-derived.
		refs := make([]CandidateEvidence, len(p.EvidenceOrdinals))
		for j, o := range p.EvidenceOrdinals {
			if o < 0 || o >= len(x.Result.Output.Evidence) {
				return nil, store.ET1("derived-assertion-candidate", "", "Evidence References",
					"proposal "+strconv.Itoa(i)+" cites evidence ordinal "+strconv.Itoa(o)+" outside the result's evidence range — candidate lineage anchors to the result's admitted evidence only (DG-09)")
			}
			ev := x.Result.Output.Evidence[o]
			refs[j] = CandidateEvidence{Ordinal: o, Reference: ev.Reference, Quote: ev.Quote}
		}
		c := DerivedAssertionCandidate{
			Ordinal:                          i,
			Content:                          p.Statement,
			Status:                           p.StatusRecommendation,
			ProducerConfidenceRecommendation: p.ProducerConfidenceRecommendation,
			ConfidenceFamily:                 p.ConfidenceFamily,
			LensConditioningDigest:           p.LensConditioningDigest,
			PerspectiveSetDigest:             p.PerspectiveSetDigest,
			Lineage: CandidateLineage{
				UnderstandingEvent: event.Id,
				ProducedBy:         p.ExecutedBy,
				EvidenceReferences: refs,
			},
			ResultDigest:     estate.ResultDigest,
			GoalDigest:       estate.GoalDigest,
			StrategyDigest:   estate.StrategyDigest,
			WorkingSetDigest: estate.WorkingSetDigest,
			RequestedBy:      estate.RequestedBy,
			ExecutedBy:       estate.ExecutedBy,
			KnowledgeState:   estate.KnowledgeState,
		}
		c.Digest = candidateDigest(&c)
		candidates[i] = c
	}

	e := &CandidateEstate{
		Candidates:           candidates,
		ProposalEstateDigest: estate.Digest,
		ResultDigest:         estate.ResultDigest,
		GoalDigest:           estate.GoalDigest,
		StrategyDigest:       estate.StrategyDigest,
		WorkingSetDigest:     estate.WorkingSetDigest,
		RequestedBy:          estate.RequestedBy,
		ExecutedBy:           estate.ExecutedBy,
		KnowledgeState:       estate.KnowledgeState,
		GovernanceBoundary:   CandidateGovernanceBoundary,
	}
	e.Digest = candidateEstateDigest(e)
	return e, nil
}

// ReplayCandidates replays the RS-13 candidate estate against a pinned estate
// digest: the estate is regenerated deterministically from the consumed fixed
// inputs, and any divergence from the pinned digest is refused — replay drift
// is never silently repaired and no fabricated replay state is produced
// (RAT-RS13-D3/F5; AC-RS13-10; UR-F3).
func ReplayCandidates(strategy *ResolvedStrategy, x *ProviderExecution, estate *ProposalEstate, event gen.UnderstandingEvent, pinnedDigest string) (*CandidateEstate, error) {
	e, err := GenerateCandidates(strategy, x, estate, event)
	if err != nil {
		return nil, err
	}
	if e.Digest != pinnedDigest {
		return nil, store.ET1("derived-assertion-candidate-replay", "", "Digest",
			"the replayed candidate estate does not reproduce the pinned digest — replay drift is refused; no fabricated replay state is produced (INV-8; UR-F3; RAT-RS13-F5)")
	}
	return e, nil
}

// candidateDigest digests one candidate: the ratified content fields, the
// mandatory provenance-grade lineage and the lineage pins. Deterministic; no
// wall clock.
func candidateDigest(c *DerivedAssertionCandidate) string {
	h := sha256.New()
	writeDigestLine(h, "ordinal", strconv.Itoa(c.Ordinal))
	writeDigestLine(h, "content", c.Content)
	writeDigestLine(h, "status", c.Status)
	if c.ProducerConfidenceRecommendation != nil {
		writeDigestLine(h, "producer-confidence-recommendation", *c.ProducerConfidenceRecommendation)
	} else {
		writeDigestLine(h, "producer-confidence-recommendation", "absent")
	}
	// PC-02: the confidence family enters the digest only when present — the
	// unconditioned posture of record digests byte-identically to every
	// recorded run (no invariant shift; ADDENDUM-02 §6).
	if c.ConfidenceFamily != "" {
		writeDigestLine(h, "confidence-family", c.ConfidenceFamily)
	}
	// RL-2 (LV-2): the lens conditioning digest enters the candidate digest
	// only when present — the unconditioned and vocabulary-only postures of
	// record digest byte-identically (no invariant shift; RL1 §11 protection).
	if c.LensConditioningDigest != "" {
		writeDigestLine(h, "lens-conditioning-digest", c.LensConditioningDigest)
	}
	if c.PerspectiveSetDigest != "" {
		writeDigestLine(h, "perspective-set-digest", c.PerspectiveSetDigest)
	}
	writeDigestLine(h, "understanding-event", c.Lineage.UnderstandingEvent)
	writeDigestLine(h, "produced-by", c.Lineage.ProducedBy)
	writeDigestLine(h, "evidence-reference-count", strconv.Itoa(len(c.Lineage.EvidenceReferences)))
	for _, r := range c.Lineage.EvidenceReferences {
		writeDigestLine(h, "evidence-reference", strconv.Itoa(r.Ordinal)+"\x00"+r.Reference.TargetClass+"\x00"+r.Reference.Identifier+"\x00"+r.Quote)
	}
	writeDigestLine(h, "result-digest", c.ResultDigest)
	writeDigestLine(h, "goal-digest", c.GoalDigest)
	writeDigestLine(h, "strategy-digest", c.StrategyDigest)
	writeDigestLine(h, "working-set-digest", c.WorkingSetDigest)
	writeDigestLine(h, "requested-by", c.RequestedBy)
	writeDigestLine(h, "executed-by", c.ExecutedBy)
	writeDigestLine(h, "knowledge-state", c.KnowledgeState)
	return hex.EncodeToString(h.Sum(nil))
}

// candidateEstateDigest digests the estate over the consumed proposal-estate
// pin, the lineage, attribution, disclosed governance boundary and
// per-candidate digests. Deterministic; no wall clock.
func candidateEstateDigest(e *CandidateEstate) string {
	h := sha256.New()
	writeDigestLine(h, "proposal-estate-digest", e.ProposalEstateDigest)
	writeDigestLine(h, "result-digest", e.ResultDigest)
	writeDigestLine(h, "goal-digest", e.GoalDigest)
	writeDigestLine(h, "strategy-digest", e.StrategyDigest)
	writeDigestLine(h, "working-set-digest", e.WorkingSetDigest)
	writeDigestLine(h, "requested-by", e.RequestedBy)
	writeDigestLine(h, "executed-by", e.ExecutedBy)
	writeDigestLine(h, "knowledge-state", e.KnowledgeState)
	writeDigestLine(h, "governance-boundary", e.GovernanceBoundary)
	writeDigestLine(h, "candidate-count", strconv.Itoa(len(e.Candidates)))
	for _, c := range e.Candidates {
		writeDigestLine(h, "candidate", c.Digest)
	}
	return hex.EncodeToString(h.Sum(nil))
}
