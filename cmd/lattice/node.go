package main

// The node subcommand realises the F14-2-D4 node-test CLI surface
// (ECOS-F:14:2 WS-14-B): human-operable node inspection, addressing and
// the executable node test (N-2).
//
// Authority discipline (ADR-0145 DT-2, DT-6): node admission and
// retirement are AUTHORITY ACTS. This surface neither admits nor retires
// nodes: create and remove are fail-closed refusals that leave the real
// state untouched. Node-test candidates are EVALUATED, never persisted —
// evaluation is stateless and repeatable, and persisting test records
// would require a record-model amendment (RM-12/CR-8), which is outside
// the commissioned scope.
//
//	lattice node list    -provider P -location L
//	lattice node show    -provider P -location L -id core
//	lattice node address -provider P -location L -id core
//	lattice node verify  -provider P -location L [-id core | -payload TEXT | -file PATH]
//	lattice node create  ...   (fail-closed authority-boundary refusal)
//	lattice node remove  ...   (fail-closed authority-boundary refusal)

import (
	"flag"
	"fmt"
	"io"

	"gopkg.in/yaml.v3"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/topology"
)

// nodeCommand dispatches the node subcommand family.
func nodeCommand(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "NODE: FAIL (usage) — node requires an operation (list|show|address|verify|create|remove)")
		return 2
	}
	op, rest := args[0], args[1:]

	fs := flag.NewFlagSet("node "+op, flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "filesystem", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	id := fs.String("id", "", "node identity (core)")
	payload := fs.String("payload", "", "literal node-test candidate document (YAML)")
	file := fs.String("file", "", "path to a node-test candidate document (YAML)")
	if err := fs.Parse(rest); err != nil {
		return 2
	}

	switch op {
	case "create":
		return nodeRefusal("create", stderr)
	case "remove":
		return nodeRefusal("remove", stderr)
	}

	rt, err := invocation.Open(invocation.ProviderSpec{Name: *provider, Location: *location})
	if err != nil {
		fmt.Fprintf(stderr, "NODE: FAIL (open %s): %v\n", op, err)
		return 1
	}
	defer rt.Close()

	state, err := topology.Derive(rt.Store())
	if err != nil {
		fmt.Fprintf(stderr, "NODE: FAIL (derive %s): %v\n", op, err)
		return 1
	}

	switch op {
	case "list":
		fmt.Fprintf(stdout, "NODE %s — the single authority domain (DT-6 reduction: exactly one node is realisable)\n", state.Domain.Designation)
		fmt.Fprintf(stdout, "NODE: LISTED 1 node (node admission and retirement are authority acts, DT-2; this surface neither admits nor retires nodes)\n")
		return 0

	case "show":
		if *id == "" {
			fmt.Fprintln(stderr, "NODE: FAIL (usage) — node show requires -id")
			return 2
		}
		return nodeShow(state, *id, stdout, stderr)

	case "address":
		if *id == "" {
			fmt.Fprintln(stderr, "NODE: FAIL (usage) — node address requires -id")
			return 2
		}
		if *id != topology.CoreDesignation {
			fmt.Fprintf(stderr, "NODE: FAIL (address) — node %q does not exist: the lattice is a single authority domain (DT-6)\n", *id)
			return 1
		}
		fmt.Fprintf(stdout, "NODE: ADDRESS %s\n", *id)
		fmt.Fprintf(stdout, "  locator: lattice://%s/domain\n", topology.CoreDesignation)
		fmt.Fprintf(stdout, "  node:    lattice://%s/node/%s\n", topology.CoreDesignation, topology.CoreDesignation)
		fmt.Fprintln(stdout, "  disclosure: these are declared implementation renderings (AM-6), locator-plane; addressing never confers authority (AM-7)")
		return 0

	case "verify":
		return nodeVerify(state, *id, *payload, *file, stdout, stderr)

	default:
		fmt.Fprintf(stderr, "NODE: FAIL (usage) — unknown node operation %q\n", op)
		return 2
	}
}

// nodeRefusal refuses node admission/retirement fail-closed. The real
// state is never touched: the refusal happens before any provider open.
func nodeRefusal(op string, stderr io.Writer) int {
	fmt.Fprintf(stderr, "NODE: FAIL (authority-boundary) — node %s is an authority act (ADR-0145 DT-2); no CLI surface may admit or retire a node, and none did: the real state is untouched\n", op)
	fmt.Fprintf(stderr, "NODE: refusal recorded as condition, never record; route node admission to Authority\n")
	return 1
}

// nodeShow discloses one derived node.
func nodeShow(state *topology.State, id string, stdout, stderr io.Writer) int {
	if id != topology.CoreDesignation {
		fmt.Fprintf(stderr, "NODE: FAIL (show) — node %q does not exist: the lattice is a single authority domain (DT-6); node admission is an authority act (DT-2)\n", id)
		return 1
	}
	verdict := topology.EvaluateNodeTest(state, topology.CoreCandidate())
	fmt.Fprintf(stdout, "NODE: SHOW %s\n", id)
	fmt.Fprintf(stdout, "  role: single authority domain (DT-6)\n")
	fmt.Fprintf(stdout, "  designation confers nothing (E-2 Q2: naming is presentation, not authority)\n")
	fmt.Fprintf(stdout, "  register revision: %d, declared classes: %d\n", state.Domain.RegisterRevision, state.Domain.Classes)
	fmt.Fprint(stdout, indent(topology.RenderVerdict(verdict), "  "))
	if !verdict.Qualifies {
		fmt.Fprintln(stderr, "NODE: FAIL (show) — the node test did not qualify")
		return 1
	}
	return 0
}

// candidateDocument is the node-test candidate document shape.
type candidateDocument struct {
	Name     string   `yaml:"name"`
	Basis    []string `yaml:"basis"`
	Surfaces []string `yaml:"surfaces"`
}

// nodeVerify evaluates a node-test candidate. With -id core the
// single-authority-domain demonstration is evaluated; with -payload or
// -file a declared candidate document is evaluated. Candidates are
// evaluated, never persisted.
func nodeVerify(state *topology.State, id, payload, file string, stdout, stderr io.Writer) int {
	candidate := topology.Candidate{}
	switch {
	case id != "" && (payload != "" || file != ""):
		fmt.Fprintln(stderr, "NODE: FAIL (usage) — -id and -payload/-file are mutually exclusive")
		return 2
	case payload != "" && file != "":
		fmt.Fprintln(stderr, "NODE: FAIL (usage) — -payload and -file are mutually exclusive")
		return 2
	case id != "":
		if id != topology.CoreDesignation {
			fmt.Fprintf(stderr, "NODE: FAIL (verify) — node %q does not exist: the lattice is a single authority domain (DT-6)\n", id)
			return 1
		}
		candidate = topology.CoreCandidate()
	case payload != "" || file != "":
		document, code := documentArg(payload, file, stderr)
		if code != 0 {
			if code == 2 {
				fmt.Fprintln(stderr, "NODE: FAIL (usage) — node verify requires -id, -payload or -file")
				return 2
			}
			return 1
		}
		var doc candidateDocument
		if err := yaml.Unmarshal(document, &doc); err != nil {
			fmt.Fprintf(stderr, "NODE: FAIL (verify parse): %v\n", err)
			return 1
		}
		basis := doc.Basis
		if len(basis) == 0 {
			basis = doc.Surfaces
		}
		candidate = topology.Candidate{Name: doc.Name, Surfaces: basis}
	default:
		candidate = topology.CoreCandidate()
	}

	verdict := topology.EvaluateNodeTest(state, candidate)
	fmt.Fprint(stdout, topology.RenderVerdict(verdict))
	if !verdict.Qualifies {
		fmt.Fprintf(stderr, "NODE: FAIL (verify) — candidate %q does not qualify as a node of the lattice\n", candidate.Name)
		return 1
	}
	fmt.Fprintln(stdout, "NODE: VERIFY QUALIFIED (candidates are evaluated, never persisted)")
	return 0
}
