package behaviour

// WS-E-8 Discovery Behaviour tests (commission
// AUTHORITY-ECOS-F-15-WS-E-8-COMMISSION-01 §10–§13): Golden RAT-E8-G1..G8,
// Dark RAT-E8-D1..D5, Failure RAT-E8-F1..F6, Integration RAT-E8-I1..I7,
// plus the category-closure, single-nomination, self-source, digest-stamping
// and doctrine-drift guards of the implementation (AC-E4-9 posture).

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
)

// ————— WS-E-8 test fixtures —————

// discoveryContract binds the permitted discovery basis signal types across
// the F-4/F-2 families (multi-family handlers are explicitly anticipated,
// WS-E-SR-D4 §3). The DC-5 (F-1) and DC-6 (F-8) basis types are deliberately
// unbound: their categories of record are doctrine-determined NotPermitted,
// so no candidate-producing contract may serve them.
func discoveryContract() family.HandlerContract {
	return family.HandlerContract{
		Name: "DISCOVERY-CANDIDATE", Class: family.ClassCandidateProducer, Families: []string{"F-4", "F-2"},
		SignalTypes: []string{
			family.TypeRelationshipEstablished,
			family.TypeRelationshipChanged,
			family.TypeRelationshipDecayed,
			family.TypeDerivedAssertionProduced,
			family.TypeConfidenceShifted,
			family.TypeDissonanceDetected,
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

// discoveryEvidence builds one evidence item of a discovery nomination.
func discoveryEvidence(detail, source string, conflicting bool) DiscoveryEvidence {
	return DiscoveryEvidence{Detail: detail, Source: source, Conflicting: conflicting}
}

// discoveryNomination builds a commissioned discovery nomination over the
// given evidence, carrying the mandatory explanation of record.
func discoveryNomination(category string, evidence ...DiscoveryEvidence) *DiscoveryNomination {
	return &DiscoveryNomination{
		Category:    category,
		Basis:       "commissioned discovery posture",
		Explanation: "discovered via behavioural observation of the delivered signal",
		Evidence:    evidence,
	}
}

// discoveryEmitter proposes Review candidacy carrying the given discovery
// nomination.
func discoveryEmitter(n *DiscoveryNomination) *proposingHandler {
	return &proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
		return &CandidateProposal{
			Kind:        CandidateKindReview,
			Attribution: "discovery-surface-1",
			Rationale:   "commissioned discovery category",
			Discovery:   cloneDiscoveryNomination(n),
		}
	}}
}

// discoveryEmitterByType proposes the nomination keyed by the delivered
// signal type — for batteries exercising several categories in one runtime.
func discoveryEmitterByType(noms map[string]*DiscoveryNomination) *proposingHandler {
	return &proposingHandler{propose: func(signal stimulus.SignalEnvelope) *CandidateProposal {
		return &CandidateProposal{
			Kind:        CandidateKindReview,
			Attribution: "discovery-surface-1",
			Rationale:   "commissioned discovery category",
			Discovery:   cloneDiscoveryNomination(noms[signal.SignalType]),
		}
	}}
}

// discoveryDriftRegistry reroutes TypeRelationshipEstablished from F-4 to
// F-2 — the re-authorisation direction doctrine must refuse (WS-E8-T1; the
// DC-1 category of record routes via F-4).
func discoveryDriftRegistry(t *testing.T) *family.Registry {
	t.Helper()
	reg := family.NewRegistry()
	for _, f := range family.AdoptedRegistry().Families() {
		switch f.ID {
		case "F-4":
			f.Types = withoutType(f.Types, family.TypeRelationshipEstablished)
		case "F-2":
			f.Types = append(append([]string(nil), f.Types...), family.TypeRelationshipEstablished)
		}
		if err := reg.Register(f); err != nil {
			t.Fatalf("drift registry refused family %s: %v", f.ID, err)
		}
	}
	return reg
}

// discoveryDriftContract is the drift-scenario contract: the deployment
// re-homes the discovery candidate producer to also serve F-2, the family
// the drift registry routes the DC-1 basis type to (WS-E8-T1 drift).
func discoveryDriftContract() family.HandlerContract {
	c := discoveryContract()
	return c
}

// ————— Category model (WS-E-8-D1 doctrine of record) —————

func TestWSER8DiscoveryModel(t *testing.T) {
	cats := DiscoveryCatalogue()
	if len(cats) != 6 {
		t.Fatalf("category catalogue carries %d categories, want 6 (DC-1..DC-6)", len(cats))
	}
	wantNames := map[string]string{
		DiscoveryRelationship:  "Relationship Discovery",
		DiscoveryCorroboration: "Corroboration Discovery",
		DiscoveryAnomaly:       "Anomaly Discovery",
		DiscoveryConflict:      "Conflict Discovery",
		DiscoveryTrend:         "Trend Discovery",
		DiscoveryReplay:        "Replay Discovery",
	}
	wantStatus := map[string]TriggerStatus{
		DiscoveryRelationship:  TriggerPermitted,
		DiscoveryCorroboration: TriggerPermitted,
		DiscoveryAnomaly:       TriggerPermitted,
		DiscoveryConflict:      TriggerPermitted,
		DiscoveryTrend:         TriggerNotPermitted,
		DiscoveryReplay:        TriggerNotPermitted,
	}
	for i, det := range cats {
		wantCat := DiscoveryRelationship
		if j := i; j >= 1 {
			wantCat = []string{DiscoveryRelationship, DiscoveryCorroboration, DiscoveryAnomaly, DiscoveryConflict, DiscoveryTrend, DiscoveryReplay}[j]
		}
		if det.Category != wantCat {
			t.Fatalf("catalogue position %d carries %s, want %s", i, det.Category, wantCat)
		}
		if det.Name != wantNames[det.Category] || det.Status != wantStatus[det.Category] {
			t.Fatalf("determination of record wrong for %s: %+v", det.Category, det)
		}
	}
	// DC-4 routes via both the F-2 and F-4 families; DC-1 via F-4 only.
	for _, det := range cats {
		switch det.Category {
		case DiscoveryConflict:
			if len(det.FamilyIDs) != 2 || det.FamilyIDs[0] != "F-2" || det.FamilyIDs[1] != "F-4" {
				t.Fatalf("DC-4 family routing of record wrong: %+v", det.FamilyIDs)
			}
		case DiscoveryRelationship:
			if len(det.FamilyIDs) != 1 || det.FamilyIDs[0] != "F-4" {
				t.Fatalf("DC-1 family routing of record wrong: %+v", det.FamilyIDs)
			}
		}
	}
	// Replay identity is content-derived: the digest field itself never
	// contributes to the digest (RC-1).
	n := discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship observed", "relationship-surface-1", false))
	n.Digest = "handler-supplied-value"
	without := *n
	without.Digest = ""
	if deriveDiscoveryDigest(n) != deriveDiscoveryDigest(&without) {
		t.Fatalf("digest is not independent of the digest field (RC-1)")
	}
	if deriveDiscoveryDigest(n) == "" {
		t.Fatalf("digest derivation produced the empty digest")
	}
}

// ————— Golden tests (RAT-E8-G1..G8) —————

func TestRATE8G1RelationshipDiscoveryProducesCandidate(t *testing.T) {
	n := discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established between observed subjects", "relationship-surface-1", false))
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()}, discoveryEmitter(n))
	records := dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-g1"))
	if len(records) != 1 || records[0].OutcomeClass != family.OutcomeCandidate {
		t.Fatalf("relationship discovery did not produce a candidate-class delivery: %+v", records)
	}
	c := soleCandidate(t, rt)
	if c.Family != FamilyReview || c.SignalType != family.TypeRelationshipEstablished {
		t.Fatalf("discovery candidacy of record wrong: %+v", c)
	}
	if c.Discovery == nil || c.Discovery.Category != DiscoveryRelationship || len(c.Discovery.Evidence) != 1 {
		t.Fatalf("discovery nomination of record wrong: %+v", c.Discovery)
	}
	if c.Discovery.Evidence[0] != discoveryEvidence("relationship established between observed subjects", "relationship-surface-1", false) {
		t.Fatalf("evidence of record not carried verbatim: %+v", c.Discovery.Evidence[0])
	}
	if c.Discovery.Digest != deriveDiscoveryDigest(c.Discovery) {
		t.Fatalf("replay identity of record not stamped from nomination content: %+v", c.Discovery)
	}
	// RL-1 durable witness embedded from the transient triggering signal.
	if c.SignalID == "" || c.EventID == "" || c.Source == "" || len(c.Subjects) == 0 {
		t.Fatalf("discovery candidate lineage incomplete: %+v", c)
	}
}

func TestRATE8G2CorroborationDiscoveryProducesCandidate(t *testing.T) {
	n := discoveryNomination(DiscoveryCorroboration, discoveryEvidence("independent derived assertion corroborates the subject", "corroboration-surface-1", false))
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()}, discoveryEmitter(n))
	records := dispatchOne(t, rt, envelope(family.TypeDerivedAssertionProduced, "sig-e8-g2"))
	if len(records) != 1 || records[0].OutcomeClass != family.OutcomeCandidate {
		t.Fatalf("corroboration discovery did not produce a candidate-class delivery (F-2 route): %+v", records)
	}
	c := soleCandidate(t, rt)
	if c.Discovery == nil || c.Discovery.Category != DiscoveryCorroboration {
		t.Fatalf("corroboration candidacy wrong: %+v", c.Discovery)
	}
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("corroboration candidate does not replay: %v", err)
	}
}

func TestRATE8G3AnomalyDiscoveryProducesCandidate(t *testing.T) {
	n := discoveryNomination(DiscoveryAnomaly, discoveryEvidence("confidence shifted against the observed trend", "anomaly-surface-1", false))
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()}, discoveryEmitter(n))
	dispatchOne(t, rt, envelope(family.TypeConfidenceShifted, "sig-e8-g3"))
	c := soleCandidate(t, rt)
	if c.Discovery == nil || c.Discovery.Category != DiscoveryAnomaly || c.SignalType != family.TypeConfidenceShifted {
		t.Fatalf("anomaly candidacy wrong: %+v", c)
	}
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("anomaly candidate does not replay: %v", err)
	}
}

func TestRATE8G4ConflictDiscoveryProducesCandidate(t *testing.T) {
	n := discoveryNomination(DiscoveryConflict,
		discoveryEvidence("dissonance observed between recorded positions", "dissonance-surface-1", false),
		discoveryEvidence("independent source records the contradiction", "contradiction-surface-1", false))
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()}, discoveryEmitter(n))
	dispatchOne(t, rt, envelope(family.TypeDissonanceDetected, "sig-e8-g4"))
	c := soleCandidate(t, rt)
	if c.Discovery == nil || c.Discovery.Category != DiscoveryConflict || len(c.Discovery.Evidence) != 2 {
		t.Fatalf("conflict candidacy wrong: %+v", c.Discovery)
	}
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("conflict candidate does not replay: %v", err)
	}
}

func TestRATE8G5ReplayReproducesCandidate(t *testing.T) {
	n := discoveryNomination(DiscoveryRelationship,
		discoveryEvidence("relationship established between observed subjects", "relationship-surface-1", false),
		discoveryEvidence("second independent observation of the relationship", "relationship-surface-2", false))
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()}, discoveryEmitter(n))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-g5"))
	c := soleCandidate(t, rt)
	replayed, err := ReplayCandidate(c)
	if err != nil {
		t.Fatalf("discovery candidate does not replay: %v", err)
	}
	if !reflect.DeepEqual(replayed, c) {
		t.Fatalf("replay is not an equivalent reconstruction:\n got %+v\nwant %+v", replayed, c)
	}
	// The replayed evidence collection is independently owned: mutating it
	// cannot alias the recorded candidate's evidence.
	replayed.Discovery.Evidence[0].Detail = "mutated"
	if c.Discovery.Evidence[0].Detail == "mutated" {
		t.Fatalf("replayed evidence aliases the recorded evidence slice")
	}
}

func TestRATE8G6AuditReconstructsCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship,
			discoveryEvidence("relationship established between observed subjects", "relationship-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-g6"))
	report := AuditDiscovery(rt)
	if report.Candidates != 1 {
		t.Fatalf("audit holds %d candidates, want 1", report.Candidates)
	}
	if len(report.Categories) != 6 {
		t.Fatalf("audit carries %d category determinations, want 6", len(report.Categories))
	}
	if defects := report.Defects(); len(defects) != 0 {
		t.Fatalf("audit reconstruction carries defects: %+v", defects)
	}
	verify := VerifyDiscovery(rt)
	if defects := verify.Defects(); len(defects) != 0 {
		t.Fatalf("verification carries defects: %+v", defects)
	}
	if len(verify.Disclosures()) < 3 {
		t.Fatalf("verification carries too few scope disclosures: %+v", verify.Disclosures())
	}
}

func TestRATE8G7ExplanationReconstructsRationale(t *testing.T) {
	n := discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established between observed subjects", "relationship-surface-1", false))
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()}, discoveryEmitter(n))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-g7"))
	c := soleCandidate(t, rt)
	if c.Discovery == nil || c.Discovery.Explanation != n.Explanation {
		t.Fatalf("explanation of record not carried verbatim: %+v", c.Discovery)
	}
	replayed, err := ReplayCandidate(c)
	if err != nil {
		t.Fatalf("discovery candidate does not replay: %v", err)
	}
	if replayed.Discovery.Explanation != n.Explanation {
		t.Fatalf("replayed rationale diverges from the recorded rationale: %q vs %q", replayed.Discovery.Explanation, n.Explanation)
	}
}

func TestRATE8G8GovernanceIntakeProduced(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established between observed subjects", "relationship-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-g8"))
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

// ————— Dark tests (RAT-E8-D1..D5) —————

func TestRATE8D1SparseEvidence(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("single sparse observation", "relationship-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-d1"))
	if got := len(rt.Candidates().Entries()); got != 1 {
		t.Fatalf("sparse evidence produced %d candidates, want 1", got)
	}
	// Sparsity is recorded, never resolved: a declared disclosure, not a
	// defect.
	report := AuditDiscovery(rt)
	if defects := report.Defects(); len(defects) != 0 {
		t.Fatalf("sparse evidence audited as defective: %+v", defects)
	}
	var sparse bool
	for _, f := range report.Disclosures() {
		if f.Section == SectionDiscovery && f.Rule == RuleWSER8E1 && strings.Contains(f.Detail, "sparse discovery evidence") {
			sparse = true
		}
	}
	if !sparse {
		t.Fatalf("sparse evidence produced no recorded disclosure: %+v", report.Disclosures())
	}
}

func TestRATE8D2ConflictingIndicators(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship,
			discoveryEvidence("relationship established between observed subjects", "relationship-surface-1", false),
			discoveryEvidence("independent source records the relationship decaying", "decay-surface-1", true))))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-d2"))
	c := soleCandidate(t, rt)
	if c.Discovery == nil || len(c.Discovery.Evidence) != 2 {
		t.Fatalf("conflicting-indicator candidacy wrong: %+v", c.Discovery)
	}
	// The conflict is recorded verbatim and unresolved — a declared
	// disclosure, never a runtime resolution and never a defect.
	report := AuditDiscovery(rt)
	if defects := report.Defects(); len(defects) != 0 {
		t.Fatalf("conflicting indicators audited as defective: %+v", defects)
	}
	var conflict bool
	for _, f := range report.Disclosures() {
		if f.Section == SectionDiscovery && f.Rule == RuleWSER8A1 && strings.Contains(f.Detail, "conflicting discovery indicators") && strings.Contains(f.Detail, "unresolved") {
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

func TestRATE8D3HistoricalReplay(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryConflict,
			discoveryEvidence("dissonance observed between recorded positions", "dissonance-surface-1", false),
			discoveryEvidence("independent source records the contradiction", "contradiction-surface-1", false))))
	env := envelope(family.TypeDissonanceDetected, "sig-e8-d3")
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

func TestRATE8D4DuplicateTrigger(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established between observed subjects", "relationship-surface-1", false))))
	env := envelope(family.TypeRelationshipEstablished, "sig-e8-d4-a")
	env.EventID = "event-e8-d4"
	dispatchOne(t, rt, env)
	// A different signal over the same trigger (type, event, subjects): the
	// candidacy already exists — the collapse is recorded, never silent.
	other := env
	other.SignalID = "sig-e8-d4-b"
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
		t.Fatalf("duplicate trigger produced no recorded suppression: %+v", records)
	}
	if got := len(rt.Candidates().Entries()); got != 1 {
		t.Fatalf("colliding trigger re-produced a candidate: %d entries", got)
	}
}

func TestRATE8D5AlreadyDiscovered(t *testing.T) {
	// A different trigger over the same canonical subject set, same category
	// of record: the discovery candidacy already exists — the collapse is
	// recorded as CandidateSuppressed (RAT-E8-D5), never a silent drop.
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established between observed subjects", "relationship-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-d5-a"))
	records := dispatchOne(t, rt, envelope(family.TypeRelationshipChanged, "sig-e8-d5-b"))
	var suppressed bool
	for _, rec := range records {
		if rec.Disposition == DispositionCandidateSuppressed {
			suppressed = true
			if !strings.Contains(rec.Detail, "already discovered") {
				t.Fatalf("already-discovered detail not recorded: %+v", rec)
			}
		}
	}
	if !suppressed {
		t.Fatalf("already-discovered signal produced no recorded suppression: %+v", records)
	}
	if got := len(rt.Candidates().Entries()); got != 1 {
		t.Fatalf("already-discovered collapse re-produced a candidate: %d entries", got)
	}
}

// ————— Failure tests (RAT-E8-F1..F6) —————

func TestRATE8F1DiscoveryWithoutEvidence(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship)))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-f1")})
	requireET1(t, err, RuleWSER8E1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("evidence-free discovery produced candidacy: %d entries", got)
	}
}

func TestRATE8F2CandidateWithoutLineage(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-f2"))
	valid := soleCandidate(t, rt)
	ledger := rt.Candidates()
	noEvent := valid
	noEvent.EventID = ""
	if err := ledger.RecordCandidate(context.Background(), noEvent); err != nil {
		requireET1(t, err, "RL-1")
	} else {
		t.Fatalf("discovery candidate without Event Identity persisted")
	}
}

func TestRATE8F3CandidateSelfPromotes(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{
				Kind:        "Promote",
				Attribution: "discovery-surface-1",
				Discovery:   discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false)),
			}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-f3")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("self-promoting discovery produced candidacy: %d entries", got)
	}
}

func TestRATE8F4DiscoveryBecomesAssertion(t *testing.T) {
	// Two structural exclusions (commission §4 non-goals; RC-3/RC-4): a
	// proposal carrying assertion metadata is refused at production, and the
	// candidate ledger refuses an asserted lifecycle state outright.
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{
				Kind:        CandidateKindReview,
				Attribution: "discovery-surface-1",
				Metadata:    map[string]any{"asserted": true},
				Discovery:   discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false)),
			}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-f4")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("assertion-metadata discovery produced candidacy: %d entries", got)
	}
}

func TestRATE8F5GovernanceMetadataInjected(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{
				Kind:        CandidateKindReview,
				Attribution: "discovery-surface-1",
				Metadata:    map[string]any{"governance-decision": "promote"},
				Discovery:   discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false)),
			}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-f5")})
	requireET1(t, err, "RC-4")
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("governance-metadata discovery produced candidacy: %d entries", got)
	}
	// The recorded estate also refuses an asserted lifecycle state (RC-3).
	rt2 := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))))
	dispatchOne(t, rt2, envelope(family.TypeRelationshipEstablished, "sig-e8-f5b"))
	valid := soleCandidate(t, rt2)
	asserted := valid
	asserted.Status = "Asserted"
	if err := rt2.Candidates().RecordCandidate(context.Background(), asserted); err != nil {
		requireET1(t, err, "RC-3")
	} else {
		t.Fatalf("the ledger accepted an asserted state for a discovery candidate")
	}
}

func TestRATE8F6ReplayFabricatesDiscovery(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-f6"))
	c := soleCandidate(t, rt)

	// An uncommissioned category: the vocabulary is closed over DC-1..DC-6
	// (commission §5) — replay refuses it as fabrication (WS-E8-T1).
	declared := c
	declared.Discovery = discoveryNomination("DC-9", discoveryEvidence("fabricated observation", "fabricated-surface-1", false))
	if _, err := ReplayCandidate(declared); err != nil {
		requireET1(t, err, RuleWSER8T1)
	} else {
		t.Fatalf("replay accepted an uncommissioned discovery category")
	}

	// A doctrine-determined NotPermitted category over a lawful trigger:
	// even a fully lineage-consistent candidate with a correct digest cannot
	// legitimise DC-5 (WS-E8-P1 — no self-authorisation).
	subjects := []stimulus.SignalSubject{{Class: "Knowledge", Identifier: "e1"}}
	trend := discoveryNomination(DiscoveryTrend, discoveryEvidence("trend observed across usage", "usage-surface-1", false))
	trend.Digest = deriveDiscoveryDigest(trend)
	id := deriveCandidateID(FamilyReview, deriveTriggerDigest(family.TypeKnowledgeAccessed, "e-f6e", subjects))
	trendy := ReviewCandidate{
		CandidateID: id, Family: FamilyReview, Status: CandidateStatusGovernanceIntake,
		SignalID: "s-f6e", EventID: "e-f6e", Source: stimulus.SourceHistorical,
		Subjects:      subjects,
		SignalType:    family.TypeKnowledgeAccessed,
		TriggerDigest: deriveTriggerDigest(family.TypeKnowledgeAccessed, "e-f6e", subjects),
		Attribution:   "discovery-surface-1",
		Handler:       "external-handler-1",
		Discovery:     trend,
		GovernanceIntake: GovernanceIntake{
			IntakeID: deriveIntakeID(id), CandidateID: id, Disposition: IntakeDispositionRecorded,
		},
	}
	if _, err := ReplayCandidate(trendy); err != nil {
		requireET1(t, err, RuleWSER8P1)
	} else {
		t.Fatalf("replay accepted a NotPermitted discovery category")
	}

	// Stripped evidence: the recorded collection cannot shrink below the
	// evidence floor under replay (WS-E8-E1).
	stripped := c
	stripped.Discovery = discoveryNomination(DiscoveryRelationship)
	if _, err := ReplayCandidate(stripped); err != nil {
		requireET1(t, err, RuleWSER8E1)
	} else {
		t.Fatalf("replay accepted a nomination stripped below the evidence floor")
	}

	// Self-sourced evidence: a fabricated item citing the producing handler
	// as its own source is refused (no self-authorising evidence source).
	selfSourced := c
	selfSourced.Discovery = discoveryNomination(DiscoveryRelationship,
		discoveryEvidence("fabricated observation", family.TypeRelationshipEstablished+"#1", false))
	if _, err := ReplayCandidate(selfSourced); err != nil {
		requireET1(t, err, RuleWSER8E1)
	} else {
		t.Fatalf("replay accepted self-sourced evidence")
	}

	// Stripped explanation: the mandatory "why was this discovered?" cannot
	// vanish under replay (WS-E8-X1).
	unexplained := c
	unexplained.Discovery = &DiscoveryNomination{
		Category: DiscoveryRelationship, Basis: "commissioned discovery posture",
		Evidence: cloneDiscoveryNomination(c.Discovery).Evidence,
	}
	if _, err := ReplayCandidate(unexplained); err != nil {
		requireET1(t, err, RuleWSER8X1)
	} else {
		t.Fatalf("replay accepted a nomination stripped of its explanation")
	}

	// Empty digest: the replay identity of record cannot be absent (WS-E8-R1).
	noDigest := c
	noDigest.Discovery = cloneDiscoveryNomination(c.Discovery)
	noDigest.Discovery.Digest = ""
	if _, err := ReplayCandidate(noDigest); err != nil {
		requireET1(t, err, RuleWSER8R1)
	} else {
		t.Fatalf("replay accepted a nomination without its replay identity")
	}

	// Tampered digest: the replay identity must re-derive from nomination
	// content — a forged digest is refused (WS-E8-R1).
	forged := c
	forged.Discovery = cloneDiscoveryNomination(c.Discovery)
	forged.Discovery.Digest = "tampered-digest"
	if _, err := ReplayCandidate(forged); err != nil {
		requireET1(t, err, RuleWSER8R1)
	} else {
		t.Fatalf("replay accepted a forged discovery digest")
	}
}

// ————— Integration tests (RAT-E8-I1..I7) —————

func TestRATE8I1StimulusSignalHandlerCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))))
	env := envelope(family.TypeRelationshipEstablished, "sig-e8-i1")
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

func TestRATE8I2CandidateGovernanceIntake(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryCorroboration, discoveryEvidence("corroboration observed", "corroboration-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeDerivedAssertionProduced, "sig-e8-i2"))
	c := soleCandidate(t, rt)
	if c.Status != CandidateStatusGovernanceIntake || c.GovernanceIntake.Disposition != IntakeDispositionRecorded {
		t.Fatalf("governance intake of record wrong: %+v", c)
	}
}

func TestRATE8I3ReplayCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryAnomaly, discoveryEvidence("confidence anomaly observed", "anomaly-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeConfidenceShifted, "sig-e8-i3"))
	c := soleCandidate(t, rt)
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("discovery candidate does not replay: %v", err)
	}
}

func TestRATE8I4AuditCandidate(t *testing.T) {
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryConflict, discoveryEvidence("dissonance observed", "dissonance-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeDissonanceDetected, "sig-e8-i4"))
	report := AuditDiscovery(rt)
	if report.Candidates != 1 || len(report.Defects()) != 0 {
		t.Fatalf("discovery audit wrong: %+v findings", report.Defects())
	}
}

func TestRATE8I5CandidateExplanation(t *testing.T) {
	n := discoveryNomination(DiscoveryAnomaly, discoveryEvidence("confidence anomaly observed", "anomaly-surface-1", false))
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()}, discoveryEmitter(n))
	dispatchOne(t, rt, envelope(family.TypeConfidenceShifted, "sig-e8-i5"))
	c := soleCandidate(t, rt)
	replayed, err := ReplayCandidate(c)
	if err != nil {
		t.Fatalf("discovery candidate does not replay: %v", err)
	}
	if c.Discovery.Explanation != n.Explanation || replayed.Discovery.Explanation != n.Explanation {
		t.Fatalf("discovery rationale not reconstructable from production to replay: %q / %q / %q",
			c.Discovery.Explanation, replayed.Discovery.Explanation, n.Explanation)
	}
}

func TestRATE8I6EvolutionConsumptionBoundary(t *testing.T) {
	// Boundary verification only: candidacy is the farthest the runtime
	// reaches. No promotion or maturity path exists — the ledger refuses any
	// state beyond governance intake, even for commissioned discovery
	// nominations (RC-3; commission §4 non-goals, §15 automatic failures).
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-i6"))
	valid := soleCandidate(t, rt)
	ledger := rt.Candidates()

	promoted := valid
	promoted.Status = "Promoted"
	if err := ledger.RecordCandidate(context.Background(), promoted); err != nil {
		requireET1(t, err, "RC-3")
	} else {
		t.Fatalf("the ledger accepted a promotion state for a discovery candidate")
	}

	decided := valid
	decided.GovernanceIntake.Disposition = "Adopted"
	if err := ledger.RecordCandidate(context.Background(), decided); err != nil {
		requireET1(t, err, "RC-3")
	} else {
		t.Fatalf("the ledger accepted a governance determination disposition")
	}
}

func TestRATE8I7ReplayDiscoveryCrossFamily(t *testing.T) {
	// Cross-family interaction (RAT-E8-I7): a DC-6 Replay Discovery
	// nomination rides no lawful production path — DC-6 is doctrine-determined
	// NotPermitted (F-8 prohibits Candidate outcomes), so the F-4-served
	// delivery refuses the proposal (WS-E8-P1) and nothing is recorded.
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitterByType(map[string]*DiscoveryNomination{
			family.TypeRelationshipEstablished: discoveryNomination(DiscoveryReplay,
				discoveryEvidence("replay outcome divergence observed", "replay-surface-1", false)),
		}))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-i7")})
	requireET1(t, err, RuleWSER8P1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("NotPermitted discovery category produced candidacy: %d entries", got)
	}
	// The determination of record is NotPermitted, observed and recorded —
	// never self-candidated.
	var det DiscoveryCategoryDetermination
	for _, d := range DiscoveryCatalogue() {
		if d.Category == DiscoveryReplay {
			det = d
		}
	}
	if det.Status != TriggerNotPermitted {
		t.Fatalf("DC-6 determination of record wrong: %+v", det)
	}
}

// ————— Guards: commission §5/§6 discipline and readiness —————

func TestWSER8GuardSingleNominationPerProposal(t *testing.T) {
	// A proposal may carry at most one commissioned nomination: the
	// re-evaluation, maturity and discovery postures are distinct behavioural
	// branches, never a combined claim (WS-E5-M1).
	discovery := discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{
				Kind:         CandidateKindReview,
				Attribution:  "discovery-surface-1",
				ReEvaluation: reevalNomination(TriggerRE2, nil),
				Discovery:    discovery,
			}
		}})
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-both-re")})
	requireET1(t, err, RuleWSER5M1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("combined re-evaluation+discovery proposal produced candidacy: %d entries", got)
	}

	rt2 := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		&proposingHandler{propose: func(stimulus.SignalEnvelope) *CandidateProposal {
			return &CandidateProposal{
				Kind:        CandidateKindReview,
				Attribution: "discovery-surface-1",
				Maturity:    maturityNomination(usageEvidence()),
				Discovery:   discovery,
			}
		}})
	_, err = rt2.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-both-ma")})
	requireET1(t, err, RuleWSER5M1)
	if got := len(rt2.Candidates().Entries()); got != 0 {
		t.Fatalf("combined maturity+discovery proposal produced candidacy: %d entries", got)
	}
}

func TestWSER8GuardNoSelfAuthorisingSource(t *testing.T) {
	// No evidence source is self-authorising (commission §6): an evidence
	// item citing the producing handler's own delivery identity is refused
	// at production (WS-E8-E1).
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship,
			discoveryEvidence("self-cited observation", family.TypeRelationshipEstablished+"#1", false))))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-self")})
	requireET1(t, err, RuleWSER8E1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("self-sourced evidence produced candidacy: %d entries", got)
	}
}

func TestWSER8GuardUnknownCategoryRefused(t *testing.T) {
	// The category vocabulary is closed over DC-1..DC-6 (commission §5): an
	// unknown category is refused (WS-E8-T1) — never silently re-authorised.
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination("DC-9", discoveryEvidence("uncommissioned observation", "unknown-surface-1", false))))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-unknown")})
	requireET1(t, err, RuleWSER8T1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("unknown category produced candidacy: %d entries", got)
	}
}

func TestWSER8GuardExplanationRequired(t *testing.T) {
	// The explanation floor (commission §6; DI-5): "Why was this discovered?"
	// is mandatory — an unexplained nomination is refused (WS-E8-X1).
	n := discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))
	n.Explanation = "  "
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()}, discoveryEmitter(n))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-explain")})
	requireET1(t, err, RuleWSER8X1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("unexplained discovery produced candidacy: %d entries", got)
	}
}

func TestWSER8GuardDigestStamping(t *testing.T) {
	// The replay identity is runtime-stamped: a handler-supplied digest is
	// replaced at production and never influences the candidate identity
	// (RC-1) — identical proposals produce identical candidates regardless
	// of the supplied digest value, and the stamped nomination replays.
	n := discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))
	n.Digest = "handler-forged-digest"
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()}, discoveryEmitter(n))
	if _, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-digest")}); err != nil {
		t.Fatalf("handler-supplied digest refused production: %v", err)
	}
	c := soleCandidate(t, rt)
	if c.Discovery.Digest != deriveDiscoveryDigest(c.Discovery) {
		t.Fatalf("recorded digest not re-stamped from nomination content: %+v", c.Discovery)
	}
	if _, err := ReplayCandidate(c); err != nil {
		t.Fatalf("stamped nomination does not replay: %v", err)
	}

	// The digest value cannot influence the candidate identity: the same
	// proposal with an unset digest derives the same candidacy.
	rt2 := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))))
	if _, err := rt2.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-digest")}); err != nil {
		t.Fatalf("unset-digest twin refused production: %v", err)
	}
	c2 := soleCandidate(t, rt2)
	if c2.CandidateID != c.CandidateID {
		t.Fatalf("digest value influenced the candidate identity (RC-1): %s vs %s", c2.CandidateID, c.CandidateID)
	}
}

func TestWSER8DriftRoutingReauthorisationRefused(t *testing.T) {
	// A custom registry that re-routes the DC-1 basis type cannot re-authorise
	// the category: production refuses (WS-E8-T1) and verification records
	// the drift as an architecture defect (AC-E4-9 posture).
	rt := registryRuntime(t, discoveryDriftRegistry(t), []family.HandlerContract{discoveryDriftContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))))
	_, err := rt.Dispatch(context.Background(), []stimulus.SignalEnvelope{envelope(family.TypeRelationshipEstablished, "sig-e8-drift")})
	requireET1(t, err, RuleWSER8T1)
	if got := len(rt.Candidates().Entries()); got != 0 {
		t.Fatalf("re-authorised routing produced candidacy: %d entries", got)
	}
	verify := VerifyDiscovery(rt)
	var drift bool
	for _, f := range verify.Findings {
		if f.Kind == family.KindArchitectureDefect && f.Rule == RuleWSER8T1 && f.Subject == DiscoveryRelationship {
			drift = true
		}
	}
	if !drift {
		t.Fatalf("verification recorded no routing-drift architecture defect: %+v", verify.Findings)
	}
}

func TestWSER8DriftPermissionUndershootRefused(t *testing.T) {
	// A custom registry that prohibits candidacy on F-4 undershoots the
	// doctrine permission of record: contract registration is refused and
	// verification records the undershoot as architecture defects
	// (WS-E8-P1).
	reg := driftPermissionRegistry(t)
	rt := mustRuntime(t,
		WithRegistry(reg),
		WithLedger(NewMemoryLedger(WithLedgerClock(evidenceClock()))),
		WithCandidateLedger(NewMemoryCandidateLedger(WithCandidateClock(evidenceClock()))),
	)
	if err := rt.Register(discoveryContract(), discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false)))); err == nil {
		t.Fatalf("a candidate-class handler was registered against a registry that prohibits F-4 candidacy")
	}
	verify := VerifyDiscovery(rt)
	var undershoot int
	for _, f := range verify.Findings {
		if f.Kind == family.KindArchitectureDefect && f.Rule == RuleWSER8P1 {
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

func TestWSER8ReadinessGates(t *testing.T) {
	// The discovery readiness report (WS-E-8-D6) derives the five acceptance
	// gates of the commission deterministically: a clean runtime with
	// observed candidates is READY on every gate.
	rt := candidateRuntime(t, []family.HandlerContract{discoveryContract()},
		discoveryEmitter(discoveryNomination(DiscoveryRelationship, discoveryEvidence("relationship established", "relationship-surface-1", false))))
	dispatchOne(t, rt, envelope(family.TypeRelationshipEstablished, "sig-e8-ready"))
	ready := ReadinessDiscovery(rt)
	if len(ready.Gates) != 5 {
		t.Fatalf("readiness carries %d gates, want 5", len(ready.Gates))
	}
	for i, g := range ready.Gates {
		wantGate := []string{"A", "B", "C", "D", "E"}[i]
		wantName := []string{"Discovery Evidence", "Discovery Candidate Production", "Governance Intake", "Replay", "Governance Separation"}[i]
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
