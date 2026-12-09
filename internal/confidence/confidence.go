// Package confidence is the PC-02 confidence-surface leaf: the bounded
// confidence-family taxonomy of record and the closed-surface perspective
// confidence profile model
// (AUTHORITY-ECOS-F-15-LRV-PERSPECTIVE-CONDITIONING-02 EXECUTION-01 §6/§7;
// ADDENDUM-01 §4/§5; ADDENDUM-02 §6).
//
// Layering: this package is a leaf — it imports nothing but the standard
// library and the store error taxonomy, so every layer above it (the
// assertion path, the persistence providers, the operator craft boundary and
// the generation runtime) can enforce the same closed surface without an
// import inversion. The family vocabulary is the Confidence Family Registry
// of Record ratified at fifty families by AUTHORITY-ECOS-F-15-LRV-GOVERNANCE-DISPOSITION-01
// §4/§5 (families 1–25 as realised under the commission; families 26–50 as the
// approved extension; Epidemiological and Genomic explicitly RETAIN);
// internal/generation re-exports it unchanged so every recorded reference surface keeps its
// declared API.
//
// The orthogonality rule (ADDENDUM-02 §6; CFV-1..CFV-3) binds everything
// here: Confidence Family (classification) and Confidence Value (0.0→1.0)
// are independent dimensions and may never coerce one into the other — a
// Historical-Belief 0.95 and a Scientific-Model 0.95 remain distinguishable.
package confidence

import (
	"strconv"
	"strings"

	"github.com/chorais/lattice/internal/store"
)

// FamilyVocabulary is the bounded confidence-family taxonomy of record
// (PC-02 EXECUTION-01 §7; ratified as the Registry of Record by
// AUTHORITY-ECOS-F-15-LRV-GOVERNANCE-DISPOSITION-01 §4): exactly fifty
// families — the realised 1–25 core carrying every Authority-named family
// (Observed, Measured, Modelled, Inferred, Historical-Belief,
// Historical-Interpretation, Scientific-Model, Scientific-Consensus,
// Theological, Mythological, Disputed, Experimental, Governed) and the
// approved 26–50 extension. Families classify the evidential posture of a
// confidence and are independent of the confidence value; every family
// carries its CFR-R1 registry properties (definition, counterexample,
// neighbour families, primary discriminator, example assertion) in the
// filed registry review of record. The runtime ordering of families 1–25 is
// the realised order and is preserved untouched.
var FamilyVocabulary = []string{
	"Observed",
	"Measured",
	"Modelled",
	"Inferred",
	"Experimental",
	"Statistical",
	"Simulated",
	"Testimonial",
	"Historical-Belief",
	"Historical-Interpretation",
	"Historical-Record",
	"Archaeological",
	"Textual",
	"Theological",
	"Mythological",
	"Philosophical",
	"Scientific-Model",
	"Scientific-Consensus",
	"Theoretical",
	"Hypothesis",
	"Disputed",
	"Contested",
	"Governed",
	"Prescriptive",
	"Traditional",

	// Families 26–50: the approved extension of record
	// (AUTHORITY-ECOS-F-15-LRV-GOVERNANCE-DISPOSITION-01 §4; registry review
	// CFR-D1..D6), appended in registry order. Epidemiological and Genomic
	// were examined as borderline families and RETAIN
	// (GOVERNANCE-DISPOSITION-01 §5).
	"Forensic",
	"Epidemiological",
	"Clinical",
	"Replication",
	"Meta-Analytic",
	"Telemetry",
	"Mathematical",
	"Analytic",
	"Genomic",
	"Linguistic",
	"Iconographic",
	"Documentary",
	"Legal",
	"Oral-Tradition",
	"Hearsay",
	"Anecdotal",
	"Uncorroborated",
	"Expert-Judgement",
	"Professional-Consensus",
	"Revealed",
	"Divinatory",
	"Esoteric",
	"Introspective",
	"Provenance-Unclear",
	"Evidence-Absent",
}

// FamilyVocabularyMember reports membership in the confidence-family
// vocabulary of record. Unknown families are refused, never coerced
// (RAT-PCX-F3).
func FamilyVocabularyMember(family string) bool {
	for _, f := range FamilyVocabulary {
		if f == family {
			return true
		}
	}
	return false
}

// Profile is the assertion-level perspective confidence profile of record
// (PC-02 EXECUTION-01 §6; ADDENDUM-01 §2/§4): the four independent
// dimensions an assertion may carry per perspective, keyed by the
// perspective identity. The struct is the boundary type populated into the
// generated contract's map surface — struct-in-any marshals deterministically
// in declared field order, and a yaml roundtrip decodes it back to a generic
// map, which NormaliseProfiles accepts at the read surface (validate-and-
// normalise, never type-assert). The surface is closed: exactly these four
// dimensions, no extension, no collapse (RAT-PCX-F3; ADDENDUM-02 §6).
//
// Example of record (ADDENDUM-01 §5): "The Sun is Ra" under the Ancient
// Egyptian perspective carries Historical-Belief confidence, strong
// perspective posture, testimonial evidence basis and a believed knowledge
// status — with zero observational support — without becoming invalid, and
// without collapsing into "The Sun is a star" under the Modern Astronomy
// perspective.
type Profile struct {
	// ConfidenceValue is the perspective confidence value of record — a
	// decimal string in [0.0, 1.0], consumed exactly as declared. It is a
	// value dimension, independent of the family classification (CFV-1/CFV-2).
	ConfidenceValue string `yaml:"Confidence Value"`
	// ConfidenceFamily is the confidence-family classification of record —
	// a non-empty member of the vocabulary of record. It is a classification
	// dimension, independent of the value (CFV-1/CFV-2), never a confidence
	// value and never a governance surface (ADDENDUM-02 §6).
	ConfidenceFamily string `yaml:"Confidence Family"`
	// EvidenceBasis is the declared evidential posture the profile rests on
	// (EXECUTION-01 §6: evidence basis) — declared, never derived.
	EvidenceBasis string `yaml:"Evidence Basis"`
	// KnowledgeStatus is the declared knowledge-status posture of the
	// profile under the perspective (EXECUTION-01 §6: knowledge status) —
	// believed, observed, interpreted and known remain distinct classes
	// (S5-COMMISSION-01 SC-SUN-7 posture); never collapsed, never a
	// governance decision.
	KnowledgeStatus string `yaml:"Knowledge Status"`
}

// profileDimensions is the closed dimension set of record.
var profileDimensions = map[string]bool{
	"Confidence Value":  true,
	"Confidence Family": true,
	"Evidence Basis":    true,
	"Knowledge Status":  true,
}

// NormaliseProfiles validates and normalises a perspective confidence
// profiles mapping — the single closed-surface gate shared by every write
// and read surface of record (operator craft, the typed persistence paths
// and the assertion path). It accepts either the typed Profile (the write
// posture) or the decoded generic map (the yaml-roundtrip read posture) and
// returns a mapping whose values are typed Profile structs — deterministic
// to marshal, stable to replay.
//
// Fail-closed ET-1 refusals (never repaired, never defaulted):
//
//   - an empty perspective key, a non-map/non-Profile value, or a decoded
//     map carrying a key outside the four dimensions — the surface is closed
//     (RAT-PCX-F3 posture: unknown keys are refused, never coerced);
//   - any blank dimension (present means non-empty; an incomplete profile is
//     refused, never completed by default — ADDENDUM-02 §6);
//   - a family outside the vocabulary of record (CONFIDENCE FAILURE,
//     RAT-PCX-F3);
//   - a value that is not a decimal in [0.0, 1.0] (ADDENDUM-01 §2).
func NormaliseProfiles(profiles map[string]any) (map[string]any, error) {
	const op = "confidence-profile"
	if len(profiles) == 0 {
		return profiles, nil
	}
	out := make(map[string]any, len(profiles))
	for perspective, value := range profiles {
		if strings.TrimSpace(perspective) == "" {
			return nil, store.ET1(op, "", "Perspective Confidence Profiles",
				"a perspective confidence profile is keyed by an empty perspective identity — the profile surface is keyed by the perspective of record; an unnamed profile is refused, never keyed by default (CONFIDENCE FAILURE; PC-02 EXECUTION-01 §6)")
		}
		var profile Profile
		switch v := value.(type) {
		case Profile:
			profile = v
		case *Profile:
			if v == nil {
				return nil, store.ET1(op, "", "Perspective Confidence Profiles",
					"perspective "+perspective+" carries a nil profile — present means a complete profile; an absent profile is refused, never defaulted (CONFIDENCE FAILURE)")
			}
			profile = *v
		case map[string]any:
			profile = Profile{}
			for key, raw := range v {
				if !profileDimensions[key] {
					return nil, store.ET1(op, "", "Perspective Confidence Profiles",
						"perspective "+perspective+" profile declares key "+key+" outside the closed profile dimensions of record — the profile surface is closed: exactly Confidence Value, Confidence Family, Evidence Basis and Knowledge Status; an unknown key is refused, never coerced (CONFIDENCE FAILURE; RAT-PCX-F3; ADDENDUM-02 §6)")
				}
				text, ok := raw.(string)
				if !ok {
					return nil, store.ET1(op, "", "Perspective Confidence Profiles",
						"perspective "+perspective+" profile dimension "+key+" is not a string — profile dimensions are declared strings, never derived or coerced (CONFIDENCE FAILURE)")
				}
				switch key {
				case "Confidence Value":
					profile.ConfidenceValue = text
				case "Confidence Family":
					profile.ConfidenceFamily = text
				case "Evidence Basis":
					profile.EvidenceBasis = text
				case "Knowledge Status":
					profile.KnowledgeStatus = text
				}
			}
		default:
			return nil, store.ET1(op, "", "Perspective Confidence Profiles",
				"perspective "+perspective+" carries a profile of unexpected type — the profile surface accepts the typed profile of record or its decoded mapping posture; any other shape is refused, never coerced (CONFIDENCE FAILURE; RAT-PCX-F3)")
		}
		if err := validateProfile(op, perspective, profile); err != nil {
			return nil, err
		}
		out[perspective] = profile
	}
	return out, nil
}

// validateProfile enforces the four dimension floors of record.
func validateProfile(op, perspective string, p Profile) error {
	if strings.TrimSpace(p.ConfidenceValue) == "" || strings.TrimSpace(p.ConfidenceFamily) == "" ||
		strings.TrimSpace(p.EvidenceBasis) == "" || strings.TrimSpace(p.KnowledgeStatus) == "" {
		return store.ET1(op, "", "Perspective Confidence Profiles",
			"perspective "+perspective+" carries an incomplete profile — all four dimensions of record (Confidence Value, Confidence Family, Evidence Basis, Knowledge Status) are mandatory; a partial profile is refused, never completed by default (CONFIDENCE FAILURE; PC-02 EXECUTION-01 §6; ADDENDUM-02 §6)")
	}
	if !FamilyVocabularyMember(p.ConfidenceFamily) {
		return store.ET1(op, "", "Perspective Confidence Profiles",
			"perspective "+perspective+" declares confidence family "+p.ConfidenceFamily+" outside the confidence-family vocabulary of record — an unknown family is refused, never coerced (CONFIDENCE FAILURE; RAT-PCX-F3)")
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(p.ConfidenceValue), 64)
	if err != nil || value < 0.0 || value > 1.0 {
		return store.ET1(op, "", "Perspective Confidence Profiles",
			"perspective "+perspective+" declares confidence value "+p.ConfidenceValue+" which is not a decimal in [0.0, 1.0] — the confidence value is consumed exactly as declared and out-of-range values are refused, never clamped (CONFIDENCE FAILURE; ADDENDUM-01 §2)")
	}
	return nil
}

// InterpretationClass is the closed eight-class interpretation vocabulary of
// record — the canonical stance taxonomy ratified by
// AUTHORITY-ECOS-F-15-LRV-GOVERNANCE-DISPOSITION-01 §2 from the PIR review
// pack (AUTHORITY-ECOS-F-15-LRV-REGISTER-ACT-01-REVIEW-01, PIR-D1..D5). The
// classification is a dimension independent of the Confidence Family, the
// Confidence Value, the Evidence Basis and the Knowledge Status — the
// five-dimensional epistemic model (GOVERNANCE-DISPOSITION-01 §3); no
// interpretation class may collapse into any other dimension.
type InterpretationClass string

const (
	// InterpretationLiteral — the intended direct meaning of a statement as
	// written (PIR-D3 discriminator: claims the proposition as written).
	InterpretationLiteral InterpretationClass = "literal"
	// InterpretationAllegorical — meaning carried through symbolic
	// representation; symbolic truth outranks factual truth.
	InterpretationAllegorical InterpretationClass = "allegorical"
	// InterpretationInstrumental — used because it is useful, regardless of
	// truth; utility over correctness.
	InterpretationInstrumental InterpretationClass = "instrumental"
	// InterpretationNarrative — organises experience through story structure.
	InterpretationNarrative InterpretationClass = "narrative"
	// InterpretationDoctrinal — derived from a formal doctrine or belief
	// system; authority derives from doctrine.
	InterpretationDoctrinal InterpretationClass = "doctrinal"
	// InterpretationEmpirical — supported by observation or measurement.
	InterpretationEmpirical InterpretationClass = "empirical"
	// InterpretationTheoretical — derived from explanatory models; the model
	// precedes complete observation.
	InterpretationTheoretical InterpretationClass = "theoretical"
	// InterpretationContested — multiple active interpretations coexist and
	// the contradiction remains unresolved.
	InterpretationContested InterpretationClass = "contested"
)

// interpretationClasses is the closed class set of record.
var interpretationClasses = map[InterpretationClass]bool{
	InterpretationLiteral:      true,
	InterpretationAllegorical:  true,
	InterpretationInstrumental: true,
	InterpretationNarrative:    true,
	InterpretationDoctrinal:    true,
	InterpretationEmpirical:    true,
	InterpretationTheoretical:  true,
	InterpretationContested:    true,
}

// Interpretation is the assertion-level perspective interpretation of record
// (AUTHORITY-ECOS-F-15-LRV-REGISTER-ACT-01-REVIEW-01 PIR-D5 typed contract;
// ratified by GOVERNANCE-DISPOSITION-01 §2/§7): the stance an identified
// perspective takes toward the assertion's statement, classified within the
// closed eight-class vocabulary. The struct is the typed operator boundary
// of record and the closed-surface definition the gate enforces; the
// generated contract carries the field as a StructuredRecord sequence
// ([]map[string]any — the register's type vocabulary has no untyped element),
// so the contract surface holds validated canonical maps while the operator
// surface carries the typed struct — the same dual-posture discipline as the
// profile model, bounded by the generated element type. The surface is
// closed: exactly these four declared fields, no extension, no collapse into
// confidence or governance surfaces (GOVERNANCE-DISPOSITION-01 §3).
type Interpretation struct {
	// Perspective is the perspective identity of record the interpretation is
	// taken under — declared, never derived; a blank perspective is refused.
	Perspective string `yaml:"Perspective"`
	// Class is the interpretation class of record — a non-empty member of the
	// closed eight-class vocabulary. It is an interpretation dimension,
	// independent of the Confidence Family and the Confidence Value
	// (AC-PIR-3).
	Class InterpretationClass `yaml:"Class"`
	// Rationale is the declared justification for the classification — why
	// this stance, under this perspective (AC-PIR-6 boundary posture).
	Rationale string `yaml:"Rationale"`
	// EvidenceBasis is the declared evidential posture the interpretation
	// rests on — declared, never derived, independent of the profile's
	// evidence basis (AC-PIR-4: interpretation ≠ knowledge status).
	EvidenceBasis string `yaml:"Evidence Basis"`
}

// interpretationDimensions is the closed field set of record.
var interpretationDimensions = map[string]bool{
	"Perspective":    true,
	"Class":          true,
	"Rationale":      true,
	"Evidence Basis": true,
}

// NormaliseInterpretations validates and normalises a perspective
// interpretation slice — the single closed-surface gate shared by every
// write and read surface of record (operator craft, the typed persistence
// paths and the assertion path). It accepts the decoded StructuredRecord
// posture the generated contract carries ([]map[string]any) and returns a
// slice of validated canonical maps — deterministic to marshal, stable to
// replay. The empty and nil slices pass unchanged (the recorded posture of
// every existing assertion: the field is a reserved extension point, never
// populated by any recorded estate, so the gate is digest-neutral over the
// recorded estate).
//
// Fail-closed ET-1 refusals (never repaired, never defaulted):
//
//   - a decoded map carrying a key outside the closed field set — the
//     surface is closed, unknown keys are refused, never coerced;
//   - any blank field (present means non-empty; an incomplete interpretation
//     is refused, never completed by default);
//   - a class outside the closed eight-class vocabulary of record
//     (CONFIDENCE FAILURE posture: unknown classes are refused, never
//     coerced — GOVERNANCE-DISPOSITION-01 §2);
//   - a field value of unexpected type.
func NormaliseInterpretations(interpretations []map[string]any) ([]map[string]any, error) {
	const op = "confidence-interpretation"
	if len(interpretations) == 0 {
		return interpretations, nil
	}
	out := make([]map[string]any, 0, len(interpretations))
	for ordinal, raw := range interpretations {
		var interpretation Interpretation
		for key, value := range raw {
			if !interpretationDimensions[key] {
				return nil, store.ET1(op, "", "Perspective Interpretations",
					"interpretation ordinal "+strconv.Itoa(ordinal)+" declares key "+key+" outside the closed interpretation fields of record — the interpretation surface is closed: exactly Perspective, Class, Rationale and Evidence Basis; an unknown key is refused, never coerced (CONFIDENCE FAILURE; GOVERNANCE-DISPOSITION-01 §2)")
			}
			text, ok := value.(string)
			if !ok {
				return nil, store.ET1(op, "", "Perspective Interpretations",
					"interpretation ordinal "+strconv.Itoa(ordinal)+" field "+key+" is not a string — interpretation fields are declared strings, never derived or coerced (CONFIDENCE FAILURE)")
			}
			switch key {
			case "Perspective":
				interpretation.Perspective = text
			case "Class":
				interpretation.Class = InterpretationClass(text)
			case "Rationale":
				interpretation.Rationale = text
			case "Evidence Basis":
				interpretation.EvidenceBasis = text
			}
		}
		if err := validateInterpretation(op, ordinal, interpretation); err != nil {
			return nil, err
		}
		out = append(out, map[string]any{
			"Perspective":    interpretation.Perspective,
			"Class":          string(interpretation.Class),
			"Rationale":      interpretation.Rationale,
			"Evidence Basis": interpretation.EvidenceBasis,
		})
	}
	return out, nil
}

// validateInterpretation enforces the four field floors of record.
func validateInterpretation(op string, ordinal int, i Interpretation) error {
	if strings.TrimSpace(i.Perspective) == "" || strings.TrimSpace(string(i.Class)) == "" ||
		strings.TrimSpace(i.Rationale) == "" || strings.TrimSpace(i.EvidenceBasis) == "" {
		return store.ET1(op, "", "Perspective Interpretations",
			"interpretation ordinal "+strconv.Itoa(ordinal)+" carries an incomplete interpretation — all four fields of record (Perspective, Class, Rationale, Evidence Basis) are mandatory; a partial interpretation is refused, never completed by default (CONFIDENCE FAILURE; PIR-D5)")
	}
	if !interpretationClasses[i.Class] {
		return store.ET1(op, "", "Perspective Interpretations",
			"interpretation ordinal "+strconv.Itoa(ordinal)+" declares class "+string(i.Class)+" outside the closed interpretation vocabulary of record — an unknown class is refused, never coerced (CONFIDENCE FAILURE; GOVERNANCE-DISPOSITION-01 §2)")
	}
	return nil
}
