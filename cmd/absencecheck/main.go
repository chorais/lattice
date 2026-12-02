// Command absencecheck is the ECOS-F:13:2 structural-absence observability
// CLI (GAP-1/HR-1): the machine-checkable proof that the realised estate
// carries no construct of the planes excluded from Lattice 1.0 (ADR-0150
// LD-3.1: Federation, Cross-Estate Collaboration, Cross-Boundary Exchange).
//
//	go run ./cmd/absencecheck           # execute the absence gate against the repository estate
//	go run ./cmd/absencecheck -report docs/certification/f-13-2-absence-report.yaml
//	                                    # ... and write the machine-readable report
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/chorais/lattice/internal/absence"

	"gopkg.in/yaml.v3"
)

func main() {
	reportPath := flag.String("report", "", "write the machine-readable absence report to this path")
	flag.Parse()

	// This file lives at cmd/absencecheck/main.go; the repository root is
	// three directories up.
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		fmt.Fprintln(os.Stderr, "ABSENCE: FAIL (cannot resolve repository root)")
		os.Exit(2)
	}
	repoRoot := filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))

	report, err := absence.Run(absence.DefaultConfig(repoRoot))
	if err != nil {
		fmt.Fprintln(os.Stderr, "ABSENCE: FAIL (execution error)")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}

	verdict := func(c absence.Check) string {
		if c.Pass {
			return "PASS"
		}
		return "FAIL"
	}

	fmt.Printf("STEMS: %v — identifiers only, never comments or prose\n", report.Stems)
	fmt.Printf("ESTATE: %d register classes, %d Go files scanned\n", report.ClassesScanned, report.FilesScanned)
	fmt.Println("CHECKS:")
	for _, c := range report.Checks {
		fmt.Printf("  %-12s %-42s %s\n", c.ID, c.Name, verdict(c))
		if !c.Pass && c.Detail != "" {
			fmt.Printf("    detail: %s\n", c.Detail)
		}
	}

	if *reportPath != "" {
		data, err := yaml.Marshal(report)
		if err != nil {
			fmt.Fprintln(os.Stderr, "ABSENCE: FAIL (report marshal)")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(2)
		}
		if err := os.MkdirAll(filepath.Dir(*reportPath), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "ABSENCE: FAIL (report directory)")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(2)
		}
		if err := os.WriteFile(*reportPath, data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "ABSENCE: FAIL (report write)")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(2)
		}
		fmt.Printf("REPORT: written to %s\n", *reportPath)
	}

	if report.Pass {
		fmt.Println("ABSENCE: PASS")
	} else {
		fmt.Println("ABSENCE: FAIL")
		os.Exit(1)
	}
}
