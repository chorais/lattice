// Command fidelitycheck is the ECOS-F:13:2 C-12 fidelity contract CLI
// (GAP-5/HR-5): the machine-checkable proof that claim records in the
// realised estate satisfy the C-12 implementation-grade fidelity contract
// (docs/fidelity/c12-fidelity-contract.md) — evidence-path resolution,
// provenance presence where declared, no trust carriage, closed walk scope.
//
//	go run ./cmd/fidelitycheck -store <provider-root>
//	    # execute the fidelity walk against the estate at <provider-root>
//	go run ./cmd/fidelitycheck -store <provider-root> -report fidelity-report.yaml
//	    # ... and write the machine-readable report
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chorais/lattice/internal/fidelity"

	"gopkg.in/yaml.v3"
)

func main() {
	storeRoot := flag.String("store", "", "provider root of the estate to verify (required)")
	reportPath := flag.String("report", "", "write the machine-readable fidelity report to this path")
	flag.Parse()

	if strings.TrimSpace(*storeRoot) == "" {
		fmt.Fprintln(os.Stderr, "FIDELITY: FAIL (-store is required)")
		os.Exit(2)
	}

	report, err := fidelity.Run(fidelity.Config{StoreRoot: *storeRoot})
	if err != nil {
		fmt.Fprintln(os.Stderr, "FIDELITY: FAIL (execution error)")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(2)
	}

	verdict := func(c fidelity.Check) string {
		if c.Pass {
			return "PASS"
		}
		return "FAIL"
	}

	fmt.Printf("ESTATE: %d classes walked, %d records walked, %d references checked\n",
		report.ClassesWalked, report.RecordsWalked, report.ReferencesChecked)
	fmt.Printf("INFORMATIONAL: %d designation references (FID-2, not existence-checked), %d trust carriage surfaces scanned\n",
		report.DesignationRefs, report.TrustSurfacesScanned)
	fmt.Println("CHECKS:")
	for _, c := range report.Checks {
		fmt.Printf("  %-32s %-46s %s\n", c.ID, c.Name, verdict(c))
		if !c.Pass && c.Detail != "" {
			fmt.Printf("    detail: %s\n", c.Detail)
		}
	}

	if *reportPath != "" {
		data, err := yaml.Marshal(report)
		if err != nil {
			fmt.Fprintln(os.Stderr, "FIDELITY: FAIL (report marshal)")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(2)
		}
		if err := os.MkdirAll(filepath.Dir(*reportPath), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "FIDELITY: FAIL (report directory)")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(2)
		}
		if err := os.WriteFile(*reportPath, data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "FIDELITY: FAIL (report write)")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(2)
		}
		fmt.Printf("REPORT: written to %s\n", *reportPath)
	}

	if report.Pass {
		fmt.Println("FIDELITY: PASS")
	} else {
		fmt.Println("FIDELITY: FAIL")
		os.Exit(1)
	}
}
