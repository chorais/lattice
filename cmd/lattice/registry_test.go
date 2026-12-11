package main

// F14-1-D5 Registry CLI Surface verification: golden operator paths and
// dark fail-closed banners for the registry subcommand family
// (ECOS-F:14:1 WS-14-A). Documents are sourced from the byte-stable
// fixture corpora; no fixture is edited.

import (
	"encoding/json"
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

// TestRegistryResolveCommand — RR-9: the operator resolve surface is a
// read-plane operation that discloses its verdict, revision posture and
// lineage, and fails closed with distinct banners for NOT_FOUND, AMBIGUOUS
// and invalid identifiers (RR-1, RR-4). No silent fallback exists.
func TestRegistryResolveCommand(t *testing.T) {
	root := t.TempDir()
	base := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-asrt-rep-base-001.yaml"))
	code, stdout, stderr := runCapture(t, "registry", "create", "-provider", "filesystem", "-location", root, "-file", base)
	if code != 0 {
		t.Fatalf("create exit code = %d, stderr %q", code, stderr)
	}

	// Golden FOUND path: qualified identifier with posture, lineage and
	// document disclosure.
	code, stdout, stderr = runCapture(t, "registry", "resolve", "-provider", "filesystem", "-location", root, "FA-ASSERTION/asrt-rep-base-001")
	if code != 0 {
		t.Fatalf("resolve exit code = %d, stderr %q", code, stderr)
	}
	for _, want := range []string{
		"REGISTRY: RESOLVE FA-ASSERTION/asrt-rep-base-001 — FOUND (register revision ",
		"state: ACTIVE",
		"current: FA-ASSERTION/asrt-rep-base-001",
		"lineage[0]: FA-ASSERTION/asrt-rep-base-001 (tip)",
		"document: ",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("resolve output missing %q: %q", want, stdout)
		}
	}

	// Bare identifier resolves through the same path (RR-1 grammar).
	code, stdout, _ = runCapture(t, "registry", "resolve", "-provider", "filesystem", "-location", root, "asrt-rep-base-001")
	if code != 0 || !strings.Contains(stdout, "— FOUND (register revision ") {
		t.Fatalf("bare resolve failed: code %d, stdout %q", code, stdout)
	}

	// Revision disclosure: an interior reference resolves against current
	// truth with its lineage disclosed (RR-3).
	succ := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-asrt-rep-succ-001.yaml"))
	code, _, stderr = runCapture(t, "registry", "update", "-provider", "filesystem", "-location", root, "-file", succ)
	if code != 0 {
		t.Fatalf("update exit code = %d, stderr %q", code, stderr)
	}
	code, stdout, _ = runCapture(t, "registry", "resolve", "-provider", "filesystem", "-location", root, "FA-ASSERTION/asrt-rep-base-001")
	if code != 0 {
		t.Fatalf("interior resolve exit code = %d", code)
	}
	for _, want := range []string{
		"superseded: true (resolved reference is an interior revision)",
		"current: FA-ASSERTION/asrt-rep-succ-001",
		"lineage[0]: FA-ASSERTION/asrt-rep-base-001 (root)",
		"lineage[1]: FA-ASSERTION/asrt-rep-succ-001 (tip)",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("interior resolve output missing %q: %q", want, stdout)
		}
	}

	// Tombstone posture: the retirement artefact resolves as its own
	// current truth with its tombstone disclosure.
	tomb := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-asrt-rep-tomb-001.yaml"))
	code, _, stderr = runCapture(t, "registry", "remove", "-provider", "filesystem", "-location", root, "-file", tomb)
	if code != 0 {
		t.Fatalf("remove exit code = %d, stderr %q", code, stderr)
	}
	code, stdout, _ = runCapture(t, "registry", "resolve", "-provider", "filesystem", "-location", root, "FA-ASSERTION/asrt-rep-tomb-001")
	if code != 0 || !strings.Contains(stdout, "tombstone for: FA-ASSERTION/asrt-rep-base-001") {
		t.Fatalf("tombstone resolve failed: code %d, stdout %q", code, stdout)
	}

	// Dark paths: NOT_FOUND and invalid identifiers fail closed with
	// distinct verdicts and exit 1 (RR-4); a missing argument is a usage
	// refusal with exit 2.
	code, _, stderr = runCapture(t, "registry", "resolve", "-provider", "filesystem", "-location", root, "no-such-record")
	if code != 1 || !strings.Contains(stderr, "NOT_FOUND: no registry target carries this identifier") {
		t.Fatalf("NOT_FOUND fail-closed failed: code %d, stderr %q", code, stderr)
	}
	code, _, stderr = runCapture(t, "registry", "resolve", "-provider", "filesystem", "-location", root, "A/B/C")
	if code != 1 || !strings.Contains(stderr, "REGISTRY: FAIL (resolve A/B/C)") {
		t.Fatalf("invalid identifier fail-closed failed: code %d, stderr %q", code, stderr)
	}
	code, _, stderr = runCapture(t, "registry", "resolve", "-provider", "filesystem", "-location", root)
	if code != 2 || !strings.Contains(stderr, "requires an identifier argument") {
		t.Fatalf("missing-argument usage refusal failed: code %d, stderr %q", code, stderr)
	}

	// Read-plane purity (RR-5): resolving repeatedly leaves the register
	// posture unchanged.
	_, before, _ := runCapture(t, "registry", "audit", "-provider", "filesystem", "-location", root)
	for i := 0; i < 3; i++ {
		code, _, _ = runCapture(t, "registry", "resolve", "-provider", "filesystem", "-location", root, "FA-ASSERTION/asrt-rep-succ-001")
		if code != 0 {
			t.Fatalf("repeat resolve %d exit code = %d", i, code)
		}
	}
	_, after, _ := runCapture(t, "registry", "audit", "-provider", "filesystem", "-location", root)
	if before != after {
		t.Fatalf("resolve mutated the register: before %q after %q", before, after)
	}
}

// TestRegistryResolveAmbiguousCommand — RRV-4/RRT-4: an identifier carried
// by two declared classes discloses every candidate and selects no silent
// winner; qualification disambiguates deterministically.
func TestRegistryResolveAmbiguousCommand(t *testing.T) {
	root := t.TempDir()
	docPath := writeFixtureDoc(t, filepath.Join("repository", "rep-doc-asrt-rep-base-001.yaml"))
	// Re-identify the standalone assertion into the shared identifier.
	shared := "rr-cli-shared-001"
	data, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatalf("read assertion doc: %v", err)
	}
	doc := strings.Replace(string(data), "Id: asrt-rep-base-001", "Id: "+shared, 1)
	doc = strings.Replace(doc, "  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000\n", "  Supersedes: []\n", 1)
	if !strings.Contains(doc, "Id: "+shared) {
		t.Fatalf("assertion re-identification failed")
	}
	assertionPath := filepath.Join(t.TempDir(), shared+"-assertion.yaml")
	if err := os.WriteFile(assertionPath, []byte(doc), 0o600); err != nil {
		t.Fatalf("write assertion doc: %v", err)
	}
	code, _, stderr := runCapture(t, "registry", "create", "-provider", "filesystem", "-location", root, "-file", assertionPath)
	if code != 0 {
		t.Fatalf("assertion create exit code = %d, stderr %q", code, stderr)
	}

	// Admit an FA-PERSPECTIVE carrying the same identifier through the
	// perspective import surface.
	raw, err := os.ReadFile(filepath.Join(registryFixtures, "generated", "fa-perspective-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read perspective fixture: %v", err)
	}
	pdoc := strings.Replace(string(raw), "Id: fa-perspective-001", "Id: "+shared, 1)
	pdoc = strings.Replace(pdoc, "Lifecycle: Draft", "Lifecycle: Active", 1)
	if !strings.Contains(pdoc, "Id: "+shared) {
		t.Fatalf("perspective re-identification failed")
	}
	envPath := filepath.Join(t.TempDir(), shared+"-envelope.json")
	env, err := json.Marshal(struct {
		Class    string `json:"class"`
		ID       string `json:"id"`
		Document string `json:"document"`
	}{Class: "FA-PERSPECTIVE", ID: shared, Document: pdoc})
	if err != nil {
		t.Fatalf("marshal import envelope: %v", err)
	}
	if err := os.WriteFile(envPath, env, 0o600); err != nil {
		t.Fatalf("write import envelope: %v", err)
	}
	code, _, stderr = runCapture(t, "perspective", "import", envPath, "-provider", "filesystem", "-location", root)
	if code != 0 {
		t.Fatalf("perspective import exit code = %d, stderr %q", code, stderr)
	}

	// Bare resolution is ambiguous: every candidate is disclosed and no
	// silent winner is selected.
	code, _, stderr = runCapture(t, "registry", "resolve", "-provider", "filesystem", "-location", root, shared)
	if code != 1 {
		t.Fatalf("ambiguous resolve exit code = %d, want 1", code)
	}
	for _, want := range []string{
		"AMBIGUOUS: 2 competing targets, no silent winner selected:",
		"candidate: FA-ASSERTION/" + shared,
		"candidate: FA-PERSPECTIVE/" + shared,
	} {
		if !strings.Contains(stderr, want) {
			t.Fatalf("ambiguous disclosure missing %q: %q", want, stderr)
		}
	}

	// Qualification disambiguates without falling back.
	var qualified string
	code, qualified, _ = runCapture(t, "registry", "resolve", "-provider", "filesystem", "-location", root, "FA-PERSPECTIVE/"+shared)
	if code != 0 || !strings.Contains(qualified, "— FOUND (register revision ") {
		t.Fatalf("qualified resolve failed: code %d, stdout %q", code, qualified)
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
