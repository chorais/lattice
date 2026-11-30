package reeval

// The closed outcome space (ECOS-F:9:2 D-3 §1, adopted by
// AUTHORITY-ECOS-F-9-2-REVIEW-01 AD-4; INV-9-12): Outcome Class carries
// exactly one value from this set; any other value is inadmissible
// (NSR-7). Silence is never an outcome; uncovered conditions resolve
// through typed failure (RO-5), never implicit grant behaviour (RF-5 of the
// :9:2 review).
const (
	// RO1 is the re-evaluation proposal outcome: a governance-routed
	// proposal that changes nothing by itself (REQ-9-04/REQ-9-05).
	RO1 = "RO-1"
	// RO2 is the re-evaluation record outcome: every evaluated request
	// produces exactly one durable ECOS-REEVAL record regardless of the
	// outcome classification (INV-9-12). At ECOS-F:9:4 the record itself is
	// the RO-2 realisation; the RO-2 token remains a member of the closed
	// outcome space and is demonstrated at admission grade.
	RO2 = "RO-2"
	// RO3 is the no-reconsideration finding: the deterministic estate-grounded
	// rules found nothing requiring reconsideration (REQ-9-10).
	RO3 = "RO-3"
	// RO4 is the lifecycle routing recommendation: a data-only routing
	// payload naming the lifecycle review surface (REQ-9-04; LC-1..LC-6).
	RO4 = "RO-4"
	// RO5 is the typed evaluation failure: fail-closed resolution of an
	// inadmissible or uncovered condition (REQ-9-10; A-1, A-7 grade-1).
	RO5 = "RO-5"
)

// outcomeClasses is the closed outcome space in canonical order.
var outcomeClasses = []string{RO1, RO2, RO3, RO4, RO5}

// isOutcomeClass reports whether the token is a member of the closed outcome
// space (INV-9-12).
func isOutcomeClass(token string) bool {
	for _, c := range outcomeClasses {
		if token == c {
			return true
		}
	}
	return false
}

// The prohibited outcome posture (ECOS-F:9:2 D-3 §2, PO-1..PO-10): what a
// re-evaluation outcome may never do. The posture is enforced structurally
// (REQ-9-05 zero grant paths; INV-9-6): the engine emits routing data only
// and holds no grant, execution or mutation path of any kind.
//
//	PO-1  no elevation/status/determination is effectuated
//	PO-2  no Understanding/Engram artefact is constructed
//	PO-3  no trust verdict is persisted, cached or propagated
//	PO-4  no provenance is rewritten
//	PO-5  no outcome is executed autonomously
//	PO-6  no distributed output is produced
//	PO-7  no doctrine is modified
//	PO-8  no pause state is changed
//	PO-9  no provider act is performed
//	PO-10 no platform/repository side effect occurs
const (
	PO1  = "PO-1 no elevation, status or determination is effectuated by any outcome"
	PO2  = "PO-2 no Understanding or Engram artefact is constructed by any outcome"
	PO3  = "PO-3 no trust verdict is persisted, cached or propagated by any outcome"
	PO4  = "PO-4 no provenance is rewritten by any outcome"
	PO5  = "PO-5 no outcome is executed autonomously by the engine"
	PO6  = "PO-6 no distributed output is produced by the engine"
	PO7  = "PO-7 no doctrine is modified by the engine"
	PO8  = "PO-8 no pause state is changed by the engine"
	PO9  = "PO-9 no provider act is performed by the engine"
	PO10 = "PO-10 no platform or repository side effect occurs by the engine"
)

// prohibitedOutcomePosture is the normative posture carried in the evidence
// surface (EV-9-X-4): the full PO-1..PO-10 list, data-only.
func prohibitedOutcomePosture() []string {
	return []string{PO1, PO2, PO3, PO4, PO5, PO6, PO7, PO8, PO9, PO10}
}
