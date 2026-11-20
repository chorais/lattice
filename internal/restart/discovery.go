// Discovery restart validation (ECOS-F:6:2 S-4/T-21..T-24): the SD-1
// restart chain for the B-8 discovery surface. Additive to the certified
// ECOS-F:2:5 machinery in restart.go and to the ECOS-F:6:1 enumeration
// surface in enumeration.go — the existing phases, types and reports are
// unmodified.
//
// The chain honours the same Terminate Process discipline: the record
// corpus is persisted by PersistPhase (unchanged); a later, independent
// process executes the canonical discovery requests against that durable
// storage (DiscoveryPersistPhase, via discovery-persist); a further,
// independent process reopens the same storage and verifies the discovery
// estate across the restart (DiscoveryVerifyPhase, via discovery-verify):
//
//   - every persisted discovery record survives the restart byte-identical
//     and layer-1 valid (SD-1 persistence);
//   - re-executing a canonical request after restart collides fail-closed
//     at the record identity (ET-1) — the discovery record is never
//     overwritten;
//   - a fresh reproduction request (distinct identity, same scope)
//     reproduces the recorded execution outcome deterministically:
//     identical result references, identical canonical-ordering digest and
//     identical tallies — identity-independent fields only;
//   - the FD-DISCOVERY-RESULT-RECORDS class enumerates exactly the
//     expected discovery-record population after restart.
//
// discovery-verify is read-only over the certification database: it does
// NOT dispose postgres — disposal remains the verify phase's discipline,
// so run verify after discovery-verify in the postgres chain. It is also
// population-mutating (it persists reproduction records), so enumerate-
// verify must not follow it in the chain: discovery-verify runs after
// enumerate-verify (or replaces it) and always precedes verify.
package restart

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/discovery"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// Canonical discovery restart requests. The set is fixed: the restart
// chain measures deterministic reproduction, so the requests are constants
// of the evidence, not parameters.
const (
	discRestartRequest1  = "disc-restart-001"
	discRestartRequest2  = "disc-restart-002"
	discRestartRequest3  = "disc-restart-003"
	discReproduction1    = "disc-repro-001"
	discReproduction2    = "disc-repro-002"
	discReproduction3    = "disc-repro-003"
	discRecordClass      = "FD-DISCOVERY-RESULT-RECORDS"
	discProcessStatement = "persist and verify executed in separate OS processes"
)

// discRequestSpec is one canonical discovery request.
type discRequestSpec struct {
	ID      string
	Classes []string
}

// discCanonicalRequests is the executed-in-persist-phase request set.
// Request 3 scopes a class whose realised records are denied uniformly by
// the B-7 gate (no chartered ACCESS action), so it carries the empty-result
// denial-count posture through the restart chain.
var discCanonicalRequests = []discRequestSpec{
	{ID: discRestartRequest1, Classes: []string{"FA-ASSERTION"}},
	{ID: discRestartRequest2, Classes: []string{"FA-ASSERTION", "FA-COLLECTION"}},
	{ID: discRestartRequest3, Classes: []string{"FA-RELATIONSHIP"}},
}

// discReproductionRequests pairs every canonical request with a distinct
// reproduction identity carrying the same scope.
var discReproductionRequests = []discRequestSpec{
	{ID: discReproduction1, Classes: []string{"FA-ASSERTION"}},
	{ID: discReproduction2, Classes: []string{"FA-ASSERTION", "FA-COLLECTION"}},
	{ID: discReproduction3, Classes: []string{"FA-RELATIONSHIP"}},
}

// discPayload renders the discovery request document for one request spec.
func discPayload(spec discRequestSpec) []byte {
	var b strings.Builder
	b.WriteString("request: " + spec.ID + "\n")
	b.WriteString("scope:\n  classes:\n")
	for _, c := range spec.Classes {
		b.WriteString("    - " + c + "\n")
	}
	return []byte(b.String())
}

// DiscoveryRequestRecord is one canonical request's persisted execution
// recorded by the persist phase, for a later process to verify against.
type DiscoveryRequestRecord struct {
	Request              string   `yaml:"request"`
	ScopeClasses         []string `yaml:"scope_classes"`
	RecordRef            string   `yaml:"record_ref"`
	RecordSHA256         string   `yaml:"record_sha256"`
	Denial               bool     `yaml:"denial"`
	Enumerated           int      `yaml:"enumerated"`
	VisibilityDenied     int      `yaml:"visibility_denied"`
	Evaluated            int      `yaml:"evaluated"`
	Results              int      `yaml:"results"`
	ResultRefs           []string `yaml:"result_refs"`
	OrderingDigest       string   `yaml:"ordering_digest"`
	SemanticViolations   int      `yaml:"semantic_violations"`
	SemanticObservations int      `yaml:"semantic_observations"`
	GovernanceProposals  int      `yaml:"governance_proposals"`
}

// DiscoveryManifest is the handoff between the discovery persist phase and
// the discovery verify phase (Terminate Process → Reopen Provider).
type DiscoveryManifest struct {
	Provider         string                   `yaml:"provider"`
	Storage          string                   `yaml:"storage"`
	PostgresDatabase string                   `yaml:"postgres_database,omitempty"`
	RecordedAt       string                   `yaml:"recorded_at"`
	Requests         []DiscoveryRequestRecord `yaml:"requests"`
}

// DiscoveryRequestVerification is one canonical request's after-restart
// verdict.
type DiscoveryRequestVerification struct {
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

// DiscoveryReport is the after-restart discovery verification outcome for
// one provider.
type DiscoveryReport struct {
	Provider                   string                         `yaml:"provider"`
	ManifestStorage            string                         `yaml:"manifest_storage"`
	ProcessRestart             string                         `yaml:"process_restart"`
	VerifiedAt                 string                         `yaml:"verified_at"`
	Requests                   []DiscoveryRequestVerification `yaml:"requests"`
	DiscoveryRecordsEnumerated int                            `yaml:"discovery_records_enumerated"`
	DiscoveryRecordsExpected   int                            `yaml:"discovery_records_expected"`
	Digest                     string                         `yaml:"digest"`
	Pass                       bool                           `yaml:"pass"`
	Failed                     int                            `yaml:"failed"`
}

// DiscoveryPairAgreement is the agreement verdict for one provider pair.
type DiscoveryPairAgreement struct {
	A      string `yaml:"a"`
	B      string `yaml:"b"`
	Agree  bool   `yaml:"agree"`
	Detail string `yaml:"detail"`
}

// DiscoveryCrossReport is the three-way cross-provider discovery restart
// equivalence outcome.
type DiscoveryCrossReport struct {
	Providers   []string                 `yaml:"providers"`
	Comparisons []DiscoveryPairAgreement `yaml:"comparisons"`
	Pass        bool                     `yaml:"pass"`
}

// DiscoveryPersistPhase executes the discovery persist phase in this
// process: reopen the durable storage the record persist phase left
// behind, execute every canonical discovery request, and record each
// outcome for a later, independent process. For postgres it does NOT
// dispose the certification database — disposal remains the verify phase's
// discipline.
func DiscoveryPersistPhase(m Manifest, postgresBaseDSN string) (DiscoveryManifest, error) {
	dm := DiscoveryManifest{
		Provider:         m.Provider,
		Storage:          m.Storage,
		PostgresDatabase: m.PostgresDatabase,
		RecordedAt:       nowRFC3339(),
	}

	st, err := openForVerify(m.Provider, m.Storage, postgresBaseDSN, m.PostgresDatabase)
	if err != nil {
		return dm, fmt.Errorf("open discovery persist phase provider %q: %w", m.Provider, err)
	}
	defer closeStore(st)

	exec, err := discovery.NewExecutor()
	if err != nil {
		return dm, fmt.Errorf("discovery persist phase executor: %w", err)
	}
	for _, spec := range discCanonicalRequests {
		payload, err := exec.Execute(st, discPayload(spec))
		if err != nil {
			return dm, fmt.Errorf("discovery persist phase request %s: %w", spec.ID, err)
		}
		var o discovery.Outcome
		if err := yaml.Unmarshal(payload, &o); err != nil {
			return dm, fmt.Errorf("discovery persist phase outcome %s: %w", spec.ID, err)
		}
		dm.Requests = append(dm.Requests, DiscoveryRequestRecord{
			Request:              spec.ID,
			ScopeClasses:         o.ScopeClasses,
			RecordRef:            o.RecordRef,
			RecordSHA256:         o.RecordSHA256,
			Denial:               o.Denial,
			Enumerated:           o.Enumerated,
			VisibilityDenied:     o.VisibilityDenied,
			Evaluated:            o.Evaluated,
			Results:              o.Results,
			ResultRefs:           o.ResultRefs,
			OrderingDigest:       o.OrderingDigest,
			SemanticViolations:   o.SemanticViolations,
			SemanticObservations: o.SemanticObservations,
			GovernanceProposals:  o.GovernanceProposals,
		})
	}
	return dm, nil
}

// DiscoveryVerifyPhase reopens the durable storage a previous process left
// behind (Terminate Process → Reopen Provider) and measures the discovery
// estate across the restart against the recorded persist-phase outcomes.
// The phase mutates the discovery-record population (reproduction records)
// and never disposes postgres: run verify after discovery-verify.
func DiscoveryVerifyPhase(m Manifest, dm DiscoveryManifest, postgresBaseDSN string) (DiscoveryReport, error) {
	report := DiscoveryReport{
		Provider:        m.Provider,
		ManifestStorage: m.Storage,
		ProcessRestart:  discProcessStatement,
		VerifiedAt:      nowRFC3339(),
	}

	st, err := openForVerify(m.Provider, m.Storage, postgresBaseDSN, m.PostgresDatabase)
	if err != nil {
		return report, fmt.Errorf("open discovery verify phase provider %q: %w", m.Provider, err)
	}
	defer closeStore(st)

	exec, err := discovery.NewExecutor()
	if err != nil {
		return report, fmt.Errorf("discovery verify phase executor: %w", err)
	}

	recorded := map[string]DiscoveryRequestRecord{}
	for _, r := range dm.Requests {
		recorded[r.Request] = r
	}

	for i, spec := range discCanonicalRequests {
		v := DiscoveryRequestVerification{Request: spec.ID}
		rec, ok := recorded[spec.ID]
		if !ok {
			v.Detail = "canonical request absent from discovery manifest"
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		v.RecordRef = rec.RecordRef

		// (a) SD-1 persistence: the discovery record survives the restart
		// byte-identical and layer-1 valid.
		parts := strings.SplitN(rec.RecordRef, "/", 2)
		if len(parts) != 2 {
			v.Detail = "record ref is not Class/ID: " + rec.RecordRef
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		ref := store.RecordRef{Class: parts[0], ID: parts[1]}
		exists, err := st.Exists(ref)
		if err != nil {
			v.Detail = "exists after restart: " + err.Error()
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		v.ExistsAfterRestart = exists
		if !exists {
			v.Detail = "discovery record absent after restart: " + ref.String()
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		back, err := st.Retrieve(ref)
		if err != nil {
			v.Detail = "retrieve after restart: " + err.Error()
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		v.Retrieved = true
		sum := sha256.Sum256(back)
		v.SHA256Match = hex.EncodeToString(sum[:]) == rec.RecordSHA256
		if !v.SHA256Match {
			v.Detail = "retrieved discovery record SHA-256 disagrees with the discovery manifest"
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		if ok, violations := gen.ValidateLatticeDocument(back); !ok {
			v.Detail = fmt.Sprintf("retrieved discovery record is not contract-valid after restart: %v", violations)
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		v.ContractValid = true

		// (b) Identity collision: re-executing the canonical request after
		// restart collides fail-closed at the record identity (ET-1) —
		// the record is never overwritten.
		_, err = exec.Execute(st, discPayload(spec))
		v.CollisionFailClosed = store.IsET1(err)
		if !v.CollisionFailClosed {
			v.Detail = "re-execution after restart did not collide fail-closed"
			if err == nil {
				v.Detail = "re-execution after restart succeeded (record overwritten posture)"
			}
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}

		// (c) Deterministic reproduction: a fresh identity with the same
		// scope reproduces the identity-independent outcome content.
		reproPayload, err := exec.Execute(st, discPayload(discReproductionRequests[i]))
		if err != nil {
			v.Detail = "reproduction execution: " + err.Error()
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		var o discovery.Outcome
		if err := yaml.Unmarshal(reproPayload, &o); err != nil {
			v.Detail = "reproduction outcome decode: " + err.Error()
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		v.ReproductionMatch = reproductionMatches(rec, o)
		if !v.ReproductionMatch {
			v.Detail = fmt.Sprintf("reproduction diverged from the recorded outcome: refs %v digest %s vs refs %v digest %s",
				o.ResultRefs, o.OrderingDigest, rec.ResultRefs, rec.OrderingDigest)
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}

		v.Pass = true
		report.Requests = append(report.Requests, v)
	}

	// (d) Discovery-record enumeration after restart: the class enumerates
	// exactly the fixture population carried by the record manifest plus
	// the canonical and reproduction population this chain produced.
	fixtureDiscoveryRecords := 0
	for _, p := range m.Positives {
		if p.Class == discRecordClass {
			fixtureDiscoveryRecords++
		}
	}
	refs, err := st.Enumerate(discRecordClass)
	if err != nil {
		return report, fmt.Errorf("enumerate discovery records after restart: %w", err)
	}
	report.DiscoveryRecordsEnumerated = len(refs)
	report.DiscoveryRecordsExpected = fixtureDiscoveryRecords + len(discCanonicalRequests) + len(discReproductionRequests)
	if report.DiscoveryRecordsEnumerated != report.DiscoveryRecordsExpected {
		report.Failed++
	}

	report.Pass = report.Failed == 0
	report.Digest = discReportDigest(report)
	return report, nil
}

// reproductionMatches compares the identity-independent content of a
// reproduction outcome against the recorded persist-phase outcome.
func reproductionMatches(rec DiscoveryRequestRecord, o discovery.Outcome) bool {
	if o.Denial != rec.Denial {
		return false
	}
	if o.Enumerated != rec.Enumerated || o.VisibilityDenied != rec.VisibilityDenied ||
		o.Evaluated != rec.Evaluated || o.Results != rec.Results {
		return false
	}
	if o.SemanticViolations != rec.SemanticViolations || o.SemanticObservations != rec.SemanticObservations ||
		o.GovernanceProposals != rec.GovernanceProposals {
		return false
	}
	if strings.Join(o.ResultRefs, "|") != strings.Join(rec.ResultRefs, "|") {
		return false
	}
	return o.OrderingDigest == rec.OrderingDigest
}

// discReportDigest digests the after-restart verification content for
// three-way cross-provider comparison. The digest covers the per-request
// verdicts and the discovery-record population — every field measured.
func discReportDigest(r DiscoveryReport) string {
	h := sha256.New()
	for _, v := range r.Requests {
		fmt.Fprintf(h, "%s|%s|%t|%t|%t|%t|%t\n", v.Request, v.RecordRef,
			v.ExistsAfterRestart, v.SHA256Match, v.ContractValid, v.CollisionFailClosed, v.ReproductionMatch)
	}
	fmt.Fprintf(h, "records|%d|%d\n", r.DiscoveryRecordsEnumerated, r.DiscoveryRecordsExpected)
	return hex.EncodeToString(h.Sum(nil))
}

// CompareDiscoveryReports measures three-way cross-provider discovery
// restart equivalence over the per-provider reports (pair agreement on the
// verification digest), mirroring CompareEnumerationReports.
func CompareDiscoveryReports(reports []DiscoveryReport) (DiscoveryCrossReport, error) {
	cross := DiscoveryCrossReport{}
	if len(reports) < 2 {
		return cross, fmt.Errorf("discovery-compare requires at least two reports, got %d", len(reports))
	}
	for _, r := range reports {
		cross.Providers = append(cross.Providers, r.Provider)
	}
	pass := true
	for i := 0; i < len(reports); i++ {
		for j := i + 1; j < len(reports); j++ {
			a, b := reports[i], reports[j]
			agreement := DiscoveryPairAgreement{A: a.Provider, B: b.Provider}
			if a.Digest != b.Digest {
				agreement.Detail = fmt.Sprintf("discovery restart digests differ: %s vs %s", a.Digest, b.Digest)
				pass = false
			} else {
				agreement.Agree = true
				agreement.Detail = fmt.Sprintf("discovery estate agrees after restart: %d requests, identical reproduction and persistence", len(a.Requests))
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
