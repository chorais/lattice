package behaviour

import (
	"testing"

	"github.com/chorais/lattice/internal/semantic"
)

// X-12 Estate Policy Pack Consumption tests (ECOS-F:5:3 T-8 behavioural
// execution, T-13 determinism).

const estateFixture = "fe-health-records-positive-full.yaml"

// TestEstatePolicyEmptyBasis covers the accepted fixture: an empty basis
// is a lawful surface — no policy, no health record and no obligation
// (ADR-0138 D-1); consumption posture is recorded and never cached.
func TestEstatePolicyEmptyBasis(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, readFixture(t, estateFixture), nil, Action{Kind: "ESTATE-POLICY"})
	if eval.Behaviour != BehavEstatePolicy {
		t.Fatalf("behaviour %q, want %q", eval.Behaviour, BehavEstatePolicy)
	}
	requireOutcome(t, eval, "X12-BASIS-PRESENCE", semantic.OutcomePass)
	requireOutcome(t, eval, "X12-CONSUMPTION-POSTURE", semantic.OutcomeObservation)
	if eval.Summary.Violation != 0 || eval.Summary.FailClosed != 0 {
		t.Fatalf("empty basis must be lawful: %+v", eval.Summary)
	}
	if !eval.Held() {
		t.Fatalf("empty basis must hold: %+v", eval.Summary)
	}
}

// TestEstatePolicyConsumesDeclaredSurfaces covers consumption of vitality,
// retention and decay surfaces (T-8): each declared surface is recorded as
// a consumed evaluation input, and policy values are never evaluated into
// grants.
func TestEstatePolicyConsumesDeclaredSurfaces(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, estateFixture),
		"  Estate Policy Basis: {}",
		"  Estate Policy Basis:\n"+
			"    estate-vitality:\n"+
			"      policy: vitality-policy\n"+
			"    estate-retention:\n"+
			"      policy: retention-policy\n"+
			"    estate-decay:\n"+
			"      policy: decay-policy")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ESTATE-POLICY"})
	requireOutcome(t, eval, "X12-BASIS-PRESENCE", semantic.OutcomePass)
	requireOutcome(t, eval, "X12-VITALITY-CONSUMED", semantic.OutcomeObservation)
	requireOutcome(t, eval, "X12-RETENTION-CONSUMED", semantic.OutcomeObservation)
	requireOutcome(t, eval, "X12-DECAY-CONSUMED", semantic.OutcomeObservation)
	requireOutcome(t, eval, "X12-CONSUMPTION-POSTURE", semantic.OutcomeObservation)
	if !eval.Held() {
		t.Fatalf("declared surfaces must hold: %+v", eval.Summary)
	}
	if len(eval.Proposals) != 0 {
		t.Fatalf("policy consumption must not propose grants: %+v", eval.Proposals)
	}
}

// TestEstatePolicyUnresolvedSurface covers the unresolved-surface branch:
// an entry declaring no recognised vitality, retention or decay surface is
// recorded as unresolved, never silently dropped (nothing ambient).
func TestEstatePolicyUnresolvedSurface(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, estateFixture),
		"  Estate Policy Basis: {}",
		"  Estate Policy Basis:\n"+
			"    unmapped-surface:\n"+
			"      policy: something-else")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ESTATE-POLICY"})
	requireOutcome(t, eval, "X12-POLICY-UNRESOLVED", semantic.OutcomeObservation)
	requireOutcome(t, eval, "X12-CONSUMPTION-POSTURE", semantic.OutcomeObservation)
	if !eval.Held() {
		t.Fatalf("unresolved surface is an observation and must hold: %+v", eval.Summary)
	}
}

// TestEstatePolicyDeterminism covers the determinism discipline (T-13):
// identical inputs render byte-identical evidence across runs.
func TestEstatePolicyDeterminism(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, estateFixture),
		"  Estate Policy Basis: {}",
		"  Estate Policy Basis:\n"+
			"    estate-vitality:\n"+
			"      policy: vitality-policy")
	first := mustRun(t, rt, doc, nil, Action{Kind: "ESTATE-POLICY"}).Evidence()
	second := mustRun(t, rt, doc, nil, Action{Kind: "ESTATE-POLICY"}).Evidence()
	if first != second {
		t.Fatal("estate-policy evidence is not byte-identical across runs")
	}
}

// TestEstatePolicyRetentionReferencesClassification covers the retention
// detail surface: per-estate retention is referenced through the record's
// Record Classification under governance policy.
func TestEstatePolicyRetentionReferencesClassification(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, estateFixture),
		"  Estate Policy Basis: {}",
		"  Estate Policy Basis:\n"+
			"    estate-retention:\n"+
			"      policy: retention-policy")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ESTATE-POLICY"})
	ret := requireOutcome(t, eval, "X12-RETENTION-CONSUMED", semantic.OutcomeObservation)
	assertContains(t, "X12-RETENTION-CONSUMED", ret.Detail, "Retained-Operational")
}
