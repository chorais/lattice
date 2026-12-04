// Package assessment implements B-11 Assessment Runtime as executable
// runtime behaviour (ECOS-F:7:1, scope S-1..S-8) over the certified
// substrate delivered by ECOS-F:4..6 (field-level contracts; behaviour
// runtime; invocation, enumeration, discovery and query estates).
//
// Authority discipline (binding throughout):
//
//	schema definitions, generated contracts, validator generation and
//	register content are consumed, never modified (Register Revision 17
//	is pinned; a register advance fails the executor closed);
//	assessment consumes B-6 trust evaluation at use and B-7 visibility
//	evaluation at access through the behaviour runtime — it never
//	reimplements, bypasses or caches either (ADR-0134 D-4; ADR-0133 D-3);
//	the executor issues assessment proposals only. Governance outcomes
//	are never granted: assessment never mutates record status, never
//	persists a determination, candidate or evidence record, and never
//	exercises authority of any kind (Schema ≠ Governance; Engines
//	Propose, Governance Decides; Assessment Never Grants — IA-07 §8.3,
//	IA-08 §7.4);
//	maturity and dissonance assessments evaluate over evidence recorded
//	in the realised estate; the maturity axis and the dissonance axis
//	remain governance-configured — the runtime records the observable
//	basis and never grades (IA-08 §4.4, §7.4, §5.5);
//	a denied or unresolvable assessment produces a content-free denial
//	outcome: never partial results, never denied content (ADR-0126
//	posture);
//	the outcome is deterministic, timestamp-free and provider-independent:
//	identical requests over identical estates render byte-identical
//	outcomes on every certified provider;
//	execution is read-only over the store: assessment persists nothing,
//	so re-execution is byte-identical and the store population is
//	unchanged (ECOS-F:7:1 E-1/E-2/E-7).
//
// Assessment surfaces (chartered per IA-07 and IA-08):
//
//	evolution   — observable behavioural patterns recorded against the
//	              subject by realised FF-EVOLUTION-STATE records (IA-07
//	              §5, §8: handlers observe, analyse, recognise, suggest;
//	              they never mutate, approve or apply);
//	maturity    — FF-MATURITY-EVIDENCE and FF-EVOLUTION-EVIDENCE records
//	              realised against an FA-ENGRAM subject (IA-08 §4.2, §7.2:
//	              maturity evaluators consume evaluation evidence, not
//	              direct observation);
//	dissonance  — FF-DISSONANCE-EVIDENCE records realised against an
//	              FA-ENGRAM subject (IA-08 §5.2, §5.3: dissonance is
//	              derived from evaluation evidence; independent from
//	              maturity, IA-08 §5.5).
//
// A proposal is data awaiting governance; it carries the assessment
// inputs, the observable basis and the reasoning path as provenance —
// never a determination (ECOS-F:7:0 D-3 proposal-versus-outcome
// distinction).
package assessment

import (
	"fmt"

	"github.com/chorais/lattice/internal/behaviour"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
)

// RegisterRevision is the authoritative Canonical Contract Register
// revision the executor is built against. The executor fails closed if the
// register source ever moves off this revision.
const RegisterRevision = 18

// Register classes consumed by the assessment pipeline (ratified register
// class IDs; consumed, never modified).
const (
	evolutionStateClass     = "FF-EVOLUTION-STATE"
	evolutionEvidenceClass  = "FF-EVOLUTION-EVIDENCE"
	maturityEvidenceClass   = "FF-MATURITY-EVIDENCE"
	dissonanceEvidenceClass = "FF-DISSONANCE-EVIDENCE"
	trustPostureClass       = "FB-TRUST-POSTURE-RECORD"
)

// assessmentKinds is the closed assessment-kind set. The kind names the
// chartered B-11 assessment surfaces.
var assessmentKinds = map[string]bool{
	"evolution":  true,
	"maturity":   true,
	"dissonance": true,
}

// visibilityGatedClasses names the subject classes whose access carries a
// ratified B-7 runtime surface (behaviour ACCESS handlers, ECOS-F:5:3).
// Assessment consumes visibility exactly where it is realised: a subject
// of one of these classes is visibility-gated at access; any other subject
// class has no ratified access surface, so its access posture remains
// governance-configured and is never resolved runtime-side (recorded as an
// unevaluated context, never as a denial and never as an approval).
var visibilityGatedClasses = map[string]bool{
	"FA-ASSERTION":  true,
	"FA-COLLECTION": true,
}

// trustUseProposal is the proposal type the behaviour runtime emits exactly
// when a declared trust context resolves positive at use (Active status, a
// taxonomy trust level, and lineage availability Full). Positive resolution
// is detected through this proposal — never through the absence of
// fail-closed outcomes, because a declared context whose evaluation discipline is
// governance-configured (partial lineage) completes without failing closed
// and without resolving positive (query precedent, ECOS-F:6:3).
const trustUseProposal = "TRUST-USE-DECISION"

// trustNoneLevel is the resolved level when no matched declared trust
// context resolves
// positive: None is a lawful completed evaluation, never a failure
// (ADR-0134; INV-2 — fail-closed resolves as None, never as a positive).
const trustNoneLevel = "None"

// Executor is the B-11 assessment behaviour executor.
type Executor struct {
	// subjectClasses maps each assessment kind to the ratified subject
	// class set, derived from register authority at construction (the
	// Subject typed targets of the owning F-F record classes). Drift-proof:
	// never hardcoded.
	subjectClasses map[string]map[string]bool
	// runtime is the B-2..B-7 behaviour runtime; assessment consumes its
	// B-7 ACCESS surface for the visibility gate and its B-6 ASSESS
	// surface for trust consumption. It never reimplements either.
	runtime *behaviour.Runtime
	// engine is the Layer-2 semantic evaluation engine whose corpus backs
	// the realised views handed to behaviour evaluation.
	engine *semantic.Engine
}

// NewExecutor builds the assessment executor over register authority. The
// executor fails closed if the register source cannot be loaded, the
// revision moved, or the F-F owning classes declare no subject surface.
func NewExecutor() (*Executor, error) {
	src, err := registergen.LoadContractSource()
	if err != nil {
		return nil, fmt.Errorf("assessment: load contract source: %w", err)
	}
	if src.Register.Register.Revision != RegisterRevision {
		return nil, fmt.Errorf("assessment: register revision %d is not the authoritative revision %d; fail closed",
			src.Register.Register.Revision, RegisterRevision)
	}

	// The ratified subject class set of each assessment kind is the
	// Subject typed-target set of the owning evidence/state record class
	// (IA-07 §5.3; IA-08 §2.2, §2.3). Derivation keeps the executor
	// register-faithful: a contract amendment re-derives the gate.
	subjectClasses := map[string]map[string]bool{}
	for kind, owner := range map[string]string{
		"evolution":  evolutionStateClass,
		"maturity":   maturityEvidenceClass,
		"dissonance": dissonanceEvidenceClass,
	} {
		ownerClass, ok := classByID(src, owner)
		if !ok {
			return nil, fmt.Errorf("assessment: owning class %s is absent from the register; fail closed", owner)
		}
		targets := subjectTypedTargets(ownerClass.Fields)
		if len(targets) == 0 {
			return nil, fmt.Errorf("assessment: %s declares no Subject typed targets; fail closed", owner)
		}
		set := make(map[string]bool, len(targets))
		for _, t := range targets {
			set[t] = true
		}
		subjectClasses[kind] = set
	}

	engine, err := semantic.New()
	if err != nil {
		return nil, fmt.Errorf("assessment: semantic engine: %w", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		return nil, fmt.Errorf("assessment: behaviour runtime: %w", err)
	}
	return &Executor{
		subjectClasses: subjectClasses,
		runtime:        runtime,
		engine:         engine,
	}, nil
}

// classByID resolves a register class by its ratified ID across all
// families, in register load order. Register authority is the only source
// of class structure: no class model is hardcoded runtime-side.
func classByID(src *registergen.ContractSource, id string) (registergen.Class, bool) {
	for _, fc := range src.AllClasses() {
		if fc.Class.ID == id {
			return fc.Class, true
		}
	}
	return registergen.Class{}, false
}

// subjectTypedTargets extracts the typed targets of the Subject field from
// a register class field list.
func subjectTypedTargets(fields []registergen.Field) []string {
	for _, f := range fields {
		if f.Name == "Subject" {
			return append([]string{}, f.TypedTargets...)
		}
	}
	return nil
}

// Kind identifies the hosted behavioural kind.
func (e *Executor) Kind() invocation.Kind { return invocation.KindAssess }

// Execute runs the assessment pipeline for one B-11 request document
// payload.
//
// Pipeline:
//
//	parse + validate (closed request keys, closed assessment enum,
//	register-derived subject-class gate) → subject retrieval (absence is
//	a content-free denial, never an invented assessment) → layer-1
//	revalidation → basis enumeration + realised view build (read-only) →
//	visibility consumption at access where a ratified B-7 surface exists
//	(denial is content-free; unratified surfaces are recorded as
//	governance-configured, never resolved) → Layer-2 semantic evaluation
//	of the subject (observational evidence only) → trust consumption at
//	use (B-6 ASSESS per matched declared trust context, divergence
//	resolves None) →
//	assessment surface execution (evolution / maturity / dissonance) →
//	deterministic outcome emission.
//
// Assessment persists nothing: every stage is read-only over the store,
// so re-execution is byte-identical (determinism posture) and the store
// population is unchanged (Assessment Never Grants, E-1/E-2/E-7).
func (e *Executor) Execute(st store.Store, payload []byte) ([]byte, error) {
	req, err := e.parse(payload)
	if err != nil {
		return nil, err
	}

	// Stage 1 — subject retrieval. The assessment target must be a
	// realised record: an absent subject denies content-free (the request
	// echo is request-supplied identity, not record content). Other
	// retrieval degradations fail the execution closed.
	subjectRef := store.RecordRef{Class: req.Subject.Class, ID: req.Subject.ID}
	subjectDoc, err := st.Retrieve(subjectRef)
	if err != nil {
		if store.IsET2(err) {
			return marshalOutcome(denialOutcome(req, denialSubjectNotRealised, false, false, false))
		}
		return nil, fmt.Errorf("assessment: retrieve subject %s: %w", subjectRef.String(), err)
	}

	// Stage 2 — layer-1 revalidation. Admission policy is never weakened:
	// a stored subject that fails revalidation is an operational
	// inconsistency and fails the execution closed.
	if ok, violations := gen.ValidateLatticeDocument(subjectDoc); !ok {
		return nil, fmt.Errorf("assessment: subject %s failed layer-1 revalidation: %v",
			subjectRef.String(), firstViolation(violations))
	}

	// Stage 3 — basis enumeration + realised view build (read-only). The
	// view holds only realised records (layer-1-admitted documents); a
	// retrieved basis record that fails revalidation fails the execution
	// closed. Basis classes are the evidence/state classes of the
	// requested assessment kind plus the declared trust context estate consumed at
	// use.
	view := semantic.NewCorpusView(e.engine.Corpus())
	if err := view.AddDocument(subjectDoc); err != nil {
		return nil, fmt.Errorf("assessment: view build for subject %s: %w", subjectRef.String(), err)
	}
	basis := newBasis()
	for _, class := range basisClassesFor(req.Assessment) {
		refs, err := st.Enumerate(class)
		if err != nil {
			return nil, fmt.Errorf("assessment: enumerate %s: %w", class, err)
		}
		tally := basisTally{}
		for _, ref := range refs {
			tally.enumerated++
			doc, err := st.Retrieve(ref)
			if err != nil {
				return nil, fmt.Errorf("assessment: retrieve %s: %w", ref.String(), err)
			}
			if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
				return nil, fmt.Errorf("assessment: basis %s failed layer-1 revalidation: %v",
					ref.String(), firstViolation(violations))
			}
			env, err := parseEnvelope(doc)
			if err != nil {
				return nil, fmt.Errorf("assessment: envelope for %s: %w", ref.String(), err)
			}
			if err := view.AddDocument(doc); err != nil {
				return nil, fmt.Errorf("assessment: view build for %s: %w", ref.String(), err)
			}
			sc, sid, ok := subjectOf(env.object)
			if ok && sc == req.Subject.Class && sid == req.Subject.ID {
				tally.matched++
				basis.records[class] = append(basis.records[class], basisRecord{ref: ref, env: env})
			}
		}
		basis.tally[class] = tally
	}

	// Stage 4 — visibility consumption at access (S-5, D-4 doctrine).
	// Where a ratified B-7 ACCESS surface exists for the subject class,
	// visibility is evaluated at access through the behaviour runtime;
	// the outcome binds to this access event and nothing is cached
	// (ADR-0133 D-3). A refused evaluation denies the assessment
	// uniformly and content-free (ADR-0133 D-9). Subject classes without
	// a ratified access surface have a governance-configured access
	// posture: it is recorded as unevaluated, never resolved runtime-side.
	visibilityDenied := false
	visibilityGated := false
	proposals := 0
	if visibilityGatedClasses[req.Subject.Class] {
		visibilityGated = true
		eval, err := e.runtime.Evaluate(subjectDoc, view, behaviour.Action{Kind: "ACCESS"})
		if err != nil {
			return nil, fmt.Errorf("assessment: visibility evaluation for %s: %w", subjectRef.String(), err)
		}
		proposals += len(eval.Proposals)
		if !eval.Held() {
			visibilityDenied = true
			return marshalOutcome(denialOutcome(req, denialVisibilityDenied, true, visibilityGated, true))
		}
	}

	// Stage 5 — Layer-2 semantic evaluation of the subject (observational
	// evidence only; the engine never excludes records and never applies
	// consequences — Engines Propose, Governance Decides).
	semEval, err := e.engine.Evaluate(subjectDoc, view)
	if err != nil {
		return nil, fmt.Errorf("assessment: semantic evaluation for %s: %w", subjectRef.String(), err)
	}

	// Stage 6 — trust consumption at use (S-5, D-3 doctrine). Declared trust
	// contexts are enumerated read-only, matched to the subject identity, and
	// evaluated through the behaviour runtime per execution; nothing is
	// cached (ADR-0134 D-4). LD-6 discipline (PL-4 M-L6): what is enumerated
	// is Declared Trust Context — declared state only, never a verdict —
	// and consumption remains subject to ADR-0157 local trust posture
	// requirements. The Trust Decision exists only as this local
	// evaluation's outcome: positive resolution is evidenced by the
	// TRUST-USE-DECISION proposal; divergence between matching declared
	// contexts resolves None — ambiguity never resolves to a positive.
	declaredContexts, err := e.enumerateDeclaredTrustContexts(st, view)
	if err != nil {
		return nil, err
	}
	matchedContexts := make([]declaredTrustContext, 0, 1)
	for _, p := range declaredContexts {
		if p.subject == req.Subject.ID {
			matchedContexts = append(matchedContexts, p)
		}
	}
	resolved, ambiguous, trustProposals, err := e.resolveTrust(matchedContexts, view)
	if err != nil {
		return nil, err
	}
	proposals += trustProposals

	// Stage 7 — assessment surface execution. The surface observes,
	// analyses and suggests (IA-07 §8.2); it never mutates, approves or
	// applies (IA-07 §8.3).
	assessmentProposals := e.assess(req, basis, resolved)

	out := buildOutcome(req, basis, visibilityGated, visibilityDenied, resolved, ambiguous, len(matchedContexts), proposals, semEval.Summary.Violation, semEval.Summary.Observation, assessmentProposals)
	return marshalOutcome(out)
}

// enumerateDeclaredTrustContexts enumerates and revalidates the trust-
// posture estate (read-only) in canonical order, extracting each record's
// Subject and declared Trust Level for consumption at use (query precedent,
// ECOS-F:6:3).
//
// LD-6 discipline (REGISTRY-ARCHITECTURE PL-4 M-L6; PL-0 D-L1 CLOSED):
// this method enumerates Declared Trust Context — declared state only. It
// does not constitute a trust verdict, does not bypass local evaluation,
// and its consumption remains subject to ADR-0157 local trust posture
// requirements (resolveTrust, below, is the only path from declared
// context to a Trust Decision, and that path is always local evaluation).
func (e *Executor) enumerateDeclaredTrustContexts(st store.Store, view *semantic.CorpusView) ([]declaredTrustContext, error) {
	refs, err := st.Enumerate(trustPostureClass)
	if err != nil {
		return nil, fmt.Errorf("assessment: enumerate %s: %w", trustPostureClass, err)
	}
	contexts := make([]declaredTrustContext, 0, len(refs))
	for _, ref := range refs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, fmt.Errorf("assessment: retrieve %s: %w", ref.String(), err)
		}
		if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
			return nil, fmt.Errorf("assessment: declared trust context %s failed layer-1 revalidation: %v",
				ref.String(), firstViolation(violations))
		}
		env, err := parseEnvelope(doc)
		if err != nil {
			return nil, fmt.Errorf("assessment: envelope for %s: %w", ref.String(), err)
		}
		if err := view.AddDocument(doc); err != nil {
			return nil, fmt.Errorf("assessment: view build for %s: %w", ref.String(), err)
		}
		contexts = append(contexts, declaredTrustContext{
			subject: env.objectField("Subject"),
			level:   env.objectField("Trust Level"),
			doc:     doc,
		})
	}
	return contexts, nil
}

// resolveTrust evaluates the matched declared trust contexts for the
// assessment subject at use and resolves the trust level recorded in the
// assessment provenance (ADR-0134 D-4).
//
// This method is where Declared Trust Context becomes a Trust Decision —
// and it does so only through local evaluation, never by reading the
// declared level as a decision (LD-6 (b)/(c); ADR-0157 §16). A declared
// context resolves its level only when the local evaluation reaches
// positive resolution — evidenced by the TRUST-USE-DECISION proposal
// (Active status, taxonomy level, lineage Full); suspended, terminated,
// partial-lineage, unrecorded-lineage and None-level declared contexts
// complete their evaluation without resolving positive and resolve None. A
// declared context that cannot be evaluated resolves None; divergent
// resolved levels across matching declared contexts are ambiguous and
// resolve None — ambiguity never resolves to a positive (fail-closed
// ambiguity doctrine). The count of governance proposals emitted by the
// trust evaluations is returned for the outcome's proposal tally.
func (e *Executor) resolveTrust(matched []declaredTrustContext, view *semantic.CorpusView) (level string, ambiguous bool, proposals int, err error) {
	level = trustNoneLevel
	seen := map[string]bool{}
	for _, p := range matched {
		eval, err := e.runtime.Evaluate(p.doc, view, behaviour.Action{Kind: "ASSESS"})
		if err != nil {
			return "", false, 0, fmt.Errorf("assessment: trust evaluation for declared trust context subject %s: %w", p.subject, err)
		}
		proposals += len(eval.Proposals)
		resolved := trustNoneLevel
		for _, prop := range eval.Proposals {
			if prop.Type == trustUseProposal {
				resolved = p.level
			}
		}
		seen[resolved] = true
		level = resolved
	}
	if len(seen) > 1 {
		// Divergent matching declared trust contexts: fail-closed ambiguity.
		level = trustNoneLevel
		ambiguous = true
	}
	return level, ambiguous, proposals, nil
}
