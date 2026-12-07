package behaviour

// WS-E-4 Re-Evaluation Behaviour tests (commission
// AUTHORITY-ECOS-F-15-WS-E-4-COMMISSION-01 §10–§13): Golden RAT-E4-G1..G6,
// Dark RAT-E4-D1..D5, Failure RAT-E4-F1..F6, Integration RAT-E4-I1..I6,
// plus the trigger-catalogue, proposed-not-commissioned, governance-act
// and doctrine-drift guards of the implementation (AC-E4-9).

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
)

// ————— WS-E-4 test fixtures —————

// reevalContract binds the commissioned re-evaluation signal types across
// the F-2/F-4 families (multi-family handlers are explicitly anticipated,
// WS-E-SR-D4 §3). The uncommissioned F-4 types are declared for the
// failure tests: proposals over them must be refused, never silently
// re-authorised (commission §6).
func reevalContract() family.HandlerContract {
	return family.HandlerContract{
		Name: "REEVAL-CANDIDATE", Class: family.ClassCandidateProducer, Families: []string{"F-2", "F-4"},
		SignalTypes: []string{
			family.TypeDerivedAssertionProduced,
			family.TypeEvidenceContradicted,
			family.TypeConfidenceShifted,
			family.TypeRelationshipChanged,
			family.TypeDissonanceDetected,
			family.TypeMaturityEvidenceObserved,
			family.TypeRelationshipEstablished,
			family.TypeRelationshipDecayed,
			family.TypeKnowledgeStaleObserved,
		},
		OutcomeClass:      family.OutcomeCandidate,
		DurableOutcomes:   true,
		LineageFields:     append([]string(nil), family.RL1MinimumIdentifiers...),
		Attribution:       "Preserved from proposal (HR-5)",
		ReplayRequirement: family.GuaranteeAuthoritative,
		ReplaySemantics:   "Idempotent per trigger digest — one candidate per (Subject, trigger-digest) (HR-6)",
		ExplicitFailure:   true,
		Escalation:        "Escalates by emitting into the family that permits the target outcome; chains stay acyclic (HR-8)",
	}
}

// conf returns a pointer to the observed confidence value.
func conf(v float64) *float64 { return &v }

// reevalNomination builds a commissioned re-evaluation nomination.
func reevalNomination(kind string, confidence *float64) *ReEvaluationNomination {
	return &ReEvaluationNomination{Kind: kind, Basis: "commissioned trigger", ConfidenceObserved: confidence}
}

// reevalEmitter proposes Review candidacy carrying the given nomination.
func reevalEmitter(n *ReEvaluationNomination) *proposingHandler {
	return &proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
		return &CandidateProposal{
			Kind:         CandidateKindReview,
			Attribution:  "re-evaluation-surface-1",
			Rationale:    "commissioned re-evaluation trigger",
			ReEvaluation: cloneNomination(n),
		}
	}}
}

// reevalEmitterByType proposes the nomination keyed by the delivered
// signal type — for batteries exercising several commissioned triggers in
// one runtime.
func reevalEmitterByType(noms map[string]*ReEvaluationNomination) *proposingHandler {
	return &proposingHandler{propose: func(signal stimulus.SignalEnvelope) *CandidateProposal {
		return &CandidateProposal{
			Kind:         CandidateKindReview,
			Attribution:  "re-evaluation-surface-1",
			Rationale:    "commissioned re-evaluation trigger",
			ReEvaluation: cloneNomination(noms[signal.SignalType]),
		}
	}}
}

// registryRuntime builds a deterministic runtime over an explicit family
// registry (doctrine-drift evidence for AC-E4-9).
func registryRuntime(t *testing.T, reg *family.Registry, contracts []family.HandlerContract, h stimulus.SignalHandler) *Runtime {
	t.Helper()
	rt := mustRuntime(t,
		WithRegistry(reg),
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

// withoutType copies a type list minus one type.
func withoutType(types []string, drop string) []string {
	out := make([]string, 0, len(types))
	for _, v := range types {
		if v != drop {
			out = append(out, v)
		}
	}
	return out
}

// driftRoutingRegistry reroutes DerivedAssertionProduced from F-2 to F-4 —
// the re-authorisation direction doctrine must refuse (AC-E4-9).
func driftRoutingRegistry(t *testing.T) *family.Registry {
	t.Helper()
	reg := family.NewRegistry()
	for _, f := range family.AdoptedRegistry().Families() {
		switch f.ID {
		case "F-2":
			f.Types = withoutType(f.Types, family.TypeDerivedAssertionProduced)
		case "F-4":
			f.Types = append(append([]string(nil), f.Types...), family.TypeDerivedAssertionProduced)
		}
		if err := reg.Register(f); err != nil {
			t.Fatalf("drift registry refused family %s: %v", f.ID, err)
		}
	}
	return reg
}

// driftPermissionRegistry undershoots the doctrine permission of record:
// its F-4 prohibits candidacy (WS-E4-P1).
func driftPermissionRegistry(t *testing.T) *family.Registry {
	t.Helper()
	reg := family.NewRegistry()
	for _, f := range family.AdoptedRegistry().Families() {
		if f.ID == "F-4" {
			f.Permitted = []family.OutcomeClass{family.OutcomeObservational}
			f.Required = nil
			f.Prohibited = []family.OutcomeClass{family.OutcomeOperational, family.OutcomeCandidate, family.OutcomeGoverned}
		}
		if err := reg.Register(f); err != nil {
			t.Fatalf("drift registry refused family %s: %v", f.ID, err)
		}
	}
	return reg
}

// ————— Trigger catalogue (WS-E-4-D1 doctrine of record) —————

func TestRATE4TriggerCatalogue(t *testing.T) {
	triggers := ReEvaluationTriggers()
	if len(triggers) != 6 {
		t.Fatalf("trigger catalogue holds %d determinations, want 6", len(triggers))
	}
	type want struct {
		familyID string
		status   TriggerStatus
	}
	expected := map[string]want{
		TriggerRE1: {"F-2", TriggerPermitted},
		TriggerRE2: {"F-4", TriggerPermitted},
		TriggerRE3: {"F-4", TriggerPermitted},
		TriggerRE4: {"F-4", TriggerPermitted},
		TriggerRE5: {"F-6", TriggerNotPermitted},
		TriggerRE6: {"F-3", TriggerNotRoutable},
	}
	for _, det := range triggers {
		e, ok := expected[det.Trigger]
		if !ok {
			t.Fatalf("unexpected trigger determination %s", det.Trigger)
		}
		if det.FamilyID != e.familyID || det.Status != e.status {
			t.Fatalf("trigger %s determined %s/%s, want %s/%s (%s)", det.Trigger, det.FamilyID, det.Status, e.familyID, e.status, det.Detail)
		}
		if strings.TrimSpace(det.Detail) == "" {
			t.Fatalf("trigger %s carries no determination basis", det.Trigger)
		}
	}
	// The catalogue is doctrine of record: identical calls produce
	// identical determinations (AC-E1-10 posture).
	if !reflect.DeepEqual(ReEvaluationTriggers(), triggers) {
		t.Fatalf("trigger catalogue is not deterministic")
	}
}

// ————— Golden tests (RAT-E4-G1..G6) —————

func TestRATE4G1NewEvidenceProducesCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE1, nil)))
	env := envelope(family.TypeDerivedAssertionProduced, "sig-e4-g1")
	records := dispatchOne(t, rt, env)
	if len(records) != 1 || records[0].Disposition != DispositionDelivered {
		t.Fatalf("expected one delivered record, got %+v", records)
	}
	c := soleCandidate(t, rt)
	if c.Family != FamilyReview || c.Status != CandidateStatusGovernanceIntake {
		t.Fatalf("candidate family/status wrong: %+v", c)
	}
	if c.SignalType != family.TypeDerivedAssertionProduced {
		t.Fatalf("RE-1 candidate lost its triggering signal type: %+v", c)
	}
	if c.ReEvaluation == nil || c.ReEvaluation.Kind != TriggerRE1 {
		t.Fatalf("re-evaluation nomination of record wrong: %+v", c.ReEvaluation)
	}
}

func TestRATE4G2ContradictedEvidenceProducesCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE2, nil)))
	env := envelope(family.TypeEvidenceContradicted, "sig-e4-g2")
	dispatchOne(t, rt, env)
	c := soleCandidate(t, rt)
	if c.SignalID != env.SignalID || c.EventID != env.EventID || c.Source != env.Source {
		t.Fatalf("RL-1 identifiers not embedded verbatim: %+v", c)
	}
	if c.ReEvaluation == nil || c.ReEvaluation.Kind != TriggerRE2 {
		t.Fatalf("re-evaluation nomination of record wrong: %+v", c.ReEvaluation)
	}
	if !reflect.DeepEqual(c.Subjects, env.Subjects) {
		t.Fatalf("RL-1 subject references not embedded verbatim: %+v", c)
	}
}

func TestRATE4G3ConfidenceShiftProducesCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitterByType(map[string]*ReEvaluationNomination{
		family.TypeConfidenceShifted:   reevalNomination(TriggerRE3, conf(0.42)),
		family.TypeRelationshipChanged: reevalNomination(TriggerRE4, nil),
	}))
	dispatchOne(t, rt, envelope(family.TypeConfidenceShifted, "sig-e4-g3"))
	entries := rt.Candidates().Entries()
	if len(entries) != 1 {
		t.Fatalf("candidate ledger holds %d entries, want 1", len(entries))
	}
	if entries[0].ReEvaluation == nil || entries[0].ReEvaluation.ConfidenceObserved == nil || *entries[0].ReEvaluation.ConfidenceObserved != 0.42 {
		t.Fatalf("RE-3 confidence carriage wrong: %+v", entries[0].ReEvaluation)
	}
	// RE-4 produces lawfully in the same runtime (relationship change).
	records := dispatchOne(t, rt, envelope(family.TypeRelationshipChanged, "sig-e4-g3-re4"))
	if len(records) != 1 || records[0].Disposition != DispositionDelivered {
		t.Fatalf("RE-4 dispatch failed: %+v", records)
	}
	if got := len(rt.Candidates().Entries()); got != 2 {
		t.Fatalf("candidate ledger holds %d entries, want 2", got)
	}
}

func TestRATE4G4ReplayReproducesCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE3, conf(0.42))))
	dispatchOne(t, rt, envelope(family.TypeConfidenceShifted, "sig-e4-g4"))
	c := soleCandidate(t, rt)
	replayed, err := ReplayCandidate(c)
	if err != nil {
		t.Fatalf("replay refused a recorded re-evaluation candidate: %v", err)
	}
	if !reflect.DeepEqual(replayed, c) {
		t.Fatalf("replay does not reproduce the recorded candidate:\n got %+v\nwant %+v", replayed, c)
	}
	// The confidence pointer is deep-copied: replay never aliases recorded
	// state (RAT-E4-D5 posture).
	if replayed.ReEvaluation.ConfidenceObserved == c.ReEvaluation.ConfidenceObserved {
		t.Fatalf("replay aliases the recorded confidence pointer")
	}
}

func TestRATE4G5AuditReconstructsHistory(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE2, nil)))
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e4-g5"))
	report := AuditReEvaluation(rt)
	if report.Candidates != 1 {
		t.Fatalf("audit holds %d candidates, want 1", report.Candidates)
	}
	if len(report.Triggers) != 6 {
		t.Fatalf("audit carries %d trigger determinations, want 6", len(report.Triggers))
	}
	if defects := report.Defects(); len(defects) != 0 {
		t.Fatalf("audit reconstruction carries defects: %+v", defects)
	}
	verify := VerifyReEvaluation(rt)
	if defects := verify.Defects(); len(defects) != 0 {
		t.Fatalf("verification carries defects: %+v", defects)
	}
	if len(verify.Disclosures()) == 0 {
		t.Fatalf("verification carries no scope disclosures")
	}
}

func TestRATE4G6GovernanceIntakeProduced(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE1, nil)))
	dispatchOne(t, rt, envelope(family.TypeDerivedAssertionProduced, "sig-e4-g6"))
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

// ————— Dark-path tests (RAT-E4-D1..D5) —————

func TestRATE4D1RepeatedTrigger(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE2, nil)))
	env := envelope(family.TypeEvidenceContradicted, "sig-e4-d1")
	dispatchOne(t, rt, env)
	records := dispatchOne(t, rt, env) // the same re-evaluation stimulus re-dispatched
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
		t.Fatalf("repeated trigger produced no recorded suppression: %+v", records)
	}
	if got := len(rt.Candidates().Entries()); got != 1 {
		t.Fatalf("repeated trigger re-produced a candidate: %d entries", got)
	}
}

func TestRATE4D2HistoricalReplay(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE2, nil)))
	env := envelope(family.TypeEvidenceContradicted, "sig-e4-d2")
	dispatchOne(t, rt, env)
	dispatchOne(t, rt, env) // later ledger activity must not affect replay
	entry := soleCandidate(t, rt)
	replayed, err := ReplayCandidate(entry)
	if err != nil {
		t.Fatalf("historical replay refused: %v", err)
	}
	if !reflect.DeepEqual(replayed, entry) {
		t.Fatalf("historical replay is not an equivalent reconstruction:\n got %+v\nwant %+v", replayed, entry)
	}
}

func TestRATE4D3MinimalLawfulLineage(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{
				Kind:         CandidateKindReview,
				Attribution:  "minimal-attribution",
				ReEvaluation: &ReEvaluationNomination{Kind: TriggerRE2},
			}
		}})
	env := envelope(family.TypeEvidenceContradicted, "sig-e4-d3")
	env.Subjects = []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "e1"}}
	if _, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{env}); err != nil {
		t.Fatalf("minimal lawful lineage refused: %v", err)
	}
	c := soleCandidate(t, rt)
	if c.Rationale != "" || c.Metadata != nil {
		t.Fatalf("minimal candidacy carries unminimal state: %+v", c)
	}
	if c.ReEvaluation == nil || c.ReEvaluation.Kind != TriggerRE2 || c.ReEvaluation.Basis != "" || c.ReEvaluation.ConfidenceObserved != nil {
		t.Fatalf("minimal nomination carries unminimal state: %+v", c.ReEvaluation)
	}
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("minimal re-evaluation candidate does not replay: %v", err)
	}
}

func TestRATE4D4AlreadyUnderReview(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE2, nil)))
	env := envelope(family.TypeEvidenceContradicted, "sig-e4-d4-a")
	env.EventID = "event-e4-d4"
	dispatchOne(t, rt, env)
	// A different signal over the same trigger (type, event, subjects):
	// the candidacy already exists — the collapse is recorded.
	other := env
	other.SignalID = "sig-e4-d4-b"
	records := dispatchOne(t, rt, other)
	var suppressed bool
	for _, rec := range records {
		if rec.Disposition == DispositionCandidateSuppressed {
			suppressed = true
			if !strings.Contains(rec.Detail, "already under review") || !strings.Contains(rec.Detail, "intake") {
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

func TestRATE4D5ConfidenceAbsentPreserved(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE3, nil)))
	dispatchOne(t, rt, envelope(family.TypeConfidenceShifted, "sig-e4-d5"))
	c := soleCandidate(t, rt)
	if c.ReEvaluation == nil || c.ReEvaluation.Kind != TriggerRE3 {
		t.Fatalf("RE-3 nomination of record wrong: %+v", c.ReEvaluation)
	}
	if c.ReEvaluation.ConfidenceObserved != nil {
		t.Fatalf("absent confidence was fabricated as %+v — absence must be preserved (RAT-E4-D5)", *c.ReEvaluation.ConfidenceObserved)
	}
	replayed, err := ReplayCandidate(c)
	if err != nil {
		t.Fatalf("replay refused an absence-preserving candidate: %v", err)
	}
	if replayed.ReEvaluation.ConfidenceObserved != nil {
		t.Fatalf("replay fabricated confidence %+v — Absent ≠ 0.0", *replayed.ReEvaluation.ConfidenceObserved)
	}
}

// ————— Failure tests (RAT-E4-F1..F6) —————

func TestRATE4F1CandidateWithoutLineage(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE2, nil)))
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e4-f1"))
	valid := soleCandidate(t, rt)
	ledger := rt.Candidates()
	noEvent := valid
	noEvent.EventID = ""
	if err := ledger.RecordCandidate(context.Background(), noEvent); err != nil {
		requireET1(t, err, "RL-1")
	} else {
		t.Fatalf("nomination-bearing candidate without Event Identity persisted")
	}
}

func TestRATE4F2CandidateWithoutAttribution(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{Kind: CandidateKindReview, ReEvaluation: reevalNomination(TriggerRE2, nil)}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeEvidenceContradicted, "sig-e4-f2")})
	requireET1(t, err, "HR-5")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("anonymous re-evaluation candidacy recorded: %d entries", got)
	}
}

func TestRATE4F3GovernanceMetadataInjected(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{
				Kind: CandidateKindReview, Attribution: "re-evaluation-surface-1",
				Metadata:     map[string]any{"governance-decision": "approved"},
				ReEvaluation: reevalNomination(TriggerRE2, nil),
			}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeEvidenceContradicted, "sig-e4-f3")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("governance-injected re-evaluation proposal produced candidacy: %d entries", got)
	}
}

func TestRATE4F4ReviewCandidateSelfPromotes(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{Kind: "Promote", Attribution: "re-evaluation-surface-1", ReEvaluation: reevalNomination(TriggerRE2, nil)}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeEvidenceContradicted, "sig-e4-f4")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("self-promoting re-evaluation proposal produced candidacy: %d entries", got)
	}
}

func TestRATE4F5CandidateBecomesAssertion(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{Kind: "Assert", Attribution: "re-evaluation-surface-1", ReEvaluation: reevalNomination(TriggerRE3, conf(0.42))}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeConfidenceShifted, "sig-e4-f5")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("assertion re-evaluation proposal produced candidacy: %d entries", got)
	}
}

func TestRATE4F6ReplayFabricatesNomination(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE3, conf(0.42))))
	dispatchOne(t, rt, envelope(family.TypeConfidenceShifted, "sig-e4-f6"))
	c := soleCandidate(t, rt)

	uncommissioned := c
	uncommissioned.ReEvaluation = reevalNomination(TriggerRE5, nil)
	if _, err := ReplayCandidate(uncommissioned); err != nil {
		requireET1(t, err, RuleWSER4T1)
	} else {
		t.Fatalf("replay accepted an uncommissioned nomination kind")
	}

	mismatched := c
	mismatched.ReEvaluation = reevalNomination(TriggerRE2, nil)
	if _, err := ReplayCandidate(mismatched); err != nil {
		requireET1(t, err, RuleWSER4T1)
	} else {
		t.Fatalf("replay accepted a nomination that does not match the recorded signal type")
	}

	unknown := c
	unknown.ReEvaluation = reevalNomination("RE-9", nil)
	if _, err := ReplayCandidate(unknown); err != nil {
		requireET1(t, err, RuleWSER4T1)
	} else {
		t.Fatalf("replay accepted an unknown nomination kind")
	}

	// Confidence carriage outside RE-3: a recorded candidate whose trigger
	// of record is RE-2 must not carry observed confidence (WS-E4-C1).
	subjects := []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "e1"}}
	id := deriveCandidateID(FamilyReview, deriveTriggerDigest(family.TypeEvidenceContradicted, "e-f6c", subjects))
	confidenceCarried := ReviewCandidate{
		CandidateID: id, Family: FamilyReview, Status: CandidateStatusGovernanceIntake,
		SignalID: "s-f6c", EventID: "e-f6c", Source: stimulus.SourceHistorical,
		Subjects:      subjects,
		SignalType:    family.TypeEvidenceContradicted,
		TriggerDigest: deriveTriggerDigest(family.TypeEvidenceContradicted, "e-f6c", subjects),
		Attribution:   "re-evaluation-surface-1",
		ReEvaluation:  reevalNomination(TriggerRE2, conf(0.42)),
		GovernanceIntake: GovernanceIntake{
			IntakeID: deriveIntakeID(id), CandidateID: id, Disposition: IntakeDispositionRecorded,
		},
	}
	if _, err := ReplayCandidate(confidenceCarried); err != nil {
		requireET1(t, err, RuleWSER4C1)
	} else {
		t.Fatalf("replay accepted confidence carriage outside RE-3")
	}
}

// ————— Integration tests (RAT-E4-I1..I6) —————

func TestRATE4I1StimulusSignalHandlerCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE2, nil)))
	env := envelope(family.TypeEvidenceContradicted, "sig-e4-i1")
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

func TestRATE4I2CandidateGovernanceIntake(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE1, nil)))
	dispatchOne(t, rt, envelope(family.TypeDerivedAssertionProduced, "sig-e4-i2"))
	c := soleCandidate(t, rt)
	if c.Status != CandidateStatusGovernanceIntake || c.GovernanceIntake.Disposition != IntakeDispositionRecorded {
		t.Fatalf("governance intake of record wrong: %+v", c)
	}
}

func TestRATE4I3ReplayCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE4, nil)))
	dispatchOne(t, rt, envelope(family.TypeRelationshipChanged, "sig-e4-i3"))
	c := soleCandidate(t, rt)
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("RE-4 candidate does not replay: %v", err)
	}
}

func TestRATE4I4AuditCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE3, conf(0.9))))
	dispatchOne(t, rt, envelope(family.TypeConfidenceShifted, "sig-e4-i4"))
	report := AuditReEvaluation(rt)
	if report.Candidates != 1 || len(report.Defects()) != 0 {
		t.Fatalf("re-evaluation audit wrong: %+v findings", report.Defects())
	}
}

func TestRATE4I5GeneratedUnderstandingCandidate(t *testing.T) {
	// DerivedAssertionProduced is an understanding-runtime output (F-2
	// carriage): generated understanding reaching the behavioural plane
	// becomes a re-evaluation candidate without ever mutating the
	// understanding estate it derives from (REI-2).
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE1, nil)))
	env := envelope(family.TypeDerivedAssertionProduced, "sig-e4-i5")
	if _, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{env}); err != nil {
		t.Fatalf("generated-understanding trigger refused: %v", err)
	}
	c := soleCandidate(t, rt)
	if c.ReEvaluation == nil || c.ReEvaluation.Kind != TriggerRE1 || c.SignalType != family.TypeDerivedAssertionProduced {
		t.Fatalf("generated-understanding candidacy wrong: %+v", c)
	}
}

func TestRATE4I6EvolutionConsumptionBoundary(t *testing.T) {
	// Boundary verification only: candidacy is the farthest the runtime
	// reaches. No promotion path exists — the ledger refuses any state
	// beyond governance intake, even for commissioned nominations (REI-1,
	// RC-3; commission §13 automatic failure conditions).
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE2, nil)))
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e4-i6"))
	valid := soleCandidate(t, rt)
	ledger := rt.Candidates()

	approved := valid
	approved.Status = "Approved"
	if err := ledger.RecordCandidate(context.Background(), approved); err != nil {
		requireET1(t, err, "RC-3")
	} else {
		t.Fatalf("the ledger accepted a governance outcome state")
	}

	decided := valid
	decided.GovernanceIntake.Disposition = "Approved"
	if err := ledger.RecordCandidate(context.Background(), decided); err != nil {
		requireET1(t, err, "RC-3")
	} else {
		t.Fatalf("the ledger accepted a governance decision disposition")
	}
}

// ————— Guards: commission §6 discipline and AC-E4-9 —————

func TestRATE4GuardPlainWSER3CandidacyCoexists(t *testing.T) {
	// A proposal without a nomination remains plain WS-E-3 candidacy, on
	// the same contract that carries the commissioned triggers.
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reviewEmitter())
	dispatchOne(t, rt, envelope(family.TypeEvidenceContradicted, "sig-e4-plain"))
	c := soleCandidate(t, rt)
	if c.ReEvaluation != nil {
		t.Fatalf("plain WS-E-3 candidacy gained a nomination: %+v", c.ReEvaluation)
	}
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("plain candidacy does not replay alongside the re-evaluation estate: %v", err)
	}
}

func TestRATE4GuardProposedNotCommissionedRefused(t *testing.T) {
	// Stimuli the implementation proposes but does not self-authorise
	// (commission §6) are refused under WS-E4-T1 — never silently
	// re-authorised into production.
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE2, nil)))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeMaturityEvidenceObserved, "sig-e4-prop-1")})
	requireET1(t, err, RuleWSER4T1)

	rt2 := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE1, nil)))
	_, err = rt2.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeDissonanceDetected, "sig-e4-prop-2")})
	requireET1(t, err, RuleWSER4T1)

	if got := len(rt.Candidates().Entries()) + len(rt2.Candidates().Entries()); got != 0 {
		t.Fatalf("proposed-not-commissioned stimuli produced candidacy: %d entries", got)
	}
}

func TestRATE4GuardGovernanceActNeverSelfCandidated(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{reevalContract()}, reevalEmitter(reevalNomination(TriggerRE5, nil)))

	// Structural prevention: a candidate-class handler cannot be bound to
	// F-6 Governance at all (registration refuses — AC-E1-1 posture).
	bad := reevalContract()
	bad.Name = "GOVERNANCE-CANDIDATE"
	bad.Families = []string{"F-6"}
	bad.SignalTypes = []string{family.TypeGovernanceActObserved}
	if err := rt.Register(bad, reevalEmitter(reevalNomination(TriggerRE5, nil))); err == nil {
		t.Fatalf("a candidate-class handler was registered against F-6 Governance")
	}

	// Defence in depth at the production gate: even a delivery identity
	// bound to a lawful contract cannot carry an RE-5 nomination
	// (WS-E4-T1 — RE-5 is NotPermitted, F-6 prohibits candidacy).
	env := envelope(family.TypeGovernanceActObserved, "sig-e4-re5")
	err := rt.produceCandidates(context.Background(), stimulus.DispatchOutcome{
		Envelope:  env,
		Handler:   family.TypeEvidenceContradicted + "#1",
		Delivered: true,
	})
	requireET1(t, err, RuleWSER4T1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("governance-act observation produced candidacy: %d entries", got)
	}
}

func TestRATE4DriftRoutingReauthorisationRefused(t *testing.T) {
	// A custom registry that re-routes a doctrine trigger's signal type
	// cannot re-authorise the trigger: production refuses (WS-E4-T1) and
	// verification records the drift as an architecture defect (AC-E4-9).
	rt := registryRuntime(t, driftRoutingRegistry(t), []family.HandlerContract{reevalContract()},
		reevalEmitter(reevalNomination(TriggerRE1, nil)))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeDerivedAssertionProduced, "sig-e4-drift")})
	requireET1(t, err, RuleWSER4T1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("re-authorised routing produced candidacy: %d entries", got)
	}
	verify := VerifyReEvaluation(rt)
	var drift bool
	for _, f := range verify.Findings {
		if f.Kind == family.KindArchitectureDefect && f.Rule == RuleWSER4T1 && f.Subject == TriggerRE1 {
			drift = true
		}
	}
	if !drift {
		t.Fatalf("verification recorded no routing-drift architecture defect: %+v", verify.Findings)
	}
}

func TestRATE4DriftPermissionUndershootRefused(t *testing.T) {
	// A custom registry that prohibits candidacy on F-4 undershoots the
	// doctrine permission of record: contract registration is refused and
	// verification records the undershoot as architecture defects
	// (WS-E4-P1, AC-E4-9).
	reg := driftPermissionRegistry(t)
	rt := mustRuntime(t,
		WithRegistry(reg),
		WithLedger(NewMemoryLedger(WithLedgerClock(evidenceClock()))),
		WithCandidateLedger(NewMemoryCandidateLedger(WithCandidateClock(evidenceClock()))),
	)
	if err := rt.Register(reevalContract(), reevalEmitter(reevalNomination(TriggerRE2, nil))); err == nil {
		t.Fatalf("a candidate-class handler was registered against a registry that prohibits F-4 candidacy")
	}
	verify := VerifyReEvaluation(rt)
	var undershoot int
	for _, f := range verify.Findings {
		if f.Kind == family.KindArchitectureDefect && f.Rule == RuleWSER4P1 {
			undershoot++
		}
	}
	if undershoot == 0 {
		t.Fatalf("verification recorded no permission-undershoot architecture defect: %+v", verify.Findings)
	}
	if defects := verify.Defects(); len(defects) == 0 {
		t.Fatalf("permission undershoot is not blocking")
	}
}
