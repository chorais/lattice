// Replay-foundation tests for the FA-UNDERSTANDING-EVENT contract
// realisation (ECOS-F:15 WS-B-4, milestone M-B4-5 "Replay Complete",
// deliverable WS-B-4-IMP-D6 / WS-B-4-D6;
// AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-ADDENDUM-01).
//
// RAT-B4-6 Event Replay Foundation / B4-E2E-6 Replay Foundation: resolve a
// historical Event, reconstruct inputs, and verify the replay contract is
// complete — perspective, lens chain, flow types, confidence and signals
// recoverable from the record alone, without full replay execution (WS-D).
// Provider parity (filesystem · SQLite · PostgreSQL) is exercised for every
// load path, and the DP-R3 gate (the replay record is the completed Event)
// is proven negatively across the non-completed lifecycle states.
package understandingevent

import (
	"reflect"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/stimulus"

	"github.com/chorais/lattice/internal/store"
)

// Fixture identities for the non-completed replay-refusal records. These are
// persisted records (the M-B4-4 boundary applies only post-completion), used
// to prove ReplayLoad refuses every lifecycle outside Completed.
const (
	testEventIDReplayCreated   = "fa-understanding-event-107"
	testEventIDReplayExecuting = "fa-understanding-event-108"
	testEventIDReplayFailed    = "fa-understanding-event-109"
)

// completedEventWithID assembles and completes a fully-constructed event
// under the given identity.
func completedEventWithID(t *testing.T, id string) gen.UnderstandingEvent {
	t.Helper()
	e := mustEvent(t)
	e.Id = id
	ec, err := Complete(e)
	if err != nil {
		t.Fatalf("complete event %s: %v", id, err)
	}
	return ec
}

// persistedLifecycleEvent assembles, lifecycle-moves and persists an event
// that never completes (a legal pre-boundary record).
func persistedLifecycleEvent(t *testing.T, provider store.Store, id, state string) {
	t.Helper()
	e := mustEvent(t)
	e.Id = id
	e, err := WithLifecycle(e, state)
	if err != nil {
		t.Fatalf("move %s to %s: %v", id, state, err)
	}
	if _, err := Persist(provider, e, registerRev); err != nil {
		t.Fatalf("persist %s event %s: %v", state, id, err)
	}
}

// TestMB45ReplayOutcomeVocabulary pins the closed RO-1..RO-5 replay outcome
// set (DG-10 disposition §13): declared order, membership, and no fabrication
// of unclassified outcomes.
func TestMB45ReplayOutcomeVocabulary(t *testing.T) {
	want := []string{"Reproduced", "Equivalent", "Diverged", "Failed", "Escalated"}
	got := ReplayOutcomes()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("replay outcomes = %v, want %v", got, want)
	}
	for _, outcome := range want {
		if !IsReplayOutcome(outcome) {
			t.Fatalf("declared outcome %q not a member", outcome)
		}
	}
	for _, unknown := range []string{"", "Perfect", "reproduced", "Equivalent "} {
		if IsReplayOutcome(unknown) {
			t.Fatalf("non-member %q accepted into the closed outcome set", unknown)
		}
	}
}

// runMB45ReplaySuite executes the M-B4-5 replay-foundation suite against one
// certified provider.
func runMB45ReplaySuite(t *testing.T, h persistenceHarness) {
	t.Helper()

	// Fixtures: completed Present-confidence and Absent-confidence records,
	// plus pre-boundary records in Created / Executing / Failed states.
	ec1 := completedEventWithID(t, testEventIDCompleted)
	ec2 := func(t *testing.T) gen.UnderstandingEvent {
		t.Helper()
		e := absentConfidenceEvent(t, testEventIDCompletedAbsent)
		ec, err := Complete(e)
		if err != nil {
			t.Fatalf("complete absent-confidence event: %v", err)
		}
		return ec
	}(t)
	for _, e := range []gen.UnderstandingEvent{ec1, ec2} {
		if _, err := Persist(h.primary, e, registerRev); err != nil {
			t.Fatalf("persist completed event %s: %v", e.Id, err)
		}
	}
	persistedLifecycleEvent(t, h.primary, testEventIDReplayCreated, LifecycleCreated)
	persistedLifecycleEvent(t, h.primary, testEventIDReplayExecuting, LifecycleExecuting)
	persistedLifecycleEvent(t, h.primary, testEventIDReplayFailed, LifecycleFailed)

	before, err := Enumerate(h.primary)
	if err != nil {
		t.Fatalf("enumerate before replay loads: %v", err)
	}

	t.Run("RAT-B4-6 Replay Load Completeness", func(t *testing.T) {
		inputs, err := ReplayLoad(h.primary, testEventIDCompleted)
		if err != nil {
			t.Fatalf("replay load: %v", err)
		}
		if inputs.EventID != testEventIDCompleted || inputs.Lifecycle != LifecycleCompleted {
			t.Fatalf("replay anchor identity/lifecycle = %s/%s", inputs.EventID, inputs.Lifecycle)
		}
		// RAT-B4-6: perspective, lens chain, flow type, confidence and
		// signals recoverable (B4-E2E-6 replay contract complete).
		if !reflect.DeepEqual(inputs.DrivingPerspective, ec1.DrivingPerspective) {
			t.Fatalf("perspective not recoverable: %+v", inputs.DrivingPerspective)
		}
		if !reflect.DeepEqual(normChain(inputs.LensChain), normChain(chainOf(ec1.LensChain))) {
			t.Fatalf("lens chain not recoverable: %+v", inputs.LensChain)
		}
		if len(inputs.LensChain) != 2 {
			t.Fatalf("lens chain length = %d, want 2", len(inputs.LensChain))
		}
		if inputs.LensChain[0].FlowType != "Serial" || inputs.LensChain[1].FlowType != "Hybrid" {
			t.Fatalf("flow types not recoverable: %s, %s", inputs.LensChain[0].FlowType, inputs.LensChain[1].FlowType)
		}
		if !inputs.ConfidencePresent || inputs.UnderstandingConfidence != "0.86" {
			t.Fatalf("confidence not recoverable: present=%v value=%q", inputs.ConfidencePresent, inputs.UnderstandingConfidence)
		}
		if !signalCarriageEqual(inputs.SignalCarriage, ec1.SignalCarriage) {
			t.Fatal("signal carriage not recoverable")
		}
		if inputs.Attribution != fullAttribution {
			t.Fatalf("attribution not recoverable: %+v", inputs.Attribution)
		}
	})

	t.Run("Absent confidence replays as Absent", func(t *testing.T) {
		inputs, err := ReplayLoad(h.primary, testEventIDCompletedAbsent)
		if err != nil {
			t.Fatalf("replay load: %v", err)
		}
		if inputs.ConfidencePresent {
			t.Fatal("replay inferred confidence for an absent-confidence record (ACM-5)")
		}
	})

	t.Run("DP-R3 gate: non-completed records refused", func(t *testing.T) {
		for _, id := range []string{testEventIDReplayCreated, testEventIDReplayExecuting, testEventIDReplayFailed} {
			_, err := ReplayLoad(h.primary, id)
			wantTyped(t, err, "replay load of non-completed "+id)
		}
	})

	t.Run("unknown identity refused", func(t *testing.T) {
		// A not-found replay record is a typed ET-2 retrieval failure —
		// fail-closed, never a success-shaped degradation.
		_, err := ReplayLoad(h.primary, "fa-understanding-event-999")
		if err == nil || (!store.IsET1(err) && !store.IsET2(err)) {
			t.Fatalf("replay load unknown identity = %v, want typed refusal", err)
		}
	})

	t.Run("ReplayLoad never mutates history", func(t *testing.T) {
		if _, err := ReplayLoad(h.primary, testEventIDCompleted); err != nil {
			t.Fatalf("replay load: %v", err)
		}
		after, err := Enumerate(h.primary)
		if err != nil {
			t.Fatalf("enumerate after replay loads: %v", err)
		}
		if len(after) != len(before) {
			t.Fatalf("replay load changed the record estate: %d -> %d refs", len(before), len(after))
		}
	})

	t.Run("B4-E2E-6 reconstruction and provenance", func(t *testing.T) {
		inputs, err := ReplayLoad(h.primary, testEventIDCompleted)
		if err != nil {
			t.Fatalf("replay load: %v", err)
		}

		ctx, err := Reconstruct(inputs)
		if err != nil {
			t.Fatalf("reconstruct: %v", err)
		}
		if !reflect.DeepEqual(normChain(ctx.LensChain), normChain(inputs.LensChain)) {
			t.Fatal("reconstructed lens chain diverges from the record")
		}
		if !reflect.DeepEqual(normMap(ctx.Provider), normMap(inputs.UnderstandingProvider)) {
			t.Fatal("reconstructed provider surface diverges from the record")
		}
		if !reflect.DeepEqual(ctx.Inputs, inputs) {
			t.Fatal("reconstruction altered the recorded inputs")
		}

		prov := ReplayProvenanceOf(inputs)
		if prov.EventID != testEventIDCompleted || prov.Lifecycle != LifecycleCompleted {
			t.Fatalf("provenance identity/lifecycle = %s/%s", prov.EventID, prov.Lifecycle)
		}
		if !reflect.DeepEqual(prov.FlowTypes, []string{"Serial", "Hybrid"}) {
			t.Fatalf("provenance flow types = %v", prov.FlowTypes)
		}
		if prov.SignalSource != stimulus.SourceHistorical {
			t.Fatalf("recorded signal lineage source = %q, want Historical Observation", prov.SignalSource)
		}
		if prov.ReplayOutcome != "" {
			t.Fatalf("provenance fabricated a replay outcome: %q", prov.ReplayOutcome)
		}
		if !prov.ConfidencePresent || prov.UnderstandingConfidence != "0.86" {
			t.Fatalf("provenance confidence = present=%v value=%q", prov.ConfidencePresent, prov.UnderstandingConfidence)
		}
		if !reflect.DeepEqual(normMap(prov.DeterminismProfile), normMap(inputs.DeterminismProfile)) {
			t.Fatal("provenance determinism profile diverges from the record")
		}

		// Construction-time vs reloaded provenance: identical.
		ctInputs, ctProv, err := ReplayRecordOf(ec1)
		if err != nil {
			t.Fatalf("replay record of construction-time event: %v", err)
		}
		if !reflect.DeepEqual(ctInputs, inputs) || !reflect.DeepEqual(ctProv, prov) {
			t.Fatal("replay anchor or provenance lost information across persistence")
		}
	})
}

// TestMB45ReplayFoundationProviderEquivalence runs the M-B4-5 suite against
// each certified provider.
func TestMB45ReplayFoundationProviderEquivalence(t *testing.T) {
	for _, name := range []string{"filesystem", "sqlite", "postgres"} {
		name := name
		t.Run(name, func(t *testing.T) {
			runMB45ReplaySuite(t, openPersistenceHarness(t, name))
		})
	}
}

// TestMB45ReconstructRefusals proves the reconstruction surface fail-closed:
// non-completed inputs, empty identity and broken stage ordering are typed
// refusals (DP-R3/DP-R4).
func TestMB45ReconstructRefusals(t *testing.T) {
	t.Run("non-completed lifecycle refused", func(t *testing.T) {
		for _, state := range []string{LifecycleCreated, LifecycleExecuting, LifecycleFailed, LifecycleSuperseded, LifecycleArchived, LifecycleRetired} {
			inputs := ReplayInputs{EventID: testEventID, Lifecycle: state}
			_, err := Reconstruct(inputs)
			wantTyped(t, err, "reconstruct from "+state)
		}
	})

	t.Run("empty identity refused", func(t *testing.T) {
		_, err := Reconstruct(ReplayInputs{Lifecycle: LifecycleCompleted})
		wantTyped(t, err, "reconstruct without identity")
	})

	t.Run("broken stage ordering refused", func(t *testing.T) {
		for _, chain := range [][]LensEntry{
			{{Lens: "a", Version: "1.0.0", Position: 1}},
			{{Lens: "a", Version: "1.0.0", Position: 0}, {Lens: "b", Version: "1.0.0", Position: 2}},
			{{Lens: "b", Version: "1.0.0", Position: 1}, {Lens: "a", Version: "1.0.0", Position: 0}},
		} {
			inputs := ReplayInputs{EventID: testEventID, Lifecycle: LifecycleCompleted, LensChain: chain}
			_, err := Reconstruct(inputs)
			wantTyped(t, err, "reconstruct with non-contiguous stage ordering")
		}
	})

	t.Run("contiguous ordering accepted", func(t *testing.T) {
		inputs := ReplayInputs{
			EventID:   testEventID,
			Lifecycle: LifecycleCompleted,
			LensChain: []LensEntry{
				{Lens: "governance-lens", Version: "1.0.0", Position: 0, FlowType: "Serial"},
				{Lens: "certification-lens", Version: "2.1.0", Position: 1, CompositionMode: "compound", FlowType: "Hybrid"},
			},
			UnderstandingProvider: map[string]any{"provider": "test-provider"},
		}
		ctx, err := Reconstruct(inputs)
		if err != nil {
			t.Fatalf("reconstruct: %v", err)
		}
		if len(ctx.LensChain) != 2 || ctx.LensChain[0].Lens != "governance-lens" {
			t.Fatalf("reconstructed chain = %+v", ctx.LensChain)
		}
	})
}
