package behaviour

// WS-E-7 Replay Execution Behaviour tests (commission
// AUTHORITY-ECOS-F-15-WS-E-7-COMMISSION-01): Golden RAT-E7-G1..G7, Dark
// RAT-E7-D1..D5, Failure RAT-E7-F1..F6, Integration RAT-E7-I1..I7, plus the
// WSER7 guards of the implementation (RO-1..RO-5 assignment paths, outcome
// closure, no-mutation, Replay source carriage, request identity, readiness
// gates).

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
)

// ————— WS-E-7 test fixtures —————

// replayRuntime builds a deterministic runtime over the given contracts with
// an emitting handler and clock-injected ledgers, including the WS-E-7
// replay outcome ledger.
func replayRuntime(t *testing.T, contracts []family.HandlerContract, h stimulus.SignalHandler) *Runtime {
	t.Helper()
	rt := mustRuntime(t,
		WithLedger(NewMemoryLedger(WithLedgerClock(evidenceClock()))),
		WithCandidateLedger(NewMemoryCandidateLedger(WithCandidateClock(evidenceClock()))),
		WithDecisionLedger(NewMemoryDecisionLedger(WithDecisionClock(evidenceClock()))),
		WithExecutionLedger(NewMemoryExecutionLedger(WithExecutionClock(evidenceClock()))),
		WithReplayLedger(NewMemoryReplayLedger(WithReplayClock(evidenceClock()))),
	)
	for _, c := range contracts {
		var hh stimulus.SignalHandler
		if len(c.SignalTypes) > 0 {
			hh = h
		}
		if err := rt.Register(c, hh); err != nil {
			t.Fatalf("contract %s refused: %v", c.Name, err)
		}
	}
	return rt
}

// replayRequest builds a lawful replay request over the RL-1 minimum lineage
// of record. Requests dispatch as SignalReplayRequested — the signal type of
// record is runtime-derived, never carried on the request.
func replayRequest(targetKind, targetID string) ReplayRequest {
	return ReplayRequest{
		TargetKind:  targetKind,
		TargetID:    targetID,
		RequestedBy: "replay-e7",
		SignalID:    "sig-e7-replay",
		EventID:     "event-sig-e7-replay",
		Source:      stimulus.SourceHistorical,
		Subjects:    []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "engram-1"}},
	}
}

// requestOK performs one replay request or fails the test.
func requestOK(t *testing.T, rt *Runtime, req ReplayRequest) ReplayOutcome {
	t.Helper()
	out, err := rt.RequestReplay(context.Background(), req)
	if err != nil {
		t.Fatalf("replay request refused: %v", err)
	}
	return out
}

// lawfulReplayRecord builds one otherwise-lawful replay outcome record over
// the given target, for ledger-level refusal tests.
func lawfulReplayRecord(sig, targetID string, mutate func(*ReplayOutcomeRecord)) ReplayOutcomeRecord {
	subjects := []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "engram-1"}}
	r := ReplayOutcomeRecord{
		TargetKind:   ReplayTargetCandidate,
		TargetID:     targetID,
		OutcomeClass: ReplayOutcomeReproduced,
		RequestedBy:  "replay-e7",
		SignalID:     sig,
		EventID:      "event-" + sig,
		Source:       stimulus.SourceHistorical,
		Subjects:     subjects,
		SignalType:   stimulus.SignalReplayRequested,
		Retention:    family.RetentionHistorical,
		Stage:        ReplayStageCompleted,
	}
	r.ReplayID = deriveReplayIdentity(r.TargetKind, r.TargetID, r.RequestedBy, r.SignalType, r.EventID, r.Subjects)
	if mutate != nil {
		mutate(&r)
	}
	return r
}

// ————— Golden tests (RAT-E7-G1..G7) —————

func TestRATE7G1ReplayRequestProducesLawfulExecution(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-g1")
	out := requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	if out.Suppressed {
		t.Fatalf("lawful replay request was suppressed: %+v", out)
	}
	if out.Outcome.OutcomeClass != ReplayOutcomeReproduced {
		t.Fatalf("replay outcome class %q, want %s (RO-1): %s", out.Outcome.OutcomeClass, ReplayOutcomeReproduced, out.Outcome.Detail)
	}
}

func TestRATE7G2ReplayDispatchOperational(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-g2")
	out := requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	delivered := false
	for _, rec := range rt.Ledger().Entries() {
		if rec.Disposition == DispositionDelivered && rec.SignalType == stimulus.SignalReplayRequested &&
			rec.SignalID == "sig-e7-replay" {
			// The delivery identity ("type#n") must resolve to the runtime
			// replay handler's contract of record (WS-E-7-D2).
			if c, ok := rt.contractForHandlerName(rec.Handler); ok && c.Name == replayBehaviourContract().Name {
				delivered = true
			}
		}
	}
	if !delivered {
		t.Fatalf("replay request produced no Delivered ReplayRequested dispatch over the runtime replay handler of record: %+v", out)
	}
}

func TestRATE7G3ReplayOutcomeAssigned(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-g3")
	out := requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	entries := rt.Replays().Entries()
	if len(entries) != 1 {
		t.Fatalf("replay ledger holds %d entries, want 1", len(entries))
	}
	r := entries[0]
	if r.ReplayID != out.Outcome.ReplayID || r.OutcomeClass != ReplayOutcomeReproduced {
		t.Fatalf("assigned outcome of record wrong: %+v vs %+v", r, out.Outcome)
	}
	if r.RequestedBy != "replay-e7" {
		t.Fatalf("outcome attribution %q, want replay-e7 (HR-5)", r.RequestedBy)
	}
}

func TestRATE7G4ReplayLifecycleRecord(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-g4")
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	r := rt.Replays().Entries()[0]
	if r.Stage != ReplayStageCompleted {
		t.Fatalf("replay lifecycle stage %q, want %s", r.Stage, ReplayStageCompleted)
	}
	if r.Retention != family.RetentionHistorical {
		t.Fatalf("replay lifecycle retention %v, want %v (RL-2)", r.Retention, family.RetentionHistorical)
	}
	if !r.At.Equal(evidenceTime) {
		t.Fatalf("replay lifecycle timestamp %v, want %v", r.At, evidenceTime)
	}
}

func TestRATE7G5ReplayAuditReconstruction(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-g5")
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	report := AuditReplays(rt)
	if len(report.Findings) != 0 {
		t.Fatalf("replay audit reconstruction produced findings: %+v", report.Findings)
	}
	if report.Replays != 1 {
		t.Fatalf("replay audit reconstruction saw %d outcomes, want 1", report.Replays)
	}
}

func TestRATE7G6ReplayOutcomeCatalogueComplete(t *testing.T) {
	want := []string{ReplayOutcomeReproduced, ReplayOutcomeEquivalent, ReplayOutcomeDiverged, ReplayOutcomeFailed, ReplayOutcomeEscalated}
	if got := ReplayOutcomeClasses(); !reflect.DeepEqual(got, want) {
		t.Fatalf("outcome classes %v, want %v", got, want)
	}
	rows := ReplayOutcomeCatalogue()
	if len(rows) != 5 {
		t.Fatalf("outcome catalogue holds %d rows, want 5", len(rows))
	}
	for i, row := range rows {
		if row.OutcomeClass != want[i] {
			t.Fatalf("catalogue row %d cites class %q, want %q", i, row.OutcomeClass, want[i])
		}
		if row.Name == "" || row.Meaning == "" || row.RetentionClass == "" || row.ReplayClass == "" || row.LifecycleRule == "" || row.Assignment == "" {
			t.Fatalf("catalogue row %d carries a blank field: %+v", i, row)
		}
	}
}

func TestRATE7G7ReplayDeterminism(t *testing.T) {
	run := func(t *testing.T) ReplayOutcomeRecord {
		rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
		c := reviewFlowCandidate(t, rt, "sig-e7-g7")
		intakeOK(t, rt, acceptedDecision(c, "governance-e7-g7"))
		e := soleExecution(t, rt)
		out := requestOK(t, rt, replayRequest(ReplayTargetExecution, e.ExecutionID))
		return out.Outcome
	}
	a := run(t)
	b := run(t)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("replay outcome not deterministic across identical runs:\n%+v\n%+v", a, b)
	}
	if a.OutcomeClass != ReplayOutcomeReproduced || a.ChainDigest == "" {
		t.Fatalf("execution chain replay of record wrong: %+v", a)
	}
}

// ————— Dark tests (RAT-E7-D1..D5) —————

func TestRATE7D1DuplicateRequestCollapses(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-d1")
	out1 := requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	out2 := requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	if !out2.Suppressed {
		t.Fatalf("duplicate replay request did not collapse: %+v", out2)
	}
	if !reflect.DeepEqual(out2.Outcome, out1.Outcome) {
		t.Fatalf("collapsed replay returned a different outcome than the outcome of record:\n%+v\n%+v", out2.Outcome, out1.Outcome)
	}
	if len(rt.Replays().Entries()) != 1 {
		t.Fatalf("duplicate request produced %d outcomes, want 1", len(rt.Replays().Entries()))
	}
}

func TestRATE7D2ReplayWithoutArtefactRecordsLawfulOutcome(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	out := requestOK(t, rt, replayRequest(ReplayTargetCandidate, "cand-no-such-thing"))
	if out.Suppressed {
		t.Fatalf("replay of a missing artefact collapsed rather than recording its lawful outcome: %+v", out)
	}
	if out.Outcome.OutcomeClass != ReplayOutcomeFailed {
		t.Fatalf("replay of a missing artefact assigned %q, want %s (RO-4)", out.Outcome.OutcomeClass, ReplayOutcomeFailed)
	}
	if !strings.Contains(out.Outcome.Detail, "(RAT-E7-D2)") {
		t.Fatalf("RO-4 outcome detail does not cite its dark-path test: %s", out.Outcome.Detail)
	}
}

func TestRATE7D3MinimalLawfulLineageSucceeds(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-d3")
	// The request of record carries exactly the RL-1 minimum identifiers and
	// one subject — the minimal lawful lineage.
	req := replayRequest(ReplayTargetCandidate, c.CandidateID)
	if len(req.Subjects) != 1 {
		t.Fatalf("minimal lineage fixture carries %d subjects, want 1", len(req.Subjects))
	}
	out := requestOK(t, rt, req)
	if out.Outcome.OutcomeClass != ReplayOutcomeReproduced {
		t.Fatalf("replay over minimal lawful lineage assigned %q, want %s: %s", out.Outcome.OutcomeClass, ReplayOutcomeReproduced, out.Outcome.Detail)
	}
}

func TestRATE7D4SuppressionRecorded(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-d4")
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	var suppressed *DispatchRecord
	for _, rec := range rt.Ledger().Entries() {
		if rec.Disposition == DispositionReplaySuppressed {
			r := rec
			suppressed = &r
		}
	}
	if suppressed == nil {
		t.Fatalf("duplicate request recorded no ReplaySuppressed disposition — a silent drop")
	}
	if !strings.Contains(suppressed.Detail, c.CandidateID) {
		t.Fatalf("ReplaySuppressed disposition %q does not cite the replay target of record %q", suppressed.Detail, c.CandidateID)
	}
}

func TestRATE7D5NoSilentOverwrite(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-d5")
	out1 := requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	entries := rt.Replays().Entries()
	if len(entries) != 1 {
		t.Fatalf("replay ledger holds %d entries, want 1", len(entries))
	}
	if !reflect.DeepEqual(entries[0], out1.Outcome) {
		t.Fatalf("outcome of record was altered by a duplicate request:\n%+v\n%+v", entries[0], out1.Outcome)
	}
}

// ————— Failure tests (RAT-E7-F1..F6) —————

func TestRATE7F1ReplayMutatesNothing(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-f1")
	intakeOK(t, rt, acceptedDecision(c, "governance-e7-f1"))
	e := soleExecution(t, rt)
	cands := append([]ReviewCandidate(nil), rt.Candidates().Entries()...)
	execs := append([]ExecutionRecord(nil), rt.Executions().Entries()...)
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	requestOK(t, rt, replayRequest(ReplayTargetExecution, e.ExecutionID))
	if got := rt.Candidates().Entries(); !reflect.DeepEqual(cands, got) {
		t.Fatalf("candidate estate mutated by replay:\n%+v\n%+v", cands, got)
	}
	if got := rt.Executions().Entries(); !reflect.DeepEqual(execs, got) {
		t.Fatalf("execution estate mutated by replay:\n%+v\n%+v", execs, got)
	}
}

func TestRATE7F2ReplayMutatesGovernanceNothing(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-f2")
	intakeOK(t, rt, acceptedDecision(c, "governance-e7-f2"))
	decs := append([]GovernanceDecision(nil), rt.Decisions().Entries()...)
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	if got := rt.Decisions().Entries(); !reflect.DeepEqual(decs, got) {
		t.Fatalf("decision ledger mutated by replay (RI-2):\n%+v\n%+v", decs, got)
	}
}

func TestRATE7F3RequestWithoutLineageRefused(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-f3")
	req := replayRequest(ReplayTargetCandidate, c.CandidateID)
	req.EventID = ""
	_, err := rt.RequestReplay(context.Background(), req)
	requireET1(t, err, "RL-1")
	if got := rt.Replays().Entries(); len(got) != 0 {
		t.Fatalf("refused request recorded %d replay outcomes — nothing is recorded on refusal", len(got))
	}
}

func TestRATE7F4AnonymousReplayRefused(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-f4")
	req := replayRequest(ReplayTargetCandidate, c.CandidateID)
	req.RequestedBy = " "
	_, err := rt.RequestReplay(context.Background(), req)
	requireET1(t, err, RuleWSER7D1)
	// The ledger of record holds the same posture: an anonymous replay
	// outcome is refused (HR-5).
	record := lawfulReplayRecord("sig-e7-f4", c.CandidateID, func(r *ReplayOutcomeRecord) {
		r.RequestedBy = ""
		r.ReplayID = ""
	})
	if err := rt.Replays().RecordReplay(context.Background(), record); err != nil {
		requireET1(t, err, RuleWSER7D1)
	} else {
		t.Fatalf("anonymous replay outcome of record accepted")
	}
}

func TestRATE7F5StageBypassRefused(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	record := lawfulReplayRecord("sig-e7-f5", "cand-e7-f5", func(r *ReplayOutcomeRecord) {
		r.Stage = "Assigned"
	})
	if err := rt.Replays().RecordReplay(context.Background(), record); err != nil {
		requireET1(t, err, RuleWSER7X1)
	} else {
		t.Fatalf("replay outcome outside the %s stage of record accepted", ReplayStageCompleted)
	}
}

func TestRATE7F6UnclassifiedOutcomeRefused(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	record := lawfulReplayRecord("sig-e7-f6", "cand-e7-f6", func(r *ReplayOutcomeRecord) {
		r.OutcomeClass = "RO-6"
	})
	if err := rt.Replays().RecordReplay(context.Background(), record); err != nil {
		requireET1(t, err, RuleWSER7X1)
	} else {
		t.Fatalf("unclassified replay outcome accepted — the RO-1..RO-5 space of record is closed")
	}
}

// ————— RO-1..RO-5 assignment paths (WS-E-7-D3) —————

func TestWSER7CandidateReplayEquivalent(t *testing.T) {
	emitter := &proposingHandler{propose: func(env stimulus.SignalEnvelope) *CandidateProposal {
		p := &CandidateProposal{Kind: CandidateKindReview, Attribution: "review-surface-1", Rationale: "evidence contradicts recorded understanding"}
		if _, replayed := env.Metadata["replay-of"]; replayed {
			p.Rationale = "replay-carried rationale"
		}
		return p
	}}
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, emitter)
	c := reviewFlowCandidate(t, rt, "sig-e7-ro2")
	out := requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	if out.Outcome.OutcomeClass != ReplayOutcomeEquivalent {
		t.Fatalf("replay with a varied rationale assigned %q, want %s (RO-2): %s", out.Outcome.OutcomeClass, ReplayOutcomeEquivalent, out.Outcome.Detail)
	}
	if !strings.Contains(out.Outcome.Detail, "Rationale") {
		t.Fatalf("RO-2 outcome does not name the differing field: %s", out.Outcome.Detail)
	}
}

func TestWSER7CandidateReplayDiverged(t *testing.T) {
	emitter := &proposingHandler{propose: func(env stimulus.SignalEnvelope) *CandidateProposal {
		p := &CandidateProposal{Kind: CandidateKindReview, Attribution: "review-surface-1", Rationale: "evidence contradicts recorded understanding"}
		if _, replayed := env.Metadata["replay-of"]; replayed {
			p.Metadata = map[string]any{"approved": "true"}
		}
		return p
	}}
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, emitter)
	c := reviewFlowCandidate(t, rt, "sig-e7-ro3")
	out := requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	if out.Outcome.OutcomeClass != ReplayOutcomeDiverged {
		t.Fatalf("replay with governance metadata assigned %q, want %s (RO-3): %s", out.Outcome.OutcomeClass, ReplayOutcomeDiverged, out.Outcome.Detail)
	}
}

func TestWSER7CandidateReplayFailedUnresolvableHandler(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	subjects := []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "engram-1"}}
	trigger := deriveTriggerDigest(family.TypeDissonanceDetected, "event-sig-e7-ghost", subjects)
	ghost := ReviewCandidate{
		CandidateID:   deriveCandidateID(FamilyReview, trigger),
		Family:        FamilyReview,
		Status:        CandidateStatusGovernanceIntake,
		SignalID:      "sig-e7-ghost",
		EventID:       "event-sig-e7-ghost",
		Source:        stimulus.SourceHistorical,
		Subjects:      subjects,
		SignalType:    family.TypeDissonanceDetected,
		Handler:       "GhostType#9",
		TriggerDigest: trigger,
		Attribution:   "ghost-surface",
		GovernanceIntake: GovernanceIntake{
			IntakeID:    deriveIntakeID(deriveCandidateID(FamilyReview, trigger)),
			CandidateID: deriveCandidateID(FamilyReview, trigger),
			Disposition: IntakeDispositionRecorded,
		},
	}
	if err := rt.Candidates().RecordCandidate(context.Background(), ghost); err != nil {
		t.Fatalf("ghost candidate of record refused: %v", err)
	}
	out := requestOK(t, rt, replayRequest(ReplayTargetCandidate, ghost.CandidateID))
	if out.Outcome.OutcomeClass != ReplayOutcomeFailed {
		t.Fatalf("replay citing an unresolvable handler assigned %q, want %s (RO-4): %s", out.Outcome.OutcomeClass, ReplayOutcomeFailed, out.Outcome.Detail)
	}
	if !strings.Contains(out.Outcome.Detail, "GhostType#9") {
		t.Fatalf("RO-4 outcome does not cite the unresolvable handler of record: %s", out.Outcome.Detail)
	}
}

func TestWSER7ExecutionReplayEscalated(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-ro5")
	intakeOK(t, rt, acceptedDecision(c, "governance-e7-ro5"))
	ghost := forgedExecution(t, rt, ConsequenceKnowledge, "no-such-decision")
	if err := rt.Executions().RecordExecution(context.Background(), ghost); err != nil {
		t.Fatalf("forged execution of record refused: %v", err)
	}
	out := requestOK(t, rt, replayRequest(ReplayTargetExecution, ghost.ExecutionID))
	if out.Outcome.OutcomeClass != ReplayOutcomeEscalated {
		t.Fatalf("replay of a chainless execution assigned %q, want %s (RO-5): %s", out.Outcome.OutcomeClass, ReplayOutcomeEscalated, out.Outcome.Detail)
	}
	if !hasDisposition(rt, DispositionDeadLettered) {
		t.Fatalf("RO-5 concern produced no DeadLettered disposition of record (HR-8)")
	}
	report := AuditReplays(rt)
	if len(report.Findings) != 0 {
		t.Fatalf("RO-5 escalation left audit findings: %+v", report.Findings)
	}
}

// ————— WSER7 implementation guards —————

func TestWSER7ReplayOutcomeClosure(t *testing.T) {
	classes := ReplayOutcomeClasses()
	if len(classes) != 5 {
		t.Fatalf("outcome space holds %d classes, want 5", len(classes))
	}
	for _, c := range classes {
		if !replayOutcomeClassLawful(c) {
			t.Fatalf("lawful class %q refused by closure", c)
		}
	}
	for _, c := range []string{"", "RO-0", "RO-6", "reproduced", "REPRODUCED"} {
		if replayOutcomeClassLawful(c) {
			t.Fatalf("class %q accepted outside the closed RO-1..RO-5 space of record", c)
		}
	}
}

func TestWSER7GuardNoReplayMutation(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-guard-mut")
	intakeOK(t, rt, acceptedDecision(c, "governance-e7-guard-mut"))
	e := soleExecution(t, rt)
	cands := append([]ReviewCandidate(nil), rt.Candidates().Entries()...)
	decs := append([]GovernanceDecision(nil), rt.Decisions().Entries()...)
	execs := append([]ExecutionRecord(nil), rt.Executions().Entries()...)
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	requestOK(t, rt, replayRequest(ReplayTargetExecution, e.ExecutionID))
	// The replay carriage itself must produce no failed or dead-lettered
	// runtime record — replay is side-effect controlled.
	for _, rec := range rt.Ledger().Entries() {
		if rec.SignalType == stimulus.SignalReplayRequested && rec.Disposition != DispositionDelivered {
			t.Fatalf("replay carriage produced %s disposition: %+v", rec.Disposition, rec)
		}
	}
	if got := rt.Candidates().Entries(); !reflect.DeepEqual(cands, got) {
		t.Fatalf("candidate estate mutated by replay (RI-1)")
	}
	if got := rt.Decisions().Entries(); !reflect.DeepEqual(decs, got) {
		t.Fatalf("decision ledger mutated by replay (RI-2)")
	}
	if got := rt.Executions().Entries(); !reflect.DeepEqual(execs, got) {
		t.Fatalf("execution estate mutated by replay (RI-1)")
	}
}

func TestWSER7GuardReplaySourceCarriage(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-guard-src")
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	var carriage *DispatchRecord
	for _, rec := range rt.Ledger().Entries() {
		if rec.SignalType == stimulus.SignalReplayRequested && rec.SignalID == "sig-e7-replay" {
			r := rec
			carriage = &r
		}
	}
	if carriage == nil || carriage.Source != stimulus.SourceReplay {
		t.Fatalf("replay dispatch carriage carries source %q, want Replay (ADDENDUM-05 §10)", carriageSource(carriage))
	}
	outcome := rt.Replays().Entries()[0]
	if outcome.Source != stimulus.SourceReplay {
		t.Fatalf("replay outcome of record carries source %q, want Replay", outcome.Source)
	}
}

func carriageSource(rec *DispatchRecord) string {
	if rec == nil {
		return "(no carriage)"
	}
	return rec.Source
}

func TestWSER7GuardRequestIdentity(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-guard-id")
	req := replayRequest(ReplayTargetCandidate, c.CandidateID)
	out := requestOK(t, rt, req)
	want := deriveReplayIdentity(req.TargetKind, req.TargetID, req.RequestedBy, stimulus.SignalReplayRequested, req.EventID, req.Subjects)
	if out.Outcome.ReplayID != want {
		t.Fatalf("replay identity %q does not reproduce from the request lineage (%q)", out.Outcome.ReplayID, want)
	}
	// A fabricated replay identity is refused at the ledger of record.
	record := lawfulReplayRecord("sig-e7-guard-id-forged", "cand-e7-guard-forged", func(r *ReplayOutcomeRecord) {
		r.ReplayID = "forged-replay-identity"
	})
	if err := rt.Replays().RecordReplay(context.Background(), record); err != nil {
		requireET1(t, err, RuleWSER7R1)
	} else {
		t.Fatalf("fabricated replay identity accepted (RAT-E7-F6)")
	}
}

func TestWSER7ReadinessGates(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-rd")
	intakeOK(t, rt, acceptedDecision(c, "governance-e7-rd"))
	e := soleExecution(t, rt)
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	requestOK(t, rt, replayRequest(ReplayTargetExecution, e.ExecutionID))
	rdy := ReadinessReplays(rt)
	if len(rdy.Gates) != 5 {
		t.Fatalf("readiness holds %d gates, want 5", len(rdy.Gates))
	}
	for _, g := range rdy.Gates {
		if g.Status != "READY" {
			t.Fatalf("gate %s (%s) NOT-READY on the lawful estate: %s", g.Gate, g.Name, g.Basis)
		}
	}
	if len(rdy.Defects()) != 0 {
		t.Fatalf("lawful estate carries blocking defects: %+v", rdy.Defects())
	}
	// Forged posture: a replay outcome whose chain digest does not reproduce
	// from the chain of record makes Gate D NOT-READY through executable
	// evidence — the readiness gates are derived, never asserted.
	var lawful *ReplayOutcomeRecord
	entries := rt.Replays().Entries()
	for i := range entries {
		if entries[i].TargetKind == ReplayTargetExecution {
			forged := entries[i]
			forged.RequestedBy = "replay-e7-forged"
			forged.ReplayID = deriveReplayIdentity(forged.TargetKind, forged.TargetID, forged.RequestedBy, forged.SignalType, forged.EventID, forged.Subjects)
			forged.ChainDigest = "fabricated"
			if err := rt.Replays().RecordReplay(context.Background(), forged); err != nil {
				t.Fatalf("forged posture record refused: %v", err)
			}
			lawful = &entries[i]
			break
		}
	}
	if lawful == nil {
		t.Fatalf("no execution-target outcome of record to forge")
	}
	rdy2 := ReadinessReplays(rt)
	for _, g := range rdy2.Gates {
		if g.Gate == "D" && g.Status != "NOT-READY" {
			t.Fatalf("gate D (%s) remained READY under a non-reproducing chain digest: %s", g.Name, g.Basis)
		}
		if g.Gate != "D" && g.Status != "READY" {
			t.Fatalf("gate %s (%s) was wrongly blocked by the chain-digest forgery: %s", g.Gate, g.Name, g.Basis)
		}
	}
	if !hasFinding(rdy2.Findings, RuleWSER7R1, "chain digest") {
		t.Fatalf("readiness carried no R1 chain-digest finding: %+v", rdy2.Findings)
	}
}

// ————— Integration tests (RAT-E7-I1..I7) —————

func TestRATE7I1RequestDispatchesReplaySignal(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-i1")
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	found := false
	for _, rec := range rt.Ledger().Entries() {
		if rec.Disposition == DispositionDelivered && rec.SignalType == stimulus.SignalReplayRequested &&
			rec.SignalID == "sig-e7-replay" && rec.EventID == "event-sig-e7-replay" {
			found = true
		}
	}
	if !found {
		t.Fatalf("replay request produced no ReplayRequested dispatch of record (I1)")
	}
}

func TestRATE7I2DispatchYieldsOutcome(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-i2")
	out := requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	entries := rt.Replays().Entries()
	if len(entries) != 1 || !reflect.DeepEqual(entries[0], out.Outcome) {
		t.Fatalf("dispatched replay did not yield exactly its outcome of record: %+v", entries)
	}
}

func TestRATE7I3OutcomeCarriesLifecycle(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-i3")
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	r := rt.Replays().Entries()[0]
	if r.Stage != ReplayStageCompleted || r.Retention != family.RetentionHistorical || !r.At.Equal(evidenceTime) {
		t.Fatalf("replay outcome lifecycle of record wrong: %+v", r)
	}
}

func TestRATE7I4ReplayAudits(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-i4")
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	report := AuditReplays(rt)
	if len(report.Findings) != 0 || report.Replays != 1 {
		t.Fatalf("replay audit of record wrong: %d findings over %d outcomes", len(report.Findings), report.Replays)
	}
}

func TestRATE7I5ReplayRetention(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-i5")
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	for _, rec := range rt.Ledger().Entries() {
		if rec.SignalType == stimulus.SignalReplayRequested && rec.Disposition == DispositionDelivered &&
			rec.Retention != family.RetentionTransient {
			t.Fatalf("replay carriage retention %v, want %v (F-8 Operational → RET-1)", rec.Retention, family.RetentionTransient)
		}
	}
	outcome := rt.Replays().Entries()[0]
	if outcome.Retention != family.RetentionHistorical {
		t.Fatalf("replay outcome retention %v, want %v (RL-2)", outcome.Retention, family.RetentionHistorical)
	}
}

func TestRATE7I6ReplayGovernanceBoundary(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-i6")
	intakeOK(t, rt, acceptedDecision(c, "governance-e7-i6"))
	decs := append([]GovernanceDecision(nil), rt.Decisions().Entries()...)
	requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	if got := rt.Decisions().Entries(); !reflect.DeepEqual(decs, got) {
		t.Fatalf("replay created or altered a governance decision of record:\n%+v\n%+v", decs, got)
	}
}

func TestRATE7I7FullReplayBehaviourChain(t *testing.T) {
	rt := replayRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e7-i7")
	intakeOK(t, rt, acceptedDecision(c, "governance-e7-i7"))
	e := soleExecution(t, rt)
	candReplay := requestOK(t, rt, replayRequest(ReplayTargetCandidate, c.CandidateID))
	execReplay := requestOK(t, rt, replayRequest(ReplayTargetExecution, e.ExecutionID))
	if candReplay.Outcome.OutcomeClass != ReplayOutcomeReproduced {
		t.Fatalf("candidate replay of the full chain assigned %q: %s", candReplay.Outcome.OutcomeClass, candReplay.Outcome.Detail)
	}
	if execReplay.Outcome.OutcomeClass != ReplayOutcomeReproduced || execReplay.Outcome.ChainDigest == "" {
		t.Fatalf("execution replay of the full chain assigned %q without a chain digest: %s", execReplay.Outcome.OutcomeClass, execReplay.Outcome.Detail)
	}
	rdy := ReadinessReplays(rt)
	for _, g := range rdy.Gates {
		if g.Status != "READY" {
			t.Fatalf("gate %s (%s) NOT-READY over the full replay behaviour chain: %s", g.Gate, g.Name, g.Basis)
		}
	}
}
