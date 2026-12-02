package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/fidelity"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

// The C-12 implementation-grade fidelity contract (ECOS-F:13:2 Work
// Package D; GAP-5/HR-5; docs/fidelity/c12-fidelity-contract.md) is
// verified here at the integration level: a golden evidence chain built
// through the real admission pipeline, the dark orphan path, the
// walk-integrity path for records that bypass admission, and the empty-
// estate posture. The provenance-presence and trust-carriage dark paths
// are unreachable through a conforming store and are exercised at the
// unit level (internal/fidelity/fidelity_test.go) — that reachability
// split is itself the FID-3 layering evidence.

// fidelityGoldenChain builds, through the real admission pipeline, a fully
// resolvable evidence chain covering all six walked claim classes:
//
//	assertion (FA-ASSERTION/asrt-positive-001)
//	  └── ECOS-UNDERSTANDING (Evidence, Source Knowledge)
//	        └── ECOS-REEVAL (Trigger Origin, Pinned Inputs)
//	ff-evolution-evidence (FF-EVOLUTION-EVIDENCE)
//	  └── FF-MATURITY-EVIDENCE (Supporting Evolution Evidence)
//	        └── FF-MATURITY-CANDIDATE (Supporting Evidence)
//	  └── FF-DISSONANCE-EVIDENCE (Supporting Evolution Evidence,
//	                             Supporting Engrams → engram)
//	        └── FF-DISSONANCE-CANDIDATE (Supporting Evidence)
//
// Phantom fixture references (-000 suffixes) on designation fields are
// deliberately left unresolved: FID-2 counts them informationally and
// never existence-checks them.
func fidelityGoldenChain(t *testing.T) *fs.Provider {
	t.Helper()
	p, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	persist := func(name string, replacements ...[2]string) {
		t.Helper()
		doc := fixtureBytes(t, name)
		for _, r := range replacements {
			doc = replaceLayerA(t, doc, r[0], r[1])
		}
		if _, err := p.Persist(doc); err != nil {
			t.Fatalf("persist %s: %v", name, err)
		}
	}

	// Resolution targets.
	persist("assertion-positive-full.yaml")
	persist("fa-engram-positive-full.yaml")
	persist("ff-evolution-evidence-positive-full.yaml")

	// Claim chain, parents before children.
	persist("ff-maturity-evidence-positive-full.yaml",
		[2]string{"ff-evolution-evidence-000", "ff-evolution-evidence-001"})
	persist("ff-maturity-candidate-positive-full.yaml",
		[2]string{"ff-maturity-evidence-000", "ff-maturity-evidence-001"})
	persist("ff-dissonance-evidence-positive-full.yaml",
		[2]string{"ff-evolution-evidence-000", "ff-evolution-evidence-001"},
		[2]string{"fa-engram-000", "fa-engram-001"})
	persist("ff-dissonance-candidate-positive-full.yaml",
		[2]string{"ff-dissonance-evidence-000", "ff-dissonance-evidence-001"})
	persist("ecos-understanding-positive-full.yaml",
		[2]string{"fa-assertion-000", "asrt-positive-001"})
	persist("ecos-reeval-positive-full.yaml",
		[2]string{"ecos-understanding-000", "ecos-understanding-001"})
	return p
}

// FV-1 — golden: every walked claim record's evidence-path references
// resolve; designation references are counted, never checked; the closed
// scope check binds the real register and generated contract layer.
func TestFidelityGoldenChainAllReferencesResolve(t *testing.T) {
	p := fidelityGoldenChain(t)
	report, err := fidelity.Run(fidelity.Config{StoreRoot: p.Root()})
	if err != nil {
		t.Fatalf("fidelity run: %v", err)
	}
	if !report.Pass {
		for _, c := range report.Checks {
			if !c.Pass {
				t.Errorf("%s failed: %s", c.ID, c.Detail)
			}
		}
		t.Fatal("fidelity report must pass on the golden chain")
	}

	// Exact check surface: FID-6, FID-WALK, FID-3, FID-4 and six FID-1
	// class checks.
	want := map[string]bool{
		"FID-6":                         true,
		"FID-WALK":                      true,
		"FID-3":                         true,
		"FID-4":                         true,
		"FID-1:FF-MATURITY-CANDIDATE":   true,
		"FID-1:FF-MATURITY-EVIDENCE":    true,
		"FID-1:FF-DISSONANCE-CANDIDATE": true,
		"FID-1:FF-DISSONANCE-EVIDENCE":  true,
		"FID-1:ECOS-UNDERSTANDING":      true,
		"FID-1:ECOS-REEVAL":             true,
	}
	if len(report.Checks) != len(want) {
		t.Fatalf("check count %d, want %d", len(report.Checks), len(want))
	}
	for _, c := range report.Checks {
		if !want[c.ID] {
			t.Fatalf("unexpected check %s", c.ID)
		}
		delete(want, c.ID)
	}
	if len(want) != 0 {
		t.Fatalf("missing checks: %v", want)
	}

	// Walk counters: all six classes walked; eight evidence-path
	// references checked; five designation references counted (four
	// Subjects + one Trigger Origin); eight trust carriage surfaces
	// (Provenance + Metadata on the two provenance-declaring classes;
	// Metadata only on the four FF claim classes).
	if report.RecordsWalked != 6 || report.ClassesWalked != 6 {
		t.Fatalf("walked %d records across %d classes, want 6/6", report.RecordsWalked, report.ClassesWalked)
	}
	if report.ReferencesChecked != 8 {
		t.Fatalf("references checked %d, want 8", report.ReferencesChecked)
	}
	if report.DesignationRefs != 5 {
		t.Fatalf("designation references %d, want 5", report.DesignationRefs)
	}
	if report.TrustSurfacesScanned != 8 {
		t.Fatalf("trust carriage surfaces %d, want 8", report.TrustSurfacesScanned)
	}
}

// FV-2 — dark: a claim record whose evidence-path reference does not
// resolve is a typed orphan finding, fail-closed, naming the target.
func TestFidelityOrphanFindingFailClosed(t *testing.T) {
	p, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	// Persist the maturity candidate unedited: its Supporting Evidence
	// references FF-MATURITY-EVIDENCE/ff-maturity-evidence-000, which does
	// not exist in this estate.
	if _, err := p.Persist(fixtureBytes(t, "ff-maturity-candidate-positive-full.yaml")); err != nil {
		t.Fatalf("persist maturity candidate: %v", err)
	}

	report, err := fidelity.Run(fidelity.Config{StoreRoot: p.Root()})
	if err != nil {
		t.Fatalf("fidelity run: %v", err)
	}
	if report.Pass {
		t.Fatal("orphan evidence reference must fail the report")
	}
	var orphan *fidelity.Check
	for i := range report.Checks {
		if report.Checks[i].ID == "FID-1:FF-MATURITY-CANDIDATE" {
			orphan = &report.Checks[i]
		}
	}
	if orphan == nil || orphan.Pass {
		t.Fatal("FID-1:FF-MATURITY-CANDIDATE must fail")
	}
	if !strings.Contains(orphan.Detail, "ff-maturity-evidence-000") ||
		!strings.Contains(orphan.Detail, "typed orphan FF-MATURITY-EVIDENCE/ff-maturity-evidence-000") {
		t.Fatalf("orphan finding must name the target: %s", orphan.Detail)
	}
	// The scope and walk-integrity planes are unaffected by a semantic
	// orphan: the failure is the fidelity finding, nothing else.
	for _, c := range report.Checks {
		if c.ID == "FID-6" && !c.Pass {
			t.Fatalf("FID-6 must not fail on a semantic orphan: %s", c.Detail)
		}
		if c.ID == "FID-WALK" && !c.Pass {
			t.Fatalf("FID-WALK must not fail on a semantic orphan: %s", c.Detail)
		}
	}
}

// FV-3 — dark: a record injected into the provider-structured storage
// without passing admission cannot reach the decoded object plane at all;
// it fails retrieval revalidation and surfaces as a walk-integrity finding,
// never as a silently skipped record.
func TestFidelityWalkIntegrityRejectsNonConformantRecord(t *testing.T) {
	p := fidelityGoldenChain(t)

	// Injection 1: an ECOS-UNDERSTANDING document with its Provenance block
	// removed — layer-1 would have refused it (exactly-one StructuredRecord);
	// direct storage injection bypasses admission, so retrieval revalidation
	// is the guard, and the fidelity walk must surface it.
	stripped := fixtureBytes(t, "ecos-understanding-positive-full.yaml")
	stripped = replaceLayerA(t, stripped, "ecos-understanding-001", "ecos-understanding-raw-test")
	stripped = []byte(strings.ReplaceAll(string(stripped), "  Provenance:\n    note: Provenance\n", ""))
	if !strings.Contains(string(stripped), "ecos-understanding-raw-test") {
		t.Fatal("injection 1 must carry its injected identity")
	}

	// Injection 2: a well-formed FF-MATURITY-EVIDENCE document filed under
	// the ECOS-UNDERSTANDING class directory — retrieval succeeds (the
	// document validates) but the envelope type does not match the walked
	// class.
	mismatched := fixtureBytes(t, "ff-maturity-evidence-positive-full.yaml")
	mismatched = replaceLayerA(t, mismatched, "ff-maturity-evidence-001", "ecos-understanding-type-mismatch")

	for name, doc := range map[string][]byte{
		"ecos-understanding-raw-test.yaml":      stripped,
		"ecos-understanding-type-mismatch.yaml": mismatched,
	} {
		dir := filepath.Join(p.Root(), "records", "ECOS-UNDERSTANDING")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatalf("mkdir injection dir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), doc, 0o644); err != nil {
			t.Fatalf("write injection %s: %v", name, err)
		}
	}

	report, err := fidelity.Run(fidelity.Config{StoreRoot: p.Root()})
	if err != nil {
		t.Fatalf("fidelity run: %v", err)
	}
	if report.Pass {
		t.Fatal("non-conformant injected records must fail the report")
	}
	var walkCheck *fidelity.Check
	for i := range report.Checks {
		if report.Checks[i].ID == "FID-WALK" {
			walkCheck = &report.Checks[i]
		}
	}
	if walkCheck == nil || walkCheck.Pass {
		t.Fatal("FID-WALK must fail on injected records")
	}
	if !strings.Contains(walkCheck.Detail, "ecos-understanding-raw-test") {
		t.Fatalf("walk integrity must name the retrieval-failed record: %s", walkCheck.Detail)
	}
	if !strings.Contains(walkCheck.Detail, "ecos-understanding-type-mismatch") {
		t.Fatalf("walk integrity must name the type-mismatched record: %s", walkCheck.Detail)
	}
	// The decoded-object planes still hold for the admissible estate: the
	// FID-3 and FID-4 checks must not be corrupted by the injected records.
	for _, c := range report.Checks {
		if (c.ID == "FID-3" || c.ID == "FID-4") && !c.Pass {
			t.Fatalf("%s must not fail on injected records it never decoded: %s", c.ID, c.Detail)
		}
	}
}

// FV-4 — empty-estate posture: an estate with no claim records is a
// legitimate, deterministic outcome (matching Scoped Read-Path Enumeration
// semantics): the report passes with zero records walked, and non-vacuity
// of the check surface is proven by FV-1, not by the empty estate.
func TestFidelityEmptyEstatePassesWithZeroRecords(t *testing.T) {
	p, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	report, err := fidelity.Run(fidelity.Config{StoreRoot: p.Root()})
	if err != nil {
		t.Fatalf("fidelity run: %v", err)
	}
	if !report.Pass {
		for _, c := range report.Checks {
			if !c.Pass {
				t.Errorf("%s failed: %s", c.ID, c.Detail)
			}
		}
		t.Fatal("empty estate must pass the fidelity walk")
	}
	if report.RecordsWalked != 0 || report.ClassesWalked != 0 || report.ReferencesChecked != 0 {
		t.Fatalf("empty estate counters must be zero: %+v", report)
	}
	for _, c := range report.Checks {
		if !c.Pass {
			t.Fatalf("all checks must pass on the empty estate: %s failed", c.ID)
		}
	}
	if len(report.Checks) != 10 {
		t.Fatalf("check surface must be complete even when empty: %d checks", len(report.Checks))
	}
}

// FV-5 — machine-readable report: the CLI report shape marshals and
// carries the check surface verbatim (certification evidence assembly
// consumes this shape).
func TestFidelityReportIsMachineReadable(t *testing.T) {
	p := fidelityGoldenChain(t)
	report, err := fidelity.Run(fidelity.Config{StoreRoot: p.Root()})
	if err != nil {
		t.Fatalf("fidelity run: %v", err)
	}
	data, err := yaml.Marshal(report)
	if err != nil {
		t.Fatalf("marshal report: %v", err)
	}
	var decoded fidelity.Report
	if err := yaml.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("round-trip report: %v", err)
	}
	if !decoded.Pass || len(decoded.Checks) != len(report.Checks) {
		t.Fatal("report round-trip must preserve the verdict and check surface")
	}
}
