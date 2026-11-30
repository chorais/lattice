package reeval

import (
	understanding "github.com/chorais/lattice/internal/understanding"
)

// Trust consumption posture (REQ-9-07; INV-9-8; ECOS-CON-TRUST-01 §5
// lineage): trust relevant to re-evaluation is evaluated only at use,
// through the certified understanding estate's Layer-B use-time evaluation
// (understanding.EvaluateAtUse). The engine consumes the certified
// evaluation as its single trust gate:
//
//   - trust is evaluated before any record exists and before anything
//     persists (a refusal persists nothing — the FF-10 posture);
//   - the verdict is a condition of the caller's use frame and is never
//     written onto any record, provenance block, cache or replay surface
//     (INV-9-13);
//   - no trust state exists anywhere in this package: there is no trust
//     field, no trust cache and no trust carrier (A-3; the marker scans
//     refuse trust vocabulary in carriage);
//   - replay re-evaluates trust at the replay use point and discards the
//     verdict (P-3 of the replay discipline).
//
// This file carries no trust logic of its own: it is the documented
// consumption posture. The evaluation itself lives exclusively in the
// certified understanding estate and is consumed unchanged.
var _ = understanding.FF10 // the FF-10 refusal class is consumed, never redefined
