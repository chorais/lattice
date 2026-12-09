// PIR-D5 assertion-level perspective interpretations — operator craft
// verification (AUTHORITY-ECOS-F-15-LRV-REGISTER-ACT-01-REVIEW-01 PIR-D5;
// ratified by AUTHORITY-ECOS-F-15-LRV-GOVERNANCE-DISPOSITION-01 §2/§7):
// declared interpretations materialise as the closed four-field
// StructuredRecord surface inside the contract slice, undeclared craft keeps
// the recorded empty-slice posture (every recorded digest unchanged), and
// invalid declarations are refused fail-closed at craft (CONFIDENCE FAILURE;
// GOVERNANCE-DISPOSITION-01 §2).
package operator

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/confidence"
	"gopkg.in/yaml.v3"
)

// interpretationsEnvelope decodes the rendered assertion envelope's
// interpretation surface.
type interpretationsEnvelope struct {
	Object struct {
		PerspectiveInterpretations []map[string]string `yaml:"Perspective Interpretations"`
	} `yaml:"object"`
}

// pcInterpretation builds the Sun-example interpretation of record for the
// given class.
func pcInterpretation(perspective string, class confidence.InterpretationClass, rationale, basis string) confidence.Interpretation {
	return confidence.Interpretation{
		Perspective:   perspective,
		Class:         class,
		Rationale:     rationale,
		EvidenceBasis: basis,
	}
}

// TestPC_AssertionPerspectiveInterpretationsGolden — a declared interpretation
// slice crafts into the contract surface as the closed four-field
// StructuredRecord of record, classified within the ratified eight-class
// vocabulary; the undeclared craft posture keeps the recorded empty slice
// (no digest shift).
func TestPC_AssertionPerspectiveInterpretationsGolden(t *testing.T) {
	s := openTestSession(t)

	ref, err := s.Create(ClassAssertion, CreateRequest{
		ID:        "asrt-pir-interpretations-golden",
		Statement: "The Sun is Ra.",
		PerspectiveInterpretations: []confidence.Interpretation{
			pcInterpretation("Ancient Egyptian", confidence.InterpretationDoctrinal,
				"The assertion's authority derives from the Ra doctrine, not from observation.",
				"Textual · cult and liturgical record"),
			pcInterpretation("Modern Astronomy", confidence.InterpretationEmpirical,
				"The assertion is supported by measured spectrum and luminosity.",
				"Measured · solar spectrum and luminosity record"),
			pcInterpretation("Ptolemaic Cosmology", confidence.InterpretationTheoretical,
				"The assertion follows from the geocentric explanatory model.",
				"Textual · Almagest predictive record"),
		},
	})
	if err != nil {
		t.Fatalf("craft interpreted assertion: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve interpreted assertion: %v", err)
	}
	var rendered interpretationsEnvelope
	if err := yaml.Unmarshal(doc, &rendered); err != nil {
		t.Fatalf("decode rendered assertion: %v", err)
	}
	interpretations := rendered.Object.PerspectiveInterpretations
	if len(interpretations) != 3 {
		t.Fatalf("rendered interpretation surface lost interpretations: %v", interpretations)
	}
	ra := interpretations[0]
	if ra["Perspective"] != "Ancient Egyptian" || ra["Class"] != "doctrinal" ||
		ra["Rationale"] == "" || ra["Evidence Basis"] == "" {
		t.Fatalf("rendered interpretation diverges from the declared closed surface: %v", ra)
	}
	if _, collapsed := ra["Knowledge Status"]; collapsed {
		t.Fatalf("interpretation surface carries a knowledge-status collapse key — the dimensions must stay separate (GOVERNANCE-DISPOSITION-01 §3)")
	}

	// Undeclared craft: the recorded empty-slice posture of record.
	ref, err = s.Create(ClassAssertion, CreateRequest{
		ID:        "asrt-pir-interpretations-uninterpreted",
		Statement: "The undeclared craft posture of record.",
	})
	if err != nil {
		t.Fatalf("craft uninterpreted assertion: %v", err)
	}
	doc, err = s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve uninterpreted assertion: %v", err)
	}
	var plain interpretationsEnvelope
	if err := yaml.Unmarshal(doc, &plain); err != nil {
		t.Fatalf("decode uninterpreted assertion: %v", err)
	}
	if len(plain.Object.PerspectiveInterpretations) != 0 {
		t.Fatalf("undeclared craft no longer renders the recorded empty-slice posture: %v", plain.Object.PerspectiveInterpretations)
	}
}

// TestPC_AssertionInterpretationRefusals — invalid declarations are refused
// fail-closed at craft, before any record exists (GOVERNANCE-DISPOSITION-01
// §2 posture).
func TestPC_AssertionInterpretationRefusals(t *testing.T) {
	s := openTestSession(t)

	refuse := func(name string, interpretations []confidence.Interpretation, want string) {
		t.Helper()
		_, err := s.Create(ClassAssertion, CreateRequest{
			ID:                         "asrt-pir-interpretation-refusal",
			Statement:                  "Refusal posture " + name,
			PerspectiveInterpretations: interpretations,
		})
		if err == nil {
			t.Fatalf("%s: refused nothing — craft accepted an invalid interpretation declaration", name)
		}
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: refusal %q does not carry %q", name, err.Error(), want)
		}
	}

	refuse("unknown class", []confidence.Interpretation{
		pcInterpretation("Ancient Egyptian", confidence.InterpretationClass("vibes"), "R", "E"),
	}, "CONFIDENCE FAILURE")

	refuse("incomplete interpretation", []confidence.Interpretation{
		pcInterpretation("Ancient Egyptian", confidence.InterpretationDoctrinal, "R", ""),
	}, "CONFIDENCE FAILURE")

	refuse("blank perspective", []confidence.Interpretation{
		pcInterpretation("", confidence.InterpretationDoctrinal, "R", "E"),
	}, "CONFIDENCE FAILURE")
}
