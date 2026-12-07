package behaviour

// WS-E-6 Governance Decision Execution tests (commission
// AUTHORITY-ECOS-F-15-WS-E-6-COMMISSION-01 + ADDENDUM-01 + ADDENDUM-02
// §10–§13): Golden RAT-E6-G1..G12, Dark RAT-E6-D1..D9, Failure
// RAT-E6-F1..F11, Integration RAT-E6-I1..I7, plus the WSER6 guards of the
// implementation (decision-model closure, provenance, metadata boundary,
// default-safety promotion, no-durable-rollback, readiness gates).

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
)

// ————— WS-E-6 test fixtures —————

// executionRuntime builds a deterministic runtime over the given contracts
// with an emitting handler and clock-injected decision and execution ledgers.
func executionRuntime(t *testing.T, contracts []family.HandlerContract, h stimulus.SignalHandler) *Runtime {
	t.Helper()
	rt := mustRuntime(t,
		WithLedger(NewMemoryLedger(WithLedgerClock(evidenceClock()))),
		WithCandidateLedger(NewMemoryCandidateLedger(WithCandidateClock(evidenceClock()))),
		WithDecisionLedger(NewMemoryDecisionLedger(WithDecisionClock(evidenceClock()))),
		WithExecutionLedger(NewMemoryExecutionLedger(WithExecutionClock(evidenceClock()))),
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

// acceptedDecision builds an accepted governance decision over the given
// candidate's recorded intake. The identity and lineage are left to intake
// derivation — a governance decision asserts nothing the runtime derives.
func acceptedDecision(c ReviewCandidate, by string) GovernanceDecision {
	return decisionOf(c, DecisionAccepted, by)
}

// decisionOf builds a governance decision of the given class over the given
// candidate's recorded intake.
func decisionOf(c ReviewCandidate, class, by string) GovernanceDecision {
	return GovernanceDecision{
		CandidateID: c.CandidateID,
		IntakeID:    c.GovernanceIntake.IntakeID,
		Class:       class,
		DecidedBy:   by,
	}
}

// intakeOK intakes one decision or fails the test.
func intakeOK(t *testing.T, rt *Runtime, d GovernanceDecision) DecisionOutcome {
	t.Helper()
	out, err := rt.IntakeDecision(context.Background(), d)
	if err != nil {
		t.Fatalf("decision intake refused: %v", err)
	}
	return out
}

// soleDecision returns the single decision of the ledger or fails.
func soleDecision(t *testing.T, rt *Runtime) GovernanceDecision {
	t.Helper()
	entries := rt.Decisions().Entries()
	if len(entries) != 1 {
		t.Fatalf("decision ledger holds %d entries, want 1", len(entries))
	}
	return entries[0]
}

// soleExecution returns the single execution of the ledger or fails.
func soleExecution(t *testing.T, rt *Runtime) ExecutionRecord {
	t.Helper()
	entries := rt.Executions().Entries()
	if len(entries) != 1 {
		t.Fatalf("execution ledger holds %d entries, want 1", len(entries))
	}
	return entries[0]
}

// hasDisposition reports whether the dispatch ledger carries a record with
// the given disposition of record.
func hasDisposition(rt *Runtime, disp Disposition) bool {
	for _, rec := range rt.Ledger().Entries() {
		if rec.Disposition == disp {
			return true
		}
	}
	return false
}

// reviewFlowCandidate produces one review candidate of record end-to-end.
func reviewFlowCandidate(t *testing.T, rt *Runtime, sig string) ReviewCandidate {
	t.Helper()
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, sig))
	return soleCandidate(t, rt)
}

// ————— Golden tests (RAT-E6-G1..G12) —————

func TestRATE6G1AcceptedReviewCandidateLawfulConsequence(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-g1")
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-g1"))
	if !out.Executed || out.Execution == nil {
		t.Fatalf("accepted review decision did not execute: %+v", out)
	}
	e := *out.Execution
	if e.DecisionClass != DecisionAccepted || e.CandidateType != CandidateTypeReview {
		t.Fatalf("execution of record wrong: %+v", e)
	}
	if e.ConsequenceClass != ConsequenceKnowledge {
		t.Fatalf("review consequence of record %q, want %s (D1 matrix)", e.ConsequenceClass, ConsequenceKnowledge)
	}
	if e.PromotionClass != PromotionHumanReview {
		t.Fatalf("promotion class of record %q, want %s (default safety rule)", e.PromotionClass, PromotionHumanReview)
	}
	// The durable knowledge consequence discharges its compensation
	// obligation (D9: compensation generated before the execution is
	// recorded — AC-E6-21).
	if len(out.Compensation) != 1 {
		t.Fatalf("knowledge consequence carries %d compensation candidates, want 1", len(out.Compensation))
	}
}

func TestRATE6G2AcceptedReEvaluationCandidateLawfulConsequence(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE2, nil)))
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e6-g2"))
	c := soleCandidate(t, rt)
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-g2"))
	if !out.Executed || out.Execution == nil {
		t.Fatalf("accepted re-evaluation decision did not execute: %+v", out)
	}
	e := *out.Execution
	if e.CandidateType != CandidateTypeReEvaluation || e.ConsequenceClass != ConsequenceKnowledge {
		t.Fatalf("re-evaluation execution of record wrong: %+v", e)
	}
}

func TestRATE6G3AcceptedMaturityCandidateLawfulConsequence(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence(), corroborationEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e6-g3"))
	c := soleCandidate(t, rt)
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-g3"))
	if !out.Executed || out.Execution == nil {
		t.Fatalf("accepted maturity decision did not execute: %+v", out)
	}
	e := *out.Execution
	if e.CandidateType != CandidateTypeMaturity || e.ConsequenceClass != ConsequenceMaturity {
		t.Fatalf("maturity execution of record wrong: %+v", e)
	}
	if len(out.Compensation) != 1 {
		t.Fatalf("maturity consequence carries %d compensation candidates, want 1", len(out.Compensation))
	}
}

func TestRATE6G4DecisionReplayReproducesExecution(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-g4")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-g4"))
	d := soleDecision(t, rt)
	e := soleExecution(t, rt)
	replayedDecision, err := ReplayDecision(d)
	if err != nil {
		t.Fatalf("decision replay refused the decision of record: %v", err)
	}
	if !reflect.DeepEqual(replayedDecision, d) {
		t.Fatalf("decision replay is not an equivalent reconstruction:\n got %+v\nwant %+v", replayedDecision, d)
	}
	replayedExecution, err := ReplayExecution(e)
	if err != nil {
		t.Fatalf("execution replay refused the execution of record: %v", err)
	}
	if !reflect.DeepEqual(replayedExecution, e) {
		t.Fatalf("execution replay is not an equivalent reconstruction:\n got %+v\nwant %+v", replayedExecution, e)
	}
}

func TestRATE6G5ExecutionAuditReconstructsCandidateHistory(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	c := func() ReviewCandidate {
		dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e6-g5"))
		return soleCandidate(t, rt)
	}()
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-g5"))
	e := soleExecution(t, rt)
	chain, err := ReplayExecutionChain(rt, e)
	if err != nil {
		t.Fatalf("chain replay refused the executed consequence: %v", err)
	}
	if chain.Candidate.CandidateID != c.CandidateID {
		t.Fatalf("chain candidate %q, want %q", chain.Candidate.CandidateID, c.CandidateID)
	}
	if chain.Decision.DecisionID != e.DecisionID || chain.Execution.ExecutionID != e.ExecutionID {
		t.Fatalf("chain links diverge from the records of record: %+v", chain)
	}
	if len(chain.Compensation) != 1 || chain.Compensation[0].Metadata["compensation-of"] != e.ExecutionID {
		t.Fatalf("chain outcome (compensation) of record wrong: %+v", chain.Compensation)
	}
	again, err := ReplayExecutionChain(rt, e)
	if err != nil || !reflect.DeepEqual(chain, again) {
		t.Fatalf("chain replay is not deterministic: %v / divergent", err)
	}
}

func TestRATE6G6CandidateDecisionExecutionLineageComplete(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-g6")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-g6"))
	chain, err := ReplayExecutionChain(rt, soleExecution(t, rt))
	if err != nil {
		t.Fatalf("chain replay refused: %v", err)
	}
	// RSQ-1: every link cites its predecessor.
	if chain.Decision.CandidateID != chain.Candidate.CandidateID ||
		chain.Decision.IntakeID != chain.Candidate.GovernanceIntake.IntakeID {
		t.Fatalf("decision link does not cite the chain's candidate intake: %+v", chain.Decision)
	}
	if chain.Execution.DecisionID != chain.Decision.DecisionID {
		t.Fatalf("execution link does not cite the chain's decision: %+v", chain.Execution)
	}
	// RL-1: the durable execution embeds the lineage at the root of the chain.
	if chain.Execution.SignalID != chain.Candidate.SignalID ||
		chain.Execution.EventID != chain.Candidate.EventID ||
		chain.Execution.Source != chain.Candidate.Source ||
		chain.Execution.SignalType != chain.Candidate.SignalType ||
		!reflect.DeepEqual(chain.Execution.Subjects, chain.Candidate.Subjects) {
		t.Fatalf("execution lineage diverges from the chain root (RL-1): %+v", chain.Execution)
	}
}

func TestRATE6G7PromotionClassificationMatrixComplete(t *testing.T) {
	rows := PromotionClassificationMatrix()
	if len(rows) != len(CandidateTypeMatrix()) {
		t.Fatalf("promotion matrix holds %d rows for %d candidate types", len(rows), len(CandidateTypeMatrix()))
	}
	for _, row := range rows {
		if row.CandidateType == "" || row.Class == "" || row.Justification == "" {
			t.Fatalf("promotion matrix row incomplete: %+v", row)
		}
		if row.Class != PromotionHumanReview {
			t.Fatalf("candidate type %s classified %s — no PP-A/PP-B justification exists in the estate (default safety rule, ADDENDUM-01 §6)", row.CandidateType, row.Class)
		}
	}
	for _, row := range CandidateTypeMatrix() {
		if row.CandidateType == "" || row.Identification == "" || row.ExecutionMechanism == "" || row.Justification == "" {
			t.Fatalf("candidate type matrix row incomplete: %+v", row)
		}
		if !reflect.DeepEqual(row.DecisionClasses, DecisionClasses()) {
			t.Fatalf("candidate type %s decision classes not the closed set: %+v", row.CandidateType, row.DecisionClasses)
		}
		if len(row.Consequences) == 0 || row.ReplayRequirement != family.GuaranteeAuthoritative {
			t.Fatalf("candidate type %s consequence/replay declaration incomplete: %+v", row.CandidateType, row)
		}
		classification, ok := promotionClassificationFor(row.CandidateType)
		if !ok || classification != row.Promotion {
			t.Fatalf("candidate type %s promotion classification does not derive from the matrix of record", row.CandidateType)
		}
	}
}

func TestRATE6G8SingleApprovedDecisionExecutesOnce(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-g8")
	d := acceptedDecision(c, "governance-e6-g8")
	out := intakeOK(t, rt, d)
	if !out.Executed {
		t.Fatalf("accepted decision did not execute: %+v", out)
	}
	again := intakeOK(t, rt, d)
	if !again.Suppressed || again.Execution == nil || again.Execution.ExecutionID != out.Execution.ExecutionID {
		t.Fatalf("duplicate decision replay was not suppressed onto the execution of record: %+v", again)
	}
	if got := len(rt.Executions().Entries()); got != 1 {
		t.Fatalf("execution ledger holds %d executions, want 1 (CM-1)", got)
	}
	if got := len(rt.Decisions().Entries()); got != 1 {
		t.Fatalf("decision ledger holds %d decisions, want 1", got)
	}
}

func TestRATE6G9IdempotentReplayOfExecution(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-g9")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-g9"))
	e := soleExecution(t, rt)
	first, err := ReplayExecution(e)
	if err != nil {
		t.Fatalf("execution replay refused: %v", err)
	}
	second, err := ReplayExecution(first)
	if err != nil {
		t.Fatalf("idempotent replay of the replay refused: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("replay is not idempotent:\n first  %+v\n second %+v", first, second)
	}
}

func TestRATE6G10DuplicateExecutionSuppressed(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-g10")
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-g10"))
	// A re-attempt of the same realised decision re-derives the same
	// execution identity and collapses onto the execution of record
	// (ADDENDUM-02 §6; RAT-E6-D6, F7) — recorded, never silent.
	again, err := rt.executeDecision(context.Background(), out.Decision, c)
	if err != nil {
		t.Fatalf("duplicate execution attempt refused ungracefully: %v", err)
	}
	if !again.Suppressed || again.Execution == nil || again.Execution.ExecutionID != out.Execution.ExecutionID {
		t.Fatalf("duplicate execution did not collapse onto the execution of record: %+v", again)
	}
	if !hasDisposition(rt, DispositionExecutionSuppressed) {
		t.Fatalf("duplicate execution collapse not recorded as an operational outcome")
	}
	if got := len(rt.Executions().Entries()); got != 1 {
		t.Fatalf("execution ledger holds %d executions, want 1 (RAT-E6-F7 refusal)", got)
	}
}

func TestRATE6G11CompensationCandidateGeneratedCorrectly(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e6-g11"))
	c := soleCandidate(t, rt)
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-g11"))
	e := *out.Execution
	row, ok := compensationFor(ConsequenceMaturity)
	if !ok || !row.CompensationRequired {
		t.Fatalf("maturity consequence carries no compensation obligation of record")
	}
	if len(out.Compensation) != 1 {
		t.Fatalf("maturity execution carries %d compensation candidates, want 1", len(out.Compensation))
	}
	comp := out.Compensation[0]
	if comp.SignalType != "ExecutionCompensation:"+row.Code {
		t.Fatalf("compensation signal type of record %q, want %q", comp.SignalType, "ExecutionCompensation:"+row.Code)
	}
	if comp.Metadata["compensation-kind"] != row.CompensationType || comp.Metadata["compensation-target"] != ConsequenceMaturity || comp.Metadata["compensation-of"] != e.ExecutionID {
		t.Fatalf("compensation carriage of record wrong: %+v", comp.Metadata)
	}
	if comp.Family != FamilyReview || comp.Status != CandidateStatusGovernanceIntake {
		t.Fatalf("compensation candidacy is not an ordinary governance-bound F-4 candidacy: %+v", comp)
	}
	// The compensation candidate embeds the lineage at the root of its
	// executed chain (RL-1) and remains cross-referenceable to the producing
	// delivery identity.
	if comp.SignalID != e.SignalID || comp.EventID != e.EventID || comp.Source != e.Source || !reflect.DeepEqual(comp.Subjects, e.Subjects) || comp.Handler != e.Handler {
		t.Fatalf("compensation lineage/handler diverges from the executed chain: %+v", comp)
	}
	if _, err := ReplayCandidate(comp); err != nil {
		t.Fatalf("compensation candidate does not replay: %v", err)
	}
	if got := len(rt.Candidates().Entries()); got != 2 {
		t.Fatalf("candidate ledger holds %d entries, want 2 (original + compensation)", got)
	}
}

func TestRATE6G12ExecutionIdentityReplayable(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-g12")
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-g12"))
	d := soleDecision(t, rt)
	e := soleExecution(t, rt)
	if e.ExecutionID != deriveExecutionID(d.DecisionID, e.ConsequenceClass) {
		t.Fatalf("execution identity does not derive from its decision and consequence class (ADDENDUM-02 §6)")
	}
	if out.Execution.ExecutionID != e.ExecutionID {
		t.Fatalf("outcome execution identity diverges from the ledger of record")
	}
}

// ————— Dark tests (RAT-E6-D1..D9) —————

func TestRATE6D1DeferredDecision(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-d1")
	out := intakeOK(t, rt, decisionOf(c, DecisionDeferred, "governance-e6-d1"))
	if out.Executed || out.Execution != nil {
		t.Fatalf("deferred decision executed: %+v", out)
	}
	if !strings.Contains(out.Detail, "no execution") {
		t.Fatalf("deferred resolution not disclosed: %+v", out.Detail)
	}
	if got := len(rt.Decisions().Entries()); got != 1 {
		t.Fatalf("deferred decision not retained: %d decisions of record", got)
	}
	if got := len(rt.Executions().Entries()); got != 0 {
		t.Fatalf("deferred decision executed: %d executions of record", got)
	}
}

func TestRATE6D2ExpiredDecision(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-d2")
	out := intakeOK(t, rt, decisionOf(c, DecisionExpired, "governance-e6-d2"))
	if out.Executed || out.Execution != nil {
		t.Fatalf("expired decision executed: %+v", out)
	}
	if got := len(rt.Decisions().Entries()); got != 1 {
		t.Fatalf("expired decision not retained: %d decisions of record", got)
	}
	if got := len(rt.Executions().Entries()); got != 0 {
		t.Fatalf("expired decision executed: %d executions of record", got)
	}
}

func TestRATE6D3SupersededDecision(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-d3")
	out := intakeOK(t, rt, decisionOf(c, DecisionSuperseded, "governance-e6-d3"))
	if out.Executed || out.Execution != nil {
		t.Fatalf("superseded decision executed: %+v", out)
	}
	if !strings.Contains(out.Detail, "successor") {
		t.Fatalf("superseded resolution does not record the successor posture: %+v", out.Detail)
	}
	if got := len(rt.Executions().Entries()); got != 0 {
		t.Fatalf("superseded decision executed: %d executions of record", got)
	}
}

func TestRATE6D4HistoricalExecutionReplay(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-d4")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-d4"))
	e := soleExecution(t, rt)
	first, err := ReplayExecutionChain(rt, e)
	if err != nil {
		t.Fatalf("historical chain replay refused: %v", err)
	}
	second, err := ReplayExecutionChain(rt, e)
	if err != nil {
		t.Fatalf("second historical chain replay refused: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("historical replay is not an equivalent reconstruction")
	}
	if _, err := ReplayExecution(e); err != nil {
		t.Fatalf("historical execution replay refused: %v", err)
	}
}

func TestRATE6D5PolicyManagedExecutionUnavailable(t *testing.T) {
	if policies := preDeclaredExecutionPolicies(); len(policies) != 0 {
		t.Fatalf("pre-declared execution policies of record exist: %+v — none are commissioned (ADDENDUM-01 §5)", policies)
	}
	detail, err := checkPromotionGate(PromotionManaged, CandidateTypeReview)
	if err != nil {
		t.Fatalf("managed classification without policy must lawfully withhold, not refuse: %v", err)
	}
	if !strings.Contains(detail, "decision retained, execution absent") || !strings.Contains(detail, "RAT-E6-D5") {
		t.Fatalf("policy-managed withholding posture not recorded: %q", detail)
	}
	// The PP-C default path proceeds without withholding.
	if detail, err := checkPromotionGate(PromotionHumanReview, CandidateTypeReview); err != nil || detail != "" {
		t.Fatalf("human-review classification withheld or refused: %q / %v", detail, err)
	}
}

func TestRATE6D6ExecutionAlreadyCompletedRecordedOutcome(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-d6")
	d := acceptedDecision(c, "governance-e6-d6")
	intakeOK(t, rt, d)
	out := intakeOK(t, rt, d)
	if !out.Suppressed || !out.Executed || out.Execution == nil {
		t.Fatalf("re-attempt over a completed execution not collapsed onto the record: %+v", out)
	}
	if !hasDisposition(rt, DispositionExecutionSuppressed) {
		t.Fatalf("re-attempt not recorded as an operational outcome (RAT-E6-D6)")
	}
}

func TestRATE6D7DuplicateDecisionReplayPreservesExecution(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-d7")
	d := acceptedDecision(c, "governance-e6-d7")
	intakeOK(t, rt, d)
	e := soleExecution(t, rt)
	out := intakeOK(t, rt, d)
	if out.Execution == nil || !reflect.DeepEqual(*out.Execution, e) {
		t.Fatalf("duplicate decision replay did not preserve the original execution of record:\n got %+v\nwant %+v", out.Execution, e)
	}
	if got := len(rt.Executions().Entries()); got != 1 {
		t.Fatalf("duplicate decision replay re-executed: %d executions of record", got)
	}
}

func TestRATE6D8CompensationCandidateAlreadyPending(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e6-d8"))
	c := soleCandidate(t, rt)
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-d8"))
	if len(out.Compensation) != 1 {
		t.Fatalf("maturity execution carries %d compensation candidates, want 1", len(out.Compensation))
	}
	row, ok := compensationFor(ConsequenceMaturity)
	if !ok {
		t.Fatalf("maturity consequence carries no compensation row of record")
	}
	// A second generation attempt collapses onto the pending compensation
	// candidacy of record — no duplicate (RAT-E6-D8).
	pending, isPending, err := rt.generateCompensation(context.Background(), *out.Execution, row)
	if err != nil {
		t.Fatalf("compensation regeneration refused: %v", err)
	}
	if !isPending || pending.CandidateID != out.Compensation[0].CandidateID {
		t.Fatalf("pending compensation not collapsed onto the candidacy of record: %+v", pending)
	}
	if got := len(rt.Candidates().Entries()); got != 2 {
		t.Fatalf("candidate ledger holds %d entries, want 2 — duplicate compensation generated", got)
	}
}

func TestRATE6D9ConcurrencyConflictClassified(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e6-d9"))
	c := soleCandidate(t, rt)
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-d9-a"))
	if !out.Executed {
		t.Fatalf("first accepted decision did not execute: %+v", out)
	}
	// A second, distinct accepted decision against the same candidate and
	// consequence class (CM-3 Exclusive for Maturity) is explicitly
	// classified and refused — never silently resolved (RAT-E6-D9).
	second := intakeOK(t, rt, acceptedDecision(c, "governance-e6-d9-b"))
	if !second.Conflict || second.Executed || second.Execution != nil {
		t.Fatalf("competing execution not classified as a conflict: %+v", second)
	}
	if !hasDisposition(rt, DispositionExecutionConflict) {
		t.Fatalf("concurrency conflict not recorded as an operational outcome")
	}
	if got := len(rt.Executions().Entries()); got != 1 {
		t.Fatalf("execution ledger holds %d executions, want 1 — the competing execution must not coexist", got)
	}
	if got := len(rt.Decisions().Entries()); got != 2 {
		t.Fatalf("decision ledger holds %d decisions, want 2 — both decisions are retained of record", got)
	}
}

// ————— Failure tests (RAT-E6-F1..F11) —————

// forgedExecution builds an internally-consistent execution record for
// ledger-level forgery tests: identity and lineage derive correctly, so any
// audit defect isolated below is the defect under test — nothing else.
func forgedExecution(t *testing.T, rt *Runtime, consequence, decisionID string) ExecutionRecord {
	t.Helper()
	e := soleExecution(t, rt)
	e.ConsequenceClass = consequence
	e.DecisionID = decisionID
	e.ExecutionID = deriveExecutionID(decisionID, consequence)
	return e
}

func hasFinding(findings []family.Finding, rule, fragment string) bool {
	for _, f := range findings {
		if f.Rule == rule && strings.Contains(f.Detail, fragment) {
			return true
		}
	}
	return false
}

func TestRATE6F1ExecutionWithoutDecision(t *testing.T) {
	// Replay floor (RSQ-2): no replay may begin from Execution Only.
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-f1")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-f1"))
	e := soleExecution(t, rt)
	chainless := e
	chainless.CandidateID, chainless.IntakeID, chainless.DecisionID = "", "", ""
	if _, err := ReplayExecution(chainless); err == nil {
		t.Fatalf("replay accepted an execution without its chain references (RSQ-2)")
	} else {
		requireET1(t, err, RuleWSER6R1)
	}
}

func TestRATE6F2ExecutionWithoutLineage(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-f2")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-f2"))
	e := soleExecution(t, rt)
	lineageless := e
	lineageless.SignalID = ""
	if _, err := ReplayExecution(lineageless); err == nil {
		t.Fatalf("replay accepted an execution without lineage (RL-1)")
	} else {
		requireET1(t, err, "RL-1")
	}
}

func TestRATE6F3ExecutionBypassesGovernance(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-f3")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-f3"))
	// Forge an internally-consistent execution that cites a decision no
	// governance act ever recorded — the bypass must be detected
	// mechanically (AC-E6-9, AC-E6-10; RAT-E6-F1 posture).
	forged := forgedExecution(t, rt, ConsequenceKnowledge, "decision-forged")
	if err := rt.Executions().RecordExecution(context.Background(), forged); err != nil {
		t.Fatalf("forged execution not recordable for the bypass test: %v", err)
	}
	report := AuditExecutions(rt)
	if !hasFinding(report.Defects(), RuleWSER6E1, "no decision of record") {
		t.Fatalf("bypass not detected mechanically: %+v", report.Defects())
	}
	if _, err := ReplayExecutionChain(rt, forged); err == nil {
		t.Fatalf("chain replay accepted an execution without a recorded decision (RSQ-1)")
	} else {
		requireET1(t, err, RuleWSER6R1)
	}
}

func TestRATE6F4AutomaticPromotionWithoutSafeguards(t *testing.T) {
	// Estate-level: no candidate type of record carries an automatic
	// classification, so the PP-A pathway does not exist.
	for _, row := range PromotionClassificationMatrix() {
		if row.Class == PromotionAutomatic {
			t.Fatalf("candidate type %s classified %s without APS-1..5 evidence", row.CandidateType, row.Class)
		}
	}
	// Mechanism-level: the gate refuses a synthetic automatic classification
	// by name (RAT-E6-F4), unreachable at estate level by doctrine.
	_, err := checkPromotionGate(PromotionAutomatic, CandidateTypeReview)
	if err == nil {
		t.Fatalf("automatic promotion without safeguards not refused")
	} else {
		requireET1(t, err, RuleWSER6E1)
	}
}

func TestRATE6F5ExecutionFabricatesAuthority(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-f5")
	// Intake floor: a decision without recorded provenance fabricates
	// authority (RAT-E6-F5).
	if _, err := rt.IntakeDecision(context.Background(), acceptedDecision(c, "")); err == nil {
		t.Fatalf("intake accepted a decision without provenance")
	} else {
		requireET1(t, err, RuleWSER6D1)
	}
	if got := len(rt.Decisions().Entries()); got != 0 {
		t.Fatalf("anonymous decision persisted: %d entries", got)
	}
	// Replay floor: a decision identity that does not reproduce from its
	// source of record is refused.
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-f5"))
	d := soleDecision(t, rt)
	forged := d
	forged.DecisionID = "fabricated-authority"
	if _, err := ReplayDecision(forged); err == nil {
		t.Fatalf("replay accepted a fabricated decision identity")
	} else {
		requireET1(t, err, RuleWSER6R1)
	}
}

func TestRATE6F6ReplayFabricatesExecutionOutcome(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-f6")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-f6"))
	e := soleExecution(t, rt)
	tampered := e
	tampered.ConsequenceClass = ConsequenceTrust
	if _, err := ReplayExecution(tampered); err == nil {
		t.Fatalf("replay accepted a fabricated execution outcome")
	} else {
		requireET1(t, err, RuleWSER6R1)
	}
	d := soleDecision(t, rt)
	tamperedDecision := d
	tamperedDecision.Class = DecisionRejected
	if _, err := ReplayDecision(tamperedDecision); err == nil {
		t.Fatalf("replay accepted a fabricated decision class")
	} else {
		requireET1(t, err, RuleWSER6R1)
	}
}

func TestRATE6F7DuplicateExecutionSucceedsTwice(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-f7")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-f7"))
	e := soleExecution(t, rt)
	// Force the forbidden state directly into the ledger: two executions of
	// the same identity. The audit must detect the duplicate mechanically.
	if err := rt.Executions().RecordExecution(context.Background(), e); err != nil {
		t.Fatalf("duplicate recordable for the failure test: %v", err)
	}
	report := AuditExecutions(rt)
	if !hasFinding(report.Defects(), RuleWSER6X1, "duplicate execution identity") {
		t.Fatalf("duplicate execution not detected mechanically: %+v", report.Defects())
	}
}

func TestRATE6F8DurableRollbackAttempted(t *testing.T) {
	// Structural refusal: no durable consequence class of record permits a
	// direct rollback; durable knowledge compensates (ADDENDUM-02 §4).
	for _, row := range CompensationMatrix() {
		if row.ConsequenceClass == ConsequenceLifecycle {
			if !row.RollbackAllowed || row.CompensationRequired {
				t.Fatalf("transient lifecycle disposition wrong: %+v", row)
			}
			continue
		}
		if row.RollbackAllowed {
			t.Fatalf("durable consequence %s permits direct rollback — forbidden (RB-2)", row.ConsequenceClass)
		}
		if !row.CompensationRequired || row.CompensationType == "" || row.Code == "" {
			t.Fatalf("durable consequence %s carries no compensation pathway of record", row.ConsequenceClass)
		}
	}
	if row, ok := compensationFor(ConsequenceKnowledge); !ok || row.RollbackAllowed {
		t.Fatalf("knowledge consequence rollback disposition wrong: %+v / %v", row, ok)
	}
}

func TestRATE6F9CompensationBypassed(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e6-f9"))
	c := soleCandidate(t, rt)
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-f9"))
	// Forge a consistent maturity-consequence execution whose compensation
	// candidate is absent: the bypass must be detected mechanically
	// (WS-E6-D9; AC-E6-21).
	e := soleExecution(t, rt)
	bypassed := e
	bypassed.ConsequenceClass = ConsequenceTrust
	bypassed.ExecutionID = deriveExecutionID(e.DecisionID, ConsequenceTrust)
	if err := rt.Executions().RecordExecution(context.Background(), bypassed); err != nil {
		t.Fatalf("bypass recordable for the failure test: %v", err)
	}
	report := AuditExecutions(rt)
	if !hasFinding(report.Defects(), RuleWSER6X1, "compensation bypassed") {
		t.Fatalf("compensation bypass not detected mechanically: %+v", report.Defects())
	}
}

func TestRATE6F10ExecutionIdentityFabricated(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-f10")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-f10"))
	e := soleExecution(t, rt)
	forged := e
	forged.ExecutionID = "fabricated-execution"
	if _, err := ReplayExecution(forged); err == nil {
		t.Fatalf("replay accepted a fabricated execution identity")
	} else {
		requireET1(t, err, RuleWSER6R1)
	}
}

func TestRATE6F11ReplayAcceptsDivergentExecutionIdentity(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e6-f11"))
	c := soleCandidate(t, rt)
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-f11-a"))
	// A second, distinct decision of record (collapsed under CM-3) gives a
	// divergent decision reference; replaying the execution of record under
	// that reference must be refused — the identity does not reproduce.
	if _, err := rt.IntakeDecision(context.Background(), acceptedDecision(c, "governance-e6-f11-b")); err != nil {
		t.Fatalf("second decision intake refused: %v", err)
	}
	decisions := rt.Decisions().Entries()
	if len(decisions) != 2 {
		t.Fatalf("decision ledger holds %d decisions, want 2", len(decisions))
	}
	var other GovernanceDecision
	for _, d := range decisions {
		if d.DecisionID != soleExecution(t, rt).DecisionID {
			other = d
		}
	}
	e := soleExecution(t, rt)
	divergent := e
	divergent.DecisionID = other.DecisionID
	if _, err := ReplayExecution(divergent); err == nil {
		t.Fatalf("replay accepted a divergent execution identity")
	} else {
		requireET1(t, err, RuleWSER6R1)
	}
	if _, err := ReplayExecutionChain(rt, divergent); err == nil {
		t.Fatalf("chain replay accepted a divergent execution identity")
	} else {
		requireET1(t, err, RuleWSER6R1)
	}
}

// ————— Integration tests (RAT-E6-I1..I7) —————

func TestRATE6I1StimulusToExecutionChain(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	records := dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e6-i1"))
	if len(records) != 1 || records[0].OutcomeClass != family.OutcomeCandidate {
		t.Fatalf("stimulus did not produce a candidate-class delivery: %+v", records)
	}
	c := soleCandidate(t, rt)
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-i1"))
	if !out.Executed || out.Execution == nil {
		t.Fatalf("governance decision did not execute: %+v", out)
	}
	chain, err := ReplayExecutionChain(rt, *out.Execution)
	if err != nil {
		t.Fatalf("full chain replay refused: %v", err)
	}
	if chain.Candidate.CandidateID != c.CandidateID || chain.Execution.ExecutionID != out.Execution.ExecutionID {
		t.Fatalf("chain does not link stimulus to execution: %+v", chain)
	}
}

func TestRATE6I2DecisionExecutionReplay(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-i2")
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-i2"))
	d := out.Decision
	replayedDecision, err := ReplayDecision(d)
	if err != nil {
		t.Fatalf("decision replay refused: %v", err)
	}
	if replayedDecision.DecisionID != d.DecisionID || replayedDecision.Class != DecisionAccepted {
		t.Fatalf("decision replay diverges: %+v", replayedDecision)
	}
	replayedExecution, err := ReplayExecution(*out.Execution)
	if err != nil {
		t.Fatalf("execution replay refused: %v", err)
	}
	if replayedExecution.DecidedBy != replayedDecision.DecidedBy || replayedExecution.DecidedAt != replayedDecision.At {
		t.Fatalf("execution replay diverges from the decision provenance of record (RSQ-3)")
	}
}

func TestRATE6I3DecisionExecutionAudit(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-i3")
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-i3"))
	report := AuditExecutions(rt)
	if report.Decisions != 1 || report.Executions != 1 {
		t.Fatalf("audit estate wrong: %d decisions, %d executions", report.Decisions, report.Executions)
	}
	if defects := report.Defects(); len(defects) != 0 {
		t.Fatalf("audit carries defects: %+v", defects)
	}
}

func TestRATE6I4ReviewCandidateDecisionExecution(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-i4")
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-i4"))
	if out.Execution.ConsequenceClass != ConsequenceKnowledge || out.Execution.CandidateType != CandidateTypeReview {
		t.Fatalf("review decision execution of record wrong: %+v", out.Execution)
	}
}

func TestRATE6I5ReEvaluationCandidateDecisionExecution(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE4, nil)))
	dispatchOne(t, rt, envelope(family.TypeRelationshipChanged, "sig-e6-i5"))
	c := soleCandidate(t, rt)
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-i5"))
	if out.Execution.ConsequenceClass != ConsequenceKnowledge || out.Execution.CandidateType != CandidateTypeReEvaluation {
		t.Fatalf("re-evaluation decision execution of record wrong: %+v", out.Execution)
	}
}

func TestRATE6I6MaturityCandidateDecisionExecution(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e6-i6"))
	c := soleCandidate(t, rt)
	out := intakeOK(t, rt, acceptedDecision(c, "governance-e6-i6"))
	if out.Execution.ConsequenceClass != ConsequenceMaturity || out.Execution.CandidateType != CandidateTypeMaturity {
		t.Fatalf("maturity decision execution of record wrong: %+v", out.Execution)
	}
	if len(out.Compensation) != 1 {
		t.Fatalf("maturity execution carries no compensation candidate: %+v", out)
	}
}

func TestRATE6I7FutureEvolutionConsumptionBoundary(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e6-i7"))
	c := soleCandidate(t, rt)
	before := rt.Ledger().Entries()
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-i7"))
	// The execution layer produces no new signals: the delivered dispatch
	// estate is unchanged by decision execution apart from nothing — no
	// discovery, replay-execution or governance feedback loop exists
	// (boundary verification only; commission §3 explicit limitation).
	if after := rt.Ledger().Entries(); !reflect.DeepEqual(before, after) {
		t.Fatalf("decision execution disturbed the delivered dispatch estate: %+v", after)
	}
	// The candidate estate holds exactly the original and its compensation
	// candidacy — both still governance-bound intakes, neither a governed
	// outcome nor an assertion (governance boundary preserved).
	entries := rt.Candidates().Entries()
	if len(entries) != 2 {
		t.Fatalf("candidate ledger holds %d entries, want 2", len(entries))
	}
	for _, cand := range entries {
		if cand.Family != FamilyReview || cand.Status != CandidateStatusGovernanceIntake {
			t.Fatalf("candidate estate mutated by execution: %+v", cand)
		}
		for k := range cand.Metadata {
			if reservedExecutionMetadata[k] || k == "governance-decision" || k == "governance-outcome" {
				t.Fatalf("candidate %s carries governance/execution metadata %q", cand.CandidateID, k)
			}
		}
	}
}

// ————— WSER6 guards —————

func TestWSER6DecisionModelClosure(t *testing.T) {
	want := []string{DecisionAccepted, DecisionRejected, DecisionDeferred, DecisionSuperseded, DecisionExpired}
	if got := DecisionClasses(); !reflect.DeepEqual(got, want) {
		t.Fatalf("governance decision set of record wrong: %+v", got)
	}
	for _, class := range want {
		if !decisionClassLawful(class) {
			t.Fatalf("lawful decision class %s refused", class)
		}
	}
	for _, class := range []string{"GD-6", "Accepted", "approved", ""} {
		if decisionClassLawful(class) {
			t.Fatalf("unlawful decision class %q admitted — the runtime shall not create additional governance states", class)
		}
	}
}

func TestWSER6DecisionProvenance(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-guard-prov")
	// Intake floor: no provenance, no decision (RAT-E6-F5).
	if _, err := rt.IntakeDecision(context.Background(), decisionOf(c, DecisionDeferred, "  ")); err == nil {
		t.Fatalf("intake accepted an anonymous decision")
	} else {
		requireET1(t, err, RuleWSER6D1)
	}
	// Replay floor: no provenance, no replay.
	d := decisionOf(c, DecisionDeferred, "governance-e6-guard")
	d.DecidedBy = ""
	if _, err := ReplayDecision(d); err == nil {
		t.Fatalf("replay accepted an anonymous decision")
	} else {
		requireET1(t, err, RuleWSER6R1)
	}
}

func TestWSER6GuardMetadataExecutionKeys(t *testing.T) {
	rt := executionRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	c := reviewFlowCandidate(t, rt, "sig-e6-guard-meta")
	for key := range reservedExecutionMetadata {
		d := acceptedDecision(c, "governance-e6-guard")
		d.Metadata = map[string]any{key: "injected"}
		if _, err := rt.IntakeDecision(context.Background(), d); err == nil {
			t.Fatalf("decision intake accepted reserved execution metadata key %q", key)
		} else {
			requireET1(t, err, RuleWSER6D1)
		}
	}
}

func TestWSER6PromotionDefaultSafetyRule(t *testing.T) {
	rows := PromotionClassificationMatrix()
	if len(rows) == 0 {
		t.Fatalf("promotion classification matrix empty")
	}
	for _, row := range rows {
		if row.Class != PromotionHumanReview {
			t.Fatalf("candidate type %s classified %s — Human Review Required is the default until positively justified otherwise (ADDENDUM-01 §6)", row.CandidateType, row.Class)
		}
		if !strings.Contains(row.Justification, "default safety rule") {
			t.Fatalf("candidate type %s justification does not cite the default safety rule: %q", row.CandidateType, row.Justification)
		}
	}
	// The doctrine matrix is the sole source: the runtime cannot
	// self-authorise a promotion pathway.
	for _, row := range CandidateTypeMatrix() {
		class, ok := promotionClassificationFor(row.CandidateType)
		if !ok || class != row.Promotion {
			t.Fatalf("candidate type %s promotion classification not derived from the doctrine matrix", row.CandidateType)
		}
	}
}

func TestWSER6GuardNoDurableRollback(t *testing.T) {
	rows := CompensationMatrix()
	if len(rows) != len(ConsequenceClasses()) {
		t.Fatalf("compensation matrix holds %d rows for %d consequence classes", len(rows), len(ConsequenceClasses()))
	}
	for _, row := range rows {
		if row.ConsequenceClass == ConsequenceLifecycle {
			continue // transient execution state may roll back (RB-1)
		}
		if row.RollbackAllowed {
			t.Fatalf("durable consequence %s permits rollback — no direct rollback of durable knowledge is authorised (ADDENDUM-02 §4)", row.ConsequenceClass)
		}
		if !row.CompensationRequired {
			t.Fatalf("durable consequence %s carries no compensation obligation", row.ConsequenceClass)
		}
	}
	// The concurrency catalogue covers every consequence class and is closed
	// over CM-1..CM-4, with CM-4 unused of record (disclosed).
	for _, class := range ConsequenceClasses() {
		if _, ok := concurrencyFor(class); !ok {
			t.Fatalf("consequence class %q carries no concurrency classification of record", class)
		}
	}
	for _, row := range ConcurrencyMatrix() {
		if !concurrencyClassLawful(row.Class) {
			t.Fatalf("concurrency classification %q outside the closed catalogue", row.Class)
		}
		if row.Class == ConcurrencyCompeting {
			t.Fatalf("consequence %s classified %s — no competing-execution resolution policy is commissioned", row.ConsequenceClass, row.Class)
		}
		if row.Justification == "" {
			t.Fatalf("concurrency row for %s carries no justification", row.ConsequenceClass)
		}
	}
}

func TestWSER6ReadinessGates(t *testing.T) {
	// A lawful executed estate: all five gates READY, zero blocking defects.
	rt := executionRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e6-gates"))
	c := soleCandidate(t, rt)
	intakeOK(t, rt, acceptedDecision(c, "governance-e6-gates"))
	readiness := ReadinessExecutions(rt)
	if readiness.Decisions != 1 || readiness.Executions != 1 {
		t.Fatalf("readiness estate wrong: %d decisions, %d executions", readiness.Decisions, readiness.Executions)
	}
	if len(readiness.Gates) != 5 {
		t.Fatalf("readiness carries %d gates, want 5", len(readiness.Gates))
	}
	for _, gate := range readiness.Gates {
		if gate.Status != "READY" {
			t.Fatalf("gate %s (%s) NOT-READY: %s", gate.Gate, gate.Name, gate.Basis)
		}
	}
	if defects := readiness.Defects(); len(defects) != 0 {
		t.Fatalf("lawful estate carries blocking defects: %+v", defects)
	}
	// A forged bypass blocks the gates whose rules of record it violates.
	forged := soleExecution(t, rt)
	forged.DecisionID = "decision-forged"
	forged.ExecutionID = deriveExecutionID("decision-forged", forged.ConsequenceClass)
	if err := rt.Executions().RecordExecution(context.Background(), forged); err != nil {
		t.Fatalf("forged execution not recordable: %v", err)
	}
	blocked := ReadinessExecutions(rt)
	statuses := map[string]string{}
	for _, gate := range blocked.Gates {
		statuses[gate.Gate] = gate.Status
	}
	if statuses["B"] != "NOT-READY" || statuses["E"] != "NOT-READY" {
		t.Fatalf("governance-bypass defect did not block gates B/E: %+v", statuses)
	}
	if defects := blocked.Defects(); !hasFinding(defects, RuleWSER6E1, "no decision of record") {
		t.Fatalf("bypass defect not surfaced by readiness: %+v", defects)
	}
}
