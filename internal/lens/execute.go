// Lens chain execution — the RS-5 execution surface of the WS-C-2 lens
// runtime (AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 Addendum-09; DG-10 runtime
// architecture; DG-07 lens semantics; ADR-0123 D5 conflict execution).
//
// The executor consumes the RS-3 Perspective Execution, the RS-4 Initial
// Working Set and the optional M-C1-3 Perspective-Weighted Evaluation exactly
// as produced by WS-C-1 — the certified perspective surface is never
// modified. It forms the RS-6 Interpretive Eligibility Set, executes the
// declared lens chain over it under the declared flow type, applies
// governance-scope confidence constraints after every stage (governance
// governs finally), and produces the LensExecution: a condition, never a
// record — no store writes of any kind.
//
// Execution postures (all disclosed, carried in the WS-C-2 deliverables):
//
//	Plans are computed per stage from the entry targets and the lens's
//	declared rules alone (snapshot-independent intra-lens reduction); under
//	the Parallel flow the chain's stage plans are computed concurrently and
//	reconciled sequentially, so a plan is computed from pre-chain state and
//	conflicts surface at reconciliation.
//	Under the Federated flow the eligibility set is partitioned by target
//	class in first-appearance order; the lens resolves once per stage and is
//	reused across partitions; one stage record is kept per partition.
//	Under the Hybrid flow each declared segment executes under its segment
//	flow, sequentially by segment.
//	Under the Engram Rehydration flow the rehydrated substrate replaces the
//	formed eligibility entries before the chain executes (structural
//	validation only).
//	Under the explicit-None posture (no executed perspective) no chain
//	executes: the eligibility set still forms over the working set, no flow
//	is declared, and the execution completes with an empty chain.
//	Confidence constraints are governance scope: they ride the Request,
//	apply after every stage, and the first applicable constraint in declared
//	order binds each entry. A below-threshold evaluation imposes the
//	Ineligible governance floor; a met threshold is disclosed without state
//	change and never restores eligibility suppressed by interpretation.
package lens

import (
	"fmt"
	"sync"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
)

// Execution statuses of a lens chain execution (closed).
const (
	StatusCompleted = "Completed"
	StatusAborted   = "Aborted"
)

// Request is the declared execution request of the lens chain: the
// invocation (attribution/provenance floors, DP-ID-E / DP-ID-C), the
// declared flow type, the optional Hybrid segments, the optional
// governance-scope confidence constraints and the optional rehydrated
// substrate (Engram Rehydration flow only).
type Request struct {
	perspective.Invocation
	// FlowType is the declared flow type of the chain execution — declared,
	// never inferred (DG-07). Empty only under the explicit-None posture.
	FlowType string
	// Segments are the declared Hybrid segments (Hybrid flow only).
	Segments []ChainSegment
	// ConfidenceConstraints are the governance-scope threshold constraints
	// (RT-7 posture): they require the weighted evaluation and are refused
	// on every unweighted posture.
	ConfidenceConstraints []ConfidenceConstraint
	// Rehydrated is the rehydrated substrate eligibility set (Engram
	// Rehydration flow only; refused under every other flow).
	Rehydrated *InterpretiveEligibilitySet
}

// StageRecord is the audit record of one executed chain stage: which lens
// participated, under which declared carriage and participation posture,
// with which partition and effective flow, and what it applied. Partition 0
// is the whole eligibility set; partitioned flows keep one record per
// partition, with the lens resolved once per stage and reused across
// partitions.
type StageRecord struct {
	Position        int // 0-based chain position
	Stage           int // 1-based stage (Position + 1)
	Lens            string
	Version         string
	CompositionMode string
	Unpacking       string
	Participation   string // Production | Provisional | Replay Only
	Provisional     bool
	// AdjustmentsApplied counts the adjustment applications that produced an
	// accretion at this stage.
	AdjustmentsApplied int
	// Conflicts carries the indices into LensExecution.Conflicts of the
	// conflicts surfaced at this stage.
	Conflicts []int
	// ThresholdFloors counts the governance eligibility floors imposed by
	// constraints at this stage.
	ThresholdFloors int
	// Partition is the 1-based partition index, or 0 for the whole set.
	Partition int
	// FlowType is the effective flow the stage rode (the segment flow for
	// Hybrid execution, Federated for partitioned execution, the declared
	// flow otherwise).
	FlowType string
}

// LensExecution is the outcome of lens chain execution: a condition, never a
// record. It carries the full lineage (RS-3 → RS-4 → evaluation → RS-5/RS-6),
// the executed eligibility estate, the stage and conflict registers, and the
// canonical digests that make the execution replayable from persisted data
// alone (AC-C2-6, AC-C2-7; derived replay posture, MC11-F4).
type LensExecution struct {
	PerspectiveID              string
	PerspectiveVersion         string
	PerspectiveExecutionDigest string
	WorkingSetDigest           string
	EvaluationDigest           string
	// IESDigest is the terminal digest of the executed eligibility estate.
	// The digest computed at formation is superseded at terminalisation by
	// the digest over the executed estate — a disclosed interpretation,
	// carried in the WS-C-2 deliverables.
	IESDigest string
	// FlowType is the declared flow of the execution (empty under the
	// explicit-None posture).
	FlowType string
	// Status is Completed, or Aborted when a Governance Abort resolution
	// halted the chain (remaining stages skipped, no synthesis produced).
	Status         string
	RequestedBy    string
	ExecutedBy     string
	Provider       string
	KnowledgeState string
	ReasoningGoal  string
	// Entries is the executed eligibility estate in working-set order.
	Entries []IESEntry
	// Stages is the ordered stage register (skipped stages carry no record).
	Stages []StageRecord
	// Conflicts is the ordered conflict register of the execution.
	Conflicts []ConflictRecord
	// Digest is the canonical execution digest over the lineage, flow,
	// status, attribution, eligibility estate, stages and conflicts.
	Digest string
}

// LensReplayPin is the replay anchor of a lens chain execution: every
// element is recoverable from the persisted records, the request and the
// consumed estates alone — no external state, no ambient context. The
// stage and conflict registers are pinned canonically by the execution
// digest, and the eligibility estate by the terminal IES digest.
type LensReplayPin struct {
	PerspectiveID              string
	PerspectiveVersion         string
	PerspectiveExecutionDigest string
	WorkingSetDigest           string
	EvaluationDigest           string
	IESDigest                  string
	FlowType                   string
	Status                     string
	RequestedBy                string
	ExecutedBy                 string
	Provider                   string
	KnowledgeState             string
	ReasoningGoal              string
	Digest                     string
}

// ReplayPin derives the execution's replay anchor.
func (e *LensExecution) ReplayPin() LensReplayPin {
	return LensReplayPin{
		PerspectiveID:              e.PerspectiveID,
		PerspectiveVersion:         e.PerspectiveVersion,
		PerspectiveExecutionDigest: e.PerspectiveExecutionDigest,
		WorkingSetDigest:           e.WorkingSetDigest,
		EvaluationDigest:           e.EvaluationDigest,
		IESDigest:                  e.IESDigest,
		FlowType:                   e.FlowType,
		Status:                     e.Status,
		RequestedBy:                e.RequestedBy,
		ExecutedBy:                 e.ExecutedBy,
		Provider:                   e.Provider,
		KnowledgeState:             e.KnowledgeState,
		ReasoningGoal:              e.ReasoningGoal,
		Digest:                     e.Digest,
	}
}

// resolvedLens is one chain lens resolved at its declared version, with its
// parsed carriage and participation posture.
type resolvedLens struct {
	step        perspective.LensStep
	loaded      *Loaded
	carriage    *lensCarriage
	posture     string
	provisional bool
}

// parsedConstraint is one validated governance threshold constraint.
type parsedConstraint struct {
	spec      ConfidenceConstraint
	index     int // 1-based declared position
	threshold int64
}

// chainExecutor carries the mutable execution state of one lens chain run.
type chainExecutor struct {
	ies     *InterpretiveEligibilitySet
	origins [][]postureOrigin // [entry][dimension] posture origins
	stages  []StageRecord

	conflicts []ConflictRecord
	resolved  []*resolvedLens

	// carriages maps lens@version to its parsed carriage (origin lookup).
	carriages map[string]*lensCarriage

	constraints []parsedConstraint
	// derived / derivedNum carry the weighted-evaluation pairing of every
	// eligibility entry (indexed by reference key).
	derived    map[string]string
	derivedNum map[string]int64

	halted bool
}

// dimensionIndex returns the declared-order index of a dimension.
func dimensionIndex(dim string) int {
	for i, d := range dimensions {
		if d == dim {
			return i
		}
	}
	return -1
}

// refKey is the reference key of an eligibility entry (the reference is not
// a map key: it carries pointer fields).
func refKey(ref gen.RecordReference) string {
	return ref.TargetClass + "\x00" + ref.Identifier
}

// Execute executes the declared lens chain over the formed estates. Failures
// are typed ET-1 and fail closed; the runtime performs no store writes.
func Execute(provider store.Store, req Request, ws *perspective.WorkingSet, exec *perspective.Execution, ev *perspective.WeightedEvaluation) (*LensExecution, error) {
	return execute(provider, req, ws, exec, ev, false)
}

// Replay replays a lens chain execution from its persisted inputs and pins:
// the same request, estates and provider must reproduce the pinned execution
// exactly — any divergence is a typed ET-1 replay-drift refusal (AC-C2-6;
// RAT-C1-4 replay posture, carried into WS-C-2). Historical replay admits
// Superseded/Archived lenses under the Replay Only participation posture.
func Replay(provider store.Store, req Request, ws *perspective.WorkingSet, exec *perspective.Execution, ev *perspective.WeightedEvaluation, pin LensReplayPin) (*LensExecution, error) {
	le, err := execute(provider, req, ws, exec, ev, true)
	if err != nil {
		return nil, err
	}
	if le.ReplayPin() != pin {
		return nil, store.ET1("replay", "", "ReplayPin",
			"the replayed lens execution does not reproduce the pinned execution — replay drift is refused; no fabricated replay state is produced (AC-C2-6; derived replay posture)")
	}
	return le, nil
}

// execute is the shared execution body of Execute and Replay.
func execute(provider store.Store, req Request, ws *perspective.WorkingSet, exec *perspective.Execution, ev *perspective.WeightedEvaluation, replay bool) (*LensExecution, error) {
	if err := lensInvocationFloors(req.Invocation); err != nil {
		return nil, err
	}
	if ws == nil {
		return nil, store.ET1("execute", "", "", "lens chain execution requires a formed Initial Working Set (RS-4 outcome; DG-10)")
	}
	if err := attributionCoherence(ws, req.Invocation); err != nil {
		return nil, err
	}

	// Explicit-None posture: no executed perspective — no chain executes,
	// no flow is declared, and nothing is fabricated (DG-06 DP-P9).
	if exec == nil {
		return executeExplicitNone(req, ws, ev)
	}

	ies, err := FormInterpretiveEligibilitySet(ws, exec, ev)
	if err != nil {
		return nil, err
	}

	// Flow validation: declared never inferred.
	plan, err := validateFlow(req.FlowType, req.Segments, len(exec.LensChain), req.Rehydrated != nil)
	if err != nil {
		return nil, err
	}

	// Constraint validation at the earliest boundary: governance threshold
	// constraints require the weighted evaluation they compare against.
	constraints := []parsedConstraint{}
	if len(req.ConfidenceConstraints) > 0 {
		if ev == nil {
			return nil, store.ET1("execute", "", "ConfidenceConstraints",
				"governance threshold constraints require the Perspective-Weighted Evaluation they compare against — constraints ride the Request as governance scope and are refused on the unweighted posture (RT-7; DG-10)")
		}
		for i, c := range req.ConfidenceConstraints {
			num, err := validateConstraint(i+1, c)
			if err != nil {
				return nil, err
			}
			constraints = append(constraints, parsedConstraint{spec: c, index: i + 1, threshold: num})
		}
	}

	// Weighted-evaluation pairing: every eligibility entry must pair with an
	// evaluated item when constraints are declared (fail closed — a
	// constraint cannot compare an unevaluated entry).
	derived := map[string]string{}
	derivedNum := map[string]int64{}
	if len(constraints) > 0 {
		for _, item := range ev.Items {
			key := refKey(item.Reference)
			derived[key] = item.DerivedEvaluation
			num, err := parseDerivedEvaluation(item.DerivedEvaluation)
			if err != nil {
				return nil, err
			}
			derivedNum[key] = num
		}
		for _, entry := range ies.Entries {
			if _, ok := derivedNum[refKey(entry.Target)]; !ok {
				return nil, store.ET1("execute", "", "ConfidenceConstraints",
					"eligibility entry "+entry.Target.TargetClass+"/"+entry.Target.Identifier+
						" carries no weighted evaluation to compare against — a constraint cannot evaluate an unpaired entry")
			}
		}
	}

	// Substrate consumption: the Engram Rehydration flow replaces the formed
	// eligibility entries with the rehydrated substrate (structural
	// validation only — the substrate is consumed as an executed prior
	// estate).
	origins := initialOrigins(len(ies.Entries))
	if plan.flow == "Engram Rehydration" {
		if err := validateSubstrate(req.Rehydrated); err != nil {
			return nil, err
		}
		ies.Entries = deepCopyEntries(req.Rehydrated.Entries)
		origins = substrateOrigins(ies.Entries)
	}

	// Chain resolution: every declared chain step resolves at its declared
	// version, against a certified provider, before any stage executes.
	resolved := make([]*resolvedLens, len(exec.LensChain))
	if len(exec.LensChain) > 0 && provider == nil {
		return nil, store.ET1("execute", "", "Provider", "the declared lens chain requires a store provider to resolve its lens records (DG-07 DP-L3)")
	}
	for i, step := range exec.LensChain {
		loaded, err := Resolve(provider, &gen.RecordReference{TargetClass: ClassLens, Identifier: step.Lens})
		if err != nil {
			return nil, err
		}
		if loaded == nil {
			return nil, store.ET1("execute", "", "LensChain", "the declared chain lens "+step.Lens+" resolved to absence — declared chain steps must resolve (the runtime reads, never invents)")
		}
		if loaded.Record.Version != step.Version {
			return nil, store.ET1("execute", "", "LensChain",
				fmt.Sprintf("the resolved lens %s@%s does not match the declared chain step %s@%s — chain steps resolve at their declared versions (DG-07 DP-L10)",
					step.Lens, loaded.Record.Version, step.Lens, step.Version))
		}
		posture, provisional, err := loaded.Participation(replay)
		if err != nil {
			return nil, err
		}
		carriage, err := parseLensCarriage(loaded)
		if err != nil {
			return nil, err
		}
		resolved[i] = &resolvedLens{step: step, loaded: loaded, carriage: carriage, posture: posture, provisional: provisional}
	}

	x := &chainExecutor{
		ies:         ies,
		origins:     origins,
		stages:      []StageRecord{},
		conflicts:   []ConflictRecord{},
		resolved:    resolved,
		carriages:   map[string]*lensCarriage{},
		constraints: constraints,
		derived:     derived,
		derivedNum:  derivedNum,
	}
	for _, r := range resolved {
		x.carriages[r.step.Lens+"@"+r.step.Version] = r.carriage
	}

	// Dispatch over the declared flow.
	switch plan.flow {
	case "Direct", "Serial", "Engram Rehydration":
		for pos := 0; pos < len(x.resolved); pos++ {
			if x.halted {
				break
			}
			x.executePosition(pos, plan.flow, false)
		}
	case "Parallel":
		plans := x.planConcurrentFor(allPositions(len(x.resolved)))
		for pos := 0; pos < len(x.resolved); pos++ {
			if x.halted {
				break
			}
			x.executePositionWithPlan(pos, plan.flow, false, plans[pos])
		}
	case "Federated":
		for pos := 0; pos < len(x.resolved); pos++ {
			if x.halted {
				break
			}
			x.executePosition(pos, plan.flow, true)
		}
	case "Hybrid":
		for _, seg := range plan.segments {
			if x.halted {
				break
			}
			switch seg.FlowType {
			case "Direct", "Serial":
				for _, pos := range seg.Positions {
					if x.halted {
						break
					}
					x.executePosition(pos, seg.FlowType, false)
				}
			case "Parallel":
				plans := x.planConcurrentFor(seg.Positions)
				for _, pos := range seg.Positions {
					if x.halted {
						break
					}
					x.executePositionWithPlan(pos, seg.FlowType, false, plans[pos])
				}
			case "Federated":
				for _, pos := range seg.Positions {
					if x.halted {
						break
					}
					x.executePosition(pos, seg.FlowType, true)
				}
			}
		}
	}

	// Terminalisation: the eligibility state digest is recomputed over the
	// executed estate (the formation digest is superseded — disclosed
	// interpretation), and the execution digest pins the whole execution.
	ies.ExecutionState.FlowType = plan.flow
	ies.Digest = iesDigest(ies)
	le := &LensExecution{
		PerspectiveID:              ies.PerspectiveID,
		PerspectiveVersion:         ies.PerspectiveVersion,
		PerspectiveExecutionDigest: ies.PerspectiveExecutionDigest,
		WorkingSetDigest:           ies.WorkingSetDigest,
		EvaluationDigest:           ies.EvaluationDigest,
		IESDigest:                  ies.Digest,
		FlowType:                   plan.flow,
		Status:                     StatusCompleted,
		RequestedBy:                req.Invocation.RequestedBy,
		ExecutedBy:                 req.Invocation.ExecutedBy,
		Provider:                   req.Invocation.Provider,
		KnowledgeState:             req.Invocation.KnowledgeState,
		ReasoningGoal:              req.Invocation.ReasoningGoal,
		Entries:                    ies.Entries,
		Stages:                     x.stages,
		Conflicts:                  x.conflicts,
	}
	if x.halted {
		le.Status = StatusAborted
	}
	le.Digest = lensExecutionDigest(le)
	return le, nil
}

// executeExplicitNone realises the explicit-None execution posture: the
// eligibility set forms over the working set, no chain executes, no flow is
// declared and nothing is fabricated (DG-06 DP-P9). The posture completes —
// an event may complete over it without an Engram.
func executeExplicitNone(req Request, ws *perspective.WorkingSet, ev *perspective.WeightedEvaluation) (*LensExecution, error) {
	if trimNonEmpty(req.FlowType) {
		return nil, store.ET1("execute", "", "FlowType",
			"an explicit-None execution declares no lens chain and therefore no flow type — the posture is disclosed, never inferred (DG-06 DP-P9)")
	}
	if len(req.Segments) > 0 {
		return nil, store.ET1("execute", "", "Segments", "an explicit-None execution declares no chain and carries no segments")
	}
	if len(req.ConfidenceConstraints) > 0 {
		return nil, store.ET1("execute", "", "ConfidenceConstraints", "an explicit-None execution declares no chain and carries no governance threshold constraints")
	}
	if req.Rehydrated != nil {
		return nil, store.ET1("execute", "", "Rehydrated", "an explicit-None execution declares no chain and consumes no rehydrated substrate")
	}
	ies, err := FormInterpretiveEligibilitySet(ws, nil, ev)
	if err != nil {
		return nil, err
	}
	le := &LensExecution{
		PerspectiveID:              ies.PerspectiveID,
		PerspectiveVersion:         ies.PerspectiveVersion,
		PerspectiveExecutionDigest: ies.PerspectiveExecutionDigest,
		WorkingSetDigest:           ies.WorkingSetDigest,
		EvaluationDigest:           ies.EvaluationDigest,
		IESDigest:                  ies.Digest,
		FlowType:                   "",
		Status:                     StatusCompleted,
		RequestedBy:                req.Invocation.RequestedBy,
		ExecutedBy:                 req.Invocation.ExecutedBy,
		Provider:                   req.Invocation.Provider,
		KnowledgeState:             req.Invocation.KnowledgeState,
		ReasoningGoal:              req.Invocation.ReasoningGoal,
		Entries:                    ies.Entries,
		Stages:                     []StageRecord{},
		Conflicts:                  []ConflictRecord{},
	}
	le.Digest = lensExecutionDigest(le)
	return le, nil
}

// initialOrigins returns the initial posture origin of every entry×dimension.
func initialOrigins(entryCount int) [][]postureOrigin {
	origins := make([][]postureOrigin, entryCount)
	for i := range origins {
		row := make([]postureOrigin, len(dimensions))
		for d := range row {
			row[d] = postureOrigin{kind: originKindInitial, ruleIndex: -1, constraintIndex: -1}
		}
		origins[i] = row
	}
	return origins
}

// substrateOrigins returns the posture origins of a rehydrated substrate:
// non-initial postures carry the substrate origin (consumed as an executed
// prior estate — substrate origins never trigger Governance-class
// conflicts, a disclosed interpretation).
func substrateOrigins(entries []IESEntry) [][]postureOrigin {
	origins := make([][]postureOrigin, len(entries))
	for i, e := range entries {
		row := make([]postureOrigin, len(dimensions))
		for d, dim := range dimensions {
			if e.Attribution[dim] != initialPosture(dim) {
				row[d] = postureOrigin{kind: originKindSubstrate, ruleIndex: -1, constraintIndex: -1}
			} else {
				row[d] = postureOrigin{kind: originKindInitial, ruleIndex: -1, constraintIndex: -1}
			}
		}
		origins[i] = row
	}
	return origins
}

// deepCopyEntries copies eligibility entries so a consumed substrate is never
// aliased by the executing estate (attribution maps and accretion registers
// are copied; references are carried as references).
func deepCopyEntries(src []IESEntry) []IESEntry {
	out := make([]IESEntry, len(src))
	for i, e := range src {
		attr := make(AttributionState, len(e.Attribution))
		for k, v := range e.Attribution {
			attr[k] = v
		}
		acc := make([]Accretion, len(e.Accretions))
		copy(acc, e.Accretions)
		out[i] = IESEntry{
			Target:            e.Target,
			Attribution:       attr,
			Accretions:        acc,
			ConfidenceBinding: e.ConfidenceBinding,
			Provenance:        e.Provenance,
		}
	}
	return out
}

// allPositions returns 0..n-1.
func allPositions(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = i
	}
	return out
}

// executePosition executes one chain position: the stage plan is computed
// from the current estate (sequential flows), then reconciled — whole-set,
// or per class-partition under the Federated flow.
func (x *chainExecutor) executePosition(pos int, effFlow string, partitioned bool) {
	plan := planStage(x.resolved[pos].carriage, x.resolved[pos].step.Lens, x.resolved[pos].step.Version, x.ies.Entries)
	x.executePositionWithPlan(pos, effFlow, partitioned, plan)
}

// executePositionWithPlan reconciles a pre-computed stage plan (Parallel
// flows compute plans concurrently before any reconciliation — snapshot
// semantics: conflicts surface at reconciliation).
func (x *chainExecutor) executePositionWithPlan(pos int, effFlow string, partitioned bool, plan []entryPlan) {
	stage := pos + 1
	lens := x.resolved[pos]
	if !partitioned || len(x.ies.Entries) == 0 {
		indices := allPositions(len(x.ies.Entries))
		stageRec := x.newStageRecord(stage, pos, lens, effFlow, 0)
		x.reconcile(plan, stage, lens, effFlow, indices, stageRec)
		if !x.halted {
			x.applyConstraints(stage, lens, effFlow, stageRec, indices)
		}
		x.stages = append(x.stages, *stageRec)
		return
	}
	for pi, part := range x.classPartitions() {
		if x.halted {
			break
		}
		stageRec := x.newStageRecord(stage, pos, lens, effFlow, pi+1)
		x.reconcile(plan, stage, lens, effFlow, part, stageRec)
		if !x.halted {
			x.applyConstraints(stage, lens, effFlow, stageRec, part)
		}
		x.stages = append(x.stages, *stageRec)
	}
}

// classPartitions partitions the eligibility set by target class in
// first-appearance order (Federated flow).
func (x *chainExecutor) classPartitions() [][]int {
	order := []string{}
	byClass := map[string][]int{}
	for i, e := range x.ies.Entries {
		c := e.Target.TargetClass
		if _, ok := byClass[c]; !ok {
			order = append(order, c)
		}
		byClass[c] = append(byClass[c], i)
	}
	out := make([][]int, 0, len(order))
	for _, c := range order {
		out = append(out, byClass[c])
	}
	return out
}

// newStageRecord opens the stage record of one position.
func (x *chainExecutor) newStageRecord(stage, pos int, lens *resolvedLens, effFlow string, partition int) *StageRecord {
	return &StageRecord{
		Position:           pos,
		Stage:              stage,
		Lens:               lens.step.Lens,
		Version:            lens.step.Version,
		CompositionMode:    lens.carriage.CompositionMode,
		Unpacking:          lens.carriage.Unpacking,
		Participation:      lens.posture,
		Provisional:        lens.provisional,
		AdjustmentsApplied: 0,
		Conflicts:          []int{},
		ThresholdFloors:    0,
		Partition:          partition,
		FlowType:           effFlow,
	}
}

// planConcurrentFor computes the stage plans of the given positions
// concurrently: each plan is a pure function of the lens's declared rules
// and the entry targets (snapshot-independent intra-lens reduction), so
// concurrent computation over the shared read-only estate is deterministic.
func (x *chainExecutor) planConcurrentFor(positions []int) map[int][]entryPlan {
	// Each goroutine writes its own distinct slice index — map writes are
	// not safe for concurrent use, so the map is built after the join.
	computed := make([][]entryPlan, len(positions))
	var wg sync.WaitGroup
	for i, pos := range positions {
		wg.Add(1)
		go func(i, pos int) {
			defer wg.Done()
			lens := x.resolved[pos]
			computed[i] = planStage(lens.carriage, lens.step.Lens, lens.step.Version, x.ies.Entries)
		}(i, pos)
	}
	wg.Wait()
	plans := make(map[int][]entryPlan, len(positions))
	for i, pos := range positions {
		plans[pos] = computed[i]
	}
	return plans
}
