// Package synaptic realises the Synaptic Stewardship Service — Relationship
// Stewardship (ECOS-F:3, ADR-0118; commissioned by
// AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-05).
//
// Foundational ownership (F:3 §2, ratified): Lattice owns facts. Synaptic owns
// meaning between facts. Synaptic is a Relationship Stewardship Engine — it
// forms relationship candidates, normalises them against the governed
// vocabulary, deduplicates them against the existing relationship graph,
// detects conflicts, classifies the governance outcome and stewards promotion.
// It never creates understanding (Synthesis), never decides admissibility
// outside the declared policy of record (Governance, ADR-0124 D-3: Synaptic
// may propose; Governance decides), never owns persistence governance
// (Lattice) and never owns preservation (Iceberg).
//
// Realisation posture (mirrors internal/synthesis):
//
//   - Every execution input is declared, never defaulted into meaning.
//   - Every pipeline stage is fail-closed: a stage that cannot complete
//     refuses with a typed ET-1 store error carrying the stage name; nothing
//     is silently repaired or fabricated.
//   - Persistence goes through the certified store admission pipeline
//     (internal/store, ADR-0154 D-2) — the same Construct → Ingest →
//     Validate → Arbitrate → AuthorityTrustGate → Coerce path as lattice
//     persist. Synaptic emits contract documents (FA-RELATIONSHIP,
//     FB-GOVERNANCE-RECORDS); the certified pipeline governs admission.
//     No parallel store, no side-channel write path (WSG-SYNP5 placement
//     determination: the Lattice estate is the authoritative store).
//   - Records are immutable (duplicate identity is ET-1). Relationship
//     evolution is expressed as new records in a Derived From lineage chain —
//     never mutation (ADR-0118 D-7/D-8; store immutability discipline).
//
// Governance integration (WSG-SYNP1/WSG-SYNP2, A1 Part II): the pipeline
// computes one of four deterministic classifications — AUTO ACCEPT,
// REVIEW REQUIRED, ESCALATION REQUIRED, AUTO REJECT — from the declared
// policy of record. AUTO ACCEPT is executed under that declared policy
// instrument and recorded as an FB-GOVERNANCE-RECORDS decision record
// (Authority Class: Acceptance; Governing Instrument: Promotion). REVIEW
// REQUIRED and ESCALATION REQUIRED persist the candidate and assertion at the
// Supposed rung and emit a data-only governance routing payload (destination
// certified-governance-path, executed:false, grants:false) — the routing
// pattern of record (internal/reeval governanceRouting). Nothing becomes
// authoritative without a decision record; contradictions are never silently
// suppressed (F:3 §11; WSG-SYNP4).
package synaptic

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// Service identity of record (SYN-X1 posture, carried from the Synthesis
// realisation pattern): explicit, single-sourced, printed by every surface.
const (
	StewardshipService = "Synaptic"
	ServiceRealisation = "AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-05"
	RealisedChain      = "WSG-SYNP1..WSG-SYNP6 relationship stewardship chain: candidate -> assertion -> governance review -> promotion -> relationship graph"

	// PolicyOfRecord is the declared governance classification policy
	// version. The policy is governance-owned (ADR-0118 candidate-to-accepted
	// policy); Synaptic executes it mechanically and pins the version on
	// every decision record so any decision can be reconstructed against the
	// exact policy that produced it (A1 Part II promotion traceability).
	PolicyOfRecord = "synaptic-governance-policy-v1"

	// VocabularyOfRecord is the governed relationship vocabulary version
	// (WSG-SYNP3). See vocabulary.go.
	VocabularyOfRecord = "synaptic-vocabulary-v1"
)

// Policy of record constants (declared, never ambient). These implement the
// ratified acceptance envelope: trusted source + approved vocabulary + no
// contradiction + sufficient confidence -> AUTO ACCEPT (Implementation-05
// act, Stage 4 Outcome A).
const (
	// AcceptanceFloor is the declared confidence floor for auto acceptance.
	AcceptanceFloor = 0.70
	// ReversalDelta is the declared confidence-reversal delta that escalates
	// a revision candidate (A1 CE-3: confidence history preserved, never
	// overwritten).
	ReversalDelta = 0.50
	// ExactDuplicateDelta: a resubmission whose declared confidence is within
	// this band of the existing record and from the same source actor is an
	// exact duplicate, not a revision.
	ExactDuplicateDelta = 0.05
)

// Governance classification outcomes (closed set, Implementation-05 act
// Stage 4 Outcomes A–D plus the Stage 3 deduplication outputs).
const (
	AutoAccept         = "AUTO ACCEPT"
	ReviewRequired     = "REVIEW REQUIRED"
	EscalationRequired = "ESCALATION REQUIRED"
	AutoReject         = "AUTO REJECT"
	DuplicateRecorded  = "DUPLICATE RECORDED"
	TemporalDistinct   = "TEMPORAL DISTINCT"
)

// Conflict types (closed set, Implementation-05 act Contradiction Entity
// model; A1 Part I edge cases CE-1..CE-7).
const (
	ConflictLogical        = "Logical"
	ConflictTemporal       = "Temporal"
	ConflictSource         = "Source"
	ConflictClassification = "Classification"
	ConflictSemantic       = "Semantic"
)

// ProvenanceClasses is the closed source-class set of record (F:3 Addendum B
// provenance classes, transcribed verbatim). A submission whose source class
// is not a member is AUTO REJECTED — unknown provenance never admits
// (SYNP2-T3).
var ProvenanceClasses = []string{
	"Content Derived",
	"Understanding Derived",
	"Synaptic Derived",
	"User Created",
	"Human Classified",
	"AI Classified",
}

// Ladder rungs and lifecycle values of record (ADR-0118 Relationship
// Acceptance State ladder + FA-RELATIONSHIP Lifecycle closed enum). The rungs
// Synaptic drives: Proposed is the candidate rung, Supposed is the
// assertion-of-record rung, Accepted is the promoted rung.
const (
	RungCandidate  = "Proposed"
	RungAssertion  = "Supposed"
	RungAccepted   = "Accepted"
	LifeCandidate  = "Proposed"
	LifeAccepted   = "Accepted"
	ClassAutomatic = "Automatic"
	LifeRevising   = "Evolving"
)

// Submission is one declared relationship submission. Every field is declared
// by the caller; the pipeline never invents meaning for an absent field.
type Submission struct {
	// Subject / Object participants (FA-ASSERTION or FA-ENGRAM identifiers).
	Subject      string `yaml:"subject"`
	SubjectClass string `yaml:"subject_class"`
	Object       string `yaml:"object"`
	ObjectClass  string `yaml:"object_class"`
	// Predicate is the submitted relationship type (any spelling; resolved
	// against the vocabulary of record in the normalisation stage).
	Predicate string `yaml:"predicate"`
	// Evidence are FA-ASSERTION identifiers supporting the claim.
	Evidence []string `yaml:"evidence"`
	// Confidence is a decimal in [0.0, 1.0] (declared, never derived).
	Confidence string `yaml:"confidence"`
	// Strength is the declared relationship strength magnitude.
	Strength string `yaml:"strength"`
	// Source is the provenance class of record (must be a member of
	// ProvenanceClasses).
	Source string `yaml:"source"`
	// SourceActor is the declared source identity of record (document,
	// operator or provider identifier).
	SourceActor string `yaml:"source_actor"`
	// Trusted is the declared trust posture of the source actor. It is an
	// input to classification (SYNP2-T1), never a trust verdict: the
	// declaration is recorded on the candidate, local evaluation remains
	// governance-owned (ADR-0134 LD-6 posture).
	Trusted bool `yaml:"trusted"`
	// EffectiveFrom / EffectiveTo are the optional declared temporal validity
	// window (A1 CE-4 temporal distinction).
	EffectiveFrom string `yaml:"effective_from"`
	EffectiveTo   string `yaml:"effective_to"`
	// DeclaredContradicts are existing FA-RELATIONSHIP identifiers this
	// submission declares contradiction with (submitter-declared conflict,
	// rule R-C1).
	DeclaredContradicts []string `yaml:"declared_contradicts"`
}

// Conflict is one detected conflict between the submission and the existing
// relationship graph.
type Conflict struct {
	Type        string // closed conflict-type set
	Severity    string // high | medium | low
	ExistingID  string // existing FA-RELATIONSHIP identifier
	Explanation string
}

// ContradictionEntity is the first-class contradiction artefact of record
// (Implementation-05 act Contradiction Entity model): an FA-RELATIONSHIP of
// Type Contradicts whose Contradictions references carry the left/right
// relationship pair, with conflict classification carried in Metadata. The
// entity is derived from the conflict of record and recreatable from the
// pair of relationship records it cross-references.
type ContradictionEntity struct {
	ID           string
	LeftRef      gen.RecordReference
	RightRef     gen.RecordReference
	ConflictType string
	Severity     string
	Participants []gen.RecordReference
	Confidence   string
	// Evidence carries the submission's declared evidence references so the
	// entity's provenance floor (ET-1 [FF-9] PR-4: required provenance must be
	// answerable) is satisfied — the surfacing of record must be able to
	// answer what the claims on both sides rested on.
	Evidence []gen.RecordReference
}

// Outcome is the pipeline result for one submission.
type Outcome struct {
	Submission Submission
	// Classification is the governance outcome of record.
	Classification string
	// Reasons are the declared policy reasons for the classification.
	Reasons []string
	// CanonicalPredicate is the resolved vocabulary member of record.
	CanonicalPredicate string
	AliasResolved      bool
	VocabularyReview   bool
	// Identifiers of the realised lineage chain (empty where the outcome
	// persisted nothing).
	CandidateID    string
	AssertionID    string
	DecisionID     string
	RelationshipID string
	// Contradictions are the surfaced contradiction entities (persisted only
	// under ESCALATION REQUIRED).
	Contradictions []ContradictionEntity
	// Persisted are the records written through the certified admission
	// pipeline, in write order.
	Persisted []store.RecordRef
	// Routing is the data-only governance routing payload (present for
	// REVIEW REQUIRED / ESCALATION REQUIRED; nil for executed outcomes).
	Routing map[string]any
	// DuplicateOf is set when the outcome is DUPLICATE RECORDED.
	DuplicateOf string
}

// BatchReport summarises a mass-import run (A1 CE-8): conflicting
// submissions surface and are escalated; non-conflicting submissions continue
// processing. The batch is never wholesale rejected.
type BatchReport struct {
	Outcomes           []Outcome
	AutoAccepted       int
	ReviewRequired     int
	EscalationRequired int
	AutoRejected       int
	Duplicates         int
	TemporalDistinct   int
	ConflictsSurfaced  int
	Persisted          int
}

// Inputs bundles the pipeline environment (mirrors the synthesis.Inputs
// declared-input posture).
type Inputs struct {
	RequestedBy string
	ExecutedBy  string
}

// graphEntry is one existing relationship held in the pipeline's in-memory
// view of the relationship graph.
type graphEntry struct {
	Ref store.RecordRef
	Rel gen.Relationship
}

// Pipeline is the Synaptic runtime. It holds the in-memory relationship graph
// view for the run (loaded once, updated as records are persisted) so that
// deduplication and conflict detection are consistent across a batch without
// re-reading the estate per submission (A1 CE-8 performance posture).
type Pipeline struct {
	st    store.Store
	graph []graphEntry
	in    Inputs
}

// Open loads the pipeline over the declared estate, enumerating the existing
// FA-RELATIONSHIP graph of record.
func Open(st store.Store, in Inputs) (*Pipeline, error) {
	if in.RequestedBy == "" {
		in.RequestedBy = "lattice-synaptic"
	}
	if in.ExecutedBy == "" {
		in.ExecutedBy = "lattice-synaptic"
	}
	refs, err := st.Enumerate("FA-RELATIONSHIP")
	if err != nil {
		return nil, store.ET1("synaptic.open", "ET-1", "enumerate", fmt.Sprintf("relationship graph enumeration failed: %v", err))
	}
	p := &Pipeline{st: st, in: in}
	for _, ref := range refs {
		doc, err := st.Retrieve(ref)
		if err != nil {
			return nil, store.ET1("synaptic.open", "ET-1", "retrieve", fmt.Sprintf("relationship record retrieval failed: %v", err))
		}
		rel, err := decodeRelationship(doc)
		if err != nil {
			return nil, store.ET1("synaptic.open", "ET-1", "decode", fmt.Sprintf("relationship record decode failed: %v", err))
		}
		p.graph = append(p.graph, graphEntry{Ref: ref, Rel: rel})
	}
	return p, nil
}

// Relate runs the full five-stage pipeline for one submission:
//
//	Stage 1  Candidate creation  — structure and provenance validation
//	Stage 2  Normalisation       — vocabulary governance (WSG-SYNP3)
//	Stage 3  Resolution          — participant and evidence resolution (no phantoms)
//	Stage 4  Dedup + conflicts   — exact / similar / revision / new + contradiction surfacing
//	Stage 5  Governance review   — deterministic classification + promotion (WSG-SYNP1/2)
//
// The outcome is fail-closed: nothing is persisted except what the
// classification authorises, and every persisted record carries its full
// lineage (A1 Part II promotion traceability).
func (p *Pipeline) Relate(sub Submission) (Outcome, error) {
	out := Outcome{Submission: sub}

	// — Stage 1: candidate creation. Structure and provenance validation.
	if reasons := validateStructure(sub); len(reasons) > 0 {
		out.Classification = AutoReject
		out.Reasons = reasons
		return out, nil
	}
	if !sourceClassKnown(sub.Source) {
		out.Classification = AutoReject
		out.Reasons = append(out.Reasons, fmt.Sprintf(
			"invalid provenance: source class %q is not a member of the closed provenance-class set of record (SYNP2-T3; F:3 Addendum B)", sub.Source))
		return out, nil
	}

	// — Stage 2: normalisation (vocabulary governance, WSG-SYNP3).
	canonical, alias, known, retired := NormalisePredicate(sub.Predicate)
	if retired {
		out.Classification = AutoReject
		out.Reasons = append(out.Reasons, fmt.Sprintf(
			"retired predicate %q is not a member of vocabulary %s: the spelling was retired by vocabulary governance (SYNP3-T3)", sub.Predicate, VocabularyOfRecord))
		return out, nil
	}
	out.AliasResolved = alias
	if !known {
		out.VocabularyReview = true
		out.Reasons = append(out.Reasons, fmt.Sprintf(
			"unknown predicate %q is not a member of vocabulary %s: vocabulary extension requires review (SYNP3-T2)", sub.Predicate, VocabularyOfRecord))
	} else {
		out.CanonicalPredicate = canonical
	}

	// — Stage 3: resolution. Phantom participants or evidence never admit.
	if err := p.resolveParticipants(&sub); err != nil {
		out.Classification = AutoReject
		out.Reasons = append(out.Reasons, err.Error())
		return out, nil
	}

	// — Stage 4: deduplication + conflict detection over the relationship
	// graph of record.
	dup, conflicts, temporalDistinct, revision, err := p.classifyAgainstGraph(sub, canonical, known)
	if err != nil {
		return out, err
	}
	if temporalDistinct {
		out.Reasons = append(out.Reasons,
			"temporal distinction: an existing relationship of the same type over the same participants carries a disjoint declared validity window — the claims are temporally distinct, not logically contradictory (A1 CE-4); recorded as an independent candidate entering governance review")
	}
	if dup != "" {
		out.Classification = DuplicateRecorded
		out.DuplicateOf = dup
		out.Reasons = append(out.Reasons, fmt.Sprintf(
			"exact duplicate of existing relationship %s (same participants, same predicate, equivalent declared confidence, same source actor): no new candidate created (Stage 4 deduplication)", dup))
		return out, nil
	}
	if revision != "" {
		out.Reasons = append(out.Reasons, fmt.Sprintf(
			"revision candidate: existing relationship %s of the same type over the same participants already stands in the graph — new declared evidence or confidence about an existing claim enters governance review as a revision, never an overwrite (ADR-0118 D-7/D-8; A1 CE-3 confidence history preserved)", revision))
	}

	// — Stage 5: governance review. Deterministic classification under the
	// policy of record, precedence-ordered: rejection > escalation > review
	// > acceptance.
	classification, reasons := classify(sub, canonical, known, conflicts, temporalDistinct, revision)
	out.Classification = classification
	out.Reasons = append(out.Reasons, reasons...)

	if err := p.realise(&out, sub, canonical, conflicts, temporalDistinct, revision); err != nil {
		return out, err
	}
	return out, nil
}

// RelateBatch runs the pipeline over a declared submission set (A1 CE-8 mass
// import posture): every submission is classified individually, conflicts are
// surfaced and escalated without suppressing the remainder, and the batch is
// never wholesale rejected. The pipeline's in-memory graph view is updated
// after every persist, so later submissions deduplicate and classify against
// earlier ones within the same run. A typed store failure aborts the batch
// fail-closed — persisted records stand, the abort is disclosed.
func (p *Pipeline) RelateBatch(subs []Submission) (BatchReport, error) {
	report := BatchReport{}
	for _, sub := range subs {
		out, err := p.Relate(sub)
		if err != nil {
			return report, store.ET1("synaptic.relate-batch", "ET-1", "relate", fmt.Sprintf("batch aborted at submission %q: %v", sub.Predicate, err))
		}
		report.Outcomes = append(report.Outcomes, out)
		switch out.Classification {
		case AutoAccept:
			report.AutoAccepted++
		case ReviewRequired:
			if temporalDistinctReasoned(out) {
				report.TemporalDistinct++
			}
			report.ReviewRequired++
		case EscalationRequired:
			report.EscalationRequired++
			report.ConflictsSurfaced++
		case AutoReject:
			report.AutoRejected++
		case DuplicateRecorded:
			report.Duplicates++
		}
		report.Persisted += len(out.Persisted)
	}
	return report, nil
}

// temporalDistinctReasoned reports whether an outcome was classified by the
// temporal-distinction rule (A1 CE-4). The distinction is disclosed on the
// outcome reasons of record ("temporal distinction: …"); counting reads the
// disclosure rather than a parallel flag, so evidence and report can never
// diverge.
func temporalDistinctReasoned(out Outcome) bool {
	for _, r := range out.Reasons {
		if strings.HasPrefix(r, "temporal distinction:") {
			return true
		}
	}
	return false
}

// validateStructure is Stage 1: structural admissibility of the submission
// form (Implementation-05 act Stage 2 checks + the FA-RELATIONSHIP contract
// floor).
func validateStructure(sub Submission) []string {
	var reasons []string
	if strings.TrimSpace(sub.Subject) == "" || strings.TrimSpace(sub.Object) == "" {
		reasons = append(reasons, "invalid structure: subject and object participants are required")
	}
	if strings.TrimSpace(sub.Predicate) == "" {
		reasons = append(reasons, "invalid structure: predicate is required")
	}
	if sub.Subject == sub.Object && (sub.SubjectClass == sub.ObjectClass || sub.SubjectClass == "" || sub.ObjectClass == "") {
		reasons = append(reasons, "unsupported relationship form: reflexive relationship over a single participant is not an admissible relationship form of record")
	}
	if _, err := parseConfidence(sub.Confidence); err != nil {
		reasons = append(reasons, fmt.Sprintf("invalid structure: confidence %q is not a declared decimal confidence value in [0.0, 1.0]", sub.Confidence))
	}
	if strings.TrimSpace(sub.Strength) == "" {
		reasons = append(reasons, "invalid structure: strength is required")
	}
	if len(sub.Evidence) == 0 {
		reasons = append(reasons, "invalid provenance: a relationship candidate declares no evidence — an unsupported relationship form never admits (Stage 1)")
	}
	if sub.Subject == "" && sub.Object == "" {
		// unreachable given the first check; retained for explicitness
	}
	return reasons
}

func parseConfidence(s string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || v < 0.0 || v > 1.0 {
		return 0, fmt.Errorf("confidence %q out of declared range", s)
	}
	return v, nil
}

func sourceClassKnown(s string) bool {
	for _, c := range ProvenanceClasses {
		if c == s {
			return true
		}
	}
	return false
}

// resolveParticipants resolves the declared participant and evidence
// identifiers against the estate. A phantom reference is a declared-policy
// AUTO REJECT reason (nothing persists) — the failure is recorded, never a
// silent fallback.
func (p *Pipeline) resolveParticipants(sub *Submission) error {
	if sub.SubjectClass == "" {
		sub.SubjectClass = "FA-ASSERTION"
	}
	if sub.ObjectClass == "" {
		sub.ObjectClass = "FA-ASSERTION"
	}
	for _, chk := range []struct {
		id, class, role string
	}{
		{sub.Subject, sub.SubjectClass, "subject participant"},
		{sub.Object, sub.ObjectClass, "object participant"},
	} {
		exists, err := p.st.Exists(store.RecordRef{Class: chk.class, ID: chk.id})
		if err != nil {
			return store.ET1("synaptic.relate", "ET-1", "resolve", fmt.Sprintf("%s existence check failed: %v", chk.role, err))
		}
		if !exists {
			return fmt.Errorf("phantom reference: %s participant %q does not resolve in the declared estate — the candidate is rejected, never silently admitted", chk.role, chk.id)
		}
	}
	for _, ev := range sub.Evidence {
		exists, err := p.st.Exists(store.RecordRef{Class: "FA-ASSERTION", ID: ev})
		if err != nil {
			return store.ET1("synaptic.relate", "ET-1", "resolve", fmt.Sprintf("evidence existence check failed: %v", err))
		}
		if !exists {
			return fmt.Errorf("phantom reference: declared evidence %q does not resolve in the declared estate — the candidate is rejected, never silently admitted", ev)
		}
	}
	return nil
}

// classify is Stage 5: the deterministic governance classification under the
// policy of record (ADR-0118: admissibility is Synaptic's determination;
// acceptance policy is governance's determination — this function is the
// mechanical execution of the declared policy, pinned by PolicyOfRecord).
// Precedence: escalation > review > acceptance.
func classify(sub Submission, canonical string, known bool, conflicts []Conflict, temporalDistinct bool, revision string) (string, []string) {
	var reasons []string

	// Escalation envelope (Stage 4 Outcome C: contradiction, governance
	// conflict, policy conflict).
	for _, c := range conflicts {
		reasons = append(reasons, c.Explanation)
	}
	if len(conflicts) > 0 {
		return EscalationRequired, reasons
	}

	// Review envelope (Stage 4 Outcome B: ambiguity, insufficient confidence,
	// vocabulary extension).
	if temporalDistinct {
		reasons = append(reasons, "temporal-distinct claims enter governance review as independent candidates (A1 CE-4)")
		return ReviewRequired, reasons
	}
	if revision != "" {
		reasons = append(reasons, "revision of an existing relationship requires governance review before the successor may promote (A1 CE-3)")
		return ReviewRequired, reasons
	}
	if !known {
		reasons = append(reasons, fmt.Sprintf("vocabulary extension: predicate requires review before it may enter the governed vocabulary (WSG-SYNP3; PolicyOfRecord %s)", PolicyOfRecord))
		return ReviewRequired, reasons
	}
	if !sub.Trusted {
		reasons = append(reasons, fmt.Sprintf("source actor %q carries no declared trust posture: the candidate requires review rather than automatic acceptance (SYNP2-T2; declared trust is an input to classification, never a verdict)", sub.SourceActor))
		return ReviewRequired, reasons
	}
	conf, _ := parseConfidence(sub.Confidence)
	if conf < AcceptanceFloor {
		reasons = append(reasons, fmt.Sprintf("declared confidence %.2f is below the declared acceptance floor %.2f of %s: review required (SYNP2-T2)", conf, AcceptanceFloor, PolicyOfRecord))
		return ReviewRequired, reasons
	}

	// Auto-accept envelope (Stage 4 Outcome A: trusted source, approved
	// vocabulary, no contradiction, sufficient confidence).
	reasons = append(reasons, fmt.Sprintf(
		"auto-accept envelope satisfied: trusted source actor %q, approved vocabulary member %q, no detected conflict, declared confidence %.2f at or above the acceptance floor %.2f (Stage 4 Outcome A; PolicyOfRecord %s)",
		sub.SourceActor, canonical, conf, AcceptanceFloor, PolicyOfRecord))
	return AutoAccept, reasons
}

// submissionDigest derives the deterministic lineage identity of a
// submission. Identifiers of record are minted from the digest so the whole
// chain is reconstructable and re-runs resolve as duplicates rather than
// colliding (idempotent replay posture).
func submissionDigest(sub Submission) string {
	ev := append([]string(nil), sub.Evidence...)
	sort.Strings(ev)
	seed := strings.Join([]string{
		"synaptic-v1",
		sub.SubjectClass, sub.Subject,
		sub.Predicate, // submitted spelling participates: canonical resolution is disclosed, not erased
		sub.ObjectClass, sub.Object,
		strings.Join(ev, ","),
		sub.Confidence, sub.Strength,
		sub.Source, sub.SourceActor,
		sub.EffectiveFrom, sub.EffectiveTo,
	}, "|")
	sum := sha256.Sum256([]byte(seed))
	return hex.EncodeToString(sum[:])
}

// decodeRelationship decodes a persisted FA-RELATIONSHIP document.
func decodeRelationship(doc []byte) (gen.Relationship, error) {
	var e struct {
		Object gen.Relationship `yaml:"object"`
	}
	if err := yaml.Unmarshal(doc, &e); err != nil {
		return gen.Relationship{}, fmt.Errorf("synaptic: relationship decode: %w", err)
	}
	return e.Object, nil
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }
