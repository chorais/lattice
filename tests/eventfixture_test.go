package tests

// FF-4 typed-refusal estate support (WS-B-5 M-B5-6 disposition): the engram
// craft's declared Understanding Event reference must resolve in the
// session's estate, so the integration estates persist the producing event
// through its own event layer before crafting. The helper mirrors the
// operator package's completedAttributedEvent construction — full DP-ID-E
// attribution plus the understanding provider, determinism profile,
// reasoning goal, understanding strategy, provenance, input state reference
// and replay metadata carriages — and persists the completed event into the
// session's store (the Event copy is authoritative; the Engram copy is
// consumptive; PI-1: provenance is carried, never invented).

import (
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/understandingevent"
)

// persistUnderstandingEvent assembles and persists one completed
// Understanding Event into the session's estate. Optional modifiers run
// before completion (e.g. confidence or lens-chain carriage, which
// guardMutable refuses post-completion).
func persistUnderstandingEvent(t *testing.T, s *operator.Session, id string, mods ...func(gen.UnderstandingEvent) (gen.UnderstandingEvent, error)) {
	t.Helper()
	e, err := understandingevent.NewEvent(id)
	if err != nil {
		t.Fatalf("new event %s: %v", id, err)
	}
	e, err = understandingevent.WithAttribution(e, understandingevent.Attribution{
		RequestedBy: "requested-by-principal",
		ExecutedBy:  "understanding-runtime",
		ReviewedBy:  "governance-review",
		ApprovedBy:  "owning-system",
	})
	if err != nil {
		t.Fatalf("attribution %s: %v", id, err)
	}
	e, err = understandingevent.WithUnderstandingProvider(e, map[string]any{"provider": "test-provider", "model-version": "1.0.0"})
	if err != nil {
		t.Fatalf("provider %s: %v", id, err)
	}
	e, err = understandingevent.WithDeterminismProfile(e, map[string]any{"profile": "deterministic-lens-chain"})
	if err != nil {
		t.Fatalf("determinism profile %s: %v", id, err)
	}
	e, err = understandingevent.WithReasoningGoal(e, map[string]any{"goal": "realise understanding capability", "version": "1.0.0"})
	if err != nil {
		t.Fatalf("reasoning goal %s: %v", id, err)
	}
	e, err = understandingevent.WithUnderstandingStrategy(e, map[string]any{"strategy": "specification-consumption", "version": "1.0.0"})
	if err != nil {
		t.Fatalf("understanding strategy %s: %v", id, err)
	}
	e, err = understandingevent.WithProvenance(e, map[string]any{"class": "System Initiated"})
	if err != nil {
		t.Fatalf("provenance %s: %v", id, err)
	}
	e, err = understandingevent.WithInputStateReference(e, "register-baseline-14")
	if err != nil {
		t.Fatalf("input state reference %s: %v", id, err)
	}
	e, err = understandingevent.WithReplayMetadataNonEmpty(e, map[string]any{"regime": "cand-0126"})
	if err != nil {
		t.Fatalf("replay metadata %s: %v", id, err)
	}
	for i, mod := range mods {
		e, err = mod(e)
		if err != nil {
			t.Fatalf("event %s modifier %d: %v", id, i, err)
		}
	}
	ec, err := understandingevent.Complete(e)
	if err != nil {
		t.Fatalf("complete event %s: %v", id, err)
	}
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist event %s: %v", id, err)
	}
}
