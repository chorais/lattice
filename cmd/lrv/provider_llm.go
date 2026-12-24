// Real-LLM provider for the LRV corpus harness — the capture-and-pin
// transport of record for the S5 real-provider leg (governed by
// AUTHORITY-ECOS-F-15-LRV-ADDENDUM-05, the Scoped Validation Authorisation:
// real-provider execution is authorised for the S5 Sun Example ONLY — this is
// not a general hold lift, and the harness never selects this provider on its
// own; it activates only on an explicit -provider llm selection, whose scope
// discipline is executor-side).
//
// The transport is modelled on the realised WS-D live-test provider
// (internal/generation/llm_phase1_test.go, AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01
// lineage): live, single-shot, capture-and-pin. The raw model document is
// captured verbatim to disk as evidence artefacts, handed to the runtime
// unmodified for RS-10 validation, and replayed by digest re-derivation over
// the captured result (generation.ReplayUnderstandingResult). No repair, no
// rewriting, no special-case handling — a typed ET-1 refusal is recorded
// evidence, never an input to fix.
//
// Environment of record (identical resolution to the WS-D live tests):
//
//   - endpoint: WS_D_LLM_ENDPOINT (default http://192.168.68.86:11434)
//   - model:    WS_D_LLM_MODEL (default gemma4:26b; authorised set closed:
//     gemma4:26b · gemma4:12b · gpt-oss:latest — an override outside the set
//     is refused, never silently accepted)
//   - budget:   LATTICE_TEST_LLM_NUM_CTX (default 8192) and
//     LATTICE_TEST_LLM_NUM_PREDICT (default 2048)
//
// Item quotations are declared harness inputs bound from the descriptor of
// record (A1-D4 runtime-input binding): the working set carries selection
// explanations, never record content, so the prompt's verbatim quotations are
// bound from the descriptor's declared evidence content — declared inputs,
// never derived from the working set.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/generation"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
)

const (
	llmModelDefault   = "gemma4:26b"
	llmNumCtxDefault  = 8192
	llmNumPredDefault = 2048

	envLLMEndpoint   = "WS_D_LLM_ENDPOINT"
	envLLMModel      = "WS_D_LLM_MODEL"
	envLLMNumCtx     = "LATTICE_TEST_LLM_NUM_CTX"
	envLLMNumPredict = "LATTICE_TEST_LLM_NUM_PREDICT"
)

// The live LLM endpoint has NO declared default (F18-1 R-1 corrective
// disposition): an endpoint must be declared explicitly via -llm-endpoint
// or WS_D_LLM_ENDPOINT. Undeclared configuration fails closed — the
// transport never silently reaches a hard-coded network address.

// llmModels is the closed set of models authorised for live execution.
var llmModels = map[string]bool{
	"gemma4:26b":     true,
	"gemma4:12b":     true,
	"gpt-oss:latest": true,
}

// llmPromptBlock is the corrected common instruction block from
// WS-D-LLM-validation-prompts.md (WS-D-LLM-D2 correction pass), byte-exact
// with the realised WS-D live-test transport. The harness declares no variant
// posture clause.
const llmPromptBlock = `You are executing one Understanding Generation step over an admitted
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
- Every evidence ordinal in PROPOSED ASSERTIONS and PROPOSED
  RELATIONSHIPS indexes the entries of this response's own EVIDENCE
  section — an ordinal beyond the declared evidence entries anchors
  nothing and is invalid.
- If the admitted estate does not support a finding, assertion or
  relationship, omit it. An omitted element is a valid disclosure;
  a fabricated element is not.

Interpretive aim: {INTERPRETIVE_AIM}

Admitted references (the only anchorable items):
{ADMITTED_ITEMS}
`

// llmConditioningBlock is the appended PC-02 conditioning block (EXECUTION-01
// §4): PI-1..PI-5 as actual generation inputs (ADDENDUM-02 §7), plus the
// perspective-reasoning instruction. It is appended only to conditioned
// prompts — an unconditioned prompt is byte-identical to every recorded run
// (the historical S5 byte-identical-prompt finding is closed only on
// conditioned runs).
const llmConditioningBlock = `
Perspective conditioning (PC-02 EXECUTION-01 §4 — generation inputs, not
lineage metadata):

PI-1 Declared perspective: {PI1_PERSPECTIVE}
PI-2 Lens chain: {PI2_LENSES}
PI-3 Question being resolved: {PI3_QUESTION}
PI-4 Evidence prioritisation: the admitted references above are listed in
   the declared prioritisation order for this perspective; a reference
   listed earlier carries greater interpretive priority under this
   perspective than one listed later.
PI-5 Perspective explanation: {PI5_EXPLANATION}
LV-1 Lens vocabulary carriage: {LV1_VOCABULARIES}
LV-2 Lens conditioning carriage: {LV2_CONDITIONINGS}

You reason from within the declared perspective: prioritise the evidence
and interpretive posture of that perspective, keep its truth model
distinct, and never silently reconcile it against another perspective's
truth model. Where a finding, assertion or relationship would follow
another perspective's truth model rather than this one, omit it or
disclose the tension in EXPLANATION — never reconcile it away.
The SUMMARY and REASONING TRACE sections are mandatory provider content
(WS-D-UR-01 §3): SUMMARY must contain at least one paragraph interpreting
the admitted estate against the interpretive aim, and REASONING TRACE
must contain at least one step of your interpretation, however brief.
An empty summary or an empty reasoning trace is an invalid document and
is refused. The omission rule above applies to findings, proposed
assertions and proposed relationships only — it never licenses an empty
SUMMARY, REASONING TRACE or EXPLANATION: when you propose nothing, those
sections must still interpret the estate and disclose why nothing was
proposed.
These mandatory sections are carried in specific JSON fields: the SUMMARY
text is the value of the top-level JSON field summary — never relocated
into explanation or any other field — and the REASONING TRACE steps are
the array reasoning_trace. A document whose summary field is an empty
string is refused even when SUMMARY text appears inside explanation.
{FAMILY_INSTRUCTION}`

// llmFamilyInstruction is the conditional confidence-family instruction;
// rendered with the declared families only when the descriptor declares any.
const llmFamilyInstruction = `
Where the contract admits the optional confidence_family field on a
proposed assertion, declare exactly one of the declared families below —
matching the evidential posture of the assertion, never a confidence
value and never a family outside this list; omit the field when none
applies.
Declared confidence families: {FAMILIES}`

// llmMultiPerspectiveBlock is the appended MPV-RL-1 multi-perspective
// conditioning block (AUTHORITY-ECOS-F-16-MPV-RL-1): the declared perspective
// set (MPV-1), its declared conflict strategy (MPV-2) and the attribution
// posture (MPV-3) as actual generation inputs, plus PI-2..PI-4, the
// one-formation instruction and the mandatory-sections paragraph (duplicated
// verbatim from llmConditioningBlock — WS-D-UR-01 §3 applies to every
// posture). It is appended only to multi-perspective prompts — an
// unconditioned prompt is byte-identical to every recorded run and a
// single-perspective prompt renders the PC-02 block unchanged.
const llmMultiPerspectiveBlock = `
Multi-perspective conditioning (MPV-RL-1 §3-§5 — generation inputs, not
lineage metadata):

MPV-1 Declared perspective set: {MPV_SET}
MPV-2 Declared conflict strategy: {MPV_STRATEGY}
MPV-3 Attribution: for each finding, proposed assertion or proposed
   relationship you produce, disclose which declared perspective(s) its
   reasoning follows, resolved under the declared conflict strategy —
   contributions remain attributable and conflicts remain visible.
PI-2 Lens chain: {MPV_LENSES}
PI-3 Question being resolved: {MPV_QUESTION}
PI-4 Evidence prioritisation: the admitted references above are listed in
   the declared prioritisation order for the declared perspective set (the
   union of the members' declared priorities, in declared member order); a
   reference listed earlier carries greater interpretive priority than one
   listed later.

You produce ONE understanding formation from within the declared
perspective set: every declared perspective conditions this formation
simultaneously — never silently collapse, reconcile or drop a declared
perspective, and never let one perspective's truth model silently override
another's. Where declared perspectives conflict, resolve only under the
declared conflict strategy and keep the conflict visible in EXPLANATION —
never reconcile it away.
The SUMMARY and REASONING TRACE sections are mandatory provider content
(WS-D-UR-01 §3): SUMMARY must contain at least one paragraph interpreting
the admitted estate against the interpretive aim, and REASONING TRACE
must contain at least one step of your interpretation, however brief.
An empty summary or an empty reasoning trace is an invalid document and
is refused. The omission rule above applies to findings, proposed
assertions and proposed relationships only — it never licenses an empty
SUMMARY, REASONING TRACE or EXPLANATION: when you propose nothing, those
sections must still interpret the estate and disclose why nothing was
proposed.
These mandatory sections are carried in specific JSON fields: the SUMMARY
text is the value of the top-level JSON field summary — never relocated
into explanation or any other field — and the REASONING TRACE steps are
the array reasoning_trace. A document whose summary field is an empty
string is refused even when SUMMARY text appears inside explanation.
{FAMILY_INSTRUCTION}`

// llmProvider is the live single-shot capture-and-pin provider of the S5
// real-provider leg. One instance per harness run; Execute performs exactly
// one live call and captures the transport verbatim into the run's capture
// directory.
type llmProvider struct {
	endpoint string
	model    string
	dir      string
	// transport budget, resolved once at construction; Execute never re-reads
	// the environment (WS-D Authority amendment 2026-12-06 lineage).
	numCtx     int
	numPredict int
	// quotations are declared harness inputs bound from the descriptor of
	// record, keyed by the admitted compound reference
	// "<target_class>/<identifier>".
	quotations map[string]string
	// salt is the declared execution salt (POSTURE-REVIEW-01 PR-4): a
	// declared, recorded, replayable input-side variation. It renders as the
	// prompt's EXECUTION SALT metadata line — outside the semantic and
	// evidence regions — and is the only permitted difference between the
	// prompts of successive bounded attempts. The sampler stays frozen at
	// temperature 0; the salt wobbles the declared request bytes, never the
	// generation parameters, so a replay leg executed with the recorded salt
	// reproduces the attempt byte-for-byte.
	salt string
	// rawDocument carries the captured provider document verbatim for the
	// run's evidence estate; only the typed ProviderOutput contract enters
	// the runtime — anything outside that shape is structurally excluded,
	// never reparsed.
	rawDocument string
}

// llmTransportConfig is the explicit runtime configuration surface of the
// live transport (BUILD-REALISATION-01 BR-2): endpoint, model, transport
// budget and the bounded recovery attempt ceiling, each promotable from a
// hidden operational dependency to a declared configuration value. Zero-
// valued fields mean "not declared on the flag surface"; resolution
// precedence is flag > environment, with the endpoint required — undeclared
// endpoint configuration fails closed (F18-1 R-1 corrective disposition;
// the historical hard-coded endpoint default of AC-BR-7/AC-BR-8 is retired
// by the ECOS-F:18 CLI-SEC assessment's recorded behavioural change).
type llmTransportConfig struct {
	endpoint    string
	model       string
	numCtx      int
	numPredict  int
	maxAttempts int
}

// resolveLLMTransport resolves the live transport configuration of record
// under flag > env precedence with a fail-closed endpoint requirement. The
// endpoint has no declared default (F18-1 R-1 corrective disposition): when
// neither the flag nor WS_D_LLM_ENDPOINT declares one, resolution is a
// typed refusal — the transport never silently targets a hard-coded network
// address. Invalid values are typed refusals from every source — nothing is
// ever silently defaulted. The closed model set (ADDENDUM-05 authorisation
// discipline) binds flag-declared models exactly as it binds environment
// overrides; the recovery attempt ceiling is validated 1..llmMaxAttempts —
// configuration may tighten the POSTURE-REVIEW-01 PR-5 bound but never
// exceed it.
func resolveLLMTransport(tc llmTransportConfig) (llmTransportConfig, error) {
	resolved := tc
	if resolved.endpoint == "" {
		resolved.endpoint = os.Getenv(envLLMEndpoint)
	}
	if resolved.endpoint == "" {
		return llmTransportConfig{}, store.ET1("lrv-llm-provider", "", "Endpoint",
			"no live LLM endpoint is declared — set -llm-endpoint or "+envLLMEndpoint+
				" explicitly; undeclared endpoint configuration fails closed and never targets a default network address (F18-1 R-1 corrective disposition)")
	}
	if resolved.model == "" {
		resolved.model = os.Getenv(envLLMModel)
	}
	if resolved.model == "" {
		resolved.model = llmModelDefault
	} else if !llmModels[resolved.model] {
		return llmTransportConfig{}, store.ET1("lrv-llm-provider", "", "Model",
			fmt.Sprintf("live model override %q is not authorised — declare one of gemma4:26b, gemma4:12b, gpt-oss:latest via -llm-model or %s or clear the override", resolved.model, envLLMModel))
	}
	numCtx, numPredict, err := resolveLLMBudget(resolved.numCtx, resolved.numPredict)
	if err != nil {
		return llmTransportConfig{}, err
	}
	resolved.numCtx, resolved.numPredict = numCtx, numPredict
	if resolved.maxAttempts == 0 {
		resolved.maxAttempts = llmMaxAttempts
	}
	if resolved.maxAttempts < 1 || resolved.maxAttempts > llmMaxAttempts {
		return llmTransportConfig{}, store.ET1("lrv-llm-provider", "", "Recovery Bound",
			fmt.Sprintf("declared recovery attempt bound %d is outside the governed range 1..%d — configuration may tighten the bounded recovery posture but never exceed the POSTURE-REVIEW-01 PR-5 bound of record", resolved.maxAttempts, llmMaxAttempts))
	}
	return resolved, nil
}

// newLLMProvider constructs the live provider: resolve the transport of
// record (flag > env > default precedence; closed model set; typed budget
// refusals — nothing is ever silently defaulted), require a declared
// execution salt (POSTURE-REVIEW-01 PR-4), and refuse a capture directory
// that already exists (write-once evidence discipline, A1-O2).
func newLLMProvider(captureDir string, quotations map[string]string, salt string, tc llmTransportConfig) (*llmProvider, error) {
	if captureDir == "" {
		return nil, store.ET1("lrv-llm-provider", "", "Capture Directory",
			"the live provider requires a declared capture directory — the raw transport is captured verbatim as evidence artefacts, never discarded")
	}
	if salt == "" {
		return nil, store.ET1("lrv-llm-provider", "", "Execution Salt",
			"the live provider requires a declared execution salt — every live attempt carries a declared, recorded, replayable input-side variation; an unsalted live attempt is refused, never silently defaulted (POSTURE-REVIEW-01 PR-4; AC-PR-5)")
	}
	if _, err := os.Stat(captureDir); err == nil {
		return nil, store.ET1("lrv-llm-provider", "", "Capture Directory",
			"capture directory "+captureDir+" already exists — live transport captures are write-once evidence (A1-O2); use a fresh journal base path")
	}
	resolved, err := resolveLLMTransport(tc)
	if err != nil {
		return nil, err
	}
	return &llmProvider{
		endpoint: resolved.endpoint, model: resolved.model, dir: captureDir,
		numCtx: resolved.numCtx, numPredict: resolved.numPredict, quotations: quotations,
		salt: salt,
	}, nil
}

// resolveLLMBudget resolves the transport budget under flag > env > default
// precedence; invalid values from either source are typed refusals — the
// budget is never silently defaulted.
func resolveLLMBudget(flagCtx, flagPredict int) (numCtx, numPredict int, err error) {
	numCtx, numPredict = llmNumCtxDefault, llmNumPredDefault
	if flagCtx != 0 {
		numCtx = flagCtx
	} else if v := os.Getenv(envLLMNumCtx); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n <= 0 {
			return 0, 0, store.ET1("lrv-llm-provider", "", envLLMNumCtx,
				fmt.Sprintf("%q is not a positive integer — the transport budget is never silently defaulted", v))
		}
		numCtx = n
	}
	if flagPredict != 0 {
		numPredict = flagPredict
	} else if v := os.Getenv(envLLMNumPredict); v != "" {
		n, convErr := strconv.Atoi(v)
		if convErr != nil || n <= 0 {
			return 0, 0, store.ET1("lrv-llm-provider", "", envLLMNumPredict,
				fmt.Sprintf("%q is not a positive integer — the transport budget is never silently defaulted", v))
		}
		numPredict = n
	}
	if numCtx <= 0 || numPredict <= 0 {
		return 0, 0, store.ET1("lrv-llm-provider", "", "Transport Budget",
			"the declared transport budget must be positive — the budget is never silently defaulted")
	}
	return numCtx, numPredict, nil
}

func (p *llmProvider) Key() string     { return "ollama" }
func (p *llmProvider) Version() string { return p.model }
func (p *llmProvider) Posture() string {
	return "Live single-shot capture-and-pin (LRV S5 real-provider leg; AUTHORITY-ECOS-F-15-LRV-ADDENDUM-05 §3 scoped validation authorisation); separate thinking channel disabled — disclosed reasoning carried by the in-document Reasoning Trace"
}

type llmChatRequest struct {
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
type llmWireOutput struct {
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
		// ConfidenceFamily is the PC-02 declared confidence-family
		// classification (EXECUTION-01 §7; ADDENDUM-02 §6): present only on
		// conditioned runs whose descriptor declares families; the enum pin
		// and the runtime validation (ValidateUnderstandingResult, CONFIDENCE
		// FAILURE) bound it to the declared vocabulary.
		//nolint:revive // wire name mirrors the approved contract field
		ConfidenceFamily string `json:"confidence_family,omitempty"`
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
// resolved reasoning goal, and the admitted items in working-set final
// selection order with their descriptor-declared verbatim quotations.
//
// PC-02 (EXECUTION-01 §4): a conditioned request re-orders the admitted list
// into the declared prioritisation order (PI-4) and appends the conditioning
// block (PI-1..PI-5). An unconditioned request renders byte-identically to
// every recorded run.
func (p *llmProvider) renderPrompt(req generation.ProviderRequest) (string, error) {
	if req.Conditioning != nil && req.Conditioning.DeclaredPerspective == "" && len(req.Conditioning.PerspectiveSet) == 0 {
		return "", store.ET1("lrv-llm-provider", "", "Conditioning",
			"a present conditioning bundle declares neither a perspective nor a perspective set — conditioning without a declared perspective or perspective set is refused, never defaulted (PC-02 EXECUTION-01 §4; MPV-RL-1 §5)")
	}
	cond := req.Conditioning
	// PI-4: the admitted list renders in declared prioritisation order when
	// conditioning is present — prioritised admissions first, in declared
	// order, then any remaining admitted items in working-set order (a
	// declared Evidence Subset is lawful under PI-4).
	items := make([]perspective.WorkingSetItem, 0, len(req.WorkingSet.Items))
	admittedSet := make(map[string]perspective.WorkingSetItem, len(req.WorkingSet.Items))
	for _, item := range req.WorkingSet.Items {
		if item.Disposition == perspective.DispositionExcluded {
			continue
		}
		admittedSet[item.Reference.TargetClass+"\x00"+item.Reference.Identifier] = item
		items = append(items, item)
	}
	if cond != nil && len(cond.EvidencePrioritisation) > 0 {
		ordered := make([]perspective.WorkingSetItem, 0, len(items))
		consumed := make(map[string]bool, len(cond.EvidencePrioritisation))
		for _, ref := range cond.EvidencePrioritisation {
			key := ref.TargetClass + "\x00" + ref.Identifier
			if item, ok := admittedSet[key]; ok {
				ordered = append(ordered, item)
				consumed[key] = true
			}
		}
		for _, item := range items {
			if !consumed[item.Reference.TargetClass+"\x00"+item.Reference.Identifier] {
				ordered = append(ordered, item)
			}
		}
		items = ordered
	}
	var admitted strings.Builder
	for _, item := range items {
		key := item.Reference.TargetClass + "/" + item.Reference.Identifier
		quote, ok := p.quotations[key]
		if !ok {
			return "", store.ET1("lrv-llm-provider", "", "Declared Inputs",
				fmt.Sprintf("no declared quotation for admitted item %s — quotations are declared harness inputs bound from the descriptor of record, never derived from the working set", key))
		}
		admitted.WriteString(item.Reference.TargetClass + "/" + item.Reference.Identifier + " — \"" + quote + "\"\n")
	}
	v := req.Strategy.Vocabularies
	prompt := llmPromptBlock
	replacements := [][2]string{
		{"{FINDING_CLASSES}", strings.Join(v.FindingClasses, ", ")},
		{"{PROPOSAL_CLASSES}", strings.Join(v.ProposalClasses, ", ")},
		{"{STATUS_RECOMMENDATION_CLASSES}", strings.Join(v.StatusRecommendationClasses, ", ")},
		{"{RELATIONSHIP_TYPES}", strings.Join(v.RelationshipTypes, ", ")},
		{"{INTERPRETIVE_AIM}", req.Goal.Aim},
		{"{ADMITTED_ITEMS}", strings.TrimSuffix(admitted.String(), "\n")},
	}
	for _, r := range replacements {
		prompt = strings.ReplaceAll(prompt, r[0], r[1])
	}
	if cond == nil {
		return p.withSalt(prompt), nil
	}
	if cond.MixedPosture() {
		return "", store.ET1("lrv-llm-provider", "", "Conditioning",
			"the conditioning bundle combines a declared single perspective with a declared perspective set — the mixed posture is refused, never composed implicitly; a formation is either single-perspective (PC-02) or multi-perspective (MPV-RL-1), never both (MPV-RL-1 §5)")
	}
	if cond.MultiPerspective() {
		return p.withSalt(prompt + p.renderMultiPerspectiveBlock(cond)), nil
	}
	if cond.DeclaredPerspective == "" {
		return p.withSalt(prompt), nil
	}
	// — PC-02 conditioning block (PI-1..PI-5): appended only to conditioned
	// prompts; unconditioned prompts never reach this branch.
	lenses := "(empty chain)"
	if len(cond.LensChain) > 0 {
		lenses = strings.Join(cond.LensChain, ", ")
	}
	explanation := cond.PerspectiveExplanation
	if strings.TrimSpace(explanation) == "" {
		explanation = "(none declared — disclosed absence, never derived)"
	}
	familyInstruction := p.familyInstructionFor(cond)
	// LV-1/LV-2 carriage rendering (RL-2): the declared lens vocabulary and
	// lens conditioning carriages enter the conditioned prompt as declared
	// inputs, each as declared or as a disclosed absence — never derived
	// (LV-LLM-1 closure: the conditioning block renders lens vocabulary).
	vocabValue := "(none declared — disclosed absence, never derived)"
	if len(cond.LensVocabularies) > 0 {
		parts := make([]string, 0, len(cond.LensVocabularies))
		for _, v := range cond.LensVocabularies {
			parts = append(parts, v.LensID+" ("+strings.Join(v.Terms, ", ")+")")
		}
		vocabValue = strings.Join(parts, "; ")
	}
	condValue := "(none declared — disclosed absence, never derived)"
	if len(cond.LensConditionings) > 0 {
		parts := make([]string, 0, len(cond.LensConditionings))
		for _, c := range cond.LensConditionings {
			concepts := "(none declared)"
			if len(c.Concepts) > 0 {
				concepts = strings.Join(c.Concepts, ", ")
			}
			parts = append(parts, c.LensID+" (reasoning emphasis: "+c.ReasoningEmphasis+
				"; domain salience: "+strings.Join(c.DomainSalience, ", ")+
				"; explanation emphasis: "+strings.Join(c.ExplanationEmphasis, ", ")+
				"; concepts: "+concepts+")")
		}
		condValue = strings.Join(parts, "; ")
	}
	block := llmConditioningBlock
	for _, r := range [][2]string{
		{"{PI1_PERSPECTIVE}", cond.DeclaredPerspective},
		{"{PI2_LENSES}", lenses},
		{"{PI3_QUESTION}", cond.ReasoningQuestion},
		{"{PI5_EXPLANATION}", explanation},
		{"{LV1_VOCABULARIES}", vocabValue},
		{"{LV2_CONDITIONINGS}", condValue},
		{"{FAMILY_INSTRUCTION}", familyInstruction},
	} {
		block = strings.ReplaceAll(block, r[0], r[1])
	}
	return p.withSalt(prompt + block), nil
}

// familyInstructionFor renders the confidence-family instruction for a
// conditioning bundle: the declared families, deduplicated and sorted, or the
// disclosed absence when none are declared (ADDENDUM-02 §6). Shared by the
// single-perspective (PC-02) and multi-perspective (MPV-RL-1) blocks — the
// rendering is identical in both postures.
func (p *llmProvider) familyInstructionFor(cond *generation.Conditioning) string {
	families := make([]string, 0, len(cond.ConfidenceFamilies))
	seenFamilies := make(map[string]bool, len(cond.ConfidenceFamilies))
	for _, f := range cond.ConfidenceFamilies {
		if !seenFamilies[f] {
			seenFamilies[f] = true
			families = append(families, f)
		}
	}
	sort.Strings(families)
	if len(families) > 0 {
		return strings.ReplaceAll(llmFamilyInstruction, "{FAMILIES}", strings.Join(families, ", "))
	}
	return "\nNo confidence families are declared for this execution: never declare a confidence_family field."
}

// renderMultiPerspectiveBlock renders the MPV-RL-1 multi-perspective
// conditioning block over the declared perspective set: the set rendered in
// declared member order (identical to the MPV-1 trace carriage), the declared
// conflict strategy posture, the lens chain and reasoning question (PI-2/PI-3)
// and the confidence-family instruction. The block is appended only to
// multi-perspective prompts — a single-perspective prompt renders the PC-02
// block unchanged and an unconditioned prompt remains byte-identical to every
// recorded run.
func (p *llmProvider) renderMultiPerspectiveBlock(cond *generation.Conditioning) string {
	setParts := make([]string, 0, len(cond.PerspectiveSet))
	for _, m := range cond.PerspectiveSet {
		weight := "no declared weight"
		if m.Weight > 0 {
			weight = "weight " + strconv.FormatFloat(m.Weight, 'f', -1, 64)
		}
		explanation := m.Explanation
		if strings.TrimSpace(explanation) == "" {
			explanation = "no declared explanation"
		}
		setParts = append(setParts, m.Name+" ("+weight+"; explanation: "+explanation+")")
	}
	lenses := "(empty chain)"
	if len(cond.LensChain) > 0 {
		lenses = strings.Join(cond.LensChain, ", ")
	}
	block := llmMultiPerspectiveBlock
	for _, r := range [][2]string{
		{"{MPV_SET}", strings.Join(setParts, "; ")},
		{"{MPV_STRATEGY}", cond.ConflictStrategy + " (" + generation.ConflictStrategyPosture(cond.ConflictStrategy) + ")"},
		{"{MPV_LENSES}", lenses},
		{"{MPV_QUESTION}", cond.ReasoningQuestion},
		{"{FAMILY_INSTRUCTION}", p.familyInstructionFor(cond)},
	} {
		block = strings.ReplaceAll(block, r[0], r[1])
	}
	return block
}

// withSalt appends the declared execution-salt metadata line (POSTURE-REVIEW-01
// PR-4). The line sits outside the semantic and evidence regions of the
// prompt — after the instruction and conditioning blocks — and is declared,
// recorded (prompt.txt and request.json capture it verbatim) and replayable:
// a replay leg executed with the recorded salt reproduces the prompt and
// therefore the response byte-for-byte at temperature 0. The salt perturbs
// the declared request bytes only; the sampler parameters are untouched.
func (p *llmProvider) withSalt(prompt string) string {
	return prompt + "\nEXECUTION SALT: " + p.salt + "\n"
}

// renderSchema renders the structured-output JSON schema: enum-only
// vocabulary pins (no const in the ollama subset), target classes pinned to
// the admitted estate.
func (p *llmProvider) renderSchema(req generation.ProviderRequest) map[string]any {
	intItem := map[string]any{"type": "integer"}
	strItem := map[string]any{"type": "string"}
	// PC-02 (EXECUTION-01 §7): conditioned runs whose descriptor declares
	// confidence families pin the optional confidence_family property to the
	// distinct declared families. Unconditioned schemas are unchanged.
	var familyPin map[string]any
	if req.Conditioning != nil && len(req.Conditioning.ConfidenceFamilies) > 0 {
		families := make([]string, 0, len(req.Conditioning.ConfidenceFamilies))
		seen := make(map[string]bool, len(req.Conditioning.ConfidenceFamilies))
		for _, f := range req.Conditioning.ConfidenceFamilies {
			if !seen[f] {
				seen[f] = true
				families = append(families, f)
			}
		}
		sort.Strings(families)
		familyPin = map[string]any{"type": "string", "enum": families}
	}
	targetClasses := []string{}
	seen := map[string]bool{}
	// PC-02 transport hardening (disclosed adaptation, S5-R1 leg evidence):
	// the identifier property is pinned to the exact admitted identifiers of
	// the working set, mirroring the target_class pin — the model may not
	// abbreviate or invent reference identifiers; the runtime's
	// admitted-reference anchoring remains the fail-closed authority.
	identifiers := []string{}
	seenIDs := map[string]bool{}
	for _, item := range req.WorkingSet.Items {
		if item.Disposition == perspective.DispositionExcluded {
			continue
		}
		if !seen[item.Reference.TargetClass] {
			seen[item.Reference.TargetClass] = true
			targetClasses = append(targetClasses, item.Reference.TargetClass)
		}
		if !seenIDs[item.Reference.Identifier] {
			seenIDs[item.Reference.Identifier] = true
			identifiers = append(identifiers, item.Reference.Identifier)
		}
	}
	v := req.Strategy.Vocabularies
	enum := func(values []string) map[string]any {
		return map[string]any{"type": "string", "enum": values}
	}
	var targetClassPin any
	if len(targetClasses) == 0 {
		// Dark LLM-D3 lineage (empty admitted estate): a zero-value enum is
		// unmatchable grammar, so the pin is dropped — the runtime's
		// admitted-reference anchoring floor refuses any invented reference
		// in its place (never repaired).
		targetClassPin = strItem
	} else {
		targetClassPin = enum(targetClasses)
	}
	var identifierPin any
	if len(identifiers) == 0 {
		// Same empty-estate posture as the target_class pin: a zero-value
		// enum is unmatchable grammar, so the pin is dropped and the
		// runtime's admitted-reference anchoring floor remains the authority.
		identifierPin = strItem
	} else {
		identifierPin = enum(identifiers)
	}
	out := map[string]any{
		"properties": map[string]any{
			"schema_version": map[string]any{"type": "string", "enum": []string{generation.URSchemaVersion}},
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
							"identifier":   identifierPin,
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
					"producer_confidence_recommendation": strItem,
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
	// PC-02 (EXECUTION-01 §7): confidence_family is optional-means-optional —
	// present in the schema only when this run declares families, so the
	// unconditioned schema of record is unchanged (byte-identical posture).
	if familyPin != nil {
		assertionProps := out["properties"].(map[string]any)["proposed_assertions"].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)
		assertionProps["confidence_family"] = familyPin
	}
	return out
}

func llmWrite(dir, name string, data []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, name), data, 0o644)
}

// llmTransportError is the PR-2 failure-path evidence record (POSTURE-REVIEW-01
// TD-PR-2): a transport abnormality is captured explicitly into the attempt's
// write-once capture directory before the typed refusal is returned, so a
// failed attempt remains auditable without implementation knowledge (AC-PR-6).
type llmTransportError struct {
	ErrorClass string `json:"error_class"`
	Message    string `json:"message"`
	Completed  bool   `json:"completion_reached"`
}

// transportFailure captures transport-error.json and returns the typed ET-1
// refusal — capture first, refuse second, never repaired.
func (p *llmProvider) transportFailure(class, message string) error {
	payload, _ := json.MarshalIndent(llmTransportError{ErrorClass: class, Message: message, Completed: false}, "", "  ")
	if err := llmWrite(p.dir, "transport-error.json", payload); err != nil {
		return store.ET1("lrv-llm-provider", "", "Artifacts", "capture failed: "+err.Error())
	}
	return store.ET1("lrv-llm-provider", "", class, message)
}

// llmCompletion is the PR-3 completion-signal capture (POSTURE-REVIEW-01
// TD-PR-3): the envelope's completion fields are captured explicitly into
// completion.json so the completion state of every attempt is externally
// visible evidence, not an implementation inference.
type llmCompletion struct {
	DoneReason      string `json:"done_reason"`
	Done            bool   `json:"done"`
	EvalCount       int    `json:"eval_count"`
	PromptEvalCount int    `json:"prompt_eval_count"`
}

// Execute performs the single live capture: render the prompt, POST once to
// the declared endpoint with structured output pinned, capture the transport
// verbatim (prompt, request, response, thinking channel, raw document), and
// hand the document to the runtime unmodified for RS-10 validation.
func (p *llmProvider) Execute(req generation.ProviderRequest) (generation.ProviderOutput, error) {
	prompt, err := p.renderPrompt(req)
	if err != nil {
		return generation.ProviderOutput{}, err
	}
	if err := llmWrite(p.dir, "prompt.txt", []byte(prompt)); err != nil {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Artifacts", "capture failed: "+err.Error())
	}
	body := llmChatRequest{
		Model:  p.model,
		Stream: false,
		// Transport correction (disclosed, WS-D lineage): with the thinking
		// channel active the model exhausted num_predict inside
		// message.thinking and emitted an empty document (done_reason
		// "length"). The thinking channel is disabled so the single captured
		// document carries the disclosed reasoning via its own REASONING
		// TRACE section.
		Think:  false,
		Format: p.renderSchema(req),
		Options: map[string]any{
			"temperature": 0,
			"num_ctx":     p.numCtx,
			"num_predict": p.numPredict,
		},
		Messages: []map[string]string{
			{"role": "user", "content": prompt},
		},
	}
	bodyBytes, err := json.MarshalIndent(body, "", "  ")
	if err != nil {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Request", "render chat request: "+err.Error())
	}
	if err := llmWrite(p.dir, "request.json", bodyBytes); err != nil {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Artifacts", "capture failed: "+err.Error())
	}

	client := &http.Client{Timeout: 600 * time.Second}
	resp, err := client.Post(p.endpoint+"/api/chat", "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		return generation.ProviderOutput{}, p.transportFailure("Transport", "provider endpoint unreachable: "+err.Error())
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return generation.ProviderOutput{}, p.transportFailure("Transport", "read provider response: "+err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		return generation.ProviderOutput{}, p.transportFailure("Transport",
			fmt.Sprintf("provider endpoint returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes))))
	}
	if err := llmWrite(p.dir, "response.json", respBytes); err != nil {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Artifacts", "capture failed: "+err.Error())
	}

	var envelope struct {
		Message struct {
			Content  string `json:"content"`
			Thinking string `json:"thinking"`
		} `json:"message"`
		DoneReason      string `json:"done_reason"`
		Done            bool   `json:"done"`
		EvalCount       int    `json:"eval_count"`
		PromptEvalCount int    `json:"prompt_eval_count"`
	}
	if err := json.Unmarshal(respBytes, &envelope); err != nil {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Response", "parse provider envelope: "+err.Error())
	}
	completion := llmCompletion{
		DoneReason: envelope.DoneReason, Done: envelope.Done,
		EvalCount: envelope.EvalCount, PromptEvalCount: envelope.PromptEvalCount,
	}
	completionBytes, err := json.MarshalIndent(completion, "", "  ")
	if err != nil {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Artifacts", "render completion capture: "+err.Error())
	}
	if err := llmWrite(p.dir, "completion.json", completionBytes); err != nil {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Artifacts", "capture failed: "+err.Error())
	}
	thinking := envelope.Message.Thinking
	if thinking == "" {
		thinking = "(no thinking channel returned)"
	}
	if err := llmWrite(p.dir, "thinking.txt", []byte(thinking)); err != nil {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Artifacts", "capture failed: "+err.Error())
	}
	document := envelope.Message.Content
	p.rawDocument = document
	if err := llmWrite(p.dir, "document.json", []byte(document)); err != nil {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Artifacts", "capture failed: "+err.Error())
	}
	// — PR-3 completion gate (POSTURE-REVIEW-01 TD-PR-3): the completion
	// signal is inspected explicitly and refused fail-closed when it is not
	// the normal stop — a length-exhausted or aborted completion is a
	// disclosed failure, never repaired, and its full capture remains on disk
	// as auditable evidence (AC-PR-6).
	switch envelope.DoneReason {
	case "stop":
	case "":
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Completion",
			"the provider envelope carries no completion signal — completion state is not explicitly visible and the response is refused fail-closed (POSTURE-REVIEW-01 PR-3; TD-PR-3)")
	default:
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Completion",
			fmt.Sprintf("provider completion signal %q is not \"stop\" — a non-normal completion is a disclosed failure, never repaired (POSTURE-REVIEW-01 PR-3; TD-PR-3)", envelope.DoneReason))
	}
	if strings.TrimSpace(document) == "" {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Document",
			"the provider emitted no document — a disclosed failure, never repaired")
	}
	var w llmWireOutput
	if err := json.Unmarshal([]byte(document), &w); err != nil {
		return generation.ProviderOutput{}, store.ET1("lrv-llm-provider", "", "Document",
			"the captured document is not valid JSON against the structured-output contract: "+err.Error())
	}
	return p.fromWire(&w), nil
}

// fromWire converts the wire document into the ProviderOutput contract —
// field-for-field, no rewriting, no defaults.
func (p *llmProvider) fromWire(w *llmWireOutput) generation.ProviderOutput {
	out := generation.ProviderOutput{
		SchemaVersion:  w.SchemaVersion,
		Summary:        w.Summary,
		ReasoningTrace: w.ReasoningTrace,
		Explanation:    w.Explanation,
	}
	for _, f := range w.Findings {
		out.Findings = append(out.Findings, generation.ProviderFinding{
			Ordinal: f.Ordinal, Class: f.Class, Statement: f.Statement, EvidenceOrdinals: f.EvidenceOrdinals,
		})
	}
	for _, e := range w.Evidence {
		out.Evidence = append(out.Evidence, generation.ProviderEvidence{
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
		out.ProposedAssertions = append(out.ProposedAssertions, generation.ProviderAssertionProposal{
			Ordinal: a.Ordinal, Class: a.Class, Statement: a.Statement,
			EvidenceOrdinals: a.EvidenceOrdinals, StatusRecommendation: a.StatusRecommendation,
			ProducerConfidenceRecommendation: pcr,
			ConfidenceFamily:                 a.ConfidenceFamily,
		})
	}
	for _, r := range w.ProposedRelationships {
		out.ProposedRelationships = append(out.ProposedRelationships, generation.ProviderRelationshipProposal{
			Ordinal: r.Ordinal, Type: r.Type, Statement: r.Statement,
			SubjectEvidenceOrdinal: r.SubjectEvidenceOrdinal, ObjectEvidenceOrdinal: r.ObjectEvidenceOrdinal,
		})
	}
	for _, c := range w.ConfidenceRecommendations {
		out.ConfidenceRecommendations = append(out.ConfidenceRecommendations, generation.ProviderConfidenceRecommendation{
			Key: c.Key, Recommendation: c.Recommendation,
		})
	}
	return out
}
