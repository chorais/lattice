package certify

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"gopkg.in/yaml.v3"
)

// testRepoRoot resolves the repository root from this test file's location
// (internal/certify/certify_test.go → three directories up).
func testRepoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot resolve repository root")
	}
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}

// copyFixtureCorpus copies the generated fixture corpus (and its index) into
// a scratch directory so breach tests can doctor copies without touching the
// contract corpus on disk (WP-04 Negative Fixture Principle).
// countIndexEntries counts the fixture entries recorded in the generated
// fixture index (index_gen.yaml).
func countIndexEntries(indexPath string) (int, error) {
	data, err := os.ReadFile(indexPath)
	if err != nil {
		return 0, err
	}
	var entries []struct {
		File string `yaml:"file"`
	}
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return 0, err
	}
	return len(entries), nil
}

func copyFixtureCorpus(t *testing.T, repoRoot string) (corpusDir string, indexPath string) {
	t.Helper()
	src := filepath.Join(repoRoot, "tests", "fixtures", "generated")
	corpusDir = t.TempDir()
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatalf("read fixture corpus: %v", err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatalf("read %s: %v", e.Name(), err)
		}
		if err := os.WriteFile(filepath.Join(corpusDir, e.Name()), data, 0o644); err != nil {
			t.Fatalf("copy %s: %v", e.Name(), err)
		}
	}
	return corpusDir, filepath.Join(corpusDir, "index_gen.yaml")
}

// TestCertificationMatrixPasses executes the full certification matrix against
// the real repository corpus and requires every surface to certify (WP-07
// D-1..D-9 positive path).
func TestCertificationMatrixPasses(t *testing.T) {
	report, err := Run(DefaultConfig(testRepoRoot(t)))
	if err != nil {
		t.Fatalf("harness execution error: %v", err)
	}

	if !report.Pass {
		t.Fatalf("certification failed: index=%v path=%v linkage=%v regen=%v taxonomy=%v drift=%v",
			report.IndexCheck, report.PathCertification, report.RegisterLinkage,
			report.RegenerationCheck, report.ErrorTaxonomy, report.DriftCheck)
	}

	// The expected revision follows the Register header (register.yaml);
	// it was bumped 1 → 2 by ECOS-F:3:2 (register amendment record D-4),
	// so the test asserts the live register revision rather than a frozen
	// constant.
	wantRev, _, err := loadRegister(DefaultConfig(testRepoRoot(t)))
	if err != nil {
		t.Fatalf("load live register revision: %v", err)
	}
	if report.RegisterRevision != wantRev {
		t.Errorf("RegisterRevision = %d, want %d", report.RegisterRevision, wantRev)
	}
	// The index-entry population follows the generated fixture index; it grows
	// as cohorts are realised (ECOS-F:4:1), so the test asserts against the
	// live index rather than a frozen count.
	wantEntries, err := countIndexEntries(filepath.Join(testRepoRoot(t), "tests", "fixtures", "generated", "index_gen.yaml"))
	if err != nil {
		t.Fatalf("count index entries: %v", err)
	}
	if report.IndexEntries != wantEntries {
		t.Errorf("IndexEntries = %d, want %d", report.IndexEntries, wantEntries)
	}
	if len(report.Fixtures) != report.IndexEntries {
		t.Errorf("fixture matrix covers %d of %d index entries", len(report.Fixtures), report.IndexEntries)
	}

	declared := false
	for _, c := range report.RegisterClasses {
		if c == "FA-ASSERTION" {
			declared = true
		}
	}
	if !declared {
		t.Errorf("FA-ASSERTION not declared in Register classes: %v", report.RegisterClasses)
	}

	for name, check := range map[string]Check{
		"index":        report.IndexCheck,
		"path":         report.PathCertification,
		"linkage":      report.RegisterLinkage,
		"regeneration": report.RegenerationCheck,
		"taxonomy":     report.ErrorTaxonomy,
		"drift":        report.DriftCheck,
	} {
		if !check.Pass {
			t.Errorf("%s check failed: %s", name, check.Detail)
		}
	}
	for _, f := range report.Fixtures {
		if !f.Pass {
			t.Errorf("fixture %s failed certification: %s", f.File, f.Detail)
		}
	}
}

// TestCertificationDetectsValidatorBreach doctors a copy of the positive
// fixture with an unknown field and requires the harness to detect the
// breach: the validator must reject what the index expects to be accepted,
// and the report must fail (WP-07 breach-detection discipline; ADR-0140 Y-5).
func TestCertificationDetectsValidatorBreach(t *testing.T) {
	repoRoot := testRepoRoot(t)
	corpusDir, indexPath := copyFixtureCorpus(t, repoRoot)

	positive := filepath.Join(corpusDir, "assertion-positive-full.yaml")
	doc, err := os.ReadFile(positive)
	if err != nil {
		t.Fatalf("read positive fixture copy: %v", err)
	}
	if err := os.WriteFile(positive, doctorUnknownField(doc), 0o644); err != nil {
		t.Fatalf("doctor positive fixture copy: %v", err)
	}

	cfg := DefaultConfig(repoRoot)
	cfg.FixturesDir = corpusDir
	cfg.IndexPath = indexPath

	report, err := Run(cfg)
	if err != nil {
		t.Fatalf("harness execution error: %v", err)
	}
	if report.Pass {
		t.Fatal("harness certified a doctored corpus: breach not detected")
	}

	var breached *FixtureResult
	for i := range report.Fixtures {
		if report.Fixtures[i].File == "assertion-positive-full.yaml" {
			breached = &report.Fixtures[i]
		}
	}
	if breached == nil {
		t.Fatal("positive fixture absent from fixture matrix")
	}
	if breached.ValidatorOutcome != outcomeRejected {
		t.Errorf("validator outcome = %q, want rejected", breached.ValidatorOutcome)
	}
	if breached.ValidatorRule != "E-UNKNOWN-FIELD" {
		t.Errorf("validator rule = %q, want E-UNKNOWN-FIELD", breached.ValidatorRule)
	}
}

// TestCertificationDetectsOrphanFixture adds an unlisted fixture copy to the
// corpus and requires the index surface to detect the orphan (WP-07 A-1/A-9:
// the generated corpus is exactly the Register's corpus — nothing more).
func TestCertificationDetectsOrphanFixture(t *testing.T) {
	repoRoot := testRepoRoot(t)
	corpusDir, indexPath := copyFixtureCorpus(t, repoRoot)

	orphan, err := os.ReadFile(filepath.Join(corpusDir, "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture copy: %v", err)
	}
	orphanPath := filepath.Join(corpusDir, "orphan-fixture.yaml")
	if err := os.WriteFile(orphanPath, orphan, 0o644); err != nil {
		t.Fatalf("write orphan fixture copy: %v", err)
	}

	cfg := DefaultConfig(repoRoot)
	cfg.FixturesDir = corpusDir
	cfg.IndexPath = indexPath

	report, err := Run(cfg)
	if err != nil {
		t.Fatalf("harness execution error: %v", err)
	}
	if report.Pass {
		t.Fatal("harness certified a corpus containing an orphan fixture")
	}
	if report.IndexCheck.Pass {
		t.Fatalf("index check passed despite orphan fixture: %s", report.IndexCheck.Detail)
	}
}
