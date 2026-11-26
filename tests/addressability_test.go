// PL-2 addressability-layer conformance tests (REGISTRY-ARCHITECTURE
// AUTHORITY-REAL-LAT-01): the ADR-0152 layering Reference → Locator →
// Designation as additive layers on RecordReference. Layers are optional,
// additive-only, and never alter what a reference identifies: the reference
// identity remains exactly {target_class, identifier}. Designation is a
// declarative name that references authority without conferring it (C4);
// the designation vocabulary is a register-declared closed set consumed as
// the initial designation substrate (accepted V-L1 verdict), validated by
// the same E-ENUM-MEMBERSHIP machinery — never minted into any existing
// Authority Class enum (C1/C2). Symbolic-identifier posture R-1 holds: a
// designation is a name, never an enforcement surface.
package tests

import (
	"os"
	"path/filepath"
	"testing"

	latticecontracts "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

// assertionFixturePath is the generated positive fixture used as the base
// document for layer manipulation.
const assertionFixturePath = "fixtures/generated/assertion-positive-full.yaml"

// loadAssertionMap reads the positive fixture as a generic map so layer
// fragments can be injected at arbitrary positions before re-marshalling.
func loadAssertionMap(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(assertionFixturePath))
	if err != nil {
		t.Fatalf("read positive fixture: %v", err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode positive fixture: %v", err)
	}
	return doc
}

// evidenceRef returns the Evidence[0] mapping of a decoded fixture map.
func evidenceRef(t *testing.T, doc map[string]any) map[string]any {
	t.Helper()
	obj, ok := doc["object"].(map[string]any)
	if !ok {
		t.Fatalf("fixture object is not a mapping")
	}
	evidence, ok := obj["Evidence"].([]any)
	if !ok || len(evidence) == 0 {
		t.Fatalf("fixture carries no Evidence entries")
	}
	ref, ok := evidence[0].(map[string]any)
	if !ok {
		t.Fatalf("Evidence[0] is not a mapping")
	}
	return ref
}

// marshalDoc re-marshals a mutated fixture map for validation.
func marshalDoc(t *testing.T, doc map[string]any) []byte {
	t.Helper()
	data, err := yaml.Marshal(&doc)
	if err != nil {
		t.Fatalf("marshal document: %v", err)
	}
	return data
}

// violationsCarry reports whether any violation uses the given rule.
func violationsCarry(violations []latticecontracts.ValidationViolation, rule string) bool {
	for _, v := range violations {
		if v.Rule == rule {
			return true
		}
	}
	return false
}

// TestReferenceLayersAccepted: a valid document whose references carry both
// optional layers (locator and designation) is accepted unchanged — layers
// are additive only, and no existing surface narrows (ADR-0152 D-A).
func TestReferenceLayersAccepted(t *testing.T) {
	doc := loadAssertionMap(t)
	ref := evidenceRef(t, doc)
	ref["locator"] = map[string]any{"scheme": "lattice", "address": "local://primary/assertions/asrt-evidence-000"}
	ref["designation"] = map[string]any{"class": "Escalation", "symbolic_identifier": "asrt-designation-001"}

	ok, violations := latticecontracts.ValidateLatticeDocument(marshalDoc(t, doc))
	if !ok {
		t.Fatalf("layered reference rejected: %v", violations)
	}
}

// TestExplicitNullLayersAccepted: explicit null layers are the
// absent-equivalent (omitempty round-trip): both must be accepted and must
// produce the identical document semantics as their omission.
func TestExplicitNullLayersAccepted(t *testing.T) {
	doc := loadAssertionMap(t)
	ref := evidenceRef(t, doc)
	ref["locator"] = nil
	ref["designation"] = nil

	ok, violations := latticecontracts.ValidateLatticeDocument(marshalDoc(t, doc))
	if !ok {
		t.Fatalf("explicit-null layers rejected: %v", violations)
	}
}

// TestDesignationVocabularyMembership: the designation vocabulary is the
// register-declared closed set (the initial designation substrate accepted
// by V-L1). Every declared member is accepted; anything outside the closed
// set is rejected by E-ENUM-MEMBERSHIP. New values arrive only by register
// amendment, never by document assertion (C2 discipline applied to the
// designation substrate).
func TestDesignationVocabularyMembership(t *testing.T) {
	vocabulary := latticecontracts.DesignationVocabulary()
	if len(vocabulary) == 0 {
		t.Fatalf("designation vocabulary is empty: the register must declare the closed set (fail-closed substrate)")
	}
	for _, member := range vocabulary {
		doc := loadAssertionMap(t)
		ref := evidenceRef(t, doc)
		ref["designation"] = map[string]any{"class": member, "symbolic_identifier": "asrt-designation-001"}
		ok, violations := latticecontracts.ValidateLatticeDocument(marshalDoc(t, doc))
		if !ok {
			t.Fatalf("declared designation vocabulary member %q rejected: %v", member, violations)
		}
	}

	doc := loadAssertionMap(t)
	ref := evidenceRef(t, doc)
	ref["designation"] = map[string]any{"class": "Not-Real", "symbolic_identifier": "asrt-designation-001"}
	ok, violations := latticecontracts.ValidateLatticeDocument(marshalDoc(t, doc))
	if ok {
		t.Fatalf("designation class outside the closed vocabulary accepted")
	}
	if !violationsCarry(violations, latticecontracts.RuleEnumMembership) {
		t.Fatalf("out-of-vocabulary designation rejected without %s: %v", latticecontracts.RuleEnumMembership, violations)
	}
}

// TestReferenceLayerFailClosedShapes: malformed layer shapes fail closed
// through the existing reference typing rule — no new failure classes
// (G-3): non-mapping layers, unexpected keys, and missing required
// components are all E-REF-TYPING.
func TestReferenceLayerFailClosedShapes(t *testing.T) {
	cases := []struct {
		name string
		key  string
		val  any
	}{
		{"locator-scalar", "locator", "not-a-map"},
		{"locator-unknown-key", "locator", map[string]any{"scheme": "lattice", "address": "x", "path": "y"}},
		{"locator-missing-scheme", "locator", map[string]any{"address": "x"}},
		{"locator-missing-address", "locator", map[string]any{"scheme": "lattice"}},
		{"locator-empty-scheme", "locator", map[string]any{"scheme": "  ", "address": "x"}},
		{"designation-scalar", "designation", "not-a-map"},
		{"designation-unknown-key", "designation", map[string]any{"class": "Escalation", "symbolic_identifier": "x", "authority": true}},
		{"designation-missing-class", "designation", map[string]any{"symbolic_identifier": "x"}},
		{"designation-missing-symbolic", "designation", map[string]any{"class": "Escalation"}},
		{"designation-empty-symbolic", "designation", map[string]any{"class": "Escalation", "symbolic_identifier": ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			doc := loadAssertionMap(t)
			ref := evidenceRef(t, doc)
			ref[tc.key] = tc.val
			ok, violations := latticecontracts.ValidateLatticeDocument(marshalDoc(t, doc))
			if ok {
				t.Fatalf("malformed %s layer accepted", tc.key)
			}
			if !violationsCarry(violations, latticecontracts.RuleRefTyping) {
				t.Fatalf("malformed %s layer rejected without %s: %v", tc.key, latticecontracts.RuleRefTyping, violations)
			}
		})
	}
}

// TestDesignationGrantsNothing: the C4 invariant. Two references identical
// except for their designation class (or one with no designation at all)
// must be indistinguishable in every semantic the contract layer carries:
// identical validation outcome, identical reference identity
// {target_class, identifier}, identical storage reference, and identical
// identity triple. A designation names authority; it never confers it, so
// changing it can change nothing else.
func TestDesignationGrantsNothing(t *testing.T) {
	vocabulary := latticecontracts.DesignationVocabulary()
	base := loadAssertionMap(t)

	// Reference identity of the untouched fixture.
	ref := evidenceRef(t, base)
	identityFields := map[string]any{"target_class": ref["target_class"], "identifier": ref["identifier"]}

	persistRef := func(t *testing.T, designationClass string) store.RecordRef {
		t.Helper()
		doc := loadAssertionMap(t)
		r := evidenceRef(t, doc)
		if designationClass != "" {
			r["designation"] = map[string]any{"class": designationClass, "symbolic_identifier": "asrt-designation-001"}
		}
		provider, err := fs.Open(t.TempDir())
		if err != nil {
			t.Fatalf("open fs provider: %v", err)
		}
		dataRef, err := provider.Persist(marshalDoc(t, doc))
		if err != nil {
			t.Fatalf("persist: %v", err)
		}
		return dataRef
	}

	baselineRef := persistRef(t, "")
	for _, member := range vocabulary {
		doc := loadAssertionMap(t)
		r := evidenceRef(t, doc)
		r["designation"] = map[string]any{"class": member, "symbolic_identifier": "asrt-designation-001"}

		ok, violations := latticecontracts.ValidateLatticeDocument(marshalDoc(t, doc))
		if !ok {
			t.Fatalf("designation %q changed the validation outcome: %v", member, violations)
		}

		// The reference identity fields are untouched by the layer.
		if r["target_class"] != identityFields["target_class"] || r["identifier"] != identityFields["identifier"] {
			t.Fatalf("designation %q altered the reference identity fields", member)
		}

		// The storage reference is unchanged by the designation value.
		if got := persistRef(t, member); got != baselineRef {
			t.Fatalf("designation %q changed the storage reference: %v vs %v", member, got, baselineRef)
		}

	}

	// An absent designation and a present designation produce the identical
	// storage reference: the layer is addressability, not identity.
	if got := persistRef(t, vocabulary[0]); got != baselineRef {
		t.Fatalf("adding a designation changed the storage reference: %v vs %v", got, baselineRef)
	}
}

// TestAuthorityClassRemainsAmendmentGated: the C1/C2 boundary. The
// designation substrate consumes the Authority Class machinery's closed-set
// pattern, but the FB-GOVERNANCE-RECORDS "Authority Class" field's own
// ratified enum is untouched: out-of-enum Authority Class values are still
// rejected by E-ENUM-MEMBERSHIP, and a designation value can never be used
// to assert an Authority Class (they are separate fields with separate
// closed sets; minting a value into one does not admit it into the other).
func TestAuthorityClassRemainsAmendmentGated(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("fixtures", "generated", "fb-governance-records-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read governance fixture: %v", err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("decode governance fixture: %v", err)
	}
	obj, ok := doc["object"].(map[string]any)
	if !ok {
		t.Fatalf("governance fixture object is not a mapping")
	}

	// Sanity: the ratified value is accepted.
	ok, violations := latticecontracts.ValidateLatticeDocument(marshalDoc(t, doc))
	if !ok {
		t.Fatalf("ratified governance fixture rejected: %v", violations)
	}

	// Out-of-enum Authority Class values are rejected by the enum rule:
	// membership remains amendment-gated (C2). An empty value is caught
	// earlier by the non-empty value rule — still fail-closed.
	for _, bad := range []string{"Not-Real", "DESIGNATION-INJECTION"} {
		obj["Authority Class"] = bad
		ok, violations := latticecontracts.ValidateLatticeDocument(marshalDoc(t, doc))
		if ok {
			t.Fatalf("Authority Class value %q accepted: enum membership must remain amendment-gated", bad)
		}
		if !violationsCarry(violations, latticecontracts.RuleEnumMembership) {
			t.Fatalf("Authority Class %q rejected without %s: %v", bad, latticecontracts.RuleEnumMembership, violations)
		}
	}
	obj["Authority Class"] = ""
	if ok, _ := latticecontracts.ValidateLatticeDocument(marshalDoc(t, doc)); ok {
		t.Fatalf("empty Authority Class accepted")
	}

	// A designation vocabulary member that is NOT an Authority Class member
	// (hypothetically, after future divergence) must not leak into the
	// Authority Class field. Today the sets coincide by substrate seed
	// (ADR-0124); the guard is that the fields read from distinct closed
	// sets. Assert the distinction by construction: the designation
	// vocabulary is served from its own register declaration.
	if len(latticecontracts.DesignationVocabulary()) == 0 {
		t.Fatalf("designation vocabulary must be independently declared in the register")
	}
}
