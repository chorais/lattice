// Re-evaluation foundation execution outcomes (ECOS-F:7:3 S-4/S-5): the
// deterministic response payloads emitted by one foundation execution. The
// outcome is a response, not the persisted record — the FD trigger-event
// record persists through the store; the outcome reports the execution, the
// candidate linkage and assessment integration context, and the persistence
// evidence (record reference, SHA-256, round-trip verification).
//
// No timestamp enters the outcome except caller-supplied instants echoed
// verbatim: identical executions over identical estates render
// byte-identical payloads across every certified provider (cross-provider
// byte determinism). The outcome carries the governance context of the
// execution — the visibility discipline (B-7 consumed at access, never
// cached), the trust discipline (B-6 consumed at use, fail-closed to None)
// and the Assessment Never Grants / Engines Propose, Governance Decides
// posture — so every foundation response is its own evidence artefact for
// CP4-C1..C4 reuse.
//
// Helper duplication note: the node and envelope helpers below mirror the
// certified ECOS-F:7:1 assessment and ECOS-F:7:2 determination packages
// byte-for-byte in behaviour. The duplication is deliberate — it keeps the
// certified surfaces byte-stable while ECOS-F:7:3 introduces the new kind.
package evolution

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
	foundationDiscipline = "RE-EVALUATION-TRIGGER (ECOS-F:7:3 S-4/S-5)"
	authorityDiscipline  = "Engines Propose, Governance Decides; Assessment Never Grants " +
		"(ECOS-F:7 charter D-2/D-7; IA-07 §8.3; IA-08 §7.4)"
	visibilityDiscipline = "VIS-EVAL-AT-ACCESS (ADR-0133 D-3)"
	trustDiscipline      = "TR-EVAL-AT-USE (ADR-0134 D-4)"
	// assessmentSurface names the integrated certified B-11 surface in the
	// record provenance and the outcome.
	assessmentSurface = "B-11 evolution assessment (ECOS-F:7:1)"
	// visibilityConfiguredText records the governance-configured posture for
	// subject classes without a ratified B-7 access surface (ADR-0133 D-3).
	visibilityConfiguredText = "GOVERNANCE-CONFIGURED (ADR-0133 D-3)"
	// visibilityEvaluatedText records the consumed-at-access posture.
	visibilityEvaluatedText = "VIS-EVAL-AT-ACCESS (ADR-0133 D-3)"
)

// denial reasons: deterministic, content-free denial statements (ADR-0126
// posture — never partial results, never denied content).
const (
	denialCandidateNotRealised = "candidate-not-realised"
	denialSubjectNotRealised   = "subject-not-realised"
	denialEvidenceNotRealised  = "evidence-not-realised"
	denialVisibilityDenied     = "visibility-denied"
)

var denialReasonText = map[string]string{
	denialCandidateNotRealised: "the referenced evolution candidate is not a realised record; the execution denies content-free (ADR-0126 posture)",
	denialSubjectNotRealised:   "the candidate subject is not a realised record; the execution denies content-free (ADR-0126 posture)",
	denialEvidenceNotRealised:  "the candidate evidence is not a realised record; the execution denies content-free (ADR-0126 posture)",
	denialVisibilityDenied:     "visibility evaluation refused the subject at access; the execution denies content-free (ADR-0133 D-9)",
}

// signal is one enumeration signal of the pipeline: the class enumerated,
// how many records the canonical enumeration holds, and how many matched
// the execution's gates. Counts, never content.
type signal struct {
	Class      string
	Enumerated int
	Matched    int
}

// subjectContext is one referenced-record context of an outcome. Realised
// reports whether the referenced record was retrieved (denials for
// unrealised references report false; the echo is request-supplied identity,
// never record content).
type subjectContext struct {
	TargetClass string
	Identifier  string
	Realised    bool
}

// transitionContext is the status observation of one execution: the
// register-declared status field, the candidate's proposed from/to rungs and
// direction, and the stored value as observed. Drift reports a stored value
// that no longer equals the candidate's proposed from rung — lawful drift is
// recorded, never failed (the candidate is a proposal, not a lock).
type transitionContext struct {
	Field     string
	From      string
	To        string
	Stored    string
	Direction string
	Drift     bool
}

// linkageContext is the candidate governance linkage (S-3): the
// governance-record references whose recorded act proposal equals the
// candidate reference, with their recorded decisions, in canonical
// enumeration order.
type linkageContext struct {
	Determinations int
	Refs           []string
	Decisions      []string
}

// assessmentContext is the integrated B-11 assessment evidence (S-2): the
// surface executed, the assessment request identity, the deterministic
// digest and proposal count of the assessment outcome, and the trust level
// the assessment resolved at use.
type assessmentContext struct {
	Surface       string
	Request       string
	Digest        string
	Proposals     int
	TrustResolved string
}

// trustContext is the content-free trust evidence of one execution (B-6
// consumed at use, never cached; resolution fail-closed to None).
type trustContext struct {
	Discipline  string
	Consumed    bool
	Matched     int
	Evaluations int
	Resolved    string
	Ambiguous   bool
}

// visibilityContext is the content-free visibility evidence of one
// execution (B-7 consumed at access where a ratified surface exists, never
// cached).
type visibilityContext struct {
	Discipline string
	Gated      bool
	Denied     bool
}

// recordContext is the persistence evidence of the FD trigger-event
// artefact.
type recordContext struct {
	Ref               string
	SHA256            string
	RecordClass       string
	RoundTripVerified bool
}

// provenance is the governance provenance block of an outcome.
type provenance struct {
	Discipline string
	Authority  string
	Trust      string
	Visibility string
	Revision   int
}

// FoundationOutcome is the complete, deterministic record of one foundation
// execution.
type FoundationOutcome struct {
	// Kind is the behavioural kind ("foundation").
	Kind string
	// RequestID echoes the served request identity.
	RequestID string
	// Provenance carries the governance provenance of the execution.
	Provenance provenance
	// Candidate is the consumed candidate context.
	Candidate subjectContext
	// Subject is the candidate's subject context; absent until the candidate
	// record supplied it.
	Subject *subjectContext
	// Evidence is the candidate's evidence context; absent until the
	// candidate record supplied it.
	Evidence *subjectContext
	// Transition is the status observation; absent on denials that never
	// observed the status surface.
	Transition *transitionContext
	// Trigger is the request trigger class.
	Trigger string
	// Linkage is the governance linkage evidence; reported on non-denial
	// executions only.
	Linkage *linkageContext
	// Assessment is the integrated B-11 evidence; reported on non-denial
	// executions only.
	Assessment *assessmentContext
	// Trust is the trust consumption evidence (never cached).
	Trust trustContext
	// Visibility is the visibility consumption evidence (never cached).
	Visibility visibilityContext
	// Signals are the enumeration signals observed before the execution
	// concluded.
	Signals []signal
	// FoundationRecord is the persistence evidence; absent on denials
	// (nothing persists for a denied execution).
	FoundationRecord *recordContext
	// GovernanceProposals tallies the governance proposals emitted by the
	// B-7 visibility and B-6 trust evaluations this execution consumed.
	GovernanceProposals int
	// Denial and DenialReason record the content-free denial posture for
	// denied executions (omitted otherwise).
	Denial       bool
	DenialReason string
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

// marshalFoundationOutcome renders the foundation outcome as deterministic
// YAML with a two-space indent. Field order is fixed; sequences render as
// [] (never null). The assessment request identity is echoed inside the
// assessment block but never enters the persisted FD record, so
// reproduction records stay byte-identical.
func marshalFoundationOutcome(o *FoundationOutcome) ([]byte, error) {
	root := &yaml.Node{Kind: yaml.MappingNode}
	add := func(key string, val *yaml.Node) {
		root.Content = append(root.Content, strNode(key), val)
	}
	add("kind", strNode(o.Kind))
	add("request", mapNode(
		"id", strNode(o.RequestID),
	))
	add("provenance", mapNode(
		"discipline", strNode(o.Provenance.Discipline),
		"authority", strNode(o.Provenance.Authority),
		"trust", strNode(o.Provenance.Trust),
		"visibility", strNode(o.Provenance.Visibility),
		"register_revision", intNode(o.Provenance.Revision),
	))
	add("candidate", mapNode(
		"target_class", strNode(o.Candidate.TargetClass),
		"identifier", strNode(o.Candidate.Identifier),
		"realised", boolNode(o.Candidate.Realised),
	))
	if o.Subject != nil {
		add("subject", mapNode(
			"target_class", strNode(o.Subject.TargetClass),
			"identifier", strNode(o.Subject.Identifier),
			"realised", boolNode(o.Subject.Realised),
		))
	}
	if o.Evidence != nil {
		add("evidence", mapNode(
			"target_class", strNode(o.Evidence.TargetClass),
			"identifier", strNode(o.Evidence.Identifier),
			"realised", boolNode(o.Evidence.Realised),
		))
	}
	if o.Transition != nil {
		add("transition", mapNode(
			"field", strNode(o.Transition.Field),
			"from", strNode(o.Transition.From),
			"to", strNode(o.Transition.To),
			"stored", strNode(o.Transition.Stored),
			"direction", strNode(o.Transition.Direction),
			"drift", boolNode(o.Transition.Drift),
		))
	}
	add("trigger", strNode(o.Trigger))
	if o.Linkage != nil {
		add("linkage", mapNode(
			"determinations", intNode(o.Linkage.Determinations),
			"refs", seqStrings(o.Linkage.Refs),
			"decisions", seqStrings(o.Linkage.Decisions),
		))
	}
	if o.Assessment != nil {
		add("assessment", mapNode(
			"surface", strNode(o.Assessment.Surface),
			"request", strNode(o.Assessment.Request),
			"digest", strNode(o.Assessment.Digest),
			"proposals", intNode(o.Assessment.Proposals),
			"trust_resolved", strNode(o.Assessment.TrustResolved),
		))
	}
	add("trust", mapNode(
		"discipline", strNode(o.Trust.Discipline),
		"consumed", boolNode(o.Trust.Consumed),
		"matched", intNode(o.Trust.Matched),
		"evaluations", intNode(o.Trust.Evaluations),
		"resolved", strNode(o.Trust.Resolved),
		"ambiguous", boolNode(o.Trust.Ambiguous),
	))
	add("visibility", mapNode(
		"discipline", strNode(o.Visibility.Discipline),
		"gated", boolNode(o.Visibility.Gated),
		"denied", boolNode(o.Visibility.Denied),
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
	if o.FoundationRecord != nil {
		add("foundation_record", mapNode(
			"ref", strNode(o.FoundationRecord.Ref),
			"sha256", strNode(o.FoundationRecord.SHA256),
			"record_class", strNode(o.FoundationRecord.RecordClass),
			"round_trip_verified", boolNode(o.FoundationRecord.RoundTripVerified),
		))
	}
	add("governance_proposals", intNode(o.GovernanceProposals))
	if o.Denial {
		add("denial", boolNode(true))
		add("denial_reason", strNode(o.DenialReason))
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, fmt.Errorf("evolution: foundation outcome marshal: %w", err)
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
			panic(fmt.Sprintf("evolution: mapNode argument of unsupported type %T", kv))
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
// mapping. Used for posture and status surfaces where absence is itself
// meaningful and never success-shaped.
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

// refFieldOf extracts one RecordReference field of a record object: the
// mapping's target_class and identifier. A field that is absent or
// malformed reports not-matched — nothing is invented on the record's
// behalf.
func refFieldOf(object *yaml.Node, name string) (class, id string, ok bool) {
	if object == nil || object.Kind != yaml.MappingNode {
		return "", "", false
	}
	var refNode *yaml.Node
	for i := 0; i+1 < len(object.Content); i += 2 {
		if strings.EqualFold(object.Content[i].Value, name) {
			refNode = object.Content[i+1]
		}
	}
	if refNode == nil || refNode.Kind != yaml.MappingNode {
		return "", "", false
	}
	var rc, rid string
	for i := 0; i+1 < len(refNode.Content); i += 2 {
		key, val := refNode.Content[i].Value, refNode.Content[i+1]
		switch key {
		case "target_class":
			if val.Kind == yaml.ScalarNode {
				rc = val.Value
			}
		case "identifier":
			if val.Kind == yaml.ScalarNode {
				rid = val.Value
			}
		}
	}
	if rc == "" || rid == "" {
		return "", "", false
	}
	return rc, rid, true
}

// subjectOf extracts the RecordReference subject of an F-F record object.
func subjectOf(object *yaml.Node) (class, id string, ok bool) {
	return refFieldOf(object, "Subject")
}

// suggestedChangeOf extracts the Suggested Change surface of a candidate
// record: the register-declared status field, the candidate's proposed from
// and to rungs and the proposed ladder direction. The surface is required:
// a candidate without a structured Suggested Change mapping, or whose
// mapping omits the to or direction elements, fails the execution closed —
// the foundation consumes ECOS-F:7:2 propose-produced candidates and never
// guesses a change.
func suggestedChangeOf(object *yaml.Node) (field, from, to, direction string, ok bool, err error) {
	if object == nil || object.Kind != yaml.MappingNode {
		return "", "", "", "", false, fmt.Errorf("candidate object is not a mapping")
	}
	var changeNode *yaml.Node
	for i := 0; i+1 < len(object.Content); i += 2 {
		if strings.EqualFold(object.Content[i].Value, "Suggested Change") {
			changeNode = object.Content[i+1]
		}
	}
	if changeNode == nil {
		return "", "", "", "", false, fmt.Errorf("candidate carries no Suggested Change surface")
	}
	if changeNode.Kind != yaml.MappingNode {
		return "", "", "", "", false, fmt.Errorf("candidate Suggested Change surface is not a mapping")
	}
	var sc, sf, st, sd string
	for i := 0; i+1 < len(changeNode.Content); i += 2 {
		key, val := changeNode.Content[i].Value, changeNode.Content[i+1]
		if val.Kind != yaml.ScalarNode {
			continue
		}
		switch key {
		case "field":
			sf = val.Value
		case "from":
			sc = val.Value
		case "to":
			st = val.Value
		case "direction":
			sd = val.Value
		}
	}
	if st == "" || sd == "" {
		return "", "", "", "", false, fmt.Errorf(
			"candidate Suggested Change carries no to/direction elements; the foundation consumes " +
				"status-evolution candidates with a complete change surface and fails closed otherwise")
	}
	return sf, sc, st, sd, true, nil
}
