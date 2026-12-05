// Flow-type execution planning — the declared flow surface of the WS-C-2
// lens runtime (AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 Addendum-09; DG-07
// lens semantics; the closed six-type flow-type set of the Understanding
// Event estate, consumed exactly as produced).
//
// The flow type is declared, never inferred: an absent or non-member flow
// designation is a typed ET-1 refusal. The Rehydration binding of the
// Engram Rehydration flow type is SILENT in DG-07 — the required-substrate
// posture realised here is a disclosed interpretation, carried in the WS-C-2
// deliverables and routed to WS-D.
package lens

import (
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// ChainSegment is one declared segment of a Hybrid flow: a contiguous run of
// chain positions (0-based) executed under one segment flow type.
type ChainSegment struct {
	Positions []int
	FlowType  string
}

// segmentFlows is the closed set of flow types a Hybrid segment may declare:
// the partitioned, serial, parallel and direct execution postures. Hybrid
// segments do not nest (Hybrid refused) and do not rehydrate (the substrate
// is consumed before the chain executes).
func segmentFlow(flow string) bool {
	switch flow {
	case "Direct", "Serial", "Parallel", "Federated":
		return true
	}
	return false
}

// flowPlan is the validated execution plan of a declared flow: the declared
// flow type and, for Hybrid execution, the validated segment sequence.
type flowPlan struct {
	flow     string
	segments []ChainSegment // Hybrid only; empty otherwise
}

// validateFlow validates the declared flow of a lens chain execution and
// derives its execution plan. Failures are typed ET-1 and fail closed.
//
//	Declared never inferred: the flow type must be a member of the closed
//	six-type set (understandingevent.FlowTypes).
//	Substrate binding: the Engram Rehydration flow requires a rehydrated
//	substrate eligibility set; a substrate is refused under every other
//	flow.
//	Direct requires exactly one lens.
//	Hybrid segments must cover the chain contiguously in ascending order;
//	each segment flow must be a segment-executable type; a Direct segment
//	carries exactly one position; Hybrid and Rehydration are refused as
//	segment flows.
//	An empty chain is a legitimate disclosed posture under every flow except
//	Direct (which requires exactly one lens); a Hybrid execution over an
//	empty chain declares no segments.
func validateFlow(flow string, segments []ChainSegment, chainLen int, hasSubstrate bool) (*flowPlan, error) {
	const op = "execute"
	if !trimNonEmpty(flow) {
		return nil, store.ET1(op, "", "FlowType",
			"the lens chain flow type is mandatory declared carriage — the runtime reads, never invents (DG-07)")
	}
	if !understandingevent.IsFlowType(flow) {
		return nil, store.ET1(op, "E-ENUM-MEMBERSHIP", "FlowType",
			"the lens chain flow type must be a member of the closed six-type flow set {Direct, Serial, Parallel, Federated, Engram Rehydration, Hybrid}: "+flow)
	}
	if flow == "Engram Rehydration" && !hasSubstrate {
		return nil, store.ET1(op, "", "Rehydrated",
			"the Engram Rehydration flow requires a rehydrated substrate eligibility set — the rehydration binding is realised as a required-substrate posture (disclosed interpretation of DG-07)")
	}
	if flow != "Engram Rehydration" && hasSubstrate {
		return nil, store.ET1(op, "", "Rehydrated",
			"a rehydrated substrate is declared under the "+flow+" flow: the substrate is consumed only by the Engram Rehydration flow and is refused under every other flow")
	}
	if flow != "Hybrid" && len(segments) > 0 {
		return nil, store.ET1(op, "", "Segments",
			"chain segments are declared only under the Hybrid flow: declared segments under the "+flow+" flow are refused")
	}
	if flow == "Direct" && chainLen != 1 {
		return nil, store.ET1(op, "", "FlowType",
			"the Direct flow requires exactly one declared lens; the chain declares "+itoa(chainLen))
	}
	if flow == "Hybrid" {
		if chainLen == 0 {
			if len(segments) > 0 {
				return nil, store.ET1(op, "", "Segments",
					"a Hybrid execution over an empty lens chain declares no segments: the declared segments reference positions outside the chain")
			}
			return &flowPlan{flow: flow, segments: []ChainSegment{}}, nil
		}
		if len(segments) == 0 {
			return nil, store.ET1(op, "", "Segments",
				"a Hybrid execution over a non-empty lens chain requires declared segments — the runtime reads, never invents")
		}
		expect := 0
		for i, seg := range segments {
			if !segmentFlow(seg.FlowType) {
				return nil, store.ET1(op, "E-ENUM-MEMBERSHIP", "Segments",
					"Hybrid segment "+itoa(i+1)+" flow type must be a segment-executable member of the flow set {Direct, Serial, Parallel, Federated}: "+seg.FlowType)
			}
			if len(seg.Positions) == 0 {
				return nil, store.ET1(op, "", "Segments",
					"Hybrid segment "+itoa(i+1)+" declares no positions: every segment covers a contiguous run of chain positions")
			}
			if seg.FlowType == "Direct" && len(seg.Positions) != 1 {
				return nil, store.ET1(op, "", "Segments",
					"a Direct Hybrid segment carries exactly one position; segment "+itoa(i+1)+" declares "+itoa(len(seg.Positions)))
			}
			for j, pos := range seg.Positions {
				if pos != expect {
					return nil, store.ET1(op, "", "Segments",
						"Hybrid segment "+itoa(i+1)+" position "+itoa(j)+" is "+itoa(pos)+
							"; segments must cover the chain contiguously in ascending order from position 0 (expected "+itoa(expect)+")")
				}
				expect++
			}
		}
		if expect != chainLen {
			return nil, store.ET1(op, "", "Segments",
				"the declared Hybrid segments cover "+itoa(expect)+" of "+itoa(chainLen)+" chain positions: segments must cover the chain exactly")
		}
	}
	return &flowPlan{flow: flow, segments: segments}, nil
}
