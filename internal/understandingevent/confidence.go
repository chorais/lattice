// Understanding Confidence carriage surface for the Understanding Event
// (ECOS-F:15 WS-B-4, milestone M-B4-3, deliverable WS-B-4-M3-D4;
// AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-ADDENDUM-03 §2).
//
// The Explicit Absence Model (ADDENDUM-02 §3, ACM-1..ACM-6; ratified by
// AUTHORITY-ECOS-F-15-WS-B-4-PREREQUISITE-DISPOSITION-01) is binding:
//
//	ACM-1  Understanding Confidence is Present or Absent.
//	ACM-2  Both states persist without coercion.
//	ACM-3  Prohibited: null replaced by 0.0, 1.0, defaults; silent
//	       confidence fabrication.
//	ACM-4  0.0 = confidence exists and is extremely low; Absent = no
//	       confidence judgement exists. Distinct states.
//	ACM-5  Replay preserves Present/Absent exactly; replay never infers
//	       confidence.
//	ACM-6  Provider Failure / Partial Understanding / Confidence Failure
//	       events may legitimately carry Absent with complete DG-10
//	       provenance.
//
// This surface is a read-only view: it never writes, coerces, defaults or
// infers a value. The Event copy is authoritative (DP-UE-D); the Candidate
// copy is consumptive and is produced by CandidateConfidenceCopy.
package understandingevent

import (
	gen "github.com/chorais/lattice/internal/contract/gen"

	"github.com/chorais/lattice/internal/store"
)

// ConfidenceCarriage is the ACM-1/ACM-2 read-only view of Understanding
// Confidence on an Understanding Event. Present reports whether a confidence
// judgement exists; Value returns the judgement itself. Absent and 0.0 remain
// distinct through this surface by construction (ACM-4).
type ConfidenceCarriage struct {
	value *string
}

// ConfidenceOf returns the authoritative Event-copy carriage view of the
// Understanding Event's Understanding Confidence (DP-UE-D). No coercion, no
// defaulting, no fabrication (ACM-3).
func ConfidenceOf(e gen.UnderstandingEvent) ConfidenceCarriage {
	return ConfidenceCarriage{value: e.UnderstandingConfidence}
}

// Present reports whether a confidence judgement exists (ACM-1). An event
// carrying "0.0" is Present; only an event with no judgement is Absent.
func (c ConfidenceCarriage) Present() bool { return c.value != nil }

// Value returns the confidence judgement and whether it exists. When absent,
// the zero string and false are returned — the caller can never mistake
// Absent for a real value (ACM-4).
func (c ConfidenceCarriage) Value() (string, bool) {
	if c.value == nil {
		return "", false
	}
	return *c.value, true
}

// RequireValue returns the confidence judgement or a typed ET-1 refusal.
// Consumers that cannot proceed without a judgement must refuse explicitly
// rather than default one into existence (ACM-3).
func (c ConfidenceCarriage) RequireValue() (string, error) {
	if c.value == nil {
		return "", store.ET1("confidence-carriage", "", "UnderstandingConfidence",
			"Understanding Confidence is Absent; no default may be fabricated (ACM-3/ACM-4)")
	}
	return *c.value, nil
}
