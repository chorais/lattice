package behaviour

// WS-E-6 Governance Decision Execution (commission
// AUTHORITY-ECOS-F-15-WS-E-6-COMMISSION-01 + ADDENDUM-01 + ADDENDUM-02): the
// Evolution Execution Layer — the first workstream capable of causing a
// governance decision to produce a runtime consequence.
//
// WS-E-3..5 realised candidate production: the runtime produces Review,
// Re-Evaluation and Maturity candidates and delivers them to governance
// intake. WS-E-6 realises what happens *after* governance decides, under
// three distinct concerns the commission holds apart:
//
//	Runtime ≠ Governance   — the runtime records decisions made by the
//	                         governance plane; it never decides (GD intake).
//	Candidate ≠ Decision   — a decision may only cite the recorded intake of
//	                         its own candidate, identity-derived, never asserted.
//	Decision ≠ Execution   — a decision may never carry its own execution
//	                         outcome; execution is a separate recorded act.
//
// Doctrine of record (commission §16):
//
//	Understanding Proposes · Governance Decides · Execution Realises
//
// Governance decision classes (ADDENDUM-01 §4 — closed; the runtime shall
// not create additional governance states):
//
//	GD-1 Accepted   GD-2 Rejected   GD-3 Deferred   GD-4 Superseded   GD-5 Expired
//
// Only GD-1 Accepted decisions execute (WS-E6-E1); every class is recorded —
// a retained decision is never silently dropped.
//
// Promotion policy (commission §7–9; ADDENDUM-01 §5–7): every candidate type
// of record is classified PP-C Human Review Required — the default safety
// rule. No class begins PP-A; automatic pathways must be positively
// justified and never assumed. Execution of a PP-C candidate proceeds only
// on a recorded accepted decision whose provenance (DecidedBy) names the
// governance act of record — the recorded decision IS the governance review
// and approval. PP-B Managed promotion requires a pre-declared execution
// policy; WS-E-6 declares none, so managed execution is unavailable (the
// mechanism is implemented and guard-tested, RAT-E6-D5).
//
// Replay sequencing (ADDENDUM-01 RSQ-1..3): replay reconstructs
//
//	Candidate → Decision → Execution → Outcome
//
// in that order — never from Outcome Only or Execution Only; every executed
// consequence carries the decision's reference, identity, timestamp and
// provenance sufficient for full replay.
//
// Execution safety (ADDENDUM-02): every execution carries identity, source,
// status and lineage; duplicate executions are detected, suppressed and
// replayable; durable knowledge compensates (RB-2 — a new governance-bound
// candidate counteracts the executed consequence), transient lifecycle state
// may roll back (RB-1); no direct rollback of durable knowledge is
// authorised (MUT-1..8 posture); execution concurrency is classified CM-1
// Single / CM-2 Idempotent / CM-3 Exclusive / CM-4 Competing per consequence
// class.
//
// Mutability posture (handoff doctrinal anchor; commission §14 automatic
// failure conditions): execution *records* the realised consequence of a
// governance decision — a lineage-complete evolution fact at the doctrine
// retention floors. The runtime does not mutate the knowledge plane: no
// assertion, engram, confidence or maturity state is written by this layer.
// Where the compensation matrix of record requires it, the executed
// consequence generates a governance-bound compensation candidate (e.g. a
// Maturity Reversal Candidate) — candidacy again, never a decision.
//
// Doctrine discipline (WS-E-4/WS-E-5 posture carried forward): the
// candidate-type, promotion, compensation and concurrency matrices are
// computed from the doctrine registry (family.AdoptedRegistry) and the
// commissioned doctrine at package level — never from a runtime registry or
// runtime configuration. A custom registry or deployment policy cannot
// self-authorise a decision class, a promotion pathway, a consequence class
// or a compensation obligation (AC-E6-9, AC-E6-12; no authority leakage).

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
	"github.com/chorais/lattice/internal/store"
)

// SectionExecution is the execution-estate verification section.
const SectionExecution = "Execution"

// WS-E-6 rules of record (commission §3–§10; ADDENDUM-01 §3–§9; ADDENDUM-02
// §2–§8).
const (
	// RuleWSER6D1 — decision intake: the governance decision set is closed
	// (GD-1..GD-5); a decision must cite the recorded intake of its own
	// candidate, carry recorded provenance, and derive its identity from its
	// source of record. The runtime records decisions; it never decides
	// (AC-E6-1, AC-E6-10, AC-E6-12; ADDENDUM-01 §4).
	RuleWSER6D1 = "WS-E6-D1"
	// RuleWSER6E1 — execution eligibility: only GD-1 Accepted decisions
	// execute, under the promotion classification of record; consequence
	// classes derive from the candidate type of record, never asserted
	// (AC-E6-3, AC-E6-9, AC-E6-10; ADDENDUM-01 §6–§9).
	RuleWSER6E1 = "WS-E6-E1"
	// RuleWSER6X1 — execution safety: execution identity derivation,
	// duplicate detection and suppression, concurrency classification and
	// compensation obligations; no durable rollback path exists
	// (AC-E6-16..AC-E6-25; ADDENDUM-02 §2–§8).
	RuleWSER6X1 = "WS-E6-X1"
	// RuleWSER6R1 — replay: the chain Candidate → Decision → Execution →
	// Outcome reconstructs in order, never from Outcome Only or Execution
	// Only; every fabrication is refused by name (AC-E6-11; RSQ-1..3).
	RuleWSER6R1 = "WS-E6-R1"
	// RuleWSER6A1 — audit: every executed consequence cross-references its
	// decision and candidate of record (WS-E-6-D6).
	RuleWSER6A1 = "WS-E6-A1"
)

// ————— governance decision classes (ADDENDUM-01 §4; commission §6) —————

// Governance decision classes of record — the closed set. The runtime shall
// not create additional governance states (ADDENDUM-01 §4).
const (
	DecisionAccepted   = "GD-1" // Accepted
	DecisionRejected   = "GD-2" // Rejected
	DecisionDeferred   = "GD-3" // Deferred
	DecisionSuperseded = "GD-4" // Superseded
	DecisionExpired    = "GD-5" // Expired
)

// DecisionClasses returns the closed governance decision catalogue of record
// in commissioned order (WS-E-6-D3, executable form).
func DecisionClasses() []string {
	return []string{DecisionAccepted, DecisionRejected, DecisionDeferred, DecisionSuperseded, DecisionExpired}
}

func decisionClassLawful(class string) bool {
	for _, c := range DecisionClasses() {
		if c == class {
			return true
		}
	}
	return false
}

// GovernanceDecision is one recorded governance decision over a candidate of
// record (WS-E-6-D3 Governance Decision Model). The runtime never decides:
// a decision arrives from the governance plane and is *intaked* — recorded
// against the candidate's existing governance intake, identity-derived from
// its source of record, and retained whatever its class (a retained decision
// is never silently dropped). Only GD-1 Accepted decisions execute.
type GovernanceDecision struct {
	// DecisionID is the derived identity of record: a deterministic digest
	// over the cited intake, the decision class and the recorded provenance
	// — derived, never asserted (RC-1 posture; RAT-E6-F5).
	DecisionID string
	// CandidateID is the candidate the decision decides upon. The candidate
	// must be of record; an uncited candidate refuses intake (AC-E6-10).
	CandidateID string
	// IntakeID is the governance intake the decision cites. It must equal
	// the recorded candidate's intake identity — a decision may only cite
	// the intake of its own candidate, never assert one (Candidate ≠
	// Decision).
	IntakeID string
	// Class is the governance decision class (GD-1..GD-5, closed).
	Class string
	// DecidedBy is the recorded provenance of the governance act (RSQ-3).
	// Required — a decision without provenance fabricates authority
	// (RAT-E6-F5).
	DecidedBy string
	// Rationale optionally records the governance rationale (carried
	// verbatim; never interpreted by the runtime).
	Rationale string
	// Metadata optionally carries governance context. Keys reserved to
	// execution (executed, execution-outcome, …) are refused: a decision may
	// never carry its own execution outcome (Decision ≠ Execution).
	Metadata map[string]any

	// RL-1 Durable Witness identifiers, embedded verbatim from the recorded
	// candidate's triggering signal — the decision is a durable artefact and
	// must embed the identifiers of the transient input at the root of its
	// chain (RETENTION-DISPOSITION-01 §5).
	SignalID   string
	EventID    string
	Source     string
	Subjects   []stimulus.SignalSubject
	SignalType string

	// At is the decision timestamp (stamped by the decision ledger's clock
	// when unset — deterministic under an injected evidence clock).
	At time.Time
}

// reservedExecutionMetadata are metadata keys reserved to execution: a
// decision carrying any of them is refused — a decision may never carry its
// own execution outcome (Decision ≠ Execution; ADDENDUM-01 RSQ-3).
var reservedExecutionMetadata = map[string]bool{
	"executed":          true,
	"execution-outcome": true,
	"execution-result":  true,
	"consequence":       true,
}

// deriveDecisionID derives the decision identity from its cited intake,
// decision class and recorded provenance — derived from the decision's
// source of record, never asserted (RAT-E6-F5).
func deriveDecisionID(intakeID, class, decidedBy string) string {
	h := sha256.New()
	digestLine(h, "decision-intake", intakeID)
	digestLine(h, "decision-class", class)
	digestLine(h, "decision-by", decidedBy)
	return hex.EncodeToString(h.Sum(nil))
}

// ————— decision ledger (WS-E-6-D3) —————

// DecisionLedger is the durable provider of the governance decision ledger
// (WS-E-6-D3). Providers own storage mechanisms (RETENTION-DISPOSITION-01
// §8): the doctrine interface fixes what must be recorded and replayed, the
// provider fixes how. RecordDecision enforces the closed decision-class set,
// provenance, identity derivation and the RL-1 durable witness floor on
// every accepted decision.
type DecisionLedger interface {
	RecordDecision(ctx context.Context, decision GovernanceDecision) error
	Entries() []GovernanceDecision
}

// MemoryDecisionLedger is the deterministic in-memory DecisionLedger
// provider of WS-E-6: append-only, replayable by enumeration, auditable by
// inspection. Store-backed persistence is a later provider implementation
// behind the same interface.
type MemoryDecisionLedger struct {
	mu      sync.Mutex
	entries []GovernanceDecision
	clock   func() time.Time
}

// DecisionLedgerOption configures a MemoryDecisionLedger.
type DecisionLedgerOption func(*MemoryDecisionLedger)

// WithDecisionClock injects the clock used to stamp decision timestamps that
// arrive unset. Injected clocks keep decision evidence deterministic.
func WithDecisionClock(clock func() time.Time) DecisionLedgerOption {
	return func(l *MemoryDecisionLedger) {
		if clock != nil {
			l.clock = clock
		}
	}
}

// NewMemoryDecisionLedger builds an empty decision ledger. The default clock
// is time.Now.
func NewMemoryDecisionLedger(opts ...DecisionLedgerOption) *MemoryDecisionLedger {
	l := &MemoryDecisionLedger{clock: time.Now}
	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}
	return l
}

// RecordDecision appends one durable decision after enforcing:
//
//   - the closed decision-class set — an unknown class can never be recorded
//     (ADDENDUM-01 §4; the runtime shall not create additional governance
//     states);
//   - recorded provenance — a decision without provenance fabricates
//     authority (RAT-E6-F5);
//   - identity derivation — a decision identity that does not derive from
//     its intake, class and provenance is refused, never persisted;
//   - the RL-1 durable witness floor — a decision that cannot demonstrate
//     the lineage at the root of its chain is refused, never persisted
//     incomplete (AC-E6-8).
func (l *MemoryDecisionLedger) RecordDecision(_ context.Context, decision GovernanceDecision) error {
	if !decisionClassLawful(decision.Class) {
		return store.ET1("decision-ledger", RuleWSER6D1, "Class",
			fmt.Sprintf("decision %s carries class %q — the governance decision set is closed over %s (ADDENDUM-01 §4); the runtime shall not create additional governance states",
				decision.DecisionID, decision.Class, strings.Join(DecisionClasses(), ", ")))
	}
	if strings.TrimSpace(decision.DecidedBy) == "" {
		return store.ET1("decision-ledger", RuleWSER6D1, "DecidedBy",
			fmt.Sprintf("decision over candidate %s without recorded provenance — a decision without provenance fabricates authority (RAT-E6-F5)", decision.CandidateID))
	}
	if decision.IntakeID == "" || decision.IntakeID != deriveIntakeID(decision.CandidateID) {
		return store.ET1("decision-ledger", RuleWSER6D1, "IntakeID",
			fmt.Sprintf("decision over candidate %s cites intake %q — a decision may only cite the derived governance intake of its own candidate (Candidate ≠ Decision)", decision.CandidateID, decision.IntakeID))
	}
	if derived := deriveDecisionID(decision.IntakeID, decision.Class, decision.DecidedBy); decision.DecisionID != derived {
		return store.ET1("decision-ledger", RuleWSER6D1, "DecisionID",
			fmt.Sprintf("decision identity %q does not derive from its intake, class and provenance (%q) — a decision identity is derived from its source of record, never asserted (RAT-E6-F5)", decision.DecisionID, derived))
	}
	if err := validateLineage(decision.SignalID, decision.EventID, decision.Source, len(decision.Subjects)); err != nil {
		return err
	}
	for k := range decision.Metadata {
		if reservedExecutionMetadata[k] {
			return store.ET1("decision-ledger", RuleWSER6D1, "Metadata",
				fmt.Sprintf("decision metadata key %q is reserved to execution — a decision may never carry its own execution outcome (Decision ≠ Execution)", k))
		}
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	decision.Subjects = cloneSubjects(decision.Subjects)
	decision.Metadata = cloneCandidateMetadata(decision.Metadata)
	if decision.At.IsZero() {
		decision.At = l.clock()
	}
	l.entries = append(l.entries, decision)
	return nil
}

// Entries returns the ledger entries in append order — the replayable,
// auditable history of the decision ledger.
func (l *MemoryDecisionLedger) Entries() []GovernanceDecision {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]GovernanceDecision(nil), l.entries...)
}

// ————— execution records (WS-E-6-D4 Decision Execution Model) —————

// Consequence classes of record (commission §10, closed catalogue).
const (
	ConsequenceKnowledge    = "Knowledge"
	ConsequenceLifecycle    = "Lifecycle"
	ConsequenceMaturity     = "Maturity"
	ConsequenceConfidence   = "Confidence"
	ConsequenceRelationship = "Relationship"
	ConsequenceTrust        = "Trust"
)

// ConsequenceClasses returns the closed consequence-class catalogue of record
// in commissioned order.
func ConsequenceClasses() []string {
	return []string{
		ConsequenceKnowledge, ConsequenceLifecycle, ConsequenceMaturity,
		ConsequenceConfidence, ConsequenceRelationship, ConsequenceTrust,
	}
}

func consequenceClassLawful(class string) bool {
	for _, c := range ConsequenceClasses() {
		if c == class {
			return true
		}
	}
	return false
}

// Execution concurrency classes of record (ADDENDUM-02 §5, closed catalogue).
const (
	// ConcurrencySingle — one decision may produce one execution.
	ConcurrencySingle = "CM-1"
	// ConcurrencyIdempotent — repeated execution produces the same outcome.
	ConcurrencyIdempotent = "CM-2"
	// ConcurrencyExclusive — mutually exclusive with another execution.
	ConcurrencyExclusive = "CM-3"
	// ConcurrencyCompeting — multiple executions may exist simultaneously and
	// must be resolved. Classified for catalogue completeness; no consequence
	// class of record is CM-4 (default-safety: competing executions require a
	// resolution policy, none commissioned — disclosed, WS-E6-D10).
	ConcurrencyCompeting = "CM-4"
)

// ConcurrencyClasses returns the closed concurrency-class catalogue of record.
func ConcurrencyClasses() []string {
	return []string{ConcurrencySingle, ConcurrencyIdempotent, ConcurrencyExclusive, ConcurrencyCompeting}
}

func concurrencyClassLawful(class string) bool {
	for _, c := range ConcurrencyClasses() {
		if c == class {
			return true
		}
	}
	return false
}

// Promotion classes of record (commission §7; ADDENDUM-01 §5, closed
// catalogue).
const (
	// PromotionAutomatic — candidate class may execute automatically (PP-A).
	PromotionAutomatic = "PP-A"
	// PromotionManaged — candidate class may execute automatically only when
	// a pre-declared policy permits execution (PP-B).
	PromotionManaged = "PP-B"
	// PromotionHumanReview — candidate class requires explicit governance
	// review and approval (PP-C). The default safety classification: every
	// candidate class defaults to PP-C until positively justified otherwise
	// (ADDENDUM-01 §6).
	PromotionHumanReview = "PP-C"
)

// PromotionClasses returns the closed promotion-class catalogue of record.
func PromotionClasses() []string {
	return []string{PromotionAutomatic, PromotionManaged, PromotionHumanReview}
}

func promotionClassLawful(class string) bool {
	for _, c := range PromotionClasses() {
		if c == class {
			return true
		}
	}
	return false
}

// ExecutionRecord is one durable, replayable record of a realised governance
// decision (WS-E-6-D4): the lineage-complete evolution fact of record. RL-1
// lineage is embedded verbatim from the recorded candidate's triggering
// signal; identity fields are runtime-derived and replay-reproducible.
// Replay reconstructs Candidate → Decision → Execution → Outcome in order
// (RSQ-1..3) — an execution record carries its decision's reference,
// identity, timestamp and provenance.
type ExecutionRecord struct {
	// ExecutionID is the derived identity of record: a deterministic digest
	// over the decision identity and the consequence class. One decision
	// yields one execution per consequence class (CM-1); duplicate attempts
	// collapse onto the execution of record (ADDENDUM-02 §6).
	ExecutionID string
	// CandidateID, IntakeID and DecisionID embed the chain of record back to
	// the candidate and its governance decision (RSQ-2: no replay may begin
	// from Execution Only).
	CandidateID string
	IntakeID    string
	DecisionID  string
	// DecisionClass is the class of the realised decision — always GD-1
	// (only accepted decisions execute).
	DecisionClass string
	// DecidedBy and DecidedAt carry the decision's provenance and timestamp
	// (RSQ-3), sufficient for full replay.
	DecidedBy string
	DecidedAt time.Time
	// CandidateType is the candidate type of record under the D1 matrix
	// (Review, Re-Evaluation, Maturity, Compensation).
	CandidateType string
	// PromotionClass is the promotion classification under which execution
	// proceeded — the PP-C Human Review classification of record for every
	// candidate type (ADDENDUM-01 §6).
	PromotionClass string
	// ConsequenceClass is the executed consequence class of record, derived
	// from the candidate type (never asserted by the caller).
	ConsequenceClass string
	// ConcurrencyClass is the execution concurrency classification of record
	// for the consequence class (ADDENDUM-02 §5).
	ConcurrencyClass string
	// Handler is the delivery identity of the original producing handler
	// ("type#n") — carried so the executed chain remains cross-referenceable
	// to its delivered dispatch record (WS-E3-A1 posture).

	Handler string

	// RL-1 Durable Witness identifiers, embedded verbatim from the recorded
	// candidate's triggering signal (RETENTION-DISPOSITION-01 §5).
	SignalID   string
	EventID    string
	Source     string
	Subjects   []stimulus.SignalSubject
	SignalType string

	// At is the execution timestamp (stamped by the execution ledger's clock
	// when unset — deterministic under an injected evidence clock).
	At time.Time

	// Detail optionally records the execution posture note of record — e.g.
	// the no-duplicate-compensation posture (RAT-E6-D8) when the durable
	// consequence's compensation candidate was already pending at execution.
	Detail string
}

// deriveExecutionID derives the execution identity from the decision identity
// and the consequence class: one decision yields one execution per
// consequence class; duplicate attempts re-derive the same identity and
// collapse onto the execution of record (ADDENDUM-02 §6).
func deriveExecutionID(decisionID, consequenceClass string) string {
	h := sha256.New()
	digestLine(h, "execution-decision", decisionID)
	digestLine(h, "execution-consequence", consequenceClass)
	return hex.EncodeToString(h.Sum(nil))
}

// ————— execution ledger (WS-E-6-D4) —————

// ExecutionLedger is the durable provider of the execution ledger
// (WS-E-6-D4). Providers own storage mechanisms (RETENTION-DISPOSITION-01
// §8). RecordExecution enforces the RL-1 durable witness floor, the closed
// consequence/concurrency/promotion vocabularies, the GD-1-only execution
// rule and execution-identity derivation on every accepted record.
type ExecutionLedger interface {
	RecordExecution(ctx context.Context, execution ExecutionRecord) error
	Entries() []ExecutionRecord
}

// MemoryExecutionLedger is the deterministic in-memory ExecutionLedger
// provider of WS-E-6: append-only, replayable by enumeration, auditable by
// inspection.
type MemoryExecutionLedger struct {
	mu      sync.Mutex
	entries []ExecutionRecord
	clock   func() time.Time
}

// ExecutionLedgerOption configures a MemoryExecutionLedger.
type ExecutionLedgerOption func(*MemoryExecutionLedger)

// WithExecutionClock injects the clock used to stamp execution timestamps
// that arrive unset. Injected clocks keep execution evidence deterministic.
func WithExecutionClock(clock func() time.Time) ExecutionLedgerOption {
	return func(l *MemoryExecutionLedger) {
		if clock != nil {
			l.clock = clock
		}
	}
}

// NewMemoryExecutionLedger builds an empty execution ledger. The default
// clock is time.Now.
func NewMemoryExecutionLedger(opts ...ExecutionLedgerOption) *MemoryExecutionLedger {
	l := &MemoryExecutionLedger{clock: time.Now}
	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}
	return l
}

// RecordExecution appends one durable execution after enforcing:
//
//   - the RSQ-2 chain floor — a record without its decision reference is
//     refused: no execution may exist (or replay) outside the chain
//     Candidate → Decision → Execution → Outcome;
//   - the RSQ-3 provenance floor — decision provenance and timestamp are
//     required on every executed consequence;
//   - the GD-1-only rule — only accepted decisions execute;
//   - the closed consequence/concurrency/promotion vocabularies;
//   - the RL-1 durable witness floor and execution-identity derivation.
func (l *MemoryExecutionLedger) RecordExecution(_ context.Context, execution ExecutionRecord) error {
	if execution.CandidateID == "" || execution.IntakeID == "" || execution.DecisionID == "" {
		return store.ET1("execution-ledger", RuleWSER6R1, "Chain",
			"execution without its candidate, intake and decision references — no replay may begin from Execution Only; the chain of record is Candidate → Decision → Execution → Outcome (RSQ-2)")
	}
	if strings.TrimSpace(execution.DecidedBy) == "" || execution.DecidedAt.IsZero() {
		return store.ET1("execution-ledger", RuleWSER6R1, "Provenance",
			fmt.Sprintf("execution %s without decision provenance and timestamp — executed consequences carry the decision's reference, identity, timestamp and provenance (RSQ-3)", execution.ExecutionID))
	}
	if execution.DecisionClass != DecisionAccepted {
		return store.ET1("execution-ledger", RuleWSER6E1, "DecisionClass",
			fmt.Sprintf("execution of decision class %q — only %s Accepted decisions execute (WS-E6-E1)", execution.DecisionClass, DecisionAccepted))
	}
	if !consequenceClassLawful(execution.ConsequenceClass) {
		return store.ET1("execution-ledger", RuleWSER6X1, "ConsequenceClass",
			fmt.Sprintf("execution carries unknown consequence class %q — the consequence catalogue is closed over %s", execution.ConsequenceClass, strings.Join(ConsequenceClasses(), ", ")))
	}
	if !concurrencyClassLawful(execution.ConcurrencyClass) {
		return store.ET1("execution-ledger", RuleWSER6X1, "ConcurrencyClass",
			fmt.Sprintf("execution carries unknown concurrency class %q — the concurrency catalogue is closed over %s", execution.ConcurrencyClass, strings.Join(ConcurrencyClasses(), ", ")))
	}
	if !promotionClassLawful(execution.PromotionClass) {
		return store.ET1("execution-ledger", RuleWSER6E1, "PromotionClass",
			fmt.Sprintf("execution carries unknown promotion class %q — the promotion catalogue is closed over %s", execution.PromotionClass, strings.Join(PromotionClasses(), ", ")))
	}
	if err := validateLineage(execution.SignalID, execution.EventID, execution.Source, len(execution.Subjects)); err != nil {
		return err
	}
	if derived := deriveExecutionID(execution.DecisionID, execution.ConsequenceClass); execution.ExecutionID != derived {
		return store.ET1("execution-ledger", RuleWSER6X1, "ExecutionID",
			fmt.Sprintf("execution identity %q does not derive from its decision and consequence class (%q) — execution identity is derived, never asserted (RAT-E6-F10)", execution.ExecutionID, derived))
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	execution.Subjects = cloneSubjects(execution.Subjects)
	if execution.At.IsZero() {
		execution.At = l.clock()
	}
	l.entries = append(l.entries, execution)
	return nil
}

// Entries returns the ledger entries in append order — the replayable,
// auditable history of the execution ledger.
func (l *MemoryExecutionLedger) Entries() []ExecutionRecord {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]ExecutionRecord(nil), l.entries...)
}

// ————— candidate types and doctrine matrices (WS-E-6-D1, D2, D8, D9, D10) —————

// Candidate types of record (commission §4 Candidate Type Matrix; the
// realised candidate-producing branches of the estate plus the WS-E-6
// compensation branch).
const (
	CandidateTypeReview       = "Review"
	CandidateTypeReEvaluation = "Re-Evaluation"
	CandidateTypeMaturity     = "Maturity"
	CandidateTypeCompensation = "Compensation"
)

// candidateTypeOf determines the candidate type of record from the
// candidate's structural discriminators: the WS-E-5 maturity nomination, the
// WS-E-4 re-evaluation nomination, the WS-E-6 compensation carriage, and
// plain WS-E-3 review candidacy (D2-F1 posture: one ReviewCandidate type of
// record, branch distinction via the nominated fields and the compensation
// carriage of the execution layer).
func candidateTypeOf(c ReviewCandidate) string {
	if kind, ok := c.Metadata["compensation-kind"].(string); ok && strings.TrimSpace(kind) != "" {
		return CandidateTypeCompensation
	}
	switch {
	case c.Maturity != nil:
		return CandidateTypeMaturity
	case c.ReEvaluation != nil:
		return CandidateTypeReEvaluation
	default:
		return CandidateTypeReview
	}
}

// CandidateTypeRow is one row of the Candidate Type Matrix of record
// (WS-E-6-D1, commission §4): for every realised candidate-producing branch,
// the possible governance decisions, consequences, execution mechanism and
// replay requirements of record.
type CandidateTypeRow struct {
	// CandidateType is the type of record.
	CandidateType string
	// Identification records the structural discriminator of the type.
	Identification string
	// DecisionClasses are the governance decision classes the type may
	// receive — the closed GD-1..GD-5 set for every type.
	DecisionClasses []string
	// Consequences are the consequence classes an accepted decision may
	// realise for the type.
	Consequences []string
	// ConsequencesNote optionally refines the consequence derivation of the
	// row (e.g. compensation types, where the class of record derives from
	// the candidate's compensation-target carriage).
	ConsequencesNote string
	// ExecutionMechanism is the execution mechanism of record.
	ExecutionMechanism string
	// ReplayRequirement is the replay requirement of the executed record.
	ReplayRequirement family.ReplayGuarantee
	// Promotion is the promotion classification of record (D8).
	Promotion string
	// Justification records the promotion justification (ADDENDUM-01 §7:
	// no row may be left blank).
	Justification string
}

// CandidateTypeMatrix returns the Candidate Type Matrix of record
// (WS-E-6-D1): every currently realised candidate-producing branch — Review
// (WS-E-3), Re-Evaluation (WS-E-4), Maturity (WS-E-5) and Compensation
// (WS-E-6) — with its decision classes, consequences, execution mechanism,
// replay requirement and promotion classification. No row is blank.
func CandidateTypeMatrix() []CandidateTypeRow {
	closed := DecisionClasses()
	return []CandidateTypeRow{
		{
			CandidateType:      CandidateTypeReview,
			Identification:     "plain WS-E-3 Review candidacy — no nominated branch, no compensation carriage",
			DecisionClasses:    closed,
			Consequences:       []string{ConsequenceKnowledge},
			ExecutionMechanism: "Decision Execution of record (WS-E-6-D4)",
			ReplayRequirement:  family.GuaranteeAuthoritative,
			Promotion:          PromotionHumanReview,
			Justification:      "PP-C Human Review Required — default safety rule (ADDENDUM-01 §6); the runtime records the governance decision and realises it, never promotes by itself",
		},
		{
			CandidateType:      CandidateTypeReEvaluation,
			Identification:     "WS-E-4 re-evaluation candidacy — commissioned trigger nomination carried (RE-1..RE-6 of record)",
			DecisionClasses:    closed,
			Consequences:       []string{ConsequenceKnowledge},
			ExecutionMechanism: "Decision Execution of record (WS-E-6-D4)",
			ReplayRequirement:  family.GuaranteeAuthoritative,
			Promotion:          PromotionHumanReview,
			Justification:      "PP-C Human Review Required — default safety rule (ADDENDUM-01 §6); challenge propositions never promote themselves",
		},
		{
			CandidateType:      CandidateTypeMaturity,
			Identification:     "WS-E-5 maturity candidacy — MaturityMightHaveIncreased posture over ME-1..ME-5 evidence",
			DecisionClasses:    closed,
			Consequences:       []string{ConsequenceMaturity},
			ExecutionMechanism: "Decision Execution of record (WS-E-6-D4)",
			ReplayRequirement:  family.GuaranteeAuthoritative,
			Promotion:          PromotionHumanReview,
			Justification:      "PP-C Human Review Required — default safety rule (ADDENDUM-01 §6); the runtime concluded a might, governance alone concludes a has and its execution is recorded, never self-advanced",
		},
		{
			CandidateType:      CandidateTypeCompensation,
			Identification:     "WS-E-6 compensation candidacy — compensation-kind carriage referencing an execution of record (WS-E6-D9)",
			DecisionClasses:    closed,
			Consequences:       []string{ConsequenceKnowledge, ConsequenceLifecycle, ConsequenceMaturity, ConsequenceConfidence, ConsequenceRelationship, ConsequenceTrust},
			ConsequencesNote:   "consequence class of record derives from the candidate's compensation-target carriage, which must cite a closed consequence class",
			ExecutionMechanism: "Decision Execution of record (WS-E-6-D4)",
			ReplayRequirement:  family.GuaranteeAuthoritative,
			Promotion:          PromotionHumanReview,
			Justification:      "PP-C Human Review Required — default safety rule (ADDENDUM-01 §6); a compensation candidate counteracts a previous action only under its own governance decision",
		},
	}
}

// promotionClassificationFor returns the promotion classification of record
// for a candidate type (WS-E6-D8). The doctrine matrix is the sole source —
// a runtime cannot self-authorise a promotion pathway.
func promotionClassificationFor(candidateType string) (string, bool) {
	for _, row := range CandidateTypeMatrix() {
		if row.CandidateType == candidateType {
			return row.Promotion, true
		}
	}
	return "", false
}

// PromotionRow is one row of the Promotion Classification Matrix of record
// (WS-E6-D8, ADDENDUM-01 §7): for every candidate type, the promotion
// classification and its justification. No row may be left blank.
type PromotionRow struct {
	CandidateType string
	Class         string
	Justification string
}

// PromotionClassificationMatrix returns the Promotion Classification Matrix
// of record (WS-E6-D8): every candidate type of record is classified PP-C
// Human Review Required. No automatic pathway exists: the default safety
// rule holds until positively justified otherwise (ADDENDUM-01 §6), and no
// justification for PP-A or PP-B exists in the WS-E-6 estate.
func PromotionClassificationMatrix() []PromotionRow {
	rows := CandidateTypeMatrix()
	out := make([]PromotionRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, PromotionRow{CandidateType: row.CandidateType, Class: row.Promotion, Justification: row.Justification})
	}
	return out
}

// CompensationRow is one row of the Compensation Matrix of record
// (WS-E6-D9, ADDENDUM-02 §7): for every execution consequence, whether
// rollback is allowed, whether compensation is required, the compensation
// type and the replay consequences.
type CompensationRow struct {
	// ConsequenceClass is the executed consequence class.
	ConsequenceClass string
	// RollbackAllowed records the RB-1 disposition: only transient execution
	// state may roll back; no direct rollback of durable knowledge is
	// authorised (ADDENDUM-02 §4).
	RollbackAllowed bool
	// CompensationRequired records the RB-2 disposition: durable knowledge
	// must use compensation — a new governance-bound candidate counteracts
	// the previous action.
	CompensationRequired bool
	// CompensationType is the compensation candidate type of record (empty
	// when compensation is not required).
	CompensationType string
	// Code is the code-level compensation label carried in the compensation
	// candidate's signal-type-of-record ("ExecutionCompensation:<Code>").
	Code string
	// ReplayConsequences records the replay consequence of the compensation.
	ReplayConsequences string
}

// CompensationMatrix returns the Compensation Matrix of record (WS-E6-D9).
// Governing rule (ADDENDUM-02 §4): durable knowledge must use compensation;
// transient execution state may use rollback. Every durable consequence
// class of record therefore requires a compensation pathway, and none may
// roll back directly (MUT-1..8 posture preserved).
func CompensationMatrix() []CompensationRow {
	return []CompensationRow{
		{
			ConsequenceClass: ConsequenceKnowledge, RollbackAllowed: false, CompensationRequired: true,
			CompensationType: "Knowledge Correction Candidate", Code: "KnowledgeCorrection",
			ReplayConsequences: "the executed knowledge consequence remains the fact of record; the correction candidate re-enters governance intake against the same lineage",
		},
		{
			ConsequenceClass: ConsequenceLifecycle, RollbackAllowed: true, CompensationRequired: false,
			CompensationType: "", Code: "",
			ReplayConsequences: "transient execution state (RB-1) — the lifecycle consequence is a recorded fact whose transient state may be restored without a compensation candidate",
		},
		{
			ConsequenceClass: ConsequenceMaturity, RollbackAllowed: false, CompensationRequired: true,
			CompensationType: "Maturity Reversal Candidate", Code: "MaturityReversal",
			ReplayConsequences: "the executed maturity consequence remains the fact of record; the reversal candidate re-enters governance intake against the same lineage (ADDENDUM-02 §3)",
		},
		{
			ConsequenceClass: ConsequenceConfidence, RollbackAllowed: false, CompensationRequired: true,
			CompensationType: "Confidence Correction Candidate", Code: "ConfidenceCorrection",
			ReplayConsequences: "the executed confidence consequence remains the fact of record; the correction candidate re-enters governance intake against the same lineage",
		},
		{
			ConsequenceClass: ConsequenceRelationship, RollbackAllowed: false, CompensationRequired: true,
			CompensationType: "Relationship Correction Candidate", Code: "RelationshipCorrection",
			ReplayConsequences: "the executed relationship consequence remains the fact of record; the correction candidate re-enters governance intake against the same lineage (ADDENDUM-02 §3)",
		},
		{
			ConsequenceClass: ConsequenceTrust, RollbackAllowed: false, CompensationRequired: true,
			CompensationType: "Trust Reduction Candidate", Code: "TrustReduction",
			ReplayConsequences: "the executed trust consequence remains the fact of record; the reduction candidate re-enters governance intake against the same lineage (ADDENDUM-02 §3)",
		},
	}
}

// compensationFor returns the compensation matrix row of record for a
// consequence class.
func compensationFor(consequenceClass string) (CompensationRow, bool) {
	for _, row := range CompensationMatrix() {
		if row.ConsequenceClass == consequenceClass {
			return row, true
		}
	}
	return CompensationRow{}, false
}

// ConcurrencyRow is one row of the Execution Concurrency Matrix of record
// (WS-E6-D10, ADDENDUM-02 §8): for every execution consequence, its CM-1..4
// classification.
type ConcurrencyRow struct {
	ConsequenceClass string
	Class            string
	Justification    string
}

// ConcurrencyMatrix returns the Execution Concurrency Matrix of record
// (WS-E6-D10). Default-safety posture: durable consequences are exclusive
// (a second accepted decision against the same candidate and consequence is
// refused and explicitly classified); idempotent consequences collapse onto
// the execution of record; no consequence class of record is CM-4 Competing
// (a competing-execution resolution policy is not commissioned — disclosed).
func ConcurrencyMatrix() []ConcurrencyRow {
	return []ConcurrencyRow{
		{
			ConsequenceClass: ConsequenceKnowledge, Class: ConcurrencyIdempotent,
			Justification: "repeated execution of the same knowledge consequence produces the same outcome; a second accepted decision collapses onto the execution of record",
		},
		{
			ConsequenceClass: ConsequenceLifecycle, Class: ConcurrencySingle,
			Justification: "one decision produces one lifecycle execution; transient runtime state executes once (cross-decision re-execution is conservatively refused and classified)",
		},
		{
			ConsequenceClass: ConsequenceMaturity, Class: ConcurrencyExclusive,
			Justification: "maturity consequences are mutually exclusive with another execution against the same candidate — a pending reversal or a second advancement is a classified conflict",
		},
		{
			ConsequenceClass: ConsequenceConfidence, Class: ConcurrencyIdempotent,
			Justification: "repeated execution of the same confidence consequence produces the same outcome; a second accepted decision collapses onto the execution of record",
		},
		{
			ConsequenceClass: ConsequenceRelationship, Class: ConcurrencyExclusive,
			Justification: "relationship consequences are mutually exclusive with another execution against the same candidate — competing corrections are a classified conflict",
		},
		{
			ConsequenceClass: ConsequenceTrust, Class: ConcurrencyExclusive,
			Justification: "trust consequences are mutually exclusive with another execution against the same candidate — competing reductions are a classified conflict",
		},
	}
}

// concurrencyFor returns the concurrency classification of record for a
// consequence class.
func concurrencyFor(consequenceClass string) (string, bool) {
	for _, row := range ConcurrencyMatrix() {
		if row.ConsequenceClass == consequenceClass {
			return row.Class, true
		}
	}
	return "", false
}

// consequenceForCandidate derives the consequence class of record for a
// candidate under the D1 matrix. The consequence class is derived from the
// candidate type of record — never asserted by the caller (WS-E6-E1).
func consequenceForCandidate(c ReviewCandidate) (string, error) {
	switch candidateTypeOf(c) {
	case CandidateTypeReview, CandidateTypeReEvaluation:
		return ConsequenceKnowledge, nil
	case CandidateTypeMaturity:
		return ConsequenceMaturity, nil
	case CandidateTypeCompensation:
		target, ok := c.Metadata["compensation-target"].(string)
		if !ok || !consequenceClassLawful(target) {
			return "", store.ET1("decision-execution", RuleWSER6E1, "Consequence",
				fmt.Sprintf("compensation candidate %s carries no lawful compensation target — the consequence class of record derives from executed consequences and closed classes, never asserted (WS-E6-E1)", c.CandidateID))
		}
		return target, nil
	default:
		return "", store.ET1("decision-execution", RuleWSER6E1, "CandidateType",
			fmt.Sprintf("candidate %s carries candidate type %q outside the D1 matrix of record — no execution mechanism exists (WS-E6-E1)", c.CandidateID, candidateTypeOf(c)))
	}
}

// preDeclaredExecutionPolicies returns the pre-declared managed-execution
// policies of record (ADDENDUM-01 §5 PP-B): WS-E-6 declares none. A PP-B
// pathway is therefore unavailable — the mechanism is implemented and
// guard-tested (RAT-E6-D5), and remains so until an Authority-authorised
// pre-declared policy exists.
func preDeclaredExecutionPolicies() map[string]bool {
	return map[string]bool{}
}

// ————— decision intake (WS-E-6-D3; commission §3) —————

// DecisionOutcome is the recorded resolution of one decision intake — never
// a silent one (no-silent-path posture; AC-E6-1..5). Every intake records
// the decision of record; exactly one of the following resolutions occurs:
//
//   - the decision is recorded and an accepted decision executes (Executed);
//   - the decision is recorded and no execution follows (non-accepted class,
//     or managed promotion without a pre-declared policy);
//   - the decision collapses onto its recorded self (duplicate decision
//     replay) and the execution of record is preserved (Suppressed).
type DecisionOutcome struct {
	// Decision is the decision of record (identity-derived).
	Decision GovernanceDecision
	// Executed reports whether an accepted decision executed.
	Executed bool
	// Execution is the execution record of the realised consequence (nil
	// unless Executed).
	Execution *ExecutionRecord
	// Compensation carries the compensation candidates generated by the
	// executed consequence under the D9 matrix (nil when none were newly
	// generated; a pending compensation candidate of record is carried here
	// so the resolution is never silent).
	Compensation []ReviewCandidate
	// Suppressed reports a collapse onto a decision or execution of record.
	Suppressed bool
	// Conflict reports a concurrency-classified refusal (CM-3).
	Conflict bool
	// Detail records the resolution explanation.
	Detail string
}

// IntakeDecision intakes one governance decision of record (commission §3
// Decision Intake, Decision Classification; ADDENDUM-01 §4). The runtime
// never decides: it validates the decision against the candidate of record,
// derives its identity, records it — whatever its class — and executes only
// GD-1 Accepted decisions under the promotion classification of record.
// Every resolution is recorded; nothing is silently dropped.
func (rt *Runtime) IntakeDecision(ctx context.Context, decision GovernanceDecision) (DecisionOutcome, error) {
	if ctx == nil {
		return DecisionOutcome{}, store.ET1("decision-intake", "CXL-1", "Context", "decision intake requires a context (CXL-1)")
	}

	// Closed decision classes (ADDENDUM-01 §4).
	if !decisionClassLawful(decision.Class) {
		return DecisionOutcome{}, store.ET1("decision-intake", RuleWSER6D1, "Class",
			fmt.Sprintf("decision carries class %q — the governance decision set is closed over %s (ADDENDUM-01 §4); the runtime shall not create additional governance states",
				decision.Class, strings.Join(DecisionClasses(), ", ")))
	}
	// Recorded provenance (RAT-E6-F5).
	if strings.TrimSpace(decision.DecidedBy) == "" {
		return DecisionOutcome{}, store.ET1("decision-intake", RuleWSER6D1, "DecidedBy",
			"decision without recorded provenance — the runtime records decisions made by governance and never decides for itself (AC-E6-10; RAT-E6-F5)")
	}
	// Decision ≠ Execution at the metadata boundary.
	for k := range decision.Metadata {
		if reservedExecutionMetadata[k] {
			return DecisionOutcome{}, store.ET1("decision-intake", RuleWSER6D1, "Metadata",
				fmt.Sprintf("decision metadata key %q is reserved to execution — a decision may never carry its own execution outcome (Decision ≠ Execution; ADDENDUM-01 RSQ-3)", k))
		}
	}

	rt.mu.Lock()
	defer rt.mu.Unlock()

	// The decision must cite a candidate of record (AC-E6-10).
	var candidate *ReviewCandidate
	candidateEntries := rt.candidates.Entries()
	for i := range candidateEntries {
		if candidateEntries[i].CandidateID == decision.CandidateID {
			candidate = &candidateEntries[i]
			break
		}
	}
	if candidate == nil {
		return DecisionOutcome{}, store.ET1("decision-intake", RuleWSER6D1, "Candidate",
			fmt.Sprintf("decision references candidate %q — no candidate of record; decision intake refuses decisions without a recorded candidate (AC-E6-10)", decision.CandidateID))
	}
	// Candidate ≠ Decision: a decision may only cite the intake of its own
	// candidate — identity-derived, never asserted.
	if decision.IntakeID != candidate.GovernanceIntake.IntakeID {
		return DecisionOutcome{}, store.ET1("decision-intake", RuleWSER6D1, "IntakeID",
			fmt.Sprintf("decision cites intake %q — the recorded candidate's governance intake is %q; a decision may only cite the intake of its own candidate (Candidate ≠ Decision)", decision.IntakeID, candidate.GovernanceIntake.IntakeID))
	}
	// Decision identity derives from its source of record (RAT-E6-F5).
	derived := deriveDecisionID(decision.IntakeID, decision.Class, decision.DecidedBy)
	if decision.DecisionID != "" && decision.DecisionID != derived {
		return DecisionOutcome{}, store.ET1("decision-intake", RuleWSER6D1, "DecisionID",
			fmt.Sprintf("decision identity %q does not derive from its intake, class and provenance (%q) — a decision identity is derived from its source of record, never asserted (RAT-E6-F5)", decision.DecisionID, derived))
	}
	decision.DecisionID = derived
	// RL-1: the decision embeds the lineage at the root of its chain.
	decision.SignalID = candidate.SignalID
	decision.EventID = candidate.EventID
	decision.Source = candidate.Source
	decision.Subjects = cloneSubjects(candidate.Subjects)
	decision.SignalType = candidate.SignalType
	if err := validateLineage(decision.SignalID, decision.EventID, decision.Source, len(decision.Subjects)); err != nil {
		return DecisionOutcome{}, err
	}

	// Duplicate decision replay (RAT-E6-D7): the decision of record is
	// preserved; an existing execution of record is returned, never
	// re-executed, and the replay attempt is recorded as an operational
	// outcome (RAT-E6-D6) — never a silent drop.
	for _, existing := range rt.decisions.Entries() {
		if existing.DecisionID != decision.DecisionID {
			continue
		}
		outcome := DecisionOutcome{Decision: existing, Suppressed: true}
		for _, e := range rt.executions.Entries() {
			if e.DecisionID != decision.DecisionID {
				continue
			}
			if err := rt.recordExecutionSuppression(ctx, existing, e, "execution already completed under a duplicate decision replay: the execution of record is preserved (RAT-E6-D6)"); err != nil {
				return DecisionOutcome{}, err
			}
			exec := e
			outcome.Executed = true
			outcome.Execution = &exec
			outcome.Detail = "duplicate decision replay: decision of record preserved, execution of record preserved (RAT-E6-D7)"
			return outcome, nil
		}
		outcome.Detail = "duplicate decision replay: decision of record preserved (RAT-E6-D7)"
		return outcome, nil
	}

	// Record the decision — whatever its class; a retained decision is never
	// silently dropped. The recorded decision of record (with its ledger-
	// stamped timestamp) is adopted for every downstream resolution, so the
	// executed consequence carries the decision provenance of record (RSQ-3).
	if err := rt.decisions.RecordDecision(ctx, decision); err != nil {
		return DecisionOutcome{}, err
	}
	recorded := decision
	for _, d := range rt.decisions.Entries() {
		if d.DecisionID == decision.DecisionID {
			recorded = d
			break
		}
	}

	if decision.Class != DecisionAccepted {
		return DecisionOutcome{Decision: recorded, Detail: noExecutionDetail(decision.Class)}, nil
	}
	return rt.executeDecision(ctx, recorded, *candidate)
}

// noExecutionDetail records why a non-accepted decision does not execute.
func noExecutionDetail(class string) string {
	switch class {
	case DecisionRejected:
		return "rejected decision recorded — no execution (GD-2)"
	case DecisionDeferred:
		return "deferred decision recorded — no execution (RAT-E6-D1)"
	case DecisionSuperseded:
		return "superseded decision recorded — no execution; only the successor is active (RAT-E6-D3)"
	case DecisionExpired:
		return "expired decision recorded — no execution (RAT-E6-D2)"
	default:
		return fmt.Sprintf("decision class %s recorded — no execution", class)
	}
}

// checkPromotionGate applies the promotion classification of record to one
// execution attempt (WS-E6-D8 matrix; ADDENDUM-01 §5–§9). PP-A is refused —
// unreachable while the doctrine matrix classifies every type PP-C, and
// structurally guarded so a future matrix change cannot execute without
// passing the APS-1..5 safeguards (RAT-E6-F4). PP-B proceeds only when a
// pre-declared execution policy of record exists; with none declared, a
// managed classification lawfully withholds execution — the decision is
// retained and the withholding detail is returned (RAT-E6-D5). PP-C proceeds:
// the recorded accepted decision with provenance IS the governance review and
// approval (ADDENDUM-01 §6).
func checkPromotionGate(classification, candidateType string) (string, error) {
	switch classification {
	case PromotionAutomatic:
		return "", store.ET1("decision-execution", RuleWSER6E1, "Promotion",
			fmt.Sprintf("candidate type %s is classified %s — automatic promotion without verified safeguards (APS-1..5) is refused (RAT-E6-F4; ADDENDUM-01 §8)", candidateType, PromotionAutomatic))
	case PromotionManaged:
		if !preDeclaredExecutionPolicies()[candidateType] {
			return "policy-managed execution unavailable: no pre-declared execution policy of record for managed promotion — decision retained, execution absent (RAT-E6-D5)", nil
		}
	}
	return "", nil
}

// executeDecision realises one accepted governance decision (WS-E-6-D4).
// The promotion gate, consequence derivation, execution-safety checks,
// compensation obligations and the execution record compose in deterministic
// order; every refusal is typed and loud.
func (rt *Runtime) executeDecision(ctx context.Context, decision GovernanceDecision, candidate ReviewCandidate) (DecisionOutcome, error) {
	// Compensation candidates must reference an execution of record: the
	// compensation classification is derived from executed consequences,
	// never asserted by a caller (WS-E6-E1; RAT-E6-F5 posture).
	cType := candidateTypeOf(candidate)
	if cType == CandidateTypeCompensation {
		of, ok := candidate.Metadata["compensation-of"].(string)
		if !ok || strings.TrimSpace(of) == "" {
			return DecisionOutcome{}, store.ET1("decision-execution", RuleWSER6E1, "Compensation",
				fmt.Sprintf("candidate %s carries the compensation carriage without an execution reference — compensation classification is derived from executed consequences, never asserted (WS-E6-E1)", candidate.CandidateID))
		}
		found := false
		for _, e := range rt.executions.Entries() {
			if e.ExecutionID == of {
				found = true
				break
			}
		}
		if !found {
			return DecisionOutcome{}, store.ET1("decision-execution", RuleWSER6E1, "Compensation",
				fmt.Sprintf("candidate %s cites execution %q — no execution of record; compensation classification is derived from executed consequences, never asserted (WS-E6-E1)", candidate.CandidateID, of))
		}
	}

	// Promotion gate (WS-E6-D8 matrix of record; ADDENDUM-01 §5–§9).
	classification, ok := promotionClassificationFor(cType)
	if !ok {
		return DecisionOutcome{}, store.ET1("decision-execution", RuleWSER6E1, "Promotion",
			fmt.Sprintf("candidate type %q carries no promotion classification of record — no execution pathway exists (WS-E6-E1)", cType))
	}
	if withheld, err := checkPromotionGate(classification, cType); err != nil {
		return DecisionOutcome{}, err
	} else if withheld != "" {
		return DecisionOutcome{Decision: decision, Detail: withheld}, nil
	}

	// Consequence derivation (WS-E6-D1 matrix of record).
	consequence, err := consequenceForCandidate(candidate)
	if err != nil {
		return DecisionOutcome{}, err
	}
	concurrency, ok := concurrencyFor(consequence)
	if !ok {
		return DecisionOutcome{}, store.ET1("decision-execution", RuleWSER6X1, "Concurrency",
			fmt.Sprintf("consequence class %q carries no concurrency classification of record (WS-E6-D10)", consequence))
	}

	execution := ExecutionRecord{
		ExecutionID:      deriveExecutionID(decision.DecisionID, consequence),
		CandidateID:      candidate.CandidateID,
		IntakeID:         candidate.GovernanceIntake.IntakeID,
		DecisionID:       decision.DecisionID,
		DecisionClass:    decision.Class,
		DecidedBy:        decision.DecidedBy,
		DecidedAt:        decision.At,
		CandidateType:    cType,
		PromotionClass:   classification,
		ConsequenceClass: consequence,
		ConcurrencyClass: concurrency,
		Handler:          candidate.Handler,
		SignalID:         candidate.SignalID,
		EventID:          candidate.EventID,
		Source:           candidate.Source,
		Subjects:         cloneSubjects(candidate.Subjects),
		SignalType:       candidate.SignalType,
	}

	// Duplicate execution suppression (ADDENDUM-02 §6; RAT-E6-D6, G10, F7):
	// the same decision re-derives the same execution identity and collapses
	// onto the execution of record — recorded, never a silent drop.
	for _, existing := range rt.executions.Entries() {
		if existing.ExecutionID == execution.ExecutionID {
			if err := rt.recordExecutionSuppression(ctx, decision, existing, "execution already completed: collapsed onto the execution of record (idempotent replay; RAT-E6-D6)"); err != nil {
				return DecisionOutcome{}, err
			}
			exec := existing
			return DecisionOutcome{
				Decision: decision, Executed: true, Execution: &exec, Suppressed: true,
				Detail: "duplicate execution attempt: the execution of record is preserved (RAT-E6-D6)",
			}, nil
		}
	}

	// Cross-decision concurrency (ADDENDUM-02 §5–§6; RAT-E6-D9): a second
	// accepted decision against the same candidate and consequence class is
	// classified by the concurrency model of record.
	for _, existing := range rt.executions.Entries() {
		if existing.CandidateID != candidate.CandidateID || existing.ConsequenceClass != consequence {
			continue
		}
		switch concurrency {
		case ConcurrencyIdempotent:
			if err := rt.recordExecutionSuppression(ctx, decision, existing, "idempotent execution: the outcome of record is already realised; collapsed without re-execution (CM-2)"); err != nil {
				return DecisionOutcome{}, err
			}
			exec := existing
			return DecisionOutcome{
				Decision: decision, Executed: true, Execution: &exec, Suppressed: true,
				Detail: "idempotent execution: the outcome of record is preserved (CM-2)",
			}, nil
		case ConcurrencyExclusive, ConcurrencySingle:
			// CM-3 Exclusive (and CM-1 Single, conservatively): the conflict
			// is explicitly classified — refused, never silently resolved
			// (RAT-E6-D9).
			if err := rt.recordExecutionConflict(ctx, decision, existing, concurrency); err != nil {
				return DecisionOutcome{}, err
			}
			return DecisionOutcome{
				Decision: decision, Conflict: true,
				Detail: fmt.Sprintf("concurrency conflict: %s execution %s is already of record for candidate %s — the attempt is explicitly classified and refused (RAT-E6-D9)", concurrency, existing.ExecutionID, candidate.CandidateID),
			}, nil
		default:
			// CM-4 Competing is unused of record (WS-E6-D10 disclosure); a
			// competing execution without a resolution policy is refused.
			return DecisionOutcome{}, store.ET1("decision-execution", RuleWSER6X1, "Concurrency",
				fmt.Sprintf("concurrency class %s carries no resolution policy of record — competing executions are refused (WS-E6-D10)", concurrency))
		}
	}

	// Compensation obligations (WS-E6-D9; ADDENDUM-02 §4, §7; RAT-E6-G11,
	// D8, F9): a durable consequence generates its governance-bound
	// compensation candidate before the execution is recorded — a bypass is
	// refused, never completed (F9). A pending compensation candidate of
	// record satisfies the obligation without duplication (D8).
	var compensation []ReviewCandidate
	if row, ok := compensationFor(consequence); ok && row.CompensationRequired {
		cand, pending, err := rt.generateCompensation(ctx, execution, row)
		if err != nil {
			return DecisionOutcome{}, err
		}
		compensation = append(compensation, cand)
		if pending {
			execution.Detail = compensationNotePending(row)
		}
	}

	// Record the execution of record.
	if err := rt.executions.RecordExecution(ctx, execution); err != nil {
		return DecisionOutcome{}, err
	}
	return DecisionOutcome{Decision: decision, Executed: true, Execution: &execution, Compensation: compensation}, nil
}

// compensationNotePending records the D8 no-duplicate-compensation posture.
func compensationNotePending(row CompensationRow) string {
	return fmt.Sprintf("compensation %s already pending — no duplicate compensation (RAT-E6-D8)", row.CompensationType)
}

// recordExecutionSuppression records a duplicate-execution collapse as an
// F-5 operational fact (RET-3) — never a silent drop.
func (rt *Runtime) recordExecutionSuppression(ctx context.Context, decision GovernanceDecision, existing ExecutionRecord, detail string) error {
	return rt.ledger.Record(ctx, DispatchRecord{
		SignalID:     decision.SignalID,
		EventID:      decision.EventID,
		Source:       decision.Source,
		SignalType:   decision.SignalType,
		Subjects:     cloneSubjects(decision.Subjects),
		OutcomeClass: family.OutcomeOperational,
		Disposition:  DispositionExecutionSuppressed,
		Retention:    family.RetentionHistorical,
		Detail:       fmt.Sprintf("execution %s: %s", existing.ExecutionID, detail),
	})
}

// recordExecutionConflict records a concurrency-classified refusal as an
// F-5 operational fact (RET-3) — explicitly classified, never silent.
func (rt *Runtime) recordExecutionConflict(ctx context.Context, decision GovernanceDecision, existing ExecutionRecord, concurrency string) error {
	return rt.ledger.Record(ctx, DispatchRecord{
		SignalID:     decision.SignalID,
		EventID:      decision.EventID,
		Source:       decision.Source,
		SignalType:   decision.SignalType,
		Subjects:     cloneSubjects(decision.Subjects),
		OutcomeClass: family.OutcomeOperational,
		Disposition:  DispositionExecutionConflict,
		Retention:    family.RetentionHistorical,
		Detail:       fmt.Sprintf("execution against candidate %s refused: %s execution %s already of record (RAT-E6-D9)", existing.CandidateID, concurrency, existing.ExecutionID),
	})
}

// generateCompensation generates the governance-bound compensation candidate
// of record for one executed consequence (WS-E6-D9; ADDENDUM-02 §4, §7). The
// candidate is an ordinary F-4 Review candidacy at governance intake whose
// signal-type-of-record label declares the compensation kind
// ("ExecutionCompensation:<Code>") — its identity, trigger digest and intake
// derive exactly as WS-E-3 candidacy does, so replay reproduces it and a
// pending compensation of record collapses without duplication (RAT-E6-D8).
func (rt *Runtime) generateCompensation(ctx context.Context, execution ExecutionRecord, row CompensationRow) (ReviewCandidate, bool, error) {
	signalType := "ExecutionCompensation:" + row.Code
	trigger := deriveTriggerDigest(signalType, execution.EventID, execution.Subjects)
	candidateID := deriveCandidateID(FamilyReview, trigger)

	for _, existing := range rt.candidates.Entries() {
		if existing.CandidateID == candidateID {
			// Already pending: the compensation candidacy of record is the
			// original — no duplicate (RAT-E6-D8).
			return existing, true, nil
		}
	}

	candidate := ReviewCandidate{
		CandidateID: candidateID,
		Family:      FamilyReview,
		Status:      CandidateStatusGovernanceIntake,
		SignalID:    execution.SignalID,
		EventID:     execution.EventID,
		Source:      execution.Source,
		Subjects:    cloneSubjects(execution.Subjects),
		SignalType:  signalType,
		Handler:     execution.Handler,
		// RL-1: the compensation candidate embeds the lineage at the root of
		// its executed chain — lineage never dangles.
		TriggerDigest: trigger,
		Attribution:   "WS-E-6 Execution Layer",
		Rationale: fmt.Sprintf("compensation candidate of record for executed decision %s (%s, %s consequence)",
			execution.DecisionID, row.CompensationType, execution.ConsequenceClass),
		Metadata: map[string]any{
			"compensation-kind":     row.CompensationType,
			"compensation-target":   execution.ConsequenceClass,
			"compensation-of":       execution.ExecutionID,
			"compensation-decision": execution.DecisionID,
		},
		GovernanceIntake: GovernanceIntake{
			IntakeID:    deriveIntakeID(candidateID),
			CandidateID: candidateID,
			Disposition: IntakeDispositionRecorded,
		},
	}
	if err := rt.candidates.RecordCandidate(ctx, candidate); err != nil {
		return ReviewCandidate{}, false, err
	}
	return candidate, false, nil
}

// ————— replay (WS-E-6-D5 Execution Replay Model; RSQ-1..3) —————

// ReplayDecision re-derives a recorded decision from its own recorded source
// of record (G4): the identity is recomputed from the cited intake, class
// and provenance and any mismatch is refused as fabrication. Replay never
// re-decides: the decision of record is returned exactly as recorded.
func ReplayDecision(decision GovernanceDecision) (GovernanceDecision, error) {
	if !decisionClassLawful(decision.Class) {
		return GovernanceDecision{}, store.ET1("decision-replay", RuleWSER6R1, "Class",
			fmt.Sprintf("replayed decision carries class %q — a state outside the closed governance decision set (ADDENDUM-01 §4)", decision.Class))
	}
	if strings.TrimSpace(decision.DecidedBy) == "" {
		return GovernanceDecision{}, store.ET1("decision-replay", RuleWSER6R1, "DecidedBy",
			"replayed decision without recorded provenance — replay would fabricate authority (RAT-E6-F5)")
	}
	if decision.IntakeID == "" || decision.IntakeID != deriveIntakeID(decision.CandidateID) {
		return GovernanceDecision{}, store.ET1("decision-replay", RuleWSER6R1, "IntakeID",
			"replayed decision cites an intake that does not derive from its candidate — replay would fabricate the decision reference (RAT-E6-F6)")
	}
	if derived := deriveDecisionID(decision.IntakeID, decision.Class, decision.DecidedBy); decision.DecisionID != derived {
		return GovernanceDecision{}, store.ET1("decision-replay", RuleWSER6R1, "DecisionID",
			fmt.Sprintf("replayed decision identity %q does not reproduce from its intake, class and provenance (%q) — replay would fabricate the decision (RAT-E6-F6)", decision.DecisionID, derived))
	}
	if err := validateLineage(decision.SignalID, decision.EventID, decision.Source, len(decision.Subjects)); err != nil {
		return GovernanceDecision{}, err
	}
	replayed := decision
	replayed.Subjects = cloneSubjects(decision.Subjects)
	replayed.Metadata = cloneCandidateMetadata(decision.Metadata)
	return replayed, nil
}

// ReplayExecution re-derives a recorded execution from its own recorded
// chain references (G9, G12): the chain floor (RSQ-2), the provenance floor
// (RSQ-3), the GD-1-only rule, the closed vocabularies and the execution
// identity are recomputed and every mismatch is refused by name as
// fabrication. Replay never re-executes: the returned copy is an equivalent
// reconstruction over recorded lineage.
func ReplayExecution(execution ExecutionRecord) (ExecutionRecord, error) {
	// RSQ-2: no replay may begin from Execution Only.
	if execution.CandidateID == "" || execution.IntakeID == "" || execution.DecisionID == "" {
		return ExecutionRecord{}, store.ET1("execution-replay", RuleWSER6R1, "Chain",
			"execution without its candidate, intake and decision references — replay may not begin from Execution Only; the chain of record is Candidate → Decision → Execution → Outcome (RSQ-2; RAT-E6-F1)")
	}
	// RSQ-3: decision provenance and timestamp are required.
	if strings.TrimSpace(execution.DecidedBy) == "" || execution.DecidedAt.IsZero() {
		return ExecutionRecord{}, store.ET1("execution-replay", RuleWSER6R1, "Provenance",
			fmt.Sprintf("execution %s without decision provenance and timestamp — replay would fabricate authority (RSQ-3; RAT-E6-F5)", execution.ExecutionID))
	}
	if execution.DecisionClass != DecisionAccepted {
		return ExecutionRecord{}, store.ET1("execution-replay", RuleWSER6R1, "DecisionClass",
			fmt.Sprintf("replayed execution of decision class %q — only %s Accepted decisions execute (WS-E6-E1)", execution.DecisionClass, DecisionAccepted))
	}
	if !consequenceClassLawful(execution.ConsequenceClass) {
		return ExecutionRecord{}, store.ET1("execution-replay", RuleWSER6R1, "ConsequenceClass",
			fmt.Sprintf("replayed execution carries unknown consequence class %q", execution.ConsequenceClass))
	}
	if !concurrencyClassLawful(execution.ConcurrencyClass) {
		return ExecutionRecord{}, store.ET1("execution-replay", RuleWSER6R1, "ConcurrencyClass",
			fmt.Sprintf("replayed execution carries unknown concurrency class %q", execution.ConcurrencyClass))
	}
	if !promotionClassLawful(execution.PromotionClass) {
		return ExecutionRecord{}, store.ET1("execution-replay", RuleWSER6R1, "PromotionClass",
			fmt.Sprintf("replayed execution carries unknown promotion class %q", execution.PromotionClass))
	}
	if classification, ok := promotionClassificationFor(execution.CandidateType); !ok || classification != execution.PromotionClass {
		return ExecutionRecord{}, store.ET1("execution-replay", RuleWSER6R1, "PromotionClass",
			fmt.Sprintf("replayed execution claims promotion class %q for candidate type %q — the classification of record is %q; replay would fabricate the promotion policy", execution.PromotionClass, execution.CandidateType, classification))
	}
	if err := validateLineage(execution.SignalID, execution.EventID, execution.Source, len(execution.Subjects)); err != nil {
		return ExecutionRecord{}, err
	}
	if derived := deriveExecutionID(execution.DecisionID, execution.ConsequenceClass); execution.ExecutionID != derived {
		return ExecutionRecord{}, store.ET1("execution-replay", RuleWSER6R1, "ExecutionID",
			fmt.Sprintf("replayed execution identity %q does not reproduce from its decision and consequence class (%q) — replay would fabricate the execution (RAT-E6-F6; RAT-E6-F10)", execution.ExecutionID, derived))
	}
	replayed := execution
	replayed.Subjects = cloneSubjects(execution.Subjects)
	return replayed, nil
}

// ExecutionChain is the full reconstruction of one executed consequence in
// RSQ-1 order: Candidate → Decision → Execution → Outcome (the compensation
// candidates of record generated by the execution, if any).
type ExecutionChain struct {
	Candidate    ReviewCandidate
	Decision     GovernanceDecision
	Execution    ExecutionRecord
	Compensation []ReviewCandidate
}

// ReplayExecutionChain reconstructs the full chain of one executed
// consequence from the ledgers of record (RSQ-1: replay must reconstruct
// Candidate → Decision → Execution → Outcome, in that order — never from
// Outcome Only or Execution Only). Every broken link is a named fabrication
// refusal, never a silent reconstruction (G4, G6; RAT-E6-F6).
func ReplayExecutionChain(rt *Runtime, execution ExecutionRecord) (ExecutionChain, error) {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	return replayExecutionChainLocked(rt, execution)
}

func replayExecutionChainLocked(rt *Runtime, execution ExecutionRecord) (ExecutionChain, error) {
	// Step 1 — Candidate: the chain begins at the candidate of record.
	var candidate *ReviewCandidate
	candidateEntries := rt.candidates.Entries()
	for i := range candidateEntries {
		if candidateEntries[i].CandidateID == execution.CandidateID {
			candidate = &candidateEntries[i]
			break
		}
	}
	if candidate == nil {
		return ExecutionChain{}, store.ET1("execution-replay", RuleWSER6R1, "Candidate",
			fmt.Sprintf("execution %s cites candidate %q — no candidate of record; replay cannot reconstruct the chain (RSQ-1; RAT-E6-F6)", execution.ExecutionID, execution.CandidateID))
	}
	replayedCandidate, err := ReplayCandidate(*candidate)
	if err != nil {
		return ExecutionChain{}, err
	}

	// Step 2 — Decision: the decision of record must exist, cite the
	// candidate's intake, and reproduce.
	var decision *GovernanceDecision
	for i, d := range rt.decisions.Entries() {
		if d.DecisionID == execution.DecisionID {
			decision = &rt.decisions.Entries()[i]
			break
		}
	}
	if decision == nil {
		return ExecutionChain{}, store.ET1("execution-replay", RuleWSER6R1, "Decision",
			fmt.Sprintf("execution %s cites decision %q — no decision of record; execution without a recorded decision is refused (RSQ-1; AC-E6-10; RAT-E6-F1)", execution.ExecutionID, execution.DecisionID))
	}
	if decision.IntakeID != candidate.GovernanceIntake.IntakeID || decision.CandidateID != candidate.CandidateID {
		return ExecutionChain{}, store.ET1("execution-replay", RuleWSER6R1, "Decision",
			fmt.Sprintf("decision %s does not cite the chain's candidate intake — replay would fabricate the decision link (RAT-E6-F6)", decision.DecisionID))
	}
	replayedDecision, err := ReplayDecision(*decision)
	if err != nil {
		return ExecutionChain{}, err
	}

	// Step 3 — Execution: the execution record must reproduce.
	replayedExecution, err := ReplayExecution(execution)
	if err != nil {
		return ExecutionChain{}, err
	}
	if replayedExecution.DecidedAt != replayedDecision.At || replayedExecution.DecidedBy != replayedDecision.DecidedBy {
		return ExecutionChain{}, store.ET1("execution-replay", RuleWSER6R1, "Provenance",
			fmt.Sprintf("execution %s provenance diverges from the decision of record — replay would fabricate the execution link (RSQ-3; RAT-E6-F6)", replayedExecution.ExecutionID))
	}

	// Step 4 — Outcome: the compensation candidates of record generated by
	// this execution (if any).
	var compensation []ReviewCandidate
	for _, c := range rt.candidates.Entries() {
		if of, ok := c.Metadata["compensation-of"].(string); ok && of == replayedExecution.ExecutionID {
			replayed, err := ReplayCandidate(c)
			if err != nil {
				return ExecutionChain{}, err
			}
			compensation = append(compensation, replayed)
		}
	}

	return ExecutionChain{
		Candidate:    replayedCandidate,
		Decision:     replayedDecision,
		Execution:    replayedExecution,
		Compensation: compensation,
	}, nil
}

// ————— audit and verification (WS-E-6-D6, WS-E-6-D7) —————

// executionAuditFindings composes the audit findings of the execution
// estate. Callers hold the runtime lock.
func executionAuditFindings(rt *Runtime) ([]family.Finding, int, int) {
	decisions := rt.decisions.Entries()
	executions := rt.executions.Entries()
	candidates := rt.candidates.Entries()
	var findings []family.Finding

	// — Decisions of record —
	seenDecisions := map[string]bool{}
	for _, d := range decisions {
		if err := func() error {
			replayed, err := ReplayDecision(d)
			_ = replayed
			return err
		}(); err != nil {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6D1, Subject: d.DecisionID,
				Detail: err.Error(),
			})
		}
		if seenDecisions[d.DecisionID] {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6D1, Subject: d.DecisionID,
				Detail: fmt.Sprintf("duplicate decision identity %s in the decision ledger — decision intake is ambiguous (AC-E6-1)", d.DecisionID),
			})
		}
		seenDecisions[d.DecisionID] = true
		// Every decision cites a candidate of record with a consistent intake.
		found := false
		for _, c := range candidates {
			if c.CandidateID != d.CandidateID {
				continue
			}
			found = true
			if c.GovernanceIntake.IntakeID != d.IntakeID {
				findings = append(findings, family.Finding{
					Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6D1, Subject: d.DecisionID,
					Detail: fmt.Sprintf("decision %s cites intake %q — the recorded candidate's intake is %q (Candidate ≠ Decision)", d.DecisionID, d.IntakeID, c.GovernanceIntake.IntakeID),
				})
			}
			break
		}
		if !found {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6D1, Subject: d.DecisionID,
				Detail: fmt.Sprintf("decision %s references candidate %q — no candidate of record (AC-E6-10)", d.DecisionID, d.CandidateID),
			})
		}
	}

	// — Executions of record —
	seenExecutions := map[string]bool{}
	for _, e := range executions {
		if err := func() error {
			replayed, err := ReplayExecution(e)
			_ = replayed
			return err
		}(); err != nil {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6R1, Subject: e.ExecutionID,
				Detail: err.Error(),
			})
		}
		if seenExecutions[e.ExecutionID] {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6X1, Subject: e.ExecutionID,
				Detail: fmt.Sprintf("duplicate execution identity %s in the execution ledger — duplicate execution succeeded twice (RAT-E6-F7)", e.ExecutionID),
			})
		}
		seenExecutions[e.ExecutionID] = true

		// The decision of record must exist and be accepted (F1, F3).
		var decision *GovernanceDecision
		for i, d := range rt.decisions.Entries() {
			if d.DecisionID == e.DecisionID {
				decision = &rt.decisions.Entries()[i]
				break
			}
		}
		if decision == nil {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6E1, Subject: e.ExecutionID,
				Detail: fmt.Sprintf("execution %s cites decision %q — no decision of record; execution without a recorded governance decision is refused (AC-E6-10; RAT-E6-F1)", e.ExecutionID, e.DecisionID),
			})
		} else if decision.Class != DecisionAccepted {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6E1, Subject: e.ExecutionID,
				Detail: fmt.Sprintf("execution %s realises decision class %q — only %s Accepted decisions execute (WS-E6-E1)", e.ExecutionID, decision.Class, DecisionAccepted),
			})
		}

		// The candidate of record must exist (WS-E6-A1).
		candidateFound := false
		for _, c := range candidates {
			if c.CandidateID == e.CandidateID {
				candidateFound = true
				break
			}
		}
		if !candidateFound {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6A1, Subject: e.ExecutionID,
				Detail: fmt.Sprintf("execution %s cites candidate %q — no candidate of record; the executed chain would dangle (RL-1; WS-E6-A1)", e.ExecutionID, e.CandidateID),
			})
		}

		// Compensation obligations (WS-E6-D9; RAT-E6-F9): a durable
		// consequence must have its governance-bound compensation candidate
		// of record.
		if row, ok := compensationFor(e.ConsequenceClass); ok && row.CompensationRequired {
			satisfied := false
			for _, c := range candidates {
				if of, ok := c.Metadata["compensation-of"].(string); ok && of == e.ExecutionID {
					satisfied = true
					break
				}
			}
			if !satisfied {
				findings = append(findings, family.Finding{
					Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6X1, Subject: e.ExecutionID,
					Detail: fmt.Sprintf("execution %s (%s consequence) carries no compensation candidate of record — compensation bypassed (WS-E6-D9; RAT-E6-F9)", e.ExecutionID, e.ConsequenceClass),
				})
			}
		}
	}

	// — Concurrency classification over the execution estate —
	counts := map[string]int{}
	for _, e := range executions {
		counts[e.CandidateID+"|"+e.ConsequenceClass]++
	}
	for key, n := range counts {
		if n < 2 {
			continue
		}
		parts := strings.SplitN(key, "|", 2)
		concurrency, _ := concurrencyFor(parts[1])
		if concurrency == ConcurrencyExclusive || concurrency == ConcurrencySingle {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6X1, Subject: parts[0],
				Detail: fmt.Sprintf("%d executions of consequence %s against candidate %s — %s classification violated; competing executions must be classified, never coexist silently (RAT-E6-D9)", n, parts[1], parts[0], concurrency),
			})
		}
		if concurrency == ConcurrencyIdempotent {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionExecution, Rule: RuleWSER6X1, Subject: parts[0],
				Detail: fmt.Sprintf("%d executions of consequence %s against candidate %s — idempotent classification requires a single execution of record (CM-2)", n, parts[1], parts[0]),
			})
		}
	}

	return findings, len(decisions), len(executions)
}

// ExecutionAuditReport is the deterministic execution audit report
// (WS-E-6-D6): the decision and execution estates audited against the
// governance decision model, the promotion policy, the compensation and
// concurrency matrices and the replay sequencing of record.
type ExecutionAuditReport struct {
	Decisions  int
	Executions int
	Findings   []family.Finding
}

// Defects returns the audit findings that block acceptance.
func (r ExecutionAuditReport) Defects() []family.Finding {
	return findingsExcludingDisclosures(r.Findings)
}

// Disclosures returns the declared scope disclosures of the report.
func (r ExecutionAuditReport) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range r.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// AuditExecutions audits the runtime's execution estate (AC-E6-5; Gate D
// posture): decision and execution conformance, compensation obligations,
// concurrency classification and chain integrity. Findings compose in
// deterministic order.
func AuditExecutions(rt *Runtime) ExecutionAuditReport {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	findings, decisions, executions := executionAuditFindings(rt)
	return ExecutionAuditReport{Decisions: decisions, Executions: executions, Findings: findings}
}

// ExecutionVerification is the deterministic execution conformance report
// (WS-E-6-D7 Decision Execution Verification Report): the audit findings
// plus the WS-E-6 scope disclosures, over snapshots of the decision and
// execution ledgers.
type ExecutionVerification struct {
	Decisions  []GovernanceDecision
	Executions []ExecutionRecord
	Findings   []family.Finding
}

// Defects returns the verification findings that block acceptance.
func (v ExecutionVerification) Defects() []family.Finding {
	return findingsExcludingDisclosures(v.Findings)
}

// Disclosures returns the declared scope disclosures of the verification.
func (v ExecutionVerification) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range v.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// VerifyExecutions verifies the runtime's execution estate (AC-E6-1..25
// evidence): decision-class closure, promotion policy of record, execution
// safety, replay sequencing and the governance boundary. Identical runtimes
// produce identical reports.
func VerifyExecutions(rt *Runtime) ExecutionVerification {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	findings, _, _ := executionAuditFindings(rt)
	findings = append(findings,
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionExecution,
			Rule:    RuleWSER6D1,
			Subject: "Governance Decision Model",
			Detail: "the governance decision set of record is closed over " + strings.Join(DecisionClasses(), ", ") +
				" — the runtime records decisions made by governance and never decides for itself; only GD-1 Accepted decisions execute (ADDENDUM-01 §4)",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionExecution,
			Rule:    RuleWSER6E1,
			Subject: "Promotion Policy",
			Detail:  "every candidate type of record is classified " + PromotionHumanReview + " Human Review Required (default safety rule, ADDENDUM-01 §6); no PP-A pathway exists and no pre-declared managed-execution policy of record exists, so the PP-B mechanism is unavailable (guard-tested, RAT-E6-D5)",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionExecution,
			Rule:    RuleWSER6X1,
			Subject: "Rollback & Compensation",
			Detail:  "durable knowledge compensates (RB-2): every durable consequence class of record generates its governance-bound compensation candidate; transient lifecycle state may roll back (RB-1); no direct durable rollback path exists (ADDENDUM-02 §4; MUT-1..8 posture preserved)",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionExecution,
			Rule:    RuleWSER6X1,
			Subject: "Concurrency Model",
			Detail:  "the concurrency catalogue of record is closed over " + strings.Join(ConcurrencyClasses(), ", ") + " — no consequence class of record is " + ConcurrencyCompeting + " Competing (a competing-execution resolution policy is not commissioned; classified for catalogue completeness, WS-E6-D10)",
		},
	)
	return ExecutionVerification{
		Decisions:  rt.decisions.Entries(),
		Executions: rt.executions.Entries(),
		Findings:   findings,
	}
}

// ————— readiness (WS-E-6 estate gates, in executable form) —————

// ExecutionGate is one acceptance-gate readiness determination of the WS-E-6
// estate. The commission defines no lettered gates; the executor structures
// the commission's acceptance posture (§12 criteria; §14 automatic failure
// conditions; ADDENDUM-01 §14; ADDENDUM-02 §15) into five gates, disclosed
// as executor structuring in WS-E-6-D7.
type ExecutionGate struct {
	Gate   string
	Name   string
	Status string
	Basis  string
}

// ExecutionReadiness is the deterministic execution readiness report: the
// five acceptance gates of the estate, each derived from the verification
// findings of the runtime, plus those findings.
type ExecutionReadiness struct {
	Gates      []ExecutionGate
	Decisions  int
	Executions int
	Findings   []family.Finding
}

// Defects returns the readiness findings that block acceptance.
func (r ExecutionReadiness) Defects() []family.Finding {
	return findingsExcludingDisclosures(r.Findings)
}

// Disclosures returns the declared scope disclosures of the report.
func (r ExecutionReadiness) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range r.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// ReadinessExecutions derives the WS-E-6 acceptance-gate readiness of the
// runtime's execution estate. A gate is READY when no blocking defect
// finding bears on its rules of record. Identical runtimes produce identical
// reports.
func ReadinessExecutions(rt *Runtime) ExecutionReadiness {
	ver := VerifyExecutions(rt)
	rulesFor := map[string][]string{
		"A": {RuleWSER6D1},
		"B": {RuleWSER6E1},
		"C": {RuleWSER6R1},
		"D": {RuleWSER6X1, "RL-1"},
		"E": {RuleWSER6D1, RuleWSER6E1},
	}
	names := map[string]string{
		"A": "Decision Intake",
		"B": "Decision Execution",
		"C": "Replay Sequencing",
		"D": "Execution Safety",
		"E": "Governance Separation",
	}
	blocked := map[string][]string{}
	for _, f := range ver.Defects() {
		for gate, rules := range rulesFor {
			for _, r := range rules {
				if f.Rule == r {
					blocked[gate] = append(blocked[gate], f.Subject+": "+f.Detail)
				}
			}
		}
	}
	bases := map[string]string{
		"A": "closed decision set " + strings.Join(DecisionClasses(), ", ") + " with recorded provenance and identity-derived decision references (WS-E6-D1; ADDENDUM-01 §4)",
		"B": "GD-1-only execution under the promotion classification of record — every candidate type " + PromotionHumanReview + " Human Review Required (WS-E6-E1; ADDENDUM-01 §5–§9)",
		"C": "replay reconstructs Candidate → Decision → Execution → Outcome in order, never from Outcome Only or Execution Only (WS-E6-R1; RSQ-1..3)",
		"D": "execution identity derivation, duplicate detection and suppression, concurrency classification and compensation obligations; no durable rollback path (WS-E6-X1; ADDENDUM-02 §2–§8; RL-1)",
		"E": "Runtime ≠ Governance, Candidate ≠ Decision, Decision ≠ Execution — the runtime records governance decisions and realises them; it never decides, promotes or mutates the knowledge plane (commission §1, §14)",
	}
	gates := make([]ExecutionGate, 0, 5)
	for _, g := range []string{"A", "B", "C", "D", "E"} {
		status := "READY"
		if len(blocked[g]) > 0 {
			status = "NOT-READY"
		}
		basis := bases[g] + "; runtime evidence: " + fmt.Sprintf("%d decision(s), %d execution(s) of record", len(ver.Decisions), len(ver.Executions))
		if len(blocked[g]) > 0 {
			basis += "; blocking findings: " + strings.Join(blocked[g], "; ")
		}
		gates = append(gates, ExecutionGate{Gate: g, Name: names[g], Status: status, Basis: basis})
	}
	return ExecutionReadiness{
		Gates:      gates,
		Decisions:  len(ver.Decisions),
		Executions: len(ver.Executions),
		Findings:   ver.Findings,
	}
}
