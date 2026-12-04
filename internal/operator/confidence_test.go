package operator

import (
	"reflect"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// WS-B-5 M-B5-3 acceptance estate (operator half): Understanding Confidence
// Completion. AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-ADDENDUM-02; DP-UE-D
// Option C; D13 DP-5=B.
//
// Design posture pinned here (disclosed in the M-B5-3 receipt):
//
//   - The Engram's Understanding Confidence is the verbatim consumptive copy
//     of the producing Understanding Event's authoritative value, resolved at
//     craft time through session state (the Event copy is authoritative; the
//     Engram copy is consumptive — DP-UE-D Option C). The runtime copies,
//     never invents, never repairs (PI-1).
//   - The copy is runtime-consumed, never operator-supplied (the M-B5-1
//     lens-chain posture). No CreateRequest surface carries it, so craft
//     cannot fabricate it.
//   - Absence is disclosed, never fabricated (ACM-1..6): an event without
//     confidence carriage yields nil = Absent; a carried "0.0" is a
//     judgement and is copied as a value, never converted to absence
//     (ACM-4). Craft against an unresolvable event reference is refused
//     typed (FF-4 determination, WS-B-5 M-B5-6 disposition) — the disclosed
//     absence applies to resolved events only.
//   - The copy is distinct from Engram Confidence (ADR-0122 D-5 Trust
//     Metadata, operator-supplied via CreateRequest.Confidence) and from
//     candidate Producer Confidence Recommendation (DP-DA-G).
//   - Full replay-incompleteness refusal surfaces (RAT-B5-3D-2) remain WS-D
//     replay-interpretation scope (the RAT-B5-D3 groundwork posture from
//     M-B5-1); this milestone pins the disclosed-absence groundwork only.

// mb53Confidence returns an event modifier carrying the given authoritative
// Understanding Confidence before completion (guardMutable refuses
// post-completion carriage).
func mb53Confidence(value string) func(gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
	return func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
		return understandingevent.WithUnderstandingConfidence(e, value)
	}
}

// TestMB53ConsumptiveCopy (RAT-B5-3-1/-4/-5; RAT-B5-3F-1
// fabrication-independence): a completed Understanding Event carrying
// "0.86" is persisted through its own layer; the crafted Engram Candidate
// resolves the event through session state and carries the event's
// authoritative value verbatim — independent of the operator-requested
// Engram Confidence, which governs only the Trust Metadata sub-field.
func TestMB53ConsumptiveCopy(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-700"
	ec := completedAttributedEvent(t, eventID, mb53Confidence("0.86"))
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist confidence event: %v", err)
	}

	// Confidence "0.5" deliberately differs from the event's authoritative
	// "0.86": the consumptive copy must be the event value, never the
	// requested Engram Confidence (no fabrication path, RAT-B5-3F-1).
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b53-700", Name: "Confidence consumptive engram", UnderstandingEvent: eventID,
		Confidence: "0.5",
	}))
	if err != nil {
		t.Fatalf("craft confidence engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve confidence engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	got, ok := m["Understanding Confidence"].(string)
	if !ok {
		t.Fatalf("engram Understanding Confidence is not a scalar string: %v (RAT-B5-3-1)", m["Understanding Confidence"])
	}
	if got != "0.86" {
		t.Fatalf("engram Understanding Confidence diverged from the event's authoritative value: got %q want \"0.86\" (RAT-B5-3-1)", got)
	}

	// RAT-B5-3-4/-5: the copy is authoritative-source-bound — the event
	// copy remains "0.86" and the Engram Confidence remains the requested
	// Trust Metadata value; the two confidences never conflate.
	resolved, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("resolve confidence event: %v", err)
	}
	if v, err := understandingevent.ConfidenceOf(resolved).RequireValue(); err != nil || v != "0.86" {
		t.Fatalf("event authoritative confidence mutated through the consumptive copy: %q %v (RAT-B5-3-4)", v, err)
	}
	if gotConf := m["Engram Confidence"]; gotConf != "0.5" {
		t.Fatalf("Engram Confidence rewritten by the consumptive copy: %v (RAT-B5-3-5)", gotConf)
	}
}

// TestMB53AbsentAndZero (RAT-B5-3-2/-3; RAT-B5-3D-1): an event without
// Understanding Confidence carriage yields a disclosed absence (present key,
// null value — never a fabricated value), while an event carrying "0.0"
// yields the carried judgement verbatim — the two states remain
// distinguishable across the consumptive copy (ACM-4).
func TestMB53AbsentAndZero(t *testing.T) {
	s := openTestSession(t)

	absentEvent := completedAttributedEvent(t, "fa-understanding-event-701")
	if _, err := understandingevent.Persist(s.Store, absentEvent, 1); err != nil {
		t.Fatalf("persist absent-confidence event: %v", err)
	}
	absentRef, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b53-701", Name: "Absent confidence engram", UnderstandingEvent: "fa-understanding-event-701",
	}))
	if err != nil {
		t.Fatalf("craft absent-confidence engram: %v", err)
	}

	zeroEvent := completedAttributedEvent(t, "fa-understanding-event-702", mb53Confidence("0.0"))
	if _, err := understandingevent.Persist(s.Store, zeroEvent, 1); err != nil {
		t.Fatalf("persist zero-confidence event: %v", err)
	}
	zeroRef, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b53-702", Name: "Zero confidence engram", UnderstandingEvent: "fa-understanding-event-702",
	}))
	if err != nil {
		t.Fatalf("craft zero-confidence engram: %v", err)
	}

	absentDoc, err := s.Store.Retrieve(absentRef)
	if err != nil {
		t.Fatalf("retrieve absent-confidence engram: %v", err)
	}
	absent := decodeEngramDocument(t, absentDoc)
	v, present := absent["Understanding Confidence"]
	if !present {
		t.Fatalf("Understanding Confidence key absent from the engram document — zero-or-one required carriage must render present (RAT-B5-3-2)")
	}
	if v != nil {
		t.Fatalf("absent event confidence fabricated into the engram copy: %v (RAT-B5-3-2; PI-1)", v)
	}

	zeroDoc, err := s.Store.Retrieve(zeroRef)
	if err != nil {
		t.Fatalf("retrieve zero-confidence engram: %v", err)
	}
	zero := decodeEngramDocument(t, zeroDoc)
	got, ok := zero["Understanding Confidence"].(string)
	if !ok || got != "0.0" {
		t.Fatalf("carried \"0.0\" judgement lost or converted to absence: %v (RAT-B5-3-3; ACM-4)", zero["Understanding Confidence"])
	}
}

// TestMB53ReplayFidelity (RAT-B5-3-6; RAT-B5-3F-2): the consumptive copy
// survives Persist → Retrieve unchanged, and a fresh craft against the same
// producing event re-consumes the copy identically from recorded runtime
// state rather than inventing or mutating it — FA-ENGRAM declares no
// Supersedes binding (UPS-9), so consumption is verified through a second
// independent craft, and the first record stays untouched.
func TestMB53ReplayFidelity(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-703"
	ec := completedAttributedEvent(t, eventID, mb53Confidence("0.73"))
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist confidence event: %v", err)
	}
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b53-703", Name: "Replay fidelity engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft replay-fidelity engram: %v", err)
	}
	first, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve replay-fidelity engram: %v", err)
	}
	firstCopy := decodeEngramDocument(t, first)["Understanding Confidence"]
	if firstCopy != "0.73" {
		t.Fatalf("replay fidelity broken at first retrieval: %v (RAT-B5-3-6)", firstCopy)
	}

	again, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("re-retrieve replay-fidelity engram: %v", err)
	}
	if !reflect.DeepEqual(decodeEngramDocument(t, again), decodeEngramDocument(t, first)) {
		t.Fatalf("repeated retrieval diverged (RAT-B5-3-6)")
	}

	// Fresh consumption of the same authoritative source: a second engram
	// resolves the same event and carries the identical copy (RAT-B5-3F-2:
	// re-consumption re-derives from the event, never from the prior engram
	// or from invented state).
	second, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b53-704", Name: "Re-consumed engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft re-consumed engram: %v", err)
	}
	secondDoc, err := s.Store.Retrieve(second)
	if err != nil {
		t.Fatalf("retrieve re-consumed engram: %v", err)
	}
	if got := decodeEngramDocument(t, secondDoc)["Understanding Confidence"]; got != firstCopy {
		t.Fatalf("re-consumption diverged from the event's authoritative value: %v vs %v (RAT-B5-3F-2)", got, firstCopy)
	}
	// The first record was not mutated by the second consumption (PI-4).
	hist, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve historical engram: %v", err)
	}
	if !reflect.DeepEqual(decodeEngramDocument(t, hist), decodeEngramDocument(t, first)) {
		t.Fatalf("historical engram mutated by re-consumption (RAT-B5-3F-2; PI-4)")
	}
}

// TestMB53LineageReconstructable (RAT-B5-3-7): the copy's source is
// identifiable from persisted records alone — the engram's Understanding
// Event reference resolves back to the producing event, whose authoritative
// ConfidenceOf value matches the carried copy. No external reconstruction.
func TestMB53LineageReconstructable(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-704"
	ec := completedAttributedEvent(t, eventID, mb53Confidence("0.61"))
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist confidence event: %v", err)
	}
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b53-704", Name: "Lineage engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft lineage engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve lineage engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	ue, ok := m["Understanding Event"].(map[string]any)
	if !ok {
		t.Fatalf("engram Understanding Event is not a mapping: %v", m["Understanding Event"])
	}
	if got, _ := ue["target_class"].(string); got != "FA-UNDERSTANDING-EVENT" || gotId(ue) != eventID {
		t.Fatalf("confidence lineage source not identifiable: %v (RAT-B5-3-7)", ue)
	}
	resolved, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("resolve lineage event: %v", err)
	}
	source, err := understandingevent.ConfidenceOf(resolved).RequireValue()
	if err != nil {
		t.Fatalf("source confidence not reconstructable: %v (RAT-B5-3-7)", err)
	}
	if m["Understanding Confidence"] != source {
		t.Fatalf("engram copy %v does not match reconstructable source %q (RAT-B5-3-7)", m["Understanding Confidence"], source)
	}
}

// TestMB56DarkDanglingEventConfidenceRefused (RAT-B5-3D-2 at the craft hop;
// FF-4 determination, WS-B-5 M-B5-6 disposition): an engram crafted against
// an unresolvable event reference is refused typed — a disclosed-absence
// confidence carriage is no longer an admissible creation posture (it
// remains a historical replay disclosure for already-admitted records, and
// full replay-incompleteness refusal remains WS-D replay-interpretation
// scope). Nothing is persisted.
func TestMB56DarkDanglingEventConfidenceRefused(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b56-720", Name: "Dangling event confidence engram", UnderstandingEvent: "fa-understanding-event-999-missing",
	}))
	if err == nil || !store.IsET1(err) {
		t.Fatalf("dangling-event craft must be refused typed (FF-4, WS-B-5 M-B5-6): %v", err)
	}
	if !strings.Contains(err.Error(), "fa-understanding-event-999-missing") || !strings.Contains(err.Error(), "does not resolve") {
		t.Fatalf("refusal does not disclose the unresolvable event reference: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: "engram-b56-720"}); present {
		t.Fatalf("refused dangling-event craft was persisted")
	}
}

// TestMB53DarkSingleSource (RAT-B5-3D-3 groundwork): two events carrying
// different authoritative values each propagate only their own value to
// their own engram — the copy is single-source by construction. Divergent
// persisted-state conflict surfacing across one chain remains WS-D replay
// interpretation (disclosed).
func TestMB53DarkSingleSource(t *testing.T) {
	s := openTestSession(t)
	for _, tc := range []struct {
		eventID, engramID, conf string
	}{
		{"fa-understanding-event-730", "engram-b53-730", "0.10"},
		{"fa-understanding-event-731", "engram-b53-731", "0.98"},
	} {
		ec := completedAttributedEvent(t, tc.eventID, mb53Confidence(tc.conf))
		if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
			t.Fatalf("persist event %s: %v", tc.eventID, err)
		}
		ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
			ID: tc.engramID, Name: "Single source engram", UnderstandingEvent: tc.eventID,
		}))
		if err != nil {
			t.Fatalf("craft engram %s: %v", tc.engramID, err)
		}
		doc, err := s.Store.Retrieve(ref)
		if err != nil {
			t.Fatalf("retrieve engram %s: %v", tc.engramID, err)
		}
		if got := decodeEngramDocument(t, doc)["Understanding Confidence"]; got != tc.conf {
			t.Fatalf("engram %s carried %v, want its own event's %q (RAT-B5-3D-3 groundwork)", tc.engramID, got, tc.conf)
		}
	}
}
