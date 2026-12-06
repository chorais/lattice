// RS-7 Reasoning Goal Resolution verification suite — Golden behaviour,
// Dark disclosed failures and refusal postures (WS-D Verification Matrix,
// AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-01).
package generation

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/understandingevent"
)

// resolveGoalOverChain builds the chain over a fresh provider and resolves
// the goal — the shared Golden construction.
func resolveGoalOverChain(t *testing.T, id, goal string) (*lens.Synthesis, *ResolvedReasoningGoal) {
	t.Helper()
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective(id, map[string]any{"note": "Configuration"}))
	exec, ws, ev := chainOf(t, provider, id, goal)
	le := executeLens(t, provider, goal, ws, exec, ev)
	s := synthesiseLens(t, le, ev)
	g, err := ResolveReasoningGoal(s)
	if err != nil {
		t.Fatalf("resolve reasoning goal: %v", err)
	}
	return s, g
}

// TestRS7GoalResolutionGolden — Golden: the reasoning goal resolves from the
// synthesis interpretive-aim carriage, carrying the aim verbatim, the
// disclosed resolution posture, the exact synthesis lineage and the
// inherited attribution; the resolution digest is deterministic
// (byte-identical across re-derivation — UR-F3).
func TestRS7GoalResolutionGolden(t *testing.T) {
	s, g := resolveGoalOverChain(t, "fa-perspective-d-g1", "realise understanding generation")
	if g.Aim != "realise understanding generation" {
		t.Fatalf("goal aim rewritten: %q", g.Aim)
	}
	if !strings.Contains(g.Resolution, "Declared Pin") || !strings.Contains(g.Resolution, "DP-P8") {
		t.Fatalf("resolution posture undisclosed: %q", g.Resolution)
	}
	if g.SynthesisDigest != s.Digest || g.ExecutionDigest != s.ExecutionDigest || g.WorkingSetDigest != s.WorkingSetDigest {
		t.Fatalf("goal lineage does not pin the consumed synthesis: synthesis %s execution %s working-set %s",
			g.SynthesisDigest, g.ExecutionDigest, g.WorkingSetDigest)
	}
	if g.RequestedBy != "requested-by" || g.ExecutedBy != "executed-by" || g.Provider != "test-provider" || g.KnowledgeState != "register-baseline-18" {
		t.Fatalf("goal attribution not inherited from the synthesis invocation: %+v", g)
	}
	if g.Digest == "" {
		t.Fatalf("goal digest empty")
	}

	// Determinism: resolving again over the same synthesis reproduces the
	// identical digest (UR-F3; no wall-clock in any digest input).
	again, err := ResolveReasoningGoal(s)
	if err != nil {
		t.Fatalf("re-resolve reasoning goal: %v", err)
	}
	if again.Digest != g.Digest {
		t.Fatalf("goal digest not deterministic: %s vs %s", again.Digest, g.Digest)
	}

	// Replay: the pinned digest replays without drift.
	if _, err := ReplayReasoningGoal(s, g.Digest); err != nil {
		t.Fatalf("goal replay refused a faithful resolution: %v", err)
	}
	// Replay drift: a divergent pin is refused typed.
	_, err = ReplayReasoningGoal(s, g.Digest+"ff")
	wantET1(t, err, "goal replay drift")
	if !strings.Contains(err.Error(), "replay drift") {
		t.Fatalf("replay drift refusal undisclosed: %v", err)
	}
}

// TestRS7D1MissingGoalDisclosedFailure — Dark D1 (WS-D ADDENDUM-01 §5): a
// synthesis that carries no reasoning-goal pin is a disclosed typed failure.
// Nothing is defaulted, inferred or widened — the refusal discloses the
// absence and the runtime fabricates no aim.
func TestRS7D1MissingGoalDisclosedFailure(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-d-d1", map[string]any{"note": "Configuration"}))
	exec, ws, ev := chainOf(t, provider, "fa-perspective-d-d1", "")
	le := executeLens(t, provider, "", ws, exec, ev)
	s := synthesiseLens(t, le, ev)
	if s.ReasoningGoal != "" {
		t.Fatalf("empty-pin synthesis carries a goal: %q", s.ReasoningGoal)
	}
	_, err := ResolveReasoningGoal(s)
	wantET1(t, err, "missing reasoning goal")
	if !strings.Contains(err.Error(), "RAT-D-D1") || !strings.Contains(err.Error(), "never defaulted") {
		t.Fatalf("missing-goal refusal not disclosed as such: %v", err)
	}
}

// TestRS7AbortedChainResolvesNothing — Dark: an aborted chain synthesises
// nothing and resolves no goal; the refusal carries the WS-C-2 posture (the
// event completes without an Engram) and nothing is fabricated over the
// aborted estate.
func TestRS7AbortedChainResolvesNothing(t *testing.T) {
	s := &lens.Synthesis{
		Status:           lens.StatusAborted,
		Digest:           "synthesis-digest",
		ExecutionDigest:  "execution-digest",
		WorkingSetDigest: "working-set-digest",
		ReasoningGoal:    "realise understanding generation",
		RequestedBy:      "requested-by",
		ExecutedBy:       "executed-by",
		Provider:         "test-provider",
		KnowledgeState:   "register-baseline-18",
	}
	_, err := ResolveReasoningGoal(s)
	wantET1(t, err, "aborted chain")
	if !strings.Contains(err.Error(), "without an Engram") {
		t.Fatalf("aborted-chain refusal posture undisclosed: %v", err)
	}
}

// TestRS7NilSynthesisRefused — nothing has been synthesised; the refusal is
// typed and immediate.
func TestRS7NilSynthesisRefused(t *testing.T) {
	_, err := ResolveReasoningGoal(nil)
	wantET1(t, err, "nil synthesis")
}

// TestRS7LineageAndAttributionFloors — fail-closed floors: an unpinned
// lineage or an under-attributed synthesis refuses typed (DP-ID-E, DP-ID-C,
// R-2).
func TestRS7LineageAndAttributionFloors(t *testing.T) {
	base := lens.Synthesis{
		Status:           lens.StatusCompleted,
		Digest:           "synthesis-digest",
		ExecutionDigest:  "execution-digest",
		WorkingSetDigest: "working-set-digest",
		ReasoningGoal:    "realise understanding generation",
		RequestedBy:      "requested-by",
		ExecutedBy:       "executed-by",
		Provider:         "test-provider",
		KnowledgeState:   "register-baseline-18",
	}
	cases := []struct {
		name   string
		mutate func(*lens.Synthesis)
		field  string
	}{
		{"no synthesis digest", func(s *lens.Synthesis) { s.Digest = "" }, "Lineage"},
		{"no execution digest", func(s *lens.Synthesis) { s.ExecutionDigest = "" }, "Lineage"},
		{"no working-set digest", func(s *lens.Synthesis) { s.WorkingSetDigest = "" }, "Lineage"},
		{"no requested-by", func(s *lens.Synthesis) { s.RequestedBy = "" }, "Attribution"},
		{"no executed-by", func(s *lens.Synthesis) { s.ExecutedBy = "  " }, "Attribution"},
		{"no provider", func(s *lens.Synthesis) { s.Provider = "" }, "Provider"},
		{"no knowledge state", func(s *lens.Synthesis) { s.KnowledgeState = "" }, "Knowledge State"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := base
			tc.mutate(&s)
			_, err := ResolveReasoningGoal(&s)
			wantET1(t, err, tc.name)
			if !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("%s refusal does not name the field %s: %v", tc.name, tc.field, err)
			}
		})
	}
}

// TestRS7CarriageIntoEvent — the resolved goal enters a Understanding Event
// only through the ratified constructor; the carried mapping is exactly the
// goal's carriage, and a nil goal refuses typed.
func TestRS7CarriageIntoEvent(t *testing.T) {
	_, g := resolveGoalOverChain(t, "fa-perspective-d-carry", "realise understanding generation")

	e, err := understandingevent.NewEvent("fa-understanding-event-d-carry")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	e, err = CarryGoal(e, g)
	if err != nil {
		t.Fatalf("carry goal: %v", err)
	}
	if len(e.ReasoningGoal) != len(g.Carriage()) {
		t.Fatalf("carried goal mapping mismatch: %d keys", len(e.ReasoningGoal))
	}
	for k, v := range g.Carriage() {
		if e.ReasoningGoal[k] != v {
			t.Fatalf("carried goal key %q diverges: %v vs %v", k, e.ReasoningGoal[k], v)
		}
	}

	// Nil goal refuses typed — nothing empty is carried.
	_, err = CarryGoal(e, nil)
	wantET1(t, err, "nil goal carriage")
}
