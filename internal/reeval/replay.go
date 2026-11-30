package reeval

import (
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	understanding "github.com/chorais/lattice/internal/understanding"
)

// Pinned replay for the Re-Evaluation Record (REQ-9-08; ECOS-F:9:3 D-7
// EV-9-V posture). Replay re-derives the evaluation deterministically from
// the record's fully pinned carriage against the current certified estate
// and compares the recomputed canonical evaluation digest against the
// carried digest (INV-9-9). Re-evaluation consumes the certified replay
// estate; it never recreates replay machinery (commission D-6).
//
// The four phases (each fails closed typed before the next runs; replay
// never admits, never mints, never repairs and never retries):
//
//	P-1  carriage pinning validation — every replay-required input is
//	     present in the Replay Context; a missing pin is FM-1 and is never
//	     approximated or substituted (REQ-9-10). The pinned resolver state
//	     explicitly supports the nil-resolver posture: the value "nil" is a
//	     valid pinned resolver state (VL-9 disposition,
//	     AUTHORITY-VL-9-DISPOSITION-01) and validation never treats it as
//	     absence.
//	P-2  deterministic re-execution — the request is reconstructed from the
//	     record's carriage and re-derived through the same classification and
//	     construction path against the current estate. Nothing is admitted
//	     and nothing is minted; the digest is recomputed over the re-derived
//	     record's digest-input surface.
//	P-3  trust re-evaluation at the replay use point — Layer-B use-time
//	     trust through the certified understanding estate (REQ-9-07); the
//	     verdict is discarded at post-use. Refusal is FM-4 (a replay-time
//	     trust lifecycle violation), never silently absorbed.
//	P-4  comparison — the recomputed digest is compared to the carried
//	     digest. Divergence is FM-2: fail closed, nothing mutated, never
//	     retried, never degraded, never repaired. Estate drift (for example
//	     a successor admitted since the record was produced) legitimately
//	     produces FM-2: REQ-9-03 determinism holds for equivalent requests
//	     against the same certified state, and a divergent estate is a
//	     different certified state — the divergence is classified through the
//	     RO-5-classed divergence posture and routed to governance as data.
//
// Replay produces no governance effect and executes nothing (INV-9-5,
// INV-9-6); its report is a condition surface, not a record.

// FM classes for re-evaluation replay (the FM-1..FM-5 lineage, mirrored
// from the certified understanding replay estate and realised for the
// ECOS-REEVAL class).
const (
	FM1 = "FM-1" // replay refusal: unpinable carriage, missing required pin
	FM2 = "FM-2" // replay mismatch: INV-9-9 digest divergence; never retry/degrade/repair
	FM3 = "FM-3" // replay incompleteness: no partial claims
	FM4 = "FM-4" // trust-evaluation divergence: replay-time trust lifecycle violation
	FM5 = "FM-5" // provenance incompleteness: FF-9
)

// ReplayReport is the replay outcome surface: the phases completed, the
// digest comparison, and the trust posture witnessed at the replay use
// point. The report persists nothing and carries no verdict.
type ReplayReport struct {
	Identity                         Identity
	PhasesCompleted                  []string
	CarriedDigest                    string
	RecomputedDigest                 string
	DigestMatch                      bool
	TrustReevaluatedAtReplayUsePoint bool
}

// Replay performs the pinned replay of an admitted Re-Evaluation Record
// (P-1..P-4). See the type documentation for the binding phase order.
func (e *Engine) Replay(rec gen.Reeval, useInputs understanding.EvaluationInputs) (ReplayReport, error) {
	report := ReplayReport{Identity: IdentityOf(rec), CarriedDigest: rec.CanonicalEvaluationDigest}
	// P-1 — carriage pinning validation. Every replay-required input must
	// be present in the Replay Context; a missing pin is FM-1 and is never
	// approximated (REQ-9-10). The nil-resolver posture is explicit: any
	// non-empty resolver-state value — including the literal "nil" — is a
	// valid pinned resolver state (VL-9).
	ctx := rec.ReplayContext
	if !nonEmptyProvenanceElement(ctx, "resolver-state") {
		return report, store.ET1("replay", FM1, "Replay Context",
			"P-1 refusal: the resolver-state pin is absent or empty; no unpinned ambient input exists (REQ-9-08; INV-9-16)")
	}
	if !nonEmptyProvenanceElement(ctx, "trigger-state") {
		return report, store.ET1("replay", FM1, "Replay Context",
			"P-1 refusal: the trigger-state pin is absent or empty; no unpinned ambient input exists (REQ-9-08; INV-9-16)")
	}
	if !nonEmptyProvenanceElement(ctx, "input-digests") {
		return report, store.ET1("replay", FM1, "Replay Context",
			"P-1 refusal: the input-digests pin is absent or empty; the pinned ordered input set carries no digest carriage (REQ-9-08)")
	}
	if !nonEmptyProvenanceElement(ctx, "scope-content") {
		return report, store.ET1("replay", FM1, "Replay Context",
			"P-1 refusal: the scope-content pin is absent or empty; the requested scope is unpinable from the carriage (REQ-9-08)")
	}
	if !nonEmptyProvenanceElement(ctx, "rule-set") {
		return report, store.ET1("replay", FM1, "Replay Context",
			"P-1 refusal: the rule-set pin is absent or empty; the governing evaluation rule set is unpinable from the carriage (REQ-9-08)")
	}
	report.PhasesCompleted = append(report.PhasesCompleted, "P-1 carriage pinning validation")
	// P-2 — deterministic re-execution: reconstruct the request from the
	// record's carriage and re-derive through the same classification and
	// construction path against the current estate. No admission, no
	// minting.
	trigger, err := parseTriggerOrigin(rec.TriggerOrigin)
	if err != nil {
		return report, store.ET1("replay", FM1, "Trigger Origin",
			"P-2 refusal: the carried trigger origin is not the typed-reference form; the carriage is unpinable (REQ-9-08): "+rec.TriggerOrigin)
	}
	inputs := make([]Reference, 0, len(rec.PinnedInputs))
	for _, pin := range rec.PinnedInputs {
		inputs = append(inputs, Reference{Class: pin.TargetClass, Identifier: pin.Identifier})
	}
	scope, ok := ctx["scope-content"].(map[string]any)
	if !ok {
		return report, store.ET1("replay", FM1, "Replay Context",
			"P-2 refusal: the scope-content pin is not a mapping; the requested scope is unpinable from the carriage (REQ-9-08)")
	}
	req := Request{Trigger: trigger, Inputs: inputs, Scope: scope}
	class, basis, def, err := e.derive(req)
	if err != nil {
		return report, store.ET1("replay", FM1, "",
			"P-2 refusal: deterministic re-derivation failed; no fallback derivation exists: "+err.Error())
	}
	recomputed, err := e.construct(req, class, basis, def)
	if err != nil {
		return report, store.ET1("replay", FM1, "",
			"P-2 refusal: deterministic record reconstruction failed; no fallback construction exists: "+err.Error())
	}
	recomputedDigest, err := ComputeDigest(recomputed)
	if err != nil {
		return report, err
	}
	report.PhasesCompleted = append(report.PhasesCompleted, "P-2 deterministic re-execution")
	report.RecomputedDigest = recomputedDigest
	// P-3 — trust re-evaluation at the replay use point (REQ-9-07): the
	// verdict is discarded at post-use; refusal is FM-4, never absorbed.
	verdict, err := understanding.EvaluateAtUse(useInputs)
	if err != nil {
		return report, store.ET1("replay", FM4, "",
			"P-3 refusal: replay-time trust evaluation failed: "+err.Error())
	}
	if !verdict.Permitted {
		return report, store.ET1("replay", FM4, "",
			"P-3 refusal: replay-time trust evaluation returned refusal — a replay-time trust lifecycle violation: "+verdict.RefusalReason)
	}
	report.TrustReevaluatedAtReplayUsePoint = true
	report.PhasesCompleted = append(report.PhasesCompleted, "P-3 trust re-evaluation at replay use point")
	// P-4 — comparison (INV-9-9): the recomputed digest against the carried
	// digest. Divergence is FM-2: fail closed, nothing mutated, never
	// retried, degraded or repaired. Estate drift legitimately produces
	// FM-2 (REQ-9-03 holds for the same certified state).
	if recomputedDigest != rec.CanonicalEvaluationDigest {
		return report, store.ET1("replay", FM2, "Canonical Evaluation Digest",
			"P-4 divergence: the recomputed digest does not match the carried digest (INV-9-9); the divergence is classified through the RO-5-classed divergence posture, fail closed, never repaired — the certified state has changed since the record was produced (REQ-9-03)")
	}
	report.DigestMatch = true
	report.PhasesCompleted = append(report.PhasesCompleted, "P-4 comparison and evidence")
	return report, nil
}
