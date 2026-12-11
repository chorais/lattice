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
	"strconv"

	"github.com/chorais/lattice/internal/confidence"
	gen "github.com/chorais/lattice/internal/contract/gen"
	dereference "github.com/chorais/lattice/internal/dereference"
	"github.com/chorais/lattice/internal/lens"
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
	// Evidence carries the D-4 dereference evidence (AUTHORITY-ECOS-F-17-WS-G-
	// SERVICE-REALISATION-DESIGN-04-DISPOSITION-01 §4; IMPLEMENTATION-04 D4-I1/
	// D4-I2/D4-I3): the materialised assertion and relationship blocks that
	// entered understanding formation, sealed by the dereference manifest. A
	// nil Evidence is the identity-only formation posture of record (Impl-03;
	// CF-SYN-1 before-state) — every recorded digest invariant executes there
	// byte-identically (RL1 §11 additive-nil protection). CF-SYN-1 closure:
	// the runtime shall answer "what does the understanding actually
	// understand?" through dereferenced knowledge content rather than only
	// identifiers.
	Evidence *dereference.Evidence
}

// DeterministicProvider is an optional provider capability (DESIGN-04
// D04-A4; IMPLEMENTATION-04 ADDENDUM-02 §11): a provider that declares
// deterministic execution participates in Tier R1 replay (re-execution with
// byte-identity expectation). A provider that does not implement this
// interface is treated as non-deterministic — the fail-safe default — and
// participates in Tier R2 witnessed-request replay only. No provider is
// required to be deterministic to participate in R2.
type DeterministicProvider interface {
	Deterministic() bool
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
	// LensVocabularies is LV-1 (RL-1, AUTHORITY-ECOS-F-16-LRV2-LENS-
	// REALISATION-01-RL1): the declared lens vocabulary carriage — one entry
	// per vocabulary-carrying lens in the declared chain, resolved at binding
	// time from the FA-LENS records of record by lens.ResolveVocabulary (the
	// runtime placement D-L1; internal/lens owns lens vocabulary semantics).
	// Every entry and term is consumed exactly as declared, in declared order,
	// never repaired, re-ordered or de-duplicated. Absent or empty means the
	// execution carries no lens vocabulary: the conditioned derivation then
	// stays byte-identical to every recorded PC-02 conditioned run (RL1 §11
	// architecture protection — present conditioning without lens vocabulary
	// is unchanged).
	LensVocabularies []lens.LensVocabulary
	// LensConditionings is LV-2 (RL-2, AUTHORITY-ECOS-F-16-LRV2-LENS-
	// REALISATION-02): the declared lens conditioning carriage — one entry
	// per vocabulary-carrying lens in the declared chain, resolved at binding
	// time from the FA-LENS records of record by lens.ResolveConditioning (the
	// runtime placement, beside the RL-1 D-L1 vocabulary resolution). Every
	// entry is the canonical projection of the declared lens record consumed
	// exactly as declared, in declared order, never repaired, re-ordered or
	// de-duplicated. Absent or empty means the execution carries no lens
	// conditioning: the conditioned derivation then stays byte-identical to
	// every recorded run (RL1 §11 architecture protection — present
	// conditioning without lens conditioning is unchanged).
	LensConditionings []lens.LensConditioning
	// PerspectiveSet is MPV-1 (MPV-RL-1A/1B, AUTHORITY-ECOS-F-16-MPV-RL-1):
	// the declared perspective set carriage — multiple declared perspectives
	// simultaneously conditioning ONE understanding formation. Every member is
	// consumed exactly as declared, in declared order, never repaired,
	// re-ordered or de-duplicated. Absent or empty means the execution is not a
	// multi-perspective formation: the conditioned derivation then stays
	// byte-identical to every recorded single-perspective run (RL1 §11
	// architecture protection carried forward — present conditioning without a
	// perspective set is unchanged). A set combined with a non-empty
	// DeclaredPerspective is the mixed posture and is refused everywhere — no
	// implicit composition exists (MPV-RL-1 §5).
	PerspectiveSet []PerspectiveCarriage
	// ConflictStrategy is MPV-2 (MPV-RL-1 §4/§5): the declared conflict
	// strategy of the perspective set — how competing perspective intentions
	// are resolved. It is declared, never defaulted: an empty strategy on a
	// non-empty set is refused everywhere ("no implicit conflict behaviour
	// permitted"). The default-of-record posture is "visibility" but it must
	// be explicitly declared (MPV-RL-1 §5). Vocabulary and postures of record:
	// ConflictStrategyVocabulary / ConflictStrategyPosture.
	ConflictStrategy string
}

// PerspectiveCarriage is one declared member of a multi-perspective
// conditioning set (MPV-RL-1A): a declared perspective name, its declared
// explanation (consumed verbatim, never derived) and its declared weight. A
// Weight of 0 means no declared weight — lawful under every strategy except
// "weighted", which requires every member to declare a positive weight.
type PerspectiveCarriage struct {
	Name        string
	Explanation string
	Weight      float64
}

// ConflictStrategyVocabulary is the closed conflict-strategy vocabulary of
// record (MPV-RL-1 §4): five declared strategies. No implicit conflict
// behaviour exists — every strategy is explicitly declared and its posture is
// disclosed through ConflictStrategyPosture.
var ConflictStrategyVocabulary = []string{"priority", "weighted", "ordered", "visibility", "hybrid"}

// ConflictStrategyMember reports membership in the conflict-strategy
// vocabulary of record (MPV-RL-1 §5). Unknown strategies are refused, never
// coerced.
func ConflictStrategyMember(strategy string) bool {
	for _, s := range ConflictStrategyVocabulary {
		if s == strategy {
			return true
		}
	}
	return false
}

// ConflictStrategyPosture is the disclosed explanatory posture of each
// declared conflict strategy of record (MPV-RL-1 §5 mandatory determination:
// which strategies exist, which posture each carries). Unknown strategies
// disclose an absence — the caller is responsible for membership validation.
func ConflictStrategyPosture(strategy string) string {
	switch strategy {
	case "priority":
		return "first declared-order match wins; overridden matches disclosed"
	case "weighted":
		return "weight-ranked, declared-order tie-break"
	case "ordered":
		return "declared-order precedence; A→B is not B→A"
	case "visibility":
		return "all matches attributed, no winner selected (default-of-record posture, explicitly declared)"
	case "hybrid":
		return "weight-ranked, equal-weight ties resolve to visibility"
	default:
		return "(undeclared strategy)"
	}
}

// conditioned reports whether the request carries the conditioned execution
// posture — a declared single perspective (PC-02) or a declared perspective
// set (MPV-RL-1). Zero-value structs are unconditioned (defensive: a non-nil
// Conditioning with neither a declared perspective nor a declared set is
// refused by providers).
func (c *Conditioning) conditioned() bool {
	return c != nil && (c.DeclaredPerspective != "" || len(c.PerspectiveSet) > 0)
}

// MultiPerspective reports whether the conditioning carries the
// multi-perspective formation posture of record (MPV-RL-1): a declared
// perspective set without a declared single perspective. A set combined with
// a declared single perspective is the mixed posture — refused everywhere
// (MixedPosture), never composed implicitly.
func (c *Conditioning) MultiPerspective() bool {
	return c != nil && c.DeclaredPerspective == "" && len(c.PerspectiveSet) > 0
}

// MixedPosture reports whether the conditioning illegally combines a declared
// single perspective with a declared perspective set — a fail-closed refusal
// everywhere (ET-1: no implicit composition; MPV-RL-1 §5).
func (c *Conditioning) MixedPosture() bool {
	return c != nil && c.DeclaredPerspective != "" && len(c.PerspectiveSet) > 0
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
	// LensConditioningDigest is LV-2 (RL-2): the canonical digest of the
	// declared lens conditioning carriage of this execution. Empty — and
	// carriage-free — for every execution without lens conditioning, so the
	// unconditioned and vocabulary-only postures of record stay byte-identical
	// (RL1 §11 protection; no invariant shift).
	LensConditioningDigest string
	// PerspectiveSetDigest is MPV-1 (MPV-RL-1A/1B): the canonical digest of
	// the declared perspective set conditioning of this execution — members,
	// explanations, weights and the declared conflict strategy, in declared
	// order. Empty — and carriage-free — for every execution without a
	// declared perspective set, so the unconditioned, single-perspective and
	// lens-conditioned postures of record stay byte-identical (RL1 §11
	// protection; no invariant shift).
	PerspectiveSetDigest string
	// EvidenceDigest is the D-4 dereference manifest digest (IMPLEMENTATION-04
	// D4-I3): the canonical digest of the dereference evidence — the exact
	// content that entered formation. Empty — and carriage-free — for every
	// execution under the identity-only posture of record, so every recorded
	// digest invariant stays byte-identical (RL1 §11 additive-nil protection;
	// no invariant shift).
	EvidenceDigest string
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
	carriage := map[string]any{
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
	// RL-2 (LV-2): the lens conditioning digest is disclosed only when carried
	// — the unconditioned and vocabulary-only carriages of record are
	// unchanged (no invariant shift; RL1 §11 protection).
	if x.LensConditioningDigest != "" {
		carriage["Lens Conditioning Digest"] = x.LensConditioningDigest
	}
	// MPV-RL-1: the perspective set digest is disclosed only when carried —
	// every posture of record without a declared perspective set is unchanged
	// (no invariant shift; RL1 §11 protection carried forward).
	if x.PerspectiveSetDigest != "" {
		carriage["Perspective Set Digest"] = x.PerspectiveSetDigest
	}
	// D-4 (IMPLEMENTATION-04 D4-I3): the dereference evidence digest is
	// disclosed only when carried — every identity-only execution of record is
	// unchanged (no invariant shift; RL1 §11 additive-nil protection).
	if x.EvidenceDigest != "" {
		carriage["Evidence Digest"] = x.EvidenceDigest
	}
	return carriage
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
	// RL-2 (LV-2): the declared lens conditioning carriage enters the
	// execution of record only when present — an execution without lens
	// conditioning carries no conditioning digest at all, so the unconditioned
	// and vocabulary-only postures of record stay byte-identical (RL1 §11
	// protection; no invariant shift).
	if req.Conditioning != nil && len(req.Conditioning.LensConditionings) > 0 {
		x.LensConditioningDigest = lens.ConditioningDigest(req.Conditioning.LensConditionings)
	}
	// MPV-RL-1: the declared perspective set conditioning enters the execution
	// of record only when present — an execution without a declared set carries
	// no set digest at all, so the unconditioned, single-perspective and
	// lens-conditioned postures of record stay byte-identical (RL1 §11
	// protection; no invariant shift).
	if req.Conditioning != nil && len(req.Conditioning.PerspectiveSet) > 0 {
		x.PerspectiveSetDigest = PerspectiveSetConditioningDigest(req.Conditioning.PerspectiveSet, req.Conditioning.ConflictStrategy)
	}
	// D-4 (IMPLEMENTATION-04 D4-I3): the dereference evidence digest enters the
	// execution of record only when dereferenced content is carried — an
	// identity-only execution carries no evidence digest at all, so every
	// recorded posture of record stays byte-identical (RL1 §11 additive-nil
	// protection; no invariant shift). TD-D04-I2: every projected artefact is
	// already stamped with revision pin and content digest inside the evidence
	// manifest sealed by this digest.
	if req.Evidence != nil {
		x.EvidenceDigest = req.Evidence.Digest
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
	// RL-2 (LV-2): the lens conditioning digest enters the execution digest
	// only when present — the unconditioned and vocabulary-only postures of
	// record digest byte-identically (no invariant shift; RL1 §11 protection).
	if x.LensConditioningDigest != "" {
		writeDigestLine(h, "lens-conditioning-digest", x.LensConditioningDigest)
	}
	// MPV-RL-1: the perspective set digest enters the execution digest only
	// when present — the postures of record without a declared set digest
	// byte-identically (no invariant shift; RL1 §11 protection).
	if x.PerspectiveSetDigest != "" {
		writeDigestLine(h, "perspective-set-digest", x.PerspectiveSetDigest)
	}
	// D-4 (IMPLEMENTATION-04 D4-I3): the evidence digest enters the execution
	// digest only when present — the identity-only postures of record digest
	// byte-identically (no invariant shift; RL1 §11 additive-nil protection).
	if x.EvidenceDigest != "" {
		writeDigestLine(h, "evidence-digest", x.EvidenceDigest)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// PerspectiveSetConditioningDigest derives the canonical perspective-set
// conditioning digest (MPV-RL-1A/1B): a SHA-256 over every declared member in
// declared order — name, explanation and weight — followed by the declared
// conflict strategy. Deterministic, wall-clock-free (UR-F3), pure and
// error-free: the digest is a function of the declared set and strategy alone,
// mirroring lens.ConditioningDigest style. Determinism here is what makes
// perspective-set ordering replayable: A→B and B→A digest differently
// (MPV-RL-1D).
func PerspectiveSetConditioningDigest(set []PerspectiveCarriage, strategy string) string {
	h := sha256.New()
	for _, m := range set {
		writeDigestLine(h, "perspective-set-member", m.Name)
		writeDigestLine(h, "perspective-explanation", m.Explanation)
		writeDigestLine(h, "perspective-weight", strconv.FormatFloat(m.Weight, 'f', -1, 64))
	}
	writeDigestLine(h, "conflict-strategy", strategy)
	return hex.EncodeToString(h.Sum(nil))
}
