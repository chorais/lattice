// Package registergen implements the WP-04 generation framework: it loads the
// Canonical Contract Register (ADR-0140 F-4; CC-2) and derives every
// generated artefact exclusively from it — generated Go contract types and
// validators, positive and negative fixtures, contract documentation, the
// CC-3 crosswalk, and the regeneration gate.
//
// Generated artefacts are never edited by hand; manual drift is detected by
// the regeneration gate (registergen.Verify).
package registergen

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Register models contracts/register.yaml.
type Register struct {
	Register struct {
		ID               string `yaml:"id"`
		Title            string `yaml:"title"`
		Authority        string `yaml:"authority"`
		Revision         int    `yaml:"revision"`
		Revised          string `yaml:"revised"`
		Obligation       string `yaml:"obligation"`
		Generator        string `yaml:"generator"`
		GeneratorVersion string `yaml:"generator_version"`
		DocumentEnvelope struct {
			RevisionField       string `yaml:"revision_field"`
			TypeField           string `yaml:"type_field"`
			ObjectField         string `yaml:"object_field"`
			UnknownEnvelopeKeys string `yaml:"unknown_envelope_keys"`
		} `yaml:"document_envelope"`
		SupportedRevisions []int `yaml:"supported_revisions"`
	} `yaml:"register"`
	EnumerationAuthority EnumerationAuthority            `yaml:"enumeration_authority"`
	ProvenanceChain      ProvenanceChainDeclaration      `yaml:"provenance_chain"`
	AuthorityTrust       AuthorityTrustDeclaration       `yaml:"authority_trust"`
	DeclaredTrustContext DeclaredTrustContextDeclaration `yaml:"declared_trust_context"`
	RegistrySeam         RegistrySeamDeclaration         `yaml:"registry_seam"`
	FamiliesDir          string                          `yaml:"families_dir"`
}

// ProvenanceChainElement is one declared element of the canonical six-element
// provenance chain (ADR-0157 D-4; REGISTRY-ARCHITECTURE PL-4, register
// revision 13). Question is transcribed verbatim from the owning
// determination. Surfaces names the register-declared answering surfaces
// (contract field names that already exist in class contracts — no source
// record is amended); AnsweredByEnvelope marks PR-6, whose answer is the
// canonical document envelope itself rather than a record field.
type ProvenanceChainElement struct {
	ID                 string   `yaml:"id"`
	Name               string   `yaml:"name"`
	Question           string   `yaml:"question"`
	Carriage           string   `yaml:"carriage"`
	Surfaces           []string `yaml:"surfaces"`
	AnsweredByEnvelope bool     `yaml:"answered_by_envelope"`
	SurfaceNote        string   `yaml:"surface_note"`
}

// ProvenanceChainDeclaration is the register's provenance_chain block: the
// machinery-level declaration of the canonical chain and its carriage
// model (ADR-0157 D-4/D-5; must-answer, may-travel, must-not).
type ProvenanceChainDeclaration struct {
	Note          string `yaml:"note"`
	CarriageModel struct {
		MustAnswer string `yaml:"must_answer"`
		MayTravel  string `yaml:"may_travel"`
		MustNot    string `yaml:"must_not"`
	} `yaml:"carriage_model"`
	Elements []ProvenanceChainElement `yaml:"elements"`
}

// AuthorityTrustDeclaration is the register's authority_trust block: the
// machinery-level declaration of the Layer A authority-trust admission gate
// (ADR-0157 D-2; PL-4 M-L5). ClaimSurface names the contract surface whose
// presence marks a class as an authority-claim class; FailureClasses names
// the existing failure classes the gate refuses under (FF-3/FF-9) — no new
// class is created (ADR-0157 D-8).
type AuthorityTrustDeclaration struct {
	Note         string `yaml:"note"`
	Purpose      string `yaml:"purpose"`
	Inputs       string `yaml:"inputs"`
	Outputs      string `yaml:"outputs"`
	OutputsNote  string `yaml:"outputs_note"`
	ClaimSurface struct {
		Field     string `yaml:"field"`
		FieldType string `yaml:"field_type"`
	} `yaml:"claim_surface"`
	ClaimSurfaceNote   string   `yaml:"claim_surface_note"`
	FailureClasses     []string `yaml:"failure_classes"`
	FailureClassesNote string   `yaml:"failure_classes_note"`
	Bounds             []string `yaml:"bounds"`
}

// DeclaredTrustContextDeclaration is the register's declared_trust_context
// block: the machinery-level declaration of the LD-6 determination (PL-0
// D-L1, CLOSED; PL-4 M-L6). It records, as register data, that the subject
// class persists Trust Level as Declared Trust Context — declared state
// only, never a trust verdict, never bypassing local evaluation.
type DeclaredTrustContextDeclaration struct {
	Note         string   `yaml:"note"`
	SubjectClass string   `yaml:"subject_class"`
	Disposition  []string `yaml:"disposition"`
	Discipline   string   `yaml:"discipline"`
}

// RegistrySeamModeDeclaration is one declared registry-mode scheme (IA-04
// §16) with the registry authority it designates. Authority is the declared
// name of the authority the scheme consults; the local resolution machinery
// recognises exactly one consultable authority (the Canonical Contract
// Register, see LocalRegistryAuthority) and treats any other declared value
// as an authority with no local realisation.
type RegistrySeamModeDeclaration struct {
	Mode          string `yaml:"mode"`
	Authority     string `yaml:"authority"`
	AuthorityNote string `yaml:"authority_note"`
}

// RegistrySeamDeclaration is the register's registry_seam block: the
// machinery-level declaration of the Registry Seam (ADR-0153;
// REGISTRY-ARCHITECTURE PL-5 M-L3). It declares the resolution regime, the
// exact-designation rule, the reserved registry-mode schemes with their
// designated authorities, the reachable failure classes and the seam bounds.
type RegistrySeamDeclaration struct {
	Note               string                        `yaml:"note"`
	Purpose            string                        `yaml:"purpose"`
	Inputs             string                        `yaml:"inputs"`
	Outputs            string                        `yaml:"outputs"`
	OutputsNote        string                        `yaml:"outputs_note"`
	Regime             string                        `yaml:"regime"`
	RegimeNote         string                        `yaml:"regime_note"`
	DesignationRule    string                        `yaml:"designation_rule"`
	Modes              []RegistrySeamModeDeclaration `yaml:"modes"`
	FailureClasses     []string                      `yaml:"failure_classes"`
	FailureClassesNote string                        `yaml:"failure_classes_note"`
	Bounds             []string                      `yaml:"bounds"`
}

// LocalRegistryAuthority is the authority value the local resolution
// machinery recognises as consultable: the Canonical Contract Register
// itself. A declared mode authority other than this value is an authority
// with no local realisation (consultation cannot complete).
const LocalRegistryAuthority = "canonical-contract-register"

// ClosedSetDeclaration is a register-level closed-set declaration under
// enumeration_authority.closed_sets (REGISTRY-ARCHITECTURE PL-2): a named,
// separately amendment-gated value vocabulary consumed by machinery-level
// generated constructs (constructs that are not class fields). Every value
// such a construct admits traces to this declaration (RLQ-3 traceability).
type ClosedSetDeclaration struct {
	Name      string   `yaml:"set"`
	Values    []string `yaml:"values"`
	Authority string   `yaml:"authority"`
}

// EnumerationAuthority is the register's enumeration-authority block. Per-
// field closed and open sets remain declared in class entries; the
// closed_sets here are the register-level machinery vocabularies.
type EnumerationAuthority struct {
	Note       string                 `yaml:"note"`
	ClosedSets []ClosedSetDeclaration `yaml:"closed_sets"`
	OpenSets   []ClosedSetDeclaration `yaml:"open_sets"`
}

// DesignationSetName is the register-level closed set that carries the
// authority-designation vocabulary (ADR-0152; REGISTRY-ARCHITECTURE PL-2).
// The reference-validation machinery consumes exactly this declaration; it
// is required so the designation layer can never admit a value that does
// not trace to the Register.
const DesignationSetName = "authority-designation"

// DesignationSet returns the register-declared authority-designation
// vocabulary, failing closed when the register does not declare it.
func (r Register) DesignationSet() (ClosedSetDeclaration, error) {
	for _, cs := range r.EnumerationAuthority.ClosedSets {
		if cs.Name == DesignationSetName {
			return cs, nil
		}
	}
	return ClosedSetDeclaration{}, fmt.Errorf("register enumeration_authority: required closed set %q is not declared", DesignationSetName)
}

// ProvenanceChainElementIDs are the canonical chain element identifiers the
// register must declare (ADR-0157 D-4). The declaration is required: a
// register lacking it fails the generation gate, never silently generates a
// chain-less contract surface.
var ProvenanceChainElementIDs = []string{"PR-1", "PR-2", "PR-3", "PR-4", "PR-5", "PR-6"}

// AuthorityTrustClaimField and AuthorityTrustClaimFieldType are the declared
// authority-claim surface (the field name and abstract type whose presence
// marks a contract class as an authority-claim class, ADR-0157 D-2).
const (
	AuthorityTrustClaimField     = "Authority"
	AuthorityTrustClaimFieldType = "StructuredRecord"
)

// DeclaredTrustContextSubjectClass is the class the LD-6 disposition is
// declared over.
const DeclaredTrustContextSubjectClass = "FB-TRUST-POSTURE-RECORD"

// ProvenanceChainDeclaration returns the register-declared provenance chain,
// failing closed when the register does not declare it.
func (r Register) ProvenanceChainDeclaration() (ProvenanceChainDeclaration, error) {
	d := r.ProvenanceChain
	if len(d.Elements) == 0 {
		return ProvenanceChainDeclaration{}, fmt.Errorf("register provenance_chain: the canonical chain is not declared")
	}
	return d, nil
}

// AuthorityTrustDeclaration returns the register-declared Layer A
// authority-trust gate declaration, failing closed when absent.
func (r Register) AuthorityTrustDeclaration() (AuthorityTrustDeclaration, error) {
	d := r.AuthorityTrust
	if strings.TrimSpace(d.ClaimSurface.Field) == "" {
		return AuthorityTrustDeclaration{}, fmt.Errorf("register authority_trust: the Layer A authority-trust gate is not declared")
	}
	return d, nil
}

// DeclaredTrustContextDeclaration returns the register-declared LD-6
// disposition, failing closed when absent.
func (r Register) DeclaredTrustContextDeclaration() (DeclaredTrustContextDeclaration, error) {
	d := r.DeclaredTrustContext
	if strings.TrimSpace(d.SubjectClass) == "" {
		return DeclaredTrustContextDeclaration{}, fmt.Errorf("register declared_trust_context: the LD-6 disposition is not declared")
	}
	return d, nil
}

// RegistrySeamDeclaration returns the register-declared Registry Seam
// declaration, failing closed when absent or malformed.
func (r Register) RegistrySeamDeclaration() (RegistrySeamDeclaration, error) {
	d := r.RegistrySeam
	if strings.TrimSpace(d.Purpose) == "" {
		return RegistrySeamDeclaration{}, fmt.Errorf("register registry_seam: the Registry Seam is not declared")
	}
	if strings.TrimSpace(d.Regime) == "" || len(d.Modes) == 0 {
		return RegistrySeamDeclaration{}, fmt.Errorf("register registry_seam: regime and modes must be declared")
	}
	for _, m := range d.Modes {
		if strings.TrimSpace(m.Mode) == "" || strings.TrimSpace(m.Authority) == "" {
			return RegistrySeamDeclaration{}, fmt.Errorf("register registry_seam: every mode must declare its designated authority")
		}
	}
	if len(d.FailureClasses) == 0 {
		return RegistrySeamDeclaration{}, fmt.Errorf("register registry_seam: the reachable failure classes must be declared")
	}
	return d, nil
}

// Classification is the D2-1/D2-2 responsibility-grade record of a class entry.
type Classification struct {
	Grade string `yaml:"grade"`
	Basis string `yaml:"basis"`
}

// Invariant is a class-level contract invariant.
type Invariant struct {
	ID   string `yaml:"id"`
	Rule string `yaml:"rule"`
}

// Field is a field-level contract entry (D2-1 derivation from the owning ADR's
// ratified responsibility table).
type Field struct {
	Name          string   `yaml:"name"`
	Type          string   `yaml:"type"`
	ElementType   string   `yaml:"element_type"`
	Cardinality   string   `yaml:"cardinality"`
	Required      bool     `yaml:"required"`
	Carriage      string   `yaml:"carriage"`
	Enum          []string `yaml:"enum"`
	EnumAuthority string   `yaml:"enum_authority"`
	ValueRule     string   `yaml:"value_rule"`
	TypedTargets  []string `yaml:"typed_targets"`
	OwningADR     string   `yaml:"owning_adr"`

	// Notes carries the register's field-level provenance prose. Only one
	// consumer is mechanical: a field whose notes open with the "IR-1
	// identity field" marker is the register-marked canonical identity of
	// its class (OBS-4:3-A discipline — identity resolves from register
	// authority, never from structural inference alone).
	Notes string `yaml:"notes"`
}

// Class is a register class entry — either field-level implemented or
// class-level staged (never silently lapsed: CC-4 discipline).
type Class struct {
	ID                  string         `yaml:"id"`
	Name                string         `yaml:"name"`
	Status              string         `yaml:"status"`
	Generation          string         `yaml:"generation"`
	OwningADR           string         `yaml:"owning_adr"`
	OwningDetermination string         `yaml:"owning_determination"`
	DerivationSource    string         `yaml:"derivation_source"`
	Classification      Classification `yaml:"classification"`
	Fields              []Field        `yaml:"fields"`
	Invariants          []Invariant    `yaml:"invariants"`
	FieldDerivation     string         `yaml:"field_derivation"`
	StagingRef          string         `yaml:"staging_ref"`
	DeferralNote        string         `yaml:"deferral_note"`
}

// Family models one contracts/families/*.yaml file.
type Family struct {
	Family struct {
		ID                 string `yaml:"id"`
		Name               string `yaml:"name"`
		OwningADR          string `yaml:"owning_adr"`
		ClassCountDeclared int    `yaml:"class_count_declared"`
	} `yaml:"family"`
	Classes []Class `yaml:"classes"`

	// FileName is the families-dir file this family was loaded from, set by
	// LoadContractSource and emitted into generated provenance (ECOS-F:4:0
	// A-1): the multi-class provenance header lists the family files that
	// contribute implemented classes.
	FileName string `yaml:"-"`
}

// ContractSource is the fully loaded register context.
type ContractSource struct {
	Root     string
	Register Register
	Families []Family
}

// repoRoot resolves the Lattice repository root from this file's location so
// the generator behaves identically regardless of working directory.
func repoRoot() string {
	_, thisFile, _, _ := runtime.Caller(0)
	// thisFile: <root>/internal/registergen/model.go
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}

// LoadContractSource loads the register and every family file.
func LoadContractSource() (*ContractSource, error) {
	root := repoRoot()
	regPath := filepath.Join(root, "contracts", "register.yaml")
	regData, err := os.ReadFile(regPath)
	if err != nil {
		return nil, fmt.Errorf("read register: %w", err)
	}
	var reg Register
	if err := yaml.Unmarshal(regData, &reg); err != nil {
		return nil, fmt.Errorf("parse register: %w", err)
	}

	famDir := filepath.Join(root, "contracts", reg.FamiliesDir)
	entries, err := os.ReadDir(famDir)
	if err != nil {
		return nil, fmt.Errorf("read families dir: %w", err)
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)

	src := &ContractSource{Root: root, Register: reg}
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(famDir, name))
		if err != nil {
			return nil, fmt.Errorf("read family %s: %w", name, err)
		}
		var fam Family
		if err := yaml.Unmarshal(data, &fam); err != nil {
			return nil, fmt.Errorf("parse family %s: %w", name, err)
		}
		if got := len(fam.Classes); got != fam.Family.ClassCountDeclared {
			return nil, fmt.Errorf("family %s: declared class count %d but found %d", name, fam.Family.ClassCountDeclared, got)
		}
		fam.FileName = name
		src.Families = append(src.Families, fam)
	}
	return src, nil
}

// ImplementedClasses returns every field-level implemented class whose
// generation is active, in register load order. The WP-04 foundation carried
// exactly one (FA-ASSERTION); ECOS-F:4:0 generalises the generation pipeline
// to the full implemented population so cohort realisation (ECOS-F:4:1+)
// promotes classes by register amendment alone.
func (s *ContractSource) ImplementedClasses() []Class {
	var out []Class
	for _, fam := range s.Families {
		for _, c := range fam.Classes {
			if c.Status == "field-level-implemented" && c.Generation == "active" {
				out = append(out, c)
			}
		}
	}
	return out
}

// ImplementedClass returns the single field-level implemented class
// (FA-ASSERTION in the WP-04 foundation). Retained for callers of the
// single-class era; multi-class callers use ImplementedClasses.
func (s *ContractSource) ImplementedClass() (Class, error) {
	for _, fam := range s.Families {
		for _, c := range fam.Classes {
			if c.Status == "field-level-implemented" && c.Generation == "active" {
				return c, nil
			}
		}
	}
	return Class{}, fmt.Errorf("no field-level implemented class found in register")
}

// FamilyClass pairs a class with its owning family for crosswalk production.
type FamilyClass struct {
	FamilyID   string
	FamilyName string
	Class      Class
}

// AllClasses returns every class entry across all families in load order.
func (s *ContractSource) AllClasses() []FamilyClass {
	var out []FamilyClass
	for _, fam := range s.Families {
		for _, c := range fam.Classes {
			out = append(out, FamilyClass{fam.Family.ID, fam.Family.Name, c})
		}
	}
	return out
}

// GoType maps an ADR-0140 D-3 abstract type to an implementation-layer Go
// type. This mapping carries no contract authority (ADR-0140 D-3 layer
// allocation): the Register fixes per-field types; Go is a derivation target.
//
// Nullability is cardinality-scoped (ECOS-F:15 WS-B-4,
// AUTHORITY-ECOS-F-15-WS-B-4-PREREQUISITE-DISPOSITION-01, Option B): fields
// whose contract posture admits explicit null derive as nullable Go
// carriage; exactly-one fields retain their non-nullable carriage (the
// canonical string carriage for exactly-one RecordReference fields is
// preserved — PR-1 reference-carriage preservation). Understanding
// Confidence (the register's sole zero-or-one ConfidenceValue, DG-03
// DP-UE-D + ACM-1..6) derives as *string: Present and Absent are distinct
// carriage states and an absent confidence must render as explicit null,
// never as an empty scalar (ACM-2/ACM-3: no coercion, no fabrication).
func GoType(f Field) string {
	switch f.Type {
	case "Identifier", "Text", "LadderPosition", "ClosedEnumValue",
		"ClassificationMarker":
		return "string"
	case "ConfidenceValue":
		if f.Cardinality == "exactly-one" {
			return "string"
		}
		return "*string"
	case "StructuredRecord", "Metadata":
		return "map[string]any"
	case "RecordReferenceSet":
		return "[]RecordReference"
	case "RecordReference":
		if f.Cardinality == "exactly-one" {
			return "string"
		}
		return "*RecordReference"
	case "Sequence":
		return "[]map[string]any"
	default:
		return "string"
	}
}

// GoFieldName converts a contract field name to a Go struct field name.
// Parenthetical and other non-identifier characters are sanitised (ECOS-F:4:0
// A-6): a name such as "Maturity State (Provisional)" derives the mechanical
// identifier MaturityStateProvisional — the parenthetical qualifier is carried
// as prose, never as raw punctuation.
func GoFieldName(name string) string {
	parts := strings.Fields(name)
	var b strings.Builder
	for _, p := range parts {
		p = sanitiseIdentifierPart(p)
		if p == "" {
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		b.WriteString(p[1:])
	}
	return b.String()
}

// sanitiseIdentifierPart strips every rune that cannot appear in a Go
// identifier segment.
func sanitiseIdentifierPart(p string) string {
	var b strings.Builder
	for _, r := range p {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		}
	}
	return b.String()
}

// IdentityNamespaceOf derives the ADR-0151 namespace component of a
// contract class (PL-1): the leading family qualifier (the segment before
// the first hyphen) is namespace, not type name — the established L-27
// rule, shared with GoTypeName. FA-ASSERTION derives FA; FABRIC-FF-B derives
// FABRIC (the qualified fabric-label form keeps the FABRIC family prefix).
func IdentityNamespaceOf(classID string) string {
	if i := strings.Index(classID, "-"); i >= 0 {
		return classID[:i]
	}
	return classID
}

// IdentityNameOf derives the ADR-0151 name component of a contract class
// (PL-1): the class identifier remainder after the family qualifier.
// FA-ASSERTION derives ASSERTION; FABRIC-FF-B derives FF-B.
func IdentityNameOf(classID string) string {
	if i := strings.Index(classID, "-"); i >= 0 {
		return classID[i+1:]
	}
	return classID
}

// GoTypeName derives the generated Go struct type name for a contract class
// (ECOS-F:4:0 A-1/A-6). The leading family qualifier (the segment before the
// first hyphen) is namespace, not type name: FA-ASSERTION derives Assertion,
// FABRIC-FF-B derives FFB. Derivation is mechanical and deterministic:
// segments of one or two characters are treated as acronyms and carried
// uppercased (FF, B); longer segments are capitalised (ASSERTION →
// Assertion, EVOLUTION → Evolution).
func GoTypeName(classID string) string {
	s := classID
	if i := strings.Index(s, "-"); i >= 0 {
		s = s[i+1:]
	}
	parts := strings.FieldsFunc(s, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_')
	})
	var b strings.Builder
	for _, p := range parts {
		if p == "" {
			continue
		}
		if len(p) <= 2 {
			b.WriteString(p)
			continue
		}
		b.WriteString(strings.ToUpper(p[:1]))
		b.WriteString(strings.ToLower(p[1:]))
	}
	return b.String()
}

// EnumerationPosture is the ratified enumeration posture of a field
// (ADR-0140 Determination 6; ECOS-F:4:0 A-4). The posture records how a
// field's value set is governed; only closed postures carry enforceable
// membership.
type EnumerationPosture string

const (
	// PostureClosedVerbatim: a D-6 closed set transcribed value-carrying from
	// the owning determination (membership enforced, E-ENUM-MEMBERSHIP).
	PostureClosedVerbatim EnumerationPosture = "closed-verbatim"
	// PostureClosedDerived: a closed set whose members derive from a derived
	// structural reading of the owning determination, disclosed in
	// enum_authority (ECOS-F:3:3 precedent). Membership enforced.
	PostureClosedDerived EnumerationPosture = "closed-derived"
	// PostureReferenceCarried: the owning determination is named as the value
	// source; membership is never enumerated in the Register (Registry Owns
	// Meaning).
	PostureReferenceCarried EnumerationPosture = "reference-carrying"
	// PostureRecordedNotEnumerated: the value surface is recorded in the
	// field's value_rule prose and is deliberately not enumerated.
	PostureRecordedNotEnumerated EnumerationPosture = "recorded-not-enumerated"
	// PostureOpen: no ratified enumeration posture; the surface is open.
	PostureOpen EnumerationPosture = "open"
)

// EnumerationPostureOf classifies a field's ratified enumeration posture from
// register data alone. Classification is mechanical and deterministic: an
// inline enum is a closed set (verbatim unless the enum_authority discloses a
// derived reading); otherwise a reference-carrying carriage wins, then a
// recorded-not-enumerated value_rule marker; anything else is open.
func EnumerationPostureOf(f Field) EnumerationPosture {
	if len(f.Enum) > 0 {
		if strings.Contains(strings.ToLower(f.EnumAuthority), "derived") {
			return PostureClosedDerived
		}
		return PostureClosedVerbatim
	}
	if f.Carriage == "reference-carrying" {
		return PostureReferenceCarried
	}
	if strings.Contains(f.ValueRule, "recorded-not-enumerated") {
		return PostureRecordedNotEnumerated
	}
	return PostureOpen
}
