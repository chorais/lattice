package lifecycle

import (
	"github.com/chorais/lattice/internal/reeval"
	"github.com/chorais/lattice/internal/store"
)

// Governance routing generation for machinery records (REQ-9-04; REQ-9-05;
// NSR-4; INV-9-L4): the routing record is a data-only payload naming the
// certified governance path destination and the machinery act generated for
// governance consumption. The generator never executes governance, never
// mutates governance state and never enacts reconsideration — reconsideration
// remains exclusively a governance act (AUTHORITY-ECOS-F-9-2-REVIEW-01 AD-8).
// There is no grant path: the payload is descriptive data carried in the
// admitted record (SR-1; the lineage Assessment Never Grants → Re-Evaluation
// Never Grants → Governance Determines).

// Machinery routing kinds (data-only descriptors of what governance is asked
// to consume; the machinery never performs any of them).
const (
	machineryStimulusHandling   = "stimulus-handling"
	machineryScheduleHistory    = "schedule-history"
	machineryTriggerRegistered  = "trigger-registered"
	machineryReviewInstance     = "review-instance"
	machineryReviewTransition   = "review-transition"
	machineryRoutingResult      = "routing-result"
	machineryFailureReport      = "failure-report"
	machineryProjectionMaintain = "projection-maintenance"
)

// machineryRouting builds the data-only routing payload for a machinery
// record. The keys are deliberately clean of the trust/machinery marker
// vocabulary (the scans are key-based; the payload keys never collide).
// Every payload names the certified governance path destination (INV-9-L4)
// and carries the structural zero-grant posture: executed, grants and
// executes are false (REQ-9-05 zero grant paths).
func machineryRouting(kind, act string, detail map[string]any) map[string]any {
	payload := map[string]any{
		"destination": reeval.GovernanceDestination,
		"executed":    false,
		"grants":      false,
		"executes":    false,
		"kind":        kind,
		"act":         act,
	}
	for k, v := range detail {
		payload[k] = v
	}
	return payload
}

// routingDestination extracts the destination key from a routing record for
// evidence verification (EV-9-X-2). Absent or empty destination is an
// internal invariant violation and fails typed.
func routingDestination(routing map[string]any) (string, error) {
	v, ok := routing["destination"]
	if !ok {
		return "", store.ET1("evidence", ff9, "Governance Routing Record",
			"INV-9-L4 violated: routing record carries no destination")
	}
	s, ok := v.(string)
	if !ok || s == "" {
		return "", store.ET1("evidence", ff9, "Governance Routing Record",
			"INV-9-L4 violated: routing destination is empty or non-scalar")
	}
	return s, nil
}
