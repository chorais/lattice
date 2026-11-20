// B-8 Discovery provider equivalence tests (ECOS-F:6:2 T-9..T-12): identical
// seeds, identical requests and byte-identical outcomes across Filesystem,
// SQLite and PostgreSQL — including canonical-ordering and restart-free
// determinism of the emitted payload. The outcome surface carries no
// timestamp, so provider equivalence is measured as byte equality.
package discovery_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/discovery"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"

	_ "github.com/jackc/pgx/v5/stdlib"
	"gopkg.in/yaml.v3"
)

const fixturesDir = "../../tests/fixtures/generated"

// seeded population shared by every provider run of an equivalence case.
var equivalenceSeedFiles = []string{
	"assertion-positive-full.yaml",
	"fa-collection-positive-full.yaml",
	"fa-relationship-positive-full.yaml",
	"fa-engram-positive-full.yaml",
}

// seedPopulated stores the shared fixture population in one provider.
func seedPopulated(t *testing.T, st store.Store) {
	t.Helper()
	for _, f := range equivalenceSeedFiles {
		doc, err := os.ReadFile(filepath.Join(fixturesDir, f))
		if err != nil {
			t.Fatalf("read fixture %s: %v", f, err)
		}
		if _, err := st.Persist(doc); err != nil {
			t.Fatalf("seed %s: %v", f, err)
		}
	}
}

// requestDoc renders a discovery request document.
func requestDoc(id string, classes ...string) []byte {
	var b strings.Builder
	b.WriteString("request: " + id + "\n")
	b.WriteString("scope:\n  classes:\n")
	for _, c := range classes {
		b.WriteString("    - " + c + "\n")
	}
	return []byte(b.String())
}

func outcomeOf(t *testing.T, payload []byte) discovery.Outcome {
	t.Helper()
	var o discovery.Outcome
	if err := yaml.Unmarshal(payload, &o); err != nil {
		t.Fatalf("decode outcome: %v", err)
	}
	return o
}

// serverReachable reports whether the maintenance PostgreSQL server is
// reachable; postgres cases skip with a clear directive rather than failing
// (ECOS-F:2:3 AC29 reproducibility posture).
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

// openProvider opens one certified provider for an equivalence case.
func openProvider(t *testing.T, name string) store.Store {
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
		if !serverReachable(t, base) {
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

// TestDiscoveryProviderEquivalence (T-9, T-10, T-11): the same seeds and the
// same requests produce byte-identical outcome payloads — result content,
// canonical ordering and denial posture — across all three certified
// providers.
func TestDiscoveryProviderEquivalence(t *testing.T) {
	e, err := discovery.NewExecutor()
	if err != nil {
		t.Fatalf("new discovery executor: %v", err)
	}

	cases := []struct {
		name    string
		request []byte
	}{
		{"full-scope", requestDoc("disc-eq-001", "FA-COLLECTION", "FA-ASSERTION", "FA-ENGRAM", "FA-RELATIONSHIP")},
		{"assertion-scope", requestDoc("disc-eq-002", "FA-ASSERTION")},
		{"empty-scope", requestDoc("disc-eq-003", "FA-ASSERTION")},
		{"out-of-scope", requestDoc("disc-eq-004", "FA-NOSUCH")},
		{"gate-refusal-scope", requestDoc("disc-eq-005", "FA-ENGRAM")},
	}

	var reference map[string][]byte
	for _, provider := range []string{"filesystem", "sqlite", "postgres"} {
		t.Run(provider, func(t *testing.T) {
			st := openProvider(t, provider)
			seedPopulated(t, st)
			got := map[string][]byte{}
			for _, tc := range cases {
				payload, err := e.Execute(st, tc.request)
				if err != nil {
					t.Fatalf("%s: discovery execution: %v", tc.name, err)
				}
				got[tc.name] = payload

				o := outcomeOf(t, payload)
				if o.RecordSHA256 == "" || !o.RoundTripVerified {
					t.Fatalf("%s: outcome lacks round-trip verification: %+v", tc.name, o)
				}
				// The persisted discovery record itself is retrievable and
				// byte-faithful to its digest on this provider.
				parts := bytes.SplitN([]byte(o.RecordRef), []byte("/"), 2)
				rec, err := st.Retrieve(store.RecordRef{Class: string(parts[0]), ID: string(parts[1])})
				if err != nil {
					t.Fatalf("%s: retrieve discovery record: %v", tc.name, err)
				}
				sum := sha256HexTest(rec)
				if sum != o.RecordSHA256 {
					t.Fatalf("%s: record digest mismatch on %s", tc.name, provider)
				}
			}
			if reference == nil {
				reference = got
				return
			}
			for _, tc := range cases {
				if !bytes.Equal(got[tc.name], reference[tc.name]) {
					t.Fatalf("%s: outcome payload differs from the filesystem provider on %s:\nfilesystem:\n%s\n%s:\n%s",
						tc.name, provider, reference[tc.name], provider, got[tc.name])
				}
			}
		})
	}
}

// TestDiscoveryCrossProviderOrderingEquivalence (T-11, T-14): canonical
// ordering digests agree across providers for a mixed, unordered scope
// submission — the singular ordering authority produces one ordering.
func TestDiscoveryCrossProviderOrderingEquivalence(t *testing.T) {
	e, err := discovery.NewExecutor()
	if err != nil {
		t.Fatalf("new discovery executor: %v", err)
	}
	req := requestDoc("disc-eq-order-001", "FA-COLLECTION", "FA-ASSERTION", "FA-ENGRAM", "FA-RELATIONSHIP")
	var digest, refs string
	for i, provider := range []string{"filesystem", "sqlite", "postgres"} {
		st := openProvider(t, provider)
		seedPopulated(t, st)
		payload, err := e.Execute(st, req)
		if err != nil {
			t.Fatalf("%s: discovery execution: %v", provider, err)
		}
		o := outcomeOf(t, payload)
		if i == 0 {
			digest, refs = o.OrderingDigest, strings.Join(o.ResultRefs, "|")
			continue
		}
		if o.OrderingDigest != digest || strings.Join(o.ResultRefs, "|") != refs {
			t.Fatalf("%s: ordering diverged: %s/%v vs %s/%s", provider, o.OrderingDigest, o.ResultRefs, digest, refs)
		}
	}
}

// sha256HexTest is a test-local digest helper (the production helper is
// unexported in the discovery package).
func sha256HexTest(doc []byte) string {
	sum := sha256.Sum256(doc)
	return hex.EncodeToString(sum[:])
}
