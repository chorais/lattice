// INV-1 entry-point tests (ECOS-F:6:1 S-3, ECOS-F:6:2 S-5, ECOS-F:6:3 S-9):
// command routing, exit codes, the realised discovery (B-8) and query (B-9)
// surfaces exercised end to end through the CLI. The enumerate leg is
// exercised against the filesystem provider on ephemeral storage, including
// the empty-class outcome.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	fsprovider "github.com/chorais/lattice/internal/store/fs"
)

func runCapture(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// Unknown and missing usage exits 2.
func TestUsageExitCode(t *testing.T) {
	for _, args := range [][]string{nil, {"nonesuch"}} {
		code, _, stderr := runCapture(t, args...)
		if code != 2 {
			t.Fatalf("usage exit code for %v = %d, want 2", args, code)
		}
		if !strings.Contains(stderr, "LATTICE: FAIL (usage)") {
			t.Fatalf("usage output missing fail-closed banner: %q", stderr)
		}
	}
}

// The realised query (B-9) behaviour executes through the CLI: seeded
// fixtures on the filesystem provider, a query document on disk, exit 0
// with a success-shaped query outcome on stdout.
func TestQueryCommandRealised(t *testing.T) {
	root := t.TempDir()
	st, err := fsprovider.Open(root)
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	for _, file := range []string{"assertion-positive-full.yaml", "fa-collection-positive-full.yaml"} {
		doc, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "generated", file))
		if err != nil {
			t.Fatalf("read fixture %s: %v", file, err)
		}
		if _, err := st.Persist(doc); err != nil {
			t.Fatalf("seed %s: %v", file, err)
		}
	}

	req := filepath.Join(t.TempDir(), "query.yaml")
	if err := os.WriteFile(req, []byte("from:\n  - FA-ASSERTION\n  - FA-COLLECTION\nsort:\n  - id asc\nas: ids\n"), 0o600); err != nil {
		t.Fatalf("write query: %v", err)
	}

	code, stdout, stderr := runCapture(t, "query", "-provider", "filesystem", "-location", root, "-file", req)
	if code != 0 {
		t.Fatalf("query exit code = %d, want 0: %s", code, stderr)
	}
	if !strings.Contains(stdout, "LATTICE: query") {
		t.Fatalf("query stdout missing success-shaped outcome: %q", stdout)
	}
}

// The realised discovery (B-8) behaviour executes through the CLI: seeded
// fixtures on the filesystem provider, a request document on disk, exit 0
// with a success-shaped discovery outcome on stdout.
func TestDiscoveryCommandRealised(t *testing.T) {
	root := t.TempDir()
	st, err := fsprovider.Open(root)
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	for _, file := range []string{"assertion-positive-full.yaml", "fa-collection-positive-full.yaml"} {
		doc, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "generated", file))
		if err != nil {
			t.Fatalf("read fixture %s: %v", file, err)
		}
		if _, err := st.Persist(doc); err != nil {
			t.Fatalf("seed %s: %v", file, err)
		}
	}

	req := filepath.Join(t.TempDir(), "request.yaml")
	if err := os.WriteFile(req, []byte("request: disc-cli-001\nscope:\n  classes:\n    - FA-ASSERTION\n"), 0o600); err != nil {
		t.Fatalf("write request: %v", err)
	}

	code, stdout, stderr := runCapture(t, "discovery", "-provider", "filesystem", "-location", root, "-file", req)
	if code != 0 {
		t.Fatalf("discovery exit code = %d, want 0: %s", code, stderr)
	}
	if !strings.Contains(stdout, "LATTICE: discovery") {
		t.Fatalf("discovery stdout missing success-shaped outcome: %q", stdout)
	}
}

// Realised behaviour with no payload fails closed: exit 1, dispatch failure
// on stderr, nothing success-shaped on stdout.
func TestDiscoveryEmptyPayloadFailClosed(t *testing.T) {
	code, stdout, stderr := runCapture(t, "discovery", "-provider", "filesystem", "-location", t.TempDir())
	if code != 1 {
		t.Fatalf("empty payload exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "LATTICE: FAIL (dispatch discovery)") {
		t.Fatalf("empty payload stderr missing dispatch failure: %q", stderr)
	}
	if stdout != "" {
		t.Fatalf("empty payload produced success-shaped stdout: %q", stdout)
	}
}

// The realised query behaviour with no payload fails closed the same way.
func TestQueryEmptyPayloadFailClosed(t *testing.T) {
	code, stdout, stderr := runCapture(t, "query", "-provider", "filesystem", "-location", t.TempDir())
	if code != 1 {
		t.Fatalf("empty payload exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "LATTICE: FAIL (dispatch query)") {
		t.Fatalf("empty payload stderr missing dispatch failure: %q", stderr)
	}
	if stdout != "" {
		t.Fatalf("empty payload produced success-shaped stdout: %q", stdout)
	}
}

// The substrate's open gate still applies before dispatch: unknown provider
// is ET-1 fail closed with exit 1.
func TestBehaviourUnknownProviderFailClosed(t *testing.T) {
	code, _, stderr := runCapture(t, "query", "-provider", "oracle", "-location", t.TempDir())
	if code != 1 {
		t.Fatalf("unknown provider exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "LATTICE: FAIL (open query)") {
		t.Fatalf("unknown provider stderr missing open failure: %q", stderr)
	}
}

// The realised enumeration surface reports an empty class as a legitimate
// empty outcome (exit 0). Record-populated enumeration is covered by the
// direct store and equivalence tests; the CLI surface consumes the same
// provider contract.
func TestEnumerateFilesystem(t *testing.T) {
	root := t.TempDir()
	// Enumerate a class that has no persisted records: empty, exit 0.
	code, stdout, _ := runCapture(t, "enumerate", "-provider", "filesystem", "-location", root, "-class", "FA-ASSERTION")
	if code != 0 {
		t.Fatalf("enumerate empty class exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout, "ENUMERATION: 0 records") {
		t.Fatalf("empty enumeration outcome missing: %q", stdout)
	}
}

// Enumerate usage: missing -class exits 2.
func TestEnumerateUsage(t *testing.T) {
	code, _, stderr := runCapture(t, "enumerate", "-provider", "filesystem", "-location", t.TempDir())
	if code != 2 {
		t.Fatalf("enumerate usage exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "requires -class") {
		t.Fatalf("enumerate usage message missing: %q", stderr)
	}
}

// The realised record-persistence surface (Store.Persist, IA-01) executes
// through the CLI: a conformant fixture document persists on the filesystem
// provider, the record reference is success-shaped on stdout, and the record
// is visible to the enumeration surface afterwards.
func TestPersistFilesystem(t *testing.T) {
	root := t.TempDir()
	doc := filepath.Join(t.TempDir(), "assertion.yaml")
	fixture, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if err := os.WriteFile(doc, fixture, 0o600); err != nil {
		t.Fatalf("write document: %v", err)
	}

	code, stdout, stderr := runCapture(t, "persist", "-provider", "filesystem", "-location", root, "-file", doc)
	if code != 0 {
		t.Fatalf("persist exit code = %d, want 0: %s", code, stderr)
	}
	if !strings.Contains(stdout, "PERSISTED: FA-ASSERTION/asrt-positive-001") {
		t.Fatalf("persist stdout missing success-shaped reference: %q", stdout)
	}

	code, stdout, _ = runCapture(t, "enumerate", "-provider", "filesystem", "-location", root, "-class", "FA-ASSERTION")
	if code != 0 {
		t.Fatalf("post-persist enumerate exit code = %d, want 0", code)
	}
	if !strings.Contains(stdout, "ENUMERATION: 1 records") || !strings.Contains(stdout, "FA-ASSERTION/asrt-positive-001") {
		t.Fatalf("post-persist enumeration missing the persisted record: %q", stdout)
	}
}

// Persist usage: no document (-payload and -file both absent) exits 2;
// both together is a usage error (exit 2).
func TestPersistUsage(t *testing.T) {
	root := t.TempDir()
	code, _, stderr := runCapture(t, "persist", "-provider", "filesystem", "-location", root)
	if code != 2 {
		t.Fatalf("persist no-document exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "persist requires -payload or -file") {
		t.Fatalf("persist usage message missing: %q", stderr)
	}

	code, _, stderr = runCapture(t, "persist", "-provider", "filesystem", "-location", root, "-payload", "x: 1", "-file", "a.yaml")
	if code != 2 {
		t.Fatalf("persist both-document exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "mutually exclusive") {
		t.Fatalf("persist mutually-exclusive message missing: %q", stderr)
	}
}

// Duplicate identity is ET-1 fail closed: persisting the same conformant
// document twice exits 1 with the conflict on stderr and nothing success-
// shaped on stdout (IA-01 §9.3, no silent overwrite).
func TestPersistDuplicateFailClosed(t *testing.T) {
	root := t.TempDir()
	doc := filepath.Join(t.TempDir(), "assertion.yaml")
	fixture, err := os.ReadFile(filepath.Join("..", "..", "tests", "fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if err := os.WriteFile(doc, fixture, 0o600); err != nil {
		t.Fatalf("write document: %v", err)
	}

	if code, _, stderr := runCapture(t, "persist", "-provider", "filesystem", "-location", root, "-file", doc); code != 0 {
		t.Fatalf("first persist exit code = %d, want 0: %s", code, stderr)
	}
	code, stdout, stderr := runCapture(t, "persist", "-provider", "filesystem", "-location", root, "-file", doc)
	if code != 1 {
		t.Fatalf("duplicate persist exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "record already exists") {
		t.Fatalf("duplicate persist stderr missing conflict: %q", stderr)
	}
	if stdout != "" {
		t.Fatalf("duplicate persist produced success-shaped stdout: %q", stdout)
	}
}

// Non-conformant documents are ET-1 fail closed: validation failure persists
// nothing and exits 1.
func TestPersistInvalidDocumentFailClosed(t *testing.T) {
	root := t.TempDir()
	code, stdout, stderr := runCapture(t, "persist", "-provider", "filesystem", "-location", root, "-payload", "not: a lattice document")
	if code != 1 {
		t.Fatalf("invalid document exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "LATTICE: FAIL (persist)") {
		t.Fatalf("invalid document stderr missing fail-closed banner: %q", stderr)
	}
	if stdout != "" {
		t.Fatalf("invalid document produced success-shaped stdout: %q", stdout)
	}
}

// Capabilities reports the declared enumeration capability for each
// certified provider surface reachable without external services.
func TestCapabilitiesReportsEnumeration(t *testing.T) {
	for _, tc := range []struct{ provider, location string }{
		{"filesystem", t.TempDir()},
		{"sqlite", t.TempDir()},
	} {
		code, stdout, stderr := runCapture(t, "capabilities", "-provider", tc.provider, "-location", tc.location)
		if code != 0 {
			t.Fatalf("capabilities (%s) exit code = %d: %s", tc.provider, code, stderr)
		}
		if !strings.Contains(stdout, "supports_enumeration: true") {
			t.Fatalf("capabilities (%s) missing declared enumeration capability: %q", tc.provider, stdout)
		}
	}
}
