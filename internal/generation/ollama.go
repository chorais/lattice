// Live Ollama generation provider — the D-4 witnessed-request surface of the
// WS-D Understanding Generation runtime (AUTHORITY-ECOS-F-17-WS-G-SERVICE-
// REALISATION-IMPLEMENTATION-04 + ADDENDUM-01 §2, ADDENDUM-02 §2-§3, §10-§11).
//
// The provider executes the identical nine-section contract as the echo
// provider (WS-D-UR-01 constraint C5 — the structure is never forked), sends
// the materialised provider request of record (MR-1, RenderRequest) to the
// declared Ollama endpoint, and returns the emitted document as a witnessed
// provider output. Tier R2 posture (DESIGN-04-DISPOSITION-01 §7): a live
// provider is not required to be deterministic to participate — replay pins
// the witnessed request identity, never re-derives the response.
//
// Request identity (TD-SYN-7A): the prompt of record is RenderRequest(req) —
// the same deterministic, provider-agnostic render the echo provider and the
// formation surfaces carry. No execution salt, no provider identity and no
// wall clock enter the request, so the request-identity digest is identical
// across echo and live execution by construction. (Disclosed difference from
// the lrv S5 live leg, which appends an execution salt to its prompt of
// record; the lattice formation surface carries no salt.)
//
// Witnessed carriage (disclosed difference from the lrv capture-and-pin
// provider, which writes a full attempt capture directory): the lattice
// provider carries no capture directory — the witnessed request is the
// materialised render (MR-1, disclosed to stdout and persistable via
// -materialised-out), and the witnessed response is the validated
// Understanding Result carried into the Understanding Event. No response is
// silently repaired, defaulted or re-derived.
//
// Fail-closed posture (NG-1..NG-6 lineage; PR-3 completion gate): the model is
// never defaulted; an unreachable endpoint, a non-normal completion signal, an
// empty document or a document that does not decode against the structured
// contract is a typed, disclosed failure — never repaired, never re-derived.
package generation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
)

// OllamaProvider executes understanding generation against a declared Ollama
// chat endpoint (witnessed-request posture, Tier R2).
type OllamaProvider struct {
	url   string
	model string
}

// NewOllamaProvider constructs the live provider over a declared endpoint URL
// and model name. Both are declared inputs: neither is defaulted — an empty
// model or URL is refused fail-closed (D04-A4: provider determinism and
// identity must be declared, never assumed).
func NewOllamaProvider(url, model string) (*OllamaProvider, error) {
	if url == "" {
		return nil, store.ET1("ollama-provider", "", "Endpoint URL",
			"the Ollama provider requires a declared endpoint URL — the endpoint is never silently defaulted")
	}
	if model == "" {
		return nil, store.ET1("ollama-provider", "", "Model",
			"the Ollama provider requires a declared model name — the model is never silently defaulted (D04-A4)")
	}
	return &OllamaProvider{url: url, model: model}, nil
}

func (p *OllamaProvider) Key() string     { return "ollama" }
func (p *OllamaProvider) Version() string { return p.model }
func (p *OllamaProvider) Posture() string {
	return "Live Ollama witnessed-request provider (IMPLEMENTATION-04 ADDENDUM-02 dual-provider validation; Tier R2 replay — the request identity is pinned, the response is witnessed, never re-derived); no capture directory — the witnessed request is the materialised render of record"
}

// Deterministic reports the provider's declared determinism posture
// (D04-A4): the live leg is non-deterministic — replay re-derives nothing
// from it and pins the witnessed request instead.
func (p *OllamaProvider) Deterministic() bool { return false }

// ollamaWireOutput is the wire shape of the approved nine-section contract
// rendered for structured decoding — modelled on the lrv S5 live-leg wire
// contract (cmd/lrv/provider_llm.go llmWireOutput). Ollama structured output
// supports neither const nor union types, so producer_confidence_recommendation
// is a plain optional string and confidence_recommendations is optional.
type ollamaWireOutput struct {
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
		// classification; present only on conditioned runs whose descriptor
		// declares families, bounded by ValidateUnderstandingResult.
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

// renderWireSchema renders the structured-output JSON schema: enum-only
// vocabulary pins (no const in the Ollama subset), evidence reference
// target classes and identifiers pinned to the admitted estate — the runtime's
// admitted-reference anchoring in ValidateUnderstandingResult remains the
// fail-closed authority.
func (p *OllamaProvider) renderWireSchema(req ProviderRequest) map[string]any {
	intItem := map[string]any{"type": "integer"}
	strItem := map[string]any{"type": "string"}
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
	// Empty admitted estate (LLM-D3 lineage): a zero-value enum is unmatchable
	// grammar, so the pin is dropped and the runtime anchoring floor remains
	// the authority — invented references are refused, never repaired.
	var targetClassPin any = strItem
	if len(targetClasses) > 0 {
		targetClassPin = enum(targetClasses)
	}
	var identifierPin any = strItem
	if len(identifiers) > 0 {
		identifierPin = enum(identifiers)
	}
	out := map[string]any{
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
	if familyPin != nil {
		assertionProps := out["properties"].(map[string]any)["proposed_assertions"].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)
		assertionProps["confidence_family"] = familyPin
	}
	return out
}

// fromWire converts the wire document into the ProviderOutput contract —
// field-for-field, no rewriting, no defaults.
func (p *OllamaProvider) fromWire(w *ollamaWireOutput) ProviderOutput {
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
			ConfidenceFamily:                 a.ConfidenceFamily,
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

// Execute sends the materialised provider request of record (MR-1) to the
// declared endpoint and returns the emitted document as a witnessed provider
// output. Validation into the RS-10 Understanding Result is the caller's
// ExecuteProvider floor — the provider never self-certifies.
func (p *OllamaProvider) Execute(req ProviderRequest) (ProviderOutput, error) {
	// The prompt of record is the deterministic materialised render — the
	// identical artefact echo and the formation surfaces carry, so the
	// request-identity digest is cross-provider by construction (TD-SYN-7A).
	prompt, err := RenderRequest(req)
	if err != nil {
		return ProviderOutput{}, store.ET1("ollama-provider", "", "Materialised Request",
			"the provider request of record does not render: "+err.Error())
	}
	body := map[string]any{
		"model":  p.model,
		"stream": false,
		// The thinking channel is disabled (transport correction, disclosed
		// WS-D lineage): an active thinking channel exhausts num_predict
		// inside message.thinking and yields an empty document; the disclosed
		// reasoning is carried by the in-document REASONING TRACE section.
		"think":  false,
		"format": p.renderWireSchema(req),
		"options": map[string]any{
			"temperature": 0,
		},
		"messages": []map[string]string{
			{"role": "user", "content": prompt},
		},
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return ProviderOutput{}, store.ET1("ollama-provider", "", "Request", "render chat request: "+err.Error())
	}
	client := &http.Client{Timeout: 600 * time.Second}
	resp, err := client.Post(p.url+"/api/chat", "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		return ProviderOutput{}, store.ET1("ollama-provider", "", "Transport",
			"provider endpoint unreachable: "+err.Error())
	}
	defer resp.Body.Close()
	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return ProviderOutput{}, store.ET1("ollama-provider", "", "Transport", "read provider response: "+err.Error())
	}
	if resp.StatusCode != http.StatusOK {
		return ProviderOutput{}, store.ET1("ollama-provider", "", "Transport",
			fmt.Sprintf("provider endpoint returned %d: %s", resp.StatusCode, strings.TrimSpace(string(respBytes))))
	}
	var envelope struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		DoneReason string `json:"done_reason"`
		Done       bool   `json:"done"`
	}
	if err := json.Unmarshal(respBytes, &envelope); err != nil {
		return ProviderOutput{}, store.ET1("ollama-provider", "", "Response", "parse provider envelope: "+err.Error())
	}
	// PR-3 completion gate: the completion signal is inspected explicitly and
	// refused fail-closed when it is not the normal stop — a length-exhausted
	// or aborted completion is a disclosed failure, never repaired.
	switch envelope.DoneReason {
	case "stop":
	case "":
		return ProviderOutput{}, store.ET1("ollama-provider", "", "Completion",
			"the provider envelope carries no completion signal — completion state is not explicitly visible and the response is refused fail-closed (POSTURE-REVIEW-01 PR-3; TD-PR-3)")
	default:
		return ProviderOutput{}, store.ET1("ollama-provider", "", "Completion",
			fmt.Sprintf("provider completion signal %q is not \"stop\" — a non-normal completion is a disclosed failure, never repaired (POSTURE-REVIEW-01 PR-3; TD-PR-3)", envelope.DoneReason))
	}
	document := envelope.Message.Content
	if strings.TrimSpace(document) == "" {
		return ProviderOutput{}, store.ET1("ollama-provider", "", "Document",
			"the provider emitted no document — a disclosed failure, never repaired")
	}
	var w ollamaWireOutput
	if err := json.Unmarshal([]byte(document), &w); err != nil {
		return ProviderOutput{}, store.ET1("ollama-provider", "", "Document",
			"the witnessed document is not valid JSON against the structured-output contract: "+err.Error())
	}
	return p.fromWire(&w), nil
}
