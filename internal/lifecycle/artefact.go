package lifecycle

import (
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// Reference is the machinery-local typed reference: a {class, identifier}
// pair over the closed typed target set (INV-9-L6). References are
// deterministic, carry no locator and are never resolved at admission
// (A-1 posture — dangling references fail closed at machinery use, e.g.
// RIC-9-3 input assembly and the engine's grade-1 gate).
type Reference struct {
	Class      string
	Identifier string
}

// parseSubjectReference parses a Subject Reference string carriage into its
// {class, identifier} reference (INV-9-L6 typed-reference linkage). The
// string form is `<class>:<identifier>` — exactly one colon separating a
// non-empty class from a non-empty identifier that itself carries no colon.
// Malformed forms fail closed typed (FF-8).
func parseSubjectReference(s string) (Reference, error) {
	idx := strings.Index(s, ":")
	if idx <= 0 || idx == len(s)-1 {
		return Reference{}, store.ET1("admit", ff8, "Subject Reference",
			"subject reference is not the <class>:<identifier> typed-reference form (INV-9-L6): "+s)
	}
	rest := s[idx+1:]
	if strings.Contains(rest, ":") {
		return Reference{}, store.ET1("admit", ff8, "Subject Reference",
			"subject reference identifier carries a colon; the typed-reference form admits exactly one (INV-9-L6): "+s)
	}
	return Reference{Class: s[:idx], Identifier: rest}, nil
}

// renderSubjectReference renders a typed reference into its string carriage
// form (the inverse of parseSubjectReference).
func renderSubjectReference(r Reference) string {
	return r.Class + ":" + r.Identifier
}

// isDiscoveryExpression reports whether the identifier is a discovery
// expression form rather than an L1 identity (INV-9-L6 posture, mirroring
// the certified estate's discovery-expression refusal).
func isDiscoveryExpression(id string) bool {
	for _, r := range id {
		switch r {
		case '*', '?', '[', ']', '{', '}':
			return true
		}
	}
	return false
}

// Path is the Lifecycle Machinery Record persistence path over a provider
// (the provider is consumed through its declared surface, store.Store). The
// path adds the class admission policies (INV-9-L1; the admission posture in
// admission.go) as typed pre-admission stages attached to the canonical
// pipeline stage names; the certified pipeline itself is consumed unchanged
// inside the provider.
type Path struct {
	store            store.Store
	registerRevision int
}

// New constructs a Lifecycle Machinery Record persistence path over the
// given provider. The register revision must be sourced from the Canonical
// Contract Register (Revision 14), never invented; the path refuses any
// other construction.
func New(s store.Store, registerRevision int) (*Path, error) {
	if s == nil {
		return nil, store.ET1("new", "", "", "provider must not be nil")
	}
	if registerRevision <= 0 {
		return nil, store.ET1("new", "", "", "register revision must be sourced from the Canonical Contract Register")
	}
	return &Path{store: s, registerRevision: registerRevision}, nil
}

// Admit admits a new Lifecycle Machinery Record through the canonical
// admission sequence, with the class admission obligations attached to their
// fixed stages (first failure fails typed and loud):
//
//  1. Construct posture — INV-9-L1 identity well-formedness;
//  2. Validate posture, in order — the admission posture of admission.go
//     (PR-1..PR-6 carriage floor, A-5, INV-9-L2/L3 closed vocabularies with
//     kind consistency, INV-9-L6 typed-reference linkage, INV-9-L8
//     must-not-travel, INV-9-L9 absence guarantees);
//  3. the certified pipeline (inside the provider) — contract conformance,
//     arbitration (duplicate/collision discipline, ET-1) and the Layer-A
//     authority-trust gate, consumed unchanged;
//  4. Coerce posture — output-integrity byte-identity.
//
// Any failure is fail closed: nothing is admitted and nothing persists.
func (p *Path) Admit(a gen.Lifecycle) (store.RecordRef, error) {
	// Construct posture — INV-9-L1 (structural, on the candidate as received).
	if err := checkIdentity(a); err != nil {
		return store.RecordRef{}, err
	}
	// Validate posture — the class admission posture, in binding order.
	if err := validatePosture(a); err != nil {
		return store.RecordRef{}, err
	}
	// The certified pipeline consumes the rendered envelope.
	committed, err := p.persist(a)
	if err != nil {
		return store.RecordRef{}, err
	}
	// Coerce posture — output-integrity byte-identity: the durable record,
	// re-read through the certified persistence path, must be byte-identical
	// to the committed document.
	reread, err := p.store.Retrieve(store.RecordRef{Class: ClassLifecycle, ID: a.Id})
	if err != nil {
		return store.RecordRef{}, err
	}
	if err := roundTrip(committed, reread); err != nil {
		return store.RecordRef{}, err
	}
	return store.RecordRef{Class: ClassLifecycle, ID: a.Id}, nil
}

// Retrieve resolves a persisted Lifecycle Machinery Record by record identity
// and decodes it into the generated contract type. Absence is ET-2 explicit
// degradation; a stored record that fails contract validation is ET-1 and is
// never returned (provider discipline).
func (p *Path) Retrieve(id string) (gen.Lifecycle, error) {
	data, err := p.store.Retrieve(store.RecordRef{Class: ClassLifecycle, ID: id})
	if err != nil {
		return gen.Lifecycle{}, err
	}
	return decodeEnvelope(data)
}

// Exists reports whether a Lifecycle Machinery Record is present, without
// validation (presence is a resolution concern, not a conformance concern).
func (p *Path) Exists(id string) (bool, error) {
	return p.store.Exists(store.RecordRef{Class: ClassLifecycle, ID: id})
}

// Enumerate lists the persisted Lifecycle Machinery Records in the canonical
// enumeration order (the certified Scoped Read-Path Enumeration posture,
// ECOS-F:6). Read-only; a class with no persisted records yields an empty
// set. Additive accessor (CR-9 delta register): consumes the provider's
// declared enumeration surface, never widens it.
func (p *Path) Enumerate() ([]gen.Lifecycle, error) {
	refs, err := p.store.Enumerate(ClassLifecycle)
	if err != nil {
		return nil, err
	}
	out := make([]gen.Lifecycle, 0, len(refs))
	for _, r := range refs {
		rec, err := p.Retrieve(r.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

func (p *Path) persist(a gen.Lifecycle) ([]byte, error) {
	wire, err := toWire(a)
	if err != nil {
		return nil, err
	}
	data, err := renderEnvelope(wire, p.registerRevision)
	if err != nil {
		return nil, err
	}
	if _, err := p.store.Persist(data); err != nil {
		return nil, err
	}
	return data, nil
}

// wireRef is the wire form of a deterministic typed reference: exactly the
// {target_class, identifier} mapping — the optional additive layers are
// never rendered (INV-9-L6: no persisted locator).
type wireRef struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
}

// wireLifecycle is the wire form of the envelope object. It mirrors the
// generated Lifecycle type except for the two reference-carrying surfaces —
// Subject Reference (a typed-reference mapping on the wire, a parsed string
// carriage in the generated type) and Derived From (rendered as exact
// {target_class, identifier} mappings). The conversion is mandatory: the
// class contract validates Subject Reference as a typed-reference mapping
// node (CR-9 delta register: Subject Reference wire-form decision).
type wireLifecycle struct {
	Id                      string         `yaml:"Id"`
	Namespace               string         `yaml:"Namespace"`
	Name                    string         `yaml:"Name"`
	Version                 string         `yaml:"Version"`
	RecordKind              string         `yaml:"Record Kind"`
	LifecycleState          string         `yaml:"Lifecycle State"`
	SubjectReference        wireRef        `yaml:"Subject Reference"`
	RequestedScope          map[string]any `yaml:"Requested Scope"`
	LifecyclePayload        map[string]any `yaml:"Lifecycle Payload"`
	IssuanceSequence        string         `yaml:"Issuance Sequence"`
	RecordedAt              string         `yaml:"Recorded At"`
	GovernanceRoutingRecord map[string]any `yaml:"Governance Routing Record"`
	Authority               string         `yaml:"Authority"`
	Provenance              map[string]any `yaml:"Provenance"`
	DerivedFrom             []wireRef      `yaml:"Derived From"`
	Metadata                map[string]any `yaml:"Metadata"`
}

// toWire converts the generated candidate into its wire form: the subject
// reference string carriage is parsed into the typed-reference mapping
// (INV-9-L6; malformed forms fail closed typed) and the lineage references
// are rendered as exact reference mappings without locators.
func toWire(a gen.Lifecycle) (wireLifecycle, error) {
	subject, err := parseSubjectReference(a.SubjectReference)
	if err != nil {
		return wireLifecycle{}, err
	}
	derived := make([]wireRef, 0, len(a.DerivedFrom))
	for _, r := range a.DerivedFrom {
		if r.TargetClass == "" || r.Identifier == "" {
			return wireLifecycle{}, store.ET1("render", ff8, "Derived From",
				"lineage reference is not a typed reference over an L1 identity (INV-9-L6)")
		}
		if r.Locator != nil {
			return wireLifecycle{}, store.ET1("render", ff8, "Derived From",
				"lineage reference carries a persisted locator (INV-9-L6)")
		}
		derived = append(derived, wireRef{TargetClass: r.TargetClass, Identifier: r.Identifier})
	}
	if a.Metadata == nil {
		a.Metadata = map[string]any{}
	}
	return wireLifecycle{
		Id:                      a.Id,
		Namespace:               a.Namespace,
		Name:                    a.Name,
		Version:                 a.Version,
		RecordKind:              a.RecordKind,
		LifecycleState:          a.LifecycleState,
		SubjectReference:        wireRef{TargetClass: subject.Class, Identifier: subject.Identifier},
		RequestedScope:          a.RequestedScope,
		LifecyclePayload:        a.LifecyclePayload,
		IssuanceSequence:        a.IssuanceSequence,
		RecordedAt:              a.RecordedAt,
		GovernanceRoutingRecord: a.GovernanceRoutingRecord,
		Authority:               a.Authority,
		Provenance:              a.Provenance,
		DerivedFrom:             derived,
		Metadata:                a.Metadata,
	}, nil
}

// fromWire converts the wire form back into the generated contract type: the
// subject-reference mapping is rendered into the string carriage.
func fromWire(w wireLifecycle) gen.Lifecycle {
	derived := make([]gen.RecordReference, 0, len(w.DerivedFrom))
	for _, r := range w.DerivedFrom {
		derived = append(derived, gen.RecordReference{TargetClass: r.TargetClass, Identifier: r.Identifier})
	}
	return gen.Lifecycle{
		Id:                      w.Id,
		Namespace:               w.Namespace,
		Name:                    w.Name,
		Version:                 w.Version,
		RecordKind:              w.RecordKind,
		LifecycleState:          w.LifecycleState,
		SubjectReference:        w.SubjectReference.TargetClass + ":" + w.SubjectReference.Identifier,
		RequestedScope:          w.RequestedScope,
		LifecyclePayload:        w.LifecyclePayload,
		IssuanceSequence:        w.IssuanceSequence,
		RecordedAt:              w.RecordedAt,
		GovernanceRoutingRecord: w.GovernanceRoutingRecord,
		Authority:               w.Authority,
		Provenance:              w.Provenance,
		DerivedFrom:             derived,
		Metadata:                w.Metadata,
	}
}

// envelopeDocument is the canonical interchange envelope. Field order is
// canonical: revision, type, object. Envelope keys are closed (ADR-0140).
type envelopeDocument struct {
	Revision int           `yaml:"revision"`
	Type     string        `yaml:"type"`
	Object   wireLifecycle `yaml:"object"`
}

// renderEnvelope renders the record into a canonical contract-envelope
// document for admission through the provider's validated path.
func renderEnvelope(w wireLifecycle, revision int) ([]byte, error) {
	data, err := yaml.Marshal(envelopeDocument{Revision: revision, Type: ClassLifecycle, Object: w})
	if err != nil {
		return nil, store.ET1("render", "", "", "render lifecycle envelope: "+err.Error())
	}
	return data, nil
}

// decodeEnvelope decodes a validated persisted document into the generated
// contract type. The document has already passed contract validation at
// retrieval (provider); decoding is mechanical. Malformed structure and
// non-lifecycle payloads are ET-1.
func decodeEnvelope(data []byte) (gen.Lifecycle, error) {
	var env envelopeDocument
	if err := yaml.Unmarshal(data, &env); err != nil {
		return gen.Lifecycle{}, store.ET1("decode", "", "", "stored record is not decodable: "+err.Error())
	}
	if env.Type != ClassLifecycle {
		return gen.Lifecycle{}, store.ET1("decode", "", "type", "stored record is not a Lifecycle Machinery Record: "+env.Type)
	}
	return fromWire(env.Object), nil
}
