// RS-15 Governance Handoff verification suite (ECOS-F:15 WS-D;
// AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-10, authorised by
// AUTHORITY-ECOS-F-15-WS-D-RS14-DISPOSITION-01 §9).
//
// Covered: the golden Governance Handoff (RAT-RS15-G1..G6 — construction,
// full lineage, attribution, replay, governance-package reconstruction and
// the complete generation chain delivered), the disclosed dark postures
// (RAT-RS15-D1..D4 — absent candidate, absent confidence preserved,
// historical replay, minimal lawful lineage) and the failure postures
// (RAT-RS15-F1..F6 — runtime approval, runtime promotion, runtime assertion,
// fabricated governance metadata, replay fabrication, provider authority
// leakage), all under the ADDENDUM-10 §11 Gates A–E and the governing
// invariant Understanding Proposes — Governance Decides (Runtime ≠
// Governance; GI-2/GI-5).
package generation

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// generateHandoffOverEcho resolves the generation intent, executes the echo
// provider, generates the RS-11 proposal estate, constructs the RS-13
// candidate estate, carries the generation chain into a Understanding Event
// through the ratified constructors, assembles the RS-14 Engram Candidate and
// packages the RS-15 Governance Handoff: the golden fixture for the RS-15
// suite.
func generateHandoffOverEcho(t *testing.T, id, goal string) (store.Store, *perspective.WorkingSet, *ResolvedStrategy, *ResolvedReasoningGoal, *ProviderExecution, *ProposalEstate, *CandidateEstate, gen.UnderstandingEvent, *EngramCandidate, *GovernanceHandoff) {
	t.Helper()
	providerStore, ws, s, g, x, e, c, evt, ec := generateEngramOverEcho(t, id, goal)
	h, err := GenerateGovernanceHandoff(evt, ec)
	if err != nil {
		t.Fatalf("generate governance handoff: %v", err)
	}
	return providerStore, ws, s, g, x, e, c, evt, ec, h
}

// generateHandoff resolves the generation intent, executes a disclosed stub
// provider over the caller's output posture, and packages the resulting
// generation chain into a RS-15 Governance Handoff — the D-suite fixture for
// disclosed postures (empty, minimal lawful).
func generateHandoff(t *testing.T, id, goal string, output func(ws *perspective.WorkingSet, s *ResolvedStrategy, g *ResolvedReasoningGoal) ProviderOutput) (store.Store, *perspective.WorkingSet, *ResolvedStrategy, *ResolvedReasoningGoal, *ProviderExecution, *ProposalEstate, *CandidateEstate, gen.UnderstandingEvent, *EngramCandidate, *GovernanceHandoff) {
	t.Helper()
	providerStore, ws, s, g, x, e, c, evt, ec := generateEngram(t, id, goal, output)
	h, err := GenerateGovernanceHandoff(evt, ec)
	if err != nil {
		t.Fatalf("generate governance handoff: %v", err)
	}
	return providerStore, ws, s, g, x, e, c, evt, ec, h
}

// TestRS15GovernanceHandoffGolden — Golden G1: an Engram Candidate produces a
// Governance Handoff — one handoff per generation chain, the Engram Candidate
// consumed verbatim (GI-3/GI-4), the disclosed handoff boundary carried, and
// the digest a deterministic function of the declared inputs alone (identical
// inputs, identical digest — UR-F3; AC-RS15-1/6).
func TestRS15GovernanceHandoffGolden(t *testing.T) {
	providerStore, _, _, _, _, _, c, evt, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-g1", "realise understanding generation")
	if h.UnderstandingEvent != evt.Id {
		t.Fatalf("handoff does not pin the source event")
	}
	if h.EngramDigest != ec.Digest || h.Engram.Digest != ec.Digest {
		t.Fatalf("handoff does not pin the consumed Engram Candidate")
	}
	if h.ResultDigest != ec.ResultDigest || h.GoalDigest != ec.GoalDigest ||
		h.StrategyDigest != ec.StrategyDigest || h.WorkingSetDigest != ec.WorkingSetDigest {
		t.Fatalf("handoff lineage pins diverge from the consumed record")
	}
	if !strings.Contains(h.GovernanceBoundary, "only governance may decide") ||
		!strings.Contains(h.GovernanceBoundary, "decides nothing") {
		t.Fatalf("handoff boundary not disclosed: %q", h.GovernanceBoundary)
	}
	if h.Digest == "" {
		t.Fatalf("handoff digest unpinned")
	}
	// Determinism: the same pinned inputs reproduce the identical handoff.
	h2, err := GenerateGovernanceHandoff(evt, ec)
	if err != nil {
		t.Fatalf("regenerate handoff: %v", err)
	}
	if h2.Digest != h.Digest {
		t.Fatalf("handoff digest is not a deterministic function of the pinned inputs: %s vs %s", h2.Digest, h.Digest)
	}
	if h2.EngramDigest != c.Digest && h2.EngramDigest != ec.Digest {
		t.Fatalf("regenerated handoff does not pin the consumed record")
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS15FullLineageInHandoff — Golden G2: the full lineage appears in the
// handoff (GI-3) — Event, Perspective, Lens, Signal, Confidence, Evidence,
// Candidates, Provider Provenance and the complete digest pin set are all
// present, unmodified, through the verbatim Engram Candidate and the handoff
// pins.
func TestRS15FullLineageInHandoff(t *testing.T) {
	_, _, _, _, _, _, _, evt, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-g2", "realise understanding generation")
	if h.EngramDigest != ec.Digest {
		t.Fatalf("handoff does not pin the consumed Engram Candidate")
	}
	if h.Engram.UnderstandingEvent != evt.Id || h.UnderstandingEvent != evt.Id {
		t.Fatalf("handoff does not preserve the event lineage")
	}
	// The consumed record is carried verbatim: every EI-1 lineage surface is
	// present and unmodified.
	if len(h.Engram.DerivedAssertionCandidates) != len(ec.DerivedAssertionCandidates) {
		t.Fatalf("handoff does not preserve the candidate lineage")
	}
	for i := range ec.DerivedAssertionCandidates {
		if h.Engram.DerivedAssertionCandidates[i].Digest != ec.DerivedAssertionCandidates[i].Digest {
			t.Fatalf("handoff modified candidate %d — the record must be preserved without modification (GI-3)", i)
		}
	}
	if len(h.Engram.EvidenceLineage) != len(ec.EvidenceLineage) {
		t.Fatalf("handoff does not preserve the evidence lineage")
	}
	if len(h.Engram.LensLineage) != len(ec.LensLineage) ||
		len(h.Engram.SignalLineage) != len(ec.SignalLineage) {
		t.Fatalf("handoff does not preserve the lens/signal lineage")
	}
	if h.Engram.ProviderProvenance["Result Digest"] != ec.ProviderProvenance["Result Digest"] {
		t.Fatalf("handoff does not preserve the provider provenance")
	}
	if (h.Engram.UnderstandingConfidence == nil) != (ec.UnderstandingConfidence == nil) {
		t.Fatalf("handoff does not preserve the confidence lineage")
	}
	nested := h.Carriage()["Engram Candidate"].(map[string]any)
	for _, key := range []string{"Understanding Event", "Driving Perspective", "Lens Chain", "Signal Carriage", "Understanding Confidence", "Evidence References", "Derived Assertion Candidates", "Provider Provenance", "Candidate Estate Digest"} {
		if _, ok := nested[key]; !ok {
			t.Fatalf("handoff lineage surface %q missing from the packaged record (GI-3)", key)
		}
	}
}

// TestRS15AttributionPreserved — Golden G3: attribution is preserved through
// the handoff (GI-1) — the DP-ID-E roles and the knowledge state are carried
// from the generation chain verbatim, and the packaged record's attribution
// matches.
func TestRS15AttributionPreserved(t *testing.T) {
	_, _, _, _, _, _, _, _, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-g3", "realise understanding generation")
	if h.RequestedBy != ec.RequestedBy || h.ExecutedBy != ec.ExecutedBy || h.KnowledgeState != ec.KnowledgeState {
		t.Fatalf("handoff attribution diverges from the consumed record")
	}
	if h.Engram.RequestedBy != ec.RequestedBy || h.Engram.ExecutedBy != ec.ExecutedBy {
		t.Fatalf("packaged record attribution diverges")
	}
	nested := h.Carriage()["Engram Candidate"].(map[string]any)
	if nested["Requested By"] != h.RequestedBy || nested["Executed By"] != h.ExecutedBy {
		t.Fatalf("handoff carriage attribution diverges from the packaged record")
	}
}

// TestRS15HandoffReplayGolden — Golden G4: replay reproduces the handoff
// package — the ratified replay over a regenerated Engram Candidate
// reconstructs the handoff byte-identically (UR-F3; AC-RS15-4).
func TestRS15HandoffReplayGolden(t *testing.T) {
	_, _, s, _, x, e, c, evt, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-g4", "realise understanding generation")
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
	if h2.Digest != h.Digest || h2.EngramDigest != h.EngramDigest {
		t.Fatalf("G4 replay diverges: handoff %s vs %s, engram %s vs %s", h2.Digest, h.Digest, h2.EngramDigest, h.EngramDigest)
	}
}

// TestRS15GovernancePackageReconstructable — Golden G5: the governance
// package is reconstructable from the handoff carriage plus the persisted
// event alone (Gate D; AC-RS15-5/12) — the packaged record's digest, the
// lineage pins and every consumed candidate reconstruct per-key, without
// external reconstruction.
func TestRS15GovernancePackageReconstructable(t *testing.T) {
	providerStore, _, _, _, _, _, c, evt, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-g5", "realise understanding generation")
	cc := h.Carriage()
	if cc["Understanding Event"] != evt.Id {
		t.Fatalf("G5 handoff carriage does not pin the source event")
	}
	if cc["Engram Digest"] != ec.Digest {
		t.Fatalf("G5 handoff carriage does not pin the consumed record")
	}
	if cc["Result Digest"] != evt.UnderstandingProvider["Result Digest"] ||
		cc["Goal Digest"] != evt.UnderstandingProvider["Goal Digest"] ||
		cc["Working Set Digest"] != evt.UnderstandingProvider["Working Set Digest"] {
		t.Fatalf("G5 handoff carriage does not reconstruct the persisted lineage pins")
	}
	nested, ok := cc["Engram Candidate"].(map[string]any)
	if !ok {
		t.Fatalf("G5 handoff carriage does not package the complete generation record")
	}
	if nested["Digest"] != ec.Digest || nested["Candidate Estate Digest"] != c.Digest {
		t.Fatalf("G5 packaged record does not reconstruct the consumed chain")
	}
	packaged, ok := nested["Derived Assertion Candidates"].([]map[string]any)
	if !ok || len(packaged) != len(c.Candidates) {
		t.Fatalf("G5 packaged record does not reconstruct every consumed candidate")
	}
	for i, cd := range c.Candidates {
		if packaged[i]["Digest"] != cd.Digest {
			t.Fatalf("G5 candidate digest %d not reconstructed from the package", i)
		}
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS15CompleteGenerationChainDelivered — Golden G6: the complete
// generation chain is delivered (GI-4: nothing is hidden) — the handoff
// packages the Engram Candidate verbatim, whose carriage reconstructs the
// Event → Perspective → Lens → Result → Proposal → Candidate chain, and the
// handoff pins every stage digest (AC-RS15-12).
func TestRS15CompleteGenerationChainDelivered(t *testing.T) {
	_, _, _, _, _, e, c, evt, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-g6", "realise understanding generation")
	nested := h.Carriage()["Engram Candidate"].(map[string]any)
	// The complete chain, per stage, through the packaged record and the
	// handoff pins:
	if nested["Understanding Event"] != evt.Id {
		t.Fatalf("G6 event stage not delivered")
	}
	if h.GoalDigest == "" || h.StrategyDigest == "" || h.ResultDigest == "" || h.WorkingSetDigest == "" {
		t.Fatalf("G6 goal/strategy/result stage pins not delivered")
	}
	if nested["Candidate Estate Digest"] != c.Digest {
		t.Fatalf("G6 proposal→candidate stage not delivered")
	}
	if nested["Digest"] != ec.Digest || h.EngramDigest != ec.Digest {
		t.Fatalf("G6 engram stage not delivered")
	}
	packaged := nested["Derived Assertion Candidates"].([]map[string]any)
	if len(packaged) != len(e.Proposals) || len(packaged) != len(c.Candidates) {
		t.Fatalf("G6 chain not delivered one-to-one: %d packaged / %d proposals / %d candidates", len(packaged), len(e.Proposals), len(c.Candidates))
	}
	for i := range c.Candidates {
		if packaged[i]["Content"] != e.Proposals[i].Statement {
			t.Fatalf("G6 candidate %d content not delivered verbatim through the chain", i)
		}
	}
	if len(nested["Evidence References"].([]map[string]any)) != len(ec.EvidenceLineage) {
		t.Fatalf("G6 evidence lineage not delivered completely")
	}
}

// TestRS15D1CandidateAbsentExplicitResult — Dark D1: a handoff over an Engram
// Candidate whose consumed estate carried no candidates packages the
// disclosed empty posture explicitly — the emptiness is delivered to
// governance as carried, nothing is fabricated over it, and the handoff
// remains replayable (RAT-RS15-D1).
func TestRS15D1CandidateAbsentExplicitResult(t *testing.T) {
	providerStore, _, _, _, _, _, _, evt, ec, h := generateHandoff(t, "fa-perspective-d-h-d1", "realise understanding generation", func(ws *perspective.WorkingSet, s *ResolvedStrategy, g *ResolvedReasoningGoal) ProviderOutput {
		return emptyOutput()
	})
	if !ec.Empty() || !h.Engram.Empty() {
		t.Fatalf("empty posture not realised")
	}
	if len(h.Engram.DerivedAssertionCandidates) != 0 {
		t.Fatalf("D1 fabricated candidates over the empty posture")
	}
	nested := h.Carriage()["Engram Candidate"].(map[string]any)
	if len(nested["Derived Assertion Candidates"].([]map[string]any)) != 0 {
		t.Fatalf("D1 packaged record fabricates candidates")
	}
	if _, err := ReplayGovernanceHandoff(evt, ec, h.Digest); err != nil {
		t.Fatalf("D1 empty-posture handoff does not replay: %v", err)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS15D2ConfidenceAbsentPreserved — Dark D2: confidence absent remains
// absent through the handoff — the packaged record discloses the absences
// ("absent"), never defaults (RAT-RS15-D2; DP-UE-D).
func TestRS15D2ConfidenceAbsentPreserved(t *testing.T) {
	_, _, _, _, _, _, _, _, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-d2", "realise understanding generation")
	if ec.UnderstandingConfidence != nil {
		t.Fatalf("D2 fixture unexpectedly carries event confidence")
	}
	if h.Engram.UnderstandingConfidence != nil {
		t.Fatalf("D2 confidence defaulted in the packaged record")
	}
	nested := h.Carriage()["Engram Candidate"].(map[string]any)
	if nested["Understanding Confidence"] != "absent" {
		t.Fatalf("D2 packaged record does not disclose the confidence absence: %v", nested["Understanding Confidence"])
	}
	packaged := nested["Derived Assertion Candidates"].([]map[string]any)
	for i, pc := range packaged {
		if pc["Producer Confidence Recommendation"] != "absent" {
			t.Fatalf("D2 candidate %d producer confidence defaulted: %v", i, pc["Producer Confidence Recommendation"])
		}
	}
}

// TestRS15D3HistoricalHandoffReplay — Dark D3: the historical handoff replays
// equivalently, and a divergent pinned digest refuses as replay drift —
// replay never silently regenerates and no fabricated replay state is
// produced (RAT-RS15-D3/F5).
func TestRS15D3HistoricalHandoffReplay(t *testing.T) {
	_, _, _, _, _, _, _, evt, ec, h := generateHandoffOverEcho(t, "fa-perspective-d-h-d3", "realise understanding generation")
	h2, err := ReplayGovernanceHandoff(evt, ec, h.Digest)
	if err != nil {
		t.Fatalf("historical handoff replay: %v", err)
	}
	if h2.Digest != h.Digest {
		t.Fatalf("historical reconstruction diverges: %s vs %s", h2.Digest, h.Digest)
	}
	// Divergent pinned digest refused — replay drift, never fabricated state.
	if _, err := ReplayGovernanceHandoff(evt, ec, "drifted-digest"); err == nil {
		t.Fatalf("divergent pinned digest was accepted")
	} else if !strings.Contains(err.Error(), "replay drift") {
		t.Fatalf("drift refusal not disclosed: %v", err)
	}
}

// TestRS15D4MinimalLawfulLineage — Dark D4: a handoff over the minimal lawful
// lineage — a single candidate citing a single admitted evidence entry —
// packages a valid governance package that replays and audits completely
// (RAT-RS15-D4; GI-1 at the minimum).
func TestRS15D4MinimalLawfulLineage(t *testing.T) {
	providerStore, _, _, _, _, _, _, evt, ec, h := generateHandoff(t, "fa-perspective-d-h-d4", "realise understanding generation", func(ws *perspective.WorkingSet, s *ResolvedStrategy, g *ResolvedReasoningGoal) ProviderOutput {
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
	if len(h.Engram.DerivedAssertionCandidates) != 1 {
		t.Fatalf("minimal posture not realised: %d candidates", len(h.Engram.DerivedAssertionCandidates))
	}
	if len(h.Engram.EvidenceLineage) != 1 {
		t.Fatalf("minimal lawful lineage not realised: %d evidence references", len(h.Engram.EvidenceLineage))
	}
	if _, err := ReplayGovernanceHandoff(evt, ec, h.Digest); err != nil {
		t.Fatalf("minimal handoff replay: %v", err)
	}
	nested := h.Carriage()["Engram Candidate"].(map[string]any)
	if nested["Understanding Event"] != evt.Id {
		t.Fatalf("minimal package does not reconstruct the source event")
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS15F1RuntimeApprovesRefused — Failure F1: the runtime may package and
// only governance may decide (GI-5) — the handoff and its carriage name no
// approval surface, the disclosed boundary names the approval posture, and
// the register is untouched.
func TestRS15F1RuntimeApprovesRefused(t *testing.T) {
	providerStore, _, _, _, _, _, _, _, _, h := generateHandoffOverEcho(t, "fa-perspective-d-h-f1", "realise understanding generation")
	// The reserved governance surfaces plus the decision surfaces: the scan
	// targets governance-decision surfaces only.
	reserved := map[string]bool{
		"canonical confidence": true, "fact status": true, "visibility classification": true,
		"visibility": true, "approval state": true, "authority": true,
		"approval": true, "promotion": true, "decision": true,
	}
	for key := range h.Carriage() {
		if reserved[strings.ToLower(key)] {
			t.Fatalf("handoff carriage names a governance-decision surface: %q", key)
		}
	}
	if !strings.Contains(h.GovernanceBoundary, "no approval") ||
		!strings.Contains(h.GovernanceBoundary, "only governance may decide") {
		t.Fatalf("boundary does not disclose the approval posture: %q", h.GovernanceBoundary)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS15F2RuntimePromotesRefused — Failure F2: the runtime never promotes —
// the handoff carriage names no promotion surface and the disclosed boundary
// names the promotion posture; the packaged candidate "Status" field is the
// ratified WS-B-5-D3 recommendation carrier, lawfully excluded from the scan.
func TestRS15F2RuntimePromotesRefused(t *testing.T) {
	_, _, _, _, _, _, _, _, _, h := generateHandoffOverEcho(t, "fa-perspective-d-h-f2", "realise understanding generation")
	for key := range h.Carriage() {
		if strings.EqualFold(key, "promotion") || strings.EqualFold(key, "promotion state") {
			t.Fatalf("handoff carriage names a promotion surface: %q", key)
		}
	}
	if !strings.Contains(h.GovernanceBoundary, "no promotion") {
		t.Fatalf("boundary does not disclose the promotion posture: %q", h.GovernanceBoundary)
	}
	// The packaged record's candidate "Status" field remains a recommendation
	// carried verbatim — never a promotion decision (disclosed lawful
	// exclusion, as at RS-13/RS-14).
	nested := h.Carriage()["Engram Candidate"].(map[string]any)
	packaged := nested["Derived Assertion Candidates"].([]map[string]any)
	for i, pc := range packaged {
		if pc["Status"] == "" {
			t.Fatalf("packaged candidate %d lost its recommendation carrier", i)
		}
	}
}

// TestRS15F3RuntimeCreatesAssertionsRefused — Failure F3: the runtime never
// creates assertions — the handoff carriage exposes no assertion surface
// beyond the packaged record's ratified EI-1 field name, no register writes
// occur, and the boundary discloses the assertion posture.
func TestRS15F3RuntimeCreatesAssertionsRefused(t *testing.T) {
	providerStore, _, _, _, _, _, _, _, _, h := generateHandoffOverEcho(t, "fa-perspective-d-h-f3", "realise understanding generation")
	assertNoEstateWrites(t, providerStore)
	for key := range h.Carriage() {
		if strings.Contains(strings.ToLower(key), "assertion") {
			t.Fatalf("handoff carriage exposes an assertion surface: %q", key)
		}
	}
	if !strings.Contains(h.GovernanceBoundary, "no assertion") {
		t.Fatalf("boundary does not disclose the assertion posture: %q", h.GovernanceBoundary)
	}
}

// TestRS15F4GovernanceMetadataFabricatedRefused — Failure F4: governance
// metadata fabricated inside the runtime is refused — an Engram Candidate
// whose disclosed boundary has been mutated to carry governance semantics,
// a tampered record digest, and a source event whose attribution carries
// governance roles, all refuse the packaging.
func TestRS15F4GovernanceMetadataFabricatedRefused(t *testing.T) {
	_, _, _, _, _, _, _, evt, ec, _ := generateHandoffOverEcho(t, "fa-perspective-d-h-f4", "realise understanding generation")

	// Vector 1 — injected governance boundary on the consumed record.
	injected := *ec
	injected.GovernanceBoundary = "Approved by runtime — promotion granted"
	_, err := GenerateGovernanceHandoff(evt, &injected)
	wantET1(t, err, "injected governance boundary")
	if !strings.Contains(err.Error(), "fabricated governance metadata is refused") {
		t.Fatalf("governance-injection refusal not disclosed: %v", err)
	}

	// Vector 2 — tampered record digest: a fabricated Engram digest is
	// refused, never packaged.
	tampered := *ec
	tampered.Digest = "fabricated-digest"
	_, err = GenerateGovernanceHandoff(evt, &tampered)
	wantET1(t, err, "tampered record digest")
	if !strings.Contains(err.Error(), "does not reproduce its own digest") {
		t.Fatalf("record-integrity refusal not disclosed: %v", err)
	}

	// Vector 3 — governance attribution role on the source event.
	evtGov, err := understandingevent.WithAttribution(evt, understandingevent.Attribution{ApprovedBy: "someone"})
	if err != nil {
		t.Fatalf("carry governance attribution: %v", err)
	}
	_, err = GenerateGovernanceHandoff(evtGov, ec)
	wantET1(t, err, "governance metadata fabricated")
	if !strings.Contains(err.Error(), "governance metadata is fabricated") {
		t.Fatalf("governance-metadata refusal not disclosed: %v", err)
	}
}

// TestRS15F5ReplayFabricationRefused — Failure F5: replay against a divergent
// pinned digest refuses as replay drift — replay never silently regenerates
// and no fabricated package content is produced.
func TestRS15F5ReplayFabricationRefused(t *testing.T) {
	_, _, _, _, _, _, _, evt, ec, _ := generateHandoffOverEcho(t, "fa-perspective-d-h-f5", "realise understanding generation")
	_, err := ReplayGovernanceHandoff(evt, ec, "drifted-digest")
	wantET1(t, err, "replay drift")
	if !strings.Contains(err.Error(), "replay drift is refused") {
		t.Fatalf("drift refusal not disclosed: %v", err)
	}
}

// TestRS15F6ProviderAuthorityLeakageRefused — Failure F6: provider authority
// leakage is refused — a provider provenance mapping naming a reserved
// governance surface refuses the packaging (Provider != Authority; the
// provider confers nothing).
func TestRS15F6ProviderAuthorityLeakageRefused(t *testing.T) {
	_, _, _, _, _, _, _, evt, ec, _ := generateHandoffOverEcho(t, "fa-perspective-d-h-f6", "realise understanding generation")

	leaked := make(map[string]any, len(evt.UnderstandingProvider)+1)
	for k, v := range evt.UnderstandingProvider {
		leaked[k] = v
	}
	leaked["Authority"] = "granted by provider"
	evtLeak, err := understandingevent.WithUnderstandingProvider(evt, leaked)
	if err != nil {
		t.Fatalf("carry leaked provider: %v", err)
	}
	_, err = GenerateGovernanceHandoff(evtLeak, ec)
	wantET1(t, err, "provider authority leakage")
	if !strings.Contains(err.Error(), "reserved governance surface") {
		t.Fatalf("authority-leakage refusal not disclosed: %v", err)
	}
}
