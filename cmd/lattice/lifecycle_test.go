package main

// WS-14-C CLI verification estate (F14-3B-D8, F14-3-D10, CG-C gates):
// golden-path verification, dark (fail-closed) verification and the
// provider-switching discipline over the realised lifecycle, provider and
// export/import surfaces.
//
// Tests dispatch through run() exactly as the operator's shell does — the
// same code path, the same exit discipline (refusals 1, honest definitive
// outcomes 0, usage 2). Provider configuration is isolated per test through
// --config paths and cleared environment variables; no test writes the
// working-directory default config.

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/understandingevent"
)

// persistEstateEvent persists one completed Understanding Event into an
// estate through its own event layer. The CLI surface carries no event
// subcommand (M-B5-1-F3 CLI deferral accepted), so the estates that craft
// engrams persist the producing event programmatically: FF-4 (WS-B-5 M-B5-6
// disposition) requires the engram craft's declared event reference to
// resolve in the estate. The construction mirrors the operator and tests
// package event fixtures (full DP-ID-E attribution plus the execution
// provider, determinism profile, reasoning goal, understanding strategy,
// provenance, input state reference and replay metadata carriages).
func persistEstateEvent(t *testing.T, provider, location, id string) {
	t.Helper()
	op, err := operator.Open(invocation.ProviderSpec{Name: provider, Location: location})
	if err != nil {
		t.Fatalf("open %s estate at %s: %v", provider, location, err)
	}
	defer op.Close()
	e, err := understandingevent.NewEvent(id)
	if err != nil {
		t.Fatalf("new event %s: %v", id, err)
	}
	e, err = understandingevent.WithAttribution(e, understandingevent.Attribution{
		RequestedBy: "requested-by-principal",
		ExecutedBy:  "understanding-runtime",
		ReviewedBy:  "governance-review",
		ApprovedBy:  "owning-system",
	})
	if err != nil {
		t.Fatalf("attribution %s: %v", id, err)
	}
	e, err = understandingevent.WithUnderstandingProvider(e, map[string]any{"provider": "test-provider", "model-version": "1.0.0"})
	if err != nil {
		t.Fatalf("provider %s: %v", id, err)
	}
	e, err = understandingevent.WithDeterminismProfile(e, map[string]any{"profile": "deterministic-lens-chain"})
	if err != nil {
		t.Fatalf("determinism profile %s: %v", id, err)
	}
	e, err = understandingevent.WithReasoningGoal(e, map[string]any{"goal": "realise understanding capability", "version": "1.0.0"})
	if err != nil {
		t.Fatalf("reasoning goal %s: %v", id, err)
	}
	e, err = understandingevent.WithUnderstandingStrategy(e, map[string]any{"strategy": "specification-consumption", "version": "1.0.0"})
	if err != nil {
		t.Fatalf("understanding strategy %s: %v", id, err)
	}
	e, err = understandingevent.WithProvenance(e, map[string]any{"class": "System Initiated"})
	if err != nil {
		t.Fatalf("provenance %s: %v", id, err)
	}
	e, err = understandingevent.WithInputStateReference(e, "register-baseline-14")
	if err != nil {
		t.Fatalf("input state reference %s: %v", id, err)
	}
	e, err = understandingevent.WithReplayMetadataNonEmpty(e, map[string]any{"regime": "cand-0126"})
	if err != nil {
		t.Fatalf("replay metadata %s: %v", id, err)
	}
	ec, err := understandingevent.Complete(e)
	if err != nil {
		t.Fatalf("complete event %s: %v", id, err)
	}
	if _, err := understandingevent.Persist(op.Store, ec, 1); err != nil {
		t.Fatalf("persist event %s: %v", id, err)
	}
}

// runCLI dispatches one lattice command, returning stdout, stderr and the
// exit code.
func runCLI(args ...string) (string, string, int) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

// isolateEnv clears the provider environment so config resolution is
// test-local (flags and --config only).
func isolateEnv(t *testing.T) {
	t.Helper()
	t.Setenv(operator.EnvProvider, "")
	t.Setenv(operator.EnvLocation, "")
}

// lifecycleFixture holds one isolated operator estate: a provider location,
// a config file selecting that provider, and the export path.
type lifecycleFixture struct {
	dir      string
	location string
	config   string
	export   string
}

func newLifecycleFixture(t *testing.T, provider string) lifecycleFixture {
	t.Helper()
	isolateEnv(t)
	dir := t.TempDir()
	f := lifecycleFixture{
		dir:      dir,
		config:   filepath.Join(dir, "config.yaml"),
		export:   filepath.Join(dir, "export.json"),
		location: filepath.Join(dir, "estate"),
	}
	if provider == "sqlite" {
		f.location = filepath.Join(dir, "estate-sqlite")
	}
	f.use(t, provider)
	return f
}

// use switches the fixture's provider through the CLI itself (AC-B3-7:
// configuration only; AC-B3-8: no source-code edits).
func (f lifecycleFixture) use(t *testing.T, provider string) {
	t.Helper()
	stdout, stderr, code := runCLI("provider", "use", provider, "-location", f.location, "--config", f.config)
	if code != 0 {
		t.Fatalf("provider use %s: exit %d stderr %s stdout %s", provider, code, stderr, stdout)
	}
}

// exec dispatches one command against the fixture, requiring exit want.
func (f lifecycleFixture) exec(t *testing.T, want int, args ...string) string {
	t.Helper()
	stdout, stderr, code := runCLI(args...)
	if code != want {
		t.Fatalf("lattice %v: exit %d, want %d\nstderr: %s\nstdout: %s", args, code, want, stderr, stdout)
	}
	return stdout
}

// execf dispatches one command with the fixture's common provider/config
// flags appended after the command-specific arguments, requiring exit want.
func (f lifecycleFixture) execf(t *testing.T, want int, common []string, args ...string) string {
	t.Helper()
	return f.exec(t, want, append(args, common...)...)
}

// TestProviderSurface exercises the provider configuration estate
// (F14-3B-D1): list, use, show, verify.
func TestProviderSurface(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	out := f.exec(t, 0, "provider", "list", "--config", f.config)
	if !strings.Contains(out, "* filesystem") || !strings.Contains(out, "sqlite") || !strings.Contains(out, "postgres") {
		t.Fatalf("provider list output incomplete: %s", out)
	}
	out = f.exec(t, 0, "provider", "show", "--config", f.config)
	if !strings.Contains(out, "provider=filesystem") {
		t.Fatalf("provider show output: %s", out)
	}
	out = f.exec(t, 0, "provider", "verify", "--config", f.config)
	if !strings.Contains(out, "PROVIDER: VERIFIED provider=filesystem") || !strings.Contains(out, "enumeration") {
		t.Fatalf("provider verify output: %s", out)
	}
	// Undeclared provider refuses (exit 1).
	f.exec(t, 1, "provider", "use", "oracle", "--config", f.config)
	// Usage exits 2.
	f.exec(t, 2, "provider")
}

// TestAssertionLifecycleGolden exercises the full assertion lifecycle over
// the realised surface (CG-C-4 object lifecycle gate, golden path):
// create -> query -> show -> update -> verify -> export -> retire ->
// verify(RETIRED) -> import (PRESENT-IDENTICAL).
func TestAssertionLifecycleGolden(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	common := []string{"--config", f.config, "-location", f.location}

	out := f.execf(t, 0, common, "assertion", "create", "sample-assertion", "--statement", "The operator estate crafts assertions.")
	if !strings.Contains(out, "CREATED FA-ASSERTION/sample-assertion") || !strings.Contains(out, "assertion://sample-assertion") {
		t.Fatalf("create output: %s", out)
	}
	// The bare ADDENDUM-05 query form resolves provider configuration from
	// the operator environment (flags > env > file > defaults).
	t.Setenv(operator.EnvProvider, "filesystem")
	t.Setenv(operator.EnvLocation, f.location)
	out = f.exec(t, 0, "query", "assertion:sample-assertion")
	if !strings.Contains(out, "QUERY: FOUND assertion://sample-assertion state=ACTIVE") {
		t.Fatalf("query output: %s", out)
	}
	out = f.exec(t, 0, "query", "assertion://sample-assertion", "-trace")
	if !strings.Contains(out, "authority consulted") {
		t.Fatalf("query -trace output: %s", out)
	}
	out = f.execf(t, 0, common, "assertion", "show", "sample-assertion")
	if !strings.Contains(out, "The operator estate crafts assertions.") {
		t.Fatalf("show output: %s", out)
	}
	out = f.execf(t, 0, common, "assertion", "update", "sample-assertion", "--statement", "The successor statement.")
	if !strings.Contains(out, "SUPERSEDED FA-ASSERTION/sample-assertion-2") {
		t.Fatalf("update output: %s", out)
	}
	out = f.execf(t, 0, common, "assertion", "verify", "sample-assertion")
	if !strings.Contains(out, "state=ACTIVE") || !strings.Contains(out, "revalidation held") {
		t.Fatalf("verify output: %s", out)
	}
	out = f.execf(t, 0, common, "assertion", "export", "sample-assertion", "--out", f.export)
	if !strings.Contains(out, "EXPORTED sample-assertion-2") {
		t.Fatalf("export output: %s", out)
	}
	if _, err := os.Stat(f.export); err != nil {
		t.Fatalf("export file missing: %v", err)
	}
	out = f.execf(t, 0, common, "assertion", "retire", "sample-assertion")
	if !strings.Contains(out, "RETIRED sample-assertion") || !strings.Contains(out, "-tomb") {
		t.Fatalf("retire output: %s", out)
	}
	out = f.execf(t, 0, common, "assertion", "verify", "sample-assertion")
	if !strings.Contains(out, "state=RETIRED") {
		t.Fatalf("verify after retire must disclose RETIRED: %s", out)
	}
	// Retired identities export nothing (VG-2 withheld).
	f.execf(t, 1, common, "assertion", "export", "sample-assertion", "--out", filepath.Join(f.dir, "nope.json"))
	// Import after retirement: the record is present byte-identical — a
	// disclosed no-op (ADDENDUM-05 tail; DEL-3 terminality untouched).
	out = f.exec(t, 0, "import", "assertion", f.export)
	if !strings.Contains(out, "outcome=PRESENT-IDENTICAL") {
		t.Fatalf("import after retire output: %s", out)
	}
	// Family import form is equivalent.
	out = f.execf(t, 0, common, "assertion", "import", f.export)
	if !strings.Contains(out, "outcome=PRESENT-IDENTICAL") {
		t.Fatalf("family import output: %s", out)
	}
}

// TestPerspectiveLensEngramGolden exercises the remaining lifecycle
// families (F14-3B-D4..D6). The engram binds the real perspective and
// assertion created in the same estate (AC-B3-4: created objects become
// registry-discoverable and referenceable).
func TestPerspectiveLensEngramGolden(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	common := []string{"--config", f.config, "-location", f.location}
	// FF-4 (WS-B-5 M-B5-6): the engram craft's declared event reference must
	// resolve in the estate — persist the producing event first (no event
	// subcommand exists on the CLI surface; M-B5-1-F3 deferral).
	persistEstateEvent(t, "filesystem", f.location, "ue-golden-001")
	f.execf(t, 0, common, "assertion", "create", "sample-assertion", "--statement", "Knowledge.")
	f.execf(t, 0, common, "perspective", "create", "sample-perspective", "--purpose", "Operator perspective.")
	out := f.execf(t, 0, common, "lens", "create", "sample-lens", "--purpose", "Operator lens.")
	if !strings.Contains(out, "CREATED FA-LENS/sample-lens") {
		t.Fatalf("lens create output: %s", out)
	}
	out = f.execf(t, 0, common, "engram", "create", "sample-engram", "--name", "Operator engram.", "--perspective", "sample-perspective", "--knowledge", "sample-assertion", "--event", "ue-golden-001",
		"--requested-by", "requested-by-principal", "--executed-by", "understanding-runtime", "--reviewed-by", "governance-review", "--approved-by", "owning-system",
		"--provider-identity", "provider-lattice", "--determinism-profile", "deterministic-replay")
	if !strings.Contains(out, "CREATED FA-ENGRAM/sample-engram") {
		t.Fatalf("engram create output: %s", out)
	}
	for _, tc := range []struct{ family, id string }{
		{"perspective", "sample-perspective"},
		{"lens", "sample-lens"},
		{"engram", "sample-engram"},
	} {
		out := f.execf(t, 0, common, tc.family, "verify", tc.id)
		if !strings.Contains(out, "state=ACTIVE") {
			t.Fatalf("%s verify output: %s", tc.family, out)
		}
		out = f.execf(t, 0, common, tc.family, "show", tc.id)
		if !strings.Contains(out, "state=ACTIVE") {
			t.Fatalf("%s show output: %s", tc.family, out)
		}
		out = f.execf(t, 0, common, tc.family, "query", tc.id)
		if !strings.Contains(out, "state=ACTIVE") {
			t.Fatalf("%s query output: %s", tc.family, out)
		}
		out = f.execf(t, 0, common, tc.family, "retire", tc.id)
		if !strings.Contains(out, "RETIRED") {
			t.Fatalf("%s retire output: %s", tc.family, out)
		}
		out = f.execf(t, 0, common, tc.family, "verify", tc.id)
		if !strings.Contains(out, "state=RETIRED") {
			t.Fatalf("%s verify after retire: %s", tc.family, out)
		}
	}
	// Family listing discloses active tips (retired chains excluded).
	out = f.execf(t, 0, common, "engram", "list")
	if !strings.Contains(out, "LISTED 0 addressable records") {
		t.Fatalf("engram list after retire: %s", out)
	}
	f.execf(t, 0, common, "assertion", "create", "asrt-list-001")
	out = f.execf(t, 0, common, "assertion", "list")
	if !strings.Contains(out, "assertion://asrt-list-001") {
		t.Fatalf("assertion list output: %s", out)
	}
}

// TestLifecycleDarkCorpus exercises the fail-closed dark path (CG-C dark
// gate): every refusal exits 1 with the rule disclosed; usage exits 2.
func TestLifecycleDarkCorpus(t *testing.T) {
	f := newLifecycleFixture(t, "filesystem")
	common := []string{"--config", f.config, "-location", f.location}
	// FF-4 (WS-B-5 M-B5-6): the CA-25-2/CA-25-3 dark pins below exercise the
	// explicit-lineage-reference mandate at craft, which fires after event
	// resolution — resolve ue-dark-001 so those pins keep their refusals.
	persistEstateEvent(t, "filesystem", f.location, "ue-dark-001")
	f.execf(t, 0, common, "assertion", "create", "dark-assertion")

	dark := []struct {
		note string
		args []string
	}{
		{"duplicate create is fail-closed (IA-01 §9.3)", []string{"assertion", "create", "dark-assertion"}},
		{"unknown identity show is honest ET-2", []string{"assertion", "show", "dark-absent"}},
		{"unknown identity query is honest ET-2", []string{"query", "assertion://dark-absent"}},
		{"unknown identity verify is honest ET-2", []string{"assertion", "verify", "dark-absent"}},
		{"unknown identity retire is honest refusal", []string{"assertion", "retire", "dark-absent"}},
		{"export of absent identity refuses", []string{"assertion", "export", "dark-absent", "--out", filepath.Join(f.dir, "x.json")}},
		{"import of malformed envelope refuses", []string{"assertion", "import", filepath.Join(f.dir, "absent.json")}},
		{"usage exits 2", []string{"assertion"}},
		{"unknown operation exits 2", []string{"assertion", "transmogrify", "dark-assertion"}},
		{"undeclared provider refuses", []string{"assertion", "create", "x", "-provider", "oracle", "--config", f.config}},
	}
	for _, tc := range dark {
		stdout, stderr, code := runCLI(tc.args...)
		if code != 1 && code != 2 {
			t.Fatalf("%s: exit %d (want 1 or 2) args %v stdout %s", tc.note, code, tc.args, stdout)
		}
		if code == 1 && !strings.Contains(stderr, "FAIL") {
			t.Fatalf("%s: refusal not disclosed on stderr: %s", tc.note, stderr)
		}
	}

	// UPS-9: only classes declaring the Supersedes binding field can
	// supersede; the other families refuse with the rule disclosed.
	f.execf(t, 0, common, "perspective", "create", "dark-perspective")
	_, stderr, code := runCLI(append([]string{"perspective", "update", "dark-perspective"}, common...)...)
	if code != 1 || !(strings.Contains(stderr, "UPS-9") || strings.Contains(stderr, "Supersedes")) {
		t.Fatalf("perspective update refusal: exit %d stderr %s", code, stderr)
	}

	// VG-2: perspective content is not deliverable at access under the
	// certified behaviour estate (B-7 access behaviour is declared for
	// FA-ASSERTION and FA-COLLECTION at Register Revision 17); its export
	// is refused fail-closed with the rule disclosed — an empty envelope
	// is never emitted.
	_, stderr, code = runCLI(append([]string{"perspective", "export", "dark-perspective", "--out", filepath.Join(f.dir, "p.json")}, common...)...)
	if code != 1 || !strings.Contains(stderr, "VG-2") {
		t.Fatalf("withheld-content export refusal: exit %d stderr %s", code, stderr)
	}

	// Retirement is terminal: superseding or re-retiring a retired chain
	// refuses (DEL-3).
	f.execf(t, 0, common, "assertion", "retire", "dark-assertion")
	_, stderr, code = runCLI(append([]string{"assertion", "update", "dark-assertion"}, common...)...)
	if code != 1 || !strings.Contains(stderr, "DEL-3") {
		t.Fatalf("update of retired chain: exit %d stderr %s", code, stderr)
	}
	_, stderr, code = runCLI(append([]string{"assertion", "retire", "dark-assertion"}, common...)...)
	if code != 1 {
		t.Fatalf("second retirement: exit %d stderr %s", code, stderr)
	}

	// WS-B-5 M-B5-5 (F-MB25-A determination, Option B refuse-and-require):
	// the CLI surface inherits the explicit-provenance mandate — an engram
	// create without --perspective or --knowledge is refused typed with the
	// retired placeholder disclosed (CA-25-2/CA-25-3; PI-1: no runtime
	// provenance default, no third path).
	fullEngram := []string{"engram", "create", "dark-engram-refs", "--name", "Refuse-and-require",
		"--event", "ue-dark-001", "--requested-by", "requested-by-principal", "--executed-by", "understanding-runtime",
		"--reviewed-by", "governance-review", "--approved-by", "owning-system",
		"--provider-identity", "provider-lattice", "--determinism-profile", "deterministic-replay"}
	_, stderr, code = runCLI(append(append([]string{}, fullEngram...), common...)...)
	if code != 1 || !strings.Contains(stderr, "fa-perspective-000") || !strings.Contains(stderr, "retired") {
		t.Fatalf("engram create without --perspective: exit %d stderr %s (CA-25-2)", code, stderr)
	}
	knowledgeless := []string{"engram", "create", "dark-engram-refs", "--name", "Refuse-and-require",
		"--perspective", "dark-perspective", "--event", "ue-dark-001", "--requested-by", "requested-by-principal",
		"--executed-by", "understanding-runtime", "--reviewed-by", "governance-review", "--approved-by", "owning-system",
		"--provider-identity", "provider-lattice", "--determinism-profile", "deterministic-replay"}
	_, stderr, code = runCLI(append(knowledgeless, common...)...)
	if code != 1 || !strings.Contains(stderr, "fa-assertion-000") || !strings.Contains(stderr, "retired") {
		t.Fatalf("engram create without --knowledge: exit %d stderr %s (CA-25-3)", code, stderr)
	}
}

// TestProviderSwitching exercises configuration-only provider switching and
// the cross-provider move (AC-B3-7, AC-B3-8, AC-CLI-12): create on
// filesystem, switch the config to sqlite, create there, export from
// sqlite and import into filesystem — no source-code interaction.
func TestProviderSwitching(t *testing.T) {
	isolateEnv(t)
	dir := t.TempDir()
	fsCfg := filepath.Join(dir, "fs.yaml")
	sqlCfg := filepath.Join(dir, "sql.yaml")
	fsLoc := filepath.Join(dir, "fs-estate")
	sqlLoc := filepath.Join(dir, "sql-estate")
	exportPath := filepath.Join(dir, "move.json")

	// Filesystem estate.
	if _, _, code := runCLI("provider", "use", "filesystem", "-location", fsLoc, "--config", fsCfg); code != 0 {
		t.Fatalf("provider use filesystem")
	}
	if _, _, code := runCLI("assertion", "create", "fs-assertion", "--config", fsCfg); code != 0 {
		t.Fatalf("filesystem create")
	}
	// SQLite estate — same commands, different configuration (AC-B3-7).
	if _, _, code := runCLI("provider", "use", "sqlite", "-location", sqlLoc, "--config", sqlCfg); code != 0 {
		t.Fatalf("provider use sqlite")
	}
	if _, _, code := runCLI("assertion", "create", "sql-assertion", "--config", sqlCfg); code != 0 {
		t.Fatalf("sqlite create")
	}
	// Verify through configuration only.
	out, _, code := runCLI("assertion", "verify", "sql-assertion", "--config", sqlCfg)
	if code != 0 || !strings.Contains(out, "state=ACTIVE") {
		t.Fatalf("sqlite verify: exit %d out %s", code, out)
	}
	// Export from sqlite.
	if _, _, code := runCLI("export", "assertion://sql-assertion", "--out", exportPath, "--config", sqlCfg); code != 0 {
		t.Fatalf("sqlite export")
	}
	// Import into filesystem (cross-provider move, AC-B3-6).
	if _, _, code := runCLI("provider", "use", "filesystem", "-location", fsLoc, "--config", fsCfg); code != 0 {
		t.Fatalf("provider re-use filesystem")
	}
	out, _, code = runCLI("import", "assertion", exportPath, "--config", fsCfg)
	if code != 0 || !strings.Contains(out, "outcome=CREATED") {
		t.Fatalf("filesystem import: exit %d out %s", code, out)
	}
	out, _, code = runCLI("query", "assertion://sql-assertion", "--config", fsCfg)
	if code != 0 || !strings.Contains(out, "state=ACTIVE") {
		t.Fatalf("imported object queryable on filesystem: exit %d out %s", code, out)
	}
}

// TestProviderEquivalence verifies behavioural equivalence (CG-C-9,
// AC-B3-11, AC-CLI-12): the identical command sequence produces identical
// operator-visible outcomes on filesystem and sqlite.
func TestProviderEquivalence(t *testing.T) {
	isolateEnv(t)
	sequence := func(provider, dir string) []string {
		cfg := filepath.Join(dir, "config.yaml")
		loc := filepath.Join(dir, "estate")
		var transcript []string
		step := func(args ...string) {
			var stdout, stderr bytes.Buffer
			code := run(args, &stdout, &stderr)
			// Operator-visible equivalence is compared with the per-run
			// temporary paths masked: the transcripts must be identical
			// modulo the storage location itself.
			transcript = append(transcript, strings.ReplaceAll(
				strings.ReplaceAll(fmtStep(code, stdout.String(), stderr.String()), dir, "<estate>"),
				provider, "<provider>"))
		}
		step("provider", "use", provider, "-location", loc, "--config", cfg)
		// FF-4 (WS-B-5 M-B5-6): the engram craft's declared event reference
		// must resolve in the estate — persist the producing event first (no
		// event subcommand exists on the CLI surface; M-B5-1-F3 deferral).
		persistEstateEvent(t, provider, loc, "ue-equiv-001")
		step("assertion", "create", "equiv-assertion", "--statement", "Equivalence.", "--config", cfg)
		step("perspective", "create", "equiv-perspective", "--config", cfg)
		step("lens", "create", "equiv-lens", "--config", cfg)
		step("engram", "create", "equiv-engram", "--perspective", "equiv-perspective", "--knowledge", "equiv-assertion", "--event", "ue-equiv-001", "--config", cfg)
		step("query", "assertion://equiv-assertion", "--config", cfg)
		step("assertion", "update", "equiv-assertion", "--statement", "Equivalence 2.", "--config", cfg)
		step("assertion", "verify", "equiv-assertion", "--config", cfg)
		step("assertion", "retire", "equiv-assertion", "--config", cfg)
		step("assertion", "verify", "equiv-assertion", "--config", cfg)
		return transcript
	}
	fs := sequence("filesystem", t.TempDir())
	sql := sequence("sqlite", t.TempDir())
	for i := range fs {
		if fs[i] != sql[i] {
			t.Fatalf("provider divergence at step %d:\nfilesystem: %s\nsqlite:     %s", i, fs[i], sql[i])
		}
	}
}

func fmtStep(code int, stdout, stderr string) string {
	return fmt.Sprintf("exit=%d out=%s err=%s", code, stdout, stderr)
}
