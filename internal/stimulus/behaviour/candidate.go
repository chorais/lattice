package behaviour

// WS-E-3 Review Candidate Generation (commission
// AUTHORITY-ECOS-F-15-WS-E-3-COMMISSION-01, deliverables WS-E-3-D1..D6): the
// first behavioural milestone that produces Candidate outcomes under the
// adopted behavioural architecture.
//
// The governing behavioural law remains the universal chain
//
//	Stimulus → Signal → Handler → Classified Outcome
//
// and this milestone realises the first instance of its specialised branch
//
//	Stimulus → Signal → Handler → Candidate → Governance → Evolution
//
// exclusively for the F-4 Review family (commission §4: the first family
// where Candidate Production is Required rather than optional). Production
// is:
//
//	Lawful (RC-1) — candidates originate only from a lawful stimulus, a
//	  lawful signal and a lawful handler: production consults only handlers
//	  whose contract of record declares the Candidate class and whose signal
//	  routes to F-4, so a handler can never self-elevate its outcome class
//	  (HR-8 by construction).
//	Governance-eligible, never governance-approved (RC-3) — the candidate
//	  ledger records candidacy only at the GovernanceIntake status with the
//	  intake disposition Recorded; no approved, promoted, adopted or asserted
//	  state exists anywhere in the candidate type.
//	Non-governing (RC-4) — production may never approve, promote, adopt or
//	  assert anything: proposal kinds are allow-listed to Review candidacy
//	  and governance-reserved metadata keys are refused.
//	Lineage-bearing (RL-1) — every candidate embeds the durable witness
//	  identifiers of its transient triggering signal: SignalID, EventID,
//	  Source and Subjects, plus the runtime-derived trigger and candidate
//	  digests. Digests are derived by the runtime from the delivered
//	  envelope, never supplied by the handler, so replay reproduces them
//	  from lineage alone.
//	Idempotent (HR-6, AC-E3-9) — one candidate per trigger: a repeat
//	  proposal collapses onto the already-recorded candidate and the
//	  collapse is itself a recorded runtime outcome (CandidateSuppressed)
//	  — never a silent drop (AC-E3-10).
//	Replayable and auditable (AC-E3-5, AC-E3-6) — replay re-derives the
//	  candidate from its recorded lineage and refuses fabrication; audit
//	  cross-references every candidate against its triggering dispatch
//	  record. Replay never re-executes governance.
//
// Retention of candidates is RT-4 Authoritative per the F-4 family matrix
// (candidates carry lineage and audit). Observational de-duplications are
// carried as F-5 runtime facts at RET-3 on the dispatch ledger — the
// runtime records the collapse; the candidacy of record is the original
// candidate.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
	"github.com/chorais/lattice/internal/store"
)

// FamilyReview is the F-4 Review family — the sole lawful family of WS-E-3
// candidate production (commission §2, §4).
const FamilyReview = "F-4"

// CandidateKind is the kind of candidacy a proposal nominates. WS-E-3
// proposes Review candidacy only (RC-4: production may never approve,
// promote, adopt or assert anything).
type CandidateKind string

// CandidateKindReview is the only lawful proposal kind.
const CandidateKindReview CandidateKind = "Review"

// CandidateStatus is the lifecycle status of a Review candidate. The set is
// closed at exactly two values: candidacy and governance intake. No
// approved, promoted, adopted or asserted state exists — candidacy is
// governance-eligible, never governance-approved (RC-3), so the branch
// "candidate becomes governance outcome" is structurally impossible
// (commission §13 automatic failure conditions).
type CandidateStatus string

const (
	// CandidateStatusCandidate — produced, pre-intake (never persisted: the
	// runtime records candidates only once intake is derived).
	CandidateStatusCandidate CandidateStatus = "Candidate"
	// CandidateStatusGovernanceIntake — the candidate has entered governance
	// intake; the intake is a recorded handoff fact, not a governance
	// decision (RC-3). The only persistable status in WS-E-3.
	CandidateStatusGovernanceIntake CandidateStatus = "GovernanceIntake"
)

// IntakeDispositionRecorded is the governance intake disposition of record:
// the candidate has been recorded into governance intake and nothing more.
// No governance decision has been made (RC-3).
const IntakeDispositionRecorded = "Recorded"

// Candidate rules of record (WS-E-3 commission §6, §7; review act §6).
const (
	// RuleWSER3E1 — candidate production eligibility: production is F-4
	// Review-scoped and lawful-handler-scoped (RC-1; commission §2, §4).
	RuleWSER3E1 = "WS-E3-E1"
	// RuleWSER3R1 — replay fabrication: a replayed candidate whose recorded
	// lineage does not reproduce its recorded identity is refused, never
	// silently "fixed" (RAT-E3-F6).
	RuleWSER3R1 = "WS-E3-R1"
	// RuleWSER3A1 — audit cross-reference: every candidate must
	// cross-reference its triggering delivered dispatch record.
	RuleWSER3A1 = "WS-E3-A1"
)

// CandidateProposal is a handler's nomination of one review candidacy,
// produced by a CandidateEmitter during a delivered dispatch. The proposal
// carries only what the handler may lawfully contribute: the kind of
// candidacy, attribution (HR-5 — no anonymous candidacy), an optional
// rationale and non-governance metadata. Everything else — lineage, the
// trigger digest and the candidate identity — is derived by the runtime
// from the delivered envelope (RC-1), so a handler can neither fabricate
// lineage nor influence identity.
type CandidateProposal struct {
	// Kind is the nominated candidacy kind; only CandidateKindReview is
	// lawful (RC-4).
	Kind CandidateKind
	// Attribution preserves who is accountable for the nomination (HR-5).
	// Required — an empty attribution is refused.
	Attribution string
	// Rationale optionally records why the candidacy is nominated.
	Rationale string
	// Metadata optionally carries non-governance context. Keys reserved to
	// governance (approved, promoted, governance-decision, …) are refused
	// (RC-4): candidate production may never carry governance decisions.
	Metadata map[string]any
	// ReEvaluation optionally carries the WS-E-4 commissioned re-evaluation
	// trigger nomination. A nil nomination is plain WS-E-3 candidacy; a
	// non-nil nomination must be a trigger of record (WS-E4-T1) whose
	// routing family permits candidacy (WS-E4-P1).
	ReEvaluation *ReEvaluationNomination
	// Maturity optionally carries the WS-E-5 commissioned maturity
	// nomination (MaturityMightHaveIncreased posture over ME-1..ME-5
	// evidence). A nil nomination is plain WS-E-3 candidacy; a non-nil
	// nomination must satisfy the maturity eligibility rules (WS-E5-M1..M3).
	// At most one commissioned nomination may be carried per proposal.
	Maturity *MaturityNomination
	// Discovery optionally carries the WS-E-8 commissioned discovery
	// nomination (DC-1..DC-6 category over collected evidence with a
	// mandatory explanation). A nil nomination is plain WS-E-3 candidacy; a
	// non-nil nomination must satisfy the discovery eligibility rules
	// (WS-E8-T1/P1/E1/X1). At most one commissioned nomination may be
	// carried per proposal.
	Discovery *DiscoveryNomination
}

// CandidateEmitter is the optional production capability of a handler
// (WS-E-3-D1). Only handlers whose contract of record declares the
// Candidate class are consulted — an Observer can never propose candidacy,
// so outcome-class self-elevation (HR-8) is impossible by construction.
// Returning a nil proposal is a lawful abstention: the delivered dispatch
// record remains the handler's classified outcome of record.
type CandidateEmitter interface {
	ProposeCandidate(signal stimulus.SignalEnvelope) *CandidateProposal
}

// GovernanceIntake is the recorded governance handoff of one candidate
// (WS-E-3-D3 Candidate Governance Intake Rules). The intake is produced
// structurally at candidate production — it records that the candidate
// entered governance intake, and nothing more: it carries no decision, no
// approver and no outcome (RC-3; Gate C). The intake identity is derived
// from the candidate identity, so replay re-derives it and can never
// fabricate an intake.
type GovernanceIntake struct {
	// IntakeID is the derived intake identity (digest over the candidate
	// identity).
	IntakeID string
	// CandidateID is the candidate the intake admits — always equal to the
	// carrying candidate's identity.
	CandidateID string
	// Disposition is the intake disposition of record: Recorded.
	Disposition string
	// At is the intake timestamp (stamped by the candidate ledger's clock
	// when unset — deterministic under an injected evidence clock).
	At time.Time
}

// ReviewCandidate is one durable, replayable review candidate — the
// RT-4 Authoritative outcome of the F-4 specialised behavioural branch
// (WS-E-3-D1 Review Candidate Production Model). RL-1 lineage is embedded
// verbatim from the transient triggering signal; identity fields are
// runtime-derived and replay-reproducible.
type ReviewCandidate struct {
	// CandidateID is the derived, de-duplicating identity of the candidate:
	// a deterministic digest over the family and the trigger digest. One
	// candidate per trigger (HR-6, AC-E3-9).
	CandidateID string
	// Family is the owning family — always FamilyReview in WS-E-3.
	Family string
	// Status is the candidate's lifecycle status; the ledger records only
	// CandidateStatusGovernanceIntake (RC-3).
	Status CandidateStatus

	// RL-1 Durable Witness identifiers (RETENTION-DISPOSITION-01 §5): the
	// candidate embeds the identity of the transient signal that produced
	// it, so lineage never dangles after transient retention expiry.
	SignalID   string
	EventID    string
	Source     string
	Subjects   []stimulus.SignalSubject
	SignalType string

	// Handler is the delivery identity of the producing handler ("type#n").
	Handler string
	// TriggerDigest is the runtime-derived digest of the behavioural
	// trigger (signal type, event and subjects) — the idempotency key of
	// record ("one candidate per (Subject, trigger-digest)", HR-6).
	TriggerDigest string

	// Attribution and Rationale are carried from the lawful proposal
	// (HR-5, RC-1).
	Attribution string
	Rationale   string
	// Metadata carries the proposal's non-governance metadata verbatim.
	Metadata map[string]any
	// ReEvaluation carries the WS-E-4 commissioned re-evaluation trigger
	// nomination verbatim from the lawful proposal (nil for plain WS-E-3
	// candidacy). The nomination is recorded context, never a derived
	// identity input: it does not influence the candidate identity (RC-1).
	ReEvaluation *ReEvaluationNomination
	// Maturity carries the WS-E-5 commissioned maturity nomination verbatim
	// from the lawful proposal (nil for plain WS-E-3 candidacy). Like the
	// re-evaluation nomination, it is recorded context, never a derived
	// identity input (RC-1): the nomination proposes a might, never
	// concludes a has (WS-E-5 commission §5).
	Maturity *MaturityNomination
	// Discovery carries the WS-E-8 commissioned discovery nomination
	// verbatim from the lawful proposal (nil for plain WS-E-3 candidacy).
	// Like the other nominations, it is recorded context, never a derived
	// identity input (RC-1): discovery proposes, it never concludes
	// (WS-E-8 commission §2; DI-5). The nomination's digest is the
	// runtime-stamped replay identity of record (WS-E8-R1).
	Discovery *DiscoveryNomination

	// GovernanceIntake is the recorded governance handoff (WS-E-3-D3).
	GovernanceIntake GovernanceIntake
	// CreatedAt is stamped by the candidate ledger when unset.
	CreatedAt time.Time
}

// CandidateLedger is the durable provider of the review candidate ledger
// (WS-E-3-D1). Providers own storage mechanisms (RETENTION-DISPOSITION-01
// §8): the doctrine interface fixes what must be recorded and replayed, the
// provider fixes how. RecordCandidate enforces the RL-1 durable witness
// floor and the RC-3 governance boundary on every accepted candidate.
type CandidateLedger interface {
	RecordCandidate(ctx context.Context, candidate ReviewCandidate) error
	Entries() []ReviewCandidate
}

// MemoryCandidateLedger is the deterministic in-memory CandidateLedger
// provider of WS-E-3: append-only, replayable by enumeration, auditable by
// inspection. Store-backed persistence is a later provider implementation
// behind the same interface.
type MemoryCandidateLedger struct {
	mu      sync.Mutex
	entries []ReviewCandidate
	clock   func() time.Time
}

// CandidateLedgerOption configures a MemoryCandidateLedger.
type CandidateLedgerOption func(*MemoryCandidateLedger)

// WithCandidateClock injects the clock used to stamp CreatedAt and intake
// timestamps that arrive unset. Injected clocks keep candidate evidence
// deterministic (AC-E3-10: replayable and auditable evidence).
func WithCandidateClock(clock func() time.Time) CandidateLedgerOption {
	return func(l *MemoryCandidateLedger) {
		if clock != nil {
			l.clock = clock
		}
	}
}

// NewMemoryCandidateLedger builds an empty candidate ledger. The default
// clock is time.Now.
func NewMemoryCandidateLedger(opts ...CandidateLedgerOption) *MemoryCandidateLedger {
	l := &MemoryCandidateLedger{clock: time.Now}
	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}
	return l
}

// RecordCandidate appends one durable candidate after enforcing:
//
//   - the RL-1 durable witness floor — a candidate that cannot demonstrate
//     the lineage of its transient trigger is refused, never persisted
//     incomplete (AC-E3-11);
//   - the RC-3 governance boundary — only Review-family candidacy at the
//     GovernanceIntake status with a Recorded, identity-consistent intake
//     is recordable; no approved, promoted or asserted state exists.
func (l *MemoryCandidateLedger) RecordCandidate(_ context.Context, candidate ReviewCandidate) error {
	if err := validateLineage(candidate.SignalID, candidate.EventID, candidate.Source, len(candidate.Subjects)); err != nil {
		return err
	}
	if candidate.Family != FamilyReview {
		return store.ET1("candidate-ledger", RuleWSER3E1, "Family",
			fmt.Sprintf("candidate %s declares family %q — the WS-E-3 candidate ledger records %s Review-family candidacy only (commission §4)", candidate.CandidateID, candidate.Family, FamilyReview))
	}
	if candidate.Status != CandidateStatusGovernanceIntake {
		return store.ET1("candidate-ledger", "RC-3", "Status",
			fmt.Sprintf("candidate %s at status %q — WS-E-3 records candidacy only at %s; no approved, promoted, adopted or asserted state exists (RC-3)", candidate.CandidateID, candidate.Status, CandidateStatusGovernanceIntake))
	}
	if candidate.GovernanceIntake.Disposition != IntakeDispositionRecorded {
		return store.ET1("candidate-ledger", "RC-3", "Intake Disposition",
			fmt.Sprintf("candidate %s intake disposition %q — governance intake records the handoff (%s) and no decision (RC-3)", candidate.CandidateID, candidate.GovernanceIntake.Disposition, IntakeDispositionRecorded))
	}
	if candidate.GovernanceIntake.CandidateID != candidate.CandidateID {
		return store.ET1("candidate-ledger", "RC-3", "Intake CandidateID",
			fmt.Sprintf("candidate %s intake references candidate %q — an intake may admit only its own candidate (RC-3)", candidate.CandidateID, candidate.GovernanceIntake.CandidateID))
	}
	if candidate.GovernanceIntake.IntakeID != deriveIntakeID(candidate.CandidateID) {
		return store.ET1("candidate-ledger", "RC-3", "IntakeID",
			fmt.Sprintf("candidate %s intake identity does not derive from the candidate identity — intake is a derived handoff fact, never an asserted one (RC-3)", candidate.CandidateID))
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	candidate.Subjects = cloneSubjects(candidate.Subjects)
	candidate.Metadata = cloneCandidateMetadata(candidate.Metadata)
	candidate.ReEvaluation = cloneNomination(candidate.ReEvaluation)
	candidate.Maturity = cloneMaturityNomination(candidate.Maturity)
	candidate.Discovery = cloneDiscoveryNomination(candidate.Discovery)
	if candidate.CreatedAt.IsZero() {
		candidate.CreatedAt = l.clock()
	}
	if candidate.GovernanceIntake.At.IsZero() {
		candidate.GovernanceIntake.At = l.clock()
	}
	l.entries = append(l.entries, candidate)
	return nil
}

// Entries returns the ledger entries in append order — the replayable,
// auditable history of the candidate ledger (AC-E3-5).
func (l *MemoryCandidateLedger) Entries() []ReviewCandidate {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]ReviewCandidate(nil), l.entries...)
}

// ————— derivation (WS-E-3-D4 Candidate Replay Model) —————

// canonicalSubjects renders a subject set in canonical form: sorted by
// class then identifier. Identity derivation sorts so that subject order
// can never influence a digest.
func canonicalSubjects(subjects []stimulus.SignalSubject) string {
	s := cloneSubjects(subjects)
	sort.Slice(s, func(i, j int) bool {
		if s[i].Class != s[j].Class {
			return s[i].Class < s[j].Class
		}
		return s[i].Identifier < s[j].Identifier
	})
	parts := make([]string, len(s))
	for i, sub := range s {
		parts[i] = sub.Class + ":" + sub.Identifier
	}
	return strings.Join(parts, "|")
}

// digestLine writes one canonical digest line.
func digestLine(h io.Writer, key, value string) {
	fmt.Fprintf(h, "%s\t%s\n", key, value)
}

// deriveTriggerDigest derives the behavioural trigger identity from the
// delivered signal's type, event and canonical subjects — runtime-derived,
// never handler-supplied, so replay reproduces it from lineage alone.
func deriveTriggerDigest(signalType, eventID string, subjects []stimulus.SignalSubject) string {
	h := sha256.New()
	digestLine(h, "trigger-signal-type", signalType)
	digestLine(h, "trigger-event-id", eventID)
	digestLine(h, "trigger-subjects", canonicalSubjects(subjects))
	return hex.EncodeToString(h.Sum(nil))
}

// deriveCandidateID derives the de-duplicating candidate identity from the
// family and the trigger digest: one candidate per trigger (HR-6, AC-E3-9).
func deriveCandidateID(familyID, triggerDigest string) string {
	h := sha256.New()
	digestLine(h, "candidate-family", familyID)
	digestLine(h, "candidate-trigger", triggerDigest)
	return hex.EncodeToString(h.Sum(nil))
}

// deriveIntakeID derives the governance intake identity from the candidate
// identity: intake is a derived handoff fact, never an asserted one (RC-3).
func deriveIntakeID(candidateID string) string {
	h := sha256.New()
	digestLine(h, "intake-candidate", candidateID)
	return hex.EncodeToString(h.Sum(nil))
}

func cloneSubjects(subjects []stimulus.SignalSubject) []stimulus.SignalSubject {
	if subjects == nil {
		return nil
	}
	out := make([]stimulus.SignalSubject, len(subjects))
	copy(out, subjects)
	return out
}

func cloneCandidateMetadata(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// ————— eligibility (WS-E-3-D2 Candidate Eligibility Rules) —————

// reservedGovernanceMetadata are metadata keys reserved to governance: a
// proposal carrying any of them is refused (RC-4 — candidate production may
// never carry governance decisions; commission §13 automatic failure
// condition "governance metadata accepted").
var reservedGovernanceMetadata = map[string]bool{
	"approved":               true,
	"promoted":               true,
	"adopted":                true,
	"asserted":               true,
	"governance-decision":    true,
	"governance-disposition": true,
	"governance-outcome":     true,
}

// validateProposal enforces the proposal eligibility rules:
//
//   - RC-4 kind allow-list — only Review candidacy may be proposed
//     (RAT-E3-F3: self-promotion; RAT-E3-F4: becoming an assertion);
//   - HR-5 attribution — no anonymous candidacy (RAT-E3-F2);
//   - RC-4 governance-metadata exclusion (RAT-E3-F5).
func validateProposal(p *CandidateProposal) error {
	if p.Kind != CandidateKindReview {
		return store.ET1("candidate-production", "RC-4", "Kind",
			fmt.Sprintf("proposal kind %q is not lawful — WS-E-3 production may propose %s candidacy only; candidacy may never approve, promote, adopt or assert anything (RC-4)", p.Kind, CandidateKindReview))
	}
	if strings.TrimSpace(p.Attribution) == "" {
		return store.ET1("candidate-production", "HR-5", "Attribution",
			"candidate proposal without attribution — no anonymous candidacy (HR-5)")
	}
	for k := range p.Metadata {
		if reservedGovernanceMetadata[k] {
			return store.ET1("candidate-production", "RC-4", "Metadata",
				fmt.Sprintf("proposal metadata key %q is reserved to governance — candidate production may never carry governance decisions (RC-4)", k))
		}
	}
	return nil
}

// ————— runtime production (WS-E-3-D1) —————

// produceCandidates consults candidate production for one delivered
// dispatch outcome. Production is consulted only for deliveries whose
// contract of record declares the Candidate class (RC-1 lawful handler;
// HR-8 non-elevation by construction — an Observer's proposals are never
// sought) and whose handler carries the CandidateEmitter capability; a
// nil proposal is a lawful abstention.
//
// A lawful proposal is validated (WS-E3-E1 scope, RC-4, HR-5), its identity
// is derived from the delivered envelope, and exactly one of three recorded
// resolutions occurs — never a silent one (AC-E3-10):
//
//   - the candidacy is recorded at governance intake (RT-4); or
//   - the proposal collapses onto an already-recorded candidate and the
//     collapse is recorded as a CandidateSuppressed dispatch-ledger
//     disposition (HR-6; AC-E3-9); or
//   - the proposal is refused by a typed ET-1, failing the dispatch loudly.
func (rt *Runtime) produceCandidates(ctx context.Context, o stimulus.DispatchOutcome) error {
	env := o.Envelope
	contract, ok := rt.contractForHandlerName(o.Handler)
	if !ok {
		// Foreign-handler fallback (WS-E-2 review disclosure F-1): no
		// contract of record → no lawful production path.
		return nil
	}
	if contract.OutcomeClass != family.OutcomeCandidate {
		// RC-1: only Candidate-class handlers propose; never consulted
		// otherwise (HR-8 non-elevation by construction).
		return nil
	}
	handler, ok := rt.handlerForDelivery(o.Handler)
	if !ok {
		return nil
	}
	emitter, ok := handler.(CandidateEmitter)
	if !ok {
		return nil
	}
	proposal := emitter.ProposeCandidate(env)
	if proposal == nil {
		return nil
	}

	// F-4 scope (WS-E-3 commission §2, §4) with the WS-E-4 commissioned
	// re-evaluation trigger path: a proposal without a nomination remains
	// F-4 Review-scoped exactly as WS-E-3 realised it; a nominated proposal
	// is lawful only as a trigger of record (WS-E4-T1) whose routing family
	// permits candidacy (WS-E4-P1) — including F-2-routed deliveries such
	// as RE-1 over DerivedAssertionProduced. Every refusal is loud, never a
	// silent drop (AC-E3-10; AC-E4-6).
	fam, routed := rt.reg.FamilyForType(env.SignalType)
	nominations := 0
	for _, carried := range []bool{proposal.ReEvaluation != nil, proposal.Maturity != nil, proposal.Discovery != nil} {
		if carried {
			nominations++
		}
	}
	if nominations > 1 {
		// At most one commissioned nomination per proposal: the re-evaluation,
		// maturity and discovery postures are distinct behavioural branches,
		// never a combined claim.
		return store.ET1("candidate-production", RuleWSER5M1, "Posture",
			fmt.Sprintf("proposal carries %d commissioned nominations (re-evaluation, maturity, discovery) — at most one commissioned nomination per proposal (WS-E5-M1)", nominations))
	}
	switch {
	case proposal.ReEvaluation != nil:
		if err := validateNominatedTrigger(rt.reg, env, proposal.ReEvaluation); err != nil {
			return err
		}
	case proposal.Maturity != nil:
		if err := validateMaturityNomination(rt.reg, o.Handler, env, proposal.Maturity); err != nil {
			return err
		}
	case proposal.Discovery != nil:
		if err := validateDiscoveryNomination(rt.reg, o.Handler, env, proposal.Discovery); err != nil {
			return err
		}
	default:
		// F-4 scope (WS-E-3 commission §2, §4): a proposal without a
		// nomination remains F-4 Review-scoped exactly as WS-E-3 realised
		// it. Every refusal is loud, never a silent drop (AC-E3-10;
		// AC-E4-6; AC-E5-2).
		if !routed || fam.ID != FamilyReview {
			return store.ET1("candidate-production", RuleWSER3E1, "Family",
				fmt.Sprintf("candidate production is %s Review-scoped in WS-E-3 (commission §4); signal %s of type %s routes outside the Review family", FamilyReview, env.SignalID, env.SignalType))
		}
	}
	if err := validateProposal(proposal); err != nil {
		return err
	}
	// Defense in depth: the dispatch ledger already enforces the RL-1 floor
	// on every record; the candidate path re-checks before deriving identity.
	if err := validateLineage(env.SignalID, env.EventID, env.Source, len(env.Subjects)); err != nil {
		return err
	}

	trigger := deriveTriggerDigest(env.SignalType, env.EventID, env.Subjects)
	candidateID := deriveCandidateID(FamilyReview, trigger)

	for _, existing := range rt.candidates.Entries() {
		if existing.CandidateID != candidateID {
			continue
		}
		// HR-6 idempotency: the trigger already carries a candidate. The
		// collapse is a recorded F-5 runtime fact (RET-3) — never a silent
		// drop (AC-E3-10); the candidacy of record is the original.
		detail := fmt.Sprintf("already under review: candidate %s (intake %s) already carries this trigger; collapsed without re-production (HR-6, AC-E3-9)", candidateID, existing.GovernanceIntake.IntakeID)
		if existing.SignalID == env.SignalID {
			detail = fmt.Sprintf("duplicate stimulus: candidate %s already carries this trigger; collapsed without re-production (HR-6, AC-E3-9)", candidateID)
		}
		suppression := DispatchRecord{
			SignalID:     env.SignalID,
			EventID:      env.EventID,
			Source:       env.Source,
			SignalType:   env.SignalType,
			Subjects:     append([]stimulus.SignalSubject(nil), env.Subjects...),
			Handler:      o.Handler,
			OutcomeClass: family.OutcomeOperational,
			Disposition:  DispositionCandidateSuppressed,
			Retention:    family.RetentionHistorical,
			Detail:       detail,
		}
		return rt.ledger.Record(ctx, suppression)
	}

	// WS-E-8 already-discovered collapse (RAT-E8-D5): a discovery nomination
	// whose category of record already carries a recorded candidate over the
	// same canonical subject set collapses onto it — recorded as a
	// CandidateSuppressed dispatch-ledger disposition, never a silent drop.
	if proposal.Discovery != nil {
		canon := canonicalSubjects(env.Subjects)
		for _, existing := range rt.candidates.Entries() {
			if existing.Discovery == nil || existing.Discovery.Category != proposal.Discovery.Category {
				continue
			}
			if canonicalSubjects(existing.Subjects) != canon {
				continue
			}
			detail := fmt.Sprintf("already discovered: discovery candidacy %s (%s) already records this category over these subjects; collapsed without re-production (RAT-E8-D5)",
				existing.CandidateID, existing.Discovery.Category)
			suppression := DispatchRecord{
				SignalID:     env.SignalID,
				EventID:      env.EventID,
				Source:       env.Source,
				SignalType:   env.SignalType,
				Subjects:     append([]stimulus.SignalSubject(nil), env.Subjects...),
				Handler:      o.Handler,
				OutcomeClass: family.OutcomeOperational,
				Disposition:  DispositionCandidateSuppressed,
				Retention:    family.RetentionHistorical,
				Detail:       detail,
			}
			return rt.ledger.Record(ctx, suppression)
		}
	}

	// WS-E-8: the replay identity (commission §6) is stamped by the runtime
	// over the nomination content at production; any handler-supplied digest
	// is replaced and the digest never influences the candidate identity
	// (RC-1).
	discovery := cloneDiscoveryNomination(proposal.Discovery)
	if discovery != nil {
		discovery.Digest = deriveDiscoveryDigest(discovery)
	}

	candidate := ReviewCandidate{
		CandidateID:   candidateID,
		Family:        FamilyReview,
		Status:        CandidateStatusGovernanceIntake,
		SignalID:      env.SignalID,
		EventID:       env.EventID,
		Source:        env.Source,
		Subjects:      append([]stimulus.SignalSubject(nil), env.Subjects...),
		SignalType:    env.SignalType,
		Handler:       o.Handler,
		TriggerDigest: trigger,
		Attribution:   proposal.Attribution,
		Rationale:     proposal.Rationale,
		Metadata:      cloneCandidateMetadata(proposal.Metadata),
		ReEvaluation:  cloneNomination(proposal.ReEvaluation),
		Maturity:      cloneMaturityNomination(proposal.Maturity),
		Discovery:     discovery,
		GovernanceIntake: GovernanceIntake{
			IntakeID:    deriveIntakeID(candidateID),
			CandidateID: candidateID,
			Disposition: IntakeDispositionRecorded,
		},
	}
	return rt.candidates.RecordCandidate(ctx, candidate)
}

// ————— replay (WS-E-3-D4 Candidate Replay Model) —————

// ReplayCandidate re-derives a recorded candidate from its own recorded
// lineage (AC-E3-5; Gate D). Replay recomputes the trigger digest, the
// candidate identity and the intake identity and refuses any mismatch as
// fabrication — a replay that cannot reproduce the recorded candidate is a
// typed refusal, never a silent "fix" (RAT-E3-F6; commission §13 automatic
// failure conditions "replay fabricates lineage/attribution").
//
// Replay never re-executes governance: the intake is re-derived exactly as
// recorded, and the returned copy carries no state beyond what the recorded
// lineage proves.
func ReplayCandidate(candidate ReviewCandidate) (ReviewCandidate, error) {
	if err := validateLineage(candidate.SignalID, candidate.EventID, candidate.Source, len(candidate.Subjects)); err != nil {
		return ReviewCandidate{}, err
	}
	if candidate.Family != FamilyReview {
		return ReviewCandidate{}, store.ET1("candidate-replay", RuleWSER3R1, "Family",
			fmt.Sprintf("replayed candidate declares family %q — only %s Review-family candidacy is replayable in WS-E-3 (RAT-E3-F6)", candidate.Family, FamilyReview))
	}
	trigger := deriveTriggerDigest(candidate.SignalType, candidate.EventID, candidate.Subjects)
	if candidate.TriggerDigest != trigger {
		return ReviewCandidate{}, store.ET1("candidate-replay", RuleWSER3R1, "TriggerDigest",
			fmt.Sprintf("candidate %s trigger digest does not reproduce from recorded lineage — replay would fabricate the trigger (RAT-E3-F6)", candidate.CandidateID))
	}
	candidateID := deriveCandidateID(FamilyReview, trigger)
	if candidate.CandidateID != candidateID {
		return ReviewCandidate{}, store.ET1("candidate-replay", RuleWSER3R1, "CandidateID",
			fmt.Sprintf("recorded candidate identity %q does not reproduce from recorded lineage (%q) — replay would fabricate the candidate (RAT-E3-F6)", candidate.CandidateID, candidateID))
	}
	if candidate.Status != CandidateStatusGovernanceIntake {
		return ReviewCandidate{}, store.ET1("candidate-replay", RuleWSER3R1, "Status",
			fmt.Sprintf("replayed candidate at status %q — a state WS-E-3 cannot produce; no approved, promoted, adopted or asserted state exists (RC-3)", candidate.Status))
	}
	intake := candidate.GovernanceIntake
	if intake.IntakeID == "" || intake.IntakeID != deriveIntakeID(candidateID) {
		return ReviewCandidate{}, store.ET1("candidate-replay", RuleWSER3R1, "IntakeID",
			fmt.Sprintf("candidate %s governance intake identity does not reproduce from the candidate identity — replay would fabricate the intake (RAT-E3-F6)", candidateID))
	}
	if intake.Disposition != IntakeDispositionRecorded {
		return ReviewCandidate{}, store.ET1("candidate-replay", RuleWSER3R1, "Intake Disposition",
			fmt.Sprintf("replayed intake disposition %q — intake records the handoff (%s) and no decision (RC-3)", intake.Disposition, IntakeDispositionRecorded))
	}
	if intake.CandidateID != candidateID {
		return ReviewCandidate{}, store.ET1("candidate-replay", RuleWSER3R1, "Intake CandidateID",
			fmt.Sprintf("replayed intake references candidate %q, not the replayed candidate (RAT-E3-F6)", intake.CandidateID))
	}
	if strings.TrimSpace(candidate.Attribution) == "" {
		return ReviewCandidate{}, store.ET1("candidate-replay", "HR-5", "Attribution",
			"replayed candidate without attribution — replay reproduces recorded attribution, never fabricates lineage-free candidacy (HR-5)")
	}
	// WS-E-4: a recorded nomination must still be a trigger of record —
	// replay refuses uncommissioned kinds, type mismatches and confidence-
	// carriage violations as fabrication (RAT-E4-F6; RuleWSER4A1 posture).
	for _, v := range nominationViolations(candidate.ReEvaluation, candidate.SignalType) {
		return ReviewCandidate{}, store.ET1("candidate-replay", v.Rule, "Re-Evaluation Nomination",
			v.Detail+" — replay would fabricate the nomination (RAT-E4-F6)")
	}
	// WS-E-5: a recorded maturity nomination must still satisfy the
	// maturity rules of record — replay refuses uncommissioned postures,
	// type mismatches, and evidence that was dropped, fabricated or
	// self-sourced as fabrication (RAT-E5-F5).
	for _, v := range maturityViolations(candidate.Maturity, candidate.SignalType, candidate.Handler) {
		return ReviewCandidate{}, store.ET1("candidate-replay", v.Rule, "Maturity Nomination",
			v.Detail+" — replay would fabricate the maturity nomination (RAT-E5-F5)")
	}
	// WS-E-8: a recorded discovery nomination must still satisfy the
	// discovery rules of record — replay refuses uncommissioned categories,
	// type mismatches, fabricated evidence and explanations as fabrication
	// (RAT-E8-F6), and re-derives the discovery digest so empty or tampered
	// digests cannot masquerade as replay identity (RuleWSER8R1).
	for _, v := range discoveryViolations(candidate.Discovery, candidate.SignalType, candidate.Handler) {
		return ReviewCandidate{}, store.ET1("candidate-replay", v.Rule, "Discovery Nomination",
			v.Detail+" — replay would fabricate the discovery (RAT-E8-F6)")
	}
	if v, bad := discoveryDigestViolation(candidate.Discovery); bad {
		return ReviewCandidate{}, store.ET1("candidate-replay", v.Rule, "Discovery Nomination",
			v.Detail+" — replay would fabricate the discovery (RAT-E8-F6)")
	}
	// The replayed copy is a re-derivation over recorded lineage: identical
	// fields, independently owned slices (equivalent reconstruction,
	// RAT-E3-D2).
	replayed := candidate
	replayed.Subjects = cloneSubjects(candidate.Subjects)
	replayed.Metadata = cloneCandidateMetadata(candidate.Metadata)
	replayed.ReEvaluation = cloneNomination(candidate.ReEvaluation)
	replayed.Maturity = cloneMaturityNomination(candidate.Maturity)
	replayed.Discovery = cloneDiscoveryNomination(candidate.Discovery)
	return replayed, nil
}

// ————— audit and verification (WS-E-3-D5, WS-E-3-D6) —————

// SectionCandidates is the candidate-estate verification section.
const SectionCandidates = "Candidates"

// CandidateAuditReport is the deterministic review candidate audit report
// (WS-E-3-D5): every candidate cross-referenced against the dispatch
// ledger, replay-checked against its own lineage, and boundary-checked
// against the governance and de-duplication rules.
type CandidateAuditReport struct {
	Candidates int
	Findings   []family.Finding
}

// Defects returns the audit findings that block acceptance.
func (r CandidateAuditReport) Defects() []family.Finding {
	return findingsExcludingDisclosures(r.Findings)
}

// AuditCandidates audits the runtime's candidate estate against the
// dispatch ledger (AC-E3-6; Gate B). Findings compose in deterministic
// order over the candidate ledger's append order.
func AuditCandidates(rt *Runtime) CandidateAuditReport {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	findings, count := candidateAuditFindings(rt)
	return CandidateAuditReport{Candidates: count, Findings: findings}
}

// CandidateVerification is the deterministic candidate conformance report
// (WS-E-3-D6 Review Candidate Verification Report): the candidate audit
// findings plus the WS-E-3 scope disclosures, over a snapshot of the
// candidate ledger.
type CandidateVerification struct {
	Candidates []ReviewCandidate
	Findings   []family.Finding
}

// Defects returns the verification findings that block acceptance.
func (v CandidateVerification) Defects() []family.Finding {
	return findingsExcludingDisclosures(v.Findings)
}

// VerifyCandidates verifies the runtime's candidate estate (AC-E3-1..12
// evidence; review act E1-RQ posture): replay reproduction, lineage
// completeness, de-duplication integrity, governance boundary and
// cross-ledger traceability. Identical runtimes produce identical reports.
func VerifyCandidates(rt *Runtime) CandidateVerification {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	findings, _ := candidateAuditFindings(rt)
	// WS-E-3 scope disclosure: candidate production is F-4-scoped (commission
	// §4); proposals routing outside the Review family are refused loudly
	// (WS-E3-E1), and candidacy for other families remains a future WS-E
	// concern.
	findings = append(findings, family.Finding{
		Kind:    family.KindDisclosed,
		Section: SectionCandidates,
		Rule:    RuleWSER3E1,
		Subject: "Candidate Production Scope",
		Detail:  fmt.Sprintf("WS-E-3 candidate production is %s Review-scoped (commission §4); proposals whose signal routes outside the Review family are refused by typed ET-1, never silently dropped", FamilyReview),
	})
	return CandidateVerification{Candidates: rt.candidates.Entries(), Findings: findings}
}

// candidateAuditFindings composes the audit findings of the candidate
// estate. Callers hold the runtime lock.
func candidateAuditFindings(rt *Runtime) ([]family.Finding, int) {
	entries := rt.candidates.Entries()
	records := rt.ledger.Entries()
	var findings []family.Finding
	seen := map[string]bool{}
	for _, c := range entries {
		if err := validateLineage(c.SignalID, c.EventID, c.Source, len(c.Subjects)); err != nil {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionCandidates, Rule: "RL-1", Subject: c.CandidateID,
				Detail: err.Error(),
			})
		}
		if _, err := ReplayCandidate(c); err != nil {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionCandidates, Rule: RuleWSER3R1, Subject: c.CandidateID,
				Detail: err.Error(),
			})
		}
		crossReferenced := false
		for _, rec := range records {
			if rec.Disposition == DispositionDelivered && rec.SignalID == c.SignalID &&
				rec.OutcomeClass == family.OutcomeCandidate && rec.Handler == c.Handler {
				crossReferenced = true
				break
			}
		}
		if !crossReferenced {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionCandidates, Rule: RuleWSER3A1, Subject: c.CandidateID,
				Detail: fmt.Sprintf("candidate %s does not cross-reference a delivered candidate-class dispatch record — lineage would dangle (RL-1)", c.CandidateID),
			})
		}
		if seen[c.CandidateID] {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionCandidates, Rule: "AC-E3-9", Subject: c.CandidateID,
				Detail: fmt.Sprintf("duplicate candidate identity %s in the candidate ledger — de-duplication is ambiguous (AC-E3-9)", c.CandidateID),
			})
		}
		seen[c.CandidateID] = true
		if c.Family != FamilyReview || c.Status != CandidateStatusGovernanceIntake ||
			c.GovernanceIntake.Disposition != IntakeDispositionRecorded || c.GovernanceIntake.CandidateID != c.CandidateID {
			findings = append(findings, family.Finding{
				Kind: family.KindArchitectureDefect, Section: SectionCandidates, Rule: "RC-3", Subject: c.CandidateID,
				Detail: fmt.Sprintf("candidate %s carries a governance outcome state — candidacy is governance-eligible, never governance-approved (RC-3)", c.CandidateID),
			})
		}
		// WS-E-4: nominations are audited against the doctrine trigger
		// determinations of record (WS-E4-A1).
		findings = append(findings, nominationFindings(c)...)
		// WS-E-5: maturity nominations are audited against the maturity
		// evidence model of record (WS-E5-A1).
		findings = append(findings, maturityFindings(c)...)
		// WS-E-8: discovery nominations are audited against the discovery
		// classification model of record (WS-E8-A1) — doctrine violations and
		// digest fabrication as conformance defects; sparse evidence and
		// unresolved conflicting indicators as disclosures.
		findings = append(findings, discoveryFindings(c)...)
	}
	return findings, len(entries)
}

func findingsExcludingDisclosures(findings []family.Finding) []family.Finding {
	var out []family.Finding
	for _, f := range findings {
		if f.Kind != family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}
