// Stage machinery — per-stage planning, reconciliation and governance
// constraint application of the WS-C-2 lens runtime (ADDENDUM-09; ADR-0123
// D5 conflict execution; RT-7 governance-scope confidence constraints).
//
// Stage planning is pure: a stage plan depends only on the lens's declared
// adjustment rules and the entry targets — never on the aggregate estate —
// so plans are snapshot-independent and may be computed concurrently. All
// contention against the aggregate attribution state surfaces at
// reconciliation, sequentially, under the full conflict machinery.
package lens

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// dimPlan is the reduced declared posture of one lens over one entry
// dimension at one stage: the posture that survives the lens's own rules,
// the rule whose posture survived, and the intra-lens conflicts surfaced
// during pairwise reduction.
type dimPlan struct {
	posture string
	rule    adjustmentRule
	intra   []plannedIntra
}

// plannedIntra is one intra-lens conflict planned during pairwise reduction:
// the conflict record (stage-filled at reconciliation), the later rule that
// declared against the standing posture, and the standing rule.
type plannedIntra struct {
	rec           ConflictRecord
	declaringRule adjustmentRule
	standingRule  adjustmentRule
}

// entryPlan is the per-entry slice of a stage plan.
type entryPlan struct {
	dims map[string]*dimPlan
}

// planStage computes the pure stage plan of one lens over the eligibility
// entries: for every entry×dimension with matching rules, the declared
// postures reduce pairwise in declared order under the field-level chain
// (later rule's declared mode → earlier rule's declared mode → composition
// mapping). Postures that agree do not contend.
func planStage(carriage *lensCarriage, lensID, version string, entries []IESEntry) []entryPlan {
	plans := make([]entryPlan, len(entries))
	for i, e := range entries {
		p := entryPlan{dims: map[string]*dimPlan{}}
		for _, dim := range dimensions {
			matched := []adjustmentRule{}
			for _, r := range carriage.Adjustments {
				if r.Dimension == dim && r.applies(e.Target) {
					matched = append(matched, r)
				}
			}
			if len(matched) == 0 {
				continue
			}
			current := matched[0].Posture
			standing := matched[0]
			standingMode := matched[0].ResolutionMode
			var intra []plannedIntra
			for _, r := range matched[1:] {
				if r.Posture == current {
					continue
				}
				mode := intraLensMode(carriage, r.ResolutionMode, standingMode)
				outcome := resolveOutcome(mode, current, r.Posture, dim)
				intra = append(intra, plannedIntra{
					rec: ConflictRecord{
						Dimension: dim,
						Current:   current,
						Declared:  r.Posture,
						Class:     conflictClass(carriage, postureOrigin{kind: originKindLens}, carriage, false),
						Mode:      mode,
						Outcome:   outcome,
						Escalated: mode == ConflictEscalate,
					},
					declaringRule: r,
					standingRule:  standing,
				})
				switch mode {
				case ConflictPreserve:
					// the earlier posture stands — the standing rule and its
					// declared mode carry forward
				default:
					standing = r
					standingMode = r.ResolutionMode
				}
				current = outcome
			}
			p.dims[dim] = &dimPlan{posture: current, rule: standing, intra: intra}
		}
		plans[i] = p
	}
	return plans
}

// reconcile reconciles one stage plan against the aggregate attribution
// state over the given entry indices, in entry order. Intra-lens conflicts
// are recorded first; contention against the aggregate is resolved under
// the inter-lens conflict machinery. A Governance Abort resolution halts
// the chain: the aborting declaration does not apply, and remaining stages
// are skipped.
func (x *chainExecutor) reconcile(plan []entryPlan, stage int, lens *resolvedLens, effFlow string, indices []int, stageRec *StageRecord) {
	for _, ei := range indices {
		if x.halted {
			return
		}
		p := plan[ei]
		for _, dim := range dimensions {
			if x.halted {
				return
			}
			dp := p.dims[dim]
			if dp == nil {
				continue
			}
			x.applyDim(stage, ei, dim, dp, lens, effFlow, stageRec)
		}
	}
}

// applyDim applies one planned dimension posture to the aggregate state:
// intra-lens conflicts first, then the contention machinery against the
// current aggregate posture and its origin.
func (x *chainExecutor) applyDim(stage, ei int, dim string, dp *dimPlan, lens *resolvedLens, effFlow string, stageRec *StageRecord) {
	// Record the intra-lens conflicts planned during reduction.
	for _, pin := range dp.intra {
		rec := pin.rec
		rec.Stage = stage
		rec.Lens = lens.step.Lens
		rec.Version = lens.step.Version
		rec.Explanation = conflictExplanation(
			ruleDesignation(lens.step.Lens, lens.step.Version, pin.declaringRule),
			postureOrigin{kind: originKindLens, stage: stage, lens: lens.step.Lens, version: lens.step.Version, ruleIndex: pin.standingRule.Index},
			rec)
		x.conflicts = append(x.conflicts, rec)
		stageRec.Conflicts = append(stageRec.Conflicts, len(x.conflicts)-1)
	}

	cur := x.ies.Entries[ei].Attribution[dim]
	if dp.posture == cur {
		// agreeing postures do not contend and produce no accretion
		return
	}
	dimIdx := dimensionIndex(dim)
	origin := x.origins[ei][dimIdx]
	party := ruleDesignation(lens.step.Lens, lens.step.Version, dp.rule)

	if origin.kind == originKindInitial {
		// the dimension is at its declared initial posture: it yields
		// without contention
		x.setLensPosture(ei, dimIdx, dim, dp.posture, stage, lens, dp.rule.Index)
		x.accreteLens(ei, stage, lens, effFlow, dim, dp.posture, -1, stageRec,
			fmt.Sprintf("lens %s@%s rule %d declared %s → %s (effective flow %s; unpacking %s); no contention — the %s dimension was at its declared initial posture.",
				lens.step.Lens, lens.step.Version, dp.rule.Index, dim, dp.posture, effFlow, lens.carriage.Unpacking, dim))
		return
	}

	// Contention: the declared posture differs from an aggregate posture set
	// by another party (another lens, a governance threshold constraint, or
	// the rehydrated substrate).
	originCarriage := x.originCarriage(origin)
	thresholdParty := origin.kind == originKindThreshold
	class := conflictClass(lens.carriage, origin, originCarriage, thresholdParty)
	mode := interLensMode(lens.carriage, class, originCarriage, dp.rule)
	outcome := resolveOutcome(mode, cur, dp.posture, dim)
	rec := ConflictRecord{
		Stage:     stage,
		Lens:      lens.step.Lens,
		Version:   lens.step.Version,
		Dimension: dim,
		Current:   cur,
		Declared:  dp.posture,
		Class:     class,
		Mode:      mode,
		Outcome:   outcome,
		Escalated: mode == ConflictEscalate,
	}
	rec.Explanation = conflictExplanation(party, origin, rec)
	x.conflicts = append(x.conflicts, rec)
	ci := len(x.conflicts) - 1
	stageRec.Conflicts = append(stageRec.Conflicts, ci)

	if mode == ConflictAbort {
		// Governance Abort: execution halts — the aborting declaration does
		// not apply, remaining stages are skipped and no synthesis is
		// produced.
		x.halted = true
		return
	}
	if outcome != cur {
		x.setLensPosture(ei, dimIdx, dim, outcome, stage, lens, dp.rule.Index)
		x.accreteLens(ei, stage, lens, effFlow, dim, outcome, ci, stageRec,
			fmt.Sprintf("lens %s@%s rule %d amended %s → %s (effective flow %s; unpacking %s) via conflict %d: %s, resolved by mode %s → outcome %s.",
				lens.step.Lens, lens.step.Version, dp.rule.Index, dim, outcome, effFlow, lens.carriage.Unpacking, ci, class, mode, outcome))
		return
	}
	// The current posture stands (Preserve, or a resolution whose outcome
	// equals the standing posture): the divergence is disclosed.
	x.accreteLens(ei, stage, lens, effFlow, dim, cur, ci, stageRec,
		fmt.Sprintf("lens %s@%s rule %d declared %s → %s (effective flow %s; unpacking %s) against the standing posture via conflict %d: %s, resolved by mode %s → outcome %s; the standing posture %s is retained.",
			lens.step.Lens, lens.step.Version, dp.rule.Index, dim, dp.posture, effFlow, lens.carriage.Unpacking, ci, class, mode, outcome, cur))
}

// setLensPosture sets an entry's aggregate posture from a lens adjustment
// and moves the posture origin to the setting lens.
func (x *chainExecutor) setLensPosture(ei, dimIdx int, dim, posture string, stage int, lens *resolvedLens, ruleIndex int) {
	x.ies.Entries[ei].Attribution[dim] = posture
	x.origins[ei][dimIdx] = postureOrigin{
		kind:            originKindLens,
		stage:           stage,
		lens:            lens.step.Lens,
		version:         lens.step.Version,
		ruleIndex:       ruleIndex,
		constraintIndex: -1,
	}
}

// accreteLens appends one lens-adjustment accretion to an entry and records
// the adjustment against the stage under construction.
func (x *chainExecutor) accreteLens(ei, stage int, lens *resolvedLens, effFlow, dim, posture string, conflictIdx int, stageRec *StageRecord, explanation string) {
	x.ies.Entries[ei].Accretions = append(x.ies.Entries[ei].Accretions, Accretion{
		Stage:               stage,
		Lens:                lens.step.Lens,
		Version:             lens.step.Version,
		FlowType:            effFlow,
		Unpacking:           lens.carriage.Unpacking,
		Dimension:           dim,
		Posture:             posture,
		Source:              accretionSourceLens,
		ConstraintIndex:     -1,
		ConflictRecordIndex: conflictIdx,
		Explanation:         explanation,
	})
	stageRec.AdjustmentsApplied++
}

// originCarriage resolves the parsed carriage of the lens that set the
// current posture (nil for non-lens origins).
func (x *chainExecutor) originCarriage(origin postureOrigin) *lensCarriage {
	if origin.kind != originKindLens {
		return nil
	}
	return x.carriages[origin.lens+"@"+origin.version]
}

// applyConstraints applies the governance-scope confidence constraints after
// a stage's lens adjustments — governance governs finally. Per entry, the
// first applicable constraint in declared order binds; a bound entry is
// re-evaluated at every stage, so a lens that raises an entry above a
// governance floor within a stage sees the floor re-imposed at the stage
// boundary.
func (x *chainExecutor) applyConstraints(stage int, lens *resolvedLens, effFlow string, stageRec *StageRecord, indices []int) {
	if len(x.constraints) == 0 {
		return
	}
	processed := map[int]bool{}
	for _, pc := range x.constraints {
		for _, ei := range indices {
			if x.halted || processed[ei] {
				continue
			}
			e := &x.ies.Entries[ei]
			if !pc.spec.applies(e.Target) {
				continue
			}
			processed[ei] = true
			x.applyConstraint(stage, ei, pc, effFlow, stageRec)
		}
	}
}

// applyConstraint applies one governance threshold constraint to one entry's
// Selection Eligibility:
//
//	below threshold — the Ineligible governance floor: imposed cleanly when
//	the entry sits at its initial posture; imposed through a Threshold-class
//	Least-Privilege conflict when a lens or the substrate holds it Eligible;
//	re-affirmed without state change when it already stands Ineligible.
//	met threshold — disclosed without state change, never restoring
//	eligibility suppressed by interpretation; a divergence against a
//	lens-held or substrate-held Ineligible posture is recorded as a
//	Threshold-class Least-Privilege conflict whose outcome leaves the
//	standing posture in place.
func (x *chainExecutor) applyConstraint(stage, ei int, pc parsedConstraint, effFlow string, stageRec *StageRecord) {
	const dim = DimSelectionEligibility
	dimIdx := dimensionIndex(dim)
	e := &x.ies.Entries[ei]
	key := refKey(e.Target)
	derivedStr := x.derived[key]
	met := x.derivedNum[key] >= pc.threshold*confidenceScale
	cur := e.Attribution[dim]
	origin := x.origins[ei][dimIdx]
	party := "threshold constraint " + itoa(pc.index) + " (threshold " + pc.spec.Threshold + ")"

	bind := func(outcome string) {
		e.ConfidenceBinding = "constraint " + itoa(pc.index) + " (threshold " + pc.spec.Threshold + "): derived evaluation " + derivedStr + " — " + outcome
	}
	accrete := func(posture string, conflictIdx int, note string, floor bool) {
		e.Accretions = append(e.Accretions, Accretion{
			Stage:               stage,
			Lens:                "",
			Version:             "",
			FlowType:            effFlow,
			Unpacking:           "",
			Dimension:           dim,
			Posture:             posture,
			Source:              accretionSourceThreshold,
			ConstraintIndex:     pc.index,
			ConflictRecordIndex: conflictIdx,
			Explanation:         note,
		})
		if floor {
			stageRec.ThresholdFloors++
		}
	}
	conflict := func(declared, outcome string) int {
		rec := ConflictRecord{
			Stage:     stage,
			Dimension: dim,
			Current:   cur,
			Declared:  declared,
			Class:     conflictClassThreshold,
			Mode:      ConflictLeastPrivilege,
			Outcome:   outcome,
			Explanation: conflictExplanation(party, origin, ConflictRecord{
				Dimension: dim,
				Current:   cur,
				Declared:  declared,
				Class:     conflictClassThreshold,
				Mode:      ConflictLeastPrivilege,
				Outcome:   outcome,
			}),
		}
		x.conflicts = append(x.conflicts, rec)
		ci := len(x.conflicts) - 1
		stageRec.Conflicts = append(stageRec.Conflicts, ci)
		return ci
	}

	if met {
		if cur == PostureEligible {
			bind("met: disclosed without state change; the standing posture " + cur + " is retained")
			accrete(cur, -1,
				fmt.Sprintf("threshold constraint %d met: derived evaluation %s is at or above threshold %s — disclosed without state change; the standing posture %s is retained (a met threshold never restores eligibility suppressed by interpretation).",
					pc.index, derivedStr, pc.spec.Threshold, cur), false)
			return
		}
		if origin.kind == originKindLens || origin.kind == originKindSubstrate {
			ci := conflict(PostureEligible, cur)
			bind("met: divergence disclosed; the standing posture " + cur + " set by " + originDescription(origin) + " is retained")
			accrete(cur, ci,
				fmt.Sprintf("threshold constraint %d met against the standing posture %s set by %s — conflict %d (Threshold, mode Least Privilege): the standing posture %s is retained; a met threshold never restores eligibility suppressed by interpretation.",
					pc.index, cur, originDescription(origin), ci, cur), false)
			return
		}
		bind("met: disclosed without state change; the standing posture " + cur + " is retained")
		accrete(cur, -1,
			fmt.Sprintf("threshold constraint %d met: derived evaluation %s is at or above threshold %s — disclosed without state change; the standing posture %s is retained.",
				pc.index, derivedStr, pc.spec.Threshold, cur), false)
		return
	}

	// Below threshold: the Ineligible governance floor.
	if cur == PostureIneligible {
		bind("below threshold: the standing posture " + cur + " is re-affirmed")
		accrete(cur, -1,
			fmt.Sprintf("threshold constraint %d below threshold: derived evaluation %s falls under threshold %s — the standing posture %s is re-affirmed without state change.",
				pc.index, derivedStr, pc.spec.Threshold, cur), false)
		return
	}
	if origin.kind == originKindLens || origin.kind == originKindSubstrate {
		ci := conflict(PostureIneligible, PostureIneligible)
		x.ies.Entries[ei].Attribution[dim] = PostureIneligible
		x.origins[ei][dimIdx] = postureOrigin{kind: originKindThreshold, stage: stage, ruleIndex: -1, constraintIndex: pc.index}
		bind("below threshold: the Ineligible governance floor is imposed through conflict " + itoa(ci))
		accrete(PostureIneligible, ci,
			fmt.Sprintf("threshold constraint %d below threshold against the standing posture %s set by %s — conflict %d (Threshold, mode Least Privilege): the Ineligible governance floor is imposed (governance governs finally).",
				pc.index, cur, originDescription(origin), ci), true)
		return
	}
	x.ies.Entries[ei].Attribution[dim] = PostureIneligible
	x.origins[ei][dimIdx] = postureOrigin{kind: originKindThreshold, stage: stage, ruleIndex: -1, constraintIndex: pc.index}
	bind("below threshold: the Ineligible governance floor is imposed")
	accrete(PostureIneligible, -1,
		fmt.Sprintf("threshold constraint %d below threshold: derived evaluation %s falls under threshold %s — the Ineligible governance floor is imposed without contention (the dimension was at its declared initial posture; governance governs finally).",
			pc.index, derivedStr, pc.spec.Threshold), true)
}

// lensExecutionDigest derives the canonical execution digest: a SHA-256 over
// the lineage digests, the terminal eligibility digest, the flow and status,
// the attribution chain, and canonical renderings of the stage and conflict
// registers. The derivation is deterministic — no timestamps, no ambient
// state, no map-order dependence (PC-3).
func lensExecutionDigest(e *LensExecution) string {
	h := sha256.New()
	writeDigestLine(h, "perspective-id", e.PerspectiveID)
	writeDigestLine(h, "perspective-version", e.PerspectiveVersion)
	writeDigestLine(h, "perspective-execution-digest", e.PerspectiveExecutionDigest)
	writeDigestLine(h, "working-set-digest", e.WorkingSetDigest)
	writeDigestLine(h, "evaluation-digest", e.EvaluationDigest)
	writeDigestLine(h, "ies-digest", e.IESDigest)
	writeDigestLine(h, "flow-type", e.FlowType)
	writeDigestLine(h, "status", e.Status)
	writeDigestLine(h, "requested-by", e.RequestedBy)
	writeDigestLine(h, "executed-by", e.ExecutedBy)
	writeDigestLine(h, "provider", e.Provider)
	writeDigestLine(h, "knowledge-state", e.KnowledgeState)
	writeDigestLine(h, "reasoning-goal", e.ReasoningGoal)
	for i, s := range e.Stages {
		writeDigestLine(h, fmt.Sprintf("stage-%d", i), canonicalStage(s))
	}
	for i, c := range e.Conflicts {
		writeDigestLine(h, fmt.Sprintf("conflict-%d", i), canonicalConflict(c))
	}
	sum := h.Sum(nil)
	return hex.EncodeToString(sum)
}

// canonicalStage renders one stage record canonically.
func canonicalStage(s StageRecord) string {
	conflicts := make([]string, len(s.Conflicts))
	for i, c := range s.Conflicts {
		conflicts[i] = itoa(c)
	}
	return strings.Join([]string{
		itoa(s.Position), itoa(s.Stage), s.Lens, s.Version, s.CompositionMode,
		s.Unpacking, s.Participation, fmt.Sprintf("%t", s.Provisional),
		itoa(s.AdjustmentsApplied), strings.Join(conflicts, ","),
		itoa(s.ThresholdFloors), itoa(s.Partition), s.FlowType,
	}, "|")
}

// canonicalConflict renders one conflict record canonically.
func canonicalConflict(c ConflictRecord) string {
	return strings.Join([]string{
		itoa(c.Stage), c.Lens, c.Version, c.Dimension, c.Current, c.Declared,
		c.Class, c.Mode, c.Outcome, fmt.Sprintf("%t", c.Escalated), c.Explanation,
	}, "|")
}
