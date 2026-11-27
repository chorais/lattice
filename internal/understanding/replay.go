package understanding

import (
	"errors"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// Deterministic replay (ECOS-F:8:5 D-1, adopted as the governing replay
// baseline; the replay obligations RP-1..RP-6 and the four replay phases
// P-1..P-4):
//
//	RP-1 replay reproduces the Understanding Artefact;
//	RP-2 replay reproduces provenance;
//	RP-3 replay reproduces references;
//	RP-4 replay reuses Registry Seam resolution requirements;
//	RP-5 replay re-executes Layer-B trust evaluation;
//	RP-6 trust verdicts are never replayed.
//
// Governing principle: replay reproduces production; replay does not
// reproduce trust. The replay re-executes production deterministically from
// the pinned inputs, re-evaluates trust at the replay use point, and
// compares the re-produced digest against the carried canonical production
// digest (INV-8-22). Its only output is replay evidence; evidence, if
// persisted, enters through admission itself (IP-5).

// Replay failure classes FM-1..FM-5 (ECOS-F:8:5 D-6, adopted as the
// governing replay-failure baseline): typed, fail-closed conditions —
// a replay mismatch does not degrade, does not retry and does not
// self-repair.
const (
	FM1 = "FM-1" // replay refusal: unpinable input, revision mismatch, FF-4 or E-classified
	FM2 = "FM-2" // replay mismatch: INV-8-22 digest divergence; never retry/degrade/repair
	FM3 = "FM-3" // replay incompleteness: no partial claims
	FM4 = "FM-4" // trust-evaluation divergence: replay-time trust lifecycle violation
	FM5 = "FM-5" // provenance incompleteness: FF-9
)

// ReplayReport is the completed replay's evidence-bearing report. It is a
// value consumed by the caller's use frame; the report is not persisted by
// this package — evidence enters through admission if persisted (IP-5).
type ReplayReport struct {
	// Identity is the replayed artefact's identity (RP-1: replay produces
	// the same identity; replay never mints).
	Identity Identity
	// PhasesCompleted lists the replay phases completed in order
	// (P-1..P-4). An incomplete replay never reaches the comparison phase
	// and produces no claim (FM-3).
	PhasesCompleted []string
	// PinnedInputs are the pinned replay inputs consumed (P-1).
	PinnedInputs ProductionInput
	// CarriedDigest is the artefact's carried canonical production digest.
	CarriedDigest string
	// RecomputedDigest is the re-produced record's digest (P-2/P-4).
	RecomputedDigest string
	// DigestMatch reports the INV-8-22 comparison outcome.
	DigestMatch bool
	// TrustReevaluatedAtReplayUsePoint records that Layer-B trust was
	// re-evaluated at the replay use point (RP-5) — the verdict itself is
	// never carried in the report (RP-6: trust verdicts are never
	// replayed, never persisted, never survive evaluation).
	TrustReevaluatedAtReplayUsePoint bool
	// Evidence carries the replay-half evidence item (E-1) produced by the
	// completed replay.
	Evidence []EvidenceItem
}

// pinnedInputKeys are the R-2 replay-required input keys (:8:0 D-7): every
// replay-required input must be carried as provenance or canonical digest —
// knowledge state, perspective, lens chain, reasoning goal, strategy,
// provider, provider version, model version, context (INV-8-21).
var pinnedInputKeys = []string{
	"knowledge-state", "perspective", "lens-chain", "reasoning-goal",
	"strategy", "provider", "provider-version", "model-version", "context",
}

// Replay executes deterministic replay of an admitted Understanding Artefact
// through its four phases. Any failure is typed and fail closed; a failed
// replay produces no claim and no partial evidence (FM-3).
//
//	err replay refusal (FM-1)
func Replay(a gen.Understanding, producer Producer, resolver *Resolver, useInputs EvaluationInputs) (ReplayReport, error) {
	report := ReplayReport{Identity: IdentityOf(a)}

	// P-1 — Pinning validation: the pinned set is exactly the provenance
	// carriage; every replay-required input must be pinable to provenance or
	// canonical digest (INV-8-21). Provenance incompleteness is FM-5 (FF-9);
	// an unpinable required input is FM-1 (F-12 posture). Reference carriage
	// resolves through the Registry Seam exactly as at use (RP-4); a
	// resolution failure is FM-1 (FF-4/E-classified per the catalogue).
	if a.ReplayPins == nil || len(a.ReplayPins) == 0 {
		return report, store.ET1("replay", FM1, "Replay Pins",
			"P-1 refusal: no replay pins carried; the pinned set is the provenance carriage (INV-8-21)")
	}
	if a.CanonicalInputDigests == nil || len(a.CanonicalInputDigests) == 0 {
		return report, store.ET1("replay", FM1, "Canonical Input Digests",
			"P-1 refusal: no canonical input digests carried (R-C5; INV-8-21)")
	}
	if err := validatePostureFloorObservability(a); err != nil {
		return report, store.ET1("replay", FM5, "Provenance",
			"P-1 refusal: provenance incompleteness — the carriage floor is unanswerable for replay (INV-8-9; FM-5): "+err.Error())
	}
	pins := ProductionInput{}
	for _, key := range pinnedInputKeys {
		if !nonEmptyProvenanceElement(a.ReplayPins, key) {
			return report, store.ET1("replay", FM1, "Replay Pins",
				"P-1 refusal: replay-required input unpinable — "+key+" is not carried as provenance or canonical digest (INV-8-21; F-12; never approximated or substituted)")
		}
	}
	var err error
	if pins, err = readPins(a); err != nil {
		return report, err
	}
	if resolver != nil {
		groups := [][]gen.RecordReference{a.SourceKnowledge, a.Evidence, a.Supersedes, a.DerivedFrom, a.UnderstandingReferences, a.BoundaryReferences}
		for _, group := range groups {
			for _, ref := range group {
				if _, err := resolver.ResolveReference(ref); err != nil {
					return report, store.ET1("replay", FM1, "",
						"P-1 refusal: reference carriage does not resolve through the Registry Seam (RP-4; FF-4 posture): "+err.Error())
				}
			}
		}
	}
	report.PhasesCompleted = append(report.PhasesCompleted, "P-1 pinning validation")
	report.PinnedInputs = pins

	// P-2 — Re-execution: the producer re-executes deterministically over
	// the pinned inputs; replay reproduces the artefact (RP-1), provenance
	// (RP-2) and references (RP-3) without minting, rewriting or repairing.
	if producer == nil {
		return report, store.ET1("replay", FM1, "", "P-2 refusal: no producer supplied; no implicit provider exists")
	}
	output, err := producer.Produce(report.PinnedInputs)
	if err != nil {
		return report, store.ET1("replay", FM1, "", "P-2 refusal: deterministic production failed; no fallback producer exists: "+err.Error())
	}
	reproduced := a
	reproduced.UnderstandingResults = output.Results
	reproduced.UnderstandingCandidates = output.Candidates
	reproduced.UnderstandingSignals = output.Signals
	// Provenance is reproduced, never rewritten (RP-2; CR-5): the
	// re-produced candidate carries the admitted baseline chain unchanged.
	recomputed, err := ComputeDigest(reproduced)
	if err != nil {
		return report, err
	}
	report.PhasesCompleted = append(report.PhasesCompleted, "P-2 re-execution")
	report.RecomputedDigest = recomputed

	// P-3 — Replay-time trust evaluation: Layer-B trust is re-evaluated at
	// the replay use point (RP-5). No trust verdict is read from carriage,
	// from provenance or from any prior evaluation (RP-6: trust verdicts are
	// never replayed); the fresh verdict is disposed of at post-use and
	// nothing survives. A refusal is typed, loud and fail closed (FF-10).
	if _, err := EvaluateAtUse(useInputs); err != nil {
		return report, store.ET1("replay", FM4, "",
			"P-3 divergence: replay-time trust evaluation did not complete the use-time lifecycle (RT posture; FM-4): "+err.Error())
	}
	report.PhasesCompleted = append(report.PhasesCompleted, "P-3 replay-time trust evaluation")
	report.TrustReevaluatedAtReplayUsePoint = true

	// P-4 — Comparison and evidence: the re-produced digest is compared
	// against the carried canonical production digest (INV-8-22). A mismatch
	// is FM-2: fail closed, typed, loud — never retried, never degraded,
	// never self-repaired. A completed replay yields the E-1 evidence item;
	// no partial claim exists on any failure path (FM-3).
	report.CarriedDigest = a.CanonicalProductionDigest
	report.DigestMatch = report.CarriedDigest == report.RecomputedDigest
	if !report.DigestMatch {
		return report, store.ET1("replay", FM2, "Canonical Production Digest",
			"P-4 replay mismatch: re-produced digest diverges from the carried canonical production digest (INV-8-22); never retried, degraded or repaired")
	}
	report.PhasesCompleted = append(report.PhasesCompleted, "P-4 comparison and evidence")
	item, err := ReplayEvidenceE1(report)
	if err != nil {
		return report, err
	}
	report.Evidence = append(report.Evidence, item)
	return report, nil
}

// readPins reads the pinned replay inputs from the artefact's replay-pin
// carriage into the typed input set.
func readPins(a gen.Understanding) (ProductionInput, error) {
	pins := ProductionInput{}
	str := func(key string) (string, error) {
		v, ok := a.ReplayPins[key]
		if !ok {
			return "", store.ET1("replay", FM1, "Replay Pins", "pinned input missing: "+key)
		}
		s, ok := v.(string)
		if !ok || s == "" {
			return "", store.ET1("replay", FM1, "Replay Pins", "pinned input is not a non-empty scalar: "+key)
		}
		return s, nil
	}
	var err error
	if pins.KnowledgeState, err = str("knowledge-state"); err != nil {
		return pins, err
	}
	if pins.Perspective, err = str("perspective"); err != nil {
		return pins, err
	}
	if pins.ReasoningGoal, err = str("reasoning-goal"); err != nil {
		return pins, err
	}
	if pins.Strategy, err = str("strategy"); err != nil {
		return pins, err
	}
	if pins.Context, err = str("context"); err != nil {
		return pins, err
	}
	if pins.Provider.Provider, err = str("provider"); err != nil {
		return pins, err
	}
	if pins.Provider.ProviderVer, err = str("provider-version"); err != nil {
		return pins, err
	}
	if pins.Provider.ModelVersion, err = str("model-version"); err != nil {
		return pins, err
	}
	chain, ok := a.ReplayPins["lens-chain"].([]any)
	if !ok {
		return pins, store.ET1("replay", FM1, "Replay Pins", "pinned input is not a sequence: lens-chain")
	}
	for _, el := range chain {
		s, ok := el.(string)
		if !ok || s == "" {
			return pins, store.ET1("replay", FM1, "Replay Pins", "lens-chain element is not a non-empty scalar")
		}
		pins.LensChain = append(pins.LensChain, s)
	}
	return pins, nil
}

// ErrReplayNeverRepaired carries the FM-2 posture verbatim for evidence
// surfaces: a replay mismatch does not degrade, does not retry and does not
// self-repair; the divergent run produces no valid evidence and no partial
// claim.
var ErrReplayNeverRepaired = errors.New("FM-2: replay mismatch fails closed — never retried, never degraded, never self-repaired; no partial claim exists (FM-3)")
