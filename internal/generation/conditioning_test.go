// PC-02 Understanding Input Conditioning verification suite:
// AUTHORITY-ECOS-F-15-LRV-PERSPECTIVE-CONDITIONING-02 (EXECUTION-01,
// ADDENDUM-01..03). Covered: perspective/question/lens-conditioned result
// divergence (RAT-PCX-G1..G3), confidence-family carriage through the
// proposal and candidate estates with the carriage key of record
// (RAT-PCX-G4/G5 posture), conditioned replay reproduction (ADDENDUM-02 §5),
// the unconditioned zero-value byte-identity posture (EXECUTION-01 §6
// historical-baseline rule) and the fail-closed refusal guards
// (RAT-PCX-F1..F3 posture: SELECTION FAILURE and CONFIDENCE FAILURE).
package generation

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/understandingevent"
)

// conditionedPosture builds the PC-02 conditioning bundle over the resolved
// intent: the full admitted estate is prioritised in working-set order (the
// harness binds binding-declared order, else corpus order — EXECUTION-01 §4),
// with declared families on the assertion corpus.
func conditionedPosture(ws *perspective.WorkingSet, mutate func(*Conditioning)) *Conditioning {
	cond := &Conditioning{
		DeclaredPerspective:    "pc-test-perspective",
		LensChain:              []string{"evidential", "contradiction"},
		ReasoningQuestion:      "What is under test?",
		PerspectiveExplanation: "Test posture: the declared perspective holds the estate as its truth model of record.",
		ConfidenceFamilies: map[string]string{
			"FA-ASSERTION/asrt-alpha-001": "Observed",
			"FA-ASSERTION/asrt-beta-002":  "Historical-Belief",
			"FA-ASSERTION/asrt-gamma-003": "Scientific-Model",
		},
	}
	for _, item := range ws.Items {
		cond.EvidencePrioritisation = append(cond.EvidencePrioritisation, gen.RecordReference{
			TargetClass: item.Reference.TargetClass,
			Identifier:  item.Reference.Identifier,
		})
	}
	if mutate != nil {
		mutate(cond)
	}
	return cond
}

// TestPC_G1_G2_G3_ConditionedInputsDivergeResults — RAT-PCX-G1/G2/G3: each of
// PI-1 (perspective), PI-3 (question) and PI-2 (lens chain) is an actual
// generation input — changing exactly one produces a different validated
// result digest, and the conditioned posture diverges from the unconditioned
// posture of record (AC-PCX-7/1..3).
func TestPC_G1_G2_G3_ConditionedInputsDivergeResults(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-g123", "realise perspective conditioning")
	echo := NewEchoProvider("generation-echo", "v1")

	run := func(cond *Conditioning) string {
		t.Helper()
		x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: cond})
		if err != nil {
			t.Fatalf("execute conditioned provider: %v", err)
		}
		return x.Result.Digest
	}

	base := run(conditionedPosture(ws, nil))

	byPerspective := run(conditionedPosture(ws, func(c *Conditioning) { c.DeclaredPerspective = "pc-test-other-perspective" }))
	if byPerspective == base {
		t.Fatalf("RAT-PCX-G1: changing PI-1 declared perspective left the result digest unchanged — perspective is not entering generation")
	}

	byQuestion := run(conditionedPosture(ws, func(c *Conditioning) { c.ReasoningQuestion = "What causes the observed motion?" }))
	if byQuestion == base {
		t.Fatalf("RAT-PCX-G2: changing PI-3 reasoning question left the result digest unchanged — question is not entering generation")
	}

	byLens := run(conditionedPosture(ws, func(c *Conditioning) { c.LensChain = []string{"contradiction", "evidential"} }))
	if byLens == base {
		t.Fatalf("RAT-PCX-G3: changing PI-2 lens chain left the result digest unchanged — lens chain is not entering generation")
	}

	// Unconditioned posture of record: distinct from every conditioned run.
	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute unconditioned provider: %v", err)
	}
	if x.Result.Digest == base {
		t.Fatalf("conditioned result digest equals the unconditioned posture of record — conditioning is not reaching the digest surface")
	}

	// Within-run determinism (ADDENDUM-02 §5): identical bundle, identical
	// digest.
	if again := run(conditionedPosture(ws, nil)); again != base {
		t.Fatalf("conditioned execution is not deterministic: %s vs %s", again, base)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestPC_G4_ConfidenceFamilyCarriedThroughEstate — RAT-PCX-G4/G5 posture: a
// declared confidence family is carried verbatim from the conditioned
// Understanding Result into the proposal estate and the candidate estate, and
// surfaces through the candidate carriage key of record ("Confidence Family")
// — a classification, independent of any confidence value (ADDENDUM-02 §6;
// CFV-1..3).
func TestPC_G4_ConfidenceFamilyCarriedThroughEstate(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-g4", "realise confidence family carriage")
	echo := NewEchoProvider("generation-echo", "v1")

	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute conditioned provider: %v", err)
	}

	estate, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals: %v", err)
	}
	families := 0
	for _, p := range estate.Proposals {
		if p.ConfidenceFamily == "" {
			continue
		}
		families++
		if !ConfidenceFamilyVocabularyMember(p.ConfidenceFamily) {
			t.Fatalf("proposal %d carries family %q outside the vocabulary of record", p.Ordinal, p.ConfidenceFamily)
		}
	}
	if families == 0 {
		t.Fatalf("no proposal carried a declared confidence family — the family surface is not reaching the estate")
	}

	// Candidate carriage (RS-13): the family survives into the candidate
	// estate and the carriage key of record.
	evt, err := understandingevent.NewEvent("fa-understanding-event-d-p-pc-g4")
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
	carriedFamily := false
	for _, c := range candidates.Candidates {
		family, ok := c.Carriage()["Confidence Family"]
		if !ok || family == "" {
			continue
		}
		carriedFamily = true
		if family != c.ConfidenceFamily {
			t.Fatalf("candidate %d carriage family %v diverges from the carried family %q", c.Ordinal, family, c.ConfidenceFamily)
		}
	}
	if !carriedFamily {
		t.Fatalf("no candidate carried the \"Confidence Family\" carriage key — RAT-PCX-G5 carriage surface absent")
	}
}

// TestPC_G5_ConditionedReplayReproduces — conditioned replay determinism
// (ADDENDUM-02 §5): replaying the conditioned provider document over the
// pinned digest reproduces the validated result exactly.
func TestPC_G5_ConditionedReplayReproduces(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-g5", "realise conditioned replay")
	echo := NewEchoProvider("generation-echo", "v1")
	cond := conditionedPosture(ws, nil)

	out, err := echo.Execute(ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: cond})
	if err != nil {
		t.Fatalf("execute conditioned provider: %v", err)
	}
	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: cond})
	if err != nil {
		t.Fatalf("provider execution: %v", err)
	}

	replayed, err := ReplayUnderstandingResult(out, s, g, ws, x.Result.Digest)
	if err != nil {
		t.Fatalf("replay conditioned result: %v", err)
	}
	if replayed.Digest != x.Result.Digest {
		t.Fatalf("conditioned replay diverges: %s vs %s", replayed.Digest, x.Result.Digest)
	}
}

// TestPC_UnconditionedPostureByteIdentity — EXECUTION-01 §6 historical
// baseline rule: a nil Conditioning executes the unconditioned posture of
// record (deterministic across runs), and a present-but-zero Conditioning is
// defensively unconditioned (conditioned() gate) — never partially applied.
func TestPC_UnconditionedPostureByteIdentity(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-nil", "realise unconditioned byte identity")
	echo := NewEchoProvider("generation-echo", "v1")

	x1, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute nil-conditioned provider: %v", err)
	}
	x2, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("re-execute nil-conditioned provider: %v", err)
	}
	if x1.Result.Digest != x2.Result.Digest || x1.Digest != x2.Digest {
		t.Fatalf("unconditioned posture is not deterministic: %s vs %s", x2.Result.Digest, x1.Result.Digest)
	}

	// A present-but-zero Conditioning is never treated as conditioned.
	zero := &Conditioning{}
	x3, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: zero})
	if err != nil {
		t.Fatalf("execute zero-conditioning provider: %v", err)
	}
	if x3.Result.Digest != x1.Result.Digest {
		t.Fatalf("zero-value conditioning changed the result digest — a present-but-empty bundle must remain the unconditioned posture")
	}
	if strings.Contains(x3.Result.Output.Summary, "Perspective-conditioned") {
		t.Fatalf("zero-value conditioning produced conditioned content — the conditioned() gate failed closed")
	}
}

// TestPC_F_SelectionFailuresRefused — RAT-PCX-F posture (ADDENDUM-02 §4): the
// declared PI-4 prioritisation is consumed exactly as declared — an
// unadmitted reference or a duplicated reference is a fail-closed SELECTION
// FAILURE, never repaired, re-ordered or defaulted.
func TestPC_F_SelectionFailuresRefused(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-f-sel", "realise selection failure guards")
	echo := NewEchoProvider("generation-echo", "v1")

	unadmitted := conditionedPosture(ws, func(c *Conditioning) {
		c.EvidencePrioritisation = append(c.EvidencePrioritisation, gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "asrt-not-admitted"})
	})
	_, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: unadmitted})
	wantET1(t, err, "SELECTION FAILURE")

	duplicated := conditionedPosture(ws, func(c *Conditioning) {
		if len(c.EvidencePrioritisation) == 0 {
			t.Fatalf("test posture: no admitted references to duplicate")
		}
		c.EvidencePrioritisation = append(c.EvidencePrioritisation, c.EvidencePrioritisation[0])
	})
	_, err = ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: duplicated})
	wantET1(t, err, "SELECTION FAILURE")
}

// TestPC_F_ConfidenceFamilyRefused — RAT-PCX-F3: an assertion proposal
// declaring a family outside the confidence-family vocabulary of record is
// refused at validation — an unknown family is never coerced (CONFIDENCE
// FAILURE; ADDENDUM-02 §6).
func TestPC_F_ConfidenceFamilyRefused(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-f-fam", "realise confidence failure guard")
	echo := NewEchoProvider("generation-echo", "v1")

	out, err := echo.Execute(ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute conditioned provider: %v", err)
	}
	out.ProposedAssertions[0].ConfidenceFamily = "Vibes"
	_, err = ValidateUnderstandingResult(out, s, g, ws)
	wantET1(t, err, "CONFIDENCE FAILURE")
}
