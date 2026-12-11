// Registry Families (ADR-0147 REG-6..REG-8, F14-1 backlog BL-R-2..BL-R-6):
// governance constructs that group declared contract classes into governed
// registry scopes.
//
// Authority discipline (binding throughout):
//
//	REG-6/REG-7 — a family owns nothing, grants nothing and transfers
//	nothing. A FamilyRegistry is a scoped view over the single registry
//	surface, never a separate estate: its declared scope constrains which
//	classes its operations may touch, and constraining is all it does.
//	REG-8 — scope is domain-owned by default; split ownership is
//	prohibited, so a class belongs to at most one family.
//	REG-10/RM-5 — family operations exercise the registry surface; they
//	are never an authority source. A scoped refusal is a condition, never
//	a record.
//	REG-17 — the family-to-class mapping is a declared scope, not a global
//	grammar: the scope set is sourced mechanically from the generated
//	contract layer (gen.ContractClassIDs) and is never hand-listed.
//	REG-18 — all families together compose the single-authority-domain
//	completeness posture; classes outside every family remain fully
//	operable through the unscoped Registry surface.
package registry

import (
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
)

// Family identifies a declared registry family (a governance construct, not
// an estate).
type Family string

// The declared registry families (F14-1 backlog BL-R-2..BL-R-6).
const (
	FamilyAuthority  Family = "AUTHORITY"
	FamilyIdentity   Family = "IDENTITY"
	FamilyTopology   Family = "TOPOLOGY"
	FamilyCapability Family = "CAPABILITY"
	FamilyRouting    Family = "ROUTING"
)

// RuleFamily: an unknown family name is structural non-conformance.
const RuleFamily = "F14-1-FAMILY"

// RuleScope: operating a family registry on a class outside its declared
// scope is structural non-conformance. The declared scope constrains, never
// empowers (REG-6/REG-7).
const RuleScope = "F14-1-SCOPE"

// opFamily is the operation namespace for family-scoped refusals.
const opFamily = "registry-family"

// familyPrefixes declares the family-to-class-prefix mapping (REG-17:
// declared scope, not a global grammar). The class membership of each family
// is derived mechanically from the generated contract layer by prefix
// filtering — never hand-listed — so the declared scope tracks the register
// without registry-side maintenance.
var familyPrefixes = map[Family]string{
	FamilyAuthority:  "FA-",
	FamilyIdentity:   "FB-",
	FamilyTopology:   "FC-",
	FamilyCapability: "FABRIC-",
	FamilyRouting:    "FD-",
}

// familyOrder fixes the deterministic disclosure order of Families().
var familyOrder = []Family{
	FamilyAuthority,
	FamilyCapability,
	FamilyIdentity,
	FamilyRouting,
	FamilyTopology,
}

// Families returns the declared families in deterministic order.
func Families() []Family {
	out := make([]Family, len(familyOrder))
	copy(out, familyOrder)
	return out
}

// FamilyClasses returns the declared contract classes of family f, sourced
// mechanically from the generated contract layer (REG-17: declared scope).
// The result is in canonical order and freshly allocated.
func FamilyClasses(f Family) []string {
	prefix, ok := familyPrefixes[f]
	if !ok {
		return nil
	}
	classes := make([]string, 0)
	for _, class := range gen.ContractClassIDs() {
		if strings.HasPrefix(class, prefix) {
			classes = append(classes, class)
		}
	}
	sort.Strings(classes)
	return classes
}

// FamilyOf resolves the family governing a declared class (REG-8: split
// ownership prohibited — a class belongs to at most one family, by prefix
// disjointness). Unmapped classes (which remain fully operable through the
// unscoped Registry surface) report false.
func FamilyOf(class string) (Family, bool) {
	for _, f := range familyOrder {
		if strings.HasPrefix(class, familyPrefixes[f]) {
			return f, true
		}
	}
	return "", false
}

// FamilyRegistry is a family-scoped view over the single registry surface.
// It owns nothing (REG-6/REG-7): every operation delegates to the underlying
// Registry after enforcing the declared scope. Out-of-scope classes are
// refused fail closed (RuleScope); the refusal is a condition, never a
// record.
type FamilyRegistry struct {
	reg    *Registry
	family Family
}

// Family returns the family-scoped view for f. An unknown family is refused
// fail closed.
func (r *Registry) Family(f Family) (*FamilyRegistry, error) {
	if _, declared := familyPrefixes[f]; !declared {
		return nil, store.ET1(opFamily, RuleFamily, "family",
			fmt.Sprintf("family %q is not a declared registry family", string(f)))
	}
	return &FamilyRegistry{reg: r, family: f}, nil
}

// Family discloses the family identity of this scoped view.
func (fr *FamilyRegistry) Family() Family { return fr.family }

// Scope discloses the declared class scope of this family (REG-17).
func (fr *FamilyRegistry) Scope() []string { return FamilyClasses(fr.family) }

// requireScope refuses a class outside the family's declared scope (REG-6:
// the scope constrains, never empowers).
func (fr *FamilyRegistry) requireScope(class string) error {
	if err := requireDeclaredClass(class); err != nil {
		return err
	}
	for _, scoped := range FamilyClasses(fr.family) {
		if scoped == class {
			return nil
		}
	}
	return store.ET1(opFamily, RuleScope, "class",
		fmt.Sprintf("class %q is outside the declared scope of family %s; the declared scope constrains, never empowers (REG-6/REG-7)", class, fr.family))
}

// requireScopeDocument resolves a document's class through its envelope and
// enforces the declared scope before any delegation.
func (fr *FamilyRegistry) requireScopeDocument(document []byte) error {
	env, err := store.ParseEnvelope(document)
	if err != nil {
		return err
	}
	return fr.requireScope(env.Type)
}

// Create admits a document through the family-scoped admission path. The
// document's class must be within the family's declared scope; admission
// itself is governed by the same Registry Mode gates as the unscoped surface
// (RM-1, RM-2, INV-11-5).
func (fr *FamilyRegistry) Create(document []byte) (store.RecordRef, error) {
	if err := fr.requireScopeDocument(document); err != nil {
		return store.RecordRef{}, err
	}
	return fr.reg.Create(document)
}

// Update admits a scoped successor record (UPS-1).
func (fr *FamilyRegistry) Update(document []byte) (store.RecordRef, error) {
	if err := fr.requireScopeDocument(document); err != nil {
		return store.RecordRef{}, err
	}
	return fr.reg.Update(document)
}

// Remove retires a scoped chain by tombstone (DEL-1).
func (fr *FamilyRegistry) Remove(document []byte) (store.RecordRef, error) {
	if err := fr.requireScopeDocument(document); err != nil {
		return store.RecordRef{}, err
	}
	return fr.reg.Remove(document)
}

// Enumerate lists one scoped class with retirement disclosure (GE-8) and
// register posture (RM-11).
func (fr *FamilyRegistry) Enumerate(class string) (repository.Listing, error) {
	if err := fr.requireScope(class); err != nil {
		return repository.Listing{}, err
	}
	return fr.reg.Enumerate(class)
}

// Search evaluates SearchSpec constrained to the family's declared scope.
func (fr *FamilyRegistry) Search(spec SearchSpec) ([]SearchHit, error) {
	if spec.Class != "" {
		if err := fr.requireScope(spec.Class); err != nil {
			return nil, err
		}
		// Class is in scope: delegate unscoped — the class filter already
		// constrains the population to the scoped class.
		return fr.reg.Search(spec)
	}
	hits, err := fr.reg.Search(spec)
	if err != nil {
		return nil, err
	}
	scoped := make(map[string]struct{})
	for _, class := range FamilyClasses(fr.family) {
		scoped[class] = struct{}{}
	}
	filtered := make([]SearchHit, 0, len(hits))
	for _, hit := range hits {
		if _, ok := scoped[hit.Ref.Class]; ok {
			filtered = append(filtered, hit)
		}
	}
	return filtered, nil
}

// Query resolves one scoped record reference.
func (fr *FamilyRegistry) Query(ref store.RecordRef) (QueryResult, error) {
	if err := fr.requireScope(ref.Class); err != nil {
		return QueryResult{}, err
	}
	return fr.reg.Query(ref)
}

// Resolve resolves one registry identifier constrained to the family's
// declared scope (REG-6/REG-7: scope constrains, never empowers). A
// qualified identifier naming an out-of-scope class is refused typed
// (F14-1-SCOPE); a bare identifier is classified over the family's declared
// classes only — records outside the scope contribute nothing to the
// candidate population, so a bare identifier held only by out-of-scope
// classes resolves NOT_FOUND. The verdict model, grammar and found posture
// are identical to the unscoped surface.
func (fr *FamilyRegistry) Resolve(identifier string) (ResolveResult, error) {
	return fr.reg.resolve(identifier, fr)
}

// Validate evaluates one document's conformance conditions, additionally
// disclosing an out-of-scope class as a condition. Still
// conditions-never-records: no admission effect.
func (fr *FamilyRegistry) Validate(document []byte) ValidationReport {
	report := fr.reg.Validate(document)
	env, err := store.ParseEnvelope(document)
	if err == nil {
		if scopeErr := fr.requireScope(env.Type); scopeErr != nil {
			report.Findings = append(report.Findings,
				fmt.Sprintf("F14-1-SCOPE: class %q is outside the declared scope of family %s", env.Type, fr.family))
			report.Conformant = false
		}
	}
	return report
}

// Export produces the scoped export of one declared in-scope class.
func (fr *FamilyRegistry) Export(class string) (Export, error) {
	if err := fr.requireScope(class); err != nil {
		return Export{}, err
	}
	return fr.reg.Export(class)
}

// Reconcile evaluates the reconciliation posture of the family's declared
// classes only. Read-only (conditions-never-records).
func (fr *FamilyRegistry) Reconcile() (ReconciliationReport, error) {
	full, err := fr.reg.Reconcile()
	if err != nil {
		return ReconciliationReport{}, err
	}
	scoped := make(map[string]struct{})
	for _, class := range FamilyClasses(fr.family) {
		scoped[class] = struct{}{}
	}
	report := ReconciliationReport{RegisterRevision: full.RegisterRevision, Classes: []ClassReconciliation{}}
	for _, cr := range full.Classes {
		if _, ok := scoped[cr.Class]; ok {
			report.Classes = append(report.Classes, cr)
		}
	}
	return report, nil
}

// Audit discloses the audited posture of the family's declared classes only.
// Read-only.
func (fr *FamilyRegistry) Audit() (AuditReport, error) {
	full, err := fr.reg.Audit()
	if err != nil {
		return AuditReport{}, err
	}
	scoped := make(map[string]struct{})
	for _, class := range FamilyClasses(fr.family) {
		scoped[class] = struct{}{}
	}
	report := full
	report.Classes = []ClassAudit{}
	report.Records, report.Active, report.Retired, report.Tombstones = 0, 0, 0, 0
	for _, ca := range full.Classes {
		if _, ok := scoped[ca.Class]; !ok {
			continue
		}
		report.Classes = append(report.Classes, ca)
		report.Records += ca.Records
		report.Active += ca.Active
		report.Retired += ca.Retired
		report.Tombstones += ca.Tombstones
	}
	return report, nil
}
