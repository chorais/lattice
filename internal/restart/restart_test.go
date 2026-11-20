package restart

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/harness"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/postgres"

	"gopkg.in/yaml.v3"
)

// repoRoot resolves the repository root (this test lives two directories
// below it).
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("resolve repository root: %v", err)
	}
	return root
}

// corpus locates the generated fixture corpus (IF-4: generated artefacts
// are the sole expectation source).
func corpus(t *testing.T) harness.Corpus {
	t.Helper()
	dir := filepath.Join(repoRoot(t), "tests", "fixtures", "generated")
	return harness.Corpus{
		FixturesDir: dir,
		IndexPath:   filepath.Join(dir, "index_gen.yaml"),
	}
}

// serverReachable reports whether the maintenance PostgreSQL server is
// reachable; when none is reachable the postgres cases skip with a clear
// directive rather than failing (ECOS-F:2:3 AC29: reproducible from an
// empty local installation — start one, run, stop).
func serverReachable(t *testing.T, base string) bool {
	t.Helper()
	db, err := sql.Open("pgx", base)
	if err != nil {
		return false
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return db.PingContext(ctx) == nil
}

// runTwoPhase executes the full validation chain for one provider as the
// in-process analogue of the two certified OS processes (T-2): PersistPhase
// closes the provider before VerifyPhase reopens the same durable storage.
func runTwoPhase(t *testing.T, provider string) (Manifest, Report) {
	t.Helper()
	storage := t.TempDir()
	base := postgres.BaseDSN()
	m, err := PersistPhase(corpus(t), provider, storage, base)
	if err != nil {
		t.Fatalf("persist phase (%s): %v", provider, err)
	}
	if cleanup := postgresCleanup(m, base); cleanup != nil {
		t.Cleanup(cleanup)
	}
	report, err := VerifyPhase(corpus(t), m, base)
	if err != nil {
		t.Fatalf("verify phase (%s): %v", provider, err)
	}
	return m, report
}

// postgresCleanup is a safety net: VerifyPhase disposes the certification
// database itself; this catches the persist-phase-only failure paths.
func postgresCleanup(m Manifest, base string) func() {
	if m.PostgresDatabase == "" {
		return nil
	}
	return func() {
		disposePostgres(base, m.PostgresDatabase)
	}
}

// corruptStored tampers with a persisted record at the storage layer,
// bypassing the provider surface (T-4 dark access).
func corruptStored(t *testing.T, m Manifest, class, id string) {
	t.Helper()
	corrupt := []byte("revision: 1\ntype: " + class + "\nobject:\n  Id: " + id + "\n  NotAField: oops\n")
	switch m.Provider {
	case "filesystem":
		path := filepath.Join(m.Storage, "records", class, id+".yaml")
		if err := os.WriteFile(path, corrupt, 0o644); err != nil {
			t.Fatalf("corrupt stored record: %v", err)
		}
	case "sqlite":
		db, err := sql.Open("sqlite", "file:"+m.Storage+"/records.db")
		if err != nil {
			t.Fatalf("open storage-level sqlite connection: %v", err)
		}
		defer db.Close()
		if _, err := db.Exec(`UPDATE records SET document = ? WHERE class = ? AND id = ?`, corrupt, class, id); err != nil {
			t.Fatalf("corrupt stored record: %v", err)
		}
	case "postgres":
		dsn, err := postgresDSN(postgres.BaseDSN(), m.PostgresDatabase)
		if err != nil {
			t.Fatalf("build storage-level postgres DSN: %v", err)
		}
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			t.Fatalf("open storage-level postgres connection: %v", err)
		}
		defer db.Close()
		if _, err := db.Exec(`UPDATE records SET document = $1 WHERE class = $2 AND id = $3`, corrupt, class, id); err != nil {
			t.Fatalf("corrupt stored record: %v", err)
		}
	}
}

// deleteStored removes a persisted record at the storage layer (T-4 dark
// access).
func deleteStored(t *testing.T, m Manifest, class, id string) {
	t.Helper()
	switch m.Provider {
	case "filesystem":
		if err := os.Remove(filepath.Join(m.Storage, "records", class, id+".yaml")); err != nil {
			t.Fatalf("delete stored record: %v", err)
		}
	case "sqlite":
		db, err := sql.Open("sqlite", "file:"+m.Storage+"/records.db")
		if err != nil {
			t.Fatalf("open storage-level sqlite connection: %v", err)
		}
		defer db.Close()
		if _, err := db.Exec(`DELETE FROM records WHERE class = ? AND id = ?`, class, id); err != nil {
			t.Fatalf("delete stored record: %v", err)
		}
	case "postgres":
		dsn, err := postgresDSN(postgres.BaseDSN(), m.PostgresDatabase)
		if err != nil {
			t.Fatalf("build storage-level postgres DSN: %v", err)
		}
		db, err := sql.Open("pgx", dsn)
		if err != nil {
			t.Fatalf("open storage-level postgres connection: %v", err)
		}
		defer db.Close()
		if _, err := db.Exec(`DELETE FROM records WHERE class = $1 AND id = $2`, class, id); err != nil {
			t.Fatalf("delete stored record: %v", err)
		}
	}
}

// T-1 unit — manifest round-trip: the persist→verify handoff survives a
// YAML serialisation boundary.
func TestManifestRoundTrip(t *testing.T) {
	m := Manifest{
		Provider:         "postgres",
		Storage:          "/tmp/scratch",
		PostgresDatabase: "lattice_cert_abc123",
		GeneratedIndex:   "index_gen.yaml",
		PersistedAt:      "2026-11-19T00:00:00Z",
		Positives: []PersistedPositive{
			{File: "assertion-positive-full.yaml", Class: "FA-ASSERTION", ID: "asrt-01", SHA256: "aa"},
		},
	}
	data, err := yaml.Marshal(m)
	if err != nil {
		t.Fatalf("marshal manifest: %v", err)
	}
	var back Manifest
	if err := yaml.Unmarshal(data, &back); err != nil {
		t.Fatalf("unmarshal manifest: %v", err)
	}
	if back.Provider != m.Provider || back.Storage != m.Storage || back.PostgresDatabase != m.PostgresDatabase {
		t.Fatalf("manifest fields lost across YAML round trip: %+v", back)
	}
	if len(back.Positives) != 1 || back.Positives[0] != m.Positives[0] {
		t.Fatalf("manifest positives lost across YAML round trip: %+v", back.Positives)
	}
}

// T-1 unit — compare logic: agreeing reports pass; any measured divergence
// (rule identity, classification, content digest, probe outcome) fails.
func TestCompareAgreementAndDivergence(t *testing.T) {
	// makeBase constructs a fresh report per call: reports share no slice
	// backing arrays, so mutations cannot leak across comparison cases.
	makeBase := func(provider string) Report {
		return Report{
			Provider: provider,
			Positives: []PositiveVerification{
				{File: "assertion-positive-full.yaml", Class: "FA-ASSERTION", ID: "asrt-01", SHA256: "aa", ExistsAfterRestart: true, Retrieved: true, ByteIdentical: true, SHA256Match: true, ContractValid: true, Pass: true},
			},
			NegativeRetries: []NegativeRetry{
				{File: "negative-unknown-field.yaml", ExpectedRule: "E-UNKNOWN-FIELD", Class: "ET-1", Rule: "E-UNKNOWN-FIELD", Pass: true},
			},
			Probes: []Probe{
				{Name: "absent", Expected: "retrieve=ET-2, exists=false", Class: "ET-2", Pass: true},
				{Name: "duplicate", Expected: "persist=ET-1", Class: "ET-1", Pass: true},
			},
			Pass: true,
		}
	}
	base, other := makeBase("a"), makeBase("b")

	cross, err := Compare([]Report{base, other})
	if err != nil {
		t.Fatalf("compare agreeing reports: %v", err)
	}
	if !cross.Pass || len(cross.Comparisons) != 1 || !cross.Comparisons[0].Agree {
		t.Fatalf("agreeing reports measured as divergent: %+v", cross)
	}

	for _, mutation := range []struct {
		name string
		mut  func(r *Report)
	}{
		{"negative rule identity", func(r *Report) { r.NegativeRetries[0].Rule = "E-OTHER" }},
		{"negative classification", func(r *Report) { r.NegativeRetries[0].Class = "ET-2" }},
		{"positive content digest", func(r *Report) { r.Positives[0].SHA256 = "bb" }},
		{"positive contract validity", func(r *Report) { r.Positives[0].ContractValid = false; r.Positives[0].Pass = false }},
		{"probe classification", func(r *Report) { r.Probes[0].Class = "ET-1" }},
		{"probe outcome", func(r *Report) { r.Probes[1].Pass = false }},
	} {
		divergent, mutated := makeBase("a"), makeBase("b")
		mutation.mut(&mutated)
		cross, err := Compare([]Report{divergent, mutated})
		if err != nil {
			t.Fatalf("compare %s: %v", mutation.name, err)
		}
		if cross.Pass || cross.Comparisons[0].Agree {
			t.Fatalf("%s: divergence not measured: %+v", mutation.name, cross.Comparisons[0])
		}
	}
}

// T-2 + T-3 — the full validation chain per certified provider, in-process
// close/reopen analogue, plus golden determinism: after-restart negative
// rule identities equal the generated index rules, and the probe outcomes
// are classified exactly.
func TestTwoPhaseRestartFilesystem(t *testing.T) {
	_, report := runTwoPhase(t, "filesystem")
	assertCertifiedRestartReport(t, report)
}

func TestTwoPhaseRestartSqlite(t *testing.T) {
	_, report := runTwoPhase(t, "sqlite")
	assertCertifiedRestartReport(t, report)
}

func TestTwoPhaseRestartPostgres(t *testing.T) {
	base := postgres.BaseDSN()
	if !serverReachable(t, base) {
		t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", postgres.BaseDSNEnv, base)
	}
	_, report := runTwoPhase(t, "postgres")
	assertCertifiedRestartReport(t, report)
}

// loadGeneratedIndex loads the generated fixture index (IF-4: generated
// artefacts are the sole expectation source).
func loadGeneratedIndex(t *testing.T) []indexEntry {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(corpus(t).FixturesDir, "index_gen.yaml"))
	if err != nil {
		t.Fatalf("read generated index: %v", err)
	}
	var entries []indexEntry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		t.Fatalf("decode generated index: %v", err)
	}
	return entries
}

// assertCertifiedRestartReport holds the after-restart acceptance surface
// shared by every certified provider (AC4-AC13).
func assertCertifiedRestartReport(t *testing.T, r Report) {
	t.Helper()
	if !r.Pass {
		t.Fatalf("restart validation failed for %s (%d failures): %+v", r.Provider, r.Failed, r)
	}
	// Positive/negative populations follow the generated index (it grows as
	// cohorts are realised, ECOS-F:4:1) rather than frozen FA-ASSERTION-era
	// constants; every positive must survive restart and every negative must
	// still fail closed with its contracted rule identity.
	wantPositives, wantNegatives := 0, 0
	for _, e := range loadGeneratedIndex(t) {
		if e.Expected == "accepted" {
			wantPositives++
		} else {
			wantNegatives++
		}
	}
	if len(r.Positives) != wantPositives {
		t.Fatalf("expected %d positive fixtures, got %d", wantPositives, len(r.Positives))
	}
	for _, p := range r.Positives {
		if !p.ExistsAfterRestart || !p.Retrieved || !p.ByteIdentical || !p.SHA256Match || !p.ContractValid {
			t.Fatalf("positive re-read surface incomplete after restart (%s): %+v", p.File, p)
		}
	}
	if len(r.NegativeRetries) != wantNegatives {
		t.Fatalf("expected %d negative retries, got %d", wantNegatives, len(r.NegativeRetries))
	}
	for _, n := range r.NegativeRetries {
		if !n.Pass {
			t.Fatalf("negative %s did not fail closed after restart: %+v", n.File, n)
		}
		if n.Rule != n.ExpectedRule {
			t.Fatalf("negative %s rule identity %q disagrees with generated index rule %q", n.File, n.Rule, n.ExpectedRule)
		}
	}
	if len(r.Probes) != 2 {
		t.Fatalf("expected absent and duplicate probes, got %d: %+v", len(r.Probes), r.Probes)
	}
	if r.Probes[0].Name != "absent" || r.Probes[0].Class != "ET-2" || !r.Probes[0].Pass {
		t.Fatalf("absent probe not ET-2 classified after restart: %+v", r.Probes[0])
	}
	if r.Probes[1].Name != "duplicate" || r.Probes[1].Class != "ET-1" || !r.Probes[1].Pass {
		t.Fatalf("duplicate probe not ET-1 classified after restart: %+v", r.Probes[1])
	}
}

// T-6 — cross-provider restart equivalence over the in-process chain for
// the certified provider set (D-5 measurement surface).
func TestCrossProviderRestartEquivalence(t *testing.T) {
	_, fsReport := runTwoPhase(t, "filesystem")
	_, sqliteReport := runTwoPhase(t, "sqlite")
	reports := []Report{fsReport, sqliteReport}

	base := postgres.BaseDSN()
	if serverReachable(t, base) {
		_, pgReport := runTwoPhase(t, "postgres")
		reports = append(reports, pgReport)
	}

	cross, err := Compare(reports)
	if err != nil {
		t.Fatalf("cross-provider compare: %v", err)
	}
	if !cross.Pass {
		t.Fatalf("certified providers diverge after restart: %+v", cross.Comparisons)
	}
}

// T-4 dark — a stored record corrupted after persist must never be returned
// as success after restart: retrieval fails closed (ET-1) and the verify
// phase measures the failure rather than passing it.
func TestDarkCorruptRecordAfterRestart(t *testing.T) {
	for _, provider := range []string{"filesystem", "sqlite"} {
		t.Run(provider, func(t *testing.T) {
			runDarkCorruption(t, provider)
		})
	}
	t.Run("postgres", func(t *testing.T) {
		base := postgres.BaseDSN()
		if !serverReachable(t, base) {
			t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", postgres.BaseDSNEnv, base)
		}
		runDarkCorruption(t, "postgres")
	})
}

func runDarkCorruption(t *testing.T, provider string) {
	t.Helper()
	m, err := PersistPhase(corpus(t), provider, t.TempDir(), postgres.BaseDSN())
	if err != nil {
		t.Fatalf("persist phase (%s): %v", provider, err)
	}
	if cleanup := postgresCleanup(m, postgres.BaseDSN()); cleanup != nil {
		t.Cleanup(cleanup)
	}
	pos := m.Positives[0]
	corruptStored(t, m, pos.Class, pos.ID)

	// Direct provider surface: the corrupted record is never success-shaped.
	st, err := openForVerify(provider, m.Storage, postgres.BaseDSN(), m.PostgresDatabase)
	if err != nil {
		t.Fatalf("reopen provider after corruption (%s): %v", provider, err)
	}
	defer closeStore(st)
	back, err := st.Retrieve(store.RecordRef{Class: pos.Class, ID: pos.ID})
	if err == nil {
		t.Fatalf("corrupted record returned as success after restart (%d bytes)", len(back))
	}
	if !store.IsET1(err) {
		t.Fatalf("corrupted record retrieval is not ET-1 fail closed: %v", err)
	}

	// And the verify phase measures the corruption as a validation failure.
	report, err := VerifyPhase(corpus(t), m, postgres.BaseDSN())
	if err != nil {
		t.Fatalf("verify phase after corruption (%s): %v", provider, err)
	}
	if report.Pass {
		t.Fatalf("corrupted record verified as passing (%s)", provider)
	}
	if report.Positives[0].Pass {
		t.Fatalf("corrupted positive fixture measured as passing: %+v", report.Positives[0])
	}
}

// T-4 dark — a record removed after persist must produce the ET-2
// degradation path after restart, never a success-shaped result.
func TestDarkMissingRecordET2AfterRestart(t *testing.T) {
	for _, provider := range []string{"filesystem", "sqlite"} {
		t.Run(provider, func(t *testing.T) {
			runDarkMissing(t, provider)
		})
	}
	t.Run("postgres", func(t *testing.T) {
		base := postgres.BaseDSN()
		if !serverReachable(t, base) {
			t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", postgres.BaseDSNEnv, base)
		}
		runDarkMissing(t, "postgres")
	})
}

func runDarkMissing(t *testing.T, provider string) {
	t.Helper()
	m, err := PersistPhase(corpus(t), provider, t.TempDir(), postgres.BaseDSN())
	if err != nil {
		t.Fatalf("persist phase (%s): %v", provider, err)
	}
	if cleanup := postgresCleanup(m, postgres.BaseDSN()); cleanup != nil {
		t.Cleanup(cleanup)
	}
	pos := m.Positives[0]
	deleteStored(t, m, pos.Class, pos.ID)

	st, err := openForVerify(provider, m.Storage, postgres.BaseDSN(), m.PostgresDatabase)
	if err != nil {
		t.Fatalf("reopen provider after deletion (%s): %v", provider, err)
	}
	defer closeStore(st)
	back, err := st.Retrieve(store.RecordRef{Class: pos.Class, ID: pos.ID})
	if err == nil {
		t.Fatalf("missing record returned as success after restart (%d bytes)", len(back))
	}
	if !store.IsET2(err) {
		t.Fatalf("missing record retrieval is not ET-2 classified: %v", err)
	}
}
