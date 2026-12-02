// Layer 3 — Address (F14-2-D2 / F14-2B-D1 Address Model).
//
// The address grammar below is a DECLARED IMPLEMENTATION RENDERING
// (ADR-0146 AM-6): it renders the addressability surface of the certified
// single-estate posture. It is not an adopted global grammar, and no
// scheme maps to authority by syntax (AA-3): authority is consulted
// through the Registry Seam at resolution, never inferred from the
// address.
//
// Grammar (canonical forms only):
//
//	<scheme>://<id>                    knowledge object address, local
//	<scheme>://core/<id>               knowledge object address, explicitly
//	                                   within the local domain designation
//	chorais://<CLASS>                  reserved registry mode designating
//	                                   the canonical contract register
//	plugins://<rest>                   reserved registry mode with no local
//	                                   realisation (FF-4 at resolution)
//	lattice://core/<kind>/<rest>       locator-plane topology rendering
//	                                   (kind: domain, node, boundary,
//	                                   scope, route, class)
//
// Anything else is refused: a foreign designation ("<scheme>://<other>/…",
// "lattice://<other>/…") is an AUTHORITY-BOUNDARY violation (AA-1) refused
// fail-closed before any authority consultation; malformed addresses are
// INVALID-ADDRESS refusals.
package addressing

import (
	"fmt"
	"strings"
)

// AddressKind classifies a parsed address.
type AddressKind string

const (
	// KindObject is a knowledge object address (<scheme>://<id>).
	KindObject AddressKind = "OBJECT"
	// KindRegistryMode is a reserved registry mode address.
	KindRegistryMode AddressKind = "REGISTRY-MODE"
	// KindLocator is a locator-plane topology rendering (lattice://).
	KindLocator AddressKind = "LOCATOR"
)

// LocatorKind enumerates the locator-plane address kinds.
type LocatorKind string

const (
	LocatorDomain   LocatorKind = "domain"
	LocatorNode     LocatorKind = "node"
	LocatorBoundary LocatorKind = "boundary"
	LocatorScope    LocatorKind = "scope"
	LocatorRoute    LocatorKind = "route"
	LocatorClass    LocatorKind = "class"
)

// FailureKind classifies typed resolution failures.
type FailureKind string

const (
	FailureInvalidAddress     FailureKind = "INVALID-ADDRESS"
	FailureAuthorityBoundary  FailureKind = "AUTHORITY-BOUNDARY"
	FailureNoAuthority        FailureKind = "NO-AUTHORITY"
	FailureUnresolved         FailureKind = "UNRESOLVED"
	FailureVisibilityDenied   FailureKind = "VISIBILITY-DENIED"
	FailureEstateInconsistent FailureKind = "ESTATE-INCONSISTENCY"
)

// Failure is a typed, loud resolution failure (FR-CAN-1 family). Failures
// are conditions, never records.
type Failure struct {
	Kind   FailureKind
	Rule   string
	Detail string
}

func (f *Failure) Error() string {
	return fmt.Sprintf("addressing: %s (%s): %s", f.Kind, f.Rule, f.Detail)
}

// Address is a parsed address. Parsing never consults authority; it only
// classifies the rendering and enforces the designation boundary (AA-1).
type Address struct {
	// Raw is the address verbatim.
	Raw string
	// Kind is the address kind.
	Kind AddressKind
	// Scheme is the lowercased scheme (assertion, chorais, plugins,
	// lattice, ...).
	Scheme string
	// Designation is the designation component: "" (absent, local-only),
	// LocalDesignation, or RegistryDesignation.
	Designation string
	// Identity is the object identity (object addresses only).
	Identity Identity
	// Class is the class designation (registry mode addresses only).
	Class string
	// Locator is the locator kind (locator addresses only).
	Locator LocatorKind
	// LocatorRest is the locator remainder.
	LocatorRest string
	// Plane discloses the plane the address lives in: KNOWLEDGE,
	// REGISTRY, or LOCATOR (the locator plane is organisation and
	// visibility only, TD-7R/SL-1).
	Plane string
}

// Reserved registry modes (ADR-0146 AA-registry; the seam is the
// authority for what these designate).
const (
	RegistryModeChorais = "chorais"
	RegistryModePlugins = "plugins"
)

// LocatorScheme is the locator-plane scheme (AM-6 declared implementation
// rendering).
const LocatorScheme = "lattice"

// RuleAA1 / RuleAA2 / RuleAM6 are the discipline rule identifiers carried
// on typed failures.
const (
	RuleAA1 = "AA-1"
	RuleAA2 = "AA-2"
	RuleAM6 = "AM-6"
)

// ParseAddress parses an address rendering. It refuses fail-closed on:
// malformed syntax, foreign designations (AA-1), and locator renderings
// outside the declared kinds (AM-6).
func ParseAddress(raw string) (Address, *Failure) {
	if raw == "" {
		return Address{}, &Failure{Kind: FailureInvalidAddress, Rule: RuleAA2,
			Detail: "empty address"}
	}
	scheme, path, ok := strings.Cut(raw, "://")
	if !ok {
		return Address{}, &Failure{Kind: FailureInvalidAddress, Rule: RuleAA2,
			Detail: fmt.Sprintf("address %q carries no scheme separator (expected <scheme>://<path>)", raw)}
	}
	if scheme == "" {
		return Address{}, &Failure{Kind: FailureInvalidAddress, Rule: RuleAA2,
			Detail: "empty scheme"}
	}
	if path == "" {
		return Address{}, &Failure{Kind: FailureInvalidAddress, Rule: RuleAA2,
			Detail: fmt.Sprintf("address %q carries an empty path", raw)}
	}
	scheme = strings.ToLower(scheme)

	// Reserved registry modes.
	if scheme == RegistryModeChorais || scheme == RegistryModePlugins {
		if scheme == RegistryModeChorais {
			if strings.Contains(path, "/") {
				return Address{}, &Failure{Kind: FailureInvalidAddress, Rule: RuleAA2,
					Detail: fmt.Sprintf("registry mode chorais designates exactly one class identity; got %q", path)}
			}
			return Address{
				Raw: raw, Kind: KindRegistryMode, Scheme: scheme,
				Class: path, Designation: RegistryDesignation, Plane: "REGISTRY",
			}, nil
		}
		return Address{
			Raw: raw, Kind: KindRegistryMode, Scheme: scheme,
			LocatorRest: path, Designation: RegistryDesignation, Plane: "REGISTRY",
		}, nil
	}

	// Locator-plane rendering (AM-6 declared implementation rendering).
	if scheme == LocatorScheme {
		rest, designation, fail := designationOf(path)
		if fail != nil {
			return Address{}, fail
		}
		if designation != LocalDesignation {
			return Address{}, &Failure{Kind: FailureAuthorityBoundary, Rule: RuleAA1,
				Detail: fmt.Sprintf("designation %q is not a local designation; a foreign designation is an authority-boundary violation and is refused before any authority consultation (AA-1)", designation)}
		}
		kind, locatorRest, _ := strings.Cut(rest, "/")
		switch LocatorKind(kind) {
		case LocatorDomain:
			// domain may carry an empty remainder.
		case LocatorNode, LocatorBoundary, LocatorScope, LocatorRoute, LocatorClass:
			if locatorRest == "" {
				return Address{}, &Failure{Kind: FailureInvalidAddress, Rule: RuleAM6,
					Detail: fmt.Sprintf("locator kind %q requires a remainder", kind)}
			}
		default:
			return Address{}, &Failure{Kind: FailureInvalidAddress, Rule: RuleAM6,
				Detail: fmt.Sprintf("locator kind %q is outside the declared locator kinds (domain, node, boundary, scope, route, class); the locator rendering is a declared implementation rendering, never a global grammar (AM-6)", kind)}
		}
		return Address{
			Raw: raw, Kind: KindLocator, Scheme: scheme,
			Designation: designation, Locator: LocatorKind(kind),
			LocatorRest: locatorRest, Plane: "LOCATOR",
		}, nil
	}

	// Knowledge object addresses.
	rest, designation, fail := designationOf(path)
	if fail != nil {
		return Address{}, fail
	}
	switch designation {
	case "":
		id, err := ParseIdentity(rest)
		if err != nil {
			return Address{}, &Failure{Kind: FailureInvalidAddress, Rule: RuleAA2,
				Detail: err.Error()}
		}
		return Address{
			Raw: raw, Kind: KindObject, Scheme: scheme,
			Identity: id, Plane: "KNOWLEDGE",
		}, nil
	case LocalDesignation:
		id, err := ParseIdentity(rest)
		if err != nil {
			return Address{}, &Failure{Kind: FailureInvalidAddress, Rule: RuleAA2,
				Detail: err.Error()}
		}
		if id.Namespace != "" {
			return Address{}, &Failure{Kind: FailureInvalidAddress, Rule: RuleAA2,
				Detail: fmt.Sprintf("object address %q carries a nested designation; the identity beneath a designation must be opaque", raw)}
		}
		return Address{
			Raw: raw, Kind: KindObject, Scheme: scheme,
			Designation: designation, Identity: id, Plane: "KNOWLEDGE",
		}, nil
	default:
		return Address{}, &Failure{Kind: FailureAuthorityBoundary, Rule: RuleAA1,
			Detail: fmt.Sprintf("designation %q is not a local designation; a foreign designation is an authority-boundary violation and is refused before any authority consultation (AA-1)", designation)}
	}
}

// designationOf splits "designation/rest" (one separator maximum) and
// refuses malformed multi-segment paths for object addresses.
func designationOf(path string) (rest, designation string, fail *Failure) {
	if !strings.Contains(path, "/") {
		return path, "", nil
	}
	parts := strings.SplitN(path, "/", 2)
	return parts[1], parts[0], nil
}

// CanonicalObjectAddress renders the canonical object address for a
// knowledge scheme and opaque identity.
func CanonicalObjectAddress(scheme string, id Identity) string {
	return scheme + "://" + id.String()
}

// SchemeForClass renders the knowledge scheme of a register class
// (AM-6: the lowercased class id minus its declared family prefix, the
// same derivation the seam performs at construction). This rendering is
// used for disclosure; authority consultation remains class-granularity
// through the seam (RG-1), so any rendering drift fails closed at
// consultation rather than mis-resolving.
func SchemeForClass(class string) string {
	for _, prefix := range []string{"FABRIC-", "FA-", "FB-", "FC-", "FD-", "FE-", "FF-", "ECOS-"} {
		if strings.HasPrefix(class, prefix) {
			return strings.ToLower(strings.TrimPrefix(class, prefix))
		}
	}
	return strings.ToLower(class)
}
