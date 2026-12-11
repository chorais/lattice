// Package synthesis — the Synthesis Service realisation
// (AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-03).
//
// Synthesis is the Understanding Stewardship service of the Knowledge Fabric
// (ratified ownership model, WSG-SYN-ALL_DELIVERABLES): it owns Understanding
// Formation, Understanding Results, Understanding Candidates, Understanding
// Signals, Engram Candidate Construction, Understanding Provenance and the
// Governance Handoff — and it owns nothing else. Persistence belongs to
// Lattice, preservation to Iceberg, admissibility to the Governance
// Framework: this package writes nothing to any estate and promotes nothing.
//
// The package is pure wiring over the runtime packages: the RS-3..RS-10
// understanding-formation chain (perspective execution, working set,
// evaluation, lens chain, interpretive synthesis, reasoning goal, strategy,
// conditioning, provider execution) exactly as the understand command of
// record executes it, followed by the RS-11..RS-15 generation chain
// (proposals, Understanding Event, candidates, Engram Candidate, governance
// handoff) exactly as the integration validation of record assembles it
// (internal/generation TestWSDExpandedIntegrationValidation). No new
// understanding semantics are introduced here: if this package disappeared,
// the runtime capability would survive unchanged.
//
// Stewardship identity (AC-SYN-1) is carried as provenance on every
// Understanding Event the service constructs. Attribution disclosure: the
// DP-ID-E Reviewed-By/Approved-By roles are NOT carried at this surface —
// the Synthesis Service does not review and does not approve, and fabricating
// governance roles would be a governance bypass (TD-SYN-4). The lineage
// attribution (Requested-By/Executed-By) rides the estates as produced by the
// chain. The completion boundary (M-B4-4) is likewise untouched: the event is
// constructed, never completed, mirroring the integration posture of record.
package synthesis

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	dereference "github.com/chorais/lattice/internal/dereference"
	"github.com/chorais/lattice/internal/generation"
	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/tension"
	"github.com/chorais/lattice/internal/understandingevent"

	gen "github.com/chorais/lattice/internal/contract/gen"
)

// Service identity of record (SYN-X1, AC-SYN-1): the stewardship role, the
// ratifying realisation act and the realised chain. These are identification
// facts about this package, carried as event provenance — never authority,
// never a governance surface.
const (
	StewardshipService = "Synthesis"
	ServiceRealisation = "AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-03"
	RealisedChain      = "RS-3..RS-15 understanding stewardship chain"
)

// operationalStrategyDeclaration is the declared operational strategy
// declaration of record — byte-identical to the declaration the understand
// command of record resolves (cmd/lattice understand.go, RS-8). It is carried
// here unchanged so the Synthesis Service surface exercises the identical
// strategy posture; the declaration is a fixed posture of the operational
// chain, not a per-run declared input.
func operationalStrategyDeclaration() generation.StrategyDeclaration {
	return generation.StrategyDeclaration{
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
}

// Inputs are the declared formation inputs of one Synthesis execution. Every
// field is a declared input consumed exactly as declared — nothing is
// defaulted, widened or repaired. RequestedBy/ExecutedBy are the DP-ID-E
// lineage attribution of the execution (the surface declares its own roles;
// the reviewed/approved roles are never carried — see the package comment).
type Inputs struct {
	PerspectiveID       string
	LensIDs             []string
	Question            string
	Corpus              []gen.RecordReference
	ConfidenceBasis     []string
	SetMembers          []string
	SetWeights          []float64
	SetExplanations     []string
	ConflictStrategy    string
	DegradedPerspective string
	RequestedBy         string
	ExecutedBy          string
	// TensionContext is the declared advisory tension carriage of the
	// execution (TI-5A, IMPLEMENTATION-05; ADR-0160): derived, recreatable
	// TensionAssessments disclosed as context metadata. It participates in NO
	// digest, NO replay stage, NO corpus selection, NO weighting, NO routing,
	// NO conditioning and NO formation behaviour of any kind — tension is an
	// advisory signal that may influence visibility but may not influence
	// decisions (TDI-PD-5; PT-1..PT-6 prohibited materialisation forms). The
	// carriage is disclosed at the surface; formation is invariant to it.
	TensionContext []tension.TensionAssessment
	// Provider is the declared generation provider of the execution
	// (D04-A4: the provider and its determinism posture are declared, never
	// assumed). A nil Provider declares the deterministic echo provider of
	// record — every recorded digest invariant of the identity-only posture
	// was produced there.
	Provider generation.Provider
}

// Formation is one realised Synthesis execution: the complete RS-3..RS-15
// chain condition, exposed for stewardship visibility (SYN-X1..X6). Every
// field is the produced runtime artefact exactly as the runtime packages
// produced it — nothing is re-derived, rewritten or promoted.
type Formation struct {
	// Inputs are the declared inputs the formation consumed (replay context).
	Inputs Inputs

	// RS-3..RS-10 formation chain.
	WS        *perspective.WorkingSet
	Exec      *perspective.Execution
	EV        *perspective.WeightedEvaluation
	Canonical []perspective.CanonicalConfidence
	G         *generation.ResolvedReasoningGoal
	S         *generation.ResolvedStrategy
	Req       *generation.ProviderRequest
	X         *generation.ProviderExecution

	// D-4 dereference carriage (IMPLEMENTATION-04 D4-I1..D4-I3): the
	// dereference evidence of record — what content entered formation — the
	// declared generation provider, the materialised provider request of
	// record (MR-1) and its request-identity digest (TD-SYN-7A). The digest
	// is cross-provider by construction: echo and live providers render the
	// identical request for an identical declared request.
	Provider      generation.Provider
	Deref         *dereference.Evidence
	RequestDigest string
	RequestRender string

	// TensionContext is the declared advisory tension carriage (TI-5A):
	// carried verbatim from Inputs and consumed by no digest, no replay
	// stage and no formation behaviour — disclosed at the surface, never
	// acted on (advisory signal; TDI-PD-5).
	TensionContext []tension.TensionAssessment

	// RS-11..RS-15 generation chain.
	EventID string
	E       *generation.ProposalEstate
	Event   gen.UnderstandingEvent
	C       *generation.CandidateEstate
	EC      *generation.EngramCandidate
	H       *generation.GovernanceHandoff
}

// EventIdentity derives the deterministic Understanding Event identity of a
// formation (VR-1 version identities of record): the identity is a
// deterministic function of the generation lineage — goal, strategy, working
// set and validated result digests. Identical declared inputs derive
// identical event identities; any lineage change derives a different
// identity. The retired placeholder identity (DP-UE-F) is unreachable by
// construction.
func EventIdentity(g *generation.ResolvedReasoningGoal, s *generation.ResolvedStrategy,
	ws *perspective.WorkingSet, x *generation.ProviderExecution) string {
	sum := sha256.Sum256([]byte("goal=" + g.Digest +
		"|strategy=" + s.Digest +
		"|working-set=" + ws.Digest +
		"|result=" + x.Result.Digest))
	return "fa-understanding-event-syn-" + hex.EncodeToString(sum[:])[:32]
}

// Formulate realises one full Synthesis execution: the RS-3..RS-10
// understanding-formation chain (byte-faithful to the understand command of
// record) followed by the RS-11..RS-15 generation chain (byte-faithful to the
// integration assembly of record). The estate is only ever read: zero estate
// writes is a structural property (TD-SYN-5; ENG-4/ENG-5). Errors carry the
// stage name of record, fail closed and typed.
func Formulate(provider store.Store, in Inputs) (*Formation, error) {
	if provider == nil {
		return nil, store.ET1("synthesis-formulate", "", "Provider",
			"formulate requires a store provider — the formation chain reads the declared estate; nothing is defaulted")
	}

	// — RS-3: perspective execution over the declared perspective of record.
	loaded, err := perspective.Load(provider, in.PerspectiveID)
	if err != nil {
		return nil, fmt.Errorf("load perspective: %w", err)
	}
	inv := perspective.Invocation{
		RequestedBy:    in.RequestedBy,
		ExecutedBy:     in.ExecutedBy,
		Provider:       "filesystem",
		KnowledgeState: "register-baseline-18",
		ReasoningGoal:  in.Question,
	}
	exec, err := perspective.Invoke(loaded, inv)
	if err != nil {
		return nil, fmt.Errorf("invoke perspective: %w", err)
	}

	// — RS-4: initial working set over the declared evidence corpus, and the
	// weighted evaluation over the declared canonical confidence basis
	// (cycled over the working set in declared order — the same generic
	// derivation the understand command of record declares).
	ws, err := perspective.FormInitialWorkingSet(exec, inv, in.Corpus)
	if err != nil {
		return nil, fmt.Errorf("form initial working set: %w", err)
	}
	canonical := make([]perspective.CanonicalConfidence, 0, len(ws.Items))
	for i, item := range ws.Items {
		canonical = append(canonical, perspective.CanonicalConfidence{
			Reference:  item.Reference,
			Confidence: in.ConfidenceBasis[i%len(in.ConfidenceBasis)],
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
	strategy, err := generation.ResolveStrategy(g, operationalStrategyDeclaration())
	if err != nil {
		return nil, fmt.Errorf("resolve strategy: %w", err)
	}

	// — Declared lens records of record (loaded once; consumed by both the
	// conditioning resolution and the lens-chain event carriage).
	loadedLenses := make([]*lens.Loaded, 0, len(in.LensIDs))
	for _, id := range in.LensIDs {
		l, err := lens.Load(provider, id)
		if err != nil {
			return nil, fmt.Errorf("load lens %s: %w", id, err)
		}
		loadedLenses = append(loadedLenses, l)
	}

	// — PC-02/LV-1 conditioning: identical to the understand command of
	// record — the single-perspective PC-02 posture when no perspective set
	// is declared; the MPV-RL-1 multi-perspective posture when a set is
	// declared. The lens vocabulary and conditioning carriages resolve
	// through the runtime from the declared lens records of record.
	vocab, err := lens.ResolveVocabulary(loadedLenses)
	if err != nil {
		return nil, fmt.Errorf("resolve lens vocabulary: %w", err)
	}
	lcond, err := lens.ResolveConditioning(loadedLenses)
	if err != nil {
		return nil, fmt.Errorf("resolve lens conditioning: %w", err)
	}
	var conditioning *generation.Conditioning
	if len(in.SetMembers) > 0 {
		carriage := make([]generation.PerspectiveCarriage, 0, len(in.SetMembers))
		for i, name := range in.SetMembers {
			var weight float64
			if i < len(in.SetWeights) {
				weight = in.SetWeights[i]
			}
			c := generation.PerspectiveCarriage{
				Name:   name,
				Weight: weight,
			}
			if i < len(in.SetExplanations) {
				c.Explanation = in.SetExplanations[i]
			}
			carriage = append(carriage, c)
		}
		conditioning = &generation.Conditioning{
			PerspectiveSet:         carriage,
			ConflictStrategy:       in.ConflictStrategy,
			LensChain:              in.LensIDs,
			ReasoningQuestion:      in.Question,
			EvidencePrioritisation: in.Corpus,
			LensVocabularies:       vocab,
			LensConditionings:      lcond,
		}
	} else {
		declared := in.PerspectiveID
		if in.DegradedPerspective != "" {
			declared = in.DegradedPerspective
		}
		conditioning = &generation.Conditioning{
			DeclaredPerspective:    declared,
			LensChain:              in.LensIDs,
			ReasoningQuestion:      in.Question,
			EvidencePrioritisation: in.Corpus,
			LensVocabularies:       vocab,
			LensConditionings:      lcond,
		}
	}

	// — D4-I3 dereference resolution over the declared corpus (DP-1
	// dereference-and-project). The manifest records exactly what content
	// entered formation; nothing is widened beyond the declared corpus. An
	// empty corpus leaves the identity-only posture with nil evidence.
	var deref *dereference.Evidence
	if len(in.Corpus) > 0 {
		deref, err = dereference.Resolve(provider, in.Corpus)
		if err != nil {
			return nil, fmt.Errorf("dereference: %w", err)
		}
	}

	// — RS-9/RS-10: provider execution and the validated understanding result.
	// The declared provider of record executes (D04-A4); the dereference
	// evidence rides the request additively (nil evidence is byte-identical).
	preq := generation.ProviderRequest{Goal: g, Strategy: strategy, WorkingSet: ws, Conditioning: conditioning, Evidence: deref}

	// — MR-1 materialised provider request: render and digest BEFORE execution
	// (RequestIdentityDigest renders internally; a render failure must refuse
	// the formation rather than digest an empty string).
	render, err := generation.RenderRequest(preq)
	if err != nil {
		return nil, fmt.Errorf("render materialised request: %w", err)
	}
	reqDigest := generation.RequestIdentityDigest(preq)

	prov := in.Provider
	if prov == nil {
		prov = generation.NewEchoProvider("generation-echo", "v1")
	}
	x, err := generation.ExecuteProvider(prov, preq)
	if err != nil {
		return nil, fmt.Errorf("execute provider: %w", err)
	}

	// — RS-11..RS-15 over the produced chain condition.
	f, err := assemble(provider, in, ws, exec, ev, canonical, g, strategy, preq, x, loadedLenses)
	if err != nil {
		return nil, err
	}
	f.Provider = prov
	f.Deref = deref
	f.RequestDigest = reqDigest
	f.RequestRender = render
	return f, nil
}

// assemble realises RS-11..RS-15 over one produced formation chain: the
// proposal estate, the Understanding Event, the candidate estate, the Engram
// Candidate and the governance handoff — the exact ratified constructor
// sequence of the integration validation of record. The event identity is
// derived from the generation lineage (EventIdentity); the Synthesis Service
// identity rides the event provenance (AC-SYN-1).
func assemble(provider store.Store, in Inputs, ws *perspective.WorkingSet,
	exec *perspective.Execution, ev *perspective.WeightedEvaluation,
	canonical []perspective.CanonicalConfidence,
	g *generation.ResolvedReasoningGoal, strategy *generation.ResolvedStrategy,
	preq generation.ProviderRequest, x *generation.ProviderExecution,
	loadedLenses []*lens.Loaded) (*Formation, error) {

	// — RS-11: derived assertion proposal estate over the pinned lineage.
	e, err := generation.GenerateProposals(strategy, x)
	if err != nil {
		return nil, fmt.Errorf("generate proposals: %w", err)
	}

	// — RS-12 event construction: ratified constructors only. The driving
	// perspective, the goal/strategy/provider-execution lineage carriage,
	// the declared lens chain (declared entries only — an empty chain
	// remains the disclosed empty-chain posture), the declared input
	// knowledge and the Synthesis Service provenance are carried exactly as
	// declared; nothing is inferred.
	eventID := EventIdentity(g, strategy, ws, x)
	evt, err := understandingevent.NewEvent(eventID)
	if err != nil {
		return nil, fmt.Errorf("new understanding event: %w", err)
	}
	evt, err = understandingevent.WithDrivingPerspective(evt, &gen.RecordReference{TargetClass: "FA-PERSPECTIVE", Identifier: in.PerspectiveID})
	if err != nil {
		return nil, fmt.Errorf("carry driving perspective: %w", err)
	}
	evt, err = generation.CarryGoal(evt, g)
	if err != nil {
		return nil, fmt.Errorf("carry goal: %w", err)
	}
	evt, err = generation.CarryStrategy(evt, strategy)
	if err != nil {
		return nil, fmt.Errorf("carry strategy: %w", err)
	}
	evt, err = generation.CarryProviderExecution(evt, x)
	if err != nil {
		return nil, fmt.Errorf("carry provider execution: %w", err)
	}
	if len(loadedLenses) > 0 {
		entries := make([]understandingevent.LensEntry, 0, len(loadedLenses))
		for i, l := range loadedLenses {
			entries = append(entries, understandingevent.LensEntry{
				Lens:     l.Record.Id,
				Version:  l.Record.Version,
				Position: i + 1,
				FlowType: "Serial",
			})
		}
		evt, err = understandingevent.WithLensChain(evt, entries)
		if err != nil {
			return nil, fmt.Errorf("carry lens chain: %w", err)
		}
	}
	if len(in.Corpus) > 0 {
		evt, err = understandingevent.WithInputKnowledge(evt, in.Corpus)
		if err != nil {
			return nil, fmt.Errorf("carry input knowledge: %w", err)
		}
	}
	evt, err = understandingevent.WithProvenance(evt, map[string]any{
		"Stewardship Service": StewardshipService,
		"Service Realisation": ServiceRealisation,
		"Realised Chain":      RealisedChain,
	})
	if err != nil {
		return nil, fmt.Errorf("carry provenance: %w", err)
	}

	// — RS-13: derived assertion candidate estate over the pinned lineage and
	// the source event.
	c, err := generation.GenerateCandidates(strategy, x, e, evt)
	if err != nil {
		return nil, fmt.Errorf("generate candidates: %w", err)
	}

	// — RS-14: Engram Candidate construction.
	ec, err := generation.GenerateEngramCandidate(evt, c)
	if err != nil {
		return nil, fmt.Errorf("generate engram candidate: %w", err)
	}

	// — RS-15: governance handoff — the boundary of record between Synthesis
	// and the Governance Framework (the runtime decided nothing; governance
	// consumes the package).
	h, err := generation.GenerateGovernanceHandoff(evt, ec)
	if err != nil {
		return nil, fmt.Errorf("generate governance handoff: %w", err)
	}

	return &Formation{
		Inputs:         in,
		WS:             ws,
		Exec:           exec,
		EV:             ev,
		Canonical:      canonical,
		G:              g,
		S:              strategy,
		Req:            &preq,
		X:              x,
		EventID:        eventID,
		E:              e,
		Event:          evt,
		C:              c,
		EC:             ec,
		H:              h,
		TensionContext: in.TensionContext,
	}, nil
}
