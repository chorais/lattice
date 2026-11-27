// Path tests for the ECOS-F:8:9 Understanding realisation
// (AUTHORITY-ECOS-F-8-9-COMMISSION-01): the acceptance criteria
// AC-8-9-1..AC-8-9-12 exercised against the certified estate — the fs
// provider and the Registry Seam are consumed exactly as certified; the
// identities are deterministic canonical ULIDs (identity issuance remains
// out of scope, IA-01 §15).
package understanding

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
)

const registerRev = registryseam.RegisterRevision

// ulidBase/ulidAlphabet/testULID mirror the assertion-path test posture:
// deterministic canonical ULIDs for test identities.
const ulidBase = "01ARZ3NDEKTSV4RRFFQ69G5F"

const ulidAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

func testULID(n int) string {
	return ulidBase + string(ulidAlphabet[(n/32)%32]) + string(ulidAlphabet[n%32])
}

// newFixture constructs the certified-estate fixtures: an fs provider over a
// temp root, the Understanding path over it, and the Registry Seam resolver.
func newFixture(t *testing.T) (*Path, *Resolver) {
	t.Helper()
	provider, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open fs provider: %v", err)
	}
	path, err := New(provider, registerRev)
	if err != nil {
		t.Fatalf("new understanding path: %v", err)
	}
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	seam, err := registryseam.New(src)
	if err != nil {
		t.Fatalf("construct seam: %v", err)
	}
	resolver, err := NewResolver(seam)
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	return path, resolver
}

// fixtureArtefact builds a valid Understanding Artefact candidate (V-1..V-9
// satisfied once the digest is computed): descriptive content only, the full
// PR-1..PR-6 carriage floor, typed lineage/source references, the nine
// R-2 replay pins and canonical input digests.
func fixtureArtefact(n int) gen.Understanding {
	a := gen.Understanding{
		Id:        testULID(n),
		Namespace: NamespaceUnderstanding,
		Name:      "test-understanding",
		Version:   "1.0.0",
		UnderstandingResults: []map[string]any{
			{"result": "descriptive observation", "detail": "the demonstration content"},
		},
		UnderstandingCandidates: []map[string]any{
			{"candidate": "descriptive candidate content"},
		},
		UnderstandingSignals: []map[string]any{
			{"signal": "descriptive signal content"},
		},
		Authority: "Programme Authority (ECOS charter lineage)",
		Provenance: map[string]any{
			"producing-event":   testULID(n + 100),
			"domain":            "ECOS",
			"authority-posture": "direct authority under the Programme Authority charter lineage",
		},
		DerivedFrom: []gen.RecordReference{
			{TargetClass: ClassUnderstanding, Identifier: testULID(n + 1)},
		},
		SourceKnowledge: []gen.RecordReference{
			{TargetClass: "FA-ASSERTION", Identifier: testULID(n + 2)},
		},
		ReplayPins: map[string]any{
			"knowledge-state":  "register-baseline-14",
			"perspective":      "programme-authority",
			"lens-chain":       []any{"governance-lens", "certification-lens"},
			"reasoning-goal":   "realise understanding capability",
			"strategy":         "specification-consumption",
			"provider":         "test-provider",
			"provider-version": "1.0.0",
			"model-version":    "1.0.0",
			"context":          "ECOS-F:8:9 demonstration",
		},
		CanonicalInputDigests: map[string]any{
			"knowledge-state": "sha256:" + strings.Repeat("aa", 32),
		},
	}
	return a
}

// withDigest computes and sets the canonical production digest (PR-6
// carriage) for the candidate as assembled.
func withDigest(a gen.Understanding) gen.Understanding {
	digest, err := ComputeDigest(a)
	if err != nil {
		panic(err) // test fixture: the candidate is well-formed by construction
	}
	a.CanonicalProductionDigest = digest
	return a
}

// deterministicProducer is the deterministic test producer (the Producer
// interface model): the same pinned inputs always yield the fixture output.
type deterministicProducer struct {
	results    []map[string]any
	candidates []map[string]any
	signals    []map[string]any
}

func (p *deterministicProducer) Identity() ProviderIdentity {
	return ProviderIdentity{Provider: "test-provider", ProviderVer: "1.0.0", ModelVersion: "1.0.0"}
}

func (p *deterministicProducer) Produce(in ProductionInput) (ProductionOutput, error) {
	return ProductionOutput{Results: p.results, Candidates: p.candidates, Signals: p.signals}, nil
}

// fixtureProducer returns a producer whose output matches the fixture
// artefact's descriptive sequences (replay digest equivalence).
func fixtureProducer(a gen.Understanding) *deterministicProducer {
	return &deterministicProducer{
		results:    a.UnderstandingResults,
		candidates: a.UnderstandingCandidates,
		signals:    a.UnderstandingSignals,
	}
}

// useInputs returns complete, denial-free D-3 evaluation inputs.
func useInputs() EvaluationInputs {
	return EvaluationInputs{
		CurrentContext: map[string]any{"frame": "use"},
		Policy:         map[string]any{"posture": "local-sovereign"},
		Access:         map[string]any{"scope": "demonstration"},
		Compatibility:  map[string]any{"surface": "path"},
		AuthorityTrust: map[string]any{"basis": "use-time evaluation"},
	}
}

func wantTyped(t *testing.T, err error, class string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected typed failure %s, got nil", class)
	}
	if !store.IsET1(err) {
		t.Fatalf("failure is not ET-1 fail closed: %v", err)
	}
	if got := store.ViolationRule(err); got != class {
		t.Fatalf("violation rule = %q, want %s (%v)", got, class, err)
	}
}

// --- AC-8-9-1 / AC-8-9-2: create, persist, retrieve -------------------------

func TestAdmitRetrieveRoundTrip(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(1))

	ref, err := path.Admit(a)
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if ref.Class != ClassUnderstanding || ref.ID != a.Id {
		t.Fatalf("ref = %+v, want class %s id %s", ref, ClassUnderstanding, a.Id)
	}
	if ok, err := path.Exists(a.Id); err != nil || !ok {
		t.Fatalf("exists = %v, %v; want true, nil", ok, err)
	}
	got, err := path.Retrieve(a.Id)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if got.Id != a.Id || got.Namespace != a.Namespace || got.CanonicalProductionDigest != a.CanonicalProductionDigest {
		t.Fatalf("retrieved artefact diverges: %+v", got)
	}
}

// --- AC-8-9-3: admission pathway, V-1..V-9 and F-1..F-12 --------------------

func TestAdmitHappyPathRealisesV1toV9(t *testing.T) {
	path, _ := newFixture(t)
	// The happy path exercises every posture: V-1 identity, V-2 floor, V-3
	// references, V-4/V-5 scans, V-6 lineage, V-7 sources, V-8 round-trip,
	// V-9 digest verifiability — and the certified pipeline underneath.
	if _, err := path.Admit(withDigest(fixtureArtefact(2))); err != nil {
		t.Fatalf("admit: %v", err)
	}
}

func TestAdmitF1NamespaceViolation(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(3))
	a.Namespace = "other/namespace"
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-8")
}

func TestAdmitF3ProducingEventUnanswerable(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(4))
	delete(a.Provenance, "producing-event")
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-3")
}

func TestAdmitF2DomainUnanswerable(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(5))
	delete(a.Provenance, "domain")
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-9")
}

func TestAdmitF2LineageUnanswerable(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(6))
	a.DerivedFrom = nil
	a.Supersedes = nil
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-9")
}

func TestAdmitF4UntypedReference(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(7))
	a.SourceKnowledge[0].TargetClass = ""
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-8")
}

func TestAdmitF4LocatorCarryingReference(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(8))
	loc := gen.RecordLocator{Scheme: "file", Address: "/tmp/x"}
	a.SourceKnowledge[0].Locator = &loc
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-8")
}

func TestAdmitF4DiscoveryExpressionReference(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(9))
	a.SourceKnowledge[0].Identifier = "fa-assertion-*"
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-8")
}

func TestAdmitF5MustNotTravel(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(10))
	a.Provenance["trust verdict"] = "accepted"
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-9")
}

func TestAdmitF6AbsenceGuarantee(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(11))
	a.Metadata = map[string]any{"engram staging": true}
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-8")
}

func TestAdmitF7DuplicateFailsClosed(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(12))
	if _, err := path.Admit(a); err != nil {
		t.Fatalf("first admit: %v", err)
	}
	_, err := path.Admit(a)
	if err == nil || !store.IsET1(err) {
		t.Fatalf("duplicate admit = %v, want ET-1 fail closed", err)
	}
}

func TestAdmitF9ZeroSourceReferences(t *testing.T) {
	path, _ := newFixture(t)
	a := withDigest(fixtureArtefact(13))
	a.SourceKnowledge = nil
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-9")
}

func TestAdmitF11DigestUnverifiable(t *testing.T) {
	path, _ := newFixture(t)
	a := fixtureArtefact(14)
	a.CanonicalProductionDigest = strings.Repeat("bb", 32) // carried, not computed
	_, err := path.Admit(a)
	wantTyped(t, err, "FF-9")
}

// --- AC-8-9-4: seam resolution ----------------------------------------------

func TestResolveClassDesignationsThroughSeam(t *testing.T) {
	_, resolver := newFixture(t)
	for _, target := range []string{"ECOS-UNDERSTANDING", "FA-ASSERTION", "FA-ENGRAM"} {
		outcome, err := resolver.Resolve(target)
		if err != nil {
			t.Fatalf("resolve %s: %v", target, err)
		}
		if outcome.Regime != registryseam.RegimeRG1 {
			t.Fatalf("resolve %s regime = %q, want RG-1", target, outcome.Regime)
		}
	}
}

func TestResolveReferenceTypedAndRefusesProhibitedForms(t *testing.T) {
	_, resolver := newFixture(t)
	if _, err := resolver.ResolveReference(gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: testULID(30)}); err != nil {
		t.Fatalf("typed reference resolve: %v", err)
	}
	// Untyped linkage never resolves (IX-5/BV-6).
	if _, err := resolver.ResolveReference(gen.RecordReference{Identifier: testULID(31)}); err == nil {
		t.Fatal("untyped reference resolved; want typed refusal")
	}
	// Discovery-expression linkage never resolves (INV-8-19).
	if _, err := resolver.ResolveReference(gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "a?[x]"}); err == nil {
		t.Fatal("discovery-expression reference resolved; want typed refusal")
	}
}

func TestResolveUnknownClassFailsTyped(t *testing.T) {
	_, resolver := newFixture(t)
	_, err := resolver.Resolve("ECOS-NOSUCHCLASS")
	if err == nil {
		t.Fatal("unknown class resolved; want typed failure")
	}
}

// --- AC-8-9-5: provenance carriage, CR-5 ------------------------------------

func TestAppendOnlyLineageExtendsNeverRewrites(t *testing.T) {
	base := map[string]any{"producing-event": testULID(40), "domain": "ECOS"}
	extended, err := AppendOnlyLineage(base, map[string]any{"consumption-event": testULID(41)})
	if err != nil {
		t.Fatalf("append-only extension refused: %v", err)
	}
	if len(extended) != 3 {
		t.Fatalf("extended chain has %d elements, want 3", len(extended))
	}
	if len(base) != 2 {
		t.Fatalf("base chain mutated: %d elements", len(base))
	}
	// A duplicate extension over an existing element is a rewrite attempt.
	_, err = AppendOnlyLineage(base, map[string]any{"domain": "OTHER"})
	if err == nil {
		t.Fatal("duplicate extension accepted; want CR-5 violation")
	}
	if !store.IsET1(err) || store.ViolationRule(err) != FF9 {
		t.Fatalf("CR-5 violation rule = %v, want FF-9 ET-1", err)
	}
}

// --- AC-8-9-6: Layer-B trust consumption ------------------------------------

func TestTrustEvaluateAtUsePermits(t *testing.T) {
	v, err := EvaluateAtUse(useInputs())
	if err != nil || !v.Permitted {
		t.Fatalf("verdict = %+v, %v; want permitted", v, err)
	}
}

func TestTrustMissingInputRefuses(t *testing.T) {
	in := useInputs()
	in.Access = nil
	v, err := EvaluateAtUse(in)
	if err == nil || v.Permitted {
		t.Fatalf("missing input permitted; want FF-10 refusal: %+v %v", v, err)
	}
	if err != ErrTrustRefusal {
		t.Fatalf("refusal error = %v, want ErrTrustRefusal", err)
	}
}

func TestTrustDenialConditionRefuses(t *testing.T) {
	in := useInputs()
	in.AuthorityTrust = map[string]any{"decision": "refused"}
	v, err := EvaluateAtUse(in)
	if err == nil || v.Permitted {
		t.Fatalf("denial condition permitted; want FF-10 refusal: %+v %v", v, err)
	}
}

func TestFF9AsCause(t *testing.T) {
	err := FF9AsCause(store.ET1("demo", "", "", "unanswerable"))
	if !store.IsET1(err) || store.ViolationRule(err) != FF9 {
		t.Fatalf("FF-9-as-cause rule = %v, want FF-9", err)
	}
}

// --- AC-8-9-7: replay RP-1..RP-6 / FM-1..FM-5 --------------------------------

func TestReplayHappyPathDigestMatch(t *testing.T) {
	a := withDigest(fixtureArtefact(20))
	report, err := Replay(a, fixtureProducer(a), nil, useInputs())
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !report.DigestMatch || report.CarriedDigest != report.RecomputedDigest {
		t.Fatalf("replay digest mismatch: %+v", report)
	}
	if len(report.PhasesCompleted) != 4 {
		t.Fatalf("phases = %v, want 4", report.PhasesCompleted)
	}
	if !report.TrustReevaluatedAtReplayUsePoint {
		t.Fatal("trust not re-evaluated at replay use point (RP-5)")
	}
	if len(report.Evidence) != 1 || report.Evidence[0].ID != "E-1" {
		t.Fatalf("replay evidence = %+v, want E-1", report.Evidence)
	}
	if report.Identity.String() != a.Namespace+"/"+a.Name+"@"+a.Version {
		t.Fatalf("replay identity = %s, want %s", report.Identity.String(), IdentityOf(a).String())
	}
}

func TestReplayUnpinableInputIsFM1(t *testing.T) {
	a := withDigest(fixtureArtefact(21))
	delete(a.ReplayPins, "reasoning-goal")
	_, err := Replay(a, fixtureProducer(a), nil, useInputs())
	wantTyped(t, err, FM1)
}

func TestReplayNoPinsIsFM1(t *testing.T) {
	a := withDigest(fixtureArtefact(22))
	a.ReplayPins = nil
	_, err := Replay(a, fixtureProducer(a), nil, useInputs())
	wantTyped(t, err, FM1)
}

func TestReplayProvenanceIncompletenessIsFM5(t *testing.T) {
	a := withDigest(fixtureArtefact(23))
	a.Authority = "" // carriage floor unanswerable for replay (P-1, INV-8-9)
	_, err := Replay(a, fixtureProducer(a), nil, useInputs())
	wantTyped(t, err, FM5)
}

func TestReplayTrustRefusalIsFM4(t *testing.T) {
	a := withDigest(fixtureArtefact(24))
	in := useInputs()
	in.Compatibility = map[string]any{"refused": true}
	_, err := Replay(a, fixtureProducer(a), nil, in)
	wantTyped(t, err, FM4)
}

func TestReplayMismatchIsFM2(t *testing.T) {
	a := withDigest(fixtureArtefact(25))
	divergent := &deterministicProducer{
		results:    []map[string]any{{"result": "different content"}},
		candidates: a.UnderstandingCandidates,
		signals:    a.UnderstandingSignals,
	}
	_, err := Replay(a, divergent, nil, useInputs())
	wantTyped(t, err, FM2)
}

func TestReplayNoProducerIsFM1(t *testing.T) {
	a := withDigest(fixtureArtefact(26))
	_, err := Replay(a, nil, nil, useInputs())
	wantTyped(t, err, FM1)
}

func TestReplayResolvesReferencesThroughSeam(t *testing.T) {
	a := withDigest(fixtureArtefact(27))
	_, resolver := newFixture(t)
	if _, err := Replay(a, fixtureProducer(a), resolver, useInputs()); err != nil {
		t.Fatalf("replay with seam resolver: %v", err)
	}
	// An unresolvable reference carriage is an FM-1 refusal.
	b := withDigest(fixtureArtefact(28))
	b.SourceKnowledge[0].TargetClass = "ECOS-NOSUCHCLASS"
	if _, err := Replay(b, fixtureProducer(b), resolver, useInputs()); err == nil || store.ViolationRule(err) != FM1 {
		t.Fatalf("unresolvable carriage = %v, want FM-1", err)
	}
}

// --- AC-8-9-8: Engram boundary -----------------------------------------------

func TestBoundaryConsumeAsInputIsReadOnly(t *testing.T) {
	gate := NewGate()
	a := withDigest(fixtureArtefact(30))
	got, err := gate.ConsumeAsInput(a)
	if err != nil {
		t.Fatalf("consume as input: %v", err)
	}
	if got.Id != a.Id || got.CanonicalProductionDigest != a.CanonicalProductionDigest {
		t.Fatal("consumption mutated the artefact (IX-8 posture)")
	}
}

func TestBoundaryLinkTypedReference(t *testing.T) {
	gate := NewGate()
	if err := gate.LinkTypedReference(gen.RecordReference{TargetClass: "FA-ENGRAM", Identifier: testULID(50)}); err != nil {
		t.Fatalf("typed linkage refused: %v", err)
	}
	loc := gen.RecordLocator{Scheme: "file", Address: "/tmp/x"}
	if err := gate.LinkTypedReference(gen.RecordReference{TargetClass: "FA-ENGRAM", Identifier: testULID(51), Locator: &loc}); err == nil {
		t.Fatal("locator linkage accepted; want IX-5 refusal")
	}
	if err := gate.LinkTypedReference(gen.RecordReference{TargetClass: "FA-ENGRAM", Identifier: "x{y}"}); err == nil {
		t.Fatal("discovery-expression linkage accepted; want IX-5 refusal")
	}
}

func TestBoundaryObserveProvenance(t *testing.T) {
	gate := NewGate()
	a := withDigest(fixtureArtefact(52))
	view, err := gate.ObserveProvenance(a)
	if err != nil {
		t.Fatalf("observe provenance: %v", err)
	}
	if view["domain"] != "ECOS" {
		t.Fatalf("observed domain = %v, want ECOS", view["domain"])
	}
	// Unanswerable floor at the observation point is FF-9, never silently
	// accepted (BV-11).
	a2 := a
	a2.Authority = ""
	if _, err := gate.ObserveProvenance(a2); err == nil || store.ViolationRule(err) != FF9 {
		t.Fatalf("unanswerable observation = %v, want FF-9", err)
	}
}

func TestBoundaryEscalationRouting(t *testing.T) {
	gate := NewGate()
	for _, ec := range []string{"EC-1", "EC-2", "EC-3", "EC-4"} {
		if err := gate.Escalate(ec); err == nil {
			t.Fatalf("%s escalation produced no routing condition", ec)
		} else if !strings.Contains(err.Error(), "CR-3") {
			t.Fatalf("%s escalation does not route under CR-3: %v", ec, err)
		}
	}
	if err := gate.Escalate("EC-9"); err == nil || !store.IsET1(err) {
		t.Fatalf("unknown escalation = %v, want ET-1", err)
	}
}

func TestIXRefusalsCarryBVRealisations(t *testing.T) {
	cases := map[*BoundaryRefusal]string{
		IX1Refused: "BV-1", IX2Refused: "BV-2", IX3Refused: "BV-3",
		IX4Refused: "BV-4", IX5Refused: "BV-6", IX6Refused: "BV-7",
		IX7Refused: "BV-8", IX8Refused: "BV-9",
	}
	for refusal, bv := range cases {
		if refusal.BV != bv {
			t.Fatalf("%s carries %s, want %s", refusal.IX, refusal.BV, bv)
		}
		if refusal.Error() == "" || TrustCrossingRefused.IX != "IX-4" {
			t.Fatalf("refusal surface malformed: %+v", refusal)
		}
	}
}

// --- AC-8-9-9: provider framework --------------------------------------------

func TestProviderRegistryRegisterLookupDuplicate(t *testing.T) {
	reg := NewRegistry()
	p := fixtureProducer(withDigest(fixtureArtefact(60)))
	if err := reg.Register(p); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := reg.Register(p); err == nil || !store.IsET1(err) {
		t.Fatal("duplicate identity registered; want ET-1 refusal")
	}
	if _, err := reg.Lookup(p.Identity()); err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if _, err := reg.Lookup(ProviderIdentity{Provider: "x", ProviderVer: "y", ModelVersion: "z"}); err == nil {
		t.Fatal("unregistered provider looked up; want typed refusal")
	}
	if keys := reg.Registered(); len(keys) != 1 || keys[0] != "test-provider@1.0.0/1.0.0" {
		t.Fatalf("registered = %v", keys)
	}
	// An incomplete identity cannot register (it cannot pin replay inputs).
	if err := reg.Register(&deterministicProducer{}); err == nil {
		t.Fatal("incomplete identity registered; want refusal")
	}
}

// --- AC-8-9-10: behavioural evidence exists and is reproducible --------------

func TestEvidenceCorpusComplete(t *testing.T) {
	a := withDigest(fixtureArtefact(70))
	_, resolver := newFixture(t)
	report, err := Replay(a, fixtureProducer(a), resolver, useInputs())
	if err != nil {
		t.Fatalf("replay: %v", err)
	}

	pkg := EvidencePackage{}
	add := func(item EvidenceItem, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("evidence builder: %v", err)
		}
		pkg.Add(item)
	}

	// Replay half (E-1..E-5).
	add(ReplayEvidenceE1(report))
	add(ResolutionEvidenceE2([]ResolutionTrace{
		{Target: "FA-ASSERTION", ResolvedClass: "FA-ASSERTION", Regime: registryseam.RegimeRG1, Revision: registerRev},
		{Target: "ECOS-UNDERSTANDING", ResolvedClass: "ECOS-UNDERSTANDING", Regime: registryseam.RegimeRG1, Revision: registerRev},
	}))
	add(TrustEvidenceE3(1, true))
	add(FailureEvidenceE4([]FailurePathObservation{
		{Path: "unpinable-input", TypedClass: FM1},
		{Path: "replay-mismatch", TypedClass: FM2},
	}))
	add(ProviderEvidenceE5(map[string]string{"ride-a": report.CarriedDigest, "ride-b": report.CarriedDigest}))

	// Engram half (EB-1..EB-8).
	add(BoundaryEvidenceEB1(a))
	add(BoundaryEvidenceEB2(a))
	pkg.Add(BoundaryEvidenceEB3())
	add(BoundaryEvidenceEB4(report))
	add(BoundaryEvidenceEB5(a))
	add(BoundaryEvidenceEB6(a))
	pkg.Add(BoundaryEvidenceEB7())
	pkg.Add(BoundaryEvidenceEB8())

	if len(pkg.Items) != 13 {
		t.Fatalf("evidence package has %d items, want 13", len(pkg.Items))
	}
	first, err := pkg.Render()
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	second, err := pkg.Render()
	if err != nil {
		t.Fatalf("render again: %v", err)
	}
	if string(first) != string(second) {
		t.Fatal("evidence rendering is not deterministic (AC-8-9-10)")
	}
	for _, want := range []string{"E-1", "E-2", "E-3", "E-4", "E-5", "EB-1", "EB-2", "EB-3", "EB-4", "EB-5", "EB-6", "EB-7", "EB-8"} {
		if !strings.Contains(string(first), "id: "+want) {
			t.Fatalf("evidence package missing %s", want)
		}
	}
}

func TestEvidenceBuildersRefuseInvalidInputs(t *testing.T) {
	a := withDigest(fixtureArtefact(71))
	// E-1 requires a digest-matched replay.
	if _, err := ReplayEvidenceE1(ReplayReport{DigestMatch: false}); err == nil {
		t.Fatal("E-1 accepted a divergent replay")
	}
	// E-4 requires at least one observation.
	if _, err := FailureEvidenceE4(nil); err == nil {
		t.Fatal("E-4 accepted zero observations")
	}
	// EB-1 refuses prohibited machinery in carriage.
	bad := a
	bad.Metadata = map[string]any{"engram staging": true}
	if _, err := BoundaryEvidenceEB1(bad); err == nil {
		t.Fatal("EB-1 accepted machinery carriage")
	}
	// EB-6 refuses trust carriage.
	bad2 := a
	bad2.Metadata = map[string]any{"trust state": "held"}
	if _, err := BoundaryEvidenceEB6(bad2); err == nil {
		t.Fatal("EB-6 accepted trust carriage")
	}
}

// --- AC-8-9-1/2 negative: absence is ET-2 explicit degradation ---------------

func TestRetrieveAbsentIsET2(t *testing.T) {
	path, _ := newFixture(t)
	_, err := path.Retrieve(testULID(90))
	if !store.IsET2(err) {
		t.Fatalf("retrieve absent = %v, want ET-2", err)
	}
}

func TestNewRefusesInvalidConstruction(t *testing.T) {
	if _, err := New(nil, registerRev); err == nil {
		t.Fatal("nil provider accepted")
	}
	provider, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	if _, err := New(provider, 0); err == nil {
		t.Fatal("zero revision accepted; revision must be sourced from the register")
	}
	if _, err := NewResolver(nil); err == nil {
		t.Fatal("nil seam accepted; resolution occurs exclusively through the seam")
	}
}
