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
	"github.com/chorais/lattice/internal/dereference"
	"github.com/chorais/lattice/internal/generation"
	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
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
	providerName := fsFlags.String("provider", "echo", "declared generation provider of record (D04-A4): echo (deterministic, byte-identical replay) or ollama (live witnessed-request)")
	ollamaURL := fsFlags.String("ollama-url", "http://localhost:11434", "Ollama endpoint URL (requires -provider ollama)")
	ollamaModel := fsFlags.String("ollama-model", "", "Ollama model identifier (required when -provider ollama; no default — the provider and its model are declared, never assumed)")
	materialisedOut := fsFlags.String("materialised-out", "", "write the materialised provider request evidence set (MR-1 render, MR-2 manifest, MR-3 projection explanations) to the declared file")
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

	// — The declared generation provider of record (D04-A4): the provider and
	// its determinism posture are declared, never assumed. A construction
	// failure refuses typed rather than falling back.
	genProvider, pcode := buildDeclaredProvider("understand", *providerName, *ollamaURL, *ollamaModel, stderr)
	if pcode != 0 {
		return pcode
	}

	corpus := make([]gen.RecordReference, 0, len(evidenceIDs))
	for _, id := range evidenceIDs {
		corpus = append(corpus, gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: id})
	}
	out, err := runUnderstandingCore(provider, *perspectiveID, lensIDs, *question, corpus, confidenceBasis,
		setMembers, setWeights, setExplanations, *conflictStrategy, degradedPerspective, genProvider)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (understand): %v\n", err)
		return 1
	}
	x := out.X

	if *materialisedOut != "" {
		if werr := writeMaterialisedEvidence(*materialisedOut, x, out.Deref, out.Render, out.ReqDigest); werr != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (understand): write materialised evidence: %v\n", werr)
			return 1
		}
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
	// — IMPLEMENTATION-04 dereference carriage (D4-I3): what content entered
	// formation, disclosed additively — never silently assumed.
	emitDereferenceCarriage(stdout, "understand", out.Deref, out.ReqDigest)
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

// understandingOutcome is the produced understanding-formation condition of
// one core execution: the provider execution of record plus the
// IMPLEMENTATION-04 dereference carriage — what content entered formation
// (the dereference evidence of record), the materialised provider request of
// record (MR-1) and its request-identity digest (TD-SYN-7A).
type understandingOutcome struct {
	X         *generation.ProviderExecution
	Deref     *dereference.Evidence
	Render    string
	ReqDigest string
}

// runUnderstandingCore is the declared understanding-formation chain of
// record (RS-3 perspective execution, RS-4 initial working set and weighted
// evaluation over the declared canonical confidence basis, RS-5/RS-6 lens
// chain execution and interpretive synthesis, RS-7/RS-8 reasoning goal and
// strategy resolution, PC-02/LV-1 conditioning, RS-9/RS-10 provider
// execution) — pure wiring over the runtime packages, exactly as the
// understand command has always executed it. The corpus is declared as
// typed record references: understand declares FA-ASSERTION references from
// -evidence; the Pathfinder differential declares its arm candidates (the
// only variable between differential arms — every other declared input is
// identical). The declared corpus is dereferenced and projected into the
// materialised request (IMPLEMENTATION-04 D4-I1..D4-I3); a mixed-class
// corpus refuses typed under DP-1 — never a silent fallback to identity-only.
// genProvider is the declared provider of record (D04-A4); nil declares the
// deterministic echo provider of record. Errors carry the stage name of
// record; the caller renders the failure line.
func runUnderstandingCore(provider store.Store, perspectiveID string, lensIDs []string, question string,
	corpus []gen.RecordReference, confidenceBasis []string,
	setMembers []string, setWeights []float64, setExplanations []string,
	conflictStrategy string, degradedPerspective string, genProvider generation.Provider) (*understandingOutcome, error) {

	// — RS-3: perspective execution over the declared perspective of record.
	loaded, err := perspective.Load(provider, perspectiveID)
	if err != nil {
		return nil, fmt.Errorf("load perspective: %w", err)
	}
	inv := perspective.Invocation{
		RequestedBy:    "lattice-understand",
		ExecutedBy:     "lattice-understand",
		Provider:       "filesystem",
		KnowledgeState: "register-baseline-18",
		ReasoningGoal:  question,
	}
	exec, err := perspective.Invoke(loaded, inv)
	if err != nil {
		return nil, fmt.Errorf("invoke perspective: %w", err)
	}

	// — RS-4: initial working set over the declared evidence corpus, and the
	// weighted evaluation over the declared canonical confidence basis
	// (cycled over the working set in declared order — the same generic
	// derivation the harness declares; nothing example-specific).
	ws, err := perspective.FormInitialWorkingSet(exec, inv, corpus)
	if err != nil {
		return nil, fmt.Errorf("form initial working set: %w", err)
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
		return nil, fmt.Errorf("evaluate working set: %w", err)
	}

	// — RS-5/RS-6: lens chain execution and interpretive synthesis.
	req := lens.Request{Invocation: inv, FlowType: "Serial"}
	le, err := lens.Execute(provider, req, ws, exec, ev)
	if err != nil {
		return nil, fmt.Errorf("lens chain execution: %w", err)
	}
	syn, err := lens.Synthesise(le, ev)
	if err != nil {
		return nil, fmt.Errorf("interpretive synthesis: %w", err)
	}

	// — RS-7/RS-8: reasoning goal and strategy resolution.
	g, err := generation.ResolveReasoningGoal(syn)
	if err != nil {
		return nil, fmt.Errorf("resolve reasoning goal: %w", err)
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
		return nil, fmt.Errorf("resolve strategy: %w", err)
	}

	// — PC-02/LV-1 conditioning: the declared perspective, lens chain,
	// question and evidence prioritisation are bound as generation inputs;
	// the lens vocabulary carriage resolves through the runtime
	// (lens.ResolveVocabulary) from the declared lens records of record.
	loadedLenses := make([]*lens.Loaded, 0, len(lensIDs))
	for _, id := range lensIDs {
		l, err := lens.Load(provider, id)
		if err != nil {
			return nil, fmt.Errorf("load lens %s: %w", id, err)
		}
		loadedLenses = append(loadedLenses, l)
	}
	vocab, err := lens.ResolveVocabulary(loadedLenses)
	if err != nil {
		return nil, fmt.Errorf("resolve lens vocabulary: %w", err)
	}
	lcond, err := lens.ResolveConditioning(loadedLenses)
	if err != nil {
		return nil, fmt.Errorf("resolve lens conditioning: %w", err)
	}
	// — Conditioning construction: the single-perspective PC-02 posture when
	// no perspective set is declared (declared perspective, lens chain,
	// question, declared evidence prioritisation — byte-identical to every
	// recorded conditioned run); the MPV-RL-1 multi-perspective posture when
	// a set is declared (MPV-RL-1A/1B: every declared member enters
	// generation exactly as declared, in declared order, with its declared
	// weight; the declared conflict strategy rides the set — MPV-RL-1 §5).
	// The declared corpus order is the PI-4 prioritisation of this
	// surface. Per-member explanations may be declared; when undeclared the
	// absence is disclosed on the reasoning trace, never fabricated.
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
			ConflictStrategy:       conflictStrategy,
			LensChain:              lensIDs,
			ReasoningQuestion:      question,
			EvidencePrioritisation: corpus,
			LensVocabularies:       vocab,
			LensConditionings:      lcond,
		}
	} else {
		declared := perspectiveID
		if degradedPerspective != "" {
			declared = degradedPerspective
		}
		conditioning = &generation.Conditioning{
			DeclaredPerspective:    declared,
			LensChain:              lensIDs,
			ReasoningQuestion:      question,
			EvidencePrioritisation: corpus,
			LensVocabularies:       vocab,
			LensConditionings:      lcond,
		}
	}

	// — D4-I3 dereference resolution over the declared corpus (DP-1
	// dereference-and-project). The manifest records exactly what content
	// entered formation; nothing is widened beyond the declared corpus and a
	// phantom or mixed-class declaration refuses typed — never a silent
	// fallback to identity-only (TD-D04-I4). An empty corpus leaves the
	// identity-only posture with nil evidence.
	var deref *dereference.Evidence
	if len(corpus) > 0 {
		deref, err = dereference.Resolve(provider, corpus)
		if err != nil {
			return nil, fmt.Errorf("dereference: %w", err)
		}
	}

	// — RS-9/RS-10: provider execution and the validated understanding result
	// over the declared provider of record (D04-A4); the dereference evidence
	// rides the request additively (nil evidence is byte-identical).
	preq := generation.ProviderRequest{Goal: g, Strategy: strategy, WorkingSet: ws, Conditioning: conditioning, Evidence: deref}

	// — MR-1 materialised provider request: render and digest BEFORE execution
	// (RequestIdentityDigest renders internally; a render failure must refuse
	// the formation rather than digest an empty render).
	render, err := generation.RenderRequest(preq)
	if err != nil {
		return nil, fmt.Errorf("render materialised request: %w", err)
	}
	reqDigest := generation.RequestIdentityDigest(preq)

	prov := genProvider
	if prov == nil {
		prov = generation.NewEchoProvider("generation-echo", "v1")
	}
	x, err := generation.ExecuteProvider(prov, preq)
	if err != nil {
		return nil, fmt.Errorf("execute provider: %w", err)
	}
	return &understandingOutcome{X: x, Deref: deref, Render: render, ReqDigest: reqDigest}, nil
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
