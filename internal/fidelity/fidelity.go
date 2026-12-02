// Package fidelity implements the C-12 implementation-grade fidelity
// contract (ECOS-F:13:2 Work Package D; GAP-5/HR-5; ADR-0150 LD-3.3).
//
// C-12 was dispositioned at the architectural layer (AUTHORITY-ECOS-F-12-8-
// REVIEW-01 AD-12-8-R2) as a design obligation spanning Stimulus Delivery
// and Evidence-Derived Maturity. This package is the machine-checkable
// realisation of that obligation at the fidelity plane: a claim record that
// carries maturity semantics must be able to demonstrate, by check, that the
// evidence it cites resolves, that its provenance posture is present where
// its ratified contract declares one, and that it carries no trust
// vocabulary masquerading as provenance.
//
// Contract: docs/fidelity/c12-fidelity-contract.md (FID-1 .. FID-6). Every
// clause realises accepted doctrine; the package introduces no new
// architecture, no new record class, no register amendment — it is a
// checks-only consumer of the store contract surface riding Register
// Revision 14.
//
// Posture:
//
//   - read-only. The validator enumerates the closed walk scope, retrieves
//     and verifies. It persists nothing, mutates nothing, repairs nothing.
//   - fail-closed. A failed check is a typed finding naming the record and
//     reference; it is a finding for review, never silently absorbed.
//   - designation references are counted, never existence-checked (FID-2):
//     resolution consults authority at read time, and existence-asserting
//     them here would elevate addressing into authority (ADR-0146).
//   - the trust-carriage scan vocabulary is the closed must-not-travel
//     marker set of the understanding admission gate (V-4 / INV-8-8),
//     replicated here rather than exported, keeping that accepted gate
//     untouched (F:13:2 restriction §13).
package fidelity

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	latticecontracts "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

// claimWalk is the closed walk scope (FID-6): walked claim class →
// evidence-path fields (ratified RecordReferenceSet fields whose semantics
// are evidential). The list is closed: the walk claims no class and no field
// outside it, and FID-6 machine-verifies the table against the register and
// the generated contract layer.
var claimWalk = map[string][]string{
	"FF-MATURITY-CANDIDATE":   {"Supporting Evidence"},
	"FF-MATURITY-EVIDENCE":    {"Supporting Evolution Evidence"},
	"FF-DISSONANCE-CANDIDATE": {"Supporting Evidence"},
	"FF-DISSONANCE-EVIDENCE":  {"Supporting Evolution Evidence", "Supporting Engrams"},
	"ECOS-UNDERSTANDING":      {"Evidence", "Source Knowledge"},
	"ECOS-REEVAL":             {"Pinned Inputs"},
}

// designationFields maps walked class → designation-shaped single-reference
// fields (FID-2): identity pointers consulted at read time, counted
// informationally, never existence-checked.
var designationFields = map[string][]string{
	"FF-MATURITY-CANDIDATE":   {"Subject"},
	"FF-MATURITY-EVIDENCE":    {"Subject"},
	"FF-DISSONANCE-CANDIDATE": {"Subject"},
	"FF-DISSONANCE-EVIDENCE":  {"Subject"},
	"ECOS-REEVAL":             {"Trigger Origin"},
}

// genTypeOf maps walked class → generated contract type, so that field
// presence (FID-6) and Provenance declaration (FID-3) are derived from the
// ratified generated layer rather than re-declared here.
var genTypeOf = map[string]reflect.Type{
	"FF-MATURITY-CANDIDATE":   reflect.TypeOf(latticecontracts.MaturityCandidate{}),
	"FF-MATURITY-EVIDENCE":    reflect.TypeOf(latticecontracts.MaturityEvidence{}),
	"FF-DISSONANCE-CANDIDATE": reflect.TypeOf(latticecontracts.DissonanceCandidate{}),
	"FF-DISSONANCE-EVIDENCE":  reflect.TypeOf(latticecontracts.DissonanceEvidence{}),
	"ECOS-UNDERSTANDING":      reflect.TypeOf(latticecontracts.Understanding{}),
	"ECOS-REEVAL":             reflect.TypeOf(latticecontracts.Reeval{}),
}

// trustMarkers is the closed must-not-travel scan vocabulary (V-4 /
// INV-8-8), mirrored from the understanding admission gate. Substring match
// on lowercased keys, recursive over nested map values — identical matching
// posture to the accepted gate.
var trustMarkers = []string{
	"trust verdict", "trust verdicts", "trust grant", "trust grants",
	"authority grant", "authority grants", "acceptance decision",
	"acceptance decisions", "trust interpretation", "trust interpretations",
	"trust evaluation", "trust outcome", "trust state", "trust posture",
}

// Check is one machine-checkable fidelity verdict.
type Check struct {
	ID     string
	Name   string
	Pass   bool
	Detail string
}

// Report is the fidelity report. Counters are informational (FID-2 posture).
type Report struct {
	Checks            []Check
	Pass              bool
	ClassesWalked     int
	RecordsWalked     int
	ReferencesChecked int
	// DesignationRefs counts designation-shaped single references
	// encountered (FID-2): informational, never existence-checked.
	DesignationRefs int
	// TrustSurfacesScanned counts provenance/metadata carriage maps scanned
	// for trust markers (FID-4).
	TrustSurfacesScanned int
}

// Config locates the estate the fidelity walk verifies.
type Config struct {
	// StoreRoot is the provider root of the estate to verify.
	StoreRoot string
}

// Run opens the filesystem provider at cfg.StoreRoot and executes the
// fidelity walk. Operational failures of the store surface are execution
// errors; check failures are findings in the report.
func Run(cfg Config) (Report, error) {
	st, err := fs.Open(cfg.StoreRoot)
	if err != nil {
		return Report{}, err
	}
	return RunAgainst(st)
}

// RunAgainst executes the fidelity walk against an already-open store.
func RunAgainst(st store.Store) (Report, error) {
	report := Report{}
	var checks []Check

	checks = append(checks, scopeCheck())
	walkFindings, classFindings, provFindings, trustFindings, counters, err := walk(st)
	if err != nil {
		return Report{}, err
	}

	checks = append(checks, walkIntegrityCheck(walkFindings))
	for _, class := range claimClassList() {
		checks = append(checks, evidenceResolutionCheck(class, classFindings[class], counters.recordsByClass[class]))
	}
	checks = append(checks, Check{
		ID:   "FID-3",
		Name: "Provenance presence where declared",
		Pass: len(provFindings) == 0,
		Detail: detailOrCount(provFindings,
			fmt.Sprintf("%d provenance-declaring records walked, all present", counters.provenanceRecords)),
	})
	checks = append(checks, Check{
		ID:   "FID-4",
		Name: "No trust carriage in claim provenance",
		Pass: len(trustFindings) == 0,
		Detail: detailOrCount(trustFindings,
			fmt.Sprintf("%d carriage surfaces scanned, no trust markers", counters.trustSurfaces)),
	})

	report.Checks = checks
	report.ClassesWalked = counters.classesWalked
	report.RecordsWalked = counters.recordsWalked
	report.ReferencesChecked = counters.referencesChecked
	report.DesignationRefs = counters.designationRefs
	report.TrustSurfacesScanned = counters.trustSurfaces
	for _, c := range checks {
		if !c.Pass {
			report.Pass = false
			return report, nil
		}
	}
	report.Pass = true
	return report, nil
}

// walk executes the record-level walk over the closed scope.
func walk(st store.Store) (walkFindings []string, classFindings map[string][]string, provFindings []string, trustFindings []string, counters walkCounters, err error) {
	classFindings = map[string][]string{}
	counters.recordsByClass = map[string]int{}
	classes := claimClassList()

	for _, class := range classes {
		refs, enumErr := st.Enumerate(class)
		if enumErr != nil {
			return nil, nil, nil, nil, counters, fmt.Errorf("enumerate %s: %w", class, enumErr)
		}
		for _, ref := range refs {
			data, retErr := st.Retrieve(ref)
			if retErr != nil {
				// Retrieval revalidation is the conformance plane's own
				// guard (IA-01: invalid records are never returned). A
				// record that cannot be retrieved is a walk-integrity
				// finding, never a skipped record.
				walkFindings = append(walkFindings,
					ref.String()+": retrieval failed: "+retErr.Error())
				continue
			}
			var env envelope
			if decErr := yaml.Unmarshal(data, &env); decErr != nil {
				walkFindings = append(walkFindings,
					ref.String()+": envelope decode failed: "+decErr.Error())
				continue
			}
			if env.Type != class {
				walkFindings = append(walkFindings,
					ref.String()+": envelope type "+env.Type+" does not match walked class "+class)
				continue
			}

			counters.recordsWalked++
			counters.recordsByClass[class]++
			if counters.recordsByClass[class] == 1 {
				counters.classesWalked++
			}
			obj := env.Object

			// FID-1: evidence-path resolution floor.
			for _, field := range claimWalk[class] {
				fieldRefs, decErr := decodeRefs(obj[field])
				if decErr != nil {
					classFindings[class] = append(classFindings[class],
						ref.String()+" field "+field+": "+decErr.Error())
					continue
				}
				for _, r := range fieldRefs {
					counters.referencesChecked++
					target := store.RecordRef{Class: r.TargetClass, ID: r.Identifier}
					ok, exErr := st.Exists(target)
					switch {
					case exErr != nil:
						classFindings[class] = append(classFindings[class],
							ref.String()+" field "+field+" → "+target.String()+": exists check failed: "+exErr.Error())
					case !ok:
						classFindings[class] = append(classFindings[class],
							ref.String()+" field "+field+" → typed orphan "+target.String())
					}
				}
			}

			// FID-2: designation references — counted, never checked.
			for _, field := range designationFields[class] {
				if isDesignationRef(obj[field]) {
					counters.designationRefs++
				}
			}

			// FID-3: provenance presence where the ratified contract
			// declares it.
			if declaresProvenance(genTypeOf[class]) {
				counters.provenanceRecords++
				if !hasProvenance(obj) {
					provFindings = append(provFindings,
						ref.String()+": Provenance absent or nil")
				}
			}

			// FID-4: no trust carriage in the provenance/metadata surfaces.
			hits, scanned := scanTrustSurfaces(obj)
			counters.trustSurfaces += scanned
			for _, h := range hits {
				trustFindings = append(trustFindings, ref.String()+": trust carriage: "+h)
			}
		}
	}
	return walkFindings, classFindings, provFindings, trustFindings, counters, nil
}

// scopeCheck realises FID-6: the closed walk scope is machine-verified
// against the register (declared contract classes, identity field) and the
// generated contract layer (mapped type exists, evidence-path fields
// declared by canonical name). Drift between this contract's table and the
// ratified estate is a failing check, never an assumption.
func scopeCheck() Check {
	known := map[string]bool{}
	for _, id := range latticecontracts.ContractClassIDs() {
		known[id] = true
	}
	var fails []string
	fieldTotal := 0
	provenanceClasses := 0
	for _, class := range claimClassList() {
		if !known[class] {
			fails = append(fails, class+": not a declared register contract class")
			continue
		}
		t := genTypeOf[class]
		if t == nil {
			fails = append(fails, class+": no generated contract type mapped")
			continue
		}
		if latticecontracts.RecordIdentityField(class) != "Id" {
			fails = append(fails, class+": register identity field is not Id")
		}
		tags := yamlFieldTags(t)
		for _, field := range claimWalk[class] {
			fieldTotal++
			if !tags[field] {
				fails = append(fails, class+": generated contract type does not declare field "+field)
			}
		}
		for _, field := range designationFields[class] {
			if !tags[field] {
				fails = append(fails, class+": generated contract type does not declare designation field "+field)
			}
		}
		if declaresProvenance(t) {
			provenanceClasses++
		}
	}
	return Check{
		ID:   "FID-6",
		Name: "Closed walk scope discipline",
		Pass: len(fails) == 0,
		Detail: detailOrCount(fails,
			fmt.Sprintf("%d classes, %d evidence-path fields, %d provenance-declaring classes; Register Revision 14",
				len(claimWalk), fieldTotal, provenanceClasses)),
	}
}

func walkIntegrityCheck(findings []string) Check {
	return Check{
		ID:   "FID-WALK",
		Name: "Walk integrity",
		Pass: len(findings) == 0,
		Detail: detailOrCount(findings,
			"every walked record retrieved and envelope-typed"),
	}
}

func evidenceResolutionCheck(class string, findings []string, records int) Check {
	return Check{
		ID:   "FID-1:" + class,
		Name: "Evidence-path resolution (" + class + ")",
		Pass: len(findings) == 0,
		Detail: detailOrCount(findings,
			fmt.Sprintf("%d records walked, all evidence-path references resolve", records)),
	}
}

// envelope is the decoded WP-04 contract document shape.
type envelope struct {
	Revision int            `yaml:"revision"`
	Type     string         `yaml:"type"`
	Object   map[string]any `yaml:"object"`
}

// refRecord is one decoded RecordReference entry.
type refRecord struct {
	TargetClass string
	Identifier  string
}

// decodeRefs decodes a RecordReferenceSet value ([]map with target_class /
// identifier). A nil or empty value decodes to zero references — a field
// the record legitimately does not carry evidence in.
func decodeRefs(v any) ([]refRecord, error) {
	if v == nil {
		return nil, nil
	}
	list, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("expected a reference sequence, got %T", v)
	}
	out := make([]refRecord, 0, len(list))
	for _, item := range list {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("reference entry is not a mapping (%T)", item)
		}
		tc, _ := m["target_class"].(string)
		id, _ := m["identifier"].(string)
		if tc == "" || id == "" {
			return nil, fmt.Errorf("reference entry missing target_class/identifier")
		}
		out = append(out, refRecord{TargetClass: tc, Identifier: id})
	}
	return out, nil
}

// isDesignationRef reports whether the value is a designation-shaped single
// reference (FID-2 counting posture only).
func isDesignationRef(v any) bool {
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	tc, _ := m["target_class"].(string)
	id, _ := m["identifier"].(string)
	return tc != "" && id != ""
}

// hasProvenance reports whether the decoded object carries a present,
// non-nil Provenance value (FID-3). An empty structured record is present;
// an absent or null field is not.
func hasProvenance(obj map[string]any) bool {
	m, ok := obj["Provenance"].(map[string]any)
	return ok && m != nil
}

// declaresProvenance reports whether the generated contract type for the
// class declares a Provenance field (FID-3 binding is derived from the
// ratified generated layer, never re-declared here).
func declaresProvenance(t reflect.Type) bool {
	if t == nil {
		return false
	}
	for i := 0; i < t.NumField(); i++ {
		if t.Field(i).Tag.Get("yaml") == "Provenance" {
			return true
		}
	}
	return false
}

// scanTrustSurfaces scans the provenance/metadata carriage surfaces of a
// decoded claim record for trust markers (FID-4). It returns the marker
// hit paths (surface-qualified) and the number of surfaces scanned.
func scanTrustSurfaces(obj map[string]any) (hits []string, scanned int) {
	for _, surface := range []string{"Provenance", "Metadata"} {
		m, ok := obj[surface].(map[string]any)
		if !ok || m == nil {
			continue
		}
		scanned++
		if hit := scanTrustKeys(m); hit != "" {
			hits = append(hits, surface+"."+hit)
		}
	}
	return hits, scanned
}

// scanTrustKeys mirrors the understanding admission gate's key scan (V-4):
// sorted keys, substring match on lowercased key text, recursion over
// nested map values with dot-joined paths. Sequence elements are not
// scanned — matching the accepted gate's posture exactly.
func scanTrustKeys(content map[string]any) string {
	if content == nil {
		return ""
	}
	keys := make([]string, 0, len(content))
	for k := range content {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if containsTrustMarker(k) {
			return k
		}
		if nested, ok := content[k].(map[string]any); ok {
			if hit := scanTrustKeys(nested); hit != "" {
				return k + "." + hit
			}
		}
	}
	return ""
}

func containsTrustMarker(key string) bool {
	normalised := strings.ToLower(key)
	for _, m := range trustMarkers {
		if strings.Contains(normalised, m) {
			return true
		}
	}
	return false
}

// yamlFieldTags returns the set of canonical yaml field names declared by a
// generated contract type.
func yamlFieldTags(t reflect.Type) map[string]bool {
	tags := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		tags[t.Field(i).Tag.Get("yaml")] = true
	}
	return tags
}

// claimClassList returns the closed walk scope in canonical (sorted) order.
func claimClassList() []string {
	classes := make([]string, 0, len(claimWalk))
	for class := range claimWalk {
		classes = append(classes, class)
	}
	sort.Strings(classes)
	return classes
}

type walkCounters struct {
	classesWalked     int
	recordsWalked     int
	recordsByClass    map[string]int
	referencesChecked int
	designationRefs   int
	provenanceRecords int
	trustSurfaces     int
}

// detailOrCount renders a check detail: failing findings verbatim (bounded),
// or the passing count summary.
func detailOrCount(findings []string, passSummary string) string {
	if len(findings) == 0 {
		return passSummary
	}
	const max = 5
	shown := findings
	if len(shown) > max {
		shown = shown[:max]
	}
	detail := strings.Join(shown, "; ")
	if len(findings) > max {
		detail += fmt.Sprintf(" (+%d more)", len(findings)-max)
	}
	return detail
}
