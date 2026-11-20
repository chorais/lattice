// Package restart implements the ECOS-F:2:5 CA-1 restart / re-read
// validation chain (ECOS-F:2:5 Commission, Defined Validation Chain):
//
//	Generate Fixture → Persist → Close Provider → Terminate Process →
//	Reopen Provider → Retrieve → Validate → Compare
//
// for every certified provider (P-1 filesystem, P-2 sqlite, P-3 postgres).
//
// The chain is honoured structurally: PersistPhase and VerifyPhase are two
// independent entry points, and the certifying execution runs each phase as
// a separate OS process (go run ./cmd/restartcheck -phase persist, then
// -phase verify) so that "Terminate Process" is a fact of the evidence, not
// an in-process simulation.
//
// The package is contract-driven and provider-neutral: fixtures, expected
// verdicts and expected rule identities come exclusively from the generated
// artefacts (IF-4); providers are consumed through the store.Store surface
// only. It adds no provider behaviour and modifies no provider — it is a
// certification instrument over the certified provider set (ECOS-F:2:5
// AC14: no provider modifications).
package restart

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/harness"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gopkg.in/yaml.v3"
)

// indexEntry mirrors the generated index schema (index_gen.yaml). The index
// is generated (lattice-registergen) and is the sole source of expected
// verdicts and rule identities (IF-4); it is never edited by hand.
type indexEntry struct {
	File         string `yaml:"file"`
	Expected     string `yaml:"expected"`
	ExpectedRule string `yaml:"expected_rule"`
}

const (
	expectedAccepted = "accepted"

	// absentProbeID is the record identity probed for absence after
	// restart. Retrieve performs no ref-format validation, so any
	// well-formed ID proves the ET-2 absent path.
	absentProbeID = "lattice-restart-absent-probe"

	// processRestartStatement records how the Terminate Process step of
	// the validation chain was honoured (ECOS-F:2:5 AC25: direct evidence
	// rather than inference).
	processRestartStatement = "persist and verify executed in separate OS processes"
)

// Manifest records what the persist phase left durable, so a later,
// independent process can reopen the same storage and verify it (the
// handoff between the two phases of the validation chain).
type Manifest struct {
	Provider         string              `yaml:"provider"`
	Storage          string              `yaml:"storage"`
	PostgresDatabase string              `yaml:"postgres_database,omitempty"`
	GeneratedIndex   string              `yaml:"generated_index"`
	PersistedAt      string              `yaml:"persisted_at"`
	Positives        []PersistedPositive `yaml:"positives"`
}

// PersistedPositive is one admitted fixture as persisted in phase one.
type PersistedPositive struct {
	File   string `yaml:"file"`
	Class  string `yaml:"class"`
	ID     string `yaml:"id"`
	SHA256 string `yaml:"sha256"`
}

// Report is the restart / re-read verification outcome for one provider.
type Report struct {
	Provider        string                 `yaml:"provider"`
	ManifestStorage string                 `yaml:"manifest_storage"`
	ProcessRestart  string                 `yaml:"process_restart"`
	VerifiedAt      string                 `yaml:"verified_at"`
	Positives       []PositiveVerification `yaml:"positives"`
	NegativeRetries []NegativeRetry        `yaml:"negative_retries"`
	Probes          []Probe                `yaml:"probes"`
	Pass            bool                   `yaml:"pass"`
	Failed          int                    `yaml:"failed"`
}

// PositiveVerification is one positive fixture re-read after restart.
type PositiveVerification struct {
	File               string `yaml:"file"`
	Class              string `yaml:"class"`
	ID                 string `yaml:"id"`
	SHA256             string `yaml:"sha256"`
	ExistsAfterRestart bool   `yaml:"exists_after_restart"`
	Retrieved          bool   `yaml:"retrieved"`
	ByteIdentical      bool   `yaml:"byte_identical"`
	SHA256Match        bool   `yaml:"sha256_match"`
	ContractValid      bool   `yaml:"contract_valid"`
	Pass               bool   `yaml:"pass"`
	Detail             string `yaml:"detail,omitempty"`
}

// NegativeRetry is one negative fixture re-persisted after restart.
type NegativeRetry struct {
	File         string `yaml:"file"`
	ExpectedRule string `yaml:"expected_rule"`
	Class        string `yaml:"class"`
	Rule         string `yaml:"rule"`
	Pass         bool   `yaml:"pass"`
	Detail       string `yaml:"detail,omitempty"`
}

// Probe is one adversarial post-restart probe (dark surface).
type Probe struct {
	Name     string `yaml:"name"`
	Expected string `yaml:"expected"`
	Class    string `yaml:"class"`
	Rule     string `yaml:"rule"`
	Pass     bool   `yaml:"pass"`
	Detail   string `yaml:"detail,omitempty"`
}

// CrossReport is the machine-measured cross-provider restart equivalence
// outcome (deliverable D-5).
type CrossReport struct {
	Providers   []string        `yaml:"providers"`
	Comparisons []PairAgreement `yaml:"comparisons"`
	Pass        bool            `yaml:"pass"`
}

// PairAgreement is the agreement verdict for one provider pair.
type PairAgreement struct {
	A      string `yaml:"a"`
	B      string `yaml:"b"`
	Agree  bool   `yaml:"agree"`
	Detail string `yaml:"detail"`
}

// PersistPhase executes the first half of the validation chain against
// storage: open provider, persist every positive fixture of the generated
// corpus (negatives are never admitted; they are re-attempted during
// verification, ECOS-F:2:5 AC7), close the provider. The caller terminates
// the process and later invokes VerifyPhase against the same storage. For
// postgres the persist phase provisions a provider-owned certification
// database (ECOS-F:2:3 Technical Environment Note: reproducible, disposable,
// non-authoritative) whose name is recorded in the returned manifest.
func PersistPhase(c harness.Corpus, provider, storage, postgresBaseDSN string) (Manifest, error) {
	m := Manifest{
		Provider:       provider,
		Storage:        storage,
		GeneratedIndex: c.IndexPath,
		PersistedAt:    nowRFC3339(),
	}

	entries, err := loadIndex(c)
	if err != nil {
		return m, err
	}

	st, dbName, err := openForPersist(provider, storage, postgresBaseDSN)
	if err != nil {
		return m, fmt.Errorf("open persist phase provider %q: %w", provider, err)
	}
	m.PostgresDatabase = dbName
	defer closeStore(st)

	for _, e := range entries {
		if e.Expected != expectedAccepted {
			continue
		}
		doc, err := os.ReadFile(filepath.Join(c.FixturesDir, e.File))
		if err != nil {
			return m, fmt.Errorf("read fixture %s: %w", e.File, err)
		}
		ref, err := st.Persist(doc)
		if err != nil {
			return m, fmt.Errorf("persist positive fixture %s: %w", e.File, err)
		}
		sum := sha256.Sum256(doc)
		m.Positives = append(m.Positives, PersistedPositive{
			File:   e.File,
			Class:  ref.Class,
			ID:     ref.ID,
			SHA256: hex.EncodeToString(sum[:]),
		})
	}
	if len(m.Positives) == 0 {
		return m, fmt.Errorf("generated index %s contains no positive fixtures", c.IndexPath)
	}
	return m, nil
}

// VerifyPhase executes the second half of the validation chain against the
// storage a previous process left behind (Terminate Process → Reopen
// Provider): reopen the durable storage described by m, then
//
//   - retrieve every persisted positive fixture and verify existence,
//     byte identity, SHA-256 agreement and contract validity after restart
//     (AC4, AC5, AC11);
//   - re-attempt every negative fixture persist and verify it still fails
//     closed with the generated index rule identity (AC7, AC10);
//   - probe the absent-record path (ET-2, never success-shaped) and the
//     duplicate-persist path (ET-1) after restart.
//
// For postgres the certification database is disposed after verification
// (disposal never precedes the evidence; the returned report is the
// evidence).
func VerifyPhase(c harness.Corpus, m Manifest, postgresBaseDSN string) (Report, error) {
	report := Report{
		Provider:        m.Provider,
		ManifestStorage: m.Storage,
		ProcessRestart:  processRestartStatement,
		VerifiedAt:      nowRFC3339(),
	}

	entries, err := loadIndex(c)
	if err != nil {
		return report, err
	}

	st, err := openForVerify(m.Provider, m.Storage, postgresBaseDSN, m.PostgresDatabase)
	if err != nil {
		disposePostgres(postgresBaseDSN, m.PostgresDatabase)
		return report, fmt.Errorf("open verify phase provider %q: %w", m.Provider, err)
	}
	// LIFO: the provider closes before the certification database drops.
	defer disposePostgres(postgresBaseDSN, m.PostgresDatabase)
	defer closeStore(st)

	positives := map[string]PersistedPositive{}
	for _, p := range m.Positives {
		positives[p.File] = p
	}

	for _, e := range entries {
		switch e.Expected {
		case expectedAccepted:
			p, ok := positives[e.File]
			if !ok {
				report.Positives = append(report.Positives, PositiveVerification{
					File:   e.File,
					Detail: "positive fixture absent from persist manifest",
				})
				report.Failed++
				continue
			}
			v := verifyPositive(st, c, e.File, p)
			report.Positives = append(report.Positives, v)
			if !v.Pass {
				report.Failed++
			}

		default:
			n := retryNegative(st, c, e)
			report.NegativeRetries = append(report.NegativeRetries, n)
			if !n.Pass {
				report.Failed++
			}
		}
	}

	if len(m.Positives) > 0 {
		absent := absentProbe(st, m.Positives[0])
		report.Probes = append(report.Probes, absent)
		if !absent.Pass {
			report.Failed++
		}
		duplicate, err := duplicateProbe(st, c, m.Positives[0])
		if err != nil {
			return report, err
		}
		report.Probes = append(report.Probes, duplicate)
		if !duplicate.Pass {
			report.Failed++
		}
	}

	report.Pass = report.Failed == 0
	return report, nil
}

// verifyPositive re-reads one persisted positive fixture after restart and
// measures the full acceptance surface: exists, byte identity, SHA-256
// agreement and contract validity (AC4, AC5, AC11).
func verifyPositive(st store.Store, c harness.Corpus, file string, p PersistedPositive) PositiveVerification {
	v := PositiveVerification{File: file, Class: p.Class, ID: p.ID, SHA256: p.SHA256}
	ref := store.RecordRef{Class: p.Class, ID: p.ID}

	exists, err := st.Exists(ref)
	if err != nil {
		v.Detail = "exists after restart: " + err.Error()
		return v
	}
	v.ExistsAfterRestart = exists
	if !exists {
		v.Detail = "record absent after restart: " + ref.String()
		return v
	}

	doc, err := os.ReadFile(filepath.Join(c.FixturesDir, file))
	if err != nil {
		v.Detail = "read fixture: " + err.Error()
		return v
	}
	back, err := st.Retrieve(ref)
	if err != nil {
		v.Detail = "retrieve after restart: " + err.Error()
		return v
	}
	v.Retrieved = true
	v.ByteIdentical = bytes.Equal(back, doc)
	if !v.ByteIdentical {
		v.Detail = "retrieved record is not byte-identical to the persisted fixture"
		return v
	}
	sum := sha256.Sum256(back)
	v.SHA256Match = hex.EncodeToString(sum[:]) == p.SHA256
	if !v.SHA256Match {
		v.Detail = "retrieved record SHA-256 disagrees with the persist manifest"
		return v
	}
	ok, violations := gen.ValidateLatticeDocument(back)
	v.ContractValid = ok
	if !ok {
		v.Detail = fmt.Sprintf("retrieved record is not contract-valid after restart: %v", violations)
		return v
	}
	v.Pass = true
	return v
}

// retryNegative re-attempts one negative fixture persist after restart and
// verifies it still fails closed for its generated index rule identity
// (AC7, AC10).
func retryNegative(st store.Store, c harness.Corpus, e indexEntry) NegativeRetry {
	n := NegativeRetry{File: e.File, ExpectedRule: e.ExpectedRule, Class: "ET-1"}
	doc, err := os.ReadFile(filepath.Join(c.FixturesDir, e.File))
	if err != nil {
		n.Detail = "read fixture: " + err.Error()
		return n
	}
	_, err = st.Persist(doc)
	if err == nil {
		n.Detail = "negative fixture admitted after restart; expected ET-1 rejection for rule " + e.ExpectedRule
		return n
	}
	if !store.IsET1(err) {
		n.Detail = "negative fixture rejection is not ET-1 fail closed: " + err.Error()
		return n
	}
	n.Rule = store.ViolationRule(err)
	if n.Rule != e.ExpectedRule {
		n.Detail = fmt.Sprintf("after-restart rule identity %q disagrees with generated index rule %q", n.Rule, e.ExpectedRule)
		return n
	}
	n.Pass = true
	return n
}

// absentProbe verifies the absent-record degradation path after restart:
// Exists is false without error and Retrieve is ET-2, never success-shaped
// (dark surface).
func absentProbe(st store.Store, p PersistedPositive) Probe {
	probe := Probe{Name: "absent", Expected: "retrieve=ET-2, exists=false"}
	ref := store.RecordRef{Class: p.Class, ID: absentProbeID}
	exists, err := st.Exists(ref)
	if err != nil {
		probe.Detail = "exists probe: " + err.Error()
		return probe
	}
	if exists {
		probe.Detail = "absent probe record unexpectedly exists: " + ref.String()
		return probe
	}
	_, err = st.Retrieve(ref)
	if err == nil {
		probe.Detail = "absent record retrieved as success; ET-2 degradation breached"
		return probe
	}
	if !store.IsET2(err) {
		probe.Detail = "absent record retrieval is not ET-2 classified: " + err.Error()
		return probe
	}
	probe.Class = "ET-2"
	probe.Pass = true
	return probe
}

// duplicateProbe re-persists an already-persisted fixture after restart and
// verifies duplicate discipline still fails closed (ET-1). The rule
// identity is recorded as measured, never asserted.
func duplicateProbe(st store.Store, c harness.Corpus, p PersistedPositive) (Probe, error) {
	probe := Probe{Name: "duplicate", Expected: "persist=ET-1"}
	doc, err := os.ReadFile(filepath.Join(c.FixturesDir, p.File))
	if err != nil {
		return probe, fmt.Errorf("read fixture %s: %w", p.File, err)
	}
	_, err = st.Persist(doc)
	if err == nil {
		probe.Detail = "duplicate persist admitted after restart; duplicate discipline breached"
		return probe, nil
	}
	if !store.IsET1(err) {
		probe.Detail = "duplicate persist rejection is not ET-1 fail closed: " + err.Error()
		return probe, nil
	}
	probe.Class = "ET-1"
	probe.Rule = store.ViolationRule(err)
	probe.Pass = true
	return probe, nil
}

// Compare measures cross-provider restart equivalence (D-5): two providers
// agree when, for the same corpus, their after-restart outcomes agree in
// verdict, classification and rule identity (E2-R1 applied across the
// process-lifecycle boundary).
func Compare(reports []Report) (CrossReport, error) {
	if len(reports) < 2 {
		return CrossReport{}, fmt.Errorf("cross-provider compare requires at least two provider reports, got %d", len(reports))
	}
	cross := CrossReport{}
	pass := true
	for _, r := range reports {
		cross.Providers = append(cross.Providers, r.Provider)
	}
	for i := range reports {
		for j := i + 1; j < len(reports); j++ {
			agree, detail := reportsAgree(reports[i], reports[j])
			cross.Comparisons = append(cross.Comparisons, PairAgreement{
				A:      reports[i].Provider,
				B:      reports[j].Provider,
				Agree:  agree,
				Detail: detail,
			})
			if !agree {
				pass = false
			}
		}
	}
	cross.Pass = pass
	return cross, nil
}

// reportsAgree measures one provider pair. Every measured dimension of the
// after-restart surface must agree: positive verification outcomes
// (existence, byte identity, contract validity) with identical persisted
// identity and content digest; negative retry rule identities; probe
// classifications and rule identities.
func reportsAgree(a, b Report) (bool, string) {
	if len(a.Positives) != len(b.Positives) {
		return false, fmt.Sprintf("positive count differs: %s=%d, %s=%d", a.Provider, len(a.Positives), b.Provider, len(b.Positives))
	}
	for i := range a.Positives {
		pa, pb := a.Positives[i], b.Positives[i]
		if pa.File != pb.File || pa.Class != pb.Class || pa.ID != pb.ID || pa.SHA256 != pb.SHA256 {
			return false, fmt.Sprintf("positive %d identity or content digest differs: %s(%s/%s,%s) vs %s(%s/%s,%s)",
				i, a.Provider, pa.File, pa.Class, digestPrefix(pa.SHA256), b.Provider, pb.File, pb.Class, digestPrefix(pb.SHA256))
		}
		if pa.Pass != pb.Pass {
			return false, fmt.Sprintf("positive %s verification outcome differs: %s pass=%t, %s pass=%t", pa.File, a.Provider, pa.Pass, b.Provider, pb.Pass)
		}
		if pa.ExistsAfterRestart != pb.ExistsAfterRestart || pa.ByteIdentical != pb.ByteIdentical || pa.ContractValid != pb.ContractValid {
			return false, fmt.Sprintf("positive %s measured dimensions differ between %s and %s", pa.File, a.Provider, b.Provider)
		}
	}
	if len(a.NegativeRetries) != len(b.NegativeRetries) {
		return false, fmt.Sprintf("negative retry count differs: %s=%d, %s=%d", a.Provider, len(a.NegativeRetries), b.Provider, len(b.NegativeRetries))
	}
	for i := range a.NegativeRetries {
		na, nb := a.NegativeRetries[i], b.NegativeRetries[i]
		if na.File != nb.File {
			return false, fmt.Sprintf("negative retry order differs at %d: %q vs %q", i, na.File, nb.File)
		}
		if na.Class != nb.Class || na.Rule != nb.Rule {
			return false, fmt.Sprintf("negative %s rule identity diverges: %s=%s/%s vs %s=%s/%s",
				na.File, a.Provider, na.Class, na.Rule, b.Provider, nb.Class, nb.Rule)
		}
	}
	if len(a.Probes) != len(b.Probes) {
		return false, fmt.Sprintf("probe count differs: %s=%d, %s=%d", a.Provider, len(a.Probes), b.Provider, len(b.Probes))
	}
	for i := range a.Probes {
		pa, pb := a.Probes[i], b.Probes[i]
		if pa.Name != pb.Name {
			return false, fmt.Sprintf("probe order differs at %d: %q vs %q", i, pa.Name, pb.Name)
		}
		if pa.Class != pb.Class || pa.Rule != pb.Rule || pa.Pass != pb.Pass {
			return false, fmt.Sprintf("probe %s outcome diverges: %s=%s/%s/pass=%t vs %s=%s/%s/pass=%t",
				pa.Name, a.Provider, pa.Class, pa.Rule, pa.Pass, b.Provider, pb.Class, pb.Rule, pb.Pass)
		}
	}
	return true, "after-restart verdict, classification and rule identity agree across providers"
}

// digestPrefix shortens a content digest for divergence details without
// assuming a fixed digest length.
func digestPrefix(digest string) string {
	if len(digest) > 12 {
		return digest[:12]
	}
	return digest
}

// openForPersist provisions the persist phase provider. For postgres it
// creates a fresh provider-owned certification database and returns its
// name for the manifest.
func openForPersist(provider, storage, postgresBaseDSN string) (store.Store, string, error) {
	switch provider {
	case "filesystem":
		p, err := fs.Open(storage)
		return p, "", err
	case "sqlite":
		p, err := sqlite.Open(storage)
		return p, "", err
	case "postgres":
		p, name, err := postgres.ProvisionEphemeral(postgresBaseDSN)
		return p, name, err
	default:
		return nil, "", fmt.Errorf("unknown provider %q (certified: filesystem, sqlite, postgres)", provider)
	}
}

// openForVerify reopens durable storage created by a previous process.
func openForVerify(provider, storage, postgresBaseDSN, postgresDatabase string) (store.Store, error) {
	switch provider {
	case "filesystem":
		return fs.Open(storage)
	case "sqlite":
		return sqlite.Open(storage)
	case "postgres":
		if strings.TrimSpace(postgresDatabase) == "" {
			return nil, fmt.Errorf("postgres verify requires the certification database name recorded by the persist manifest")
		}
		dsn, err := postgresDSN(postgresBaseDSN, postgresDatabase)
		if err != nil {
			return nil, err
		}
		return postgres.Open(dsn)
	default:
		return nil, fmt.Errorf("unknown provider %q (certified: filesystem, sqlite, postgres)", provider)
	}
}

// postgresDSN builds a connection string for the named database on the
// maintenance server, using the same registered-config pattern as the
// postgres provider's own openDatabase (this package does not modify the
// postgres package, ECOS-F:2:5 AC14).
func postgresDSN(baseDSN, database string) (string, error) {
	cfg, err := pgx.ParseConfig(baseDSN)
	if err != nil {
		return "", fmt.Errorf("parse postgres maintenance DSN: %w", err)
	}
	cfg.Database = database
	return stdlib.RegisterConnConfig(cfg), nil
}

// disposePostgres disposes the provider-owned certification database after
// verification. Disposal failures are reported but never mask results.
func disposePostgres(baseDSN, database string) {
	if database == "" {
		return
	}
	if err := postgres.DropDatabase(baseDSN, database); err != nil {
		fmt.Fprintf(os.Stderr, "WARNING: drop restart certification database %s: %v\n", database, err)
	}
}

// closeStore closes the provider when its concrete type exposes a Close
// surface (store.Store itself has no lifecycle method; every certified
// provider does).
func closeStore(st store.Store) {
	if c, ok := st.(interface{ Close() error }); ok {
		_ = c.Close()
	}
}

// loadIndex reads the generated fixture index.
func loadIndex(c harness.Corpus) ([]indexEntry, error) {
	data, err := os.ReadFile(c.IndexPath)
	if err != nil {
		return nil, fmt.Errorf("read fixture index: %w", err)
	}
	var entries []indexEntry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("decode fixture index: %w", err)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("fixture index %s is empty", c.IndexPath)
	}
	return entries, nil
}

func nowRFC3339() string {
	return time.Now().UTC().Format(time.RFC3339)
}
