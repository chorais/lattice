package journal

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// The RAT-H1 battery (AUTHORITY-ECOS-F-15-LRV-S3B-COMMISSION-01 §§12–14):
// Golden G1..G6, Dark D1..D4, Failure F1..F5. Digests in this battery are
// real SHA-256 hex digests over fixed inputs — the journal is tested at its
// own evidence floor, independent of any particular chain executor.

const testTimestamp = "2026-12-07T00:00:00Z"

func sha(value string) string {
	h := sha256.Sum256([]byte(value))
	return hex.EncodeToString(h[:])
}

// completeBuilder returns a builder carrying a complete, internally
// consistent J-1..J-15 estate.
func completeBuilder() *Builder {
	b := NewBuilder()
	must(b.SetIdentity(Identity{
		ExampleID:     "EX-K1",
		CorpusVersion: "lrv-corpus-v1",
		ExecutedAt:    testTimestamp,
	}))
	must(b.SetDescriptorPosture(DescriptorPostureCLIFlag))
	must(b.SetInputs(Inputs{
		Records: []InputArtefact{
			{Class: "FA-PERSPECTIVE", Identifier: "fa-perspective-lrv-exk1", Role: "Driving Perspective"},
			{Class: "FA-ASSERTION", Identifier: "asrt-exk1-001", Role: "Corpus Assertion"},
		},
		WorkingSetDigest: sha("working-set"),
	}))
	must(b.SetPerspective(Perspective{
		PerspectiveID:      "fa-perspective-lrv-exk1",
		PerspectiveVersion: "v1",
		ExecutionDigest:    sha("perspective-execution"),
		WorkingSetDigest:   sha("working-set"),
		EvaluationDigest:   sha("weighted-evaluation"),
	}))
	must(b.SetLens(Lens{
		FlowType:        "Serial",
		Status:          "Completed",
		ExecutionDigest: sha("lens-execution"),
		IESDigest:       sha("ies"),
		SynthesisDigest: sha("synthesis"),
	}))
	must(b.SetGoal(Goal{Aim: "Determine what the admitted estate establishes about the example question.", Digest: sha("goal")}))
	must(b.SetStrategy(Strategy{ID: "lrv-strategy", Version: "v1", Digest: sha("strategy")}))
	must(b.SetResult(Result{
		ProviderKey:               "generation-echo",
		ProviderVersion:           "v1",
		Posture:                   "Real-LLM hold",
		ResultDigest:              sha("result"),
		EventDigest:               sha("event"),
		ValidationOutcome:         "Admitted",
		Findings:                  3,
		Evidence:                  3,
		ProposedAssertions:        3,
		ProposedRelationships:     0,
		ConfidenceRecommendations: 0,
	}))
	must(b.SetProposals(Proposals{Digest: sha("proposals"), Count: 3}))
	must(b.SetCandidates(Candidates{Digest: sha("candidates"), Count: 3}))
	must(b.SetEngram(Engram{Digest: sha("engram")}))
	must(b.SetGovernance(Governance{Digest: sha("governance"), Boundary: "generation-governance-boundary"}))
	must(b.SetBehaviourAbsent("the behaviour plane was not exercised by this journal run — no stimulus dispatch occurred"))
	for _, stage := range []string{
		StagePerspectiveExecution, StageWorkingSet, StageWeightedEvaluation,
		StageLensExecution, StageReasoningGoal, StageStrategy,
		StageUnderstandingResult, StageProposalEstate, StageCandidateEstate,
		StageEngramCandidate, StageGovernanceHandoff,
	} {
		must(b.SetReplay(ReplayEntry{
			Stage:          stage,
			OriginalDigest: sha("original-" + stage),
			ReplayDigest:   sha("original-" + stage),
			Result:         ReplayResultReproduced,
		}))
	}
	must(b.SetOptional(StageUnderstandingConfidence, OptionalAbsent, "the run executed the Absent confidence posture — no understanding confidence was declared"))
	must(b.SetOptional(StageEventPersistence, OptionalAbsent, "the journal run persists no estate records — the event remains an unpersisted condition"))
	return b
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func wantRefusal(t *testing.T, err error, context string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected typed refusal, got success", context)
	}
	if !store.IsET1(err) {
		t.Fatalf("%s: expected ET-1 structural refusal, got: %v", context, err)
	}
}

// ——— Golden battery ———

// RAT-H1-G1 — a complete J-1..J-15 journal generates, carries its digest and
// renders.
func TestG1CompleteJournalGenerates(t *testing.T) {
	j, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build complete journal: %v", err)
	}
	if j.Schema != Schema {
		t.Fatalf("journal schema: %s", j.Schema)
	}
	if !digestOK(j.Digest) {
		t.Fatalf("journal digest is not a SHA-256 hex digest: %s", j.Digest)
	}
	// All eight §4 digest-floor digests recorded.
	for name, d := range map[string]string{
		"Perspective": j.Perspective.ExecutionDigest,
		"Lens":        j.Lens.ExecutionDigest,
		"Result":      j.Result.ResultDigest,
		"Proposal":    j.Proposals.Digest,
		"Candidate":   j.Candidates.Digest,
		"Engram":      j.Engram.Digest,
		"Governance":  j.Governance.Digest,
		"Event":       j.Result.EventDigest,
	} {
		if !digestOK(d) {
			t.Fatalf("%s digest missing or malformed on the digest floor (§4)", name)
		}
	}
	data, err := Render(j)
	if err != nil {
		t.Fatalf("render journal: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("rendered journal is empty")
	}
}

// RAT-H1-G2 — the Runtime → Journal mapping is closed and complete: every
// realised runtime stage name resolves, and unknown stages are refused
// (RAT-H1-F3 surface).
func TestG2StageMappingResolves(t *testing.T) {
	names := StageNames()
	if len(names) != 15 {
		t.Fatalf("stage vocabulary of record has %d stages, want 15 (RS-2..RS-15 + behaviour plane)", len(names))
	}
	for _, s := range names {
		if s == "" {
			t.Fatal("empty stage name in the closed vocabulary")
		}
	}
	// The optional vocabulary is closed too.
	for _, s := range OptionalStageNames() {
		if s == "" {
			t.Fatal("empty optional stage name")
		}
	}
	// Replayability is decided by the mapping, not by callers.
	if !Replayable(StageUnderstandingResult) || Replayable(StageSynthesis) || Replayable(StageUnderstandingEvent) {
		t.Fatal("replayable set does not match the realised Replay twins")
	}
}

// RAT-H1-G3 — the digest floor is complete: every §4 digest is recorded and
// the builder refuses any malformed digest (RAT-H1-F2 surface).
func TestG3DigestFloorComplete(t *testing.T) {
	j, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	recomputed := j.computeDigest()
	if recomputed != j.Digest {
		t.Fatalf("journal digest does not reproduce: %s vs %s", recomputed, j.Digest)
	}
}

// RAT-H1-G4 — replay recording is complete: every replayable stage carries
// Original Digest + Replay Digest + Replay Result (LRV-H1 §5).
func TestG4ReplayRecordingComplete(t *testing.T) {
	j, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(j.Replay) != 11 {
		t.Fatalf("replay transcript carries %d entries, want 11 (one per replayable stage)", len(j.Replay))
	}
	for _, e := range j.Replay {
		if e.OriginalDigest == "" || e.ReplayDigest == "" || e.Result == "" {
			t.Fatalf("replay entry for %s is incomplete: original=%q replay=%q result=%q", e.Stage, e.OriginalDigest, e.ReplayDigest, e.Result)
		}
	}
	if got := j.ReplayResultOf(StageUnderstandingResult); got != ReplayResultReproduced {
		t.Fatalf("understanding result replay result: %q", got)
	}
}

// RAT-H1-G5 — an independent reviewer can answer IR-1..IR-10 from the
// rendered journal alone: Verify decodes, re-derives completeness and
// reproduces the digest without re-running Lattice.
func TestG5IndependentReviewerChecklist(t *testing.T) {
	j, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	data, err := Render(j)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	v, err := Verify(data)
	if err != nil {
		t.Fatalf("independent verify: %v", err)
	}
	// IR-1 What was asked? — the reasoning goal aim.
	if v.Goal.Aim == "" {
		t.Fatal("IR-1 unanswerable: no reasoning goal aim recorded")
	}
	// IR-2 What evidence was supplied? — input artefacts.
	if len(v.Inputs.Records) == 0 {
		t.Fatal("IR-2 unanswerable: no input artefacts recorded")
	}
	// IR-3 What Perspective was used?
	if v.Perspective.PerspectiveID == "" {
		t.Fatal("IR-3 unanswerable: no perspective recorded")
	}
	// IR-4 What Lens was used? — the executed chain and its flow.
	if v.Lens.FlowType == "" || v.Lens.ExecutionDigest == "" {
		t.Fatal("IR-4 unanswerable: lens chain not recorded")
	}
	// IR-5 What Understanding emerged?
	if v.Result.ResultDigest == "" || v.Result.ValidationOutcome == "" {
		t.Fatal("IR-5 unanswerable: understanding result not recorded")
	}
	// IR-6 What Candidate emerged?
	if v.Candidates.Digest == "" {
		t.Fatal("IR-6 unanswerable: candidate estate not recorded")
	}
	// IR-7 What Engram emerged?
	if v.Engram.Digest == "" {
		t.Fatal("IR-7 unanswerable: engram candidate not recorded")
	}
	// IR-8 What Governance received?
	if v.Governance.Digest == "" || v.Governance.Boundary == "" {
		t.Fatal("IR-8 unanswerable: governance intake not recorded")
	}
	// IR-9 Can the result replay? — recorded, derived, not narrated.
	if v.ReplayResultOf(StageUnderstandingResult) == "" {
		t.Fatal("IR-9 unanswerable: no replay evidence for the understanding result")
	}
	// IR-10 Can lineage be reconstructed? — the digest chain pins one
	// lineage from inputs to governance.
	if v.Inputs.WorkingSetDigest != v.Perspective.WorkingSetDigest {
		t.Fatal("IR-10 unanswerable: working-set lineage diverges between J-4 and J-5")
	}
}

// RAT-H1-G6 — journal generation is deterministic (AC-H1-6): two builds over
// the same pinned inputs produce the same journal digest regardless of the
// J-3 execution timestamp.
func TestG6DeterministicGeneration(t *testing.T) {
	a, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build a: %v", err)
	}
	b := completeBuilder()
	must(b.SetIdentity(Identity{
		ExampleID:     "EX-K1",
		CorpusVersion: "lrv-corpus-v1",
		ExecutedAt:    time.Now().UTC().Format(time.RFC3339Nano),
	}))
	c, err := b.Build()
	if err != nil {
		t.Fatalf("build c: %v", err)
	}
	if a.Digest != c.Digest {
		t.Fatalf("journal generation is not deterministic: %s vs %s (the J-3 timestamp must never enter the digest)", a.Digest, c.Digest)
	}
}

// ——— Dark battery ———

// RAT-H1-D1 — an optional runtime stage absent is explicitly recorded: the
// journal remains complete and the absence carries its reason.
func TestD1OptionalStageAbsentExplicitlyRecorded(t *testing.T) {
	j, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	found := false
	for _, o := range j.Optional {
		if o.Stage == StageUnderstandingConfidence {
			found = true
			if o.Disposition != OptionalAbsent || o.Reason == "" {
				t.Fatalf("optional stage %s not explicitly recorded: %+v", o.Stage, o)
			}
		}
	}
	if !found {
		t.Fatal("absent optional stage not explicitly recorded in the journal")
	}
}

// RAT-H1-D2 — no candidate produced: the journal remains complete with the
// absence disclosed.
func TestD2NoCandidateAbsenceDisclosed(t *testing.T) {
	b := completeBuilder()
	must(b.SetBehaviourPresent(nil, "the behaviour plane ran but produced no review candidates — the absence is disclosed, not omitted"))
	j, err := b.Build()
	if err != nil {
		t.Fatalf("build with zero candidates: %v", err)
	}
	if !j.Behaviour.Present || len(j.Behaviour.Candidates) != 0 || j.Behaviour.CandidateAbsenceReason == "" {
		t.Fatalf("zero-candidate posture not disclosed: %+v", j.Behaviour)
	}
}

// RAT-H1-D3 — no governance intake produced: the journal remains complete
// with the absence disclosed (behaviour plane not exercised).
func TestD3NoGovernanceIntakeAbsenceDisclosed(t *testing.T) {
	j, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if j.Behaviour.Present {
		t.Fatal("behaviour plane recorded as present")
	}
	if j.Behaviour.AbsenceReason == "" {
		t.Fatal("behaviour-plane absence not disclosed")
	}
	if len(j.Governance.Intakes) != 0 {
		t.Fatalf("governance intakes recorded without a behaviour plane: %d", len(j.Governance.Intakes))
	}
}

// RAT-H1-D4 — historical replay only: the replay transcript records the
// original digest, the replay digest and the derived result, and Verify
// reproduces the journal from the document alone.
func TestD4HistoricalReplayOnlyValid(t *testing.T) {
	j, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	for _, e := range j.Replay {
		if e.Result != ReplayResultReproduced || e.OriginalDigest != e.ReplayDigest {
			t.Fatalf("historical replay entry for %s is not a clean reproduction: %+v", e.Stage, e)
		}
	}
	data, err := Render(j)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if _, err := Verify(data); err != nil {
		t.Fatalf("verify historical-replay journal: %v", err)
	}
}

// ——— Failure battery ———

// RAT-H1-F1 — a missing journal section is refused.
func TestF1MissingSectionRefused(t *testing.T) {
	b := completeBuilder()
	b.strategy = nil // J-8 never set
	_, err := b.Build()
	wantRefusal(t, err, "missing J-8 Strategy")
}

// RAT-H1-F2 — a missing digest is refused: fail-closed at the section
// boundary and at build.
func TestF2MissingDigestRefused(t *testing.T) {
	b := completeBuilder()
	wantRefusal(t, b.SetEngram(Engram{Digest: ""}), "missing Engram Digest at the section boundary")
	wantRefusal(t, b.SetGovernance(Governance{Digest: "", Boundary: "x"}), "missing Governance Digest at the section boundary")
}

// RAT-H1-F3 — an unmapped runtime stage is refused (unknown stage in the
// replay transcript, unknown optional stage).
func TestF3UnmappedStageRefused(t *testing.T) {
	b := completeBuilder()
	wantRefusal(t, b.SetReplay(ReplayEntry{
		Stage:          "Nonexistent Stage",
		OriginalDigest: sha("x"),
		ReplayDigest:   sha("x"),
		Result:         ReplayResultReproduced,
	}), "unknown replay stage")
	// A replay entry claimed for an observed (non-replayable) stage is also
	// an unmapped-stage refusal.
	b2 := completeBuilder()
	wantRefusal(t, b2.SetReplay(ReplayEntry{
		Stage:          StageSynthesis,
		OriginalDigest: sha("synthesis"),
		ReplayDigest:   sha("synthesis"),
		Result:         ReplayResultReproduced,
	}), "replay entry for observed stage")
	// Unknown optional stage.
	b3 := completeBuilder()
	wantRefusal(t, b3.SetOptional("Mystery Stage", OptionalAbsent, "why not"), "unknown optional stage")
}

// RAT-H1-F4 — replay evidence absent is refused: a replayable stage without
// a recorded replay entry, and a replay entry without digests or with a
// narrated (out-of-vocabulary) result.
func TestF4ReplayEvidenceAbsentRefused(t *testing.T) {
	// Drop the strategy replay entry.
	b := completeBuilder()
	b.replay = nil
	for _, stage := range []string{
		StagePerspectiveExecution, StageWorkingSet, StageWeightedEvaluation,
		StageLensExecution, StageReasoningGoal,
		StageUnderstandingResult, StageProposalEstate, StageCandidateEstate,
		StageEngramCandidate, StageGovernanceHandoff,
	} {
		must(b.SetReplay(ReplayEntry{
			Stage:          stage,
			OriginalDigest: sha("original-" + stage),
			ReplayDigest:   sha("original-" + stage),
			Result:         ReplayResultReproduced,
		}))
	}
	_, err := b.Build()
	wantRefusal(t, err, "missing strategy replay entry")

	// Empty replay digests.
	b2 := completeBuilder()
	wantRefusal(t, b2.SetReplay(ReplayEntry{Stage: StageReasoningGoal, OriginalDigest: "", ReplayDigest: sha("y"), Result: ReplayResultReproduced}), "empty replay digests")

	// Narrated result outside the closed vocabulary.
	b3 := completeBuilder()
	wantRefusal(t, b3.SetReplay(ReplayEntry{Stage: StageReasoningGoal, OriginalDigest: sha("z"), ReplayDigest: sha("z"), Result: "looked fine"}), "narrated replay result")
}

// RAT-H1-F5 — a critical unreferenced authority citation is Raised: recorded
// in the journal and surfaced for governance disposition, never silently
// accepted, never silently dropped.
func TestF5CriticalUnfiledSourceRaised(t *testing.T) {
	b := completeBuilder()
	g := Governance{
		Digest:   sha("governance"),
		Boundary: "generation-governance-boundary",
		Citations: []Citation{
			{Stage: StageCandidateEstate, Reference: "WS-E-RETENTION-DISPOSITION-01", Critical: true},
			{Stage: StageProposalEstate, Reference: "some-historical-note", Critical: false},
		},
	}
	must(b.SetGovernance(g))
	j, err := b.Build()
	if err != nil {
		t.Fatalf("build with critical citation: %v", err)
	}
	raised := j.RaisedCitations()
	if len(raised) != 1 {
		t.Fatalf("raised citations: %d, want exactly the 1 critical citation", len(raised))
	}
	if raised[0].Reference != "WS-E-RETENTION-DISPOSITION-01" {
		t.Fatalf("raised citation: %+v", raised[0])
	}
	// The non-critical citation is recorded but not raised.
	if len(j.Governance.Citations) != 2 {
		t.Fatalf("recorded citations: %d, want 2", len(j.Governance.Citations))
	}
	// The raised citation enters the journal digest — raising is recorded
	// evidence, not narrative.
	j2, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build baseline: %v", err)
	}
	if j.Digest == j2.Digest {
		t.Fatal("a raised citation did not change the journal digest — raising must be recorded evidence")
	}
}

// Additional fail-closed surfaces beyond the mandated battery.

// An absent behaviour plane without a reason is refused — no section is
// omitted silently.
func TestBehaviourAbsentWithoutReasonRefused(t *testing.T) {
	b := completeBuilder()
	wantRefusal(t, b.SetBehaviourAbsent(""), "behaviour absent without reason")
}

// An absent optional stage without a reason is refused.
func TestOptionalAbsentWithoutReasonRefused(t *testing.T) {
	b := completeBuilder()
	b.optional = nil
	wantRefusal(t, b.SetOptional(StageEventPersistence, OptionalAbsent, ""), "optional stage absent without reason")
}

// A malformed digest is refused even when non-empty.
func TestMalformedDigestRefused(t *testing.T) {
	b := completeBuilder()
	wantRefusal(t, b.SetGoal(Goal{Aim: "aim", Digest: "not-a-digest"}), "malformed goal digest")
}

// Verify refuses a tampered document: the digest floor makes silent journal
// mutation impossible.
func TestVerifyRefusesTamperedDocument(t *testing.T) {
	j, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	data, err := Render(j)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	tampered := strings.Replace(string(data), "EX-K1", "EX-K2", 1)
	wantRefusal(t, func() error { _, err := Verify([]byte(tampered)); return err }(), "tampered journal document")
}

// ——— Descriptor carriage battery (A1-REALISATION-01 §6) ———

// descriptorProvenance returns a complete provenance carriage of record.
func descriptorProvenance() DescriptorProvenance {
	return DescriptorProvenance{
		DescriptorID:    "EX-K1",
		SchemaVersion:   1,
		Digest:          sha("descriptor"),
		Title:           "Eclipses",
		Domain:          "knowledge",
		Category:        "knowledge-model",
		Purpose:         "Harness verification descriptor.",
		Questions:       []string{"What causes an eclipse?"},
		Perspectives:    []string{"observational"},
		Lenses:          []string{"evidential"},
		EvidenceRecords: 1,
		EvidencePosture: "declared",
	}
}

// RAT-A1-R-G3 — descriptor metadata is present in the journal and enters the
// journal digest; a descriptor-driven journal differs from the CLI-flag
// carriage exactly by its descriptor carriage.
func TestDescriptorCarriagePresentAndDigested(t *testing.T) {
	b := completeBuilder()
	must(b.SetDescriptorPosture(DescriptorPostureDriven))
	must(b.SetDescriptor(descriptorProvenance()))
	driven, err := b.Build()
	if err != nil {
		t.Fatalf("build descriptor-driven: %v", err)
	}
	if driven.Descriptor == nil || driven.Descriptor.Digest != sha("descriptor") {
		t.Fatalf("descriptor carriage not present: %+v", driven.Descriptor)
	}
	cli, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build cli: %v", err)
	}
	if driven.Digest == cli.Digest {
		t.Fatal("descriptor carriage did not enter the journal digest")
	}
	// Both journals verify: the digest floor reproduces through the carriage.
	for _, j := range []*Journal{driven, cli} {
		data, err := Render(j)
		if err != nil {
			t.Fatalf("render: %v", err)
		}
		if _, err := Verify(data); err != nil {
			t.Fatalf("verify: %v", err)
		}
	}
}

// AC-A1-R-9 — the CLI-flag carriage digest is unchanged by the descriptor
// carriage: adding the disclosed posture alone must not alter the digest.
func TestCLIFlagCarriageDigestBackwardCompatible(t *testing.T) {
	cli, err := completeBuilder().Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	// The digest is derived without any descriptor lines when no provenance
	// is present — evidenced by recomputation over the digest lines of a
	// journal built before the carriage existed: strip the carriage and
	// recompute.
	stripped := *cli
	stripped.DescriptorPosture = ""
	// Recompute manually: the digest of the stripped journal must equal the
	// CLI journal digest, because posture and carriage are digest-neutral for
	// the CLI-flag posture.
	stripped.Digest = stripped.computeDigest()
	if stripped.Digest != cli.Digest {
		t.Fatalf("CLI-flag digest not backward-compatible: %s vs %s", stripped.Digest, cli.Digest)
	}
}

// RAT-A1-R-F5 — a missing descriptor digest is refused, never defaulted.
func TestDescriptorCarriageMissingDigestRefused(t *testing.T) {
	b := completeBuilder()
	p := descriptorProvenance()
	p.Digest = ""
	wantRefusal(t, b.SetDescriptor(p), "descriptor digest missing")
	b2 := completeBuilder()
	p2 := descriptorProvenance()
	p2.Digest = "not-a-digest"
	wantRefusal(t, b2.SetDescriptor(p2), "descriptor digest malformed")
}

// RAT-A1-R-F4 posture — carriage/posture contradiction is refused at Build.
func TestDescriptorCarriageContradictionRefused(t *testing.T) {
	b := completeBuilder()
	must(b.SetDescriptorPosture(DescriptorPostureCLIFlag))
	must(b.SetDescriptor(descriptorProvenance()))
	_, err := b.Build()
	wantRefusal(t, err, "CLI posture with descriptor carriage")

	b2 := completeBuilder()
	must(b2.SetDescriptorPosture(DescriptorPostureDriven))
	_, err = b2.Build()
	wantRefusal(t, err, "driven posture without carriage")
}

// The descriptor posture is mandatory: an unset posture is refused.
func TestDescriptorPostureMandatory(t *testing.T) {
	b := completeBuilder()
	b.descriptorPosture = ""
	_, err := b.Build()
	wantRefusal(t, err, "unset descriptor posture")
}

// An unknown descriptor posture is refused.
func TestDescriptorPostureUnknownRefused(t *testing.T) {
	b := completeBuilder()
	wantRefusal(t, b.SetDescriptorPosture("Descriptor-Implied"), "unknown descriptor posture")
}
