// Package behaviour is the Handler Framework & Registration layer of the
// Lattice stimulus surface — the WS-E-2 realisation of ECOS-F:15 Behaviour
// Realisation (commission AUTHORITY-ECOS-F-15-WS-E-2-COMMISSION-01,
// deliverables WS-E-2-D1..D6).
//
// WS-E-1 (internal/stimulus/family) defined behavioural contracts; WS-E-2
// makes them executable. The package owns, and nothing more:
//
//	handler registration with family conformance (D1, D2)
//	outcome classification enforcement (D1, D2)
//	the Dispatch Ledger and its retention/replay enforcement (D3, D5)
//	dead-letter routing with bounded escalation (D4)
//
// Re-Evaluation, Maturity, Discovery logic and Governance decisions remain
// future WS-E milestones (commission §2).
//
// The adopted behavioural architecture (WS-E-ARCHITECTURE-ADOPTION-01) is
// enforced here as executable runtime behaviour:
//
//	Stimulus → Signal → Handler → Classified Outcome — every dispatch
//	  produces an explicitly classified, recorded outcome; no silent
//	  outcome path exists (AC-E2-7).
//	RL-1 Durable Witness — every durable ledger record embeds the
//	  identifiers of the transient input it references: SignalID, EventID,
//	  Subjects, Source (RETENTION-DISPOSITION-01 §5; AC-E2-6).
//	RL-2 Replay Floor — deployment retention policy may exceed a family's
//	  replay guarantee and may never undershoot it; undershoot is refused as
//	  a Conformance Failure, never a deployment choice (AC-E2-5, AC-E2-9).
//	Provider split — doctrine (family package) owns replay guarantees,
//	  deployment (RetentionPolicy) owns retention behaviour, providers (the
//	  DispatchLedger) own storage mechanisms (RETENTION-DISPOSITION-01 §8).
//	  WS-E-2 ships the in-memory provider; store-backed persistence is a
//	  later milestone behind the same DispatchLedger interface.
//	Dead-letter discipline (HR-8) — unrouted and failed dispatches never
//	  vanish: each becomes a new Stimulus into F-5 (the family that permits
//	  Operational outcomes), dispatched exactly one hop to the runtime
//	  dead-letter handler. Escalation outcomes are recorded and never
//	  re-escalated: the hop is bounded.
//
// Review Condition C-1 (AUTHORITY-ECOS-F-15-WS-E-1-REVIEW-01, E1-R-D4 E-1):
// handler contract names are refused on duplication at registration — the
// contract name is the registry identity of record, so the D5 registry
// remains unambiguously auditable.
package behaviour

import (
	"context"
	"sync"
	"time"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
	"github.com/chorais/lattice/internal/store"
)

// Disposition is the runtime disposition of one dispatch attempt — the
// F-5 Runtime family's explicit outcome record (DG-10; CONC-2: nothing is
// silently dropped).
type Disposition string

const (
	// DispositionDelivered — the envelope was delivered to a handler and the
	// handler returned without error.
	DispositionDelivered Disposition = "Delivered"
	// DispositionFailed — the envelope reached a handler which failed (or
	// delivery was cancelled); the failure is an explicit record, never a
	// silent drop (CONC-2, CXL-1).
	DispositionFailed Disposition = "Failed"
	// DispositionUnrouted — no handler was registered for the envelope's
	// signal type (CONC-2).
	DispositionUnrouted Disposition = "Unrouted"
	// DispositionDeadLettered — the dead-letter handler consumed an
	// escalation of an unrouted or failed dispatch and recorded its
	// disposition (HR-8: a recorded operational act; resurrection is by new
	// stimulus).
	DispositionDeadLettered Disposition = "DeadLettered"
	// DispositionCandidateSuppressed — a candidate-class delivery whose
	// proposed candidate collapsed onto an already-recorded candidate
	// (HR-6: duplicates collapse, never re-produce history). The collapse
	// is a recorded operational outcome, never a silent drop (AC-E3-10);
	// the candidacy of record is the original candidate.
	DispositionCandidateSuppressed Disposition = "CandidateSuppressed"
	// DispositionExecutionSuppressed — an accepted decision's execution
	// attempt collapsed onto the execution of record (idempotent replay,
	// ADDENDUM-02 §6: no consequence may execute twice without explicit
	// policy). The collapse is a recorded operational outcome, never a
	// silent drop; the execution of record is preserved (RAT-E6-D6, G10, F7).
	DispositionExecutionSuppressed Disposition = "ExecutionSuppressed"
	// DispositionExecutionConflict — an execution attempt was refused under
	// an explicit concurrency classification of record (CM-3 Exclusive, or
	// CM-1 Single held conservatively; ADDENDUM-02 §5). The refusal is a
	// recorded operational outcome, explicitly classified and never silent
	// (RAT-E6-D9).
	DispositionExecutionConflict Disposition = "ExecutionConflict"
	// DispositionReplaySuppressed — a replay request collapsed onto the
	// replay outcome of record (HR-6 idempotency; WS-E-7). The collapse is a
	// recorded operational outcome, never a silent drop; the outcome of
	// record is preserved (RAT-E7-D1, RAT-E7-D4, RAT-E7-D5).
	DispositionReplaySuppressed Disposition = "ReplaySuppressed"
)

// DispatchRecord is one durable, replayable entry of the Dispatch Ledger —
// the F-5 Runtime family's RET-3 Historical dispatch record (WS-E-RT-D5).
// Every record is a runtime fact about a dispatch attempt; the handler's own
// classified outcome (a candidate, a governance record, …) is recorded by
// that handler's contract and estate effects, not by this ledger.
type DispatchRecord struct {
	// RL-1 Durable Witness identifiers (RETENTION-DISPOSITION-01 §5): the
	// record embeds the identity of the transient signal it references so
	// lineage never dangles after transient retention expiry.
	SignalID   string
	EventID    string
	Source     string
	SignalType string
	Subjects   []stimulus.SignalSubject

	// Handler is the delivery identity reported by the Stimulus Surface
	// ("type#n"), empty for unrouted envelopes.
	Handler string
	// OutcomeClass is the class of this record: the contract's declared
	// class for delivered dispatches; Operational for runtime dispositions
	// (failed, unrouted, dead-lettered — F-5 prohibits candidacy and
	// governance).
	OutcomeClass family.OutcomeClass
	// Retention is the record's retention class: the owning family's
	// effective retention for the outcome class on delivered dispatches;
	// F-5's RET-3 Historical for runtime dispositions.
	Retention family.RetentionClass
	// Disposition is the runtime disposition of the attempt.
	Disposition Disposition
	// EscalationOf is the SignalID of the dispatch this record escalates —
	// empty for primary records. Escalation chains are one hop deep.
	EscalationOf string
	// Timestamp is assigned by the ledger when unset (injectable clock for
	// deterministic evidence).
	Timestamp time.Time
	// Err carries the typed refusal or handler error for failed attempts.
	Err string
	// Detail carries the runtime's recorded explanation for non-standard
	// dispositions (e.g. WS-E-3 candidate suppression reasons). Empty for
	// standard dispositions.
	Detail string
}

// DispatchLedger is the durable provider interface of the dispatch ledger
// (WS-E-2-D3). Providers own storage mechanisms (RETENTION-DISPOSITION-01
// §8): the doctrine interface fixes what must be recorded and replayed, the
// provider fixes how it is stored. Record enforces the RL-1 durable witness
// floor on every accepted record (AC-E2-6).
type DispatchLedger interface {
	Record(ctx context.Context, record DispatchRecord) error
	Entries() []DispatchRecord
}

// MemoryLedger is the deterministic in-memory DispatchLedger provider of
// WS-E-2: append-only, replayable by enumeration, auditable by inspection.
// Retention mechanics beyond the class declarations (compaction, expiry,
// store-backed persistence) belong to later provider implementations behind
// the same interface.
type MemoryLedger struct {
	mu      sync.Mutex
	entries []DispatchRecord
	clock   func() time.Time
}

// LedgerOption configures a MemoryLedger.
type LedgerOption func(*MemoryLedger)

// WithLedgerClock injects the clock used to stamp records that arrive
// without a timestamp. Injected clocks keep ledger evidence deterministic
// (AC-E2-10: the framework is replayable and auditable).
func WithLedgerClock(clock func() time.Time) LedgerOption {
	return func(l *MemoryLedger) {
		if clock != nil {
			l.clock = clock
		}
	}
}

// NewMemoryLedger builds an empty ledger. The default clock is time.Now.
func NewMemoryLedger(opts ...LedgerOption) *MemoryLedger {
	l := &MemoryLedger{clock: time.Now}
	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}
	return l
}

// Record appends one durable record after enforcing the RL-1 durable
// witness floor: every record must embed SignalID, EventID, Source and at
// least one Subject reference, sufficient to reconstruct lineage from
// transient signalling input (RETENTION-DISPOSITION-01 §5; commission §6;
// AC-E2-6). A record that cannot demonstrate lineage is refused — never
// persisted incomplete.
func (l *MemoryLedger) Record(_ context.Context, record DispatchRecord) error {
	if err := validateLineage(record.SignalID, record.EventID, record.Source, len(record.Subjects)); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if record.Subjects != nil {
		record.Subjects = append([]stimulus.SignalSubject(nil), record.Subjects...)
	}
	if record.Timestamp.IsZero() {
		record.Timestamp = l.clock()
	}
	l.entries = append(l.entries, record)
	return nil
}

// Entries returns the ledger entries in append order — the replayable,
// auditable history of the ledger.
func (l *MemoryLedger) Entries() []DispatchRecord {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]DispatchRecord(nil), l.entries...)
}

// validateLineage enforces the RL-1 minimum identifier set shared by the
// ledger and the dead-letter handler: SignalID, EventID, Source and at
// least one Subject.
func validateLineage(signalID, eventID, source string, subjects int) error {
	switch {
	case signalID == "":
		return store.ET1("dispatch-ledger", "RL-1", "SignalID",
			"durable outcome without Signal Identity — lineage would dangle after transient retention expiry (RETENTION-DISPOSITION-01 §5)")
	case eventID == "":
		return store.ET1("dispatch-ledger", "RL-1", "EventID",
			"durable outcome without Event Identity — emitters without an owning event record must supply a stable correlation identifier (RL-1)")
	case source == "":
		return store.ET1("dispatch-ledger", "RL-1", "Source",
			"durable outcome without Source — Historical and Replay observation would be conflatable (ADDENDUM-05 §10, RL-1)")
	case subjects == 0:
		return store.ET1("dispatch-ledger", "RL-1", "Subjects",
			"durable outcome without Subject References — no observed artefact is reconstructible (RL-1)")
	}
	return nil
}
