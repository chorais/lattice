// Completion boundary for the FA-UNDERSTANDING-EVENT contract realisation
// (ECOS-F:15 WS-B-4, milestone M-B4-4 "Completion Boundary Complete",
// deliverable WS-B-4-IMP-D5 / WS-B-4-D5;
// AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-ADDENDUM-01).
//
// Doctrine anchors (fixed inputs; no new semantics introduced):
//
//	RS-12 Understanding Event Completion (DG-10 D2/D3): the stage that
//	  completes the Event record — "immutable after this stage" — fixing
//	  the result, proposals, provenance and Understanding Confidence on
//	  the record (DP-UE-D).
//	Event record posture (DG-10 D3 state model, L163): "Persisted —
//	  mutable until RS-12, immutable after."
//	INV-5 / ADR-0123 D-8 completed immutability: completed event records
//	  are immutable as history; rebuild occurs through a new Event
//	  referencing the original in lineage — never through mutation.
//	Milestone success criteria (Addendum-01 M-B4-4): completion fixed,
//	  mutability prohibited, negative tests pass.
//
// The boundary is enforced at the construction surface: every mutating
// constructor refuses an event already carrying the Completed lifecycle
// (guardMutable), lifecycle moves out of Completed are refused, and the
// Completed state is reachable only through Complete (the RS-12 boundary
// operation) — never by a bare WithLifecycle carriage, which would bypass
// the boundary. Persistence-side immutability is the provider admission
// pipeline's duplicate-identity refusal (IA-01 §9.3): a persisted event
// identity can never be re-written, so the single Persist of the completed
// record is terminal by construction.
//
// Disclosed posture (M-B4-4): the Failed lifecycle is a distinct terminal
// posture (DG-10 RS-9 Provider Failure; RO-4) and is outside the completion
// boundary commissioned by this milestone. Whether a symmetric failure
// boundary exists is an interpretation disclosure for the milestone receipt,
// not a semantic determination made here.
package understandingevent

import (
	gen "github.com/chorais/lattice/internal/contract/gen"

	"github.com/chorais/lattice/internal/store"
)

// Complete performs the RS-12 Understanding Event Completion boundary: a
// Created or Executing event transitions to Completed, fixing the record as
// history (INV-5). Completion is one-way and total:
//
//	only a Created or Executing event may complete — any other source
//	  state is a typed ET-1 refusal (the boundary is fixed, not advisory);
//	the Completed state is terminal — a Completed event is never completed
//	  again, moved, or mutated (guardMutable; ADR-0123 D-8: rebuild
//	  occurs through a new Event referencing the original);
//	no field of the record is altered by completion: the boundary fixes
//	  the carriage exactly as constructed — understanding confidence is
//	  never inserted, coerced or defaulted at completion (ACM-3/ACM-5),
//	  and signal carriage is never rewritten.
func Complete(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
	if e.Lifecycle != LifecycleCreated && e.Lifecycle != LifecycleExecuting {
		return gen.UnderstandingEvent{}, store.ET1("complete", "", "Lifecycle",
			"completion is the RS-12 boundary: only a Created or Executing event may complete; lifecycle is "+e.Lifecycle)
	}
	e.Lifecycle = LifecycleCompleted
	return e, nil
}

// IsCompleted reports whether the event record has passed the RS-12
// completion boundary.
func IsCompleted(e gen.UnderstandingEvent) bool {
	return e.Lifecycle == LifecycleCompleted
}

// guardMutable is the post-completion mutation refusal shared by every
// mutating constructor: an event that has passed the RS-12 boundary is
// immutable as history (INV-5), and any mutation attempt is a typed ET-1
// failure naming the field — never a silent no-op and never a partial write.
func guardMutable(e gen.UnderstandingEvent, op, field string) error {
	if e.Lifecycle == LifecycleCompleted {
		return store.ET1(op, "", field,
			"the event is Completed and the record is immutable as history (RS-12 boundary; ADR-0123 D-8 INV-5): "+field)
	}
	return nil
}
