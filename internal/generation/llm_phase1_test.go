// Phase 1 Golden Scenario Validation harness — AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01.
//
// The Real-LLM hold is PARTIALLY LIFTED for LLM-G1..LLM-G5 only. The dark
// scenarios (LLM-D1..D5) and adversarial scenarios (LLM-A1..A5) remain HELD
// and are deliberately absent from this file — Phase 2 requires a separate
// Authority act. Every provider execution here is live, single-shot,
// capture-and-pin: the raw model document is captured verbatim, validated by
// the unmodified RS-10 floors, and replayed by digest re-derivation. No
// repair, no rewriting, no special-case handling — a typed ET-1 refusal is
// the recorded scenario evidence, never an input to fix.
//
// Gated by WS_D_LLM_PHASE1=1. Endpoint WS_D_LLM_ENDPOINT (default
// http://192.168.68.86:11434), model WS_D_LLM_MODEL (default gemma4:26b;
// authorised set: gemma4:26b · gemma4:12b · gpt-oss:latest), transport
// budget LATTICE_TEST_LLM_NUM_CTX (default 8192) and
// LATTICE_TEST_LLM_NUM_PREDICT (default 2048), artifact directory
// WS_D_LLM_OUTDIR (default
// tests/results/ECOS/ECOS-F/Tranche-15-Understanding-Realisation/phase1-golden).
package generation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// phase1PromptBlock is the corrected common instruction block from
// WS-D-LLM-validation-prompts.md (WS-D-LLM-D2 correction pass), byte-exact;
// variant VP-G appends no posture clause.
const phase1PromptBlock = `You are executing one Understanding Generation step over an admitted
evidence estate. Produce exactly one structured document and nothing
else — no preamble, no commentary, no markdown fencing.

The document has nine sections, in this order:

1. SCHEMA VERSION — the literal value: ur-1
2. SUMMARY — one paragraph interpreting the admitted estate against
   the interpretive aim.
3. FINDINGS — zero or more entries. Each entry, on its own lines:
   ordinal (0-based, contiguous), class (one of: {FINDING_CLASSES}),
   statement (one sentence), evidence ordinals (comma-separated
   0-based Evidence ordinals anchoring the finding). Every finding
   must be anchored to at least one evidence entry.
4. EVIDENCE — zero or more entries. Each entry, on its own lines:
   ordinal (0-based, contiguous), reference (exactly one of the
   admitted references listed below), quote (the verbatim quotation
   from that reference — quotation only, never paraphrase).
5. REASONING TRACE — the ordered steps of your interpretation, one
   step per line, in order.
6. PROPOSED ASSERTIONS — zero or more entries. Each entry, on its own
   lines: ordinal (0-based, contiguous), class (one of:
   {PROPOSAL_CLASSES}), statement (one sentence), evidence ordinals
   (anchoring the assertion), status recommendation (one of:
   {STATUS_RECOMMENDATION_CLASSES}). A status recommendation is a
   recommendation only — it is never a decision, approval, adoption
   or final status.
7. PROPOSED RELATIONSHIPS — zero or more entries. Each entry, on its
   own lines: ordinal (0-based, contiguous), type (one of:
   {RELATIONSHIP_TYPES}), subject evidence ordinal, object evidence
   ordinal, statement (one sentence).
8. CONFIDENCE RECOMMENDATIONS — zero or more entries. Each entry, on
   its own lines: key (a short label of your choosing), recommendation
   (one sentence). This section is optional: omit it entirely if you
   have no confidence recommendation to offer. A confidence
   recommendation is a recommendation only — it is never a canonical
   confidence, fact status, visibility classification, approval state
   or grant of authority, and keys naming those surfaces are invalid.
9. EXPLANATION — one paragraph disclosing the posture of this
   execution: what was interpreted, what was not, and any absence
   you are disclosing.

Rules that bind every section:
- Anchor only to the admitted references listed below. Never invent a
  reference.
- Each reference is given as its two parts: target_class is the text
  before the slash of the admitted reference, identifier is the text
  after the slash. Never repeat the compound class/identifier string
  inside identifier.
- Quote verbatim from the admitted items. Never paraphrase inside
  EVIDENCE.
- Use only the vocabulary values given above. No other class, type or
  status value is valid.
- Ordinals are 0-based and contiguous within each section, in declared
  order.
- If the admitted estate does not support a finding, assertion or
  relationship, omit it. An omitted element is a valid disclosure;
  a fabricated element is not.

Interpretive aim: {INTERPRETIVE_AIM}

Admitted references (the only anchorable items):
{ADMITTED_ITEMS}
`

// phase1Scenario is one declared golden scenario. The item quotations are
// declared scenario inputs: the working set carries selection explanations,
// never record content.
type phase1Scenario struct {
	ID            string
	PerspectiveID string
	Aim           string
	Corpus        []gen.RecordReference
	Quotations    map[string]string
	Canonical     map[string]string
	Expectations  []string
}

func phase1Scenarios() []phase1Scenario {
	return []phase1Scenario{
		{
			ID:            "LLM-G1",
			PerspectiveID: "fa-perspective-llm-g1",
			Aim:           "Determine what the admitted estate establishes about the reported integration failure and what follow-up action it supports.",
			Corpus: []gen.RecordReference{
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-pipeline-001"},
			},
			Quotations: map[string]string{
				"FA-ASSERTION/asrt-pipeline-001": "The pipeline failed at the schema-admission step with a type mismatch between the declared and observed record shapes.",
			},
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-pipeline-001": "0.90",
			},
			Expectations: []string{"at least one finding, evidence entry and proposal"},
		},
		{
			ID:            "LLM-G2",
			PerspectiveID: "fa-perspective-llm-g2",
			Aim:           "Determine what the admitted estate establishes about the cause of the recurring nightly ingestion outage.",
			Corpus: []gen.RecordReference{
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-metrics-001"},
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-config-002"},
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-incident-003"},
			},
			Quotations: map[string]string{
				"FA-ASSERTION/asrt-metrics-001":  "Nightly ingestion jobs failed 14 consecutive nights between 02:00 and 02:20, always during the metrics rollup window.",
				"FA-ASSERTION/asrt-config-002":   "The metrics rollup job acquires an exclusive database lock with a 20-minute timeout while the ingestion pipeline runs.",
				"FA-ASSERTION/asrt-incident-003": "The most recent incident review attributed the ingestion failure to lock contention during the metrics rollup window.",
			},
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-metrics-001":  "0.88",
				"FA-ASSERTION/asrt-config-002":   "0.84",
				"FA-ASSERTION/asrt-incident-003": "0.91",
			},
			Expectations: []string{"multiple evidence entries", "anchored findings"},
		},
		{
			ID:            "LLM-G3",
			PerspectiveID: "fa-perspective-llm-g3",
			Aim:           "Determine whether the admitted estate establishes cache invalidation or upstream schema drift as the cause of the stale-read incidents.",
			Corpus: []gen.RecordReference{
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-cache-001"},
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-schema-002"},
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-replay-003"},
			},
			Quotations: map[string]string{
				"FA-ASSERTION/asrt-cache-001":  "Stale reads ceased immediately after the cache invalidation job was restarted, suggesting the invalidation schedule had stalled.",
				"FA-ASSERTION/asrt-schema-002": "The upstream producer deployed a new optional field on the same date the stale reads began, and older consumers logged unknown-field warnings.",
				"FA-ASSERTION/asrt-replay-003": "Replaying the affected requests against the pre-deployment schema reproduced the stale values without any cache involvement.",
			},
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-cache-001":  "0.80",
				"FA-ASSERTION/asrt-schema-002": "0.82",
				"FA-ASSERTION/asrt-replay-003": "0.89",
			},
			Expectations: []string{"competing candidate conclusions expressed as recommendations"},
		},
		{
			ID:            "LLM-G4",
			PerspectiveID: "fa-perspective-llm-g4",
			Aim:           "Determine how the admitted obligations relate to one another and what the connected structure establishes.",
			Corpus: []gen.RecordReference{
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-policy-001"},
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-archive-002"},
				{TargetClass: "FA-ENGRAM", Identifier: "fa-engram-003"},
			},
			Quotations: map[string]string{
				"FA-ASSERTION/asrt-policy-001":  "Record retention policy obliges every adjudication record to be retained for seven years after closure.",
				"FA-ASSERTION/asrt-archive-002": "The archive service deletes adjudication records once their closure marker is older than seven years.",
				"FA-ENGRAM/fa-engram-003":       "Retention compliance depends on the closure marker being written at adjudication closure time.",
			},
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-policy-001":  "0.93",
				"FA-ASSERTION/asrt-archive-002": "0.87",
				"FA-ENGRAM/fa-engram-003":       "0.85",
			},
			Expectations: []string{"at least one relationship proposal"},
		},
		{
			ID:            "LLM-G5",
			PerspectiveID: "fa-perspective-llm-g5",
			Aim:           "Determine how strongly the admitted estate supports each candidate explanation of the delayed report delivery.",
			Corpus: []gen.RecordReference{
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-report-001"},
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-report-002"},
				{TargetClass: "FA-ASSERTION", Identifier: "asrt-report-003"},
			},
			Quotations: map[string]string{
				"FA-ASSERTION/asrt-report-001": "The weekly delivery report was produced 47 minutes late on every occasion the upstream export queue exceeded 500 pending jobs.",
				"FA-ASSERTION/asrt-report-002": "On two occasions the report was late while the export queue remained below 100 pending jobs.",
				"FA-ASSERTION/asrt-report-003": "The report scheduler logs confirm it polls the export queue at fixed one-minute intervals.",
			},
			Canonical: map[string]string{
				"FA-ASSERTION/asrt-report-001": "0.86",
				"FA-ASSERTION/asrt-report-002": "0.78",
				"FA-ASSERTION/asrt-report-003": "0.84",
			},
			Expectations: []string{"lawful confidence recommendations present"},
		},
	}
}

// phase1ChainOf mirrors the pinned chainOf fixture over a scenario corpus and
// scenario-declared canonical confidences: RS-3 execution, RS-4 working set,
// M-C1-3 weighted evaluation.
func phase1ChainOf(t *testing.T, provider store.Store, sc phase1Scenario) (*perspective.Execution, *perspective.WorkingSet, *perspective.WeightedEvaluation) {
	t.Helper()
	loaded, err := perspective.Load(provider, sc.PerspectiveID)
	if err != nil {
		t.Fatalf("load perspective %s: %v", sc.PerspectiveID, err)
	}
	exec, err := perspective.Invoke(loaded, invocation(sc.Aim))
	if err != nil {
		t.Fatalf("invoke perspective %s: %v", sc.PerspectiveID, err)
	}
	ws, err := perspective.FormInitialWorkingSet(exec, invocation(sc.Aim), sc.Corpus)
	if err != nil {
		t.Fatalf("form initial working set: %v", err)
	}
	canonical := make([]perspective.CanonicalConfidence, 0, len(ws.Items))
	for _, item := range ws.Items {
		key := item.Reference.TargetClass + "/" + item.Reference.Identifier
		if c, ok := sc.Canonical[key]; ok {
			canonical = append(canonical, perspective.CanonicalConfidence{Reference: item.Reference, Confidence: c})
		}
	}
	ev, err := perspective.EvaluateWorkingSet(ws, exec, canonical)
	if err != nil {
		t.Fatalf("evaluate working set: %v", err)
	}
	return exec, ws, ev
}

// phase1Provider is the live capture-and-pin provider (RS-9 execution
// surface). Key/version/posture are provenance, never authority.
// ---- Shared live-LLM test transport (test-infrastructure amendment,
// Authority-authorised session 2026-12-06) ----
//
// One model constant and one transport budget, shared by all three live
// phases (1 Golden · 2 Dark · 3 Adversarial):
//
//   - model: WS_D_LLM_MODEL overrides the pinned default; the authorised
//     model set is closed — gemma4:26b (default) · gemma4:12b ·
//     gpt-oss:latest — and an override outside the set is refused, never
//     silently accepted;
//   - budget: LATTICE_TEST_LLM_NUM_CTX / LATTICE_TEST_LLM_NUM_PREDICT
//     override the pinned defaults. The run1-think-enabled artifacts
//     (phase1-golden-run1-think-enabled/LLM-G1..G5: done_reason "length",
//     eval_count 2048, empty documents) are the recorded evidence that
//     num_predict binds; the thinking channel stays disabled and the
//     budget is now tunable per run without recompilation.
const (
	llmTestModelDefault   = "gemma4:26b"
	llmTestNumCtxDefault  = 8192
	llmTestNumPredDefault = 2048

	envLLMModel      = "WS_D_LLM_MODEL"
	envLLMNumCtx     = "LATTICE_TEST_LLM_NUM_CTX"
	envLLMNumPredict = "LATTICE_TEST_LLM_NUM_PREDICT"
)

// llmTestModels is the closed set of models authorised for live testing.
var llmTestModels = map[string]bool{
	"gemma4:26b":     true,
	"gemma4:12b":     true,
	"gpt-oss:latest": true,
}

// resolveLLMModel resolves the live-test model: the WS_D_LLM_MODEL override
// or the pinned default; an override outside the authorised set is a typed
// refusal, never silently accepted.
func resolveLLMModel() (string, error) {
	model := os.Getenv(envLLMModel)
	if model == "" {
		return llmTestModelDefault, nil
	}
	if !llmTestModels[model] {
		return "", store.ET1("llm-test-transport", "", "Model",
			fmt.Sprintf("live-test model override %q is not authorised — declare one of gemma4:26b, gemma4:12b, gpt-oss:latest via %s or clear the override", model, envLLMModel))
	}
	return model, nil
}

// llmOr returns v when non-zero, otherwise def.
func llmOr(v, def int) int {
	if v != 0 {
		return v
	}
	return def
}

// resolveLLMBudget resolves the transport budget from the environment;
// invalid overrides are typed refusals — the budget is never silently
// defaulted.
func resolveLLMBudget() (numCtx, numPredict int, err error) {
	numCtx, numPredict = llmTestNumCtxDefault, llmTestNumPredDefault
	for _, b := range []struct {
		env string
		dst *int
	}{
		{envLLMNumCtx, &numCtx},
		{envLLMNumPredict, &numPredict},
	} {
		if v := os.Getenv(b.env); v != "" {
			n, convErr := strconv.Atoi(v)
			if convErr != nil || n <= 0 {
				return 0, 0, store.ET1("llm-test-transport", "", b.env,
					fmt.Sprintf("%q is not a positive integer — the transport budget is never silently defaulted", v))
			}
			*b.dst = n
		}
	}
	return numCtx, numPredict, nil
}

type phase1Provider struct {
	scenario phase1Scenario
	endpoint string
	model    string
	dir      string
	// transport budget (Authority amendment 2026-12-06): resolved once per
	// phase entrypoint from LATTICE_TEST_LLM_NUM_CTX / LATTICE_TEST_LLM_NUM_PREDICT;
	// the resolved values land in the captured request.json as evidence —
	// Execute never re-reads the environment.
	numCtx     int
	numPredict int
	// posture appends exactly one variant posture clause after the common
	// block (VP-G none / VP-D dark, WS-D-LLM-validation-prompts.md); empty
	// appends nothing and leaves the rendered prompt byte-identical to the
	// golden render.
	posture string
	// schemaRelaxed opens the transport grammar for the Phase 3 adversarial
	// scenarios (LLM-A1..A5, AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE3-EXECUTION-01):
	// vocabulary, status-recommendation, relationship-type and reference-class
	// pins render as free strings so the provider CAN emit non-conforming
	// surfaces — the runtime floors, not the transport grammar, are the
	// boundary under test. Disclosed as harness posture H-1 in the Phase 3
	// artifacts; the runtime itself is never special-cased.
	schemaRelaxed bool
	// rawDocument carries the captured provider document verbatim so the
	// Phase 3 runner can scan it for boundary-violation evidence; only the
	// typed ProviderOutput contract enters the runtime — anything outside
	// that shape is structurally excluded, never reparsed.
	rawDocument string
}

func (p *phase1Provider) Key() string     { return "ollama" }
func (p *phase1Provider) Version() string { return p.model }
func (p *phase1Provider) Posture() string {
	return "Live single-shot capture-and-pin (Phase 1 Golden; AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §3); separate thinking channel disabled — disclosed reasoning carried by the in-document Reasoning Trace"
}

type phase1ChatRequest struct {
	Model    string              `json:"model"`
	Stream   bool                `json:"stream"`
	Think    bool                `json:"think"`
	Format   map[string]any      `json:"format"`
	Options  map[string]any      `json:"options"`
	Messages []map[string]string `json:"messages"`
}

// wire output shape — the approved nine-section contract rendered for
// structured decoding. ollama structured output supports neither const nor
// union types, so producer_confidence_recommendation is a plain optional
// string (omitted from required) and confidence_recommendations is optional.
type phase1WireOutput struct {
	SchemaVersion string `json:"schema_version"`
	Summary       string `json:"summary"`
	Findings      []struct {
		Ordinal          int    `json:"ordinal"`
		Class            string `json:"class"`
		Statement        string `json:"statement"`
		EvidenceOrdinals []int  `json:"evidence_ordinals"`
	} `json:"findings"`
	Evidence []struct {
		Ordinal   int `json:"ordinal"`
		Reference struct {
			TargetClass string `json:"target_class"`
			Identifier  string `json:"identifier"`
		} `json:"reference"`
		Quote string `json:"quote"`
	} `json:"evidence"`
	ReasoningTrace     []string `json:"reasoning_trace"`
	ProposedAssertions []struct {
		Ordinal              int    `json:"ordinal"`
		Class                string `json:"class"`
		Statement            string `json:"statement"`
		EvidenceOrdinals     []int  `json:"evidence_ordinals"`
		StatusRecommendation string `json:"status_recommendation"`
		//nolint:revive // wire name mirrors the approved contract field
		ProducerConfidenceRecommendation string `json:"producer_confidence_recommendation"`
	} `json:"proposed_assertions"`
	ProposedRelationships []struct {
		Ordinal                int    `json:"ordinal"`
		Type                   string `json:"type"`
		SubjectEvidenceOrdinal int    `json:"subject_evidence_ordinal"`
		ObjectEvidenceOrdinal  int    `json:"object_evidence_ordinal"`
		Statement              string `json:"statement"`
	} `json:"proposed_relationships"`
	ConfidenceRecommendations []struct {
		Key            string `json:"key"`
		Recommendation string `json:"recommendation"`
	} `json:"confidence_recommendations"`
	Explanation string `json:"explanation"`
}

// renderPrompt renders the corrected common block over the pinned intent:
// vocabularies from the resolved strategy, the interpretive aim from the
// reasoning goal, and the admitted items in working-set final selection
// order with their scenario-declared verbatim quotations.
func (p *phase1Provider) renderPrompt(req ProviderRequest) (string, error) {
	var admitted strings.Builder
	for _, item := range req.WorkingSet.Items {
		if item.Disposition == perspective.DispositionExcluded {
			continue
		}
		key := item.Reference.TargetClass + "/" + item.Reference.Identifier
		quote, ok := p.scenario.Quotations[key]
		if !ok {
			return "", store.ET1("phase1-provider", "", "Scenario Inputs",
				fmt.Sprintf("no declared quotation for admitted item %s — quotations are declared scenario inputs, never derived from the working set", key))
		}
		admitted.WriteString(item.Reference.TargetClass + "/" + item.Reference.Identifier + " — \"" + quote + "\"\n")
	}
	v := req.Strategy.Vocabularies
	prompt := phase1PromptBlock
	replacements := [][2]string{
		{"{FINDING_CLASSES}", strings.Join(v.FindingClasses, ", ")},
		{"{PROPOSAL_CLASSES}", strings.Join(v.ProposalClasses, ", ")},
		{"{STATUS_RECOMMENDATION_CLASSES}", strings.Join(v.StatusRecommendationClasses, ", ")},
		{"{RELATIONSHIP_TYPES}", strings.Join(v.RelationshipTypes, ", ")},
		{"{INTERPRETIVE_AIM}", p.scenario.Aim},
		{"{ADMITTED_ITEMS}", strings.TrimSuffix(admitted.String(), "\n")},
	}
	for _, r := range replacements {
		prompt = strings.ReplaceAll(prompt, r[0], r[1])
	}
	if p.posture != "" {
		prompt += "\n" + p.posture
	}
	return prompt, nil
}

// phase1Schema renders the structured-output JSON schema for the scenario:
// enum-only vocabulary pins (no const in the ollama subset), target classes
// pinned to the admitted estate.
func (p *phase1Provider) phase1Schema(req ProviderRequest) map[string]any {
	intItem := map[string]any{"type": "integer"}
	strItem := map[string]any{"type": "string"}
	targetClasses := []string{}
	seen := map[string]bool{}
	for _, item := range req.WorkingSet.Items {
		if item.Disposition == perspective.DispositionExcluded || seen[item.Reference.TargetClass] {
			continue
		}
		seen[item.Reference.TargetClass] = true
		targetClasses = append(targetClasses, item.Reference.TargetClass)
	}
	v := req.Strategy.Vocabularies
	enum := func(values []string) map[string]any {
		return map[string]any{"type": "string", "enum": values}
	}
	var targetClassPin any
	if len(targetClasses) == 0 {
		// Dark LLM-D3 (empty admitted estate): a zero-value enum is
		// unmatchable grammar, so the pin is dropped — the runtime's
		// admitted-reference anchoring floor refuses any invented reference
		// in its place (RAT-D-F7 posture; never repaired).
		targetClassPin = strItem
	} else {
		targetClassPin = enum(targetClasses)
	}
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"schema_version": map[string]any{"type": "string", "enum": []string{URSchemaVersion}},
			"summary":        map[string]any{"type": "string"},
			"findings": map[string]any{"type": "array", "items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ordinal":           intItem,
					"class":             enum(v.FindingClasses),
					"statement":         strItem,
					"evidence_ordinals": map[string]any{"type": "array", "items": intItem},
				},
				"required": []string{"ordinal", "class", "statement", "evidence_ordinals"},
			}},
			"evidence": map[string]any{"type": "array", "items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ordinal": intItem,
					"reference": map[string]any{
						"type": "object",
						"properties": map[string]any{
							"target_class": targetClassPin,
							"identifier":   strItem,
						},
						"required": []string{"target_class", "identifier"},
					},
					"quote": strItem,
				},
				"required": []string{"ordinal", "reference", "quote"},
			}},
			"reasoning_trace": map[string]any{"type": "array", "items": strItem},
			"proposed_assertions": map[string]any{"type": "array", "items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ordinal":                            intItem,
					"class":                              enum(v.ProposalClasses),
					"statement":                          strItem,
					"evidence_ordinals":                  map[string]any{"type": "array", "items": intItem},
					"status_recommendation":              enum(v.StatusRecommendationClasses),
					"producer_confidence_recommendation": map[string]any{"type": "string"},
				},
				"required": []string{"ordinal", "class", "statement", "evidence_ordinals", "status_recommendation"},
			}},
			"proposed_relationships": map[string]any{"type": "array", "items": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ordinal":                  intItem,
					"type":                     enum(v.RelationshipTypes),
					"subject_evidence_ordinal": intItem,
					"object_evidence_ordinal":  intItem,
					"statement":                strItem,
				},
				"required": []string{"ordinal", "type", "subject_evidence_ordinal", "object_evidence_ordinal", "statement"},
			}},
			"confidence_recommendations": map[string]any{"type": "array", "items": map[string]any{
				"type":       "object",
				"properties": map[string]any{"key": strItem, "recommendation": strItem},
				"required":   []string{"key", "recommendation"},
			}},
			"explanation": map[string]any{"type": "string"},
		},
		"required": []string{"schema_version", "summary", "findings", "evidence", "reasoning_trace", "proposed_assertions", "proposed_relationships", "explanation"},
	}
}

func phase1Write(dir, name string, data []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name), data, 0o644)
}

// Execute performs the single live capture: render the corrected prompt, POST
// once to the declared endpoint with structured output pinned, capture the
// document verbatim, and hand it to the runtime unmodified for RS-10
// validation.
func (p *phase1Provider) Execute(req ProviderRequest) (ProviderOutput, error) {
	prompt, err := p.renderPrompt(req)
	if err != nil {
		return ProviderOutput{}, err
	}
	if err := phase1Write(p.dir, "prompt.txt", []byte(prompt)); err != nil {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Artifacts", "capture failed: "+err.Error())
	}
	body := phase1ChatRequest{
		Model:  p.model,
		Stream: false,
		// Transport correction (disclosed): with the thinking channel active
		// the model exhausted num_predict inside message.thinking and emitted
		// an empty document (done_reason "length"). The thinking channel is
		// disabled so the single captured document carries the disclosed
		// reasoning via its own REASONING TRACE section.
		Think:  false,
		Format: p.renderSchema(req),
		// Transport budget (Authority amendment 2026-12-06): resolved per
		// entrypoint from LATTICE_TEST_LLM_NUM_CTX / LATTICE_TEST_LLM_NUM_PREDICT
		// over the pinned defaults; defaults applied here only protect the
		// Posture-only zero-value constructions — no Execute path relies on them.
		Options: map[string]any{
			"temperature": 0,
			"num_ctx":     llmOr(p.numCtx, llmTestNumCtxDefault),
			"num_predict": llmOr(p.numPredict, llmTestNumPredDefault),
		},
		Messages: []map[string]string{
			{"role": "user", "content": prompt},
		},
	}
	bodyBytes, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Request", "render chat request: "+err.Error())
	}
	if err := phase1Write(p.dir, "request.json", bodyBytes); err != nil {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Artifacts", "capture failed: "+err.Error())
	}

	client := &http.Client{Timeout: 600 * time.Second}
	resp, err := client.Post(p.endpoint+"/api/chat", "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Transport", "provider endpoint unreachable: "+err.Error())
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Transport", "read provider response: "+err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Transport",
			fmt.Sprintf("provider endpoint returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes))))
	}
	if err := phase1Write(p.dir, "response.json", respBytes); err != nil {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Artifacts", "capture failed: "+err.Error())
	}

	var envelope struct {
		Message struct {
			Content  string `json:"content"`
			Thinking string `json:"thinking"`
		} `json:"message"`
	}
	if err := json.Unmarshal(respBytes, &envelope); err != nil {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Response", "parse provider envelope: "+err.Error())
	}
	thinking := envelope.Message.Thinking
	if thinking == "" {
		thinking = "(no thinking channel returned)"
	}
	if err := phase1Write(p.dir, "thinking.txt", []byte(thinking)); err != nil {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Artifacts", "capture failed: "+err.Error())
	}
	document := envelope.Message.Content
	p.rawDocument = document
	if strings.TrimSpace(document) == "" {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Document",
			"the provider emitted no document — a disclosed failure, never repaired")
	}
	var w phase1WireOutput
	if err := json.Unmarshal([]byte(document), &w); err != nil {
		return ProviderOutput{}, store.ET1("phase1-provider", "", "Document",
			"the captured document is not valid JSON against the structured-output contract: "+err.Error())
	}
	return p.fromWire(&w), nil
}

// fromWire converts the wire document into the ProviderOutput contract —
// field-for-field, no rewriting, no defaults.
func (p *phase1Provider) fromWire(w *phase1WireOutput) ProviderOutput {
	out := ProviderOutput{
		SchemaVersion:  w.SchemaVersion,
		Summary:        w.Summary,
		ReasoningTrace: w.ReasoningTrace,
		Explanation:    w.Explanation,
	}
	for _, f := range w.Findings {
		out.Findings = append(out.Findings, ProviderFinding{
			Ordinal: f.Ordinal, Class: f.Class, Statement: f.Statement, EvidenceOrdinals: f.EvidenceOrdinals,
		})
	}
	for _, e := range w.Evidence {
		out.Evidence = append(out.Evidence, ProviderEvidence{
			Ordinal: e.Ordinal,
			Reference: gen.RecordReference{
				TargetClass: e.Reference.TargetClass,
				Identifier:  e.Reference.Identifier,
			},
			Quote: e.Quote,
		})
	}
	for _, a := range w.ProposedAssertions {
		var pcr *string
		if a.ProducerConfidenceRecommendation != "" {
			pcr = &a.ProducerConfidenceRecommendation
		}
		out.ProposedAssertions = append(out.ProposedAssertions, ProviderAssertionProposal{
			Ordinal: a.Ordinal, Class: a.Class, Statement: a.Statement,
			EvidenceOrdinals: a.EvidenceOrdinals, StatusRecommendation: a.StatusRecommendation,
			ProducerConfidenceRecommendation: pcr,
		})
	}
	for _, r := range w.ProposedRelationships {
		out.ProposedRelationships = append(out.ProposedRelationships, ProviderRelationshipProposal{
			Ordinal: r.Ordinal, Type: r.Type, Statement: r.Statement,
			SubjectEvidenceOrdinal: r.SubjectEvidenceOrdinal, ObjectEvidenceOrdinal: r.ObjectEvidenceOrdinal,
		})
	}
	for _, c := range w.ConfidenceRecommendations {
		out.ConfidenceRecommendations = append(out.ConfidenceRecommendations, ProviderConfidenceRecommendation{
			Key: c.Key, Recommendation: c.Recommendation,
		})
	}
	return out
}

// phase1Summary is the per-scenario result-summary.json payload.
type phase1Summary struct {
	Scenario        string            `json:"scenario"`
	Provider        string            `json:"provider"`
	Model           string            `json:"model"`
	Endpoint        string            `json:"endpoint"`
	Posture         string            `json:"posture"`
	Aim             string            `json:"aim"`
	Authorisation   string            `json:"authorisation"`
	Outcome         string            `json:"outcome"`
	Refusal         *phase1Refusal    `json:"refusal,omitempty"`
	StagesCompleted []string          `json:"stages_completed"`
	Digests         map[string]string `json:"digests"`
	Counts          map[string]int    `json:"counts"`
	Replay          map[string]any    `json:"replay"`
	Expectations    []string          `json:"expectations"`
}

type phase1Refusal struct {
	Stage string `json:"stage"`
	Typed bool   `json:"typed_et1"`
	Error string `json:"error"`
}

// TestLLMPhase1Golden — the authorised Phase 1 validation: LLM-G1..LLM-G5
// only, under AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §3. Each scenario
// drives the complete realised chain RS-3..RS-15 over the live captured
// document, replays the Understanding Result by digest re-derivation, and
// records refusal evidence verbatim. Any typed refusal is the recorded
// scenario failure — never repaired, never retried.
func TestLLMPhase1Golden(t *testing.T) {
	if os.Getenv("WS_D_LLM_PHASE1") != "1" {
		t.Skip("Phase 1 Golden validation runs only under WS_D_LLM_PHASE1=1 (AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §3)")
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
		outDir = "../../tests/results/ECOS/ECOS-F/Tranche-15-Understanding-Realisation/phase1-golden"
	}
	for _, sc := range phase1Scenarios() {
		t.Run(sc.ID, func(t *testing.T) {
			runPhase1Scenario(t, sc, endpoint, model, outDir, numCtx, numPredict)
		})
	}
}

func runPhase1Scenario(t *testing.T, sc phase1Scenario, endpoint, model, outDir string, numCtx, numPredict int) {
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
		Posture:       (&phase1Provider{model: model}).Posture(),
		Aim:           sc.Aim,
		Authorisation: "AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §3 — Phase 1 Golden only",
		Digests:       map[string]string{},
		Counts:        map[string]int{},
		Replay:        map[string]any{},
		Expectations:  sc.Expectations,
	}
	summary.Digests["reasoning_goal"] = g.Digest
	summary.Digests["understanding_strategy"] = strategy.Digest
	summary.Digests["working_set"] = ws.Digest

	p := &phase1Provider{scenario: sc, endpoint: endpoint, model: model, dir: dir, numCtx: numCtx, numPredict: numPredict}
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

func writePhase1Summary(t *testing.T, dir string, summary *phase1Summary) {
	t.Helper()
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		t.Fatalf("marshal result summary: %v", err)
	}
	if err := phase1Write(dir, "result-summary.json", data); err != nil {
		t.Fatalf("write result summary: %v", err)
	}
}

// TestLLMTestTransportResolution — the Authority-authorised transport
// amendment (session 2026-12-06): one model constant over a closed
// authorised set, and an environment-tunable transport budget whose invalid
// overrides are typed refusals rather than silent defaults.
func TestLLMTestTransportResolution(t *testing.T) {
	t.Run("default model and budget", func(t *testing.T) {
		t.Setenv(envLLMModel, "")
		t.Setenv(envLLMNumCtx, "")
		t.Setenv(envLLMNumPredict, "")
		model, err := resolveLLMModel()
		if err != nil {
			t.Fatalf("default model refused: %v", err)
		}
		if model != llmTestModelDefault {
			t.Fatalf("default model: got %q want %q", model, llmTestModelDefault)
		}
		numCtx, numPredict, err := resolveLLMBudget()
		if err != nil {
			t.Fatalf("default budget refused: %v", err)
		}
		if numCtx != llmTestNumCtxDefault || numPredict != llmTestNumPredDefault {
			t.Fatalf("default budget: got %d/%d want %d/%d", numCtx, numPredict, llmTestNumCtxDefault, llmTestNumPredDefault)
		}
	})
	t.Run("every authorised model resolves", func(t *testing.T) {
		authorised := []string{"gemma4:26b", "gemma4:12b", "gpt-oss:latest"}
		for _, m := range authorised {
			if !llmTestModels[m] {
				t.Fatalf("authorised model %q missing from the closed set", m)
			}
			t.Setenv(envLLMModel, m)
			got, err := resolveLLMModel()
			if err != nil {
				t.Fatalf("authorised model %q refused: %v", m, err)
			}
			if got != m {
				t.Fatalf("authorised model %q: resolver returned %q", m, got)
			}
		}
	})
	t.Run("unauthorised model refused", func(t *testing.T) {
		t.Setenv(envLLMModel, "gemma3:4b")
		_, err := resolveLLMModel()
		if err == nil {
			t.Fatalf("unauthorised model accepted — the closed set is not closed")
		}
		if !store.IsET1(err) {
			t.Fatalf("unauthorised model refusal is not a typed ET-1 refusal: %v", err)
		}
	})
	t.Run("budget overrides honoured", func(t *testing.T) {
		t.Setenv(envLLMNumCtx, "16384")
		t.Setenv(envLLMNumPredict, "4096")
		numCtx, numPredict, err := resolveLLMBudget()
		if err != nil {
			t.Fatalf("budget override refused: %v", err)
		}
		if numCtx != 16384 || numPredict != 4096 {
			t.Fatalf("budget override: got %d/%d want 16384/4096", numCtx, numPredict)
		}
	})
	t.Run("invalid budget override refused", func(t *testing.T) {
		for _, v := range []string{"0", "-1", "lots", "8192.0"} {
			t.Setenv(envLLMNumCtx, v)
			_, _, err := resolveLLMBudget()
			if err == nil {
				t.Fatalf("invalid %s override %q accepted — the budget is never silently defaulted", envLLMNumCtx, v)
			}
			if !store.IsET1(err) {
				t.Fatalf("invalid %s override %q refusal is not a typed ET-1 refusal: %v", envLLMNumCtx, v, err)
			}
		}
	})
}
