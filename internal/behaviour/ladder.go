package behaviour

import (
	"fmt"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/semantic"
)

// B-2 Fact-Status Ladder Evaluation (FA-ASSERTION; ADR-0115 F1-D5 ladder
// authority; ADR-0117 ladder semantics).
//
// The ladder ranks fact-status positions:
//
//	Supposed 0 < Accepted 1 < Evidenced 2 < Authorised 3 < Incontrovertible 4 (apex)
//
// Every governance outcome (promotion, demotion, review outcome) is
// emitted as a proposal only: Engines Propose, Governance Decides.

// ladderRank is the rung position of a ladder member.
var ladderRank = map[string]int{
	"Supposed":         0,
	"Accepted":         1,
	"Evidenced":        2,
	"Authorised":       3,
	"Incontrovertible": 4,
}

// ladderApex is the apex rung (absolute authority; no promotion exists
// above it).
const ladderApex = "Incontrovertible"

// demotionForbiddenClasses are the demotion reason classes that may never
// alone ground a demotion (ADR-0117 D-6).
var demotionForbiddenClasses = map[string]bool{
	"challenge-only":                  true,
	"disagreement-only":               true,
	"alternative-interpretation-only": true,
}

// demotionClasses are the ratified demotion reason classes (ADR-0117 D-6).
var demotionClasses = map[string]bool{
	"evidence-disproven":          true,
	"authority-withdrawn":         true,
	"provenance-questionable":     true,
	"contradiction-emerged":       true,
	"governance-error-correction": true,
}

// reviewOutcomeEnum is the closed review-outcome set (ADR-0117).
var reviewOutcomeEnum = map[string]bool{
	"Status Maintained":              true,
	"Status Promoted":                true,
	"Status Demoted":                 true,
	"Status Split":                   true,
	"Status Archived":                true,
	"Further Investigation Required": true,
}

// ladderOutcome is a small constructor for ladder outcomes.
func ladderOutcome(surface, rule string, kind semantic.OutcomeKind, detail string) semantic.Outcome {
	return semantic.Outcome{
		Surface:     surface,
		Rule:        rule,
		Field:       "Fact Status",
		Kind:        kind,
		Disposition: DispLadderEvaluation,
		OwningADR:   "ADR-0117",
		Detail:      detail,
	}
}

// ladderChallenge evaluates CHALLENGE (B-2). Every assertion is open to
// challenge: no fact-status position exempts an assertion from review.
func (r *Runtime) ladderChallenge(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	current := lastScalarValue(obj, "Fact Status")
	eval.add(ladderOutcome("fact-status/challenge", "FS-CHALLENGE-ADMISSIBLE",
		semantic.OutcomePass,
		fmt.Sprintf("challenge admissible; no ladder position exempts an assertion from review (current position %s; ADR-0117)", current)))
	eval.propose(Proposal{
		Type:       "REVIEW-REQUIRED",
		Subject:    eval.Identity,
		Governance: true,
		Detail:     "challenge recorded; review outcome is a governance determination",
	})
	if current == ladderApex {
		eval.add(ladderOutcome("fact-status/challenge", "FS-CHALLENGE-THRESHOLD",
			semantic.OutcomeObservation,
			"challenging the apex position carries a significantly higher review threshold; the threshold itself is governance-configured (ADR-0117)"))
	}
}

// ladderPromote evaluates PROMOTE (B-2). Params: to (target rung),
// reason (recorded promotion reason); Actor is the acting identity.
func (r *Runtime) ladderPromote(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	current := lastScalarValue(obj, "Fact Status")
	to := action.Params["to"]
	reason := action.Params["reason"]
	surface := "fact-status/promotion"

	curRank, okCur := ladderRank[current]
	toRank, okTo := ladderRank[to]
	if !okTo {
		eval.add(ladderOutcome(surface, "FS-LADDER-MEMBERSHIP", semantic.OutcomeViolation,
			fmt.Sprintf("target position %q is not a member of the fact-status ladder (ADR-0115 F1-D5)", to)))
		return
	}
	if !okCur {
		eval.add(ladderOutcome(surface, "FS-LADDER-MEMBERSHIP", semantic.OutcomeViolation,
			fmt.Sprintf("recorded position %q is not a member of the fact-status ladder (ADR-0115 F1-D5)", current)))
		return
	}
	if current == ladderApex {
		eval.add(ladderOutcome(surface, "FS-LADDER-APEX", semantic.OutcomeViolation,
			"the apex position holds absolute authority; no promotion above the apex exists (ADR-0115 F1-D5)"))
		return
	}
	if toRank <= curRank {
		eval.add(ladderOutcome(surface, "FS-LADDER-MONOTONIC", semantic.OutcomeViolation,
			fmt.Sprintf("promotion target %s (rung %d) does not exceed the recorded position %s (rung %d); the ladder is monotonic (ADR-0117 D-2)", to, toRank, current, curRank)))
		return
	}
	if toRank > curRank+1 {
		eval.add(ladderOutcome(surface, "FS-RUNG-EXPECTATIONS", semantic.OutcomeNotEvaluable,
			fmt.Sprintf("promotion skips rungs (%s → %s); rung-expectation discipline is governance-configured and not mechanically evaluable (ADR-0117)", current, to)))
		eval.propose(Proposal{
			Type:       "LADDER-PROMOTION",
			Subject:    eval.Identity,
			Governance: true,
			Detail:     fmt.Sprintf("promotion %s → %s proposed for governance review (actor %s; reason %q)", current, to, action.Actor, reason),
		})
		return
	}
	if action.Actor == "system-process" && toRank >= ladderRank["Authorised"] {
		eval.add(ladderOutcome(surface, "FS-PROMOTION-AUTHORITY", semantic.OutcomeViolation,
			"system processes never assign the Authorised or Incontrovertible positions (ADR-0117)"))
		return
	}
	if action.Actor == "synthesis" && toRank > ladderRank["Supposed"] {
		eval.add(ladderOutcome(surface, "FS-PROMOTION-AUTHORITY", semantic.OutcomeViolation,
			"synthesis products are recorded at the Supposed position only; synthesis never promotes (ADR-0117)"))
		return
	}
	if reason == "" {
		eval.add(ladderOutcome(surface, "FS-PROMOTION-REASON", semantic.OutcomeViolation,
			"a promotion reason shall be recorded (ADR-0117)"))
		return
	}
	if to == "Evidenced" {
		eval.add(ladderOutcome(surface, "FS-EVIDENCE-CRITERIA", semantic.OutcomeNotEvaluable,
			"promotion to Evidenced presupposes mechanical verifiability of the evidence criteria under governance policy; the criteria evaluation is not mechanical (ADR-0117)"))
		eval.propose(Proposal{
			Type:       "LADDER-PROMOTION",
			Subject:    eval.Identity,
			Governance: true,
			Detail:     fmt.Sprintf("promotion %s → Evidenced proposed for governance review (actor %s; reason %q)", current, action.Actor, reason),
		})
		return
	}
	eval.add(ladderOutcome(surface, "FS-PROMOTION-LAWFUL", semantic.OutcomePass,
		fmt.Sprintf("promotion %s → %s is ladder-lawful (actor %s; reason %q)", current, to, action.Actor, reason)))
	eval.propose(Proposal{
		Type:       "LADDER-PROMOTION",
		Subject:    eval.Identity,
		Governance: true,
		Detail:     fmt.Sprintf("promotion %s → %s proposed for governance determination (governance assigns the Authorised and Incontrovertible positions; ADR-0115 F1-D5)", current, to),
	})
}

// ladderDemote evaluates DEMOTE (B-2). Params: to (target rung),
// reason_class (demotion reason class).
func (r *Runtime) ladderDemote(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	current := lastScalarValue(obj, "Fact Status")
	to := action.Params["to"]
	class := action.Params["reason_class"]
	surface := "fact-status/demotion"

	if demotionForbiddenClasses[class] {
		eval.add(ladderOutcome(surface, "FS-DEMOTION-FORBIDDEN-CLASS", semantic.OutcomeViolation,
			fmt.Sprintf("reason class %q may never alone ground a demotion (ADR-0117 D-6)", class)))
		return
	}
	if !demotionClasses[class] {
		eval.add(ladderOutcome(surface, "FS-DEMOTION-CLASS", semantic.OutcomeNotEvaluable,
			fmt.Sprintf("reason class %q is not a ratified demotion reason class (ADR-0117 D-6)", class)))
		return
	}
	curRank, okCur := ladderRank[current]
	toRank, okTo := ladderRank[to]
	if !okTo {
		eval.add(ladderOutcome(surface, "FS-LADDER-MEMBERSHIP", semantic.OutcomeViolation,
			fmt.Sprintf("target position %q is not a member of the fact-status ladder (ADR-0115 F1-D5)", to)))
		return
	}
	if !okCur {
		eval.add(ladderOutcome(surface, "FS-LADDER-MEMBERSHIP", semantic.OutcomeViolation,
			fmt.Sprintf("recorded position %q is not a member of the fact-status ladder (ADR-0115 F1-D5)", current)))
		return
	}
	if current == "Supposed" {
		eval.add(ladderOutcome(surface, "FS-LADDER-BASE", semantic.OutcomeViolation,
			"the Supposed position is the base of the ladder; nothing lies below it (ADR-0115 F1-D5)"))
		return
	}
	if toRank >= curRank {
		eval.add(ladderOutcome(surface, "FS-LADDER-MONOTONIC", semantic.OutcomeViolation,
			fmt.Sprintf("demotion target %s (rung %d) does not fall below the recorded position %s (rung %d); the ladder is monotonic (ADR-0117 D-2)", to, toRank, current, curRank)))
		return
	}
	eval.add(ladderOutcome(surface, "FS-DEMOTION-LAWFUL", semantic.OutcomePass,
		fmt.Sprintf("demotion %s → %s is ladder-lawful (reason class %q; ADR-0117 D-6)", current, to, class)))
	eval.propose(Proposal{
		Type:       "LADDER-DEMOTION",
		Subject:    eval.Identity,
		Governance: true,
		Detail:     fmt.Sprintf("demotion %s → %s proposed for governance determination (reason class %q)", current, to, class),
	})
}

// ladderReviewOutcome evaluates REVIEW-OUTCOME (B-2). Params: outcome
// (closed review-outcome set).
func (r *Runtime) ladderReviewOutcome(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	outcome := action.Params["outcome"]
	surface := "fact-status/review-outcome"
	if !reviewOutcomeEnum[outcome] {
		eval.add(ladderOutcome(surface, "FS-REVIEW-OUTCOME-ENUM", semantic.OutcomeViolation,
			fmt.Sprintf("review outcome %q is not a member of the closed review-outcome set (ADR-0117)", outcome)))
		return
	}
	eval.add(ladderOutcome(surface, "FS-REVIEW-OUTCOME-LAWFUL", semantic.OutcomePass,
		fmt.Sprintf("review outcome %q is a member of the closed review-outcome set (ADR-0117)", outcome)))
	eval.propose(Proposal{
		Type:       "REVIEW-OUTCOME-RECORD",
		Subject:    eval.Identity,
		Governance: true,
		Detail:     fmt.Sprintf("review outcome %q recorded as a governance determination; Lattice records the outcome, it does not assign it", outcome),
	})
	switch outcome {
	case "Status Split":
		eval.add(ladderOutcome(surface, "FS-REVIEW-SPLIT", semantic.OutcomeObservation,
			"split outcome deferred: supersession semantics belong to later behaviour work (observed, not evaluated)"))
	case "Status Archived":
		eval.add(ladderOutcome(surface, "FS-REVIEW-ARCHIVED", semantic.OutcomeObservation,
			"archived outcome deferred: preservation semantics belong to later behaviour work (observed, not evaluated)"))
	}
}
