// Assessment request document parsing (ECOS-F:7:1 S-2).
//
// The assessment request document is a B-11-owned runtime request surface:
//
//	request:
//	  id: <non-empty request identity>
//	  assessment: <closed enum: evolution | maturity | dissonance>
//	  subject:
//	    target_class: <register class id>
//	    identifier: <record identity>
//
// The key sets are closed; duplicate keys are structural violations
// (detected node-faithfully: map decoding would silently drop them).
// Malformed input is ET-1 (channel "assessment-request"): the request
// never partially executes and no record is persisted for it — assessment
// persists nothing under any input (ECOS-F:7:1 E-1/E-2/E-7).
//
// Authority discipline: the per-kind subject-class gate is register-derived
// (the Subject typed targets of the owning evidence/state class, resolved
// at construction). The gate is never hardcoded and never widened
// runtime-side: a subject class outside the ratified set fails closed
// (E-REF-TYPING).
package assessment

import (
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// etChannel names the ET-1 structural-violation channel for assessment
// request parsing.
const etChannel = "assessment-request"

// requestKeys is the closed key set of the request mapping.
var requestKeys = map[string]bool{
	"id":         true,
	"assessment": true,
	"subject":    true,
}

// subjectKeys is the closed key set of the subject mapping.
var subjectKeys = map[string]bool{
	"target_class": true,
	"identifier":   true,
}

// Request is one parsed assessment request.
type Request struct {
	// ID is the request identity. Assessment persists no record under it
	// (read-only execution posture); it echoes deterministically into the
	// outcome for auditability.
	ID string
	// Assessment is the requested B-11 assessment surface (closed enum).
	Assessment string
	// Subject is the assessment target identity.
	Subject Subject
}

// Subject is the assessment target: a register class plus record identity.
type Subject struct {
	// Class is the target record class (register-ratified, gate-checked).
	Class string
	// ID is the target record identity.
	ID string
}

// parse parses and validates one assessment request document. The subject
// gate consults the register-derived per-kind subject class set; a class
// outside the ratified set fails closed.
func (e *Executor) parse(payload []byte) (Request, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(payload, &root); err != nil {
		return Request{}, store.ET1(etChannel, "E-MALFORMED-VALUE", "",
			"assessment request is not parseable YAML: "+err.Error())
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return Request{}, store.ET1(etChannel, "E-ENVELOPE", "", "assessment request is empty")
	}
	doc := root.Content[0]
	if doc.Kind != yaml.MappingNode {
		return Request{}, store.ET1(etChannel, "E-ENVELOPE", "", "assessment request root must be a mapping")
	}

	// Root envelope: exactly the closed key `request`, node-faithfully
	// (duplicate root keys are structural violations).
	seenRoot := map[string]bool{}
	var body *yaml.Node
	for i := 0; i+1 < len(doc.Content); i += 2 {
		key, value := doc.Content[i], doc.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return Request{}, store.ET1(etChannel, "E-ENVELOPE", "", "assessment request keys must be non-empty scalars")
		}
		if seenRoot[key.Value] {
			return Request{}, store.ET1(etChannel, "E-DUPLICATE-KEY", key.Value,
				"assessment request key "+key.Value+" appears more than once")
		}
		seenRoot[key.Value] = true
		if key.Value != "request" {
			return Request{}, store.ET1(etChannel, "E-ENVELOPE", key.Value,
				"assessment request root must carry exactly the closed key `request`; found "+key.Value)
		}
		body = value
	}
	if body == nil {
		return Request{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "request",
			"assessment request body absent")
	}
	if body.Kind != yaml.MappingNode {
		return Request{}, store.ET1(etChannel, "E-ENVELOPE", "request",
			"assessment request body must be a mapping")
	}

	// Closed request keys: id, assessment, subject (node-faithful scan;
	// the subject gate runs after the assessment enum is resolved).
	req := Request{}
	seen := map[string]bool{}
	var subjectNode *yaml.Node
	for i := 0; i+1 < len(body.Content); i += 2 {
		key, value := body.Content[i], body.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return Request{}, store.ET1(etChannel, "E-ENVELOPE", "request",
				"assessment request keys must be non-empty scalars")
		}
		if seen[key.Value] {
			return Request{}, store.ET1(etChannel, "E-DUPLICATE-KEY", key.Value,
				"assessment request key "+key.Value+" appears more than once")
		}
		seen[key.Value] = true
		if !requestKeys[key.Value] {
			return Request{}, store.ET1(etChannel, "E-UNKNOWN-FIELD", key.Value,
				"assessment request key "+key.Value+" is outside the closed B-11 request key set "+
					"id/assessment/subject (ECOS-F:7:1 S-2)")
		}
		switch key.Value {
		case "id":
			if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
				return Request{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "id",
					"assessment request id must be a non-empty scalar")
			}
			if store.ContainsUnsafeComponent(value.Value) {
				return Request{}, store.ET1(etChannel, "E-MALFORMED-VALUE", "id",
					"assessment request id contains an unsafe component: "+value.Value)
			}
			req.ID = value.Value
		case "assessment":
			if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
				return Request{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "assessment",
					"assessment must be a non-empty scalar")
			}
			if !assessmentKinds[value.Value] {
				return Request{}, store.ET1(etChannel, "E-ENUM-MEMBERSHIP", "assessment",
					"assessment "+value.Value+" is outside the closed B-11 assessment enum "+
						"evolution/maturity/dissonance (IA-07 §5; IA-08 §4, §5)")
			}
			req.Assessment = value.Value
		case "subject":
			if value.Kind != yaml.MappingNode {
				return Request{}, store.ET1(etChannel, "E-ENVELOPE", "subject",
					"assessment subject must be a mapping")
			}
			subjectNode = value
		}
	}

	if req.ID == "" {
		return Request{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "id",
			"assessment request id absent")
	}
	if req.Assessment == "" {
		return Request{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "assessment",
			"assessment surface absent")
	}
	if subjectNode == nil {
		return Request{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "subject",
			"assessment subject absent")
	}
	subject, err := parseSubject(subjectNode, req.Assessment, e.subjectClasses[req.Assessment])
	if err != nil {
		return Request{}, err
	}
	req.Subject = subject
	return req, nil
}

// parseSubject validates the subject mapping against the register-derived
// per-kind subject class set. The gate is never hardcoded: the set is
// resolved from the owning class's Subject typed targets at construction
// (NewExecutor), so a register amendment re-derives the gate.
func parseSubject(node *yaml.Node, assessment string, allowed map[string]bool) (Subject, error) {
	var s Subject
	seen := map[string]bool{}
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return Subject{}, store.ET1(etChannel, "E-ENVELOPE", "subject",
				"subject keys must be non-empty scalars")
		}
		if seen[key.Value] {
			return Subject{}, store.ET1(etChannel, "E-DUPLICATE-KEY", key.Value,
				"subject key "+key.Value+" appears more than once")
		}
		seen[key.Value] = true
		if !subjectKeys[key.Value] {
			return Subject{}, store.ET1(etChannel, "E-UNKNOWN-FIELD", key.Value,
				"subject key "+key.Value+" is outside the closed subject key set target_class/identifier")
		}
		if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
			return Subject{}, store.ET1(etChannel, "E-MISSING-REQUIRED", key.Value,
				"subject "+key.Value+" must be a non-empty scalar")
		}
		switch key.Value {
		case "target_class":
			s.Class = value.Value
		case "identifier":
			if store.ContainsUnsafeComponent(value.Value) {
				return Subject{}, store.ET1(etChannel, "E-MALFORMED-VALUE", "identifier",
					"subject identifier contains an unsafe component: "+value.Value)
			}
			s.ID = value.Value
		}
	}
	if s.Class == "" {
		return Subject{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "target_class",
			"subject target_class absent")
	}
	if s.ID == "" {
		return Subject{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "identifier",
			"subject identifier absent")
	}
	if !allowed[s.Class] {
		return Subject{}, store.ET1(etChannel, "E-REF-TYPING", "target_class",
			"subject class "+s.Class+" is outside the register-derived subject set of the "+
				assessment+" assessment (the Subject typed targets of the owning evidence/state class; "+
				"IA-07 §5.3; IA-08 §2.2, §2.3)")
	}
	return s, nil
}
