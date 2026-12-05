// Conflict execution — the ratified ADR-0123 D5 conflict machinery of the
// WS-C-2 lens runtime (AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 Addendum-09;
// DG-07 lens semantics; ADR-0123 D5 conflict execution doctrine).
//
// Field-level resolution within a lens's declared modes; composition-level
// precedence where lens-level resolutions combine; chain order determinism.
// Governance-class conflicts resolve ONLY by the Protected lens's declared
// Abort/Escalate governance value — protection is enforced by execution,
// never negotiated by it.
package lens

// Posture origin kinds (closed): how the current aggregate posture of an
// entry×dimension came to be. Substrate-origin postures never trigger
// Governance-class conflicts — a disclosed interpretation (a rehydrated
// substrate is consumed as an executed prior estate, not as a lens party).
const (
	originKindInitial   = "initial"
	originKindLens      = "lens"
	originKindThreshold = "threshold"
	originKindSubstrate = "substrate"
)

// postureOrigin records the provenance of the current aggregate posture of
// an entry×dimension: who set it, at which stage, by which declared surface.
type postureOrigin struct {
	kind string // initial | lens | threshold | substrate
	// stage is the 1-based stage that set the posture; 0 for initial and
	// substrate origins.
	stage int
	// lens / version identify the lens that last set the posture (empty for
	// non-lens origins).
	lens    string
	version string
	// ruleIndex is the 1-based declared rule that set the posture, or -1.
	ruleIndex int
	// constraintIndex is the 1-based declared constraint that set the
	// posture, or -1.
	constraintIndex int
}

// originDescription renders the origin as the DecidedBy designation used by
// the interpretation matrix (WS-C-2-D5).
func originDescription(o postureOrigin) string {
	switch o.kind {
	case originKindLens:
		return "lens " + o.lens + "@" + o.version + " stage " + itoa(o.stage) + " (rule " + itoa(o.ruleIndex) + ")"
	case originKindThreshold:
		return "threshold constraint " + itoa(o.constraintIndex)
	case originKindSubstrate:
		return "rehydrated substrate"
	default: // initial
		return "initial posture"
	}
}

// Conflict classes (closed). Class precedence: Governance > Threshold >
// Significance.
const (
	conflictClassGovernance   = "Governance"
	conflictClassThreshold    = "Threshold"
	conflictClassSignificance = "Significance"
)

// escalationClass is the governance escalation designation recorded for
// conflicts resolved by the Escalate mode: the later posture applies and
// execution continues, with the escalation disclosed as a first-class
// governance surface (ADR-0123 D5).
const escalationClass = "Conflict Escalation"

// ConflictRecord is one recorded conflict of the executing lens chain: who
// declared what against which current posture, under which class and mode,
// with which outcome — the audit substrate of conflict execution.
type ConflictRecord struct {
	// Stage is the 1-based stage at which the conflict surfaced.
	Stage int
	// Lens / Version identify the adjusting party: the lens whose declared
	// posture conflicted. Empty for constraint-driven conflicts — the
	// adjusting party is then the governance threshold constraint named in
	// the Explanation (constraints ride the Request, never lens carriage).
	Lens    string
	Version string
	// Dimension is the contested attribution dimension.
	Dimension string
	// Current is the current aggregate posture the declaration contested.
	Current string
	// Declared is the posture being declared.
	Declared string
	// Class is the conflict class (Governance / Threshold / Significance).
	Class string
	// Mode is the resolution mode applied (ADR-0123 D5).
	Mode string
	// Outcome is the resulting aggregate posture.
	Outcome string
	// Escalated records a Governance escalation: the later posture applied
	// and execution continued under the declared Escalate governance value.
	Escalated bool
	// Explanation is the self-contained explanation of the conflict and its
	// resolution.
	Explanation string
}

// conflictClass determines the class of a conflict between an adjusting
// lens carriage (declaring a posture) and the current aggregate posture
// origin, with thresholdParty recording whether a governance threshold
// constraint is a party to the contention. Class precedence: Governance >
// Threshold > Significance.
//
// Governance iff the adjusting lens composition is Protected, OR the lens
// that last set the current aggregate (from the executing chain) is
// Protected — protection binds in either direction. Substrate-origin
// postures never trigger Governance (disclosed interpretation: a rehydrated
// substrate is consumed as an executed prior estate, not as a lens party).
// Threshold applies when a threshold constraint is a party. Otherwise the
// conflict is Significance.
func conflictClass(adjusting *lensCarriage, origin postureOrigin, originLens *lensCarriage, thresholdParty bool) string {
	if origin.kind != originKindSubstrate {
		if adjusting.CompositionMode == CompositionProtected {
			return conflictClassGovernance
		}
		if origin.kind == originKindLens && originLens != nil &&
			originLens.CompositionMode == CompositionProtected {
			return conflictClassGovernance
		}
	}
	if thresholdParty {
		return conflictClassThreshold
	}
	return conflictClassSignificance
}

// compositionResolution maps a lens composition mode to its resolution
// posture under composition-level precedence (ADR-0123 D5): Override maps
// to Override, Merge to Merge, Protected to its declared governance value;
// Additive carries no composition posture — later-wins (Override).
func compositionResolution(c *lensCarriage) string {
	switch c.CompositionMode {
	case CompositionOverride:
		return ConflictOverride
	case CompositionMerge:
		return ConflictMerge
	case CompositionProtected:
		return c.ProtectedConflict
	default: // Additive: later-wins
		return ConflictOverride
	}
}

// interLensMode resolves the mode of an inter-lens conflict — the adjusting
// lens's reduced declared posture versus the current aggregate posture set
// by a different origin — under composition-level precedence:
//
//	Governance class: the Protected party's declared governance value
//	(Abort/Escalate only — protection is enforced, never negotiated).
//	Threshold class: Least Privilege, unconditional (governance governs
//	finally; the most restrictive posture stands).
//	Significance class: the composition-mode mapping, with the Additive
//	posture deferring to the adjusting rule's declared field-level mode
//	where present, else later-wins.
func interLensMode(adjusting *lensCarriage, class string, originLens *lensCarriage, rule adjustmentRule) string {
	switch class {
	case conflictClassGovernance:
		if adjusting.CompositionMode == CompositionProtected {
			return adjusting.ProtectedConflict
		}
		if originLens != nil && originLens.CompositionMode == CompositionProtected {
			return originLens.ProtectedConflict
		}
		return ConflictLeastPrivilege
	case conflictClassThreshold:
		return ConflictLeastPrivilege
	default:
		if trimNonEmpty(rule.ResolutionMode) {
			return rule.ResolutionMode
		}
		return compositionResolution(adjusting)
	}
}

// intraLensMode resolves the mode of an intra-lens conflict — two rules of
// the same lens declaring differing postures on the same entry×dimension,
// reduced pairwise in declared order — under the field-level chain: the
// later rule's declared mode, then the earlier rule's declared mode, then
// the composition mapping (Protected → governance value; Override →
// Override; Merge → Merge; Additive → later-wins). A disclosed
// implementation interpretation of ADR-0123 D5, carried in the WS-C-2
// deliverables.
func intraLensMode(c *lensCarriage, laterMode, earlierMode string) string {
	if trimNonEmpty(laterMode) {
		return laterMode
	}
	if trimNonEmpty(earlierMode) {
		return earlierMode
	}
	return compositionResolution(c)
}

// mergedPosture returns the merged posture of a dimension: the reconcile-to-
// neutral posture (ranked dimensions merge to Unchanged; eligibility merges
// to the restrictive Ineligible; visibility merges to the restrictive
// Suppressed).
func mergedPosture(dim string) string {
	switch {
	case rankedDimension(dim):
		return PostureUnchanged
	case dim == DimSelectionEligibility:
		return PostureIneligible
	default: // DimVisibility
		return PostureSuppressed
	}
}

// leastPrivilegePosture returns the most restrictive posture of a dimension
// (ranked dimensions diminish to Diminished; eligibility and visibility
// resolve to their restrictive postures).
func leastPrivilegePosture(dim string) string {
	switch {
	case rankedDimension(dim):
		return PostureDiminished
	case dim == DimSelectionEligibility:
		return PostureIneligible
	default: // DimVisibility
		return PostureSuppressed
	}
}

// resolveOutcome returns the resulting aggregate posture for a conflict
// resolved under the given mode.
//
//	Override / Escalate: the later (declared) posture stands.
//	Preserve: the earlier (current) posture stands; the divergence is
//	recorded.
//	Merge: the merged posture of the dimension.
//	Least Privilege: the most restrictive posture of the dimension.
//	Abort: the outcome posture is moot — execution halts.
func resolveOutcome(mode, earlier, later, dim string) string {
	switch mode {
	case ConflictOverride, ConflictEscalate:
		return later
	case ConflictPreserve:
		return earlier
	case ConflictMerge:
		return mergedPosture(dim)
	case ConflictLeastPrivilege:
		return leastPrivilegePosture(dim)
	default: // Abort: the outcome posture is moot — execution halts
		return later
	}
}

// ruleDesignation renders the declared surface of an adjustment rule as the
// party designation used in conflict explanations.
func ruleDesignation(lensID, version string, r adjustmentRule) string {
	return "lens " + lensID + "@" + version + " (rule " + itoa(r.Index) + ": " +
		r.Dimension + " → " + r.Posture + ")"
}

// conflictExplanation renders the self-contained explanation of a recorded
// conflict: what was declared against what, under which class, resolved by
// which mode to which outcome.
func conflictExplanation(party string, origin postureOrigin, rec ConflictRecord) string {
	text := party + " conflicts with the current aggregate posture " + rec.Current +
		" set by " + originDescription(origin) + " — conflict class " + rec.Class +
		", resolved by mode " + rec.Mode + ": outcome " + rec.Outcome + "."
	if rec.Escalated {
		text = escalationClass + ": " + text +
			" The later posture applies and execution continues under the declared Escalate governance value (ADR-0123 D5)."
	}
	if rec.Mode == ConflictAbort {
		text += " Execution halts: the Abort governance value ends the lens chain; remaining stages are skipped and no synthesis is produced."
	}
	return text
}
