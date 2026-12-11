// Understanding Execution acceptance tests (AT-1 functional CLI↔SDK
// equivalence on every digest; AT-2 replay determinism; AT-4 conditioning
// equivalence including the MPV-RL-1 perspective-set surface and the
// single-member degrade posture). The declared-input guards are exercised
// against the SDK refusal surface.
package sdk

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// cliDigestMap parses the CLI understand stdout into its disclosed fields.
func cliDigestMap(t *testing.T, stdout string) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, line := range strings.Split(stdout, "\n") {
		for _, key := range []string{
			"provider:", "goal digest:", "strategy digest:", "working set digest:",
			"result digest:", "document digest:", "lens conditioning digest:",
			"perspective set digest:",
		} {
			if strings.HasPrefix(line, key+" ") {
				out[key] = strings.TrimSpace(strings.TrimPrefix(line, key))
			}
		}
	}
	return out
}

func understandArgs(root string, extra ...string) []string {
	args := []string{"understand",
		"-location", root,
		"-perspective", "P1",
		"-question", "What does the evidence estate assert about SDK acceptance?",
		"-evidence", "A1,A2,A3",
		"-confidence", "0.9,0.8",
	}
	return append(args, extra...)
}

func understandReq(root string, mod func(*UnderstandRequest)) UnderstandRequest {
	req := UnderstandRequest{
		Location:    root,
		Perspective: "P1",
		Question:    "What does the evidence estate assert about SDK acceptance?",
		Evidence:    []string{"A1", "A2", "A3"},
		Confidence:  []string{"0.9", "0.8"},
	}
	if mod != nil {
		mod(&req)
	}
	return req
}

// compareUnderstandDigests asserts AT-1: every CLI-disclosed digest equals
// the SDK result digest byte-identically.
func compareUnderstandDigests(t *testing.T, cli map[string]string, res UnderstandResult) {
	t.Helper()
	want := map[string]string{
		"provider:":           fmt.Sprintf("%s %s (%s)", res.ProviderKey, res.ProviderVersion, res.Posture),
		"goal digest:":        res.GoalDigest,
		"strategy digest:":    res.StrategyDigest,
		"working set digest:": res.WorkingSetDigest,
		"result digest:":      res.ResultDigest,
		"document digest:":    res.DocumentDigest,
	}
	if res.LensConditioningDigest != "" {
		want["lens conditioning digest:"] = res.LensConditioningDigest
	}
	if res.PerspectiveSetDigest != "" {
		want["perspective set digest:"] = res.PerspectiveSetDigest
	}
	for key, expect := range want {
		got, ok := cli[key]
		if !ok {
			t.Fatalf("CLI output missing %q (SDK expected it)", key)
		}
		if got != expect {
			t.Fatalf("AT-1 divergence on %s: CLI %q != SDK %q", key, got, expect)
		}
	}
}

// TestUnderstandSinglePerspectiveEquivalence — AT-1/AT-4: the SDK single
// declared perspective path (PC-02) produces byte-identical digests to the
// CLI understand surface over the same estate and declaration.
func TestUnderstandSinglePerspectiveEquivalence(t *testing.T) {
	root := newEstate(t)
	stdout := mustCLI(t, understandArgs(root)...)
	res, err := Understand(understandReq(root, nil))
	if err != nil {
		t.Fatalf("sdk understand: %v", err)
	}
	compareUnderstandDigests(t, cliDigestMap(t, stdout), res)
	if res.PerspectiveSetDigest != "" || res.LensConditioningDigest != "" {
		t.Fatalf("empty lens chain and no perspective set must yield empty conditioning digests")
	}
	if len(res.Findings) == 0 || len(res.Proposals) == 0 {
		t.Fatalf("understanding output must carry findings and proposals")
	}
}

// TestUnderstandLensChainEquivalence — AT-4: the declared lens chain binds
// lens conditioning; the SDK LensConditioningDigest is byte-identical to
// the CLI surface and non-empty (conditioning gate SDK-C5).
func TestUnderstandLensChainEquivalence(t *testing.T) {
	root := newEstate(t)
	stdout := mustCLI(t, understandArgs(root, "-lenses", "L1")...)
	res, err := Understand(understandReq(root, func(r *UnderstandRequest) { r.Lenses = []string{"L1"} }))
	if err != nil {
		t.Fatalf("sdk understand: %v", err)
	}
	compareUnderstandDigests(t, cliDigestMap(t, stdout), res)
	if res.LensConditioningDigest == "" {
		t.Fatalf("declared lens chain must yield a lens conditioning digest")
	}
}

// TestUnderstandReplayDeterminism — AT-2: replaying the same declaration
// yields identical digests on both surfaces; the SDK never diverges from
// replay behaviour (RG-1/RG-2 posture).
func TestUnderstandReplayDeterminism(t *testing.T) {
	root := newEstate(t)
	req := understandReq(root, func(r *UnderstandRequest) { r.Lenses = []string{"L1"} })
	first, err := Understand(req)
	if err != nil {
		t.Fatalf("sdk understand (1): %v", err)
	}
	second, err := Understand(req)
	if err != nil {
		t.Fatalf("sdk understand (2): %v", err)
	}
	if first.DocumentDigest != second.DocumentDigest ||
		first.ResultDigest != second.ResultDigest ||
		first.GoalDigest != second.GoalDigest ||
		first.StrategyDigest != second.StrategyDigest ||
		first.WorkingSetDigest != second.WorkingSetDigest ||
		first.LensConditioningDigest != second.LensConditioningDigest {
		t.Fatalf("AT-2 replay divergence between SDK executions")
	}
	stdout1 := mustCLI(t, understandArgs(root, "-lenses", "L1")...)
	stdout2 := mustCLI(t, understandArgs(root, "-lenses", "L1")...)
	if stdout1 != stdout2 {
		t.Fatalf("AT-2 replay divergence between CLI executions")
	}
}

// TestUnderstandPerspectiveSetEquivalence — AT-4: the MPV-RL-1 multi-
// perspective posture (declared members, declared strategy, declared
// weights) produces a byte-identical PerspectiveSetDigest to the CLI.
func TestUnderstandPerspectiveSetEquivalence(t *testing.T) {
	root := newEstate(t)
	stdout := mustCLI(t, understandArgs(root,
		"-perspective-set", "operations,audit",
		"-conflict-strategy", "weighted",
		"-perspective-weights", "2,1",
		"-perspective-explanations", "operator view,audit view")...)
	res, err := Understand(understandReq(root, func(r *UnderstandRequest) {
		r.PerspectiveSet = []string{"operations", "audit"}
		r.ConflictStrategy = "weighted"
		r.PerspectiveWeights = []float64{2, 1}
		r.PerspectiveExplanations = []string{"operator view", "audit view"}
	}))
	if err != nil {
		t.Fatalf("sdk understand: %v", err)
	}
	compareUnderstandDigests(t, cliDigestMap(t, stdout), res)
	if res.PerspectiveSetDigest == "" {
		t.Fatalf("declared perspective set must yield a perspective set digest")
	}
}

// TestUnderstandLensOrderingSensitivity — AT-4: lens chain order is part of
// the declared conditioning; reordering declared lenses changes the lens
// conditioning digest (ordering is never silently normalised).
func TestUnderstandLensOrderingSensitivity(t *testing.T) {
	root := newEstate(t)
	a, err := Understand(understandReq(root, func(r *UnderstandRequest) { r.Lenses = []string{"L1", "L2"} }))
	if err != nil {
		t.Fatalf("sdk understand L1,L2: %v", err)
	}
	b, err := Understand(understandReq(root, func(r *UnderstandRequest) { r.Lenses = []string{"L2", "L1"} }))
	if err != nil {
		t.Fatalf("sdk understand L2,L1: %v", err)
	}
	if a.LensConditioningDigest == b.LensConditioningDigest {
		t.Fatalf("AT-4: reordering the declared lens chain must change the lens conditioning digest")
	}
}

// TestUnderstandSingleMemberDegrade — AT-4: a one-member perspective set
// degrades to the single-perspective posture, disclosed (never silent), and
// the resulting digests match the CLI degrade execution byte-identically
// with an empty perspective set digest.
func TestUnderstandSingleMemberDegrade(t *testing.T) {
	root := newEstate(t)
	stdout := mustCLI(t, understandArgs(root,
		"-perspective-set", "solo",
		"-conflict-strategy", "priority")...)
	if !strings.Contains(stdout, "perspective set degraded to the single-perspective posture: solo") {
		t.Fatalf("CLI must disclose the single-member degrade")
	}
	res, err := Understand(understandReq(root, func(r *UnderstandRequest) {
		r.PerspectiveSet = []string{"solo"}
		r.ConflictStrategy = "priority"
	}))
	if err != nil {
		t.Fatalf("sdk understand: %v", err)
	}
	if res.DegradedTo != "solo" || !strings.Contains(res.Disclosure, "perspective set degraded to the single-perspective posture: solo") {
		t.Fatalf("SDK must surface the degrade posture: %+v", res)
	}
	compareUnderstandDigests(t, cliDigestMap(t, stdout), res)
	if res.PerspectiveSetDigest != "" {
		t.Fatalf("degraded formation must carry no perspective set digest")
	}
}

// TestUnderstandDeclaredInputGuards — AT-3/AT-4: every declared-input guard
// refuses rather than repairs (mirroring the CLI guard order and rationale).
func TestUnderstandDeclaredInputGuards(t *testing.T) {
	root := newEstate(t)
	cases := []struct {
		name    string
		mod     func(*UnderstandRequest)
		wantSub string
	}{
		{
			name:    "conflict strategy without set",
			mod:     func(r *UnderstandRequest) { r.ConflictStrategy = "priority" },
			wantSub: "conflict-strategy requires perspective-set",
		},
		{
			name:    "weights without set",
			mod:     func(r *UnderstandRequest) { r.PerspectiveWeights = []float64{1} },
			wantSub: "perspective-weights requires perspective-set",
		},
		{
			name:    "explanations without set",
			mod:     func(r *UnderstandRequest) { r.PerspectiveExplanations = []string{"x"} },
			wantSub: "perspective-explanations requires perspective-set",
		},
		{
			name: "duplicate members",
			mod: func(r *UnderstandRequest) {
				r.PerspectiveSet = []string{"ops", "OPS"}
				r.ConflictStrategy = "priority"
			},
			wantSub: "collides with a previously declared member",
		},
		{
			name: "unknown conflict strategy",
			mod: func(r *UnderstandRequest) {
				r.PerspectiveSet = []string{"ops"}
				r.ConflictStrategy = "majority"
			},
			wantSub: "not a member of the conflict-strategy vocabulary",
		},
		{
			name: "non-positive weight",
			mod: func(r *UnderstandRequest) {
				r.PerspectiveSet = []string{"ops", "audit"}
				r.ConflictStrategy = "weighted"
				r.PerspectiveWeights = []float64{2, 0}
			},
			wantSub: "is not positive",
		},
		{
			name: "weight count mismatch",
			mod: func(r *UnderstandRequest) {
				r.PerspectiveSet = []string{"ops", "audit"}
				r.ConflictStrategy = "weighted"
				r.PerspectiveWeights = []float64{2}
			},
			wantSub: "one positive weight per member",
		},
		{
			name: "weighted without weights",
			mod: func(r *UnderstandRequest) {
				r.PerspectiveSet = []string{"ops", "audit"}
				r.ConflictStrategy = "weighted"
			},
			wantSub: "requires one positive weight per declared member",
		},
		{
			name: "empty explanation slot",
			mod: func(r *UnderstandRequest) {
				r.PerspectiveSet = []string{"ops", "audit"}
				r.ConflictStrategy = "priority"
				r.PerspectiveExplanations = []string{"operator view", "  "}
			},
			wantSub: "declares an empty explanation",
		},
		{
			name: "explanation count mismatch",
			mod: func(r *UnderstandRequest) {
				r.PerspectiveSet = []string{"ops", "audit"}
				r.ConflictStrategy = "priority"
				r.PerspectiveExplanations = []string{"operator view"}
			},
			wantSub: "one explanation per member",
		},
		{
			name:    "missing required declaration",
			mod:     func(r *UnderstandRequest) { r.Question = "" },
			wantSub: "every execution input is declared, never defaulted",
		},
		{
			name: "malformed confidence entry",
			mod: func(r *UnderstandRequest) {
				r.Confidence = []string{"0.9", "high"}
			},
			wantSub: "is not a declared canonical confidence value",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Understand(understandReq(root, tc.mod))
			if err == nil {
				t.Fatalf("guard %q must refuse, not repair", tc.name)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Fatalf("guard %q error = %q, want substring %q", tc.name, err, tc.wantSub)
			}
		})
	}
}

// TestUnderstandRequiredFieldErrorShape — the usage-class refusal is an
// error (no silent defaulting), keeping the SDK surface fail-closed.
func TestUnderstandRequiredFieldErrorShape(t *testing.T) {
	_, err := Understand(UnderstandRequest{})
	if err == nil || !errors.Is(err, err) {
		t.Fatalf("empty request must be refused")
	}
	if !strings.Contains(err.Error(), "never defaulted") {
		t.Fatalf("refusal must carry the declared-input rationale: %v", err)
	}
}
