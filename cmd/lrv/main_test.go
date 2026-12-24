package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/descriptor"
	"github.com/chorais/lattice/internal/journal"
	"gopkg.in/yaml.v3"
)

// verificationDescriptor is the bridge verification descriptor of record —
// infrastructure verification only, not a corpus example (A1-REALISATION-01
// §3: no corpus examples are created under this commission).
const verificationDescriptor = `id: EX-BRIDGE-VERIFY
schema_version: 1
title: Descriptor Bridge Verification
domain: knowledge
category: infrastructure-verification
purpose: Verify that the harness loads, validates, digests and binds a descriptor before any runtime stage executes.
questions:
  - What does the declared evidence establish about the descriptor bridge?
perspectives:
  - observational
lenses:
  - lens-iv-elevate
evidence:
  - id: E1
    source: verification record
    content: A declared verification record binding the working set.
  - id: E2
    source: verification record
    content: A second declared verification record.
expected:
  contradictions_visible: true
  governance_bypass_count: 0
  lineage_required: true
`

func writeDescriptor(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "descriptor.yaml")
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func runDescriptor(t *testing.T, descPath string, mutate func(*runConfig)) (*journal.Journal, error) {
	t.Helper()
	out := filepath.Join(t.TempDir(), "journal.yaml")
	cfg := runConfig{
		journalOut:     out,
		example:        "EX-K1-HARNESS",
		corpusVersion:  "lrv-corpus-v1",
		executedAt:     "2026-12-07T00:00:00Z",
		descriptorPath: descPath,
	}
	if mutate != nil {
		mutate(&cfg)
	}
	err := run(cfg)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("journal not written: %v", err)
	}
	j, err := journal.Verify(data)
	if err != nil {
		t.Fatalf("emitted journal does not verify: %v", err)
	}
	return j, nil
}

// RISK-01 Determination A (R-1; DIS-O1) — declared confidence families are
// visible at the J-4 input surface of the journal (the trust surface of the
// LRV programme), carried for descriptor-driven runs conditioned or not, and
// records with no declared family omit the field entirely
// (optional-means-optional).
func TestGJ4ConfidenceFamilyVisible(t *testing.T) {
	familyDescriptor := `id: EX-FAMILY-VISIBILITY
schema_version: 1
title: Family Visibility Verification
domain: knowledge
category: infrastructure-verification
purpose: Verify that declared confidence families are visible at the J-4 input surface.
questions:
  - What does the declared evidence establish about the family surface?
perspectives:
  - observational
lenses:
  - lens-iv-elevate
evidence:
  - id: E1
    source: verification record
    confidence_family: Observed
    content: A declared verification record carrying a declared family.
  - id: E2
    source: verification record
    content: A declared verification record with no declared family.
expected:
  contradictions_visible: true
  governance_bypass_count: 0
  lineage_required: true
perspective_bindings:
  observational:
    explanation: Verification posture binding the declared evidence.
`
	// Conditioned run — the declared family is visible at J-4 and the
	// undeclared record materialises no family.
	j, err := runDescriptor(t, writeDescriptor(t, familyDescriptor), func(c *runConfig) {
		c.perspectiveName = "observational"
	})
	if err != nil {
		t.Fatalf("conditioned run: %v", err)
	}
	var sawFamily, sawBare bool
	for _, r := range j.Inputs.Records {
		switch r.Identifier {
		case "asrt-lrv-e1":
			if r.ConfidenceFamily != "Observed" {
				t.Fatalf("declared family not visible at J-4 for asrt-lrv-e1: %+v", r)
			}
			sawFamily = true
		case "asrt-lrv-e2":
			if r.ConfidenceFamily != "" {
				t.Fatalf("undeclared family materialised at J-4 for asrt-lrv-e2: %+v", r)
			}
			sawBare = true
		}
	}
	if !sawFamily || !sawBare {
		t.Fatalf("expected corpus records missing from J-4 (family %v, bare %v)", sawFamily, sawBare)
	}
	// Unconditioned run of the same descriptor — family carriage is a
	// descriptor property, not a conditioning property.
	j2, err := runDescriptor(t, writeDescriptor(t, familyDescriptor), nil)
	if err != nil {
		t.Fatalf("unconditioned run: %v", err)
	}
	for _, r := range j2.Inputs.Records {
		if r.Identifier == "asrt-lrv-e1" && r.ConfidenceFamily != "Observed" {
			t.Fatalf("declared family not visible at J-4 on the unconditioned run: %+v", r)
		}
	}
	// A descriptor declaring no families leaves the field absent everywhere
	// (byte-identical posture with the recorded digest lineage).
	j3, err := runDescriptor(t, writeDescriptor(t, verificationDescriptor), nil)
	if err != nil {
		t.Fatalf("family-less run: %v", err)
	}
	for _, r := range j3.Inputs.Records {
		if r.ConfidenceFamily != "" {
			t.Fatalf("family materialised without a descriptor declaration: %+v", r)
		}
	}
}

// RAT-A1-R-G1 — a descriptor loads successfully and the run completes.
func TestG1DescriptorDrivenRunCompletes(t *testing.T) {
	j, err := runDescriptor(t, writeDescriptor(t, verificationDescriptor), nil)
	if err != nil {
		t.Fatalf("descriptor-driven run: %v", err)
	}
	if j.DescriptorPosture != journal.DescriptorPostureDriven {
		t.Fatalf("posture not Descriptor-Driven: %q", j.DescriptorPosture)
	}
	if j.Descriptor == nil || j.Descriptor.DescriptorID != "EX-BRIDGE-VERIFY" {
		t.Fatalf("descriptor carriage not bound: %+v", j.Descriptor)
	}
}

// RAT-A1-R-G2 — the descriptor digest is stable: two runs of the same
// descriptor at different execution timestamps produce the same journal
// digest (the timestamp never enters any digest).
func TestG2DescriptorDigestStableAcrossTimestamps(t *testing.T) {
	path := writeDescriptor(t, verificationDescriptor)
	a, err := runDescriptor(t, path, nil)
	if err != nil {
		t.Fatalf("run a: %v", err)
	}
	b, err := runDescriptor(t, path, func(c *runConfig) {
		c.executedAt = "2026-12-07T23:59:59Z"
	})
	if err != nil {
		t.Fatalf("run b: %v", err)
	}
	if a.Digest != b.Digest {
		t.Fatalf("journal digest not deterministic under the descriptor bridge: %s vs %s", a.Digest, b.Digest)
	}
	if a.Descriptor.Digest != b.Descriptor.Digest {
		t.Fatalf("descriptor digest not stable: %s vs %s", a.Descriptor.Digest, b.Descriptor.Digest)
	}
}

// RAT-A1-R-G3 — descriptor metadata is present in the journal document.
func TestG3DescriptorMetadataPresentInJournal(t *testing.T) {
	out := filepath.Join(t.TempDir(), "journal.yaml")
	cfg := runConfig{
		journalOut: out, example: "EX-K1-HARNESS", corpusVersion: "lrv-corpus-v1",
		executedAt: "2026-12-07T00:00:00Z", descriptorPath: writeDescriptor(t, verificationDescriptor),
	}
	if err := run(cfg); err != nil {
		t.Fatalf("run: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	doc := string(data)
	for _, want := range []string{
		"Descriptor Identity: EX-BRIDGE-VERIFY",
		"Schema Version: 1",
		"Descriptor Digest:",
		"Descriptor Bridge Verification",
		"What does the declared evidence establish about the descriptor bridge?",
	} {
		if !strings.Contains(doc, want) {
			t.Fatalf("descriptor metadata %q absent from the journal document", want)
		}
	}
}

// RAT-A1-R-G4 — the descriptor drives the runtime inputs: the reasoning-goal
// question, the declared evidence corpus and the lens chain all bind from the
// descriptor, with no example-specific branch in the harness.
func TestG4DescriptorDrivesRuntimeInputs(t *testing.T) {
	j, err := runDescriptor(t, writeDescriptor(t, verificationDescriptor), nil)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if j.Goal.Aim != "What does the declared evidence establish about the descriptor bridge?" {
		t.Fatalf("reasoning goal not bound from the descriptor question: %q", j.Goal.Aim)
	}
	sawEvidence := 0
	for _, r := range j.Inputs.Records {
		if r.Role == "Descriptor-Declared Evidence" {
			sawEvidence++
			if r.Identifier != "asrt-lrv-e1" && r.Identifier != "asrt-lrv-e2" {
				t.Fatalf("unexpected descriptor-declared evidence identifier: %q", r.Identifier)
			}
		}
	}
	if sawEvidence != 2 {
		t.Fatalf("declared evidence not bound into J-4: %d records", sawEvidence)
	}
	sawLens := false
	for _, s := range j.Lens.Stages {
		if s.Lens == "lens-iv-elevate" {
			sawLens = true
		}
	}
	if !sawLens {
		t.Fatalf("descriptor lens chain not bound into J-6: %+v", j.Lens.Stages)
	}
	if j.Identity.ExampleID != "EX-BRIDGE-VERIFY" {
		t.Fatalf("example identity not bound from the descriptor: %q", j.Identity.ExampleID)
	}
}

// RAT-A1-R-G5 — the descriptor drives the replay artefacts: the replay
// transcript covers every replayable runtime stage consumed, all through the
// descriptor-driven run's own digests.
func TestG5DescriptorDrivesReplayArtefacts(t *testing.T) {
	j, err := runDescriptor(t, writeDescriptor(t, verificationDescriptor), nil)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(j.Replay) == 0 {
		t.Fatal("no replay artefacts recorded")
	}
	for _, e := range j.Replay {
		if e.Result != journal.ReplayResultReproduced && e.Result != journal.ReplayResultDiverged {
			t.Fatalf("replay result outside the closed vocabulary: %+v", e)
		}
	}
	if j.ReplayResultOf(journal.StageLensExecution) == "" {
		t.Fatal("the descriptor-declared lens chain carries no replay evidence")
	}
	if j.ReplayResultOf(journal.StageReasoningGoal) == "" {
		t.Fatal("the descriptor-bound reasoning goal carries no replay evidence")
	}
}

// RAT-A1-R-F1 — a missing required field is refused before runtime execution:
// no journal is emitted.
func TestF1MissingFieldRefusedBeforeRuntime(t *testing.T) {
	bad := strings.Replace(verificationDescriptor, "title: Descriptor Bridge Verification\n", "", 1)
	out := filepath.Join(t.TempDir(), "journal.yaml")
	cfg := runConfig{
		journalOut: out, example: "EX-K1-HARNESS", corpusVersion: "lrv-corpus-v1",
		executedAt: "2026-12-07T00:00:00Z", descriptorPath: writeDescriptor(t, bad),
	}
	err := run(cfg)
	if err == nil {
		t.Fatal("expected refusal for a descriptor missing a required field")
	}
	if !strings.Contains(err.Error(), "refused before runtime execution") {
		t.Fatalf("refusal did not occur before runtime execution: %v", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Fatal("a refused descriptor must not produce a journal")
	}
}

// RAT-A1-R-F2 — an unknown schema version is refused.
func TestF2UnknownSchemaVersionRefused(t *testing.T) {
	bad := strings.Replace(verificationDescriptor, "schema_version: 1", "schema_version: 2", 1)
	_, err := runDescriptor(t, writeDescriptor(t, bad), nil)
	if err == nil || !strings.Contains(err.Error(), "refused before runtime execution") {
		t.Fatalf("unknown schema version not refused before runtime: %v", err)
	}
}

// RAT-A1-R-F3 — an unknown capability declaration is refused.
func TestF3UnknownCapabilityRefused(t *testing.T) {
	bad := verificationDescriptor + "coverage:\n  maturity: required\n"
	if _, err := runDescriptor(t, writeDescriptor(t, bad), nil); err == nil {
		t.Fatal("unknown capability declaration not refused")
	}
}

// RAT-A1-R-F4 — a descriptor/runtime mismatch is refused: the descriptor of
// record cannot be overridden by CLI carriage.
func TestF4DescriptorRuntimeMismatchRefused(t *testing.T) {
	_, err := runDescriptor(t, writeDescriptor(t, verificationDescriptor), func(c *runConfig) {
		c.overridingFlags = []string{"-example"}
	})
	if err == nil || !strings.Contains(err.Error(), "descriptor/runtime mismatch") {
		t.Fatalf("descriptor/runtime mismatch not refused: %v", err)
	}
}

// The CLI-flag carriage remains operational for recorded-journal
// reproducibility, disclosed as the P4 interim posture.
func TestCLIFlagCarriageRemainsOperational(t *testing.T) {
	out := filepath.Join(t.TempDir(), "journal.yaml")
	cfg := runConfig{
		journalOut: out, example: "EX-K1-HARNESS", corpusVersion: "lrv-corpus-v1",
		executedAt: "2026-12-07T00:00:00Z",
	}
	if err := run(cfg); err != nil {
		t.Fatalf("CLI-flag run: %v", err)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		DescriptorPosture string          `yaml:"Descriptor Posture"`
		Descriptor        *map[string]any `yaml:"Descriptor Provenance"`
	}
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.DescriptorPosture != journal.DescriptorPostureCLIFlag {
		t.Fatalf("CLI posture not disclosed: %q", doc.DescriptorPosture)
	}
	if doc.Descriptor != nil {
		t.Fatal("CLI-flag carriage must carry no descriptor provenance")
	}
}

// The declared No-Evidence posture is refused at binding, disclosed as a
// deferred execution posture — never silently defaulted to an empty basis.
func TestNoEvidencePostureRefusedAtBinding(t *testing.T) {
	noEvidence := `id: EX-NOEV
schema_version: 1
title: No-Evidence posture
domain: philosophy
purpose: Declared No-Evidence test posture.
questions:
  - Can a belief be justified without evidence?
perspectives:
  - sceptical
evidence: none
expected:
  lineage_required: true
`
	_, err := runDescriptor(t, writeDescriptor(t, noEvidence), nil)
	if err == nil || !strings.Contains(err.Error(), "No-Evidence posture") {
		t.Fatalf("No-Evidence posture not disclosed at binding: %v", err)
	}
}

// — PERSPECTIVE-EXECUTION-01 bridge battery (RAT-PE-G1..G5, F1..F5).
//
// The bridge is execution-path selection only (commission §4): one descriptor
// of record, one independent runtime run per declared perspective, each with
// its own journal, digest and replay evidence on the shared descriptor
// digest, plus the PE-D5 comparative difference report.

// descriptorWithPerspectives derives a bridge-test descriptor from the
// verification descriptor of record, declaring the given perspectives. The
// descriptor remains the single source of truth (commission §6).
func descriptorWithPerspectives(perspectives ...string) string {
	lines := make([]string, 0, len(perspectives))
	for _, p := range perspectives {
		lines = append(lines, "  - "+p)
	}
	return strings.Replace(verificationDescriptor,
		"perspectives:\n  - observational\n",
		"perspectives:\n"+strings.Join(lines, "\n")+"\n", 1)
}

// runMultiplexed executes a multi-perspective run over a freshly written
// descriptor and returns the base journal path (from which every derived
// per-perspective path is derived) plus the run error.
func runMultiplexed(t *testing.T, descPath string, mutate func(*runConfig)) (string, error) {
	t.Helper()
	base := filepath.Join(t.TempDir(), "journal.yaml")
	cfg := runConfig{
		journalOut:       base,
		example:          "EX-K1-HARNESS",
		corpusVersion:    "lrv-corpus-v1",
		executedAt:       "2026-12-07T00:00:00Z",
		descriptorPath:   descPath,
		multiPerspective: true,
	}
	if mutate != nil {
		mutate(&cfg)
	}
	return base, run(cfg)
}

// readVerifiedJournal reads a written journal from disk and verifies it.
func readVerifiedJournal(t *testing.T, path string) *journal.Journal {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("journal not written at %s: %v", path, err)
	}
	j, err := journal.Verify(data)
	if err != nil {
		t.Fatalf("journal at %s does not verify: %v", path, err)
	}
	return j
}

// readPerspectivesReport reads and decodes the PE-D5 report.
func readPerspectivesReport(t *testing.T, path string) *perspectiveReport {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("comparative report not written at %s: %v", path, err)
	}
	var report perspectiveReport
	if err := yaml.Unmarshal(data, &report); err != nil {
		t.Fatalf("comparative report at %s does not decode: %v", path, err)
	}
	return &report
}

// RAT-PE-G1 — one descriptor, two perspectives: the multiplexed run completes,
// writes two independent verified journals plus the comparative report.
func TestPE_G1_TwoPerspectiveMultiplexCompletes(t *testing.T) {
	base, err := runMultiplexed(t, writeDescriptor(t, descriptorWithPerspectives("observational", "historical")), nil)
	if err != nil {
		t.Fatalf("two-perspective multiplexed run refused: %v", err)
	}
	for _, p := range []string{"observational", "historical"} {
		readVerifiedJournal(t, derivePerspectivePath(base, p))
	}
	if _, err := os.Stat(base); err == nil {
		t.Fatal("multiplexed run wrote the base journal path — the base path is never written in multi mode")
	}
	report := readPerspectivesReport(t, derivePerspectivesReportPath(base))
	if report.Schema != perspectiveReportSchema {
		t.Fatalf("report schema = %q, want %q", report.Schema, perspectiveReportSchema)
	}
	if len(report.PerspectiveExecutions) != 2 {
		t.Fatalf("report records %d perspective executions, want 2", len(report.PerspectiveExecutions))
	}
	if len(report.ComparativeOutcomes) != 5 {
		t.Fatalf("report records %d comparative outcomes, want 5", len(report.ComparativeOutcomes))
	}
}

// RAT-PE-G2 — one descriptor, three perspectives.
func TestPE_G2_ThreePerspectiveMultiplexCompletes(t *testing.T) {
	perspectives := []string{"observational", "historical", "scientific"}
	base, err := runMultiplexed(t, writeDescriptor(t, descriptorWithPerspectives(perspectives...)), nil)
	if err != nil {
		t.Fatalf("three-perspective multiplexed run refused: %v", err)
	}
	for _, p := range perspectives {
		readVerifiedJournal(t, derivePerspectivePath(base, p))
	}
	report := readPerspectivesReport(t, derivePerspectivesReportPath(base))
	if len(report.PerspectiveExecutions) != 3 {
		t.Fatalf("report records %d perspective executions, want 3", len(report.PerspectiveExecutions))
	}
	if len(report.DeclaredPerspectives) != 3 {
		t.Fatalf("report records %d declared perspectives, want 3", len(report.DeclaredPerspectives))
	}
}

// RAT-PE-G3 — independent journal generation: per-perspective journals are
// distinct artefacts with distinct digests, and the shared descriptor digest
// is preserved across all of them (commission §7).
func TestPE_G3_PerPerspectiveJournalsIndependent(t *testing.T) {
	perspectives := []string{"observational", "historical", "scientific"}
	base, err := runMultiplexed(t, writeDescriptor(t, descriptorWithPerspectives(perspectives...)), nil)
	if err != nil {
		t.Fatalf("three-perspective multiplexed run refused: %v", err)
	}
	digests := make(map[string]string, len(perspectives))
	var descDigest string
	for _, p := range perspectives {
		path := derivePerspectivePath(base, p)
		if path == base {
			t.Fatalf("derived journal path for %s collapsed onto the base path", p)
		}
		j := readVerifiedJournal(t, path)
		if _, seen := digests[j.Digest]; seen {
			t.Fatalf("perspective %s journal digest %s collides with another perspective's journal digest", p, j.Digest)
		}
		digests[p] = j.Digest
		dd := j.Descriptor.Digest
		if dd == "" {
			t.Fatalf("perspective %s journal carries no descriptor digest — the shared descriptor digest is mandatory carriage", p)
		}
		if descDigest == "" {
			descDigest = dd
		} else if dd != descDigest {
			t.Fatalf("perspective %s journal descriptor digest %s differs from the shared descriptor digest %s", p, dd, descDigest)
		}
	}
}

// RAT-PE-G4 — independent replay generation: every per-perspective journal
// carries its own replay transcript (commission §7).
func TestPE_G4_PerPerspectiveReplayIndependent(t *testing.T) {
	base, err := runMultiplexed(t, writeDescriptor(t, descriptorWithPerspectives("observational", "historical")), nil)
	if err != nil {
		t.Fatalf("two-perspective multiplexed run refused: %v", err)
	}
	for _, p := range []string{"observational", "historical"} {
		j := readVerifiedJournal(t, derivePerspectivePath(base, p))
		if len(j.Replay) == 0 {
			t.Fatalf("perspective %s journal carries no replay transcript", p)
		}
		for _, r := range j.Replay {
			if r.Result != journal.ReplayResultReproduced {
				t.Fatalf("perspective %s replay entry %s: result %s, want %s", p, r.Stage, r.Result, journal.ReplayResultReproduced)
			}
		}
	}
}

// RAT-PE-G5 — difference report generation: the report is derived from
// recorded digests only, perspective identity is preserved per execution, and
// the Contradictory verdict never appears (it is reserved — disclosed
// limitation, never fabricated from count-only data).
func TestPE_G5_DifferenceReportDerivedFromDigests(t *testing.T) {
	base, err := runMultiplexed(t, writeDescriptor(t, descriptorWithPerspectives("observational", "historical", "scientific")), nil)
	if err != nil {
		t.Fatalf("three-perspective multiplexed run refused: %v", err)
	}
	report := readPerspectivesReport(t, derivePerspectivesReportPath(base))
	if report.DescriptorDigest == "" || !report.SharedDescriptorDigest {
		t.Fatal("report does not carry the shared descriptor digest of record")
	}
	for _, e := range report.PerspectiveExecutions {
		if e.JournalDigest == "" || e.PerspectiveDigest == "" || e.UnderstandingResultDigest == "" ||
			e.ProposalEstateDigest == "" || e.CandidateEstateDigest == "" || e.GovernanceIntakeDigest == "" {
			t.Fatalf("perspective execution %s carries an unrecorded digest", e.DeclaredPerspective)
		}
		if !strings.Contains(strings.ToLower(e.PerspectiveRecord), strings.ToLower(e.DeclaredPerspective)) {
			t.Fatalf("perspective execution %s executed record %s — declared identity not preserved", e.DeclaredPerspective, e.PerspectiveRecord)
		}
	}
	for _, c := range report.ComparativeOutcomes {
		switch c.Verdict {
		case verdictIdentical, verdictDifferent, verdictContradictory:
		default:
			t.Fatalf("comparative outcome %s carries unrecorded verdict %q", c.ComparedEstate, c.Verdict)
		}
		if c.Verdict == verdictContradictory {
			t.Fatalf("comparative outcome %s derived the reserved Contradictory verdict — it requires a recorded contradiction surface and is never fabricated from count-only data", c.ComparedEstate)
		}
		if c.Verdict == verdictIdentical && c.ComparedEstate == "Perspective Execution" {
			t.Fatal("Perspective Execution compared Identical — perspective identity provably propagates through the executed perspective digest")
		}
	}
}

// RAT-PE-F1 — perspective identity lost: a declaration that collapses
// perspective identities is refused before any runtime execution, and no
// journal artefact is written.
func TestPE_F1_DuplicateDeclaredPerspectiveRefused(t *testing.T) {
	base, err := runMultiplexed(t, writeDescriptor(t, descriptorWithPerspectives("observational", "observational")), nil)
	if err == nil || !strings.Contains(err.Error(), "collides with a previously declared perspective") {
		t.Fatalf("duplicate declared perspective not refused (RAT-PE-F1): %v", err)
	}
	if _, statErr := os.Stat(derivePerspectivePath(base, "observational")); statErr == nil {
		t.Fatal("refused run wrote a per-perspective journal — refusal must precede runtime execution")
	}
	if _, statErr := os.Stat(derivePerspectivesReportPath(base)); statErr == nil {
		t.Fatal("refused run wrote a comparative report")
	}
}

// RAT-PE-F1 (identity-lost half) — an executed perspective record whose
// identity does not carry the declared perspective name is refused at report
// build; identity is never reconciled silently.
func TestPE_F1_IdentityLostRefusedAtReport(t *testing.T) {
	descPath := writeDescriptor(t, descriptorWithPerspectives("observational"))
	desc, _, err := descriptor.LoadValidated(descPath)
	if err != nil {
		t.Fatalf("descriptor of record failed to load: %v", err)
	}
	j := craftedJournal("fa-perspective-lrv-unrelated")
	_, err = buildPerspectivesReport(desc, "digest-of-record", "EX-K1-HARNESS",
		[]perspectiveExecution{{DeclaredPerspective: "observational", PerspectiveRecord: j.Perspective.PerspectiveID, Journal: j}})
	if err == nil || !strings.Contains(err.Error(), "does not carry the declared perspective name") {
		t.Fatalf("lost perspective identity not refused (RAT-PE-F1): %v", err)
	}
}

// RAT-PE-F2 — journal collapse: a derived per-perspective journal path that
// already exists is refused (write-once evidence discipline, A1-O2), as is a
// pre-existing comparative report path.
func TestPE_F2_PreExistingDerivedPathRefused(t *testing.T) {
	perspectives := []string{"observational", "historical"}
	_, err := runMultiplexed(t, writeDescriptor(t, descriptorWithPerspectives(perspectives...)), func(c *runConfig) {
		first := derivePerspectivePath(c.journalOut, perspectives[0])
		if err := os.WriteFile(first, []byte("pre-existing recorded evidence\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("pre-existing derived journal path not refused (RAT-PE-F2): %v", err)
	}
	_, err = runMultiplexed(t, writeDescriptor(t, descriptorWithPerspectives(perspectives...)), func(c *runConfig) {
		report := derivePerspectivesReportPath(c.journalOut)
		if err := os.WriteFile(report, []byte("pre-existing recorded evidence\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("pre-existing comparative report path not refused (RAT-PE-F2): %v", err)
	}
}

// craftedJournal builds a minimal journal carrying every compared digest, a
// given perspective-record identity, replay evidence and the governance
// boundary — the baseline against which the report guards refuse.
func craftedJournal(perspectiveID string) *journal.Journal {
	j := &journal.Journal{
		Digest: "journal-digest",
		Perspective: journal.Perspective{
			PerspectiveID:      perspectiveID,
			PerspectiveVersion: "1",
			ExecutionDigest:    "perspective-digest",
		},
		Result:     journal.Result{ResultDigest: "result-digest"},
		Proposals:  journal.Proposals{Digest: "proposal-digest"},
		Candidates: journal.Candidates{Digest: "candidate-digest"},
		Governance: journal.Governance{Digest: "governance-digest", Boundary: "recorded"},
		Replay:     []journal.ReplayEntry{{Stage: "perspective", OriginalDigest: "a", ReplayDigest: "a", Result: journal.ReplayResultReproduced}},
	}
	return j
}

// RAT-PE-F3 — replay collapse: a perspective execution without a replay
// transcript is refused; per-perspective replay evidence is never merged,
// dropped or narrated into existence.
func TestPE_F3_MissingReplayTranscriptRefused(t *testing.T) {
	desc, _, err := descriptor.LoadValidated(writeDescriptor(t, descriptorWithPerspectives("observational")))
	if err != nil {
		t.Fatalf("descriptor of record failed to load: %v", err)
	}
	j := craftedJournal("fa-perspective-lrv-observational")
	j.Replay = nil
	_, err = buildPerspectivesReport(desc, "digest-of-record", "EX-K1-HARNESS",
		[]perspectiveExecution{{DeclaredPerspective: "observational", PerspectiveRecord: j.Perspective.PerspectiveID, Journal: j}})
	if err == nil || !strings.Contains(err.Error(), "carries no replay transcript") {
		t.Fatalf("missing replay transcript not refused (RAT-PE-F3): %v", err)
	}
}

// RAT-PE-F4 — fabricated divergence: an unrecorded compared digest is
// refused; verdicts derive from recorded digests only.
func TestPE_F4_UnrecordedDigestRefused(t *testing.T) {
	desc, _, err := descriptor.LoadValidated(writeDescriptor(t, descriptorWithPerspectives("observational")))
	if err != nil {
		t.Fatalf("descriptor of record failed to load: %v", err)
	}
	j := craftedJournal("fa-perspective-lrv-observational")
	j.Result.ResultDigest = ""
	_, err = buildPerspectivesReport(desc, "digest-of-record", "EX-K1-HARNESS",
		[]perspectiveExecution{{DeclaredPerspective: "observational", PerspectiveRecord: j.Perspective.PerspectiveID, Journal: j}})
	if err == nil || !strings.Contains(err.Error(), "unrecorded compared digest") {
		t.Fatalf("unrecorded compared digest not refused (RAT-PE-F4): %v", err)
	}
}

// RAT-PE-F5 — governance bypass: a perspective execution without the RS-15
// governance handoff is refused; no perspective collapses governance.
func TestPE_F5_MissingGovernanceBoundaryRefused(t *testing.T) {
	desc, _, err := descriptor.LoadValidated(writeDescriptor(t, descriptorWithPerspectives("observational")))
	if err != nil {
		t.Fatalf("descriptor of record failed to load: %v", err)
	}
	j := craftedJournal("fa-perspective-lrv-observational")
	j.Governance.Boundary = ""
	_, err = buildPerspectivesReport(desc, "digest-of-record", "EX-K1-HARNESS",
		[]perspectiveExecution{{DeclaredPerspective: "observational", PerspectiveRecord: j.Perspective.PerspectiveID, Journal: j}})
	if err == nil || !strings.Contains(err.Error(), "carries no governance boundary") {
		t.Fatalf("missing governance boundary not refused (RAT-PE-F5): %v", err)
	}
}

// RAT-A1-R-F3 posture (provider surface) — an unknown provider selection is
// refused, never silently defaulted to the echo provider of record.
func TestProviderSelectionUnknownRefused(t *testing.T) {
	_, err := runDescriptor(t, writeDescriptor(t, verificationDescriptor), func(c *runConfig) {
		c.provider = "whisper"
	})
	if err == nil || !strings.Contains(err.Error(), "not a declared provider") {
		t.Fatalf("unknown provider selection not refused: %v", err)
	}
}

// ADDENDUM-05 surface — the live transport requires a descriptor of record:
// its declared quotations are bound from descriptor evidence, so a
// descriptor-less live run has no declared input source and is refused before
// any runtime stage (AC-A1-R-8 posture).
func TestLLMProviderRequiresDescriptor(t *testing.T) {
	out := filepath.Join(t.TempDir(), "journal.yaml")
	err := run(runConfig{
		journalOut: out, example: "EX-K1-HARNESS", corpusVersion: "lrv-corpus-v1",
		executedAt: "2026-12-07T00:00:00Z", provider: "llm",
	})
	if err == nil || !strings.Contains(err.Error(), "requires a descriptor of record") {
		t.Fatalf("descriptor-less live run not refused: %v", err)
	}
	if _, statErr := os.Stat(out); statErr == nil {
		t.Fatalf("a refused run produced a journal — fail-closed violated")
	}
}

// A1-O2 — the live transport's capture directory is write-once: a run whose
// derived capture directory already exists is refused before any runtime
// stage, never overwritten.
func TestLLMCaptureDirWriteOnceRefused(t *testing.T) {
	out := filepath.Join(t.TempDir(), "journal.yaml")
	if err := os.MkdirAll(strings.TrimSuffix(out, filepath.Ext(out))+"-llm-captures", 0o755); err != nil {
		t.Fatal(err)
	}
	err := run(runConfig{
		journalOut: out, example: "EX-K1-HARNESS", corpusVersion: "lrv-corpus-v1",
		executedAt: "2026-12-07T00:00:00Z", descriptorPath: writeDescriptor(t, verificationDescriptor),
		provider: "llm",
		// The live endpoint is declared explicitly (F18-1 R-1: the endpoint
		// is required and fails closed when absent) so the test exercises
		// the A1-O2 write-once capture refusal, not endpoint resolution.
		llmTransport: llmTransportConfig{endpoint: "http://127.0.0.1:1"},
	})
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("pre-existing capture directory not refused (A1-O2): %v", err)
	}
}
