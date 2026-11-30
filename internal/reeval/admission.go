package reeval

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/hex"

	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Class admission realisation (AUTHORITY-ECOS-F-9-4-COMMISSION-01 D-1/D-3):
// the re-evaluation admission posture evaluated in binding order — first
// failure fails typed and loud; nothing is admitted and nothing persists on
// any failure path (INV-9-17; denials persist nothing).
//
// The checks attach to the canonical named pipeline stages
// (Construct → Ingest → Validate → Arbitrate → Coerce, ADR-0154 D-2)
// without altering any stage: the identity check runs at the Construct
// posture, the carriage and content obligations at the Validate posture,
// and the output-integrity obligations at the Coerce posture. The certified
// pipeline itself (the provider admission gate — contract conformance,
// arbitration, the Layer-A authority-trust gate) is consumed unchanged
// underneath; every class check is a narrowing addition on the candidate.
//
// Admission never resolves references: existence of referenced records is
// an engine-gate (use-time) obligation (A-1, enforced by the engine's
// grade-1 admissibility), never an admission check — the documented
// interpretation of the family value-rule note "fail closed typed at
// admission and use" (CR-9 delta register).

const ff8 = "FF-8" // malformed construct (ADR-0157 D-8)
const ff3 = "FF-3" // authority origin unestablishable / claims contradict
const ff9 = "FF-9" // typed failure, fail closed (unanswerable required carriage)

// validatePosture realises the Validate-posture obligations in binding
// order: PR-1..PR-6 carriage floor (the :8:4 carriage model consumed
// unchanged), A-5 inputs binding, INV-9-15 typed-reference well-formedness,
// the INV-9-12 closed outcome space, REQ-9-08 replay carriage, INV-9-13
// must-not-travel, INV-9-14 absence guarantees. The first failure fails
// typed and loud; the same condition is classified exactly once at the
// earliest applicable obligation.
func validatePosture(a gen.Reeval) error {
	// PR-1 — authority origin (F-3 posture FF-3): the Authority declaration
	// is non-empty and the provenance block carries a producing-event
	// identifier (R-C4).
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
	// predecessor. The admission-realisable obligation: the provenance block
	// carries a lineage element, or the candidate carries Supersedes/
	// DerivedFrom lineage references (INV-9-7). Predecessor matching is a
	// use-time behavioural obligation, not an admission check.
	if !nonEmptyProvenanceElement(a.Provenance, "lineage") &&
		len(a.Supersedes) == 0 && len(a.DerivedFrom) == 0 {
		return store.ET1("admit", ff9, "Provenance",
			"PR-3 lineage unanswerable — no lineage element present (INV-9-7)")
	}
	// A-5 — inputs binding: the provenance block carries the inputs-bound
	// element identifying exactly which inputs were consumed, and the
	// candidate pins at least one input (a re-evaluation with zero pinned
	// inputs is inadmissible — FF-9 on violation).
	if !nonEmptyProvenanceElement(a.Provenance, "inputs-bound") {
		return store.ET1("admit", ff9, "Provenance",
			"A-5 inputs binding unanswerable — provenance block carries no inputs-bound element")
	}
	if len(a.PinnedInputs) == 0 {
		return store.ET1("admit", ff9, "Pinned Inputs",
			"A-5 inputs binding unanswerable — the candidate pins zero inputs (FF-9 on violation)")
	}
	// INV-9-15 / INV-9-2 — typed-reference well-formedness over the closed
	// typed target set.
	if err := checkReferences(a); err != nil {
		return err
	}
	// INV-9-12 — closed outcome space.
	if !isOutcomeClass(a.OutcomeClass) {
		return store.ET1("admit", ff8, "Outcome Class",
			"INV-9-12: outcome class "+a.OutcomeClass+" is outside the closed outcome space {RO-1, RO-2, RO-3, RO-4, RO-5} (NSR-7)")
	}
	// REQ-9-08 — replay carriage presence (full pinning validated at replay
	// time, P-1; presence is the admission posture).
	if len(a.ReplayContext) == 0 {
		return store.ET1("admit", ff9, "Replay Context",
			"REQ-9-08: replay carriage absent — the replay context is a required non-empty mapping (INV-9-16)")
	}
	// INV-9-13 — must-not-travel: no trust verdict, grant, interpretation
	// or acceptance decision in any carriage surface.
	if err := checkMustNotTravel(a); err != nil {
		return err
	}
	// INV-9-14 — absence guarantees: no machinery of the class's own (no
	// scheduler, stimulus engine, projection engine, Engram machinery,
	// distributed-execution machinery, trust cache, Layer-A claim surface).
	if err := checkAbsenceGuarantees(a); err != nil {
		return err
	}
	// PR-6 — integrity context (presence posture): the canonical evaluation
	// digest, the evaluation basis and the governance routing record are
	// present. Verifiability against the coerced record is checked at the
	// Coerce posture (verifyDigests).
	if a.CanonicalEvaluationDigest == "" {
		return store.ET1("admit", ff9, "Canonical Evaluation Digest",
			"PR-6 integrity context unanswerable — canonical evaluation digest absent")
	}
	if len(a.EvaluationBasis) == 0 {
		return store.ET1("admit", ff9, "Evaluation Basis",
			"PR-6 integrity context unanswerable — evaluation basis absent")
	}
	if len(a.GovernanceRoutingRecord) == 0 {
		return store.ET1("admit", ff9, "Governance Routing Record",
			"INV-9-5 violated — governance routing record absent: no outcome is emitted without routing data")
	}
	return nil
}

// checkReferences realises INV-9-15 (typed-reference linkage) and INV-9-2
// (certified-estate-only consumption): the trigger origin parses into a
// {class, identifier} reference over the closed typed target set; every
// pinned input and lineage reference is a well-formed typed reference
// carrying the target L1 identity unchanged, neither a discovery expression
// nor a locator carrier. Violation is a malformed construct, typed FF-8.
func checkReferences(a gen.Reeval) error {
	trigger, err := parseTriggerOrigin(a.TriggerOrigin)
	if err != nil {
		return err
	}
	if !isInputClass(trigger.Class) {
		return store.ET1("admit", ff8, "Trigger Origin",
			"INV-9-2: trigger origin class "+trigger.Class+" is outside the closed typed target set")
	}
	if isDiscoveryExpression(trigger.Identifier) {
		return store.ET1("admit", ff8, "Trigger Origin",
			"INV-9-15: trigger origin identifier is a discovery expression form, not an L1 identity: "+trigger.Identifier)
	}
	for _, r := range a.PinnedInputs {
		if r.TargetClass == "" || r.Identifier == "" {
			return store.ET1("admit", ff8, "Pinned Inputs",
				"INV-9-15: pinned input is not a typed reference over an L1 identity — target class and identifier must both be present")
		}
		if !isInputClass(r.TargetClass) {
			return store.ET1("admit", ff8, "Pinned Inputs",
				"INV-9-2: pinned input target class "+r.TargetClass+" is outside the closed typed target set")
		}
		if isDiscoveryExpression(r.Identifier) {
			return store.ET1("admit", ff8, "Pinned Inputs",
				"INV-9-15: pinned input identifier is a discovery expression form, not an L1 identity: "+r.Identifier)
		}
		if r.Locator != nil {
			return store.ET1("admit", ff8, "Pinned Inputs",
				"INV-9-15: pinned input carries a persisted locator; deterministic references never carry locators")
		}
	}
	groups := []struct {
		field string
		refs  []gen.RecordReference
	}{
		{"Supersedes", a.Supersedes},
		{"Derived From", a.DerivedFrom},
	}
	for _, g := range groups {
		for _, r := range g.refs {
			if r.TargetClass == "" || r.Identifier == "" {
				return store.ET1("admit", ff8, g.field,
					"INV-9-15: lineage reference is not a typed reference over an L1 identity")
			}
			if r.TargetClass != ClassReeval {
				return store.ET1("admit", ff8, g.field,
					"INV-9-15: lineage reference target class "+r.TargetClass+" is outside the ECOS-REEVAL lineage target set")
			}
			if isDiscoveryExpression(r.Identifier) {
				return store.ET1("admit", ff8, g.field,
					"INV-9-15: lineage reference identifier is a discovery expression form: "+r.Identifier)
			}
			if r.Locator != nil {
				return store.ET1("admit", ff8, g.field,
					"INV-9-15: lineage reference carries a persisted locator")
			}
		}
	}
	return nil
}

// trustMarkers is the realised must-not-travel scan vocabulary (INV-9-13):
// keys that carry trust verdicts, authority grants, trust interpretations or
// acceptance decisions masquerading as provenance. The set is consumed
// verbatim from the certified understanding estate's V-4 realisation (the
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
// (INV-9-14): keys that carry machinery the record class must never own.
// Documented adaptation (CR-9 delta register): the understanding estate's
// V-5 set is narrowed to the class's own normative vocabulary — the tokens
// `governance`, `lifecycle`, `re-evaluate`, `reevaluate`, `scheduling`,
// `stimulus`, `projection` and `visibility` appear in the class's own
// governance-routing, evaluation-basis and lifecycle-scope surfaces and
// would false-positive; the re-evaluation set targets machinery ownership
// forms instead. The scan is key-based and deterministic; values are never
// scanned.
var machineryMarkers = []string{
	"engram",
	"distributed execution", "distributed-execution",
	"federation", "federation runtime",
	"mesh propagation", "mesh-propagation",
	"scheduler", "scheduling engine", "stimulus engine", "projection engine",
	"trust cache", "trust caching", "trust storage", "trust persistence",
	"layer-a",
}

// checkMustNotTravel realises INV-9-13 (F-5 posture): scans every carriage
// surface for trust-content markers.
func checkMustNotTravel(a gen.Reeval) error {
	for _, s := range carriageSurfaces(a) {
		if hit := scanKeys(s.content, trustMarkers); hit != "" {
			return store.ET1("admit", ff9, s.field,
				"INV-9-13: trust content detected in carriage — element "+hit+" carries must-not-travel vocabulary")
		}
	}
	return nil
}

// checkAbsenceGuarantees realises INV-9-14 (F-6 posture): scans every
// carriage surface for prohibited machinery markers.
func checkAbsenceGuarantees(a gen.Reeval) error {
	for _, s := range carriageSurfaces(a) {
		if hit := scanKeys(s.content, machineryMarkers); hit != "" {
			return store.ET1("admit", ff8, s.field,
				"INV-9-14: prohibited machinery detected — element "+hit+" carries absence-guarantee vocabulary")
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
// Authority declaration, identity fields, outcome class, trigger origin
// carriage) are contract-typed and carry no structured carriage; the scan
// covers the six structured surfaces.
func carriageSurfaces(a gen.Reeval) []carriageSurface {
	return []carriageSurface{
		{"Provenance", a.Provenance},
		{"Requested Scope", a.RequestedScope},
		{"Evaluation Basis", a.EvaluationBasis},
		{"Governance Routing Record", a.GovernanceRoutingRecord},
		{"Replay Context", a.ReplayContext},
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
func scanAllCarriage(a gen.Reeval, markers []string) string {
	for _, s := range carriageSurfaces(a) {
		if hit := scanKeys(s.content, markers); hit != "" {
			return s.field + "." + hit
		}
	}
	return ""
}

// canonicalDigestInput is the digest-input surface of a Re-Evaluation
// Record: the full semantic content of the record excluding the canonical
// evaluation digest itself (self-reference) and the Metadata block
// (operational, non-semantic — ADR-0140 D-2 posture; the understanding-estate
// precedent). Field order is fixed; YAML map keys render sorted, so the
// rendering is deterministic.
type canonicalDigestInput struct {
	Id                      string                `yaml:"Id"`
	Namespace               string                `yaml:"Namespace"`
	Name                    string                `yaml:"Name"`
	Version                 string                `yaml:"Version"`
	TriggerOrigin           string                `yaml:"Trigger Origin"`
	PinnedInputs            []gen.RecordReference `yaml:"Pinned Inputs"`
	RequestedScope          map[string]any        `yaml:"Requested Scope"`
	OutcomeClass            string                `yaml:"Outcome Class"`
	EvaluationBasis         map[string]any        `yaml:"Evaluation Basis"`
	GovernanceRoutingRecord map[string]any        `yaml:"Governance Routing Record"`
	ReplayContext           map[string]any        `yaml:"Replay Context"`
	Authority               string                `yaml:"Authority"`
	Provenance              map[string]any        `yaml:"Provenance"`
	Supersedes              []gen.RecordReference `yaml:"Supersedes"`
	DerivedFrom             []gen.RecordReference `yaml:"Derived From"`
}

// ComputeDigest computes the canonical evaluation digest of a record: the
// SHA-256 digest of the canonical rendering of the digest-input surface
// (hex-encoded). This is the realised mechanism choice under the PR-6
// change-detectability requirement (ADR-0157 D-4). Digest presence is
// demonstrated at ECOS-F:9:4; digest-correctness depth follows the narrowed
// posture carried forward from AUTHORITY-VL-10-DISPOSITION-01. The digest is
// provider-independent (CP4-C6) and consumed by replay comparison (INV-9-9).
func ComputeDigest(a gen.Reeval) (string, error) {
	data, err := yaml.Marshal(canonicalDigestInput{
		Id:                      a.Id,
		Namespace:               a.Namespace,
		Name:                    a.Name,
		Version:                 a.Version,
		TriggerOrigin:           a.TriggerOrigin,
		PinnedInputs:            a.PinnedInputs,
		RequestedScope:          a.RequestedScope,
		OutcomeClass:            a.OutcomeClass,
		EvaluationBasis:         a.EvaluationBasis,
		GovernanceRoutingRecord: a.GovernanceRoutingRecord,
		ReplayContext:           a.ReplayContext,
		Authority:               a.Authority,
		Provenance:              a.Provenance,
		Supersedes:              a.Supersedes,
		DerivedFrom:             a.DerivedFrom,
	})
	if err != nil {
		return "", store.ET1("digest", ff9, "Canonical Evaluation Digest",
			"canonical evaluation digest rendering failed: "+err.Error())
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// verifyDigests realises the Coerce-posture verifiability (PR-6; INV-9-9
// comparison anchor): the carried canonical evaluation digest must equal the
// recomputed digest of the coerced record's digest-input surface. The digest
// is never rewritten by verification (CR-5).
func verifyDigests(a gen.Reeval) error {
	computed, err := ComputeDigest(a)
	if err != nil {
		return err
	}
	if a.CanonicalEvaluationDigest != computed {
		return store.ET1("admit", ff9, "Canonical Evaluation Digest",
			"canonical evaluation digest unverifiable — carried digest does not match the coerced record's digest-input surface (INV-9-9)")
	}
	return nil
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
