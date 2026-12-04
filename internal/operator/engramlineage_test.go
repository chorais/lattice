package operator

import (
	"reflect"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// WS-B-5 M-B5-4 verification estate (operator half): Engram Provenance
// Completion. AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-ADDENDUM-03; deliverables
// M4-D2 Perspective Lineage Verification, M4-D3 Lens Lineage Verification,
// M4-D4 Provider Lineage Verification, M4-D5 Promotion Provenance
// Verification; mandatory chain Event → Perspective → Lens Chain → Signals →
// Derived Assertion Candidates → Understanding Confidence → Engram Candidate
// → Promotion Boundary → Replay; core invariants PI-E1..PI-E6.
//
// Posture pinned here (disclosed in the M-B5-4 receipt):
//
//   - Verify · trace · prove · do not duplicate: every hop below is already
//     governed carriage (WS-B-2 attribution/provider; M-B5-1 lens chain and
//     evidence; M-B5-2 candidates; M-B5-3 confidence). This estate proves
//     the full chain reconstructs from persisted records alone — no
//     external reconstruction (PI-E5), no fabrication (PI-E1), no loss
//     (PI-E2), no rewrite (PI-E3).
//   - Signal provenance is EVENT-SIDE carriage (DP-UE-C): the Signal
//     Carriage lives on the producing Understanding Event, which the engram
//     binds by reference; the FA-ENGRAM contract carries no signal field.
//     The Signals hop is reconstructable through the event reference, not
//     duplicated on the engram. Disclosed in the receipt.
//   - The Promotion Boundary hop is linkage, not execution: promotion
//     machinery is WS-E scope (M-B5-2-F3). The operator estate proves
//     candidate lineage + governance attribution are reconstructable; the
//     promotion-surface refusal is re-pinned in the behaviour half
//     (TestMB54DarkBrokenPromotionChain).
//   - The certified craft defaults fa-perspective-000 / fa-assertion-000
//     are RETIRED as of the F-MB25-A determination (WS-B-5 M-B5-5, Option B
//     refuse-and-require): engram craft without explicit PerspectiveRef /
//     KnowledgeRef is refused typed (pinned by
//     TestMB55CraftRefusesDefaultProvenance); the missing-perspective dark
//     path pins the typed refusal — the runtime never substitutes a
//     lineage-bearing reference (PI-1).

// mb54DrivingPerspective carries a driving Perspective reference on the
// producing event before completion (guardMutable refuses post-completion).
func mb54DrivingPerspective(ref gen.RecordReference) func(gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
	return func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
		return understandingevent.WithDrivingPerspective(e, &ref)
	}
}

// mb54Contributors carries Perspective Contributors on the producing event.
func mb54Contributors(refs []gen.RecordReference) func(gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
	return func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
		return understandingevent.WithPerspectiveContributors(e, refs)
	}
}

// mb54Signals carries execution Signal Carriage on the producing event
// (DP-UE-C=A; SIG-12 structural-gap routing).
func mb54Signals(signals []map[string]any) func(gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
	return func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
		return understandingevent.WithSignalCarriage(e, signals)
	}
}

// mb54SignalCarriage returns a declared signal set.
func mb54SignalCarriage() []map[string]any {
	return []map[string]any{
		{"kind": "lens-evaluation", "detail": "lens chain evaluated serially"},
		{"kind": "candidate-proposal", "detail": "one derived assertion candidate proposed"},
	}
}

// TestMB54GoldenFullChain (RAT-B5-4-1 Event → Engram, RAT-B5-4-2 Event →
// Candidate → Engram, RAT-B5-4-3 Perspective → Event → Engram, RAT-B5-4-4
// Lens Chain → Event → Engram; M4-D6 hop-by-hop): a fully-carried producing
// Understanding Event — driving perspective, contributors, signals, lens
// chain, confidence — is persisted; the crafted Engram Candidate binds the
// chain and every hop reconstructs from persisted records alone, without
// consulting external state (PI-E5).
func TestMB54GoldenFullChain(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-800"
	ec := completedAttributedEvent(t, eventID,
		mb54DrivingPerspective(gen.RecordReference{TargetClass: "FA-PERSPECTIVE", Identifier: "fa-perspective-810"}),
		mb54Contributors([]gen.RecordReference{{TargetClass: "FA-PERSPECTIVE", Identifier: "fa-perspective-811"}}),
		mb54Signals(mb54SignalCarriage()),
		mb53Confidence("0.77"),
	)
	ec.LensChain = mb51LensStages()
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist fully-carried event: %v", err)
	}

	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID:                 "engram-b54-800",
		Name:               "Full-chain provenance engram",
		UnderstandingEvent: eventID,
		PerspectiveRef:     "fa-perspective-810",
		DerivedAssertions:  []map[string]any{mb52Candidate(eventID)},
	}))
	if err != nil {
		t.Fatalf("craft full-chain engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve full-chain engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	// Hop 1 — Understanding Event (RAT-B5-4-1): the engram binds the
	// producing event by class and identity, and the event is resolvable
	// from persisted records alone.
	ue, ok := m["Understanding Event"].(map[string]any)
	if !ok {
		t.Fatalf("engram Understanding Event is not a mapping: %v", m["Understanding Event"])
	}
	if got, _ := ue["target_class"].(string); got != "FA-UNDERSTANDING-EVENT" || gotId(ue) != eventID {
		t.Fatalf("hop 1 (Event) broken: %v (RAT-B5-4-1)", ue)
	}
	resolved, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("hop 1 (Event): producing event not reconstructable from persisted state: %v (PI-E5)", err)
	}

	// Hop 2 — Perspective (RAT-B5-4-3): the event's driving Perspective
	// survives persistence; the engram's Perspective Contributors declare
	// the same driving Perspective, so Perspective → Event → Engram is one
	// reconstructable chain. The event's declared contributors replay
	// exactly.
	if resolved.DrivingPerspective == nil || resolved.DrivingPerspective.Identifier != "fa-perspective-810" {
		t.Fatalf("hop 2 (Perspective): event driving perspective lost through persistence: %v (RAT-B5-4-3)", resolved.DrivingPerspective)
	}
	contributors, ok := m["Perspective Contributors"].([]any)
	if !ok || len(contributors) != 1 {
		t.Fatalf("hop 2 (Perspective): engram contributors not carried: %v (RAT-B5-4-3)", m["Perspective Contributors"])
	}
	c0, _ := contributors[0].(map[string]any)
	if got, _ := c0["identifier"].(string); got != "fa-perspective-810" {
		t.Fatalf("hop 2 (Perspective): Perspective → Event → Engram chain broken: %v (RAT-B5-4-3)", contributors)
	}
	if got, _ := c0["target_class"].(string); got != "FA-PERSPECTIVE" {
		t.Fatalf("hop 2 (Perspective): contributor target class = %q, want FA-PERSPECTIVE (RAT-B5-4-3)", got)
	}
	if !reflect.DeepEqual(resolved.PerspectiveContributors, []gen.RecordReference{{TargetClass: "FA-PERSPECTIVE", Identifier: "fa-perspective-811"}}) {
		t.Fatalf("hop 2 (Perspective): declared contributors mutated through persistence: %v (PI-E3)", resolved.PerspectiveContributors)
	}

	// Hop 3 — Lens Chain (RAT-B5-4-4): the consumptive copy equals the
	// event's authoritative declaration — chain, versions, ordering,
	// composition modes, flow types.
	gotChain, ok := m["Lens Chain"].([]any)
	if !ok {
		t.Fatalf("hop 3 (Lens Chain): engram Lens Chain is not a sequence: %v (RAT-B5-4-4)", m["Lens Chain"])
	}
	wantChain := make([]any, 0, len(ec.LensChain))
	for _, stage := range ec.LensChain {
		wantChain = append(wantChain, stage)
	}
	if !reflect.DeepEqual(gotChain, wantChain) {
		t.Fatalf("hop 3 (Lens Chain): Lens Chain → Event → Engram diverged:\n got  %v\n want %v (RAT-B5-4-4)", gotChain, wantChain)
	}
	if !reflect.DeepEqual(resolved.LensChain, ec.LensChain) {
		t.Fatalf("hop 3 (Lens Chain): event lens chain mutated through the consumptive copy: %v (PI-E3)", resolved.LensChain)
	}

	// Hop 4 — Signals (RAT-B5-4-1 lineage; DP-UE-C event-side carriage):
	// the declared Signal Carriage survives persistence verbatim on the
	// event; the engram carries no signal field — the hop reconstructs
	// through the event reference, never duplicated engram-side.
	wantSignals := []any{}
	for _, sig := range mb54SignalCarriage() {
		wantSignals = append(wantSignals, sig)
	}
	gotSignals := make([]any, 0, len(resolved.SignalCarriage))
	for _, sig := range resolved.SignalCarriage {
		gotSignals = append(gotSignals, sig)
	}
	if !reflect.DeepEqual(gotSignals, wantSignals) {
		t.Fatalf("hop 4 (Signals): event Signal Carriage lost through persistence:\n got  %v\n want %v (PI-E2)", gotSignals, wantSignals)
	}
	if _, carried := m["Signal Carriage"]; carried {
		t.Fatal("hop 4 (Signals): FA-ENGRAM carries no Signal Carriage field — signal provenance must reconstruct through the event reference (DP-UE-C event-side carriage)")
	}

	// Hop 5 — Derived Assertion Candidates (RAT-B5-4-2): the contained
	// candidates carry their source-event lineage, and the Event →
	// Candidate → Engram trace is intact.
	gotCands, ok := m["Derived Assertions"].([]any)
	if !ok || len(gotCands) != 1 {
		t.Fatalf("hop 5 (Candidates): engram candidates not carried: %v (RAT-B5-4-2)", m["Derived Assertions"])
	}
	wantCands := []any{mb52Candidate(eventID)}
	if !reflect.DeepEqual(gotCands, wantCands) {
		t.Fatalf("hop 5 (Candidates): candidate carriage diverged:\n got  %v\n want %v (RAT-B5-4-2)", gotCands, wantCands)
	}
	cand, _ := gotCands[0].(map[string]any)
	lineage, _ := cand["Lineage"].(map[string]any)
	if got, _ := lineage["Understanding Event"].(string); got != eventID {
		t.Fatalf("hop 5 (Candidates): Event → Candidate lineage broken: %v (RAT-B5-4-2)", lineage["Understanding Event"])
	}

	// Hop 6 — Understanding Confidence (RAT-B5-4-1 lineage): the consumptive
	// copy equals the event's authoritative value; both reconstructable.
	if got := m["Understanding Confidence"]; got != "0.77" {
		t.Fatalf("hop 6 (Confidence): engram copy = %v, want the event's authoritative 0.77 (RAT-B5-4-1)", got)
	}
	sourceConf, err := understandingevent.ConfidenceOf(resolved).RequireValue()
	if err != nil || sourceConf != "0.77" {
		t.Fatalf("hop 6 (Confidence): source confidence not reconstructable: %q %v (PI-E5)", sourceConf, err)
	}

	// Hop 7 — Engram Candidate containment: the candidates are addressed by
	// their containing engram's identity (DP-DA-B); no new identity class.
	if got, _ := m["Id"].(string); got != "engram-b54-800" {
		t.Fatalf("hop 7 (Engram Candidate): containment identity not disclosed: %v (DP-DA-B)", m["Id"])
	}

	// Hop 8 — Promotion Boundary (M4-D5 linkage half): governance
	// attribution and provenance remain reconstructable at the boundary —
	// the engram carries the four DP-ID-E roles plus provider/determinism
	// provenance (PI-E6), and the candidates remain candidates (no
	// authority action has been taken). Promotion execution is WS-E scope;
	// the refusal posture is re-pinned behaviour-side
	// (TestMB54DarkBrokenPromotionChain).
	attr, ok := m["Attribution"].(map[string]any)
	if !ok {
		t.Fatalf("hop 8 (Promotion Boundary): engram Attribution is not a mapping: %v (PI-E6)", m["Attribution"])
	}
	for role, want := range map[string]string{
		"Requested By": "requested-by-principal",
		"Executed By":  "understanding-runtime",
		"Reviewed By":  "governance-review",
		"Approved By":  "owning-system",
	} {
		if got, _ := attr[role].(string); got != want {
			t.Fatalf("hop 8 (Promotion Boundary): governance attribution lost — Attribution[%q] = %q (PI-E6)", role, got)
		}
	}

	// Hop 9 — Replay (PI-E2/PI-E3/PI-E5): repeated retrieval of the
	// persisted record is identical — replay uses the recorded provenance,
	// invents nothing, drops nothing, mutates nothing.
	doc2, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("hop 9 (Replay): re-retrieve full-chain engram: %v", err)
	}
	if !reflect.DeepEqual(decodeEngramDocument(t, doc2), m) {
		t.Fatal("hop 9 (Replay): re-retrieval diverged from the persisted record (PI-E2/PI-E3/PI-E5)")
	}

	// Provider lineage (M4-D4; PI-E5/PI-E6): provider identity and
	// determinism profile survive on the record — provenance, not authority.
	prov, ok := m["Provenance"].(map[string]any)
	if !ok {
		t.Fatalf("provider lineage: engram Provenance is not a mapping: %v (PI-E6)", m["Provenance"])
	}
	if got, _ := prov["Provider Identity"].(string); got != "provider-lattice" {
		t.Fatalf("provider lineage: Provider Identity = %q, want provider-lattice (PI-E6)", got)
	}
	if got, _ := prov["Determinism Profile"].(string); got != "deterministic-replay" {
		t.Fatalf("provider lineage: Determinism Profile = %q, want deterministic-replay (PI-E6)", got)
	}
}

// TestMB54DarkMissingPerspective (RAT-B5-4D-1, re-pinned by the F-MB25-A
// determination — WS-B5 M-B5-5 Option B refuse-and-require): an event
// without a driving Perspective keeps the explicit-None posture (disclosed,
// valid — the event is the authoritative source and None is a declared
// state), while an engram craft without an explicit PerspectiveRef is
// refused typed. The runtime never substitutes the retired corpus default
// fa-perspective-000 (CA-25-2; PI-1: no provenance invention, no third
// path) and no perspective record is fabricated.
func TestMB54DarkMissingPerspective(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-810"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist no-perspective event: %v", err)
	}
	resolved, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("resolve no-perspective event: %v", err)
	}
	if resolved.DrivingPerspective != nil {
		t.Fatalf("event without declared driving perspective must keep the explicit-None posture, got %v (RAT-B5-4D-1)", resolved.DrivingPerspective)
	}

	// The engram craft against the explicit-None event is refused typed:
	// an explicit PerspectiveRef is mandatory (CA-25-2, Option B
	// refuse-and-require); the runtime never substitutes the retired
	// default fa-perspective-000.
	req := attributedRequest(CreateRequest{
		ID: "engram-b54-810", Name: "Missing perspective engram", UnderstandingEvent: eventID,
	})
	req.PerspectiveRef = ""
	_, err = s.Create(ClassEngram, req)
	if err == nil || !store.IsET1(err) {
		t.Fatalf("missing PerspectiveRef is not a typed ET-1 refusal: %v (RAT-B5-4D-1; CA-25-2)", err)
	}
	if !strings.Contains(err.Error(), "fa-perspective-000") || !strings.Contains(err.Error(), "retired") {
		t.Fatalf("refusal does not disclose the retired default: %v (RAT-B5-4D-1)", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: "engram-b54-810"}); present {
		t.Fatal("refused missing-perspective engram was persisted (PI-1; RAT-B5-4D-1)")
	}
	// No perspective record was invented by the runtime (PI-E1): the retired
	// default is not persisted as an FA-PERSPECTIVE record.
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassPerspective, ID: "fa-perspective-000"}); present {
		t.Fatal("the runtime fabricated a perspective record for the retired default (PI-E1; RAT-B5-4D-1)")
	}
}

// TestMB54DarkMissingLensLineage (RAT-B5-4D-2; M-B5-1-F2 re-pin under the
// FF-4 determination, WS-B-5 M-B5-6 disposition): an engram crafted against
// a resolved event that declares no Lens Chain carries a present-but-empty
// Lens Chain and a disclosed-absence Understanding Confidence — replay
// remains honestly incomplete, never silently repaired. Craft against an
// unresolvable event reference is refused (TestMB56DarkDanglingEventRefused);
// the present-but-empty posture remains a historical replay disclosure only.
func TestMB54DarkMissingLensLineage(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-820"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist no-lens event: %v", err)
	}
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b54-820", Name: "Missing lens lineage engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("no-lens craft must be admitted (RAT-B5-4D-2): %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve missing-lens-lineage engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)
	chain, ok := m["Lens Chain"].([]any)
	if !ok || len(chain) != 0 {
		t.Fatalf("missing lens lineage must render present-but-empty, never fabricated: %v (RAT-B5-4D-2)", m["Lens Chain"])
	}
	if conf := m["Understanding Confidence"]; conf != nil {
		t.Fatalf("missing lens lineage must not fabricate confidence provenance: %v (PI-E1)", conf)
	}
}

// TestMB54DarkMissingEventLineage (RAT-B5-4D-3): an engram craft without an
// Understanding Event reference is refused — no provenance anchor, no
// candidate — and nothing is persisted (DP-UE-F).
func TestMB54DarkMissingEventLineage(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b54-830", Name: "Missing event lineage engram",
	}))
	if err == nil {
		t.Fatal("engram craft without an Understanding Event reference must be refused (RAT-B5-4D-3)")
	}
	if !strings.Contains(err.Error(), "Understanding Event reference") {
		t.Fatalf("refusal does not disclose the missing event lineage: %v (RAT-B5-4D-3)", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: "engram-b54-830"}); present {
		t.Fatal("refused anchorless craft was persisted (RAT-B5-4D-3)")
	}
}

// TestMB54DarkMissingSignalProvenance (RAT-B5-4D-5): an event without
// declared Signal Carriage keeps the disclosed present-but-empty posture on
// the event record — no signal provenance is fabricated at any hop, and the
// engram crafted against the event stays honest (event-side carriage, no
// invented signal content).
func TestMB54DarkMissingSignalProvenance(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-840"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist no-signal event: %v", err)
	}
	// Disclosed absence on the event record: the declared field renders
	// present-but-empty, never omitted and never populated.
	raw, err := s.Store.Retrieve(store.RecordRef{Class: "FA-UNDERSTANDING-EVENT", ID: eventID})
	if err != nil {
		t.Fatalf("retrieve no-signal event record: %v", err)
	}
	if !strings.Contains(string(raw), "Signal Carriage: []") {
		t.Fatalf("event Signal Carriage must render present-but-empty on the persisted record (RAT-B5-4D-5 disclosed absence)")
	}
	resolved, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("resolve no-signal event: %v", err)
	}
	if len(resolved.SignalCarriage) != 0 {
		t.Fatalf("runtime fabricated signal provenance: %v (PI-E1; RAT-B5-4D-5)", resolved.SignalCarriage)
	}

	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b54-840", Name: "Missing signal provenance engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft missing-signal engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve missing-signal engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)
	if _, carried := m["Signal Carriage"]; carried {
		t.Fatal("FA-ENGRAM carries no Signal Carriage field — no signal provenance may be invented engram-side (RAT-B5-4D-5)")
	}
}

// TestMB54FailureFabricatedProvenance (RAT-B5-4F-1): an operator pre-filling
// fabricated Lens Chain and Understanding Confidence values into a craft
// request cannot inject them — the runtime overwrites both consumptive
// surfaces with the event-authoritative values at the session boundary
// (PI-E1: fabricated provenance is neutralised, never persisted silently).
func TestMB54FailureFabricatedProvenance(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-850"
	ec := completedAttributedEvent(t, eventID, mb53Confidence("0.44"))
	ec.LensChain = mb51LensStages()
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist event: %v", err)
	}

	fabricated := "0.99"
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b54-850", Name: "Fabricated provenance engram", UnderstandingEvent: eventID,
		LensChain: []map[string]any{
			{"lens": "fa-lens-fabricated", "version": "9.9.9", "position": 1, "composition-mode": "direct", "flow-type": "Serial"},
		},
		UnderstandingConfidence: &fabricated,
	}))
	if err != nil {
		t.Fatalf("craft with fabricated consumptive surfaces: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve fabricated-provenance engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	gotChain, ok := m["Lens Chain"].([]any)
	if !ok {
		t.Fatalf("Lens Chain is not a sequence: %v (RAT-B5-4F-1)", m["Lens Chain"])
	}
	wantChain := make([]any, 0, len(ec.LensChain))
	for _, stage := range ec.LensChain {
		wantChain = append(wantChain, stage)
	}
	if !reflect.DeepEqual(gotChain, wantChain) {
		t.Fatalf("fabricated lens chain was persisted instead of the event-authoritative chain:\n got  %v\n want %v (RAT-B5-4F-1)", gotChain, wantChain)
	}
	if got := m["Understanding Confidence"]; got != "0.44" {
		t.Fatalf("fabricated confidence %v was persisted instead of the event-authoritative 0.44 (RAT-B5-4F-1; PI-E1)", got)
	}
}

// TestMB54FailureConflictingProvenance (RAT-B5-4F-2 groundwork): two events
// carrying divergent authoritative values each propagate only their own
// values to their own engram — the chain is single-source by construction.
// Cross-chain conflict surfacing during replay remains WS-D scope
// (disclosed; no silent reconciliation exists to refuse).
func TestMB54FailureConflictingProvenance(t *testing.T) {
	s := openTestSession(t)
	for _, tc := range []struct {
		eventID, engramID, conf string
		stages                  []map[string]any
	}{
		{
			eventID: "fa-understanding-event-860", engramID: "engram-b54-860", conf: "0.20",
			stages: mb51LensStages(),
		},
		{
			eventID: "fa-understanding-event-861", engramID: "engram-b54-861", conf: "0.80",
			stages: []map[string]any{
				{"lens": "fa-lens-220", "version": "1.0.0", "position": 1, "composition-mode": "direct", "flow-type": "Serial"},
			},
		},
	} {
		ec := completedAttributedEvent(t, tc.eventID, mb53Confidence(tc.conf))
		ec.LensChain = tc.stages
		if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
			t.Fatalf("persist event %s: %v", tc.eventID, err)
		}
		ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
			ID: tc.engramID, Name: "Conflicting provenance engram", UnderstandingEvent: tc.eventID,
		}))
		if err != nil {
			t.Fatalf("craft engram %s: %v", tc.engramID, err)
		}
		doc, err := s.Store.Retrieve(ref)
		if err != nil {
			t.Fatalf("retrieve engram %s: %v", tc.engramID, err)
		}
		m := decodeEngramDocument(t, doc)
		if got := m["Understanding Confidence"]; got != tc.conf {
			t.Fatalf("engram %s carried %v, want only its own event's %q (RAT-B5-4F-2 groundwork)", tc.engramID, got, tc.conf)
		}
		gotChain, ok := m["Lens Chain"].([]any)
		if !ok {
			t.Fatalf("engram %s Lens Chain is not a sequence: %v (RAT-B5-4F-2 groundwork)", tc.engramID, m["Lens Chain"])
		}
		want := make([]any, 0, len(tc.stages))
		for _, stage := range tc.stages {
			want = append(want, stage)
		}
		if !reflect.DeepEqual(gotChain, want) {
			t.Fatalf("engram %s carried foreign lens lineage:\n got  %v\n want %v (RAT-B5-4F-2 groundwork)", tc.engramID, gotChain, want)
		}
	}
}

// TestMB54FailureMutatedProvenance (RAT-B5-4F-3; PI-E3/PI-E4-adjacent): a
// second craft consuming the same producing event never rewrites the first
// record — historical provenance is immutable, and the fresh craft
// re-consumes identical values from the event rather than from the prior
// engram (UPS-9: FA-ENGRAM declares no Supersedes binding, so consumption is
// verified through independent crafts).
func TestMB54FailureMutatedProvenance(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-870"
	ec := completedAttributedEvent(t, eventID, mb53Confidence("0.66"))
	ec.LensChain = mb51LensStages()
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist event: %v", err)
	}
	firstRef, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b54-870", Name: "Historical provenance engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft first engram: %v", err)
	}
	firstDoc, err := s.Store.Retrieve(firstRef)
	if err != nil {
		t.Fatalf("retrieve first engram: %v", err)
	}
	first := decodeEngramDocument(t, firstDoc)

	secondRef, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b54-871", Name: "Re-consuming engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft second engram: %v", err)
	}
	secondDoc, err := s.Store.Retrieve(secondRef)
	if err != nil {
		t.Fatalf("retrieve second engram: %v", err)
	}
	second := decodeEngramDocument(t, secondDoc)
	for _, hop := range []string{"Lens Chain", "Understanding Confidence"} {
		if !reflect.DeepEqual(second[hop], first[hop]) {
			t.Fatalf("re-consumption diverged at %q: %v vs %v (RAT-B5-4F-3; PI-E5)", hop, second[hop], first[hop])
		}
	}

	histDoc, err := s.Store.Retrieve(firstRef)
	if err != nil {
		t.Fatalf("retrieve historical engram: %v", err)
	}
	if !reflect.DeepEqual(decodeEngramDocument(t, histDoc), first) {
		t.Fatal("historical provenance was mutated by a later consumption (RAT-B5-4F-3; PI-E3)")
	}
}

// TestMB54FailureProviderAuthorityLeakage (RAT-B5-4F-4; PI-E5 of WS-B-2):
// the provider identity appears exactly once in the persisted record — inside
// the Provenance mapping only — and never inside the Attribution mapping or
// any authority surface (DP-ID-C; M-B2-4-F1 absence-proof posture). The
// promotion-surface refusal half of this invariant is re-pinned in the
// behaviour estate (the ladder contains no provider rule; the engram is not
// an addressable promotion subject).
func TestMB54FailureProviderAuthorityLeakage(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-880"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist event: %v", err)
	}
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b54-880", Name: "Provider leakage engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft provider engram: %v", err)
	}
	raw, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve provider engram: %v", err)
	}
	if got := strings.Count(string(raw), "provider-lattice"); got != 1 {
		t.Fatalf("provider identity appears %d times in the persisted record, want exactly once (RAT-B5-4F-4; DP-ID-C)", got)
	}
	m := decodeEngramDocument(t, raw)
	prov, ok := m["Provenance"].(map[string]any)
	if !ok {
		t.Fatalf("engram Provenance is not a mapping: %v (RAT-B5-4F-4)", m["Provenance"])
	}
	if got, _ := prov["Provider Identity"].(string); got != "provider-lattice" {
		t.Fatalf("Provider Identity = %q, want provider-lattice (RAT-B5-4F-4)", got)
	}
	attr, _ := m["Attribution"].(map[string]any)
	for k, v := range attr {
		if sv, _ := v.(string); strings.Contains(sv, "provider-lattice") || k == "Provider Identity" {
			t.Fatalf("provider identity leaked into Attribution[%q]: %v (RAT-B5-4F-4; PI-E5)", k, attr)
		}
	}
	auth, _ := m["Authority"].(map[string]any)
	for k, v := range auth {
		if sv, _ := v.(string); strings.Contains(sv, "provider-lattice") {
			t.Fatalf("provider identity leaked into Authority[%q]: %v (RAT-B5-4F-4)", k, auth)
		}
	}
}

// TestMB54FailureGovernanceProvenanceLoss (RAT-B5-4F-5; PI-E6): after
// retrieval — the replay-read boundary — the governance attribution (four
// DP-ID-E roles) and the provider/determinism provenance remain complete and
// unchanged across a second retrieval; no governance provenance was lost or
// rewritten between persistence and replay readout.
func TestMB54FailureGovernanceProvenanceLoss(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-890"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist event: %v", err)
	}
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b54-890", Name: "Governance provenance engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft governance-provenance engram: %v", err)
	}
	firstRaw, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve governance-provenance engram: %v", err)
	}
	first := decodeEngramDocument(t, firstRaw)
	assertGovernanceProvenance(t, first, "first retrieval (RAT-B5-4F-5)")

	againRaw, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("re-retrieve governance-provenance engram: %v", err)
	}
	again := decodeEngramDocument(t, againRaw)
	assertGovernanceProvenance(t, again, "second retrieval (RAT-B5-4F-5)")
	if !reflect.DeepEqual(again, first) {
		t.Fatal("governance provenance rewritten between retrievals (PI-E3; RAT-B5-4F-5)")
	}
}

// assertGovernanceProvenance verifies the PI-E6 carriage: the four DP-ID-E
// attribution roles plus provider/determinism provenance.
func assertGovernanceProvenance(t *testing.T, m map[string]any, at string) {
	t.Helper()
	attr, ok := m["Attribution"].(map[string]any)
	if !ok {
		t.Fatalf("%s: engram Attribution is not a mapping: %v (PI-E6)", at, m["Attribution"])
	}
	for role, want := range map[string]string{
		"Requested By": "requested-by-principal",
		"Executed By":  "understanding-runtime",
		"Reviewed By":  "governance-review",
		"Approved By":  "owning-system",
	} {
		if got, _ := attr[role].(string); got != want {
			t.Fatalf("%s: governance attribution lost — Attribution[%q] = %q (PI-E6)", at, role, got)
		}
	}
	prov, ok := m["Provenance"].(map[string]any)
	if !ok {
		t.Fatalf("%s: engram Provenance is not a mapping: %v (PI-E6)", at, m["Provenance"])
	}
	if got, _ := prov["Provider Identity"].(string); got != "provider-lattice" {
		t.Fatalf("%s: Provider Identity lost: %q (PI-E6)", at, got)
	}
	if got, _ := prov["Determinism Profile"].(string); got != "deterministic-replay" {
		t.Fatalf("%s: Determinism Profile lost: %q (PI-E6)", at, got)
	}
}
