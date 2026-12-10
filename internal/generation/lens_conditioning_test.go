// LV-2 Lens Conditioning Carriage verification suite (RL-2,
// AUTHORITY-ECOS-F-16-LRV2-LENS-REALISATION-02, ADDENDUM-01 §2 RL2-P2): the
// declared lens conditioning carriage is an actual generation input — its
// presence changes the validated result digest and the execution digest
// (AC-RL2-1/2), its absence leaves the conditioned derivation byte-identical
// to every recorded run (RL1 §11 architecture protection), the salience
// ranking is a deterministic function of the declared conditioning and the
// declared basis alone (AC-RL-7), and the carriage carries through the
// proposal and candidate estates with replay reproduction (AC-RL2-5..7).
package generation

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/understandingevent"
)

// TestLV2_VocabularyOnlyByteIdentity — a conditioned run carrying declared
// lens vocabularies but no lens conditioning produces documents byte-identical
// to the vocabulary-only posture of record: no LV-2 disclosure, no conditioning
// digest, no carriage key (RL1 §11 protection; no invariant shift).
func TestLV2_VocabularyOnlyByteIdentity(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-lv2-idem", "realise vocabulary-only byte identity")
	echo := NewEchoProvider("generation-echo", "v1")

	vocabOnly := conditionedPosture(ws, func(c *Conditioning) {
		c.LensVocabularies = []lens.LensVocabulary{{LensID: "lens-governance", Terms: []string{"authority", "stewardship"}}}
	})
	xNil, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: vocabOnly})
	if err != nil {
		t.Fatalf("execute nil-conditioning provider: %v", err)
	}
	xEmpty := conditionedPosture(ws, func(c *Conditioning) {
		c.LensVocabularies = []lens.LensVocabulary{{LensID: "lens-governance", Terms: []string{"authority", "stewardship"}}}
		c.LensConditionings = []lens.LensConditioning{}
	})
	xEmptyExec, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: xEmpty})
	if err != nil {
		t.Fatalf("execute empty-conditioning provider: %v", err)
	}
	if xNil.Result.Digest != xEmptyExec.Result.Digest || xNil.Digest != xEmptyExec.Digest {
		t.Fatalf("empty conditioning carriage changed the conditioned document — present conditioning without lens conditioning must remain byte-identical (RL1 §11)")
	}
	for i := range xNil.Result.Output.Findings {
		if xNil.Result.Output.Findings[i].Statement != xEmptyExec.Result.Output.Findings[i].Statement {
			t.Fatalf("finding %d statement differs between nil and empty conditioning postures", i)
		}
	}
	if strings.Contains(strings.Join(xNil.Result.Output.ReasoningTrace, "\n"), "LV-2") {
		t.Fatalf("vocabulary-only run disclosed an LV-2 carriage — the recorded RL-1 posture is not preserved")
	}
	if xNil.LensConditioningDigest != "" {
		t.Fatalf("vocabulary-only execution carried a lens conditioning digest")
	}
	if _, ok := xNil.Carriage()["Lens Conditioning Digest"]; ok {
		t.Fatalf("vocabulary-only carriage disclosed the Lens Conditioning Digest key — no invariant shift is permitted (RL1 §11)")
	}
}

// TestLV2_ConditioningDivergesDigests — the declared lens conditioning
// carriage materially influences the understanding: two conditioned
// executions over the identical estate, perspective, question and evidence
// prioritisation produce different validated result digests AND different
// execution digests when one carries declared lens conditioning and the other
// does not (AC-RL2-1/2; the RL-2 analogue of the RL-1 LV-1 posture), the LV-2
// carriage is disclosed on the reasoning trace, and per-item findings carry
// the conditioning salience or its disclosed absence (AC-RL-7).
func TestLV2_ConditioningDivergesDigests(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-lv2-div", "realise lens conditioning divergence")
	echo := NewEchoProvider("generation-echo", "v1")

	base := conditionedPosture(ws, nil)
	xBase, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: base})
	if err != nil {
		t.Fatalf("execute no-conditioning conditioned provider: %v", err)
	}

	withCond := conditionedPosture(ws, func(c *Conditioning) {
		c.LensConditionings = []lens.LensConditioning{
			{
				LensID:              "lens-governance",
				Version:             "v1",
				ReasoningEmphasis:   "Render governance concerns salient: authority and stewardship before performance.",
				DomainSalience:      []string{"authority", "stewardship"},
				ExplanationEmphasis: []string{"lineage", "note"},
				Concepts:            []string{"alpha", "zzz-unmatchable"},
			},
		}
	})
	xCond, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: withCond})
	if err != nil {
		t.Fatalf("execute conditioning-carrying provider: %v", err)
	}

	if xBase.Result.Digest == xCond.Result.Digest {
		t.Fatalf("declared lens conditioning did not change the validated result digest — lens conditioning is not an actual generation input (AC-RL2-1/2)")
	}
	if xBase.Digest == xCond.Digest {
		t.Fatalf("declared lens conditioning did not change the execution digest (AC-RL2-2)")
	}
	if xCond.LensConditioningDigest == "" || xBase.LensConditioningDigest != "" {
		t.Fatalf("lens conditioning digest not carried exactly when the carriage is declared (base %q, conditioned %q)", xBase.LensConditioningDigest, xCond.LensConditioningDigest)
	}
	found := false
	for _, line := range xCond.Result.Output.ReasoningTrace {
		if strings.Contains(line, "LV-2 lens conditioning carriage") &&
			strings.Contains(line, "lens-governance") &&
			strings.Contains(line, "reasoning emphasis:") &&
			strings.Contains(line, "domain salience: authority, stewardship") &&
			strings.Contains(line, "explanation emphasis: lineage, note") {
			found = true
		}
	}
	if !found {
		t.Fatalf("conditioning carriage not disclosed on the reasoning trace: %+v", xCond.Result.Output.ReasoningTrace)
	}
	if strings.Contains(strings.Join(xBase.Result.Output.ReasoningTrace, "\n"), "LV-2") {
		t.Fatalf("no-conditioning run disclosed an LV-2 carriage — the recorded posture is not preserved")
	}
	// Per-item notes: the declared concept "alpha" matches the declared
	// reference asrt-alpha-001 (part of the declared basis of record); the
	// unmatchable concept fires no match — every finding carries either the
	// matched salience or its disclosed absence.
	matched, absent := 0, 0
	for _, f := range xCond.Result.Output.Findings {
		if strings.Contains(f.Statement, "under lens conditioning salience lens-governance:alpha") {
			matched++
		} else if strings.Contains(f.Statement, "with no lens conditioning salience match (absence disclosed)") {
			absent++
		}
	}
	if matched == 0 || absent == 0 {
		t.Fatalf("expected both a matched salience and a disclosed absence across findings (matched %d, absent %d)", matched, absent)
	}
	if !strings.Contains(xCond.Result.Output.Explanation, "Lens conditioning carriage (LV-2)") ||
		!strings.Contains(xCond.Result.Output.Explanation, "a conditioning, never a governance surface") {
		t.Fatalf("LV-2 conditioning disclosure missing from the explanation: %s", xCond.Result.Output.Explanation)
	}
	// Deterministic on re-execution.
	xAgain, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: withCond})
	if err != nil {
		t.Fatalf("re-execute conditioning-carrying provider: %v", err)
	}
	if xAgain.Result.Digest != xCond.Result.Digest || xAgain.LensConditioningDigest != xCond.LensConditioningDigest {
		t.Fatalf("conditioning-carrying execution is not deterministic")
	}
}

// TestLV2_SalienceRankingDeterministic — the salience ranking is a
// deterministic function of the declared conditionings and the declared basis
// alone: lenses are ranked by matched-concept count descending with declared
// order preserved as the tie-break (AC-RL2-1; AC-RL-7).
func TestLV2_SalienceRankingDeterministic(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-lv2-rank", "realise conditioning salience ranking")
	echo := NewEchoProvider("generation-echo", "v1")

	// lens-b is declared first but matches one concept on the first admitted
	// item; lens-a is declared second but matches two ("fa" matches the
	// declared target-class surface FA-ASSERTION, "alpha" the declared
	// identifier asrt-alpha-001) — the count-descending ranking must place
	// lens-a first in the emitted notice.
	cond := conditionedPosture(ws, func(c *Conditioning) {
		c.LensConditionings = []lens.LensConditioning{
			{LensID: "lens-b", Version: "v1", ReasoningEmphasis: "b emphasis", Concepts: []string{"alpha"}},
			{LensID: "lens-a", Version: "v1", ReasoningEmphasis: "a emphasis", Concepts: []string{"fa", "alpha"}},
		}
	})
	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: cond})
	if err != nil {
		t.Fatalf("execute ranking provider: %v", err)
	}
	first := x.Result.Output.Findings[0].Statement
	if !strings.Contains(first, "under lens conditioning salience lens-a:fa|alpha; lens-b:alpha") {
		t.Fatalf("salience ranking not ordered by matched-concept count descending with declared-order tie-break: %s", first)
	}
	xAgain, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: cond})
	if err != nil {
		t.Fatalf("re-execute ranking provider: %v", err)
	}
	if xAgain.Result.Output.Findings[0].Statement != first {
		t.Fatalf("salience ranking is not deterministic")
	}
}

// TestLV2_ExecutionDigestCarriageKey — the execution carriage discloses the
// "Lens Conditioning Digest" key exactly when the carriage is declared, and
// never for the unconditioned posture of record (no invariant shift).
func TestLV2_ExecutionDigestCarriageKey(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-lv2-carriage", "realise conditioning carriage key")
	echo := NewEchoProvider("generation-echo", "v1")

	xBase, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute base provider: %v", err)
	}
	if _, ok := xBase.Carriage()["Lens Conditioning Digest"]; ok {
		t.Fatalf("unconditioned carriage disclosed the Lens Conditioning Digest key — no invariant shift is permitted")
	}

	xCond, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, func(c *Conditioning) {
		c.LensConditionings = []lens.LensConditioning{{LensID: "lens-governance", Version: "v1", ReasoningEmphasis: "emphasis", Concepts: []string{"alpha"}}}
	})})
	if err != nil {
		t.Fatalf("execute conditioning-carrying provider: %v", err)
	}
	digest, ok := xCond.Carriage()["Lens Conditioning Digest"]
	if !ok || digest == "" || digest != xCond.LensConditioningDigest {
		t.Fatalf("conditioning-carrying carriage did not disclose the Lens Conditioning Digest key of record")
	}
}

// TestLV2_CarriedThroughProposalAndCandidateEstates — the declared lens
// conditioning digest carries verbatim into the proposal estate and the
// candidate estate, surfaces through the candidate carriage key of record
// ("Lens Conditioning Digest") only when carried, and both estates reproduce
// under replay with the pinned digests (AC-RL2-3..7; RAT-PCX-G4/G5 posture).
func TestLV2_CarriedThroughProposalAndCandidateEstates(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-lv2-estate", "realise conditioning estate carriage")
	echo := NewEchoProvider("generation-echo", "v1")

	cond := conditionedPosture(ws, func(c *Conditioning) {
		c.LensConditionings = []lens.LensConditioning{{LensID: "lens-governance", Version: "v1", ReasoningEmphasis: "emphasis", Concepts: []string{"alpha"}}}
	})
	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: cond})
	if err != nil {
		t.Fatalf("execute conditioned provider: %v", err)
	}

	estate, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals: %v", err)
	}
	for _, p := range estate.Proposals {
		if p.LensConditioningDigest != x.LensConditioningDigest {
			t.Fatalf("proposal %d did not carry the declared lens conditioning digest verbatim", p.Ordinal)
		}
	}
	replayed, err := ReplayProposals(s, x, estate.Digest)
	if err != nil {
		t.Fatalf("replay proposals: %v", err)
	}
	if replayed.Digest != estate.Digest {
		t.Fatalf("proposal estate replay diverged")
	}

	// Unconditioned posture: no proposal carries a conditioning digest.
	xBase, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute base provider: %v", err)
	}
	baseEstate, err := GenerateProposals(s, xBase)
	if err != nil {
		t.Fatalf("generate base proposals: %v", err)
	}
	for _, p := range baseEstate.Proposals {
		if p.LensConditioningDigest != "" {
			t.Fatalf("unconditioned proposal %d carried a lens conditioning digest — no invariant shift is permitted", p.Ordinal)
		}
	}

	// Candidate estate: the digest survives into the candidates and the
	// carriage key of record; the event is wired per the ratified lineage
	// pins (event lineage is mandatory for candidate generation).
	evt, err := understandingevent.NewEvent("fa-understanding-event-d-p-pc-lv2")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	evt, err = CarryGoal(evt, g)
	if err != nil {
		t.Fatalf("carry goal: %v", err)
	}
	evt, err = CarryStrategy(evt, s)
	if err != nil {
		t.Fatalf("carry strategy: %v", err)
	}
	evt, err = CarryProviderExecution(evt, x)
	if err != nil {
		t.Fatalf("carry provider execution: %v", err)
	}
	candidates, err := GenerateCandidates(s, x, estate, evt)
	if err != nil {
		t.Fatalf("generate candidates: %v", err)
	}
	carried := 0
	for _, c := range candidates.Candidates {
		if c.LensConditioningDigest != x.LensConditioningDigest {
			t.Fatalf("candidate %d did not carry the declared lens conditioning digest verbatim", c.Ordinal)
		}
		digest, ok := c.Carriage()["Lens Conditioning Digest"]
		if !ok || digest != x.LensConditioningDigest {
			t.Fatalf("candidate %d carriage did not disclose the Lens Conditioning Digest key of record", c.Ordinal)
		}
		carried++
	}
	if carried == 0 {
		t.Fatalf("no candidate carried the declared lens conditioning digest — the carriage surface is not reaching the candidate estate")
	}
	replayedCandidates, err := ReplayCandidates(s, x, estate, evt, candidates.Digest)
	if err != nil {
		t.Fatalf("replay candidates: %v", err)
	}
	if replayedCandidates.Digest != candidates.Digest {
		t.Fatalf("candidate estate replay diverged")
	}
}
