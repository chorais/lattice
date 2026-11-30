package lifecycle

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"

	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Class admission realisation (AUTHORITY-ECOS-F-9-5-COMMISSION-01 D-1..D-8):
// the ECOS-LIFECYCLE admission posture evaluated in binding order — first
// failure fails typed and loud; nothing is admitted and nothing persists on
// any failure path (INV-9-L14; denials persist nothing).
//
// The checks attach to the canonical named pipeline stages
// (Construct → Ingest → Validate → Arbitrate → Coerce, ADR-0154 D-2)
// without altering any stage: the identity check runs at the Construct
// posture, the carriage and content obligations at the Validate posture, and
// the output-integrity obligation at the Coerce posture. The certified
// pipeline itself (the provider admission gate — contract conformance,
// arbitration, the Layer-A authority-trust gate) is consumed unchanged
// underneath; every class check is a narrowing addition on the candidate.
//
// Admission never resolves references: existence of the subject record is a
// machinery-gate (use-time) obligation (A-1 posture — the family value-rule
// note "dangling/stale subjects fail closed typed at admission and use" is
// realised as: malformed references fail closed at admission; dangling
// existence fails closed at machinery use, e.g. RIC-9-3 input assembly and
// the engine's grade-1 A-1 gate), never an admission check.

const ff8 = "FF-8" // malformed construct (ADR-0157 D-8)
const ff3 = "FF-3" // authority origin unestablishable / claims contradict
const ff9 = "FF-9" // typed failure, fail closed (unanswerable required carriage)

// validatePosture realises the Validate-posture obligations in binding
// order: the PR-1/PR-2/PR-5 carriage floor (the :8:4 carriage model consumed
// unchanged), PR-3 lineage, the A-5 inputs binding (where machinery issues a
// re-evaluation request), the INV-9-L2 closed machinery-kind space, the
// INV-9-L3 closed lifecycle-state space with kind consistency, the INV-9-L6
// typed-reference linkage, the INV-9-L8 must-not-travel scan, the INV-9-L9
// absence guarantees and the PR-6 presence floor. The first failure fails
// typed and loud; the same condition is classified exactly once at the
// earliest applicable obligation.
func validatePosture(a gen.Lifecycle) error {
	// PR-1 — authority origin (F-3 posture FF-3): the Authority declaration
	// is non-empty and the provenance block carries a producing-event
	// identifier (R-C4). The declaration answers the producing lifecycle
	// execution's authority — the record never asserts knowledge or
	// exercises authority itself (INV-9-L9 posture).
	if a.Authority == "" {
		return store.ET1("admit", ff3, "Authority",
			"PR-1 authority origin unanswerable — the Authority declaration is empty (FF-3)")
	}
	if !nonEmptyProvenanceElement(a.Provenance, "producing-event") {
		return store.ET1("admit", ff3, "Authority",
			"PR-1 authority origin unanswerable — provenance block carries no producing-event identifier (R-C4)")
	}
	// PR-2 — authority domain.
	if !nonEmptyProvenanceElement(a.Provenance, "domain") {
		return store.ET1("admit", ff9, "Provenance",
			"PR-2 authority domain unanswerable — provenance block carries no domain designation")
	}
	// PR-5 — delegation posture (direct authority under the Programme
	// Authority charter lineage; RC-5 posture).
	if !nonEmptyProvenanceElement(a.Provenance, "authority-posture") {
		return store.ET1("admit", ff9, "Provenance",
			"PR-5 delegation unanswerable — provenance block carries no direct-authority declaration")
	}
	// PR-3 — lineage: an identity-constituting event carries lineage to its
	// cause. The admission-realisable obligation: the provenance block
	// carries a lineage element, or the candidate carries Derived From
	// lineage references (the machinery chain linkage, SPR-9-2).
	if !nonEmptyProvenanceElement(a.Provenance, "lineage") && len(a.DerivedFrom) == 0 {
		return store.ET1("admit", ff9, "Provenance",
			"PR-3 lineage unanswerable — no lineage element present (SPR-9-2)")
	}
	// A-5 — inputs binding where machinery issues a re-evaluation request: a
	// candidate whose payload carries a re-evaluation request element must
	// bind the pinned ordered input set in provenance (LIC-9-3; the request
	// frame itself is carried by the ECOS-REEVAL estate, never inline
	// evaluation content — SCR-9-2 output (a) is a request issuance, not an
	// evaluation).
	if nonEmptyProvenanceElement(a.LifecyclePayload, "reeval-request") &&
		!nonEmptyProvenanceElement(a.Provenance, "inputs-bound") {
		return store.ET1("admit", ff9, "Provenance",
			"A-5 inputs binding unanswerable — the payload issues a re-evaluation request but provenance carries no inputs-bound element (LIC-9-3)")
	}
	// INV-9-L2 — closed machinery-kind space.
	if !isRecordKind(a.RecordKind) {
		return store.ET1("admit", ff8, "Record Kind",
			"INV-9-L2: record kind "+a.RecordKind+" is outside the closed six-kind machinery space (NSR-7)")
	}
	// INV-9-L3 — closed lifecycle-state space with kind consistency.
	if !isLifecycleState(a.LifecycleState) {
		return store.ET1("admit", ff8, "Lifecycle State",
			"INV-9-L3: lifecycle state "+a.LifecycleState+" is outside the closed six-state vocabulary (NSR-7)")
	}
	if !checkKindConsistency(a.RecordKind, a.LifecycleState) {
		return store.ET1("admit", ff8, "Lifecycle State",
			"INV-9-L3: lifecycle state "+a.LifecycleState+" is inconsistent with record kind "+a.RecordKind+" (closed kind-consistency mapping)")
	}
	// INV-9-L6 — typed-reference linkage (Subject Reference, Derived From).
	if err := checkReferences(a); err != nil {
		return err
	}
	// INV-9-L8 — must-not-travel: no trust verdict, grant, interpretation,
	// acceptance decision or governance determination in any carriage
	// surface.
	if err := checkMustNotTravel(a); err != nil {
		return err
	}
	// INV-9-L9 — absence guarantees: no machinery of the class's own (no
	// scheduling/stimulus/projection engine machinery, no Engram machinery,
	// no distributed-execution machinery, no trust cache, no Layer-A claim
	// surface).
	if err := checkAbsenceGuarantees(a); err != nil {
		return err
	}
	// PR-6 — presence floor: the scope, payload, routing record, issuance
	// sequence and pinned provenance timestamp are present.
	if len(a.RequestedScope) == 0 {
		return store.ET1("admit", ff9, "Requested Scope",
			"PR-6 presence unanswerable — the requested scope is a required non-empty mapping (RVW-9-4)")
	}
	if len(a.LifecyclePayload) == 0 {
		return store.ET1("admit", ff9, "Lifecycle Payload",
			"PR-6 presence unanswerable — the lifecycle payload is a required non-empty mapping")
	}
	if len(a.GovernanceRoutingRecord) == 0 {
		return store.ET1("admit", ff9, "Governance Routing Record",
			"INV-9-L4 violated — governance routing record absent: no machinery record is emitted without routing data (REQ-9-04)")
	}
	if a.IssuanceSequence == "" {
		return store.ET1("admit", ff9, "Issuance Sequence",
			"PR-6 presence unanswerable — the issuance sequence is required (SIF-9-4; SCR-9-5)")
	}
	if a.RecordedAt == "" {
		return store.ET1("admit", ff9, "Recorded At",
			"PR-6 presence unanswerable — the pinned provenance timestamp is required (TC-9-2)")
	}
	return nil
}

// subjectTargetSet is the closed Subject Reference typed target set (the
// family contract typed_targets for Subject Reference): the certified
// input-class surfaces plus the two F-ECOS-R machinery surfaces (UCC-9-1;
// LIC-9-1 — lifecycle records enter re-evaluation exclusively as RI-4
// inputs through these surfaces).
var subjectTargetSet = []string{
	reevalClassUnderstanding,
	reevalClassAssertion,
	reevalClassGovernanceRecords,
	reevalClassEvolutionCandidate,
	reevalClassReeval,
	ClassLifecycle,
}

// The certified register class identifiers consumed by the Subject Reference
// typed target set (the class identifiers as registered in the Canonical
// Contract Register, Revision 14).
const (
	reevalClassUnderstanding      = "ECOS-UNDERSTANDING"
	reevalClassAssertion          = "FA-ASSERTION"
	reevalClassGovernanceRecords  = "FB-GOVERNANCE-RECORDS"
	reevalClassEvolutionCandidate = "FF-EVOLUTION-CANDIDATE"
	reevalClassReeval             = "ECOS-REEVAL"
)

// isSubjectTarget reports whether the class is a member of the closed
// Subject Reference typed target set (INV-9-L6).
func isSubjectTarget(class string) bool {
	for _, c := range subjectTargetSet {
		if class == c {
			return true
		}
	}
	return false
}

// checkReferences realises INV-9-L6 (typed-reference linkage): the Subject
// Reference parses into a {class, identifier} reference over the closed
// typed target set; every Derived From reference is an ECOS-LIFECYCLE
// lineage reference that is well-formed, non-self-referential, neither a
// discovery expression nor a locator carrier. Violation is a malformed
// construct, typed FF-8.
func checkReferences(a gen.Lifecycle) error {
	subject, err := parseSubjectReference(a.SubjectReference)
	if err != nil {
		return err
	}
	if !isSubjectTarget(subject.Class) {
		return store.ET1("admit", ff8, "Subject Reference",
			"INV-9-L6: subject reference target class "+subject.Class+" is outside the closed typed target set")
	}
	if isDiscoveryExpression(subject.Identifier) {
		return store.ET1("admit", ff8, "Subject Reference",
			"INV-9-L6: subject reference identifier is a discovery expression form, not an L1 identity: "+subject.Identifier)
	}
	for _, r := range a.DerivedFrom {
		if r.TargetClass == "" || r.Identifier == "" {
			return store.ET1("admit", ff8, "Derived From",
				"INV-9-L6: lineage reference is not a typed reference over an L1 identity")
		}
		if r.TargetClass != ClassLifecycle {
			return store.ET1("admit", ff8, "Derived From",
				"INV-9-L6: lineage reference target class "+r.TargetClass+" is outside the ECOS-LIFECYCLE lineage target set (SPR-9-5)")
		}
		if r.Identifier == a.Id {
			return store.ET1("admit", ff8, "Derived From",
				"INV-9-L6: lineage reference is self-referential (SPR-9-5)")
		}
		if isDiscoveryExpression(r.Identifier) {
			return store.ET1("admit", ff8, "Derived From",
				"INV-9-L6: lineage reference identifier is a discovery expression form: "+r.Identifier)
		}
		if r.Locator != nil {
			return store.ET1("admit", ff8, "Derived From",
				"INV-9-L6: lineage reference carries a persisted locator; deterministic references never carry locators")
		}
	}
	return nil
}

// trustMarkers is the realised must-not-travel scan vocabulary (INV-9-L8):
// keys that carry trust verdicts, authority grants, trust interpretations or
// acceptance decisions masquerading as provenance. The set is consumed
// verbatim from the accepted ECOS-REEVAL estate's INV-9-13 realisation (the
// :8:6 must-not-travel vocabulary; no new trust vocabulary is invented).
// The scan is key-vocabulary based and deterministic; it never evaluates
// trust and never inspects values.
var trustMarkers = []string{
	"trust verdict", "trust verdicts", "trust grant", "trust grants",
	"authority grant", "authority grants", "acceptance decision",
	"acceptance decisions", "trust interpretation", "trust interpretations",
	"trust evaluation", "trust outcome", "trust state", "trust posture",
}

// machineryMarkers is the realised absence-guarantee scan vocabulary
// (INV-9-L9): keys that carry machinery the record class must never own.
// Documented adaptation (CR-9 delta register, ECOS-F:9:5): the accepted
// ECOS-REEVAL set is adapted for the machinery class — the tokens
// `scheduler`, `scheduling engine`, `stimulus engine` and `projection
// engine` appear in the class's own normative payload and scope surfaces
// (the machinery's declared condition, binding and handling vocabulary) and
// would false-positive; the lifecycle set targets machinery ownership forms
// instead. The scan is key-based and deterministic; values are never
// scanned.
var machineryMarkers = []string{
	"engram",
	"distributed execution", "distributed-execution",
	"federation", "federation runtime",
	"mesh propagation", "mesh-propagation",
	"trust cache", "trust caching", "trust storage", "trust persistence",
	"layer-a",
}

// checkMustNotTravel realises INV-9-L8 (F-5 posture): scans every carriage
// surface for trust-content markers.
func checkMustNotTravel(a gen.Lifecycle) error {
	for _, s := range carriageSurfaces(a) {
		if hit := scanKeys(s.content, trustMarkers); hit != "" {
			return store.ET1("admit", ff9, s.field,
				"INV-9-L8: trust content detected in carriage — element "+hit+" carries must-not-travel vocabulary")
		}
	}
	return nil
}

// checkAbsenceGuarantees realises INV-9-L9 (F-6 posture): scans every
// carriage surface for prohibited machinery markers.
func checkAbsenceGuarantees(a gen.Lifecycle) error {
	for _, s := range carriageSurfaces(a) {
		if hit := scanKeys(s.content, machineryMarkers); hit != "" {
			return store.ET1("admit", ff8, s.field,
				"INV-9-L9: prohibited machinery detected — element "+hit+" carries absence-guarantee vocabulary")
		}
	}
	return nil
}

type carriageSurface struct {
	field   string
	content map[string]any
}

// carriageSurfaces enumerates the candidate's structured carriage surfaces
// for the must-not-travel and absence-guarantee scans. Text fields (the
// Authority declaration, identity fields, record kind, lifecycle state,
// subject reference carriage, issuance sequence, recorded-at instant) are
// contract-typed and carry no structured carriage; the scan covers the five
// structured surfaces.
func carriageSurfaces(a gen.Lifecycle) []carriageSurface {
	return []carriageSurface{
		{"Provenance", a.Provenance},
		{"Requested Scope", a.RequestedScope},
		{"Lifecycle Payload", a.LifecyclePayload},
		{"Governance Routing Record", a.GovernanceRoutingRecord},
		{"Metadata", a.Metadata},
	}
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

// scanAllCarriage scans every carriage surface of the record for a
// prohibited marker (used by the evidence builders, which must witness the
// whole carriage). Returns the first "surface.key" hit, or "" when clean.
func scanAllCarriage(a gen.Lifecycle, markers []string) string {
	for _, s := range carriageSurfaces(a) {
		if hit := scanKeys(s.content, markers); hit != "" {
			return s.field + "." + hit
		}
	}
	return ""
}

// canonicalDigestInput is the digest-input surface of a Lifecycle Machinery
// Record: the full semantic content of the record excluding the Metadata
// block (operational, non-semantic — ADR-0140 D-2 posture; the
// understanding- and reeval-estate precedent). Field order is fixed; YAML
// map keys render sorted, so the rendering is deterministic.
//
// Digest posture (documented CR-9 delta register, ECOS-F:9:5): the
// ECOS-LIFECYCLE contract carries no digest field. The canonical digest is
// computed for machinery-identity derivation (record identity and
// producing-event issuance) and consumed by chain reconstruction and
// determinism comparison; it is never persisted as a verified-digest claim.
// Inherited narrowed evidence posture (AUTHORITY-VL-10-DISPOSITION-01 via
// UCC-9-6): digest presence is demonstrated; digest verification is never
// claimed beyond the accepted F:8 posture.
type canonicalDigestInput struct {
	Id                      string                `yaml:"Id"`
	Namespace               string                `yaml:"Namespace"`
	Name                    string                `yaml:"Name"`
	Version                 string                `yaml:"Version"`
	RecordKind              string                `yaml:"Record Kind"`
	LifecycleState          string                `yaml:"Lifecycle State"`
	SubjectReference        string                `yaml:"Subject Reference"`
	RequestedScope          map[string]any        `yaml:"Requested Scope"`
	LifecyclePayload        map[string]any        `yaml:"Lifecycle Payload"`
	IssuanceSequence        string                `yaml:"Issuance Sequence"`
	RecordedAt              string                `yaml:"Recorded At"`
	GovernanceRoutingRecord map[string]any        `yaml:"Governance Routing Record"`
	Authority               string                `yaml:"Authority"`
	Provenance              map[string]any        `yaml:"Provenance"`
	DerivedFrom             []gen.RecordReference `yaml:"Derived From"`
}

// ComputeDigest computes the canonical machinery digest of a record: the
// SHA-256 digest of the canonical rendering of the digest-input surface
// (hex-encoded). This is the realised mechanism choice under the PR-6
// change-detectability requirement (ADR-0157 D-4 posture), consumed for
// machinery identity derivation and determinism comparison (INV-9-L5).
func ComputeDigest(a gen.Lifecycle) (string, error) {
	data, err := yaml.Marshal(canonicalDigestInput{
		Id:                      a.Id,
		Namespace:               a.Namespace,
		Name:                    a.Name,
		Version:                 a.Version,
		RecordKind:              a.RecordKind,
		LifecycleState:          a.LifecycleState,
		SubjectReference:        a.SubjectReference,
		RequestedScope:          a.RequestedScope,
		LifecyclePayload:        a.LifecyclePayload,
		IssuanceSequence:        a.IssuanceSequence,
		RecordedAt:              a.RecordedAt,
		GovernanceRoutingRecord: a.GovernanceRoutingRecord,
		Authority:               a.Authority,
		Provenance:              a.Provenance,
		DerivedFrom:             a.DerivedFrom,
	})
	if err != nil {
		return "", store.ET1("digest", ff9, "Lifecycle Payload",
			"canonical machinery digest rendering failed: "+err.Error())
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// roundTrip realises the Coerce-posture output-integrity obligation: the
// coerced durable record, re-read through the certified persistence path,
// is byte-identical to the committed document (ECOS-CON-ADM-01 §3 row 4;
// the V-8 posture). Nothing divergent persists.
func roundTrip(committed, reread []byte) error {
	if !bytes.Equal(committed, reread) {
		return store.ET1("admit", ff8, "",
			"output-integrity failure — re-read record is not byte-identical to the committed document (ECOS-CON-ADM-01 §3 row 4)")
	}
	return nil
}

// nonEmptyProvenanceElement reports whether a structured carriage block
// answers the named element with a non-empty value (scalar, mapping or
// sequence).
func nonEmptyProvenanceElement(block map[string]any, key string) bool {
	v, ok := block[key]
	if !ok {
		return false
	}
	switch t := v.(type) {
	case string:
		return t != ""
	case map[string]any:
		return len(t) > 0
	case []any:
		return len(t) > 0
	default:
		return v != nil
	}
}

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
