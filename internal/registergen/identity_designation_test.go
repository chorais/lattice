package registergen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// PL-1/PL-2 machinery tests (REGISTRY-ARCHITECTURE AUTHORITY-REAL-LAT-01):
// identity-triple derivation helpers and the authority-designation closed
// set — the register-level substrate consumed by the generated designation
// layer (ADR-0151; ADR-0152; accepted V-L1 verdict).

// TestIdentityDerivationHelpers: the canonical identity triple is derived
// mechanically from the register class label — namespace is the family
// qualifier (the "namespace, not type name" rule), name is the class
// remainder. FABRIC-FF-* qualified labels keep the FABRIC family prefix as
// namespace (L-27 discipline); the unqualified FF-<X> form is not a machine
// surface and is rejected by validateRegister before derivation runs.
func TestIdentityDerivationHelpers(t *testing.T) {
	cases := map[string][2]string{
		"FA-ASSERTION":          {"FA", "ASSERTION"},
		"FB-GOVERNANCE-RECORDS": {"FB", "GOVERNANCE-RECORDS"},
		"FABRIC-FF-B":           {"FABRIC", "FF-B"},
		"FD-DETERMINATION":      {"FD", "DETERMINATION"},
	}
	for classID, want := range cases {
		if ns := IdentityNamespaceOf(classID); ns != want[0] {
			t.Fatalf("IdentityNamespaceOf(%q) = %q, want %q", classID, ns, want[0])
		}
		if name := IdentityNameOf(classID); name != want[1] {
			t.Fatalf("IdentityNameOf(%q) = %q, want %q", classID, name, want[1])
		}
	}

	// Degenerate form: a label with no family qualifier degrades to the
	// whole label for both components rather than inventing structure.
	if ns := IdentityNamespaceOf("UNQUALIFIED"); ns != "UNQUALIFIED" {
		t.Fatalf("IdentityNamespaceOf(unqualified) = %q, want the label itself", ns)
	}
	if name := IdentityNameOf("UNQUALIFIED"); name != "UNQUALIFIED" {
		t.Fatalf("IdentityNameOf(unqualified) = %q, want the label itself", name)
	}
}

// TestDesignationSetDeclarationAndFailClosed: the register must declare the
// "authority-designation" closed set; DesignationSet fails closed when the
// declaration is absent, and validateRegister rejects registers without it
// — a designation value must always trace to the Register (RLQ-3).
func TestDesignationSetDeclarationAndFailClosed(t *testing.T) {
	src := loadValidRegister(t)

	set, err := src.Register.DesignationSet()
	if err != nil {
		t.Fatalf("canonical register lacks the designation closed set: %v", err)
	}
	if set.Name != DesignationSetName {
		t.Fatalf("designation set name = %q, want %q", set.Name, DesignationSetName)
	}
	if len(set.Values) == 0 {
		t.Fatalf("designation closed set declares no values")
	}
	seen := map[string]bool{}
	for _, v := range set.Values {
		if strings.TrimSpace(v) == "" {
			t.Fatalf("designation closed set declares an empty value")
		}
		if seen[v] {
			t.Fatalf("designation closed set declares duplicate value %q", v)
		}
		seen[v] = true
	}
	if strings.TrimSpace(set.Authority) == "" {
		t.Fatalf("designation closed set carries no authority prose")
	}

	// Fail-closed: removing the declaration must fail both the accessor and
	// the register validation gate.
	ea := src.Register.EnumerationAuthority
	saved := ea.ClosedSets
	remaining := ea.ClosedSets[:0]
	for _, cs := range saved {
		if cs.Name != DesignationSetName {
			remaining = append(remaining, cs)
		}
	}
	ea.ClosedSets = remaining
	src.Register.EnumerationAuthority = ea
	if _, err := src.Register.DesignationSet(); err == nil {
		t.Fatalf("DesignationSet must fail closed without the declaration")
	}
	if err := validateRegister(src); err == nil || !strings.Contains(err.Error(), DesignationSetName) {
		t.Fatalf("expected designation-set-missing rejection, got %v", err)
	}
	src.Register.EnumerationAuthority.ClosedSets = saved
	if err := validateRegister(src); err != nil {
		t.Fatalf("register invalid after probe: %v", err)
	}
}

// TestValidateRegisterClosedSetWellFormedness: the closed-set machinery
// gating the designation substrate enforces well-formedness — no duplicate
// set declarations, no empty value lists, no empty or duplicate values.
func TestValidateRegisterClosedSetWellFormedness(t *testing.T) {
	src := loadValidRegister(t)

	deepCopy := func(css []ClosedSetDeclaration) []ClosedSetDeclaration {
		out := make([]ClosedSetDeclaration, len(css))
		for i, cs := range css {
			out[i] = ClosedSetDeclaration{
				Name:      cs.Name,
				Values:    append([]string(nil), cs.Values...),
				Authority: cs.Authority,
			}
		}
		return out
	}
	saved := deepCopy(src.Register.EnumerationAuthority.ClosedSets)
	defer func() { src.Register.EnumerationAuthority.ClosedSets = deepCopy(saved) }()

	probe := func(mutate func(css []ClosedSetDeclaration) []ClosedSetDeclaration, wantErr string) {
		t.Helper()
		src.Register.EnumerationAuthority.ClosedSets = mutate(deepCopy(saved))
		err := validateRegister(src)
		if err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Fatalf("expected rejection %q, got %v", wantErr, err)
		}
	}

	// Duplicate set declaration.
	probe(func(css []ClosedSetDeclaration) []ClosedSetDeclaration {
		return append(css, ClosedSetDeclaration{Name: DesignationSetName, Values: []string{"Acceptance"}, Authority: "probe"})
	}, "declared more than once")

	// Empty values on the designation set.
	probe(func(css []ClosedSetDeclaration) []ClosedSetDeclaration {
		for i := range css {
			if css[i].Name == DesignationSetName {
				css[i].Values = nil
			}
		}
		return css
	}, "declares no values")

	// Empty value inside the designation set.
	probe(func(css []ClosedSetDeclaration) []ClosedSetDeclaration {
		for i := range css {
			if css[i].Name == DesignationSetName {
				css[i].Values = append([]string{"Acceptance", ""}, css[i].Values...)
			}
		}
		return css
	}, "declares an empty value")

	// Duplicate value inside the designation set.
	probe(func(css []ClosedSetDeclaration) []ClosedSetDeclaration {
		for i := range css {
			if css[i].Name == DesignationSetName {
				css[i].Values = append(css[i].Values, css[i].Values[0])
			}
		}
		return css
	}, "declares duplicate value")

	src.Register.EnumerationAuthority.ClosedSets = deepCopy(saved)
	if err := validateRegister(src); err != nil {
		t.Fatalf("register invalid after probes: %v", err)
	}
}

// TestDesignationVocabularyTracesToRegister: RLQ-3 traceability. The
// designation vocabulary emitted into the generated contract engine is
// derived from the register's closed-set declaration — mutating the
// register declaration changes the emitted vocabulary, proving the
// generated artefact is register-derived, not hand-maintained.
func TestDesignationVocabularyTracesToRegister(t *testing.T) {
	src := loadValidRegister(t)
	classes := src.ImplementedClasses()

	base, err := emitGeneratedGo(src, classes)
	if err != nil {
		t.Fatalf("emitGeneratedGo: %v", err)
	}
	set, err := src.Register.DesignationSet()
	if err != nil {
		t.Fatalf("DesignationSet: %v", err)
	}
	if !strings.Contains(base, DesignationSetName) {
		t.Fatalf("generated engine must cite the register closed set %q", DesignationSetName)
	}
	for _, v := range set.Values {
		if !strings.Contains(base, `"`+v+`"`) {
			t.Fatalf("generated designation vocabulary missing register value %q", v)
		}
	}

	// Mutate the register declaration: the emitted vocabulary follows the
	// register, and the FB-GOVERNANCE-RECORDS "Authority Class" enum is
	// untouched (C1/C2: distinct declarations, distinct gates).
	probe := "PROBE-NOT-A-RATIFIED-VALUE"
	ea := src.Register.EnumerationAuthority
	for i := range ea.ClosedSets {
		if ea.ClosedSets[i].Name == DesignationSetName {
			ea.ClosedSets[i].Values = append(ea.ClosedSets[i].Values, probe)
		}
	}
	src.Register.EnumerationAuthority = ea
	mutated, err := emitGeneratedGo(src, classes)
	if err != nil {
		t.Fatalf("emitGeneratedGo (mutated): %v", err)
	}
	if !strings.Contains(mutated, `"`+probe+`"`) {
		t.Fatalf("emitted designation vocabulary did not follow the register declaration (traceability failure)")
	}
	if strings.Count(mutated, `"`+probe+`"`) != 1 {
		t.Fatalf("probe value leaked beyond the designation vocabulary declaration")
	}
	if strings.Contains(mutated, `"Authority Class", Type: "ClosedEnumValue", ExactlyOne: true, Enum: []string{"`+probe) {
		t.Fatalf("probe value minted into an Authority Class enum (C2 violation)")
	}

	// The C2 boundary read from the canonical family contract: the
	// FB-GOVERNANCE-RECORDS "Authority Class" enum lives in the family
	// contract declaration, a separate amendment surface from the
	// register-level designation closed set — mutating one is not mutating
	// the other, and the probe must not appear in the Authority Class enum.
	familyPath := filepath.Join(src.Root, "contracts", "families", "fb-governance-trust-bridge.yaml")
	raw, err := os.ReadFile(familyPath)
	if err != nil {
		t.Fatalf("read family contract: %v", err)
	}
	if !strings.Contains(string(raw), "Authority Class") {
		t.Fatalf("family contract no longer declares the Authority Class field")
	}
	if strings.Contains(string(raw), probe) {
		t.Fatalf("probe value minted into the family contract Authority Class surface (C2 violation)")
	}
}
