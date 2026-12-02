package topology

import (
	"strings"
	"testing"

	fsprovider "github.com/chorais/lattice/internal/store/fs"
)

// topoState derives topology state over a fresh filesystem provider.
func topoState(t *testing.T) *State {
	t.Helper()
	st, err := fsprovider.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	state, err := Derive(st)
	if err != nil {
		t.Fatalf("derive topology: %v", err)
	}
	return state
}

// TestDeriveSingleEstate verifies the DT-6 single-authority-domain
// derivation: exactly one domain, family-scope and operability boundaries,
// locator-plane scopes, containment and separation.
func TestDeriveSingleEstate(t *testing.T) {
	state := topoState(t)

	if state.RegisterRevision != RegisterRevision {
		t.Fatalf("register revision = %d, want %d", state.RegisterRevision, RegisterRevision)
	}
	if state.Domain.Designation != CoreDesignation {
		t.Fatalf("domain designation = %q, want %q", state.Domain.Designation, CoreDesignation)
	}
	if state.Domain.Classes == 0 {
		t.Fatal("domain declares no classes")
	}

	// Boundaries: DOMAIN + five families + OPERABILITY.
	kinds := map[string]string{}
	for _, b := range state.Boundaries {
		kinds[b.ID] = b.Kind
	}
	for _, want := range []string{BoundaryIDDomain, "AUTHORITY", "IDENTITY", "TOPOLOGY", "CAPABILITY", "ROUTING", BoundaryIDOperability} {
		if _, ok := kinds[want]; !ok {
			t.Fatalf("boundary %s not derived", want)
		}
	}
	if len(state.Boundaries) != 7 {
		t.Fatalf("boundaries = %d, want 7", len(state.Boundaries))
	}
	if kinds[BoundaryIDDomain] != KindDomain || kinds["AUTHORITY"] != KindFamilyScope || kinds[BoundaryIDOperability] != KindOperability {
		t.Fatalf("boundary kinds wrong: %v", kinds)
	}

	// Family boundaries must be non-empty and disjoint from the domain
	// boundary (they are subsets).
	domain, _ := state.Boundary(BoundaryIDDomain)
	if len(domain.Classes) == 0 {
		t.Fatal("domain boundary carries no classes")
	}
	auth, _ := state.Boundary("AUTHORITY")
	if len(auth.Classes) == 0 {
		t.Fatal("AUTHORITY family boundary carries no classes")
	}

	// Scopes: one locator per non-domain boundary, plane fixed.
	if len(state.Scopes) != 6 {
		t.Fatalf("scopes = %d, want 6", len(state.Scopes))
	}
	for _, sc := range state.Scopes {
		if sc.Plane != "LOCATOR" {
			t.Fatalf("scope %s plane = %q, want LOCATOR (TD-7R/SL-1)", sc.Name, sc.Plane)
		}
		want := "lattice://" + CoreDesignation + "/scope/" + sc.Name
		if sc.Address != want {
			t.Fatalf("scope %s address = %q, want %q", sc.Name, sc.Address, want)
		}
	}

	// Containment: every non-domain boundary within the domain.
	if len(state.Containments) != 6 {
		t.Fatalf("containments = %d, want 6", len(state.Containments))
	}

	if len(state.SeparationFindings) != 0 {
		t.Fatalf("separation findings on conformant derivation: %v", state.SeparationFindings)
	}
}

// TestValidateConformant verifies the validation report over a conformant
// derivation.
func TestValidateConformant(t *testing.T) {
	state := topoState(t)
	report := state.Validate()
	if !report.Conformant {
		for _, c := range report.Checks {
			if !c.Pass {
				t.Fatalf("check %s failed: %s", c.Name, c.Detail)
			}
		}
	}
	for _, want := range []string{"register-revision", "single-domain", "class-coverage", "scope-separation", "containment", "locator-plane-discipline"} {
		found := false
		for _, c := range report.Checks {
			if c.Name == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("validation missing check %s", want)
		}
	}
}

// TestGraphDeterministic verifies the DOT rendering is deterministic.
func TestGraphDeterministic(t *testing.T) {
	a := topoState(t).Graph()
	b := topoState(t).Graph()
	if a != b {
		t.Fatal("graph rendering is not deterministic across derivations")
	}
	if !strings.HasPrefix(a, "digraph lattice {") {
		t.Fatalf("graph is not a DOT digraph: %q", a[:40])
	}
	if !strings.Contains(a, CoreDesignation) {
		t.Fatal("graph missing the core domain node")
	}
	if !strings.Contains(a, "scope-") {
		t.Fatal("graph missing locator-plane scope nodes")
	}
}

// TestDeriveNilStoreFailsClosed verifies derivation refuses a nil store.
func TestDeriveNilStoreFailsClosed(t *testing.T) {
	if _, err := Derive(nil); err == nil {
		t.Fatal("derive over nil store must fail closed")
	}
}
