// Command conformance is the ECOS-F:2 provider conformance harness CLI
// (ECOS-F:2:1). It executes the full generated fixture corpus against one
// persistence provider through the store.Store seam and reports per-fixture
// verdicts, error classes and rule identities, measured against the
// generated index as the sole expectation source (E2-R1).
//
//	go run ./cmd/conformance                        # filesystem baseline (ECOS-F:1 certified)
//	go run ./cmd/conformance -provider filesystem   # explicit
//	go run ./cmd/conformance -provider sqlite       # ECOS-F:2:2 certified provider
//	go run ./cmd/conformance -provider postgres     # ECOS-F:2:3 certified provider
//	go run ./cmd/conformance -provider sqlite -against filesystem          # E2-R1 equivalence vs baseline
//	go run ./cmd/conformance -provider postgres -against filesystem,sqlite # E2-R1 equivalence vs both baselines
//	go run ./cmd/conformance -report results.yaml   # ... and write the machine-readable RunResult
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/chorais/lattice/internal/harness"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"

	"gopkg.in/yaml.v3"
)

// openerFor resolves the registered provider name to its Opener. The
// filesystem provider is the ECOS-F:1 certified baseline; sqlite is the
// ECOS-F:2:2 portability implementation; postgres is the ECOS-F:2:3
// portability implementation.
func openerFor(provider string) (harness.Opener, error) {
	switch provider {
	case "filesystem":
		return openFilesystem, nil
	case "sqlite":
		return openSqlite, nil
	case "postgres":
		return openPostgres, nil
	default:
		return nil, fmt.Errorf("unknown provider %q (registered: filesystem, sqlite, postgres)", provider)
	}
}

// postgres certification-database lifecycle tracking. The harness Opener
// seam receives a scratch root it may ignore, and RunCorpus never closes the
// returned store, so each postgres run provisions a provider-owned ephemeral
// certification database whose name is recorded here for disposal once the
// run completes (ECOS-F:2:3 Technical Environment Note: provider-owned,
// reproducible, disposable, non-authoritative).
var (
	pgBaseDSN     = postgres.BaseDSN()
	pgProvisioned []string
)

// openPostgres adapts postgres.ProvisionEphemeral to the harness Opener
// seam: each run receives a fresh, uniquely named certification database on
// the maintenance server (pgBaseDSN). Database names are recorded in
// pgProvisioned; dropProvisionedPG disposes them after the run.
func openPostgres(root string) (store.Store, error) {
	p, name, err := postgres.ProvisionEphemeral(pgBaseDSN)
	if err != nil {
		return nil, err
	}
	pgProvisioned = append(pgProvisioned, name)
	return p, nil
}

// dropProvisionedPG disposes every certification database provisioned during
// this invocation. Disposal failures are reported but never mask run results.
func dropProvisionedPG() {
	for _, name := range pgProvisioned {
		if err := postgres.DropDatabase(pgBaseDSN, name); err != nil {
			fmt.Fprintf(os.Stderr, "WARNING: drop certification database %s: %v\n", name, err)
		}
	}
}

// openFilesystem adapts fs.Open — which returns the concrete provider — to
// the harness Opener seam.
func openFilesystem(root string) (store.Store, error) {
	p, err := fs.Open(root)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// openSqlite adapts sqlite.Open — which returns the concrete provider — to
// the harness Opener seam (ECOS-F:2:2 R-5).
func openSqlite(root string) (store.Store, error) {
	p, err := sqlite.Open(root)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func main() {
	provider := flag.String("provider", "filesystem", "persistence provider to exercise (filesystem, sqlite, postgres)")
	against := flag.String("against", "", "run an E2-R1 equivalence comparison of -provider against this certified baseline provider or comma-separated list of baseline providers (e.g. filesystem or filesystem,sqlite) and report agreement instead of a single RunResult")
	reportPath := flag.String("report", "", "write the machine-readable RunResult (or EquivalenceReport / CrossProviderReport with -against) to this path")
	flag.Parse()
	defer dropProvisionedPG()

	// This file lives at cmd/conformance/main.go; the repository root is
	// three directories up.
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Fprintln(os.Stderr, "CONFORMANCE: FAIL (cannot resolve repository root)")
		os.Exit(2)
	}
	repoRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))

	open, err := openerFor(*provider)
	if err != nil {
		fmt.Fprintln(os.Stderr, "CONFORMANCE: FAIL (provider resolution)")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}

	corpus := harness.Corpus{
		FixturesDir: filepath.Join(repoRoot, "tests", "fixtures", "generated"),
		IndexPath:   filepath.Join(repoRoot, "tests", "fixtures", "generated", "index_gen.yaml"),
	}

	run, err := harness.RunCorpus(corpus, *provider, open)
	if err != nil {
		fmt.Fprintln(os.Stderr, "CONFORMANCE: FAIL (execution error)")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}

	// Equivalence mode (E2-R1): compare the measured provider against one
	// certified baseline provider, or against every provider in a
	// comma-separated list of certified baselines, over the same corpus.
	if *against != "" {
		baselines := parseBaselines(*against)
		if len(baselines) == 0 {
			fmt.Fprintln(os.Stderr, "CONFORMANCE: FAIL (baseline resolution)")
			fmt.Fprintln(os.Stderr, "no baseline providers named")
			os.Exit(2)
		}
		var eq harness.EquivalenceReport
		cross := harness.CrossProviderReport{Subject: *provider}
		for _, baseline := range baselines {
			baselineOpen, err := openerFor(baseline)
			if err != nil {
				fmt.Fprintln(os.Stderr, "CONFORMANCE: FAIL (baseline resolution)")
				fmt.Fprintln(os.Stderr, err.Error())
				os.Exit(2)
			}
			baselineRun, err := harness.RunCorpus(corpus, baseline, baselineOpen)
			if err != nil {
				fmt.Fprintln(os.Stderr, "CONFORMANCE: FAIL (baseline execution error)")
				fmt.Fprintln(os.Stderr, err.Error())
				os.Exit(2)
			}
			eq = harness.Compare(baselineRun, run)
			printRun(baselineRun)
			cross.Comparisons = append(cross.Comparisons, eq)
		}
		printRun(run)
		if len(baselines) == 1 {
			fmt.Println(eq.String())
		} else {
			fmt.Println(cross.String())
		}
		if *reportPath != "" {
			if len(baselines) == 1 {
				writeReport(*reportPath, eq, "CONFORMANCE: FAIL (report marshal)")
			} else {
				writeReport(*reportPath, cross, "CONFORMANCE: FAIL (report marshal)")
			}
		}
		if len(baselines) == 1 {
			if !eq.Pass() {
				os.Exit(1)
			}
		} else if !cross.Pass() {
			os.Exit(1)
		}
		return
	}

	printRun(run)

	if *reportPath != "" {
		writeReport(*reportPath, run, "CONFORMANCE: FAIL (report marshal)")
	}

	if !run.Pass {
		os.Exit(1)
	}
}

// writeReport marshals v to YAML and writes it to path, exiting on failure.
func writeReport(path string, v any, marshalFail string) {
	data, err := yaml.Marshal(v)
	if err != nil {
		fmt.Fprintln(os.Stderr, marshalFail)
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "CONFORMANCE: FAIL (report directory)")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "CONFORMANCE: FAIL (report write)")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}
	fmt.Printf("REPORT: written to %s\n", path)
}

// parseBaselines splits a comma-separated -against value into baseline
// provider names, trimming whitespace and dropping empty entries.
func parseBaselines(against string) []string {
	var names []string
	for _, part := range strings.Split(against, ",") {
		if name := strings.TrimSpace(part); name != "" {
			names = append(names, name)
		}
	}
	return names
}

func printRun(r harness.RunResult) {
	fmt.Printf("PROVIDER: %s\n", r.Provider)
	fmt.Println("FIXTURES:")
	for _, f := range r.Results {
		v := "FAIL"
		if f.Pass {
			v = "PASS"
		}
		fmt.Printf("  %-42s expected=%-8s validator=%-8s provider=%-9s class=%-4s rule=%-24s %s\n",
			f.File, f.Expected, f.Validator.Verdict, f.Provider.Verdict, f.Provider.Class, f.Provider.Rule, v)
		if !f.Pass && f.Detail != "" {
			fmt.Printf("    detail: %s\n", f.Detail)
		}
	}
	fmt.Printf("SUMMARY: total=%d positive_accepted=%d negative_rejected=%d failed=%d\n",
		r.Total, r.Accepted, r.Rejected, r.Failed)
	if r.Pass {
		fmt.Println("CONFORMANCE: PASS")
	} else {
		fmt.Println("CONFORMANCE: FAIL")
	}
}
