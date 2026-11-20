package behaviour

import (
	"testing"

	"github.com/chorais/lattice/internal/semantic"
)

// B-6 Trust Evaluation tests (ECOS-F:5:3 T-1, T-2, T-3, T-4 routed
// obligations, T-9 determinism, T-13 no-cache verification).
//
// Fixture discipline: in-memory mutation of the accepted positive fixture
// only; no fixture files are added or modified (add-only corpus extension
// strategy, ECOS-F:5:0 D-5).

const trustFixture = "fb-trust-posture-record-positive-full.yaml"

// TestTrustAssessPositiveNone covers the accepted fixture: the lawful None
// posture resolves as a completed evaluation, never as a failure, and no
// capability decision is proposed (T-1 positive execution).
func TestTrustAssessPositiveNone(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, readFixture(t, trustFixture), nil, Action{Kind: "ASSESS"})
	if eval.Behaviour != BehavTrust {
		t.Fatalf("behaviour %q, want %q", eval.Behaviour, BehavTrust)
	}
	if !eval.Held() {
		t.Fatalf("None posture must evaluate to a held evaluation: %+v", eval.Summary)
	}
	requireOutcome(t, eval, "TR-EVAL-AT-USE", semantic.OutcomePass)
	requireOutcome(t, eval, "TR-POSTURE-STATUS", semantic.OutcomePass)
	requireOutcome(t, eval, "TR-LEVEL", semantic.OutcomePass)
	requireOutcome(t, eval, "TR-RESOLUTION", semantic.OutcomePass)
	if len(eval.Proposals) != 0 {
		t.Fatalf("None posture must not propose a capability decision: %+v", eval.Proposals)
	}
}

// TestTrustAssessStrongFullLineage covers positive resolution over a
// usable posture: level Strong with lineage availability Full proposes the
// governance capability decision (T-1; routed-obligation evidence).
func TestTrustAssessStrongFullLineage(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, replace(t, readFixture(t, trustFixture),
		"  Trust Level: None", "  Trust Level: Strong"),
		"  Lineage:\n    note: Lineage", "  Lineage:\n    availability: Full")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ASSESS"})
	requireOutcome(t, eval, "TR-LEVEL", semantic.OutcomePass)
	requireOutcome(t, eval, "TR-LINEAGE", semantic.OutcomePass)
	res := requireOutcome(t, eval, "TR-RESOLUTION", semantic.OutcomePass)
	if !eval.Held() {
		t.Fatalf("usable posture must hold: %+v", eval.Summary)
	}
	if len(eval.Proposals) != 1 {
		t.Fatalf("proposals %d, want exactly one capability decision proposal", len(eval.Proposals))
	}
	p := eval.Proposals[0]
	if p.Type != "TRUST-USE-DECISION" || !p.Governance {
		t.Fatalf("proposal %+v, want TRUST-USE-DECISION with governance:true", p)
	}
	if res.Detail == "" {
		t.Fatal("resolution detail must be recorded")
	}
}

// TestTrustAssessSuspended covers fail-closed resolution of a suspended
// posture: it resolves as None, never as a positive (T-2 negative path;
// ADR-0134 D-4 failure discipline).
func TestTrustAssessSuspended(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, trustFixture),
		"  Posture Status: Active", "  Posture Status: Suspended")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ASSESS"})
	requireOutcome(t, eval, "TR-POSTURE-STATUS", semantic.OutcomeFailClosed)
	requireOutcome(t, eval, "TR-RESOLUTION", semantic.OutcomeFailClosed)
	if eval.Held() {
		t.Fatal("suspended posture must not hold")
	}
	if len(eval.Proposals) != 0 {
		t.Fatalf("suspended posture must not propose capability: %+v", eval.Proposals)
	}
}

// TestTrustAssessTerminated covers terminal resolution: termination never
// returns to use (T-2; register INV-3 read-only record).
func TestTrustAssessTerminated(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, trustFixture),
		"  Posture Status: Active", "  Posture Status: Terminated")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ASSESS"})
	requireOutcome(t, eval, "TR-POSTURE-STATUS", semantic.OutcomeFailClosed)
	requireOutcome(t, eval, "TR-RESOLUTION", semantic.OutcomeFailClosed)
	if eval.Held() {
		t.Fatal("terminated posture must not hold")
	}
}

// TestTrustAssessLineageUnavailable covers the lineage gate fail-closed
// branch: a posture that cannot be evaluated resolves as None, never as a
// positive (T-2; INV-2 fail-closed). The lineage gate is reached only by a
// positive level, so the fixture is mutated to Strong as well (the None
// branch of level resolution returns before the lineage gate).
func TestTrustAssessLineageUnavailable(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, replace(t, readFixture(t, trustFixture),
		"  Trust Level: None", "  Trust Level: Strong"),
		"  Lineage:\n    note: Lineage", "  Lineage:\n    availability: Unavailable")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ASSESS"})
	requireOutcome(t, eval, "TR-LINEAGE", semantic.OutcomeFailClosed)
	requireOutcome(t, eval, "TR-RESOLUTION", semantic.OutcomeFailClosed)
	if eval.Held() {
		t.Fatal("unavailable lineage must not hold")
	}
}

// TestTrustAssessLineagePartial covers the partial-lineage branch: the
// partial evaluation discipline is governance-configured and the runtime
// never resolves positive on partial lineage (NOT-EVALUABLE; the
// evaluation still holds — it completed, resolution was withheld).
func TestTrustAssessLineagePartial(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, replace(t, readFixture(t, trustFixture),
		"  Trust Level: None", "  Trust Level: Strong"),
		"  Lineage:\n    note: Lineage", "  Lineage:\n    availability: Partial")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ASSESS"})
	requireOutcome(t, eval, "TR-LINEAGE", semantic.OutcomeNotEvaluable)
	requireOutcome(t, eval, "TR-RESOLUTION", semantic.OutcomeNotEvaluable)
	if !eval.Held() {
		t.Fatalf("partial lineage withholds resolution but holds: %+v", eval.Summary)
	}
	if len(eval.Proposals) != 0 {
		t.Fatalf("partial lineage must not propose capability: %+v", eval.Proposals)
	}
}

// TestTrustInheritFailClosed covers the missing-parties branch (T-4
// fail-closed path).
func TestTrustInheritFailClosed(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, readFixture(t, trustFixture), nil, Action{Kind: "INHERIT"})
	requireOutcome(t, eval, "TR-INHERIT-PARTIES", semantic.OutcomeFailClosed)
	if eval.Held() {
		t.Fatal("missing inheritance parties must not hold")
	}
}

// TestTrustInheritSymmetryProhibited covers the named ADR-0134 D-4 failure
// symmetric inference: deriving the subject's posture toward the holder is
// refused (T-4; deterministic violation, never an evaluation of the claim).
func TestTrustInheritSymmetryProhibited(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, trustFixture),
		"  Holder: fb-trust-posture-record-001", "  Holder: holder-001")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "INHERIT", Params: map[string]string{
		"from": "fb-trust-posture-record-001",
		"to":   "holder-001",
	}})
	requireOutcome(t, eval, "TR-INHERIT-SYMMETRY", semantic.OutcomeViolation)
}

// TestTrustInheritDirectPosture covers the direct-posture branch: the
// parties match the recorded posture, so no inheritance applies and direct
// use is directed to ASSESS.
func TestTrustInheritDirectPosture(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, trustFixture),
		"  Holder: fb-trust-posture-record-001", "  Holder: holder-001")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "INHERIT", Params: map[string]string{
		"from": "holder-001",
		"to":   "fb-trust-posture-record-001",
	}})
	requireOutcome(t, eval, "TR-INHERIT-DIRECT", semantic.OutcomeObservation)
}

// TestTrustInheritTransitivityProhibited covers the named ADR-0134 D-2
// not-transitive property: trust does not compose across holders (T-4).
func TestTrustInheritTransitivityProhibited(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, readFixture(t, trustFixture), nil, Action{Kind: "INHERIT", Params: map[string]string{
		"from": "fabric-alpha",
		"to":   "fabric-gamma",
	}})
	requireOutcome(t, eval, "TR-INHERIT-TRANSITIVITY", semantic.OutcomeViolation)
}

// TestTrustBoundaryMissingTarget covers the fail-closed branch of boundary
// evaluation (T-4).
func TestTrustBoundaryMissingTarget(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, readFixture(t, trustFixture), nil, Action{Kind: "BOUNDARY"})
	requireOutcome(t, eval, "TR-BOUNDARY-TARGET", semantic.OutcomeFailClosed)
	if eval.Held() {
		t.Fatal("missing boundary target must not hold")
	}
}

// TestTrustBoundaryNotTransferable covers boundary enforcement: trust is
// never transferable across a bridge; connectivity is never trust (T-4).
func TestTrustBoundaryNotTransferable(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, readFixture(t, trustFixture), nil,
		Action{Kind: "BOUNDARY", Params: map[string]string{"target": "external-estate"}})
	requireOutcome(t, eval, "TR-BOUNDARY-TRANSFER", semantic.OutcomeViolation)
	requireOutcome(t, eval, "TR-BOUNDARY-SCOPE", semantic.OutcomeObservation)
}

// TestTrustAssessConfidenceThresholdAndDirection covers the two surfaces
// recorded between level resolution and the lineage gate: the
// governance-configured confidence threshold is never resolved, and the
// posture direction is recorded as directed Holder → Subject with symmetric
// and transitive inference prohibited.
func TestTrustAssessConfidenceThresholdAndDirection(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, replace(t, readFixture(t, trustFixture),
		"  Trust Level: None", "  Trust Level: Strong"),
		"  Lineage:\n    note: Lineage", "  Lineage:\n    availability: Full")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ASSESS"})
	requireOutcome(t, eval, "TR-CONFIDENCE-THRESHOLD", semantic.OutcomeNotEvaluable)
	dir := requireOutcome(t, eval, "TR-DIRECTION", semantic.OutcomeObservation)
	assertContains(t, "TR-DIRECTION", dir.Detail,
		"fb-trust-posture-record-001 → fb-trust-posture-record-001")
	assertContains(t, "TR-DIRECTION", dir.Detail, "prohibited")
}

// TestTrustNoCache covers the no-cache verification (T-3 in the
// commission's trust discipline; Trust Never Cycled doctrine, ADR-0134
// D-4): the same runtime first assesses the None posture, then a Strong
// posture — outcomes follow the current record state on every assessment;
// no trust state is held between evaluations.
func TestTrustNoCache(t *testing.T) {
	rt := newTestRuntime(t)
	none := readFixture(t, trustFixture)
	strong := replace(t, replace(t, none,
		"  Trust Level: None", "  Trust Level: Strong"),
		"  Lineage:\n    note: Lineage", "  Lineage:\n    availability: Full")

	first := mustRun(t, rt, none, nil, Action{Kind: "ASSESS"})
	if !first.Held() || len(first.Proposals) != 0 {
		t.Fatalf("first assessment (None) unexpected: %+v", first.Summary)
	}
	requireOutcome(t, first, "TR-EVAL-AT-USE", semantic.OutcomePass)

	second := mustRun(t, rt, strong, nil, Action{Kind: "ASSESS"})
	if len(second.Proposals) != 1 {
		t.Fatalf("second assessment (Strong) must propose capability per current record state: %+v", second.Summary)
	}
	requireOutcome(t, second, "TR-EVAL-AT-USE", semantic.OutcomePass)

	// A third assessment of the None posture again resolves without a
	// proposal: the runtime never retained the Strong posture.
	third := mustRun(t, rt, none, nil, Action{Kind: "ASSESS"})
	if len(third.Proposals) != 0 || !third.Held() {
		t.Fatalf("third assessment (None) must follow current record state: %+v", third.Summary)
	}
}

// TestTrustEstatePolicyHook covers the X-12 consumption hook on trust
// evaluation: an estate_policy action parameter records X-12 consumption
// and the outcome binds to the event.
func TestTrustEstatePolicyHook(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, readFixture(t, trustFixture), nil, Action{
		Kind:   "ASSESS",
		Params: map[string]string{"estate_policy": "estate-vitality-policy"},
	})
	hook := requireOutcome(t, eval, "X12-CONSUMED", semantic.OutcomeObservation)
	if hook.OwningADR == "" {
		t.Fatal("X-12 consumption outcome must carry owning-ADR provenance")
	}
}
