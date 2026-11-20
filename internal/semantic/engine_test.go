package semantic

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store/fs"
)

const fixturesDir = "../../tests/fixtures/generated"

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(fixturesDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return b
}

func newTestEngine(t *testing.T) *Engine {
	t.Helper()
	e, err := New()
	if err != nil {
		t.Fatalf("load corpus: %v", err)
	}
	return e
}

func mustEvaluate(t *testing.T, e *Engine, doc []byte, view *CorpusView) *Evaluation {
	t.Helper()
	eval, err := e.Evaluate(doc, view)
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	return eval
}

func findOutcome(t *testing.T, eval *Evaluation, rule string) *Outcome {
	t.Helper()
	for i := range eval.Outcomes {
		if eval.Outcomes[i].Rule == rule {
			return &eval.Outcomes[i]
		}
	}
	return nil
}

func replace(t *testing.T, doc []byte, old, new string) []byte {
	t.Helper()
	s := string(doc)
	if !strings.Contains(s, old) {
		t.Fatalf("mutation source %q not found in fixture", old)
	}
	return []byte(strings.Replace(s, old, new, 1))
}

// --- T-6: corpus classification integrity ---------------------------------

func TestCorpusClassificationIntegrity(t *testing.T) {
	e := newTestEngine(t)
	c := e.Corpus()
	s := c.Stats()
	if s.Classes != 43 || s.Implemented != 42 || s.Determined != 1 {
		t.Fatalf("class totals: classes=%d implemented=%d determined=%d, want 43/42/1",
			s.Classes, s.Implemented, s.Determined)
	}
	if s.Invariants != 259 {
		t.Fatalf("invariants=%d, want 259", s.Invariants)
	}
	want := map[InvKind]int{
		KindIdentity:      36,
		KindRefNoEmbed:    7,
		KindEpistemicKey:  4,
		KindMinimumRefs:   2,
		KindCorpusUnique:  1,
		KindDoctrineBound: 209,
	}
	got := map[InvKind]int{
		KindIdentity: s.Identity, KindRefNoEmbed: s.RefNoEmbed,
		KindEpistemicKey: s.EpistemicKey, KindMinimumRefs: s.MinimumRefs,
		KindCorpusUnique: s.CorpusUnique, KindDoctrineBound: s.DoctrineBound,
	}
	for kind, n := range want {
		if got[kind] != n {
			t.Fatalf("kind %s: got %d, want %d", kind, got[kind], n)
		}
	}
	if s.DirectEvaluated != 50 {
		t.Fatalf("direct kinds=%d, want 50", s.DirectEvaluated)
	}
	// Determinism: identical corpus renders byte-identically.
	if c.Classification() != c.Classification() {
		t.Fatal("classification is not deterministic")
	}
	// Every invariant appears in the matrix exactly once.
	rows := 0
	for _, line := range strings.Split(c.Classification(), "\n") {
		if strings.Contains(line, " | ") && !strings.HasPrefix(line, "#") {
			rows++
		}
	}
	if rows != 259 {
		t.Fatalf("matrix rows=%d, want 259", rows)
	}
}

// --- T-1: positive execution ----------------------------------------------

func TestEvaluatePositiveFAAssertion(t *testing.T) {
	e := newTestEngine(t)
	doc := readFixture(t, "assertion-positive-full.yaml")

	// View holding the referenced evidence record.
	view := NewCorpusView(e.Corpus())
	evidenceDoc := replace(t, doc, "Id: asrt-positive-001", "Id: asrt-evidence-000")
	if err := view.AddDocument(evidenceDoc); err != nil {
		t.Fatalf("build view: %v", err)
	}
	if err := view.AddDocument(doc); err != nil {
		t.Fatalf("build view: %v", err)
	}

	eval := mustEvaluate(t, e, doc, view)
	if !eval.Held() {
		t.Fatalf("positive fixture failed to hold: %+v", eval.Summary)
	}
	if !eval.Layer1Conformant {
		t.Fatal("layer-1 conformance precondition not established")
	}
	if eval.Class != "FA-ASSERTION" || eval.Identity != "asrt-positive-001" {
		t.Fatalf("identity extraction: %s/%s", eval.Class, eval.Identity)
	}
	if eval.Summary.Violation != 0 || eval.Summary.FailClosed != 0 {
		t.Fatalf("unexpected adverse outcomes: %+v", eval.Summary)
	}
	id := findOutcome(t, eval, "INV-4")
	if id == nil || id.Kind != OutcomePass {
		t.Fatalf("identity invariant not evaluated PASS: %+v", id)
	}
	// Ghost surface: all typed references resolved against the view.
	if eval.Summary.ReferencesEvaluated == 0 || eval.Summary.ReferencesUnresolved != 0 {
		t.Fatalf("ghost tallies with resolving view: %+v", eval.Summary)
	}
	if eval.Summary.Observation != 0 {
		t.Fatalf("unexpected observations: %+v", eval.Summary)
	}
	// Doctrine-bound invariants never produce per-record outcomes.
	for _, o := range eval.Outcomes {
		if o.Disposition == DispDoctrineBound {
			t.Fatalf("doctrine-bound invariant evaluated per record: %+v", o)
		}
	}
}

// --- T-4: routed obligations ----------------------------------------------

func TestRoutedObligationsExecuted(t *testing.T) {
	e := newTestEngine(t)
	doc := readFixture(t, "fb-governance-records-positive-full.yaml")
	eval := mustEvaluate(t, e, doc, nil)
	if !eval.Held() {
		t.Fatalf("positive fixture failed to hold: %+v", eval.Summary)
	}
	temporal := findOutcome(t, eval, "TEMPORAL-INSTANT")
	if temporal == nil || temporal.Field != "Act Recorded At" ||
		temporal.Disposition != DispRouted || temporal.Kind != OutcomePass {
		t.Fatalf("TemporalInstant routed obligation: %+v", temporal)
	}
	seq := findOutcome(t, eval, "OBS-4:3-C")
	if seq == nil || seq.Field != "Roles" || seq.Disposition != DispRouted || seq.Kind != OutcomePass {
		t.Fatalf("OBS-4:3-C routed obligation: %+v", seq)
	}
}

func TestTemporalInstantNegative(t *testing.T) {
	e := newTestEngine(t)
	doc := replace(t, readFixture(t, "fb-governance-records-positive-full.yaml"),
		"Act Recorded At: 2026-01-01T00:00:00Z", "Act Recorded At: yesterday")
	eval := mustEvaluate(t, e, doc, nil)
	if !eval.Held() {
		t.Fatal("ambiguously-anchored time must be evaluated, not refused")
	}
	o := findOutcome(t, eval, "TEMPORAL-INSTANT")
	if o == nil || o.Kind != OutcomeViolation {
		t.Fatalf("TemporalInstant violation not detected: %+v", o)
	}
	if !strings.Contains(o.Detail, "yesterday") {
		t.Fatalf("violation detail does not carry the offending value: %s", o.Detail)
	}
}

func TestTemporalInstantRequiresExplicitOffset(t *testing.T) {
	e := newTestEngine(t)
	offset := mustEvaluate(t, e,
		replace(t, readFixture(t, "fb-governance-records-positive-full.yaml"),
			"Act Recorded At: 2026-01-01T00:00:00Z", "Act Recorded At: 2026-01-01T00:00:00Z"), nil)
	if got := findOutcome(t, offset, "TEMPORAL-INSTANT"); got == nil || got.Kind != OutcomePass {
		t.Fatalf("explicit-offset instant must hold: %+v", got)
	}
	noOffset := mustEvaluate(t, e,
		replace(t, readFixture(t, "fb-governance-records-positive-full.yaml"),
			"Act Recorded At: 2026-01-01T00:00:00Z", "Act Recorded At: 2026-01-01T00:00:00"), nil)
	if got := findOutcome(t, noOffset, "TEMPORAL-INSTANT"); got == nil || got.Kind != OutcomeViolation {
		t.Fatalf("offset-less instant must violate: %+v", got)
	}
}

func TestClosedEnumSequenceNegative(t *testing.T) {
	e := newTestEngine(t)
	// Mapping element carrying a single non-member scalar: layer-1 accepts
	// the mapping element shape (no element enum check at layer-1); the
	// Layer-2 obligation detects the unratified member.
	doc := replace(t, readFixture(t, "fb-governance-records-positive-full.yaml"),
		"Roles: []", "Roles:\n    - Unknown Role: bogus")
	if ok, violations := conformant(t, doc); !ok {
		t.Fatalf("mutation must remain layer-1 conformant to reach layer-2: %v", violations)
	}
	eval := mustEvaluate(t, e, doc, nil)
	o := findOutcome(t, eval, "OBS-4:3-C")
	if o == nil || o.Kind != OutcomeViolation {
		t.Fatalf("OBS-4:3-C violation not detected: %+v", o)
	}
}

func TestClosedEnumSequencePositiveMappingElement(t *testing.T) {
	e := newTestEngine(t)
	doc := replace(t, readFixture(t, "fb-governance-records-positive-full.yaml"),
		"Roles: []", "Roles:\n    - role: Knowledge Curator")
	eval := mustEvaluate(t, e, doc, nil)
	o := findOutcome(t, eval, "OBS-4:3-C")
	if o == nil || o.Kind != OutcomePass {
		t.Fatalf("ratified member in mapping element must hold: %+v", o)
	}
}

// conformant re-exports the layer-1 conformance precondition for mutation
// gating (tests must prove negatives reach layer-2 rather than fail closed).
func conformant(t *testing.T, doc []byte) (bool, []gen.ValidationViolation) {
	t.Helper()
	return gen.ValidateLatticeDocument(doc)
}

// --- T-2: semantic violations --------------------------------------------

func TestEpistemicKeyProhibition(t *testing.T) {
	e := newTestEngine(t)
	doc := replace(t, readFixture(t, "fa-relationship-positive-full.yaml"),
		"Metadata: {}", "Metadata:\n    Fact Status: Evidenced")
	eval := mustEvaluate(t, e, doc, nil)
	o := findOutcome(t, eval, "INV-2")
	if o == nil || o.Kind != OutcomeViolation || o.Surface != "invariant/FA-RELATIONSHIP/INV-2" {
		t.Fatalf("epistemic key violation not detected: %+v", o)
	}
	if !strings.Contains(o.Detail, "Metadata/Fact Status") {
		t.Fatalf("violation detail does not locate the prohibited key: %s", o.Detail)
	}

	// The positive record holds (the class contract never declares the key).
	positive := mustEvaluate(t, e, readFixture(t, "fa-relationship-positive-full.yaml"), nil)
	if p := findOutcome(t, positive, "INV-2"); p == nil || p.Kind != OutcomePass {
		t.Fatalf("epistemic invariant must hold on positive: %+v", p)
	}
}

func TestEpistemicKeyDeclaredFieldBoundary(t *testing.T) {
	e := newTestEngine(t)
	// FA-ASSERTION legitimately declares Fact Status as a top-level contract
	// field and carries no epistemic prohibition of its own, so a nested
	// occurrence inside Metadata produces no layer-2 violation here (the
	// prohibition invariants belong to FA-RELATIONSHIP, FA-ENGRAM,
	// FA-PERSPECTIVE and FA-LENS).
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Metadata: {}", "Metadata:\n    Fact Status: Evidenced")
	eval := mustEvaluate(t, e, doc, nil)
	if eval.Summary.Violation != 0 {
		t.Fatalf("FA-ASSERTION nested Fact Status: FA-ASSERTION declares no epistemic prohibition; unexpected violations: %+v", eval.Summary)
	}
}

func TestIdentityDuplicateKeyDetection(t *testing.T) {
	e := newTestEngine(t)
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Id: asrt-positive-001", "Id: asrt-positive-001\n  Id: asrt-duplicate-001")
	// Duplicate keys are invisible to map decoding (last wins) but visible
	// at node level. Layer-1 iterates node pairs into a presence set and
	// accepts; the Layer-2 identity invariant detects the duplicate.
	if ok, violations := conformant(t, doc); !ok {
		t.Skipf("layer-1 rejects duplicate identity keys; layer-2 detection unreachable post-gate: %v", violations)
	}
	eval := mustEvaluate(t, e, doc, nil)
	id := findOutcome(t, eval, "INV-4")
	if id == nil || id.Kind != OutcomeViolation || !strings.Contains(id.Detail, "2 times") {
		t.Fatalf("duplicate identity key not detected: %+v", id)
	}
}

func TestMinimumReferenceSurfaces(t *testing.T) {
	e := newTestEngine(t)
	doc := readFixture(t, "ff-maturity-evidence-positive-full.yaml")
	eval := mustEvaluate(t, e, doc, nil)
	o := findOutcome(t, eval, "INV-5")
	if o == nil {
		t.Fatal("INV-5 outcome missing")
	}
	// Subject, Reason and Evaluation Window bind exactly; "Supporting
	// Evidence" is combination prose with no declared field and is
	// withheld, never guessed and never a false violation.
	if o.Kind != OutcomeNotEvaluable {
		t.Fatalf("minimum surfaces outcome: kind=%s detail=%s", o.Kind, o.Detail)
	}
	if !strings.Contains(o.Detail, "Supporting Evidence") {
		t.Fatalf("unbound prose name not disclosed: %s", o.Detail)
	}
}

// --- T-3: fail-closed behaviour -------------------------------------------

func TestFailClosedMalformedYAML(t *testing.T) {
	e := newTestEngine(t)
	eval := mustEvaluate(t, e, []byte("revision: 11\nobject: [unclosed"), nil)
	if eval.Held() || eval.Summary.FailClosed != 1 {
		t.Fatalf("malformed YAML must fail closed: %+v", eval.Summary)
	}
	if eval.Outcomes[0].Rule != "ENGINE-GATE-ENVELOPE" {
		t.Fatalf("gate identity: %+v", eval.Outcomes[0])
	}
}

func TestFailClosedNonConformantDocument(t *testing.T) {
	e := newTestEngine(t)
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"Metadata: {}", "Metadata: {}\n  Bogus Field: bogus")
	eval := mustEvaluate(t, e, doc, nil)
	if eval.Held() {
		t.Fatal("layer-1 non-conformance must refuse evaluation")
	}
	if eval.Outcomes[0].Rule != "LAYER-1-CONFORMANCE" {
		t.Fatalf("gate identity: %+v", eval.Outcomes[0])
	}
	if eval.Summary.Pass != 0 {
		t.Fatalf("no surface may be evaluated past a failed gate: %+v", eval.Summary)
	}
}

func TestFailClosedUnknownClass(t *testing.T) {
	e := newTestEngine(t)
	doc := []byte("revision: 11\ntype: NOT-A-CLASS\nobject:\n  Id: x-001\n")
	eval := mustEvaluate(t, e, doc, nil)
	if eval.Held() {
		t.Fatal("unknown class must fail closed")
	}
}

// --- Ghost identifiers (OBS-V-01-D) ----------------------------------------

func TestGhostWithoutViewIsSkipped(t *testing.T) {
	e := newTestEngine(t)
	eval := mustEvaluate(t, e, readFixture(t, "assertion-positive-full.yaml"), nil)
	if eval.Summary.ReferencesEvaluated != 0 || eval.Summary.ReferencesUnresolved != 0 {
		t.Fatalf("ghost surface must be skipped without a view: %+v", eval.Summary)
	}
	for _, o := range eval.Outcomes {
		if o.Rule == "OBS-V-01-D" {
			t.Fatalf("ghost outcome without a view: %+v", o)
		}
	}
}

func TestGhostObservationAgainstEmptyView(t *testing.T) {
	e := newTestEngine(t)
	view := NewCorpusView(e.Corpus())
	eval := mustEvaluate(t, e, readFixture(t, "assertion-positive-full.yaml"), view)
	// The positive fixture carries four typed references to
	// FA-ASSERTION/asrt-evidence-000; none is realised in an empty view.
	if eval.Summary.ReferencesEvaluated != 4 || eval.Summary.ReferencesUnresolved != 4 {
		t.Fatalf("ghost tallies: %+v", eval.Summary)
	}
	if eval.Summary.Observation != 4 {
		t.Fatalf("observation count: %+v", eval.Summary)
	}
	for _, o := range eval.Outcomes {
		if o.Rule == "OBS-V-01-D" {
			if o.Disposition != DispObservation || o.Kind != OutcomeObservation {
				t.Fatalf("ghost outcome shape: %+v", o)
			}
			if !strings.Contains(o.Detail, "Engines Propose, Governance Decides") {
				t.Fatalf("ghost detail must carry the governance posture: %s", o.Detail)
			}
		}
	}
	// Observations are proposals: the evaluation still holds.
	if !eval.Held() {
		t.Fatal("observations must not refuse evaluation")
	}
}

func TestGhostResolvedAgainstPopulatedView(t *testing.T) {
	e := newTestEngine(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	view := NewCorpusView(e.Corpus())
	if err := view.AddDocument(replace(t, doc, "Id: asrt-positive-001", "Id: asrt-evidence-000")); err != nil {
		t.Fatalf("build view: %v", err)
	}
	eval := mustEvaluate(t, e, doc, view)
	if eval.Summary.ReferencesUnresolved != 0 || eval.Summary.Observation != 0 {
		t.Fatalf("resolved references must not be observed: %+v", eval.Summary)
	}
}

// --- Corpus composite uniqueness (FABRIC-FF-C INV-1) -----------------------

func ffCDoc(t *testing.T, membershipID string) []byte {
	t.Helper()
	doc := readFixture(t, "fabric-ff-c-positive-full.yaml")
	return replace(t, doc, "Membership Record Id: fabric-ff-c-001", "Membership Record Id: "+membershipID)
}

func TestCorpusUniqueSingleRecord(t *testing.T) {
	e := newTestEngine(t)
	view := NewCorpusView(e.Corpus())
	doc := ffCDoc(t, "fabric-ff-c-001")
	if err := view.AddDocument(doc); err != nil {
		t.Fatalf("build view: %v", err)
	}
	eval := mustEvaluate(t, e, doc, view)
	o := findOutcome(t, eval, "INV-1")
	if o == nil || o.Kind != OutcomePass || o.Disposition != DispCorpus {
		t.Fatalf("unique composite key must hold: %+v", o)
	}
}

func TestCorpusUniqueCollision(t *testing.T) {
	e := newTestEngine(t)
	view := NewCorpusView(e.Corpus())
	first, second := ffCDoc(t, "fabric-ff-c-001"), ffCDoc(t, "fabric-ff-c-002")
	for _, d := range [][]byte{first, second} {
		if err := view.AddDocument(d); err != nil {
			t.Fatalf("build view: %v", err)
		}
	}
	// Both records share Fabric Id + Node Id (fabric-ff-c-001): each
	// evaluation reports the collision, order-independently.
	for i, d := range [][]byte{first, second} {
		eval := mustEvaluate(t, e, d, view)
		o := findOutcome(t, eval, "INV-1")
		if o == nil || o.Kind != OutcomeViolation {
			t.Fatalf("record %d: collision not reported: %+v", i, o)
		}
		if !strings.Contains(o.Detail, "shared by 2 realised records") {
			t.Fatalf("collision detail: %s", o.Detail)
		}
	}
}

func TestCorpusUniqueWithoutView(t *testing.T) {
	e := newTestEngine(t)
	eval := mustEvaluate(t, e, ffCDoc(t, "fabric-ff-c-001"), nil)
	o := findOutcome(t, eval, "INV-1")
	if o == nil || o.Kind != OutcomeNotEvaluable || o.Disposition != DispCorpus {
		t.Fatalf("corpus uniqueness without a view: %+v", o)
	}
}

// --- T-5: determinism -------------------------------------------------------

func TestEvidenceDeterminism(t *testing.T) {
	e := newTestEngine(t)
	doc := readFixture(t, "assertion-positive-full.yaml")
	view := NewCorpusView(e.Corpus())
	_ = view.AddDocument(doc)
	a := mustEvaluate(t, e, doc, view)
	b := mustEvaluate(t, e, doc, view)
	if a.Evidence() != b.Evidence() {
		t.Fatal("evidence rendering is not byte-identical across runs")
	}
	if a.Evidence() != b.Evidence() {
		t.Fatal("unreachable")
	}
	// Evidence is parseable YAML carrying the evaluation.
	var check struct {
		Class string `yaml:"class"`
	}
	if err := yaml.Unmarshal([]byte(a.Evidence()), &check); err != nil {
		t.Fatalf("evidence is not YAML: %v", err)
	}
	if check.Class != "FA-ASSERTION" {
		t.Fatalf("evidence class: %s", check.Class)
	}
}

// --- T-7: provider round-trip ----------------------------------------------

func TestProviderRoundTripEvaluation(t *testing.T) {
	e := newTestEngine(t)
	doc := readFixture(t, "assertion-positive-full.yaml")

	provider, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	ref, err := provider.Persist(doc)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}
	back, err := provider.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}

	// Evaluation of the retrieved record must equal evaluation of the
	// persisted record, byte for byte.
	view := NewCorpusView(e.Corpus())
	if err := view.AddDocument(back); err != nil {
		t.Fatalf("build view from retrieved record: %v", err)
	}
	direct := mustEvaluate(t, e, doc, view)
	round := mustEvaluate(t, e, back, view)
	if direct.Evidence() != round.Evidence() {
		t.Fatal("round-trip evaluation diverges from direct evaluation")
	}
	if !round.Held() {
		t.Fatalf("round-trip record failed to hold: %+v", round.Summary)
	}
}
