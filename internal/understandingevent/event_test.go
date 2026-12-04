// Tests for the FA-UNDERSTANDING-EVENT contract realisation (ECOS-F:15
// WS-B-4, milestone M-B4-1 "Contract Complete", deliverable WS-B4-IMP-D1).
//
// Posture (mirroring the understanding-path tests): stdlib testing only; the
// generated layer-1 validator and the generated fixtures are the only
// document-level conformance authority (WP-04 Negative Fixture Principle);
// construction validation is construction-level and never substitutes for the
// generated validator (ADR-0140 D-5: Schema != Governance). Failures are
// asserted as ET-1 typed outcomes, never as untyped errors.
//
// Since the cardinality-scoped derivation repair (WS-B-4 prerequisite
// disposition, Option B) the struct carriage is layer-1 faithful;
// TestStructRenderedEnvelopeValidates asserts document-level validity, and the
// disclosure that previously pinned the gap is resolved by
// AUTHORITY-ECOS-F-15-WS-B-4-PREREQUISITE-DISPOSITION-01 (the full Option A
// alignment is deferred as F15-FC-REF-01).
package understandingevent

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

const registerRev = registryseam.RegisterRevision

// fixturesDir is the generated-fixture estate relative to this package.
const fixturesDir = "../../tests/fixtures/generated"

const testEventID = "fa-understanding-event-100"

// wantTyped asserts a typed ET-1 fail-closed outcome (never untyped errors,
// never success-shaped degradations).
func wantTyped(t *testing.T, err error, what string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected typed failure, got success", what)
	}
	if !store.IsET1(err) {
		t.Fatalf("%s: failure is not ET-1 typed: %v", what, err)
	}
}

// fullAttribution is the complete DP-ID-E attribution set.
var fullAttribution = Attribution{
	RequestedBy: "requested-by-principal",
	ExecutedBy:  "understanding-runtime",
	ReviewedBy:  "governance-review",
	ApprovedBy:  "owning-system",
}

// fullLensChain is a declared two-stage chain in deterministic order (DG-07
// DP-L3), exercising per-stage flow-type carriage (DG-07 D5.2).
var fullLensChain = []LensEntry{
	{Lens: "governance-lens", Version: "1.0.0", Position: 0, FlowType: "Serial"},
	{Lens: "certification-lens", Version: "2.1.0", Position: 1, CompositionMode: "compound", FlowType: "Hybrid"},
}

// mustEvent assembles a fully-constructed Understanding Event candidate: a
// complete contract carriage with every field populated at the construction
// floor (ValidateConstruction passes). Since the derivation repair (WS-B-4
// prerequisite disposition Option B) the struct carriage is layer-1 faithful;
// TestStructRenderedEnvelopeValidates asserts document-level validity.
func mustEvent(t *testing.T) gen.UnderstandingEvent {
	t.Helper()
	e, err := NewEvent(testEventID)
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	e, err = WithAttribution(e, fullAttribution)
	if err != nil {
		t.Fatalf("attribution: %v", err)
	}
	e, err = WithDrivingPerspective(e, nil)
	if err != nil {
		t.Fatalf("driving perspective: %v", err)
	}
	e, err = WithOutputEngram(e, nil)
	if err != nil {
		t.Fatalf("output engram: %v", err)
	}
	e, err = WithPerspectiveContributors(e, []gen.RecordReference{
		{TargetClass: "FA-PERSPECTIVE", Identifier: "fa-perspective-000"},
	})
	if err != nil {
		t.Fatalf("perspective contributors: %v", err)
	}
	e, err = WithLensChain(e, fullLensChain)
	if err != nil {
		t.Fatalf("lens chain: %v", err)
	}
	e, err = WithReasoningGoal(e, map[string]any{"goal": "realise understanding capability", "version": "1.0.0"})
	if err != nil {
		t.Fatalf("reasoning goal: %v", err)
	}
	e, err = WithUnderstandingStrategy(e, map[string]any{"strategy": "specification-consumption", "version": "1.0.0"})
	if err != nil {
		t.Fatalf("understanding strategy: %v", err)
	}
	e, err = WithUnderstandingProvider(e, map[string]any{"provider": "test-provider", "model-version": "1.0.0"})
	if err != nil {
		t.Fatalf("understanding provider: %v", err)
	}
	e, err = WithInputKnowledge(e, []gen.RecordReference{
		{TargetClass: "FA-ASSERTION", Identifier: "fa-assertion-000"},
	})
	if err != nil {
		t.Fatalf("input knowledge: %v", err)
	}
	e, err = WithExternalContext(e, nil)
	if err != nil {
		t.Fatalf("external context: %v", err)
	}
	e, err = WithSignalCarriage(e, []map[string]any{{"note": "SIG carriage pass-through"}})
	if err != nil {
		t.Fatalf("signal carriage: %v", err)
	}
	e, err = WithInputStateReference(e, "register-baseline-14")
	if err != nil {
		t.Fatalf("input state reference: %v", err)
	}
	e, err = WithConflictRecord(e, nil)
	if err != nil {
		t.Fatalf("conflict record: %v", err)
	}
	e, err = WithCandidateOutputs(e, []gen.RecordReference{
		{TargetClass: "FA-ASSERTION", Identifier: "fa-assertion-000"},
	})
	if err != nil {
		t.Fatalf("candidate outputs: %v", err)
	}
	e, err = WithUnderstandingConfidence(e, "0.86")
	if err != nil {
		t.Fatalf("understanding confidence: %v", err)
	}
	e, err = WithDeterminismProfile(e, map[string]any{"profile": "deterministic-lens-chain"})
	if err != nil {
		t.Fatalf("determinism profile: %v", err)
	}
	e, err = WithProvenance(e, map[string]any{"class": "System Initiated"})
	if err != nil {
		t.Fatalf("provenance: %v", err)
	}
	e, err = WithReplayMetadataNonEmpty(e, map[string]any{"regime": "cand-0126"})
	if err != nil {
		t.Fatalf("replay metadata: %v", err)
	}
	e, err = WithMetadata(e, nil)
	if err != nil {
		t.Fatalf("metadata: %v", err)
	}
	if err := ValidateConstruction(e); err != nil {
		t.Fatalf("assembled event fails construction floor: %v", err)
	}
	return e
}

// contractClass locates the FA-UNDERSTANDING-EVENT register class.
func contractClass(t *testing.T) registergen.Class {
	t.Helper()
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	for _, fam := range src.Families {
		for _, c := range fam.Classes {
			if c.ID == ClassUnderstandingEvent {
				return c
			}
		}
	}
	t.Fatalf("class %s not found in contract register", ClassUnderstandingEvent)
	return registergen.Class{}
}

func fieldIndex(fields []registergen.Field, name string) int {
	for i, f := range fields {
		if f.Name == name {
			return i
		}
	}
	return -1
}

// TestClassContractDefinitions pins the amended register class: the two
// routed fields (DP-UE-C/D) at their contracted positions, the flow-type
// clarification on Lens Chain provenance (DG-07 DP-L5/D5.2; DG-10 D4), the
// closed lifecycle and flow vocabularies, the generation reconciliation
// (DP-UE-G), and the canonical identity derivation.
func TestClassContractDefinitions(t *testing.T) {
	class := contractClass(t)

	if class.Status != "field-level-implemented" {
		t.Fatalf("class status = %q, want field-level-implemented", class.Status)
	}
	if class.Generation != "active" {
		t.Fatalf("class generation = %q, want active (DP-UE-G reconciliation)", class.Generation)
	}
	if !strings.Contains(class.DeferralNote, "Generation-status reconciliation") {
		t.Fatalf("deferral note lacks generation-status reconciliation: %s", class.DeferralNote)
	}
	if !strings.Contains(class.DeferralNote, "generation: active") {
		t.Fatalf("deferral note lacks resolved generation posture: %s", class.DeferralNote)
	}

	if got := len(class.Fields); got != 21 {
		t.Fatalf("field count = %d, want 21 (19-field baseline + Signal Carriage + Understanding Confidence)", got)
	}

	// Signal Carriage sits between External Context and Input State
	// Reference (DP-UE-C=A amendment position).
	sc := fieldIndex(class.Fields, "Signal Carriage")
	if sc < 0 {
		t.Fatal("Signal Carriage field missing (DP-UE-C)")
	}
	if ec, isr := fieldIndex(class.Fields, "External Context"), fieldIndex(class.Fields, "Input State Reference"); sc != ec+1 || sc != isr-1 {
		t.Fatalf("Signal Carriage position %d, want between External Context (%d) and Input State Reference (%d)", sc, ec, isr)
	}
	sig := class.Fields[sc]
	if sig.Type != "Sequence" || sig.ElementType != "StructuredRecord" || sig.Cardinality != "zero-or-more" || !sig.Required {
		t.Fatalf("Signal Carriage carriage = %s/%s/%s/required=%v, want Sequence/StructuredRecord/zero-or-more/true", sig.Type, sig.ElementType, sig.Cardinality, sig.Required)
	}
	for _, frag := range []string{"SIG-12", "DP-UE-C", "SIG-11", "Metadata"} {
		if !strings.Contains(sig.ValueRule, frag) {
			t.Fatalf("Signal Carriage value rule lacks %q: %s", frag, sig.ValueRule)
		}
	}

	// Understanding Confidence sits between Candidate Outputs and
	// Determinism Profile (DP-UE-D=C amendment position).
	uc := fieldIndex(class.Fields, "Understanding Confidence")
	if uc < 0 {
		t.Fatal("Understanding Confidence field missing (DP-UE-D)")
	}
	if co, dp := fieldIndex(class.Fields, "Candidate Outputs"), fieldIndex(class.Fields, "Determinism Profile"); uc != co+1 || uc != dp-1 {
		t.Fatalf("Understanding Confidence position %d, want between Candidate Outputs (%d) and Determinism Profile (%d)", uc, co, dp)
	}
	conf := class.Fields[uc]
	if conf.Type != "ConfidenceValue" || conf.Cardinality != "zero-or-one" || !conf.Required {
		t.Fatalf("Understanding Confidence carriage = %s/%s/required=%v, want ConfidenceValue/zero-or-one/true", conf.Type, conf.Cardinality, conf.Required)
	}
	for _, frag := range []string{"DP-UE-D", "authoritative"} {
		if !strings.Contains(conf.ValueRule, frag) {
			t.Fatalf("Understanding Confidence value rule lacks %q: %s", frag, conf.ValueRule)
		}
	}

	// Lens Chain provenance carries the declared flow type (DG-07 DP-L5
	// six-type set, declared never inferred; DG-10 D4) — no new top-level
	// Flow Type field (DP-UE-A=A).
	lc := fieldIndex(class.Fields, "Lens Chain")
	if lc < 0 {
		t.Fatal("Lens Chain field missing")
	}
	for _, frag := range []string{"declared flow type", "Engram Rehydration", "never inferred"} {
		if !strings.Contains(class.Fields[lc].ValueRule, frag) {
			t.Fatalf("Lens Chain value rule lacks %q: %s", frag, class.Fields[lc].ValueRule)
		}
	}
	for _, f := range class.Fields {
		if f.Name == "Flow Type" {
			t.Fatal("no top-level Flow Type field may exist (DP-UE-A=A: amendments only for the two routed gaps)")
		}
	}

	// Driving Perspective / Output Engram remain singular references with
	// their contracted postures.
	dp := class.Fields[fieldIndex(class.Fields, "Driving Perspective")]
	if dp.Type != "RecordReference" || dp.Cardinality != "zero-or-one" {
		t.Fatalf("Driving Perspective carriage = %s/%s", dp.Type, dp.Cardinality)
	}
	oe := class.Fields[fieldIndex(class.Fields, "Output Engram")]
	if oe.Type != "RecordReference" || oe.Cardinality != "zero-or-one" {
		t.Fatalf("Output Engram carriage = %s/%s", oe.Type, oe.Cardinality)
	}
	if !strings.Contains(oe.ValueRule, "absent under Abort") {
		t.Fatalf("Output Engram value rule lacks abort posture: %s", oe.ValueRule)
	}

	// Lifecycle remains the closed seven-state set (ADR-0123 D-8).
	lf := class.Fields[fieldIndex(class.Fields, "Lifecycle")]
	if got := strings.Join(lf.Enum, ","); got != strings.Join(LifecycleStates(), ",") {
		t.Fatalf("lifecycle enum = [%s], want the closed set in declared order", got)
	}
	if !strings.Contains(lf.EnumAuthority, "ADR-0123 D-8") {
		t.Fatalf("lifecycle enum authority = %s", lf.EnumAuthority)
	}

	// Canonical identity derivation (L-27 namespace rule; DP-ID-A).
	id, ok := gen.IdentityOf(ClassUnderstandingEvent, registerRev)
	if !ok {
		t.Fatalf("IdentityOf(%s, %d) refused", ClassUnderstandingEvent, registerRev)
	}
	if id.Namespace != "FA" || id.Name != "UNDERSTANDING-EVENT" || id.Version != strconv.Itoa(registerRev) {
		t.Fatalf("identity = %+v, want FA/UNDERSTANDING-EVENT/%s", id, strconv.Itoa(registerRev))
	}
}

// TestGeneratedFixturesCarryAmendment verifies the regenerated fixture estate
// carries the amended contract: the positive fixtures validate at layer 1 and
// decode with the two routed fields present; every fa-understanding-event
// negative fixture is rejected by its contracted rule.
func TestGeneratedFixturesCarryAmendment(t *testing.T) {
	for _, name := range []string{"fa-understanding-event-positive-full.yaml", "fa-understanding-event-positive-ref-layers.yaml"} {
		data, err := os.ReadFile(filepath.Join(fixturesDir, name))
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}
		ok, violations := ValidateDocument(data)
		if !ok {
			t.Fatalf("%s rejected by layer-1 validator: %v", name, violations)
		}
	}

	data, err := os.ReadFile(filepath.Join(fixturesDir, "fa-understanding-event-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read positive-full fixture: %v", err)
	}
	e, err := DecodeEnvelope(data)
	if err != nil {
		t.Fatalf("decode positive-full fixture: %v", err)
	}
	if e.SignalCarriage == nil || len(e.SignalCarriage) != 0 {
		t.Fatalf("Signal Carriage did not decode as the zero-or-more empty carriage: %+v", e.SignalCarriage)
	}
	if got := *e.UnderstandingConfidence; got != "0.86" {
		t.Fatalf("Understanding Confidence decoded as %q, want the bounded scalar text \"0.86\"", got)
	}
	if e.DrivingPerspective != nil {
		t.Fatalf("Driving Perspective null decoded as %+v, want the nil explicit-None posture", e.DrivingPerspective)
	}

	// Negative fixtures: scoped replay of the WP-04 pattern for this class.
	indexData, err := os.ReadFile(filepath.Join(fixturesDir, "index_gen.yaml"))
	if err != nil {
		t.Fatalf("read fixture index: %v", err)
	}
	var entries []struct {
		File         string `yaml:"file"`
		Expected     string `yaml:"expected"`
		ExpectedRule string `yaml:"expected_rule"`
	}
	if err := yaml.Unmarshal(indexData, &entries); err != nil {
		t.Fatalf("parse fixture index: %v", err)
	}
	negative := 0
	for _, entry := range entries {
		if !strings.HasPrefix(entry.File, "fa-understanding-event-") || entry.Expected != "rejected" {
			continue
		}
		negative++
		t.Run(entry.File, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(fixturesDir, entry.File))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			ok, violations := ValidateDocument(data)
			if ok {
				t.Fatalf("negative fixture accepted; expected rejection by rule %s", entry.ExpectedRule)
			}
			for _, v := range violations {
				if v.Rule == entry.ExpectedRule {
					return
				}
			}
			t.Fatalf("expected violation rule %s, got %v", entry.ExpectedRule, violations)
		})
	}
	if negative == 0 {
		t.Fatal("no fa-understanding-event negative fixtures found in the index")
	}
}

// TestConstructFullEvent exercises the construction surface end to end:
// declared identity, complete field carriage, construction-floor validation,
// mechanical envelope round-trip. Layer-1 validity of the struct-rendered
// envelope is asserted by TestStructRenderedEnvelopeValidates.
func TestConstructFullEvent(t *testing.T) {
	e := mustEvent(t)

	if e.Id != testEventID || e.Lifecycle != LifecycleCreated {
		t.Fatalf("declared identity/lifecycle = %s/%s", e.Id, e.Lifecycle)
	}
	if got := len(e.LensChain); got != 2 {
		t.Fatalf("lens chain entries = %d, want 2", got)
	}
	if e.LensChain[1]["composition-mode"] != "compound" {
		t.Fatalf("declared composition mode not carried: %+v", e.LensChain[1])
	}
	if e.LensChain[0]["composition-mode"] != nil {
		t.Fatalf("undeclared composition mode must not be carried: %+v", e.LensChain[0])
	}

	data, err := RenderEnvelope(e, registerRev)
	if err != nil {
		t.Fatalf("render envelope: %v", err)
	}
	d, err := DecodeEnvelope(data)
	if err != nil {
		t.Fatalf("decode envelope: %v", err)
	}
	if d.Id != e.Id || d.Lifecycle != e.Lifecycle {
		t.Fatalf("identity round-trip broken: %s/%s", d.Id, d.Lifecycle)
	}
	if got := *d.UnderstandingConfidence; got != "0.86" {
		t.Fatalf("Understanding Confidence round-trip = %q", got)
	}
	if len(d.SignalCarriage) != 1 {
		t.Fatalf("Signal Carriage round-trip = %+v", d.SignalCarriage)
	}
	if len(d.LensChain) != 2 || d.LensChain[1]["flow-type"] != "Hybrid" {
		t.Fatalf("Lens Chain round-trip = %+v", d.LensChain)
	}
	if len(d.InputKnowledge) != 1 || d.InputKnowledge[0] != (gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "fa-assertion-000"}) {
		t.Fatalf("Input Knowledge round-trip = %+v", d.InputKnowledge)
	}
	if d.InputStateReference != "register-baseline-14" {
		t.Fatalf("Input State Reference round-trip = %q", d.InputStateReference)
	}
	if err := ValidateConstruction(d); err != nil {
		t.Fatalf("decoded event fails construction floor: %v", err)
	}
}

// TestStructRenderedEnvelopeValidates replaces the pinned fidelity-gap test
// (TestDisclosedFidelityGapPinned, removed under the WS-B-4 prerequisite
// disposition AUTHORITY-ECOS-F-15-WS-B-4-PREREQUISITE-DISPOSITION-01,
// Option B): the singular zero-or-one RecordReference fields and the
// zero-or-one Understanding Confidence now derive as nullable carriage, so a
// struct-rendered envelope is layer-1 valid. Positive round-trip validation
// is asserted for both postures: references carried and explicit None.
func TestStructRenderedEnvelopeValidates(t *testing.T) {
	t.Run("carried references validate", func(t *testing.T) {
		e := mustEvent(t)
		dp := &gen.RecordReference{TargetClass: "FA-PERSPECTIVE", Identifier: "fa-perspective-000"}
		e, err := WithDrivingPerspective(e, dp)
		if err != nil {
			t.Fatalf("driving perspective: %v", err)
		}
		oe := &gen.RecordReference{TargetClass: "FA-ENGRAM", Identifier: "fa-engram-000"}
		e, err = WithOutputEngram(e, oe)
		if err != nil {
			t.Fatalf("output engram: %v", err)
		}
		data, err := RenderEnvelope(e, registerRev)
		if err != nil {
			t.Fatalf("render envelope: %v", err)
		}
		ok, violations := ValidateDocument(data)
		if !ok {
			t.Fatalf("struct-rendered envelope rejected at layer 1: %v", violations)
		}
		d, err := DecodeEnvelope(data)
		if err != nil {
			t.Fatalf("decode envelope: %v", err)
		}
		if *d.DrivingPerspective != *dp || *d.OutputEngram != *oe {
			t.Fatalf("reference round-trip = %+v / %+v, want %+v / %+v", d.DrivingPerspective, d.OutputEngram, dp, oe)
		}
	})

	t.Run("explicit None and absent confidence validate as explicit nulls", func(t *testing.T) {
		e := mustEvent(t)
		e.UnderstandingConfidence = nil // Absent posture (ACM-1)
		data, err := RenderEnvelope(e, registerRev)
		if err != nil {
			t.Fatalf("render envelope: %v", err)
		}
		ok, violations := ValidateDocument(data)
		if !ok {
			t.Fatalf("explicit-None envelope rejected at layer 1: %v", violations)
		}
		// The absence carriage must be the explicit null, never an empty
		// scalar (ACM-2/ACM-3).
		var doc struct {
			Object map[string]yaml.Node `yaml:"object"`
		}
		if err := yaml.Unmarshal(data, &doc); err != nil {
			t.Fatalf("parse rendered envelope: %v", err)
		}
		for _, field := range []string{"Driving Perspective", "Output Engram", "Understanding Confidence"} {
			node, ok := doc.Object[field]
			if !ok {
				t.Fatalf("field %q absent from rendered document", field)
			}
			if node.Tag != "!!null" {
				t.Fatalf("field %q rendered as %s %q, want explicit null", field, node.Tag, node.Value)
			}
		}
		d, err := DecodeEnvelope(data)
		if err != nil {
			t.Fatalf("decode envelope: %v", err)
		}
		if d.DrivingPerspective != nil || d.OutputEngram != nil || d.UnderstandingConfidence != nil {
			t.Fatalf("explicit-None round-trip = %+v / %+v / %+v, want nil carriage", d.DrivingPerspective, d.OutputEngram, d.UnderstandingConfidence)
		}
	})

	t.Run("zero confidence is present and distinct from absence", func(t *testing.T) {
		e := mustEvent(t)
		e, err := WithUnderstandingConfidence(e, "0.0")
		if err != nil {
			t.Fatalf("zero confidence: %v", err)
		}
		data, err := RenderEnvelope(e, registerRev)
		if err != nil {
			t.Fatalf("render envelope: %v", err)
		}
		if ok, violations := ValidateDocument(data); !ok {
			t.Fatalf("zero-confidence envelope rejected at layer 1: %v", violations)
		}
		d, err := DecodeEnvelope(data)
		if err != nil {
			t.Fatalf("decode envelope: %v", err)
		}
		if d.UnderstandingConfidence == nil || *d.UnderstandingConfidence != "0.0" {
			t.Fatalf("0.0 round-trip = %v, want the carried extremely-low judgement (ACM-4)", d.UnderstandingConfidence)
		}
	})

	t.Run("wrong typed targets refused", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithDrivingPerspective(e, &gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "fa-assertion-000"})
		wantTyped(t, err, "wrong driving-perspective target")
		_, err = WithOutputEngram(e, &gen.RecordReference{TargetClass: "FA-PERSPECTIVE", Identifier: "fa-perspective-000"})
		wantTyped(t, err, "wrong output-engram target")
	})
}

// TestConstructionFloor exercises the construction-level contract floor:
// every defect is a typed ET-1 fail-closed outcome.
func TestConstructionFloor(t *testing.T) {
	t.Run("empty identity refused", func(t *testing.T) {
		_, err := NewEvent("")
		wantTyped(t, err, "empty identity")
	})
	t.Run("placeholder identity refused", func(t *testing.T) {
		_, err := NewEvent(PlaceholderIdentity)
		wantTyped(t, err, "placeholder identity")
		if !strings.Contains(err.Error(), "retired") {
			t.Fatalf("placeholder refusal does not cite retirement: %v", err)
		}
	})
	t.Run("unknown lifecycle refused by vocabulary", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithLifecycle(e, "Void")
		wantTyped(t, err, "unknown lifecycle")
	})
	t.Run("unknown lifecycle refused by construction floor", func(t *testing.T) {
		e := mustEvent(t)
		e.Lifecycle = "Void"
		wantTyped(t, ValidateConstruction(e), "unknown lifecycle")
	})
	t.Run("whitespace understanding confidence refused by carriage", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithUnderstandingConfidence(e, "   ")
		wantTyped(t, err, "whitespace understanding confidence")
	})
	t.Run("whitespace understanding confidence refused by construction floor", func(t *testing.T) {
		e := mustEvent(t)
		ws := "   "
		e.UnderstandingConfidence = &ws
		wantTyped(t, ValidateConstruction(e), "whitespace understanding confidence")
	})
	t.Run("empty provider map refused", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithUnderstandingProvider(e, nil)
		wantTyped(t, err, "empty provider map")
		e.UnderstandingProvider = map[string]any{}
		wantTyped(t, ValidateConstruction(e), "empty provider map at floor")
	})
	t.Run("empty reasoning goal refused", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithReasoningGoal(e, nil)
		wantTyped(t, err, "empty reasoning goal")
	})
	t.Run("empty understanding strategy refused", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithUnderstandingStrategy(e, nil)
		wantTyped(t, err, "empty understanding strategy")
	})
	t.Run("empty determinism profile refused", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithDeterminismProfile(e, nil)
		wantTyped(t, err, "empty determinism profile")
	})
	t.Run("empty provenance refused", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithProvenance(e, nil)
		wantTyped(t, err, "empty provenance")
	})
	t.Run("lens entry missing version refused", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithLensChain(e, []LensEntry{{Lens: "governance-lens", Position: 0}})
		wantTyped(t, err, "lens entry missing version")
	})
	t.Run("lens entry negative position refused", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithLensChain(e, []LensEntry{{Lens: "governance-lens", Version: "1.0.0", Position: -1}})
		wantTyped(t, err, "lens entry negative position")
	})
	t.Run("lens entry undeclared flow type refused", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithLensChain(e, []LensEntry{{Lens: "governance-lens", Version: "1.0.0", Position: 0, FlowType: "Inferred"}})
		wantTyped(t, err, "undeclared flow type")
	})
	t.Run("incomplete attribution refused by construction floor", func(t *testing.T) {
		e := mustEvent(t)
		e, err := WithAttribution(e, Attribution{RequestedBy: "requested-by-principal", ExecutedBy: "understanding-runtime"})
		if err != nil {
			t.Fatalf("attribution: %v", err)
		}
		wantTyped(t, ValidateConstruction(e), "incomplete attribution")
	})
	t.Run("absent attribution refused by construction floor", func(t *testing.T) {
		e := mustEvent(t)
		e.Attribution = nil
		wantTyped(t, ValidateConstruction(e), "absent attribution")
	})
	t.Run("missing input state reference refused", func(t *testing.T) {
		e := mustEvent(t)
		e.InputStateReference = ""
		wantTyped(t, ValidateConstruction(e), "missing input state reference")
	})
	t.Run("empty identity refused by construction floor", func(t *testing.T) {
		e := mustEvent(t)
		e.Id = ""
		wantTyped(t, ValidateConstruction(e), "empty identity at floor")
	})
	t.Run("placeholder identity refused by construction floor", func(t *testing.T) {
		e := mustEvent(t)
		e.Id = PlaceholderIdentity
		wantTyped(t, ValidateConstruction(e), "placeholder identity at floor")
	})
}

// TestFlowTypeVocabulary pins the closed six-type flow-type set in declared
// order (DG-07 DP-L5), its membership behaviour, and the value-only carriage
// posture (no per-type identifiers exist — see the package doc).
func TestFlowTypeVocabulary(t *testing.T) {
	want := []string{"Direct", "Serial", "Parallel", "Federated", "Engram Rehydration", "Hybrid"}
	got := FlowTypes()
	if len(got) != len(want) {
		t.Fatalf("flow types = %d members, want 6", len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("flow type %d = %q, want %q", i, got[i], want[i])
		}
		if !IsFlowType(got[i]) {
			t.Fatalf("declared flow type %q refused by membership", got[i])
		}
	}
	for _, s := range []string{"", "Inferred", "direct", "engram rehydration"} {
		if IsFlowType(s) {
			t.Fatalf("non-member %q admitted to the flow-type set", s)
		}
	}
}

// TestLifecycleVocabulary pins the closed seven-state lifecycle set in
// declared order (ADR-0123 D-8) and its membership behaviour.
func TestLifecycleVocabulary(t *testing.T) {
	want := []string{LifecycleCreated, LifecycleExecuting, LifecycleCompleted, LifecycleFailed, LifecycleSuperseded, LifecycleArchived, LifecycleRetired}
	got := LifecycleStates()
	if len(got) != len(want) {
		t.Fatalf("lifecycle states = %d members, want 7", len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("lifecycle state %d = %q, want %q", i, got[i], want[i])
		}
		if !IsLifecycleState(got[i]) {
			t.Fatalf("declared lifecycle state %q refused by membership", got[i])
		}
	}
	for _, s := range []string{"", "Void", "created"} {
		if IsLifecycleState(s) {
			t.Fatalf("non-member %q admitted to the lifecycle set", s)
		}
	}
}

// TestEnvelopeDecodeTypedRefusals covers the decode surface: non-event
// payloads, absent type and malformed documents are ET-1 typed failures,
// never success-shaped results.
func TestEnvelopeDecodeTypedRefusals(t *testing.T) {
	t.Run("non-event payload refused", func(t *testing.T) {
		data := []byte("revision: 14\ntype: FA-ASSERTION\nobject:\n  Id: fa-assertion-000\n")
		_, err := DecodeEnvelope(data)
		wantTyped(t, err, "non-event payload")
	})
	t.Run("absent type refused", func(t *testing.T) {
		data := []byte("revision: 14\nobject: {}\n")
		_, err := DecodeEnvelope(data)
		wantTyped(t, err, "absent type")
	})
	t.Run("malformed document refused", func(t *testing.T) {
		data := []byte("revision: [1, 2]\ntype: FA-UNDERSTANDING-EVENT\nobject: {}\n")
		_, err := DecodeEnvelope(data)
		wantTyped(t, err, "malformed document")
	})
}
