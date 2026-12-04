// Package understandingevent realises the FA-UNDERSTANDING-EVENT contract —
// the Understanding Event materialisation (ECOS-F:15 WS-B-4,
// AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-01; milestone M-B4-1 "Contract
// Complete", deliverable WS-B-4-IMP-D1).
//
// Authority discipline (binding throughout):
//
//	DG-03 (DP-UE-A..G) fixes the contract: the 19-field baseline is adopted
//	unchanged (DP-UE-A=A) and the amendment adds exactly the two routed
//	gaps — Signal Carriage (DP-UE-C=A; SIG-12 structural-gap routing, not
//	a taxonomy change, DG-05 SIG-1..12) and Understanding Confidence
//	(DP-UE-D=C; the Event copy is authoritative, the Engram Candidate copy
//	is consumptive, copied at construction time). Events are first-class
//	discoverable records (DP-UE-B=A); the placeholder identity
//	fa-understanding-event-000 is retired (DP-UE-E=A); no Understanding
//	Event = no Engram (DP-UE-F=A); generation status is reconciled as
//	active through register maintenance, non-destructively (DP-UE-G=A).
//	DG-08 (DP-ID-A..H) fixes attribution: identity by declaration; the
//	Understanding Event is the identity-bearing execution artefact; the
//	DP-ID-E attribution set is mandatory — no anonymous execution.
//	DG-07 (DP-L5, D5.2) fixes the flow-type vocabulary: the closed
//	six-type set (Direct, Serial, Parallel, Federated, Engram Rehydration,
//	Hybrid), declared and never inferred; identical semantic consequences
//	across types; Hybrid is recorded per stage. The vocabulary is carried
//	as declared string values only — no per-type Go identifiers exist
//	(below).
//	DG-10 (RS-2/RS-12) fixes stage ownership: this package is the
//	contract-realisation surface for the WS-B-4-owned runtime stages.
//
// Milestone scope (M-B4-1 + M-B4-2 prerequisite + M-B4-2 + M-B4-3 + M-B4-4 +
// M-B4-5 + M-B4-6). The one remaining WS-B-4 milestone surface is
// deliberately absent:
//
//	no full replay execution — reconstruction, loading and provenance only;
//	  outcome assignment is WS-D work (M-B4-5 delivered the foundation).
//
// M-B4-6 (runtime cutover) is live: the placeholder identity is refused on
// every event surface — construction (NewEvent, ValidateConstruction),
// addressing (Resolve, Query, Enumerate via the shared ref guard),
// replay (ReplayPrepare, ReplayLoad), and stimulus projection
// (SignalEnvelopes) — and the operator craft path no longer emits it:
// engram craft requires a real Understanding Event reference (DP-UE-F) and
// the retired placeholder identity is refused (DP-UE-E); retirement
// tombstones carry the retired record's own recorded event reference.
//
// Derivation repair (WS-B-4 prerequisite disposition
// AUTHORITY-ECOS-F-15-WS-B-4-PREREQUISITE-DISPOSITION-01, Option B, resolving
// the M-B4-1 findings F-MB41-A and F-MB41-B): singular RecordReference fields
// derive as *RecordReference for non-exactly-one cardinalities (nil =
// explicit None), and the register's sole zero-or-one ConfidenceValue —
// Understanding Confidence — derives as *string (nil = Absent, ACM-1..6;
// "0.0" is a carried judgement, never absence, ACM-4). The generated
// layer-1 validator accepts an explicit null for non-exactly-one scalars and
// structured records. Exactly-one reference fields retain their canonical
// string carriage (PR-1 reference-carriage preservation: canonical digest
// inputs, replay identity, REQ-9-08 obligations and idempotency semantics
// are untouched). The prior M-B4-1 disclosed constraint — that no
// struct-rendered envelope passed layer-1 while the scalar-string derivation
// stood, pinned by TestDisclosedFidelityGapPinned — is therefore resolved by
// dispositioned repair and regeneration, not silently; the pinned test was
// replaced by positive round-trip validation. The broader exactly-one
// reference-carriage alignment is recorded as F15-FC-REF-01 for future
// consideration; no work toward it is authorised during WS-B-4.
package understandingevent

import (
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/identity"

	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// ClassUnderstandingEvent is the FA-UNDERSTANDING-EVENT contract class
// identifier (Canonical Contract Register, family F-A — Knowledge Artefacts).
const ClassUnderstandingEvent = "FA-UNDERSTANDING-EVENT"

// Lifecycle states of the Understanding Event (closed set; ADR-0123 D-8,
// Provisional elevated). Completed event records are immutable as history
// (INV-5); rebuild occurs through a new Event referencing the original.
const (
	LifecycleCreated    = "Created"
	LifecycleExecuting  = "Executing"
	LifecycleCompleted  = "Completed"
	LifecycleFailed     = "Failed"
	LifecycleSuperseded = "Superseded"
	LifecycleArchived   = "Archived"
	LifecycleRetired    = "Retired"
)

// Flow type vocabulary posture (disclosed constraint, WS-B-4 M-B4-1): the
// closed six-type set is carried as declared string values only, through
// FlowTypes/IsFlowType. No per-type Go identifiers exist: the F:13:2
// structural-absence gate (ADR-0150 LD-3.1, AB-3) excludes the "federat"
// stem from realised identifiers, and the Federated flow type — a DG-07
// lens-composition flow, not the excluded F:12 federation plane — can
// therefore exist only as a declared value. Constants for the five
// non-colliding members would be an inconsistent half-posture, so the
// vocabulary is value-carried uniformly.

// FlowTypes returns the closed six-type flow-type set in declared order
// (DG-07 DP-L5).
func FlowTypes() []string {
	return []string{
		"Direct",
		"Serial",
		"Parallel",
		"Federated",
		"Engram Rehydration",
		"Hybrid",
	}
}

// IsFlowType reports whether s is a member of the closed flow-type set.
func IsFlowType(s string) bool {
	for _, t := range FlowTypes() {
		if s == t {
			return true
		}
	}
	return false
}

// LifecycleStates returns the closed lifecycle set in declared order
// (ADR-0123 D-8).
func LifecycleStates() []string {
	return []string{
		LifecycleCreated,
		LifecycleExecuting,
		LifecycleCompleted,
		LifecycleFailed,
		LifecycleSuperseded,
		LifecycleArchived,
		LifecycleRetired,
	}
}

// IsLifecycleState reports whether s is a member of the closed lifecycle set.
func IsLifecycleState(s string) bool {
	for _, state := range LifecycleStates() {
		if s == state {
			return true
		}
	}
	return false
}

// PlaceholderIdentity is the retired F:14 placeholder event identifier
// (DP-UE-E/DP-UE-F): construction surfaces refuse it in any newly declared
// event identity; it remains only as historical evidence.
//
// It is single-sourced to the canonical constant in the identity package
// (WS-B-2 M-B2-1): the identity layer owns the placeholder's canonical
// spelling, and every surface that refuses it cites the same constant.
const PlaceholderIdentity = identity.RetiredUnderstandingEventPlaceholder

// envelopeDocument is the canonical interchange envelope. Field order is
// canonical: revision, type, object. Envelope keys are closed (ADR-0140).
type envelopeDocument struct {
	Revision int                    `yaml:"revision"`
	Type     string                 `yaml:"type"`
	Object   gen.UnderstandingEvent `yaml:"object"`
}

// RenderEnvelope renders the event into a canonical contract-envelope
// document. Rendering is mechanical: it never validates, coerces or repairs —
// the generated layer-1 validator is the only conformance authority.
//
// Disclosed constraint: while the singular-reference derivation gap stands,
// a struct-rendered envelope cannot pass layer-1 validation (the pinned
// finding in the package doc); rendering remains the mechanical carriage
// posture and the round-trip substrate for M-B4-2.
func RenderEnvelope(e gen.UnderstandingEvent, revision int) ([]byte, error) {
	data, err := yaml.Marshal(envelopeDocument{Revision: revision, Type: ClassUnderstandingEvent, Object: e})
	if err != nil {
		return nil, store.ET1("render", "", "", "render understanding-event envelope: "+err.Error())
	}
	return data, nil
}

// DecodeEnvelope decodes a contract-envelope document into the generated
// contract type. Malformed structure and non-event payloads are ET-1 typed
// failures; the caller is responsible for layer-1 validation before trusting
// a decoded record.
func DecodeEnvelope(data []byte) (gen.UnderstandingEvent, error) {
	var env envelopeDocument
	if err := yaml.Unmarshal(data, &env); err != nil {
		return gen.UnderstandingEvent{}, store.ET1("decode", "", "", "stored record is not decodable: "+err.Error())
	}
	if env.Type != ClassUnderstandingEvent {
		return gen.UnderstandingEvent{}, store.ET1("decode", "", "type", "stored record is not an Understanding Event: "+env.Type)
	}
	return env.Object, nil
}

// ValidateDocument applies the generated layer-1 validator to a contract
// envelope document. This package adds nothing to and removes nothing from
// the generated conformance surface (ADR-0140 D-5: Schema != Governance).
func ValidateDocument(data []byte) (bool, []gen.ValidationViolation) {
	return gen.ValidateLatticeDocument(data)
}

// trimNonEmpty reports whether s carries a non-empty bounded scalar value.
func trimNonEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}
