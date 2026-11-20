// Package discovery implements B-8 Discovery as executable runtime
// behaviour (ECOS-F:6:2, scope S-1..S-7) over the invocation and
// enumeration foundations delivered by ECOS-F:6:1.
//
// Authority discipline (binding throughout):
//
//	schema definitions, generated contracts, validator generation and
//	register content are consumed, never modified;
//	layer-1 admission policy is never altered, weakened or substituted;
//	discovery consumes B-7 visibility evaluation at access — it never
//	reimplements, bypasses or caches visibility outcomes (ADR-0133 D-3);
//	the executor issues proposals and observations only. Governance
//	outcomes are never granted (Schema ≠ Governance; Engines Propose,
//	Governance Decides);
//	canonical ordering is singular: every ordering decision flows
//	through the store enumeration comparator (store.LessRecordRef /
//	store.SortRecordRefs, ECOS-F:6:1 F-2). No provider-specific
//	ordering semantics exist;
//	a denied or refused request produces a content-free denial record
//	(ADR-0126 posture): never partial results, never denied content.
//
// The discovery request document is a B-8-owned runtime request surface,
// deliberately not an IA-04 query document. IA-04 document semantics
// (FROM / USING / WHERE) belong to B-9 Query (ECOS-F:6:3; ECOS-F:6:0 D-1
// B8-1) and are excluded here (ECOS-F:6:2 E-1/E-2): an IA-04-shaped
// request fails closed as an unknown-key structural violation.
package discovery

import (
	"fmt"

	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// requestMaterialisationDefault is the materialisation policy applied when
// the request omits the field.
const requestMaterialisationDefault = "Transient"

// requestDocumentKeys is the closed key set of the discovery request
// document. Any other key — including IA-04 clause keys — is a structural
// violation (ET-1, fail closed).
var requestDocumentKeys = map[string]bool{
	"request":         true,
	"scope":           true,
	"materialisation": true,
}

// requestScopeKeys is the closed key set of the request scope mapping.
var requestScopeKeys = map[string]bool{
	"classes": true,
}

// Request is one parsed discovery request.
type Request struct {
	// ID is the request identity. It becomes the discovery record identity
	// verbatim (deterministic re-execution posture: re-executing the same
	// request identity collides fail-closed at persistence, never
	// overwrites).
	ID string
	// Classes are the requested scope classes in the order submitted.
	Classes []string
	// Materialisation is the requested materialisation policy.
	Materialisation string
}

// parseRequest parses and validates a discovery request document:
//
//	request: <non-empty scalar identity>
//	scope:
//	  classes:
//	    - <register class id>
//	materialisation: <optional enum scalar, default Transient>
//
// The key sets are closed; duplicate keys are structural violations
// (detected node-faithfully: map decoding would silently drop them).
// Malformed input is ET-1: the request never partially executes and no
// record is persisted for it (the record identity is not derivable).
func parseRequest(payload []byte, materialisationEnum map[string]bool) (Request, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(payload, &root); err != nil {
		return Request{}, store.ET1("discovery-request", "E-MALFORMED-VALUE", "",
			"request is not parseable YAML: "+err.Error())
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return Request{}, store.ET1("discovery-request", "E-ENVELOPE", "", "request is empty")
	}
	doc := root.Content[0]
	if doc.Kind != yaml.MappingNode {
		return Request{}, store.ET1("discovery-request", "E-ENVELOPE", "",
			"request root must be a mapping")
	}

	req := Request{Materialisation: requestMaterialisationDefault}
	seen := map[string]bool{}
	for i := 0; i+1 < len(doc.Content); i += 2 {
		key, value := doc.Content[i], doc.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return Request{}, store.ET1("discovery-request", "E-ENVELOPE", "",
				"request keys must be non-empty scalars")
		}
		if seen[key.Value] {
			return Request{}, store.ET1("discovery-request", "E-DUPLICATE-KEY", key.Value,
				"request key "+key.Value+" appears more than once")
		}
		seen[key.Value] = true
		if !requestDocumentKeys[key.Value] {
			return Request{}, store.ET1("discovery-request", "E-UNKNOWN-FIELD", key.Value,
				"request key "+key.Value+" is outside the closed B-8 request key set "+
					"(IA-04 query documents belong to B-9, ECOS-F:6:3)")
		}
		switch key.Value {
		case "request":
			if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
				return Request{}, store.ET1("discovery-request", "E-MISSING-REQUIRED", "request",
					"request identity must be a non-empty scalar")
			}
			if store.ContainsUnsafeComponent(value.Value) {
				return Request{}, store.ET1("discovery-request", "E-MALFORMED-VALUE", "request",
					"request identity contains an unsafe component: "+value.Value)
			}
			req.ID = value.Value
		case "scope":
			classes, err := parseScope(value)
			if err != nil {
				return Request{}, err
			}
			req.Classes = classes
		case "materialisation":
			if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
				return Request{}, store.ET1("discovery-request", "E-MALFORMED-VALUE", "materialisation",
					"materialisation must be a non-empty scalar")
			}
			if !materialisationEnum[value.Value] {
				return Request{}, store.ET1("discovery-request", "E-ENUM-MEMBERSHIP", "materialisation",
					fmt.Sprintf("materialisation %q is outside the ratified enum", value.Value))
			}
			req.Materialisation = value.Value
		}
	}

	if req.ID == "" {
		return Request{}, store.ET1("discovery-request", "E-MISSING-REQUIRED", "request",
			"request identity absent")
	}
	if len(req.Classes) == 0 {
		return Request{}, store.ET1("discovery-request", "E-MISSING-REQUIRED", "scope",
			"request scope absent or empty")
	}
	return req, nil
}

// parseScope validates the scope mapping: closed key set, a non-empty
// sequence of distinct non-empty class identities.
func parseScope(value *yaml.Node) ([]string, error) {
	if value.Kind != yaml.MappingNode {
		return nil, store.ET1("discovery-request", "E-ENVELOPE", "scope",
			"request scope must be a mapping")
	}
	var classes []string
	seenScope := map[string]bool{}
	for i := 0; i+1 < len(value.Content); i += 2 {
		key, classSeq := value.Content[i], value.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return nil, store.ET1("discovery-request", "E-ENVELOPE", "scope",
				"scope keys must be non-empty scalars")
		}
		if seenScope[key.Value] {
			return nil, store.ET1("discovery-request", "E-DUPLICATE-KEY", key.Value,
				"scope key "+key.Value+" appears more than once")
		}
		seenScope[key.Value] = true
		if !requestScopeKeys[key.Value] {
			return nil, store.ET1("discovery-request", "E-UNKNOWN-FIELD", key.Value,
				"scope key "+key.Value+" is outside the closed scope key set")
		}
		if classSeq.Kind != yaml.SequenceNode {
			return nil, store.ET1("discovery-request", "E-MALFORMED-VALUE", "scope.classes",
				"scope classes must be a sequence")
		}
		seenClass := map[string]bool{}
		for _, c := range classSeq.Content {
			if c.Kind != yaml.ScalarNode || c.Tag == "!!null" || c.Value == "" {
				return nil, store.ET1("discovery-request", "E-MALFORMED-VALUE", "scope.classes",
					"scope class entries must be non-empty scalars")
			}
			if seenClass[c.Value] {
				return nil, store.ET1("discovery-request", "E-DUPLICATE-KEY", "scope.classes",
					"scope class "+c.Value+" appears more than once")
			}
			seenClass[c.Value] = true
			classes = append(classes, c.Value)
		}
	}
	return classes, nil
}
