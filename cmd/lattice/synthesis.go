// synthesis.go — the Synthesis Service CLI surface
// (AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-03).
//
// The Synthesis Service is the Understanding Stewardship service of the
// Knowledge Fabric (ratified ownership model, WSG-SYN-ALL_DELIVERABLES): it
// owns Understanding Formation, Understanding Results, Understanding
// Candidates, Understanding Signals, Engram Candidate Construction,
// Understanding Provenance and the Governance Handoff — and nothing else.
// This surface is pure wiring over the realised internal/synthesis package
// (the RS-3..RS-15 stewardship chain): every input is declared and
// fail-closed, nothing is defaulted, widened or repaired, and the estate is
// only ever read (persistence is Lattice's, preservation Iceberg's,
// admissibility the Governance Framework's — TD-SYN-5/6; ENG-4/ENG-5).
//
// Surface determinations of record (ratified design, WSG-SYN-ALL_DELIVERABLES
// §9): 'understand' remains the canonical understanding-execution surface,
// unchanged; 'synthesise' and 'condition' are DO-NOT-CREATE surfaces (they
// would violate accepted ownership and SDK-boundary principles);
// 'compare'/'explain'/'refresh' are future surface candidates requiring
// definition acts — they are refused here, never implemented speculatively.
//
// Replay posture: the surface replays the produced formation through
// internal/synthesis.Replay before reporting it — the replay report rides
// the output, so every emitted formation carries its own zero-divergence
// evidence (TD-SYN-7; ADDENDUM-01 §2).
package main

import (
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/generation"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/synaptic"
	"github.com/chorais/lattice/internal/synthesis"
	"github.com/chorais/lattice/internal/tension"
	"github.com/chorais/lattice/internal/understandingevent"
)

func runSynthesis(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return synthesisUsage(stderr)
	}
	switch args[0] {
	case "run":
		return runSynthesisRun(args[1:], stdout, stderr)
	case "compare", "explain", "refresh":
		fmt.Fprintf(stderr, "LATTICE: FAIL (usage): 'synthesis %s' is a future surface candidate requiring a definition act (WSG-SYN5; no definition act is recorded for it) — the realised Synthesis Service surface is 'lattice synthesis run'\n", args[0])
		return synthesisUsage(stderr)
	case "synthesise", "condition":
		fmt.Fprintf(stderr, "LATTICE: FAIL (usage): 'synthesis %s' is a DO-NOT-CREATE surface — ratified design determination (WSG-SYN-ALL_DELIVERABLES §9): creating it would violate accepted ownership and SDK-boundary principles\n", args[0])
		return synthesisUsage(stderr)
	default:
		fmt.Fprintf(stderr, "LATTICE: FAIL (usage) — unknown synthesis subcommand %q\n", args[0])
		return synthesisUsage(stderr)
	}
}

func synthesisUsage(stderr io.Writer) int {
	fmt.Fprintln(stderr, `LATTICE: FAIL (usage)
usage:
  lattice synthesis run -location L -perspective ID -question Q -evidence IDS -confidence VALUES [-lenses IDS] [-perspective-set M ...] [-tension]   (synthesis understanding-stewardship surface, IMPLEMENTATION-03)
surfaces of record:
  lattice understand   — the canonical understanding-execution surface (RL1-O1), unchanged
  synthesis synthesise / condition — DO-NOT-CREATE (ratified design determination)
  synthesis compare / explain / refresh — future surface candidates requiring definition acts`)
	return 2
}

// runSynthesisRun realises one declared Synthesis Service execution: the
// flags, guards and declared-input discipline mirror the understand command
// of record verbatim (the same MPV-RL-1 surface guards, the same declared
// canonical confidence basis, the same FA-ASSERTION corpus discipline) — the
// formation then runs through the Synthesis Service chain
// (internal/synthesis.Formulate) and the produced condition is replayed
// (internal/synthesis.Replay) before reporting.
func runSynthesisRun(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("synthesis run", flag.ContinueOnError)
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
	tensionDisclosure := fsFlags.Bool("tension", false, "disclose derived relationship tension as advisory context (TI-5A): assessments are derived read-only over the estate's relationship graph and disclosed after the replay report — informational only, never a decision input (ADR-0160; TDI-PD-5)")
	if err := fsFlags.Parse(args); err != nil {
		return 2
	}

	// — MPV-RL-1 surface guards (§3/§4/§5), verbatim with the understand
	// command of record: a conflict strategy or weight declaration without a
	// perspective set is refused rather than silently ignored.
	var setWeights []float64
	var setMembers []string
	var setExplanations []string
	degradedPerspective := ""
	refused := false
	if *perspectiveSet == "" {
		fsFlags.Visit(func(f *flag.Flag) {
			switch f.Name {
			case "conflict-strategy", "perspective-weights", "perspective-explanations":
				fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): -%s requires -perspective-set — the declared conflict surface has no meaning without a perspective set and is refused rather than silently ignored (MPV-RL-1 §4/§5; no implicit conflict behaviour exists)\n", f.Name)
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
				fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): perspective-set member %q collides with a previously declared member — perspective identities would collapse (MPV-RL-1A)\n", name)
				return 1
			}
			seenMembers[key] = true
		}
		if !generation.ConflictStrategyMember(*conflictStrategy) {
			fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): conflict strategy %q is not a member of the conflict-strategy vocabulary of record — a perspective set declares its strategy explicitly, never defaulted (no implicit conflict behaviour exists, MPV-RL-1 §5; vocabulary: %s)\n", *conflictStrategy, strings.Join(generation.ConflictStrategyVocabulary, ", "))
			return 1
		}
		w, err := parseSurfaceWeights(*perspectiveWeights)
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): parse -perspective-weights: %v\n", err)
			return 1
		}
		if len(w) > 0 && len(w) != len(setMembers) {
			fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): -perspective-weights declares %d weights but the perspective set declares %d members — one positive weight per member (MPV-RL-1 §4)\n", len(w), len(setMembers))
			return 1
		}
		if *conflictStrategy == "weighted" && len(w) != len(setMembers) {
			fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): the declared conflict strategy %q requires one positive weight per declared member; %d weights declared over %d members (MPV-RL-1 §4)\n", *conflictStrategy, len(w), len(setMembers))
			return 1
		}
		setWeights = w
		if *perspectiveExplanations != "" {
			for _, e := range strings.Split(*perspectiveExplanations, ",") {
				if strings.TrimSpace(e) == "" {
					fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): -perspective-explanations declares an empty explanation — every declared member explanation is a declared input, never fabricated (MPV-RL-1 §3/MPV-RL-1C)\n")
					return 1
				}
			}
			setExplanations = splitCommaList(*perspectiveExplanations)
			if len(setExplanations) != len(setMembers) {
				fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): -perspective-explanations declares %d explanations but the perspective set declares %d members — one explanation per member (MPV-RL-1 §3/MPV-RL-1C)\n", len(setExplanations), len(setMembers))
				return 1
			}
		}
		if len(setMembers) == 1 {
			fmt.Fprintf(stdout, "perspective set degraded to the single-perspective posture: %s\n", setMembers[0])
			degradedPerspective = setMembers[0]
			setMembers = nil
			setWeights = nil
			setExplanations = nil
		}
	}
	if *location == "" || *perspectiveID == "" || *question == "" || *evidence == "" || *confidence == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage): synthesis run requires -location, -perspective, -question, -evidence and -confidence — every execution input is declared, never defaulted")
		return 2
	}
	lensIDs := splitCommaList(*lenses)
	evidenceIDs := splitCommaList(*evidence)
	confidenceBasis := splitCommaList(*confidence)
	for _, c := range confidenceBasis {
		if !trimConfidence(c) {
			fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): declared confidence basis entry %q is not a declared canonical confidence value\n", c)
			return 1
		}
	}

	provider, err := fs.Open(*location)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): open estate: %v\n", err)
		return 1
	}

	// — TI-5A advisory tension disclosure: when declared, the relationship
	// tension assessments of record are derived read-only over the estate's
	// relationship graph and carried into the formation as context metadata.
	// The disclosure is advisory only: it participates in no corpus
	// selection, no weighting, no routing, no conditioning and no formation
	// behaviour — it may influence visibility, never decisions (PT-1..PT-6
	// prohibited materialisation forms; TDI-PD-5). A declared derivation
	// failure is refused, never silently dropped.
	var tensionContext []tension.TensionAssessment
	if *tensionDisclosure {
		tensionContext, err = synaptic.AssessRelationshipTension(provider)
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): tension derivation: %v\n", err)
			return 1
		}
	}

	// — The declared generation provider of record (D04-A4): the provider and
	// its determinism posture are declared, never assumed.
	genProvider, pcode := buildDeclaredProvider("synthesis run", *providerName, *ollamaURL, *ollamaModel, stderr)
	if pcode != 0 {
		return pcode
	}

	corpus := make([]gen.RecordReference, 0, len(evidenceIDs))
	for _, id := range evidenceIDs {
		corpus = append(corpus, gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: id})
	}
	f, err := synthesis.Formulate(provider, synthesis.Inputs{
		PerspectiveID:       *perspectiveID,
		LensIDs:             lensIDs,
		Question:            *question,
		Corpus:              corpus,
		ConfidenceBasis:     confidenceBasis,
		SetMembers:          setMembers,
		SetWeights:          setWeights,
		SetExplanations:     setExplanations,
		ConflictStrategy:    *conflictStrategy,
		DegradedPerspective: degradedPerspective,
		RequestedBy:         "lattice-synthesis",
		ExecutedBy:          "lattice-synthesis",
		Provider:            genProvider,
		TensionContext:      tensionContext,
	})
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): %v\n", err)
		return 1
	}

	if *materialisedOut != "" {
		if werr := writeMaterialisedEvidence(*materialisedOut, f.X, f.Deref, f.RequestRender, f.RequestDigest); werr != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): write materialised evidence: %v\n", werr)
			return 1
		}
	}
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): %v\n", err)
		return 1
	}

	// — Replay before report: the produced formation is re-derived through
	// the runtime replay semantics and the report rides the output — every
	// emitted formation carries its own zero-divergence evidence (TD-SYN-7).
	report, err := synthesis.Replay(f)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (synthesis run): replay: %v\n", err)
		return 1
	}

	x := f.X
	fmt.Fprintf(stdout, "SYNTHESIS: OK\n")
	fmt.Fprintf(stdout, "stewardship service: %s\n", synthesis.StewardshipService)
	fmt.Fprintf(stdout, "service realisation: %s\n", synthesis.ServiceRealisation)
	fmt.Fprintf(stdout, "realised chain: %s\n", synthesis.RealisedChain)
	fmt.Fprintf(stdout, "provider: %s %s (%s)\n", x.ProviderKey, x.ProviderVersion, x.Posture)
	fmt.Fprintf(stdout, "goal digest: %s\n", x.GoalDigest)
	fmt.Fprintf(stdout, "strategy digest: %s\n", x.StrategyDigest)
	fmt.Fprintf(stdout, "working set digest: %s\n", x.WorkingSetDigest)
	fmt.Fprintf(stdout, "result digest: %s\n", x.Result.Digest)
	fmt.Fprintf(stdout, "document digest: %s\n", x.Digest)
	// — IMPLEMENTATION-04 dereference carriage (D4-I3): what content entered
	// formation, disclosed additively — never silently assumed.
	emitDereferenceCarriage(stdout, "synthesis run", f.Deref, f.RequestDigest)
	if x.LensConditioningDigest != "" {
		fmt.Fprintf(stdout, "lens conditioning digest: %s\n", x.LensConditioningDigest)
	} else {
		fmt.Fprintf(stdout, "lens conditioning digest: absent (disclosed absence — no declared lens conditioning entered formation)\n")
	}
	if x.PerspectiveSetDigest != "" {
		fmt.Fprintf(stdout, "perspective set digest: %s\n", x.PerspectiveSetDigest)
	}

	fmt.Fprintf(stdout, "\nsummary: %s\n", x.Result.Output.Summary)
	for _, line := range x.Result.Output.ReasoningTrace {
		fmt.Fprintf(stdout, "trace: %s\n", line)
	}
	fmt.Fprintf(stdout, "explanation: %s\n", x.Result.Output.Explanation)
	for _, fd := range x.Result.Output.Findings {
		fmt.Fprintf(stdout, "finding [%d] %s: %s\n", fd.Ordinal, fd.Class, fd.Statement)
	}
	for _, p := range x.Result.Output.ProposedAssertions {
		fmt.Fprintf(stdout, "proposal [%d] %s (%s): %s\n", p.Ordinal, p.Class, p.StatusRecommendation, p.Statement)
	}

	// — RS-12 Understanding Event carriage (SYN-X4): the constructed event
	// identity and its declared carriages and disclosed absences.
	fmt.Fprintf(stdout, "\nunderstanding event: %s\n", f.EventID)
	if f.Event.DrivingPerspective != nil {
		fmt.Fprintf(stdout, "driving perspective: %s/%s\n", f.Event.DrivingPerspective.TargetClass, f.Event.DrivingPerspective.Identifier)
	}
	if len(f.Event.LensChain) == 0 {
		fmt.Fprintf(stdout, "lens chain: empty (disclosed empty-chain posture — no lens was declared)\n")
	} else {
		for _, entry := range f.Event.LensChain {
			fmt.Fprintf(stdout, "lens chain entry: %v\n", entry)
		}
	}
	if len(f.Event.InputKnowledge) == 0 {
		fmt.Fprintf(stdout, "input knowledge: empty (disclosed — no declared corpus references)\n")
	} else {
		for _, r := range f.Event.InputKnowledge {
			fmt.Fprintf(stdout, "input knowledge: %s/%s\n", r.TargetClass, r.Identifier)
		}
	}
	if len(f.Event.SignalCarriage) == 0 {
		fmt.Fprintf(stdout, "signal carriage: empty (disclosed absence — no stimulus source exists at this surface; signals are never fabricated)\n")
	}
	if len(f.Event.Attribution) == 0 {
		fmt.Fprintf(stdout, "attribution: lineage attribution requested-by/executed-by lattice-synthesis; reviewed-by/approved-by NOT carried — the Synthesis Service does not review or approve (disclosed absence; TD-SYN-4)\n")
	}
	for _, k := range []string{"Stewardship Service", "Service Realisation", "Realised Chain"} {
		fmt.Fprintf(stdout, "provenance: %s=%v\n", k, f.Event.Provenance[k])
	}
	if !understandingevent.IsCompleted(f.Event) {
		fmt.Fprintf(stdout, "completion: not completed (constructed, never completed — the completion boundary M-B4-4 is reached only through the runtime Complete surface)\n")
	}

	// — RS-11..RS-15 estate condition (SYN-X5/X6): the proposal, candidate,
	// Engram Candidate and governance handoff digests and the disclosed
	// governance boundaries.
	fmt.Fprintf(stdout, "\nproposal estate digest: %s\n", f.E.Digest)
	fmt.Fprintf(stdout, "candidate estate digest: %s\n", f.C.Digest)
	fmt.Fprintf(stdout, "engram candidate digest: %s\n", f.EC.Digest)
	fmt.Fprintf(stdout, "engram candidate governance boundary: %s\n", f.EC.GovernanceBoundary)
	fmt.Fprintf(stdout, "candidate estate governance boundary: %s\n", f.C.GovernanceBoundary)
	fmt.Fprintf(stdout, "governance handoff digest: %s\n", f.H.Digest)
	fmt.Fprintf(stdout, "handoff pins: engram candidate %s; understanding event %s (RS-15 carries, never decides)\n", f.H.EngramDigest, f.H.UnderstandingEvent)
	fmt.Fprintf(stdout, "lineage pins: result %s; goal %s; strategy %s; working set %s (EI-5/GI-3 — one lineage throughout)\n",
		f.EC.ResultDigest, f.EC.GoalDigest, f.EC.StrategyDigest, f.EC.WorkingSetDigest)

	for _, p := range f.E.Proposals {
		ords := make([]string, 0, len(p.EvidenceOrdinals))
		for _, o := range p.EvidenceOrdinals {
			ords = append(ords, strconv.Itoa(o))
		}
		fmt.Fprintf(stdout, "derived assertion proposal [%d] %s (%s): %s (evidence ordinals: %s)\n",
			p.Ordinal, p.Class, p.StatusRecommendation, p.Statement, strings.Join(ords, ","))
	}
	// — ENG-6 candidate audit carriage: every candidate renders its content,
	// status, lineage event, producer attribution, conditioning carriages and
	// verbatim-quoted evidence anchors.
	for _, c := range f.C.Candidates {
		fmt.Fprintf(stdout, "derived assertion candidate [%d] %s: %s\n", c.Ordinal, c.Status, c.Content)
		fmt.Fprintf(stdout, "  lineage: understanding event %s; produced-by %s\n", c.Lineage.UnderstandingEvent, c.Lineage.ProducedBy)
		if c.LensConditioningDigest != "" {
			fmt.Fprintf(stdout, "  conditioning: lens %s; perspective set %s\n", c.LensConditioningDigest, c.PerspectiveSetDigest)
		} else {
			fmt.Fprintf(stdout, "  conditioning: absent (disclosed — no declared lens/perspective conditioning carried)\n")
		}
		for _, er := range c.Lineage.EvidenceReferences {
			fmt.Fprintf(stdout, "  evidence [%d]: %s/%s — %q\n", er.Ordinal, er.Reference.TargetClass, er.Reference.Identifier, er.Quote)
		}
	}

	// — Replay report (TD-SYN-7).
	for _, s := range report.Stages {
		if s.Match {
			fmt.Fprintf(stdout, "replay %s: match (pinned %s)\n", s.Stage, s.Pinned)
		} else {
			fmt.Fprintf(stdout, "replay %s: DIVERGENCE (pinned %s, replayed %s) — %s\n", s.Stage, s.Pinned, s.Replay, s.Detail)
		}
	}
	if report.Complete() {
		fmt.Fprintf(stdout, "replay: complete — zero divergence (TD-SYN-7)\n")
	} else {
		fmt.Fprintf(stdout, "replay: INCOMPLETE — divergence of record, never repaired (TD-SYN-7)\n")
	}

	// — TI-5A advisory tension disclosure: emitted only when declared
	// (silent by default — the default output stays byte-identical, TIT-16).
	// The block is presentational and post-formation: it can alter nothing.
	if *tensionDisclosure {
		if len(f.TensionContext) == 0 {
			fmt.Fprintf(stdout, "\ntension context: empty (disclosed absence — no relationship tension assessment stands over the estate's relationship graph; nothing is fabricated)\n")
		} else {
			fmt.Fprintf(stdout, "\nTENSION CONTEXT (advisory disclosure — informational only, never a decision input; ADR-0160 / TI-5A / TDI-PD-5)\n")
			for _, a := range f.TensionContext {
				fmt.Fprintf(stdout, "scope: %s\n", a.Scope)
				fmt.Fprintf(stdout, "assessment: %s\n", a.Band)
				if len(a.Drivers) == 0 {
					fmt.Fprintf(stdout, "drivers: none disclosed\n")
				} else {
					for _, d := range a.Drivers {
						fmt.Fprintf(stdout, "driver: %s\n", d)
					}
				}
			}
			fmt.Fprintf(stdout, "advisory status: informational only\n")
		}
	}

	fmt.Fprintf(stdout, "estate writes: none — the Synthesis Service wrote nothing to the estate (TD-SYN-5; ENG-4/ENG-5: persistence is Lattice's, preservation Iceberg's)\n")
	return 0
}
