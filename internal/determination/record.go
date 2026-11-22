// Determination record construction (ECOS-F:7:2 S-1, S-3): the persisted
// FF-EVOLUTION-CANDIDATE and FB-GOVERNANCE-RECORDS artefacts.
//
// The documents are marshalled from this package's own ordered structures —
// never the generated Go type — because the record surfaces are
// deterministic, key-ordered contract documents whose field order follows
// the register (Id, Subject, Change Type, Evidence, Suggested Change,
// Generated At, Metadata; Id, Governance Act, Authority Class, Governing
// Instrument, Roles, Attribution, Audit Tier, Act Recorded At, Metadata).
//
// No timestamp enters any record unless the request supplied it: all
// instants are caller-supplied, so identical executions over identical
// estates render byte-identical documents across every certified provider
// (cross-provider byte determinism). The governance record is clerical:
// it records the governance act and never mutates the proposal or subject
// (ECOS-F:7:0 D-4 stage 6; FB-GOVERNANCE-RECORDS INV-4) — the runtime
// records what governance decided, it does not decide.
package determination

import (
	"bytes"

	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// recordRefNode is one typed reference in a determination record surface.
type recordRefNode struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
}

// suggestedChange is the Suggested Change surface of a candidate record:
// the register-declared status field, the stored rung, the proposed rung
// and the ladder direction.
type suggestedChange struct {
	Field     string `yaml:"field"`
	From      string `yaml:"from"`
	To        string `yaml:"to"`
	Direction string `yaml:"direction"`
}

// candidateObject is the `object` mapping of the FF-EVOLUTION-CANDIDATE
// record (field order follows the register class declaration).
type candidateObject struct {
	Id              string            `yaml:"Id"`
	Subject         recordRefNode     `yaml:"Subject"`
	ChangeType      string            `yaml:"Change Type"`
	Evidence        recordRefNode     `yaml:"Evidence"`
	SuggestedChange *suggestedChange  `yaml:"Suggested Change"`
	GeneratedAt     string            `yaml:"Generated At"`
	Metadata        map[string]string `yaml:"Metadata"`
}

// roleEntry is one transcribed role of a governance record. The register
// declares Roles as a Sequence of ClosedEnumValue identifiers, and the
// contract layer requires sequence elements to be mappings; the transcription
// renders each ratified role identifier as the deterministic single-key
// mapping {role: <identifier>}. Role membership is enforced at request parse
// against the register-declared taxonomy (INV-3); the record carries it
// verbatim.
type roleEntry struct {
	Role string `yaml:"role"`
}

// governanceAct is the Governance Act surface of a governance record.
type governanceAct struct {
	Proposal      string `yaml:"proposal"`
	Subject       string `yaml:"subject"`
	Decision      string `yaml:"decision"`
	TrustResolved string `yaml:"trust_resolved"`
}

// governanceObject is the `object` mapping of the FB-GOVERNANCE-RECORDS
// record (field order follows the register class declaration).
type governanceObject struct {
	Id                  string            `yaml:"Id"`
	GovernanceAct       *governanceAct    `yaml:"Governance Act"`
	AuthorityClass      string            `yaml:"Authority Class"`
	GoverningInstrument string            `yaml:"Governing Instrument"`
	Roles               []roleEntry       `yaml:"Roles"`
	Attribution         map[string]string `yaml:"Attribution"`
	AuditTier           string            `yaml:"Audit Tier"`
	ActRecordedAt       string            `yaml:"Act Recorded At"`
	Metadata            map[string]string `yaml:"Metadata"`
}

// recordEnvelope is the WP-04 interchange envelope of a determination record.
type recordEnvelope struct {
	Revision int    `yaml:"revision"`
	Type     string `yaml:"type"`
	Object   any    `yaml:"object"`
}

// buildCandidateDocument renders the persisted FF-EVOLUTION-CANDIDATE record
// for one status-evolution proposal (ECOS-F:7:2 S-3, charter IS-4). The
// record is a proposal artefact: it records the proposed change and never
// advances the subject's stored status surface (no runtime mutation of
// records, ECOS-F:7:2 E-3/E-4).
func buildCandidateDocument(req ProposeRequest, field, from, to, direction string) ([]byte, error) {
	obj := &candidateObject{
		Id:         req.RecordID,
		Subject:    recordRefNode{TargetClass: req.Subject.Class, Identifier: req.Subject.ID},
		ChangeType: "StatusEvolution",
		Evidence:   recordRefNode{TargetClass: req.Evidence.Class, Identifier: req.Evidence.ID},
		SuggestedChange: &suggestedChange{
			Field:     field,
			From:      from,
			To:        to,
			Direction: direction,
		},
		GeneratedAt: req.GeneratedAt,
		Metadata:    map[string]string{},
	}
	return marshalRecord(recordEnvelope{Revision: RegisterRevision, Type: candidateClass, Object: obj})
}

// buildGovernanceDocument renders the persisted FB-GOVERNANCE-RECORDS record
// for one determination request (ECOS-F:7:2 S-1, charter IS-2). The
// governance decision arrives in the request as recorded content and is
// transcribed verbatim; the runtime grants nothing (Engines Propose,
// Governance Decides).
func buildGovernanceDocument(req DetermineRequest, proposal, subject store.RecordRef, trustResolved string) ([]byte, error) {
	roles := make([]roleEntry, 0, len(req.Roles))
	for _, r := range req.Roles {
		roles = append(roles, roleEntry{Role: r})
	}
	obj := &governanceObject{
		Id: req.RecordID,
		GovernanceAct: &governanceAct{
			Proposal:      proposal.String(),
			Subject:       subject.String(),
			Decision:      req.Outcome,
			TrustResolved: trustResolved,
		},
		AuthorityClass:      req.AuthorityClass,
		GoverningInstrument: req.Instrument,
		Roles:               roles,
		Attribution:         req.Attribution,
		AuditTier:           req.AuditTier,
		ActRecordedAt:       req.ActRecordedAt,
		Metadata:            map[string]string{},
	}
	return marshalRecord(recordEnvelope{Revision: RegisterRevision, Type: governanceClass, Object: obj})
}

// marshalRecord renders the record envelope as deterministic YAML (two-space
// indent, fixed key order from the struct definitions; attribution map keys
// render in yaml.v3 sorted-map order).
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
