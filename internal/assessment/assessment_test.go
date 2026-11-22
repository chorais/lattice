// B-11 Assessment runtime unit tests (ECOS-F:7:1 T-1..T-12): assessment
// surfaces, boundary conditions, determinism, trust consumption and the
// no-cache discipline, governance proposals and provenance, and the zero
// grant-path verification over the filesystem provider.
package assessment

import (
	"bytes"
	"errors"
	"os"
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

// newExecutor builds the executor or fails the test.
func newExecutor(t *testing.T) *Executor {
	t.Helper()
	e, err := NewExecutor()
	if err != nil {
		t.Fatalf("new assessment executor: %v", err)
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

// outcomeOf decodes an execution outcome payload.
func outcomeOf(t *testing.T, payload []byte) Outcome {
	t.Helper()
	var o Outcome
	if err := yaml.Unmarshal(payload, &o); err != nil {
		t.Fatalf("decode outcome: %v", err)
	}
	return o
}

// requestDoc renders an assessment request document.
func requestDoc(t *testing.T, id, assessment, class, identifier string) []byte {
	t.Helper()
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + id + "\n")
	b.WriteString("  assessment: " + assessment + "\n")
	b.WriteString("  subject:\n")
	b.WriteString("    target_class: " + class + "\n")
	b.WriteString("    identifier: " + identifier + "\n")
	return []byte(b.String())
}

// assertionDoc returns the realised assertion fixture identity.
const (
	assertionID = "asrt-positive-001"
	engramID    = "fa-engram-001"
)

// evolutionStateFor crafts an FF-EVOLUTION-STATE record realised against
// the given subject identifier.
func evolutionStateFor(t *testing.T, subjectID string) []byte {
	t.Helper()
	return replace(t, readFixture(t, "ff-evolution-state-positive-full.yaml"),
		"    identifier: fa-assertion-000", "    identifier: "+subjectID)
}

// maturityEvidenceFor crafts an FF-MATURITY-EVIDENCE record realised
// against the given engram subject identifier.
func maturityEvidenceFor(t *testing.T, subjectID string) []byte {
	t.Helper()
	return replace(t, readFixture(t, "ff-maturity-evidence-positive-full.yaml"),
		"    identifier: fa-engram-000", "    identifier: "+subjectID)
}

// dissonanceEvidenceFor crafts an FF-DISSONANCE-EVIDENCE record realised
// against the given engram subject identifier.
func dissonanceEvidenceFor(t *testing.T, subjectID string) []byte {
	t.Helper()
	return replace(t, readFixture(t, "ff-dissonance-evidence-positive-full.yaml"),
		"    identifier: fa-engram-000", "    identifier: "+subjectID)
}

// evolutionEvidenceForEngram crafts an FF-EVOLUTION-EVIDENCE record
// realised against an FA-ENGRAM subject (the evidence class's Subject
// typed targets include FA-ENGRAM; maturity consumes evaluation evidence,
// IA-08 §7.2).
func evolutionEvidenceForEngram(t *testing.T, subjectID string) []byte {
	t.Helper()
	doc := replace(t, readFixture(t, "ff-evolution-evidence-positive-full.yaml"),
		"    target_class: FA-ASSERTION", "    target_class: FA-ENGRAM")
	return replace(t, doc, "    identifier: fa-assertion-000", "    identifier: "+subjectID)
}

// trustPostureFor crafts an FB-TRUST-POSTURE-RECORD matched to the given
// subject identity with the requested resolution posture. A usable posture
// is Strong/Full/Active (positive resolution per ADR-0134); a default
// posture is the generated None fixture (fail-closed None resolution).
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

// enumerationCounts snapshots the record population of every register
// class (the zero grant-path evidence: execution must leave every count
// unchanged).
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

// requireNoSignalsOutcome asserts the lawful no-signal assessment posture.
func requireNoSignalsOutcome(t *testing.T, o Outcome, class string) {
	t.Helper()
	if o.Denial {
		t.Fatalf("no-signal assessment must not deny: %+v", o)
	}
	if len(o.Proposals) != 0 {
		t.Fatalf("no-signal assessment must propose nothing: %+v", o.Proposals)
	}
	if o.Trust.Resolved != trustNoneLevel || !o.Trust.Consumed || o.Trust.Matched != 0 {
		// The trust estate is consumed at use on every successful execution;
		// an empty estate resolves None with zero evaluations.
		t.Fatalf("no-signal trust context mismatch: %+v", o.Trust)
	}
	found := false
	for _, s := range o.Signals {
		if s.Class == class {
			found = true
			if s.Enumerated != 0 || s.Matched != 0 {
				t.Fatalf("no-signal tally mismatch for %s: %+v", class, s)
			}
		}
	}
	if !found {
		t.Fatalf("signals missing tally for %s: %+v", class, o.Signals)
	}
}

// --- T-1: evolution assessment positive path -------------------------------

func TestEvolutionAssessmentPositive(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evolutionStateFor(t, assertionID))
	seedDoc(t, st, trustPostureFor(t, assertionID, true, ""))
	e := newExecutor(t)

	payload, err := e.Execute(st, requestDoc(t, "asmt-evo-001", "evolution", "FA-ASSERTION", assertionID))
	if err != nil {
		t.Fatalf("evolution assessment execution: %v", err)
	}
	o := outcomeOf(t, payload)

	if o.Kind != "assessment" || o.Request.ID != "asmt-evo-001" || o.Request.Assessment != "evolution" {
		t.Fatalf("outcome request echo mismatch: %+v", o.Request)
	}
	if !o.Subject.Realised || o.Subject.TargetClass != "FA-ASSERTION" || o.Subject.Identifier != assertionID {
		t.Fatalf("subject context mismatch: %+v", o.Subject)
	}
	if !o.Visible.Gated || o.Visible.Denied {
		t.Fatalf("visibility context mismatch: %+v", o.Visible)
	}
	if o.Trust.Resolved != "Strong" || o.Trust.Matched != 1 || o.Trust.Evaluations != 1 || o.Trust.Ambiguous {
		t.Fatalf("trust context mismatch: %+v", o.Trust)
	}
	if len(o.Signals) != 1 || o.Signals[0].Class != evolutionStateClass ||
		o.Signals[0].Enumerated != 1 || o.Signals[0].Matched != 1 {
		t.Fatalf("signals mismatch: %+v", o.Signals)
	}
	if len(o.Proposals) != 1 {
		t.Fatalf("proposals %d, want exactly one evolution assessment proposal", len(o.Proposals))
	}
	p := o.Proposals[0]
	if p.Type != evolutionProposalType || !p.Governance {
		t.Fatalf("proposal posture mismatch: %+v", p)
	}
	if p.Subject != "FA-ASSERTION/"+assertionID {
		t.Fatalf("proposal subject mismatch: %q", p.Subject)
	}
	if len(p.Inputs) != 1 || p.Inputs[0] != evolutionStateClass+"/ff-evolution-state-001" {
		t.Fatalf("proposal inputs mismatch: %+v", p.Inputs)
	}
	if len(p.Basis) != 1 || len(p.Basis[0].Fields) == 0 {
		t.Fatalf("proposal basis mismatch: %+v", p.Basis)
	}
	var usage string
	for _, f := range p.Basis[0].Fields {
		if f.Name == "Usage Count" {
			usage = f.Node.Value
		}
	}
	if usage != "usage-count" {
		t.Fatalf("verbatim basis field not carried: %+v", p.Basis[0].Fields)
	}
	if !strings.Contains(p.Detail, "Assessment never grants") ||
		!strings.Contains(p.Detail, "governance decides") ||
		!strings.Contains(p.Detail, "IA-07") {
		t.Fatalf("proposal detail lacks doctrine provenance: %q", p.Detail)
	}

	// T-10: the assessment digest covers the proposed lines deterministically.
	if o.AssessmentDigest != digestProposals(o.Proposals) {
		t.Fatalf("assessment digest mismatch: %s", o.AssessmentDigest)
	}
}

// --- T-2: maturity assessment positive path --------------------------------

func TestMaturityAssessmentPositive(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "fa-engram-positive-full.yaml")
	seedDoc(t, st, evolutionEvidenceForEngram(t, engramID))
	seedDoc(t, st, maturityEvidenceFor(t, engramID))
	seedDoc(t, st, trustPostureFor(t, engramID, true, ""))
	e := newExecutor(t)

	payload, err := e.Execute(st, requestDoc(t, "asmt-mat-001", "maturity", "FA-ENGRAM", engramID))
	if err != nil {
		t.Fatalf("maturity assessment execution: %v", err)
	}
	o := outcomeOf(t, payload)

	if o.Trust.Resolved != "Strong" || o.Trust.Matched != 1 {
		t.Fatalf("trust context mismatch: %+v", o.Trust)
	}
	// FA-ENGRAM has no ratified B-7 access surface: the access posture is
	// governance-configured, never resolved runtime-side.
	if o.Visible.Gated || o.Visible.Denied {
		t.Fatalf("unratified access surface must not resolve: %+v", o.Visible)
	}
	if len(o.Signals) != 2 {
		t.Fatalf("signals %d, want both evidence classes: %+v", len(o.Signals), o.Signals)
	}
	if o.Signals[0].Class != evolutionEvidenceClass || o.Signals[1].Class != maturityEvidenceClass {
		t.Fatalf("signals order mismatch: %+v", o.Signals)
	}
	if len(o.Proposals) != 1 {
		t.Fatalf("proposals %d, want one maturity assessment proposal", len(o.Proposals))
	}
	p := o.Proposals[0]
	if p.Type != maturityProposalType || !p.Governance {
		t.Fatalf("proposal posture mismatch: %+v", p)
	}
	// Inputs in canonical class order: evolution evidence first, maturity
	// evidence second.
	wantInputs := []string{
		evolutionEvidenceClass + "/ff-evolution-evidence-001",
		maturityEvidenceClass + "/ff-maturity-evidence-001",
	}
	if len(p.Inputs) != 2 || p.Inputs[0] != wantInputs[0] || p.Inputs[1] != wantInputs[1] {
		t.Fatalf("proposal inputs mismatch: %+v", p.Inputs)
	}
	if !strings.Contains(p.Detail, "IA-08") ||
		strings.Contains(p.Detail, "graded by the runtime") == false &&
			!strings.Contains(p.Detail, "never grading it") {
		t.Fatalf("maturity proposal detail lacks never-grades posture: %q", p.Detail)
	}
}

// --- T-3: dissonance assessment positive path ------------------------------

func TestDissonanceAssessmentPositive(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "fa-engram-positive-full.yaml")
	seedDoc(t, st, dissonanceEvidenceFor(t, engramID))
	e := newExecutor(t)

	payload, err := e.Execute(st, requestDoc(t, "asmt-dis-001", "dissonance", "FA-ENGRAM", engramID))
	if err != nil {
		t.Fatalf("dissonance assessment execution: %v", err)
	}
	o := outcomeOf(t, payload)

	if len(o.Proposals) != 1 {
		t.Fatalf("proposals %d, want one dissonance assessment proposal", len(o.Proposals))
	}
	p := o.Proposals[0]
	if p.Type != dissonanceProposalType || !p.Governance {
		t.Fatalf("proposal posture mismatch: %+v", p)
	}
	if len(p.Inputs) != 1 || p.Inputs[0] != dissonanceEvidenceClass+"/ff-dissonance-evidence-001" {
		t.Fatalf("proposal inputs mismatch: %+v", p.Inputs)
	}
	if !strings.Contains(p.Detail, "independent from maturity") {
		t.Fatalf("dissonance proposal detail lacks independence posture: %q", p.Detail)
	}
	if o.Trust.Resolved != trustNoneLevel {
		t.Fatalf("trust context mismatch: %+v", o.Trust)
	}
}

// --- T-4: boundary conditions ----------------------------------------------

func TestSubjectNotRealisedDenial(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)

	payload, err := e.Execute(st, requestDoc(t, "asmt-abs-001", "evolution", "FA-ASSERTION", "asrt-absent-999"))
	if err != nil {
		t.Fatalf("absent-subject execution: %v", err)
	}
	o := outcomeOf(t, payload)
	if !o.Denial || !strings.Contains(o.DenialReason, "not a realised record") {
		t.Fatalf("absent subject must deny content-free: %+v", o)
	}
	if o.Subject.Realised {
		t.Fatalf("absent subject must not report realised: %+v", o.Subject)
	}
	if len(o.Proposals) != 0 || o.Trust.Consumed {
		t.Fatalf("denial must be content-free: %+v", o)
	}
}

func TestMaturityOnAssertionFailsClosed(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newExecutor(t)

	_, err := e.Execute(st, requestDoc(t, "asmt-gate-001", "maturity", "FA-ASSERTION", assertionID))
	requireET1Rule(t, err, "E-REF-TYPING")
}

func TestUnknownAssessmentKind(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)

	_, err := e.Execute(st, requestDoc(t, "asmt-enum-001", "growth", "FA-ASSERTION", assertionID))
	requireET1Rule(t, err, "E-ENUM-MEMBERSHIP")
}

func TestUnknownRequestKey(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)

	_, err := e.Execute(st, []byte("request:\n  id: asmt-bad-001\n  assessment: evolution\n  scope: x\n"))
	requireET1Rule(t, err, "E-UNKNOWN-FIELD")
}

func TestDuplicateRequestKey(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)

	_, err := e.Execute(st, []byte(
		"request:\n  id: asmt-bad-002\n  assessment: evolution\n  assessment: maturity\n"+
			"  subject:\n    target_class: FA-ASSERTION\n    identifier: "+assertionID+"\n"))
	requireET1Rule(t, err, "E-DUPLICATE-KEY")
}

func TestMalformedRequestYAML(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)

	_, err := e.Execute(st, []byte("request: [unclosed"))
	requireET1Rule(t, err, "E-MALFORMED-VALUE")
}

func TestMissingRequestID(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)

	_, err := e.Execute(st, []byte(
		"request:\n  assessment: evolution\n  subject:\n    target_class: FA-ASSERTION\n    identifier: x\n"))
	requireET1Rule(t, err, "E-MISSING-REQUIRED")
}

func TestNoSignalsZeroProposals(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newExecutor(t)

	payload, err := e.Execute(st, requestDoc(t, "asmt-quiet-001", "evolution", "FA-ASSERTION", assertionID))
	if err != nil {
		t.Fatalf("no-signal execution: %v", err)
	}
	o := outcomeOf(t, payload)
	requireNoSignalsOutcome(t, o, evolutionStateClass)
	// A zero-proposal assessment digests the empty proposal set
	// deterministically.
	if len(o.AssessmentDigest) != 64 {
		t.Fatalf("assessment digest absent: %q", o.AssessmentDigest)
	}
}

// --- T-5 determinism + T-11 zero grant paths -------------------------------

func TestDeterminismAndZeroGrantPaths(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, evolutionStateFor(t, assertionID))
	seedDoc(t, st, trustPostureFor(t, assertionID, true, ""))
	e := newExecutor(t)

	req := requestDoc(t, "asmt-det-001", "evolution", "FA-ASSERTION", assertionID)
	before := enumerationCounts(t, st)

	first, err := e.Execute(st, req)
	if err != nil {
		t.Fatalf("first execution: %v", err)
	}
	second, err := e.Execute(st, req)
	if err != nil {
		t.Fatalf("second execution: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatalf("re-execution diverged:\nfirst:\n%s\nsecond:\n%s", first, second)
	}
	after := enumerationCounts(t, st)
	for class, count := range before {
		if after[class] != count {
			t.Fatalf("store population changed for %s: %d -> %d (grant-path violation)",
				class, count, after[class])
		}
	}
}

// --- T-6/T-7: trust consumption and the no-cache discipline ----------------

func TestTrustConsumptionResolvedNone(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	// The generated posture fixture (None level) completes its evaluation
	// without resolving positive: resolution is None, never a failure.
	seedDoc(t, st, trustPostureFor(t, assertionID, false, ""))
	e := newExecutor(t)

	payload, err := e.Execute(st, requestDoc(t, "asmt-trust-001", "evolution", "FA-ASSERTION", assertionID))
	if err != nil {
		t.Fatalf("trust consumption execution: %v", err)
	}
	o := outcomeOf(t, payload)
	if !o.Trust.Consumed || o.Trust.Matched != 1 || o.Trust.Evaluations != 1 {
		t.Fatalf("trust consumption context mismatch: %+v", o.Trust)
	}
	if o.Trust.Resolved != trustNoneLevel || o.Trust.Ambiguous {
		t.Fatalf("None posture must resolve None without ambiguity: %+v", o.Trust)
	}
}

func TestTrustNoCacheTriPhase(t *testing.T) {
	// The same executor assesses a None posture, a Strong posture, then a
	// None posture again across independent stores: the outcome follows the
	// current record state on every execution; no trust state is held
	// between executions (Trust Never Cached, ADR-0134 D-4).
	e := newExecutor(t)
	req := requestDoc(t, "asmt-nc-001", "evolution", "FA-ASSERTION", assertionID)

	run := func(t *testing.T, usable bool) Outcome {
		st := newTestStore(t)
		seedFixture(t, st, "assertion-positive-full.yaml")
		seedDoc(t, st, trustPostureFor(t, assertionID, usable, ""))
		payload, err := e.Execute(st, req)
		if err != nil {
			t.Fatalf("tri-phase execution: %v", err)
		}
		return outcomeOf(t, payload)
	}

	first := run(t, false)
	if first.Trust.Resolved != trustNoneLevel || len(first.Proposals) != 0 {
		t.Fatalf("first phase (None) unexpected: %+v", first.Trust)
	}
	second := run(t, true)
	if second.Trust.Resolved != "Strong" || len(second.Proposals) != 0 {
		// No evolution state is seeded, so the assessment proposes nothing;
		// the trust resolution must nonetheless follow the current posture.
		t.Fatalf("second phase (Strong) resolution must follow current state: %+v", second.Trust)
	}
	third := run(t, false)
	if third.Trust.Resolved != trustNoneLevel {
		t.Fatalf("third phase (None) must follow current state, never the retained Strong posture: %+v", third.Trust)
	}
}

// --- T-8: divergent trust postures fail closed to ambiguous None -----------

func TestTrustDivergenceAmbiguous(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedDoc(t, st, trustPostureFor(t, assertionID, false, ""))   // None posture
	seedDoc(t, st, trustPostureFor(t, assertionID, true, "002")) // Strong posture
	e := newExecutor(t)

	payload, err := e.Execute(st, requestDoc(t, "asmt-div-001", "evolution", "FA-ASSERTION", assertionID))
	if err != nil {
		t.Fatalf("divergence execution: %v", err)
	}
	o := outcomeOf(t, payload)
	if !o.Trust.Ambiguous || o.Trust.Resolved != trustNoneLevel {
		t.Fatalf("divergent postures must resolve None ambiguous: %+v", o.Trust)
	}
	if o.Trust.Matched != 2 || o.Trust.Evaluations != 2 {
		t.Fatalf("divergence context mismatch: %+v", o.Trust)
	}
}

// --- T-12: assessment never grants; denied content-free --------------------

func TestVisibilityDeniedContentFree(t *testing.T) {
	st := newTestStore(t)
	seedDoc(t, st, meshAssertionDoc(t))
	e := newExecutor(t)

	payload, err := e.Execute(st, requestDoc(t, "asmt-den-001", "evolution", "FA-ASSERTION", "asrt-mesh-001"))
	if err != nil {
		t.Fatalf("visibility-denied execution: %v", err)
	}
	o := outcomeOf(t, payload)
	if !o.Denial || !strings.Contains(o.DenialReason, "visibility") {
		t.Fatalf("refused access must deny content-free: %+v", o)
	}
	if !o.Subject.Realised || !o.Visible.Gated || !o.Visible.Denied {
		t.Fatalf("visibility-denied context mismatch: %+v", o)
	}
	if len(o.Proposals) != 0 || o.Trust.Consumed {
		t.Fatalf("denied execution must propose nothing and consume no trust: %+v", o)
	}
}

func TestAllProposalsGovernanceBound(t *testing.T) {
	// T-9/T-12 cross-check: every assessment proposal across every surface
	// carries governance: true (Assessment Never Grants — the proposal is a
	// governance input, never a governance outcome).
	cases := []struct {
		name       string
		assessment string
		class      string
		id         string
		seed       func(t *testing.T, st store.Store)
	}{
		{"evolution", "evolution", "FA-ASSERTION", assertionID, func(t *testing.T, st store.Store) {
			seedFixture(t, st, "assertion-positive-full.yaml")
			seedDoc(t, st, evolutionStateFor(t, assertionID))
		}},
		{"maturity", "maturity", "FA-ENGRAM", engramID, func(t *testing.T, st store.Store) {
			seedFixture(t, st, "fa-engram-positive-full.yaml")
			seedDoc(t, st, evolutionEvidenceForEngram(t, engramID))
			seedDoc(t, st, maturityEvidenceFor(t, engramID))
		}},
		{"dissonance", "dissonance", "FA-ENGRAM", engramID, func(t *testing.T, st store.Store) {
			seedFixture(t, st, "fa-engram-positive-full.yaml")
			seedDoc(t, st, dissonanceEvidenceFor(t, engramID))
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := newTestStore(t)
			tc.seed(t, st)
			e := newExecutor(t)
			payload, err := e.Execute(st, requestDoc(t, "asmt-gov-"+tc.name, tc.assessment, tc.class, tc.id))
			if err != nil {
				t.Fatalf("%s execution: %v", tc.name, err)
			}
			o := outcomeOf(t, payload)
			if len(o.Proposals) != 1 {
				t.Fatalf("%s proposals %d, want one", tc.name, len(o.Proposals))
			}
			if !o.Proposals[0].Governance {
				t.Fatalf("%s proposal not governance-bound: %+v", tc.name, o.Proposals[0])
			}
			if len(o.Proposals[0].Inputs) == 0 || len(o.Proposals[0].Basis) == 0 {
				t.Fatalf("%s proposal lacks provenance: %+v", tc.name, o.Proposals[0])
			}
		})
	}
}
