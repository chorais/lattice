// Perspective Initial Working Set Formation — the WS-C M-C1-2 realisation of
// the DG-10 runtime stage RS-4 (Initial Working Set; owner WS-C-1 per the
// DG-10 Runtime Mapping), under AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 and
// its ADDENDUM-03 (M-C1-2 Initial Working Set Formation).
//
// M-C1-2 scope: Initial Working Set Selection · Attribution · Replay ·
// Selection Explanation · Perspective Selection Influence (ADDENDUM-03 §2).
// The milestone's purpose is the first observable behavioural divergence of
// ECOS-F:15: differing Perspectives may legitimately produce differing
// Initial Working Sets over the same visible corpus — without changing
// truth, visibility, confidence or governance (ADDENDUM-03 §14).
//
// Core principle (ADDENDUM-03 §3; DG-06 DP-P2 P-1): Perspective influences
// selection; Perspective does not create truth. The working set may change;
// the underlying record corpus may not.
//
// Discipline (binding throughout):
//
//	IWS-2 / DG-09: the visible corpus is declared by the caller and is
//	  consumed as given — the runtime never widens, queries or re-derives it.
//	  The declared corpus is the selection universe, so "all selected items
//	  must exist in the visible corpus before selection" holds by
//	  construction. The stage performs no store reads and no store writes:
//	  the working set is a condition, never a record (the M-C1-1 derived-
//	  replay posture, MC11-F4, carried forward).
//	IWS-1: the working set is Perspective-influenced, never
//	  Perspective-created — selection directives may only include, exclude
//	  or prioritise items already in the visible corpus.
//	IWS-4 / PC-2: the stage structurally exposes no visibility-expansion,
//	  record-creation, knowledge-creation or governance surface; no field by
//	  which a working set could widen visibility or mint a record exists.
//	Selection carriage ("Selection" Configuration key) is an implementation
//	  posture — the ratified perspective configuration vocabulary is deferred
//	  (contract deferral note; CAND-0118/CAND-0126). The carriage is a closed
//	  surface {Effect, Class, Identifier} with a closed effect set
//	  {Include, Exclude, Prioritise}; the Weight effect is deliberately
//	  absent until M-C1-3 (Perspective Confidence Application) and is
//	  refused typed if declared — no premature confidence behaviour.
//	First-applicable-rule-wins: a corpus item's disposition is decided by
//	  the first declared rule whose selectors match it; unmatched items carry
//	  the default posture — the full visible corpus, unprioritised, in
//	  declared order (canonical behaviour retained; RAT-C1-2-D4). Explicit
//	  None (no execution) resolves to the same default posture, disclosed as
//	  such (DG-06 DP-P9; ADR-0123 D-6; RAT-C1-2-D1).
//	Replay (PC-3): the working set digest and the selection matrix are
//	  canonical functions of the persisted record, the invocation inputs and
//	  the declared corpus alone — identical inputs reproduce the identical
//	  working set, with every included and excluded item explained (D4:
//	  "why is this item here? why is this item absent?" answerable without
//	  external reconstruction).
package perspective

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// selectionCarriageKey is the M-C1-2 Configuration carriage key for the
// perspective's declared selection rules (implementation posture, disclosed
// in the milestone verification report — vocabulary deferred;
// CAND-0118/CAND-0126).
const selectionCarriageKey = "Selection"

// Closed effect set of the M-C1-2 selection carriage (IWS-3: Include ·
// Exclude · Prioritise). Weight is not a selection effect: perspective
// weighting is realised by the M-C1-3 Perspective Confidence Profile
// carriage over the admitted corpus (confidence.go; DP-P6 action-scoped)
// and is refused typed here.
const (
	SelectionInclude    = "Include"
	SelectionExclude    = "Exclude"
	SelectionPrioritise = "Prioritise"
)

var selectionEffects = map[string]bool{
	SelectionInclude:    true,
	SelectionExclude:    true,
	SelectionPrioritise: true,
}

// Closed dispositions of a selection outcome (the matrix "Included?" axis).
const (
	DispositionDefault      = "Default"
	DispositionInclude      = "Include"
	DispositionPrioritise   = "Prioritise"
	DispositionExcluded     = "Exclude"
	DispositionExplicitNone = "Explicit None"
)

// selectionRule is one declared selection rule of the perspective's
// selection carriage, in declared order (first-applicable-rule-wins).
type selectionRule struct {
	Effect     string
	Class      string // optional selector: exact target-class match
	Identifier string // optional selector: exact identifier match
	Index      int    // 1-based declared position
}

// selectionCarriage parses the declared selection rules from the executed
// perspective's Configuration. Absence of the carriage key is a legitimate
// posture: the perspective exerts no selection influence and the working set
// carries the default posture over the whole visible corpus — never inferred
// or defaulted into a directive. A present carriage must be a sequence of
// mappings over the closed key set {Effect, Class, Identifier}; Effect must
// be a member of the closed effect set; at least one selector must be
// non-empty (a rule matching everything would be an undisclosed
// whole-corpus override — the default posture is the only whole-corpus
// posture, and it is disclosed as such).
func selectionCarriage(cfg map[string]any) ([]selectionRule, error) {
	raw, ok := cfg[selectionCarriageKey]
	if !ok {
		return nil, nil
	}
	items, ok := raw.([]any)
	if !ok {
		return nil, store.ET1("working-set", "", "Configuration",
			"perspective selection carriage must be a sequence of selection rules (WS-C-M2-D1; AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-03 §6)")
	}
	rules := make([]selectionRule, 0, len(items))
	for i, item := range items {
		entry, ok := item.(map[string]any)
		if !ok {
			return nil, store.ET1("working-set", "", "Configuration",
				fmt.Sprintf("selection rule %d must be a mapping (Effect / Class / Identifier)", i+1))
		}
		keys := make([]string, 0, len(entry))
		for k := range entry {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			switch k {
			case "Effect", "Class", "Identifier":
			default:
				return nil, store.ET1("working-set", "", "Configuration",
					fmt.Sprintf("selection rule %d carries undeclared key %q — the M-C1-2 selection carriage is a closed surface {Effect, Class, Identifier}; refinement only under Authority review (WS-C Commission §7; vocabulary deferred CAND-0118/CAND-0126)", i+1, k))
			}
		}
		effect := scalarString(entry["Effect"])
		if !selectionEffects[effect] {
			if strings.EqualFold(effect, "Weight") || strings.EqualFold(effect, "Weighting") {
				return nil, store.ET1("working-set", "", "Configuration",
					fmt.Sprintf("selection rule %d declares effect %q — weighting is not part of the selection surface; perspective weighting is realised by the M-C1-3 Perspective Confidence Profile carriage over the admitted corpus (DP-P6 action-scoped; ADDENDUM-03 §2 / ADDENDUM-04: no confidence mutation)", i+1, effect))
			}
			return nil, store.ET1("working-set", "", "Configuration",
				fmt.Sprintf("selection rule %d declares effect %q — effect must be a member of the closed M-C1-2 set {Include, Exclude, Prioritise}", i+1, effect))
		}
		class := scalarString(entry["Class"])
		identifier := scalarString(entry["Identifier"])
		if !trimNonEmpty(class) && !trimNonEmpty(identifier) {
			return nil, store.ET1("working-set", "", "Configuration",
				fmt.Sprintf("selection rule %d must carry at least one selector (Class or Identifier); an implicit whole-corpus rule would be an undisclosed override of the default posture", i+1))
		}
		rules = append(rules, selectionRule{Effect: effect, Class: class, Identifier: identifier, Index: i + 1})
	}
	return rules, nil
}

// applies reports whether the rule's declared selectors match the corpus
// reference (every specified selector must match exactly).
func (r selectionRule) applies(ref gen.RecordReference) bool {
	if trimNonEmpty(r.Class) && r.Class != ref.TargetClass {
		return false
	}
	if trimNonEmpty(r.Identifier) && r.Identifier != ref.Identifier {
		return false
	}
	return true
}

// ruleApplied renders the matrix "Rule Applied" cell for a rule outcome.
func (r selectionRule) ruleApplied() string {
	selectors := make([]string, 0, 2)
	if trimNonEmpty(r.Class) {
		selectors = append(selectors, "Class="+r.Class)
	}
	if trimNonEmpty(r.Identifier) {
		selectors = append(selectors, "Identifier="+r.Identifier)
	}
	return fmt.Sprintf("Rule %d (%s; %s)", r.Index, r.Effect, strings.Join(selectors, "; "))
}

// WorkingSetItem is one selected item of the Initial Working Set, in final
// selection order: prioritised items first (stable, in declared corpus
// order), then the remaining included items (declared corpus order).
type WorkingSetItem struct {
	Reference   gen.RecordReference
	Disposition string // Default | Include | Prioritise
	Prioritised bool
	// RuleIndex is the 1-based declared rule that decided the item, or -1
	// for the default posture (no rule matched).
	RuleIndex   int
	Explanation string
}

// SelectionExplanation is one row of the Selection Explanation Matrix
// (WS-C-M2-D4): for every included or excluded corpus item — in declared
// corpus order — the matrix records the outcome, the perspective influence,
// the rule applied and a self-contained explanation. Replay can answer
// "why is this item here?" and "why is this item absent?" from the matrix
// alone, without external reconstruction (ADDENDUM-03 §5).
type SelectionExplanation struct {
	Reference            gen.RecordReference
	Included             bool
	Disposition          string // Include | Prioritise | Default | Exclude | Explicit None
	PerspectiveInfluence string // the deciding effect, or "None"
	RuleApplied          string // the deciding rule, or the disclosed default posture
	Explanation          string
}

// WorkingSet is the outcome of Initial Working Set Formation: a condition,
// never a record. The formation stage performs no store reads and no store
// writes — the working set is derived entirely from the executed
// perspective, the invocation inputs and the caller-declared visible corpus
// (RS-4 consumes the RS-3 execution outcome; DG-10).
//
// Attribution follows the shared execution floor (DP-ID-E / DP-ID-C): the
// Requested By / Executed By roles, provider designation (provenance only)
// and knowledge-state replay pin are carried from the forming invocation.
type WorkingSet struct {
	PerspectiveID      string
	PerspectiveVersion string
	// PerspectiveExecutionDigest is the digest of the RS-3 execution the
	// working set was formed from (perspective lineage, RS-3 → RS-4). Empty
	// for the explicit-None posture.
	PerspectiveExecutionDigest string
	// ExplicitNone records the explicit-None posture (DG-06 DP-P9;
	// ADR-0123 D-6): no perspective was executed, the default selection
	// posture is disclosed as such, and nothing is fabricated.
	ExplicitNone bool
	// Items is the Initial Working Set in final selection order.
	Items []WorkingSetItem
	// explanations is the full Selection Explanation Matrix over the
	// declared corpus (declared order) — every included and excluded item.
	explanations   []SelectionExplanation
	RequestedBy    string
	ExecutedBy     string
	Provider       string
	KnowledgeState string
	ReasoningGoal  string
	// CorpusDigest pins the declared visible corpus the selection was made
	// against (R-2 replay-required input; canonical over the declared order).
	CorpusDigest string
	// Digest is the canonical working-set digest: identical perspective
	// execution, invocation inputs and declared corpus always yield the
	// identical digest (PC-3 determinism; RAT-C1-2-G3/D5 replay).
	Digest string
}

// SelectionMatrix returns the Selection Explanation Matrix (WS-C-M2-D4):
// one row per declared corpus item, in declared corpus order, covering
// included and excluded items alike.
func (w *WorkingSet) SelectionMatrix() []SelectionExplanation {
	out := make([]SelectionExplanation, len(w.explanations))
	copy(out, w.explanations)
	return out
}

// WorkingSetReplayPin is the replay anchor of a formed working set: every
// element is recoverable from the persisted FA-PERSPECTIVE record, the
// invocation inputs and the declared corpus alone — no external state, no
// ambient context (derived replay posture; MC11-F4).
type WorkingSetReplayPin struct {
	PerspectiveID              string
	PerspectiveVersion         string
	PerspectiveExecutionDigest string
	CorpusDigest               string
	RequestedBy                string
	ExecutedBy                 string
	Provider                   string
	KnowledgeState             string
	ReasoningGoal              string
	Digest                     string
}

// ReplayPin derives the working-set replay anchor.
func (w *WorkingSet) ReplayPin() WorkingSetReplayPin {
	return WorkingSetReplayPin{
		PerspectiveID:              w.PerspectiveID,
		PerspectiveVersion:         w.PerspectiveVersion,
		PerspectiveExecutionDigest: w.PerspectiveExecutionDigest,
		CorpusDigest:               w.CorpusDigest,
		RequestedBy:                w.RequestedBy,
		ExecutedBy:                 w.ExecutedBy,
		Provider:                   w.Provider,
		KnowledgeState:             w.KnowledgeState,
		ReasoningGoal:              w.ReasoningGoal,
		Digest:                     w.Digest,
	}
}

// FormInitialWorkingSet forms the RS-4 Initial Working Set from the RS-3
// execution outcome, the invocation inputs and the caller-declared visible
// corpus. Failures are typed ET-1 and fail closed. The stage performs no
// store access of any kind.
//
// An explicit-None posture (exec == nil, DG-06 DP-P9; ADR-0123 D-6) forms
// the default selection posture over the declared corpus — disclosed as
// such, never fabricated (RAT-C1-2-D1).
func FormInitialWorkingSet(exec *Execution, inv Invocation, corpus []gen.RecordReference) (*WorkingSet, error) {
	if err := invocationFloors(inv); err != nil {
		return nil, err
	}
	if err := validateCorpus(corpus); err != nil {
		return nil, err
	}
	w := &WorkingSet{
		RequestedBy:    inv.RequestedBy,
		ExecutedBy:     inv.ExecutedBy,
		Provider:       inv.Provider,
		KnowledgeState: inv.KnowledgeState,
		ReasoningGoal:  inv.ReasoningGoal,
	}
	if exec != nil {
		w.PerspectiveID = exec.PerspectiveID
		w.PerspectiveVersion = exec.PerspectiveVersion
		w.PerspectiveExecutionDigest = exec.Digest
	} else {
		w.ExplicitNone = true
	}
	w.CorpusDigest = corpusDigest(corpus)

	var rules []selectionRule
	if exec != nil {
		var err error
		rules, err = selectionCarriage(exec.Configuration)
		if err != nil {
			return nil, err
		}
	}

	// Selection: first-applicable-rule-wins over the declared corpus; the
	// default posture carries unmatched items unmodified (IWS-1).
	defaultRule := "Default posture (no selection rule matched — the visible corpus is carried unmodified; DG-06 DP-P2 P-1: perspective influences selection, never creates it)"
	if w.ExplicitNone {
		defaultRule = "Explicit None — default selection posture (DG-06 DP-P9; ADR-0123 D-6): no Perspective executed, the declared visible corpus is carried unmodified"
	}
	items := make([]WorkingSetItem, 0, len(corpus))
	explanations := make([]SelectionExplanation, 0, len(corpus))
	for _, ref := range corpus {
		var decided *selectionRule
		for i := range rules {
			if rules[i].applies(ref) {
				decided = &rules[i]
				break
			}
		}
		row := SelectionExplanation{Reference: ref}
		item := WorkingSetItem{Reference: ref}
		switch {
		case decided == nil:
			row.Included = true
			row.PerspectiveInfluence = "None"
			row.RuleApplied = defaultRule
			row.Explanation = "included by the default selection posture — no Perspective rule decided this item"
			item.Disposition = DispositionDefault
			item.RuleIndex = -1
			item.Explanation = row.Explanation
			if w.ExplicitNone {
				row.Disposition = DispositionExplicitNone
				row.Explanation = "included by the explicit-None default selection posture — no Perspective executed and no rule decided this item (DG-06 DP-P9; ADR-0123 D-6)"
				item.Explanation = row.Explanation
			} else {
				row.Disposition = DispositionDefault
			}
		case decided.Effect == SelectionExclude:
			row.Disposition = DispositionExcluded
			row.Included = false
			row.PerspectiveInfluence = SelectionExclude
			row.RuleApplied = decided.ruleApplied()
			row.Explanation = fmt.Sprintf("absent — excluded by Perspective selection rule %d (%s); the record itself is untouched in the corpus", decided.Index, decided.ruleApplied())
		case decided.Effect == SelectionPrioritise:
			row.Disposition = DispositionPrioritise
			row.Included = true
			row.PerspectiveInfluence = SelectionPrioritise
			row.RuleApplied = decided.ruleApplied()
			row.Explanation = fmt.Sprintf("included and prioritised by Perspective selection rule %d (%s)", decided.Index, decided.ruleApplied())
			item.Disposition = DispositionPrioritise
			item.Prioritised = true
			item.RuleIndex = decided.Index
			item.Explanation = row.Explanation
		default: // SelectionInclude
			row.Disposition = DispositionInclude
			row.Included = true
			row.PerspectiveInfluence = SelectionInclude
			row.RuleApplied = decided.ruleApplied()
			row.Explanation = fmt.Sprintf("included by Perspective selection rule %d (%s)", decided.Index, decided.ruleApplied())
			item.Disposition = DispositionInclude
			item.RuleIndex = decided.Index
			item.Explanation = row.Explanation
		}
		if row.Included {
			items = append(items, item)
		}
		explanations = append(explanations, row)
	}

	// Final selection order: prioritised items first (stable, in declared
	// corpus order), then the remaining included items (declared corpus
	// order). The matrix stays in declared corpus order.
	ordered := make([]WorkingSetItem, 0, len(items))
	for _, it := range items {
		if it.Prioritised {
			ordered = append(ordered, it)
		}
	}
	for _, it := range items {
		if !it.Prioritised {
			ordered = append(ordered, it)
		}
	}
	w.Items = ordered
	w.explanations = explanations
	w.Digest = workingSetDigest(w)
	return w, nil
}

// validateCorpus enforces the reference boundary on the declared visible
// corpus (INV-8-20; DG-08 DP-ID-A): every item must be typed (non-empty
// target class), identified (non-empty identifier) and locator-free —
// locator-bearing linkage never enters the runtime.
func validateCorpus(corpus []gen.RecordReference) error {
	for i, ref := range corpus {
		if !trimNonEmpty(ref.TargetClass) {
			return store.ET1("working-set", "", "TargetClass",
				fmt.Sprintf("declared corpus item %d must carry a non-empty target class (typed reference boundary)", i+1))
		}
		if !trimNonEmpty(ref.Identifier) {
			return store.ET1("working-set", "", "Identifier",
				fmt.Sprintf("declared corpus item %d must carry a non-empty identifier (DG-08 DP-ID-A)", i+1))
		}
		if ref.Locator != nil {
			return store.ET1("working-set", "INV-8-20", "Locator",
				fmt.Sprintf("declared corpus item %d carries a persisted locator; locator-bearing linkage never resolves and never enters the runtime", i+1))
		}
	}
	return nil
}

// corpusDigest is the canonical digest over the declared visible corpus in
// declared order — the R-2 replay-required input the selection was made
// against.
func corpusDigest(corpus []gen.RecordReference) string {
	h := sha256.New()
	for i, ref := range corpus {
		writeDigestLine(h, fmt.Sprintf("corpus-%d-class", i+1), ref.TargetClass)
		writeDigestLine(h, fmt.Sprintf("corpus-%d-identifier", i+1), ref.Identifier)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// workingSetDigest derives the canonical working-set digest: a SHA-256 over
// the perspective lineage, the explicit-None posture, the attribution, the
// corpus digest and the final ordered selection. The derivation is
// deterministic — no timestamps, no ambient state, no map-order dependence
// (PC-3).
func workingSetDigest(w *WorkingSet) string {
	h := sha256.New()
	writeDigestLine(h, "perspective-id", w.PerspectiveID)
	writeDigestLine(h, "perspective-version", w.PerspectiveVersion)
	writeDigestLine(h, "execution-digest", w.PerspectiveExecutionDigest)
	writeDigestLine(h, "explicit-none", fmt.Sprintf("%t", w.ExplicitNone))
	writeDigestLine(h, "requested-by", w.RequestedBy)
	writeDigestLine(h, "executed-by", w.ExecutedBy)
	writeDigestLine(h, "provider", w.Provider)
	writeDigestLine(h, "knowledge-state", w.KnowledgeState)
	writeDigestLine(h, "reasoning-goal", w.ReasoningGoal)
	writeDigestLine(h, "corpus-digest", w.CorpusDigest)
	for i, item := range w.Items {
		writeDigestLine(h, fmt.Sprintf("item-%d-class", i+1), item.Reference.TargetClass)
		writeDigestLine(h, fmt.Sprintf("item-%d-identifier", i+1), item.Reference.Identifier)
		writeDigestLine(h, fmt.Sprintf("item-%d-disposition", i+1), item.Disposition)
		writeDigestLine(h, fmt.Sprintf("item-%d-prioritised", i+1), fmt.Sprintf("%t", item.Prioritised))
		writeDigestLine(h, fmt.Sprintf("item-%d-rule", i+1), fmt.Sprintf("%d", item.RuleIndex))
	}
	sum := h.Sum(nil)
	return hex.EncodeToString(sum)
}
