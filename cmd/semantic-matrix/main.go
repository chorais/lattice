// Command semantic-matrix prints the deterministic invariant corpus
// classification produced by the ECOS-F:5:1 Layer-2 semantic engine
// (deliverable D-2, Invariant Execution Matrix).
//
// The output is a pure function of the Canonical Contract Register:
// reruns are byte-identical. No document evaluation is performed; this
// command renders the corpus-level disposition of every registered
// invariant, including the doctrine-bound acknowledgement set.
package main

import (
	"fmt"
	"os"

	"github.com/chorais/lattice/internal/semantic"
)

func main() {
	c, err := semantic.LoadCorpus()
	if err != nil {
		fmt.Fprintln(os.Stderr, "semantic-matrix:", err)
		os.Exit(1)
	}
	fmt.Print(c.Classification())
	s := c.Stats()
	fmt.Printf("#\n# stats: classes=%d implemented=%d determined=%d invariants=%d\n",
		s.Classes, s.Implemented, s.Determined, s.Invariants)
	fmt.Printf("# direct kinds: identity=%d references-never-embed=%d epistemic-key=%d minimum-refs=%d corpus-unique=%d (total %d)\n",
		s.Identity, s.RefNoEmbed, s.EpistemicKey, s.MinimumRefs, s.CorpusUnique, s.DirectEvaluated)
	fmt.Printf("# doctrine-bound=%d routed-field-obligations=%d\n", s.DoctrineBound, s.RoutedObligations)
}
