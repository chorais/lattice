package main

// The profile subcommand estate realises CLI/CI-1.1/1.2 local profile
// management (AUTHORITY-ECOS-F-18-CLI-CI-SECURITY-FOUNDATION-IMPLEMENTATION-01
// §2.1/§2.2): ~/.lattice as the user-local configuration root, named
// developer test identities with independently generated credentials, and
// explicit fail-closed lifecycle operations. Profile selection changes an
// identity context; it never grants authority (WS-B-3). No profile
// operation ever prints secret material (PROF-08, CK-25).

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/profile"
)

// profileSubcommands is the closed subcommand set of the profile estate.
const profileSubcommands = "list, create, show, delete, revoke, rotate"

// openProfileRoot resolves the profile root for a profile subcommand. The
// working directory is the process working directory; boundary refusals are
// typed ET-1 and fail closed (CK-17, NEG-09).
func openProfileRoot() (profile.Root, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return profile.Root{}, err
	}
	return profile.ResolveRoot(cwd)
}

// profileCommand dispatches the local profile estate.
func profileCommand(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintf(stderr, "LATTICE: FAIL (usage) — profile requires a subcommand (%s)\n", profileSubcommands)
		return 2
	}
	switch args[0] {
	case "list":
		return profileListCommand(args[1:], stdout, stderr)
	case "create":
		return profileCreateCommand(args[1:], stdout, stderr)
	case "show":
		return profileShowCommand(args[1:], stdout, stderr)
	case "delete":
		return profileDeleteCommand(args[1:], stdout, stderr)
	case "revoke":
		return profileRevokeCommand(args[1:], stdout, stderr)
	case "rotate":
		return profileRotateCommand(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "LATTICE: FAIL (usage) — unknown profile subcommand %q; expected %s\n", args[0], profileSubcommands)
		return 2
	}
}

// profileListCommand lists every profile in the resolved root. Listing is
// read-only: an absent root lists empty and is never materialised.
func profileListCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profile list", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — profile list takes no arguments")
		return 2
	}
	r, err := openProfileRoot()
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	metas, err := r.List()
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	for _, m := range metas {
		fmt.Fprintf(stdout, "%s\t%s\t%s\t%s\t%s\n", m.Name, m.Environment, m.PrincipalID, m.CredentialID, m.ExpiresAt.UTC().Format(time.RFC3339))
	}
	fmt.Fprintf(stdout, "PROFILES: %d\n", len(metas))
	return 0
}

// profileCreateCommand establishes a new profile with an independently
// generated developer test identity. The revealed-once secret is written to
// its credential file and is never printed (PROF-08).
func profileCreateCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profile create", flag.ContinueOnError)
	fs.SetOutput(stderr)
	environment := fs.String("environment", profile.DefaultEnvironment, "explicit environment binding (default: test)")
	expiresIn := fs.Duration("expires-in", profile.DefaultExpiry, "credential lifetime (default: 720h)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — profile create requires exactly one profile name")
		return 2
	}
	name := fs.Arg(0)
	r, err := openProfileRoot()
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	meta, err := r.Create(name, profile.CreateOptions{
		Environment: *environment,
		ExpiresIn:   *expiresIn,
		Now:         time.Now(),
	})
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	// The secret material is never printed; its storage path is disclosed
	// so the operator can protect it (PROF-08, CK-25).
	fmt.Fprintf(stdout, "PROFILE CREATED: %s\n", meta.Name)
	fmt.Fprintf(stdout, "  environment: %s\n", meta.Environment)
	fmt.Fprintf(stdout, "  principal:   %s\n", meta.PrincipalID)
	fmt.Fprintf(stdout, "  credential:  %s\n", meta.CredentialID)
	fmt.Fprintf(stdout, "  secret path: %s\n", r.SecretPath(meta.Name))
	fmt.Fprintf(stdout, "  expires:     %s\n", meta.ExpiresAt.UTC().Format(time.RFC3339))
	return 0
}

// profileShowCommand prints the non-secret metadata of one profile together
// with its credential's effective status read from the profile's identity
// store — the owner-side view that keeps resolution refusals uniform while
// still disclosing terminal state to the local operator (design of record).
func profileShowCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profile show", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — profile show requires exactly one profile name")
		return 2
	}
	name := fs.Arg(0)
	r, err := openProfileRoot()
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	meta, err := r.Load(name)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	now := time.Now()
	status, err := credentialStatus(r, name, meta.CredentialID, now)
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "PROFILE: %s\n", meta.Name)
	fmt.Fprintf(stdout, "  environment: %s\n", meta.Environment)
	fmt.Fprintf(stdout, "  principal:   %s\n", meta.PrincipalID)
	fmt.Fprintf(stdout, "  credential:  %s\n", meta.CredentialID)
	fmt.Fprintf(stdout, "  scopes:      %s\n", joinScopes(meta.Scopes))
	fmt.Fprintf(stdout, "  status:      %s\n", status)
	fmt.Fprintf(stdout, "  created:     %s\n", meta.CreatedAt.UTC().Format(time.RFC3339))
	fmt.Fprintf(stdout, "  expires:     %s\n", meta.ExpiresAt.UTC().Format(time.RFC3339))
	return 0
}

// credentialStatus computes the effective credential status from the real
// identity store: revoked beats expired beats active.
func credentialStatus(r profile.Root, name, credentialID string, now time.Time) (string, error) {
	st, err := identity.OpenIdentityStore(filepath.Join(r.Dir(), "identities", name))
	if err != nil {
		return "", err
	}
	record, err := st.GetCredential(credentialID)
	if err != nil {
		return "", err
	}
	if record.Status == identity.CredentialStatusRevoked {
		return "revoked", nil
	}
	if !record.ExpiresAt.After(now) {
		return "expired", nil
	}
	return "active", nil
}

// profileDeleteCommand destroys a profile after first revoking its
// credential. Deletion is destructive and requires explicit confirmation;
// revocation (auditable) is the non-destructive alternative (CK-14).
func profileDeleteCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profile delete", flag.ContinueOnError)
	fs.SetOutput(stderr)
	yes := fs.Bool("yes", false, "confirm the destructive deletion")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — profile delete requires exactly one profile name")
		return 2
	}
	if !*yes {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — profile delete is destructive; confirm with -yes (use profile revoke for the auditable non-destructive alternative)")
		return 2
	}
	name := fs.Arg(0)
	r, err := openProfileRoot()
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	if err := r.Delete(name, time.Now()); err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "PROFILE DELETED: %s\n", name)
	return 0
}

// profileRevokeCommand revokes the profile credential fail closed. The
// profile material is kept so the operator can inspect the terminal state.
func profileRevokeCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profile revoke", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — profile revoke requires exactly one profile name")
		return 2
	}
	name := fs.Arg(0)
	r, err := openProfileRoot()
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	if err := r.Revoke(name, time.Now()); err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "PROFILE REVOKED: %s\n", name)
	return 0
}

// profileRotateCommand rotates the profile credential within its expiry
// ceiling: the predecessor dies with the rotation and the successor never
// extends validity (PROF-07, TM-15). The new secret is never printed.
func profileRotateCommand(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("profile rotate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "LATTICE: FAIL (usage) — profile rotate requires exactly one profile name")
		return 2
	}
	name := fs.Arg(0)
	r, err := openProfileRoot()
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	meta, err := r.Rotate(name, time.Now())
	if err != nil {
		fmt.Fprintf(stderr, "LATTICE: FAIL (profile): %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "PROFILE ROTATED: %s\n", meta.Name)
	fmt.Fprintf(stdout, "  credential:  %s\n", meta.CredentialID)
	fmt.Fprintf(stdout, "  secret path: %s\n", r.SecretPath(meta.Name))
	fmt.Fprintf(stdout, "  expires:     %s\n", meta.ExpiresAt.UTC().Format(time.RFC3339))
	return 0
}

func joinScopes(scopes []string) string {
	out := ""
	for i, s := range scopes {
		if i > 0 {
			out += ","
		}
		out += s
	}
	return out
}
