// RS-13 Derived Assertion Candidate Construction verification suite
// (ECOS-F:15 WS-D; AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-06,
// implementation authorised by ADDENDUM-08; acceptance gates per
// ADDENDUM-07).
//
// Covered: the golden candidate estate (RAT-RS13-G1..G6 — construction over
// the ratified WS-B-5-D3 shape, provenance-grade lineage, attribution,
// replay, audit reconstruction, the complete Proposal → Candidate mapping),
// the disclosed dark postures (RAT-RS13-D1..D4 — explicit empty estate,
// absent producer confidence preserved, historical replay, minimal lawful
// lineage) and the failure postures (RAT-RS13-F1..F5 — fabricated lineage,
// self-promotion, automatic assertion promotion, injected governance
// semantics, replay fabrication), all under the Gates A–E of ADDENDUM-07 and
// the governing invariant Proposal ≠ Candidate ≠ Assertion.
package generation

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// generateCandidatesOverEcho resolves the generation intent, executes the
// echo provider, generates the RS-11 proposal estate, carries the generation
// chain into a Understanding Event through the ratified constructors and
// constructs the RS-13 candidate estate — the golden fixture for the RS-13
// suite.
func generateCandidatesOverEcho(t *testing.T, id, goal string) (store.Store, *ResolvedStrategy, *ResolvedReasoningGoal, *ProviderExecution, *ProposalEstate, gen.UnderstandingEvent, *CandidateEstate) {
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
	evt, err := understandingevent.NewEvent(strings.Replace(id, "fa-perspective-d-", "fa-understanding-event-", 1))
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
	c, err := GenerateCandidates(s, x, e, evt)
	if err != nil {
		t.Fatalf("generate candidates: %v", err)
	}
	return providerStore, s, g, x, e, evt, c
}

// TestRS13CandidatesGolden — Gates A/B + Golden G1..G3: the RS-11 proposal
// estate produces Derived Assertion Candidates (G1) with complete
// provenance-grade lineage (G2, Gate B) and complete attribution (G3); the
// ratified WS-B-5-D3 shape is honoured — Content is the proposal statement
// verbatim, Status is the status recommendation carried as a recommendation,
// the producer confidence recommendation is carried with absence preserved —
// and the estate writes nothing to the register (CI-4 — conditions, not
// records).
func TestRS13CandidatesGolden(t *testing.T) {
	providerStore, s, _, x, e, evt, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-golden", "realise understanding generation")

	// G1 — construction: one candidate per proposal, constructed never
	// invented (ADDENDUM-08 §5).
	if len(c.Candidates) != len(e.Proposals) {
		t.Fatalf("candidate count diverges from proposals: %d vs %d", len(c.Candidates), len(e.Proposals))
	}
	if len(c.Candidates) == 0 || c.Empty() {
		t.Fatalf("golden estate unexpectedly empty")
	}
	if c.ProposalEstateDigest != e.Digest {
		t.Fatalf("candidate estate does not pin the consumed proposal estate")
	}
	for i, cd := range c.Candidates {
		p := e.Proposals[i]
		if cd.Ordinal != i {
			t.Fatalf("candidate %d ordinal %d — ordinals are 0-based contiguous", i, cd.Ordinal)
		}
		if cd.Content != p.Statement {
			t.Fatalf("candidate %d content not carried verbatim: %q vs %q", i, cd.Content, p.Statement)
		}
		if cd.Status != p.StatusRecommendation {
			t.Fatalf("candidate %d status not carried as recommendation: %q vs %q", i, cd.Status, p.StatusRecommendation)
		}
		if (cd.ProducerConfidenceRecommendation == nil) != (p.ProducerConfidenceRecommendation == nil) {
			t.Fatalf("candidate %d producer confidence presence diverges from the proposal", i)
		}
		if cd.Digest == "" {
			t.Fatalf("candidate %d carries no digest", i)
		}
		// Lineage pins — one generation lineage throughout.
		if cd.ResultDigest != x.Result.Digest || cd.GoalDigest != x.GoalDigest ||
			cd.StrategyDigest != s.Digest || cd.WorkingSetDigest != x.WorkingSetDigest {
			t.Fatalf("candidate %d lineage incomplete: %+v", cd.Ordinal, cd)
		}
	}

	// G2 / Gate B — provenance-grade lineage (CI-2; DP-DA-F).
	for i, cd := range c.Candidates {
		p := e.Proposals[i]
		if cd.Lineage.UnderstandingEvent != evt.Id {
			t.Fatalf("candidate %d does not pin the source Understanding Event: %q vs %q", cd.Ordinal, cd.Lineage.UnderstandingEvent, evt.Id)
		}
		if cd.Lineage.ProducedBy != p.ExecutedBy || cd.Lineage.ProducedBy == "" {
			t.Fatalf("candidate %d producer attribution incomplete: %q", cd.Ordinal, cd.Lineage.ProducedBy)
		}
		if len(cd.Lineage.EvidenceReferences) != len(p.EvidenceOrdinals) {
			t.Fatalf("candidate %d evidence references diverge from the proposal citations", cd.Ordinal)
		}
		for j, ref := range cd.Lineage.EvidenceReferences {
			src := x.Result.Output.Evidence[p.EvidenceOrdinals[j]]
			if ref.Ordinal != src.Ordinal || ref.Reference.TargetClass != src.Reference.TargetClass ||
				ref.Reference.Identifier != src.Reference.Identifier || ref.Quote != src.Quote {
				t.Fatalf("candidate %d evidence reference %d not resolved from the admitted evidence: %+v vs %+v", cd.Ordinal, j, ref, src)
			}
		}
	}

	// G3 — attribution: one DP-ID-E attribution across the chain.
	if c.RequestedBy != "requested-by" || c.ExecutedBy != "executed-by" || c.KnowledgeState == "" {
		t.Fatalf("candidate estate attribution incomplete: %+v", c)
	}

	// The disclosed Generation/Governance boundary (ADDENDUM-06 §6).
	if c.GovernanceBoundary != CandidateGovernanceBoundary {
		t.Fatalf("governance boundary not disclosed: %q", c.GovernanceBoundary)
	}

	// Carriage is self-explaining.
	cc := c.Carriage()
	if cc["Digest"] != c.Digest || cc["Proposal Estate Digest"] != e.Digest {
		t.Fatalf("carriage does not pin the estate: %v", cc)
	}

	// Conditions, not records: the register is untouched (CI-4).
	assertNoEstateWrites(t, providerStore)
}

// TestRS13CandidateReplayGolden — Gate C + Golden G4: the candidate estate
// replays deterministically — regeneration over identical inputs reproduces
// the pinned digest byte-identically (UR-F3), and the ratified replay entry
// refuses drift (RAT-RS13-F5 posture).
func TestRS13CandidateReplayGolden(t *testing.T) {
	_, s, _, x, e, evt, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-replay", "realise understanding generation")

	c2, err := GenerateCandidates(s, x, e, evt)
	if err != nil {
		t.Fatalf("regenerate candidates: %v", err)
	}
	if c2.Digest != c.Digest {
		t.Fatalf("candidate estate is not deterministic: %s vs %s", c2.Digest, c.Digest)
	}
	r, err := ReplayCandidates(s, x, e, evt, c.Digest)
	if err != nil {
		t.Fatalf("replay candidates: %v", err)
	}
	if r.Digest != c.Digest {
		t.Fatalf("replayed estate digest diverges: %s vs %s", r.Digest, c.Digest)
	}
}

// TestRS13CandidateAuditReconstruction — Gate D + Golden G5: the audit chain
// reconstructs from the persisted event carriage plus the deterministic
// conditions alone — the event pins the result that produced the estate, the
// candidate estate pins the same lineage, and the candidate carriage answers
// what the candidate is, how it was produced and from which lineage, without
// external state (CI-3; MC14-F1 posture).
func TestRS13CandidateAuditReconstruction(t *testing.T) {
	providerStore, _, _, _, e, evt, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-audit", "realise understanding generation")

	if evt.UnderstandingProvider["Result Digest"] != c.ResultDigest ||
		evt.UnderstandingProvider["Goal Digest"] != c.GoalDigest ||
		evt.UnderstandingProvider["Working Set Digest"] != c.WorkingSetDigest {
		t.Fatalf("audit chain does not reconstruct from the persisted carriage")
	}
	if c.ProposalEstateDigest != e.Digest {
		t.Fatalf("audit chain does not pin the consumed proposal estate")
	}
	for _, cd := range c.Candidates {
		cc := cd.Carriage()
		for _, key := range []string{"Content", "Status", "Understanding Event", "Produced By", "Evidence References", "Result Digest", "Digest"} {
			if v, ok := cc[key]; !ok || v == nil {
				t.Fatalf("candidate carriage does not explain %q: %v", key, cc)
			}
		}
		if cc["Understanding Event"] != evt.Id {
			t.Fatalf("candidate carriage does not reconstruct the source event lineage")
		}
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS13ProposalCandidateMappingComplete — Golden G6: the Proposal →
// Candidate mapping is complete and deterministic (ADDENDUM-08 §5 — every
// candidate field traceable to the proposal, the result, the lineage, the
// attribution or the evidence): Content ← Statement, Status ←
// StatusRecommendation, Producer Confidence Recommendation carried with
// presence preserved, Lineage ← event identity + producer attribution +
// resolved evidence citations, lineage pins and attribution inherited
// unchanged.
func TestRS13ProposalCandidateMappingComplete(t *testing.T) {
	_, s, _, x, e, evt, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-mapping", "realise understanding generation")

	for i, cd := range c.Candidates {
		p := e.Proposals[i]
		if cd.Content != p.Statement || cd.Status != p.StatusRecommendation {
			t.Fatalf("candidate %d mapping diverges from the proposal: %+v vs %+v", i, cd, p)
		}
		if cd.Lineage.UnderstandingEvent != evt.Id || cd.Lineage.ProducedBy != p.ExecutedBy {
			t.Fatalf("candidate %d lineage mapping incomplete: %+v", i, cd.Lineage)
		}
		if cd.ResultDigest != p.ResultDigest || cd.GoalDigest != p.GoalDigest ||
			cd.StrategyDigest != p.StrategyDigest || cd.WorkingSetDigest != p.WorkingSetDigest {
			t.Fatalf("candidate %d lineage pins not inherited from the proposal", i)
		}
		if cd.RequestedBy != p.RequestedBy || cd.ExecutedBy != p.ExecutedBy || cd.KnowledgeState != p.KnowledgeState {
			t.Fatalf("candidate %d attribution not inherited from the proposal", i)
		}
	}
	// The mapping is a deterministic function: regeneration reproduces it.
	c2, err := GenerateCandidates(s, x, e, evt)
	if err != nil {
		t.Fatalf("regenerate candidates: %v", err)
	}
	if c2.Digest != c.Digest {
		t.Fatalf("mapping not deterministic: %s vs %s", c2.Digest, c.Digest)
	}
}

// TestRS13D1NoCandidatesExplicitResult — Dark D1: a proposal estate that
// proposed nothing produces an explicitly empty candidate estate —
// disclosed, deterministic, replayable; nothing is fabricated over the
// emptiness.
func TestRS13D1NoCandidatesExplicitResult(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-c-d1", "realise understanding generation")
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
	if !e.Empty() {
		t.Fatalf("empty posture not disclosed at RS-11: %+v", e)
	}
	evt, err := understandingevent.NewEvent("fa-understanding-event-c-d1")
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
	c, err := GenerateCandidates(s, x, e, evt)
	if err != nil {
		t.Fatalf("generate candidates over the empty posture: %v", err)
	}
	if !c.Empty() || len(c.Candidates) != 0 {
		t.Fatalf("empty posture not disclosed: %+v", c)
	}
	if c.Digest == "" {
		t.Fatalf("empty candidate estate carries no digest")
	}
	if _, err := ReplayCandidates(s, x, e, evt, c.Digest); err != nil {
		t.Fatalf("empty candidate estate replay: %v", err)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS13D2ConfidenceAbsentPreserved — Dark D2: a proposal with no producer
// confidence recommendation keeps that absence through construction —
// optional-means-optional: absent remains absent, never defaulted, never
// inferred (DP-DA-G/ACM-4 posture). The echo posture emits no producer
// confidence.
func TestRS13D2ConfidenceAbsentPreserved(t *testing.T) {
	_, _, _, _, _, _, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-d2", "realise understanding generation")
	for _, cd := range c.Candidates {
		if cd.ProducerConfidenceRecommendation != nil {
			t.Fatalf("candidate %d producer confidence defaulted: %q", cd.Ordinal, *cd.ProducerConfidenceRecommendation)
		}
		if v := cd.Carriage()["Producer Confidence Recommendation"]; v != "absent" {
			t.Fatalf("candidate %d carriage does not disclose the absence: %v", cd.Ordinal, v)
		}
	}
}

// TestRS13D3HistoricalReplay — Dark D3: historical replay reconstructs the
// candidate estate equivalently from the pinned lineage — a full re-execution
// of the provider over the same pinned intent regenerates proposals and
// candidates byte-identically (cross-stage determinism, UR-F3).
func TestRS13D3HistoricalReplay(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-c-d3", "realise understanding generation")
	echo := NewEchoProvider("generation-echo", "v1")
	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute provider: %v", err)
	}
	e, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals: %v", err)
	}
	evt, err := understandingevent.NewEvent("fa-understanding-event-c-d3")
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
	c, err := GenerateCandidates(s, x, e, evt)
	if err != nil {
		t.Fatalf("generate candidates: %v", err)
	}

	// Historical reconstruction over a fresh execution of the same pinned
	// intent.
	x2, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("re-execute provider: %v", err)
	}
	e2, err := GenerateProposals(s, x2)
	if err != nil {
		t.Fatalf("regenerate proposals: %v", err)
	}
	c2, err := GenerateCandidates(s, x2, e2, evt)
	if err != nil {
		t.Fatalf("historical regeneration: %v", err)
	}
	if c2.Digest != c.Digest {
		t.Fatalf("historical reconstruction diverges: %s vs %s", c2.Digest, c.Digest)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS13D4MinimalLawfulLineage — Dark D4: a candidate estate over the
// minimal lawful lineage — a single proposal citing a single admitted
// evidence entry, over an event carrying exactly the mandatory ratified
// carriages — replays and audits completely (CI-2 minimum honoured; nothing
// beyond the mandatory lineage is demanded).
func TestRS13D4MinimalLawfulLineage(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-c-d4", "realise understanding generation")
	out := ProviderOutput{
		SchemaVersion: URSchemaVersion,
		Summary:       "Minimal lawful posture: one admitted item, one evidence entry, one proposal.",
		ReasoningTrace: []string{
			"Minimal posture over working set digest " + ws.Digest,
		},
		Explanation: "Disclosed minimal posture: exactly one proposal anchored to exactly one admitted evidence entry — the minimal lawful lineage (CI-2).",
	}
	out.Evidence = []ProviderEvidence{{
		Ordinal:   0,
		Reference: ws.Items[0].Reference,
		Quote:     ws.Items[0].Explanation,
	}}
	out.ProposedAssertions = []ProviderAssertionProposal{{
		Ordinal:              0,
		Class:                s.Vocabularies.ProposalClasses[0],
		Statement:            "Minimal lawful candidate posture — a recommendation, never a decision.",
		EvidenceOrdinals:     []int{0},
		StatusRecommendation: s.Vocabularies.StatusRecommendationClasses[0],
	}}
	stub := &stubProvider{
		key: "generation-stub", version: "v1",
		posture: "Stub (disclosed minimal posture)",
		out:     out,
	}
	x, err := ExecuteProvider(stub, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute minimal provider: %v", err)
	}
	e, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals over the minimal posture: %v", err)
	}
	evt, err := understandingevent.NewEvent("fa-understanding-event-c-d4")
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
	c, err := GenerateCandidates(s, x, e, evt)
	if err != nil {
		t.Fatalf("generate candidates over the minimal posture: %v", err)
	}
	if len(c.Candidates) != 1 {
		t.Fatalf("minimal posture not realised: %d candidates", len(c.Candidates))
	}
	cd := c.Candidates[0]
	if len(cd.Lineage.EvidenceReferences) != 1 {
		t.Fatalf("minimal lawful lineage not realised: %d evidence references", len(cd.Lineage.EvidenceReferences))
	}
	if _, err := ReplayCandidates(s, x, e, evt, c.Digest); err != nil {
		t.Fatalf("minimal estate replay: %v", err)
	}
	// Audit (Gate D): the single candidate carriage reconstructs completely.
	cc := cd.Carriage()
	if cc["Content"] != cd.Content || cc["Understanding Event"] != evt.Id {
		t.Fatalf("minimal estate audit does not reconstruct: %v", cc)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS13F1FabricatedLineageRefused — Failure F1: a candidate construction
// over a fabricated lineage is refused — a tampered estate digest, a
// fabricated per-proposal digest, a lineage-mismatched proposal estate, a
// lineage-mismatched source event or an anonymous source event refuses the
// whole estate; candidates are constructed from verified inputs only
// (ADDENDUM-08 §5 — Constructed, never Invented).
func TestRS13F1FabricatedLineageRefused(t *testing.T) {
	_, s, g, x, e, _, _ := generateCandidatesOverEcho(t, "fa-perspective-d-c-f1", "realise understanding generation")
	evt, err := understandingevent.NewEvent("fa-understanding-event-c-f1")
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

	// (a) Tampered estate digest.
	tampered := *e
	tampered.Digest = "fabricated-estate-digest"
	_, err = GenerateCandidates(s, x, &tampered, evt)
	wantET1(t, err, "tampered estate digest")
	if !strings.Contains(err.Error(), "does not reproduce its own digest") {
		t.Fatalf("estate-integrity refusal not disclosed: %v", err)
	}

	// (b) Fabricated per-proposal digest over a self-consistent estate
	// digest — the per-proposal floor fires.
	fake := *e
	fp := append([]DerivedAssertionProposal(nil), fake.Proposals...)
	fp[0].Digest = "fabricated-proposal-digest"
	fake.Proposals = fp
	fake.Digest = proposalEstateDigest(&fake)
	_, err = GenerateCandidates(s, x, &fake, evt)
	wantET1(t, err, "fabricated proposal digest")
	if !strings.Contains(err.Error(), "does not reproduce its pinned digest") {
		t.Fatalf("proposal-integrity refusal not disclosed: %v", err)
	}

	// (c) Lineage-mismatched proposal estate — the estate pins a fabricated
	// goal digest.
	mismatched := *e
	mp := append([]DerivedAssertionProposal(nil), mismatched.Proposals...)
	for i := range mp {
		mp[i].GoalDigest = "fabricated-goal-digest"
	}
	mismatched.Proposals = mp
	mismatched.GoalDigest = "fabricated-goal-digest"
	mismatched.Digest = proposalEstateDigest(&mismatched)
	_, err = GenerateCandidates(s, x, &mismatched, evt)
	wantET1(t, err, "lineage-mismatched estate")
	if !strings.Contains(err.Error(), "fabricated lineage is refused") {
		t.Fatalf("lineage refusal not disclosed: %v", err)
	}

	// (d) Lineage-mismatched source event — the event pins a fabricated
	// result digest.
	alien, err := understandingevent.NewEvent("fa-understanding-event-c-f1-alien")
	if err != nil {
		t.Fatalf("new alien event: %v", err)
	}
	alien, err = understandingevent.WithUnderstandingProvider(alien, map[string]any{
		"Result Digest":      "fabricated-result-digest",
		"Goal Digest":        x.GoalDigest,
		"Working Set Digest": x.WorkingSetDigest,
	})
	if err != nil {
		t.Fatalf("carry fabricated provider carriage: %v", err)
	}
	_, err = GenerateCandidates(s, x, e, alien)
	wantET1(t, err, "lineage-mismatched source event")
	if !strings.Contains(err.Error(), "fabricated lineage and is refused") {
		t.Fatalf("event-lineage refusal not disclosed: %v", err)
	}

	// (e) Anonymous source event — no identity, no provenance-grade lineage.
	empty := gen.UnderstandingEvent{}
	_, err = GenerateCandidates(s, x, e, empty)
	wantET1(t, err, "anonymous source event")
	if !strings.Contains(err.Error(), "no anonymous derivation") {
		t.Fatalf("anonymous-event refusal not disclosed: %v", err)
	}
}

// TestRS13F2SelfPromotionRefused — Failure F2: the candidate surface carries
// no governance-decision surface — "Status" is the ratified WS-B-5-D3
// candidate field carrying the proposal's recommendation (a recommendation,
// never a decision), and neither the candidate nor the estate carriage names
// a reserved governance surface; self-promotion is structurally absent
// (CI-4; CI-5 — no candidate may self-promote).
func TestRS13F2SelfPromotionRefused(t *testing.T) {
	_, _, _, _, _, _, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-f2", "realise understanding generation")
	reserved := map[string]bool{
		"canonical confidence": true, "fact status": true, "visibility classification": true,
		"visibility": true, "approval state": true, "authority": true,
		"approval": true, "promotion": true,
	}
	for key := range c.Carriage() {
		if reserved[strings.ToLower(key)] {
			t.Fatalf("estate carriage names a governance-decision surface: %q", key)
		}
	}
	for _, cd := range c.Candidates {
		for key := range cd.Carriage() {
			if reserved[strings.ToLower(key)] {
				t.Fatalf("candidate %d carriage names a governance-decision surface: %q", cd.Ordinal, key)
			}
		}
		if cd.Status == "" {
			t.Fatalf("candidate %d carries no status — recommendations are carried, not stripped", cd.Ordinal)
		}
	}
	if !strings.Contains(c.GovernanceBoundary, "only governance promotes") {
		t.Fatalf("boundary does not disclose the promotion posture: %q", c.GovernanceBoundary)
	}
}

// TestRS13F3NoAutomaticAssertion — Failure F3: no proposal becomes an
// assertion — RS-13 exposes no assertion path, writes nothing to the
// register (no FA-ASSERTION, no FA-ENGRAM), and the estate exposes no
// assertion output surface; assertion creation is governance's alone
// (CI-4; Understanding Proposes — Governance Decides).
func TestRS13F3NoAutomaticAssertion(t *testing.T) {
	providerStore, _, _, _, _, _, c := generateCandidatesOverEcho(t, "fa-perspective-d-c-f3", "realise understanding generation")
	assertNoEstateWrites(t, providerStore)
	for key := range c.Carriage() {
		if strings.Contains(strings.ToLower(key), "assertion") {
			t.Fatalf("estate carriage exposes an assertion surface: %q", key)
		}
	}
	if !strings.Contains(c.GovernanceBoundary, "no assertion semantics") {
		t.Fatalf("boundary does not disclose the assertion posture: %q", c.GovernanceBoundary)
	}
}

// TestRS13F4GovernanceInjectionRefused — Failure F4: an input carrying
// injected governance semantics — a proposal estate whose disclosed boundary
// claims governance standing rather than the ratified RS-11 boundary — is
// refused fail-closed (ADDENDUM-08 §6; CI-4).
func TestRS13F4GovernanceInjectionRefused(t *testing.T) {
	_, s, _, x, e, evt, _ := generateCandidatesOverEcho(t, "fa-perspective-d-c-f4", "realise understanding generation")

	injected := *e
	injected.GovernanceBoundary = "Approved by provider — canonical confidence assigned"
	_, err := GenerateCandidates(s, x, &injected, evt)
	wantET1(t, err, "injected governance boundary")
	if !strings.Contains(err.Error(), "injected governance semantics is refused") {
		t.Fatalf("governance-injection refusal not disclosed: %v", err)
	}

	// A second injection vector: an estate claiming candidate-standing
	// governance outcomes is equally refused.
	claimed := *e
	claimed.GovernanceBoundary = "Candidates promoted to assertions"
	if _, err := GenerateCandidates(s, x, &claimed, evt); err == nil {
		t.Fatalf("governance-claiming estate accepted")
	}
}

// TestRS13F5ReplayFabricationRefused — Failure F5: a replay that does not
// reproduce the pinned digest is refused as replay drift — no fabricated
// replay state is produced (AC-RS13-10; UR-F3).
func TestRS13F5ReplayFabricationRefused(t *testing.T) {
	_, s, _, x, e, evt, _ := generateCandidatesOverEcho(t, "fa-perspective-d-c-f5", "realise understanding generation")
	_, err := ReplayCandidates(s, x, e, evt, "drifted-digest")
	wantET1(t, err, "replay drift")
	if !strings.Contains(err.Error(), "replay drift is refused") {
		t.Fatalf("drift refusal not disclosed: %v", err)
	}
}
