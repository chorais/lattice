package behaviour

import (
	"context"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
)

// DeadLetterHandler is the runtime-owned dead-letter sink (WS-E-2-D4;
// ADDENDUM-01 §9 D4 — HR-8 Escalation Discipline with the DEAD-LETTER
// handler adopted). It consumes escalations of unrouted and failed
// dispatches — carried on the F-5 family's HandlerFailed and
// DispatchUnrouted signal types.
//
// Doctrine (HR-8): the disposition is a recorded operational act; resurrection
// is by new stimulus, never by the dead-letter handler itself. The handler's
// enforcement role is the RL-1 durable witness check: an escalation whose
// envelope cannot demonstrate lineage (SignalID, EventID, Source, Subjects)
// is refused explicitly — a dead-letter record that could not reconstruct
// lineage would be exactly the lineage loss RL-1 exists to prevent. Refused
// escalations surface as Failed ledger records and are never re-escalated.
//
// Recording is owned by the runtime (single writer to the Dispatch Ledger):
// a delivery resolved to this handler's contract is recorded by the runtime
// as a DeadLettered disposition at F-5's RET-3 Historical retention with the
// escalation lineage embedded.
type DeadLetterHandler struct{}

// NewDeadLetterHandler builds the dead-letter sink.
func NewDeadLetterHandler() *DeadLetterHandler { return &DeadLetterHandler{} }

// HandleSignal validates the escalation envelope's RL-1 identifiers. The
// outcome class is Operational — F-5 prohibits candidacy and governance
// (runtime does not govern).
func (dl *DeadLetterHandler) HandleSignal(_ context.Context, signal stimulus.SignalEnvelope) error {
	return validateLineage(signal.SignalID, signal.EventID, signal.Source, len(signal.Subjects))
}

// deadLetterContractName is the registry name of the runtime-owned
// dead-letter contract (distinct from review fixtures by design: the
// contract name is the registry identity of record, review Condition C-1).
const deadLetterContractName = "RUNTIME-DEAD-LETTER"

// deadLetterContract returns the handler contract of the runtime dead-letter
// sink. It conforms to the F-5 family matrix exactly as the DEAD-LETTER
// fixture of the WS-E-1 review estate: DeadLetter class, Operational
// outcome (F-5 prohibits Candidate and Governed), durable RET-3 ledger
// records with full RL-1 lineage, and a replay requirement honouring the
// F-5 HISTORICAL guarantee.
func deadLetterContract() family.HandlerContract {
	return family.HandlerContract{
		Name:              deadLetterContractName,
		Class:             family.ClassDeadLetter,
		Families:          []string{"F-5"},
		SignalTypes:       []string{family.TypeHandlerFailed, family.TypeDispatchUnrouted},
		OutcomeClass:      family.OutcomeOperational,
		DurableOutcomes:   true,
		LineageFields:     append([]string(nil), family.RL1MinimumIdentifiers...),
		Attribution:       "Preserved from escalation envelope (HR-5)",
		ReplayRequirement: family.GuaranteeHistorical,
		ReplaySemantics:   "Ledger replayable by enumeration; unroutable signals never vanish (HR-1, HR-6)",
		ExplicitFailure:   true,
		Escalation:        "Disposition is a recorded operational act; resurrection is by new stimulus (HR-8)",
	}
}
