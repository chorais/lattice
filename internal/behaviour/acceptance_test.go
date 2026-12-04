package behaviour

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/semantic"
)

// WS-B-2 M-B2-6 acceptance estate (behaviour half). ADDENDUM-05: no new
// implementation capability — RAT-B2-E2E-4 proves the Promotion Trace
// (request · decision · authority · lineage) is reconstructable end-to-end
// and that governance provenance is preserved at the promotion boundary.

// TestMB26E2EPromotionTrace (RAT-B2-E2E-4): one promotion evaluated at the
// promotion boundary — the request (actor, reason, target rung), the
// authority basis (governance-reviewer actor, system processes refused),
// the decision handoff (governance proposal, runtime never decides) and
// the lineage (record identity + rung transition) are all reconstructable
// from the persisted evaluation records alone.
func TestMB26E2EPromotionTrace(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")

	// Promotion REQUEST: a governance reviewer proposes Evidenced →
	// Authorised with a recorded reason.
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:  "PROMOTE",
		Actor: "human-reviewer",
		Params: map[string]string{
			"to":     "Authorised",
			"reason": "governance review accepted the evidence",
		},
	})

	// Lineage: the transition and its authority basis reconstructable.
	o := requireOutcome(t, eval, "FS-PROMOTION-LAWFUL", semantic.OutcomePass)
	for _, want := range []string{"human-reviewer", "governance review accepted the evidence", "Evidenced → Authorised"} {
		if !strings.Contains(o.Detail, want) {
			t.Fatalf("promotion trace lacks %q in outcome detail: %q (RAT-B2-E2E-4)", want, o.Detail)
		}
	}

	// Decision handoff: the runtime proposes for governance determination —
	// the decision itself is never assigned by the runtime (NG-7; the
	// governance handoff is traceable through the proposal).
	p := findProposal(t, eval, "LADDER-PROMOTION")
	if p == nil || !p.Governance || p.Subject != eval.Identity {
		t.Fatalf("promotion decision handoff not traceable: %+v (RAT-B2-E2E-4)", p)
	}
	if !strings.Contains(p.Detail, "Evidenced → Authorised") {
		t.Fatalf("promotion proposal lacks lineage: %q (RAT-B2-E2E-4)", p.Detail)
	}

	// Authority: the same trace from a system process is refused — the
	// authority boundary of the promotion surface is enforced, not
	// assumed.
	sysEval := mustRun(t, rt, doc, nil, Action{
		Kind:   "PROMOTE",
		Actor:  "system-process",
		Params: map[string]string{"to": "Authorised", "reason": "automated"},
	})
	requireOutcome(t, sysEval, "FS-PROMOTION-AUTHORITY", semantic.OutcomeViolation)
	if findProposal(t, sysEval, "LADDER-PROMOTION") != nil {
		t.Fatal("system-process promotion produced a governance proposal (RAT-B2-E2E-4 authority boundary)")
	}
}
