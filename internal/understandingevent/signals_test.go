package understandingevent

import (
	"context"
	"reflect"
	"testing"
	"time"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/store"
)

const testEventIDSignalledAbsent = "fa-understanding-event-103"
const testEventIDZeroConfidenceSignalled = "fa-understanding-event-104"

// signalFixtureCarriage exercises the full optional key set of DP-UE-C
// carriage plus an untyped record: carriage passes through uninterpreted and
// no routing type is ever inferred.
func signalFixtureCarriage() []map[string]any {
	return []map[string]any{
		{
			"signal-id":       "sig-100-1",
			"signal-type":     stimulus.SignalUnderstandingCompleted,
			"signal-category": stimulus.CategoryLifecycle,
			"magnitude":       "high",
			"timestamp":       "2026-12-04T00:00:00Z",
			"note":            "understanding completed",
		},
		{
			"signal-id":       "sig-100-2",
			"signal-type":     stimulus.SignalReplayRequested,
			"signal-category": stimulus.CategoryRuntime,
			"timestamp":       "2026-12-04T00:00:01Z",
		},
		{"note": "untyped carriage record — routing label optional (DP-UE-C)"},
	}
}

// mustSignalledEvent is a fully-constructed event carrying the full signal
// fixture carriage.
func mustSignalledEvent(t *testing.T, id string) gen.UnderstandingEvent {
	t.Helper()
	e := mustEvent(t)
	e.Id = id
	e, err := WithSignalCarriage(e, signalFixtureCarriage())
	if err != nil {
		t.Fatalf("signal carriage: %v", err)
	}
	if err := ValidateConstruction(e); err != nil {
		t.Fatalf("signalled event fails construction floor: %v", err)
	}
	return e
}

// runRATB43Suite executes the M-B4-3 provider suite (RAT-B4-3-1/2/3/6/7/8/9/10
// plus the persistence halves of RAT-B4-3-12 and RAT-B4-3-18 and RAT-B4-3-20)
// against one certified provider.
func runRATB43Suite(t *testing.T, h persistenceHarness) {
	t.Helper()

	e1 := mustSignalledEvent(t, testEventID)
	e2 := absentConfidenceEvent(t, testEventIDSignalledAbsent)
	e3 := mustSignalledEvent(t, testEventIDZeroConfidenceSignalled)
	e3, err := WithUnderstandingConfidence(e3, "0.0")
	if err != nil {
		t.Fatalf("zero confidence carriage: %v", err)
	}

	ref1, err := Persist(h.primary, e1, registerRev)
	if err != nil {
		t.Fatalf("persist signalled event: %v", err)
	}
	if _, err := Persist(h.primary, e2, registerRev); err != nil {
		t.Fatalf("persist absent-confidence event: %v", err)
	}
	if _, err := Persist(h.primary, e3, registerRev); err != nil {
		t.Fatalf("persist zero-confidence event: %v", err)
	}
	fixtureIDs := map[string]bool{
		testEventID:                        true,
		testEventIDSignalledAbsent:         true,
		testEventIDZeroConfidenceSignalled: true,
	}
	if ref1.ID != testEventID {
		t.Fatalf("persisted identity = %s, want %s", ref1.ID, testEventID)
	}

	resolve := func(t *testing.T, id string) gen.UnderstandingEvent {
		t.Helper()
		reloaded := h.reload(t)
		got, err := Resolve(reloaded, id)
		if err != nil {
			t.Fatalf("resolve %s from reloaded provider: %v", id, err)
		}
		return got
	}

	t.Run("RAT-B4-3-1 Signal field persists correctly", func(t *testing.T) {
		got := resolve(t, testEventID)
		if len(got.SignalCarriage) != 3 {
			t.Fatalf("persisted signal carriage = %d entries, want 3", len(got.SignalCarriage))
		}
		if !signalCarriageEqual(signalFixtureCarriage(), got.SignalCarriage) {
			t.Fatalf("signal lineage changed across persistence: %+v vs %+v", signalFixtureCarriage(), got.SignalCarriage)
		}
	})

	t.Run("RAT-B4-3-2 Signal field reloads correctly", func(t *testing.T) {
		got := resolve(t, testEventID)
		envelopes, err := SignalEnvelopes(got, stimulus.SourceHistorical)
		if err != nil {
			t.Fatalf("project reloaded carriage: %v", err)
		}
		if len(envelopes) != 3 {
			t.Fatalf("projected envelopes = %d, want 3", len(envelopes))
		}
		first := envelopes[0]
		if first.SignalID != "sig-100-1" || first.SignalType != stimulus.SignalUnderstandingCompleted ||
			first.SignalCategory != stimulus.CategoryLifecycle || first.Magnitude != "high" {
			t.Fatalf("carried envelope fields not projected: %+v", first)
		}
		if !first.Timestamp.Equal(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)) {
			t.Fatalf("carried timestamp = %v, want RFC3339 parse", first.Timestamp)
		}
		if first.EventID != testEventID || first.Source != stimulus.SourceHistorical {
			t.Fatalf("lineage anchor = %s/%s, want %s/Historical", first.EventID, first.Source, testEventID)
		}
		if first.RequestedBy != fullAttribution.RequestedBy || first.ExecutedBy != fullAttribution.ExecutedBy {
			t.Fatalf("attribution not carried on emission: %+v", first)
		}
		if !reflect.DeepEqual(first.Metadata["carriage"], signalFixtureCarriage()[0]) {
			t.Fatalf("carriage record not preserved verbatim: %+v", first.Metadata["carriage"])
		}
		if first.Metadata["carriage-position"] != 0 {
			t.Fatalf("carriage position = %v, want 0", first.Metadata["carriage-position"])
		}
		// Untyped record: the routing type is never inferred (DP-UE-C).
		if envelopes[2].SignalType != "" || envelopes[2].SignalID != "" {
			t.Fatalf("untyped carriage record inferred identity: %+v", envelopes[2])
		}
	})

	t.Run("RAT-B4-3-3 Signal field replay-prepares correctly", func(t *testing.T) {
		got := resolve(t, testEventID)
		inputs, err := ReplayPrepare(got)
		if err != nil {
			t.Fatalf("replay prepare: %v", err)
		}
		if !signalCarriageEqual(signalFixtureCarriage(), inputs.SignalCarriage) {
			t.Fatalf("replay signal carriage changed: %+v", inputs.SignalCarriage)
		}
		historical, err := SignalEnvelopes(got, stimulus.SourceHistorical)
		if err != nil {
			t.Fatalf("historical projection: %v", err)
		}
		replay, err := SignalEnvelopes(got, stimulus.SourceReplay)
		if err != nil {
			t.Fatalf("replay projection: %v", err)
		}
		for i := range historical {
			replay[i].Source = historical[i].Source
			if !reflect.DeepEqual(replay[i], historical[i]) {
				t.Fatalf("replay projection diverges from historical beyond source: %+v vs %+v", replay[i], historical[i])
			}
		}
	})

	t.Run("RAT-B4-3-6 Understanding Confidence persists", func(t *testing.T) {
		got := resolve(t, testEventID)
		carriage := ConfidenceOf(got)
		if !carriage.Present() {
			t.Fatalf("carried confidence lost across persistence (ACM-2)")
		}
		if value, ok := carriage.Value(); !ok || value != "0.86" {
			t.Fatalf("confidence carriage = %q/%v, want 0.86/present", value, ok)
		}
		if CandidateConfidenceCopy(got) == nil {
			t.Fatalf("candidate confidence not derivable from persisted event (DP-UE-D=C)")
		}
	})

	t.Run("RAT-B4-3-7 Understanding Confidence absent state persists", func(t *testing.T) {
		got := resolve(t, testEventIDSignalledAbsent)
		carriage := ConfidenceOf(got)
		if carriage.Present() {
			t.Fatalf("absent confidence fabricated across persistence (ACM-3)")
		}
		if value, ok := carriage.Value(); ok || value != "" {
			t.Fatalf("absent carriage returned a value: %q/%v (ACM-4)", value, ok)
		}
		if _, err := carriage.RequireValue(); err == nil || !store.IsET1(err) {
			t.Fatalf("RequireValue on absent carriage = %v, want ET-1 typed refusal (ACM-3)", err)
		}
		if CandidateConfidenceCopy(got) != nil {
			t.Fatalf("absent confidence derived as carried (ACM-3/ACM-5)")
		}
	})

	t.Run("RAT-B4-3-8 0.0 remains distinct from Absent", func(t *testing.T) {
		zero := resolve(t, testEventIDZeroConfidenceSignalled)
		carriage := ConfidenceOf(zero)
		if !carriage.Present() {
			t.Fatalf("0.0 collapsed to Absent across persistence (ACM-4)")
		}
		if value, ok := carriage.Value(); !ok || value != "0.0" {
			t.Fatalf("zero carriage = %q/%v, want 0.0/present (ACM-4)", value, ok)
		}
		absent := resolve(t, testEventIDSignalledAbsent)
		if ConfidenceOf(absent).Present() {
			t.Fatalf("absent collapsed to 0.0 across persistence (ACM-4)")
		}
	})

	t.Run("RAT-B4-3-9 Event remains authoritative copy", func(t *testing.T) {
		got := resolve(t, testEventID)
		copyPtr := CandidateConfidenceCopy(got)
		if copyPtr == nil || copyPtr == got.UnderstandingConfidence {
			t.Fatalf("candidate copy aliases the event copy (DP-UE-D=C): %v", copyPtr)
		}
		*copyPtr = "mutated"
		if value, ok := ConfidenceOf(got).Value(); !ok || value != "0.86" {
			t.Fatalf("candidate copy mutation reached the authoritative event copy (DP-UE-D=C): %q", value)
		}
	})

	t.Run("RAT-B4-3-10 Replay reproduces signal and confidence state exactly", func(t *testing.T) {
		before, err := ReplayPrepare(e1)
		if err != nil {
			t.Fatalf("replay prepare construction-time event: %v", err)
		}
		after, err := ReplayPrepare(resolve(t, testEventID))
		if err != nil {
			t.Fatalf("replay prepare reloaded event: %v", err)
		}
		if !replayInputsEqual(before, after) {
			t.Fatalf("replay lost signal or confidence state: %+v vs %+v", before, after)
		}
		// Absent confidence replays as absent, never inferred (ACM-5).
		beforeAbsent, err := ReplayPrepare(e2)
		if err != nil {
			t.Fatalf("replay prepare absent construction-time event: %v", err)
		}
		afterAbsent, err := ReplayPrepare(resolve(t, testEventIDSignalledAbsent))
		if err != nil {
			t.Fatalf("replay prepare absent reloaded event: %v", err)
		}
		if !replayInputsEqual(beforeAbsent, afterAbsent) {
			t.Fatalf("absent-confidence replay diverged: %+v vs %+v", beforeAbsent, afterAbsent)
		}
	})

	t.Run("RAT-B4-3-12 Cancellation leaves persisted records unchanged", func(t *testing.T) {
		got := resolve(t, testEventID)
		envelopes, err := SignalEnvelopes(got, stimulus.SourceHistorical)
		if err != nil {
			t.Fatalf("project carriage: %v", err)
		}
		d := stimulus.NewDispatcher(stimulus.WithDeliveryMode(stimulus.DeliverySerial))
		var invoked int
		if err := d.Register(stimulus.SignalUnderstandingCompleted, stimulus.HandlerFunc(func(ctx context.Context, s stimulus.SignalEnvelope) error {
			invoked++
			return nil
		})); err != nil {
			t.Fatalf("register: %v", err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		outcomes, err := d.Dispatch(ctx, envelopes)
		if err != nil {
			t.Fatalf("cancelled dispatch must report outcomes, not fail: %v", err)
		}
		for i, o := range outcomes {
			if o.Delivered {
				t.Fatalf("outcome %d delivered under cancelled context (CXL-1): %+v", i, o)
			}
			if !o.Unrouted && !store.IsET1(o.Err) {
				t.Fatalf("outcome %d = %+v, want typed cancellation or explicit unrouted (CXL-1/CONC-2)", i, o)
			}
		}
		if invoked != 0 {
			t.Fatalf("handlers invoked under cancelled context (CXL-1)")
		}
		// CXL-2/CXL-3: cancellation does not invalidate already-persisted
		// events or mutate historical records.
		reread := resolve(t, testEventID)
		if !signalCarriageEqual(signalFixtureCarriage(), reread.SignalCarriage) {
			t.Fatalf("cancelled dispatch mutated persisted carriage (CXL-2)")
		}
		if value, ok := ConfidenceOf(reread).Value(); !ok || value != "0.86" {
			t.Fatalf("cancelled dispatch mutated persisted confidence (CXL-2): %q/%v", value, ok)
		}
	})

	t.Run("RAT-B4-3-18 Loss tolerance", func(t *testing.T) {
		got := resolve(t, testEventID)
		envelopes, err := SignalEnvelopes(got, stimulus.SourceHistorical)
		if err != nil {
			t.Fatalf("project carriage: %v", err)
		}
		d := stimulus.NewDispatcher(stimulus.WithDeliveryMode(stimulus.DeliverySerial))
		if err := d.Register(stimulus.SignalUnderstandingCompleted, stimulus.HandlerFunc(func(ctx context.Context, s stimulus.SignalEnvelope) error {
			return nil
		})); err != nil {
			t.Fatalf("register: %v", err)
		}
		// Duplicate delivery, then delayed re-delivery of the same envelopes.
		for range 2 {
			if _, err := d.Dispatch(context.Background(), envelopes); err != nil {
				t.Fatalf("duplicate dispatch: %v", err)
			}
		}
		reread := resolve(t, testEventID)
		if !signalCarriageEqual(signalFixtureCarriage(), reread.SignalCarriage) {
			t.Fatalf("duplicate/delayed delivery altered signal carriage (IA-06 §9.3)")
		}
		if value, ok := ConfidenceOf(reread).Value(); !ok || value != "0.86" {
			t.Fatalf("duplicate/delayed delivery altered confidence (IA-06 §9.3): %q/%v", value, ok)
		}
		// Duplicated stimulus must not create duplicate runtime artefacts.
		refs, err := Enumerate(h.primary)
		if err != nil {
			t.Fatalf("enumerate after duplicates: %v", err)
		}
		seen := map[string]bool{}
		for _, ref := range refs {
			seen[ref.ID] = true
		}
		if !reflect.DeepEqual(seen, fixtureIDs) {
			t.Fatalf("duplicate/delayed delivery created runtime artefacts: %v", seen)
		}
	})

	t.Run("RAT-B4-3-20 Observation-only surface", func(t *testing.T) {
		before, err := Enumerate(h.primary)
		if err != nil {
			t.Fatalf("enumerate before: %v", err)
		}
		got := resolve(t, testEventID)
		envelopes, err := SignalEnvelopes(got, stimulus.SourceHistorical)
		if err != nil {
			t.Fatalf("project carriage: %v", err)
		}
		// A "promoting" handler: it observes and records only. The dispatcher
		// exposes no store, no mutation path and no governance surface —
		// handlers cannot promote knowledge except through a separate
		// governed process (SR-5, ADDENDUM-05 §6).
		d := stimulus.NewDispatcher(stimulus.WithDeliveryMode(stimulus.DeliverySerial))
		var observed []string
		if err := d.Register(stimulus.SignalUnderstandingCompleted, stimulus.HandlerFunc(func(ctx context.Context, s stimulus.SignalEnvelope) error {
			observed = append(observed, s.SignalID)
			return nil
		})); err != nil {
			t.Fatalf("register: %v", err)
		}
		if _, err := d.Dispatch(context.Background(), envelopes); err != nil {
			t.Fatalf("dispatch: %v", err)
		}
		if len(observed) != 1 || observed[0] != "sig-100-1" {
			t.Fatalf("observation not delivered: %v", observed)
		}
		after, err := Enumerate(h.primary)
		if err != nil {
			t.Fatalf("enumerate after: %v", err)
		}
		if len(before) != len(after) {
			t.Fatalf("signal dispatch changed storage: %d refs before, %d after", len(before), len(after))
		}
		reread := resolve(t, testEventID)
		if !signalCarriageEqual(signalFixtureCarriage(), reread.SignalCarriage) {
			t.Fatalf("signal pathway mutated assertions/engrams via carriage (RAT-B4-3-20)")
		}
		if value, ok := ConfidenceOf(reread).Value(); !ok || value != "0.86" {
			t.Fatalf("signal pathway mutated confidence (RAT-B4-3-20): %q/%v", value, ok)
		}
	})
}

// TestRATB43SignalConfidenceProviderEquivalence runs the M-B4-3 persistence
// suite against each certified provider (RAT-B4-2-6 posture carried forward).
func TestRATB43SignalConfidenceProviderEquivalence(t *testing.T) {
	for _, name := range []string{"filesystem", "sqlite", "postgres"} {
		name := name
		t.Run(name, func(t *testing.T) {
			runRATB43Suite(t, openPersistenceHarness(t, name))
		})
	}
}

// TestRATB4315ReplayReproducesSignalDeliveryOrder (RAT-B4-3-15, CONC-4/SR-4):
// replaying a persisted event's projected envelopes reproduces the exact
// generation-order delivery across mixed signal types — replayed twice, the
// delivered order is identical (deterministic replay).
func TestRATB4315ReplayReproducesSignalDeliveryOrder(t *testing.T) {
	e := mustSignalledEvent(t, testEventID)
	envelopes, err := SignalEnvelopes(e, stimulus.SourceReplay)
	if err != nil {
		t.Fatalf("project replay envelopes: %v", err)
	}
	var order1, order2 []string
	first := dispatchWith(t, envelopes, &order1)
	second := dispatchWith(t, envelopes, &order2)
	want := []string{"sig-100-1", "sig-100-2"}
	if !reflect.DeepEqual(first, want) {
		t.Fatalf("replay delivery order = %v, want generation order %v", first, want)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("replay delivery order not deterministic: %v vs %v", first, second)
	}
}

func dispatchWith(t *testing.T, envelopes []stimulus.SignalEnvelope, order *[]string) []string {
	t.Helper()
	d := stimulus.NewDispatcher(stimulus.WithDeliveryMode(stimulus.DeliverySerial))
	if err := d.Register(stimulus.SignalUnderstandingCompleted, stimulus.HandlerFunc(func(ctx context.Context, s stimulus.SignalEnvelope) error {
		*order = append(*order, s.SignalID)
		return nil
	})); err != nil {
		t.Fatalf("register: %v", err)
	}
	if err := d.Register(stimulus.SignalReplayRequested, stimulus.HandlerFunc(func(ctx context.Context, s stimulus.SignalEnvelope) error {
		*order = append(*order, s.SignalID)
		return nil
	})); err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, err := d.Dispatch(context.Background(), envelopes); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	return *order
}
