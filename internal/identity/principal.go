package identity

import (
	"strings"

	"github.com/chorais/lattice/internal/store"
)

// Principal kinds (F18-1-A). User and service principals are distinct
// first-class kinds: a service account is not a user with a different
// label, and a service credential must never act as an arbitrary user
// (SEC-07/SA-04; delegated as-user execution is F18-2 scope).
const (
	KindUser    = "user"
	KindService = "service"
)

// Principal lifecycle states (F18-1-A). Deactivation is terminal: a
// deactivated principal keeps its stable identifier for historical
// provenance but can never authenticate again.
const (
	StatusActive      = "active"
	StatusSuspended   = "suspended"
	StatusDeactivated = "deactivated"
)

// Identity record classes. The identity store files only these classes;
// every other class — in particular knowledge (FA-*) and governance
// (FB-*) classes — is refused. This is the enforceable logical boundary
// between identity storage and knowledge/authority storage (F18-1-AC-02,
// SEC-16): credential material cannot be filed under a knowledge class,
// and authority records cannot be smuggled into the identity store.
const (
	ClassIdentityPrincipal  = "ID-IDENTITY-PRINCIPAL"
	ClassCredentialVerifier = "ID-CREDENTIAL-VERIFIER"
)

// identityRecordClasses is the closed class set the identity store
// accepts. The open set is deliberately tiny: anything else is a foreign
// record trying to enter identity storage.
var identityRecordClasses = map[string]bool{
	ClassIdentityPrincipal:  true,
	ClassCredentialVerifier: true,
}

// IsIdentityRecordClass reports whether class belongs to the identity
// store's closed class set.
func IsIdentityRecordClass(class string) bool {
	return identityRecordClasses[class]
}

// Principal is a governed principal identity (F18-1-A). The identifier is
// declared by the caller (DP-ID-A: identity is declared, never minted) and
// is stable across lifecycle changes: suspension and deactivation never
// rewrite or retire the identifier, so historical provenance that
// references the principal remains resolvable without exposing any
// credential material.
type Principal struct {
	// ID is the declared, stable principal identifier.
	ID string
	// Kind is KindUser or KindService.
	Kind string
	// Status is the lifecycle state: StatusActive, StatusSuspended or
	// StatusDeactivated.
	Status string
	// OwnerID is the accountable owner. Mandatory for service principals
	// (F18-1-D: every service account has an accountable owner);
	// self-ownership is refused.
	OwnerID string
	// Purpose is the declared purpose. Mandatory for service principals.
	Purpose string
}

// ValidatePrincipal enforces the F18-1 principal contract. Refusals are
// typed ET-1 contract errors.
func ValidatePrincipal(p Principal) error {
	if strings.TrimSpace(p.ID) == "" {
		return store.ET1("principal", ClassIdentityPrincipal, "Id", "principal identity is declared by the caller and must be non-empty (DP-ID-A; F18-1-A)")
	}
	switch p.Kind {
	case KindUser, KindService:
	default:
		return store.ET1("principal", ClassIdentityPrincipal, "Kind", "principal kind must be "+KindUser+" or "+KindService+"; got "+strconvQuote(p.Kind))
	}
	switch p.Status {
	case StatusActive, StatusSuspended, StatusDeactivated:
	default:
		return store.ET1("principal", ClassIdentityPrincipal, "Status", "principal status must be active, suspended or deactivated; got "+strconvQuote(p.Status))
	}
	if p.Kind == KindService {
		if strings.TrimSpace(p.OwnerID) == "" {
			return store.ET1("principal", ClassIdentityPrincipal, "OwnerId", "a service principal must name an accountable owner (F18-1-D)")
		}
		if p.OwnerID == p.ID {
			return store.ET1("principal", ClassIdentityPrincipal, "OwnerId", "a service principal cannot be its own accountable owner")
		}
		if strings.TrimSpace(p.Purpose) == "" {
			return store.ET1("principal", ClassIdentityPrincipal, "Purpose", "a service principal must carry an explicit declared purpose (F18-1-D)")
		}
	}
	return nil
}

// strconvQuote is a local quote helper keeping this file free of a fmt
// dependency for error text only.
func strconvQuote(s string) string {
	return `"` + s + `"`
}
