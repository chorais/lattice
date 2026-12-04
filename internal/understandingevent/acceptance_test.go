package understandingevent

import (
	"reflect"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// WS-B-2 M-B2-6 acceptance estate (event half). ADDENDUM-05: this
// milestone introduces no new implementation capability — it proves that
// M-B2-1..M-B2-5 operate together as a single coherent runtime
// capability. Event half: the nominal Understanding trace
// Invocation → Event → Replay (RAT-B2-E2E-1) with identity, attribution
// and provenance preserved end-to-end, plus the event-side dark and
// failure postures (RAT-B2-D-1..3, RAT-B2-F-1/F-3).

// TestMB26E2ENominalUnderstandingTrace (RAT-B2-E2E-1): one completed
// Understanding Event carried through the full chain — construction
// (invocation) → completion → persistence → resolution → replay
// preparation → reconstruction — with identity, attribution and
// provenance preserved at every hop, and the acceptance checklist
// asserted against the live chain.
func TestMB26E2ENominalUnderstandingTrace(t *testing.T) {
	h := openPersistenceHarness(t, "filesystem")
	// Invocation: a completed event carrying declared identity (M-B2-1),
	// full DP-ID-E attribution (M-B2-2), driving perspective, lens chain,
	// provider and determinism provenance (M-B2-4).
	const id = "fa-understanding-event-530"
	ec := provenanceEvent(t, id)
	if _, err := Persist(h.primary, ec, registerRev); err != nil {
		t.Fatalf("persist: %v", err)
	}

	// Resolution: identity, attribution and provenance survive
	// persistence.
	resolved, err := Resolve(h.primary, id)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if resolved.Id != id {
		t.Fatalf("identity not preserved through persistence: %q", resolved.Id)
	}
	if !reflect.DeepEqual(resolved.Attribution, fullAttribution.Record()) {
		t.Fatalf("attribution not preserved through persistence: %v", resolved.Attribution)
	}
	if resolved.Lifecycle != "Completed" {
		t.Fatalf("lifecycle = %q, want Completed", resolved.Lifecycle)
	}
	// Driving perspective preserved through persistence.
	if resolved.DrivingPerspective == nil || resolved.DrivingPerspective.Identifier != "fa-perspective-driver" {
		t.Fatalf("perspective provenance lost through persistence (AC-B2-6): %v", resolved.DrivingPerspective)
	}

	// Replay: attribution, provenance and deterministic context complete.
	inputs, err := ReplayLoad(h.primary, id)
	if err != nil {
		t.Fatalf("replay load: %v", err)
	}
	prepared, err := ReplayPrepare(ec)
	if err != nil {
		t.Fatalf("replay prepare: %v", err)
	}
	ctx, err := Reconstruct(prepared)
	if err != nil {
		t.Fatalf("reconstruct: %v", err)
	}

	// Checklist — Identity: survives persistence and replay, immutable.
	if inputs.EventID != id || ctx.LensChain == nil {
		t.Fatal("replay identity or deterministic context incomplete (AC-B2-6)")
	}
	// Checklist — Attribution: the recorded DP-ID-E set end-to-end.
	if !reflect.DeepEqual(inputs.Attribution.Record(), fullAttribution.Record()) {
		t.Fatalf("replay attribution diverged (AC-B2-6): %v", inputs.Attribution.Record())
	}
	// Checklist — Provenance: perspective, lens, provider, determinism.
	if inputs.DrivingPerspective == nil || inputs.DrivingPerspective.Identifier != "fa-perspective-driver" {
		t.Fatalf("perspective provenance lost (AC-B2-6): %v", inputs.DrivingPerspective)
	}
	if len(inputs.LensChain) != len(fullLensChain) {
		t.Fatalf("lens provenance lost (AC-B2-6): %d entries", len(inputs.LensChain))
	}
	if len(inputs.UnderstandingProvider) == 0 || len(inputs.DeterminismProfile) == 0 {
		t.Fatal("provider or determinism provenance lost (AC-B2-3/AC-B2-4)")
	}
	// Checklist — Replay: confidence carriage complete (present remains
	// present, value unchanged).
	if !inputs.ConfidencePresent || inputs.UnderstandingConfidence != "0.86" {
		t.Fatalf("confidence carriage diverged (AC-B2-6): present=%v %q", inputs.ConfidencePresent, inputs.UnderstandingConfidence)
	}
	// Checklist — Replay: deterministic context complete — the lens chain
	// reconstructs with verified contiguous ordering.
	if len(ctx.LensChain) != len(fullLensChain) {
		t.Fatal("deterministic context incomplete (AC-B2-6)")
	}
}

// TestMB26DarkPathsEventSide pins the event-side dark postures
// (RAT-B2-D-1..3): missing identity, missing attribution and missing
// provider carriage are all refused before any execution reaches
// persistence.
func TestMB26DarkPathsEventSide(t *testing.T) {
	// RAT-B2-D-1: identity missing → execution refused (typed).
	missing := mustEvent(t)
	missing.Id = ""
	if err := ValidateConstruction(missing); err == nil || !store.IsET1(err) {
		t.Fatalf("construction without identity succeeded or is untyped: %v (RAT-B2-D-1)", err)
	}
	if _, err := NewEvent(""); err == nil || !store.IsET1(err) {
		t.Fatalf("event creation without identity succeeded or is untyped: %v (RAT-B2-D-1)", err)
	}

	// RAT-B2-D-2: attribution missing → execution refused (typed).
	unattributed := mustEvent(t)
	unattributed.Attribution = nil
	if err := ValidateConstruction(unattributed); err == nil || !store.IsET1(err) {
		t.Fatalf("construction without attribution succeeded or is untyped: %v (RAT-B2-D-2)", err)
	}

	// RAT-B2-D-3: provider missing → failure explicit (typed).
	unprovenanced := mustEvent(t)
	unprovenanced.UnderstandingProvider = nil
	if err := ValidateConstruction(unprovenanced); err == nil || !store.IsET1(err) {
		t.Fatalf("construction without provider succeeded or is untyped: %v (RAT-B2-D-3)", err)
	}
}

// TestMB26FailureEventSide pins the event-side failure postures
// (RAT-B2-F-1/F-3): replay after corruption fails explicitly; an
// attribution mutation attempt on a completed event is refused.
func TestMB26FailureEventSide(t *testing.T) {
	h := openPersistenceHarness(t, "filesystem")
	const id = "fa-understanding-event-531"
	ec := provenanceEvent(t, id)
	if _, err := Persist(h.primary, ec, registerRev); err != nil {
		t.Fatalf("persist: %v", err)
	}

	// RAT-B2-F-1: replay after corruption fails explicitly — the recorded
	// chain is the only acceptable carriage; a corrupted stage aborts
	// reconstruction rather than replaying silently.
	corrupted := provenanceEvent(t, "fa-understanding-event-532")
	corrupted.LensChain[0]["position"] = 7
	prepared, err := ReplayPrepare(corrupted)
	if err != nil {
		t.Fatalf("replay prepare corrupted chain: %v", err)
	}
	if _, err := Reconstruct(prepared); err == nil || !store.IsET1(err) {
		t.Fatalf("replay after corruption succeeded or is untyped: %v (RAT-B2-F-1)", err)
	}

	// RAT-B2-F-3: attribution mutation attempt refused (PI-4).
	if _, err := WithAttribution(ec, fullAttribution); err == nil || !store.IsET1(err) {
		t.Fatalf("attribution mutation attempt succeeded or is untyped: %v (RAT-B2-F-3)", err)
	}
}
