package main

// F14-2-D5 Topology CLI Surface and F14-2-D4 node-test CLI verification:
// golden operator paths, honest-negative outcomes and fail-closed banners
// for the topology, address and node subcommand families (ECOS-F:14:2
// WS-14-B). Documents are sourced from the byte-stable fixture corpora;
// no fixture is edited.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	fsprovider "github.com/chorais/lattice/internal/store/fs"
)

// seedTopologyProvider seeds the positive assertion fixture and returns the
// provider root.
func seedTopologyProvider(t *testing.T) string {
	t.Helper()
	return seedProviderFixture(t, filepath.Join("generated", "assertion-positive-full.yaml"))
}

// seedAddressableProvider seeds the positive assertion plus a crafted
// Mesh-classified assertion (fresh chain root, no supersession claim) and
// returns the provider root.
func seedAddressableProvider(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	st, err := fsprovider.Open(root)
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	pos, err := os.ReadFile(filepath.Join(registryFixtures, "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	mesh := string(pos)
	mesh = strings.Replace(mesh, "Id: asrt-positive-001", "Id: asrt-mesh-001", 1)
	mesh = strings.Replace(mesh, "Visibility Classification: Standard", "Visibility Classification: Mesh", 1)
	mesh = strings.Replace(mesh,
		"  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
		"  Supersedes: []", 1)
	if !strings.Contains(mesh, "Visibility Classification: Mesh") || !strings.Contains(mesh, "Supersedes: []") {
		t.Fatal("mesh craft failed")
	}
	for _, doc := range [][]byte{pos, []byte(mesh)} {
		if _, err := st.Persist(doc); err != nil {
			t.Fatalf("seed provider: %v", err)
		}
	}
	return root
}

// --- topology subcommand family -------------------------------------------

func TestTopologyListCommand(t *testing.T) {
	code, stdout, stderr := runCapture(t, "topology", "list", "-provider", "filesystem", "-location", t.TempDir())
	if code != 0 {
		t.Fatalf("topology list exit = %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"BOUNDARY DOMAIN", "BOUNDARY AUTHORITY", "BOUNDARY OPERABILITY", "SCOPE    AUTHORITY", "plane=LOCATOR", "TOPOLOGY: LISTED"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("topology list output missing %q: %q", want, stdout)
		}
	}
}

func TestTopologyShowCommand(t *testing.T) {
	code, stdout, stderr := runCapture(t, "topology", "show", "-provider", "filesystem", "-location", t.TempDir())
	if code != 0 {
		t.Fatalf("topology show exit = %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"DOMAIN core", "CONTAINS AUTHORITY within DOMAIN", "SUB-LATTICE POSTURE", "lattice://core/scope/AUTHORITY"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("topology show output missing %q: %q", want, stdout)
		}
	}
}

func TestTopologyValidateCommand(t *testing.T) {
	code, stdout, stderr := runCapture(t, "topology", "validate", "-provider", "filesystem", "-location", t.TempDir())
	if code != 0 {
		t.Fatalf("topology validate exit = %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "TOPOLOGY: VALIDATE CONFORMANT") {
		t.Fatalf("validate output missing conformance banner: %q", stdout)
	}
}

func TestTopologyGraphCommand(t *testing.T) {
	code, stdout, stderr := runCapture(t, "topology", "graph", "-provider", "filesystem", "-location", t.TempDir())
	if code != 0 {
		t.Fatalf("topology graph exit = %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"digraph lattice {", "\"core\"", "scope-AUTHORITY"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("graph output missing %q: %q", want, stdout)
		}
	}
}

func TestTopologyVerifyCommand(t *testing.T) {
	code, stdout, stderr := runCapture(t, "topology", "verify", "-provider", "filesystem", "-location", t.TempDir())
	if code != 0 {
		t.Fatalf("topology verify exit = %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "TOPOLOGY: VERIFY PASS") || !strings.Contains(stdout, "NODE TEST — core — QUALIFIES") {
		t.Fatalf("verify output missing pass banners: %q", stdout)
	}
}

func TestTopologyUsageExitCode(t *testing.T) {
	code, _, stderr := runCapture(t, "topology")
	if code != 2 || !strings.Contains(stderr, "TOPOLOGY: FAIL (usage)") {
		t.Fatalf("bare topology exit = %d, stderr %q", code, stderr)
	}
	code, _, stderr = runCapture(t, "topology", "nonesuch", "-provider", "filesystem", "-location", t.TempDir())
	if code != 2 || !strings.Contains(stderr, "unknown topology operation") {
		t.Fatalf("unknown topology op exit = %d, stderr %q", code, stderr)
	}
}

// --- address subcommand family --------------------------------------------

func TestAddressListCommand(t *testing.T) {
	root := seedAddressableProvider(t)
	code, stdout, stderr := runCapture(t, "address", "list", "-provider", "filesystem", "-location", root)
	if code != 0 {
		t.Fatalf("address list exit = %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "assertion://asrt-positive-001") || !strings.Contains(stdout, "assertion://asrt-mesh-001") || !strings.Contains(stdout, "ADDRESS: LISTED 2") {
		t.Fatalf("address list output wrong: %q", stdout)
	}
}

func TestAddressShowCommand(t *testing.T) {
	code, stdout, stderr := runCapture(t, "address", "show", "-address", "assertion://asrt-positive-001")
	if code != 0 {
		t.Fatalf("address show exit = %d, stderr %q", code, stderr)
	}
	for _, want := range []string{"kind: OBJECT", "plane: KNOWLEDGE", "designation: absent (local-only, AM-4)", "AM-7"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("address show output missing %q: %q", want, stdout)
		}
	}
	// Locator-plane disclosure.
	code, stdout, _ = runCapture(t, "address", "show", "-address", "lattice://core/scope/AUTHORITY")
	if code != 0 || !strings.Contains(stdout, "TD-7R/SL-1") {
		t.Fatalf("scope show disclosure missing: code %d, %q", code, stdout)
	}
	// Foreign designation refused at parse (AA-1), exit 1.
	code, _, stderr = runCapture(t, "address", "show", "-address", "assertion://foreign/id")
	if code != 1 || !strings.Contains(stderr, "AUTHORITY-BOUNDARY") {
		t.Fatalf("foreign designation exit = %d, stderr %q", code, stderr)
	}
	// Usage.
	code, _, stderr = runCapture(t, "address", "show")
	if code != 2 {
		t.Fatalf("show without -address exit = %d, stderr %q", code, stderr)
	}
}

func TestAddressResolveDelivers(t *testing.T) {
	root := seedAddressableProvider(t)
	code, stdout, stderr := runCapture(t, "address", "resolve", "-provider", "filesystem", "-location", root, "-address", "assertion://asrt-positive-001")
	if code != 0 {
		t.Fatalf("resolve exit = %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "document: ") || !strings.Contains(stdout, "ADDRESS: RESOLVE DONE (OBJECT)") {
		t.Fatalf("resolve output missing delivery: %q", stdout)
	}
}

func TestAddressResolveVisibilityDeniedHonest(t *testing.T) {
	root := seedAddressableProvider(t)
	// VISIBILITY-DENIED is a definitive honest outcome: exit 0 with the
	// denial disclosed, content withheld, nothing synthesised.
	code, stdout, _ := runCapture(t, "address", "resolve", "-provider", "filesystem", "-location", root, "-address", "assertion://asrt-mesh-001")
	if code != 0 {
		t.Fatalf("visibility denial exit = %d, want 0 (honest outcome)", code)
	}
	if !strings.Contains(stdout, "VISIBILITY-DENIED") || !strings.Contains(stdout, "content withheld") {
		t.Fatalf("denial disclosure missing: %q", stdout)
	}
}

func TestAddressResolveRefusals(t *testing.T) {
	root := seedAddressableProvider(t)
	cases := []struct{ addr, kind string }{
		{"assertion://foreign/id", "AUTHORITY-BOUNDARY"},
		{"plugins://anything", "NO-AUTHORITY"},
		{"assertion://no-such-assertion", "UNRESOLVED"},
		{"not-an-address", "INVALID-ADDRESS"},
	}
	for _, tc := range cases {
		code, stdout, stderr := runCapture(t, "address", "resolve", "-provider", "filesystem", "-location", root, "-address", tc.addr)
		if code != 1 || !strings.Contains(stderr, tc.kind) && !strings.Contains(stdout, "ADDRESS: RESOLVE "+tc.kind) {
			t.Fatalf("resolve %s exit = %d, stderr %q, stdout %q, want exit 1 with %s", tc.addr, code, stderr, stdout, tc.kind)
		}
	}
}

func TestAddressResolveLocator(t *testing.T) {
	root := seedTopologyProvider(t)
	for _, addr := range []string{"lattice://core/domain", "lattice://core/node/core", "lattice://core/scope/AUTHORITY", "lattice://core/route/**", "lattice://core/class/FA-ASSERTION"} {
		code, stdout, stderr := runCapture(t, "address", "resolve", "-provider", "filesystem", "-location", root, "-address", addr)
		if code != 0 || !strings.Contains(stdout, "DONE") {
			t.Fatalf("resolve %s exit = %d, stderr %q, stdout %q", addr, code, stderr, stdout)
		}
	}
	// Undeclared node: honest unresolved refusal (DT-6).
	code, stdout, _ := runCapture(t, "address", "resolve", "-provider", "filesystem", "-location", root, "-address", "lattice://core/node/other")
	if code != 1 || !strings.Contains(stdout, "UNRESOLVED") {
		t.Fatalf("undeclared node exit = %d, stdout %q", code, stdout)
	}
}

func TestAddressVerifyCommand(t *testing.T) {
	root := seedAddressableProvider(t)
	code, stdout, stderr := runCapture(t, "address", "verify", "-provider", "filesystem", "-location", root, "-address", "assertion://asrt-positive-001")
	if code != 0 || !strings.Contains(stdout, "ADDRESS: VERIFY PASS") {
		t.Fatalf("verify deliverable exit = %d, stderr %q, stdout %q", code, stderr, stdout)
	}
	// A visibility denial verifies as a deterministic honest outcome.
	code, stdout, _ = runCapture(t, "address", "verify", "-provider", "filesystem", "-location", root, "-address", "assertion://asrt-mesh-001")
	if code != 0 || !strings.Contains(stdout, "VERIFY PASS") {
		t.Fatalf("verify honest negative exit = %d, stdout %q", code, stdout)
	}
	// An unresolved identity refuses verification.
	code, _, stderr = runCapture(t, "address", "verify", "-provider", "filesystem", "-location", root, "-address", "assertion://no-such-assertion")
	if code != 1 {
		t.Fatalf("verify unresolved exit = %d, stderr %q", code, stderr)
	}
}

func TestAddressTraceCommand(t *testing.T) {
	root := seedTopologyProvider(t)
	code, stdout, stderr := runCapture(t, "address", "trace", "-provider", "filesystem", "-location", root, "-address", "assertion://asrt-positive-001")
	if code != 0 {
		t.Fatalf("trace exit = %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "ADDRESS: TRACE DONE") || !strings.Contains(stdout, "1. address parsed") {
		t.Fatalf("trace output missing procedure: %q", stdout)
	}
}

func TestAddressUsageExitCode(t *testing.T) {
	code, _, stderr := runCapture(t, "address")
	if code != 2 || !strings.Contains(stderr, "ADDRESS: FAIL (usage)") {
		t.Fatalf("bare address exit = %d, stderr %q", code, stderr)
	}
}

// --- node subcommand family ------------------------------------------------

func TestNodeListShowAddressCommands(t *testing.T) {
	root := seedTopologyProvider(t)

	code, stdout, stderr := runCapture(t, "node", "list", "-provider", "filesystem", "-location", root)
	if code != 0 || !strings.Contains(stdout, "NODE: LISTED 1 node") {
		t.Fatalf("node list exit = %d, stderr %q, stdout %q", code, stderr, stdout)
	}

	code, stdout, stderr = runCapture(t, "node", "show", "-provider", "filesystem", "-location", root, "-id", "core")
	if code != 0 || !strings.Contains(stdout, "NODE: SHOW core") || !strings.Contains(stdout, "QUALIFIES") {
		t.Fatalf("node show exit = %d, stderr %q, stdout %q", code, stderr, stdout)
	}

	code, _, stderr = runCapture(t, "node", "show", "-provider", "filesystem", "-location", root, "-id", "other")
	if code != 1 || !strings.Contains(stderr, "single authority domain") {
		t.Fatalf("node show other exit = %d, stderr %q", code, stderr)
	}

	code, stdout, _ = runCapture(t, "node", "address", "-provider", "filesystem", "-location", root, "-id", "core")
	if code != 0 || !strings.Contains(stdout, "lattice://core/node/core") {
		t.Fatalf("node address output wrong: %q", stdout)
	}

	code, _, stderr = runCapture(t, "node", "address", "-provider", "filesystem", "-location", root, "-id", "other")
	if code != 1 {
		t.Fatalf("node address other exit = %d, stderr %q", code, stderr)
	}
}

func TestNodeVerifyCoreQualifies(t *testing.T) {
	root := seedTopologyProvider(t)
	code, stdout, stderr := runCapture(t, "node", "verify", "-provider", "filesystem", "-location", root, "-id", "core")
	if code != 0 || !strings.Contains(stdout, "NODE: VERIFY QUALIFIED") {
		t.Fatalf("node verify core exit = %d, stderr %q, stdout %q", code, stderr, stdout)
	}
}

func TestNodeVerifyImplementationCandidateRefused(t *testing.T) {
	root := seedTopologyProvider(t)
	path := filepath.Join(t.TempDir(), "candidate.yaml")
	if err := os.WriteFile(path, []byte("name: impl-estate\nbasis:\n  - filesystem\n  - sqlite\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ := runCapture(t, "node", "verify", "-provider", "filesystem", "-location", root, "-file", path)
	if code != 1 {
		t.Fatalf("implementation-only candidate exit = %d, want 1, stdout %q", code, stdout)
	}
	if !strings.Contains(stdout, "DOES NOT QUALIFY") || !strings.Contains(stdout, "no authority-plane existence surface") {
		t.Fatalf("N-2 refusal disclosure missing: %q", stdout)
	}
	// Unclassifiable surfaces fail closed.
	if err := os.WriteFile(path, []byte("name: mystery\nbasis:\n  - blockchain-ledger\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	code, stdout, _ = runCapture(t, "node", "verify", "-provider", "filesystem", "-location", root, "-file", path)
	if code != 1 || !strings.Contains(stdout, "unclassifiable") {
		t.Fatalf("unclassifiable candidate exit = %d, stdout %q", code, stdout)
	}
}

// TestNodeCreateRemoveRefused verifies the fail-closed authority-boundary
// refusal: node admission and retirement are authority acts (DT-2). The
// refusal happens before any provider open, so a non-existent location is
// never created or touched.
func TestNodeCreateRemoveRefused(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "never-created")
	for _, op := range []string{"create", "remove"} {
		code, _, stderr := runCapture(t, "node", op, "-provider", "filesystem", "-location", missing)
		if code != 1 || !strings.Contains(stderr, "authority-boundary") {
			t.Fatalf("node %s exit = %d, stderr %q", op, code, stderr)
		}
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatal("failed refusal must leave the real state untouched (no provider root created)")
	}
}

func TestNodeUsageExitCode(t *testing.T) {
	code, _, stderr := runCapture(t, "node")
	if code != 2 || !strings.Contains(stderr, "NODE: FAIL (usage)") {
		t.Fatalf("bare node exit = %d, stderr %q", code, stderr)
	}
}
