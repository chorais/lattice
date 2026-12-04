package operator

import (
	"reflect"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// WS-B-5 M-B5-1 acceptance estate (operator half): Lens & Evidence
// References Complete. AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01, WS-B-5-D1
// (lens reference contract completion) and WS-B-5-D2 (evidence reference
// contract completion).
//
// Design posture pinned here (disclosed in the M-B5-1 receipt):
//
//   - The Engram's Lens Chain is a consumptive copy of the producing
//     Understanding Event's declared Lens Chain, resolved at craft time
//     through session state (the Event copy is authoritative; the Engram
//     copy is consumptive — DP-UE-D Option C posture). The runtime never
//     derives, repairs or fabricates stages (PI-1).
//   - Craft against an unresolvable event reference is refused typed (FF-4
//     determination, WS-B-5 M-B5-6 disposition). Present-but-empty remains
//     a historical replay disclosure only — never a creation posture.
//   - Evidence References, Supporting Artefacts, Input Provenance and
//     Source Lineage are operator-supplied (WS-B-5-D2): zero-or-more,
//     empty defaults, never invented by the runtime (the F-MB25-A lesson:
//     no silent provenance defaulting on new carriage).

// mb51LensStages returns a declared two-stage lens chain in DG-07 DP-L5
// vocabulary (declared, never inferred; DG-07 D5.2).
func mb51LensStages() []map[string]any {
	return []map[string]any{
		{
			"lens":             "fa-lens-200",
			"version":          "1.1.0",
			"position":         1,
			"composition-mode": "direct",
			"flow-type":        "Serial",
		},
		{
			"lens":             "fa-lens-210",
			"version":          "2.0.1",
			"position":         2,
			"composition-mode": "compound",
			"flow-type":        "Serial",
		},
	}
}

// TestMB51LensLineageConsumed (RAT-B5-3 lens lineage recoverable + RAT-B5-1
// event lineage recoverable): a completed Understanding Event carrying a
// declared Lens Chain is persisted through its own layer; the crafted
// Engram Candidate resolves the event through session state and carries the
// declared stages verbatim — DeepEqual, no re-derivation, no repair.
func TestMB51LensLineageConsumed(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-600"
	ec := completedAttributedEvent(t, eventID)
	ec.LensChain = mb51LensStages()
	// The producing event persists through its own layer into the session's
	// record store — the session resolves the chain from recorded runtime
	// state, never from external reconstruction (M-B4-5 replay posture).
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist lens-chain event: %v", err)
	}

	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b51-600", Name: "Lens lineage engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft lens-lineage engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve lens-lineage engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	// RAT-B5-1: the event lineage binds back to the producing event.
	ue, ok := m["Understanding Event"].(map[string]any)
	if !ok {
		t.Fatalf("engram Understanding Event is not a mapping: %v", m["Understanding Event"])
	}
	if got, _ := ue["target_class"].(string); got != "FA-UNDERSTANDING-EVENT" || gotId(ue) != eventID {
		t.Fatalf("engram event lineage broken: %v (RAT-B5-1)", ue)
	}

	// RAT-B5-3: the declared lens lineage is carried verbatim — chain,
	// versions, ordering, composition modes and flow types, DeepEqual
	// against the event's authoritative declaration.
	gotChain, ok := m["Lens Chain"].([]any)
	if !ok {
		t.Fatalf("engram Lens Chain is not a sequence: %v", m["Lens Chain"])
	}
	want := make([]any, 0, len(ec.LensChain))
	for _, stage := range ec.LensChain {
		want = append(want, stage)
	}
	if !reflect.DeepEqual(gotChain, want) {
		t.Fatalf("engram Lens Chain diverged from the event's declared chain:\n got  %v\n want %v (RAT-B5-3)", gotChain, want)
	}

	// The event copy remains authoritative: resolving the event back from
	// the same recorded state yields the same declaration the engram
	// consumed.
	resolved, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("resolve lens-chain event: %v", err)
	}
	if !reflect.DeepEqual(resolved.LensChain, ec.LensChain) {
		t.Fatalf("event lens chain mutated through the consumptive copy: %v (PI-2)", resolved.LensChain)
	}
}

// TestMB51EvidenceCarriage (WS-B5-D2; RAT-B5-9 partial): operator-supplied
// Evidence References, Supporting Artefacts, Input Provenance and Source
// Lineage persist verbatim — no embedding (INV-1), no rewriting, no
// runtime-supplied defaulting.
func TestMB51EvidenceCarriage(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the declared event reference must resolve —
	// persist the producing event first.
	ec := completedAttributedEvent(t, "fa-understanding-event-610")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b51-610", Name: "Evidence carriage engram", UnderstandingEvent: "fa-understanding-event-610",
		EvidenceReferences: []gen.RecordReference{
			{TargetClass: "FA-ASSERTION", Identifier: "fa-assertion-610"},
			{TargetClass: "FA-RELATIONSHIP", Identifier: "fa-relationship-610"},
		},
		SupportingArtefacts: []gen.RecordReference{
			{TargetClass: "FA-ENGRAM", Identifier: "engram-b51-611"},
		},
		InputProvenance: map[string]any{
			"inputs": []any{"register-baseline-14", "fa-knowledge-artefact-610"},
			"mode":   "declared",
		},
		SourceLineage: map[string]any{
			"origin":  "WS-B-5 acceptance estate",
			"lineage": []any{"event fa-understanding-event-610"},
		},
	}))
	if err != nil {
		t.Fatalf("craft evidence-carriage engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve evidence-carriage engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	gotRefs, ok := m["Evidence References"].([]any)
	if !ok || len(gotRefs) != 2 {
		t.Fatalf("Evidence References not carried verbatim: %v", m["Evidence References"])
	}
	first, _ := gotRefs[0].(map[string]any)
	if got, _ := first["target_class"].(string); got != "FA-ASSERTION" || gotId(first) != "fa-assertion-610" {
		t.Fatalf("Evidence References[0] rewritten: %v", first)
	}
	second, _ := gotRefs[1].(map[string]any)
	if got, _ := second["target_class"].(string); got != "FA-RELATIONSHIP" || gotId(second) != "fa-relationship-610" {
		t.Fatalf("Evidence References[1] rewritten: %v", second)
	}

	sup, ok := m["Supporting Artefacts"].([]any)
	if !ok || len(sup) != 1 {
		t.Fatalf("Supporting Artefacts not carried verbatim: %v", m["Supporting Artefacts"])
	}
	sup0, _ := sup[0].(map[string]any)
	if got, _ := sup0["target_class"].(string); got != "FA-ENGRAM" || gotId(sup0) != "engram-b51-611" {
		t.Fatalf("Supporting Artefacts[0] rewritten: %v", sup0)
	}

	input, ok := m["Input Provenance"].(map[string]any)
	if !ok {
		t.Fatalf("Input Provenance is not a mapping: %v", m["Input Provenance"])
	}
	if !reflect.DeepEqual(input, map[string]any{
		"inputs": []any{"register-baseline-14", "fa-knowledge-artefact-610"},
		"mode":   "declared",
	}) {
		t.Fatalf("Input Provenance rewritten: %v", input)
	}

	lineage, ok := m["Source Lineage"].(map[string]any)
	if !ok {
		t.Fatalf("Source Lineage is not a mapping: %v", m["Source Lineage"])
	}
	if !reflect.DeepEqual(lineage, map[string]any{
		"origin":  "WS-B-5 acceptance estate",
		"lineage": []any{"event fa-understanding-event-610"},
	}) {
		t.Fatalf("Source Lineage rewritten: %v", lineage)
	}
}

// TestMB56DarkDanglingEventRefused (RAT-B5-D3 at the craft hop; FF-4
// determination, WS-B-5 M-B5-6 disposition): an engram crafted against an
// unresolvable event reference is refused typed — present-but-empty is no
// longer an admissible creation posture (it remains only a historical
// replay disclosure for already-admitted records). Nothing is persisted.
func TestMB56DarkDanglingEventRefused(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b56-620", Name: "Dangling event engram", UnderstandingEvent: "fa-understanding-event-999-missing",
	}))
	if err == nil || !store.IsET1(err) {
		t.Fatalf("dangling-event craft must be refused typed (FF-4, WS-B-5 M-B5-6): %v", err)
	}
	if !strings.Contains(err.Error(), "fa-understanding-event-999-missing") || !strings.Contains(err.Error(), "does not resolve") {
		t.Fatalf("refusal does not disclose the unresolvable event reference: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: "engram-b56-620"}); present {
		t.Fatalf("refused dangling-event craft was persisted")
	}
}
