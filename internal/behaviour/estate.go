package behaviour

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/semantic"
)

// X-12 Estate Policy Pack Consumption (FE-HEALTH-RECORDS; accepted X-12
// disposition, ECOS-F:5:3 — destination ECOS-F:5:3 Trust & Visibility
// Behaviours).
//
// The estate policy pack declares estate vitality, estate retention and
// estate decay policy surfaces. Consumption behaviour is recorded here:
// policy surfaces are consumed as evaluation inputs for the event, never
// evaluated into grants — policy values are governance-configured
// (Engines Propose, Governance Decides; ECOS-F:5:3 C-7/C-8).
//
// Absence doctrine (ADR-0138 D-1, consumed verbatim): no policy means no
// health record and no obligation.

// estateOutcome is a small constructor for estate-policy outcomes.
func estateOutcome(surface, rule string, kind semantic.OutcomeKind, detail string) semantic.Outcome {
	return semantic.Outcome{
		Surface:     surface,
		Rule:        rule,
		Kind:        kind,
		Disposition: DispEstatePolicyConsumption,
		OwningADR:   "X-12 disposition (ECOS-F:5:3)",
		Detail:      detail,
	}
}

// estatePolicyEntries returns the policy entries of an Estate Policy Basis
// surface (StructuredRecord, zero-or-more) in document order. A nil node
// or an empty mapping/sequence yields no entries; any other non-empty node
// is returned as a single entry so it cannot disappear silently.
func estatePolicyEntries(node *yaml.Node) []*yaml.Node {
	if node == nil {
		return nil
	}
	switch node.Kind {
	case yaml.MappingNode:
		if len(node.Content) == 0 {
			return nil
		}
		var out []*yaml.Node
		for i := 1; i < len(node.Content); i += 2 {
			out = append(out, node.Content[i])
		}
		return out
	case yaml.SequenceNode:
		if len(node.Content) == 0 {
			return nil
		}
		var out []*yaml.Node
		for _, item := range node.Content {
			out = append(out, item)
		}
		return out
	default:
		return []*yaml.Node{node}
	}
}

// policySurfaceText renders every key and scalar value of a policy entry
// as one lowercase search text (deterministic document order).
func policySurfaceText(entry *yaml.Node) string {
	var b strings.Builder
	walkMappingScalars(entry, func(key, value string) {
		b.WriteString(strings.ToLower(key))
		b.WriteString(" ")
		b.WriteString(strings.ToLower(value))
		b.WriteString(" ")
	})
	return b.String()
}

// estatePolicyConsume evaluates ESTATE-POLICY (X-12): behavioural
// consumption of the estate vitality, retention and decay policy surfaces
// recorded in the Estate Policy Basis. Resolution order is deterministic:
//
//	basis presence → per-entry surface consumption → consumption
//	posture.
//
// Declared surfaces are recorded as consumed evaluation inputs; the
// runtime never evaluates policy values into grants. Consumption binds
// to this evaluation event and is never cached.
func (r *Runtime) estatePolicyConsume(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "estate-policy/consumption"

	// Basis presence. An empty basis is a lawful surface: no policy
	// means no health record and no obligation (ADR-0138 D-1).
	entries := estatePolicyEntries(mappingValue(obj, "Estate Policy Basis"))
	if len(entries) == 0 {
		eval.add(estateOutcome(surface, "X12-BASIS-PRESENCE", semantic.OutcomePass,
			"no estate policy recorded: no policy, no health record and no obligation (ADR-0138 D-1)"))
		eval.add(estateOutcome(surface, "X12-CONSUMPTION-POSTURE", semantic.OutcomeObservation,
			"estate policy surfaces are not bound by this record; the consumption posture is recorded "+
				"for this event and never cached"))
		return
	}
	eval.add(estateOutcome(surface, "X12-BASIS-PRESENCE", semantic.OutcomePass,
		fmt.Sprintf("%d estate policy entries recorded (ADR-0138 D-1 basis present)", len(entries))))

	// Per-entry consumption in document order. Recognised surfaces are
	// detected over both keys and scalar values, case-insensitively; the
	// detection order is fixed (vitality, retention, decay).
	for i, entry := range entries {
		text := policySurfaceText(entry)
		var declared []string
		for _, s := range []string{"vitality", "retention", "decay"} {
			if strings.Contains(text, s) {
				declared = append(declared, s)
			}
		}
		if len(declared) == 0 {
			eval.add(estateOutcome(surface, "X12-POLICY-UNRESOLVED", semantic.OutcomeObservation,
				fmt.Sprintf("estate policy entry %d declares no recognised vitality, retention or decay "+
					"surface; the surface set is governance-owned and the entry is not consumed at runtime", i+1)))
			continue
		}
		for _, s := range declared {
			switch s {
			case "vitality":
				eval.add(estateOutcome(surface, "X12-VITALITY-CONSUMED", semantic.OutcomeObservation,
					"estate vitality policy surface consumed as an evaluation input; vitality evaluation "+
						"is governance-configured and the runtime never resolves it"))
			case "retention":
				eval.add(estateOutcome(surface, "X12-RETENTION-CONSUMED", semantic.OutcomeObservation,
					fmt.Sprintf("estate retention policy surface consumed as an evaluation input; per-estate "+
						"retention applies through the record's Record Classification (%s) under governance policy",
						lastScalarValue(obj, "Record Classification"))))
			case "decay":
				eval.add(estateOutcome(surface, "X12-DECAY-CONSUMED", semantic.OutcomeObservation,
					"estate decay policy surface consumed as an evaluation input; decay consequences bind to "+
						"relationship (B-3) and lifecycle (B-5) behaviours under governance policy"))
			}
		}
	}

	// Consumption posture. Policy values are never evaluated into grants;
	// consumption binds to this event and is never cached.
	eval.add(estateOutcome(surface, "X12-CONSUMPTION-POSTURE", semantic.OutcomeObservation,
		"policy values are never evaluated into grants — Engines Propose, Governance Decides; "+
			"consumption binds to this evaluation event and is never cached"))
}
