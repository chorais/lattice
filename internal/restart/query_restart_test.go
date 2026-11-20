// Query restart validation tests (ECOS-F:6:3 T-28..T-31): the in-process
// analogue of the query restart chain. The certified OS-process chain is
// exercised through cmd/restartcheck (query-persist → query-verify, separate
// processes); these tests exercise the same phases in-process with a
// provider close/reopen between them.
//
// The chain runs after the record persist phase, exactly as the CLI chain
// does: the query surface executes over the persisted 42-positive corpus,
// and the query estate is then measured across a provider restart. Query
// persists no record, so the chain asserts byte-identical outcome
// reproduction and unchanged class populations — the read-only posture.
package restart

import (
	"testing"

	"github.com/chorais/lattice/internal/store/postgres"
)

// runQueryChain executes the query restart chain for one provider:
// PersistPhase (corpus) → QueryPersistPhase → close → QueryVerifyPhase.
func runQueryChain(t *testing.T, provider string) (QueryManifest, QueryReport) {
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

	qm, err := QueryPersistPhase(m, base)
	if err != nil {
		t.Fatalf("query persist phase (%s): %v", provider, err)
	}
	if len(qm.Requests) != 3 {
		t.Fatalf("query persist phase (%s): %d canonical requests recorded, want 3", provider, len(qm.Requests))
	}

	report, err := QueryVerifyPhase(m, qm, base)
	if err != nil {
		t.Fatalf("query verify phase (%s): %v", provider, err)
	}
	return qm, report
}

func TestQueryRestartFilesystem(t *testing.T) {
	_, report := runQueryChain(t, "filesystem")
	assertQueryReport(t, "filesystem", report)
}

func TestQueryRestartSqlite(t *testing.T) {
	_, report := runQueryChain(t, "sqlite")
	assertQueryReport(t, "sqlite", report)
}

func TestQueryRestartPostgres(t *testing.T) {
	base := postgres.BaseDSN()
	if !serverReachable(t, base) {
		t.Skip("no maintenance PostgreSQL server reachable (start one, then rerun; ECOS-F:2:3 AC29)")
	}
	_, report := runQueryChain(t, "postgres")
	assertQueryReport(t, "postgres", report)
}

// assertQueryReport measures the full after-restart verdict surface: every
// canonical request re-executes byte-identically and the measured class
// populations are unchanged.
func assertQueryReport(t *testing.T, provider string, report QueryReport) {
	t.Helper()
	if !report.Pass {
		t.Fatalf("query restart validation (%s) failed (%d): %+v", provider, report.Failed, report.Requests)
	}
	for _, v := range report.Requests {
		if !v.OutcomeExists {
			t.Fatalf("%s: request %s did not execute after restart: %+v", provider, v.Request, v)
		}
		if !v.ByteIdentical {
			t.Fatalf("%s: request %s re-execution diverged after restart: %+v", provider, v.Request, v)
		}
		if !v.PopulationsUnchanged {
			t.Fatalf("%s: request %s observed changed class populations after restart: %+v", provider, v.Request, v)
		}
	}
}

// TestQueryRestartEquivalenceMeasureReady (T-31 preparation): the
// per-provider reports carry digests, so the three-way cross-provider
// comparison (query-compare) is well-formed. The live three-way equivalence
// is measured by the certified OS-process chain; this test verifies the
// comparison surface rejects divergent digests and agrees on identical ones.
func TestCompareQueryReportsAgreement(t *testing.T) {
	a := QueryReport{Provider: "a", Digest: "digest-a", Requests: []QueryRequestVerification{{Request: "r1", Pass: true}}}
	b := QueryReport{Provider: "b", Digest: "digest-a", Requests: []QueryRequestVerification{{Request: "r1", Pass: true}}}
	c := QueryReport{Provider: "c", Digest: "digest-c", Requests: nil}

	cross, err := CompareQueryReports([]QueryReport{a, b})
	if err != nil {
		t.Fatalf("two-report comparison: %v", err)
	}
	if !cross.Pass || len(cross.Comparisons) != 1 || !cross.Comparisons[0].Agree {
		t.Fatalf("identical digests did not agree: %+v", cross)
	}

	cross, err = CompareQueryReports([]QueryReport{a, b, c})
	if err != nil {
		t.Fatalf("three-report comparison: %v", err)
	}
	if cross.Pass {
		t.Fatalf("divergent digests reported as equivalent: %+v", cross)
	}
	if len(cross.Comparisons) != 3 {
		t.Fatalf("pair comparisons mismatch: %d", len(cross.Comparisons))
	}

	if _, err := CompareQueryReports(nil); err == nil {
		t.Fatalf("empty comparison accepted")
	}
}
