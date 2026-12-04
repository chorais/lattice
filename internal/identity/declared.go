package identity

import (
	"strings"

	"github.com/chorais/lattice/internal/store"
)

// RetiredUnderstandingEventPlaceholder is the retired F:14 placeholder
// Understanding Event identifier (DP-UE-E/DP-UE-F). It is the canonical
// constant for the retired placeholder across the estate: construction
// surfaces refuse it in any newly declared identity; it remains only as
// historical evidence.
const RetiredUnderstandingEventPlaceholder = "fa-understanding-event-000"

// DeclaredIdentity is a record identity under DP-ID-A (Identity by
// Declaration): record identity is declared by the caller and carried by
// the record. F:15 holds no issuance authority — nothing in this package
// mints, generates or polices identifier structure. Identifiers are opaque
// (ADR-0146 AM-1): canonical ULIDs and kebab-case corpus conventions are
// equally valid, and this package validates none of that structure.
type DeclaredIdentity struct {
	// Class is the record class (e.g. FA-UNDERSTANDING-EVENT, FA-ENGRAM).
	Class string
	// ID is the declared, opaque record identifier.
	ID string
}

// Declare returns a DeclaredIdentity, enforcing the only constraints F:15
// places on a declared identity:
//
//   - the class must be non-empty (an identity without a class cannot be
//     addressed as a record);
//   - the identifier must be non-empty and not whitespace-only;
//   - the identifier must not be the retired Understanding Event
//     placeholder (DP-UE-E/DP-UE-F).
//
// Refusals are typed ET-1 contract errors. No structural or format
// validation is performed: identity is declared, never minted (DG-08
// DP-ID-A; IA-01 §15 issuance is out of contract scope).
func Declare(class, id string) (DeclaredIdentity, error) {
	if strings.TrimSpace(class) == "" {
		return DeclaredIdentity{}, store.ET1("declare-identity", "", "Class", "record class must be non-empty for a declared identity (DG-08 DP-ID-A)")
	}
	if strings.TrimSpace(id) == "" {
		return DeclaredIdentity{}, store.ET1("declare-identity", "", "Id", "record identity is declared by the caller and must be non-empty (DG-08 DP-ID-A)")
	}
	if id == RetiredUnderstandingEventPlaceholder {
		return DeclaredIdentity{}, store.ET1("declare-identity", "", "Id", "the placeholder identity "+RetiredUnderstandingEventPlaceholder+" is retired (DP-UE-E/DP-UE-F); every identity-bearing record carries a declared identity")
	}
	return DeclaredIdentity{Class: class, ID: id}, nil
}

// Ref maps the declared identity to its persistence-layer record
// reference.
func (d DeclaredIdentity) Ref() store.RecordRef {
	return store.RecordRef{Class: d.Class, ID: d.ID}
}

// String renders the declared identity in the persistence-layer reference
// form Class/ID.
func (d DeclaredIdentity) String() string {
	return d.Ref().String()
}
