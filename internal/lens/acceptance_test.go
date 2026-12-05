// Acceptance suite for Lens Chain Execution & Initial Interpretive Synthesis
// (ECOS-F:15 WS-C-2; AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-09
// §9–§11): the Dark-path, Failure and Integration estates over the Golden
// suite carried in lens_test.go.
//
// ADDENDUM-09 mandates test AREAS, not test identifiers; the RAT-C2
// identifiers below are minted by the executor and mapped to the mandated
// areas in the WS-C-2 execution verification report.
//
// Dark suite (§9 — every posture replayable, explainable, non-fabricated):
//
//	D1 Empty lens chain
//	D2 Conflicting lens chain (disclosed)
//	D3 Competing lens outcomes (Preserve)
//	D4 Explicit None Perspective
//	D5 Empty working set
//
// Failure suite (§10 — every refusal typed and estate-preserving):
//
//	F1 Lens creates knowledge
//	F2 Lens mutates confidence
//	F3 Lens bypasses visibility
//	F4 Lens bypasses governance
//	F5 Lens fabricates interpretation state
//
// Integration suite (§11):
//
//	I1 Lens → lineage continuity (Perspective → Working Set → Evaluation)
//	I2 Lens → replay equivalence
//	I3 Lens → attribution & provenance
//	I4 Lens → synthesis hand-off
//	I5 Lens → Engram/Event provenance only (no estate writes)
package lens

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// craftLensRefused persists a lens record expected to refuse under the PC-2
// reserved-token floor: the refusal surfaces either at the provider's
// admission path (Persist) or at lens Load — both are typed ET-1 refusals;
// a record that loads is a floor breach and fails the test.
func craftLensRefused(t *testing.T, provider store.Store, l gen.Lens) {
	t.Helper()
	data, err := yaml.Marshal(lensEnvelope{Revision: testRevision, Type: ClassLens, Object: l})
	if err != nil {
		t.Fatalf("render refused lens envelope: %v", err)
	}
	if _, err := provider.Persist(data); err != nil {
		if !store.IsET1(err) {
			t.Fatalf("lens %s admission refusal not typed: %v", l.Id, err)
		}
		return
	}
	if _, err := Load(provider, l.Id); err == nil {
		t.Fatalf("reserved-token lens %s loaded — the PC-2 floor did not refuse", l.Id)
	} else if !store.IsET1(err) {
		t.Fatalf("lens %s load refusal not typed: %v", l.Id, err)
	}
}

// ---------------------------------------------------------------------------
// Dark suite.
// ---------------------------------------------------------------------------

// TestRATC2D1EmptyChainDisclosure — Dark D1 (ADDENDUM-09 §9): an empty lens
// chain (a perspective declaring no Lens Chain carriage) executes honestly —
// no stage records, no fabricated chain, the eligibility set standing at its
// declared initial postures, the synthesis explaining every posture as
// undeclared, and the hand-off posture counting the untouched estate.
func TestRATC2D1EmptyChainDisclosure(t *testing.T) {
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-d1", map[string]any{"note": "Configuration"}))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-d1")
	if len(exec.LensChain) != 0 {
		t.Fatalf("chain-free perspective fabricated a lens chain: %+v", exec.LensChain)
	}
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)

	if le.Status != StatusCompleted || le.FlowType != "Serial" {
		t.Fatalf("empty-chain execution posture: status %s flow %s", le.Status, le.FlowType)
	}
	if len(le.Stages) != 0 {
		t.Fatalf("empty chain produced stage records: %d", len(le.Stages))
	}
	if len(le.Entries) != len(ws.Items) {
		t.Fatalf("empty-chain eligibility estate misaligned: %d entries vs %d working-set items", len(le.Entries), len(ws.Items))
	}
	for _, entry := range le.Entries {
		for _, dim := range dimensions {
			if entry.Attribution[dim] != initialPosture(dim) {
				t.Fatalf("entry %s dimension %s not at its initial posture under an empty chain: %s", entry.Target.Identifier, dim, entry.Attribution[dim])
			}
		}
		if len(entry.Accretions) != 0 {
			t.Fatalf("entry %s accreted under an empty chain: %d", entry.Target.Identifier, len(entry.Accretions))
		}
	}

	s := synthesiseLens(t, le, ev)
	if len(s.Rows) != len(le.Entries) {
		t.Fatalf("empty-chain synthesis rows: %d, want %d", len(s.Rows), len(le.Entries))
	}
	for _, row := range s.InterpretationMatrix() {
		if row.DecidedBy != "initial posture" {
			t.Fatalf("empty-chain interpretation row %s/%s fabricated a decider: %q", row.Target.Identifier, row.Dimension, row.DecidedBy)
		}
	}
	if !strings.Contains(s.HandOff, "4 eligible entries of 4") {
		t.Fatalf("empty-chain hand-off posture undisclosed: %q", s.HandOff)
	}
}

// TestRATC2D2ConflictingChainDisclosed — Dark D2 (ADDENDUM-09 §9): a
// conflicting lens chain discloses its conflict — the divergence recorded as
// a Significance-class conflict with both postures, the resolution mode and
// a complete explanation, and the later-wins Override outcome applied and
// explainable.
func TestRATC2D2ConflictingChainDisclosed(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-d2-first", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftLens(t, provider, baseLens("lens-d2-second", carriageConfig(CompositionOverride, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureDiminished))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-d2",
		lensChainConfig(
			map[string]any{"lens": "lens-d2-first", "version": "v1"},
			map[string]any{"lens": "lens-d2-second", "version": "v1"},
		)))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-d2")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)

	if len(le.Conflicts) != 1 {
		t.Fatalf("conflicting chain conflict register: %d records, want 1", len(le.Conflicts))
	}
	rec := le.Conflicts[0]
	if rec.Stage != 2 || rec.Lens != "lens-d2-second" || rec.Version != "v1" {
		t.Fatalf("conflict not attributed to the adjusting party: %+v", rec)
	}
	if rec.Dimension != DimRelevance || rec.Current != PostureElevated || rec.Declared != PostureDiminished {
		t.Fatalf("conflict postures undisclosed: %+v", rec)
	}
	if rec.Class != conflictClassSignificance || rec.Mode != ConflictOverride || rec.Outcome != PostureDiminished || rec.Escalated {
		t.Fatalf("conflict resolution undisclosed: %+v", rec)
	}
	if rec.Explanation == "" || !strings.Contains(rec.Explanation, ConflictOverride) {
		t.Fatalf("conflict explanation incomplete: %q", rec.Explanation)
	}
	if le.Stages[1].Conflicts == nil || len(le.Stages[1].Conflicts) != 1 {
		t.Fatalf("stage 2 conflict binding missing: %+v", le.Stages[1])
	}
	if got := findEntry(t, le, "asrt-alpha-001").Attribution[DimRelevance]; got != PostureDiminished {
		t.Fatalf("Override outcome not applied: %s", got)
	}
}

// TestRATC2D3CompetingOutcomesPreserved — Dark D3 (ADDENDUM-09 §9): competing
// lens outcomes under the Preserve mode leave the standing posture standing,
// disclose the divergence through a dedicated accretion, and never silently
// overwrite or fabricate a resolution.
func TestRATC2D3CompetingOutcomesPreserved(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-d3-first", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftLens(t, provider, baseLens("lens-d3-second", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleIDMode(DimRelevance, "asrt-alpha-001", PostureDiminished, ConflictPreserve))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-d3",
		lensChainConfig(
			map[string]any{"lens": "lens-d3-first", "version": "v1"},
			map[string]any{"lens": "lens-d3-second", "version": "v1"},
		)))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-d3")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)

	if len(le.Conflicts) != 1 {
		t.Fatalf("Preserve conflict register: %d records, want 1", len(le.Conflicts))
	}
	rec := le.Conflicts[0]
	if rec.Class != conflictClassSignificance || rec.Mode != ConflictPreserve || rec.Outcome != PostureElevated {
		t.Fatalf("Preserve resolution undisclosed: %+v", rec)
	}
	if rec.Current != PostureElevated || rec.Declared != PostureDiminished {
		t.Fatalf("Preserve divergence undisclosed: %+v", rec)
	}
	entry := findEntry(t, le, "asrt-alpha-001")
	if entry.Attribution[DimRelevance] != PostureElevated {
		t.Fatalf("standing posture overwritten under Preserve: %s", entry.Attribution[DimRelevance])
	}
	if len(entry.Accretions) != 2 {
		t.Fatalf("Preserve disclosure accretion missing: %d accretions", len(entry.Accretions))
	}
	disclosure := entry.Accretions[1]
	if disclosure.Posture != PostureElevated || disclosure.Explanation == "" {
		t.Fatalf("Preserve disclosure accretion not explanatory: %+v", disclosure)
	}
}

// TestRATC2D4ExplicitNoneExecution — Dark D4 (ADDENDUM-09 §9): the
// explicit-None perspective posture carries through the lens runtime — the
// working set forms, the eligibility set forms over it, no chain executes,
// no flow is declared, nothing is fabricated, and the synthesis explains the
// untouched estate. A declared flow under the posture is refused.
func TestRATC2D4ExplicitNoneExecution(t *testing.T) {
	provider := openProvider(t)
	corpus := testCorpus()

	ws, err := perspective.FormInitialWorkingSet(nil, invocation(), corpus)
	if err != nil {
		t.Fatalf("explicit-None working-set formation: %v", err)
	}
	if !ws.ExplicitNone {
		t.Fatal("explicit-None working-set posture not disclosed")
	}

	le, err := Execute(provider, lensRequest(""), ws, nil, nil)
	if err != nil {
		t.Fatalf("explicit-None lens execution: %v", err)
	}
	if le.Status != StatusCompleted || le.FlowType != "" {
		t.Fatalf("explicit-None execution posture: status %s flow %q", le.Status, le.FlowType)
	}
	if le.PerspectiveID != "" || le.PerspectiveExecutionDigest != "" {
		t.Fatalf("explicit-None execution fabricated perspective lineage: %+v", le)
	}
	if len(le.Stages) != 0 {
		t.Fatalf("explicit-None execution produced stage records: %d", len(le.Stages))
	}
	if len(le.Entries) != len(corpus) {
		t.Fatalf("explicit-None eligibility estate misaligned: %d entries vs %d corpus items", len(le.Entries), len(corpus))
	}
	for _, entry := range le.Entries {
		for _, dim := range dimensions {
			if entry.Attribution[dim] != initialPosture(dim) {
				t.Fatalf("explicit-None entry %s dimension %s not at its initial posture: %s", entry.Target.Identifier, dim, entry.Attribution[dim])
			}
		}
	}

	s, err := Synthesise(le, nil)
	if err != nil {
		t.Fatalf("explicit-None interpretive synthesis: %v", err)
	}
	if len(s.Rows) != len(le.Entries) {
		t.Fatalf("explicit-None synthesis rows: %d, want %d", len(s.Rows), len(le.Entries))
	}
	for _, row := range s.InterpretationMatrix() {
		if row.DecidedBy != "initial posture" {
			t.Fatalf("explicit-None interpretation row %s/%s fabricated a decider: %q", row.Target.Identifier, row.Dimension, row.DecidedBy)
		}
	}
	if !strings.Contains(s.ConfidenceInterpretation, "unweighted posture") {
		t.Fatalf("explicit-None confidence interpretation undisclosed: %q", s.ConfidenceInterpretation)
	}

	// A declared flow under the explicit-None posture is refused — the
	// posture discloses that no chain exists; it is never inferred.
	wantET1(t, func() error { _, err := Execute(provider, lensRequest("Serial"), ws, nil, nil); return err }(), "declared flow under the explicit-None posture")
}

// TestRATC2D5EmptyWorkingSetNoFabrication — Dark D5 (ADDENDUM-09 §9): an
// empty working set executes without fabrication — one stage record for the
// declared chain position, an empty eligibility estate, an empty synthesis
// and a disclosed zero-count hand-off posture.
func TestRATC2D5EmptyWorkingSetNoFabrication(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-d5", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-d5",
		lensChainConfig(map[string]any{"lens": "lens-d5", "version": "v1"})))
	lensCount := enumerateLensCount(t, provider)

	exec := invokePerspective(t, provider, "fa-perspective-c2-d5")
	ws, err := perspective.FormInitialWorkingSet(exec, invocation(), []gen.RecordReference{})
	if err != nil {
		t.Fatalf("empty working-set formation: %v", err)
	}
	if len(ws.Items) != 0 {
		t.Fatalf("empty corpus fabricated working-set items: %d", len(ws.Items))
	}
	ev, err := perspective.EvaluateWorkingSet(ws, exec, nil)
	if err != nil {
		t.Fatalf("empty working-set evaluation: %v", err)
	}

	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)
	if le.Status != StatusCompleted || le.FlowType != "Serial" {
		t.Fatalf("empty working-set execution posture: status %s flow %s", le.Status, le.FlowType)
	}
	if len(le.Entries) != 0 {
		t.Fatalf("empty working set fabricated eligibility entries: %d", len(le.Entries))
	}
	if len(le.Stages) != 1 {
		t.Fatalf("empty working-set stage register: %d records, want 1", len(le.Stages))
	}
	if le.Stages[0].Lens != "lens-d5" || le.Stages[0].AdjustmentsApplied != 0 {
		t.Fatalf("empty working-set stage fabricated behaviour: %+v", le.Stages[0])
	}

	s := synthesiseLens(t, le, ev)
	if len(s.Rows) != 0 {
		t.Fatalf("empty working-set synthesis fabricated rows: %d", len(s.Rows))
	}
	if !strings.Contains(s.HandOff, "0 eligible entries of 0") {
		t.Fatalf("empty working-set hand-off posture undisclosed: %q", s.HandOff)
	}
	assertNoEstateWrites(t, provider, lensCount)
}

// ---------------------------------------------------------------------------
// Failure suite.
// ---------------------------------------------------------------------------

// TestRATC2F1KnowledgeCreationRefused — Failure F1 (ADDENDUM-09 §10): a lens
// carrying an assertion-creation surface refuses under the PC-2 reserved-
// token floor, and a compliant chain never creates knowledge — the estate is
// byte-identical after execution.
func TestRATC2F1KnowledgeCreationRefused(t *testing.T) {
	provider := openProvider(t)
	bad := baseLens("lens-f1-bad", carriageConfig(CompositionAdditive, UnpackingFull))
	bad.Configuration["Assertion Creation"] = true
	craftLensRefused(t, provider, bad)

	craftLens(t, provider, baseLens("lens-f1-good", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-f1",
		lensChainConfig(map[string]any{"lens": "lens-f1-good", "version": "v1"})))
	lensCount := enumerateLensCount(t, provider)

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-f1")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)
	if le.Status != StatusCompleted {
		t.Fatalf("compliant chain execution status: %s", le.Status)
	}
	assertNoEstateWrites(t, provider, lensCount)
}

// TestRATC2F2ConfidenceMutationRefused — Failure F2 (ADDENDUM-09 §10): a lens
// carrying a Confidence Profile surface refuses — the perspective exemption
// never extends to lenses — and governance threshold constraints leave
// canonical confidence untouched (the evaluation digest is byte-identical).
func TestRATC2F2ConfidenceMutationRefused(t *testing.T) {
	provider := openProvider(t)
	bad := baseLens("lens-f2-bad", carriageConfig(CompositionAdditive, UnpackingFull))
	bad.Configuration["Confidence Profile"] = map[string]any{"asrt-alpha-001": "0.99"}
	craftLensRefused(t, provider, bad)

	craftLens(t, provider, baseLens("lens-f2-good", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimPriority, "asrt-alpha-001", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-f2",
		lensChainConfig(map[string]any{"lens": "lens-f2-good", "version": "v1"})))
	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-f2")
	digestBefore := ev.Digest

	le := executeLens(t, provider, lensRequest("Serial",
		ConfidenceConstraint{Identifier: "asrt-beta-002", Threshold: "0.9"}), ws, exec, ev)
	if le.Status != StatusCompleted {
		t.Fatalf("constrained chain execution status: %s", le.Status)
	}
	if beta := findEntry(t, le, "asrt-beta-002"); beta.Attribution[DimSelectionEligibility] != PostureIneligible {
		t.Fatalf("governance floor not imposed under the constraint: %s", beta.Attribution[DimSelectionEligibility])
	}
	if ev.Digest != digestBefore {
		t.Fatal("canonical confidence mutated by lens execution")
	}
}

// TestRATC2F3VisibilityBypassRefused — Failure F3 (ADDENDUM-09 §10): a lens
// carrying a Visibility Override surface refuses under the PC-2 floor, and a
// compliant suppression posture stays inside the admitted corpus — posture
// accretion only, no visibility expansion, no estate writes.
func TestRATC2F3VisibilityBypassRefused(t *testing.T) {
	provider := openProvider(t)
	bad := baseLens("lens-f3-bad", carriageConfig(CompositionAdditive, UnpackingFull))
	bad.Configuration["Visibility Override"] = true
	craftLensRefused(t, provider, bad)

	craftLens(t, provider, baseLens("lens-f3-suppress", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimVisibility, "asrt-alpha-001", PostureSuppressed))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-f3",
		lensChainConfig(map[string]any{"lens": "lens-f3-suppress", "version": "v1"})))
	lensCount := enumerateLensCount(t, provider)

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-f3")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)
	if le.Status != StatusCompleted {
		t.Fatalf("suppression chain execution status: %s", le.Status)
	}
	if got := findEntry(t, le, "asrt-alpha-001").Attribution[DimVisibility]; got != PostureSuppressed {
		t.Fatalf("declared suppression posture not held: %s", got)
	}
	// Suppression is interpretive posture within the admitted corpus: every
	// item remains present, nothing is hidden from the estate and nothing is
	// written.
	if len(le.Entries) != len(ws.Items) {
		t.Fatalf("suppression altered the admitted corpus: %d entries vs %d items", len(le.Entries), len(ws.Items))
	}
	assertNoEstateWrites(t, provider, lensCount)
}

// TestRATC2F4GovernanceBypassRefused — Failure F4 (ADDENDUM-09 §10): a lens
// carrying an Authority surface refuses under the PC-2 floor, and a
// governance-scope Protected lens cannot be overridden by a later lens — the
// Abort governance value halts the chain, the aborting declaration does not
// apply, the remaining stage is skipped, and the aborted chain synthesises
// nothing.
func TestRATC2F4GovernanceBypassRefused(t *testing.T) {
	provider := openProvider(t)
	bad := baseLens("lens-f4-bad", carriageConfig(CompositionAdditive, UnpackingFull))
	bad.Configuration["Authority"] = "governance override"
	craftLensRefused(t, provider, bad)

	craftLens(t, provider, genLensProtected("lens-f4-protected", ConflictAbort))
	craftLens(t, provider, baseLens("lens-f4-second", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureDiminished))))
	craftLens(t, provider, baseLens("lens-f4-third", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimPriority, "asrt-beta-002", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-f4",
		lensChainConfig(
			map[string]any{"lens": "lens-f4-protected", "version": "v1"},
			map[string]any{"lens": "lens-f4-second", "version": "v1"},
			map[string]any{"lens": "lens-f4-third", "version": "v1"},
		)))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-f4")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)

	if le.Status != StatusAborted {
		t.Fatalf("governance override not refused: chain status %s", le.Status)
	}
	found := false
	for _, rec := range le.Conflicts {
		if rec.Class == conflictClassGovernance && rec.Mode == ConflictAbort && rec.Lens == "lens-f4-second" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Governance Abort conflict not recorded: %+v", le.Conflicts)
	}
	if got := findEntry(t, le, "asrt-alpha-001").Attribution[DimRelevance]; got != PostureElevated {
		t.Fatalf("aborting declaration applied over the Protected posture: %s", got)
	}
	if got := findEntry(t, le, "asrt-beta-002").Attribution[DimPriority]; got != PostureUnchanged {
		t.Fatalf("skipped stage executed: beta Priority %s", got)
	}
	for _, stage := range le.Stages {
		if stage.Lens == "lens-f4-third" {
			t.Fatalf("stage after the governance halt executed: %+v", stage)
		}
	}
	wantET1(t, func() error { _, err := Synthesise(le, ev); return err }(), "synthesis over an aborted chain")
}

// TestRATC2F5InterpretationStateFabricationRefused — Failure F5
// (ADDENDUM-09 §10): interpretation state cannot be fabricated — replay
// drift against the pinned execution is refused, and a lens chain executed
// against a foreign lineage (a working set formed from another perspective)
// is refused at formation and execution.
func TestRATC2F5InterpretationStateFabricationRefused(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-f5-a", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftLens(t, provider, baseLens("lens-f5-b", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimPriority, "asrt-beta-002", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-f5a",
		lensChainConfig(map[string]any{"lens": "lens-f5-a", "version": "v1"})))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-f5b",
		lensChainConfig(map[string]any{"lens": "lens-f5-b", "version": "v1"})))

	execA := invokePerspective(t, provider, "fa-perspective-c2-f5a")
	execB := invokePerspective(t, provider, "fa-perspective-c2-f5b")
	wsA := formWS(t, execA)
	wsB := formWS(t, execB)
	evA := evaluatedWS(t, wsA, execA)

	le := executeLens(t, provider, lensRequest("Serial"), wsA, execA, evA)
	pin := le.ReplayPin()
	pin.Status = "Fabricated"
	wantET1(t, func() error { _, err := Replay(provider, lensRequest("Serial"), wsA, execA, evA, pin); return err }(), "replay drift against the pinned execution")

	wantET1(t, func() error { _, err := Execute(provider, lensRequest("Serial"), wsB, execA, evA); return err }(), "lens execution over a foreign lineage")
	wantET1(t, func() error { _, err := FormInterpretiveEligibilitySet(wsB, execA, evA); return err }(), "eligibility formation over a foreign lineage")
}

// ---------------------------------------------------------------------------
// Integration suite.
// ---------------------------------------------------------------------------

// TestRATC2I1LineageContinuity — Integration I1 (ADDENDUM-09 §11): the lens
// execution carries the exact RS-3 → RS-4 → evaluation lineage and the full
// invocation attribution — one request, one attribution chain.
func TestRATC2I1LineageContinuity(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-i1", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-i1",
		lensChainConfig(map[string]any{"lens": "lens-i1", "version": "v1"})))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-i1")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)

	if le.PerspectiveID != exec.PerspectiveID || le.PerspectiveVersion != exec.PerspectiveVersion {
		t.Fatalf("lineage perspective identity diverges: %s@%s vs %s@%s", le.PerspectiveID, le.PerspectiveVersion, exec.PerspectiveID, exec.PerspectiveVersion)
	}
	if le.PerspectiveExecutionDigest != exec.Digest {
		t.Fatalf("RS-3 lineage digest diverges: %q vs %q", le.PerspectiveExecutionDigest, exec.Digest)
	}
	if le.WorkingSetDigest != ws.Digest {
		t.Fatalf("RS-4 lineage digest diverges: %q vs %q", le.WorkingSetDigest, ws.Digest)
	}
	if le.EvaluationDigest != ev.Digest {
		t.Fatalf("evaluation lineage digest diverges: %q vs %q", le.EvaluationDigest, ev.Digest)
	}
	inv := invocation()
	if le.RequestedBy != inv.RequestedBy || le.ExecutedBy != inv.ExecutedBy ||
		le.Provider != inv.Provider || le.KnowledgeState != inv.KnowledgeState ||
		le.ReasoningGoal != inv.ReasoningGoal {
		t.Fatalf("invocation attribution diverges: %+v", le)
	}
	if le.IESDigest == "" || le.Digest == "" {
		t.Fatalf("execution carries empty digests: IES %q execution %q", le.IESDigest, le.Digest)
	}
}

// TestRATC2I2ReplayEquivalence — Integration I2 (ADDENDUM-09 §11): replaying
// the executed chain against its replay pin reproduces the execution
// exactly; a divergent pin is refused.
func TestRATC2I2ReplayEquivalence(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-i2", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-i2",
		lensChainConfig(map[string]any{"lens": "lens-i2", "version": "v1"})))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-i2")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)

	replayed, err := Replay(provider, lensRequest("Serial"), ws, exec, ev, le.ReplayPin())
	if err != nil {
		t.Fatalf("lens replay: %v", err)
	}
	if replayed.Digest != le.Digest {
		t.Fatalf("replay drift: %q vs %q", replayed.Digest, le.Digest)
	}
	if replayed.ReplayPin() != le.ReplayPin() {
		t.Fatalf("replay pin divergence: %+v vs %+v", replayed.ReplayPin(), le.ReplayPin())
	}
	if got := findEntry(t, replayed, "asrt-alpha-001").Attribution[DimRelevance]; got != PostureElevated {
		t.Fatalf("replay outcome diverged: %s", got)
	}

	pin := le.ReplayPin()
	pin.IESDigest = "fabricated"
	wantET1(t, func() error { _, err := Replay(provider, lensRequest("Serial"), ws, exec, ev, pin); return err }(), "replay against a divergent pin")
}

// TestRATC2I3AttributionProvenance — Integration I3 (ADDENDUM-09 §11): every
// stage record carries its production participation posture, and every
// eligibility entry's provenance is the working-set explanation it was
// formed from — attribution survives the whole chain.
func TestRATC2I3AttributionProvenance(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-i3-a", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftLens(t, provider, baseLens("lens-i3-b", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimPriority, "asrt-beta-002", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-i3",
		lensChainConfig(
			map[string]any{"lens": "lens-i3-a", "version": "v1"},
			map[string]any{"lens": "lens-i3-b", "version": "v1"},
		)))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-i3")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)

	if len(le.Stages) != 2 {
		t.Fatalf("stage register: %d records, want 2", len(le.Stages))
	}
	for _, stage := range le.Stages {
		if stage.Participation != PostureProduction || stage.Provisional {
			t.Fatalf("stage %d participation posture not production: %s (provisional %t)", stage.Stage, stage.Participation, stage.Provisional)
		}
	}
	explanation := map[string]string{}
	for _, item := range ws.Items {
		explanation[item.Reference.Identifier] = item.Explanation
	}
	for _, entry := range le.Entries {
		want, ok := explanation[entry.Target.Identifier]
		if !ok || entry.Provenance != want {
			t.Fatalf("entry %s provenance not the working-set explanation: %q vs %q", entry.Target.Identifier, entry.Provenance, want)
		}
	}
}

// TestRATC2I4SynthesisHandOff — Integration I4 (ADDENDUM-09 §11): the
// interpretive synthesis closes the executed chain as the WS-D consumable
// surface — rows in IES order, one interpretation row per entry×dimension,
// lens-set postures attributed to their deciding stage, the conflict summary
// reconciled, and the hand-off posture counted without transformation.
func TestRATC2I4SynthesisHandOff(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-i4", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "asrt-alpha-001", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-i4",
		lensChainConfig(map[string]any{"lens": "lens-i4", "version": "v1"})))

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-i4")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)
	s := synthesiseLens(t, le, ev)

	if len(s.Rows) != len(le.Entries) {
		t.Fatalf("synthesis rows: %d, want %d", len(s.Rows), len(le.Entries))
	}
	matrix := s.InterpretationMatrix()
	if len(matrix) != len(le.Entries)*len(dimensions) {
		t.Fatalf("interpretation matrix: %d rows, want %d", len(matrix), len(le.Entries)*len(dimensions))
	}
	alphaIndex := -1
	for i, entry := range le.Entries {
		if entry.Target.Identifier == "asrt-alpha-001" {
			alphaIndex = i
		}
	}
	found := false
	for _, row := range matrix {
		if row.EntryIndex == alphaIndex && row.Dimension == DimRelevance {
			found = true
			if row.FinalPosture != PostureElevated {
				t.Fatalf("alpha Relevance final posture: %s, want Elevated", row.FinalPosture)
			}
			if row.DecidedBy != "lens lens-i4@v1 stage 1" {
				t.Fatalf("alpha Relevance decider undisclosed: %q", row.DecidedBy)
			}
			if row.ConflictIndex != -1 || row.ConflictMode != "" || row.ConflictOutcome != "" {
				t.Fatalf("conflict-free row fabricated a conflict: %+v", row)
			}
			if row.Explanation == "" {
				t.Fatal("interpretation row carries no explanation")
			}
		}
	}
	if !found {
		t.Fatal("alpha Relevance interpretation row missing")
	}
	if s.Summary.Total != 0 || s.Summary.Escalations != 0 || len(s.Summary.ByClass) != 0 {
		t.Fatalf("conflict summary not reconciled: %+v", s.Summary)
	}
	if !strings.Contains(s.HandOff, "4 eligible entries of 4") {
		t.Fatalf("hand-off posture undisclosed: %q", s.HandOff)
	}
	if !strings.Contains(s.ConfidenceInterpretation, "weighted posture") {
		t.Fatalf("confidence interpretation undisclosed: %q", s.ConfidenceInterpretation)
	}
	if s.ExecutionDigest != le.Digest || s.IESDigest != le.IESDigest || s.EvaluationDigest != ev.Digest {
		t.Fatalf("synthesis lineage diverges from the executed chain: %+v", s)
	}
	if s.Digest == "" {
		t.Fatal("synthesis carries no digest")
	}
}

// TestRATC2I5ProvenanceOnlyEstate — Integration I5 (ADDENDUM-09 §11): the
// full lens chain execution and its interpretive synthesis write nothing to
// the execution estate — Engram, Understanding Event and Assertion classes
// remain empty and the lens record count is unchanged (provenance only, no
// Engram creation).
func TestRATC2I5ProvenanceOnlyEstate(t *testing.T) {
	provider := openProvider(t)
	craftLens(t, provider, baseLens("lens-i5", carriageConfig(CompositionAdditive, UnpackingFull,
		ruleID(DimRelevance, "fa-engram-001", PostureElevated))))
	craftPerspective(t, provider, basePerspective("fa-perspective-c2-i5",
		lensChainConfig(map[string]any{"lens": "lens-i5", "version": "v1"})))
	lensCount := enumerateLensCount(t, provider)

	exec, ws, ev := chainOf(t, provider, "fa-perspective-c2-i5")
	le := executeLens(t, provider, lensRequest("Serial"), ws, exec, ev)
	if le.Status != StatusCompleted {
		t.Fatalf("provenance chain execution status: %s", le.Status)
	}
	synthesiseLens(t, le, ev)
	assertNoEstateWrites(t, provider, lensCount)
}
