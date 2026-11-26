// Package provenance resolves the canonical six-element provenance chain
// (ADR-0157 D-4; REGISTRY-ARCHITECTURE PL-4, register revision 13) over
// authority-claim documents.
//
// Resolution is mechanical and read-only. For each register-declared chain
// element, it answers one question and one question only: is the element's
// question answerable from the register-declared surfaces of the document as
// received? It never evaluates meaning, never scores or weighs answers, and
// never becomes trust (ADR-0157 D-6: provenance is evaluated read-only and
// never converts into a trust posture). No source record is amended: the
// chain resolves over surfaces that already exist in the class contracts.
//
// The answer-surface registry itself is generated contract data
// (gen.ProvenanceChain): every element, question and surface traces to the
// Canonical Contract Register; this package adds no surface of its own.
package provenance

import (
	"fmt"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// Resolution is the per-element answer of a chain evaluation.
type Resolution struct {
	// ElementID is the canonical chain element identifier (PR-1..PR-6).
	ElementID string
	// Name is the register-declared element name (e.g. "Authority Origin").
	Name string
	// Question is the element's question, transcribed verbatim from the
	// owning determination (ADR-0157 D-4).
	Question string
	// AnsweredBy names what answered the element: the contract surface that
	// carried a determinate answer, or "envelope" for PR-6. Empty when the
	// element is unanswered.
	AnsweredBy string
	// Value is the verbatim answer carried by the answering surface: the
	// scalar text for a scalar answer, the rendered YAML for a structured
	// answer. Resolution never interprets this value. Empty when unanswered.
	Value string
	// Answerable reports whether the element's question is answerable from
	// the document as received (the ADR-0157 D-5 carriage floor).
	Answerable bool
}

// Chain is the resolved provenance chain of one document. Identity carries
// the PL-1 canonical identity triple of the document's class and declared
// revision when derivable; IdentityKnown is false — never an invented
// identity — when the class is unknown or the revision unsupported
// (gen.IdentityOf fail-closed discipline).
type Chain struct {
	ClassID       string
	Revision      int
	Identity      gen.RecordIdentity
	IdentityKnown bool
	RecordRef     store.RecordRef
	Elements      []Resolution
}

// Answerable reports whether every chain element's question is answerable
// from the document as received (ADR-0157 D-5 carriage floor).
func (c Chain) Answerable() bool {
	for _, r := range c.Elements {
		if !r.Answerable {
			return false
		}
	}
	return len(c.Elements) > 0
}

// Unanswered returns the first unanswered element in canonical order, or nil
// when the chain is fully answered.
func (c Chain) Unanswered() *Resolution {
	for i := range c.Elements {
		if !c.Elements[i].Answerable {
			return &c.Elements[i]
		}
	}
	return nil
}

// Resolve evaluates the canonical provenance chain over document. The
// document must carry the WP-04 interchange envelope (revision, type,
// object); a document that cannot be resolved yields an error — the caller
// classifies the refusal (an unresolvable document has no answerable
// authority origin). Resolution is deterministic: elements are visited in
// canonical PR-1..PR-6 order and surfaces in register-declared order, so
// re-execution over identical input is byte-identical.
func Resolve(document []byte) (Chain, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(document, &root); err != nil {
		return Chain{}, fmt.Errorf("provenance: document is not parseable YAML: %w", err)
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 || root.Content[0].Kind != yaml.MappingNode {
		return Chain{}, fmt.Errorf("provenance: document envelope is not a mapping")
	}
	doc := root.Content[0]
	var revNode, typeNode, objectNode *yaml.Node
	for i := 0; i+1 < len(doc.Content); i += 2 {
		switch doc.Content[i].Value {
		case "revision":
			revNode = doc.Content[i+1]
		case "type":
			typeNode = doc.Content[i+1]
		case "object":
			objectNode = doc.Content[i+1]
		}
	}
	if revNode == nil || typeNode == nil || objectNode == nil ||
		revNode.Kind != yaml.ScalarNode || typeNode.Kind != yaml.ScalarNode || objectNode.Kind != yaml.MappingNode {
		return Chain{}, fmt.Errorf("provenance: document envelope is incomplete (revision, type, object required)")
	}
	rev, err := strconv.Atoi(revNode.Value)
	if err != nil {
		return Chain{}, fmt.Errorf("provenance: document revision is not an integer: %s", revNode.Value)
	}

	chain := Chain{
		ClassID:   typeNode.Value,
		Revision:  rev,
		RecordRef: store.RecordRef{Class: typeNode.Value, ID: objectID(objectNode, typeNode.Value)},
	}
	if id, ok := gen.IdentityOf(chain.ClassID, rev); ok {
		chain.Identity = id
		chain.IdentityKnown = true
	}

	for _, e := range gen.ProvenanceChain() {
		r := Resolution{ElementID: e.ID, Name: e.Name, Question: e.Question}
		if e.AnsweredByEnvelope {
			// PR-6 Integrity Context is answered by the canonical document
			// envelope itself: register revision, class and the PL-1
			// identity let any receiving domain determine whether the
			// declaration changed. This is the change-detectability
			// requirement answered structurally; no integrity mechanism,
			// cryptographic or otherwise, is adopted (ADR-0157 D-11).
			r.Answerable = true
			r.AnsweredBy = "envelope"
			r.Value = envelopeAnswer(chain)
		} else {
			for _, surface := range e.Surfaces {
				if n := findField(objectNode, surface); n != nil {
					if v, ok := determinateAnswer(n); ok {
						r.Answerable = true
						r.AnsweredBy = surface
						r.Value = v
						break
					}
				}
			}
		}
		chain.Elements = append(chain.Elements, r)
	}
	return chain, nil
}

// envelopeAnswer renders the PR-6 envelope answer verbatim: the declared
// register revision, the contract class and the canonical PL-1 identity
// triple where derivable. It is exactly the information a receiving domain
// compares to detect that a declaration changed.
func envelopeAnswer(c Chain) string {
	s := "register revision " + strconv.Itoa(c.Revision) + "; class " + c.ClassID
	if c.IdentityKnown {
		s += "; identity " + c.Identity.Canonical()
	}
	return s
}

// objectID extracts the record identifier from the object mapping: the
// register-marked IR-1 identity field where the class declares one, the
// conventional Id field otherwise, empty when neither carries a scalar. The
// reference is reported for observability only; identity remains a
// store-layer concern (records are keyed by contract class + ULID).
func objectID(object *yaml.Node, classID string) string {
	if name := gen.RecordIdentityField(classID); name != "" {
		if n := findField(object, name); n != nil && n.Kind == yaml.ScalarNode && strings.TrimSpace(n.Value) != "" {
			return n.Value
		}
	}
	if n := findField(object, "Id"); n != nil && n.Kind == yaml.ScalarNode {
		return n.Value
	}
	return ""
}

// findField returns the value node of the named field of a mapping node, or
// nil when the field is absent.
func findField(mapping *yaml.Node, name string) *yaml.Node {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Kind == yaml.ScalarNode && mapping.Content[i].Value == name {
			return mapping.Content[i+1]
		}
	}
	return nil
}

// determinateAnswer evaluates the mechanical determinacy predicate over a
// surface node and returns the verbatim answer text when determinate.
//
// Determinacy is purely structural and meaning-free (the resolver never
// evaluates what an answer says):
//
//   - a scalar is determinate when its trimmed text is non-empty;
//   - a mapping is determinate when it carries at least one entry whose
//     value is determinate (recursively) — an empty or all-vacuous mapping
//     is indeterminate;
//   - a sequence is determinate when it carries at least one determinate
//     item — an empty sequence is indeterminate;
//   - a null is indeterminate.
//
// A vacuous surface (e.g. a mapping whose every scalar is empty) does not
// answer its element: an answer that carries no content is not an answer.
func determinateAnswer(n *yaml.Node) (string, bool) {
	if isNullNode(n) {
		return "", false
	}
	switch n.Kind {
	case yaml.ScalarNode:
		if strings.TrimSpace(n.Value) == "" {
			return "", false
		}
		return n.Value, true
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			if _, ok := determinateAnswer(n.Content[i+1]); ok {
				out, err := renderNode(n)
				if err != nil {
					return "", false
				}
				return out, true
			}
		}
		return "", false
	case yaml.SequenceNode:
		for _, item := range n.Content {
			if _, ok := determinateAnswer(item); ok {
				out, err := renderNode(n)
				if err != nil {
					return "", false
				}
				return out, true
			}
		}
		return "", false
	default:
		return "", false
	}
}

// renderNode renders a node verbatim (the YAML text a receiving domain
// would read).
func renderNode(n *yaml.Node) (string, error) {
	if n.Kind == yaml.ScalarNode {
		return n.Value, nil
	}
	out, err := yaml.Marshal(n)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(out), "\n"), nil
}

func isNullNode(n *yaml.Node) bool {
	return n != nil && n.Kind == yaml.ScalarNode && n.Tag == "!!null"
}
