package family

import (
	"fmt"

	"github.com/chorais/lattice/internal/store"
)

// ReplayGuarantee is the replay dimension of the adopted behavioural
// architecture — independent of Outcome Class and Retention Class
// (RETENTION-DISPOSITION-01 §7). Guarantees are owned by doctrine (the
// family declarations in this package), never by deployment: deployment
// policy may exceed a guarantee and may never undershoot it (RL-2,
// RETENTION-DISPOSITION-01 §6).
type ReplayGuarantee string

const (
	// GuaranteeNone (NONE): no replay obligation.
	GuaranteeNone ReplayGuarantee = "NONE"
	// GuaranteeSummary (SUMMARY): aggregated replay only — by compaction or
	// summary.
	GuaranteeSummary ReplayGuarantee = "SUMMARY"
	// GuaranteeHistorical (HISTORICAL): full historical replay.
	GuaranteeHistorical ReplayGuarantee = "HISTORICAL"
	// GuaranteeAuthoritative (AUTHORITATIVE): replay required for audit and
	// lineage. The strongest guarantee.
	GuaranteeAuthoritative ReplayGuarantee = "AUTHORITATIVE"
)

var guaranteeRank = map[ReplayGuarantee]int{
	GuaranteeNone:          0,
	GuaranteeSummary:       1,
	GuaranteeHistorical:    2,
	GuaranteeAuthoritative: 3,
}

// SatisfactionMechanism declares how a family's replay guarantee is
// satisfied. WS-E-RT-D5's provider split (RETENTION-DISPOSITION-01 §8):
// doctrine owns the guarantee, deployment owns retention behaviour,
// providers own storage mechanisms — the mechanism is the family's declared
// route from guarantee to storage reality.
type SatisfactionMechanism string

const (
	// MechanismPersisted — the replay-bearing artefacts are persisted
	// directly at the guarantee's retention class.
	MechanismPersisted SatisfactionMechanism = "Persisted"
	// MechanismAggregate — replay is satisfied by compaction/summary of the
	// retained material (SUMMARY families).
	MechanismAggregate SatisfactionMechanism = "Aggregate"
	// MechanismDerivation — history is replayed losslessly by projection
	// from a durable carrier elsewhere in the estate, even though the
	// signal instances themselves are transient. Standing case: F-2
	// Interpretation carries RT-2 transient envelopes and replays
	// HISTORICAL from the FA-UNDERSTANDING-EVENT carriage projection
	// (WS-E-RT-D2 §2).
	MechanismDerivation SatisfactionMechanism = "Derivation"
)

// ParseReplayGuarantee resolves a declared guarantee. Unknown or empty is a
// typed ET-1 refusal (AC-E1-3).
func ParseReplayGuarantee(s string) (ReplayGuarantee, error) {
	if _, ok := guaranteeRank[ReplayGuarantee(s)]; ok {
		return ReplayGuarantee(s), nil
	}
	return "", store.ET1("family-replay", "AC-E1-3", "ReplayGuarantee",
		fmt.Sprintf("unknown replay guarantee %q — families must declare NONE, SUMMARY, HISTORICAL or AUTHORITATIVE", s))
}

// ParseSatisfactionMechanism resolves a declared satisfaction mechanism.
func ParseSatisfactionMechanism(s string) (SatisfactionMechanism, error) {
	switch SatisfactionMechanism(s) {
	case MechanismPersisted, MechanismAggregate, MechanismDerivation:
		return SatisfactionMechanism(s), nil
	}
	return "", store.ET1("family-replay", "AC-E1-3", "SatisfactionMechanism",
		fmt.Sprintf("unknown replay satisfaction mechanism %q", s))
}

// GuaranteeCapable reports whether a retention class and satisfaction
// mechanism can honour a replay guarantee:
//
//	NONE           — always capable.
//	SUMMARY        — RET-2 or stronger retention, or an Aggregate/Derivation
//	                 mechanism.
//	HISTORICAL     — RET-3 or stronger retention, or a Derivation mechanism.
//	AUTHORITATIVE  — RET-4 retention with direct persistence alone:
//	                 authoritative replay is lineage- and audit-bearing, so
//	                 neither aggregation nor derivation may stand in for it
//	                 (RT-4 strict-superset clarification, ADOPTION-01 §5).
func GuaranteeCapable(g ReplayGuarantee, retention RetentionClass, mech SatisfactionMechanism) bool {
	rank, ok := guaranteeRank[g]
	if !ok {
		return false
	}
	rret := retentionRank[retention]
	switch g {
	case GuaranteeNone:
		return true
	case GuaranteeSummary:
		return rret >= retentionRank[RetentionAggregated] ||
			mech == MechanismAggregate || mech == MechanismDerivation
	case GuaranteeHistorical:
		return rret >= retentionRank[RetentionHistorical] || mech == MechanismDerivation
	case GuaranteeAuthoritative:
		return rret >= retentionRank[RetentionAuthoritative] && mech == MechanismPersisted
	default:
		_ = rank
		return false
	}
}

// CheckFloor enforces the RL-2 Replay Guarantee Floor Constraint
// (RETENTION-DISPOSITION-01 §6, adopted ADOPTION-01 §7): a declared
// retention/mechanism pair must be capable of the declared guarantee. An
// undershoot is a Conformance Failure — never a deployment choice.
func CheckFloor(g ReplayGuarantee, retention RetentionClass, mech SatisfactionMechanism) error {
	if _, err := ParseReplayGuarantee(string(g)); err != nil {
		return err
	}
	if _, err := ParseSatisfactionMechanism(string(mech)); err != nil {
		return err
	}
	if GuaranteeCapable(g, retention, mech) {
		return nil
	}
	return store.ET1("family-replay", "RL-2", "ReplayGuarantee",
		fmt.Sprintf("replay floor undershoot: guarantee %s cannot be honoured by retention %s via mechanism %s (RL-2: deployment may exceed, never undershoot)", g, retention, mech))
}
