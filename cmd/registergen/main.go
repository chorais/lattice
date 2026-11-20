// Command registergen is the WP-04 regeneration CLI.
//
//	go run ./cmd/registergen         # generate all artefacts from the Register
//	go run ./cmd/registergen -verify # regeneration gate: regenerate and require an empty diff
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/chorais/lattice/internal/registergen"
)

func main() {
	verify := flag.Bool("verify", false, "verify the regeneration gate (regenerate and require an empty diff)")
	flag.Parse()

	if *verify {
		if err := registergen.Verify(); err != nil {
			fmt.Fprintln(os.Stderr, "REGENERATION GATE: FAIL")
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		fmt.Println("REGENERATION GATE: PASS (empty diff)")
		return
	}

	if err := registergen.Generate(); err != nil {
		fmt.Fprintln(os.Stderr, "GENERATION: FAIL")
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
	fmt.Println("GENERATION: OK")
}
