// Reasoning Goal Resolution — the RS-7 surface of the WS-D Understanding
// Generation runtime (AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01; DG-10 runtime
// architecture), authorised by AUTHORITY-ECOS-F-15-WS-D-UR-01-DISPOSITION-01
// with the canonical Understanding Result structure (WS-D-UR-01) as fixed
// input.
//
// RS-7 resolves the Reasoning Goal for generation from the RS-6 interpretive
// synthesis exactly as the Lens layer produced it (WS-D-UR-01 §8 recommended
// sequence: the goal resolves from the synthesis `ReasoningGoal` / `HandOff`
// carriage into the pinned generation goal). The resolution is a condition,
// never a record: it performs no store reads, no store writes and mints no
// record fields of its own (UR-F1; register revision 18).
//
// Fail-closed posture (RAT-D-D1): a synthesis that carries no reasoning-goal
// pin is a disclosed failure — Understanding Generation cannot resolve an
// aim from an undeclared interpretive posture, and nothing is defaulted or
// inferred. An aborted chain synthesises nothing and therefore resolves no
// goal (the WS-C-2 posture carried forward: the event completes without an
// Engram).
//
// Determinism (UR-F3): the resolution digest is a canonical function of the
// declared aim, the disclosed resolution posture, the synthesis lineage
// digests and the inherited attribution alone — no wall-clock time, no
// ambient state. Identical synthesis inputs reproduce a byte-identical
// resolution (INV-8 posture).
package generation

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/store"
)

// goalResolutionDeclared is the disclosed resolution posture of a goal
// resolved from the synthesis interpretive-aim carriage (DG-06 DP-P8). The
// posture is the only resolution path: the runtime never infers, widens or
// substitutes an aim.
const goalResolutionDeclared = "Declared Pin (resolved from the RS-6 synthesis interpretive-aim carriage; DG-06 DP-P8)"

// ResolvedReasoningGoal is the RS-7 resolution condition: the reasoning goal
// that governs a generation execution, resolved from the RS-6 interpretive
// synthesis and pinned for the generation chain (RS-8 → RS-9 consume it
// exactly as resolved). A condition, never a record.
type ResolvedReasoningGoal struct {
	// Aim is the declared reasoning goal (the synthesis's interpretive-aim
	// pin, DG-06 DP-P8) — carried verbatim, never rewritten.
	Aim string
	// Resolution is the disclosed resolution posture: how the aim was
	// resolved and from which carriage.
	Resolution string
	// SynthesisDigest / ExecutionDigest / WorkingSetDigest are the RS-6/RS-5/
	// RS-4 lineage pins the goal was resolved over — the goal is valid for
	// this lineage only.
	SynthesisDigest  string
	ExecutionDigest  string
	WorkingSetDigest string
	// RequestedBy / ExecutedBy / Provider / KnowledgeState are the DP-ID-E
	// attribution and DG-08 DP-ID-C provenance inherited from the synthesis
	// invocation — the generation chain runs under one attribution only.
	RequestedBy    string
	ExecutedBy     string
	Provider       string
	KnowledgeState string
	// Digest is the canonical resolution digest over the aim, the resolution
	// posture, the lineage pins and the attribution (UR-F3 determinism).
	Digest string
}

// Carriage renders the goal into the mapping carried into a Understanding
// Event through understandingevent.WithReasoningGoal — the ratified carriage
// boundary. No key here names a governance-decision surface: the goal
// carries provenance and lineage, never authority.
func (g *ResolvedReasoningGoal) Carriage() map[string]any {
	return map[string]any{
		"Aim":                g.Aim,
		"Resolution":         g.Resolution,
		"Synthesis Digest":   g.SynthesisDigest,
		"Execution Digest":   g.ExecutionDigest,
		"Working Set Digest": g.WorkingSetDigest,
		"Requested By":       g.RequestedBy,
		"Executed By":        g.ExecutedBy,
		"Provider":           g.Provider,
		"Knowledge State":    g.KnowledgeState,
		"Digest":             g.Digest,
	}
}

// ResolveReasoningGoal resolves the RS-7 Reasoning Goal from a completed
// RS-6 interpretive synthesis. The synthesis is consumed exactly as
// produced — the stage re-derives nothing and reaches into no other
// package's internals.
//
// Refusals (all typed ET-1, fail-closed):
//
//   - nil synthesis — nothing has been synthesised to resolve over.
//   - aborted chain — an aborted chain synthesises nothing; the event
//     completes without an Engram (WS-C-2 posture; RAT-D-D1 lineage).
//   - no reasoning-goal pin — RAT-D-D1: the disclosed failure; no aim is
//     defaulted, inferred or widened.
//   - missing lineage digests or attribution floors — the DP-ID-E /
//     DP-ID-C / R-2 floors of the generation chain.
func ResolveReasoningGoal(s *lens.Synthesis) (*ResolvedReasoningGoal, error) {
	if s == nil {
		return nil, store.ET1("reasoning-goal", "", "",
			"reasoning goal resolution requires an interpretive synthesis — nothing has been synthesised to resolve a goal over (DG-10)")
	}
	if s.Status != lens.StatusCompleted {
		return nil, store.ET1("reasoning-goal", "", "Status",
			"an aborted lens chain synthesises nothing and resolves no reasoning goal — the event completes without an Engram; the aborted chain stands Aborted and nothing is fabricated over it")
	}
	if strings.TrimSpace(s.ReasoningGoal) == "" {
		return nil, store.ET1("reasoning-goal", "", "Reasoning Goal",
			"no reasoning goal is carried by the synthesis — Understanding Generation cannot resolve an aim from an undeclared interpretive posture (DG-06 DP-P8); the failure is disclosed, never defaulted (RAT-D-D1)")
	}
	if s.Digest == "" || s.ExecutionDigest == "" || s.WorkingSetDigest == "" {
		return nil, store.ET1("reasoning-goal", "", "Lineage",
			"the synthesis lineage digests are mandatory replay pins — a goal resolves over a pinned lineage only, never over an unpinned estate")
	}
	if !trimNonEmpty(s.RequestedBy) || !trimNonEmpty(s.ExecutedBy) {
		return nil, store.ET1("reasoning-goal", "", "Attribution",
			"DP-ID-E attribution roles Requested By / Executed By are mandatory — no anonymous generation stage")
	}
	if !trimNonEmpty(s.Provider) {
		return nil, store.ET1("reasoning-goal", "", "Provider",
			"provider designation is mandatory generation provenance (DG-08 DP-ID-C); carried as provenance, never authority")
	}
	if !trimNonEmpty(s.KnowledgeState) {
		return nil, store.ET1("reasoning-goal", "", "Knowledge State",
			"knowledge-state designation is the mandatory replay pin of the generation chain (R-2 replay-required input)")
	}

	g := &ResolvedReasoningGoal{
		Aim:              s.ReasoningGoal,
		Resolution:       goalResolutionDeclared,
		SynthesisDigest:  s.Digest,
		ExecutionDigest:  s.ExecutionDigest,
		WorkingSetDigest: s.WorkingSetDigest,
		RequestedBy:      s.RequestedBy,
		ExecutedBy:       s.ExecutedBy,
		Provider:         s.Provider,
		KnowledgeState:   s.KnowledgeState,
	}
	g.Digest = goalDigest(g)
	return g, nil
}

// ReplayReasoningGoal replays a resolved goal from its synthesis: the
// resolution is re-derived from the same synthesis and compared against the
// pinned digest — any divergence is a typed ET-1 replay-drift refusal and
// no fabricated replay state is produced (INV-8 posture; RAT-D-D1 lineage).
func ReplayReasoningGoal(s *lens.Synthesis, pinnedDigest string) (*ResolvedReasoningGoal, error) {
	g, err := ResolveReasoningGoal(s)
	if err != nil {
		return nil, err
	}
	if g.Digest != pinnedDigest {
		return nil, store.ET1("reasoning-goal-replay", "", "Digest",
			"the replayed reasoning goal does not reproduce the pinned resolution — replay drift is refused; no fabricated replay state is produced (INV-8; UR-F3)")
	}
	return g, nil
}

// goalDigest derives the canonical resolution digest: a SHA-256 over the
// aim, the resolution posture, the lineage pins and the attribution —
// deterministic, wall-clock-free (UR-F3).
func goalDigest(g *ResolvedReasoningGoal) string {
	h := sha256.New()
	writeDigestLine(h, "aim", g.Aim)
	writeDigestLine(h, "resolution", g.Resolution)
	writeDigestLine(h, "synthesis-digest", g.SynthesisDigest)
	writeDigestLine(h, "execution-digest", g.ExecutionDigest)
	writeDigestLine(h, "working-set-digest", g.WorkingSetDigest)
	writeDigestLine(h, "requested-by", g.RequestedBy)
	writeDigestLine(h, "executed-by", g.ExecutedBy)
	writeDigestLine(h, "provider", g.Provider)
	writeDigestLine(h, "knowledge-state", g.KnowledgeState)
	return hex.EncodeToString(h.Sum(nil))
}
