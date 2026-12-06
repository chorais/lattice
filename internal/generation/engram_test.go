// RS-14 Engram Candidate Construction verification suite (ECOS-F:15 WS-D;
// AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-09, authorised by
// AUTHORITY-ECOS-F-15-WS-D-RS13-DISPOSITION-01 §9).
//
// Covered: the golden Engram Candidate (RAT-RS14-G1..G7 — construction, EI-1
// lineage completeness, attribution, replay, audit reconstruction, the
// complete Candidate → Engram mapping and EI-2/EI-5 explainability), the
// disclosed dark postures (RAT-RS14-D1..D5 — explicit empty posture, absent
// confidence preserved, historical replay, minimal lawful lineage,
// explicit-None perspective lineage preserved) and the failure postures
// (RAT-RS14-F1..F6 — fabricated lineage, self-promotion, automatic assertion
// promotion, injected governance semantics, replay fabrication, provider
// authority leakage), all under the ADDENDUM-09 §12 Gates A–E and the
// governing invariant Candidate ≠ Engram Candidate ≠ Assertion.
package generation

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// generateEngramOverEcho resolves the generation intent, executes the echo
// provider, generates the RS-11 proposal estate, constructs the RS-13
// candidate estate, carries the generation chain — including the driving
// Perspective reference — into a Understanding Event through the ratified
// constructors and assembles the RS-14 Engram Candidate: the golden fixture
// for the RS-14 suite.
func generateEngramOverEcho(t *testing.T, id, goal string) (store.Store, *perspective.WorkingSet, *ResolvedStrategy, *ResolvedReasoningGoal, *ProviderExecution, *ProposalEstate, *CandidateEstate, gen.UnderstandingEvent, *EngramCandidate) {
	t.Helper()
	return generateEngramWithProvider(t, id, goal, NewEchoProvider("generation-echo", "v1"))
}

// generateEngramWithProvider is generateEngramOverEcho over a declared
// provider — the seam the dark-path fixtures use.
func generateEngramWithProvider(t *testing.T, id, goal string, p Provider) (store.Store, *perspective.WorkingSet, *ResolvedStrategy, *ResolvedReasoningGoal, *ProviderExecution, *ProposalEstate, *CandidateEstate, gen.UnderstandingEvent, *EngramCandidate) {
	t.Helper()
	providerStore, ws, g, s := resolveGenerationIntent(t, id, goal)
	x, err := ExecuteProvider(p, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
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
	evt, err = understandingevent.WithDrivingPerspective(evt, &gen.RecordReference{TargetClass: "FA-PERSPECTIVE", Identifier: id})
	if err != nil {
		t.Fatalf("carry driving perspective: %v", err)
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
	ec, err := GenerateEngramCandidate(evt, c)
	if err != nil {
		t.Fatalf("generate engram candidate: %v", err)
	}
	return providerStore, ws, s, g, x, e, c, evt, ec
}

// TestRS14EngramCandidateGolden — Gates A/B + Golden G1..G3: the RS-13
// candidate estate assembles the Engram Candidate (G1) with complete EI-1
// lineage (G2, Gate B) and complete attribution (G3); the consumed candidates
// are carried verbatim, the perspective/lens/signal/confidence lineage is
// consumed exactly as the event carries it, the evidence lineage is the
// consumed union, and the condition writes nothing to the register (EI-3/EI-4
// — conditions, not records).
func TestRS14EngramCandidateGolden(t *testing.T) {
	providerStore, _, s, _, x, _, c, evt, ec := generateEngramOverEcho(t, "fa-perspective-d-e-golden", "realise understanding generation")

	// G1 — construction: the candidate estate produces the Engram Candidate,
	// assembled never invented (ADDENDUM-09 §15).
	if ec.Empty() {
		t.Fatalf("golden engram candidate unexpectedly empty")
	}
	if len(ec.DerivedAssertionCandidates) != len(c.Candidates) {
		t.Fatalf("engram candidate count diverges from the candidate estate: %d vs %d", len(ec.DerivedAssertionCandidates), len(c.Candidates))
	}
	for i := range c.Candidates {
		if ec.DerivedAssertionCandidates[i].Digest != c.Candidates[i].Digest {
			t.Fatalf("engram candidate does not carry consumed candidate %d verbatim", i)
		}
	}
	if ec.CandidateEstateDigest != c.Digest {
		t.Fatalf("engram candidate does not pin the consumed candidate estate")
	}

	// G2 — lineage complete (EI-1/EI-5): event, perspective, lens, signal,
	// confidence and evidence lineage plus the generation pins.
	if ec.UnderstandingEvent != evt.Id {
		t.Fatalf("engram candidate does not pin the source event")
	}
	if ec.PerspectiveLineage.DrivingPerspective == nil ||
		ec.PerspectiveLineage.DrivingPerspective.TargetClass != "FA-PERSPECTIVE" ||
		ec.PerspectiveLineage.DrivingPerspective.Identifier != "fa-perspective-d-e-golden" {
		t.Fatalf("engram candidate does not carry the perspective lineage: %+v", ec.PerspectiveLineage.DrivingPerspective)
	}
	if len(ec.LensLineage) != len(evt.LensChain) {
		t.Fatalf("lens lineage not carried verbatim: %d vs %d", len(ec.LensLineage), len(evt.LensChain))
	}
	if len(ec.SignalLineage) != len(evt.SignalCarriage) {
		t.Fatalf("signal lineage not carried verbatim")
	}
	if ec.UnderstandingConfidence != nil {
		t.Fatalf("understanding confidence fabricated: %q", *ec.UnderstandingConfidence)
	}
	evidence := 0
	for _, cd := range c.Candidates {
		evidence += len(cd.Lineage.EvidenceReferences)
	}
	if len(ec.EvidenceLineage) != evidence || evidence == 0 {
		t.Fatalf("evidence lineage is not the consumed union: %d vs %d", len(ec.EvidenceLineage), evidence)
	}
	if ec.ResultDigest != c.ResultDigest || ec.GoalDigest != c.GoalDigest ||
		ec.StrategyDigest != c.StrategyDigest || ec.WorkingSetDigest != c.WorkingSetDigest {
		t.Fatalf("engram candidate lineage pins diverge from the candidate estate")
	}
	if ec.StrategyDigest != s.Digest || ec.ResultDigest != x.Result.Digest ||
		ec.GoalDigest != x.GoalDigest || ec.WorkingSetDigest != x.WorkingSetDigest {
		t.Fatalf("engram candidate lineage pins diverge from the generation chain")
	}

	// G3 — attribution complete: one DP-ID-E attribution across the chain.
	if ec.RequestedBy != c.RequestedBy || ec.ExecutedBy != c.ExecutedBy ||
		ec.KnowledgeState != c.KnowledgeState || ec.RequestedBy == "" || ec.ExecutedBy == "" {
		t.Fatalf("engram candidate attribution diverges: %s/%s/%s", ec.RequestedBy, ec.ExecutedBy, ec.KnowledgeState)
	}

	// Governance boundary (EI-4) carried and disclosed.
	if ec.GovernanceBoundary != EngramGovernanceBoundary {
		t.Fatalf("engram candidate does not carry the ratified boundary: %q", ec.GovernanceBoundary)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS14EngramReplayGolden — Golden G4 (Gate C): deterministic
// regeneration and ratified replay reproduce the pinned digest
// byte-identically (UR-F3), including over a fully replayed prior chain.
func TestRS14EngramReplayGolden(t *testing.T) {
	_, _, s, _, x, e, c, evt, ec := generateEngramOverEcho(t, "fa-perspective-d-e-replay", "realise understanding generation")

	ec2, err := GenerateEngramCandidate(evt, c)
	if err != nil {
		t.Fatalf("regenerate engram candidate: %v", err)
	}
	if ec2.Digest != ec.Digest {
		t.Fatalf("engram candidate is not deterministic: %s vs %s", ec2.Digest, ec.Digest)
	}
	r, err := ReplayEngramCandidate(evt, c, ec.Digest)
	if err != nil {
		t.Fatalf("replay engram candidate: %v", err)
	}
	if r.Digest != ec.Digest {
		t.Fatalf("replay diverges: %s vs %s", r.Digest, ec.Digest)
	}

	// The replay rides the full prior chain: replaying the proposal and
	// candidate estates first reproduces the same engram candidate.
	p2, err := ReplayProposals(s, x, e.Digest)
	if err != nil {
		t.Fatalf("replay proposals: %v", err)
	}
	c2, err := ReplayCandidates(s, x, p2, evt, c.Digest)
	if err != nil {
		t.Fatalf("replay candidates: %v", err)
	}
	r2, err := ReplayEngramCandidate(evt, c2, ec.Digest)
	if err != nil {
		t.Fatalf("replay over the replayed chain: %v", err)
	}
	if r2.Digest != ec.Digest {
		t.Fatalf("cross-stage replay diverges: %s vs %s", r2.Digest, ec.Digest)
	}
}

// TestRS14EngramAuditReconstruction — Golden G5 (Gate D): the persisted event
// carriage plus the Engram Candidate carriage reconstruct the chain without
// external state (MC14-F1 posture).
func TestRS14EngramAuditReconstruction(t *testing.T) {
	providerStore, _, _, _, _, _, c, evt, ec := generateEngramOverEcho(t, "fa-perspective-d-e-audit", "realise understanding generation")

	cc := ec.Carriage()
	if cc["Understanding Event"] != evt.Id {
		t.Fatalf("audit chain does not pin the source event")
	}
	if evt.UnderstandingProvider["Result Digest"] != ec.ResultDigest ||
		evt.UnderstandingProvider["Goal Digest"] != ec.GoalDigest ||
		evt.UnderstandingProvider["Working Set Digest"] != ec.WorkingSetDigest {
		t.Fatalf("audit chain does not reconstruct from the persisted event carriage")
	}
	if cc["Candidate Estate Digest"] != c.Digest {
		t.Fatalf("audit chain does not pin the consumed candidate estate")
	}
	provider, ok := cc["Provider Provenance"].(map[string]any)
	if !ok {
		t.Fatalf("audit chain does not carry the provider provenance: %T", cc["Provider Provenance"])
	}
	for _, key := range []string{"Provider Key", "Provider Version", "Posture", "Result Digest", "Validation Outcome"} {
		if provider[key] != evt.UnderstandingProvider[key] {
			t.Fatalf("provider provenance does not reconstruct from the event carriage: %s", key)
		}
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS14CandidateEngramMappingComplete — Golden G6 (Gate A): the
// Candidate → Engram mapping is complete — every consumed candidate rides the
// engram carriage under its ratified WS-B-5-D3 field names, per-key identical
// to the candidate's own carriage.
func TestRS14CandidateEngramMappingComplete(t *testing.T) {
	_, _, _, _, _, _, c, evt, ec := generateEngramOverEcho(t, "fa-perspective-d-e-mapping", "realise understanding generation")

	cc := ec.Carriage()
	nested, ok := cc["Derived Assertion Candidates"].([]map[string]any)
	if !ok {
		t.Fatalf("engram carriage does not carry the derived assertion candidates: %T", cc["Derived Assertion Candidates"])
	}
	if len(nested) != len(c.Candidates) {
		t.Fatalf("engram carriage mapping incomplete: %d vs %d", len(nested), len(c.Candidates))
	}
	for i, cd := range c.Candidates {
		want := cd.Carriage()
		if len(nested[i]) != len(want) {
			t.Fatalf("candidate %d carriage mapping incomplete", i)
		}
		for key, wv := range want {
			gv, ok := nested[i][key]
			if !ok {
				t.Fatalf("candidate %d carriage missing key %q", i, key)
			}
			if key == "Evidence References" {
				wrefs, wok := wv.([]map[string]any)
				grefs, gok := gv.([]map[string]any)
				if !wok || !gok || len(wrefs) != len(grefs) {
					t.Fatalf("candidate %d evidence references do not map", i)
				}
				for j := range wrefs {
					if wrefs[j]["Reference"] != grefs[j]["Reference"] || wrefs[j]["Quote"] != grefs[j]["Quote"] {
						t.Fatalf("candidate %d evidence reference %d does not map", i, j)
					}
				}
				continue
			}
			if gv != wv {
				t.Fatalf("candidate %d carriage key %q diverges: %v vs %v", i, key, gv, wv)
			}
		}
		if nested[i]["Understanding Event"] != evt.Id {
			t.Fatalf("candidate %d does not pin the source event", i)
		}
	}
}

// TestRS14EngramExplainability — Golden G7 (Gate B): the Engram Candidate
// fully explains why it exists, how it was produced, what evidence existed,
// what confidence existed and what lineage existed (AC-RS14-11; EI-2/EI-5).
func TestRS14EngramExplainability(t *testing.T) {
	_, _, s, g, x, _, c, evt, ec := generateEngramOverEcho(t, "fa-perspective-d-e-explain", "realise understanding generation")

	cc := ec.Carriage()
	// Why it exists: the consumed candidate estate and its candidates.
	if cc["Candidate Estate Digest"] != c.Digest {
		t.Fatalf("explainability: the engram does not disclose what it was assembled from")
	}
	// How it was produced: the pinned intent, strategy and provider
	// provenance.
	if cc["Goal Digest"] != x.GoalDigest || cc["Strategy Digest"] != s.Digest {
		t.Fatalf("explainability: the engram does not disclose how it was produced")
	}
	if _, ok := cc["Provider Provenance"].(map[string]any); !ok {
		t.Fatalf("explainability: the engram does not disclose the provider provenance")
	}
	// What evidence existed: the consumed evidence lineage.
	evidence, ok := cc["Evidence References"].([]map[string]any)
	if !ok || len(evidence) == 0 || len(evidence) != len(ec.EvidenceLineage) {
		t.Fatalf("explainability: the engram does not disclose its evidence: %T", cc["Evidence References"])
	}
	if evidence[0]["Reference"] != ec.EvidenceLineage[0].Reference.TargetClass+"/"+ec.EvidenceLineage[0].Reference.Identifier {
		t.Fatalf("explainability: the evidence lineage does not reconstruct")
	}
	// What confidence existed: the disclosed confidence posture — the event
	// confidence is absent and the absence is disclosed, never defaulted.
	if cc["Understanding Confidence"] != "absent" || ec.UnderstandingConfidence != nil {
		t.Fatalf("explainability: the confidence posture is not disclosed")
	}
	// What lineage existed: event, perspective, lens and signal lineage.
	if cc["Understanding Event"] != evt.Id {
		t.Fatalf("explainability: the engram does not disclose its event lineage")
	}
	if cc["Driving Perspective"] != "FA-PERSPECTIVE/fa-perspective-d-e-explain" {
		t.Fatalf("explainability: the engram does not disclose its perspective lineage: %v", cc["Driving Perspective"])
	}
	if _, ok := cc["Lens Chain"].([]map[string]any); !ok {
		t.Fatalf("explainability: the engram does not disclose its lens lineage")
	}
	if _, ok := cc["Signal Carriage"].([]map[string]any); !ok {
		t.Fatalf("explainability: the engram does not disclose its signal lineage")
	}
	if g.Digest == "" {
		t.Fatalf("explainability: the generation intent lost its digest")
	}
}

// TestRS14D1NoCandidatesExplicitResult — Dark D1: an empty candidate estate
// assembles an explicitly empty Engram Candidate: the posture is disclosed,
// deterministic and replayable; nothing is fabricated over it.
func TestRS14D1NoCandidatesExplicitResult(t *testing.T) {
	providerStore, _, _, _, _, _, c, evt, ec := generateEngramWithProvider(t, "fa-perspective-d-e-d1", "realise understanding generation", &stubProvider{
		key: "generation-stub", version: "v1",
		posture: "Stub (disclosed empty posture)",
		out:     emptyOutput(),
	})
	if !c.Empty() {
		t.Fatalf("empty posture not realised upstream: %d candidates", len(c.Candidates))
	}
	if !ec.Empty() {
		t.Fatalf("the empty posture was not preserved: %d candidates", len(ec.DerivedAssertionCandidates))
	}
	if len(ec.EvidenceLineage) != 0 {
		t.Fatalf("evidence fabricated over the empty posture: %d references", len(ec.EvidenceLineage))
	}
	// Explicit, deterministic and replayable.
	ec2, err := GenerateEngramCandidate(evt, c)
	if err != nil {
		t.Fatalf("regenerate over the empty posture: %v", err)
	}
	if ec2.Digest != ec.Digest {
		t.Fatalf("the empty posture is not deterministic: %s vs %s", ec2.Digest, ec.Digest)
	}
	if _, err := ReplayEngramCandidate(evt, c, ec.Digest); err != nil {
		t.Fatalf("replay over the empty posture: %v", err)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS14D2ConfidenceAbsentPreserved — Dark D2: the event carries no
// Understanding Confidence and the candidates carry no producer confidence
// recommendations — absence is preserved at every confidence surface, never
// defaulted (DP-UE-D; DP-DA-G).
func TestRS14D2ConfidenceAbsentPreserved(t *testing.T) {
	_, _, _, _, _, _, _, _, ec := generateEngramOverEcho(t, "fa-perspective-d-e-d2", "realise understanding generation")
	if ec.UnderstandingConfidence != nil {
		t.Fatalf("understanding confidence defaulted: %q", *ec.UnderstandingConfidence)
	}
	if v := ec.Carriage()["Understanding Confidence"]; v != "absent" {
		t.Fatalf("carriage does not disclose the absence: %v", v)
	}
	for _, cd := range ec.DerivedAssertionCandidates {
		if cd.ProducerConfidenceRecommendation != nil {
			t.Fatalf("producer confidence recommendation defaulted: %q", *cd.ProducerConfidenceRecommendation)
		}
		if v := cd.Carriage()["Producer Confidence Recommendation"]; v != "absent" {
			t.Fatalf("candidate %d carriage does not disclose the absence: %v", cd.Ordinal, v)
		}
	}
}

// TestRS14D3HistoricalReplay — Dark D3: historical reconstruction over a
// fresh execution of the same pinned intent reproduces the pinned Engram
// Candidate; a divergent pinned digest is refused as replay drift.
func TestRS14D3HistoricalReplay(t *testing.T) {
	_, ws, s, g, _, _, _, evt, ec := generateEngramOverEcho(t, "fa-perspective-d-e-d3", "realise understanding generation")

	// Historical reconstruction: a fresh provider execution over the same
	// pinned intent regenerates the whole chain.
	x2, err := ExecuteProvider(NewEchoProvider("generation-echo", "v1"), ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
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
	ec2, err := GenerateEngramCandidate(evt, c2)
	if err != nil {
		t.Fatalf("historical engram regeneration: %v", err)
	}
	if ec2.Digest != ec.Digest {
		t.Fatalf("historical reconstruction diverges: %s vs %s", ec2.Digest, ec.Digest)
	}
	// Divergent pinned digest refused — replay drift, never fabricated state.
	if _, err := ReplayEngramCandidate(evt, c2, "drifted-digest"); err == nil {
		t.Fatalf("divergent pinned digest was accepted")
	} else if !strings.Contains(err.Error(), "replay drift") {
		t.Fatalf("drift refusal not disclosed: %v", err)
	}
}

// generateEngram resolves the generation intent first, then builds the
// provider output over the resolved working set, strategy and goal, so that
// a disclosed minimal posture can reference lawful runtime lineage without
// re-derivation.
func generateEngram(t *testing.T, id, goal string, output func(ws *perspective.WorkingSet, s *ResolvedStrategy, g *ResolvedReasoningGoal) ProviderOutput) (store.Store, *perspective.WorkingSet, *ResolvedStrategy, *ResolvedReasoningGoal, *ProviderExecution, *ProposalEstate, *CandidateEstate, gen.UnderstandingEvent, *EngramCandidate) {
	t.Helper()
	_, ws, g, s := resolveGenerationIntent(t, id, goal)
	return generateEngramWithProvider(t, id, goal, &stubProvider{
		key: "generation-stub", version: "v1",
		posture: "Stub (disclosed minimal posture)",
		out:     output(ws, s, g),
	})
}

// TestRS14D4MinimalLawfulLineage — Dark D4: an Engram Candidate over the
// minimal lawful lineage — a single candidate citing a single admitted
// evidence entry, over an event carrying exactly the mandatory ratified
// carriages — replays and audits completely (EI-5 minimum honoured; nothing
// beyond the mandatory lineage is demanded).
func TestRS14D4MinimalLawfulLineage(t *testing.T) {
	providerStore, _, _, _, _, _, c, evt, ec := generateEngram(t, "fa-perspective-d-e-d4", "realise understanding generation", func(ws *perspective.WorkingSet, s *ResolvedStrategy, g *ResolvedReasoningGoal) ProviderOutput {
		return ProviderOutput{
			SchemaVersion: URSchemaVersion,
			Summary:       "Minimal lawful posture: one admitted item, one evidence entry, one proposal.",
			ReasoningTrace: []string{
				"Minimal posture over working set digest " + ws.Digest,
			},
			Explanation: "Disclosed minimal posture: exactly one proposal anchored to exactly one admitted evidence entry — the minimal lawful lineage (EI-5).",
			Evidence: []ProviderEvidence{{
				Ordinal:   0,
				Reference: ws.Items[0].Reference,
				Quote:     ws.Items[0].Explanation,
			}},
			ProposedAssertions: []ProviderAssertionProposal{{
				Ordinal:              0,
				Class:                s.Vocabularies.ProposalClasses[0],
				Statement:            "Minimal lawful engram posture — a recommendation, never a decision.",
				EvidenceOrdinals:     []int{0},
				StatusRecommendation: s.Vocabularies.StatusRecommendationClasses[0],
			}},
		}
	})
	if len(c.Candidates) != 1 || len(ec.DerivedAssertionCandidates) != 1 {
		t.Fatalf("minimal posture not realised: %d candidates / %d engram candidates", len(c.Candidates), len(ec.DerivedAssertionCandidates))
	}
	if len(ec.EvidenceLineage) != 1 {
		t.Fatalf("minimal lawful lineage not realised: %d evidence references", len(ec.EvidenceLineage))
	}
	if _, err := ReplayEngramCandidate(evt, c, ec.Digest); err != nil {
		t.Fatalf("minimal engram replay: %v", err)
	}
	// Audit (Gate D): the engram carriage reconstructs completely.
	cc := ec.Carriage()
	if cc["Understanding Event"] != evt.Id || cc["Candidate Estate Digest"] != c.Digest {
		t.Fatalf("minimal engram audit does not reconstruct: %v", cc)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS14D5ExplicitNonePerspective — Dark D5: an event carrying the
// explicit-None posture (nil driving perspective — ADR-0123 D-6, "owning
// Perspective or None") preserves the posture through the Engram Candidate:
// disclosed absence, never inferred, replay and audit succeed.
func TestRS14D5ExplicitNonePerspective(t *testing.T) {
	providerStore, ws, s, g, _, e, c, evt, ec := generateEngramOverEcho(t, "fa-perspective-d-e-d5", "realise understanding generation")

	// Rebuild the source event without the driving perspective: nil is the
	// explicit-None posture (ADR-0123 D-6).
	evtNone, err := understandingevent.NewEvent(strings.Replace("fa-perspective-d-e-d5", "fa-perspective-d-", "fa-understanding-event-", 1))
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	evtNone, err = CarryGoal(evtNone, g)
	if err != nil {
		t.Fatalf("carry goal: %v", err)
	}
	evtNone, err = CarryStrategy(evtNone, s)
	if err != nil {
		t.Fatalf("carry strategy: %v", err)
	}
	evtNone, err = CarryProviderExecution(evtNone, xOf(t, ws, s, g))
	if err != nil {
		t.Fatalf("carry provider execution: %v", err)
	}
	_ = e
	// The fixture chain executed a real perspective; the candidate estate pins
	// its lineage, so the explicit-None reconstruction rides the same estate.
	ecNone, err := GenerateEngramCandidate(evtNone, c)
	if err != nil {
		t.Fatalf("engram candidate over the explicit-None lineage: %v", err)
	}
	if ecNone.PerspectiveLineage.DrivingPerspective != nil {
		t.Fatalf("explicit-None posture not preserved: %+v", ecNone.PerspectiveLineage.DrivingPerspective)
	}
	if v := ecNone.Carriage()["Driving Perspective"]; v != "absent" {
		t.Fatalf("carriage does not disclose the explicit-None posture: %v", v)
	}
	if _, err := ReplayEngramCandidate(evtNone, c, ecNone.Digest); err != nil {
		t.Fatalf("explicit-None replay: %v", err)
	}
	_ = evt
	_ = ec
	assertNoEstateWrites(t, providerStore)
}

// xOf re-executes the echo provider over the pinned intent — the fresh
// execution the explicit-None reconstruction rides.
func xOf(t *testing.T, ws *perspective.WorkingSet, s *ResolvedStrategy, g *ResolvedReasoningGoal) *ProviderExecution {
	t.Helper()
	x, err := ExecuteProvider(NewEchoProvider("generation-echo", "v1"), ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("re-execute provider: %v", err)
	}
	return x
}

// TestRS14F1FabricatedLineageRefused — Failure F1 (RAT-RS14-F1): an Engram
// Candidate assembly over a fabricated lineage is refused — a tampered estate
// digest, a fabricated per-candidate digest, a lineage-mismatched source event
// or an anonymous source event refuses the assembly; Engram Candidates are
// assembled from verified inputs only.
func TestRS14F1FabricatedLineageRefused(t *testing.T) {
	_, _, s, _, x, _, c, evt, _ := generateEngramOverEcho(t, "fa-perspective-d-e-f1", "realise understanding generation")

	// Vector 1 — tampered estate digest.
	tampered := *c
	tampered.Digest = "fabricated-estate-digest"
	_, err := GenerateEngramCandidate(evt, &tampered)
	wantET1(t, err, "tampered estate digest")
	if !strings.Contains(err.Error(), "does not reproduce its own digest") {
		t.Fatalf("tampered-estate refusal not disclosed: %v", err)
	}

	// Vector 2 — fabricated per-candidate digest with a recomputed estate
	// digest (the estate self-consistency holds; the candidate does not).
	forged := *c
	forged.Candidates = append([]DerivedAssertionCandidate(nil), c.Candidates...)
	forged.Candidates[0] = c.Candidates[0]
	forged.Candidates[0].Digest = "fabricated-candidate-digest"
	forged.Digest = candidateEstateDigest(&forged)
	_, err = GenerateEngramCandidate(evt, &forged)
	wantET1(t, err, "fabricated candidate digest")
	if !strings.Contains(err.Error(), "does not reproduce its pinned digest") {
		t.Fatalf("fabricated-candidate refusal not disclosed: %v", err)
	}

	// Vector 3 — lineage-mismatched source event: an event whose provider
	// carriage pins an alien generation lineage.
	alienEvent, err := understandingevent.NewEvent("fa-understanding-event-e-f1-alien")
	if err != nil {
		t.Fatalf("new alien event: %v", err)
	}
	alienEvent, err = understandingevent.WithUnderstandingProvider(alienEvent, map[string]any{
		"Provider Key": x.ProviderKey, "Provider Version": x.ProviderVersion, "Posture": x.Posture,
		"Goal Digest": "alien-goal", "Strategy Digest": "alien-strategy",
		"Working Set Digest": "alien-working-set", "Result Digest": "alien-result",
	})
	if err != nil {
		t.Fatalf("carry alien provider: %v", err)
	}
	_, err = GenerateEngramCandidate(alienEvent, c)
	wantET1(t, err, "lineage-mismatched event")
	if !strings.Contains(err.Error(), "does not pin the generation lineage") {
		t.Fatalf("mismatched-event refusal not disclosed: %v", err)
	}

	// Vector 4 — anonymous source event.
	_, err = GenerateEngramCandidate(gen.UnderstandingEvent{}, c)
	wantET1(t, err, "anonymous event")
	if !strings.Contains(err.Error(), "no identity") {
		t.Fatalf("anonymous-event refusal not disclosed: %v", err)
	}
	_ = s
}

// TestRS14F2SelfPromotionRefused — Failure F2: the Engram Candidate may be
// reviewed but may not self-promote (EI-4) — the condition and its carriage
// name no governance-decision surface, the disclosed boundary names RS-15 as
// the only handoff, and the register is untouched.
func TestRS14F2SelfPromotionRefused(t *testing.T) {
	providerStore, _, _, _, _, _, _, _, ec := generateEngramOverEcho(t, "fa-perspective-d-e-f2", "realise understanding generation")
	// The reserved governance surfaces plus the promotion/approval surfaces:
	// the ratified candidate field "Status" is lawful (WS-B-5-D3
	// recommendation carrier) and the ratified EI-1 field names are excluded
	// below — the scan targets governance-decision surfaces only.
	reserved := map[string]bool{
		"canonical confidence": true, "fact status": true, "visibility classification": true,
		"visibility": true, "approval state": true, "authority": true,
		"approval": true, "promotion": true,
	}
	for key := range ec.Carriage() {
		if reserved[strings.ToLower(key)] {
			t.Fatalf("engram carriage names a governance-decision surface: %q", key)
		}
	}
	for key := range ec.DerivedAssertionCandidates[0].Carriage() {
		if reserved[strings.ToLower(key)] {
			t.Fatalf("candidate carriage names a governance-decision surface: %q", key)
		}
	}
	if !strings.Contains(ec.GovernanceBoundary, "no promotion path") ||
		!strings.Contains(ec.GovernanceBoundary, "only governance promotes") {
		t.Fatalf("boundary does not disclose the promotion posture: %q", ec.GovernanceBoundary)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS14F3NoAutomaticAssertion — Failure F3: an Engram Candidate never
// becomes an assertion automatically — the carriage exposes no assertion
// surface beyond the ratified EI-1 field name, no register writes occur, and
// the boundary discloses the assertion posture.
func TestRS14F3NoAutomaticAssertion(t *testing.T) {
	providerStore, _, _, _, _, _, _, _, ec := generateEngramOverEcho(t, "fa-perspective-d-e-f3", "realise understanding generation")
	assertNoEstateWrites(t, providerStore)
	for key := range ec.Carriage() {
		// "Derived Assertion Candidates" is the ratified EI-1 field carrying
		// the consumed candidates — the scan targets assertion *semantics*
		// surfaces only.
		if key == "Derived Assertion Candidates" {
			continue
		}
		if strings.Contains(strings.ToLower(key), "assertion") {
			t.Fatalf("engram carriage exposes an assertion surface: %q", key)
		}
	}
	if !strings.Contains(ec.GovernanceBoundary, "no assertion semantics") {
		t.Fatalf("boundary does not disclose the assertion posture: %q", ec.GovernanceBoundary)
	}
}

// TestRS14F4GovernanceInjectionRefused — Failure F4: governance information
// injected into the chain is refused — an estate whose disclosed boundary has
// been mutated to carry governance semantics, and a source event whose
// attribution carries governance roles, both refuse the assembly.
func TestRS14F4GovernanceInjectionRefused(t *testing.T) {
	_, _, _, _, _, _, c, evt, _ := generateEngramOverEcho(t, "fa-perspective-d-e-f4", "realise understanding generation")

	// Vector 1 — injected governance boundary on the consumed estate.
	injected := *c
	injected.GovernanceBoundary = "Approved by provider — canonical confidence assigned"
	_, err := GenerateEngramCandidate(evt, &injected)
	wantET1(t, err, "injected governance boundary")
	if !strings.Contains(err.Error(), "injected governance semantics is refused") {
		t.Fatalf("governance-injection refusal not disclosed: %v", err)
	}

	// Vector 2 — governance attribution role on the source event.
	evtGov, err := understandingevent.WithAttribution(evt, understandingevent.Attribution{ApprovedBy: "someone"})
	if err != nil {
		t.Fatalf("carry governance attribution: %v", err)
	}
	_, err = GenerateEngramCandidate(evtGov, c)
	wantET1(t, err, "governance attribution role")
	if !strings.Contains(err.Error(), "governance standing") {
		t.Fatalf("governance-role refusal not disclosed: %v", err)
	}
}

// TestRS14F5ReplayFabricationRefused — Failure F5: replay against a divergent
// pinned digest refuses as replay drift — replay never silently regenerates
// and no fabricated replay state is produced.
func TestRS14F5ReplayFabricationRefused(t *testing.T) {
	_, _, _, _, _, _, c, evt, _ := generateEngramOverEcho(t, "fa-perspective-d-e-f5", "realise understanding generation")
	_, err := ReplayEngramCandidate(evt, c, "drifted-digest")
	wantET1(t, err, "replay drift")
	if !strings.Contains(err.Error(), "replay drift is refused") {
		t.Fatalf("drift refusal not disclosed: %v", err)
	}
}

// TestRS14F6ProviderAuthorityLeakage — Failure F6: provider authority leakage
// is refused — a provider provenance mapping naming a reserved governance
// surface refuses the assembly (Provider != Authority; the provider confers
// nothing).
func TestRS14F6ProviderAuthorityLeakage(t *testing.T) {
	_, _, _, _, x, _, c, evt, _ := generateEngramOverEcho(t, "fa-perspective-d-e-f6", "realise understanding generation")

	leaked := make(map[string]any, len(evt.UnderstandingProvider)+1)
	for k, v := range evt.UnderstandingProvider {
		leaked[k] = v
	}
	leaked["Authority"] = "granted by provider"
	evtLeak, err := understandingevent.WithUnderstandingProvider(evt, leaked)
	if err != nil {
		t.Fatalf("carry leaked provider: %v", err)
	}
	_ = x
	_, err = GenerateEngramCandidate(evtLeak, c)
	wantET1(t, err, "provider authority leakage")
	if !strings.Contains(err.Error(), "reserved governance surface") {
		t.Fatalf("authority-leakage refusal not disclosed: %v", err)
	}
}
