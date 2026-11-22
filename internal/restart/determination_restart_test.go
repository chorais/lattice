// Determination restart validation tests (ECOS-F:7:2 S-5): the in-process
// analogue of the determination restart chain. The certified OS-process
// chain is exercised through cmd/restartcheck (determination-persist →
// determination-verify, separate processes); these tests exercise the same
// phases in-process with a provider close/reopen between them.
//
// The chain runs after the record persist phase, exactly as the CLI chain
// does: the determination surface seeds its population, executes the
// canonical propose and determine requests, and the determination estate is
// then measured across a provider restart.
package restart

import (
	"testing"

	"github.com/chorais/lattice/internal/store/postgres"
)

// runDeterminationChain executes the determination restart chain for one
// provider: PersistPhase (corpus) → DeterminationPersistPhase → close →
// DeterminationVerifyPhase.
func runDeterminationChain(t *testing.T, provider string) (DeterminationManifest, DeterminationReport) {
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

	dm, err := DeterminationPersistPhase(m, base)
	if err != nil {
		t.Fatalf("determination persist phase (%s): %v", provider, err)
	}
	if len(dm.Executions) != 3 {
		t.Fatalf("determination persist phase (%s): %d canonical executions recorded, want 3", provider, len(dm.Executions))
	}

	report, err := DeterminationVerifyPhase(m, dm, base)
	if err != nil {
		t.Fatalf("determination verify phase (%s): %v", provider, err)
	}
	return dm, report
}

func TestDeterminationRestartFilesystem(t *testing.T) {
	_, report := runDeterminationChain(t, "filesystem")
	assertDeterminationReport(t, "filesystem", report)
}

func TestDeterminationRestartSqlite(t *testing.T) {
	_, report := runDeterminationChain(t, "sqlite")
	assertDeterminationReport(t, "sqlite", report)
}

func TestDeterminationRestartPostgres(t *testing.T) {
	base := postgres.BaseDSN()
	if !serverReachable(t, base) {
		t.Skip("no maintenance PostgreSQL server reachable (start one, then rerun; ECOS-F:2:3 AC29)")
	}
	_, report := runDeterminationChain(t, "postgres")
	assertDeterminationReport(t, "postgres", report)
}

// assertDeterminationReport measures the full after-restart verdict surface:
// every canonical execution persists, collides fail-closed and reproduces
// deterministically; both measured populations match the expected counts.
func assertDeterminationReport(t *testing.T, provider string, report DeterminationReport) {
	t.Helper()
	if !report.Pass {
		t.Fatalf("determination restart validation (%s) failed (%d): %+v", provider, report.Failed, report.Executions)
	}
	for _, v := range report.Executions {
		if !v.ExistsAfterRestart || !v.Retrieved || !v.SHA256Match || !v.ContractValid {
			t.Fatalf("%s: execution %s did not survive the restart byte-identical and valid: %+v",
				provider, v.Request, v)
		}
		if !v.CollisionFailClosed {
			t.Fatalf("%s: execution %s re-execution after restart did not collide fail-closed", provider, v.Request)
		}
		if !v.ReproductionMatch {
			t.Fatalf("%s: execution %s reproduction diverged after restart: %+v", provider, v.Request, v)
		}
	}
	if report.CandidatesEnumerated != report.CandidatesExpected {
		t.Fatalf("%s: candidate enumeration mismatch after restart: %d vs expected %d",
			provider, report.CandidatesEnumerated, report.CandidatesExpected)
	}
	if report.GovernanceEnumerated != report.GovernanceExpected {
		t.Fatalf("%s: governance-record enumeration mismatch after restart: %d vs expected %d",
			provider, report.GovernanceEnumerated, report.GovernanceExpected)
	}
}

// TestDeterminationRestartEquivalenceMeasureReady: the per-provider reports
// carry digests, so the three-way cross-provider comparison
// (determination-compare) is well-formed. The live three-way equivalence is
// measured by the certified OS-process chain; this test verifies the
// comparison surface rejects divergent digests and agrees on identical ones.
func TestCompareDeterminationReportsAgreement(t *testing.T) {
	a := DeterminationReport{Provider: "a", Digest: "digest-a",
		Executions: []DeterminationExecutionVerification{{Kind: "propose", Request: "r1", Pass: true}}}
	b := DeterminationReport{Provider: "b", Digest: "digest-a",
		Executions: []DeterminationExecutionVerification{{Kind: "propose", Request: "r1", Pass: true}}}
	c := DeterminationReport{Provider: "c", Digest: "digest-c"}

	cross, err := CompareDeterminationReports([]DeterminationReport{a, b})
	if err != nil {
		t.Fatalf("two-report comparison: %v", err)
	}
	if !cross.Pass || len(cross.Comparisons) != 1 || !cross.Comparisons[0].Agree {
		t.Fatalf("identical digests did not agree: %+v", cross)
	}

	cross, err = CompareDeterminationReports([]DeterminationReport{a, b, c})
	if err != nil {
		t.Fatalf("three-report comparison: %v", err)
	}
	if cross.Pass {
		t.Fatalf("divergent digests reported as equivalent: %+v", cross)
	}
	if len(cross.Comparisons) != 3 {
		t.Fatalf("pair comparisons mismatch: %d", len(cross.Comparisons))
	}

	if _, err := CompareDeterminationReports(nil); err == nil {
		t.Fatalf("empty comparison accepted")
	}
}
