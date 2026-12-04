package stimulus

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// typedEnvelope assembles a fixture envelope for dispatcher tests. source is
// emitter-supplied: Understanding emissions carry Historical/Replay; other
// emitters carry their own source labels — the surface routes all of them.
func typedEnvelope(id, signalType, source string) SignalEnvelope {
	return SignalEnvelope{
		SignalID:       id,
		SignalType:     signalType,
		SignalCategory: CategoryRuntime,
		EventID:        "event-" + id,
		Source:         source,
		Timestamp:      time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC),
	}
}

// TestRATB434MultipleHandlersExecuteCorrectly (RAT-B4-3-4, ER-S3): multiple
// handlers attached to one signal type execute independently, in registration
// order, with distinct evidence names — no runtime modification required.
func TestRATB434MultipleHandlersExecuteCorrectly(t *testing.T) {
	d := NewDispatcher(WithDeliveryMode(DeliverySerial))
	var mu sync.Mutex
	var executed []string
	record := func(name string) SignalHandler {
		return HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
			mu.Lock()
			defer mu.Unlock()
			executed = append(executed, name+":"+s.SignalID)
			return nil
		})
	}
	for _, name := range []string{"audit", "metrics", "telemetry"} {
		if err := d.Register(SignalUnderstandingCompleted, record(name)); err != nil {
			t.Fatalf("register %s: %v", name, err)
		}
	}
	outcomes, err := d.Dispatch(context.Background(), []SignalEnvelope{typedEnvelope("sig-1", SignalUnderstandingCompleted, SourceHistorical)})
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if len(outcomes) != 3 {
		t.Fatalf("outcomes = %d, want 3 (one per registered handler)", len(outcomes))
	}
	want := []string{"audit:sig-1", "metrics:sig-1", "telemetry:sig-1"}
	if !reflect.DeepEqual(executed, want) {
		t.Fatalf("execution order = %v, want registration order %v", executed, want)
	}
	for i, o := range outcomes {
		if !o.Delivered || o.Unrouted || o.Err != nil {
			t.Fatalf("outcome %d not a clean delivery: %+v", i, o)
		}
		wantName := SignalUnderstandingCompleted + "#" + strconv.Itoa(i+1)
		if o.Handler != wantName {
			t.Fatalf("outcome %d handler name = %q, want %q", i, o.Handler, wantName)
		}
	}
}

// TestRATB435SignalHandlerFailureIsolation (RAT-B4-3-5): one handler failing
// (by error or panic) never corrupts execution or sibling deliveries. Every
// outcome is explicit; nothing is silently dropped (CONC-2/CONC-3).
func TestRATB435SignalHandlerFailureIsolation(t *testing.T) {
	d := NewDispatcher(WithDeliveryMode(DeliverySerial))
	failing := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
		return errors.New("consumer downstream unavailable")
	})
	succeeding := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error { return nil })
	panicking := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error { panic("broken handler") })
	for _, h := range []SignalHandler{failing, succeeding, panicking} {
		if err := d.Register(SignalUnderstandingFailed, h); err != nil {
			t.Fatalf("register: %v", err)
		}
	}
	outcomes, err := d.Dispatch(context.Background(), []SignalEnvelope{typedEnvelope("sig-1", SignalUnderstandingFailed, SourceHistorical)})
	if err != nil {
		t.Fatalf("dispatch must isolate handler failure, got dispatch error: %v", err)
	}
	if len(outcomes) != 3 {
		t.Fatalf("outcomes = %d, want 3 (each handler gets an explicit outcome)", len(outcomes))
	}
	if outcomes[0].Delivered || outcomes[0].Err == nil {
		t.Fatalf("failing handler outcome not explicit: %+v", outcomes[0])
	}
	if !outcomes[1].Delivered || outcomes[1].Err != nil {
		t.Fatalf("succeeding handler corrupted by sibling failure: %+v", outcomes[1])
	}
	if outcomes[2].Delivered || !store.IsET1(outcomes[2].Err) {
		t.Fatalf("panicking handler outcome = %+v, want typed recovered panic (CONC-3)", outcomes[2])
	}
	failures := Failures(outcomes)
	if len(failures) != 2 {
		t.Fatalf("Failures() = %d, want 2 (error + recovered panic; unrouted excluded)", len(failures))
	}
}

// TestRATB4311OrderingPreservedWithinEvent (RAT-B4-3-11, CONC-4): within one
// dispatch the Event Order and Signal Generation Order are preserved —
// delivery and serial execution order both match generation order across
// mixed signal types. Cross-event ordering is not asserted.
func TestRATB4311OrderingPreservedWithinEvent(t *testing.T) {
	d := NewDispatcher(WithDeliveryMode(DeliverySerial))
	var mu sync.Mutex
	var executionOrder []string
	record := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
		mu.Lock()
		defer mu.Unlock()
		executionOrder = append(executionOrder, s.SignalID)
		return nil
	})
	if err := d.Register(SignalUnderstandingStarted, record); err != nil {
		t.Fatalf("register started: %v", err)
	}
	if err := d.Register(SignalUnderstandingCompleted, record); err != nil {
		t.Fatalf("register completed: %v", err)
	}
	signals := []SignalEnvelope{
		typedEnvelope("gen-1", SignalUnderstandingStarted, SourceHistorical),
		typedEnvelope("gen-2", SignalUnderstandingCompleted, SourceHistorical),
		typedEnvelope("gen-3", SignalUnderstandingStarted, SourceHistorical),
	}
	outcomes, err := d.Dispatch(context.Background(), signals)
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	var deliveryOrder []string
	for _, o := range outcomes {
		deliveryOrder = append(deliveryOrder, o.Envelope.SignalID)
	}
	want := []string{"gen-1", "gen-2", "gen-3"}
	if !reflect.DeepEqual(executionOrder, want) {
		t.Fatalf("execution order = %v, want generation order %v", executionOrder, want)
	}
	if !reflect.DeepEqual(deliveryOrder, want) {
		t.Fatalf("delivery order = %v, want generation order %v", deliveryOrder, want)
	}
}

// TestRATB4312CancellationHonoured (RAT-B4-3-12, CXL-1): a cancelled context
// produces explicit typed non-delivery outcomes; handlers are never invoked.
// The persistence half (CXL-2/CXL-3: already-persisted and historical records
// unchanged) is proven in the understandingevent provider suite.
func TestRATB4312CancellationHonoured(t *testing.T) {
	d := NewDispatcher()
	var invoked atomic.Int64
	h := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
		invoked.Add(1)
		return nil
	})
	if err := d.Register(SignalReplayRequested, h); err != nil {
		t.Fatalf("register: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	outcomes, err := d.Dispatch(ctx, []SignalEnvelope{
		typedEnvelope("sig-1", SignalReplayRequested, SourceReplay),
		typedEnvelope("sig-2", SignalReplayRequested, SourceReplay),
	})
	if err != nil {
		t.Fatalf("dispatch with cancelled context must report outcomes, not fail: %v", err)
	}
	if invoked.Load() != 0 {
		t.Fatalf("handlers invoked under cancelled context: %d times", invoked.Load())
	}
	for i, o := range outcomes {
		if o.Delivered || !store.IsET1(o.Err) {
			t.Fatalf("outcome %d = %+v, want explicit typed cancellation (CXL-1)", i, o)
		}
	}
	if _, err := d.Dispatch(nil, nil); err == nil || !store.IsET1(err) {
		t.Fatalf("nil context = %v, want ET-1 typed refusal (CXL-1)", err)
	}
}

// TestRATB4313ConcurrentHandlerExecutionBounded (RAT-B4-3-13, CONC-1/SRP-3):
// concurrent delivery is bounded by the configured limit — observed
// in-flight handlers never exceed it. Bounded parallelism is intra-envelope:
// one envelope delivered to six registered handlers, at most `limit` of which
// may execute at once.
func TestRATB4313ConcurrentHandlerExecutionBounded(t *testing.T) {
	const limit = 2
	d := NewDispatcher(WithMaxConcurrentHandlers(limit))
	var inflight, maxInflight atomic.Int64
	h := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
		cur := inflight.Add(1)
		for {
			m := maxInflight.Load()
			if cur <= m || maxInflight.CompareAndSwap(m, cur) {
				break
			}
		}
		time.Sleep(30 * time.Millisecond)
		inflight.Add(-1)
		return nil
	})
	// Bounded parallelism is intra-envelope: one envelope delivered to six
	// registered handlers, at most `limit` of which may execute at once.
	for range 6 {
		if err := d.Register(SignalUnderstandingCompleted, h); err != nil {
			t.Fatalf("register: %v", err)
		}
	}
	signals := []SignalEnvelope{typedEnvelope("sig-1", SignalUnderstandingCompleted, SourceHistorical)}
	outcomes, err := d.Dispatch(context.Background(), signals)
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if got := maxInflight.Load(); got > limit {
		t.Fatalf("observed %d concurrent handlers, want <= %d (CONC-1)", got, limit)
	}
	if got := maxInflight.Load(); got < 2 {
		t.Fatalf("observed max concurrency %d, want >= 2 (bounded parallelism must actually parallelise)", got)
	}
	for i, o := range outcomes {
		if !o.Delivered {
			t.Fatalf("outcome %d not delivered: %+v", i, o)
		}
	}
}

// TestRATB4314HandlerFailureIsolationVerified (RAT-B4-3-14): under concurrent
// delivery, a panicking handler is isolated from its siblings and from the
// dispatcher; all outcomes are explicit and no panic escapes.
func TestRATB4314HandlerFailureIsolationVerified(t *testing.T) {
	d := NewDispatcher() // DeliveryConcurrent default
	panicking := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error { panic("boom") })
	succeeding := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error { return nil })
	failing := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error { return errors.New("downstream") })
	for _, h := range []SignalHandler{succeeding, panicking, failing} {
		if err := d.Register(SignalUnderstandingCompleted, h); err != nil {
			t.Fatalf("register: %v", err)
		}
	}
	outcomes, err := d.Dispatch(context.Background(), []SignalEnvelope{typedEnvelope("sig-1", SignalUnderstandingCompleted, SourceHistorical)})
	if err != nil {
		t.Fatalf("dispatch must isolate handler panics, got error: %v", err)
	}
	if len(outcomes) != 3 {
		t.Fatalf("outcomes = %d, want 3", len(outcomes))
	}
	if !outcomes[0].Delivered {
		t.Fatalf("succeeding handler corrupted by concurrent panic: %+v", outcomes[0])
	}
	if outcomes[1].Delivered || !store.IsET1(outcomes[1].Err) {
		t.Fatalf("panic outcome = %+v, want typed recovered panic (CONC-3)", outcomes[1])
	}
	if outcomes[2].Delivered || outcomes[2].Err == nil {
		t.Fatalf("failing handler outcome not explicit: %+v", outcomes[2])
	}
}

// TestRATB4316RetryBoundedNoDuplicateArtefacts (RAT-B4-3-16, RET-1..RET-4):
// retries are handler-level and bounded; every attempt receives the same
// envelope, so a retry cannot create duplicate Understanding Events, Engrams
// or Assertions; persistent failure is returned once for escalation.
func TestRATB4316RetryBoundedNoDuplicateArtefacts(t *testing.T) {
	t.Run("persistent failure bounded", func(t *testing.T) {
		var attempts atomic.Int64
		var seen []string
		failing := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
			attempts.Add(1)
			seen = append(seen, s.SignalID)
			return errors.New("persistent consumer failure")
		})
		wrapped := RetryHandler(failing, 3)
		d := NewDispatcher(WithDeliveryMode(DeliverySerial))
		if err := d.Register(SignalUnderstandingFailed, wrapped); err != nil {
			t.Fatalf("register: %v", err)
		}
		outcomes, err := d.Dispatch(context.Background(), []SignalEnvelope{typedEnvelope("sig-1", SignalUnderstandingFailed, SourceHistorical)})
		if err != nil {
			t.Fatalf("dispatch: %v", err)
		}
		if got := attempts.Load(); got != 3 {
			t.Fatalf("attempts = %d, want exactly 3 (bounded, RET-3)", got)
		}
		for _, id := range seen {
			if id != "sig-1" {
				t.Fatalf("retry delivered a different envelope identity: %q (RET-2)", id)
			}
		}
		if len(outcomes) != 1 || outcomes[0].Delivered || outcomes[0].Err == nil {
			t.Fatalf("persistent failure must surface once for escalation (RET-4): %+v", outcomes)
		}
	})
	t.Run("recovery within bound", func(t *testing.T) {
		var attempts atomic.Int64
		recovering := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
			if attempts.Add(1) < 3 {
				return errors.New("transient")
			}
			return nil
		})
		wrapped := RetryHandler(recovering, 3)
		d := NewDispatcher(WithDeliveryMode(DeliverySerial))
		if err := d.Register(SignalReplayCompleted, wrapped); err != nil {
			t.Fatalf("register: %v", err)
		}
		outcomes, _ := d.Dispatch(context.Background(), []SignalEnvelope{typedEnvelope("sig-1", SignalReplayCompleted, SourceHistorical)})
		if len(outcomes) != 1 || !outcomes[0].Delivered {
			t.Fatalf("recovery within bound must deliver exactly once: %+v", outcomes)
		}
	})
	t.Run("sub-one attempt floor", func(t *testing.T) {
		var attempts atomic.Int64
		wrapped := RetryHandler(HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
			attempts.Add(1)
			return errors.New("always")
		}), -7)
		_ = wrapped.HandleSignal(context.Background(), typedEnvelope("sig-1", SignalUnderstandingFailed, SourceHistorical))
		if got := attempts.Load(); got != 1 {
			t.Fatalf("attempts = %d, want 1 (sub-one bounds are raised to one, RET-3)", got)
		}
	})
}

// TestRATB4317EnvelopeImmutability (RAT-B4-3-17, IA-06 §3.2): handlers mutate
// the envelopes they receive freely; the emitter's envelope is unchanged and
// sibling handlers receive isolated copies (no in-place mutation propagation).
func TestRATB4317EnvelopeImmutability(t *testing.T) {
	d := NewDispatcher(WithDeliveryMode(DeliverySerial))
	emitter := SignalEnvelope{
		SignalID:       "sig-1",
		SignalType:     SignalUnderstandingCompleted,
		SignalCategory: CategoryLifecycle,
		EventID:        "event-1",
		Source:         SourceHistorical,
		Subjects:       []SignalSubject{{Class: "FA-ASSERTION", Identifier: "fa-assertion-000"}},
		Metadata:       map[string]any{"carriage": map[string]any{"signal-id": "sig-1"}},
		Magnitude:      "high",
	}
	original := emitter.Clone()
	mutator := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
		s.Metadata["injected"] = true
		s.Metadata["carriage"].(map[string]any)["signal-id"] = "tampered"
		s.Subjects = append(s.Subjects, SignalSubject{Class: "FA-ENGRAM", Identifier: "fa-engram-999"})
		s.Magnitude = "overwritten"
		return nil
	})
	var receivedMagnitude string
	var receivedSubjects int
	observer := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
		receivedMagnitude = s.Magnitude
		receivedSubjects = len(s.Subjects)
		return nil
	})
	if err := d.Register(SignalUnderstandingCompleted, mutator); err != nil {
		t.Fatalf("register mutator: %v", err)
	}
	if err := d.Register(SignalUnderstandingCompleted, observer); err != nil {
		t.Fatalf("register observer: %v", err)
	}
	if _, err := d.Dispatch(context.Background(), []SignalEnvelope{emitter}); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if !reflect.DeepEqual(emitter, original) {
		t.Fatalf("emitter envelope mutated by handler (IA-06 §3.2): %+v", emitter)
	}
	if receivedMagnitude != "high" {
		t.Fatalf("sibling handler saw mutated magnitude %q — per-handler clone isolation broken (HM-2)", receivedMagnitude)
	}
	if receivedSubjects != 1 {
		t.Fatalf("sibling handler saw %d subjects, want 1 — per-handler clone isolation broken (HM-2)", receivedSubjects)
	}
}

// TestRATB4319ZeroOneManyConsumers (RAT-B4-3-19, SRP-4/HM-4): the surface is
// correct with zero consumers; one and many consumers each receive explicit
// outcomes. The surface routes any emitter's envelopes — the non-Understanding
// source here proves the surface is not Understanding-owned.
func TestRATB4319ZeroOneManyConsumers(t *testing.T) {
	signals := []SignalEnvelope{
		typedEnvelope("sig-1", SignalUnderstandingCompleted, SourceHistorical),
		{SignalID: "sig-2", SignalType: "SensorReading", Source: "SensorFeed", EventID: "sensor-evt-1"},
		// Untyped carriage: no routing type may be inferred (DP-UE-C).
		{SignalID: "sig-3", Source: SourceHistorical},
	}

	t.Run("zero consumers", func(t *testing.T) {
		d := NewDispatcher()
		outcomes, err := d.Dispatch(context.Background(), signals)
		if err != nil {
			t.Fatalf("dispatch with zero consumers must succeed: %v", err)
		}
		if len(outcomes) != 3 {
			t.Fatalf("outcomes = %d, want 3", len(outcomes))
		}
		for i, o := range outcomes {
			if !o.Unrouted || o.Delivered || o.Err != nil {
				t.Fatalf("outcome %d = %+v, want explicit unrouted (CONC-2)", i, o)
			}
		}
	})

	t.Run("one consumer", func(t *testing.T) {
		d := NewDispatcher()
		var got atomic.Int64
		if err := d.Register(SignalUnderstandingCompleted, HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
			got.Add(1)
			return nil
		})); err != nil {
			t.Fatalf("register: %v", err)
		}
		outcomes, _ := d.Dispatch(context.Background(), signals)
		if got.Load() != 1 {
			t.Fatalf("handler invocations = %d, want 1", got.Load())
		}
		delivered, unrouted := 0, 0
		for _, o := range outcomes {
			switch {
			case o.Delivered:
				delivered++
			case o.Unrouted:
				unrouted++
			default:
				t.Fatalf("unexpected outcome: %+v", o)
			}
		}
		if delivered != 1 || unrouted != 2 {
			t.Fatalf("delivered=%d unrouted=%d, want 1/2", delivered, unrouted)
		}
	})

	t.Run("many consumers", func(t *testing.T) {
		d := NewDispatcher()
		var got atomic.Int64
		h := HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
			got.Add(1)
			return nil
		})
		for range 3 {
			if err := d.Register(SignalUnderstandingCompleted, h); err != nil {
				t.Fatalf("register: %v", err)
			}
		}
		outcomes, _ := d.Dispatch(context.Background(), signals)
		if got.Load() != 3 {
			t.Fatalf("handler invocations = %d, want 3", got.Load())
		}
		// 3 handler deliveries for the routed envelope + 2 explicit unrouted
		// outcomes for the sensor and untyped envelopes (CONC-2).
		if len(outcomes) != 5 {
			t.Fatalf("outcomes = %d, want 5", len(outcomes))
		}
	})
}

// TestDispatcherRegistrationRefusals (HM-3): registration is explicit —
// empty signal types and nil handlers are typed refusals, never silent no-ops.
func TestDispatcherRegistrationRefusals(t *testing.T) {
	d := NewDispatcher()
	if err := d.Register("  ", HandlerFunc(func(ctx context.Context, s SignalEnvelope) error { return nil })); err == nil || !store.IsET1(err) {
		t.Fatalf("empty signal type = %v, want ET-1 typed refusal (HM-3)", err)
	}
	if err := d.Register(SignalUnderstandingCompleted, nil); err == nil || !store.IsET1(err) {
		t.Fatalf("nil handler = %v, want ET-1 typed refusal (HM-1)", err)
	}
}

// TestRATB4321MultiSubjectEnvelope (RAT-B4-3-21, IA-06 §4.2/§4.3): a single
// stimulus event carries multiple subjects — multiple Assertions, multiple
// Relationships and mixed artefact references — and the full subject set
// survives dispatch and cloning intact.
func TestRATB4321MultiSubjectEnvelope(t *testing.T) {
	want := []SignalSubject{
		{Class: "FA-ASSERTION", Identifier: "fa-assertion-001"},
		{Class: "FA-ASSERTION", Identifier: "fa-assertion-002"},
		{Class: "FA-RELATIONSHIP", Identifier: "fa-relationship-001"},
		{Class: "FA-RELATIONSHIP", Identifier: "fa-relationship-002"},
		{Class: "FA-ENGRAM", Identifier: "fa-engram-001"},
	}
	envelope := typedEnvelope("sig-multi", SignalUnderstandingCompleted, SourceHistorical)
	envelope.SignalCategory = CategoryUsage
	envelope.Subjects = want

	d := NewDispatcher(WithDeliveryMode(DeliverySerial))
	var received []SignalSubject
	if err := d.Register(SignalUnderstandingCompleted, HandlerFunc(func(ctx context.Context, s SignalEnvelope) error {
		received = s.Subjects
		return nil
	})); err != nil {
		t.Fatalf("register: %v", err)
	}
	outcomes, err := d.Dispatch(context.Background(), []SignalEnvelope{envelope})
	if err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	if len(outcomes) != 1 || !outcomes[0].Delivered {
		t.Fatalf("multi-subject delivery failed: %+v", outcomes)
	}
	if !reflect.DeepEqual(received, want) {
		t.Fatalf("subject set not preserved through dispatch: %+v", received)
	}
	if !reflect.DeepEqual(envelope.Subjects, want) {
		t.Fatalf("emitter subject set mutated through dispatch: %+v", envelope.Subjects)
	}
}
