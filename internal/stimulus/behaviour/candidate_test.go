package behaviour

// WS-E-3 Review Candidate Generation tests (commission
// AUTHORITY-ECOS-F-15-WS-E-3-COMMISSION-01 §8–§11): Golden RAT-E3-G1..G6,
// Dark RAT-E3-D1..D4, Failure RAT-E3-F1..F6, Integration RAT-E3-I1..I5,
// plus the WS-E3-E1 scope, abstention and evidence-determinism coverage of
// the implementation.

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
)

// ————— WS-E-3 test fixtures —————

// proposingHandler is a handler carrying the CandidateEmitter capability.
type proposingHandler struct {
	propose func(stimulus.SignalEnvelope) *CandidateProposal
}

func (h *proposingHandler) HandleSignal(_ context.Context, _ stimulus.SignalEnvelope) error {
	return nil
}

func (h *proposingHandler) ProposeCandidate(signal stimulus.SignalEnvelope) *CandidateProposal {
	return h.propose(signal)
}

// reviewEmitter proposes the canonical lawful Review candidacy.
func reviewEmitter() *proposingHandler {
	return &proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
		return &CandidateProposal{
			Kind:        CandidateKindReview,
			Attribution: "review-surface-1",
			Rationale:   "evidence contradicts recorded understanding",
		}
	}}
}

// proposalEmitter proposes the given proposal on every delivery.
func proposalEmitter(p *CandidateProposal) *proposingHandler {
	return &proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
		if p == nil {
			return nil
		}
		out := *p
		out.Metadata = cloneCandidateMetadata(p.Metadata)
		return &out
	}}
}

// abstainingEmitter implements CandidateEmitter but never proposes — the
// lawful abstention path (the delivered dispatch record remains the
// classified outcome of record).
func abstainingEmitter() *proposingHandler {
	return &proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal { return nil }}
}

// candidateRuntime builds a deterministic runtime over the given contracts
// with an emitting handler.
func candidateRuntime(t *testing.T, contracts []family.HandlerContract, h stimulus.SignalHandler) *Runtime {
	t.Helper()
	rt := mustRuntime(t,
		WithLedger(NewMemoryLedger(WithLedgerClock(evidenceClock()))),
		WithCandidateLedger(NewMemoryCandidateLedger(WithCandidateClock(evidenceClock()))),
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

// dispatchOne dispatches a single envelope or fails the test.
func dispatchOne(t *testing.T, rt *Runtime, env stimulus.SignalEnvelope) []DispatchRecord {
	t.Helper()
	records, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{env})
	if err != nil {
		t.Fatalf("dispatch failed: %v", err)
	}
	return records
}

// soleCandidate returns the single candidate of the ledger or fails.
func soleCandidate(t *testing.T, rt *Runtime) ReviewCandidate {
	t.Helper()
	entries := rt.Candidates().Entries()
	if len(entries) != 1 {
		t.Fatalf("candidate ledger holds %d entries, want 1", len(entries))
	}
	return entries[0]
}

// ————— Golden tests (RAT-E3-G1..G6) —————

func TestRATE3G1StimulusProducesReviewCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	env := envelope(family.TypeEvidenceContradicted, "sig-e3-g1")
	records := dispatchOne(t, rt, env)
	if len(records) != 1 || records[0].Disposition != DispositionDelivered {
		t.Fatalf("expected one delivered record, got %+v", records)
	}
	c := soleCandidate(t, rt)
	if c.Family != FamilyReview || c.Status != CandidateStatusGovernanceIntake {
		t.Fatalf("candidate family/status wrong: %+v", c)
	}
	trigger := deriveTriggerDigest(env.SignalType, env.EventID, env.Subjects)
	if c.TriggerDigest != trigger {
		t.Fatalf("trigger digest %q, want runtime derivation %q", c.TriggerDigest, trigger)
	}
	if c.CandidateID != deriveCandidateID(FamilyReview, trigger) {
		t.Fatalf("candidate identity does not derive from the trigger: %+v", c)
	}
	if c.SignalType != family.TypeEvidenceContradicted || c.Handler != family.TypeEvidenceContradicted+"#1" {
		t.Fatalf("signal/producer lineage wrong: %+v", c)
	}
}

func TestRATE3G2CandidateLineagePreserved(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	env := envelope(family.TypeEvidenceContradicted, "sig-e3-g2")
	dispatchOne(t, rt, env)
	c := soleCandidate(t, rt)
	if c.SignalID != env.SignalID || c.EventID != env.EventID || c.Source != env.Source {
		t.Fatalf("RL-1 identifiers not embedded verbatim: %+v", c)
	}
	if !reflect.DeepEqual(c.Subjects, env.Subjects) {
		t.Fatalf("RL-1 subject references not embedded verbatim: %+v", c)
	}
}

func TestRATE3G3CandidateAttributionPreserved(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e3-g3"))
	c := soleCandidate(t, rt)
	if c.Attribution != "review-surface-1" {
		t.Fatalf("attribution not carried from the lawful proposal (HR-5): %+v", c)
	}
	if c.Rationale != "evidence contradicts recorded understanding" {
		t.Fatalf("rationale not carried from the proposal: %+v", c)
	}
}

func TestRATE3G4CandidateGovernanceIntakeProduced(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e3-g4"))
	c := soleCandidate(t, rt)
	intake := c.GovernanceIntake
	if intake.IntakeID != deriveIntakeID(c.CandidateID) {
		t.Fatalf("intake identity %q does not derive from the candidate identity (RC-3)", intake.IntakeID)
	}
	if intake.CandidateID != c.CandidateID || intake.Disposition != IntakeDispositionRecorded {
		t.Fatalf("intake of record wrong: %+v", intake)
	}
	if intake.At != evidenceTime || c.CreatedAt != evidenceTime {
		t.Fatalf("intake/creation timestamps not clock-stamped: %+v", c)
	}
}

func TestRATE3G5CandidateReplayReproducesOutcome(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e3-g5"))
	c := soleCandidate(t, rt)
	replayed, err := ReplayCandidate(c)
	if err != nil {
		t.Fatalf("replay refused a recorded candidate: %v", err)
	}
	if !reflect.DeepEqual(replayed, c) {
		t.Fatalf("replay does not reproduce the recorded candidate:\n got %+v\nwant %+v", replayed, c)
	}
}

func TestRATE3G6CandidateAuditReconstructionSucceeds(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e3-g6"))
	report := AuditCandidates(rt)
	if report.Candidates != 1 {
		t.Fatalf("audit holds %d candidates, want 1", report.Candidates)
	}
	if defects := report.Defects(); len(defects) != 0 {
		t.Fatalf("audit reconstruction carries defects: %+v", defects)
	}
}

// ————— Dark-path tests (RAT-E3-D1..D4) —————

func TestRATE3D1DuplicateStimulus(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	env := envelope(family.TypeEvidenceContradicted, "sig-e3-d1")
	dispatchOne(t, rt, env)
	records := dispatchOne(t, rt, env) // the same stimulus re-dispatched
	var suppressed bool
	for _, rec := range records {
		if rec.Disposition == DispositionCandidateSuppressed {
			suppressed = true
			if !strings.Contains(rec.Detail, "duplicate stimulus") || !strings.Contains(rec.Detail, "collapsed without re-production") {
				t.Fatalf("suppression detail not recorded: %+v", rec)
			}
		}
	}
	if !suppressed {
		t.Fatalf("duplicate stimulus produced no recorded suppression: %+v", records)
	}
	if got := len(rt.Candidates().Entries()); got != 1 {
		t.Fatalf("duplicate stimulus re-produced a candidate: %d entries", got)
	}
}

func TestRATE3D2HistoricalCandidateReplay(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	env := envelope(family.TypeEvidenceContradicted, "sig-e3-d2")
	dispatchOne(t, rt, env)
	// Later ledger activity (a duplicate collapse) must not affect replay:
	// reconstruction depends only on the candidate's own recorded lineage.
	dispatchOne(t, rt, env)
	entry := soleCandidate(t, rt)
	replayed, err := ReplayCandidate(entry)
	if err != nil {
		t.Fatalf("historical replay refused: %v", err)
	}
	if !reflect.DeepEqual(replayed, entry) {
		t.Fatalf("historical replay is not an equivalent reconstruction:\n got %+v\nwant %+v", replayed, entry)
	}
}

func TestRATE3D3MinimalLawfulLineage(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()},
		proposalEmitter(&CandidateProposal{Kind: CandidateKindReview, Attribution: "minimal-attribution"}))
	env := envelope(family.TypeEvidenceContradicted, "sig-e3-d3")
	env.Subjects = []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "e1"}}
	if _, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{env}); err != nil {
		t.Fatalf("minimal lawful lineage refused: %v", err)
	}
	c := soleCandidate(t, rt)
	if c.Rationale != "" || c.Metadata != nil {
		t.Fatalf("minimal candidacy carries unminimal state: %+v", c)
	}
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("minimal candidate does not replay: %v", err)
	}
}

func TestRATE3D4CandidateAlreadyUnderReview(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	env := envelope(family.TypeEvidenceContradicted, "sig-e3-d4-a")
	env.EventID = "event-e3-d4"
	dispatchOne(t, rt, env)
	// A different signal over the same trigger (type, event, subjects):
	// the candidacy already exists — the collapse is recorded.
	other := env
	other.SignalID = "sig-e3-d4-b"
	records := dispatchOne(t, rt, other)
	var suppressed bool
	for _, rec := range records {
		if rec.Disposition == DispositionCandidateSuppressed {
			suppressed = true
			if !strings.Contains(rec.Detail, "already under review") ||
				!strings.Contains(rec.Detail, "intake") {
				t.Fatalf("already-under-review detail not recorded: %+v", rec)
			}
		}
	}
	if !suppressed {
		t.Fatalf("already-under-review signal produced no recorded suppression: %+v", records)
	}
	if got := len(rt.Candidates().Entries()); got != 1 {
		t.Fatalf("colliding trigger re-produced a candidate: %d entries", got)
	}
}

// ————— Failure tests (RAT-E3-F1..F6) —————

func TestRATE3F1CandidateWithoutLineage(t *testing.T) {
	// Ledger path: a candidate that cannot demonstrate its trigger lineage
	// is refused, never persisted incomplete.
	ledger := NewMemoryCandidateLedger(WithCandidateClock(evidenceClock()))
	valid := ReviewCandidate{
		CandidateID: "c-f1", Family: FamilyReview, Status: CandidateStatusGovernanceIntake,
		SignalID: "s-f1", EventID: "e-f1", Source: stimulus.SourceHistorical,
		Subjects:      []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "e1"}},
		TriggerDigest: deriveTriggerDigest(family.TypeEvidenceContradicted, "e-f1", nil),
		Attribution:   "review-surface-1",
		GovernanceIntake: GovernanceIntake{
			IntakeID: deriveIntakeID("c-f1"), CandidateID: "c-f1", Disposition: IntakeDispositionRecorded,
		},
	}
	noEvent := valid
	noEvent.EventID = ""
	if err := ledger.RecordCandidate(context.Background(), noEvent); err != nil {
		requireET1(t, err, "RL-1")
	} else {
		t.Fatalf("candidate without Event Identity persisted")
	}
	// Replay path: lineage-stripped copies are refused, never silently fixed.
	noSource := valid
	noSource.Source = ""
	if _, err := ReplayCandidate(noSource); err != nil {
		requireET1(t, err, "RL-1")
	} else {
		t.Fatalf("replay accepted a lineage-stripped candidate")
	}
}

func TestRATE3F2CandidateWithoutAttribution(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()},
		proposalEmitter(&CandidateProposal{Kind: CandidateKindReview}))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeEvidenceContradicted, "sig-e3-f2")})
	requireET1(t, err, "HR-5")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("anonymous candidacy recorded: %d entries", got)
	}
}

func TestRATE3F3ReviewCandidateSelfPromotes(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()},
		proposalEmitter(&CandidateProposal{Kind: "Promote", Attribution: "review-surface-1"}))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeEvidenceContradicted, "sig-e3-f3")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("self-promoting proposal produced candidacy: %d entries", got)
	}
}

func TestRATE3F4ReviewCandidateBecomesAssertion(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()},
		proposalEmitter(&CandidateProposal{Kind: "Assert", Attribution: "review-surface-1"}))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeEvidenceContradicted, "sig-e3-f4")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("assertion proposal produced candidacy: %d entries", got)
	}
}

func TestRATE3F5GovernanceMetadataInjected(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()},
		proposalEmitter(&CandidateProposal{
			Kind: CandidateKindReview, Attribution: "review-surface-1",
			Metadata: map[string]any{"governance-decision": "approved"},
		}))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeEvidenceContradicted, "sig-e3-f5")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("governance-injected proposal produced candidacy: %d entries", got)
	}
}

func TestRATE3F6ReplayFabricatesCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e3-f6"))
	c := soleCandidate(t, rt)

	fabricatedID := c
	fabricatedID.CandidateID = "fabricated"
	if _, err := ReplayCandidate(fabricatedID); err != nil {
		requireET1(t, err, RuleWSER3R1)
	} else {
		t.Fatalf("replay accepted a fabricated candidate identity")
	}

	fabricatedTrigger := c
	fabricatedTrigger.TriggerDigest = "fabricated"
	if _, err := ReplayCandidate(fabricatedTrigger); err != nil {
		requireET1(t, err, RuleWSER3R1)
	} else {
		t.Fatalf("replay accepted a fabricated trigger digest")
	}

	fabricatedIntake := c
	fabricatedIntake.GovernanceIntake.IntakeID = "fabricated"
	if _, err := ReplayCandidate(fabricatedIntake); err != nil {
		requireET1(t, err, RuleWSER3R1)
	} else {
		t.Fatalf("replay accepted a fabricated intake identity")
	}

	// A status beyond intake is a state WS-E-3 cannot produce: replay
	// refuses it as fabrication (no approved/promoted state exists).
	fabricatedState := c
	fabricatedState.Status = "Approved"
	if _, err := ReplayCandidate(fabricatedState); err != nil {
		requireET1(t, err, RuleWSER3R1)
	} else {
		t.Fatalf("replay accepted a governance-outcome state")
	}
}

// ————— Integration tests (RAT-E3-I1..I5) —————

func TestRATE3I1StimulusSignalHandlerCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	env := envelope(family.TypeEvidenceContradicted, "sig-e3-i1")
	records := dispatchOne(t, rt, env)
	if len(records) != 1 {
		t.Fatalf("expected one record, got %+v", records)
	}
	rec := records[0]
	if rec.OutcomeClass != family.OutcomeCandidate || rec.Retention != family.RetentionAuthoritative {
		t.Fatalf("delivered classification wrong (F-4 candidacy is RET-4): %+v", rec)
	}
	c := soleCandidate(t, rt)
	if c.SignalID != rec.SignalID || c.Handler != rec.Handler {
		t.Fatalf("candidate does not trace to its triggering dispatch: %+v / %+v", c, rec)
	}
}

func TestRATE3I2CandidateGovernanceIntake(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e3-i2"))
	c := soleCandidate(t, rt)
	if c.Status != CandidateStatusGovernanceIntake || c.GovernanceIntake.Disposition != IntakeDispositionRecorded {
		t.Fatalf("governance intake not produced at candidacy: %+v", c)
	}
	// Structural exclusion (commission §13): no approved, promoted, adopted
	// or asserted state is recordable anywhere — the candidate ledger
	// refuses a governance-outcome state by construction (RC-3).
	illegal := c
	illegal.Status = "Approved"
	if err := rt.Candidates().RecordCandidate(context.Background(), illegal); err != nil {
		requireET1(t, err, "RC-3")
	} else {
		t.Fatalf("governance-outcome state was recordable")
	}
}

func TestRATE3I3CandidateReplay(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	env := envelope(family.TypeEvidenceContradicted, "sig-e3-i3")
	dispatchOne(t, rt, env)
	replayed, err := ReplayCandidate(soleCandidate(t, rt))
	if err != nil {
		t.Fatalf("candidate replay refused: %v", err)
	}
	if replayed.GovernanceIntake.Disposition != IntakeDispositionRecorded {
		t.Fatalf("replay re-executed governance: %+v", replayed)
	}
}

func TestRATE3I4CandidateAudit(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	env := envelope(family.TypeEvidenceContradicted, "sig-e3-i4")
	dispatchOne(t, rt, env)
	dispatchOne(t, rt, env) // duplicate stimulus exercises the collapse path
	report := AuditCandidates(rt)
	if report.Candidates != 1 || len(report.Defects()) != 0 {
		t.Fatalf("audit over production+collapse carries defects: %+v", report)
	}
}

func TestRATE3I5EvolutionConsumptionBoundary(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e3-i5"))
	c := soleCandidate(t, rt)
	// What evolution would consume is exposed: identity, subjects, trigger
	// and status (boundary verification only, commission §3).
	if c.CandidateID == "" || c.TriggerDigest == "" || len(c.Subjects) == 0 ||
		c.Status != CandidateStatusGovernanceIntake || c.GovernanceIntake.IntakeID == "" {
		t.Fatalf("evolution consumption surface incomplete: %+v", c)
	}
	before := rt.Candidates().Entries()
	ledgerBefore := len(rt.Ledger().Entries())
	_ = c.CandidateID
	_ = c.Subjects
	_ = c.TriggerDigest
	_ = c.Status
	_ = c.GovernanceIntake
	if !reflect.DeepEqual(before, rt.Candidates().Entries()) {
		t.Fatalf("consumption mutated the candidate estate")
	}
	if len(rt.Ledger().Entries()) != ledgerBefore {
		t.Fatalf("consumption produced runtime records — no evolution side effects are lawful in WS-E-3")
	}
}

// ————— WS-E-3 scope and evidence coverage —————

func TestWSER3CandidateScopeF4Only(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
	// A proposal over an F-2-routed signal is outside WS-E-3 scope: refused
	// loudly, never silently dropped (commission §4; WS-E3-E1).
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeDissonanceDetected, "sig-e3-scope-1")})
	requireET1(t, err, RuleWSER3E1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("out-of-scope proposal produced candidacy: %d entries", got)
	}
	// The F-4-routed signal of the same contract produces lawfully.
	if _, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeEvidenceContradicted, "sig-e3-scope-2")}); err != nil {
		t.Fatalf("F-4-scoped production refused: %v", err)
	}
	if got := len(rt.Candidates().Entries()); got != 1 {
		t.Fatalf("candidate ledger holds %d entries, want 1", got)
	}
}

func TestWSER3CandidateEmitterNotConsultedForObservers(t *testing.T) {
	// HR-8 by construction: an Observer-class handler carrying the emitter
	// capability is never consulted — a handler cannot self-elevate its
	// outcome class.
	rt := candidateRuntime(t, []family.HandlerContract{usageContract()}, reviewEmitter())
	if _, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeKnowledgeAccessed, "sig-e3-obs")}); err != nil {
		t.Fatalf("observer dispatch failed: %v", err)
	}
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("observer proposal was consulted: %d entries", got)
	}
}

func TestWSER3CandidateAbstentionLawful(t *testing.T) {
	// A Candidate-class handler that abstains leaves its delivered dispatch
	// record as the classified outcome of record — no refusal, no candidacy.
	rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, abstainingEmitter())
	records := dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e3-abstain"))
	if len(records) != 1 || records[0].Disposition != DispositionDelivered || records[0].OutcomeClass != family.OutcomeCandidate {
		t.Fatalf("abstention disturbed the classified outcome: %+v", records)
	}
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("abstention produced candidacy: %d entries", got)
	}
}

func TestWSER3CandidateEvidenceDeterministic(t *testing.T) {
	envA := envelope(family.TypeEvidenceContradicted, "sig-e3-det-1")
	envB := envelope(family.TypeEvidenceContradicted, "sig-e3-det-2")
	envB.Subjects = []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "engram-2"}}
	build := func(t *testing.T) *Runtime {
		rt := candidateRuntime(t, []family.HandlerContract{dissonanceContract()}, reviewEmitter())
		dispatchOne(t, rt, envA)
		dispatchOne(t, rt, envA) // duplicate stimulus → collapse
		dispatchOne(t, rt, envB)
		return rt
	}
	first, second := build(t), build(t)
	if !reflect.DeepEqual(first.Candidates().Entries(), second.Candidates().Entries()) {
		t.Fatalf("candidate evidence is not deterministic across identical runs")
	}
	if !reflect.DeepEqual(first.Ledger().Entries(), second.Ledger().Entries()) {
		t.Fatalf("dispatch evidence is not deterministic across identical runs")
	}
	v1, v2 := VerifyCandidates(first), VerifyCandidates(second)
	if !reflect.DeepEqual(v1.Findings, v2.Findings) {
		t.Fatalf("candidate verification is not deterministic across identical runs")
	}
	if defects := v1.Defects(); len(defects) != 0 {
		t.Fatalf("determinism fixture set carries defects: %+v", defects)
	}
	a1, a2 := AuditCandidates(first), AuditCandidates(second)
	if !reflect.DeepEqual(a1.Findings, a2.Findings) || a1.Candidates != 2 {
		t.Fatalf("candidate audit is not deterministic across identical runs: %+v / %+v", a1, a2)
	}
}
