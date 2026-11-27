package understanding

import (
	"errors"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// The Engram Boundary (ECOS-F:8:6 D-1/D-2/D-6, adopted as the governing
// boundary baseline; canonical identifiers B-1..B-5 per
// AUTHORITY-RC-8-6-1-DISPOSITION-01):
//
//	B-1 the artefact never constructs, stages or pre-stages Engram
//	    Construction or any Engram Candidate;
//	B-2 the artefact is consumable by Engram Construction without conferring
//	    authority — designation ≠ grant; consumption is not authorisation;
//	B-3 the artefact exercises no governance authority — it satisfies,
//	    replaces and alters no governance decision, including Engram
//	    governance;
//	B-4 interaction crosses only through typed references;
//	B-5 boundary ambiguity routes to Authority review under D-CON-1 CR-3.
//
// The permitted interaction space is IP-1..IP-6 (ECOS-F:8:6 D-2 §4); the
// prohibited interaction space is IX-1..IX-8 (§5), realised here as typed,
// fail-closed refusals carrying their BV-1..BV-12 violation realisations
// (D-6 §3) — classified at the earliest applicable layer, exactly once,
// conditions never records. Escalation conditions EC-1..EC-4 (D-6 §5) are
// typed routing conditions: they never execute the prohibited crossing.

// BoundaryRefusal is the typed boundary-violation refusal surface: the
// IX class, the BV realisation and the refusal detail. Refusals are
// conditions, never records; denials persist nothing (INV-8-13).
type BoundaryRefusal struct {
	IX     string // prohibited interaction class (IX-1..IX-8)
	BV     string // violation realisation (BV-1..BV-12)
	Detail string
}

// Error implements error.
func (b *BoundaryRefusal) Error() string { return b.IX + " / " + b.BV + ": " + b.Detail }

// Refusals for every prohibited interaction class (IX-1..IX-8), each
// carrying its catalogue realisation (BV-1..BV-12). The fail-closed refusal
// stands at every stage of escalation (EC-1..EC-4); no refusal is ever a
// warning, a degradation or a deferred condition.
var (
	// IX1Refused — B-1/BP-2/BP-3/INV-8-15: the artefact performs, invokes,
	// extends or pre-stages Engram Construction. The crossing never exists;
	// the record is inadmissible (BV-1).
	IX1Refused = &BoundaryRefusal{IX: "IX-1", BV: "BV-1",
		Detail: "B-1 violation: Engram Construction staging machinery is prohibited on the Understanding Artefact (INV-8-15); the record is inadmissible"}
	// IX2Refused — B-3/BP-4/INV-8-16: the artefact exercises governance
	// authority (BV-2; authority-granting semantics barred, C-4).
	IX2Refused = &BoundaryRefusal{IX: "IX-2", BV: "BV-2",
		Detail: "B-3 violation: the artefact exercises no governance authority (INV-8-16); governance-adjacent surfaces refuse typed (FF-10 posture)"}
	// IX3Refused — B-2/designation ≠ grant: consumption confers authority
	// (BV-3; escalates EC-2).
	IX3Refused = &BoundaryRefusal{IX: "IX-3", BV: "BV-3",
		Detail: "B-2 violation: consumption does not confer authority — designation, resolution and provenance never authorise (BV-3; escalates EC-2)"}
	// IX4Refused — INV-8-28/INV-8-8/ADR-0157 D-5: trust carriage across the
	// boundary (BV-4; FF-10-classified where manifested as a refusal
	// surface).
	IX4Refused = &BoundaryRefusal{IX: "IX-4", BV: "BV-4",
		Detail: "trust carriage across the boundary is prohibited (INV-8-28; INV-8-8; ADR-0157 D-5 MUST-NOT-travel)"}
	// IX5Refused — B-4/INV-8-18/8-19/8-20: untyped or non-deterministic
	// linkage (BV-6); such forms never resolve.
	IX5Refused = &BoundaryRefusal{IX: "IX-5", BV: "BV-6",
		Detail: "untyped or non-deterministic linkage is prohibited (INV-8-18/8-19/8-20); such forms never resolve"}
	// IX6Refused — INV-8-20/seam doctrine: resolution-side widening (BV-7);
	// FF-4-only resolution at Revision 14; no fallback, no synthesis.
	IX6Refused = &BoundaryRefusal{IX: "IX-6", BV: "BV-7",
		Detail: "resolution-side widening is prohibited — no cached resolution state, no persisted seam outcome, no second resolution pathway (ADR-0153 D-7)"}
	// IX7Refused — INV-8-25/R-4: replay-side conversion (BV-8); the
	// divergent run produces no valid evidence (FM posture consumed
	// unchanged).
	IX7Refused = &BoundaryRefusal{IX: "IX-7", BV: "BV-8",
		Detail: "replay-side conversion is prohibited (INV-8-25; R-4): replay never converts a replayed artefact into an Engram and yields no governance effect"}
	// IX8Refused — AD-3/INV-8-17/CR-5: lifecycle transmutation (BV-9); the
	// artefact is immutable under consumption (INV-8-5/8-6/8-7/8-17).
	IX8Refused = &BoundaryRefusal{IX: "IX-8", BV: "BV-9",
		Detail: "lifecycle transmutation is prohibited — consumption is an event, not an artefact lifecycle transition; the artefact is immutable under consumption"}
)

// InteractionGate is the boundary-preservation gate realising the permitted
// interaction classes (IP-1..IP-6) and refusing the prohibited ones. The
// gate holds no state: preservation is a property of the interaction, not a
// record.
type InteractionGate struct{}

// NewGate constructs the boundary gate.
func NewGate() *InteractionGate { return &InteractionGate{} }

// ConsumeAsInput realises IP-1 (input consumption, B-2): the artefact's
// descriptive content, references and provenance carriage may be consumed as
// an input candidate by consuming machinery. The gate returns the artefact
// unchanged — consumption never mutates the artefact (IX-8 posture: the
// artefact is immutable under consumption; INV-8-6) and confers no authority
// (B-2: the consuming machinery produces any candidate through its own
// machinery). Any request to construct, stage or authorise through
// consumption is refused typed (IX-1/IX-3).
func (g *InteractionGate) ConsumeAsInput(a gen.Understanding) (gen.Understanding, error) {
	// The artefact is returned as received: consumption is read-only over
	// the admitted record. The package offers no mutation entry point.
	return a, nil
}

// LinkTypedReference realises IP-2 (typed reference linkage, B-4): the only
// lawful crossing linkage is a typed L2 reference over an L1 identity,
// deterministic in intent and locator-free. Untyped, embedded-copy, locator
// or discovery-expression linkage is refused typed (BV-6; IX-5).
func (g *InteractionGate) LinkTypedReference(ref gen.RecordReference) error {
	if ref.TargetClass == "" || ref.Identifier == "" {
		return IX5Refused
	}
	if isDiscoveryExpression(ref.Identifier) {
		return IX5Refused
	}
	if ref.Locator != nil {
		return IX5Refused
	}
	return nil
}

// ObserveProvenance realises IP-3 (read-only provenance visibility): a
// consuming context may read the artefact's PR-1..PR-6 carriage for
// evaluability at its own use point. The observation is read-only: the
// returned view is a copy, the chain is never mutated across the crossing
// (BV-10; CR-5; INV-8-7), and carried provenance is never accepted as trust
// (carried ≠ trusted). An unanswerable floor element observed at a
// boundary-side evaluation is never silently accepted — it fails closed
// FF-9 (BV-11; INV-8-9).
func (g *InteractionGate) ObserveProvenance(a gen.Understanding) (map[string]any, error) {
	view := make(map[string]any, len(a.Provenance))
	for k, v := range a.Provenance {
		view[k] = v
	}
	// Floor observability: the carriage floor must be answerable for the
	// observation to be lawful (INV-8-9; never silent acceptance).
	if err := validatePostureFloorObservability(a); err != nil {
		return nil, err
	}
	return view, nil
}

// validatePostureFloorObservability realises the BV-11 posture at the
// observation point: required provenance must remain answerable when
// observed across the boundary; an unanswerable element is FF-9, typed,
// loud, fail closed — never silently accepted.
func validatePostureFloorObservability(a gen.Understanding) error {
	if a.Authority == "" {
		return store.ET1("observe", FF9, "Authority",
			"BV-11 (IP-3): PR-1 authority origin unanswerable at the observation point; never silently accepted (INV-8-9)")
	}
	if len(a.Supersedes) == 0 && len(a.DerivedFrom) == 0 {
		return store.ET1("observe", FF9, "Provenance",
			"BV-11 (IP-3): PR-3 lineage unanswerable at the observation point; never silently accepted (INV-8-9)")
	}
	if a.CanonicalProductionDigest == "" {
		return store.ET1("observe", FF9, "Canonical Production Digest",
			"BV-11 (IP-3): PR-6 integrity context unanswerable at the observation point; never silently accepted (INV-8-9)")
	}
	return nil
}

// Escalate realises the escalation conditions EC-1..EC-4 (ECOS-F:8:6 D-6 §5)
// as typed routing conditions under D-CON-1 CR-3 (B-5; BP-5). Escalation
// never executes the prohibited crossing: the fail-closed refusal stands at
// every stage of escalation. The returned condition records the route; it
// persists nothing and disposes nothing locally (CR-3 routing resolves
// nothing locally — it places disposition with the Authority).
func (g *InteractionGate) Escalate(ec string) error {
	switch ec {
	case "EC-1":
		return errors.New("EC-1 → D-CON-1 CR-3: boundary violation observed in an accepted baseline; affected status suspended for the concern pending Authority disposition (B-5)")
	case "EC-2":
		return errors.New("EC-2 → D-CON-1 CR-3: violation attempt implies an authority-flow claim (BV-3); only the Authority can dispose of an authority claim")
	case "EC-3":
		return errors.New("EC-3 → D-CON-1 CR-3: proposed mechanism falls outside the closed BV-1..BV-12 catalogue; constitutional question, never resolved by local invention")
	case "EC-4":
		return errors.New("EC-4 → D-CON-1 CR-3 with recurrence evidence: the same violation class recurs across distinct accepted consumers; systemic, not local")
	default:
		return store.ET1("escalate", "", "", "unknown escalation condition: "+ec)
	}
}

// TrustCrossingRefused is the typed trust-carriage refusal (BV-4; IX-4;
// FF-10-classified where manifested as a refusal surface): any request to
// carry a trust verdict, grant, interpretation or acceptance decision across
// the boundary is refused. Layer-A trust surfaces on the artefact and trust
// stored on the record or any cache are refused typed (BV-5; INV-8-29/8-26).
// The lawful posture (IP-4) is that the artefact is the evaluated subject,
// never the evaluator, and a verdict discarded at post-use never crosses.
var TrustCrossingRefused = &BoundaryRefusal{IX: "IX-4", BV: "BV-4",
	Detail: "trust carriage across the boundary is prohibited; the artefact is the evaluated subject, never the evaluator"}
