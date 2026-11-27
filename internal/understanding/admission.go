package understanding

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"

	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Class admission realisation (AUTHORITY-ECOS-F-8-9-COMMISSION-01 D-2): the
// accepted admission contract ECOS-F:8:1 D-4 §3 (V-1..V-9, evaluated in
// order; first failure fails typed and loud) and the admission failure
// catalogue ECOS-F:8:3 D-4 (F-1..F-12, classified into the canonical failure
// registry FR-CAN-1 — no new failure classes; earliest applicable layer,
// classified exactly once; typed, fail closed, conditions-never-records;
// denials persist nothing, INV-8-13).
//
// The checks attach to the canonical named pipeline stages
// (Construct → Ingest → Validate → Arbitrate → Coerce, ADR-0154 D-2)
// without altering any stage: structural checks run at the Construct
// posture, carriage and content obligations at the Validate posture, and
// output-integrity obligations at the Coerce posture. The certified
// pipeline itself (the provider admission gate) is consumed unchanged
// underneath — contract conformance, arbitration and the Layer-A
// authority-trust gate remain exactly as certified; every class check is a
// narrowing addition on the candidate.

// admissionFailure is the typed class-admission failure surface. It carries
// the canonical FF class in the ET-1 rule field (the certified estate
// pattern: typed store errors carrying the failure class — see
// authoritytrust.AdmitGate). Denials persist nothing.
//
//	var _ admissionFailure = store.ET1(...)
const ff8 = "FF-8" // malformed construct (ADR-0157 D-8)
const ff3 = "FF-3" // authority origin unestablishable / claims contradict

// validatePosture realises the Validate-posture obligations in binding order
// (:8:1 D-4 §3): V-2 carriage floor, V-3 reference well-formedness, V-4
// must-not-travel, V-5 absence guarantees, V-6 lineage obligation, V-7
// source completeness, V-9 digest presence. The first failure fails typed
// and loud; the same condition is classified exactly once at the earliest
// applicable obligation (ADR-0157 D-8).
func validatePosture(a gen.Understanding) error {
	// V-2 — carriage floor complete (F-2 FF-9 / F-3 FF-3). PR-4 Evidence is
	// answered by the source-knowledge surface, classified at V-7 (F-9,
	// zero-source case) per the catalogue; the remaining five elements are
	// classified here.
	if err := pr1AuthorityOrigin(a); err != nil { // F-3 (FF-3)
		return err
	}
	if err := pr2AuthorityDomain(a); err != nil { // F-2 (FF-9)
		return err
	}
	if err := pr3Lineage(a); err != nil { // F-2 (FF-9)
		return err
	}
	if err := pr5Delegation(a); err != nil { // F-2 (FF-9)
		return err
	}
	// V-3 — reference well-formedness (F-4, FF-8).
	if err := checkReferences(a); err != nil {
		return err
	}
	// V-4 — must-not-travel (F-5, FF-9): no trust verdict, grant,
	// interpretation or acceptance decision in any provenance element or
	// record field (INV-8-8; ADR-0157 D-5 MUST NOT travel).
	if err := checkMustNotTravel(a); err != nil {
		return err
	}
	// V-5 — absence guarantees (F-6, FF-8): no trust fields, no Engram
	// machinery, no governance fields, no self-owned lifecycle machinery
	// (INV-8-15..INV-8-17, INV-8-26).
	if err := checkAbsenceGuarantees(a); err != nil {
		return err
	}
	// V-6 — lineage obligation (F-8, FF-9): an identity-constituting event
	// carries lineage to its predecessor. Admission never resolves
	// references (:8:3 D-2 §4), so the admission-realisable obligation is:
	// every candidate carries a lineage element (PR-3, above); any
	// supersedes reference is a declared identity-constituting event whose
	// lineage is well-formed (V-3 above). Predecessor matching is a use-time
	// behavioural obligation, not an admission check.
	// V-7 — source completeness (F-9, FF-9): at least one R-C1 source
	// reference; nothing describes nothing (:8:1 D-2 §R-C1).
	if err := pr4Evidence(a); err != nil {
		return err
	}
	// V-9 (presence posture) — integrity context present (F-11, FF-9).
	if err := pr6IntegrityContext(a); err != nil {
		return err
	}
	return nil
}

// checkReferences realises V-3 (ECOS-F:8:3 D-2 §3): every persisted reference
// is an L2 reference over an L1 identity — typed to one of R-C1..R-C6
// against the field's declared target set, carrying the target L1 identity
// unchanged, deterministic in intent (exactly one named target), and neither
// a wildcard/filter/expansion form nor an L3 locator (INV-8-18, INV-8-19,
// INV-8-20). Violation is F-4: FF-8, malformed construct.
func checkReferences(a gen.Understanding) error {
	groups := []struct {
		field string
		refs  []gen.RecordReference
		legal map[string]bool
	}{
		{"Supersedes", a.Supersedes, map[string]bool{ClassUnderstanding: true}},
		{"Derived From", a.DerivedFrom, map[string]bool{ClassUnderstanding: true}},
		{"Source Knowledge", a.SourceKnowledge, knowledgeClasses},
		{"Evidence", a.Evidence, knowledgeClasses},
		{"Understanding References", a.UnderstandingReferences, map[string]bool{ClassUnderstanding: true}},
		{"Boundary References", a.BoundaryReferences, map[string]bool{"FA-ENGRAM": true}},
	}
	for _, g := range groups {
		for _, r := range g.refs {
			if r.TargetClass == "" || r.Identifier == "" {
				return store.ET1("admit", ff8, g.field,
					"F-4 (V-3): reference is not an L2 reference over an L1 identity — target class and identifier must both be present")
			}
			if !g.legal[r.TargetClass] {
				return store.ET1("admit", ff8, g.field,
					"F-4 (V-3): reference target class "+r.TargetClass+" is outside the field's typed reference set (R-C typing)")
			}
			// No discovery expression persisted (INV-8-19): wildcard,
			// filter or expansion forms never appear in a persisted
			// reference identifier.
			if isDiscoveryExpression(r.Identifier) {
				return store.ET1("admit", ff8, g.field,
					"F-4 (V-3): reference identifier is a discovery expression form, not an L1 identity (INV-8-19): "+r.Identifier)
			}
			// No locator persisted (INV-8-20): where deterministic
			// references are required the L3 locator layer is never
			// carried.
			if r.Locator != nil {
				return store.ET1("admit", ff8, g.field,
					"F-4 (V-3): reference carries a persisted locator; deterministic references never carry locators (INV-8-20)")
			}
		}
	}
	return nil
}

// knowledgeClasses is the R-C1/R-C3 typed target set: the eight FA knowledge
// classes (ECOS-F:8:1 D-2 §R-C1/R-C3).
var knowledgeClasses = map[string]bool{
	"FA-ASSERTION":              true,
	"FA-RELATIONSHIP":           true,
	"FA-RELATIONSHIP-AGGREGATE": true,
	"FA-COLLECTION":             true,
	"FA-PERSPECTIVE":            true,
	"FA-LENS":                   true,
	"FA-ENGRAM":                 true,
	"FA-UNDERSTANDING-EVENT":    true,
}

// isDiscoveryExpression reports whether an identifier is a discovery
// expression form (wildcard, filter or expansion) rather than a determinate
// L1 identity (INV-8-19).
func isDiscoveryExpression(id string) bool {
	for _, r := range id {
		switch r {
		case '*', '?', '[', '{':
			return true
		}
	}
	return false
}

// trustMarkers is the realised must-not-travel scan vocabulary (V-4): keys
// that carry trust verdicts, authority grants, trust interpretations or
// acceptance decisions masquerading as provenance. The scan is key-vocabulary
// based and deterministic; it never evaluates trust and never inspects
// values semantically beyond the marker set.
var trustMarkers = []string{
	"trust verdict", "trust verdicts", "trust grant", "trust grants",
	"authority grant", "authority grants", "acceptance decision",
	"acceptance decisions", "trust interpretation", "trust interpretations",
	"trust evaluation", "trust outcome", "trust state", "trust posture",
}

// machineryMarkers is the realised absence-guarantee scan vocabulary (V-5):
// keys that carry trust fields, Engram machinery, governance-effecting
// fields or self-owned lifecycle machinery (INV-8-15..INV-8-17, INV-8-26).
var machineryMarkers = []string{
	"engram", "governance", "lifecycle", "trust", "re-evaluate",
	"reevaluate", "scheduling", "projection", "stimulus", "visibility",
}

// checkMustNotTravel realises V-4 (F-5, FF-9): scans every carriage surface
// (provenance block, replay pins, canonical input digests, metadata, and
// every descriptive sequence element) for trust-content markers (INV-8-8).
func checkMustNotTravel(a gen.Understanding) error {
	surfaces := carriageSurfaces(a)
	for _, s := range surfaces {
		if hit := scanKeys(s.content, trustMarkers); hit != "" {
			return store.ET1("admit", FF9, s.field,
				"F-5 (V-4): trust content detected in carriage — element "+hit+" carries must-not-travel vocabulary (INV-8-8; ADR-0157 D-5)")
		}
	}
	return nil
}

// checkAbsenceGuarantees realises V-5 (F-6, FF-8): scans every carriage
// surface for prohibited machinery markers (INV-8-15..INV-8-17, INV-8-26).
func checkAbsenceGuarantees(a gen.Understanding) error {
	surfaces := carriageSurfaces(a)
	for _, s := range surfaces {
		if hit := scanKeys(s.content, machineryMarkers); hit != "" {
			return store.ET1("admit", ff8, s.field,
				"F-6 (V-5): prohibited machinery detected — element "+hit+" carries absence-guarantee vocabulary (INV-8-15..INV-8-17, INV-8-26)")
		}
	}
	return nil
}

type carriageSurface struct {
	field   string
	content map[string]any
}

// carriageSurfaces enumerates the candidate's structured carriage surfaces
// for the V-4/V-5 scans.
func carriageSurfaces(a gen.Understanding) []carriageSurface {
	surfaces := []carriageSurface{
		{"Provenance", a.Provenance},
		{"Replay Pins", a.ReplayPins},
		{"Canonical Input Digests", a.CanonicalInputDigests},
		{"Metadata", a.Metadata},
	}
	for _, m := range a.UnderstandingResults {
		surfaces = append(surfaces, carriageSurface{"Understanding Results", m})
	}
	surfaces = append(surfaces, sequenceSurfaces("Understanding Candidates", a.UnderstandingCandidates)...)
	surfaces = append(surfaces, sequenceSurfaces("Understanding Signals", a.UnderstandingSignals)...)
	return surfaces
}

func sequenceSurfaces(field string, seq []map[string]any) []carriageSurface {
	out := make([]carriageSurface, 0, len(seq))
	for _, m := range seq {
		out = append(out, carriageSurface{field, m})
	}
	return out
}

// scanAllCarriage scans every carriage surface of the artefact for a
// prohibited marker (used by the boundary-evidence builders, which must
// witness the whole carriage, not only the provenance surface). Returns the
// first "surface.key" hit, or "" when clean.
func scanAllCarriage(a gen.Understanding, markers []string) string {
	for _, s := range carriageSurfaces(a) {
		if hit := scanKeys(s.content, markers); hit != "" {
			return s.field + "." + hit
		}
	}
	return ""
}

// scanKeys walks a carriage map (recursively) and returns the first key
// whose normalised form contains any marker. Returns "" when clean.
func scanKeys(content map[string]any, markers []string) string {
	if content == nil {
		return ""
	}
	for _, k := range sortedKeys(content) {
		if containsMarker(k, markers) {
			return k
		}
		if nested, ok := content[k].(map[string]any); ok {
			if hit := scanKeys(nested, markers); hit != "" {
				return k + "." + hit
			}
		}
		if seq, ok := content[k].([]any); ok {
			for _, el := range seq {
				if m, ok := el.(map[string]any); ok {
					if hit := scanKeys(m, markers); hit != "" {
						return k + "." + hit
					}
				}
			}
		}
	}
	return ""
}

// containsMarker reports whether a key carries any marker vocabulary
// (case-insensitive substring match against the marker set).
func containsMarker(key string, markers []string) bool {
	normalised := lower(key)
	for _, m := range markers {
		if len(m) > 0 && indexOf(normalised, m) >= 0 {
			return true
		}
	}
	return false
}

// canonicalDigestInput is the digest-input surface of an Understanding
// Artefact: the full semantic content of the record excluding the canonical
// production digest itself (self-reference) and the Metadata block
// (operational, non-semantic — ADR-0140 D-2 posture). Field order is fixed;
// YAML map keys render sorted, so the rendering is deterministic.
type canonicalDigestInput struct {
	Id                      string                `yaml:"Id"`
	Namespace               string                `yaml:"Namespace"`
	Name                    string                `yaml:"Name"`
	Version                 string                `yaml:"Version"`
	UnderstandingResults    []map[string]any      `yaml:"Understanding Results"`
	UnderstandingCandidates []map[string]any      `yaml:"Understanding Candidates"`
	UnderstandingSignals    []map[string]any      `yaml:"Understanding Signals"`
	Authority               string                `yaml:"Authority"`
	Provenance              map[string]any        `yaml:"Provenance"`
	Supersedes              []gen.RecordReference `yaml:"Supersedes"`
	DerivedFrom             []gen.RecordReference `yaml:"Derived From"`
	SourceKnowledge         []gen.RecordReference `yaml:"Source Knowledge"`
	Evidence                []gen.RecordReference `yaml:"Evidence"`
	UnderstandingReferences []gen.RecordReference `yaml:"Understanding References"`
	BoundaryReferences      []gen.RecordReference `yaml:"Boundary References"`
	ReplayPins              map[string]any        `yaml:"Replay Pins"`
	CanonicalInputDigests   map[string]any        `yaml:"Canonical Input Digests"`
}

// ComputeDigest computes the canonical production digest of an artefact: the
// SHA-256 digest of the canonical rendering of the digest-input surface
// (hex-encoded). This is the realised mechanism choice under the PR-6
// change-detectability requirement (ADR-0157 D-4: the requirement is
// change-detectability, never a mechanism). The digest is
// provider-independent (CP4-C6) and consumed by replay comparison
// (INV-8-22).
func ComputeDigest(a gen.Understanding) (string, error) {
	data, err := yaml.Marshal(canonicalDigestInput{
		Id:                      a.Id,
		Namespace:               a.Namespace,
		Name:                    a.Name,
		Version:                 a.Version,
		UnderstandingResults:    a.UnderstandingResults,
		UnderstandingCandidates: a.UnderstandingCandidates,
		UnderstandingSignals:    a.UnderstandingSignals,
		Authority:               a.Authority,
		Provenance:              a.Provenance,
		Supersedes:              a.Supersedes,
		DerivedFrom:             a.DerivedFrom,
		SourceKnowledge:         a.SourceKnowledge,
		Evidence:                a.Evidence,
		UnderstandingReferences: a.UnderstandingReferences,
		BoundaryReferences:      a.BoundaryReferences,
		ReplayPins:              a.ReplayPins,
		CanonicalInputDigests:   a.CanonicalInputDigests,
	})
	if err != nil {
		return "", store.ET1("digest", FF9, "Canonical Production Digest",
			"F-11 (V-9): canonical digest rendering failed: "+err.Error())
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// verifyDigests realises V-9's Coerce-posture verifiability (F-11, FF-9):
// the carried canonical production digest must equal the recomputed digest
// of the coerced record's digest-input surface — PR-6 is answerable and
// verifiable against the coerced record (INV-8-22 comparison anchor). The
// digest is never rewritten by verification (CR-5).
func verifyDigests(a gen.Understanding) error {
	computed, err := ComputeDigest(a)
	if err != nil {
		return err
	}
	if a.CanonicalProductionDigest != computed {
		return store.ET1("admit", FF9, "Canonical Production Digest",
			"F-11 (V-9): canonical production digest unverifiable — carried digest does not match the coerced record's digest-input surface (INV-8-22)")
	}
	return nil
}

// roundTrip realises V-8 (F-10, FF-8): the coerced durable record, re-read
// through the certified persistence path, is byte-identical to the committed
// document (RESTART-BASELINE-01 §7; ECOS-CON-ADM-01 §3 row 4). Nothing
// divergent persists.
func roundTrip(committed, reread []byte) error {
	if !bytes.Equal(committed, reread) {
		return store.ET1("admit", ff8, "",
			"F-10 (V-8): output-integrity failure — re-read record is not byte-identical to the committed document (ECOS-CON-ADM-01 §3 row 4)")
	}
	return nil
}

// F7Duplicate realises F-7's posture note: duplicate/collision at record
// identity is classified ET-1 at record identity by the certified Store-seam
// discipline (ECOS-CON-ADM-01 §2A) and is consumed, not reclassified. The
// provider's duplicate-identity gate raises it during the certified
// pipeline; this package adds no duplicate gate of its own (single
// classification, earliest applicable layer).
const F7Duplicate = "F-7 duplicate/collision at record identity: classified ET-1 by the certified provider gate (ECOS-CON-ADM-01 §2A; consumed, not reclassified)"

// F12ReplayUnpinable realises F-12's posture: a replay-required input that
// cannot be pinned to provenance or canonical digest is FF-9 class on the
// unpinable element at admission carriage (INV-8-21) and a typed replay
// refusal at replay time (FM-1); it is never approximated or substituted.
const F12ReplayUnpinable = "F-12 replay-input unpinable: FF-9 class on the unpinable element (INV-8-21; INV-8-23; FM-1)"

// sortedKeys returns map keys in sorted order for deterministic scans.
func sortedKeys[K cmp.Ordered, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	// Insertion sort: the carriage maps are small; no dependency needed.
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}

func lower(s string) string {
	out := []rune(s)
	for i, r := range out {
		if r >= 'A' && r <= 'Z' {
			out[i] = r + ('a' - 'A')
		}
	}
	return string(out)
}

func indexOf(s, sub string) int {
	n, m := len(s), len(sub)
	if m == 0 {
		return 0
	}
	for i := 0; i+m <= n; i++ {
		if s[i:i+m] == sub {
			return i
		}
	}
	return -1
}
