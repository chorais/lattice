// Foundation request document parsing (ECOS-F:7:3 S-1).
//
// The foundation request document is an evolution-owned runtime request
// surface:
//
//	request:
//	  id: <non-empty request identity>
//	  foundation:
//	    candidate:
//	      target_class: <register class id>
//	      identifier: <record identity>
//	    trigger: <register-declared closed trigger enum member>
//	    record:
//	      id: <non-empty record identity>
//	      recorded_at: <RFC3339 instant>
//
// The key sets are closed; duplicate keys are structural violations
// (detected node-faithfully: map decoding would silently drop them).
// Malformed input is ET-1 (channel "foundation-request"): the request never
// partially executes and no record is persisted for it.
//
// Authority discipline: the candidate-class gate accepts only the ratified
// FF-EVOLUTION-CANDIDATE class (charter IS-4; ACA-09 D-3); the trigger gate
// is the register-declared Trigger Class enum of
// FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-RECORDS (ADR-0132 D-4 closed
// positive trigger set, INV-8 amendment-locked), derived at construction —
// a trigger outside the ratified set fails closed (E-ENUM-MEMBERSHIP).
package evolution

import (
	"time"

	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// etChannel names the ET-1 structural-violation channel for foundation
// request parsing.
const etChannel = "foundation-request"

// requestKeys is the closed key set of the request body mapping.
var requestKeys = map[string]bool{"id": true, "foundation": true}

// foundationKeys is the closed key set of the foundation mapping.
var foundationKeys = map[string]bool{"candidate": true, "trigger": true, "record": true}

// refKeys is the closed key set of a reference mapping.
var refKeys = map[string]bool{"target_class": true, "identifier": true}

// recordKeys is the closed key set of the record mapping.
var recordKeys = map[string]bool{"id": true, "recorded_at": true}

// FoundationRequest is one parsed foundation request.
type FoundationRequest struct {
	// ID is the request identity; it echoes deterministically into the
	// outcome for auditability.
	ID string
	// Candidate is the persisted FF-EVOLUTION-CANDIDATE the execution
	// consumes (charter IS-4).
	Candidate Subject
	// Trigger is the register-declared closed trigger class of the
	// re-evaluation event (ADR-0132 D-4; INV-8 amendment-locked).
	Trigger string
	// RecordID is the identity of the persisted
	// FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-RECORDS trigger-event record
	// (re-execution collides fail-closed).
	RecordID string
	// RecordedAt is the caller-supplied instant of the trigger event (never
	// wall-clock; determinism posture).
	RecordedAt string
}

// Subject is one record reference carried in a foundation request: a
// register class plus record identity.
type Subject struct {
	// Class is the referenced record class (register-ratified,
	// gate-checked).
	Class string
	// ID is the referenced record identity.
	ID string
}

// parse parses and validates one foundation request document. Every gate is
// register-derived at construction; a request outside the ratified sets
// fails closed.
func (e *FoundationExecutor) parse(payload []byte) (FoundationRequest, error) {
	body, err := requestRoot(payload, etChannel, "foundation request")
	if err != nil {
		return FoundationRequest{}, err
	}

	req := FoundationRequest{}
	seen := map[string]bool{}
	var candidateNode, recordNode *yaml.Node
	var triggerNode *yaml.Node
	for i := 0; i+1 < len(body.Content); i += 2 {
		key, value := body.Content[i], body.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return FoundationRequest{}, store.ET1(etChannel, "E-ENVELOPE", "request",
				"foundation request keys must be non-empty scalars")
		}
		if seen[key.Value] {
			return FoundationRequest{}, store.ET1(etChannel, "E-DUPLICATE-KEY", key.Value,
				"foundation request key "+key.Value+" appears more than once")
		}
		seen[key.Value] = true
		if !requestKeys[key.Value] {
			return FoundationRequest{}, store.ET1(etChannel, "E-UNKNOWN-FIELD", key.Value,
				"foundation request key "+key.Value+" is outside the closed request key set id/foundation")
		}
		switch key.Value {
		case "id":
			if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
				return FoundationRequest{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "id",
					"foundation request id must be a non-empty scalar")
			}
			if store.ContainsUnsafeComponent(value.Value) {
				return FoundationRequest{}, store.ET1(etChannel, "E-MALFORMED-VALUE", "id",
					"foundation request id contains an unsafe component: "+value.Value)
			}
			req.ID = value.Value
		case "foundation":
			if value.Kind != yaml.MappingNode {
				return FoundationRequest{}, store.ET1(etChannel, "E-ENVELOPE", "foundation",
					"foundation request body must be a mapping")
			}
			// The foundation mapping is scanned in a nested pass below.
			seenFoundation := map[string]bool{}
			for j := 0; j+1 < len(value.Content); j += 2 {
				fkey, fvalue := value.Content[j], value.Content[j+1]
				if fkey.Kind != yaml.ScalarNode || fkey.Value == "" {
					return FoundationRequest{}, store.ET1(etChannel, "E-ENVELOPE", "foundation",
						"foundation keys must be non-empty scalars")
				}
				if seenFoundation[fkey.Value] {
					return FoundationRequest{}, store.ET1(etChannel, "E-DUPLICATE-KEY", fkey.Value,
						"foundation key "+fkey.Value+" appears more than once")
				}
				seenFoundation[fkey.Value] = true
				if !foundationKeys[fkey.Value] {
					return FoundationRequest{}, store.ET1(etChannel, "E-UNKNOWN-FIELD", fkey.Value,
						"foundation key "+fkey.Value+" is outside the closed foundation key set candidate/trigger/record")
				}
				switch fkey.Value {
				case "candidate":
					if fvalue.Kind != yaml.MappingNode {
						return FoundationRequest{}, store.ET1(etChannel, "E-ENVELOPE", "candidate",
							"foundation candidate must be a mapping")
					}
					candidateNode = fvalue
				case "trigger":
					triggerNode = fvalue
				case "record":
					if fvalue.Kind != yaml.MappingNode {
						return FoundationRequest{}, store.ET1(etChannel, "E-ENVELOPE", "record",
							"foundation record must be a mapping")
					}
					recordNode = fvalue
				}
			}
		}
	}

	if req.ID == "" {
		return FoundationRequest{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "id",
			"foundation request id absent")
	}
	if candidateNode == nil {
		return FoundationRequest{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "candidate",
			"foundation candidate absent")
	}
	if triggerNode == nil {
		return FoundationRequest{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "trigger",
			"foundation trigger absent")
	}
	if recordNode == nil {
		return FoundationRequest{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "record",
			"foundation record absent")
	}

	candidate, err := refMapping(candidateNode, etChannel, "candidate")
	if err != nil {
		return FoundationRequest{}, err
	}
	// Candidate-class gate: the charter IS-4 ratified candidate class only.
	if candidate.Class != candidateClass {
		return FoundationRequest{}, store.ET1(etChannel, "E-REF-TYPING", "target_class",
			"candidate class "+candidate.Class+" is outside the ratified candidate class "+
				candidateClass+" (charter IS-4; ACA-09 D-3)")
	}
	req.Candidate = candidate

	if triggerNode.Kind != yaml.ScalarNode || triggerNode.Tag == "!!null" || triggerNode.Value == "" {
		return FoundationRequest{}, store.ET1(etChannel, "E-MISSING-REQUIRED", "trigger",
			"foundation trigger must be a non-empty scalar")
	}
	if !member(e.triggerClasses, triggerNode.Value) {
		return FoundationRequest{}, store.ET1(etChannel, "E-ENUM-MEMBERSHIP", "trigger",
			"trigger "+triggerNode.Value+" is outside the register-declared closed trigger set of "+
				fdClass+" (ADR-0132 D-4; INV-8)")
	}
	req.Trigger = triggerNode.Value

	recordID, recordedAt, err := recordMapping(recordNode, etChannel, "record")
	if err != nil {
		return FoundationRequest{}, err
	}
	req.RecordID = recordID
	req.RecordedAt = recordedAt
	return req, nil
}

// requestRoot decodes the payload and enforces the closed single-key root
// envelope `request`, node-faithfully (duplicate root keys are structural
// violations).
func requestRoot(payload []byte, channel, what string) (*yaml.Node, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(payload, &root); err != nil {
		return nil, store.ET1(channel, "E-MALFORMED-VALUE", "",
			what+" is not parseable YAML: "+err.Error())
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return nil, store.ET1(channel, "E-ENVELOPE", "", what+" is empty")
	}
	doc := root.Content[0]
	if doc.Kind != yaml.MappingNode {
		return nil, store.ET1(channel, "E-ENVELOPE", "", what+" root must be a mapping")
	}
	seenRoot := map[string]bool{}
	var body *yaml.Node
	for i := 0; i+1 < len(doc.Content); i += 2 {
		key, value := doc.Content[i], doc.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return nil, store.ET1(channel, "E-ENVELOPE", "", what+" keys must be non-empty scalars")
		}
		if seenRoot[key.Value] {
			return nil, store.ET1(channel, "E-DUPLICATE-KEY", key.Value,
				what+" key "+key.Value+" appears more than once")
		}
		seenRoot[key.Value] = true
		if key.Value != "request" {
			return nil, store.ET1(channel, "E-ENVELOPE", key.Value,
				what+" root must carry exactly the closed key `request`; found "+key.Value)
		}
		body = value
	}
	if body == nil {
		return nil, store.ET1(channel, "E-MISSING-REQUIRED", "request", what+" body absent")
	}
	if body.Kind != yaml.MappingNode {
		return nil, store.ET1(channel, "E-ENVELOPE", "request", what+" body must be a mapping")
	}
	return body, nil
}

// refMapping parses one closed {target_class, identifier} reference mapping.
func refMapping(node *yaml.Node, channel, what string) (Subject, error) {
	var s Subject
	seen := map[string]bool{}
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return Subject{}, store.ET1(channel, "E-ENVELOPE", what,
				what+" keys must be non-empty scalars")
		}
		if seen[key.Value] {
			return Subject{}, store.ET1(channel, "E-DUPLICATE-KEY", key.Value,
				what+" key "+key.Value+" appears more than once")
		}
		seen[key.Value] = true
		if !refKeys[key.Value] {
			return Subject{}, store.ET1(channel, "E-UNKNOWN-FIELD", key.Value,
				what+" key "+key.Value+" is outside the closed reference key set target_class/identifier")
		}
		if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
			return Subject{}, store.ET1(channel, "E-MISSING-REQUIRED", key.Value,
				what+" "+key.Value+" must be a non-empty scalar")
		}
		switch key.Value {
		case "target_class":
			s.Class = value.Value
		case "identifier":
			if store.ContainsUnsafeComponent(value.Value) {
				return Subject{}, store.ET1(channel, "E-MALFORMED-VALUE", "identifier",
					what+" identifier contains an unsafe component: "+value.Value)
			}
			s.ID = value.Value
		}
	}
	if s.Class == "" {
		return Subject{}, store.ET1(channel, "E-MISSING-REQUIRED", "target_class",
			what+" target_class absent")
	}
	if s.ID == "" {
		return Subject{}, store.ET1(channel, "E-MISSING-REQUIRED", "identifier",
			what+" identifier absent")
	}
	return s, nil
}

// recordMapping parses the closed record mapping of a foundation request:
// the record identity and one RFC3339 instant under the given instant key
// (recorded_at). No wall-clock instant ever enters a foundation record
// (determinism posture).
func recordMapping(node *yaml.Node, channel, what string) (id, instant string, err error) {
	seen := map[string]bool{}
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return "", "", store.ET1(channel, "E-ENVELOPE", what,
				what+" keys must be non-empty scalars")
		}
		if seen[key.Value] {
			return "", "", store.ET1(channel, "E-DUPLICATE-KEY", key.Value,
				what+" key "+key.Value+" appears more than once")
		}
		seen[key.Value] = true
		if !recordKeys[key.Value] {
			return "", "", store.ET1(channel, "E-UNKNOWN-FIELD", key.Value,
				what+" key "+key.Value+" is outside the closed record key set id/recorded_at")
		}
		if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
			return "", "", store.ET1(channel, "E-MISSING-REQUIRED", key.Value,
				what+" "+key.Value+" must be a non-empty scalar")
		}
		switch key.Value {
		case "id":
			if store.ContainsUnsafeComponent(value.Value) {
				return "", "", store.ET1(channel, "E-MALFORMED-VALUE", "id",
					what+" id contains an unsafe component: "+value.Value)
			}
			id = value.Value
		case "recorded_at":
			if _, err := time.Parse(time.RFC3339, value.Value); err != nil {
				return "", "", store.ET1(channel, "E-MALFORMED-VALUE", "recorded_at",
					what+" recorded_at is not a valid RFC3339 instant: "+value.Value)
			}
			instant = value.Value
		}
	}
	if id == "" {
		return "", "", store.ET1(channel, "E-MISSING-REQUIRED", "id", what+" id absent")
	}
	if instant == "" {
		return "", "", store.ET1(channel, "E-MISSING-REQUIRED", "recorded_at", what+" recorded_at absent")
	}
	return id, instant, nil
}
