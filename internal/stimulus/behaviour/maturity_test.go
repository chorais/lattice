package behaviour

// WS-E-5 Maturity Advancement Behaviour tests (commission
// AUTHORITY-ECOS-F-15-WS-E-5-COMMISSION-01 §9–§12): Golden RAT-E5-G1..G5,
// Dark RAT-E5-D1..D4, Failure RAT-E5-F1..F5, Integration RAT-E5-I1..I5,
// plus the evidence-model, single-nomination, self-source and doctrine-drift
// guards of the implementation.

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
)

// ————— WS-E-5 test fixtures —————

// maturityContract binds the commissioned maturity trigger across the F-4
// family. TypeEvidenceContradicted is additionally bound for the failure
// tests: a maturity nomination over a non-maturity signal type must be
// refused, never silently re-authorised (WS-E5-M1).
func maturityContract() family.HandlerContract {
	return family.HandlerContract{
		Name: "MATURITY-CANDIDATE", Class: family.ClassCandidateProducer, Families: []string{"F-4"},
		SignalTypes: []string{
			family.TypeMaturityEvidenceObserved,
			family.TypeEvidenceContradicted,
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

// maturityEvidence builds one lawful evidence item of a commissioned kind.
func maturityEvidence(kind, detail, source string, disconfirming bool) MaturityEvidence {
	return MaturityEvidence{Kind: kind, Detail: detail, Source: source, Disconfirming: disconfirming}
}

func usageEvidence() MaturityEvidence {
	return maturityEvidence(EvidenceUsageAccumulation, "usage accumulation observed across retrieval surface", "usage-surface-1", false)
}

func corroborationEvidence() MaturityEvidence {
	return maturityEvidence(EvidenceCorroboratingEvidence, "independent corroboration observed for the subject", "corroboration-surface-1", false)
}

func challengeEvidence() MaturityEvidence {
	return maturityEvidence(EvidenceReEvaluationHistory, "unresolved re-evaluation challenge recorded against the subject", "re-evaluation-surface-1", true)
}

// maturityNomination builds the commissioned might-increase nomination over
// the given evidence.
func maturityNomination(evidence ...MaturityEvidence) *MaturityNomination {
	return &MaturityNomination{Kind: MaturityMightHaveIncreased, Basis: "commissioned maturity posture", Evidence: evidence}
}

// maturityEmitter proposes Review candidacy carrying the given maturity
// nomination.
func maturityEmitter(n *MaturityNomination) *proposingHandler {
	return &proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
		return &CandidateProposal{
			Kind:        CandidateKindReview,
			Attribution: "maturity-surface-1",
			Rationale:   "commissioned maturity trigger",
			Maturity:    cloneMaturityNomination(n),
		}
	}}
}

// maturityEmitterByType proposes the nomination keyed by the delivered
// signal type — for batteries exercising the maturity trigger alongside a
// non-maturity type in one runtime.
func maturityEmitterByType(noms map[string]*MaturityNomination) *proposingHandler {
	return &proposingHandler{propose: func(signal stimulus.SignalEnvelope) *CandidateProposal {
		return &CandidateProposal{
			Kind:        CandidateKindReview,
			Attribution: "maturity-surface-1",
			Rationale:   "commissioned maturity trigger",
			Maturity:    cloneMaturityNomination(noms[signal.SignalType]),
		}
	}}
}

// maturityDriftRegistry reroutes MaturityEvidenceObserved from F-4 to F-2 —
// the re-authorisation direction doctrine must refuse (WS-E5-M1). F-2
// permits Candidate outcomes, so a drift contract re-homed to serve F-2
// still registers; only the dispatch-time routing check of record can
// refuse the re-authorisation.
func maturityDriftRegistry(t *testing.T) *family.Registry {
	t.Helper()
	reg := family.NewRegistry()
	for _, f := range family.AdoptedRegistry().Families() {
		switch f.ID {
		case "F-4":
			f.Types = withoutType(f.Types, family.TypeMaturityEvidenceObserved)
		case "F-2":
			f.Types = append(append([]string(nil), f.Types...), family.TypeMaturityEvidenceObserved)
		}
		if err := reg.Register(f); err != nil {
			t.Fatalf("drift registry refused family %s: %v", f.ID, err)
		}
	}
	return reg
}

// maturityDriftContract is the drift-scenario contract: the deployment
// re-homes the maturity candidate producer to also serve F-2, the family
// the drift registry routes the trigger's signal type to (WS-E5-M1 drift).
func maturityDriftContract() family.HandlerContract {
	c := maturityContract()
	c.Families = []string{"F-4", "F-2"}
	return c
}

// ————— Evidence model (WS-E-5-D1 doctrine of record) —————

func TestWSER5EvidenceModel(t *testing.T) {
	det := MaturityTrigger()
	if det.Trigger != TriggerMA1 || det.Stimulus != "Maturity Evidence Observed" {
		t.Fatalf("maturity trigger of record wrong: %+v", det)
	}
	if det.SignalType != family.TypeMaturityEvidenceObserved || det.FamilyID != "F-4" || det.Status != TriggerPermitted {
		t.Fatalf("maturity trigger determination wrong: %+v", det)
	}
	kinds := MaturityEvidenceKinds()
	want := []string{EvidenceUsageAccumulation, EvidenceCorroboratingEvidence, EvidenceStabilityDuration, EvidenceReEvaluationHistory, EvidenceGovernanceReviewHistory}
	if !reflect.DeepEqual(kinds, want) {
		t.Fatalf("evidence-kind catalogue of record wrong: %+v", kinds)
	}
	if !commissionedMaturityPosture(MaturityMightHaveIncreased) || commissionedMaturityPosture("MaturityHasIncreased") {
		t.Fatalf("posture of record wrong: only %s is commissioned (commission §5)", MaturityMightHaveIncreased)
	}
}

// ————— Golden tests (RAT-E5-G1..G5) —————

func TestRATE5G1UsageAccumulationProducesCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	records := dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-g1"))
	if len(records) != 1 || records[0].OutcomeClass != family.OutcomeCandidate {
		t.Fatalf("usage accumulation did not produce a candidate-class delivery: %+v", records)
	}
	c := soleCandidate(t, rt)
	if c.Family != FamilyReview || c.SignalType != family.TypeMaturityEvidenceObserved {
		t.Fatalf("maturity candidacy of record wrong: %+v", c)
	}
	if c.Maturity == nil || c.Maturity.Kind != MaturityMightHaveIncreased || len(c.Maturity.Evidence) != 1 {
		t.Fatalf("maturity nomination of record wrong: %+v", c.Maturity)
	}
	if c.Maturity.Evidence[0] != usageEvidence() {
		t.Fatalf("evidence of record not carried verbatim: %+v", c.Maturity.Evidence[0])
	}
	// RL-1 durable witness embedded from the transient triggering signal.
	if c.SignalID == "" || c.EventID == "" || c.Source == "" || len(c.Subjects) == 0 {
		t.Fatalf("maturity candidate lineage incomplete: %+v", c)
	}
}

func TestRATE5G2CorroborationProducesCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(corroborationEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-g2"))
	c := soleCandidate(t, rt)
	if c.Maturity == nil || len(c.Maturity.Evidence) != 1 || c.Maturity.Evidence[0].Kind != EvidenceCorroboratingEvidence {
		t.Fatalf("corroboration candidacy wrong: %+v", c.Maturity)
	}
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("corroboration candidate does not replay: %v", err)
	}
}

func TestRATE5G3ReplayReproducesCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence(), corroborationEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-g3"))
	c := soleCandidate(t, rt)
	replayed, err := ReplayCandidate(c)
	if err != nil {
		t.Fatalf("maturity candidate does not replay: %v", err)
	}
	if !reflect.DeepEqual(replayed, c) {
		t.Fatalf("replay is not an equivalent reconstruction:\n got %+v\nwant %+v", replayed, c)
	}
	// The replayed evidence collection is independently owned: mutating it
	// cannot alias the recorded candidate's evidence.
	replayed.Maturity.Evidence[0].Detail = "mutated"
	if c.Maturity.Evidence[0].Detail == "mutated" {
		t.Fatalf("replayed evidence aliases the recorded evidence slice")
	}
}

func TestRATE5G4AuditReconstructsCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-g4"))
	report := AuditMaturity(rt)
	if report.Candidates != 1 {
		t.Fatalf("audit holds %d candidates, want 1", report.Candidates)
	}
	if len(report.Triggers) != 1 || report.Triggers[0].Trigger != TriggerMA1 {
		t.Fatalf("audit carries the wrong trigger determination: %+v", report.Triggers)
	}
	if defects := report.Defects(); len(defects) != 0 {
		t.Fatalf("audit reconstruction carries defects: %+v", defects)
	}
	verify := VerifyMaturity(rt)
	if defects := verify.Defects(); len(defects) != 0 {
		t.Fatalf("verification carries defects: %+v", defects)
	}
	if len(verify.Disclosures()) < 2 {
		t.Fatalf("verification carries too few scope disclosures: %+v", verify.Disclosures())
	}
}

func TestRATE5G5GovernanceIntakeProduced(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-g5"))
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

// ————— Dark tests (RAT-E5-D1..D4) —————

func TestRATE5D1SparseEvidence(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-d1"))
	if got := len(rt.Candidates().Entries()); got != 1 {
		t.Fatalf("sparse evidence produced %d candidates, want 1", got)
	}
	// Sparsity is recorded, never resolved: a declared disclosure, not a
	// defect.
	report := AuditMaturity(rt)
	if defects := report.Defects(); len(defects) != 0 {
		t.Fatalf("sparse evidence audited as defective: %+v", defects)
	}
	var sparse bool
	for _, f := range report.Disclosures() {
		if f.Section == SectionMaturity && f.Rule == RuleWSER5M2 && strings.Contains(f.Detail, "sparse maturity evidence") {
			sparse = true
		}
	}
	if !sparse {
		t.Fatalf("sparse evidence produced no recorded disclosure: %+v", report.Disclosures())
	}
}

func TestRATE5D2ConflictingIndicators(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()},
		maturityEmitter(maturityNomination(usageEvidence(), challengeEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-d2"))
	c := soleCandidate(t, rt)
	if c.Maturity == nil || len(c.Maturity.Evidence) != 2 {
		t.Fatalf("conflicting-indicator candidacy wrong: %+v", c.Maturity)
	}
	// The conflict is recorded verbatim and unresolved — a declared
	// disclosure, never a runtime resolution and never a defect.
	report := AuditMaturity(rt)
	if defects := report.Defects(); len(defects) != 0 {
		t.Fatalf("conflicting indicators audited as defective: %+v", defects)
	}
	var conflict bool
	for _, f := range report.Disclosures() {
		if f.Section == SectionMaturity && f.Rule == RuleWSER5A1 && strings.Contains(f.Detail, "conflicting maturity indicators") && strings.Contains(f.Detail, "unresolved") {
			conflict = true
		}
	}
	if !conflict {
		t.Fatalf("conflicting indicators produced no recorded disclosure: %+v", report.Disclosures())
	}
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("conflicting-indicator candidate does not replay: %v", err)
	}
}

func TestRATE5D3HistoricalReplay(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence(), corroborationEvidence())))
	env := envelope(family.TypeMaturityEvidenceObserved, "sig-e5-d3")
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

func TestRATE5D4AlreadyUnderReview(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	env := envelope(family.TypeMaturityEvidenceObserved, "sig-e5-d4-a")
	env.EventID = "event-e5-d4"
	dispatchOne(t, rt, env)
	// A different signal over the same trigger (type, event, subjects):
	// the maturity candidacy already exists — the collapse is recorded.
	other := env
	other.SignalID = "sig-e5-d4-b"
	records := dispatchOne(t, rt, other)
	var suppressed bool
	for _, rec := range records {
		if rec.Disposition == DispositionCandidateSuppressed {
			suppressed = true
			if !strings.Contains(rec.Detail, "already under review") {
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

// ————— Failure tests (RAT-E5-F1..F5) —————

func TestRATE5F1MaturityWithoutEvidence(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination()))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeMaturityEvidenceObserved, "sig-e5-f1")})
	requireET1(t, err, RuleWSER5M2)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("evidence-free maturity produced candidacy: %d entries", got)
	}
}

func TestRATE5F2CandidateWithoutLineage(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-f2"))
	valid := soleCandidate(t, rt)
	ledger := rt.Candidates()
	noEvent := valid
	noEvent.EventID = ""
	if err := ledger.RecordCandidate(context.Background(), noEvent); err != nil {
		requireET1(t, err, "RL-1")
	} else {
		t.Fatalf("maturity candidate without Event Identity persisted")
	}
}

func TestRATE5F3CandidateSelfPromotes(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{
				Kind:        "Promote",
				Attribution: "maturity-surface-1",
				Maturity:    maturityNomination(usageEvidence()),
			}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeMaturityEvidenceObserved, "sig-e5-f3")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("self-promoting maturity produced candidacy: %d entries", got)
	}
}

func TestRATE5F4GovernanceMetadataInjected(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{
				Kind:        CandidateKindReview,
				Attribution: "maturity-surface-1",
				Metadata:    map[string]any{"governance-decision": "promote"},
				Maturity:    maturityNomination(usageEvidence()),
			}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeMaturityEvidenceObserved, "sig-e5-f4")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("governance-metadata maturity produced candidacy: %d entries", got)
	}
}

func TestRATE5F5ReplayFabricatesMaturity(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-f5"))
	c := soleCandidate(t, rt)

	// An uncommissioned posture: a "has increased" claim is not the
	// commissioned might-increase posture of record (commission §5).
	declared := c
	declared.Maturity = &MaturityNomination{Kind: "MaturityHasIncreased", Evidence: c.Maturity.Evidence}
	if _, err := ReplayCandidate(declared); err != nil {
		requireET1(t, err, RuleWSER5M1)
	} else {
		t.Fatalf("replay accepted an uncommissioned maturity posture")
	}

	// Lawful evidence expansion: replay validates the lawfulness of each
	// evidence item, not collection equality — every added item is lawful
	// and the identity of record is invariant to evidence content (RC-1),
	// so replay succeeds. Unlawful fabrications are refused below.
	fabricated := c
	fabricated.Maturity = maturityNomination(usageEvidence(), corroborationEvidence())
	if _, err := ReplayCandidate(fabricated); err != nil {
		t.Fatalf("replay refused a lawfully expanded evidence collection: %v", err)
	}

	// Stripped evidence: the recorded collection cannot shrink below the
	// evidence floor under replay — a nomination that loses its evidence
	// entirely is refused (WS-E5-M2).
	stripped := c
	stripped.Maturity = maturityNomination()
	if _, err := ReplayCandidate(stripped); err != nil {
		requireET1(t, err, RuleWSER5M2)
	} else {
		t.Fatalf("replay accepted a nomination stripped below the evidence floor")
	}

	// Self-sourced evidence: a fabricated item citing the producing handler
	// as its own source is refused (no self-authorising evidence source).
	selfSourced := c
	selfSourced.Maturity = maturityNomination(maturityEvidence(EvidenceStabilityDuration, "fabricated stability", family.TypeMaturityEvidenceObserved+"#1", false))
	if _, err := ReplayCandidate(selfSourced); err != nil {
		requireET1(t, err, RuleWSER5M2)
	} else {
		t.Fatalf("replay accepted self-sourced evidence")
	}

	// Fully lineage-consistent synthetic candidate whose evidence cites no
	// source at all: identity alone cannot legitimise the nomination.
	subjects := []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "e1"}}
	id := deriveCandidateID(FamilyReview, deriveTriggerDigest(family.TypeMaturityEvidenceObserved, "e-f5e", subjects))
	sourceless := ReviewCandidate{
		CandidateID: id, Family: FamilyReview, Status: CandidateStatusGovernanceIntake,
		SignalID: "s-f5e", EventID: "e-f5e", Source: stimulus.SourceHistorical,
		Subjects:      subjects,
		SignalType:    family.TypeMaturityEvidenceObserved,
		TriggerDigest: deriveTriggerDigest(family.TypeMaturityEvidenceObserved, "e-f5e", subjects),
		Attribution:   "maturity-surface-1",
		Handler:       family.TypeMaturityEvidenceObserved + "#1",
		Maturity:      maturityNomination(maturityEvidence(EvidenceUsageAccumulation, "usage observed", "  ", false)),
		GovernanceIntake: GovernanceIntake{
			IntakeID: deriveIntakeID(id), CandidateID: id, Disposition: IntakeDispositionRecorded,
		},
	}
	if _, err := ReplayCandidate(sourceless); err != nil {
		requireET1(t, err, RuleWSER5M2)
	} else {
		t.Fatalf("replay accepted sourceless evidence")
	}
}

// ————— Integration tests (RAT-E5-I1..I5) —————

func TestRATE5I1StimulusSignalHandlerCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	env := envelope(family.TypeMaturityEvidenceObserved, "sig-e5-i1")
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

func TestRATE5I2CandidateGovernanceIntake(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(corroborationEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-i2"))
	c := soleCandidate(t, rt)
	if c.Status != CandidateStatusGovernanceIntake || c.GovernanceIntake.Disposition != IntakeDispositionRecorded {
		t.Fatalf("governance intake of record wrong: %+v", c)
	}
}

func TestRATE5I3ReplayCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence(), corroborationEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-i3"))
	c := soleCandidate(t, rt)
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("maturity candidate does not replay: %v", err)
	}
}

func TestRATE5I4AuditCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-i4"))
	report := AuditMaturity(rt)
	if report.Candidates != 1 || len(report.Defects()) != 0 {
		t.Fatalf("maturity audit wrong: %+v findings", report.Defects())
	}
}

func TestRATE5I5EvolutionConsumptionBoundary(t *testing.T) {
	// Boundary verification only: candidacy is the farthest the runtime
	// reaches. No promotion path exists — the ledger refuses any state
	// beyond governance intake, even for commissioned maturity nominations
	// (RC-3; commission §13 automatic failure conditions).
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-i5"))
	valid := soleCandidate(t, rt)
	ledger := rt.Candidates()

	promoted := valid
	promoted.Status = "Promoted"
	if err := ledger.RecordCandidate(context.Background(), promoted); err != nil {
		requireET1(t, err, "RC-3")
	} else {
		t.Fatalf("the ledger accepted a promotion state for a maturity candidate")
	}

	decided := valid
	decided.GovernanceIntake.Disposition = "Mature"
	if err := ledger.RecordCandidate(context.Background(), decided); err != nil {
		requireET1(t, err, "RC-3")
	} else {
		t.Fatalf("the ledger accepted a maturity determination disposition")
	}
}

// ————— Guards: commission §5/§6 discipline and readiness —————

func TestWSER5GuardSingleNominationPerProposal(t *testing.T) {
	// A proposal may carry at most one commissioned nomination: the
	// re-evaluation and maturity postures are distinct behavioural branches,
	// never a combined claim (WS-E5-M1).
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{
				Kind:         CandidateKindReview,
				Attribution:  "maturity-surface-1",
				ReEvaluation: reevalNomination(TriggerRE2, nil),
				Maturity:     maturityNomination(usageEvidence()),
			}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeMaturityEvidenceObserved, "sig-e5-both")})
	requireET1(t, err, RuleWSER5M1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("combined-nomination proposal produced candidacy: %d entries", got)
	}
}

func TestWSER5GuardMaturityTypeExclusivity(t *testing.T) {
	// The maturity trigger of record routes only via
	// TypeMaturityEvidenceObserved: a maturity nomination over any other
	// signal type is refused (WS-E5-M1) — never silently re-authorised.
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitterByType(map[string]*MaturityNomination{
		family.TypeMaturityEvidenceObserved: maturityNomination(usageEvidence()),
		family.TypeEvidenceContradicted:     maturityNomination(usageEvidence()),
	}))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeEvidenceContradicted, "sig-e5-type")})
	requireET1(t, err, RuleWSER5M1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("maturity nomination over a non-maturity type produced candidacy: %d entries", got)
	}
}

func TestWSER5GuardNoSelfAuthorisingSource(t *testing.T) {
	// No evidence source is self-authorising (commission §6): an evidence
	// item citing the producing handler's own delivery identity is refused
	// at production and at replay (WS-E5-M2).
	selfSource := family.TypeMaturityEvidenceObserved + "#1"
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()},
		maturityEmitter(maturityNomination(maturityEvidence(EvidenceUsageAccumulation, "self-cited usage", selfSource, false))))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeMaturityEvidenceObserved, "sig-e5-self")})
	requireET1(t, err, RuleWSER5M2)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("self-sourced evidence produced candidacy: %d entries", got)
	}
}

func TestWSER5GuardUnknownEvidenceKindRefused(t *testing.T) {
	// The evidence vocabulary is closed over ME-1..ME-5 (commission §6): an
	// unknown kind is refused (WS-E5-M2).
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()},
		maturityEmitter(maturityNomination(maturityEvidence("ME-9", "uncommissioned evidence", "external-surface-1", false))))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeMaturityEvidenceObserved, "sig-e5-kind")})
	requireET1(t, err, RuleWSER5M2)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("unknown evidence kind produced candidacy: %d entries", got)
	}
}

func TestWSER5ReadinessGates(t *testing.T) {
	// The maturity readiness report (WS-E-5-D6) derives the five
	// acceptance gates of the commission deterministically: a clean runtime
	// with observed candidates is READY on every gate.
	rt := candidateRuntime(t, []family.HandlerContract{maturityContract()}, maturityEmitter(maturityNomination(usageEvidence())))
	dispatchOne(t, rt, envelope(family.TypeMaturityEvidenceObserved, "sig-e5-ready"))
	ready := ReadinessMaturity(rt)
	if len(ready.Gates) != 5 {
		t.Fatalf("readiness carries %d gates, want 5", len(ready.Gates))
	}
	for i, g := range ready.Gates {
		wantGate := []string{"A", "B", "C", "D", "E"}[i]
		wantName := []string{"Maturity Evidence", "Maturity Candidate Production", "Governance Intake", "Replay", "Governance Separation"}[i]
		if g.Gate != wantGate || g.Name != wantName {
			t.Fatalf("gate %d of record wrong: %+v", i, g)
		}
		if g.Status != "READY" {
			t.Fatalf("gate %s (%s) not READY on a clean runtime: %s — %s", g.Gate, g.Name, g.Status, g.Basis)
		}
		if ready.Candidates != 1 {
			t.Fatalf("readiness observed %d candidates, want 1", ready.Candidates)
		}
	}
	if defects := ready.Defects(); len(defects) != 0 {
		t.Fatalf("readiness carries defects on a clean runtime: %+v", defects)
	}
}

func TestWSER5DriftRoutingReauthorisationRefused(t *testing.T) {
	// A custom registry that re-routes the maturity trigger's signal type
	// cannot re-authorise the trigger: production refuses (WS-E5-M1) and
	// verification records the drift as an architecture defect.
	rt := registryRuntime(t, maturityDriftRegistry(t), []family.HandlerContract{maturityDriftContract()},
		maturityEmitter(maturityNomination(usageEvidence())))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeMaturityEvidenceObserved, "sig-e5-drift")})
	requireET1(t, err, RuleWSER5M1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("re-authorised routing produced candidacy: %d entries", got)
	}
	verify := VerifyMaturity(rt)
	var drift bool
	for _, f := range verify.Findings {
		if f.Kind == family.KindArchitectureDefect && f.Rule == RuleWSER5M1 && f.Subject == TriggerMA1 {
			drift = true
		}
	}
	if !drift {
		t.Fatalf("verification recorded no routing-drift architecture defect: %+v", verify.Findings)
	}
}

func TestWSER5DriftPermissionUndershootRefused(t *testing.T) {
	// A custom registry that prohibits candidacy on F-4 undershoots the
	// doctrine permission of record: contract registration is refused and
	// verification records the undershoot as architecture defects
	// (WS-E5-M3).
	reg := driftPermissionRegistry(t)
	rt := mustRuntime(t,
		WithRegistry(reg),
		WithLedger(NewMemoryLedger(WithLedgerClock(evidenceClock()))),
		WithCandidateLedger(NewMemoryCandidateLedger(WithCandidateClock(evidenceClock()))),
	)
	if err := rt.Register(maturityContract(), maturityEmitter(maturityNomination(usageEvidence()))); err == nil {
		t.Fatalf("a candidate-class handler was registered against a registry that prohibits F-4 candidacy")
	}
	verify := VerifyMaturity(rt)
	var undershoot int
	for _, f := range verify.Findings {
		if f.Kind == family.KindArchitectureDefect && f.Rule == RuleWSER5M3 {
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
