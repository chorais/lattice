// Interpretive Eligibility Set — the RS-6 formation surface of the WS-C-2
// lens runtime (AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 Addendum-09; DG-10
// runtime architecture).
//
// The Interpretive Eligibility Set (IES) is the first runtime condition of
// the Lens Chain: it is formed from the RS-4 Initial Working Set exactly as
// produced by WS-C-1, carries the six-dimension aggregate attribution state
// of every lens-admissible item (IA-05 §4.4), and is the substrate on which
// RS-5 lens chain execution accretes posture adjustments. The IES is a
// condition, never a record: it performs no store reads beyond the lineage
// surfaces it consumes and no store writes of any kind.
//
// Formation is perspective-influenced and never perspective-created (IWS-2):
// every entry exists in the visible corpus before selection; lens execution
// may amend postures within the admitted corpus only. The IES never creates
// knowledge, never mutates canonical confidence and never expands visibility
// (PC-2).
package lens

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
)

// The lens-admissible record classes (RS-6). Declared as literals: no
// contract constants exist for these designations at register revision 18,
// and the register surface is not extended by WS-C-2. The set is closed —
// a working-set item whose target class is outside this set is never
// refused and never fabricated: it is disclosed as outside the interpretive
// eligibility surface (there is no register carrier for Information-class
// records at revision 18 — disclosed interpretation, carried in the WS-C-2
// deliverables).
const (
	classAssertion             = "FA-ASSERTION"
	classRelationship          = "FA-RELATIONSHIP"
	classRelationshipAggregate = "FA-RELATIONSHIP-AGGREGATE"
	classEngram                = "FA-ENGRAM"
)

// lensAdmissibleClasses is the closed admission set of the IES.
var lensAdmissibleClasses = map[string]bool{
	classAssertion:             true,
	classRelationship:          true,
	classRelationshipAggregate: true,
	classEngram:                true,
}

// AttributionState is the six-dimension aggregate attribution state of one
// interpretive eligibility entry (IA-05 §4.4): one declared posture per
// dimension, keyed by dimension name. Every dimension is always populated —
// formation writes the declared initial posture of each dimension, and lens
// execution accretes amendments action-scoped.
type AttributionState map[string]string

// initialAttribution returns the declared initial attribution state over the
// closed dimension set: ranked dimensions initialise Unchanged, Selection
// Eligibility initialises Eligible, Visibility initialises Admitted.
func initialAttribution() AttributionState {
	state := make(AttributionState, len(dimensions))
	for _, dim := range dimensions {
		state[dim] = initialPosture(dim)
	}
	return state
}

// Confidence binding posture of an entry before any governance threshold
// constraint applies: unbound — never inferred, never defaulted to a value.
const iesConfidenceUnbound = "Unbound"

// Accretion records one posture amendment applied to an entry's attribution
// state during lens chain execution: who applied it (lens and stage), the
// effective flow it rode, the dimension and resulting posture, its source
// surface, and the indices that tie it to the declared rule (or constraint)
// and the recorded conflict (if any). Accretions are the replay and audit
// substrate of the IES: from them, the final posture of every dimension of
// every entry is reconstructable from persisted execution data alone.
type Accretion struct {
	// Stage is the 1-based stage of the executing chain.
	Stage int
	// Lens / Version identify the applying lens record.
	Lens    string
	Version string
	// FlowType is the effective flow the accretion rode (the segment flow
	// for Hybrid execution, "Federated" for partitioned execution, the
	// declared flow otherwise).
	FlowType string
	// Unpacking is the applying lens's declared unpacking posture.
	Unpacking string
	// Dimension / Posture are the amended dimension and the resulting
	// aggregate posture.
	Dimension string
	Posture   string
	// Source is the amendment surface: "lens adjustment" or
	// "threshold constraint".
	Source string
	// ConstraintIndex is the 1-based declared constraint that applied, or -1.
	ConstraintIndex int
	// ConflictRecordIndex is the index into the execution's conflict
	// register for the conflict this accretion resolved (or rode), or -1.
	ConflictRecordIndex int
	// Explanation is the self-contained explanation of the amendment.
	Explanation string
}

// Accretion sources (closed).
const (
	accretionSourceLens      = "lens adjustment"
	accretionSourceThreshold = "threshold constraint"
)

// IESEntry is one interpretive eligibility entry: a lens-admissible record
// of the Initial Working Set carrying its aggregate attribution state, the
// ordered accretion register of the executing chain, its confidence binding
// and the working-set provenance of its admission.
type IESEntry struct {
	// Target is the record reference — carried as a reference, never content
	// (the runtime holds references, never content; ADR-0123 D5 posture).
	Target gen.RecordReference
	// Attribution is the aggregate six-dimension attribution state.
	Attribution AttributionState
	// Accretions is the ordered amendment register of the executing chain.
	Accretions []Accretion
	// ConfidenceBinding carries the disclosed governance-scope threshold
	// binding of the entry, or "Unbound" when no constraint has applied.
	ConfidenceBinding string
	// Provenance is the working-set explanation of the item's selection
	// (RS-4 → RS-6 provenance carriage).
	Provenance string
}

// ExecutionState records the declared execution posture carried by the IES:
// the flow type of the executing chain (set by Execute after formation —
// declared never inferred) and the determinism profile. The determinism
// profile is the fixed posture of the WS-C-2 runtime: the lens chain
// executes deterministically (PC-3), and replay reproduces outcomes exactly.
type ExecutionState struct {
	FlowType           string
	DeterminismProfile string
}

// determinismProfile is the fixed determinism posture of the WS-C-2 lens
// runtime.
const determinismProfile = "Deterministic"

// AdmissionExplanation is one row of the IES admission disclosure: for every
// Initial Working Set item — in working-set order — whether the item is
// lens-admissible and why. Non-admissible items are never refused and never
// fabricated: they are disclosed as outside the interpretive eligibility
// surface.
type AdmissionExplanation struct {
	Reference   gen.RecordReference
	Admitted    bool
	Explanation string
}

// InterpretiveEligibilitySet is the formed RS-6 condition: the
// perspective-influenced interpretive substrate the lens chain executes
// against. It is a condition, never a record.
type InterpretiveEligibilitySet struct {
	PerspectiveID      string
	PerspectiveVersion string
	// PerspectiveExecutionDigest pins the RS-3 execution the working set was
	// formed from (perspective lineage, RS-3 → RS-4 → RS-6). Empty for the
	// explicit-None posture.
	PerspectiveExecutionDigest string
	// WorkingSetDigest pins the RS-4 Initial Working Set the IES was formed
	// from (working-set lineage, RS-4 → RS-6).
	WorkingSetDigest string
	// EvaluationDigest pins the M-C1-3 Perspective-Weighted Evaluation the
	// lens chain consumed for governance-scope threshold comparison, or the
	// empty disclosed posture when the chain rides the unweighted posture.
	EvaluationDigest string
	// ExplicitNone records the explicit-None posture (DG-06 DP-P9).
	ExplicitNone bool
	// Entries is the eligibility set in working-set order — never reordered
	// (partitioned flows filter entry indices per partition; reassembly is
	// implicit in order).
	Entries []IESEntry
	// ExecutionState carries the declared flow type (empty until set by
	// Execute) and the fixed determinism profile.
	ExecutionState ExecutionState
	// admissionExplanations is the full admission disclosure over the
	// working set (working-set order).
	admissionExplanations []AdmissionExplanation
	// Digest is the canonical IES digest over all fields and entries.
	// The digest computed at formation is superseded at terminalisation by
	// the digest over the executed estate (accrued postures and bindings) —
	// a disclosed interpretation, carried in the WS-C-2 deliverables.
	Digest string
}

// AdmissionExplanations returns the admission disclosure over the working
// set, in working-set order: every item is disclosed as admitted or outside
// the interpretive eligibility surface, never refused, never fabricated.
func (s *InterpretiveEligibilitySet) AdmissionExplanations() []AdmissionExplanation {
	out := make([]AdmissionExplanation, len(s.admissionExplanations))
	copy(out, s.admissionExplanations)
	return out
}

// lensInvocationFloors is the shared attribution/provenance floor of the
// lens execution estate (mirrored from the certified perspective surface,
// which is consumed exactly as produced and never modified): DP-ID-E
// mandatory requester/executor attribution — no anonymous execution;
// mandatory provider designation (DG-08 DP-ID-C, provenance never
// authority); mandatory knowledge-state replay pin (R-2 replay-required
// input).
func lensInvocationFloors(inv perspective.Invocation) error {
	if !trimNonEmpty(inv.RequestedBy) || !trimNonEmpty(inv.ExecutedBy) {
		return store.ET1("execute", "", "Attribution", "DP-ID-E attribution roles Requested By / Executed By are mandatory; no anonymous execution")
	}
	if !trimNonEmpty(inv.Provider) {
		return store.ET1("execute", "", "Provider", "provider designation is mandatory invocation provenance (DG-08 DP-ID-C); carried as provenance, never authority")
	}
	if !trimNonEmpty(inv.KnowledgeState) {
		return store.ET1("execute", "", "Knowledge State", "knowledge-state designation is the mandatory replay pin (R-2 replay-required input)")
	}
	return nil
}

// attributionCoherence enforces the one-request-one-chain attribution
// posture: the lens execution Request carries exactly the attribution
// chain the working set was formed and evaluated under (DP-ID-E / DP-ID-C;
// a disclosed interpretation — one request produces one attribution chain
// across RS-3 → RS-4 → evaluation → RS-5/RS-6). A divergence is a typed
// ET-1 refusal: attribution may never be silently re-designated.
func attributionCoherence(ws *perspective.WorkingSet, inv perspective.Invocation) error {
	roles := []struct {
		name, ws, inv string
	}{
		{"Requested By", ws.RequestedBy, inv.RequestedBy},
		{"Executed By", ws.ExecutedBy, inv.ExecutedBy},
		{"Provider", ws.Provider, inv.Provider},
		{"Knowledge State", ws.KnowledgeState, inv.KnowledgeState},
		{"Reasoning Goal", ws.ReasoningGoal, inv.ReasoningGoal},
	}
	for _, r := range roles {
		if r.ws != r.inv {
			return store.ET1("execute", "", "Attribution",
				"the lens execution Request carries "+r.name+" "+quote(r.inv)+
					" but the working set was formed under "+r.name+" "+quote(r.ws)+
					" — one request produces one attribution chain; attribution divergence "+
					"is refused (DP-ID-E / DP-ID-C lineage)")
		}
	}
	return nil
}

// quote renders a designation inside explicit quotes for refusal detail.
func quote(s string) string {
	return "\"" + s + "\""
}

// FormInterpretiveEligibilitySet forms the RS-6 Interpretive Eligibility Set
// from the RS-4 Initial Working Set exactly as produced by WS-C-1, under the
// RS-3 execution lineage and the optional M-C1-3 weighted evaluation.
//
// Failures are typed ET-1 and fail closed. Lineage is enforced (mirroring
// the certified EvaluateWorkingSet posture): the explicit-None coherence —
// an explicit-None working set discloses that no Perspective executed and
// binds no executed perspective and no weighted evaluation; otherwise the
// executed perspective must be exactly the perspective the working set was
// formed from (RS-3 → RS-4 → RS-6 lineage), and a present evaluation must
// bind the same perspective and the same working set (evaluation lineage).
// The evaluation is optional: the unweighted posture is a legitimate
// disclosed posture.
//
// Formation performs no store access of any kind.
func FormInterpretiveEligibilitySet(ws *perspective.WorkingSet, exec *perspective.Execution, ev *perspective.WeightedEvaluation) (*InterpretiveEligibilitySet, error) {
	if ws == nil {
		return nil, store.ET1("execute", "", "", "interpretive eligibility formation requires a formed Initial Working Set (RS-4 outcome; DG-10)")
	}
	if !trimNonEmpty(ws.RequestedBy) || !trimNonEmpty(ws.ExecutedBy) {
		return nil, store.ET1("execute", "", "Attribution", "DP-ID-E attribution roles Requested By / Executed By are mandatory on the eligibility stage; no anonymous execution")
	}
	if !trimNonEmpty(ws.Provider) {
		return nil, store.ET1("execute", "", "Provider", "provider designation is mandatory eligibility provenance (DG-08 DP-ID-C); carried as provenance, never authority")
	}
	if !trimNonEmpty(ws.KnowledgeState) {
		return nil, store.ET1("execute", "", "Knowledge State", "knowledge-state designation is the mandatory eligibility replay pin (R-2 replay-required input)")
	}

	s := &InterpretiveEligibilitySet{
		PerspectiveID:      ws.PerspectiveID,
		PerspectiveVersion: ws.PerspectiveVersion,
		WorkingSetDigest:   ws.Digest,
		ExplicitNone:       ws.ExplicitNone,
		Entries:            []IESEntry{},
		ExecutionState: ExecutionState{
			FlowType:           "",
			DeterminismProfile: determinismProfile,
		},
	}
	if ws.ExplicitNone {
		if exec != nil {
			return nil, store.ET1("execute", "", "Lineage", "an explicit-None working set discloses that no Perspective executed and cannot be formed against an executed perspective (DG-06 DP-P9)")
		}
		if ev != nil {
			return nil, store.ET1("execute", "", "Lineage", "an explicit-None working set discloses that no Perspective executed and cannot bind a weighted evaluation (DG-06 DP-P9)")
		}
	} else {
		if exec == nil {
			return nil, store.ET1("execute", "", "Lineage", "interpretive eligibility formation requires the executed perspective the working set was formed from (RS-3 → RS-4 → RS-6 lineage; DG-10)")
		}
		if exec.PerspectiveID != ws.PerspectiveID || exec.PerspectiveVersion != ws.PerspectiveVersion ||
			exec.Digest != ws.PerspectiveExecutionDigest {
			return nil, store.ET1("execute", "", "Lineage",
				fmt.Sprintf("the executed perspective %s@%s is not the perspective the working set was formed from %s@%s — cross-perspective eligibility formation is refused (RS-3 → RS-4 → RS-6 lineage)",
					exec.PerspectiveID, exec.PerspectiveVersion, ws.PerspectiveID, ws.PerspectiveVersion))
		}
		s.PerspectiveExecutionDigest = exec.Digest
		if ev != nil {
			if ev.WorkingSetDigest != ws.Digest {
				return nil, store.ET1("execute", "", "Lineage", "the weighted evaluation does not bind the working set the eligibility set was formed from (RS-4 → evaluation → RS-6 lineage)")
			}
			if ev.PerspectiveExecutionDigest != exec.Digest || ev.PerspectiveID != exec.PerspectiveID ||
				ev.PerspectiveVersion != exec.PerspectiveVersion {
				return nil, store.ET1("execute", "", "Lineage", "the weighted evaluation does not bind the executed perspective the working set was formed from (RS-3 → evaluation → RS-6 lineage)")
			}
			if ev.ExplicitNone {
				return nil, store.ET1("execute", "", "Lineage", "the weighted evaluation discloses the explicit-None posture and cannot bind an executed perspective (DG-06 DP-P9)")
			}
			s.EvaluationDigest = ev.Digest
		}
	}

	// Admission over the Initial Working Set, in working-set order (never
	// reordered — partitioned flows filter entry indices per partition):
	// every item is disclosed — admitted into the eligibility set when its
	// target class carries a lens-admissible register carrier, disclosed as
	// outside the interpretive eligibility surface otherwise (never refused,
	// never fabricated; IWS-2).
	for _, item := range ws.Items {
		if !lensAdmissibleClasses[item.Reference.TargetClass] {
			s.admissionExplanations = append(s.admissionExplanations, AdmissionExplanation{
				Reference: item.Reference,
				Admitted:  false,
				Explanation: "record " + item.Reference.TargetClass + "/" + item.Reference.Identifier +
					" carries no lens-admissible register carrier at register revision 18 — the item is " +
					"disclosed as outside the interpretive eligibility surface (RS-6; never refused, " +
					"never fabricated, disclosed interpretation)",
			})
			continue
		}
		s.admissionExplanations = append(s.admissionExplanations, AdmissionExplanation{
			Reference: item.Reference,
			Admitted:  true,
			Explanation: "record " + item.Reference.TargetClass + "/" + item.Reference.Identifier +
				" is lens-admissible (" + item.Reference.TargetClass + "): admitted into the interpretive " +
				"eligibility set with declared initial attribution postures (IWS-2; IA-05 §4.4)",
		})
		s.Entries = append(s.Entries, IESEntry{
			Target:            item.Reference,
			Attribution:       initialAttribution(),
			Accretions:        []Accretion{},
			ConfidenceBinding: iesConfidenceUnbound,
			Provenance:        item.Explanation,
		})
	}

	s.Digest = iesDigest(s)
	return s, nil
}

// validateSubstrate applies the structural validation posture of a
// rehydrated substrate IES (Engram Rehydration flow): the substrate must be
// present, carry a non-empty digest and carry the determinism profile.
// No deeper validation is performed — the substrate is consumed as an
// executed prior estate (structural validation only; disclosed posture).
func validateSubstrate(s *InterpretiveEligibilitySet) error {
	if s == nil {
		return store.ET1("execute", "", "Rehydrated", "the Engram Rehydration flow requires a rehydrated substrate eligibility set — the runtime reads, never invents")
	}
	if !trimNonEmpty(s.Digest) {
		return store.ET1("execute", "", "Rehydrated", "the rehydrated substrate eligibility set carries no digest: the substrate is consumed as an executed prior estate and must carry its execution digest")
	}
	if !trimNonEmpty(s.ExecutionState.DeterminismProfile) {
		return store.ET1("execute", "", "Rehydrated", "the rehydrated substrate eligibility set carries no determinism profile: the substrate is consumed as an executed prior estate and must carry its execution posture")
	}
	return nil
}

// iesDigest derives the canonical IES digest: a SHA-256 over every field
// and every entry — identity, lineage digests, execution state, and the
// canonical rendering of each entry (target reference, attribution state
// over sorted dimension keys, ordered accretion register, confidence
// binding, provenance). The derivation is deterministic — no timestamps, no
// ambient state, no map-order dependence (PC-3). Formation computes the
// digest over the formed estate; terminalisation recomputes it over the
// executed estate (disclosed interpretation).
func iesDigest(s *InterpretiveEligibilitySet) string {
	h := sha256.New()
	writeDigestLine(h, "perspective-id", s.PerspectiveID)
	writeDigestLine(h, "perspective-version", s.PerspectiveVersion)
	writeDigestLine(h, "perspective-execution-digest", s.PerspectiveExecutionDigest)
	writeDigestLine(h, "working-set-digest", s.WorkingSetDigest)
	writeDigestLine(h, "evaluation-digest", s.EvaluationDigest)
	writeDigestLine(h, "explicit-none", fmt.Sprintf("%t", s.ExplicitNone))
	writeDigestLine(h, "flow-type", s.ExecutionState.FlowType)
	writeDigestLine(h, "determinism-profile", s.ExecutionState.DeterminismProfile)
	for i, entry := range s.Entries {
		writeDigestLine(h, fmt.Sprintf("entry-%d-target-class", i), entry.Target.TargetClass)
		writeDigestLine(h, fmt.Sprintf("entry-%d-target-identifier", i), entry.Target.Identifier)
		for _, dim := range sortedKeys(entry.Attribution) {
			writeDigestLine(h, fmt.Sprintf("entry-%d-attribution-%s", i, dim), entry.Attribution[dim])
		}
		for j, acc := range entry.Accretions {
			writeDigestLine(h, fmt.Sprintf("entry-%d-accretion-%d-stage", i, j), itoa(acc.Stage))
			writeDigestLine(h, fmt.Sprintf("entry-%d-accretion-%d-lens", i, j), acc.Lens+"@"+acc.Version)
			writeDigestLine(h, fmt.Sprintf("entry-%d-accretion-%d-flow", i, j), acc.FlowType)
			writeDigestLine(h, fmt.Sprintf("entry-%d-accretion-%d-unpacking", i, j), acc.Unpacking)
			writeDigestLine(h, fmt.Sprintf("entry-%d-accretion-%d-dimension", i, j), acc.Dimension)
			writeDigestLine(h, fmt.Sprintf("entry-%d-accretion-%d-posture", i, j), acc.Posture)
			writeDigestLine(h, fmt.Sprintf("entry-%d-accretion-%d-source", i, j), acc.Source)
			writeDigestLine(h, fmt.Sprintf("entry-%d-accretion-%d-constraint", i, j), itoa(acc.ConstraintIndex))
			writeDigestLine(h, fmt.Sprintf("entry-%d-accretion-%d-conflict", i, j), itoa(acc.ConflictRecordIndex))
			writeDigestLine(h, fmt.Sprintf("entry-%d-accretion-%d-explanation", i, j), acc.Explanation)
		}
		writeDigestLine(h, fmt.Sprintf("entry-%d-confidence-binding", i), entry.ConfidenceBinding)
		writeDigestLine(h, fmt.Sprintf("entry-%d-provenance", i), entry.Provenance)
	}
	sum := h.Sum(nil)
	return hex.EncodeToString(sum)
}

// sortedKeys returns the sorted keys of an attribution state.
func sortedKeys(state AttributionState) []string {
	keys := make([]string, 0, len(state))
	for k := range state {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
