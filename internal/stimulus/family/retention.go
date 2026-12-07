package family

import (
	"fmt"

	"github.com/chorais/lattice/internal/store"
)

// RetentionClass is the retention dimension of the adopted behavioural
// architecture — independent of Outcome Class and of Replay Guarantee
// (RETENTION-DISPOSITION-01 §4: "Retention determines retention").
//
// Recorded ≠ Persist Forever: Recording is Resolved + Classified +
// Observable (RETENTION-DISPOSITION-01 §4); a recorded Observational
// outcome may be transient and still be fully recorded.
//
// Naming (AUTHORITY-ECOS-F-15-WS-E-ARCHITECTURE-ADOPTION-01 §9 — RETAIN AND
// DISAMBIGUATE): governance artefacts keep the RT-1..RT-4 identifiers; this
// package uses RET-1..RET-4 because RT-1..RT-9 denote Repository Truth in
// internal/platform. The mapping is one-to-one:
//
//	RET-1 ↔ RT-1 Transient      RET-3 ↔ RT-3 Historical
//	RET-2 ↔ RT-2 Aggregated     RET-4 ↔ RT-4 Authoritative
type RetentionClass string

const (
	// RetentionTransient (RT-1): may be emitted, observed and discarded; no
	// replay obligation. Traces, metrics, health signals.
	RetentionTransient RetentionClass = "RET-1"
	// RetentionAggregated (RT-2): may be compacted or summarised; replay by
	// aggregate only. Telemetry, usage summaries.
	RetentionAggregated RetentionClass = "RET-2"
	// RetentionHistorical (RT-3): persisted, replayable, auditable. Replay
	// outcomes, lifecycle failure records, ledgers.
	RetentionHistorical RetentionClass = "RET-3"
	// RetentionAuthoritative (RT-4): persisted, replayable, lineage-bearing
	// and audit-bearing. Candidates, governed outcomes, governance records.
	RetentionAuthoritative RetentionClass = "RET-4"
)

var retentionRank = map[RetentionClass]int{
	RetentionTransient:     1,
	RetentionAggregated:    2,
	RetentionHistorical:    3,
	RetentionAuthoritative: 4,
}

// ParseRetentionClass resolves a declared retention class. An unknown or
// empty class is a typed ET-1 refusal (AC-E1-2).
func ParseRetentionClass(s string) (RetentionClass, error) {
	if _, ok := retentionRank[RetentionClass(s)]; ok {
		return RetentionClass(s), nil
	}
	return "", store.ET1("family-retention", "AC-E1-2", "RetentionClass",
		fmt.Sprintf("unknown retention class %q — families must declare RET-1..RET-4 (ADOPTION-01 §9 naming)", s))
}

// AtLeast returns the stronger of two retention classes. RET-4 is a strict
// superset of RET-3 (RETENTION-DISPOSITION-01 §7): every RET-4 artefact
// satisfies all RT-3 guarantees, not vice versa.
func AtLeast(a, b RetentionClass) RetentionClass {
	if retentionRank[a] >= retentionRank[b] {
		return a
	}
	return b
}

// DurableFloor returns the minimum retention class an outcome of the given
// class may carry. Under the RT-4 ambiguity rule (ADOPTION-01 §5), Candidate
// and Governed outcomes are always RET-4; Observational and Operational
// outcomes carry no durable floor (they may be RET-1 transient and remain
// fully recorded).
func DurableFloor(outcome OutcomeClass) RetentionClass {
	switch outcome {
	case OutcomeCandidate, OutcomeGoverned:
		return RetentionAuthoritative
	default:
		return RetentionTransient
	}
}

// EffectiveRetention raises a declared retention class to the durable floor
// of the outcome class. Retention is never lowered by this package: a family
// or handler may declare more retention than the floor, never less. Raising
// is the only direction doctrine permits (RL-2 discipline applied to
// retention: deployment may exceed, never undershoot).
func EffectiveRetention(declared RetentionClass, outcome OutcomeClass) RetentionClass {
	return AtLeast(declared, DurableFloor(outcome))
}
