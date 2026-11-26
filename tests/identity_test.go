// PL-1 identity-schema conformance tests (REGISTRY-ARCHITECTURE
// AUTHORITY-REAL-LAT-01): the ADR-0151 canonical identity triple
// {namespace, name, version} as derived by the register-generation
// machinery. The triple is the identity OF a record, never a storage key:
// records remain keyed by contract class + ULID (store.RecordRef), and
// identity is independent of location, address, authority and topology.
package tests

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	latticecontracts "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

// currentRegisterRevision reads the authoritative register revision from the
// register itself — tests never hardcode it (the Register is the sole
// contract authority; ADR-0140 Determination 11).
func currentRegisterRevision(t *testing.T) int {
	t.Helper()
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	return src.Register.Register.Revision
}

// TestIdentityTripleDerivation: every register class derives a canonical
// identity triple mechanically — namespace is the family qualifier (the
// "namespace, not type name" rule), name is the class remainder, version is
// the record's declared document revision — and renders the ratified
// namespace/name@version grammar (ADR-0151 D-1).
func TestIdentityTripleDerivation(t *testing.T) {
	rev := currentRegisterRevision(t)
	for _, classID := range latticecontracts.ContractClassIDs() {
		id, ok := latticecontracts.IdentityOf(classID, rev)
		if !ok {
			t.Fatalf("IdentityOf(%q, %d) failed for a register class: derivation must be total over the register", classID, rev)
		}
		hyphen := strings.Index(classID, "-")
		if hyphen < 0 {
			t.Fatalf("class %q carries no family qualifier", classID)
		}
		if id.Namespace != classID[:hyphen] {
			t.Fatalf("class %q: namespace %q, want family qualifier %q", classID, id.Namespace, classID[:hyphen])
		}
		if id.Name != classID[hyphen+1:] {
			t.Fatalf("class %q: name %q, want class remainder %q", classID, id.Name, classID[hyphen+1:])
		}
		if want := classID[:hyphen] + "/" + classID[hyphen+1:] + "@" + strconv.Itoa(rev); id.Canonical() != want {
			t.Fatalf("class %q: canonical identity %q, want %q", classID, id.Canonical(), want)
		}
		if strings.Contains(id.Namespace, "/") || strings.Contains(id.Name, "@") {
			t.Fatalf("class %q: identity components must be single-component (ADR-0152 D-G)", classID)
		}
	}

	// Spot checks across families, including the qualified fabric-label form
	// (FABRIC-FF-B keeps the FABRIC family prefix as namespace).
	spots := map[string]string{
		"FA-ASSERTION":          "FA/ASSERTION@" + strconv.Itoa(rev),
		"FB-GOVERNANCE-RECORDS": "FB/GOVERNANCE-RECORDS@" + strconv.Itoa(rev),
		"FABRIC-FF-B":           "FABRIC/FF-B@" + strconv.Itoa(rev),
	}
	for classID, want := range spots {
		id, ok := latticecontracts.IdentityOf(classID, rev)
		if !ok {
			t.Fatalf("IdentityOf(%q, %d) failed", classID, rev)
		}
		if id.Canonical() != want {
			t.Fatalf("IdentityOf(%q).Canonical() = %q, want %q", classID, id.Canonical(), want)
		}
	}
}

// TestIdentityVersionIsTheRecordVersionContract: version is the record's
// declared document revision (the record's version contract, WP-02 §6.1) —
// the same class at two supported revisions shares namespace and name and
// differs only in version; a new version is a new identity (ADR-0151 D-1).
// Derivation is fail-closed: unknown classes and unsupported revisions yield
// ok=false, never an invented identity.
func TestIdentityVersionIsTheRecordVersionContract(t *testing.T) {
	rev := currentRegisterRevision(t)
	earlier := rev - 1

	atRev, ok := latticecontracts.IdentityOf("FA-ASSERTION", rev)
	if !ok {
		t.Fatalf("IdentityOf at current revision %d failed", rev)
	}
	atEarlier, ok := latticecontracts.IdentityOf("FA-ASSERTION", earlier)
	if !ok {
		t.Fatalf("IdentityOf at supported revision %d failed", earlier)
	}
	if atRev.Namespace != atEarlier.Namespace || atRev.Name != atEarlier.Name {
		t.Fatalf("namespace/name must not vary with the declared revision: %+v vs %+v", atRev, atEarlier)
	}
	if atRev.Version != strconv.Itoa(rev) || atEarlier.Version != strconv.Itoa(earlier) {
		t.Fatalf("version must be the record's declared revision: got %q and %q", atRev.Version, atEarlier.Version)
	}
	if atRev.Canonical() == atEarlier.Canonical() {
		t.Fatalf("a new version is a new identity: %q rendered identically across revisions", atRev.Canonical())
	}

	for _, bad := range []int{0, -1, 99, rev + 1} {
		if id, ok := latticecontracts.IdentityOf("FA-ASSERTION", bad); ok {
			t.Fatalf("IdentityOf with unsupported revision %d must fail closed, got %+v", bad, id)
		}
	}
	if id, ok := latticecontracts.IdentityOf("NOT-A-REGISTER-CLASS", rev); ok {
		t.Fatalf("IdentityOf with unknown class must fail closed, got %+v", id)
	}
}

// identityEnvelope is the decoded form of a generated positive fixture.
type identityEnvelope struct {
	Revision int                        `yaml:"revision"`
	Type     string                     `yaml:"type"`
	Object   latticecontracts.Assertion `yaml:"object"`
}

// TestIdentityIndependentOfStorage: the triple is the identity OF the record,
// never a storage key. The same document persisted to two different store
// locations yields the same record reference and the same identity triple;
// the storage key remains (contract class, ULID) regardless of the record's
// declared revision, and locator/designation layers cannot alter it
// (ADR-0151; ADR-0116 object doctrine; ADR-0152 D-C).
func TestIdentityIndependentOfStorage(t *testing.T) {
	rev := currentRegisterRevision(t)
	raw, err := os.ReadFile(filepath.Join("fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read positive fixture: %v", err)
	}
	var doc identityEnvelope
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode positive fixture: %v", err)
	}
	if doc.Type != "FA-ASSERTION" || doc.Object.Id == "" {
		t.Fatalf("unexpected positive fixture envelope: rev=%d type=%s id=%q", doc.Revision, doc.Type, doc.Object.Id)
	}

	persist := func(t *testing.T, mutate func(e *identityEnvelope)) store.RecordRef {
		t.Helper()
		e := doc
		if mutate != nil {
			mutate(&e)
		}
		data, err := yaml.Marshal(&e)
		if err != nil {
			t.Fatalf("marshal document: %v", err)
		}
		provider, err := fs.Open(t.TempDir())
		if err != nil {
			t.Fatalf("open fs provider: %v", err)
		}
		ref, err := provider.Persist(data)
		if err != nil {
			t.Fatalf("persist: %v", err)
		}
		return ref
	}

	base := persist(t, nil)
	elsewhere := persist(t, nil) // different store root, same identity
	if base != elsewhere {
		t.Fatalf("storage location changed the record reference: %v vs %v", base, elsewhere)
	}

	// The declared version contract changes the identity triple's version but
	// never the storage key.
	olderDoc := persist(t, func(e *identityEnvelope) { e.Revision = rev - 1 })
	if olderDoc != base {
		t.Fatalf("the declared revision changed the storage key: %v vs %v", olderDoc, base)
	}

	// Locator and designation layers cannot alter the storage key either.
	layered := persist(t, func(e *identityEnvelope) {
		e.Object.Evidence[0].Locator = &latticecontracts.RecordLocator{Scheme: "lattice", Address: "local://elsewhere"}
		e.Object.Evidence[0].Designation = &latticecontracts.RecordDesignation{Class: "Escalation", SymbolicIdentifier: "asrt-designation-001"}
	})
	if layered != base {
		t.Fatalf("addressability layers changed the storage key: %v vs %v", layered, base)
	}

	// The identity triple and the storage key are distinct surfaces.
	id, ok := latticecontracts.IdentityOf(base.Class, rev)
	if !ok {
		t.Fatalf("IdentityOf(%q, %d) failed", base.Class, rev)
	}
	if id.Canonical() == base.String() {
		t.Fatalf("identity triple rendering must never coincide with the storage key: %q", id.Canonical())
	}
	if !strings.Contains(id.Canonical(), "@") || strings.Contains(base.String(), "@") {
		t.Fatalf("storage key must carry no version component: key=%q identity=%q", base.String(), id.Canonical())
	}
}
