// Provider Execution — the RS-9 surface of the WS-D Understanding Generation
// runtime (AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01; DG-10 runtime
// architecture), authorised by AUTHORITY-ECOS-F-15-WS-D-RS7-RS8-DISPOSITION-01.
//
// RS-9 executes a declared generation provider over the pinned generation
// intent (RS-7 goal, RS-8 strategy) and the RS-4 admitted estate, and
// validates the emitted document into the RS-10 Understanding Result. The
// Authority's execution posture (RS7-RS8 Disposition §8) is deterministic and
// local implementations only: the Real-LLM hold (ADDENDUM-03 §2; ADDENDUM-04
// §2) remains in force — no live-model validation is authorised, and the
// deterministic-first echo provider (echo.go) implements the identical
// nine-section contract so the hold does not fork the structure (WS-D-UR-01
// constraint C5).
//
// Provider boundaries (DG-08 DP-ID-C; WS-D-UR-01 UR-2):
//
//   - Provider identity is provenance, never authority: a provider is
//     designated, declared and consumed — it confers nothing.
//   - Provider ≠ Authority: the provider supplies interpretive content,
//     candidate proposals, relationship proposals and confidence
//     recommendations — never authority, governance decisions, canonical
//     confidence, fact status or visibility decisions. The output contract
//     structurally excludes every governance-decision surface (result.go).
//   - RS-9 consumes RS-7/RS-8/RS-4 exactly as produced — it never re-derives
//     a goal, re-resolves a strategy or re-forms a working set (RAT-D-I2).
//   - A provider execution is a condition, never a record: no store access,
//     no record fields of its own (UR-F1; register revision 18). Carriage
//     into the Understanding Event flows exclusively through the ratified
//     understandingevent.WithUnderstandingProvider constructor.
//   - A failing provider is a disclosed failure: the typed error propagates
//     and nothing is fabricated over it (RAT-D-D3 lineage).
package generation

import (
	"crypto/sha256"
	"encoding/hex"

	"github.com/chorais/lattice/internal/confidence"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// ProviderRequest is the declared execution context of a provider
// invocation: the pinned generation intent and the admitted estate, consumed
// exactly as produced by RS-7/RS-8/RS-4. Conditioning is optional-means-
// optional (PC-02 EXECUTION-01 §4): a nil Conditioning is the unconditioned
// posture of record — every recorded digest invariant executes there — and a
// present Conditioning is the perspective-conditioned execution posture.
type ProviderRequest struct {
	Goal       *ResolvedReasoningGoal
	Strategy   *ResolvedStrategy
	WorkingSet *perspective.WorkingSet
	// Conditioning carries the PC-02 understanding-input conditioning bundle
	// (PI-1..PI-5) as actual generation inputs, never lineage metadata. A nil
	// Conditioning is the unconditioned posture: providers derive output
	// exactly as every recorded run did (byte-identical invariants).
	Conditioning *Conditioning
}

// ConfidenceFamilyVocabulary is the bounded confidence-family taxonomy of
// record (PC-02 EXECUTION-01 §7, ADDENDUM-02 §6): exactly twenty-five
// families. The taxonomy and the closed-surface profile model of record live
// in the confidence leaf package (internal/confidence) so the assertion path,
// the persistence providers and the operator craft boundary enforce the same
// surface without an import inversion; this re-export keeps every recorded
// reference surface's declared API unchanged.
var ConfidenceFamilyVocabulary = confidence.FamilyVocabulary

// ConfidenceFamilyVocabularyMember reports membership in the confidence-
// family vocabulary of record. Unknown families are refused, never coerced
// (RAT-PCX-F3).
func ConfidenceFamilyVocabularyMember(family string) bool {
	return confidence.FamilyVocabularyMember(family)
}

// Conditioning is the PC-02 understanding-input conditioning bundle
// (AUTHORITY-ECOS-F-15-LRV-PERSPECTIVE-CONDITIONING-02 §4; EXECUTION-01 §4):
// the declared perspective, lens chain, reasoning question, evidence
// prioritisation and perspective explanation enter generation as actual
// inputs. Every field is a declared harness input bound from the descriptor
// of record — the runtime derives none of them (AC-PCX-4/5 posture: no
// example-specific branching). A zero-value Conditioning is never treated as
// conditioned: callers pass nil for the unconditioned posture.
type Conditioning struct {
	// DeclaredPerspective is PI-1: the perspective the execution reasons from
	// within — never decorative metadata (ADDENDUM-02 §7).
	DeclaredPerspective string
	// LensChain is PI-2: the declared lens chain of the execution.
	LensChain []string
	// ReasoningQuestion is PI-3: the question this execution resolves — one
	// question per execution under the Independent Runs question execution
	// model (EXECUTION-01 §5).
	ReasoningQuestion string
	// PerspectiveExplanation is PI-5: the descriptor-declared explanation of
	// what the perspective holds — carried verbatim, never derived.
	PerspectiveExplanation string
	// EvidencePrioritisation is PI-4: the declared prioritisation order over
	// admitted working-set references — every reference must be admitted
	// exactly once (fail-closed SELECTION FAILURE otherwise).
	EvidencePrioritisation []gen.RecordReference
	// ConfidenceFamilies maps the declared evidence basis (admitted compound
	// references "<target_class>/<identifier>") to the declared confidence
	// family of record. Declared families are validated against the
	// confidence-family vocabulary at binding time (CONFIDENCE FAILURE
	// otherwise, RAT-PCX-F3); the family is independent of any confidence
	// value (ADDENDUM-02 §6).
	ConfidenceFamilies map[string]string
}

// conditioned reports whether the request carries the conditioned execution
// posture. Zero-value structs are unconditioned (defensive: a non-nil
// Conditioning with no declared perspective is refused by providers).
func (c *Conditioning) conditioned() bool {
	return c != nil && c.DeclaredPerspective != ""
}

// Provider is a declared generation provider (RS-9). Implementations are
// local and deterministic under the Real-LLM hold; the interface is the
// execution seam the Real-LLM validation phase will later plug into — under
// explicit Authority confirmation only.
type Provider interface {
	// Key is the declared provider identity (provenance, never authority).
	Key() string
	// Version is the declared provider version.
	Version() string
	// Posture is the disclosed execution posture of the provider.
	Posture() string
	// Execute produces the provider's structured nine-section document over
	// the declared request. The provider owns its content; the runtime
	// validates it (RS-10) and never rewrites it.
	Execute(req ProviderRequest) (ProviderOutput, error)
}

// ProviderExecution is the RS-9 condition: one declared provider execution
// over the pinned intent and admitted estate, with its validated
// Understanding Result. A condition, never a record.
type ProviderExecution struct {
	ProviderKey     string
	ProviderVersion string
	Posture         string
	// GoalDigest / StrategyDigest / WorkingSetDigest pin the intent and
	// estate the execution ran over — the execution is valid for this
	// lineage only (RAT-D-I2).
	GoalDigest       string
	StrategyDigest   string
	WorkingSetDigest string
	// RequestedBy / ExecutedBy / KnowledgeState are the DP-ID-E attribution
	// and R-2 replay pin inherited from the resolved intent.
	RequestedBy    string
	ExecutedBy     string
	KnowledgeState string
	// Result is the validated RS-10 Understanding Result.
	Result *UnderstandingResult
	// Digest is the canonical execution digest (deterministic, UR-F3).
	Digest string
}

// Carriage renders the execution into the mapping carried into a
// Understanding Event through understandingevent.WithUnderstandingProvider —
// the ratified carriage boundary. The carriage preserves provider provenance
// (RAT-D-G3) and pins the validated result; it names no governance-decision
// surface.
func (x *ProviderExecution) Carriage() map[string]any {
	return map[string]any{
		"Provider Key":       x.ProviderKey,
		"Provider Version":   x.ProviderVersion,
		"Posture":            x.Posture,
		"Goal Digest":        x.GoalDigest,
		"Strategy Digest":    x.StrategyDigest,
		"Working Set Digest": x.WorkingSetDigest,
		"Result Digest":      x.Result.Digest,
		"Validation Outcome": x.Result.ValidationOutcome,
		"Requested By":       x.RequestedBy,
		"Executed By":        x.ExecutedBy,
		"Knowledge State":    x.KnowledgeState,
		"Digest":             x.Digest,
	}
}

// ExecuteProvider executes a declared provider over the pinned generation
// intent and admitted estate, and validates the emitted document into the
// RS-10 Understanding Result.
//
// Refusals (all typed ET-1, fail-closed):
//
//   - nil provider or nil request components — RS-9 consumes RS-7/RS-8/RS-4
//     exactly as produced (RAT-D-I2); nothing is defaulted or re-derived.
//   - undeclared provider identity or posture — an anonymous provider is a
//     DP-ID-C/DG-08 violation and is refused.
//   - a failing provider — the typed error propagates as a disclosed
//     failure; nothing is fabricated over it (RAT-D-D3 lineage).
//   - an invalid provider document — RS-10 validation refusals (schema,
//     vocabulary, anchoring, ordinals, reserved governance keys).
func ExecuteProvider(p Provider, req ProviderRequest) (*ProviderExecution, error) {
	if p == nil {
		return nil, store.ET1("provider", "", "Provider",
			"provider execution requires a declared provider — no anonymous execution exists (DG-08 DP-ID-C)")
	}
	if req.Goal == nil || req.Strategy == nil || req.WorkingSet == nil {
		return nil, store.ET1("provider", "", "Request",
			"provider execution requires the resolved RS-7 goal, the resolved RS-8 strategy and the RS-4 working set — RS-9 consumes the pinned intent and admitted estate exactly as produced (DG-10; RAT-D-I2)")
	}
	if req.Goal.Digest == "" || req.Strategy.Digest == "" || req.WorkingSet.Digest == "" {
		return nil, store.ET1("provider", "", "Lineage",
			"the generation intent and estate carry incomplete lineage digests — provider execution runs over pinned lineage only")
	}
	if !trimNonEmpty(p.Key()) || !trimNonEmpty(p.Version()) {
		return nil, store.ET1("provider", "", "Identity",
			"the declared provider carries no identity — provider identity is mandatory provenance (DG-08 DP-ID-C), never authority")
	}
	if !trimNonEmpty(p.Posture()) {
		return nil, store.ET1("provider", "", "Posture",
			"the declared provider carries no disclosed execution posture — the posture is the audit surface of the execution")
	}

	out, err := p.Execute(req)
	if err != nil {
		return nil, err
	}
	result, err := ValidateUnderstandingResult(out, req.Strategy, req.Goal, req.WorkingSet)
	if err != nil {
		return nil, err
	}

	x := &ProviderExecution{
		ProviderKey:      p.Key(),
		ProviderVersion:  p.Version(),
		Posture:          p.Posture(),
		GoalDigest:       req.Goal.Digest,
		StrategyDigest:   req.Strategy.Digest,
		WorkingSetDigest: req.WorkingSet.Digest,
		RequestedBy:      req.Goal.RequestedBy,
		ExecutedBy:       req.Goal.ExecutedBy,
		KnowledgeState:   req.Goal.KnowledgeState,
		Result:           result,
	}
	x.Digest = providerExecutionDigest(x)
	return x, nil
}

// CarryProviderExecution carries a provider execution into a Understanding
// Event through the ratified constructor (provider provenance, result pin
// and validation outcome — RAT-D-G3).
func CarryProviderExecution(e gen.UnderstandingEvent, x *ProviderExecution) (gen.UnderstandingEvent, error) {
	if x == nil || x.Result == nil {
		return gen.UnderstandingEvent{}, store.ET1("carry-provider", "", "Provider Execution",
			"no provider execution is carried — RS-9 must execute a provider before its execution can enter a Understanding Event (DG-10; RAT-D-G3)")
	}
	return understandingevent.WithUnderstandingProvider(e, x.Carriage())
}

// providerExecutionDigest derives the canonical execution digest: a SHA-256
// over the declared provider identity and posture, the pinned lineage, the
// attribution and the validated result digest — deterministic,
// wall-clock-free (UR-F3).
func providerExecutionDigest(x *ProviderExecution) string {
	h := sha256.New()
	writeDigestLine(h, "provider-key", x.ProviderKey)
	writeDigestLine(h, "provider-version", x.ProviderVersion)
	writeDigestLine(h, "posture", x.Posture)
	writeDigestLine(h, "goal-digest", x.GoalDigest)
	writeDigestLine(h, "strategy-digest", x.StrategyDigest)
	writeDigestLine(h, "working-set-digest", x.WorkingSetDigest)
	writeDigestLine(h, "requested-by", x.RequestedBy)
	writeDigestLine(h, "executed-by", x.ExecutedBy)
	writeDigestLine(h, "knowledge-state", x.KnowledgeState)
	writeDigestLine(h, "result-digest", x.Result.Digest)
	return hex.EncodeToString(h.Sum(nil))
}
