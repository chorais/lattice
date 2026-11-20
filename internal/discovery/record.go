// Discovery record construction (ECOS-F:6:2 S-1): the FD-DISCOVERY-RESULT-
// RECORDS runtime artefact produced from realised records.
//
// The document is marshalled from this package's own ordered structures —
// never the generated Go type — because the record surface is a
// deterministic, key-ordered contract document: the generated type's
// `Request Linkage string` field cannot express a reference mapping, and
// nil sequences must still emit `[]` (RecordReferenceSet null is not
// layer-1 valid). Field order follows the register: Id, Request Linkage,
// Result References, Ranking Strategy, Visibility Context, Materialisation
// Policy, Expiry, Provenance.
//
// No timestamp enters any record: identical discovery executions render
// byte-identical documents across every certified provider (cross-provider
// byte determinism; ECOS-F:6:2 AC-13).
package discovery

import (
	"bytes"

	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// recordRef is one typed reference in the discovery record surface.
type recordRef struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
}

// emptyObject marshals as an empty mapping (`{}`), the layer-1-valid
// carriage for the optional Expiry surface.
type emptyObject struct{}

// denialContext is the Visibility Context of a content-free denial record.
type denialContext struct {
	Denial string `yaml:"denial"`
}

// visibilityContext is the Visibility Context of a result-bearing record:
// the evaluation-at-access discipline is recorded, never an access grant
// (Engines Propose, Governance Decides).
type visibilityContext struct {
	Discipline string `yaml:"discipline"`
	Admissions int    `yaml:"admissions"`
	Denials    int    `yaml:"denials"`
	Authority  string `yaml:"authority"`
}

// scopeBasis records the enumeration basis of the discovery execution.
type scopeBasis struct {
	Classes    []string `yaml:"classes"`
	Enumerated int      `yaml:"enumerated"`
}

// filterTrail records the narrowing filter outcome, content-free: counts
// only, never denied content identities.
type filterTrail struct {
	VisibilityDenied int `yaml:"visibility_denied"`
}

// provenance is the Provenance surface of a result-bearing record
// (INV-5 completeness).
type provenance struct {
	MatchBasis  string      `yaml:"Match Basis"`
	ScopeBasis  scopeBasis  `yaml:"Scope Basis"`
	FilterTrail filterTrail `yaml:"Filter Trail"`
}

// recordObject is the `object` mapping of the discovery record document.
type recordObject struct {
	Id                    string      `yaml:"Id"`
	RequestLinkage        recordRef   `yaml:"Request Linkage"`
	ResultReferences      []recordRef `yaml:"Result References"`
	RankingStrategy       *recordRef  `yaml:"Ranking Strategy"`
	VisibilityContext     interface{} `yaml:"Visibility Context"`
	MaterialisationPolicy string      `yaml:"Materialisation Policy"`
	Expiry                emptyObject `yaml:"Expiry"`
	Provenance            interface{} `yaml:"Provenance"`
}

// recordEnvelope is the WP-04 interchange envelope of the discovery record.
type recordEnvelope struct {
	Revision int           `yaml:"revision"`
	Type     string        `yaml:"type"`
	Object   *recordObject `yaml:"object"`
}

// discoveryRecordClass is the class carrying discovery results.
const discoveryRecordClass = "FD-DISCOVERY-RESULT-RECORDS"

// discoveryRequestLinkageClass names the non-register request surface the
// discovery record links back to. The linkage is an untyped reference
// (Schema ≠ Governance): B-8 requests are runtime surfaces, not register
// classes, and no register class is invented to carry them.
const discoveryRequestLinkageClass = "B-8-DISCOVERY-REQUEST"

// visibilityAuthority is the deterministic authority statement carried in
// every result-bearing record's Visibility Context.
const visibilityAuthority = "B-7 (ADR-0133); evaluated at access; never cached; " +
	"runtime proposes, governance decides"

// buildRecordDocument renders the discovery record document for one
// completed execution. A denial execution produces the content-free denial
// record (ADR-0126 posture): empty results, empty provenance, a denial-only
// visibility context — never partial results, never denied content.
func buildRecordDocument(req Request, scopeClasses []string, enumerated, denied int, results []store.RecordRef, denial bool) ([]byte, error) {
	obj := &recordObject{
		Id:                    req.ID,
		RequestLinkage:        recordRef{TargetClass: discoveryRequestLinkageClass, Identifier: req.ID},
		ResultReferences:      []recordRef{},
		MaterialisationPolicy: req.Materialisation,
		Expiry:                emptyObject{},
	}
	for _, r := range results {
		obj.ResultReferences = append(obj.ResultReferences, recordRef{TargetClass: r.Class, Identifier: r.ID})
	}
	if denial {
		obj.VisibilityContext = denialContext{Denial: "content-free"}
		obj.Provenance = map[string]any{}
	} else {
		obj.VisibilityContext = visibilityContext{
			Discipline: "VIS-EVAL-AT-ACCESS",
			Admissions: len(results),
			Denials:    denied,
			Authority:  visibilityAuthority,
		}
		obj.Provenance = provenance{
			MatchBasis:  "scoped-enumeration",
			ScopeBasis:  scopeBasis{Classes: append([]string{}, scopeClasses...), Enumerated: enumerated},
			FilterTrail: filterTrail{VisibilityDenied: denied},
		}
	}
	return marshalRecord(recordEnvelope{
		Revision: RegisterRevision,
		Type:     discoveryRecordClass,
		Object:   obj,
	})
}

// marshalRecord renders the record envelope as deterministic YAML (two-space
// indent, fixed key order from the struct definitions).
func marshalRecord(e recordEnvelope) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&e); err != nil {
		return nil, err
	}
	enc.Close()
	return buf.Bytes(), nil
}
