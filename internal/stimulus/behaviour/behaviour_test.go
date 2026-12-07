package behaviour

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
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

// stub binds a no-op handler for contract fixtures.
func stub() stimulus.SignalHandler {
	return stimulus.HandlerFunc(func(ctx context.Context, signal stimulus.SignalEnvelope) error {
		return nil
	})
}

// failing binds a handler that always fails — the runtime-failure path.
func failing() stimulus.SignalHandler {
	return stimulus.HandlerFunc(func(ctx context.Context, signal stimulus.SignalEnvelope) error {
		return store.ET1("test-handler", "", "Handler", "injected handler failure")
	})
}

var evidenceTime = time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)

// evidenceClock is the deterministic evidence clock.
func evidenceClock() func() time.Time {
	return func() time.Time { return evidenceTime }
}

// mustRuntime builds a runtime or fails the test.
func mustRuntime(t *testing.T, opts ...Option) *Runtime {
	t.Helper()
	rt, err := NewRuntime(opts...)
	if err != nil {
		t.Fatalf("runtime construction refused: %v", err)
	}
	return rt
}

// envelope builds a fully lineage-bearing stimulus envelope.
func envelope(signalType, signalID string) stimulus.SignalEnvelope {
	return stimulus.SignalEnvelope{
		SignalID:       signalID,
		SignalType:     signalType,
		SignalCategory: stimulus.CategoryRuntime,
		EventID:        "event-" + signalID,
		Source:         stimulus.SourceHistorical,
		Subjects:       []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "engram-1"}},
		Timestamp:      evidenceTime,
	}
}

// usageContract is the F-1 aggregate-only observational fixture.
func usageContract() family.HandlerContract {
	return family.HandlerContract{
		Name: "USAGE-RECORDER", Class: family.ClassObserver, Families: []string{"F-1"},
		SignalTypes:       []string{family.TypeKnowledgeAccessed, family.TypeKnowledgeUtilised},
		OutcomeClass:      family.OutcomeObservational,
		Attribution:       "Preserved from envelope",
		ReplayRequirement: family.GuaranteeNone,
		ReplaySemantics:   "Aggregated usage summaries; replay by aggregate only (SUMMARY)",
		ExplicitFailure:   true,
		Escalation:        "Persistent recording failure escalates to F-5 typed failure (HR-8)",
	}
}

// dissonanceContract is the F-2/F-4 candidate-producer fixture.
func dissonanceContract() family.HandlerContract {
	return family.HandlerContract{
		Name: "DISSONANCE-CANDIDATE", Class: family.ClassCandidateProducer, Families: []string{"F-2", "F-4"},
		SignalTypes:       []string{family.TypeDissonanceDetected, family.TypeEvidenceContradicted},
		OutcomeClass:      family.OutcomeCandidate,
		DurableOutcomes:   true,
		LineageFields:     append([]string(nil), family.RL1MinimumIdentifiers...),
		Attribution:       "Preserved from envelope (HR-5)",
		ReplayRequirement: family.GuaranteeAuthoritative,
		ReplaySemantics:   "Idempotent per conflict-digest — one candidate per (Subject, conflict-digest) (HR-6)",
		ExplicitFailure:   true,
		Escalation:        "Escalates by emitting into the family that permits the target outcome; chains stay acyclic (HR-8)",
	}
}

// governanceContract is the F-6 governed-outcome fixture.
func governanceContract() family.HandlerContract {
	return family.HandlerContract{
		Name: "GOVERNANCE-OBSERVER", Class: family.ClassGovernanceNotifier, Families: []string{"F-6"},
		SignalTypes:       []string{family.TypeGovernanceActObserved, family.TypeEngramPromotedObserved},
		OutcomeClass:      family.OutcomeGoverned,
		DurableOutcomes:   true,
		LineageFields:     append([]string(nil), family.RL1MinimumIdentifiers...),
		Attribution:       "Governance-act attribution preserved (HR-5)",
		ReplayRequirement: family.GuaranteeAuthoritative,
		ReplaySemantics:   "Audit-only; replay re-observes, never re-executes the act (HR-6)",
		ExplicitFailure:   true,
		Escalation:        "Escalates by emitting into the family that permits the target outcome (HR-8)",
	}
}

// telemetryContract is the F-5 transient-trace fixture (RET-1 observational).
func telemetryContract() family.HandlerContract {
	return family.HandlerContract{
		Name: "RUNTIME-TELEMETRY", Class: family.ClassObserver, Families: []string{"F-5"},
		SignalTypes:       []string{family.TypeHandlerDelivered},
		OutcomeClass:      family.OutcomeObservational,
		Attribution:       "Preserved from envelope (HR-5)",
		ReplayRequirement: family.GuaranteeNone,
		ReplaySemantics:   "Transient traces; no replay obligation (RET-1) (HR-6)",
		ExplicitFailure:   true,
		Escalation:        "Telemetry loss is an explicit, reportable outcome (CONC-2) (HR-8)",
	}
}

// replayContract is the F-8 router fixture (Operational, durable RET-3).
func replayContract() family.HandlerContract {
	return family.HandlerContract{
		Name: "REPLAY-AUDIT", Class: family.ClassRouter, Families: []string{"F-8"},
		SignalTypes: []string{
			stimulus.SignalReplayRequested, stimulus.SignalReplayCompleted,
			family.TypeReplayOutcomeAssigned, family.TypeAuditTrailRequested,
		},
		OutcomeClass:      family.OutcomeOperational,
		DurableOutcomes:   true,
		LineageFields:     append([]string(nil), family.RL1MinimumIdentifiers...),
		Attribution:       "Requester recorded (HR-5)",
		ReplayRequirement: family.GuaranteeHistorical,
		ReplaySemantics:   "Order-preserving re-dispatch; Historical and Replay sources never conflated (HR-6)",
		ExplicitFailure:   true,
		Escalation:        "Replay failure escalates to F-5 typed failure (HR-8)",
	}
}

// behaviourContracts returns the runtime coverage fixture set: the WS-E-1
// review production set minus the fixture DEAD-LETTER contract (dead-letter
// routing is runtime-owned in WS-E-2 and arrives as the built-in
// RUNTIME-DEAD-LETTER contract).
func behaviourContracts() []family.HandlerContract {
	lineage := append([]string(nil), family.RL1MinimumIdentifiers...)
	return []family.HandlerContract{
		usageContract(),
		{
			Name: "UNDERSTANDING-OBSERVER", Class: family.ClassObserver, Families: []string{"F-2"},
			SignalTypes: []string{
				stimulus.SignalUnderstandingStarted, stimulus.SignalUnderstandingCompleted,
				stimulus.SignalUnderstandingFailed, family.TypeDerivedAssertionProduced,
			},
			OutcomeClass:      family.OutcomeObservational,
			Attribution:       "DP-ID-E attribution carried unchanged (HR-5)",
			ReplayRequirement: family.GuaranteeNone,
			ReplaySemantics:   "Lossless carriage; replay re-observes via the FA-UNDERSTANDING-EVENT derivation (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Carriage failure escalates to F-5 typed failure (HR-8)",
		},
		dissonanceContract(),
		// F-3 trio: contract-only (SIF-9 machinery carries no code-level
		// types at WS-E-1) — legal with nil handlers.
		{
			Name: "LIFECYCLE-GOVERNANCE-NOTIFIER", Class: family.ClassGovernanceNotifier, Families: []string{"F-3"},
			OutcomeClass:    family.OutcomeGoverned,
			DurableOutcomes: true, LineageFields: lineage,
			Attribution:       "Machinery attribution preserved (HR-5)",
			ReplayRequirement: family.GuaranteeAuthoritative,
			ReplaySemantics:   "Lifecycle records replay as authoritative history; never re-executed (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Typed failures surfaced to F-5 (HR-8)",
		},
		{
			Name: "LIFECYCLE-CANDIDATE", Class: family.ClassCandidateProducer, Families: []string{"F-3"},
			OutcomeClass:    family.OutcomeCandidate,
			DurableOutcomes: true, LineageFields: lineage,
			Attribution:       "Machinery attribution preserved (HR-5)",
			ReplayRequirement: family.GuaranteeAuthoritative,
			ReplaySemantics:   "Exactly-one resolution per stimulus (SCR-9-2); request replay is authoritative (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Typed failures surfaced to F-5 (HR-8)",
		},
		{
			Name: "LIFECYCLE-FAILURE-SINK", Class: family.ClassDeadLetter, Families: []string{"F-3"},
			OutcomeClass:      family.OutcomeOperational,
			Attribution:       "Machinery attribution preserved (HR-5)",
			ReplayRequirement: family.GuaranteeNone,
			ReplaySemantics:   "Typed failure records persist at RET-3 alongside the records they reference (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Fail-closed: failure resolution is itself a recorded outcome (SCR-9-2, HR-8)",
		},
		{
			Name: "MATURITY-EVIDENCE", Class: family.ClassObserver, Families: []string{"F-4"},
			SignalTypes:       []string{family.TypeMaturityEvidenceObserved, family.TypeKnowledgeStaleObserved},
			OutcomeClass:      family.OutcomeObservational,
			Attribution:       "Preserved from envelope; DP-ID-E where understanding-emitted (HR-5)",
			ReplayRequirement: family.GuaranteeNone,
			ReplaySemantics:   "Idempotent carriage; duplicate evidence collapses on Subjects+EventID (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Intake failure escalates to F-5 typed failure (HR-8)",
		},
		{
			Name: "RELATIONSHIP-OBSERVER", Class: family.ClassObserver, Families: []string{"F-4"},
			SignalTypes: []string{
				family.TypeRelationshipEstablished, family.TypeRelationshipChanged, family.TypeRelationshipDecayed,
			},
			OutcomeClass:      family.OutcomeObservational,
			Attribution:       "Preserved from envelope (HR-5)",
			ReplayRequirement: family.GuaranteeNone,
			ReplaySemantics:   "Observational de-duplication is itself a recorded outcome (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Escalates to F-5 typed failure (HR-8)",
		},
		{
			Name: "REEVAL-CANDIDATE", Class: family.ClassCandidateProducer, Families: []string{"F-4"},
			SignalTypes:     []string{family.TypeConfidenceShifted},
			OutcomeClass:    family.OutcomeCandidate,
			DurableOutcomes: true, LineageFields: lineage,
			Attribution:       "Preserved from envelope (HR-5)",
			ReplayRequirement: family.GuaranteeAuthoritative,
			ReplaySemantics:   "Idempotent — one candidate per (Subject, trigger-digest) (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Escalates by emitting into the family that permits the target outcome (HR-8)",
		},
		telemetryContract(),
		governanceContract(),
		{
			Name: "DISCOVERY-OBSERVER", Class: family.ClassObserver, Families: []string{"F-7"},
			SignalTypes:       []string{family.TypeDiscoveryAdmissionObserved, family.TypeVisibilityChangeObserved},
			OutcomeClass:      family.OutcomeObservational,
			Attribution:       "Preserved from envelope (HR-5)",
			ReplayRequirement: family.GuaranteeNone,
			ReplaySemantics:   "Aggregated discovery telemetry (SUMMARY) (HR-6)",
			ExplicitFailure:   true,
			Escalation:        "Telemetry loss is explicit, never silent (HR-8)",
		},
		replayContract(),
	}
}

// registerAll binds the fixture set, with nil handlers on contract-only
// declarations (the F-3 trio).
func registerAll(t *testing.T, rt *Runtime, contracts []family.HandlerContract, h stimulus.SignalHandler) {
	t.Helper()
	for _, c := range contracts {
		var hh stimulus.SignalHandler
		if len(c.SignalTypes) > 0 {
			hh = h
		}
		if err := rt.Register(c, hh); err != nil {
			t.Fatalf("contract %s refused: %v", c.Name, err)
		}
	}
}

// recordsOf filters ledger entries by disposition.
func recordsOf(t *testing.T, rt *Runtime, d Disposition) []DispatchRecord {
	t.Helper()
	var out []DispatchRecord
	for _, rec := range rt.Ledger().Entries() {
		if rec.Disposition == d {
			out = append(out, rec)
		}
	}
	return out
}

// ————— Golden tests (RAT-E2-G1..G5) —————

func TestRATE2G1HandlerRegistration(t *testing.T) {
	rt := mustRuntime(t)
	registerAll(t, rt, []family.HandlerContract{usageContract()}, stub())

	// The contract is bound and activated on the surface.
	found := false
	for _, c := range rt.Contracts() {
		if c.Name == "USAGE-RECORDER" {
			found = true
		}
	}
	if !found {
		t.Fatal("USAGE-RECORDER missing from the runtime contract registry of record")
	}
	// The runtime-owned dead-letter contract is registered through the same
	// conformance path (WS-E-2-D4).
	dlFound := false
	for _, c := range rt.Contracts() {
		if c.Name == deadLetterContractName {
			dlFound = true
		}
	}
	if !dlFound {
		t.Fatal("runtime dead-letter contract missing from the registry of record")
	}
}

func TestRATE2G2ConformingHandlerAcceptedAndActivated(t *testing.T) {
	rt := mustRuntime(t)
	registerAll(t, rt, []family.HandlerContract{usageContract()}, stub())

	records, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeKnowledgeAccessed, "sig-g2")})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected exactly one record, got %+v", records)
	}
	rec := records[0]
	if rec.Disposition != DispositionDelivered || rec.OutcomeClass != family.OutcomeObservational {
		t.Fatalf("delivered classification wrong: %+v", rec)
	}
	if rec.Handler != "KnowledgeAccessed#1" {
		t.Fatalf("delivery identity wrong: %+v", rec)
	}
	// F-1 retention for an Observational outcome is the RET-2 aggregate
	// default (no durable floor applies).
	if rec.Retention != family.RetentionAggregated {
		t.Fatalf("F-1 observational retention %s, want RET-2", rec.Retention)
	}
}

func TestRATE2G3DispatchLedgerRecordsOutcome(t *testing.T) {
	rt := mustRuntime(t)
	registerAll(t, rt, []family.HandlerContract{dissonanceContract()}, stub())

	env := envelope(family.TypeDissonanceDetected, "sig-g3")
	records, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{env})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected exactly one record, got %+v", records)
	}
	rec := records[0]
	// RL-1 durable witness identifiers embedded verbatim (AC-E2-6).
	if rec.SignalID != env.SignalID || rec.EventID != env.EventID ||
		rec.Source != env.Source || !reflect.DeepEqual(rec.Subjects, env.Subjects) {
		t.Fatalf("RL-1 lineage incomplete: %+v", rec)
	}
	// Candidate classification at the F-2 effective retention: the Candidate
	// durable floor raises RET-2 carriage to RET-4.
	if rec.OutcomeClass != family.OutcomeCandidate || rec.Retention != family.RetentionAuthoritative {
		t.Fatalf("candidate classification wrong: %+v", rec)
	}
	if rec.Disposition != DispositionDelivered {
		t.Fatalf("disposition wrong: %+v", rec)
	}
	if got := len(rt.Ledger().Entries()); got != 1 {
		t.Fatalf("ledger holds %d entries, want 1", got)
	}
}

func TestRATE2G4DeadLetterRouting(t *testing.T) {
	// Path 1 — unrouted: an F-6 type with no registered handler escalates
	// into F-5 and dead-letters (HR-8; CONC-2).
	rt := mustRuntime(t)
	registerAll(t, rt, []family.HandlerContract{usageContract()}, stub())
	orig := envelope(family.TypeEngramPromotedObserved, "sig-unrouted")
	records, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{orig})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("unrouted dispatch must produce exactly unrouted + dead-letter records, got %+v", records)
	}
	if records[0].Disposition != DispositionUnrouted || records[0].Handler != "" ||
		records[0].OutcomeClass != family.OutcomeOperational || records[0].Retention != family.RetentionHistorical {
		t.Fatalf("unrouted record wrong: %+v", records[0])
	}
	deadLettered := records[1]
	if deadLettered.Disposition != DispositionDeadLettered || deadLettered.Handler != "DispatchUnrouted#1" ||
		deadLettered.SignalID != orig.SignalID+":escalation" ||
		deadLettered.SignalType != family.TypeDispatchUnrouted ||
		deadLettered.EscalationOf != orig.SignalID ||
		deadLettered.OutcomeClass != family.OutcomeOperational ||
		deadLettered.Retention != family.RetentionHistorical ||
		deadLettered.EventID != orig.EventID || deadLettered.Source != orig.Source ||
		!reflect.DeepEqual(deadLettered.Subjects, orig.Subjects) {
		t.Fatalf("dead-letter record wrong: %+v", deadLettered)
	}

	// Path 2 — handler failure: the failure is an explicit record, then the
	// escalation dead-letters (RET-4; CONC-2).
	rt2 := mustRuntime(t)
	flaky := family.HandlerContract{
		Name: "FLAKY-USAGE", Class: family.ClassObserver, Families: []string{"F-1"},
		SignalTypes: []string{family.TypeKnowledgeAccessed}, OutcomeClass: family.OutcomeObservational,
		Attribution: "x", ReplaySemantics: "x", Escalation: "x", ExplicitFailure: true,
	}
	if err := rt2.Register(flaky, failing()); err != nil {
		t.Fatalf("flaky contract refused: %v", err)
	}
	failed := envelope(family.TypeKnowledgeAccessed, "sig-fail")
	records, err = rt2.Dispatch(context.Background(), []stimulus.SignalEnvelope{failed})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("failed dispatch must produce exactly failed + dead-letter records, got %+v", records)
	}
	if records[0].Disposition != DispositionFailed || records[0].Err == "" ||
		records[0].OutcomeClass != family.OutcomeOperational || records[0].Retention != family.RetentionHistorical {
		t.Fatalf("failed record wrong: %+v", records[0])
	}
	if records[1].Disposition != DispositionDeadLettered || records[1].Handler != "HandlerFailed#1" ||
		records[1].SignalType != family.TypeHandlerFailed || records[1].EscalationOf != failed.SignalID {
		t.Fatalf("failure dead-letter record wrong: %+v", records[1])
	}

	// Bounded escalation: no record ever carries a second-hop derivation.
	for _, rec := range append(records, rt.Ledger().Entries()...) {
		if len(rec.SignalID) > 0 && countSuffix(rec.SignalID, ":escalation") > 1 {
			t.Fatalf("escalation re-escalated — the hop must be bounded: %+v", rec)
		}
	}
}

func countSuffix(s, suffix string) int {
	count := 0
	for i := 0; i+len(suffix) <= len(s); i++ {
		if s[i:i+len(suffix)] == suffix {
			count++
		}
	}
	return count
}

func TestRATE2G5ReplayFloorEnforcement(t *testing.T) {
	// Policy undershoot is refused (RL-2; AC-E2-5): F-5's HISTORICAL
	// guarantee cannot be honoured at RET-2 by direct persistence.
	_, err := NewRuntime(WithPolicy(RetentionPolicy{ByFamily: map[string]family.RetentionClass{
		"F-5": family.RetentionAggregated,
	}}))
	requireET1(t, err, "RL-2")

	// Policy excess is accepted: deployment may exceed, never undershoot.
	mustRuntime(t, WithPolicy(RetentionPolicy{ByFamily: map[string]family.RetentionClass{
		"F-5": family.RetentionAuthoritative,
	}}))

	// The floor-equality posture is the accepted default.
	mustRuntime(t)
}

// ————— Review Condition C-1 —————

func TestWSEReviewC1DuplicateContractNameRefused(t *testing.T) {
	rt := mustRuntime(t)
	if err := rt.Register(usageContract(), stub()); err != nil {
		t.Fatalf("first registration refused: %v", err)
	}
	duplicate := usageContract()
	duplicate.SignalTypes = []string{family.TypeKnowledgeUtilised}
	err := rt.Register(duplicate, stub())
	requireET1(t, err, "WS-E2-C1")
}

// ————— Dark tests (RAT-E2-D1..D4) —————

func TestRATE2D1TransientFamily(t *testing.T) {
	rt := mustRuntime(t)
	// The RET-1 trace fixture is non-durable: no lineage fields are
	// required, and registration succeeds without them.
	contract := telemetryContract()
	contract.LineageFields = nil
	if err := rt.Register(contract, stub()); err != nil {
		t.Fatalf("transient trace contract refused: %v", err)
	}
	records, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeHandlerDelivered, "sig-d1")})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if len(records) != 1 || records[0].OutcomeClass != family.OutcomeObservational {
		t.Fatalf("trace record wrong: %+v", records)
	}
	// F-5 observational traces retain at RET-1 with no replay obligation.
	if records[0].Retention != family.RetentionTransient {
		t.Fatalf("transient trace retention %s, want RET-1", records[0].Retention)
	}
}

func TestRATE2D2HistoricalByDerivationFamily(t *testing.T) {
	rt := mustRuntime(t)
	// F-2 satisfies HISTORICAL by derivation; a contract may bind the
	// carriage at exactly the family floor.
	contract := dissonanceContract()
	contract.Families = []string{"F-2"} // F-4's floor is AUTHORITATIVE; bind the derivation family alone
	contract.SignalTypes = []string{family.TypeDissonanceDetected}
	contract.ReplayRequirement = family.GuaranteeHistorical
	if err := rt.Register(contract, stub()); err != nil {
		t.Fatalf("derivation-family contract refused: %v", err)
	}
	if _, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeDissonanceDetected, "sig-d2")}); err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
}

func TestRATE2D3AggregateOnlyFamily(t *testing.T) {
	rt := mustRuntime(t)
	registerAll(t, rt, []family.HandlerContract{usageContract()}, stub())
	records, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeKnowledgeUtilised, "sig-d3")})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if len(records) != 1 || records[0].Retention != family.RetentionAggregated {
		t.Fatalf("aggregate-only record wrong: %+v", records)
	}
}

func TestRATE2D4GovernedFamilyRT4Outputs(t *testing.T) {
	rt := mustRuntime(t)
	registerAll(t, rt, []family.HandlerContract{governanceContract()}, stub())
	env := envelope(family.TypeGovernanceActObserved, "sig-d4")
	records, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{env})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	if len(records) != 1 {
		t.Fatalf("expected exactly one record, got %+v", records)
	}
	rec := records[0]
	if rec.OutcomeClass != family.OutcomeGoverned || rec.Retention != family.RetentionAuthoritative {
		t.Fatalf("governed classification wrong: %+v", rec)
	}
	// Governed records carry the full RL-1 lineage (AC-E2-6).
	if rec.SignalID != env.SignalID || rec.EventID != env.EventID ||
		rec.Source != env.Source || len(rec.Subjects) == 0 {
		t.Fatalf("governed record lineage incomplete: %+v", rec)
	}
}

// ————— Failure tests (RAT-E2-F1..F5) —————

func TestRATE2F1UnknownOutcomeClass(t *testing.T) {
	rt := mustRuntime(t)
	bad := usageContract()
	bad.OutcomeClass = family.OutcomeClass("Misclassified")
	err := rt.Register(bad, stub())
	requireET1(t, err, "AC-E1-9")
}

func TestRATE2F2ReplayFloorUndershoot(t *testing.T) {
	rt := mustRuntime(t)
	// Handler-level undershoot: HISTORICAL requirement against F-6's
	// AUTHORITATIVE family floor.
	lineage := append([]string(nil), family.RL1MinimumIdentifiers...)
	undershot := family.HandlerContract{
		Name: "UNDERSHOT-GOVERNANCE", Class: family.ClassGovernanceNotifier, Families: []string{"F-6"},
		SignalTypes: []string{family.TypeGovernanceActObserved}, OutcomeClass: family.OutcomeGoverned,
		DurableOutcomes: true, LineageFields: lineage,
		ReplayRequirement: family.GuaranteeHistorical,
		Attribution:       "x", ReplaySemantics: "x", ExplicitFailure: true,
	}
	err := rt.Register(undershot, stub())
	requireET1(t, err, "RL-2")

	// Policy-level undershoot: F-3's AUTHORITATIVE guarantee cannot be
	// honoured at RET-3 by direct persistence (RT-4 strict superset).
	_, err = NewRuntime(WithPolicy(RetentionPolicy{ByFamily: map[string]family.RetentionClass{
		"F-3": family.RetentionHistorical,
	}}))
	requireET1(t, err, "RL-2")
}

func TestRATE2F3DurableMissingLineage(t *testing.T) {
	rt := mustRuntime(t)
	bad := dissonanceContract()
	bad.LineageFields = []string{"SignalID", "Subjects", "Source"} // EventID missing
	err := rt.Register(bad, stub())
	requireET1(t, err, "RL-1")

	// The ledger enforces the same floor at the provider: a record that
	// cannot demonstrate lineage is refused, never persisted incomplete.
	l := NewMemoryLedger()
	err = l.Record(context.Background(), DispatchRecord{
		SignalID: "sig-x", EventID: "evt-x", Source: stimulus.SourceHistorical,
		OutcomeClass: family.OutcomeOperational, Disposition: DispositionFailed,
	})
	requireET1(t, err, "RL-1")
}

func TestRATE2F4SilentOutcome(t *testing.T) {
	rt := mustRuntime(t)
	// A contract without a typed failure path is refused (HR-1).
	silent := usageContract()
	silent.ExplicitFailure = false
	err := rt.Register(silent, stub())
	requireET1(t, err, "HR-1")

	// A runtime handler failure is never silent either: it becomes an
	// explicit Failed ledger record (CONC-2; AC-E2-7).
	rt2 := mustRuntime(t)
	flaky := family.HandlerContract{
		Name: "FLAKY-USAGE", Class: family.ClassObserver, Families: []string{"F-1"},
		SignalTypes: []string{family.TypeKnowledgeAccessed}, OutcomeClass: family.OutcomeObservational,
		Attribution: "x", ReplaySemantics: "x", Escalation: "x", ExplicitFailure: true,
	}
	if err := rt2.Register(flaky, failing()); err != nil {
		t.Fatalf("flaky contract refused: %v", err)
	}
	if _, err := rt2.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeKnowledgeAccessed, "sig-f4")}); err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	failed := recordsOf(t, rt2, DispositionFailed)
	if len(failed) == 0 || failed[0].Err == "" {
		t.Fatalf("runtime failure must be an explicit ledger record: %+v", failed)
	}
}

func TestRATE2F5IllegalFamilyOutcome(t *testing.T) {
	rt := mustRuntime(t)
	bad := family.HandlerContract{
		Name: "RUNTIME-CANDIDATE", Class: family.ClassCandidateProducer, Families: []string{"F-5"},
		SignalTypes: []string{family.TypeHandlerDelivered}, OutcomeClass: family.OutcomeCandidate,
		Attribution: "x", ReplaySemantics: "x", Escalation: "x", ExplicitFailure: true,
	}
	err := rt.Register(bad, stub())
	requireET1(t, err, "AC-E1-1")
}

// ————— Coverage and determinism (AC-E2-8, AC-E2-10) —————

func TestACE28AllOutcomeClassesRepresented(t *testing.T) {
	rt := mustRuntime(t)
	registerAll(t, rt, behaviourContracts(), stub())
	report := Verify(rt)
	for _, f := range report.Findings {
		if f.Rule == "AC-E2-8" {
			t.Fatalf("coverage fixture set must represent all four outcome classes: %+v", f)
		}
	}
	if defects := report.Defects(); len(defects) != 0 {
		t.Fatalf("coverage fixture set carries defects: %+v", defects)
	}

	// Negative: a runtime with only the observational fixture lacks
	// Candidate and Governed representation (Operational is covered by the
	// runtime-owned dead-letter contract).
	minimal := mustRuntime(t)
	registerAll(t, minimal, []family.HandlerContract{usageContract()}, stub())
	var missing []string
	for _, f := range Verify(minimal).Findings {
		if f.Rule == "AC-E2-8" {
			missing = append(missing, f.Subject)
		}
	}
	if !reflect.DeepEqual(missing, []string{"Candidate", "Governed"}) {
		t.Fatalf("coverage gaps %v, want [Candidate Governed]", missing)
	}
}

func TestRuntimeEvidenceDeterministic(t *testing.T) {
	envelopes := []stimulus.SignalEnvelope{
		envelope(family.TypeKnowledgeAccessed, "sig-det-1"),
		envelope(family.TypeDissonanceDetected, "sig-det-2"),
		envelope(family.TypeGovernanceActObserved, "sig-det-3"),
		envelope(family.TypeEngramPromotedObserved, "sig-det-4"), // unrouted → escalation
	}
	build := func(t *testing.T) *Runtime {
		rt := mustRuntime(t, WithLedger(NewMemoryLedger(WithLedgerClock(evidenceClock()))))
		registerAll(t, rt, behaviourContracts(), stub())
		if _, err := rt.Dispatch(context.Background(), envelopes); err != nil {
			t.Fatalf("dispatch failed: %v", err)
		}
		return rt
	}
	first, second := build(t), build(t)
	if !reflect.DeepEqual(first.Ledger().Entries(), second.Ledger().Entries()) {
		t.Fatalf("ledger evidence is not deterministic across identical runs")
	}
	v1, v2 := Verify(first), Verify(second)
	if !reflect.DeepEqual(v1.Findings, v2.Findings) {
		t.Fatalf("verification is not deterministic across identical runs")
	}
	if defects := v1.Defects(); len(defects) != 0 {
		t.Fatalf("determinism fixture set carries defects: %+v", defects)
	}
}
