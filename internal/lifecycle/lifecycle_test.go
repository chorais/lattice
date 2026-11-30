// Path tests for the ECOS-F:9:5 Lifecycle Machinery and Integration
// realisation (AUTHORITY-ECOS-F-9-5-COMMISSION-01): the test corpora
// T-GOLD-1..3, T-DARK-1..5, T-INT-1..5 and T-PROG-1..2 exercised against the
// certified estate — the fs provider and the Registry Seam are consumed
// exactly as certified; the identities are deterministic canonical ULIDs
// (identity issuance remains out of scope, IA-01 §15).
package lifecycle

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/reeval"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	understanding "github.com/chorais/lattice/internal/understanding"

	"gopkg.in/yaml.v3"
)

const registerRev = registryseam.RegisterRevision

// ulidBase/ulidAlphabet/testULID mirror the certified test posture:
// deterministic canonical ULIDs for test identities.
const ulidBase = "01ARZ3NDEKTSV4RRFFQ69G5F"

const ulidAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

func testULID(n int) string {
	return ulidBase + string(ulidAlphabet[(n/32)%32]) + string(ulidAlphabet[n%32])
}

// deterministicProducer is the deterministic test producer (mirroring the
// certified Understanding test posture).
type deterministicProducer struct {
	results    []map[string]any
	candidates []map[string]any
	signals    []map[string]any
}

func (p *deterministicProducer) Identity() understanding.ProviderIdentity {
	return understanding.ProviderIdentity{Provider: "test-provider", ProviderVer: "1.0.0", ModelVersion: "1.0.0"}
}

func (p *deterministicProducer) Produce(in understanding.ProductionInput) (understanding.ProductionOutput, error) {
	return understanding.ProductionOutput{Results: p.results, Candidates: p.candidates, Signals: p.signals}, nil
}

// lifecycleFixture is the certified-estate fixture: an fs provider over a
// temp root with the engine, the Understanding persistence path, the
// lifecycle machinery path and the review surface over the same provider.
type lifecycleFixture struct {
	eng   *reeval.Engine
	upath *understanding.Path
	lp    *Path
	rp    *reeval.Path
	rv    *Review
}

func newLifecycleFixture(t *testing.T) *lifecycleFixture {
	t.Helper()
	provider, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open fs provider: %v", err)
	}
	eng, err := reeval.NewEngine(provider, registerRev)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	upath, err := understanding.New(provider, registerRev)
	if err != nil {
		t.Fatalf("new understanding path: %v", err)
	}
	rp, err := reeval.New(provider, registerRev)
	if err != nil {
		t.Fatalf("new reeval path: %v", err)
	}
	lp, err := New(provider, registerRev)
	if err != nil {
		t.Fatalf("new lifecycle path: %v", err)
	}
	return &lifecycleFixture{eng: eng, upath: upath, lp: lp, rp: rp, rv: NewReview(lp, eng)}
}

// ---------------------------------------------------------------------------
// Understanding estate fixtures (mirroring the certified understanding test
// posture verbatim; the understanding package's fixtures are unexported).
// ---------------------------------------------------------------------------

func fixtureUnderstanding(n int) gen.Understanding {
	a := gen.Understanding{
		Id:        testULID(n),
		Namespace: understanding.NamespaceUnderstanding,
		Name:      "test-understanding",
		Version:   "1.0.0",
		UnderstandingResults: []map[string]any{
			{"result": "descriptive observation", "detail": "the demonstration content"},
		},
		UnderstandingCandidates: []map[string]any{
			{"candidate": "descriptive candidate content"},
		},
		UnderstandingSignals: []map[string]any{
			{"signal": "descriptive signal content"},
		},
		Authority: "Programme Authority (ECOS charter lineage)",
		Provenance: map[string]any{
			"producing-event":   testULID(n + 100),
			"domain":            "ECOS",
			"authority-posture": "direct authority under the Programme Authority charter lineage",
		},
		DerivedFrom: []gen.RecordReference{
			{TargetClass: reeval.ClassUnderstandingRef, Identifier: testULID(n + 1)},
		},
		SourceKnowledge: []gen.RecordReference{
			{TargetClass: "FA-ASSERTION", Identifier: testULID(n + 2)},
		},
		ReplayPins: map[string]any{
			"knowledge-state":  "register-baseline-14",
			"perspective":      "programme-authority",
			"lens-chain":       []any{"governance-lens", "certification-lens"},
			"reasoning-goal":   "realise understanding capability",
			"strategy":         "specification-consumption",
			"provider":         "test-provider",
			"provider-version": "1.0.0",
			"model-version":    "1.0.0",
			"context":          "ECOS-F:9:5 lifecycle demonstration",
		},
		CanonicalInputDigests: map[string]any{
			"knowledge-state": "sha256:" + strings.Repeat("aa", 32),
		},
	}
	return a
}

func withUnderstandingDigest(a gen.Understanding) gen.Understanding {
	digest, err := understanding.ComputeDigest(a)
	if err != nil {
		panic(err) // test fixture: the candidate is well-formed by construction
	}
	a.CanonicalProductionDigest = digest
	return a
}

func admitUnderstanding(t *testing.T, upath *understanding.Path, n int, supersedes []gen.RecordReference) gen.Understanding {
	t.Helper()
	a := fixtureUnderstanding(n)
	if supersedes != nil {
		a.Supersedes = supersedes
	}
	a = withUnderstandingDigest(a)
	if _, err := upath.Admit(a); err != nil {
		t.Fatalf("admit understanding fixture: %v", err)
	}
	return a
}

// ---------------------------------------------------------------------------
// Shared helpers.
// ---------------------------------------------------------------------------

func trustInputs() understanding.EvaluationInputs {
	return understanding.EvaluationInputs{
		CurrentContext: map[string]any{"frame": "use"},
		Policy:         map[string]any{"posture": "local-sovereign"},
		Access:         map[string]any{"scope": "demonstration"},
		Compatibility:  map[string]any{"surface": "path"},
		AuthorityTrust: map[string]any{"basis": "use-time evaluation"},
	}
}

func refusedInputs() understanding.EvaluationInputs {
	in := trustInputs()
	in.Policy = map[string]any{"decision": "refused"}
	return in
}

func wantTyped(t *testing.T, err error, class string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected typed failure %s, got nil", class)
	}
	if store.ViolationRule(err) != class {
		t.Fatalf("typed failure = %v (%s), want %s", err, store.ViolationRule(err), class)
	}
}

func lifecycleCount(t *testing.T, lp *Path) int {
	t.Helper()
	recs, err := lp.Enumerate()
	if err != nil {
		t.Fatalf("enumerate lifecycle records: %v", err)
	}
	return len(recs)
}

func reevalCount(t *testing.T, rp *reeval.Path) int {
	t.Helper()
	recs, err := rp.Enumerate()
	if err != nil {
		t.Fatalf("enumerate reeval records: %v", err)
	}
	return len(recs)
}

// reviewScope returns a marker-clean requested scope carrying a review-due
// element (the E2 surface).
func reviewScope(review string) map[string]any {
	return map[string]any{
		"surface": "determinations",
		"frame":   "re-evaluation demonstration",
		"review":  review,
	}
}

// demoScope returns a marker-clean requested scope.
func demoScope() map[string]any {
	return map[string]any{
		"surface": "determinations",
		"frame":   "re-evaluation demonstration",
	}
}

// scheduleScope returns a marker-clean schedule target scope.
func scheduleScope() map[string]any {
	return map[string]any{
		"surface": "determinations",
		"frame":   "lifecycle scheduling demonstration",
	}
}

// ---------------------------------------------------------------------------
// T-GOLD-1 — Lifecycle Golden Corpus: the happy paths across the machinery —
// schedule evaluation fires a ST-9-1 stimulus; stimulus consumption issues a
// declared re-evaluation request and records the consumption; a review
// executes the full RST-9-1..RST-9-5 chain to closure; a projection emits a
// PRJ-9-5 observation; a trigger registers as certified state.
// ---------------------------------------------------------------------------

func TestGoldOneLifecycleCorpus(t *testing.T) {
	f := newLifecycleFixture(t)

	// Estate: prior/successor/independent Understanding artefacts.
	prior := admitUnderstanding(t, f.upath, 10, nil)
	admitUnderstanding(t, f.upath, 20, []gen.RecordReference{
		{TargetClass: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	independent := admitUnderstanding(t, f.upath, 30, nil)

	// T-GOLD-1 (scheduling): the superseded condition fires over the prior
	// artefact and emits a Schedule-Due stimulus (SCH-9-3).
	sched, err := f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "prior-artefact-superseded",
		Kind:    ScheduleKindSuperseded,
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
	}, scheduleScope(), "0001")
	if err != nil {
		t.Fatalf("evaluate schedule: %v", err)
	}
	if !sched.Fired || sched.Stimulus == nil || sched.Stimulus.Class != ST1 {
		t.Fatalf("superseded schedule: fired=%v stimulus=%v, want fired ST-9-1", sched.Fired, sched.Stimulus)
	}

	// T-GOLD-1 (stimulus consumption): consuming the stimulus with a pinned
	// Understanding input issues the declared request and records it (SCR-9-2).
	consume, err := f.lp.Consume(*sched.Stimulus, []reeval.Reference{
		{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	if err != nil {
		t.Fatalf("consume stimulus: %v", err)
	}
	if consume.Outcome != OutcomeRequestAndRecord || consume.Request == nil {
		t.Fatalf("consume outcome = %s, want request-and-record with a request", consume.Outcome)
	}
	if consume.Record.LifecyclePayload["handling"] != "consumed" {
		t.Fatalf("consumed record handling = %v, want consumed", consume.Record.LifecyclePayload["handling"])
	}
	if consume.Record.Provenance["inputs-bound"] == nil {
		t.Fatalf("consumed record carries no A-5 inputs-bound provenance element")
	}
	// The declared request evaluates to RO-1 through the certified engine
	// (the successor surface).
	out, err := f.eng.Evaluate(*consume.Request, trustInputs())
	if err != nil {
		t.Fatalf("evaluate declared request: %v", err)
	}
	if out.Class != reeval.RO1 {
		t.Fatalf("declared request outcome = %s, want RO-1", out.Class)
	}

	// T-GOLD-1 (review): a full review chain opens, evaluates and closes
	// (RST-9-1..RST-9-5) — the review-due scope drives RO-4.
	rr, err := f.rv.Open(Reference{Class: reevalClassUnderstanding, Identifier: independent.Id},
		reviewScope("determination-review-surface"),
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id}},
		Reference{Class: ClassLifecycle, Identifier: consume.Record.Id}, "0002", trustInputs())
	if err != nil {
		t.Fatalf("open review: %v", err)
	}
	if !rr.Closed {
		t.Fatalf("review did not close")
	}
	if rr.Outcome == nil || rr.Outcome.Class != reeval.RO4 {
		t.Fatalf("review outcome = %v, want RO-4", rr.Outcome)
	}
	if rr.Routing.RecordKind != KindRoutingResult {
		t.Fatalf("review routing kind = %s, want %s", rr.Routing.RecordKind, KindRoutingResult)
	}
	// The instance is stitched to the origin stimulus record (the
	// origin-stitching disposition).
	if len(rr.Instance.DerivedFrom) != 1 || rr.Instance.DerivedFrom[0].Identifier != consume.Record.Id {
		t.Fatalf("review instance is not stitched to the origin stimulus record: %v", rr.Instance.DerivedFrom)
	}
	// The closed transition derives from the routed transition.
	closed := rr.Transitions[len(rr.Transitions)-1]
	if closed.LifecycleState != StateClosed {
		t.Fatalf("final transition state = %s, want %s", closed.LifecycleState, StateClosed)
	}

	// T-GOLD-1 (projection): the projection assembles the view, records the
	// maintenance and emits the threshold observation (PRJ-9-2..PRJ-9-5).
	proj, err := f.lp.Project(ProjectionDefinition{
		Name:                 "understanding-observation",
		SourceClass:          reevalClassUnderstanding,
		ObservationThreshold: 1,
	}, scheduleScope(), "0003")
	if err != nil {
		t.Fatalf("project: %v", err)
	}
	if proj.Maintenance.RecordKind != KindProjectionMaintenance {
		t.Fatalf("maintenance kind = %s, want %s", proj.Maintenance.RecordKind, KindProjectionMaintenance)
	}
	if proj.Observation == nil || proj.Observation.Class != ST2 {
		t.Fatalf("projection observation = %v, want ST-9-2", proj.Observation)
	}

	// T-GOLD-1 (triggers): the binding registers as certified state (TRG-9-1).
	reg, err := f.lp.RegisterTrigger(TriggerBinding{
		Condition: ScheduleCondition{
			Name:    "prior-artefact-superseded",
			Kind:    ScheduleKindSuperseded,
			Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
		},
		StimulusClass: ST1,
		TargetScope:   scheduleScope(),
	}, "0004")
	if err != nil {
		t.Fatalf("register trigger: %v", err)
	}
	if reg.LifecyclePayload["result"] != "registered" {
		t.Fatalf("trigger registration result = %v, want registered", reg.LifecyclePayload["result"])
	}
}

// ---------------------------------------------------------------------------
// T-GOLD-2 — Understanding Golden Corpus: the machinery consumes accepted
// Understanding artefacts through the certified integration contracts —
// the consumed stimulus request pins RI-1 + RI-4 inputs; BuildRequest
// assembles a boundary-conformed request; the engine evaluates it.
// ---------------------------------------------------------------------------

func TestGoldTwoUnderstandingGolden(t *testing.T) {
	f := newLifecycleFixture(t)

	prior := admitUnderstanding(t, f.upath, 10, nil)
	admitUnderstanding(t, f.upath, 20, []gen.RecordReference{
		{TargetClass: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})

	sched, err := f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "prior-artefact-superseded",
		Kind:    ScheduleKindSuperseded,
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
	}, scheduleScope(), "0001")
	if err != nil {
		t.Fatalf("evaluate schedule: %v", err)
	}

	// Consumption pins the Understanding artefact (RI-1) and the schedule
	// history record (RI-4) — the certified seam inputs.
	consume, err := f.lp.Consume(*sched.Stimulus, []reeval.Reference{
		{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
		{Class: ClassLifecycle, Identifier: sched.History.Id},
	})
	if err != nil {
		t.Fatalf("consume stimulus: %v", err)
	}
	if consume.Outcome != OutcomeRequestAndRecord || consume.Request == nil {
		t.Fatalf("consume outcome = %s, want request-and-record", consume.Outcome)
	}
	classes := map[string]bool{}
	for _, in := range consume.Request.Inputs {
		classes[in.Class] = true
	}
	if !classes[reeval.ClassUnderstandingRef] || !classes[ClassLifecycle] {
		t.Fatalf("declared request inputs do not pin RI-1 and RI-4: %v", consume.Request.Inputs)
	}

	// BuildRequest assembles a boundary-conformed request (LIC-9-1..LIC-9-6).
	req, err := BuildRequest(
		reeval.Reference{Class: ClassLifecycle, Identifier: consume.Record.Id},
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id}},
		demoScope())
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	out, err := f.eng.Evaluate(req, trustInputs())
	if err != nil {
		t.Fatalf("evaluate built request: %v", err)
	}
	if out.Class != reeval.RO1 {
		t.Fatalf("built request outcome = %s, want RO-1", out.Class)
	}
}

// ---------------------------------------------------------------------------
// T-GOLD-3 — Progression Golden Corpus: the full lifecycle chain reconstructs
// as a complete, monotonic progression from appended lineage alone (M7-8;
// SPR-9-4..SPR-9-6).
// ---------------------------------------------------------------------------

func TestGoldThreeProgressionGolden(t *testing.T) {
	f := newLifecycleFixture(t)

	independent := admitUnderstanding(t, f.upath, 30, nil)

	// A consumed ST-9-5 upstream stimulus (record-only, no pinned inputs)
	// drives the review; the progression then reconstructs from the
	// stitched lineage through the stimulus record.

	// Consume an upstream-process stimulus (ST-9-5) with no pinned inputs —
	// the record-only consumption path.
	consume, err := f.lp.Consume(Stimulus{
		Class:       ST5,
		Origin:      Reference{Class: reevalClassGovernanceRecords, Identifier: testULID(300)},
		TargetScope: scheduleScope(),
		Sequence:    "0002",
	}, nil)
	if err != nil {
		t.Fatalf("consume stimulus: %v", err)
	}
	if consume.Outcome != OutcomeRecordOnly {
		t.Fatalf("consume outcome = %s, want record-only", consume.Outcome)
	}

	rr, err := f.rv.Open(Reference{Class: reevalClassUnderstanding, Identifier: independent.Id},
		reviewScope("determination-review-surface"),
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id}},
		Reference{Class: ClassLifecycle, Identifier: consume.Record.Id}, "0003", trustInputs())
	if err != nil {
		t.Fatalf("open review: %v", err)
	}
	if !rr.Closed {
		t.Fatalf("review did not close")
	}

	closed := rr.Transitions[len(rr.Transitions)-1]
	audit, err := f.lp.AuditProgression(closed.Id)
	if err != nil {
		t.Fatalf("audit progression: %v", err)
	}
	if !audit.Complete {
		t.Fatalf("progression is not complete: stages %v", audit.Stages)
	}
	if !audit.Monotonic {
		t.Fatalf("progression is not monotonic")
	}
	if len(audit.Chain) == 0 {
		t.Fatalf("progression chain is empty")
	}
}

// ---------------------------------------------------------------------------
// T-DARK-1 — Stimulus Refusal Corpus: identity-incomplete stimuli, trust,
// content, unattested external origins and pause vocabulary resolve through
// typed refusal; duplicates resolve through duplicate handling.
// ---------------------------------------------------------------------------

func TestDarkOneStimulusRefusal(t *testing.T) {
	f := newLifecycleFixture(t)
	before := lifecycleCount(t, f.lp)

	// Identity-incomplete variants fail typed (SIF-9-2), nothing persisted.
	_, err := f.lp.Consume(Stimulus{
		Class:       "ST-9-99",
		Origin:      Reference{Class: reevalClassUnderstanding, Identifier: testULID(10)},
		TargetScope: scheduleScope(),
		Sequence:    "0001",
	}, nil)
	wantTyped(t, err, DefSIF92Identity)
	if got := lifecycleCount(t, f.lp); got != before {
		t.Fatalf("identity refusal persisted state: %d → %d", before, got)
	}

	_, err = f.lp.Consume(Stimulus{
		Class:       ST5,
		Origin:      Reference{Class: reevalClassUnderstanding, Identifier: ""},
		TargetScope: scheduleScope(),
		Sequence:    "0001",
	}, nil)
	wantTyped(t, err, DefSIF92Identity)

	_, err = f.lp.Consume(Stimulus{
		Class:       ST5,
		Origin:      Reference{Class: reevalClassUnderstanding, Identifier: testULID(10)},
		TargetScope: map[string]any{},
		Sequence:    "0001",
	}, nil)
	wantTyped(t, err, DefSIF92Identity)

	_, err = f.lp.Consume(Stimulus{
		Class:       ST5,
		Origin:      Reference{Class: reevalClassUnderstanding, Identifier: testULID(10)},
		TargetScope: scheduleScope(),
		Sequence:    "",
	}, nil)
	wantTyped(t, err, DefSIF92Identity)

	// Trust vocabulary in the target scope materialises a typed-failure
	// record (SA-9-3); the offending scope is never persisted.
	res, err := f.lp.Consume(Stimulus{
		Class:       ST5,
		Origin:      Reference{Class: reevalClassUnderstanding, Identifier: testULID(10)},
		TargetScope: map[string]any{"trust verdict": "grant"},
		Sequence:    "0001",
	}, nil)
	if err != nil {
		t.Fatalf("trust-scope consume: %v", err)
	}
	if res.Outcome != OutcomeTypedFailure || res.Record.LifecyclePayload["failure-code"] != DefSA93Trust {
		t.Fatalf("trust-scope consume outcome = %s code = %v, want typed-failure %s",
			res.Outcome, res.Record.LifecyclePayload["failure-code"], DefSA93Trust)
	}
	for k := range res.Record.RequestedScope {
		if k != "handling" && k != "stimulus-class" {
			t.Fatalf("typed-failure record persisted offending scope key %q", k)
		}
	}

	// Content vocabulary materialises a typed-failure record (SA-9-4).
	res, err = f.lp.Consume(Stimulus{
		Class:       ST5,
		Origin:      Reference{Class: reevalClassUnderstanding, Identifier: testULID(10)},
		TargetScope: map[string]any{"inline content": "eval"},
		Sequence:    "0002",
	}, nil)
	if err != nil {
		t.Fatalf("content-scope consume: %v", err)
	}
	if res.Record.LifecyclePayload["failure-code"] != DefSA94Content {
		t.Fatalf("content-scope failure code = %v, want %s", res.Record.LifecyclePayload["failure-code"], DefSA94Content)
	}

	// An unattested ST-9-6 external-origin stimulus fails typed (SA-9-1),
	// nothing persisted.
	after := lifecycleCount(t, f.lp)
	_, err = f.lp.Consume(Stimulus{
		Class:       ST6,
		Origin:      Reference{Class: reevalClassUnderstanding, Identifier: testULID(10)},
		TargetScope: scheduleScope(),
		Sequence:    "0003",
		Attested:    false,
	}, nil)
	wantTyped(t, err, DefSA91Origin)
	if got := lifecycleCount(t, f.lp); got != after {
		t.Fatalf("attestation refusal persisted state: %d → %d", after, got)
	}

	// Pause-gated vocabulary materialises a typed-failure record (SA-9-7).
	res, err = f.lp.Consume(Stimulus{
		Class:       ST5,
		Origin:      Reference{Class: reevalClassUnderstanding, Identifier: testULID(10)},
		TargetScope: map[string]any{"cluster execution": "enabled"},
		Sequence:    "0004",
	}, nil)
	if err != nil {
		t.Fatalf("pause-scope consume: %v", err)
	}
	if res.Record.LifecyclePayload["failure-code"] != DefSA97Pause {
		t.Fatalf("pause-scope failure code = %v, want %s", res.Record.LifecyclePayload["failure-code"], DefSA97Pause)
	}

	// Duplicate handling (SCR-9-4): the first consumption records; the
	// re-presentation resolves as a duplicate; a third re-presentation fails
	// closed ET-1.
	prior := admitUnderstanding(t, f.upath, 10, nil)
	st := Stimulus{
		Class:       ST1,
		Origin:      Reference{Class: reevalClassGovernanceRecords, Identifier: testULID(300)},
		TargetScope: scheduleScope(),
		Sequence:    "0005",
	}
	first, err := f.lp.Consume(st, []reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id}})
	if err != nil {
		t.Fatalf("first consume: %v", err)
	}
	if first.Outcome != OutcomeRequestAndRecord {
		t.Fatalf("first consume outcome = %s, want request-and-record", first.Outcome)
	}
	second, err := f.lp.Consume(st, []reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id}})
	if err != nil {
		t.Fatalf("duplicate consume: %v", err)
	}
	if !second.Duplicate || second.Outcome != OutcomeDuplicateHandling || second.Request != nil {
		t.Fatalf("duplicate consume = %v/%s, want duplicate-handling without a request", second.Duplicate, second.Outcome)
	}
	if second.Record.LifecyclePayload["duplicate-of"] != first.Record.Id {
		t.Fatalf("duplicate record names the wrong original: %v", second.Record.LifecyclePayload["duplicate-of"])
	}
	_, err = f.lp.Consume(st, []reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id}})
	if err == nil {
		t.Fatalf("third re-presentation must fail closed ET-1")
	}
}

// ---------------------------------------------------------------------------
// T-DARK-2 — Scheduling Refusal Corpus: malformed conditions fail typed;
// an absent record is a recorded deadline miss, never a silent pass.
// ---------------------------------------------------------------------------

func TestDarkTwoSchedulingRefusal(t *testing.T) {
	f := newLifecycleFixture(t)
	before := lifecycleCount(t, f.lp)

	// Invalid condition kind fails typed (SCH-9-2), nothing persisted.
	_, err := f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "invalid-kind",
		Kind:    "ticker",
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: testULID(10)},
	}, scheduleScope(), "0001")
	wantTyped(t, err, DefSCH91Condition)
	if got := lifecycleCount(t, f.lp); got != before {
		t.Fatalf("condition refusal persisted state: %d → %d", before, got)
	}

	// Invalid subject class for the superseded condition fails typed.
	_, err = f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "wrong-estate",
		Kind:    ScheduleKindSuperseded,
		Subject: Reference{Class: ClassLifecycle, Identifier: testULID(1)},
	}, scheduleScope(), "0001")
	wantTyped(t, err, DefSCH91Condition)

	// An absent record is a deadline miss: recorded, never a stimulus.
	admitUnderstanding(t, f.upath, 30, nil)
	sched, err := f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "absent-record",
		Kind:    ScheduleKindAbsent,
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: testULID(99)},
	}, scheduleScope(), "0001")
	if err != nil {
		t.Fatalf("absent schedule: %v", err)
	}
	if !sched.Fired || !sched.DeadlineMiss || sched.Stimulus != nil {
		t.Fatalf("absent schedule = fired=%v miss=%v stimulus=%v, want fired+deadline-miss without a stimulus",
			sched.Fired, sched.DeadlineMiss, sched.Stimulus)
	}
	if sched.History.LifecyclePayload["result"] != "deadline-miss" {
		t.Fatalf("absent schedule history result = %v, want deadline-miss", sched.History.LifecyclePayload["result"])
	}
}

// ---------------------------------------------------------------------------
// T-DARK-3 — Governance Escape Corpus: automatic inference vocabulary
// resolves through typed refusal, and every admitted machinery record routes
// to the certified governance path with executed/grants/executes false.
// ---------------------------------------------------------------------------

func TestDarkThreeGovernanceEscape(t *testing.T) {
	f := newLifecycleFixture(t)
	escapes := []string{
		"automatic reconsideration", "automatic determination",
		"automatic elevation", "automatic approval",
	}
	for i, esc := range escapes {
		res, err := f.lp.Consume(Stimulus{
			Class:       ST5,
			Origin:      Reference{Class: reevalClassUnderstanding, Identifier: testULID(10 + i)},
			TargetScope: map[string]any{esc: "true"},
			Sequence:    "0001",
		}, nil)
		if err != nil {
			t.Fatalf("governance escape %q: %v", esc, err)
		}
		if res.Record.LifecyclePayload["failure-code"] != DefSCR96Inference {
			t.Fatalf("escape %q failure code = %v, want %s", esc, res.Record.LifecyclePayload["failure-code"], DefSCR96Inference)
		}
	}

	// Every admitted machinery record routes to the certified governance
	// path with the zero-grant posture.
	recs, err := f.lp.Enumerate()
	if err != nil {
		t.Fatalf("enumerate: %v", err)
	}
	if len(recs) == 0 {
		t.Fatalf("no machinery records admitted")
	}
	for _, rec := range recs {
		dest, err := routingDestination(rec.GovernanceRoutingRecord)
		if err != nil {
			t.Fatalf("routing destination for %s: %v", rec.Id, err)
		}
		if dest != reeval.GovernanceDestination {
			t.Fatalf("record %s routes to %s, want %s", rec.Id, dest, reeval.GovernanceDestination)
		}
		for _, k := range []string{"executed", "grants", "executes"} {
			if v, ok := rec.GovernanceRoutingRecord[k].(bool); ok && v {
				t.Fatalf("record %s carries %s=true (REQ-9-05)", rec.Id, k)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// T-DARK-4 — Trust Violation Corpus: trust vocabulary at the machinery gates
// fails closed; the FF-10 trust refusal persists nothing at the engine.
// ---------------------------------------------------------------------------

func TestDarkFourTrustViolation(t *testing.T) {
	f := newLifecycleFixture(t)
	prior := admitUnderstanding(t, f.upath, 10, nil)

	// Trust vocabulary in a target scope passes the stimulus scans but fails
	// at admission with FF-8 (the machinery carriage floor) — fail closed.
	_, err := f.lp.Consume(Stimulus{
		Class:       ST1,
		Origin:      Reference{Class: reevalClassGovernanceRecords, Identifier: testULID(300)},
		TargetScope: map[string]any{"trust cache": "local"},
		Sequence:    "0001",
	}, nil)
	if err == nil {
		t.Fatalf("trust-cache scope must fail closed at admission")
	}
	if store.ViolationRule(err) != "FF-8" {
		t.Fatalf("trust-cache refusal = %s, want FF-8", store.ViolationRule(err))
	}

	// A review evaluation under refused trust inputs persists nothing at the
	// engine across the Evaluate point: the pre-use lineage (instance,
	// inputs-assembled) is the only lifecycle delta, and no closure follows.
	lcBefore := lifecycleCount(t, f.lp)
	rrBefore := lcBefore
	rr, err := f.rv.Open(Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
		reviewScope("determination-review-surface"),
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id}},
		Reference{Class: reevalClassGovernanceRecords, Identifier: testULID(300)}, "0002", refusedInputs())
	wantTyped(t, err, "FF-10")
	if rr.Closed {
		t.Fatalf("a trust-refused review must remain open (no closure follows FF-10)")
	}
	if len(rr.Transitions) != 1 {
		t.Fatalf("trust-refused review transitions = %d, want 1 (inputs-assembled only)", len(rr.Transitions))
	}
	lcAfter := lifecycleCount(t, f.lp)
	if lcAfter != rrBefore+2 {
		t.Fatalf("trust-refused review lifecycle delta = %d, want 2 (pre-use lineage only)", lcAfter-rrBefore)
	}

	// A schedule evaluation over trust-carrying scope fails closed at
	// admission, nothing persisted.
	before := lifecycleCount(t, f.lp)
	_, err = f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "trust-scope",
		Kind:    ScheduleKindAbsent,
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: testULID(99)},
	}, map[string]any{"trust persistence": "local"}, "0003")
	if err == nil {
		t.Fatalf("trust-persistence schedule scope must fail closed at admission")
	}
	if got := lifecycleCount(t, f.lp); got != before {
		t.Fatalf("trust-persistence schedule persisted state: %d → %d", before, got)
	}
}

// ---------------------------------------------------------------------------
// T-DARK-5 — Boundary Violation Corpus: prohibited machinery vocabulary,
// locator-carrying lineage, discovery-expression subjects, foreign record
// kinds and pause-gated review scopes all fail closed.
// ---------------------------------------------------------------------------

func TestDarkFiveBoundaryViolation(t *testing.T) {
	f := newLifecycleFixture(t)

	// Prohibited machinery vocabulary in a target scope fails closed at
	// admission (FF-8; INV-9-L9).
	_, err := f.lp.Consume(Stimulus{
		Class:       ST1,
		Origin:      Reference{Class: reevalClassGovernanceRecords, Identifier: testULID(300)},
		TargetScope: map[string]any{"distributed execution": "enabled"},
		Sequence:    "0001",
	}, nil)
	if err == nil {
		t.Fatalf("distributed-execution scope must fail closed at admission")
	}
	if store.ViolationRule(err) != "FF-8" {
		t.Fatalf("distributed-execution refusal = %s, want FF-8", store.ViolationRule(err))
	}

	// A lineage reference carrying a locator is a malformed construct (FF-8).
	rec, err := newRecord(recordSeed{
		kind:     KindStimulusRecord,
		state:    StateNotApplicable,
		subject:  reevalClassUnderstanding + ":" + testULID(10),
		scope:    scheduleScope(),
		payload:  map[string]any{"handling": "consumed"},
		handling: "consumed",
		key:      "k",
		sequence: "0001",
		routing:  machineryRouting(machineryStimulusHandling, "consumed", nil),
		derived: []gen.RecordReference{{
			TargetClass: ClassLifecycle, Identifier: testULID(1),
			Locator: &gen.RecordLocator{Scheme: "file", Address: "tmp"},
		}},
	})
	if err != nil {
		t.Fatalf("build locator record: %v", err)
	}
	if _, err := f.lp.Admit(rec); err == nil {
		t.Fatalf("locator-carrying lineage must fail closed at admission")
	}

	// A discovery-expression subject is inadmissible (FF-8).
	rec, err = newRecord(recordSeed{
		kind:     KindStimulusRecord,
		state:    StateNotApplicable,
		subject:  reevalClassUnderstanding + ":sub*",
		scope:    scheduleScope(),
		payload:  map[string]any{"handling": "consumed"},
		handling: "consumed",
		key:      "k2",
		sequence: "0002",
		routing:  machineryRouting(machineryStimulusHandling, "consumed", nil),
	})
	if err != nil {
		t.Fatalf("build discovery record: %v", err)
	}
	if _, err := f.lp.Admit(rec); err == nil {
		t.Fatalf("discovery-expression subject must fail closed at admission")
	}

	// A foreign record kind is outside the closed machinery-kind space (FF-8).
	rec, err = newRecord(recordSeed{
		kind:     "GOVERNANCE",
		state:    StateNotApplicable,
		subject:  reevalClassUnderstanding + ":" + testULID(10),
		scope:    scheduleScope(),
		payload:  map[string]any{"handling": "consumed"},
		handling: "consumed",
		key:      "k3",
		sequence: "0003",
		routing:  machineryRouting(machineryStimulusHandling, "consumed", nil),
	})
	if err != nil {
		t.Fatalf("build foreign-kind record: %v", err)
	}
	if _, err := f.lp.Admit(rec); err == nil {
		t.Fatalf("foreign record kind must fail closed at admission")
	}

	// A pause-gated review scope refuses through the Boundary Preservation
	// Contract after the pre-use lineage (BPC-9-3).
	admitUnderstanding(t, f.upath, 30, nil)
	rr, err := f.rv.Open(Reference{Class: reevalClassUnderstanding, Identifier: testULID(30)},
		map[string]any{"surface": "determinations", "unfencing": "enabled"},
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: testULID(30)}},
		Reference{Class: reevalClassGovernanceRecords, Identifier: testULID(300)}, "0004", trustInputs())
	wantTyped(t, err, DefBPC93Pause)
	if rr.Closed {
		t.Fatalf("a BPC-refused review must remain open")
	}
}

// ---------------------------------------------------------------------------
// T-INT-1 — Engine Integration Corpus: the declared request evaluates
// through the certified ecos/reeval engine and the outcome is durable.
// ---------------------------------------------------------------------------

func TestIntOneEngineIntegration(t *testing.T) {
	f := newLifecycleFixture(t)
	prior := admitUnderstanding(t, f.upath, 10, nil)
	admitUnderstanding(t, f.upath, 20, []gen.RecordReference{
		{TargetClass: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})

	sched, err := f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "prior-artefact-superseded",
		Kind:    ScheduleKindSuperseded,
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
	}, scheduleScope(), "0001")
	if err != nil {
		t.Fatalf("evaluate schedule: %v", err)
	}
	consume, err := f.lp.Consume(*sched.Stimulus, []reeval.Reference{
		{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	if err != nil {
		t.Fatalf("consume stimulus: %v", err)
	}
	out, err := f.eng.Evaluate(*consume.Request, trustInputs())
	if err != nil {
		t.Fatalf("evaluate declared request: %v", err)
	}
	// The outcome record is durable in the certified ECOS-REEVAL estate.
	rec, err := f.rp.Retrieve(out.Record.Id)
	if err != nil {
		t.Fatalf("retrieve outcome record: %v", err)
	}
	if rec.Id != out.Record.Id {
		t.Fatalf("retrieved record identity mismatch")
	}
	// The trigger origin is a lifecycle machinery record.
	if out.Record.TriggerOrigin != "ECOS-LIFECYCLE:"+consume.Record.Id {
		t.Fatalf("trigger origin = %s, want ECOS-LIFECYCLE:%s", out.Record.TriggerOrigin, consume.Record.Id)
	}
}

// ---------------------------------------------------------------------------
// T-INT-2 — Understanding Integration Corpus: the machinery consumes
// Understanding artefacts read-only — the ECOS-UNDERSTANDING enumeration is
// unchanged across the whole lifecycle run (LIC-9-6; BX-9-8).
// ---------------------------------------------------------------------------

func TestIntTwoUnderstandingIntegration(t *testing.T) {
	f := newLifecycleFixture(t)
	prior := admitUnderstanding(t, f.upath, 10, nil)
	admitUnderstanding(t, f.upath, 20, []gen.RecordReference{
		{TargetClass: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	independent := admitUnderstanding(t, f.upath, 30, nil)
	before, err := f.upath.Enumerate()
	if err != nil {
		t.Fatalf("enumerate understanding: %v", err)
	}

	sched, err := f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "prior-artefact-superseded",
		Kind:    ScheduleKindSuperseded,
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
	}, scheduleScope(), "0001")
	if err != nil {
		t.Fatalf("evaluate schedule: %v", err)
	}
	if _, err := f.lp.Consume(*sched.Stimulus, []reeval.Reference{
		{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	}); err != nil {
		t.Fatalf("consume stimulus: %v", err)
	}
	if _, err := f.rv.Open(Reference{Class: reevalClassUnderstanding, Identifier: independent.Id},
		reviewScope("determination-review-surface"),
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id}},
		Reference{Class: ClassLifecycle, Identifier: sched.History.Id}, "0002", trustInputs()); err != nil {
		t.Fatalf("open review: %v", err)
	}
	after, err := f.upath.Enumerate()
	if err != nil {
		t.Fatalf("enumerate understanding: %v", err)
	}
	if len(after) != len(before) {
		t.Fatalf("understanding estate changed across the lifecycle run: %d → %d", len(before), len(after))
	}
}

// ---------------------------------------------------------------------------
// T-INT-3 — Replay Integration Corpus: a lifecycle-issued evaluation replays
// through the certified pinned replay estate with a digest match (REQ-9-08).
// ---------------------------------------------------------------------------

func TestIntThreeReplayIntegration(t *testing.T) {
	f := newLifecycleFixture(t)
	prior := admitUnderstanding(t, f.upath, 10, nil)
	admitUnderstanding(t, f.upath, 20, []gen.RecordReference{
		{TargetClass: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})

	sched, err := f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "prior-artefact-superseded",
		Kind:    ScheduleKindSuperseded,
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
	}, scheduleScope(), "0001")
	if err != nil {
		t.Fatalf("evaluate schedule: %v", err)
	}
	consume, err := f.lp.Consume(*sched.Stimulus, []reeval.Reference{
		{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	if err != nil {
		t.Fatalf("consume stimulus: %v", err)
	}
	out, err := f.eng.Evaluate(*consume.Request, trustInputs())
	if err != nil {
		t.Fatalf("evaluate declared request: %v", err)
	}
	rec, err := f.rp.Retrieve(out.Record.Id)
	if err != nil {
		t.Fatalf("retrieve outcome record: %v", err)
	}
	report, err := f.eng.Replay(rec, trustInputs())
	if err != nil {
		t.Fatalf("replay outcome: %v", err)
	}
	if !report.DigestMatch {
		t.Fatalf("replay digest mismatch: carried %s recomputed %s", report.CarriedDigest, report.RecomputedDigest)
	}
}

// ---------------------------------------------------------------------------
// T-INT-4 — Provenance Integration Corpus: every machinery lineage reference
// resolves to an existing ECOS-LIFECYCLE record; the provenance block is
// complete; enumeration is stable across calls (CR-5 posture).
// ---------------------------------------------------------------------------

func TestIntFourProvenanceIntegration(t *testing.T) {
	f := newLifecycleFixture(t)
	prior := admitUnderstanding(t, f.upath, 10, nil)
	admitUnderstanding(t, f.upath, 20, []gen.RecordReference{
		{TargetClass: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	independent := admitUnderstanding(t, f.upath, 30, nil)

	sched, err := f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "prior-artefact-superseded",
		Kind:    ScheduleKindSuperseded,
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
	}, scheduleScope(), "0001")
	if err != nil {
		t.Fatalf("evaluate schedule: %v", err)
	}
	consume, err := f.lp.Consume(*sched.Stimulus, []reeval.Reference{
		{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	if err != nil {
		t.Fatalf("consume stimulus: %v", err)
	}
	if _, err := f.rv.Open(Reference{Class: reevalClassUnderstanding, Identifier: independent.Id},
		reviewScope("determination-review-surface"),
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id}},
		Reference{Class: ClassLifecycle, Identifier: consume.Record.Id}, "0002", trustInputs()); err != nil {
		t.Fatalf("open review: %v", err)
	}

	recs, err := f.lp.Enumerate()
	if err != nil {
		t.Fatalf("enumerate: %v", err)
	}
	present := map[string]bool{}
	for _, rec := range recs {
		present[rec.Id] = true
	}
	for _, rec := range recs {
		for _, r := range rec.DerivedFrom {
			if r.TargetClass != ClassLifecycle {
				t.Fatalf("record %s derives from foreign class %s", rec.Id, r.TargetClass)
			}
			if !present[r.Identifier] {
				t.Fatalf("record %s derives from unresolved record %s", rec.Id, r.Identifier)
			}
		}
		for _, k := range []string{"producing-event", "domain", "authority-posture", "lineage"} {
			if rec.Provenance[k] == nil {
				t.Fatalf("record %s provenance lacks %s", rec.Id, k)
			}
		}
	}
	again, err := f.lp.Enumerate()
	if err != nil {
		t.Fatalf("enumerate again: %v", err)
	}
	if len(again) != len(recs) {
		t.Fatalf("enumeration is unstable: %d → %d", len(recs), len(again))
	}
}

// ---------------------------------------------------------------------------
// T-INT-5 — Governance Routing Corpus: every machinery record routes to the
// certified governance path with the zero-grant posture — proposal, routing
// and review generation without governance execution.
// ---------------------------------------------------------------------------

func TestIntFiveGovernanceRouting(t *testing.T) {
	f := newLifecycleFixture(t)
	prior := admitUnderstanding(t, f.upath, 10, nil)
	admitUnderstanding(t, f.upath, 20, []gen.RecordReference{
		{TargetClass: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	independent := admitUnderstanding(t, f.upath, 30, nil)

	sched, err := f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "prior-artefact-superseded",
		Kind:    ScheduleKindSuperseded,
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
	}, scheduleScope(), "0001")
	if err != nil {
		t.Fatalf("evaluate schedule: %v", err)
	}
	consume, err := f.lp.Consume(*sched.Stimulus, []reeval.Reference{
		{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	if err != nil {
		t.Fatalf("consume stimulus: %v", err)
	}
	rr, err := f.rv.Open(Reference{Class: reevalClassUnderstanding, Identifier: independent.Id},
		reviewScope("determination-review-surface"),
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id}},
		Reference{Class: ClassLifecycle, Identifier: consume.Record.Id}, "0002", trustInputs())
	if err != nil {
		t.Fatalf("open review: %v", err)
	}

	recs, err := f.lp.Enumerate()
	if err != nil {
		t.Fatalf("enumerate: %v", err)
	}
	for _, rec := range recs {
		dest, err := routingDestination(rec.GovernanceRoutingRecord)
		if err != nil {
			t.Fatalf("routing destination for %s: %v", rec.Id, err)
		}
		if dest != reeval.GovernanceDestination {
			t.Fatalf("record %s routes to %s, want %s", rec.Id, dest, reeval.GovernanceDestination)
		}
		if rec.GovernanceRoutingRecord["executed"] != false ||
			rec.GovernanceRoutingRecord["grants"] != false ||
			rec.GovernanceRoutingRecord["executes"] != false {
			t.Fatalf("record %s violates the zero-grant posture (REQ-9-05)", rec.Id)
		}
	}
	// The review's routing-result record carries the outcome's routing data.
	if rr.Routing.LifecyclePayload["outcome"] != reeval.RO4 {
		t.Fatalf("routing-result outcome = %v, want %s", rr.Routing.LifecyclePayload["outcome"], reeval.RO4)
	}
}

// ---------------------------------------------------------------------------
// T-PROG-1 — Lifecycle Progression Corpus: the full scheduled chain —
// trigger → schedule → stimulus → review — reconstructs as a complete,
// monotonic five-stage progression (M7-8).
// ---------------------------------------------------------------------------

func TestProgOneProgressionCorpus(t *testing.T) {
	f := newLifecycleFixture(t)
	prior := admitUnderstanding(t, f.upath, 10, nil)
	admitUnderstanding(t, f.upath, 20, []gen.RecordReference{
		{TargetClass: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	independent := admitUnderstanding(t, f.upath, 30, nil)

	if _, err := f.lp.RegisterTrigger(TriggerBinding{
		Condition: ScheduleCondition{
			Name:    "prior-artefact-superseded",
			Kind:    ScheduleKindSuperseded,
			Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
		},
		StimulusClass: ST1,
		TargetScope:   scheduleScope(),
	}, "0001"); err != nil {
		t.Fatalf("register trigger: %v", err)
	}
	sched, err := f.lp.EvaluateSchedule(ScheduleCondition{
		Name:    "prior-artefact-superseded",
		Kind:    ScheduleKindSuperseded,
		Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
	}, scheduleScope(), "0002")
	if err != nil {
		t.Fatalf("evaluate schedule: %v", err)
	}
	if !sched.Fired || sched.Stimulus == nil {
		t.Fatalf("scheduled condition did not fire")
	}
	consume, err := f.lp.Consume(*sched.Stimulus, []reeval.Reference{
		{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
	})
	if err != nil {
		t.Fatalf("consume stimulus: %v", err)
	}
	rr, err := f.rv.Open(Reference{Class: reevalClassUnderstanding, Identifier: independent.Id},
		reviewScope("determination-review-surface"),
		[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id}},
		Reference{Class: ClassLifecycle, Identifier: consume.Record.Id}, "0003", trustInputs())
	if err != nil {
		t.Fatalf("open review: %v", err)
	}

	closed := rr.Transitions[len(rr.Transitions)-1]
	audit, err := f.lp.AuditProgression(closed.Id)
	if err != nil {
		t.Fatalf("audit progression: %v", err)
	}
	want := []string{StageStimulusRecord, StageReviewInstance, StageReviewTransitionEvaluated, StageRoutingResult, StageReviewTransitionClosed}
	if len(audit.Stages) != len(want) {
		t.Fatalf("progression stages = %v, want %v", audit.Stages, want)
	}
	for i, s := range want {
		if audit.Stages[i] != s {
			t.Fatalf("progression stage %d = %s, want %s", i, audit.Stages[i], s)
		}
	}
	if !audit.Complete || !audit.Monotonic {
		t.Fatalf("progression complete=%v monotonic=%v, want true/true", audit.Complete, audit.Monotonic)
	}
}

// ---------------------------------------------------------------------------
// T-PROG-2 — Deterministic Progression Corpus: equivalent lifecycle runs in
// two fresh fixtures produce byte-identical record estates (M7-3; INV-9-L5).
// ---------------------------------------------------------------------------

func TestProgTwoDeterministicProgression(t *testing.T) {
	run := func(t *testing.T) [][]byte {
		f := newLifecycleFixture(t)
		prior := admitUnderstanding(t, f.upath, 10, nil)
		admitUnderstanding(t, f.upath, 20, []gen.RecordReference{
			{TargetClass: reeval.ClassUnderstandingRef, Identifier: prior.Id},
		})
		independent := admitUnderstanding(t, f.upath, 30, nil)

		sched, err := f.lp.EvaluateSchedule(ScheduleCondition{
			Name:    "prior-artefact-superseded",
			Kind:    ScheduleKindSuperseded,
			Subject: Reference{Class: reevalClassUnderstanding, Identifier: prior.Id},
		}, scheduleScope(), "0001")
		if err != nil {
			t.Fatalf("evaluate schedule: %v", err)
		}
		consume, err := f.lp.Consume(*sched.Stimulus, []reeval.Reference{
			{Class: reeval.ClassUnderstandingRef, Identifier: prior.Id},
		})
		if err != nil {
			t.Fatalf("consume stimulus: %v", err)
		}
		if _, err := f.rv.Open(Reference{Class: reevalClassUnderstanding, Identifier: independent.Id},
			reviewScope("determination-review-surface"),
			[]reeval.Reference{{Class: reeval.ClassUnderstandingRef, Identifier: independent.Id}},
			Reference{Class: ClassLifecycle, Identifier: consume.Record.Id}, "0002", trustInputs()); err != nil {
			t.Fatalf("open review: %v", err)
		}

		var docs [][]byte
		lrecs, err := f.lp.Enumerate()
		if err != nil {
			t.Fatalf("enumerate lifecycle: %v", err)
		}
		for _, rec := range lrecs {
			data, err := yaml.Marshal(rec)
			if err != nil {
				t.Fatalf("marshal lifecycle record: %v", err)
			}
			docs = append(docs, data)
		}
		rrecs, err := f.rp.Enumerate()
		if err != nil {
			t.Fatalf("enumerate reeval: %v", err)
		}
		for _, rec := range rrecs {
			data, err := yaml.Marshal(rec)
			if err != nil {
				t.Fatalf("marshal reeval record: %v", err)
			}
			docs = append(docs, data)
		}
		return docs
	}

	first := run(t)
	second := run(t)
	if len(first) != len(second) {
		t.Fatalf("estate sizes diverge: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if string(first[i]) != string(second[i]) {
			t.Fatalf("record %d is not byte-identical across equivalent runs", i)
		}
	}
}

// ---------------------------------------------------------------------------
// Conditional evidence builders (FCQR-8-08 design guidance): each builder
// errors without the behaviour it witnesses.
// ---------------------------------------------------------------------------

func TestEvidenceBuildersAreConditional(t *testing.T) {
	// EV-9-B-4 without a chain errors.
	if _, err := LifecycleProgressionEvidenceEV9B4(nil, ProgressionAudit{}); err == nil {
		t.Fatalf("EV-9-B-4 must error without a progression chain")
	}
	// EV-9-B-4 with an incomplete audit errors.
	if _, err := LifecycleProgressionEvidenceEV9B4([]gen.Lifecycle{{Id: "x"}}, ProgressionAudit{Complete: false, Monotonic: true}); err == nil {
		t.Fatalf("EV-9-B-4 must error on an incomplete progression")
	}
	// EV-9-B-5 without an Understanding-pinning request errors.
	if _, err := UnderstandingIntegrationEvidenceEV9B5([]reeval.Request{
		{Inputs: []reeval.Reference{{Class: "FA-ASSERTION", Identifier: "x"}}},
	}); err == nil {
		t.Fatalf("EV-9-B-5 must error without an Understanding-pinning request")
	}
	// EV-9-X-1 without refusals errors.
	if _, err := BoundaryPreservationEvidenceEV9X1(0, nil); err == nil {
		t.Fatalf("EV-9-X-1 must error without refusals")
	}
	// EV-9-X-2 without records errors.
	if _, err := ZeroGrantMachineryEvidenceEV9X2(nil); err == nil {
		t.Fatalf("EV-9-X-2 must error without machinery records")
	}
	// EV-9-X-3 with a non-monotonic audit errors.
	if _, err := MonotonicProgressionEvidenceEV9X3(ProgressionAudit{Monotonic: false}); err == nil {
		t.Fatalf("EV-9-X-3 must error on a non-monotonic progression")
	}
	// EV-9-C-2 without refusals errors.
	if _, err := MachineryTrustSeparationEvidenceEV9C2(0, 0, 0, 0, 0); err == nil {
		t.Fatalf("EV-9-C-2 must error without refusals")
	}
	// EV-9-C-2 with a changed enumeration errors.
	if _, err := MachineryTrustSeparationEvidenceEV9C2(1, 0, 1, 0, 0); err == nil {
		t.Fatalf("EV-9-C-2 must error on a changed enumeration")
	}
	// EV-9-C-3 without a leaf errors, and with an incomplete audit errors.
	if _, err := AuditChainEvidenceEV9C3("", ProgressionAudit{Complete: true}); err == nil {
		t.Fatalf("EV-9-C-3 must error without a leaf record")
	}
	if _, err := AuditChainEvidenceEV9C3("leaf", ProgressionAudit{Complete: false}); err == nil {
		t.Fatalf("EV-9-C-3 must error on an incomplete audit")
	}
}

// ---------------------------------------------------------------------------
// Admission duplicate refusal: constructing and admitting an identical
// machinery record twice fails closed ET-1 on the second admission; double
// retrieval is byte-identical.
// ---------------------------------------------------------------------------

func TestAdmissionDuplicateRefusal(t *testing.T) {
	f := newLifecycleFixture(t)

	rec, err := newRecord(recordSeed{
		kind:     KindStimulusRecord,
		state:    StateNotApplicable,
		subject:  reevalClassUnderstanding + ":" + testULID(10),
		scope:    scheduleScope(),
		payload:  map[string]any{"handling": "consumed"},
		handling: "consumed",
		key:      "duplicate-probe",
		sequence: "0001",
		routing:  machineryRouting(machineryStimulusHandling, "consumed", nil),
	})
	if err != nil {
		t.Fatalf("build record: %v", err)
	}
	if _, err := f.lp.Admit(rec); err != nil {
		t.Fatalf("first admission: %v", err)
	}
	if _, err := f.lp.Admit(rec); err == nil {
		t.Fatalf("duplicate admission must fail closed ET-1")
	}
	first, err := f.lp.Retrieve(rec.Id)
	if err != nil {
		t.Fatalf("first retrieve: %v", err)
	}
	second, err := f.lp.Retrieve(rec.Id)
	if err != nil {
		t.Fatalf("second retrieve: %v", err)
	}
	a, _ := yaml.Marshal(first)
	b, _ := yaml.Marshal(second)
	if string(a) != string(b) {
		t.Fatalf("double retrieval is not byte-identical")
	}
}
