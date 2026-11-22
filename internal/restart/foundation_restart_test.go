// Foundation restart validation tests (ECOS-F:7:3 S-5, SD-1 extension): the
// in-process analogue of the foundation restart chain. The certified
// OS-process chain is exercised through cmd/restartcheck (foundation-persist
// → foundation-verify, separate processes); these tests exercise the same
// phases in-process with a provider close/reopen between them.
//
// The chain runs after the determination chain, exactly as the CLI chain
// does: the foundation surface consumes the determination population (it
// seeds nothing), executes the canonical foundation requests, and the
// foundation estate is then measured across a provider restart.
package restart

import (
	"testing"

	"github.com/chorais/lattice/internal/store/postgres"
)

// runFoundationChain executes the foundation restart chain for one
// provider: PersistPhase (corpus) → DeterminationPersistPhase →
// DeterminationVerifyPhase → FoundationPersistPhase → close →
// FoundationVerifyPhase. The determination phases precede the foundation
// phases because the foundation population is the determination
// population — see the foundation.go package comment.
func runFoundationChain(t *testing.T, provider string) (FoundationManifest, FoundationReport) {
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
	if _, err := DeterminationVerifyPhase(m, dm, base); err != nil {
		t.Fatalf("determination verify phase (%s): %v", provider, err)
	}

	fm, err := FoundationPersistPhase(m, base)
	if err != nil {
		t.Fatalf("foundation persist phase (%s): %v", provider, err)
	}
	if len(fm.Executions) != 2 {
		t.Fatalf("foundation persist phase (%s): %d canonical executions recorded, want 2", provider, len(fm.Executions))
	}

	report, err := FoundationVerifyPhase(m, fm, base)
	if err != nil {
		t.Fatalf("foundation verify phase (%s): %v", provider, err)
	}
	return fm, report
}

func TestFoundationRestartFilesystem(t *testing.T) {
	fm, report := runFoundationChain(t, "filesystem")
	assertFoundationReport(t, "filesystem", report)
	assertFoundationLinkage(t, "filesystem", fm)
}

func TestFoundationRestartSqlite(t *testing.T) {
	fm, report := runFoundationChain(t, "sqlite")
	assertFoundationReport(t, "sqlite", report)
	assertFoundationLinkage(t, "sqlite", fm)
}

func TestFoundationRestartPostgres(t *testing.T) {
	base := postgres.BaseDSN()
	if !serverReachable(t, base) {
		t.Skip("no maintenance PostgreSQL server reachable (start one, then rerun; ECOS-F:2:3 AC29)")
	}
	fm, report := runFoundationChain(t, "postgres")
	assertFoundationReport(t, "postgres", report)
	assertFoundationLinkage(t, "postgres", fm)
}

// assertFoundationReport measures the full after-restart verdict surface:
// every canonical execution persists, collides fail-closed and reproduces
// deterministically; the FD population matches the expected count.
func assertFoundationReport(t *testing.T, provider string, report FoundationReport) {
	t.Helper()
	if !report.Pass {
		t.Fatalf("foundation restart validation (%s) failed (%d): %+v", provider, report.Failed, report.Executions)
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
	if report.FDEnumerated != report.FDExpected {
		t.Fatalf("%s: FD enumeration mismatch after restart: %d vs expected %d",
			provider, report.FDEnumerated, report.FDExpected)
	}
}

// assertFoundationLinkage verifies the deterministic governance-linkage
// posture of the canonical executions: the det-001 execution links two
// governance records (the canonical determination plus the
// determination-verify reproduction determination over the same proposal)
// and the det-002 execution links none — identical on every provider.
func assertFoundationLinkage(t *testing.T, provider string, fm FoundationManifest) {
	t.Helper()
	for _, e := range fm.Executions {
		if e.Linkage == nil {
			t.Fatalf("%s: execution %s recorded no linkage evidence", provider, e.Request)
		}
		want := 0
		if e.TargetID == "ff-evolution-candidate-det-001" {
			want = 2
		}
		if e.Linkage.Determinations != want {
			t.Fatalf("%s: execution %s linked %d governance records, want %d: %+v",
				provider, e.Request, e.Linkage.Determinations, want, e.Linkage)
		}
	}
}

// TestFoundationRestartEquivalenceMeasureReady: the per-provider reports
// carry digests, so the three-way cross-provider comparison
// (foundation-compare) is well-formed. The live three-way equivalence is
// measured by the certified OS-process chain; this test verifies the
// comparison surface rejects divergent digests and agrees on identical ones.
func TestCompareFoundationReportsAgreement(t *testing.T) {
	a := FoundationReport{Provider: "a", Digest: "digest-a",
		Executions: []FoundationExecutionVerification{{Request: "r1", Pass: true}}}
	b := FoundationReport{Provider: "b", Digest: "digest-a",
		Executions: []FoundationExecutionVerification{{Request: "r1", Pass: true}}}
	c := FoundationReport{Provider: "c", Digest: "digest-c"}

	cross, err := CompareFoundationReports([]FoundationReport{a, b})
	if err != nil {
		t.Fatalf("two-report comparison: %v", err)
	}
	if !cross.Pass || len(cross.Comparisons) != 1 || !cross.Comparisons[0].Agree {
		t.Fatalf("identical digests did not agree: %+v", cross)
	}

	cross, err = CompareFoundationReports([]FoundationReport{a, b, c})
	if err != nil {
		t.Fatalf("three-report comparison: %v", err)
	}
	if cross.Pass {
		t.Fatalf("divergent digests reported as equivalent: %+v", cross)
	}
	if len(cross.Comparisons) != 3 {
		t.Fatalf("pair comparisons mismatch: %d", len(cross.Comparisons))
	}

	if _, err := CompareFoundationReports(nil); err == nil {
		t.Fatalf("empty comparison accepted")
	}
}
