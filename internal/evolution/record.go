// Re-evaluation foundation record construction (ECOS-F:7:3 S-4/S-5/S-6):
// the persisted FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-RECORDS trigger-event
// artefact.
//
// The document is marshalled from this package's own ordered structure —
// never the generated Go type — because the record surface is a
// deterministic, key-ordered contract document whose field order follows
// the register (Id, Record Class, Trigger Class, Reassessed Units, Review
// Passes Executed, Outcome Class, Produced State, Provenance, Recorded At,
// Metadata).
//
// Only trigger-event records are persisted (ECOS-F:7:3 E-10): the outcome
// family and the lifecycle stage are deferred to ECOS-F:9, and the
// provenance carries re_evaluation_executed: false verbatim.
//
// Layer-1 divergence disclosure: the register value_rule for Outcome Class
// says it "may be empty on trigger-event records", but the generated
// contract-layer validator requires every declared field to be present and
// non-empty for closed-enum fields (verified against the generated layer),
// so the empty posture is not expressible at admission. The record carries
// the closed process outcome "Governance Review" — a process outcome that
// decides nothing (ADR-0132 INV-2) — and never an epistemic outcome
// (Accepted, Enriched, Contradictory are epistemic outcomes and would be
// authority acts; ECOS-F:7:3 E-1). The divergence is disclosed in the
// execution record.
//
// No timestamp enters the record unless the request supplied it: the
// Recorded At instant is caller-supplied, so identical executions over
// identical estates render byte-identical documents across every certified
// provider (cross-provider byte determinism). Reassessed Units is typed
// FA-ASSERTION by the register: an assertion subject is recorded as the one
// reassessed unit; a relationship subject is recorded through provenance
// (the typed edge is register authority, ADR-0132 D-3/D-9).
package evolution

import (
	"bytes"

	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// recordRefNode is one typed reference in a foundation record surface.
type recordRefNode struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
}

// fdProvenance is the Provenance surface of the trigger-event record: the
// full lineage of the assembled re-evaluation inputs (ECOS-F:7:3 S-5). The
// mapping is never empty and its key order is fixed by the struct
// definition.
type fdProvenance struct {
	Discipline string `yaml:"discipline"`
	Authority  string `yaml:"authority"`
	Trust      string `yaml:"trust"`
	Visibility string `yaml:"visibility"`
	// RegisterRevision is the authoritative register revision the record
	// was produced under.
	RegisterRevision int `yaml:"register_revision"`
	// Trigger is the register-declared closed trigger class.
	Trigger string `yaml:"trigger"`
	// Candidate / Subject / Evidence are the realised input references.
	Candidate string `yaml:"candidate"`
	Subject   string `yaml:"subject"`
	Evidence  string `yaml:"evidence"`
	// Status observation: the register-declared status field, the stored
	// value, the candidate's proposed value and the ladder direction.
	StatusField    string `yaml:"status_field"`
	StatusStored   string `yaml:"status_stored"`
	StatusProposed string `yaml:"status_proposed"`
	// StatusDirection is the candidate's proposed direction verbatim.
	StatusDirection string `yaml:"status_direction"`
	// Determination linkage (S-3): the governance-record references whose
	// recorded act proposal equals the candidate reference, in canonical
	// enumeration order, with their recorded decisions.
	DeterminationRefs      []string `yaml:"determination_refs"`
	DeterminationDecisions []string `yaml:"determination_decisions"`
	// Assessment integration (S-2): the certified B-11 surface, the digest
	// and proposal count of the assessment outcome, and the trust level the
	// assessment resolved at use. The assessment request identity never
	// enters the record — reproduction records must stay byte-identical.
	AssessmentSurface       string `yaml:"assessment_surface"`
	AssessmentDigest        string `yaml:"assessment_digest"`
	AssessmentProposals     int    `yaml:"assessment_proposals"`
	AssessmentTrustResolved string `yaml:"assessment_trust_resolved"`
	// ReEvaluationExecuted is always false: the lifecycle stage is deferred
	// to ECOS-F:9 (ECOS-F:7:3 E-10).
	ReEvaluationExecuted bool `yaml:"re_evaluation_executed"`
}

// fdRecordObject is the `object` mapping of the
// FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-RECORDS trigger-event record (field
// order follows the register class declaration).
type fdRecordObject struct {
	Id string `yaml:"Id"`
	// RecordClass is the closed record-family discriminator: Trigger Event.
	RecordClass string `yaml:"Record Class"`
	// TriggerClass is the register-declared closed trigger class.
	TriggerClass string `yaml:"Trigger Class"`
	// ReassessedUnits is the typed FA-ASSERTION unit set: one unit for an
	// assertion subject; empty for a relationship subject (recorded through
	// provenance).
	ReassessedUnits []recordRefNode `yaml:"Reassessed Units"`
	// ReviewPassesExecuted is always empty on trigger-event records: no
	// pass has executed — the lifecycle stage is deferred to ECOS-F:9
	// (ECOS-F:7:3 E-10; ADR-0132 INV-3 — passes are never outcomes).
	ReviewPassesExecuted []fdPassEntry `yaml:"Review Passes Executed"`
	// OutcomeClass carries the closed process outcome Governance Review
	// (INV-2: decides nothing; INV-6: carries no authority).
	OutcomeClass string `yaml:"Outcome Class"`
	// ProducedState is always empty: the runtime produced no state change —
	// it assembled inputs and recorded the trigger event (ECOS-F:7:3 E-1).
	ProducedState map[string]string `yaml:"Produced State"`
	Provenance    fdProvenance      `yaml:"Provenance"`
	// RecordedAt is the caller-supplied instant of the trigger event.
	RecordedAt string            `yaml:"Recorded At"`
	Metadata   map[string]string `yaml:"Metadata"`
}

// fdPassEntry is one review-pass element. Sequence elements must be
// mappings at the contract layer; the sequence stays empty on trigger-event
// records, so the entry type exists only to keep the surface mapping-typed
// should a future authority act ever record passes.
type fdPassEntry struct {
	Pass string `yaml:"pass"`
}

// recordEnvelope is the WP-04 interchange envelope of a foundation record.
type recordEnvelope struct {
	Revision int    `yaml:"revision"`
	Type     string `yaml:"type"`
	Object   any    `yaml:"object"`
}

// buildTriggerEventRecord renders the persisted
// FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-RECORDS trigger-event record for one
// foundation execution (ECOS-F:7:3 S-4/S-5/S-6). The record is a lineage
// artefact: it records the assembled inputs and grants nothing (INV-6).
func buildTriggerEventRecord(
	req FoundationRequest,
	candidateRef, subjectRef, evidenceRef store.RecordRef,
	statusField, stored, proposed, direction string,
	detRefs, detDecisions []string,
	digest string,
	assessProposals int,
	assessTrust string,
	visibilityText string,
) ([]byte, error) {
	units := []recordRefNode{}
	if subjectRef.Class == "FA-ASSERTION" {
		units = append(units, recordRefNode{TargetClass: subjectRef.Class, Identifier: subjectRef.ID})
	}
	obj := &fdRecordObject{
		Id:                   req.RecordID,
		RecordClass:          fdRecordClassTriggerEvent,
		TriggerClass:         req.Trigger,
		ReassessedUnits:      units,
		ReviewPassesExecuted: []fdPassEntry{},
		OutcomeClass:         fdOutcomeGovernanceReview,
		ProducedState:        map[string]string{},
		Provenance: fdProvenance{
			Discipline:              foundationDiscipline,
			Authority:               authorityDiscipline,
			Trust:                   trustDiscipline,
			Visibility:              visibilityText,
			RegisterRevision:        RegisterRevision,
			Trigger:                 req.Trigger,
			Candidate:               candidateRef.String(),
			Subject:                 subjectRef.String(),
			Evidence:                evidenceRef.String(),
			StatusField:             statusField,
			StatusStored:            stored,
			StatusProposed:          proposed,
			StatusDirection:         direction,
			DeterminationRefs:       detRefs,
			DeterminationDecisions:  detDecisions,
			AssessmentSurface:       assessmentSurface,
			AssessmentDigest:        digest,
			AssessmentProposals:     assessProposals,
			AssessmentTrustResolved: assessTrust,
			ReEvaluationExecuted:    false,
		},
		RecordedAt: req.RecordedAt,
		Metadata:   map[string]string{},
	}
	return marshalRecord(recordEnvelope{Revision: RegisterRevision, Type: fdClass, Object: obj})
}

// marshalRecord renders the record envelope as deterministic YAML (two-space
// indent, fixed key order from the struct definitions; empty sequences
// render as [] and empty mappings as {}).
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
