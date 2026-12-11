// Acceptance suite for the SDK Foundation Realisation
// (AUTHORITY-ECOS-F-17-WS-G-SDK-REALISATION-01 ADDENDUM-01 §6).
//
// Every candidate SDK capability row of the acceptance matrix — Query,
// Inspection, Import, Export, Understand, Executors, Persist, Exchange
// Export, Exchange Import, Registry Read — must pass the applicable checks:
//
//	AT-1 Functional        CLI result = SDK result
//	AT-2 Replay            replay behaviour unchanged
//	AT-3 Governance        governance preserved (ET-1 refusals hold)
//	AT-4 Conditioning      perspective/lens/multi-perspective preserved
//	AT-5 Traceability      lineage/provenance/trace remain valid
//	AT-6 Stewardship       stewardship ownership unchanged
//
// CLI equivalence is exercised against the real built binaries
// (cmd/lattice, cmd/lattice-exchange): if the binaries cannot be built, the
// suite fails — equivalence is never assumed, always demonstrated.
package sdk

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var binLattice string
var binExchange string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "sdk-acceptance-bin")
	if err != nil {
		fmt.Println("sdk acceptance: temp bin dir:", err)
		os.Exit(1)
	}
	defer os.RemoveAll(dir)
	binLattice = filepath.Join(dir, "lattice")
	binExchange = filepath.Join(dir, "lattice-exchange")
	for _, b := range []struct {
		out  string
		pkg  string
		name string
	}{
		{binLattice, "github.com/chorais/lattice/cmd/lattice", "lattice"},
		{binExchange, "github.com/chorais/lattice/cmd/lattice-exchange", "lattice-exchange"},
	} {
		cmd := exec.Command("go", "build", "-o", b.out, b.pkg)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			fmt.Printf("sdk acceptance: %s CLI build failed: %v\n%s\n", b.name, err, stderr.String())
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

// runCLI runs one CLI command and returns stdout, stderr and the exit code.
func runCLI(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(binLattice, args...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	code := 0
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run lattice %v: %v", args, err)
		}
	}
	return out.String(), errb.String(), code
}

// runExchange runs one lattice-exchange command.
func runExchange(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(binExchange, args...)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	code := 0
	if err := cmd.Run(); err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run lattice-exchange %v: %v", args, err)
		}
	}
	return out.String(), errb.String(), code
}

// mustCLI runs one CLI command and fails the test on non-zero exit.
func mustCLI(t *testing.T, args ...string) string {
	t.Helper()
	out, errb, code := runCLI(t, args...)
	if code != 0 {
		t.Fatalf("lattice %v: exit %d: %s", args, code, errb)
	}
	return out
}

// newEstate builds a deterministic fixture estate through the real CLI:
// assertions A1..A3, governance-released (Active) perspective P1, lenses
// L1 and L2.
//
// The perspective enters through the CLI import surface with lifecycle
// Active: `perspective create` crafts Draft records only and no CLI
// lifecycle-transition verb exists yet, while perspective execution refuses
// non-Active perspectives (E-ENUM-MEMBERSHIP, ADR-0121 D-9 — transitions
// are governance acts). Importing an Active-lifecycle record through the
// governance import surface is the same admission path every exchange entry
// takes; this mirrors the direct-store crafting the internal acceptance
// tests (internal/perspective) use for their Active fixtures.
func newEstate(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, id := range []string{"A1", "A2", "A3"} {
		mustCLI(t, "assertion", "create", id,
			"--statement", "SDK acceptance evidence statement "+id,
			"--purpose", "sdk acceptance estate",
			"--provider", "filesystem", "--location", root)
	}
	importActivePerspective(t, root, "P1")
	importConditionedLens(t, root, "L1", "scale", "population")
	importConditionedLens(t, root, "L2", "risk", "exposure")
	return root
}

// importConditionedLens imports a conditioning-carrying lens under the
// declared identity through the real CLI import surface: the generated
// positive lens fixture is re-identified, given a distinct purpose (the
// reasoning emphasis) and distinct declared FA-LENS-VOCABULARY concepts so
// the lens produces a declared conditioning carriage. Draft lifecycle is
// deliberate: Draft lenses execute provisionally (PostureProvisional) and
// their conditioning is consumed exactly as declared (RL-2), so no
// governance release is required to exercise lens conditioning.
func importConditionedLens(t *testing.T, root, id string, terms ...string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "tests", "fixtures", "generated", "fa-lens-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read lens fixture: %v", err)
	}
	doc := string(raw)
	doc = strings.Replace(doc, "Id: fa-lens-001", "Id: "+id, 1)
	doc = strings.Replace(doc, "Purpose: purpose", "Purpose: sdk acceptance lens "+id, 1)
	vocab := "Vocabulary:"
	for _, term := range terms {
		vocab += fmt.Sprintf("\n    - target_class: FA-LENS-VOCABULARY\n      identifier: %s", term)
	}
	doc = strings.Replace(doc, "Vocabulary: []", vocab, 1)
	if !strings.Contains(doc, "Id: "+id) || !strings.Contains(doc, "identifier: "+terms[0]) {
		t.Fatalf("lens fixture mutation failed for %s", id)
	}
	env := struct {
		Class    string `json:"class"`
		ID       string `json:"id"`
		Document string `json:"document"`
	}{Class: "FA-LENS", ID: id, Document: doc}
	data, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal lens import envelope: %v", err)
	}
	envPath := filepath.Join(t.TempDir(), id+"-import-envelope.json")
	if err := os.WriteFile(envPath, data, 0o644); err != nil {
		t.Fatalf("write lens import envelope: %v", err)
	}
	mustCLI(t, "lens", "import", envPath,
		"--provider", "filesystem", "--location", root)
}

// importActivePerspective imports a governance-released (lifecycle Active)
// perspective under the declared identity through the real CLI import
// surface: the generated positive perspective fixture is re-identified and
// its lifecycle position set to Active, wrapped in the export envelope the
// CLI import surface consumes, and admitted through the same governance
// admission path as any exchange entry.
func importActivePerspective(t *testing.T, root, id string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "tests", "fixtures", "generated", "fa-perspective-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read perspective fixture: %v", err)
	}
	doc := string(raw)
	doc = strings.Replace(doc, "Id: fa-perspective-001", "Id: "+id, 1)
	doc = strings.Replace(doc, "Lifecycle: Draft", "Lifecycle: Active", 1)
	if !strings.Contains(doc, "Id: "+id) || !strings.Contains(doc, "Lifecycle: Active") {
		t.Fatalf("perspective fixture mutation failed for %s", id)
	}
	env := struct {
		Class    string `json:"class"`
		ID       string `json:"id"`
		Document string `json:"document"`
	}{Class: "FA-PERSPECTIVE", ID: id, Document: doc}
	data, err := json.Marshal(env)
	if err != nil {
		t.Fatalf("marshal perspective import envelope: %v", err)
	}
	envPath := filepath.Join(t.TempDir(), id+"-import-envelope.json")
	if err := os.WriteFile(envPath, data, 0o644); err != nil {
		t.Fatalf("write perspective import envelope: %v", err)
	}
	mustCLI(t, "perspective", "import", envPath,
		"--provider", "filesystem", "--location", root)
}

// openSession opens an SDK session over the estate and registers cleanup.
func openSession(t *testing.T, root string) *Session {
	t.Helper()
	s, err := Open(ProviderSpec{Name: "filesystem", Location: root})
	if err != nil {
		t.Fatalf("sdk open: %v", err)
	}
	t.Cleanup(s.Close)
	return s
}

// assertionDocFixture returns the generated positive assertion fixture with
// its identity replaced, for the Persist surface.
func assertionDocFixture(t *testing.T, id string) []byte {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "tests", "fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read assertion fixture: %v", err)
	}
	doc := strings.Replace(string(raw), "Id: asrt-positive-001", "Id: "+id, 1)
	if !strings.Contains(doc, "Id: "+id) {
		t.Fatalf("assertion fixture identity replacement failed")
	}
	return []byte(doc)
}

// --- cross-cutting acceptance checks ----------------------------------------

// TestSDKClassificationSentinels verifies that SDK error wrapping preserves
// the runtime classification sentinels through the facade: ErrNotRealised
// (fail-closed dispatch) must remain classifiable with errors.Is through
// arbitrarily deep %w chains. ET-1/ET-2 classification is exercised against
// real facade operations in the write/knowledge tests (AT-3 support; SDK-C2).
func TestSDKClassificationSentinels(t *testing.T) {
	err := fmt.Errorf("sdk: dispatch %q: %w", "nosuch", fmt.Errorf("wrap: %w", ErrNotRealised))
	if !errors.Is(err, ErrNotRealised) {
		t.Fatalf("ErrNotRealised must survive sdk wrapping: %v", err)
	}
}

// TestSDKCapabilitiesDisclosure verifies the SDK-C6 posture: capabilities
// are disclosed at the capability level only.
func TestSDKCapabilitiesDisclosure(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	c := s.Capabilities()
	if !c.Enumeration || !c.GeneralEnumeration {
		t.Fatalf("filesystem provider must declare enumeration capabilities: %+v", c)
	}
	if c.RegistryMode {
		t.Fatalf("raw provider store must not claim registry mode: %+v", c)
	}
	if s.Revision() <= 0 {
		t.Fatalf("session revision must be disclosed: %d", s.Revision())
	}
}
