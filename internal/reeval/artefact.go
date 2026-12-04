package reeval

import (
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// Path is the Re-Evaluation Record persistence path over a provider (the
// provider is consumed through its declared surface, store.Store). The path
// adds the class admission policies (INV-9-1; the admission posture in
// admission.go) as typed pre-admission stages attached to the canonical
// pipeline stage names; the certified pipeline itself is consumed unchanged
// inside the provider.
type Path struct {
	store            store.Store
	registerRevision int
}

// New constructs a Re-Evaluation Record persistence path over the given
// provider. The register revision must be sourced from the Canonical
// Contract Register (Revision 17), never invented; the path refuses any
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

// Admit admits a new Re-Evaluation Record through the canonical admission
// sequence, with the class admission obligations attached to their fixed
// stages (first failure fails typed and loud):
//
//  1. Construct posture — INV-9-1 identity well-formedness;
//  2. Validate posture, in order — the admission posture of admission.go
//     (PR-1..PR-6 carriage floor, A-5, INV-9-15/INV-9-2 references,
//     INV-9-12 closed outcome space, REQ-9-08 replay carriage, INV-9-13,
//     INV-9-14);
//  3. the certified pipeline (inside the provider) — contract conformance,
//     arbitration (duplicate/collision discipline, ET-1, certified
//     classification) and the Layer-A authority-trust gate, consumed
//     unchanged;
//  4. Coerce posture — output-integrity byte-identity and digest
//     verifiability against the coerced record (INV-9-9 comparison anchor).
//
// Any failure is fail closed: nothing is admitted and nothing persists.
func (p *Path) Admit(a gen.Reeval) (store.RecordRef, error) {
	// Construct posture — INV-9-1 (structural, on the candidate as received).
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
	reread, err := p.store.Retrieve(store.RecordRef{Class: ClassReeval, ID: a.Id})
	if err != nil {
		return store.RecordRef{}, err
	}
	if err := roundTrip(committed, reread); err != nil {
		return store.RecordRef{}, err
	}
	// Coerce posture — digest verifiability (INV-9-9 comparison anchor).
	if err := verifyDigests(a); err != nil {
		return store.RecordRef{}, err
	}
	return store.RecordRef{Class: ClassReeval, ID: a.Id}, nil
}

// Retrieve resolves a persisted Re-Evaluation Record by record identity and
// decodes it into the generated contract type. Absence is ET-2 explicit
// degradation; a stored record that fails contract validation is ET-1 and is
// never returned (provider discipline).
func (p *Path) Retrieve(id string) (gen.Reeval, error) {
	data, err := p.store.Retrieve(store.RecordRef{Class: ClassReeval, ID: id})
	if err != nil {
		return gen.Reeval{}, err
	}
	return decodeEnvelope(data)
}

// Exists reports whether a Re-Evaluation Record is present, without
// validation (presence is a resolution concern, not a conformance concern).
func (p *Path) Exists(id string) (bool, error) {
	return p.store.Exists(store.RecordRef{Class: ClassReeval, ID: id})
}

// Enumerate lists the persisted Re-Evaluation Records in the canonical
// enumeration order (the certified Scoped Read-Path Enumeration posture,
// ECOS-F:6). Read-only; a class with no persisted records yields an empty
// set. Additive accessor (CR-9 delta register): consumes the provider's
// declared enumeration surface, never widens it.
func (p *Path) Enumerate() ([]gen.Reeval, error) {
	refs, err := p.store.Enumerate(ClassReeval)
	if err != nil {
		return nil, err
	}
	out := make([]gen.Reeval, 0, len(refs))
	for _, r := range refs {
		rec, err := p.Retrieve(r.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

func (p *Path) persist(a gen.Reeval) ([]byte, error) {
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
// never rendered (INV-9-15: no persisted locator).
type wireRef struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
}

// wireReeval is the wire form of the envelope object. It mirrors the
// generated Reeval type except for the two reference-carrying surfaces —
// Trigger Origin (a RecordReference mapping on the wire, a parsed string
// carriage in the generated type) and Pinned Inputs (rendered as exact
// {target_class, identifier} mappings). The conversion is mandatory: the
// class contract validates Trigger Origin as a RecordReference mapping node
// (CR-9 delta register: Trigger Origin string-form decision).
type wireReeval struct {
	Id                        string                `yaml:"Id"`
	Namespace                 string                `yaml:"Namespace"`
	Name                      string                `yaml:"Name"`
	Version                   string                `yaml:"Version"`
	TriggerOrigin             wireRef               `yaml:"Trigger Origin"`
	PinnedInputs              []wireRef             `yaml:"Pinned Inputs"`
	RequestedScope            map[string]any        `yaml:"Requested Scope"`
	OutcomeClass              string                `yaml:"Outcome Class"`
	EvaluationBasis           map[string]any        `yaml:"Evaluation Basis"`
	GovernanceRoutingRecord   map[string]any        `yaml:"Governance Routing Record"`
	ReplayContext             map[string]any        `yaml:"Replay Context"`
	CanonicalEvaluationDigest string                `yaml:"Canonical Evaluation Digest"`
	Authority                 string                `yaml:"Authority"`
	Provenance                map[string]any        `yaml:"Provenance"`
	Supersedes                []gen.RecordReference `yaml:"Supersedes"`
	DerivedFrom               []gen.RecordReference `yaml:"Derived From"`
	Metadata                  map[string]any        `yaml:"Metadata"`
}

// toWire converts the generated candidate into its wire form: the trigger
// origin string carriage is parsed into the {target_class, identifier}
// mapping (INV-9-15 typed-reference linkage; malformed forms fail closed
// typed) and the pinned inputs are rendered as exact reference mappings.
func toWire(a gen.Reeval) (wireReeval, error) {
	trigger, err := parseTriggerOrigin(a.TriggerOrigin)
	if err != nil {
		return wireReeval{}, err
	}
	pinned := make([]wireRef, 0, len(a.PinnedInputs))
	for _, r := range a.PinnedInputs {
		if r.TargetClass == "" || r.Identifier == "" {
			return wireReeval{}, store.ET1("render", ff8, "Pinned Inputs",
				"pinned input is not a typed reference over an L1 identity (INV-9-15)")
		}
		if r.Locator != nil {
			return wireReeval{}, store.ET1("render", ff8, "Pinned Inputs",
				"pinned input carries a persisted locator (INV-9-15)")
		}
		pinned = append(pinned, wireRef{TargetClass: r.TargetClass, Identifier: r.Identifier})
	}
	if a.Metadata == nil {
		a.Metadata = map[string]any{}
	}
	return wireReeval{
		Id:                        a.Id,
		Namespace:                 a.Namespace,
		Name:                      a.Name,
		Version:                   a.Version,
		TriggerOrigin:             wireRef{TargetClass: trigger.Class, Identifier: trigger.Identifier},
		PinnedInputs:              pinned,
		RequestedScope:            a.RequestedScope,
		OutcomeClass:              a.OutcomeClass,
		EvaluationBasis:           a.EvaluationBasis,
		GovernanceRoutingRecord:   a.GovernanceRoutingRecord,
		ReplayContext:             a.ReplayContext,
		CanonicalEvaluationDigest: a.CanonicalEvaluationDigest,
		Authority:                 a.Authority,
		Provenance:                a.Provenance,
		Supersedes:                a.Supersedes,
		DerivedFrom:               a.DerivedFrom,
		Metadata:                  a.Metadata,
	}, nil
}

// fromWire converts the wire form back into the generated contract type:
// the trigger-origin mapping is rendered into the string carriage.
func fromWire(w wireReeval) gen.Reeval {
	pinned := make([]gen.RecordReference, 0, len(w.PinnedInputs))
	for _, r := range w.PinnedInputs {
		pinned = append(pinned, gen.RecordReference{TargetClass: r.TargetClass, Identifier: r.Identifier})
	}
	return gen.Reeval{
		Id:                        w.Id,
		Namespace:                 w.Namespace,
		Name:                      w.Name,
		Version:                   w.Version,
		TriggerOrigin:             w.TriggerOrigin.TargetClass + ":" + w.TriggerOrigin.Identifier,
		PinnedInputs:              pinned,
		RequestedScope:            w.RequestedScope,
		OutcomeClass:              w.OutcomeClass,
		EvaluationBasis:           w.EvaluationBasis,
		GovernanceRoutingRecord:   w.GovernanceRoutingRecord,
		ReplayContext:             w.ReplayContext,
		CanonicalEvaluationDigest: w.CanonicalEvaluationDigest,
		Authority:                 w.Authority,
		Provenance:                w.Provenance,
		Supersedes:                w.Supersedes,
		DerivedFrom:               w.DerivedFrom,
		Metadata:                  w.Metadata,
	}
}

// envelopeDocument is the canonical interchange envelope. Field order is
// canonical: revision, type, object. Envelope keys are closed (ADR-0140).
type envelopeDocument struct {
	Revision int        `yaml:"revision"`
	Type     string     `yaml:"type"`
	Object   wireReeval `yaml:"object"`
}

// renderEnvelope renders the record into a canonical contract-envelope
// document for admission through the provider's validated path.
func renderEnvelope(w wireReeval, revision int) ([]byte, error) {
	data, err := yaml.Marshal(envelopeDocument{Revision: revision, Type: ClassReeval, Object: w})
	if err != nil {
		return nil, store.ET1("render", "", "", "render reeval envelope: "+err.Error())
	}
	return data, nil
}

// decodeEnvelope decodes a validated persisted document into the generated
// contract type. The document has already passed contract validation at
// retrieval (provider); decoding is mechanical. Malformed structure and
// non-reeval payloads are ET-1.
func decodeEnvelope(data []byte) (gen.Reeval, error) {
	var env envelopeDocument
	if err := yaml.Unmarshal(data, &env); err != nil {
		return gen.Reeval{}, store.ET1("decode", "", "", "stored record is not decodable: "+err.Error())
	}
	if env.Type != ClassReeval {
		return gen.Reeval{}, store.ET1("decode", "", "type", "stored record is not a Re-Evaluation Record: "+env.Type)
	}
	return fromWire(env.Object), nil
}
