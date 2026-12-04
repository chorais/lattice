package operator

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// WS-B-2 M-B2-6 acceptance estate (operator half). ADDENDUM-05: no new
// implementation capability — the candidate and engram traces
// (RAT-B2-E2E-2/E2E-3) prove the Event → Candidate → Engram Candidate
// chain operates as one capability, with the operator-side dark and
// failure postures (RAT-B2-D-1/D-3, RAT-B2-F-2/F-4) pinned alongside.

// TestMB26E2ECandidateAndEngramTraces (RAT-B2-E2E-2 + E2E-3): a real,
// completed, attributed Understanding Event persisted through its own
// layer is bound into a crafted Engram Candidate; the replay leg resolves
// the event back and confirms identity, lineage, attribution, provenance,
// provider and determinism are preserved across every hop of the chain.
func TestMB26E2ECandidateAndEngramTraces(t *testing.T) {
	// FF-4 (WS-B-5 M-B5-6): the engram craft's declared event reference must
	// resolve in the session's estate — persist the producing event into the
	// session store through its own event layer.
	s := openTestSession(t)
	const eventID = "fa-understanding-event-540"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}

	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-acc-540", Name: "Acceptance engram", UnderstandingEvent: eventID, Confidence: "0.88",
	}))
	if err != nil {
		t.Fatalf("craft acceptance engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve acceptance engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	// E2E-2 lineage + identity preserved: the candidate binds the event by
	// class and identifier.
	ue, ok := m["Understanding Event"].(map[string]any)
	if !ok {
		t.Fatalf("engram Understanding Event is not a mapping: %v", m["Understanding Event"])
	}
	if got, _ := ue["target_class"].(string); got != "FA-UNDERSTANDING-EVENT" || gotId(ue) != eventID {
		t.Fatalf("candidate lineage/identity broken: %v (RAT-B2-E2E-2)", ue)
	}
	// E2E-2 attribution preserved: the four DP-ID-E roles on the candidate.
	attr, _ := m["Attribution"].(map[string]any)
	for role, want := range map[string]string{
		"Requested By": "requested-by-principal", "Executed By": "understanding-runtime",
		"Reviewed By": "governance-review", "Approved By": "owning-system",
	} {
		if got, _ := attr[role].(string); got != want {
			t.Fatalf("candidate Attribution[%q] = %q, want %q (RAT-B2-E2E-2)", role, got, want)
		}
	}

	// E2E-3 identity, provenance, provider and determinism all preserved.
	if got, _ := m["Id"].(string); got != "engram-acc-540" {
		t.Fatalf("engram identity = %q, want engram-acc-540 (RAT-B2-E2E-3)", got)
	}
	prov, _ := m["Provenance"].(map[string]any)
	if got, _ := prov["Provider Identity"].(string); got != "provider-lattice" {
		t.Fatalf("candidate Provider Identity = %q (RAT-B2-E2E-3)", got)
	}
	if got, _ := prov["Determinism Profile"].(string); got != "deterministic-replay" {
		t.Fatalf("candidate Determinism Profile = %q (RAT-B2-E2E-3)", got)
	}
	if got, _ := m["Engram Confidence"].(string); got != "0.88" {
		t.Fatalf("candidate Engram Confidence = %q (RAT-B2-E2E-3)", got)
	}

	// Replay leg: the producing event resolves and replays with identity
	// and attribution intact — the chain is replay-anchored, not
	// reconstruction-dependent (AC-B2-6).
	resolved, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("resolve producing event: %v", err)
	}
	if resolved.Id != eventID || resolved.Attribution["Requested By"] != "requested-by-principal" {
		t.Fatalf("replay leg identity/attribution diverged: %v (RAT-B2-E2E-2)", resolved)
	}
	inputs, err := understandingevent.ReplayLoad(s.Store, eventID)
	if err != nil {
		t.Fatalf("replay load: %v", err)
	}
	if inputs.EventID != eventID || len(inputs.UnderstandingProvider) == 0 || len(inputs.DeterminismProfile) == 0 {
		t.Fatal("replay leg provenance incomplete (AC-B2-3/AC-B2-4/AC-B2-6)")
	}
}

// gotId extracts the identifier from a stored record-reference mapping.
func gotId(m map[string]any) string {
	id, _ := m["identifier"].(string)
	return id
}

// TestMB26DarkPathsOperatorSide pins the operator-side dark postures
// (RAT-B2-D-1/D-3): a craft without a declared identity is refused; a
// craft without provider provenance is refused with an explicit failure.
func TestMB26DarkPathsOperatorSide(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): both dark-path crafts declare resolvable event
	// references — event resolution fires after identity deferral and before
	// the DP-UE/attribution refusals these pins exercise.
	for _, id := range []string{"fa-understanding-event-541", "fa-understanding-event-542"} {
		ec := completedAttributedEvent(t, id)
		if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
			t.Fatalf("persist producing event %s: %v", id, err)
		}
	}

	// RAT-B2-D-1: identity missing → craft refused.
	if _, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "", Name: "Identityless", UnderstandingEvent: "fa-understanding-event-541",
	})); err == nil {
		t.Fatal("craft without a declared identity succeeded (RAT-B2-D-1)")
	}

	// RAT-B2-D-3: provider missing → failure explicit (typed).
	_, err := s.Create(ClassEngram, CreateRequest{
		ID: "engram-acc-noprov", Name: "Unprovenanced", UnderstandingEvent: "fa-understanding-event-542",
		RequestedBy: "requested-by-principal", ExecutedBy: "understanding-runtime",
		ReviewedBy: "governance-review", ApprovedBy: "owning-system",
	})
	if err == nil || !store.IsET1(err) || !strings.Contains(err.Error(), "provider identity") {
		t.Fatalf("craft without provider provenance not explicitly refused: %v (RAT-B2-D-3)", err)
	}
}

// TestMB26FailureOperatorSide pins the operator-side failure postures
// (RAT-B2-F-2/F-4): a provider authority leakage attempt is refused by
// construction (absence-proof on the stored document); an identity
// reassignment attempt — crafting with an already-owned identity — is
// refused typed (M-B2-3 ambiguous identity refusal).
func TestMB26FailureOperatorSide(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the leakage probe craft's declared event
	// reference must resolve; the reassignment craft is refused at identity
	// ownership before event resolution.
	ec := completedAttributedEvent(t, "fa-understanding-event-543")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}

	// RAT-B2-F-2: provider authority leakage attempt — the provider value
	// can only land in Provenance; the Authority surface is scanned for
	// absence.
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-acc-543", Name: "Leakage probe", UnderstandingEvent: "fa-understanding-event-543",
	}))
	if err != nil {
		t.Fatalf("craft leakage probe: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve leakage probe: %v", err)
	}
	m := decodeEngramDocument(t, doc)
	auth, _ := m["Authority"].(map[string]any)
	for k, v := range auth {
		if sv, _ := v.(string); strings.Contains(sv, "provider-lattice") || k == "Provider Identity" {
			t.Fatalf("provider authority leakage in Authority[%q]: %v (RAT-B2-F-2)", k, auth)
		}
	}
	// The replay provenance surface carries no authority field either.
	if _, err := understandingevent.ReplayLoad(openEventProvider(t), "fa-understanding-event-777-missing"); err == nil {
		t.Fatal("replay of unknown identity succeeded")
	}

	// RAT-B2-F-4: identity reassignment attempt — the accepted identity is
	// already owned; a second craft claiming it is refused typed.
	if _, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-acc-543", Name: "Reassignment", UnderstandingEvent: "fa-understanding-event-543",
	})); err == nil || !store.IsET1(err) || !strings.Contains(err.Error(), "already owned") {
		t.Fatalf("identity reassignment succeeded or is untyped: %v (RAT-B2-F-4)", err)
	}
}
