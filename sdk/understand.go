// Understanding Execution SDK surface (approved OUTCOME-B capabilities:
// Understanding Execution, Executor Pattern).
//
// This file is a faithful, byte-identical facade over the accepted
// understanding pipeline — perspective execution (RS-3), initial working
// set formation and weighted evaluation (RS-4), lens chain execution and
// interpretive synthesis (RS-5/RS-6), reasoning goal and strategy resolution
// (RS-7/RS-8), conditioning construction (PC-02/LV-1 and the MPV-RL-1
// multi-perspective posture) and provider execution (RS-9/RS-10). It
// mirrors the CLI understand surface exactly: same guards in the same
// order, same declared-input posture (nothing defaulted, widened or
// repaired), same attribution values, same filesystem-only provider
// posture. Any divergence would be an RG-1/RG-2 rollback gate.
//
// Conditioning semantics live in internal/generation and internal/lens —
// the SDK constructs the conditioning bundle only and never defines or
// alters a multi-perspective semantic (SDK-C5 conditioning gate).
package sdk

import (
	"fmt"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/dereference"
	"github.com/chorais/lattice/internal/generation"
	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store/fs"
)

// UnderstandRequest declares one understanding execution. Every input is
// declared and fail-closed: nothing is defaulted, widened or repaired.
type UnderstandRequest struct {
	// Location is the filesystem storage root of the declared estate. The
	// understand surface is filesystem-only with CLI parity (the SDK
	// executes the deterministic echo provider of record — the CLI
	// understand surface's declared default — so AT-1 digests remain
	// byte-identical); do not generalise.
	Location string
	// Perspective is the declared perspective record of record
	// (FA-PERSPECTIVE identifier).
	Perspective string
	// Lenses is the declared lens chain (FA-LENS identifiers); empty
	// declares the empty-chain Serial posture.
	Lenses []string
	// Question is the declared reasoning question.
	Question string
	// Evidence is the declared evidence identifiers (FA-ASSERTION
	// identifiers, consumed verbatim in declared order).
	Evidence []string
	// Confidence is the declared canonical confidence basis, cycled over
	// the working set in declared order.
	Confidence []string
	// PerspectiveSet is the declared perspective-set member names that
	// simultaneously condition ONE understanding formation (MPV-RL-1 §3).
	PerspectiveSet []string
	// ConflictStrategy is the declared conflict strategy: priority,
	// weighted, ordered, visibility or hybrid (MPV-RL-1 §4; requires a
	// perspective set; no default — no implicit conflict behaviour exists).
	ConflictStrategy string
	// PerspectiveWeights is the declared positive weights, one per
	// perspective-set member (MPV-RL-1 §4; required by the weighted
	// strategy).
	PerspectiveWeights []float64
	// PerspectiveExplanations is the declared per-member explanations, one
	// per perspective-set member (MPV-RL-1 §3/MPV-RL-1C; the absence is
	// disclosed on the reasoning trace, never fabricated).
	PerspectiveExplanations []string
}

// UnderstandFinding mirrors one finding of the understanding output.
type UnderstandFinding struct {
	Ordinal   int
	Class     string
	Statement string
}

// UnderstandProposal mirrors one proposed assertion of the understanding
// output.
type UnderstandProposal struct {
	Ordinal              int
	Class                string
	StatusRecommendation string
	Statement            string
}

// UnderstandResult mirrors the validated understanding execution outcome.
// Digests are byte-identical to the CLI execution of the same declaration
// (AT-1 functional equivalence, AT-2 replay determinism).
type UnderstandResult struct {
	ProviderKey            string
	ProviderVersion        string
	Posture                string
	GoalDigest             string
	StrategyDigest         string
	WorkingSetDigest       string
	ResultDigest           string
	DocumentDigest         string
	LensConditioningDigest string
	PerspectiveSetDigest   string
	// RequestIdentityDigest is the TD-SYN-7A request-identity digest of the
	// materialised provider request of record (IMPLEMENTATION-04 MR-1;
	// additive disclosure, byte-identical to the CLI surface).
	RequestIdentityDigest string
	// DereferenceCarriage is the additive dereference-carriage disclosure
	// exactly as the CLI surface emits it: what content entered formation
	// (D4-I3) — or the disclosed identity-only posture when no corpus is
	// declared (never a silent absence).
	DereferenceCarriage string
	// DegradedTo records the single-member degrade posture: when a
	// perspective set declares exactly one member, the member becomes the
	// single declared perspective and the unchanged PC-02 single path
	// executes. Empty when no degrade occurred.
	DegradedTo string
	// Disclosure carries the degrade disclosure (surfaced, never silent).
	Disclosure  string
	Summary     string
	Trace       []string
	Findings    []UnderstandFinding
	Proposals   []UnderstandProposal
	Explanation string
}

// splitList mirrors the CLI comma-list semantics over declared slices:
// entries are trimmed and empty entries are dropped, in declared order.
func splitList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, p := range in {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// confidenceShape mirrors the CLI declared-confidence-value check: a
// non-empty decimal string.
func confidenceShape(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}
	for _, r := range s {
		if (r < '0' || r > '9') && r != '.' {
			return false
		}
	}
	return true
}

// Understand executes one declared understanding formation through the
// accepted runtime pipeline. The function is package-level (no session):
// the CLI understand surface opens only the filesystem provider, and the
// SDK mirrors that posture exactly.
func Understand(req UnderstandRequest) (UnderstandResult, error) {
	// — MPV-RL-1 surface guards (§3/§4/§5): a conflict strategy or weight
	// or explanation declaration without a perspective set is refused
	// rather than silently ignored (configuration that has no effect must
	// not pass unnoticed). The SDK receives slices, so "declared" is a
	// non-empty declaration (the CLI empty-string set flag has no SDK
	// counterpart to distinguish).
	var setWeights []float64
	var setMembers []string
	var setExplanations []string
	degradedPerspective := ""
	if len(req.PerspectiveSet) == 0 {
		if req.ConflictStrategy != "" {
			return UnderstandResult{}, fmt.Errorf("sdk: understand: conflict-strategy requires perspective-set — the declared conflict surface has no meaning without a perspective set and is refused rather than silently ignored (MPV-RL-1 §4/§5; no implicit conflict behaviour exists)")
		}
		if len(req.PerspectiveWeights) > 0 {
			return UnderstandResult{}, fmt.Errorf("sdk: understand: perspective-weights requires perspective-set — the declared conflict surface has no meaning without a perspective set and is refused rather than silently ignored (MPV-RL-1 §4/§5; no implicit conflict behaviour exists)")
		}
		if len(req.PerspectiveExplanations) > 0 {
			return UnderstandResult{}, fmt.Errorf("sdk: understand: perspective-explanations requires perspective-set — the declared conflict surface has no meaning without a perspective set and is refused rather than silently ignored (MPV-RL-1 §4/§5; no implicit conflict behaviour exists)")
		}
	} else {
		setMembers = splitList(req.PerspectiveSet)
		seenMembers := make(map[string]bool, len(setMembers))
		for _, name := range setMembers {
			key := strings.ToLower(name)
			if seenMembers[key] {
				return UnderstandResult{}, fmt.Errorf("sdk: understand: perspective-set member %q collides with a previously declared member — perspective identities would collapse (MPV-RL-1A)", name)
			}
			seenMembers[key] = true
		}
		if !generation.ConflictStrategyMember(req.ConflictStrategy) {
			return UnderstandResult{}, fmt.Errorf("sdk: understand: conflict strategy %q is not a member of the conflict-strategy vocabulary of record — a perspective set declares its strategy explicitly, never defaulted (no implicit conflict behaviour exists, MPV-RL-1 §5; vocabulary: %s)", req.ConflictStrategy, strings.Join(generation.ConflictStrategyVocabulary, ", "))
		}
		// — Declared weights are validated exactly as the CLI parses them:
		// positive floats, one per member (MPV-RL-1 §4); weights are
		// declared inputs, never repaired.
		for _, w := range req.PerspectiveWeights {
			if w <= 0 {
				return UnderstandResult{}, fmt.Errorf("sdk: understand: weight %s is not positive — weights must be positive floats, one per perspective-set member (MPV-RL-1 §4)", strconv.FormatFloat(w, 'f', -1, 64))
			}
		}
		setWeights = req.PerspectiveWeights
		if len(setWeights) > 0 && len(setWeights) != len(setMembers) {
			return UnderstandResult{}, fmt.Errorf("sdk: understand: perspective-weights declares %d weights but the perspective set declares %d members — one positive weight per member (MPV-RL-1 §4)", len(setWeights), len(setMembers))
		}
		if req.ConflictStrategy == "weighted" && len(setWeights) != len(setMembers) {
			return UnderstandResult{}, fmt.Errorf("sdk: understand: the declared conflict strategy %q requires one positive weight per declared member; %d weights declared over %d members (MPV-RL-1 §4)", req.ConflictStrategy, len(setWeights), len(setMembers))
		}
		// — MPV-RL-1C: per-member explanations are declared inputs,
		// validated when declared, never defaulted, repaired or fabricated;
		// the absence stays disclosed on the reasoning trace. An
		// empty-string entry is the empty-slot case: refused as what it is,
		// never silently dropped into a count mismatch.
		for _, e := range req.PerspectiveExplanations {
			if strings.TrimSpace(e) == "" {
				return UnderstandResult{}, fmt.Errorf("sdk: understand: perspective-explanations declares an empty explanation — every declared member explanation is a declared input, never fabricated (MPV-RL-1 §3/MPV-RL-1C)")
			}
		}
		if len(req.PerspectiveExplanations) > 0 {
			setExplanations = splitList(req.PerspectiveExplanations)
			if len(setExplanations) != len(setMembers) {
				return UnderstandResult{}, fmt.Errorf("sdk: understand: perspective-explanations declares %d explanations but the perspective set declares %d members — one explanation per member (MPV-RL-1 §3/MPV-RL-1C)", len(setExplanations), len(setMembers))
			}
		}
		if len(setMembers) == 1 {
			// — Single-member degrade: not a multi-perspective formation.
			// The declared member becomes the single declared perspective
			// of the formation and the unchanged PC-02 single path executes
			// (disclosed, never silent).
			degradedPerspective = setMembers[0]
			setMembers = nil
			setWeights = nil
			setExplanations = nil
		}
	}
	if req.Location == "" || req.Perspective == "" || req.Question == "" || len(req.Evidence) == 0 || len(req.Confidence) == 0 {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: location, perspective, question, evidence and confidence are required — every execution input is declared, never defaulted")
	}
	lensIDs := splitList(req.Lenses)
	evidenceIDs := splitList(req.Evidence)
	confidenceBasis := splitList(req.Confidence)
	for _, c := range confidenceBasis {
		if !confidenceShape(c) {
			return UnderstandResult{}, fmt.Errorf("sdk: understand: declared confidence basis entry %q is not a declared canonical confidence value", c)
		}
	}

	provider, err := fs.Open(req.Location)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: open estate: %w", err)
	}

	// — RS-3: perspective execution over the declared perspective of record.
	loaded, err := perspective.Load(provider, req.Perspective)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: load perspective: %w", err)
	}
	inv := perspective.Invocation{
		RequestedBy:    "lattice-understand",
		ExecutedBy:     "lattice-understand",
		Provider:       "filesystem",
		KnowledgeState: "register-baseline-18",
		ReasoningGoal:  req.Question,
	}
	exec, err := perspective.Invoke(loaded, inv)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: invoke perspective: %w", err)
	}

	// — RS-4: initial working set over the declared evidence corpus, and the
	// weighted evaluation over the declared canonical confidence basis
	// (cycled over the working set in declared order).
	corpus := make([]gen.RecordReference, 0, len(evidenceIDs))
	for _, id := range evidenceIDs {
		corpus = append(corpus, gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: id})
	}
	ws, err := perspective.FormInitialWorkingSet(exec, inv, corpus)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: form initial working set: %w", err)
	}
	canonical := make([]perspective.CanonicalConfidence, 0, len(ws.Items))
	for i, item := range ws.Items {
		canonical = append(canonical, perspective.CanonicalConfidence{
			Reference:  item.Reference,
			Confidence: confidenceBasis[i%len(confidenceBasis)],
		})
	}
	ev, err := perspective.EvaluateWorkingSet(ws, exec, canonical)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: evaluate working set: %w", err)
	}

	// — RS-5/RS-6: lens chain execution and interpretive synthesis.
	lreq := lens.Request{Invocation: inv, FlowType: "Serial"}
	le, err := lens.Execute(provider, lreq, ws, exec, ev)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: lens chain execution: %w", err)
	}
	syn, err := lens.Synthesise(le, ev)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: interpretive synthesis: %w", err)
	}

	// — RS-7/RS-8: reasoning goal and strategy resolution.
	g, err := generation.ResolveReasoningGoal(syn)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: resolve reasoning goal: %w", err)
	}
	decl := generation.StrategyDeclaration{
		ID:            "lattice-operational-strategy",
		Version:       "v1",
		SchemaVersion: generation.URSchemaVersion,
		Vocabularies: generation.StrategyVocabularies{
			FindingClasses:              []string{"Structural", "Procedural", "Anomaly"},
			ProposalClasses:             []string{"Primary", "Supporting"},
			StatusRecommendationClasses: []string{"Adopt", "Hold", "Discard"},
			RelationshipTypes:           []string{"Supports", "Contradicts"},
		},
	}
	strategy, err := generation.ResolveStrategy(g, decl)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: resolve strategy: %w", err)
	}

	// — PC-02/LV-1 conditioning: the declared perspective, lens chain,
	// question and evidence prioritisation are bound as generation inputs;
	// the lens vocabulary carriage resolves through the runtime.
	loadedLenses := make([]*lens.Loaded, 0, len(lensIDs))
	for _, id := range lensIDs {
		l, err := lens.Load(provider, id)
		if err != nil {
			return UnderstandResult{}, fmt.Errorf("sdk: understand: load lens %s: %w", id, err)
		}
		loadedLenses = append(loadedLenses, l)
	}
	vocab, err := lens.ResolveVocabulary(loadedLenses)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: resolve lens vocabulary: %w", err)
	}
	lcond, err := lens.ResolveConditioning(loadedLenses)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: resolve lens conditioning: %w", err)
	}
	// — Conditioning construction: the single-perspective PC-02 posture when
	// no perspective set is declared (byte-identical to every recorded
	// conditioned run); the MPV-RL-1 multi-perspective posture when a set
	// is declared (every declared member enters generation exactly as
	// declared, in declared order, with its declared weight; the declared
	// conflict strategy rides the set — MPV-RL-1 §5). The declared evidence
	// order is the PI-4 prioritisation of this surface.
	var conditioning *generation.Conditioning
	if len(setMembers) > 0 {
		carriage := make([]generation.PerspectiveCarriage, 0, len(setMembers))
		for i, name := range setMembers {
			var weight float64
			if i < len(setWeights) {
				weight = setWeights[i]
			}
			c := generation.PerspectiveCarriage{
				Name:   name,
				Weight: weight,
			}
			if i < len(setExplanations) {
				c.Explanation = setExplanations[i]
			}
			carriage = append(carriage, c)
		}
		conditioning = &generation.Conditioning{
			PerspectiveSet:         carriage,
			ConflictStrategy:       req.ConflictStrategy,
			LensChain:              lensIDs,
			ReasoningQuestion:      req.Question,
			EvidencePrioritisation: corpus,
			LensVocabularies:       vocab,
			LensConditionings:      lcond,
		}
	} else {
		declared := req.Perspective
		if degradedPerspective != "" {
			declared = degradedPerspective
		}
		conditioning = &generation.Conditioning{
			DeclaredPerspective:    declared,
			LensChain:              lensIDs,
			ReasoningQuestion:      req.Question,
			EvidencePrioritisation: corpus,
			LensVocabularies:       vocab,
			LensConditionings:      lcond,
		}
	}

	// — D4-I3 dereference resolution over the declared corpus (DP-1
	// dereference-and-project), byte-identical to the CLI core of record:
	// the manifest records exactly what content entered formation, a phantom
	// or mixed-class declaration refuses typed, and nothing is widened
	// beyond the declared corpus. The declared corpus is non-empty by the
	// required-input guard above.
	deref, err := dereference.Resolve(provider, corpus)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: dereference: %w", err)
	}

	// — RS-9/RS-10: provider execution and the validated understanding result
	// over the deterministic echo provider of record; the dereference
	// evidence rides the request additively, and the materialised provider
	// request (MR-1) is rendered and digest-stamped BEFORE execution — a
	// render failure refuses the formation rather than digesting an empty
	// render (RequestIdentityDigest returns "" on render error).
	preq := generation.ProviderRequest{Goal: g, Strategy: strategy, WorkingSet: ws, Conditioning: conditioning, Evidence: deref}
	if _, rerr := generation.RenderRequest(preq); rerr != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: render materialised request: %w", rerr)
	}
	reqDigest := generation.RequestIdentityDigest(preq)
	x, err := generation.ExecuteProvider(generation.NewEchoProvider("generation-echo", "v1"), preq)
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: execute provider: %w", err)
	}
	if err != nil {
		return UnderstandResult{}, fmt.Errorf("sdk: understand: execute provider: %w", err)
	}

	// — Declared result mapping: the validated outcome is reported exactly
	// as the provider produced it (RS-10 posture: the runtime validates, it
	// never rewrites).
	out := UnderstandResult{
		ProviderKey:            x.ProviderKey,
		ProviderVersion:        x.ProviderVersion,
		Posture:                x.Posture,
		GoalDigest:             x.GoalDigest,
		StrategyDigest:         x.StrategyDigest,
		WorkingSetDigest:       x.WorkingSetDigest,
		ResultDigest:           x.Result.Digest,
		DocumentDigest:         x.Digest,
		LensConditioningDigest: x.LensConditioningDigest,
		PerspectiveSetDigest:   x.PerspectiveSetDigest,
		RequestIdentityDigest:  reqDigest,
		DereferenceCarriage:    fmt.Sprintf("dereference: %d assertion blocks, %d relationship blocks, %d exclusions (manifest digest %s)", len(deref.Manifest.Assertions), len(deref.Manifest.Relationships), len(deref.Manifest.Exclusions), deref.Digest),
		Summary:                x.Result.Output.Summary,
		Explanation:            x.Result.Output.Explanation,
	}
	if degradedPerspective != "" {
		out.DegradedTo = degradedPerspective
		out.Disclosure = fmt.Sprintf("perspective set degraded to the single-perspective posture: %s", degradedPerspective)
	}
	out.Trace = append(out.Trace, x.Result.Output.ReasoningTrace...)
	for _, f := range x.Result.Output.Findings {
		out.Findings = append(out.Findings, UnderstandFinding{
			Ordinal:   f.Ordinal,
			Class:     f.Class,
			Statement: f.Statement,
		})
	}
	for _, p := range x.Result.Output.ProposedAssertions {
		out.Proposals = append(out.Proposals, UnderstandProposal{
			Ordinal:              p.Ordinal,
			Class:                p.Class,
			StatusRecommendation: p.StatusRecommendation,
			Statement:            p.Statement,
		})
	}
	return out, nil
}
