package behaviour

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/semantic"
)

const fixturesDir = "../../tests/fixtures/generated"

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixturesDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return b
}

func newTestRuntime(t *testing.T) *Runtime {
	t.Helper()
	e, err := semantic.New()
	if err != nil {
		t.Fatalf("load semantic corpus: %v", err)
	}
	rt, err := New(e)
	if err != nil {
		t.Fatalf("build behaviour runtime: %v", err)
	}
	return rt
}

func mustRun(t *testing.T, rt *Runtime, doc []byte, view *semantic.CorpusView, action Action) *Evaluation {
	t.Helper()
	eval, err := rt.Evaluate(doc, view, action)
	if err != nil {
		t.Fatalf("evaluate %s: %v", action.Kind, err)
	}
	return eval
}

func findOutcome(t *testing.T, eval *Evaluation, rule string) *semantic.Outcome {
	t.Helper()
	for i := range eval.Outcomes {
		if eval.Outcomes[i].Rule == rule {
			return &eval.Outcomes[i]
		}
	}
	return nil
}

func findProposal(t *testing.T, eval *Evaluation, typ string) *Proposal {
	t.Helper()
	for i := range eval.Proposals {
		if eval.Proposals[i].Type == typ {
			return &eval.Proposals[i]
		}
	}
	return nil
}

func requireOutcome(t *testing.T, eval *Evaluation, rule string, kind semantic.OutcomeKind) *semantic.Outcome {
	t.Helper()
	o := findOutcome(t, eval, rule)
	if o == nil {
		t.Fatalf("outcome %s not found in evaluation of %s", rule, eval.Action.Kind)
	}
	if o.Kind != kind {
		t.Fatalf("outcome %s: kind %s, want %s (detail: %s)", rule, o.Kind, kind, o.Detail)
	}
	return o
}

func replace(t *testing.T, doc []byte, old, new string) []byte {
	t.Helper()
	s := string(doc)
	if !strings.Contains(s, old) {
		t.Fatalf("mutation source %q not found in fixture", old)
	}
	return []byte(strings.Replace(s, old, new, 1))
}

// viewWith builds a realised-record view from the given documents.
func viewWith(t *testing.T, rt *Runtime, docs ...[]byte) *semantic.CorpusView {
	t.Helper()
	view := semantic.NewCorpusView(rt.corpus)
	for i, doc := range docs {
		if err := view.AddDocument(doc); err != nil {
			t.Fatalf("view document %d: %v", i, err)
		}
	}
	return view
}

// --- Behaviour gates ------------------------------------------------------

func TestGateNotYAML(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, []byte("{invalid: [unclosed"), nil, Action{Kind: "CHALLENGE"})
	if eval.Held() {
		t.Fatal("evaluation held on unparseable document")
	}
	o := requireOutcome(t, eval, "BEHAVIOUR-GATE-ENVELOPE", semantic.OutcomeFailClosed)
	if !strings.Contains(o.Detail, "not parseable YAML") {
		t.Fatalf("gate detail: %s", o.Detail)
	}
}

func TestGateNotEnvelope(t *testing.T) {
	rt := newTestRuntime(t)
	eval := mustRun(t, rt, []byte("- just\n- a\n- list\n"), nil, Action{Kind: "CHALLENGE"})
	if eval.Held() {
		t.Fatal("evaluation held on non-envelope document")
	}
	requireOutcome(t, eval, "BEHAVIOUR-GATE-ENVELOPE", semantic.OutcomeFailClosed)
}

func TestGateLayer1Conformance(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "negative-missing-required.yaml")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "CHALLENGE"})
	if eval.Held() {
		t.Fatal("evaluation held on layer-1 rejected document")
	}
	requireOutcome(t, eval, "BEHAVIOUR-GATE-LAYER-1", semantic.OutcomeFailClosed)
}

func TestGateUnknownAction(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "TRANSMUTE"})
	requireOutcome(t, eval, "BEHAVIOUR-GATE-ACTION", semantic.OutcomeFailClosed)
}

func TestGateClassWithoutBehaviour(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-perspective-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "CHALLENGE"})
	requireOutcome(t, eval, "BEHAVIOUR-GATE-ACTION", semantic.OutcomeFailClosed)
}

// --- B-2: Fact-Status Ladder ----------------------------------------------

func TestLadderChallengePositive(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "CHALLENGE"})
	if !eval.Held() || eval.Summary.Violation != 0 {
		t.Fatalf("challenge held=%v violations=%d", eval.Held(), eval.Summary.Violation)
	}
	requireOutcome(t, eval, "FS-CHALLENGE-ADMISSIBLE", semantic.OutcomePass)
	p := findProposal(t, eval, "REVIEW-REQUIRED")
	if p == nil || !p.Governance {
		t.Fatal("REVIEW-REQUIRED governance proposal missing")
	}
	if p.Subject != "asrt-positive-001" {
		t.Fatalf("proposal subject %q", p.Subject)
	}
}

func TestLadderChallengeApexThreshold(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Fact Status: Evidenced", "Fact Status: Incontrovertible")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "CHALLENGE"})
	requireOutcome(t, eval, "FS-CHALLENGE-THRESHOLD", semantic.OutcomeObservation)
}

func TestLadderPromotePositive(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:  "PROMOTE",
		Actor: "human-reviewer",
		Params: map[string]string{
			"to":     "Authorised",
			"reason": "governance review accepted the evidence",
		},
	})
	if eval.Summary.Violation != 0 || eval.Summary.NotEvaluable != 0 {
		t.Fatalf("violations=%d not_evaluable=%d", eval.Summary.Violation, eval.Summary.NotEvaluable)
	}
	requireOutcome(t, eval, "FS-PROMOTION-LAWFUL", semantic.OutcomePass)
	p := findProposal(t, eval, "LADDER-PROMOTION")
	if p == nil || !p.Governance {
		t.Fatal("LADDER-PROMOTION governance proposal missing")
	}
}

func TestLadderPromoteBySynthesis(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Fact Status: Evidenced", "Fact Status: Accepted")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "PROMOTE",
		Actor:  "synthesis",
		Params: map[string]string{"to": "Evidenced", "reason": "synthesised"},
	})
	// An upward ladder move by a synthesis actor is still unlawful:
	// synthesis products are recorded at the Supposed position only.
	requireOutcome(t, eval, "FS-PROMOTION-AUTHORITY", semantic.OutcomeViolation)
}

func TestLadderPromoteBySystemProcess(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "PROMOTE",
		Actor:  "system-process",
		Params: map[string]string{"to": "Authorised", "reason": "automated"},
	})
	requireOutcome(t, eval, "FS-PROMOTION-AUTHORITY", semantic.OutcomeViolation)
}

func TestLadderPromoteSkipRung(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "PROMOTE",
		Actor:  "human-reviewer",
		Params: map[string]string{"to": "Incontrovertible", "reason": "apex claim"},
	})
	requireOutcome(t, eval, "FS-RUNG-EXPECTATIONS", semantic.OutcomeNotEvaluable)
	if findProposal(t, eval, "LADDER-PROMOTION") == nil {
		t.Fatal("skip-rung promotion proposal missing")
	}
}

func TestLadderPromoteToEvidenced(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Fact Status: Evidenced", "Fact Status: Accepted")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "PROMOTE",
		Actor:  "human-reviewer",
		Params: map[string]string{"to": "Evidenced", "reason": "verified"},
	})
	requireOutcome(t, eval, "FS-EVIDENCE-CRITERIA", semantic.OutcomeNotEvaluable)
	if findProposal(t, eval, "LADDER-PROMOTION") == nil {
		t.Fatal("evidence-criteria promotion proposal missing")
	}
}

func TestLadderPromoteMissingReason(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "PROMOTE",
		Actor:  "human-reviewer",
		Params: map[string]string{"to": "Authorised"},
	})
	requireOutcome(t, eval, "FS-PROMOTION-REASON", semantic.OutcomeViolation)
}

func TestLadderPromoteDownward(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "PROMOTE",
		Actor:  "human-reviewer",
		Params: map[string]string{"to": "Accepted", "reason": "regression"},
	})
	requireOutcome(t, eval, "FS-LADDER-MONOTONIC", semantic.OutcomeViolation)
}

func TestLadderPromoteInvalidTarget(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "PROMOTE",
		Actor:  "human-reviewer",
		Params: map[string]string{"to": "Omniscient", "reason": "overreach"},
	})
	requireOutcome(t, eval, "FS-LADDER-MEMBERSHIP", semantic.OutcomeViolation)
}

func TestLadderPromoteAtApex(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Fact Status: Evidenced", "Fact Status: Incontrovertible")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "PROMOTE",
		Actor:  "human-reviewer",
		Params: map[string]string{"to": "Authorised", "reason": "impossible"},
	})
	requireOutcome(t, eval, "FS-LADDER-APEX", semantic.OutcomeViolation)
}

func TestLadderDemotePositive(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind: "DEMOTE",
		Params: map[string]string{
			"to":           "Accepted",
			"reason_class": "evidence-disproven",
		},
	})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "FS-DEMOTION-LAWFUL", semantic.OutcomePass)
	p := findProposal(t, eval, "LADDER-DEMOTION")
	if p == nil || !p.Governance {
		t.Fatal("LADDER-DEMOTION governance proposal missing")
	}
}

func TestLadderDemoteForbiddenClass(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "DEMOTE",
		Params: map[string]string{"to": "Accepted", "reason_class": "challenge-only"},
	})
	requireOutcome(t, eval, "FS-DEMOTION-FORBIDDEN-CLASS", semantic.OutcomeViolation)
}

func TestLadderDemoteUnknownClass(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "DEMOTE",
		Params: map[string]string{"to": "Accepted", "reason_class": "vibes"},
	})
	requireOutcome(t, eval, "FS-DEMOTION-CLASS", semantic.OutcomeNotEvaluable)
}

func TestLadderDemoteAtBase(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Fact Status: Evidenced", "Fact Status: Supposed")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "DEMOTE",
		Params: map[string]string{"to": "Supposed", "reason_class": "evidence-disproven"},
	})
	requireOutcome(t, eval, "FS-LADDER-BASE", semantic.OutcomeViolation)
}

func TestLadderReviewOutcome(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "REVIEW-OUTCOME",
		Params: map[string]string{"outcome": "Status Maintained"},
	})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "FS-REVIEW-OUTCOME-LAWFUL", semantic.OutcomePass)
	p := findProposal(t, eval, "REVIEW-OUTCOME-RECORD")
	if p == nil || !p.Governance {
		t.Fatal("REVIEW-OUTCOME-RECORD governance proposal missing")
	}
}

func TestLadderReviewOutcomeSplitObservation(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "REVIEW-OUTCOME",
		Params: map[string]string{"outcome": "Status Split"},
	})
	requireOutcome(t, eval, "FS-REVIEW-SPLIT", semantic.OutcomeObservation)
}

func TestLadderReviewOutcomeInvalid(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "REVIEW-OUTCOME",
		Params: map[string]string{"outcome": "Status Vibed"},
	})
	requireOutcome(t, eval, "FS-REVIEW-OUTCOME-ENUM", semantic.OutcomeViolation)
}

func TestLadderDeterminism(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	action := Action{
		Kind:   "PROMOTE",
		Actor:  "human-reviewer",
		Params: map[string]string{"to": "Authorised", "reason": "governance review"},
	}
	first := mustRun(t, rt, doc, nil, action).Evidence()
	second := mustRun(t, rt, doc, nil, action).Evidence()
	if first != second {
		t.Fatal("ladder evaluation is not deterministic (evidence not byte-identical)")
	}
}

// --- B-3: Relationship Lifecycle ------------------------------------------

func TestRelationshipCreatePositive(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-relationship-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "CREATE"})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "RL-CREATION-LAWFUL", semantic.OutcomePass)
}

func TestRelationshipCreateWrongStage(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fa-relationship-positive-full.yaml"),
		"Lifecycle: Proposed", "Lifecycle: Accepted")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "CREATE"})
	requireOutcome(t, eval, "RL-CREATION-STAGE", semantic.OutcomeViolation)
}

func TestRelationshipCreateWrongAcceptance(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fa-relationship-positive-full.yaml"),
		"Relationship Acceptance State: Proposed", "Relationship Acceptance State: Accepted")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "CREATE"})
	requireOutcome(t, eval, "RL-CREATION-ACCEPTANCE", semantic.OutcomeViolation)
}

func TestRelationshipTransitionPositive(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-relationship-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "TRANSITION",
		Params: map[string]string{"to": "Accepted"},
	})
	requireOutcome(t, eval, "RL-TRANSITION-LAWFUL", semantic.OutcomePass)
	p := findProposal(t, eval, "RELATIONSHIP-TRANSITION")
	if p == nil || !p.Governance {
		t.Fatal("governance transition proposal missing for Proposed → Accepted")
	}
}

func TestRelationshipTransitionRetirement(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fa-relationship-positive-full.yaml"),
		"Lifecycle: Proposed", "Lifecycle: Accepted")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "TRANSITION",
		Params: map[string]string{"to": "Retirement"},
	})
	requireOutcome(t, eval, "RL-TRANSITION-LAWFUL", semantic.OutcomePass)
	p := findProposal(t, eval, "RELATIONSHIP-RETIREMENT")
	if p == nil || !p.Governance {
		t.Fatal("RELATIONSHIP-RETIREMENT governance proposal missing")
	}
	if !strings.Contains(p.Detail, "never deletion") {
		t.Fatalf("retirement detail: %s", p.Detail)
	}
}

func TestRelationshipTransitionInvalidEdge(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-relationship-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "TRANSITION",
		Params: map[string]string{"to": "Decay"},
	})
	requireOutcome(t, eval, "RL-TRANSITION-TABLE", semantic.OutcomeViolation)
}

func TestRelationshipTransitionTerminal(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fa-relationship-positive-full.yaml"),
		"Lifecycle: Proposed", "Lifecycle: Retirement")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "TRANSITION",
		Params: map[string]string{"to": "Evolving"},
	})
	requireOutcome(t, eval, "RL-TRANSITION-TABLE", semantic.OutcomeViolation)
}

func TestRelationshipTransitionInvalidTarget(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-relationship-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "TRANSITION",
		Params: map[string]string{"to": "Zombie"},
	})
	requireOutcome(t, eval, "RL-STAGE-MEMBERSHIP", semantic.OutcomeViolation)
}

func TestRelationshipAcceptanceMove(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-relationship-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "ACCEPTANCE-MOVE",
		Params: map[string]string{"to": "Evidenced"},
	})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "RL-ACCEPTANCE-LAWFUL", semantic.OutcomePass)
	requireOutcome(t, eval, "RL-ACCEPTANCE-ADJACENCY", semantic.OutcomeNotEvaluable)
	p := findProposal(t, eval, "ACCEPTANCE-EVOLUTION")
	if p == nil || !p.Governance {
		t.Fatal("ACCEPTANCE-EVOLUTION governance proposal missing")
	}
}

func TestRelationshipAcceptanceStasis(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-relationship-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "ACCEPTANCE-MOVE",
		Params: map[string]string{"to": "Proposed"},
	})
	requireOutcome(t, eval, "RL-ACCEPTANCE-STASIS", semantic.OutcomeViolation)
}

func TestRelationshipAcceptanceInvalid(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-relationship-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "ACCEPTANCE-MOVE",
		Params: map[string]string{"to": "Omniscient"},
	})
	requireOutcome(t, eval, "RL-ACCEPTANCE-MEMBERSHIP", semantic.OutcomeViolation)
}

func TestRelationshipChallenge(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-relationship-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "CHALLENGE"})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "RL-CHALLENGE-ADMISSIBLE", semantic.OutcomePass)
	requireOutcome(t, eval, "RL-CHALLENGE-STATE", semantic.OutcomePass)
	if findProposal(t, eval, "REVIEW-REQUIRED") == nil {
		t.Fatal("REVIEW-REQUIRED proposal missing")
	}
}

func TestRelationshipDeterminism(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-relationship-positive-full.yaml")
	action := Action{Kind: "ACCEPTANCE-MOVE", Params: map[string]string{"to": "Accepted"}}
	first := mustRun(t, rt, doc, nil, action).Evidence()
	second := mustRun(t, rt, doc, nil, action).Evidence()
	if first != second {
		t.Fatal("relationship evaluation is not deterministic (evidence not byte-identical)")
	}
}

// --- B-4: Collection Behaviour --------------------------------------------

func TestCollectionMembershipPositive(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	member := readFixture(t, "assertion-positive-full.yaml")
	view := viewWith(t, rt, collection, member)
	eval := mustRun(t, rt, collection, view, Action{
		Kind: "MEMBERSHIP",
		Params: map[string]string{
			"target_class":    "FA-ASSERTION",
			"identifier":      "asrt-positive-001",
			"membership_type": "Manual",
		},
	})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "CB-MEMBERSHIP-LAWFUL", semantic.OutcomePass)
	p := findProposal(t, eval, "MEMBERSHIP-ADMISSION")
	if p == nil {
		t.Fatal("MEMBERSHIP-ADMISSION proposal missing")
	}
	if p.Governance {
		t.Fatal("membership admission is a curation act, not a governance decision")
	}
}

func TestCollectionMembershipWithoutView(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind: "MEMBERSHIP",
		Params: map[string]string{
			"target_class":    "FA-ASSERTION",
			"identifier":      "asrt-positive-001",
			"membership_type": "Manual",
		},
	})
	requireOutcome(t, eval, "CB-COLLECTION-UNRESOLVED", semantic.OutcomeObservation)
}

func TestCollectionMembershipMemberUnresolved(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	view := viewWith(t, rt, collection)
	eval := mustRun(t, rt, collection, view, Action{
		Kind: "MEMBERSHIP",
		Params: map[string]string{
			"target_class":    "FA-ASSERTION",
			"identifier":      "asrt-does-not-exist",
			"membership_type": "Manual",
		},
	})
	requireOutcome(t, eval, "CB-MEMBER-UNRESOLVED", semantic.OutcomeObservation)
}

func TestCollectionMembershipInvalidType(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	view := viewWith(t, rt, collection, readFixture(t, "assertion-positive-full.yaml"))
	eval := mustRun(t, rt, collection, view, Action{
		Kind: "MEMBERSHIP",
		Params: map[string]string{
			"target_class":    "FA-ASSERTION",
			"identifier":      "asrt-positive-001",
			"membership_type": "Imported",
		},
	})
	// Register truth: the Membership Rules enum is Manual / Rule Derived /
	// Query Derived / Hybrid — "Imported" is not a member (ADR-0125 D-6).
	requireOutcome(t, eval, "CB-MEMBERSHIP-TYPE", semantic.OutcomeViolation)
}

func TestCollectionMembershipForbiddenClass(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	view := viewWith(t, rt, collection)
	eval := mustRun(t, rt, collection, view, Action{
		Kind: "MEMBERSHIP",
		Params: map[string]string{
			"target_class":    "FA-PERSPECTIVE",
			"identifier":      "fa-perspective-000",
			"membership_type": "Manual",
		},
	})
	requireOutcome(t, eval, "CB-MEMBER-TYPE", semantic.OutcomeViolation)
}

func TestCollectionMembershipMissingIdentity(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind: "MEMBERSHIP",
		Params: map[string]string{
			"target_class":    "FA-ASSERTION",
			"membership_type": "Manual",
		},
	})
	requireOutcome(t, eval, "CB-MEMBER-IDENTITY", semantic.OutcomeViolation)
}

func TestCollectionParentPositive(t *testing.T) {
	rt := newTestRuntime(t)
	child := readFixture(t, "fa-collection-positive-full.yaml")
	parent := replace(t, readFixture(t, "fa-collection-positive-full.yaml"),
		"Id: fa-collection-001", "Id: fa-collection-002")
	view := viewWith(t, rt, child, parent)
	eval := mustRun(t, rt, child, view, Action{
		Kind:   "PARENT",
		Params: map[string]string{"identifier": "fa-collection-002"},
	})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "CB-PARENT-LAWFUL", semantic.OutcomePass)
	if findProposal(t, eval, "HIERARCHY-ASSIGNMENT") == nil {
		t.Fatal("HIERARCHY-ASSIGNMENT proposal missing")
	}
}

func TestCollectionParentSelf(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	view := viewWith(t, rt, collection)
	eval := mustRun(t, rt, collection, view, Action{
		Kind:   "PARENT",
		Params: map[string]string{"identifier": "fa-collection-001"},
	})
	requireOutcome(t, eval, "CB-PARENT-SELF", semantic.OutcomeViolation)
}

func TestCollectionParentSingle(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fa-collection-positive-full.yaml"),
		"Lineage: {}",
		"Lineage:\n    Parent Collection:\n      target_class: FA-COLLECTION\n      identifier: fa-collection-002")
	view := viewWith(t, rt, doc)
	eval := mustRun(t, rt, doc, view, Action{
		Kind:   "PARENT",
		Params: map[string]string{"identifier": "fa-collection-003"},
	})
	requireOutcome(t, eval, "CB-PARENT-SINGLE", semantic.OutcomeViolation)
}

func TestCollectionParentCycle(t *testing.T) {
	rt := newTestRuntime(t)
	child := readFixture(t, "fa-collection-positive-full.yaml")
	parent := replace(t, readFixture(t, "fa-collection-positive-full.yaml"),
		"Id: fa-collection-001",
		"Id: fa-collection-002")
	view := viewWith(t, rt, child, parent)
	eval := mustRun(t, rt, child, view, Action{
		Kind:   "PARENT",
		Params: map[string]string{"identifier": "fa-collection-002"},
	})
	// The parent resolves and records no parent of its own, so this is
	// lawful; the cycle case is exercised in TestCollectionParentCycleWalk.
	requireOutcome(t, eval, "CB-PARENT-LAWFUL", semantic.OutcomePass)
}

func TestCollectionParentCycleWalk(t *testing.T) {
	rt := newTestRuntime(t)
	// a-001 (child, evaluated) proposes parent a-002; a-002 already
	// records a-001 as its parent → the walk must detect the cycle.
	child := readFixture(t, "fa-collection-positive-full.yaml")
	parent := replace(t, readFixture(t, "fa-collection-positive-full.yaml"),
		"Id: fa-collection-001",
		"Id: fa-collection-002\n  Lineage:\n    Parent Collection:\n      target_class: FA-COLLECTION\n      identifier: fa-collection-001")
	// Remove the original empty Lineage from the parent copy so exactly
	// one Lineage mapping remains (duplicate-key faithfulness would keep
	// both otherwise).
	parent = replace(t, parent, "Lineage: {}", "Lineage: nullPlaceholder")
	parent = replace(t, parent, "Lineage: nullPlaceholder", "")
	view := viewWith(t, rt, child, parent)
	eval := mustRun(t, rt, child, view, Action{
		Kind:   "PARENT",
		Params: map[string]string{"identifier": "fa-collection-002"},
	})
	requireOutcome(t, eval, "CB-PARENT-CYCLIC", semantic.OutcomeViolation)
}

func TestCollectionParentUnresolved(t *testing.T) {
	rt := newTestRuntime(t)
	child := readFixture(t, "fa-collection-positive-full.yaml")
	view := viewWith(t, rt, child)
	eval := mustRun(t, rt, child, view, Action{
		Kind:   "PARENT",
		Params: map[string]string{"identifier": "fa-collection-999"},
	})
	requireOutcome(t, eval, "CB-PARENT-UNRESOLVED", semantic.OutcomeObservation)
}

func TestCollectionSplitPositive(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind: "SPLIT",
		Params: map[string]string{
			"successors": "fa-collection-002,fa-collection-003",
			"purposes":   "provenance review, mesh staging",
			"scopes":     "Personal,Project",
		},
	})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "CB-SPLIT-LIFECYCLE-PRECONDITION", semantic.OutcomeNotEvaluable)
	requireOutcome(t, eval, "CB-SPLIT-LAWFUL", semantic.OutcomePass)
	if findProposal(t, eval, "SPLIT-PARTITION") == nil {
		t.Fatal("SPLIT-PARTITION proposal missing")
	}
}

func TestCollectionSplitSelfSuccessor(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind: "SPLIT",
		Params: map[string]string{
			"successors": "fa-collection-001",
			"purposes":   "self",
			"scopes":     "Personal",
		},
	})
	requireOutcome(t, eval, "CB-SPLIT-IDENTITY", semantic.OutcomeViolation)
}

func TestCollectionSplitMissingPurpose(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind: "SPLIT",
		Params: map[string]string{
			"successors": "fa-collection-002,fa-collection-003",
			"purposes":   "only-one",
			"scopes":     "Personal,Project",
		},
	})
	requireOutcome(t, eval, "CB-SPLIT-PURPOSE", semantic.OutcomeViolation)
}

func TestCollectionSplitInvalidScope(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind: "SPLIT",
		Params: map[string]string{
			"successors": "fa-collection-002",
			"purposes":   "provenance review",
			"scopes":     "Galactic",
		},
	})
	requireOutcome(t, eval, "CB-SPLIT-SCOPE", semantic.OutcomeViolation)
}

func TestCollectionMergePositive(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	source := replace(t, readFixture(t, "fa-collection-positive-full.yaml"),
		"Id: fa-collection-001", "Id: fa-collection-002")
	view := viewWith(t, rt, collection, source)
	eval := mustRun(t, rt, collection, view, Action{
		Kind: "MERGE",
		Params: map[string]string{
			"sources":   "fa-collection-002",
			"successor": "fa-collection-004",
			"purpose":   "consolidation",
			"scope":     "Personal",
		},
	})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "CB-MERGE-LAWFUL", semantic.OutcomePass)
	if findProposal(t, eval, "MERGE-COMBINATION") == nil {
		t.Fatal("MERGE-COMBINATION proposal missing")
	}
}

func TestCollectionMergeSourceUnresolved(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	view := viewWith(t, rt, collection)
	eval := mustRun(t, rt, collection, view, Action{
		Kind: "MERGE",
		Params: map[string]string{
			"sources":   "fa-collection-009",
			"successor": "fa-collection-004",
			"purpose":   "consolidation",
			"scope":     "Personal",
		},
	})
	requireOutcome(t, eval, "CB-MERGE-SOURCE-UNRESOLVED", semantic.OutcomeObservation)
}

func TestCollectionMergeSelfSuccessor(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind: "MERGE",
		Params: map[string]string{
			"sources":   "fa-collection-001",
			"successor": "fa-collection-001",
			"purpose":   "consolidation",
			"scope":     "Personal",
		},
	})
	requireOutcome(t, eval, "CB-MERGE-IDENTITY", semantic.OutcomeViolation)
}

func TestCollectionMergeMissingPurpose(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind: "MERGE",
		Params: map[string]string{
			"sources":   "fa-collection-002",
			"successor": "fa-collection-004",
			"scope":     "Personal",
		},
	})
	requireOutcome(t, eval, "CB-MERGE-PURPOSE", semantic.OutcomeViolation)
}

func TestCollectionMergeInvalidScope(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind: "MERGE",
		Params: map[string]string{
			"sources":   "fa-collection-002",
			"successor": "fa-collection-004",
			"purpose":   "consolidation",
			"scope":     "Galactic",
		},
	})
	requireOutcome(t, eval, "CB-MERGE-SCOPE", semantic.OutcomeViolation)
}

func TestCollectionLifecycleGovernance(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind:   "LIFECYCLE",
		Params: map[string]string{"to": "Restricted"},
	})
	requireOutcome(t, eval, "CB-LIFECYCLE-LAWFUL", semantic.OutcomePass)
	p := findProposal(t, eval, "COLLECTION-LIFECYCLE")
	if p == nil || !p.Governance {
		t.Fatal("COLLECTION-LIFECYCLE governance proposal missing")
	}
}

func TestCollectionLifecycleActivation(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind:   "LIFECYCLE",
		Params: map[string]string{"to": "Active"},
	})
	requireOutcome(t, eval, "CB-LIFECYCLE-LAWFUL", semantic.OutcomePass)
}

func TestCollectionLifecycleUnratifiedEdge(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind:   "LIFECYCLE",
		Params: map[string]string{"to": "Draft"},
	})
	requireOutcome(t, eval, "CB-LIFECYCLE-EDGE", semantic.OutcomeNotEvaluable)
}

func TestCollectionLifecycleTerminal(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fa-collection-positive-full.yaml"),
		"Lifecycle: Draft", "Lifecycle: Retired")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "LIFECYCLE",
		Params: map[string]string{"to": "Active"},
	})
	requireOutcome(t, eval, "CB-LIFECYCLE-TERMINAL", semantic.OutcomeViolation)
}

func TestCollectionLifecycleInvalidTarget(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{
		Kind:   "LIFECYCLE",
		Params: map[string]string{"to": "Zombie"},
	})
	requireOutcome(t, eval, "CB-LIFECYCLE-MEMBERSHIP", semantic.OutcomeViolation)
}

func TestCollectionLineageConsistencyPositive(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	view := viewWith(t, rt, collection)
	eval := mustRun(t, rt, collection, view, Action{Kind: "LINEAGE-CONSISTENCY"})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "CB-LINEAGE-LAWFUL", semantic.OutcomePass)
}

func TestCollectionLineageConsistencyCycle(t *testing.T) {
	rt := newTestRuntime(t)
	// Two collections recording each other as parents.
	first := replace(t, readFixture(t, "fa-collection-positive-full.yaml"),
		"Lineage: {}",
		"Lineage:\n    Parent Collection:\n      target_class: FA-COLLECTION\n      identifier: fa-collection-002")
	second := replace(t, readFixture(t, "fa-collection-positive-full.yaml"),
		"Id: fa-collection-001",
		"Id: fa-collection-002\n  Lineage:\n    Parent Collection:\n      target_class: FA-COLLECTION\n      identifier: fa-collection-001")
	second = replace(t, second, "Lineage: {}", "Lineage: nullPlaceholder")
	second = replace(t, second, "Lineage: nullPlaceholder", "")
	view := viewWith(t, rt, first, second)
	eval := mustRun(t, rt, first, view, Action{Kind: "LINEAGE-CONSISTENCY"})
	requireOutcome(t, eval, "CB-LINEAGE-CYCLIC", semantic.OutcomeViolation)
}

func TestCollectionLineageConsistencySelfParent(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fa-collection-positive-full.yaml"),
		"Lineage: {}",
		"Lineage:\n    Parent Collection:\n      target_class: FA-COLLECTION\n      identifier: fa-collection-001")
	view := viewWith(t, rt, doc)
	eval := mustRun(t, rt, doc, view, Action{Kind: "LINEAGE-CONSISTENCY"})
	requireOutcome(t, eval, "CB-LINEAGE-SELF-PARENT", semantic.OutcomeViolation)
}

func TestCollectionLineageConsistencyWithoutView(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	eval := mustRun(t, rt, collection, nil, Action{Kind: "LINEAGE-CONSISTENCY"})
	requireOutcome(t, eval, "CB-LINEAGE-NO-VIEW", semantic.OutcomeNotEvaluable)
}

func TestCollectionDeterminism(t *testing.T) {
	rt := newTestRuntime(t)
	collection := readFixture(t, "fa-collection-positive-full.yaml")
	member := readFixture(t, "assertion-positive-full.yaml")
	view := viewWith(t, rt, collection, member)
	action := Action{
		Kind: "MEMBERSHIP",
		Params: map[string]string{
			"target_class":    "FA-ASSERTION",
			"identifier":      "asrt-positive-001",
			"membership_type": "Manual",
		},
	}
	first := mustRun(t, rt, collection, view, action).Evidence()
	second := mustRun(t, rt, collection, view, action).Evidence()
	if first != second {
		t.Fatal("collection evaluation is not deterministic (evidence not byte-identical)")
	}
}

// --- B-5: Lifecycle State Machines -----------------------------------------

func TestMachineTransitionOperational(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "TRANSITION",
		Params: map[string]string{"to": "Ageing"},
	})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "LC-TRANSITION-RECORDED", semantic.OutcomePass)
	p := findProposal(t, eval, "LIFECYCLE-TRANSITION")
	if p == nil {
		t.Fatal("LIFECYCLE-TRANSITION proposal missing")
	}
	if p.Governance {
		t.Fatal("operational transition must not propose a governance decision (D-11)")
	}
	// The six negations hold on every transition evaluation.
	requireOutcome(t, eval, "LC-NEGATIONS", semantic.OutcomePass)
}

func TestMachineTransitionGovernanceBound(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fc-lifecycle-state-records-positive-full.yaml"),
		"Lifecycle Stage: Active", "Lifecycle Stage: Review")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "TRANSITION",
		Params: map[string]string{"to": "Archive"},
	})
	requireOutcome(t, eval, "LC-TRANSITION-RECORDED", semantic.OutcomePass)
	p := findProposal(t, eval, "LIFECYCLE-TRANSITION")
	if p == nil || !p.Governance {
		t.Fatal("governance-bound transition proposal missing (Review → Archive)")
	}
}

func TestMachineTransitionDeleteWithoutDarkTier(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fc-lifecycle-state-records-positive-full.yaml"),
		"Lifecycle Stage: Active", "Lifecycle Stage: Rehydrate-or-Delete")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "TRANSITION",
		Params: map[string]string{"to": "Deleted"},
	})
	requireOutcome(t, eval, "LC-DELETE-DARK-TIER", semantic.OutcomeViolation)
}

func TestMachineTransitionDeleteWithDarkTier(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fc-lifecycle-state-records-positive-full.yaml"),
		"Lifecycle Stage: Active", "Lifecycle Stage: Rehydrate-or-Delete")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind: "TRANSITION",
		Params: map[string]string{
			"to":               "Deleted",
			"dark_tier_intent": "recorded",
		},
	})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	p := findProposal(t, eval, "LIFECYCLE-TRANSITION")
	if p == nil || !p.Governance {
		t.Fatal("governance-bound transition proposal missing (Rehydrate-or-Delete → Deleted)")
	}
}

func TestMachineTransitionInvalidEdge(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "TRANSITION",
		Params: map[string]string{"to": "Review"},
	})
	// Decay never implies deletion, and observation never skips edges:
	// Active → Review is not a ratified edge.
	requireOutcome(t, eval, "LC-TRANSITION-TABLE", semantic.OutcomeViolation)
}

func TestMachineTransitionInvalidTarget(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "TRANSITION",
		Params: map[string]string{"to": "Zombie"},
	})
	requireOutcome(t, eval, "LC-STAGE-MEMBERSHIP", semantic.OutcomeViolation)
}

func TestMachineRecordSignalsPlaceholder(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "RECORD"})
	// The positive structural fixture carries a placeholder signal key
	// (signal formality deliberately deferred, ADR-0136 F-5): observed,
	// never violated.
	requireOutcome(t, eval, "LC-SIGNAL-UNRATIFIED", semantic.OutcomeObservation)
	// The subject artefact is not in the supplied view (none supplied):
	// ghost posture observation.
	requireOutcome(t, eval, "LC-SUBJECT-UNRESOLVED", semantic.OutcomeObservation)
}

func TestMachineRecordSignalsRatified(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "fc-lifecycle-state-records-positive-full.yaml"),
		"Observed Signals:\n    note: Observed Signals",
		"Observed Signals:\n    last used: 2026-01-01T00:00:00Z\n    review age: 30d")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "RECORD"})
	requireOutcome(t, eval, "LC-SIGNAL-SET", semantic.OutcomePass)
}

func TestMachineRecordSubjectUnresolved(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	// The view contains only the record itself; the FA-ASSERTION subject
	// is unresolved (ghost posture, G-7 A-3).
	view := viewWith(t, rt, doc)
	eval := mustRun(t, rt, doc, view, Action{Kind: "RECORD"})
	requireOutcome(t, eval, "LC-SUBJECT-UNRESOLVED", semantic.OutcomeObservation)
}

func TestMachineRecordSubjectResolved(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	subject := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Id: asrt-positive-001", "Id: fa-assertion-000")
	view := viewWith(t, rt, subject)
	eval := mustRun(t, rt, doc, view, Action{Kind: "RECORD"})
	requireOutcome(t, eval, "LC-SUBJECT-OBSERVED", semantic.OutcomePass)
}

func TestMachineSequencePositive(t *testing.T) {
	rt := newTestRuntime(t)
	first := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	second := replace(t, first, "Id: fc-lifecycle-state-records-001", "Id: fc-lifecycle-state-records-002")
	second = replace(t, second, "Lifecycle Stage: Active", "Lifecycle Stage: Ageing")
	second = replace(t, second, "Stage Recorded At: 2026-01-01T00:00:00Z", "Stage Recorded At: 2026-02-01T00:00:00Z")
	view := viewWith(t, rt, first, second)
	eval := mustRun(t, rt, first, view, Action{Kind: "SEQUENCE"})
	if eval.Summary.Violation != 0 {
		t.Fatalf("violations=%d", eval.Summary.Violation)
	}
	requireOutcome(t, eval, "LC-SEQUENCE-LAWFUL", semantic.OutcomePass)
}

func TestMachineSequenceReobservation(t *testing.T) {
	rt := newTestRuntime(t)
	first := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	second := replace(t, first, "Id: fc-lifecycle-state-records-001", "Id: fc-lifecycle-state-records-002")
	second = replace(t, second, "Stage Recorded At: 2026-01-01T00:00:00Z", "Stage Recorded At: 2026-02-01T00:00:00Z")
	view := viewWith(t, rt, first, second)
	eval := mustRun(t, rt, first, view, Action{Kind: "SEQUENCE"})
	// Two observations of the same stage are a lawful re-observation.
	requireOutcome(t, eval, "LC-SEQUENCE-LAWFUL", semantic.OutcomePass)
}

func TestMachineSequenceViolation(t *testing.T) {
	rt := newTestRuntime(t)
	first := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	second := replace(t, first, "Id: fc-lifecycle-state-records-001", "Id: fc-lifecycle-state-records-002")
	second = replace(t, second, "Lifecycle Stage: Active", "Lifecycle Stage: Ageing")
	second = replace(t, second, "Stage Recorded At: 2026-01-01T00:00:00Z", "Stage Recorded At: 2026-02-01T00:00:00Z")
	third := replace(t, first, "Id: fc-lifecycle-state-records-001", "Id: fc-lifecycle-state-records-003")
	third = replace(t, third, "Lifecycle Stage: Active", "Lifecycle Stage: Review")
	third = replace(t, third, "Stage Recorded At: 2026-01-01T00:00:00Z", "Stage Recorded At: 2026-03-01T00:00:00Z")
	view := viewWith(t, rt, first, second, third)
	eval := mustRun(t, rt, first, view, Action{Kind: "SEQUENCE"})
	// Ageing → Review is neither a re-observation nor an adjacent edge.
	requireOutcome(t, eval, "LC-SEQUENCE-VIOLATION", semantic.OutcomeViolation)
}

func TestMachineSequenceWithoutView(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "SEQUENCE"})
	requireOutcome(t, eval, "LC-SEQUENCE-NO-VIEW", semantic.OutcomeNotEvaluable)
}

func TestMachineDeterminism(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fc-lifecycle-state-records-positive-full.yaml")
	action := Action{Kind: "TRANSITION", Params: map[string]string{"to": "Ageing"}}
	first := mustRun(t, rt, doc, nil, action).Evidence()
	second := mustRun(t, rt, doc, nil, action).Evidence()
	if first != second {
		t.Fatal("machine evaluation is not deterministic (evidence not byte-identical)")
	}
}
