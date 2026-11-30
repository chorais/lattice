// Package understanding realises the Understanding Artefact record class
// (ECOS-UNDERSTANDING) upon the certified Registry Architecture estate —
// AUTHORITY-ECOS-F-8-9-COMMISSION-01 (UUC-1..UUC-5 / REAL-1..REAL-5).
//
// Layering (ADR-0140 D-5 discipline; the assertion-path precedent):
//
//	contract layer (internal/contract/gen) — the only conformance authority;
//	                                       the generated Understanding type
//	provider layer  (internal/store)       — storage and the ET-1/ET-2
//	                                       error taxonomy; the certified
//	                                       admission pipeline
//	                                       (Construct → Ingest → Validate →
//	                                       Arbitrate → Coerce, ADR-0154 D-2)
//	                                               is consumed unchanged
//	seam layer      (internal/registryseam)— designation resolution; FF-4
//	                                       typed failures; consumed, never
//	                                       widened
//	path layer      (this package)         — the Understanding Artefact
//	                                       lifecycle: identity admission
//	                                       (V-1..V-9, F-1..F-12), provenance
//	                                       carriage (PR-1..PR-6, CR-5,
//	                                       FF-9), Layer-B trust consumption
//	                                       (four-phase, FF-10), deterministic
//	                                       replay (RP-1..RP-6, P-1..P-4,
//	                                       FM-1..FM-5), the Engram boundary
//	                                       (B-1..B-5, IP/IX/BV/EC), the
//	                                       provider framework (REAL-5) and
//	                                       behavioural evidence production
//	                                       (E-1..E-5, EB-1..EB-8)
//
// Authority discipline (binding throughout):
//
//	the accepted ECOS-F:8 specification corpus is consumed closed and
//	governing (SP-1..SP-7, V-1..V-9, PR-1..PR-6, CS-1..CS-10, RP-1..RP-6,
//	FM-1..FM-5, B-1..B-5, IP-1..IP-6, IX-1..IX-8, BV-1..BV-12,
//	INV-8-1..INV-8-29) — nothing here redefines Understanding, replay,
//	trust, provenance, the Registry Seam or the boundary doctrine;
//	trust is evaluated, never carried: no trust state is persisted, no
//	trust value travels with the artefact, no trust value enters
//	provenance, no trust value survives evaluation (ADR-0157);
//	carried provenance ≠ trusted provenance: the provenance block is
//	consumed read-only and extends only (CR-5; INV-8-7/8-10);
//	resolution occurs exclusively through the Registry Seam under RG-1;
//	no persisted locator exists; ambiguity cannot resolve; FF-4 is the
//	only reachable resolution failure class;
//	every failure is typed, fail closed, conditions-never-records; denials
//	persist nothing (INV-8-13);
//	records enter exclusively via the certified admission pipeline
//	(INV-8-11); nothing persists outside it or on any failure path.
package understanding

import (
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// Path is the Understanding Artefact persistence path over a provider
// (the assertion-path pattern: the provider is consumed through its declared
// surface, store.Store). The path adds the class admission policies
// (V-1..V-9; F-1..F-12) as typed pre-admission stages attached to the
// canonical pipeline stage names; the certified pipeline itself is consumed
// unchanged inside the provider.
type Path struct {
	store            store.Store
	registerRevision int
}

// New constructs an Understanding Artefact persistence path over the given
// provider. The register revision must be sourced from the Canonical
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

// Admit admits a new Understanding Artefact through the canonical admission
// sequence, with the class admission obligations attached to their fixed
// stages (:8:1 D-4 §3; :8:3 D-2 §3; first failure fails typed and loud):
//
//  1. Construct posture — V-1 identity well-formedness (F-1, FF-8);
//  2. Validate posture, in order — V-2 carriage floor (F-2 FF-9 / F-3
//     FF-3), V-3 reference well-formedness (F-4, FF-8), V-4 must-not-travel
//     (F-5, FF-9), V-5 absence guarantees (F-6, FF-8), V-6 lineage
//     obligation (F-8, FF-9), V-7 source completeness (F-9, FF-9), V-9
//     integrity-context presence (F-11, FF-9);
//  3. the certified pipeline (inside the provider) — contract conformance,
//     arbitration (F-7 duplicate/collision, ET-1, certified classification)
//     and the Layer-A authority-trust gate, consumed unchanged;
//  4. Coerce posture — V-8 round-trip byte-identity (F-10, FF-8) and V-9
//     digest verifiability against the coerced record (F-11, FF-9).
//
// Any failure is fail closed: nothing is admitted and nothing persists
// (INV-8-13; denials persist nothing).
func (p *Path) Admit(a gen.Understanding) (store.RecordRef, error) {
	// Construct posture — V-1 (structural, on the candidate as received).
	if err := checkIdentity(a); err != nil {
		return store.RecordRef{}, err
	}
	// Validate posture — V-2..V-7, V-9 presence, in binding order.
	if err := validatePosture(a); err != nil {
		return store.RecordRef{}, err
	}
	// The certified pipeline consumes the rendered envelope: construct →
	// ingest → validate (contract conformance) → arbitrate (duplicate/
	// collision discipline, F-7 ET-1) → authority (Layer-A gate) → coerce.
	committed, err := p.persist(a)
	if err != nil {
		return store.RecordRef{}, err
	}
	// Coerce posture — V-8 round-trip byte-identity: the durable record,
	// re-read through the certified persistence path, must be byte-identical
	// to the committed document.
	reread, err := p.store.Retrieve(store.RecordRef{Class: ClassUnderstanding, ID: a.Id})
	if err != nil {
		return store.RecordRef{}, err
	}
	if err := roundTrip(committed, reread); err != nil {
		return store.RecordRef{}, err
	}
	// Coerce posture — V-9 verifiability: the carried canonical production
	// digest must verify against the coerced record.
	if err := verifyDigests(a); err != nil {
		return store.RecordRef{}, err
	}
	return store.RecordRef{Class: ClassUnderstanding, ID: a.Id}, nil
}

// Retrieve resolves a persisted Understanding Artefact by record identity
// and decodes it into the generated contract type. Absence is ET-2 explicit
// degradation (resolution is an availability discipline); a stored record
// that fails contract validation is ET-1 and is never returned (provider
// discipline).
func (p *Path) Retrieve(id string) (gen.Understanding, error) {
	data, err := p.store.Retrieve(store.RecordRef{Class: ClassUnderstanding, ID: id})
	if err != nil {
		return gen.Understanding{}, err
	}
	return decodeEnvelope(data)
}

// Exists reports whether an Understanding Artefact is present, without
// validation (presence is a resolution concern, not a conformance concern).
func (p *Path) Exists(id string) (bool, error) {
	return p.store.Exists(store.RecordRef{Class: ClassUnderstanding, ID: id})
}

// Enumerate lists the persisted Understanding Artefacts in the canonical
// enumeration order (the certified Scoped Read-Path Enumeration posture,
// ECOS-F:6). Read-only; a class with no persisted records yields an empty
// set. Additive accessor (CR-9 delta register, ECOS-F:9:4): consumes the
// provider's declared enumeration surface, never widens it; no semantics of
// the certified understanding estate change.
func (p *Path) Enumerate() ([]gen.Understanding, error) {
	refs, err := p.store.Enumerate(ClassUnderstanding)
	if err != nil {
		return nil, err
	}
	out := make([]gen.Understanding, 0, len(refs))
	for _, r := range refs {
		rec, err := p.Retrieve(r.ID)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

func (p *Path) persist(a gen.Understanding) ([]byte, error) {
	data, err := renderEnvelope(a, p.registerRevision)
	if err != nil {
		return nil, err
	}
	if _, err := p.store.Persist(data); err != nil {
		return nil, err
	}
	return data, nil
}

// envelopeDocument is the canonical interchange envelope. Field order is
// canonical: revision, type, object. Envelope keys are closed (ADR-0140).
type envelopeDocument struct {
	Revision int               `yaml:"revision"`
	Type     string            `yaml:"type"`
	Object   gen.Understanding `yaml:"object"`
}

// renderEnvelope renders the artefact into a canonical contract-envelope
// document for admission through the provider's validated path.
func renderEnvelope(a gen.Understanding, revision int) ([]byte, error) {
	data, err := yaml.Marshal(envelopeDocument{Revision: revision, Type: ClassUnderstanding, Object: a})
	if err != nil {
		return nil, store.ET1("render", "", "", "render understanding envelope: "+err.Error())
	}
	return data, nil
}

// decodeEnvelope decodes a validated persisted document into the generated
// contract type. The document has already passed contract validation at
// retrieval (provider); decoding is mechanical. Malformed structure and
// non-understanding payloads are ET-1.
func decodeEnvelope(data []byte) (gen.Understanding, error) {
	var env envelopeDocument
	if err := yaml.Unmarshal(data, &env); err != nil {
		return gen.Understanding{}, store.ET1("decode", "", "", "stored record is not decodable: "+err.Error())
	}
	if env.Type != ClassUnderstanding {
		return gen.Understanding{}, store.ET1("decode", "", "type", "stored record is not an Understanding Artefact: "+env.Type)
	}
	return env.Object, nil
}
