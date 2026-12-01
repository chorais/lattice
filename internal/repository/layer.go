// Package repository implements the additive repository-capability layer of
// ECOS-F:11 (Advanced Repository Capabilities), realised under
// AUTHORITY-ECOS-F-11-3-COMMISSION-01.
//
// Layering (SSI-1): the layer composes over the certified store surface
// (internal/store) and adds no provider behaviour. The store remains the
// primary truth path and is always reachable through Store() (GE-10). The
// certified Store seam is consumed, never redefined (CC-11-1): no Store
// interface method, provider behaviour or SQL schema is modified by this
// package. All new semantics are realised here, additively.
//
// Exhaustive-surface posture (OC-0 / AUP-8): the layer exposes the complete
// repository operation surface as ratified — Update (supersession, UPS),
// Retirement (tombstone, DEL), General Enumeration (GE), Indexing (IDX,
// derived artefact only) and Pagination (PAG) — and refuses everything
// outside it. Marker-carrying documents are refused at raw admission
// (F11-DEL-CARRIER): retirement enters the repository only through Retire.
//
// Rule labels: every refusal carries an explicit F11-* violation rule
// (RM-9: independently typed from the E-* contract-validation namespace) so
// that evidence classes remain separable (PB-11 lineage) and refusal causes
// are determinable without parsing free text.
//
// Retirement-marker convention (path-layer convention, AQ-1 precedent): a
// tombstone is an admitted record of a carrier class whose Metadata mapping
// carries the typed marker key "repository-retirement" with scalar fields
// {target_class, target_id}. The marker carries no trust, governance or
// authority content (INV-8-8 lineage) — it names a target, nothing more.
// Retirement semantics are layer doctrine, not store semantics.
//
// Completion ≠ milestone: realisation of this package discharges the F:11
// realisation checklist only. M-11 ("The Repository Is Manageable") remains
// UNACHIEVED pending the ratified verification → certification → validation
// sequence (Implemented ≠ Validated).
package repository

import (
	"fmt"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Violation-rule labels for the F:11 repository surface (RM-9: typed
// independently of the E-* contract-namespace rules).
const (
	// RuleRegistryRevision: document revision ≠ register revision in force
	// (RM-1), enforced in Registry Mode.
	RuleRegistryRevision = "F11-RM-REVISION"
	// RuleRegistryClass: record class not declared in the canonical contract
	// register (RM-2), enforced in Registry Mode.
	RuleRegistryClass = "F11-RM-CLASS"
	// RuleUpdateBinding: update binding absent, plural or malformed (UPS-1,
	// UPS-9: classes without the declared binding field cannot bind).
	RuleUpdateBinding = "F11-UPS-BINDING"
	// RuleUpdateClass: supersession across contract classes (UPS-2 posture).
	RuleUpdateClass = "F11-UPS-CLASS"
	// RuleUpdateCompeting: predecessor already superseded (UPS-8, INV-11-2:
	// chains advance at the tip only).
	RuleUpdateCompeting = "F11-UPS-COMPETING"
	// RuleUpdateConflict: two or more stored records claim the same
	// predecessor — raw-surface corruption detected on the read path,
	// fail closed (INV-11-2).
	RuleUpdateConflict = "F11-UPS-CONFLICT"
	// RuleRetireCarrier: document carries the retirement marker outside the
	// Retire path (OC-0 exhaustive posture; DEL-7 carrier discipline).
	RuleRetireCarrier = "F11-DEL-CARRIER"
	// RuleRetireBinding: retirement binding absent, malformed, or a
	// retirement record attempts supersession (DEL-1).
	RuleRetireBinding = "F11-DEL-BINDING"
	// RuleRetireTerminal: predecessor chain retired; retirement is terminal
	// and cannot be superseded (DEL-3, INV-11-3).
	RuleRetireTerminal = "F11-DEL-TERMINAL"
	// RuleRetireConflict: multiple retirement records bind the same chain
	// identity — raw-surface corruption detected on the read path, fail
	// closed (INV-11-3).
	RuleRetireConflict = "F11-DEL-CONFLICT"
	// RuleIndexDivergence: derived index digest diverges from primary
	// repository truth (IDX-2 fail-closed divergence handling).
	RuleIndexDivergence = "F11-IDX-DIVERGENCE"
	// RulePageCursor: pagination cursor malformed, unsafe, or out of the
	// page scope (PAG-5).
	RulePageCursor = "F11-PAG-CURSOR"
	// RulePageSize: page size outside the declared discipline (PAG-7).
	RulePageSize = "F11-PAG-SIZE"
	// RulePageScope: pagination scope invalid or undeclared (PAG-8).
	RulePageScope = "F11-PAG-SCOPE"
)

// Retirement-marker and binding conventions (path-layer conventions, not
// contract semantics; see package documentation).
const (
	retirementMarkerKey = "repository-retirement"
	metadataField       = "Metadata"
	supersedesField     = "Supersedes"
	targetClassField    = "target_class"
	targetIDField       = "target_id"
	referenceIDField    = "identifier"

	// DefaultMaxPageSize is the default upper bound of the page-size
	// discipline (PAG-7). Overridable with WithMaxPageSize.
	DefaultMaxPageSize = 256
)

// Layer operation names used in classified errors.
const (
	opPersist    = "persist"
	opUpdate     = "update"
	opRetire     = "retire"
	opEnumerate  = "enumerate"
	opCurrent    = "current"
	opPage       = "page"
	opIndex      = "index"
	opRepository = "repository"
)

// Option configures the repository layer.
type Option func(*options)

type options struct {
	registryMode bool
	maxPageSize  int
}

// WithRegistryMode enables Registry Mode (D-2 RM-1..RM-12): admission is
// additionally gated on register-revision conformance (RM-1) and declared
// class membership (RM-2) before any admission effect (INV-11-5). Registry
// posture constrains; it never empowers (RM-5) and never mutates the
// register (RM-12).
func WithRegistryMode() Option {
	return func(o *options) { o.registryMode = true }
}

// WithMaxPageSize overrides the page-size upper bound (PAG-7). The bound
// must remain positive.
func WithMaxPageSize(n int) Option {
	return func(o *options) { o.maxPageSize = n }
}

// Layer is the additive repository-capability layer over a certified store.
// It is safe for concurrent use only insofar as the underlying store is;
// the layer itself holds no mutable state (single-node posture, SI-1).
type Layer struct {
	st               store.Store
	registerRevision int
	registryMode     bool
	maxPageSize      int
	declaredClasses  map[string]struct{}
}

// New constructs a repository layer over st. The register revision is a
// governing input sourced from the canonical contract register — never
// invented (RM-3) — and must be positive.
func New(st store.Store, registerRevision int, opts ...Option) (*Layer, error) {
	if st == nil {
		return nil, store.ET1(opRepository, "", "store", "repository layer requires a certified store surface")
	}
	if registerRevision <= 0 {
		return nil, store.ET1(opRepository, RuleRegistryRevision, "registerRevision",
			fmt.Sprintf("register revision must be positive and sourced from the canonical contract register (RM-3); got %d", registerRevision))
	}
	o := &options{maxPageSize: DefaultMaxPageSize}
	for _, opt := range opts {
		opt(o)
	}
	if o.maxPageSize <= 0 {
		return nil, store.ET1(opRepository, RulePageSize, "maxPageSize",
			fmt.Sprintf("page-size bound must be positive; got %d", o.maxPageSize))
	}
	declared := make(map[string]struct{})
	for _, class := range gen.ContractClassIDs() {
		declared[class] = struct{}{}
	}
	return &Layer{
		st:               st,
		registerRevision: registerRevision,
		registryMode:     o.registryMode,
		maxPageSize:      o.maxPageSize,
		declaredClasses:  declared,
	}, nil
}

// Store exposes the underlying certified store. The primary truth path is
// always available un-indexed and un-gated (GE-10).
func (l *Layer) Store() store.Store { return l.st }

// Capabilities reports the composed capability declaration: the store's
// declaration with the layer's additive capabilities re-declared on top
// (IA-01 §14: declared, never implied). General enumeration composes over
// the certified per-class surface (GE-11); the repository index and
// registry posture are layer-owned (IDX-9, RM-4).
func (l *Layer) Capabilities() store.Capabilities {
	c := l.st.Capabilities()
	c.SupportsGeneralEnumeration = true
	c.SupportsRepositoryIndex = true
	c.SupportsRegistryMode = l.registryMode
	return c
}

// Posture discloses the governing register posture (RM-11): the register
// revision in force and whether Registry Mode constrains admission.
func (l *Layer) Posture() Posture {
	return Posture{RegisterRevision: l.registerRevision, RegistryMode: l.registryMode}
}

// Persist admits a document through the layer's raw-admission path. In
// Registry Mode the registry gates run before any admission effect
// (INV-11-5: a refused admission leaves the estate byte-identical). Documents
// carrying the retirement marker are refused: retirement enters the
// repository only through Retire (OC-0 exhaustive posture).
func (l *Layer) Persist(document []byte) (store.RecordRef, error) {
	if err := l.registryGate(document); err != nil {
		return store.RecordRef{}, err
	}
	if _, marked, err := retirementMarkerOf(document, opPersist); err != nil {
		return store.RecordRef{}, err
	} else if marked {
		return store.RecordRef{}, store.ET1(opPersist, RuleRetireCarrier, metadataField,
			"documents carrying the "+retirementMarkerKey+" marker are refused at raw admission; retirement is performed through Retire")
	}
	return l.st.Persist(document)
}

// Update admits a successor record that supersedes exactly one same-class
// predecessor by the declared binding field (UPS-1). Update is
// provenance-monotonic supersession, never in-place mutation: the successor
// is admitted as a new record and the predecessor's history is retained
// (UPS-2). Chains advance at the tip only (UPS-8, INV-11-2). Retirement is
// terminal: a retired chain cannot be superseded (DEL-3, INV-11-3).
func (l *Layer) Update(document []byte) (store.RecordRef, error) {
	env, err := store.ParseEnvelope(document)
	if err != nil {
		return store.RecordRef{}, err
	}
	successor := store.RecordRef{Class: env.Type, ID: env.ObjectID}

	// Binding discipline (UPS-1, UPS-9): the successor must name exactly one
	// same-class predecessor through the declared binding field.
	sups, err := supersedesRefs(document, opUpdate, RuleUpdateBinding)
	if err != nil {
		return store.RecordRef{}, err
	}
	if len(sups) == 0 {
		return store.RecordRef{}, store.ET1(opUpdate, RuleUpdateBinding, supersedesField,
			"update requires exactly one Supersedes binding naming a same-class predecessor; record carries no binding")
	}
	if len(sups) != 1 {
		return store.RecordRef{}, store.ET1(opUpdate, RuleUpdateBinding, supersedesField,
			fmt.Sprintf("update requires exactly one Supersedes binding; found %d", len(sups)))
	}
	prior := sups[0]
	if prior.Class != successor.Class {
		return store.RecordRef{}, store.ET1(opUpdate, RuleUpdateClass, supersedesField,
			fmt.Sprintf("supersession must remain within one contract class; successor %s binds %s", successor.String(), prior.String()))
	}

	// A successor may not simultaneously be a retirement record (DEL-7).
	if _, marked, err := retirementMarkerOf(document, opUpdate); err != nil {
		return store.RecordRef{}, err
	} else if marked {
		return store.RecordRef{}, store.ET1(opUpdate, RuleRetireCarrier, metadataField,
			"a successor must not carry the "+retirementMarkerKey+" marker; retirement and supersession are distinct records")
	}

	// Registry gates precede any admission effect (INV-11-5).
	if err := l.registryGate(document); err != nil {
		return store.RecordRef{}, err
	}

	// The predecessor must be present (UPS-3). Absence is ET-2 degradation,
	// propagated unchanged: never success-shaped.
	if _, err := l.st.Retrieve(prior); err != nil {
		return store.RecordRef{}, err
	}

	// One resolved-graph scan discharges both read-path invariants:
	// retirement is terminal (DEL-3, INV-11-3) and chains advance at the
	// tip only (UPS-8, INV-11-2).
	g, err := l.graph()
	if err != nil {
		return store.RecordRef{}, err
	}
	if tombstone, retired, err := g.retiredBy(prior); err != nil {
		return store.RecordRef{}, err
	} else if retired {
		return store.RecordRef{}, store.ET1(opUpdate, RuleRetireTerminal, supersedesField,
			fmt.Sprintf("predecessor chain is retired by %s; retirement is terminal", tombstone.String()))
	}
	if len(g.successors[prior]) > 0 {
		return store.RecordRef{}, store.ET1(opUpdate, RuleUpdateCompeting, supersedesField,
			fmt.Sprintf("predecessor %s is already superseded; update the current tip of the chain", prior.String()))
	}

	return l.Persist(document)
}

// Retire admits a tombstone: a record of a carrier class whose Metadata
// carries the typed retirement marker naming the retired target (DEL-1).
// Retirement is per-identity: a tombstone naming any member of a chain
// retires the whole chain (DEL-4). The tombstone must not supersede its
// target — retirement and supersession are distinct records. The target
// must be present (DEL-2) and not already retired (DEL-2, INV-11-3:
// retirement is terminal and idempotent-absent on retry).
func (l *Layer) Retire(document []byte) (store.RecordRef, error) {
	if _, err := store.ParseEnvelope(document); err != nil {
		return store.RecordRef{}, err
	}
	target, marked, err := retirementMarkerOf(document, opRetire)
	if err != nil {
		return store.RecordRef{}, err
	}
	if !marked {
		return store.RecordRef{}, store.ET1(opRetire, RuleRetireBinding, metadataField,
			"retirement record must carry the "+retirementMarkerKey+" marker naming its target (DEL-1)")
	}
	if sups, err := supersedesRefs(document, opRetire, RuleRetireBinding); err != nil {
		return store.RecordRef{}, err
	} else if len(sups) > 0 {
		return store.RecordRef{}, store.ET1(opRetire, RuleRetireBinding, supersedesField,
			"a retirement record must not supersede; retirement and supersession are distinct records")
	}

	// Registry gates precede any admission effect (INV-11-5).
	if err := l.registryGate(document); err != nil {
		return store.RecordRef{}, err
	}

	// The target must be present (DEL-2). Absence is ET-2 degradation.
	targetDoc, err := l.st.Retrieve(target)
	if err != nil {
		return store.RecordRef{}, err
	}
	// A retirement record cannot itself be the target of retirement.
	if _, targetMarked, err := retirementMarkerOf(targetDoc, opRetire); err != nil {
		return store.RecordRef{}, err
	} else if targetMarked {
		return store.RecordRef{}, store.ET1(opRetire, RuleRetireBinding, metadataField,
			"retirement target must not itself be a retirement record")
	}

	// Retirement is terminal (DEL-2, INV-11-3): an already-retired chain is
	// idempotent-absent, never success-shaped.
	if _, retired, err := l.chainRetirement(target); err != nil {
		return store.RecordRef{}, err
	} else if retired {
		return store.RecordRef{}, store.ET2(opRetire,
			fmt.Sprintf("target %s is already retired; retirement is terminal", target.String()))
	}

	// The tombstone is admitted on the certified store path. Raw admission
	// refuses markers (F11-DEL-CARRIER); Retire is the sole carrier path.
	return l.st.Persist(document)
}

// registryGate applies Registry Mode admission gates (RM-1, RM-2) before
// any admission effect (INV-11-5). Outside Registry Mode the raw certified
// admission posture applies unchanged (RM-4: raw admission performs no
// register gating).
func (l *Layer) registryGate(document []byte) error {
	if !l.registryMode {
		return nil
	}
	env, err := store.ParseEnvelope(document)
	if err != nil {
		return err
	}
	if _, declared := l.declaredClasses[env.Type]; !declared {
		return store.ET1(opPersist, RuleRegistryClass, "type",
			"record class is not declared in the canonical contract register: "+env.Type)
	}
	if env.Revision != l.registerRevision {
		return store.ET1(opPersist, RuleRegistryRevision, "revision",
			fmt.Sprintf("document revision %d does not match the register revision in force (%d) (RM-1)", env.Revision, l.registerRevision))
	}
	return nil
}

// chainRetirement resolves whether the chain identity containing ref has
// been retired, returning the retiring tombstone reference when it has
// (DEL-4: retirement binds the identity, not the record).
func (l *Layer) chainRetirement(ref store.RecordRef) (store.RecordRef, bool, error) {
	g, err := l.graph()
	if err != nil {
		return store.RecordRef{}, false, err
	}
	return g.retiredBy(ref)
}
