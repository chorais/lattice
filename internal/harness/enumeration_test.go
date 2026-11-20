// Cross-provider enumeration equivalence tests (ECOS-F:6:1 T-8/T-9/T-10/T-11,
// DI4-E): the Read-Only Enumeration Contract measured across all three
// certified providers over the full generated fixture corpus. Equivalence is
// byte-for-byte: identical class populations, identical canonical order,
// identical digests. The R-1 PostgreSQL-availability precondition applies
// (skip guard records it; in this evidence run the server is reachable and
// no skip occurs).
package harness

import (
	"context"
	"database/sql"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"
)

func enumRepoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, _ := runtime.Caller(0)
	// thisFile: <root>/internal/harness/enumeration_test.go
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}

func enumCorpus(t *testing.T) Corpus {
	t.Helper()
	root := enumRepoRoot(t)
	return Corpus{
		FixturesDir: filepath.Join(root, "tests", "fixtures", "generated"),
		IndexPath:   filepath.Join(root, "tests", "fixtures", "generated", "index_gen.yaml"),
	}
}

// pgServerReachable reports whether the R-1 PostgreSQL-availability
// precondition holds at the maintenance DSN.
func pgServerReachable(t *testing.T, base string) bool {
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

// T-8 + T-9 + T-11 — every certified provider satisfies the enumeration
// contract over the full corpus (self-consistency, canonical order, absent
// probe) and the three outcomes are byte-for-byte equivalent.
func TestEnumerationCrossProviderEquivalence(t *testing.T) {
	corpus := enumCorpus(t)

	fsRun, err := RunEnumeration(corpus, "filesystem", func(root string) (store.Store, error) {
		return fs.Open(root)
	})
	if err != nil {
		t.Fatalf("filesystem enumeration run: %v", err)
	}
	if !fsRun.Pass {
		t.Fatalf("filesystem enumeration failed: %+v", fsRun.Failures)
	}

	sqliteRun, err := RunEnumeration(corpus, "sqlite", func(root string) (store.Store, error) {
		return sqlite.Open(root)
	})
	if err != nil {
		t.Fatalf("sqlite enumeration run: %v", err)
	}
	if !sqliteRun.Pass {
		t.Fatalf("sqlite enumeration failed: %+v", sqliteRun.Failures)
	}

	// R-1 precondition: the local PostgreSQL maintenance server. In this
	// evidence run the server is reachable; the guard records the posture.
	base := postgres.BaseDSN()
	if !pgServerReachable(t, base) {
		t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", postgres.BaseDSNEnv, base)
	}
	pgRun, err := RunEnumeration(corpus, "postgres", func(_ string) (store.Store, error) {
		p, name, err := postgres.ProvisionEphemeral(base)
		if err != nil {
			return nil, err
		}
		t.Cleanup(func() {
			p.Close()
			postgres.DropDatabase(base, name)
		})
		return p, nil
	})
	if err != nil {
		t.Fatalf("postgres enumeration run: %v", err)
	}
	if !pgRun.Pass {
		t.Fatalf("postgres enumeration failed: %+v", pgRun.Failures)
	}

	if fsRun.Total == 0 {
		t.Fatal("enumeration ran over an empty population")
	}

	// Three-way equivalence (T-9).
	pairs := []struct{ a, b EnumerationOutcome }{
		{fsRun, sqliteRun}, {fsRun, pgRun}, {sqliteRun, pgRun},
	}
	for _, pair := range pairs {
		agree, detail := EnumerationsAgree(pair.a, pair.b)
		if !agree {
			t.Fatalf("enumeration equivalence breach (%s vs %s): %s", pair.a.Provider, pair.b.Provider, detail)
		}
	}

	// Canonical ordering is byte-for-byte identical across providers (T-11):
	// identical digests already proven by agreement; additionally the class
	// populations must be non-trivial.
	if len(fsRun.Classes) < 2 {
		t.Fatalf("expected multiple populated classes, got %v", fsRun.Classes)
	}
}

// T-10 — cross-provider determinism: repeated enumeration over an unchanged
// corpus yields the identical outcome, per provider and across providers.
func TestEnumerationDeterminism(t *testing.T) {
	corpus := enumCorpus(t)

	first, err := RunEnumeration(corpus, "sqlite", func(root string) (store.Store, error) {
		return sqlite.Open(root)
	})
	if err != nil {
		t.Fatalf("first run: %v", err)
	}
	second, err := RunEnumeration(corpus, "sqlite", func(root string) (store.Store, error) {
		return sqlite.Open(root)
	})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if first.Digest != second.Digest {
		t.Fatalf("enumeration not deterministic across runs: %s vs %s", first.Digest, second.Digest)
	}

	base := postgres.BaseDSN()
	if !pgServerReachable(t, base) {
		t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", postgres.BaseDSNEnv, base)
	}
	pgFirst, err := RunEnumeration(corpus, "postgres", func(_ string) (store.Store, error) {
		p, name, err := postgres.ProvisionEphemeral(base)
		if err != nil {
			return nil, err
		}
		t.Cleanup(func() {
			p.Close()
			postgres.DropDatabase(base, name)
		})
		return p, nil
	})
	if err != nil {
		t.Fatalf("postgres first run: %v", err)
	}
	if first.Digest != pgFirst.Digest {
		t.Fatalf("enumeration not deterministic across providers: sqlite=%s postgres=%s", first.Digest, pgFirst.Digest)
	}
}
