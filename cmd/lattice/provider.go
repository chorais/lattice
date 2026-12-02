package main

// The provider subcommand realises the F14-3B-D1 provider selection and
// configuration estate and the F14-3-D6 provider configuration surface
// (ECOS-F:14:3 WS-14-C, ADDENDUM-01 provider independence requirement):
//
//	lattice provider list                     declared providers + active selection
//	lattice provider use <name> [-location L] write the operator configuration
//	lattice provider show                     disclose the effective resolution
//	lattice provider verify                   open, probe and close a provider
//
// Provider switching is configuration only (AC-CLI-8, AC-B3-7): no
// implementation modification is ever required. Resolution order is
// declared in internal/operator (flags > environment > config file >
// defaults); the config file default is .lattice/config.yaml.

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/store"
)

// providerCommand dispatches the provider subcommand family.
func providerCommand(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "PROVIDER: FAIL (usage) — provider requires an operation (list|use|show|verify)")
		return 2
	}
	op := args[0]
	pflags, ppos := partitionFlags(args[1:], nil)

	fs := flag.NewFlagSet("provider "+op, flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	config := fs.String("config", operator.DefaultConfigPath, "operator configuration file")
	if err := fs.Parse(append(pflags, ppos...)); err != nil {
		return 2
	}

	switch op {
	case "list":
		cfg, err := operator.ResolveConfig(*provider, *location, *config)
		if err != nil {
			fmt.Fprintf(stderr, "PROVIDER: FAIL (resolve): %v\n", err)
			return 1
		}
		for _, p := range operator.DeclaredProviders {
			marker := " "
			if p == cfg.Provider {
				marker = "*"
			}
			fmt.Fprintf(stdout, "%s %s\n", marker, p)
		}
		fmt.Fprintf(stdout, "PROVIDER: LISTED %d declared providers (active: %s; config: %s)\n",
			len(operator.DeclaredProviders), cfg.Provider, *config)
		return 0

	case "use":
		if fs.NArg() != 1 {
			fmt.Fprintln(stderr, "PROVIDER: FAIL (usage) — provider use requires exactly one provider name")
			return 2
		}
		name := fs.Arg(0)
		if !operator.ProviderDeclared(name) {
			fmt.Fprintf(stderr, "PROVIDER: FAIL (declared): provider %q is not declared (declared: filesystem, sqlite, postgres)\n", name)
			return 1
		}
		cfg, err := operator.ResolveConfig(name, *location, *config)
		if err != nil {
			fmt.Fprintf(stderr, "PROVIDER: FAIL (resolve): %v\n", err)
			return 1
		}
		if err := operator.SaveConfigFile(*config, cfg); err != nil {
			fmt.Fprintf(stderr, "PROVIDER: FAIL (write): %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "PROVIDER: USED %s (location %q; written to %s)\n", cfg.Provider, cfg.Location, *config)
		return 0

	case "show":
		cfg, err := operator.ResolveConfig(*provider, *location, *config)
		if err != nil {
			fmt.Fprintf(stderr, "PROVIDER: FAIL (resolve): %v\n", err)
			return 1
		}
		file, err := operator.LoadConfigFile(*config)
		if err != nil {
			fmt.Fprintf(stderr, "PROVIDER: FAIL (read): %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "PROVIDER: SHOW provider=%s location=%q\n", cfg.Provider, cfg.Location)
		fmt.Fprintf(stdout, "PROVIDER: SHOW config-file=%s (provider=%q location=%q)\n", *config, file.Provider, file.Location)
		fmt.Fprintf(stdout, "PROVIDER: SHOW env=%s=%q %s=%q\n", operator.EnvProvider, envOr(operator.EnvProvider), operator.EnvLocation, envOr(operator.EnvLocation))
		return 0

	case "verify":
		cfg, err := operator.ResolveConfig(*provider, *location, *config)
		if err != nil {
			fmt.Fprintf(stderr, "PROVIDER: FAIL (resolve): %v\n", err)
			return 1
		}
		rt, err := invocation.Open(invocation.ProviderSpec{Name: cfg.Provider, Location: cfg.Location})
		if err != nil {
			fmt.Fprintf(stderr, "PROVIDER: FAIL (open %s): %v\n", cfg.Provider, err)
			return 1
		}
		defer rt.Close()
		caps := rt.Store().Capabilities()
		// Enumeration probe over a declared class: an empty listing is a
		// legitimate, deterministic outcome (GE-7); an undeclared
		// enumeration capability is an explicit degradation.
		refs, err := rt.Store().Enumerate("FA-ASSERTION")
		if err != nil {
			fmt.Fprintf(stderr, "PROVIDER: FAIL (enumerate %s): %v\n", cfg.Provider, err)
			return 1
		}
		fmt.Fprintf(stdout, "PROVIDER: VERIFIED provider=%s location=%q capabilities=%v enumerated=%d\n",
			cfg.Provider, cfg.Location, capabilityNames(caps), len(refs))
		return 0

	default:
		fmt.Fprintf(stderr, "PROVIDER: FAIL (usage) — unknown provider operation %q\n", op)
		return 2
	}
}

func envOr(name string) string {
	v, ok := os.LookupEnv(name)
	if !ok {
		return ""
	}
	return v
}

// capabilityNames renders the declared capability posture deterministically.
func capabilityNames(caps store.Capabilities) string {
	var names []string
	add := func(b bool, name string) {
		if b {
			names = append(names, name)
		}
	}
	add(caps.SupportsEnumeration, "enumeration")
	add(caps.SupportsGeneralEnumeration, "general-enumeration")
	add(caps.SupportsRepositoryIndex, "repository-index")
	add(caps.SupportsTransactions, "transactions")
	add(caps.SupportsSnapshots, "snapshots")
	add(caps.SupportsOptimisticConcurrency, "optimistic-concurrency")
	if len(names) == 0 {
		return "none"
	}
	return strings.Join(names, ",")
}
