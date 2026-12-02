// Layer 1 — Identity (F14-2B-D1 Identity Model).
//
// A lattice identity is opaque and location-independent (ADR-0146 AM-1,
// AM-7): it names a durable object without naming where it is stored,
// which provider holds it, or what authority governs it. An identity never
// encodes authority: two identities that render identically ARE the same
// identity regardless of which estate renders them, and no identity string
// grants any capability.
package addressing

import (
	"fmt"
	"strings"
)

// Identity is the layer-1 object identity: namespace/name with an optional
// version. The namespace component is the designation carrier (AM-4): an
// absent namespace is local-only; the namespace "core" names the local
// single authority domain's presentation handle. The register declares no
// version dimension for any class, so rendering always omits the version
// (a parsed version is carried but never canonical).
type Identity struct {
	Namespace string
	Name      string
	Version   string
}

// ParseIdentity parses "name", "namespace/name" or "namespace/name@version".
// It refuses: empty components, embedded "@" in a name, embedded "/" beyond
// the single namespace separator, whitespace-only components.
func ParseIdentity(raw string) (Identity, error) {
	id := Identity{}
	if raw == "" {
		return Identity{}, fmt.Errorf("identity: empty identity; fail closed")
	}
	rest := raw
	if at := strings.LastIndex(rest, "@"); at >= 0 {
		id.Version = rest[at+1:]
		rest = rest[:at]
		if id.Version == "" {
			return Identity{}, fmt.Errorf("identity: %q carries an empty version component; fail closed", raw)
		}
	}
	parts := strings.SplitN(rest, "/", 2)
	switch len(parts) {
	case 1:
		if parts[0] == "" {
			return Identity{}, fmt.Errorf("identity: %q carries an empty name; fail closed", raw)
		}
		id.Name = parts[0]
	case 2:
		if parts[0] == "" || parts[1] == "" {
			return Identity{}, fmt.Errorf("identity: %q carries an empty namespace or name; fail closed", raw)
		}
		if strings.Contains(parts[1], "/") {
			return Identity{}, fmt.Errorf("identity: %q carries more than one namespace separator; fail closed", raw)
		}
		id.Namespace = parts[0]
		id.Name = parts[1]
	}
	return id, nil
}

// String renders the canonical identity form. The version is never
// rendered: the register declares no version dimension for any class, so
// version-bearing renderings would imply a record model that does not exist.
func (i Identity) String() string {
	if i.Namespace == "" {
		return i.Name
	}
	return i.Namespace + "/" + i.Name
}

// Local reports whether the identity is local-only (absent designation,
// AM-4) or names the local domain designation. Only these are resolvable
// in the single-estate posture.
func (i Identity) Local() bool {
	return i.Namespace == "" || i.Namespace == LocalDesignation
}

// Opaque reports whether the identity is fully opaque (no designation
// component at all).
func (i Identity) Opaque() bool { return i.Namespace == "" }

// LocalDesignation is the presentation handle of the local single
// authority domain (ADR-0145 DT-6, E-2 Q2). The handle confers nothing.
const LocalDesignation = "core"

// RegistryDesignation is the designation carried by the reserved registry
// modes (the canonical contract register's local realisation).
const RegistryDesignation = "canonical-contract-register"
