package behaviour

// WS-E-7 Replay Execution Behaviour (commission
// AUTHORITY-ECOS-F-15-WS-E-7-COMMISSION-01, deliverables WS-E-7-D1..D7):
// replay as a first-class behavioural capability over the F-8 Replay family —
// not merely a verification activity.
//
// The milestone realises the replay behaviour chain of record:
//
//	Replay Request → Replay Dispatch → Replay Outcome Assignment →
//	Replay Lifecycle Record → Replay Audit
//
// Doctrine grounding: the replay outcome space is the closed RO-1..RO-5 set
// adopted by DG-10-DISPOSITION-01 §13, with the per-class criteria of
// DG-10-COMMISSION-ADDENDUM-04:
//
//	RO-1 Reproduced  — identical inputs, runtime and output
//	RO-2 Equivalent  — semantically equivalent output, different runtime artefacts
//	RO-3 Diverged    — a materially different result, recorded and never corrected
//	RO-4 Failed      — the replay could not complete
//	RO-5 Escalated   — the replay generated a governance concern
//
// The behavioural law of the milestone (commission §5, §15; RI-1..RI-6):
// replay never mutates knowledge (F-1, RI-1), never creates governance
// (F-2, RI-2), never self-authorises authority (an RO-5 concern is recorded
// and escalated one bounded HR-8 hop — never resolved by replay itself), and
// every outcome is recorded (RI-3), classified (RI-4), reconstructable
// (RI-5) and attributable (RI-6). Source discipline (ADDENDUM-05 §10) is
// enforced structurally: every replay carriage forces Source=Replay — a
// replay observation is never conflatable with Historical observation.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
	"github.com/chorais/lattice/internal/store"
)

// ————— WS-E-7 rules of record —————

const (
	// RuleWSER7D1 — replay request intake: every request carries RL-1
	// lineage, a lawful target kind, a target of record and attribution
	// before any replay behaviour executes (AC-E7-1, AC-E7-9, AC-E7-13;
	// RAT-E7-F3, RAT-E7-F4).
	RuleWSER7D1 = "WS-E7-D1"
	// RuleWSER7X1 — outcome safety: outcomes assign only within the closed
	// RO-1..RO-5 space, at the Completed stage, at the RET-3 Historical
	// floor, exactly once per replay identity; assignment is never bypassed
	// and never silently lost (AC-E7-7, AC-E7-8; RAT-E7-D5, RAT-E7-F5,
	// RAT-E7-F6).
	RuleWSER7X1 = "WS-E7-X1"
	// RuleWSER7R1 — replay reconstruction: replay identities and execution
	// chain digests re-derive from recorded lineage; every mismatch is a
	// named fabrication refusal (AC-E7-6, AC-E7-12; RAT-E7-F6).
	RuleWSER7R1 = "WS-E7-R1"
	// RuleWSER7A1 — audit: every outcome cross-references its dispatch
	// carriage, its suppression pairing and (for RO-5) its escalation
	// concern trigger of record (WS-E-7-D5).
	RuleWSER7A1 = "WS-E7-A1"
)

// SectionReplay is the replay-estate verification section.
const SectionReplay = "Replay"

// ————— replay outcome classes (DG-10-DISPOSITION-01 §13, closed space) —————

// The closed replay outcome space of record. The runtime assigns; it never
// invents classes (RI-4; RAT-E7-F6).
const (
	// ReplayOutcomeReproduced — identical inputs, runtime and output.
	ReplayOutcomeReproduced = "RO-1"
	// ReplayOutcomeEquivalent — semantically equivalent output over
	// different runtime artefacts; equivalence is disclosed, never corrected.
	ReplayOutcomeEquivalent = "RO-2"
	// ReplayOutcomeDiverged — a materially different result; recorded,
	// disclosed and never corrected.
	ReplayOutcomeDiverged = "RO-3"
	// ReplayOutcomeFailed — the replay could not complete.
	ReplayOutcomeFailed = "RO-4"
	// ReplayOutcomeEscalated — the replay generated a governance concern:
	// recorded, then escalated one bounded HR-8 hop. Replay never resolves
	// the concern itself.
	ReplayOutcomeEscalated = "RO-5"
)

// ReplayOutcomeClasses returns the closed replay outcome catalogue of record.
func ReplayOutcomeClasses() []string {
	return []string{
		ReplayOutcomeReproduced, ReplayOutcomeEquivalent, ReplayOutcomeDiverged,
		ReplayOutcomeFailed, ReplayOutcomeEscalated,
	}
}

func replayOutcomeClassLawful(class string) bool {
	for _, c := range ReplayOutcomeClasses() {
		if class == c {
			return true
		}
	}
	return false
}

// Replay target kinds of record (commission §3: replay-request behaviour over
// the estates WS-E-3 and WS-E-6 realised).
const (
	// ReplayTargetCandidate — replay of a candidate of record (the WS-E-3
	// production path, re-derived).
	ReplayTargetCandidate = "Candidate"
	// ReplayTargetExecution — replay of an executed governance consequence
	// of record (the WS-E-6 chain, re-derived in RSQ-1 order).
	ReplayTargetExecution = "Execution"
)

// ReplayStageCompleted is the lifecycle stage of every recorded replay
// outcome: assignment is never bypassed, so only completed outcomes are
// recordable (RI-3; RAT-E7-F5).
const ReplayStageCompleted = "Completed"

// ————— replay request model (WS-E-7-D1) —————

// ReplayRequest is one lawful request that a replayable artefact of record be
// replayed. The request itself is RL-1 lineage-bearing: a replay request
// without lineage is refused before any behaviour executes (RAT-E7-F3).
type ReplayRequest struct {
	// TargetKind selects the replayable estate: ReplayTargetCandidate or
	// ReplayTargetExecution.
	TargetKind string
	// TargetID is the identity of the artefact of record to replay.
	TargetID string
	// RequestedBy carries attribution (HR-5) — no anonymous replay.
	RequestedBy string

	// RL-1 durable witness identifiers of the request itself (the transient
	// request is RET-1 transient; the outcome record of the replay bears the
	// guarantee and embeds this lineage).
	SignalID string
	EventID  string
	Source   string
	Subjects []stimulus.SignalSubject
}

// deriveReplayIdentity derives the replay identity of record: a deterministic
// digest over the request's target and lineage. Identity is runtime-derived,
// never handler-supplied, so replay reproduces it from lineage alone
// (RAT-E7-F6; guard-testable, TestWSER7GuardRequestIdentity).
func deriveReplayIdentity(targetKind, targetID, requestedBy, signalType, eventID string, subjects []stimulus.SignalSubject) string {
	h := sha256.New()
	digestLine(h, "replay-target-kind", targetKind)
	digestLine(h, "replay-target-id", targetID)
	digestLine(h, "replay-requested-by", requestedBy)
	digestLine(h, "replay-trigger", deriveTriggerDigest(signalType, eventID, subjects))
	return hex.EncodeToString(h.Sum(nil))
}

// ————— replay outcome record (WS-E-7-D3, D4) —————

// ReplayOutcomeRecord is the classified outcome of one replay — the durable
// RET-3 Historical record through which the F-8 replay guarantee is borne
// (the request carriage itself is RET-1 transient by doctrine). Every record
// is immutable of record: duplicates collapse (HR-6), nothing is silently
// overwritten (RAT-E7-D5).
type ReplayOutcomeRecord struct {
	// ReplayID is the derived identity of record (deriveReplayIdentity).
	ReplayID string
	// TargetKind and TargetID cite the replayed artefact of record.
	TargetKind string
	TargetID   string
	// OutcomeClass is the assigned class within the closed RO-1..RO-5 space.
	OutcomeClass string
	// RequestedBy is the attribution of the request (HR-5).
	RequestedBy string

	// RL-1 durable witness identifiers, embedded from the replay request so
	// lineage never dangles after the transient request expires.
	SignalID   string
	EventID    string
	Source     string
	Subjects   []stimulus.SignalSubject
	SignalType string

	// Retention is the record's retention class — always RET-3 Historical
	// (the outcome record bears the F-8 replay guarantee).
	Retention family.RetentionClass
	// Stage is the lifecycle stage — always ReplayStageCompleted.
	Stage string

	// ChainDigest is the derived digest of the replayed execution chain
	// (Candidate → Decision → Execution → Compensation) for execution
	// targets; empty for candidate targets.
	ChainDigest string
	// ReplayedCandidateID cites the candidate at the head of the replayed
	// chain (execution targets) or the reproduced candidate (candidate
	// targets).
	ReplayedCandidateID string
	// Detail carries the recorded explanation of the assignment.
	Detail string
	// At is the outcome timestamp (stamped by the ledger's injectable clock).
	At time.Time
}

// ————— replay ledger (WS-E-7-D1 provider) —————

// ReplayLedger is the durable provider of the replay outcome ledger
// (WS-E-7-D1). Providers own storage mechanisms (RETENTION-DISPOSITION-01
// §8). RecordReplay enforces the RL-1 durable witness floor, the closed
// outcome space, the Completed-stage rule, the RET-3 Historical floor, replay
// identity derivation and duplicate refusal on every accepted record.
type ReplayLedger interface {
	RecordReplay(ctx context.Context, record ReplayOutcomeRecord) error
	Entries() []ReplayOutcomeRecord
}

// MemoryReplayLedger is the deterministic in-memory ReplayLedger provider:
// append-only, replayable by enumeration, auditable by inspection.
type MemoryReplayLedger struct {
	mu      sync.Mutex
	entries []ReplayOutcomeRecord
	clock   func() time.Time
}

// ReplayLedgerOption configures a MemoryReplayLedger.
type ReplayLedgerOption func(*MemoryReplayLedger)

// WithReplayClock injects the clock used to stamp outcomes that arrive
// without a timestamp. Injected clocks keep replay evidence deterministic
// (AC-E7-6; RAT-E7-G7).
func WithReplayClock(clock func() time.Time) ReplayLedgerOption {
	return func(l *MemoryReplayLedger) {
		if clock != nil {
			l.clock = clock
		}
	}
}

// NewMemoryReplayLedger builds an empty replay ledger. The default clock is
// time.Now.
func NewMemoryReplayLedger(opts ...ReplayLedgerOption) *MemoryReplayLedger {
	l := &MemoryReplayLedger{clock: time.Now}
	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}
	return l
}

// RecordReplay appends one durable replay outcome after enforcing the rules
// of record:
//
//   - RL-1 durable witness — lineage is mandatory (RAT-E7-F3);
//   - lawful target kind, target identity and attribution (RAT-E7-F4);
//   - the closed RO-1..RO-5 outcome space (RAT-E7-F6);
//   - the Completed stage — assignment is never bypassed (RAT-E7-F5);
//   - the RET-3 Historical floor — outcomes, not requests, bear the
//     F-8 replay guarantee (RL-2);
//   - replay identity re-derivation — fabrication refused (RAT-E7-F6);
//   - duplicate replay identity refused — the outcome of record is
//     preserved, never silently overwritten (RAT-E7-D5).
func (l *MemoryReplayLedger) RecordReplay(_ context.Context, record ReplayOutcomeRecord) error {
	if err := validateLineage(record.SignalID, record.EventID, record.Source, len(record.Subjects)); err != nil {
		return err
	}
	if record.TargetKind != ReplayTargetCandidate && record.TargetKind != ReplayTargetExecution {
		return store.ET1("replay-ledger", RuleWSER7D1, "TargetKind",
			fmt.Sprintf("replay outcome cites target kind %q — the target kinds of record are %s and %s (WS-E7-D1)", record.TargetKind, ReplayTargetCandidate, ReplayTargetExecution))
	}
	if record.TargetID == "" || record.ReplayID == "" || strings.TrimSpace(record.RequestedBy) == "" {
		return store.ET1("replay-ledger", RuleWSER7D1, "Identity",
			"replay outcome without target identity, replay identity and attribution — no anonymous or unidentifiable replay outcome (HR-5; RAT-E7-F4)")
	}
	if !replayOutcomeClassLawful(record.OutcomeClass) {
		return store.ET1("replay-ledger", RuleWSER7X1, "OutcomeClass",
			fmt.Sprintf("replay outcome class %q is outside the closed RO-1..RO-5 space of record — replay may never record an unclassified outcome (RAT-E7-F6)", record.OutcomeClass))
	}
	if record.Stage != ReplayStageCompleted {
		return store.ET1("replay-ledger", RuleWSER7X1, "Stage",
			fmt.Sprintf("replay outcome at stage %q — outcome assignment may never be bypassed; only %s outcomes are recordable (RAT-E7-F5)", record.Stage, ReplayStageCompleted))
	}
	if record.Retention != family.RetentionHistorical {
		return store.ET1("replay-ledger", RuleWSER7X1, "Retention",
			"replay outcome below the RET-3 Historical floor — the outcome record, not the transient request, bears the F-8 replay guarantee (RL-2)")
	}
	derived := deriveReplayIdentity(record.TargetKind, record.TargetID, record.RequestedBy, record.SignalType, record.EventID, record.Subjects)
	if record.ReplayID != derived {
		return store.ET1("replay-ledger", RuleWSER7R1, "ReplayID",
			fmt.Sprintf("replay identity %q does not reproduce from the recorded request lineage (%q) — replay would fabricate the replay identity (RAT-E7-F6)", record.ReplayID, derived))
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, existing := range l.entries {
		if existing.ReplayID == record.ReplayID {
			return store.ET1("replay-ledger", RuleWSER7X1, "ReplayID",
				fmt.Sprintf("duplicate replay identity %s — the outcome of record is preserved, never silently overwritten (RAT-E7-D5)", record.ReplayID))
		}
	}
	if record.Subjects != nil {
		record.Subjects = append([]stimulus.SignalSubject(nil), record.Subjects...)
	}
	if record.At.IsZero() {
		record.At = l.clock()
	}
	l.entries = append(l.entries, record)
	return nil
}

// Entries returns the ledger entries in append order — the replayable,
// auditable history of the replay estate.
func (l *MemoryReplayLedger) Entries() []ReplayOutcomeRecord {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]ReplayOutcomeRecord(nil), l.entries...)
}

// ————— replay outcome of a request (WS-E-7-D1) —————

// ReplayOutcome is the outcome of one replay request: the outcome of record
// (pre-existing or freshly assigned) and whether the request collapsed onto
// it (HR-6 idempotency).
type ReplayOutcome struct {
	Outcome    ReplayOutcomeRecord
	Suppressed bool
	Detail     string
}

// RequestReplay requests the replay of a replayable artefact of record
// (AC-E7-1). The flow of record:
//
//  1. the request is validated (CXL-1; RL-1 lineage; lawful target kind,
//     target identity and attribution — every refusal leaves nothing
//     recorded, RAT-E7-F3);
//  2. a duplicate request collapses onto the replay outcome of record (HR-6;
//     RAT-E7-D1, RAT-E7-D4) and the collapse is recorded as a
//     ReplaySuppressed dispatch-ledger disposition — never a silent drop;
//  3. otherwise the request dispatches into F-8 as a ReplayRequested signal
//     with Source forced to Replay (ADDENDUM-05 §10 — replay observation is
//     never conflatable with Historical observation) and the runtime replay
//     handler of record executes the replay behaviour;
//  4. the assigned outcome of record is returned; a replay that produced no
//     outcome of record is a loud refusal — no silent replay loss (AC-E7-6).
func (rt *Runtime) RequestReplay(ctx context.Context, req ReplayRequest) (ReplayOutcome, error) {
	if ctx == nil {
		return ReplayOutcome{}, store.ET1("replay-behaviour", "CXL-1", "Context", "replay request requires a context (CXL-1)")
	}
	// RL-1: the request itself must carry lineage before any behaviour
	// executes; a lineage-less request is refused with nothing recorded
	// (RAT-E7-F3).
	if err := validateLineage(req.SignalID, req.EventID, req.Source, len(req.Subjects)); err != nil {
		return ReplayOutcome{}, err
	}
	if req.TargetKind != ReplayTargetCandidate && req.TargetKind != ReplayTargetExecution {
		return ReplayOutcome{}, store.ET1("replay-behaviour", RuleWSER7D1, "TargetKind",
			fmt.Sprintf("replay request cites target kind %q — the target kinds of record are %s and %s (WS-E7-D1)", req.TargetKind, ReplayTargetCandidate, ReplayTargetExecution))
	}
	if strings.TrimSpace(req.TargetID) == "" {
		return ReplayOutcome{}, store.ET1("replay-behaviour", RuleWSER7D1, "TargetID",
			"replay request without a target identity — nothing to replay is recorded, never guessed (WS-E7-D1)")
	}
	if strings.TrimSpace(req.RequestedBy) == "" {
		return ReplayOutcome{}, store.ET1("replay-behaviour", RuleWSER7D1, "RequestedBy",
			"replay request without attribution — no anonymous replay (HR-5; RAT-E7-F4)")
	}
	replayID := deriveReplayIdentity(req.TargetKind, req.TargetID, req.RequestedBy, stimulus.SignalReplayRequested, req.EventID, req.Subjects)

	// HR-6 idempotency: one replay outcome per target. The collapse is a
	// recorded F-5 runtime fact (RET-3) — never a silent drop (RAT-E7-D1,
	// RAT-E7-D4); the outcome of record is preserved (RAT-E7-D5).
	for _, existing := range rt.replays.Entries() {
		if existing.TargetKind != req.TargetKind || existing.TargetID != req.TargetID {
			continue
		}
		detail := fmt.Sprintf("replay of %s %s already carried by outcome %s; collapsed without re-execution (HR-6; RAT-E7-D1, RAT-E7-D4)", req.TargetKind, req.TargetID, existing.ReplayID)
		suppression := DispatchRecord{
			SignalID:     req.SignalID,
			EventID:      req.EventID,
			Source:       req.Source,
			SignalType:   stimulus.SignalReplayRequested,
			Subjects:     cloneSubjects(req.Subjects),
			OutcomeClass: family.OutcomeOperational,
			Disposition:  DispositionReplaySuppressed,
			Retention:    family.RetentionHistorical,
			Detail:       detail,
		}
		if err := rt.ledger.Record(ctx, suppression); err != nil {
			return ReplayOutcome{}, err
		}
		return ReplayOutcome{Outcome: existing, Suppressed: true, Detail: detail}, nil
	}

	// Replay dispatch into F-8. Source is forced to Replay: the replay
	// observation of record is never conflatable with Historical observation
	// (ADDENDUM-05 §10; guard-testable, TestWSER7GuardReplaySourceCarriage).
	env := stimulus.SignalEnvelope{
		SignalID:       req.SignalID,
		SignalType:     stimulus.SignalReplayRequested,
		SignalCategory: stimulus.CategoryRuntime,
		EventID:        req.EventID,
		Source:         stimulus.SourceReplay,
		Subjects:       cloneSubjects(req.Subjects),
		Metadata: map[string]any{
			"replay-target-kind":  req.TargetKind,
			"replay-target-id":    req.TargetID,
			"replay-requested-by": req.RequestedBy,
			"replay-id":           replayID,
		},
	}
	if _, err := rt.Dispatch(ctx, []stimulus.SignalEnvelope{env}); err != nil {
		return ReplayOutcome{}, err
	}
	for _, outcome := range rt.replays.Entries() {
		if outcome.ReplayID == replayID {
			return ReplayOutcome{Outcome: outcome}, nil
		}
	}
	return ReplayOutcome{}, store.ET1("replay-behaviour", RuleWSER7X1, "Outcome",
		fmt.Sprintf("replay %s of %s %s produced no outcome of record — no silent replay loss (AC-E7-6; RAT-E7-F5 posture)", replayID, req.TargetKind, req.TargetID))
}

// ————— runtime replay handler (WS-E-7-D2 dispatch model) —————

// ReplayHandler is the runtime-owned replay behaviour handler (WS-E-7-D2): it
// consumes ReplayRequested signals of the F-8 family, routes them to their
// target estate of record and records the assigned replay outcome.
//
// RI-1/RI-2 (commission §5): the handler never mutates knowledge and never
// creates governance — it re-derives recorded artefacts and records
// classified outcomes, nothing more. RI-6: every outcome embeds the request's
// RL-1 lineage. RO-5 discipline: a refused execution chain is recorded RO-5
// first, then its refusal propagates so the existing HR-8 machinery escalates
// one bounded hop to the dead-letter sink — replay never resolves the concern
// itself, and never self-authorises governance.
type ReplayHandler struct {
	rt *Runtime
}

// NewReplayHandler builds the replay behaviour handler over its runtime.
func NewReplayHandler(rt *Runtime) *ReplayHandler { return &ReplayHandler{rt: rt} }

// HandleSignal executes the replay behaviour for one ReplayRequested signal.
func (rh *ReplayHandler) HandleSignal(ctx context.Context, signal stimulus.SignalEnvelope) error {
	// RL-1: the replay carriage must itself carry lineage (RAT-E7-F3).
	if err := validateLineage(signal.SignalID, signal.EventID, signal.Source, len(signal.Subjects)); err != nil {
		return err
	}
	targetKind, _ := signal.Metadata["replay-target-kind"].(string)
	targetID, _ := signal.Metadata["replay-target-id"].(string)
	requestedBy, _ := signal.Metadata["replay-requested-by"].(string)
	if targetKind != ReplayTargetCandidate && targetKind != ReplayTargetExecution {
		return store.ET1("replay-behaviour", RuleWSER7D1, "TargetKind",
			fmt.Sprintf("replay dispatch cites target kind %q — the target kinds of record are %s and %s (WS-E7-D1)", targetKind, ReplayTargetCandidate, ReplayTargetExecution))
	}
	if strings.TrimSpace(targetID) == "" || strings.TrimSpace(requestedBy) == "" {
		return store.ET1("replay-behaviour", RuleWSER7D1, "Target",
			"replay dispatch without target identity and attribution (WS-E7-D1; RAT-E7-F4)")
	}
	replayID := deriveReplayIdentity(targetKind, targetID, requestedBy, signal.SignalType, signal.EventID, signal.Subjects)
	if stated, ok := signal.Metadata["replay-id"].(string); ok && stated != replayID {
		return store.ET1("replay-behaviour", RuleWSER7R1, "ReplayID",
			fmt.Sprintf("declared replay identity %q does not reproduce from the dispatch lineage (%q) — replay would fabricate the replay identity (RAT-E7-F6)", stated, replayID))
	}
	switch targetKind {
	case ReplayTargetCandidate:
		// The candidate path mirrors produceCandidates: it holds the runtime
		// lock for its whole body (emitters already run under the lock in
		// production) and never dispatches inside the lock.
		rh.rt.mu.Lock()
		defer rh.rt.mu.Unlock()
		return rh.replayCandidateLocked(ctx, signal, targetKind, targetID, requestedBy, replayID)
	default:
		// The execution path must NOT hold the runtime lock: chain replay
		// locks internally (ReplayExecutionChain).
		return rh.replayExecution(ctx, signal, targetKind, targetID, requestedBy, replayID)
	}
}

// record builds and records one completed replay outcome over the dispatch
// lineage.
func (rh *ReplayHandler) record(ctx context.Context, signal stimulus.SignalEnvelope, replayID, targetKind, targetID, requestedBy, class, detail, chainDigest, replayedCandidateID string) error {
	return rh.rt.replays.RecordReplay(ctx, ReplayOutcomeRecord{
		ReplayID:            replayID,
		TargetKind:          targetKind,
		TargetID:            targetID,
		OutcomeClass:        class,
		RequestedBy:         requestedBy,
		SignalID:            signal.SignalID,
		EventID:             signal.EventID,
		Source:              signal.Source,
		Subjects:            cloneSubjects(signal.Subjects),
		SignalType:          signal.SignalType,
		Retention:           family.RetentionHistorical,
		Stage:               ReplayStageCompleted,
		ChainDigest:         chainDigest,
		ReplayedCandidateID: replayedCandidateID,
		Detail:              detail,
	})
}

// replayCandidateLocked re-derives a candidate of record through its handler
// of record and classifies the result (WS-E-7-D3). Candidate targets assign
// RO-1, RO-2, RO-3 and RO-4.
//
// Derivation mirror disclosure: the derived candidate is rebuilt through a
// disclosed mirror of the WS-E-3 production derivation (candidate.go remains
// untouched — the accepted WS-E-3..6 estates are fixed inputs); the
// tightening path is a shared-derivation-helper refactor in a future
// workstream.
func (rh *ReplayHandler) replayCandidateLocked(ctx context.Context, signal stimulus.SignalEnvelope, targetKind, targetID, requestedBy, replayID string) error {
	entries := rh.rt.candidates.Entries()
	var recorded *ReviewCandidate
	for i := range entries {
		if entries[i].CandidateID == targetID {
			recorded = &entries[i]
			break
		}
	}
	if recorded == nil {
		// RO-4: the replay could not complete — recorded lawfully, never
		// silently (RAT-E7-D2).
		return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeFailed,
			fmt.Sprintf("replay could not complete: no candidate of record for %s (RAT-E7-D2)", targetID), "", "")
	}
	handler, ok := rh.rt.handlerForDelivery(recorded.Handler)
	if !ok {
		return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeFailed,
			fmt.Sprintf("replay could not complete: candidate %s cites handler %q with no runtime binding of record (RAT-E7-D2)", recorded.CandidateID, recorded.Handler), "", recorded.CandidateID)
	}
	emitter, ok := handler.(CandidateEmitter)
	if !ok {
		return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeFailed,
			fmt.Sprintf("replay could not complete: handler %q of candidate %s carries no CandidateEmitter capability (RAT-E7-D2)", recorded.Handler, recorded.CandidateID), "", recorded.CandidateID)
	}

	// The replay envelope re-carries the recorded candidate's lineage with
	// Source forced to Replay (ADDENDUM-05 §10) and the replay linkage.
	replayEnv := stimulus.SignalEnvelope{
		SignalID:       recorded.SignalID,
		SignalType:     recorded.SignalType,
		SignalCategory: stimulus.CategoryRuntime,
		EventID:        recorded.EventID,
		Source:         stimulus.SourceReplay,
		Subjects:       cloneSubjects(recorded.Subjects),
		Metadata:       map[string]any{"replay-of": recorded.CandidateID},
	}
	proposal := emitter.ProposeCandidate(replayEnv)
	if proposal == nil {
		// RO-3: the handler of record abstained where recorded candidacy
		// exists — a materially different result, recorded and never
		// corrected (replay would otherwise fabricate the candidacy).
		return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeDiverged,
			fmt.Sprintf("replay diverged: handler %q abstained on replay where recorded candidacy %s exists; divergence is recorded, never corrected (RO-3)", recorded.Handler, recorded.CandidateID), "", recorded.CandidateID)
	}
	if err := validateProposal(proposal); err != nil {
		return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeDiverged,
			fmt.Sprintf("replay diverged: replayed proposal refused (%v); divergence is recorded, never corrected (RO-3)", err), "", recorded.CandidateID)
	}
	// WS-E-4/WS-E-5: a nominated replay proposal must still satisfy the
	// nomination rules of record — the validators depend on the envelope's
	// signal type, not its Source, so the Replay carriage is safe.
	if proposal.ReEvaluation != nil {
		if err := validateNominatedTrigger(rh.rt.reg, replayEnv, proposal.ReEvaluation); err != nil {
			return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeDiverged,
				fmt.Sprintf("replay diverged: replayed re-evaluation nomination refused (%v); divergence is recorded, never corrected (RO-3)", err), "", recorded.CandidateID)
		}
	}
	if proposal.Maturity != nil {
		if err := validateMaturityNomination(rh.rt.reg, recorded.Handler, replayEnv, proposal.Maturity); err != nil {
			return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeDiverged,
				fmt.Sprintf("replay diverged: replayed maturity nomination refused (%v); divergence is recorded, never corrected (RO-3)", err), "", recorded.CandidateID)
		}
	}

	// Identity re-derivation over the replay envelope's lineage.
	trigger := deriveTriggerDigest(replayEnv.SignalType, replayEnv.EventID, replayEnv.Subjects)
	candidateID := deriveCandidateID(FamilyReview, trigger)
	if candidateID != recorded.CandidateID {
		return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeDiverged,
			fmt.Sprintf("replay diverged: derived candidate identity %q does not reproduce the recorded identity %q; divergence is recorded, never corrected (RO-3; RAT-E7-F6 posture)", candidateID, recorded.CandidateID), "", recorded.CandidateID)
	}

	// The derived candidate mirrors the WS-E-3 production struct (including
	// the recorded handler identity — the emitter was resolved through it).
	derived := ReviewCandidate{
		CandidateID:   candidateID,
		Family:        FamilyReview,
		Status:        CandidateStatusGovernanceIntake,
		SignalID:      replayEnv.SignalID,
		EventID:       replayEnv.EventID,
		Source:        replayEnv.Source,
		Subjects:      cloneSubjects(replayEnv.Subjects),
		SignalType:    replayEnv.SignalType,
		Handler:       recorded.Handler,
		TriggerDigest: trigger,
		Attribution:   proposal.Attribution,
		Rationale:     proposal.Rationale,
		Metadata:      cloneCandidateMetadata(proposal.Metadata),
		ReEvaluation:  cloneNomination(proposal.ReEvaluation),
		Maturity:      cloneMaturityNomination(proposal.Maturity),
		GovernanceIntake: GovernanceIntake{
			IntakeID:    deriveIntakeID(candidateID),
			CandidateID: candidateID,
			Disposition: IntakeDispositionRecorded,
		},
	}

	// Classification (WS-E-7-D3): an explicit field-by-field comparison. The
	// ledger-stamped timestamps (CreatedAt, GovernanceIntake.At) and the
	// normalised Source (the Replay carriage) are excluded — a replay is
	// expected to carry its own carriage.
	class, field := classifyCandidateReplay(*recorded, derived)
	if class == ReplayOutcomeReproduced {
		return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeReproduced,
			"replay reproduced the candidacy of record from identical inputs, runtime and output (RO-1)", "", recorded.CandidateID)
	}
	return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeEquivalent,
		fmt.Sprintf("replay equivalent: field %q differs from the candidate of record — semantically equivalent output over different runtime artefacts; divergence disclosed, never corrected (RO-2)", field), "", recorded.CandidateID)
}

// classifyCandidateReplay compares a recorded candidate against its replayed
// derivation field-by-field in a deterministic order, returning the outcome
// class (RO-1 when every field reproduces; RO-2 with the first differing
// field otherwise). Source is excluded (normalised Replay carriage) as are
// the ledger-stamped timestamps.
func classifyCandidateReplay(recorded, derived ReviewCandidate) (string, string) {
	type cmp struct {
		field string
		equal bool
	}
	var cmps []cmp
	add := func(field string, equal bool) { cmps = append(cmps, cmp{field, equal}) }
	add("SignalID", recorded.SignalID == derived.SignalID)
	add("EventID", recorded.EventID == derived.EventID)
	add("SignalType", recorded.SignalType == derived.SignalType)
	add("Subjects", reflect.DeepEqual(recorded.Subjects, derived.Subjects))
	add("Family", recorded.Family == derived.Family)
	add("Status", recorded.Status == derived.Status)
	add("Handler", recorded.Handler == derived.Handler)
	add("TriggerDigest", recorded.TriggerDigest == derived.TriggerDigest)
	add("Attribution", recorded.Attribution == derived.Attribution)
	add("Rationale", recorded.Rationale == derived.Rationale)
	add("Metadata", reflect.DeepEqual(recorded.Metadata, derived.Metadata))
	add("ReEvaluation", reflect.DeepEqual(recorded.ReEvaluation, derived.ReEvaluation))
	add("Maturity", reflect.DeepEqual(recorded.Maturity, derived.Maturity))
	add("GovernanceIntake.IntakeID", recorded.GovernanceIntake.IntakeID == derived.GovernanceIntake.IntakeID)
	add("GovernanceIntake.Disposition", recorded.GovernanceIntake.Disposition == derived.GovernanceIntake.Disposition)
	for _, c := range cmps {
		if !c.equal {
			return ReplayOutcomeEquivalent, c.field
		}
	}
	return ReplayOutcomeReproduced, ""
}

// replayExecution re-derives an executed governance consequence of record in
// RSQ-1 order and classifies the result (WS-E-7-D3). Execution targets assign
// RO-1, RO-4 and RO-5; RO-2 is unreachable (disclosed — chain replay is
// identity-derived: it reproduces or refuses).
//
// Lock discipline: this path must not hold the runtime lock —
// ReplayExecutionChain locks internally.
func (rh *ReplayHandler) replayExecution(ctx context.Context, signal stimulus.SignalEnvelope, targetKind, targetID, requestedBy, replayID string) error {
	entries := rh.rt.executions.Entries()
	var recorded *ExecutionRecord
	for i := range entries {
		if entries[i].ExecutionID == targetID {
			recorded = &entries[i]
			break
		}
	}
	if recorded == nil {
		// RO-4: the replay could not complete — recorded lawfully, never
		// silently (RAT-E7-D2).
		return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeFailed,
			fmt.Sprintf("replay could not complete: no execution of record for %s (RAT-E7-D2)", targetID), "", "")
	}
	chain, err := ReplayExecutionChain(rh.rt, *recorded)
	if err != nil {
		// RO-5: the replay generated a governance concern. The concern is
		// recorded first, then the refusal propagates so the existing HR-8
		// machinery escalates one bounded hop to the dead-letter sink — the
		// DeadLettered disposition is the concern trigger of record. Replay
		// never resolves the concern itself (commission §5; RI-1/RI-2).
		if rerr := rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeEscalated,
			fmt.Sprintf("replay escalated a governance concern: %v (RO-5)", err), "", ""); rerr != nil {
			return rerr
		}
		return err
	}
	return rh.record(ctx, signal, replayID, targetKind, targetID, requestedBy, ReplayOutcomeReproduced,
		"execution chain replayed in RSQ-1 order: Candidate → Decision → Execution → Outcome (RO-1)", deriveChainDigest(chain), recorded.CandidateID)
}

// deriveChainDigest derives the chain digest of record for an execution
// replay: a deterministic digest over the chain's candidate, decision,
// execution and compensation identities (RAT-E7-G7 determinism).
func deriveChainDigest(chain ExecutionChain) string {
	h := sha256.New()
	digestLine(h, "chain-candidate", chain.Candidate.CandidateID)
	digestLine(h, "chain-decision", chain.Decision.DecisionID)
	digestLine(h, "chain-execution", chain.Execution.ExecutionID)
	for _, c := range chain.Compensation {
		digestLine(h, "chain-compensation", c.CandidateID)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ————— runtime contract of record (WS-E-7-D2) —————

// replayContractName is the registry name of the runtime-owned replay
// behaviour contract (distinct from review fixtures by design: the contract
// name is the registry identity of record, review Condition C-1).
const replayContractName = "RUNTIME-REPLAY"

// replayContract returns the handler contract of the runtime replay
// behaviour. It conforms to the F-8 family matrix: Observer class, Operat-
// ional outcome (F-8 permits Observational and Operational; replay never
// produces candidacy or governance), durable RET-3 ledger records with full
// RL-1 lineage, and a replay requirement honouring the F-8 HISTORICAL
// guarantee.
func replayBehaviourContract() family.HandlerContract {
	return family.HandlerContract{
		Name:              replayContractName,
		Class:             family.ClassObserver,
		Families:          []string{"F-8"},
		SignalTypes:       []string{stimulus.SignalReplayRequested},
		OutcomeClass:      family.OutcomeOperational,
		DurableOutcomes:   true,
		LineageFields:     append([]string(nil), family.RL1MinimumIdentifiers...),
		Attribution:       "Preserved from replay request (HR-5)",
		ReplayRequirement: family.GuaranteeHistorical,
		ReplaySemantics:   "Replay outcome records are RET-3 Historical and immutable of record; requests are RET-1 transient — duplicates collapse onto the outcome of record (HR-6; RAT-E7-D5)",
		ExplicitFailure:   true,
		Escalation:        "Replay never self-authorises governance: a refused chain is recorded RO-5 and escalates one bounded hop to the dead-letter sink as the concern trigger of record (HR-8)",
	}
}

// ————— outcome catalogue (WS-E-7-D7) —————

// ReplayOutcomeRow is one row of the replay outcome catalogue of record
// (WS-E-7-D7): the class, its DG-10 meaning, its retention and replay
// classes, its lifecycle rule and its target assignment.
type ReplayOutcomeRow struct {
	OutcomeClass   string
	Name           string
	Meaning        string
	RetentionClass family.RetentionClass
	ReplayClass    family.ReplayGuarantee
	LifecycleRule  string
	Assignment     string
}

// ReplayOutcomeCatalogue returns the complete replay outcome catalogue of
// record — no blank rows, no invented classes (AC-E7-7; RAT-E7-G6).
func ReplayOutcomeCatalogue() []ReplayOutcomeRow {
	return []ReplayOutcomeRow{
		{
			OutcomeClass: ReplayOutcomeReproduced, Name: "Reproduced",
			Meaning:        "replay reproduced the recorded artefact from identical inputs, runtime and output (DG-10-COMMISSION-ADDENDUM-04 RO-1)",
			RetentionClass: family.RetentionHistorical, ReplayClass: family.GuaranteeHistorical,
			LifecycleRule: "immutable outcome of record; duplicate requests collapse onto it without re-execution (HR-6; RAT-E7-D1, RAT-E7-D4)",
			Assignment:    "Candidate and Execution targets",
		},
		{
			OutcomeClass: ReplayOutcomeEquivalent, Name: "Equivalent",
			Meaning:        "replay produced semantically equivalent output over different runtime artefacts; the differing field is disclosed, never corrected (DG-10-COMMISSION-ADDENDUM-04 RO-2)",
			RetentionClass: family.RetentionHistorical, ReplayClass: family.GuaranteeHistorical,
			LifecycleRule: "immutable outcome of record; the disclosure is part of the record of the replay",
			Assignment:    "Candidate targets only (disclosed: chain replay is identity-derived, so an execution chain reproduces or refuses)",
		},
		{
			OutcomeClass: ReplayOutcomeDiverged, Name: "Diverged",
			Meaning:        "replay produced a materially different result; divergence is recorded and disclosed, never corrected (DG-10-COMMISSION-ADDENDUM-04 RO-3)",
			RetentionClass: family.RetentionHistorical, ReplayClass: family.GuaranteeHistorical,
			LifecycleRule: "immutable outcome of record; divergence is never auto-corrected and never silently accepted",
			Assignment:    "Candidate targets only",
		},
		{
			OutcomeClass: ReplayOutcomeFailed, Name: "Failed",
			Meaning:        "replay could not complete (DG-10-COMMISSION-ADDENDUM-04 RO-4)",
			RetentionClass: family.RetentionHistorical, ReplayClass: family.GuaranteeHistorical,
			LifecycleRule: "immutable outcome of record; the recorded failure is the replay outcome — never a silent termination",
			Assignment:    "Candidate and Execution targets",
		},
		{
			OutcomeClass: ReplayOutcomeEscalated, Name: "Escalated",
			Meaning:        "replay generated a governance concern: recorded, then escalated one bounded hop to the dead-letter sink (DG-10-COMMISSION-ADDENDUM-04 RO-5; HR-8)",
			RetentionClass: family.RetentionHistorical, ReplayClass: family.GuaranteeHistorical,
			LifecycleRule: "immutable outcome of record; the DeadLettered disposition is the concern trigger of record — replay never resolves the concern itself",
			Assignment:    "Execution targets only",
		},
	}
}

// ————— audit (WS-E-7-D5) —————

// ReplayAuditReport is the deterministic replay audit report (WS-E-7-D5):
// the replay estate audited against identity derivation, lineage, the closed
// outcome space, dispatch-trail pairing, suppression pairing and escalation
// pairing. Findings compose in deterministic order.
type ReplayAuditReport struct {
	Replays  int
	Findings []family.Finding
}

// Defects returns the audit findings that block acceptance.
func (r ReplayAuditReport) Defects() []family.Finding {
	return findingsExcludingDisclosures(r.Findings)
}

// Disclosures returns the declared scope disclosures of the report.
func (r ReplayAuditReport) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range r.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// AuditReplays audits the runtime's replay estate (AC-E7-5; Gate D posture).
// Lock discipline: this function must not hold the runtime lock — execution
// chain replay locks internally.
func AuditReplays(rt *Runtime) ReplayAuditReport {
	replays := rt.replays.Entries()
	var findings []family.Finding
	defect := func(rule, subject, detail string) {
		findings = append(findings, family.Finding{
			Kind: family.KindConformanceDefect, Section: SectionReplay, Rule: rule, Subject: subject, Detail: detail,
		})
	}

	seen := map[string]bool{}
	for _, r := range replays {
		// Replay identity re-derivation (WS-E7-R1; RAT-E7-F6).
		if derived := deriveReplayIdentity(r.TargetKind, r.TargetID, r.RequestedBy, r.SignalType, r.EventID, r.Subjects); r.ReplayID != derived {
			defect(RuleWSER7R1, r.ReplayID,
				fmt.Sprintf("replay identity %q does not reproduce from recorded lineage (%q) (RAT-E7-F6)", r.ReplayID, derived))
		}
		// RL-1 durable witness re-check.
		if err := validateLineage(r.SignalID, r.EventID, r.Source, len(r.Subjects)); err != nil {
			defect("RL-1", r.ReplayID, err.Error())
		}
		// Closed outcome space, completed stage and retention floor
		// (WS-E7-X1; RAT-E7-F5, RAT-E7-F6).
		if !replayOutcomeClassLawful(r.OutcomeClass) {
			defect(RuleWSER7X1, r.ReplayID,
				fmt.Sprintf("outcome class %q outside the closed RO-1..RO-5 space of record (RAT-E7-F6)", r.OutcomeClass))
		}
		if r.Stage != ReplayStageCompleted {
			defect(RuleWSER7X1, r.ReplayID,
				fmt.Sprintf("outcome stage %q — outcome assignment was bypassed (RAT-E7-F5)", r.Stage))
		}
		if r.Retention != family.RetentionHistorical {
			defect(RuleWSER7X1, r.ReplayID,
				"outcome retention below the RET-3 Historical floor (RL-2)")
		}
		// Duplicate replay identity (RAT-E7-D5).
		if seen[r.ReplayID] {
			defect(RuleWSER7X1, r.ReplayID,
				"duplicate replay identity — the outcome of record was overwritten or re-recorded (RAT-E7-D5)")
		}
		seen[r.ReplayID] = true

		// Execution targets: the chain must still replay and the recorded
		// chain digest must reproduce (WS-E7-R1; RAT-E7-G7). The re-run is a
		// verification of RO-1 reproduction only: RO-4 records the lawful
		// absence of the artefact of record and RO-5 records the lawful
		// escalation of a refused chain — re-running those refusals would
		// defect the estate's own posture of record (RO-5 escalation pairing
		// below carries the concern trigger of record).
		if r.TargetKind == ReplayTargetExecution {
			switch r.OutcomeClass {
			case ReplayOutcomeReproduced:
				entries := rt.executions.Entries()
				var exec *ExecutionRecord
				for i := range entries {
					if entries[i].ExecutionID == r.TargetID {
						exec = &entries[i]
						break
					}
				}
				if exec == nil {
					defect(RuleWSER7R1, r.ReplayID,
						fmt.Sprintf("replay outcome records RO-1 reproduction but cites %q — no execution of record (RAT-E7-G7)", r.TargetID))
					break
				}
				chain, err := ReplayExecutionChain(rt, *exec)
				if err != nil {
					defect(RuleWSER7R1, r.ReplayID,
						fmt.Sprintf("execution chain replay refused: %v", err))
				} else if got := deriveChainDigest(chain); r.ChainDigest != got {
					defect(RuleWSER7R1, r.ReplayID,
						fmt.Sprintf("chain digest %q does not reproduce from the chain of record (%q) (RAT-E7-G7)", r.ChainDigest, got))
				}
			case ReplayOutcomeDiverged, ReplayOutcomeEquivalent:
				// Unreachable for execution targets (disclosed in the
				// WS-E-7-D7 catalogue): chain replay is identity-derived —
				// it reproduces or refuses.
				defect(RuleWSER7X1, r.ReplayID,
					fmt.Sprintf("execution-target outcome class %q is unreachable of record (WS-E7-D7)", r.OutcomeClass))
			}
		}

		// Dispatch-trail pairing: every outcome has its Delivered
		// ReplayRequested carriage of record (WS-E7-A1) — except RO-5, whose
		// carriage of record is the Failed attempt escalated to the
		// DeadLettered concern trigger paired below (HR-8).
		if r.OutcomeClass != ReplayOutcomeEscalated {
			paired := false
			for _, rec := range rt.ledger.Entries() {
				if rec.Disposition == DispositionDelivered && rec.SignalType == stimulus.SignalReplayRequested && rec.SignalID == r.SignalID {
					paired = true
					break
				}
			}
			if !paired {
				defect(RuleWSER7A1, r.ReplayID,
					fmt.Sprintf("replay outcome %s carries no Delivered ReplayRequested dispatch record of record (WS-E7-A1)", r.ReplayID))
			}
		}

		// RO-5 escalation pairing: the concern trigger of record is the
		// DeadLettered disposition over the same event lineage (HR-8).
		if r.OutcomeClass == ReplayOutcomeEscalated {
			escalated := false
			for _, rec := range rt.ledger.Entries() {
				if rec.Disposition == DispositionDeadLettered && rec.EventID == r.EventID {
					escalated = true
					break
				}
			}
			if !escalated {
				defect(RuleWSER7A1, r.ReplayID,
					"RO-5 outcome without its DeadLettered concern trigger of record (HR-8; WS-E7-A1)")
			}
		}
	}

	// Suppression pairing: every ReplaySuppressed disposition cites a replay
	// target of record (WS-E7-A1; RAT-E7-D4).
	for _, rec := range rt.ledger.Entries() {
		if rec.Disposition != DispositionReplaySuppressed {
			continue
		}
		paired := false
		for _, r := range replays {
			if r.TargetID != "" && strings.Contains(rec.Detail, r.TargetID) {
				paired = true
				break
			}
		}
		if !paired {
			defect(RuleWSER7A1, rec.SignalID,
				"ReplaySuppressed disposition citing no replay target of record (WS-E7-A1)")
		}
	}

	return ReplayAuditReport{Replays: len(replays), Findings: findings}
}

// ————— verification (WS-E-7-D6) —————

// ReplayVerification is the deterministic replay conformance report
// (WS-E-7-D6 Replay Verification Report): the audit findings plus the WS-E-7
// scope disclosures, over a snapshot of the replay ledger.
type ReplayVerification struct {
	Replays  []ReplayOutcomeRecord
	Findings []family.Finding
}

// Defects returns the verification findings that block acceptance.
func (v ReplayVerification) Defects() []family.Finding {
	return findingsExcludingDisclosures(v.Findings)
}

// Disclosures returns the declared scope disclosures of the verification.
func (v ReplayVerification) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range v.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// VerifyReplays verifies the runtime's replay estate (AC-E7-1..15 evidence):
// outcome closure, replay safety, lineage, dispatch pairing and the
// governance boundary. Identical runtimes produce identical reports.
func VerifyReplays(rt *Runtime) ReplayVerification {
	audit := AuditReplays(rt)
	findings := append([]family.Finding(nil), audit.Findings...)
	findings = append(findings,
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionReplay,
			Rule:    RuleWSER7R1,
			Subject: "Candidate Derivation Mirror",
			Detail:  "candidate replay re-derives candidacy through a disclosed mirror of the WS-E-3 production derivation (candidate.go untouched — the accepted WS-E-3..6 estates are fixed inputs); the tightening path is a shared-derivation-helper refactor in a future workstream",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionReplay,
			Rule:    RuleWSER7X1,
			Subject: "RO-5 Escalation Posture",
			Detail:  "a refused execution chain is recorded RO-5 first, then propagates so the bounded HR-8 machinery escalates one hop to the dead-letter sink — replay never self-authorises governance; the DeadLettered disposition is the concern trigger of record",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionReplay,
			Rule:    RuleWSER7X1,
			Subject: "RO-2 Assignment",
			Detail:  "RO-2 Equivalent is reachable only for Candidate targets: chain replay is identity-derived, so an execution chain reproduces or refuses — RO-2 is unreachable for Execution targets (disclosed in the WS-E-7-D7 catalogue)",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionReplay,
			Rule:    RuleWSER7D1,
			Subject: "Replay Ledger Provider",
			Detail:  "the in-memory MemoryReplayLedger provider is carried from the WS-E-2 provider split (WS-E-2 review F-4 posture); store-backed providers implement the same ReplayLedger interface in later milestones",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionReplay,
			Rule:    RuleWSER7D1,
			Subject: "Serial Deterministic Posture",
			Detail:  "the serial deterministic dispatch posture is carried from the WS-E-2 review F-2 disclosure; replayability and auditability remain strengthened by the posture",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionReplay,
			Rule:    RuleWSER7X1,
			Subject: "Capability Map CP-1..CP-4",
			Detail:  "WS-E-5-D6 capability-map treatment of record: CP-1 Retention & Replay Conformance Surveillance consumed partially (this verification and audit estate); CP-2 Escalation & Dead-Letter Evolution Behaviour boundary-observed (RO-5 escalation posture, estate unchanged); CP-3 Family & Contract Lifecycle Behaviour and CP-4 Suppression & De-duplication Aggregate Lifecycle remain future WS-E concerns (commission §14)",
		},
	)
	return ReplayVerification{Replays: rt.replays.Entries(), Findings: findings}
}

// ————— readiness (WS-E-7 estate gates, in executable form) —————

// ReplayGate is one acceptance-gate readiness determination of the WS-E-7
// estate (commission §15 acceptance gate). The executor structures the
// commission's acceptance posture into five gates, disclosed as executor
// structuring in WS-E-7-D6.
type ReplayGate struct {
	Gate   string
	Name   string
	Status string
	Basis  string
}

// ReplayReadiness is the deterministic replay readiness report: the five
// acceptance gates of the estate, each derived from the verification findings
// of the runtime, plus those findings.
type ReplayReadiness struct {
	Gates    []ReplayGate
	Replays  int
	Findings []family.Finding
}

// Defects returns the readiness findings that block acceptance.
func (r ReplayReadiness) Defects() []family.Finding {
	return findingsExcludingDisclosures(r.Findings)
}

// Disclosures returns the declared scope disclosures of the report.
func (r ReplayReadiness) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range r.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// ReadinessReplays derives the WS-E-7 acceptance-gate readiness of the
// runtime's replay estate (AC-E7-1..15). A gate is READY when no blocking
// defect finding bears on its rules of record. Identical runtimes produce
// identical reports.
func ReadinessReplays(rt *Runtime) ReplayReadiness {
	ver := VerifyReplays(rt)
	rulesFor := map[string][]string{
		"A": {RuleWSER7D1},
		"B": {RuleWSER7D1},
		"C": {RuleWSER7X1},
		"D": {RuleWSER7A1, RuleWSER7R1},
		"E": {RuleWSER7D1, RuleWSER7X1, "RL-1"},
	}
	names := map[string]string{
		"A": "Replay Request",
		"B": "Replay Dispatch",
		"C": "Outcome Assignment",
		"D": "Lifecycle & Audit",
		"E": "Governance Boundary",
	}
	bases := map[string]string{
		"A": "replay requests validate lineage (RL-1), lawful target kinds and attribution before any replay behaviour executes (WS-E7-D1; RAT-E7-F3, RAT-E7-F4)",
		"B": "replay requests dispatch into F-8 with Replay source carriage (ADDENDUM-05 §10) and are executed by the runtime replay handler of record (WS-E7-D2; RAT-E7-G2)",
		"C": "outcomes assign only within the closed RO-1..RO-5 space at the Completed stage and the RET-3 Historical floor, exactly once per replay identity (WS-E7-X1; DG-10-DISPOSITION-01 §13; RAT-E7-F5, RAT-E7-F6)",
		"D": "replay identity re-derivation, chain digest verification, dispatch-trail pairing and suppression pairing (WS-E7-A1, WS-E7-R1; RL-1)",
		"E": "replay never mutates knowledge, never creates governance and never self-authorises authority: a refused chain escalates one bounded hop (HR-8); Runtime ≠ Governance preserved (commission §5, §15)",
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
	gates := make([]ReplayGate, 0, 5)
	for _, g := range []string{"A", "B", "C", "D", "E"} {
		status := "READY"
		if len(blocked[g]) > 0 {
			status = "NOT-READY"
		}
		basis := bases[g] + "; runtime evidence: " + fmt.Sprintf("%d replay outcome(s) of record", len(ver.Replays))
		if len(blocked[g]) > 0 {
			basis += "; blocking findings: " + strings.Join(blocked[g], "; ")
		}
		gates = append(gates, ReplayGate{Gate: g, Name: names[g], Status: status, Basis: basis})
	}
	return ReplayReadiness{
		Gates:    gates,
		Replays:  len(ver.Replays),
		Findings: ver.Findings,
	}
}
