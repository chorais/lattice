// PC-02 assertion-level perspective confidence profiles — operator craft
// verification (AUTHORITY-ECOS-F-15-LRV-PERSPECTIVE-CONDITIONING-02
// EXECUTION-01 §6; ADDENDUM-01 §2/§4; ADDENDUM-02 §6): declared profiles
// materialise as the typed four-dimension closed surface inside the contract
// map, undeclared craft keeps the recorded empty map posture (every recorded
// digest unchanged), and invalid declarations are refused fail-closed at
// craft (CONFIDENCE FAILURE; RAT-PCX-F3).
package operator

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/confidence"
	"gopkg.in/yaml.v3"
)

// profilesEnvelope decodes the rendered assertion envelope's profile surface.
type profilesEnvelope struct {
	Object struct {
		PerspectiveConfidenceProfiles map[string]map[string]string `yaml:"Perspective Confidence Profiles"`
	} `yaml:"object"`
}

// pcProfile builds the Sun-example profile of record for the given family.
func pcProfile(value, family, basis, status string) confidence.Profile {
	return confidence.Profile{
		ConfidenceValue:  value,
		ConfidenceFamily: family,
		EvidenceBasis:    basis,
		KnowledgeStatus:  status,
	}
}

// TestPC_AssertionPerspectiveProfilesGolden — a declared profile mapping
// crafts into the contract surface as the closed four-dimension profile of
// record, keyed by perspective identity; the undeclared craft posture keeps
// the recorded empty map (no digest shift).
func TestPC_AssertionPerspectiveProfilesGolden(t *testing.T) {
	s := openTestSession(t)

	ref, err := s.Create(ClassAssertion, CreateRequest{
		ID:        "asrt-pc-profiles-golden",
		Statement: "The Sun is Ra.",
		PerspectiveConfidenceProfiles: map[string]confidence.Profile{
			"Ancient Egyptian": pcProfile("0.95", "Historical-Belief", "Testimonial · cult and ritual record", "Believed"),
			"Modern Astronomy": pcProfile("0.95", "Scientific-Model", "Observed · measured spectrum and luminosity", "Known"),
		},
	})
	if err != nil {
		t.Fatalf("craft profiled assertion: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve profiled assertion: %v", err)
	}
	var rendered profilesEnvelope
	if err := yaml.Unmarshal(doc, &rendered); err != nil {
		t.Fatalf("decode rendered assertion: %v", err)
	}
	profiles := rendered.Object.PerspectiveConfidenceProfiles
	if len(profiles) != 2 {
		t.Fatalf("rendered profile surface lost perspectives: %v", profiles)
	}
	ra := profiles["Ancient Egyptian"]
	if ra["Confidence Value"] != "0.95" || ra["Confidence Family"] != "Historical-Belief" ||
		ra["Evidence Basis"] == "" || ra["Knowledge Status"] != "Believed" {
		t.Fatalf("rendered profile diverges from the declared closed surface: %v", ra)
	}
	if _, collapsed := ra["Fact Status"]; collapsed {
		t.Fatalf("profile surface carries a governance/knowledge collapse key — the dimensions must stay separate (ADDENDUM-02 §6)")
	}

	// Undeclared craft: the recorded empty-map posture of record.
	ref, err = s.Create(ClassAssertion, CreateRequest{
		ID:        "asrt-pc-profiles-unprofiled",
		Statement: "The undeclared craft posture of record.",
	})
	if err != nil {
		t.Fatalf("craft unprofiled assertion: %v", err)
	}
	doc, err = s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve unprofiled assertion: %v", err)
	}
	var plain profilesEnvelope
	if err := yaml.Unmarshal(doc, &plain); err != nil {
		t.Fatalf("decode unprofiled assertion: %v", err)
	}
	if len(plain.Object.PerspectiveConfidenceProfiles) != 0 {
		t.Fatalf("undeclared craft no longer renders the recorded empty-map posture: %v", plain.Object.PerspectiveConfidenceProfiles)
	}
}

// TestPC_AssertionProfileRefusals — invalid declarations are refused
// fail-closed at craft, before any record exists (RAT-PCX-F3 posture).
func TestPC_AssertionProfileRefusals(t *testing.T) {
	s := openTestSession(t)

	refuse := func(name string, profiles map[string]confidence.Profile, want string) {
		t.Helper()
		_, err := s.Create(ClassAssertion, CreateRequest{
			ID:                            "asrt-pc-profile-refusal",
			Statement:                     "Refusal posture " + name,
			PerspectiveConfidenceProfiles: profiles,
		})
		if err == nil {
			t.Fatalf("%s: refused nothing — craft accepted an invalid profile declaration", name)
		}
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: refusal %q does not carry %q", name, err.Error(), want)
		}
	}

	refuse("unknown family", map[string]confidence.Profile{
		"Ancient Egyptian": pcProfile("0.95", "Vibes", "X", "Believed"),
	}, "CONFIDENCE FAILURE")

	refuse("incomplete profile", map[string]confidence.Profile{
		"Ancient Egyptian": pcProfile("0.95", "Historical-Belief", "Testimonial record", ""),
	}, "CONFIDENCE FAILURE")

	refuse("out-of-range value", map[string]confidence.Profile{
		"Ancient Egyptian": pcProfile("1.5", "Historical-Belief", "X", "Believed"),
	}, "CONFIDENCE FAILURE")
}
