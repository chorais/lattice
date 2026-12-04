package operator

import (
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// WS-B-5 M-B5-2 acceptance estate (operator half): Derived Assertion
// Representation Complete. AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01
// ADDENDUM-01, WS-B-5-D3 (DG-04 realisation).
//
// Design posture pinned here (disclosed in the M-B5-2 receipt):
//
//   - The Engram contract carries Derived Assertion Candidates as
//     operator-supplied structured carriage (DP-DA-E=A). The runtime never
//     generates, infers or repairs candidate content (PI-1); an incomplete
//     candidate is refused typed at craft (RAT-B5-2F-1).
//   - Proposal ≠ Candidate ≠ Assertion: the contained entries are candidates
//     only. Promotion never mutates the engram copy (INV-8); the promotion
//     machinery itself is WS-E scope (DP-DA-B/C/D). M-B5-2 pins the
//     contract shape and the refusal boundaries, not the promotion executor.
//   - Candidate identity is addressable-by-containment (DP-DA-B): "which
//     Engram contains me" is answered by the containing engram's identity.
//     No new identity class is introduced (RAT-B5-2-8, behaviour half).

// mb52Candidate returns a fully-formed Derived Assertion Candidate entry in
// the declared shape (register value_rule; ADDENDUM-01 WS-B-5-M2-D1): a
// producer confidence recommendation (DP-DA-G) is present — a
// Understanding-may-recommend value, never an authority signal (DP-DA-H).
func mb52Candidate(eventID string) map[string]any {
	return map[string]any{
		"Content":                            "Derived assertion candidate: lens chain shape is contract-complete",
		"Status":                             "Candidate",
		"Producer Confidence Recommendation": "0.72",
		"Lineage": map[string]any{
			"Understanding Event": eventID,
			"Produced By":         "understanding-runtime",
			"Evidence References": []any{
				map[string]any{"target_class": "FA-ASSERTION", "identifier": "fa-assertion-710"},
			},
		},
	}
}

// TestMB52CandidateEncapsulation (RAT-B5-2-1 lineage complete, RAT-B5-2-2
// attributable, RAT-B5-2-3 Event → Candidate trace, RAT-B5-2-4 Candidate →
// Engram trace, RAT-B5-2-6 replay preserves candidate structure): a crafted
// Engram carries its operator-supplied candidate verbatim — every element
// survives Persist → Retrieve → re-Retrieve with DeepEqual fidelity and no
// runtime mutation, defaulting or fabrication.
func TestMB52CandidateEncapsulation(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-700"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}

	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b52-700", Name: "Derived assertion engram", UnderstandingEvent: eventID,
		DerivedAssertions: []map[string]any{mb52Candidate(eventID)},
	}))
	if err != nil {
		t.Fatalf("craft derived-assertion engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve derived-assertion engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	got, ok := m["Derived Assertions"].([]any)
	if !ok || len(got) != 1 {
		t.Fatalf("Derived Assertions not carried verbatim: %v", m["Derived Assertions"])
	}
	want := []any{mb52Candidate(eventID)}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Derived Assertions diverged from the declared candidate:\n got  %v\n want %v (RAT-B5-2-6)", got, want)
	}

	// RAT-B5-2-3: the candidate traces back to its producing event through
	// recorded lineage — the persisted event is resolvable from session
	// state, not external reconstruction.
	cand, _ := got[0].(map[string]any)
	lineage, _ := cand["Lineage"].(map[string]any)
	if got, _ := lineage["Understanding Event"].(string); got != eventID {
		t.Fatalf("candidate Event lineage broken: %q (RAT-B5-2-3)", lineage["Understanding Event"])
	}
	if _, err := understandingevent.Resolve(s.Store, eventID); err != nil {
		t.Fatalf("candidate source event not resolvable from recorded state: %v (RAT-B5-2-3)", err)
	}

	// RAT-B5-2-2: the candidate carries producer attribution — derivation is
	// never anonymous (DG-08 posture carried into DG-04 representation).
	if got, _ := lineage["Produced By"].(string); got != "understanding-runtime" {
		t.Fatalf("candidate producer attribution missing: %v (RAT-B5-2-2)", lineage["Produced By"])
	}
	if refs, _ := lineage["Evidence References"].([]any); len(refs) != 1 {
		t.Fatalf("candidate evidence references not carried: %v (RAT-B5-2-1)", lineage["Evidence References"])
	}

	// RAT-B5-2-4: containment answers "which Engram contains me" (DP-DA-B
	// addressable-by-containment) — no new identity class is minted.
	if got, _ := m["Id"].(string); got != "engram-b52-700" {
		t.Fatalf("containing engram identity not disclosed: %v (RAT-B5-2-4)", m["Id"])
	}

	// RAT-B5-2-6: replay round-trip — re-retrieving the persisted record
	// yields the identical candidate structure; nothing is rewritten between
	// retrievals.
	doc2, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("re-retrieve derived-assertion engram: %v", err)
	}
	m2 := decodeEngramDocument(t, doc2)
	if !reflect.DeepEqual(m2["Derived Assertions"], want) {
		t.Fatalf("replay round-trip mutated candidate structure: %v (RAT-B5-2-6)", m2["Derived Assertions"])
	}
}

// TestMB52ConfidenceAbsenceDisclosed (RAT-B5-2D-2; DP-DA-G): a candidate
// without a producer confidence recommendation is admitted — the
// recommendation is optional and its absence is disclosed by the key's
// literal absence, never fabricated as an empty or default value.
func TestMB52ConfidenceAbsenceDisclosed(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-701"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}

	cand := mb52Candidate(eventID)
	delete(cand, "Producer Confidence Recommendation")
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b52-701", Name: "Disclosed-absence engram", UnderstandingEvent: eventID,
		DerivedAssertions: []map[string]any{cand},
	}))
	if err != nil {
		t.Fatalf("craft without recommendation must be admitted (DP-DA-G disclosed absence): %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve disclosed-absence engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	got, ok := m["Derived Assertions"].([]any)
	if !ok || len(got) != 1 {
		t.Fatalf("Derived Assertions not carried: %v", m["Derived Assertions"])
	}
	entry, _ := got[0].(map[string]any)
	if _, present := entry["Producer Confidence Recommendation"]; present {
		t.Fatalf("absent recommendation was fabricated rather than disclosed: %v (RAT-B5-2D-2)", entry["Producer Confidence Recommendation"])
	}
	if got, _ := entry["Content"].(string); got == "" {
		t.Fatalf("candidate content lost through disclosed-absence path: %v (RAT-B5-2-1)", entry["Content"])
	}
}

// TestMB52EmptyCandidateCarriagePresentButEmpty: an engram crafted without
// candidates renders "Derived Assertions" present-but-empty at admission —
// the declared zero-or-more carriage is always present, never omitted and
// never invented (RAT-B5-9 posture; F-MB25-A lesson honoured on new
// carriage).
func TestMB52EmptyCandidateCarriagePresentButEmpty(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the declared event reference must resolve — the
	// present-but-empty posture under test applies to the candidate
	// carriage, not to the event anchor.
	ec := completedAttributedEvent(t, "fa-understanding-event-710")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b52-702", Name: "Empty carriage engram", UnderstandingEvent: "fa-understanding-event-710",
	}))
	if err != nil {
		t.Fatalf("craft empty-carriage engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve empty-carriage engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)
	got, ok := m["Derived Assertions"].([]any)
	if !ok || len(got) != 0 {
		t.Fatalf("Derived Assertions must render present-but-empty: %v", m["Derived Assertions"])
	}
}

// TestMB52DarkMissingEventLineage (RAT-B5-2D-1): a candidate without source
// Understanding Event lineage is refused typed at craft and nothing is
// persisted — the Event → Candidate trace cannot be fabricated.
func TestMB52DarkMissingEventLineage(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the craft-level event anchor resolves — the
	// dark posture under test is the missing candidate Lineage hop
	// (RAT-B5-2D-1), not the event reference.
	ec := completedAttributedEvent(t, "fa-understanding-event-704")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	cand := mb52Candidate("fa-understanding-event-703")
	lineage, _ := cand["Lineage"].(map[string]any)
	delete(lineage, "Understanding Event")
	_, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b52-703", Name: "Dark lineage engram", UnderstandingEvent: "fa-understanding-event-704",
		DerivedAssertions: []map[string]any{cand},
	}))
	if err == nil || !store.IsET1(err) {
		t.Fatalf("missing event lineage is not a typed refusal: %v", err)
	}
	if !strings.Contains(err.Error(), "no source Understanding Event lineage") {
		t.Fatalf("refusal does not disclose the missing event lineage: %v (RAT-B5-2D-1)", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: "engram-b52-703"}); present {
		t.Fatal("refused craft was persisted (RAT-B5-2D-1)")
	}
}

// TestMB52FailureFabricationRefusals (RAT-B5-2F-1): a structurally
// incomplete candidate is a fabrication attempt — the runtime refuses every
// incomplete declaration typed (ET-1), disclosing the failing requirement,
// and persists nothing.
func TestMB52FailureFabricationRefusals(t *testing.T) {
	cases := []struct {
		name      string
		mutate    func(c map[string]any)
		discloses string
	}{
		{
			name:      "missing Content",
			mutate:    func(c map[string]any) { delete(c, "Content") },
			discloses: "no declared Content",
		},
		{
			name:      "whitespace Content",
			mutate:    func(c map[string]any) { c["Content"] = "   " },
			discloses: "no declared Content",
		},
		{
			name:      "missing Status",
			mutate:    func(c map[string]any) { delete(c, "Status") },
			discloses: "no candidate Status class",
		},
		{
			name:      "missing producer attribution",
			mutate:    func(c map[string]any) { delete(c["Lineage"].(map[string]any), "Produced By") },
			discloses: "no producer attribution",
		},
		{
			name:      "whitespace producer attribution",
			mutate:    func(c map[string]any) { c["Lineage"].(map[string]any)["Produced By"] = "   " },
			discloses: "no producer attribution",
		},
		{
			name:      "non-mapping Lineage",
			mutate:    func(c map[string]any) { c["Lineage"] = "event fa-understanding-event-705" },
			discloses: "no Lineage mapping",
		},
		{
			name:      "missing Lineage",
			mutate:    func(c map[string]any) { delete(c, "Lineage") },
			discloses: "no Lineage mapping",
		},
		{
			name: "whitespace recommendation",
			mutate: func(c map[string]any) {
				c["Producer Confidence Recommendation"] = "  "
			},
			discloses: "malformed Producer Confidence Recommendation",
		},
		{
			name: "evidence references not a sequence",
			mutate: func(c map[string]any) {
				c["Lineage"].(map[string]any)["Evidence References"] = "fa-assertion-710"
			},
			discloses: "malformed evidence references",
		},
		{
			name: "evidence reference not a mapping",
			mutate: func(c map[string]any) {
				c["Lineage"].(map[string]any)["Evidence References"] = []any{"fa-assertion-710"}
			},
			discloses: "evidence reference 1 is not a mapping",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// FF-4 (WS-B-5 M-B5-6): the craft-level event anchor resolves — the
			// fabrication attempt under test is the candidate mutation, not the
			// event reference.
			s := openTestSession(t)
			ec := completedAttributedEvent(t, "fa-understanding-event-706")
			if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
				t.Fatalf("persist producing event: %v", err)
			}
			cand := mb52Candidate("fa-understanding-event-705")
			tc.mutate(cand)
			_, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
				ID: "engram-b52-705", Name: "Fabrication attempt engram", UnderstandingEvent: "fa-understanding-event-706",
				DerivedAssertions: []map[string]any{cand},
			}))
			if err == nil || !store.IsET1(err) {
				t.Fatalf("%s: incomplete candidate is not a typed refusal: %v", tc.name, err)
			}
			if !strings.Contains(err.Error(), tc.discloses) {
				t.Fatalf("%s: refusal does not disclose %q: %v", tc.name, tc.discloses, err)
			}
			if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: "engram-b52-705"}); present {
				t.Fatalf("%s: refused fabrication attempt was persisted", tc.name)
			}
		})
	}
}

// TestMB52FailureNonMappingCandidate (RAT-B5-2F-1): a nil candidate entry is
// refused typed — a fabricated non-record cannot enter the contract.
func TestMB52FailureNonMappingCandidate(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the declared event reference resolves — the
	// failure posture under test is the non-mapping candidate entry.
	ec := completedAttributedEvent(t, "fa-understanding-event-708")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	_, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-b52-707", Name: "Non-mapping candidate engram", UnderstandingEvent: "fa-understanding-event-708",
		DerivedAssertions: []map[string]any{nil},
	}))
	if err == nil || !store.IsET1(err) {
		t.Fatalf("nil candidate is not a typed refusal: %v", err)
	}
	if !strings.Contains(err.Error(), "not a mapping") {
		t.Fatalf("refusal does not disclose the non-mapping entry: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: "engram-b52-707"}); present {
		t.Fatal("refused craft was persisted")
	}
}
