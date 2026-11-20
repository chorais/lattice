// Restart enumeration validation tests (ECOS-F:6:1 T-12..T-15): the SD-1
// restart chain over the Read-Only Enumeration Contract surface. Each test
// persists the generated corpus in one phase and then reopens the durable
// storage in an independent EnumerateVerifyPhase — the same Terminate
// Process → Reopen Provider discipline as the certified record-surface
// machinery — and the three-way comparison measures provider equivalence
// over the enumeration surface. Postgres is never excluded: when the local
// maintenance DSN is unreachable the precondition is recorded by the skip,
// and the fresh CLI chain (cmd/restartcheck enumerate-verify) re-executes
// the postgres leg once R-1 is satisfied.
package restart

import (
	"testing"

	"github.com/chorais/lattice/internal/store/postgres"
)

// runEnumerationTwoPhase persists the generated corpus for a provider and
// then, as a distinct reopen step, runs the enumeration verify phase against
// the durable storage the persist phase left behind.
func runEnumerationTwoPhase(t *testing.T, provider string) (Manifest, EnumerationReport) {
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
	report, err := EnumerateVerifyPhase(m, base)
	if err != nil {
		t.Fatalf("enumerate-verify phase (%s): %v", provider, err)
	}
	return m, report
}

func assertEnumerationReport(t *testing.T, provider string, r EnumerationReport) {
	t.Helper()
	if !r.Pass {
		t.Fatalf("enumeration restart validation failed for %s (%d failures): %+v", provider, r.Failed, r)
	}
	if len(r.Classes) == 0 {
		t.Fatalf("enumeration restart report for %s contains no classes", provider)
	}
	if !r.AbsentProbePass {
		t.Fatalf("absent-class probe failed for %s", provider)
	}
	if r.Digest == "" {
		t.Fatalf("enumeration restart report for %s carries an empty digest", provider)
	}
	for _, cr := range r.Classes {
		if cr.Expected == 0 || cr.Enumerated != cr.Expected || !cr.CanonicalOrder || !cr.MatchesManifest {
			t.Fatalf("class report failure for %s/%s: %+v", provider, cr.Class, cr)
		}
	}
}

// T-12: filesystem enumeration survives a close/reopen boundary with
// identical canonical order and identical population.
func TestEnumerationRestartFilesystem(t *testing.T) {
	_, report := runEnumerationTwoPhase(t, "filesystem")
	assertEnumerationReport(t, "filesystem", report)
}

// T-13: sqlite enumeration survives a close/reopen boundary with identical
// canonical order and identical population.
func TestEnumerationRestartSQLite(t *testing.T) {
	_, report := runEnumerationTwoPhase(t, "sqlite")
	assertEnumerationReport(t, "sqlite", report)
}

// T-14: postgres enumeration survives a close/reopen boundary with identical
// canonical order and identical population.
func TestEnumerationRestartPostgres(t *testing.T) {
	base := postgres.BaseDSN()
	if !serverReachable(t, base) {
		t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s", postgres.BaseDSNEnv, base)
	}
	_, report := runEnumerationTwoPhase(t, "postgres")
	assertEnumerationReport(t, "postgres", report)
}

// T-15: three-way restart equivalence — identical class populations and
// identical enumeration digests across filesystem, sqlite and postgres after
// independent reopen. Divergence is a conformance breach, not a provider
// characteristic.
func TestCrossProviderEnumerationRestartEquivalence(t *testing.T) {
	_, fsReport := runEnumerationTwoPhase(t, "filesystem")
	_, sqliteReport := runEnumerationTwoPhase(t, "sqlite")
	reports := []EnumerationReport{fsReport, sqliteReport}

	base := postgres.BaseDSN()
	if serverReachable(t, base) {
		_, pgReport := runEnumerationTwoPhase(t, "postgres")
		reports = append(reports, pgReport)
	}

	cross, err := CompareEnumerationReports(reports)
	if err != nil {
		t.Fatalf("enumeration compare: %v", err)
	}
	if !cross.Pass {
		t.Fatalf("cross-provider enumeration restart equivalence failed: %+v", cross.Comparisons)
	}
	for _, c := range cross.Comparisons {
		if !c.Agree {
			t.Fatalf("pair %s/%s disagrees after restart: %s", c.A, c.B, c.Detail)
		}
	}
}
