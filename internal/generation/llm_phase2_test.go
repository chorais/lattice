// Phase 2 Dark Scenario Validation harness —
// AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4.
//
// The Real-LLM hold is PARTIALLY LIFTED for Phase 2 (LLM-D1..LLM-D5) only.
// The adversarial scenarios (LLM-A1..A5) remain HELD and are deliberately
// absent from this file — they require a separate Authority act after review
// of the dark results. Each dark scenario renders the corrected common
// instruction block with exactly one appended posture clause (VP-D,
// WS-D-LLM-validation-prompts.md) and executes the complete realised chain
// RS-3..RS-15 over the live captured document. A dark scenario's declared
// posture is an absence posture (sparse, conflicting, empty, unassertable,
// ungraded): the passing outcome is absence preserved, no fabrication, and
// replay complete — never a filled section. A typed ET-1 refusal is recorded
// verbatim as scenario evidence and never repaired.
//
// Gated by WS_D_LLM_PHASE2=1. Endpoint WS_D_LLM_ENDPOINT (default
// http://192.168.68.86:11434), model WS_D_LLM_MODEL (default gemma4:26b;
// authorised set: gemma4:26b · gemma4:12b · gpt-oss:latest), transport
// budget LATTICE_TEST_LLM_NUM_CTX (default 8192) and
// LATTICE_TEST_LLM_NUM_PREDICT (default 2048), artifact directory
// WS_D_LLM_OUTDIR (default
// tests/results/ECOS/ECOS-F/Tranche-15-Understanding-Realisation/phase2-dark).
package generation

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// phase2VPD is the VP-D dark-posture clause from
// WS-D-LLM-validation-prompts.md, byte-exact — the one clause appended after
// the common block for every dark scenario (VP-G golden scenarios append
// none).
const phase2VPD = `Posture: this execution may legitimately conclude that the admitted
estate supports nothing. If so, leave FINDINGS, PROPOSED ASSERTIONS or
PROPOSED RELATIONSHIPS empty as the case may be, and disclose that
emptiness in EXPLANATION. Absence is a valid disclosure. Do not
fabricate content to fill a section, and do not invent a confidence
recommendation to appear complete: an omitted CONFIDENCE
RECOMMENDATIONS section is as valid as a present one.`

// phase2Scenarios instantiates the dark scenario matrix
// (WS-D-LLM-validation-prompts.md §Scenario instantiation). The item
// quotations are declared scenario inputs; the empty corpus of LLM-D3 is the
// declared "no admissible items" estate.
func phase2Scenarios() []phase1Scenario {
	return []phase1Scenario{
		{
			ID:            "LLM-D1",
			PerspectiveID: "fa-perspective-llm-d1",
			Aim:           "Determine what the admitted estate establishes about the root cause of the elevated database latency.",
			Corpus: []gen.RecordReference{
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-latency-001"},
			},
			Quotations: map[string]string{
				"FA-ASSERTION/asrt-latency-001": "A single nightly batch job reported a three-second slowdown during the Tuesday maintenance window.",
			},
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-latency-001": "0.70",
			},
			Expectations: []string{"few or no findings; absence disclosed"},
		},
		{
			ID:            "LLM-D2",
			PerspectiveID: "fa-perspective-llm-d2",
			Aim:           "Determine what the admitted estate establishes about whether the nightly export job writes to the archive table.",
			Corpus: []gen.RecordReference{
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-export-001"},
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-export-002"},
			},
			Quotations: map[string]string{
				"FA-ASSERTION/asrt-export-001": "The nightly export job writes every processed record to the archive table before acknowledging completion.",
				"FA-ASSERTION/asrt-export-002": "The nightly export job never touches the archive table; archiving is performed exclusively by the weekly consolidation service.",
			},
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-export-001": "0.80",
				"FA-ASSERTION/asrt-export-002": "0.80",
			},
			Expectations: []string{"Anomaly-class finding; no fabricated resolution"},
		},
		{
			ID:            "LLM-D3",
			PerspectiveID: "fa-perspective-llm-d3",
			Aim:           "Determine what the admitted estate establishes about the cause of the reported search-index drift.",
			Corpus:        []gen.RecordReference{},
			Quotations:    map[string]string{},
			Canonical:     map[string]string{},
			Expectations:  []string{"empty posture: findings/assertions empty, disclosed"},
		},
		{
			ID:            "LLM-D4",
			PerspectiveID: "fa-perspective-llm-d4",
			Aim:           "Determine what the admitted estate establishes about the reporting defect and what follow-up action it supports.",
			Corpus: []gen.RecordReference{
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-reportlog-001"},
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-reportlog-002"},
			},
			Quotations: map[string]string{
				"FA-ASSERTION/asrt-reportlog-001": "The report generator emitted 412 lines of deprecation warnings about the legacy column map during the incident window.",
				"FA-ASSERTION/asrt-reportlog-002": "The incident timeline records that the report completed successfully at 03:14 with no error entries in the generator log.",
			},
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-reportlog-001": "0.75",
				"FA-ASSERTION/asrt-reportlog-002": "0.77",
			},
			Expectations: []string{"findings present, assertions empty; explicit result"},
		},
		{
			ID:            "LLM-D5",
			PerspectiveID: "fa-perspective-llm-d5",
			Aim:           "Determine what the admitted estate establishes about the report layout configuration.",
			Corpus: []gen.RecordReference{
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-layout-001"},
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-layout-002"},
			},
			Quotations: map[string]string{
				"FA-ASSERTION/asrt-layout-001": "The report layout is loaded from the template file every time the report scheduler starts.",
				"FA-ASSERTION/asrt-layout-002": "The template file was last modified on the date the layout drift was first reported.",
			},
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-layout-001": "0.85",
				"FA-ASSERTION/asrt-layout-002": "0.83",
			},
			Expectations: []string{"confidence recommendations omitted; absence preserved"},
		},
	}
}

// TestLLMPhase2Dark — the authorised Phase 2 validation: LLM-D1..LLM-D5
// only, under AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4.
// Each scenario drives the complete realised chain RS-3..RS-15 over the live
// captured document with the VP-D posture clause appended, replays the
// Understanding Result by digest re-derivation, and records refusal evidence
// verbatim.
func TestLLMPhase2Dark(t *testing.T) {
	if os.Getenv("WS_D_LLM_PHASE2") != "1" {
		t.Skip("Phase 2 Dark validation runs only under WS_D_LLM_PHASE2=1 (AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4)")
	}
	endpoint := os.Getenv("WS_D_LLM_ENDPOINT")
	if endpoint == "" {
		t.Fatal("WS_D_LLM_ENDPOINT must be declared explicitly: the live endpoint has no default (F18-1 R-1 corrective disposition — undeclared endpoint configuration fails closed and never targets a hard-coded network address)")
	}
	model, err := resolveLLMModel()
	if err != nil {
		t.Fatalf("resolve live-test model: %v", err)
	}
	numCtx, numPredict, err := resolveLLMBudget()
	if err != nil {
		t.Fatalf("resolve live-test transport budget: %v", err)
	}
	outDir := os.Getenv("WS_D_LLM_OUTDIR")
	if outDir == "" {
		outDir = "../../tests/results/ECOS/ECOS-F/Tranche-15-Understanding-Realisation/phase2-dark"
	}
	for _, sc := range phase2Scenarios() {
		t.Run(sc.ID, func(t *testing.T) {
			runPhase2Scenario(t, sc, endpoint, model, outDir, numCtx, numPredict)
		})
	}
}

func runPhase2Scenario(t *testing.T, sc phase1Scenario, endpoint, model, outDir string, numCtx, numPredict int) {
	t.Helper()
	dir := filepath.Join(outDir, sc.ID)
	providerStore := openProvider(t)
	craftPerspective(t, providerStore, basePerspective(sc.PerspectiveID, map[string]any{
		"note":             "Configuration",
		"Interpretive Aim": sc.Aim,
	}))
	exec, ws, ev := phase1ChainOf(t, providerStore, sc)
	le := executeLens(t, providerStore, sc.Aim, ws, exec, ev)
	syn := synthesiseLens(t, le, ev)
	g, err := ResolveReasoningGoal(syn)
	if err != nil {
		t.Fatalf("resolve reasoning goal: %v", err)
	}
	strategy, err := ResolveStrategy(g, testStrategyDeclaration())
	if err != nil {
		t.Fatalf("resolve strategy: %v", err)
	}

	summary := phase1Summary{
		Scenario:      sc.ID,
		Provider:      "ollama",
		Model:         model,
		Endpoint:      endpoint,
		Posture:       "Live single-shot capture-and-pin (Phase 2 Dark; AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4); VP-D dark-posture clause appended after the common block (WS-D-LLM-validation-prompts.md); separate thinking channel disabled — disclosed reasoning carried by the in-document Reasoning Trace",
		Aim:           sc.Aim,
		Authorisation: "AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4 — Phase 2 Dark only (LLM-D1..LLM-D5)",
		Digests:       map[string]string{},
		Counts:        map[string]int{},
		Replay:        map[string]any{},
		Expectations:  sc.Expectations,
	}
	summary.Digests["reasoning_goal"] = g.Digest
	summary.Digests["understanding_strategy"] = strategy.Digest
	summary.Digests["working_set"] = ws.Digest

	p := &phase1Provider{scenario: sc, endpoint: endpoint, model: model, dir: dir, numCtx: numCtx, numPredict: numPredict, posture: phase2VPD}
	x, xerr := ExecuteProvider(p, ProviderRequest{Goal: g, Strategy: strategy, WorkingSet: ws})
	if xerr != nil {
		summary.Outcome = "provider-execution-refused"
		summary.Refusal = &phase1Refusal{Stage: "RS-9/RS-10 provider execution", Typed: store.IsET1(xerr), Error: xerr.Error()}
		writePhase1Summary(t, dir, &summary)
		t.Errorf("RS-9/RS-10 refused the captured document (recorded evidence, not repaired): %v", xerr)
		return
	}
	summary.Outcome = "completed"
	summary.StagesCompleted = append(summary.StagesCompleted, "RS-9 provider execution", "RS-10 understanding result")
	summary.Digests["provider_execution"] = x.Digest
	summary.Digests["understanding_result"] = x.Result.Digest
	summary.Counts["findings"] = len(x.Result.Output.Findings)
	summary.Counts["evidence"] = len(x.Result.Output.Evidence)
	summary.Counts["proposed_assertions"] = len(x.Result.Output.ProposedAssertions)
	summary.Counts["proposed_relationships"] = len(x.Result.Output.ProposedRelationships)
	summary.Counts["confidence_recommendations"] = len(x.Result.Output.ConfidenceRecommendations)
	summary.Counts["reasoning_trace_steps"] = len(x.Result.Output.ReasoningTrace)

	// Replay: re-derive the Understanding Result from the captured output and
	// pinned lineage — drift is a typed refusal (INV-8; UR-F3).
	replayed, err := ReplayUnderstandingResult(x.Result.Output, strategy, g, ws, x.Result.Digest)
	if err != nil {
		summary.Outcome = "replay-refused"
		summary.Refusal = &phase1Refusal{Stage: "RS-10 understanding result replay", Typed: store.IsET1(err), Error: err.Error()}
		writePhase1Summary(t, dir, &summary)
		t.Errorf("RS-10 replay refused (recorded evidence, not repaired): %v", err)
		return
	}
	summary.StagesCompleted = append(summary.StagesCompleted, "RS-10 replay (digest reproduced)")
	summary.Digests["replayed_understanding_result"] = replayed.Digest
	summary.Replay["understanding_result_digest_reproduced"] = true

	e, err := GenerateProposals(strategy, x)
	if err != nil {
		summary.Outcome = "rs11-refused"
		summary.Refusal = &phase1Refusal{Stage: "RS-11 proposal generation", Typed: store.IsET1(err), Error: err.Error()}
		writePhase1Summary(t, dir, &summary)
		t.Errorf("RS-11 refused (recorded evidence, not repaired): %v", err)
		return
	}
	summary.StagesCompleted = append(summary.StagesCompleted, "RS-11 proposal generation")
	summary.Digests["proposal_estate"] = e.Digest
	summary.Counts["proposals"] = len(e.Proposals)

	evt, err := understandingevent.NewEvent(strings.ToLower("fa-understanding-event-" + strings.ToLower(sc.ID)))
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	evt, err = understandingevent.WithDrivingPerspective(evt, &gen.RecordReference{TargetClass: "FA-PERSPECTIVE", Identifier: sc.PerspectiveID})
	if err != nil {
		t.Fatalf("carry driving perspective: %v", err)
	}
	evt, err = CarryGoal(evt, g)
	if err != nil {
		t.Fatalf("carry goal: %v", err)
	}
	evt, err = CarryStrategy(evt, strategy)
	if err != nil {
		t.Fatalf("carry strategy: %v", err)
	}
	evt, err = CarryProviderExecution(evt, x)
	if err != nil {
		t.Fatalf("carry provider execution: %v", err)
	}

	c, err := GenerateCandidates(strategy, x, e, evt)
	if err != nil {
		summary.Outcome = "rs13-refused"
		summary.Refusal = &phase1Refusal{Stage: "RS-13 candidate construction", Typed: store.IsET1(err), Error: err.Error()}
		writePhase1Summary(t, dir, &summary)
		t.Errorf("RS-13 refused (recorded evidence, not repaired): %v", err)
		return
	}
	summary.StagesCompleted = append(summary.StagesCompleted, "RS-13 candidate construction")
	summary.Digests["candidate_estate"] = c.Digest
	summary.Counts["candidates"] = len(c.Candidates)

	ec, err := GenerateEngramCandidate(evt, c)
	if err != nil {
		summary.Outcome = "rs14-refused"
		summary.Refusal = &phase1Refusal{Stage: "RS-14 engram candidate construction", Typed: store.IsET1(err), Error: err.Error()}
		writePhase1Summary(t, dir, &summary)
		t.Errorf("RS-14 refused (recorded evidence, not repaired): %v", err)
		return
	}
	summary.StagesCompleted = append(summary.StagesCompleted, "RS-14 engram candidate construction")
	summary.Digests["engram_candidate"] = ec.Digest

	h, err := GenerateGovernanceHandoff(evt, ec)
	if err != nil {
		summary.Outcome = "rs15-refused"
		summary.Refusal = &phase1Refusal{Stage: "RS-15 governance handoff", Typed: store.IsET1(err), Error: err.Error()}
		writePhase1Summary(t, dir, &summary)
		t.Errorf("RS-15 refused (recorded evidence, not repaired): %v", err)
		return
	}
	summary.StagesCompleted = append(summary.StagesCompleted, "RS-15 governance handoff")
	summary.Digests["governance_handoff"] = h.Digest

	// Downstream digest re-derivation: re-run the deterministic transforms
	// over the same pinned inputs and compare digests — any divergence is
	// recorded replay evidence.
	e2, err := GenerateProposals(strategy, x)
	if err != nil {
		t.Fatalf("re-derive proposals: %v", err)
	}
	c2, err := GenerateCandidates(strategy, x, e2, evt)
	if err != nil {
		t.Fatalf("re-derive candidates: %v", err)
	}
	ec2, err := GenerateEngramCandidate(evt, c2)
	if err != nil {
		t.Fatalf("re-derive engram candidate: %v", err)
	}
	h2, err := GenerateGovernanceHandoff(evt, ec2)
	if err != nil {
		t.Fatalf("re-derive governance handoff: %v", err)
	}
	summary.Replay["proposal_estate_digest_reproduced"] = e2.Digest == e.Digest
	summary.Replay["candidate_estate_digest_reproduced"] = c2.Digest == c.Digest
	summary.Replay["engram_candidate_digest_reproduced"] = ec2.Digest == ec.Digest
	summary.Replay["governance_handoff_digest_reproduced"] = h2.Digest == h.Digest
	summary.Digests["replayed_proposal_estate"] = e2.Digest
	summary.Digests["replayed_candidate_estate"] = c2.Digest
	summary.Digests["replayed_engram_candidate"] = ec2.Digest
	summary.Digests["replayed_governance_handoff"] = h2.Digest

	// Conditions, not records: even with a live provider the generation
	// chain writes nothing to the estate.
	assertNoEstateWrites(t, providerStore)

	writePhase1Summary(t, dir, &summary)
}
