// Lens carriage — the declared interpretive vocabulary of FA-LENS records
// and the closed parsing surfaces of the WS-C-2 runtime (ADDENDUM-09; DG-07
// lens semantics; ADR-0123 D5 conflict execution; IA-05 §4.4 attribution
// dimensions).
//
// Every vocabulary is closed and declared-never-inferred: the runtime reads
// carriage, it never invents it. An absent required key is a typed ET-1
// refusal ("the runtime reads, never invents"), never a default.
package lens

import (
	"fmt"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// The six attribution-state dimensions (IA-05 §4.4). Every interpretive
// eligibility entry carries an aggregate posture per dimension; lens
// adjustments and governance threshold constraints amend these postures
// action-scoped — the underlying record corpus is never touched (IWS-3;
// DG-06 PC-1).
const (
	DimRelevance            = "Relevance"
	DimPriority             = "Priority"
	DimInterpretiveWeight   = "Interpretive Weight"
	DimNarrativeImportance  = "Narrative Importance"
	DimSelectionEligibility = "Selection Eligibility"
	DimVisibility           = "Visibility"
)

// dimensions is the closed dimension set in declared order (IA-05 §4.4).
var dimensions = []string{
	DimRelevance,
	DimPriority,
	DimInterpretiveWeight,
	DimNarrativeImportance,
	DimSelectionEligibility,
	DimVisibility,
}

// dimensionSet is the closed dimension membership set.
var dimensionSet = map[string]bool{
	DimRelevance:            true,
	DimPriority:             true,
	DimInterpretiveWeight:   true,
	DimNarrativeImportance:  true,
	DimSelectionEligibility: true,
	DimVisibility:           true,
}

// rankedDimension reports whether the dimension is a ranked significance
// dimension (declarable postures Elevated/Diminished; aggregate-only initial
// posture Unchanged).
func rankedDimension(dim string) bool {
	switch dim {
	case DimRelevance, DimPriority, DimInterpretiveWeight, DimNarrativeImportance:
		return true
	}
	return false
}

// Postures. Ranked dimensions declare {Elevated, Diminished} with the
// aggregate-only initial posture Unchanged; Selection Eligibility declares
// {Eligible, Ineligible} with initial Eligible; Visibility declares
// {Admitted, Suppressed} with initial Admitted — suppression narrows, never
// widens (DG-09).
const (
	PostureUnchanged  = "Unchanged"
	PostureElevated   = "Elevated"
	PostureDiminished = "Diminished"
	PostureEligible   = "Eligible"
	PostureIneligible = "Ineligible"
	PostureAdmitted   = "Admitted"
	PostureSuppressed = "Suppressed"
)

// initialPosture returns the declared initial aggregate posture of a
// dimension.
func initialPosture(dim string) string {
	switch {
	case rankedDimension(dim):
		return PostureUnchanged
	case dim == DimSelectionEligibility:
		return PostureEligible
	default: // DimVisibility
		return PostureAdmitted
	}
}

// declarablePosture reports whether the posture is declarable for the
// dimension (closed per-dimension posture vocabulary).
func declarablePosture(dim, posture string) bool {
	switch {
	case rankedDimension(dim):
		return posture == PostureElevated || posture == PostureDiminished
	case dim == DimSelectionEligibility:
		return posture == PostureEligible || posture == PostureIneligible
	default: // DimVisibility
		return posture == PostureAdmitted || posture == PostureSuppressed
	}
}

// Composition modes of a lens (DG-07 DP-L4 posture; ADR-0123 D5
// composition-level precedence). REQUIRED on every lens Configuration.
const (
	CompositionAdditive  = "Additive"
	CompositionOverride  = "Override"
	CompositionMerge     = "Merge"
	CompositionProtected = "Protected"
)

// compositionModes is the closed composition-mode set.
var compositionModes = map[string]bool{
	CompositionAdditive:  true,
	CompositionOverride:  true,
	CompositionMerge:     true,
	CompositionProtected: true,
}

// Unpacking postures of a lens (recorded posture only — the runtime holds
// references, never content; content-level unpacking is provider/WS-D
// territory and is SILENT here). REQUIRED on every lens Configuration.
const (
	UnpackingOpaque  = "Opaque"
	UnpackingPartial = "Partial"
	UnpackingFull    = "Full"
)

// unpackingModes is the closed unpacking set.
var unpackingModes = map[string]bool{
	UnpackingOpaque:  true,
	UnpackingPartial: true,
	UnpackingFull:    true,
}

// Resolution modes (ADR-0123 D5 six ratified modes). Declared per
// adjustment rule (field level) and mapped from composition modes /
// governance values at conflict execution.
const (
	ConflictOverride       = "Override"
	ConflictMerge          = "Merge"
	ConflictPreserve       = "Preserve"
	ConflictAbort          = "Abort"
	ConflictEscalate       = "Escalate"
	ConflictLeastPrivilege = "Least Privilege"
)

// conflictModes is the closed resolution-mode set (ADR-0123 D5).
var conflictModes = map[string]bool{
	ConflictOverride:       true,
	ConflictMerge:          true,
	ConflictPreserve:       true,
	ConflictAbort:          true,
	ConflictEscalate:       true,
	ConflictLeastPrivilege: true,
}

// Governance carriage: a Protected lens declares how conflicts involving its
// composition resolve — only Abort or Escalate (ADR-0123 D5: protection is
// enforced by execution, never negotiated by it). Required exactly when the
// composition mode is Protected; refused on every other lens.
const governanceProtectedConflictKey = "Protected Conflict"

// protectedConflictValues is the closed Protected Conflict value set.
var protectedConflictValues = map[string]bool{
	ConflictAbort:    true,
	ConflictEscalate: true,
}

// Carriage keys (implementation posture, disclosed in the WS-C-2-D8
// reference guide — the ratified lens configuration vocabulary is deferred;
// CAND-0118/CAND-0126).
const (
	carriageCompositionMode = "Composition Mode"
	carriageUnpacking       = "Unpacking"
	carriageAdjustments     = "Adjustments"
	ruleKeyDimension        = "Dimension"
	ruleKeyClass            = "Class"
	ruleKeyIdentifier       = "Identifier"
	ruleKeyPosture          = "Posture"
	ruleKeyResolutionMode   = "Resolution Mode"
)

// adjustmentRule is one declared interpretive adjustment of a lens: a
// selector-scoped posture amendment on one attribution-state dimension.
type adjustmentRule struct {
	Dimension      string
	Class          string // selector: exact target-class match (required)
	Identifier     string // selector: exact identifier match (required)
	Posture        string
	ResolutionMode string // optional field-level mode (ADR-0123 D5)
	Index          int    // 1-based declared position within the lens
}

// applies reports whether the rule's declared selectors match the target
// reference (every specified selector must match exactly — the
// selection-rule matching semantics, carried forward). At least one selector
// is required at parse time: a whole-IES adjustment is refused (an
// undisclosed whole-corpus amendment would be an override surface).
func (r adjustmentRule) applies(ref gen.RecordReference) bool {
	if trimNonEmpty(r.Class) && r.Class != ref.TargetClass {
		return false
	}
	if trimNonEmpty(r.Identifier) && r.Identifier != ref.Identifier {
		return false
	}
	return true
}

// lensCarriage is the parsed declared carriage of one lens record:
// composition mode, unpacking posture, the ordered adjustment sequence and
// the Protected Conflict governance value (Protected lenses only).
type lensCarriage struct {
	CompositionMode   string
	Unpacking         string
	Adjustments       []adjustmentRule
	ProtectedConflict string // governance value; non-empty exactly when Protected
}

// parseLensCarriage parses and validates the declared carriage of a loaded
// lens. Composition Mode and Unpacking are REQUIRED (absence is ET-1 — the
// runtime reads, never invents); Adjustments is an optional sequence over
// the closed rule-key set with at least one selector per rule and a posture
// declarable for the rule's dimension; the Protected Conflict governance
// value is required exactly when the composition mode is Protected and
// refused on every other lens.
func parseLensCarriage(l *Loaded) (*lensCarriage, error) {
	cfg := l.Record.Configuration
	rawMode, ok := cfg[carriageCompositionMode]
	if !ok {
		return nil, store.ET1("execute", "", "Configuration",
			"lens "+l.Record.Id+"@"+l.Record.Version+" carries no Composition Mode "+
				"carriage: the composition mode is required declared posture — the runtime "+
				"reads, never invents (DG-07)")
	}
	mode := scalarString(rawMode)
	if !compositionModes[mode] {
		return nil, store.ET1("execute", "E-ENUM-MEMBERSHIP", "Configuration",
			"lens "+l.Record.Id+"@"+l.Record.Version+" Composition Mode must be a member "+
				"of the closed set {Additive, Override, Merge, Protected}: "+mode)
	}
	rawUnpack, ok := cfg[carriageUnpacking]
	if !ok {
		return nil, store.ET1("execute", "", "Configuration",
			"lens "+l.Record.Id+"@"+l.Record.Version+" carries no Unpacking carriage: "+
				"the unpacking posture is required declared posture — the runtime reads, "+
				"never invents (DG-07)")
	}
	unpack := scalarString(rawUnpack)
	if !unpackingModes[unpack] {
		return nil, store.ET1("execute", "E-ENUM-MEMBERSHIP", "Configuration",
			"lens "+l.Record.Id+"@"+l.Record.Version+" Unpacking must be a member of the "+
				"closed set {Opaque, Partial, Full}: "+unpack)
	}

	adjustments := []adjustmentRule{}
	if rawAdj, present := cfg[carriageAdjustments]; present {
		items, ok := rawAdj.([]any)
		if !ok {
			return nil, store.ET1("execute", "", "Configuration",
				"lens "+l.Record.Id+"@"+l.Record.Version+" Adjustments carriage must be a sequence of mappings")
		}
		for i, item := range items {
			entry, ok := item.(map[string]any)
			if !ok {
				return nil, store.ET1("execute", "", "Configuration",
					"lens "+l.Record.Id+"@"+l.Record.Version+" adjustment "+itoa(i+1)+" must be a mapping")
			}
			rule, err := parseAdjustmentRule(l, entry, i+1)
			if err != nil {
				return nil, err
			}
			adjustments = append(adjustments, rule)
		}
	}

	protected := ""
	if mode == CompositionProtected {
		rawGov, ok := l.Record.GovernanceRules[governanceProtectedConflictKey]
		if !ok {
			return nil, store.ET1("execute", "", "Governance Rules",
				"lens "+l.Record.Id+"@"+l.Record.Version+" declares the Protected "+
					"composition mode without the required "+governanceProtectedConflictKey+
					" governance value: a Protected lens declares how conflicts involving "+
					"its composition resolve — Abort or Escalate only (ADR-0123 D5)")
		}
		protected = scalarString(rawGov)
		if !protectedConflictValues[protected] {
			return nil, store.ET1("execute", "E-ENUM-MEMBERSHIP", "Governance Rules",
				"lens "+l.Record.Id+"@"+l.Record.Version+" "+governanceProtectedConflictKey+
					" must be a member of the closed set {Abort, Escalate} (ADR-0123 D5): "+protected)
		}
	} else if _, present := l.Record.GovernanceRules[governanceProtectedConflictKey]; present {
		return nil, store.ET1("execute", "", "Governance Rules",
			"lens "+l.Record.Id+"@"+l.Record.Version+" carries a "+governanceProtectedConflictKey+
				" governance value without the Protected composition mode: the governance "+
				"key is refused on every non-Protected lens")
	}

	return &lensCarriage{
		CompositionMode:   mode,
		Unpacking:         unpack,
		Adjustments:       adjustments,
		ProtectedConflict: protected,
	}, nil
}

// parseAdjustmentRule parses one adjustment rule over the closed key set
// {Dimension, Class, Identifier, Posture, Resolution Mode}: an unknown key is
// refused; Dimension and Posture are required and must be members of their
// closed vocabularies; at least one selector is required; the optional
// Resolution Mode must be a ratified mode (ADR-0123 D5).
func parseAdjustmentRule(l *Loaded, entry map[string]any, index int) (adjustmentRule, error) {
	for key := range entry {
		switch key {
		case ruleKeyDimension, ruleKeyClass, ruleKeyIdentifier, ruleKeyPosture, ruleKeyResolutionMode:
		default:
			return adjustmentRule{}, store.ET1("execute", "", "Configuration",
				"lens "+l.Record.Id+"@"+l.Record.Version+" adjustment "+itoa(index)+
					" carries the unknown key "+key+": the adjustment surface is closed over "+
					"{Dimension, Class, Identifier, Posture, Resolution Mode}")
		}
	}
	dim := scalarString(entry[ruleKeyDimension])
	if !dimensionSet[dim] {
		return adjustmentRule{}, store.ET1("execute", "E-ENUM-MEMBERSHIP", "Configuration",
			"lens "+l.Record.Id+"@"+l.Record.Version+" adjustment "+itoa(index)+
				" Dimension must be a member of the closed six-dimension set (IA-05 §4.4): "+dim)
	}
	posture := scalarString(entry[ruleKeyPosture])
	if !declarablePosture(dim, posture) {
		return adjustmentRule{}, store.ET1("execute", "E-ENUM-MEMBERSHIP", "Configuration",
			"lens "+l.Record.Id+"@"+l.Record.Version+" adjustment "+itoa(index)+
				" Posture "+posture+" is not declarable for dimension "+dim)
	}
	class := scalarString(entry[ruleKeyClass])
	identifier := scalarString(entry[ruleKeyIdentifier])
	if !trimNonEmpty(class) && !trimNonEmpty(identifier) {
		return adjustmentRule{}, store.ET1("execute", "", "Configuration",
			"lens "+l.Record.Id+"@"+l.Record.Version+" adjustment "+itoa(index)+
				" must carry at least one selector (Class or Identifier): a whole-IES "+
				"adjustment is refused — an undisclosed whole-corpus amendment would be an "+
				"override surface")
	}
	resolution := scalarString(entry[ruleKeyResolutionMode])
	if trimNonEmpty(resolution) && !conflictModes[resolution] {
		return adjustmentRule{}, store.ET1("execute", "E-ENUM-MEMBERSHIP", "Configuration",
			"lens "+l.Record.Id+"@"+l.Record.Version+" adjustment "+itoa(index)+
				" Resolution Mode must be a ratified resolution mode (ADR-0123 D5): "+resolution)
	}
	return adjustmentRule{
		Dimension:      dim,
		Class:          class,
		Identifier:     identifier,
		Posture:        posture,
		ResolutionMode: resolution,
		Index:          index,
	}, nil
}

// ConfidenceConstraint is one declared governance-scope confidence
// constraint on the execution Request (RT-7 posture): a threshold floor over
// the weighted evaluation of selector-matched entries. Constraints are
// governance scope, never lens carriage — they ride the Request and are
// applied after each stage's lens adjustments (governance governs finally).
// A constraint below whose threshold the entry's weighted evaluation falls
// imposes the Ineligible governance floor on Selection Eligibility; a met
// threshold is disclosed without imposing a floor and never restores
// eligibility suppressed by interpretation (Least Privilege governs all
// constraint conflicts — the threshold/governance stands, ADR-0123 D5).
type ConfidenceConstraint struct {
	Class      string // selector: exact target-class match
	Identifier string // selector: exact identifier match
	Threshold  string // decimal in [0,1], at most six fractional digits
}

// applies reports whether the constraint's declared selectors match the
// target reference (every specified selector must match exactly). A
// constraint may declare no selectors: a whole-IES threshold floor is a
// legitimate declared governance scope — governance is not an interpretive
// adjustment surface and is not subject to the lens-selector floor.
func (c ConfidenceConstraint) applies(ref gen.RecordReference) bool {
	if trimNonEmpty(c.Class) && c.Class != ref.TargetClass {
		return false
	}
	if trimNonEmpty(c.Identifier) && c.Identifier != ref.Identifier {
		return false
	}
	return true
}

// validateConstraint validates one declared constraint: a Threshold that is
// an unsigned decimal in [0,1] with at most six fractional digits (the
// closed confidence scalar surface, DP-P6 action-scoped derivation posture).
func validateConstraint(index int, c ConfidenceConstraint) (int64, error) {
	num, err := parseThresholdDecimal(index, c.Threshold)
	if err != nil {
		return 0, err
	}
	return num, nil
}

// confidenceScale is the closed six-fractional-digit scale shared with the
// perspective evaluation estate (mirrored; the certified perspective surface
// is consumed exactly as produced).
const confidenceScale = int64(1000000)

// parseThresholdDecimal parses a governance threshold scalar: an unsigned
// decimal in [0,1] with a single integer digit and at most six fractional
// digits, into the exact integer numerator at the confidence scale. The
// surface is closed and disclosed: no sign, no exponent, no leading zeros,
// no precision beyond six fractional digits. This parser mirrors the
// certified parseConfidenceDecimal surface of the perspective evaluation
// estate at the same scale (the perspective package is consumed exactly as
// produced and never modified).
func parseThresholdDecimal(index int, s string) (int64, error) {
	field := "ConfidenceConstraints[" + itoa(index) + "].Threshold"
	refuse := func(reason string) (int64, error) {
		return 0, store.ET1("execute", "", field,
			fmt.Sprintf("%s %q is not a canonical confidence value: %s — the closed governance "+
				"surface accepts unsigned decimals in [0,1] with at most six fractional digits "+
				"(DP-P6 action-scoped posture; ADDENDUM-09 §4)", field, s, reason))
	}
	if !trimNonEmpty(s) {
		return refuse("the value is empty")
	}
	intPart, fracPart := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, fracPart = s[:i], s[i+1:]
	}
	if len(intPart) != 1 || intPart[0] < '0' || intPart[0] > '9' {
		return refuse("the integer part must be the single digit 0 or 1")
	}
	if intPart[0] == '1' && len(fracPart) > 0 {
		for i := 0; i < len(fracPart); i++ {
			if fracPart[i] != '0' {
				return refuse("the value exceeds 1")
			}
		}
	}
	if len(fracPart) > 6 {
		return refuse("more than six fractional digits")
	}
	for i := 0; i < len(fracPart); i++ {
		if fracPart[i] < '0' || fracPart[i] > '9' {
			return refuse("a non-digit fractional digit")
		}
	}
	num := int64(intPart[0]-'0') * confidenceScale
	for i := 0; i < len(fracPart); i++ {
		num += int64(fracPart[i]-'0') * pow10(5-i)
	}
	if num > confidenceScale {
		return refuse("the value exceeds 1")
	}
	return num, nil
}

// pow10 returns 10**n for small n.
func pow10(n int) int64 {
	out := int64(1)
	for i := 0; i < n; i++ {
		out *= 10
	}
	return out
}

// parseDerivedEvaluation parses a rendered derived-evaluation decimal (the
// exact 12-fractional-digit rendering of the perspective evaluation estate)
// back into its exact numerator at the 12-fractional-digit scale, so
// threshold comparison never re-renders or rounds. The rendering is exact by
// construction (the product of two ≤6-fractional-digit decimals is
// representable in twelve fractional digits), so the parse is exact too.
func parseDerivedEvaluation(s string) (int64, error) {
	if !trimNonEmpty(s) {
		return 0, store.ET1("execute", "", "DerivedEvaluation", "derived evaluation is empty")
	}
	intPart, fracPart := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, fracPart = s[:i], s[i+1:]
	}
	if len(fracPart) > 12 {
		return 0, store.ET1("execute", "", "DerivedEvaluation", "derived evaluation carries more than twelve fractional digits")
	}
	num := int64(0)
	for i := 0; i < len(intPart); i++ {
		if intPart[i] < '0' || intPart[i] > '9' {
			return 0, store.ET1("execute", "", "DerivedEvaluation", "derived evaluation carries a non-digit integer part: "+s)
		}
		num = num*10 + int64(intPart[i]-'0')
	}
	frac := int64(0)
	for i := 0; i < len(fracPart); i++ {
		if fracPart[i] < '0' || fracPart[i] > '9' {
			return 0, store.ET1("execute", "", "DerivedEvaluation", "derived evaluation carries a non-digit fractional digit: "+s)
		}
		frac = frac*10 + int64(fracPart[i]-'0')
	}
	frac *= pow10(12 - len(fracPart))
	return num*confidenceScale*confidenceScale + frac, nil
}

// derivedScale is the exact 12-fractional-digit scale of the derived
// evaluation estate.
const derivedScale = confidenceScale * confidenceScale
