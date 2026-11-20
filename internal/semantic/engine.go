package semantic

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
)

// Engine is the ECOS-F:5:1 Layer-2 semantic-invariant evaluation engine
// (chartered work unit ECOS-F:5:1, behaviour inventory entry B-1).
//
// Authority posture (ADR-0140 D-5; G-7 Layer-2 Validation Posture
// Amendment):
//
//   - the engine evaluates meaning over realised, contract-conformant
//     records; it presupposes layer-1 conformance and fails closed when
//     conformance cannot be established;
//   - every outcome is a proposal or observation. The engine grants no
//     governance outcome, changes no status, confers no trust or
//     visibility, and never alters register truth;
//   - layer-1 admission policy is never altered: gate refusals are
//     recorded, not corrected.
type Engine struct {
	corpus *Corpus
}

// New builds an engine over the Canonical Contract Register corpus.
func New() (*Engine, error) {
	c, err := LoadCorpus()
	if err != nil {
		return nil, err
	}
	return &Engine{corpus: c}, nil
}

// Corpus exposes the loaded invariant corpus.
func (e *Engine) Corpus() *Corpus { return e.corpus }

// Evaluate evaluates one document against the corpus and, when supplied,
// the realised-record view. Evaluation order is deterministic: engine
// gates, routed field surfaces (register field order), per-invariant
// direct evaluators (register invariant order), ghost-identifier
// observations (register field order). Identical inputs produce identical
// evaluations (T-5 determinism discipline).
func (e *Engine) Evaluate(doc []byte, view *CorpusView) (*Evaluation, error) {
	if e == nil || e.corpus == nil {
		return nil, fmt.Errorf("semantic: engine has no corpus")
	}
	eval := &Evaluation{}

	// Gate 1: envelope parse. Evaluation presupposes a realised record;
	// refusal is recorded, never silent.
	var root yaml.Node
	if err := yaml.Unmarshal(doc, &root); err != nil {
		return e.refusal(eval, "", Outcome{
			Surface:     "engine-gate/envelope",
			Rule:        "ENGINE-GATE-ENVELOPE",
			Kind:        OutcomeFailClosed,
			Disposition: DispEngineGate,
			Detail:      fmt.Sprintf("document is not parseable YAML: %v", err),
		}), nil
	}
	env := documentRoot(&root)
	if env == nil {
		return e.refusal(eval, "", Outcome{
			Surface:     "engine-gate/envelope",
			Rule:        "ENGINE-GATE-ENVELOPE",
			Kind:        OutcomeFailClosed,
			Disposition: DispEngineGate,
			Detail:      "document is not a mapping envelope (revision / type / object)",
		}), nil
	}
	declaredType := firstScalarValue(env, "type")
	eval.Class = declaredType

	// Gate 2: layer-1 conformance precondition. The engine never weakens,
	// substitutes or re-runs layer-1 admission policy; it refuses to
	// evaluate records layer-1 has not accepted.
	if ok, violations := gen.ValidateLatticeDocument(doc); !ok {
		detail := "layer-1 conformance could not be established"
		if len(violations) > 0 {
			detail = fmt.Sprintf("layer-1 rejection: %s", violations[0].Error())
		}
		return e.refusal(eval, declaredType, Outcome{
			Surface:     "engine-gate/layer-1-conformance",
			Rule:        "LAYER-1-CONFORMANCE",
			Kind:        OutcomeFailClosed,
			Disposition: DispEngineGate,
			Detail:      detail,
		}), nil
	}

	// Gate 3: the declared class must be a corpus class. A register/corpus
	// divergence is impossible by construction (both load the Canonical
	// Contract Register); the gate is defensive and fails closed.
	ce, err := e.corpus.Class(declaredType)
	if err != nil {
		return e.refusal(eval, declaredType, Outcome{
			Surface:     "engine-gate/known-class",
			Rule:        "ENGINE-GATE-UNKNOWN-CLASS",
			Kind:        OutcomeFailClosed,
			Disposition: DispEngineGate,
			Detail:      err.Error(),
		}), nil
	}

	obj := envelopeMapping(env, "object")
	idField := ce.IdentityField()
	eval.Identity = lastScalarValue(obj, idField.Name)
	eval.Layer1Conformant = true

	// Routed field surfaces (register field order).
	e.evaluateTemporalInstants(eval, ce, obj)
	e.evaluateClosedEnumSequences(eval, ce, obj)

	// Per-invariant direct evaluators (register invariant order).
	for i := range ce.Invariants {
		entry := ce.Invariants[i]
		switch entry.Kind {
		case KindIdentity:
			e.evaluateIdentity(eval, ce, entry, obj)
		case KindRefNoEmbed:
			e.evaluateReferencesNeverEmbed(eval, ce, entry, obj)
		case KindEpistemicKey:
			e.evaluateEpistemicKey(eval, ce, entry, obj)
		case KindMinimumRefs:
			e.evaluateMinimumRefs(eval, ce, entry, obj)
		case KindCorpusUnique:
			e.evaluateCorpusUnique(eval, ce, entry, obj, view)
		default:
			// Doctrine-bound invariants are corpus-level acknowledgements
			// (D-2 execution matrix); they are never evaluated per record.
		}
	}

	// Ghost-identifier observations (OBS-V-01-D posture), only against a
	// supplied view. Reference tallies are applied after the outcome
	// summary is recomputed (the summary is outcome-derived).
	refsEvaluated, refsUnresolved := e.evaluateGhosts(eval, ce, obj, view)

	eval.summarise()
	eval.Summary.ReferencesEvaluated = refsEvaluated
	eval.Summary.ReferencesUnresolved = refsUnresolved
	return eval, nil
}

// refusal terminates an evaluation with a single fail-closed gate outcome.
func (e *Engine) refusal(eval *Evaluation, class string, o Outcome) *Evaluation {
	eval.Class = class
	eval.add(o)
	eval.summarise()
	return eval
}

// evaluateTemporalInstants implements the TemporalInstant routed obligation
// (ECOS-F:5:0 D-3): a temporal instant is an ISO-8601 instant with an
// explicit offset. Ambiguous or unanchored time values are semantic
// violations; layer-1 carriage is untouched.
func (e *Engine) evaluateTemporalInstants(eval *Evaluation, ce *ClassEntry, obj *yaml.Node) {
	for i := range ce.Fields {
		f := &ce.Fields[i]
		if f.Type != "TemporalInstant" {
			continue
		}
		node, present := fieldValueNode(obj, f.Name)
		if !present {
			continue
		}
		o := Outcome{
			Surface:     fmt.Sprintf("field/%s", f.Name),
			Rule:        "TEMPORAL-INSTANT",
			Field:       f.Name,
			Disposition: DispRouted,
			OwningADR:   fieldADR(f, ce.OwningADR),
		}
		switch {
		case isNull(node):
			o.Kind, o.Detail = OutcomePass, "explicit null; permitted by field cardinality"
		case node.Kind != yaml.ScalarNode:
			o.Kind, o.Detail = OutcomeViolation, "temporal instant is not a scalar string"
		case parseTemporalInstant(node.Value):
			o.Kind, o.Detail = OutcomePass, fmt.Sprintf("explicit-offset ISO-8601 instant: %s", node.Value)
		default:
			o.Kind, o.Detail = OutcomeViolation,
				fmt.Sprintf("value does not record an explicit-offset ISO-8601 instant: %q", node.Value)
		}
		eval.add(o)
	}
}

// parseTemporalInstant accepts only instants with an explicit offset: the
// RFC3339 grammar requires it, so "2026-01-01T00:00:00Z" holds and
// "2026-01-01T00:00:00" or "yesterday" do not.
func parseTemporalInstant(v string) bool {
	_, err := time.Parse(time.RFC3339, v)
	return err == nil
}

// evaluateClosedEnumSequences implements the reconciled OBS-4:3-C /
// OBS-4:4-C obligation (single obligation per ECOS-F:5:0 D-3): every
// element of a Sequence-of-ClosedEnumValue field must record a ratified
// closed-set member.
func (e *Engine) evaluateClosedEnumSequences(eval *Evaluation, ce *ClassEntry, obj *yaml.Node) {
	for i := range ce.Fields {
		f := &ce.Fields[i]
		if f.Type != "Sequence" || f.ElementType != "ClosedEnumValue" {
			continue
		}
		node, present := fieldValueNode(obj, f.Name)
		if !present {
			continue
		}
		o := Outcome{
			Surface:     fmt.Sprintf("field/%s", f.Name),
			Rule:        "OBS-4:3-C",
			Field:       f.Name,
			Disposition: DispRouted,
			OwningADR:   fieldADR(f, ce.OwningADR),
			Detail:      "reconciled obligation OBS-4:3-C / OBS-4:4-C (ECOS-F:5:0 D-3 §2); elements must record ratified closed-set members",
		}
		o.Kind = enumSequenceOutcome(node, f)
		eval.add(o)
	}
}

// enumSequenceOutcome aggregates element semantics deterministically:
// any VIOLATION dominates, then any NOT-EVALUABLE, else PASS.
func enumSequenceOutcome(node *yaml.Node, f *registergen.Field) OutcomeKind {
	if isNull(node) {
		return OutcomePass
	}
	if node.Kind != yaml.SequenceNode {
		return OutcomeViolation
	}
	if len(f.Enum) == 0 {
		return OutcomeNotEvaluable
	}
	sawNotEvaluable := false
	for _, el := range node.Content {
		switch elementOutcome(el, f) {
		case OutcomeViolation:
			return OutcomeViolation
		case OutcomeNotEvaluable:
			sawNotEvaluable = true
		}
	}
	if sawNotEvaluable {
		return OutcomeNotEvaluable
	}
	return OutcomePass
}

// elementOutcome applies the locked element semantics: scalar → member
// check; mapping with exactly one scalar value → member check; mapping
// with no scalar value → violation; mapping with two or more → not
// evaluable (no ratified element key).
func elementOutcome(el *yaml.Node, f *registergen.Field) OutcomeKind {
	switch el.Kind {
	case yaml.ScalarNode:
		if isMember(el.Value, f.Enum) {
			return OutcomePass
		}
		return OutcomeViolation
	case yaml.MappingNode:
		var scalars []string
		for i := 1; i < len(el.Content); i += 2 {
			if el.Content[i].Kind == yaml.ScalarNode && !isNull(el.Content[i]) {
				scalars = append(scalars, el.Content[i].Value)
			}
		}
		switch {
		case len(scalars) == 1:
			if isMember(scalars[0], f.Enum) {
				return OutcomePass
			}
			return OutcomeViolation
		case len(scalars) == 0:
			return OutcomeViolation
		default:
			return OutcomeNotEvaluable
		}
	default:
		return OutcomeViolation
	}
}

func isMember(v string, enum []string) bool {
	for _, m := range enum {
		if v == m {
			return true
		}
	}
	return false
}

// evaluateIdentity implements IR-1 identity invariants node-level: the
// register-marked identity field must occur exactly once with a non-null
// value. Duplicate keys are invisible to map decoding (last wins) but are
// genuine Layer-2 semantic detections.
func (e *Engine) evaluateIdentity(eval *Evaluation, ce *ClassEntry, entry InvariantEntry, obj *yaml.Node) {
	o := Outcome{
		Surface:     invariantSurface(ce, entry),
		Rule:        entry.ID,
		Field:       ce.IdentityField().Name,
		Kind:        OutcomePass,
		Disposition: DispDirect,
		OwningADR:   entry.OwningADR,
	}
	count, value := 0, ""
	for i := 0; i+1 < len(obj.Content); i += 2 {
		if obj.Content[i].Value == ce.IdentityField().Name {
			count++
			if obj.Content[i+1].Kind == yaml.ScalarNode {
				value = strings.TrimSpace(obj.Content[i+1].Value)
			}
		}
	}
	switch {
	case count == 0:
		o.Kind, o.Detail = OutcomeViolation, "identity field absent"
	case count > 1:
		o.Kind, o.Detail = OutcomeViolation,
			fmt.Sprintf("identity key recorded %d times at node level (duplicate keys are layer-2 detections; map decoding accepts them)", count)
	case isNullScalar(value):
		o.Kind, o.Detail = OutcomeViolation, "identity value is null or empty"
	default:
		o.Kind, o.Detail = OutcomePass, fmt.Sprintf("single canonical identity: %s", value)
	}
	eval.add(o)
}

// evaluateReferencesNeverEmbed implements IR-3-lineage invariants: every
// declared reference field carries RecordReference mappings only.
func (e *Engine) evaluateReferencesNeverEmbed(eval *Evaluation, ce *ClassEntry, entry InvariantEntry, obj *yaml.Node) {
	for i := range ce.Fields {
		f := &ce.Fields[i]
		if !isReferenceField(f) {
			continue
		}
		node, present := fieldValueNode(obj, f.Name)
		if !present {
			continue
		}
		o := Outcome{
			Surface:     invariantSurface(ce, entry),
			Rule:        entry.ID,
			Field:       f.Name,
			Disposition: DispDirect,
			OwningADR:   entry.OwningADR,
		}
		o.Kind, o.Detail = referenceCarriageOutcome(node)
		eval.add(o)
	}
}

// referenceCarriageOutcome classifies one declared reference value:
// null is permitted by cardinality; a {target_class, identifier} mapping
// is a typed reference; anything else embeds content the register does
// not carry.
func referenceCarriageOutcome(node *yaml.Node) (OutcomeKind, string) {
	if isNull(node) {
		return OutcomePass, "explicit null; permitted by field cardinality"
	}
	switch node.Kind {
	case yaml.MappingNode:
		if isReferenceMapping(node) {
			return OutcomePass, fmt.Sprintf("typed reference: %s/%s",
				scalarChild(node, "target_class"), scalarChild(node, "identifier"))
		}
		return OutcomeViolation, "declared reference field carries a mapping that is not a RecordReference"
	case yaml.SequenceNode:
		for _, el := range node.Content {
			if isNull(el) {
				continue
			}
			if el.Kind != yaml.MappingNode || !isReferenceMapping(el) {
				return OutcomeViolation, "declared reference set carries a non-reference element"
			}
		}
		return OutcomePass, fmt.Sprintf("typed reference set of %d references", len(node.Content))
	default:
		return OutcomeViolation, "declared reference field carries embedded scalar content"
	}
}

func isReferenceField(f *registergen.Field) bool {
	return f.Type == "RecordReference" || f.Type == "RecordReferenceSet"
}

func isReferenceMapping(m *yaml.Node) bool {
	tc := scalarChild(m, "target_class")
	id := scalarChild(m, "identifier")
	return tc != "" && id != ""
}

// evaluateEpistemicKey implements epistemic-key prohibitions: the
// prohibited key must not occur in the object tree, except where the class
// contract itself declares it as a top-level field (FA-ASSERTION
// legitimately carries Fact Status; the boundary invariants do not).
func (e *Engine) evaluateEpistemicKey(eval *Evaluation, ce *ClassEntry, entry InvariantEntry, obj *yaml.Node) {
	o := Outcome{
		Surface:     invariantSurface(ce, entry),
		Rule:        entry.ID,
		Field:       "Fact Status",
		Kind:        OutcomePass,
		Disposition: DispDirect,
		OwningADR:   entry.OwningADR,
	}
	const prohibited = "Fact Status"
	declaredTopLevel := false
	for i := range ce.Fields {
		if ce.Fields[i].Name == prohibited {
			declaredTopLevel = true
			break
		}
	}
	var hits []string
	walkMappings(obj, func(m *yaml.Node, path string, isRoot bool) {
		for i := 0; i+1 < len(m.Content); i += 2 {
			if m.Content[i].Value != prohibited {
				continue
			}
			if isRoot && declaredTopLevel {
				continue
			}
			hits = append(hits, path+"/"+prohibited)
		}
	})
	if len(hits) > 0 {
		o.Kind, o.Detail = OutcomeViolation,
			fmt.Sprintf("prohibited epistemic key %q recorded at: %s", prohibited, strings.Join(hits, "; "))
	} else {
		o.Kind, o.Detail = OutcomePass,
			fmt.Sprintf("prohibited epistemic key %q absent from the object tree", prohibited)
	}
	eval.add(o)
}

// walkMappings visits every mapping node of the tree in deterministic
// order, including the root.
func walkMappings(node *yaml.Node, visit func(m *yaml.Node, path string, isRoot bool)) {
	var walk func(n *yaml.Node, path string, isRoot bool)
	walk = func(n *yaml.Node, path string, isRoot bool) {
		if n == nil {
			return
		}
		if n.Kind == yaml.MappingNode {
			visit(n, path, isRoot)
			for i := 0; i+1 < len(n.Content); i += 2 {
				walk(n.Content[i+1], path+"/"+n.Content[i].Value, false)
			}
			return
		}
		if n.Kind == yaml.SequenceNode {
			for j, el := range n.Content {
				walk(el, fmt.Sprintf("%s[%d]", path, j), false)
			}
		}
	}
	walk(node, "", true)
}

var minRefsPattern = regexp.MustCompile(`references its (.+?) at minimum`)

// evaluateMinimumRefs implements "Minimum surfaces" invariants: the record
// must reference its declared minimum reference set. The set is parsed
// from the register rule text; an unparseable rule is recorded
// doctrine-bound (deterministic), never guessed.
func (e *Engine) evaluateMinimumRefs(eval *Evaluation, ce *ClassEntry, entry InvariantEntry, obj *yaml.Node) {
	o := Outcome{
		Surface:     invariantSurface(ce, entry),
		Rule:        entry.ID,
		Disposition: DispDirect,
		OwningADR:   entry.OwningADR,
	}
	m := minRefsPattern.FindStringSubmatch(entry.Rule)
	if m == nil {
		o.Kind = OutcomeNotEvaluable
		o.Disposition = DispDoctrineBound
		o.Detail = "minimum reference set not mechanically parseable from rule text; recorded doctrine-bound"
		eval.add(o)
		return
	}
	fields := splitFieldList(m[1])
	var missing, unbound []string
	for _, name := range fields {
		node, present := fieldValueNode(obj, name)
		declared := false
		for i := range ce.Fields {
			if ce.Fields[i].Name == name {
				declared = true
				break
			}
		}
		if !declared {
			// Rule prose names no declared field (e.g. "Supporting
			// Evidence", which the register text itself resolves as a
			// combination of supporting surfaces). Binding would be
			// guessing; the surface is withheld, never violated.
			unbound = append(unbound, name)
			continue
		}
		if !present || isNull(node) {
			missing = append(missing, name)
		}
	}
	switch {
	case len(missing) > 0:
		o.Kind, o.Detail = OutcomeViolation,
			fmt.Sprintf("minimum reference surfaces absent or null: %s", strings.Join(missing, ", "))
	case len(unbound) > 0:
		o.Kind = OutcomeNotEvaluable
		o.Detail = fmt.Sprintf("minimum-surfaces prose names with no declared field are not mechanically bindable: %s (combination semantics; evaluation withheld, recorded, never guessed)",
			strings.Join(unbound, ", "))
	default:
		o.Kind, o.Detail = OutcomePass,
			fmt.Sprintf("minimum reference surfaces present: %s", strings.Join(fields, ", "))
	}
	eval.add(o)
}

// splitFieldList parses "Subject, Supporting Evidence, Reason and
// Evaluation Window" into field names.
func splitFieldList(s string) []string {
	s = strings.ReplaceAll(s, ", and ", ", ")
	s = strings.ReplaceAll(s, " and ", ", ")
	var out []string
	for _, part := range strings.Split(s, ", ") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

var corpusUniquePattern = regexp.MustCompile(`^One record per \(([^)]+)\)`)

// evaluateCorpusUnique implements "One record per (…)" invariants: the
// composite key must identify at most one realised record in the supplied
// view. Order-independent: every record sharing the key receives a
// violation when evaluated. Without a view the surface is not evaluable.
func (e *Engine) evaluateCorpusUnique(eval *Evaluation, ce *ClassEntry, entry InvariantEntry, obj *yaml.Node, view *CorpusView) {
	o := Outcome{
		Surface:     invariantSurface(ce, entry),
		Rule:        entry.ID,
		Disposition: DispCorpus,
		OwningADR:   entry.OwningADR,
	}
	m := corpusUniquePattern.FindStringSubmatch(strings.Split(entry.Rule, "\n")[0])
	if m == nil {
		o.Kind = OutcomeNotEvaluable
		o.Disposition = DispDoctrineBound
		o.Detail = "composite key not mechanically parseable from rule text; recorded doctrine-bound"
		eval.add(o)
		return
	}
	if view == nil {
		o.Kind, o.Detail = OutcomeNotEvaluable, "no corpus view supplied; composite uniqueness not evaluated"
		eval.add(o)
		return
	}
	keys := splitFieldList(m[1])
	self := compositeKey(obj, keys)
	duplicates := 0
	for _, vd := range view.Documents(ce.ID) {
		if compositeKey(vd.Object, keys) == self {
			duplicates++
		}
	}
	o.Field = strings.Join(keys, ", ")
	if duplicates >= 2 {
		o.Kind, o.Detail = OutcomeViolation,
			fmt.Sprintf("composite key (%s) is shared by %d realised records in the corpus view", self, duplicates)
	} else {
		o.Kind, o.Detail = OutcomePass,
			fmt.Sprintf("composite key (%s) identifies exactly one realised record", self)
	}
	eval.add(o)
}

// compositeKey renders the ordered field-name=value key of a mapping.
func compositeKey(m *yaml.Node, keys []string) string {
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+lastScalarValue(m, k))
	}
	return strings.Join(parts, ", ")
}

// evaluateGhosts implements the OBS-V-01-D posture: against a supplied
// view, every typed reference is resolved; unresolved targets are observed
// as proposals (Engines Propose, Governance Decides; G-7 A-3). The engine
// never corrects, never alters layer-1 admission, and mandates no semantic
// outcome. Without a view the surface is skipped (summary counts zero).
func (e *Engine) evaluateGhosts(eval *Evaluation, ce *ClassEntry, obj *yaml.Node, view *CorpusView) (evaluated, unresolved int) {
	if view == nil {
		return 0, 0
	}
	for i := range ce.Fields {
		f := &ce.Fields[i]
		if !isReferenceField(f) {
			continue
		}
		node, present := fieldValueNode(obj, f.Name)
		if !present || isNull(node) {
			continue
		}
		var refs []*yaml.Node
		switch node.Kind {
		case yaml.MappingNode:
			if isReferenceMapping(node) {
				refs = append(refs, node)
			}
		case yaml.SequenceNode:
			for _, el := range node.Content {
				if !isNull(el) && el.Kind == yaml.MappingNode && isReferenceMapping(el) {
					refs = append(refs, el)
				}
			}
		}
		for j, ref := range refs {
			target := scalarChild(ref, "target_class")
			identifier := scalarChild(ref, "identifier")
			evaluated++
			if view.Resolved(target, identifier) {
				continue
			}
			unresolved++
			eval.add(Outcome{
				Surface:     fmt.Sprintf("ghost/%s[%d]", f.Name, j),
				Rule:        "OBS-V-01-D",
				Field:       f.Name,
				Kind:        OutcomeObservation,
				Disposition: DispObservation,
				OwningADR:   fieldADR(f, ce.OwningADR),
				Detail: fmt.Sprintf(
					"typed reference %s/%s resolves to no realised record in the supplied corpus view; recorded as a proposal (Engines Propose, Governance Decides; G-7 A-3); layer-1 admission unchanged",
					target, identifier),
			})
		}
	}
	return evaluated, unresolved
}

// fieldValueNode returns the value node for a top-level object key.
func fieldValueNode(obj *yaml.Node, key string) (*yaml.Node, bool) {
	for i := 0; i+1 < len(obj.Content); i += 2 {
		if obj.Content[i].Value == key {
			return obj.Content[i+1], true
		}
	}
	return nil, false
}

// scalarChild returns a direct scalar child value of a mapping node.
func scalarChild(m *yaml.Node, key string) string {
	return lastScalarValue(m, key)
}

func isNull(n *yaml.Node) bool {
	return n != nil && n.Kind == yaml.ScalarNode && n.Tag == "!!null"
}

func isNullScalar(v string) bool { return v == "" }

func invariantSurface(ce *ClassEntry, entry InvariantEntry) string {
	return fmt.Sprintf("invariant/%s/%s", ce.ID, entry.ID)
}

// fieldADR carries the field's own register ADR lineage when present,
// falling back to the class owning ADR (several routed-obligation fields —
// e.g. Act Recorded At, Roles — carry their lineage at class level).
func fieldADR(f *registergen.Field, classADR string) string {
	if f.OwningADR != "" {
		return f.OwningADR
	}
	return classADR
}
