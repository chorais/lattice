// Determination request document parsing (ECOS-F:7:2 S-1, S-3, S-4).
//
// Two closed B-11-owned runtime request surfaces:
//
//	propose (status-evolution proposal, ECOS-F:7:2 S-3/S-4; charter IS-3/IS-4):
//
//		request:
//		  id: <non-empty request identity>
//		  proposal:
//		    subject:    {target_class: <register class id>, identifier: <record identity>}
//		    transition: {to: <register-derived ladder rung>}
//		    evidence:   {target_class: <register class id>, identifier: <record identity>}
//		    record:     {id: <candidate record identity>, generated_at: <RFC3339 instant>}
//
//	determine (determination artefact, ECOS-F:7:2 S-1; charter IS-2):
//
//		request:
//		  id: <non-empty request identity>
//		  determination:
//		    proposal:        {target_class: FF-EVOLUTION-CANDIDATE, identifier: <record identity>}
//		    outcome:         <closed governance-outcome set>
//		    authority_class: <register-declared taxonomy>
//		    instrument:      <register-declared taxonomy>
//		    roles:           [<register-declared taxonomy>, ...]
//		    attribution:     {<ratified attribution name>: <actor>}
//		    audit_tier:      <register-declared taxonomy>
//		    record:          {id: <governance record identity>, act_recorded_at: <RFC3339 instant>}
//
// The key sets are closed at every level; duplicate keys are structural
// violations (detected node-faithfully: map decoding would silently drop
// them). Malformed input is ET-1 (channels "propose-request" and
// "determine-request"): the request never partially executes and no record
// is persisted under a malformed request.
//
// Authority discipline: every gate is register-derived at construction and
// fails closed —
//
//	the propose subject gate is the ratified subject-class set (the
//	register-derived FF-EVOLUTION-CANDIDATE Subject typed targets
//	intersected with the ratified single-status-surface classes,
//	determination.go header);
//	the transition gate is the register-derived ladder of the subject
//	class;
//	the evidence gate is the register-derived FF-EVOLUTION-CANDIDATE
//	Evidence typed targets;
//	the determine proposal gate is the ratified proposal class
//	FF-EVOLUTION-CANDIDATE (charter IS-2/IS-3; ACA-09 D-3);
//	the governance taxonomies (authority class, governing instrument,
//	roles, audit tier) are the register-declared FB-GOVERNANCE-RECORDS
//	enums; the governance-outcome set is the ratified determination
//	lifecycle stage-5 set (ECOS-F:7:0 D-4); attribution keys are the
//	ratified provenance-attribution name set (F:7.9).
//
// A determination request carries the governance decision as recorded
// content; it never grants authority runtime-side (Engines Propose,
// Governance Decides — the runtime records what governance decided, it
// does not decide).
package determination

import (
	"time"

	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// ET-1 structural-violation channels for determination request parsing.
const (
	etChannelPropose   = "propose-request"
	etChannelDetermine = "determine-request"
)

// proposeBodyKeys is the closed key set of the propose request body.
var proposeBodyKeys = map[string]bool{"id": true, "proposal": true}

// proposeKeys is the closed key set of the propose proposal mapping.
var proposeKeys = map[string]bool{
	"subject":    true,
	"transition": true,
	"evidence":   true,
	"record":     true,
}

// determineBodyKeys is the closed key set of the determine request body.
var determineBodyKeys = map[string]bool{"id": true, "determination": true}

// determineKeys is the closed key set of the determine determination mapping.
var determineKeys = map[string]bool{
	"proposal":        true,
	"outcome":         true,
	"authority_class": true,
	"instrument":      true,
	"roles":           true,
	"attribution":     true,
	"audit_tier":      true,
	"record":          true,
}

// Subject is one record reference carried in a determination request: a
// register class plus record identity.
type Subject struct {
	// Class is the referenced record class (register-ratified, gate-checked).
	Class string
	// ID is the referenced record identity.
	ID string
}

// ProposeRequest is one parsed status-evolution proposal request
// (ECOS-F:7:2 S-3/S-4).
type ProposeRequest struct {
	// ID is the request identity; it echoes deterministically into the
	// outcome for auditability.
	ID string
	// Subject is the proposal target identity (realised record whose
	// register-declared status surface evolves).
	Subject Subject
	// TransitionTo is the proposed ladder rung (register-derived enum
	// member; membership is gate-checked at parse).
	TransitionTo string
	// Evidence is the realised FF-EVOLUTION-EVIDENCE basis of the proposal.
	Evidence Subject
	// RecordID is the identity of the persisted FF-EVOLUTION-CANDIDATE
	// record (the proposal artefact; re-execution collides fail-closed).
	RecordID string
	// GeneratedAt is the caller-supplied instant of the proposal (never
	// wall-clock; determinism posture).
	GeneratedAt string
}

// DetermineRequest is one parsed determination request (ECOS-F:7:2 S-1).
type DetermineRequest struct {
	// ID is the request identity.
	ID string
	// Proposal is the realised FF-EVOLUTION-CANDIDATE the determination
	// dispositions (charter IS-2/IS-3; ACA-09 D-3).
	Proposal Subject
	// Outcome is the governance decision carried as recorded content
	// (closed set; ECOS-F:7:0 D-4 stage 5). The runtime records it; it
	// never decides it.
	Outcome string
	// AuthorityClass / Instrument / Roles / AuditTier are the
	// register-declared FB-GOVERNANCE-RECORDS taxonomies transcribed
	// verbatim (INV-3 closed taxonomies).
	AuthorityClass string
	Instrument     string
	Roles          []string
	AuditTier      string
	// Attribution is the ratified provenance-attribution set (F:7.9);
	// provenance is never an authority grant (INV-5).
	Attribution map[string]string
	// RecordID is the identity of the persisted FB-GOVERNANCE-RECORDS
	// record (re-execution collides fail-closed).
	RecordID string
	// ActRecordedAt is the caller-supplied instant of the recorded act.
	ActRecordedAt string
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
		if key.Value != "target_class" && key.Value != "identifier" {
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

// transitionTo parses the closed {to} transition mapping.
func transitionTo(node *yaml.Node, channel, what string) (string, error) {
	seen := map[string]bool{}
	var to string
	for i := 0; i+1 < len(node.Content); i += 2 {
		key, value := node.Content[i], node.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return "", store.ET1(channel, "E-ENVELOPE", what,
				what+" keys must be non-empty scalars")
		}
		if seen[key.Value] {
			return "", store.ET1(channel, "E-DUPLICATE-KEY", key.Value,
				what+" key "+key.Value+" appears more than once")
		}
		seen[key.Value] = true
		if key.Value != "to" {
			return "", store.ET1(channel, "E-UNKNOWN-FIELD", key.Value,
				what+" key "+key.Value+" is outside the closed transition key set to")
		}
		if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
			return "", store.ET1(channel, "E-MISSING-REQUIRED", "to",
				what+" to must be a non-empty scalar")
		}
		to = value.Value
	}
	if to == "" {
		return "", store.ET1(channel, "E-MISSING-REQUIRED", "to", what+" to absent")
	}
	return to, nil
}

// recordMapping parses the closed record mapping of a request: the record
// identity and one RFC3339 instant under the given instant key
// (generated_at / act_recorded_at). No wall-clock instant ever enters a
// determination record (determinism posture).
func recordMapping(node *yaml.Node, channel, what, instantKey string) (id, instant string, err error) {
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
		if key.Value != "id" && key.Value != instantKey {
			return "", "", store.ET1(channel, "E-UNKNOWN-FIELD", key.Value,
				what+" key "+key.Value+" is outside the closed record key set id/"+instantKey)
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
		case instantKey:
			if _, err := time.Parse(time.RFC3339, value.Value); err != nil {
				return "", "", store.ET1(channel, "E-MALFORMED-VALUE", instantKey,
					what+" "+instantKey+" is not a valid RFC3339 instant: "+value.Value)
			}
			instant = value.Value
		}
	}
	if id == "" {
		return "", "", store.ET1(channel, "E-MISSING-REQUIRED", "id", what+" id absent")
	}
	if instant == "" {
		return "", "", store.ET1(channel, "E-MISSING-REQUIRED", instantKey, what+" "+instantKey+" absent")
	}
	return id, instant, nil
}

// isAttributionKey reports whether one attribution name is a member of the
// ratified provenance-attribution name set (F:7.9).
func isAttributionKey(key string) bool {
	for _, a := range attributionKeys {
		if a == key {
			return true
		}
	}
	return false
}

// parse parses and validates one propose request document. Every gate is
// register-derived at construction; a request outside the ratified sets
// fails closed.
func (e *ProposeExecutor) parse(payload []byte) (ProposeRequest, error) {
	body, err := requestRoot(payload, etChannelPropose, "propose request")
	if err != nil {
		return ProposeRequest{}, err
	}
	req := ProposeRequest{}
	seen := map[string]bool{}
	var proposalNode *yaml.Node
	for i := 0; i+1 < len(body.Content); i += 2 {
		key, value := body.Content[i], body.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return ProposeRequest{}, store.ET1(etChannelPropose, "E-ENVELOPE", "request",
				"propose request keys must be non-empty scalars")
		}
		if seen[key.Value] {
			return ProposeRequest{}, store.ET1(etChannelPropose, "E-DUPLICATE-KEY", key.Value,
				"propose request key "+key.Value+" appears more than once")
		}
		seen[key.Value] = true
		if !proposeBodyKeys[key.Value] {
			return ProposeRequest{}, store.ET1(etChannelPropose, "E-UNKNOWN-FIELD", key.Value,
				"propose request key "+key.Value+" is outside the closed propose request key set "+
					"id/proposal (ECOS-F:7:2 S-3/S-4)")
		}
		switch key.Value {
		case "id":
			if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
				return ProposeRequest{}, store.ET1(etChannelPropose, "E-MISSING-REQUIRED", "id",
					"propose request id must be a non-empty scalar")
			}
			if store.ContainsUnsafeComponent(value.Value) {
				return ProposeRequest{}, store.ET1(etChannelPropose, "E-MALFORMED-VALUE", "id",
					"propose request id contains an unsafe component: "+value.Value)
			}
			req.ID = value.Value
		case "proposal":
			if value.Kind != yaml.MappingNode {
				return ProposeRequest{}, store.ET1(etChannelPropose, "E-ENVELOPE", "proposal",
					"propose request proposal must be a mapping")
			}
			proposalNode = value
		}
	}
	if req.ID == "" {
		return ProposeRequest{}, store.ET1(etChannelPropose, "E-MISSING-REQUIRED", "id",
			"propose request id absent")
	}
	if proposalNode == nil {
		return ProposeRequest{}, store.ET1(etChannelPropose, "E-MISSING-REQUIRED", "proposal",
			"propose request proposal absent")
	}

	// Closed proposal mapping keys: subject / transition / evidence / record.
	seenProposal := map[string]bool{}
	var subjectNode, transitionNode, evidenceNode, recordNode *yaml.Node
	for i := 0; i+1 < len(proposalNode.Content); i += 2 {
		key, value := proposalNode.Content[i], proposalNode.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return ProposeRequest{}, store.ET1(etChannelPropose, "E-ENVELOPE", "proposal",
				"propose proposal keys must be non-empty scalars")
		}
		if seenProposal[key.Value] {
			return ProposeRequest{}, store.ET1(etChannelPropose, "E-DUPLICATE-KEY", key.Value,
				"propose proposal key "+key.Value+" appears more than once")
		}
		seenProposal[key.Value] = true
		if !proposeKeys[key.Value] {
			return ProposeRequest{}, store.ET1(etChannelPropose, "E-UNKNOWN-FIELD", key.Value,
				"propose proposal key "+key.Value+" is outside the closed proposal key set "+
					"subject/transition/evidence/record (ECOS-F:7:2 S-3/S-4)")
		}
		if value.Kind != yaml.MappingNode {
			return ProposeRequest{}, store.ET1(etChannelPropose, "E-ENVELOPE", key.Value,
				"propose proposal "+key.Value+" must be a mapping")
		}
		switch key.Value {
		case "subject":
			subjectNode = value
		case "transition":
			transitionNode = value
		case "evidence":
			evidenceNode = value
		case "record":
			recordNode = value
		}
	}
	for name, node := range map[string]*yaml.Node{
		"subject": subjectNode, "transition": transitionNode,
		"evidence": evidenceNode, "record": recordNode,
	} {
		if node == nil {
			return ProposeRequest{}, store.ET1(etChannelPropose, "E-MISSING-REQUIRED", name,
				"propose proposal "+name+" absent")
		}
	}

	// Subject gate: the ratified subject-class set (determination.go header).
	subject, err := refMapping(subjectNode, etChannelPropose, "propose subject")
	if err != nil {
		return ProposeRequest{}, err
	}
	if !e.subjectClasses[subject.Class] {
		return ProposeRequest{}, store.ET1(etChannelPropose, "E-REF-TYPING", "target_class",
			"propose subject class "+subject.Class+" is outside the ratified subject set "+
				"(the register-derived FF-EVOLUTION-CANDIDATE Subject typed targets intersected with "+
				"the ratified single-status-surface classes; ADR-0115 F1-D5; ADR-0118 D-8)")
	}

	// Transition gate: the register-derived ladder of the subject class.
	to, err := transitionTo(transitionNode, etChannelPropose, "propose transition")
	if err != nil {
		return ProposeRequest{}, err
	}
	rungs := e.rungs[subject.Class]
	if rungs.rank(to) < 0 {
		return ProposeRequest{}, store.ET1(etChannelPropose, "E-ENUM-MEMBERSHIP", "to",
			"propose transition to "+to+" is outside the register-derived "+rungs.field+
				" ladder of "+subject.Class+" (the register-declared enum in register order)")
	}

	// Evidence gate: the register-derived FF-EVOLUTION-CANDIDATE Evidence
	// typed targets.
	evidence, err := refMapping(evidenceNode, etChannelPropose, "propose evidence")
	if err != nil {
		return ProposeRequest{}, err
	}
	if !e.evidenceClasses[evidence.Class] {
		return ProposeRequest{}, store.ET1(etChannelPropose, "E-REF-TYPING", "target_class",
			"propose evidence class "+evidence.Class+" is outside the register-derived "+
				candidateClass+" Evidence typed targets")
	}

	// Record mapping: candidate identity + caller-supplied instant.
	recordID, generatedAt, err := recordMapping(recordNode, etChannelPropose, "propose record", "generated_at")
	if err != nil {
		return ProposeRequest{}, err
	}

	req.Subject = subject
	req.TransitionTo = to
	req.Evidence = evidence
	req.RecordID = recordID
	req.GeneratedAt = generatedAt
	return req, nil
}

// parse parses and validates one determine request document. Every gate is
// register-derived at construction; a request outside the ratified sets
// fails closed.
func (e *DetermineExecutor) parse(payload []byte) (DetermineRequest, error) {
	body, err := requestRoot(payload, etChannelDetermine, "determine request")
	if err != nil {
		return DetermineRequest{}, err
	}
	req := DetermineRequest{}
	seen := map[string]bool{}
	var determinationNode *yaml.Node
	for i := 0; i+1 < len(body.Content); i += 2 {
		key, value := body.Content[i], body.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENVELOPE", "request",
				"determine request keys must be non-empty scalars")
		}
		if seen[key.Value] {
			return DetermineRequest{}, store.ET1(etChannelDetermine, "E-DUPLICATE-KEY", key.Value,
				"determine request key "+key.Value+" appears more than once")
		}
		seen[key.Value] = true
		if !determineBodyKeys[key.Value] {
			return DetermineRequest{}, store.ET1(etChannelDetermine, "E-UNKNOWN-FIELD", key.Value,
				"determine request key "+key.Value+" is outside the closed determine request key set "+
					"id/determination (ECOS-F:7:2 S-1)")
		}
		switch key.Value {
		case "id":
			if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
				return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", "id",
					"determine request id must be a non-empty scalar")
			}
			if store.ContainsUnsafeComponent(value.Value) {
				return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MALFORMED-VALUE", "id",
					"determine request id contains an unsafe component: "+value.Value)
			}
			req.ID = value.Value
		case "determination":
			if value.Kind != yaml.MappingNode {
				return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENVELOPE", "determination",
					"determine request determination must be a mapping")
			}
			determinationNode = value
		}
	}
	if req.ID == "" {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", "id",
			"determine request id absent")
	}
	if determinationNode == nil {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", "determination",
			"determine request determination absent")
	}

	// Closed determination mapping keys.
	seenDet := map[string]bool{}
	var proposalNode, attributionNode, recordNode *yaml.Node
	scalars := map[string]string{}
	for i := 0; i+1 < len(determinationNode.Content); i += 2 {
		key, value := determinationNode.Content[i], determinationNode.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENVELOPE", "determination",
				"determine determination keys must be non-empty scalars")
		}
		if seenDet[key.Value] {
			return DetermineRequest{}, store.ET1(etChannelDetermine, "E-DUPLICATE-KEY", key.Value,
				"determine determination key "+key.Value+" appears more than once")
		}
		seenDet[key.Value] = true
		if !determineKeys[key.Value] {
			return DetermineRequest{}, store.ET1(etChannelDetermine, "E-UNKNOWN-FIELD", key.Value,
				"determine determination key "+key.Value+" is outside the closed determination key set "+
					"proposal/outcome/authority_class/instrument/roles/attribution/audit_tier/record (ECOS-F:7:2 S-1)")
		}
		switch key.Value {
		case "proposal":
			if value.Kind != yaml.MappingNode {
				return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENVELOPE", "proposal",
					"determine proposal must be a mapping")
			}
			proposalNode = value
		case "attribution":
			if value.Kind != yaml.MappingNode {
				return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENVELOPE", "attribution",
					"determine attribution must be a mapping")
			}
			attributionNode = value
		case "record":
			if value.Kind != yaml.MappingNode {
				return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENVELOPE", "record",
					"determine record must be a mapping")
			}
			recordNode = value
		case "roles":
			if value.Kind != yaml.SequenceNode {
				return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENVELOPE", "roles",
					"determine roles must be a sequence")
			}
			for _, el := range value.Content {
				if el.Kind != yaml.ScalarNode || el.Tag == "!!null" || el.Value == "" {
					return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MALFORMED-VALUE", "roles",
						"determine roles entries must be non-empty scalars")
				}
				if !member(el.Value, e.roles) {
					return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENUM-MEMBERSHIP", "roles",
						"determine role "+el.Value+" is outside the register-declared "+
							governanceClass+" Roles taxonomy (INV-3 closed taxonomies)")
				}
				req.Roles = append(req.Roles, el.Value)
			}
		default:
			if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
				return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", key.Value,
					"determine "+key.Value+" must be a non-empty scalar")
			}
			scalars[key.Value] = value.Value
		}
	}

	// Proposal gate: the ratified proposal-plane class (charter IS-2/IS-3;
	// ACA-09 D-3).
	if proposalNode == nil {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", "proposal",
			"determine proposal absent")
	}
	proposal, err := refMapping(proposalNode, etChannelDetermine, "determine proposal")
	if err != nil {
		return DetermineRequest{}, err
	}
	if proposal.Class != e.proposalClass {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-REF-TYPING", "target_class",
			"determine proposal class "+proposal.Class+" is outside the ratified proposal-plane class "+
				e.proposalClass+" (charter IS-2/IS-3; ACA-09 D-3)")
	}

	// Governance-outcome gate: the closed determination-lifecycle stage-5 set
	// (ECOS-F:7:0 D-4). The outcome is recorded content, never a grant.
	outcome, ok := scalars["outcome"]
	if !ok {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", "outcome",
			"determine outcome absent")
	}
	if !determinationOutcomes[outcome] {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENUM-MEMBERSHIP", "outcome",
			"determine outcome "+outcome+" is outside the closed governance-outcome set "+
				"accepted/rejected/amended/deferred (ECOS-F:7:0 D-4)")
	}

	// Governance taxonomy gates: the register-declared FB-GOVERNANCE-RECORDS
	// enums (INV-3 closed taxonomies).
	authorityClass, ok := scalars["authority_class"]
	if !ok {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", "authority_class",
			"determine authority_class absent")
	}
	if !member(authorityClass, e.authorityClasses) {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENUM-MEMBERSHIP", "authority_class",
			"determine authority_class "+authorityClass+" is outside the register-declared "+
				governanceClass+" Authority Class taxonomy (INV-3 closed taxonomies)")
	}
	instrument, ok := scalars["instrument"]
	if !ok {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", "instrument",
			"determine instrument absent")
	}
	if !member(instrument, e.instruments) {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENUM-MEMBERSHIP", "instrument",
			"determine instrument "+instrument+" is outside the register-declared "+
				governanceClass+" Governing Instrument taxonomy (INV-3 closed taxonomies)")
	}
	auditTier, ok := scalars["audit_tier"]
	if !ok {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", "audit_tier",
			"determine audit_tier absent")
	}
	if !member(auditTier, e.auditTiers) {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENUM-MEMBERSHIP", "audit_tier",
			"determine audit_tier "+auditTier+" is outside the register-declared "+
				governanceClass+" Audit Tier taxonomy (INV-3 closed taxonomies)")
	}

	// Attribution gate: the ratified provenance-attribution name set (F:7.9);
	// at least one entry is required. Provenance is never an authority grant
	// (INV-5).
	if attributionNode == nil {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", "attribution",
			"determine attribution absent")
	}
	attribution := map[string]string{}
	for i := 0; i+1 < len(attributionNode.Content); i += 2 {
		key, value := attributionNode.Content[i], attributionNode.Content[i+1]
		if key.Kind != yaml.ScalarNode || key.Value == "" {
			return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENVELOPE", "attribution",
				"determine attribution keys must be non-empty scalars")
		}
		if !isAttributionKey(key.Value) {
			return DetermineRequest{}, store.ET1(etChannelDetermine, "E-ENUM-MEMBERSHIP", "attribution",
				"determine attribution name "+key.Value+" is outside the ratified "+
					"provenance-attribution name set (F:7.9)")
		}
		if value.Kind != yaml.ScalarNode || value.Tag == "!!null" || value.Value == "" {
			return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MALFORMED-VALUE", "attribution",
				"determine attribution value for "+key.Value+" must be a non-empty scalar")
		}
		if _, dup := attribution[key.Value]; dup {
			return DetermineRequest{}, store.ET1(etChannelDetermine, "E-DUPLICATE-KEY", key.Value,
				"determine attribution name "+key.Value+" appears more than once")
		}
		attribution[key.Value] = value.Value
	}
	if len(attribution) == 0 {
		return DetermineRequest{}, store.ET1(etChannelDetermine, "E-MISSING-REQUIRED", "attribution",
			"determine attribution must carry at least one ratified entry")
	}

	// Record mapping: governance record identity + caller-supplied instant.
	recordID, actRecordedAt, err := recordMapping(recordNode, etChannelDetermine, "determine record", "act_recorded_at")
	if err != nil {
		return DetermineRequest{}, err
	}

	if req.Roles == nil {
		req.Roles = []string{}
	}
	req.Proposal = proposal
	req.Outcome = outcome
	req.AuthorityClass = authorityClass
	req.Instrument = instrument
	req.AuditTier = auditTier
	req.Attribution = attribution
	req.RecordID = recordID
	req.ActRecordedAt = actRecordedAt
	return req, nil
}

// member reports whether one value is a member of a closed register-derived
// taxonomy.
func member(value string, set []string) bool {
	for _, v := range set {
		if v == value {
			return true
		}
	}
	return false
}
