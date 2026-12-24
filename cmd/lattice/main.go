// Command lattice is the INV-1 entry point of the Scoped Runtime Invocation
// Surface (ECOS-F:6, chartered in ECOS-F:6:0 D-4, substrate in ECOS-F:6:1).
//
// ECOS-F:6:2 realises the discovery (B-8) behaviour over the invocation and
// enumeration foundations: the discovery subcommand hosts the B-8 executor
// and executes discovery requests through real runtime pathways. ECOS-F:6:3
// realises the query (B-9) behaviour the same way: the query subcommand
// hosts the B-9 executor and executes IA-04 query documents through real
// runtime pathways. The enumerate and capabilities subcommands exercise
// realised, read-only provider surfaces:
//
//	lattice enumerate -provider filesystem -location /tmp/root -class FA-ASSERTION
//	lattice capabilities -provider sqlite -location /tmp/root
//	lattice discovery -provider filesystem -location /tmp/root -file request.yaml
//	lattice query -provider filesystem -location /tmp/root -file query.yaml
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/assessment"
	"github.com/chorais/lattice/internal/determination"
	"github.com/chorais/lattice/internal/discovery"
	"github.com/chorais/lattice/internal/evolution"
	"github.com/chorais/lattice/internal/fabric"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/profile"
	"github.com/chorais/lattice/internal/query"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run executes one lattice command and returns the process exit code.
// Errors are fail-closed: realised surfaces print contracted degradations,
// unrealised behaviours print NOT REALISED, and unknown usage exits 2.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return usage(stderr)
	}
	// CLI/CI-1.2: the global --profile selection flag is extracted before
	// dispatch. Without it, every command runs exactly as before (no
	// implicit default profile); with it, resolution is required and fails
	// closed before any command executes (CK-19..CK-21, CK-24).
	rest, profileName, code := extractProfileSelection(args)
	if code != 0 {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — --profile requires exactly one value and may appear at most once")
		return code
	}
	if profileName != "" {
		if err := resolveProfileSelection(profileName); err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
			return 1
		}
	}
	args = rest
	switch args[0] {
	case "discovery", "assess", "propose", "determine", "foundation":
		return behaviourCommand(args[0], args[1:], stdout, stderr)
	case "query":
		// Object-query fast path (AC-CLI-14, E2E-4): an address argument
		// (scheme://id or scheme:id) resolves through the certified engine.
		// The B-9 executor form (-file / -payload) is unchanged.
		if len(args) > 1 && !strings.HasPrefix(args[1], "-") && strings.Contains(args[1], ":") {
			return objectQueryCommand(args[1:], stdout, stderr)
		}
		return behaviourCommand(args[0], args[1:], stdout, stderr)
	case "enumerate":
		return enumerateCommand(args[1:], stdout, stderr)
	case "registry":
		return registryCommand(args[1:], stdout, stderr)
	case "topology":
		return topologyCommand(args[1:], stdout, stderr)
	case "address":
		return addressCommand(args[1:], stdout, stderr)
	case "node":
		return nodeCommand(args[1:], stdout, stderr)
	case "persist":
		return persistCommand(args[1:], stdout, stderr)
	case "provider":
		return providerCommand(args[1:], stdout, stderr)
	case "understand":
		return runUnderstand(args[1:], stdout, stderr)
	case "assertion", "perspective", "lens", "engram":
		return lifecycleCommand(args[0], args[1:], stdout, stderr)
	case "discover":
		return discoverCommand(args[1:], stdout, stderr)
	case "pathfinder":
		return runPathfinder(args[1:], stdout, stderr)
	case "synthesis":
		return runSynthesis(args[1:], stdout, stderr)
	case "synaptic":
		return runSynaptic(args[1:], stdout, stderr)
	case "lookup":
		return lookupCommand(args[1:], stdout, stderr)
	case "trace", "verify", "inspect", "explain":
		return operatorAddressCommand(args[0], args[1:], stdout, stderr)
	case "validate":
		return validateCommand(args[1:], stdout, stderr)
	case "audit":
		return auditCommand(args[1:], stdout, stderr)
	case "diagnostics":
		return diagnosticsCommand(args[1:], stdout, stderr)
	case "doctor":
		return doctorCommand(args[1:], stdout, stderr)
	case "status":
		return statusCommand(args[1:], stdout, stderr)
	case "export":
		return exportCommand(args[1:], stdout, stderr)
	case "import":
		return importCommand(args[1:], stdout, stderr)
	case "fabric":
		return fabricCommand(args[1:], stdout, stderr)
	case "capabilities":
		return capabilitiesCommand(args[1:], stdout, stderr)
	case "profile":
		return profileCommand(args[1:], stdout, stderr)
	case "service":
		// F18-3 CLI/CI-2: the protected, credential-bearing service surface.
		// It requires the explicit --profile selection (CLI-T02) and is
		// dispatched with the profile name resolved above.
		return serviceCommand(profileName, args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "LATTICE: FAIL (usage) — unknown command %q\n", args[0])
		return usage(stderr)
	}
}

// behaviourCommand opens the invocation runtime and dispatches a behavioural
// kind. The discovery kind hosts the B-8 executor (ECOS-F:6:2); the query
// kind hosts the B-9 executor (ECOS-F:6:3); the assess kind hosts the B-11
// assessment executor (ECOS-F:7:1); the propose and determine kinds host
// the B-11 determination executors (ECOS-F:7:2); the foundation kind hosts
// the re-evaluation foundation executor (ECOS-F:7:3). Any other behavioural kind
// degrades explicitly through ErrNotRealised — the fail-closed posture the
// substrate is contracted to preserve for unrealised behaviour.
func behaviourCommand(kind string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(kind, flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "filesystem", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	payload := fs.String("payload", "", "optional literal request payload")
	file := fs.String("file", "", "optional path to a request payload document")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rt, err := invocation.Open(invocation.ProviderSpec{Name: *provider, Location: *location})
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (open %s): %v\n", kind, err)
		return 1
	}
	defer rt.Close()
	switch kind {
	case "discovery":
		ex, err := discovery.NewExecutor()
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (discovery executor): %v\n", err)
			return 1
		}
		rt.Register(ex)
	case "query":
		ex, err := query.NewExecutor()
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (query executor): %v\n", err)
			return 1
		}
		rt.Register(ex)
	case "assess":
		ex, err := assessment.NewExecutor()
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (assess executor): %v\n", err)
			return 1
		}
		rt.Register(ex)
	case "propose":
		ex, err := determination.NewProposeExecutor()
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (propose executor): %v\n", err)
			return 1
		}
		rt.Register(ex)
	case "determine":
		ex, err := determination.NewDetermineExecutor()
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (determine executor): %v\n", err)
			return 1
		}
		rt.Register(ex)
	case "foundation":
		ex, err := evolution.NewFoundationExecutor()
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (foundation executor): %v\n", err)
			return 1
		}
		rt.Register(ex)
	}
	req := invocation.Request{Kind: invocation.Kind(kind)}
	switch {
	case *file != "" && *payload != "":
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — -payload and -file are mutually exclusive")
		return 2
	case *file != "":
		data, err := os.ReadFile(*file)
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (read %s): %v\n", *file, err)
			return 1
		}
		req.Payload = data
	case *payload != "":
		req.Payload = []byte(*payload)
	}
	resp, err := rt.Dispatch(req)
	if errors.Is(err, invocation.ErrNotRealised) {
		fmt.Fprintf(stderr, "LATTICE: NOT REALISED — %s is chartered (ECOS-F:6) but not yet implemented; no behaviour is synthesised\n", kind)
		return 1
	}
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (dispatch %s): %v\n", kind, err)
		return 1
	}
	fmt.Fprintf(stdout, "LATTICE: %s\n%s\n", resp.Kind, resp.Payload)
	return 0
}

// enumerateCommand exercises the realised read-only enumeration surface.
func enumerateCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("enumerate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "filesystem", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	class := fs.String("class", "", "contract class to enumerate (required)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *class == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — enumerate requires -class")
		return 2
	}
	rt, err := invocation.Open(invocation.ProviderSpec{Name: *provider, Location: *location})
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (open enumerate): %v\n", err)
		return 1
	}
	defer rt.Close()
	refs, err := rt.Store().Enumerate(*class)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (enumerate %s): %v\n", *class, err)
		return 1
	}
	for _, r := range refs {
		fmt.Fprintln(stdout, r.String())
	}
	fmt.Fprintf(stdout, "ENUMERATION: %d records\n", len(refs))
	return 0
}

// persistCommand exercises the realised record-persistence surface (Store.
// Persist, IA-01): the document — from -file or -payload — is validated
// against the generated contract layer and, only if conformant, atomically
// persisted. Validation failure, envelope/identity extraction failure and
// duplicate identity are ET-1 fail closed (exit 1); nothing is synthesised
// (ALPHA-DEMO:2 Priority 4: the proven persistence path becomes CLI-reachable).
func persistCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("persist", flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "filesystem", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	payload := fs.String("payload", "", "literal lattice document (YAML)")
	file := fs.String("file", "", "path to a lattice document (YAML)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	var document []byte
	switch {
	case *file != "" && *payload != "":
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — -payload and -file are mutually exclusive")
		return 2
	case *file != "":
		data, err := os.ReadFile(*file)
		if err != nil {
			fmt.Fprintf(stderr, "LATTICE: FAIL (read %s): %v\n", *file, err)
			return 1
		}
		document = data
	case *payload != "":
		document = []byte(*payload)
	default:
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — persist requires -payload or -file")
		return 2
	}
	rt, err := invocation.Open(invocation.ProviderSpec{Name: *provider, Location: *location})
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (open persist): %v\n", err)
		return 1
	}
	defer rt.Close()
	ref, err := rt.Store().Persist(document)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (persist): %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "PERSISTED: %s\n", ref.String())
	return 0
}

// fabricCommand renders the persisted knowledge fabric as a deterministic
// DOT graph over real store surfaces (ALPHA-DEMO:2 AD2-WP4): enumeration,
// revalidating retrieval and the canonical RecordReference encoding, with a
// fail-closed governance overlay (denied retrievals, unresolved references,
// admission-gate legend). Optional -class filters the rendered classes.
func fabricCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("fabric", flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "filesystem", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	classes := &repeatedFlag{}
	fs.Var(classes, "class", "contract class to render (repeatable; default: all known classes)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rt, err := invocation.Open(invocation.ProviderSpec{Name: *provider, Location: *location})
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (open fabric): %v\n", err)
		return 1
	}
	defer rt.Close()
	g, err := fabric.Build(rt.Store(), classes.values)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (fabric): %v\n", err)
		return 1
	}
	fmt.Fprint(stdout, g.DOT())
	return 0
}

// repeatedFlag collects repeated occurrences of one flag.
type repeatedFlag struct{ values []string }

func (r *repeatedFlag) String() string { return strings.Join(r.values, ",") }
func (r *repeatedFlag) Set(v string) error {
	r.values = append(r.values, v)
	return nil
}

// capabilitiesCommand prints the declared capability surface of one provider.
func capabilitiesCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("capabilities", flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "filesystem", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	rt, err := invocation.Open(invocation.ProviderSpec{Name: *provider, Location: *location})
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (open capabilities): %v\n", err)
		return 1
	}
	defer rt.Close()
	caps := rt.Store().Capabilities()
	fmt.Fprintf(stdout, "PROVIDER: %s\n", *provider)
	fmt.Fprintf(stdout, "  supports_enumeration: %t\n", caps.SupportsEnumeration)
	fmt.Fprintf(stdout, "  supports_transactions: %t\n", caps.SupportsTransactions)
	fmt.Fprintf(stdout, "  supports_optimistic_concurrency: %t\n", caps.SupportsOptimisticConcurrency)
	return 0
}

// extractProfileSelection extracts the global --profile selection flag
// (both -profile and --profile spellings, with a following value or an =
// value). Only explicit flag tokens are recognised: the bare word
// "profile" is the management subcommand and is never treated as a
// selection. The flag may appear at most once and must carry a non-empty
// value; any violation is a usage-class error (exit 2).
func extractProfileSelection(args []string) (rest []string, name string, code int) {
	rest = make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var value string
		switch {
		case arg == "--profile" || arg == "-profile":
			if i+1 >= len(args) {
				return nil, "", 2
			}
			value = args[i+1]
			i++
		case strings.HasPrefix(arg, "--profile="):
			value = strings.TrimPrefix(arg, "--profile=")
		case strings.HasPrefix(arg, "-profile="):
			value = strings.TrimPrefix(arg, "-profile=")
		default:
			rest = append(rest, arg)
			continue
		}
		if name != "" || strings.TrimSpace(value) == "" {
			return nil, "", 2
		}
		name = value
	}
	return rest, name, 0
}

// resolveProfileSelection resolves the selected profile through the real
// F18-1 Authenticate path against the profile root resolved from the
// process working directory. The process clock is the declared instant:
// there is no clock-override environment variable and no bypass (TM-02,
// NEG-07). A resolution failure stops the command before any behaviour
// executes (CK-21, CK-24).
func resolveProfileSelection(name string) error {
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	r, err := profile.ResolveRoot(cwd)
	if err != nil {
		return err
	}
	_, err = r.Resolve(name, time.Now())
	return err
}

func usage(stderr io.Writer) int {
	fmt.Fprintln(stderr, `LATTICE: FAIL (usage)
usage:
  lattice discovery  -provider P -location L [-payload TEXT | -file PATH]   (B-8, ECOS-F:6:2)
  lattice query      -provider P -location L [-payload TEXT | -file PATH]   (B-9, ECOS-F:6:3)
  lattice assess     -provider P -location L [-payload TEXT | -file PATH]   (B-11, ECOS-F:7:1)
  lattice propose    -provider P -location L [-payload TEXT | -file PATH]   (B-11, ECOS-F:7:2)
  lattice determine  -provider P -location L [-payload TEXT | -file PATH]   (B-11, ECOS-F:7:2)
  lattice foundation -provider P -location L [-payload TEXT | -file PATH]   (re-evaluation foundation, ECOS-F:7:3)
  lattice enumerate  -provider P -location L -class CLASS
  lattice registry   -provider P -location L OPERATION [...]                     (registry surface, ECOS-F:14:1)
  lattice topology   -provider P -location L OPERATION                          (topology surface, ECOS-F:14:2)
  lattice address    -provider P -location L OPERATION                          (addressing surface, ECOS-F:14:2)
  lattice node       -provider P -location L OPERATION                          (node-test surface, ECOS-F:14:2)
  lattice persist    -provider P -location L [-payload TEXT | -file PATH]
  lattice understand -location L -perspective ID -question Q -evidence IDS -confidence VALUES [-lenses IDS]   (understanding execution surface, RL1-O1)
  lattice provider   list|use|show|verify [...]                                      (provider configuration estate, ECOS-F:14:3)
  lattice assertion|perspective|lens|engram create|show|query|list|update|retire|verify|export|import [...]   (object lifecycle, ECOS-F:14:3)
  lattice export     <scheme://id> --out PATH                                        (top-level export, ADDENDUM-05)
	  lattice import     <scheme> PATH                                                   (top-level import, ADDENDUM-05)
	  lattice discover   [-class C]... [-collection C]... [-id ID]                       (DM-1 chain operator, BL-X-6)
	  lattice pathfinder discover|traverse|explore|collections|relationships|explain|differential [...]   (pathfinder discovery-stewardship surface, PF-G-1..G-9)
	  lattice synthesis run -location L -perspective ID -question Q -evidence IDS -confidence VALUES [-lenses IDS]   (synthesis understanding-stewardship surface, IMPLEMENTATION-03)
	  lattice synthesis tension -location L [-witness]   (understanding tension advisory disclosure, UT-5)
	  lattice synaptic relate|contradictions|relationship-explain|relationship-trace [...]   (synaptic relationship-stewardship surface, IMPLEMENTATION-05)
	  lattice lookup     [PATTERN] [-class C] [-scheme S]                                (address lookup operator, BL-X-6)
	  lattice trace      <scheme://id | scheme:id>                                       (resolution trace operator, BL-X-6)
	  lattice verify     <scheme://id | scheme:id>                                       (address verification operator, BL-X-7)
	  lattice validate   [-provider P -location L --config F]                            (topology validation operator, BL-X-7)
	  lattice audit      [-provider P -location L --config F]                            (fidelity walk operator, BL-X-7)
	  lattice diagnostics                                                                (fidelity + topology + census, BL-X-7)
	  lattice doctor                                                                     (operator health check, BL-X-8)
	  lattice inspect    <scheme://id | scheme:id>                                       (object inspection operator, BL-X-8)
	  lattice status                                                                     (provider posture and estate census, BL-X-8)
	  lattice explain    <scheme://id | scheme:id>                                       (resolution explanation and legend, BL-X-8)
  lattice query      <scheme://id | scheme:id> [-trace]                              (object query; -file/-payload remains the B-9 executor)
  lattice fabric     -provider P -location L [-class CLASS]...            (DOT fabric visualisation, ALPHA-DEMO:2)
  lattice capabilities -provider P -location L
  lattice profile   list|create|show|delete|revoke|rotate [...]             (local profile estate, CLI/CI-1)
  lattice service   call -endpoint URL [-mode M] [-delegation ID]            (P5-R service surface, F18-3; requires --profile)
  lattice --profile NAME COMMAND                                            (explicit profile selection, CLI/CI-1)`)
	return 2
}
