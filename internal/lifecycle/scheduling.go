package lifecycle

import (
	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Scheduling and trigger machinery (ECOS-F:9:3 D-2; AUTHORITY-ECOS-F:9:5
// D-2): scheduling is declarative, deterministic and certified-state
// constrained (SCH-9-1..SCH-9-5) — a schedule condition is evaluated against
// the certified estate, the evaluation is recorded as history (SCH-9-5), and
// a fired condition emits a Schedule-Due stimulus (ST-9-1) for consumption.
// Runtime scheduling never becomes planning: no timing wall-clock is ever
// consulted (TC-9-2), no trigger ever invokes the engine (TRG-9-2 — the
// registry is certified state; the binding fires stimuli and records only),
// and a deadline miss is a recorded condition result, never a silent pass
// (TC-9-5).

// Typed scheduling failure codes (the :9:5 failure-code family).
const (
	// DefSCH91Condition: the schedule condition or trigger binding is
	// malformed or outside the closed vocabularies (SCH-9-2; TRG-9-1).
	DefSCH91Condition = "DEF-SCH-9-1-CONDITION"
)

// The closed schedule-condition kind space (SCH-9-2).
const (
	ScheduleKindSuperseded   = "superseded"
	ScheduleKindStateReached = "state-reached"
	ScheduleKindAbsent       = "absent"
)

// scheduleKinds is the closed schedule-condition kind space in canonical
// order.
var scheduleKinds = []string{ScheduleKindSuperseded, ScheduleKindStateReached, ScheduleKindAbsent}

// isScheduleKind reports whether the token is a member of the closed
// schedule-condition kind space.
func isScheduleKind(token string) bool {
	for _, k := range scheduleKinds {
		if token == k {
			return true
		}
	}
	return false
}

// ScheduleCondition is a declarative schedule condition (SCH-9-1): a named
// condition of a closed kind over a subject reference, with a threshold where
// the kind carries one (state-reached).
type ScheduleCondition struct {
	Name      string
	Kind      string
	Subject   Reference
	Threshold string
}

// ScheduleEvaluation is the outcome of a schedule evaluation: the fired and
// deadline-miss postures, the appended history record (SCH-9-5) and the
// emitted Schedule-Due stimulus (ST-9-1) when the condition fired.
type ScheduleEvaluation struct {
	Fired        bool
	DeadlineMiss bool
	History      gen.Lifecycle
	Stimulus     *Stimulus
}

// evaluateScheduleCondition validates a schedule condition (SCH-9-2) and
// returns a typed error when the condition is malformed or outside the
// closed vocabularies.
func evaluateScheduleCondition(cond ScheduleCondition) error {
	if cond.Name == "" {
		return store.ET1("schedule", DefSCH91Condition, "Name",
			"SCH-9-2: the schedule condition name is empty")
	}
	if !isScheduleKind(cond.Kind) {
		return store.ET1("schedule", DefSCH91Condition, "Kind",
			"SCH-9-2: schedule condition kind "+cond.Kind+" is outside the closed condition-kind space")
	}
	if cond.Subject.Class == "" || cond.Subject.Identifier == "" {
		return store.ET1("schedule", DefSCH91Condition, "Subject",
			"SCH-9-2: the schedule condition subject is not a complete typed reference")
	}
	if !isSubjectTarget(cond.Subject.Class) {
		return store.ET1("schedule", DefSCH91Condition, "Subject",
			"SCH-9-2: schedule condition subject class "+cond.Subject.Class+" is outside the closed typed target set")
	}
	if isDiscoveryExpression(cond.Subject.Identifier) {
		return store.ET1("schedule", DefSCH91Condition, "Subject",
			"SCH-9-2: schedule condition subject identifier is a discovery expression form: "+cond.Subject.Identifier)
	}
	switch cond.Kind {
	case ScheduleKindSuperseded:
		if cond.Subject.Class != reevalClassUnderstanding && cond.Subject.Class != reevalClassAssertion {
			return store.ET1("schedule", DefSCH91Condition, "Subject",
				"SCH-9-2: the superseded condition is defined over the understanding and assertion estates only; subject class is "+cond.Subject.Class)
		}
	case ScheduleKindStateReached:
		if cond.Subject.Class != ClassLifecycle {
			return store.ET1("schedule", DefSCH91Condition, "Subject",
				"SCH-9-2: the state-reached condition is defined over the lifecycle machinery estate only; subject class is "+cond.Subject.Class)
		}
		if !isLifecycleState(cond.Threshold) || cond.Threshold == StateNotApplicable {
			return store.ET1("schedule", DefSCH91Condition, "Threshold",
				"SCH-9-2: the state-reached threshold "+cond.Threshold+" is outside the closed review-state progression vocabulary")
		}
	}
	return nil
}

// EvaluateSchedule evaluates a declarative schedule condition against the
// certified estate and records the evaluation as history (SCH-9-3, SCH-9-5).
// A fired condition emits a Schedule-Due stimulus (ST-9-1) originating at the
// history record; an absent record is a deadline miss (TC-9-5) — recorded,
// never a silent pass, never a stimulus.
func (p *Path) EvaluateSchedule(cond ScheduleCondition, targetScope map[string]any, sequence string) (ScheduleEvaluation, error) {
	if err := evaluateScheduleCondition(cond); err != nil {
		return ScheduleEvaluation{}, err
	}
	if len(targetScope) == 0 {
		return ScheduleEvaluation{}, store.ET1("schedule", DefSCH91Condition, "Target Scope",
			"SCH-9-2: the schedule target scope is empty")
	}
	if sequence == "" {
		return ScheduleEvaluation{}, store.ET1("schedule", DefSCH91Condition, "Sequence",
			"SCH-9-2: the schedule issuance sequence is empty (SIF-9-4; SCR-9-5)")
	}

	fired := false
	deadlineMiss := false
	switch cond.Kind {
	case ScheduleKindSuperseded:
		refs, err := p.store.Enumerate(cond.Subject.Class)
		if err != nil {
			return ScheduleEvaluation{}, err
		}
		for _, ref := range refs {
			if ref.ID == cond.Subject.Identifier {
				continue
			}
			data, err := p.store.Retrieve(ref)
			if err != nil {
				return ScheduleEvaluation{}, err
			}
			_, supersedes, err := envelopePeek(data)
			if err != nil {
				return ScheduleEvaluation{}, err
			}
			for _, sup := range supersedes {
				if sup.TargetClass == cond.Subject.Class && sup.Identifier == cond.Subject.Identifier {
					fired = true
				}
			}
		}
	case ScheduleKindStateReached:
		recs, err := p.Enumerate()
		if err != nil {
			return ScheduleEvaluation{}, err
		}
		for _, r := range recs {
			if r.RecordKind == KindReviewTransition &&
				r.LifecycleState == cond.Threshold &&
				r.SubjectReference == renderSubjectReference(cond.Subject) {
				fired = true
			}
		}
	case ScheduleKindAbsent:
		exists, err := p.store.Exists(store.RecordRef{Class: cond.Subject.Class, ID: cond.Subject.Identifier})
		if err != nil {
			return ScheduleEvaluation{}, err
		}
		fired = !exists
		deadlineMiss = fired
	}
	result := "not-fired"
	if fired {
		result = "fired"
	}
	if deadlineMiss {
		result = "deadline-miss"
	}

	history, err := newRecord(recordSeed{
		kind:    KindScheduleHistory,
		state:   StateNotApplicable,
		subject: renderSubjectReference(cond.Subject),
		scope:   targetScope,
		payload: map[string]any{
			"schedule": cond.Name,
			"condition": map[string]any{
				"kind":      cond.Kind,
				"subject":   renderSubjectReference(cond.Subject),
				"threshold": cond.Threshold,
			},
			"result": result,
		},
		handling: "schedule-evaluation",
		key:      cond.Name + "/" + result,
		sequence: sequence,
		routing: machineryRouting(machineryScheduleHistory, "condition-evaluation", map[string]any{
			"schedule": cond.Name,
			"result":   result,
		}),
	})
	if err != nil {
		return ScheduleEvaluation{}, err
	}
	if _, err := p.Admit(history); err != nil {
		return ScheduleEvaluation{}, err
	}
	evaluation := ScheduleEvaluation{Fired: fired, DeadlineMiss: deadlineMiss, History: history}
	if fired && !deadlineMiss {
		next, err := seqNext(sequence)
		if err != nil {
			return ScheduleEvaluation{}, err
		}
		evaluation.Stimulus = &Stimulus{
			Class:       ST1,
			Origin:      Reference{Class: ClassLifecycle, Identifier: history.Id},
			TargetScope: targetScope,
			Sequence:    next,
		}
	}
	return evaluation, nil
}

// TriggerBinding binds a schedule condition to the stimulus class it fires
// and the target scope of the fired stimulus (TRG-9-1). The binding is
// certified state: registration is a record, never a runtime effect — a
// registered trigger fires stimuli and records only and never invokes the
// engine (TRG-9-2).
type TriggerBinding struct {
	Condition     ScheduleCondition
	StimulusClass string
	TargetScope   map[string]any
}

// RegisterTrigger registers a trigger binding into the certified state
// (TRG-9-1): the binding is validated against the closed vocabularies and
// recorded as a SCHEDULE-HISTORY-RECORD carrying the registered binding. No
// runtime machinery is created; no engine invocation is scheduled.
func (p *Path) RegisterTrigger(b TriggerBinding, sequence string) (gen.Lifecycle, error) {
	if err := evaluateScheduleCondition(b.Condition); err != nil {
		return gen.Lifecycle{}, err
	}
	if !isStimulusClass(b.StimulusClass) {
		return gen.Lifecycle{}, store.ET1("register", DefSCH91Condition, "Stimulus Class",
			"TRG-9-1: trigger stimulus class "+b.StimulusClass+" is outside the closed stimulus-class space")
	}
	if len(b.TargetScope) == 0 {
		return gen.Lifecycle{}, store.ET1("register", DefSCH91Condition, "Target Scope",
			"TRG-9-1: the trigger target scope is empty")
	}
	if sequence == "" {
		return gen.Lifecycle{}, store.ET1("register", DefSCH91Condition, "Sequence",
			"TRG-9-1: the trigger registration sequence is empty (SIF-9-4; SCR-9-5)")
	}
	rec, err := newRecord(recordSeed{
		kind:    KindScheduleHistory,
		state:   StateNotApplicable,
		subject: renderSubjectReference(b.Condition.Subject),
		scope:   b.TargetScope,
		payload: map[string]any{
			"trigger-binding": map[string]any{
				"schedule":       b.Condition.Name,
				"condition-kind": b.Condition.Kind,
				"subject":        renderSubjectReference(b.Condition.Subject),
				"threshold":      b.Condition.Threshold,
				"stimulus-class": b.StimulusClass,
			},
			"result": "registered",
		},
		handling: "trigger-registration",
		key:      b.Condition.Name + "/" + b.StimulusClass,
		sequence: sequence,
		routing: machineryRouting(machineryTriggerRegistered, "trigger-registration", map[string]any{
			"schedule":       b.Condition.Name,
			"stimulus-class": b.StimulusClass,
		}),
	})
	if err != nil {
		return gen.Lifecycle{}, err
	}
	if _, err := p.Admit(rec); err != nil {
		return gen.Lifecycle{}, err
	}
	return rec, nil
}

// envelopePeek performs a partial decode of a persisted envelope document to
// the generic {Id, Supersedes} predicate surface (the SCH-9-2 superseded
// predicate over the understanding and assertion estates). The peek is
// read-only; records of classes without the surfaces decode to zero values.
type peekEnvelope struct {
	Object struct {
		Id         string                `yaml:"Id"`
		Supersedes []gen.RecordReference `yaml:"Supersedes"`
	} `yaml:"object"`
}

func envelopePeek(data []byte) (string, []gen.RecordReference, error) {
	var env peekEnvelope
	if err := yaml.Unmarshal(data, &env); err != nil {
		return "", nil, store.ET1("schedule", ff8, "",
			"enumerated record is not decodable for predicate evaluation: "+err.Error())
	}
	return env.Object.Id, env.Object.Supersedes, nil
}
