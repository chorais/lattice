package family

import (
	"fmt"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/store"
)

// HandlerClass is the signature class of a handler contract, derived from
// its family (WS-E-SR-D4 §2; ADDENDUM-01 D5). A handler classifies into
// exactly one class; multi-role handlers compose (HM-1) rather than conflate.
type HandlerClass string

const (
	// ClassObserver — observe and carry: enrich telemetry, carry evidence.
	ClassObserver HandlerClass = "Observer"
	// ClassRouter — closed-set routing under SCR-9-2-style handling.
	ClassRouter HandlerClass = "Router"
	// ClassCandidateProducer — emit governed candidates. Candidates only
	// propose; execution stays governance-decided (DP-DA-C).
	ClassCandidateProducer HandlerClass = "CandidateProducer"
	// ClassGovernanceNotifier — record governance acts and lifecycle
	// records; audit-only (replay re-observes, never re-executes).
	ClassGovernanceNotifier HandlerClass = "GovernanceNotifier"
	// ClassDeadLetter — the explicit failure sink: unroutable signals never
	// vanish (HR-1); disposition is a recorded operational act; resurrection
	// is by new stimulus.
	ClassDeadLetter HandlerClass = "DeadLetter"
)

// ParseHandlerClass resolves a declared handler class.
func ParseHandlerClass(s string) (HandlerClass, error) {
	switch HandlerClass(s) {
	case ClassObserver, ClassRouter, ClassCandidateProducer, ClassGovernanceNotifier, ClassDeadLetter:
		return HandlerClass(s), nil
	}
	return "", store.ET1("family-handler-register", "WS-E-1-D5", "HandlerClass",
		fmt.Sprintf("unknown handler class %q", s))
}

// RL1MinimumIdentifiers are the identifiers every durable artefact must
// embed to reconstruct lineage from transient signalling input (RL-1 Durable
// Witness Rule, RETENTION-DISPOSITION-01 §5; HR-4 mandatory lineage
// propagation). Lineage never depends on preservation of transient signal
// instances.
var RL1MinimumIdentifiers = []string{"SignalID", "EventID", "Subjects", "Source"}

// HandlerContract is one handler's contract of record (WS-E-1-D5 Handler
// Contract Registry). The contract declares the HR-1..HR-8 conformance
// surface (WS-E-SR-D4 §1, amended) as data; Register enforces the
// enforceable subset structurally and refuses everything else.
type HandlerContract struct {
	// Name is the stable handler identity (e.g. "REEVAL-CANDIDATE").
	Name string
	// Class is the handler's signature class.
	Class HandlerClass
	// Families are the family IDs the handler serves; every declared signal
	// type must route to one of them (WS-E-SR-D4 §3 — handlers may serve
	// more than one family, e.g. DISSONANCE-CANDIDATE across F-2/F-4).
	Families []string
	// SignalTypes are the types the handler consumes. Empty is legal only
	// when every served family declares no code-level types (F-3).
	SignalTypes []string
	// OutcomeClass is the class of the handler's recorded output (AC-E1-4).
	// It must be Permitted in every served family's outcome matrix (AC-E1-5).
	OutcomeClass OutcomeClass
	// DurableOutcomes declares that the handler produces durable artefacts
	// (RET-3/RET-4). Durable producers must satisfy RL-1 lineage and may
	// never undershoot their family's replay floor (RL-2).
	DurableOutcomes bool
	// LineageFields are the lineage identifiers the handler embeds into
	// durable outcomes; required to be a superset of RL1MinimumIdentifiers
	// when DurableOutcomes holds (RL-1; RAT-E1-F3).
	LineageFields []string
	// Attribution declares how attribution is preserved into downstream
	// outcomes (HR-5; DP-ID-E where understanding-emitted).
	Attribution string
	// ReplayRequirement is the replay guarantee the handler requires for
	// its durable outputs; it must never undershoot any served family's
	// Replay Guarantee (RL-2; RAT-E1-F2).
	ReplayRequirement ReplayGuarantee
	// ReplaySemantics declares the handler's idempotent replay behaviour
	// (HR-6: RET-1..4, RAT-B4-3-15; duplicates collapse, never re-produce
	// history).
	ReplaySemantics string
	// ExplicitFailure declares a typed failure path (HR-1 closed handling).
	// A contract without one is a silent termination — refused (RAT-E1-F5).
	ExplicitFailure bool
	// Escalation declares the handler's escalation discipline (HR-8): a
	// handler never self-elevates its outcome class; cross-family
	// escalation is by emitting a new Stimulus into the family that permits
	// the target outcome, with chains acyclic and lineage-complete.
	Escalation string
}

// servesFamily reports whether the contract declares the family.
func (c HandlerContract) servesFamily(id string) bool {
	for _, f := range c.Families {
		if f == id {
			return true
		}
	}
	return false
}

// ContractDispatcher is the conformance-gated front end of the Stimulus
// Surface dispatcher. Registration is by contract: a handler joins the
// surface only when its contract conforms to the family registries —
// outcome class legal, family routing resolvable, RL-1 lineage complete,
// RL-2 floors honoured, explicit failure declared (AC-E1-4/5/6/7/8).
// Conformant registrations delegate to the underlying dispatcher unchanged:
// delivery, isolation and ordering semantics are WS-B-4's, not this
// package's.
type ContractDispatcher struct {
	d         stimulus.Dispatcher
	reg       *Registry
	contracts []HandlerContract
}

// NewContractDispatcher wraps a Stimulus Surface dispatcher with family
// contract conformance.
func NewContractDispatcher(d stimulus.Dispatcher, reg *Registry) *ContractDispatcher {
	return &ContractDispatcher{d: d, reg: reg}
}

// Register validates the contract, then binds the handler to each declared
// signal type on the underlying dispatcher (HM-3/HM-4 order preserved). A
// contract with declared signal types requires a non-nil handler; a
// contract-only declaration (nil handler) is legal only when nothing can be
// routed — the F-3 case, where the family declares no code-level types.
func (cd *ContractDispatcher) Register(c HandlerContract, h stimulus.SignalHandler) error {
	if err := validateContractRegistration(cd.reg, c, h); err != nil {
		return err
	}
	cd.contracts = append(cd.contracts, c)
	for _, t := range c.SignalTypes {
		if err := cd.d.Register(t, h); err != nil {
			return err
		}
	}
	return nil
}

// Contracts returns the registered contracts in registration order.
func (cd *ContractDispatcher) Contracts() []HandlerContract {
	return append([]HandlerContract(nil), cd.contracts...)
}

// Dispatcher exposes the underlying Stimulus Surface dispatcher.
func (cd *ContractDispatcher) Dispatcher() stimulus.Dispatcher {
	return cd.d
}

// ValidateContract exposes registration-time contract conformance for
// callers that must pre-validate a contract without binding it (WS-E-2-D2
// Family Conformance Engine): the runtime registration framework composes
// this check with its own runtime rules before delegating to Register.
// Validation is identical to Register's conformance gate and is read-only.
func ValidateContract(reg *Registry, c HandlerContract, h stimulus.SignalHandler) error {
	return validateContractRegistration(reg, c, h)
}

// validateContractRegistration performs the registration-time conformance
// checks. Every refusal is a typed ET-1 whose rule names the violated
// doctrine (and, where applicable, the RAT-E1-* dark/failure test).
func validateContractRegistration(reg *Registry, c HandlerContract, h stimulus.SignalHandler) error {
	if c.Name == "" {
		return store.ET1("family-handler-register", "WS-E-1-D5", "Name",
			"handler contract requires a non-empty name")
	}
	if _, err := ParseHandlerClass(string(c.Class)); err != nil {
		return err
	}
	if len(c.Families) == 0 {
		return store.ET1("family-handler-register", "WS-E-1-D5", "Families",
			fmt.Sprintf("handler %q must declare at least one served family", c.Name))
	}
	for _, id := range c.Families {
		if _, ok := reg.Family(id); !ok {
			return store.ET1("family-handler-register", "AC-E1-5", "Family",
				fmt.Sprintf("handler %q serves unknown family %q", c.Name, id))
		}
	}
	for _, t := range c.SignalTypes {
		if t == "" {
			return store.ET1("family-handler-register", "WS-E-1-D5", "SignalTypes",
				fmt.Sprintf("handler %q declares an empty signal type", c.Name))
		}
		fam, ok := reg.FamilyForType(t)
		if !ok {
			return store.ET1("family-handler-register", "AC-E1-5", "SignalType",
				fmt.Sprintf("handler %q consumes unroutable signal type %q (no family owns it)", c.Name, t))
		}
		if !c.servesFamily(fam.ID) {
			return store.ET1("family-handler-register", "AC-E1-5", "SignalType",
				fmt.Sprintf("handler %q consumes signal type %q owned by family %s, which it does not serve", c.Name, t, fam.ID))
		}
	}
	if len(c.SignalTypes) == 0 {
		for _, id := range c.Families {
			fam, _ := reg.Family(id)
			if len(fam.Types) > 0 {
				return store.ET1("family-handler-register", "WS-E-1-D5", "SignalTypes",
					fmt.Sprintf("handler %q declares no signal types but family %s owns routed types", c.Name, fam.ID))
			}
		}
	}
	if h == nil && len(c.SignalTypes) > 0 {
		return store.ET1("family-handler-register", "HM-1", "Handler",
			fmt.Sprintf("handler %q declares routed signal types and requires a bound handler", c.Name))
	}
	outcome, err := ParseOutcomeClass(string(c.OutcomeClass))
	if err != nil {
		return store.ET1("family-handler-register", "AC-E1-9", "OutcomeClass",
			fmt.Sprintf("handler %q: %s (RAT-E1-F4)", c.Name, err.Error()))
	}
	_ = outcome
	for _, id := range c.Families {
		fam, _ := reg.Family(id)
		if !outcomeSetOf(fam.Permitted).contains(outcome) {
			return store.ET1("family-handler-register", "AC-E1-1", "OutcomeClass",
				fmt.Sprintf("handler %q emits outcome %s, prohibited by family %s (RAT-E1-F1)", c.Name, outcome, fam.ID))
		}
	}
	if !c.ExplicitFailure {
		return store.ET1("family-handler-register", "HR-1", "ExplicitFailure",
			fmt.Sprintf("handler %q declares no typed failure path — silent termination is refused (RAT-E1-F5)", c.Name))
	}
	if c.DurableOutcomes {
		if !containsAll(c.LineageFields, RL1MinimumIdentifiers) {
			return store.ET1("family-handler-register", "RL-1", "LineageFields",
				fmt.Sprintf("handler %q produces durable outcomes without the RL-1 minimum identifiers %v (RAT-E1-F3)", c.Name, RL1MinimumIdentifiers))
		}
		req, err := ParseReplayGuarantee(string(c.ReplayRequirement))
		if err != nil {
			return store.ET1("family-handler-register", "RL-2", "ReplayRequirement",
				fmt.Sprintf("handler %q: %s", c.Name, err.Error()))
		}
		for _, id := range c.Families {
			fam, _ := reg.Family(id)
			if guaranteeRank[req] < guaranteeRank[fam.Replay] {
				return store.ET1("family-handler-register", "RL-2", "ReplayRequirement",
					fmt.Sprintf("handler %q requires replay %s, undershooting family %s guarantee %s (RAT-E1-F2)", c.Name, req, fam.ID, fam.Replay))
			}
		}
	}
	return nil
}

// outcomeSetOf builds the package-internal outcome set helper.
func outcomeSetOf(classes []OutcomeClass) outcomeSet {
	set, _, _ := newOutcomeSet(classes)
	if set == nil {
		return outcomeSet{}
	}
	return set
}

// containsAll reports whether superset contains every element of subset.
func containsAll(superset, subset []string) bool {
	have := make(map[string]struct{}, len(superset))
	for _, s := range superset {
		have[s] = struct{}{}
	}
	for _, s := range subset {
		if _, ok := have[s]; !ok {
			return false
		}
	}
	return true
}
