// Discovery restart validation tests (ECOS-F:6:2 T-21..T-23): the in-process
// analogue of the discovery restart chain. The certified OS-process chain is
// exercised through cmd/restartcheck (discovery-persist → discovery-verify,
// separate processes); these tests exercise the same phases in-process with
// a provider close/reopen between them.
//
// The chain runs after the record persist phase, exactly as the CLI chain
// does: the discovery surface executes over the persisted 42-positive
// corpus, and the discovery estate is then measured across a provider
// restart.
package restart

import (
	"testing"

	"github.com/chorais/lattice/internal/store/postgres"
)

// runDiscoveryChain executes the discovery restart chain for one provider:
// PersistPhase (corpus) → DiscoveryPersistPhase → close → DiscoveryVerifyPhase.
func runDiscoveryChain(t *testing.T, provider string) (DiscoveryManifest, DiscoveryReport) {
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

	dm, err := DiscoveryPersistPhase(m, base)
	if err != nil {
		t.Fatalf("discovery persist phase (%s): %v", provider, err)
	}
	if len(dm.Requests) != 3 {
		t.Fatalf("discovery persist phase (%s): %d canonical requests recorded, want 3", provider, len(dm.Requests))
	}

	report, err := DiscoveryVerifyPhase(m, dm, base)
	if err != nil {
		t.Fatalf("discovery verify phase (%s): %v", provider, err)
	}
	return dm, report
}

func TestDiscoveryRestartFilesystem(t *testing.T) {
	_, report := runDiscoveryChain(t, "filesystem")
	assertDiscoveryReport(t, "filesystem", report)
}

func TestDiscoveryRestartSqlite(t *testing.T) {
	_, report := runDiscoveryChain(t, "sqlite")
	assertDiscoveryReport(t, "sqlite", report)
}

func TestDiscoveryRestartPostgres(t *testing.T) {
	base := postgres.BaseDSN()
	if !serverReachable(t, base) {
		t.Skip("no maintenance PostgreSQL server reachable (start one, then rerun; ECOS-F:2:3 AC29)")
	}
	_, report := runDiscoveryChain(t, "postgres")
	assertDiscoveryReport(t, "postgres", report)
}

// assertDiscoveryReport measures the full after-restart verdict surface:
// every canonical request persists, collides fail-closed and reproduces
// deterministically; the discovery-record enumeration matches the expected
// population.
func assertDiscoveryReport(t *testing.T, provider string, report DiscoveryReport) {
	t.Helper()
	if !report.Pass {
		t.Fatalf("discovery restart validation (%s) failed (%d): %+v", provider, report.Failed, report.Requests)
	}
	for _, v := range report.Requests {
		if !v.ExistsAfterRestart || !v.Retrieved || !v.SHA256Match || !v.ContractValid {
			t.Fatalf("%s: request %s did not survive the restart byte-identical and valid: %+v",
				provider, v.Request, v)
		}
		if !v.CollisionFailClosed {
			t.Fatalf("%s: request %s re-execution after restart did not collide fail-closed", provider, v.Request)
		}
		if !v.ReproductionMatch {
			t.Fatalf("%s: request %s reproduction diverged after restart: %+v", provider, v.Request, v)
		}
	}
	if report.DiscoveryRecordsEnumerated != report.DiscoveryRecordsExpected {
		t.Fatalf("%s: discovery-record enumeration mismatch after restart: %d vs expected %d",
			provider, report.DiscoveryRecordsEnumerated, report.DiscoveryRecordsExpected)
	}
}

// TestDiscoveryRestartEquivalenceMeasureReady (T-24 preparation): the
// per-provider reports carry digests, so the three-way cross-provider
// comparison (discovery-compare) is well-formed. The live three-way
// equivalence is measured by the certified OS-process chain; this test
// verifies the comparison surface rejects divergent digests and agrees on
// identical ones.
func TestCompareDiscoveryReportsAgreement(t *testing.T) {
	a := DiscoveryReport{Provider: "a", Digest: "digest-a", Requests: []DiscoveryRequestVerification{{Request: "r1", Pass: true}}}
	b := DiscoveryReport{Provider: "b", Digest: "digest-a", Requests: []DiscoveryRequestVerification{{Request: "r1", Pass: true}}}
	c := DiscoveryReport{Provider: "c", Digest: "digest-c", Requests: nil}

	cross, err := CompareDiscoveryReports([]DiscoveryReport{a, b})
	if err != nil {
		t.Fatalf("two-report comparison: %v", err)
	}
	if !cross.Pass || len(cross.Comparisons) != 1 || !cross.Comparisons[0].Agree {
		t.Fatalf("identical digests did not agree: %+v", cross)
	}

	cross, err = CompareDiscoveryReports([]DiscoveryReport{a, b, c})
	if err != nil {
		t.Fatalf("three-report comparison: %v", err)
	}
	if cross.Pass {
		t.Fatalf("divergent digests reported as equivalent: %+v", cross)
	}
	if len(cross.Comparisons) != 3 {
		t.Fatalf("pair comparisons mismatch: %d", len(cross.Comparisons))
	}

	if _, err := CompareDiscoveryReports(nil); err == nil {
		t.Fatalf("empty comparison accepted")
	}
}
