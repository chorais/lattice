// Package fabric renders the persisted knowledge fabric as a deterministic
// DOT graph (ALPHA-DEMO:2 Priority 5 demonstration visualisation).
//
// The fabric is built exclusively from real store surfaces: enumeration
// (Scoped Read-Path Enumeration), retrieval (revalidating read path) and
// the canonical RecordReference encoding inside persisted documents. Nothing
// is synthesised:
//
//   - nodes are persisted records (class, identity);
//   - edges are the RecordReference relationships carried by the documents;
//   - a record that fails retrieval validation is rendered as a
//     governance-denied node (fail-closed made visible — WP-05-AC5/AC-9:
//     an invalid stored record is never returned), never silently skipped;
//   - a reference whose target record is absent is rendered as an
//     unresolved node (references identify, they never embed — ADR-0116
//     D-4), never silently dropped.
//
// Determinism: class order, node order and edge order are canonical
// (byte-wise lexicographic); the DOT output for a given store state is
// byte-identical across runs (SC-4 posture).
package fabric

import (
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// Node is one record in the fabric.
type Node struct {
	Class string
	ID    string
	// RetrieveError is set when the stored record failed retrieval
	// validation (governance-denied overlay). Empty means the record was
	// admitted through the revalidating read path.
	RetrieveError string
	// Unresolved marks a referenced identity with no persisted record.
	Unresolved bool
}

// Edge is one RecordReference relationship between two records.
type Edge struct {
	FromClass string
	FromID    string
	ToClass   string
	ToID      string
	// Label is the enclosing document field carrying the reference
	// (e.g. Evidence, Derived From, Supersedes, Contradictions).
	Label string
}

// Graph is the built fabric.
type Graph struct {
	Nodes []Node
	Edges []Edge
}

// Build walks the store's classes (or the given subset) through enumeration
// and retrieval, extracting RecordReference relationships from the persisted
// documents. Store errors are fail closed: they abort the build and are
// reported to the caller (never swallowed, never success-shaped).
func Build(st store.Store, classes []string) (Graph, error) {
	if len(classes) == 0 {
		classes = gen.ContractClassIDs()
	} else {
		classes = append([]string(nil), classes...)
		sort.Strings(classes)
	}

	g := Graph{}
	nodeIndex := map[string]bool{}

	for _, class := range classes {
		refs, err := st.Enumerate(class)
		if err != nil {
			return Graph{}, fmt.Errorf("enumerate %s: %w", class, err)
		}
		for _, ref := range refs {
			node := Node{Class: ref.Class, ID: ref.ID}
			doc, err := st.Retrieve(ref)
			if err != nil {
				// Fail-closed retrieval: the record exists but is never
				// returned. Rendered as governance-denied, not skipped.
				node.RetrieveError = err.Error()
				g.Nodes = append(g.Nodes, node)
				nodeIndex[nodeKey(node)] = true
				continue
			}
			g.Nodes = append(g.Nodes, node)
			nodeIndex[nodeKey(node)] = true

			docRefs, labelErr := extractReferences(doc)
			if labelErr != nil {
				return Graph{}, fmt.Errorf("read references %s: %w", ref.String(), labelErr)
			}
			for _, r := range docRefs {
				target := Node{Class: r.targetClass, ID: r.identifier}
				if !nodeIndex[nodeKey(target)] {
					target.Unresolved = true
					g.Nodes = append(g.Nodes, target)
					nodeIndex[nodeKey(target)] = true
				}
				g.Edges = append(g.Edges, Edge{
					FromClass: ref.Class,
					FromID:    ref.ID,
					ToClass:   target.Class,
					ToID:      target.ID,
					Label:     r.label,
				})
			}
		}
	}

	sort.SliceStable(g.Nodes, func(i, j int) bool { return nodeKey(g.Nodes[i]) < nodeKey(g.Nodes[j]) })
	sort.SliceStable(g.Edges, func(i, j int) bool { return edgeKey(g.Edges[i]) < edgeKey(g.Edges[j]) })

	// Deduplicate identical edges (the same relationship repeated in the
	// document tree carries no additional fabric meaning).
	deduped := g.Edges[:0]
	for i, e := range g.Edges {
		if i == 0 || edgeKey(e) != edgeKey(g.Edges[i-1]) {
			deduped = append(deduped, e)
		}
	}
	g.Edges = deduped
	return g, nil
}

type docReference struct {
	targetClass string
	identifier  string
	label       string
}

// extractReferences walks the document's canonical envelope (`object:`)
// subtree collecting every RecordReference-shaped mapping
// ({target_class, identifier}), labelled by its enclosing key. The walk is
// generic: the reference encoding is canonical across all classes
// (gen.RecordReference yaml tags), so the fabric needs no per-class knowledge.
func extractReferences(doc []byte) ([]docReference, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(doc, &root); err != nil {
		return nil, fmt.Errorf("document is not parseable YAML: %w", err)
	}
	if root.Kind == yaml.DocumentNode {
		if len(root.Content) != 1 {
			return nil, fmt.Errorf("document must carry exactly one root node")
		}
		root = *root.Content[0]
	}
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("document root must be a mapping")
	}

	var out []docReference
	var walk func(node *yaml.Node, label string)
	walk = func(node *yaml.Node, label string) {
		switch node.Kind {
		case yaml.MappingNode:
			// RecordReference shape: a mapping carrying both target_class
			// and identifier scalar keys.
			if isRecordReference(node) {
				out = append(out, docReference{
					targetClass: scalarValue(node, "target_class"),
					identifier:  scalarValue(node, "identifier"),
					label:       label,
				})
				return
			}
			for i := 0; i+1 < len(node.Content); i += 2 {
				key, value := node.Content[i], node.Content[i+1]
				walk(value, key.Value)
			}
		case yaml.SequenceNode:
			for _, item := range node.Content {
				walk(item, label)
			}
		}
	}
	for i := 0; i+1 < len(root.Content); i += 2 {
		if root.Content[i].Value == "object" {
			walk(root.Content[i+1], "")
		}
	}
	return out, nil
}

func isRecordReference(node *yaml.Node) bool {
	return scalarValue(node, "target_class") != "" && scalarValue(node, "identifier") != ""
}

func scalarValue(mapping *yaml.Node, key string) string {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key && mapping.Content[i+1].Kind == yaml.ScalarNode {
			return mapping.Content[i+1].Value
		}
	}
	return ""
}

func nodeKey(n Node) string { return n.Class + "/" + n.ID }

func edgeKey(e Edge) string {
	return nodeKey(Node{Class: e.FromClass, ID: e.FromID}) + ">" + e.Label + ">" + nodeKey(Node{Class: e.ToClass, ID: e.ToID})
}

// DOT renders the fabric as a deterministic DOT digraph with the governance
// overlay: class-coloured nodes, reference-labelled edges, governance-denied
// records and unresolved references rendered distinctly, and an admission-gate
// legend stating the fail-closed contract.
func (g Graph) DOT() string {
	var b strings.Builder
	b.WriteString("digraph lattice_fabric {\n")
	b.WriteString("  rankdir=LR;\n")
	b.WriteString("  labelloc=\"t\";\n")
	b.WriteString("  label=\"Lattice Knowledge Fabric (real store surfaces; admission is fail-closed)\";\n\n")

	// Class colour assignment in canonical order — deterministic.
	classOrder := []string{}
	seen := map[string]bool{}
	for _, n := range g.Nodes {
		if !seen[n.Class] {
			seen[n.Class] = true
			classOrder = append(classOrder, n.Class)
		}
	}
	sort.Strings(classOrder)
	palette := []string{"lightblue", "lightgreen", "wheat", "thistle", "lightsalmon", "palegreen", "lightcyan", "pink"}
	colour := map[string]string{}
	for i, c := range classOrder {
		colour[c] = palette[i%len(palette)]
	}

	for _, n := range g.Nodes {
		id := dotID(nodeKey(n))
		switch {
		case n.RetrieveError != "":
			fmt.Fprintf(&b, "  %s [label=\"%s\\nDENIED (fail-closed retrieve)\", shape=box, style=\"dashed,filled\", fillcolor=salmon, fontcolor=darkred];\n", id, dotLabel(n.Class, n.ID))
		case n.Unresolved:
			fmt.Fprintf(&b, "  %s [label=\"%s\\nunresolved reference\", shape=box, style=dashed, color=gray];\n", id, dotLabel(n.Class, n.ID))
		default:
			fmt.Fprintf(&b, "  %s [label=\"%s\", shape=box, style=filled, fillcolor=%s];\n", id, dotLabel(n.Class, n.ID), colour[n.Class])
		}
	}
	if len(g.Nodes) > 0 {
		b.WriteString("\n")
	}
	for _, e := range g.Edges {
		fmt.Fprintf(&b, "  %s -> %s [label=\"%s\"];\n",
			dotID(nodeKey(Node{Class: e.FromClass, ID: e.FromID})),
			dotID(nodeKey(Node{Class: e.ToClass, ID: e.ToID})),
			dotEscape(e.Label))
	}

	b.WriteString("\n  subgraph cluster_legend {\n")
	b.WriteString("    label=\"Governance overlay\";\n")
	b.WriteString("    legend [shape=plaintext, label=<\n")
	b.WriteString("      <table border=\"0\" cellborder=\"0\" cellspacing=\"1\">\n")
	b.WriteString("        <tr><td align=\"left\">admission gate: contract validation — non-conformant documents are never persisted (ET-1 fail closed)</td></tr>\n")
	b.WriteString("        <tr><td align=\"left\">red dashed box: stored record failed retrieval validation and is never returned (fail-closed)</td></tr>\n")
	b.WriteString("        <tr><td align=\"left\">gray dashed box: referenced identity with no persisted record</td></tr>\n")
	b.WriteString("        <tr><td align=\"left\">edges: canonical RecordReference relationships, labelled by document field</td></tr>\n")
	b.WriteString("      </table>\n")
	b.WriteString("    >];\n  }\n")
	b.WriteString("}\n")
	return b.String()
}

func dotLabel(class, id string) string {
	return dotEscape(class) + "\\n" + dotEscape(id)
}

func dotID(key string) string {
	return "n_" + strings.ReplaceAll(strings.ReplaceAll(key, "/", "_"), "-", "_")
}

func dotEscape(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "'")
	return s
}
