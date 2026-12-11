// Registry Read SDK surface (approved OUTCOME-B capability: Registry Read,
// SDK-P5). Strictly read-only: Enumerate, Search, Query, Validate,
// Reconcile, Export and Audit are exposed; Create, Update and Remove are
// NOT part of the SDK boundary — registry write surfaces are OUTCOME-C
// service-API candidates deferred to future, gated work (SDK-SEAM-01
// DISPOSITION-01 §3; AC-SDK-R7).
//
// Family scoping constrains classes, never the operation set: a family
// registry exposes the same read operations over its declared class scope.
package sdk

import (
	"fmt"

	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/store"
)

// Family values of record (SDK mirror of the registry families).
const (
	FamilyAuthority  = "AUTHORITY"
	FamilyIdentity   = "IDENTITY"
	FamilyTopology   = "TOPOLOGY"
	FamilyCapability = "CAPABILITY"
	FamilyRouting    = "ROUTING"
)

// Families returns the declared registry families in deterministic order.
func Families() []string {
	out := make([]string, 0, 5)
	for _, f := range registry.Families() {
		out = append(out, string(f))
	}
	return out
}

// FamilyClasses returns the canonical declared classes of a family.
func FamilyClasses(family string) []string {
	return registry.FamilyClasses(registry.Family(family))
}

// RegistrySearchSpec declares a registry search.
type RegistrySearchSpec struct {
	Class   string
	Pattern string
	State   string
}

// Registry search states of record.
const (
	SearchStateAny     = "ANY"
	SearchStateActive  = "ACTIVE"
	SearchStateRetired = "RETIRED"
)

// ListingEntry discloses one enumerated registry reference with its
// retirement posture.
type ListingEntry struct {
	Ref          RecordRef
	Retired      bool
	RetiredBy    RecordRef
	TombstoneFor RecordRef
}

// RegistryListing is the outcome of a registry enumeration: per-record
// retirement disclosure plus the governing register posture (RM-11).
type RegistryListing struct {
	RegisterRevision int
	RegistryMode     bool
	Entries          []ListingEntry
}

// RegistrySearchHit is one registry search hit.
type RegistrySearchHit struct {
	Ref          RecordRef
	Retired      bool
	RetiredBy    RecordRef
	TombstoneFor RecordRef
}

// RegistryQueryResult resolves one record reference to its current posture.
type RegistryQueryResult struct {
	Ref          RecordRef
	State        string
	Tip          RecordRef
	RetiredBy    RecordRef
	TombstoneFor RecordRef
	Document     []byte
}

// Resolve verdicts of record (RR-1: every outcome explicit; no silent
// fallback).
const (
	ResolveFound     = "FOUND"
	ResolveNotFound  = "NOT_FOUND"
	ResolveAmbiguous = "AMBIGUOUS"
)

// RegistryResolveResult is the outcome of one registry resolution: the
// verdict, the governing register revision (SP-4), and — for FOUND — the
// authoritative target posture including lineage and derived-from
// disclosure. NOT_FOUND and AMBIGUOUS are definitive verdicts without
// content; AMBIGUOUS carries the sorted competing candidate set and never
// selects a silent winner.
type RegistryResolveResult struct {
	Identifier       string
	Verdict          string
	RegisterRevision int
	Ref              RecordRef
	State            string
	Current          RecordRef
	Superseded       bool
	RetiredBy        RecordRef
	TombstoneFor     RecordRef
	Candidates       []RecordRef
	Lineage          []RecordRef
	DerivedFrom      []RecordRef
	Document         []byte
}

// ResolveRevision resolves one identifier and discloses the revision
// posture of the resolved target (RR-8): the governing register revision,
// the chain state and whether the resolved reference is a superseded
// interior record. NOT_FOUND and AMBIGUOUS refuse typed — the caller is
// never left guessing which failure occurred (RR-4).
func (r *Registry) ResolveRevision(identifier string) (int, string, bool, error) {
	res, err := r.Resolve(identifier)
	if err != nil {
		return 0, "", false, err
	}
	if res.Verdict != ResolveFound {
		return res.RegisterRevision, res.Verdict, false, fmt.Errorf("sdk: registry resolve revision %s: %s", identifier, res.Verdict)
	}
	return res.RegisterRevision, res.State, res.Superseded, nil
}

// ResolveLineage resolves one identifier and discloses the root→tip lineage
// spine and derived-from references of the resolved target (RR-8). NOT_FOUND
// and AMBIGUOUS refuse typed.
func (r *Registry) ResolveLineage(identifier string) ([]RecordRef, []RecordRef, error) {
	res, err := r.Resolve(identifier)
	if err != nil {
		return nil, nil, err
	}
	if res.Verdict != ResolveFound {
		return nil, nil, fmt.Errorf("sdk: registry resolve lineage %s: %s", identifier, res.Verdict)
	}
	return res.Lineage, res.DerivedFrom, nil
}

// ValidationViolation is one contract-layer conformance violation.
type ValidationViolation struct {
	Rule   string
	Field  string
	Detail string
}

// RegistryValidationReport is the outcome of validating one document's
// conformance conditions without any admission effect.
type RegistryValidationReport struct {
	RegisterRevision int
	Conformant       bool
	Violations       []ValidationViolation
	Findings         []string
}

// RegistryClassReconciliation reconciles one declared class.
type RegistryClassReconciliation struct {
	Class      string
	Records    int
	Tips       int
	Retired    int
	Tombstones int
	Findings   []string
}

// RegistryReconciliationReport is a read-only whole-register reconciliation
// (conditions-never-records).
type RegistryReconciliationReport struct {
	RegisterRevision int
	Classes          []RegistryClassReconciliation
}

// Conformant reports whether the reconciliation found no structural
// divergence in any class.
func (r RegistryReconciliationReport) Conformant() bool {
	for _, c := range r.Classes {
		if len(c.Findings) > 0 {
			return false
		}
	}
	return true
}

// RegistryExportRecord is one record of a registry class export.
type RegistryExportRecord struct {
	Ref      RecordRef
	State    string
	Document []byte
}

// RegistryExport is a deterministic, canonical-order snapshot of one
// declared class including tombstones (tombstones are included: an export
// that omitted them would misrepresent the estate).
type RegistryExport struct {
	RegisterRevision int
	Class            string
	Records          []RegistryExportRecord
}

// RegistryClassAudit discloses one class's posture.
type RegistryClassAudit struct {
	Class      string
	Records    int
	Active     int
	Retired    int
	Tombstones int
}

// RegistryAuditReport is a read-only whole-register posture disclosure.
type RegistryAuditReport struct {
	RegisterRevision int
	RegistryMode     bool
	Capabilities     Capabilities
	Records          int
	Active           int
	Retired          int
	Tombstones       int
	Classes          []RegistryClassAudit
}

// Registry is the read-only registry facade over one opened session's
// runtime store, optionally scoped to a declared family. The facade exposes
// ONLY read operations; the write methods of the internal registry surface
// are deliberately absent (compile-time boundary, AC-SDK-R7).
type Registry struct {
	reg    *registry.Registry
	famReg *registry.FamilyRegistry
	family string
}

// Registry opens the read-only registry surface over the session's runtime
// store. When family is non-empty, the returned registry is scoped to that
// declared family: out-of-scope class operations refuse ET-1 (F14-1-SCOPE)
// and an unknown family refuses ET-1 (F14-1-FAMILY).
func (s *Session) Registry(family string) (*Registry, error) {
	reg, err := registry.New(s.rt.Store())
	if err != nil {
		return nil, fmt.Errorf("sdk: registry: %w", err)
	}
	out := &Registry{reg: reg}
	if family != "" {
		fr, err := reg.Family(registry.Family(family))
		if err != nil {
			return nil, fmt.Errorf("sdk: registry family %s: %w", family, err)
		}
		out.famReg = fr
		out.family = family
	}
	return out, nil
}

// FamilyName discloses the family scope, or "" for the whole register.
func (r *Registry) FamilyName() string { return r.family }

// Scope discloses the family's declared class scope (whole-register
// registries have no narrowing scope).
func (r *Registry) Scope() []string {
	if r.famReg == nil {
		return nil
	}
	return append([]string(nil), r.famReg.Scope()...)
}

// reg returns the registry surface in force (family-scoped when declared).
func (r *Registry) surface() registry.RegistryView {
	if r.famReg != nil {
		return r.famReg
	}
	return r.reg
}

// posture discloses the governing register posture.
func (r *Registry) posture() (int, bool) {
	p := r.reg.Posture()
	return p.RegisterRevision, p.RegistryMode
}

// Enumerate lists one declared class's records with retirement disclosure
// and register posture. An undeclared class is refused (fail closed); a
// declared class with no records is a legitimate empty success.
func (r *Registry) Enumerate(class string) (RegistryListing, error) {
	listing, err := r.surface().Enumerate(class)
	if err != nil {
		return RegistryListing{}, fmt.Errorf("sdk: registry enumerate %s: %w", class, err)
	}
	rev, mode := r.posture()
	out := RegistryListing{RegisterRevision: rev, RegistryMode: mode}
	for _, rs := range listing.Refs {
		out.Entries = append(out.Entries, ListingEntry{
			Ref:          mirrorRef(rs.Ref),
			Retired:      rs.Retired,
			RetiredBy:    mirrorRef(rs.RetiredBy),
			TombstoneFor: mirrorRef(rs.TombstoneFor),
		})
	}
	return out, nil
}

// Search evaluates the declared search spec against the canonical
// state-bearing listing. Zero hits is a legitimate, deterministic empty
// success; an unknown State refuses ET-1.
func (r *Registry) Search(spec RegistrySearchSpec) ([]RegistrySearchHit, error) {
	hits, err := r.surface().Search(registry.SearchSpec{
		Class:   spec.Class,
		Pattern: spec.Pattern,
		State:   spec.State,
	})
	if err != nil {
		return nil, fmt.Errorf("sdk: registry search: %w", err)
	}
	out := make([]RegistrySearchHit, 0, len(hits))
	for _, h := range hits {
		out = append(out, RegistrySearchHit{
			Ref:          mirrorRef(h.Ref),
			Retired:      h.Retired,
			RetiredBy:    mirrorRef(h.RetiredBy),
			TombstoneFor: mirrorRef(h.TombstoneFor),
		})
	}
	return out, nil
}

// Query resolves one record reference to its current posture. An absent
// reference is an explicit ET-2 degradation, never success-shaped.
func (r *Registry) Query(class, id string) (RegistryQueryResult, error) {
	qr, err := r.surface().Query(store.RecordRef{Class: class, ID: id})
	if err != nil {
		return RegistryQueryResult{}, fmt.Errorf("sdk: registry query %s/%s: %w", class, id, err)
	}
	return RegistryQueryResult{
		Ref:          mirrorRef(qr.Ref),
		State:        string(qr.State),
		Tip:          mirrorRef(qr.Tip),
		RetiredBy:    mirrorRef(qr.RetiredBy),
		TombstoneFor: mirrorRef(qr.TombstoneFor),
		Document:     qr.Document,
	}, nil
}

// Resolve resolves one registry identifier (CLASS/ID or bare ID) to its
// authoritative target (RR-8). The SDK mirror carries the internal verdict
// model without exposing store semantics: internal refs are mirrored, the
// register revision is disclosed, and invalid identifiers refuse typed.
// An SDK result and the command surface report equivalent resolution
// outcomes (RRV-9/RRT-8).
func (r *Registry) Resolve(identifier string) (RegistryResolveResult, error) {
	res, err := r.surface().Resolve(identifier)
	if err != nil {
		return RegistryResolveResult{}, fmt.Errorf("sdk: registry resolve %s: %w", identifier, err)
	}
	out := RegistryResolveResult{
		Identifier:       res.Identifier,
		Verdict:          string(res.Verdict),
		RegisterRevision: res.RegisterRevision,
		Ref:              mirrorRef(res.Ref),
		State:            string(res.State),
		Current:          mirrorRef(res.Current),
		Superseded:       res.Superseded,
		RetiredBy:        mirrorRef(res.RetiredBy),
		TombstoneFor:     mirrorRef(res.TombstoneFor),
	}
	for _, c := range res.Candidates {
		out.Candidates = append(out.Candidates, mirrorRef(c))
	}
	for _, l := range res.Lineage {
		out.Lineage = append(out.Lineage, mirrorRef(l))
	}
	for _, d := range res.DerivedFrom {
		out.DerivedFrom = append(out.DerivedFrom, mirrorRef(d))
	}
	out.Document = res.Document
	return out, nil
}

// Validate evaluates one document's conformance conditions without any
// admission effect (error-less by construction: the report is the outcome).
func (r *Registry) Validate(document []byte) RegistryValidationReport {
	rep := r.surface().Validate(document)
	out := RegistryValidationReport{
		RegisterRevision: rep.RegisterRevision,
		Conformant:       rep.Conformant,
		Findings:         append([]string(nil), rep.Findings...),
	}
	for _, v := range rep.Violations {
		out.Violations = append(out.Violations, ValidationViolation{Rule: v.Rule, Field: v.Field, Detail: v.Detail})
	}
	return out
}

// Reconcile reconciles the register (or the family's declared classes) as a
// read-only conditions report.
func (r *Registry) Reconcile() (RegistryReconciliationReport, error) {
	rep, err := r.surface().Reconcile()
	if err != nil {
		return RegistryReconciliationReport{}, fmt.Errorf("sdk: registry reconcile: %w", err)
	}
	out := RegistryReconciliationReport{RegisterRevision: rep.RegisterRevision}
	for _, c := range rep.Classes {
		out.Classes = append(out.Classes, RegistryClassReconciliation{
			Class:      c.Class,
			Records:    c.Records,
			Tips:       c.Tips,
			Retired:    c.Retired,
			Tombstones: c.Tombstones,
			Findings:   append([]string(nil), c.Findings...),
		})
	}
	return out, nil
}

// Export produces the canonical-order read-only export of one declared
// class, with every record's document materialised and its lifecycle state
// disclosed. Tombstones are included (DEL-10 disclosure).
func (r *Registry) Export(class string) (RegistryExport, error) {
	exp, err := r.surface().Export(class)
	if err != nil {
		return RegistryExport{}, fmt.Errorf("sdk: registry export %s: %w", class, err)
	}
	out := RegistryExport{RegisterRevision: exp.RegisterRevision, Class: exp.Class}
	for _, rec := range exp.Records {
		out.Records = append(out.Records, RegistryExportRecord{
			Ref:      mirrorRef(rec.Ref),
			State:    rec.State,
			Document: rec.Document,
		})
	}
	return out, nil
}

// Audit discloses the whole-register posture: per-class record counts by
// lifecycle state, the governing register posture and the composed
// capabilities.
func (r *Registry) Audit() (RegistryAuditReport, error) {
	rep, err := r.surface().Audit()
	if err != nil {
		return RegistryAuditReport{}, fmt.Errorf("sdk: registry audit: %w", err)
	}
	out := RegistryAuditReport{
		RegisterRevision: rep.RegisterRevision,
		RegistryMode:     rep.RegistryMode,
		Capabilities:     mirrorCapabilities(rep.Capabilities),
		Records:          rep.Records,
		Active:           rep.Active,
		Retired:          rep.Retired,
		Tombstones:       rep.Tombstones,
	}
	for _, c := range rep.Classes {
		out.Classes = append(out.Classes, RegistryClassAudit{
			Class:      c.Class,
			Records:    c.Records,
			Active:     c.Active,
			Retired:    c.Retired,
			Tombstones: c.Tombstones,
		})
	}
	return out, nil
}
