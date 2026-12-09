// PC-02 confidence-surface verification suite
// (AUTHORITY-ECOS-F-15-LRV-PERSPECTIVE-CONDITIONING-02 EXECUTION-01 §6/§7;
// ADDENDUM-01 §4/§5; ADDENDUM-02 §6): the closed-surface perspective
// confidence profile gate — golden normalisation over both the typed write
// posture and the yaml-roundtrip decoded read posture, family/value
// orthogonality (CFV-1..CFV-3), the ratified 50-family Registry of Record
// bound (AUTHORITY-ECOS-F-15-LRV-GOVERNANCE-DISPOSITION-01 §4), and the
// fail-closed refusal guards (RAT-PCX-F3 posture).
package confidence

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// raProfile is the "The Sun is Ra" posture of record (ADDENDUM-01 §5):
// Historical-Belief family, strong perspective value, testimonial basis,
// believed knowledge status — with zero observational support, without
// becoming invalid.
func raProfile() Profile {
	return Profile{
		ConfidenceValue:  "0.95",
		ConfidenceFamily: "Historical-Belief",
		EvidenceBasis:    "Testimonial · cult and ritual record",
		KnowledgeStatus:  "Believed",
	}
}

// starProfile is the "The Sun is a star" posture of record: Scientific-Model
// family at the same value — distinguishable from raProfile at identical
// confidence value (CFV-1/CFV-2 orthogonality).
func starProfile() Profile {
	return Profile{
		ConfidenceValue:  "0.95",
		ConfidenceFamily: "Scientific-Model",
		EvidenceBasis:    "Observed · measured spectrum and luminosity",
		KnowledgeStatus:  "Known",
	}
}

// TestNormaliseProfilesGolden — both the typed write posture and the decoded
// generic-map read posture (the yaml roundtrip shape) normalise to the same
// typed profile structs; the empty map passes unchanged (the recorded
// posture of every existing assertion).
func TestNormaliseProfilesGolden(t *testing.T) {
	empty, err := NormaliseProfiles(map[string]any{})
	if err != nil {
		t.Fatalf("empty map refused: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty map did not pass unchanged: %v", empty)
	}

	declared := map[string]any{
		"Ancient Egyptian": raProfile(),
		"Modern Astronomy": starProfile(),
		"Ptolemaic Cosmology": Profile{
			ConfidenceValue:  "0.80",
			ConfidenceFamily: "Historical-Interpretation",
			EvidenceBasis:    "Textual · Almagest predictive record",
			KnowledgeStatus:  "Interpreted",
		},
	}
	out, err := NormaliseProfiles(declared)
	if err != nil {
		t.Fatalf("typed posture refused: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("normalised map lost perspectives: %d", len(out))
	}
	for _, perspective := range []string{"Ancient Egyptian", "Modern Astronomy", "Ptolemaic Cosmology"} {
		if _, ok := out[perspective].(Profile); !ok {
			t.Fatalf("perspective %q did not normalise to the typed profile of record: %T", perspective, out[perspective])
		}
	}

	// Decoded read posture: the yaml roundtrip shape of the same profiles.
	decoded := map[string]any{
		"Ancient Egyptian": map[string]any{
			"Confidence Value":  "0.95",
			"Confidence Family": "Historical-Belief",
			"Evidence Basis":    "Testimonial · cult and ritual record",
			"Knowledge Status":  "Believed",
		},
	}
	roundtrip, err := NormaliseProfiles(decoded)
	if err != nil {
		t.Fatalf("decoded read posture refused: %v", err)
	}
	if roundtrip["Ancient Egyptian"] != raProfile() {
		t.Fatalf("decoded roundtrip diverges from the typed posture: %#v", roundtrip["Ancient Egyptian"])
	}

	// Orthogonality of record (CFV-1/CFV-2): same value, different families
	// — both valid, both distinguishable, neither coercing the other.
	if raProfile().ConfidenceValue != starProfile().ConfidenceValue {
		t.Fatalf("test posture broken: orthogonality fixture requires equal values")
	}
	if raProfile().ConfidenceFamily == starProfile().ConfidenceFamily {
		t.Fatalf("test posture broken: orthogonality fixture requires distinct families")
	}
}

// TestFamilyVocabularyBound — the taxonomy of record is bounded at exactly
// fifty families — the realised 1–25 core plus the ratified 26–50 extension
// (AUTHORITY-ECOS-F-15-LRV-GOVERNANCE-DISPOSITION-01 §4; Epidemiological and
// Genomic RETAIN per §5) — and carries every Authority-named family
// (EXECUTION-01 §7); unknown families are not members (RAT-PCX-F3).
func TestFamilyVocabularyBound(t *testing.T) {
	if len(FamilyVocabulary) != 50 {
		t.Fatalf("vocabulary of record drifted from the ratified ≤50 Registry of Record: %d families", len(FamilyVocabulary))
	}
	seen := map[string]bool{}
	for _, f := range FamilyVocabulary {
		if f == "" || seen[f] {
			t.Fatalf("vocabulary of record carries a blank or duplicated family: %q", f)
		}
		seen[f] = true
		if !FamilyVocabularyMember(f) {
			t.Fatalf("declared family %q is not a member of its own vocabulary", f)
		}
	}
	for _, named := range []string{
		"Observed", "Measured", "Modelled", "Inferred", "Historical-Belief",
		"Historical-Interpretation", "Scientific-Model", "Scientific-Consensus",
		"Theological", "Mythological", "Disputed", "Experimental", "Governed",
	} {
		if !seen[named] {
			t.Fatalf("Authority-named family %q missing from the vocabulary of record", named)
		}
	}
	// The ratified 26–50 extension of record (GOVERNANCE-DISPOSITION-01 §4),
	// including the two borderline families examined and RETAINed (§5).
	for _, extended := range []string{
		"Forensic", "Epidemiological", "Clinical", "Replication",
		"Meta-Analytic", "Telemetry", "Mathematical", "Analytic", "Genomic",
		"Linguistic", "Iconographic", "Documentary", "Legal", "Oral-Tradition",
		"Hearsay", "Anecdotal", "Uncorroborated", "Expert-Judgement",
		"Professional-Consensus", "Revealed", "Divinatory", "Esoteric",
		"Introspective", "Provenance-Unclear", "Evidence-Absent",
	} {
		if !seen[extended] {
			t.Fatalf("ratified extension family %q missing from the Registry of Record", extended)
		}
	}
	if FamilyVocabularyMember("Vibes") {
		t.Fatalf("unknown family accepted — RAT-PCX-F3 broken")
	}
}

// TestNormaliseProfilesRefusals — the fail-closed refusal guards: unknown
// family, incomplete profile, unknown decoded key, non-string dimension,
// out-of-range or non-decimal value, empty perspective key, nil profile and
// unexpected value type. Every refusal is a typed ET-1 CONFIDENCE FAILURE —
// never repaired, never coerced, never defaulted.
func TestNormaliseProfilesRefusals(t *testing.T) {
	refuse := func(name string, profiles map[string]any, want string) {
		t.Helper()
		_, err := NormaliseProfiles(profiles)
		if err == nil {
			t.Fatalf("%s: refused nothing — the closed surface accepted an invalid profile", name)
		}
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: refusal %q does not carry %q", name, err.Error(), want)
		}
		if !store.IsET1(err) {
			t.Fatalf("%s: refusal is not a typed ET-1: %T", name, err)
		}
	}

	refuse("unknown family", map[string]any{"P": Profile{
		ConfidenceValue: "0.9", ConfidenceFamily: "Vibes",
		EvidenceBasis: "X", KnowledgeStatus: "Believed",
	}}, "CONFIDENCE FAILURE")

	refuse("incomplete profile", map[string]any{"P": Profile{
		ConfidenceValue: "0.9", ConfidenceFamily: "Observed",
		EvidenceBasis: "X",
	}}, "CONFIDENCE FAILURE")

	refuse("unknown decoded key", map[string]any{"P": map[string]any{
		"Confidence Value": "0.9", "Confidence Family": "Observed",
		"Evidence Basis": "X", "Knowledge Status": "Known",
		"Governance Verdict": "Approved",
	}}, "CONFIDENCE FAILURE")

	refuse("non-string dimension", map[string]any{"P": map[string]any{
		"Confidence Value": 0.9, "Confidence Family": "Observed",
		"Evidence Basis": "X", "Knowledge Status": "Known",
	}}, "CONFIDENCE FAILURE")

	refuse("out-of-range value", map[string]any{"P": Profile{
		ConfidenceValue: "1.5", ConfidenceFamily: "Observed",
		EvidenceBasis: "X", KnowledgeStatus: "Known",
	}}, "CONFIDENCE FAILURE")

	refuse("non-decimal value", map[string]any{"P": Profile{
		ConfidenceValue: "strong", ConfidenceFamily: "Observed",
		EvidenceBasis: "X", KnowledgeStatus: "Known",
	}}, "CONFIDENCE FAILURE")

	refuse("empty perspective key", map[string]any{"": Profile{
		ConfidenceValue: "0.9", ConfidenceFamily: "Observed",
		EvidenceBasis: "X", KnowledgeStatus: "Known",
	}}, "CONFIDENCE FAILURE")

	refuse("nil profile", map[string]any{"P": (*Profile)(nil)}, "CONFIDENCE FAILURE")

	refuse("unexpected value type", map[string]any{"P": "0.9"}, "CONFIDENCE FAILURE")
}

// raInterpretation is the "The Sun is Ra" doctrinal posture of record
// (PIR-D3): the Ancient Egyptian perspective classifies the assertion as a
// doctrine-derived stance, with the rationale and evidence basis declared
// independently of any confidence profile (AC-PIR-3/AC-PIR-4).
func raInterpretation() Interpretation {
	return Interpretation{
		Perspective:   "Ancient Egyptian",
		Class:         InterpretationDoctrinal,
		Rationale:     "The assertion's authority derives from the Ra doctrine, not from observation.",
		EvidenceBasis: "Textual · cult and liturgical record",
	}
}

// starInterpretation is the "The Sun is a star" empirical posture of record.
func starInterpretation() Interpretation {
	return Interpretation{
		Perspective:   "Modern Astronomy",
		Class:         InterpretationEmpirical,
		Rationale:     "The assertion is supported by measured spectrum and luminosity.",
		EvidenceBasis: "Measured · solar spectrum and luminosity record",
	}
}

// TestNormaliseInterpretationsGolden — the decoded StructuredRecord posture
// (the generated contract slice shape) normalises to validated canonical
// maps; the empty and nil slices pass unchanged (the recorded posture of
// every existing assertion — the gate is digest-neutral over the estate).
func TestNormaliseInterpretationsGolden(t *testing.T) {
	empty, err := NormaliseInterpretations([]map[string]any{})
	if err != nil {
		t.Fatalf("empty slice refused: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("empty slice did not pass unchanged: %v", empty)
	}
	nilSlice, err := NormaliseInterpretations(nil)
	if err != nil {
		t.Fatalf("nil slice refused: %v", err)
	}
	if len(nilSlice) != 0 {
		t.Fatalf("nil slice did not pass unchanged: %v", nilSlice)
	}

	declared := []map[string]any{
		{
			"Perspective":    "Ancient Egyptian",
			"Class":          "doctrinal",
			"Rationale":      "The assertion's authority derives from the Ra doctrine, not from observation.",
			"Evidence Basis": "Textual · cult and liturgical record",
		},
		{
			"Class":          "empirical",
			"Evidence Basis": "Measured · solar spectrum and luminosity record",
			"Perspective":    "Modern Astronomy",
			"Rationale":      "The assertion is supported by measured spectrum and luminosity.",
		},
	}
	out, err := NormaliseInterpretations(declared)
	if err != nil {
		t.Fatalf("decoded posture refused: %v", err)
	}
	if len(out) != 2 {
		t.Fatalf("normalised slice lost interpretations: %d", len(out))
	}
	// Every eight-class member of record normalises; the closed class set is
	// exactly the ratified vocabulary (GOVERNANCE-DISPOSITION-01 §2).
	for _, class := range []InterpretationClass{
		InterpretationLiteral, InterpretationAllegorical, InterpretationInstrumental,
		InterpretationNarrative, InterpretationDoctrinal, InterpretationEmpirical,
		InterpretationTheoretical, InterpretationContested,
	} {
		member := []map[string]any{{
			"Perspective": "P", "Class": string(class),
			"Rationale": "R", "Evidence Basis": "E",
		}}
		if _, err := NormaliseInterpretations(member); err != nil {
			t.Fatalf("ratified class %q refused: %v", class, err)
		}
	}
	// Interpretation independence of record (AC-PIR-3/AC-PIR-4): the same
	// assertion may carry a doctrinal interpretation and a Historical-Belief
	// confidence profile without either dimension collapsing into the other.
	ra := raInterpretation()
	profile := raProfile()
	if ra.Class == InterpretationClass(profile.ConfidenceFamily) {
		t.Fatalf("test posture broken: interpretation class must not coincide with the confidence family surface")
	}
}

// TestNormaliseInterpretationsRefusals — the fail-closed refusal guards:
// unknown decoded key, incomplete interpretation, unknown class, non-string
// field and nil-element posture. Every refusal is a typed ET-1 CONFIDENCE
// FAILURE — never repaired, never coerced, never defaulted.
func TestNormaliseInterpretationsRefusals(t *testing.T) {
	refuse := func(name string, interpretations []map[string]any, want string) {
		t.Helper()
		_, err := NormaliseInterpretations(interpretations)
		if err == nil {
			t.Fatalf("%s: refused nothing — the closed surface accepted an invalid interpretation", name)
		}
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: refusal %q does not carry %q", name, err.Error(), want)
		}
		if !store.IsET1(err) {
			t.Fatalf("%s: refusal is not a typed ET-1: %T", name, err)
		}
	}

	refuse("unknown decoded key", []map[string]any{{
		"Perspective": "P", "Class": "doctrinal",
		"Rationale": "R", "Evidence Basis": "E",
		"Knowledge Status": "Believed",
	}}, "CONFIDENCE FAILURE")

	refuse("incomplete interpretation", []map[string]any{{
		"Perspective": "P", "Class": "doctrinal",
		"Rationale": "R",
	}}, "CONFIDENCE FAILURE")

	refuse("unknown class", []map[string]any{{
		"Perspective": "P", "Class": "vibes",
		"Rationale": "R", "Evidence Basis": "E",
	}}, "CONFIDENCE FAILURE")

	refuse("non-string field", []map[string]any{{
		"Perspective": "P", "Class": 8,
		"Rationale": "R", "Evidence Basis": "E",
	}}, "CONFIDENCE FAILURE")

	refuse("nil interpretation element", []map[string]any{nil}, "CONFIDENCE FAILURE")
}
