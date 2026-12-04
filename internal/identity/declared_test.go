package identity

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// RAT-B2-1 (declared-identity half): a declared identity is accepted in any
// opaque form and carries its class and id through Ref/String.
func TestDeclareAcceptsOpaqueIdentifiers(t *testing.T) {
	valid := []struct {
		class, id string
	}{
		{"FA-UNDERSTANDING-EVENT", "fa-understanding-event-300"},
		{"FA-UNDERSTANDING-EVENT", "01JZK4M8Q9VW2XRYB3N5ACD6EH"},
		{"FA-ENGRAM", "engram-kebab-case-id"},
		{"FA-ASSERTION", "a"},
		{"FA-LENS", "01JZK4M8Q9VW2XRYB3N5ACD6EH"},
	}
	for _, v := range valid {
		d, err := Declare(v.class, v.id)
		if err != nil {
			t.Fatalf("Declare(%q, %q) refused a declared identity: %v", v.class, v.id, err)
		}
		if d.Class != v.class || d.ID != v.id {
			t.Fatalf("Declare(%q, %q) altered identity: got %+v", v.class, v.id, d)
		}
		wantRef := store.RecordRef{Class: v.class, ID: v.id}
		if d.Ref() != wantRef {
			t.Fatalf("Ref() = %+v, want %+v", d.Ref(), wantRef)
		}
		if want := v.class + "/" + v.id; d.String() != want {
			t.Fatalf("String() = %q, want %q", d.String(), want)
		}
	}
}

// Typed refusals: empty class, empty/whitespace-only id, retired placeholder.
// Every refusal is a typed ET-1 contract error (WS-B-2 typed error paths).
func TestDeclareRefusals(t *testing.T) {
	refusals := []struct {
		name      string
		class, id string
		field     string
		discloses string
	}{
		{"empty class", "", "fa-understanding-event-300", "Class", "non-empty"},
		{"whitespace class", "   ", "fa-understanding-event-300", "Class", "non-empty"},
		{"empty id", "FA-UNDERSTANDING-EVENT", "", "Id", "non-empty"},
		{"whitespace id", "FA-UNDERSTANDING-EVENT", "   ", "Id", "non-empty"},
		{"tab id", "FA-UNDERSTANDING-EVENT", "\t", "Id", "non-empty"},
		{"retired placeholder", "FA-UNDERSTANDING-EVENT", RetiredUnderstandingEventPlaceholder, "Id", "retired"},
	}
	for _, r := range refusals {
		t.Run(r.name, func(t *testing.T) {
			_, err := Declare(r.class, r.id)
			if err == nil {
				t.Fatalf("Declare(%q, %q) succeeded, want typed refusal", r.class, r.id)
			}
			if !store.IsET1(err) {
				t.Fatalf("refusal is not a typed ET-1 error: %v", err)
			}
			if !strings.Contains(err.Error(), r.discloses) {
				t.Fatalf("refusal does not disclose %q: %v", r.discloses, err)
			}
		})
	}
}

// The canonical placeholder constant matches its retired spelling exactly
// (single-sourced with understandingevent.PlaceholderIdentity).
func TestRetiredPlaceholderSpelling(t *testing.T) {
	if RetiredUnderstandingEventPlaceholder != "fa-understanding-event-000" {
		t.Fatalf("retired placeholder = %q, want the F:14 corpus spelling", RetiredUnderstandingEventPlaceholder)
	}
}
