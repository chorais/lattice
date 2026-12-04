package behaviour

import (
	"testing"

	"github.com/chorais/lattice/internal/semantic"
)

// WS-B5 M-B5-4 verification estate (behaviour half): Engram Provenance
// Completion. AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-ADDENDUM-03.
//
// Scope posture pinned here (disclosed in the M-B5-4 receipt):
//
//   - RAT-B5-4D-4 Broken Promotion Chain re-pins the M-B5-2 promotion-boundary
//     refusal under the M-B5-4 matrix: the promotion surface is
//     FA-ASSERTION-class-bound, so a PROMOTE action against an Engram — the
//     candidate container — fails closed at the behaviour gate with no
//     LADDER-PROMOTION proposal emitted. Promotion provenance remains
//     reconstructable from the persisted candidate lineage and governance
//     attribution (operator half, TestMB54GoldenFullChain hop 8); promotion
//     execution itself is WS-E scope (M-B5-2-F3).
//   - The behaviour ladder is confidence-blind and contains no provider rule
//     (pinned M-B5-3 / M-B2-4): provider identity can never become a
//     promotion subject, which is the failure-side complement of the
//     operator-half exactly-once provenance scan (RAT-B5-4F-4).

// TestMB54DarkBrokenPromotionChain (RAT-B5-4D-4): a promotion attempt against
// an Engram Candidate container is refused fail-closed — the chain from
// candidate to promotion cannot be exercised outside governance, no
// promotion proposal is fabricated, and nothing in the provenance chain is
// mutated by the attempt.
func TestMB54DarkBrokenPromotionChain(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "fa-engram-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:  "PROMOTE",
		Actor: "human-reviewer",
		Params: map[string]string{
			"to":     "Authorised",
			"reason": "M-B5-4 broken promotion chain attempt against a candidate container",
		},
	})
	requireOutcome(t, eval, "BEHAVIOUR-GATE-ACTION", semantic.OutcomeFailClosed)
	if findProposal(t, eval, "LADDER-PROMOTION") != nil {
		t.Fatal("promotion attempt against a candidate container produced a governance proposal (RAT-B5-4D-4; PI-E4)")
	}
}
