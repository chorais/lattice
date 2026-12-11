// Governed write surface acceptance tests (AT-1 CLI↔SDK byte parity for
// persist/import/export; AT-3 governance: ET-1 refusals hold, PRESENT-
// IDENTICAL is a disclosed no-op, retirement is never reversed; AT-5 the
// export envelope round-trips byte-exactly — E2E-10).
package sdk

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSDKPersistCLIParity — AT-1: SDK Persist routes through the same
// invocation-runtime store as the CLI persist surface: the record reference
// is identical and the record is retrievable through both surfaces.
func TestSDKPersistCLIParity(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	// Template the estate's own A1 document into a fresh identity so the
	// persisted document is estate-valid.
	env, err := s.ExportRecord("FA-ASSERTION", "A1")
	if err != nil {
		t.Fatalf("export A1 template: %v", err)
	}
	doc := strings.Replace(env.Document, "Id: A1", "Id: P1-PERSIST", 1)
	if doc == env.Document {
		t.Fatalf("persist fixture identity replacement failed")
	}

	ref, err := s.Persist([]byte(doc))
	if err != nil {
		t.Fatalf("sdk persist: %v", err)
	}
	if ref.Class != "FA-ASSERTION" || ref.ID != "P1-PERSIST" {
		t.Fatalf("persist ref = %s, want FA-ASSERTION/P1-PERSIST", ref)
	}

	// CLI parity: the persisted record is retrievable through the CLI
	// surface over the same estate — one record, two surfaces, no second
	// runtime — and the delivered document bytes match the persisted bytes.
	cliOut := mustCLI(t, "query", "assertion://P1-PERSIST",
		"--provider", "filesystem", "--location", root)
	if !strings.Contains(cliOut, "state=ACTIVE") || !strings.Contains(cliOut, "ref=FA-ASSERTION/P1-PERSIST") {
		t.Fatalf("CLI query of the persisted record failed: %s", cliOut)
	}
	st, err := s.ObjectQuery("assertion://P1-PERSIST", false)
	if err != nil {
		t.Fatalf("sdk object query of the persisted record: %v", err)
	}
	if string(st.Document) != doc {
		t.Fatalf("AT-1 persist document divergence: delivered bytes != persisted bytes")
	}

	refs, err := s.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("enumerate: %v", err)
	}
	found := false
	for _, r := range refs {
		if r.ID == "P1-PERSIST" {
			found = true
		}
	}
	if !found {
		t.Fatalf("persisted record must be enumerable: %v", refs)
	}
}

// TestSDKPersistIdentityCollisionFailClosed — AT-3: persisting a document
// whose identity already exists refuses fail closed (no silent overwrite).
func TestSDKPersistIdentityCollisionFailClosed(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	env, err := s.ExportRecord("FA-ASSERTION", "A1")
	if err != nil {
		t.Fatalf("export A1: %v", err)
	}
	if _, err := s.Persist([]byte(env.Document)); err == nil {
		t.Fatalf("persisting an existing identity must refuse")
	} else if !IsET1(err) {
		t.Fatalf("identity collision must classify as ET-1: %v", err)
	}
}

// TestSDKImportOutcomes — AT-1/AT-3: import through Registry Mode admission:
// CREATED when absent, PRESENT-IDENTICAL as a disclosed no-op on
// byte-identical re-import, ET-1 refusal on divergent content. The CLI
// import surface produces the same outcomes for the same inputs.
func TestSDKImportOutcomes(t *testing.T) {
	root := newEstate(t)
	src := openSession(t, root)
	env, err := src.ExportRecord("FA-ASSERTION", "A1")
	if err != nil {
		t.Fatalf("export A1: %v", err)
	}
	envBytes, err := MarshalExportEnvelope(env)
	if err != nil {
		t.Fatalf("marshal envelope: %v", err)
	}

	targetRoot := t.TempDir()
	target := openSession(t, targetRoot)

	ref, outcome, err := target.ImportRecord("FA-ASSERTION", []byte(env.Document))
	if err != nil {
		t.Fatalf("import: %v", err)
	}
	if outcome != OutcomeCreated {
		t.Fatalf("first import outcome = %s, want CREATED", outcome)
	}
	if ref.Class != "FA-ASSERTION" || ref.ID != "A1" {
		t.Fatalf("import ref = %s", ref)
	}

	// Byte-identical re-import: disclosed no-op.
	_, outcome2, err := target.ImportRecord("FA-ASSERTION", []byte(env.Document))
	if err != nil {
		t.Fatalf("re-import: %v", err)
	}
	if outcome2 != OutcomePresentIdentical {
		t.Fatalf("byte-identical re-import outcome = %s, want PRESENT-IDENTICAL", outcome2)
	}

	// Divergent content: refusal, estate unchanged. The divergent-import
	// refusal is the operator's IA-01 §9.3 conflict discipline — the SDK
	// carries the operator refusal verbatim rather than re-classifying
	// governance outcomes at the facade (SDK-C2: no fabricated
	// classification); the estate must be provably unchanged afterwards.
	divergentDoc := env.Document + "\n# divergent\n"
	_, _, err = target.ImportRecord("FA-ASSERTION", []byte(divergentDoc))
	if err == nil || !strings.Contains(err.Error(), "refusing") {
		t.Fatalf("divergent import must refuse with the IA-01 conflict discipline: %v", err)
	}
	_, outcome3, err := target.ImportRecord("FA-ASSERTION", []byte(env.Document))
	if err != nil || outcome3 != OutcomePresentIdentical {
		t.Fatalf("estate must be unchanged after a refused divergent import: outcome %s err %v", outcome3, err)
	}

	// CLI parity: the same envelope imported through the CLI into a fresh
	// estate must be CREATED, and the CLI envelope file must round-trip.
	cliRoot := t.TempDir()
	envPath := filepath.Join(cliRoot, "a1.json")
	if err := os.WriteFile(envPath, envBytes, 0o644); err != nil {
		t.Fatalf("write envelope: %v", err)
	}
	mustCLI(t, "assertion", "import", envPath,
		"--provider", "filesystem", "--location", cliRoot)
	cliOut := mustCLI(t, "assertion", "query", "A1",
		"--provider", "filesystem", "--location", cliRoot)
	if !strings.Contains(cliOut, "state=ACTIVE") {
		t.Fatalf("CLI-imported record must be ACTIVE: %s", cliOut)
	}
}

// TestSDKExportCLIParity — AT-1/AT-5: the SDK envelope marshals
// byte-identically to the CLI envelope file (round-trip integrity, E2E-10);
// the envelope names the chain tip; absence is an ET-2 honest degradation;
// retired identities refuse (VG-2 content withholding).
func TestSDKExportCLIParity(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	// Update A1 so the chain advances: the export must name the tip.
	mustCLI(t, "assertion", "update", "A1",
		"--statement", "SDK acceptance evidence statement A1 (revised)",
		"--provider", "filesystem", "--location", root)

	env, err := s.ExportRecord("FA-ASSERTION", "A1")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if env.ID == "A1" {
		t.Fatalf("export envelope must name the chain tip, not the base identity")
	}

	// Byte parity against the CLI envelope file.
	outPath := filepath.Join(t.TempDir(), "a1-envelope.json")
	mustCLI(t, "assertion", "export", "A1", "--out", outPath,
		"--provider", "filesystem", "--location", root)
	cliBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read CLI envelope: %v", err)
	}
	sdkBytes, err := MarshalExportEnvelope(env)
	if err != nil {
		t.Fatalf("marshal SDK envelope: %v", err)
	}
	if string(cliBytes) != string(sdkBytes) {
		t.Fatalf("AT-1 export envelope divergence: CLI bytes != SDK bytes")
	}

	// The parsed envelope round-trips through the SDK parser.
	parsed, err := ParseImportEnvelope(sdkBytes)
	if err != nil {
		t.Fatalf("parse SDK envelope: %v", err)
	}
	if parsed != env {
		t.Fatalf("AT-5 envelope round-trip divergence: %+v != %+v", parsed, env)
	}

	// Absence: ET-2 honest degradation.
	if _, err := s.ExportRecord("FA-ASSERTION", "ABSENT"); err == nil || !IsET2(err) {
		t.Fatalf("export of an absent identity must be an ET-2 honest degradation: %v", err)
	}

	// Retirement: content withheld (VG-2), refusal — never an empty success.
	mustCLI(t, "assertion", "retire", "A3",
		"--provider", "filesystem", "--location", root)
	if _, err := s.ExportRecord("FA-ASSERTION", "A3"); err == nil {
		t.Fatalf("export of a retired identity must refuse (VG-2)")
	}
}
