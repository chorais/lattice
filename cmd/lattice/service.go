package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/profile"
	"github.com/chorais/lattice/internal/service"
)

// serviceCommand implements the F18-3 CLI/CI-2 service surface:
//
//	lattice --profile NAME service call -endpoint URL [-mode M] [-delegation ID]
//
// The surface is credential-bearing and protected: it requires the
// explicit global --profile selection (CLI-T02 — the CLI/CI-1 deferred
// obligation, activated here) and the profile's credential material is
// presented to the declared service boundary, which performs the F18-1
// authentication itself (TS-15). No default profile exists and no
// endpoint is implied: every undeclared surface fails closed.
//
// Exit codes preserve the established CLI contracts: 0 on an accepted
// call, 1 on any fail-closed refusal, 2 on usage errors.
func serviceCommand(profileName string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "call" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — service supports: call")
		return 2
	}
	fs := flag.NewFlagSet("service call", flag.ContinueOnError)
	fs.SetOutput(stderr)
	endpoint := fs.String("endpoint", "", "attribution endpoint URL of the declared service boundary")
	mode := fs.String("mode", "", "execution mode (as-service default; on-behalf-of-user requires -delegation)")
	delegation := fs.String("delegation", "", "leaf delegation identity for on-behalf-of-user execution")
	if err := fs.Parse(args[1:]); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — service call takes flags only")
		return 2
	}

	// CLI-T02: the service surface is a protected command. Without an
	// explicit profile selection it refuses rather than falling back to
	// any implicit or default credential source.
	if profileName == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (service): the service surface is credential-bearing and requires an explicit --profile selection; no default profile exists (CLI-T02)")
		return 1
	}
	if strings.TrimSpace(*endpoint) == "" {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — service call requires -endpoint")
		return 2
	}

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (service): %v\n", err)
		return 1
	}
	root, err := profile.ResolveRoot(cwd)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (service): %v\n", err)
		return 1
	}
	// The profile's secret material is read through the identical
	// presence, permission and format checks as resolution — there is no
	// weaker read path. The secret is held only in memory for the single
	// call below and is never printed (ATTR-04).
	_, secret, err := root.ResolveSecret(profileName)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (service): %v\n", err)
		return 1
	}

	client, err := service.NewClient(service.ClientConfig{Endpoint: *endpoint, Timeout: 10 * time.Second})
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (service): %v\n", err)
		return 1
	}
	attr, refusal, err := client.Call(service.CallOptions{
		Secret:       secret,
		Mode:         *mode,
		DelegationID: *delegation,
	})
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (service): %v\n", err)
		return 1
	}
	if refusal != nil {
		disposition := refusal.Disposition
		if disposition == "" {
			disposition = fmt.Sprintf("http %d", refusal.HTTPStatus)
		}
		fmt.Fprintf(stderr, "LATTICE: FAIL (service): refused (%s)\n", disposition)
		return 1
	}

	// Attribution summary only: the secret is never echoed (ATTR-04).
	fmt.Fprintf(stdout, "LATTICE: SERVICE — attribution\n")
	fmt.Fprintf(stdout, "execution-mode: %s\n", attr.ExecutionMode)
	fmt.Fprintf(stdout, "calling-principal: %s\n", attr.CallingPrincipalID)
	fmt.Fprintf(stdout, "credential: %s\n", attr.CredentialID)
	fmt.Fprintf(stdout, "acting-principal: %s\n", attr.ActingPrincipalID)
	if attr.DelegatingPrincipalID != "" {
		fmt.Fprintf(stdout, "delegating-principal: %s\n", attr.DelegatingPrincipalID)
	}
	if attr.DelegationID != "" {
		fmt.Fprintf(stdout, "delegation: %s\n", attr.DelegationID)
	}
	fmt.Fprintf(stdout, "effective-scopes: %s\n", strings.Join(attr.EffectiveScopes, ","))
	return 0
}
