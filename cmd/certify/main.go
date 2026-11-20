// Command certify is the WP-07 contract-validation certification CLI.
//
//	go run ./cmd/certify           # execute the certification matrix against the repository corpus
//	go run ./cmd/certify -report docs/certification/wp-07-certification-report.yaml
//	                               # ... and write the machine-readable certification report
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/chorais/lattice/internal/certify"

	"gopkg.in/yaml.v3"
)

func main() {
	reportPath := flag.String("report", "", "write the machine-readable certification report to this path")
	flag.Parse()

	// This file lives at cmd/certify/main.go; the repository root is three
	// directories up.
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Fprintln(os.Stderr, "HARNESS: FAIL (cannot resolve repository root)")
		os.Exit(2)
	}
	repoRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))

	report, err := certify.Run(certify.DefaultConfig(repoRoot))
	if err != nil {
		fmt.Fprintln(os.Stderr, "HARNESS: FAIL (execution error)")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}

	printReport(report)

	if *reportPath != "" {
		data, err := yaml.Marshal(report)
		if err != nil {
			fmt.Fprintln(os.Stderr, "HARNESS: FAIL (report marshal)")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(2)
		}
		if err := os.MkdirAll(filepath.Dir(*reportPath), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "HARNESS: FAIL (report directory)")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(2)
		}
		if err := os.WriteFile(*reportPath, data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "HARNESS: FAIL (report write)")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(2)
		}
		fmt.Printf("REPORT: written to %s\n", *reportPath)
	}

	if !report.Pass {
		os.Exit(1)
	}
}

func printReport(r certify.Report) {
	verdict := func(c certify.Check) string {
		if c.Pass {
			return "PASS"
		}
		return "FAIL"
	}

	fmt.Printf("REGISTER: revision %d, classes %v\n", r.RegisterRevision, r.RegisterClasses)
	fmt.Printf("REGISTER LINKAGE: %s — %s\n", verdict(r.RegisterLinkage), r.RegisterLinkage.Detail)
	fmt.Printf("INDEX: %d entries — %s — %s\n", r.IndexEntries, verdict(r.IndexCheck), r.IndexCheck.Detail)
	fmt.Printf("REGENERATION: %s — %s\n", verdict(r.RegenerationCheck), r.RegenerationCheck.Detail)
	fmt.Printf("ERROR TAXONOMY: %s — %s\n", verdict(r.ErrorTaxonomy), r.ErrorTaxonomy.Detail)
	fmt.Printf("PATH: %s — %s\n", verdict(r.PathCertification), r.PathCertification.Detail)
	fmt.Printf("DRIFT: %s — %s\n", verdict(r.DriftCheck), r.DriftCheck.Detail)

	fmt.Println("FIXTURES:")
	for _, f := range r.Fixtures {
		v := "FAIL"
		if f.Pass {
			v = "PASS"
		}
		fmt.Printf("  %-42s expected=%-8s validator=%-8s provider=%-9s %s\n",
			f.File, f.Expected, f.ValidatorOutcome, f.ProviderOutcome, v)
		if !f.Pass && f.Detail != "" {
			fmt.Printf("    detail: %s\n", f.Detail)
		}
	}

	if r.Pass {
		fmt.Println("CERTIFICATION: PASS")
	} else {
		fmt.Println("CERTIFICATION: FAIL")
	}
}
