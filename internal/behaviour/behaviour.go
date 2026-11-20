// Package behaviour implements the ECOS-F:5:2 knowledge-object family
// behaviours and the ECOS-F:5:3 trust, visibility and estate-policy
// behaviours (ECOS-F:5 charter B-2..B-7, X-12; commissioned work units
// ECOS-F:5:2 and ECOS-F:5:3).
//
// The package is a Layer-2 Semantic Evaluation surface (G-7 Layer-2
// Validation Posture Amendment; ADR-0140 D-5). It implements executable
// runtime behaviours over the realised corpus:
//
//	B-2  Fact-Status Ladder Evaluation        (FA-ASSERTION; ADR-0115/0117)
//	B-3  Relationship Lifecycle Behaviour     (FA-RELATIONSHIP; ADR-0118)
//	B-4  Collection Behaviour                 (FA-COLLECTION; ADR-0125)
//	B-5  Lifecycle State Machines             (FC-LIFECYCLE-STATE-RECORDS; ADR-0136)
//	B-6  Trust Evaluation                     (FB-TRUST-POSTURE-RECORD; ADR-0134)
//	B-7  Visibility Evaluation & Propagation  (FA-ASSERTION/FA-COLLECTION; ADR-0133)
//	X-12 Estate Policy Pack Consumption       (FE-HEALTH-RECORDS; X-12 disposition)
//
// built on the Layer-2 foundation delivered by ECOS-F:5:1 (package
// semantic). Authority discipline is preserved at all times:
//
//	schema definitions, generated contracts, validator generation and
//	register content are consumed, never modified;
//	layer-1 admission policy is never altered, weakened or substituted —
//	behaviour evaluation presupposes contract conformance and fails closed
//	otherwise;
//	the runtime issues proposals and observations only. Governance
//	outcomes are never granted: Engines Propose, Governance Decides
//	(Schema ≠ Governance). Trust evaluation never grants trust and
//	visibility evaluation never grants visibility (ECOS-F:5:3 C-7/C-8);
//	trust is evaluated at use and never cached (ADR-0134 D-4);
//	visibility is evaluated at access and never cached past the event
//	it governs (ADR-0133 D-3).
//
// Every outcome carries its owning rule identity and authority lineage so
// behaviour evidence is traceable to the register, the behaviour inventory
// (ECOS-F:5:0 D-1) and the routed-obligation reconciliation (ECOS-F:5:0 D-3).
package behaviour

import (
	"bytes"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/semantic"
)

// Behaviour identities (ECOS-F:5:0 D-1 behaviour inventory).
const (
	BehavLadder       = "B-2 Fact-Status Ladder Evaluation"
	BehavRelationship = "B-3 Relationship Lifecycle Behaviour"
	BehavCollection   = "B-4 Collection Behaviour"
	BehavMachine      = "B-5 Lifecycle State Machines"
	BehavTrust        = "B-6 Trust Evaluation"
	BehavVisibility   = "B-7 Visibility Evaluation & Propagation"
	BehavEstatePolicy = "X-12 Estate Policy Pack Consumption"
)

// Behaviour dispositions record why the runtime held the authority it
// exercised over a surface. The set is closed (ECOS-F:5:0 D-2 layer
// framework boundaries; ECOS-F:5:2 and ECOS-F:5:3 commissions).
type Disposition = semantic.Disposition

const (
	// DispBehaviourGate — behaviour admission gate (envelope shape,
	// layer-1 conformance precondition, class scope, supported action).
	// Refusal is fail-closed.
	DispBehaviourGate Disposition = "BEHAVIOUR-GATE"
	// DispLadderEvaluation — B-2 fact-status ladder evaluation surface.
	DispLadderEvaluation Disposition = "LADDER-EVALUATION"
	// DispRelationshipEvaluation — B-3 relationship lifecycle surface.
	DispRelationshipEvaluation Disposition = "RELATIONSHIP-EVALUATION"
	// DispCollectionEvaluation — B-4 collection behaviour surface.
	DispCollectionEvaluation Disposition = "COLLECTION-EVALUATION"
	// DispMachineEvaluation — B-5 lifecycle state-machine surface.
	DispMachineEvaluation Disposition = "STATE-MACHINE-EVALUATION"
	// DispTrustEvaluation — B-6 trust evaluation surface (ADR-0134 D-4
	// evaluation-at-use discipline).
	DispTrustEvaluation Disposition = "TRUST-EVALUATION"
	// DispVisibilityEvaluation — B-7 visibility evaluation surface
	// (ADR-0133 D-3 evaluation-at-access discipline).
	DispVisibilityEvaluation Disposition = "VISIBILITY-EVALUATION"
	// DispEstatePolicyConsumption — X-12 estate policy consumption
	// surface (accepted X-12 disposition; ECOS-F:5:3 S-3).
	DispEstatePolicyConsumption Disposition = "ESTATE-POLICY-CONSUMPTION"
)

// Action is one behaviour action requested against one realised record.
type Action struct {
	// Kind is the action name (e.g. "PROMOTE", "TRANSITION", "RECORD").
	Kind string `yaml:"kind"`
	// Actor is the acting identity where the behaviour evaluates actor
	// authority (e.g. ladder promotions).
	Actor string `yaml:"actor,omitempty"`
	// Params are the action parameters (deterministic string params).
	Params map[string]string `yaml:"params,omitempty"`
}

// Proposal is one governance proposal emitted by a behaviour. Proposals
// are recommendations only: the runtime never grants a governance outcome
// (Engines Propose, Governance Decides).
type Proposal struct {
	// Type names the proposal kind (e.g. "LADDER-PROMOTION").
	Type string `yaml:"type"`
	// Subject is the record identity the proposal concerns.
	Subject string `yaml:"subject"`
	// Governance records whether the proposed outcome is a governance
	// decision reserved to governance authority (true) or a runtime/
	// curation record (false).
	Governance bool `yaml:"governance_decision"`
	// Detail is the deterministic proposal detail.
	Detail string `yaml:"detail"`
}

// Summary is the closed-set tally of one behaviour evaluation.
type Summary struct {
	Pass         int `yaml:"pass"`
	Violation    int `yaml:"violation"`
	NotEvaluable int `yaml:"not_evaluable"`
	FailClosed   int `yaml:"fail_closed"`
	Observation  int `yaml:"observation"`
	// Proposals counts governance proposals emitted.
	Proposals int `yaml:"proposals"`
}

// Evaluation is the complete Layer-2 behaviour evaluation of one document
// under one action.
type Evaluation struct {
	// Behaviour is the owning behaviour identity (B-2 .. B-5).
	Behaviour string `yaml:"behaviour"`
	// Class is the register class of the evaluated record.
	Class string `yaml:"class"`
	// Identity is the record's register-marked canonical identity value.
	Identity string `yaml:"identity,omitempty"`
	// Action is the evaluated action.
	Action Action `yaml:"action"`
	// Outcomes are the evaluated surfaces in deterministic order.
	Outcomes []semantic.Outcome `yaml:"outcomes"`
	// Proposals are the governance proposals in deterministic order.
	Proposals []Proposal `yaml:"proposals,omitempty"`
	// Summary is the outcome tally.
	Summary Summary `yaml:"summary"`
}

func (e *Evaluation) add(o semantic.Outcome) { e.Outcomes = append(e.Outcomes, o) }

func (e *Evaluation) propose(p Proposal) { e.Proposals = append(e.Proposals, p) }

// summarise recomputes the tally from the outcomes and proposals (never
// maintained by hand: the summary is derived, deterministic).
func (e *Evaluation) summarise() {
	e.Summary = Summary{}
	for _, o := range e.Outcomes {
		switch o.Kind {
		case semantic.OutcomePass:
			e.Summary.Pass++
		case semantic.OutcomeViolation:
			e.Summary.Violation++
		case semantic.OutcomeNotEvaluable:
			e.Summary.NotEvaluable++
		case semantic.OutcomeFailClosed:
			e.Summary.FailClosed++
		case semantic.OutcomeObservation:
			e.Summary.Observation++
		}
	}
	e.Summary.Proposals = len(e.Proposals)
}

// Held reports whether the evaluation completed without refusal: the
// document was a realised, in-scope record and every surface reached a
// verdict.
func (e *Evaluation) Held() bool { return e.Summary.FailClosed == 0 }

// Evidence renders the evaluation as deterministic YAML evidence. Rendering
// is a pure function of the evaluation: identical evaluations render
// byte-identically (ECOS-F:5:2 T-9 determinism discipline).
func (e *Evaluation) Evidence() string {
	var b strings.Builder
	b.WriteString("# Layer-2 behaviour evaluation evidence (ECOS-F:5:2). DO NOT EDIT.\n")
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(e); err != nil {
		// Encoding of a pure struct cannot fail in practice; fail closed
		// rather than emitting non-evidence.
		return fmt.Sprintf("# behaviour evaluation evidence unavailable: %v\n", err)
	}
	enc.Close()
	b.Write(buf.Bytes())
	return b.String()
}

// Runtime is the Layer-2 family-behaviour execution surface. It is built
// over the semantic engine's invariant corpus and never modifies it.
type Runtime struct {
	corpus *semantic.Corpus
}

// New builds a behaviour runtime over the realised corpus held by the
// Layer-2 invariant engine (ECOS-F:5:1 continuity).
func New(e *semantic.Engine) (*Runtime, error) {
	if e == nil || e.Corpus() == nil {
		return nil, fmt.Errorf("behaviour: runtime requires a semantic engine with a loaded corpus")
	}
	return &Runtime{corpus: e.Corpus()}, nil
}

// handler is one behaviour action binding: the register class the action
// owns and the evaluation function.
type handler struct {
	behaviour string
	class     string
	run       func(r *Runtime, eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action)
}

// handlers binds every supported action to its owning behaviour and class.
// Dispatch is keyed by (class, kind): the map is only ever looked up, never
// iterated, so evaluation order stays deterministic.
var handlers = map[string]map[string]handler{
	"FA-ASSERTION": {
		"CHALLENGE":      {behaviour: BehavLadder, class: "FA-ASSERTION", run: (*Runtime).ladderChallenge},
		"PROMOTE":        {behaviour: BehavLadder, class: "FA-ASSERTION", run: (*Runtime).ladderPromote},
		"DEMOTE":         {behaviour: BehavLadder, class: "FA-ASSERTION", run: (*Runtime).ladderDemote},
		"REVIEW-OUTCOME": {behaviour: BehavLadder, class: "FA-ASSERTION", run: (*Runtime).ladderReviewOutcome},
		"ACCESS":         {behaviour: BehavVisibility, class: "FA-ASSERTION", run: (*Runtime).assertionVisibilityAccess},
	},
	"FA-RELATIONSHIP": {
		"CREATE":          {behaviour: BehavRelationship, class: "FA-RELATIONSHIP", run: (*Runtime).relationshipCreate},
		"TRANSITION":      {behaviour: BehavRelationship, class: "FA-RELATIONSHIP", run: (*Runtime).relationshipTransition},
		"ACCEPTANCE-MOVE": {behaviour: BehavRelationship, class: "FA-RELATIONSHIP", run: (*Runtime).relationshipAcceptanceMove},
		"CHALLENGE":       {behaviour: BehavRelationship, class: "FA-RELATIONSHIP", run: (*Runtime).relationshipChallenge},
	},
	"FA-COLLECTION": {
		"MEMBERSHIP":          {behaviour: BehavCollection, class: "FA-COLLECTION", run: (*Runtime).collectionMembership},
		"PARENT":              {behaviour: BehavCollection, class: "FA-COLLECTION", run: (*Runtime).collectionParent},
		"SPLIT":               {behaviour: BehavCollection, class: "FA-COLLECTION", run: (*Runtime).collectionSplit},
		"MERGE":               {behaviour: BehavCollection, class: "FA-COLLECTION", run: (*Runtime).collectionMerge},
		"LIFECYCLE":           {behaviour: BehavCollection, class: "FA-COLLECTION", run: (*Runtime).collectionLifecycle},
		"LINEAGE-CONSISTENCY": {behaviour: BehavCollection, class: "FA-COLLECTION", run: (*Runtime).collectionLineageConsistency},
		"ACCESS":              {behaviour: BehavVisibility, class: "FA-COLLECTION", run: (*Runtime).collectionVisibilityAccess},
	},
	"FC-LIFECYCLE-STATE-RECORDS": {
		"TRANSITION": {behaviour: BehavMachine, class: "FC-LIFECYCLE-STATE-RECORDS", run: (*Runtime).machineTransition},
		"RECORD":     {behaviour: BehavMachine, class: "FC-LIFECYCLE-STATE-RECORDS", run: (*Runtime).machineRecord},
		"SEQUENCE":   {behaviour: BehavMachine, class: "FC-LIFECYCLE-STATE-RECORDS", run: (*Runtime).machineSequence},
	},
	"FB-TRUST-POSTURE-RECORD": {
		"ASSESS":   {behaviour: BehavTrust, class: "FB-TRUST-POSTURE-RECORD", run: (*Runtime).trustAssess},
		"INHERIT":  {behaviour: BehavTrust, class: "FB-TRUST-POSTURE-RECORD", run: (*Runtime).trustInherit},
		"BOUNDARY": {behaviour: BehavTrust, class: "FB-TRUST-POSTURE-RECORD", run: (*Runtime).trustBoundary},
	},
	"FE-HEALTH-RECORDS": {
		"ESTATE-POLICY": {behaviour: BehavEstatePolicy, class: "FE-HEALTH-RECORDS", run: (*Runtime).estatePolicyConsume},
	},
}

// Evaluate evaluates one action against one realised document and, when
// supplied, the realised-record view. Evaluation order is deterministic:
// behaviour gates (envelope, layer-1 conformance, supported action, class
// scope), then the behaviour surface. Identical inputs produce identical
// evaluations (T-9 determinism discipline; ECOS-F:5:3 T-13).
//
// Gate ordering note: the supported-action gate precedes the class-scope
// gate because the owning class of an action is defined by its handler; an
// unsupported action has no class scope to check against.
func (r *Runtime) Evaluate(doc []byte, view *semantic.CorpusView, action Action) (*Evaluation, error) {
	if r == nil || r.corpus == nil {
		return nil, fmt.Errorf("behaviour: runtime has no corpus")
	}
	eval := &Evaluation{Action: action}

	// Gate 1: envelope parse. Behaviour evaluation presupposes a realised
	// record; refusal is recorded, never silent.
	var root yaml.Node
	if err := yaml.Unmarshal(doc, &root); err != nil {
		return r.refusal(eval, "", fmt.Sprintf("document is not parseable YAML: %v", err),
			"behaviour-gate/envelope", "BEHAVIOUR-GATE-ENVELOPE"), nil
	}
	env := documentRoot(&root)
	if env == nil {
		return r.refusal(eval, "", "document is not a mapping envelope (revision / type / object)",
			"behaviour-gate/envelope", "BEHAVIOUR-GATE-ENVELOPE"), nil
	}
	declaredType := firstScalarValue(env, "type")
	eval.Class = declaredType

	// Gate 2: layer-1 conformance precondition. The runtime never weakens,
	// substitutes or re-runs layer-1 admission policy; it refuses to
	// evaluate records layer-1 has not accepted.
	if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
		detail := "layer-1 conformance could not be established"
		if len(violations) > 0 {
			detail = fmt.Sprintf("layer-1 rejection: %s", violations[0].Error())
		}
		return r.refusal(eval, declaredType, detail,
			"behaviour-gate/layer-1-conformance", "BEHAVIOUR-GATE-LAYER-1"), nil
	}

	// Gate 3: known class. The declared class must be a register class.
	ce, err := r.corpus.Class(declaredType)
	if err != nil {
		return r.refusal(eval, declaredType, err.Error(),
			"behaviour-gate/known-class", "BEHAVIOUR-GATE-UNKNOWN-CLASS"), nil
	}

	// Gate 4: supported action. An action not chartered for the declared
	// class is refused (fail-closed); the behaviour set is closed
	// (ECOS-F:5:0 D-1 inventory; ECOS-F:5:2 commission scope B-2..B-5).
	byKind, ok := handlers[declaredType]
	if !ok {
		return r.refusal(eval, declaredType,
			fmt.Sprintf("class %s carries no chartered behaviour surface", declaredType),
			"behaviour-gate/action", "BEHAVIOUR-GATE-ACTION"), nil
	}
	h, supported := byKind[action.Kind]
	if !supported {
		return r.refusal(eval, declaredType,
			fmt.Sprintf("action %q is not a supported behaviour action for class %s", action.Kind, declaredType),
			"behaviour-gate/action", "BEHAVIOUR-GATE-ACTION"), nil
	}

	// Gate 5: class scope (defensive). The handler binding must name the
	// declared class; a divergence would be a registry defect and is
	// refused rather than evaluated out of scope.
	if eval.Class != h.class {
		return r.refusal(eval, eval.Class,
			fmt.Sprintf("action %q belongs to behaviour %s over class %s, not %s",
				action.Kind, h.behaviour, h.class, eval.Class),
			"behaviour-gate/class-scope", "BEHAVIOUR-GATE-CLASS-SCOPE"), nil
	}

	obj := envelopeMapping(env, "object")
	idField := ce.IdentityField()
	eval.Identity = lastScalarValue(obj, idField.Name)
	eval.Behaviour = h.behaviour

	h.run(r, eval, obj, view, action)
	eval.summarise()
	return eval, nil
}

// refusal terminates an evaluation with a single fail-closed gate outcome.
func (r *Runtime) refusal(eval *Evaluation, class, detail, surface, rule string) *Evaluation {
	eval.Class = class
	eval.add(semantic.Outcome{
		Surface:     surface,
		Rule:        rule,
		Kind:        semantic.OutcomeFailClosed,
		Disposition: DispBehaviourGate,
		Detail:      detail,
	})
	eval.summarise()
	return eval
}

// --- local YAML helpers (node-faithful; duplicate keys preserved) ---------

// documentRoot returns the mapping node of a YAML document root, or nil.
func documentRoot(root *yaml.Node) *yaml.Node {
	if root == nil || root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return nil
	}
	n := root.Content[0]
	if n.Kind != yaml.MappingNode {
		return nil
	}
	return n
}

// envelopeMapping returns the mapping node of a top-level envelope key.
func envelopeMapping(env *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(env.Content); i += 2 {
		if env.Content[i].Value == key && env.Content[i+1].Kind == yaml.MappingNode {
			return env.Content[i+1]
		}
	}
	return nil
}

// firstScalarValue returns the first scalar value recorded for key at the
// top level of a mapping node (empty string when absent or non-scalar).
func firstScalarValue(m *yaml.Node, key string) string {
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			if m.Content[i+1].Kind == yaml.ScalarNode {
				return strings.TrimSpace(m.Content[i+1].Value)
			}
			return ""
		}
	}
	return ""
}

// lastScalarValue returns the last scalar value recorded for key (map
// decoding semantics: later duplicates win). Empty string when absent.
func lastScalarValue(m *yaml.Node, key string) string {
	out := ""
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key && m.Content[i+1].Kind == yaml.ScalarNode {
			out = strings.TrimSpace(m.Content[i+1].Value)
		}
	}
	return out
}

// mappingValue returns the value node recorded for key in a mapping node,
// or nil when absent.
func mappingValue(m *yaml.Node, key string) *yaml.Node {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == key {
			return m.Content[i+1]
		}
	}
	return nil
}

// mappingScalar returns the scalar value recorded for key in a mapping
// node (empty string when absent or non-scalar).
func mappingScalar(m *yaml.Node, key string) string {
	n := mappingValue(m, key)
	if n == nil || n.Kind != yaml.ScalarNode {
		return ""
	}
	return strings.TrimSpace(n.Value)
}

// mappingKeys returns the mapping keys in document order.
func mappingKeys(m *yaml.Node) []string {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil
	}
	var keys []string
	for i := 0; i+1 < len(m.Content); i += 2 {
		keys = append(keys, m.Content[i].Value)
	}
	return keys
}

// ref is one typed record reference (target_class / identifier pair).
type ref struct{ targetClass, identifier string }

// refEntries returns the typed references of a list-of-record-reference
// field, in document order.
func refEntries(m *yaml.Node, key string) []ref {
	n := mappingValue(m, key)
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	var out []ref
	for _, item := range n.Content {
		if item.Kind != yaml.MappingNode {
			continue
		}
		out = append(out, ref{
			targetClass: mappingScalar(item, "target_class"),
			identifier:  mappingScalar(item, "identifier"),
		})
	}
	return out
}

// singleRef returns the typed reference of a single RecordReference field.
func singleRef(m *yaml.Node, key string) (ref, bool) {
	n := mappingValue(m, key)
	if n == nil || n.Kind != yaml.MappingNode {
		return ref{}, false
	}
	r := ref{
		targetClass: mappingScalar(n, "target_class"),
		identifier:  mappingScalar(n, "identifier"),
	}
	if r.targetClass == "" || r.identifier == "" {
		return ref{}, false
	}
	return r, true
}

// findDoc returns the view document of a class with the given identity.
func findDoc(view *semantic.CorpusView, class, identity string) *semantic.ViewDocument {
	if view == nil {
		return nil
	}
	for _, d := range view.Documents(class) {
		if d.Identity == identity {
			return &d
		}
	}
	return nil
}
