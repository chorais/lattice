// Package stimulus is the Stimulus Surface of Lattice (ECOS-F:15 WS-B-4
// milestone M-B4-3, deliverables WS-B-4-M3-D1/D2; ADDENDUM-03/-04/-05/-06).
//
// The surface is emitter-agnostic. Any Lattice subsystem may emit stimulus
// observations onto it; the Understanding Runtime is one first-class emitter
// (IA-06.5), and IA-06 casts a wider net: usage, interpretation, lifecycle,
// review and runtime observations arrive from many sources. Nothing in this
// package assumes Understanding is the only — or even the primary — provenance
// of stimulus.
//
// The binding statement (ADDENDUM-05 §2):
//
//	Stimulus records observation.
//	Understanding interprets observation.
//	Governance evaluates consequences.
//
// Accordingly:
//
//	Signals are observed, carried and replayed; they do not directly
//	  govern (SRP-1). The dispatcher exposes no mutation path: no handler
//	  may create Assertions, create Engrams, promote Knowledge, or modify
//	  Confidence/Trust/Maturity except through a separate governed process
//	  (SR-5; ADDENDUM-05 §6).
//	Signal processing is asynchronous with respect to emitters: execution
//	  is never blocked by signal consumers unless explicitly configured
//	  (SR-1/SRP-2); delivery is advisory (IA-06 §9.1) and loss tolerant
//	  (IA-06 §9.3): missed, delayed and duplicated deliveries never
//	  compromise Knowledge, Engram or Understanding correctness
//	  (RAT-B4-3-18).
//	Delivery is bounded (SRP-3/CONC-1): configurable handler concurrency,
//	  no unbounded queues, goroutines, retries or replay loops. Envelopes
//	  with no registered handler are reported explicitly (Unrouted) —
//	  nothing is silently dropped (CONC-2).
//	Handlers are extensions, not the surface (SRP-4/HM-1): interface-driven,
//	  replaceable, composable, testable without runtime modification; the
//	  surface is correct with zero handlers (RAT-B4-3-19).
//	Ordering is per Event deterministic (CONC-4): envelopes are processed
//	  in generation order; within one Event the Event order and Signal
//	  Generation Order are always preserved (RAT-B4-3-11). Cross-event
//	  ordering is not guaranteed.
//	Handlers receive Context and honour cancellation (CXL-1); runtime or
//	  replay cancellation never invalidates already-persisted records or
//	  mutates historical records (CXL-2/CXL-3).
//	Retries are handler-level, never surface-level (RET-1); bounded
//	  (RET-3); a retry never creates duplicate Understanding Events,
//	  Engrams or Assertions (RET-2); persistent failure becomes escalation,
//	  telemetry or a replay candidate — never infinite retry (RET-4).
//
// Envelope conformance (ADDENDUM-05 §7, IA-06 §4): the envelope is natively
// capable of representing Event Id, Event Type, Event Category, Source,
// Subjects[], Timestamp, Magnitude, Context, Metadata and Provenance.
// Magnitude is carried uninterpreted, exactly as observed by the emitter
// (IA-06 §4.4). Replay distinguishes Historical Observation from Replay
// Observation as different event sources (ADDENDUM-05 §10). Emitted
// envelopes are immutable: additional information is represented as new or
// derived envelopes, never in-place mutation (IA-06 §3.2; RAT-B4-3-17).
//
// Stimulus durability is owned elsewhere (IA-06 §9.5/IA-06.11-14): this
// surface makes no durability guarantee. Where an emitter's contract owns
// persistence of the observations it emits (as the Understanding Event owns
// its signal carriage), that persistence is the emitter contract's, not this
// package's.
package stimulus

import (
	"context"
	"time"
)

// Signal sources (ADDENDUM-05 §10): replay must distinguish Historical
// Observation from Replay Observation as different event sources.
const (
	SourceHistorical = "Historical"
	SourceReplay     = "Replay"
)

// Signal categories — the IA-06 §5 category alignment mandated by
// ADDENDUM-05 §8. Categories group types without affecting event semantics
// (IA-06.4) and never act as registry classes (DP-UE-C).
const (
	CategoryUsage          = "Usage"
	CategoryInterpretation = "Interpretation"
	CategoryLifecycle      = "Lifecycle"
	CategoryReview         = "Review"
	CategoryRuntime        = "Runtime"
)

// Understanding Runtime signal types — the Runtime family of ADDENDUM-05 §8.
// These are routing labels, not registry classes.
const (
	SignalUnderstandingStarted   = "UnderstandingStarted"
	SignalUnderstandingCompleted = "UnderstandingCompleted"
	SignalUnderstandingFailed    = "UnderstandingFailed"
	SignalReplayRequested        = "ReplayRequested"
	SignalReplayCompleted        = "ReplayCompleted"
)

// SignalSubject is one subject reference of a stimulus observation (IA-06
// §4.2). Multiple subjects are first-class behaviour (IA-06 §4.3).
type SignalSubject struct {
	Class      string
	Identifier string
}

// SignalEnvelope is a stimulus observation carried from any emitter to its
// observers. Responsibilities are normative (ADDENDUM-04 §9): the structure
// is the WS-B-4 realisation of the IA-06 §4 canonical fields. Envelopes are
// immutable after emission (IA-06 §3.2) — the dispatcher delivers per-handler
// clones, and additional information is represented as new or derived
// envelopes, never in-place mutation.
type SignalEnvelope struct {
	SignalID   string
	SignalType string
	// SignalCategory groups the type per IA-06 §5 without affecting event
	// semantics (IA-06.4).
	SignalCategory string
	// EventID is the emitter's owning event record when one exists — the
	// Event → Signal → Replay lineage anchor (ER-S2).
	EventID string
	// Source distinguishes Historical Observation from Replay Observation
	// (ADDENDUM-05 §10).
	Source string

	// Subjects[] — one or more observed artefact references (IA-06 §4.2/4.3).
	Subjects []SignalSubject

	Timestamp time.Time

	// Magnitude is optional and carried uninterpreted, exactly as observed
	// by the emitter (IA-06 §4.4).
	Magnitude string

	// Context, Metadata and Provenance are emitter-supplied mappings.
	// Understanding emissions preserve the contract carriage record
	// verbatim under Metadata["carriage"] — lossless lineage
	// (ADDENDUM-05 §7).
	Context    map[string]any
	Metadata   map[string]any
	Provenance map[string]any

	// Attribution (DG-08 DP-ID-E, no anonymous execution) and interpretive
	// provenance (DG-06/DG-07), carried on Understanding emissions. Other
	// emitters carry their own attribution through Provenance.
	RequestedBy   string
	ExecutedBy    string
	PerspectiveID string
	EngramID      string
}

// Clone returns an independent copy of the envelope. Slices and maps are
// copied by value so downstream mutation can never reach the emitter's
// envelope (RAT-B4-3-17).
func (e SignalEnvelope) Clone() SignalEnvelope {
	c := e
	if e.Subjects != nil {
		c.Subjects = make([]SignalSubject, len(e.Subjects))
		copy(c.Subjects, e.Subjects)
	}
	c.Context = cloneMap(e.Context)
	c.Metadata = cloneMap(e.Metadata)
	c.Provenance = cloneMap(e.Provenance)
	return c
}

func cloneMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	c := make(map[string]any, len(m))
	for k, v := range m {
		c[k] = v
	}
	return c
}

// SignalHandler is one observer of the Stimulus Surface (HM-1). Handlers are
// extensions, not the surface: they observe, consume and react — they never
// govern, promote or mutate knowledge except through a separate governed
// process (ADDENDUM-05 §6). Handlers must honour Context cancellation
// (CXL-1) and own their own retry policy (RET-1).
type SignalHandler interface {
	HandleSignal(ctx context.Context, signal SignalEnvelope) error
}

// HandlerFunc adapts a function to the SignalHandler interface.
type HandlerFunc func(ctx context.Context, signal SignalEnvelope) error

// HandleSignal implements SignalHandler.
func (f HandlerFunc) HandleSignal(ctx context.Context, signal SignalEnvelope) error {
	return f(ctx, signal)
}

// RetryHandler wraps a handler with bounded, handler-level retries (RET-1,
// RET-3). The surface never retries: the wrapper re-invokes the same handler
// with the same envelope, so a retry cannot create duplicate Understanding
// Events, Engrams or Assertions (RET-2). After the final attempt the last
// error is returned to the caller for escalation, telemetry or
// replay-candidate handling — never retried forever (RET-4).
func RetryHandler(h SignalHandler, maxAttempts int) SignalHandler {
	if maxAttempts < 1 {
		maxAttempts = 1
	}
	return HandlerFunc(func(ctx context.Context, signal SignalEnvelope) error {
		var err error
		for attempt := 0; attempt < maxAttempts; attempt++ {
			if err = h.HandleSignal(ctx, signal.Clone()); err == nil {
				return nil
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
		}
		return err
	})
}
