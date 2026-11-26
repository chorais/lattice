// Layer A authority-trust gate unit tests (REGISTRY-ARCHITECTURE PL-4
// REAL-LAT-03): additive-and-tightening admission over authority-claim
// classes, FF-3/FF-9 refusals, out-of-scope acceptance, typed pipeline
// refusal and determinism.
package authoritytrust

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

const fixturesDir = "../../tests/fixtures/generated"

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fixturesDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return raw
}

// replace performs a literal textual substitution over a fixture document.
func replace(t *testing.T, doc []byte, from, to string) []byte {
	t.Helper()
	s := string(doc)
	if !strings.Contains(s, from) {
		t.Fatalf("replace: pattern not found in fixture: %q", from)
	}
	return []byte(strings.ReplaceAll(s, from, to))
}

// TestEvaluateAcceptsPositiveClaims verifies the three generated positive
// authority-claim fixtures pass the gate in scope.
func TestEvaluateAcceptsPositiveClaims(t *testing.T) {
	for class, name := range map[string]string{
		"FA-ASSERTION":    "assertion-positive-full.yaml",
		"FA-ENGRAM":       "fa-engram-positive-full.yaml",
		"FA-RELATIONSHIP": "fa-relationship-positive-full.yaml",
	} {
		t.Run(class, func(t *testing.T) {
			v := Evaluate(readFixture(t, name))
			if !v.Accepted {
				t.Fatalf("gate refused %s: %s %s %s", class, v.FailureClass, v.ElementID, v.Detail)
			}
			if !v.InScope {
				t.Errorf("%s is an authority-claim class; verdict reports out of scope", class)
			}
			if v.FailureClass != "" || v.ElementID != "" {
				t.Errorf("accepted verdict carries refusal state: %+v", v)
			}
		})
	}
}

// TestEvaluateRefusesUnestablishableOrigin verifies FF-3: an authority claim
// whose origin is not answerable from the document as received is refused
// (previously accepted unexamined — the fail-closed tightening).
func TestEvaluateRefusesUnestablishableOrigin(t *testing.T) {
	// Layer-1-valid vacuous Authority mapping (non-empty mapping whose every
	// scalar is empty): validation passes, Layer A refuses.
	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"    regime: organisational\n    authority_ref: ECOS-F",
		"    regime: \"\"\n    authority_ref: \"\"")
	v := Evaluate(doc)
	if v.Accepted {
		t.Fatal("gate accepted a claim with unestablishable origin")
	}
	if v.FailureClass != FailureOriginUnestablishable {
		t.Errorf("failure class = %q, want %q", v.FailureClass, FailureOriginUnestablishable)
	}
	if v.ElementID != "PR-1" {
		t.Errorf("element = %q, want PR-1", v.ElementID)
	}
	if !v.InScope {
		t.Error("FA-ASSERTION is in claim scope")
	}

	// A document that cannot be resolved at all has no answerable origin.
	for name, unresolvable := range map[string][]byte{
		"empty":       {},
		"unparseable": []byte("not: [valid"),
	} {
		t.Run(name, func(t *testing.T) {
			v := Evaluate(unresolvable)
			if v.Accepted {
				t.Fatal("gate accepted an unresolvable document")
			}
			if v.FailureClass != FailureOriginUnestablishable || v.ElementID != "PR-1" {
				t.Errorf("verdict = %s/%s, want FF-3/PR-1", v.FailureClass, v.ElementID)
			}
		})
	}
}

// TestEvaluateRefusesUnanswerableProvenance verifies FF-9: the first
// unanswered chain element after the origin is refused in canonical order.
func TestEvaluateRefusesUnanswerableProvenance(t *testing.T) {
	cases := map[string]struct {
		fixture string
		from    string
		to      string
	}{
		"FA-ENGRAM PR-3": {"fa-engram-positive-full.yaml", "    note: Provenance", "    note: \"\""},
		"FA-ASSERTION PR-4": {"assertion-positive-full.yaml",
			"  Evidence:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000", "  Evidence: []"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			doc := replace(t, readFixture(t, tc.fixture), tc.from, tc.to)
			v := Evaluate(doc)
			if v.Accepted {
				t.Fatalf("gate accepted a claim with unanswerable provenance (%s)", name)
			}
			if v.FailureClass != FailureProvenanceUnanswerable {
				t.Errorf("failure class = %q, want %q", v.FailureClass, FailureProvenanceUnanswerable)
			}
			if v.ElementID != strings.Split(name, " ")[1] {
				t.Errorf("element = %q, want %s", v.ElementID, strings.Split(name, " ")[1])
			}
		})
	}
}

// TestEvaluateOutOfScopeClassesAcceptedUnexamined verifies the gate gates
// authority claims only: classes that do not carry the register-declared
// claim surface are accepted unexamined, including classes that record acts
// of authority (FB-GOVERNANCE-RECORDS) and declared-trust-state records
// (FB-TRUST-POSTURE-RECORD).
func TestEvaluateOutOfScopeClassesAcceptedUnexamined(t *testing.T) {
	for _, name := range []string{
		"fb-governance-records-positive-full.yaml",
		"fb-trust-posture-record-positive-full.yaml",
	} {
		t.Run(name, func(t *testing.T) {
			v := Evaluate(readFixture(t, name))
			if !v.Accepted {
				t.Fatalf("gate refused out-of-scope %s: %s %s %s", name, v.FailureClass, v.ElementID, v.Detail)
			}
			if v.InScope {
				t.Errorf("%s wrongly reported in claim scope", name)
			}
		})
	}
}

// TestAdmitGateTypedRefusal verifies the pipeline-form gate returns a typed
// ET-1 store failure carrying the refusal class and chain element, and nil
// on acceptance.
func TestAdmitGateTypedRefusal(t *testing.T) {
	ref := store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-positive-001"}

	if err := AdmitGate(ref, readFixture(t, "assertion-positive-full.yaml")); err != nil {
		t.Fatalf("AdmitGate refused a positive claim: %v", err)
	}

	doc := replace(t, readFixture(t, "assertion-positive-full.yaml"),
		"    regime: organisational\n    authority_ref: ECOS-F",
		"    regime: \"\"\n    authority_ref: \"\"")
	err := AdmitGate(ref, doc)
	if err == nil {
		t.Fatal("AdmitGate accepted a claim with unestablishable origin")
	}
	if got := store.ViolationRule(err); got != FailureOriginUnestablishable {
		t.Errorf("violation rule = %q, want %q", got, FailureOriginUnestablishable)
	}
	if !strings.Contains(err.Error(), "PR-1") {
		t.Errorf("refusal does not name the chain element: %v", err)
	}
}

// TestEvaluateDeterminism verifies byte-identical re-execution over
// identical input (the gate is stateless; every admission is evaluated
// against the document as received).
func TestEvaluateDeterminism(t *testing.T) {
	doc := readFixture(t, "fa-relationship-positive-full.yaml")
	if first, second := Evaluate(doc), Evaluate(doc); !reflect.DeepEqual(first, second) {
		t.Error("repeated evaluation is not identical")
	}
}
