package behaviour

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/semantic"
)

// WS-B-5 M-B5-2 acceptance estate (behaviour half): Derived Assertion
// Representation Complete. AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01
// ADDENDUM-01.
//
// Scope posture pinned here (disclosed in the M-B5-2 receipt):
//
//   - M-B5-2 pins the promotion BOUNDARY, not the promotion executor. The
//     candidate → assertion promotion machinery is WS-E scope (DP-DA-B/C/D);
//     this estate proves the runtime refuses promotion attempts against
//     candidate carriage (RAT-B5-2F-2) and refuses producer self-promotion
//     (RAT-B5-2F-3 / RAT-B5-2-7).
//   - RAT-B5-2-8 absence-proof: no FA-DERIVED-ASSERTION record class exists
//     in the register, so a document declaring it cannot pass layer-1
//     admission — gate ordering places layer-1 conformance before the
//     known-class gate, so the refusal surfaces as BEHAVIOUR-GATE-LAYER-1
//     disclosing the unknown contract class.

// TestMB52PromotionWithoutCandidateRefused (RAT-B5-2F-2): a promotion
// attempt against an Engram — the candidate container — is refused
// fail-closed. The promotion surface is FA-ASSERTION-class-bound: contained
// Derived Assertion Candidates are not addressable promotion subjects
// (Proposal ≠ Candidate ≠ Assertion; ADDENDUM-01).
func TestMB52PromotionWithoutCandidateRefused(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-engram-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:  "PROMOTE",
		Actor: "human-reviewer",
		Params: map[string]string{
			"to":     "Authorised",
			"reason": "attempted promotion of a contained candidate",
		},
	})
	requireOutcome(t, eval, "BEHAVIOUR-GATE-ACTION", semantic.OutcomeFailClosed)
	if findProposal(t, eval, "LADDER-PROMOTION") != nil {
		t.Fatal("promotion attempt against a candidate container produced a governance proposal (RAT-B5-2F-2)")
	}
}

// TestMB52CandidateNeverSelfPromotes (RAT-B5-2F-3 + RAT-B5-2-7): a candidate
// never becomes an Assertion through producer-side authority. A synthesis
// actor — the class of actor that produces derived assertions — cannot
// promote; assertion standing is reached only through governed promotion
// (DP-DA-C; INV-7; ADR-0117).
func TestMB52CandidateNeverSelfPromotes(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Fact Status: Evidenced", "Fact Status: Accepted")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:  "PROMOTE",
		Actor: "synthesis",
		Params: map[string]string{
			"to":     "Evidenced",
			"reason": "producer self-promotion attempt",
		},
	})
	o := requireOutcome(t, eval, "FS-PROMOTION-AUTHORITY", semantic.OutcomeViolation)
	if !strings.Contains(o.Detail, "synthesis") {
		t.Fatalf("authority refusal does not disclose the producer posture: %q (RAT-B5-2F-3)", o.Detail)
	}
	if findProposal(t, eval, "LADDER-PROMOTION") != nil {
		t.Fatal("producer self-promotion produced a governance proposal (RAT-B5-2F-3)")
	}
}

// TestMB52NoIdentityClassExpansion (RAT-B5-2-8): the realisation introduces
// no new record class. A document declaring a FA-DERIVED-ASSERTION type is
// refused at admission — the class does not exist in the Canonical Contract
// Register, so candidates remain contained carriage and assertions remain
// standard FA-ASSERTION records (DP-DA-B; ADDENDUM-01 "no new record
// class" constraint).
func TestMB52NoIdentityClassExpansion(t *testing.T) {
	rt := newTestRuntime(t)
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"type: FA-ASSERTION", "type: FA-DERIVED-ASSERTION")
	eval := mustRun(t, rt, doc, nil, Action{Kind: "PROMOTE", Actor: "human-reviewer"})
	o := requireOutcome(t, eval, "BEHAVIOUR-GATE-LAYER-1", semantic.OutcomeFailClosed)
	if !strings.Contains(o.Detail, "unknown contract class: FA-DERIVED-ASSERTION") {
		t.Fatalf("layer-1 refusal does not disclose the absent class: %q (RAT-B5-2-8)", o.Detail)
	}
}
