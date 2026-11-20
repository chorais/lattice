package store

import (
	"strconv"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"gopkg.in/yaml.v3"
)

// Envelope is the WP-04 canonical interchange envelope extracted from a
// contract document:
//
//	revision: <Canonical Contract Register revision in force>
//	type:     <contract class identifier>
//	object:   <the record>
type Envelope struct {
	Revision int
	Type     string
	ObjectID string
}

// ParseEnvelope extracts the envelope and the record identity (the object's
// scalar Id field, IR-1) from a contract document. Malformed envelope
// structure is ET-1: the document is structurally non-conformant and the
// caller must fail closed.
//
// This is a shape extraction only. Conformance is decided exclusively by the
// generated validator (internal/contract/gen); ParseEnvelope never validates
// field content.
func ParseEnvelope(data []byte) (Envelope, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return Envelope{}, ET1("envelope", "E-MALFORMED-VALUE", "", "document is not parseable YAML: "+err.Error())
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return Envelope{}, ET1("envelope", "E-ENVELOPE", "", "document is empty")
	}
	doc := root.Content[0]
	if doc.Kind != yaml.MappingNode {
		return Envelope{}, ET1("envelope", "E-ENVELOPE", "", "document root must be a mapping")
	}
	env := Envelope{}
	var objectNode *yaml.Node
	for i := 0; i+1 < len(doc.Content); i += 2 {
		key, value := doc.Content[i], doc.Content[i+1]
		switch key.Value {
		case "revision":
			if value.Kind != yaml.ScalarNode {
				return Envelope{}, ET1("envelope", "E-VERSION", "revision", "revision must be a scalar")
			}
			rev, err := strconv.Atoi(value.Value)
			if err != nil {
				return Envelope{}, ET1("envelope", "E-VERSION", "revision", "revision is not an integer: "+value.Value)
			}
			env.Revision = rev
		case "type":
			if value.Kind != yaml.ScalarNode {
				return Envelope{}, ET1("envelope", "E-ENVELOPE", "type", "type must be a scalar")
			}
			env.Type = value.Value
		case "object":
			if value.Kind != yaml.MappingNode {
				return Envelope{}, ET1("envelope", "E-ENVELOPE", "object", "object must be a mapping")
			}
			objectNode = value
		}
	}
	if env.Type == "" {
		return Envelope{}, ET1("envelope", "E-ENVELOPE", "type", "envelope missing type")
	}
	if objectNode != nil {
		id, err := objectIdentity(objectNode, env.Type)
		if err != nil {
			return Envelope{}, err
		}
		env.ObjectID = id
	}
	if env.ObjectID == "" {
		return Envelope{}, ET1("envelope", "E-MISSING-REQUIRED", "Id", "record identity absent (IR-1)")
	}
	return env, nil
}

// objectIdentity extracts the record identity from a record object (IR-1:
// every contracted object carries exactly one canonical identifier of the
// grade its owning ADR ratifies). The certified FA-ASSERTION-era "Id"
// convention is preserved first; a class whose owning ADR ratifies a
// different canonical identity field (e.g. Aggregate Identity, ADR-0139 D-3)
// resolves through the generated contract register (RecordIdentityField).
// No identity field is invented: an unregistered class or an ambiguous
// Identifier surface falls back to the IR-1 absence error.
func objectIdentity(object *yaml.Node, classID string) (string, error) {
	for i := 0; i+1 < len(object.Content); i += 2 {
		key, value := object.Content[i], object.Content[i+1]
		if key.Value != "Id" {
			continue
		}
		if value.Kind != yaml.ScalarNode {
			return "", ET1("envelope", "E-MALFORMED-VALUE", "Id", "record identity must be a scalar")
		}
		return value.Value, nil
	}
	if identityField := gen.RecordIdentityField(classID); identityField != "" && identityField != "Id" {
		for i := 0; i+1 < len(object.Content); i += 2 {
			key, value := object.Content[i], object.Content[i+1]
			if key.Value != identityField {
				continue
			}
			if value.Kind != yaml.ScalarNode {
				return "", ET1("envelope", "E-MALFORMED-VALUE", identityField, "record identity must be a scalar")
			}
			return value.Value, nil
		}
	}
	return "", nil
}
