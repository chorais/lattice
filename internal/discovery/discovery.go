// B-8 Discovery Executor (ECOS-F:6:2 S-2): the full discovery pipeline as
// executable runtime behaviour, hosted through the ECOS-F:6:1 invocation
// substrate.
//
// Pipeline (ECOS-F:6:0 D-1 B8-2 canonical stage chain):
//
//	scope gate → bounded enumeration (canonical class order) →
//	retrieval + realised view build → visibility gate per candidate
//	(B-7 consumed, never reimplemented) → Layer-2 semantic evaluation
//	per admitted record (observational) → canonical ordering
//	(singular authority) → discovery record build → persistence →
//	retrieval round-trip verification → outcome emission.
//
// Postures:
//
//	malformed request        → ET-1, no record (identity not derivable)
//	out-of-scope request     → content-free denial record (ADR-0126),
//	                           no enumeration, no content evaluation
//	per-record denial        → record excluded; denial counted, never
//	                           content-identified
//	operational store error  → error, nothing admitted
//	identity re-execution    → persist collision surfaced (ET-1), the
//	                           record is never overwritten
package discovery

import (
	"fmt"
	"sort"

	"github.com/chorais/lattice/internal/behaviour"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
)

// RegisterRevision is the authoritative Canonical Contract Register
// revision the executor is built against. The executor fails closed if the
// register source ever moves off this revision: discovery scope is derived
// from register authority, and a revision change is a re-derivation event,
// never a silent one.
const RegisterRevision = 18

// Executor is the B-8 discovery behaviour executor.
type Executor struct {
	// scopeSet is the ratified discovery scope set, derived from register
	// authority at construction (the typed targets of the discovery
	// record's Result References field). Drift-proof: the set is never
	// hardcoded.
	scopeSet map[string]bool
	// scopeClasses is the canonical (sorted) scope set for deterministic
	// enumeration order.
	scopeClasses []string
	// materialisationEnum is the ratified materialisation enum, derived
	// from register authority.
	materialisationEnum map[string]bool
	// engine is the Layer-2 semantic evaluation engine (observational
	// evidence surface).
	engine *semantic.Engine
	// runtime is the B-2..B-7 behaviour runtime; discovery consumes its
	// B-7 ACCESS surface for the visibility gate (S-3) and never
	// reimplements visibility semantics.
	runtime *behaviour.Runtime
}

// NewExecutor builds the discovery executor over register authority and
// the realised corpus. Every scope element is derived from the register:
// the executor fails closed if the discovery class, its Result References
// typed targets or its Materialisation Policy enum cannot be resolved.
func NewExecutor() (*Executor, error) {
	src, err := registergen.LoadContractSource()
	if err != nil {
		return nil, fmt.Errorf("discovery: load contract source: %w", err)
	}
	if src.Register.Register.Revision != RegisterRevision {
		return nil, fmt.Errorf("discovery: register revision %d is not the authoritative revision %d; fail closed",
			src.Register.Register.Revision, RegisterRevision)
	}

	var discoveryClass *registergen.Class
	for i := range src.Families {
		for j := range src.Families[i].Classes {
			if src.Families[i].Classes[j].ID == discoveryRecordClass {
				discoveryClass = &src.Families[i].Classes[j]
			}
		}
	}
	if discoveryClass == nil {
		return nil, fmt.Errorf("discovery: class %s is not a register class; fail closed", discoveryRecordClass)
	}

	var typedTargets, materialisationEnum []string
	for _, f := range discoveryClass.Fields {
		switch f.Name {
		case "Result References":
			typedTargets = append(typedTargets, f.TypedTargets...)
		case "Materialisation Policy":
			materialisationEnum = append(materialisationEnum, f.Enum...)
		}
	}
	if len(typedTargets) == 0 {
		return nil, fmt.Errorf("discovery: %s Result References declares no typed targets; fail closed", discoveryRecordClass)
	}
	if len(materialisationEnum) == 0 {
		return nil, fmt.Errorf("discovery: %s Materialisation Policy declares no enum; fail closed", discoveryRecordClass)
	}

	scopeClasses := make([]string, len(typedTargets))
	copy(scopeClasses, typedTargets)
	sort.Strings(scopeClasses)

	engine, err := semantic.New()
	if err != nil {
		return nil, fmt.Errorf("discovery: semantic engine: %w", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		return nil, fmt.Errorf("discovery: behaviour runtime: %w", err)
	}

	scopeSet := make(map[string]bool, len(scopeClasses))
	for _, c := range scopeClasses {
		scopeSet[c] = true
	}
	matEnum := make(map[string]bool, len(materialisationEnum))
	for _, m := range materialisationEnum {
		matEnum[m] = true
	}
	return &Executor{
		scopeSet:            scopeSet,
		scopeClasses:        scopeClasses,
		materialisationEnum: matEnum,
		engine:              engine,
		runtime:             runtime,
	}, nil
}

// Kind identifies the hosted behavioural kind.
func (e *Executor) Kind() invocation.Kind { return invocation.KindDiscovery }

// Execute runs the discovery pipeline for one request payload (S-2). See
// the package and pipeline documentation for the postures.
func (e *Executor) Execute(st store.Store, payload []byte) ([]byte, error) {
	req, err := parseRequest(payload, e.materialisationEnum)
	if err != nil {
		return nil, err
	}

	// Stage 1 — scope gate. Every requested class must sit inside the
	// ratified scope set (derived from register authority). An
	// out-of-scope request — including unknown or unsafe class names —
	// never enumerates and never evaluates content: it produces the
	// content-free denial record (ADR-0126 posture) and a denial outcome.
	scopeClasses := append([]string{}, req.Classes...)
	sort.Strings(scopeClasses)
	for _, c := range scopeClasses {
		if !e.scopeSet[c] {
			return e.executeDenial(st, req)
		}
	}

	// Stage 2 — bounded enumeration, scope classes in canonical order.
	// Enumeration is the read-only capability delivered by ECOS-F:6:1;
	// discovery owns no read path of its own.
	var candidates []store.RecordRef
	for _, class := range scopeClasses {
		refs, err := st.Enumerate(class)
		if err != nil {
			return nil, fmt.Errorf("discovery: enumerate %s: %w", class, err)
		}
		candidates = append(candidates, refs...)
	}

	// Stage 3 — retrieval + realised view build. The view holds only
	// realised records (layer-1-admitted documents); a retrieved
	// candidate that fails revalidation is an operational inconsistency
	// and fails the execution closed.
	view := semantic.NewCorpusView(e.engine.Corpus())
	docs := make(map[store.RecordRef][]byte, len(candidates))
	for _, ref := range candidates {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, fmt.Errorf("discovery: retrieve %s: %w", ref.String(), err)
		}
		if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
			return nil, fmt.Errorf("discovery: candidate %s failed layer-1 revalidation: %v",
				ref.String(), firstViolation(violations))
		}
		if err := view.AddDocument(doc); err != nil {
			return nil, fmt.Errorf("discovery: view build for %s: %w", ref.String(), err)
		}
		docs[ref] = doc
	}

	// Stage 4 — visibility gate per candidate, canonical order (S-3).
	// B-7 is consumed through the behaviour runtime: visibility is
	// evaluated at access, outcomes bind to this access event, nothing is
	// cached (ADR-0133 D-3). The gate criterion is the evaluation's
	// fail-closed tally: an evaluation that refused (unsupported action,
	// reserved classification, missing determination) denies uniformly
	// (ADR-0133 D-9). Denials are counted, never content-identified.
	var admitted []store.RecordRef
	denied := 0
	proposals := 0
	for _, ref := range candidates {
		eval, err := e.runtime.Evaluate(docs[ref], view, behaviour.Action{Kind: "ACCESS"})
		if err != nil {
			return nil, fmt.Errorf("discovery: visibility evaluation for %s: %w", ref.String(), err)
		}
		proposals += len(eval.Proposals)
		if !eval.Held() {
			denied++
			continue
		}
		admitted = append(admitted, ref)
	}

	// Stage 5 — Layer-2 semantic evaluation per admitted record
	// (observational evidence only; the engine never excludes records and
	// never applies consequences — Engines Propose, Governance Decides).
	violations, observations := 0, 0
	for _, ref := range admitted {
		semEval, err := e.engine.Evaluate(docs[ref], view)
		if err != nil {
			return nil, fmt.Errorf("discovery: semantic evaluation for %s: %w", ref.String(), err)
		}
		violations += semEval.Summary.Violation
		observations += semEval.Summary.Observation
	}

	// Stage 6 — canonical ordering through the singular ordering
	// authority (ECOS-F:6:1 F-2). The sort is explicit even though the
	// inputs arrive in canonical order: one ordering decision, one
	// authority, no provider-specific semantics.
	store.SortRecordRefs(admitted)

	// Stage 7 — discovery record build + persistence (S-1). The record
	// identity is the request identity verbatim: re-executing the same
	// request collides fail-closed at persistence and is surfaced — the
	// record is never overwritten.
	recordBytes, err := buildRecordDocument(req, scopeClasses, len(candidates), denied, admitted, false)
	if err != nil {
		return nil, fmt.Errorf("discovery: build record: %w", err)
	}
	return e.persistAndVerify(st, req, recordBytes, outcome{
		request:      req,
		scopeClasses: scopeClasses,
		enumerated:   len(candidates),
		denied:       denied,
		admitted:     admitted,
		violations:   violations,
		observations: observations,
		proposals:    proposals,
		denial:       false,
	})
}

// executeDenial produces the content-free denial record and denial outcome
// for an out-of-scope request. No enumeration, no retrieval, no evaluation:
// the denied request never touches content.
func (e *Executor) executeDenial(st store.Store, req Request) ([]byte, error) {
	recordBytes, err := buildRecordDocument(req, nil, 0, 0, nil, true)
	if err != nil {
		return nil, fmt.Errorf("discovery: build denial record: %w", err)
	}
	return e.persistAndVerify(st, req, recordBytes, outcome{
		request: req,
		denial:  true,
	})
}

// persistAndVerify persists the record document, verifies the persistence
// round-trip (S-4: Persist → Retrieve → byte identity → layer-1 validity)
// and emits the outcome payload (S-7). Any round-trip failure fails the
// execution closed — a discovery record that cannot be read back is never
// reported as produced.
func (e *Executor) persistAndVerify(st store.Store, req Request, recordBytes []byte, o outcome) ([]byte, error) {
	recRef, err := st.Persist(recordBytes)
	if err != nil {
		return nil, fmt.Errorf("discovery: persist discovery record %s: %w", req.ID, err)
	}
	back, err := st.Retrieve(recRef)
	if err != nil {
		return nil, fmt.Errorf("discovery: round-trip retrieve %s: %w", recRef.String(), err)
	}
	if string(back) != string(recordBytes) {
		return nil, fmt.Errorf("discovery: round-trip verification failed for %s: retrieved record is not byte-identical",
			recRef.String())
	}
	if ok, violations := gen.ValidateLatticeDocument(back); !ok {
		return nil, fmt.Errorf("discovery: round-trip verification failed for %s: retrieved record is not layer-1 valid: %v",
			recRef.String(), firstViolation(violations))
	}

	out := Outcome{
		Kind:                 "discovery",
		Request:              req.ID,
		RecordRef:            recRef.String(),
		RecordSHA256:         sha256Hex(recordBytes),
		RoundTripVerified:    true,
		ScopeClasses:         o.scopeClasses,
		Enumerated:           o.enumerated,
		VisibilityDenied:     o.denied,
		Evaluated:            len(o.admitted),
		Results:              len(o.admitted),
		ResultRefs:           refStrings(o.admitted),
		OrderingDigest:       OrderingDigest(o.admitted),
		SemanticViolations:   o.violations,
		SemanticObservations: o.observations,
		GovernanceProposals:  o.proposals,
		Denial:               o.denial,
	}
	if o.denial {
		out.DenialReason = denialReasonScope
		out.ResultRefs = []string{}
	}
	payload, err := marshalOutcome(out)
	if err != nil {
		return nil, fmt.Errorf("discovery: marshal outcome: %w", err)
	}
	return payload, nil
}

// outcome is the internal accumulation between pipeline stages.
type outcome struct {
	request      Request
	scopeClasses []string
	enumerated   int
	denied       int
	admitted     []store.RecordRef
	violations   int
	observations int
	proposals    int
	denial       bool
}
