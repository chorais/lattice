package behaviour

import (
	"fmt"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/semantic"
)

// B-5 Lifecycle State Machines (FC-LIFECYCLE-STATE-RECORDS; ADR-0136).
//
// A lifecycle record observes and records its subject's stage. It never
// mutates its subject, never evaluates meaning and never triggers a
// transition (ADR-0136 D-1 signal doctrine; D-11).
//
// The state machine:
//
//	Active → Ageing → Decaying → Review → {Active, Archive} →
//	Archive → Rehydrate-or-Delete → {Active, Deleted}
//
// Deleted is the terminal exit and is NOT a register enum value: deletion
// exits the lifecycle via a Dark Tier deletion record. The
// Rehydrate-or-Delete → Deleted edge is governance-bound.
//
// Signal formality is deliberately deferred (ADR-0136 F-5; monitoring item
// O-4): the ratified four-family signal set is evaluated; out-of-set keys
// are observed, never violated.

// machineTable is the ratified lifecycle stage adjacency (ADR-0136 D-1).
// Deleted is the terminal exit (not a register enum value).
var machineTable = map[string]map[string]bool{
	"Active":              {"Ageing": true},
	"Ageing":              {"Decaying": true},
	"Decaying":            {"Review": true},
	"Review":              {"Active": true, "Archive": true},
	"Archive":             {"Rehydrate-or-Delete": true},
	"Rehydrate-or-Delete": {"Active": true, "Deleted": true},
	"Deleted":             {},
}

// machineGovernanceBound records the transitions that are governance acts
// (ADR-0136 D-11): Review → Archive (archival), Rehydrate-or-Delete →
// Active (rehydration) and Rehydrate-or-Delete → Deleted (deletion).
var machineGovernanceBound = map[string]bool{
	"Review>Archive":              true,
	"Rehydrate-or-Delete>Active":  true,
	"Rehydrate-or-Delete>Deleted": true,
}

// machineSignalKeys is the ratified four-family signal set (ADR-0136 D-1):
// usage signals, confidence signals, relationship signals and governance
// signals. The set is ratified and is not extended (F-5).
var machineSignalKeys = map[string]bool{
	"last used":              true,
	"last referenced":        true,
	"last traversed":         true,
	"confidence decline":     true,
	"relationship decline":   true,
	"supersession":           true,
	"contradiction pressure": true,
	"governance status":      true,
	"review age":             true,
}

// machineNegations are the six lifecycle negations, verbatim (ADR-0136
// D-1, structural; register INV-3).
const machineNegations = "Not A Fact Status Change, Not A Governance Decision, " +
	"Not An Acceptance Act, Not A Visibility Outcome, Not A Trust Signal and " +
	"Not Discovery Behaviour"

// machineOutcome is a small constructor for machine outcomes.
func machineOutcome(surface, rule string, kind semantic.OutcomeKind, detail string) semantic.Outcome {
	return semantic.Outcome{
		Surface:     surface,
		Rule:        rule,
		Kind:        kind,
		Disposition: DispMachineEvaluation,
		OwningADR:   "ADR-0136",
		Detail:      detail,
	}
}

// machineTransition evaluates TRANSITION (B-5). Params: to (target
// stage), dark_tier_intent ("recorded" when a Dark Tier deletion record
// accompanies a deletion edge).
func (r *Runtime) machineTransition(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	current := lastScalarValue(obj, "Lifecycle Stage")
	to := action.Params["to"]
	surface := "lifecycle/transition"

	if _, ok := machineTable[to]; !ok {
		eval.add(machineOutcome(surface, "LC-STAGE-MEMBERSHIP", semantic.OutcomeViolation,
			fmt.Sprintf("target stage %q is not a member of the lifecycle state machine (the six register stages plus the terminal Deleted exit; ADR-0136 D-1)", to)))
		return
	}
	next, ok := machineTable[current]
	if !ok {
		eval.add(machineOutcome(surface, "LC-TRANSITION-TABLE", semantic.OutcomeViolation,
			fmt.Sprintf("recorded stage %q is not a member of the lifecycle state machine (ADR-0136 D-1)", current)))
		return
	}
	if !next[to] {
		eval.add(machineOutcome(surface, "LC-TRANSITION-TABLE", semantic.OutcomeViolation,
			fmt.Sprintf("stage transition %s → %s is not a ratified lifecycle edge; decay never implies deletion (ADR-0136 D-1)", current, to)))
		return
	}
	if to == "Deleted" && action.Params["dark_tier_intent"] != "recorded" {
		eval.add(machineOutcome(surface, "LC-DELETE-DARK-TIER", semantic.OutcomeViolation,
			"deletion exits the lifecycle only via a Dark Tier deletion record; deletion without a dark-tier record is prohibited (ADR-0136)"))
		return
	}
	edge := current + ">" + to
	governanceBound := machineGovernanceBound[edge]
	eval.add(machineOutcome(surface, "LC-TRANSITION-RECORDED", semantic.OutcomePass,
		fmt.Sprintf("lifecycle transition %s → %s recorded; the record observes the stage, it never transitions the subject (D-11)", current, to)))
	if governanceBound {
		eval.propose(Proposal{
			Type:       "LIFECYCLE-TRANSITION",
			Subject:    eval.Identity,
			Governance: true,
			Detail:     fmt.Sprintf("governance-bound transition %s → %s proposed for governance determination (ADR-0136 D-11)", current, to),
		})
	} else {
		eval.propose(Proposal{
			Type:       "LIFECYCLE-TRANSITION",
			Subject:    eval.Identity,
			Governance: false,
			Detail:     fmt.Sprintf("operational transition %s → %s recorded (no governance approval required per D-11; the record is never ambient)", current, to),
		})
	}
	eval.add(machineOutcome(surface, "LC-NEGATIONS", semantic.OutcomePass,
		"six lifecycle negations hold verbatim: "+machineNegations))
}

// machineRecord evaluates RECORD (B-5) against the realised-record view:
// observed signals are checked against the ratified signal set and the
// subject artefact is resolved (ghost posture G-7 A-3).
func (r *Runtime) machineRecord(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "lifecycle/record"

	signals := mappingValue(obj, "Observed Signals")
	outOfSet := []string{}
	for _, key := range mappingKeys(signals) {
		if !machineSignalKeys[key] {
			outOfSet = append(outOfSet, key)
		}
	}
	if len(outOfSet) == 0 {
		eval.add(machineOutcome(surface, "LC-SIGNAL-SET", semantic.OutcomePass,
			"observed signals are within the ratified four-family signal set (ADR-0136 D-1; F-5)"))
	} else {
		// Out-of-set keys are observed, never violated: signal formality is
		// deliberately deferred (F-5); the positive structural fixtures
		// carry placeholder keys under this ratified posture.
		eval.add(machineOutcome(surface, "LC-SIGNAL-UNRATIFIED", semantic.OutcomeObservation,
			fmt.Sprintf("observed signal keys %v are outside the ratified signal set; signal formality is deliberately deferred (ADR-0136 F-5; O-4) — observed, not violated", outOfSet)))
	}

	subject, ok := singleRef(obj, "Subject Artefact")
	if !ok {
		eval.add(machineOutcome(surface, "LC-SUBJECT-UNRESOLVED", semantic.OutcomeObservation,
			"the Subject Artefact reference is not a well-formed typed reference; the condition is observed (ghost posture, G-7 A-3)"))
		return
	}
	if view == nil || !view.Resolved(subject.targetClass, subject.identifier) {
		eval.add(machineOutcome(surface, "LC-SUBJECT-UNRESOLVED", semantic.OutcomeObservation,
			fmt.Sprintf("subject artefact %s/%s is not resolved in the supplied view; lifecycle observation is recorded as a proposal (ghost posture, G-7 A-3)",
				subject.targetClass, subject.identifier)))
		return
	}
	eval.add(machineOutcome(surface, "LC-SUBJECT-OBSERVED", semantic.OutcomePass,
		fmt.Sprintf("subject artefact %s/%s is resolved in the supplied view (ADR-0136 D-1 applicability set)", subject.targetClass, subject.identifier)))
}

// machineSequence evaluates SEQUENCE (B-5) against the realised-record
// view: the recorded lifecycle stages of one subject must be lawful —
// consecutive observations either re-observe the same stage (lawful) or
// sit on adjacent machine edges (in either recorded order; observation
// order is not transition order).
func (r *Runtime) machineSequence(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "lifecycle/sequence"

	subject, ok := singleRef(obj, "Subject Artefact")
	if !ok {
		eval.add(machineOutcome(surface, "LC-SEQUENCE-NO-SUBJECT", semantic.OutcomeNotEvaluable,
			"the Subject Artefact reference is not a well-formed typed reference; sequence evaluation is withheld and recorded"))
		return
	}
	if view == nil {
		eval.add(machineOutcome(surface, "LC-SEQUENCE-NO-VIEW", semantic.OutcomeNotEvaluable,
			"no realised-record view was supplied; sequence evaluation is defined only against a supplied view"))
		return
	}

	// Collect every lifecycle record observing the same subject, ordered
	// by Stage Recorded At then Id (deterministic lexicographic ordering;
	// offset-normalised chronology is a routed TemporalInstant concern
	// already enforced at layer 2 by ECOS-F:5:1).
	var records []*semantic.ViewDocument
	for _, d := range view.Documents("FC-LIFECYCLE-STATE-RECORDS") {
		d := d
		s, ok := singleRef(d.Object, "Subject Artefact")
		if ok && s.targetClass == subject.targetClass && s.identifier == subject.identifier {
			records = append(records, &d)
		}
	}
	sort.SliceStable(records, func(i, j int) bool {
		ti := lastScalarValue(records[i].Object, "Stage Recorded At")
		tj := lastScalarValue(records[j].Object, "Stage Recorded At")
		if ti != tj {
			return ti < tj
		}
		return records[i].Identity < records[j].Identity
	})

	if len(records) < 2 {
		eval.add(machineOutcome(surface, "LC-SEQUENCE-LAWFUL", semantic.OutcomePass,
			"fewer than two recorded observations exist for the subject; the sequence is trivially lawful (ADR-0136 D-11)"))
		return
	}
	for i := 1; i < len(records); i++ {
		from := lastScalarValue(records[i-1].Object, "Lifecycle Stage")
		to := lastScalarValue(records[i].Object, "Lifecycle Stage")
		if from == to {
			continue // re-observation of the same stage is lawful
		}
		if machineTable[from][to] || machineTable[to][from] {
			continue // adjacent machine edges in either recorded order
		}
		eval.add(machineOutcome(surface, "LC-SEQUENCE-VIOLATION", semantic.OutcomeViolation,
			fmt.Sprintf("recorded stage sequence %s → %s (records %s, %s) is not lawful: the stages are neither a re-observation nor adjacent machine edges (ADR-0136 D-1)",
				from, to, records[i-1].Identity, records[i].Identity)))
		return
	}
	var stages []string
	for _, rec := range records {
		stages = append(stages, lastScalarValue(rec.Object, "Lifecycle Stage"))
	}
	eval.add(machineOutcome(surface, "LC-SEQUENCE-LAWFUL", semantic.OutcomePass,
		fmt.Sprintf("recorded stage sequence %s is lawful (re-observations and adjacent edges only; ADR-0136 D-1)", strings.Join(stages, " → "))))
}
