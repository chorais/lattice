// B-9 Query provider equivalence tests (ECOS-F:6:3 T-18..T-22): identical
// seeds, identical requests and byte-identical outcomes across Filesystem,
// SQLite and PostgreSQL — including canonical ordering, filter semantics and
// trust-consumption posture. The outcome surface carries no timestamp, so
// provider equivalence is measured as byte equality.
package query_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/query"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"

	_ "github.com/jackc/pgx/v5/stdlib"
	"gopkg.in/yaml.v3"
)

const providerFixturesDir = "../../tests/fixtures/generated"

// equivalenceSeedFiles is the shared fixture population seeded into every
// provider run of an equivalence case: realised knowledge positives plus the
// trust-posture positive consumed by the computed trust field.
var equivalenceSeedFiles = []string{
	"assertion-positive-full.yaml",
	"fa-collection-positive-full.yaml",
	"fa-relationship-positive-full.yaml",
	"fa-engram-positive-full.yaml",
	"fb-trust-posture-record-positive-full.yaml",
}

// seedEquivalencePopulated stores the shared fixture population in one
// provider.
func seedEquivalencePopulated(t *testing.T, st store.Store) {
	t.Helper()
	for _, f := range equivalenceSeedFiles {
		doc, err := os.ReadFile(filepath.Join(providerFixturesDir, f))
		if err != nil {
			t.Fatalf("read fixture %s: %v", f, err)
		}
		if _, err := st.Persist(doc); err != nil {
			t.Fatalf("seed %s: %v", f, err)
		}
	}
}

// serverReachableQuery reports whether the maintenance PostgreSQL server is
// reachable; postgres cases skip with a clear directive rather than failing
// (ECOS-F:2:3 AC29 reproducibility posture).
func serverReachableQuery(t *testing.T, base string) bool {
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

// openQueryProvider opens one certified provider for an equivalence case.
func openQueryProvider(t *testing.T, name string) store.Store {
	t.Helper()
	switch name {
	case "filesystem":
		st, err := fs.Open(t.TempDir())
		if err != nil {
			t.Fatalf("open filesystem: %v", err)
		}
		return st
	case "sqlite":
		st, err := sqlite.Open(t.TempDir())
		if err != nil {
			t.Fatalf("open sqlite: %v", err)
		}
		t.Cleanup(func() { _ = st.Close() })
		return st
	case "postgres":
		base := postgres.BaseDSN()
		if !serverReachableQuery(t, base) {
			t.Skip("no maintenance PostgreSQL server reachable (start one, then rerun; ECOS-F:2:3 AC29)")
		}
		st, dbName, err := postgres.ProvisionEphemeral(base)
		if err != nil {
			t.Fatalf("provision ephemeral postgres certification database: %v", err)
		}
		t.Cleanup(func() {
			_ = st.Close()
			_ = postgres.DropDatabase(base, dbName)
		})
		return st
	default:
		t.Fatalf("unknown provider %q", name)
		return nil
	}
}

func queryOutcomeOf(t *testing.T, payload []byte) query.Outcome {
	t.Helper()
	var o query.Outcome
	if err := yaml.Unmarshal(payload, &o); err != nil {
		t.Fatalf("decode outcome: %v", err)
	}
	return o
}

// TestQueryProviderEquivalence (T-18, T-19, T-20, T-21): the same seeds and
// the same requests produce byte-identical outcome payloads — result
// content, canonical ordering, visibility denial posture and trust
// consumption — across all three certified providers.
func TestQueryProviderEquivalence(t *testing.T) {
	e, err := query.NewExecutor()
	if err != nil {
		t.Fatalf("new query executor: %v", err)
	}

	cases := []struct {
		name    string
		request string
	}{
		{"full-union-ids", "from:\n  - FA-COLLECTION\n  - FA-ASSERTION\n  - FA-ENGRAM\n  - FA-RELATIONSHIP\nas: ids\n"},
		{"filtered-references", "from:\n  - FA-ASSERTION\n  - FA-COLLECTION\nwhere:\n  - type=FA-ASSERTION\nsort:\n  - id asc\nas: references\n"},
		{"multi-sort-headers", "from:\n  - FA-COLLECTION\n  - FA-ASSERTION\nsort:\n  - type asc\n  - id desc\nlimit: 10\nas: headers\n"},
		{"trust-count", "from:\n  - FA-ASSERTION\nusing:\n  - viewer://ecos-f\nwhere:\n  - trust=None\nas: count\n"},
		{"payload-shapes", "from:\n  - assertion://*\nas: payloads\n"},
	}

	var reference map[string][]byte
	for _, provider := range []string{"filesystem", "sqlite", "postgres"} {
		t.Run(provider, func(t *testing.T) {
			st := openQueryProvider(t, provider)
			seedEquivalencePopulated(t, st)
			got := map[string][]byte{}
			for _, tc := range cases {
				payload, err := e.Execute(st, []byte(tc.request))
				if err != nil {
					t.Fatalf("%s: query execution: %v", tc.name, err)
				}
				got[tc.name] = payload

				o := queryOutcomeOf(t, payload)
				if o.QuerySHA256 == "" {
					t.Fatalf("%s: outcome lacks query digest: %+v", tc.name, o)
				}
			}
			if reference == nil {
				reference = got
				return
			}
			for _, tc := range cases {
				if !bytesEqual(got[tc.name], reference[tc.name]) {
					t.Fatalf("%s: outcome payload differs from the filesystem provider on %s:\nfilesystem:\n%s\n%s:\n%s",
						tc.name, provider, reference[tc.name], provider, got[tc.name])
				}
			}
		})
	}
}

// TestQueryProviderMalformedEquivalence (T-4, T-21): malformed requests fail
// closed with an identical error surface across all three certified
// providers — failure semantics are provider-independent.
func TestQueryProviderMalformedEquivalence(t *testing.T) {
	e, err := query.NewExecutor()
	if err != nil {
		t.Fatalf("new query executor: %v", err)
	}

	requests := []string{
		"from:\n  - FA-ASSERTION\nwhere:\n  - a AND b\nas: ids\n",
		// PL-5 Registry Seam: a registry-mode designation that does not
		// exactly name a register class fails typed under FF-4 (the former
		// E-REGISTRY-SURFACE refusal); the negative set must stay negative.
		"from:\n  - chorais://lattice\nas: ids\n",
		"using:\n  - viewer://ecos-f\nas: ids\n",
		"from:\n  - FA-ASSERTION\nwhere:\n  - unadvertised=x\nas: ids\n",
	}

	var reference map[string]string
	for _, provider := range []string{"filesystem", "sqlite", "postgres"} {
		t.Run(provider, func(t *testing.T) {
			st := openQueryProvider(t, provider)
			seedEquivalencePopulated(t, st)
			got := map[string]string{}
			for i, req := range requests {
				_, err := e.Execute(st, []byte(req))
				if err == nil {
					t.Fatalf("malformed request %d unexpectedly executed", i)
				}
				got[req] = err.Error()
			}
			if reference == nil {
				reference = got
				return
			}
			for i, req := range requests {
				if got[req] != reference[req] {
					t.Fatalf("malformed request %d: error surface differs from the filesystem provider on %s: %q vs %q",
						i, provider, got[req], reference[req])
				}
			}
		})
	}
}

// bytesEqual is a test-local comparison helper.
func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
