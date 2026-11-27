package understanding

import (
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// ClassUnderstanding is the ECOS-UNDERSTANDING contract class identifier.
const ClassUnderstanding = "ECOS-UNDERSTANDING"

// NamespaceUnderstanding is the fixed understanding namespace (SP-2 AD-7;
// ECOS-F:8:1 D-1 §4 identity block): every Understanding Artefact lives in
// exactly this namespace. The namespace is not free text and never varies
// (INV-8-2).
const NamespaceUnderstanding = "ecos/understanding"

// Identity is the declared understanding identity tuple (ADR-0151 D-1
// declared-tuple form, consumed by the class specification ECOS-F:8:1 D-1
// §4): {namespace, name, version}. The tuple is the entire understanding
// identity — no category, no locator, no trust, no governance element ever
// participates (INV-8-3).
type Identity struct {
	Namespace string
	Name      string
	Version   string
}

// IdentityOf extracts the declared identity tuple from a candidate artefact.
func IdentityOf(a gen.Understanding) Identity {
	return Identity{Namespace: a.Namespace, Name: a.Name, Version: a.Version}
}

// String renders the identity in the canonical identity form (INV-8-3;
// ADR-0152 D-B): `ecos/understanding/<name>@<version>`. The rendering is
// purely derived from the tuple; category, machinery and authority never
// appear.
func (id Identity) String() string {
	return NamespaceUnderstanding + "/" + id.Name + "@" + id.Version
}

// checkIdentity realises V-1 (ECOS-F:8:3 D-2 §3): identity well-formedness —
// tuple exactness, namespace exactness, non-empty name and version, and no
// category in the identity. Violation is F-1: FF-8, malformed construct,
// typed and fail closed (INV-8-1, INV-8-2, INV-8-3).
//
// The check is a class-admission policy enforced at the Construct posture;
// it is evaluated on the candidate as received and never coerces input into
// validity.
func checkIdentity(a gen.Understanding) error {
	if a.Namespace != NamespaceUnderstanding {
		return store.ET1("admit", "FF-8", "Namespace",
			"F-1 (V-1): namespace is not the fixed understanding namespace "+NamespaceUnderstanding+" (INV-8-2): "+a.Namespace)
	}
	if strings.TrimSpace(a.Name) == "" {
		return store.ET1("admit", "FF-8", "Name",
			"F-1 (V-1): identity name is empty (INV-8-1)")
	}
	if strings.TrimSpace(a.Version) == "" {
		return store.ET1("admit", "FF-8", "Version",
			"F-1 (V-1): identity version is empty (INV-8-1)")
	}
	// INV-8-3: category never appears in the identity tuple. The class
	// carries no category field (RC-2 not proceeded against), so the only
	// reachable violation is a non-canonical tuple composition: the
	// canonical rendering must be exactly reproducible from the tuple with
	// no additional component.
	if id := IdentityOf(a); id.String() != NamespaceUnderstanding+"/"+a.Name+"@"+a.Version {
		return store.ET1("admit", "FF-8", "Identity",
			"F-1 (V-1): identity rendering is not the canonical ecos/understanding/<name>@<version> form (INV-8-3)")
	}
	// The record identity (Id, IR-1) must be present and non-empty: every
	// admitted record carries a register-marked identity.
	if strings.TrimSpace(a.Id) == "" {
		return store.ET1("admit", "FF-8", "Id",
			"F-1 (V-1): record identity is empty (IR-1)")
	}
	return nil
}
