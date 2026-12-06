// RS-11 Derived Assertion Proposal Generation verification suite (ECOS-F:15
// WS-D; AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-05).
//
// Covered: the golden proposal estate (RAT-RS11-G1..G5 — generation, lineage,
// attribution, replay, audit reconstruction), the disclosed dark postures
// (RAT-RS11-D1..D4 — explicit empty estate, absent producer confidence
// preserved, no-recommendation replay, historical replay with drift
// refusal) and the failure postures (RAT-RS11-F1..F5 — fabricated lineage,
// self-promotion surfaces, automatic candidate/assertion promotion,
// provider-injected authority), all under the Generation/Governance
// boundary of ADDENDUM-05 §12.
package generation

import (
	"fmt"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// generateProposalsOverEcho resolves the generation intent, executes the
// echo provider and generates the RS-11 proposal estate — the golden
// fixture for the RS-11 suite.
func generateProposalsOverEcho(t *testing.T, id, goal string) (store.Store, *ResolvedStrategy, *ResolvedReasoningGoal, *ProviderExecution, *ProposalEstate) {
	t.Helper()
	providerStore, ws, g, s := resolveGenerationIntent(t, id, goal)
	x, err := ExecuteProvider(NewEchoProvider("generation-echo", "v1"), ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute provider: %v", err)
	}
	e, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals: %v", err)
	}
	return providerStore, s, g, x, e
}

// TestRS11ProposalsGolden — Golden G1..G3: the validated Understanding
// Result produces Derived Assertion Proposals (G1) with complete lineage
// (G2) and complete attribution (G3); provider content is carried verbatim,
// the Generation/Governance boundary is disclosed, ordinals are 0-based
// contiguous, and the estate writes nothing to the register (PI-P2/P3 —
// conditions, not records).
func TestRS11ProposalsGolden(t *testing.T) {
	providerStore, s, _, x, e := generateProposalsOverEcho(t, "fa-perspective-d-pr-golden", "realise understanding generation")

	// G1 — generation: one proposal per admitted item (echo posture),
	// content carried verbatim from the validated result.
	if len(e.Proposals) != len(x.Result.Output.ProposedAssertions) {
		t.Fatalf("proposal count diverges from result proposals: %d vs %d", len(e.Proposals), len(x.Result.Output.ProposedAssertions))
	}
	if len(e.Proposals) == 0 || e.Empty() {
		t.Fatalf("golden estate unexpectedly empty")
	}
	for i, p := range e.Proposals {
		src := x.Result.Output.ProposedAssertions[i]
		if p.Ordinal != i {
			t.Fatalf("proposal %d ordinal %d — ordinals are 0-based contiguous", i, p.Ordinal)
		}
		if p.Statement != src.Statement || p.Class != src.Class || p.StatusRecommendation != src.StatusRecommendation {
			t.Fatalf("proposal %d content not carried verbatim: %+v vs %+v", i, p, src)
		}
		if fmt.Sprint(p.EvidenceOrdinals) != fmt.Sprint(src.EvidenceOrdinals) {
			t.Fatalf("proposal %d evidence anchoring diverges: %v vs %v", i, p.EvidenceOrdinals, src.EvidenceOrdinals)
		}
		if p.Digest == "" {
			t.Fatalf("proposal %d carries no digest", i)
		}
	}

	// G2 — lineage: the estate pins the full generation lineage (PI-P4).
	for _, p := range e.Proposals {
		if p.ResultDigest != x.Result.Digest || p.GoalDigest != x.GoalDigest ||
			p.StrategyDigest != s.Digest || p.WorkingSetDigest != x.WorkingSetDigest {
			t.Fatalf("proposal %d lineage incomplete: %+v", p.Ordinal, p)
		}
	}
	if e.ResultDigest != x.Result.Digest || e.GoalDigest != x.GoalDigest ||
		e.StrategyDigest != s.Digest || e.WorkingSetDigest != x.WorkingSetDigest {
		t.Fatalf("estate lineage incomplete: %+v", e)
	}

	// G3 — attribution: one DP-ID-E attribution across the chain.
	if e.RequestedBy != "requested-by" || e.ExecutedBy != "executed-by" || e.KnowledgeState == "" {
		t.Fatalf("estate attribution incomplete: %+v", e)
	}

	// The disclosed Generation/Governance boundary (ADDENDUM-05 §12).
	if e.GovernanceBoundary != ProposalGovernanceBoundary {
		t.Fatalf("governance boundary not disclosed: %q", e.GovernanceBoundary)
	}

	// Carriage is self-explaining and names no governance-decision surface.
	c := e.Carriage()
	if c["Digest"] != e.Digest || c["Result Digest"] != e.ResultDigest {
		t.Fatalf("carriage does not pin the estate: %v", c)
	}

	// Conditions, not records: the register is untouched.
	assertNoEstateWrites(t, providerStore)
}

// TestRS11ProposalReplayGolden — Golden G4: the proposal estate replays
// deterministically — regeneration over identical inputs reproduces the
// pinned digest byte-identically (UR-F3), and the ratified replay entry
// refuses drift.
func TestRS11ProposalReplayGolden(t *testing.T) {
	_, s, _, x, e := generateProposalsOverEcho(t, "fa-perspective-d-pr-replay", "realise understanding generation")

	e2, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("regenerate proposals: %v", err)
	}
	if e2.Digest != e.Digest {
		t.Fatalf("proposal estate is not deterministic: %s vs %s", e2.Digest, e.Digest)
	}
	r, err := ReplayProposals(s, x, e.Digest)
	if err != nil {
		t.Fatalf("replay proposals: %v", err)
	}
	if r.Digest != e.Digest {
		t.Fatalf("replayed estate digest diverges: %s vs %s", r.Digest, e.Digest)
	}
}

// TestRS11ProposalAuditReconstruction — Golden G5: the audit chain
// reconstructs from persisted records alone — the Understanding Event
// carriage pins the result that produced the estate, and the estate
// carriage pins the lineage, attribution and governance boundary; the
// persisted event mapping plus the deterministic estate reproduce the whole
// chain without external state (PI-P4; MC14-F1 posture).
func TestRS11ProposalAuditReconstruction(t *testing.T) {
	providerStore, _, g, x, e := generateProposalsOverEcho(t, "fa-perspective-d-pr-audit", "realise understanding generation")

	evt, err := understandingevent.NewEvent("fa-understanding-event-d-pr-audit")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	evt, err = CarryGoal(evt, g)
	if err != nil {
		t.Fatalf("carry goal: %v", err)
	}
	evt, err = CarryProviderExecution(evt, x)
	if err != nil {
		t.Fatalf("carry provider execution: %v", err)
	}
	// The persisted event pins the result; the estate pins the same result.
	if evt.UnderstandingProvider["Result Digest"] != x.Result.Digest {
		t.Fatalf("event does not pin the result digest: %v", evt.UnderstandingProvider["Result Digest"])
	}
	if e.ResultDigest != x.Result.Digest {
		t.Fatalf("estate does not pin the result digest")
	}
	// The estate carriage reconstructs the lineage from the persisted chain.
	c := e.Carriage()
	if c["Goal Digest"] != evt.UnderstandingProvider["Goal Digest"] ||
		c["Strategy Digest"] != evt.UnderstandingProvider["Strategy Digest"] ||
		c["Working Set Digest"] != evt.UnderstandingProvider["Working Set Digest"] {
		t.Fatalf("audit chain does not reconstruct from the persisted carriage: %v vs %v", c, evt.UnderstandingProvider)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS11D1NoProposalsExplicitResult — Dark D1: a result that proposes
// nothing produces an explicitly empty estate — disclosed, deterministic,
// replayable; nothing is fabricated over the emptiness.
func TestRS11D1NoProposalsExplicitResult(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-pr-d1", "realise understanding generation")
	stub := &stubProvider{
		key: "generation-stub", version: "v1",
		posture: "Stub (disclosed empty posture)",
		out:     emptyOutput(),
	}
	x, err := ExecuteProvider(stub, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute empty provider: %v", err)
	}
	e, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals over the empty posture: %v", err)
	}
	if !e.Empty() || len(e.Proposals) != 0 {
		t.Fatalf("empty posture not disclosed: %+v", e)
	}
	if e.Digest == "" {
		t.Fatalf("empty estate carries no digest")
	}
	// The empty estate still replays deterministically.
	if _, err := ReplayProposals(s, x, e.Digest); err != nil {
		t.Fatalf("empty estate replay: %v", err)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS11D2ConfidenceAbsentPreserved — Dark D2: a proposal with no
// producer confidence recommendation keeps that absence — optional-means-
// optional: absent remains absent, never defaulted, never inferred
// (DP-DA-G/ACM-4 posture). The echo posture emits no producer confidence.
func TestRS11D2ConfidenceAbsentPreserved(t *testing.T) {
	_, _, _, _, e := generateProposalsOverEcho(t, "fa-perspective-d-pr-d2", "realise understanding generation")
	for _, p := range e.Proposals {
		if p.ProducerConfidenceRecommendation != nil {
			t.Fatalf("proposal %d producer confidence defaulted: %q", p.Ordinal, *p.ProducerConfidenceRecommendation)
		}
	}
}

// TestRS11D3NoRecommendationReplays — Dark D3: a proposal estate whose
// proposals carry no recommendation beyond the status recommendation
// replays completely — absence is part of the digested content, and the
// replay reproduces the estate byte-identically.
func TestRS11D3NoRecommendationReplays(t *testing.T) {
	_, s, _, x, e := generateProposalsOverEcho(t, "fa-perspective-d-pr-d3", "realise understanding generation")
	for _, p := range e.Proposals {
		if p.ProducerConfidenceRecommendation != nil {
			t.Fatalf("proposal %d unexpectedly carries a producer confidence recommendation", p.Ordinal)
		}
	}
	r, err := ReplayProposals(s, x, e.Digest)
	if err != nil {
		t.Fatalf("replay over the no-recommendation estate: %v", err)
	}
	if r.Digest != e.Digest {
		t.Fatalf("no-recommendation estate replay diverges: %s vs %s", r.Digest, e.Digest)
	}
}

// TestRS11D4HistoricalReplay — Dark D4: historical replay reconstructs the
// estate equivalently from the pinned lineage, and a divergent pinned
// digest is refused as replay drift — no fabricated replay state
// (AC-RS11-10; UR-F3).
func TestRS11D4HistoricalReplay(t *testing.T) {
	_, s, _, x, e := generateProposalsOverEcho(t, "fa-perspective-d-pr-d4", "realise understanding generation")

	// Historical reconstruction: regeneration over the pinned inputs is
	// equivalent.
	e2, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("historical regeneration: %v", err)
	}
	if e2.Digest != e.Digest {
		t.Fatalf("historical reconstruction diverges: %s vs %s", e2.Digest, e.Digest)
	}
	// Replay drift is refused.
	_, err = ReplayProposals(s, x, "drifted-digest")
	wantET1(t, err, "replay drift")
	if !strings.Contains(err.Error(), "replay drift is refused") {
		t.Fatalf("drift refusal not disclosed: %v", err)
	}
}

// TestRS11F1FabricatedLineageRefused — Failure F1: a proposal estate over a
// fabricated lineage is refused — strategy, execution and result must pin
// one identical lineage; a mismatch anywhere refuses the whole estate.
func TestRS11F1FabricatedLineageRefused(t *testing.T) {
	_, s, _, x, _ := generateProposalsOverEcho(t, "fa-perspective-d-pr-f1", "realise understanding generation")

	// Fabricated strategy digest on the execution.
	xStrat := *x
	xStrat.StrategyDigest = "fabricated-strategy-digest"
	_, err := GenerateProposals(s, &xStrat)
	wantET1(t, err, "fabricated strategy digest")
	if !strings.Contains(err.Error(), "fabricated lineage is refused") {
		t.Fatalf("lineage refusal not disclosed: %v", err)
	}

	// Fabricated result lineage.
	xResult := *x
	tampered := *x.Result
	tampered.GoalDigest = "fabricated-goal-digest"
	xResult.Result = &tampered
	_, err = GenerateProposals(s, &xResult)
	wantET1(t, err, "fabricated result lineage")
}

// TestRS11F2SelfPromotionRefused — Failure F2: the proposal surface carries
// no governance-decision field — the status recommendation is a
// recommendation, and neither the proposal nor the estate carriage names a
// reserved governance surface; self-promotion is structurally absent
// (PI-P2/P3).
func TestRS11F2SelfPromotionRefused(t *testing.T) {
	_, _, _, _, e := generateProposalsOverEcho(t, "fa-perspective-d-pr-f2", "realise understanding generation")
	reserved := map[string]bool{
		"canonical confidence": true, "fact status": true, "visibility classification": true,
		"visibility": true, "approval state": true, "authority": true,
		"status": true, "approval": true,
	}
	for key := range e.Carriage() {
		if reserved[strings.ToLower(key)] {
			t.Fatalf("estate carriage names a governance-decision surface: %q", key)
		}
	}
	for _, p := range e.Proposals {
		if p.StatusRecommendation == "" {
			t.Fatalf("proposal %d carries no status recommendation — recommendations are carried, not stripped", p.Ordinal)
		}
	}
}

// TestRS11F3F4NoAutomaticPromotion — Failures F3/F4: no proposal becomes a
// candidate or an assertion automatically — RS-11 exposes no promotion
// path, writes nothing to the register (no FA-ASSERTION, no FA-ENGRAM), and
// the estate exposes no candidate or assertion output surface; consumption
// is RS-13's responsibility and governance's alone (PI-P2/P3).
func TestRS11F3F4NoAutomaticPromotion(t *testing.T) {
	providerStore, _, _, _, e := generateProposalsOverEcho(t, "fa-perspective-d-pr-f3f4", "realise understanding generation")

	// The register is untouched — no assertion or Engram record exists.
	assertNoEstateWrites(t, providerStore)

	// The estate exposes no candidate/assertion consumption surface — the
	// carriage names only lineage, attribution and the boundary.
	for key := range e.Carriage() {
		if strings.Contains(strings.ToLower(key), "candidate") || strings.Contains(strings.ToLower(key), "assertion") {
			t.Fatalf("estate carriage exposes a promotion surface: %q", key)
		}
	}

	// The disclosed boundary states the promotion path explicitly.
	if !strings.Contains(e.GovernanceBoundary, "RS-13..RS-15") {
		t.Fatalf("boundary does not disclose the promotion path: %q", e.GovernanceBoundary)
	}
}

// TestRS11F5ProviderAuthorityRefused — Failure F5: a provider attempting to
// inject authority through the proposal surface — a class or status
// recommendation outside the strategy-declared vocabularies — is refused
// fail-closed, even though RS-10 already enforced membership (defence in
// depth; RAT-RS11-F5 posture).
func TestRS11F5ProviderAuthorityRefused(t *testing.T) {
	_, s, _, x, _ := generateProposalsOverEcho(t, "fa-perspective-d-pr-f5", "realise understanding generation")

	// Injected authority through the proposal class.
	xClass := *x
	tampered := *x.Result
	pa := append([]ProviderAssertionProposal(nil), x.Result.Output.ProposedAssertions...)
	pa[0].Class = "Canonical Authority"
	tampered.Output.ProposedAssertions = pa
	xClass.Result = &tampered
	_, err := GenerateProposals(s, &xClass)
	wantET1(t, err, "provider-injected authority class")
	if !strings.Contains(err.Error(), "outside the strategy-declared proposal vocabulary") {
		t.Fatalf("authority-class refusal not disclosed: %v", err)
	}

	// Injected authority through the status recommendation.
	xStatus := *x
	tamperedStatus := *x.Result
	ps := append([]ProviderAssertionProposal(nil), x.Result.Output.ProposedAssertions...)
	ps[0].StatusRecommendation = "Governance Decision"
	tamperedStatus.Output.ProposedAssertions = ps
	xStatus.Result = &tamperedStatus
	_, err = GenerateProposals(s, &xStatus)
	wantET1(t, err, "provider-injected authority status")
	if !strings.Contains(err.Error(), "outside the strategy-declared recommendation vocabulary") {
		t.Fatalf("authority-status refusal not disclosed: %v", err)
	}
}
