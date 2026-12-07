package behaviour

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
	"github.com/chorais/lattice/internal/store"
)

// Runtime is the WS-E-2 handler framework and registration surface
// (WS-E-2-D1): it makes the WS-E-1 family contracts executable. The runtime
// owns signal and handler registration, contract validation, outcome
// classification enforcement, the dispatch ledger and dead-letter routing —
// and nothing more (commission §3): re-evaluation, maturity, discovery
// logic and governance decisions remain future WS-E milestones.
//
// A Runtime is constructed over a family registry, a Stimulus Surface
// dispatcher, a Dispatch Ledger provider and a deployment RetentionPolicy.
// Construction refuses any policy that undershoots a family's replay
// guarantee (RL-2), and registers the runtime-owned dead-letter contract
// and handler as the explicit failure sink (HR-8).
type Runtime struct {
	mu        sync.Mutex
	reg       *family.Registry
	d         stimulus.Dispatcher
	cd        *family.ContractDispatcher
	ledger    DispatchLedger
	policy    RetentionPolicy
	contracts []family.HandlerContract
	// typeContracts maps each signal type to the contracts bound through
	// this runtime, in registration order — the runtime's mirror of the
	// dispatcher's per-type handler indices ("type#n" delivery identities).
	// Correct as long as every handler bound to a type registered through
	// the runtime (the sanctioned path); a dispatcher pre-loaded with
	// foreign handlers on a later-bound type degrades classification to the
	// Operational fallback.
	typeContracts map[string][]family.HandlerContract
	// typeHandlers maps each signal type to the handlers bound through this
	// runtime, in registration order — the handler-side mirror of
	// typeContracts, resolving "type#n" delivery identities for WS-E-3
	// candidate production.
	typeHandlers map[string][]stimulus.SignalHandler
	// candidates is the review candidate ledger provider of WS-E-3 (the
	// RT-4 Authoritative ledger of the F-4 specialised branch).
	candidates CandidateLedger
	// decisions is the governance decision ledger provider of WS-E-6 (the
	// recorded decisions of the governance plane — the runtime records,
	// never decides).
	decisions DecisionLedger
	// executions is the execution ledger provider of WS-E-6 (the recorded
	// runtime consequences of accepted governance decisions).
	executions ExecutionLedger
	// replays is the replay outcome ledger provider of WS-E-7 (the recorded,
	// classified outcomes of the replay behaviour estate — RET-3 Historical,
	// the records through which the F-8 replay guarantee is borne).
	replays ReplayLedger
}

// Option configures a Runtime at construction. Options may fail; the first
// failure aborts construction.
type Option func(*Runtime) error

// WithRegistry replaces the family registry (default: the adopted F-1..F-8
// registry of WS-E-1).
func WithRegistry(reg *family.Registry) Option {
	return func(rt *Runtime) error {
		if reg == nil {
			return store.ET1("behaviour-runtime", "WS-E-2-D1", "Registry", "runtime requires a family registry")
		}
		rt.reg = reg
		return nil
	}
}

// WithDispatcher replaces the Stimulus Surface dispatcher (default: a
// serial, deterministic dispatcher — bounded concurrent delivery remains
// available by supplying a configured dispatcher). Handlers must not have
// been pre-registered on a supplied dispatcher for types later bound through
// the runtime's registration path.
func WithDispatcher(d stimulus.Dispatcher) Option {
	return func(rt *Runtime) error {
		if d == nil {
			return store.ET1("behaviour-runtime", "WS-E-2-D1", "Dispatcher", "runtime requires a stimulus dispatcher")
		}
		rt.d = d
		return nil
	}
}

// WithLedger replaces the dispatch ledger provider (default: the
// deterministic in-memory MemoryLedger). Store-backed providers implement
// the same DispatchLedger interface in later milestones.
func WithLedger(l DispatchLedger) Option {
	return func(rt *Runtime) error {
		if l == nil {
			return store.ET1("behaviour-runtime", "WS-E-2-D1", "Ledger", "runtime requires a dispatch ledger")
		}
		rt.ledger = l
		return nil
	}
}

// WithCandidateLedger replaces the review candidate ledger provider
// (default: the deterministic in-memory MemoryCandidateLedger). Store-backed
// providers implement the same CandidateLedger interface in later milestones.
func WithCandidateLedger(l CandidateLedger) Option {
	return func(rt *Runtime) error {
		if l == nil {
			return store.ET1("behaviour-runtime", "WS-E-3-D1", "Candidate Ledger", "runtime requires a candidate ledger")
		}
		rt.candidates = l
		return nil
	}
}

// WithDecisionLedger replaces the governance decision ledger provider
// (default: the deterministic in-memory MemoryDecisionLedger). Store-backed
// providers implement the same DecisionLedger interface in later milestones.
func WithDecisionLedger(l DecisionLedger) Option {
	return func(rt *Runtime) error {
		if l == nil {
			return store.ET1("behaviour-runtime", "WS-E-6-D3", "Decision Ledger", "runtime requires a decision ledger")
		}
		rt.decisions = l
		return nil
	}
}

// WithExecutionLedger replaces the execution ledger provider (default: the
// deterministic in-memory MemoryExecutionLedger). Store-backed
// providers implement the same ExecutionLedger interface in later milestones.
func WithExecutionLedger(l ExecutionLedger) Option {
	return func(rt *Runtime) error {
		if l == nil {
			return store.ET1("behaviour-runtime", "WS-E-6-D4", "Execution Ledger", "runtime requires an execution ledger")
		}
		rt.executions = l
		return nil
	}
}

// WithReplayLedger replaces the replay outcome ledger provider (default: the
// deterministic in-memory MemoryReplayLedger). Store-backed providers
// implement the same ReplayLedger interface in later milestones.
func WithReplayLedger(l ReplayLedger) Option {
	return func(rt *Runtime) error {
		if l == nil {
			return store.ET1("behaviour-runtime", "WS-E-7-D1", "Replay Ledger", "runtime requires a replay ledger")
		}
		rt.replays = l
		return nil
	}
}

// WithPolicy sets the deployment retention policy (default: the policy that
// defers every family to its doctrine declaration). Construction refuses
// any policy undershooting a family replay guarantee (RL-2).
func WithPolicy(p RetentionPolicy) Option {
	return func(rt *Runtime) error {
		rt.policy = p
		return nil
	}
}

// NewRuntime builds a runtime: defaults are applied, the retention policy
// is floor-checked (RL-2, AC-E2-5/AC-E2-9), and the runtime-owned
// dead-letter contract and handler are registered through the same
// conformance-gated path as every other handler.
func NewRuntime(opts ...Option) (*Runtime, error) {
	rt := &Runtime{
		reg:           family.AdoptedRegistry(),
		policy:        DefaultRetentionPolicy(),
		typeContracts: map[string][]family.HandlerContract{},
		typeHandlers:  map[string][]stimulus.SignalHandler{},
		candidates:    NewMemoryCandidateLedger(),
		decisions:     NewMemoryDecisionLedger(),
		executions:    NewMemoryExecutionLedger(),
		replays:       NewMemoryReplayLedger(),
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(rt); err != nil {
			return nil, err
		}
	}
	if rt.d == nil {
		rt.d = stimulus.NewDispatcher(stimulus.WithDeliveryMode(stimulus.DeliverySerial))
	}
	if rt.ledger == nil {
		rt.ledger = NewMemoryLedger()
	}
	rt.cd = family.NewContractDispatcher(rt.d, rt.reg)
	if err := rt.policy.Validate(rt.reg); err != nil {
		return nil, err
	}
	if err := rt.Register(deadLetterContract(), NewDeadLetterHandler()); err != nil {
		return nil, fmt.Errorf("runtime dead-letter registration refused: %w", err)
	}
	if err := rt.Register(replayBehaviourContract(), NewReplayHandler(rt)); err != nil {
		return nil, fmt.Errorf("runtime replay registration refused: %w", err)
	}
	return rt, nil
}

// Register binds a handler to the surface under its contract of record
// (WS-E-2-D1). Refusals are typed ET-1s:
//
//   - duplicate contract name — the contract name is the registry identity
//     of record (WS-E-1-REVIEW Condition C-1; rule WS-E2-C1);
//   - family conformance — outcome class, family routing, RL-1 lineage,
//     RL-2 replay floor and the explicit-failure declaration (via
//     family.ValidateContract, WS-E-2-D2).
//
// Conformant registrations delegate to the contract dispatcher, which
// validates again and binds each declared signal type on the underlying
// Stimulus Surface dispatcher.
func (rt *Runtime) Register(c family.HandlerContract, h stimulus.SignalHandler) error {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	for _, existing := range rt.contracts {
		if existing.Name == c.Name {
			return store.ET1("behaviour-register", "WS-E2-C1", "Name",
				fmt.Sprintf("handler contract %q is already registered — contract names are the registry identity of record (WS-E-1-REVIEW-01 Condition C-1)", c.Name))
		}
	}
	if err := family.ValidateContract(rt.reg, c, h); err != nil {
		return err
	}
	if err := rt.cd.Register(c, h); err != nil {
		return err
	}
	rt.contracts = append(rt.contracts, c)
	for _, t := range c.SignalTypes {
		rt.typeContracts[t] = append(rt.typeContracts[t], c)
		rt.typeHandlers[t] = append(rt.typeHandlers[t], h)
	}
	return nil
}

// Contracts returns the registered contracts in registration order — the
// runtime's D5 Handler Contract Registry of record.
func (rt *Runtime) Contracts() []family.HandlerContract {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	return append([]family.HandlerContract(nil), rt.contracts...)
}

// Ledger exposes the dispatch ledger provider.
func (rt *Runtime) Ledger() DispatchLedger { return rt.ledger }

// Candidates exposes the review candidate ledger provider (WS-E-3-D1).
func (rt *Runtime) Candidates() CandidateLedger { return rt.candidates }

// Decisions exposes the governance decision ledger provider (WS-E-6-D3).
func (rt *Runtime) Decisions() DecisionLedger { return rt.decisions }

// Executions exposes the execution ledger provider (WS-E-6-D4).
func (rt *Runtime) Executions() ExecutionLedger { return rt.executions }

// Replays exposes the replay outcome ledger provider (WS-E-7-D1).
func (rt *Runtime) Replays() ReplayLedger { return rt.replays }

// Policy exposes the deployment retention policy.
func (rt *Runtime) Policy() RetentionPolicy { return rt.policy }

// Registry exposes the family registry.
func (rt *Runtime) Registry() *family.Registry { return rt.reg }

// Dispatcher exposes the underlying Stimulus Surface dispatcher.
func (rt *Runtime) Dispatcher() stimulus.Dispatcher { return rt.d }

// Dispatch delivers the envelopes through the Stimulus Surface and records
// every outcome — delivered, failed and unrouted — in the dispatch ledger
// (AC-E2-3; CONC-2: no silent outcomes, AC-E2-7). Delivered outcomes carry
// the bound contract's declared outcome class and the owning family's
// effective retention; runtime dispositions are Operational at F-5's RET-3
// Historical retention.
//
// Every failed or unrouted primary outcome then escalates exactly one hop
// (HR-8): a new Stimulus into F-5 — the family that permits Operational
// outcomes — carrying the original's RL-1 lineage plus the escalation
// linkage, dispatched to the runtime dead-letter handler. Escalation
// outcomes are recorded and never re-escalated: the hop is bounded.
func (rt *Runtime) Dispatch(ctx context.Context, envelopes []stimulus.SignalEnvelope) ([]DispatchRecord, error) {
	if ctx == nil {
		return nil, store.ET1("behaviour-dispatch", "CXL-1", "Context", "dispatch requires a context (CXL-1)")
	}
	outcomes, err := rt.d.Dispatch(ctx, envelopes)
	if err != nil {
		return nil, err
	}

	rt.mu.Lock()
	defer rt.mu.Unlock()

	// The returned evidence is the ledger's record of this dispatch: every
	// entry generated — including the DeadLettered dispositions for
	// escalations resolved to the dead-letter contract — appears exactly
	// once, in append order.
	start := len(rt.ledger.Entries())

	var escalations []stimulus.DispatchOutcome
	for _, o := range outcomes {
		record, rerr := rt.recordFor(o, "")
		if rerr != nil {
			return nil, rerr
		}
		if err := rt.ledger.Record(ctx, record); err != nil {
			return nil, err
		}
		if o.Delivered {
			// WS-E-3: consult candidate production for candidate-class
			// deliveries. Refusals fail the dispatch loudly — never a
			// silent candidate loss (AC-E3-10).
			if err := rt.produceCandidates(ctx, o); err != nil {
				return nil, err
			}
		}
		if !o.Delivered {
			escalations = append(escalations, o)
		}
	}

	// Bounded escalation: one hop into F-5, never re-escalated (HR-8).
	for _, o := range escalations {
		escalation := escalationEnvelope(o)
		escalationOutcomes, derr := rt.d.Dispatch(ctx, []stimulus.SignalEnvelope{escalation})
		if derr != nil {
			return nil, derr
		}
		for _, eo := range escalationOutcomes {
			record, rerr := rt.recordFor(eo, o.Envelope.SignalID)
			if rerr != nil {
				return nil, rerr
			}
			if err := rt.ledger.Record(ctx, record); err != nil {
				return nil, err
			}
		}
	}
	entries := rt.ledger.Entries()
	return entries[start:], nil
}

// recordFor converts one dispatch outcome into its durable ledger record
// (AC-E2-3). Delivered outcomes classify to the bound contract's declared
// outcome class at the owning family's effective retention for that class;
// deliveries resolved to the dead-letter contract record as DeadLettered
// (the escalation's recorded disposition). Failed and unrouted outcomes are
// Operational runtime facts at F-5's RET-3 Historical retention (F-5
// prohibits candidacy and governance).
func (rt *Runtime) recordFor(o stimulus.DispatchOutcome, escalationOf string) (DispatchRecord, error) {
	env := o.Envelope
	record := DispatchRecord{
		SignalID:     env.SignalID,
		EventID:      env.EventID,
		Source:       env.Source,
		SignalType:   env.SignalType,
		Subjects:     append([]stimulus.SignalSubject(nil), env.Subjects...),
		Handler:      o.Handler,
		OutcomeClass: family.OutcomeOperational,
		Disposition:  DispositionFailed,
		Retention:    family.RetentionHistorical,
		EscalationOf: escalationOf,
	}
	if o.Err != nil {
		record.Err = o.Err.Error()
	}
	switch {
	case o.Unrouted:
		record.Disposition = DispositionUnrouted
	case o.Delivered:
		record.Disposition = DispositionDelivered
		if c, ok := rt.contractForHandlerName(o.Handler); ok {
			record.OutcomeClass = c.OutcomeClass
			if fam, ok := rt.reg.FamilyForType(env.SignalType); ok {
				record.Retention = fam.RetentionFor(c.OutcomeClass)
			}
			if c.Class == family.ClassDeadLetter {
				record.Disposition = DispositionDeadLettered
			}
		}
	}
	// The RL-1 durable witness floor is enforced by the ledger provider;
	// surface a lineage failure here so dispatch evidence never silently
	// loses the record it is required to carry.
	if err := validateLineage(record.SignalID, record.EventID, record.Source, len(record.Subjects)); err != nil {
		return record, err
	}
	return record, nil
}

// contractForHandlerName resolves a dispatcher delivery identity ("type#n")
// to the runtime-bound contract.
func (rt *Runtime) contractForHandlerName(name string) (family.HandlerContract, bool) {
	idx := strings.LastIndex(name, "#")
	if idx < 0 {
		return family.HandlerContract{}, false
	}
	n, err := strconv.Atoi(name[idx+1:])
	if err != nil || n < 1 {
		return family.HandlerContract{}, false
	}
	bound := rt.typeContracts[name[:idx]]
	if n > len(bound) {
		return family.HandlerContract{}, false
	}
	return bound[n-1], true
}

// handlerForDelivery resolves a dispatcher delivery identity ("type#n") to
// the runtime-bound handler — the handler-side mirror of
// contractForHandlerName, used by WS-E-3 candidate production.
func (rt *Runtime) handlerForDelivery(name string) (stimulus.SignalHandler, bool) {
	idx := strings.LastIndex(name, "#")
	if idx < 0 {
		return nil, false
	}
	n, err := strconv.Atoi(name[idx+1:])
	if err != nil || n < 1 {
		return nil, false
	}
	bound := rt.typeHandlers[name[:idx]]
	if n > len(bound) {
		return nil, false
	}
	return bound[n-1], true
}

// escalationEnvelope builds the one-hop HR-8 escalation stimulus for a
// failed or unrouted dispatch: a new Signal identity into F-5 (the family
// that permits Operational outcomes), carrying the original's Event, Source
// and Subject lineage plus the escalation linkage. Chains are acyclic by
// construction: escalation outcomes are never re-escalated.
func escalationEnvelope(o stimulus.DispatchOutcome) stimulus.SignalEnvelope {
	orig := o.Envelope
	signalType := family.TypeHandlerFailed
	reason := "handler-failure"
	if o.Unrouted {
		signalType = family.TypeDispatchUnrouted
		reason = "unrouted"
	}
	// Envelopes are immutable after emission (IA-06 §3.2); the escalation
	// is a derived envelope carrying the original's lineage verbatim.
	escalation := orig
	escalation.SignalID = orig.SignalID + ":escalation"
	escalation.SignalType = signalType
	escalation.SignalCategory = stimulus.CategoryRuntime
	escalation.Metadata = map[string]any{
		"escalation-of":     orig.SignalID,
		"escalation-reason": reason,
		"escalated-handler": o.Handler,
	}
	return escalation
}
