// Foundation runtime unit tests (ECOS-F:7:3): the re-evaluation foundation
// surface over the filesystem provider — positive assertion and relationship
// paths, persisted FD trigger-event record verification, governance linkage,
// content-free denials, closed-key and register-derived gate enforcement,
// determinism and fail-closed re-execution collisions, trust consumption and
// the no-cache discipline, and the zero grant-path verification.
package evolution

import (
	"bytes"
	"errors"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/determination"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

const fixturesDir = "../../tests/fixtures/generated"

// --- helpers ---------------------------------------------------------------

// newTestStore opens a fresh filesystem provider.
func newTestStore(t *testing.T) store.Store {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return st
}

// newFoundationExecutor builds the foundation executor or fails the test.
func newFoundationExecutor(t *testing.T) *FoundationExecutor {
	t.Helper()
	e, err := NewFoundationExecutor()
	if err != nil {
		t.Fatalf("new foundation executor: %v", err)
	}
	return e
}

// newProposeExecutor builds the certified ECOS-F:7:2 propose executor (the
// candidate production surface the foundation consumes).
func newProposeExecutor(t *testing.T) *determination.ProposeExecutor {
	t.Helper()
	e, err := determination.NewProposeExecutor()
	if err != nil {
		t.Fatalf("new propose executor: %v", err)
	}
	return e
}

// newDetermineExecutor builds the certified ECOS-F:7:2 determine executor
// (the governance transcription surface whose records the foundation links).
func newDetermineExecutor(t *testing.T) *determination.DetermineExecutor {
	t.Helper()
	e, err := determination.NewDetermineExecutor()
	if err != nil {
		t.Fatalf("new determine executor: %v", err)
	}
	return e
}

func readFixture(t *testing.T, file string) []byte {
	t.Helper()
	doc, err := os.ReadFile(fixturesDir + "/" + file)
	if err != nil {
		t.Fatalf("read fixture %s: %v", file, err)
	}
	return doc
}

// seedFixture persists one generated fixture document.
func seedFixture(t *testing.T, st store.Store, file string) store.RecordRef {
	t.Helper()
	ref, err := st.Persist(readFixture(t, file))
	if err != nil {
		t.Fatalf("seed %s: %v", file, err)
	}
	return ref
}

// seedDoc persists one crafted document.
func seedDoc(t *testing.T, st store.Store, doc []byte) store.RecordRef {
	t.Helper()
	ref, err := st.Persist(doc)
	if err != nil {
		t.Fatalf("seed crafted document: %v", err)
	}
	return ref
}

// replace applies one verbatim string replacement, failing the test when
// the needle is absent (mutation helpers must never silently no-op).
func replace(t *testing.T, doc []byte, old, new string) []byte {
	t.Helper()
	s := string(doc)
	if !strings.Contains(s, old) {
		t.Fatalf("mutation helper: needle not found in document: %q", old)
	}
	return []byte(strings.Replace(s, old, new, 1))
}

// foundationOutcomeOf decodes a foundation outcome payload.
func foundationOutcomeOf(t *testing.T, payload []byte) outcomeDoc {
	t.Helper()
	var o outcomeDoc
	if err := yaml.Unmarshal(payload, &o); err != nil {
		t.Fatalf("decode foundation outcome: %v", err)
	}
	return o
}

// requireET1Rule asserts an ET-1 structural violation carrying the given
// contract rule.
func requireET1Rule(t *testing.T, err error, rule string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected ET-1 %s violation, got success", rule)
	}
	var se *store.Error
	if !errors.As(err, &se) || se.Class != store.ClassET1Structural {
		t.Fatalf("expected ET-1 %s violation, got: %v", rule, err)
	}
	if se.Rule != rule {
		t.Fatalf("expected ET-1 rule %s, got %s (%s)", rule, se.Rule, se.Detail)
	}
}

// requireRecordIdentityCollision asserts the fail-closed re-execution
// posture: persisting the same record identity twice is an ET-1 collision
// and the record is never overwritten.
func requireRecordIdentityCollision(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected record-identity collision, got success")
	}
	var se *store.Error
	if !errors.As(err, &se) || se.Class != store.ClassET1Structural {
		t.Fatalf("expected ET-1 record-identity collision, got: %v", err)
	}
	if !strings.Contains(se.Detail, "record already exists") {
		t.Fatalf("expected record-already-exists collision, got: %s", se.Detail)
	}
}

// --- request documents -------------------------------------------------------

// proposeRequestDoc renders a propose request document under the closed
// request grammar of the certified propose surface.
func proposeRequestDoc(id, class, subjectID, toRung, evidenceID, recordID string) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + id + "\n")
	b.WriteString("  proposal:\n")
	b.WriteString("    subject:\n")
	b.WriteString("      target_class: " + class + "\n")
	b.WriteString("      identifier: " + subjectID + "\n")
	b.WriteString("    transition:\n")
	b.WriteString("      to: " + toRung + "\n")
	b.WriteString("    evidence:\n")
	b.WriteString("      target_class: " + evidenceClass + "\n")
	b.WriteString("      identifier: " + evidenceID + "\n")
	b.WriteString("    record:\n")
	b.WriteString("      id: " + recordID + "\n")
	b.WriteString("      generated_at: 2026-01-01T00:00:00Z\n")
	return []byte(b.String())
}

// determineRequestDoc renders the canonical determine request document.
func determineRequestDoc(id, proposalID, recordID string) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + id + "\n")
	b.WriteString("  determination:\n")
	b.WriteString("    proposal:\n")
	b.WriteString("      target_class: " + candidateClass + "\n")
	b.WriteString("      identifier: " + proposalID + "\n")
	b.WriteString("    outcome: accepted\n")
	b.WriteString("    authority_class: Acceptance\n")
	b.WriteString("    instrument: Promotion\n")
	b.WriteString("    roles:\n")
	b.WriteString("      - Approver\n")
	b.WriteString("    attribution:\n")
	b.WriteString("      Approved By: ECOS-F Governance Authority\n")
	b.WriteString("    audit_tier: Governed Audit\n")
	b.WriteString("    record:\n")
	b.WriteString("      id: " + recordID + "\n")
	b.WriteString("      act_recorded_at: 2026-01-02T00:00:00Z\n")
	return []byte(b.String())
}

// foundationRequestDoc renders a foundation request document under the
// closed request grammar.
func foundationRequestDoc(id, candClass, candID, trigger, recordID, recordedAt string) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + id + "\n")
	b.WriteString("  foundation:\n")
	b.WriteString("    candidate:\n")
	b.WriteString("      target_class: " + candClass + "\n")
	b.WriteString("      identifier: " + candID + "\n")
	b.WriteString("    trigger: " + trigger + "\n")
	b.WriteString("    record:\n")
	b.WriteString("      id: " + recordID + "\n")
	b.WriteString("      recorded_at: " + recordedAt + "\n")
	return []byte(b.String())
}

// canonicalFoundationRequest renders the canonical foundation request used
// across tests (Governance Initiation trigger).
func canonicalFoundationRequest(id, candID, recordID string) []byte {
	return foundationRequestDoc(id, candidateClass, candID, "Governance Initiation", recordID, "2026-01-03T00:00:00Z")
}

// --- fixture documents -------------------------------------------------------

const (
	assertionID        = "asrt-positive-001"
	relationshipID     = "fa-relationship-001"
	assertionRungTo    = "Authorised"
	relationshipRungTo = "Evidenced"
	evidenceClass      = "FF-EVOLUTION-EVIDENCE"
	assertionRecordID  = "ff-evolution-candidate-001"
	relRecordID        = "ff-evolution-candidate-rel-001"
)

// evidenceFor crafts an FF-EVOLUTION-EVIDENCE record realised against the
// given subject, with an optional identity override for multi-record cases.
func evidenceFor(t *testing.T, subjectClass, subjectID, idOverride string) []byte {
	t.Helper()
	doc := readFixture(t, "ff-evolution-evidence-positive-full.yaml")
	if subjectClass != "FA-ASSERTION" {
		doc = replace(t, doc, "    target_class: FA-ASSERTION", "    target_class: "+subjectClass)
	}
	doc = replace(t, doc, "    identifier: fa-assertion-000", "    identifier: "+subjectID)
	if idOverride != "" {
		doc = replace(t, doc, "  Id: ff-evolution-evidence-001", "  Id: "+idOverride)
	}
	return doc
}

// trustPostureFor crafts an FB-TRUST-POSTURE-RECORD matched to the given
// subject identity with the requested resolution posture. A usable posture
// is Strong/Full (positive resolution per ADR-0134); a default posture is
// the generated None fixture (fail-closed None resolution).
func trustPostureFor(t *testing.T, subjectID string, usable bool, idSuffix string) []byte {
	t.Helper()
	doc := replace(t, readFixture(t, "fb-trust-posture-record-positive-full.yaml"),
		"  Subject: fb-trust-posture-record-001", "  Subject: "+subjectID)
	if idSuffix != "" {
		doc = replace(t, doc,
			"  Id: fb-trust-posture-record-001", "  Id: fb-trust-posture-record-"+idSuffix)
	}
	if usable {
		doc = replace(t, doc, "  Trust Level: None", "  Trust Level: Strong")
		doc = replace(t, doc, "  Lineage:\n    note: Lineage", "  Lineage:\n    availability: Full")
	}
	return doc
}

// meshSubjectDoc crafts a Mesh-classified assertion that keeps the canonical
// subject identity: the B-7 Mesh reservation gate refuses its access
// fail-closed at the foundation's visibility consumption.
func meshSubjectDoc(t *testing.T) []byte {
	t.Helper()
	return replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Visibility Classification: Standard", "Visibility Classification: Mesh")
}

// registerClassIDs returns every ratified register class ID in load order
// (the sweep surface of the zero grant-path verification).
func registerClassIDs(t *testing.T) []string {
	t.Helper()
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	var ids []string
	for _, fc := range src.AllClasses() {
		ids = append(ids, fc.Class.ID)
	}
	return ids
}

// enumerationCounts snapshots the record population of every register class.
func enumerationCounts(t *testing.T, st store.Store) map[string]int {
	t.Helper()
	counts := map[string]int{}
	for _, class := range registerClassIDs(t) {
		refs, err := st.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s: %v", class, err)
		}
		counts[class] = len(refs)
	}
	return counts
}

// candidateEnvelope decodes a persisted FF-EVOLUTION-CANDIDATE record for
// cross-store transplantation.
type candidateEnvelope struct {
	Revision int    `yaml:"revision"`
	Type     string `yaml:"type"`
}

// seedCanonicalCandidate runs one canonical successful propose execution and
// returns the outcome payload.
func seedCanonicalCandidate(t *testing.T, st store.Store, reqID, recordID, subjectID string) []byte {
	t.Helper()
	e := newProposeExecutor(t)
	payload, err := e.Execute(st, proposeRequestDoc(reqID, "FA-ASSERTION", subjectID,
		assertionRungTo, "ff-evolution-evidence-001", recordID))
	if err != nil {
		t.Fatalf("canonical propose execution: %v", err)
	}
	return payload
}

// candidateBytesOf retrieves the persisted candidate record bytes.
func candidateBytesOf(t *testing.T, st store.Store, recordID string) []byte {
	t.Helper()
	doc, err := st.Retrieve(store.RecordRef{Class: candidateClass, ID: recordID})
	if err != nil {
		t.Fatalf("retrieve candidate %s: %v", recordID, err)
	}
	return doc
}

// --- outcome decode model ----------------------------------------------------

// outcomeDoc decodes a marshalled foundation outcome payload (the marshal
// surface carries lowercase contract keys, so the decode model is declared
// test-side rather than round-tripped through the runtime struct).
type outcomeDoc struct {
	Kind    string `yaml:"kind"`
	Request struct {
		ID string `yaml:"id"`
	} `yaml:"request"`
	Provenance struct {
		Discipline       string `yaml:"discipline"`
		Authority        string `yaml:"authority"`
		Trust            string `yaml:"trust"`
		Visibility       string `yaml:"visibility"`
		RegisterRevision int    `yaml:"register_revision"`
	} `yaml:"provenance"`
	Candidate struct {
		TargetClass string `yaml:"target_class"`
		Identifier  string `yaml:"identifier"`
		Realised    bool   `yaml:"realised"`
	} `yaml:"candidate"`
	Subject    *refDoc        `yaml:"subject"`
	Evidence   *refDoc        `yaml:"evidence"`
	Transition *transitionDoc `yaml:"transition"`
	Trigger    string         `yaml:"trigger"`
	Linkage    *linkageDoc    `yaml:"linkage"`
	Assessment *assessmentDoc `yaml:"assessment"`
	Trust      struct {
		Discipline  string `yaml:"discipline"`
		Consumed    bool   `yaml:"consumed"`
		Matched     int    `yaml:"matched"`
		Evaluations int    `yaml:"evaluations"`
		Resolved    string `yaml:"resolved"`
		Ambiguous   bool   `yaml:"ambiguous"`
	} `yaml:"trust"`
	Visibility struct {
		Discipline string `yaml:"discipline"`
		Gated      bool   `yaml:"gated"`
		Denied     bool   `yaml:"denied"`
	} `yaml:"visibility"`
	Signals []struct {
		Class      string `yaml:"class"`
		Enumerated int    `yaml:"enumerated"`
		Matched    int    `yaml:"matched"`
	} `yaml:"signals"`
	FoundationRecord    *recordDoc `yaml:"foundation_record"`
	GovernanceProposals int        `yaml:"governance_proposals"`
	Denial              bool       `yaml:"denial"`
	DenialReason        string     `yaml:"denial_reason"`
}

type refDoc struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
	Realised    bool   `yaml:"realised"`
}

type transitionDoc struct {
	Field     string `yaml:"field"`
	From      string `yaml:"from"`
	To        string `yaml:"to"`
	Stored    string `yaml:"stored"`
	Direction string `yaml:"direction"`
	Drift     bool   `yaml:"drift"`
}

type linkageDoc struct {
	Determinations int      `yaml:"determinations"`
	Refs           []string `yaml:"refs"`
	Decisions      []string `yaml:"decisions"`
}

type assessmentDoc struct {
	Surface       string `yaml:"surface"`
	Request       string `yaml:"request"`
	Digest        string `yaml:"digest"`
	Proposals     int    `yaml:"proposals"`
	TrustResolved string `yaml:"trust_resolved"`
}

type recordDoc struct {
	Ref               string `yaml:"ref"`
	SHA256            string `yaml:"sha256"`
	RecordClass       string `yaml:"record_class"`
	RoundTripVerified bool   `yaml:"round_trip_verified"`
}

// fdEnvelope decodes a persisted FD trigger-event record for verification.
type fdEnvelope struct {
	Revision int      `yaml:"revision"`
	Type     string   `yaml:"type"`
	Object   fdObject `yaml:"object"`
}

type fdObject struct {
	Id                   string            `yaml:"Id"`
	RecordClass          string            `yaml:"Record Class"`
	TriggerClass         string            `yaml:"Trigger Class"`
	ReassessedUnits      []fdUnit          `yaml:"Reassessed Units"`
	ReviewPassesExecuted []map[string]any  `yaml:"Review Passes Executed"`
	OutcomeClass         string            `yaml:"Outcome Class"`
	ProducedState        map[string]string `yaml:"Produced State"`
	Provenance           fdProvenanceDoc   `yaml:"Provenance"`
	RecordedAt           string            `yaml:"Recorded At"`
	Metadata             map[string]string `yaml:"Metadata"`
}

type fdUnit struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
}

type fdProvenanceDoc struct {
	Discipline              string   `yaml:"discipline"`
	Authority               string   `yaml:"authority"`
	Trust                   string   `yaml:"trust"`
	Visibility              string   `yaml:"visibility"`
	RegisterRevision        int      `yaml:"register_revision"`
	Trigger                 string   `yaml:"trigger"`
	Candidate               string   `yaml:"candidate"`
	Subject                 string   `yaml:"subject"`
	Evidence                string   `yaml:"evidence"`
	StatusField             string   `yaml:"status_field"`
	StatusStored            string   `yaml:"status_stored"`
	StatusProposed          string   `yaml:"status_proposed"`
	StatusDirection         string   `yaml:"status_direction"`
	DeterminationRefs       []string `yaml:"determination_refs"`
	DeterminationDecisions  []string `yaml:"determination_decisions"`
	AssessmentSurface       string   `yaml:"assessment_surface"`
	AssessmentDigest        string   `yaml:"assessment_digest"`
	AssessmentProposals     int      `yaml:"assessment_proposals"`
	AssessmentTrustResolved string   `yaml:"assessment_trust_resolved"`
	ReEvaluationExecuted    bool     `yaml:"re_evaluation_executed"`
}

// signalOf finds one recorded signal by class.
func signalOf(t *testing.T, o outcomeDoc, class string) (enumerated, matched int) {
	t.Helper()
	for _, s := range o.Signals {
		if s.Class == class {
			return s.Enumerated, s.Matched
		}
	}
	t.Fatalf("signal for class %s absent from outcome", class)
	return 0, 0
}

// --- positive paths ----------------------------------------------------------

// TestFoundationAssertionPositive (S-1..S-7): the foundation consumes a
// propose-produced StatusEvolution candidate, resolves the subject and its
// realised evidence, consumes visibility at access and trust at use,
// integrates the certified B-11 assessment surface, resolves governance
// linkage and persists the FD trigger-event record with round-trip
// verification.
func TestFoundationAssertionPositive(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, trustPostureFor(t, assertionID, true, ""))
	seedCanonicalCandidate(t, st, "prp-fnd-001", assertionRecordID, assertionID)
	e := newFoundationExecutor(t)

	payload, err := e.Execute(st, canonicalFoundationRequest("fnd-evo-001", assertionRecordID, "fd-re-eval-001"))
	if err != nil {
		t.Fatalf("foundation execution: %v", err)
	}
	o := foundationOutcomeOf(t, payload)

	if o.Kind != "foundation" || o.Request.ID != "fnd-evo-001" {
		t.Fatalf("outcome request echo mismatch: kind %q request %+v", o.Kind, o.Request)
	}
	if o.Provenance.RegisterRevision != RegisterRevision || o.Provenance.Discipline == "" ||
		o.Provenance.Authority == "" || o.Provenance.Trust == "" || o.Provenance.Visibility == "" {
		t.Fatalf("provenance mismatch: %+v", o.Provenance)
	}
	if !o.Candidate.Realised || o.Candidate.TargetClass != candidateClass ||
		o.Candidate.Identifier != assertionRecordID {
		t.Fatalf("candidate context mismatch: %+v", o.Candidate)
	}
	if o.Subject == nil || !o.Subject.Realised || o.Subject.TargetClass != "FA-ASSERTION" ||
		o.Subject.Identifier != assertionID {
		t.Fatalf("subject context mismatch: %+v", o.Subject)
	}
	if o.Evidence == nil || !o.Evidence.Realised || o.Evidence.TargetClass != evidenceClass ||
		o.Evidence.Identifier != "ff-evolution-evidence-001" {
		t.Fatalf("evidence context mismatch: %+v", o.Evidence)
	}
	if o.Transition == nil || o.Transition.Field != "Fact Status" || o.Transition.From != "Evidenced" ||
		o.Transition.To != assertionRungTo || o.Transition.Stored != "Evidenced" ||
		o.Transition.Direction != "promotion" || o.Transition.Drift {
		t.Fatalf("transition context mismatch: %+v", o.Transition)
	}
	if o.Trigger != "Governance Initiation" {
		t.Fatalf("trigger echo mismatch: %q", o.Trigger)
	}
	// Trust consumed at use against the matched Strong posture.
	if !o.Trust.Consumed || o.Trust.Resolved != "Strong" || o.Trust.Matched != 1 ||
		o.Trust.Evaluations != 1 || o.Trust.Ambiguous {
		t.Fatalf("trust context mismatch: %+v", o.Trust)
	}
	// The B-7 access surface is ratified for FA-ASSERTION.
	if !o.Visibility.Gated || o.Visibility.Denied {
		t.Fatalf("visibility context mismatch: %+v", o.Visibility)
	}
	// The integrated B-11 assessment surface executed and produced a digest.
	if o.Assessment == nil || o.Assessment.Surface != assessmentSurface ||
		o.Assessment.Request != "fnd-evo-001-assessment" ||
		len(o.Assessment.Digest) != 64 || o.Assessment.TrustResolved != "Strong" {
		t.Fatalf("assessment context mismatch: %+v", o.Assessment)
	}
	// No governance records exist yet: the linkage reports zero determinations.
	if o.Linkage == nil || o.Linkage.Determinations != 0 || len(o.Linkage.Refs) != 0 ||
		len(o.Linkage.Decisions) != 0 {
		t.Fatalf("linkage context mismatch: %+v", o.Linkage)
	}
	// Enumeration signals: the candidate estate matched one record; the
	// governance estate was enumerated (matched zero).
	candEnum, candMatched := signalOf(t, o, candidateClass)
	if candEnum != 1 || candMatched != 1 {
		t.Fatalf("candidate signal mismatch: enumerated %d matched %d", candEnum, candMatched)
	}
	govEnum, govMatched := signalOf(t, o, governanceClass)
	if govEnum != 0 || govMatched != 0 {
		t.Fatalf("governance signal mismatch: enumerated %d matched %d", govEnum, govMatched)
	}
	// Persistence evidence with round-trip verification.
	if o.FoundationRecord == nil ||
		o.FoundationRecord.Ref != fdClass+"/fd-re-eval-001" ||
		len(o.FoundationRecord.SHA256) != 64 ||
		o.FoundationRecord.RecordClass != "Trigger Event" ||
		!o.FoundationRecord.RoundTripVerified {
		t.Fatalf("persistence evidence mismatch: %+v", o.FoundationRecord)
	}
	if o.Denial || o.DenialReason != "" {
		t.Fatalf("positive execution must not deny: %+v", o)
	}
	// The persisted FD record exists and revalidates through the certified
	// retrieval surface.
	doc, err := st.Retrieve(store.RecordRef{Class: fdClass, ID: "fd-re-eval-001"})
	if err != nil {
		t.Fatalf("retrieve persisted FD record: %v", err)
	}
	if len(doc) == 0 {
		t.Fatalf("persisted FD record is empty")
	}
}

// TestFoundationCandidateRecordVerification: the persisted FD trigger-event
// record carries the closed trigger/record/outcome surfaces, the assembled
// re-evaluation lineage in provenance, and never mutates the subject,
// candidate or evidence records (E-1/E-3/E-4).
func TestFoundationCandidateRecordVerification(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, st, "prp-rec-001", assertionRecordID, assertionID)
	subjectBefore, err := st.Retrieve(store.RecordRef{Class: "FA-ASSERTION", ID: assertionID})
	if err != nil {
		t.Fatalf("retrieve subject: %v", err)
	}
	candBefore, err := st.Retrieve(store.RecordRef{Class: candidateClass, ID: assertionRecordID})
	if err != nil {
		t.Fatalf("retrieve candidate: %v", err)
	}
	evidBefore, err := st.Retrieve(store.RecordRef{Class: evidenceClass, ID: "ff-evolution-evidence-001"})
	if err != nil {
		t.Fatalf("retrieve evidence: %v", err)
	}

	e := newFoundationExecutor(t)
	if _, err := e.Execute(st, canonicalFoundationRequest("fnd-rec-001", assertionRecordID, "fd-re-eval-001")); err != nil {
		t.Fatalf("foundation execution: %v", err)
	}

	doc, err := st.Retrieve(store.RecordRef{Class: fdClass, ID: "fd-re-eval-001"})
	if err != nil {
		t.Fatalf("retrieve FD record: %v", err)
	}
	var env fdEnvelope
	if err := yaml.Unmarshal(doc, &env); err != nil {
		t.Fatalf("decode FD record: %v", err)
	}
	if env.Revision != RegisterRevision || env.Type != fdClass {
		t.Fatalf("FD envelope mismatch: %+v", env)
	}
	obj := env.Object
	if obj.Id != "fd-re-eval-001" || obj.RecordClass != "Trigger Event" ||
		obj.TriggerClass != "Governance Initiation" || obj.OutcomeClass != "Governance Review" {
		t.Fatalf("FD object closed surfaces mismatch: %+v", obj)
	}
	// Reassessed Units: one FA-ASSERTION unit for the assertion subject.
	if len(obj.ReassessedUnits) != 1 || obj.ReassessedUnits[0].TargetClass != "FA-ASSERTION" ||
		obj.ReassessedUnits[0].Identifier != assertionID {
		t.Fatalf("reassessed units mismatch: %+v", obj.ReassessedUnits)
	}
	// Review Passes Executed stays empty: no pass has executed (E-10).
	if len(obj.ReviewPassesExecuted) != 0 {
		t.Fatalf("review passes must stay empty on trigger-event records: %+v", obj.ReviewPassesExecuted)
	}
	// Produced State stays empty: the runtime produced no state change (E-1).
	if len(obj.ProducedState) != 0 {
		t.Fatalf("produced state must stay empty: %+v", obj.ProducedState)
	}
	p := obj.Provenance
	if p.Discipline == "" || p.Authority == "" || p.Trust == "" || p.Visibility == "" ||
		p.RegisterRevision != RegisterRevision || p.Trigger != "Governance Initiation" ||
		p.Candidate != candidateClass+"/"+assertionRecordID ||
		p.Subject != "FA-ASSERTION/"+assertionID ||
		p.Evidence != evidenceClass+"/ff-evolution-evidence-001" ||
		p.StatusField != "Fact Status" || p.StatusStored != "Evidenced" ||
		p.StatusProposed != assertionRungTo || p.StatusDirection != "promotion" ||
		p.ReEvaluationExecuted {
		t.Fatalf("FD provenance mismatch: %+v", p)
	}
	if p.AssessmentSurface != assessmentSurface || len(p.AssessmentDigest) != 64 {
		t.Fatalf("FD assessment provenance mismatch: %+v", p)
	}
	if len(p.DeterminationRefs) != 0 || len(p.DeterminationDecisions) != 0 {
		t.Fatalf("determination linkage must be empty without governance records: %+v", p)
	}
	if obj.RecordedAt != "2026-01-03T00:00:00Z" || len(obj.Metadata) != 0 {
		t.Fatalf("FD instants/metadata mismatch: %+v", obj)
	}
	// No input record was mutated.
	subjectAfter, err := st.Retrieve(store.RecordRef{Class: "FA-ASSERTION", ID: assertionID})
	if err != nil {
		t.Fatalf("retrieve subject after: %v", err)
	}
	candAfter, err := st.Retrieve(store.RecordRef{Class: candidateClass, ID: assertionRecordID})
	if err != nil {
		t.Fatalf("retrieve candidate after: %v", err)
	}
	evidAfter, err := st.Retrieve(store.RecordRef{Class: evidenceClass, ID: "ff-evolution-evidence-001"})
	if err != nil {
		t.Fatalf("retrieve evidence after: %v", err)
	}
	if !bytes.Equal(subjectBefore, subjectAfter) ||
		!bytes.Equal(candBefore, candAfter) ||
		!bytes.Equal(evidBefore, evidAfter) {
		t.Fatalf("foundation execution mutated an input record")
	}
}

// TestFoundationRelationshipPositive: the second ratified subject surface
// (FA-RELATIONSHIP, ADR-0118 D-8) re-evaluates over its own register-derived
// ladder; the class carries no ratified B-7 access surface, so visibility is
// recorded governance-configured, never resolved runtime-side; no trust
// postures are seeded, so trust resolves fail-closed None; the typed
// FA-ASSERTION Reassessed Units edge stays empty (the relationship subject is
// recorded through provenance).
func TestFoundationRelationshipPositive(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "fa-relationship-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-RELATIONSHIP", relationshipID, ""))
	// The relationship candidate is produced against FA-RELATIONSHIP.
	pe := newProposeExecutor(t)
	if _, err := pe.Execute(st, proposeRequestDoc("prp-rel-001", "FA-RELATIONSHIP", relationshipID,
		relationshipRungTo, "ff-evolution-evidence-001", relRecordID)); err != nil {
		t.Fatalf("relationship propose execution: %v", err)
	}
	e := newFoundationExecutor(t)

	payload, err := e.Execute(st, foundationRequestDoc("fnd-rel-001", candidateClass, relRecordID,
		"Explicit Submission", "fd-re-eval-rel-001", "2026-01-03T00:00:00Z"))
	if err != nil {
		t.Fatalf("relationship foundation execution: %v", err)
	}
	o := foundationOutcomeOf(t, payload)

	if o.Subject == nil || !o.Subject.Realised || o.Subject.TargetClass != "FA-RELATIONSHIP" ||
		o.Subject.Identifier != relationshipID {
		t.Fatalf("relationship subject context mismatch: %+v", o.Subject)
	}
	if o.Transition == nil || o.Transition.Field != "Relationship Acceptance State" ||
		o.Transition.From != "Proposed" || o.Transition.To != relationshipRungTo ||
		o.Transition.Direction != "promotion" || o.Transition.Drift {
		t.Fatalf("relationship transition mismatch: %+v", o.Transition)
	}
	// FA-RELATIONSHIP has no ratified B-7 access surface.
	if o.Visibility.Gated || o.Visibility.Denied {
		t.Fatalf("unratified access surface must not resolve: %+v", o.Visibility)
	}
	// No trust postures seeded: consumed at use, resolved fail-closed None.
	if !o.Trust.Consumed || o.Trust.Resolved != trustNoneLevel || o.Trust.Matched != 0 {
		t.Fatalf("empty trust estate mismatch: %+v", o.Trust)
	}
	if o.FoundationRecord == nil || o.FoundationRecord.Ref != fdClass+"/fd-re-eval-rel-001" {
		t.Fatalf("relationship persistence evidence mismatch: %+v", o.FoundationRecord)
	}
	// The typed reassessed-unit edge stays empty for the relationship subject
	// (register authority: Reassessed Units is typed FA-ASSERTION).
	doc, err := st.Retrieve(store.RecordRef{Class: fdClass, ID: "fd-re-eval-rel-001"})
	if err != nil {
		t.Fatalf("retrieve relationship FD record: %v", err)
	}
	var env fdEnvelope
	if err := yaml.Unmarshal(doc, &env); err != nil {
		t.Fatalf("decode relationship FD record: %v", err)
	}
	if len(env.Object.ReassessedUnits) != 0 {
		t.Fatalf("relationship record must carry no reassessed units: %+v", env.Object.ReassessedUnits)
	}
	if env.Object.TriggerClass != "Explicit Submission" {
		t.Fatalf("relationship trigger mismatch: %q", env.Object.TriggerClass)
	}
}

// TestFoundationGovernanceLinkage (S-3): a candidate carrying a recorded
// governance act links the FB-GOVERNANCE-RECORDS artefact whose recorded
// proposal equals the candidate reference; the linkage is evidence of
// recorded governance history, never a grant.
func TestFoundationGovernanceLinkage(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, st, "prp-link-001", assertionRecordID, assertionID)
	de := newDetermineExecutor(t)
	if _, err := de.Execute(st, determineRequestDoc(
		"det-link-001", assertionRecordID, "fb-governance-records-link-001")); err != nil {
		t.Fatalf("determine execution: %v", err)
	}
	e := newFoundationExecutor(t)

	payload, err := e.Execute(st, canonicalFoundationRequest("fnd-link-001", assertionRecordID, "fd-re-eval-link-001"))
	if err != nil {
		t.Fatalf("foundation execution: %v", err)
	}
	o := foundationOutcomeOf(t, payload)

	if o.Linkage == nil || o.Linkage.Determinations != 1 ||
		len(o.Linkage.Refs) != 1 || o.Linkage.Refs[0] != governanceClass+"/fb-governance-records-link-001" ||
		len(o.Linkage.Decisions) != 1 || o.Linkage.Decisions[0] != "accepted" {
		t.Fatalf("linkage context mismatch: %+v", o.Linkage)
	}
	govEnum, govMatched := signalOf(t, o, governanceClass)
	if govEnum != 1 || govMatched != 1 {
		t.Fatalf("governance signal mismatch: enumerated %d matched %d", govEnum, govMatched)
	}
	// The persisted FD record carries the linkage in provenance.
	doc, err := st.Retrieve(store.RecordRef{Class: fdClass, ID: "fd-re-eval-link-001"})
	if err != nil {
		t.Fatalf("retrieve FD record: %v", err)
	}
	var env fdEnvelope
	if err := yaml.Unmarshal(doc, &env); err != nil {
		t.Fatalf("decode FD record: %v", err)
	}
	if len(env.Object.Provenance.DeterminationRefs) != 1 ||
		env.Object.Provenance.DeterminationRefs[0] != governanceClass+"/fb-governance-records-link-001" ||
		len(env.Object.Provenance.DeterminationDecisions) != 1 ||
		env.Object.Provenance.DeterminationDecisions[0] != "accepted" {
		t.Fatalf("FD determination linkage mismatch: %+v", env.Object.Provenance)
	}
}

// TestFoundationGovernanceLinkageMultiRecord: a candidate dispositioned
// twice (two governance records against the same proposal) links both
// records in canonical enumeration order; a candidate without governance
// history links none.
func TestFoundationGovernanceLinkageMultiRecord(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, st, "prp-multi-001", assertionRecordID, assertionID)
	de := newDetermineExecutor(t)
	for _, rec := range []string{"fb-governance-records-multi-001", "fb-governance-records-multi-002"} {
		if _, err := de.Execute(st, determineRequestDoc(
			"det-"+rec, assertionRecordID, rec)); err != nil {
			t.Fatalf("determine execution %s: %v", rec, err)
		}
	}
	e := newFoundationExecutor(t)

	payload, err := e.Execute(st, canonicalFoundationRequest("fnd-multi-001", assertionRecordID, "fd-re-eval-multi-001"))
	if err != nil {
		t.Fatalf("foundation execution: %v", err)
	}
	o := foundationOutcomeOf(t, payload)
	if o.Linkage == nil || o.Linkage.Determinations != 2 || len(o.Linkage.Refs) != 2 ||
		len(o.Linkage.Decisions) != 2 {
		t.Fatalf("multi-record linkage mismatch: %+v", o.Linkage)
	}
	// Canonical enumeration order.
	if !sort.StringsAreSorted(o.Linkage.Refs) {
		t.Fatalf("linkage refs are not in canonical order: %+v", o.Linkage.Refs)
	}
	for _, d := range o.Linkage.Decisions {
		if d != "accepted" {
			t.Fatalf("linkage decision mismatch: %q", d)
		}
	}
}

// --- denials -----------------------------------------------------------------

// TestFoundationCandidateNotRealisedDenial (S-1 enumeration gate): a
// candidate outside the realised persisted population denies content-free;
// nothing persists.
func TestFoundationCandidateNotRealisedDenial(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	before := enumerationCounts(t, st)

	payload, err := e.Execute(st, canonicalFoundationRequest(
		"fnd-abs-001", "ff-evolution-candidate-absent", "fd-re-eval-abs-001"))
	if err != nil {
		t.Fatalf("absent-candidate execution: %v", err)
	}
	o := foundationOutcomeOf(t, payload)
	if !o.Denial || !strings.Contains(o.DenialReason, "candidate is not a realised record") {
		t.Fatalf("absent candidate must deny content-free: %+v", o)
	}
	if o.Subject != nil || o.Evidence != nil || o.Transition != nil ||
		o.Linkage != nil || o.Assessment != nil || o.FoundationRecord != nil {
		t.Fatalf("denial must carry no realised surfaces: %+v", o)
	}
	if o.Trust.Resolved != trustNoneLevel || o.Trust.Consumed {
		t.Fatalf("denied execution must carry fail-closed trust: %+v", o.Trust)
	}
	// The candidate enumeration signal was recorded before the denial.
	candEnum, candMatched := signalOf(t, o, candidateClass)
	if candEnum != 0 || candMatched != 0 {
		t.Fatalf("candidate signal mismatch: enumerated %d matched %d", candEnum, candMatched)
	}
	after := enumerationCounts(t, st)
	for class, count := range before {
		if after[class] != count {
			t.Fatalf("denial persisted records for %s: %d -> %d", class, before[class], count)
		}
	}
}

// TestFoundationSubjectNotRealisedDenial: a candidate whose subject is not a
// realised record denies with the candidate reported realised and the
// subject reported unrealised.
func TestFoundationSubjectNotRealisedDenial(t *testing.T) {
	// Produce a candidate in store A, transplant its bytes into store B with
	// the subject identifier replaced by an unrealised one, and seed the
	// evidence but not the subject.
	prod := newTestStore(t)
	seedFixture(t, prod, "assertion-positive-full.yaml")
	seedDoc(t, prod, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, prod, "prp-orphan-001", assertionRecordID, assertionID)
	cand := candidateBytesOf(t, prod, assertionRecordID)
	cand = replace(t, cand, "identifier: "+assertionID, "identifier: asrt-absent-999")

	st := newTestStore(t)
	seedDoc(t, st, cand)
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", "asrt-absent-999", "ff-evolution-evidence-001"))
	e := newFoundationExecutor(t)

	payload, err := e.Execute(st, canonicalFoundationRequest(
		"fnd-orphan-001", assertionRecordID, "fd-re-eval-orphan-001"))
	if err != nil {
		t.Fatalf("orphan-subject execution: %v", err)
	}
	o := foundationOutcomeOf(t, payload)
	if !o.Denial || !strings.Contains(o.DenialReason, "subject is not a realised record") {
		t.Fatalf("absent subject must deny content-free: %+v", o)
	}
	if o.Subject == nil || o.Subject.Realised || o.Subject.Identifier != "asrt-absent-999" {
		t.Fatalf("denial subject context mismatch: %+v", o.Subject)
	}
	if o.Evidence != nil || o.Transition != nil || o.FoundationRecord != nil {
		t.Fatalf("denial must carry no realised surfaces: %+v", o)
	}
}

// TestFoundationEvidenceNotRealisedDenial: a candidate whose evidence is not
// a realised record denies with the subject reported realised and the
// evidence reported unrealised.
func TestFoundationEvidenceNotRealisedDenial(t *testing.T) {
	prod := newTestStore(t)
	seedFixture(t, prod, "assertion-positive-full.yaml")
	seedDoc(t, prod, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, prod, "prp-noev-001", assertionRecordID, assertionID)
	cand := candidateBytesOf(t, prod, assertionRecordID)

	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, cand)
	e := newFoundationExecutor(t)

	payload, err := e.Execute(st, canonicalFoundationRequest(
		"fnd-noev-001", assertionRecordID, "fd-re-eval-noev-001"))
	if err != nil {
		t.Fatalf("absent-evidence execution: %v", err)
	}
	o := foundationOutcomeOf(t, payload)
	if !o.Denial || !strings.Contains(o.DenialReason, "evidence is not a realised record") {
		t.Fatalf("absent evidence must deny content-free: %+v", o)
	}
	if o.Subject == nil || !o.Subject.Realised {
		t.Fatalf("denial must report the realised subject: %+v", o.Subject)
	}
	if o.Evidence == nil || o.Evidence.Realised {
		t.Fatalf("denial must report the unrealised evidence: %+v", o.Evidence)
	}
	if o.Transition != nil || o.FoundationRecord != nil {
		t.Fatalf("denial must carry no realised surfaces: %+v", o)
	}
}

// TestFoundationVisibilityDeniedContentFree (charter D-4): a Mesh-classified
// subject refuses the B-7 access evaluation; the foundation denies uniformly
// and content-free with the subject and evidence reported realised and
// nothing persisted.
func TestFoundationVisibilityDeniedContentFree(t *testing.T) {
	prod := newTestStore(t)
	seedFixture(t, prod, "assertion-positive-full.yaml")
	seedDoc(t, prod, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, prod, "prp-den-001", assertionRecordID, assertionID)
	cand := candidateBytesOf(t, prod, assertionRecordID)

	st := newTestStore(t)
	seedDoc(t, st, meshSubjectDoc(t))
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, cand)
	before := enumerationCounts(t, st)
	e := newFoundationExecutor(t)

	payload, err := e.Execute(st, canonicalFoundationRequest(
		"fnd-den-001", assertionRecordID, "fd-re-eval-den-001"))
	if err != nil {
		t.Fatalf("visibility-denied execution: %v", err)
	}
	o := foundationOutcomeOf(t, payload)
	if !o.Denial || !strings.Contains(o.DenialReason, "visibility") {
		t.Fatalf("refused access must deny content-free: %+v", o)
	}
	if o.Subject == nil || !o.Subject.Realised || o.Evidence == nil || !o.Evidence.Realised {
		t.Fatalf("visibility-denied context mismatch: subject %+v evidence %+v", o.Subject, o.Evidence)
	}
	if !o.Visibility.Gated || !o.Visibility.Denied {
		t.Fatalf("visibility-denied posture mismatch: %+v", o.Visibility)
	}
	if o.Linkage != nil || o.Assessment != nil || o.FoundationRecord != nil {
		t.Fatalf("denied execution must carry no realised surfaces: %+v", o)
	}
	after := enumerationCounts(t, st)
	for class, count := range before {
		if after[class] != count {
			t.Fatalf("denial persisted records for %s: %d -> %d", class, before[class], count)
		}
	}
}

// --- gate enforcement ----------------------------------------------------------

// TestFoundationChangeTypeGate: the charter IS-3 gate consumes StatusEvolution
// candidates only; a candidate carrying any other Change Type fails closed
// with E-CHANGE-TYPE-UNSUPPORTED.
func TestFoundationChangeTypeGate(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "ff-evolution-candidate-positive-full.yaml")
	e := newFoundationExecutor(t)

	_, err := e.Execute(st, canonicalFoundationRequest(
		"fnd-ct-001", "ff-evolution-candidate-001", "fd-re-eval-ct-001"))
	requireET1Rule(t, err, "E-CHANGE-TYPE-UNSUPPORTED")
}

// TestFoundationStatusFieldMismatch: a StatusEvolution candidate proposing a
// field outside the subject's register-declared status surface fails closed.
func TestFoundationStatusFieldMismatch(t *testing.T) {
	prod := newTestStore(t)
	seedFixture(t, prod, "assertion-positive-full.yaml")
	seedDoc(t, prod, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, prod, "prp-sf-001", assertionRecordID, assertionID)
	cand := candidateBytesOf(t, prod, assertionRecordID)
	cand = replace(t, cand, "field: Fact Status", "field: note")

	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, cand)
	e := newFoundationExecutor(t)

	_, err := e.Execute(st, canonicalFoundationRequest(
		"fnd-sf-001", assertionRecordID, "fd-re-eval-sf-001"))
	requireET1Rule(t, err, "E-STATUS-FIELD-MISMATCH")
}

// TestFoundationEvidenceSubjectMismatch: the realised evidence must carry
// the candidate's subject on its Subject surface; a bound-to-other-subject
// evidence fails closed.
func TestFoundationEvidenceSubjectMismatch(t *testing.T) {
	prod := newTestStore(t)
	seedFixture(t, prod, "assertion-positive-full.yaml")
	seedDoc(t, prod, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, prod, "prp-mis-001", assertionRecordID, assertionID)
	cand := candidateBytesOf(t, prod, assertionRecordID)
	cand = replace(t, cand, "identifier: ff-evolution-evidence-001", "identifier: ff-evolution-evidence-alt-001")

	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", "asrt-other-999", "ff-evolution-evidence-alt-001"))
	seedDoc(t, st, cand)
	e := newFoundationExecutor(t)

	_, err := e.Execute(st, canonicalFoundationRequest(
		"fnd-mis-001", assertionRecordID, "fd-re-eval-mis-001"))
	requireET1Rule(t, err, "E-EVIDENCE-SUBJECT-MISMATCH")
}

// TestFoundationSubjectClassGate: the register-derived subject gate — the
// FF-EVOLUTION-CANDIDATE Subject typed targets intersected with the ratified
// single-status-surface classes — fails closed for typed targets that carry
// no ratified status surface.
func TestFoundationSubjectClassGate(t *testing.T) {
	prod := newTestStore(t)
	seedFixture(t, prod, "assertion-positive-full.yaml")
	seedDoc(t, prod, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, prod, "prp-sc-001", assertionRecordID, assertionID)
	cand := candidateBytesOf(t, prod, assertionRecordID)
	cand = replace(t, cand, "target_class: FA-ASSERTION", "target_class: FA-COLLECTION")

	st := newTestStore(t)
	seedDoc(t, st, cand)
	seedDoc(t, st, evidenceFor(t, "FA-COLLECTION", "fa-collection-000", "ff-evolution-evidence-001"))
	e := newFoundationExecutor(t)

	_, err := e.Execute(st, canonicalFoundationRequest(
		"fnd-sc-001", assertionRecordID, "fd-re-eval-sc-001"))
	requireET1Rule(t, err, "E-REF-TYPING")
}

// TestFoundationEvidenceClassGate: the register-derived Evidence typed-target
// gate is enforced by the certified Store seam at admission (layer-1 IR-4
// typed references) — a candidate carrying an evidence class outside the
// declared Evidence set can never enter the store, so the foundation stage
// stands as defence-in-depth behind certified admission.
func TestFoundationEvidenceClassGate(t *testing.T) {
	prod := newTestStore(t)
	seedFixture(t, prod, "assertion-positive-full.yaml")
	seedDoc(t, prod, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, prod, "prp-ec-001", assertionRecordID, assertionID)
	cand := candidateBytesOf(t, prod, assertionRecordID)
	cand = replace(t, cand, "target_class: "+evidenceClass, "target_class: FA-ASSERTION")

	st := newTestStore(t)
	_, err := st.Persist(cand)
	requireET1Rule(t, err, "E-REF-TYPING")
}

// TestFoundationTriggerGate: the register-declared closed trigger set of the
// FD class (ADR-0132 D-4; INV-8) fails closed for a trigger outside the set.
func TestFoundationTriggerGate(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, st, "prp-tg-001", assertionRecordID, assertionID)
	e := newFoundationExecutor(t)

	_, err := e.Execute(st, foundationRequestDoc(
		"fnd-tg-001", candidateClass, assertionRecordID, "Ad Hoc musings",
		"fd-re-eval-tg-001", "2026-01-03T00:00:00Z"))
	requireET1Rule(t, err, "E-ENUM-MEMBERSHIP")
}

// TestFoundationCandidateClassGate: the charter IS-4 ratified candidate class
// is the only class the request grammar accepts.
func TestFoundationCandidateClassGate(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)

	_, err := e.Execute(st, foundationRequestDoc(
		"fnd-cc-001", "FA-ASSERTION", assertionID, "Governance Initiation",
		"fd-re-eval-cc-001", "2026-01-03T00:00:00Z"))
	requireET1Rule(t, err, "E-REF-TYPING")
}

// --- closed-key and malformed-request enforcement -------------------------------

func TestFoundationUnknownRootKey(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	_, err := e.Execute(st, []byte("requests:\n  id: fnd-bad-root\n"))
	requireET1Rule(t, err, "E-ENVELOPE")
}

func TestFoundationDuplicateRootKey(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	_, err := e.Execute(st, []byte("request:\n  id: fnd-dup\nrequest:\n  id: fnd-dup\n"))
	requireET1Rule(t, err, "E-DUPLICATE-KEY")
}

func TestFoundationUnknownBodyKey(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	_, err := e.Execute(st, []byte("request:\n  id: fnd-ub\n  determination: {}\n"))
	requireET1Rule(t, err, "E-UNKNOWN-FIELD")
}

func TestFoundationMalformedRequestYAML(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	_, err := e.Execute(st, []byte("request: [unclosed\n"))
	requireET1Rule(t, err, "E-MALFORMED-VALUE")
}

func TestFoundationMissingTrigger(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	_, err := e.Execute(st, []byte(
		"request:\n  id: fnd-mt\n  foundation:\n"+
			"    candidate:\n      target_class: "+candidateClass+"\n      identifier: x\n"+
			"    record:\n      id: fd-x\n      recorded_at: 2026-01-03T00:00:00Z\n"))
	requireET1Rule(t, err, "E-MISSING-REQUIRED")
}

func TestFoundationUnknownFoundationKey(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	_, err := e.Execute(st, []byte(
		"request:\n  id: fnd-uk\n  foundation:\n"+
			"    candidate:\n      target_class: "+candidateClass+"\n      identifier: x\n"+
			"    trigger: Import\n"+
			"    stimulus: yes\n"+
			"    record:\n      id: fd-x\n      recorded_at: 2026-01-03T00:00:00Z\n"))
	requireET1Rule(t, err, "E-UNKNOWN-FIELD")
}

func TestFoundationDuplicateCandidateKey(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	_, err := e.Execute(st, []byte(
		"request:\n  id: fnd-dc\n  foundation:\n"+
			"    candidate:\n      target_class: "+candidateClass+"\n      identifier: x\n      identifier: x\n"+
			"    trigger: Import\n"+
			"    record:\n      id: fd-x\n      recorded_at: 2026-01-03T00:00:00Z\n"))
	requireET1Rule(t, err, "E-DUPLICATE-KEY")
}

func TestFoundationUnknownRecordKey(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	_, err := e.Execute(st, []byte(
		"request:\n  id: fnd-ur\n  foundation:\n"+
			"    candidate:\n      target_class: "+candidateClass+"\n      identifier: x\n"+
			"    trigger: Import\n"+
			"    record:\n      id: fd-x\n      generated_at: 2026-01-03T00:00:00Z\n"))
	requireET1Rule(t, err, "E-UNKNOWN-FIELD")
}

func TestFoundationMalformedInstantFailsClosed(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	_, err := e.Execute(st, foundationRequestDoc(
		"fnd-mi-001", candidateClass, assertionRecordID, "Import",
		"fd-re-eval-mi-001", "not-an-instant"))
	requireET1Rule(t, err, "E-MALFORMED-VALUE")
}

func TestFoundationUnsafeComponentsFailClosed(t *testing.T) {
	st := newTestStore(t)
	e := newFoundationExecutor(t)
	cases := []struct {
		name string
		req  []byte
	}{
		{"request-id", []byte("request:\n  id: ../fnd-unsafe\n")},
		{"candidate-identifier", foundationRequestDoc(
			"fnd-unsafe-1", candidateClass, "../cand", "Import", "fd-x", "2026-01-03T00:00:00Z")},
		{"record-id", foundationRequestDoc(
			"fnd-unsafe-2", candidateClass, "cand", "Import", "../fd", "2026-01-03T00:00:00Z")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := e.Execute(st, tc.req)
			requireET1Rule(t, err, "E-MALFORMED-VALUE")
		})
	}
}

// --- determinism and re-execution -----------------------------------------------

// TestFoundationDeterminism: identical seeds and identical requests produce
// byte-identical outcome payloads across independent stores (the FD record
// bytes and the outcome surface carry no wall-clock instant).
func TestFoundationDeterminism(t *testing.T) {
	run := func(t *testing.T) []byte {
		st := newTestStore(t)
		seedFixture(t, st, "assertion-positive-full.yaml")
		seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
		seedDoc(t, st, trustPostureFor(t, assertionID, true, ""))
		seedCanonicalCandidate(t, st, "prp-det-001", assertionRecordID, assertionID)
		e := newFoundationExecutor(t)
		payload, err := e.Execute(st, canonicalFoundationRequest("fnd-det-001", assertionRecordID, "fd-re-eval-det-001"))
		if err != nil {
			t.Fatalf("determinism execution: %v", err)
		}
		return payload
	}
	first := run(t)
	second := run(t)
	if !bytes.Equal(first, second) {
		t.Fatalf("execution diverged:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
}

// TestFoundationReExecutionCollidesFailClosed: re-executing the same request
// against the same store collides at persistence and is surfaced — the FD
// record is never overwritten.
func TestFoundationReExecutionCollidesFailClosed(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedCanonicalCandidate(t, st, "prp-coll-001", assertionRecordID, assertionID)
	e := newFoundationExecutor(t)
	req := canonicalFoundationRequest("fnd-coll-001", assertionRecordID, "fd-re-eval-coll-001")

	if _, err := e.Execute(st, req); err != nil {
		t.Fatalf("first execution: %v", err)
	}
	recorded, err := st.Retrieve(store.RecordRef{Class: fdClass, ID: "fd-re-eval-coll-001"})
	if err != nil {
		t.Fatalf("retrieve recorded FD record: %v", err)
	}
	_, err = e.Execute(st, req)
	requireRecordIdentityCollision(t, err)
	after, err := st.Retrieve(store.RecordRef{Class: fdClass, ID: "fd-re-eval-coll-001"})
	if err != nil {
		t.Fatalf("retrieve FD record after collision: %v", err)
	}
	if !bytes.Equal(recorded, after) {
		t.Fatalf("FD record was overwritten by the colliding re-execution")
	}
}

// --- trust consumption and the no-cache discipline -------------------------------

func TestFoundationTrustConsumptionResolvedNone(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, trustPostureFor(t, assertionID, false, ""))
	seedCanonicalCandidate(t, st, "prp-trust-001", assertionRecordID, assertionID)
	e := newFoundationExecutor(t)

	payload, err := e.Execute(st, canonicalFoundationRequest("fnd-trust-001", assertionRecordID, "fd-re-eval-trust-001"))
	if err != nil {
		t.Fatalf("trust consumption execution: %v", err)
	}
	o := foundationOutcomeOf(t, payload)
	if !o.Trust.Consumed || o.Trust.Matched != 1 || o.Trust.Evaluations != 1 {
		t.Fatalf("trust consumption context mismatch: %+v", o.Trust)
	}
	if o.Trust.Resolved != trustNoneLevel || o.Trust.Ambiguous {
		t.Fatalf("None posture must resolve None without ambiguity: %+v", o.Trust)
	}
	if o.FoundationRecord == nil {
		t.Fatalf("None-resolved execution must still record the trigger event: %+v", o)
	}
	// The integrated assessment resolved the same fail-closed None at use.
	if o.Assessment == nil || o.Assessment.TrustResolved != trustNoneLevel {
		t.Fatalf("assessment trust resolution mismatch: %+v", o.Assessment)
	}
}

func TestFoundationTrustNoCacheTriPhase(t *testing.T) {
	// The same foundation executor observes a None posture, a Strong posture,
	// then a None posture again across independent stores: the resolution
	// follows the current record state on every execution; no trust state is
	// held between executions (Trust Never Cached, ADR-0134 D-4).
	e := newFoundationExecutor(t)

	run := func(t *testing.T, usable bool) outcomeDoc {
		st := newTestStore(t)
		seedFixture(t, st, "assertion-positive-full.yaml")
		seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
		seedDoc(t, st, trustPostureFor(t, assertionID, usable, ""))
		seedCanonicalCandidate(t, st, "prp-nc-001", assertionRecordID, assertionID)
		payload, err := e.Execute(st, canonicalFoundationRequest("fnd-nc-001", assertionRecordID, "fd-re-eval-nc-001"))
		if err != nil {
			t.Fatalf("tri-phase execution: %v", err)
		}
		return foundationOutcomeOf(t, payload)
	}

	first := run(t, false)
	if first.Trust.Resolved != trustNoneLevel {
		t.Fatalf("first phase (None) unexpected: %+v", first.Trust)
	}
	second := run(t, true)
	if second.Trust.Resolved != "Strong" {
		t.Fatalf("second phase (Strong) resolution must follow current state: %+v", second.Trust)
	}
	third := run(t, false)
	if third.Trust.Resolved != trustNoneLevel {
		t.Fatalf("third phase (None) must follow current state, never the retained Strong posture: %+v", third.Trust)
	}
}

func TestFoundationTrustDivergenceAmbiguous(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, trustPostureFor(t, assertionID, false, ""))   // None posture
	seedDoc(t, st, trustPostureFor(t, assertionID, true, "002")) // Strong posture
	seedCanonicalCandidate(t, st, "prp-div-001", assertionRecordID, assertionID)
	e := newFoundationExecutor(t)

	payload, err := e.Execute(st, canonicalFoundationRequest("fnd-div-001", assertionRecordID, "fd-re-eval-div-001"))
	if err != nil {
		t.Fatalf("divergence execution: %v", err)
	}
	o := foundationOutcomeOf(t, payload)
	if !o.Trust.Ambiguous || o.Trust.Resolved != trustNoneLevel {
		t.Fatalf("divergent postures must resolve None ambiguous: %+v", o.Trust)
	}
	if o.Trust.Matched != 2 || o.Trust.Evaluations != 2 {
		t.Fatalf("divergence context mismatch: %+v", o.Trust)
	}
	// Fail-closed ambiguity never suppresses the trigger event (the runtime
	// still records; governance decides with the ambiguity evidence attached).
	if o.FoundationRecord == nil {
		t.Fatalf("ambiguous trust must not suppress the trigger event: %+v", o)
	}
}

// --- zero grant paths -----------------------------------------------------------

// TestFoundationZeroGrantPaths: a successful foundation execution leaves
// every register class unchanged except the candidate and FD artefact
// classes, and never mutates any input record (Assessment Never Grants;
// Engines Propose, Governance Decides).
func TestFoundationZeroGrantPaths(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, trustPostureFor(t, assertionID, true, ""))
	seedCanonicalCandidate(t, st, "prp-grant-001", assertionRecordID, assertionID)
	before := enumerationCounts(t, st)

	inputs := []store.RecordRef{
		{Class: "FA-ASSERTION", ID: assertionID},
		{Class: evidenceClass, ID: "ff-evolution-evidence-001"},
		{Class: candidateClass, ID: assertionRecordID},
	}
	snapshots := map[string][]byte{}
	for _, ref := range inputs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			t.Fatalf("retrieve %s: %v", ref.String(), err)
		}
		snapshots[ref.String()] = doc
	}

	e := newFoundationExecutor(t)
	if _, err := e.Execute(st, canonicalFoundationRequest(
		"fnd-grant-001", assertionRecordID, "fd-re-eval-grant-001")); err != nil {
		t.Fatalf("foundation execution: %v", err)
	}

	after := enumerationCounts(t, st)
	for class, count := range after {
		want := before[class]
		switch class {
		case fdClass:
			want++
		}
		if count != want {
			t.Fatalf("store population changed for %s: %d -> %d (grant-path violation)",
				class, before[class], count)
		}
	}
	for _, ref := range inputs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			t.Fatalf("retrieve %s after: %v", ref.String(), err)
		}
		if !bytes.Equal(snapshots[ref.String()], doc) {
			t.Fatalf("execution mutated %s (grant-path violation)", ref.String())
		}
	}
}
