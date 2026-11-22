// Determination execution outcomes (ECOS-F:7:2 S-1, S-3, S-4): the
// deterministic response payloads emitted by one propose or determine
// execution. The outcome is a response, not the persisted record — the
// candidate and governance records persist through the store; the outcome
// reports the execution, the governance context and the persistence
// evidence (record reference, SHA-256, round-trip verification).
//
// No timestamp enters the outcome except caller-supplied instants echoed
// verbatim: identical executions over identical estates render
// byte-identical payloads across every certified provider (cross-provider
// byte determinism). The outcome carries the governance context of the
// execution — the visibility discipline (B-7 consumed at access, never
// cached), the trust discipline (B-6 consumed at use, fail-closed to None)
// and the Assessment Never Grants / Engines Propose, Governance Decides
// posture — so every determination response is its own evidence artefact
// for CP4-C1..C4 reuse.
//
// Helper duplication note: the node and envelope helpers below mirror the
// certified ECOS-F:7:1 assessment package byte-for-byte in behaviour. The
// duplication is deliberate — it keeps the ECOS-F:7:1 certified surface
// byte-stable while ECOS-F:7:2 introduces the new kinds.
package determination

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
	proposeDiscipline   = "PROPOSAL-EVAL-AT-USE (ECOS-F:7:2 S-3/S-4)"
	determineDiscipline = "DETERMINATION-RECORDED (ECOS-F:7:2 S-1)"
	authorityDiscipline = "Engines Propose, Governance Decides; Assessment Never Grants " +
		"(ECOS-F:7 charter D-2/D-7; IA-07 §8.3; IA-08 §7.4)"
	visibilityDiscipline = "VIS-EVAL-AT-ACCESS (ADR-0133 D-3)"
	trustDiscipline      = "TR-EVAL-AT-USE (ADR-0134 D-4)"
)

// denial reasons: deterministic, content-free denial statements (ADR-0126
// posture — never partial results, never denied content).
const (
	denialSubjectNotRealised  = "subject-not-realised"
	denialEvidenceNotRealised = "evidence-not-realised"
	denialProposalNotRealised = "proposal-not-realised"
	denialVisibilityDenied    = "visibility-denied"
)

var denialReasonText = map[string]string{
	denialSubjectNotRealised:  "the referenced subject is not a realised record; the execution denies content-free (ADR-0126 posture)",
	denialEvidenceNotRealised: "the referenced evidence is not a realised record; the execution denies content-free (ADR-0126 posture)",
	denialProposalNotRealised: "the referenced proposal is not a realised record; the execution denies content-free (ADR-0126 posture)",
	denialVisibilityDenied:    "visibility evaluation refused the subject at access; the execution denies content-free (ADR-0133 D-9)",
}

// Proposal is one governance-bound proposal: data awaiting governance,
// never a determination. Inputs and basis carry the full provenance of the
// proposal (ECOS-F:7:0 D-3/D-7).
type Proposal struct {
	// Type is the chartered proposal identifier.
	Type string `yaml:"type"`
	// Subject is the proposal subject label (class/identifier).
	Subject string `yaml:"subject"`
	// Governance is always true: every proposal is a governance input,
	// never a governance outcome.
	Governance bool `yaml:"governance"`
	// Inputs are the proposal input record references in store canonical
	// order.
	Inputs []string `yaml:"inputs"`
	// Basis carries the verbatim observable basis per input record.
	Basis []proposalBasis `yaml:"basis"`
	// Detail is the deterministic reasoning-path statement (charter
	// citations and the Assessment Never Grants posture).
	Detail string `yaml:"detail"`
}

// UnmarshalYAML decodes the emitted basis form: the fields surface renders
// as a mapping (register field name → stored value), decoded in document
// order into the ordered field list.
func (b *proposalBasis) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind != yaml.MappingNode {
		return fmt.Errorf("determination: proposal basis must be a mapping")
	}
	for i := 0; i+1 < len(value.Content); i += 2 {
		switch value.Content[i].Value {
		case "ref":
			b.Ref = value.Content[i+1].Value
		case "fields":
			fm := value.Content[i+1]
			if fm.Kind != yaml.MappingNode {
				return fmt.Errorf("determination: proposal basis fields must be a mapping")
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
	// Fields are the basis fields in basis field order, carried verbatim
	// from the stored object.
	Fields []proposalField `yaml:"fields"`
}

// proposalField is one verbatim basis field: the register-declared name and
// the stored value node (structured values carry their stored nodes).
type proposalField struct {
	Name string     `yaml:"name"`
	Node *yaml.Node `yaml:"value"`
}

// requestEcho is the request identity echo of one outcome.
type requestEcho struct {
	ID string `yaml:"id"`
}

// transitionContext is the ladder context of one propose execution
// (register-declared status field, stored rung, proposed rung, direction).
type transitionContext struct {
	Field     string `yaml:"field"`
	From      string `yaml:"from"`
	To        string `yaml:"to"`
	Direction string `yaml:"direction"`
}

// determinationRecordContext echoes the caller-supplied record identity and
// instant of one determine execution.
type determinationRecordContext struct {
	ID            string `yaml:"id"`
	ActRecordedAt string `yaml:"act_recorded_at"`
}

// provenance is the governance provenance block of an outcome.
type provenance struct {
	Discipline string `yaml:"discipline"`
	Authority  string `yaml:"authority"`
	Trust      string `yaml:"trust"`
	Visibility string `yaml:"visibility"`
	Revision   int    `yaml:"register_revision"`
}

// subjectContext is one referenced-record context of an outcome. Realised
// reports whether the referenced record was retrieved (denials for
// unrealised references report false; the echo is request-supplied identity,
// never record content).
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

// ProposeOutcome is the complete, deterministic record of one propose
// execution (ECOS-F:7:2 S-3/S-4).
type ProposeOutcome struct {
	// Kind is the behavioural kind ("propose").
	Kind string `yaml:"kind"`
	// Request echoes the served request identity.
	Request requestEcho `yaml:"request"`
	// Provenance carries the governance provenance of the execution.
	Provenance provenance `yaml:"provenance"`
	// Subject is the proposal target context.
	Subject subjectContext `yaml:"subject"`
	// Transition is the register-derived ladder context; absent on denials
	// (no ladder observation ever occurred for a denied execution).
	Transition *transitionContext `yaml:"transition,omitempty"`
	// Evidence is the proposal basis context.
	Evidence subjectContext `yaml:"evidence"`
	// Trust is the trust consumption evidence (never cached).
	Trust trustContext `yaml:"trust"`
	// Visibility is the visibility consumption evidence (never cached).
	Visibility visibilityContext `yaml:"visibility"`
	// Semantic evidence of the subject evaluation (counts, never content).
	SemanticViolations   int `yaml:"semantic_violations"`
	SemanticObservations int `yaml:"semantic_observations"`
	// GovernanceProposals tallies the governance proposals emitted by the
	// B-7 visibility and B-6 trust evaluations this execution consumed.
	GovernanceProposals int `yaml:"governance_proposals"`
	// Proposals is the proposal sequence; never null.
	Proposals []Proposal `yaml:"proposals"`
	// ProposalDigest is the SHA-256 over the `type|subject|detail` proposal
	// lines in order.
	ProposalDigest string `yaml:"proposal_digest"`
	// RecordRef / RecordSHA256 / RoundTripVerified are the persistence
	// evidence of the candidate artefact; absent on denials (nothing
	// persists for a denied execution).
	RecordRef         string `yaml:"record_ref,omitempty"`
	RecordSHA256      string `yaml:"record_sha256,omitempty"`
	RoundTripVerified bool   `yaml:"round_trip_verified,omitempty"`
	// Denial and DenialReason record the content-free denial posture for
	// denied executions (omitted otherwise).
	Denial       bool   `yaml:"denial,omitempty"`
	DenialReason string `yaml:"denial_reason,omitempty"`
}

// DetermineOutcome is the complete, deterministic record of one determine
// execution (ECOS-F:7:2 S-1). The determination is clerical: the decision
// arrives in the request as recorded content and is transcribed into the
// governance record verbatim — the runtime never mutates the proposal or
// subject and never grants authority.
type DetermineOutcome struct {
	// Kind is the behavioural kind ("determine").
	Kind string `yaml:"kind"`
	// Request echoes the served request identity.
	Request requestEcho `yaml:"request"`
	// Provenance carries the governance provenance of the execution.
	Provenance provenance `yaml:"provenance"`
	// Proposal is the referenced candidate context.
	Proposal subjectContext `yaml:"proposal"`
	// Subject is the candidate's subject context; absent on
	// proposal-not-realised denials (the subject surface was never
	// observed).
	Subject *subjectContext `yaml:"subject,omitempty"`
	// Decision / AuthorityClass / Instrument / Roles / AuditTier / Record
	// transcribe the governance act; absent on denials.
	Decision       string                     `yaml:"decision,omitempty"`
	AuthorityClass string                     `yaml:"authority_class,omitempty"`
	Instrument     string                     `yaml:"instrument,omitempty"`
	Roles          []string                   `yaml:"roles,omitempty"`
	AuditTier      string                     `yaml:"audit_tier,omitempty"`
	Record         determinationRecordContext `yaml:"record,omitempty"`
	// Trust is the trust consumption evidence (never cached).
	Trust trustContext `yaml:"trust"`
	// Visibility is the visibility consumption evidence (never cached).
	Visibility visibilityContext `yaml:"visibility"`
	// GovernanceProposals tallies the governance proposals emitted by the
	// B-7 visibility and B-6 trust evaluations this execution consumed.
	GovernanceProposals int `yaml:"governance_proposals"`
	// Proposals is always empty: a determination emits no proposal of its
	// own (the runtime records governance; it never proposes through it).
	Proposals []Proposal `yaml:"proposals"`
	// RecordRef / RecordSHA256 / RoundTripVerified are the persistence
	// evidence of the governance artefact; absent on denials.
	RecordRef         string `yaml:"record_ref,omitempty"`
	RecordSHA256      string `yaml:"record_sha256,omitempty"`
	RoundTripVerified bool   `yaml:"round_trip_verified,omitempty"`
	// Denial and DenialReason record the content-free denial posture for
	// denied executions (omitted otherwise).
	Denial       bool   `yaml:"denial,omitempty"`
	DenialReason string `yaml:"denial_reason,omitempty"`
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

// digestProposals computes the proposal digest: the SHA-256 over the
// `type|subject|detail` lines of the proposals in order. A sequence with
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

// buildProposeOutcome assembles the outcome for one successful propose
// execution. Trust evaluations equal the matched-posture count (one B-6
// ASSESS evaluation executes per matched posture at use).
func buildProposeOutcome(
	req ProposeRequest,
	transition transitionContext,
	visibilityGated bool,
	resolved string,
	ambiguous bool,
	trustMatched int,
	governanceProposals int,
	semViolations int,
	semObservations int,
	props []Proposal,
	recRef string,
	recSHA string,
) *ProposeOutcome {
	o := &ProposeOutcome{
		Kind:    "propose",
		Request: requestEcho{ID: req.ID},
		Provenance: provenance{
			Discipline: proposeDiscipline,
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
		Transition: &transition,
		Evidence: subjectContext{
			TargetClass: req.Evidence.Class,
			Identifier:  req.Evidence.ID,
			Realised:    true,
		},
		Trust: trustContext{
			Discipline:  trustDiscipline,
			Consumed:    true,
			Matched:     trustMatched,
			Evaluations: trustMatched,
			Resolved:    resolved,
			Ambiguous:   ambiguous,
		},
		Visibility: visibilityContext{
			Discipline: visibilityDiscipline,
			Gated:      visibilityGated,
		},
		SemanticViolations:   semViolations,
		SemanticObservations: semObservations,
		GovernanceProposals:  governanceProposals,
		Proposals:            props,
		RecordRef:            recRef,
		RecordSHA256:         recSHA,
		RoundTripVerified:    true,
	}
	if o.Proposals == nil {
		o.Proposals = []Proposal{}
	}
	o.ProposalDigest = digestProposals(o.Proposals)
	return o
}

// proposeDenialOutcome assembles the content-free denial outcome for one
// denied propose execution: the request echo (request-supplied identity,
// never record content), the governance provenance and the denial reason —
// never partial results, never denied content (ADR-0126 posture). Nothing
// persists for a denied execution.
func proposeDenialOutcome(req ProposeRequest, reason string, subjectRealised, evidenceRealised, gated, denied bool) *ProposeOutcome {
	o := &ProposeOutcome{
		Kind:    "propose",
		Request: requestEcho{ID: req.ID},
		Provenance: provenance{
			Discipline: proposeDiscipline,
			Authority:  authorityDiscipline,
			Trust:      trustDiscipline,
			Visibility: visibilityDiscipline,
			Revision:   RegisterRevision,
		},
		Subject: subjectContext{
			TargetClass: req.Subject.Class,
			Identifier:  req.Subject.ID,
			Realised:    subjectRealised,
		},
		Evidence: subjectContext{
			TargetClass: req.Evidence.Class,
			Identifier:  req.Evidence.ID,
			Realised:    evidenceRealised,
		},
		Trust: trustContext{
			Discipline: trustDiscipline,
			Resolved:   trustNoneLevel,
		},
		Visibility: visibilityContext{
			Discipline: visibilityDiscipline,
			Gated:      gated,
			Denied:     denied,
		},
		Proposals: []Proposal{},
	}
	o.ProposalDigest = digestProposals(nil)
	if text, ok := denialReasonText[reason]; ok {
		o.Denial = true
		o.DenialReason = text
	}
	return o
}

// buildDetermineOutcome assembles the outcome for one successful determine
// execution.
func buildDetermineOutcome(
	req DetermineRequest,
	subject subjectContext,
	visibilityGated bool,
	resolved string,
	ambiguous bool,
	trustMatched int,
	governanceProposals int,
	recRef string,
	recSHA string,
) *DetermineOutcome {
	o := &DetermineOutcome{
		Kind:    "determine",
		Request: requestEcho{ID: req.ID},
		Provenance: provenance{
			Discipline: determineDiscipline,
			Authority:  authorityDiscipline,
			Trust:      trustDiscipline,
			Visibility: visibilityDiscipline,
			Revision:   RegisterRevision,
		},
		Proposal: subjectContext{
			TargetClass: req.Proposal.Class,
			Identifier:  req.Proposal.ID,
			Realised:    true,
		},
		Subject:        &subject,
		Decision:       req.Outcome,
		AuthorityClass: req.AuthorityClass,
		Instrument:     req.Instrument,
		Roles:          req.Roles,
		AuditTier:      req.AuditTier,
		Record: determinationRecordContext{
			ID:            req.RecordID,
			ActRecordedAt: req.ActRecordedAt,
		},
		Trust: trustContext{
			Discipline:  trustDiscipline,
			Consumed:    true,
			Matched:     trustMatched,
			Evaluations: trustMatched,
			Resolved:    resolved,
			Ambiguous:   ambiguous,
		},
		Visibility: visibilityContext{
			Discipline: visibilityDiscipline,
			Gated:      visibilityGated,
		},
		GovernanceProposals: governanceProposals,
		Proposals:           []Proposal{},
		RecordRef:           recRef,
		RecordSHA256:        recSHA,
		RoundTripVerified:   true,
	}
	if o.Roles == nil {
		o.Roles = []string{}
	}
	return o
}

// determineDenialOutcome assembles the content-free denial outcome for one
// denied determine execution. The subject context is nil when the proposal
// was not realised (its subject surface was never observed); the decision,
// governance transcription and persistence evidence are always absent.
func determineDenialOutcome(req DetermineRequest, reason string, proposalRealised bool, subject *subjectContext, gated, denied bool) *DetermineOutcome {
	o := &DetermineOutcome{
		Kind:    "determine",
		Request: requestEcho{ID: req.ID},
		Provenance: provenance{
			Discipline: determineDiscipline,
			Authority:  authorityDiscipline,
			Trust:      trustDiscipline,
			Visibility: visibilityDiscipline,
			Revision:   RegisterRevision,
		},
		Proposal: subjectContext{
			TargetClass: req.Proposal.Class,
			Identifier:  req.Proposal.ID,
			Realised:    proposalRealised,
		},
		Subject: subject,
		Trust: trustContext{
			Discipline: trustDiscipline,
			Resolved:   trustNoneLevel,
		},
		Visibility: visibilityContext{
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

// marshalProposeOutcome renders the propose outcome as deterministic YAML
// with a two-space indent. Field order is fixed; sequences render as []
// (never null).
func marshalProposeOutcome(o *ProposeOutcome) ([]byte, error) {
	root := &yaml.Node{Kind: yaml.MappingNode}
	add := func(key string, val *yaml.Node) {
		root.Content = append(root.Content, strNode(key), val)
	}
	add("kind", strNode(o.Kind))
	add("request", mapNode(
		"id", strNode(o.Request.ID),
	))
	add("provenance", mapNode(
		"discipline", strNode(o.Provenance.Discipline),
		"authority", strNode(o.Provenance.Authority),
		"trust", strNode(o.Provenance.Trust),
		"visibility", strNode(o.Provenance.Visibility),
		"register_revision", intNode(o.Provenance.Revision),
	))
	add("subject", mapNode(
		"target_class", strNode(o.Subject.TargetClass),
		"identifier", strNode(o.Subject.Identifier),
		"realised", boolNode(o.Subject.Realised),
	))
	if o.Transition != nil {
		add("transition", mapNode(
			"field", strNode(o.Transition.Field),
			"from", strNode(o.Transition.From),
			"to", strNode(o.Transition.To),
			"direction", strNode(o.Transition.Direction),
		))
	}
	add("evidence", mapNode(
		"target_class", strNode(o.Evidence.TargetClass),
		"identifier", strNode(o.Evidence.Identifier),
		"realised", boolNode(o.Evidence.Realised),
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
		"discipline", strNode(o.Visibility.Discipline),
		"gated", boolNode(o.Visibility.Gated),
		"denied", boolNode(o.Visibility.Denied),
	))
	add("semantic_violations", intNode(o.SemanticViolations))
	add("semantic_observations", intNode(o.SemanticObservations))
	add("governance_proposals", intNode(o.GovernanceProposals))
	add("proposals", proposalsNode(o.Proposals))
	add("proposal_digest", strNode(o.ProposalDigest))
	if o.RecordRef != "" {
		add("record_ref", strNode(o.RecordRef))
		add("record_sha256", strNode(o.RecordSHA256))
		add("round_trip_verified", boolNode(o.RoundTripVerified))
	}
	if o.Denial {
		add("denial", boolNode(true))
		add("denial_reason", strNode(o.DenialReason))
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, fmt.Errorf("determination: propose outcome marshal: %w", err)
	}
	enc.Close()
	return buf.Bytes(), nil
}

// marshalDetermineOutcome renders the determine outcome as deterministic
// YAML with a two-space indent. Field order is fixed; the governance
// transcription renders only for successful executions; sequences render
// as [] (never null).
func marshalDetermineOutcome(o *DetermineOutcome) ([]byte, error) {
	root := &yaml.Node{Kind: yaml.MappingNode}
	add := func(key string, val *yaml.Node) {
		root.Content = append(root.Content, strNode(key), val)
	}
	add("kind", strNode(o.Kind))
	add("request", mapNode(
		"id", strNode(o.Request.ID),
	))
	add("provenance", mapNode(
		"discipline", strNode(o.Provenance.Discipline),
		"authority", strNode(o.Provenance.Authority),
		"trust", strNode(o.Provenance.Trust),
		"visibility", strNode(o.Provenance.Visibility),
		"register_revision", intNode(o.Provenance.Revision),
	))
	add("proposal", mapNode(
		"target_class", strNode(o.Proposal.TargetClass),
		"identifier", strNode(o.Proposal.Identifier),
		"realised", boolNode(o.Proposal.Realised),
	))
	if o.Subject != nil {
		add("subject", mapNode(
			"target_class", strNode(o.Subject.TargetClass),
			"identifier", strNode(o.Subject.Identifier),
			"realised", boolNode(o.Subject.Realised),
		))
	}
	if !o.Denial {
		add("decision", strNode(o.Decision))
		add("authority_class", strNode(o.AuthorityClass))
		add("instrument", strNode(o.Instrument))
		add("roles", seqStrings(o.Roles))
		add("audit_tier", strNode(o.AuditTier))
		add("record", mapNode(
			"id", strNode(o.Record.ID),
			"act_recorded_at", strNode(o.Record.ActRecordedAt),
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
	add("governance_proposals", intNode(o.GovernanceProposals))
	add("proposals", proposalsNode(o.Proposals))
	if o.RecordRef != "" {
		add("record_ref", strNode(o.RecordRef))
		add("record_sha256", strNode(o.RecordSHA256))
		add("round_trip_verified", boolNode(o.RoundTripVerified))
	}
	if o.Denial {
		add("denial", boolNode(true))
		add("denial_reason", strNode(o.DenialReason))
	}

	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return nil, fmt.Errorf("determination: determine outcome marshal: %w", err)
	}
	enc.Close()
	return buf.Bytes(), nil
}

// proposalsNode builds the proposals sequence node; an empty sequence
// renders as [].
func proposalsNode(props []Proposal) *yaml.Node {
	seq := &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq"}
	for _, p := range props {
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
		seq.Content = append(seq.Content, mapNode(
			"type", strNode(p.Type),
			"subject", strNode(p.Subject),
			"governance", boolNode(p.Governance),
			"inputs", seqStrings(p.Inputs),
			"basis", basis,
			"detail", strNode(p.Detail),
		))
	}
	return seq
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
			panic(fmt.Sprintf("determination: mapNode argument of unsupported type %T", kv))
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
