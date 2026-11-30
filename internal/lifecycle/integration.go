package lifecycle

import (
	"github.com/chorais/lattice/internal/reeval"
	"github.com/chorais/lattice/internal/store"
)

// Understanding Lifecycle Integration (S-3; ECOS-F:9:3 D-4; AUTHORITY-ECOS-F:9:5
// D-5): the S-3 specification estate is realised as the request-construction
// and scope-conformance surfaces consumed by the review machinery. The
// Understanding artefacts themselves are consumed read-only — this package
// constructs no gen.Understanding and never modifies the accepted ECOS-F:8
// estate (LIC-9-6; BX-9-8); Understanding enters the machinery exclusively
// through pinned typed references (RI-1; UCC-9-1) and through the engine's
// certified trust gate at use time (FF-10; REQ-9-07).

// Typed boundary-preservation failure codes (BPC-9-1..BPC-9-6 realisation).
const (
	// DefBPC93Trust: a scope key carries trust vocabulary into a machinery
	// surface (BPC-9-3; NSR-3 — trust never travels through machinery).
	DefBPC93Trust = "DEF-BPC-9-3-TRUST"
	// DefBPC93Machinery: a scope key carries prohibited machinery vocabulary
	// (BPC-9-3; the INV-9-L9 absence guarantees apply to every machinery
	// carriage surface, including requested scopes).
	DefBPC93Machinery = "DEF-BPC-9-3-MACHINERY"
	// DefBPC93Pause: a scope key carries pause-gated capability vocabulary
	// (BPC-9-3; the thirteen standing pauses are never lifted by machinery).
	DefBPC93Pause = "DEF-BPC-9-3-PAUSE"
)

// conformScope realises the Boundary Preservation Contract (BPC-9-3) over a
// requested scope offered to any machinery surface: the scope keys are
// scanned against the trust, prohibited-machinery and pause-gate vocabularies
// and refused typed before the scope is consumed. The scan is key-based and
// deterministic; values are never scanned and never evaluated.
func conformScope(scope map[string]any) error {
	if hit := scanKeys(scope, trustMarkers); hit != "" {
		return store.ET1("integrate", DefBPC93Trust, "Requested Scope",
			"BPC-9-3: scope element "+hit+" carries trust vocabulary — trust never travels through machinery surfaces (NSR-3)")
	}
	if hit := scanKeys(scope, machineryMarkers); hit != "" {
		return store.ET1("integrate", DefBPC93Machinery, "Requested Scope",
			"BPC-9-3: scope element "+hit+" carries prohibited machinery vocabulary — the absence guarantees bind every machinery carriage")
	}
	if hit := scanKeys(scope, pauseMarkers); hit != "" {
		return store.ET1("integrate", DefBPC93Pause, "Requested Scope",
			"BPC-9-3: scope element "+hit+" carries pause-gated capability vocabulary — the standing pauses are never lifted by machinery")
	}
	return nil
}

// BuildRequest realises the Lifecycle Input Contract (LIC-9-1..LIC-9-6) and
// the Understanding Consumption Contracts (UCC-9-1..UCC-9-7) at the
// request-construction surface: a declared re-evaluation request assembled
// from a typed trigger origin, a pinned ordered input set and a boundary-
// conformed scope. Every input is validated as a complete typed reference
// over the closed target set (never a discovery expression); the scope passes
// the BPC-9-3 conformance scan. The request is a declaration only — it never
// decides anything (REQ-9-05), and evaluation remains the engine's certified
// behaviour (RVW-9-2).
func BuildRequest(trigger reeval.Reference, inputs []reeval.Reference, scope map[string]any) (reeval.Request, error) {
	if trigger.Class == "" || trigger.Identifier == "" {
		return reeval.Request{}, store.ET1("integrate", DefBPC93Machinery, "Trigger",
			"LIC-9-2: the request trigger is not a complete typed reference")
	}
	if !isSubjectTarget(trigger.Class) {
		return reeval.Request{}, store.ET1("integrate", DefBPC93Machinery, "Trigger",
			"LIC-9-2: request trigger class "+trigger.Class+" is outside the closed typed target set")
	}
	if isDiscoveryExpression(trigger.Identifier) {
		return reeval.Request{}, store.ET1("integrate", DefBPC93Machinery, "Trigger",
			"LIC-9-2: request trigger identifier is a discovery expression form, not an L1 identity: "+trigger.Identifier)
	}
	for _, in := range inputs {
		if in.Class == "" || in.Identifier == "" {
			return reeval.Request{}, store.ET1("integrate", DefBPC93Machinery, "Inputs",
				"LIC-9-3: a pinned input is not a complete typed reference")
		}
		if !isSubjectTarget(in.Class) {
			return reeval.Request{}, store.ET1("integrate", DefBPC93Machinery, "Inputs",
				"LIC-9-3: pinned input class "+in.Class+" is outside the closed typed target set")
		}
		if isDiscoveryExpression(in.Identifier) {
			return reeval.Request{}, store.ET1("integrate", DefBPC93Machinery, "Inputs",
				"LIC-9-3: pinned input identifier is a discovery expression form: "+in.Identifier)
		}
	}
	if len(scope) == 0 {
		return reeval.Request{}, store.ET1("integrate", DefBPC93Machinery, "Requested Scope",
			"LIC-9-4: the requested scope is a required non-empty mapping")
	}
	if err := conformScope(scope); err != nil {
		return reeval.Request{}, err
	}
	return reeval.Request{Trigger: trigger, Inputs: inputs, Scope: scope}, nil
}
