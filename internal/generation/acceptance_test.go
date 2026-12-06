// Acceptance suite for RS-7 Reasoning Goal Resolution and RS-8 Understanding
// Strategy Resolution (ECOS-F:15 WS-D; AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01
// ADDENDUM-01 §7 Integration Matrix, §4 Golden Matrix).
//
// The RAT-D identifiers below map to the mandated verification areas:
//
//	G1 Reasoning Goal Resolution — Working Set → Reasoning Goal,
//	   explainable from the resolution carriage and the consumed synthesis.
//	G2 Strategy Resolution — Reasoning Goal → Strategy, attributable.
//	I1 Perspective → Working Set → Lens → Synthesis → Goal (→ Strategy →
//	   Event carriage) — the full generation-entry chain, integrated over
//	   the real runtime surfaces.
package generation

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/understandingevent"
)

// TestRATDG1WorkingSetToGoalExplainable — Golden G1: the reasoning goal is
// explainable — the resolution carriage answers why the goal was resolved,
// from which synthesis, over which lineage and under which attribution,
// entirely from the consumed runtime conditions (no hidden state, no
// external reconstruction; MC14-F1 posture carried into WS-D).
func TestRATDG1WorkingSetToGoalExplainable(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-d-g1-explain", map[string]any{"note": "Configuration"}))
	exec, ws, ev := chainOf(t, provider, "fa-perspective-d-g1-explain", "realise understanding generation")
	le := executeLens(t, provider, "realise understanding generation", ws, exec, ev)
	s := synthesiseLens(t, le, ev)
	g, err := ResolveReasoningGoal(s)
	if err != nil {
		t.Fatalf("resolve reasoning goal: %v", err)
	}

	// The working set the chain executed over is the lineage the goal pins:
	// the goal's working-set digest is the digest of the RS-4 outcome the
	// chain consumed, and the aim is the interpretive-aim pin that rode the
	// same invocation as the working set.
	if g.WorkingSetDigest != ws.Digest {
		t.Fatalf("goal does not pin the working set it was reached over: %s vs %s", g.WorkingSetDigest, ws.Digest)
	}
	if g.Aim != ws.ReasoningGoal {
		t.Fatalf("goal aim diverges from the working-set interpretive-aim pin: %q vs %q", g.Aim, ws.ReasoningGoal)
	}

	// Explainability: the carriage alone answers why this goal was resolved.
	c := g.Carriage()
	for _, key := range []string{"Aim", "Resolution", "Synthesis Digest", "Execution Digest", "Working Set Digest", "Requested By", "Executed By", "Provider", "Knowledge State", "Digest"} {
		if v, ok := c[key]; !ok || v == "" || v == nil {
			t.Fatalf("goal carriage does not explain %q — the resolution is not self-explaining: %+v", key, c)
		}
	}
	if !strings.Contains(g.Resolution, "RS-6 synthesis") {
		t.Fatalf("resolution posture does not name its source surface: %q", g.Resolution)
	}
}

// TestRATDG2StrategyAttributable — Golden G2: the strategy is attributable —
// it pins the consumed goal digest, carries the DP-ID-E attribution and the
// DG-08 DP-ID-C provider provenance it inherited, and its carriage answers
// who resolved it, over which goal, under which schema revision.
func TestRATDG2StrategyAttributable(t *testing.T) {
	_, goal := resolveGoalOverChain(t, "fa-perspective-d-g2-attr", "realise understanding generation")
	s, err := ResolveStrategy(goal, testStrategyDeclaration())
	if err != nil {
		t.Fatalf("resolve strategy: %v", err)
	}
	if s.GoalDigest != goal.Digest {
		t.Fatalf("strategy not attributable to the consumed goal: %s vs %s", s.GoalDigest, goal.Digest)
	}
	if s.RequestedBy == "" || s.ExecutedBy == "" || s.Provider == "" || s.KnowledgeState == "" {
		t.Fatalf("strategy carries an incomplete attribution set: %+v", s)
	}
	c := s.Carriage()
	for _, key := range []string{"Strategy ID", "Version", "Schema Version", "Vocabularies", "Goal Digest", "Requested By", "Executed By", "Provider", "Knowledge State", "Digest"} {
		if v, ok := c[key]; !ok || v == nil {
			t.Fatalf("strategy carriage does not attribute %q: %+v", key, c)
		}
	}
	vocab, ok := c["Vocabularies"].(map[string]any)
	if !ok || len(vocab) != 4 {
		t.Fatalf("strategy carriage does not carry the four-class vocabulary estate: %+v", c["Vocabularies"])
	}
}

// TestRATDI1PerspectiveToGoalIntegration — Integration I1: the full
// generation-entry chain — Perspective execution (RS-3) → Initial Working
// Set (RS-4) → Lens chain execution (RS-5) → Interpretive Synthesis (RS-6)
// → Reasoning Goal (RS-7) → Understanding Strategy (RS-8) → Understanding
// Event carriage — executes over the real runtime surfaces, the Event
// carries the ratified mappings, replay reproduces the resolutions
// byte-identically (UR-F3), and the generation stages write nothing to the
// estate (conditions, not records).
func TestRATDI1PerspectiveToGoalIntegration(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-d-i1", map[string]any{"note": "Configuration"}))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-d-i1", "realise understanding generation")
	le := executeLens(t, provider, "realise understanding generation", ws, exec, ev)
	if le.Status != lens.StatusCompleted {
		t.Fatalf("chain execution posture: %s", le.Status)
	}
	s := synthesiseLens(t, le, ev)

	goal, err := ResolveReasoningGoal(s)
	if err != nil {
		t.Fatalf("resolve reasoning goal: %v", err)
	}
	strategy, err := ResolveStrategy(goal, testStrategyDeclaration())
	if err != nil {
		t.Fatalf("resolve strategy: %v", err)
	}

	e, err := understandingevent.NewEvent("fa-understanding-event-d-i1")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	e, err = CarryGoal(e, goal)
	if err != nil {
		t.Fatalf("carry goal: %v", err)
	}
	e, err = CarryStrategy(e, strategy)
	if err != nil {
		t.Fatalf("carry strategy: %v", err)
	}
	if len(e.ReasoningGoal) == 0 || len(e.UnderstandingStrategy) == 0 {
		t.Fatalf("event carries an empty generation entry estate: goal %d keys, strategy %d keys",
			len(e.ReasoningGoal), len(e.UnderstandingStrategy))
	}

	// Replay: both resolutions reproduce byte-identically from the same
	// consumed conditions.
	if _, err := ReplayReasoningGoal(s, goal.Digest); err != nil {
		t.Fatalf("goal replay: %v", err)
	}
	if _, err := ReplayStrategy(goal, testStrategyDeclaration(), strategy.Digest); err != nil {
		t.Fatalf("strategy replay: %v", err)
	}

	// Conditions, not records: the generation stages performed no estate
	// writes (UR-F1; register revision 18).
	assertNoEstateWrites(t, provider)
}

// TestRATDI1ExplicitNonePerspectiveIntegration — the explicit-None posture
// integrates: no perspective executed, the chain rides the explicit-None
// posture, the synthesis still carries the invocation's interpretive-aim
// pin, and the goal resolves over the disclosed lineage (the empty-chain
// WS-C-2 dark posture carried into the generation entry).
func TestRATDI1ExplicitNonePerspectiveIntegration(t *testing.T) {
	provider := openProvider(t)
	req := lens.Request{Invocation: invocation("realise understanding generation")}
	ws, err := perspectiveFormNone(req.Invocation)
	if err != nil {
		t.Fatalf("form explicit-none working set: %v", err)
	}
	le, err := lens.Execute(provider, req, ws, nil, nil)
	if err != nil {
		t.Fatalf("explicit-none lens execution: %v", err)
	}
	s := synthesiseLens(t, le, nil)
	g, err := ResolveReasoningGoal(s)
	if err != nil {
		t.Fatalf("resolve reasoning goal over the explicit-none posture: %v", err)
	}
	if g.Aim != "realise understanding generation" {
		t.Fatalf("explicit-none goal aim diverges: %q", g.Aim)
	}
	if g.SynthesisDigest != s.Digest {
		t.Fatalf("explicit-none goal lineage unpinned: %s vs %s", g.SynthesisDigest, s.Digest)
	}
	// The strategy resolves over the disclosed posture and carries.
	strategy, err := ResolveStrategy(g, testStrategyDeclaration())
	if err != nil {
		t.Fatalf("resolve strategy over the explicit-none posture: %v", err)
	}
	if strategy.SchemaVersion != URSchemaVersion {
		t.Fatalf("explicit-none strategy schema unpinned: %s", strategy.SchemaVersion)
	}
}

// perspectiveFormNone forms the explicit-None working set (no executed
// perspective) — the RS-4 posture the Lens layer admits for the explicit-None
// chain.
func perspectiveFormNone(inv perspective.Invocation) (*perspective.WorkingSet, error) {
	return perspective.FormInitialWorkingSet(nil, inv, testCorpus())
}

// TestRATDI2GoalToStrategyToProviderResult — Integration I2 (Goal → Strategy
// → Provider → Result) over the real runtime surfaces: the resolved RS-7
// goal and RS-8 strategy pin the RS-9 provider execution, the execution
// validates into the RS-10 Understanding Result, the result replays
// byte-identical against its pinned digest (UR-F3), and the execution enters
// the Understanding Event only through the ratified carriage boundary. The
// chain writes nothing to the estate (conditions, not records).
func TestRATDI2GoalToStrategyToProviderResult(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-i2", "realise understanding generation")
	echo := NewEchoProvider("generation-echo", "v1")

	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute provider over the resolved intent: %v", err)
	}
	if x.GoalDigest != g.Digest || x.StrategyDigest != s.Digest || x.WorkingSetDigest != ws.Digest {
		t.Fatalf("I2 lineage unpinned: %s/%s/%s", x.GoalDigest, x.StrategyDigest, x.WorkingSetDigest)
	}

	// Replay: the result reconstructs byte-identical from the pinned digest.
	r, err := ReplayUnderstandingResult(echoOutput(t, ws, g, s), s, g, ws, x.Result.Digest)
	if err != nil {
		t.Fatalf("replay the understanding result: %v", err)
	}
	if r.Digest != x.Result.Digest {
		t.Fatalf("I2 replay digest diverges: %s vs %s", r.Digest, x.Result.Digest)
	}

	// Carriage: the execution enters the event only through the ratified
	// constructor, pinning the validated result digest.
	e, err := understandingevent.NewEvent("fa-understanding-event-d-i2")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	e, err = CarryProviderExecution(e, x)
	if err != nil {
		t.Fatalf("carry provider execution: %v", err)
	}
	if e.UnderstandingProvider["Result Digest"] != x.Result.Digest {
		t.Fatalf("carried execution does not pin the validated result")
	}

	assertNoEstateWrites(t, providerStore)
}

// TestRATDI2ExplicitNoneProviderIntegration — Integration I2 over the
// explicit-None posture (the WS-C disclosed dark posture carried through the
// generation entry): the explicit-None working set flows through lens,
// synthesis, goal and strategy into provider execution, and RS-9/RS-10
// resolve over the disclosed posture without fabricating proposals. The
// corpus carries admitted items, so the result is non-empty but disclosed.
func TestRATDI2ExplicitNoneProviderIntegration(t *testing.T) {
	providerStore := openProvider(t)
	goal := "realise understanding generation"
	inv := invocation(goal)
	ws, err := perspectiveFormNone(inv)
	if err != nil {
		t.Fatalf("form explicit-none working set: %v", err)
	}
	req := lens.Request{Invocation: inv}
	le, err := lens.Execute(providerStore, req, ws, nil, nil)
	if err != nil {
		t.Fatalf("explicit-none lens execution: %v", err)
	}
	sy := synthesiseLens(t, le, nil)
	g, err := ResolveReasoningGoal(sy)
	if err != nil {
		t.Fatalf("resolve reasoning goal over the explicit-none posture: %v", err)
	}
	strategy, err := ResolveStrategy(g, testStrategyDeclaration())
	if err != nil {
		t.Fatalf("resolve strategy over the explicit-none posture: %v", err)
	}
	x, err := ExecuteProvider(NewEchoProvider("generation-echo", "v1"), ProviderRequest{Goal: g, Strategy: strategy, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute provider over the explicit-none posture: %v", err)
	}
	if x.Result == nil || x.Result.Digest == "" {
		t.Fatalf("explicit-none provider execution carries no validated result")
	}
	assertNoEstateWrites(t, providerStore)
}

// --- RS-11 Derived Assertion Proposal Generation integration suite
// (AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-05 §10). ---

// TestRATRS11I1PerspectiveToResultToProposal — Integration I1: the
// perspective chain flows through the full generation entry into proposals —
// the RS-4 working-set digest pinned by the goal is the same digest the
// provider execution and the proposal estate pin (one lineage throughout,
// PI-P4); the chain writes nothing to the estate.
func TestRATRS11I1PerspectiveToResultToProposal(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-pr-i1", "realise understanding generation")
	x, err := ExecuteProvider(NewEchoProvider("generation-echo", "v1"), ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute provider: %v", err)
	}
	e, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals: %v", err)
	}
	if ws.Digest != x.WorkingSetDigest || x.WorkingSetDigest != e.WorkingSetDigest {
		t.Fatalf("I1 perspective lineage diverges: %s / %s / %s", ws.Digest, x.WorkingSetDigest, e.WorkingSetDigest)
	}
	if e.GoalDigest != g.Digest || e.StrategyDigest != s.Digest {
		t.Fatalf("I1 goal/strategy lineage diverges")
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS11I2LensToResultToProposal — Integration I2: the lens chain is
// reconstructable through the proposal estate — the goal pins the lens
// synthesis digest, the goal digest pins the provider execution, and the
// execution pins the result the proposals carry (Lens → Result → Proposal,
// PI-P4).
func TestRATRS11I2LensToResultToProposal(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-pr-i2", "realise understanding generation")
	if g.SynthesisDigest == "" || g.ExecutionDigest == "" || g.WorkingSetDigest != ws.Digest {
		t.Fatalf("lens lineage not pinned by the goal: %+v", g)
	}
	x, err := ExecuteProvider(NewEchoProvider("generation-echo", "v1"), ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute provider: %v", err)
	}
	e, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals: %v", err)
	}
	if x.GoalDigest != g.Digest || e.GoalDigest != g.Digest {
		t.Fatalf("I2 lens-to-proposal lineage diverges")
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS11I3ResultToProposalToReplay — Integration I3: the result →
// proposal transform replays byte-identically, across both the replay entry
// and a full re-execution of the provider over the same pinned intent
// (cross-stage determinism, UR-F3).
func TestRATRS11I3ResultToProposalToReplay(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-pr-i3", "realise understanding generation")
	echo := NewEchoProvider("generation-echo", "v1")
	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute provider: %v", err)
	}
	e, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals: %v", err)
	}
	r, err := ReplayProposals(s, x, e.Digest)
	if err != nil {
		t.Fatalf("replay proposals: %v", err)
	}
	if r.Digest != e.Digest {
		t.Fatalf("I3 replay diverges: %s vs %s", r.Digest, e.Digest)
	}
	// Cross-stage determinism: a fresh provider execution over the same
	// intent regenerates an identical estate.
	x2, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("re-execute provider: %v", err)
	}
	e2, err := GenerateProposals(s, x2)
	if err != nil {
		t.Fatalf("regenerate proposals: %v", err)
	}
	if e2.Digest != e.Digest {
		t.Fatalf("I3 cross-stage determinism diverges: %s vs %s", e2.Digest, e.Digest)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS11I4CandidateConsumptionBoundary — Integration I4: the proposal
// → candidate consumption boundary is enforced — RS-11 produces conditions
// only, the register holds no candidate or assertion artefacts after the
// full chain, and the disclosed boundary names RS-13..RS-15 as the only
// promotion path (PI-P2/P3; Proposal ≠ Candidate ≠ Assertion).
func TestRATRS11I4CandidateConsumptionBoundary(t *testing.T) {
	providerStore, _, _, _, e := generateProposalsOverEcho(t, "fa-perspective-d-pr-i4", "realise understanding generation")
	assertNoEstateWrites(t, providerStore)
	if !strings.Contains(e.GovernanceBoundary, "no promotion authority") {
		t.Fatalf("consumption boundary not disclosed: %q", e.GovernanceBoundary)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS11I5EventToResultToProposalAuditChain — Integration I5: the
// audit chain reconstructs from the persisted event carriage plus the
// deterministic estate alone — the event pins goal, strategy and result
// digests; the estate pins the same lineage and per-proposal digests; no
// external state is required (PI-P4; MC14-F1 posture).
func TestRATRS11I5EventToResultToProposalAuditChain(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-pr-i5", "realise understanding generation")
	x, err := ExecuteProvider(NewEchoProvider("generation-echo", "v1"), ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute provider: %v", err)
	}
	e, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals: %v", err)
	}
	evt, err := understandingevent.NewEvent("fa-understanding-event-d-pr-i5")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	evt, err = CarryGoal(evt, g)
	if err != nil {
		t.Fatalf("carry goal: %v", err)
	}
	evt, err = CarryStrategy(evt, s)
	if err != nil {
		t.Fatalf("carry strategy: %v", err)
	}
	evt, err = CarryProviderExecution(evt, x)
	if err != nil {
		t.Fatalf("carry provider execution: %v", err)
	}
	c := e.Carriage()
	if c["Result Digest"] != evt.UnderstandingProvider["Result Digest"] ||
		c["Goal Digest"] != evt.UnderstandingProvider["Goal Digest"] ||
		c["Working Set Digest"] != evt.UnderstandingProvider["Working Set Digest"] {
		t.Fatalf("I5 audit chain does not reconstruct from the persisted carriage")
	}
	assertNoEstateWrites(t, providerStore)
}

// --- RS-13 Derived Assertion Candidate Construction integration suite
// (AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-06 §11). ---

// TestRATRS13I1PerspectiveToResultToProposalToCandidate — Integration I1:
// the full chain — Perspective execution (RS-3) → Working Set (RS-4) → Lens
// (RS-5) → Synthesis (RS-6) → Goal (RS-7) → Strategy (RS-8) → Provider
// (RS-9) → Result (RS-10) → Proposals (RS-11) → Candidates (RS-13) — pins
// one working-set digest and one lineage throughout, and the chain writes
// nothing to the estate (conditions, not records).
func TestRATRS13I1PerspectiveToResultToProposalToCandidate(t *testing.T) {
	providerStore, _, _, x, e, evt, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-i1", "realise understanding generation")
	ws := e.WorkingSetDigest
	if ws == "" || x.WorkingSetDigest != ws || c.WorkingSetDigest != ws {
		t.Fatalf("I1 working-set lineage diverges: %s / %s / %s", ws, x.WorkingSetDigest, c.WorkingSetDigest)
	}
	if e.GoalDigest != c.GoalDigest || e.StrategyDigest != c.StrategyDigest || e.ResultDigest != c.ResultDigest {
		t.Fatalf("I1 generation lineage diverges between the proposal and candidate estates")
	}
	if c.ProposalEstateDigest != e.Digest {
		t.Fatalf("I1 candidate estate does not pin the consumed proposal estate")
	}
	if evt.UnderstandingProvider["Result Digest"] != c.ResultDigest {
		t.Fatalf("I1 event does not pin the candidate lineage")
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS13I2EventToProposalToCandidate — Integration I2: the persisted
// event carriage is the lineage source of the candidate construction — the
// event pins goal, strategy and result digests; the candidate estate and
// every candidate lineage reconstruct from exactly those pins (Event →
// Proposal → Candidate).
func TestRATRS13I2EventToProposalToCandidate(t *testing.T) {
	_, s, g, x, e, evt, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-i2", "realise understanding generation")
	if evt.UnderstandingProvider["Result Digest"] != x.Result.Digest ||
		evt.UnderstandingProvider["Goal Digest"] != g.Digest ||
		evt.UnderstandingStrategy["Digest"] != s.Digest {
		t.Fatalf("I2 event carriage does not pin the generation chain")
	}
	for _, cd := range c.Candidates {
		if cd.Lineage.UnderstandingEvent != evt.Id {
			t.Fatalf("I2 candidate does not pin the source event")
		}
		if cd.ResultDigest != evt.UnderstandingProvider["Result Digest"] {
			t.Fatalf("I2 candidate lineage diverges from the persisted event pin")
		}
	}
	if c.ProposalEstateDigest != e.Digest {
		t.Fatalf("I2 candidate estate does not pin the consumed proposals")
	}
}

// TestRATRS13I3ReplayToProposalToCandidate — Integration I3: the replay
// entries reproduce both estates byte-identically over the same pinned
// inputs — ReplayProposals and ReplayCandidates reconstruct the chain with
// zero drift (UR-F3).
func TestRATRS13I3ReplayToProposalToCandidate(t *testing.T) {
	_, s, _, x, e, evt, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-i3", "realise understanding generation")
	p2, err := ReplayProposals(s, x, e.Digest)
	if err != nil {
		t.Fatalf("replay proposals: %v", err)
	}
	c2, err := ReplayCandidates(s, x, p2, evt, c.Digest)
	if err != nil {
		t.Fatalf("replay candidates: %v", err)
	}
	if p2.Digest != e.Digest || c2.Digest != c.Digest {
		t.Fatalf("I3 replay diverges: proposals %s vs %s, candidates %s vs %s", p2.Digest, e.Digest, c2.Digest, c.Digest)
	}
}

// TestRATRS13I4ProposalToCandidateConsumptionBoundary — Integration I4: the
// proposal → candidate consumption boundary is enforced — the candidate
// estate pins the consumed proposal estate, consumes it exactly as produced
// (no re-derivation, ADDENDUM-08 §4), and the register remains untouched.
func TestRATRS13I4ProposalToCandidateConsumptionBoundary(t *testing.T) {
	providerStore, _, _, x, e, _, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-i4", "realise understanding generation")
	assertNoEstateWrites(t, providerStore)
	if c.ProposalEstateDigest != e.Digest {
		t.Fatalf("I4 consumption boundary unpinned")
	}
	if len(c.Candidates) != len(e.Proposals) {
		t.Fatalf("I4 consumption not one-to-one")
	}
	for i, cd := range c.Candidates {
		if cd.Content != e.Proposals[i].Statement {
			t.Fatalf("I4 candidate %d content not consumed verbatim", i)
		}
	}
	_ = x
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS13I5EventToResultToProposalToCandidateAuditChain — Integration
// I5: the audit chain reconstructs from the persisted event carriage plus
// the deterministic conditions alone — the event pins goal, strategy and
// result; the proposal estate and candidate estate pin the same lineage and
// per-candidate digests; no external state is required (Gate D;
// MC14-F1 posture).
func TestRATRS13I5EventToResultToProposalToCandidateAuditChain(t *testing.T) {
	providerStore, _, _, _, e, evt, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-i5", "realise understanding generation")
	cc := c.Carriage()
	if cc["Result Digest"] != evt.UnderstandingProvider["Result Digest"] ||
		cc["Goal Digest"] != evt.UnderstandingProvider["Goal Digest"] ||
		cc["Working Set Digest"] != evt.UnderstandingProvider["Working Set Digest"] {
		t.Fatalf("I5 audit chain does not reconstruct from the persisted carriage")
	}
	if cc["Proposal Estate Digest"] != e.Digest {
		t.Fatalf("I5 audit chain does not pin the consumed proposal estate")
	}
	digests := cc["Candidate Digests"].([]string)
	for i, cd := range c.Candidates {
		if digests[i] != cd.Digest {
			t.Fatalf("I5 candidate digest %d not reconstructed from the carriage", i)
		}
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS13I6EngramConsumptionBoundary — Integration I6 (boundary
// verification only): every constructed candidate carries the ratified
// WS-B-5-D3 consumption fields — Content, Status, the optional Producer
// Confidence Recommendation and the mandatory Lineage {Understanding Event,
// Produced By, Evidence References} — through its carriage, so the Engram
// construction surface (RS-14 and the ratified craft validation) can consume
// candidates without re-derivation; governance decision surfaces remain
// structurally absent and the register is untouched (Proposal ≠ Candidate ≠
// Assertion).
func TestRATRS13I6EngramConsumptionBoundary(t *testing.T) {
	providerStore, _, _, _, _, _, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-i6", "realise understanding generation")
	for _, cd := range c.Candidates {
		cc := cd.Carriage()
		for _, key := range []string{"Content", "Status", "Producer Confidence Recommendation", "Understanding Event", "Produced By", "Evidence References"} {
			if _, ok := cc[key]; !ok {
				t.Fatalf("I6 candidate %d does not carry the ratified consumption field %q", cd.Ordinal, key)
			}
		}
		refs, ok := cc["Evidence References"].([]map[string]any)
		if !ok || len(refs) == 0 {
			t.Fatalf("I6 candidate %d carries no resolvable evidence references", cd.Ordinal)
		}
		for _, r := range refs {
			if r["Ordinal"] == nil || r["Reference"] == "" || r["Quote"] == "" {
				t.Fatalf("I6 evidence reference is not a complete mapping: %v", r)
			}
		}
	}
	assertNoEstateWrites(t, providerStore)
}

// ———— RAT-RS14 Integration Estate (AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01
// ADDENDUM-09 §11) ————

// TestRATRS14I1PerspectiveToResultToProposalToCandidateToEngram — Integration
// I1: the complete chain — Perspective execution (RS-3) → Working Set (RS-4)
// → Lens (RS-5) → Synthesis (RS-6) → Goal (RS-7) → Strategy (RS-8) → Provider
// (RS-9) → Result (RS-10) → Proposals (RS-11) → Candidates (RS-13) → Engram
// Candidate (RS-14) — pins one working-set digest and one generation lineage
// throughout, and the chain writes nothing to the estate (conditions, not
// records).
func TestRATRS14I1PerspectiveToResultToProposalToCandidateToEngram(t *testing.T) {
	providerStore, _, _, _, x, e, c, _, ec := generateEngramOverEcho(t, "fa-perspective-d-e-i1", "realise understanding generation")
	wsDigest := e.WorkingSetDigest
	if wsDigest == "" || x.WorkingSetDigest != wsDigest || c.WorkingSetDigest != wsDigest || ec.WorkingSetDigest != wsDigest {
		t.Fatalf("I1 working-set lineage diverges across the chain: %s / %s / %s / %s", wsDigest, x.WorkingSetDigest, c.WorkingSetDigest, ec.WorkingSetDigest)
	}
	if e.ResultDigest != c.ResultDigest || e.GoalDigest != c.GoalDigest || e.StrategyDigest != c.StrategyDigest {
		t.Fatalf("I1 generation lineage diverges between the proposal and candidate estates")
	}
	if ec.ResultDigest != c.ResultDigest || ec.GoalDigest != c.GoalDigest || ec.StrategyDigest != c.StrategyDigest {
		t.Fatalf("I1 engram lineage diverges from the consumed candidate estate")
	}
	if ec.CandidateEstateDigest != c.Digest {
		t.Fatalf("I1 engram does not pin the consumed candidate estate")
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS14I2EventToProposalToCandidateToEngram — Integration I2: the
// persisted event carriage is the lineage source of the engram construction —
// the event pins goal, strategy and result digests; the engram candidate
// reconstructs from exactly those pins and every consumed candidate pins the
// same source event (Event → Proposal → Candidate → Engram Candidate).
func TestRATRS14I2EventToProposalToCandidateToEngram(t *testing.T) {
	_, _, _, g, _, _, _, evt, ec := generateEngramOverEcho(t, "fa-perspective-d-e-i2", "realise understanding generation")
	if evt.UnderstandingProvider["Result Digest"] != ec.ResultDigest ||
		evt.UnderstandingProvider["Goal Digest"] != g.Digest ||
		ec.GoalDigest != g.Digest {
		t.Fatalf("I2 event carriage does not pin the engram lineage")
	}
	if ec.UnderstandingEvent != evt.Id {
		t.Fatalf("I2 engram does not pin the source event")
	}
	for _, cd := range ec.DerivedAssertionCandidates {
		if cd.Lineage.UnderstandingEvent != evt.Id {
			t.Fatalf("I2 consumed candidate does not pin the source event")
		}
		if cd.ResultDigest != evt.UnderstandingProvider["Result Digest"] {
			t.Fatalf("I2 candidate lineage diverges from the persisted event pin")
		}
	}
}

// TestRATRS14I3FullReplayChain — Integration I3: the complete replay chain
// reproduces every estate byte-identically over the same pinned inputs —
// ReplayProposals → ReplayCandidates → ReplayEngramCandidate reconstruct the
// chain with zero drift (UR-F3; RAT-D-G8 carried into WS-D).
func TestRATRS14I3FullReplayChain(t *testing.T) {
	_, _, s, _, x, e, c, evt, ec := generateEngramOverEcho(t, "fa-perspective-d-e-i3", "realise understanding generation")
	p2, err := ReplayProposals(s, x, e.Digest)
	if err != nil {
		t.Fatalf("replay proposals: %v", err)
	}
	c2, err := ReplayCandidates(s, x, p2, evt, c.Digest)
	if err != nil {
		t.Fatalf("replay candidates: %v", err)
	}
	ec2, err := ReplayEngramCandidate(evt, c2, ec.Digest)
	if err != nil {
		t.Fatalf("replay engram candidate: %v", err)
	}
	if p2.Digest != e.Digest || c2.Digest != c.Digest || ec2.Digest != ec.Digest {
		t.Fatalf("I3 replay diverges: proposals %s vs %s, candidates %s vs %s, engrams %s vs %s", p2.Digest, e.Digest, c2.Digest, c.Digest, ec2.Digest, ec.Digest)
	}
}

// TestRATRS14I4ConfidenceLineageAcrossChain — Integration I4: confidence
// lineage preservation across every generation stage (ADDENDUM-01 §7
// RAT-D-I7): the provider's optional Producer Confidence Recommendation is
// carried verbatim proposal → candidate → engram candidate carriage, while
// the Understanding Confidence lineage remains the event-carried value —
// the recommendation is never canonical confidence (RAT-D-F4 posture).
func TestRATRS14I4ConfidenceLineageAcrossChain(t *testing.T) {
	pcr := "stub producer confidence recommendation (evidence-weighted posture)"
	providerStore, _, _, _, _, e, c, evt, ec := generateEngram(t, "fa-perspective-d-e-i4", "realise understanding generation", func(ws *perspective.WorkingSet, s *ResolvedStrategy, g *ResolvedReasoningGoal) ProviderOutput {
		return ProviderOutput{
			SchemaVersion: URSchemaVersion,
			Summary:       "Confidence lineage posture: one proposal carrying a producer confidence recommendation.",
			ReasoningTrace: []string{
				"Confidence lineage posture over working set digest " + ws.Digest,
			},
			Explanation: "Disclosed confidence-lineage posture: the recommendation rides the generation chain verbatim and remains a recommendation, never canonical confidence.",
			Evidence: []ProviderEvidence{{
				Ordinal:   0,
				Reference: ws.Items[0].Reference,
				Quote:     ws.Items[0].Explanation,
			}},
			ProposedAssertions: []ProviderAssertionProposal{{
				Ordinal:                          0,
				Class:                            s.Vocabularies.ProposalClasses[0],
				Statement:                        "Confidence lineage posture — a recommendation, never a decision.",
				EvidenceOrdinals:                 []int{0},
				StatusRecommendation:             s.Vocabularies.StatusRecommendationClasses[0],
				ProducerConfidenceRecommendation: &pcr,
			}},
		}
	})
	if len(e.Proposals) != 1 || e.Proposals[0].ProducerConfidenceRecommendation == nil || *e.Proposals[0].ProducerConfidenceRecommendation != pcr {
		t.Fatalf("I4 proposal did not carry the producer confidence recommendation")
	}
	if len(c.Candidates) != 1 || c.Candidates[0].ProducerConfidenceRecommendation == nil || *c.Candidates[0].ProducerConfidenceRecommendation != pcr {
		t.Fatalf("I4 candidate did not carry the producer confidence recommendation verbatim")
	}
	if len(ec.DerivedAssertionCandidates) != 1 {
		t.Fatalf("I4 engram consumed the wrong candidate count")
	}
	nested := ec.Carriage()["Derived Assertion Candidates"].([]map[string]any)
	if len(nested) != 1 || nested[0]["Producer Confidence Recommendation"] != pcr {
		t.Fatalf("I4 engram carriage did not carry the recommendation verbatim: %v", nested)
	}
	// The event-carried Understanding Confidence lineage is disclosed through
	// the engram carriage; absence remains absence (RAT-RS14-D2 posture).
	cc := ec.Carriage()
	if _, ok := cc["Understanding Confidence"]; !ok {
		t.Fatalf("I4 engram carriage omits the Understanding Confidence lineage surface")
	}
	assertNoEstateWrites(t, providerStore)
	_ = evt
}

// TestRATRS14I5GovernanceHandoffBoundary — Integration I5 (boundary
// verification only — ADDENDUM-09 §11): the Engram Candidate carries the
// complete governance-ready surface for the RS-15 handoff — full lineage,
// attribution, evidence, candidates and digests through its carriage — while
// naming no governance-decision surface and carrying the disclosed boundary
// posture that only governance promotes.
func TestRATRS14I5GovernanceHandoffBoundary(t *testing.T) {
	providerStore, _, _, _, _, _, c, _, ec := generateEngramOverEcho(t, "fa-perspective-d-e-i5", "realise understanding generation")
	cc := ec.Carriage()
	for _, key := range []string{"Understanding Event", "Driving Perspective", "Lens Chain", "Understanding Confidence", "Evidence References", "Derived Assertion Candidates", "Provider Provenance", "Candidate Estate Digest", "Result Digest", "Requested By", "Executed By", "Knowledge State", "Governance Boundary", "Digest"} {
		if _, ok := cc[key]; !ok {
			t.Fatalf("I5 engram carriage omits the governance-ready surface %q", key)
		}
	}
	for key := range cc {
		for reserved := range reservedGovernanceKeys {
			if strings.EqualFold(key, reserved) {
				t.Fatalf("I5 engram carriage names the governance-decision surface %q", key)
			}
		}
	}
	if !strings.Contains(ec.GovernanceBoundary, "RS-15") || !strings.Contains(ec.GovernanceBoundary, "only governance promotes") {
		t.Fatalf("I5 boundary posture does not disclose the governance handoff: %q", ec.GovernanceBoundary)
	}
	if ec.CandidateEstateDigest != c.Digest {
		t.Fatalf("I5 handoff surface does not pin the consumed candidate estate")
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS14I6EndToEndAuditChain — Integration I6: the complete audit chain
// reconstructs from the persisted event carriage plus the deterministic
// carriages alone — the event pins the generation lineage; the candidate
// estate and the engram carriage pin the same lineage and reconstruct every
// consumed candidate; no external state is required (Gate D; RAT-RS14-I6).
func TestRATRS14I6EndToEndAuditChain(t *testing.T) {
	providerStore, _, _, _, _, _, c, evt, ec := generateEngramOverEcho(t, "fa-perspective-d-e-i6", "realise understanding generation")
	cc := ec.Carriage()
	if cc["Understanding Event"] != evt.Id {
		t.Fatalf("I6 audit chain does not pin the source event")
	}
	if cc["Result Digest"] != evt.UnderstandingProvider["Result Digest"] ||
		cc["Goal Digest"] != evt.UnderstandingProvider["Goal Digest"] ||
		cc["Working Set Digest"] != evt.UnderstandingProvider["Working Set Digest"] {
		t.Fatalf("I6 audit chain does not reconstruct the persisted lineage pins")
	}
	if cc["Candidate Estate Digest"] != c.Digest {
		t.Fatalf("I6 audit chain does not pin the consumed candidate estate")
	}
	nested, ok := cc["Derived Assertion Candidates"].([]map[string]any)
	if !ok || len(nested) != len(c.Candidates) {
		t.Fatalf("I6 audit chain does not reconstruct every consumed candidate")
	}
	for i, cd := range c.Candidates {
		if nested[i]["Digest"] != cd.Digest {
			t.Fatalf("I6 candidate digest %d not reconstructed from the engram carriage", i)
		}
		if nested[i]["Understanding Event"] != evt.Id {
			t.Fatalf("I6 candidate %d does not trace to the source event", i)
		}
	}
	evidence, ok := cc["Evidence References"].([]map[string]any)
	if !ok || len(evidence) == 0 {
		t.Fatalf("I6 audit chain carries no resolvable evidence lineage")
	}
	for _, r := range evidence {
		if r["Ordinal"] == nil || r["Reference"] == "" || r["Quote"] == "" {
			t.Fatalf("I6 evidence reference is not a complete mapping: %v", r)
		}
	}
	assertNoEstateWrites(t, providerStore)
}

// ———— RS-15 GOVERNANCE HANDOFF INTEGRATION (RAT-RS15-I1..I6;
// AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-10 §10) ————

// TestRATRS15I1PerspectiveToResultToProposalToCandidateToEngramToHandoff —
// Integration I1: the complete chain — Perspective execution (RS-3) → Working
// Set (RS-4) → Lens (RS-5) → Synthesis (RS-6) → Goal (RS-7) → Strategy (RS-8)
// → Provider (RS-9) → Result (RS-10) → Proposals (RS-11) → Candidates (RS-13)
// → Engram Candidate (RS-14) → Governance Handoff (RS-15) — pins one
// working-set digest and one generation lineage throughout, the handoff pins
// exactly the Engram Candidate it consumed, and the chain writes nothing to
// the estate (conditions, not records).
func TestRATRS15I1PerspectiveToResultToProposalToCandidateToEngramToHandoff(t *testing.T) {
	providerStore, _, s, g, x, e, c, _, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-i1", "realise understanding generation")
	wsDigest := e.WorkingSetDigest
	if wsDigest == "" || x.WorkingSetDigest != wsDigest || c.WorkingSetDigest != wsDigest || ec.WorkingSetDigest != wsDigest || h.WorkingSetDigest != wsDigest {
		t.Fatalf("I1 working-set lineage diverges across the chain: %s / %s / %s / %s / %s", wsDigest, x.WorkingSetDigest, c.WorkingSetDigest, ec.WorkingSetDigest, h.WorkingSetDigest)
	}
	if e.ResultDigest != c.ResultDigest || e.GoalDigest != c.GoalDigest || e.StrategyDigest != c.StrategyDigest {
		t.Fatalf("I1 generation lineage diverges between the proposal and candidate estates")
	}
	if ec.ResultDigest != c.ResultDigest || ec.GoalDigest != c.GoalDigest || ec.StrategyDigest != c.StrategyDigest {
		t.Fatalf("I1 engram lineage diverges from the consumed candidate estate")
	}
	if h.ResultDigest != ec.ResultDigest || h.GoalDigest != ec.GoalDigest || h.StrategyDigest != ec.StrategyDigest {
		t.Fatalf("I1 handoff lineage diverges from the consumed engram")
	}
	if h.EngramDigest != ec.Digest {
		t.Fatalf("I1 handoff does not pin exactly the consumed Engram Candidate")
	}
	if h.GoalDigest != g.Digest || h.StrategyDigest != s.Digest {
		t.Fatalf("I1 handoff lineage diverges from the resolved goal and strategy")
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS15I2EventToProposalToCandidateToEngramToHandoff — Integration I2:
// the persisted event carriage is the lineage source of the governance
// handoff — the event pins goal, strategy and result digests; the handoff
// reconstructs from exactly those pins; the handoff, its packaged Engram
// Candidate and every consumed candidate pin the same source event
// (Event → Proposal → Candidate → Engram Candidate → Governance Handoff).
func TestRATRS15I2EventToProposalToCandidateToEngramToHandoff(t *testing.T) {
	_, _, s, g, _, _, _, evt, _, h := generateHandoffOverEcho(t, "fa-perspective-d-h-i2", "realise understanding generation")
	if h.UnderstandingEvent != evt.Id {
		t.Fatalf("I2 handoff does not pin the source event")
	}
	if evt.UnderstandingProvider["Result Digest"] != h.ResultDigest ||
		evt.UnderstandingProvider["Goal Digest"] != h.GoalDigest ||
		evt.UnderstandingProvider["Working Set Digest"] != h.WorkingSetDigest {
		t.Fatalf("I2 event carriage does not pin the handoff lineage")
	}
	if evt.UnderstandingStrategy["Digest"] != h.StrategyDigest || h.StrategyDigest != s.Digest {
		t.Fatalf("I2 event strategy pin diverges from the handoff lineage")
	}
	if h.GoalDigest != g.Digest {
		t.Fatalf("I2 handoff goal pin diverges from the resolved goal")
	}
	if h.Engram.UnderstandingEvent != evt.Id {
		t.Fatalf("I2 packaged engram does not pin the source event")
	}
	nested := h.Carriage()["Engram Candidate"].(map[string]any)
	if nested["Understanding Event"] != evt.Id {
		t.Fatalf("I2 packaged record carriage does not reconstruct the source event")
	}
}

// TestRATRS15I3FullReplayChain — Integration I3: the complete replay chain
// reproduces every estate and the governance handoff byte-identically over
// the same pinned inputs — ReplayProposals → ReplayCandidates →
// ReplayEngramCandidate → ReplayGovernanceHandoff reconstruct the chain with
// zero drift (UR-F3; RAT-D-G8 carried into WS-D).
func TestRATRS15I3FullReplayChain(t *testing.T) {
	_, _, s, _, x, e, c, evt, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-i3", "realise understanding generation")
	p2, err := ReplayProposals(s, x, e.Digest)
	if err != nil {
		t.Fatalf("replay proposals: %v", err)
	}
	c2, err := ReplayCandidates(s, x, p2, evt, c.Digest)
	if err != nil {
		t.Fatalf("replay candidates: %v", err)
	}
	ec2, err := ReplayEngramCandidate(evt, c2, ec.Digest)
	if err != nil {
		t.Fatalf("replay engram candidate: %v", err)
	}
	h2, err := ReplayGovernanceHandoff(evt, ec2, h.Digest)
	if err != nil {
		t.Fatalf("replay governance handoff: %v", err)
	}
	if p2.Digest != e.Digest || c2.Digest != c.Digest || ec2.Digest != ec.Digest || h2.Digest != h.Digest {
		t.Fatalf("I3 replay diverges: proposals %s vs %s, candidates %s vs %s, engrams %s vs %s, handoffs %s vs %s", p2.Digest, e.Digest, c2.Digest, c.Digest, ec2.Digest, ec.Digest, h2.Digest, h.Digest)
	}
}

// TestRATRS15I4ConfidenceLineageAcrossChain — Integration I4: confidence
// lineage preservation across every generation stage including the handoff
// (ADDENDUM-01 §7 RAT-D-I7): the provider's optional Producer Confidence
// Recommendation is carried verbatim proposal → candidate → engram candidate
// → packaged handoff carriage, while the Understanding Confidence lineage
// remains the event-carried value — the recommendation is never canonical
// confidence (RAT-D-F4 posture).
func TestRATRS15I4ConfidenceLineageAcrossChain(t *testing.T) {
	pcr := "stub producer confidence recommendation (evidence-weighted posture)"
	providerStore, _, _, _, _, _, _, _, ec, h := generateHandoff(t, "fa-perspective-d-h-i4", "realise understanding generation", func(ws *perspective.WorkingSet, s *ResolvedStrategy, g *ResolvedReasoningGoal) ProviderOutput {
		return ProviderOutput{
			SchemaVersion: URSchemaVersion,
			Summary:       "Confidence lineage posture: one proposal carrying a producer confidence recommendation.",
			ReasoningTrace: []string{
				"Confidence lineage posture over working set digest " + ws.Digest,
			},
			Explanation: "Disclosed confidence-lineage posture: the recommendation rides the generation chain verbatim into the governance package and remains a recommendation, never canonical confidence.",
			Evidence: []ProviderEvidence{{
				Ordinal:   0,
				Reference: ws.Items[0].Reference,
				Quote:     ws.Items[0].Explanation,
			}},
			ProposedAssertions: []ProviderAssertionProposal{{
				Ordinal:                          0,
				Class:                            s.Vocabularies.ProposalClasses[0],
				Statement:                        "Confidence lineage posture — a recommendation, never a decision.",
				EvidenceOrdinals:                 []int{0},
				StatusRecommendation:             s.Vocabularies.StatusRecommendationClasses[0],
				ProducerConfidenceRecommendation: &pcr,
			}},
		}
	})
	if len(h.Engram.DerivedAssertionCandidates) != 1 || h.Engram.DerivedAssertionCandidates[0].ProducerConfidenceRecommendation == nil || *h.Engram.DerivedAssertionCandidates[0].ProducerConfidenceRecommendation != pcr {
		t.Fatalf("I4 packaged engram did not carry the producer confidence recommendation verbatim")
	}
	nested := h.Carriage()["Engram Candidate"].(map[string]any)
	nestedCandidates := nested["Derived Assertion Candidates"].([]map[string]any)
	if len(nestedCandidates) != 1 || nestedCandidates[0]["Producer Confidence Recommendation"] != pcr {
		t.Fatalf("I4 governance package carriage did not carry the recommendation verbatim: %v", nestedCandidates)
	}
	if nested["Digest"] != ec.Digest {
		t.Fatalf("I4 governance package does not pin the consumed Engram Candidate")
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS15I5GovernancePromotionConsumptionBoundary — Integration I5
// (boundary verification only — ADDENDUM-10 §10): the Governance Handoff
// carries the complete governance-ready surface — the full lineage pins,
// attribution, the verbatim Engram Candidate and its digest — through its
// carriage, while naming no governance-decision surface and disclosing the
// boundary posture that only governance may decide. The package is ready for
// consumption; no promotion semantics exist inside it.
func TestRATRS15I5GovernancePromotionConsumptionBoundary(t *testing.T) {
	providerStore, _, _, _, _, _, _, _, _, h := generateHandoffOverEcho(t, "fa-perspective-d-h-i5", "realise understanding generation")
	cc := h.Carriage()
	for _, key := range []string{"Understanding Event", "Engram Candidate", "Engram Digest", "Goal Digest", "Strategy Digest", "Result Digest", "Working Set Digest", "Requested By", "Executed By", "Knowledge State", "Handoff Boundary", "Digest"} {
		if _, ok := cc[key]; !ok {
			t.Fatalf("I5 handoff carriage omits the governance-ready surface %q", key)
		}
	}
	for key := range cc {
		for reserved := range reservedGovernanceKeys {
			if strings.EqualFold(key, reserved) {
				t.Fatalf("I5 handoff carriage names the governance-decision surface %q", key)
			}
		}
	}
	if !strings.Contains(h.GovernanceBoundary, "decides nothing") || !strings.Contains(h.GovernanceBoundary, "only governance may decide") {
		t.Fatalf("I5 boundary posture does not disclose the governance boundary: %q", h.GovernanceBoundary)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRATRS15I6EndToEndAuditChain — Integration I6: the complete audit chain
// reconstructs from the persisted event carriage plus the deterministic
// carriages alone — the event pins the generation lineage; the handoff
// carriage pins the same lineage and reconstructs the packaged Engram
// Candidate, every consumed candidate and the evidence lineage; no external
// state is required (Gate D; RAT-RS15-I6).
func TestRATRS15I6EndToEndAuditChain(t *testing.T) {
	providerStore, _, _, _, _, _, c, evt, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-i6", "realise understanding generation")
	cc := h.Carriage()
	if cc["Understanding Event"] != evt.Id {
		t.Fatalf("I6 audit chain does not pin the source event")
	}
	if cc["Result Digest"] != evt.UnderstandingProvider["Result Digest"] ||
		cc["Goal Digest"] != evt.UnderstandingProvider["Goal Digest"] ||
		cc["Working Set Digest"] != evt.UnderstandingProvider["Working Set Digest"] {
		t.Fatalf("I6 audit chain does not reconstruct the persisted lineage pins")
	}
	if cc["Engram Digest"] != ec.Digest {
		t.Fatalf("I6 audit chain does not pin the consumed Engram Candidate")
	}
	nested, ok := cc["Engram Candidate"].(map[string]any)
	if !ok {
		t.Fatalf("I6 audit chain does not package the complete generation record")
	}
	if nested["Candidate Estate Digest"] != c.Digest {
		t.Fatalf("I6 audit chain does not pin the consumed candidate estate")
	}
	nestedCandidates, ok := nested["Derived Assertion Candidates"].([]map[string]any)
	if !ok || len(nestedCandidates) != len(c.Candidates) {
		t.Fatalf("I6 audit chain does not reconstruct every consumed candidate")
	}
	for i, cd := range c.Candidates {
		if nestedCandidates[i]["Digest"] != cd.Digest {
			t.Fatalf("I6 candidate digest %d not reconstructed from the packaged record", i)
		}
		if nestedCandidates[i]["Understanding Event"] != evt.Id {
			t.Fatalf("I6 candidate %d does not trace to the source event", i)
		}
	}
	evidence, ok := nested["Evidence References"].([]map[string]any)
	if !ok || len(evidence) == 0 {
		t.Fatalf("I6 audit chain carries no resolvable evidence lineage")
	}
	for _, r := range evidence {
		if r["Ordinal"] == nil || r["Reference"] == "" || r["Quote"] == "" {
			t.Fatalf("I6 evidence reference is not a complete mapping: %v", r)
		}
	}
	assertNoEstateWrites(t, providerStore)
}
