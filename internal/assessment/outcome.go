// Assessment execution outcome (ECOS-F:7:1 S-3, S-8): the deterministic
// response payload emitted by one B-11 execution. The outcome is a response,
// not a persisted record — assessment persists nothing (read-only execution
// posture; re-execution is byte-identical and the store population is
// unchanged).
//
// No timestamp enters the outcome: identical executions over identical
// estates render byte-identical payloads across every certified provider
// (cross-provider byte determinism). The outcome carries the governance
// context of the execution — the visibility discipline (B-7 consumed at
// access, never cached), the trust discipline (B-6 consumed at use,
// fail-closed to None) and the Assessment Never Grants posture — so every
// assessment response is its own evidence artefact for CP4-C1..C4 reuse.
package assessment

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"

	"gopkg.in/yaml.v3"
)

// provenance discipline strings: the outcome names the governing doctrines
// in every payload, so the response carries its own governance provenance.
const (
	assessmentDiscipline = "ASMT-EVAL-AT-USE"
	authorityDiscipline  = "Engines Propose, Governance Decides; Assessment Never Grants " +
		"(ECOS-F:7 charter D-2/D-7; IA-07 §8.3; IA-08 §7.4)"
	visibilityDiscipline = "VIS-EVAL-AT-ACCESS (ADR-0133 D-3)"
	trustDiscipline      = "TR-EVAL-AT-USE (ADR-0134 D-4)"
)

// denial reasons: deterministic, content-free denial statements (ADR-0126
// posture — never partial results, never denied content).
const (
	denialSubjectNotRealised = "subject-not-realised"
	denialVisibilityDenied   = "visibility-denied"
)

var denialReasonText = map[string]string{
	denialSubjectNotRealised: "the requested subject is not a realised record; assessment denies content-free (ADR-0126 posture)",
	denialVisibilityDenied:   "visibility evaluation refused the subject at access; assessment denies content-free (ADR-0133 D-9)",
}

// Proposal is one governance-bound assessment proposal: data awaiting
// governance, never a determination. Inputs and basis carry the full
// provenance of the assessment (ECOS-F:7:0 D-3/D-7).
type Proposal struct {
	// Type is the chartered proposal identifier.
	Type string `yaml:"type"`
	// Subject is the assessment subject label (class/identifier).
	Subject string `yaml:"subject"`
	// Governance is always true: every assessment proposal is a governance
	// input, never a governance outcome.
	Governance bool `yaml:"governance"`
	// Inputs are the assessment input record references in store canonical
	// order.
	Inputs []string `yaml:"inputs"`
	// Basis carries the verbatim observable basis per input record.
	Basis []proposalBasis `yaml:"basis"`
	// Detail is the deterministic reasoning-path statement (IA citations
	// and the Assessment Never Grants posture).
	Detail string `yaml:"detail"`
}

// UnmarshalYAML decodes the emitted basis form: the fields surface renders
// as a mapping (register field name → stored value), decoded in document
// order into the ordered field list.
func (b *proposalBasis) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("assessment: proposal basis must be a mapping")
	}
	for i := 0; i+1 < len(value.Content); i += 2 {
		switch value.Content[i].Value {
		case "ref":
			b.Ref = value.Content[i+1].Value
		case "fields":
			fm := value.Content[i+1]
			if fm.Kind != yaml.MappingNode {
				return fmt.Errorf("assessment: proposal basis fields must be a mapping")
			}
			for j := 0; j+1 < len(fm.Content); j += 2 {
				b.Fields = append(b.Fields, proposalField{Name: fm.Content[j].Value, Node: fm.Content[j+1]})
			}
		}
	}
	return nil
}

// proposalBasis is the verbatim observable basis of one input record.
type proposalBasis struct {
	// Ref is the input record reference.
	Ref string `yaml:"ref"`
	// Fields are the register-declared basis fields in basis field order,
	// carried verbatim from the stored object.
	Fields []proposalField `yaml:"fields"`
}

// proposalField is one verbatim basis field: the register-declared name and
// the stored value node (structured values carry their stored nodes).
type proposalField struct {
	Name string     `yaml:"name"`
	Node *yaml.Node `yaml:"value"`
}

// Signal is the per-class enumeration tally of one execution: records
// enumerated before subject matching, and records matched to the subject.
// Tallies are counts, never content.
type Signal struct {
	Class      string `yaml:"class"`
	Enumerated int    `yaml:"enumerated"`
	Matched    int    `yaml:"matched"`
}

// Outcome is the complete, deterministic record of one assessment
// execution.
type Outcome struct {
	// Kind is the behavioural kind ("assessment").
	Kind string `yaml:"kind"`
	// Request echoes the served request identity (auditability; assessment
	// persists no record under it).
	Request  Request           `yaml:"request"`
	Proven   provenance        `yaml:"provenance"`
	Subject  subjectContext    `yaml:"subject"`
	Trust    trustContext      `yaml:"trust"`
	Visible  visibilityContext `yaml:"visibility"`
	Signals  []Signal          `yaml:"signals"`
	Semantic semanticContext
	// GovernanceProposals tallies the governance proposals emitted by the
	// B-7 visibility and B-6 trust evaluations this execution consumed
	// (Engines Propose, Governance Decides). Assessment proposals are
	// counted separately in the proposals sequence.
	GovernanceProposals int `yaml:"governance_proposals"`
	// Proposals is the assessment proposal sequence; never null (an
	// assessment with no signals renders an empty sequence, never null).
	Proposals []Proposal `yaml:"proposals"`
	// AssessmentDigest is the SHA-256 over the `type|subject|detail`
	// proposal lines in order: the deterministic digest of what the runtime
	// proposed.
	AssessmentDigest string `yaml:"assessment_digest"`
	// Denial and DenialReason record the content-free denial posture for
	// denied executions (omitted otherwise).
	Denial       bool   `yaml:"denial,omitempty"`
	DenialReason string `yaml:"denial_reason,omitempty"`
}

// provenance is the governance provenance block of the outcome.
type provenance struct {
	Discipline string `yaml:"discipline"`
	Authority  string `yaml:"authority"`
	Trust      string `yaml:"trust"`
	Visibility string `yaml:"visibility"`
	Revision   int    `yaml:"register_revision"`
}

// subjectContext is the subject context of the outcome. Realised reports
// whether the subject record was retrieved (denials for unrealised
// subjects report false; the echo is request-supplied identity, never
// record content).
type subjectContext struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
	Realised    bool   `yaml:"realised"`
}

// trustContext is the content-free trust evidence of one execution (B-6
// consumed at use, never cached; resolution fail-closed to None).
type trustContext struct {
	Discipline  string `yaml:"discipline"`
	Consumed    bool   `yaml:"consumed"`
	Matched     int    `yaml:"matched"`
	Evaluations int    `yaml:"evaluations"`
	Resolved    string `yaml:"resolved"`
	Ambiguous   bool   `yaml:"ambiguous"`
}

// visibilityContext is the content-free visibility evidence of one
// execution (B-7 consumed at access where a ratified surface exists,
// never cached).
type visibilityContext struct {
	Discipline string `yaml:"discipline"`
	Gated      bool   `yaml:"gated"`
	Denied     bool   `yaml:"denied"`
}

// semanticContext is the observational Layer-2 evidence of one execution:
// violation and observation counts of the subject evaluation (counts,
// never content).
type semanticContext struct {
	Violations   int
	Observations int
}

// sha256Hex hex-encodes the SHA-256 of the bytes.
func sha256Hex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// itoa renders an integer deterministically.
func itoa(v int) string { return strconv.Itoa(v) }

// firstViolation renders the first layer-1 validation violation, if any.
func firstViolation(violations []gen.ValidationViolation) string {
	if len(violations) == 0 {
		return "no violation detail"
	}
	return violations[0].Error()
}

// buildOutcome assembles the outcome for one successful execution.
func buildOutcome(
	req Request,
	b *basis,
	visibilityGated bool,
	visibilityDenied bool,
	resolved string,
	ambiguous bool,
	trustMatched int,
	proposals int,
	semViolations int,
	semObservations int,
	props []Proposal,
) *Outcome {
	// One B-6 ASSESS evaluation executes per matched posture at use; the
	// evaluation count equals the matched-posture count.
	trustEvaluations := trustMatched
	o := &Outcome{
		Kind: "assessment",
		Request: Request{
			ID:         req.ID,
			Assessment: req.Assessment,
			Subject:    req.Subject,
		},
		Proven: provenance{
			Discipline: assessmentDiscipline,
			Authority:  authorityDiscipline,
			Trust:      trustDiscipline,
			Visibility: visibilityDiscipline,
			Revision:   RegisterRevision,
		},
		Subject: subjectContext{
			TargetClass: req.Subject.Class,
			Identifier:  req.Subject.ID,
			Realised:    true,
		},
		Trust: trustContext{
			Discipline:  trustDiscipline,
			Consumed:    true,
			Matched:     trustMatched,
			Evaluations: trustEvaluations,
			Resolved:    resolved,
			Ambiguous:   ambiguous,
		},
		Visible: visibilityContext{
			Discipline: visibilityDiscipline,
			Gated:      visibilityGated,
			Denied:     visibilityDenied,
		},
		Semantic: semanticContext{
			Violations:   semViolations,
			Observations: semObservations,
		},
		GovernanceProposals: proposals,
		Proposals:           props,
	}
	if o.Proposals == nil {
		o.Proposals = []Proposal{}
	}
	for _, class := range basisClassesFor(req.Assessment) {
		t := b.tally[class]
		o.Signals = append(o.Signals, Signal{Class: class, Enumerated: t.enumerated, Matched: t.matched})
	}
	o.AssessmentDigest = digestProposals(o.Proposals)
	return o
}

// denialOutcome assembles the content-free denial outcome for one denied
// execution: the request echo (request-supplied identity, never record
// content), the governance provenance and the denial reason — never partial
// results, never denied content (ADR-0126 posture).
func denialOutcome(req Request, reason string, realised, gated, denied bool) *Outcome {
	o := &Outcome{
		Kind: "assessment",
		Request: Request{
			ID:         req.ID,
			Assessment: req.Assessment,
			Subject:    req.Subject,
		},
		Proven: provenance{
			Discipline: assessmentDiscipline,
			Authority:  authorityDiscipline,
			Trust:      trustDiscipline,
			Visibility: visibilityDiscipline,
			Revision:   RegisterRevision,
		},
		Subject: subjectContext{
			TargetClass: req.Subject.Class,
			Identifier:  req.Subject.ID,
			Realised:    realised,
		},
		Trust: trustContext{
			Discipline: trustDiscipline,
			Consumed:   false,
			Resolved:   trustNoneLevel,
		},
		Visible: visibilityContext{
			Discipline: visibilityDiscipline,
			Gated:      gated,
			Denied:     denied,
		},
		Proposals: []Proposal{},
	}
	if text, ok := denialReasonText[reason]; ok {
		o.Denial = true
		o.DenialReason = text
	}
	return o
}

// digestProposals computes the assessment digest: the SHA-256 over the
// `type|subject|detail` lines of the proposals in order. An assessment with
// zero proposals digests the empty input deterministically.
func digestProposals(props []Proposal) string {
	var sb strings.Builder
	for _, p := range props {
		sb.WriteString(p.Type)
		sb.WriteString("|")
		sb.WriteString(p.Subject)
		sb.WriteString("|")
		sb.WriteString(p.Detail)
		sb.WriteString("\n")
	}
	return sha256Hex([]byte(sb.String()))
}

// marshalOutcome renders the outcome as deterministic YAML with a two-space
// indent. Field order is fixed; sequences render as [] (never null).
func marshalOutcome(o *Outcome) ([]byte, error) {
	root := &yaml.Node{Kind: yaml.MappingNode}
	add := func(key string, val *yaml.Node) {
		root.Content = append(root.Content, strNode(key), val)
	}
	add("kind", strNode(o.Kind))
	add("request", mapNode(
		"id", strNode(o.Request.ID),
		"assessment", strNode(o.Request.Assessment),
		"subject", mapNode(
			"target_class", strNode(o.Request.Subject.Class),
			"identifier", strNode(o.Request.Subject.ID),
		),
	))
	add("provenance", mapNode(
		"discipline", strNode(o.Proven.Discipline),
		"authority", strNode(o.Proven.Authority),
		"trust", strNode(o.Proven.Trust),
		"visibility", strNode(o.Proven.Visibility),
		"register_revision", intNode(o.Proven.Revision),
	))
	add("subject", mapNode(
		"target_class", strNode(o.Subject.TargetClass),
		"identifier", strNode(o.Subject.Identifier),
		"realised", boolNode(o.Subject.Realised),
	))
	add("trust", mapNode(
		"discipline", strNode(o.Trust.Discipline),
		"consumed", boolNode(o.Trust.Consumed),
		"matched", intNode(o.Trust.Matched),
		"evaluations", intNode(o.Trust.Evaluations),
		"resolved", strNode(o.Trust.Resolved),
		"ambiguous", boolNode(o.Trust.Ambiguous),
	))
	add("visibility", mapNode(
		"discipline", strNode(o.Visible.Discipline),
		"gated", boolNode(o.Visible.Gated),
		"denied", boolNode(o.Visible.Denied),
	))
	signals := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, s := range o.Signals {
		signals.Content = append(signals.Content, mapNode(
			"class", strNode(s.Class),
			"enumerated", intNode(s.Enumerated),
			"matched", intNode(s.Matched),
		))
	}
	add("signals", signals)
	add("semantic_violations", intNode(o.Semantic.Violations))
	add("semantic_observations", intNode(o.Semantic.Observations))
	add("governance_proposals", intNode(o.GovernanceProposals))
	props := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, p := range o.Proposals {
		basis := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
		for _, entry := range p.Basis {
			fields := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
			for _, f := range entry.Fields {
				fields.Content = append(fields.Content, strNode(f.Name), f.Node)
			}
			basis.Content = append(basis.Content, mapNode(
				"ref", strNode(entry.Ref),
				"fields", fields,
			))
		}
		props.Content = append(props.Content, mapNode(
			"type", strNode(p.Type),
			"subject", strNode(p.Subject),
			"governance", boolNode(p.Governance),
			"inputs", seqStrings(p.Inputs),
			"basis", basis,
			"detail", strNode(p.Detail),
		))
	}
	add("proposals", props)
	add("assessment_digest", strNode(o.AssessmentDigest))
	if o.Denial {
		add("denial", boolNode(true))
		add("denial_reason", strNode(o.DenialReason))
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, fmt.Errorf("assessment: outcome marshal: %w", err)
	}
	enc.Close()
	return buf.Bytes(), nil
}

// strNode builds a tagged string scalar node.
func strNode(v string) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v}
}

// intNode builds a tagged integer scalar node.
func intNode(v int) *yaml.Node {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!int", Value: itoa(v)}
}

// boolNode builds a tagged boolean scalar node.
func boolNode(v bool) *yaml.Node {
	s := "false"
	if v {
		s = "true"
	}
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!bool", Value: s}
}

// seqStrings builds a string sequence node; an empty slice renders as [].
func seqStrings(vs []string) *yaml.Node {
	seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, v := range vs {
		seq.Content = append(seq.Content, strNode(v))
	}
	return seq
}

// mapNode builds a mapping node from alternating key/value arguments:
// string arguments render as string scalars, node arguments pass through.
func mapNode(keysAndValues ...any) *yaml.Node {
	m := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, kv := range keysAndValues {
		switch v := kv.(type) {
		case string:
			m.Content = append(m.Content, strNode(v))
		case *yaml.Node:
			m.Content = append(m.Content, v)
		default:
			panic(fmt.Sprintf("assessment: mapNode argument of unsupported type %T", kv))
		}
	}
	return m
}

// envelope is the decoded runtime model of one realised record document
// (revision / type / object). It is decoded once per execution and reused
// by every later pipeline stage; nothing about it is cached across
// executions (query precedent, ECOS-F:6:3).
type envelope struct {
	// node is the stored top-level mapping (revision / type / object).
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

// objectField resolves a register field to its stored scalar value (""
// when absent or non-scalar), case-insensitively against the stored object
// mapping. Used for posture surfaces (Subject, Trust Level) where absence
// is itself meaningful and never success-shaped.
func (e *envelope) objectField(key string) string {
	if e.object == nil || e.object.Kind != yaml.MappingNode {
		return ""
	}
	var out string
	for i := 0; i+1 < len(e.object.Content); i += 2 {
		if !strings.EqualFold(e.object.Content[i].Value, key) {
			continue
		}
		if e.object.Content[i+1].Kind == yaml.ScalarNode {
			out = e.object.Content[i+1].Value
		} else {
			out = ""
		}
	}
	return out
}

// subjectOf extracts the RecordReference subject of an F-F record object:
// the Subject mapping's target_class and identifier. A record whose Subject
// surface is absent or malformed reports not-matched — nothing is invented
// on the record's behalf.
func subjectOf(object *yaml.Node) (class, id string, ok bool) {
	if object == nil || object.Kind != yaml.MappingNode {
		return "", "", false
	}
	var subjectNode *yaml.Node
	for i := 0; i+1 < len(object.Content); i += 2 {
		if strings.EqualFold(object.Content[i].Value, "Subject") {
			subjectNode = object.Content[i+1]
		}
	}
	if subjectNode == nil || subjectNode.Kind != yaml.MappingNode {
		return "", "", false
	}
	var sc, sid string
	for i := 0; i+1 < len(subjectNode.Content); i += 2 {
		key, val := subjectNode.Content[i].Value, subjectNode.Content[i+1]
		switch key {
		case "target_class":
			if val.Kind == yaml.ScalarNode {
				sc = val.Value
			}
		case "identifier":
			if val.Kind == yaml.ScalarNode {
				sid = val.Value
			}
		}
	}
	if sc == "" || sid == "" {
		return "", "", false
	}
	return sc, sid, true
}
