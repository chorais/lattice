// Package family is the Signal Family contract layer of the Lattice stimulus
// surface — the WS-E-1 realisation of ECOS-F:15 Behaviour Realisation
// (commission AUTHORITY-ECOS-F-15-WS-E-1-COMMISSION-01, deliverables
// WS-E-1-D1..D5).
//
// The package encodes the adopted behavioural architecture as executable
// contracts:
//
//	Stimulus → Signal → Handler → Classified Outcome
//
// (adopted by AUTHORITY-ECOS-F-15-WS-E-RETENTION-DISPOSITION-01 §2 and
// AUTHORITY-ECOS-F-15-WS-E-ARCHITECTURE-ADOPTION-01 §2 as the governing
// behavioural law of WS-E). The evolution chain Candidate → Governance →
// Evolution is a specialised branch of that model, never its universal form
// (WS-E-ASSUMPTION-CHALLENGE-01; RETENTION-DISPOSITION-01 §§10, 13).
//
// Three independent dimensions govern every family and every handler output
// (RETENTION-DISPOSITION-01 §4; ADOPTION-01 §4):
//
//	Outcome Class    — Observational / Operational / Candidate / Governed
//	Retention Class  — RET-1 Transient / RET-2 Aggregated / RET-3 Historical /
//	                   RET-4 Authoritative
//	Replay Guarantee — NONE / SUMMARY / HISTORICAL / AUTHORITATIVE
//
// Binding rules realised here:
//
//	RT-4 is a strict superset of RT-3; Candidates, Governed Outcomes and
//	  Governance Records are always RET-4 under ambiguity (ADOPTION-01 §5).
//	RL-1 Durable Witness: durable artefacts embed the identifiers of the
//	  transient inputs they reference — SignalID, EventID, Subjects, Source
//	  — so lineage never dangles after transient retention expiry
//	  (RETENTION-DISPOSITION-01 §5).
//	RL-2 Replay Floor: deployment policy and handler requirements may exceed
//	  a family's Replay Guarantee and may never undershoot it; undershoot is
//	  a Conformance Failure, not a deployment choice (RETENTION-DISPOSITION-01 §6).
//	Derivation-based replay satisfies guarantees: a family may carry
//	  transient signal instances while replaying history losslessly from a
//	  durable projection (WS-E-RT-D5 standing case, F-2 Interpretation).
//	Recording = Resolved + Classified + Observable — never "persisted
//	  forever" (RETENTION-DISPOSITION-01 §4).
//	Outcome spaces are closed per family (Closure invariant): every outcome
//	  class is Permitted or Prohibited; no silent outcome path exists
//	  (AC-E1-8; HR-1 closed handling).
//	Provider split: doctrine (this package) owns outcome spaces and replay
//	  guarantees; deployment owns retention behaviour; providers own storage
//	  mechanisms (RETENTION-DISPOSITION-01 §8).
//
// Naming (ADOPTION-01 §9 — RETAIN AND DISAMBIGUATE): governance artefacts
// keep the RT-1..RT-4 identifiers; code-level identifiers in this package use
// RET-1..RET-4 because RT-1..RT-9 denote Repository Truth in
// internal/platform. Families are never registry classes (SIG-2; DP-UE-C) —
// they are routing, audit and derivation groupings of signal types
// (WS-E-SR-D1 §1).
//
// WS-E-1 scope (commission §2): family contracts, family outcome spaces,
// family retention declarations, family replay guarantees and handler
// contract conformance — and nothing more. Re-Evaluation, Maturity,
// Discovery execution, Replay execution and Governance decisions remain
// future WS-E milestones.
//
// Families govern only the behavioural plane (SIG-1 stratification
// preserved, WS-E-SR-D1 §2): IA-05 signals, IA-06 stimuli, ST-9 trigger
// machinery, reinforcement-as-evidence vocabulary and deferred telemetry
// feed the plane as emitters and carriers — they are never unified by a
// family.
package family

import (
	"fmt"
	"sort"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/store"
)

// Signal type labels of the adopted families. Existing Stimulus Surface
// constants are reused verbatim where they exist (WS-E-1 maps them into
// their families rather than minting new spellings); the remainder are the
// WS-E-SR-D3 type vocabulary in the realised CamelCase label form.
const (
	TypeKnowledgeAccessed          = "KnowledgeAccessed"
	TypeKnowledgeUtilised          = "KnowledgeUtilised"
	TypeDerivedAssertionProduced   = "DerivedAssertionProduced"
	TypeDissonanceDetected         = "DissonanceDetected"
	TypeMaturityEvidenceObserved   = "MaturityEvidenceObserved"
	TypeEvidenceContradicted       = "EvidenceContradicted"
	TypeConfidenceShifted          = "ConfidenceShifted"
	TypeRelationshipEstablished    = "RelationshipEstablished"
	TypeRelationshipChanged        = "RelationshipChanged"
	TypeRelationshipDecayed        = "RelationshipDecayed"
	TypeKnowledgeStaleObserved     = "KnowledgeStaleObserved"
	TypeHandlerDelivered           = "HandlerDelivered"
	TypeHandlerFailed              = "HandlerFailed"
	TypeDispatchUnrouted           = "DispatchUnrouted"
	TypeGovernanceActObserved      = "GovernanceActObserved"
	TypeEngramPromotedObserved     = "EngramPromotedObserved"
	TypeDiscoveryAdmissionObserved = "DiscoveryAdmissionObserved"
	TypeVisibilityChangeObserved   = "VisibilityChangeObserved"
	TypeReplayOutcomeAssigned      = "ReplayOutcomeAssigned"
	TypeAuditTrailRequested        = "AuditTrailRequested"
)

// Family is one Signal Family contract: the primary behavioural abstraction
// of the stimulus surface (WS-E-SR-D1 §1). A family governs — and signal
// types, handler signatures and replay semantics derive from it; the
// derivation is one-directional, a family never derives from its members
// (WS-E-SR-D1 §5).
type Family struct {
	// ID is the stable family identifier ("F-1".."F-8" for the adopted set).
	ID string
	// Name is the family's routing name (e.g. "Usage").
	Name string
	// Purpose is the family's governing question (WS-E-SR-D1 §3).
	Purpose string
	// Scope bounds what the family covers.
	Scope string
	// Ownership names the doctrine or subsystem that owns the family.
	Ownership string

	// Permitted, Required, Prohibited are the family's Outcome Space
	// Declaration (WS-E-SR-D1 §6; AC-E1-1). The space is closed: every
	// outcome class is Permitted or Prohibited, Permitted and Prohibited
	// are disjoint, and Required ⊆ Permitted (Closure invariant).
	Permitted  []OutcomeClass
	Required   []OutcomeClass
	Prohibited []OutcomeClass
	// RequirementNote records the closure semantics of Required when the
	// obligation is more specific than "every signal yields this class"
	// (e.g. F-3's SCR-9-2 exactly-one closed set, F-4's candidacy-or-dedup).
	RequirementNote string

	// DefaultRetention is the family's declared default retention class
	// (AC-E1-2). Deployment may raise it; the durable floor of each outcome
	// class is always honoured (ADOPTION-01 §5).
	DefaultRetention RetentionClass
	// RetentionByOutcome declares per-outcome retention where family
	// behaviour genuinely differs by outcome class (e.g. F-5's RET-1
	// traces against its RET-3 ledger, F-8's RET-1 requests, F-3's RET-3
	// typed failures against RET-4 records). The family's Replay Guarantee
	// binds the explicitly declared ReplayRetention — the replay-bearing
	// class — never the per-outcome overrides. Entries may never fall
	// below the outcome's durable floor (RL-1).
	RetentionByOutcome map[OutcomeClass]RetentionClass

	// Replay is the family's Replay Guarantee floor (AC-E1-3).
	Replay ReplayGuarantee
	// ReplayRetention is the retention class of the artefacts through which
	// the guarantee is satisfied (the replay-bearing class). Empty means
	// the DefaultRetention.
	ReplayRetention RetentionClass
	// Satisfaction is the declared SatisfactionMechanism.
	Satisfaction SatisfactionMechanism
	// ReplayDetail records the guarantee's standing derivation or ledger
	// case where doctrine fixes it (WS-E-RT-D2 §2).
	ReplayDetail string

	// Types are the family's signal type labels (WS-E-SR-D3 vocabulary).
	// Families whose machinery is typed outside this package (F-3: SIF-9-1..6)
	// declare no code-level labels and carry a Disclosure instead.
	Types []string
	// Disclosures records known acceptable differences declared for the
	// family (ADDENDUM-01 §2 finding classes).
	Disclosures []string
}

// RetentionFor returns the effective retention class for an outcome of this
// family: the per-outcome declaration when present, otherwise the family
// default — always raised to the outcome's durable floor and never lowered.
func (f Family) RetentionFor(outcome OutcomeClass) RetentionClass {
	declared := f.DefaultRetention
	if f.RetentionByOutcome != nil {
		if override, ok := f.RetentionByOutcome[outcome]; ok {
			declared = override
		}
	}
	return EffectiveRetention(declared, outcome)
}

// EffectiveReplayRetention resolves the replay-bearing retention class.
func (f Family) EffectiveReplayRetention() RetentionClass {
	if f.ReplayRetention == "" {
		return f.DefaultRetention
	}
	return f.ReplayRetention
}

// Registry is an immutable-after-construction family registry. The adopted
// registry (AdoptedRegistry) carries F-1..F-8 exactly as amended
// (WS-E-SR-D1 §6); extensions register through Register and must satisfy the
// same structural conformance (AC-E1-9).
type Registry struct {
	families []Family
	byID     map[string]Family
	byType   map[string]string
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{byID: map[string]Family{}, byType: map[string]string{}}
}

// AdoptedRegistry returns a fresh registry carrying the eight adopted signal
// families with their amended outcome, retention and replay declarations
// (WS-E-SR-D1 §6, applied per RETENTION-DISPOSITION-01 §9). The registry is
// the WS-E-1-D1 Signal Family Registry in executable form.
func AdoptedRegistry() *Registry {
	r := NewRegistry()
	// Registration order is F-1..F-8 and is preserved deterministically.
	for _, f := range adoptedFamilies {
		_ = r.Register(f) // the adopted set is validated by RAT-E1-G1..G4
	}
	return r
}

// Register adds a family contract after full structural validation
// (AC-E1-1..3, AC-E1-9, RL-2). Duplicate family IDs and signal-type routing
// conflicts are typed ET-1 refusals.
func (r *Registry) Register(f Family) error {
	if findings := validateFamily(f); len(findings) > 0 {
		first := sortedFindings(findings)[0]
		return store.ET1("family-register", first.Rule, first.Subject, first.Detail)
	}
	if _, dup := r.byID[f.ID]; dup {
		return store.ET1("family-register", "WS-E-1-D1", "ID",
			fmt.Sprintf("family %q is already registered", f.ID))
	}
	for _, t := range f.Types {
		if owner, ok := r.byType[t]; ok {
			return store.ET1("family-register", "WS-E-1-D1", "SignalType",
				fmt.Sprintf("signal type %q already routes to family %s", t, owner))
		}
	}
	if r.byID == nil {
		r.byID = map[string]Family{}
		r.byType = map[string]string{}
	}
	r.byID[f.ID] = f
	r.families = append(r.families, f)
	for _, t := range f.Types {
		r.byType[t] = f.ID
	}
	return nil
}

// Families returns the registered families in registration order.
func (r *Registry) Families() []Family {
	return append([]Family(nil), r.families...)
}

// Family returns the family with the given ID.
func (r *Registry) Family(id string) (Family, bool) {
	f, ok := r.byID[id]
	return f, ok
}

// FamilyForType routes a signal type to its owning family. Signal types
// derive from their family (WS-E-SR-D1 §5); a type outside every family is
// unroutable at the contract layer.
func (r *Registry) FamilyForType(signalType string) (Family, bool) {
	id, ok := r.byType[signalType]
	if !ok {
		return Family{}, false
	}
	return r.byID[id], true
}

// adoptedFamilies is the F-1..F-8 adopted set, encoding WS-E-SR-D1 §6
// (amended per RETENTION-DISPOSITION-01 §9) exactly as ratified. The
// matrices are doctrine of record: changes require a reviewable act.
var adoptedFamilies = []Family{
	{
		ID:               "F-1",
		Name:             "Usage",
		Purpose:          "Signals describing utilisation of knowledge by consumers",
		Scope:            "IA-05 descriptive utilisation signals and IA-06 usage observations; reinforcement-as-evidence vocabulary (F5) without a reinforcement counter-surface",
		Ownership:        "Usage emitters (knowledge-consumer surfaces); IA-05 §11.2 — signals describe utilisation, signals do not directly modify Knowledge",
		Permitted:        []OutcomeClass{OutcomeObservational},
		Prohibited:       []OutcomeClass{OutcomeOperational, OutcomeCandidate, OutcomeGoverned},
		DefaultRetention: RetentionAggregated,
		Replay:           GuaranteeSummary,
		Satisfaction:     MechanismAggregate,
		ReplayDetail:     "Usage summaries replay by aggregate; materialised evidence is retained RET-3 by the emitting evidence contract, outside the WS-E-1 family retention declaration",
		Types:            []string{TypeKnowledgeAccessed, TypeKnowledgeUtilised},
	},
	{
		ID:               "F-2",
		Name:             "Interpretation",
		Purpose:          "Signals carrying understanding-runtime progress and outputs (interpretation remains an RS-3..RS-6 word; signals carry, never interpret)",
		Scope:            "Understanding Runtime progress, derived-assertion and dissonance carriage; lossless FA-UNDERSTANDING-EVENT projection",
		Ownership:        "Understanding Runtime (FA-UNDERSTANDING-EVENT carriage); ADDENDUM-05 §2 binding statement",
		Permitted:        []OutcomeClass{OutcomeObservational, OutcomeCandidate},
		Prohibited:       []OutcomeClass{OutcomeOperational, OutcomeGoverned},
		DefaultRetention: RetentionAggregated,
		Replay:           GuaranteeHistorical,
		Satisfaction:     MechanismDerivation,
		ReplayDetail:     "Standing derivation case (WS-E-RT-D2 §2): RT-2 transient signal carriage with HISTORICAL replay via lossless projection from the FA-UNDERSTANDING-EVENT carriage record",
		Types: []string{
			stimulus.SignalUnderstandingStarted, stimulus.SignalUnderstandingCompleted,
			stimulus.SignalUnderstandingFailed,
			TypeDissonanceDetected, TypeDerivedAssertionProduced,
		},
	},
	{
		ID:               "F-3",
		Name:             "Lifecycle",
		Purpose:          "Signals from machinery and record-lifecycle transitions",
		Scope:            "ST-9 closed seven-class machinery plane; SCR-9-2 fail-closed exactly-one resolution; ECOS-LIFECYCLE record materialisation",
		Ownership:        "ST-9 lifecycle machinery (ST-9-1..7, SIG-4)",
		Permitted:        []OutcomeClass{OutcomeGoverned, OutcomeCandidate, OutcomeOperational},
		Required:         []OutcomeClass{OutcomeGoverned, OutcomeCandidate, OutcomeOperational},
		Prohibited:       []OutcomeClass{OutcomeObservational},
		RequirementNote:  "SCR-9-2: every lifecycle stimulus resolves to exactly one of the closed set — a Governed lifecycle record, a Candidate request, or an Operational typed failure; never zero, never more than one",
		DefaultRetention: RetentionAuthoritative,
		RetentionByOutcome: map[OutcomeClass]RetentionClass{
			OutcomeOperational: RetentionHistorical, // typed failures: RT-3
		},
		Replay:       GuaranteeAuthoritative,
		Satisfaction: MechanismPersisted,
		ReplayDetail: "Lifecycle records are RET-4 Authoritative; typed failures persist at RET-3 Historical and replay alongside the records they reference",
		Types:        nil, // ST-9 machinery is SIF-9-1..6-typed; no code-level labels at WS-E-1
		Disclosures: []string{
			"ST-9 lifecycle machinery is SIF-9-1..6-typed; no code-level signal type labels exist at WS-E-1, so family contracts are declared without type routing (WS-E-1 scope: contracts only) — disclosed acceptable difference against the no-orphan-family check",
		},
	},
	{
		ID:               "F-4",
		Name:             "Review",
		Purpose:          "Signals nominating knowledge for review — decay observation, maturity evidence, dissonance, confidence shifts",
		Scope:            "ADR-0136 D1 six-state lifecycle observation; signals feed review candidacy ONLY (ADR-0117 D10, ADR-0118 D7, IA-08 AC9/AC10)",
		Ownership:        "Review and maturity surfaces (ADR-0136 four-family set)",
		Permitted:        []OutcomeClass{OutcomeCandidate, OutcomeObservational},
		Required:         []OutcomeClass{OutcomeCandidate},
		Prohibited:       []OutcomeClass{OutcomeOperational, OutcomeGoverned},
		RequirementNote:  "Every review signal resolves to Review Candidacy (Candidate) or a recorded Observational de-duplication — never unrecorded termination (ADR-0136 D1)",
		DefaultRetention: RetentionAuthoritative,
		RetentionByOutcome: map[OutcomeClass]RetentionClass{
			OutcomeObservational: RetentionAggregated, // observations: RT-2
		},
		Replay:       GuaranteeAuthoritative,
		Satisfaction: MechanismPersisted,
		ReplayDetail: "Candidates persist at RET-4 with full lineage; observational de-duplications replay by RT-2 aggregate",
		Types: []string{
			TypeMaturityEvidenceObserved, TypeEvidenceContradicted, TypeConfidenceShifted,
			TypeRelationshipEstablished, TypeRelationshipChanged, TypeRelationshipDecayed,
			TypeKnowledgeStaleObserved,
		},
	},
	{
		ID:               "F-5",
		Name:             "Runtime",
		Purpose:          "Signals of runtime orchestration, dispatch and handler outcomes",
		Scope:            "Stimulus Surface orchestration: delivery, failure, unrouted escalation (DG-10; ADDENDUM-05 §8; SRP-3/CONC-1 bounded dispatch)",
		Ownership:        "Stimulus Surface runtime (WS-B-4; DG-10 RS-1..RS-16)",
		Permitted:        []OutcomeClass{OutcomeObservational, OutcomeOperational},
		Prohibited:       []OutcomeClass{OutcomeCandidate, OutcomeGoverned},
		RequirementNote:  "Closed space: recording and explicit outcomes only — candidacy and knowledge-plane effects are prohibited (runtime does not govern)",
		DefaultRetention: RetentionHistorical,
		RetentionByOutcome: map[OutcomeClass]RetentionClass{
			OutcomeObservational: RetentionTransient, // traces: RT-1, no replay obligation
		},
		Replay:       GuaranteeHistorical,
		Satisfaction: MechanismPersisted,
		ReplayDetail: "The dispatch ledger (delivery records, failures, dead-letter) is RET-3 Historical and replayable; Observational traces are RET-1 transient with no replay obligation",
		Types:        []string{TypeHandlerDelivered, TypeHandlerFailed, TypeDispatchUnrouted},
	},
	{
		ID:               "F-6",
		Name:             "Governance",
		Purpose:          "Signals observing governance acts (promotion, confidence acts, lifecycle decisions, ratification) as telemetry and candidate inputs — never as governance itself",
		Scope:            "Observation of the governance plane; promotion, confidence and ratification acts observed (DP-DA-C: promotion governed, never automatic)",
		Ownership:        "Governance observation (DP-DA-C; ADR-0136 four-family set; MUT-1..8 untouched)",
		Permitted:        []OutcomeClass{OutcomeObservational, OutcomeGoverned},
		Prohibited:       []OutcomeClass{OutcomeOperational, OutcomeCandidate},
		RequirementNote:  "Governance acts are observed and recorded with an act reference — never executed, never self-candidated, never ranked by the behavioural plane",
		DefaultRetention: RetentionAuthoritative,
		RetentionByOutcome: map[OutcomeClass]RetentionClass{
			OutcomeObservational: RetentionAggregated, // telemetry: RT-2
		},
		Replay:       GuaranteeAuthoritative,
		Satisfaction: MechanismPersisted,
		ReplayDetail: "Governance records are RET-4 Authoritative under the ambiguity rule (ADOPTION-01 §5); act telemetry replays by RT-2 aggregate",
		Types:        []string{TypeGovernanceActObserved, TypeEngramPromotedObserved},
	},
	{
		ID:               "F-7",
		Name:             "Discovery",
		Purpose:          "Telemetry of discovery and visibility admissions",
		Scope:            "DG-09 chain observation (Governance → Visibility → Discovery → Addressing → Retrieval → Interpretation); DP-2=A (confidence never an admission stage); ADR-0131 no admissibility feedback",
		Ownership:        "Discovery telemetry (DG-09; DP-V10; deferred-telemetry stratum F12-FC2)",
		Permitted:        []OutcomeClass{OutcomeObservational},
		Prohibited:       []OutcomeClass{OutcomeOperational, OutcomeCandidate, OutcomeGoverned},
		DefaultRetention: RetentionAggregated,
		Replay:           GuaranteeSummary,
		Satisfaction:     MechanismAggregate,
		ReplayDetail:     "Discovery telemetry replays by aggregate only; no signal ever feeds admissibility (ADR-0131)",
		Types:            []string{TypeDiscoveryAdmissionObserved, TypeVisibilityChangeObserved},
		Disclosures: []string{
			"Discovery telemetry formality is deferred (F12-FC2); the family is contracted ahead of emission (WS-E-SR-D1 §3) — disclosed acceptable difference against realised-code status",
		},
	},
	{
		ID:               "F-8",
		Name:             "Replay",
		Purpose:          "Signals of replay and audit: replay requests, replay outcomes (RO-1..RO-5), audit trails",
		Scope:            "Replay request, completion, outcome assignment and audit trail carriage (DG-10 replay outcomes; G-R1..G-R12 replay guarantees)",
		Ownership:        "Replay and audit (DG-10 RO-1..RO-5; RAT-B4-3-15 order-preserving re-dispatch)",
		Permitted:        []OutcomeClass{OutcomeObservational, OutcomeOperational},
		Prohibited:       []OutcomeClass{OutcomeCandidate, OutcomeGoverned},
		RequirementNote:  "Source discipline — Historical Observation and Replay Observation are never conflated (ADDENDUM-05 §10) — and order preservation (RAT-B4-3-15)",
		DefaultRetention: RetentionHistorical,
		RetentionByOutcome: map[OutcomeClass]RetentionClass{
			OutcomeOperational: RetentionTransient, // replay requests: RT-1 transient carriage
		},
		Replay:       GuaranteeHistorical,
		Satisfaction: MechanismPersisted,
		ReplayDetail: "Replay outcomes and audit trails persist at RET-3 Historical; requests are RET-1 transient — the outcome records, not the requests, bear the guarantee",
		Types: []string{
			stimulus.SignalReplayRequested, stimulus.SignalReplayCompleted,
			TypeReplayOutcomeAssigned, TypeAuditTrailRequested,
		},
	},
}

// sortedFindings orders findings deterministically (AC-E1-10: the
// conformance model is replayable and auditable — identical inputs produce
// identical findings in identical order).
func sortedFindings(findings []Finding) []Finding {
	out := append([]Finding(nil), findings...)
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.sectionOrder() != b.sectionOrder() {
			return a.sectionOrder() < b.sectionOrder()
		}
		if a.kindOrder() != b.kindOrder() {
			return a.kindOrder() < b.kindOrder()
		}
		if a.Subject != b.Subject {
			return a.Subject < b.Subject
		}
		if a.Rule != b.Rule {
			return a.Rule < b.Rule
		}
		return a.Detail < b.Detail
	})
	return out
}
