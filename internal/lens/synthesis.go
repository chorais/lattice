// Interpretive synthesis — the RS-6 synthesis surface of the WS-C-2 lens
// runtime (AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 Addendum-09; DG-10 runtime
// architecture).
//
// Synthesise closes the executed lens chain: from the executed eligibility
// estate and its accretion registers it derives the interpretive synthesis —
// what the chain decided, who decided it, under which conflicts, and with
// which confidence interpretation — entirely from persisted execution data
// alone (AC-C2-5, AC-C2-6, AC-C2-7; replay/audit-only explanation posture).
//
// The synthesis is a condition, never a record: it performs no store reads
// beyond the surfaces it consumes and no store writes of any kind. It
// creates no knowledge, mutates no confidence and fabricates no
// interpretation state (PC-2). An aborted chain synthesises nothing: the
// event completes without an Engram.
package lens

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
)

// SynthesisRow is one row of the interpretive synthesis: one eligibility
// entry, in IES order (never reordered), carrying its final attribution
// state, its governance confidence binding, its working-set provenance and
// the read-only weighted-evaluation figures the chain consumed.
type SynthesisRow struct {
	// Index is the 0-based entry position in the executed eligibility estate.
	Index int
	// Target is the record reference — carried as a reference, never content.
	Target gen.RecordReference
	// Postures is the final aggregate attribution state of the entry.
	Postures AttributionState
	// ConfidenceBinding is the disclosed governance-scope threshold binding
	// of the entry, or the unbound posture.
	ConfidenceBinding string
	// Provenance is the working-set explanation of the item's selection
	// (RS-4 → RS-6 provenance carriage).
	Provenance string
	// CanonicalConfidence / PerspectiveWeight / DerivedEvaluation are the
	// read-only weighted-evaluation figures of the paired item. All three
	// carry the empty disclosed posture on the unweighted posture — never a
	// fabricated value.
	CanonicalConfidence string
	PerspectiveWeight   string
	DerivedEvaluation   string
}

// InterpretationRow is one row of the interpretation matrix: one entry×
// dimension, stating the final posture, who decided it, under which recorded
// conflict, and why — reconstructable from persisted execution data alone
// (WS-C-2-D5).
type InterpretationRow struct {
	EntryIndex int
	Target     gen.RecordReference
	Dimension  string
	// FinalPosture is the final aggregate posture of the entry×dimension.
	FinalPosture string
	// DecidedBy names the deciding surface: the last posture-changing
	// accretion of the dimension ("lens X@v stage N (rule R)" /
	// "threshold constraint K"), the rehydrated substrate estate, or the
	// declared initial posture when nothing amended it.
	DecidedBy string
	// ConflictIndex is the index into the execution's conflict register for
	// the conflict that decided the posture, or -1.
	ConflictIndex int
	// ConflictMode / ConflictOutcome carry the recorded resolution of the
	// deciding conflict, or the empty disclosed posture.
	ConflictMode    string
	ConflictOutcome string
	// Explanation is the self-contained explanation of the decision.
	Explanation string
}

// ConflictClassCount is one class row of the conflict summary.
type ConflictClassCount struct {
	Class string
	Count int
}

// ConflictSummary is the conflict register summary of the executed chain.
type ConflictSummary struct {
	// Total is the number of recorded conflicts.
	Total int
	// Escalations counts the Governance escalations.
	Escalations int
	// ByClass counts conflicts by class, sorted by class name.
	ByClass []ConflictClassCount
}

// Synthesis is the RS-6 interpretive synthesis of a completed lens chain
// execution: the interpretation surface WS-D Understanding Generation
// consumes. It is a condition, never a record (DG-10).
type Synthesis struct {
	PerspectiveID              string
	PerspectiveVersion         string
	PerspectiveExecutionDigest string
	WorkingSetDigest           string
	EvaluationDigest           string
	// IESDigest is the terminal digest of the executed eligibility estate.
	IESDigest string
	// ExecutionDigest is the canonical digest of the executed chain the
	// synthesis closes.
	ExecutionDigest string
	FlowType        string
	Status          string
	RequestedBy     string
	ExecutedBy      string
	Provider        string
	KnowledgeState  string
	ReasoningGoal   string
	// Rows is the synthesis over the executed eligibility estate, in IES
	// order (never reordered).
	Rows []SynthesisRow
	// Conflicts is the ordered conflict register of the executed chain
	// (carried read-only from the execution).
	Conflicts []ConflictRecord
	// Summary is the conflict register summary.
	Summary ConflictSummary
	// ConfidenceInterpretation is the disclosed confidence interpretation of
	// the chain: joined from the weighted evaluation read-only, never
	// rewritten (canonical confidence is consumed, never mutated).
	ConfidenceInterpretation string
	// HandOff is the disclosed WS-D/Lens-consumption posture of the executed
	// estate (AC-C2-12): what the Lens layer and WS-D consume, without
	// transformation.
	HandOff string
	// Digest is the canonical synthesis digest over the lineage, the rows,
	// the interpretation matrix, the conflict summary, the confidence
	// interpretation and the hand-off posture.
	Digest string

	interpretations []InterpretationRow
}

// InterpretationMatrix returns the interpretation matrix (WS-C-2-D5): one
// row per entry×dimension, in IES entry order and declared dimension order.
func (s *Synthesis) InterpretationMatrix() []InterpretationRow {
	out := make([]InterpretationRow, len(s.interpretations))
	copy(out, s.interpretations)
	return out
}

// Synthesise closes a completed lens chain execution with its interpretive
// synthesis. The execution must be complete — an aborted chain completes
// without a synthesis: the event completes without an Engram. The weighted
// evaluation, when carried, must bind the executed chain's lineage exactly;
// the unweighted posture is admitted only when the chain rode no evaluation.
// The synthesis is derived entirely from the execution and the evaluation —
// no hidden state, no external reconstruction (MC14-F1 posture).
func Synthesise(le *LensExecution, ev *perspective.WeightedEvaluation) (*Synthesis, error) {
	if le == nil {
		return nil, store.ET1("synthesise", "", "", "interpretive synthesis requires an executed lens chain — nothing has been executed to synthesise (DG-10)")
	}
	if le.Status != StatusCompleted {
		return nil, store.ET1("synthesise", "", "Status",
			"an aborted lens chain completes without an interpretive synthesis — the event completes without an Engram; the executed chain stands Aborted and nothing is fabricated over it")
	}
	if ev != nil {
		if ev.Digest != le.EvaluationDigest {
			return nil, store.ET1("synthesise", "", "EvaluationDigest",
				"the weighted evaluation does not bind to the executed lens chain lineage — the evaluation digest "+ev.Digest+
					" differs from the execution's consumed evaluation digest "+le.EvaluationDigest)
		}
		if ev.PerspectiveID != le.PerspectiveID || ev.PerspectiveVersion != le.PerspectiveVersion {
			return nil, store.ET1("synthesise", "", "PerspectiveID",
				"the weighted evaluation binds perspective "+ev.PerspectiveID+"@"+ev.PerspectiveVersion+
					" but the executed chain rode "+le.PerspectiveID+"@"+le.PerspectiveVersion+" — the synthesis consumes one lineage only")
		}
		if ev.PerspectiveExecutionDigest != le.PerspectiveExecutionDigest {
			return nil, store.ET1("synthesise", "", "PerspectiveExecutionDigest",
				"the weighted evaluation does not bind to the executed perspective of the chain — the lineage digests diverge")
		}
		if ev.WorkingSetDigest != le.WorkingSetDigest {
			return nil, store.ET1("synthesise", "", "WorkingSetDigest",
				"the weighted evaluation does not bind to the working set the chain executed over — the lineage digests diverge")
		}
	} else if le.EvaluationDigest != "" {
		return nil, store.ET1("synthesise", "", "EvaluationDigest",
			"the executed chain rode a weighted evaluation ("+le.EvaluationDigest+
				") but none was carried to the synthesis — the unweighted synthesis posture requires an unweighted execution")
	}

	s := &Synthesis{
		PerspectiveID:              le.PerspectiveID,
		PerspectiveVersion:         le.PerspectiveVersion,
		PerspectiveExecutionDigest: le.PerspectiveExecutionDigest,
		WorkingSetDigest:           le.WorkingSetDigest,
		EvaluationDigest:           le.EvaluationDigest,
		IESDigest:                  le.IESDigest,
		ExecutionDigest:            le.Digest,
		FlowType:                   le.FlowType,
		Status:                     le.Status,
		RequestedBy:                le.RequestedBy,
		ExecutedBy:                 le.ExecutedBy,
		Provider:                   le.Provider,
		KnowledgeState:             le.KnowledgeState,
		ReasoningGoal:              le.ReasoningGoal,
		Conflicts:                  append([]ConflictRecord(nil), le.Conflicts...),
	}

	// Pairing surface: when the evaluation is carried, its items pair with
	// the eligibility entries by reference. Unpaired entries carry the empty
	// disclosed posture — never a fabricated value.
	evaluated := map[string]perspective.EvaluatedItem{}
	if ev != nil {
		for _, item := range ev.Items {
			evaluated[refKey(item.Reference)] = item
		}
	}

	s.Rows = make([]SynthesisRow, len(le.Entries))
	for i, entry := range le.Entries {
		row := SynthesisRow{
			Index:             i,
			Target:            entry.Target,
			Postures:          AttributionState{},
			ConfidenceBinding: entry.ConfidenceBinding,
			Provenance:        entry.Provenance,
		}
		for _, dim := range dimensions {
			row.Postures[dim] = entry.Attribution[dim]
		}
		if item, ok := evaluated[refKey(entry.Target)]; ok {
			row.CanonicalConfidence = item.CanonicalConfidence
			row.PerspectiveWeight = item.PerspectiveWeight
			row.DerivedEvaluation = item.DerivedEvaluation
		}
		s.Rows[i] = row
	}

	// Interpretation matrix: one row per entry×dimension, in IES entry order
	// and declared dimension order. DecidedBy is derived by walking the
	// entry's accretion register — the last posture-changing accretion of
	// the dimension decides (rehydrated substrate estates and declared
	// initial postures disclose directly).
	s.interpretations = make([]InterpretationRow, 0, len(le.Entries)*len(dimensions))
	for i, entry := range le.Entries {
		for _, dim := range dimensions {
			final := entry.Attribution[dim]
			row := InterpretationRow{
				EntryIndex:    i,
				Target:        entry.Target,
				Dimension:     dim,
				FinalPosture:  final,
				ConflictIndex: -1,
			}
			running := initialPosture(dim)
			decider := -1
			for j, a := range entry.Accretions {
				if a.Dimension != dim {
					continue
				}
				if a.Posture != running {
					running = a.Posture
					decider = j
				}
			}
			switch {
			case decider >= 0:
				a := entry.Accretions[decider]
				switch a.Source {
				case accretionSourceLens:
					row.DecidedBy = "lens " + a.Lens + "@" + a.Version + " stage " + itoa(a.Stage)
				case accretionSourceThreshold:
					row.DecidedBy = "threshold constraint " + itoa(a.ConstraintIndex)
				default:
					row.DecidedBy = a.Source
				}
				row.Explanation = a.Explanation
				if a.ConflictRecordIndex >= 0 && a.ConflictRecordIndex < len(s.Conflicts) {
					row.ConflictIndex = a.ConflictRecordIndex
					row.ConflictMode = s.Conflicts[a.ConflictRecordIndex].Mode
					row.ConflictOutcome = s.Conflicts[a.ConflictRecordIndex].Outcome
				}
			case le.FlowType == "Engram Rehydration" && final != initialPosture(dim):
				row.DecidedBy = "rehydrated substrate"
				row.Explanation = "the posture was consumed from the rehydrated substrate estate (Engram Rehydration flow); no lens chain accretion amended it."
			default:
				row.DecidedBy = "initial posture"
				row.Explanation = "the " + dim + " dimension stands at its declared initial posture; no lens chain accretion amended it."
			}
			s.interpretations = append(s.interpretations, row)
		}
	}

	// Conflict summary.
	s.Summary = summariseConflicts(s.Conflicts)

	// Confidence interpretation: joined from the weighted evaluation
	// read-only — canonical confidence is consumed, never mutated (AC-C2-10).
	if ev == nil {
		s.ConfidenceInterpretation = "unweighted posture: the chain rode no Perspective-Weighted Evaluation; every entry carries the unbound governance posture and no threshold constraint applied."
	} else {
		posture := "profile applied"
		if !ev.ProfileApplied {
			posture = "no profile rule decided an item (zero-influence or unweighted profile posture)"
		}
		if ev.ExplicitNone {
			posture = "explicit-None evaluation posture"
		}
		s.ConfidenceInterpretation = fmt.Sprintf("weighted posture: %s; %d evaluated items consumed read-only; canonical confidence carried unchanged (never mutated, never promoted); governance threshold bindings are disclosed per entry in the ConfidenceBinding surface.",
			posture, len(ev.Items))
	}

	// Hand-off posture (AC-C2-12): what the Lens layer and WS-D consume,
	// without transformation.
	eligible := 0
	ineligible := 0
	for _, entry := range le.Entries {
		if entry.Attribution[DimSelectionEligibility] == PostureEligible {
			eligible++
		} else {
			ineligible++
		}
	}
	s.HandOff = fmt.Sprintf("the executed interpretive estate carries %d eligible entries of %d for lens consumption (%d ineligible); the estate, its six-dimension attribution state, accretion registers, interpretation matrix and governance confidence bindings are consumable by the Lens layer and WS-D Understanding Generation as produced — no transformation is required; %d conflicts were recorded and remain auditable through the conflict register.",
		eligible, len(le.Entries), ineligible, len(s.Conflicts))

	s.Digest = synthesisDigest(s)
	return s, nil
}

// summariseConflicts summarises the conflict register: total, escalations
// and per-class counts (sorted by class name).
func summariseConflicts(conflicts []ConflictRecord) ConflictSummary {
	summary := ConflictSummary{Total: len(conflicts)}
	counts := map[string]int{}
	for _, c := range conflicts {
		counts[c.Class]++
		if c.Escalated {
			summary.Escalations++
		}
	}
	for _, class := range sortedCountKeys(counts) {
		summary.ByClass = append(summary.ByClass, ConflictClassCount{Class: class, Count: counts[class]})
	}
	return summary
}

// sortedCountKeys returns the sorted keys of a string-count map.
func sortedCountKeys(counts map[string]int) []string {
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// synthesisDigest derives the canonical synthesis digest: a SHA-256 over the
// lineage, the synthesis rows, the interpretation matrix, the conflict
// summary, the confidence interpretation and the hand-off posture. The
// derivation is deterministic — no timestamps, no ambient state, no
// map-order dependence (PC-3).
func synthesisDigest(s *Synthesis) string {
	h := sha256.New()
	writeDigestLine(h, "perspective-id", s.PerspectiveID)
	writeDigestLine(h, "perspective-version", s.PerspectiveVersion)
	writeDigestLine(h, "perspective-execution-digest", s.PerspectiveExecutionDigest)
	writeDigestLine(h, "working-set-digest", s.WorkingSetDigest)
	writeDigestLine(h, "evaluation-digest", s.EvaluationDigest)
	writeDigestLine(h, "ies-digest", s.IESDigest)
	writeDigestLine(h, "execution-digest", s.ExecutionDigest)
	writeDigestLine(h, "flow-type", s.FlowType)
	writeDigestLine(h, "status", s.Status)
	writeDigestLine(h, "requested-by", s.RequestedBy)
	writeDigestLine(h, "executed-by", s.ExecutedBy)
	writeDigestLine(h, "provider", s.Provider)
	writeDigestLine(h, "knowledge-state", s.KnowledgeState)
	writeDigestLine(h, "reasoning-goal", s.ReasoningGoal)
	for i, row := range s.Rows {
		writeDigestLine(h, fmt.Sprintf("row-%d", i), canonicalSynthesisRow(row))
	}
	for i, row := range s.interpretations {
		writeDigestLine(h, fmt.Sprintf("interpretation-%d", i), canonicalInterpretationRow(row))
	}
	for _, c := range s.Conflicts {
		writeDigestLine(h, "conflict", canonicalConflict(c))
	}
	writeDigestLine(h, "summary-total", itoa(s.Summary.Total))
	writeDigestLine(h, "summary-escalations", itoa(s.Summary.Escalations))
	for _, cc := range s.Summary.ByClass {
		writeDigestLine(h, "summary-class", cc.Class+"|"+itoa(cc.Count))
	}
	writeDigestLine(h, "confidence-interpretation", s.ConfidenceInterpretation)
	writeDigestLine(h, "hand-off", s.HandOff)
	sum := h.Sum(nil)
	return hex.EncodeToString(sum)
}

// canonicalSynthesisRow renders one synthesis row canonically.
func canonicalSynthesisRow(row SynthesisRow) string {
	postures := make([]string, 0, len(dimensions))
	for _, dim := range dimensions {
		postures = append(postures, dim+"="+row.Postures[dim])
	}
	return refKey(row.Target) + "|" + row.ConfidenceBinding + "|" + row.Provenance + "|" +
		row.CanonicalConfidence + "|" + row.PerspectiveWeight + "|" + row.DerivedEvaluation + "|" +
		strings.Join(postures, ",")
}

// canonicalInterpretationRow renders one interpretation row canonically.
func canonicalInterpretationRow(row InterpretationRow) string {
	return refKey(row.Target) + "|" + row.Dimension + "|" + row.FinalPosture + "|" +
		row.DecidedBy + "|" + itoa(row.ConflictIndex) + "|" + row.ConflictMode + "|" +
		row.ConflictOutcome + "|" + row.Explanation
}
