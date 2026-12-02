package main

// The address subcommand realises the F14-2-D5 addressing CLI surface
// (ECOS-F:14:2 WS-14-B, plus BL-A-9 object addressability, AC-21..AC-26):
// human-operable lookup, inspection, resolution, verification and tracing
// of lattice addresses over the certified single-estate posture.
//
// Addressability is distinct from authority (AM-7): every resolution
// consults authority through the Registry Seam before any lookup, and the
// B-7 visibility gate governs content delivery at access.
//
//	lattice address list    [-provider P -location L] [-class CLASS] [-scheme SCHEME]
//	lattice address show    -address ADDRESS
//	lattice address resolve -provider P -location L -address ADDRESS
//	lattice address verify  -provider P -location L -address ADDRESS
//	lattice address trace   -provider P -location L -address ADDRESS

import (
	"flag"
	"fmt"
	"io"

	"github.com/chorais/lattice/internal/addressing"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/store"
)

// addressCommand dispatches the address subcommand family.
func addressCommand(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "ADDRESS: FAIL (usage) — address requires an operation (list|show|resolve|verify|trace)")
		return 2
	}
	op, rest := args[0], args[1:]

	fs := flag.NewFlagSet("address "+op, flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "filesystem", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	class := fs.String("class", "", "filter by declared register class")
	scheme := fs.String("scheme", "", "filter by knowledge scheme")
	addr := fs.String("address", "", "lattice address rendering")
	if err := fs.Parse(rest); err != nil {
		return 2
	}

	switch op {
	case "list":
		rt, err := invocation.Open(invocation.ProviderSpec{Name: *provider, Location: *location})
		if err != nil {
			fmt.Fprintf(stderr, "ADDRESS: FAIL (open %s): %v\n", op, err)
			return 1
		}
		defer rt.Close()
		res, err := addressing.NewResolver(rt.Store())
		if err != nil {
			fmt.Fprintf(stderr, "ADDRESS: FAIL (resolver %s): %v\n", op, err)
			return 1
		}
		records, err := res.LookupAddresses(*class, *scheme)
		if err != nil {
			fmt.Fprintf(stderr, "ADDRESS: FAIL (list %s): %v\n", op, err)
			return 1
		}
		for _, rec := range records {
			fmt.Fprintf(stdout, "%s\t%s\t%s\n", rec.Address, rec.Ref.String(), rec.Family)
		}
		fmt.Fprintf(stdout, "ADDRESS: LISTED %d addressable records (active tips only; retired chains are located by resolution, not listed)\n", len(records))
		return 0

	case "show":
		return addressShow(*addr, stdout, stderr)

	case "resolve", "verify", "trace":
		if *addr == "" {
			fmt.Fprintf(stderr, "ADDRESS: FAIL (usage) — address %s requires -address\n", op)
			return 2
		}
		rt, err := invocation.Open(invocation.ProviderSpec{Name: *provider, Location: *location})
		if err != nil {
			fmt.Fprintf(stderr, "ADDRESS: FAIL (open %s): %v\n", op, err)
			return 1
		}
		defer rt.Close()
		res, err := addressing.NewResolver(rt.Store())
		if err != nil {
			fmt.Fprintf(stderr, "ADDRESS: FAIL (resolver %s): %v\n", op, err)
			return 1
		}
		switch op {
		case "resolve":
			return addressResolve(res, *addr, stdout, stderr)
		case "verify":
			return addressVerify(res, *addr, stdout, stderr)
		default:
			return addressTrace(res, *addr, stdout, stderr)
		}

	default:
		fmt.Fprintf(stderr, "ADDRESS: FAIL (usage) — unknown address operation %q\n", op)
		return 2
	}
}

// renderResolution discloses a resolution outcome deterministically. It
// returns the process exit code.
func renderResolution(res addressing.Resolution, op string, stdout, stderr io.Writer) int {
	for _, step := range res.Trace {
		fmt.Fprintf(stdout, "  %s\n", step)
	}
	if res.Failure != nil {
		fmt.Fprintf(stdout, "ADDRESS: %s %s\n", op, res.Failure.Kind)
		fmt.Fprintf(stdout, "  failure: %s\n", res.Failure.Detail)
		switch res.Failure.Kind {
		case addressing.FailureInvalidAddress,
			addressing.FailureAuthorityBoundary,
			addressing.FailureNoAuthority,
			addressing.FailureUnresolved,
			addressing.FailureEstateInconsistent:
			fmt.Fprintf(stderr, "ADDRESS: FAIL (%s) — %s\n", op, res.Failure.Detail)
			return 1
		default:
			// VISIBILITY-DENIED and other honest outcomes are definitive
			// results: disclosed, never hidden, never synthesised.
			fmt.Fprintf(stdout, "ADDRESS: %s OUTCOME %s (honest negative; content withheld, nothing synthesised)\n", op, res.Failure.Kind)
			return 0
		}
	}
	if res.LocatorNote != "" {
		fmt.Fprintf(stdout, "  locator note: %s\n", res.LocatorNote)
	}
	if res.Class != "" {
		fmt.Fprintf(stdout, "  class: %s\n", res.Class)
	}
	if res.Found && res.Ref != (store.RecordRef{}) {
		fmt.Fprintf(stdout, "  ref: %s\n", res.Ref.String())
		fmt.Fprintf(stdout, "  state: %s\n", res.State)
	}
	if res.Document != nil {
		fmt.Fprintf(stdout, "  document: %d bytes (B-7 gate held; content delivered)\n", len(res.Document))
	}
	fmt.Fprintf(stdout, "ADDRESS: %s DONE (%s)\n", op, res.Kind)
	return 0
}

// addressResolve resolves one address.
func addressResolve(res *addressing.Resolver, raw string, stdout, stderr io.Writer) int {
	return renderResolution(res.Resolve(raw), "RESOLVE", stdout, stderr)
}

// addressVerify verifies an address: well-formedness, designation
// validity, and resolve-twice determinism.
func addressVerify(res *addressing.Resolver, raw string, stdout, stderr io.Writer) int {
	first := res.Resolve(raw)
	second := res.Resolve(raw)
	fmt.Fprintf(stdout, "ADDRESS: VERIFY %s\n", raw)
	fmt.Fprintf(stdout, "  parse and designation validity: %s\n",
		verdictWord(first.Failure == nil || first.Failure.Kind == addressing.FailureVisibilityDenied || isHonestNegative(first)))
	fmt.Fprintf(stdout, "  resolve-twice determinism: %s (%q vs %q)\n",
		verdictWord(renderingOf(first) == renderingOf(second)), renderingOf(first), renderingOf(second))
	if renderingOf(first) != renderingOf(second) {
		fmt.Fprintf(stderr, "ADDRESS: FAIL (verify) — resolution is not deterministic across repeated resolution\n")
		return 1
	}
	if first.Failure != nil && !isHonestNegative(first) {
		fmt.Fprintf(stderr, "ADDRESS: FAIL (verify) — %s\n", first.Failure.Detail)
		return 1
	}
	fmt.Fprintln(stdout, "ADDRESS: VERIFY PASS")
	return 0
}

// addressTrace renders the identity-first resolution procedure trace.
func addressTrace(res *addressing.Resolver, raw string, stdout, stderr io.Writer) int {
	fmt.Fprintf(stdout, "ADDRESS: TRACE %s\n", raw)
	outcome := res.Resolve(raw)
	for i, step := range outcome.Trace {
		fmt.Fprintf(stdout, "  %d. %s\n", i+1, step)
	}
	if outcome.Failure != nil {
		fmt.Fprintf(stdout, "  terminal: %s — %s\n", outcome.Failure.Kind, outcome.Failure.Detail)
	}
	fmt.Fprintf(stdout, "ADDRESS: TRACE DONE (identity-first procedure; authority consulted before lookup, RG-1)\n")
	return 0
}

// addressShow parses an address without consulting a store and discloses
// its classification. Authority is never consulted at parse (AA-1: the
// designation boundary is enforced structurally before any consultation).
func addressShow(raw string, stdout, stderr io.Writer) int {
	if raw == "" {
		fmt.Fprintln(stderr, "ADDRESS: FAIL (usage) — address show requires -address")
		return 2
	}
	addr, fail := addressing.ParseAddress(raw)
	if fail != nil {
		fmt.Fprintf(stderr, "ADDRESS: FAIL (show) — %s: %s\n", fail.Kind, fail.Detail)
		return 1
	}
	fmt.Fprintf(stdout, "ADDRESS: SHOW %s\n", addr.Raw)
	fmt.Fprintf(stdout, "  kind: %s\n", addr.Kind)
	fmt.Fprintf(stdout, "  scheme: %s\n", addr.Scheme)
	fmt.Fprintf(stdout, "  plane: %s\n", addr.Plane)
	if addr.Designation == "" {
		fmt.Fprintln(stdout, "  designation: absent (local-only, AM-4)")
	} else {
		fmt.Fprintf(stdout, "  designation: %s\n", addr.Designation)
	}
	switch addr.Kind {
	case addressing.KindObject:
		fmt.Fprintf(stdout, "  identity: %s\n", addr.Identity.String())
		if addr.Identity.Version != "" {
			fmt.Fprintf(stdout, "  version: %s (carried, never canonical: the register declares no version dimension)\n", addr.Identity.Version)
		}
	case addressing.KindRegistryMode:
		fmt.Fprintf(stdout, "  class designation: %s\n", addr.Class)
	case addressing.KindLocator:
		fmt.Fprintf(stdout, "  locator kind: %s\n", addr.Locator)
		if addr.LocatorRest != "" {
			fmt.Fprintf(stdout, "  locator rest: %s\n", addr.LocatorRest)
		}
		fmt.Fprintln(stdout, "  disclosure: the lattice:// rendering is a declared implementation rendering, never an adopted global grammar (AM-6)")
		if addr.Locator == addressing.LocatorScope {
			fmt.Fprintln(stdout, "  disclosure: scope posture is locator-plane only (TD-7R/SL-1): organisation and visibility, never authority, never a node")
		}
	}
	fmt.Fprintf(stdout, "ADDRESS: SHOW DONE (no authority consulted at parse; addressability never confers authority, AM-7)\n")
	return 0
}

// isHonestNegative reports whether a resolution failure is a definitive
// honest outcome (visibility denial) rather than a refusal.
func isHonestNegative(res addressing.Resolution) bool {
	return res.Failure != nil && res.Failure.Kind == addressing.FailureVisibilityDenied
}

// renderingOf renders a resolution outcome for determinism comparison.
func renderingOf(res addressing.Resolution) string {
	out := fmt.Sprintf("kind=%s class=%s found=%t visible=%t state=%s", res.Kind, res.Class, res.Found, res.Visible, res.State)
	if res.Ref.Class != "" || res.Ref.ID != "" {
		out += " ref=" + res.Ref.String()
	}
	if res.Failure != nil {
		out += " failure=" + string(res.Failure.Kind)
	}
	out += "\n" + joinLines(res.Trace)
	return out
}

func joinLines(lines []string) string {
	out := ""
	for i, l := range lines {
		if i > 0 {
			out += "\n"
		}
		out += l
	}
	return out
}

func verdictWord(ok bool) string {
	if ok {
		return "PASS"
	}
	return "FAIL"
}
