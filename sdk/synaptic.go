// Synaptic Relationship SDK surface (P3-4 Operator Surface Completion,
// AUTHORITY-ECOS-F-17-WS-G-OPERATOR-SURFACES-SERVICES-REALISATION-01).
// Strictly read-only: RelationshipContradictions, RelationshipExplain and
// RelationshipTrace close the CLI↔SDK parity gaps of record (P3-6). The
// governed write plane (synaptic relate) remains CLI stewardship surface
// only, consistent with the SDK-C2 governance gate and the compile-time
// registry-write boundary (AC-SDK-R7).
//
// Every exported type is an SDK-declared pure-data mirror of the accepted
// internal contract structures (SDK-C4); internal types never appear in
// exported signatures (AC-SDK-R7). Provenance and lineage disclosure of
// record (WSG-SYNP6; A1 AC-11) is preserved field-for-field: nothing is
// elided, nothing is fabricated.
package sdk

import (
	"fmt"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/synaptic"
)

// Locator is the SDK mirror of the additive locator layer of a record
// reference (ADR-0152 L3/D-C): where/how the referenced record may currently
// be reached. It carries no semantic standing and never participates in
// identity.
type Locator struct {
	Scheme  string
	Address string
}

// Designation is the SDK mirror of the additive authority-designation layer
// of a record reference (ADR-0152; REGISTRY-ARCHITECTURE PL-2): a name that
// references authority without conferring it (C4: designation grants
// nothing).
type Designation struct {
	Class              string
	SymbolicIdentifier string
}

// Reference is the SDK pure-data mirror of the canonical record reference
// carriage (ADR-0140 IR-1..IR-8): a reference identifies a record, it never
// embeds one. The reference identity is exactly {TargetClass, Identifier};
// Locator and Designation are optional additive layers whose presence never
// changes what the reference identifies.
type Reference struct {
	TargetClass string
	Identifier  string
	Locator     *Locator
	Designation *Designation
}

// String renders the reference in the canonical class/id identity form.
func (r Reference) String() string { return r.TargetClass + "/" + r.Identifier }

// Relationship is the SDK pure-data mirror of the FA-RELATIONSHIP contract
// surface. Provenance, authority, derived-from and contradiction disclosure
// are preserved exactly as the record carries them (WSG-SYNP6).
type Relationship struct {
	Id                          string
	Type                        string
	Participants                []Reference
	RelationshipAcceptanceState string
	Confidence                  string
	Strength                    string
	Evidence                    []Reference
	Provenance                  map[string]any
	Authority                   map[string]any
	Behaviour                   map[string]any
	Lifecycle                   string
	Classification              string
	PerspectiveContext          []Reference
	DerivedFrom                 []Reference
	Contradictions              []Reference
	Metadata                    map[string]any
}

// RelationshipTraceStep is one reconstructed link of a promotion-traceability
// chain (A1 AC-11): relationship | decision | assertion | candidate |
// evidence | source.
type RelationshipTraceStep struct {
	// Kind is the chain role of the record.
	Kind string
	// Ref is the record reference of the link ("CLASS/id").
	Ref string
	// Detail is the reconstructed provenance detail of the link.
	Detail string
}

// RelationshipTraceResult is the reconstructed promotion chain for one
// relationship: Relationship → Decision → Assertion → Candidate → Evidence →
// Source. Missing links are disclosed explicitly, never fabricated and never
// silently elided (A1 AC-11).
type RelationshipTraceResult struct {
	Subject string
	Steps   []RelationshipTraceStep
	// Missing are the chain links that could not be reconstructed in the
	// declared estate.
	Missing []string
}

// mirrorReference converts the internal canonical reference into the SDK
// mirror. The additive layers are mirrored when present and left nil when
// absent — presence is disclosure, absence is never manufactured.
func mirrorReference(r gen.RecordReference) Reference {
	out := Reference{TargetClass: r.TargetClass, Identifier: r.Identifier}
	if r.Locator != nil {
		out.Locator = &Locator{Scheme: r.Locator.Scheme, Address: r.Locator.Address}
	}
	if r.Designation != nil {
		out.Designation = &Designation{Class: r.Designation.Class, SymbolicIdentifier: r.Designation.SymbolicIdentifier}
	}
	return out
}

// mirrorReferences converts a reference slice, preserving nil slices as nil.
func mirrorReferences(refs []gen.RecordReference) []Reference {
	if refs == nil {
		return nil
	}
	out := make([]Reference, 0, len(refs))
	for _, r := range refs {
		out = append(out, mirrorReference(r))
	}
	return out
}

// mirrorRelationship converts the internal FA-RELATIONSHIP contract record
// into the SDK mirror, field-for-field.
func mirrorRelationship(rel gen.Relationship) Relationship {
	return Relationship{
		Id:                          rel.Id,
		Type:                        rel.Type,
		Participants:                mirrorReferences(rel.Participants),
		RelationshipAcceptanceState: rel.RelationshipAcceptanceState,
		Confidence:                  rel.Confidence,
		Strength:                    rel.Strength,
		Evidence:                    mirrorReferences(rel.Evidence),
		Provenance:                  rel.Provenance,
		Authority:                   rel.Authority,
		Behaviour:                   rel.Behaviour,
		Lifecycle:                   rel.Lifecycle,
		Classification:              rel.Classification,
		PerspectiveContext:          mirrorReferences(rel.PerspectiveContext),
		DerivedFrom:                 mirrorReferences(rel.DerivedFrom),
		Contradictions:              mirrorReferences(rel.Contradictions),
		Metadata:                    rel.Metadata,
	}
}

// RelationshipContradictions surfaces the contradiction entities of the
// declared estate (WSG-SYNP4; A1 CE-6). With withImpact the downstream
// impact of every contradiction entity is assessed and disclosed. The
// returned map is keyed by the entity's FA-RELATIONSHIP identifier (the
// bare identity, mirroring the command surface exactly): an entity with no
// dependent records discloses an empty impact set, never a silent omission.
func (s *Session) RelationshipContradictions(withImpact bool) ([]Relationship, map[string][]string, error) {
	entities, impacts, err := synaptic.ListContradictions(s.rt.Store(), withImpact)
	if err != nil {
		return nil, nil, fmt.Errorf("sdk: synaptic contradictions: %w", err)
	}
	out := make([]Relationship, 0, len(entities))
	for _, e := range entities {
		out = append(out, mirrorRelationship(*e))
	}
	return out, impacts, nil
}

// RelationshipExplain returns the full provenance and lineage explanation of
// one relationship record (WSG-SYNP6-T1/T2/T3). Read-only; the record is
// never rewritten.
func (s *Session) RelationshipExplain(id string) (Relationship, error) {
	rel, err := synaptic.Explain(s.rt.Store(), id)
	if err != nil {
		return Relationship{}, fmt.Errorf("sdk: synaptic relationship-explain %s: %w", id, err)
	}
	return mirrorRelationship(rel), nil
}

// RelationshipTrace reconstructs the full promotion-traceability chain of
// one accepted relationship (A1 AC-11): Relationship → Decision → Assertion
// → Candidate → Evidence → Source, disclosing every link it cannot
// reconstruct. Read-only.
func (s *Session) RelationshipTrace(id string) (RelationshipTraceResult, error) {
	res, err := synaptic.Trace(s.rt.Store(), id)
	if err != nil {
		return RelationshipTraceResult{}, fmt.Errorf("sdk: synaptic relationship-trace %s: %w", id, err)
	}
	out := RelationshipTraceResult{Subject: res.Subject}
	for _, step := range res.Steps {
		out.Steps = append(out.Steps, RelationshipTraceStep{Kind: step.Kind, Ref: step.Ref, Detail: step.Detail})
	}
	out.Missing = append([]string(nil), res.Missing...)
	return out, nil
}
