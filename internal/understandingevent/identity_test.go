package understandingevent

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
)

// WS-B-2 M-B2-1 · RAT-B2-1 (Understanding Event half): event identity is
// declared by the caller (DG-08 DP-ID-A). NewEvent accepts any opaque
// declared identifier — canonical ULID and corpus kebab-case are equally
// valid; no structure is policed — and refuses the empty and retired
// placeholder identities with typed ET-1 errors.
func TestMB21EventIdentityDeclared(t *testing.T) {
	validIDs := []string{
		"fa-understanding-event-300",
		"01JZK4M8Q9VW2XRYB3N5ACD6EH", // canonical ULID (IA-01 §2.2 form)
		"event-kebab-case-id",
	}
	for _, id := range validIDs {
		e, err := NewEvent(id)
		if err != nil {
			t.Fatalf("NewEvent(%q) refused a declared identity: %v", id, err)
		}
		if e.Id != id {
			t.Fatalf("NewEvent(%q) altered the declared identity: got %q", id, e.Id)
		}
	}

	refusals := []struct {
		name, id, discloses string
	}{
		{"empty identity", "", "non-empty"},
		{"whitespace identity", "   ", "non-empty"},
		{"retired placeholder", PlaceholderIdentity, "retired"},
	}
	for _, r := range refusals {
		t.Run(r.name, func(t *testing.T) {
			_, err := NewEvent(r.id)
			if err == nil || !store.IsET1(err) {
				t.Fatalf("NewEvent(%q) refusal is not typed ET-1: %v", r.id, err)
			}
			if !strings.Contains(err.Error(), r.discloses) {
				t.Fatalf("refusal does not disclose %q: %v", r.discloses, err)
			}
		})
	}
}

// The package placeholder constant is single-sourced to the canonical
// identity-layer constant (WS-B-2 M-B2-1): one spelling across the estate.
func TestMB21PlaceholderSingleSourced(t *testing.T) {
	if PlaceholderIdentity != identity.RetiredUnderstandingEventPlaceholder {
		t.Fatalf("PlaceholderIdentity = %q, want the canonical identity constant %q",
			PlaceholderIdentity, identity.RetiredUnderstandingEventPlaceholder)
	}
}

// runMB21IdentitySuite executes the RAT-B2-1A/B suite against one certified
// provider: declared identity persists, resolves, survives reload and
// carries through replay preparation and replay loading unchanged.
func runMB21IdentitySuite(t *testing.T, h persistenceHarness) {
	t.Helper()

	ids := []string{"fa-understanding-event-300", "fa-understanding-event-301", "fa-understanding-event-302"}
	for _, id := range ids {
		ec := completedEventWithID(t, id)
		ref, err := Persist(h.primary, ec, registerRev)
		if err != nil {
			t.Fatalf("persist %s: %v", id, err)
		}
		// RAT-B2-1A: resolution returns the declared identity.
		if ref.ID != id || ref.Class != ClassUnderstandingEvent {
			t.Fatalf("persist ref = %s, want %s/%s", ref.String(), ClassUnderstandingEvent, id)
		}
		got, err := Resolve(h.primary, id)
		if err != nil {
			t.Fatalf("resolve %s: %v", id, err)
		}
		if got.Id != id {
			t.Fatalf("resolved identity = %q, want %q", got.Id, id)
		}
		present, err := Query(h.primary, id)
		if err != nil || !present {
			t.Fatalf("query %s = (%v, %v), want true", id, present, err)
		}
	}

	// RAT-B2-1B: identity remains stable across reload, replay preparation
	// and replay loading.
	for _, id := range ids {
		reloaded := h.reload(t)
		got, err := Resolve(reloaded, id)
		if err != nil {
			t.Fatalf("resolve %s after reload: %v", id, err)
		}
		if got.Id != id {
			t.Fatalf("reloaded identity = %q, want %q", got.Id, id)
		}

		inputs, err := ReplayLoad(h.primary, id)
		if err != nil {
			t.Fatalf("replay load %s: %v", id, err)
		}
		if inputs.EventID != id {
			t.Fatalf("replay inputs identity = %q, want %q", inputs.EventID, id)
		}
	}

	refs, err := Enumerate(h.primary)
	if err != nil {
		t.Fatalf("enumerate: %v", err)
	}
	seen := map[string]bool{}
	for _, ref := range refs {
		seen[ref.ID] = true
	}
	for _, id := range ids {
		if !seen[id] {
			t.Fatalf("enumerate does not surface declared identity %s", id)
		}
	}
}

// TestMB21EventIdentityProviderEquivalence runs the identity suite against
// each certified provider.
func TestMB21EventIdentityProviderEquivalence(t *testing.T) {
	for _, name := range []string{"filesystem", "sqlite", "postgres"} {
		name := name
		t.Run(name, func(t *testing.T) {
			runMB21IdentitySuite(t, openPersistenceHarness(t, name))
		})
	}
}
