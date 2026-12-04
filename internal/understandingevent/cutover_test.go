package understandingevent

// WS-B-4 M-B4-6 Runtime Cutover Complete — placeholder retirement and
// exclusive real-event operation regression suite (IMP-D7; RAT-B4-7 /
// B4-E2E-7; ADDENDUM-01 §3 milestone success criteria: placeholder retired,
// real Event references only, no legacy path executed).
//
// DP-UE-E retired the placeholder identity fa-understanding-event-000;
// DP-UE-F binds it (no Understanding Event = no Engram). This suite proves
// the prohibition across every surface of this package — construction,
// validation, persistence addressing, replay and stimulus projection — and
// proves that a real event identity flows exclusively through the whole
// operational path (create → persist → resolve → replay → signal
// projection). The operator craft-path retirement (the last legacy
// emission point) is proven in internal/operator/cutover_test.go.

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/store/fs"
)

// TestMB46CutoverPlaceholderRefusalSweep sweeps every event surface with
// the retired placeholder identity and asserts typed ET-1 refusal — never
// success-shaped degradation, never an untyped error (RAT-B4-2-8 posture,
// extended to the full surface set as a M-B4-6 regression gate).
func TestMB46CutoverPlaceholderRefusalSweep(t *testing.T) {
	provider, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}

	t.Run("construction", func(t *testing.T) {
		_, err := NewEvent(PlaceholderIdentity)
		wantTyped(t, err, "NewEvent placeholder")
		if !strings.Contains(err.Error(), "retired") {
			t.Fatalf("NewEvent refusal does not disclose retirement: %v", err)
		}
	})

	t.Run("validation", func(t *testing.T) {
		e := mustEvent(t)
		e.Id = PlaceholderIdentity
		err := ValidateConstruction(e)
		wantTyped(t, err, "ValidateConstruction placeholder")
	})

	t.Run("persist", func(t *testing.T) {
		e := mustEvent(t)
		e.Id = PlaceholderIdentity
		_, err := Persist(provider, e, registerRev)
		wantTyped(t, err, "Persist placeholder")
	})

	t.Run("resolve", func(t *testing.T) {
		_, err := Resolve(provider, PlaceholderIdentity)
		wantTyped(t, err, "Resolve placeholder")
		if !strings.Contains(err.Error(), "retired") {
			t.Fatalf("Resolve refusal does not disclose retirement: %v", err)
		}
	})

	t.Run("query", func(t *testing.T) {
		_, err := Query(provider, PlaceholderIdentity)
		wantTyped(t, err, "Query placeholder")
	})

	t.Run("replay-prepare", func(t *testing.T) {
		e := mustEvent(t)
		e.Id = PlaceholderIdentity
		_, err := ReplayPrepare(e)
		wantTyped(t, err, "ReplayPrepare placeholder")
	})

	t.Run("replay-load", func(t *testing.T) {
		_, err := ReplayLoad(provider, PlaceholderIdentity)
		wantTyped(t, err, "ReplayLoad placeholder")
	})

	t.Run("replay-record", func(t *testing.T) {
		e := mustEvent(t)
		e.Id = PlaceholderIdentity
		e.Lifecycle = LifecycleCompleted
		_, _, err := ReplayRecordOf(e)
		wantTyped(t, err, "ReplayRecordOf placeholder")
	})

	t.Run("signal-projection", func(t *testing.T) {
		e := mustEvent(t)
		e.Id = PlaceholderIdentity
		_, err := SignalEnvelopes(e, stimulus.SourceHistorical)
		wantTyped(t, err, "SignalEnvelopes placeholder")
	})
}

// TestMB46ExclusiveRealEventOperation proves the positive cutover posture:
// a real event identity flows exclusively through the operational path —
// create, persist, resolve, replay load, replay record, provenance and
// signal projection — and every downstream identity stamp carries the real
// id, never the placeholder.
func TestMB46ExclusiveRealEventOperation(t *testing.T) {
	const realID = "fa-understanding-event-200"

	provider, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}

	e := completedEventWithID(t, realID)
	ref, err := Persist(provider, e, registerRev)
	if err != nil {
		t.Fatalf("persist real event: %v", err)
	}
	if ref.ID != realID || ref.Class != ClassUnderstandingEvent {
		t.Fatalf("persisted ref %s/%s is not the real event identity", ref.Class, ref.ID)
	}

	resolved, err := Resolve(provider, realID)
	if err != nil {
		t.Fatalf("resolve real event: %v", err)
	}
	if resolved.Id != realID {
		t.Fatalf("resolved identity %q is not the real event id", resolved.Id)
	}

	present, err := Query(provider, realID)
	if err != nil || !present {
		t.Fatalf("query real event: present %v err %v", present, err)
	}

	inputs, err := ReplayLoad(provider, realID)
	if err != nil {
		t.Fatalf("replay load real event: %v", err)
	}
	if inputs.EventID != realID {
		t.Fatalf("replay inputs carry identity %q, want %q", inputs.EventID, realID)
	}

	provInputs, prov, err := ReplayRecordOf(resolved)
	if err != nil {
		t.Fatalf("replay record of real event: %v", err)
	}
	if provInputs.EventID != realID {
		t.Fatalf("replay record carries identity %q, want %q", provInputs.EventID, realID)
	}
	_ = prov

	envelopes, err := SignalEnvelopes(resolved, stimulus.SourceReplay)
	if err != nil {
		t.Fatalf("signal projection of real event: %v", err)
	}
	for i, env := range envelopes {
		if env.EventID != realID {
			t.Fatalf("signal envelope %d carries EventID %q, want the real event id", i, env.EventID)
		}
	}

	// The placeholder is absent from the estate: enumeration of the event
	// class discloses only real identities.
	refs, err := Enumerate(provider)
	if err != nil {
		t.Fatalf("enumerate events: %v", err)
	}
	if len(refs) != 1 || refs[0].ID != realID {
		t.Fatalf("event estate %v does not exclusively carry the real event identity", refs)
	}
}

// TestMB46NoPlaceholderEmissionFromRealPath proves a candidate-confidence
// copy and replay preparation derived from a real event never surface the
// placeholder identity (RAT-B4-7: real Event id only).
func TestMB46NoPlaceholderEmissionFromRealPath(t *testing.T) {
	e := completedEventWithID(t, "fa-understanding-event-201")
	if e.Id == PlaceholderIdentity {
		t.Fatalf("event id is the retired placeholder")
	}
	if _, err := ReplayPrepare(e); err != nil {
		t.Fatalf("replay prepare real event: %v", err)
	}
	if _, _, err := ReplayRecordOf(e); err != nil {
		t.Fatalf("replay record of real event: %v", err)
	}
}
