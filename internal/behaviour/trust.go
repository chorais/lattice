package behaviour

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/semantic"
)

// B-6 Trust Evaluation (FB-TRUST-POSTURE-RECORD; ADR-0134 Federation
// Trust and Governance Alignment Model).
//
// Evaluation discipline (ADR-0134 D-4, consumed verbatim):
//
//	trust is evaluated at use, per fabric, under the current record
//	state; the evaluation outcome binds to the decision event and is
//	never cached past it.
//
// Three failures the discipline forecloses are enforced structurally:
//
//	stale-posture evaluation — the runtime holds no trust state and
//	every assessment re-reads the record (no cache exists to grow
//	stale);
//	symmetric inference — deriving A's posture toward B from B's
//	posture toward A (INHERIT refuses; D-4 named failure);
//	transitive inference — deriving A's posture toward C through B
//	(INHERIT refuses; D-2 not-transitive property).
//
// Trust is never granted: the runtime assesses and proposes only
// (Engines Propose, Governance Decides; ECOS-F:5:3 C-7).
//
// Declared Trust Context is distinct from Trust Decision (LD-6;
// REGISTRY-ARCHITECTURE PL-4 M-L6, PL-0 D-L1 CLOSED). The FB-TRUST-
// POSTURE-RECORD persists a Trust Level as Declared Trust Context —
// declared state only: what an authority has declared. It is not a trust
// verdict, does not constitute a trust decision, and does not bypass local
// evaluation; consumption remains subject to ADR-0157 local trust posture
// requirements. In this runtime the distinction is structural: the declared
// level is an input read from the record (B-6 ASSESS), and a Trust Decision
// exists only as the outcome of the local evaluation performed here at use,
// evidenced by the TRUST-USE-DECISION proposal — which is itself only a
// proposal, never a grant. No trust decision is a record type and no trust
// verdict is propagated (ADR-0157 D-5).

// trustLevelEnum is the closed trust-level set transcribed from the
// register (ADR-0134 D-2 trust taxonomy body; the disposition-summary
// paraphrase Low/High never appears in the record body).
var trustLevelEnum = map[string]bool{
	"None":       true,
	"Limited":    true,
	"Moderate":   true,
	"Strong":     true,
	"Equivalent": true,
}

// lineageAvailability is the lineage availability class set (ADR-0134 D-3
// under the ADR-0122 lineage discipline).
var lineageAvailability = map[string]bool{
	"Full":        true,
	"Partial":     true,
	"Unavailable": true,
}

// trustOutcome is a small constructor for trust outcomes.
func trustOutcome(surface, rule string, kind semantic.OutcomeKind, detail string) semantic.Outcome {
	return semantic.Outcome{
		Surface:     surface,
		Rule:        rule,
		Kind:        kind,
		Disposition: DispTrustEvaluation,
		OwningADR:   "ADR-0134",
		Detail:      detail,
	}
}

// consumeEstatePolicyHook records X-12 estate-policy consumption when the
// action carries an estate_policy parameter (accepted X-12 disposition:
// estate vitality, retention and decay policy surfaces are consumed by
// trust (B-6) and visibility (B-7) evaluation). The consumption binds to
// this evaluation event and is never cached; policy values themselves are
// governance-configured and never evaluated into grants.
func consumeEstatePolicyHook(eval *Evaluation, action Action) {
	p := action.Params["estate_policy"]
	if p == "" {
		return
	}
	eval.add(semantic.Outcome{
		Surface:     "estate-policy/consumption",
		Rule:        "X12-CONSUMED",
		Kind:        semantic.OutcomeObservation,
		Disposition: DispEstatePolicyConsumption,
		OwningADR:   "X-12 disposition (ECOS-F:5:3)",
		Detail: fmt.Sprintf("estate policy surface %q consumed as an evaluation input for this event; "+
			"consumption binds to the event and is never cached; policy values remain governance-configured", p),
	})
}

// trustAssess evaluates ASSESS (B-6): trust evaluation at use over the
// current record state. Resolution order is deterministic:
//
//	status gate → level resolution → confidence surface → direction
//	doctrine → lineage gate → resolution posture → X-12 hook.
//
// Fail-closed resolution (posture that cannot be evaluated resolves as
// None, never as a positive) is recorded as FAIL-CLOSED outcomes on the
// trust surface — the evaluation completed, but no positive capability
// posture was reached (ADR-0134 D-4 failure discipline; register INV-2).
func (r *Runtime) trustAssess(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "trust/assessment"

	// Evaluation-at-use discipline: every assessment re-reads the current
	// record state; the outcome binds to this event and is never cached
	// past it (ADR-0134 D-4). The runtime holds no trust state between
	// evaluations — there is nothing to grow stale.
	eval.add(trustOutcome(surface, "TR-EVAL-AT-USE", semantic.OutcomePass,
		"trust evaluated at use from the current record state; the outcome binds to this "+
			"evaluation event and is never cached past it (ADR-0134 D-4)"))

	// Status gate. Only an Active posture is usable at use; suspension and
	// termination resolve fail-closed to None.
	status := lastScalarValue(obj, "Posture Status")
	switch status {
	case "Active":
		eval.add(trustOutcome(surface, "TR-POSTURE-STATUS", semantic.OutcomePass,
			"posture status Active; the posture is evaluable at use (ADR-0134 D-3/D-8)"))
	case "Suspended":
		eval.add(trustOutcome(surface, "TR-POSTURE-STATUS", semantic.OutcomeFailClosed,
			"posture suspended; a suspended posture cannot be evaluated and resolves as None, "+
				"never as a positive (ADR-0134 D-8 event doctrine; INV-2 fail-closed)"))
		eval.add(trustOutcome(surface, "TR-RESOLUTION", semantic.OutcomeFailClosed,
			"trust resolves None (suspended posture); no capability is extended (ADR-0134 D-4 failure discipline)"))
		consumeEstatePolicyHook(eval, action)
		return
	case "Terminated":
		eval.add(trustOutcome(surface, "TR-POSTURE-STATUS", semantic.OutcomeFailClosed,
			"posture terminated; termination is terminal — the posture never returns to use "+
				"(ADR-0134 D-8; register INV-3 read-only record)"))
		eval.add(trustOutcome(surface, "TR-RESOLUTION", semantic.OutcomeFailClosed,
			"trust resolves None (terminated posture); no capability is extended (ADR-0134 D-4 failure discipline)"))
		consumeEstatePolicyHook(eval, action)
		return
	default:
		eval.add(trustOutcome(surface, "TR-POSTURE-STATUS", semantic.OutcomeNotEvaluable,
			fmt.Sprintf("posture status %q is outside the recorded status surface (ADR-0134 D-3); "+
				"resolution withheld", status)))
		consumeEstatePolicyHook(eval, action)
		return
	}

	// Level resolution. None is a lawful evaluated level: the posture
	// resolves to no trust — recorded as a completed evaluation, never as
	// a failure of evaluation.
	level := lastScalarValue(obj, "Trust Level")
	if !trustLevelEnum[level] {
		// Unreachable over layer-1-valid payloads (E-ENUM-MEMBERSHIP);
		// recorded as defence-in-depth rather than an active branch.
		eval.add(trustOutcome(surface, "TR-LEVEL", semantic.OutcomeNotEvaluable,
			fmt.Sprintf("trust level %q is outside the register trust taxonomy (ADR-0134 D-2); "+
				"resolution withheld (defence-in-depth: layer-1 enum membership admits only taxonomy members)", level)))
		consumeEstatePolicyHook(eval, action)
		return
	}
	if level == "None" {
		eval.add(trustOutcome(surface, "TR-LEVEL", semantic.OutcomePass,
			"trust level None: the posture resolves to no trust; no capability is extended "+
				"(ADR-0134 D-2; lawful None posture)"))
		eval.add(trustOutcome(surface, "TR-RESOLUTION", semantic.OutcomePass,
			"trust resolves None; no capability decision proposed (ADR-0134 D-4)"))
		consumeEstatePolicyHook(eval, action)
		return
	}
	eval.add(trustOutcome(surface, "TR-LEVEL", semantic.OutcomePass,
		fmt.Sprintf("trust level %s resolved from the current record state (ADR-0134 D-2)", level)))

	// Confidence surface. The confidence threshold for capability
	// extension is governance-configured; the runtime records the surface
	// and never resolves it.
	eval.add(trustOutcome(surface, "TR-CONFIDENCE-THRESHOLD", semantic.OutcomeNotEvaluable,
		"confidence threshold for capability extension is governance-configured (ADR-0117); "+
			"the runtime never resolves it"))

	// Direction doctrine. The posture is directed Holder→Subject;
	// symmetric and transitive inference are prohibited.
	holder := lastScalarValue(obj, "Holder")
	subject := lastScalarValue(obj, "Subject")
	eval.add(trustOutcome(surface, "TR-DIRECTION", semantic.OutcomeObservation,
		fmt.Sprintf("posture is directed %s → %s; symmetric and transitive inference are "+
			"prohibited — trust does not compose across holders (ADR-0134 D-2/D-4)", holder, subject)))

	// Lineage gate. The posture's lineage availability class gates
	// positive resolution (ADR-0134 D-3 under ADR-0122).
	availability := lineageAvailabilityClass(obj)
	switch availability {
	case "Full":
		eval.add(trustOutcome(surface, "TR-LINEAGE", semantic.OutcomePass,
			"lineage availability Full; the posture is evaluable at use (ADR-0134 D-3; ADR-0122)"))
	case "Partial":
		eval.add(trustOutcome(surface, "TR-LINEAGE", semantic.OutcomeNotEvaluable,
			"lineage availability Partial; the partial-lineage evaluation discipline is "+
				"governance-configured (ADR-0122) — the runtime never resolves positive on partial lineage"))
		eval.add(trustOutcome(surface, "TR-RESOLUTION", semantic.OutcomeNotEvaluable,
			"trust not resolved positive at runtime; the resolution is governance's (Engines Propose, Governance Decides)"))
		consumeEstatePolicyHook(eval, action)
		return
	case "Unavailable":
		eval.add(trustOutcome(surface, "TR-LINEAGE", semantic.OutcomeFailClosed,
			"lineage availability Unavailable; the posture cannot be evaluated and resolves as "+
				"None, never as a positive (INV-2 fail-closed)"))
		eval.add(trustOutcome(surface, "TR-RESOLUTION", semantic.OutcomeFailClosed,
			"trust resolves None (lineage unavailable); no capability is extended (ADR-0134 D-4 failure discipline)"))
		consumeEstatePolicyHook(eval, action)
		return
	default:
		eval.add(trustOutcome(surface, "TR-LINEAGE", semantic.OutcomeFailClosed,
			"lineage availability class not recorded; a posture that cannot be evaluated is "+
				"treated as trust level None, never as a positive (INV-2 fail-closed)"))
		eval.add(trustOutcome(surface, "TR-RESOLUTION", semantic.OutcomeFailClosed,
			"trust resolves None (lineage unevaluable); no capability is extended (ADR-0134 D-4 failure discipline)"))
		consumeEstatePolicyHook(eval, action)
		return
	}

	// Positive resolution reached: the runtime proposes the capability
	// decision; governance decides it.
	eval.add(trustOutcome(surface, "TR-RESOLUTION", semantic.OutcomePass,
		fmt.Sprintf("posture usable at use: level %s, lineage Full; the capability decision bound "+
			"to this event is governance's (Engines Propose, Governance Decides)", level)))
	eval.propose(Proposal{
		Type:       "TRUST-USE-DECISION",
		Subject:    eval.Identity,
		Governance: true,
		Detail: fmt.Sprintf("capability decision for posture %s → %s (level %s) proposed for governance "+
			"determination; the runtime records the assessment, it does not extend capability", holder, subject, level),
	})
	consumeEstatePolicyHook(eval, action)
}

// lineageAvailabilityClass returns the lineage availability class recorded
// anywhere in the Lineage mapping (key or scalar value), or "" when none of
// the three class values is recorded.
func lineageAvailabilityClass(obj *yaml.Node) string {
	lineage := mappingValue(obj, "Lineage")
	if lineage == nil || lineage.Kind != yaml.MappingNode {
		return ""
	}
	var found []string
	walkMappingScalars(lineage, func(key, value string) {
		for _, candidate := range []string{key, value} {
			if lineageAvailability[candidate] {
				found = append(found, candidate)
			}
		}
	})
	if len(found) == 0 {
		return ""
	}
	// Deterministic precedence under divergence: the most restrictive
	// recorded class applies (fail-closed posture — never resolves in
	// favour of evaluation).
	for _, restrictive := range []string{"Unavailable", "Partial"} {
		for _, f := range found {
			if f == restrictive {
				return restrictive
			}
		}
	}
	return "Full"
}

// walkMappingScalars visits every key and scalar value of a mapping tree in
// document order.
func walkMappingScalars(m *yaml.Node, visit func(key, value string)) {
	if m == nil {
		return
	}
	switch m.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(m.Content); i += 2 {
			visit(m.Content[i].Value, scalarText(m.Content[i+1]))
			walkMappingScalars(m.Content[i+1], visit)
		}
	case yaml.SequenceNode:
		for _, item := range m.Content {
			walkMappingScalars(item, visit)
		}
	}
}

func scalarText(n *yaml.Node) string {
	if n == nil || n.Kind != yaml.ScalarNode {
		return ""
	}
	return strings.TrimSpace(n.Value)
}

// trustInherit evaluates INHERIT (B-6): trust inheritance where authorised.
// Params: from, to (fabric identities of the claimed inheritance). Trust
// inheritance is authorised only where a direct recorded posture exists;
// symmetric and transitive inference are prohibited (ADR-0134 D-2/D-4).
func (r *Runtime) trustInherit(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "trust/inheritance"
	from := action.Params["from"]
	to := action.Params["to"]
	holder := lastScalarValue(obj, "Holder")
	subject := lastScalarValue(obj, "Subject")

	if from == "" || to == "" {
		eval.add(trustOutcome(surface, "TR-INHERIT-PARTIES", semantic.OutcomeFailClosed,
			"inheritance evaluation requires from and to parties (ADR-0134 D-2 directed taxonomy)"))
		return
	}
	switch {
	case from == subject && to == holder:
		eval.add(trustOutcome(surface, "TR-INHERIT-SYMMETRY", semantic.OutcomeViolation,
			fmt.Sprintf("symmetric inference: deriving %s's posture toward %s from the recorded "+
				"%s → %s posture is prohibited (ADR-0134 D-4 named failure)", from, to, holder, subject)))
	case from == holder && to == subject:
		eval.add(trustOutcome(surface, "TR-INHERIT-DIRECT", semantic.OutcomeObservation,
			fmt.Sprintf("parties match the recorded direct posture %s → %s; no inheritance applies — "+
				"evaluate direct use through ASSESS (ADR-0134 D-4)", holder, subject)))
	default:
		eval.add(trustOutcome(surface, "TR-INHERIT-TRANSITIVITY", semantic.OutcomeViolation,
			fmt.Sprintf("transitive inference through this posture is prohibited: no agreement between "+
				"%s and %s means no posture between them; trust does not compose across holders "+
				"(ADR-0134 D-2 not-transitive property)", from, to)))
	}
}

// trustBoundary evaluates BOUNDARY (B-6): trust boundary enforcement.
// Params: target (the estate or fabric the crossing claim names). A posture
// never crosses a bridge as transferable authority; trust is estate-scoped
// and evaluated per estate (ADR-0134 D-2; register INV-5; No Trust
// Transfer).
func (r *Runtime) trustBoundary(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "trust/boundary"
	target := action.Params["target"]

	if target == "" {
		eval.add(trustOutcome(surface, "TR-BOUNDARY-TARGET", semantic.OutcomeFailClosed,
			"boundary evaluation requires a crossing target (ADR-0134 D-2 estate scoping)"))
		return
	}
	eval.add(trustOutcome(surface, "TR-BOUNDARY-TRANSFER", semantic.OutcomeViolation,
		fmt.Sprintf("trust is not transferable: the posture never crosses a bridge as transferable "+
			"authority; the crossing claim toward %q is refused (ADR-0134 D-2; No Trust Transfer)", target)))
	eval.add(trustOutcome(surface, "TR-BOUNDARY-SCOPE", semantic.OutcomeObservation,
		"trust is estate-scoped and evaluated per estate; connectivity is never trust — "+
			"cross-organisational exchange is default-deny (ADR-0134 D-4)"))
}
