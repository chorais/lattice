// Package query implements B-9 Query as executable runtime behaviour
// (ECOS-F:6:3, scope S-1..S-10) over the invocation, enumeration and
// discovery foundations delivered by ECOS-F:6:1 and ECOS-F:6:2.
//
// Authority discipline (binding throughout):
//
//	schema definitions, generated contracts, validator generation and
//	register content are consumed, never modified;
//	layer-1 admission policy is never altered, weakened or substituted —
//	every retrieved candidate is revalidated and a failed revalidation
//	fails the execution closed;
//	query is strictly read-only: it persists nothing, mutates nothing and
//	creates no artefacts. The only store operations it exercises are
//	Enumerate and Retrieve (the Scoped Read-Path Enumeration boundary
//	adopted at charter approval; OP-1/OP-2/OP-4/OP-5 remain routed to
//	ECOS-F:11);
//	IA-04 conformance is register-faithful: no field, operator, section
//	or capability is invented. Capability advertisement (IA-04 §18) is
//	derived from the register classes named by FROM plus the intrinsic
//	and realised computed surfaces;
//	§11 Query Projections and §12 Shadow Field Escaping carry the
//	accepted architectural no-op dispositions (ECOS-F:6:0 D-3): no
//	projection artefacts are constructed and no shadow fields are
//	created — escaped operator characters are literal data in filter
//	comparisons, and query execution leaves the store population
//	unchanged (proven by non-mutation evidence);
//	B-7 visibility is consumed at access — never reimplemented, bypassed
//	or cached (ADR-0133 D-3): every candidate is gated per execution and
//	denials are counted, never content-identified;
//	B-6 trust is consumed at use — never reimplemented or cached
//	(ADR-0134 D-4): trust postures are enumerated, matched to the
//	candidate identity and evaluated through the behaviour runtime per
//	execution; a posture that cannot be evaluated, and any divergence
//	between matching postures, resolves fail-closed to None, never to a
//	positive;
//	canonical ordering is singular: query ordering flows through the
//	store comparator (store.LessRecordRef) as the final tiebreaker under
//	IA-04 §13 multi-level SORT. No provider-specific ordering semantics
//	exist.
//
// The query document is the IA-04 query document (§2): the closed section
// set FROM / USING / WHERE / SORT / LIMIT / AS. WHERE is conjunctive (§5.2);
// explicit boolean operators are rejected fail-closed (§5.3); the
// non-procedural exclusions of §1.3/§1.4/§19 (chaining keywords such as
// INTO / LET / VAR / WITH / PIPELINE) fail closed as unknown-section
// structural violations, never success-shaped.
//
// FROM-target resolution is delegated wholesale to the Registry Seam
// (internal/registryseam; ADR-0153; REGISTRY-ARCHITECTURE PL-5 M-L3):
// registry-mode designations (chorais://, plugins://) are resolved through
// authority consultation against the pinned Canonical Contract Register —
// an exact designation resolves to its register class under regime RG-1,
// every other registry designation fails typed under FF-4 (resolution
// failure), never success-shaped and never silently. A registry-mode
// outcome advertises exactly the resolved class's register-declared fields:
// no registry metadata capability is invented (§18.3 posture preserved).
// Knowledge-scheme and exact-class designations resolve exactly as before;
// their failure surfaces are unchanged.
package query

import (
	"fmt"
	"sort"

	"github.com/chorais/lattice/internal/behaviour"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
)

// RegisterRevision is the authoritative Canonical Contract Register
// revision the executor is built against. The executor fails closed if the
// register source ever moves off this revision.
const RegisterRevision = 18

// trustPostureClass is the register class whose realised records carry the
// B-6 trust postures consumed by the computed trust field (S-8).
const trustPostureClass = "FB-TRUST-POSTURE-RECORD"

// trustUseProposal is the proposal type the behaviour runtime emits exactly
// when a posture reaches positive resolution at use (Active status, a
// taxonomy trust level, and lineage availability Full). Positive resolution
// is detected through this proposal — never through the absence of
// fail-closed outcomes, because a posture whose evaluation discipline is
// governance-configured (partial lineage) completes without failing closed
// and without resolving positive.
const trustUseProposal = "TRUST-USE-DECISION"

// Executor is the B-9 query behaviour executor.
type Executor struct {
	// seam is the Registry Seam (PL-5 M-L3): the resolution point between
	// identity, addressability, admission and trust. It owns ALL FROM-target
	// resolution — exact class designations, knowledge schemes and the
	// reserved registry modes — and arbitrates the resolution path
	// deterministically. Query consumes its outcomes and typed failures and
	// never re-resolves a designation itself.
	seam *registryseam.Seam
	// classFields maps register class ID to its register-declared field
	// names (the capability-advertisement base, IA-04 §18).
	classFields map[string][]string
	// runtime is the B-2..B-7 behaviour runtime; query consumes its B-7
	// ACCESS surface for the visibility gate and its B-6 ASSESS surface
	// for trust consumption. It never reimplements either.
	runtime *behaviour.Runtime
	// engine is the Layer-2 semantic evaluation engine whose corpus backs
	// the realised views handed to behaviour evaluation.
	engine *semantic.Engine
}

// NewExecutor builds the query executor over register authority. The
// executor fails closed if the register source cannot be loaded, the
// revision moved, the Registry Seam cannot be constructed (scheme
// decomposition ambiguity, reserved-mode collision, declaration drift), or
// any register class field surface cannot be read.
func NewExecutor() (*Executor, error) {
	src, err := registergen.LoadContractSource()
	if err != nil {
		return nil, fmt.Errorf("query: load contract source: %w", err)
	}
	if src.Register.Register.Revision != RegisterRevision {
		return nil, fmt.Errorf("query: register revision %d is not the authoritative revision %d; fail closed",
			src.Register.Register.Revision, RegisterRevision)
	}

	// FROM-target resolution machinery (Registry Seam, PL-5 M-L3). The seam
	// fails construction closed on scheme decomposition ambiguity and
	// reserved-mode collisions — the checks query previously owned are
	// construction-guaranteed there.
	seam, err := registryseam.New(src)
	if err != nil {
		return nil, fmt.Errorf("query: registry seam: %w", err)
	}

	classFields := map[string][]string{}
	for i := range src.Families {
		for j := range src.Families[i].Classes {
			class := &src.Families[i].Classes[j]
			fields := make([]string, 0, len(class.Fields))
			for _, f := range class.Fields {
				fields = append(fields, f.Name)
			}
			classFields[class.ID] = fields
		}
	}

	engine, err := semantic.New()
	if err != nil {
		return nil, fmt.Errorf("query: semantic engine: %w", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		return nil, fmt.Errorf("query: behaviour runtime: %w", err)
	}
	return &Executor{
		seam:        seam,
		classFields: classFields,
		runtime:     runtime,
		engine:      engine,
	}, nil
}

// Kind identifies the hosted behavioural kind.
func (e *Executor) Kind() invocation.Kind { return invocation.KindQuery }

// Execute runs the query pipeline for one IA-04 query document payload.
//
// Pipeline:
//
//	parse + validate (closed sections, conjunctive WHERE, capability
//	  advertisement) → bounded enumeration of the FROM classes in
//	  canonical order → retrieval + layer-1 revalidation + realised view
//	  build → visibility gate per candidate (B-7 ACCESS, denials counted
//	  content-free) → trust consumption at use where the computed trust
//	  field is queried (B-6 ASSESS, fail-closed to None) → conjunctive
//	  filter stage → multi-level SORT with canonical tiebreak → LIMIT →
//	  AS materialisation → deterministic outcome emission.
//
// Query persists nothing: every stage is read-only over the store.
func (e *Executor) Execute(st store.Store, payload []byte) ([]byte, error) {
	q, err := e.parse(payload)
	if err != nil {
		return nil, err
	}

	// Stage 1 — bounded enumeration. FROM classes resolve to register
	// classes at parse time; enumeration is the read-only capability
	// delivered by ECOS-F:6:1. Query owns no read path of its own.
	var candidates []store.RecordRef
	for _, class := range q.Classes {
		refs, err := st.Enumerate(class)
		if err != nil {
			return nil, fmt.Errorf("query: enumerate %s: %w", class, err)
		}
		candidates = append(candidates, refs...)
	}

	// Stage 2 — retrieval + realised view build. The view holds only
	// realised records (layer-1-admitted documents); a retrieved candidate
	// that fails revalidation is an operational inconsistency and fails
	// the execution closed. The stored bytes are buffered once and reused
	// by every later stage of this execution.
	envelopes := make(map[store.RecordRef]*envelope, len(candidates))
	view := semantic.NewCorpusView(e.engine.Corpus())
	for _, ref := range candidates {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, fmt.Errorf("query: retrieve %s: %w", ref.String(), err)
		}
		if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
			return nil, fmt.Errorf("query: candidate %s failed layer-1 revalidation: %v",
				ref.String(), firstViolation(violations))
		}
		env, err := parseEnvelope(doc)
		if err != nil {
			return nil, fmt.Errorf("query: envelope for %s: %w", ref.String(), err)
		}
		if err := view.AddDocument(doc); err != nil {
			return nil, fmt.Errorf("query: view build for %s: %w", ref.String(), err)
		}
		envelopes[ref] = env
	}

	// Stage 3 — visibility gate per candidate, canonical order. B-7 is
	// consumed through the behaviour runtime: visibility is evaluated at
	// access, outcomes bind to this access event, nothing is cached
	// (ADR-0133 D-3). The gate criterion is the evaluation's fail-closed
	// tally; refusals deny uniformly (ADR-0133 D-9). Denials are counted,
	// never content-identified.
	var admitted []store.RecordRef
	denied := 0
	proposals := 0
	for _, ref := range candidates {
		eval, err := e.runtime.Evaluate(envelopes[ref].doc, view, behaviour.Action{Kind: "ACCESS"})
		if err != nil {
			return nil, fmt.Errorf("query: visibility evaluation for %s: %w", ref.String(), err)
		}
		proposals += len(eval.Proposals)
		if !eval.Held() {
			denied++
			continue
		}
		admitted = append(admitted, ref)
	}

	// Stage 4 — trust consumption at use (S-8), only where the computed
	// trust field is queried. Postures are enumerated read-only, matched
	// to the candidate identity, and evaluated through the behaviour
	// runtime per execution; nothing is cached (ADR-0134 D-4).
	trustLevels := map[string]string{}
	trustEvaluations := 0
	trustMatched := 0
	if q.TrustUsed {
		postures, err := e.enumeratePostures(st, view)
		if err != nil {
			return nil, err
		}
		for _, ref := range admitted {
			candidateID := envelopes[ref].id
			matched := make([]posture, 0, 1)
			for _, p := range postures {
				if p.subject == candidateID {
					matched = append(matched, p)
				}
			}
			trustMatched += len(matched)
			resolved, trustProposals, err := e.resolveTrust(matched, view)
			if err != nil {
				return nil, err
			}
			trustEvaluations += len(matched)
			proposals += trustProposals
			trustLevels[candidateID] = resolved
		}
	}

	// Stage 5 — conjunctive filter evaluation (§5.2). Each filter further
	// narrows the candidate set; a candidate with no comparable value for
	// a filter field fails the filter (nothing is invented on its behalf).
	filtered := admitted
	for _, f := range q.Filters {
		next := make([]store.RecordRef, 0, len(filtered))
		for _, ref := range filtered {
			val, present := q.fieldValue(envelopes[ref], trustLevels, f.Field)
			if !present {
				continue
			}
			if f.matches(val) {
				next = append(next, ref)
			}
		}
		filtered = next
	}

	// Stage 6 — multi-level SORT (§13) with the singular canonical
	// tiebreak. The first listed key is primary; ties fall through to the
	// store comparator, so the order is total and provider-independent.
	if len(q.Sort) > 0 {
		keys := q.Sort
		sort.Slice(filtered, func(i, j int) bool {
			a, b := envelopes[filtered[i]], envelopes[filtered[j]]
			for _, k := range keys {
				va, oka := q.fieldValue(a, trustLevels, k.Field)
				vb, okb := q.fieldValue(b, trustLevels, k.Field)
				if !oka || !okb {
					// A candidate without a comparable value for this key
					// sorts after one that has one; the canonical
					// tiebreak resolves full ties.
					if oka != okb {
						return oka
					}
					continue
				}
				c := compareValues(va, vb)
				if c == 0 {
					continue
				}
				if k.Desc {
					return c > 0
				}
				return c < 0
			}
			return store.LessRecordRef(filtered[i], filtered[j])
		})
	} else {
		// No SORT declared: the canonical enumeration order stands. The
		// sort is still explicit for the evidence record.
		store.SortRecordRefs(filtered)
	}

	// Stage 7 — LIMIT (§14). Applied after ordering; 0 yields an empty
	// result set (a legitimate deterministic outcome, never an error).
	if q.Limit >= 0 && len(filtered) > q.Limit {
		filtered = filtered[:q.Limit]
	}

	out := buildOutcome(q, candidates, admitted, filtered, denied, proposals, trustEvaluations, trustMatched, envelopes)
	payload, err = out.marshal()
	if err != nil {
		return nil, fmt.Errorf("query: marshal outcome: %w", err)
	}
	return payload, nil
}

// posture is one enumerated trust posture available for matching.
type posture struct {
	subject string
	level   string
	doc     []byte
}

// enumeratePostures enumerates and revalidates the trust-posture estate
// (read-only) in canonical order, extracting each posture's Subject and
// Trust Level for the computed trust field.
func (e *Executor) enumeratePostures(st store.Store, view *semantic.CorpusView) ([]posture, error) {
	refs, err := st.Enumerate(trustPostureClass)
	if err != nil {
		return nil, fmt.Errorf("query: enumerate %s: %w", trustPostureClass, err)
	}
	postures := make([]posture, 0, len(refs))
	for _, ref := range refs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, fmt.Errorf("query: retrieve %s: %w", ref.String(), err)
		}
		if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
			return nil, fmt.Errorf("query: posture %s failed layer-1 revalidation: %v",
				ref.String(), firstViolation(violations))
		}
		env, err := parseEnvelope(doc)
		if err != nil {
			return nil, fmt.Errorf("query: envelope for %s: %w", ref.String(), err)
		}
		if err := view.AddDocument(doc); err != nil {
			return nil, fmt.Errorf("query: view build for %s: %w", ref.String(), err)
		}
		postures = append(postures, posture{
			subject: env.objectField("Subject"),
			level:   env.objectField("Trust Level"),
			doc:     doc,
		})
	}
	return postures, nil
}

// resolveTrust evaluates the matched postures for one candidate at use and
// resolves the computed trust level (ADR-0134 D-4). A posture resolves its
// level only when its evaluation reached positive resolution — evidenced by
// the TRUST-USE-DECISION proposal (Active status, taxonomy level, lineage
// Full); suspended, terminated, partial-lineage, unrecorded-lineage and
// None-level postures complete their evaluation without resolving positive
// and resolve None. A posture that cannot be evaluated resolves None;
// divergent resolved levels across matching postures are ambiguous and
// resolve None — ambiguity never resolves to a positive (fail-closed
// ambiguity doctrine). The count of governance proposals emitted by the
// trust evaluations is returned for the outcome's proposal tally.
func (e *Executor) resolveTrust(matched []posture, view *semantic.CorpusView) (string, int, error) {
	resolved := trustNoneLevel
	seen := map[string]bool{}
	proposals := 0
	for _, p := range matched {
		eval, err := e.runtime.Evaluate(p.doc, view, behaviour.Action{Kind: "ASSESS"})
		if err != nil {
			return "", 0, fmt.Errorf("query: trust evaluation for posture subject %s: %w", p.subject, err)
		}
		proposals += len(eval.Proposals)
		level := trustNoneLevel
		for _, prop := range eval.Proposals {
			if prop.Type == trustUseProposal {
				level = p.level
			}
		}
		seen[level] = true
		resolved = level
	}
	if len(seen) > 1 {
		// Divergent matching postures: fail-closed ambiguity.
		resolved = trustNoneLevel
	}
	return resolved, proposals, nil
}
