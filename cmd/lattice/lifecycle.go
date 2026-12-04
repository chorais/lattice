package main

// The lifecycle surface realises the WS-14-C object lifecycle commission
// (ECOS-F:14:3, ADDENDUM-01 object lifecycle requirement, ADDENDUM-05
// canonical end-to-end demonstration, F14-3B commission):
//
//	lattice assertion|perspective|lens|engram create <id> [--statement S --purpose P --name N --perspective ID --knowledge ID --confidence C]
//	lattice engram create <id> --perspective ID --knowledge ID --event ID --requested-by R --executed-by E --reviewed-by V --approved-by A --provider-identity P --determinism-profile D
//	    (DP-ID-E attribution capture, WS-B-2 M-B2-2: no anonymous engram creation; WS-B-5 M-B5-5:
//	    explicit PerspectiveRef/KnowledgeRef — refuse-and-require, no runtime provenance defaults)
//	lattice assertion|perspective|lens|engram show <id>
//	lattice assertion|perspective|lens|engram query <id>
//	lattice assertion|perspective|lens|engram list
//	lattice assertion|perspective|lens|engram update <id> [--statement S]
//	lattice assertion|perspective|lens|engram retire <id>
//	lattice assertion|perspective|lens|engram verify <id>
//	lattice assertion|perspective|lens|engram export <id> --out PATH
//	lattice assertion|perspective|lens|engram import PATH
//
//	lattice export  <scheme://id> --out PATH     (top-level form, ADDENDUM-05)
//	lattice import  <scheme> PATH
//	lattice query   <scheme:id | scheme://id> [-trace]   (object-query form)
//
// Every lifecycle operation enters the repository layer in Registry Mode
// through internal/operator — the same construction the addressing resolver
// uses. Nothing bypasses admission; no Store semantics are altered (RC-11
// posture preserved). Update is contract-realised only for classes that
// declare the Supersedes binding field (UPS-9): FA-ASSERTION among the
// lifecycle families; the other families refuse with the rule disclosed and
// the disposition routed (no silent no-op, no synthesised mutation).
//
// Import semantics (ADDENDUM-05, E2E-10): import persists only when the
// record identity is absent; a present, byte-identical record is a
// disclosed no-op (PRESENT-IDENTICAL); divergent content refuses ET-1
// (IA-01 §9.3). Retirement is never reversed (DEL-3).
//
// Exit discipline: refusals exit 1; honest definitive outcomes exit 0;
// usage errors exit 2.

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/chorais/lattice/internal/addressing"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/operator"
)

// openOperatorSession resolves the provider configuration and opens one
// operator session (flags > environment > config file > defaults).
func openOperatorSession(providerFlag, locationFlag, configPath string) (*operator.Session, error) {
	cfg, err := operator.ResolveConfig(providerFlag, locationFlag, configPath)
	if err != nil {
		return nil, err
	}
	return operator.Open(invocation.ProviderSpec{Name: cfg.Provider, Location: cfg.Location})
}

// partitionFlags hoists flag tokens ahead of positional tokens so that
// operator-ergonomic forms ("lattice assertion create <id> --config P",
// ADDENDUM-05's "lattice export <addr> --out f") parse with the standard
// flag package, which stops at the first positional. Value-taking flags
// consume their following token unless the value is attached (=) or the
// flag is declared boolean. Unknown dash-tokens are treated as booleans so
// that a malformed value flag surfaces through flag.Parse rather than
// being swallowed here.
func partitionFlags(rest []string, boolean map[string]bool) (flags, positional []string) {
	for i := 0; i < len(rest); i++ {
		tok := rest[i]
		if !strings.HasPrefix(tok, "-") || tok == "-" || tok == "--" {
			positional = append(positional, tok)
			continue
		}
		name := strings.TrimLeft(tok, "-")
		if strings.Contains(name, "=") || boolean[name] || i+1 >= len(rest) {
			flags = append(flags, tok)
			continue
		}
		flags = append(flags, tok, rest[i+1])
		i++
	}
	return flags, positional
}

// lifecycleCommand dispatches one lifecycle family subcommand.
func lifecycleCommand(family string, args []string, stdout, stderr io.Writer) int {
	class, ok := operator.SchemeForClass(family)
	if !ok {
		fmt.Fprintf(stderr, "%s: FAIL (usage) — family %q is not lifecycle-realised\n", strings.ToUpper(family), family)
		return 2
	}
	if len(args) == 0 {
		return lifecycleUsage(stderr, family, "requires an operation (create|show|query|list|update|retire|verify|export|import)")
	}
	op := args[0]
	pflags, ppos := partitionFlags(args[1:], nil)

	fs := flag.NewFlagSet(family+" "+op, flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	config := fs.String("config", operator.DefaultConfigPath, "operator configuration file")
	statement := fs.String("statement", "", "assertion statement")
	purpose := fs.String("purpose", "", "perspective/lens purpose")
	name := fs.String("name", "", "engram name")
	perspective := fs.String("perspective", "", "engram perspective contributor reference (required for engram; WS-B-5 M-B5-5 refuse-and-require — no default is substituted)")
	knowledge := fs.String("knowledge", "", "engram source-knowledge reference (required for engram; WS-B-5 M-B5-5 refuse-and-require — no default is substituted)")
	event := fs.String("event", "", "engram understanding event reference (required for engram; DP-UE-F: no Understanding Event = no Engram)")
	confidence := fs.String("confidence", "", "confidence value in [0,1] (default 0.86)")
	requestedBy := fs.String("requested-by", "", "engram attribution: Requested By principal (DP-ID-E; required for engram create, WS-B-2 M-B2-2)")
	executedBy := fs.String("executed-by", "", "engram attribution: Executed By principal (DP-ID-E)")
	reviewedBy := fs.String("reviewed-by", "", "engram attribution: Reviewed By principal (DP-ID-E)")
	approvedBy := fs.String("approved-by", "", "engram attribution: Approved By principal (DP-ID-E)")
	providerIdentity := fs.String("provider-identity", "", "engram provenance: provider identity (DP-ID-C: provenance, never authority)")
	determinismProfile := fs.String("determinism-profile", "", "engram provenance: determinism profile (DP-ID-E)")
	out := fs.String("out", "", "export output path")
	if err := fs.Parse(append(pflags, ppos...)); err != nil {
		return 2
	}

	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "%s: FAIL (open): %v\n", strings.ToUpper(family), err)
		return 1
	}
	defer s.Close()

	switch op {
	case "create":
		if fs.NArg() != 1 {
			return lifecycleUsage(stderr, family, "create requires exactly one identity")
		}
		ref, err := s.Create(class, operator.CreateRequest{
			ID:                 fs.Arg(0),
			Statement:          *statement,
			Purpose:            *purpose,
			Name:               *name,
			PerspectiveRef:     *perspective,
			KnowledgeRef:       *knowledge,
			UnderstandingEvent: *event,
			Confidence:         *confidence,
			RequestedBy:        *requestedBy,
			ExecutedBy:         *executedBy,
			ReviewedBy:         *reviewedBy,
			ApprovedBy:         *approvedBy,
			ProviderIdentity:   *providerIdentity,
			DeterminismProfile: *determinismProfile,
		})
		if err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (create): %v\n", strings.ToUpper(family), err)
			return 1
		}
		fmt.Fprintf(stdout, "%s: CREATED %s address %s\n", strings.ToUpper(family), ref, operatorSchemeAddress(class, ref.ID))
		return 0

	case "show", "query":
		if fs.NArg() != 1 {
			return lifecycleUsage(stderr, family, op+" requires exactly one identity")
		}
		st, err := s.Status(class, fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (%s): %v\n", strings.ToUpper(family), op, err)
			return 1
		}
		if !st.Found {
			fmt.Fprintf(stderr, "%s: %s identity %s is not present in the estate (ET-2 honest degradation; never success-shaped)\n",
				strings.ToUpper(family), strings.ToUpper(op), st.Address)
			return 1
		}
		fmt.Fprintf(stdout, "%s: %s %s state=%s ref=%s\n", strings.ToUpper(family), strings.ToUpper(op), st.Address, st.State, st.Ref)
		for _, step := range st.Trace {
			fmt.Fprintf(stdout, "  %s\n", step)
		}
		if st.Document != nil {
			fmt.Fprintf(stdout, "%s", st.Document)
		} else {
			fmt.Fprintf(stdout, "%s: %s content withheld (state=%s; VG-2 fail-closed plane)\n", strings.ToUpper(family), strings.ToUpper(op), st.State)
		}
		return 0

	case "list":
		records, err := s.Resolver.LookupAddresses(class, "")
		if err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (list): %v\n", strings.ToUpper(family), err)
			return 1
		}
		for _, rec := range records {
			fmt.Fprintf(stdout, "%s\t%s\t%s\n", rec.Address, rec.Ref, rec.Family)
		}
		fmt.Fprintf(stdout, "%s: LISTED %d addressable records (active tips only; retired chains are located by resolution, not listed)\n", strings.ToUpper(family), len(records))
		return 0

	case "update":
		if fs.NArg() != 1 {
			return lifecycleUsage(stderr, family, "update requires exactly one identity")
		}
		ref, outcome, err := s.Update(class, fs.Arg(0), operator.CreateRequest{
			Statement:          *statement,
			Purpose:            *purpose,
			Name:               *name,
			PerspectiveRef:     *perspective,
			KnowledgeRef:       *knowledge,
			UnderstandingEvent: *event,
			Confidence:         *confidence,
		})
		if err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (update): %v\n", strings.ToUpper(family), err)
			return 1
		}
		fmt.Fprintf(stdout, "%s: %s %s (successor of the chain tip; predecessor history retained, UPS-2)\n", strings.ToUpper(family), outcome, ref)
		return 0

	case "retire":
		if fs.NArg() != 1 {
			return lifecycleUsage(stderr, family, "retire requires exactly one identity")
		}
		ref, err := s.Retire(class, fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (retire): %v\n", strings.ToUpper(family), err)
			return 1
		}
		fmt.Fprintf(stdout, "%s: RETIRED %s (tombstone %s; retirement binds the chain identity, DEL-4; terminal, DEL-3)\n", strings.ToUpper(family), fs.Arg(0), ref)
		return 0

	case "verify":
		if fs.NArg() != 1 {
			return lifecycleUsage(stderr, family, "verify requires exactly one identity")
		}
		st, err := s.Verify(class, fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (verify): %v\n", strings.ToUpper(family), err)
			return 1
		}
		fmt.Fprintf(stdout, "%s: VERIFIED %s state=%s ref=%s (revalidation held; state disclosed per DEL-10)\n",
			strings.ToUpper(family), st.Address, st.State, st.Ref)
		return 0

	case "export":
		if fs.NArg() != 1 || *out == "" {
			return lifecycleUsage(stderr, family, "export requires exactly one identity and --out PATH")
		}
		env, err := s.Export(class, fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (export): %v\n", strings.ToUpper(family), err)
			return 1
		}
		if err := writeExportEnvelope(*out, env); err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (export write): %v\n", strings.ToUpper(family), err)
			return 1
		}
		fmt.Fprintf(stdout, "%s: EXPORTED %s -> %s (byte-exact document; round-trip integrity, E2E-10)\n", strings.ToUpper(family), env.ID, *out)
		return 0

	case "import":
		if fs.NArg() != 1 {
			return lifecycleUsage(stderr, family, "import requires exactly one envelope path")
		}
		raw, err := os.ReadFile(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (import read): %v\n", strings.ToUpper(family), err)
			return 1
		}
		env, err := operator.ParseImportEnvelope(raw)
		if err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (import envelope): %v\n", strings.ToUpper(family), err)
			return 1
		}
		ref, outcome, err := s.Import(class, []byte(env.Document))
		if err != nil {
			fmt.Fprintf(stderr, "%s: FAIL (import): %v\n", strings.ToUpper(family), err)
			return 1
		}
		fmt.Fprintf(stdout, "%s: IMPORTED %s outcome=%s\n", strings.ToUpper(family), ref, outcome)
		if outcome == operator.OutcomePresentIdentical {
			fmt.Fprintf(stdout, "%s: IMPORTED note: record already present with byte-identical content; nothing written (IA-01 §9.3; DEL-3 terminality untouched)\n", strings.ToUpper(family))
		}
		return 0

	default:
		fmt.Fprintf(stderr, "%s: FAIL (usage) — unknown %s operation %q\n", strings.ToUpper(family), family, op)
		return lifecycleUsage(stderr, family, "")
	}
}

// lifecycleUsage prints the family usage block (exit 2 discipline).
func lifecycleUsage(stderr io.Writer, family, note string) int {
	if note != "" {
		fmt.Fprintf(stderr, "%s: FAIL (usage) — %s\n", strings.ToUpper(family), note)
	}
	fmt.Fprintf(stderr, "usage: lattice %s create|show|query|list|update|retire|verify|export|import [...] [-provider P -location L --config PATH]\n", family)
	return 2
}

// writeExportEnvelope renders the export envelope to disk.
func writeExportEnvelope(path string, env operator.ExportEnvelope) error {
	data, err := operator.MarshalExportEnvelope(env)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// operatorSchemeAddress renders the canonical object address for a class/id.
func operatorSchemeAddress(class, id string) string {
	return addressing.SchemeForClass(class) + "://" + id
}

// exportCommand realises the top-level export form (ADDENDUM-05):
//
//	lattice export <scheme://id> --out PATH
//
// The colon rendering (scheme:id) is accepted and normalised to the
// canonical scheme:// form; the normalisation is disclosed.
func exportCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", "", "export output path")
	provider := fs.String("provider", "", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	config := fs.String("config", operator.DefaultConfigPath, "operator configuration file")
	flags, positional := partitionFlags(args, nil)
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	if len(positional) != 1 || *out == "" {
		fmt.Fprintln(stderr, "EXPORT: FAIL (usage) — export requires one address (scheme://id or scheme:id) and --out PATH")
		return 2
	}
	class, id, err := lifecycleAddressTarget(positional[0])
	if err != nil {
		fmt.Fprintf(stderr, "EXPORT: FAIL (address): %v\n", err)
		return 1
	}
	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "EXPORT: FAIL (open): %v\n", err)
		return 1
	}
	defer s.Close()
	env, err := s.Export(class, id)
	if err != nil {
		fmt.Fprintf(stderr, "EXPORT: FAIL: %v\n", err)
		return 1
	}
	if err := writeExportEnvelope(*out, env); err != nil {
		fmt.Fprintf(stderr, "EXPORT: FAIL (write): %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "EXPORT: EXPORTED %s -> %s (byte-exact document; round-trip integrity, E2E-10)\n", env.ID, *out)
	return 0
}

// importCommand realises the top-level import form (ADDENDUM-05):
//
//	lattice import <scheme> PATH
func importCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("import", flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	config := fs.String("config", operator.DefaultConfigPath, "operator configuration file")
	flags, positional := partitionFlags(args, nil)
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	if len(positional) != 2 {
		fmt.Fprintln(stderr, "IMPORT: FAIL (usage) — import requires a scheme (assertion|perspective|lens|engram) and an envelope path")
		return 2
	}
	class, ok := operator.SchemeForClass(positional[0])
	if !ok {
		fmt.Fprintf(stderr, "IMPORT: FAIL (usage) — scheme %q is not lifecycle-realised (declared: assertion, perspective, lens, engram)\n", positional[0])
		return 2
	}
	raw, err := os.ReadFile(positional[1])
	if err != nil {
		fmt.Fprintf(stderr, "IMPORT: FAIL (read): %v\n", err)
		return 1
	}
	env, err := operator.ParseImportEnvelope(raw)
	if err != nil {
		fmt.Fprintf(stderr, "IMPORT: FAIL (envelope): %v\n", err)
		return 1
	}
	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "IMPORT: FAIL (open): %v\n", err)
		return 1
	}
	defer s.Close()
	ref, outcome, err := s.Import(class, []byte(env.Document))
	if err != nil {
		fmt.Fprintf(stderr, "IMPORT: FAIL: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "IMPORT: IMPORTED %s outcome=%s\n", ref, outcome)
	if outcome == operator.OutcomePresentIdentical {
		fmt.Fprintf(stdout, "IMPORT: IMPORTED note: record already present with byte-identical content; nothing written (IA-01 §9.3; DEL-3 terminality untouched)\n")
	}
	return 0
}

// objectQueryCommand realises the object-query form of lattice query
// (AC-CLI-14, E2E-4): an address resolves through the certified engine and
// its state is disclosed. Absence is an honest ET-2 degradation (exit 1),
// never a success-shaped empty result. The B-9 executor form (-file /
// -payload) is dispatched by run() and remains unchanged.
func objectQueryCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("query <address>", flag.ContinueOnError)
	fs.SetOutput(stderr)
	trace := fs.Bool("trace", false, "print the resolution procedure trace")
	provider := fs.String("provider", "", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	config := fs.String("config", operator.DefaultConfigPath, "operator configuration file")
	flags, positional := partitionFlags(args, map[string]bool{"trace": true})
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	if len(positional) != 1 {
		fmt.Fprintln(stderr, "QUERY: FAIL (usage) — object query requires one address (scheme://id or scheme:id)")
		return 2
	}
	class, id, err := lifecycleAddressTarget(positional[0])
	if err != nil {
		fmt.Fprintf(stderr, "QUERY: FAIL (address): %v\n", err)
		return 1
	}
	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "QUERY: FAIL (open): %v\n", err)
		return 1
	}
	defer s.Close()
	st, err := s.Status(class, id)
	if err != nil {
		fmt.Fprintf(stderr, "QUERY: FAIL: %v\n", err)
		return 1
	}
	if !st.Found {
		fmt.Fprintf(stderr, "QUERY: NOT FOUND %s (ET-2 honest degradation; the estate never synthesises presence)\n", st.Address)
		return 1
	}
	fmt.Fprintf(stdout, "QUERY: FOUND %s state=%s ref=%s class=%s\n", st.Address, st.State, st.Ref, st.Class)
	if *trace {
		for _, step := range st.Trace {
			fmt.Fprintf(stdout, "  %s\n", step)
		}
	}
	return 0
}

// lifecycleAddressTarget parses an operator address argument (scheme://id
// canonical, or scheme:id normalised) into its register class and identity.
func lifecycleAddressTarget(raw string) (class, id string, err error) {
	normalised := raw
	if !strings.Contains(raw, "://") && strings.Contains(raw, ":") {
		parts := strings.SplitN(raw, ":", 2)
		if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
			normalised = parts[0] + "://" + parts[1]
		}
	}
	addr, fail := addressing.ParseAddress(normalised)
	if fail != nil {
		return "", "", fmt.Errorf("address %q refused: %s", raw, fail.Detail)
	}
	if addr.Kind != addressing.KindObject {
		return "", "", fmt.Errorf("address %q is not an object address", raw)
	}
	if c, ok := operator.SchemeForClass(addr.Scheme); ok {
		return c, addr.Identity.Name, nil
	}
	if addr.Class != "" {
		return addr.Class, addr.Identity.Name, nil
	}
	return "", "", fmt.Errorf("address %q scheme %q is not lifecycle-realised (declared: assertion, perspective, lens, engram)", raw, addr.Scheme)
}
