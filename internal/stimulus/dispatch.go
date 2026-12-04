package stimulus

import (
	"context"
	"strconv"
	"sync"

	"github.com/chorais/lattice/internal/store"
)

// DeliveryMode selects the handler execution discipline (SR-4: Serial,
// Concurrent and Replay processing modes; replay is the deterministic
// re-dispatch of projected envelopes, whose order fidelity is asserted by
// RAT-B4-3-15 under either mode).
type DeliveryMode int

const (
	// DeliverySerial executes each envelope's handlers sequentially in
	// registration order.
	DeliverySerial DeliveryMode = iota
	// DeliveryConcurrent executes each envelope's handlers concurrently
	// under the configured bounded semaphore (CONC-1).
	DeliveryConcurrent
)

// DispatchOutcome is the explicit record of one delivery attempt. Nothing is
// silently dropped (CONC-2): unrouted envelopes and handler failures are
// both surfaced for escalation, telemetry or replay-candidate handling.
type DispatchOutcome struct {
	Envelope  SignalEnvelope
	Handler   string
	Delivered bool
	// Unrouted reports that no handler was registered for the envelope's
	// signal type — an explicit outcome, never a silent drop.
	Unrouted bool
	Err      error
}

// Failures returns the outcomes that neither delivered nor were unrouted —
// the escalation/telemetry surface for handler-level failure (RET-4).
func Failures(outcomes []DispatchOutcome) []DispatchOutcome {
	var failed []DispatchOutcome
	for _, o := range outcomes {
		if !o.Delivered && !o.Unrouted {
			failed = append(failed, o)
		}
	}
	return failed
}

// Dispatcher routes emitted stimulus observations to registered handlers
// (ADDENDUM-04 §7 — the pattern is normative, this realisation is not).
// Registration is explicit (HM-3); an envelope may be dispatched to zero,
// one or many handlers (HM-4). The dispatcher is source-agnostic: it routes
// any envelope presented to it, from any Stimulus Surface emitter.
type Dispatcher interface {
	// Register attaches a handler to a signal type. Registration order is
	// the serial delivery order (CONC-4).
	Register(signalType string, h SignalHandler) error
	// Dispatch delivers the envelopes in generation order and returns the
	// explicit outcomes. Handler failures are isolated (CONC-3) and do not
	// abort the dispatch or corrupt any emitter's execution.
	Dispatch(ctx context.Context, signals []SignalEnvelope) ([]DispatchOutcome, error)
}

// DispatcherOption configures the default dispatcher.
type DispatcherOption func(*dispatcher)

// WithMaxConcurrentHandlers bounds the parallel delivery of a single
// envelope's handlers (CONC-1). Values below one are raised to one.
func WithMaxConcurrentHandlers(n int) DispatcherOption {
	return func(d *dispatcher) {
		if n < 1 {
			n = 1
		}
		d.maxConcurrent = n
	}
}

// WithDeliveryMode selects the handler execution discipline (SR-4).
func WithDeliveryMode(mode DeliveryMode) DispatcherOption {
	return func(d *dispatcher) { d.mode = mode }
}

// NewDispatcher builds the bounded, isolated dispatcher. With zero handlers
// registered the surface remains correct: Dispatch reports every envelope as
// unrouted and dispatches nothing (SRP-4, RAT-B4-3-19).
func NewDispatcher(opts ...DispatcherOption) Dispatcher {
	d := &dispatcher{maxConcurrent: 4, mode: DeliveryConcurrent}
	for _, opt := range opts {
		opt(d)
	}
	return d
}

type dispatcher struct {
	mu            sync.Mutex
	handlers      map[string][]namedHandler
	order         []string
	maxConcurrent int
	mode          DeliveryMode
}

type namedHandler struct {
	name string
	h    SignalHandler
}

// Register attaches a handler to a signal type (HM-3). Registration is
// explicit: an empty type or a nil handler is a typed ET-1 refusal.
func (d *dispatcher) Register(signalType string, h SignalHandler) error {
	if !trimNonEmpty(signalType) {
		return store.ET1("signal-register", "", "SignalType", "handler registration requires a non-empty signal type (HM-3)")
	}
	if h == nil {
		return store.ET1("signal-register", "", "Handler", "handler registration requires a non-nil handler (HM-1)")
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.handlers == nil {
		d.handlers = map[string][]namedHandler{}
	}
	if _, ok := d.handlers[signalType]; !ok {
		d.order = append(d.order, signalType)
	}
	// Handler names are registration-scoped and stable ("type#n") so that
	// DispatchOutcome.Handler evidence identifies exactly which extension
	// delivered or failed (RAT-B4-3-5/14 evidence discipline).
	idx := len(d.handlers[signalType])
	d.handlers[signalType] = append(d.handlers[signalType], namedHandler{name: signalType + "#" + strconv.Itoa(idx+1), h: h})
	return nil
}

// Dispatch delivers the envelopes in generation order (CONC-4). For each
// envelope the registered handlers execute under the configured mode and a
// per-call bounded semaphore; outcomes are collected explicitly (CONC-2) and
// handler failures — including panics — are isolated (CONC-3).
//
// The dispatcher is synchronous per envelope: it awaits every handler before
// the next envelope, which preserves generation order while the bounded
// semaphore provides intra-envelope parallelism. Slowness therefore surfaces
// as latency with cancellation as the explicit relief valve — never as a
// silent drop (CONC-2).
func (d *dispatcher) Dispatch(ctx context.Context, signals []SignalEnvelope) ([]DispatchOutcome, error) {
	if ctx == nil {
		return nil, store.ET1("signal-dispatch", "", "Context", "dispatch requires a context (CXL-1)")
	}
	d.mu.Lock()
	handlers := make(map[string][]namedHandler, len(d.handlers))
	for k, v := range d.handlers {
		handlers[k] = append([]namedHandler(nil), v...)
	}
	d.mu.Unlock()

	// Bounded concurrency is scoped to this Dispatch call (CONC-1/SRP-3):
	// a per-call semaphore, no global pool, no unbounded queues. In serial
	// mode no goroutines are started at all, preserving strict execution
	// order (CONC-4).
	var sem chan struct{}
	if d.mode == DeliveryConcurrent {
		sem = make(chan struct{}, d.maxConcurrent)
	}

	var outcomes []DispatchOutcome
	for _, envelope := range signals {
		// Envelope processing order is strictly generation-ordered; each
		// handler receives its own clone of the delivered envelope, so no
		// handler can mutate the emitter's copy or another handler's copy
		// (IA-06 §3.2, RAT-B4-3-17; HM-2/CONC-3 isolation).
		delivered := envelope.Clone()
		hh := handlers[envelope.SignalType]
		if len(hh) == 0 {
			outcomes = append(outcomes, DispatchOutcome{Envelope: delivered, Unrouted: true})
			continue
		}
		results := make([]DispatchOutcome, len(hh))
		if d.mode == DeliverySerial {
			// Serial mode (SR-4/CONC-4): strict registration-order execution,
			// no goroutines, fully deterministic. Cancellation is honoured
			// before each delivery attempt and reported explicitly (CXL-1).
			for i, nh := range hh {
				if err := ctx.Err(); err != nil {
					results[i] = cancelledOutcome(delivered, nh.name, err)
					continue
				}
				results[i] = invoke(ctx, delivered.Clone(), nh)
			}
			outcomes = append(outcomes, results...)
			continue
		}
		var wg sync.WaitGroup
		for i, nh := range hh {
			wg.Add(1)
			go func(i int, nh namedHandler) {
				defer wg.Done()
				// Cancellation is honoured before any delivery attempt and
				// reported explicitly — never a silent drop (CXL-1, CONC-2).
				if err := ctx.Err(); err != nil {
					results[i] = cancelledOutcome(delivered, nh.name, err)
					return
				}
				if sem != nil {
					select {
					case sem <- struct{}{}:
						defer func() { <-sem }()
					case <-ctx.Done():
						results[i] = cancelledOutcome(delivered, nh.name, ctx.Err())
						return
					}
				}
				results[i] = invoke(ctx, delivered.Clone(), nh)
			}(i, nh)
		}
		wg.Wait()
		outcomes = append(outcomes, results...)
	}
	return outcomes, nil
}

// cancelledOutcome records an explicit, typed non-delivery so that a slow or
// cancelled consumer surfaces as reportable latency, never silent drop
// (CONC-2, CXL-1).
func cancelledOutcome(envelope SignalEnvelope, handler string, err error) DispatchOutcome {
	return DispatchOutcome{
		Envelope: envelope,
		Handler:  handler,
		Err:      store.ET1("signal-dispatch", "", "Context", "delivery cancelled before completion (CXL-1): "+err.Error()),
	}
}

// invoke runs the handler with panic isolation and explicit outcome capture.
func invoke(ctx context.Context, envelope SignalEnvelope, nh namedHandler) (outcome DispatchOutcome) {
	outcome = DispatchOutcome{Envelope: envelope, Handler: nh.name}
	defer func() {
		if r := recover(); r != nil {
			outcome.Delivered = false
			outcome.Err = store.ET1("signal-dispatch", "", "Handler", "handler panic recovered (CONC-3 isolation): "+nh.name)
		}
	}()
	if err := nh.h.HandleSignal(ctx, envelope); err != nil {
		outcome.Err = err
		return outcome
	}
	outcome.Delivered = true
	return outcome
}

func trimNonEmpty(s string) bool {
	for _, r := range s {
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			return true
		}
	}
	return false
}
