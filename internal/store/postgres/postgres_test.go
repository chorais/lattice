package postgres

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/harness"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/sqlite"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gopkg.in/yaml.v3"
)

// repoRoot resolves the repository root (this test lives three directories
// below it).
func repoRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("resolve repository root: %v", err)
	}
	return root
}

func fixturesDir(t *testing.T) string {
	t.Helper()
	return filepath.Join(repoRoot(t), "tests", "fixtures", "generated")
}

// serverReachable reports whether the maintenance PostgreSQL server is
// reachable. The provider-owned certification lifecycle requires a running
// local server; when none is reachable the suite skips with a clear
// directive rather than failing (AC29: reproducible from an empty local
// installation — start one, run, stop).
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

// provisionForTest provisions a provider-owned, disposable certification
// database and returns the provider together with its name.
func provisionForTest(t *testing.T) (*Provider, string) {
	t.Helper()
	base := BaseDSN()
	if !serverReachable(t, base) {
		t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", BaseDSNEnv, base)
	}
	p, name, err := ProvisionEphemeral(base)
	if err != nil {
		t.Fatalf("provision certification database: %v", err)
	}
	t.Cleanup(func() {
		p.Close()
		if err := DropDatabase(base, name); err != nil {
			t.Logf("drop certification database %s: %v", name, err)
		}
	})
	return p, name
}

// dsnFor builds a connection string targeting the named database on the
// maintenance server.
func dsnFor(t *testing.T, name string) string {
	t.Helper()
	cfg, err := pgx.ParseConfig(BaseDSN())
	if err != nil {
		t.Fatalf("parse maintenance DSN: %v", err)
	}
	cfg.Database = name
	return stdlib.RegisterConnConfig(cfg)
}

// tamperConn opens a direct storage-level connection to the certification
// database, bypassing the provider surface (dark-test access).
func tamperConn(t *testing.T, name string) *sql.DB {
	t.Helper()
	db, err := sql.Open("pgx", dsnFor(t, name))
	if err != nil {
		t.Fatalf("open storage-level connection: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// fixtureDoc reads a generated fixture document.
func fixtureDoc(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixturesDir(t), name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

// T-1 unit — provider behaviours in isolation.
func TestUnitOpenEmptyDSN(t *testing.T) {
	_, err := Open("   ")
	if err == nil {
		t.Fatal("empty connection string accepted")
	}
	if !store.IsET1(err) {
		t.Fatalf("empty connection string is not ET-1: %v", err)
	}
}

func TestUnitProvisionRejectsUnsafeName(t *testing.T) {
	// Rejected before any connection attempt: provider-owned naming
	// discipline is enforced structurally (Technical Environment Note).
	for _, name := range []string{"", "not-prefixed", "drop; table", "quote\"name"} {
		if _, err := Provision(BaseDSN(), name); err == nil || !store.IsET1(err) {
			t.Fatalf("provision %q = %v, want ET-1", name, err)
		}
	}
}

func TestUnitCapabilitiesHonest(t *testing.T) {
	p, _ := provisionForTest(t)
	caps := p.Capabilities()
	// The declared surface is single-node, single-record atomic: every
	// capability beyond that is declared false, never implied (IA-01 §14).
	if caps.SupportsTransactions || caps.SupportsSnapshots || caps.SupportsBackup ||
		caps.SupportsRestore || caps.SupportsReplication || caps.SupportsExternalisedStorage ||
		caps.SupportsSharding || caps.SupportsCompression || caps.SupportsEncryption ||
		caps.SupportsOptimisticConcurrency {
		t.Fatalf("capabilities declare unimplemented surface: %+v", caps)
	}
}

func TestUnitSchemaVersion(t *testing.T) {
	p, _ := provisionForTest(t)
	if p.SchemaVersion() != 1 {
		t.Fatalf("schema version = %d, want 1", p.SchemaVersion())
	}
}

func TestUnitPersistRetrieveByteIdentity(t *testing.T) {
	p, _ := provisionForTest(t)
	doc := fixtureDoc(t, "assertion-positive-full.yaml")
	ref, err := p.Persist(doc)
	if err != nil {
		t.Fatalf("persist positive fixture: %v", err)
	}
	if ref.Class != "FA-ASSERTION" || ref.ID == "" {
		t.Fatalf("ref = %+v, want class FA-ASSERTION with identity", ref)
	}
	back, err := p.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if string(back) != string(doc) {
		t.Fatal("round trip is not byte-identical (E2-R1 surface)")
	}
}

func TestUnitDuplicatePersistFailClosed(t *testing.T) {
	p, _ := provisionForTest(t)
	doc := fixtureDoc(t, "assertion-positive-full.yaml")
	if _, err := p.Persist(doc); err != nil {
		t.Fatalf("first persist: %v", err)
	}
	_, err := p.Persist(doc)
	if err == nil {
		t.Fatal("duplicate persist accepted")
	}
	if !store.IsET1(err) {
		t.Fatalf("duplicate persist is not ET-1 (IA-01 §9.3): %v", err)
	}
}

func TestUnitPersistRejectsNonConformant(t *testing.T) {
	p, _ := provisionForTest(t)
	doc := fixtureDoc(t, "negative-unknown-field.yaml")
	_, err := p.Persist(doc)
	if err == nil {
		t.Fatal("non-conformant document admitted")
	}
	if !store.IsET1(err) {
		t.Fatalf("rejection is not ET-1: %v", err)
	}
	if got := store.ViolationRule(err); got != "E-UNKNOWN-FIELD" {
		t.Fatalf("rule identity = %q, want E-UNKNOWN-FIELD", got)
	}
}

func TestUnitRetrieveAbsentET2(t *testing.T) {
	p, _ := provisionForTest(t)
	_, err := p.Retrieve(store.RecordRef{Class: "FA-ASSERTION", ID: "01ARZ3NDEKTSV4RRFFQ69G5FAV"})
	if err == nil {
		t.Fatal("absent record retrieved")
	}
	if !store.IsET2(err) {
		t.Fatalf("absent record is not ET-2 explicit degradation: %v", err)
	}
	if store.IsET1(err) {
		t.Fatal("ET-2 outcome confused with ET-1")
	}
}

func TestUnitRefValidation(t *testing.T) {
	p, _ := provisionForTest(t)
	for name, ref := range map[string]store.RecordRef{
		"empty class": {Class: "", ID: "x"},
		"empty id":    {Class: "FA-ASSERTION", ID: ""},
		"traversal":   {Class: "..", ID: "x"},
		"dot prefix":  {Class: "FA-ASSERTION", ID: ".hidden"},
		"separator":   {Class: "FA/ASSERTION", ID: "x"},
	} {
		if _, err := p.Retrieve(ref); err == nil || !store.IsET1(err) {
			t.Fatalf("%s: retrieve = %v, want ET-1", name, err)
		}
		if _, err := p.Exists(ref); err == nil || !store.IsET1(err) {
			t.Fatalf("%s: exists = %v, want ET-1", name, err)
		}
	}
}

func TestUnitExists(t *testing.T) {
	p, _ := provisionForTest(t)
	doc := fixtureDoc(t, "assertion-positive-full.yaml")
	ref, err := p.Persist(doc)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}
	ok, err := p.Exists(ref)
	if err != nil || !ok {
		t.Fatalf("exists after persist = %v, %v; want true, nil", ok, err)
	}
	ok, err = p.Exists(store.RecordRef{Class: ref.Class, ID: "01ARZ3NDEKTSV4RRFFQ69G5FAV"})
	if err != nil || ok {
		t.Fatalf("exists for absent = %v, %v; want false, nil", ok, err)
	}
}

// T-2 integration — real PostgreSQL backend, persist → retrieve → validate,
// and re-read after close/reopen (restart discipline anticipates CA-1).
func TestIntegrationPersistRetrieveValidateRestart(t *testing.T) {
	_, name := provisionForTest(t)
	doc := fixtureDoc(t, "assertion-positive-full.yaml")

	p, err := Open(dsnFor(t, name))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	ref, err := p.Persist(doc)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}
	if err := p.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	// Reopen: the record must survive the process-style restart and still
	// validate through the generated contract layer.
	p2, err := Open(dsnFor(t, name))
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer p2.Close()

	back, err := p2.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve after restart: %v", err)
	}
	if string(back) != string(doc) {
		t.Fatal("retrieved document is not byte-identical after restart")
	}
	if ok, violations := gen.ValidateLatticeDocument(back); !ok {
		t.Fatalf("retrieved document fails contract validation: %v", violations)
	}
}

// indexEntry mirrors the generated index schema.
type indexEntry struct {
	File         string `yaml:"file"`
	Expected     string `yaml:"expected"`
	ExpectedRule string `yaml:"expected_rule"`
}

func loadIndex(t *testing.T) []indexEntry {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixturesDir(t), "index_gen.yaml"))
	if err != nil {
		t.Fatalf("read index: %v", err)
	}
	var entries []indexEntry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		t.Fatalf("decode index: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("index is empty")
	}
	return entries
}

// T-3 golden — deterministic fixture outcomes: the PostgreSQL provider's
// verdict, ET classification and first rule identity must exactly match the
// generated index expectations for every fixture.
func TestGoldenFixtureOutcomes(t *testing.T) {
	p, _ := provisionForTest(t)
	for _, entry := range loadIndex(t) {
		doc := fixtureDoc(t, entry.File)
		_, perr := p.Persist(doc)
		switch entry.Expected {
		case "accepted":
			if perr != nil {
				t.Fatalf("%s: positive fixture rejected: %v", entry.File, perr)
			}
		case "rejected":
			if perr == nil {
				t.Fatalf("%s: negative fixture admitted", entry.File)
			}
			if !store.IsET1(perr) {
				t.Fatalf("%s: rejection class = %v, want ET-1", entry.File, perr)
			}
			if got := store.ViolationRule(perr); got != entry.ExpectedRule {
				t.Fatalf("%s: rule identity = %q, want %q", entry.File, got, entry.ExpectedRule)
			}
		default:
			t.Fatalf("%s: uncontracted expectation %q", entry.File, entry.Expected)
		}
	}
}

// T-4 dark — corruption, malformed structures and classification breaches,
// exercised through direct storage-level connections that bypass the
// provider surface.
func TestDarkCorruptStoredRecord(t *testing.T) {
	p, name := provisionForTest(t)
	doc := fixtureDoc(t, "assertion-positive-full.yaml")
	ref, err := p.Persist(doc)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}

	// Corrupt the stored bytes directly in the storage layer, bypassing the
	// provider surface (storage-level tamper).
	db := tamperConn(t, name)
	if _, err := db.Exec(`UPDATE records SET document = $1 WHERE class = $2 AND id = $3`, []byte("revision: 1\n_type: broken"), ref.Class, ref.ID); err != nil {
		t.Fatalf("corrupt record: %v", err)
	}

	_, rerr := p.Retrieve(ref)
	if rerr == nil {
		t.Fatal("corrupt stored record returned")
	}
	if !store.IsET1(rerr) {
		t.Fatalf("corrupt record outcome is not ET-1 fail closed: %v", rerr)
	}
	if store.IsET2(rerr) {
		t.Fatal("corrupt record classified as ET-2 degradation — classification breach")
	}
}

func TestDarkTamperedIdentityRow(t *testing.T) {
	p, name := provisionForTest(t)
	doc := fixtureDoc(t, "assertion-positive-full.yaml")
	ref, err := p.Persist(doc)
	if err != nil {
		t.Fatalf("persist: %v", err)
	}

	// Re-key the stored row to a foreign identity (storage-level tamper):
	// the document no longer sits at its contracted identity.
	db := tamperConn(t, name)
	if _, err := db.Exec(`UPDATE records SET class = 'FA-OTHER' WHERE class = $1 AND id = $2`, ref.Class, ref.ID); err != nil {
		t.Fatalf("re-key record: %v", err)
	}

	// The contracted identity is now absent (ET-2), and the tampered row
	// must not be served under the original identity.
	if _, rerr := p.Retrieve(ref); rerr == nil || !store.IsET2(rerr) {
		t.Fatalf("retrieve after re-key = %v, want ET-2 absent", rerr)
	}
	if ok, _ := p.Exists(ref); ok {
		t.Fatal("exists reports re-keyed record under contracted identity")
	}
}

func TestDarkInsertInvalidDocumentDirectly(t *testing.T) {
	p, name := provisionForTest(t)

	// Inject a structurally-invalid document directly into storage,
	// bypassing the admission gate.
	db := tamperConn(t, name)
	if _, err := db.Exec(`INSERT INTO records (class, id, document) VALUES ('FA-ASSERTION', '01ARZ3NDEKTSV4RRFFQ69G5FAV', 'not: [a, contract, document')`); err != nil {
		t.Fatalf("inject invalid record: %v", err)
	}

	_, rerr := p.Retrieve(store.RecordRef{Class: "FA-ASSERTION", ID: "01ARZ3NDEKTSV4RRFFQ69G5FAV"})
	if rerr == nil {
		t.Fatal("invalid stored document returned")
	}
	if !store.IsET1(rerr) {
		t.Fatalf("invalid stored document outcome is not ET-1: %v", rerr)
	}
}

// T-5 conformance — the complete generated fixture corpus through the
// provider-neutral conformance harness against the real PostgreSQL provider,
// provisioned through the provider-owned certification lifecycle.
func TestConformanceFullCorpus(t *testing.T) {
	base := BaseDSN()
	if !serverReachable(t, base) {
		t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", BaseDSNEnv, base)
	}
	var drop string
	corpus := harness.Corpus{
		FixturesDir: fixturesDir(t),
		IndexPath:   filepath.Join(fixturesDir(t), "index_gen.yaml"),
	}
	run, err := harness.RunCorpus(corpus, "postgres", func(_ string) (store.Store, error) {
		p, name, err := ProvisionEphemeral(base)
		if err != nil {
			return nil, err
		}
		drop = name
		return p, nil
	})
	if drop != "" {
		if err := DropDatabase(base, drop); err != nil {
			t.Logf("drop certification database %s: %v", drop, err)
		}
	}
	if err != nil {
		t.Fatalf("harness execution error: %v", err)
	}
	if !run.Pass {
		for _, r := range run.Results {
			if !r.Pass {
				t.Errorf("%s: %s", r.File, r.Detail)
			}
		}
		t.Fatalf("conformance failed: %d failures", run.Failed)
	}
	if run.Total != len(loadIndex(t)) {
		t.Fatalf("corpus coverage: ran %d, index holds %d", run.Total, len(loadIndex(t)))
	}
	// Summary counts follow the generated index (it grows as cohorts are
	// realised, ECOS-F:4:1) rather than frozen FA-ASSERTION-era constants.
	wantAccepted, wantRejected := 0, 0
	for _, e := range loadIndex(t) {
		if e.Expected == "accepted" {
			wantAccepted++
		} else {
			wantRejected++
		}
	}
	if run.Accepted != wantAccepted || run.Rejected != wantRejected {
		t.Fatalf("summary counts: accepted=%d rejected=%d, want %d/%d", run.Accepted, run.Rejected, wantAccepted, wantRejected)
	}
}

// T-6 equivalence — PostgreSQL must agree with both certified baselines
// (filesystem and SQLite) corpus-wide on verdict, error class and rule
// identity (E2-R1; ECOS-F:2:3-AC12/AC13).
func TestEquivalenceCertifiedBaselines(t *testing.T) {
	base := BaseDSN()
	if !serverReachable(t, base) {
		t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", BaseDSNEnv, base)
	}
	corpus := harness.Corpus{
		FixturesDir: fixturesDir(t),
		IndexPath:   filepath.Join(fixturesDir(t), "index_gen.yaml"),
	}
	filesystemRun, err := harness.RunCorpus(corpus, "filesystem", func(root string) (store.Store, error) {
		p, err := fs.Open(root)
		if err != nil {
			return nil, err
		}
		return p, nil
	})
	if err != nil {
		t.Fatalf("filesystem run: %v", err)
	}
	sqliteRun, err := harness.RunCorpus(corpus, "sqlite", func(root string) (store.Store, error) {
		return sqlite.Open(root)
	})
	if err != nil {
		t.Fatalf("sqlite run: %v", err)
	}
	var drop string
	postgresRun, err := harness.RunCorpus(corpus, "postgres", func(_ string) (store.Store, error) {
		p, name, err := ProvisionEphemeral(base)
		if err != nil {
			return nil, err
		}
		drop = name
		return p, nil
	})
	if drop != "" {
		if err := DropDatabase(base, drop); err != nil {
			t.Logf("drop certification database %s: %v", drop, err)
		}
	}
	if err != nil {
		t.Fatalf("postgres run: %v", err)
	}

	for _, pair := range []struct{ baseline, comparison harness.RunResult }{
		{filesystemRun, postgresRun},
		{sqliteRun, postgresRun},
	} {
		report := harness.Compare(pair.baseline, pair.comparison)
		if !report.Pass() {
			t.Fatalf("equivalence %s vs %s failed: %s", report.Baseline, report.Comparison, report.Detail)
		}
	}
	// Golden equivalence detail: all runs must have covered the full corpus
	// with identical per-fixture summaries.
	if filesystemRun.Total != sqliteRun.Total || sqliteRun.Total != postgresRun.Total ||
		filesystemRun.Accepted != postgresRun.Accepted || filesystemRun.Rejected != postgresRun.Rejected {
		t.Fatalf("corpus summaries diverge: fs=%d/%d/%d sqlite=%d/%d/%d postgres=%d/%d/%d",
			filesystemRun.Total, filesystemRun.Accepted, filesystemRun.Rejected,
			sqliteRun.Total, sqliteRun.Accepted, sqliteRun.Rejected,
			postgresRun.Total, postgresRun.Accepted, postgresRun.Rejected)
	}
}
