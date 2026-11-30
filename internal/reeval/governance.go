package reeval

import (
	"github.com/chorais/lattice/internal/store"
)

// Governance routing generation (REQ-9-04; REQ-9-05; NSR-4): the routing
// record is a data-only payload naming the certified governance path
// destination and the proposal/routing/review content generated for
// governance consumption. The generator never executes governance, never
// mutates governance state and never enacts reconsideration (INV-9-5,
// INV-9-6; reconsideration remains exclusively a governance act —
// AUTHORITY-ECOS-F-9-2-REVIEW-01 AD-8). There is no grant path: the payload
// is descriptive data carried in the record (SR-1).

// GovernanceDestination is the certified governance path destination named
// by every routing record (INV-9-5).
const GovernanceDestination = "certified-governance-path"

// Routing kinds (data-only descriptors of what governance is asked to
// consume; the engine never performs any of them).
const (
	routingProposal      = "proposal"
	routingReview        = "review"
	routingLifecycle     = "lifecycle-review"
	routingFailureReport = "failure-report"
	routingRecord        = "record"
)

// governanceRouting builds the data-only routing payload for an outcome.
// The keys are deliberately clean of the trust/machinery marker vocabulary
// (the scans are key-based; the payload keys never collide). Every payload
// names the certified governance path destination (INV-9-5).
func governanceRouting(class string, basis evaluationBasis) map[string]any {
	payload := map[string]any{
		"destination": GovernanceDestination,
		"executed":    false,
		"grants":      false,
		"executes":    false,
	}
	switch class {
	case RO1:
		payload["kind"] = routingProposal
		payload["proposal"] = map[string]any{
			"targeted":  basis.trigger,
			"successor": basis.successor,
			"rationale": basis.rationale,
		}
		payload["routing"] = map[string]any{
			"act":      "governance review of the detected successor",
			"grants":   false,
			"executes": false,
		}
	case RO4:
		payload["kind"] = routingLifecycle
		payload["proposal"] = map[string]any{
			"review":    basis.review,
			"rationale": basis.rationale,
		}
		payload["routing"] = map[string]any{
			"act":      "governance review of the review-due surface",
			"grants":   false,
			"executes": false,
		}
	case RO5:
		payload["kind"] = routingFailureReport
		payload["proposal"] = map[string]any{
			"condition": basis.rationale,
			"code":      basis.deficiency,
		}
		payload["routing"] = map[string]any{
			"act":      "governance review of the fail-closed condition",
			"grants":   false,
			"executes": false,
		}
	default:
		// RO-2 (the record outcome carriage) and RO-3 (no-reconsideration
		// finding) carry the record posture only.
		payload["kind"] = routingRecord
		payload["proposal"] = map[string]any{
			"outcome": class,
		}
		payload["routing"] = map[string]any{
			"act":      "governance consumption of the re-evaluation record",
			"grants":   false,
			"executes": false,
		}
	}
	return payload
}

// routingDestination extracts the destination key from a routing record for
// evidence verification (EV-9-X-4). Absent or empty destination is an
// internal invariant violation and fails typed.
func routingDestination(routing map[string]any) (string, error) {
	v, ok := routing["destination"]
	if !ok {
		return "", store.ET1("evidence", "FF-9", "Governance Routing Record",
			"INV-9-5 violated: routing record carries no destination")
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return "", store.ET1("evidence", "FF-9", "Governance Routing Record",
			"INV-9-5 violated: routing destination is empty or non-scalar")
	}
	return s, nil
}

// evaluationBasis is the deterministic derivation carriage assembled by the
// engine rules (E1/E2/E3) and rendered into the Evaluation Basis field.
type evaluationBasis struct {
	trigger    string
	inputs     []string
	scope      map[string]any
	rule       string
	successor  string
	review     any
	deficiency string
	rationale  string
}

// ruleKeySet is the governing evaluation-rule set carried in the Replay
// Context (REQ-9-08 full pinning; INV-9-16).
const ruleKeySet = "E1-successor,E2-review-due,E3-default@ECOS-F:9:4"
