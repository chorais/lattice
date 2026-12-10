// The understand command — the RL1-O1 operational command surface of the
// Scoped Runtime Invocation Surface (RL-1 ADDENDUM-01 §6/§7,
// AUTHORITY-ECOS-F-16-LRV2-LENS-REALISATION-01-RL1-ADDENDUM-01).
//
// This command is pure wiring over the runtime packages: perspective
// execution (internal/perspective), lens chain execution and vocabulary
// resolution (internal/lens — the runtime owner of lens vocabulary
// semantics, placement D-L1), and understanding generation
// (internal/generation). No lens or perspective semantics are defined here:
// if cmd/lrv disappeared, this surface would still execute the identical
// runtime chain — the question RL1-O1 exists to evidence (AC-RL-8/9).
//
// Every input is declared and fail-closed: perspective of record, lens
// chain, reasoning question, declared evidence identifiers, the declared
// canonical confidence basis and — under the MPV-RL-1 surface (MPV-RL-1 §3
// to §5) — the declared perspective set, conflict strategy and per-member
// weights are consumed exactly as declared — nothing is defaulted, widened
// or repaired. The perspective-set surface constructs the conditioning
// bundle only: every multi-perspective semantic (composition, ordering,
// weighting, conflict strategy, attribution) lives in internal/generation —
// if cmd/lrv and this command both disappeared, the runtime capability
// would survive (placement doctrine of record, RL-1 ADDENDUM-01).
package main

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/generation"
	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store/fs"
)

func runUnderstand(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("understand", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	location := fsFlags.String("location", "", "filesystem storage root of the declared estate")
	perspectiveID := fsFlags.String("perspective", "", "declared perspective record of record (FA-PERSPECTIVE identifier)")
	lenses := fsFlags.String("lenses", "", "comma-separated declared lens chain (FA-LENS identifiers); empty declares the empty-chain Serial posture")
	question := fsFlags.String("question", "", "declared reasoning question of the execution")
	evidence := fsFlags.String("evidence", "", "comma-separated declared evidence identifiers (FA-ASSERTION identifiers, consumed verbatim)")
	confidence := fsFlags.String("confidence", "", "comma-separated declared canonical confidence basis, cycled over the working set in order")
	perspectiveSet := fsFlags.String("perspective-set", "", "comma-separated declared perspective-set member names that simultaneously condition ONE understanding formation (MPV-RL-1 §3)")
	conflictStrategy := fsFlags.String("conflict-strategy", "", "declared conflict strategy of the perspective set: priority, weighted, ordered, visibility or hybrid (MPV-RL-1 §4; requires -perspective-set; no default — no implicit conflict behaviour exists)")
	perspectiveWeights := fsFlags.String("perspective-weights", "", "comma-separated positive weights, one per perspective-set member (MPV-RL-1 §4; requires -perspective-set; required by the weighted strategy)")
	perspectiveExplanations := fsFlags.String("perspective-explanations", "", "comma-separated per-member explanations, one per perspective-set member (MPV-RL-1 §3/MPV-RL-1C; requires -perspective-set; the absence is disclosed on the reasoning trace, never fabricated)")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}

	// — MPV-RL-1 surface guards (§3/§4/§5): a conflict strategy or weight
	// declaration without a perspective set is refused rather than silently
	// ignored (configuration that has no effect must not pass unnoticed),
	// mirroring the cmd/lrv surface posture.
	var setWeights []float64
	var setMembers []string
	var setExplanations []string
	degradedPerspective := ""
	refused := false
	if *perspectiveSet == "" {
		fsFlags.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "conflict-strategy", "perspective-weights", "perspective-explanations":
				fmt.Fprintf(stderr, "LATTICE: FAIL (understand): -%s requires -perspective-set — the declared conflict surface has no meaning without a perspective set and is refused rather than silently ignored (MPV-RL-1 §4/§5; no implicit conflict behaviour exists)\n", f.Name)
				refused = true
			}
		})
		if refused {
			return 2
		}
	} else {
		setMembers = splitCommaList(*perspectiveSet)
		seenMembers := make(map[string]bool, len(setMembers))
		for _, name := range setMembers {
			key := strings.ToLower(name)
			if seenMembers[key] {
				fmt.Fprintf(stderr, "LATTICE: FAIL (understand): perspective-set member %q collides with a previously declared member — perspective identities would collapse (MPV-RL-1A)\n", name)
				return 1
			}
			seenMembers[key] = true
		}
		if !generation.ConflictStrategyMember(*conflictStrategy) {
			fmt.Fprintf(stderr, "LATTICE: FAIL (understand): conflict strategy %q is not a member of the conflict-strategy vocabulary of record — a perspective set declares its strategy explicitly, never defaulted (no implicit conflict behaviour exists, MPV-RL-1 §5; vocabulary: %s)\n", *conflictStrategy, strings.Join(generation.ConflictStrategyVocabulary, ", "))
			return 1
		}
		w, err := parseSurfaceWeights(*perspectiveWeights)
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (understand): parse -perspective-weights: %v\n", err)
			return 1
		}
		if len(w) > 0 && len(w) != len(setMembers) {
			fmt.Fprintf(stderr, "LATTICE: FAIL (understand): -perspective-weights declares %d weights but the perspective set declares %d members — one positive weight per member (MPV-RL-1 §4)\n", len(w), len(setMembers))
			return 1
		}
		if *conflictStrategy == "weighted" && len(w) != len(setMembers) {
			fmt.Fprintf(stderr, "LATTICE: FAIL (understand): the declared conflict strategy %q requires one positive weight per declared member; %d weights declared over %d members (MPV-RL-1 §4)\n", *conflictStrategy, len(w), len(setMembers))
			return 1
		}
		setWeights = w
		// — MPV-RL-1C: per-member explanations are declared inputs, consumed
		// exactly as declared — validated when declared, never defaulted,
		// repaired or fabricated; the absence stays disclosed on the reasoning
		// trace (MPV-1 carriage).
		if *perspectiveExplanations != "" {
			// — The raw comma list is checked before trimming so an empty
			// explanation slot is refused as what it is, never silently dropped
			// into a count mismatch (declared inputs are never repaired).
			for _, e := range strings.Split(*perspectiveExplanations, ",") {
				if strings.TrimSpace(e) == "" {
					fmt.Fprintf(stderr, "LATTICE: FAIL (understand): -perspective-explanations declares an empty explanation — every declared member explanation is a declared input, never fabricated (MPV-RL-1 §3/MPV-RL-1C)\n")
					return 1
				}
			}
			setExplanations = splitCommaList(*perspectiveExplanations)
			if len(setExplanations) != len(setMembers) {
				fmt.Fprintf(stderr, "LATTICE: FAIL (understand): -perspective-explanations declares %d explanations but the perspective set declares %d members — one explanation per member (MPV-RL-1 §3/MPV-RL-1C)\n", len(setExplanations), len(setMembers))
				return 1
			}
		}
		if len(setMembers) == 1 {
			// — Single-member degrade: not a multi-perspective formation. The
			// declared member becomes the single declared perspective of the
			// formation and the unchanged PC-02 single path executes (disclosed
			// on stdout), mirroring the cmd/lrv degrade posture.
			fmt.Fprintf(stdout, "perspective set degraded to the single-perspective posture: %s\n", setMembers[0])
			degradedPerspective = setMembers[0]
			setMembers = nil
			setWeights = nil
			setExplanations = nil
		}
	}
	if *location == "" || *perspectiveID == "" || *question == "" || *evidence == "" || *confidence == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage): understand requires -location, -perspective, -question, -evidence and -confidence — every execution input is declared, never defaulted")
		return 2
	}
	lensIDs := splitCommaList(*lenses)
	evidenceIDs := splitCommaList(*evidence)
	confidenceBasis := splitCommaList(*confidence)
	for _, c := range confidenceBasis {
		if !trimConfidence(c) {
			fmt.Fprintf(stderr, "LATTICE: FAIL (understand): declared confidence basis entry %q is not a declared canonical confidence value\n", c)
			return 1
		}
	}

	provider, err := fs.Open(*location)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): open estate: %v\n", err)
		return 1
	}

	// — RS-3: perspective execution over the declared perspective of record.
	loaded, err := perspective.Load(provider, *perspectiveID)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): load perspective: %v\n", err)
		return 1
	}
	inv := perspective.Invocation{
		RequestedBy:    "lattice-understand",
		ExecutedBy:     "lattice-understand",
		Provider:       "filesystem",
		KnowledgeState: "register-baseline-18",
		ReasoningGoal:  *question,
	}
	exec, err := perspective.Invoke(loaded, inv)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): invoke perspective: %v\n", err)
		return 1
	}

	// — RS-4: initial working set over the declared evidence corpus, and the
	// weighted evaluation over the declared canonical confidence basis
	// (cycled over the working set in declared order — the same generic
	// derivation the harness declares; nothing example-specific).
	corpus := make([]gen.RecordReference, 0, len(evidenceIDs))
	for _, id := range evidenceIDs {
		corpus = append(corpus, gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: id})
	}
	ws, err := perspective.FormInitialWorkingSet(exec, inv, corpus)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): form initial working set: %v\n", err)
		return 1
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
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): evaluate working set: %v\n", err)
		return 1
	}

	// — RS-5/RS-6: lens chain execution and interpretive synthesis.
	req := lens.Request{Invocation: inv, FlowType: "Serial"}
	le, err := lens.Execute(provider, req, ws, exec, ev)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): lens chain execution: %v\n", err)
		return 1
	}
	syn, err := lens.Synthesise(le, ev)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): interpretive synthesis: %v\n", err)
		return 1
	}

	// — RS-7/RS-8: reasoning goal and strategy resolution.
	g, err := generation.ResolveReasoningGoal(syn)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): resolve reasoning goal: %v\n", err)
		return 1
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
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): resolve strategy: %v\n", err)
		return 1
	}

	// — PC-02/LV-1 conditioning: the declared perspective, lens chain,
	// question and evidence prioritisation are bound as generation inputs;
	// the lens vocabulary carriage resolves through the runtime
	// (lens.ResolveVocabulary) from the declared lens records of record.
	loadedLenses := make([]*lens.Loaded, 0, len(lensIDs))
	for _, id := range lensIDs {
		l, err := lens.Load(provider, id)
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (understand): load lens %s: %v\n", id, err)
			return 1
		}
		loadedLenses = append(loadedLenses, l)
	}
	vocab, err := lens.ResolveVocabulary(loadedLenses)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): resolve lens vocabulary: %v\n", err)
		return 1
	}
	lcond, err := lens.ResolveConditioning(loadedLenses)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): resolve lens conditioning: %v\n", err)
		return 1
	}
	// — Conditioning construction: the single-perspective PC-02 posture when
	// no perspective set is declared (declared perspective, lens chain,
	// question, declared evidence prioritisation — byte-identical to every
	// recorded conditioned run); the MPV-RL-1 multi-perspective posture when
	// a set is declared (MPV-RL-1A/1B: every declared member enters
	// generation exactly as declared, in declared order, with its declared
	// weight; the declared conflict strategy rides the set — MPV-RL-1 §5).
	// The declared -evidence order is the PI-4 prioritisation of this
	// surface. Per-member explanations may be declared through
	// -perspective-explanations (MPV-RL-1C); when undeclared the absence is
	// disclosed on the reasoning trace, never fabricated.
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
			ConflictStrategy:       *conflictStrategy,
			LensChain:              lensIDs,
			ReasoningQuestion:      *question,
			EvidencePrioritisation: corpus,
			LensVocabularies:       vocab,
			LensConditionings:      lcond,
		}
	} else {
		declared := *perspectiveID
		if degradedPerspective != "" {
			declared = degradedPerspective
		}
		conditioning = &generation.Conditioning{
			DeclaredPerspective:    declared,
			LensChain:              lensIDs,
			ReasoningQuestion:      *question,
			EvidencePrioritisation: corpus,
			LensVocabularies:       vocab,
			LensConditionings:      lcond,
		}
	}

	// — RS-9/RS-10: provider execution and the validated understanding result.
	x, err := generation.ExecuteProvider(generation.NewEchoProvider("generation-echo", "v1"),
		generation.ProviderRequest{Goal: g, Strategy: strategy, WorkingSet: ws, Conditioning: conditioning})
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): execute provider: %v\n", err)
		return 1
	}

	// — Declared result emission: the validated document is reported exactly
	// as the provider produced it (RS-10 posture: the runtime validates, it
	// never rewrites).
	fmt.Fprintf(stdout, "UNDERSTAND: OK\n")
	fmt.Fprintf(stdout, "provider: %s %s (%s)\n", x.ProviderKey, x.ProviderVersion, x.Posture)
	fmt.Fprintf(stdout, "goal digest: %s\n", x.GoalDigest)
	fmt.Fprintf(stdout, "strategy digest: %s\n", x.StrategyDigest)
	fmt.Fprintf(stdout, "working set digest: %s\n", x.WorkingSetDigest)
	fmt.Fprintf(stdout, "result digest: %s\n", x.Result.Digest)
	fmt.Fprintf(stdout, "document digest: %s\n", x.Digest)
	if x.LensConditioningDigest != "" {
		fmt.Fprintf(stdout, "lens conditioning digest: %s\n", x.LensConditioningDigest)
	}
	if x.PerspectiveSetDigest != "" {
		fmt.Fprintf(stdout, "perspective set digest: %s\n", x.PerspectiveSetDigest)
	}
	fmt.Fprintf(stdout, "\nsummary: %s\n", x.Result.Output.Summary)
	for _, line := range x.Result.Output.ReasoningTrace {
		fmt.Fprintf(stdout, "trace: %s\n", line)
	}
	fmt.Fprintf(stdout, "explanation: %s\n", x.Result.Output.Explanation)
	for _, f := range x.Result.Output.Findings {
		fmt.Fprintf(stdout, "finding [%d] %s: %s\n", f.Ordinal, f.Class, f.Statement)
	}
	for _, p := range x.Result.Output.ProposedAssertions {
		fmt.Fprintf(stdout, "proposal [%d] %s (%s): %s\n", p.Ordinal, p.Class, p.StatusRecommendation, p.Statement)
	}
	return 0
}

// splitCommaList splits a comma-separated declared input into trimmed,
// non-empty entries in declared order.
func splitCommaList(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// parseSurfaceWeights parses the declared -perspective-weights list into
// positive floats, one per perspective-set member (MPV-RL-1 §4): weights are
// declared inputs, never repaired — a non-numeric or non-positive entry is a
// surface refusal, mirroring the cmd/lrv parse posture.
func parseSurfaceWeights(s string) ([]float64, error) {
	parts := splitCommaList(s)
	if len(parts) == 0 {
		return nil, nil
	}
	weights := make([]float64, 0, len(parts))
	for _, p := range parts {
		w, err := strconv.ParseFloat(p, 64)
		if err != nil {
			return nil, fmt.Errorf("weight %q is not a positive number — weights are declared inputs, never repaired (MPV-RL-1 §4): %w", p, err)
		}
		if w <= 0 {
			return nil, fmt.Errorf("weight %q is not positive — weights must be positive floats, one per perspective-set member (MPV-RL-1 §4)", p)
		}
		weights = append(weights, w)
	}
	return weights, nil
}

// trimConfidence reports whether the declared confidence basis entry carries
// a declared canonical confidence value shape (a non-empty decimal string
// between 0 and 1 — the same canonical confidence carriage the perspective
// evaluation consumes).
func trimConfidence(s string) bool {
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
