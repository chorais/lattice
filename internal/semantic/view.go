package semantic

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// CorpusView is the realised-record context the engine evaluates against:
// the set of realised documents known to the caller, keyed by register
// class and canonical identity. The view is supplied, never inferred: the
// engine does not load the repository, does not mutate the view and does
// not treat absence of a record as structural truth.
//
// Ghost-identifier evaluation (OBS-V-01-D; G-7 A-3) is defined only against
// a supplied view: with a view, typed references are resolved and
// unresolved targets are observed as proposals; without a view, the ghost
// surface is skipped (recorded as zero in the summary) — never silently
// claimed as resolved.
type CorpusView struct {
	corpus *Corpus
	docs   []ViewDocument
}

// ViewDocument is one realised record in the view.
type ViewDocument struct {
	// Class is the register class id declared by the document envelope.
	Class string
	// Identity is the value of the class's register-marked identity field.
	Identity string
	// Object is the parsed `object` mapping node. Duplicate keys are
	// preserved (yaml.Node semantics): the corpus view is node-faithful.
	Object *yaml.Node
}

// NewCorpusView builds an empty view over a loaded corpus.
func NewCorpusView(c *Corpus) *CorpusView {
	return &CorpusView{corpus: c}
}

// AddDocument parses a realised document into the view. The document must
// carry a well-formed envelope (`revision` / `type` / `object`) and its
// declared type must be a register class of the corpus with a resolvable
// canonical identity value. Malformed input is an error: views are built
// from realised records only, and a defective view is worse than no view.
func (v *CorpusView) AddDocument(doc []byte) error {
	if v == nil || v.corpus == nil {
		return fmt.Errorf("semantic: view has no corpus")
	}
	var root yaml.Node
	if err := yaml.Unmarshal(doc, &root); err != nil {
		return fmt.Errorf("semantic: view document is not YAML: %w", err)
	}
	env := documentRoot(&root)
	if env == nil {
		return fmt.Errorf("semantic: view document is not a mapping envelope")
	}
	kind, _ := envelopeString(env, "type")
	if kind == "" {
		return fmt.Errorf("semantic: view document records no type")
	}
	ce, err := v.corpus.Class(kind)
	if err != nil {
		return fmt.Errorf("semantic: view document type %s: %w", kind, err)
	}
	obj := envelopeMapping(env, "object")
	if obj == nil {
		return fmt.Errorf("semantic: view document %s records no object mapping", kind)
	}
	idField := ce.IdentityField()
	if idField == nil {
		return fmt.Errorf("semantic: class %s has no register-marked identity field", kind)
	}
	identity := lastScalarValue(obj, idField.Name)
	if identity == "" {
		return fmt.Errorf("semantic: view document %s records no %s identity value", kind, idField.Name)
	}
	v.docs = append(v.docs, ViewDocument{Class: kind, Identity: identity, Object: obj})
	return nil
}

// Resolved reports whether the view holds a realised record of the given
// class with the given canonical identity.
func (v *CorpusView) Resolved(class, identifier string) bool {
	if v == nil {
		return false
	}
	for i := range v.docs {
		if v.docs[i].Class == class && v.docs[i].Identity == identifier {
			return true
		}
	}
	return false
}

// Documents returns the view's records for one class, in insertion order.
func (v *CorpusView) Documents(class string) []ViewDocument {
	if v == nil {
		return nil
	}
	var out []ViewDocument
	for i := range v.docs {
		if v.docs[i].Class == class {
			out = append(out, v.docs[i])
		}
	}
	return out
}

// Len reports the view size.
func (v *CorpusView) Len() int {
	if v == nil {
		return 0
	}
	return len(v.docs)
}

// documentRoot returns the mapping node of a YAML document root, or nil.
func documentRoot(root *yaml.Node) *yaml.Node {
	if root == nil || root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return nil
	}
	n := root.Content[0]
	if n.Kind != yaml.MappingNode {
		return nil
	}
	return n
}

// envelopeString returns the scalar string value of a top-level envelope key.
func envelopeString(env *yaml.Node, key string) (string, bool) {
	n := firstScalarValue(env, key)
	return n, n != ""
}

// envelopeMapping returns the mapping node of a top-level envelope key.
func envelopeMapping(env *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(env.Content); i += 2 {
		if env.Content[i].Value == key && env.Content[i+1].Kind == yaml.MappingNode {
			return env.Content[i+1]
		}
	}
	return nil
}

// firstScalarValue returns the first scalar value recorded for key at the
// top level of a mapping node (empty string when absent or non-scalar).
func firstScalarValue(m *yaml.Node, key string) string {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			if m.Content[i+1].Kind == yaml.ScalarNode {
				return strings.TrimSpace(m.Content[i+1].Value)
			}
			return ""
		}
	}
	return ""
}

// lastScalarValue returns the last scalar value recorded for key (map
// decoding semantics: later duplicates win). Empty string when absent.
func lastScalarValue(m *yaml.Node, key string) string {
	out := ""
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key && m.Content[i+1].Kind == yaml.ScalarNode {
			out = strings.TrimSpace(m.Content[i+1].Value)
		}
	}
	return out
}
