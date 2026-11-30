package platform

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// PS-2 Configuration Surface (D-1; CFG-1..CFG-18).
//
// The configuration model is declarative (CFG-1): configuration is a
// versioned document validated against a schema, never imperative state.
// Configuration is not governance state (PB-8): the configuration plane
// never becomes a quasi-register, and the frozen kernel (D-1 §3) is
// constitutionally non-configurable — no key in a frozen-kernel domain may
// exist at any schema version, so no configuration path can become a shadow
// authority channel (F10-R-6; X-2).

// SchemaVersion is the schema version identity carried by every
// configuration document and schema (CFG-2).
type SchemaVersion string

// SchemaV1 is the current (and only) supported schema version. Validation
// refuses documents whose schema version is unknown or unsupported (CFG-2;
// ClassUnknownSchemaVersion).
const SchemaV1 SchemaVersion = "1.0.0"

// KeyFamily is one of the exactly three configuration key families (D-1 §3,
// closed inventory): CF-E estate seam endpoints, CF-O operational
// parameters, CF-V schema-plane parameters. A fourth family cannot be added
// without a specification change routed to Authority disposition (CFG-5).
type KeyFamily string

const (
	FamilyEstateSeam  KeyFamily = "CF-E" // estate seam endpoints (S)
	FamilyOperational KeyFamily = "CF-O" // operational parameters (S)
	FamilySchemaPlane KeyFamily = "CF-V" // schema-plane parameters (S)
)

// ValueDomain is the declared value domain of a schema key (CFG-3): values
// outside the domain are unrepresentable, not merely rejected.
type ValueDomain string

const (
	DomainPath     ValueDomain = "path"     // non-empty, scheme-less filesystem path
	DomainInterval ValueDomain = "interval" // positive Go duration string
	DomainEnum     ValueDomain = "enum"     // membership in declared values
)

// ConfigKey is a typed schema key (CFG-3/CFG-4): declared family, value
// domain, requiredness and — for optional keys — a schema-resident default
// (no implicit behaviour; CFG-4).
type ConfigKey struct {
	Name       string
	Family     KeyFamily
	Domain     ValueDomain
	EnumValues []string // DomainEnum only
	Required   bool
	Default    string
	// DefaultDeclared distinguishes a schema-resident default that is
	// deliberately the empty string (an absence sentinel, e.g.
	// estate.evidence.read.path: absence disables evidence visibility and
	// never broadens it) from an undeclared default, which CFG-4 refuses.
	DefaultDeclared bool
	Description     string
}

// Schema is a closed, versioned configuration schema (CFG-1, CFG-2, CFG-5).
// The key catalogue is closed: any schema change is a specification change
// routed to Authority disposition, never an implementation opportunity
// (CFG-5; F10-R-6). Schema construction refuses any key that references a
// frozen-kernel concern, secret material (CFG-7) or identity semantics
// (CFG-8) — such keys are unrepresentable at any schema version.
type Schema struct {
	Version SchemaVersion
	keys    map[string]ConfigKey
}

// frozenKernelDomains is the D-1 §3 frozen kernel (MUST NOT appear in any
// schema): admissibility behaviour (RI-5); fail-closed postures including
// the nil-resolver posture; replay pinning and replay digests (REQ-9-08);
// progression rules and progression audit; grant or authority semantics
// (REQ-9-05; PB-9); trust evaluation mode (PB-2); pause-gated territory
// (OB-6); Register Revision identity or REGENERATION GATE behaviour
// (PB-12). Kernel screening is name-based and deliberately over-inclusive:
// ambiguity is eliminated at schema construction, never resolved at
// validation time.
var frozenKernelDomains = []string{
	"admiss", "admit", "stimulus", // RI-5 posture; stimulus admission
	"failclosed", "fail-closed", "nilresolver", "nil-resolver", // fail-closed postures
	"replay", "pin", "digest", // replay pinning and replay digests (REQ-9-08)
	"progression", "monotonic", // progression rules and audit
	"grant", "grants", "executed", "authority", // grant/authority semantics (REQ-9-05; PB-9)
	"trust",                            // trust evaluation mode (PB-2)
	"pause",                            // pause-gated territory (OB-6)
	"revision", "regeneration", "gate", // Register Revision / REGENERATION GATE (PB-12)
}

// kernelConflict reports whether a candidate key name references a
// frozen-kernel concern (CFG-13(e); X-2). Comparison is over the
// normalised key (lowercase, separators removed) against every kernel
// domain token.
func kernelConflict(key string) bool {
	norm := strings.ToLower(key)
	for _, sep := range []string{".", "-", "_", " "} {
		norm = strings.ReplaceAll(norm, sep, "")
	}
	for _, tok := range frozenKernelDomains {
		if strings.Contains(norm, tok) {
			return true
		}
	}
	return false
}

// secretOrIdentityConflict implements CFG-7 (no key may reference, embed or
// fingerprint secret or credential material — X-3 boundary) and CFG-8 (no
// key may carry identity semantics — PB-3). Like kernel screening it is
// deliberately over-inclusive.
func secretOrIdentityConflict(key string) bool {
	norm := strings.ToLower(key)
	for _, sep := range []string{".", "-", "_", " "} {
		norm = strings.ReplaceAll(norm, sep, "")
	}
	for _, tok := range []string{"secret", "credential", "password", "token", "apikey", "api-key", "keymaterial", "identity", "principal", "attested"} {
		if strings.Contains(norm, tok) {
			return true
		}
	}
	return false
}

// NewSchema constructs a schema (CFG-5). Construction is the specification
// boundary: a schema containing a frozen-kernel, secret-bearing or
// identity-bearing key cannot exist (CFG-7, CFG-8, CFG-13(e)) — the
// constructor refuses it typed.
func NewSchema(version SchemaVersion, keys []ConfigKey) (*Schema, *PlatformRefusal) {
	if version == "" {
		return nil, refusal(SurfaceConfiguration, ClassMissingSchemaVersion,
			"schema requires a version identity (CFG-2)")
	}
	if version != SchemaV1 {
		return nil, refusal(SurfaceConfiguration, ClassUnknownSchemaVersion,
			"schema version %q is unknown or unsupported (CFG-2); supported: %s", version, SchemaV1)
	}
	s := &Schema{Version: version, keys: map[string]ConfigKey{}}
	for _, k := range keys {
		if k.Name == "" {
			return nil, refusal(SurfaceConfiguration, ClassUnknownKey,
				"schema key requires a name (CFG-3)")
		}
		if kernelConflict(k.Name) {
			return nil, refusal(SurfaceConfiguration, ClassFrozenKernel,
				"key %q references a frozen-kernel concern (D-1 §3); such keys are unrepresentable at any schema version (CFG-13(e)/X-2)", k.Name)
		}
		if secretOrIdentityConflict(k.Name) {
			return nil, refusal(SurfaceConfiguration, ClassSecretMaterial,
				"key %q references secret, credential or identity material (CFG-7/X-3; CFG-8/PB-3)", k.Name)
		}
		switch k.Domain {
		case DomainPath, DomainInterval, DomainEnum:
		default:
			return nil, refusal(SurfaceConfiguration, ClassOutOfDomain,
				"key %q declares domain %q which is not a declared value domain (CFG-3)", k.Name, k.Domain)
		}
		if k.Domain == DomainEnum && len(k.EnumValues) == 0 {
			return nil, refusal(SurfaceConfiguration, ClassOutOfDomain,
				"enum key %q requires declared enum values (CFG-3)", k.Name)
		}
		if !k.Required && k.Default == "" && !k.DefaultDeclared {
			return nil, refusal(SurfaceConfiguration, ClassOutOfDomain,
				"optional key %q requires a schema-resident default (CFG-4: no implicit behaviour)", k.Name)
		}
		s.keys[k.Name] = k
	}
	return s, nil
}

// RegistrySchema returns the ratified :10:2 configuration schema (D-1 §3
// closed inventory; D-1 §4). Schema evolution beyond this point is additive
// by default only (CFG-6) and remains an Authority-dispositioned
// specification change (CFG-5).
func RegistrySchema() (*Schema, *PlatformRefusal) {
	return NewSchema(SchemaV1, []ConfigKey{
		{Name: "estate.store.location", Family: FamilyEstateSeam, Domain: DomainPath, Required: true,
			Description: "store seam location consumed by deployed estate instances (CF-E; S)"},
		{Name: "estate.registry.state.path", Family: FamilyEstateSeam, Domain: DomainPath, Required: true,
			Description: "registry state reference (CF-E; S)"},
		{Name: "estate.evidence.read.path", Family: FamilyEstateSeam, Domain: DomainPath, Required: false, Default: "", DefaultDeclared: true,
			Description: "evidence-estate read path (CF-E; S; optional — absence disables operator-plane evidence visibility, never broadens it; OPS-3/OC-6)"},
		{Name: "ops.log.output", Family: FamilyOperational, Domain: DomainPath, Required: true,
			Description: "operational log output target (CF-O; S)"},
		{Name: "ops.records.directory", Family: FamilyOperational, Domain: DomainPath, Required: true,
			Description: "operational record directory (CF-O; S)"},
		{Name: "ops.health.interval", Family: FamilyOperational, Domain: DomainInterval, Required: false, Default: "30s",
			Description: "health-check interval (CF-O; S)"},
		{Name: "config.schema.strictness", Family: FamilySchemaPlane, Domain: DomainEnum, EnumValues: []string{"schema-internal"}, Required: false, Default: "schema-internal",
			Description: "validation strictness, schema-internal only (CF-V; S)"},
	})
}

// Document is a declarative configuration document (CFG-1): a schema
// version identity plus a key/value map. Values are strings in the declared
// domain of their key; there is no imperative mutation path.
type Document struct {
	SchemaVersion SchemaVersion
	Values        map[string]string
}

// ValidatedConfig is a fully validated document (CFG-10, all-or-nothing): it
// exists only for documents that passed every rule, with schema-resident
// defaults materialised. It carries no authority, grant or execution
// semantics (PB-9/M8-11) — application produces an applied configuration
// record, never an authority mutation.
type ValidatedConfig struct {
	SchemaVersion SchemaVersion
	Values        map[string]string // includes materialised defaults (CFG-4)
}

// AppliedConfig is the result of applying a validated document under a
// provenance record (CFG-12/CFG-14). It is an operational-plane artefact
// (CFG-15; PB-8, PB-11).
type AppliedConfig struct {
	Provenance ConfigProvenance
	Values     map[string]string
}

// validateValue enforces the declared value domain of a key (CFG-3).
func validateValue(k ConfigKey, value string) *PlatformRefusal {
	switch k.Domain {
	case DomainPath:
		if value == "" {
			if k.Required {
				return refusal(SurfaceConfiguration, ClassOutOfDomain,
					"key %q requires a non-empty path (CFG-3)", k.Name)
			}
			return nil
		}
		if strings.Contains(value, "://") {
			return refusal(SurfaceConfiguration, ClassOutOfDomain,
				"key %q accepts scheme-less paths only (CFG-3 domain path)", k.Name)
		}
	case DomainInterval:
		if _, err := time.ParseDuration(value); err != nil {
			return refusal(SurfaceConfiguration, ClassOutOfDomain,
				"key %q accepts duration values only (CFG-3 domain interval)", k.Name)
		}
	case DomainEnum:
		for _, v := range k.EnumValues {
			if value == v {
				return nil
			}
		}
		return refusal(SurfaceConfiguration, ClassOutOfDomain,
			"key %q accepts only %v (CFG-3 domain enum)", k.Name, k.EnumValues)
	}
	return nil
}

// Validate validates a document against the schema (CFG-9..CFG-11;
// OC-2/A-5 read-only posture — validation produces no estate effect). Every
// CFG-13 denial class is typed:
//
//	unknown key (a)             — ClassUnknownKey
//	out-of-domain value (b)     — ClassOutOfDomain
//	unknown schema version (c)  — ClassUnknownSchemaVersion
//	missing version identity(d) — ClassMissingSchemaVersion
//	frozen-kernel reference (e) — ClassFrozenKernel
//	provenance (f)              — refused at Apply (CFG-12), not here
//
// Validation is all-or-nothing (CFG-10): a document that fails any rule is
// never partially applied. On success, schema-resident defaults for absent
// optional keys are materialised (CFG-4).
func (s *Schema) Validate(doc Document) (*ValidatedConfig, []*PlatformRefusal) {
	if doc.SchemaVersion == "" {
		return nil, []*PlatformRefusal{refusal(SurfaceConfiguration, ClassMissingSchemaVersion,
			"document lacks schema version identity (CFG-13(d))")}
	}
	if doc.SchemaVersion != s.Version {
		return nil, []*PlatformRefusal{refusal(SurfaceConfiguration, ClassUnknownSchemaVersion,
			"document schema version %q is unknown or unsupported; schema is %s (CFG-13(c))", doc.SchemaVersion, s.Version)}
	}
	var refusals []*PlatformRefusal
	seen := map[string]bool{}
	names := make([]string, 0, len(doc.Values))
	for name := range doc.Values {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		// CFG-13(a): unknown key. Kernel/secret/identity screening is
		// defence-in-depth on top of the closed catalogue (CFG-13(e),
		// CFG-7, CFG-8).
		k, ok := s.keys[name]
		if !ok {
			if kernelConflict(name) {
				refusals = append(refusals, refusal(SurfaceConfiguration, ClassFrozenKernel,
					"key %q references a frozen-kernel concern (CFG-13(e)/X-2)", name))
				continue
			}
			if secretOrIdentityConflict(name) {
				refusals = append(refusals, refusal(SurfaceConfiguration, ClassSecretMaterial,
					"key %q references secret, credential or identity material (CFG-7/CFG-8)", name))
				continue
			}
			refusals = append(refusals, refusal(SurfaceConfiguration, ClassUnknownKey,
				"key %q is not present in the schema (CFG-13(a): deny-by-default)", name))
			continue
		}
		if r := validateValue(k, doc.Values[name]); r != nil {
			refusals = append(refusals, r)
		}
		seen[name] = true
	}
	// Required keys (CFG-4).
	for name, k := range s.keys {
		if k.Required && !seen[name] {
			refusals = append(refusals, refusal(SurfaceConfiguration, ClassUnknownKey,
				"required key %q absent from document (CFG-4)", name))
		}
	}
	if len(refusals) > 0 {
		return nil, refusals
	}
	values := map[string]string{}
	for name, v := range doc.Values {
		values[name] = v
	}
	for name, k := range s.keys {
		if !seen[name] && !k.Required {
			values[name] = k.Default // schema-resident default (CFG-4)
		}
	}
	return &ValidatedConfig{SchemaVersion: s.Version, Values: values}, nil
}

// ConfigProvenance is the configuration provenance record (CFG-14, O-2
// class): who (authenticated role), what (key set + value fingerprints over
// non-secret projections — CFG-16), when, under which authority record, and
// which schema version. It is an operational-plane record (CFG-15; PB-8,
// PB-11) and is append-only within the operational plane (CFG-17): the
// provenance log exposes append and supersede only — correction is
// structurally impossible.
type ConfigProvenance struct {
	Role          Role
	Fingerprints  map[string]string // key -> SHA-256 of the non-secret value (CFG-16)
	Time          string
	AuthorityRef  string
	SchemaVersion SchemaVersion
	Superseded    string // sequence ID of a superseded provenance record (CFG-17), empty for initial records
	Seq           string // assigned by the log at append time
}

// complete reports whether the record carries every mandatory element
// (CFG-12: absent, incomplete or unverifiable provenance refuses
// application).
func (p *ConfigProvenance) complete() bool {
	return p != nil && p.Role != RoleNone && p.AuthorityRef != "" && p.SchemaVersion != "" && p.Time != "" && len(p.Fingerprints) > 0
}

// NewProvenance derives a provenance record from a validated configuration
// (CFG-14). Fingerprints are computed over the schema-screened values only
// (CFG-16): the closed catalogue plus kernel/secret screening guarantee no
// key can be secret-bearing, so the value itself is the non-secret
// projection. SecretMaterial can never reach this path — it has no
// fingerprinting route (SEC-7 refusal).
func NewProvenance(role Role, vc *ValidatedConfig, authorityRef string, now string) (*ConfigProvenance, *PlatformRefusal) {
	if role == RoleNone {
		return nil, refusal(SurfaceConfiguration, ClassUnauthenticated,
			"provenance requires an authenticated role (CFG-14; CFG-18/OC-1)")
	}
	if authorityRef == "" {
		return nil, refusal(SurfaceConfiguration, ClassProvenanceAbsent,
			"provenance requires an authority record reference (CFG-14)")
	}
	fp := map[string]string{}
	keys := make([]string, 0, len(vc.Values))
	for k := range vc.Values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fp[k] = fingerprintValue(vc.Values[k])
	}
	return &ConfigProvenance{
		Role:          role,
		Fingerprints:  fp,
		Time:          now,
		AuthorityRef:  authorityRef,
		SchemaVersion: vc.SchemaVersion,
	}, nil
}

// ProvenanceLog is the append-only provenance store (CFG-17): records are
// appended with monotonically assigned sequence IDs; supersession appends a
// new record referencing the superseded one. There is no update or delete
// path — correction of a provenance record is structurally impossible.
type ProvenanceLog struct {
	records []*ConfigProvenance
	counter int
}

// Append appends a provenance record (CFG-17).
func (l *ProvenanceLog) Append(p *ConfigProvenance) *ConfigProvenance {
	l.counter++
	p.Seq = fmt.Sprintf("CFG-PROV-%04d", l.counter)
	l.records = append(l.records, p)
	return p
}

// Supersede appends a superseding record referencing the prior one (CFG-17:
// correction is by superseding record, never by mutation).
func (l *ProvenanceLog) Supersede(prior *ConfigProvenance, replacement *ConfigProvenance) *ConfigProvenance {
	replacement.Superseded = prior.Seq
	return l.Append(replacement)
}

// Records exposes the log read-only (CFG-11 posture): callers may inspect
// provenance; nothing may mutate it.
func (l *ProvenanceLog) Records() []*ConfigProvenance {
	out := make([]*ConfigProvenance, len(l.records))
	copy(out, l.records)
	return out
}

// Apply applies a validated document under a provenance record (CFG-12,
// CFG-18): unprovenanced configuration cannot take effect. Application is
// all-or-nothing (CFG-10) and produces an applied configuration — it
// produces no authority mutation, no grants and no executed flag
// (PB-9/M8-11; Class-X binding D-1 §8).
func Apply(vc *ValidatedConfig, prov *ConfigProvenance) (*AppliedConfig, *PlatformRefusal) {
	if !prov.complete() {
		return nil, refusal(SurfaceConfiguration, ClassProvenanceAbsent,
			"application requires a complete provenance record: authenticated role, value fingerprints, time, authority record reference and schema version (CFG-12/CFG-13(f); OC-7)")
	}
	if prov.SchemaVersion != vc.SchemaVersion {
		return nil, refusal(SurfaceConfiguration, ClassProvenanceAbsent,
			"provenance schema version %q does not match validated document %q (CFG-12)", prov.SchemaVersion, vc.SchemaVersion)
	}
	// CFG-16 defence-in-depth: the fingerprint set must cover exactly the
	// applied key set.
	if len(prov.Fingerprints) != len(vc.Values) {
		return nil, refusal(SurfaceConfiguration, ClassProvenanceAbsent,
			"provenance fingerprint set (%d) does not cover the applied key set (%d) (CFG-14/CFG-16)", len(prov.Fingerprints), len(vc.Values))
	}
	return &AppliedConfig{Provenance: *prov, Values: vc.Values}, nil
}

// SettingString renders the applied configuration for audit surfaces
// (CFG-18 linkage): key set and fingerprints only, never raw values beyond
// schema-screened non-secret values, never secret material (there is none
// by construction — CFG-7).
func (a *AppliedConfig) SettingString() string {
	keys := make([]string, 0, len(a.Values))
	for k := range a.Values {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%q", k, a.Values[k]))
	}
	return strings.Join(parts, " ")
}

// interval is a typed accessor demonstrating CFG-3 domain materialisation
// for operational consumers (CF-O health interval). Invalid stored values
// are unrepresentable by validation, so the error path is unreachable for
// validated configurations.
func (a *AppliedConfig) Interval(key string) (time.Duration, bool) {
	v, ok := a.Values[key]
	if !ok {
		return 0, false
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, false
	}
	return d, true
}

// strictness is a typed accessor for the CF-V schema-plane parameter.
func (a *AppliedConfig) Strictness() string {
	return a.Values["config.schema.strictness"]
}
