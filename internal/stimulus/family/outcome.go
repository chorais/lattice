package family

import (
	"fmt"

	"github.com/chorais/lattice/internal/store"
)

// OutcomeClass is the closed behavioural classification of every handler
// output (AUTHORITY-ECOS-F-15-WS-E-RETENTION-DISPOSITION-01 §3, adopted as
// binding by AUTHORITY-ECOS-F-15-WS-E-ARCHITECTURE-ADOPTION-01 §3).
//
// The canonical behavioural law is Stimulus → Signal → Handler → Classified
// Outcome; the evolution chain Candidate → Governance → Evolution is a
// specialised branch of that model, never its universal form
// (WS-E-ASSUMPTION-CHALLENGE-01; RETENTION-DISPOSITION-01 §2).
//
// Every handler output belongs to exactly one class — never zero, never more.
// An unclassifiable output is a structural refusal, not an outcome (AC-E1-4,
// AC-E1-9; RAT-E1-F4).
type OutcomeClass string

const (
	// OutcomeObservational — the handler observed and carried; no estate
	// effect. Telemetry, evidence carriage, observation records.
	OutcomeObservational OutcomeClass = "Observational"
	// OutcomeOperational — the handler executed an explicit operational act
	// (routing, dispatch record, dead-letter disposition, typed failure
	// surfacing) with no candidacy and no knowledge-plane effect.
	OutcomeOperational OutcomeClass = "Operational"
	// OutcomeCandidate — the handler produced a proposal for governance.
	// Candidates only propose; they never decide (DP-DA-C).
	OutcomeCandidate OutcomeClass = "Candidate"
	// OutcomeGoverned — the handler recorded the outcome of a governance
	// decision. Runtime does not govern: a Governed output reflects a
	// decision taken by the governance plane, never one taken by the
	// handler itself (HR-3; ADDENDUM-05 §6).
	OutcomeGoverned OutcomeClass = "Governed"
)

// AllOutcomeClasses is the closed outcome classification in declaration
// order. The set is closed by doctrine; extension requires a reviewable act
// (RETENTION-DISPOSITION-01 §3).
var AllOutcomeClasses = []OutcomeClass{
	OutcomeObservational,
	OutcomeOperational,
	OutcomeCandidate,
	OutcomeGoverned,
}

// ParseOutcomeClass resolves a declared outcome class. Anything outside the
// four adopted classes is a typed ET-1 refusal: an unknown outcome class can
// never be recorded, replayed or audited (AC-E1-9; RAT-E1-F4).
func ParseOutcomeClass(s string) (OutcomeClass, error) {
	switch OutcomeClass(s) {
	case OutcomeObservational, OutcomeOperational, OutcomeCandidate, OutcomeGoverned:
		return OutcomeClass(s), nil
	}
	return "", store.ET1("family-outcome", "AC-E1-9", "OutcomeClass",
		fmt.Sprintf("unknown outcome class %q — handler outputs must belong to exactly one of the four adopted classes (RETENTION-DISPOSITION-01 §3)", s))
}

// IsValid reports whether the class is one of the four adopted classes.
func (c OutcomeClass) IsValid() bool {
	switch c {
	case OutcomeObservational, OutcomeOperational, OutcomeCandidate, OutcomeGoverned:
		return true
	}
	return false
}

// outcomeSet is a small deterministic set helper over outcome classes.
type outcomeSet map[OutcomeClass]struct{}

func newOutcomeSet(classes []OutcomeClass) (outcomeSet, OutcomeClass, error) {
	set := make(outcomeSet, len(classes))
	for _, c := range classes {
		if !c.IsValid() {
			return nil, c, store.ET1("family-outcome", "AC-E1-9", "OutcomeClass",
				fmt.Sprintf("family declares unknown outcome class %q", c))
		}
		if _, dup := set[c]; dup {
			return nil, c, store.ET1("family-outcome", "AC-E1-1", "OutcomeClass",
				fmt.Sprintf("duplicate outcome class declaration %q", c))
		}
		set[c] = struct{}{}
	}
	return set, "", nil
}

func (s outcomeSet) contains(c OutcomeClass) bool {
	_, ok := s[c]
	return ok
}
