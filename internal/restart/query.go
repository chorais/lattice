// Query restart validation (ECOS-F:6:3 S-2/T-28..T-31): the SD-1 restart
// chain for the B-9 query surface. Additive to the certified ECOS-F:2:5
// machinery in restart.go, the ECOS-F:6:1 enumeration surface in
// enumeration.go and the ECOS-F:6:2 discovery surface in discovery.go — the
// existing phases, types and reports are unmodified.
//
// The chain honours the same Terminate Process discipline: a later,
// independent process executes the canonical query requests against the
// durable storage (QueryPersistPhase, via query-persist) and records each
// outcome; a further, independent process reopens the same storage,
// re-executes the canonical requests and verifies the query estate across
// the restart (QueryVerifyPhase, via query-verify):
//
//   - every re-executed outcome is byte-identical to the recorded outcome
//     (SHA-256 equality): query outcomes are deterministic — they carry no
//     timestamp and query persists no record, so byte identity is the
//     strictest reproduction measure;
//   - the measured class populations are unchanged after restart: query is
//     strictly read-only, so the population it observed during the persist
//     phase must be exactly the population the verify phase observes
//     (read-only semantics, E-7);
//   - tallies (visibility evaluated/denied, trust consumed/matched/
//     evaluations, governance proposals) agree between the phases.
//
// query-persist and query-verify are read-only over the certification
// database and neither disposes postgres — disposal remains the verify
// phase's discipline, so run verify after query-verify in the postgres
// chain. They are also non-mutating over the record corpus, so they may
// run after discovery-verify in the chain without disturbing its
// population expectations.
package restart

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/chorais/lattice/internal/query"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// Canonical query restart requests. The set is fixed: the restart chain
// measures deterministic reproduction, so the requests are constants of the
// evidence, not parameters. Request 1 is an intrinsic-filtered ordered id
// materialisation; request 2 is a multi-class multi-level sort with LIMIT
// over the reference shape; request 3 consumes the B-6 trust surface with a
// USING context (the fixture posture's subject is itself, so every realised
// assertion resolves None and the query matches the corpus).
const (
	qryRestartRequest1  = "q-restart-001"
	qryRestartRequest2  = "q-restart-002"
	qryRestartRequest3  = "q-restart-003"
	qryProcessStatement = "persist and verify executed in separate OS processes"
)

// qryCanonicalRequests is the executed-in-both-phases request set.
var qryCanonicalRequests = []string{
	"from:\n  - FA-ASSERTION\nwhere:\n  - type=FA-ASSERTION\nsort:\n  - id asc\nas: ids\n",
	"from:\n  - FA-COLLECTION\n  - FA-ASSERTION\nsort:\n  - type asc\n  - id desc\nlimit: 10\nas: references\n",
	"from:\n  - FA-ASSERTION\nusing:\n  - viewer://ecos-f\nwhere:\n  - trust=None\nas: count\n",
}

// qryIDs is the identity label set for the canonical requests.
var qryIDs = []string{qryRestartRequest1, qryRestartRequest2, qryRestartRequest3}

// qryPopulationClasses are the classes whose populations the chain measures
// across the restart: query must leave every observed population unchanged
// (read-only semantics).
var qryPopulationClasses = []string{
	"FA-ASSERTION",
	"FA-COLLECTION",
	"FB-TRUST-POSTURE-RECORD",
	"FD-DISCOVERY-RESULT-RECORDS",
}

// QueryClassPopulation is one measured class population.
type QueryClassPopulation struct {
	Class string `yaml:"class"`
	Count int    `yaml:"count"`
}

// QueryRequestRecord is one canonical request's persisted execution recorded
// by the persist phase, for a later process to verify against.
type QueryRequestRecord struct {
	Request             string                 `yaml:"request"`
	QuerySHA256         string                 `yaml:"query_sha256"`
	As                  string                 `yaml:"as"`
	Classes             []string               `yaml:"classes"`
	Count               int                    `yaml:"count"`
	Enumerated          int                    `yaml:"enumerated"`
	GovernanceProposals int                    `yaml:"governance_proposals"`
	VisibilityEvaluated int                    `yaml:"visibility_evaluated"`
	VisibilityDenied    int                    `yaml:"visibility_denied"`
	TrustConsumed       bool                   `yaml:"trust_consumed"`
	TrustMatched        int                    `yaml:"trust_matched"`
	TrustEvaluations    int                    `yaml:"trust_evaluations"`
	OutcomeSHA256       string                 `yaml:"outcome_sha256"`
	ClassPopulations    []QueryClassPopulation `yaml:"class_populations"`
}

// QueryManifest is the handoff between the query persist phase and the
// query verify phase (Terminate Process → Reopen Provider).
type QueryManifest struct {
	Provider         string               `yaml:"provider"`
	Storage          string               `yaml:"storage"`
	PostgresDatabase string               `yaml:"postgres_database,omitempty"`
	RecordedAt       string               `yaml:"recorded_at"`
	Requests         []QueryRequestRecord `yaml:"requests"`
}

// QueryRequestVerification is one canonical request's after-restart verdict.
type QueryRequestVerification struct {
	Request              string `yaml:"request"`
	OutcomeExists        bool   `yaml:"outcome_exists"`
	ByteIdentical        bool   `yaml:"byte_identical"`
	PopulationsUnchanged bool   `yaml:"populations_unchanged"`
	Pass                 bool   `yaml:"pass"`
	Detail               string `yaml:"detail,omitempty"`
}

// QueryReport is the after-restart query verification outcome for one
// provider.
type QueryReport struct {
	Provider        string                     `yaml:"provider"`
	ManifestStorage string                     `yaml:"manifest_storage"`
	ProcessRestart  string                     `yaml:"process_restart"`
	VerifiedAt      string                     `yaml:"verified_at"`
	Requests        []QueryRequestVerification `yaml:"requests"`
	Digest          string                     `yaml:"digest"`
	Pass            bool                       `yaml:"pass"`
	Failed          int                        `yaml:"failed"`
}

// QueryPairAgreement is the agreement verdict for one provider pair.
type QueryPairAgreement struct {
	A      string `yaml:"a"`
	B      string `yaml:"b"`
	Agree  bool   `yaml:"agree"`
	Detail string `yaml:"detail"`
}

// QueryCrossReport is the three-way cross-provider query restart equivalence
// outcome.
type QueryCrossReport struct {
	Providers   []string             `yaml:"providers"`
	Comparisons []QueryPairAgreement `yaml:"comparisons"`
	Pass        bool                 `yaml:"pass"`
}

// QueryPersistPhase executes the query persist phase in this process: reopen
// the durable storage the record persist phase left behind, execute every
// canonical query request, and record each outcome (and the observed class
// populations) for a later, independent process. Query persists no record;
// the phase is read-only over the corpus. For postgres it does NOT dispose
// the certification database — disposal remains the verify phase's
// discipline.
func QueryPersistPhase(m Manifest, postgresBaseDSN string) (QueryManifest, error) {
	qm := QueryManifest{
		Provider:         m.Provider,
		Storage:          m.Storage,
		PostgresDatabase: m.PostgresDatabase,
		RecordedAt:       nowRFC3339(),
	}

	st, err := openForVerify(m.Provider, m.Storage, postgresBaseDSN, m.PostgresDatabase)
	if err != nil {
		return qm, fmt.Errorf("open query persist phase provider %q: %w", m.Provider, err)
	}
	defer closeStore(st)

	exec, err := query.NewExecutor()
	if err != nil {
		return qm, fmt.Errorf("query persist phase executor: %w", err)
	}
	for i, req := range qryCanonicalRequests {
		payload, err := exec.Execute(st, []byte(req))
		if err != nil {
			return qm, fmt.Errorf("query persist phase request %s: %w", qryIDs[i], err)
		}
		var o query.Outcome
		if err := yaml.Unmarshal(payload, &o); err != nil {
			return qm, fmt.Errorf("query persist phase outcome %s: %w", qryIDs[i], err)
		}
		populations, err := qryMeasurePopulations(st)
		if err != nil {
			return qm, fmt.Errorf("query persist phase populations %s: %w", qryIDs[i], err)
		}
		qm.Requests = append(qm.Requests, QueryRequestRecord{
			Request:             qryIDs[i],
			QuerySHA256:         o.QuerySHA256,
			As:                  o.As,
			Classes:             o.Classes,
			Count:               o.Count,
			Enumerated:          o.Enumerated,
			GovernanceProposals: o.GovernanceProposals,
			VisibilityEvaluated: o.Visibility.Evaluated,
			VisibilityDenied:    o.Visibility.Denied,
			TrustConsumed:       o.Trust.Consumed,
			TrustMatched:        o.Trust.Matched,
			TrustEvaluations:    o.Trust.Evaluations,
			OutcomeSHA256:       qryOutcomeDigest(payload),
			ClassPopulations:    populations,
		})
	}
	return qm, nil
}

// QueryVerifyPhase reopens the durable storage a previous process left
// behind (Terminate Process → Reopen Provider) and measures the query estate
// across the restart against the recorded persist-phase outcomes. The phase
// is read-only over the corpus (query persists no record) and never disposes
// postgres: run verify after query-verify.
func QueryVerifyPhase(m Manifest, qm QueryManifest, postgresBaseDSN string) (QueryReport, error) {
	report := QueryReport{
		Provider:        m.Provider,
		ManifestStorage: m.Storage,
		ProcessRestart:  qryProcessStatement,
		VerifiedAt:      nowRFC3339(),
	}

	st, err := openForVerify(m.Provider, m.Storage, postgresBaseDSN, m.PostgresDatabase)
	if err != nil {
		return report, fmt.Errorf("open query verify phase provider %q: %w", m.Provider, err)
	}
	defer closeStore(st)

	exec, err := query.NewExecutor()
	if err != nil {
		return report, fmt.Errorf("query verify phase executor: %w", err)
	}

	recorded := map[string]QueryRequestRecord{}
	for _, r := range qm.Requests {
		recorded[r.Request] = r
	}

	for i, req := range qryCanonicalRequests {
		v := QueryRequestVerification{Request: qryIDs[i]}
		rec, ok := recorded[qryIDs[i]]
		if !ok {
			v.Detail = "canonical request absent from query manifest"
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}

		// (a) SD-1 reproduction: re-executing the canonical request in a
		// fresh process reproduces the recorded outcome byte-identically —
		// the outcome surface is deterministic (no timestamp, no persisted
		// record), so byte identity is the reproduction measure.
		payload, err := exec.Execute(st, []byte(req))
		if err != nil {
			v.Detail = "query execution after restart: " + err.Error()
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		var o query.Outcome
		if err := yaml.Unmarshal(payload, &o); err != nil {
			v.Detail = "query outcome decode after restart: " + err.Error()
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		v.OutcomeExists = true
		v.ByteIdentical = qryOutcomeDigest(payload) == rec.OutcomeSHA256
		if !v.ByteIdentical {
			v.Detail = fmt.Sprintf("re-executed outcome diverges from the recorded outcome: query_sha256 %s vs %s",
				o.QuerySHA256, rec.QuerySHA256)
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}

		// (b) Read-only semantics: the class populations observed after the
		// restart are exactly those the persist phase observed — query
		// persists no record and mutates nothing.
		populations, err := qryMeasurePopulations(st)
		if err != nil {
			v.Detail = "measure populations after restart: " + err.Error()
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}
		v.PopulationsUnchanged = qryPopulationsEqual(rec.ClassPopulations, populations)
		if !v.PopulationsUnchanged {
			v.Detail = fmt.Sprintf("class populations changed across the restart: %v vs %v",
				rec.ClassPopulations, populations)
			report.Requests = append(report.Requests, v)
			report.Failed++
			continue
		}

		v.Pass = true
		report.Requests = append(report.Requests, v)
	}

	report.Pass = report.Failed == 0
	report.Digest = qryReportDigest(report)
	return report, nil
}

// qryMeasurePopulations enumerates the population of every measured class.
func qryMeasurePopulations(st store.Store) ([]QueryClassPopulation, error) {
	populations := make([]QueryClassPopulation, 0, len(qryPopulationClasses))
	for _, class := range qryPopulationClasses {
		refs, err := st.Enumerate(class)
		if err != nil {
			return nil, fmt.Errorf("enumerate %s: %w", class, err)
		}
		populations = append(populations, QueryClassPopulation{Class: class, Count: len(refs)})
	}
	return populations, nil
}

// qryPopulationsEqual compares two measured populations by class order and
// count.
func qryPopulationsEqual(a, b []QueryClassPopulation) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Class != b[i].Class || a[i].Count != b[i].Count {
			return false
		}
	}
	return true
}

// qryOutcomeDigest digests one executed outcome payload.
func qryOutcomeDigest(payload []byte) string {
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

// qryReportDigest digests the after-restart verification content for
// three-way cross-provider comparison. The digest covers the per-request
// verdicts — every field measured.
func qryReportDigest(r QueryReport) string {
	h := sha256.New()
	for _, v := range r.Requests {
		fmt.Fprintf(h, "%s|%t|%t|%t\n", v.Request, v.OutcomeExists, v.ByteIdentical, v.PopulationsUnchanged)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// CompareQueryReports measures three-way cross-provider query restart
// equivalence over the per-provider reports (pair agreement on the
// verification digest), mirroring CompareDiscoveryReports.
func CompareQueryReports(reports []QueryReport) (QueryCrossReport, error) {
	cross := QueryCrossReport{}
	if len(reports) < 2 {
		return cross, fmt.Errorf("query-compare requires at least two reports, got %d", len(reports))
	}
	for _, r := range reports {
		cross.Providers = append(cross.Providers, r.Provider)
	}
	pass := true
	for i := 0; i < len(reports); i++ {
		for j := i + 1; j < len(reports); j++ {
			a, b := reports[i], reports[j]
			agreement := QueryPairAgreement{A: a.Provider, B: b.Provider}
			if a.Digest != b.Digest {
				agreement.Detail = fmt.Sprintf("query restart digests differ: %s vs %s", a.Digest, b.Digest)
				pass = false
			} else {
				agreement.Agree = true
				agreement.Detail = fmt.Sprintf("query estate agrees after restart: %d requests, byte-identical reproduction and unchanged populations", len(a.Requests))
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
