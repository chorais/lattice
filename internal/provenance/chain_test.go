// Provenance chain unit tests (REGISTRY-ARCHITECTURE PL-4 REAL-LAT-03):
// canonical chain declaration, mechanical resolution over the generated
// positive fixtures, PL-1 identity preservation, vacuous-surface
// indeterminacy, determinism and fail-closed unresolvability.
package provenance

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

const fixturesDir = "../../tests/fixtures/generated"

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixturesDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return raw
}

// replace performs a literal textual substitution over a fixture document.
func replace(t *testing.T, doc []byte, from, to string) []byte {
	t.Helper()
	s := string(doc)
	if !strings.Contains(s, from) {
		t.Fatalf("replace: pattern not found in fixture: %q", from)
	}
	return []byte(strings.ReplaceAll(s, from, to))
}

// TestDeclaredChainCanonical verifies the register-declared chain arrives
// verbatim, in canonical order, and as a defensive copy.
func TestDeclaredChainCanonical(t *testing.T) {
	chain := gen.ProvenanceChain()
	if len(chain) != 6 {
		t.Fatalf("declared chain has %d elements, want 6", len(chain))
	}
	want := []struct{ id, name, question string }{
		{"PR-1", "Authority Origin", "Who asserts this?"},
		{"PR-2", "Authority Domain", "Which Domain stands behind the claim?"},
		{"PR-3", "Lineage", "How did the declaration reach its present state?"},
		{"PR-4", "Evidence", "What supports the claim?"},
		{"PR-5", "Delegation", "Is authority direct or delegated?"},
		{"PR-6", "Integrity Context", "Can participants determine whether the declaration has changed?"},
	}
	for i, w := range want {
		e := chain[i]
		if e.ID != w.id || e.Name != w.name || e.Question != w.question {
			t.Errorf("element %d = {%s %s %q}, want {%s %s %q}", i, e.ID, e.Name, e.Question, w.id, w.name, w.question)
		}
		if e.Carriage != "must-answer" {
			t.Errorf("element %s carriage = %q, want must-answer", e.ID, e.Carriage)
		}
	}
	// Element surfaces arrive in register-declared order.
	if got := chain[0].Surfaces; !reflect.DeepEqual(got, []string{"Authority"}) {
		t.Errorf("PR-1 surfaces = %v, want [Authority]", got)
	}
	if got := chain[2].Surfaces; !reflect.DeepEqual(got, []string{"Provenance", "Lineage", "Derived From", "Evolved From"}) {
		t.Errorf("PR-3 surfaces = %v, want [Provenance Lineage Derived From Evolved From]", got)
	}
	if got := chain[3].Surfaces; !reflect.DeepEqual(got, []string{"Evidence", "Source Knowledge"}) {
		t.Errorf("PR-4 surfaces = %v, want [Evidence Source Knowledge]", got)
	}
	if got := chain[4].Surfaces; !reflect.DeepEqual(got, []string{"Authority", "Governing Instrument"}) {
		t.Errorf("PR-5 surfaces = %v, want [Authority Governing Instrument]", got)
	}
	if len(chain[5].Surfaces) != 0 || !chain[5].AnsweredByEnvelope {
		t.Errorf("PR-6 must be envelope-answered with no surfaces; got %v envelope=%v", chain[5].Surfaces, chain[5].AnsweredByEnvelope)
	}
	// Defensive copy: mutating the returned slice must not affect the
	// declaration.
	chain[0].Name = "mutated"
	if gen.ProvenanceChain()[0].Name != "Authority Origin" {
		t.Error("ProvenanceChain is not a defensive copy")
	}
}

// expectedAnsweredBy is the per-fixture expected answering-surface sequence,
// in canonical order.
func expectedAnsweredBy(class string) []string {
	base := []string{"Authority", "Authority"}
	// PR-6 is answered by the canonical envelope in every fixture.
	base = append(base, "envelope")
	switch class {
	case "FA-ASSERTION":
		return append(base[:2:2], "Provenance", "Evidence", "Authority", "envelope")
	case "FA-ENGRAM":
		return append(base[:2:2], "Provenance", "Source Knowledge", "Authority", "envelope")
	case "FA-RELATIONSHIP":
		return append(base[:2:2], "Provenance", "Evidence", "Authority", "envelope")
	}
	return nil
}

// TestResolvePositiveFixtures resolves the three generated positive
// authority-claim fixtures: the chain is fully answerable and every element
// is answered by its register-declared surface.
func TestResolvePositiveFixtures(t *testing.T) {
	for class, name := range fixtures {
		t.Run(class, func(t *testing.T) {
			chain, err := Resolve(readFixture(t, name))
			if err != nil {
				t.Fatalf("resolve %s: %v", name, err)
			}
			if chain.ClassID != class {
				t.Errorf("class = %q, want %q", chain.ClassID, class)
			}
			if chain.Revision != 18 {
				t.Errorf("revision = %d, want 18", chain.Revision)
			}
			if !chain.IdentityKnown {
				t.Fatalf("identity unknown for %s@18", class)
			}
			if len(chain.Elements) != 6 {
				t.Fatalf("resolved %d elements, want 6", len(chain.Elements))
			}
			if !chain.Answerable() || chain.Unanswered() != nil {
				t.Fatalf("chain not fully answerable: %+v", chain.Unanswered())
			}
			want := expectedAnsweredBy(class)
			for i, e := range chain.Elements {
				if e.AnsweredBy != want[i] {
					t.Errorf("element %d (%s) answered by %q, want %q", i, e.ElementID, e.AnsweredBy, want[i])
				}
				if e.Answerable != true || e.Value == "" {
					t.Errorf("element %s not answered with a value: %+v", e.ElementID, e)
				}
			}
			// PR-6 is answered by the canonical envelope.
			if chain.Elements[5].AnsweredBy != "envelope" {
				t.Errorf("PR-6 answered by %q, want envelope", chain.Elements[5].AnsweredBy)
			}
		})
	}
}

// TestResolveIdentityTriple verifies the chain carries the PL-1 canonical
// identity triple (namespace+name+version) derived through the register
// machinery.
func TestResolveIdentityTriple(t *testing.T) {
	want := map[string]string{
		"FA-ASSERTION":    "FA/ASSERTION@18",
		"FA-ENGRAM":       "FA/ENGRAM@18",
		"FA-RELATIONSHIP": "FA/RELATIONSHIP@18",
	}
	for class, canonical := range want {
		t.Run(class, func(t *testing.T) {
			chain, err := Resolve(readFixture(t, fixtures[class]))
			if err != nil {
				t.Fatalf("resolve: %v", err)
			}
			if chain.Identity.Canonical() != canonical {
				t.Errorf("identity = %q, want %q", chain.Identity.Canonical(), canonical)
			}
			ref, ok := gen.IdentityOf(class, 18)
			if !ok || ref != chain.Identity {
				t.Errorf("chain identity does not match gen.IdentityOf: %+v vs %+v", chain.Identity, ref)
			}
		})
	}
}

var fixtures = map[string]string{
	"FA-ASSERTION":    "assertion-positive-full.yaml",
	"FA-ENGRAM":       "fa-engram-positive-full.yaml",
	"FA-RELATIONSHIP": "fa-relationship-positive-full.yaml",
}

// TestVacuousSurfaceIsIndeterminate verifies the determinacy predicate: a
// surface that carries only empty values does not answer its element.
func TestVacuousSurfaceIsIndeterminate(t *testing.T) {
	t.Run("PR-1 vacuous authority mapping", func(t *testing.T) {
		doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
			"    regime: organisational\n    authority_ref: ECOS-F",
			"    regime: \"\"\n    authority_ref: \"\"")
		chain, err := Resolve(doc)
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		r := chain.Unanswered()
		if r == nil {
			t.Fatal("vacuous Authority answered PR-1: answer that carries no content is not an answer")
		}
		if r.ElementID != "PR-1" {
			t.Errorf("first unanswered = %s, want PR-1", r.ElementID)
		}
		if r.Answerable {
			t.Error("PR-1 reported answerable")
		}
	})
	t.Run("PR-3 vacuous provenance mapping", func(t *testing.T) {
		doc := replace(t, readFixture(t, "fa-engram-positive-full.yaml"),
			"    note: Provenance", "    note: \"\"")
		chain, err := Resolve(doc)
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		r := chain.Unanswered()
		if r == nil || r.ElementID != "PR-3" {
			t.Fatalf("first unanswered = %+v, want PR-3", r)
		}
		// The origin and delegation elements are still answered by the
		// intact Authority surface.
		if chain.Elements[0].AnsweredBy != "Authority" || chain.Elements[4].AnsweredBy != "Authority" {
			t.Errorf("PR-1/PR-5 answered by %q/%q, want Authority/Authority",
				chain.Elements[0].AnsweredBy, chain.Elements[4].AnsweredBy)
		}
	})
	t.Run("PR-4 empty evidence sequence", func(t *testing.T) {
		doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
			"  Evidence:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000", "  Evidence: []")
		chain, err := Resolve(doc)
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		if r := chain.Unanswered(); r == nil || r.ElementID != "PR-4" {
			t.Fatalf("first unanswered = %+v, want PR-4", r)
		}
	})
}

// TestUnresolvableDocumentIsRefused verifies fail-closed behaviour for
// documents that carry no resolvable envelope.
func TestUnresolvableDocumentIsRefused(t *testing.T) {
	for name, doc := range map[string][]byte{
		"empty":       {},
		"unparseable": []byte("not: [valid"),
		"scalar root": []byte("just a string"),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Resolve(doc); err == nil {
				t.Fatal("unresolvable document resolved without error")
			}
		})
	}
}

// TestResolveDeterminism verifies byte-identical re-execution over identical
// input.
func TestResolveDeterminism(t *testing.T) {
	doc := readFixture(t, "fa-engram-positive-full.yaml")
	first, err := Resolve(doc)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	second, err := Resolve(doc)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Error("repeated resolution is not identical")
	}
}

// TestRecordRefExtraction verifies the chain reports the store-layer record
// reference for observability.
func TestRecordRefExtraction(t *testing.T) {
	chain, err := Resolve(readFixture(t, "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if chain.RecordRef != (store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-positive-001"}) {
		t.Errorf("record ref = %+v", chain.RecordRef)
	}
}
