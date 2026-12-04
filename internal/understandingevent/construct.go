package understandingevent

import (
	gen "github.com/chorais/lattice/internal/contract/gen"

	"github.com/chorais/lattice/internal/store"
)

// Attribution carries the DP-ID-E attribution roles (DG-08 DP-ID-E; CAND-0126
// regime): Requested By, Executed By, Reviewed By, Approved By — mandatory on
// every interpretation-capable surface; no anonymous execution. Provider
// Identity and Determinism Profile complete the DP-ID-E set and are carried
// on their own contract fields (Understanding Provider, Determinism Profile).
type Attribution struct {
	RequestedBy string
	ExecutedBy  string
	ReviewedBy  string
	ApprovedBy  string
}

// Record renders the attribution set into the Attribution field mapping,
// under the role names the contract fixes (ADR-0123 D-6).
func (a Attribution) Record() map[string]any {
	return map[string]any{
		"Requested By": a.RequestedBy,
		"Executed By":  a.ExecutedBy,
		"Reviewed By":  a.ReviewedBy,
		"Approved By":  a.ApprovedBy,
	}
}

// Validate reports the first incomplete DP-ID-E role, fail closed and typed.
func (a Attribution) Validate() error {
	roles := []struct{ name, value string }{
		{"Requested By", a.RequestedBy},
		{"Executed By", a.ExecutedBy},
		{"Reviewed By", a.ReviewedBy},
		{"Approved By", a.ApprovedBy},
	}
	for _, role := range roles {
		if !trimNonEmpty(role.value) {
			return store.ET1("attribution", "", role.name, "DP-ID-E attribution role is mandatory; no anonymous execution")
		}
	}
	return nil
}

// LensEntry is one applied-lens provenance record of the Lens Chain field
// (DG-07 DP-L3/DP-L10): the lens identity, its version, its declared position
// and the declared composition mode where applicable. The declared flow type
// is carried per stage (DG-07 D5.2 — Hybrid composes within one Event,
// recorded per stage); the vocabulary is the closed six-type set (DP-L5).
type LensEntry struct {
	Lens            string
	Version         string
	Position        int
	CompositionMode string
	FlowType        string
}

// Record renders the lens entry into a Lens Chain mapping. Composition mode
// and flow type are carried only where declared — carriage is additive, and
// nothing is inferred at construction.
func (e LensEntry) Record() map[string]any {
	m := map[string]any{
		"lens":     e.Lens,
		"version":  e.Version,
		"position": e.Position,
	}
	if e.CompositionMode != "" {
		m["composition-mode"] = e.CompositionMode
	}
	if e.FlowType != "" {
		m["flow-type"] = e.FlowType
	}
	return m
}

// validate reports the first structural defect of the lens entry.
func (e LensEntry) validate() error {
	if !trimNonEmpty(e.Lens) {
		return store.ET1("lens-chain", "", "Lens Chain", "applied lens identity must be non-empty (DG-07 DP-L3)")
	}
	if !trimNonEmpty(e.Version) {
		return store.ET1("lens-chain", "", "Lens Chain", "applied lens version must be non-empty (DG-07 DP-L10 provenance)")
	}
	if e.Position < 0 {
		return store.ET1("lens-chain", "", "Lens Chain", "declared lens position must not be negative (DG-07 DP-L3)")
	}
	if e.FlowType != "" && !IsFlowType(e.FlowType) {
		return store.ET1("lens-chain", "", "Lens Chain", "declared flow type must be a member of the closed six-type set (DG-07 DP-L5): "+e.FlowType)
	}
	return nil
}

// NewEvent declares a new Understanding Event candidate in the Created
// lifecycle state with every contract field present at admission (full
// responsibility grade at admission, ADR-0116 D-3). Identity is by
// declaration (DG-08 DP-ID-A): the caller supplies the record identity; this
// package never mints one (identity issuance remains out of scope,
// IA-01 §15). The retired placeholder identity is refused (DP-UE-E/DP-UE-F).
//
// The candidate is contract-shaped only: certified-pipeline admission is a
// later milestone (M-B4-2), as are the carriage behaviours (M-B4-3), replay
// (M-B4-5) and runtime cutover (M-B4-6). The completion boundary (M-B4-4)
// is live: Complete is the only path to the Completed state, and completed
// records are immutable at this surface (completion.go).
func NewEvent(id string) (gen.UnderstandingEvent, error) {
	if !trimNonEmpty(id) {
		return gen.UnderstandingEvent{}, store.ET1("new-event", "", "Id", "event identity is declared by the caller and must be non-empty (DG-08 DP-ID-A)")
	}
	if id == PlaceholderIdentity {
		return gen.UnderstandingEvent{}, store.ET1("new-event", "", "Id", "the placeholder identity "+PlaceholderIdentity+" is retired (DP-UE-E/DP-UE-F); every event carries a materialised identity")
	}
	return gen.UnderstandingEvent{
		Id:                      id,
		Lifecycle:               LifecycleCreated,
		PerspectiveContributors: []gen.RecordReference{},
		LensChain:               []map[string]any{},
		InputKnowledge:          []gen.RecordReference{},
		ExternalContext:         []gen.RecordReference{},
		SignalCarriage:          []map[string]any{},
		CandidateOutputs:        []gen.RecordReference{},
		ConflictRecord:          map[string]any{},
		ReplayMetadata:          map[string]any{},
		Metadata:                map[string]any{},
	}, nil
}

// WithAttribution carries the DP-ID-E attribution set. Post-completion
// mutation is refused (M-B4-4 completion boundary).
func WithAttribution(e gen.UnderstandingEvent, a Attribution) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "attribution", "Attribution"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	e.Attribution = a.Record()
	return e, nil
}

// WithDrivingPerspective records the driving Perspective reference (ADR-0123
// D-6: owning Perspective or None). The carriage is the generated nullable
// typed reference (WS-B-4 prerequisite disposition Option B): nil is the
// explicit-None posture; a non-nil reference must carry the typed target
// class FA-PERSPECTIVE. The contract value_rule records the Perspective's
// version where present — carried in the reference's additive layers, never
// as a substitute identity.
func WithDrivingPerspective(e gen.UnderstandingEvent, ref *gen.RecordReference) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "perspective", "Driving Perspective"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if ref != nil && ref.TargetClass != "FA-PERSPECTIVE" {
		return gen.UnderstandingEvent{}, store.ET1("perspective", "", "Driving Perspective", "driving perspective reference target class must be FA-PERSPECTIVE (ADR-0123 D-6): "+ref.TargetClass)
	}
	e.DrivingPerspective = ref
	return e, nil
}

// WithOutputEngram records the output Engram reference (nil = not yet
// materialised). A non-nil reference must carry the typed target class
// FA-ENGRAM; the field is written when the Engram Candidate exists (RS-14
// posture, DP-UE-F).
func WithOutputEngram(e gen.UnderstandingEvent, ref *gen.RecordReference) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "engram", "Output Engram"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if ref != nil && ref.TargetClass != "FA-ENGRAM" {
		return gen.UnderstandingEvent{}, store.ET1("engram", "", "Output Engram", "output engram reference target class must be FA-ENGRAM (DP-UE-F): "+ref.TargetClass)
	}
	e.OutputEngram = ref
	return e, nil
}

// WithPerspectiveContributors carries the Perspective Contributors
// provenance set (provenance only — never co-ownership, DG-06 DP-P9).
func WithPerspectiveContributors(e gen.UnderstandingEvent, refs []gen.RecordReference) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "contributors", "Perspective Contributors"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if refs == nil {
		refs = []gen.RecordReference{}
	}
	e.PerspectiveContributors = refs
	return e, nil
}

// WithLensChain carries the applied-lens chain in declared execution order
// (DG-07 DP-L3: chain order is part of the deterministic definition of an
// Understanding Event; an unordered chain is invalid and fails closed).
func WithLensChain(e gen.UnderstandingEvent, entries []LensEntry) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "lens-chain", "Lens Chain"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if entries == nil {
		entries = []LensEntry{}
	}
	records := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		if err := entry.validate(); err != nil {
			return gen.UnderstandingEvent{}, err
		}
		records = append(records, entry.Record())
	}
	e.LensChain = records
	return e, nil
}

// WithReasoningGoal carries the Reasoning Goal (non-empty mapping; Provisional
// elevated — ADR-0123 D-6, F6-OQ1 Open).
func WithReasoningGoal(e gen.UnderstandingEvent, goal map[string]any) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "reasoning-goal", "Reasoning Goal"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if len(goal) == 0 {
		return gen.UnderstandingEvent{}, store.ET1("reasoning-goal", "", "Reasoning Goal", "reasoning goal must be a non-empty mapping (ADR-0123 D-6)")
	}
	e.ReasoningGoal = goal
	return e, nil
}

// WithUnderstandingStrategy carries the Understanding Strategy (non-empty
// mapping; Provisional elevated — ADR-0123 D-6, F6-OQ2 Open).
func WithUnderstandingStrategy(e gen.UnderstandingEvent, strategy map[string]any) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "strategy", "Understanding Strategy"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if len(strategy) == 0 {
		return gen.UnderstandingEvent{}, store.ET1("strategy", "", "Understanding Strategy", "understanding strategy must be a non-empty mapping (ADR-0123 D-6)")
	}
	e.UnderstandingStrategy = strategy
	return e, nil
}

// WithUnderstandingProvider carries the provider identity block (non-empty
// mapping; execution capability, not a Registry Artefact — ADR-0123 D-6).
func WithUnderstandingProvider(e gen.UnderstandingEvent, provider map[string]any) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "provider", "Understanding Provider"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if len(provider) == 0 {
		return gen.UnderstandingEvent{}, store.ET1("provider", "", "Understanding Provider", "provider identity must be a non-empty mapping (DP-ID-E; ADR-0123 D-6)")
	}
	e.UnderstandingProvider = provider
	return e, nil
}

// WithInputKnowledge carries the consumed Knowledge references (Assertions,
// Relationships and Engrams, by reference — ADR-0122 discipline; recursive
// understanding is valid, ADR-0123 D-2).
func WithInputKnowledge(e gen.UnderstandingEvent, refs []gen.RecordReference) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "input-knowledge", "Input Knowledge"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if refs == nil {
		refs = []gen.RecordReference{}
	}
	e.InputKnowledge = refs
	return e, nil
}

// WithExternalContext carries contextual source references (untyped:
// provenance-grade locators, never Knowledge — ADR-0116 D-5 note discipline;
// ADR-0123 D-2).
func WithExternalContext(e gen.UnderstandingEvent, refs []gen.RecordReference) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "external-context", "External Context"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if refs == nil {
		refs = []gen.RecordReference{}
	}
	e.ExternalContext = refs
	return e, nil
}

// WithSignalCarriage carries the execution signals (SIG-12 structural-gap
// routing via DP-UE-C=A; content governance is SIG-11 — IA-05 + ACA-09 D-2).
// The mappings pass through uninterpreted: this milestone carries the
// contract carriage only, and invents no signal record shape (M-B4-3 owns
// carriage behaviour).
func WithSignalCarriage(e gen.UnderstandingEvent, signals []map[string]any) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "signal-carriage", "Signal Carriage"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if signals == nil {
		signals = []map[string]any{}
	}
	e.SignalCarriage = signals
	return e, nil
}

// WithInputStateReference carries the knowledge-state reference against which
// execution occurred (exactly-one; non-empty).
func WithInputStateReference(e gen.UnderstandingEvent, ref string) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "input-state", "Input State Reference"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if !trimNonEmpty(ref) {
		return gen.UnderstandingEvent{}, store.ET1("input-state", "", "Input State Reference", "knowledge-state reference must be non-empty")
	}
	e.InputStateReference = ref
	return e, nil
}

// WithConflictRecord carries the conflict record (mapping; may be empty —
// ADR-0121 D-6 conflict classes; consumed by CAND-0137).
func WithConflictRecord(e gen.UnderstandingEvent, record map[string]any) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "conflict-record", "Conflict Record"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if record == nil {
		record = map[string]any{}
	}
	e.ConflictRecord = record
	return e, nil
}

// WithCandidateOutputs carries the candidate output references (candidate
// discipline: Understanding may propose; owning systems decide — ADR-0123
// D-2; INV-3).
func WithCandidateOutputs(e gen.UnderstandingEvent, refs []gen.RecordReference) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "candidate-outputs", "Candidate Outputs"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if refs == nil {
		refs = []gen.RecordReference{}
	}
	e.CandidateOutputs = refs
	return e, nil
}

// WithUnderstandingConfidence carries the Understanding Confidence (DG-03
// DP-UE-D=C: the Event copy is authoritative; the Engram Candidate copy is
// consumptive, copied at construction time). The carriage is the generated
// nullable scalar (WS-B-4 prerequisite disposition, ACM-1..6): a non-empty
// bounded scalar is Present — including "0.0", which is an extremely low
// carried judgement, never absence (ACM-4); Absent is expressed by leaving
// the field nil, and is the disclosed posture for Events that aborted or
// failed before a result was materialised (RS-9 Confidence Failure posture,
// ACM-6). Empty input is refused: absence is never silently coerced from a
// value, and a value is never silently fabricated from absence (ACM-3).
func WithUnderstandingConfidence(e gen.UnderstandingEvent, value string) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "confidence", "Understanding Confidence"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if !trimNonEmpty(value) {
		return gen.UnderstandingEvent{}, store.ET1("confidence", "", "Understanding Confidence", "understanding confidence must be a non-empty bounded scalar when carried; absence is expressed by not carrying a value, never by an empty scalar (DP-UE-D=C, ACM-2/ACM-3)")
	}
	v := value
	e.UnderstandingConfidence = &v
	return e, nil
}

// WithDeterminismProfile carries the determinism profile (non-empty mapping —
// ADR-0123 D-7).
func WithDeterminismProfile(e gen.UnderstandingEvent, profile map[string]any) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "determinism", "Determinism Profile"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if len(profile) == 0 {
		return gen.UnderstandingEvent{}, store.ET1("determinism", "", "Determinism Profile", "determinism profile must be a non-empty mapping (ADR-0123 D-7)")
	}
	e.DeterminismProfile = profile
	return e, nil
}

// WithProvenance carries the provenance block (non-empty mapping; illustrative
// classes per ADR-0123 D-6 — never a closed set, never a contract enum).
func WithProvenance(e gen.UnderstandingEvent, provenance map[string]any) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "provenance", "Provenance"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if len(provenance) == 0 {
		return gen.UnderstandingEvent{}, store.ET1("provenance", "", "Provenance", "provenance must be a non-empty mapping (ADR-0123 D-6)")
	}
	e.Provenance = provenance
	return e, nil
}

// WithReplayMetadata carries the replay metadata (mapping; may be empty —
// replay is an Event with provenance class Replay, not an edit; ADR-0123
// D-7/D-8). Contract-fidelity constraint (F-MB42-A, resolved by
// AUTHORITY-ECOS-F-15-WS-B-4-CORRECTION-PLAN-01 as a Contract Fidelity
// Correction): the generated layer-1 validator requires every exactly-one
// StructuredRecord to be non-empty — the CP-2 ratified posture (ExactlyOne
// → null rejected) — so the empty Replay Metadata carriage is rejected at
// document level. No validator or register change was made; the finding is
// resolved by ratifying the cardinality behaviour. Callers requiring a
// layer-1-valid document use WithReplayMetadataNonEmpty.
func WithReplayMetadata(e gen.UnderstandingEvent, metadata map[string]any) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "replay-metadata", "Replay Metadata"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	e.ReplayMetadata = metadata
	return e, nil
}

// WithReplayMetadataNonEmpty carries a non-empty Replay Metadata and refuses
// the empty mapping with a typed ET-1 outcome. It is the carriage posture
// for events materialised into the certified persistence surface: the
// exactly-one StructuredRecord non-empty requirement is the CP-2 ratified
// behaviour (AUTHORITY-ECOS-F-15-WS-B-4-CORRECTION-PLAN-01), not a standing
// finding.
func WithReplayMetadataNonEmpty(e gen.UnderstandingEvent, metadata map[string]any) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "replay-metadata", "Replay Metadata"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if len(metadata) == 0 {
		return gen.UnderstandingEvent{}, store.ET1("replay-metadata", "", "Replay Metadata", "replay metadata must be non-empty for a layer-1-valid document (CP-2 ratified posture: exactly-one StructuredRecord carriage is never null or empty; AUTHORITY-ECOS-F-15-WS-B-4-CORRECTION-PLAN-01)")
	}
	e.ReplayMetadata = metadata
	return e, nil
}

// WithLifecycle moves the lifecycle state within the closed set (ADR-0123
// D-8), subject to the RS-12 completion boundary (M-B4-4): a Completed event
// never moves (immutable as history, INV-5), and the Completed state is
// reachable only through Complete — a bare lifecycle carriage to Completed
// would bypass the boundary and is refused.
func WithLifecycle(e gen.UnderstandingEvent, state string) (gen.UnderstandingEvent, error) {
	if !IsLifecycleState(state) {
		return gen.UnderstandingEvent{}, store.ET1("lifecycle", "", "Lifecycle", "lifecycle must be a member of the closed set (ADR-0123 D-8): "+state)
	}
	if e.Lifecycle == LifecycleCompleted {
		return gen.UnderstandingEvent{}, store.ET1("lifecycle", "", "Lifecycle", "the event is Completed and the record is immutable as history (RS-12 boundary; ADR-0123 D-8 INV-5): "+state)
	}
	if state == LifecycleCompleted {
		return gen.UnderstandingEvent{}, store.ET1("lifecycle", "", "Lifecycle", "completion is the RS-12 boundary and is reachable only through Complete (M-B4-4)")
	}
	e.Lifecycle = state
	return e, nil
}

// WithMetadata carries operational and carrying metadata (mapping; may be
// empty; never semantic — ADR-0140 D-2 Metadata rule).
func WithMetadata(e gen.UnderstandingEvent, metadata map[string]any) (gen.UnderstandingEvent, error) {
	if err := guardMutable(e, "metadata", "Metadata"); err != nil {
		return gen.UnderstandingEvent{}, err
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	e.Metadata = metadata
	return e, nil
}

// ValidateConstruction applies the construction-level contract floor that
// precedes certified-pipeline admission (M-B4-2):
//
//   - identity declared, non-empty and not the retired placeholder
//     (DP-ID-A; DP-UE-E/DP-UE-F);
//   - lifecycle within the closed set (ADR-0123 D-8);
//   - DP-ID-E attribution complete (no anonymous execution);
//   - provider identity, determinism profile, reasoning goal, strategy and
//     provenance carried as non-empty mappings (ADR-0123 D-6/D-7);
//   - input state reference carried (exactly-one);
//   - understanding confidence, where carried, a non-empty bounded scalar
//     (DP-UE-D=C); nil is the Absent posture (ACM-1..6) — an event that
//     aborted or failed before a result was materialised carries absence,
//     never a fabricated or defaulted value;
//   - lens chain entries structurally declared (DG-07 DP-L3/DP-L10).
//
// Construction validation never substitutes for the generated layer-1
// validator; document-level conformance is asserted through the generated
// validator and the generated fixtures (see the package doc for the
// disclosed singular-reference derivation constraint).
func ValidateConstruction(e gen.UnderstandingEvent) error {
	if !trimNonEmpty(e.Id) {
		return store.ET1("validate-construction", "", "Id", "event identity is declared by the caller and must be non-empty (DG-08 DP-ID-A)")
	}
	if e.Id == PlaceholderIdentity {
		return store.ET1("validate-construction", "", "Id", "the placeholder identity "+PlaceholderIdentity+" is retired (DP-UE-E/DP-UE-F)")
	}
	if !IsLifecycleState(e.Lifecycle) {
		return store.ET1("validate-construction", "", "Lifecycle", "lifecycle must be a member of the closed set (ADR-0123 D-8): "+e.Lifecycle)
	}
	if len(e.Attribution) == 0 {
		return store.ET1("validate-construction", "", "Attribution", "DP-ID-E attribution is mandatory; no anonymous execution")
	}
	if err := attributionRoles(e.Attribution).Validate(); err != nil {
		return err
	}
	if len(e.UnderstandingProvider) == 0 {
		return store.ET1("validate-construction", "", "Understanding Provider", "provider identity must be a non-empty mapping (DP-ID-E)")
	}
	if len(e.DeterminismProfile) == 0 {
		return store.ET1("validate-construction", "", "Determinism Profile", "determinism profile must be a non-empty mapping (ADR-0123 D-7)")
	}
	if len(e.ReasoningGoal) == 0 {
		return store.ET1("validate-construction", "", "Reasoning Goal", "reasoning goal must be a non-empty mapping (ADR-0123 D-6)")
	}
	if len(e.UnderstandingStrategy) == 0 {
		return store.ET1("validate-construction", "", "Understanding Strategy", "understanding strategy must be a non-empty mapping (ADR-0123 D-6)")
	}
	if len(e.Provenance) == 0 {
		return store.ET1("validate-construction", "", "Provenance", "provenance must be a non-empty mapping (ADR-0123 D-6)")
	}
	if !trimNonEmpty(e.InputStateReference) {
		return store.ET1("validate-construction", "", "Input State Reference", "knowledge-state reference must be non-empty")
	}
	if e.UnderstandingConfidence != nil && !trimNonEmpty(*e.UnderstandingConfidence) {
		return store.ET1("validate-construction", "", "Understanding Confidence", "understanding confidence must be a non-empty bounded scalar when carried; absence is expressed by not carrying a value, never by an empty scalar (DP-UE-D=C, ACM-2/ACM-3)")
	}
	if e.DrivingPerspective != nil && e.DrivingPerspective.TargetClass != "FA-PERSPECTIVE" {
		return store.ET1("validate-construction", "", "Driving Perspective", "driving perspective reference target class must be FA-PERSPECTIVE (ADR-0123 D-6): "+e.DrivingPerspective.TargetClass)
	}
	if e.OutputEngram != nil && e.OutputEngram.TargetClass != "FA-ENGRAM" {
		return store.ET1("validate-construction", "", "Output Engram", "output engram reference target class must be FA-ENGRAM (DP-UE-F): "+e.OutputEngram.TargetClass)
	}
	for i, record := range e.LensChain {
		entry := lensEntryOf(record)
		if err := entry.validate(); err != nil {
			return store.ET1("validate-construction", "", "Lens Chain", "lens chain entry "+itoa(i)+": "+err.Error())
		}
	}
	return nil
}

// attributionRoles re-reads the DP-ID-E roles from a rendered attribution
// mapping so construction validation checks what will actually be carried.
func attributionRoles(m map[string]any) Attribution {
	get := func(key string) string {
		if v, ok := m[key].(string); ok {
			return v
		}
		return ""
	}
	return Attribution{
		RequestedBy: get("Requested By"),
		ExecutedBy:  get("Executed By"),
		ReviewedBy:  get("Reviewed By"),
		ApprovedBy:  get("Approved By"),
	}
}

// lensEntryOf re-reads a rendered lens-chain record so construction
// validation checks what will actually be carried.
func lensEntryOf(m map[string]any) LensEntry {
	get := func(key string) string {
		if v, ok := m[key].(string); ok {
			return v
		}
		return ""
	}
	position := 0
	if v, ok := m["position"].(int); ok {
		position = v
	}
	return LensEntry{
		Lens:            get("lens"),
		Version:         get("version"),
		Position:        position,
		CompositionMode: get("composition-mode"),
		FlowType:        get("flow-type"),
	}
}

// itoa is a minimal non-negative integer formatter for typed failure detail
// text (the package avoids strconv imports for one call site).
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digits := []byte{}
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
