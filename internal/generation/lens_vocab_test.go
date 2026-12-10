// LV-1 Lens Vocabulary Conditioning verification suite (RL-1,
// AUTHORITY-ECOS-F-16-LRV2-LENS-REALISATION-01-RL1): a declared lens
// vocabulary carriage is an actual generation input — its presence changes
// the validated result digest (AC-RL-1), its absence leaves the conditioned
// derivation byte-identical to every recorded PC-02 conditioned run (RL1 §11
// architecture protection), and the notice content is explainable from the
// declared vocabulary and declared basis alone (AC-RL-7).
package generation

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/lens"
)

// TestLV1_VocabularyDivergesDigest — the declared lens vocabulary carriage
// materially influences the understanding: two conditioned executions over
// the identical estate, perspective, question and evidence prioritisation
// produce different validated result digests when one carries a declared
// lens vocabulary and the other does not (the lens equivalent of the PC-02
// RAT-PCX-G1..G3 posture).
func TestLV1_VocabularyDivergesDigest(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-lv1", "realise lens vocabulary divergence")
	echo := NewEchoProvider("generation-echo", "v1")

	base := conditionedPosture(ws, nil)
	xBase, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: base})
	if err != nil {
		t.Fatalf("execute no-vocabulary conditioned provider: %v", err)
	}

	withVocab := conditionedPosture(ws, func(c *Conditioning) {
		c.LensVocabularies = []lens.LensVocabulary{{LensID: "lens-governance", Terms: []string{"authority", "stewardship", "lineage"}}}
	})
	xVocab, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: withVocab})
	if err != nil {
		t.Fatalf("execute vocabulary-conditioned provider: %v", err)
	}

	if xBase.Result.Digest == xVocab.Result.Digest {
		t.Fatalf("declared lens vocabulary did not change the validated result digest — lens vocabulary is not an actual generation input (AC-RL-1)")
	}
	found := false
	for _, line := range xVocab.Result.Output.ReasoningTrace {
		if strings.Contains(line, "LV-1 lens vocabulary carriage") && strings.Contains(line, "lens-governance") && strings.Contains(line, "authority") {
			found = true
		}
	}
	if !found {
		t.Fatalf("vocabulary carriage not disclosed on the reasoning trace: %+v", xVocab.Result.Output.ReasoningTrace)
	}
	if strings.Contains(strings.Join(xBase.Result.Output.ReasoningTrace, "\n"), "LV-1") {
		t.Fatalf("no-vocabulary conditioned run disclosed an LV-1 carriage — the recorded PC-02 posture is not preserved")
	}
}

// TestLV1_AbsentCarriageByteIdentity — a conditioned run with an empty
// (non-nil) carriage and one with a nil carriage produce byte-identical
// documents: present conditioning without lens vocabulary stays byte-
// identical to the recorded PC-02 conditioned posture (RL1 §11).
func TestLV1_AbsentCarriageByteIdentity(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-lv1-idem", "realise absent carriage byte identity")
	echo := NewEchoProvider("generation-echo", "v1")

	nilCarriage := conditionedPosture(ws, nil)
	emptyCarriage := conditionedPosture(ws, func(c *Conditioning) {
		c.LensVocabularies = []lens.LensVocabulary{}
	})
	xNil, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: nilCarriage})
	if err != nil {
		t.Fatalf("execute nil-carriage provider: %v", err)
	}
	xEmpty, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: emptyCarriage})
	if err != nil {
		t.Fatalf("execute empty-carriage provider: %v", err)
	}
	if xNil.Result.Digest != xEmpty.Result.Digest || xNil.Digest != xEmpty.Digest {
		t.Fatalf("empty carriage changed the conditioned document — present conditioning without lens vocabulary must remain byte-identical (RL1 §11)")
	}
	for i := range xNil.Result.Output.Findings {
		if xNil.Result.Output.Findings[i].Statement != xEmpty.Result.Output.Findings[i].Statement {
			t.Fatalf("finding %d statement differs between nil and empty carriage postures", i)
		}
	}
}

// TestLV1_VocabularyNoticeMatchesDeclaredReference — the declared basis of
// record over which vocabulary notices match is the item's full declared
// identity and selection basis: a declared term that appears only in the
// compound reference (target class / declared identifier) — never in the
// selection explanation — still fires the notice, because the identifier is
// disclosed verbatim in the emitted statement (AC-RL-1 / AC-RL-7 posture:
// corpus-declared identity is part of what the lens vocabulary causes the
// understanding to notice).
func TestLV1_VocabularyNoticeMatchesDeclaredReference(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-lv1-ref", "realise lens vocabulary reference notice")
	echo := NewEchoProvider("generation-echo", "v1")

	// The fixture declares identifiers asrt-alpha-001/asrt-beta-002/
	// asrt-gamma-003; none of these stems appear in any selection
	// explanation, so a matching notice can only originate from the
	// declared reference surface.
	cond := conditionedPosture(ws, func(c *Conditioning) {
		c.LensVocabularies = []lens.LensVocabulary{{LensID: "lens-identity", Terms: []string{"alpha"}}}
	})
	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: cond})
	if err != nil {
		t.Fatalf("execute reference-matching vocabulary provider: %v", err)
	}
	matched, absent := 0, 0
	for _, f := range x.Result.Output.Findings {
		if strings.Contains(f.Statement, "lens-identity:alpha") {
			matched++
			if !strings.Contains(f.Statement, "asrt-alpha-001") {
				t.Fatalf("reference-sourced notice fired on a non-alpha item: %s", f.Statement)
			}
		} else if strings.Contains(f.Statement, "with no declared lens vocabulary match (absence disclosed)") {
			absent++
		}
	}
	if matched == 0 {
		t.Fatalf("declared term matching only the declared identifier fired no vocabulary notice — declared reference is not part of the notice basis")
	}
	if absent == 0 {
		t.Fatalf("items outside the declared term fired no absence disclosure — absence must be disclosed, never fabricated")
	}
	if matched+absent != len(x.Result.Output.Findings) {
		t.Fatalf("every finding must carry either a notice or an absence disclosure")
	}
}

// TestLV1_VocabularyNoticeExplainable — the notice content is a
// deterministic function of the declared vocabulary and the item's declared
// basis text alone: a declared term matched by the basis is disclosed as a
// vocabulary notice; a declared term matched by nothing is disclosed as an
// absence (AC-RL-7 posture — an independent reviewer can explain why two
// lens executions differ from the declared inputs alone).
func TestLV1_VocabularyNoticeExplainable(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-pc-lv1-notice", "realise lens vocabulary notice explainability")
	echo := NewEchoProvider("generation-echo", "v1")

	if len(ws.Items) == 0 {
		t.Fatalf("test fixture admitted no items")
	}
	// A declared term derived from the first admitted item's declared basis
	// text: the same derivation the runtime notice computation performs,
	// exercised here over the declared inputs alone.
	basis := ws.Items[0].Explanation
	if !strings.Contains(strings.ToLower(basis), "disposition") && len(strings.Fields(basis)) == 0 {
		t.Fatalf("fixture basis text carries no usable declared term: %q", basis)
	}
	term := "disposition"
	if strings.Contains(strings.ToLower(basis), "disposition") {
		term = "disposition"
	} else {
		term = strings.ToLower(strings.Fields(basis)[0])
	}

	matching := conditionedPosture(ws, func(c *Conditioning) {
		c.LensVocabularies = []lens.LensVocabulary{{LensID: "lens-notice", Terms: []string{term}}}
	})
	xMatch, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: matching})
	if err != nil {
		t.Fatalf("execute matching-vocabulary provider: %v", err)
	}
	if !strings.Contains(xMatch.Result.Output.Findings[0].Statement, "through lens vocabulary notice lens-notice:"+term) {
		t.Fatalf("matched term not disclosed as a vocabulary notice: %s", xMatch.Result.Output.Findings[0].Statement)
	}

	nonMatching := conditionedPosture(ws, func(c *Conditioning) {
		c.LensVocabularies = []lens.LensVocabulary{{LensID: "lens-notice", Terms: []string{"zzz-unmatchable-term"}}}
	})
	xNone, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: nonMatching})
	if err != nil {
		t.Fatalf("execute non-matching-vocabulary provider: %v", err)
	}
	if !strings.Contains(xNone.Result.Output.Findings[0].Statement, "with no declared lens vocabulary match (absence disclosed)") {
		t.Fatalf("unmatched vocabulary absence not disclosed: %s", xNone.Result.Output.Findings[0].Statement)
	}
	// The two runs differ (AC-RL-3 posture: composition/expression changes
	// outcomes) and both are deterministic on re-execution.
	if xMatch.Result.Digest == xNone.Result.Digest {
		t.Fatalf("different declared vocabularies produced identical documents")
	}
	xMatchAgain, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws, Conditioning: matching})
	if err != nil {
		t.Fatalf("re-execute matching-vocabulary provider: %v", err)
	}
	if xMatchAgain.Result.Digest != xMatch.Result.Digest {
		t.Fatalf("vocabulary-conditioned execution is not deterministic")
	}
}
