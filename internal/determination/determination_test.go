// Determination runtime unit tests (ECOS-F:7:2): the propose and determine
// surfaces over the filesystem provider — positive paths, persisted record
// verification, content-free denials, closed-key and register-derived gate
// enforcement, determinism and fail-closed re-execution collisions, trust
// consumption and the no-cache discipline, and the zero grant-path
// verification.
package determination

import (
	"bytes"
	"errors"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

const fixturesDir = "../../tests/fixtures/generated"

// --- helpers --------------------------------------------------------------

// newTestStore opens a fresh filesystem provider.
func newTestStore(t *testing.T) store.Store {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return st
}

// newProposeExecutor builds the propose executor or fails the test.
func newProposeExecutor(t *testing.T) *ProposeExecutor {
	t.Helper()
	e, err := NewProposeExecutor()
	if err != nil {
		t.Fatalf("new propose executor: %v", err)
	}
	return e
}

// newDetermineExecutor builds the determine executor or fails the test.
func newDetermineExecutor(t *testing.T) *DetermineExecutor {
	t.Helper()
	e, err := NewDetermineExecutor()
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

// proposeOutcomeOf decodes a propose outcome payload.
func proposeOutcomeOf(t *testing.T, payload []byte) ProposeOutcome {
	t.Helper()
	var o ProposeOutcome
	if err := yaml.Unmarshal(payload, &o); err != nil {
		t.Fatalf("decode propose outcome: %v", err)
	}
	return o
}

// determineOutcomeOf decodes a determine outcome payload.
func determineOutcomeOf(t *testing.T, payload []byte) DetermineOutcome {
	t.Helper()
	var o DetermineOutcome
	if err := yaml.Unmarshal(payload, &o); err != nil {
		t.Fatalf("decode determine outcome: %v", err)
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

// --- request documents -----------------------------------------------------

// proposeRequestDoc renders a propose request document under the closed
// request grammar.
func proposeRequestDoc(id, class, subjectID, toRung, evidenceClass, evidenceID, recordID, generatedAt string) []byte {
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
	b.WriteString("      generated_at: " + generatedAt + "\n")
	return []byte(b.String())
}

// determineRequestDoc renders a determine request document under the closed
// request grammar.
func determineRequestDoc(id, proposalID, outcome, authorityClass, instrument string, roles []string, attribution map[string]string, auditTier, recordID, actRecordedAt string) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + id + "\n")
	b.WriteString("  determination:\n")
	b.WriteString("    proposal:\n")
	b.WriteString("      target_class: " + candidateClass + "\n")
	b.WriteString("      identifier: " + proposalID + "\n")
	b.WriteString("    outcome: " + outcome + "\n")
	b.WriteString("    authority_class: " + authorityClass + "\n")
	b.WriteString("    instrument: " + instrument + "\n")
	b.WriteString("    roles:\n")
	for _, r := range roles {
		b.WriteString("      - " + r + "\n")
	}
	// Attribution keys render sorted for determinism; the runtime parser is
	// order-independent. An empty attribution renders as an explicit empty
	// mapping (the closed grammar requires a mapping node).
	b.WriteString("    attribution:\n")
	if len(attribution) == 0 {
		b.WriteString("      {}\n")
	} else {
		keys := make([]string, 0, len(attribution))
		for k := range attribution {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			b.WriteString("      " + k + ": " + attribution[k] + "\n")
		}
	}
	b.WriteString("    audit_tier: " + auditTier + "\n")
	b.WriteString("    record:\n")
	b.WriteString("      id: " + recordID + "\n")
	b.WriteString("      act_recorded_at: " + actRecordedAt + "\n")
	return []byte(b.String())
}

// canonicalDeterminationRequest renders the canonical determine request used
// across tests (Acceptance / Promotion / Approver / Governed Audit).
func canonicalDeterminationRequest(id, proposalID, recordID, actRecordedAt string) []byte {
	return determineRequestDoc(id, proposalID, "accepted", "Acceptance", "Promotion",
		[]string{"Approver"}, map[string]string{"Approved By": "ECOS-F Governance Authority"},
		"Governed Audit", recordID, actRecordedAt)
}

// --- fixture documents -----------------------------------------------------

const (
	assertionID          = "asrt-positive-001"
	relationshipID       = "fa-relationship-001"
	assertionRungFrom    = "Evidenced"
	assertionRungTo      = "Authorised"
	relationshipRungFrom = "Proposed"
	relationshipRungTo   = "Evidenced"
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

// meshAssertionDoc crafts a Mesh-classified assertion: the B-7 Mesh
// reservation gate refuses its access fail-closed.
func meshAssertionDoc(t *testing.T) []byte {
	t.Helper()
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Id: asrt-positive-001", "Id: asrt-mesh-001")
	return replace(t, doc, "Visibility Classification: Standard", "Visibility Classification: Mesh")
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
// verification.
type candidateEnvelope struct {
	Revision int             `yaml:"revision"`
	Type     string          `yaml:"type"`
	Object   candidateObject `yaml:"object"`
}

// governanceEnvelope decodes a persisted FB-GOVERNANCE-RECORDS record for
// verification.
type governanceEnvelope struct {
	Revision int              `yaml:"revision"`
	Type     string           `yaml:"type"`
	Object   governanceObject `yaml:"object"`
}

// seedCanonicalProposal runs one canonical successful propose execution and
// returns the outcome.
func seedCanonicalProposal(t *testing.T, st store.Store, reqID, recordID string) ProposeOutcome {
	t.Helper()
	e := newProposeExecutor(t)
	payload, err := e.Execute(st, proposeRequestDoc(reqID, "FA-ASSERTION", assertionID,
		assertionRungTo, evidenceClass, "ff-evolution-evidence-001", recordID, "2026-01-01T00:00:00Z"))
	if err != nil {
		t.Fatalf("canonical propose execution: %v", err)
	}
	return proposeOutcomeOf(t, payload)
}

// --- positive paths --------------------------------------------------------

// TestProposeAssertionPositive (S-3/S-4): the propose surface observes the
// stored Fact Status surface and the realised evidence and emits exactly one
// governance-bound STATUS-EVOLUTION-PROPOSAL with full provenance, persisting
// the FF-EVOLUTION-CANDIDATE artefact with round-trip verification.
func TestProposeAssertionPositive(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, trustPostureFor(t, assertionID, true, ""))
	e := newProposeExecutor(t)

	payload, err := e.Execute(st, proposeRequestDoc("prp-evo-001", "FA-ASSERTION", assertionID,
		assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "ff-evolution-candidate-001", "2026-01-01T00:00:00Z"))
	if err != nil {
		t.Fatalf("propose execution: %v", err)
	}
	o := proposeOutcomeOf(t, payload)

	if o.Kind != "propose" || o.Request.ID != "prp-evo-001" {
		t.Fatalf("outcome request echo mismatch: %+v", o.Request)
	}
	if o.Provenance.Revision != 18 || o.Provenance.Discipline == "" || o.Provenance.Authority == "" {
		t.Fatalf("provenance mismatch: %+v", o.Provenance)
	}
	if !o.Subject.Realised || o.Subject.TargetClass != "FA-ASSERTION" || o.Subject.Identifier != assertionID {
		t.Fatalf("subject context mismatch: %+v", o.Subject)
	}
	if !o.Evidence.Realised || o.Evidence.TargetClass != evidenceClass || o.Evidence.Identifier != "ff-evolution-evidence-001" {
		t.Fatalf("evidence context mismatch: %+v", o.Evidence)
	}
	if o.Transition == nil || o.Transition.Field != "Fact Status" || o.Transition.From != assertionRungFrom ||
		o.Transition.To != assertionRungTo || o.Transition.Direction != "promotion" {
		t.Fatalf("transition context mismatch: %+v", o.Transition)
	}
	// Trust consumed at use against the matched Strong posture.
	if !o.Trust.Consumed || o.Trust.Resolved != "Strong" || o.Trust.Matched != 1 || o.Trust.Evaluations != 1 || o.Trust.Ambiguous {
		t.Fatalf("trust context mismatch: %+v", o.Trust)
	}
	// The B-7 access surface is ratified for FA-ASSERTION.
	if !o.Visibility.Gated || o.Visibility.Denied {
		t.Fatalf("visibility context mismatch: %+v", o.Visibility)
	}
	if len(o.Proposals) != 1 {
		t.Fatalf("proposals %d, want exactly one status-evolution proposal", len(o.Proposals))
	}
	p := o.Proposals[0]
	if p.Type != statusEvolutionProposalType || !p.Governance {
		t.Fatalf("proposal posture mismatch: %+v", p)
	}
	if p.Subject != "FA-ASSERTION/"+assertionID {
		t.Fatalf("proposal subject mismatch: %q", p.Subject)
	}
	wantInputs := []string{"FA-ASSERTION/" + assertionID, evidenceClass + "/ff-evolution-evidence-001"}
	if len(p.Inputs) != 2 || p.Inputs[0] != wantInputs[0] || p.Inputs[1] != wantInputs[1] {
		t.Fatalf("proposal inputs mismatch: %+v", p.Inputs)
	}
	// Basis provenance: the stored status surface carried verbatim as the
	// subject basis and the evidence Reason/Summary carried verbatim.
	if len(p.Basis) != 2 || p.Basis[0].Ref != wantInputs[0] || p.Basis[1].Ref != wantInputs[1] {
		t.Fatalf("proposal basis mismatch: %+v", p.Basis)
	}
	if len(p.Basis[0].Fields) != 1 || p.Basis[0].Fields[0].Name != "Fact Status" ||
		p.Basis[0].Fields[0].Node.Value != assertionRungFrom {
		t.Fatalf("subject basis field mismatch: %+v", p.Basis[0].Fields)
	}
	var reason, summary string
	for _, f := range p.Basis[1].Fields {
		switch f.Name {
		case "Reason":
			reason = f.Node.Value
		case "Summary":
			summary = f.Node.Value
		}
	}
	if reason != "reason" || summary != "summary" {
		t.Fatalf("evidence basis fields not carried verbatim: %+v", p.Basis[1].Fields)
	}
	if !strings.Contains(p.Detail, "Assessment never grants") ||
		!strings.Contains(p.Detail, "governance decides") ||
		!strings.Contains(p.Detail, "promotion from "+assertionRungFrom+" to "+assertionRungTo) {
		t.Fatalf("proposal detail lacks doctrine provenance: %q", p.Detail)
	}
	// T-10 posture: the digest covers the proposal lines deterministically.
	if o.ProposalDigest != digestProposals(o.Proposals) || len(o.ProposalDigest) != 64 {
		t.Fatalf("proposal digest mismatch: %s", o.ProposalDigest)
	}
	// Persistence evidence with round-trip verification.
	if o.RecordRef != candidateClass+"/ff-evolution-candidate-001" ||
		len(o.RecordSHA256) != 64 || !o.RoundTripVerified {
		t.Fatalf("persistence evidence mismatch: %+v", o)
	}
}

// TestProposeCandidateRecordVerification: the persisted FF-EVOLUTION-CANDIDATE
// record carries the proposed change and never mutates the subject (E-3/E-4).
func TestProposeCandidateRecordVerification(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	subjectBefore, err := st.Retrieve(store.RecordRef{Class: "FA-ASSERTION", ID: assertionID})
	if err != nil {
		t.Fatalf("retrieve subject: %v", err)
	}

	seedCanonicalProposal(t, st, "prp-rec-001", "ff-evolution-candidate-001")

	doc, err := st.Retrieve(store.RecordRef{Class: candidateClass, ID: "ff-evolution-candidate-001"})
	if err != nil {
		t.Fatalf("retrieve candidate: %v", err)
	}
	var env candidateEnvelope
	if err := yaml.Unmarshal(doc, &env); err != nil {
		t.Fatalf("decode candidate record: %v", err)
	}
	if env.Revision != 18 || env.Type != candidateClass {
		t.Fatalf("candidate envelope mismatch: %+v", env)
	}
	obj := env.Object
	if obj.Id != "ff-evolution-candidate-001" ||
		obj.Subject.TargetClass != "FA-ASSERTION" || obj.Subject.Identifier != assertionID ||
		obj.ChangeType != "StatusEvolution" ||
		obj.Evidence.TargetClass != evidenceClass || obj.Evidence.Identifier != "ff-evolution-evidence-001" {
		t.Fatalf("candidate object mismatch: %+v", obj)
	}
	if obj.SuggestedChange == nil || obj.SuggestedChange.Field != "Fact Status" ||
		obj.SuggestedChange.From != assertionRungFrom || obj.SuggestedChange.To != assertionRungTo ||
		obj.SuggestedChange.Direction != "promotion" {
		t.Fatalf("suggested change mismatch: %+v", obj.SuggestedChange)
	}
	if obj.GeneratedAt != "2026-01-01T00:00:00Z" || obj.Metadata == nil {
		t.Fatalf("candidate instants/metadata mismatch: %+v", obj)
	}
	// The subject's stored status surface is untouched (no runtime mutation).
	subjectAfter, err := st.Retrieve(store.RecordRef{Class: "FA-ASSERTION", ID: assertionID})
	if err != nil {
		t.Fatalf("retrieve subject after: %v", err)
	}
	if !bytes.Equal(subjectBefore, subjectAfter) {
		t.Fatalf("subject record mutated by propose execution")
	}
}

// TestProposeRelationshipPositive: the second ratified subject surface
// (FA-RELATIONSHIP, ADR-0118 D-8) proposes over its own register-derived
// ladder; the class carries no ratified B-7 access surface, so visibility is
// recorded unevaluated, never resolved runtime-side.
func TestProposeRelationshipPositive(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "fa-relationship-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-RELATIONSHIP", relationshipID, ""))
	e := newProposeExecutor(t)

	payload, err := e.Execute(st, proposeRequestDoc("prp-rel-001", "FA-RELATIONSHIP", relationshipID,
		relationshipRungTo, evidenceClass, "ff-evolution-evidence-001", "ff-evolution-candidate-rel-001", "2026-01-01T00:00:00Z"))
	if err != nil {
		t.Fatalf("relationship propose execution: %v", err)
	}
	o := proposeOutcomeOf(t, payload)

	if o.Transition == nil || o.Transition.Field != "Relationship Acceptance State" ||
		o.Transition.From != relationshipRungFrom || o.Transition.To != relationshipRungTo ||
		o.Transition.Direction != "promotion" {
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
	if len(o.Proposals) != 1 || !o.Proposals[0].Governance ||
		o.Proposals[0].Subject != "FA-RELATIONSHIP/"+relationshipID {
		t.Fatalf("relationship proposal mismatch: %+v", o.Proposals)
	}
}

// --- determine positive path -------------------------------------------------

// TestDeterminePositive: the determination surface transcribes the governance
// act verbatim into a clerical FB-GOVERNANCE-RECORDS artefact without
// mutating the proposal or subject.
func TestDeterminePositive(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, trustPostureFor(t, assertionID, true, ""))
	seedCanonicalProposal(t, st, "prp-det-001", "ff-evolution-candidate-001")

	proposalBefore, err := st.Retrieve(store.RecordRef{Class: candidateClass, ID: "ff-evolution-candidate-001"})
	if err != nil {
		t.Fatalf("retrieve proposal: %v", err)
	}
	subjectBefore, err := st.Retrieve(store.RecordRef{Class: "FA-ASSERTION", ID: assertionID})
	if err != nil {
		t.Fatalf("retrieve subject: %v", err)
	}

	e := newDetermineExecutor(t)
	payload, err := e.Execute(st, canonicalDeterminationRequest(
		"det-001", "ff-evolution-candidate-001", "fb-governance-records-001", "2026-01-02T00:00:00Z"))
	if err != nil {
		t.Fatalf("determine execution: %v", err)
	}
	o := determineOutcomeOf(t, payload)

	if o.Kind != "determine" || o.Request.ID != "det-001" {
		t.Fatalf("outcome request echo mismatch: %+v", o.Request)
	}
	if !o.Proposal.Realised || o.Proposal.TargetClass != candidateClass || o.Proposal.Identifier != "ff-evolution-candidate-001" {
		t.Fatalf("proposal context mismatch: %+v", o.Proposal)
	}
	if o.Subject == nil || !o.Subject.Realised || o.Subject.TargetClass != "FA-ASSERTION" || o.Subject.Identifier != assertionID {
		t.Fatalf("subject context mismatch: %+v", o.Subject)
	}
	if o.Decision != "accepted" || o.AuthorityClass != "Acceptance" || o.Instrument != "Promotion" ||
		len(o.Roles) != 1 || o.Roles[0] != "Approver" || o.AuditTier != "Governed Audit" {
		t.Fatalf("governance transcription mismatch: %+v", o)
	}
	if o.Record.ID != "fb-governance-records-001" || o.Record.ActRecordedAt != "2026-01-02T00:00:00Z" {
		t.Fatalf("record context mismatch: %+v", o.Record)
	}
	if !o.Trust.Consumed || o.Trust.Resolved != "Strong" || o.Trust.Matched != 1 {
		t.Fatalf("trust context mismatch: %+v", o.Trust)
	}
	if !o.Visibility.Gated || o.Visibility.Denied {
		t.Fatalf("visibility context mismatch: %+v", o.Visibility)
	}
	// A determination emits no proposal of its own.
	if len(o.Proposals) != 0 {
		t.Fatalf("determine must emit no proposal: %+v", o.Proposals)
	}
	if o.RecordRef != governanceClass+"/fb-governance-records-001" ||
		len(o.RecordSHA256) != 64 || !o.RoundTripVerified {
		t.Fatalf("persistence evidence mismatch: %+v", o)
	}

	// The governance record transcribes the act verbatim.
	doc, err := st.Retrieve(store.RecordRef{Class: governanceClass, ID: "fb-governance-records-001"})
	if err != nil {
		t.Fatalf("retrieve governance record: %v", err)
	}
	var genv governanceEnvelope
	if err := yaml.Unmarshal(doc, &genv); err != nil {
		t.Fatalf("decode governance record: %v", err)
	}
	if genv.Revision != 18 || genv.Type != governanceClass {
		t.Fatalf("governance envelope mismatch: %+v", genv)
	}
	g := genv.Object
	if g.Id != "fb-governance-records-001" || g.AuthorityClass != "Acceptance" ||
		g.GoverningInstrument != "Promotion" || len(g.Roles) != 1 || g.Roles[0].Role != "Approver" ||
		g.AuditTier != "Governed Audit" || g.ActRecordedAt != "2026-01-02T00:00:00Z" {
		t.Fatalf("governance object mismatch: %+v", g)
	}
	if g.Attribution["Approved By"] != "ECOS-F Governance Authority" {
		t.Fatalf("attribution mismatch: %+v", g.Attribution)
	}
	if g.GovernanceAct == nil ||
		g.GovernanceAct.Proposal != candidateClass+"/ff-evolution-candidate-001" ||
		g.GovernanceAct.Subject != "FA-ASSERTION/"+assertionID ||
		g.GovernanceAct.Decision != "accepted" ||
		g.GovernanceAct.TrustResolved != "Strong" {
		t.Fatalf("governance act mismatch: %+v", g.GovernanceAct)
	}

	// The proposal and subject records are never mutated by a determination.
	proposalAfter, err := st.Retrieve(store.RecordRef{Class: candidateClass, ID: "ff-evolution-candidate-001"})
	if err != nil {
		t.Fatalf("retrieve proposal after: %v", err)
	}
	subjectAfter, err := st.Retrieve(store.RecordRef{Class: "FA-ASSERTION", ID: assertionID})
	if err != nil {
		t.Fatalf("retrieve subject after: %v", err)
	}
	if !bytes.Equal(proposalBefore, proposalAfter) || !bytes.Equal(subjectBefore, subjectAfter) {
		t.Fatalf("determination mutated the proposal or subject record")
	}
}

// --- content-free denials (nothing persists) ---------------------------------

func TestProposeSubjectNotRealisedDenial(t *testing.T) {
	st := newTestStore(t)
	e := newProposeExecutor(t)
	before := enumerationCounts(t, st)

	payload, err := e.Execute(st, proposeRequestDoc("prp-abs-001", "FA-ASSERTION", "asrt-absent-999",
		assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "ff-evolution-candidate-abs-001", "2026-01-01T00:00:00Z"))
	if err != nil {
		t.Fatalf("absent-subject execution: %v", err)
	}
	o := proposeOutcomeOf(t, payload)
	if !o.Denial || !strings.Contains(o.DenialReason, "subject is not a realised record") {
		t.Fatalf("absent subject must deny content-free: %+v", o)
	}
	if o.Subject.Realised || o.Evidence.Realised || o.Transition != nil {
		t.Fatalf("denial must report no realised context: %+v", o)
	}
	if len(o.Proposals) != 0 || o.Trust.Consumed || o.RecordRef != "" {
		t.Fatalf("denial must be content-free: %+v", o)
	}
	after := enumerationCounts(t, st)
	for class, count := range before {
		if after[class] != count {
			t.Fatalf("denial persisted records for %s: %d -> %d", class, count, after[class])
		}
	}
}

func TestProposeEvidenceNotRealisedDenial(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newProposeExecutor(t)
	before := enumerationCounts(t, st)

	payload, err := e.Execute(st, proposeRequestDoc("prp-absev-001", "FA-ASSERTION", assertionID,
		assertionRungTo, evidenceClass, "ff-evolution-evidence-absent", "ff-evolution-candidate-absev-001", "2026-01-01T00:00:00Z"))
	if err != nil {
		t.Fatalf("absent-evidence execution: %v", err)
	}
	o := proposeOutcomeOf(t, payload)
	if !o.Denial || !strings.Contains(o.DenialReason, "evidence is not a realised record") {
		t.Fatalf("absent evidence must deny content-free: %+v", o)
	}
	if !o.Subject.Realised || o.Evidence.Realised || o.Transition != nil {
		t.Fatalf("denial context mismatch: %+v", o)
	}
	after := enumerationCounts(t, st)
	for class, count := range before {
		if after[class] != count {
			t.Fatalf("denial persisted records for %s: %d -> %d", class, count, after[class])
		}
	}
}

func TestDetermineProposalNotRealisedDenial(t *testing.T) {
	st := newTestStore(t)
	e := newDetermineExecutor(t)
	before := enumerationCounts(t, st)

	payload, err := e.Execute(st, canonicalDeterminationRequest(
		"det-abs-001", "ff-evolution-candidate-absent", "fb-governance-records-abs-001", "2026-01-02T00:00:00Z"))
	if err != nil {
		t.Fatalf("absent-proposal execution: %v", err)
	}
	o := determineOutcomeOf(t, payload)
	if !o.Denial || !strings.Contains(o.DenialReason, "proposal is not a realised record") {
		t.Fatalf("absent proposal must deny content-free: %+v", o)
	}
	if o.Proposal.Realised || o.Subject != nil || o.Decision != "" || o.RecordRef != "" {
		t.Fatalf("denial must omit the subject surface and all transcription: %+v", o)
	}
	after := enumerationCounts(t, st)
	for class, count := range before {
		if after[class] != count {
			t.Fatalf("denial persisted records for %s: %d -> %d", class, count, after[class])
		}
	}
}

func TestDetermineSubjectNotRealisedDenial(t *testing.T) {
	// A candidate whose subject is absent: the determination denies with the
	// proposal reported realised and the subject reported unrealised.
	st := newTestStore(t)
	candReq := ProposeRequest{
		ID:           "prp-orphan-001",
		Subject:      Subject{Class: "FA-ASSERTION", ID: "asrt-absent-999"},
		TransitionTo: assertionRungTo,
		Evidence:     Subject{Class: evidenceClass, ID: "ff-evolution-evidence-001"},
		RecordID:     "ff-evolution-candidate-orphan-001",
		GeneratedAt:  "2026-01-01T00:00:00Z",
	}
	cand, err := buildCandidateDocument(candReq, "Fact Status", assertionRungFrom, assertionRungTo, "promotion")
	if err != nil {
		t.Fatalf("craft orphan candidate: %v", err)
	}
	seedDoc(t, st, cand)
	e := newDetermineExecutor(t)

	payload, err := e.Execute(st, canonicalDeterminationRequest(
		"det-orphan-001", "ff-evolution-candidate-orphan-001", "fb-governance-records-orphan-001", "2026-01-02T00:00:00Z"))
	if err != nil {
		t.Fatalf("orphan-subject execution: %v", err)
	}
	o := determineOutcomeOf(t, payload)
	if !o.Denial || !strings.Contains(o.DenialReason, "subject is not a realised record") {
		t.Fatalf("absent subject must deny content-free: %+v", o)
	}
	if !o.Proposal.Realised || o.Subject == nil || o.Subject.Realised {
		t.Fatalf("denial context mismatch: %+v", o)
	}
	if o.Decision != "" || o.RecordRef != "" {
		t.Fatalf("denial must carry no transcription: %+v", o)
	}
}

// TestVisibilityDeniedContentFree: a Mesh-classified subject refuses at
// access; both surfaces deny uniformly and content-free (ADR-0133 D-9).
func TestVisibilityDeniedContentFree(t *testing.T) {
	t.Run("propose", func(t *testing.T) {
		st := newTestStore(t)
		seedDoc(t, st, meshAssertionDoc(t))
		seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", "asrt-mesh-001", ""))
		e := newProposeExecutor(t)
		before := enumerationCounts(t, st)

		payload, err := e.Execute(st, proposeRequestDoc("prp-den-001", "FA-ASSERTION", "asrt-mesh-001",
			assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "ff-evolution-candidate-den-001", "2026-01-01T00:00:00Z"))
		if err != nil {
			t.Fatalf("visibility-denied execution: %v", err)
		}
		o := proposeOutcomeOf(t, payload)
		if !o.Denial || !strings.Contains(o.DenialReason, "visibility") {
			t.Fatalf("refused access must deny content-free: %+v", o)
		}
		if !o.Subject.Realised || !o.Visibility.Gated || !o.Visibility.Denied {
			t.Fatalf("visibility-denied context mismatch: %+v", o)
		}
		if len(o.Proposals) != 0 || o.Trust.Consumed || o.RecordRef != "" {
			t.Fatalf("denied execution must propose nothing and persist nothing: %+v", o)
		}
		after := enumerationCounts(t, st)
		for class, count := range before {
			if after[class] != count {
				t.Fatalf("denial persisted records for %s: %d -> %d", class, count, after[class])
			}
		}
	})
	t.Run("determine", func(t *testing.T) {
		st := newTestStore(t)
		seedDoc(t, st, meshAssertionDoc(t))
		candReq := ProposeRequest{
			ID:           "prp-den-002",
			Subject:      Subject{Class: "FA-ASSERTION", ID: "asrt-mesh-001"},
			TransitionTo: assertionRungTo,
			Evidence:     Subject{Class: evidenceClass, ID: "ff-evolution-evidence-001"},
			RecordID:     "ff-evolution-candidate-den-002",
			GeneratedAt:  "2026-01-01T00:00:00Z",
		}
		cand, err := buildCandidateDocument(candReq, "Fact Status", assertionRungFrom, assertionRungTo, "promotion")
		if err != nil {
			t.Fatalf("craft candidate: %v", err)
		}
		seedDoc(t, st, cand)
		e := newDetermineExecutor(t)

		payload, err := e.Execute(st, canonicalDeterminationRequest(
			"det-den-001", "ff-evolution-candidate-den-002", "fb-governance-records-den-001", "2026-01-02T00:00:00Z"))
		if err != nil {
			t.Fatalf("visibility-denied determination: %v", err)
		}
		o := determineOutcomeOf(t, payload)
		if !o.Denial || !strings.Contains(o.DenialReason, "visibility") {
			t.Fatalf("refused access must deny content-free: %+v", o)
		}
		if !o.Proposal.Realised || o.Subject == nil || !o.Subject.Realised ||
			!o.Visibility.Gated || !o.Visibility.Denied {
			t.Fatalf("visibility-denied context mismatch: %+v", o)
		}
		if o.Decision != "" || o.RecordRef != "" {
			t.Fatalf("denied determination must persist nothing: %+v", o)
		}
	})
}

// --- closed-key and gate enforcement -----------------------------------------

func TestUnknownRootKey(t *testing.T) {
	st := newTestStore(t)
	e := newProposeExecutor(t)
	_, err := e.Execute(st, []byte("requests:\n  id: prp-bad-root\n"))
	requireET1Rule(t, err, "E-ENVELOPE")
}

func TestDuplicateRootKey(t *testing.T) {
	st := newTestStore(t)
	e := newProposeExecutor(t)
	_, err := e.Execute(st, []byte("request:\n  id: prp-dup-root\nrequest:\n  id: prp-dup-root\n"))
	requireET1Rule(t, err, "E-DUPLICATE-KEY")
}

func TestUnknownBodyKey(t *testing.T) {
	st := newTestStore(t)
	e := newProposeExecutor(t)
	_, err := e.Execute(st, []byte("request:\n  id: prp-bad-body\n  scope: x\n"))
	requireET1Rule(t, err, "E-UNKNOWN-FIELD")
}

func TestMalformedRequestYAML(t *testing.T) {
	st := newTestStore(t)
	e := newProposeExecutor(t)
	_, err := e.Execute(st, []byte("request: [unclosed"))
	requireET1Rule(t, err, "E-MALFORMED-VALUE")
}

func TestMissingProposalMapping(t *testing.T) {
	st := newTestStore(t)
	e := newProposeExecutor(t)
	_, err := e.Execute(st, []byte("request:\n  id: prp-noprop\n"))
	requireET1Rule(t, err, "E-MISSING-REQUIRED")
}

func TestMissingTransitionKey(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	e := newProposeExecutor(t)
	_, err := e.Execute(st, []byte(
		"request:\n  id: prp-notrans\n  proposal:\n    subject:\n      target_class: FA-ASSERTION\n"+
			"      identifier: "+assertionID+"\n    evidence:\n      target_class: "+evidenceClass+"\n"+
			"      identifier: ff-evolution-evidence-001\n    record:\n      id: c-1\n"+
			"      generated_at: 2026-01-01T00:00:00Z\n"))
	requireET1Rule(t, err, "E-MISSING-REQUIRED")
}

func TestUnknownProposalLevelKey(t *testing.T) {
	st := newTestStore(t)
	e := newProposeExecutor(t)
	_, err := e.Execute(st, []byte(
		"request:\n  id: prp-bad-key\n  proposal:\n    subject:\n      target_class: FA-ASSERTION\n"+
			"      identifier: x\n    scope: y\n"))
	requireET1Rule(t, err, "E-UNKNOWN-FIELD")
}

func TestDuplicateProposalLevelKey(t *testing.T) {
	st := newTestStore(t)
	e := newProposeExecutor(t)
	_, err := e.Execute(st, []byte(
		"request:\n  id: prp-dup-key\n  proposal:\n    subject:\n      target_class: FA-ASSERTION\n"+
			"      identifier: x\n    subject:\n      target_class: FA-ASSERTION\n      identifier: y\n"))
	requireET1Rule(t, err, "E-DUPLICATE-KEY")
}

func TestUnknownRungFailsClosed(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newProposeExecutor(t)
	_, err := e.Execute(st, proposeRequestDoc("prp-enum-001", "FA-ASSERTION", assertionID,
		"Transcendent", evidenceClass, "ff-evolution-evidence-001", "c-1", "2026-01-01T00:00:00Z"))
	requireET1Rule(t, err, "E-ENUM-MEMBERSHIP")
}

func TestSubjectClassGate(t *testing.T) {
	cases := []struct {
		name  string
		class string
	}{
		{"collection", "FA-COLLECTION"},
		{"engram", "FA-ENGRAM"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := newTestStore(t)
			e := newProposeExecutor(t)
			_, err := e.Execute(st, proposeRequestDoc("prp-gate-"+tc.name, tc.class, "x-1",
				assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "c-"+tc.name, "2026-01-01T00:00:00Z"))
			requireET1Rule(t, err, "E-REF-TYPING")
		})
	}
}

func TestEvidenceClassGate(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newProposeExecutor(t)
	_, err := e.Execute(st, proposeRequestDoc("prp-evgate-001", "FA-ASSERTION", assertionID,
		assertionRungTo, "FF-EVOLUTION-STATE", "ff-evolution-state-001", "c-1", "2026-01-01T00:00:00Z"))
	requireET1Rule(t, err, "E-REF-TYPING")
}

func TestRedundantTransitionFailsClosed(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	e := newProposeExecutor(t)
	_, err := e.Execute(st, proposeRequestDoc("prp-same-001", "FA-ASSERTION", assertionID,
		assertionRungFrom, evidenceClass, "ff-evolution-evidence-001", "c-1", "2026-01-01T00:00:00Z"))
	requireET1Rule(t, err, "E-REDUNDANT-TRANSITION")
}

func TestEvidenceSubjectMismatch(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "fa-relationship-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	e := newProposeExecutor(t)
	_, err := e.Execute(st, proposeRequestDoc("prp-mism-001", "FA-RELATIONSHIP", relationshipID,
		relationshipRungTo, evidenceClass, "ff-evolution-evidence-001", "c-1", "2026-01-01T00:00:00Z"))
	requireET1Rule(t, err, "E-EVIDENCE-SUBJECT-MISMATCH")
}

func TestUnsafeComponentsFailClosed(t *testing.T) {
	t.Run("identifier", func(t *testing.T) {
		st := newTestStore(t)
		e := newProposeExecutor(t)
		_, err := e.Execute(st, proposeRequestDoc("prp-uns-001", "FA-ASSERTION", "../escape",
			assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "c-1", "2026-01-01T00:00:00Z"))
		requireET1Rule(t, err, "E-MALFORMED-VALUE")
	})
	t.Run("record-id", func(t *testing.T) {
		st := newTestStore(t)
		e := newProposeExecutor(t)
		_, err := e.Execute(st, proposeRequestDoc("prp-uns-002", "FA-ASSERTION", assertionID,
			assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "a/../b", "2026-01-01T00:00:00Z"))
		requireET1Rule(t, err, "E-MALFORMED-VALUE")
	})
	t.Run("request-id", func(t *testing.T) {
		st := newTestStore(t)
		e := newProposeExecutor(t)
		_, err := e.Execute(st, proposeRequestDoc("../bad", "FA-ASSERTION", assertionID,
			assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "c-1", "2026-01-01T00:00:00Z"))
		requireET1Rule(t, err, "E-MALFORMED-VALUE")
	})
}

func TestMalformedInstantFailsClosed(t *testing.T) {
	st := newTestStore(t)
	e := newProposeExecutor(t)
	_, err := e.Execute(st, proposeRequestDoc("prp-inst-001", "FA-ASSERTION", assertionID,
		assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "c-1", "yesterday"))
	requireET1Rule(t, err, "E-MALFORMED-VALUE")
}

// TestDetermineGatesFailClosed: the closed governance-outcome set, the
// register-declared taxonomies, the ratified proposal class and the ratified
// attribution names all fail closed at parse (INV-3; F:7.9).
func TestDetermineGatesFailClosed(t *testing.T) {
	cases := []struct {
		name     string
		outcome  string
		auth     string
		instr    string
		roles    []string
		attrib   map[string]string
		tier     string
		proposal string
		wantRule string
	}{
		{"outcome", "ratified", "Acceptance", "Promotion", []string{"Approver"},
			map[string]string{"Approved By": "A"}, "Governed Audit", candidateClass, "E-ENUM-MEMBERSHIP"},
		{"authority-class", "accepted", "Omniscience", "Promotion", []string{"Approver"},
			map[string]string{"Approved By": "A"}, "Governed Audit", candidateClass, "E-ENUM-MEMBERSHIP"},
		{"instrument", "accepted", "Acceptance", "Decree", []string{"Approver"},
			map[string]string{"Approved By": "A"}, "Governed Audit", candidateClass, "E-ENUM-MEMBERSHIP"},
		{"role", "accepted", "Acceptance", "Promotion", []string{"Sovereign"},
			map[string]string{"Approved By": "A"}, "Governed Audit", candidateClass, "E-ENUM-MEMBERSHIP"},
		{"audit-tier", "accepted", "Acceptance", "Promotion", []string{"Approver"},
			map[string]string{"Approved By": "A"}, "Unchecked", candidateClass, "E-ENUM-MEMBERSHIP"},
		{"attribution-name", "accepted", "Acceptance", "Promotion", []string{"Approver"},
			map[string]string{"Decided By": "A"}, "Governed Audit", candidateClass, "E-ENUM-MEMBERSHIP"},
		{"proposal-class", "accepted", "Acceptance", "Promotion", []string{"Approver"},
			map[string]string{"Approved By": "A"}, "Governed Audit", governanceClass, "E-REF-TYPING"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := newTestStore(t)
			e := newDetermineExecutor(t)
			payload := determineRequestDoc("det-gate-"+tc.name, "c-1", tc.outcome, tc.auth,
				tc.instr, tc.roles, tc.attrib, tc.tier, "g-1", "2026-01-02T00:00:00Z")
			if tc.proposal != candidateClass {
				payload = replace(t, payload, "target_class: "+candidateClass, "target_class: "+tc.proposal)
			}
			_, err := e.Execute(st, payload)
			requireET1Rule(t, err, tc.wantRule)
		})
	}
}

func TestDetermineMissingAttribution(t *testing.T) {
	st := newTestStore(t)
	e := newDetermineExecutor(t)
	payload := determineRequestDoc("det-noattr", "c-1", "accepted", "Acceptance", "Promotion",
		[]string{"Approver"}, map[string]string{}, "Governed Audit", "g-1", "2026-01-02T00:00:00Z")
	_, err := e.Execute(st, payload)
	requireET1Rule(t, err, "E-MISSING-REQUIRED")
}

func TestDetermineRolesNotSequence(t *testing.T) {
	st := newTestStore(t)
	e := newDetermineExecutor(t)
	_, err := e.Execute(st, []byte(
		"request:\n  id: det-roles\n  determination:\n    proposal:\n      target_class: "+candidateClass+"\n"+
			"      identifier: c-1\n    outcome: accepted\n    authority_class: Acceptance\n"+
			"    instrument: Promotion\n    roles: Approver\n    attribution:\n      Approved By: A\n"+
			"    audit_tier: Governed Audit\n    record:\n      id: g-1\n"+
			"      act_recorded_at: 2026-01-02T00:00:00Z\n"))
	requireET1Rule(t, err, "E-ENVELOPE")
}

// --- determinism and fail-closed re-execution ---------------------------------

// TestDeterminism: identical seeds and identical requests over independent
// stores produce byte-identical outcome payloads (no wall-clock instant
// enters any outcome; all instants are caller-supplied).
func TestDeterminism(t *testing.T) {
	req := proposeRequestDoc("prp-det-001", "FA-ASSERTION", assertionID,
		assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "ff-evolution-candidate-det-001", "2026-01-01T00:00:00Z")
	run := func(t *testing.T) []byte {
		st := newTestStore(t)
		seedFixture(t, st, "assertion-positive-full.yaml")
		seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
		seedDoc(t, st, trustPostureFor(t, assertionID, true, ""))
		e := newProposeExecutor(t)
		payload, err := e.Execute(st, req)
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

// TestReExecutionCollidesFailClosed: re-executing the same request against
// the same store collides at persistence and is surfaced — the candidate
// record is never overwritten.
func TestReExecutionCollidesFailClosed(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	e := newProposeExecutor(t)
	req := proposeRequestDoc("prp-coll-001", "FA-ASSERTION", assertionID,
		assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "ff-evolution-candidate-coll-001", "2026-01-01T00:00:00Z")

	if _, err := e.Execute(st, req); err != nil {
		t.Fatalf("first execution: %v", err)
	}
	_, err := e.Execute(st, req)
	requireRecordIdentityCollision(t, err)
}

// --- trust consumption and the no-cache discipline -----------------------------

func TestTrustConsumptionResolvedNone(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, trustPostureFor(t, assertionID, false, ""))
	e := newProposeExecutor(t)

	payload, err := e.Execute(st, proposeRequestDoc("prp-trust-001", "FA-ASSERTION", assertionID,
		assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "ff-evolution-candidate-trust-001", "2026-01-01T00:00:00Z"))
	if err != nil {
		t.Fatalf("trust consumption execution: %v", err)
	}
	o := proposeOutcomeOf(t, payload)
	if !o.Trust.Consumed || o.Trust.Matched != 1 || o.Trust.Evaluations != 1 {
		t.Fatalf("trust consumption context mismatch: %+v", o.Trust)
	}
	if o.Trust.Resolved != trustNoneLevel || o.Trust.Ambiguous {
		t.Fatalf("None posture must resolve None without ambiguity: %+v", o.Trust)
	}
	if len(o.Proposals) != 1 {
		t.Fatalf("None-resolved execution must still propose exactly once: %+v", o.Proposals)
	}
}

func TestTrustNoCacheTriPhase(t *testing.T) {
	// The same propose executor observes a None posture, a Strong posture,
	// then a None posture again across independent stores: the resolution
	// follows the current record state on every execution; no trust state is
	// held between executions (Trust Never Cached, ADR-0134 D-4).
	e := newProposeExecutor(t)
	req := proposeRequestDoc("prp-nc-001", "FA-ASSERTION", assertionID,
		assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "ff-evolution-candidate-nc-001", "2026-01-01T00:00:00Z")

	run := func(t *testing.T, usable bool) ProposeOutcome {
		st := newTestStore(t)
		seedFixture(t, st, "assertion-positive-full.yaml")
		seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
		seedDoc(t, st, trustPostureFor(t, assertionID, usable, ""))
		payload, err := e.Execute(st, req)
		if err != nil {
			t.Fatalf("tri-phase execution: %v", err)
		}
		return proposeOutcomeOf(t, payload)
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

func TestTrustDivergenceAmbiguous(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, trustPostureFor(t, assertionID, false, ""))   // None posture
	seedDoc(t, st, trustPostureFor(t, assertionID, true, "002")) // Strong posture
	e := newProposeExecutor(t)

	payload, err := e.Execute(st, proposeRequestDoc("prp-div-001", "FA-ASSERTION", assertionID,
		assertionRungTo, evidenceClass, "ff-evolution-evidence-001", "ff-evolution-candidate-div-001", "2026-01-01T00:00:00Z"))
	if err != nil {
		t.Fatalf("divergence execution: %v", err)
	}
	o := proposeOutcomeOf(t, payload)
	if !o.Trust.Ambiguous || o.Trust.Resolved != trustNoneLevel {
		t.Fatalf("divergent postures must resolve None ambiguous: %+v", o.Trust)
	}
	if o.Trust.Matched != 2 || o.Trust.Evaluations != 2 {
		t.Fatalf("divergence context mismatch: %+v", o.Trust)
	}
	// Fail-closed ambiguity never suppresses the proposal (the runtime still
	// proposes; governance decides with the ambiguity evidence attached).
	if len(o.Proposals) != 1 || !o.Proposals[0].Governance {
		t.Fatalf("ambiguous trust must not suppress the proposal: %+v", o.Proposals)
	}
}

// --- zero grant paths -----------------------------------------------------------

// TestZeroGrantPaths: successful propose and determine executions leave every
// register class unchanged except the two proposal/governance artefact
// classes, and never mutate any input record.
func TestZeroGrantPaths(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evidenceFor(t, "FA-ASSERTION", assertionID, ""))
	seedDoc(t, st, trustPostureFor(t, assertionID, true, ""))
	before := enumerationCounts(t, st)

	subjectRef := store.RecordRef{Class: "FA-ASSERTION", ID: assertionID}
	evidenceRef := store.RecordRef{Class: evidenceClass, ID: "ff-evolution-evidence-001"}
	subjectBefore, err := st.Retrieve(subjectRef)
	if err != nil {
		t.Fatalf("retrieve subject: %v", err)
	}
	evidenceBefore, err := st.Retrieve(evidenceRef)
	if err != nil {
		t.Fatalf("retrieve evidence: %v", err)
	}

	seedCanonicalProposal(t, st, "prp-grant-001", "ff-evolution-candidate-grant-001")
	e := newDetermineExecutor(t)
	if _, err := e.Execute(st, canonicalDeterminationRequest(
		"det-grant-001", "ff-evolution-candidate-grant-001", "fb-governance-records-grant-001", "2026-01-02T00:00:00Z")); err != nil {
		t.Fatalf("determine execution: %v", err)
	}

	after := enumerationCounts(t, st)
	for class, count := range after {
		want := before[class]
		switch class {
		case candidateClass:
			want++
		case governanceClass:
			want++
		}
		if count != want {
			t.Fatalf("store population changed for %s: %d -> %d (grant-path violation)",
				class, before[class], count)
		}
	}
	subjectAfter, err := st.Retrieve(subjectRef)
	if err != nil {
		t.Fatalf("retrieve subject after: %v", err)
	}
	evidenceAfter, err := st.Retrieve(evidenceRef)
	if err != nil {
		t.Fatalf("retrieve evidence after: %v", err)
	}
	if !bytes.Equal(subjectBefore, subjectAfter) || !bytes.Equal(evidenceBefore, evidenceAfter) {
		t.Fatalf("execution mutated an input record (grant-path violation)")
	}
}
