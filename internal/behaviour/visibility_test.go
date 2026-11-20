package behaviour

import (
	"testing"

	"github.com/chorais/lattice/internal/semantic"
)

// B-7 Visibility Evaluation & Propagation tests (ECOS-F:5:3 T-4, T-5, T-6,
// T-7 no-cache verification, T-9 determinism, T-11 integration).

const assertionFixture = "assertion-positive-full.yaml"
const collectionFixture = "fa-collection-positive-full.yaml"

// TestVisibilityAssertionAccessStandard covers positive-path access over
// the accepted fixture: the marker is recorded, the access determination
// is proposed to governance and never granted by the runtime (T-4/T-9
// positive path; Engines Propose, Governance Decides).
func TestVisibilityAssertionAccessStandard(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, readFixture(t, assertionFixture), nil, Action{Kind: "ACCESS"})
	if eval.Behaviour != BehavVisibility {
		t.Fatalf("behaviour %q, want %q", eval.Behaviour, BehavVisibility)
	}
	requireOutcome(t, eval, "VIS-EVAL-AT-ACCESS", semantic.OutcomePass)
	requireOutcome(t, eval, "VIS-CLASS-DETERMINATION", semantic.OutcomeNotEvaluable)
	requireOutcome(t, eval, "VIS-RESOLUTION", semantic.OutcomePass)
	if !eval.Held() {
		t.Fatalf("standard classification must hold: %+v", eval.Summary)
	}
	if len(eval.Proposals) != 1 {
		t.Fatalf("proposals %d, want exactly one access-determination proposal", len(eval.Proposals))
	}
	p := eval.Proposals[0]
	if p.Type != "VISIBILITY-ACCESS-DECISION" || !p.Governance {
		t.Fatalf("proposal %+v, want VISIBILITY-ACCESS-DECISION with governance:true", p)
	}
}

// TestVisibilityAssertionDuplicateClassification covers the ambiguity
// branch: duplicate marker keys pass layer-1 conformance (verified: gen
// conformance preserves duplicate keys), so the ambiguity is a reachable
// layer-2 condition and resolves fail-closed (ADR-0133 D-9).
func TestVisibilityAssertionDuplicateClassification(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, assertionFixture),
		"  Visibility Classification: Standard",
		"  Visibility Classification: Standard\n  Visibility Classification: Standard")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ACCESS"})
	requireOutcome(t, eval, "VIS-CLASS-AMBIGUITY", semantic.OutcomeFailClosed)
	requireOutcome(t, eval, "VIS-RESOLUTION", semantic.OutcomeFailClosed)
	if eval.Held() {
		t.Fatal("ambiguous classification must not hold")
	}
	if len(eval.Proposals) != 0 {
		t.Fatalf("denied access must not propose a grant: %+v", eval.Proposals)
	}
}

// TestVisibilityAssertionMeshReserved covers the Mesh reservation gate:
// Mesh is reserved and inactive (ADR-0136 D-5; CAND-0135-NQ2) and an
// access claim carrying it denies fail-closed.
func TestVisibilityAssertionMeshReserved(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, assertionFixture),
		"  Visibility Classification: Standard", "  Visibility Classification: Mesh")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ACCESS"})
	requireOutcome(t, eval, "VIS-CLASS-MESH", semantic.OutcomeFailClosed)
	requireOutcome(t, eval, "VIS-RESOLUTION", semantic.OutcomeFailClosed)
	if eval.Held() {
		t.Fatal("reserved-class access claim must not hold")
	}
}

// TestVisibilityAssertionNoCache covers the no-cache verification (T-7 in
// the commission's visibility discipline; Visibility Evaluated At Access,
// ADR-0133 D-3): the same runtime first evaluates a Standard marker, then
// a Mesh marker — the outcomes follow the current record state on every
// access; no visibility outcome is cached between accesses.
func TestVisibilityAssertionNoCache(t *testing.T) {
	rt := newTestRuntime(t)
	standard := readFixture(t, assertionFixture)
	mesh := replace(t, standard,
		"  Visibility Classification: Standard", "  Visibility Classification: Mesh")

	first := mustRun(t, rt, standard, nil, Action{Kind: "ACCESS"})
	requireOutcome(t, first, "VIS-RESOLUTION", semantic.OutcomePass)

	second := mustRun(t, rt, mesh, nil, Action{Kind: "ACCESS"})
	requireOutcome(t, second, "VIS-RESOLUTION", semantic.OutcomeFailClosed)

	// A third access of the Standard document again resolves positively:
	// the runtime never retained the Mesh denial.
	third := mustRun(t, rt, standard, nil, Action{Kind: "ACCESS"})
	requireOutcome(t, third, "VIS-RESOLUTION", semantic.OutcomePass)
}

// TestVisibilityCollectionAccessNoParams covers collection access without
// a propagation path: policy expression not-evaluable (ADR-0125 D-3),
// lifecycle posture recorded (D-7), propagation scope observation, and the
// determination proposed to governance.
func TestVisibilityCollectionAccessNoParams(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, readFixture(t, collectionFixture), nil, Action{Kind: "ACCESS"})
	requireOutcome(t, eval, "VIS-EVAL-AT-ACCESS", semantic.OutcomePass)
	requireOutcome(t, eval, "VIS-POLICY-EXPRESSION", semantic.OutcomeNotEvaluable)
	requireOutcome(t, eval, "VIS-COLLECTION-LIFECYCLE", semantic.OutcomeObservation)
	requireOutcome(t, eval, "VIS-PROPAGATION-SCOPE", semantic.OutcomeObservation)
	requireOutcome(t, eval, "VIS-RESOLUTION", semantic.OutcomeNotEvaluable)
	if !eval.Held() {
		t.Fatalf("collection access must hold: %+v", eval.Summary)
	}
	if len(eval.Proposals) != 1 {
		t.Fatalf("proposals %d, want exactly one access-determination proposal", len(eval.Proposals))
	}
}

// TestVisibilityCollectionAccessRestrictedLifecycle covers a boundary
// condition: the Restricted lifecycle carries its D-7 state meaning
// (constrained access) at access time (T-11 boundary-condition
// validation).
func TestVisibilityCollectionAccessRestrictedLifecycle(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, collectionFixture),
		"  Lifecycle: Draft", "  Lifecycle: Restricted")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "ACCESS"})
	lc := requireOutcome(t, eval, "VIS-COLLECTION-LIFECYCLE", semantic.OutcomeObservation)
	assertContains(t, "VIS-COLLECTION-LIFECYCLE", lc.Detail, "constrained access")
}

// TestVisibilityCollectionPropagationNarrowing covers positive propagation
// along a resolved member path: monotonic narrowing, never widening, no
// rescue (ADR-0133 D-4) — and visibility still never granted.
func TestVisibilityCollectionPropagationNarrowing(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, collectionFixture)
	member := readFixture(t, assertionFixture)
	view := viewWith(t, rt, collection, member)
	eval := mustRun(t, rt, collection, view, Action{
		Kind: "ACCESS",
		Params: map[string]string{
			"member_class": "FA-ASSERTION",
			"member_id":    "asrt-positive-001",
		},
	})
	requireOutcome(t, eval, "VIS-PROPAGATION-NARROWING", semantic.OutcomePass)
	if !eval.Held() {
		t.Fatalf("resolved propagation must hold: %+v", eval.Summary)
	}
}

// TestVisibilityCollectionPropagationGhost covers the unresolved-member
// branch: the ghost-reference posture (G-7 A-3) is recorded as an
// observation and visibility never widens to rescue the path.
func TestVisibilityCollectionPropagationGhost(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, collectionFixture)
	view := viewWith(t, rt, collection)
	eval := mustRun(t, rt, collection, view, Action{
		Kind: "ACCESS",
		Params: map[string]string{
			"member_class": "FA-ASSERTION",
			"member_id":    "asrt-does-not-exist",
		},
	})
	requireOutcome(t, eval, "VIS-PROPAGATION-GHOST", semantic.OutcomeObservation)
}

// TestVisibilityCollectionPropagationForbiddenClass covers the member-class
// gate: a class outside the closed member set is refused as a violation
// (ADR-0125 member discipline).
func TestVisibilityCollectionPropagationForbiddenClass(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, collectionFixture)
	view := viewWith(t, rt, collection)
	eval := mustRun(t, rt, collection, view, Action{
		Kind: "ACCESS",
		Params: map[string]string{
			"member_class": "FA-PERSPECTIVE",
			"member_id":    "fa-perspective-001",
		},
	})
	requireOutcome(t, eval, "VIS-PROPAGATION-CLASS", semantic.OutcomeViolation)
}

// TestVisibilityPropagationMissingTargetID covers the fail-closed branch
// where only one half of the member path is supplied.
func TestVisibilityPropagationMissingTargetID(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, readFixture(t, collectionFixture), nil, Action{
		Kind:   "ACCESS",
		Params: map[string]string{"member_class": "FA-ASSERTION"},
	})
	requireOutcome(t, eval, "VIS-PROPAGATION-TARGET", semantic.OutcomeFailClosed)
	if eval.Held() {
		t.Fatal("half-supplied propagation path must not hold")
	}
}

// assertContains is a local detail-text assertion helper.
func assertContains(t *testing.T, rule, detail, want string) {
	t.Helper()
	if len(detail) < len(want) {
		t.Fatalf("outcome %s detail %q does not contain %q", rule, detail, want)
	}
	for i := 0; i+len(want) <= len(detail); i++ {
		if detail[i:i+len(want)] == want {
			return
		}
	}
	t.Fatalf("outcome %s detail %q does not contain %q", rule, detail, want)
}
