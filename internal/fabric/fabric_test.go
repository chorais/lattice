// Fabric surface tests (ALPHA-DEMO:2 AD2-WP4): the DOT visualisation is built
// exclusively from real store surfaces — enumeration, revalidating retrieval
// and the canonical RecordReference encoding — with the fail-closed governance
// overlay rendered, never silently skipped.
package fabric

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	fsprovider "github.com/chorais/lattice/internal/store/fs"
)

// seedFixture persists a generated fixture document into a filesystem
// provider rooted at a temp directory.
func seedFixture(t *testing.T, root, fixture string) {
	t.Helper()
	doc, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "generated", fixture))
	if err != nil {
		t.Fatalf("read fixture %s: %v", fixture, err)
	}
	st, err := fsprovider.Open(root)
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	if _, err := st.Persist(doc); err != nil {
		t.Fatalf("seed %s: %v", fixture, err)
	}
}

// The fabric over the seeded assertion fixture carries the real record node,
// the real Evidence/Derived From/Supersedes/Contradictions references, and
// renders the referenced identity as unresolved (it has no persisted record —
// references identify, they never embed).
func TestBuildFromRealFixture(t *testing.T) {
	root := t.TempDir()
	seedFixture(t, root, "assertion-positive-full.yaml")

	st, err := fsprovider.Open(root)
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	g, err := Build(st, []string{"FA-ASSERTION"})
	if err != nil {
		t.Fatalf("build fabric: %v", err)
	}

	if len(g.Nodes) != 2 {
		t.Fatalf("node count = %d, want 2 (record + unresolved reference)", len(g.Nodes))
	}
	var record, unresolved *Node
	for i := range g.Nodes {
		switch {
		case g.Nodes[i].ID == "asrt-positive-001":
			record = &g.Nodes[i]
		case g.Nodes[i].ID == "asrt-evidence-000":
			unresolved = &g.Nodes[i]
		}
	}
	if record == nil || unresolved == nil {
		t.Fatalf("expected record asrt-positive-001 and unresolved asrt-evidence-000, got %+v", g.Nodes)
	}
	if record.RetrieveError != "" || unresolved.RetrieveError != "" {
		t.Fatalf("no retrieval failures expected on this store: %+v", g.Nodes)
	}
	if !unresolved.Unresolved {
		t.Fatalf("referenced identity with no persisted record must be unresolved")
	}
	if len(g.Edges) != 4 {
		t.Fatalf("edge count = %d, want 4 (Evidence, Derived From, Supersedes, Contradictions)", len(g.Edges))
	}
	labels := map[string]bool{}
	for _, e := range g.Edges {
		labels[e.Label] = true
	}
	for _, want := range []string{"Evidence", "Derived From", "Supersedes", "Contradictions"} {
		if !labels[want] {
			t.Fatalf("missing reference edge label %q in %+v", want, labels)
		}
	}
}

// The governance overlay renders a stored record that fails retrieval
// validation as DENIED (fail-closed retrieve) — never silently skipped —
// while conformant records render normally.
func TestGovernanceDeniedOverlay(t *testing.T) {
	root := t.TempDir()
	seedFixture(t, root, "assertion-positive-full.yaml")

	// Corrupt the stored record on disk: it now exists but fails the
	// revalidating read path.
	corrupt := filepath.Join(root, "records", "FA-ASSERTION", "asrt-positive-001.yaml")
	if err := os.WriteFile(corrupt, []byte("not: a lattice document\n"), 0o644); err != nil {
		t.Fatalf("corrupt record: %v", err)
	}

	st, err := fsprovider.Open(root)
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	g, err := Build(st, []string{"FA-ASSERTION"})
	if err != nil {
		t.Fatalf("build fabric: %v", err)
	}
	if len(g.Nodes) != 1 {
		t.Fatalf("node count = %d, want 1 (denied record only)", len(g.Nodes))
	}
	if g.Nodes[0].RetrieveError == "" {
		t.Fatalf("expected retrieval failure overlay on corrupted record")
	}

	dot := g.DOT()
	if !strings.Contains(dot, "DENIED (fail-closed retrieve)") {
		t.Fatalf("DOT missing governance-denied marker:\n%s", dot)
	}
	if !strings.Contains(dot, "digraph lattice_fabric") {
		t.Fatalf("DOT missing digraph header")
	}
}

// Determinism: the DOT output for a given store state is byte-identical
// across builds (SC-4 posture).
func TestDOTDeterministic(t *testing.T) {
	root := t.TempDir()
	seedFixture(t, root, "assertion-positive-full.yaml")
	st, err := fsprovider.Open(root)
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	first, err := Build(st, nil)
	if err != nil {
		t.Fatalf("build fabric: %v", err)
	}
	second, err := Build(st, nil)
	if err != nil {
		t.Fatalf("build fabric: %v", err)
	}
	if first.DOT() != second.DOT() {
		t.Fatalf("DOT output not deterministic across builds")
	}
}

// The DOT renders the governance-overlay legend and the class-coloured
// record nodes.
func TestDOTLegendAndNodes(t *testing.T) {
	root := t.TempDir()
	seedFixture(t, root, "assertion-positive-full.yaml")
	st, err := fsprovider.Open(root)
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	g, err := Build(st, nil)
	if err != nil {
		t.Fatalf("build fabric: %v", err)
	}
	dot := g.DOT()
	for _, want := range []string{
		"Governance overlay",
		"admission gate: contract validation",
		"FA-ASSERTION\\nasrt-positive-001",
		"unresolved reference",
		"FA-ASSERTION\\nasrt-evidence-000",
	} {
		if !strings.Contains(dot, want) {
			t.Fatalf("DOT missing %q:\n%s", want, dot)
		}
	}
}
