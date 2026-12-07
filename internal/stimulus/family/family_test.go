package family

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/store"
)

// ————— helpers —————

// requireET1 asserts that err is a typed ET-1 structural refusal, optionally
// naming the violated rule.
func requireET1(t *testing.T, err error, wantRule string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected a typed ET-1 refusal, got nil")
	}
	var se *store.Error
	if !errors.As(err, &se) {
		t.Fatalf("expected *store.Error, got %T: %v", err, err)
	}
	if se.Class != store.ClassET1Structural {
		t.Fatalf("expected ET-1 structural refusal, got class %v: %v", se.Class, err)
	}
	if wantRule != "" && se.Rule != wantRule {
		t.Fatalf("expected rule %s, got %s (detail: %s)", wantRule, se.Rule, se.Detail)
	}
}

// stub binds a no-op handler for contract conformance fixtures.
func stub() stimulus.SignalHandler {
	return stimulus.HandlerFunc(func(ctx context.Context, signal stimulus.SignalEnvelope) error {
		return nil
	})
}

// productionContracts returns the WS-E candidate production handler set of
// WS-E-SR-D4 §3 (amended), expressed as handler contracts. Families F-1 and
// F-7 are served by contract fixtures (contracts are WS-E-1's deliverable;
// behaviour is not).
func productionContracts() []HandlerContract {
	lineage := append([]string(nil), RL1MinimumIdentifiers...)
	return []HandlerContract{
		{
			Name: "USAGE-RECORDER", Class: ClassObserver, Families: []string{"F-1"},
			SignalTypes:       []string{TypeKnowledgeAccessed, TypeKnowledgeUtilised},
			OutcomeClass:      OutcomeObservational,
			Attribution:       "Preserved from envelope",
			ReplayRequirement: GuaranteeNone,
			ReplaySemantics:   "Aggregated usage summaries; replay by aggregate only (SUMMARY)",
			ExplicitFailure:   true,
			Escalation:        "Persistent recording failure escalates to F-5 typed failure (HR-8)",
		},
		{
			Name: "UNDERSTANDING-OBSERVER", Class: ClassObserver, Families: []string{"F-2"},
			SignalTypes: []string{
				stimulus.SignalUnderstandingStarted, stimulus.SignalUnderstandingCompleted,
				stimulus.SignalUnderstandingFailed, TypeDerivedAssertionProduced,
			},
			OutcomeClass:      OutcomeObservational,
			Attribution:       "DP-ID-E attribution carried unchanged (HR-5)",
			ReplayRequirement: GuaranteeNone,
			ReplaySemantics:   "Lossless carriage; replay re-observes via the FA-UNDERSTANDING-EVENT derivation (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Carriage failure escalates to F-5 typed failure (HR-8)",
		},
		{
			Name: "DISSONANCE-CANDIDATE", Class: ClassCandidateProducer, Families: []string{"F-2", "F-4"},
			SignalTypes:       []string{TypeDissonanceDetected, TypeEvidenceContradicted},
			OutcomeClass:      OutcomeCandidate,
			DurableOutcomes:   true,
			LineageFields:     lineage,
			Attribution:       "Preserved from envelope (HR-5)",
			ReplayRequirement: GuaranteeAuthoritative,
			ReplaySemantics:   "Idempotent per conflict-digest — one candidate per (Subject, conflict-digest) (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Escalates by emitting into the family that permits the target outcome; chains stay acyclic (HR-8)",
		},
		{
			Name: "LIFECYCLE-GOVERNANCE-NOTIFIER", Class: ClassGovernanceNotifier, Families: []string{"F-3"},
			OutcomeClass:      OutcomeGoverned,
			DurableOutcomes:   true,
			LineageFields:     lineage,
			Attribution:       "Machinery attribution preserved (HR-5)",
			ReplayRequirement: GuaranteeAuthoritative,
			ReplaySemantics:   "Lifecycle records replay as authoritative history; never re-executed (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Typed failures surfaced to F-5 (HR-8)",
		},
		{
			Name: "LIFECYCLE-CANDIDATE", Class: ClassCandidateProducer, Families: []string{"F-3"},
			OutcomeClass:      OutcomeCandidate,
			DurableOutcomes:   true,
			LineageFields:     lineage,
			Attribution:       "Machinery attribution preserved (HR-5)",
			ReplayRequirement: GuaranteeAuthoritative,
			ReplaySemantics:   "Exactly-one resolution per stimulus (SCR-9-2); request replay is authoritative (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Typed failures surfaced to F-5 (HR-8)",
		},
		{
			Name: "LIFECYCLE-FAILURE-SINK", Class: ClassDeadLetter, Families: []string{"F-3"},
			OutcomeClass:      OutcomeOperational,
			Attribution:       "Machinery attribution preserved (HR-5)",
			ReplayRequirement: GuaranteeNone,
			ReplaySemantics:   "Typed failure records persist at RET-3 alongside the records they reference (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Fail-closed: failure resolution is itself a recorded outcome (SCR-9-2, HR-8)",
		},
		{
			Name: "MATURITY-EVIDENCE", Class: ClassObserver, Families: []string{"F-4"},
			SignalTypes:       []string{TypeMaturityEvidenceObserved, TypeKnowledgeStaleObserved},
			OutcomeClass:      OutcomeObservational,
			Attribution:       "Preserved from envelope; DP-ID-E where understanding-emitted (HR-5)",
			ReplayRequirement: GuaranteeNone,
			ReplaySemantics:   "Idempotent carriage; duplicate evidence collapses on Subjects+EventID (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Intake failure escalates to F-5 typed failure (HR-8)",
		},
		{
			Name: "RELATIONSHIP-OBSERVER", Class: ClassObserver, Families: []string{"F-4"},
			SignalTypes: []string{
				TypeRelationshipEstablished, TypeRelationshipChanged, TypeRelationshipDecayed,
			},
			OutcomeClass:      OutcomeObservational,
			Attribution:       "Preserved from envelope (HR-5)",
			ReplayRequirement: GuaranteeNone,
			ReplaySemantics:   "Observational de-duplication is itself a recorded outcome (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Escalates to F-5 typed failure (HR-8)",
		},
		{
			Name: "REEVAL-CANDIDATE", Class: ClassCandidateProducer, Families: []string{"F-4"},
			SignalTypes:       []string{TypeConfidenceShifted},
			OutcomeClass:      OutcomeCandidate,
			DurableOutcomes:   true,
			LineageFields:     lineage,
			Attribution:       "Preserved from envelope (HR-5)",
			ReplayRequirement: GuaranteeAuthoritative,
			ReplaySemantics:   "Idempotent — one candidate per (Subject, trigger-digest) (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Escalates by emitting into the family that permits the target outcome (HR-8)",
		},
		{
			Name: "RUNTIME-TELEMETRY", Class: ClassObserver, Families: []string{"F-5"},
			SignalTypes:       []string{TypeHandlerDelivered},
			OutcomeClass:      OutcomeObservational,
			Attribution:       "Preserved from envelope (HR-5)",
			ReplayRequirement: GuaranteeNone,
			ReplaySemantics:   "Transient traces; no replay obligation (RET-1) (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Telemetry loss is an explicit, reportable outcome (CONC-2) (HR-8)",
		},
		{
			Name: "DEAD-LETTER", Class: ClassDeadLetter, Families: []string{"F-5"},
			SignalTypes:       []string{TypeHandlerFailed, TypeDispatchUnrouted},
			OutcomeClass:      OutcomeOperational,
			DurableOutcomes:   true,
			LineageFields:     lineage,
			Attribution:       "Preserved from envelope (HR-5)",
			ReplayRequirement: GuaranteeHistorical,
			ReplaySemantics:   "Ledger replayable; unroutable signals never vanish (HR-1, HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Disposition is a recorded operational act; resurrection is by new stimulus (HR-8)",
		},
		{
			Name: "GOVERNANCE-OBSERVER", Class: ClassGovernanceNotifier, Families: []string{"F-6"},
			SignalTypes:       []string{TypeGovernanceActObserved, TypeEngramPromotedObserved},
			OutcomeClass:      OutcomeGoverned,
			DurableOutcomes:   true,
			LineageFields:     lineage,
			Attribution:       "Governance-act attribution preserved (HR-5)",
			ReplayRequirement: GuaranteeAuthoritative,
			ReplaySemantics:   "Audit-only; replay re-observes, never re-executes the act (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Escalates by emitting into the family that permits the target outcome (HR-8)",
		},
		{
			Name: "DISCOVERY-OBSERVER", Class: ClassObserver, Families: []string{"F-7"},
			SignalTypes:       []string{TypeDiscoveryAdmissionObserved, TypeVisibilityChangeObserved},
			OutcomeClass:      OutcomeObservational,
			Attribution:       "Preserved from envelope (HR-5)",
			ReplayRequirement: GuaranteeNone,
			ReplaySemantics:   "Aggregated discovery telemetry (SUMMARY) (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Telemetry loss is explicit, never silent (HR-8)",
		},
		{
			Name: "REPLAY-AUDIT", Class: ClassRouter, Families: []string{"F-8"},
			SignalTypes: []string{
				stimulus.SignalReplayRequested, stimulus.SignalReplayCompleted,
				TypeReplayOutcomeAssigned, TypeAuditTrailRequested,
			},
			OutcomeClass:      OutcomeOperational,
			DurableOutcomes:   true,
			LineageFields:     lineage,
			Attribution:       "Requester recorded (HR-5)",
			ReplayRequirement: GuaranteeHistorical,
			ReplaySemantics:   "Order-preserving re-dispatch; Historical and Replay sources never conflated (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Replay failure escalates to F-5 typed failure (HR-8)",
		},
	}
}

// productionConformance builds a registry and contract dispatcher carrying
// the production fixture set.
func productionConformance(t *testing.T) (*Registry, *ContractDispatcher) {
	t.Helper()
	reg := AdoptedRegistry()
	cd := NewContractDispatcher(stimulus.NewDispatcher(), reg)
	for _, c := range productionContracts() {
		var h stimulus.SignalHandler
		if len(c.SignalTypes) > 0 {
			h = stub()
		}
		if err := cd.Register(c, h); err != nil {
			t.Fatalf("contract %s refused: %v", c.Name, err)
		}
	}
	return reg, cd
}

// ————— Golden tests (RAT-E1-G1..G5) —————

func TestRATE1G1FamilyRegistration(t *testing.T) {
	// The adopted registry registers cleanly and in doctrine order.
	reg := NewRegistry()
	for i, f := range adoptedFamilies {
		if err := reg.Register(f); err != nil {
			t.Fatalf("adopted family %s refused: %v", f.ID, err)
		}
		if got := reg.Families()[i].ID; got != f.ID {
			t.Fatalf("registration order broken at %d: %s != %s", i, got, f.ID)
		}
	}
	if got, want := len(reg.Families()), 8; got != want {
		t.Fatalf("adopted registry has %d families, want %d", got, want)
	}
	for i, want := range []string{"F-1", "F-2", "F-3", "F-4", "F-5", "F-6", "F-7", "F-8"} {
		if got := reg.Families()[i].ID; got != want {
			t.Fatalf("family at position %d is %s, want %s", i, got, want)
		}
	}

	// Family routing derives from the registry (WS-E-SR-D1 §5).
	fam, ok := reg.FamilyForType(TypeConfidenceShifted)
	if !ok || fam.ID != "F-4" {
		t.Fatalf("TypeConfidenceShifted should route to F-4, got %v (%v)", fam.ID, ok)
	}
	if _, ok := reg.FamilyForType("UnheardOfType"); ok {
		t.Fatal("unroutable type resolved to a family")
	}

	// Duplicate family IDs are refused.
	dup := adoptedFamilies[0]
	if err := reg.Register(dup); err == nil {
		t.Fatal("duplicate family ID accepted")
	} else {
		requireET1(t, err, "WS-E-1-D1")
	}

	// Structurally invalid families are refused (closure defect).
	invalid := Family{
		ID: "F-9", Name: "Broken",
		Permitted:        []OutcomeClass{OutcomeObservational, OutcomeCandidate},
		Prohibited:       []OutcomeClass{OutcomeOperational},
		DefaultRetention: RetentionAggregated,
		Replay:           GuaranteeSummary,
		Satisfaction:     MechanismAggregate,
		Types:            []string{"BrokenObserved"},
	}
	if err := reg.Register(invalid); err == nil {
		t.Fatal("family with unclosed outcome space accepted")
	} else {
		requireET1(t, err, "CLOSURE")
	}

	// Signal-type routing conflicts are refused.
	conflict := Family{
		ID: "F-10", Name: "Conflicting",
		Permitted:        []OutcomeClass{OutcomeObservational},
		Prohibited:       []OutcomeClass{OutcomeOperational, OutcomeCandidate, OutcomeGoverned},
		DefaultRetention: RetentionAggregated,
		Replay:           GuaranteeSummary,
		Satisfaction:     MechanismAggregate,
		Types:            []string{TypeKnowledgeAccessed},
	}
	if err := reg.Register(conflict); err == nil {
		t.Fatal("signal-type routing conflict accepted")
	} else {
		requireET1(t, err, "WS-E-1-D1")
	}
}

func TestRATE1G2OutcomeSpaceValidation(t *testing.T) {
	reg := AdoptedRegistry()
	for _, f := range reg.Families() {
		permitted, prohibited := map[OutcomeClass]bool{}, map[OutcomeClass]bool{}
		for _, c := range f.Permitted {
			if !c.IsValid() {
				t.Fatalf("%s: invalid permitted class %q", f.ID, c)
			}
			permitted[c] = true
		}
		for _, c := range f.Prohibited {
			if !c.IsValid() {
				t.Fatalf("%s: invalid prohibited class %q", f.ID, c)
			}
			if permitted[c] {
				t.Fatalf("%s: outcome %s both permitted and prohibited", f.ID, c)
			}
			prohibited[c] = true
		}
		for _, c := range f.Required {
			if !permitted[c] {
				t.Fatalf("%s: required outcome %s is not permitted", f.ID, c)
			}
		}
		for _, c := range AllOutcomeClasses {
			if !permitted[c] && !prohibited[c] {
				t.Fatalf("%s: outcome space not closed — %s unclassified (Closure invariant)", f.ID, c)
			}
		}
	}

	// Doctrine-of-record spot checks.
	f3, _ := reg.Family("F-3")
	if want := []OutcomeClass{OutcomeGoverned, OutcomeCandidate, OutcomeOperational}; !reflect.DeepEqual(f3.Required, want) {
		t.Fatalf("F-3 required set = %v, want %v (SCR-9-2 closed set)", f3.Required, want)
	}
	if f3.RequirementNote == "" {
		t.Fatal("F-3 must document its exactly-one closure semantics")
	}
	if f3.RetentionFor(OutcomeObservational) != RetentionAuthoritative {
		t.Fatalf("F-3 prohibits Observational — outcome space violation undetected")
	}
	f4, _ := reg.Family("F-4")
	if want := []OutcomeClass{OutcomeCandidate}; !reflect.DeepEqual(f4.Required, want) {
		t.Fatalf("F-4 required set = %v, want %v", f4.Required, want)
	}
	f5, _ := reg.Family("F-5")
	for _, c := range []OutcomeClass{OutcomeCandidate, OutcomeGoverned} {
		if containsOutcome(f5.Prohibited, c) == false {
			t.Fatalf("F-5 must prohibit %s (runtime does not govern)", c)
		}
	}

	// Parse round-trip and unknown-class refusal.
	for _, c := range AllOutcomeClasses {
		got, err := ParseOutcomeClass(string(c))
		if err != nil || got != c {
			t.Fatalf("ParseOutcomeClass(%s) = %v, %v", c, got, err)
		}
	}
	if _, err := ParseOutcomeClass("Misclassified"); err == nil {
		t.Fatal("unknown outcome class accepted")
	} else {
		requireET1(t, err, "AC-E1-9")
	}
}

func containsOutcome(classes []OutcomeClass, c OutcomeClass) bool {
	for _, x := range classes {
		if x == c {
			return true
		}
	}
	return false
}

func TestRATE1G3RetentionDeclarationValidation(t *testing.T) {
	reg := AdoptedRegistry()
	for _, f := range reg.Families() {
		if _, err := ParseRetentionClass(string(f.DefaultRetention)); err != nil {
			t.Fatalf("%s: %v", f.ID, err)
		}
		// Durable floor (RT-4 ambiguity rule): permitted Candidate/Governed
		// outcomes are always RET-4.
		for _, c := range []OutcomeClass{OutcomeCandidate, OutcomeGoverned} {
			if containsOutcome(f.Permitted, c) && f.RetentionFor(c) != RetentionAuthoritative {
				t.Fatalf("%s: %s outcomes must retain at RET-4, got %s", f.ID, c, f.RetentionFor(c))
			}
		}
	}

	// Per-family retention behaviour of record.
	f1, _ := reg.Family("F-1")
	if f1.RetentionFor(OutcomeObservational) != RetentionAggregated {
		t.Fatalf("F-1 default retention = %s, want RET-2", f1.RetentionFor(OutcomeObservational))
	}
	f3, _ := reg.Family("F-3")
	if f3.RetentionFor(OutcomeOperational) != RetentionHistorical {
		t.Fatalf("F-3 typed failures retain at %s, want RET-3", f3.RetentionFor(OutcomeOperational))
	}
	f4, _ := reg.Family("F-4")
	if f4.RetentionFor(OutcomeObservational) != RetentionAggregated {
		t.Fatalf("F-4 observations retain at %s, want RET-2", f4.RetentionFor(OutcomeObservational))
	}
	if f4.RetentionFor(OutcomeCandidate) != RetentionAuthoritative {
		t.Fatalf("F-4 candidates retain at %s, want RET-4", f4.RetentionFor(OutcomeCandidate))
	}
	f5, _ := reg.Family("F-5")
	if f5.RetentionFor(OutcomeObservational) != RetentionTransient {
		t.Fatalf("F-5 traces retain at %s, want RET-1", f5.RetentionFor(OutcomeObservational))
	}
	if f5.RetentionFor(OutcomeOperational) != RetentionHistorical {
		t.Fatalf("F-5 ledger retains at %s, want RET-3", f5.RetentionFor(OutcomeOperational))
	}
	f6, _ := reg.Family("F-6")
	if f6.RetentionFor(OutcomeObservational) != RetentionAggregated {
		t.Fatalf("F-6 telemetry retains at %s, want RET-2", f6.RetentionFor(OutcomeObservational))
	}
	if f6.RetentionFor(OutcomeGoverned) != RetentionAuthoritative {
		t.Fatalf("F-6 governance records retain at %s, want RET-4", f6.RetentionFor(OutcomeGoverned))
	}

	// EffectiveRetention raises, never lowers (RT-4 ambiguity rule).
	if got := EffectiveRetention(RetentionAggregated, OutcomeGoverned); got != RetentionAuthoritative {
		t.Fatalf("EffectiveRetention(RET-2, Governed) = %s, want RET-4", got)
	}
	if got := EffectiveRetention(RetentionAuthoritative, OutcomeObservational); got != RetentionAuthoritative {
		t.Fatalf("EffectiveRetention(RET-4, Observational) = %s, want RET-4 (never lowered)", got)
	}
}

func TestRATE1G4ReplayGuaranteeValidation(t *testing.T) {
	reg := AdoptedRegistry()
	for _, f := range reg.Families() {
		if _, err := ParseReplayGuarantee(string(f.Replay)); err != nil {
			t.Fatalf("%s: %v", f.ID, err)
		}
		if err := CheckFloor(f.Replay, f.EffectiveReplayRetention(), f.Satisfaction); err != nil {
			t.Fatalf("%s: replay floor violated: %v", f.ID, err)
		}
	}
	expect := map[string]struct {
		guarantee ReplayGuarantee
		mech      SatisfactionMechanism
	}{
		"F-1": {GuaranteeSummary, MechanismAggregate},
		"F-2": {GuaranteeHistorical, MechanismDerivation},
		"F-3": {GuaranteeAuthoritative, MechanismPersisted},
		"F-4": {GuaranteeAuthoritative, MechanismPersisted},
		"F-5": {GuaranteeHistorical, MechanismPersisted},
		"F-6": {GuaranteeAuthoritative, MechanismPersisted},
		"F-7": {GuaranteeSummary, MechanismAggregate},
		"F-8": {GuaranteeHistorical, MechanismPersisted},
	}
	for _, f := range reg.Families() {
		want := expect[f.ID]
		if f.Replay != want.guarantee || f.Satisfaction != want.mech {
			t.Fatalf("%s: guarantee/mechanism = %s/%s, want %s/%s", f.ID, f.Replay, f.Satisfaction, want.guarantee, want.mech)
		}
	}

	// Derivation satisfies HISTORICAL where direct persistence cannot.
	if !GuaranteeCapable(GuaranteeHistorical, RetentionAggregated, MechanismDerivation) {
		t.Fatal("derivation must satisfy HISTORICAL from RET-2 carriage")
	}
	if GuaranteeCapable(GuaranteeHistorical, RetentionAggregated, MechanismPersisted) {
		t.Fatal("direct persistence from RET-2 must not satisfy HISTORICAL")
	}
	if err := CheckFloor(GuaranteeHistorical, RetentionAggregated, MechanismPersisted); err == nil {
		t.Fatal("RL-2 floor check must reject the undershoot")
	} else {
		requireET1(t, err, "RL-2")
	}

	// AUTHORITATIVE requires RET-4 persistence alone.
	if GuaranteeCapable(GuaranteeAuthoritative, RetentionAuthoritative, MechanismDerivation) {
		t.Fatal("derivation must not satisfy AUTHORITATIVE")
	}
	if GuaranteeCapable(GuaranteeAuthoritative, RetentionHistorical, MechanismPersisted) {
		t.Fatal("RET-3 must not satisfy AUTHORITATIVE (RT-4 strict superset)")
	}
	if err := CheckFloor(GuaranteeAuthoritative, RetentionAggregated, MechanismDerivation); err == nil {
		t.Fatal("RL-2 floor check must reject the AUTHORITATIVE undershoot")
	} else {
		requireET1(t, err, "RL-2")
	}
}

func TestRATE1G5HandlerConformanceValidation(t *testing.T) {
	reg, cd := productionConformance(t)

	want := len(productionContracts())
	if got := len(cd.Contracts()); got != want {
		t.Fatalf("registered %d contracts, want %d", got, want)
	}

	// Every contract's outcome class is legal in every served family
	// (AC-E1-5) — re-asserted independently of registration refusal.
	for _, c := range cd.Contracts() {
		for _, id := range c.Families {
			fam, ok := reg.Family(id)
			if !ok {
				t.Fatalf("%s serves unknown family %s", c.Name, id)
			}
			if !containsOutcome(fam.Permitted, c.OutcomeClass) {
				t.Fatalf("%s emits %s, not permitted by %s", c.Name, c.OutcomeClass, fam.ID)
			}
		}
	}

	// Conformant contracts bind onto the surface with WS-B-4 semantics
	// unchanged: explicit delivery, explicit unrouted outcomes (CONC-2).
	env := stimulus.SignalEnvelope{
		SignalID:       "sig-e1",
		SignalType:     stimulus.SignalUnderstandingCompleted,
		SignalCategory: stimulus.CategoryInterpretation,
		Source:         stimulus.SourceHistorical,
	}
	outcomes, err := cd.Dispatcher().Dispatch(context.Background(), []stimulus.SignalEnvelope{env})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if len(outcomes) != 1 || !outcomes[0].Delivered || outcomes[0].Handler != "UnderstandingCompleted#1" {
		t.Fatalf("unexpected dispatch outcomes: %+v", outcomes)
	}

	unrouted := stimulus.SignalEnvelope{SignalID: "sig-e2", SignalType: "NoOneOwnsThis", Source: stimulus.SourceHistorical}
	outcomes, err = cd.Dispatcher().Dispatch(context.Background(), []stimulus.SignalEnvelope{unrouted})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if len(outcomes) != 1 || !outcomes[0].Unrouted {
		t.Fatalf("unrouted envelope must be an explicit outcome: %+v", outcomes)
	}
}

// ————— Dark tests (RAT-E1-D1..D4) —————

func TestRATE1D1FamilyWithNoRetainedOutcomes(t *testing.T) {
	reg, cd := productionConformance(t)
	report := Verify(reg, cd.Contracts())
	for _, f := range report.Findings {
		if f.Subject == "F-1" || f.Subject == "F-7" {
			t.Fatalf("F-1/F-7 must verify without findings (no retained outcomes, aggregate-only): %+v", f)
		}
	}
	f1, _ := reg.Family("F-1")
	for _, c := range AllOutcomeClasses {
		if containsOutcome(f1.Permitted, c) && DurableFloor(c) == RetentionAuthoritative {
			t.Fatalf("F-1 must carry no durable outcomes, but permits %s", c)
		}
	}
}

func TestRATE1D2HistoricalByDerivationFamily(t *testing.T) {
	reg, cd := productionConformance(t)
	f2, _ := reg.Family("F-2")
	if f2.Replay != GuaranteeHistorical || f2.Satisfaction != MechanismDerivation {
		t.Fatalf("F-2 must be the standing derivation case, got %s/%s", f2.Replay, f2.Satisfaction)
	}
	if f2.EffectiveReplayRetention() != RetentionAggregated {
		t.Fatalf("F-2 carriage retains at %s, want RET-2", f2.EffectiveReplayRetention())
	}
	if !GuaranteeCapable(f2.Replay, f2.EffectiveReplayRetention(), f2.Satisfaction) {
		t.Fatal("F-2 derivation must satisfy its HISTORICAL guarantee")
	}
	report := Verify(reg, cd.Contracts())
	for _, f := range report.Findings {
		if f.Subject == "F-2" && f.Section == SectionReplay {
			t.Fatalf("F-2 must verify without replay findings: %+v", f)
		}
	}
}

func TestRATE1D3AggregateOnlyFamily(t *testing.T) {
	// An RT-2 aggregate-only family registers and satisfies SUMMARY by
	// compaction alone.
	reg := AdoptedRegistry()
	agg := Family{
		ID: "F-9", Name: "AggregateFixture",
		Purpose:          "dark-test fixture: RT-2 aggregate-only family",
		Permitted:        []OutcomeClass{OutcomeObservational},
		Prohibited:       []OutcomeClass{OutcomeOperational, OutcomeCandidate, OutcomeGoverned},
		DefaultRetention: RetentionAggregated,
		Replay:           GuaranteeSummary,
		Satisfaction:     MechanismAggregate,
		Types:            []string{"AggregateFixtureObserved"},
	}
	if err := reg.Register(agg); err != nil {
		t.Fatalf("RT-2 aggregate-only family refused: %v", err)
	}
	f1, _ := reg.Family("F-1")
	f7, _ := reg.Family("F-7")
	for _, f := range []Family{f1, f7, agg} {
		if !GuaranteeCapable(f.Replay, f.EffectiveReplayRetention(), f.Satisfaction) {
			t.Fatalf("%s: SUMMARY must be satisfiable by aggregate at RET-2", f.ID)
		}
	}
}

func TestRATE1D4GovernedFamilyRT4Outputs(t *testing.T) {
	reg, cd := productionConformance(t)
	f6, _ := reg.Family("F-6")
	// Governed outputs retain RET-4 even where telemetry is RET-2.
	if f6.RetentionFor(OutcomeGoverned) != RetentionAuthoritative {
		t.Fatalf("F-6 governed outcomes retain at %s, want RET-4 (ambiguity rule)", f6.RetentionFor(OutcomeGoverned))
	}
	if EffectiveRetention(RetentionAggregated, OutcomeGoverned) != RetentionAuthoritative {
		t.Fatal("durable floor must raise governed outcomes to RET-4")
	}
	report := Verify(reg, cd.Contracts())
	for _, f := range report.Findings {
		if f.Subject == "F-6" && (f.Section == SectionRetention || f.Section == SectionBoundary) {
			t.Fatalf("F-6 must verify without retention/boundary findings: %+v", f)
		}
	}
}

// ————— Failure tests (RAT-E1-F1..F5) —————

func TestRATE1F1ProhibitedOutcome(t *testing.T) {
	reg := AdoptedRegistry()
	cd := NewContractDispatcher(stimulus.NewDispatcher(), reg)
	bad := HandlerContract{
		Name: "RUNTIME-CANDIDATE", Class: ClassCandidateProducer, Families: []string{"F-5"},
		SignalTypes:  []string{TypeHandlerDelivered},
		OutcomeClass: OutcomeCandidate,
		Attribution:  "x", ReplaySemantics: "x", Escalation: "x", ExplicitFailure: true,
	}
	err := cd.Register(bad, stub())
	if err == nil {
		t.Fatal("candidate outcome on F-5 accepted")
	}
	requireET1(t, err, "AC-E1-1")
}

func TestRATE1F2ReplayFloorUndershoot(t *testing.T) {
	reg := AdoptedRegistry()
	cd := NewContractDispatcher(stimulus.NewDispatcher(), reg)
	lineage := RL1MinimumIdentifiers
	bad := HandlerContract{
		Name: "UNDERSHOT-CANDIDATE", Class: ClassCandidateProducer, Families: []string{"F-4"},
		SignalTypes:     []string{TypeConfidenceShifted},
		OutcomeClass:    OutcomeCandidate,
		DurableOutcomes: true, LineageFields: lineage,
		ReplayRequirement: GuaranteeHistorical, // family floor is AUTHORITATIVE
		Attribution:       "x", ReplaySemantics: "x", ExplicitFailure: true,
	}
	err := cd.Register(bad, stub())
	if err == nil {
		t.Fatal("replay floor undershoot accepted")
	}
	requireET1(t, err, "RL-2")

	// Family-level undershoot: AUTHORITATIVE guarantee declared against
	// RET-2 direct persistence.
	undershot := Family{
		ID: "F-11", Name: "Undershot",
		Permitted:        []OutcomeClass{OutcomeCandidate},
		Prohibited:       []OutcomeClass{OutcomeObservational, OutcomeOperational, OutcomeGoverned},
		DefaultRetention: RetentionAggregated,
		Replay:           GuaranteeAuthoritative,
		Satisfaction:     MechanismPersisted,
		Types:            []string{"UndershotObserved"},
	}
	if err := reg.Register(undershot); err == nil {
		t.Fatal("family-level replay floor undershoot accepted")
	} else {
		requireET1(t, err, "RL-2")
	}
}

func TestRATE1F3DurableMissingLineage(t *testing.T) {
	reg := AdoptedRegistry()
	cd := NewContractDispatcher(stimulus.NewDispatcher(), reg)
	bad := HandlerContract{
		Name: "LINEAGE-GAP", Class: ClassCandidateProducer, Families: []string{"F-4"},
		SignalTypes:       []string{TypeConfidenceShifted},
		OutcomeClass:      OutcomeCandidate,
		DurableOutcomes:   true,
		LineageFields:     []string{"SignalID", "Subjects", "Source"}, // EventID missing
		ReplayRequirement: GuaranteeAuthoritative,
		Attribution:       "x", ReplaySemantics: "x", ExplicitFailure: true,
	}
	err := cd.Register(bad, stub())
	if err == nil {
		t.Fatal("durable outcome without RL-1 lineage accepted")
	}
	requireET1(t, err, "RL-1")
}

func TestRATE1F4UnknownOutcomeClass(t *testing.T) {
	reg := AdoptedRegistry()
	cd := NewContractDispatcher(stimulus.NewDispatcher(), reg)
	bad := HandlerContract{
		Name: "MISCLASSIFIED", Class: ClassObserver, Families: []string{"F-1"},
		SignalTypes:  []string{TypeKnowledgeAccessed},
		OutcomeClass: OutcomeClass("Misclassified"),
		Attribution:  "x", ReplaySemantics: "x", ExplicitFailure: true,
	}
	err := cd.Register(bad, stub())
	if err == nil {
		t.Fatal("unknown outcome class accepted")
	}
	requireET1(t, err, "AC-E1-9")
}

func TestRATE1F5SilentTermination(t *testing.T) {
	reg := AdoptedRegistry()
	cd := NewContractDispatcher(stimulus.NewDispatcher(), reg)
	bad := HandlerContract{
		Name: "SILENT", Class: ClassObserver, Families: []string{"F-1"},
		SignalTypes:     []string{TypeKnowledgeAccessed},
		OutcomeClass:    OutcomeObservational,
		ExplicitFailure: false, // no typed failure path
		Attribution:     "x", ReplaySemantics: "x", Escalation: "x",
	}
	err := cd.Register(bad, stub())
	if err == nil {
		t.Fatal("silent termination accepted")
	}
	requireET1(t, err, "HR-1")
}

// ————— Conformance determinism (AC-E1-10) —————

func TestRATE1ConformanceReportDeterministic(t *testing.T) {
	reg, cd := productionConformance(t)
	contracts := cd.Contracts()
	first := Verify(reg, contracts)
	second := Verify(reg, contracts)
	if !reflect.DeepEqual(first.Findings, second.Findings) {
		t.Fatalf("verification is not deterministic:\nfirst:  %+v\nsecond: %+v", first.Findings, second.Findings)
	}
	if defects := first.Defects(); len(defects) != 0 {
		t.Fatalf("production conformance set carries defects: %+v", defects)
	}
	// The adopted registry's own family-level contracts (outcome space,
	// retention, replay, boundary) verify defect-free without any handler
	// contracts; CrossArtefact orphan findings are expected there because
	// no contracts were supplied.
	empty := Verify(AdoptedRegistry(), nil)
	for _, f := range empty.Defects() {
		if f.Section != SectionCrossArtefact {
			t.Fatalf("adopted registry carries a family-level defect: %+v", f)
		}
	}
}
