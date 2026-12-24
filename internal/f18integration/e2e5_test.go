package f18integration

// F18-5 integrated end-to-end acceptance population (E2E5-01..E2E5-10 of the
// F18-5 integrated test matrix). Each test composes the accepted F18-1
// through F18-4 product foundations over their real exported boundaries:
//
//	CLI profile resolution (F18-1/CLI) → real service call (F18-3) →
//	real loopback mesh transport (F18-4) → receiving-node governance
//	(WS-B-3) → attribution evidence.
//
// The CLI legs exercise the real `lattice service call` command by building
// the real cmd/lattice binary and executing it exactly as the accepted
// cmd/lattice/service_cli_test.go INT-01..03 idiom does (same argument
// shape: --profile NAME service call -endpoint URL [-mode M] [-delegation
// ID]; same exit-code contract). Package main cannot be imported, so the
// in-process run() capture of the accepted CLI tests is mirrored here as an
// exec of the compiled production binary against the identical
// LATTICE_HOME-isolated profile root. No production CLI surface is expanded
// and no test-only pathway exists anywhere in this file (TM5 posture).
//
// Security-negative tests assert the exact typed refusals of record: service
// dispositions unauthenticated (401) / bad-request (400) /
// execution-refused (403) and mesh dispositions unauthenticated (401) /
// bad-request (400) / forbidden (403), as used throughout the accepted
// F18-3/F18-4 populations. Time posture: 48h TTLs on every record this file
// creates; the process clock is the only clock (no hooks, no bypass).

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/distregistry"
	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/mesh"
	"github.com/chorais/lattice/internal/profile"
	"github.com/chorais/lattice/internal/service"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/trustfabric"
)

// Typed refusal dispositions of record (closed vocabularies of the accepted
// F18-3 service boundary and F18-4 mesh transport; the constants themselves
// are unexported in the product packages, so the strings of record are
// restated here and asserted through mustSvcRefusal / mustMeshRefusal).
const (
	e2e5DispUnauthenticated = "unauthenticated"
	e2e5DispBadRequest      = "bad-request"
	e2e5DispExecutionRefuse = "execution-refused"
	e2e5DispForbidden       = "forbidden"
)

// ---------------------------------------------------------------------------
// CLI invocation of record (mirror of cmd/lattice/service_cli_test.go).
// ---------------------------------------------------------------------------

// e2e5RepoRoot locates the module root from this test file's source path.
func e2e5RepoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the integration test source file")
	}
	// file is <repo>/internal/f18integration/e2e5_test.go.
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

// e2e5BuildCLI compiles the real production CLI binary into the test's
// isolated temporary directory. The build cache is the Go toolchain's own
// (the same cache go test itself uses); the binary is written only inside
// the test's temp root.
func e2e5BuildCLI(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "lattice")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/lattice")
	cmd.Dir = e2e5RepoRoot(t)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("build the real lattice CLI: %v (%s)", err, stderr.String())
	}
	return bin
}

// e2e5RunCLI executes the real binary with the accepted argument shape and
// captures the exit code and both output streams. The subprocess inherits
// the process environment, which carries the LATTICE_HOME override set by
// newProfile — the identical isolation the accepted CLI tests establish —
// and runs in a working directory outside the profile root (the profile
// root may never sit inside the working directory, PROF-11).
func e2e5RunCLI(t *testing.T, bin string, args ...string) (int, string, string) {
	t.Helper()
	home := os.Getenv(profile.EnvHome)
	if strings.TrimSpace(home) == "" {
		t.Fatalf("CLI legs require the isolated %s override established by newProfile", profile.EnvHome)
	}
	cmd := exec.Command(bin, args...)
	cmd.Dir = t.TempDir()
	cmd.Env = append(os.Environ(), profile.EnvHome+"="+home)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		exitErr, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run the real lattice CLI: %v", err)
		}
		code = exitErr.ExitCode()
	}
	return code, stdout.String(), stderr.String()
}

// ---------------------------------------------------------------------------
// Shared private helpers (e2e5-prefixed).
// ---------------------------------------------------------------------------

// e2e5IssueDelegation issues a delegation of record into ts against the
// identity domain is, defaulting the declared instants to the 48h TTL
// posture when the caller leaves them zero.
func e2e5IssueDelegation(t *testing.T, ts *trustfabric.TrustStore, is *identity.IdentityStore, opts trustfabric.DelegationOptions) {
	t.Helper()
	now := testNow()
	if opts.IssuedAt.IsZero() {
		opts.IssuedAt = now
	}
	if opts.ExpiresAt.IsZero() {
		opts.ExpiresAt = now.Add(48 * time.Hour)
	}
	if _, err := ts.IssueDelegation(is, opts); err != nil {
		t.Fatalf("issue delegation %s: %v", opts.ID, err)
	}
}

func e2e5ServiceAuditPath(auditRoot string) string {
	return filepath.Join(auditRoot, "audit", "audit.jsonl")
}

// e2e5ReadAuditFile reads an evidence surface tolerantly: absent and empty
// surfaces read as no evidence rather than failing the read.
func e2e5ReadAuditFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatalf("read audit surface %s: %v", path, err)
	}
	return string(raw)
}

// e2e5FindAuditLine returns the first line of the audit stream at path that
// contains every substring in parts, failing the test when none exists.
func e2e5FindAuditLine(t *testing.T, path string, parts ...string) string {
	t.Helper()
	for _, line := range readAuditLines(t, path) {
		matched := true
		for _, p := range parts {
			if !strings.Contains(line, p) {
				matched = false
				break
			}
		}
		if matched {
			return line
		}
	}
	t.Fatalf("no audit line in %s carries %v", path, parts)
	return ""
}

// e2e5AssertNoAcceptedAdmission asserts that the service attribution stream
// rooted at auditRoot carries no accepted admission (fail-closed evidence).
func e2e5AssertNoAcceptedAdmission(t *testing.T, auditRoot string) {
	t.Helper()
	raw := e2e5ReadAuditFile(t, e2e5ServiceAuditPath(auditRoot))
	if strings.Contains(raw, `"outcome":"accepted"`) {
		t.Fatalf("service audit stream carries an accepted admission: %s", raw)
	}
}

// e2e5AssertSecretFree asserts that none of the resolved secret materials
// appear on any of the named evidence surfaces.
func e2e5AssertSecretFree(t *testing.T, secrets []string, surfaces ...string) {
	t.Helper()
	for _, surface := range surfaces {
		raw := e2e5ReadAuditFile(t, surface)
		for _, s := range secrets {
			if s != "" && strings.Contains(raw, s) {
				t.Fatalf("audit surface %s carries credential secret material", surface)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// The integrated positive chain of record (E2E5-05/06/10).
// ---------------------------------------------------------------------------

// e2e5Chain is one complete integrated chain: a real CLI profile resolution,
// a real delegated service call through the profile's own identity domain,
// and a real cross-node delegated mesh exchange into a receiving node.
type e2e5Chain struct {
	f              *svcFixture
	profileName    string
	profilePID     string
	profileSecret  string
	delegator      string
	svcDelegation  string
	publisher      *mesh.Node
	receiver       *mesh.Node
	nodeSecret     string
	peerPrincipal  string
	peerSecret     string
	peerCredID     string
	meshDelegator  string
	meshDelegation string
	record         distregistry.Record
}

// e2e5BuildPositiveChain establishes the full chain of record and drives its
// service leg through the real CLI (which must succeed — the service leg of
// the chain is authenticated in the negative chains too; the negative is at
// receiving-node governance, never at authentication). The mesh leg is left
// to the individual test so the negative chains can narrow governance first.
func e2e5BuildPositiveChain(t *testing.T, h *intgHarness, name string) *e2e5Chain {
	t.Helper()

	// Profile leg: a real CLI/CI-1 profile over an isolated LATTICE_HOME.
	root, profileSecret := newProfile(t, name)
	pid := profile.PrincipalID(name)
	is := profileIdentityStore(t, root, name)

	// Service leg: the real F18-3 boundary wired to the profile's own
	// identity domain, with governance grants for the profile principal and
	// the delegating user of that domain.
	f := h.newService(func(c *service.Config) { c.IdentityStore = is })
	h.grants[pid] = []string{profile.ScopeTest}
	delegator := "lattice-delegator-" + name
	if _, err := is.CreatePrincipal(identity.Principal{
		ID: delegator, Kind: identity.KindUser, Status: identity.StatusActive,
	}); err != nil {
		t.Fatalf("create delegating user in the profile identity domain: %v", err)
	}
	h.grants[delegator] = []string{profile.ScopeTest}
	svcDel := "del-svc-" + name
	e2e5IssueDelegation(t, f.ts, is, trustfabric.DelegationOptions{
		ID: svcDel, DelegatorID: delegator, ActingID: pid,
		Capabilities: []string{profile.ScopeTest}, IssuedBy: delegator,
	})

	// CLI leg of record, exactly the INT-03 invocation shape.
	bin := e2e5BuildCLI(t)
	code, stdout, stderr := e2e5RunCLI(t, bin, "--profile", name, "service", "call",
		"-endpoint", f.endpoint, "-mode", service.ModeOnBehalfOfUser, "-delegation", svcDel)
	if code != 0 {
		t.Fatalf("delegated CLI execution through the real binary: exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	for _, want := range []string{
		"LATTICE: SERVICE — attribution",
		"execution-mode: on-behalf-of-user",
		"calling-principal: " + pid,
		"acting-principal: " + pid,
		"delegating-principal: " + delegator,
		"delegation: " + svcDel,
		"effective-scopes: " + profile.ScopeTest,
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("delegated attribution summary is missing %q: %q", want, stdout)
		}
	}
	if strings.Contains(stdout, profileSecret) || strings.Contains(stderr, profileSecret) {
		t.Fatal("CLI output carries profile credential secret material (ATTR-04)")
	}

	// Mesh leg inputs: a publishing node, a receiving node with valid trust
	// and a service-class peer credential in the receiving node's identity
	// domain, and a receiving-node delegation whose acting principal is the
	// credential-derived peer principal.
	publisher := h.newNode("node-a", nil)
	nodeSecret := h.provision(publisher)
	receiver := h.newNode("node-b", nil)
	h.provision(receiver)
	peerSecret, peerCredID := h.enrol(receiver, publisher, 48*time.Hour)
	peerPrincipal := "peer-of-" + publisher.NodeID()
	published := publishOn(t, publisher, nodeSecret, meshRecord(name+"-1", publisher.NodeID(), 1))

	meshDelegator := "u-mesh-ops"
	if _, err := receiver.Identity.CreatePrincipal(identity.Principal{
		ID: meshDelegator, Kind: identity.KindUser, Status: identity.StatusActive,
	}); err != nil {
		t.Fatalf("create receiving-node delegating user: %v", err)
	}
	h.grants[meshDelegator] = []string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch}
	meshDel := "del-mesh-" + name
	e2e5IssueDelegation(t, receiver.Trust, receiver.Identity, trustfabric.DelegationOptions{
		ID: meshDel, DelegatorID: meshDelegator, ActingID: peerPrincipal,
		Capabilities: []string{mesh.ScopeMeshExchange}, IssuedBy: meshDelegator,
	})

	return &e2e5Chain{
		f: f, profileName: name, profilePID: pid, profileSecret: profileSecret,
		delegator: delegator, svcDelegation: svcDel,
		publisher: publisher, receiver: receiver, nodeSecret: nodeSecret,
		peerPrincipal: peerPrincipal, peerSecret: peerSecret, peerCredID: peerCredID,
		meshDelegator: meshDelegator, meshDelegation: meshDel, record: published,
	}
}

// ---------------------------------------------------------------------------
// E2E5-01..E2E5-10.
// ---------------------------------------------------------------------------

// TestE2E501ExplicitCLIProfileAuthenticatesToRealService — E2E5-01: an
// explicit CLI profile authenticates to a real running service wired to the
// profile's own identity domain through the real `lattice service call`
// command, and the attribution summary names the calling principal and
// execution mode without ever carrying secret material.
func TestE2E501ExplicitCLIProfileAuthenticatesToRealService(t *testing.T) {
	h := newHarness(t)
	root, secret := newProfile(t, "e2e501")
	pid := profile.PrincipalID("e2e501")
	is := profileIdentityStore(t, root, "e2e501")
	f := h.newService(func(c *service.Config) { c.IdentityStore = is })
	h.grants[pid] = []string{profile.ScopeTest}

	bin := e2e5BuildCLI(t)
	code, stdout, stderr := e2e5RunCLI(t, bin, "--profile", "e2e501", "service", "call", "-endpoint", f.endpoint)
	if code != 0 {
		t.Fatalf("authenticated CLI round trip: exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	for _, want := range []string{
		"LATTICE: SERVICE — attribution",
		"execution-mode: as-service",
		"calling-principal: " + pid,
		"effective-scopes: " + profile.ScopeTest,
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("attribution summary is missing %q: %q", want, stdout)
		}
	}
	if strings.Contains(stdout, secret) || strings.Contains(stderr, secret) {
		t.Fatal("CLI round-trip output carries credential secret material (ATTR-04)")
	}
}

// TestE2E502MissingProfileRefused — E2E5-02: the credential-bearing service
// surface without an explicit --profile selection refuses even though a
// fully valid profile exists and its service would admit it; no privileged
// default and no secret material appear anywhere.
func TestE2E502MissingProfileRefused(t *testing.T) {
	h := newHarness(t)
	root, secret := newProfile(t, "e2e502")
	is := profileIdentityStore(t, root, "e2e502")
	f := h.newService(func(c *service.Config) { c.IdentityStore = is })
	h.grants[profile.PrincipalID("e2e502")] = []string{profile.ScopeTest}

	bin := e2e5BuildCLI(t)
	code, stdout, stderr := e2e5RunCLI(t, bin, "service", "call", "-endpoint", f.endpoint)
	if code != 1 {
		t.Fatalf("service without --profile: exit %d, want 1 (stdout %q stderr %q)", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "CLI-T02") || !strings.Contains(stderr, "explicit --profile") {
		t.Fatalf("refusal does not name the protected-surface obligation: %q", stderr)
	}
	if strings.Contains(stdout, "LATTICE: SERVICE — attribution") {
		t.Fatal("a missing-profile invocation must never produce an attribution summary")
	}
	if strings.Contains(stdout, secret) || strings.Contains(stderr, secret) {
		t.Fatal("missing-profile output carries credential material")
	}
	// The service was live and would have admitted the existing profile; the
	// refusal is the absent selection, not a broken fixture.
	e2e5AssertNoAcceptedAdmission(t, f.auditDir)

	// An empty profile selection is likewise refused by the usage contract.
	code, _, stderr = e2e5RunCLI(t, bin, "--profile=", "service", "call", "-endpoint", f.endpoint)
	if code != 2 || !strings.Contains(stderr, "LATTICE: FAIL (usage)") {
		t.Fatalf("empty --profile selection: exit %d stderr %q", code, stderr)
	}
}

// TestE2E503InvalidProfileRefused — E2E5-03: an unknown profile name fails
// closed at profile resolution, before any command executes, and the live
// service boundary is never reached by any credential.
func TestE2E503InvalidProfileRefused(t *testing.T) {
	h := newHarness(t)
	root, secret := newProfile(t, "e2e503")
	is := profileIdentityStore(t, root, "e2e503")
	f := h.newService(func(c *service.Config) { c.IdentityStore = is })
	h.grants[profile.PrincipalID("e2e503")] = []string{profile.ScopeTest}

	bin := e2e5BuildCLI(t)
	code, stdout, stderr := e2e5RunCLI(t, bin, "--profile", "no-such-profile", "service", "call", "-endpoint", f.endpoint)
	if code != 1 {
		t.Fatalf("unknown profile: exit %d, want 1 (stdout %q stderr %q)", code, stdout, stderr)
	}
	if !strings.Contains(stderr, "LATTICE: FAIL (profile)") {
		t.Fatalf("unknown-profile refusal is not a fail-closed profile degradation: %q", stderr)
	}
	if strings.Contains(stdout, secret) || strings.Contains(stderr, secret) {
		t.Fatal("unknown-profile output carries credential material")
	}
	// The existing profile's credential must never be silently substituted
	// for the named one: the live service admitted nothing.
	e2e5AssertNoAcceptedAdmission(t, f.auditDir)
}

// TestE2E504ServiceCredentialMeshExchangeSucceeds — E2E5-04: a service-class
// credential placed in the receiving node's identity domain traverses the
// real loopback mesh transport under as-service execution and is admitted;
// the exchange identity of record is the one derived from the presented
// credential.
func TestE2E504ServiceCredentialMeshExchangeSucceeds(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	nodeSecretA := h.provision(a)
	b := h.newNode("node-b", nil)
	h.provision(b)
	peerSecret, peerCredID := h.enrol(b, a, 48*time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("e2e504-1", "node-a", 1))

	out, ref, err := pushRecords(t, b, peerSecret, string(identity.ModeAsService), "", rec)
	if err != nil || ref != nil {
		t.Fatalf("as-service mesh exchange over the real transport: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("service-class exchange must be admitted, got %+v", out)
	}
	e2e5FindAuditLine(t, b.AuditPath(), `"op":"mesh-exchange"`, `"outcome":"admitted"`,
		`"peer_node_id":"node-a"`, `"peer_principal":"peer-of-node-a"`,
		`"credential_id":"`+peerCredID+`"`)
}

// TestE2E505CompletePositiveChainSucceeds — E2E5-05: the complete positive
// chain over real boundaries succeeds end to end — CLI profile resolution,
// a delegated service call through a real delegation in the service's trust
// store, a delegated mesh push by the acting service principal's node-domain
// credential under a receiving-node delegation, permitted by receiving-node
// governance — and the receiving-node audit stream records the peer
// principal and credential attribution of the admitted exchange.
func TestE2E505CompletePositiveChainSucceeds(t *testing.T) {
	h := newHarness(t)
	c := e2e5BuildPositiveChain(t, h, "e2e505")

	out, ref, err := pushRecords(t, c.receiver, c.peerSecret,
		string(identity.ModeOnBehalfOfUser), c.meshDelegation, c.record)
	if err != nil || ref != nil {
		t.Fatalf("delegated mesh push: %v %v", ref, err)
	}
	if out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("delegated mesh exchange must be admitted, got %+v", out)
	}
	e2e5FindAuditLine(t, c.receiver.AuditPath(), `"op":"mesh-exchange"`, `"outcome":"admitted"`,
		`"peer_node_id":"node-a"`, `"peer_principal":"`+c.peerPrincipal+`"`,
		`"credential_id":"`+c.peerCredID+`"`)
}

// TestE2E506CompleteNegativeChainRefused — E2E5-06: the same complete chain
// with the receiving node's governance grants nil for the delegated chain
// refuses the mesh exchange with the governance refusal disposition of
// record, while the service leg of the chain has already authenticated — the
// negative is at receiving-node governance, never at authentication.
func TestE2E506CompleteNegativeChainRefused(t *testing.T) {
	h := newHarness(t)
	c := e2e5BuildPositiveChain(t, h, "e2e506")

	// The service leg of the chain authenticated through the real CLI.
	e2e5FindAuditLine(t, e2e5ServiceAuditPath(c.f.auditDir), `"outcome":"accepted"`,
		`"calling_principal_id":"`+c.profilePID+`"`, `"delegation_id":"`+c.svcDelegation+`"`)

	// Narrow receiving-node governance to nil for the whole delegated chain:
	// the peer principal and the receiving-node delegating user (whose
	// governance grants bound the delegated authority at this node).
	h.grants[c.peerPrincipal] = nil
	h.grants[c.meshDelegator] = nil

	_, ref, err := pushRecords(t, c.receiver, c.peerSecret,
		string(identity.ModeOnBehalfOfUser), c.meshDelegation, c.record)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustMeshRefusal(t, ref, e2e5DispForbidden, "execution resolution refused")

	// No part of the refused exchange may have been admitted anywhere on the
	// receiving node's evidence surfaces.
	for _, surface := range []string{c.receiver.AuditPath(), c.receiver.RegistryAuditPath()} {
		if raw := e2e5ReadAuditFile(t, surface); strings.Contains(raw, c.record.ID) {
			t.Fatalf("refused exchange left record %s on %s", c.record.ID, surface)
		}
	}
}

// TestE2E507ClientSuppliedIdentityImpersonationRefused — E2E5-07: a caller
// presenting a valid credential can never assert a different principal
// identity. The acting identity is always derived from the presented
// credential: another credential cannot ride a delegation named for a
// different principal, a foreign node's credential is refused at the wrong
// node's boundary, and the store boundary refuses credentials presented
// under a foreign principal identity.
func TestE2E507ClientSuppliedIdentityImpersonationRefused(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	nodeSecretA := h.provision(a)
	c := h.newNode("node-c", nil)
	nodeSecretC := h.provision(c)
	b := h.newNode("node-b", nil)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, 48*time.Hour)
	// A second, distinct service-class credential in the same receiving
	// domain: valid at this node, but not the delegation's acting principal.
	otherSecret, _ := h.registerPeer(b, "node-a-other", []string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch})
	if _, err := b.Identity.CreatePrincipal(identity.Principal{
		ID: "u-mesh-ops", Kind: identity.KindUser, Status: identity.StatusActive,
	}); err != nil {
		t.Fatalf("create receiving-node delegating user: %v", err)
	}
	h.grants["u-mesh-ops"] = []string{mesh.ScopeMeshExchange, mesh.ScopeMeshFetch}
	e2e5IssueDelegation(t, b.Trust, b.Identity, trustfabric.DelegationOptions{
		ID: "del-e2e507", DelegatorID: "u-mesh-ops", ActingID: "peer-of-node-a",
		Capabilities: []string{mesh.ScopeMeshExchange}, IssuedBy: "u-mesh-ops",
	})
	rec := publishOn(t, a, nodeSecretA, meshRecord("e2e507-1", "node-a", 1))

	// (a) The presented credential belongs to peer-of-node-a-other; the
	// delegation names peer-of-node-a. No client-asserted identity can ride
	// the delegation: the credential-derived principal is decisive.
	_, ref, err := pushRecords(t, b, otherSecret, string(identity.ModeOnBehalfOfUser), "del-e2e507", rec)
	if err != nil {
		t.Fatalf("identity-swap push: %v", err)
	}
	mustMeshRefusal(t, ref, e2e5DispForbidden, "execution resolution refused")

	// (b) Positive control: the credential of record for the delegation's
	// acting principal succeeds, and the audit attributes exactly the
	// credential-derived principal — never a client-asserted one.
	out, ref, err := pushRecords(t, b, peerSecret, string(identity.ModeOnBehalfOfUser), "del-e2e507", rec)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("delegation-of-record control push: %v %v %v", out, ref, err)
	}
	e2e5FindAuditLine(t, b.AuditPath(), `"op":"mesh-exchange"`, `"outcome":"admitted"`,
		`"peer_principal":"peer-of-node-a"`)

	// (c) Another node's credential presented to the wrong node's boundary
	// is refused at authentication; no identity is invented for it.
	_, ref, err = pushRecords(t, b, nodeSecretC, "", "", rec)
	if err != nil {
		t.Fatalf("foreign-credential push: %v", err)
	}
	mustMeshRefusal(t, ref, e2e5DispUnauthenticated, "")

	// (d) Store boundary: a credential cannot be presented under another
	// principal's identity even locally.
	if _, err := b.PublishRecord("peer-of-node-a", otherSecret, rec, testNow()); err == nil || !store.IsET1(err) {
		t.Fatalf("presenting a credential under a foreign principal identity must refuse, got %v", err)
	}
}

// TestE2E508ServiceCredentialCannotImpersonateUser — E2E5-08: a
// service-class credential attempting on-behalf-of-user execution without a
// valid delegation is refused at every boundary — 400 bad-request with no
// delegation identifier and 403 execution-refused with an unknown delegation
// at the service; a delegation-required refusal at the mesh transport — and
// even with a valid delegation the acting principal remains the service
// principal: the credential never confers the user's identity.
func TestE2E508ServiceCredentialCannotImpersonateUser(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)
	h.grants["user-e2e508"] = []string{profile.ScopeTest}
	h.mkUser(f, "user-e2e508", []string{profile.ScopeTest})
	h.grants["svc-e2e508"] = []string{profile.ScopeTest}
	_, svcSecret := h.mkService(f, "svc-e2e508", "user-e2e508", []string{profile.ScopeTest})

	// Service: delegated mode with no delegation identity at all.
	_, ref, err := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "")
	if err != nil {
		t.Fatalf("service call: %v", err)
	}
	mustSvcRefusal(t, ref, 400, e2e5DispBadRequest)

	// Service: delegated mode naming no recorded delegation.
	_, ref, err = callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "del-never-issued")
	if err != nil {
		t.Fatalf("service call: %v", err)
	}
	mustSvcRefusal(t, ref, 403, e2e5DispExecutionRefuse)

	// Control: with a real delegation the service credential acts, but the
	// acting principal remains the service principal, attributed to the
	// delegating user — never as the user itself.
	e2e5IssueDelegation(t, f.ts, f.is, trustfabric.DelegationOptions{
		ID: "del-e2e508", DelegatorID: "user-e2e508", ActingID: "svc-e2e508",
		Capabilities: []string{profile.ScopeTest}, IssuedBy: "user-e2e508",
	})
	attr, ref, err := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "del-e2e508")
	if err != nil || ref != nil {
		t.Fatalf("delegated control call: %v %v", ref, err)
	}
	if attr.ActingPrincipalID != "svc-e2e508" || attr.DelegatingPrincipalID != "user-e2e508" {
		t.Fatalf("attribution must keep the service principal acting: %+v", attr)
	}

	// Mesh: a service-class credential declaring on-behalf-of-user without a
	// delegation identifier is refused by the transport as a bad request.
	a := h.newNode("node-a", nil)
	nodeSecretA := h.provision(a)
	b := h.newNode("node-b", nil)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, 48*time.Hour)
	rec := publishOn(t, a, nodeSecretA, meshRecord("e2e508-1", "node-a", 1))
	_, meshRef, meshErr := pushRecords(t, b, peerSecret, string(identity.ModeOnBehalfOfUser), "", rec)
	if meshErr != nil {
		t.Fatalf("mesh push: %v", meshErr)
	}
	mustMeshRefusal(t, meshRef, e2e5DispBadRequest, "")
}

// TestE2E509GovernanceRefusalDecisiveOverValidTrust — E2E5-09: with valid
// trust and valid authentication proven by an admitted exchange, narrowing
// the receiving node's governance grants for the peer principal is decisive:
// the same credential over the same valid trust relationship is refused with
// the governance refusal disposition of record (WS-B-3 precedence).
func TestE2E509GovernanceRefusalDecisiveOverValidTrust(t *testing.T) {
	h := newHarness(t)
	a := h.newNode("node-a", nil)
	nodeSecretA := h.provision(a)
	b := h.newNode("node-b", nil)
	h.provision(b)
	peerSecret, _ := h.enrol(b, a, 48*time.Hour) // valid trust of record
	rec := publishOn(t, a, nodeSecretA, meshRecord("e2e509-1", "node-a", 1))

	// Baseline: authentication and trust are valid — the governed push is
	// admitted.
	out, ref, err := pushRecords(t, b, peerSecret, "", "", rec)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("permitted baseline push: %v %v %v", out, ref, err)
	}

	// WS-B-3: governance narrowed to nil for the peer principal; the same
	// valid trust and credential must now be refused by governance, not by
	// trust evaluation.
	h.grants["peer-of-node-a"] = nil
	_, ref, err = pushRecords(t, b, peerSecret, "", "", rec)
	if err != nil {
		t.Fatalf("push: %v", err)
	}
	mustMeshRefusal(t, ref, e2e5DispForbidden, "execution resolution refused")
}

// TestE2E510CompleteIntegratedAttributionPreserved — E2E5-10: after the complete
// positive chain, the real evidence surfaces — the service attribution
// stream and the receiving node's mesh audit and registry audit streams —
// together reconstruct the full cross-boundary attribution chain: calling
// principal, credential identity, delegation identity, peer node, peer
// principal and outcome, with no secret material on any surface.
func TestE2E510CompleteIntegratedAttributionPreserved(t *testing.T) {
	h := newHarness(t)
	c := e2e5BuildPositiveChain(t, h, "e2e510")

	out, ref, err := pushRecords(t, c.receiver, c.peerSecret,
		string(identity.ModeOnBehalfOfUser), c.meshDelegation, c.record)
	if err != nil || ref != nil || out[0].Outcome != string(distregistry.IngestAdmitted) {
		t.Fatalf("delegated mesh push: %v %v %v", out, ref, err)
	}

	svcAudit := e2e5ServiceAuditPath(c.f.auditDir)
	// Service surface of record: calling principal, credential identity and
	// the delegation identity of the delegated service leg, accepted.
	svcEvent := e2e5FindAuditLine(t, svcAudit, `"outcome":"accepted"`,
		`"calling_principal_id":"`+c.profilePID+`"`,
		`"delegation_id":"`+c.svcDelegation+`"`,
		`"credential_id":"`)
	// Mesh surface of record: peer node, credential-derived peer principal
	// and the admitted outcome of the delegated exchange.
	meshEvent := e2e5FindAuditLine(t, c.receiver.AuditPath(), `"op":"mesh-exchange"`,
		`"outcome":"admitted"`, `"peer_node_id":"node-a"`,
		`"peer_principal":"`+c.peerPrincipal+`"`,
		`"credential_id":"`+c.peerCredID+`"`)
	// Registry surface of record: the admitted record's provenance.
	provenance := e2e5FindAuditLine(t, c.receiver.RegistryAuditPath(),
		c.record.ID, c.publisher.NodeID())
	for _, event := range []string{svcEvent, meshEvent, provenance} {
		if event == "" {
			t.Fatal("cross-boundary attribution reconstruction is incomplete")
		}
	}

	// No resolved secret material may appear on any surface of record.
	e2e5AssertSecretFree(t,
		[]string{c.profileSecret, c.peerSecret, c.nodeSecret},
		svcAudit, c.receiver.AuditPath(), c.receiver.RegistryAuditPath())
}
