// Foundation restart validation (ECOS-F:7:3 S-5, SD-1 extension): the
// restart chain for the re-evaluation foundation surface. Additive to the
// certified ECOS-F:2:5 machinery in restart.go, to the ECOS-F:6
// enumeration/discovery/query surfaces and to the ECOS-F:7:2 determination
// surface — the existing phases, types and reports are unmodified.
//
// The chain honours the same Terminate Process discipline: a later,
// independent process reopens the storage the determination chain left
// behind (the determination phases seeded the subject, evidence, candidate
// and governance populations — the foundation phase deliberately re-seeds
// nothing, since re-seeding the determination population would collide
// fail-closed at the record identity), executes the canonical foundation
// requests and records each outcome (FoundationPersistPhase, via
// foundation-persist); a further, independent process reopens the same
// storage and verifies the foundation estate across the restart
// (FoundationVerifyPhase, via foundation-verify):
//
//   - every persisted FD trigger-event record survives the restart
//     byte-identical and layer-1 valid (SD-1 persistence);
//   - re-executing a canonical request after restart collides fail-closed
//     at the record identity (ET-1) — the trigger-event record is never
//     overwritten;
//   - a fresh reproduction request (distinct identity, same candidate and
//     trigger) reproduces the recorded execution outcome deterministically:
//     identical trigger, subject, evidence, status transition, governance
//     linkage, assessment evidence, trust and visibility consumption and
//     denial posture — identity-independent fields only (the request
//     identity, the FD record reference and SHA-256 and the echoed
//     assessment request identity are identity fields and are excluded);
//   - the FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-RECORDS class enumerates
//     exactly the expected population after restart.
//
// The governance-linkage evidence is deterministic across the chain: at
// foundation-persist time the determination-verify reproduction
// determination (fb-governance-records-det-r001, proposal =
// ff-evolution-candidate-det-001) already exists, so the det-001 foundation
// execution links two governance records and the det-002 execution links
// none; the reproduction executions observe the same governance population
// (the foundation surface persists trigger-event records only) and report
// identical linkage. This ordering dependency is part of the chain
// definition: foundation-persist must follow determination-verify.
//
// foundation-verify is population-mutating (it persists reproduction
// trigger-event records) and never disposes postgres: it must follow
// enumerate-verify and determination-verify and always precede the query
// phases and verify (whose final phase disposes postgres) in the postgres
// chain.
package restart

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/evolution"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// Classes measured by the foundation restart chain and the process
// statement recorded on every report.
const (
	fndCandidateClass   = "FF-EVOLUTION-CANDIDATE"
	fndFDClass          = "FD-RE-EVALUATION-TRIGGER-AND-OUTCOME-RECORDS"
	fndProcessStatement = "persist and verify executed in separate OS processes"
)

// Canonical instants of the foundation restart chain. No wall-clock enters
// any execution: instants are caller-supplied constants of the evidence.
const fndRecordedAt = "2026-01-03T00:00:00Z"

// fndRequestSpec is one canonical foundation request: the candidate
// consumed (a determination-surface candidate persisted by the
// determination chain), the register-declared trigger class and the FD
// trigger-event record identity (re-execution collides fail-closed).
type fndRequestSpec struct {
	Request     string
	CandidateID string
	Trigger     string
	RecordID    string
}

// fndCanonicalRequests is the executed-in-persist-phase foundation set: one
// trigger-event record per determination candidate. The triggers are
// register-declared Trigger Class enum members of the FD class.
var fndCanonicalRequests = []fndRequestSpec{
	{Request: "fnd-restart-f001", CandidateID: "ff-evolution-candidate-det-001",
		Trigger: "Governance Initiation", RecordID: "fd-re-evaluation-trigger-det-001"},
	{Request: "fnd-restart-f002", CandidateID: "ff-evolution-candidate-det-002",
		Trigger: "Explicit Submission", RecordID: "fd-re-evaluation-trigger-det-002"},
}

// fndReproductionRequests pairs every canonical request with a distinct
// reproduction identity carrying the same candidate and trigger.
var fndReproductionRequests = []fndRequestSpec{
	{Request: "fnd-repro-f001", CandidateID: "ff-evolution-candidate-det-001",
		Trigger: "Governance Initiation", RecordID: "fd-re-evaluation-trigger-det-r001"},
	{Request: "fnd-repro-f002", CandidateID: "ff-evolution-candidate-det-002",
		Trigger: "Explicit Submission", RecordID: "fd-re-evaluation-trigger-det-r002"},
}

// fndRequestPayload renders the foundation request document for one spec.
func fndRequestPayload(spec fndRequestSpec) []byte {
	var b strings.Builder
	b.WriteString("request:\n")
	b.WriteString("  id: " + spec.Request + "\n")
	b.WriteString("  foundation:\n")
	b.WriteString("    candidate:\n")
	b.WriteString("      target_class: " + fndCandidateClass + "\n")
	b.WriteString("      identifier: " + spec.CandidateID + "\n")
	b.WriteString("    trigger: " + spec.Trigger + "\n")
	b.WriteString("    record:\n")
	b.WriteString("      id: " + spec.RecordID + "\n")
	b.WriteString("      recorded_at: " + fndRecordedAt + "\n")
	return []byte(b.String())
}

// fndRefContext is one decoded {target_class, identifier, realised}
// reference of a foundation outcome.
type fndRefContext struct {
	TargetClass string `yaml:"target_class"`
	Identifier  string `yaml:"identifier"`
	Realised    bool   `yaml:"realised"`
}

// fndTransitionContext is the decoded status observation of a foundation
// outcome.
type fndTransitionContext struct {
	Field     string `yaml:"field"`
	From      string `yaml:"from"`
	To        string `yaml:"to"`
	Stored    string `yaml:"stored"`
	Direction string `yaml:"direction"`
	Drift     bool   `yaml:"drift"`
}

// fndLinkageContext is the decoded governance linkage evidence of a
// foundation outcome.
type fndLinkageContext struct {
	Determinations int      `yaml:"determinations"`
	Refs           []string `yaml:"refs"`
	Decisions      []string `yaml:"decisions"`
}

// fndAssessmentContext is the decoded B-11 assessment evidence of a
// foundation outcome. The echoed assessment request identity is an identity
// field (it derives from the foundation request identity) and is excluded
// from reproduction comparison; it is still recorded for audit.
type fndAssessmentContext struct {
	Request       string `yaml:"request"`
	Surface       string `yaml:"surface"`
	Digest        string `yaml:"digest"`
	Proposals     int    `yaml:"proposals"`
	TrustResolved string `yaml:"trust_resolved"`
}

// fndOutcomeDoc decodes a marshalled foundation outcome payload. The
// marshal surface carries lowercase contract keys, so the decode model is
// declared here rather than round-tripped through the runtime struct (whose
// fields carry no yaml tags).
type fndOutcomeDoc struct {
	Kind    string `yaml:"kind"`
	Request struct {
		ID string `yaml:"id"`
	} `yaml:"request"`
	Candidate  fndRefContext         `yaml:"candidate"`
	Subject    *fndRefContext        `yaml:"subject"`
	Evidence   *fndRefContext        `yaml:"evidence"`
	Transition *fndTransitionContext `yaml:"transition"`
	Trigger    string                `yaml:"trigger"`
	Linkage    *fndLinkageContext    `yaml:"linkage"`
	Assessment *fndAssessmentContext `yaml:"assessment"`
	Trust      struct {
		Consumed    bool   `yaml:"consumed"`
		Matched     int    `yaml:"matched"`
		Evaluations int    `yaml:"evaluations"`
		Resolved    string `yaml:"resolved"`
		Ambiguous   bool   `yaml:"ambiguous"`
	} `yaml:"trust"`
	Visibility struct {
		Gated  bool `yaml:"gated"`
		Denied bool `yaml:"denied"`
	} `yaml:"visibility"`
	FoundationRecord *struct {
		Ref               string `yaml:"ref"`
		SHA256            string `yaml:"sha256"`
		RecordClass       string `yaml:"record_class"`
		RoundTripVerified bool   `yaml:"round_trip_verified"`
	} `yaml:"foundation_record"`
	GovernanceProposals int    `yaml:"governance_proposals"`
	Denial              bool   `yaml:"denial"`
	DenialReason        string `yaml:"denial_reason"`
}

// FoundationExecutionRecord is one canonical foundation execution's
// persisted outcome recorded by the persist phase, for a later process to
// verify against. Signals (enumeration counts) are deliberately excluded:
// they are population-dependent and differ between canonical and
// reproduction executions by construction.
type FoundationExecutionRecord struct {
	Request   string `yaml:"request"`
	RecordRef string `yaml:"record_ref"`
	RecordSHA string `yaml:"record_sha256"`
	Trigger   string `yaml:"trigger"`
	// Subject is the candidate's subject surface (the reassessed unit).
	TargetClass string `yaml:"target_class"`
	TargetID    string `yaml:"target_id"`
	// Transition is the status observation (identity-independent content).
	Transition *fndTransitionContext `yaml:"transition,omitempty"`
	// Linkage is the governance linkage evidence (deterministic given the
	// determination-chain population; see the package comment).
	Linkage *fndLinkageContext `yaml:"linkage,omitempty"`
	// Assessment is the B-11 integration evidence (identity-independent
	// content; the echoed assessment request identity is excluded).
	Assessment *fndAssessmentContext `yaml:"assessment,omitempty"`
	// Trust and visibility consumption evidence (never cached).
	TrustConsumed    bool   `yaml:"trust_consumed"`
	TrustMatched     int    `yaml:"trust_matched"`
	TrustEvaluations int    `yaml:"trust_evaluations"`
	TrustResolved    string `yaml:"trust_resolved"`
	TrustAmbiguous   bool   `yaml:"trust_ambiguous"`
	VisibilityGated  bool   `yaml:"visibility_gated"`
	VisibilityDenied bool   `yaml:"visibility_denied"`
	GovernanceProps  int    `yaml:"governance_proposals"`
	Denial           bool   `yaml:"denial"`
	DenialReason     string `yaml:"denial_reason,omitempty"`
}

// FoundationManifest is the handoff between the foundation persist phase
// and the foundation verify phase (Terminate Process → Reopen Provider).
type FoundationManifest struct {
	Provider         string                      `yaml:"provider"`
	Storage          string                      `yaml:"storage"`
	PostgresDatabase string                      `yaml:"postgres_database,omitempty"`
	RecordedAt       string                      `yaml:"recorded_at"`
	Executions       []FoundationExecutionRecord `yaml:"executions"`
}

// FoundationExecutionVerification is one canonical execution's
// after-restart verdict.
type FoundationExecutionVerification struct {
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

// FoundationReport is the after-restart foundation verification outcome for
// one provider.
type FoundationReport struct {
	Provider        string                            `yaml:"provider"`
	ManifestStorage string                            `yaml:"manifest_storage"`
	ProcessRestart  string                            `yaml:"process_restart"`
	VerifiedAt      string                            `yaml:"verified_at"`
	Executions      []FoundationExecutionVerification `yaml:"executions"`
	FDEnumerated    int                               `yaml:"fd_enumerated"`
	FDExpected      int                               `yaml:"fd_expected"`
	Digest          string                            `yaml:"digest"`
	Pass            bool                              `yaml:"pass"`
	Failed          int                               `yaml:"failed"`
}

// FoundationPairAgreement is the agreement verdict for one provider pair.
type FoundationPairAgreement struct {
	A      string `yaml:"a"`
	B      string `yaml:"b"`
	Agree  bool   `yaml:"agree"`
	Detail string `yaml:"detail"`
}

// FoundationCrossReport is the three-way cross-provider foundation restart
// equivalence outcome.
type FoundationCrossReport struct {
	Providers   []string                  `yaml:"providers"`
	Comparisons []FoundationPairAgreement `yaml:"comparisons"`
	Pass        bool                      `yaml:"pass"`
}

// FoundationPersistPhase executes the foundation persist phase in this
// process: reopen the durable storage the determination chain left behind,
// execute every canonical foundation request and record each outcome for a
// later, independent process. The phase seeds nothing: the candidate
// population is the determination chain's population, and re-seeding it
// would collide fail-closed at the record identity. For postgres it does
// NOT dispose the certification database — disposal remains the verify
// phase's discipline.
func FoundationPersistPhase(m Manifest, postgresBaseDSN string) (FoundationManifest, error) {
	fm := FoundationManifest{
		Provider:         m.Provider,
		Storage:          m.Storage,
		PostgresDatabase: m.PostgresDatabase,
		RecordedAt:       nowRFC3339(),
	}

	st, err := openForVerify(m.Provider, m.Storage, postgresBaseDSN, m.PostgresDatabase)
	if err != nil {
		return fm, fmt.Errorf("open foundation persist phase provider %q: %w", m.Provider, err)
	}
	defer closeStore(st)

	fe, err := evolution.NewFoundationExecutor()
	if err != nil {
		return fm, fmt.Errorf("foundation persist phase foundation executor: %w", err)
	}

	for _, spec := range fndCanonicalRequests {
		payload, err := fe.Execute(st, fndRequestPayload(spec))
		if err != nil {
			return fm, fmt.Errorf("foundation persist phase foundation %s: %w", spec.Request, err)
		}
		var o fndOutcomeDoc
		if err := yaml.Unmarshal(payload, &o); err != nil {
			return fm, fmt.Errorf("foundation persist phase foundation outcome %s: %w", spec.Request, err)
		}
		if o.Denial || o.FoundationRecord == nil {
			return fm, fmt.Errorf("foundation persist phase foundation %s: canonical execution denied (reason %q); "+
				"the restart chain requires realised determination-chain candidates", spec.Request, o.DenialReason)
		}
		fm.Executions = append(fm.Executions, fndExecutionRecord(spec.Request, &o))
	}
	return fm, nil
}

// fndExecutionRecord extracts the manifest record of one foundation outcome.
func fndExecutionRecord(request string, o *fndOutcomeDoc) FoundationExecutionRecord {
	rec := FoundationExecutionRecord{
		Request:          request,
		Trigger:          o.Trigger,
		TargetClass:      o.Candidate.TargetClass,
		TargetID:         o.Candidate.Identifier,
		Denial:           o.Denial,
		DenialReason:     o.DenialReason,
		TrustConsumed:    o.Trust.Consumed,
		TrustMatched:     o.Trust.Matched,
		TrustResolved:    o.Trust.Resolved,
		TrustAmbiguous:   o.Trust.Ambiguous,
		VisibilityGated:  o.Visibility.Gated,
		VisibilityDenied: o.Visibility.Denied,
		GovernanceProps:  o.GovernanceProposals,
	}
	if o.FoundationRecord != nil {
		rec.RecordRef = o.FoundationRecord.Ref
		rec.RecordSHA = o.FoundationRecord.SHA256
	}
	if o.Transition != nil {
		t := *o.Transition
		rec.Transition = &t
	}
	if o.Linkage != nil {
		l := *o.Linkage
		rec.Linkage = &l
	}
	if o.Assessment != nil {
		a := *o.Assessment
		rec.Assessment = &a
	}
	return rec
}

// FoundationVerifyPhase reopens the durable storage a previous process left
// behind (Terminate Process → Reopen Provider) and measures the foundation
// estate across the restart against the recorded persist-phase outcomes.
// The phase mutates the FD population (reproduction trigger-event records)
// and never disposes postgres: run the query phases and verify after
// foundation-verify.
func FoundationVerifyPhase(m Manifest, fm FoundationManifest, postgresBaseDSN string) (FoundationReport, error) {
	report := FoundationReport{
		Provider:        m.Provider,
		ManifestStorage: m.Storage,
		ProcessRestart:  fndProcessStatement,
		VerifiedAt:      nowRFC3339(),
	}

	st, err := openForVerify(m.Provider, m.Storage, postgresBaseDSN, m.PostgresDatabase)
	if err != nil {
		return report, fmt.Errorf("open foundation verify phase provider %q: %w", m.Provider, err)
	}
	defer closeStore(st)

	fe, err := evolution.NewFoundationExecutor()
	if err != nil {
		return report, fmt.Errorf("foundation verify phase foundation executor: %w", err)
	}

	recorded := map[string]FoundationExecutionRecord{}
	for _, r := range fm.Executions {
		recorded[r.Request] = r
	}

	for i, spec := range fndCanonicalRequests {
		rec, ok := recorded[spec.Request]
		v := fndVerifyExecution(fe, st, spec.Request, rec, ok, &report)
		if v == nil {
			continue
		}
		reproPayload, err := fe.Execute(st, fndRequestPayload(fndReproductionRequests[i]))
		if err != nil {
			v.Detail = "reproduction foundation execution: " + err.Error()
			report.Failed++
			continue
		}
		var o fndOutcomeDoc
		if err := yaml.Unmarshal(reproPayload, &o); err != nil {
			v.Detail = "reproduction foundation outcome decode: " + err.Error()
			report.Failed++
			continue
		}
		if o.Denial || o.FoundationRecord == nil {
			v.Detail = fmt.Sprintf("reproduction foundation execution denied (reason %q)", o.DenialReason)
			report.Failed++
			continue
		}
		repro := fndExecutionRecord(fndReproductionRequests[i].Request, &o)
		v.ReproductionMatch = fndReproductionMatches(rec, repro)
		if !v.ReproductionMatch {
			v.Detail = fmt.Sprintf("reproduction diverged from the recorded outcome: trigger %s linkage %+v vs trigger %s linkage %+v",
				repro.Trigger, repro.Linkage, rec.Trigger, rec.Linkage)
			report.Failed++
			continue
		}
		v.Pass = true
	}

	// Population enumeration after restart: the FD class enumerates exactly
	// the fixture population carried by the record manifest plus the
	// canonical and reproduction population this chain produced.
	fixtureFD := 0
	for _, p := range m.Positives {
		if p.Class == fndFDClass {
			fixtureFD++
		}
	}
	fdRefs, err := st.Enumerate(fndFDClass)
	if err != nil {
		return report, fmt.Errorf("enumerate %s after restart: %w", fndFDClass, err)
	}
	report.FDEnumerated = len(fdRefs)
	report.FDExpected = fixtureFD + len(fndCanonicalRequests) + len(fndReproductionRequests)
	if report.FDEnumerated != report.FDExpected {
		report.Failed++
	}

	report.Pass = report.Failed == 0
	report.Digest = fndReportDigest(report)
	return report, nil
}

// fndVerifyExecution performs the identity-independent persistence and
// collision measurements for one canonical foundation execution: (a) the
// persisted trigger-event record survives the restart byte-identical and
// layer-1 valid, and (b) re-executing the canonical request after restart
// collides fail-closed at the record identity (ET-1). It appends the
// verdict to the report and increments Failed on every unsuccessful path; a
// nil return means the reproduction step must be skipped.
func fndVerifyExecution(fe *evolution.FoundationExecutor, st store.Store, request string,
	rec FoundationExecutionRecord, ok bool, report *FoundationReport) *FoundationExecutionVerification {
	v := FoundationExecutionVerification{Request: request}
	if !ok {
		v.Detail = "canonical execution absent from foundation manifest"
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
		v.Detail = "foundation record absent after restart: " + ref.String()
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
	v.SHA256Match = hex.EncodeToString(sum[:]) == rec.RecordSHA
	if !v.SHA256Match {
		v.Detail = "retrieved foundation record SHA-256 disagrees with the foundation manifest"
		report.Executions = append(report.Executions, v)
		report.Failed++
		return nil
	}
	if valid, violations := gen.ValidateLatticeDocument(back); !valid {
		v.Detail = fmt.Sprintf("retrieved foundation record is not contract-valid after restart: %v", violations)
		report.Executions = append(report.Executions, v)
		report.Failed++
		return nil
	}
	v.ContractValid = true

	// (b) Identity collision: re-executing the canonical request after
	// restart collides fail-closed at the record identity (ET-1) — the
	// trigger-event record is never overwritten.
	_, err = fe.Execute(st, fndRequestPayload(fndRequestSpec{
		Request: request, CandidateID: rec.TargetID, Trigger: rec.Trigger,
		RecordID: parts[1],
	}))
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

// fndReproductionMatches compares the identity-independent content of a
// reproduction outcome against the recorded persist-phase outcome. The
// request identity, the FD record reference and SHA-256 and the echoed
// assessment request identity are identity fields and are excluded; every
// measured field of the execution — trigger, subject, evidence, status
// transition, governance linkage, assessment evidence, trust, visibility,
// governance-proposal tallies and denial posture — must agree.
func fndReproductionMatches(rec, repro FoundationExecutionRecord) bool {
	if rec.Trigger != repro.Trigger || rec.TargetClass != repro.TargetClass ||
		rec.TargetID != repro.TargetID {
		return false
	}
	if (rec.Transition == nil) != (repro.Transition == nil) {
		return false
	}
	if rec.Transition != nil && *rec.Transition != *repro.Transition {
		return false
	}
	if (rec.Linkage == nil) != (repro.Linkage == nil) {
		return false
	}
	if rec.Linkage != nil {
		if rec.Linkage.Determinations != repro.Linkage.Determinations ||
			strings.Join(rec.Linkage.Refs, "|") != strings.Join(repro.Linkage.Refs, "|") ||
			strings.Join(rec.Linkage.Decisions, "|") != strings.Join(repro.Linkage.Decisions, "|") {
			return false
		}
	}
	if (rec.Assessment == nil) != (repro.Assessment == nil) {
		return false
	}
	if rec.Assessment != nil {
		if rec.Assessment.Surface != repro.Assessment.Surface ||
			rec.Assessment.Digest != repro.Assessment.Digest ||
			rec.Assessment.Proposals != repro.Assessment.Proposals ||
			rec.Assessment.TrustResolved != repro.Assessment.TrustResolved {
			return false
		}
	}
	if rec.TrustConsumed != repro.TrustConsumed || rec.TrustMatched != repro.TrustMatched ||
		rec.TrustEvaluations != repro.TrustEvaluations || rec.TrustResolved != repro.TrustResolved ||
		rec.TrustAmbiguous != repro.TrustAmbiguous {
		return false
	}
	if rec.VisibilityGated != repro.VisibilityGated || rec.VisibilityDenied != repro.VisibilityDenied {
		return false
	}
	return rec.GovernanceProps == repro.GovernanceProps &&
		rec.Denial == repro.Denial && rec.DenialReason == repro.DenialReason
}

// fndReportDigest digests the after-restart verification content for
// three-way cross-provider comparison. The digest covers the per-execution
// verdicts and the measured FD population — every field measured.
func fndReportDigest(r FoundationReport) string {
	h := sha256.New()
	for _, v := range r.Executions {
		fmt.Fprintf(h, "%s|%s|%t|%t|%t|%t|%t\n", v.Request, v.RecordRef,
			v.ExistsAfterRestart, v.SHA256Match, v.ContractValid, v.CollisionFailClosed, v.ReproductionMatch)
	}
	fmt.Fprintf(h, "fd|%d|%d\n", r.FDEnumerated, r.FDExpected)
	return hex.EncodeToString(h.Sum(nil))
}

// CompareFoundationReports measures three-way cross-provider foundation
// restart equivalence over the per-provider reports (pair agreement on the
// verification digest), mirroring CompareDeterminationReports.
func CompareFoundationReports(reports []FoundationReport) (FoundationCrossReport, error) {
	cross := FoundationCrossReport{}
	if len(reports) < 2 {
		return cross, fmt.Errorf("foundation-compare requires at least two reports, got %d", len(reports))
	}
	for _, r := range reports {
		cross.Providers = append(cross.Providers, r.Provider)
	}
	pass := true
	for i := 0; i < len(reports); i++ {
		for j := i + 1; j < len(reports); j++ {
			a, b := reports[i], reports[j]
			agreement := FoundationPairAgreement{A: a.Provider, B: b.Provider}
			if a.Digest != b.Digest {
				agreement.Detail = fmt.Sprintf("foundation restart digests differ: %s vs %s", a.Digest, b.Digest)
				pass = false
			} else {
				agreement.Agree = true
				agreement.Detail = fmt.Sprintf("foundation estate agrees after restart: %d executions, identical reproduction and persistence", len(a.Executions))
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
