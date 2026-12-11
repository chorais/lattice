// Package registry implements ECOS-F:14:1 WS-14-A Registry Realisation
// (AUTHORITY-ECOS-F-14-1-COMMISSION-01): the governed meaning-plane surface
// of ADR-0147 (REG-1) as an operational capability over the certified
// repository layer.
//
// The registry is a meaning arbiter, admission-governed, locator-holding and
// domain-owned (REG-1). Every admission flows through the repository layer's
// Registry Mode gates (RM-1 register-revision conformance, RM-2 declared
// class membership) before any admission effect (INV-11-5), so a refused
// operation leaves the estate byte-identical. Registry posture constrains;
// it never empowers (RM-5, REG-10): no operation returns or persists an
// authority grant, and every report is conditions-never-records — Validate,
// Reconcile, Audit and Export are strictly read-only and mutate nothing.
//
// Register Revision 17 is a governing input sourced from the canonical
// contract register, never invented (RM-3). The register is never mutated
// (RM-12); this package performs no register maintenance and edits no
// register file.
package registry

import (
	"fmt"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
)

// RegisterRevision is the register revision the registry is built against.
// The registry fails closed if the register source ever moves off this
// revision (RM-3: sourced, never invented).
const RegisterRevision = 18

// Registry-discipline rule labels carried on typed ET-1 refusals (F14-1
// backlog BL-R-1..BL-R-10). These are registry-surface refusals layered over
// the repository and contract rules; they never replace generated-contract
// validation, which remains the only validation authority (ADR-0140 D-5).
const (
	// RuleSearchState: an unknown SearchSpec.State is structural
	// non-conformance.
	RuleSearchState = "F14-1-SEARCH-STATE"
	// RuleClass: an undeclared or empty contract class is refused on the
	// registry surface (RM-2 extended to the read path).
	RuleClass = "F14-1-CLASS"
)

// Search state selectors for SearchSpec.State.
const (
	SearchStateAny     = "ANY"
	SearchStateActive  = "ACTIVE"
	SearchStateRetired = "RETIRED"
)

// opRegistry is the registry operation namespace for typed errors raised on
// the registry surface itself (the repository layer retains its own op
// namespace for admission refusals).
const opRegistry = "registry"

// Registry is the governed meaning-plane surface (REG-1) realised over the
// certified repository layer in Registry Mode. It holds no mutable state:
// every operation resolves against primary repository truth at read time
// (single-node posture, SI-1).
type Registry struct {
	layer *repository.Layer
}

// New constructs a registry over st. The underlying repository layer is
// constructed in Registry Mode at RegisterRevision, so admission is gated on
// register-revision conformance (RM-1) and declared class membership (RM-2)
// before any admission effect (INV-11-5).
func New(st store.Store) (*Registry, error) {
	if st == nil {
		return nil, store.ET1(opRegistry, "", "store", "registry requires a certified store surface")
	}
	layer, err := repository.New(st, RegisterRevision, repository.WithRegistryMode())
	if err != nil {
		return nil, err
	}
	return &Registry{layer: layer}, nil
}

// declaredClasses is the declared contract-class set sourced mechanically
// from the generated contract layer (RM-2). It is never hand-listed.
var declaredClasses = func() map[string]struct{} {
	set := make(map[string]struct{}, len(gen.ContractClassIDs()))
	for _, class := range gen.ContractClassIDs() {
		set[class] = struct{}{}
	}
	return set
}()

// requireDeclaredClass refuses an undeclared or empty class on the registry
// surface (RM-2 extended to the read path; fail closed).
func requireDeclaredClass(class string) error {
	if err := store.ValidateEnumerationClass(class); err != nil {
		return err
	}
	if _, declared := declaredClasses[class]; !declared {
		return store.ET1(opRegistry, RuleClass, "class",
			fmt.Sprintf("class %q is not a declared contract class; the registry enumerates declared classes only", class))
	}
	return nil
}

// RegistryView is the operation surface shared by the unscoped Registry and
// every family-scoped view. Family scoping constrains which classes a view
// may touch; it never changes the operation set (REG-6/REG-7: families own
// nothing, grant nothing and transfer nothing).
type RegistryView interface {
	Create(document []byte) (store.RecordRef, error)
	Update(document []byte) (store.RecordRef, error)
	Remove(document []byte) (store.RecordRef, error)
	Enumerate(class string) (repository.Listing, error)
	Search(spec SearchSpec) ([]SearchHit, error)
	Query(ref store.RecordRef) (QueryResult, error)
	Resolve(identifier string) (ResolveResult, error)
	Validate(document []byte) ValidationReport
	Export(class string) (Export, error)
	Reconcile() (ReconciliationReport, error)
	Audit() (AuditReport, error)
}

// Posture discloses the governing register posture (RM-11).
func (r *Registry) Posture() repository.Posture { return r.layer.Posture() }

// Capabilities reports the composed capability declaration of the registry
// surface (declared, never implied).
func (r *Registry) Capabilities() store.Capabilities { return r.layer.Capabilities() }

// Create admits a record through the registry admission path. The document
// must conform to the generated contract layer and pass the Registry Mode
// gates; a refused admission leaves the estate byte-identical (INV-11-5).
func (r *Registry) Create(document []byte) (store.RecordRef, error) {
	return r.layer.Persist(document)
}

// Update admits a successor record that supersedes exactly one same-class
// predecessor (UPS-1). Chains advance at the tip only (UPS-8); retirement is
// terminal (DEL-3).
func (r *Registry) Update(document []byte) (store.RecordRef, error) {
	return r.layer.Update(document)
}

// Remove retires a chain by admitting a tombstone naming its target (DEL-1).
// Retirement is terminal and idempotent-absent on retry (DEL-2, INV-11-3).
func (r *Registry) Remove(document []byte) (store.RecordRef, error) {
	return r.layer.Retire(document)
}

// Enumerate lists one declared class's records with retirement disclosure
// (GE-8) and register posture (RM-11). An undeclared class is refused
// (fail closed); a declared class with no records is a legitimate empty
// listing (GE-7).
func (r *Registry) Enumerate(class string) (repository.Listing, error) {
	if err := requireDeclaredClass(class); err != nil {
		return repository.Listing{}, err
	}
	return r.layer.EnumerateClassState(class)
}

// SearchSpec selects the population a Search evaluates. Class is optional
// (all declared classes when empty); Pattern is a case-insensitive substring
// matched against record class and identity; State selects the lifecycle
// posture (SearchStateAny, SearchStateActive, SearchStateRetired). Search
// never evaluates predicates inside the enumeration surface (GE-12): it is
// evaluated entirely on the registry side over a canonical listing.
type SearchSpec struct {
	Class   string
	Pattern string
	State   string
}

// SearchHit discloses one search outcome with its retirement posture.
type SearchHit struct {
	Ref          store.RecordRef
	Retired      bool
	RetiredBy    store.RecordRef
	TombstoneFor store.RecordRef
}

// Search evaluates SearchSpec against a canonical state-bearing listing.
// Zero hits is a legitimate, deterministic empty success. An unknown State
// is structural non-conformance (fail closed); an empty Pattern matches all
// records; an unspecified (empty) State is equivalent to SearchStateAny.
func (r *Registry) Search(spec SearchSpec) ([]SearchHit, error) {
	switch spec.State {
	case "", SearchStateAny, SearchStateActive, SearchStateRetired:
	default:
		return nil, store.ET1(opRegistry, RuleSearchState, "state",
			fmt.Sprintf("unknown search state %q; supported states are %s, %s, %s", spec.State, SearchStateActive, SearchStateRetired, SearchStateAny))
	}
	if spec.Class != "" {
		if err := requireDeclaredClass(spec.Class); err != nil {
			return nil, err
		}
	}
	listing, err := r.layer.EnumerateAllState()
	if err != nil {
		return nil, err
	}
	pattern := strings.ToLower(spec.Pattern)
	hits := make([]SearchHit, 0)
	for _, rs := range listing.Refs {
		if spec.Class != "" && rs.Ref.Class != spec.Class {
			continue
		}
		if pattern != "" && !strings.Contains(strings.ToLower(rs.Ref.Class+"/"+rs.Ref.ID), pattern) {
			continue
		}
		if spec.State == SearchStateActive && (rs.Retired || rs.TombstoneFor != (store.RecordRef{})) {
			continue
		}
		if spec.State == SearchStateRetired && !rs.Retired && rs.TombstoneFor == (store.RecordRef{}) {
			continue
		}
		hits = append(hits, SearchHit{
			Ref:          rs.Ref,
			Retired:      rs.Retired,
			RetiredBy:    rs.RetiredBy,
			TombstoneFor: rs.TombstoneFor,
		})
	}
	return hits, nil
}

// QueryResult discloses the resolution posture of one record reference.
// State is the chain state of the record's identity; Tip is the current
// record of that chain; RetiredBy names the tombstone retiring the chain
// (set when State is ChainRetired and the record is not itself a tombstone);
// TombstoneFor names the target the record retires (set when the record is
// itself a tombstone). Document carries the current record's document only
// where that record is the meaningful current truth: for active tips and for
// tombstones (whose current record is themselves). A superseded interior
// record resolves to its tip without materialising the stale document.
type QueryResult struct {
	Ref          store.RecordRef
	State        repository.ChainState
	Tip          store.RecordRef
	RetiredBy    store.RecordRef
	TombstoneFor store.RecordRef
	Document     []byte
}

// Query resolves one record reference to its current posture. An absent
// reference is an explicit ET-2 degradation, never success-shaped.
func (r *Registry) Query(ref store.RecordRef) (QueryResult, error) {
	if ref.Class == "" || ref.ID == "" {
		return QueryResult{}, store.ET1(opRegistry, RuleClass, "ref",
			"query requires a fully qualified record reference (class and identifier)")
	}
	if err := requireDeclaredClass(ref.Class); err != nil {
		return QueryResult{}, err
	}
	present, err := r.layer.Store().Exists(ref)
	if err != nil {
		return QueryResult{}, err
	}
	if !present {
		return QueryResult{}, store.ET2(opRegistry, "record is not present: "+ref.String())
	}
	listing, err := r.layer.EnumerateAllState()
	if err != nil {
		return QueryResult{}, err
	}
	result := QueryResult{Ref: ref}
	for _, rs := range listing.Refs {
		if rs.Ref != ref {
			continue
		}
		result.RetiredBy = rs.RetiredBy
		result.TombstoneFor = rs.TombstoneFor
		break
	}
	tip, state, err := r.layer.CurrentOf(ref)
	if err != nil {
		return QueryResult{}, err
	}
	result.State = state
	result.Tip = tip
	// The current record's document is materialised only where that record
	// is the meaningful current truth: an active tip, or a tombstone (whose
	// current record is itself). A retired chain resolves to its tip posture
	// without serving retired content as current.
	if state == repository.ChainActive || result.TombstoneFor != (store.RecordRef{}) {
		doc, err := r.layer.Store().Retrieve(tip)
		if err != nil {
			return QueryResult{}, err
		}
		result.Document = doc
	}
	return result, nil
}

// ValidationReport discloses the conformance conditions of one document.
// It is a conditions-never-records report (REG-10, RM-5): validation admits
// nothing, persists nothing and mutates nothing. Violations are generated-
// contract findings; Findings are registry-posture conditions (RM-1, RM-2).
type ValidationReport struct {
	RegisterRevision int
	Conformant       bool
	Violations       []gen.ValidationViolation
	Findings         []string
}

// Validate evaluates one document's conformance conditions without any
// admission effect. Conformance is decided exclusively by the generated
// contract layer (ADR-0140 D-5); the registry adds the Registry Mode posture
// conditions (RM-1 revision, RM-2 class) as report findings.
func (r *Registry) Validate(document []byte) ValidationReport {
	report := ValidationReport{
		RegisterRevision: RegisterRevision,
		Findings:         []string{},
	}
	_, violations := gen.ValidateLatticeDocument(document)
	report.Violations = violations
	env, envErr := store.ParseEnvelope(document)
	switch {
	case envErr != nil:
		report.Findings = append(report.Findings, "envelope: "+envErr.Error())
	default:
		if env.Revision != RegisterRevision {
			report.Findings = append(report.Findings,
				fmt.Sprintf("RM-1: envelope revision %d is not the governing register revision %d", env.Revision, RegisterRevision))
		}
		if _, declared := declaredClasses[env.Type]; !declared {
			report.Findings = append(report.Findings,
				fmt.Sprintf("RM-2: class %q is not a declared contract class", env.Type))
		}
	}
	report.Conformant = len(report.Violations) == 0 && len(report.Findings) == 0
	return report
}

// ClassReconciliation discloses the reconciled posture of one declared
// class: total records, current-view tips, retired records and tombstones,
// plus any structural findings. Records minus tombstones minus superseded
// interior records minus retired records must equal the current-view tip
// count; divergence is a finding, never silently resolved.
type ClassReconciliation struct {
	Class      string
	Records    int
	Tips       int
	Retired    int
	Tombstones int
	Findings   []string
}

// ReconciliationReport is a read-only whole-register reconciliation
// (conditions-never-records). Conformant reports whether any class carries
// findings.
type ReconciliationReport struct {
	RegisterRevision int
	Classes          []ClassReconciliation
}

// Conformant reports whether the reconciliation found no structural
// divergence in any declared class.
func (rep ReconciliationReport) Conformant() bool {
	for _, cr := range rep.Classes {
		if len(cr.Findings) > 0 {
			return false
		}
	}
	return true
}

// Reconcile evaluates the whole-register current view against the resolved
// chain structure of every declared class. It is strictly read-only: it
// persists nothing, admits nothing and mutates nothing. Class surfaces the
// provider has not declared contribute nothing rather than failing the
// reconciliation (GE-6).
func (r *Registry) Reconcile() (ReconciliationReport, error) {
	report := ReconciliationReport{RegisterRevision: RegisterRevision}
	idx, err := r.layer.BuildIndex()
	if err != nil {
		return ReconciliationReport{}, err
	}
	for _, class := range gen.ContractClassIDs() {
		cr := ClassReconciliation{Class: class, Findings: []string{}}
		listing, err := r.layer.EnumerateClassState(class)
		if err != nil {
			if store.IsET2(err) {
				report.Classes = append(report.Classes, cr)
				continue
			}
			return ReconciliationReport{}, err
		}
		for _, rs := range listing.Refs {
			cr.Records++
			switch {
			case rs.TombstoneFor != (store.RecordRef{}):
				cr.Tombstones++
			case rs.Retired:
				cr.Retired++
			default:
				if successor, superseded := idx.SuccessorOf(rs.Ref); superseded && successor.Class == rs.Ref.Class {
					// superseded interior record
					continue
				}
				cr.Tips++
			}
		}
		current, err := r.layer.CurrentRecords(class)
		if err != nil {
			if !store.IsET2(err) {
				cr.Findings = append(cr.Findings, "current-view: "+err.Error())
			}
		} else if len(current) != cr.Tips {
			cr.Findings = append(cr.Findings,
				fmt.Sprintf("current-view reports %d tips but chain resolution derives %d; divergence is a finding, never silently resolved", len(current), cr.Tips))
		}
		report.Classes = append(report.Classes, cr)
	}
	return report, nil
}

// Export state labels for exported records.
const (
	ExportStateActive    = "ACTIVE"
	ExportStateRetired   = "RETIRED"
	ExportStateTombstone = "TOMBSTONE"
)

// ExportRecord is one exported record with its lifecycle state and document.
type ExportRecord struct {
	Ref      store.RecordRef
	State    string
	Document []byte
}

// Export is a deterministic, canonical-order snapshot of one declared class
// including tombstones. Export is strictly read-only: it writes nothing to
// the estate and mutates nothing.
type Export struct {
	RegisterRevision int
	Class            string
	Records          []ExportRecord
}

// Export produces the canonical-order export of one declared class, with
// every record's document materialised through raw certified retrieval and
// its lifecycle state disclosed. Tombstones are included (DEL-10
// disclosure): an export that omitted them would misrepresent the estate.
func (r *Registry) Export(class string) (Export, error) {
	if err := requireDeclaredClass(class); err != nil {
		return Export{}, err
	}
	listing, err := r.layer.EnumerateClassState(class)
	if err != nil {
		return Export{}, err
	}
	out := Export{RegisterRevision: RegisterRevision, Class: class, Records: make([]ExportRecord, 0, len(listing.Refs))}
	for _, rs := range listing.Refs {
		state := ExportStateActive
		switch {
		case rs.TombstoneFor != (store.RecordRef{}):
			state = ExportStateTombstone
		case rs.Retired:
			state = ExportStateRetired
		}
		doc, err := r.layer.Store().Retrieve(rs.Ref)
		if err != nil {
			return Export{}, err
		}
		out.Records = append(out.Records, ExportRecord{Ref: rs.Ref, State: state, Document: doc})
	}
	return out, nil
}

// ClassAudit discloses the audited posture of one declared class.
type ClassAudit struct {
	Class      string
	Records    int
	Active     int
	Retired    int
	Tombstones int
}

// AuditReport is a read-only whole-register posture disclosure (RM-11). It
// is a conditions-never-records report: audit mutates nothing.
type AuditReport struct {
	RegisterRevision int
	RegistryMode     bool
	Capabilities     store.Capabilities
	Records          int
	Active           int
	Retired          int
	Tombstones       int
	Classes          []ClassAudit
}

// Audit discloses the whole-register posture: per-class record counts by
// lifecycle state, the governing register posture and the composed
// capability declaration. Strictly read-only.
func (r *Registry) Audit() (AuditReport, error) {
	listing, err := r.layer.EnumerateAllState()
	if err != nil {
		return AuditReport{}, err
	}
	posture := r.layer.Posture()
	report := AuditReport{
		RegisterRevision: posture.RegisterRevision,
		RegistryMode:     posture.RegistryMode,
		Capabilities:     r.layer.Capabilities(),
		Classes:          []ClassAudit{},
	}
	byClass := map[string]*ClassAudit{}
	for _, rs := range listing.Refs {
		ca := byClass[rs.Ref.Class]
		if ca == nil {
			ca = &ClassAudit{Class: rs.Ref.Class}
			byClass[rs.Ref.Class] = ca
		}
		ca.Records++
		report.Records++
		switch {
		case rs.TombstoneFor != (store.RecordRef{}):
			ca.Tombstones++
			report.Tombstones++
		case rs.Retired:
			ca.Retired++
			report.Retired++
		default:
			ca.Active++
			report.Active++
		}
	}
	for _, class := range gen.ContractClassIDs() {
		if ca, ok := byClass[class]; ok {
			report.Classes = append(report.Classes, *ca)
		}
	}
	return report, nil
}
