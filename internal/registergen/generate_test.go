package registergen

import (
	"strings"
	"testing"
)

// loadValidRegister loads the canonical register and asserts that it passes
// register validation, giving tests a known-good baseline source.
func loadValidRegister(t *testing.T) *ContractSource {
	t.Helper()
	src, err := LoadContractSource()
	if err != nil {
		t.Fatalf("LoadContractSource: %v", err)
	}
	if err := validateRegister(src); err != nil {
		t.Fatalf("canonical register fails validateRegister: %v", err)
	}
	return src
}

// A-1 / AC-2: the generation pipeline resolves implemented classes from the
// register rather than a hard-coded FA-ASSERTION entry.
func TestImplementedClassesMultiClassCapable(t *testing.T) {
	src := loadValidRegister(t)
	classes := src.ImplementedClasses()
	_, derived, staged, determined := derivationCounts(src)
	dispositioned := derived + staged + determined
	if len(classes)+dispositioned != 44 {
		t.Fatalf("expected the full 44-class register population to be accounted for, got %d implemented + %d not-yet-implemented", len(classes), dispositioned)
	}
	foundAssertion := false
	for _, c := range classes {
		if c.ID == "FA-ASSERTION" {
			foundAssertion = true
		}
	}
	if !foundAssertion {
		t.Fatalf("FA-ASSERTION absent from implemented population")
	}
	for _, c := range classes {
		if c.Generation != "active" {
			t.Fatalf("implemented class %s must have generation active, got %q", c.ID, c.Generation)
		}
	}
}

// A-7 / AC-22..AC-25: generation is deterministic — two runs over the same
// register produce byte-identical artefact sets.
func TestGenerationDeterministicAcrossRuns(t *testing.T) {
	first, err := generateArtefacts()
	if err != nil {
		t.Fatalf("generateArtefacts (run 1): %v", err)
	}
	second, err := generateArtefacts()
	if err != nil {
		t.Fatalf("generateArtefacts (run 2): %v", err)
	}
	if len(first) != len(second) {
		t.Fatalf("artefact count differs between runs: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i].path != second[i].path {
			t.Fatalf("artefact %d path differs: %q vs %q", i, first[i].path, second[i].path)
		}
		if first[i].content != second[i].content {
			t.Fatalf("artefact %q is not byte-identical between runs", first[i].path)
		}
	}
}

// A-2 / AC-5..AC-7: the revision envelope accepts the ratified revisions and
// rejects out-of-envelope or malformed envelopes.
func TestValidateRegisterRevisionEnvelope(t *testing.T) {
	src := loadValidRegister(t)
	reg := &src.Register.Register

	// The canonical envelope containing the current register revision must
	// pass (already asserted by loadValidRegister).
	current := reg.Revision

	// Envelope missing the current register revision.
	saved := append([]int(nil), reg.SupportedRevisions...)
	truncated := make([]int, 0, len(saved))
	for _, r := range saved {
		if r != current {
			truncated = append(truncated, r)
		}
	}
	reg.SupportedRevisions = truncated
	if err := validateRegister(src); err == nil || !strings.Contains(err.Error(), "not within supported_revisions") {
		t.Fatalf("expected envelope-missing-current rejection, got %v", err)
	}

	// Envelope below the floor of 1.
	reg.SupportedRevisions = []int{0, current}
	if err := validateRegister(src); err == nil || !strings.Contains(err.Error(), "below the envelope floor") {
		t.Fatalf("expected envelope-floor rejection, got %v", err)
	}

	// Non-ascending envelope.
	reg.SupportedRevisions = []int{1, 3, 2, current}
	if err := validateRegister(src); err == nil || !strings.Contains(err.Error(), "strictly ascending") {
		t.Fatalf("expected ascending-order rejection, got %v", err)
	}

	// Empty envelope.
	reg.SupportedRevisions = nil
	if err := validateRegister(src); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("expected empty-envelope rejection, got %v", err)
	}

	reg.SupportedRevisions = saved
	if err := validateRegister(src); err != nil {
		t.Fatalf("restored envelope no longer valid: %v", err)
	}
}

// A-5 / AC-15..AC-18: qualified-label discipline and the FABRIC-FF-A
// determined-no-derivation generation guard.
func TestValidateRegisterFABRICControls(t *testing.T) {
	src := loadValidRegister(t)

	// FF-A guard: a determined-no-derivation class with generation active must
	// be rejected (FABRIC-FF-A itself is deferred, so the guard is exercised by
	// mutation, proving the pathway cannot silently generate).
	for i := range src.Families {
		for j := range src.Families[i].Classes {
			c := &src.Families[i].Classes[j]
			if c.ID == "FABRIC-FF-A" {
				c.Generation = "active"
				if err := validateRegister(src); err == nil || !strings.Contains(err.Error(), "determined-no-derivation") {
					t.Fatalf("expected FF-A generation-guard rejection, got %v", err)
				}
				c.Generation = "deferred"
			}
		}
	}
	if err := validateRegister(src); err != nil {
		t.Fatalf("register invalid after guard probe: %v", err)
	}

	// Qualified-label discipline: the unqualified fabric-label form FF-<X>
	// (single segment character) must be rejected on any class.
	fab := src.Families[0]
	fab.Classes = append(fab.Classes, Class{ID: "FF-A", Status: "field-level-staged", Generation: "deferred"})
	src.Families[0] = fab
	if err := validateRegister(src); err == nil || !strings.Contains(err.Error(), "qualified-label discipline") {
		t.Fatalf("expected qualified-label rejection for FF-A, got %v", err)
	}

	// F-F family classes legitimately keep the FF- prefix with a longer
	// segment; they must NOT be rejected by the qualified-label rule.
	fab.Classes = fab.Classes[:len(fab.Classes)-1]
	fab.Classes = append(fab.Classes, Class{ID: "FF-EVOLUTION-STATE", Status: "field-level-staged", Generation: "deferred"})
	src.Families[0] = fab
	if err := validateRegister(src); err != nil {
		t.Fatalf("F-F family class wrongly rejected by qualified-label rule: %v", err)
	}
}

// A-3 / AC-8..AC-10: every typed-reference target in the register resolves to
// a known class.
func TestValidateRegisterTypedTargetsResolve(t *testing.T) {
	src := loadValidRegister(t)
	for i := range src.Families {
		for j := range src.Families[i].Classes {
			c := &src.Families[i].Classes[j]
			for k := range c.Fields {
				if len(c.Fields[k].TypedTargets) > 0 {
					c.Fields[k].TypedTargets = append(c.Fields[k].TypedTargets, "FA-DOES-NOT-EXIST")
					if err := validateRegister(src); err == nil || !strings.Contains(err.Error(), "unresolved typed-reference") {
						t.Fatalf("expected unresolved-target rejection on %s.%s, got %v", c.ID, c.Fields[k].Name, err)
					}
					c.Fields[k].TypedTargets = c.Fields[k].TypedTargets[:len(c.Fields[k].TypedTargets)-1]
					if err := validateRegister(src); err != nil {
						t.Fatalf("register invalid after typed-target probe: %v", err)
					}
				}
			}
		}
	}
}

// A-4 / AC-11..AC-13: enumeration-posture classification is mechanical and
// deterministic from register data.
func TestEnumerationPostureOf(t *testing.T) {
	cases := []struct {
		name string
		f    Field
		want EnumerationPosture
	}{
		{"closed verbatim", Field{Name: "state", Enum: []string{"open", "closed"}}, PostureClosedVerbatim},
		{"derived from authority", Field{Name: "kind", Enum: []string{"a"}, EnumAuthority: "derived from ADR-0140 Table 3"}, PostureClosedDerived},
		{"reference-carrying", Field{Name: "ref", Carriage: "reference-carrying"}, PostureReferenceCarried},
		{"recorded-not-enumerated", Field{Name: "prose", ValueRule: "recorded-not-enumerated: see owning determination"}, PostureRecordedNotEnumerated},
		{"no posture", Field{Name: "text"}, PostureOpen},
	}
	for _, c := range cases {
		if got := EnumerationPostureOf(c.f); got != c.want {
			t.Fatalf("%s: posture = %q, want %q", c.name, got, c.want)
		}
	}
}

// A-6 / AC-19..AC-21: parenthetical sanitisation and deterministic identifier
// derivation.
func TestIdentifierDerivation(t *testing.T) {
	nameCases := map[string]string{
		"governance status":                   "GovernanceStatus",
		"trust posture (S9, S10, S11) record": "TrustPostureS9S10S11Record",
		"bridge agreement":                    "BridgeAgreement",
		"status":                              "Status",
	}
	for in, want := range nameCases {
		if got := GoFieldName(in); got != want {
			t.Fatalf("GoFieldName(%q) = %q, want %q", in, got, want)
		}
	}

	typeCases := map[string]string{
		"FA-ASSERTION":          "Assertion",
		"FABRIC-FF-B":           "FFB",
		"FABRIC-FF-C":           "FFC",
		"FF-EVOLUTION-STATE":    "EvolutionState",
		"FB-GOVERNANCE-RECORDS": "GovernanceRecords",
	}
	for in, want := range typeCases {
		if got := GoTypeName(in); got != want {
			t.Fatalf("GoTypeName(%q) = %q, want %q", in, got, want)
		}
	}
}
