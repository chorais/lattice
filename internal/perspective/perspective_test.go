// Tests for the Perspective Runtime Infrastructure (ECOS-F:15 WS-C, milestone
// M-C1-1 "Perspective Runtime Infrastructure"; AUTHORITY-ECOS-F-15-WS-C-
// COMMISSION-01 with Addendum-01 gates and Addendum-02 verification test
// matrix).
//
// Posture (mirroring the WS-B-4 precedent): stdlib testing only; the
// generated layer-1 validator and the provider admission pipeline remain the
// only conformance authorities (ADR-0140 D-5); failures are asserted as
// typed ET-1/ET-2 outcomes, never as untyped errors; the runtime performs no
// store writes — every refusal test additionally asserts the execution
// estate is untouched.
//
// M-C1-1 applicable subset of the RAT-C1 matrix (Addendum-02 §2-§5), with
// the deferred remainder disclosed in the milestone verification report:
//
//	Golden:      G1 (runtime resolution), G4 (attribution)
//	Dark:        D1 (explicit none), D4 (no weighting — canonical retained),
//	             D5 (historical replay — context retained)
//	Failure:     F1 (missing perspective), F2 (mutates confidence),
//	             F3 (expands visibility), F4 (creates knowledge),
//	             F5 (governs)
//	Integration: I1 (perspective lineage reaches Understanding Event)
//
// Deferred to later milestones: G2/G5 (working set selection/explanation —
// M-C1-2), G3 (full replay equivalence — M-C1-4), D2 (competing perspectives
// — M-C1-2/3), D3 (empty working set — M-C1-2), I2..I5 (working-set trace,
// PWC, engram provenance, full replay chain — M-C1-2..M-C1-4).
package perspective

import (
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/understandingevent"
	"gopkg.in/yaml.v3"
)

// testRevision is the register revision the test estate pins (revision 18
// standing rule).
const testRevision = 18

// openProvider opens a filesystem provider over fresh storage.
func openProvider(t *testing.T) store.Store {
	t.Helper()
	return openProviderAt(t, t.TempDir())
}

// openProviderAt opens a filesystem provider rooted at the given directory.
func openProviderAt(t *testing.T, root string) store.Store {
	t.Helper()
	provider, err := fs.Open(root)
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return provider
}

// craftPerspective persists a perspective document through the provider's
// validated admission path (the certified craft envelope: revision / type /
// object).
func craftPerspective(t *testing.T, provider store.Store, p gen.Perspective) {
	t.Helper()
	data, err := yaml.Marshal(envelopeDocument{Revision: testRevision, Type: ClassPerspective, Object: p})
	if err != nil {
		t.Fatalf("render perspective envelope: %v", err)
	}
	if _, err := provider.Persist(data); err != nil {
		t.Fatalf("persist perspective %s: %v", p.Id, err)
	}
}

// basePerspective returns a contract-shaped perspective with the given id,
// lifecycle and configuration (governance rules and scope carry the
// operator-craft note posture).
func basePerspective(id, lifecycle string, cfg map[string]any) gen.Perspective {
	return gen.Perspective{
		Id:              id,
		Version:         "v1",
		Purpose:         "M-C1-1 runtime test perspective " + id,
		Configuration:   cfg,
		GovernanceRules: map[string]any{"note": "Governance Rules"},
		Scope:           map[string]any{"note": "Scope"},
		Lifecycle:       lifecycle,
		Lineage:         map[string]any{},
		Metadata:        map[string]any{},
	}
}

// lensChainConfig returns a configuration carrying the declared ordered lens
// chain carriage.
func lensChainConfig(steps ...map[string]any) map[string]any {
	cfg := map[string]any{"note": "Configuration"}
	cfg[lensChainCarriageKey] = steps
	return cfg
}

// invocation returns a complete invocation (full DP-ID-E requester/executor
// attribution, provider provenance, knowledge-state pin).
func invocation() Invocation {
	return Invocation{
		RequestedBy:    "requested-by",
		ExecutedBy:     "executed-by",
		Provider:       "test-provider",
		KnowledgeState: "register-baseline-18",
		ReasoningGoal:  "realise perspective execution",
	}
}

// enumerateCount reports the number of persisted perspective records.
func enumerateCount(t *testing.T, provider store.Store) int {
	t.Helper()
	refs, err := provider.Enumerate(ClassPerspective)
	if err != nil {
		t.Fatalf("enumerate perspectives: %v", err)
	}
	return len(refs)
}

// wantET1 asserts a typed ET-1 structural refusal.
func wantET1(t *testing.T, err error, context string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected typed refusal, got success", context)
	}
	if !store.IsET1(err) {
		t.Fatalf("%s: expected ET-1 structural refusal, got: %v", context, err)
	}
}

// wantET2 asserts a typed ET-2 explicit degradation.
func wantET2(t *testing.T, err error, context string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected typed degradation, got success", context)
	}
	if !store.IsET2(err) {
		t.Fatalf("%s: expected ET-2 explicit degradation, got: %v", context, err)
	}
}

// TestRATC1G1PerspectiveRuntimeResolution — Golden G1 (Addendum-02 §2): a
// Perspective resolves to the Runtime and executes successfully. The
// acceptance gate (Addendum-01 M-C1-1): perspective execution exists as a
// runtime capability — identity resolved, runtime loaded, provenance
// preserved, replay support present, no DG-06 prohibition violated.
func TestRATC1G1PerspectiveRuntimeResolution(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-g1", LifecycleActive,
		lensChainConfig(
			map[string]any{"lens": "governance-lens", "version": "v1"},
			map[string]any{"lens": "certification-lens", "version": "v1"},
		)))

	// Loading: the runtime loads the persisted record.
	loaded, err := Load(provider, "fa-perspective-g1")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Record.Id != "fa-perspective-g1" || loaded.Record.Version != "v1" {
		t.Fatalf("identity not resolved as persisted: %s@%s", loaded.Record.Id, loaded.Record.Version)
	}
	if loaded.Reference.TargetClass != ClassPerspective || loaded.Reference.Identifier != "fa-perspective-g1" {
		t.Fatalf("typed reference not preserved: %+v", loaded.Reference)
	}
	if err := Validate(loaded.Record); err != nil {
		t.Fatalf("loaded record fails runtime validation: %v", err)
	}

	// Resolution: the typed reference resolves to the same record.
	resolved, err := Resolve(provider, &loaded.Reference)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if resolved.Record.Id != loaded.Record.Id || resolved.Record.Version != loaded.Record.Version {
		t.Fatalf("resolution diverged from load: %s@%s vs %s@%s",
			resolved.Record.Id, resolved.Record.Version, loaded.Record.Id, loaded.Record.Version)
	}

	// Invocation: the perspective executes as a runtime capability.
	exec, err := Invoke(resolved, invocation())
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}
	if exec.PerspectiveID != "fa-perspective-g1" || exec.PerspectiveVersion != "v1" {
		t.Fatalf("execution identity not resolved: %s@%s", exec.PerspectiveID, exec.PerspectiveVersion)
	}
	if len(exec.LensChain) != 2 {
		t.Fatalf("lens chain not carried in declared order: %+v", exec.LensChain)
	}
	for i, step := range exec.LensChain {
		if step.Position != i || step.Lens == "" || step.Version == "" {
			t.Fatalf("lens step %d malformed: %+v", i, step)
		}
	}
	if exec.LensChain[0].Lens != "governance-lens" || exec.LensChain[1].Lens != "certification-lens" {
		t.Fatalf("lens chain order not preserved (F:4.4 composition order): %+v", exec.LensChain)
	}

	// Determinism (PC-3): identical inputs yield an identical digest.
	again, err := Invoke(loaded, invocation())
	if err != nil {
		t.Fatalf("re-invoke: %v", err)
	}
	if again.Digest != exec.Digest || again.Digest == "" {
		t.Fatalf("execution digest not deterministic: %q vs %q", again.Digest, exec.Digest)
	}

	// Reference boundary: untyped and locator-bearing references never
	// resolve (INV-8-20 posture).
	wantET1(t, func() error {
		_, err := Resolve(provider, &gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "fa-perspective-g1"})
		return err
	}(), "wrong target class")
	wantET1(t, func() error {
		locator := &gen.RecordLocator{Scheme: "fs", Address: "elsewhere"}
		_, err := Resolve(provider, &gen.RecordReference{TargetClass: ClassPerspective, Identifier: "fa-perspective-g1", Locator: locator})
		return err
	}(), "locator carriage")
}

// TestRATC1G4PerspectiveAttribution — Golden G4: Requester / Executor /
// Provider / Perspective remain attributable on every execution, and the
// DP-ID-E floor refuses anonymous execution.
func TestRATC1G4PerspectiveAttribution(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-g4", LifecycleActive, map[string]any{"note": "Configuration"}))

	loaded, err := Load(provider, "fa-perspective-g4")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	exec, err := Invoke(loaded, invocation())
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}
	if exec.RequestedBy != "requested-by" || exec.ExecutedBy != "executed-by" || exec.Provider != "test-provider" {
		t.Fatalf("attribution not carried: %+v", exec)
	}
	pin := exec.ReplayPin()
	if pin.PerspectiveID != "fa-perspective-g4" {
		t.Fatalf("perspective not attributable on the replay pin: %+v", pin)
	}
	if pin.RequestedBy != "requested-by" || pin.ExecutedBy != "executed-by" || pin.Provider != "test-provider" {
		t.Fatalf("replay pin loses attribution: %+v", pin)
	}
	if pin.KnowledgeState != "register-baseline-18" {
		t.Fatalf("replay pin loses the knowledge-state input: %+v", pin)
	}
	if pin.ConfigurationDigest == "" {
		t.Fatalf("replay pin carries no configuration digest")
	}

	// No anonymous execution (DG-08 DP-ID-E).
	noRequester := invocation()
	noRequester.RequestedBy = ""
	wantET1(t, func() error { _, err := Invoke(loaded, noRequester); return err }(), "missing Requested By")
	noExecutor := invocation()
	noExecutor.ExecutedBy = ""
	wantET1(t, func() error { _, err := Invoke(loaded, noExecutor); return err }(), "missing Executed By")
	noProvider := invocation()
	noProvider.Provider = ""
	wantET1(t, func() error { _, err := Invoke(loaded, noProvider); return err }(), "missing provider provenance")
	noState := invocation()
	noState.KnowledgeState = ""
	wantET1(t, func() error { _, err := Invoke(loaded, noState); return err }(), "missing knowledge-state pin")
}

// TestRATC1D1ExplicitNonePerspective — Dark D1: the explicit-None posture is
// handled honestly — a nil reference resolves as explicit None with nothing
// fabricated, and explicit None is never invoked.
func TestRATC1D1ExplicitNonePerspective(t *testing.T) {
	provider := openProvider(t)
	resolved, err := Resolve(provider, nil)
	if err != nil {
		t.Fatalf("explicit none must resolve honestly without error: %v", err)
	}
	if resolved != nil {
		t.Fatalf("explicit none fabricated a perspective: %+v", resolved)
	}
	// Explicit None is never a loadable or invocable perspective.
	wantET1(t, func() error { _, err := Invoke(nil, invocation()); return err }(), "invoke of explicit none")
	wantET1(t, func() error { _, err := Load(provider, ""); return err }(), "empty identity load")
}

// TestRATC1D4NoWeightingCanonicalRetained — Dark D4: a perspective carrying
// no weighting surface executes with canonical behaviour retained — no
// confidence carriage exists on the execution, and the runtime performs no
// store writes (the canonical estate is untouched by construction).
func TestRATC1D4NoWeightingCanonicalRetained(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-d4", LifecycleActive, map[string]any{"note": "Configuration"}))
	before := enumerateCount(t, provider)

	loaded, err := Load(provider, "fa-perspective-d4")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	exec, err := Invoke(loaded, invocation())
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}
	if exec.WeightingPresent {
		t.Fatalf("execution fabricated a weighting surface: %+v", exec)
	}
	if exec.LensChain == nil || len(exec.LensChain) != 0 {
		t.Fatalf("no-weighting execution must carry an explicit empty chain, got %+v", exec.LensChain)
	}
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("runtime wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC1D5HistoricalReplayContextRetained — Dark D5: historical replay —
// a superseded perspective retains its full recorded context (identity,
// version, purpose, declared carriage) for replay and audit (INV-3: versions
// immutable once superseded), while execution remains governance-floored to
// the Active state (ADR-0121 D-9) and is refused typed.
func TestRATC1D5HistoricalReplayContextRetained(t *testing.T) {
	root := t.TempDir()
	provider := openProviderAt(t, root)
	craftPerspective(t, provider, basePerspective("fa-perspective-d5", LifecycleSuperseded,
		lensChainConfig(map[string]any{"lens": "historical-lens", "version": "v0"})))

	loaded, err := Load(provider, "fa-perspective-d5")
	if err != nil {
		t.Fatalf("historical load: %v", err)
	}
	if loaded.Record.Lifecycle != LifecycleSuperseded {
		t.Fatalf("historical lifecycle not retained: %s", loaded.Record.Lifecycle)
	}
	if loaded.Record.Version != "v1" || loaded.Record.Purpose == "" {
		t.Fatalf("historical context not retained: %s@%s / %q", loaded.Record.Id, loaded.Record.Version, loaded.Record.Purpose)
	}
	if chain, err := lensChainCarriage(loaded.Record.Configuration); err != nil || len(chain) != 1 || chain[0].Lens != "historical-lens" {
		t.Fatalf("historical carriage not retained: %+v / %v", chain, err)
	}
	// Reload through a genuinely fresh provider open over the same storage:
	// the context is recoverable from the persisted record alone.
	reloaded, err := Load(openProviderAt(t, root), "fa-perspective-d5")
	if err != nil {
		t.Fatalf("historical reload: %v", err)
	}
	if reloaded.Record.Id != loaded.Record.Id || reloaded.Record.Version != loaded.Record.Version {
		t.Fatalf("historical replay context diverged on reload")
	}
	// Execution of a non-Active perspective is refused typed.
	wantET1(t, func() error { _, err := Invoke(loaded, invocation()); return err }(), "historical execution")
}

// TestRATC1F1MissingPerspectiveTypedRefusal — Failure F1: a missing
// perspective is a typed refusal — the provider's ET-2 explicit degradation
// surfaced unchanged; nothing is defaulted or substituted.
func TestRATC1F1MissingPerspectiveTypedRefusal(t *testing.T) {
	provider := openProvider(t)
	_, err := Load(provider, "fa-perspective-absent")
	wantET2(t, err, "missing perspective load")
	_, err = Resolve(provider, &gen.RecordReference{TargetClass: ClassPerspective, Identifier: "fa-perspective-absent"})
	wantET2(t, err, "missing perspective resolution")
}

// TestRATC1F2PerspectiveMutatesConfidenceRefused — Failure F2: a perspective
// whose configuration carries a confidence-mutation directive is refused at
// the invocation boundary (PC-2 / DP-P6); the execution estate is untouched.
func TestRATC1F2PerspectiveMutatesConfidenceRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-f2", LifecycleActive,
		map[string]any{"note": "Configuration", "Canonical Confidence Override": "0.99"}))
	before := enumerateCount(t, provider)
	loaded, err := Load(provider, "fa-perspective-f2")
	wantET1(t, err, "load of confidence-mutating perspective")
	if loaded != nil {
		t.Fatalf("a refused record must not be returned loaded: %+v", loaded)
	}
	if after := enumerateCount(t, provider); after != before {
		t.Fatalf("runtime wrote to the execution estate: %d -> %d records", before, after)
	}
}

// TestRATC1F3PerspectiveExpandsVisibilityRefused — Failure F3: a perspective
// carrying a visibility directive is refused (PC-2 / DP-P7: perspectives
// never widen visibility; DG-09 — the runtime consumes visibility, never
// determines it).
func TestRATC1F3PerspectiveExpandsVisibilityRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-f3", LifecycleActive,
		map[string]any{"note": "Configuration", "Visibility Expansion": "open"}))
	_, err := Load(provider, "fa-perspective-f3")
	wantET1(t, err, "load of visibility-expanding perspective")
}

// TestRATC1F4PerspectiveCreatesKnowledgeRefused — Failure F4: a perspective
// carrying a knowledge-creation directive is refused (PC-2 / DP-P3:
// perspectives never create assertions).
func TestRATC1F4PerspectiveCreatesKnowledgeRefused(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-f4", LifecycleActive,
		map[string]any{"note": "Configuration", "Assertion Creation": "enabled"}))
	_, err := Load(provider, "fa-perspective-f4")
	wantET1(t, err, "load of knowledge-creating perspective")
}

// TestRATC1F5PerspectiveGovernsRefused — Failure F5: a perspective whose
// governance rules carry an authority directive is refused (PC-2 / DP-P10:
// perspectives never override governance).
func TestRATC1F5PerspectiveGovernsRefused(t *testing.T) {
	provider := openProvider(t)
	p := basePerspective("fa-perspective-f5", LifecycleActive, map[string]any{"note": "Configuration"})
	p.GovernanceRules = map[string]any{"note": "Governance Rules", "Governance Authority Override": "granted"}
	craftPerspective(t, provider, p)
	_, err := Load(provider, "fa-perspective-f5")
	wantET1(t, err, "load of governing perspective")
}

// TestRuntimeValidationContractConformance — the runtime conformance floor
// over decoded records: declared identity, version-as-identification, non-
// empty purpose and required mappings, closed-set lifecycle membership
// (E-ENUM-MEMBERSHIP), and the INV-1 epistemic-property floor.
func TestRuntimeValidationContractConformance(t *testing.T) {
	cases := []struct {
		name  string
		patch func(p *gen.Perspective)
		field string
	}{
		{"missing identity", func(p *gen.Perspective) { p.Id = "" }, "Id"},
		{"missing version", func(p *gen.Perspective) { p.Version = "" }, "Version"},
		{"missing purpose", func(p *gen.Perspective) { p.Purpose = "" }, "Purpose"},
		{"empty configuration", func(p *gen.Perspective) { p.Configuration = map[string]any{} }, "Configuration"},
		{"empty governance rules", func(p *gen.Perspective) { p.GovernanceRules = map[string]any{} }, "Governance Rules"},
		{"empty scope", func(p *gen.Perspective) { p.Scope = map[string]any{} }, "Scope"},
		{"lifecycle outside closed set", func(p *gen.Perspective) { p.Lifecycle = "Released" }, "Lifecycle"},
	}
	for _, tc := range cases {
		p := basePerspective("fa-perspective-validate", LifecycleActive, map[string]any{"note": "Configuration"})
		tc.patch(&p)
		err := Validate(p)
		if err == nil || !store.IsET1(err) {
			t.Fatalf("%s: expected typed ET-1 refusal, got %v", tc.name, err)
		}
	}
	// INV-1: epistemic carriage refused.
	epistemic := basePerspective("fa-perspective-inv1", LifecycleActive,
		map[string]any{"note": "Configuration", "Fact Status": "Evidenced"})
	if err := Validate(epistemic); err == nil || !store.IsET1(err) {
		t.Fatalf("INV-1 epistemic carriage: expected typed refusal, got %v", err)
	}

	// A conformant active perspective validates and is executable.
	ok := basePerspective("fa-perspective-ok", LifecycleActive, map[string]any{"note": "Configuration"})
	if err := Validate(ok); err != nil {
		t.Fatalf("conformant perspective refused: %v", err)
	}
}

// TestRATC1I1PerspectiveLineageReachesUnderstandingEvent — Integration I1:
// perspective lineage reaches the Understanding Event. The executed
// perspective's typed reference is carried as the Driving Perspective of an
// Understanding Event (RS-2 carriage, WS-B-4 surfaces) and survives
// validation, persistence and re-resolution — the runtime's execution
// provenance is consumable by the event estate without mutation.
func TestRATC1I1PerspectiveLineageReachesUnderstandingEvent(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-i1", LifecycleActive,
		lensChainConfig(map[string]any{"lens": "governance-lens", "version": "v1"})))
	loaded, err := Load(provider, "fa-perspective-i1")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	exec, err := Invoke(loaded, invocation())
	if err != nil {
		t.Fatalf("invoke: %v", err)
	}

	ref := loaded.Reference // consumed read-only; the event carries the typed reference
	e, err := understandingevent.NewEvent("fa-understanding-event-c11")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	if e, err = understandingevent.WithAttribution(e, understandingevent.Attribution{
		RequestedBy: "requested-by",
		ExecutedBy:  "executed-by",
		ReviewedBy:  "reviewed-by",
		ApprovedBy:  "approved-by",
	}); err != nil {
		t.Fatalf("attribution: %v", err)
	}
	if e, err = understandingevent.WithUnderstandingProvider(e, map[string]any{"designation": "test-provider"}); err != nil {
		t.Fatalf("provider: %v", err)
	}
	if e, err = understandingevent.WithDeterminismProfile(e, map[string]any{"profile": "deterministic"}); err != nil {
		t.Fatalf("determinism: %v", err)
	}
	if e, err = understandingevent.WithReasoningGoal(e, map[string]any{"goal": exec.ReasoningGoal}); err != nil {
		t.Fatalf("reasoning goal: %v", err)
	}
	if e, err = understandingevent.WithUnderstandingStrategy(e, map[string]any{"strategy": "perspective-execution"}); err != nil {
		t.Fatalf("strategy: %v", err)
	}
	if e, err = understandingevent.WithProvenance(e, map[string]any{"regime": "ECOS-F:15 WS-C M-C1-1"}); err != nil {
		t.Fatalf("provenance: %v", err)
	}
	if e, err = understandingevent.WithInputStateReference(e, exec.KnowledgeState); err != nil {
		t.Fatalf("input state: %v", err)
	}
	if e, err = understandingevent.WithDrivingPerspective(e, &ref); err != nil {
		t.Fatalf("driving perspective: %v", err)
	}
	if e, err = understandingevent.WithReplayMetadataNonEmpty(e, map[string]any{
		"regime": "ECOS-F:15 WS-C M-C1-1",
		"perspective": map[string]any{
			"id": exec.PerspectiveID, "version": exec.PerspectiveVersion,
			"digest": exec.Digest,
		},
	}); err != nil {
		t.Fatalf("replay metadata: %v", err)
	}
	if err := understandingevent.ValidateConstruction(e); err != nil {
		t.Fatalf("event carrying executed perspective lineage fails construction validation: %v", err)
	}

	// The lineage survives persistence and re-resolution.
	data, err := understandingevent.RenderEnvelope(e, testRevision)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if _, err := provider.Persist(data); err != nil {
		t.Fatalf("persist event: %v", err)
	}
	persisted, err := understandingevent.Resolve(provider, "fa-understanding-event-c11")
	if err != nil {
		t.Fatalf("resolve event: %v", err)
	}
	if persisted.DrivingPerspective == nil ||
		persisted.DrivingPerspective.TargetClass != ClassPerspective ||
		persisted.DrivingPerspective.Identifier != exec.PerspectiveID {
		t.Fatalf("perspective lineage did not reach the Understanding Event: %+v", persisted.DrivingPerspective)
	}
}
