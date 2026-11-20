// Query evaluation surfaces: envelope decoding, candidate field resolution
// and value comparison.
//
// The envelope is the runtime model of one realised record document
// (revision / type / object). It is decoded once per execution and reused
// by every later pipeline stage; nothing about it is cached across
// executions — the visibility gate (B-7) and trust consumption (B-6)
// re-evaluate per execution, and field values are read from the decoded
// stored document at use.
//
// Field authority is register-faithful (IA-04 §8/§9/§18): a filter or sort
// field is either the intrinsic record identity (id), the intrinsic class
// (type), the realised computed field (trust), or a register-declared field
// name matched case-insensitively against the stored object mapping. No
// alias mapping is invented: a query field resolves to the register
// canonical name at parse time and to the stored scalar at evaluation time.
package query

import (
	"fmt"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"

	"gopkg.in/yaml.v3"
)

// firstViolation renders the first layer-1 validation violation, if any.
func firstViolation(violations []gen.ValidationViolation) string {
	if len(violations) == 0 {
		return "no violation detail"
	}
	return violations[0].Error()
}

// envelope is the decoded runtime model of one realised record document.
type envelope struct {
	// node is the stored top-level mapping (revision / type / object),
	// preserved as decoded so record-shape materialisation re-emits the
	// stored structure with its original key order.
	node *yaml.Node
	// object is the stored object mapping (the register field surface).
	object *yaml.Node
	// doc is the stored document bytes (the layer-1 validated artefact;
	// the behaviour runtime evaluates these bytes for B-7/B-6 gates).
	doc []byte
	// id is the intrinsic record identity (the object's Id field).
	id string
	// revision is the stored envelope revision (as stored, never inferred).
	revision string
	// classType is the stored envelope class (type).
	classType string
}

// parseEnvelope decodes one realised record document into the runtime
// envelope model. The parse fails closed unless the document carries the
// closed envelope structure: a top-level mapping with revision, type and
// object, and a non-empty object identity.
func parseEnvelope(doc []byte) (*envelope, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(doc, &root); err != nil {
		return nil, fmt.Errorf("record document is not parseable YAML: %w", err)
	}
	m := &root
	if m.Kind == yaml.DocumentNode {
		if len(m.Content) != 1 {
			return nil, fmt.Errorf("record document must carry exactly one root node")
		}
		m = m.Content[0]
	}
	if m.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("record document root must be a mapping")
	}

	env := &envelope{node: m, doc: doc}
	for i := 0; i+1 < len(m.Content); i += 2 {
		key := m.Content[i].Value
		val := m.Content[i+1]
		switch key {
		case "revision":
			if val.Kind != yaml.ScalarNode {
				return nil, fmt.Errorf("record envelope revision must be a scalar")
			}
			env.revision = val.Value
		case "type":
			if val.Kind != yaml.ScalarNode {
				return nil, fmt.Errorf("record envelope type must be a scalar")
			}
			env.classType = val.Value
		case "object":
			if val.Kind != yaml.MappingNode {
				return nil, fmt.Errorf("record envelope object must be a mapping")
			}
			env.object = val
		}
	}
	if env.revision == "" || env.classType == "" || env.object == nil {
		return nil, fmt.Errorf("record document is missing envelope revision, type or object")
	}
	env.id = env.objectField("Id")
	if env.id == "" {
		return nil, fmt.Errorf("record envelope object carries no scalar identity")
	}
	return env, nil
}

// objectLookup resolves a register field against the stored object mapping,
// case-insensitively. The last occurrence wins (duplicate keys are a layer-1
// validation concern, not an evaluation concern). Only a scalar value is
// comparable: a field whose final occurrence is a mapping or sequence carries
// no comparable scalar and reports not-present — nothing is invented on the
// candidate's behalf.
func (e *envelope) objectLookup(key string) (string, bool) {
	if e.object == nil || e.object.Kind != yaml.MappingNode {
		return "", false
	}
	var out string
	found := false
	for i := 0; i+1 < len(e.object.Content); i += 2 {
		if !strings.EqualFold(e.object.Content[i].Value, key) {
			continue
		}
		if e.object.Content[i+1].Kind == yaml.ScalarNode {
			out = e.object.Content[i+1].Value
			found = true
		} else {
			// The last occurrence for this field is not a scalar: the
			// field surface exists but carries no comparable value.
			out, found = "", false
		}
	}
	return out, found
}

// objectField resolves a register field to its stored scalar value ("" when
// absent or non-scalar). Used for posture surfaces (Subject, Trust Level)
// where absence is itself meaningful and never success-shaped.
func (e *envelope) objectField(key string) string {
	v, _ := e.objectLookup(key)
	return v
}

// compareValues orders two stored scalar values. When both operands parse
// as numbers the comparison is numeric; otherwise it is byte-wise string
// comparison. Mixed parse outcomes fall back to string comparison so the
// order remains total and deterministic in every case.
func compareValues(a, b string) int {
	af, aerr := strconv.ParseFloat(a, 64)
	bf, berr := strconv.ParseFloat(b, 64)
	if aerr == nil && berr == nil {
		switch {
		case af < bf:
			return -1
		case af > bf:
			return 1
		default:
			return 0
		}
	}
	return strings.Compare(a, b)
}

// fieldValue resolves one canonical query field (the IA-04 §18 capability
// advertisement resolution produced at parse time) against one candidate
// envelope. The intrinsic surfaces read the envelope identity and class;
// the computed trust surface reads the per-execution trust resolution
// (B-6 consumed at use, never cached); every other canonical name is a
// register-declared field matched case-insensitively against the stored
// object mapping. A candidate with no comparable value reports not-present:
// it fails the filter or sorts after comparable candidates, never invents
// a value.
func (q Query) fieldValue(env *envelope, trustLevels map[string]string, field string) (string, bool) {
	switch field {
	case "id":
		return env.id, true
	case "type":
		return env.classType, true
	case computedTrust:
		v, ok := trustLevels[env.id]
		return v, ok
	default:
		return env.objectLookup(field)
	}
}
