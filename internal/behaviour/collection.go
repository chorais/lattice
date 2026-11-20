package behaviour

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/semantic"
)

// B-4 Collection Behaviour (FA-COLLECTION; ADR-0125).
//
// Collection behaviour is curation behaviour. Membership is never a
// mutation, an ownership grant or an authority grant; containment is not
// a relationship; the System Id is immutable and never re-pointed
// (ADR-0125 D-6/D-8).

// membershipTypes is the register Membership Rules enum (ADR-0125 D-6).
var membershipTypes = map[string]bool{
	"Manual":        true,
	"Rule Derived":  true,
	"Query Derived": true,
	"Hybrid":        true,
}

// memberClasses is the closed member class set. Perspectives, Lenses,
// Vocabulary entries, Understanding Events and other Collections are never
// members (ADR-0125 member discipline).
var memberClasses = map[string]bool{
	"FA-ASSERTION":    true,
	"FA-RELATIONSHIP": true,
	"FA-ENGRAM":       true,
}

// collectionScopes is the register Scope enum (ADR-0125 D-6).
var collectionScopes = map[string]bool{
	"Personal":     true,
	"Project":      true,
	"Organisation": true,
	"Mesh":         true,
}

// collectionLifecycleSet is the register Lifecycle enum (ADR-0125 D-7).
var collectionLifecycleSet = map[string]bool{
	"Draft":      true,
	"Active":     true,
	"Restricted": true,
	"Archived":   true,
	"Retired":    true,
}

// collectionOutcome is a small constructor for collection outcomes.
func collectionOutcome(surface, rule string, kind semantic.OutcomeKind, detail string) semantic.Outcome {
	return semantic.Outcome{
		Surface:     surface,
		Rule:        rule,
		Kind:        kind,
		Disposition: DispCollectionEvaluation,
		OwningADR:   "ADR-0125",
		Detail:      detail,
	}
}

// collectionResolved reports whether the evaluated collection is resolved
// in the supplied view (ghost posture G-7 A-3: with a view, unresolved
// records are observed as proposals; without a view, resolution cannot be
// established and is observed, never claimed).
func (r *Runtime) collectionResolved(eval *Evaluation, view *semantic.CorpusView) bool {
	if view == nil {
		return false
	}
	return view.Resolved("FA-COLLECTION", eval.Identity)
}

// collectionMembership evaluates MEMBERSHIP (B-4). Params: target_class,
// identifier, membership_type.
func (r *Runtime) collectionMembership(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "collection/membership"
	targetClass := action.Params["target_class"]
	identifier := action.Params["identifier"]
	membershipType := action.Params["membership_type"]

	if !membershipTypes[membershipType] {
		eval.add(collectionOutcome(surface, "CB-MEMBERSHIP-TYPE", semantic.OutcomeViolation,
			fmt.Sprintf("membership type %q is not a member of the register Membership Rules enum (ADR-0125 D-6)", membershipType)))
		return
	}
	if !memberClasses[targetClass] {
		eval.add(collectionOutcome(surface, "CB-MEMBER-TYPE", semantic.OutcomeViolation,
			fmt.Sprintf("class %q is not a member class; Perspectives, Lenses, Vocabulary entries, Understanding Events and Collections are never members (ADR-0125)", targetClass)))
		return
	}
	if identifier == "" {
		eval.add(collectionOutcome(surface, "CB-MEMBER-IDENTITY", semantic.OutcomeViolation,
			"membership admission requires a member identifier (ADR-0125 D-6 Identity)"))
		return
	}
	if !r.collectionResolved(eval, view) {
		eval.add(collectionOutcome(surface, "CB-COLLECTION-UNRESOLVED", semantic.OutcomeObservation,
			fmt.Sprintf("collection %s is not resolved in the supplied view; membership evaluation is observed, not adjudicated (ghost posture, G-7 A-3)", eval.Identity)))
		return
	}
	if view != nil && !view.Resolved(targetClass, identifier) {
		eval.add(collectionOutcome(surface, "CB-MEMBER-UNRESOLVED", semantic.OutcomeObservation,
			fmt.Sprintf("member %s/%s is not resolved in the supplied view; membership admission is observed as a proposal (ghost posture, G-7 A-3)", targetClass, identifier)))
		return
	}
	eval.add(collectionOutcome(surface, "CB-MEMBERSHIP-LAWFUL", semantic.OutcomePass,
		fmt.Sprintf("membership admission %s/%s (type %q) is curation-lawful (ADR-0125)", targetClass, identifier, membershipType)))
	eval.propose(Proposal{
		Type:       "MEMBERSHIP-ADMISSION",
		Subject:    eval.Identity,
		Governance: false,
		Detail:     fmt.Sprintf("membership admission %s/%s recorded as a curation act; membership is never a mutation, an ownership grant or an authority grant (ADR-0125)", targetClass, identifier),
	})
}

// lineageParent returns the recorded Parent Collection identifier of a
// collection object ("" when none is recorded).
func lineageParent(obj *yaml.Node) string {
	lineage := mappingValue(obj, "Lineage")
	if lineage == nil || lineage.Kind != yaml.MappingNode {
		return ""
	}
	n := mappingValue(lineage, "Parent Collection")
	if n == nil {
		return ""
	}
	switch n.Kind {
	case yaml.ScalarNode:
		return strings.TrimSpace(n.Value)
	case yaml.MappingNode:
		return mappingScalar(n, "identifier")
	default:
		return ""
	}
}

// collectionParent evaluates PARENT (B-4). Params: identifier (proposed
// parent collection).
func (r *Runtime) collectionParent(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	parent := action.Params["identifier"]
	surface := "collection/parentage"

	if parent == eval.Identity {
		eval.add(collectionOutcome(surface, "CB-PARENT-SELF", semantic.OutcomeViolation,
			"a collection may not be its own parent (ADR-0125 D-8)"))
		return
	}
	if recorded := lineageParent(obj); recorded != "" {
		eval.add(collectionOutcome(surface, "CB-PARENT-SINGLE", semantic.OutcomeViolation,
			fmt.Sprintf("a collection has at most one parent; Parent Collection %q is already recorded in Lineage (ADR-0125 D-8)", recorded)))
		return
	}
	if view == nil {
		eval.add(collectionOutcome(surface, "CB-PARENT-UNRESOLVED", semantic.OutcomeObservation,
			"no realised-record view was supplied; parent resolution cannot be established and is observed, never claimed (ghost posture, G-7 A-3)"))
		return
	}
	// Cycle walk over the recorded parent chains in the view.
	walked := map[string]bool{eval.Identity: true}
	current := parent
	for current != "" {
		if current == eval.Identity {
			eval.add(collectionOutcome(surface, "CB-PARENT-CYCLIC", semantic.OutcomeViolation,
				fmt.Sprintf("parent assignment %s → %s would form a containment cycle (ADR-0125 D-8)", eval.Identity, parent)))
			return
		}
		if walked[current] {
			eval.add(collectionOutcome(surface, "CB-PARENT-CYCLIC", semantic.OutcomeViolation,
				fmt.Sprintf("parent assignment %s → %s walks an existing containment cycle (ADR-0125 D-8)", eval.Identity, parent)))
			return
		}
		walked[current] = true
		doc := findDoc(view, "FA-COLLECTION", current)
		if doc == nil {
			eval.add(collectionOutcome(surface, "CB-PARENT-UNRESOLVED", semantic.OutcomeObservation,
				fmt.Sprintf("parent collection %s is not resolved in the supplied view; parentage is observed as a proposal (ghost posture, G-7 A-3)", current)))
			return
		}
		current = lineageParent(doc.Object)
	}
	eval.add(collectionOutcome(surface, "CB-PARENT-LAWFUL", semantic.OutcomePass,
		fmt.Sprintf("parent assignment %s → %s is containment-lawful (ADR-0125 D-8)", eval.Identity, parent)))
	eval.propose(Proposal{
		Type:       "HIERARCHY-ASSIGNMENT",
		Subject:    eval.Identity,
		Governance: false,
		Detail:     fmt.Sprintf("hierarchy assignment %s → %s recorded as a curation act; containment is not a relationship (ADR-0125 D-8)", eval.Identity, parent),
	})
}

// splitList parses a comma-separated action parameter into fields.
func splitList(raw string) []string {
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, strings.TrimSpace(p))
	}
	return out
}

// collectionSplit evaluates SPLIT (B-4). Params: successors, purposes,
// scopes (comma-separated parallel lists).
func (r *Runtime) collectionSplit(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "collection/split"
	successors := splitList(action.Params["successors"])
	purposes := splitList(action.Params["purposes"])
	scopes := splitList(action.Params["scopes"])

	lawful := true
	for _, s := range successors {
		if s == eval.Identity {
			eval.add(collectionOutcome(surface, "CB-SPLIT-IDENTITY", semantic.OutcomeViolation,
				"a successor collection may never re-point the source System Id; the System Id is immutable (ADR-0125 D-6 Identity)"))
			lawful = false
		}
	}
	if len(successors) != len(purposes) || len(successors) != len(scopes) {
		eval.add(collectionOutcome(surface, "CB-SPLIT-PURPOSE", semantic.OutcomeViolation,
			fmt.Sprintf("split partitions are parallel lists (successors=%d purposes=%d scopes=%d); each successor requires a purpose (ADR-0125 D-6 Purpose) and a scope",
				len(successors), len(purposes), len(scopes))))
		lawful = false
	} else {
		for _, p := range purposes {
			if p == "" {
				eval.add(collectionOutcome(surface, "CB-SPLIT-PURPOSE", semantic.OutcomeViolation,
					"each successor collection requires a Purpose; Purpose is mandatory (ADR-0125 D-6)"))
				lawful = false
			}
		}
		for _, sc := range scopes {
			if !collectionScopes[sc] {
				eval.add(collectionOutcome(surface, "CB-SPLIT-SCOPE", semantic.OutcomeViolation,
					fmt.Sprintf("successor scope %q is not a member of the register Scope enum (ADR-0125 D-6)", sc)))
				lawful = false
			}
		}
	}
	// Lifecycle gating of split is not ratified; the precondition is
	// recorded as withheld, never as satisfied.
	eval.add(collectionOutcome(surface, "CB-SPLIT-LIFECYCLE-PRECONDITION", semantic.OutcomeNotEvaluable,
		"no ratified lifecycle gating exists for split; the precondition evaluation is withheld and recorded (ADR-0125 D-7)"))
	if !lawful {
		return
	}
	eval.add(collectionOutcome(surface, "CB-SPLIT-LAWFUL", semantic.OutcomePass,
		fmt.Sprintf("split into %d successors is partition-lawful (ADR-0125 D-8)", len(successors))))
	eval.propose(Proposal{
		Type:       "SPLIT-PARTITION",
		Subject:    eval.Identity,
		Governance: false,
		Detail:     fmt.Sprintf("split partition proposed (successors %v); a split operates on membership references, artefacts are unchanged, and successors record Split From lineage (ECOS-F:8.11; ADR-0125 D-8)", successors),
	})
}

// collectionMerge evaluates MERGE (B-4). Params: sources, successor,
// purpose, scope.
func (r *Runtime) collectionMerge(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "collection/merge"
	sources := splitList(action.Params["sources"])
	successor := action.Params["successor"]
	purpose := action.Params["purpose"]
	scope := action.Params["scope"]

	for _, s := range sources {
		if s == successor {
			eval.add(collectionOutcome(surface, "CB-MERGE-IDENTITY", semantic.OutcomeViolation,
				"a merge successor may not also be a merge source (ADR-0125 D-8)"))
			return
		}
	}
	if purpose == "" {
		eval.add(collectionOutcome(surface, "CB-MERGE-PURPOSE", semantic.OutcomeViolation,
			"the successor collection requires a Purpose; Purpose is mandatory (ADR-0125 D-6)"))
		return
	}
	if !collectionScopes[scope] {
		eval.add(collectionOutcome(surface, "CB-MERGE-SCOPE", semantic.OutcomeViolation,
			fmt.Sprintf("successor scope %q is not a member of the register Scope enum (ADR-0125 D-6)", scope)))
		return
	}
	for _, s := range sources {
		if view != nil && view.Resolved("FA-COLLECTION", s) {
			continue
		}
		eval.add(collectionOutcome(surface, "CB-MERGE-SOURCE-UNRESOLVED", semantic.OutcomeObservation,
			fmt.Sprintf("merge source %s is not resolved in the supplied view; merge combination is observed as a proposal (ghost posture, G-7 A-3)", s)))
		return
	}
	eval.add(collectionOutcome(surface, "CB-MERGE-LAWFUL", semantic.OutcomePass,
		fmt.Sprintf("merge of %d sources into successor %s is combination-lawful (ADR-0125 D-8)", len(sources), successor)))
	eval.propose(Proposal{
		Type:       "MERGE-COMBINATION",
		Subject:    eval.Identity,
		Governance: false,
		Detail:     fmt.Sprintf("merge combination proposed (sources %v → successor %s); the successor records Merged From, Supersedes and Derived From lineage (ADR-0125 D-8)", sources, successor),
	})
}

// collectionLifecycle evaluates LIFECYCLE (B-4). Params: to (target
// lifecycle state).
func (r *Runtime) collectionLifecycle(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	current := lastScalarValue(obj, "Lifecycle")
	to := action.Params["to"]
	surface := "collection/lifecycle"

	if !collectionLifecycleSet[to] {
		eval.add(collectionOutcome(surface, "CB-LIFECYCLE-MEMBERSHIP", semantic.OutcomeViolation,
			fmt.Sprintf("target state %q is not a member of the collection lifecycle set (ADR-0125 D-7)", to)))
		return
	}
	if current == "Retired" {
		eval.add(collectionOutcome(surface, "CB-LIFECYCLE-TERMINAL", semantic.OutcomeViolation,
			"Retired is terminal; no lifecycle edge leaves it (ADR-0125 D-7)"))
		return
	}
	switch {
	case to == "Restricted" || to == "Archived" || to == "Retired":
		eval.add(collectionOutcome(surface, "CB-LIFECYCLE-LAWFUL", semantic.OutcomePass,
			fmt.Sprintf("lifecycle transition %s → %s is governance-informed (ADR-0125 D-7)", current, to)))
		eval.propose(Proposal{
			Type:       "COLLECTION-LIFECYCLE",
			Subject:    eval.Identity,
			Governance: true,
			Detail:     fmt.Sprintf("collection lifecycle transition %s → %s proposed for governance determination (ADR-0125 D-7)", current, to),
		})
	case current == "Draft" && to == "Active":
		eval.add(collectionOutcome(surface, "CB-LIFECYCLE-LAWFUL", semantic.OutcomePass,
			"lifecycle transition Draft → Active is lawful activation (ADR-0125 D-7)"))
		eval.propose(Proposal{
			Type:       "COLLECTION-LIFECYCLE",
			Subject:    eval.Identity,
			Governance: true,
			Detail:     "collection activation Draft → Active proposed for governance determination (ADR-0125 D-7)",
		})
	default:
		eval.add(collectionOutcome(surface, "CB-LIFECYCLE-EDGE", semantic.OutcomeNotEvaluable,
			fmt.Sprintf("lifecycle edge %s → %s has no ratified adjacency; the transition is recorded as withheld (CAND-0136 lineage; ADR-0125 D-7)", current, to)))
	}
}

// collectionLineageConsistency evaluates LINEAGE-CONSISTENCY (B-4) over
// the realised-record view: no collection may be its own parent and no
// containment cycle may exist.
func (r *Runtime) collectionLineageConsistency(eval *Evaluation, obj *yaml.Node, view *semantic.CorpusView, action Action) {
	surface := "collection/lineage"
	if view == nil {
		eval.add(collectionOutcome(surface, "CB-LINEAGE-NO-VIEW", semantic.OutcomeNotEvaluable,
			"no realised-record view was supplied; lineage consistency is defined only against a supplied view"))
		return
	}
	for _, d := range view.Documents("FA-COLLECTION") {
		parent := lineageParent(d.Object)
		if parent == "" || parent != d.Identity {
			continue
		}
		eval.add(collectionOutcome(surface, "CB-LINEAGE-SELF-PARENT", semantic.OutcomeViolation,
			fmt.Sprintf("collection %s is recorded as its own parent (ADR-0125 D-8)", d.Identity)))
		return
	}
	// Cycle walk from every collection with a parent.
	for _, d := range view.Documents("FA-COLLECTION") {
		start := lineageParent(d.Object)
		if start == "" {
			continue
		}
		walked := map[string]bool{d.Identity: true}
		current := start
		for current != "" {
			if current == d.Identity {
				eval.add(collectionOutcome(surface, "CB-LINEAGE-CYCLIC", semantic.OutcomeViolation,
					fmt.Sprintf("containment cycle reaches collection %s (ADR-0125 D-8)", d.Identity)))
				return
			}
			if walked[current] {
				break
			}
			walked[current] = true
			doc := findDoc(view, "FA-COLLECTION", current)
			if doc == nil {
				break
			}
			current = lineageParent(doc.Object)
		}
	}
	eval.add(collectionOutcome(surface, "CB-LINEAGE-LAWFUL", semantic.OutcomePass,
		"recorded lineage is consistent: no self-parent and no containment cycle (ADR-0125 D-8)"))
}
