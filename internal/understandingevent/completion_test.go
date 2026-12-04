// Completion-boundary tests for the FA-UNDERSTANDING-EVENT contract
// realisation (ECOS-F:15 WS-B-4, milestone M-B4-4 "Completion Boundary
// Complete"; AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-ADDENDUM-01).
//
// RAT-B4-5 Completion Boundary: complete an Event, attempt modification —
// the mutation is refused. The suite covers:
//
//	RS-12 boundary operation: Created and Executing complete; every other
//	  source state is a typed ET-1 refusal (the boundary is fixed).
//	Completion is total: no field other than Lifecycle changes; confidence
//	  is never inserted, coerced or defaulted at completion (ACM-3/ACM-5).
//	Immutability after completion: every mutating constructor refuses a
//	  Completed event (negative tests), the Completed state is reachable
//	  only through Complete, and lifecycle moves out of Completed are
//	  refused (ADR-0123 D-8 INV-5: rebuild through a new Event).
//	Replay verification: completed events persist, reload and replay-prepare
//	  with the completed lifecycle carried intact, and the provider
//	  admission pipeline's duplicate-identity refusal backstops the
//	  boundary on the persistence surface (the record is written once).
package understandingevent

import (
	"reflect"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"

	"github.com/chorais/lattice/internal/store"
)

const testEventIDCompleted = "fa-understanding-event-105"
const testEventIDCompletedAbsent = "fa-understanding-event-106"

// completedEvent returns a fully-constructed event that has passed the RS-12
// completion boundary.
func completedEvent(t *testing.T) gen.UnderstandingEvent {
	t.Helper()
	ec, err := Complete(mustEvent(t))
	if err != nil {
		t.Fatalf("complete event: %v", err)
	}
	return ec
}

// TestRATB45CompletionBoundary exercises the RS-12 boundary operation.
func TestRATB45CompletionBoundary(t *testing.T) {
	t.Run("complete from Created", func(t *testing.T) {
		e := mustEvent(t)
		before := e
		ec, err := Complete(e)
		if err != nil {
			t.Fatalf("complete: %v", err)
		}
		if ec.Lifecycle != LifecycleCompleted {
			t.Fatalf("lifecycle after completion = %q, want Completed", ec.Lifecycle)
		}
		if !IsCompleted(ec) {
			t.Fatal("IsCompleted = false for a completed event")
		}
		// Completion fixes the carriage exactly as constructed: no field
		// other than Lifecycle may change (ACM-3/ACM-5 — no confidence
		// insertion, no signal rewriting).
		ec.Lifecycle = LifecycleCreated
		if !reflect.DeepEqual(before, ec) {
			t.Fatal("completion altered carriage beyond the lifecycle")
		}
	})

	t.Run("complete from Executing", func(t *testing.T) {
		e := mustEvent(t)
		e, err := WithLifecycle(e, LifecycleExecuting)
		if err != nil {
			t.Fatalf("move to Executing: %v", err)
		}
		ec, err := Complete(e)
		if err != nil {
			t.Fatalf("complete: %v", err)
		}
		if ec.Lifecycle != LifecycleCompleted {
			t.Fatalf("lifecycle after completion = %q, want Completed", ec.Lifecycle)
		}
	})

	t.Run("complete from other lifecycle states refused", func(t *testing.T) {
		for _, state := range []string{LifecycleFailed, LifecycleSuperseded, LifecycleArchived, LifecycleRetired} {
			e := mustEvent(t)
			e, err := WithLifecycle(e, state)
			if err != nil {
				t.Fatalf("move to %s: %v", state, err)
			}
			_, err = Complete(e)
			wantTyped(t, err, "complete from "+state)
		}
	})
}

// TestRATB45PostCompletionMutationRefused is the negative sweep: every
// mutating constructor refuses an event that has passed the RS-12 boundary,
// naming the field in a typed ET-1 refusal.
func TestRATB45PostCompletionMutationRefused(t *testing.T) {
	cases := []struct {
		name string
		mut  func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error)
	}{
		{"attribution", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithAttribution(e, fullAttribution)
		}},
		{"driving perspective", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) { return WithDrivingPerspective(e, nil) }},
		{"output engram", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) { return WithOutputEngram(e, nil) }},
		{"perspective contributors", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithPerspectiveContributors(e, nil)
		}},
		{"lens chain", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) { return WithLensChain(e, fullLensChain) }},
		{"reasoning goal", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithReasoningGoal(e, map[string]any{"goal": "x"})
		}},
		{"understanding strategy", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithUnderstandingStrategy(e, map[string]any{"strategy": "x"})
		}},
		{"understanding provider", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithUnderstandingProvider(e, map[string]any{"provider": "x"})
		}},
		{"input knowledge", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) { return WithInputKnowledge(e, nil) }},
		{"external context", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) { return WithExternalContext(e, nil) }},
		{"signal carriage", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) { return WithSignalCarriage(e, nil) }},
		{"input state reference", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithInputStateReference(e, "register-baseline-14")
		}},
		{"conflict record", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) { return WithConflictRecord(e, nil) }},
		{"candidate outputs", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) { return WithCandidateOutputs(e, nil) }},
		{"understanding confidence", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithUnderstandingConfidence(e, "0.9")
		}},
		{"determinism profile", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithDeterminismProfile(e, map[string]any{"profile": "x"})
		}},
		{"provenance", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithProvenance(e, map[string]any{"class": "System Initiated"})
		}},
		{"replay metadata", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) { return WithReplayMetadata(e, nil) }},
		{"replay metadata non-empty", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithReplayMetadataNonEmpty(e, map[string]any{"regime": "cand-0126"})
		}},
		{"metadata", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) { return WithMetadata(e, nil) }},
		{"lifecycle move out of Completed", func(e gen.UnderstandingEvent) (gen.UnderstandingEvent, error) {
			return WithLifecycle(e, LifecycleArchived)
		}},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.mut(completedEvent(t))
			wantTyped(t, err, "post-completion "+tc.name)
		})
	}

	t.Run("re-completion refused", func(t *testing.T) {
		_, err := Complete(completedEvent(t))
		wantTyped(t, err, "re-completion")
	})
}

// TestRATB45CompletionReachability pins the construction-surface rules that
// keep the boundary fixed: Completed is reachable only through Complete, and
// a completed record never leaves the state.
func TestRATB45CompletionReachability(t *testing.T) {
	t.Run("lifecycle carriage to Completed refused", func(t *testing.T) {
		e := mustEvent(t)
		_, err := WithLifecycle(e, LifecycleCompleted)
		wantTyped(t, err, "lifecycle carriage to Completed")
	})
	t.Run("lifecycle move out of Completed refused", func(t *testing.T) {
		e := completedEvent(t)
		for _, state := range []string{LifecycleCreated, LifecycleExecuting, LifecycleFailed, LifecycleSuperseded, LifecycleArchived, LifecycleRetired} {
			_, err := WithLifecycle(e, state)
			wantTyped(t, err, "move out of Completed to "+state)
		}
	})
}

// TestRATB45PreCompletionMutationAllowed confirms the boundary binds only
// after completion: a Created (or Executing) event remains mutable.
func TestRATB45PreCompletionMutationAllowed(t *testing.T) {
	t.Run("Created event accepts mutation", func(t *testing.T) {
		e := mustEvent(t)
		e, err := WithMetadata(e, map[string]any{"note": "pre-completion mutation"})
		if err != nil {
			t.Fatalf("pre-completion metadata mutation refused: %v", err)
		}
		e, err = WithSignalCarriage(e, []map[string]any{{"note": "pre-completion signal"}})
		if err != nil {
			t.Fatalf("pre-completion signal mutation refused: %v", err)
		}
		e, err = WithLifecycle(e, LifecycleExecuting)
		if err != nil {
			t.Fatalf("pre-completion lifecycle move refused: %v", err)
		}
		if e.Lifecycle != LifecycleExecuting {
			t.Fatalf("lifecycle = %q, want Executing", e.Lifecycle)
		}
	})
}

// TestRATB45CompletedEventReplayReadiness is the M-B4-4 replay verification:
// a completed event persists, reloads and replay-prepares with the completed
// lifecycle and full carriage intact, the reloaded record still refuses
// mutation (immutability is carried in the record, not just in memory), and
// the provider's insert-only admission backstops the boundary by refusing any
// second write of the completed identity (single-write persistence posture).
func TestRATB45CompletedEventReplayReadiness(t *testing.T) {
	for _, name := range []string{"filesystem", "sqlite", "postgres"} {
		name := name
		t.Run(name, func(t *testing.T) {
			h := openPersistenceHarness(t, name)

			// Present-confidence completed event.
			e1 := mustEvent(t)
			e1.Id = testEventIDCompleted
			ec1, err := Complete(e1)
			if err != nil {
				t.Fatalf("complete present-confidence event: %v", err)
			}
			before1, err := ReplayPrepare(ec1)
			if err != nil {
				t.Fatalf("replay prepare completed event: %v", err)
			}
			if before1.Lifecycle != LifecycleCompleted {
				t.Fatalf("replay inputs lifecycle = %q, want Completed", before1.Lifecycle)
			}
			if _, err := Persist(h.primary, ec1, registerRev); err != nil {
				t.Fatalf("persist completed event: %v", err)
			}

			// Absent-confidence completed event (ACM-6: absence under
			// complete provenance is a legitimate, replayable posture).
			e2 := absentConfidenceEvent(t, testEventIDCompletedAbsent)
			ec2, err := Complete(e2)
			if err != nil {
				t.Fatalf("complete absent-confidence event: %v", err)
			}
			before2, err := ReplayPrepare(ec2)
			if err != nil {
				t.Fatalf("replay prepare absent-confidence completed event: %v", err)
			}
			if before2.ConfidencePresent {
				t.Fatal("absent-confidence event replay inputs carry confidence")
			}
			if _, err := Persist(h.primary, ec2, registerRev); err != nil {
				t.Fatalf("persist absent-confidence completed event: %v", err)
			}

			resolve := func(t *testing.T, id string) gen.UnderstandingEvent {
				t.Helper()
				got, err := Resolve(h.reload(t), id)
				if err != nil {
					t.Fatalf("resolve %s from reloaded provider: %v", id, err)
				}
				return got
			}

			// Reloaded completed record still refuses mutation: the
			// completion boundary is enforced on records recovered from
			// persistence, not only on in-memory construction.
			got1 := resolve(t, testEventIDCompleted)
			if got1.Lifecycle != LifecycleCompleted {
				t.Fatalf("reloaded lifecycle = %q, want Completed", got1.Lifecycle)
			}
			if _, err := WithMetadata(got1, map[string]any{"post-reload": "mutation"}); !store.IsET1(err) {
				t.Fatalf("post-reload mutation = %v, want ET-1 typed refusal", err)
			}

			// Replay fidelity: the completed record's replay-anchor
			// projection survives Persist → reload → ReplayPrepare exactly.
			after1, err := ReplayPrepare(got1)
			if err != nil {
				t.Fatalf("replay prepare reloaded completed event: %v", err)
			}
			if !replayInputsEqual(before1, after1) {
				t.Fatalf("completed-event round trip lost contract information: %+v vs %+v", before1, after1)
			}

			// Absent confidence replays as Absent — never inferred (ACM-5).
			got2 := resolve(t, testEventIDCompletedAbsent)
			after2, err := ReplayPrepare(got2)
			if err != nil {
				t.Fatalf("replay prepare reloaded absent-confidence event: %v", err)
			}
			if after2.ConfidencePresent {
				t.Fatal("replay inferred confidence for an absent-confidence record")
			}
			if !replayInputsEqual(before2, after2) {
				t.Fatalf("absent-confidence round trip lost contract information: %+v vs %+v", before2, after2)
			}

			// Persistence backstop: the insert-only admission pipeline
			// refuses any second write of the completed identity, whatever
			// the revision — the single Persist of the completed record is
			// terminal by construction.
			dup, err := Persist(h.primary, got1, registerRev+1)
			if err == nil || !store.IsET1(err) {
				t.Fatalf("duplicate persist of completed event = %v (ref %+v), want ET-1 typed refusal", err, dup)
			}
		})
	}
}
