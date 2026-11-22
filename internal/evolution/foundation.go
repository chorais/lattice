// Executor construction and shared pipeline plumbing for the ECOS-F:7:3
// re-evaluation foundation runtime (S-1..S-7).
//
// Every gate is register-derived at construction and fails closed:
//
//	the candidate class gate is the ratified FF-EVOLUTION-CANDIDATE class
//	(charter IS-4; ACA-09 D-3) — the request grammar accepts no other
//	candidate class;
//	the subject gate is the intersection of the register-derived
//	FF-EVOLUTION-CANDIDATE Subject typed targets with the ratified
//	single-status-surface classes (FA-ASSERTION, ADR-0115 F1-D5;
//	FA-RELATIONSHIP, ADR-0118 D-8) — the same derivation the certified
//	ECOS-F:7:2 propose surface applies;
//	the evidence gate is the register-derived FF-EVOLUTION-CANDIDATE
//	Evidence typed targets;
//	the trigger-class set is the register-declared Trigger Class enum of
//	FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-RECORDS (ADR-0132 D-4 closed
//	positive trigger set, INV-8 amendment-locked), transcribed verbatim at
//	construction;
//	the record-class and outcome-class sets are the register-declared enums
//	of the same FD class; the persisted trigger-event record carries the
//	closed process outcome "Governance Review" (INV-2: a process outcome
//	decides nothing), and construction fails closed if that member is
//	absent from the register-declared outcome taxonomy;
//	the charter IS-3 change-type gate accepts only StatusEvolution
//	candidates (the surface ECOS-F:7:2 commissions): the Change Type field
//	is recorded-not-enumerated in the register (IA-07 §9.3), so the gate is
//	a charter-scoped implementation gate, never a register enumeration.
package evolution

import (
	"fmt"

	"github.com/chorais/lattice/internal/assessment"
	"github.com/chorais/lattice/internal/behaviour"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
)

// RegisterRevision is the authoritative Canonical Contract Register
// revision the executor is built against. The executor fails closed if the
// register source ever moves off this revision.
const RegisterRevision = 11

// Register classes consumed by the re-evaluation foundation pipeline
// (ratified register class IDs; consumed, never modified).
const (
	candidateClass    = "FF-EVOLUTION-CANDIDATE"
	governanceClass   = "FB-GOVERNANCE-RECORDS"
	trustPostureClass = "FB-TRUST-POSTURE-RECORD"
	fdClass           = "FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-RECORDS"
)

// statusSurfaces names, per ratified subject class, the register-declared
// status field whose enum carries the evolution ladder. The field names are
// register authority (ADR-0115 F1-D5; ADR-0118 D-8); the ladder values are
// never interpreted runtime-side — the foundation observes the stored value
// and the candidate's proposed value and performs no rank arithmetic.
var statusSurfaces = map[string]string{
	"FA-ASSERTION":    "Fact Status",
	"FA-RELATIONSHIP": "Relationship Acceptance State",
}

// statusEvolutionChangeType is the charter IS-3 change-type gate value: the
// only Change Type the foundation consumes. The Change Type surface of the
// candidate class is recorded-not-enumerated in the register (IA-07 §9.3),
// so this gate is the charter-scoped implementation gate of ECOS-F:7:3 and
// is disclosed as such in the execution record — it is never presented as a
// register enumeration.
const statusEvolutionChangeType = "StatusEvolution"

// fdRecordClassTriggerEvent is the persisted record family of this work
// unit: trigger-event records only (ECOS-F:7:3 E-10 — the outcome-record
// family and the lifecycle stage are deferred to ECOS-F:9). Membership in
// the register-declared Record Class enum is verified at construction.
const fdRecordClassTriggerEvent = "Trigger Event"

// fdOutcomeGovernanceReview is the closed process outcome carried by the
// persisted trigger-event record. The layer-1 validator requires every
// declared FD field to be present with a non-empty enum member (verified
// against the generated contract layer), so the register's "may be empty on
// trigger-event records" posture is not expressible at admission; the
// divergence is resolved by carrying the process outcome that decides
// nothing (INV-2) and recording an epistemic outcome for no execution —
// Accepted/Enriched/Contradictory would be epistemic authority acts and are
// excluded (ECOS-F:7:3 E-1). The divergence is disclosed in the execution
// record. Membership in the register-declared Outcome Class enum is
// verified at construction (INV-8 amendment-locked).
const fdOutcomeGovernanceReview = "Governance Review"

// visibilityGatedClasses names the subject classes whose access carries a
// ratified B-7 runtime surface (behaviour ACCESS handlers, ECOS-F:5:3).
// Mirrors the certified determination posture exactly.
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

// FoundationExecutor is the ECOS-F:7:3 re-evaluation foundation behaviour
// executor (charter IS-4/IS-5/IS-6).
type FoundationExecutor struct {
	// subjectClasses is the ratified subject-class set: the register-derived
	// FF-EVOLUTION-CANDIDATE Subject typed targets intersected with the
	// ratified single-status-surface classes. Never hardcoded runtime-side.
	subjectClasses map[string]bool
	// statusFields maps each ratified subject class to its register-declared
	// status field name.
	statusFields map[string]string
	// evidenceClasses is the register-derived FF-EVOLUTION-CANDIDATE
	// Evidence typed-target set.
	evidenceClasses map[string]bool
	// triggerClasses is the register-declared Trigger Class enum of the FD
	// class (INV-8 amendment-locked; transcribed verbatim at construction).
	triggerClasses []string
	// recordClasses is the register-declared Record Class enum of the FD
	// class.
	recordClasses []string
	// outcomeClasses is the register-declared Outcome Class enum of the FD
	// class.
	outcomeClasses []string
	// assessment is the certified B-11 assessment executor the foundation
	// integrates with (S-2): the assessment surface is executed, never
	// reimplemented.
	assessment *assessment.Executor
	// runtime is the B-2..B-7 behaviour runtime; the executor consumes its
	// B-7 ACCESS surface for the visibility gate and its B-6 ASSESS surface
	// for trust consumption. It never reimplements either.
	runtime *behaviour.Runtime
	// engine is the Layer-2 semantic evaluation engine backing the realised
	// views handed to behaviour evaluation.
	engine *semantic.Engine
}

// NewFoundationExecutor builds the re-evaluation foundation executor over
// register authority. The executor fails closed if the register source
// cannot be loaded, the revision moved, or any register-derived gate is
// empty or absent.
func NewFoundationExecutor() (*FoundationExecutor, error) {
	src, err := registergen.LoadContractSource()
	if err != nil {
		return nil, fmt.Errorf("evolution: load contract source: %w", err)
	}
	if src.Register.Register.Revision != RegisterRevision {
		return nil, fmt.Errorf("evolution: register revision %d is not the authoritative revision %d; fail closed",
			src.Register.Register.Revision, RegisterRevision)
	}

	candidate, ok := classByID(src, candidateClass)
	if !ok {
		return nil, fmt.Errorf("evolution: class %s is absent from the register; fail closed", candidateClass)
	}

	// Subject gate: register-derived typed targets ∩ ratified status
	// surfaces (foundation.go header). The derivation keeps the executor
	// register-faithful; the ratified surface intersection is cited above.
	subjectClasses := map[string]bool{}
	statusFields := map[string]string{}
	for _, target := range typedTargetsOf(candidate.Fields, "Subject") {
		field, ok := statusSurfaces[target]
		if !ok {
			continue
		}
		subjectClass, ok := classByID(src, target)
		if !ok {
			return nil, fmt.Errorf("evolution: subject class %s is absent from the register; fail closed",
				target)
		}
		if _, ok := fieldByName(subjectClass.Fields, field); !ok {
			return nil, fmt.Errorf("evolution: class %s declares no %s status field; fail closed",
				target, field)
		}
		subjectClasses[target] = true
		statusFields[target] = field
	}
	if len(subjectClasses) == 0 {
		return nil, fmt.Errorf("evolution: %s Subject typed targets carry no ratified status surface; fail closed",
			candidateClass)
	}

	// Evidence gate: register-derived typed targets of the Evidence field.
	evidenceTargets := typedTargetsOf(candidate.Fields, "Evidence")
	if len(evidenceTargets) == 0 {
		return nil, fmt.Errorf("evolution: %s declares no Evidence typed targets; fail closed", candidateClass)
	}
	evidenceClasses := map[string]bool{}
	for _, t := range evidenceTargets {
		evidenceClasses[t] = true
	}

	// FD closed sets: the register-declared enums of the re-evaluation
	// trigger-and-outcome class, transcribed verbatim at construction
	// (INV-8 amendment-locked).
	fd, ok := classByID(src, fdClass)
	if !ok {
		return nil, fmt.Errorf("evolution: class %s is absent from the register; fail closed", fdClass)
	}
	triggerClasses := enumOf(fd.Fields, "Trigger Class")
	recordClasses := enumOf(fd.Fields, "Record Class")
	outcomeClasses := enumOf(fd.Fields, "Outcome Class")
	if triggerClasses == nil || recordClasses == nil || outcomeClasses == nil {
		return nil, fmt.Errorf("evolution: %s declares an absent or empty closed set; fail closed", fdClass)
	}
	if !member(recordClasses, fdRecordClassTriggerEvent) {
		return nil, fmt.Errorf("evolution: %s does not declare the %s record class; fail closed",
			fdClass, fdRecordClassTriggerEvent)
	}
	if !member(outcomeClasses, fdOutcomeGovernanceReview) {
		return nil, fmt.Errorf("evolution: %s does not declare the %s outcome class; fail closed",
			fdClass, fdOutcomeGovernanceReview)
	}

	// The certified B-11 assessment surface is integrated, never
	// reimplemented (S-2).
	assess, err := assessment.NewExecutor()
	if err != nil {
		return nil, fmt.Errorf("evolution: assessment executor: %w", err)
	}
	engine, err := semantic.New()
	if err != nil {
		return nil, fmt.Errorf("evolution: semantic engine: %w", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		return nil, fmt.Errorf("evolution: behaviour runtime: %w", err)
	}
	return &FoundationExecutor{
		subjectClasses:  subjectClasses,
		statusFields:    statusFields,
		evidenceClasses: evidenceClasses,
		triggerClasses:  triggerClasses,
		recordClasses:   recordClasses,
		outcomeClasses:  outcomeClasses,
		assessment:      assess,
		runtime:         runtime,
		engine:          engine,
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

// enumOf extracts the register-declared enum of one class field, or nil
// when the field is absent or declares no closed set.
func enumOf(fields []registergen.Field, name string) []string {
	f, ok := fieldByName(fields, name)
	if !ok || len(f.Enum) == 0 {
		return nil
	}
	return append([]string{}, f.Enum...)
}

// member reports whether one value is a member of a closed set.
func member(set []string, value string) bool {
	for _, v := range set {
		if v == value {
			return true
		}
	}
	return false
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
		return nil, fmt.Errorf("evolution: enumerate %s: %w", trustPostureClass, err)
	}
	postures := make([]posture, 0, len(refs))
	for _, ref := range refs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, fmt.Errorf("evolution: retrieve %s: %w", ref.String(), err)
		}
		if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
			return nil, fmt.Errorf("evolution: posture %s failed layer-1 revalidation: %v",
				ref.String(), firstViolation(violations))
		}
		env, err := parseEnvelope(doc)
		if err != nil {
			return nil, fmt.Errorf("evolution: envelope for %s: %w", ref.String(), err)
		}
		if err := view.AddDocument(doc); err != nil {
			return nil, fmt.Errorf("evolution: view build for %s: %w", ref.String(), err)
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
			return "", false, 0, fmt.Errorf("evolution: trust evaluation for posture subject %s: %w", p.subject, err)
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
		return true, false, 0, fmt.Errorf("evolution: visibility evaluation for the subject: %w", err)
	}
	proposals = len(eval.Proposals)
	if !eval.Held() {
		return true, true, proposals, nil
	}
	return gated, false, proposals, nil
}
