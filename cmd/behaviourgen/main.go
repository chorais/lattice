// Command behaviourgen is the ECOS-F:5:1 behavioural-corpus regeneration
// CLI (mechanical generator; ECOS-F:5:0 D-5 strategy).
//
//	go run ./cmd/behaviourgen         # generate the behavioural corpus
//	go run ./cmd/behaviourgen -verify # corpus gate: regenerate and require an empty diff, 0 orphans
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/chorais/lattice/internal/behaviourgen"
)

func main() {
	verify := flag.Bool("verify", false, "verify the behavioural corpus gate (regenerate and require an empty diff)")
	flag.Parse()

	if *verify {
		if err := behaviourgen.Verify(); err != nil {
			fmt.Fprintln(os.Stderr, "BEHAVIOURAL CORPUS GATE: FAIL")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		fmt.Println("BEHAVIOURAL CORPUS GATE: PASS (empty diff, 0 orphans)")
		return
	}

	if err := behaviourgen.Write(); err != nil {
		fmt.Fprintln(os.Stderr, "GENERATION: FAIL")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	fmt.Println("GENERATION: OK")
}
