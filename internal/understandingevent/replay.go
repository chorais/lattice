// Replay foundation for the FA-UNDERSTANDING-EVENT contract realisation
// (ECOS-F:15 WS-B-4, milestone M-B4-5 "Replay Complete", deliverable
// WS-B-4-IMP-D6 / WS-B-4-D6;
// AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-ADDENDUM-01).
//
// Doctrine anchors (fixed inputs; no new semantics introduced):
//
//	DP-R3 (DG-10 disposition §5): the completed Understanding Event is
//	  the replay record. Replay reconstructs transient state from
//	  recorded inputs. Replay never mutates history.
//	DP-R4 (DG-10 disposition §6): Lens Chain, Perspective Selection and
//	  Stage Ordering are deterministic; provider execution may be
//	  non-deterministic. Divergence shall be classified, never hidden.
//	DP-R5 (DG-10 disposition §7): provider identity remains provenance
//	  and never becomes authority.
//	DP-R9 (DG-10 disposition §11): re-evaluation re-enters the normal
//	  runtime pipeline through RS-1 Invocation. Replay is not
//	  re-evaluation: nothing in this file creates an Event.
//	DG-10 disposition §13: RO-1..RO-5 are the closed replay outcome
//	  space, and replay classification is a mandatory runtime capability.
//	  The vocabulary lives here; outcome assignment happens only at
//	  replay execution (WS-D) — never fabricated at the record surface.
//	RAT-B (M-B4-3 ratification) and ADDENDUM-05 §10: replay distinguishes
//	  Historical Observation from Replay Observation as different event
//	  sources. The recorded signal lineage of a completed Event is
//	  Historical Observation; a replay execution that re-projects signals
//	  stamps them Replay Observation via SignalEnvelopes(e,
//	  stimulus.SourceReplay) — and never rewrites historical observation,
//	  which is impossible by construction (completed records are
//	  immutable, M-B4-4).
//
// Milestone scope (M-B4-5): replay loading, replay reconstruction and
// replay provenance retrieval — the replay anchor is loadable from every
// certified provider, transient runtime inputs are reconstructable from the
// record alone (no external reconstruction), and the provenance an auditor
// needs to classify a replay is retrievable without executing it. Full
// replay execution — actually re-running stages RS-3..RS-11 and assigning a
// replay outcome — is WS-D work and is deliberately absent here.
//
// Disclosed posture (M-B4-5): ReplayLoad accepts Completed records only
// (DP-R3). A Failed record is a distinct terminal posture (F-MB44-A,
// M-B4-4 disposition) and is not a commissioned replay source; post-mortem
// replay of Failed executions would require an Authority determination.
package understandingevent

import (
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/stimulus"

	"github.com/chorais/lattice/internal/store"
)

// The closed replay outcome space (DG-10 disposition §13). Outcomes are
// assigned only by replay execution (WS-D); the record surface carries the
// vocabulary so classification can never silently widen.
const (
	ReplayOutcomeReproduced = "Reproduced" // RO-1
	ReplayOutcomeEquivalent = "Equivalent" // RO-2
	ReplayOutcomeDiverged   = "Diverged"   // RO-3
	ReplayOutcomeFailed     = "Failed"     // RO-4
	ReplayOutcomeEscalated  = "Escalated"  // RO-5
)

// ReplayOutcomes returns the closed replay outcome set in declared RO order.
func ReplayOutcomes() []string {
	return []string{
		ReplayOutcomeReproduced,
		ReplayOutcomeEquivalent,
		ReplayOutcomeDiverged,
		ReplayOutcomeFailed,
		ReplayOutcomeEscalated,
	}
}

// IsReplayOutcome reports whether s is a member of the closed RO-1..RO-5 set.
func IsReplayOutcome(s string) bool {
	switch s {
	case ReplayOutcomeReproduced, ReplayOutcomeEquivalent, ReplayOutcomeDiverged,
		ReplayOutcomeFailed, ReplayOutcomeEscalated:
		return true
	}
	return false
}

// ReplayLoad is the replay loading surface (IMP-D6): resolve the replay
// record from a certified provider and prepare its replay anchor. Per DP-R3
// the replay record is the completed Understanding Event: a record that has
// not passed the RS-12 completion boundary is refused — the replay anchor is
// history, and only history replays. Failures are typed ET-1 (identity
// resolution failures flow through Resolve; the placeholder identity is
// refused upstream by both surfaces).
func ReplayLoad(provider store.Store, id string) (ReplayInputs, error) {
	e, err := Resolve(provider, id)
	if err != nil {
		return ReplayInputs{}, err
	}
	if !IsCompleted(e) {
		return ReplayInputs{}, store.ET1("replay-load", "", "Lifecycle",
			"the replay record is the completed Understanding Event (DG-10 DP-R3); lifecycle is "+e.Lifecycle)
	}
	return ReplayPrepare(e)
}

// ReplayContext is the reconstruction of an execution's transient runtime
// state from the recorded replay anchor (DP-R3: replay reconstructs
// transient state from recorded inputs — the Event record alone, no
// external reconstruction). It is a pure projection: reconstruction never
// writes, never creates an Event (re-evaluation re-enters through RS-1,
// DP-R9) and never mutates history.
type ReplayContext struct {
	// Inputs is the full replay-anchor projection (ReplayPrepare): every
	// recorded input the Understanding Runtime stages consume.
	Inputs ReplayInputs

	// LensChain is the deterministic interpretive surface (DP-R4): the
	// applied lens chain with declared order, versions and flow types,
	// ordering-verified against the record's stage ordering.
	LensChain []LensEntry

	// Provider is the non-deterministic execution surface (DP-R4):
	// provider execution provenance, which a replay may reproduce,
	// approximate or diverge from — divergence is classified (RO-3),
	// never hidden. Provider identity remains provenance and never
	// becomes authority (DP-R5).
	Provider map[string]any
}

// Reconstruct rebuilds the transient runtime state of a completed execution
// from its replay anchor (IMP-D6 replay reconstruction). The lens chain is
// order-verified (DP-R4 stage ordering is deterministic; the declared
// positions must be exactly 0..n-1 in chain order) and the DP-R4 boundary is
// made explicit: deterministic surfaces (lens chain, stage ordering, flow
// types) are separated from the non-deterministic provider surface.
func Reconstruct(inputs ReplayInputs) (ReplayContext, error) {
	if !trimNonEmpty(inputs.EventID) {
		return ReplayContext{}, store.ET1("replay-reconstruct", "", "EventID",
			"replay reconstruction requires a declared event identity (DG-08 DP-ID-A)")
	}
	if inputs.Lifecycle != LifecycleCompleted {
		return ReplayContext{}, store.ET1("replay-reconstruct", "", "Lifecycle",
			"the replay record is the completed Understanding Event (DG-10 DP-R3); lifecycle is "+inputs.Lifecycle)
	}
	if err := verifyChainOrder(inputs.LensChain); err != nil {
		return ReplayContext{}, err
	}
	return ReplayContext{
		Inputs:    inputs,
		LensChain: inputs.LensChain,
		Provider:  inputs.UnderstandingProvider,
	}, nil
}

// verifyChainOrder enforces the DP-R4 deterministic stage-ordering surface:
// a reconstructed replay runs the chain exactly as declared — positions must
// be 0..n-1 in declared chain order, with no gaps and no reordering.
func verifyChainOrder(chain []LensEntry) error {
	for i, entry := range chain {
		if entry.Position != i {
			return store.ET1("replay-reconstruct", "", "Lens Chain",
				"declared stage ordering must be contiguous from zero in chain order (DG-10 DP-R4): position "+
					itoa(entry.Position)+" at chain index "+itoa(i))
		}
	}
	return nil
}

// ReplayProvenance is the replay provenance retrieval surface (IMP-D6 /
// DP-R3): everything a replay auditor needs to reconstruct and classify an
// execution without executing it. Deterministic surfaces (DP-R4) are
// separated from the non-deterministic provider surface so that a RO-3
// Diverged outcome can be attributed, never hidden.
type ReplayProvenance struct {
	EventID   string
	Lifecycle string

	// Attribution (DG-08 DP-ID-E) — no anonymous execution.
	Attribution Attribution

	// Deterministic surfaces (DP-R4): the declared lens chain and its
	// per-stage flow types (DG-07 D5.2) in chain order.
	LensChain []LensEntry
	FlowTypes []string

	// Non-deterministic surface (DP-R4/DP-R5): provider execution
	// provenance and the declared determinism profile. Provider identity
	// remains provenance and never becomes authority.
	Provider           map[string]any
	DeterminismProfile map[string]any

	// Signal lineage (DP-UE-C): the recorded carriage is Historical
	// Observation (RAT-B / ADDENDUM-05 §10). A replay execution re-projects
	// signals as Replay Observation and never rewrites this lineage.
	SignalSource   string
	SignalCarriage []map[string]any

	// Understanding Confidence carriage (DP-UE-D): Present/Absent exactly
	// as recorded — replay preserves carriage, never infers it (ACM-5).
	ConfidencePresent       bool
	UnderstandingConfidence string

	// ReplayOutcome is the RO-1..RO-5 classification assigned by replay
	// execution (WS-D, DG-10 §13). Provenance retrieval never assigns one:
	// the empty value means unassigned, never fabricated.
	ReplayOutcome string
}

// ReplayProvenanceOf derives the provenance view of a replay anchor. The
// derivation is pure: it copies what the record carries and derives nothing
// else (faithful projection discipline, ReplayPrepare).
func ReplayProvenanceOf(inputs ReplayInputs) ReplayProvenance {
	flowTypes := make([]string, 0, len(inputs.LensChain))
	for _, entry := range inputs.LensChain {
		flowTypes = append(flowTypes, entry.FlowType)
	}
	signals := inputs.SignalCarriage
	if len(signals) == 0 {
		signals = nil
	}
	return ReplayProvenance{
		EventID:                 inputs.EventID,
		Lifecycle:               inputs.Lifecycle,
		Attribution:             inputs.Attribution,
		LensChain:               inputs.LensChain,
		FlowTypes:               flowTypes,
		Provider:                inputs.UnderstandingProvider,
		DeterminismProfile:      inputs.DeterminismProfile,
		SignalSource:            stimulus.SourceHistorical,
		SignalCarriage:          signals,
		ConfidencePresent:       inputs.ConfidencePresent,
		UnderstandingConfidence: inputs.UnderstandingConfidence,
		ReplayOutcome:           "",
	}
}

// ReplayRecordOf is a convenience composition for the replay foundation's
// contract surface (load → anchor): a resolved, completed record projected
// to its replay anchor (B4-E2E-6). Persistence-layer replay execution is
// WS-D work.
func ReplayRecordOf(e gen.UnderstandingEvent) (ReplayInputs, ReplayProvenance, error) {
	if !IsCompleted(e) {
		return ReplayInputs{}, ReplayProvenance{}, store.ET1("replay-record", "", "Lifecycle",
			"the replay record is the completed Understanding Event (DG-10 DP-R3); lifecycle is "+e.Lifecycle)
	}
	inputs, err := ReplayPrepare(e)
	if err != nil {
		return ReplayInputs{}, ReplayProvenance{}, err
	}
	return inputs, ReplayProvenanceOf(inputs), nil
}
