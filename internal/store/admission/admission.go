// Package admission realises the canonical named declaration admission
// pipeline (ADR-0154 D-2, Declaration Admission Governance; PL-3
// REAL-LAT-02):
//
//	Construct → Ingest → Validate → Arbitrate → Coerce
//
// The pipeline names and centralises the fail-closed admission gates that
// the persistence providers previously carried as a fused, unnamed sequence
// in each Provider.Persist. It is behaviour-neutral by construction: every
// gate body is the exact code the fused sequence executed, the stage
// sequence is the canonical ADR-0154 ordering, and one recorded precedence
// rule (below) preserves the fused code's fail-closed error identity
// byte-for-byte.
//
// Stage allocation (see the REAL-LAT-02 design deliverable for the full
// mapping):
//
//	Construct — document → candidate record (envelope + RecordRef).
//	            store.ParseEnvelope; the generated validator is not involved.
//	Ingest    — the document is accepted into the admission sequence. No
//	            checks: every rejection authority belongs to the downstream
//	            fail-closed gates.
//	Validate  — contract conformance, decided exclusively by the generated
//	            contract layer (gen.ValidateLatticeDocument; ADR-0140 D-5).
//
// Arbitrate — admission decisions: the admitting surface's structural
//
//	           reference guard and identity-conflict (duplicate) discipline
//	           (IA-01 §9.3), supplied by the provider whose storage mapping
//	           they guard.
//		Authority — the Layer A authority-trust admission gate (ADR-0157 D-2;
//	           REGISTRY-ARCHITECTURE PL-4 M-L5): "may this authority claim be
//	           accepted?". ADDITIVE AND TIGHTENING: it refuses, fail-closed
//	           (FF-3/FF-9), authority claims whose declared provenance chain
//	           cannot be answered from the document as received — claims
//	           previously accepted unexamined. The canonical ADR-0154 stage
//	           sequence is unchanged: Layer A is layered above it, running
//	           between arbitrate and coerce. It is not authorisation,
//	           execution permission, capability grant, or federation, and it
//	           never consults or alters the Layer B use-posture layer (L-21).
//		Coerce    — identity-preserving normalisation only (canonical forms).
//	           The raw path persists the validated document byte-exact:
//	           invalid input degrades fail-closed upstream and is never
//	           coerced into validity (L-17: invalid degrades, never
//	           coerced).
//
// Fail-closed precedence rule: a document that cannot be constructed is
// carried to the validate stage, whose verdict takes precedence over the
// construction failure, and the construction failure surfaces only when
// validation passes. This reproduces the fused code's evaluation order
// (validate ran before envelope construction) exactly, so every accept /
// reject outcome, error type, error message and failure classification is
// identical to the pre-pipeline behaviour (ADR-0154 OB-2 Equivalent
// Admission Outcome). Both stages are pure functions of the document, so
// the reordered pure evaluation has no other observable effect.
package admission

import (
	"fmt"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Stage identifies one canonical admission pipeline stage (ADR-0154 D-2).
type Stage string

// The five canonical declaration admission stages, in canonical doctrine
// order.
const (
	StageConstruct Stage = "construct"
	StageIngest    Stage = "ingest"
	StageValidate  Stage = "validate"
	StageArbitrate Stage = "arbitrate"
	StageCoerce    Stage = "coerce"
)

// Candidate is the record candidate constructed from an input document by
// the construct stage: the WP-04 interchange envelope and the record
// reference it determines (IR-1 identity).
type Candidate struct {
	Envelope store.Envelope
	Ref      store.RecordRef
}

// Outcome is a completed admission: the admitted record reference and the
// canonical-form document the admitting surface commits.
type Outcome struct {
	Ref      store.RecordRef
	Document []byte
}

// Arbitration is the arbitrate-stage decision gate supplied by the admitting
// surface (the persistence provider): given the candidate reference it
// returns nil when the record is admittable, or a fail-closed error (the
// structural reference guard and the identity-conflict discipline). The gate
// bodies stay provider-local because their fail-closed detail is specific to
// each provider's storage mapping by design.
type Arbitration func(ref store.RecordRef) error

// Pipeline is the canonical named declaration admission pipeline over raw
// WP-04 contract documents. The provider consumes it through Run; the
// individual stage methods are exported so the named sequence is observable
// stage-by-stage.
type Pipeline struct {
	// Arbitration carries the admitting surface's arbitrate-stage gate.
	// It must be supplied; Run refuses to execute without it.
	Arbitration Arbitration

	// AuthorityTrustGate carries the Layer A authority-trust admission gate
	// (ADR-0157 D-2; REGISTRY-ARCHITECTURE PL-4 M-L5). It must be supplied;
	// Run refuses to execute without it — admission never proceeds without
	// Layer A (fail-closed: a missing gate is a programming error, never a
	// silent bypass). The estate-realised gate is
	// authoritytrust.AdmitGate; the parameter is a func so the pipeline
	// stays substrate-neutral.
	AuthorityTrustGate func(ref store.RecordRef, document []byte) error
}

// Run performs the named admission sequence over document in the canonical
// ADR-0154 stage order, returning the admission outcome for the admitting
// surface to commit. Every failure is fail-closed and byte-identical to the
// fused pre-pipeline sequence (see the package precedence rule).
func (p Pipeline) Run(document []byte) (Outcome, error) {
	if p.Arbitration == nil {
		// Unreachable through any document or provider path (every provider
		// supplies its gate); a programming-error refusal, not an admission
		// outcome.
		return Outcome{}, fmt.Errorf("admission: arbitrate gate must be supplied")
	}
	if p.AuthorityTrustGate == nil {
		// Layer A must always gate admission (ADR-0157 D-2; PL-4 M-L5): a
		// missing gate is refused fail-closed, never bypassed.
		return Outcome{}, fmt.Errorf("admission: authority trust gate must be supplied")
	}
	// Construct — the document is constructed into a candidate record. A
	// construction failure is fail-closed but deferred behind the validate
	// verdict (package precedence rule).
	candidate, constructErr := p.Construct(document)
	// Ingest — the document is accepted into the admission sequence.
	_ = p.Ingest(document)
	// Validate — contract conformance; its verdict takes precedence over a
	// deferred construction failure.
	if err := p.Validate(document); err != nil {
		return Outcome{}, err
	}
	if constructErr != nil {
		return Outcome{}, constructErr
	}
	// Arbitrate — admission decisions (reference guard + identity conflict).
	if err := p.Arbitrate(candidate.Ref); err != nil {
		return Outcome{}, err
	}
	// Authority — the Layer A authority-trust admission gate (PL-4 M-L5),
	// layered above the canonical stage sequence: it refuses what arbitrate
	// accepted unexamined, never relaxes anything, and never consults the
	// Layer B use-posture layer. Its verdict is a pure function of the
	// document as received.
	if err := p.AuthorityTrust(candidate.Ref, document); err != nil {
		return Outcome{}, err
	}
	// Coerce — identity-preserving canonical form.
	return Outcome{Ref: candidate.Ref, Document: p.Coerce(document)}, nil
}

// AuthorityTrust performs the pipeline's Layer A authority-trust admission
// stage (ADR-0157 D-2; REGISTRY-ARCHITECTURE PL-4 M-L5): "may this authority
// claim be accepted?". The gate is supplied by the estate-realised
// authoritytrust package; the stage names the admission point itself. The
// stage is additive and tightening only: it never authorises, never grants
// use, never evaluates use posture (Layer B, L-21, unchanged), and produces
// conditions, never records.
func (p Pipeline) AuthorityTrust(ref store.RecordRef, document []byte) error {
	return p.AuthorityTrustGate(ref, document)
}

// Construct performs the pipeline's construct stage: the document is
// constructed into a candidate record. Envelope shape extraction and IR-1
// identity resolution are store-layer concerns (store.ParseEnvelope); the
// stage adds no conformance judgement of its own. Construction failure is
// ET-1 fail closed.
func (p Pipeline) Construct(document []byte) (Candidate, error) {
	env, err := store.ParseEnvelope(document)
	if err != nil {
		return Candidate{}, err
	}
	return Candidate{
		Envelope: env,
		Ref:      store.RecordRef{Class: env.Type, ID: env.ObjectID},
	}, nil
}

// Ingest performs the pipeline's ingest stage: the document is accepted into
// the admission sequence, unmodified. The stage performs no checks and
// transforms nothing — every rejection authority in the pipeline belongs to
// the downstream fail-closed gates (validate, arbitrate). It is the named
// entry boundary of the canonical sequence (ADR-0154 D-2), keeping admission
// observable stage-by-stage.
func (p Pipeline) Ingest(document []byte) []byte { return document }

// Validate performs the pipeline's validate stage: contract conformance is
// decided exclusively by the generated contract layer (ADR-0140 D-5 —
// Schema is not Governance). Any violation fails closed with the first
// violation's rule identity, exactly as the fused provider sequence did.
func (p Pipeline) Validate(document []byte) error {
	ok, violations := gen.ValidateLatticeDocument(document)
	if !ok {
		v := violations[0]
		return store.ET1("persist", v.Rule, v.Field, v.Detail)
	}
	return nil
}

// Arbitrate performs the pipeline's arbitrate stage: the admission
// decisions. The structural reference guard and the identity-conflict
// discipline are storage-mapping concerns and remain supplied by the
// admitting provider (their fail-closed detail is provider-specific by
// design); the stage names the decision point itself.
func (p Pipeline) Arbitrate(ref store.RecordRef) error {
	return p.Arbitration(ref)
}

// Coerce performs the pipeline's coerce stage as identity-preserving
// normalisation only (PL-3 coercion stage decision): the canonical form of
// an admitted declaration is the validated document itself, byte-exact. The
// stage rewrites nothing — invalid input degrades fail-closed upstream
// (validate, arbitrate) and is never coerced into validity (L-17: invalid
// degrades, never coerced). The raw admission path therefore realises
// coercion as the identity normal-form; the typed admission path realises it
// as rendering-posture container normalisation (ADR-0116 D-3; see
// coerceCanonicalForm in internal/store/fs and internal/assertion).
func (p Pipeline) Coerce(document []byte) []byte { return document }
