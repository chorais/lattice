package lifecycle

import (
	"github.com/chorais/lattice/internal/store"
)

// The closed machinery-kind space (ECOS-F:9:3 D-1..D-3; INV-9-L2): Record
// Kind carries exactly one value from this vocabulary; any other value is
// inadmissible (NSR-7 posture).
const (
	// KindStimulusRecord — a consumed stimulus handling outcome (SCR-9-2).
	KindStimulusRecord = "STIMULUS-RECORD"
	// KindReviewInstance — a governed examination instance record (RVW-9-1).
	KindReviewInstance = "REVIEW-INSTANCE"
	// KindReviewTransition — an appended lifecycle state transition record
	// (RST-9-A: the transition itself is a record, never an authority effect).
	KindReviewTransition = "REVIEW-TRANSITION"
	// KindRoutingResult — the governance routing result record of a review
	// evaluation (RST-9-C; REQ-9-04).
	KindRoutingResult = "ROUTING-RESULT"
	// KindScheduleHistory — a schedule/trigger evaluation history record
	// (SCH-9-3/SCH-9-5; TRG-9-1).
	KindScheduleHistory = "SCHEDULE-HISTORY-RECORD"
	// KindProjectionMaintenance — a projection construction/refresh/expiry
	// maintenance record (PRJ-9-4).
	KindProjectionMaintenance = "PROJECTION-MAINTENANCE-RECORD"
)

// recordKinds is the closed machinery-kind space in canonical order.
var recordKinds = []string{
	KindStimulusRecord,
	KindReviewInstance,
	KindReviewTransition,
	KindRoutingResult,
	KindScheduleHistory,
	KindProjectionMaintenance,
}

// isRecordKind reports whether the token is a member of the closed machinery
// kind space (INV-9-L2).
func isRecordKind(token string) bool {
	for _, k := range recordKinds {
		if token == k {
			return true
		}
	}
	return false
}

// The closed lifecycle-state space (ECOS-F:9:3 D-3 §RST; INV-9-L3): the
// review-instance record state progression RST-9-1..RST-9-5 plus
// NOT-APPLICABLE for the machinery kinds that carry no review state.
const (
	// StateOpened — RST-9-1: instance record appended; input assembly pending.
	StateOpened = "RST-9-1-OPENED"
	// StateInputsAssembled — RST-9-2: pinned input set recorded.
	StateInputsAssembled = "RST-9-2-INPUTS-ASSEMBLED"
	// StateEvaluated — RST-9-3: REVAL outcome recorded (RO-1..RO-5).
	StateEvaluated = "RST-9-3-EVALUATED"
	// StateRouted — RST-9-4: governance routing record appended (REQ-9-04).
	StateRouted = "RST-9-4-ROUTED"
	// StateClosed — RST-9-5: terminal state.
	StateClosed = "RST-9-5-CLOSED"
	// StateNotApplicable — the record kind carries no review state.
	StateNotApplicable = "NOT-APPLICABLE"
)

// lifecycleStates is the closed lifecycle-state space in progression order
// (NOT-APPLICABLE is order-less and sorts last by convention).
var lifecycleStates = []string{
	StateOpened,
	StateInputsAssembled,
	StateEvaluated,
	StateRouted,
	StateClosed,
	StateNotApplicable,
}

// isLifecycleState reports whether the token is a member of the closed
// lifecycle-state space (INV-9-L3).
func isLifecycleState(token string) bool {
	for _, s := range lifecycleStates {
		if token == s {
			return true
		}
	}
	return false
}

// stateOrder returns the progression rank of a review state (0 for OPENED
// through 4 for CLOSED). NOT-APPLICABLE carries rank -1: it participates in
// no progression ordering (SPR-9-4 concerns review chains only).
func stateOrder(s string) int {
	switch s {
	case StateOpened:
		return 0
	case StateInputsAssembled:
		return 1
	case StateEvaluated:
		return 2
	case StateRouted:
		return 3
	case StateClosed:
		return 4
	default:
		return -1
	}
}

// checkKindConsistency realises the INV-9-L3 kind-consistency mapping: the
// closed pairing of Record Kind and Lifecycle State. REVIEW-INSTANCE opens
// at RST-9-1; REVIEW-TRANSITION carries the post-transition state
// (RST-9-2..RST-9-5); ROUTING-RESULT carries RST-9-4; the remaining kinds
// carry NOT-APPLICABLE.
func checkKindConsistency(kind, state string) bool {
	switch kind {
	case KindReviewInstance:
		return state == StateOpened
	case KindReviewTransition:
		return state == StateInputsAssembled ||
			state == StateEvaluated ||
			state == StateRouted ||
			state == StateClosed
	case KindRoutingResult:
		return state == StateRouted
	default:
		return state == StateNotApplicable
	}
}

// The closed stimulus-class space (ECOS-F:9:3 D-1 §1, ST-9-1..ST-9-7): the
// stimulus space is closed; any signal not of a class below is inadmissible
// and resolves through typed refusal, never silent consumption (SCR-9-3).
const (
	// ST1 — Schedule-Due Stimulus (emitted by LC-4 scheduling; SCH-9-3).
	ST1 = "ST-9-1"
	// ST2 — Projection-Observation Stimulus (emitted by LC-5 projections;
	// PRJ-9-5).
	ST2 = "ST-9-2"
	// ST3 — Review-Instance Stimulus (emitted by LC-2 reviews; RVW-9-5).
	ST3 = "ST-9-3"
	// ST4 — Lifecycle-Event Stimulus (certified lifecycle records; RI-4).
	ST4 = "ST-9-4"
	// ST5 — Upstream-Process Stimulus (certified :7:3 foundations).
	ST5 = "ST-9-5"
	// ST6 — External-Origin Stimulus (admissible only after origin
	// attestation; SA-9-1).
	ST6 = "ST-9-6"
	// ST7 — Replay-Triggered Stimulus (authorised replay operations).
	ST7 = "ST-9-7"
)

// stimulusClasses is the closed stimulus-class space in canonical order.
var stimulusClasses = []string{ST1, ST2, ST3, ST4, ST5, ST6, ST7}

// isStimulusClass reports whether the token is a member of the closed
// stimulus-class space (SIF-9-1).
func isStimulusClass(token string) bool {
	for _, c := range stimulusClasses {
		if token == c {
			return true
		}
	}
	return false
}

// seqNext renders the monotonic successor of a zero-padded issuance sequence
// (SIF-9-4; SCR-9-5: sequences are consumed in strict order, never reused or
// reordered). Malformed sequences fail closed typed.
func seqNext(s string) (string, error) {
	if len(s) == 0 {
		return "", store.ET1("progress", ff8, "Issuance Sequence",
			"issuance sequence is empty (SIF-9-4)")
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return "", store.ET1("progress", ff8, "Issuance Sequence",
				"issuance sequence is not a numeric ordinal (SIF-9-4): "+s)
		}
		n = n*10 + int(r-'0')
	}
	if n >= 10000 {
		return "", store.ET1("progress", ff8, "Issuance Sequence",
			"issuance sequence exhausted the fixed four-digit ordinal space (SIF-9-4): "+s)
	}
	n++
	digits := []byte{'0', '0', '0', '0'}
	for i := 3; i >= 0 && n > 0; i-- {
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits), nil
}
