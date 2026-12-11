package pathfinder

import "fmt"

// The Pathfinder error contract of record (PF-E100..PF-E109,
// AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-02 ADDENDUM-03 §7): silent
// failure is prohibited; every failure classifies. The codes are a naming
// layer over the certified store error discipline (store.ET-1/ET-2): a
// Pathfinder Error wraps the operational cause and renders as a typed
// banner. No error is ever swallowed, reclassified as success, or reported
// without its code.
const (
	// PF-E100 — the declared collection identity does not resolve in the
	// estate.
	CodeUnknownCollection = "PF-E100"
	// PF-E101 — a declared relationship-type filter value is outside the
	// participation vocabulary of record (PF-RIV-1).
	CodeUnknownRelationship = "PF-E101"
	// PF-E102 — a declared record identity (assertion, engram, session
	// record or collection member) does not resolve in the estate.
	CodeUnknownRecord = "PF-E102"
	// PF-E103 — a traversal could not be executed (estate inconsistency,
	// retrieval refusal, evaluation refusal).
	CodeTraversalFailure = "PF-E103"
	// PF-E104 — a declared filter (including a collection membership
	// entry) is malformed or outside its closed set.
	CodeInvalidFilter = "PF-E104"
	// PF-E105 — a declared query is invalid (missing required input,
	// out-of-bound parameter, malformed combination).
	CodeInvalidQuery = "PF-E105"
	// PF-E106 — a declared query combination is unsupported by the
	// interpretation of record.
	CodeUnsupportedCombination = "PF-E106"
	// PF-E107 — a declared scope violates the interpretation of record
	// (e.g. a scope class outside the realised discovery scope).
	CodeScopeViolation = "PF-E107"
	// PF-E108 — governance refused the operation: a record consulted by
	// the operation is not visible at access (B-7 fail closed).
	CodeGovernanceRefusal = "PF-E108"
	// PF-E109 — the replay posture of the operation is broken: a record
	// failed revalidation, or a governed write identity already exists so
	// deterministic re-execution cannot proceed.
	CodeReplayFailure = "PF-E109"
)

// Error is the typed Pathfinder error: a code from the error contract of
// record, the operation that refused, and the human-readable detail. It
// renders deterministically as
// "PATHFINDER: FAIL (<op>): <code> <detail>".
type Error struct {
	Code   string
	Op     string
	Detail string
}

func (e *Error) Error() string {
	return fmt.Sprintf("PATHFINDER: FAIL (%s): %s %s", e.Op, e.Code, e.Detail)
}

// newError constructs a typed Pathfinder error.
func newError(op, code, detail string) *Error {
	return &Error{Code: code, Op: op, Detail: detail}
}
