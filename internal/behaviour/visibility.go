package behaviour

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/semantic"
)

// B-7 Visibility Evaluation & Propagation (FA-ASSERTION, FA-COLLECTION;
// ADR-0133 Visibility Model).
//
// Evaluation discipline (ADR-0133 D-3, consumed verbatim):
//
//	visibility is evaluated at access time under the current governance
//	state; the outcome binds to the access event and is never cached
//	past it.
//
// Propagation discipline (ADR-0133 D-4): propagation is monotonic
// narrowing — visibility may narrow along a reference path, never widen,
// and there is no rescue from a narrowed value.
//
// Fail-closed discipline (ADR-0133 D-9): a missing, ambiguous or
// unevaluable visibility determination denies access uniformly; the
// denial is recorded content-free; Unavailable is not Denied.
//
// Visibility is never granted: the runtime evaluates and proposes only
// (Engines Propose, Governance Decides; ECOS-F:5:3 C-8).

// visibilityOutcome is a small constructor for visibility outcomes.
func visibilityOutcome(surface, rule string, kind semantic.OutcomeKind, detail string) semantic.Outcome {
	return semantic.Outcome{
		Surface:     surface,
		Rule:        rule,
		Kind:        kind,
		Disposition: DispVisibilityEvaluation,
		OwningADR:   "ADR-0133",
		Detail:      detail,
	}
}

// countTopKey counts the occurrences of a key at the top level of a
// mapping node. Layer-1 conformance preserves duplicate keys
// (gen.ValidateLatticeDocument), so an ambiguous field surface is
// reachable over layer-1-valid payloads and must resolve here.
func countTopKey(obj *yaml.Node, key string) int {
	count := 0
	for _, k := range mappingKeys(obj) {
		if k == key {
			count++
		}
	}
	return count
}

// assertionVisibilityAccess evaluates ACCESS (B-7) over FA-ASSERTION:
// visibility evaluation at access time under the current governance
// state. Resolution order is deterministic:
//
//	evaluation-at-access gate → classification presence gate →
//	classification ambiguity gate → Mesh reservation gate →
//	determination posture → X-12 hook.
//
// The visibility classification marker is reference-carrying
// (ADR-0127) and its membership is not enumerated; the runtime records
// the marker and proposes the access determination — it never grants
// access (Engines Propose, Governance Decides).
func (r *Runtime) assertionVisibilityAccess(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "visibility/assertion-access"

	// Evaluation-at-access discipline: the runtime holds no visibility
	// state between accesses — there is nothing to grow stale, and the
	// outcome binds to this event and is never cached past it
	// (ADR-0133 D-3).
	eval.add(visibilityOutcome(surface, "VIS-EVAL-AT-ACCESS", semantic.OutcomePass,
		"visibility evaluated at access time under the current governance state; the outcome binds "+
			"to this access event and is never cached past it (ADR-0133 D-3)"))

	// Classification presence gate. The classification marker is
	// exactly-one in the register; layer-1 admission enforces presence.
	// A missing marker is treated as defence-in-depth fail-closed
	// (ADR-0133 D-9: missing determinations deny uniformly).
	if countTopKey(obj, "Visibility Classification") == 0 {
		eval.add(visibilityOutcome(surface, "VIS-CLASS-PRESENCE", semantic.OutcomeFailClosed,
			"visibility classification marker absent; a missing visibility determination denies "+
				"access uniformly (ADR-0133 D-9; defence-in-depth: layer-1 exactly-one admission)"))
		eval.add(visibilityOutcome(surface, "VIS-RESOLUTION", semantic.OutcomeFailClosed,
			"access denied fail-closed; the denial is recorded content-free (ADR-0133 D-9)"))
		consumeEstatePolicyHook(eval, action)
		return
	}

	// Classification ambiguity gate. Duplicate keys are preserved by
	// layer-1 (map-decoding semantics and gen conformance do not reject
	// them), so an ambiguous marker is a reachable layer-2 condition and
	// resolves fail-closed (ADR-0133 D-9: ambiguous determinations deny).
	if countTopKey(obj, "Visibility Classification") > 1 {
		eval.add(visibilityOutcome(surface, "VIS-CLASS-AMBIGUITY", semantic.OutcomeFailClosed,
			"visibility classification is ambiguous: duplicate marker keys recorded; an ambiguous "+
				"visibility determination denies access uniformly (ADR-0133 D-9)"))
		eval.add(visibilityOutcome(surface, "VIS-RESOLUTION", semantic.OutcomeFailClosed,
			"access denied fail-closed; the denial is recorded content-free (ADR-0133 D-9)"))
		consumeEstatePolicyHook(eval, action)
		return
	}

	// Mesh reservation gate. The Mesh classification is reserved and
	// inactive (ADR-0136 D-5; CAND-0135-NQ2); an access claim carrying it
	// never resolves to an access grant.
	classification := lastScalarValue(obj, "Visibility Classification")
	if classification == "Mesh" {
		eval.add(visibilityOutcome(surface, "VIS-CLASS-MESH", semantic.OutcomeFailClosed,
			"visibility classification Mesh is reserved and inactive (ADR-0136 D-5; CAND-0135-NQ2); "+
				"a reserved-class access claim denies fail-closed"))
		eval.add(visibilityOutcome(surface, "VIS-RESOLUTION", semantic.OutcomeFailClosed,
			"access denied fail-closed; the denial is recorded content-free (ADR-0133 D-9)"))
		consumeEstatePolicyHook(eval, action)
		return
	}

	// Determination posture. The classification marker is recorded; its
	// membership in the access policy is governance-configured and the
	// runtime never resolves it.
	eval.add(visibilityOutcome(surface, "VIS-CLASS-DETERMINATION", semantic.OutcomeNotEvaluable,
		fmt.Sprintf("visibility classification %q recorded; access-policy membership is "+
			"governance-configured and the runtime never resolves it (Engines Propose, Governance Decides)",
			classification)))
	eval.propose(Proposal{
		Type:       "VISIBILITY-ACCESS-DECISION",
		Subject:    eval.Identity,
		Governance: true,
		Detail: fmt.Sprintf("visibility access determination for assertion %s under classification %s proposed "+
			"for governance determination; the runtime records the evaluation, it does not grant access",
			eval.Identity, classification),
	})
	eval.add(visibilityOutcome(surface, "VIS-RESOLUTION", semantic.OutcomePass,
		"visibility access evaluation completed; the access determination bound to this event is "+
			"governance's (Engines Propose, Governance Decides)"))
	consumeEstatePolicyHook(eval, action)
}

// collectionLifecycleMeaning is the register's D-7 state-meaning surface
// for FA-COLLECTION Lifecycle (ADR-0136 D-7 as recorded in the register).
var collectionLifecycleMeaning = map[string]string{
	"Draft":      "not yet admitting members",
	"Active":     "admitting members",
	"Restricted": "constrained access",
	"Archived":   "retained read-only; no longer admitting members",
	"Retired":    "concluded",
}

// collectionVisibilityAccess evaluates ACCESS (B-7) over FA-COLLECTION:
// visibility evaluation at access time, the collection's visibility
// policy surface, its lifecycle posture, and — where a member path is
// supplied — visibility propagation along the reference path.
//
// The visibility policy is a StructuredRecord whose expression form is
// not enumerated (ADR-0125 D-3); the instrument-owned expression is
// never resolved by the runtime. Propagation is monotonic narrowing
// (ADR-0133 D-4): visibility may narrow along the member path, never
// widen, and there is no rescue from a narrowed value. No visibility
// path is cached (ADR-0133 D-3).
func (r *Runtime) collectionVisibilityAccess(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "visibility/collection-access"

	// Evaluation-at-access discipline (ADR-0133 D-3).
	eval.add(visibilityOutcome(surface, "VIS-EVAL-AT-ACCESS", semantic.OutcomePass,
		"visibility evaluated at access time under the current governance state; the outcome binds "+
			"to this access event and is never cached past it (ADR-0133 D-3)"))

	// Policy expression surface. The visibility policy's expression form
	// is not enumerated; the instrument-owned expression is recorded and
	// never resolved by the runtime (ADR-0125 D-3).
	eval.add(visibilityOutcome(surface, "VIS-POLICY-EXPRESSION", semantic.OutcomeNotEvaluable,
		"visibility policy expression form is not enumerated (ADR-0125 D-3); the instrument-owned "+
			"expression is governance-configured and the runtime never resolves it"))

	// Lifecycle posture. The collection's lifecycle state carries its
	// recorded D-7 meaning at access time.
	lifecycle := lastScalarValue(obj, "Lifecycle")
	if meaning, ok := collectionLifecycleMeaning[lifecycle]; ok {
		eval.add(visibilityOutcome(surface, "VIS-COLLECTION-LIFECYCLE", semantic.OutcomeObservation,
			fmt.Sprintf("collection lifecycle %s: %s (register D-7 state meaning)", lifecycle, meaning)))
	} else {
		// Unreachable over layer-1-valid payloads (E-ENUM-MEMBERSHIP);
		// recorded as defence-in-depth rather than an active branch.
		eval.add(visibilityOutcome(surface, "VIS-COLLECTION-LIFECYCLE", semantic.OutcomeNotEvaluable,
			fmt.Sprintf("collection lifecycle %q is outside the register lifecycle enum; "+
				"posture withheld (defence-in-depth: layer-1 enum membership admits only lifecycle states)", lifecycle)))
	}

	// Propagation evaluation. Where a member path is supplied, visibility
	// propagates along it as monotonic narrowing (ADR-0133 D-4); where no
	// path is supplied, the scope surface records that propagation is
	// evaluated per access path and no path is cached.
	memberClass := action.Params["member_class"]
	memberID := action.Params["member_id"]
	switch {
	case memberClass == "" && memberID == "":
		eval.add(visibilityOutcome(surface, "VIS-PROPAGATION-SCOPE", semantic.OutcomeObservation,
			"no propagation path supplied; visibility propagation is evaluated per access path "+
				"and no path is cached (ADR-0133 D-3/D-4)"))
	case memberClass == "" || memberID == "":
		eval.add(visibilityOutcome(surface, "VIS-PROPAGATION-TARGET", semantic.OutcomeFailClosed,
			"propagation evaluation requires both member_class and member_id (ADR-0133 D-4 "+
				"typed-reference-path discipline)"))
	case !memberClasses[memberClass]:
		eval.add(visibilityOutcome(surface, "VIS-PROPAGATION-CLASS", semantic.OutcomeViolation,
			fmt.Sprintf("%q is not a collection member class (ADR-0125 member discipline); the propagation path is refused", memberClass)))
	default:
		if findDoc(view, memberClass, memberID) != nil {
			eval.add(visibilityOutcome(surface, "VIS-PROPAGATION-NARROWING", semantic.OutcomePass,
				fmt.Sprintf("member %s/%s resolved in the access view; visibility propagates along the "+
					"path as monotonic narrowing — visibility may narrow along the path, never widen, "+
					"and there is no rescue from a narrowed value (ADR-0133 D-4)", memberClass, memberID)))
		} else {
			// The member is structurally admitted but unresolved in the
			// access view (ghost-reference posture, G-7 A-3). Narrowing
			// posture follows the recorded ghost posture; the runtime
			// never widens to rescue the path.
			eval.add(visibilityOutcome(surface, "VIS-PROPAGATION-GHOST", semantic.OutcomeObservation,
				fmt.Sprintf("member %s/%s is unresolved in the access view; the narrowing posture follows "+
					"the ghost-reference posture (G-7 A-3) and visibility never widens to rescue the path "+
					"(ADR-0133 D-4)", memberClass, memberID)))
		}
	}

	// Resolution posture. The collection access determination is
	// governance's; the runtime proposes it.
	eval.add(visibilityOutcome(surface, "VIS-RESOLUTION", semantic.OutcomeNotEvaluable,
		"the collection visibility access determination is governance's (Engines Propose, Governance Decides)"))
	eval.propose(Proposal{
		Type:       "VISIBILITY-ACCESS-DECISION",
		Subject:    eval.Identity,
		Governance: true,
		Detail: fmt.Sprintf("visibility access determination for collection %s proposed for governance "+
			"determination; the runtime records the evaluation, it does not grant visibility", eval.Identity),
	})
	consumeEstatePolicyHook(eval, action)
}
