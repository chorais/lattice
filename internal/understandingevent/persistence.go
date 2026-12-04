// Persistence surface for the FA-UNDERSTANDING-EVENT contract realisation
// (ECOS-F:15 WS-B-4, milestone M-B4-2 "Persistence Complete", deliverable
// WS-B4-IMP-D2; AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-ADDENDUM-02).
//
// The surface is provider-agnostic: it operates over the store.Store
// provider contract (IA-01 §14) so the filesystem, SQLite and PostgreSQL
// providers produce equivalent event behaviour by construction — the
// provider's validated admission pipeline (internal/store/admission) is the
// single persistence gate, and the generated layer-1 validator remains the
// only document conformance authority (ADR-0140 D-5).
//
// Discipline (binding throughout):
//
//	Explicit Absence Model (ACM-1..6, Addendum-02 §3): Understanding
//	  Confidence persists as Present or Absent without coercion; 0.0 and
//	  Absent are distinct states; no replay path may invent, coerce or
//	  default confidence during reconstruction (ACM-5).
//	Placeholder retirement (DP-UE-E/DP-UE-F): the identity
//	  fa-understanding-event-000 is prohibited on every operation; refusal
//	  is a typed ET-1 runtime assertion, and nothing is persisted.
//	Replay readiness (Addendum-02 §2): the persisted Event is the replay
//	  anchor — replay inputs are recoverable from the Event record alone,
//	  with no external reconstruction.
//	DG-10 stage ownership: this surface serves the WS-B-4-owned runtime
//	  stages RS-2 (Understanding Event Creation) and the record carriage of
//	  RS-12 (Understanding Event Completion). Completion-boundary
//	  enforcement (mutability before / immutability after, M-B4-4) lives at
//	  the construction surface (Complete / guardMutable); the persistence
//	  side backstops it: the store is insert-only per identity, so a
//	  persisted record can never be re-written.
//
// Milestone scope (M-B4-2 only): persist, resolve, query, enumerate and
// reload. No replay execution, no signal or confidence behaviour beyond
// carriage (M-B4-3).
package understandingevent

import (
	"reflect"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Persist renders the canonical contract envelope for the event and persists
// it through the provider's validated admission path. The sequence is
// fail-closed at every stage:
//
//	provider nil, or construction floor failure → ET-1, nothing persisted;
//	placeholder identity → ET-1 typed refusal (DP-UE-E/DP-UE-F runtime
//	  assertion), nothing persisted;
//	render failure → ET-1, nothing persisted;
//	layer-1 non-conformance or duplicate identity → ET-1 from the provider's
//	  admission pipeline, nothing persisted (IA-01 §9.3).
//
// On success the returned RecordRef carries the contract class and the
// event's declared identity (IR-1).
func Persist(provider store.Store, e gen.UnderstandingEvent, revision int) (store.RecordRef, error) {
	if provider == nil {
		return store.RecordRef{}, store.ET1("persist", "", "", "persist requires a store provider")
	}
	if err := ValidateConstruction(e); err != nil {
		return store.RecordRef{}, err
	}
	data, err := RenderEnvelope(e, revision)
	if err != nil {
		return store.RecordRef{}, err
	}
	return provider.Persist(data)
}

// Resolve retrieves and decodes the persisted event. Absence is the
// provider's ET-2 explicit degradation, surfaced unchanged; a placeholder
// identity is refused before any lookup (typed ET-1); a stored document that
// no longer validates is ET-1 from the provider's retrieval revalidation;
// a document that validates but decodes against the wrong envelope type is
// ET-1 (DecodeEnvelope).
func Resolve(provider store.Store, id string) (gen.UnderstandingEvent, error) {
	if provider == nil {
		return gen.UnderstandingEvent{}, store.ET1("resolve", "", "", "resolve requires a store provider")
	}
	ref, err := eventRef(id)
	if err != nil {
		return gen.UnderstandingEvent{}, err
	}
	data, err := provider.Retrieve(ref)
	if err != nil {
		return gen.UnderstandingEvent{}, err
	}
	return DecodeEnvelope(data)
}

// Query reports presence of a persisted event without conformance cost
// (presence is a resolution concern, not a conformance concern). A
// placeholder identity is refused before any lookup.
func Query(provider store.Store, id string) (bool, error) {
	if provider == nil {
		return false, store.ET1("query", "", "", "query requires a store provider")
	}
	ref, err := eventRef(id)
	if err != nil {
		return false, err
	}
	return provider.Exists(ref)
}

// Enumerate lists the persisted event references in the provider's canonical
// enumeration order. A class with no persisted events yields an empty set.
func Enumerate(provider store.Store) ([]store.RecordRef, error) {
	if provider == nil {
		return nil, store.ET1("enumerate", "", "", "enumerate requires a store provider")
	}
	return provider.Enumerate(ClassUnderstandingEvent)
}

// eventRef guards the identity-to-reference mapping shared by the read
// operations: the placeholder identity is retired on every operation
// (DP-UE-E/DP-UE-F), and an empty identity is a declaration failure
// (DG-08 DP-ID-A).
func eventRef(id string) (store.RecordRef, error) {
	if !trimNonEmpty(id) {
		return store.RecordRef{}, store.ET1("ref", "", "Id", "event identity is declared by the caller and must be non-empty (DG-08 DP-ID-A)")
	}
	if id == PlaceholderIdentity {
		return store.RecordRef{}, store.ET1("ref", "", "Id", "the placeholder identity "+PlaceholderIdentity+" is retired (DP-UE-E/DP-UE-F); no event operation may address it")
	}
	return store.RecordRef{Class: ClassUnderstandingEvent, ID: id}, nil
}

// ReplayInputs is the replay-anchor projection of an Understanding Event
// (Addendum-02 §2 Replay Readiness): every input the Understanding Runtime
// needs to reconstruct execution, recoverable from the Event record alone
// with no external reconstruction. The projection is faithful — it copies
// what the record carries and derives nothing; confidence carriage is
// exposed as Present/Absent exactly (ACM-5: replay preserves carriage, never
// infers it).
type ReplayInputs struct {
	EventID   string
	Lifecycle string

	// Attribution (DG-08 DP-ID-E) — no anonymous execution.
	Attribution Attribution

	// Interpretive provenance (DG-06/DG-07).
	DrivingPerspective      *gen.RecordReference // nil = explicit None
	PerspectiveContributors []gen.RecordReference
	LensChain               []LensEntry

	// Execution inputs.
	InputKnowledge        []gen.RecordReference
	ExternalContext       []gen.RecordReference
	InputStateReference   string
	ReasoningGoal         map[string]any
	UnderstandingStrategy map[string]any
	UnderstandingProvider map[string]any
	DeterminismProfile    map[string]any

	// Signal carriage (DP-UE-C, SIG-12) — lineage, exactly as carried.
	SignalCarriage []map[string]any

	// Understanding Confidence (DP-UE-D, ACM-1..6). ConfidencePresent
	// distinguishes Absent from a carried value; when present,
	// UnderstandingConfidence is the bounded scalar exactly as persisted —
	// "0.0" is an extremely low carried judgement, never absence (ACM-4).
	ConfidencePresent       bool
	UnderstandingConfidence string

	// Disputation and outputs.
	ConflictRecord   map[string]any
	CandidateOutputs []gen.RecordReference
	OutputEngram     *gen.RecordReference // nil = not yet materialised
	Provenance       map[string]any
	ReplayMetadata   map[string]any
	Metadata         map[string]any
}

// ReplayPrepare validates and returns the replay-anchor projection of an
// event. It is the M-B4-2 replay-readiness surface: it proves the loaded
// Event is sufficient for replay preparation without asserting anything
// about replay execution (M-B4-5) or lifecycle state — completion-boundary
// enforcement lives at the construction surface (completion.go, M-B4-4),
// not here.
//
// Failures are typed ET-1 and concern only the inputs reconstruction
// depends on: declared identity, DP-ID-E attribution completeness, the
// knowledge-state reference, and lens-chain structural validity. Absent
// Understanding Confidence is a legitimate, replayable posture (ACM-6) and
// never fails preparation.
func ReplayPrepare(e gen.UnderstandingEvent) (ReplayInputs, error) {
	if !trimNonEmpty(e.Id) {
		return ReplayInputs{}, store.ET1("replay-prepare", "", "Id", "replay preparation requires a declared event identity (DG-08 DP-ID-A)")
	}
	if e.Id == PlaceholderIdentity {
		return ReplayInputs{}, store.ET1("replay-prepare", "", "Id", "the placeholder identity "+PlaceholderIdentity+" is retired (DP-UE-E/DP-UE-F)")
	}
	if len(e.Attribution) == 0 {
		return ReplayInputs{}, store.ET1("replay-prepare", "", "Attribution", "DP-ID-E attribution is mandatory; no anonymous execution")
	}
	if err := attributionRoles(e.Attribution).Validate(); err != nil {
		return ReplayInputs{}, err
	}
	if !trimNonEmpty(e.InputStateReference) {
		return ReplayInputs{}, store.ET1("replay-prepare", "", "Input State Reference", "knowledge-state reference must be non-empty")
	}
	chain := make([]LensEntry, 0, len(e.LensChain))
	for i, record := range e.LensChain {
		entry := lensEntryOf(record)
		if err := entry.validate(); err != nil {
			return ReplayInputs{}, store.ET1("replay-prepare", "", "Lens Chain", "lens chain entry "+itoa(i)+": "+err.Error())
		}
		chain = append(chain, entry)
	}

	attribution := attributionRoles(e.Attribution)

	inputs := ReplayInputs{
		EventID:                 e.Id,
		Lifecycle:               e.Lifecycle,
		Attribution:             attribution,
		DrivingPerspective:      e.DrivingPerspective,
		PerspectiveContributors: e.PerspectiveContributors,
		LensChain:               chain,
		InputKnowledge:          e.InputKnowledge,
		ExternalContext:         e.ExternalContext,
		InputStateReference:     e.InputStateReference,
		ReasoningGoal:           e.ReasoningGoal,
		UnderstandingStrategy:   e.UnderstandingStrategy,
		UnderstandingProvider:   e.UnderstandingProvider,
		DeterminismProfile:      e.DeterminismProfile,
		SignalCarriage:          e.SignalCarriage,
		ConflictRecord:          e.ConflictRecord,
		CandidateOutputs:        e.CandidateOutputs,
		OutputEngram:            e.OutputEngram,
		Provenance:              e.Provenance,
		ReplayMetadata:          e.ReplayMetadata,
		Metadata:                e.Metadata,
		ConfidencePresent:       e.UnderstandingConfidence != nil,
		UnderstandingConfidence: derefConfidence(e.UnderstandingConfidence),
	}
	return inputs, nil
}

// CandidateConfidenceCopy derives the Engram Candidate's consumptive copy of
// the Understanding Confidence from the Event's authoritative copy (DG-03
// DP-UE-D=C, copied at construction time). The copy is by value: mutating
// the returned pointer never affects the Event record. Absent derives as
// Absent — the derivation never substitutes a default, a zero value or any
// other fabricated confidence (ACM-3/ACM-5).
func CandidateConfidenceCopy(e gen.UnderstandingEvent) *string {
	if e.UnderstandingConfidence == nil {
		return nil
	}
	copied := *e.UnderstandingConfidence
	return &copied
}

// derefConfidence reads the confidence carriage for the replay projection.
func derefConfidence(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// signalCarriageEqual compares signal carriage by decoded value rather than
// document bytes: the carriage is a list of structured records and lineage
// integrity means the decoded lineage is unchanged (RAT-B4-2-3).
func signalCarriageEqual(a, b []map[string]any) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !reflect.DeepEqual(a[i], b[i]) {
			return false
		}
	}
	return true
}
