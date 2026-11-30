package lifecycle

import (
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/reeval"
	"github.com/chorais/lattice/internal/store"
	understanding "github.com/chorais/lattice/internal/understanding"
)

// Review machinery (ECOS-F:9:3 D-3 §RVW/RST; AUTHORITY-ECOS-F:9:5 D-3): a
// review instance is the governed examination surface over a subject — the
// sole lifecycle surface that routes evaluation through the REVAL request
// model (RVW-9-2; lifecycle-internal orchestration,
// AUTHORITY-ECOS-F-9-1-REVIEW-01 AD-7). The review is a chain of appended
// records: instance → inputs-assembled → evaluated → routing-result →
// routed → closed (RST-9-1..RST-9-5). Every element is an appended record
// and never an authority effect (RST-9-A); the review outcome is routed to
// the certified governance path as data (REQ-9-04) and the review never
// grants, determines, enacts reconsideration, elevates or approves
// (SR-1; SCR-9-6; the governing lineage Assessment Never Grants →
// Re-Evaluation Never Grants → Governance Determines).
//
// Trust (FF-10) enters only inside the engine's certified trust gate at use
// time (REQ-9-07): a trust-refused evaluation persists nothing at the engine
// and no further lifecycle appends follow — the review remains open with the
// pre-use lineage (instance, inputs-assembled) as its only records
// (INV-9-L8 posture; the FF-10 pre-use-lineage disposition, CR-9 delta
// register).

// Review binds the lifecycle machinery path to the certified RE-EVALUATE
// engine: the review machinery is the sole lifecycle evaluation surface
// (RVW-9-2) and consumes the engine unchanged, one-way, never widened.
type Review struct {
	lifecycle *Path
	engine    *reeval.Engine
}

// NewReview constructs the review surface over the machinery path and the
// certified engine.
func NewReview(lifecycle *Path, engine *reeval.Engine) *Review {
	return &Review{lifecycle: lifecycle, engine: engine}
}

// ReviewRecord is the assembled record chain of one review: the instance
// record, the appended state transitions, the governance routing-result
// record, the engine outcome (when evaluation completed) and the closure
// disposition.
type ReviewRecord struct {
	Instance    gen.Lifecycle
	Transitions []gen.Lifecycle
	Routing     gen.Lifecycle
	Outcome     *reeval.Outcome
	Request     reeval.Request
	Closed      bool
	FailureCode string
}

// Open opens a governed review instance over the named subject and executes
// it to closure (RVW-9-1..RVW-9-6; RST-9-1..RST-9-5):
//
//  1. the REVIEW-INSTANCE record is admitted at RST-9-1 — where the origin
//     is a lifecycle machinery record, the instance stitches its lineage to
//     the origin (the origin-stitching disposition, CR-9 delta register: the
//     STIMULUS-RECORD stage is thereby reconstructable through the
//     progression lineage, SPR-9-5);
//  2. the inputs-assembled transition is admitted at RST-9-2 with the pinned
//     ordered input declaration (LIC-9-3);
//  3. the requested scope is conformed against the Boundary Preservation
//     Contract (BPC-9-3) — a refusal is typed, with the pre-use lineage
//     persisting (the review was opened; the refusal is a use refusal);
//  4. the engine evaluates the assembled request — the certified trust gate
//     and the REVAL admission posture are consumed unchanged (RVW-9-2); a
//     trust refusal (FF-10) leaves the review open with no further appends;
//     any other engine failure closes the review typed (RST-9-B);
//  5. on success the evaluated transition (RST-9-3), the governance
//     routing-result record (RST-9-C), the routed transition (RST-9-4) and
//     the closed transition (RST-9-5) are admitted in order.
//
// Sequences are consumed in strict order from the start sequence (SIF-9-4;
// SCR-9-5).
func (r *Review) Open(subject Reference, scope map[string]any, inputs []reeval.Reference, origin Reference, startSequence string, useInputs understanding.EvaluationInputs) (*ReviewRecord, error) {
	// Subject and origin validation (typed, nothing persisted on refusal).
	if subject.Class == "" || subject.Identifier == "" {
		return nil, store.ET1("review", ff8, "Subject Reference",
			"RVW-9-1: the review subject is not a complete typed reference")
	}
	if !isSubjectTarget(subject.Class) {
		return nil, store.ET1("review", ff8, "Subject Reference",
			"RVW-9-1: review subject class "+subject.Class+" is outside the closed typed target set")
	}
	if isDiscoveryExpression(subject.Identifier) {
		return nil, store.ET1("review", ff8, "Subject Reference",
			"RVW-9-1: review subject identifier is a discovery expression form, not an L1 identity: "+subject.Identifier)
	}
	if origin.Class == "" || origin.Identifier == "" {
		return nil, store.ET1("review", ff8, "Origin",
			"RVW-9-1: the review origin is not a complete typed reference")
	}
	if !isSubjectTarget(origin.Class) {
		return nil, store.ET1("review", ff8, "Origin",
			"RVW-9-1: review origin class "+origin.Class+" is outside the closed typed target set")
	}
	if isDiscoveryExpression(origin.Identifier) {
		return nil, store.ET1("review", ff8, "Origin",
			"RVW-9-1: review origin identifier is a discovery expression form: "+origin.Identifier)
	}
	if startSequence == "" {
		return nil, store.ET1("review", ff8, "Issuance Sequence",
			"SIF-9-4: the review start sequence is empty (SCR-9-5)")
	}
	if len(scope) == 0 {
		return nil, store.ET1("review", ff8, "Requested Scope",
			"RVW-9-4: the review requested scope is a required non-empty mapping")
	}

	subjectCarriage := renderSubjectReference(subject)
	originCarriage := renderSubjectReference(origin)

	// 1. The review instance (RVW-9-1; RST-9-1).
	derived := []gen.RecordReference(nil)
	if origin.Class == ClassLifecycle {
		// Origin stitching: the instance derives from the causing lifecycle
		// record (the progression lineage carries the STIMULUS-RECORD stage).
		derived = []gen.RecordReference{{TargetClass: ClassLifecycle, Identifier: origin.Identifier}}
	}
	instance, err := newRecord(recordSeed{
		kind:    KindReviewInstance,
		state:   StateOpened,
		subject: subjectCarriage,
		scope:   scope,
		payload: map[string]any{
			"review":          "opened",
			"origin":          originCarriage,
			"inputs-declared": toAnySlice(renderRefs(fromReevalRefs(inputs))),
		},
		handling: "review-instance",
		key:      originCarriage,
		sequence: startSequence,
		routing: machineryRouting(machineryReviewInstance, "review-opened", map[string]any{
			"origin": originCarriage,
		}),
		derived: derived,
	})
	if err != nil {
		return nil, err
	}
	if _, err := r.lifecycle.Admit(instance); err != nil {
		return nil, err
	}
	rr := &ReviewRecord{
		Instance: instance,
		Request: reeval.Request{
			Trigger: reeval.Reference{Class: ClassLifecycle, Identifier: instance.Id},
			Inputs:  inputs,
			Scope:   scope,
		},
	}

	// 2. The inputs-assembled transition (RST-9-2).
	assembled, err := r.reviewTransition(instance, StateInputsAssembled, "inputs-assembled", map[string]any{
		"transition":      "inputs-assembled",
		"inputs-declared": toAnySlice(renderRefs(fromReevalRefs(inputs))),
	}, rr)
	if err != nil {
		return rr, err
	}

	// 3. Boundary Preservation Contract conformance (BPC-9-3) — the pre-use
	// lineage persists; the refusal is a use refusal.
	if err := conformScope(scope); err != nil {
		return rr, err
	}

	// 4. Engine evaluation (RVW-9-2) — the certified trust gate and REVAL
	// admission posture are consumed unchanged.
	outcome, evalErr := r.engine.Evaluate(rr.Request, useInputs)
	if evalErr != nil {
		if store.ViolationRule(evalErr) == understanding.FF10 {
			// Trust refusal: the use does not proceed, nothing further is
			// appended, no fallback exists (INV-9-8). The review remains
			// open with the pre-use lineage.
			return rr, evalErr
		}
		// Any other engine failure closes the review typed (RST-9-B): the
		// failure is recorded and routed to governance as data.
		closureCode := store.ViolationRule(evalErr)
		if _, cerr := r.reviewTransition(assembled, StateClosed, "closed", map[string]any{
			"transition":   "closed",
			"closure":      "typed-failure",
			"failure-code": closureCode,
			"consequence":  "governance-determined",
		}, rr); cerr != nil {
			return rr, cerr
		}
		rr.Closed = true
		rr.FailureCode = closureCode
		return rr, evalErr
	}
	rr.Outcome = &outcome

	// 5a. The evaluated transition (RST-9-3).
	evaluated, err := r.reviewTransition(assembled, StateEvaluated, "evaluated", map[string]any{
		"transition":    "evaluated",
		"outcome":       outcome.Class,
		"reeval-record": reevalClassReeval + ":" + outcome.Record.Id,
	}, rr)
	if err != nil {
		return rr, err
	}

	// 5b. The governance routing-result record (RST-9-C; REQ-9-04): the
	// outcome's routing record is carried forward as data.
	routingSeq, err := seqNext(evaluated.IssuanceSequence)
	if err != nil {
		return rr, err
	}
	routing, err := newRecord(recordSeed{
		kind:    KindRoutingResult,
		state:   StateRouted,
		subject: reevalClassReeval + ":" + outcome.Record.Id,
		scope:   scope,
		payload: map[string]any{
			"routing":       outcome.Record.GovernanceRoutingRecord,
			"outcome":       outcome.Class,
			"reeval-record": reevalClassReeval + ":" + outcome.Record.Id,
		},
		handling: "routing-result",
		key:      outcome.Record.Id,
		sequence: routingSeq,
		routing: machineryRouting(machineryRoutingResult, "governance-routed", map[string]any{
			"outcome":       outcome.Class,
			"reeval-record": reevalClassReeval + ":" + outcome.Record.Id,
		}),
		derived: []gen.RecordReference{{TargetClass: ClassLifecycle, Identifier: evaluated.Id}},
	})
	if err != nil {
		return rr, err
	}
	if _, err := r.lifecycle.Admit(routing); err != nil {
		return rr, err
	}
	rr.Routing = routing

	// 5c. The routed transition (RST-9-4).
	routed, err := r.reviewTransition(routing, StateRouted, "routed", map[string]any{
		"transition":     "routed",
		"routing-record": ClassLifecycle + ":" + routing.Id,
	}, rr)
	if err != nil {
		return rr, err
	}

	// 5d. The closed transition (RST-9-5). The closure disposition follows
	// the outcome class: governance-routing-result closures terminate the
	// review with the outcome routed to governance as data; record closures
	// terminate with the outcome recorded; a RO-5 deficiency closes typed.
	closure := "record"
	switch outcome.Class {
	case reeval.RO1, reeval.RO4:
		closure = "governance-routing-result"
	case reeval.RO5:
		closure = "typed-failure"
	}
	closedPayload := map[string]any{
		"transition":  "closed",
		"closure":     closure,
		"consequence": "governance-determined",
	}
	if outcome.Class == reeval.RO5 && outcome.Deficiency != nil {
		closedPayload["failure-code"] = outcome.Deficiency.Code
	}
	if _, err := r.reviewTransition(routed, StateClosed, "closed", closedPayload, rr); err != nil {
		return rr, err
	}
	rr.Closed = true
	return rr, nil
}

// reviewTransition admits a REVIEW-TRANSITION record carrying the
// post-transition state (RST-9-A: the transition is a record, never an
// authority effect). The state progression is monotonic non-decreasing
// (SPR-9-4): the post-transition state never regresses the parent's review
// state (NOT-APPLICABLE parents impose no constraint). The closed
// kind-consistency mapping places RST-9-4 on both the ROUTING-RESULT record
// and its routed transition; the chain order RST-9-1..RST-9-5 is fixed by
// the review's internal structure. The transition derives from the parent
// record (SPR-9-2 lineage) and sequences advance from the parent.
func (r *Review) reviewTransition(parent gen.Lifecycle, state, name string, payload map[string]any, rr *ReviewRecord) (gen.Lifecycle, error) {
	if err := assertMonotonic(parent.LifecycleState, state); err != nil {
		return gen.Lifecycle{}, err
	}
	next, err := seqNext(parent.IssuanceSequence)
	if err != nil {
		return gen.Lifecycle{}, err
	}
	rec, err := newRecord(recordSeed{
		kind:     KindReviewTransition,
		state:    state,
		subject:  parent.SubjectReference,
		scope:    parent.RequestedScope,
		payload:  payload,
		handling: "review-transition",
		key:      parent.Id + "/" + name,
		sequence: next,
		routing: machineryRouting(machineryReviewTransition, "review-"+name, map[string]any{
			"transition": name,
		}),
		derived: []gen.RecordReference{{TargetClass: ClassLifecycle, Identifier: parent.Id}},
	})
	if err != nil {
		return gen.Lifecycle{}, err
	}
	if _, err := r.lifecycle.Admit(rec); err != nil {
		return gen.Lifecycle{}, err
	}
	rr.Transitions = append(rr.Transitions, rec)
	return rec, nil
}

// assertMonotonic realises the SPR-9-4 monotonic state progression: the
// post-transition review state never regresses the previous review state
// (NOT-APPLICABLE participates in no progression ordering and imposes no
// constraint). Violation is a malformed construct, typed FF-8.
func assertMonotonic(prev, next string) error {
	prevOrder, nextOrder := stateOrder(prev), stateOrder(next)
	if prevOrder < 0 || nextOrder < 0 {
		return nil
	}
	if nextOrder < prevOrder {
		return store.ET1("progress", ff8, "Lifecycle State",
			"SPR-9-4: the review state progression is not monotonic — "+prev+" regresses to "+next)
	}
	return nil
}

// fromReevalRefs converts reeval references into the machinery-local form.
func fromReevalRefs(refs []reeval.Reference) []Reference {
	out := make([]Reference, 0, len(refs))
	for _, r := range refs {
		out = append(out, fromReevalRef(r))
	}
	return out
}
