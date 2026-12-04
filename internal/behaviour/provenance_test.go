package behaviour

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/semantic"
)

// WS-B-2 M-B2-5 verification estate (behaviour half). The promotion boundary
// closes the provenance chain Event → Candidate → Engram Candidate →
// Promotion (ADDENDUM-04 PI-3/PI-7): every ladder promotion is attributable
// (actor), reasoned (recorded reason) and reconstructable from the
// evaluation records alone — and the runtime never decides (NG-7: it
// proposes for governance, it does not promote).

// TestMB25PromotionProvenance (RAT-B2-5C golden path): a lawful promotion
// carries its full provenance in the evaluation records — the governing
// actor and the recorded reason appear in the lawful outcome detail, the
// governance proposal names the subject identity and the rung transition,
// and the proposal remains a proposal (Governance flag; never a decision).
func TestMB25PromotionProvenance(t *testing.T) {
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

	// The promotion is ladder-lawful: Evidenced → Authorised.
	o := requireOutcome(t, eval, "FS-PROMOTION-LAWFUL", semantic.OutcomePass)

	// PI-7 provenance reconstructability: actor, reason and rung transition
	// are recoverable from the persisted evaluation alone — no external
	// state, no reconstruction.
	for _, want := range []string{"human-reviewer", "governance review accepted the evidence", "Evidenced → Authorised"} {
		if !strings.Contains(o.Detail, want) {
			t.Fatalf("promotion outcome detail lacks provenance %q: %q (RAT-B2-5C)", want, o.Detail)
		}
	}

	// The proposal binds the subject identity and the transition; it is a
	// governance proposal — the runtime proposes, governance decides (NG-7).
	p := findProposal(t, eval, "LADDER-PROMOTION")
	if p == nil {
		t.Fatal("LADDER-PROMOTION governance proposal missing (RAT-B2-5C)")
	}
	if p.Subject != eval.Identity || eval.Identity != "asrt-positive-001" {
		t.Fatalf("promotion proposal subject %q diverges from the evaluated identity %q (PI-7)", p.Subject, eval.Identity)
	}
	if !p.Governance {
		t.Fatal("promotion proposal is not a governance proposal (NG-7)")
	}
	if !strings.Contains(p.Detail, "Evidenced → Authorised") {
		t.Fatalf("promotion proposal detail lacks the rung transition: %q (RAT-B2-5C)", p.Detail)
	}
}

// TestMB25PromotionWithoutProvenanceRefused (RAT-B2-5F-3): a promotion
// without a recorded reason is refused — FS-PROMOTION-REASON violation — and
// no promotion proposal is emitted. Unprovenanced promotion is blocked, not
// silently completed (PI-1).
func TestMB25PromotionWithoutProvenanceRefused(t *testing.T) {
	rt := newTestRuntime(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	eval := mustRun(t, rt, doc, nil, Action{
		Kind:   "PROMOTE",
		Actor:  "human-reviewer",
		Params: map[string]string{"to": "Authorised"},
	})
	requireOutcome(t, eval, "FS-PROMOTION-REASON", semantic.OutcomeViolation)
	if findProposal(t, eval, "LADDER-PROMOTION") != nil {
		t.Fatal("unreasoned promotion produced a promotion proposal; want blocked (RAT-B2-5F-3)")
	}
}
