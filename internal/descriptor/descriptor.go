// Package descriptor realises the LRV corpus descriptor infrastructure
// (ECOS-F:15 LRV; AUTHORITY-ECOS-F-15-LRV-A1-ARCHITECTURE-01, formerly
// delivered as LRV-ADDENDUM-04 "Corpus Descriptor Architecture" — the Act-ID
// collision with the S2 Realisation Matrices addendum was resolved by
// AUTHORITY-ECOS-F-15-LRV-A1-RESOLUTION-01; realised under
// AUTHORITY-ECOS-F-15-LRV-A1-REALISATION-01).
//
// A descriptor is data, not code: it declares an example's identity, domain,
// purpose, questions, perspectives, lenses, evidence and expected outcomes.
// The harness loads, validates and digests the descriptor before any runtime
// stage executes (A1-REALISATION-01 §5: Load → Validate → Digest → Bind),
// and every refusal in this package is fail-closed and structural (store.ET1)
// — a refused descriptor produces no runtime inputs, no estate writes and no
// journal.
//
// Governing discipline of record:
//
//   - DV-1..DV-4   required fields and declared postures (no silent absence)
//   - DV-5         hashable without runtime execution
//   - SE-1..SE-4   versioned evolution; unknown schema versions are refused,
//     never defaulted; older known revisions still execute
//   - RAT-A1-R-F1..F5 (A1-REALISATION-01 §10) the failure battery
package descriptor

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"sort"

	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// SchemaVersionOfRecord is the only known descriptor schema version. A
// descriptor declaring any other version — including no version at all — is
// refused, never silently executed as the latest (RAT-A1-F2 / RAT-A1-R-F2;
// SE-2/SE-4).
const SchemaVersionOfRecord = 1

// Domain vocabulary of record (A1-ARCHITECTURE-01 §7). The primary and
// secondary domain fields draw on this closed set.
var domainVocabulary = map[string]bool{
	"knowledge":       true,
	"belief":          true,
	"philosophy":      true,
	"contradiction":   true,
	"discovery":       true,
	"decision-making": true,
	"governance":      true,
}

// Evidence posture of record (DV-3): a descriptor either declares evidence
// records or explicitly records the No-Evidence test posture. A silently
// absent evidence declaration is refused — the posture must be a declared
// datum, because the journal must be able to evidence which posture executed.
const (
	EvidencePostureDeclared = "declared"
	EvidencePostureNone     = "none"
)

// Evidence is one declared input record of the descriptor's declared basis.
type Evidence struct {
	ID      string `yaml:"id"`
	Source  string `yaml:"source"`
	Content string `yaml:"content"`
	// ConfidenceFamily is the PC-02 declared confidence-family classification
	// of the record's evidential posture (EXECUTION-01 §7; ADDENDUM-02 §6).
	// Optional-means-optional: absence is a disclosed posture. Validation
	// against the confidence-family vocabulary of record occurs at generation
	// binding time (CONFIDENCE FAILURE), not here — the descriptor schema
	// does not import the generation vocabulary (disclosed adaptation).
	ConfidenceFamily string `yaml:"confidence_family,omitempty"`
}

// EvidenceDecl is the evidence declaration: a declared record list or the
// explicit No-Evidence posture. The custom decoding accepts either the
// sequence form or the scalar `none`; every other form is refused.
type EvidenceDecl struct {
	Posture string
	Records []Evidence
}

// UnmarshalYAML implements strict evidence-posture decoding (DV-3).
func (e *EvidenceDecl) UnmarshalYAML(value *yaml.Node) error {
	const op = "descriptor.evidence"
	switch value.Kind {
	case yaml.ScalarNode:
		if value.Value == "none" && value.Tag == "!!str" {
			e.Posture = EvidencePostureNone
			return nil
		}
		return store.ET1(op, "", "evidence",
			fmt.Sprintf("evidence scalar %q is not the declared No-Evidence posture — declare evidence records or the exact posture `none` (DV-3)", value.Value))
	case yaml.SequenceNode:
		e.Posture = EvidencePostureDeclared
		e.Records = nil
		if len(value.Content) == 0 {
			return store.ET1(op, "", "evidence",
				"evidence is an empty sequence — declare at least one evidence record or the explicit posture `none`; a silently empty declaration is refused (DV-3)")
		}
		for i, item := range value.Content {
			var rec Evidence
			if err := item.Decode(&rec); err != nil {
				return store.ET1(op, "", "evidence", fmt.Sprintf("evidence record %d does not decode: %v", i, err))
			}
			e.Records = append(e.Records, rec)
		}
		return nil
	default:
		return store.ET1(op, "", "evidence", "evidence must be a record sequence or the scalar posture `none` (DV-3)")
	}
}

// MarshalYAML renders the canonical evidence form used by the descriptor
// digest — the digest depends only on descriptor content (A1-REALISATION-01 §7).
func (e EvidenceDecl) MarshalYAML() (any, error) {
	if e.Posture == EvidencePostureNone {
		return "none", nil
	}
	if e.Records == nil {
		e.Records = []Evidence{}
	}
	return e.Records, nil
}

// PerspectiveBinding is the PC-02 per-perspective execution binding
// (AUTHORITY-ECOS-F-15-LRV-PERSPECTIVE-CONDITIONING-02 EXECUTION-01 §4): the
// declared PI-1..PI-5 conditioning inputs for one declared perspective. Every
// field is optional; a binding with all fields absent is lawful (the
// perspective executes unconditioned beyond its identity).
type PerspectiveBinding struct {
	// Explanation is PI-5: the descriptor-declared explanation of what the
	// perspective holds — carried verbatim into generation, never derived.
	Explanation string `yaml:"explanation,omitempty"`
	// Questions is the per-perspective question subset (EXECUTION-01 §5
	// Independent Runs model): each declared question executes as an
	// independent run under this perspective. Absent means all declared
	// questions of the descriptor.
	Questions []string `yaml:"questions,omitempty"`
	// Evidence is PI-4: the declared prioritisation order over declared
	// evidence-record ids — the order is the prioritisation. Absent means the
	// descriptor's declared record order.
	Evidence []string `yaml:"evidence,omitempty"`
}

// PerspectiveBindings is the declared per-perspective binding map of the
// descriptor. The map renders deterministically for the descriptor digest:
// the canonical form is a sorted-by-perspective sequence, so the digest is a
// function of descriptor content only (A1-REALISATION-01 §7; RAT-A1-G2 —
// yaml.v3 map iteration order would otherwise leak nondeterminism into the
// digest).
type PerspectiveBindings map[string]PerspectiveBinding

// canonicalBinding is one entry of the canonical digest form.
type canonicalBinding struct {
	Perspective string             `yaml:"perspective"`
	Binding     PerspectiveBinding `yaml:"binding"`
}

// MarshalYAML renders the canonical sorted form used by the descriptor
// digest. A nil map renders as absent (omitempty), so the canonical form of
// every recorded descriptor — and therefore its recorded digest — is
// unchanged.
func (b PerspectiveBindings) MarshalYAML() (any, error) {
	if b == nil {
		return nil, nil
	}
	keys := make([]string, 0, len(b))
	for k := range b {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]canonicalBinding, 0, len(keys))
	for _, k := range keys {
		out = append(out, canonicalBinding{Perspective: k, Binding: b[k]})
	}
	return out, nil
}

// // Expected is the declared expected-outcome estate (DV-4). Pointer fields
// distinguish "declared" from "unset": a descriptor that declares no expected
// outcome at all is refused. Unknown capability keys are refused at decode
// time by the strict loader (RAT-A1-F4 / RAT-A1-R-F3).
type Expected struct {
	ContradictionsVisible *bool `yaml:"contradictions_visible,omitempty"`
	GovernanceBypassCount *int  `yaml:"governance_bypass_count,omitempty"`
	LineageRequired       *bool `yaml:"lineage_required,omitempty"`
}

// declared reports whether at least one expected outcome is declared (DV-4).
func (e Expected) declared() bool {
	return e.ContradictionsVisible != nil || e.GovernanceBypassCount != nil || e.LineageRequired != nil
}

// Descriptor is the schema v1 descriptor of record (A1-ARCHITECTURE-01 §4;
// LRV-H1-A1-D1 field table). Field order is canonical: the digest is computed
// over the struct's canonical YAML form, so it depends only on descriptor
// content, never on file formatting, comments or execution environment.
type Descriptor struct {
	ID            string `yaml:"id"`
	SchemaVersion int    `yaml:"schema_version"`
	Title         string `yaml:"title"`
	Domain        string `yaml:"domain"`
	Category      string `yaml:"category"`
	Purpose       string `yaml:"purpose"`

	Questions    []string `yaml:"questions"`
	Perspectives []string `yaml:"perspectives"`
	Lenses       []string `yaml:"lenses"`

	Evidence EvidenceDecl `yaml:"evidence"`
	Expected Expected     `yaml:"expected"`

	// Classification of record (A1-ARCHITECTURE-01 §7) — optional; declared
	// values are validated against the closed vocabularies.
	PrimaryDomain   string `yaml:"primary_domain,omitempty"`
	SecondaryDomain string `yaml:"secondary_domain,omitempty"`
	RiskClass       string `yaml:"risk_class,omitempty"`
	ValidationClass string `yaml:"validation_class,omitempty"`

	// PerspectiveBindings is the PC-02 per-perspective conditioning binding
	// (EXECUTION-01 §4) — optional; a nil map is the unconditioned posture of
	// record and leaves every recorded descriptor digest unchanged.
	PerspectiveBindings PerspectiveBindings `yaml:"perspective_bindings,omitempty"`
}

// Load reads and strictly decodes a descriptor file. Unknown fields —
// including unknown capability declarations — are refused at decode time
// (RAT-A1-F4 / RAT-A1-R-F3): the descriptor of record is exactly what is
// declared, nothing is silently dropped.
func Load(path string) (*Descriptor, error) {
	const op = "descriptor.Load"
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, store.ET1(op, "", "Descriptor File", "read descriptor file: "+err.Error())
	}
	return Parse(data)
}

// Parse strictly decodes descriptor bytes. Decoding is fail-closed: unknown
// fields are refused, never ignored.
func Parse(data []byte) (*Descriptor, error) {
	const op = "descriptor.Parse"
	var d Descriptor
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&d); err != nil {
		return nil, store.ET1(op, "", "Descriptor", "descriptor does not decode against schema v1 of record — unknown fields and unknown capability declarations are refused, never silently dropped (RAT-A1-F4 / RAT-A1-R-F3): "+err.Error())
	}
	return &d, nil
}

// Validate applies the DV-1..DV-4 battery and the closed-vocabulary checks,
// fail-closed and in order. Every refusal names the rule that fired (D2 §3).
func (d *Descriptor) Validate() error {
	const op = "descriptor.Validate"
	// RAT-A1-R-F2 / RAT-A1-F2 — unknown schema version is refused, never
	// defaulted to the latest known version (SE-2/SE-4).
	if d.SchemaVersion != SchemaVersionOfRecord {
		return store.ET1(op, "", "Schema Version",
			fmt.Sprintf("descriptor declares schema version %d — the only known version of record is %d; an unknown or missing schema version is refused, never executed as latest (RAT-A1-F2 / RAT-A1-R-F2; SE-4)", d.SchemaVersion, SchemaVersionOfRecord))
	}
	// DV-1 — identity fields.
	if d.ID == "" || d.Title == "" || d.Domain == "" || d.Purpose == "" {
		return store.ET1(op, "", "Descriptor Identity",
			"descriptor identity incomplete — id, title, domain and purpose are all mandatory (DV-1); a refused descriptor produces no runtime inputs (RAT-A1-R-F1)")
	}
	if !idVocabularyOK(d.ID) {
		return store.ET1(op, "", "Descriptor Identity",
			"descriptor id "+quoteOrEmpty(d.ID)+" is outside the example vocabulary of record — ids carry the EX-* or SUN-P* prefix (DV-1; D2 §2)")
	}
	if !domainVocabulary[d.Domain] {
		return store.ET1(op, "", "Descriptor Domain",
			"descriptor domain "+quoteOrEmpty(d.Domain)+" is outside the closed domain vocabulary of record (DV-1; RAT-A1-R-F4 posture)")
	}
	// DV-2 — questions.
	if len(d.Questions) == 0 {
		return store.ET1(op, "", "Questions",
			"descriptor declares no questions — at least one question is mandatory (DV-2)")
	}
	for i, q := range d.Questions {
		if q == "" {
			return store.ET1(op, "", "Questions", fmt.Sprintf("question %d is empty (DV-2)", i))
		}
	}
	// Perspectives (D1 §2: >= 1 declared; the run's executed perspective is
	// bound from the descriptor).
	if len(d.Perspectives) == 0 {
		return store.ET1(op, "", "Perspectives",
			"descriptor declares no perspectives — at least one perspective is mandatory (A1-ARCHITECTURE-01 §4; D1 §2)")
	}
	for i, p := range d.Perspectives {
		if p == "" {
			return store.ET1(op, "", "Perspectives", fmt.Sprintf("perspective %d is empty (D1 §2)", i))
		}
	}
	for i, l := range d.Lenses {
		if l == "" {
			return store.ET1(op, "", "Lenses", fmt.Sprintf("lens %d is empty (D1 §2)", i))
		}
	}
	// DV-3 — evidence declared or the explicit No-Evidence posture.
	switch d.Evidence.Posture {
	case EvidencePostureDeclared:
		for i, r := range d.Evidence.Records {
			if r.ID == "" || r.Source == "" || r.Content == "" {
				return store.ET1(op, "", "Evidence", fmt.Sprintf("evidence record %d is incomplete — id, source and content are all mandatory (DV-3)", i))
			}
		}
	case EvidencePostureNone:
		// the declared No-Evidence test posture (DV-3)
	default:
		return store.ET1(op, "", "Evidence",
			"evidence posture undeclared — declare evidence records or the explicit posture `none`; a silently absent evidence declaration is refused (DV-3)")
	}
	// PC-02 binding battery (EXECUTION-01 §4; ADDENDUM-02 §4): declared
	// bindings are validated fail-closed before any runtime execution. Every
	// refusal is a BINDING FAILURE of record.
	if err := d.validateBindings(); err != nil {
		return err
	}
	// DV-4 — expected outcomes.
	if !d.Expected.declared() {
		return store.ET1(op, "", "Expected Outcomes",
			"descriptor declares no expected outcomes — at least one expected outcome is mandatory (DV-4)")
	}
	// Classification vocabulary (A1-ARCHITECTURE-01 §7) — declared values
	// only; absence is a disclosed posture, not a default.
	if d.PrimaryDomain != "" && !domainVocabulary[d.PrimaryDomain] {
		return store.ET1(op, "", "Primary Domain", "primary domain "+quoteOrEmpty(d.PrimaryDomain)+" is outside the closed domain vocabulary (§7)")
	}
	if d.SecondaryDomain != "" && !domainVocabulary[d.SecondaryDomain] {
		return store.ET1(op, "", "Secondary Domain", "secondary domain "+quoteOrEmpty(d.SecondaryDomain)+" is outside the closed domain vocabulary (§7)")
	}
	if d.RiskClass != "" && d.RiskClass != "low" && d.RiskClass != "medium" && d.RiskClass != "high" {
		return store.ET1(op, "", "Risk Class", "risk class "+quoteOrEmpty(d.RiskClass)+" is outside the closed vocabulary low/medium/high (§7)")
	}
	if d.ValidationClass != "" && d.ValidationClass != "golden" && d.ValidationClass != "dark" && d.ValidationClass != "failure" {
		return store.ET1(op, "", "Validation Class", "validation class "+quoteOrEmpty(d.ValidationClass)+" is outside the closed vocabulary golden/dark/failure (§7)")
	}
	return nil
}

// validateBindings applies the PC-02 binding battery: every binding key
// must name a declared perspective exactly; every bound question must be a
// declared question of the descriptor; every bound evidence id must be a
// declared evidence record, declared exactly once. All refusals are BINDING
// FAILURE of record (ADDENDUM-02 §4) and fire before any runtime execution
// (AC-A1-R-8 posture).
func (d *Descriptor) validateBindings() error {
	const op = "descriptor.bindings"
	if d.PerspectiveBindings == nil {
		return nil
	}
	perspectives := make(map[string]bool, len(d.Perspectives))
	for _, p := range d.Perspectives {
		perspectives[p] = true
	}
	questions := make(map[string]bool, len(d.Questions))
	for _, q := range d.Questions {
		questions[q] = true
	}
	records := make(map[string]bool, len(d.Evidence.Records))
	for _, r := range d.Evidence.Records {
		records[r.ID] = true
	}
	keys := make([]string, 0, len(d.PerspectiveBindings))
	for k := range d.PerspectiveBindings {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		b := d.PerspectiveBindings[k]
		if !perspectives[k] {
			return store.ET1(op, "", "Perspective Binding",
				"binding declares perspective "+quoteOrEmpty(k)+" which is not a declared perspective of the descriptor — bindings bind declared perspectives only; an unboundable key is a binding failure and is refused (BINDING FAILURE; PC-02 EXECUTION-01 §4)")
		}
		seenQ := make(map[string]bool, len(b.Questions))
		for _, q := range b.Questions {
			if q == "" {
				return store.ET1(op, "", "Perspective Binding",
					"binding for perspective "+quoteOrEmpty(k)+" declares an empty question — blank bindings are refused, never skipped (BINDING FAILURE)")
			}
			if !questions[q] {
				return store.ET1(op, "", "Perspective Binding",
					"binding for perspective "+quoteOrEmpty(k)+" declares question "+quoteOrEmpty(q)+" which is not a declared question of the descriptor — bindings subset the declared question set only (BINDING FAILURE; EXECUTION-01 §5)")
			}
			if seenQ[q] {
				return store.ET1(op, "", "Perspective Binding",
					"binding for perspective "+quoteOrEmpty(k)+" declares question "+quoteOrEmpty(q)+" more than once — the question set is a set, not a multiset (BINDING FAILURE)")
			}
			seenQ[q] = true
		}
		if len(b.Evidence) > 0 && d.Evidence.Posture != EvidencePostureDeclared {
			return store.ET1(op, "", "Perspective Binding",
				"binding for perspective "+quoteOrEmpty(k)+" declares an evidence prioritisation but the descriptor declares the No-Evidence posture — there is no declared basis to prioritise (BINDING FAILURE; DV-3)")
		}
		seenE := make(map[string]bool, len(b.Evidence))
		for _, id := range b.Evidence {
			if id == "" {
				return store.ET1(op, "", "Perspective Binding",
					"binding for perspective "+quoteOrEmpty(k)+" declares an empty evidence id — blank bindings are refused, never skipped (BINDING FAILURE)")
			}
			if !records[id] {
				return store.ET1(op, "", "Perspective Binding",
					"binding for perspective "+quoteOrEmpty(k)+" declares evidence id "+quoteOrEmpty(id)+" which is not a declared evidence record of the descriptor — prioritisation binds declared records only (BINDING FAILURE; PI-4)")
			}
			if seenE[id] {
				return store.ET1(op, "", "Perspective Binding",
					"binding for perspective "+quoteOrEmpty(k)+" declares evidence id "+quoteOrEmpty(id)+" more than once — the prioritisation is a strict order (BINDING FAILURE; PI-4)")
			}
			seenE[id] = true
		}
	}
	return nil
}

// Digest computes the descriptor digest of record: SHA-256 over the
// descriptor's canonical YAML form. It depends only on descriptor content —
// never on file formatting, comments, execution timestamp or environment
// (A1-REALISATION-01 §7) — so the same descriptor content reproduces the same
// digest across runs and replays (RAT-A1-G2 / RAT-A1-R-G2).
func (d *Descriptor) Digest() (string, error) {
	const op = "descriptor.Digest"
	canonical, err := yaml.Marshal(d)
	if err != nil {
		return "", store.ET1(op, "", "Descriptor Digest", "canonical descriptor form does not marshal: "+err.Error())
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}

// LoadValidated executes the bridge's required opening sequence — Load →
// Validate → Digest (A1-REALISATION-01 §5) — as one fail-closed step. The
// returned digest is the descriptor digest of record for journal carriage.
func LoadValidated(path string) (*Descriptor, string, error) {
	d, err := Load(path)
	if err != nil {
		return nil, "", err
	}
	if err := d.Validate(); err != nil {
		return nil, "", err
	}
	digest, err := d.Digest()
	if err != nil {
		return nil, "", err
	}
	return d, digest, nil
}

// idVocabularyOK reports whether the id carries the example vocabulary of
// record: the EX-* or SUN-P* prefix (DV-1; D2 §2).
func idVocabularyOK(id string) bool {
	return (len(id) >= 3 && id[:3] == "EX-") || (len(id) >= 5 && id[:5] == "SUN-P")
}

func quoteOrEmpty(s string) string {
	if s == "" {
		return "(empty)"
	}
	return "'" + s + "'"
}
