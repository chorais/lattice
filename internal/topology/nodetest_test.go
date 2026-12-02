package topology

import (
	"strings"
	"testing"
)

// TestNodeTestCoreQualifies verifies the single-authority-domain
// demonstration: the Core candidate, whose existence basis is entirely
// authority-plane, qualifies against the live derived estate (DT-6).
func TestNodeTestCoreQualifies(t *testing.T) {
	state := topoState(t)
	v := EvaluateNodeTest(state, CoreCandidate())
	if !v.Qualifies {
		t.Fatalf("core candidate must qualify: %v", v.Reasons)
	}
	if len(v.Surfaces) == 0 {
		t.Fatal("core candidate evaluated no surfaces")
	}
	for _, s := range v.Surfaces {
		if s.Plane != "AUTHORITY" || !s.OK {
			t.Fatalf("core surface %s plane=%s ok=%v; want verified authority plane", s.Surface, s.Plane, s.OK)
		}
	}
	if len(v.Reasons) != 1 || !strings.Contains(v.Reasons[0], "qualifies") {
		t.Fatalf("qualifying verdict reasons = %v", v.Reasons)
	}
}

// TestNodeTestImplementationOnlyRefuses verifies N-2: a candidate whose
// existence basis cites only implementation-plane surfaces never
// qualifies, regardless of how real those surfaces are.
func TestNodeTestImplementationOnlyRefuses(t *testing.T) {
	state := topoState(t)
	v := EvaluateNodeTest(state, Candidate{
		Name:     "impl-estate",
		Surfaces: []string{"filesystem", "sqlite", "provider"},
	})
	if v.Qualifies {
		t.Fatal("implementation-only candidate must not qualify (N-2)")
	}
	for _, s := range v.Surfaces {
		if s.Plane != "IMPLEMENTATION" {
			t.Fatalf("surface %s plane = %s, want IMPLEMENTATION", s.Surface, s.Plane)
		}
		if s.OK {
			t.Fatalf("implementation surface %s must not count toward qualification", s.Surface)
		}
	}
	found := false
	for _, r := range v.Reasons {
		if strings.Contains(r, "no authority-plane existence surface") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected N-2 refusal reason, got %v", v.Reasons)
	}
}

// TestNodeTestMixedQualifies verifies that implementation surfaces may
// accompany an authority basis: they are disclosed but confer nothing;
// qualification turns only on the verified authority-plane surfaces.
func TestNodeTestMixedQualifies(t *testing.T) {
	state := topoState(t)
	v := EvaluateNodeTest(state, Candidate{
		Name:     "core-with-runtime",
		Surfaces: []string{"filesystem", "canonical-contract-register", "authority-domain"},
	})
	if !v.Qualifies {
		t.Fatalf("mixed candidate with verified authority basis must qualify: %v", v.Reasons)
	}
	impl := false
	for _, s := range v.Surfaces {
		if s.Surface == "filesystem" {
			impl = true
			if s.Plane != "IMPLEMENTATION" || s.OK {
				t.Fatal("filesystem surface must be disclosed as non-qualifying implementation plane")
			}
		}
	}
	if !impl {
		t.Fatal("filesystem surface not evaluated")
	}
}

// TestNodeTestUnknownSurfaceFailsClosed verifies the closed taxonomy: an
// unclassifiable surface refuses the candidate loudly (fail closed), never
// by approximation.
func TestNodeTestUnknownSurfaceFailsClosed(t *testing.T) {
	state := topoState(t)
	v := EvaluateNodeTest(state, Candidate{
		Name:     "mystery",
		Surfaces: []string{"canonical-contract-register", "blockchain-ledger"},
	})
	if v.Qualifies {
		t.Fatal("candidate with unclassifiable surface must fail closed")
	}
	found := false
	for _, s := range v.Surfaces {
		if s.Surface == "blockchain-ledger" {
			if s.Plane != "UNCLASSIFIED" {
				t.Fatalf("unclassifiable surface plane = %s, want UNCLASSIFIED", s.Plane)
			}
			found = true
		}
	}
	if !found {
		t.Fatal("unclassifiable surface not evaluated")
	}
	any := false
	for _, r := range v.Reasons {
		if strings.Contains(r, "unclassifiable") {
			any = true
		}
	}
	if !any {
		t.Fatalf("expected fail-closed reason for unclassifiable surface, got %v", v.Reasons)
	}
}

// TestNodeTestEmptyBasisFailsClosed verifies that a candidate declaring no
// existence basis is refused without evaluation.
func TestNodeTestEmptyBasisFailsClosed(t *testing.T) {
	state := topoState(t)
	v := EvaluateNodeTest(state, Candidate{Name: "empty"})
	if v.Qualifies {
		t.Fatal("candidate with no existence basis must fail closed")
	}
	if len(v.Surfaces) != 0 {
		t.Fatalf("no surface should be evaluated: %v", v.Surfaces)
	}
	if len(v.Reasons) == 0 {
		t.Fatal("empty-basis refusal must carry a loud reason")
	}
}

// TestNodeTestDeterministic verifies evaluation is stateless and
// repeatable: identical candidates over the same state produce identical
// verdicts.
func TestNodeTestDeterministic(t *testing.T) {
	state := topoState(t)
	a := EvaluateNodeTest(state, CoreCandidate())
	b := EvaluateNodeTest(state, CoreCandidate())
	if RenderVerdict(a) != RenderVerdict(b) {
		t.Fatal("node test evaluation is not deterministic")
	}
}

// TestRenderVerdict verifies the rendered verdict discloses the outcome
// and every surface for operator-visible evidence (AC-5, AC-20).
func TestRenderVerdict(t *testing.T) {
	state := topoState(t)
	ok := RenderVerdict(EvaluateNodeTest(state, CoreCandidate()))
	if !strings.Contains(ok, "QUALIFIES") {
		t.Fatalf("qualifying render missing status: %q", ok)
	}
	bad := RenderVerdict(EvaluateNodeTest(state, Candidate{Name: "x", Surfaces: []string{"cache"}}))
	if !strings.Contains(bad, "DOES NOT QUALIFY") {
		t.Fatalf("refusing render missing status: %q", bad)
	}
	if !strings.Contains(bad, "cache") {
		t.Fatal("refusing render must disclose the evaluated surface")
	}
}
