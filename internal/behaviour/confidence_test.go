package behaviour

import (
	"fmt"
	"testing"
)

// WS-B-5 M-B5-3 acceptance estate (behaviour half): Understanding Confidence
// Completion. AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-ADDENDUM-02; D13
// (confidence participates, influences, proposes — never decides).
//
// Scope posture pinned here (disclosed in the M-B5-3 receipt):
//
//   - RAT-B5-3F-3/-4 are pinned as an absence-proof at the governance
//     boundary: the promotion ladder reads Fact Status and promotion
//     authority (ADR-0117; ADR-0118 D-4) and contains no confidence rule,
//     so two otherwise-identical assertions carrying different confidences
//     must produce byte-identical governance outcomes. No
//     confidence-evaluation, confidence-promotion or confidence-governance
//     surface is authorised by WS-B-5-M3 — the proof is that none exists.
//   - Understanding Confidence (DP-UE-D) is distinct from the assertion's
//     Canonical Confidence: the operator-side estate
//     (internal/operator/confidence_test.go) pins the consumptive copy;
//     this estate pins that no confidence value — canonical, consumptive or
//     producer-recommended (DP-DA-G) — reaches a governance decision.

// TestMB53ConfidenceNeverDecides (RAT-B5-3F-3/-4): confidence never decides,
// promotes, authorises or governs. Two FA-ASSERTION documents identical
// except for Canonical Confidence ("0.10" vs "0.98") receive identical
// promotion outcomes under an identical governance actor — a low-confidence
// record is neither blocked nor a high-confidence record waved through.
func TestMB53ConfidenceNeverDecides(t *testing.T) {
	run := func(t *testing.T, confidence string) string {
		t.Helper()
		rt := newTestRuntime(t)
		doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
			"Canonical Confidence: 0.86", "Canonical Confidence: "+confidence)
		eval := mustRun(t, rt, doc, nil, Action{
			Kind:  "PROMOTE",
			Actor: "human-reviewer",
			Params: map[string]string{
				"to":     "Evidenced",
				"reason": "governed promotion independent of confidence",
			},
		})
		return fmt.Sprintf("outcomes=%v proposals=%v", eval.Outcomes, eval.Proposals)
	}

	low := run(t, "0.10")
	high := run(t, "0.98")
	if low != high {
		t.Fatalf("promotion outcome depends on confidence: low %q vs high %q (RAT-B5-3F-3/-4; D13)", low, high)
	}
	if low == "" {
		t.Fatal("promotion produced no outcome to compare")
	}
}
