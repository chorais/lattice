// Determination restart validation (ECOS-F:7:2 S-5): the SD-1 restart chain
// for the B-11 determination surface (propose and determine). Additive to
// the certified ECOS-F:2:5 machinery in restart.go and to the ECOS-F:6
// enumeration, discovery and query surfaces — the existing phases, types and
// reports are unmodified.
//
// The chain honours the same Terminate Process discipline: the record corpus
// is persisted by PersistPhase (unchanged); a later, independent process
// seeds the determination population (inline constants of the evidence — no
// corpus access beyond the record persist phase), executes the canonical
// propose and determine requests and records each outcome
// (DeterminationPersistPhase, via determination-persist); a further,
// independent process reopens the same storage and verifies the
// determination estate across the restart (DeterminationVerifyPhase, via
// determination-verify):
//
//   - every persisted candidate and governance record survives the restart
//     byte-identical and layer-1 valid (SD-1 persistence);
//   - re-executing a canonical request after restart collides fail-closed
//     at the record identity (ET-1) — the candidate or governance record is
//     never overwritten;
//   - a fresh reproduction request (distinct identity, same subject /
//     proposal) reproduces the recorded execution outcome deterministically:
//     identical transition, governance act transcription, trust and
//     visibility evidence, semantic tallies and proposal digest —
//     identity-independent fields only;
//   - the FF-EVOLUTION-CANDIDATE and FB-GOVERNANCE-RECORDS classes enumerate
//     exactly the expected populations after restart.
//
// No trust postures are seeded for the determination population: trust
// resolves None with zero matched postures — a lawful fail-closed resolution
// the chain verifies reproduces identically. The subject records are never
// mutated by any execution (Engines Propose, Governance Decides), so
// reproduction against the same subject is lawful across the restart.
//
// determination-verify is population-mutating (it persists reproduction
// candidate and governance records) and never disposes postgres: it must
// follow enumerate-verify and discovery-verify, and always precedes verify
// (whose final phase disposes postgres) in the postgres chain.
package restart

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/determination"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// Classes measured by the determination restart chain and the process
// statement recorded on every report.
const (
	detCandidateClass   = "FF-EVOLUTION-CANDIDATE"
	detEvidenceClass    = "FF-EVOLUTION-EVIDENCE"
	detGovernanceClass  = "FB-GOVERNANCE-RECORDS"
	detProcessStatement = "persist and verify executed in separate OS processes"
)

// Determination seed documents. Inline constants of the evidence: the
// restart chain requires no fixture access in any phase after the record
// persist phase, and every phase reopens the same durable storage. The
// assertion and relationship carry stored status surfaces one rung below the
// proposed transition (promotion); both evidence records bind their Subject
// surface to the record they evidence (the propose E-EVIDENCE-SUBJECT-MISMATCH
// gate fires when both records are realised).
const (
	detSeedAssertionDoc = `revision: 11
type: FA-ASSERTION
object:
  Id: asrt-det-001
  Statement: The Lattice determination surface proposes status evolution under the Canonical Contract Register envelope.
  Fact Status: Evidenced
  Canonical Confidence: 0.86
  Perspective Confidence Profiles: {}
  Evidence:
    - target_class: FA-ASSERTION
      identifier: asrt-evidence-000
  Provenance: Declared
  Authority:
    regime: organisational
    authority_ref: ECOS-F
  Behaviour:
    profile: default
  Perspective Interpretations: []
  Derived From:
    - target_class: FA-ASSERTION
      identifier: asrt-evidence-000
  Supersedes:
    - target_class: FA-ASSERTION
      identifier: asrt-evidence-000
  Contradictions:
    - target_class: FA-ASSERTION
      identifier: asrt-evidence-000
  Metadata: {}
  Visibility Classification: Standard
`

	detSeedRelationshipDoc = `revision: 11
type: FA-RELATIONSHIP
object:
  Id: fa-relationship-det-001
  Type: type
  Participants:
    - target_class: FA-ASSERTION
      identifier: fa-assertion-000
    - target_class: FA-ASSERTION
      identifier: fa-assertion-001
  Relationship Acceptance State: Proposed
  Confidence: 0.86
  Strength: strength
  Evidence:
    - target_class: FA-ASSERTION
      identifier: fa-assertion-000
  Provenance:
    note: Provenance
  Authority:
    note: Authority
  Behaviour:
    note: Behaviour
  Lifecycle: Proposed
  Classification: Automatic
  Perspective Context:
    - target_class: FA-PERSPECTIVE
      identifier: fa-perspective-000
  Derived From:
    - target_class: FA-ASSERTION
      identifier: fa-assertion-000
  Contradictions:
    - target_class: FA-RELATIONSHIP
      identifier: fa-relationship-000
  Metadata: {}
`

	detSeedEvidence1Doc = `revision: 11
type: FF-EVOLUTION-EVIDENCE
object:
  Id: ff-evolution-evidence-det-001
  Subject:
    target_class: FA-ASSERTION
    identifier: asrt-det-001
  Reason: reason
  Summary: summary
  Supporting State:
    target_class: FF-EVOLUTION-STATE
    identifier: ff-evolution-state-000
  Created At: 2026-01-01T00:00:00Z
  Metadata: {}
`

	detSeedEvidence2Doc = `revision: 11
type: FF-EVOLUTION-EVIDENCE
object:
  Id: ff-evolution-evidence-det-002
  Subject:
    target_class: FA-RELATIONSHIP
    identifier: fa-relationship-det-001
  Reason: reason
  Summary: summary
  Supporting State:
    target_class: FF-EVOLUTION-STATE
    identifier: ff-evolution-state-000
  Created At: 2026-01-01T00:00:00Z
  Metadata: {}
`
)

// Canonical instants of the determination restart chain. No wall-clock
// enters any execution: instants are caller-supplied constants of the
// evidence.
const (
	detGeneratedAt    = "2026-01-01T00:00:00Z"
	detActRecordedAt  = "2026-01-02T00:00:00Z"
	detGovernanceName = "ECOS-F Governance Authority"
)

// detProposeSpec is one canonical propose request.
type detProposeSpec struct {
	Request    string
	Class      string
	SubjectID  string
	To         string
	EvidenceID string
	RecordID   string
}

// detDetermineSpec is one canonical determine request.
type detDetermineSpec struct {
	Request    string
	ProposalID string
	RecordID   string
}

// detCanonicalProposes is the executed-in-persist-phase propose set: one
// assertion promotion (Evidenced → Authorised) and one relationship
// promotion (Proposed → Evidenced), each over its realised evidence record.
var detCanonicalProposes = []detProposeSpec{
	{Request: "det-restart-p001", Class: "FA-ASSERTION", SubjectID: "asrt-det-001",
		To: "Authorised", EvidenceID: "ff-evolution-evidence-det-001", RecordID: "ff-evolution-candidate-det-001"},
	{Request: "det-restart-p002", Class: "FA-RELATIONSHIP", SubjectID: "fa-relationship-det-001",
		To: "Evidenced", EvidenceID: "ff-evolution-evidence-det-002", RecordID: "ff-evolution-candidate-det-002"},
}

// detCanonicalDeterminations is the executed-in-persist-phase determine set:
// one governance act over the assertion candidate.
var detCanonicalDeterminations = []detDetermineSpec{
	{Request: "det-restart-d001", ProposalID: "ff-evolution-candidate-det-001", RecordID: "fb-governance-records-det-001"},
}

// detReproductionProposes pairs every canonical propose with a distinct
// reproduction identity carrying the same subject, transition and evidence.
var detReproductionProposes = []detProposeSpec{
	{Request: "det-repro-p001", Class: "FA-ASSERTION", SubjectID: "asrt-det-001",
		To: "Authorised", EvidenceID: "ff-evolution-evidence-det-001", RecordID: "ff-evolution-candidate-det-r001"},
	{Request: "det-repro-p002", Class: "FA-RELATIONSHIP", SubjectID: "fa-relationship-det-001",
		To: "Evidenced", EvidenceID: "ff-evolution-evidence-det-002", RecordID: "ff-evolution-candidate-det-r002"},
}

// detReproductionDeterminations pairs the canonical determination with a
// distinct reproduction identity over the same proposal.
var detReproductionDeterminations = []detDetermineSpec{
	{Request: "det-repro-d001", ProposalID: "ff-evolution-candidate-det-001", RecordID: "fb-governance-records-det-r001"},
}

// detProposePayload renders the propose request document for one spec.
func detProposePayload(spec detProposeSpec) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + spec.Request + "\n")
	b.WriteString("  proposal:\n")
	b.WriteString("    subject:\n")
	b.WriteString("      target_class: " + spec.Class + "\n")
	b.WriteString("      identifier: " + spec.SubjectID + "\n")
	b.WriteString("    transition:\n")
	b.WriteString("      to: " + spec.To + "\n")
	b.WriteString("    evidence:\n")
	b.WriteString("      target_class: " + detEvidenceClass + "\n")
	b.WriteString("      identifier: " + spec.EvidenceID + "\n")
	b.WriteString("    record:\n")
	b.WriteString("      id: " + spec.RecordID + "\n")
	b.WriteString("      generated_at: " + detGeneratedAt + "\n")
	return []byte(b.String())
}

// detDeterminePayload renders the determine request document for one spec.
func detDeterminePayload(spec detDetermineSpec) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + spec.Request + "\n")
	b.WriteString("  determination:\n")
	b.WriteString("    proposal:\n")
	b.WriteString("      target_class: " + detCandidateClass + "\n")
	b.WriteString("      identifier: " + spec.ProposalID + "\n")
	b.WriteString("    outcome: accepted\n")
	b.WriteString("    authority_class: Acceptance\n")
	b.WriteString("    instrument: Promotion\n")
	b.WriteString("    roles:\n")
	b.WriteString("      - Approver\n")
	b.WriteString("    attribution:\n")
	b.WriteString("      Approved By: " + detGovernanceName + "\n")
	b.WriteString("    audit_tier: Governed Audit\n")
	b.WriteString("    record:\n")
	b.WriteString("      id: " + spec.RecordID + "\n")
	b.WriteString("      act_recorded_at: " + detActRecordedAt + "\n")
	return []byte(b.String())
}

// detTransitionContext is the recorded ladder context of a propose execution.
type detTransitionContext struct {
	Field     string `yaml:"field"`
	From      string `yaml:"from"`
	To        string `yaml:"to"`
	Direction string `yaml:"direction"`
}

// DeterminationExecutionRecord is one canonical execution's persisted
// outcome recorded by the persist phase, for a later process to verify
// against. Kind distinguishes propose from determine executions; the
// target context is the subject for a propose and the proposal for a
// determine.
type DeterminationExecutionRecord struct {
	Kind         string `yaml:"kind"`
	Request      string `yaml:"request"`
	RecordRef    string `yaml:"record_ref"`
	RecordSHA256 string `yaml:"record_sha256"`
	TargetClass  string `yaml:"target_class"`
	TargetID     string `yaml:"target_id"`
	// TargetRealised reports whether the referenced target was realised
	// when the execution ran (always true for the canonical set).
	TargetRealised bool                  `yaml:"target_realised"`
	Transition     *detTransitionContext `yaml:"transition,omitempty"`
	// Governance act transcription (determine executions).
	Decision       string   `yaml:"decision,omitempty"`
	AuthorityClass string   `yaml:"authority_class,omitempty"`
	Instrument     string   `yaml:"instrument,omitempty"`
	Roles          []string `yaml:"roles,omitempty"`
	AuditTier      string   `yaml:"audit_tier,omitempty"`
	// Trust, visibility and semantic evidence (content-free).
	TrustResolved        string `yaml:"trust_resolved"`
	TrustMatched         int    `yaml:"trust_matched"`
	TrustAmbiguous       bool   `yaml:"trust_ambiguous"`
	VisibilityGated      bool   `yaml:"visibility_gated"`
	VisibilityDenied     bool   `yaml:"visibility_denied"`
	SemanticViolations   int    `yaml:"semantic_violations"`
	SemanticObservations int    `yaml:"semantic_observations"`
	GovernanceProposals  int    `yaml:"governance_proposals"`
	ProposalDigest       string `yaml:"proposal_digest"`
	Denial               bool   `yaml:"denial"`
}

// DeterminationManifest is the handoff between the determination persist
// phase and the determination verify phase (Terminate Process → Reopen
// Provider).
type DeterminationManifest struct {
	Provider         string                         `yaml:"provider"`
	Storage          string                         `yaml:"storage"`
	PostgresDatabase string                         `yaml:"postgres_database,omitempty"`
	RecordedAt       string                         `yaml:"recorded_at"`
	Executions       []DeterminationExecutionRecord `yaml:"executions"`
}

// DeterminationExecutionVerification is one canonical execution's
// after-restart verdict.
type DeterminationExecutionVerification struct {
	Kind                string `yaml:"kind"`
	Request             string `yaml:"request"`
	RecordRef           string `yaml:"record_ref"`
	ExistsAfterRestart  bool   `yaml:"exists_after_restart"`
	Retrieved           bool   `yaml:"retrieved"`
	SHA256Match         bool   `yaml:"sha256_match"`
	ContractValid       bool   `yaml:"contract_valid"`
	CollisionFailClosed bool   `yaml:"collision_fail_closed"`
	ReproductionMatch   bool   `yaml:"reproduction_match"`
	Pass                bool   `yaml:"pass"`
	Detail              string `yaml:"detail,omitempty"`
}

// DeterminationReport is the after-restart determination verification
// outcome for one provider.
type DeterminationReport struct {
	Provider             string                               `yaml:"provider"`
	ManifestStorage      string                               `yaml:"manifest_storage"`
	ProcessRestart       string                               `yaml:"process_restart"`
	VerifiedAt           string                               `yaml:"verified_at"`
	Executions           []DeterminationExecutionVerification `yaml:"executions"`
	CandidatesEnumerated int                                  `yaml:"candidates_enumerated"`
	CandidatesExpected   int                                  `yaml:"candidates_expected"`
	GovernanceEnumerated int                                  `yaml:"governance_enumerated"`
	GovernanceExpected   int                                  `yaml:"governance_expected"`
	Digest               string                               `yaml:"digest"`
	Pass                 bool                                 `yaml:"pass"`
	Failed               int                                  `yaml:"failed"`
}

// DeterminationPairAgreement is the agreement verdict for one provider pair.
type DeterminationPairAgreement struct {
	A      string `yaml:"a"`
	B      string `yaml:"b"`
	Agree  bool   `yaml:"agree"`
	Detail string `yaml:"detail"`
}

// DeterminationCrossReport is the three-way cross-provider determination
// restart equivalence outcome.
type DeterminationCrossReport struct {
	Providers   []string                     `yaml:"providers"`
	Comparisons []DeterminationPairAgreement `yaml:"comparisons"`
	Pass        bool                         `yaml:"pass"`
}

// DeterminationPersistPhase executes the determination persist phase in
// this process: reopen the durable storage the record persist phase left
// behind, seed the determination population, execute every canonical
// propose and determine request, and record each outcome for a later,
// independent process. For postgres it does NOT dispose the certification
// database — disposal remains the verify phase's discipline.
func DeterminationPersistPhase(m Manifest, postgresBaseDSN string) (DeterminationManifest, error) {
	dm := DeterminationManifest{
		Provider:         m.Provider,
		Storage:          m.Storage,
		PostgresDatabase: m.PostgresDatabase,
		RecordedAt:       nowRFC3339(),
	}

	st, err := openForVerify(m.Provider, m.Storage, postgresBaseDSN, m.PostgresDatabase)
	if err != nil {
		return dm, fmt.Errorf("open determination persist phase provider %q: %w", m.Provider, err)
	}
	defer closeStore(st)

	for i, doc := range [][]byte{
		[]byte(detSeedAssertionDoc),
		[]byte(detSeedRelationshipDoc),
		[]byte(detSeedEvidence1Doc),
		[]byte(detSeedEvidence2Doc),
	} {
		if _, err := st.Persist(doc); err != nil {
			return dm, fmt.Errorf("determination persist phase seed %d: %w", i, err)
		}
	}

	pe, err := determination.NewProposeExecutor()
	if err != nil {
		return dm, fmt.Errorf("determination persist phase propose executor: %w", err)
	}
	for _, spec := range detCanonicalProposes {
		payload, err := pe.Execute(st, detProposePayload(spec))
		if err != nil {
			return dm, fmt.Errorf("determination persist phase propose %s: %w", spec.Request, err)
		}
		var o determination.ProposeOutcome
		if err := yaml.Unmarshal(payload, &o); err != nil {
			return dm, fmt.Errorf("determination persist phase propose outcome %s: %w", spec.Request, err)
		}
		dm.Executions = append(dm.Executions, detProposeRecord(spec, &o))
	}

	de, err := determination.NewDetermineExecutor()
	if err != nil {
		return dm, fmt.Errorf("determination persist phase determine executor: %w", err)
	}
	for _, spec := range detCanonicalDeterminations {
		payload, err := de.Execute(st, detDeterminePayload(spec))
		if err != nil {
			return dm, fmt.Errorf("determination persist phase determine %s: %w", spec.Request, err)
		}
		var o determination.DetermineOutcome
		if err := yaml.Unmarshal(payload, &o); err != nil {
			return dm, fmt.Errorf("determination persist phase determine outcome %s: %w", spec.Request, err)
		}
		dm.Executions = append(dm.Executions, detDetermineRecord(spec, &o))
	}
	return dm, nil
}

// detProposeRecord extracts the manifest record of one propose outcome.
func detProposeRecord(spec detProposeSpec, o *determination.ProposeOutcome) DeterminationExecutionRecord {
	rec := DeterminationExecutionRecord{
		Kind:                 "propose",
		Request:              spec.Request,
		RecordRef:            o.RecordRef,
		RecordSHA256:         o.RecordSHA256,
		TargetClass:          o.Subject.TargetClass,
		TargetID:             o.Subject.Identifier,
		TargetRealised:       o.Subject.Realised,
		TrustResolved:        o.Trust.Resolved,
		TrustMatched:         o.Trust.Matched,
		TrustAmbiguous:       o.Trust.Ambiguous,
		VisibilityGated:      o.Visibility.Gated,
		VisibilityDenied:     o.Visibility.Denied,
		SemanticViolations:   o.SemanticViolations,
		SemanticObservations: o.SemanticObservations,
		GovernanceProposals:  o.GovernanceProposals,
		ProposalDigest:       o.ProposalDigest,
		Denial:               o.Denial,
	}
	if o.Transition != nil {
		rec.Transition = &detTransitionContext{
			Field: o.Transition.Field, From: o.Transition.From,
			To: o.Transition.To, Direction: o.Transition.Direction,
		}
	}
	return rec
}

// detDetermineRecord extracts the manifest record of one determine outcome.
func detDetermineRecord(spec detDetermineSpec, o *determination.DetermineOutcome) DeterminationExecutionRecord {
	return DeterminationExecutionRecord{
		Kind:                "determine",
		Request:             spec.Request,
		RecordRef:           o.RecordRef,
		RecordSHA256:        o.RecordSHA256,
		TargetClass:         o.Proposal.TargetClass,
		TargetID:            o.Proposal.Identifier,
		TargetRealised:      o.Proposal.Realised,
		Decision:            o.Decision,
		AuthorityClass:      o.AuthorityClass,
		Instrument:          o.Instrument,
		Roles:               o.Roles,
		AuditTier:           o.AuditTier,
		TrustResolved:       o.Trust.Resolved,
		TrustMatched:        o.Trust.Matched,
		TrustAmbiguous:      o.Trust.Ambiguous,
		VisibilityGated:     o.Visibility.Gated,
		VisibilityDenied:    o.Visibility.Denied,
		GovernanceProposals: o.GovernanceProposals,
		Denial:              o.Denial,
	}
}

// DeterminationVerifyPhase reopens the durable storage a previous process
// left behind (Terminate Process → Reopen Provider) and measures the
// determination estate across the restart against the recorded persist-phase
// outcomes. The phase mutates the candidate and governance populations
// (reproduction records) and never disposes postgres: run verify after
// determination-verify.
func DeterminationVerifyPhase(m Manifest, dm DeterminationManifest, postgresBaseDSN string) (DeterminationReport, error) {
	report := DeterminationReport{
		Provider:        m.Provider,
		ManifestStorage: m.Storage,
		ProcessRestart:  detProcessStatement,
		VerifiedAt:      nowRFC3339(),
	}

	st, err := openForVerify(m.Provider, m.Storage, postgresBaseDSN, m.PostgresDatabase)
	if err != nil {
		return report, fmt.Errorf("open determination verify phase provider %q: %w", m.Provider, err)
	}
	defer closeStore(st)

	pe, err := determination.NewProposeExecutor()
	if err != nil {
		return report, fmt.Errorf("determination verify phase propose executor: %w", err)
	}
	de, err := determination.NewDetermineExecutor()
	if err != nil {
		return report, fmt.Errorf("determination verify phase determine executor: %w", err)
	}

	recorded := map[string]DeterminationExecutionRecord{}
	for _, r := range dm.Executions {
		recorded[r.Request] = r
	}

	// Propose executions: (a) SD-1 persistence, (b) identity collision,
	// (c) deterministic reproduction.
	for i, spec := range detCanonicalProposes {
		rec, ok := recorded[spec.Request]
		v := detVerifyExecution(pe, st, "propose", spec.Request, rec, ok, &report)
		if v == nil {
			continue
		}
		reproPayload, err := pe.Execute(st, detProposePayload(detReproductionProposes[i]))
		if err != nil {
			v.Detail = "reproduction propose execution: " + err.Error()
			report.Failed++
			continue
		}
		var o determination.ProposeOutcome
		if err := yaml.Unmarshal(reproPayload, &o); err != nil {
			v.Detail = "reproduction propose outcome decode: " + err.Error()
			report.Failed++
			continue
		}
		repro := detProposeRecord(detReproductionProposes[i], &o)
		v.ReproductionMatch = detReproductionMatches(rec, repro)
		if !v.ReproductionMatch {
			v.Detail = fmt.Sprintf("reproduction diverged from the recorded outcome: transition %+v digest %s vs transition %+v digest %s",
				repro.Transition, repro.ProposalDigest, rec.Transition, rec.ProposalDigest)
			report.Failed++
			continue
		}
		v.Pass = true
	}

	// Determine executions: the same three measurements over the governance
	// record surface.
	for i, spec := range detCanonicalDeterminations {
		rec, ok := recorded[spec.Request]
		v := detVerifyExecution(de, st, "determine", spec.Request, rec, ok, &report)
		if v == nil {
			continue
		}
		reproPayload, err := de.Execute(st, detDeterminePayload(detReproductionDeterminations[i]))
		if err != nil {
			v.Detail = "reproduction determine execution: " + err.Error()
			report.Failed++
			continue
		}
		var o determination.DetermineOutcome
		if err := yaml.Unmarshal(reproPayload, &o); err != nil {
			v.Detail = "reproduction determine outcome decode: " + err.Error()
			report.Failed++
			continue
		}
		repro := detDetermineRecord(detReproductionDeterminations[i], &o)
		v.ReproductionMatch = detReproductionMatches(rec, repro)
		if !v.ReproductionMatch {
			v.Detail = fmt.Sprintf("reproduction diverged from the recorded outcome: decision %s digest %s vs decision %s digest %s",
				repro.Decision, repro.ProposalDigest, rec.Decision, rec.ProposalDigest)
			report.Failed++
			continue
		}
		v.Pass = true
	}

	// (d) Population enumeration after restart: each measured class
	// enumerates exactly the fixture population carried by the record
	// manifest plus the canonical and reproduction population this chain
	// produced.
	fixtureCandidates, fixtureGovernance := 0, 0
	for _, p := range m.Positives {
		if p.Class == detCandidateClass {
			fixtureCandidates++
		}
		if p.Class == detGovernanceClass {
			fixtureGovernance++
		}
	}
	candRefs, err := st.Enumerate(detCandidateClass)
	if err != nil {
		return report, fmt.Errorf("enumerate candidates after restart: %w", err)
	}
	report.CandidatesEnumerated = len(candRefs)
	report.CandidatesExpected = fixtureCandidates + len(detCanonicalProposes) + len(detReproductionProposes)
	govRefs, err := st.Enumerate(detGovernanceClass)
	if err != nil {
		return report, fmt.Errorf("enumerate governance records after restart: %w", err)
	}
	report.GovernanceEnumerated = len(govRefs)
	report.GovernanceExpected = fixtureGovernance + len(detCanonicalDeterminations) + len(detReproductionDeterminations)
	if report.CandidatesEnumerated != report.CandidatesExpected {
		report.Failed++
	}
	if report.GovernanceEnumerated != report.GovernanceExpected {
		report.Failed++
	}

	report.Pass = report.Failed == 0
	report.Digest = detReportDigest(report)
	return report, nil
}

// detVerifyExecution performs the identity-independent persistence and
// collision measurements shared by propose and determine executions: (a)
// the persisted record survives the restart byte-identical and layer-1
// valid, and (b) re-executing the canonical request after restart collides
// fail-closed at the record identity (ET-1). It appends the verdict to the
// report and increments Failed on every unsuccessful path; a nil return
// means the reproduction step must be skipped. The executor is one of the
// two determination executors, invoked with the canonical payload of the
// recorded kind.
func detVerifyExecution(exec interface {
	Execute(st store.Store, payload []byte) ([]byte, error)
}, st store.Store, kind, request string, rec DeterminationExecutionRecord, ok bool, report *DeterminationReport) *DeterminationExecutionVerification {
	v := DeterminationExecutionVerification{Kind: kind, Request: request}
	if !ok {
		v.Detail = "canonical execution absent from determination manifest"
		report.Executions = append(report.Executions, v)
		report.Failed++
		return nil
	}
	v.RecordRef = rec.RecordRef

	// (a) SD-1 persistence: the record survives the restart byte-identical
	// and layer-1 valid.
	parts := strings.SplitN(rec.RecordRef, "/", 2)
	if len(parts) != 2 {
		v.Detail = "record ref is not Class/ID: " + rec.RecordRef
		report.Executions = append(report.Executions, v)
		report.Failed++
		return nil
	}
	ref := store.RecordRef{Class: parts[0], ID: parts[1]}
	exists, err := st.Exists(ref)
	if err != nil {
		v.Detail = "exists after restart: " + err.Error()
		report.Executions = append(report.Executions, v)
		report.Failed++
		return nil
	}
	v.ExistsAfterRestart = exists
	if !exists {
		v.Detail = "determination record absent after restart: " + ref.String()
		report.Executions = append(report.Executions, v)
		report.Failed++
		return nil
	}
	back, err := st.Retrieve(ref)
	if err != nil {
		v.Detail = "retrieve after restart: " + err.Error()
		report.Executions = append(report.Executions, v)
		report.Failed++
		return nil
	}
	v.Retrieved = true
	sum := sha256.Sum256(back)
	v.SHA256Match = hex.EncodeToString(sum[:]) == rec.RecordSHA256
	if !v.SHA256Match {
		v.Detail = "retrieved determination record SHA-256 disagrees with the determination manifest"
		report.Executions = append(report.Executions, v)
		report.Failed++
		return nil
	}
	if valid, violations := gen.ValidateLatticeDocument(back); !valid {
		v.Detail = fmt.Sprintf("retrieved determination record is not contract-valid after restart: %v", violations)
		report.Executions = append(report.Executions, v)
		report.Failed++
		return nil
	}
	v.ContractValid = true

	// (b) Identity collision: re-executing the canonical request after
	// restart collides fail-closed at the record identity (ET-1) — the
	// candidate or governance record is never overwritten.
	_, err = exec.Execute(st, detCanonicalPayload(kind, request))
	v.CollisionFailClosed = store.IsET1(err)
	if !v.CollisionFailClosed {
		v.Detail = "re-execution after restart did not collide fail-closed"
		if err == nil {
			v.Detail = "re-execution after restart succeeded (record overwritten posture)"
		}
		report.Executions = append(report.Executions, v)
		report.Failed++
		return nil
	}
	report.Executions = append(report.Executions, v)
	return &report.Executions[len(report.Executions)-1]
}

// detCanonicalPayload renders the re-execution payload for one recorded
// execution. The propose and determine payloads are pure functions of the
// canonical specs, so the recorded kind and request identity select the
// same bytes the persist phase served.
func detCanonicalPayload(kind, request string) []byte {
	for _, spec := range detCanonicalProposes {
		if kind == "propose" && spec.Request == request {
			return detProposePayload(spec)
		}
	}
	for _, spec := range detCanonicalDeterminations {
		if kind == "determine" && spec.Request == request {
			return detDeterminePayload(spec)
		}
	}
	return nil
}

// detReproductionMatches compares the identity-independent content of a
// reproduction outcome against the recorded persist-phase outcome. The
// request identity, record reference and record SHA-256 are identity fields
// and are excluded; every measured field of the execution — transition,
// governance act transcription, trust, visibility, semantic tallies,
// proposal digest and denial posture — must agree.
func detReproductionMatches(rec, repro DeterminationExecutionRecord) bool {
	if rec.Kind != repro.Kind {
		return false
	}
	if rec.TargetClass != repro.TargetClass || rec.TargetID != repro.TargetID ||
		rec.TargetRealised != repro.TargetRealised {
		return false
	}
	if (rec.Transition == nil) != (repro.Transition == nil) {
		return false
	}
	if rec.Transition != nil && *rec.Transition != *repro.Transition {
		return false
	}
	if rec.Decision != repro.Decision || rec.AuthorityClass != repro.AuthorityClass ||
		rec.Instrument != repro.Instrument || rec.AuditTier != repro.AuditTier ||
		strings.Join(rec.Roles, "|") != strings.Join(repro.Roles, "|") {
		return false
	}
	if rec.TrustResolved != repro.TrustResolved || rec.TrustMatched != repro.TrustMatched ||
		rec.TrustAmbiguous != repro.TrustAmbiguous {
		return false
	}
	if rec.VisibilityGated != repro.VisibilityGated || rec.VisibilityDenied != repro.VisibilityDenied {
		return false
	}
	if rec.SemanticViolations != repro.SemanticViolations ||
		rec.SemanticObservations != repro.SemanticObservations ||
		rec.GovernanceProposals != repro.GovernanceProposals {
		return false
	}
	// ProposalDigest is propose-only evidence (a determination emits no
	// proposal of its own); for determine executions both sides carry the
	// zero value and the comparison is trivially satisfied.
	return rec.ProposalDigest == repro.ProposalDigest && rec.Denial == repro.Denial
}

// detReportDigest digests the after-restart verification content for
// three-way cross-provider comparison. The digest covers the per-execution
// verdicts and both measured populations — every field measured.
func detReportDigest(r DeterminationReport) string {
	h := sha256.New()
	for _, v := range r.Executions {
		fmt.Fprintf(h, "%s|%s|%s|%t|%t|%t|%t|%t\n", v.Kind, v.Request, v.RecordRef,
			v.ExistsAfterRestart, v.SHA256Match, v.ContractValid, v.CollisionFailClosed, v.ReproductionMatch)
	}
	fmt.Fprintf(h, "candidates|%d|%d\n", r.CandidatesEnumerated, r.CandidatesExpected)
	fmt.Fprintf(h, "governance|%d|%d\n", r.GovernanceEnumerated, r.GovernanceExpected)
	return hex.EncodeToString(h.Sum(nil))
}

// CompareDeterminationReports measures three-way cross-provider
// determination restart equivalence over the per-provider reports (pair
// agreement on the verification digest), mirroring CompareDiscoveryReports.
func CompareDeterminationReports(reports []DeterminationReport) (DeterminationCrossReport, error) {
	cross := DeterminationCrossReport{}
	if len(reports) < 2 {
		return cross, fmt.Errorf("determination-compare requires at least two reports, got %d", len(reports))
	}
	for _, r := range reports {
		cross.Providers = append(cross.Providers, r.Provider)
	}
	pass := true
	for i := 0; i < len(reports); i++ {
		for j := i + 1; j < len(reports); j++ {
			a, b := reports[i], reports[j]
			agreement := DeterminationPairAgreement{A: a.Provider, B: b.Provider}
			if a.Digest != b.Digest {
				agreement.Detail = fmt.Sprintf("determination restart digests differ: %s vs %s", a.Digest, b.Digest)
				pass = false
			} else {
				agreement.Agree = true
				agreement.Detail = fmt.Sprintf("determination estate agrees after restart: %d executions, identical reproduction and persistence", len(a.Executions))
			}
			if !agreement.Agree {
				pass = false
			}
			cross.Comparisons = append(cross.Comparisons, agreement)
		}
	}
	cross.Pass = pass
	return cross, nil
}
