package main

// F14-1-D5 Registry CLI Surface verification: golden operator paths and
// dark fail-closed banners for the registry subcommand family
// (ECOS-F:14:1 WS-14-A). Documents are sourced from the byte-stable
// fixture corpora; no fixture is edited.

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	fsprovider "github.com/chorais/lattice/internal/store/fs"
)

var registryFixtures = filepath.Join("..", "..", "tests", "fixtures")

func writeFixtureDoc(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(registryFixtures, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	path := filepath.Join(t.TempDir(), "doc.yaml")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write document: %v", err)
	}
	return path
}

func seedProviderFixture(t *testing.T, name string) string {
	t.Helper()
	root := t.TempDir()
	st, err := fsprovider.Open(root)
	if err != nil {
		t.Fatalf("open provider: %v", err)
	}
	doc, err := os.ReadFile(filepath.Join(registryFixtures, name))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if _, err := st.Persist(doc); err != nil {
		t.Fatalf("seed fixture: %v", err)
	}
	return root
}

func TestRegistryFamiliesCommand(t *testing.T) {
	code, stdout, stderr := runCapture(t, "registry", "families", "-provider", "filesystem", "-location", t.TempDir())
	if code != 0 {
		t.Fatalf("families exit code = %d, stderr %q", code, stderr)
	}
	for _, family := range []string{"AUTHORITY", "IDENTITY", "TOPOLOGY", "CAPABILITY", "ROUTING"} {
		if !strings.Contains(stdout, family) {
			t.Fatalf("families output missing %s: %q", family, stdout)
		}
	}
	if !strings.Contains(stdout, "FA-ASSERTION") || !strings.Contains(stdout, "FABRIC-FF-B") {
		t.Fatalf("families output missing scoped classes: %q", stdout)
	}

	code, stdout, _ = runCapture(t, "registry", "families", "-provider", "filesystem", "-location", t.TempDir(), "-family", "AUTHORITY")
	if code != 0 || !strings.Contains(stdout, "FA-ASSERTION") {
		t.Fatalf("single-family disclosure failed: code %d, stdout %q", code, stdout)
	}
}

func TestRegistryCreateEnumerateQueryLifecycle(t *testing.T) {
	root := t.TempDir()
	doc := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-asrt-rep-base-001.yaml"))

	code, stdout, stderr := runCapture(t, "registry", "create", "-provider", "filesystem", "-location", root, "-file", doc)
	if code != 0 {
		t.Fatalf("create exit code = %d, stderr %q", code, stderr)
	}
	if !strings.Contains(stdout, "REGISTRY: CREATED FA-ASSERTION/asrt-rep-base-001") {
		t.Fatalf("create banner missing: %q", stdout)
	}

	code, stdout, _ = runCapture(t, "registry", "enumerate", "-provider", "filesystem", "-location", root, "-class", "FA-ASSERTION")
	if code != 0 || !strings.Contains(stdout, "ACTIVE FA-ASSERTION/asrt-rep-base-001") {
		t.Fatalf("enumerate failed: code %d, stdout %q", code, stdout)
	}
	if !strings.Contains(stdout, "REGISTRY: ENUMERATED 1 records") {
		t.Fatalf("enumerate count banner missing: %q", stdout)
	}

	code, stdout, _ = runCapture(t, "registry", "query", "-provider", "filesystem", "-location", root, "-class", "FA-ASSERTION", "-id", "asrt-rep-base-001")
	if code != 0 {
		t.Fatalf("query exit code = %d", code)
	}
	for _, want := range []string{"state: ACTIVE", "tip: FA-ASSERTION/asrt-rep-base-001", "document:"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("query output missing %q: %q", want, stdout)
		}
	}

	code, stdout, _ = runCapture(t, "registry", "search", "-provider", "filesystem", "-location", root, "-class", "FA-ASSERTION", "-pattern", "asrt-rep")
	if code != 0 || !strings.Contains(stdout, "REGISTRY: SEARCH 1 hits") {
		t.Fatalf("search failed: code %d, stdout %q", code, stdout)
	}
}

func TestRegistryUpdateRemoveLifecycle(t *testing.T) {
	root := t.TempDir()
	base := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-asrt-rep-base-001.yaml"))
	succ := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-asrt-rep-succ-001.yaml"))
	tomb := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-asrt-rep-tomb-001.yaml"))

	for _, tc := range []struct {
		op   string
		doc  string
		want string
	}{
		{"create", base, "REGISTRY: CREATED FA-ASSERTION/asrt-rep-base-001"},
		{"update", succ, "REGISTRY: UPDATED FA-ASSERTION/asrt-rep-succ-001"},
		{"remove", tomb, "REGISTRY: REMOVED FA-ASSERTION/asrt-rep-tomb-001"},
	} {
		code, stdout, stderr := runCapture(t, "registry", tc.op, "-provider", "filesystem", "-location", root, "-file", tc.doc)
		if code != 0 || !strings.Contains(stdout, tc.want) {
			t.Fatalf("%s failed: code %d, stdout %q, stderr %q", tc.op, code, stdout, stderr)
		}
	}

	code, stdout, _ := runCapture(t, "registry", "enumerate", "-provider", "filesystem", "-location", root, "-class", "FA-ASSERTION")
	if code != 0 {
		t.Fatalf("enumerate exit code = %d", code)
	}
	if !strings.Contains(stdout, "RETIRED FA-ASSERTION/asrt-rep-base-001 (by FA-ASSERTION/asrt-rep-tomb-001)") {
		t.Fatalf("enumerate missing retirement disclosure: %q", stdout)
	}
	if !strings.Contains(stdout, "TOMBSTONE FA-ASSERTION/asrt-rep-tomb-001 (for FA-ASSERTION/asrt-rep-base-001)") {
		t.Fatalf("enumerate missing tombstone disclosure: %q", stdout)
	}

	// Terminal retirement retries degrade explicitly (DEL-2).
	code, _, retryErr := runCapture(t, "registry", "remove", "-provider", "filesystem", "-location", root, "-file", tomb)
	if code != 1 || !strings.Contains(retryErr, "REGISTRY: FAIL (remove)") {
		t.Fatalf("terminal retirement retry: code %d, stderr %q", code, retryErr)
	}
}

func TestRegistryValidateCommand(t *testing.T) {
	root := t.TempDir()
	valid := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-asrt-rep-base-001.yaml"))
	stale := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-stale-revision.yaml"))

	code, stdout, stderr := runCapture(t, "registry", "validate", "-provider", "filesystem", "-location", root, "-file", valid)
	if code != 0 || !strings.Contains(stdout, "REGISTRY: VALID") {
		t.Fatalf("valid document rejected: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}

	code, stdout, _ = runCapture(t, "registry", "validate", "-provider", "filesystem", "-location", root, "-file", stale)
	if code != 1 || !strings.Contains(stdout, "RM-1") {
		t.Fatalf("stale-revision validate: code %d, stdout %q", code, stdout)
	}
	if !strings.Contains(stdout, "REGISTRY: NOT CONFORMANT") {
		t.Fatalf("non-conformance banner missing: %q", stdout)
	}

	// Conditions-never-records: validation admits nothing.
	code, stdout, _ = runCapture(t, "registry", "enumerate", "-provider", "filesystem", "-location", root, "-class", "FA-ASSERTION")
	if code != 0 || !strings.Contains(stdout, "REGISTRY: ENUMERATED 0 records") {
		t.Fatalf("validation mutated the estate: code %d, stdout %q", code, stdout)
	}
}

func TestRegistryReconcileAuditExportCommands(t *testing.T) {
	root := seedProviderFixture(t, filepath.Join("repository", "rep-doc-asrt-rep-base-001.yaml"))

	code, stdout, stderr := runCapture(t, "registry", "reconcile", "-provider", "filesystem", "-location", root)
	if code != 0 || !strings.Contains(stdout, "REGISTRY: RECONCILED") {
		t.Fatalf("reconcile failed: code %d, stdout %q, stderr %q", code, stdout, stderr)
	}

	code, stdout, _ = runCapture(t, "registry", "audit", "-provider", "filesystem", "-location", root)
	if code != 0 {
		t.Fatalf("audit exit code = %d", code)
	}
	if !strings.Contains(stdout, "registry mode true") || !strings.Contains(stdout, "records: 1") {
		t.Fatalf("audit disclosure missing: %q", stdout)
	}

	code, stdout, _ = runCapture(t, "registry", "export", "-provider", "filesystem", "-location", root, "-class", "FA-ASSERTION")
	if code != 0 || !strings.Contains(stdout, "ACTIVE FA-ASSERTION/asrt-rep-base-001") {
		t.Fatalf("export failed: code %d, stdout %q", code, stdout)
	}
}

func TestRegistryFamilyScopeRefusalFailClosed(t *testing.T) {
	root := t.TempDir()
	identityDoc := writeFixtureDoc(t, filepath.Join("generated", "fb-trust-posture-record-positive-full.yaml"))

	// The document is admissible through the unscoped surface...
	code, _, unscopedErr := runCapture(t, "registry", "create", "-provider", "filesystem", "-location", root, "-file", identityDoc)
	if code != 0 {
		t.Fatalf("unscoped create failed: code %d, stderr %q", code, unscopedErr)
	}
	otherRoot := t.TempDir()
	// ...but refused through the authority family's declared scope.
	code, scopedOut, scopedErr := runCapture(t, "registry", "create", "-provider", "filesystem", "-location", otherRoot, "-family", "AUTHORITY", "-file", identityDoc)
	if code != 1 {
		t.Fatalf("out-of-scope create exit code = %d, want 1", code)
	}
	if !strings.Contains(scopedErr, "F14-1-SCOPE") {
		t.Fatalf("scope refusal banner missing: %q", scopedErr)
	}
	if scopedOut != "" {
		t.Fatalf("refused operation produced success-shaped stdout: %q", scopedOut)
	}
}

func TestRegistryUsageFailures(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no operation", []string{"registry"}, "registry requires an operation"},
		{"unknown operation", []string{"registry", "teleport", "-provider", "filesystem", "-location", t.TempDir()}, "unknown registry operation"},
		{"enumerate without class", []string{"registry", "enumerate", "-provider", "filesystem", "-location", t.TempDir()}, "requires -class"},
		{"query without id", []string{"registry", "query", "-provider", "filesystem", "-location", t.TempDir(), "-class", "FA-ASSERTION"}, "requires -class and -id"},
		{"create without document", []string{"registry", "create", "-provider", "filesystem", "-location", t.TempDir()}, "requires -payload or -file"},
		{"mutually exclusive document args", []string{"registry", "create", "-provider", "filesystem", "-location", t.TempDir(), "-payload", "x", "-file", "y"}, "mutually exclusive"},
		{"export without class", []string{"registry", "export", "-provider", "filesystem", "-location", t.TempDir()}, "requires -class"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			code, _, stderr := runCapture(t, tc.args...)
			if code != 2 {
				t.Fatalf("usage exit code = %d, want 2", code)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Fatalf("usage message missing %q: %q", tc.want, stderr)
			}
		})
	}
}

func TestRegistryDarkAdmissionFailClosed(t *testing.T) {
	root := t.TempDir()
	stale := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-stale-revision.yaml"))

	code, stdout, stderr := runCapture(t, "registry", "create", "-provider", "filesystem", "-location", root, "-file", stale)
	if code != 1 {
		t.Fatalf("stale-revision create exit code = %d, want 1", code)
	}
	if !strings.Contains(stderr, "REGISTRY: FAIL (create)") {
		t.Fatalf("fail-closed banner missing: %q", stderr)
	}
	if stdout != "" {
		t.Fatalf("refused admission produced success-shaped stdout: %q", stdout)
	}

	// Absent-reference query degrades explicitly (ET-2), never success-shaped.
	code, _, stderr = runCapture(t, "registry", "query", "-provider", "filesystem", "-location", root, "-class", "FA-ASSERTION", "-id", "asrt-absent-999")
	if code != 1 || !strings.Contains(stderr, "REGISTRY: FAIL (query") {
		t.Fatalf("absent query: code %d, stderr %q", code, stderr)
	}
}

func TestRegistrySqliteProvider(t *testing.T) {
	root := t.TempDir()
	doc := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-asrt-rep-base-001.yaml"))

	code, stdout, stderr := runCapture(t, "registry", "create", "-provider", "sqlite", "-location", root, "-file", doc)
	if code != 0 {
		t.Fatalf("sqlite create exit code = %d, stderr %q", code, stderr)
	}
	code, stdout, _ = runCapture(t, "registry", "enumerate", "-provider", "sqlite", "-location", root, "-class", "FA-ASSERTION")
	if code != 0 || !strings.Contains(stdout, "REGISTRY: ENUMERATED 1 records") {
		t.Fatalf("sqlite enumerate failed: code %d, stdout %q", code, stdout)
	}
}
