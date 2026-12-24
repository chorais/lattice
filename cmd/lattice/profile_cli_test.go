package main

// CLI-level acceptance evidence for CLI/CI-1.2 (AUTHORITY-ECOS-F-18-CLI-CI-
// SECURITY-FOUNDATION-IMPLEMENTATION-01 + the binding checklist/matrix
// direction): global --profile selection is explicit, deterministic and
// fail-closed, profile management never discloses secret material, and the
// established exit-code and error conventions are preserved. Each test names
// the checklist/matrix cases it dispositions (CK, PROF, NEG, CLI-T, CI-T).

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/profile"
)

// newProfileRoot establishes one shared isolated profile root for the whole
// test and returns its path. Profile state must persist across multiple
// run() invocations within a test (create → revoke → select, and so on), so
// the override is set exactly once per test and every subsequent invocation
// resolves the same root. t.Setenv holds until the test completes; the root
// lives in the OS temp tree, outside any repository (PROF-02, PROF-09
// posture). Single-invocation tests may use runIsolated instead.
func newProfileRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv(profile.EnvHome, root)
	return root
}

// runIsolated executes run() with a fresh isolated profile root and returns
// the exit code and captured streams. Use it only for tests that perform a
// single invocation; multi-step tests must use newProfileRoot so state
// persists across invocations.
func runIsolated(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	newProfileRoot(t)
	return runCapture(t, args...)
}

// createProfile provisions one profile through the CLI against the shared
// profile root established by newProfileRoot. An optional lifetime overrides
// the DefaultExpiry default.
func createProfile(t *testing.T, name string, expiresIn ...time.Duration) {
	t.Helper()
	// Flags precede the positional name: Go flag parsing stops at the first
	// non-flag argument.
	args := []string{"profile", "create"}
	if len(expiresIn) == 1 && expiresIn[0] != profile.DefaultExpiry {
		args = append(args, "-expires-in", expiresIn[0].String())
	}
	args = append(args, name)
	code, stdout, stderr := runCapture(t, args...)
	if code != 0 {
		t.Fatalf("profile create %q: exit %d, stderr %q", name, code, stderr)
	}
	if !strings.Contains(stdout, "PROFILE CREATED: "+name) {
		t.Fatalf("create output missing banner: %q", stdout)
	}
}

// noSecretOutput asserts the standing no-disclosure posture over both
// streams (PROF-08, CK-25, CLI-T06).
func noSecretOutput(t *testing.T, stdout, stderr string) {
	t.Helper()
	for _, s := range []string{stdout, stderr} {
		if strings.Contains(s, identity.SecretPrefix) {
			t.Fatalf("credential material shape disclosed in output: %q", s)
		}
	}
}

// CLI-T01: an existing command works exactly as before without any profile
// selection — no implicit default profile exists (design of record).
func TestExistingCommandWithoutProfile(t *testing.T) {
	location := t.TempDir()
	code, stdout, stderr := runCapture(t, "capabilities", "-provider", "filesystem", "-location", location)
	if code != 0 {
		t.Fatalf("capabilities without profile: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "PROVIDER: filesystem") {
		t.Fatalf("unexpected capabilities output: %q", stdout)
	}
}

// PROF-03, CLI-T03, CK-19: explicit --profile selection resolves the named
// identity context and the command executes; without the flag the same
// command runs unauthenticated exactly as before.
func TestExplicitProfileSelectionRoundTrip(t *testing.T) {
	newProfileRoot(t)
	createProfile(t, "dev")
	location := t.TempDir()
	plain := []string{"capabilities", "-provider", "filesystem", "-location", location}
	withProfile := append([]string{"--profile", "dev"}, plain...)

	codeA, outA, errA := runCapture(t, plain...)
	if codeA != 0 {
		t.Fatalf("unprofiled capabilities: exit %d, stderr %q", codeA, errA)
	}
	codeB, outB, errB := runCapture(t, withProfile...)
	if codeB != 0 {
		t.Fatalf("--profile capabilities: exit %d, stderr %q", codeB, errB)
	}
	// CLI-T07: profile selection changes the identity context, never the
	// command semantics — identical output.
	if outA != outB {
		t.Fatalf("profile selection altered command semantics:\nplain: %q\nprofiled: %q", outA, outB)
	}
	noSecretOutput(t, outB, errB)
}

// PROF-04, NEG-01, CK-21: a missing profile fails closed with the
// established runtime-refusal convention; there is no fallback.
func TestMissingProfileRefusedAtCLI(t *testing.T) {
	location := t.TempDir()
	code, stdout, stderr := runIsolated(t, "--profile", "absent", "capabilities", "-provider", "filesystem", "-location", location)
	if code != 1 {
		t.Fatalf("missing profile exit = %d, want 1", code)
	}
	if !strings.Contains(stderr, "LATTICE: FAIL (profile)") {
		t.Fatalf("missing established refusal banner: %q", stderr)
	}
	if stdout != "" {
		t.Fatalf("refused command produced stdout: %q", stdout)
	}
}

// CLI-T05, CK-22: profile-selection usage violations exit 2 with the
// established convention; the bare word "profile" is the management
// subcommand, never a selection.
func TestProfileSelectionUsageErrors(t *testing.T) {
	cases := [][]string{
		{"--profile"},                        // missing value
		{"--profile", "a", "--profile", "b"}, // duplicate
		{"--profile="},                       // empty =-value
		{"--profile", " "},                   // blank value
		{"-profile", "a", "--profile=b"},     // duplicate across spellings
	}
	for _, args := range cases {
		code, _, stderr := runIsolated(t, args...)
		if code != 2 {
			t.Fatalf("usage violation %v exit = %d, want 2", args, code)
		}
		if !strings.Contains(stderr, "LATTICE: FAIL (usage)") {
			t.Fatalf("usage violation %v missing banner: %q", args, stderr)
		}
	}
	// The bare word is the management subcommand: a usage error, not a
	// profile resolution refusal.
	code, _, stderr := runIsolated(t, "profile")
	if code != 2 || !strings.Contains(stderr, "LATTICE: FAIL (usage)") {
		t.Fatalf("bare profile subcommand exit = %d, stderr %q", code, stderr)
	}
}

// PROF-08, CK-25, CLI-T06: no profile management output — including usage
// text — ever contains credential material.
func TestNoCredentialMaterialInCLIOutput(t *testing.T) {
	newProfileRoot(t)
	createProfile(t, "quiet")
	code, stdout, stderr := runCapture(t, "profile", "show", "quiet")
	if code != 0 {
		t.Fatalf("profile show: exit %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "status:      active") {
		t.Fatalf("show must disclose effective status: %q", stdout)
	}
	noSecretOutput(t, stdout, stderr)
	code, stdout, stderr = runCapture(t, "profile", "rotate", "quiet")
	if code != 0 {
		t.Fatalf("profile rotate: exit %d, stderr %q", code, stderr)
	}
	noSecretOutput(t, stdout, stderr)
	usageStderr := func() string {
		var b bytes.Buffer
		usage(&b)
		return b.String()
	}()
	if strings.Contains(usageStderr, identity.SecretPrefix) {
		t.Fatal("usage text discloses credential material shape")
	}
}

// NEG-03, PROF-05, CK-35: revoked credentials fail closed through the CLI,
// and a double revocation propagates the F18-1 refusal instead of being
// silently absorbed.
func TestRevokedProfileRefusedAtCLI(t *testing.T) {
	newProfileRoot(t)
	createProfile(t, "revoked")
	code, _, stderr := runCapture(t, "profile", "revoke", "revoked")
	if code != 0 {
		t.Fatalf("revoke: exit %d, stderr %q", code, stderr)
	}
	location := t.TempDir()
	code, _, stderr = runCapture(t, "--profile", "revoked", "capabilities", "-provider", "filesystem", "-location", location)
	if code != 1 || !strings.Contains(stderr, "LATTICE: FAIL (profile)") {
		t.Fatalf("revoked profile must fail closed: exit %d, stderr %q", code, stderr)
	}
	// Double revocation is refused, never absorbed.
	code, _, stderr = runCapture(t, "profile", "revoke", "revoked")
	if code != 1 || !strings.Contains(stderr, "LATTICE: FAIL (profile)") {
		t.Fatalf("double revocation must be refused: exit %d, stderr %q", code, stderr)
	}
	// The owner-side view still discloses the terminal state.
	code, stdout, stderr := runCapture(t, "profile", "show", "revoked")
	if code != 0 || !strings.Contains(stdout, "status:      revoked") {
		t.Fatalf("show must disclose revoked state: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// PROF-05: expired credentials fail closed through the CLI (real process
// clock, short lifetime).
func TestExpiredProfileRefusedAtCLI(t *testing.T) {
	newProfileRoot(t)
	createProfile(t, "brief", time.Second)
	time.Sleep(1200 * time.Millisecond)
	location := t.TempDir()
	code, _, stderr := runCapture(t, "--profile", "brief", "capabilities", "-provider", "filesystem", "-location", location)
	if code != 1 || !strings.Contains(stderr, "LATTICE: FAIL (profile)") {
		t.Fatalf("expired profile must fail closed: exit %d, stderr %q", code, stderr)
	}
}

// NEG-04: a suspended principal fails closed through the CLI. The
// suspension is applied through the profile's real F18-1 identity store —
// the same store the CLI resolves — never through a test-side shortcut.
func TestSuspendedProfileRefusedAtCLI(t *testing.T) {
	root := newProfileRoot(t)
	createProfile(t, "suspended")
	st, err := identity.OpenIdentityStore(filepath.Join(root, "identities", "suspended"))
	if err != nil {
		t.Fatalf("open profile identity store: %v", err)
	}
	if _, err := st.SetPrincipalStatus(profile.PrincipalID("suspended"), identity.StatusSuspended, profile.PrincipalID("suspended")); err != nil {
		t.Fatalf("suspend principal: %v", err)
	}
	location := t.TempDir()
	code, _, stderr := runCapture(t, "--profile", "suspended", "capabilities", "-provider", "filesystem", "-location", location)
	if code != 1 || !strings.Contains(stderr, "LATTICE: FAIL (profile)") {
		t.Fatalf("suspended principal must fail closed: exit %d, stderr %q", code, stderr)
	}
	noSecretOutput(t, "", stderr)
}

// NEG-07, TM-02: no bypass-shaped environment variable changes CLI refusal
// behaviour.
func TestNoBypassAtCLI(t *testing.T) {
	newProfileRoot(t)
	createProfile(t, "nobypass")
	code, _, stderr := runCapture(t, "profile", "revoke", "nobypass")
	if code != 0 {
		t.Fatalf("revoke: exit %d, stderr %q", code, stderr)
	}
	location := t.TempDir()
	for _, key := range []string{"LATTICE_PROFILE_BYPASS", "LATTICE_SKIP_AUTH", "LATTICE_INSECURE", "LATTICE_TEST_MODE"} {
		t.Setenv(key, "1")
		code, _, stderr := runCapture(t, "--profile", "nobypass", "capabilities", "-provider", "filesystem", "-location", location)
		if code != 1 || !strings.Contains(stderr, "LATTICE: FAIL (profile)") {
			t.Fatalf("bypass variable %s changed refusal behaviour: exit %d, stderr %q", key, code, stderr)
		}
	}
}

// CI-T12, NEG-12, CK-47: a broken profile root fails closed through the CLI
// with no partial material and no privileged fallback.
func TestBrokenRootFailsClosedAtCLI(t *testing.T) {
	bogus := filepath.Join(t.TempDir(), "not-a-directory")
	if err := os.WriteFile(bogus, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	t.Setenv(profile.EnvHome, bogus)
	var stdout, stderr bytes.Buffer
	if code := run([]string{"profile", "create", "x"}, &stdout, &stderr); code != 1 {
		t.Fatalf("create over file root: exit %d, stderr %q", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(bogus, "profiles", "x.yaml")); err == nil {
		t.Fatal("failed provisioning left metadata behind")
	}
	if code := run([]string{"--profile", "x", "capabilities"}, &stdout, &stderr); code != 1 {
		t.Fatalf("selection over broken root: exit %d, stderr %q", code, stderr.String())
	}
}

// CK-14: deletion is guarded and removes exactly the named profile.
func TestProfileDeleteGuard(t *testing.T) {
	newProfileRoot(t)
	createProfile(t, "doomed")
	createProfile(t, "keeper")
	code, _, stderr := runCapture(t, "profile", "delete", "doomed")
	if code != 2 || !strings.Contains(stderr, "LATTICE: FAIL (usage)") {
		t.Fatalf("unguarded delete exit = %d, stderr %q", code, stderr)
	}
	code, _, stderr = runCapture(t, "profile", "delete", "-yes", "doomed")
	if code != 0 {
		t.Fatalf("guarded delete: exit %d, stderr %q", code, stderr)
	}
	code, _, stderr = runCapture(t, "profile", "show", "doomed")
	if code != 1 {
		t.Fatalf("deleted profile show must fail closed: exit %d, stderr %q", code, stderr)
	}
	code, stdout, stderr := runCapture(t, "profile", "show", "keeper")
	if code != 0 || !strings.Contains(stdout, "PROFILE: keeper") {
		t.Fatalf("unrelated profile disturbed by deletion: exit %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

// CK-16, NEG-02: malformed metadata fails closed through the CLI.
func TestMalformedProfileRefusedAtCLI(t *testing.T) {
	root := newProfileRoot(t)
	createProfile(t, "broken")
	if err := os.WriteFile(filepath.Join(root, "profiles", "broken.yaml"), []byte("{{{ not yaml"), 0o600); err != nil {
		t.Fatalf("write garbage: %v", err)
	}
	location := t.TempDir()
	code, _, stderr := runCapture(t, "--profile", "broken", "capabilities", "-provider", "filesystem", "-location", location)
	if code != 1 || !strings.Contains(stderr, "LATTICE: FAIL (profile)") {
		t.Fatalf("malformed metadata must fail closed: exit %d, stderr %q", code, stderr)
	}
	code, _, stderr = runCapture(t, "profile", "list")
	if code != 1 {
		t.Fatalf("listing over malformed metadata must fail closed: exit %d, stderr %q", code, stderr)
	}
}
