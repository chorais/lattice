package behaviour

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/semantic"
)

// B-3 Relationship Lifecycle Behaviour (FA-RELATIONSHIP; ADR-0118 D-8).
//
// Two distinct machines are evaluated; they are never conflated:
//
//   - the Lifecycle stage machine (Proposed / Accepted / Evolving / Decay /
//     Retirement) over the Lifecycle field; and
//   - the Relationship Acceptance State ladder (Proposed 0 .. Incontrovertible 5)
//     over the Relationship Acceptance State field.
//
// Retirement is a state, never deletion. Challenge never automatically
// changes relationship state (ADR-0118 D-8).

// relationshipStageTable is the ratified Lifecycle stage adjacency
// (ADR-0118 D-8). Retirement is terminal.
var relationshipStageTable = map[string]map[string]bool{
	"Proposed":   {"Accepted": true},
	"Accepted":   {"Evolving": true, "Retirement": true},
	"Evolving":   {"Decay": true, "Retirement": true},
	"Decay":      {"Evolving": true, "Retirement": true},
	"Retirement": {},
}

// acceptanceRanks ranks the Relationship Acceptance State ladder
// (register enum: Proposed, Supposed, Accepted, Evidenced, Authorised,
// Incontrovertible).
var acceptanceRanks = map[string]int{
	"Proposed":         0,
	"Supposed":         1,
	"Accepted":         2,
	"Evidenced":        3,
	"Authorised":       4,
	"Incontrovertible": 5,
}

// relationshipOutcome is a small constructor for relationship outcomes.
func relationshipOutcome(surface, rule string, kind semantic.OutcomeKind, detail string) semantic.Outcome {
	return semantic.Outcome{
		Surface:     surface,
		Rule:        rule,
		Kind:        kind,
		Disposition: DispRelationshipEvaluation,
		OwningADR:   "ADR-0118",
		Detail:      detail,
	}
}

// relationshipCreate evaluates CREATE (B-3, snapshot-as-creation): a
// relationship record enters the model at Lifecycle Proposed with
// Acceptance State Proposed.
func (r *Runtime) relationshipCreate(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "relationship/creation"
	stage := lastScalarValue(obj, "Lifecycle")
	acceptance := lastScalarValue(obj, "Relationship Acceptance State")
	lawful := true
	if stage != "Proposed" {
		eval.add(relationshipOutcome(surface, "RL-CREATION-STAGE", semantic.OutcomeViolation,
			fmt.Sprintf("a relationship is created at the Proposed stage; recorded stage is %q (ADR-0118 D-8)", stage)))
		lawful = false
	}
	if acceptance != "Proposed" {
		eval.add(relationshipOutcome(surface, "RL-CREATION-ACCEPTANCE", semantic.OutcomeViolation,
			fmt.Sprintf("a relationship enters the model at acceptance state Proposed; recorded state is %q (ADR-0118 D-8)", acceptance)))
		lawful = false
	}
	if lawful {
		eval.add(relationshipOutcome(surface, "RL-CREATION-LAWFUL", semantic.OutcomePass,
			"creation snapshot is lawful: Lifecycle Proposed, Acceptance State Proposed (ADR-0118 D-8)"))
	}
}

// relationshipTransition evaluates TRANSITION (B-3) over the Lifecycle
// stage table. Params: to (target stage).
func (r *Runtime) relationshipTransition(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	current := lastScalarValue(obj, "Lifecycle")
	to := action.Params["to"]
	surface := "relationship/transition"

	if _, ok := relationshipStageTable[to]; !ok {
		eval.add(relationshipOutcome(surface, "RL-STAGE-MEMBERSHIP", semantic.OutcomeViolation,
			fmt.Sprintf("target stage %q is not a member of the relationship lifecycle stage set (ADR-0118 D-8)", to)))
		return
	}
	next, ok := relationshipStageTable[current]
	if !ok {
		eval.add(relationshipOutcome(surface, "RL-TRANSITION-TABLE", semantic.OutcomeViolation,
			fmt.Sprintf("recorded stage %q is not a member of the relationship lifecycle stage set (ADR-0118 D-8)", current)))
		return
	}
	if !next[to] {
		eval.add(relationshipOutcome(surface, "RL-TRANSITION-TABLE", semantic.OutcomeViolation,
			fmt.Sprintf("stage transition %s → %s is not a ratified lifecycle edge (ADR-0118 D-8)", current, to)))
		return
	}
	eval.add(relationshipOutcome(surface, "RL-TRANSITION-LAWFUL", semantic.OutcomePass,
		fmt.Sprintf("stage transition %s → %s is a ratified lifecycle edge (ADR-0118 D-8)", current, to)))
	if to == "Retirement" {
		eval.propose(Proposal{
			Type:       "RELATIONSHIP-RETIREMENT",
			Subject:    eval.Identity,
			Governance: true,
			Detail:     "retirement proposed for governance determination; retirement is a state, never deletion (ADR-0118 D-8)",
		})
		return
	}
	if current == "Proposed" && to == "Accepted" {
		eval.propose(Proposal{
			Type:       "RELATIONSHIP-TRANSITION",
			Subject:    eval.Identity,
			Governance: true,
			Detail:     "stage transition Proposed → Accepted proposed for governance determination (ADR-0118 D-8)",
		})
		return
	}
	eval.propose(Proposal{
		Type:       "RELATIONSHIP-TRANSITION",
		Subject:    eval.Identity,
		Governance: false,
		Detail:     fmt.Sprintf("stage transition %s → %s recorded as a runtime transition proposal", current, to),
	})
}

// relationshipAcceptanceMove evaluates ACCEPTANCE-MOVE (B-3) over the
// Relationship Acceptance State ladder. Params: to (target rung).
func (r *Runtime) relationshipAcceptanceMove(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	current := lastScalarValue(obj, "Relationship Acceptance State")
	to := action.Params["to"]
	surface := "relationship/acceptance"

	toRank, okTo := acceptanceRanks[to]
	if !okTo {
		eval.add(relationshipOutcome(surface, "RL-ACCEPTANCE-MEMBERSHIP", semantic.OutcomeViolation,
			fmt.Sprintf("target acceptance state %q is not a member of the acceptance ladder (ADR-0118 D-8)", to)))
		return
	}
	curRank, okCur := acceptanceRanks[current]
	if !okCur {
		eval.add(relationshipOutcome(surface, "RL-ACCEPTANCE-MEMBERSHIP", semantic.OutcomeViolation,
			fmt.Sprintf("recorded acceptance state %q is not a member of the acceptance ladder (ADR-0118 D-8)", current)))
		return
	}
	if toRank == curRank {
		eval.add(relationshipOutcome(surface, "RL-ACCEPTANCE-STASIS", semantic.OutcomeViolation,
			fmt.Sprintf("acceptance move to the recorded state %q is no move at all; governed evolution requires a state change (ADR-0118 D-8)", to)))
		return
	}
	eval.add(relationshipOutcome(surface, "RL-ACCEPTANCE-LAWFUL", semantic.OutcomePass,
		fmt.Sprintf("acceptance move %s → %s proposed; the ladder is monotonic in intent and moves are governance acts", current, to)))
	eval.add(relationshipOutcome(surface, "RL-ACCEPTANCE-ADJACENCY", semantic.OutcomeNotEvaluable,
		"no ratified rung-adjacency matrix exists for the acceptance ladder; rung-expectation discipline is deferred (CAND-0126)"))
	eval.propose(Proposal{
		Type:       "ACCEPTANCE-EVOLUTION",
		Subject:    eval.Identity,
		Governance: true,
		Detail:     fmt.Sprintf("acceptance evolution %s → %s proposed for governance determination", current, to),
	})
}

// relationshipChallenge evaluates CHALLENGE (B-3). A challenge is always
// admissible and never automatically changes relationship state.
func (r *Runtime) relationshipChallenge(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	eval.add(relationshipOutcome("relationship/challenge", "RL-CHALLENGE-ADMISSIBLE", semantic.OutcomePass,
		"challenge admissible; every relationship is open to review (ADR-0118 D-8)"))
	eval.propose(Proposal{
		Type:       "REVIEW-REQUIRED",
		Subject:    eval.Identity,
		Governance: true,
		Detail:     "challenge recorded; review outcome is a governance determination",
	})
	eval.add(relationshipOutcome("relationship/challenge", "RL-CHALLENGE-STATE", semantic.OutcomePass,
		"challenge never automatically changes relationship state; state changes pass through governed transitions only (ADR-0118 D-8)"))
}
