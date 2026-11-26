// Assessment surfaces (ECOS-F:7:1 S-1, IS-1): the evolution, maturity and
// dissonance assessment surfaces of B-11.
//
// Surface authority:
//
//	evolution   — FF-EVOLUTION-STATE records realised against the subject
//	              (IA-07 §5, §8: handlers observe, analyse, recognise,
//	              suggest; they never mutate, approve or apply);
//	maturity    — FF-MATURITY-EVIDENCE and FF-EVOLUTION-EVIDENCE records
//	              realised against the subject (IA-08 §4.2, §7.2: maturity
//	              evaluators consume evaluation evidence, not direct
//	              observation);
//	dissonance  — FF-DISSONANCE-EVIDENCE records realised against the
//	              subject (IA-08 §5.2, §5.3: dissonance is derived from
//	              evaluation evidence; independent from maturity, IA-08
//	              §5.5).
//
// Surfaces are presence-based, never numeric: Magnitude fields are free
// scalars (IA-07 §5.3 example grade), so the runtime records the observable
// basis verbatim and never grades it (IA-08 §4.4, §7.4 — the maturity axis
// remains governance-configured). A surface with no realised basis signals
// zero proposals: a lawful completed assessment, never a failure.
//
// A proposal is data awaiting governance: it carries the assessment inputs,
// the verbatim observable basis and the reasoning path as provenance —
// never a determination (ECOS-F:7:0 D-3; Assessment Never Grants, D-7).
package assessment

import (
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// Proposal type identifiers of the B-11 assessment surfaces (chartered
// proposal vocabulary; every proposal carries governance: true).
const (
	evolutionProposalType  = "EVOLUTION-ASSESSMENT-PROPOSAL"
	maturityProposalType   = "MATURITY-ASSESSMENT-PROPOSAL"
	dissonanceProposalType = "DISSONANCE-ASSESSMENT-PROPOSAL"
)

// basisFieldOrder names, per basis class, the register-declared fields whose
// stored values are carried verbatim into the proposal basis. Field names
// are register authority; a stored field absent from the record is omitted
// (never invented). Structured values are carried as their stored nodes.
var basisFieldOrder = map[string][]string{
	evolutionStateClass:     {"Usage Count", "Unique Users", "Challenge Count", "Corroboration Count"},
	evolutionEvidenceClass:  {"Reason", "Summary"},
	maturityEvidenceClass:   {"Evidence Type", "Reason", "Evaluation Window", "Observed Characteristics"},
	dissonanceEvidenceClass: {"Evidence Type", "Reason", "Evaluation Window", "Observed Conflict"},
}

// basisClassesFor returns the basis classes of one assessment kind in
// canonical enumeration order (alphabetical within the kind — the order is
// deterministic and provider-independent; the store comparator fixes the
// per-class record order).
func basisClassesFor(kind string) []string {
	switch kind {
	case "evolution":
		return []string{evolutionStateClass}
	case "maturity":
		return []string{evolutionEvidenceClass, maturityEvidenceClass}
	case "dissonance":
		return []string{dissonanceEvidenceClass}
	default:
		return nil
	}
}

// basis is the enumerated observable basis of one execution: the realised
// evidence/state records matched to the assessment subject, plus the
// per-class enumeration tallies. Enumeration is read-only; nothing here is
// cached across executions.
type basis struct {
	// records maps basis class to the subject-matched records in store
	// canonical order (the enumeration comparator order).
	records map[string][]basisRecord
	// tally maps basis class to its enumeration tallies (records
	// enumerated before subject matching, and records matched).
	tally map[string]basisTally
}

// basisTally is the per-class enumeration tally of one execution.
type basisTally struct {
	enumerated int
	matched    int
}

// basisRecord is one subject-matched basis record: its store reference and
// its decoded envelope (for verbatim basis extraction).
type basisRecord struct {
	ref store.RecordRef
	env *envelope
}

// declaredTrustContext is one enumerated FB-TRUST-POSTURE-RECORD prepared
// for consumption at use (query precedent, ECOS-F:6:3).
//
// LD-6 discipline (REGISTRY-ARCHITECTURE PL-4 M-L6; PL-0 D-L1 CLOSED): this
// type is the Declared Trust Context — the declared state a trust-posture
// record persists (its Subject and declared Trust Level). It is NOT a trust
// verdict: nothing here determines that any party is or is not trusted. It
// is an input to local evaluation, never its replacement — a Trust Decision
// exists only as the outcome of the local evaluation performed at use
// (ADR-0157 §16), evidenced by the TRUST-USE-DECISION proposal, and the
// declared level never bypasses that evaluation.
type declaredTrustContext struct {
	subject string
	level   string
	doc     []byte
}

// newBasis builds the empty basis for one execution.
func newBasis() *basis {
	return &basis{
		records: map[string][]basisRecord{},
		tally:   map[string]basisTally{},
	}
}

// assess executes the requested assessment surface over the enumerated
// basis. The surface observes, analyses and suggests (IA-07 §8.2); it
// never mutates, approves or applies (IA-07 §8.3). Trust resolution rides
// the provenance of every proposal: the runtime proposes, governance
// decides.
func (e *Executor) assess(req Request, b *basis, resolved string) []Proposal {
	switch req.Assessment {
	case "evolution":
		recs := b.records[evolutionStateClass]
		if len(recs) == 0 {
			return nil
		}
		return []Proposal{assessmentProposal(req, evolutionProposalType, recs,
			"B-11 evolution assessment observed "+itoa(len(recs))+" realised FF-EVOLUTION-STATE record(s) "+
				"against subject "+subjectLabel(req)+" (IA-07 §1.1, §8.2); the observable behavioural basis "+
				"is carried verbatim for governance review with trust resolved "+resolved+" at use. "+
				"Assessment never grants; the runtime proposes, governance decides (IA-07 §8.3).")}
	case "maturity":
		recs := make([]basisRecord, 0, len(b.records[evolutionEvidenceClass])+len(b.records[maturityEvidenceClass]))
		recs = append(recs, b.records[evolutionEvidenceClass]...)
		recs = append(recs, b.records[maturityEvidenceClass]...)
		if len(recs) == 0 {
			return nil
		}
		return []Proposal{assessmentProposal(req, maturityProposalType, recs,
			"B-11 maturity assessment observed "+itoa(len(recs))+" realised evidence record(s) "+
				"(FF-EVOLUTION-EVIDENCE, FF-MATURITY-EVIDENCE) against subject "+subjectLabel(req)+
				" (IA-08 §4, §7.2); the maturity axis remains governance-configured and the runtime "+
				"records the observable basis verbatim, never grading it (IA-08 §4.4, §7.4), with trust "+
				"resolved "+resolved+" at use. Assessment never grants; the runtime proposes, governance decides.")}
	case "dissonance":
		recs := b.records[dissonanceEvidenceClass]
		if len(recs) == 0 {
			return nil
		}
		return []Proposal{assessmentProposal(req, dissonanceProposalType, recs,
			"B-11 dissonance assessment observed "+itoa(len(recs))+" realised FF-DISSONANCE-EVIDENCE record(s) "+
				"against subject "+subjectLabel(req)+" (IA-08 §5, §7.4); dissonance is derived from evaluation "+
				"evidence and remains independent from maturity (IA-08 §5.5), with trust resolved "+resolved+
				" at use. Assessment never grants; the runtime proposes, governance decides.")}
	default:
		return nil
	}
}

// assessmentProposal builds one governance-bound assessment proposal with
// complete provenance: the assessment inputs in store canonical order and
// the verbatim observable basis per input (ECOS-F:7:0 D-3/D-7 — proposal
// provenance: origin, inputs, trust posture at use).
func assessmentProposal(req Request, ptype string, recs []basisRecord, detail string) Proposal {
	inputs := make([]string, 0, len(recs))
	basisEntries := make([]proposalBasis, 0, len(recs))
	for _, r := range recs {
		inputs = append(inputs, r.ref.String())
		basisEntries = append(basisEntries, proposalBasis{
			Ref:    r.ref.String(),
			Fields: verbatimFields(r.env),
		})
	}
	return Proposal{
		Type:       ptype,
		Subject:    subjectLabel(req),
		Governance: true,
		Inputs:     inputs,
		Basis:      basisEntries,
		Detail:     detail,
	}
}

// verbatimFields extracts the register-declared basis fields of one stored
// record from its decoded object mapping, in the class's basis field order.
// A field absent from the stored object is omitted — nothing is invented on
// the record's behalf; structured values carry their stored nodes verbatim.
func verbatimFields(env *envelope) []proposalField {
	names := basisFieldOrder[env.classType]
	if len(names) == 0 || env.object == nil {
		return nil
	}
	var out []proposalField
	for _, name := range names {
		if node, ok := objectFieldNode(env.object, name); ok {
			out = append(out, proposalField{Name: name, Node: node})
		}
	}
	return out
}

// objectFieldNode resolves one field by exact register-declared name against
// the stored object mapping, returning its value node verbatim. The last
// occurrence wins for a field name (duplicate keys are a layer-1 concern).
func objectFieldNode(object *yaml.Node, name string) (*yaml.Node, bool) {
	if object == nil || object.Kind != yaml.MappingNode {
		return nil, false
	}
	var found *yaml.Node
	for i := 0; i+1 < len(object.Content); i += 2 {
		if object.Content[i].Value == name {
			found = object.Content[i+1]
		}
	}
	return found, found != nil
}

// subjectLabel renders the assessment subject identity as a reference
// label.
func subjectLabel(req Request) string {
	return req.Subject.Class + "/" + req.Subject.ID
}
