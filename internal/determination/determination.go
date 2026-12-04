// Executor construction and shared pipeline plumbing for the ECOS-F:7:2
// determination runtime (S-1..S-6).
//
// Every gate is register-derived at construction and fails closed:
//
//	the propose subject gate is the intersection of the register-derived
//	FF-EVOLUTION-CANDIDATE Subject typed targets with the ratified
//	single-status-surface classes (FA-ASSERTION, ADR-0115 F1-D5;
//	FA-RELATIONSHIP, ADR-0118 D-8). FA-COLLECTION carries no ratified
//	ladder status surface and FA-ENGRAM carries two reference-carrying
//	CAND-0126 states; both are excluded and the exclusion is recorded in
//	the ECOS-F:7:2 deliverables;
//	the transition rungs are the register enum of the class's status field
//	(Fact Status / Relationship Acceptance State): rank is the index in the
//	register-declared enum order, so a contract amendment re-derives the
//	ladder;
//	the evidence gate is the register-derived FF-EVOLUTION-CANDIDATE
//	Evidence typed targets;
//	the determine proposal gate is the ratified proposal class
//	FF-EVOLUTION-CANDIDATE (charter IS-2/IS-3; ACA-09 D-3);
//	the four FB-GOVERNANCE-RECORDS taxonomies (authority class, governing
//	instrument, roles, audit tier) are the register-declared enums,
//	transcribed verbatim at construction (INV-3 closed taxonomies). The
//	attribution key set is the ratified provenance-attribution name set
//	(F:7.9) hardcoded with its citation.
package determination

import (
	"fmt"

	"github.com/chorais/lattice/internal/behaviour"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
)

// RegisterRevision is the authoritative Canonical Contract Register
// revision the executors are built against. The executors fail closed if
// the register source ever moves off this revision.
const RegisterRevision = 18

// Register classes consumed by the determination pipeline (ratified
// register class IDs; consumed, never modified).
const (
	candidateClass    = "FF-EVOLUTION-CANDIDATE"
	evidenceClass     = "FF-EVOLUTION-EVIDENCE"
	governanceClass   = "FB-GOVERNANCE-RECORDS"
	trustPostureClass = "FB-TRUST-POSTURE-RECORD"
)

// statusSurfaces names, per ratified subject class, the register-declared
// status field whose enum carries the evolution ladder. The field names are
// register authority (ADR-0115 F1-D5; ADR-0118 D-8); the rung values are
// derived from the register enum, never hardcoded.
var statusSurfaces = map[string]string{
	"FA-ASSERTION":    "Fact Status",
	"FA-RELATIONSHIP": "Relationship Acceptance State",
}

// attributionKeys is the ratified provenance-attribution name set (F:7.9,
// FB-GOVERNANCE-RECORDS Attribution value_rule). Attribution provenance is
// never an authority grant (INV-5).
var attributionKeys = []string{
	"Approved By", "Rejected By", "Reviewed By", "Escalated By", "Challenged By",
}

// determinationOutcomes is the closed governance-outcome set carried in the
// determination request (ECOS-F:7:0 D-4 determination lifecycle, stage 5:
// the decision is made in governance space and carried into the runtime as
// recorded content; it is not a register enum and grants nothing).
var determinationOutcomes = map[string]bool{
	"accepted": true,
	"rejected": true,
	"amended":  true,
	"deferred": true,
}

// visibilityGatedClasses names the subject classes whose access carries a
// ratified B-7 runtime surface (behaviour ACCESS handlers, ECOS-F:5:3).
// Mirrors the certified assessment posture exactly.
var visibilityGatedClasses = map[string]bool{
	"FA-ASSERTION":  true,
	"FA-COLLECTION": true,
}

// trustUseProposal is the proposal type the behaviour runtime emits exactly
// when a posture reaches positive resolution at use (ECOS-F:7:1 posture).
const trustUseProposal = "TRUST-USE-DECISION"

// trustNoneLevel is the resolved level when no matched posture resolves
// positive (ADR-0134; INV-2 — fail-closed resolves as None, never as a
// positive).
const trustNoneLevel = "None"

// rungSet is the register-derived evolution ladder of one subject class.
type rungSet struct {
	// field is the register-declared status field name.
	field string
	// values is the register-declared enum in register order; the index is
	// the rung rank.
	values []string
}

// rank returns the ladder rank of a rung value, or -1 when the value is not
// a member of the register-derived ladder.
func (r rungSet) rank(value string) int {
	for i, v := range r.values {
		if v == value {
			return i
		}
	}
	return -1
}

// ProposeExecutor is the status-evolution proposal behaviour executor
// (ECOS-F:7:2 S-3/S-4, charter IS-3/IS-4).
type ProposeExecutor struct {
	// subjectClasses is the ratified subject-class set: the register-derived
	// FF-EVOLUTION-CANDIDATE Subject typed targets intersected with the
	// ratified single-status-surface classes. Never hardcoded runtime-side.
	subjectClasses map[string]bool
	// rungs maps each subject class to its register-derived evolution ladder.
	rungs map[string]rungSet
	// evidenceClasses is the register-derived FF-EVOLUTION-CANDIDATE
	// Evidence typed-target set.
	evidenceClasses map[string]bool
	// runtime is the B-2..B-7 behaviour runtime; the executor consumes its
	// B-7 ACCESS surface for the visibility gate and its B-6 ASSESS surface
	// for trust consumption. It never reimplements either.
	runtime *behaviour.Runtime
	// engine is the Layer-2 semantic evaluation engine.
	engine *semantic.Engine
}

// DetermineExecutor is the determination-artefact behaviour executor
// (ECOS-F:7:2 S-1, charter IS-2).
type DetermineExecutor struct {
	// proposalClass is the ratified proposal-plane class the determination
	// gate accepts (charter IS-2/IS-3; ACA-09 D-3).
	proposalClass string
	// authorityClasses / instruments / roles / auditTiers are the
	// register-declared FB-GOVERNANCE-RECORDS closed taxonomies (INV-3).
	authorityClasses []string
	instruments      []string
	roles            []string
	auditTiers       []string
	// runtime is the B-2..B-7 behaviour runtime (B-7 ACCESS, B-6 ASSESS).
	runtime *behaviour.Runtime
	// engine is the Layer-2 semantic evaluation engine.
	engine *semantic.Engine
}

// NewProposeExecutor builds the status-evolution proposal executor over
// register authority. The executor fails closed if the register source
// cannot be loaded, the revision moved, or the register-derived gates are
// empty.
func NewProposeExecutor() (*ProposeExecutor, error) {
	src, err := registergen.LoadContractSource()
	if err != nil {
		return nil, fmt.Errorf("determination: load contract source: %w", err)
	}
	if src.Register.Register.Revision != RegisterRevision {
		return nil, fmt.Errorf("determination: register revision %d is not the authoritative revision %d; fail closed",
			src.Register.Register.Revision, RegisterRevision)
	}

	candidate, ok := classByID(src, candidateClass)
	if !ok {
		return nil, fmt.Errorf("determination: class %s is absent from the register; fail closed", candidateClass)
	}

	// Subject gate: register-derived typed targets ∩ ratified status
	// surfaces (determination.go header). The derivation keeps the executor
	// register-faithful; the ratified surface intersection is cited above.
	subjectClasses := map[string]bool{}
	rungs := map[string]rungSet{}
	for _, target := range typedTargetsOf(candidate.Fields, "Subject") {
		field, ok := statusSurfaces[target]
		if !ok {
			continue
		}
		// The status surface lives on the subject class itself, not on the
		// candidate class: the ladder is derived from the register declaration
		// of the class that evolves.
		subjectClass, ok := classByID(src, target)
		if !ok {
			return nil, fmt.Errorf("determination: subject class %s is absent from the register; fail closed",
				target)
		}
		statusField, ok := fieldByName(subjectClass.Fields, field)
		if !ok {
			return nil, fmt.Errorf("determination: class %s declares no %s status field; fail closed",
				target, field)
		}
		if len(statusField.Enum) == 0 {
			return nil, fmt.Errorf("determination: class %s declares no %s enum; fail closed",
				target, field)
		}
		subjectClasses[target] = true
		rungs[target] = rungSet{field: field, values: append([]string{}, statusField.Enum...)}
	}
	if len(subjectClasses) == 0 {
		return nil, fmt.Errorf("determination: %s Subject typed targets carry no ratified status surface; fail closed",
			candidateClass)
	}

	// Evidence gate: register-derived typed targets of the Evidence field.
	evidenceTargets := typedTargetsOf(candidate.Fields, "Evidence")
	if len(evidenceTargets) == 0 {
		return nil, fmt.Errorf("determination: %s declares no Evidence typed targets; fail closed", candidateClass)
	}
	evidenceClasses := map[string]bool{}
	for _, t := range evidenceTargets {
		evidenceClasses[t] = true
	}

	engine, err := semantic.New()
	if err != nil {
		return nil, fmt.Errorf("determination: semantic engine: %w", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		return nil, fmt.Errorf("determination: behaviour runtime: %w", err)
	}
	return &ProposeExecutor{
		subjectClasses:  subjectClasses,
		rungs:           rungs,
		evidenceClasses: evidenceClasses,
		runtime:         runtime,
		engine:          engine,
	}, nil
}

// NewDetermineExecutor builds the determination-artefact executor over
// register authority. The four governance taxonomies are transcribed
// verbatim from the register at construction; a register amendment
// re-derives the closed sets (INV-3).
func NewDetermineExecutor() (*DetermineExecutor, error) {
	src, err := registergen.LoadContractSource()
	if err != nil {
		return nil, fmt.Errorf("determination: load contract source: %w", err)
	}
	if src.Register.Register.Revision != RegisterRevision {
		return nil, fmt.Errorf("determination: register revision %d is not the authoritative revision %d; fail closed",
			src.Register.Register.Revision, RegisterRevision)
	}

	governance, ok := classByID(src, governanceClass)
	if !ok {
		return nil, fmt.Errorf("determination: class %s is absent from the register; fail closed", governanceClass)
	}
	taxonomy := func(field string) []string {
		f, ok := fieldByName(governance.Fields, field)
		if !ok || len(f.Enum) == 0 {
			return nil
		}
		return append([]string{}, f.Enum...)
	}
	authorityClasses := taxonomy("Authority Class")
	instruments := taxonomy("Governing Instrument")
	roles := taxonomy("Roles")
	auditTiers := taxonomy("Audit Tier")
	if authorityClasses == nil || instruments == nil || roles == nil || auditTiers == nil {
		return nil, fmt.Errorf("determination: %s declares an absent or empty closed taxonomy; fail closed",
			governanceClass)
	}

	engine, err := semantic.New()
	if err != nil {
		return nil, fmt.Errorf("determination: semantic engine: %w", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		return nil, fmt.Errorf("determination: behaviour runtime: %w", err)
	}
	return &DetermineExecutor{
		proposalClass:    candidateClass,
		authorityClasses: authorityClasses,
		instruments:      instruments,
		roles:            roles,
		auditTiers:       auditTiers,
		runtime:          runtime,
		engine:           engine,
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

// typedTargetsOf extracts the typed targets of one register field from a
// class field list.
func typedTargetsOf(fields []registergen.Field, name string) []string {
	for _, f := range fields {
		if f.Name == name {
			return append([]string{}, f.TypedTargets...)
		}
	}
	return nil
}

// fieldByName resolves one register field by its declared name.
func fieldByName(fields []registergen.Field, name string) (registergen.Field, bool) {
	for _, f := range fields {
		if f.Name == name {
			return f, true
		}
	}
	return registergen.Field{}, false
}

// posture is one enumerated trust-posture record prepared for consumption
// at use (query precedent, ECOS-F:6:3).
type posture struct {
	subject string
	level   string
	doc     []byte
}

// enumeratePostures enumerates and revalidates the trust-posture estate
// (read-only) in canonical order, extracting each posture's Subject and
// Trust Level for consumption at use. Mirrors the certified ECOS-F:7:1
// posture exactly: the postures are re-read every execution and nothing is
// cached (ADR-0134 D-4).
func enumeratePostures(st store.Store, view *semantic.CorpusView) ([]posture, error) {
	refs, err := st.Enumerate(trustPostureClass)
	if err != nil {
		return nil, fmt.Errorf("determination: enumerate %s: %w", trustPostureClass, err)
	}
	postures := make([]posture, 0, len(refs))
	for _, ref := range refs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, fmt.Errorf("determination: retrieve %s: %w", ref.String(), err)
		}
		if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
			return nil, fmt.Errorf("determination: posture %s failed layer-1 revalidation: %v",
				ref.String(), firstViolation(violations))
		}
		env, err := parseEnvelope(doc)
		if err != nil {
			return nil, fmt.Errorf("determination: envelope for %s: %w", ref.String(), err)
		}
		if err := view.AddDocument(doc); err != nil {
			return nil, fmt.Errorf("determination: view build for %s: %w", ref.String(), err)
		}
		postures = append(postures, posture{
			subject: env.objectField("Subject"),
			level:   env.objectField("Trust Level"),
			doc:     doc,
		})
	}
	return postures, nil
}

// resolveTrust evaluates the matched postures for the subject at use and
// resolves the trust level recorded in the outcome provenance (ADR-0134
// D-4). Positive resolution is evidenced by the TRUST-USE-DECISION
// proposal; divergence between matching postures resolves None — ambiguity
// never resolves to a positive (fail-closed ambiguity doctrine). Mirrors
// the certified ECOS-F:7:1 posture exactly.
func resolveTrust(rt *behaviour.Runtime, matched []posture, view *semantic.CorpusView) (level string, ambiguous bool, proposals int, err error) {
	level = trustNoneLevel
	seen := map[string]bool{}
	for _, p := range matched {
		eval, err := rt.Evaluate(p.doc, view, behaviour.Action{Kind: "ASSESS"})
		if err != nil {
			return "", false, 0, fmt.Errorf("determination: trust evaluation for posture subject %s: %w", p.subject, err)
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
		// Divergent matching postures: fail-closed ambiguity.
		level = trustNoneLevel
		ambiguous = true
	}
	return level, ambiguous, proposals, nil
}

// evaluateVisibility consumes the B-7 visibility surface for the subject at
// access where a ratified runtime surface exists (ECOS-F:5:3), mirroring
// the certified ECOS-F:7:1 posture: a refused evaluation denies; classes
// without a ratified access surface have a governance-configured posture
// that is recorded unevaluated, never resolved runtime-side (ADR-0133 D-3).
func evaluateVisibility(rt *behaviour.Runtime, subjectDoc []byte, view *semantic.CorpusView, class string) (gated, denied bool, proposals int, err error) {
	if !visibilityGatedClasses[class] {
		return false, false, 0, nil
	}
	gated = true
	eval, err := rt.Evaluate(subjectDoc, view, behaviour.Action{Kind: "ACCESS"})
	if err != nil {
		return true, false, 0, fmt.Errorf("determination: visibility evaluation for the subject: %w", err)
	}
	proposals = len(eval.Proposals)
	if !eval.Held() {
		return true, true, proposals, nil
	}
	return gated, false, proposals, nil
}
