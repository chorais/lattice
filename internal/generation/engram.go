package generation

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// RS-14 Engram Candidate Construction (ECOS-F:15 WS-D;
// AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-09), authorised by
// AUTHORITY-ECOS-F-15-WS-D-RS13-DISPOSITION-01 §9.
//
// RS-14 owns exactly one transform: Derived Assertion Candidate estate →
// Engram Candidate — the final generation stage before the governance
// handoff (RS-15), assembling candidate knowledge into the complete
// governance-ready Understanding artefact (ADDENDUM-09 §15). The fixed
// inputs (ADDENDUM-09 §4) are consumed exactly as produced, without
// re-derivation:
//
//   - the Understanding Event supplies the Perspective Lineage (driving
//     perspective and contributors — nil is the explicit-None posture,
//     ADR-0123 D-6, preserved never inferred), the Lens Lineage, the Signal
//     Lineage, the Understanding Confidence (DP-UE-D; absent remains
//     absent), the Provider Provenance and the event identity;
//   - the RS-13 candidate estate supplies the Derived Assertion Candidates
//     (carried verbatim — never re-derived, re-classified or
//     re-interpreted), the evidence lineage (the union of the consumed
//     candidates' evidence references, in candidate-then-citation order)
//     and the lineage pins.
//
// Invariants (ADDENDUM-09 §5):
//
//   - EI-1 — the condition carries the Understanding Event reference, the
//     Perspective, Lens, Confidence and Evidence lineage and the Derived
//     Assertion Candidates; disclosed absence (explicit-None perspective,
//     Serial empty-chain lens lineage, absent confidence) is preserved as
//     disclosed, never fabricated;
//   - EI-2 — replayable, attributable, auditable, explainable: the carriage
//     reconstructs Event → Perspective → Lens → Result → Proposal →
//     Candidate without external state (EI-5);
//   - EI-3 — an Engram Candidate is not knowledge, an assertion or a
//     governance outcome;
//   - EI-4 — it may be reviewed; it may not self-promote: the condition
//     exposes no promotion path, performs no estate writes and names no
//     governance-decision surface. Promotion is governance's alone
//     (Understanding Proposes — Governance Decides).
//
// The Engram Candidate is a condition, never a record: no store access, no
// new contract classes (register revision 18; the FA-ENGRAM record remains
// the ratified WS-B-5 shape, materialised only under governance), no wall
// clock, byte-identical replay (UR-F3). Governance handoff (RS-15) is out
// of scope here.

// EngramGovernanceBoundary is the disclosed Generation/Governance boundary
// carried on every Engram Candidate (ADDENDUM-09 §3/§5 EI-4): the RS-13
// boundary carried forward one stage, with the promotion path narrowed to
// the governance handoff.
const EngramGovernanceBoundary = "Candidate != Engram Candidate != Assertion — RS-14 assembles Engram Candidates only: no knowledge status, no assertion semantics, no promotion path; the Engram Candidate enters the governance handoff (RS-15) unchanged, and only governance promotes"

// EngramPerspectiveLineage is the Perspective Lineage of an Engram Candidate
// (EI-1): the event's driving-perspective reference and perspective
// contributors, consumed verbatim. A nil driving perspective is the
// explicit-None posture (ADR-0123 D-6) — preserved, never inferred.
type EngramPerspectiveLineage struct {
	// DrivingPerspective is the event's driving Perspective reference; nil is
	// the disclosed explicit-None posture (no Perspective executed).
	DrivingPerspective *gen.RecordReference
	// Contributors are the event's Perspective Contributors, consumed
	// verbatim.
	Contributors []gen.RecordReference
}

// EngramCandidate is one RS-14 condition: the complete governance-ready
// Understanding artefact assembled from one RS-13 candidate estate over the
// lineage the source Understanding Event carries. It is candidate-bearing —
// never knowledge, never an assertion, never a governance outcome (EI-3) —
// and it may be reviewed but may never self-promote (EI-4).
type EngramCandidate struct {
	// UnderstandingEvent is the identity of the source Understanding Event
	// (EI-1) — the event the generation chain executed under.
	UnderstandingEvent string
	// PerspectiveLineage is the event-carried Perspective Lineage (EI-1).
	PerspectiveLineage EngramPerspectiveLineage
	// LensLineage is the event-carried Lens Chain, consumed verbatim (EI-1);
	// the disclosed Serial empty-chain posture is carried as carried.
	LensLineage []map[string]any
	// SignalLineage is the event-carried Signal Carriage, consumed verbatim
	// (ADDENDUM-09 §4).
	SignalLineage []map[string]any
	// UnderstandingConfidence is the event-carried Understanding Confidence
	// (DP-UE-D; EI-1 Confidence Lineage) — absent remains absent, never
	// defaulted; the producer confidence recommendations ride the consumed
	// candidates verbatim.
	UnderstandingConfidence *string
	// EvidenceLineage is the complete evidence the Engram Candidate rests on
	// (EI-1): the union of the consumed candidates' evidence references, in
	// candidate-then-citation order — consumed, never re-derived or
	// de-duplicated (de-duplication would be re-derivation).
	EvidenceLineage []CandidateEvidence
	// DerivedAssertionCandidates are the consumed RS-13 candidates, carried
	// verbatim (EI-1; EI-5).
	DerivedAssertionCandidates []DerivedAssertionCandidate
	// ProviderProvenance is the event-carried Understanding Provider
	// mapping — provenance, never authority (DG-08 DP-ID-C; RAT-RS14-F6).
	ProviderProvenance map[string]any
	// CandidateEstateDigest pins the consumed RS-13 estate — the transform is
	// valid for exactly that estate (EI-5).
	CandidateEstateDigest string
	// ResultDigest / GoalDigest / StrategyDigest / WorkingSetDigest pin the
	// generation lineage (EI-5; one lineage throughout).
	ResultDigest     string
	GoalDigest       string
	StrategyDigest   string
	WorkingSetDigest string
	// RequestedBy / ExecutedBy / KnowledgeState are the DP-ID-E attribution
	// inherited from the generation chain — one attribution throughout.
	RequestedBy    string
	ExecutedBy     string
	KnowledgeState string
	// GovernanceBoundary is the disclosed boundary posture (EI-4) — carried,
	// never implied.
	GovernanceBoundary string
	// Digest is the canonical Engram Candidate digest (deterministic, UR-F3).
	Digest string
}

// Empty reports the disclosed no-candidates posture (RAT-RS14-D1): the
// consumed candidate estate carried no candidates and the Engram Candidate
// records its emptiness explicitly — nothing is fabricated over it.
func (e *EngramCandidate) Empty() bool {
	return len(e.DerivedAssertionCandidates) == 0
}

// Carriage renders the Engram Candidate into its self-explaining mapping
// (EI-2/EI-5; Gate D): the full Event → Perspective → Lens → Result →
// Proposal → Candidate chain reconstructs from the carriage alone — the
// consumed candidate carriages ride nested under their ratified WS-B-5-D3
// field names. Disclosed absences are disclosed ("absent"), never
// fabricated. No key names a governance-decision surface.
func (e *EngramCandidate) Carriage() map[string]any {
	dp := "absent"
	if ref := e.PerspectiveLineage.DrivingPerspective; ref != nil {
		dp = ref.TargetClass + "/" + ref.Identifier
	}
	contributors := make([]map[string]any, len(e.PerspectiveLineage.Contributors))
	for i, r := range e.PerspectiveLineage.Contributors {
		contributors[i] = map[string]any{"Reference": r.TargetClass + "/" + r.Identifier}
	}
	lens := make([]map[string]any, len(e.LensLineage))
	for i, m := range e.LensLineage {
		lens[i] = m
	}
	signals := make([]map[string]any, len(e.SignalLineage))
	for i, m := range e.SignalLineage {
		signals[i] = m
	}
	confidence := "absent"
	if e.UnderstandingConfidence != nil {
		confidence = *e.UnderstandingConfidence
	}
	evidence := make([]map[string]any, len(e.EvidenceLineage))
	for i, r := range e.EvidenceLineage {
		evidence[i] = map[string]any{
			"Ordinal":   r.Ordinal,
			"Reference": r.Reference.TargetClass + "/" + r.Reference.Identifier,
			"Quote":     r.Quote,
		}
	}
	candidates := make([]map[string]any, len(e.DerivedAssertionCandidates))
	for i := range e.DerivedAssertionCandidates {
		candidates[i] = e.DerivedAssertionCandidates[i].Carriage()
	}
	provider := make(map[string]any, len(e.ProviderProvenance))
	for k, v := range e.ProviderProvenance {
		provider[k] = v
	}
	return map[string]any{
		"Understanding Event":          e.UnderstandingEvent,
		"Driving Perspective":          dp,
		"Perspective Contributors":     contributors,
		"Lens Chain":                   lens,
		"Signal Carriage":              signals,
		"Understanding Confidence":     confidence,
		"Evidence References":          evidence,
		"Derived Assertion Candidates": candidates,
		"Provider Provenance":          provider,
		"Candidate Estate Digest":      e.CandidateEstateDigest,
		"Result Digest":                e.ResultDigest,
		"Goal Digest":                  e.GoalDigest,
		"Strategy Digest":              e.StrategyDigest,
		"Working Set Digest":           e.WorkingSetDigest,
		"Requested By":                 e.RequestedBy,
		"Executed By":                  e.ExecutedBy,
		"Knowledge State":              e.KnowledgeState,
		"Governance Boundary":          e.GovernanceBoundary,
		"Digest":                       e.Digest,
	}
}

// GenerateEngramCandidate assembles the RS-14 Engram Candidate from one RS-13
// candidate estate over the lineage the source Understanding Event carries
// (ADDENDUM-09 §2: Engram Candidate Construction · Candidate Consumption ·
// Engram Attribution · Engram Lineage · Engram Replay · Engram Auditability).
//
// The fixed inputs (ADDENDUM-09 §4) are consumed exactly as produced —
// without re-derivation: the event supplies the Perspective, Lens, Signal
// and Confidence lineage and the Provider Provenance; the estate supplies
// the Derived Assertion Candidates and the lineage pins.
//
// Refusals (all typed ET-1, fail-closed):
//
//   - nil candidate estate — RS-14 consumes the RS-13 estate exactly as
//     produced; nothing is invented over a missing estate.
//   - a candidate estate over a fabricated or tampered lineage — the estate
//     must disclose the ratified RS-13 boundary, reproduce its own digest and
//     reproduce every per-candidate digest (RAT-RS14-F1).
//   - an event that does not pin the estate's lineage — the source
//     Understanding Event must be non-anonymous and carry the same
//     goal/strategy/working-set/result pins; a mismatched event is a
//     fabricated lineage and is refused (RAT-RS14-F1).
//   - governance information injected into the chain — an event attribution
//     carrying governance roles (Reviewed By / Approved By) is governance
//     standing entering the runtime and is refused (RAT-RS14-F4).
//   - provider authority leakage — a provider provenance mapping naming a
//     reserved governance surface is refused (RAT-RS14-F6; Provider ≠
//     Authority).
func GenerateEngramCandidate(event gen.UnderstandingEvent, estate *CandidateEstate) (*EngramCandidate, error) {
	if estate == nil {
		return nil, store.ET1("engram-candidate", "", "Candidate Estate",
			"nil candidate estate — RS-14 assembles Engram Candidates from the RS-13 estate exactly as produced; nothing is invented over a missing estate")
	}

	// Governance boundary floor (RAT-RS14-F4): the consumed estate must
	// disclose the ratified RS-13 boundary — an estate claiming governance
	// semantics is injected authority and is refused.
	if estate.GovernanceBoundary != CandidateGovernanceBoundary {
		return nil, store.ET1("engram-candidate", "", "Governance Boundary",
			"the consumed candidate estate does not disclose the ratified Generation/Governance boundary — an estate carrying injected governance semantics is refused (Candidate != Engram Candidate != Assertion; RAT-RS14-F4)")
	}

	// Attribution floor: the DP-ID-E attribution is inherited from the
	// generation chain — no anonymous Engram Candidate exists.
	if !trimNonEmpty(estate.RequestedBy) || !trimNonEmpty(estate.ExecutedBy) {
		return nil, store.ET1("engram-candidate", "", "Attribution",
			"DP-ID-E attribution roles Requested By / Executed By are mandatory — no anonymous Engram Candidate")
	}

	// Estate integrity floor: the consumed estate must be the deterministic
	// function of its declared candidates — a tampered estate digest or a
	// fabricated per-candidate digest is refused, never carried forward.
	if estate.Digest != candidateEstateDigest(estate) {
		return nil, store.ET1("engram-candidate", "", "Candidate Estate Digest",
			"the consumed candidate estate does not reproduce its own digest — a tampered estate is refused; Engram Candidates are assembled from verified estates only (RAT-RS14-F1)")
	}
	for i, c := range estate.Candidates {
		if c.Digest != candidateDigest(&c) {
			return nil, store.ET1("engram-candidate", "", "Candidate Digest",
				"candidate "+strconv.Itoa(i)+" does not reproduce its pinned digest — a fabricated candidate is refused; Engram Candidates are assembled from verified candidates only (RAT-RS14-F1)")
		}
	}

	// Source Understanding Event floors: non-anonymous identity and pinned
	// lineage exactly as carried by the ratified constructors.
	if !trimNonEmpty(event.Id) {
		return nil, store.ET1("engram-candidate", "", "Understanding Event",
			"the source Understanding Event carries no identity — Engram lineage is provenance-grade (EI-5); no anonymous derivation exists (RAT-B5-2D-1)")
	}
	if event.UnderstandingProvider["Result Digest"] != estate.ResultDigest ||
		event.UnderstandingProvider["Goal Digest"] != estate.GoalDigest ||
		event.UnderstandingProvider["Working Set Digest"] != estate.WorkingSetDigest {
		return nil, store.ET1("engram-candidate", "", "Understanding Event Lineage",
			"the source Understanding Event does not pin the generation lineage the candidate estate pins — a mismatched event is a fabricated lineage and is refused (RAT-RS14-F1)")
	}
	if event.UnderstandingStrategy["Digest"] != estate.StrategyDigest {
		return nil, store.ET1("engram-candidate", "", "Understanding Event Strategy",
			"the source Understanding Event does not pin the resolved Understanding Strategy — a mismatched event is a fabricated lineage and is refused (RAT-RS14-F1)")
	}

	// Governance-role floor (RAT-RS14-F4): an event attribution carrying
	// governance roles carries governance standing into the runtime — the
	// Engram Candidate may be reviewed (EI-4) but governance happens only at
	// the RS-15 handoff and beyond.
	for _, role := range []string{"Reviewed By", "Approved By"} {
		if v, ok := event.Attribution[role]; ok {
			if s, isStr := v.(string); isStr && trimNonEmpty(s) {
				return nil, store.ET1("engram-candidate", "", role,
					"the source Understanding Event carries governance attribution role "+role+" — governance standing enters the Understanding Runtime only at the governance handoff (RS-15); an Engram Candidate carries no governance standing (EI-3/EI-4; RAT-RS14-F4)")
			}
		}
	}

	// Provider authority floor (RAT-RS14-F6): the consumed provider
	// provenance is provenance, never authority — a mapping naming a reserved
	// governance surface is refused (Provider != Authority).
	for key := range event.UnderstandingProvider {
		if reservedGovernanceKeys[strings.ToLower(strings.TrimSpace(key))] {
			return nil, store.ET1("engram-candidate", "", "Provider Provenance",
				"the source Understanding Event's provider provenance names the reserved governance surface "+key+
					" — Provider != Authority; the provider confers nothing (RAT-RS14-F6)")
		}
	}

	// Confidence floor: the event-carried Understanding Confidence is
	// consumed as carried — present means non-empty (the ratified constructor
	// refuses blanks); absent remains absent, never defaulted.
	if event.UnderstandingConfidence != nil && !trimNonEmpty(*event.UnderstandingConfidence) {
		return nil, store.ET1("engram-candidate", "", "Understanding Confidence",
			"the source Understanding Event carries a blank Understanding Confidence — present means non-empty; absent remains absent (DP-UE-D)")
	}

	// Evidence lineage: the union of the consumed candidates' evidence
	// references, in candidate-then-citation order — consumed, never
	// re-derived or de-duplicated.
	evidence := make([]CandidateEvidence, 0)
	for _, c := range estate.Candidates {
		evidence = append(evidence, c.Lineage.EvidenceReferences...)
	}

	ec := &EngramCandidate{
		UnderstandingEvent: event.Id,
		PerspectiveLineage: EngramPerspectiveLineage{
			DrivingPerspective: event.DrivingPerspective,
			Contributors:       event.PerspectiveContributors,
		},
		LensLineage:                event.LensChain,
		SignalLineage:              event.SignalCarriage,
		UnderstandingConfidence:    event.UnderstandingConfidence,
		EvidenceLineage:            evidence,
		DerivedAssertionCandidates: estate.Candidates,
		ProviderProvenance:         event.UnderstandingProvider,
		CandidateEstateDigest:      estate.Digest,
		ResultDigest:               estate.ResultDigest,
		GoalDigest:                 estate.GoalDigest,
		StrategyDigest:             estate.StrategyDigest,
		WorkingSetDigest:           estate.WorkingSetDigest,
		RequestedBy:                estate.RequestedBy,
		ExecutedBy:                 estate.ExecutedBy,
		KnowledgeState:             estate.KnowledgeState,
		GovernanceBoundary:         EngramGovernanceBoundary,
	}
	ec.Digest = engramCandidateDigest(ec)
	return ec, nil
}

// ReplayEngramCandidate replays the RS-14 Engram Candidate against a pinned
// digest: the candidate is regenerated deterministically from the consumed
// fixed inputs, and any divergence from the pinned digest is refused — replay
// drift is never silently repaired and no fabricated replay state is produced
// (RAT-RS14-D3/F5; AC-RS14-10; UR-F3).
func ReplayEngramCandidate(event gen.UnderstandingEvent, estate *CandidateEstate, pinnedDigest string) (*EngramCandidate, error) {
	ec, err := GenerateEngramCandidate(event, estate)
	if err != nil {
		return nil, err
	}
	if ec.Digest != pinnedDigest {
		return nil, store.ET1("engram-candidate-replay", "", "Digest",
			"the replayed Engram Candidate does not reproduce the pinned digest — replay drift is refused; no fabricated replay state is produced (INV-8; UR-F3; RAT-RS14-F5)")
	}
	return ec, nil
}

// engramCandidateDigest digests the Engram Candidate over every EI-1 surface:
// the event identity, the Perspective/Lens/Signal/Confidence lineage, the
// evidence lineage, the consumed candidates, the provider provenance, the
// lineage pins, the attribution and the disclosed governance boundary.
// Deterministic; no wall clock. Map- and slice-valued lineage surfaces are
// digested through their canonical rendering (sorted keys, index order).
func engramCandidateDigest(e *EngramCandidate) string {
	h := sha256.New()
	writeDigestLine(h, "understanding-event", e.UnderstandingEvent)
	writeDigestLine(h, "driving-perspective", canonicalReference(e.PerspectiveLineage.DrivingPerspective))
	writeDigestLine(h, "perspective-contributor-count", strconv.Itoa(len(e.PerspectiveLineage.Contributors)))
	for _, r := range e.PerspectiveLineage.Contributors {
		writeDigestLine(h, "perspective-contributor", canonicalReference(&r))
	}
	writeDigestLine(h, "lens-chain", canonicalAny(e.LensLineage))
	writeDigestLine(h, "signal-carriage", canonicalAny(e.SignalLineage))
	if e.UnderstandingConfidence != nil {
		writeDigestLine(h, "understanding-confidence", *e.UnderstandingConfidence)
	} else {
		writeDigestLine(h, "understanding-confidence", "absent")
	}
	writeDigestLine(h, "evidence-reference-count", strconv.Itoa(len(e.EvidenceLineage)))
	for _, r := range e.EvidenceLineage {
		writeDigestLine(h, "evidence-reference", strconv.Itoa(r.Ordinal)+"\x00"+r.Reference.TargetClass+"\x00"+r.Reference.Identifier+"\x00"+r.Quote)
	}
	writeDigestLine(h, "candidate-count", strconv.Itoa(len(e.DerivedAssertionCandidates)))
	for _, c := range e.DerivedAssertionCandidates {
		writeDigestLine(h, "candidate", c.Digest)
	}
	writeDigestLine(h, "provider-provenance", canonicalAny(e.ProviderProvenance))
	writeDigestLine(h, "candidate-estate-digest", e.CandidateEstateDigest)
	writeDigestLine(h, "result-digest", e.ResultDigest)
	writeDigestLine(h, "goal-digest", e.GoalDigest)
	writeDigestLine(h, "strategy-digest", e.StrategyDigest)
	writeDigestLine(h, "working-set-digest", e.WorkingSetDigest)
	writeDigestLine(h, "requested-by", e.RequestedBy)
	writeDigestLine(h, "executed-by", e.ExecutedBy)
	writeDigestLine(h, "knowledge-state", e.KnowledgeState)
	writeDigestLine(h, "governance-boundary", e.GovernanceBoundary)
	return hex.EncodeToString(h.Sum(nil))
}

// canonicalReference renders one record reference canonically: the typed
// target class and identifier — the identity layers only (ADR-0151; the
// additive locator/designation layers carry no semantic standing and never
// participate in digests). A nil reference renders as the explicit-None
// disclosure.
func canonicalReference(r *gen.RecordReference) string {
	if r == nil {
		return "absent (explicit-None posture)"
	}
	return r.TargetClass + "/" + r.Identifier
}

// canonicalAny renders a lineage surface canonically: strings, integers and
// booleans verbatim; mappings over sorted keys; sequences in index order —
// deterministic, wall-clock-free.
func canonicalAny(v any) string {
	switch t := v.(type) {
	case nil:
		return "\x00nil"
	case string:
		return t
	case int:
		return strconv.Itoa(t)
	case bool:
		return strconv.FormatBool(t)
	case map[string]any:
		keys := make([]string, 0, len(t))
		for k := range t {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, k+"\x00"+canonicalAny(t[k]))
		}
		return strings.Join(parts, "\x00")
	case []map[string]any:
		parts := make([]string, 0, len(t))
		for i, m := range t {
			parts = append(parts, strconv.Itoa(i)+"\x00"+canonicalAny(m))
		}
		return strings.Join(parts, "\x00")
	case []any:
		parts := make([]string, 0, len(t))
		for i, m := range t {
			parts = append(parts, strconv.Itoa(i)+"\x00"+canonicalAny(m))
		}
		return strings.Join(parts, "\x00")
	case []gen.RecordReference:
		parts := make([]string, 0, len(t))
		for i, r := range t {
			parts = append(parts, strconv.Itoa(i)+"\x00"+canonicalReference(&r))
		}
		return strings.Join(parts, "\x00")
	default:
		return fmt.Sprintf("%v", t)
	}
}
