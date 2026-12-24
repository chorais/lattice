package main

// F18-3 CLI/CI-2 integration evidence (INT-01..06 of the 46-case test
// matrix, AUTHORITY-ECOS-F-18-F18-3-TEST-MATRIX-01). INT-01 discharges the
// deferred TS-15 obligation (real authenticated CLI-to-service
// integration) and INT-02 discharges the deferred CLI-T02 obligation
// (protected commands require valid profiles). Neither is recorded as
// passing in any earlier milestone; both are activated here.

import (
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/profile"
	"github.com/chorais/lattice/internal/service"
	"github.com/chorais/lattice/internal/trustfabric"
)

// intService starts one F18-3 service foundation over the named profile's
// own identity store, with governance grants confined to the profile
// principal and any additional delegating principals declared by the test.
// Trust and audit roots are separate record domains (storage-separation
// posture). Returns the attribution endpoint URL.
func intService(t *testing.T, profileName string, extraGrantIDs ...string) string {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root, err := profile.ResolveRoot(cwd)
	if err != nil {
		t.Fatalf("resolve profile root: %v", err)
	}
	is, err := identity.OpenIdentityStore(filepath.Join(root.Dir(), "identities", profileName))
	if err != nil {
		t.Fatalf("open profile identity store: %v", err)
	}
	ts, err := trustfabric.OpenTrustStore(t.TempDir())
	if err != nil {
		t.Fatalf("open trust store: %v", err)
	}
	grants := func(pid string) []string {
		if pid == profile.PrincipalID(profileName) {
			return []string{profile.ScopeTest}
		}
		for _, e := range extraGrantIDs {
			if pid == e {
				return []string{profile.ScopeTest}
			}
		}
		return nil
	}
	svc, err := service.New(service.Config{
		Environment:      service.EnvTest,
		BindAddress:      "127.0.0.1:0",
		IdentityStore:    is,
		TrustStore:       ts,
		GovernanceGrants: grants,
		AuditRoot:        t.TempDir(),
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	ln, err := net.Listen("tcp", svc.BindAddress())
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := &http.Server{Handler: svc.Handler()}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	return "http://" + ln.Addr().String() + service.PathAttribution
}

// profileSecret reads the profile secret through the identical resolution
// path the service command uses, for disclosure assertions only.
func profileSecret(t *testing.T, name string) string {
	t.Helper()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root, err := profile.ResolveRoot(cwd)
	if err != nil {
		t.Fatalf("resolve profile root: %v", err)
	}
	_, secret, err := root.ResolveSecret(name)
	if err != nil {
		t.Fatalf("resolve secret: %v", err)
	}
	return secret
}

// intCall invokes the service surface through the CLI.
func intCall(t *testing.T, name, endpoint string, extra ...string) (int, string, string) {
	t.Helper()
	args := []string{"--profile", name, "service", "call", "-endpoint", endpoint}
	args = append(args, extra...)
	return runCapture(t, args...)
}

// TestINT01AuthenticatedServiceRoundTripTS15 — INT-01 / TS-15 (activated):
// a profile credential performs a real authenticated CLI-to-service round
// trip and the attribution is summarised without secret material.
func TestINT01AuthenticatedServiceRoundTripTS15(t *testing.T) {
	newProfileRoot(t)
	const name = "int01"
	createProfile(t, name)
	endpoint := intService(t, name)

	code, stdout, stderr := intCall(t, name, endpoint)
	if code != 0 {
		t.Fatalf("authenticated round trip: exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "LATTICE: SERVICE — attribution") ||
		!strings.Contains(stdout, "execution-mode: as-service") ||
		!strings.Contains(stdout, "calling-principal: "+profile.PrincipalID(name)) ||
		!strings.Contains(stdout, "effective-scopes: "+profile.ScopeTest) {
		t.Fatalf("attribution summary is not the accepted round trip: %q", stdout)
	}
	if strings.Contains(stdout, profileSecret(t, name)) ||
		strings.Contains(stderr, profileSecret(t, name)) {
		t.Fatalf("CLI round-trip output carries credential material (ATTR-04)")
	}
}

// TestINT02ProtectedServiceCommandRequiresProfileCLI_T02 — INT-02 /
// CLI-T02 (activated): the credential-bearing service surface without an
// explicit profile selection refuses; no default credential source exists.
func TestINT02ProtectedServiceCommandRequiresProfileCLI_T02(t *testing.T) {
	newProfileRoot(t)
	const name = "int02"
	createProfile(t, name)
	endpoint := intService(t, name)

	code, _, stderr := runCapture(t, "service", "call", "-endpoint", endpoint)
	if code != 1 {
		t.Fatalf("service without --profile: exit %d, want 1", code)
	}
	if !strings.Contains(stderr, "CLI-T02") || !strings.Contains(stderr, "explicit --profile") {
		t.Fatalf("refusal does not name the protected-surface obligation: %q", stderr)
	}

	// Usage errors preserve the established exit-2 convention.
	code, _, stderr = runCapture(t, "service", "wobble")
	if code != 2 || !strings.Contains(stderr, "LATTICE: FAIL (usage)") {
		t.Fatalf("service usage error: exit %d stderr %q", code, stderr)
	}
}

// TestINT03DelegatedExecutionThroughCLI — INT-03: a developer test
// identity executes on behalf of a delegating user through the CLI in
// test mode, with the delegation attribution summarised.
func TestINT03DelegatedExecutionThroughCLI(t *testing.T) {
	newProfileRoot(t)
	const name = "int03"
	const delegator = "lattice-delegator-int03"
	createProfile(t, name)

	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root, err := profile.ResolveRoot(cwd)
	if err != nil {
		t.Fatalf("resolve profile root: %v", err)
	}
	is, err := identity.OpenIdentityStore(filepath.Join(root.Dir(), "identities", name))
	if err != nil {
		t.Fatalf("open profile identity store: %v", err)
	}
	if _, err := is.CreatePrincipal(identity.Principal{ID: delegator, Kind: identity.KindUser, Status: identity.StatusActive}); err != nil {
		t.Fatalf("create delegator: %v", err)
	}
	ts, err := trustfabric.OpenTrustStore(t.TempDir())
	if err != nil {
		t.Fatalf("open trust store: %v", err)
	}
	now := time.Now().UTC()
	if _, err := ts.IssueDelegation(is, trustfabric.DelegationOptions{
		ID:           "del-int03",
		DelegatorID:  delegator,
		ActingID:     profile.PrincipalID(name),
		Capabilities: []string{profile.ScopeTest},
		IssuedBy:     delegator,
		IssuedAt:     now,
		ExpiresAt:    now.Add(time.Hour),
	}); err != nil {
		t.Fatalf("issue delegation: %v", err)
	}

	// The service is wired to the same trust store the delegation was
	// issued into, so the chain of record is the one under test.
	grants := func(pid string) []string {
		if pid == profile.PrincipalID(name) || pid == delegator {
			return []string{profile.ScopeTest}
		}
		return nil
	}
	svc, err := service.New(service.Config{
		Environment:      service.EnvTest,
		BindAddress:      "127.0.0.1:0",
		IdentityStore:    is,
		TrustStore:       ts,
		GovernanceGrants: grants,
		AuditRoot:        t.TempDir(),
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	ln, err := net.Listen("tcp", svc.BindAddress())
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := &http.Server{Handler: svc.Handler()}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	endpoint := "http://" + ln.Addr().String() + service.PathAttribution

	code, stdout, stderr := intCall(t, name, endpoint,
		"-mode", "on-behalf-of-user", "-delegation", "del-int03")
	if code != 0 {
		t.Fatalf("delegated CLI execution: exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "execution-mode: on-behalf-of-user") ||
		!strings.Contains(stdout, "acting-principal: "+profile.PrincipalID(name)) ||
		!strings.Contains(stdout, "delegating-principal: "+delegator) ||
		!strings.Contains(stdout, "delegation: del-int03") {
		t.Fatalf("delegated attribution summary is incomplete: %q", stdout)
	}
}

// TestINT04CIEphemeralIdentityReachesService — INT-04: a CI job provision
// uses an isolated ephemeral profile home and a job-specific generated
// credential; a different job's credential is refused by the same service.
func TestINT04CIEphemeralIdentityReachesService(t *testing.T) {
	// Job 1: ephemeral home, job-specific identity.
	t.Setenv(profile.EnvHome, t.TempDir())
	const job1 = "ci-job-1"
	createProfile(t, job1)
	endpoint := intService(t, job1)

	code, stdout, stderr := intCall(t, job1, endpoint)
	if code != 0 {
		t.Fatalf("CI job 1 call: exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(stdout, "calling-principal: "+profile.PrincipalID(job1)) {
		t.Fatalf("CI job 1 attribution missing: %q", stdout)
	}

	// Job 2: a separate ephemeral home and credential cannot ride job 1's
	// service: per-job identity isolation (CI-SEC-01, CI-SEC-11 posture).
	t.Setenv(profile.EnvHome, t.TempDir())
	const job2 = "ci-job-2"
	createProfile(t, job2)
	code, _, stderr = intCall(t, job2, endpoint)
	if code != 1 || !strings.Contains(stderr, "refused") {
		t.Fatalf("CI job 2 rode job 1's service: exit %d stderr %q", code, stderr)
	}
}

// TestINT05ProfileRevocationBlocksSubsequentRequests — INT-05: after
// profile revocation, subsequent CLI-service requests fail closed at both
// the dispatch resolution and the service boundary.
func TestINT05ProfileRevocationBlocksSubsequentRequests(t *testing.T) {
	newProfileRoot(t)
	const name = "int05"
	createProfile(t, name)
	endpoint := intService(t, name)

	code, _, _ := intCall(t, name, endpoint)
	if code != 0 {
		t.Fatalf("call before revocation refused: exit %d", code)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root, err := profile.ResolveRoot(cwd)
	if err != nil {
		t.Fatalf("resolve profile root: %v", err)
	}
	if err := root.Revoke(name, time.Now().UTC()); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	code, _, stderr := intCall(t, name, endpoint)
	if code != 1 {
		t.Fatalf("call after revocation: exit %d, want 1", code)
	}
	if !strings.Contains(stderr, "LATTICE: FAIL") {
		t.Fatalf("post-revocation refusal is not a fail-closed CLI degradation: %q", stderr)
	}
	// The boundary projection is uniform as well: the revoked credential
	// secret itself is refused by the service with the closed envelope.
	client, err := service.NewClient(service.ClientConfig{Endpoint: endpoint, Timeout: 10 * time.Second})
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	_, refusal, err := client.Call(service.CallOptions{Secret: profileSecret(t, name)})
	if err != nil || refusal == nil {
		t.Fatalf("revoked credential at the boundary: err %v refusal %v", err, refusal)
	}
	if refusal.HTTPStatus != http.StatusUnauthorized {
		t.Fatalf("revoked credential boundary status: %d", refusal.HTTPStatus)
	}
}

// TestINT06ExistingCLIBehaviourRemainsCompatible — INT-06: the realised
// CLI surfaces behave unchanged alongside the new service surface;
// profile listing on an empty root succeeds and usage conventions hold.
func TestINT06ExistingCLIBehaviourRemainsCompatible(t *testing.T) {
	newProfileRoot(t)
	code, _, stderr := runCapture(t, "profile", "list")
	if code != 0 {
		t.Fatalf("profile list on empty root: exit %d stderr %q", code, stderr)
	}
	// The usage contract of record is unchanged.
	code, _, stderr = runCapture(t)
	if code != 2 || !strings.Contains(stderr, "LATTICE: FAIL (usage)") {
		t.Fatalf("bare invocation: exit %d stderr %q", code, stderr)
	}
}
