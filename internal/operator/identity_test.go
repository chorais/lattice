package operator

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// WS-B-2 M-B2-1 · RAT-B2-1 (engram-candidate half): craft records carry the
// declared identity (DG-08 DP-ID-A). The record's persisted identity is
// exactly the identity the caller declared — ULID and kebab-case opaque
// forms are equally valid, and no structure is policed.
func TestMB21EngramIdentityDeclared(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the declared event reference must resolve —
	// persist the producing event first.
	ec := completedAttributedEvent(t, "ue-ident-001")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	for _, id := range []string{"engram-ident-001", "01JZK4M8Q9VW2XRYB3N5ACD6EH"} {
		ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{ID: id, Name: "Declared identity engram", UnderstandingEvent: "ue-ident-001"}))
		if err != nil {
			t.Fatalf("craft engram with declared identity %q: %v", id, err)
		}
		if ref.ID != id || ref.Class != ClassEngram {
			t.Fatalf("craft ref = %s, want %s/%s", ref.String(), ClassEngram, id)
		}
		// Identity stability: the persisted record answers to the declared
		// identity exactly.
		doc, err := s.Store.Retrieve(store.RecordRef{Class: ClassEngram, ID: id})
		if err != nil {
			t.Fatalf("retrieve engram %q by declared identity: %v", id, err)
		}
		if !strings.Contains(string(doc), id) {
			t.Fatalf("persisted document does not carry declared identity %q", id)
		}
	}
}

// Typed refusal surfaces at the craft paths (WS-B-2 M-B2-1, DP-ID-A): an
// empty declared identity is refused with a typed ET-1 error, and the
// refusal discloses the identity-by-declaration doctrine. Session-level
// paths derive successor/tombstone identities (deriveID), so the refusal
// surface is exercised at the craft functions directly.
func TestMB21CraftRefusesEmptyDeclaredIdentity(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): an empty declared identity defers the identity
	// ownership check, so event resolution would fire first — resolve the
	// event so the DP-ID-A refusal is what this pin exercises.
	ec := completedAttributedEvent(t, "ue-ident-002")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}

	paths := []struct {
		name string
		run  func() error
	}{
		{"CraftCreate", func() error {
			_, err := s.Create(ClassEngram, CreateRequest{ID: "", Name: "Anonymous", UnderstandingEvent: "ue-ident-002"})
			return err
		}},
		{"CraftSuccessor", func() error {
			_, err := CraftSuccessor(s.Revision(), ClassAssertion, CreateRequest{ID: "asrt-ident-succ", Statement: "Successor."}, "", store.RecordRef{Class: ClassAssertion, ID: "asrt-ident-pred"})
			return err
		}},
		{"CraftTombstone", func() error {
			_, err := CraftTombstone(s.Revision(), ClassPerspective, "", "persp-ident-target", "", "", "")
			return err
		}},
	}
	for _, p := range paths {
		t.Run(p.name, func(t *testing.T) {
			err := p.run()
			if err == nil || !store.IsET1(err) {
				t.Fatalf("%s refusal for empty declared identity is not typed ET-1: %v", p.name, err)
			}
			if !strings.Contains(err.Error(), "DP-ID-A") {
				t.Fatalf("%s refusal does not disclose identity-by-declaration: %v", p.name, err)
			}
		})
	}
}

// The retired placeholder is refused at every craft path that would emit it
// as a declared record identity (DP-UE-E/DP-UE-F; canonical constant
// single-sourced in the identity layer, WS-B-2 M-B2-1).
func TestMB21CraftRefusesRetiredPlaceholder(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassPerspective, CreateRequest{ID: "fa-understanding-event-000", Purpose: "Placeholder identity"})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("craft with retired placeholder identity succeeded or is untyped: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassPerspective, ID: "fa-understanding-event-000"}); present {
		t.Fatalf("refused placeholder identity was persisted")
	}
}
