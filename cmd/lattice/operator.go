package main

// The operator surface realises the WS-14-C operator-review command families
// (ECOS-F:14:3, BL-X-6 discovery operators, BL-X-7 verification operators,
// BL-X-8 operator-review operators). Every command operates on real
// implementation state through the certified session construction — the same
// provider store, repository layer (Registry Mode) and resolution engine the
// lifecycle surface uses. No Store semantics are added or altered (RC-11
// posture preserved); nothing bypasses admission; every refusal is fail-closed.
//
//	BL-X-6  lattice discover  [-class C]... [-collection C]... [-id ID]
//	        lattice lookup   [PATTERN]
//	        lattice trace    <scheme://id | scheme:id>
//	        lattice query    <scheme://id | scheme:id> [-trace]   (lifecycle.go)
//	BL-X-7  lattice verify   <scheme://id | scheme:id>
//	        lattice validate
//	        lattice audit
//	        lattice diagnostics
//	BL-X-8  lattice doctor
//	        lattice inspect  <scheme://id | scheme:id>
//	        lattice status
//	        lattice explain  <scheme://id | scheme:id>
//
// The verification instruments reuse the certified F:13:2 machinery: audit
// and diagnostics execute the fidelity walk (internal/fidelity, FID-*) over
// the opened runtime store (RunAgainst — provider-independent, never the
// filesystem-only Run); validate executes the derived topology validation
// (internal/topology). discover executes the DM-1 chain (internal/addressing
// RunChain) exactly as the discovery behaviour does — the discovery record
// identity is the request identity verbatim, so the default identity is
// timestamp-derived and unique per execution (fail closed on collision).
//
// Exit discipline: refusals exit 1; honest definitive outcomes (visibility
// denial, empty enumeration) exit 0 with the posture disclosed; usage errors
// exit 2.

import (
	"flag"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/addressing"
	"github.com/chorais/lattice/internal/fidelity"
	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/topology"
)

// defaultDiscoveryScope is the discovery-effective scope of the realised
// estate (the same scope the DM-1 chain verification uses).
var defaultDiscoveryScope = []string{"FA-ASSERTION", "FA-COLLECTION", "FA-ENGRAM", "FA-RELATIONSHIP"}

// newOperatorFlagSet builds the common operator flag set (provider selection
// is configuration only, AC-CLI-7/AC-B3-7): flags > environment > config file
// > defaults, through openOperatorSession.
func newOperatorFlagSet(name string, stderr io.Writer) (*flag.FlagSet, *string, *string, *string) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	provider := fs.String("provider", "", "certified provider (filesystem, sqlite, postgres)")
	location := fs.String("location", "", "storage root (filesystem, sqlite) or connection string (postgres)")
	config := fs.String("config", operator.DefaultConfigPath, "operator configuration file")
	return fs, provider, location, config
}

// normaliseObjectAddress accepts the scheme:id short form and returns the
// canonical scheme://id rendering (disclosed, never silent).
func normaliseObjectAddress(raw string) (string, bool) {
	if !strings.Contains(raw, "://") && strings.Contains(raw, ":") {
		parts := strings.SplitN(raw, ":", 2)
		if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
			return parts[0] + "://" + parts[1], true
		}
	}
	return raw, false
}

// discoverCommand realises lattice discover (BL-X-6): the executable DM-1
// chain over the opened session — governance filter, visibility gate,
// collection, discovery, designation, resolution — persisting its discovery
// record through the certified store (fail closed on identity collision).
func discoverCommand(args []string, stdout, stderr io.Writer) int {
	fs, provider, location, config := newOperatorFlagSet("discover", stderr)
	classes := &repeatedFlag{}
	fs.Var(classes, "class", "scope class (repeatable; default: the discovery-effective scope of the realised estate)")
	collection := &repeatedFlag{}
	fs.Var(collection, "collection", "DM-8 collection accelerator class (repeatable; narrows the chain, never widens it)")
	id := fs.String("id", "", "discovery request identity (default: timestamp-derived, unique per execution)")
	flags, positional := partitionFlags(args, nil)
	if len(positional) != 0 {
		fmt.Fprintln(stderr, "DISCOVER: FAIL (usage) — discover takes no positional arguments")
		return 2
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	scope := classes.values
	if len(scope) == 0 {
		scope = defaultDiscoveryScope
	}
	requestID := *id
	defaulted := false
	if requestID == "" {
		requestID = fmt.Sprintf("discover-%s", time.Now().UTC().Format("20060102T150405.000000000"))
		defaulted = true
	}

	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "DISCOVER: FAIL (open): %v\n", err)
		return 1
	}
	defer s.Close()
	trace, err := addressing.RunChain(s.Store, addressing.ChainRequest{
		RequestID:        requestID,
		Classes:          scope,
		CollectionFilter: collection.values,
	}, s.Resolver)
	if err != nil {
		fmt.Fprintf(stderr, "DISCOVER: FAIL (chain): %v\n", err)
		return 1
	}
	if defaulted {
		fmt.Fprintf(stdout, "DISCOVER: request identity defaulted (timestamp-derived, unique per execution): %s\n", requestID)
	}
	fmt.Fprint(stdout, trace.Render())
	fmt.Fprintf(stdout, "DISCOVER: DONE (DM-1 chain executed and its discovery record persisted)\n")
	return 0
}

// lookupCommand realises lattice lookup (BL-X-6): canonical object-address
// enumeration over the opened session, filtered by an optional substring
// pattern matched against the address, class and identity. An empty result
// is an honest, disclosed enumeration outcome, never synthesised presence.
func lookupCommand(args []string, stdout, stderr io.Writer) int {
	fs, provider, location, config := newOperatorFlagSet("lookup", stderr)
	class := fs.String("class", "", "filter by declared register class")
	scheme := fs.String("scheme", "", "filter by knowledge scheme")
	flags, positional := partitionFlags(args, nil)
	if len(positional) > 1 {
		fmt.Fprintln(stderr, "LOOKUP: FAIL (usage) — lookup takes at most one pattern")
		return 2
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	pattern := ""
	if len(positional) == 1 {
		pattern = positional[0]
	}

	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "LOOKUP: FAIL (open): %v\n", err)
		return 1
	}
	defer s.Close()
	records, err := s.Resolver.LookupAddresses(*class, *scheme)
	if err != nil {
		fmt.Fprintf(stderr, "LOOKUP: FAIL: %v\n", err)
		return 1
	}
	matched := 0
	for _, rec := range records {
		if pattern != "" &&
			!strings.Contains(rec.Address, pattern) &&
			!strings.Contains(rec.Ref.Class, pattern) &&
			!strings.Contains(rec.Ref.ID, pattern) {
			continue
		}
		fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\n", rec.Address, rec.Ref.String(), rec.Family, rec.State)
		matched++
	}
	fmt.Fprintf(stdout, "LOOKUP: MATCHED %d of %d addressable records (active tips only; retired chains are located by resolution, not listed)\n",
		matched, len(records))
	return 0
}

// operatorAddressCommand dispatches the single-address operator commands
// (trace, verify, inspect, explain) after normalising the short colon form.
func operatorAddressCommand(op string, args []string, stdout, stderr io.Writer) int {
	fs, provider, location, config := newOperatorFlagSet(op, stderr)
	flags, positional := partitionFlags(args, nil)
	if len(positional) != 1 {
		fmt.Fprintf(stderr, "%s: FAIL (usage) — %s requires exactly one address (scheme://id or scheme:id)\n", strings.ToUpper(op), op)
		return 2
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	raw := positional[0]
	if canonical, normalised := normaliseObjectAddress(raw); normalised {
		fmt.Fprintf(stdout, "%s: short form %s normalised to %s (canonical rendering; disclosed, never silent)\n",
			strings.ToUpper(op), raw, canonical)
		raw = canonical
	}
	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "%s: FAIL (open): %v\n", strings.ToUpper(op), err)
		return 1
	}
	defer s.Close()
	switch op {
	case "trace":
		return addressTrace(s.Resolver, raw, stdout, stderr)
	case "verify":
		return addressVerify(s.Resolver, raw, stdout, stderr)
	case "inspect":
		return operatorInspect(s, raw, stdout, stderr)
	default:
		return operatorExplain(s, raw, stdout, stderr)
	}
}

// operatorInspect realises lattice inspect (BL-X-8): static address
// classification plus the live resolution summary over the opened session.
// Honest negative outcomes (visibility denial) are disclosed, never hidden.
func operatorInspect(s *operator.Session, raw string, stdout, stderr io.Writer) int {
	addr, fail := addressing.ParseAddress(raw)
	if fail != nil {
		fmt.Fprintf(stderr, "INSPECT: FAIL (address) — %s: %s\n", fail.Kind, fail.Detail)
		return 1
	}
	fmt.Fprintf(stdout, "INSPECT: %s\n", raw)
	fmt.Fprintf(stdout, "  kind: %s\n", addr.Kind)
	fmt.Fprintf(stdout, "  scheme: %s\n", addr.Scheme)
	fmt.Fprintf(stdout, "  plane: %s\n", addr.Plane)
	if addr.Kind != addressing.KindObject {
		fmt.Fprintf(stdout, "INSPECT: DONE (non-object address; classification only, no estate consultation)\n")
		return 0
	}
	outcome := s.Resolver.Resolve(raw)
	if outcome.Failure != nil {
		fmt.Fprintf(stdout, "  resolution: %s — %s\n", outcome.Failure.Kind, outcome.Failure.Detail)
		if outcome.Failure.Kind == addressing.FailureVisibilityDenied {
			fmt.Fprintf(stdout, "INSPECT: OUTCOME %s (honest negative; content withheld, nothing synthesised)\n", outcome.Failure.Kind)
			return 0
		}
		fmt.Fprintf(stderr, "INSPECT: FAIL (resolve) — %s\n", outcome.Failure.Detail)
		return 1
	}
	if outcome.Class != "" {
		fmt.Fprintf(stdout, "  class: %s\n", outcome.Class)
	}
	if outcome.Found && outcome.Ref != (store.RecordRef{}) {
		fmt.Fprintf(stdout, "  ref: %s\n", outcome.Ref.String())
		fmt.Fprintf(stdout, "  state: %s\n", outcome.State)
	}
	if outcome.Document != nil {
		fmt.Fprintf(stdout, "  document: %d bytes (B-7 gate held; content delivered)\n", len(outcome.Document))
	}
	fmt.Fprintf(stdout, "INSPECT: DONE (%s)\n", outcome.Kind)
	return 0
}

// operatorExplain realises lattice explain (BL-X-8): the full resolution
// procedure trace followed by the outcome legend. Explain is always
// successful as an explanation: refusals are explained, not hidden.
func operatorExplain(s *operator.Session, raw string, stdout, stderr io.Writer) int {
	outcome := s.Resolver.Resolve(raw)
	fmt.Fprintf(stdout, "EXPLAIN: %s\n", raw)
	for i, step := range outcome.Trace {
		fmt.Fprintf(stdout, "  step %d: %s\n", i+1, step)
	}
	if outcome.Failure != nil {
		fmt.Fprintf(stdout, "  terminal outcome: %s — %s\n", outcome.Failure.Kind, outcome.Failure.Detail)
	} else {
		fmt.Fprintf(stdout, "  terminal outcome: %s (state %s)\n", outcome.Kind, outcome.State)
	}
	fmt.Fprint(stdout, operatorLegend())
	fmt.Fprintf(stdout, "EXPLAIN: DONE (identity-first procedure; authority consulted before lookup, RG-1; addressability never confers authority, AM-7)\n")
	return 0
}

// operatorLegend renders the resolution-outcome legend (BL-X-8 review
// posture: an operator unfamiliar with the internals can read every outcome).
func operatorLegend() string {
	var b strings.Builder
	b.WriteString("  LEGEND — resolution outcomes:\n")
	b.WriteString("    " + string(addressing.FailureInvalidAddress) + ": the address rendering is not a lattice address\n")
	b.WriteString("    " + string(addressing.FailureAuthorityBoundary) + ": authority consultation refused the class (boundary preserved)\n")
	b.WriteString("    " + string(addressing.FailureNoAuthority) + ": no authority governs the address's class\n")
	b.WriteString("    " + string(addressing.FailureUnresolved) + ": the address is well-formed but locates nothing in this estate\n")
	b.WriteString("    " + string(addressing.FailureEstateInconsistent) + ": the estate is internally inconsistent; fail closed\n")
	b.WriteString("    " + string(addressing.FailureVisibilityDenied) + ": the record exists but the visibility gate withholds content (B-7; nothing is synthesised)\n")
	return b.String()
}

// renderFidelityCheck renders one fidelity check line.
func renderFidelityCheck(prefix string, c fidelity.Check, stdout io.Writer) {
	mark := "PASS"
	if !c.Pass {
		mark = "FAIL"
	}
	fmt.Fprintf(stdout, "%s %s — %s: %s\n", prefix, mark, c.Name, c.Detail)
}

// auditCommand realises lattice audit (BL-X-7): the fidelity walk (FID-*,
// F:13:2 instrument) executed against the opened runtime store —
// provider-independent, never the filesystem-only entry point.
func auditCommand(args []string, stdout, stderr io.Writer) int {
	fs, provider, location, config := newOperatorFlagSet("audit", stderr)
	flags, positional := partitionFlags(args, nil)
	if len(positional) != 0 {
		fmt.Fprintln(stderr, "AUDIT: FAIL (usage) — audit takes no positional arguments")
		return 2
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "AUDIT: FAIL (open): %v\n", err)
		return 1
	}
	defer s.Close()
	report, err := fidelity.RunAgainst(s.Store)
	if err != nil {
		fmt.Fprintf(stderr, "AUDIT: FAIL (fidelity walk): %v\n", err)
		return 1
	}
	for _, c := range report.Checks {
		renderFidelityCheck("AUDIT:", c, stdout)
	}
	fmt.Fprintf(stdout, "AUDIT: counters — classes walked %d, records walked %d, references checked %d, designation refs (informational) %d, trust surfaces scanned %d\n",
		report.ClassesWalked, report.RecordsWalked, report.ReferencesChecked, report.DesignationRefs, report.TrustSurfacesScanned)
	if !report.Pass {
		fmt.Fprintln(stderr, "AUDIT: FAIL — the estate fails the fidelity contract (FID)")
		return 1
	}
	fmt.Fprintf(stdout, "AUDIT: PASS (%d checks)\n", len(report.Checks))
	return 0
}

// validateCommand realises lattice validate (BL-X-7): the derived topology
// state is validated over the opened session (DT-6 conformance).
func validateCommand(args []string, stdout, stderr io.Writer) int {
	fs, provider, location, config := newOperatorFlagSet("validate", stderr)
	flags, positional := partitionFlags(args, nil)
	if len(positional) != 0 {
		fmt.Fprintln(stderr, "VALIDATE: FAIL (usage) — validate takes no positional arguments")
		return 2
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "VALIDATE: FAIL (open): %v\n", err)
		return 1
	}
	defer s.Close()
	state, err := topology.Derive(s.Store)
	if err != nil {
		fmt.Fprintf(stderr, "VALIDATE: FAIL (derive): %v\n", err)
		return 1
	}
	return topologyValidate(state, stdout, stderr)
}

// diagnosticsCommand realises lattice diagnostics (BL-X-7): the fidelity
// walk, the topology validation and the per-family estate census in one
// operator-readable report.
func diagnosticsCommand(args []string, stdout, stderr io.Writer) int {
	fs, provider, location, config := newOperatorFlagSet("diagnostics", stderr)
	flags, positional := partitionFlags(args, nil)
	if len(positional) != 0 {
		fmt.Fprintln(stderr, "DIAGNOSTICS: FAIL (usage) — diagnostics takes no positional arguments")
		return 2
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "DIAGNOSTICS: FAIL (open): %v\n", err)
		return 1
	}
	defer s.Close()

	fmt.Fprintln(stdout, "DIAGNOSTICS: fidelity (FID)")
	report, err := fidelity.RunAgainst(s.Store)
	if err != nil {
		fmt.Fprintf(stderr, "DIAGNOSTICS: FAIL (fidelity walk): %v\n", err)
		return 1
	}
	for _, c := range report.Checks {
		renderFidelityCheck("DIAGNOSTICS:", c, stdout)
	}
	fmt.Fprintln(stdout, "DIAGNOSTICS: topology (DT-6)")
	state, err := topology.Derive(s.Store)
	if err != nil {
		fmt.Fprintf(stderr, "DIAGNOSTICS: FAIL (derive): %v\n", err)
		return 1
	}
	validateReport := state.Validate()
	for _, c := range validateReport.Checks {
		mark := "PASS"
		if !c.Pass {
			mark = "FAIL"
		}
		fmt.Fprintf(stdout, "DIAGNOSTICS: %s — %s: %s\n", mark, c.Name, c.Detail)
	}
	census(s, "DIAGNOSTICS:", stdout)

	if !report.Pass {
		fmt.Fprintln(stderr, "DIAGNOSTICS: FAIL — the estate fails the fidelity contract (FID)")
		return 1
	}
	if !validateReport.Conformant {
		fmt.Fprintln(stderr, "DIAGNOSTICS: FAIL — the derived topology state is non-conformant")
		return 1
	}
	fmt.Fprintln(stdout, "DIAGNOSTICS: PASS")
	return 0
}

// census prints the per-family active-tip census over the session resolver.
func census(s *operator.Session, prefix string, stdout io.Writer) {
	records, err := s.Resolver.LookupAddresses("", "")
	if err != nil {
		fmt.Fprintf(stdout, "%s family census unavailable: %v\n", prefix, err)
		return
	}
	counts := map[string]int{}
	for _, rec := range records {
		counts[rec.Family]++
	}
	families := make([]string, 0, len(counts))
	for f := range counts {
		families = append(families, f)
	}
	sort.Strings(families)
	for _, f := range families {
		fmt.Fprintf(stdout, "%s family %-14s %d active\n", prefix, f, counts[f])
	}
	fmt.Fprintf(stdout, "%s estate total %d active addressable records\n", prefix, len(records))
}

// doctorCommand realises lattice doctor (BL-X-8): the operator's
// first-line health check. Every step is disclosed as PASS/FAIL; the command
// fails closed if any step fails.
func doctorCommand(args []string, stdout, stderr io.Writer) int {
	fs, provider, location, config := newOperatorFlagSet("doctor", stderr)
	flags, positional := partitionFlags(args, nil)
	if len(positional) != 0 {
		fmt.Fprintln(stderr, "DOCTOR: FAIL (usage) — doctor takes no positional arguments")
		return 2
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "DOCTOR: FAIL (open): %v\n", err)
		return 1
	}
	defer s.Close()

	cfg, cfgErr := operator.ResolveConfig(*provider, *location, *config)
	failed := cfgErr != nil
	if cfgErr != nil {
		fmt.Fprintf(stdout, "DOCTOR: FAIL — configuration resolution: %v\n", cfgErr)
	} else {
		fmt.Fprintf(stdout, "DOCTOR: PASS — configuration resolved (provider %s, location %s)\n", cfg.Provider, cfg.Location)
	}

	if s.Seam == nil {
		fmt.Fprintln(stdout, "DOCTOR: FAIL — registry seam absent")
		failed = true
	} else {
		fmt.Fprintf(stdout, "DOCTOR: PASS — registry seam constructed (register revision %d in force, RM-3)\n", s.Revision())
	}
	if s.Resolver == nil {
		fmt.Fprintln(stdout, "DOCTOR: FAIL — resolution engine absent")
		failed = true
	} else {
		fmt.Fprintln(stdout, "DOCTOR: PASS — resolution engine constructed (addressability, AM-7)")
	}
	state, err := topology.Derive(s.Store)
	if err != nil {
		fmt.Fprintf(stdout, "DOCTOR: FAIL — topology derivation: %v\n", err)
		failed = true
	} else {
		validateReport := state.Validate()
		for _, c := range validateReport.Checks {
			mark := "PASS"
			if !c.Pass {
				mark = "FAIL"
				failed = true
			}
			fmt.Fprintf(stdout, "DOCTOR: %s — topology %s: %s\n", mark, c.Name, c.Detail)
		}
	}
	report, err := fidelity.RunAgainst(s.Store)
	if err != nil {
		fmt.Fprintf(stdout, "DOCTOR: FAIL — fidelity walk: %v\n", err)
		failed = true
	} else {
		for _, c := range report.Checks {
			mark := "PASS"
			if !c.Pass {
				mark = "FAIL"
				failed = true
			}
			fmt.Fprintf(stdout, "DOCTOR: %s — fidelity %s: %s\n", mark, c.Name, c.Detail)
		}
	}
	census(s, "DOCTOR:", stdout)
	if failed {
		fmt.Fprintln(stderr, "DOCTOR: FAIL — one or more health steps failed; the estate is not healthy")
		return 1
	}
	fmt.Fprintln(stdout, "DOCTOR: PASS — provider, seam, resolver, topology and fidelity estate healthy")
	return 0
}

// statusCommand realises lattice status (BL-X-8): the provider posture, the
// register revision in force and the per-family active-tip census.
func statusCommand(args []string, stdout, stderr io.Writer) int {
	fs, provider, location, config := newOperatorFlagSet("status", stderr)
	flags, positional := partitionFlags(args, nil)
	if len(positional) != 0 {
		fmt.Fprintln(stderr, "STATUS: FAIL (usage) — status takes no positional arguments")
		return 2
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	cfg, err := operator.ResolveConfig(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "STATUS: FAIL (configuration): %v\n", err)
		return 1
	}
	s, err := openOperatorSession(*provider, *location, *config)
	if err != nil {
		fmt.Fprintf(stderr, "STATUS: FAIL (open): %v\n", err)
		return 1
	}
	defer s.Close()
	fmt.Fprintf(stdout, "STATUS: provider %s\n", cfg.Provider)
	fmt.Fprintf(stdout, "STATUS: location %s\n", cfg.Location)
	fmt.Fprintf(stdout, "STATUS: register revision %d (RM-3)\n", s.Revision())
	census(s, "STATUS:", stdout)
	return 0
}
