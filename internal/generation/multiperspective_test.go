// MPV-RL-1 Multi-Perspective Conditioning verification suite
// (AUTHORITY-ECOS-F-16-MPV-RL-1): the declared perspective set is an actual
// generation input — multiple declared perspectives simultaneously conditioning
// ONE understanding formation (MPV-RL-1A/1B) — with its declared conflict
// strategy consumed exactly as declared (MPV-RL-1 §4/§5: no implicit conflict
// behaviour, no silent collapse), deterministic per-item attribution over the
// declared basis of record (MPV-RL-1C), ordering-sensitive replayable set
// digests (MPV-RL-1D), fail-closed refusals for every declared-posture
// violation, verbatim carriage into the proposal and candidate estates with
// replay reproduction, and byte-identity of every posture of record without a
// declared set (RL1 §11 architecture protection carried forward).
package generation

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/understandingevent"
)

// multiPerspectivePosture builds the MPV-RL-1 multi-perspective conditioning
// bundle over the resolved intent: the same estate prioritisation, families
// and lens chain as conditionedPosture, with the single-perspective PI-1/PI-5
// cleared and a declared two-member perspective set under the
// default-of-record posture "visibility" — explicitly declared, never
// defaulted. Member explanations are crafted so their ≥4-rune explanation
// tokens never cross-match the declared basis of record: "Alpha" is attributed
// by name substring to asrt-alpha-001, "Beta" to asrt-beta-002, and every
// other admitted item discloses the attribution absence.
func multiPerspectivePosture(ws *perspective.WorkingSet, mutate func(*Conditioning)) *Conditioning {
	cond := conditionedPosture(ws, func(c *Conditioning) {
		c.DeclaredPerspective = ""
		c.PerspectiveExplanation = ""
		c.PerspectiveSet = []PerspectiveCarriage{
			{Name: "Alpha", Explanation: "Alpha qzkv-stance", Weight: 0},
			{Name: "Beta", Explanation: "Beta wkqx-stance", Weight: 0},
		}
		c.ConflictStrategy = "visibility"
	})
	if mutate != nil {
		mutate(cond)
	}
	return cond
}

// TestMPV_SinglePostureByteIdentity — RL1 §11 architecture protection carried
// forward: a present conditioning whose declared set is empty is the
// single-perspective posture of record — byte-identical result digest,
// execution digest, statements and reasoning trace to the recorded PC-02
// conditioned run, with no set digest, no carriage key and no MPV disclosure.
func TestMPV_SinglePostureByteIdentity(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-mpv-idem", "realise single-posture byte identity")
	echo := NewEchoProvider("generation-echo", "v1")

	xBase, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute recorded single-perspective posture: %v", err)
	}
	xEmpty, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, func(c *Conditioning) {
		c.PerspectiveSet = []PerspectiveCarriage{}
		c.ConflictStrategy = ""
	})})
	if err != nil {
		t.Fatalf("execute present-but-empty-set posture: %v", err)
	}

	if xBase.Result.Digest != xEmpty.Result.Digest || xBase.Digest != xEmpty.Digest {
		t.Fatalf("an empty declared set changed the conditioned document — present conditioning without a perspective set must remain byte-identical (RL1 §11)")
	}
	if len(xBase.Result.Output.Findings) != len(xEmpty.Result.Output.Findings) {
		t.Fatalf("finding count diverged between the recorded posture and the empty-set posture")
	}
	for i := range xBase.Result.Output.Findings {
		if xBase.Result.Output.Findings[i].Statement != xEmpty.Result.Output.Findings[i].Statement {
			t.Fatalf("finding %d statement differs between the recorded posture and the empty-set posture", i)
		}
	}
	trace := strings.Join(xEmpty.Result.Output.ReasoningTrace, "\n")
	if strings.Contains(trace, "MPV-1") || strings.Contains(trace, "MPV-2") || strings.Contains(trace, "MPV-3") {
		t.Fatalf("empty-set run disclosed an MPV carriage — the recorded single-perspective posture is not preserved")
	}
	if xEmpty.PerspectiveSetDigest != "" {
		t.Fatalf("empty-set execution carried a perspective set digest")
	}
	if _, ok := xEmpty.Carriage()["Perspective Set Digest"]; ok {
		t.Fatalf("empty-set carriage disclosed the Perspective Set Digest key — no invariant shift is permitted (RL1 §11)")
	}
}

// TestMPV_CompositionDivergesDigests — the declared perspective set is an
// actual generation input (AC-MPV-RL-1): a two-member formation produces
// result and execution digests distinct from the single-perspective formations
// of either member alone over the identical estate, question and lens chain —
// and is deterministic on re-execution.
func TestMPV_CompositionDivergesDigests(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-mpv-comp", "realise multi-perspective composition")
	echo := NewEchoProvider("generation-echo", "v1")

	xMulti, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: multiPerspectivePosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute multi-perspective provider: %v", err)
	}
	xA, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, func(c *Conditioning) {
		c.DeclaredPerspective = "Alpha"
	})})
	if err != nil {
		t.Fatalf("execute single-Alpha provider: %v", err)
	}
	xB, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, func(c *Conditioning) {
		c.DeclaredPerspective = "Beta"
	})})
	if err != nil {
		t.Fatalf("execute single-Beta provider: %v", err)
	}

	if xMulti.Result.Digest == xA.Result.Digest || xMulti.Result.Digest == xB.Result.Digest {
		t.Fatalf("multi-perspective formation digest equals a single-perspective formation digest — the declared set is not conditioning one formation (AC-MPV-RL-1)")
	}
	if xMulti.Digest == xA.Digest || xMulti.Digest == xB.Digest {
		t.Fatalf("multi-perspective execution digest equals a single-perspective execution digest (AC-MPV-RL-1)")
	}
	if xMulti.PerspectiveSetDigest == "" || xA.PerspectiveSetDigest != "" || xB.PerspectiveSetDigest != "" {
		t.Fatalf("perspective set digest not carried exactly when the set is declared (multi %q, A %q, B %q)", xMulti.PerspectiveSetDigest, xA.PerspectiveSetDigest, xB.PerspectiveSetDigest)
	}
	trace := strings.Join(xMulti.Result.Output.ReasoningTrace, "\n")
	for _, want := range []string{"MPV-1 perspective set carriage (2 members", "MPV-2 conflict strategy: visibility", "MPV-3 attribution:"} {
		if !strings.Contains(trace, want) {
			t.Fatalf("multi-perspective trace missing %q: %v", want, xMulti.Result.Output.ReasoningTrace)
		}
	}
	if strings.Contains(strings.Join(xA.Result.Output.ReasoningTrace, "\n"), "MPV-1") {
		t.Fatalf("single-perspective run disclosed an MPV-1 carriage — the recorded posture is not preserved")
	}

	// Determinism: identical bundle, identical digests.
	xAgain, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: multiPerspectivePosture(ws, nil)})
	if err != nil {
		t.Fatalf("re-execute multi-perspective provider: %v", err)
	}
	if xAgain.Result.Digest != xMulti.Result.Digest || xAgain.Digest != xMulti.Digest || xAgain.PerspectiveSetDigest != xMulti.PerspectiveSetDigest {
		t.Fatalf("multi-perspective execution is not deterministic")
	}
	assertNoEstateWrites(t, providerStore)
}

// TestMPV_OrderingDivergesDigests — declared order is a declared input
// (MPV-RL-1D; AC-MPV-RL-3 posture): the same two members in the order A→B and
// B→A produce different result digests, different execution digests and
// different perspective set digests — ordering is never silently normalised.
func TestMPV_OrderingDivergesDigests(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-mpv-order", "realise perspective set ordering")
	echo := NewEchoProvider("generation-echo", "v1")

	xAB, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: multiPerspectivePosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute A→B provider: %v", err)
	}
	xBA, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: multiPerspectivePosture(ws, func(c *Conditioning) {
		c.PerspectiveSet = []PerspectiveCarriage{
			{Name: "Beta", Explanation: "Beta wkqx-stance", Weight: 0},
			{Name: "Alpha", Explanation: "Alpha qzkv-stance", Weight: 0},
		}
	})})
	if err != nil {
		t.Fatalf("execute B→A provider: %v", err)
	}

	if xAB.Result.Digest == xBA.Result.Digest {
		t.Fatalf("A→B and B→A produced the same result digest — declared set order is not entering generation (MPV-RL-1D)")
	}
	if xAB.Digest == xBA.Digest {
		t.Fatalf("A→B and B→A produced the same execution digest")
	}
	if xAB.PerspectiveSetDigest == xBA.PerspectiveSetDigest {
		t.Fatalf("A→B and B→A produced the same perspective set digest — set ordering is not replayable through the digest of record (MPV-RL-1D)")
	}
}

// TestMPV_StrategyDivergesDigests — the declared conflict strategy is an
// actual generation input (MPV-RL-1 §4): the same declared set under each of
// the five declared strategies produces five distinct validated result digests
// — no two strategies are silently equivalent. The "hybrid" strategy executes
// with zero declared weights (equal declared weights fall back to visibility).
func TestMPV_StrategyDivergesDigests(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-mpv-strat", "realise conflict strategy differentials")
	echo := NewEchoProvider("generation-echo", "v1")

	digests := make(map[string]string, len(ConflictStrategyVocabulary))
	for _, strategy := range ConflictStrategyVocabulary {
		cond := multiPerspectivePosture(ws, func(c *Conditioning) {
			c.PerspectiveSet = []PerspectiveCarriage{
				{Name: "Alpha", Explanation: "Alpha qzkv-stance", Weight: 1},
				{Name: "Beta", Explanation: "Beta wkqx-stance", Weight: 2},
			}
			c.ConflictStrategy = strategy
		})
		x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: cond})
		if err != nil {
			t.Fatalf("execute %s-strategy provider: %v", strategy, err)
		}
		for _, other := range ConflictStrategyVocabulary {
			if other == strategy {
				continue
			}
			if seen, ok := digests[other]; ok && seen == x.Result.Digest {
				t.Fatalf("strategies %q and %q produced the same result digest — distinct declared strategies must be distinct inputs (MPV-RL-1 §4)", strategy, other)
			}
		}
		digests[strategy] = x.Result.Digest
	}

	// Hybrid with zero declared weights is lawful: equal declared weights fall
	// back to visibility, disclosed on the trace — never silently resolved.
	cond := multiPerspectivePosture(ws, func(c *Conditioning) { c.ConflictStrategy = "hybrid" })
	xHybrid, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: cond})
	if err != nil {
		t.Fatalf("execute zero-weight hybrid provider: %v", err)
	}
	if !strings.Contains(strings.Join(xHybrid.Result.Output.ReasoningTrace, "\n"), "MPV-2 conflict strategy: hybrid (weight-ranked, equal-weight ties resolve to visibility)") {
		t.Fatalf("zero-weight hybrid run did not disclose its declared strategy posture")
	}
}

// TestMPV_AttributionDeterministicAndDisclosed — per-item attribution is a
// deterministic function of the declared set, strategy and declared basis
// alone (MPV-RL-1C; AC-MPV-RL-2/3/7; TD-MPV-RL-1/2 posture): matches are
// disclosed per strategy wording, absences are disclosed (never fabricated),
// and the disclosure is stable across re-execution.
func TestMPV_AttributionDeterministicAndDisclosed(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-mpv-attr", "realise perspective attribution")
	echo := NewEchoProvider("generation-echo", "v1")

	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: multiPerspectivePosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute multi-perspective provider: %v", err)
	}

	attributedA, attributedB, unattributed := 0, 0, 0
	for _, f := range x.Result.Output.Findings {
		switch {
		case strings.Contains(f.Statement, " attributed to declared perspective Alpha"):
			attributedA++
		case strings.Contains(f.Statement, " attributed to declared perspective Beta"):
			attributedB++
		case strings.Contains(f.Statement, " with perspective attribution unattributed (absence disclosed)"):
			unattributed++
		}
	}
	if attributedA == 0 || attributedB == 0 || unattributed == 0 {
		t.Fatalf("expected Alpha-attributed, Beta-attributed and unattributed findings across the estate (Alpha %d, Beta %d, unattributed %d) — attribution is not behaving as a deterministic function of the declared basis", attributedA, attributedB, unattributed)
	}
	for _, p := range x.Result.Output.ProposedAssertions {
		if !strings.Contains(p.Statement, " attributed to declared perspective ") && !strings.Contains(p.Statement, " with perspective attribution unattributed (absence disclosed)") {
			t.Fatalf("proposal %d carries no attribution disclosure and no disclosed absence (AC-MPV-RL-2)", p.Ordinal)
		}
	}

	xAgain, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: multiPerspectivePosture(ws, nil)})
	if err != nil {
		t.Fatalf("re-execute multi-perspective provider: %v", err)
	}
	for i := range x.Result.Output.Findings {
		if x.Result.Output.Findings[i].Statement != xAgain.Result.Output.Findings[i].Statement {
			t.Fatalf("attribution disclosure is not deterministic between identical executions (finding %d)", i)
		}
	}
}

// TestMPV_ContestedAttributionPerStrategy — contested classification is
// resolved per the declared strategy and never silently collapsed
// (AC-MPV-RL-4/5; TD-MPV-RL-2/3 posture): a member whose declared name matches
// every admitted basis contests every match, and the priority, ordered,
// weighted and hybrid disclosures each render their declared resolution
// wording — with overridden matches always disclosed.
func TestMPV_ContestedAttributionPerStrategy(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-mpv-contest", "realise contested attribution strategies")
	echo := NewEchoProvider("generation-echo", "v1")

	// The lowered name "fa" is a substring of every declared basis of record
	// ("fa-assertion/…"), so member Fa matches every admitted item; Alpha adds a
	// second match on the alpha item — every strategy disclosure is exercised.
	type case_ struct {
		strategy string
		weights  []float64
		want     string
	}
	cases := []case_{
		{"visibility", nil, " contested between declared perspectives Fa, Alpha (visibility strategy: all matches attributed, no winner selected)"},
		{"priority", nil, " attributed to declared perspective Fa over Alpha (priority strategy: first declared-order match wins; overridden matches disclosed)"},
		{"ordered", nil, " attributed to declared perspective Fa with later-ordered matches Alpha (ordered strategy: declared-order precedence; later-ordered matches disclosed)"},
		{"weighted", []float64{2, 1}, " attributed to declared perspective Fa (weight 2) over Alpha (weight 1) (weighted strategy: weight-ranked, declared-order tie-break)"},
		{"hybrid", []float64{1, 1}, " contested between declared perspectives Fa, Alpha (hybrid strategy: equal declared weights fall back to visibility — all matches attributed, no winner selected)"},
	}
	for _, c := range cases {
		cond := multiPerspectivePosture(ws, func(cond *Conditioning) {
			cond.PerspectiveSet = []PerspectiveCarriage{
				{Name: "Fa", Explanation: "Fa qzkv-stance", Weight: 0},
				{Name: "Alpha", Explanation: "Alpha wkqx-stance", Weight: 0},
			}
			if c.weights != nil {
				cond.PerspectiveSet[0].Weight = c.weights[0]
				cond.PerspectiveSet[1].Weight = c.weights[1]
			}
			cond.ConflictStrategy = c.strategy
		})
		x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: cond})
		if err != nil {
			t.Fatalf("execute %s-strategy contested provider: %v", c.strategy, err)
		}
		found := false
		for _, f := range x.Result.Output.Findings {
			if strings.Contains(f.Statement, c.want) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("%s-strategy contested disclosure missing: no finding carries %q", c.strategy, c.want)
		}
		// Non-contested items under every strategy carry a disclosed
		// attribution — no perspective disappears without explanation
		// (AC-MPV-RL-5/6).
		for _, f := range x.Result.Output.Findings {
			if !strings.Contains(f.Statement, " attributed to declared perspective ") &&
				!strings.Contains(f.Statement, " contested between declared perspectives ") &&
				!strings.Contains(f.Statement, " with perspective attribution unattributed (absence disclosed)") {
				t.Fatalf("%s-strategy finding carries no attribution classification: %s", c.strategy, f.Statement)
			}
		}
	}
}

// TestMPV_RefusalPostures — every declared-posture violation is a fail-closed
// typed refusal, never repaired, defaulted or coerced (MPV-RL-1 §5; AC-MPV-RL-8/9
// posture): the mixed posture, an undeclared strategy, an unknown strategy,
// weighted without positive weights, a negative weight, a duplicated member
// and an empty member name are all refused.
func TestMPV_RefusalPostures(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-mpv-refuse", "realise multi-perspective refusal guards")
	echo := NewEchoProvider("generation-echo", "v1")

	type refusal struct {
		name    string
		cond    *Conditioning
		wantMsg string
	}
	refusals := []refusal{
		{
			name: "mixed posture",
			cond: conditionedPosture(ws, func(c *Conditioning) {
				c.PerspectiveSet = multiPerspectivePosture(ws, nil).PerspectiveSet
				c.ConflictStrategy = "visibility"
			}),
			wantMsg: "mixed posture is refused",
		},
		{
			name:    "empty strategy",
			cond:    multiPerspectivePosture(ws, func(c *Conditioning) { c.ConflictStrategy = "" }),
			wantMsg: "declares no conflict strategy",
		},
		{
			name:    "unknown strategy",
			cond:    multiPerspectivePosture(ws, func(c *Conditioning) { c.ConflictStrategy = "winner-takes-all" }),
			wantMsg: "not a member of the conflict-strategy vocabulary",
		},
		{
			name:    "weighted without positive weights",
			cond:    multiPerspectivePosture(ws, func(c *Conditioning) { c.ConflictStrategy = "weighted" }),
			wantMsg: "requires every declared member to carry a positive weight",
		},
		{
			name: "negative weight",
			cond: multiPerspectivePosture(ws, func(c *Conditioning) {
				c.PerspectiveSet[0].Weight = -1
			}),
			wantMsg: "declares a negative weight",
		},
		{
			name: "duplicate member",
			cond: multiPerspectivePosture(ws, func(c *Conditioning) {
				c.PerspectiveSet = append(c.PerspectiveSet, PerspectiveCarriage{Name: "Alpha", Explanation: "Alpha qzkv-stance", Weight: 0})
			}),
			wantMsg: "collides with a previously declared member",
		},
		{
			name: "empty member name",
			cond: multiPerspectivePosture(ws, func(c *Conditioning) {
				c.PerspectiveSet = append(c.PerspectiveSet, PerspectiveCarriage{Name: "  ", Explanation: "unnamed stance", Weight: 0})
			}),
			wantMsg: "carries an empty name",
		},
	}
	for _, r := range refusals {
		_, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: r.cond})
		if err == nil {
			t.Fatalf("%s: expected a typed refusal, got success", r.name)
		}
		wantET1(t, err, r.name)
		if !strings.Contains(err.Error(), r.wantMsg) {
			t.Fatalf("%s: refusal message does not disclose the declared-posture violation: %v", r.name, err)
		}
	}
}

// TestMPV_SetDigestCarriageKey — the perspective set digest is disclosed on
// the execution carriage exactly when the set is declared, is a deterministic
// function of the declared members and strategy alone, and changes when a
// member explanation changes (MPV-RL-1A/1D; no invariant shift otherwise).
func TestMPV_SetDigestCarriageKey(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-mpv-digest", "realise perspective set digest carriage")
	echo := NewEchoProvider("generation-echo", "v1")

	xBase, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute single-perspective provider: %v", err)
	}
	if _, ok := xBase.Carriage()["Perspective Set Digest"]; ok {
		t.Fatalf("single-perspective carriage disclosed the Perspective Set Digest key — no invariant shift is permitted")
	}

	xMulti, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: multiPerspectivePosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute multi-perspective provider: %v", err)
	}
	digest, ok := xMulti.Carriage()["Perspective Set Digest"]
	if !ok || digest == "" || digest != xMulti.PerspectiveSetDigest {
		t.Fatalf("multi-perspective carriage did not disclose the Perspective Set Digest key of record")
	}

	xChanged, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: multiPerspectivePosture(ws, func(c *Conditioning) {
		c.PerspectiveSet[1].Explanation = "Beta wkqx-alternative-stance"
	})})
	if err != nil {
		t.Fatalf("execute altered-explanation provider: %v", err)
	}
	if xChanged.PerspectiveSetDigest == xMulti.PerspectiveSetDigest {
		t.Fatalf("changing a declared member explanation left the perspective set digest unchanged — the digest is not a function of the declared set (MPV-RL-1D)")
	}
	if xChanged.Result.Digest == xMulti.Result.Digest {
		t.Fatalf("changing a declared member explanation left the result digest unchanged — member explanations are not generation inputs")
	}
}

// TestMPV_CarriedThroughProposalAndCandidateEstates — the declared perspective
// set digest carries verbatim into the proposal estate and the candidate
// estate, surfaces through the candidate carriage key of record ("Perspective
// Set Digest") only when carried, and both estates reproduce under replay with
// the pinned digests (AC-MPV-RL-5/6/7; RAT-PCX-G4/G5 posture).
func TestMPV_CarriedThroughProposalAndCandidateEstates(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-mpv-estate", "realise perspective set estate carriage")
	echo := NewEchoProvider("generation-echo", "v1")

	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: multiPerspectivePosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute multi-perspective provider: %v", err)
	}

	estate, err := GenerateProposals(s, x)
	if err != nil {
		t.Fatalf("generate proposals: %v", err)
	}
	for _, p := range estate.Proposals {
		if p.PerspectiveSetDigest != x.PerspectiveSetDigest {
			t.Fatalf("proposal %d did not carry the declared perspective set digest verbatim", p.Ordinal)
		}
	}
	replayed, err := ReplayProposals(s, x, estate.Digest)
	if err != nil {
		t.Fatalf("replay proposals: %v", err)
	}
	if replayed.Digest != estate.Digest {
		t.Fatalf("proposal estate replay diverged")
	}

	// Single-perspective posture: no proposal carries a set digest.
	xBase, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: conditionedPosture(ws, nil)})
	if err != nil {
		t.Fatalf("execute single-perspective provider: %v", err)
	}
	baseEstate, err := GenerateProposals(s, xBase)
	if err != nil {
		t.Fatalf("generate base proposals: %v", err)
	}
	for _, p := range baseEstate.Proposals {
		if p.PerspectiveSetDigest != "" {
			t.Fatalf("single-perspective proposal %d carried a perspective set digest — no invariant shift is permitted", p.Ordinal)
		}
	}

	// Candidate estate: the digest survives into the candidates and the
	// carriage key of record; the event is wired per the ratified lineage
	// pins (event lineage is mandatory for candidate generation).
	evt, err := understandingevent.NewEvent("fa-understanding-event-d-p-pc-mpv")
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
		if c.PerspectiveSetDigest != x.PerspectiveSetDigest {
			t.Fatalf("candidate %d did not carry the declared perspective set digest verbatim", c.Ordinal)
		}
		digest, ok := c.Carriage()["Perspective Set Digest"]
		if !ok || digest != x.PerspectiveSetDigest {
			t.Fatalf("candidate %d carriage did not disclose the Perspective Set Digest key of record", c.Ordinal)
		}
		carried++
	}
	if carried == 0 {
		t.Fatalf("no candidate carried the declared perspective set digest — the carriage surface is not reaching the candidate estate")
	}
	replayedCandidates, err := ReplayCandidates(s, x, estate, evt, candidates.Digest)
	if err != nil {
		t.Fatalf("replay candidates: %v", err)
	}
	if replayedCandidates.Digest != candidates.Digest {
		t.Fatalf("candidate estate replay diverged")
	}
}
