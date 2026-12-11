package main

// The registry subcommand realises the F14-1-D5 Registry CLI Surface
// (ECOS-F:14:1 WS-14-A): human-operable access to the governed meaning-plane
// surface (ADR-0147 REG-1) over a certified provider. Every subcommand is
// fail-closed: admission refusals, read failures and non-conformant reports
// exit 1 with a REGISTRY: FAIL banner and never synthesise success.
//
//	lattice registry create   -provider P -location L [-payload TEXT | -file PATH]
//	lattice registry update   -provider P -location L [-payload TEXT | -file PATH]
//	lattice registry remove   -provider P -location L [-payload TEXT | -file PATH]
//	lattice registry enumerate -provider P -location L -class CLASS
//	lattice registry search   -provider P -location L [-class CLASS] [-pattern TEXT] [-state STATE]
//	lattice registry query    -provider P -location L -class CLASS -id ID
//	lattice registry resolve  -provider P -location L [-family FAMILY] IDENTIFIER
//	lattice registry validate -provider P -location L [-payload TEXT | -file PATH]
//	lattice registry reconcile -provider P -location L
//	lattice registry export   -provider P -location L -class CLASS
//	lattice registry audit    -provider P -location L
//	lattice registry families -provider P -location L [-family FAMILY]

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/store"
)

// registryCommand dispatches the registry subcommand family.
func registryCommand(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "REGISTRY: FAIL (usage) — registry requires an operation (create|update|remove|enumerate|search|query|resolve|validate|reconcile|export|audit|families)")
		return 2
	}
	op, rest := args[0], args[1:]

	fs := flag.NewFlagSet("registry "+op, flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "filesystem", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	family := fs.String("family", "", "registry family (AUTHORITY, IDENTITY, TOPOLOGY, CAPABILITY, ROUTING)")
	class := fs.String("class", "", "contract class")
	pattern := fs.String("pattern", "", "search pattern (case-insensitive substring on class/identity)")
	state := fs.String("state", "", "search state (ACTIVE, RETIRED, ANY)")
	id := fs.String("id", "", "record identifier (query)")
	payload := fs.String("payload", "", "literal lattice document (YAML)")
	file := fs.String("file", "", "path to a lattice document (YAML)")
	if err := fs.Parse(rest); err != nil {
		return 2
	}

	rt, err := invocation.Open(invocation.ProviderSpec{Name: *provider, Location: *location})
	if err != nil {
		fmt.Fprintf(stderr, "REGISTRY: FAIL (open %s): %v\n", op, err)
		return 1
	}
	defer rt.Close()

	reg, err := registry.New(rt.Store())
	if err != nil {
		fmt.Fprintf(stderr, "REGISTRY: FAIL (construct %s): %v\n", op, err)
		return 1
	}
	var scoped registry.RegistryView
	if *family != "" {
		fr, err := reg.Family(registry.Family(*family))
		if err != nil {
			fmt.Fprintf(stderr, "REGISTRY: FAIL (family %s): %v\n", *family, err)
			return 1
		}
		scoped = fr
	} else {
		scoped = reg
	}

	switch op {
	case "create", "update", "remove":
		return registryMutate(op, scoped, *payload, *file, stdout, stderr)
	case "enumerate":
		return registryEnumerate(scoped, *class, stdout, stderr)
	case "search":
		return registrySearch(scoped, *class, *pattern, *state, stdout, stderr)
	case "query":
		return registryQuery(scoped, *class, *id, stdout, stderr)
	case "resolve":
		return registryResolve(scoped, fs.Arg(0), stdout, stderr)
	case "validate":
		return registryValidate(scoped, *payload, *file, stdout, stderr)
	case "reconcile":
		return registryReconcile(scoped, stdout, stderr)
	case "export":
		return registryExport(scoped, *class, stdout, stderr)
	case "audit":
		return registryAudit(scoped, stdout, stderr)
	case "families":
		return registryFamilies(reg, *family, stdout, stderr)
	default:
		fmt.Fprintf(stderr, "REGISTRY: FAIL (usage) — unknown registry operation %q\n", op)
		return 2
	}
}

// documentArg resolves the -payload / -file mutual exclusion for document
// arguments, writing its own fail-closed banner on usage or read failure.
func documentArg(payload, file string, stderr io.Writer) ([]byte, int) {
	switch {
	case file != "" && payload != "":
		fmt.Fprintln(stderr, "REGISTRY: FAIL (usage) — -payload and -file are mutually exclusive")
		return nil, 2
	case file != "":
		data, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(stderr, "REGISTRY: FAIL (read %s): %v\n", file, err)
			return nil, 1
		}
		return data, 0
	case payload != "":
		return []byte(payload), 0
	default:
		return nil, 2
	}
}

// registryMutate executes create / update / remove through the scoped
// registry surface.
func registryMutate(op string, scoped registry.RegistryView, payload, file string, stdout, stderr io.Writer) int {
	document, code := documentArg(payload, file, stderr)
	if code != 0 {
		if code == 2 {
			fmt.Fprintf(stderr, "REGISTRY: FAIL (usage) — registry %s requires -payload or -file\n", op)
			return 2
		}
		return 1
	}
	var (
		ref store.RecordRef
		err error
	)
	switch op {
	case "create":
		ref, err = scoped.Create(document)
	case "update":
		ref, err = scoped.Update(document)
	case "remove":
		ref, err = scoped.Remove(document)
	}
	if err != nil {
		fmt.Fprintf(stderr, "REGISTRY: FAIL (%s): %v\n", op, err)
		return 1
	}
	verb := map[string]string{"create": "CREATED", "update": "UPDATED", "remove": "REMOVED"}[op]
	fmt.Fprintf(stdout, "REGISTRY: %s %s\n", verb, ref.String())
	return 0
}

// documentReadError is set by documentArg when reading -file fails; the
// package-level indirection keeps documentArg free of stderr coupling.
var documentReadError error

// registryEnumerate executes the scoped enumerate operation.
func registryEnumerate(scoped registry.RegistryView, class string, stdout, stderr io.Writer) int {
	if class == "" {
		fmt.Fprintln(stderr, "REGISTRY: FAIL (usage) — registry enumerate requires -class")
		return 2
	}
	listing, err := scoped.Enumerate(class)
	if err != nil {
		fmt.Fprintf(stderr, "REGISTRY: FAIL (enumerate %s): %v\n", class, err)
		return 1
	}
	for _, rs := range listing.Refs {
		switch {
		case rs.TombstoneFor != (store.RecordRef{}):
			fmt.Fprintf(stdout, "TOMBSTONE %s (for %s)\n", rs.Ref.String(), rs.TombstoneFor.String())
		case rs.Retired:
			fmt.Fprintf(stdout, "RETIRED %s (by %s)\n", rs.Ref.String(), rs.RetiredBy.String())
		default:
			fmt.Fprintf(stdout, "ACTIVE %s\n", rs.Ref.String())
		}
	}
	fmt.Fprintf(stdout, "REGISTRY: ENUMERATED %d records (%s)\n", len(listing.Refs), class)
	return 0
}

// registrySearch executes the scoped search operation.
func registrySearch(scoped registry.RegistryView, class, pattern, state string, stdout, stderr io.Writer) int {
	hits, err := scoped.Search(registry.SearchSpec{Class: class, Pattern: pattern, State: state})
	if err != nil {
		fmt.Fprintf(stderr, "REGISTRY: FAIL (search): %v\n", err)
		return 1
	}
	for _, hit := range hits {
		switch {
		case hit.TombstoneFor != (store.RecordRef{}):
			fmt.Fprintf(stdout, "TOMBSTONE %s (for %s)\n", hit.Ref.String(), hit.TombstoneFor.String())
		case hit.Retired:
			fmt.Fprintf(stdout, "RETIRED %s (by %s)\n", hit.Ref.String(), hit.RetiredBy.String())
		default:
			fmt.Fprintf(stdout, "ACTIVE %s\n", hit.Ref.String())
		}
	}
	fmt.Fprintf(stdout, "REGISTRY: SEARCH %d hits\n", len(hits))
	return 0
}

// registryQuery executes the scoped query operation.
func registryQuery(scoped registry.RegistryView, class, id string, stdout, stderr io.Writer) int {
	if class == "" || id == "" {
		fmt.Fprintln(stderr, "REGISTRY: FAIL (usage) — registry query requires -class and -id")
		return 2
	}
	result, err := scoped.Query(store.RecordRef{Class: class, ID: id})
	if err != nil {
		fmt.Fprintf(stderr, "REGISTRY: FAIL (query %s/%s): %v\n", class, id, err)
		return 1
	}
	fmt.Fprintf(stdout, "REGISTRY: QUERY %s\n", result.Ref.String())
	fmt.Fprintf(stdout, "  state: %s\n", result.State)
	fmt.Fprintf(stdout, "  tip: %s\n", result.Tip.String())
	if result.RetiredBy != (store.RecordRef{}) {
		fmt.Fprintf(stdout, "  retired by: %s\n", result.RetiredBy.String())
	}
	if result.TombstoneFor != (store.RecordRef{}) {
		fmt.Fprintf(stdout, "  tombstone for: %s\n", result.TombstoneFor.String())
	}
	if result.Document != nil {
		fmt.Fprintf(stdout, "  document: %d bytes\n", len(result.Document))
	}
	return 0
}

// registryResolve executes the scoped resolve operation (RR-9: read plane
// only, revision-disclosed, fail closed). FOUND exits 0; NOT_FOUND and
// AMBIGUOUS are definitive verdicts reported with a loud fail banner and
// exit 1 (no silent fallback); an invalid identifier refuses typed and
// exits 1. The verdict the operator sees is always the verdict that
// occurred (RR-4).
func registryResolve(scoped registry.RegistryView, identifier string, stdout, stderr io.Writer) int {
	if identifier == "" {
		fmt.Fprintln(stderr, "REGISTRY: FAIL (usage) — registry resolve requires an identifier argument (CLASS/ID or ID)")
		return 2
	}
	result, err := scoped.Resolve(identifier)
	if err != nil {
		fmt.Fprintf(stderr, "REGISTRY: FAIL (resolve %s): %v\n", identifier, err)
		return 1
	}
	fmt.Fprintf(stdout, "REGISTRY: RESOLVE %s — %s (register revision %d)\n", result.Identifier, result.Verdict, result.RegisterRevision)
	switch result.Verdict {
	case registry.ResolveAmbiguous:
		fmt.Fprintf(stderr, "REGISTRY: FAIL (resolve %s) — AMBIGUOUS: %d competing targets, no silent winner selected:\n", identifier, len(result.Candidates))
		for _, c := range result.Candidates {
			fmt.Fprintf(stderr, "  candidate: %s\n", c.String())
		}
		return 1
	case registry.ResolveNotFound:
		fmt.Fprintf(stderr, "REGISTRY: FAIL (resolve %s) — NOT_FOUND: no registry target carries this identifier\n", identifier)
		return 1
	}
	fmt.Fprintf(stdout, "  state: %s\n", result.State)
	fmt.Fprintf(stdout, "  current: %s\n", result.Current.String())
	if result.Superseded {
		fmt.Fprintf(stdout, "  superseded: true (resolved reference is an interior revision)\n")
	}
	if result.RetiredBy != (store.RecordRef{}) {
		fmt.Fprintf(stdout, "  retired by: %s\n", result.RetiredBy.String())
	}
	if result.TombstoneFor != (store.RecordRef{}) {
		fmt.Fprintf(stdout, "  tombstone for: %s\n", result.TombstoneFor.String())
	}
	for i, l := range result.Lineage {
		role := "root"
		if i == len(result.Lineage)-1 {
			role = "tip"
		}
		fmt.Fprintf(stdout, "  lineage[%d]: %s (%s)\n", i, l.String(), role)
	}
	for _, d := range result.DerivedFrom {
		fmt.Fprintf(stdout, "  derived from: %s\n", d.String())
	}
	if result.Document != nil {
		fmt.Fprintf(stdout, "  document: %d bytes\n", len(result.Document))
	}
	return 0
}

// registryValidate executes the scoped validate operation (conditions-never-
// records: nothing is admitted or persisted).
func registryValidate(scoped registry.RegistryView, payload, file string, stdout, stderr io.Writer) int {
	document, code := documentArg(payload, file, stderr)
	if code != 0 {
		if code == 2 {
			fmt.Fprintln(stderr, "REGISTRY: FAIL (usage) — registry validate requires -payload or -file")
			return 2
		}
		return 1
	}
	report := scoped.Validate(document)
	for _, v := range report.Violations {
		fmt.Fprintf(stdout, "VIOLATION [%s] (%s): %s\n", v.Rule, v.Field, v.Detail)
	}
	for _, f := range report.Findings {
		fmt.Fprintf(stdout, "FINDING: %s\n", f)
	}
	if !report.Conformant {
		fmt.Fprintf(stdout, "REGISTRY: NOT CONFORMANT — %d violation(s), %d finding(s)\n", len(report.Violations), len(report.Findings))
		return 1
	}
	fmt.Fprintln(stdout, "REGISTRY: VALID — document conforms (conditions-never-records; nothing admitted)")
	return 0
}

// registryReconcile executes the scoped reconcile operation (read-only).
func registryReconcile(scoped registry.RegistryView, stdout, stderr io.Writer) int {
	report, err := scoped.Reconcile()
	if err != nil {
		fmt.Fprintf(stderr, "REGISTRY: FAIL (reconcile): %v\n", err)
		return 1
	}
	for _, cr := range report.Classes {
		if cr.Records == 0 && len(cr.Findings) == 0 {
			continue
		}
		fmt.Fprintf(stdout, "%s: %d records, %d tips, %d retired, %d tombstones\n", cr.Class, cr.Records, cr.Tips, cr.Retired, cr.Tombstones)
		for _, f := range cr.Findings {
			fmt.Fprintf(stdout, "  FINDING: %s\n", f)
		}
	}
	if !report.Conformant() {
		fmt.Fprintln(stdout, "REGISTRY: RECONCILIATION DIVERGENT")
		return 1
	}
	fmt.Fprintf(stdout, "REGISTRY: RECONCILED register revision %d\n", report.RegisterRevision)
	return 0
}

// registryExport executes the scoped export operation (read-only; tombstones
// included).
func registryExport(scoped registry.RegistryView, class string, stdout, stderr io.Writer) int {
	if class == "" {
		fmt.Fprintln(stderr, "REGISTRY: FAIL (usage) — registry export requires -class")
		return 2
	}
	export, err := scoped.Export(class)
	if err != nil {
		fmt.Fprintf(stderr, "REGISTRY: FAIL (export %s): %v\n", class, err)
		return 1
	}
	for _, rec := range export.Records {
		fmt.Fprintf(stdout, "%s %s (%d bytes)\n", rec.State, rec.Ref.String(), len(rec.Document))
	}
	fmt.Fprintf(stdout, "REGISTRY: EXPORTED %d records (%s) at register revision %d\n", len(export.Records), class, export.RegisterRevision)
	return 0
}

// registryAudit executes the scoped audit operation (read-only posture
// disclosure, RM-11).
func registryAudit(scoped registry.RegistryView, stdout, stderr io.Writer) int {
	report, err := scoped.Audit()
	if err != nil {
		fmt.Fprintf(stderr, "REGISTRY: FAIL (audit): %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "REGISTRY: AUDIT register revision %d, registry mode %t\n", report.RegisterRevision, report.RegistryMode)
	fmt.Fprintf(stdout, "  records: %d (active %d, retired %d, tombstones %d)\n", report.Records, report.Active, report.Retired, report.Tombstones)
	for _, ca := range report.Classes {
		fmt.Fprintf(stdout, "  %s: %d records (active %d, retired %d, tombstones %d)\n", ca.Class, ca.Records, ca.Active, ca.Retired, ca.Tombstones)
	}
	return 0
}

// registryFamilies discloses the declared registry families and their
// mechanically sourced scopes (REG-17).
func registryFamilies(reg *registry.Registry, family string, stdout, stderr io.Writer) int {
	if family != "" {
		fr, err := reg.Family(registry.Family(family))
		if err != nil {
			fmt.Fprintf(stderr, "REGISTRY: FAIL (family %s): %v\n", family, err)
			return 1
		}
		fmt.Fprintf(stdout, "REGISTRY: FAMILY %s\n", fr.Family())
		for _, class := range fr.Scope() {
			fmt.Fprintf(stdout, "  %s\n", class)
		}
		return 0
	}
	for _, f := range registry.Families() {
		classes := registry.FamilyClasses(f)
		fmt.Fprintf(stdout, "REGISTRY: FAMILY %s (%d classes)\n", f, len(classes))
		for _, class := range classes {
			fmt.Fprintf(stdout, "  %s\n", class)
		}
	}
	return 0
}
