package repository

import (
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// Document-shape helpers for the repository layer. These are extraction
// utilities over the WP-04 interchange document, strictly subordinate to
// the generated contract layer: conformance is decided exclusively by
// internal/contract/gen (ADR-0140 D-5 layer allocation). The helpers read
// two path-layer conventions — the Supersedes binding set and the
// retirement marker — and never validate contract field content.

// docObject returns the record object node (the envelope's "object"
// mapping) of a contract document.
func docObject(data []byte) (*yaml.Node, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, store.ET1(opRepository, "", "", "document is not parseable YAML: "+err.Error())
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return nil, store.ET1(opRepository, "", "", "document is empty")
	}
	doc := root.Content[0]
	if doc.Kind != yaml.MappingNode {
		return nil, store.ET1(opRepository, "", "", "document root must be a mapping")
	}
	object := mapValue(doc, "object")
	if object == nil || object.Kind != yaml.MappingNode {
		return nil, store.ET1(opRepository, "", "", "document envelope missing object mapping")
	}
	return object, nil
}

// mapValue returns the value node of a mapping key, or nil when absent.
func mapValue(mapping *yaml.Node, key string) *yaml.Node {
	if mapping == nil || mapping.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		if mapping.Content[i].Value == key {
			return mapping.Content[i+1]
		}
	}
	return nil
}

// refListOf extracts record references from a sequence of
// {target_class, identifier} mapping entries (the typed reference shape of
// the generated contract layer).
func refListOf(node *yaml.Node, op, rule string) ([]store.RecordRef, error) {
	if node == nil {
		return nil, nil
	}
	if node.Kind != yaml.SequenceNode {
		return nil, store.ET1(op, rule, supersedesField, "reference set must be a sequence")
	}
	refs := make([]store.RecordRef, 0, len(node.Content))
	for _, entry := range node.Content {
		if entry.Kind != yaml.MappingNode {
			return nil, store.ET1(op, rule, supersedesField, "reference entries must be mappings")
		}
		class := mapValue(entry, targetClassField)
		id := mapValue(entry, referenceIDField)
		if class == nil || class.Kind != yaml.ScalarNode || class.Value == "" {
			return nil, store.ET1(op, rule, targetClassField, "reference entry missing target_class")
		}
		if id == nil || id.Kind != yaml.ScalarNode || id.Value == "" {
			return nil, store.ET1(op, rule, referenceIDField, "reference entry missing identifier")
		}
		refs = append(refs, store.RecordRef{Class: class.Value, ID: id.Value})
	}
	return refs, nil
}

// supersedesRefs extracts the record's declared supersession bindings. An
// absent or empty binding set yields nil, nil. A structurally malformed
// binding set is ET-1 under the caller's rule label (fail closed).
func supersedesRefs(data []byte, op, rule string) ([]store.RecordRef, error) {
	object, err := docObject(data)
	if err != nil {
		return nil, err
	}
	binding := mapValue(object, supersedesField)
	if binding == nil {
		return nil, nil
	}
	if binding.Kind == yaml.ScalarNode && binding.Tag == "!!null" {
		return nil, nil
	}
	refs, err := refListOf(binding, op, rule)
	if err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return nil, nil
	}
	return refs, nil
}

// bindsPredecessor reports whether the document's binding set names prior.
// Structural malformation reports false: the caller's binding-discipline
// refusals govern admission.
func bindsPredecessor(data []byte, prior store.RecordRef) bool {
	refs, err := supersedesRefs(data, opUpdate, RuleUpdateBinding)
	if err != nil {
		return false
	}
	for _, ref := range refs {
		if ref == prior {
			return true
		}
	}
	return false
}

// retirementMarkerOf extracts the typed retirement marker from a
// document's Metadata mapping: key "repository-retirement", value mapping
// {target_class, target_id} scalars (DEL-1 binding; DEL-10 typed and
// detectable). The marker carries no trust or authority content — it names
// a target, nothing more (INV-8-8 lineage).
//
// Returns marked=false when no marker is present. A present-but-malformed
// marker is ET-1 fail closed (F11-DEL-BINDING): an unenforceable marker is
// never treated as unmarked.
func retirementMarkerOf(data []byte, op string) (store.RecordRef, bool, error) {
	object, err := docObject(data)
	if err != nil {
		return store.RecordRef{}, false, err
	}
	metadata := mapValue(object, metadataField)
	if metadata == nil || metadata.Kind != yaml.MappingNode {
		return store.RecordRef{}, false, nil
	}
	marker := mapValue(metadata, retirementMarkerKey)
	if marker == nil {
		return store.RecordRef{}, false, nil
	}
	if marker.Kind == yaml.ScalarNode && marker.Tag == "!!null" {
		return store.RecordRef{}, false, nil
	}
	if marker.Kind != yaml.MappingNode {
		return store.RecordRef{}, false, store.ET1(op, RuleRetireBinding, metadataField,
			"retirement marker must be a mapping with "+targetClassField+" and "+targetIDField)
	}
	class := mapValue(marker, targetClassField)
	id := mapValue(marker, targetIDField)
	if class == nil || class.Kind != yaml.ScalarNode || class.Value == "" {
		return store.RecordRef{}, false, store.ET1(op, RuleRetireBinding, targetClassField,
			"retirement marker missing or malformed "+targetClassField)
	}
	if id == nil || id.Kind != yaml.ScalarNode || id.Value == "" {
		return store.RecordRef{}, false, store.ET1(op, RuleRetireBinding, targetIDField,
			"retirement marker missing or malformed "+targetIDField)
	}
	return store.RecordRef{Class: class.Value, ID: id.Value}, true, nil
}
