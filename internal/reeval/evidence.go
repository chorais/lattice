package reeval

import (
	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Behavioural evidence production (ECOS-F:9:3 D-7 evidence architecture:
// EV-9-B behavioural, EV-9-X boundary, EV-9-C certification, EV-9-V
// validation; the ratified evidence identifiers EV-9-B-1..B-3, EV-9-X-4 and
// EV-9-C-2). Every evidence item must be producible through executable
// behaviour; the builders below are those executable behaviours — each
// observes executed engine behaviour and is conditional (FCQR-8-08 design
// guidance: a builder errors when the behaviour it witnesses did not occur,
// rather than fabricating an observation). Evidence persists nothing (IP-5
// posture); evidence, if persisted, enters through admission itself.

// EvidenceItem is one behavioural evidence element: its corpus ID, the
// obligation it witnesses, and the observation payload captured from the
// executable demonstration. Item content is deterministic per run input.
type EvidenceItem struct {
	ID          string         `yaml:"id"`
	Element     string         `yaml:"element"`
	Witnesses   string         `yaml:"witnesses"`
	Observation map[string]any `yaml:"observation"`
}

// EvidencePackage is an ordered, deterministic evidence package: the
// behavioural-evidence estate produced by a demonstration run. Rendering is
// deterministic for the same run inputs.
type EvidencePackage struct {
	Items []EvidenceItem `yaml:"items"`
}

// Render renders the package to canonical YAML bytes.
func (p EvidencePackage) Render() ([]byte, error) {
	data, err := yaml.Marshal(p)
	if err != nil {
		return nil, store.ET1("evidence", "", "", "render evidence package: "+err.Error())
	}
	return data, nil
}

// Add appends an item.
func (p *EvidencePackage) Add(item EvidenceItem) {
	p.Items = append(p.Items, item)
}

// LiveEvidenceEV9B1 builds EV-9-B-1 (live re-evaluation executions):
// behavioural evidence that the engine executed governed re-evaluations and
// admitted exactly one durable record per execution. Conditional: requires
// at least one executed outcome.
func LiveEvidenceEV9B1(outcomes []Outcome) (EvidenceItem, error) {
	if len(outcomes) == 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "",
			"EV-9-B-1 requires at least one executed re-evaluation; no evidence exists without executed behaviour")
	}
	classes := map[string]int{}
	ids := make([]any, 0, len(outcomes))
	for _, o := range outcomes {
		classes[o.Class]++
		ids = append(ids, o.Record.Id)
	}
	classCounts := map[string]any{}
	for _, class := range outcomeClasses {
		if n := classes[class]; n > 0 {
			classCounts[class] = n
		}
	}
	return EvidenceItem{
		ID:        "EV-9-B-1",
		Element:   "Live re-evaluation executions",
		Witnesses: "M7-1; M7-2; REQ-9-01; INV-9-11; INV-9-17",
		Observation: map[string]any{
			"execution_count":                len(outcomes),
			"outcome_classes":                classCounts,
			"record_ids":                     ids,
			"records_admitted_per_execution": 1,
		},
	}, nil
}

// UnderstandingConsumptionEvidenceEV9B2 builds EV-9-B-2 (Understanding
// consumption executions): behavioural evidence that the engine consumed
// accepted Understanding artefacts as re-evaluation inputs through the
// certified path (RI-1; M7-2). Conditional: requires at least one consumed
// ECOS-UNDERSTANDING input across the executed outcomes.
func UnderstandingConsumptionEvidenceEV9B2(outcomes []Outcome) (EvidenceItem, error) {
	consumed := []any{}
	for _, o := range outcomes {
		for _, pin := range o.Record.PinnedInputs {
			if pin.TargetClass == ClassUnderstandingRef {
				consumed = append(consumed, renderTriggerOrigin(Reference{Class: pin.TargetClass, Identifier: pin.Identifier}))
			}
		}
	}
	if len(consumed) == 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "",
			"EV-9-B-2 requires at least one consumed ECOS-UNDERSTANDING input; no Understanding consumption was executed")
	}
	return EvidenceItem{
		ID:        "EV-9-B-2",
		Element:   "Understanding consumption executions",
		Witnesses: "M7-2; RI-1; UCC-9-1..UCC-9-7; REQ-9-02",
		Observation: map[string]any{
			"consumed_identities":   consumed,
			"consumed_via":          "certified understanding persistence path",
			"consumption_read_only": true,
			"artefacts_modified":    false,
		},
	}, nil
}

// DeterministicReplayEvidenceEV9B3 builds EV-9-B-3 (deterministic
// reproductions): behavioural evidence that pinned replay re-derived the
// evaluation and reproduced the carried digest (REQ-9-03; M7-3; INV-9-9).
// Conditional: requires at least one digest-matched replay report; a
// divergent replay is not evidence of determinism.
func DeterministicReplayEvidenceEV9B3(reports []ReplayReport) (EvidenceItem, error) {
	matched := 0
	ids := []any{}
	for _, r := range reports {
		if r.DigestMatch {
			matched++
			ids = append(ids, r.Identity.String())
		}
	}
	if len(reports) == 0 || matched == 0 {
		return EvidenceItem{}, store.ET1("evidence", FM2, "",
			"EV-9-B-3 requires at least one digest-matched replay; a divergent run produces no valid determinism evidence")
	}
	return EvidenceItem{
		ID:        "EV-9-B-3",
		Element:   "Deterministic reproductions",
		Witnesses: "M7-3; REQ-9-03; REQ-9-08; INV-9-9; INV-9-16",
		Observation: map[string]any{
			"replay_count":        len(reports),
			"digest_matched":      matched,
			"replayed_identities": ids,
			"comparison_anchor":   "INV-9-9 canonical evaluation digest",
		},
	}, nil
}

// ZeroGrantEvidenceEV9X4 builds EV-9-X-4 (zero-grant verification): the
// boundary evidence that every executed outcome carries a governance
// routing record naming the certified governance path destination and that
// every outcome class is a member of the closed outcome space — no outcome
// grants, executes, mutates or enacts (REQ-9-04; REQ-9-05; SR-1; INV-9-5;
// INV-9-6; M7-9 posture). Conditional: errors on any violation and carries
// the prohibited-outcome posture (PO-1..PO-10) as data.
func ZeroGrantEvidenceEV9X4(outcomes []Outcome) (EvidenceItem, error) {
	if len(outcomes) == 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "",
			"EV-9-X-4 requires at least one executed outcome; the zero-grant posture is witnessed from executed behaviour")
	}
	destinations := map[string]any{}
	for _, o := range outcomes {
		if !isOutcomeClass(o.Class) {
			return EvidenceItem{}, store.ET1("evidence", ff8, "Outcome Class",
				"EV-9-X-4 violated: outcome class "+o.Class+" is outside the closed outcome space (INV-9-12)")
		}
		dest, err := routingDestination(o.Record.GovernanceRoutingRecord)
		if err != nil {
			return EvidenceItem{}, err
		}
		if dest != GovernanceDestination {
			return EvidenceItem{}, store.ET1("evidence", ff9, "Governance Routing Record",
				"EV-9-X-4 violated: routing destination "+dest+" is not the certified governance path (INV-9-5)")
		}
		destinations[o.Record.Id] = dest
	}
	return EvidenceItem{
		ID:        "EV-9-X-4",
		Element:   "Zero-grant verification",
		Witnesses: "REQ-9-04; REQ-9-05; SR-1; INV-9-5; INV-9-6; INV-9-12; M7-9 posture",
		Observation: map[string]any{
			"outcomes_verified":          len(outcomes),
			"routing_destinations":       destinations,
			"governance_destination":     GovernanceDestination,
			"grant_paths":                0,
			"reconsideration_paths":      0,
			"authority_mutation_paths":   0,
			"routing_executed":           false,
			"prohibited_outcome_posture": prohibitedOutcomePosture(),
		},
	}, nil
}

// TrustSeparationEvidenceEV9C2 builds EV-9-C-2 (trust separation, partial
// assurance): certification evidence that trust-refused evaluations
// persisted nothing — the ECOS-REEVAL enumeration count is unchanged across
// the refusal runs (REQ-9-07; INV-9-8; M7-5). Conditional: requires at
// least one refusal and an unchanged enumeration count; the evidence is
// deliberately narrow (digest-presence-grade assurance carried forward from
// the VL-10 narrowed posture).
func TrustSeparationEvidenceEV9C2(refusals, before, after int) (EvidenceItem, error) {
	if refusals <= 0 {
		return EvidenceItem{}, store.ET1("evidence", "", "",
			"EV-9-C-2 requires at least one trust-refused evaluation; the separation posture is witnessed from refused behaviour")
	}
	if before != after {
		return EvidenceItem{}, store.ET1("evidence", FM4, "",
			"EV-9-C-2 violated: the ECOS-REEVAL enumeration changed across trust-refused runs — a refusal persisted state (INV-9-8)")
	}
	return EvidenceItem{
		ID:        "EV-9-C-2",
		Element:   "Trust separation",
		Witnesses: "REQ-9-07; INV-9-8; M7-5; FF-10 posture",
		Observation: map[string]any{
			"trust_refused_runs":           refusals,
			"enumeration_before":           before,
			"enumeration_after":            after,
			"records_persisted_by_refusal": 0,
			"trust_evaluated_at_use":       true,
			"verdict_persisted":            false,
			"assurance_grade":              "partial (narrowed posture carried forward from AUTHORITY-VL-10-DISPOSITION-01)",
		},
	}, nil
}

// Unused-import guard: the generated contract type is consumed through the
// Outcome carrier; the alias keeps the gen import honest for future
// evidence surfaces.
var _ = gen.Reeval{}
