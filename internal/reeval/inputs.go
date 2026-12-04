package reeval

import (
	"strings"

	"github.com/chorais/lattice/internal/store"
)

// The certified input-class surfaces (ECOS-F:9:2 D-2 §2, RI-1..RI-6): the
// classes registered in the Canonical Contract Register at Revision 17 that
// a re-evaluation may reference as Trigger Origin or Pinned Inputs. RI-4
// (lifecycle events) is carried by ECOS-LIFECYCLE (registered at ECOS-F:9:5,
// additive in-Revision-14; CR-9 delta register, ECOS-F:9:5 — specification
// completion of the :9:2 input model, never a widening). RI-5 (stimulus
// events) still possesses no register class and remains unrepresentable:
// the closed reference typing refuses it, and any attempt resolves through
// typed failure (the documented honest fail-closed realisation; stimuli
// materialise as ECOS-LIFECYCLE records per SCR-9-2).
const (
	// RI1 — Understanding Artefacts (ECOS-UNDERSTANDING).
	RI1 = "RI-1"
	// RI2 — Execution outcomes (FA-ASSERTION per family surface).
	RI2 = "RI-2"
	// RI3 — Determinations and status records (FB-GOVERNANCE-RECORDS).
	RI3 = "RI-3"
	// RI4 — Lifecycle events (ECOS-LIFECYCLE; registered at ECOS-F:9:5).
	RI4 = "RI-4"
	// RI6 — Evolution candidates and linkage (FF-EVOLUTION-CANDIDATE).
	RI6 = "RI-6"
)

// ClassUnderstandingRef is the register class carrying RI-1 inputs.
const ClassUnderstandingRef = "ECOS-UNDERSTANDING"

// ClassAssertionRef is the register class carrying RI-2 inputs.
const ClassAssertionRef = "FA-ASSERTION"

// ClassGovernanceRecordsRef is the register class carrying RI-3 inputs.
const ClassGovernanceRecordsRef = "FB-GOVERNANCE-RECORDS"

// ClassEvolutionCandidateRef is the register class carrying RI-6 inputs.
const ClassEvolutionCandidateRef = "FF-EVOLUTION-CANDIDATE"

// ClassLifecycleRef is the register class carrying RI-4 inputs (ECOS-F:9:5).
const ClassLifecycleRef = "ECOS-LIFECYCLE"

// inputClasses is the closed typed target set (the family contract
// typed_targets for Trigger Origin and Pinned Inputs; INV-9-2).
var inputClasses = []string{
	ClassUnderstandingRef,
	ClassAssertionRef,
	ClassGovernanceRecordsRef,
	ClassEvolutionCandidateRef,
	ClassLifecycleRef,
}

// isInputClass reports whether the class is a member of the closed typed
// target set (INV-9-2).
func isInputClass(class string) bool {
	for _, c := range inputClasses {
		if class == c {
			return true
		}
	}
	return false
}

// classifyInput maps a registered input class to its RI class (ECOS-F:9:2
// D-2 §2). RI-5 is unrepresentable and never returned: the closed typed
// target set already refuses it.
func classifyInput(class string) string {
	switch class {
	case ClassUnderstandingRef:
		return RI1
	case ClassAssertionRef:
		return RI2
	case ClassGovernanceRecordsRef:
		return RI3
	case ClassEvolutionCandidateRef:
		return RI6
	case ClassLifecycleRef:
		return RI4
	default:
		return ""
	}
}

// Reference is the engine-level input reference (the request frame): a typed
// reference over an L1 identity (REQ-9-02; A-2). The engine frame carries
// the deterministic {class, identifier} pair only — no locator layer, no
// embedded copy (INV-9-15).
type Reference struct {
	Class      string
	Identifier string
}

// Admissibility (ECOS-F:9:2 D-2 §1, A-1..A-7): the rules binding every
// input class to the certified, provenance-monotonic, use-time-trust,
// single-node, pause-respecting posture.
//
//	A-1  certified existence — referenced records must exist
//	A-2  typed reference — Registry Seam typing, never inline, never a locator
//	A-3  no trust carriage — inputs carry no trust verdict
//	A-4  read-only consumption — evaluation never writes the input estate
//	A-5  provenance binding — the record identifies exactly which inputs
//	     were consumed
//	A-6  distribution-origin permitted — governed consumption, never
//	     distributed execution
//	A-7  pause respect — paused-capability content is inadmissible while
//	     the thirteen standing pauses remain UNLIFTED
const (
	A1 = "A-1"
	A2 = "A-2"
	A3 = "A-3"
	A4 = "A-4"
	A5 = "A-5"
	A6 = "A-6"
	A7 = "A-7"
)

// Admissibility failure codes classify deficiency reports (grade-1
// conditions; see engine.go for the two-grade classification).
const (
	// DefA1Existence: a referenced trigger or pinned input does not exist
	// in the certified estate (A-1).
	DefA1Existence = "DEF-A-1-EXISTENCE"
	// DefA7Pause: the requested scope carries pause-gated capability
	// vocabulary (A-7).
	DefA7Pause = "DEF-A-7-PAUSE"
)

// pauseMarkers is the realised A-7 scan vocabulary (documented adaptation,
// CR-9 delta register): keys that would exercise a capability standing under
// a recorded pause. The vocabulary is derived from the recorded paused
// capabilities carried unlifted into ECOS (programme-inputs.md §3 P1/P2; the
// certified-surface authority requirement C7; the HITL-4 multi-node posture):
//
//	P1  ADR-RX-01 implementation (standing pause in force)
//	P2  cluster execution/activation + unfencing authority (expired grant;
//	    post-closure exercise requires separate recorded authority)
//	C7  provider-path / transport / CLI-Mode-B surface authority
//	HITL-4 multi-node networked distributed execution validation
//
// The authoritative thirteen-pause enumeration remains a programme-record
// concern; the scan is a deterministic fail-closed vocabulary check on
// request-scope keys (values are never scanned), never a pause-state
// evaluation and never a pause lift (PO-8).
var pauseMarkers = []string{
	"adr-rx-01", "adrrx01",
	"cluster execution", "cluster activation", "unfencing", "unfence",
	"provider-path transport", "provider path transport", "cli mode b",
	"multi-node networked", "multi node networked",
}

// parseTriggerOrigin parses the Trigger Origin string carriage into its
// {class, identifier} reference (INV-9-15 typed-reference linkage). The
// string form is `<class>:<identifier>` — exactly one colon separating a
// legal input class from a non-empty identifier that itself carries no
// colon. Malformed forms fail closed typed (FF-8).
func parseTriggerOrigin(s string) (Reference, error) {
	idx := strings.Index(s, ":")
	if idx <= 0 || idx == len(s)-1 {
		return Reference{}, store.ET1("admit", "FF-8", "Trigger Origin",
			"trigger origin is not the <class>:<identifier> typed-reference form (INV-9-15): "+s)
	}
	rest := s[idx+1:]
	if strings.Contains(rest, ":") {
		return Reference{}, store.ET1("admit", "FF-8", "Trigger Origin",
			"trigger origin identifier carries a colon; the typed-reference form admits exactly one (INV-9-15): "+s)
	}
	return Reference{Class: s[:idx], Identifier: rest}, nil
}

// renderTriggerOrigin renders a reference into the Trigger Origin string
// carriage.
func renderTriggerOrigin(r Reference) string {
	return r.Class + ":" + r.Identifier
}

// checkReferenceFrame validates an engine-level reference against A-2
// (typed reference) and the closed typed target set (INV-9-2, INV-9-15).
// This is the grade-2 admissibility surface: a reference that fails here
// could never be carried by an admissible ECOS-REEVAL record, so the engine
// refuses before any record exists.
func checkReferenceFrame(r Reference) error {
	if strings.TrimSpace(r.Class) == "" || strings.TrimSpace(r.Identifier) == "" {
		return store.ET1("evaluate", "FF-8", "Reference",
			"request reference is untyped — target class and identifier must both be present (A-2; INV-9-15)")
	}
	if !isInputClass(r.Class) {
		return store.ET1("evaluate", "FF-8", "Reference",
			"request reference target class "+r.Class+" is outside the closed typed target set (INV-9-2; INV-9-15)")
	}
	if isDiscoveryExpression(r.Identifier) {
		return store.ET1("evaluate", "FF-8", "Reference",
			"request reference identifier is a discovery expression form, not an L1 identity (A-2; INV-9-15): "+r.Identifier)
	}
	return nil
}

// isDiscoveryExpression reports whether an identifier is a discovery
// expression form (wildcard, filter or expansion) rather than a determinate
// L1 identity (INV-9-15).
func isDiscoveryExpression(id string) bool {
	for _, r := range id {
		switch r {
		case '*', '?', '[', '{':
			return true
		}
	}
	return false
}
