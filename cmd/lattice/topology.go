package main

// The topology subcommand realises the F14-2-D5 Topology CLI Surface
// (ECOS-F:14:2 WS-14-B): human-operable inspection of the derived topology
// state over the certified single-estate posture (ADR-0145 DT-6, N-5).
// The topology is DERIVED from register authority and the realised estate;
// nothing here invents structure. Every subcommand is fail-closed.
//
//	lattice topology list     -provider P -location L
//	lattice topology show     -provider P -location L
//	lattice topology validate -provider P -location L
//	lattice topology graph    -provider P -location L
//	lattice topology verify   -provider P -location L

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/topology"
)

// topologyCommand dispatches the topology subcommand family.
func topologyCommand(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "TOPOLOGY: FAIL (usage) — topology requires an operation (list|show|validate|graph|verify)")
		return 2
	}
	op, rest := args[0], args[1:]

	fs := flag.NewFlagSet("topology "+op, flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "filesystem", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	if err := fs.Parse(rest); err != nil {
		return 2
	}

	rt, err := invocation.Open(invocation.ProviderSpec{Name: *provider, Location: *location})
	if err != nil {
		fmt.Fprintf(stderr, "TOPOLOGY: FAIL (open %s): %v\n", op, err)
		return 1
	}
	defer rt.Close()

	state, err := topology.Derive(rt.Store())
	if err != nil {
		fmt.Fprintf(stderr, "TOPOLOGY: FAIL (derive %s): %v\n", op, err)
		return 1
	}

	switch op {
	case "list":
		return topologyList(state, stdout, stderr)
	case "show":
		return topologyShow(state, stdout)
	case "validate":
		return topologyValidate(state, stdout, stderr)
	case "graph":
		fmt.Fprint(stdout, state.Graph())
		return 0
	case "verify":
		return topologyVerify(state, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "TOPOLOGY: FAIL (usage) — unknown topology operation %q\n", op)
		return 2
	}
}

// topologyList discloses the derived boundaries and locator-plane scopes.
func topologyList(state *topology.State, stdout, stderr io.Writer) int {
	for _, b := range state.Boundaries {
		fmt.Fprintf(stdout, "BOUNDARY %-12s %-15s %3d classes, %d records (%d active)\n",
			b.ID, b.Kind, len(b.Classes), b.Records, b.Active)
	}
	for _, sc := range state.Scopes {
		fmt.Fprintf(stdout, "SCOPE    %-12s plane=%s %s\n", sc.Name, sc.Plane, sc.Address)
	}
	fmt.Fprintf(stdout, "TOPOLOGY: LISTED %d boundaries, %d locator-plane scopes (single authority domain %q, DT-6)\n",
		len(state.Boundaries), len(state.Scopes), topology.CoreDesignation)
	return 0
}

// topologyShow discloses the full derived state.
func topologyShow(state *topology.State, stdout io.Writer) int {
	fmt.Fprintf(stdout, "TOPOLOGY: SHOW (derived over register revision %d)\n", state.RegisterRevision)
	fmt.Fprintf(stdout, "  DOMAIN %s — the single authority domain (DT-6); the designation is a presentation handle and confers nothing (E-2 Q2)\n", state.Domain.Designation)
	fmt.Fprintf(stdout, "  DECLARED CLASSES: %d\n", state.Domain.Classes)
	for _, b := range state.Boundaries {
		fmt.Fprintf(stdout, "  BOUNDARY %s (%s): %d classes, %d records, %d active\n", b.ID, b.Kind, len(b.Classes), b.Records, b.Active)
	}
	for _, c := range state.Containments {
		fmt.Fprintf(stdout, "  CONTAINS %s within %s\n", c.Inner, c.Outer)
	}
	fmt.Fprintf(stdout, "  SUB-LATTICE POSTURE (TD-7R/SL-1): locator plane only — organisation and visibility; never authority, never a node\n")
	for _, sc := range state.Scopes {
		fmt.Fprintf(stdout, "    %s\n", sc.Address)
	}
	if len(state.SeparationFindings) > 0 {
		for _, f := range state.SeparationFindings {
			fmt.Fprintf(stdout, "  SEPARATION FINDING: %s\n", f)
		}
	}
	return 0
}

// topologyValidate validates the derived state; non-conformance exits 1.
func topologyValidate(state *topology.State, stdout, stderr io.Writer) int {
	report := state.Validate()
	for _, check := range report.Checks {
		mark := "PASS"
		if !check.Pass {
			mark = "FAIL"
		}
		fmt.Fprintf(stdout, "TOPOLOGY: VALIDATE %s — %s: %s\n", mark, check.Name, check.Detail)
	}
	if !report.Conformant {
		fmt.Fprintln(stderr, "TOPOLOGY: FAIL (validate) — the derived topology state is non-conformant")
		return 1
	}
	fmt.Fprintf(stdout, "TOPOLOGY: VALIDATE CONFORMANT (%d checks)\n", len(report.Checks))
	return 0
}

// topologyVerify runs the node test over the single-authority-domain
// demonstration plus the topology validation.
func topologyVerify(state *topology.State, stdout, stderr io.Writer) int {
	report := state.Validate()
	for _, check := range report.Checks {
		mark := "PASS"
		if !check.Pass {
			mark = "FAIL"
		}
		fmt.Fprintf(stdout, "TOPOLOGY: VERIFY %s — %s: %s\n", mark, check.Name, check.Detail)
	}
	verdict := topology.EvaluateNodeTest(state, topology.CoreCandidate())
	fmt.Fprint(stdout, indent(topology.RenderVerdict(verdict), "  "))
	if !report.Conformant {
		fmt.Fprintln(stderr, "TOPOLOGY: FAIL (verify) — topology validation is non-conformant")
		return 1
	}
	if !verdict.Qualifies {
		fmt.Fprintln(stderr, "TOPOLOGY: FAIL (verify) — the single-authority-domain node test did not qualify")
		return 1
	}
	fmt.Fprintln(stdout, "TOPOLOGY: VERIFY PASS (node test qualified; topology conformant)")
	return 0
}

// indent prefixes every line of s with prefix.
func indent(s, prefix string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, line := range lines {
		lines[i] = prefix + line
	}
	return strings.Join(lines, "\n") + "\n"
}
