// RS-10 Understanding Result verification suite: the provider-output
// validation boundaries of the WS-D generation runtime (ECOS-F:15 WS-D;
// AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-01 §4/§6), under the
// WS-D-UR-01 canonical structure as fixed input.
//
// Covered: the golden validation posture (nine-section contract validated
// into the four-group condition, deterministic digests), the schema-revision
// floor, the strategy-vocabulary floors (constraint C6), the anchoring and
// quotation-only evidence floors (visibility bypass refusal, RAT-D-F7
// posture; INV-8-20), the ordinal-integrity floor (C2-F3 posture), the
// reserved-governance-key refusal (RAT-D-F1 posture), the
// optional-means-optional confidence floor, the disclosed empty posture
// (RAT-D-D3) and replay (byte-identical reproduction; drift refusal).
package generation

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
)

// echoOutput produces the deterministic echo document over a resolved
// generation intent.
func echoOutput(t *testing.T, ws *perspective.WorkingSet, g *ResolvedReasoningGoal, s *ResolvedStrategy) ProviderOutput {
	t.Helper()
	out, err := NewEchoProvider("generation-echo", "v1").Execute(ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("echo provider execute: %v", err)
	}
	return out
}

// emptyOutput returns a schema-valid provider document that interprets
// nothing — the disclosed empty posture (RAT-D-D3).
func emptyOutput() ProviderOutput {
	return ProviderOutput{
		SchemaVersion:  URSchemaVersion,
		Summary:        "Empty interpretation: the provider found nothing to interpret over the admitted estate.",
		ReasoningTrace: []string{"RS-9 provider execution produced no findings and no proposals"},
		Explanation:    "Disclosed empty posture: the result records its emptiness and no proposal is fabricated over it (RAT-D-D3).",
	}
}

// TestRS10ResultGolden — the nine-section echo document validates into the
// four-group Understanding Result condition: lineage pinned, provider
// content carried exactly as emitted, governance context declared,
// validation outcome disclosed, and the digest a deterministic function of
// the declared inputs (identical inputs, identical digest — UR-F3).
func TestRS10ResultGolden(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-r-golden", "realise understanding generation")
	out := echoOutput(t, ws, g, s)

	r, err := ValidateUnderstandingResult(out, s, g, ws)
	if err != nil {
		t.Fatalf("validate understanding result: %v", err)
	}
	if r.SchemaVersion != URSchemaVersion {
		t.Fatalf("result schema unpinned: %s", r.SchemaVersion)
	}
	if r.GoalDigest != g.Digest || r.StrategyDigest != s.Digest || r.WorkingSetDigest != ws.Digest {
		t.Fatalf("result lineage unpinned: %s/%s/%s", r.GoalDigest, r.StrategyDigest, r.WorkingSetDigest)
	}
	if len(r.Output.Findings) != len(ws.Items) || len(r.Output.Evidence) != len(ws.Items) ||
		len(r.Output.ProposedAssertions) != len(ws.Items) {
		t.Fatalf("echo document does not cover the admitted estate: %d findings / %d evidence / %d proposals over %d items",
			len(r.Output.Findings), len(r.Output.Evidence), len(r.Output.ProposedAssertions), len(ws.Items))
	}
	if r.Empty() {
		t.Fatalf("populated result reports the empty posture")
	}
	if !strings.Contains(r.ValidationOutcome, "Valid") || !strings.Contains(r.ValidationOutcome, "confidence recommendations absent") {
		t.Fatalf("validation outcome does not disclose the validated estate: %q", r.ValidationOutcome)
	}
	if r.GovernanceContext != governanceContext {
		t.Fatalf("governance context not declared: %q", r.GovernanceContext)
	}
	// Vocabulary membership: every emitted class is a strategy-declared member.
	for _, f := range r.Output.Findings {
		if !vocabularyMember(s.Vocabularies.FindingClasses, f.Class) {
			t.Fatalf("finding class %q outside the declared vocabulary", f.Class)
		}
	}
	for _, p := range r.Output.ProposedAssertions {
		if !vocabularyMember(s.Vocabularies.ProposalClasses, p.Class) ||
			!vocabularyMember(s.Vocabularies.StatusRecommendationClasses, p.StatusRecommendation) {
			t.Fatalf("proposal %q/%q outside the declared vocabularies", p.Class, p.StatusRecommendation)
		}
	}

	// Determinism: identical inputs reproduce a byte-identical digest.
	r2, err := ValidateUnderstandingResult(out, s, g, ws)
	if err != nil {
		t.Fatalf("revalidate understanding result: %v", err)
	}
	if r2.Digest != r.Digest || r2.ValidationOutcome != r.ValidationOutcome {
		t.Fatalf("validation is not deterministic: %s vs %s", r2.Digest, r.Digest)
	}

	// The result condition self-explains (MC14-F1 posture).
	c := r.Carriage()
	for _, key := range []string{"Schema Version", "Goal Digest", "Strategy Digest", "Working Set Digest",
		"Governance Context", "Validation Outcome", "Digest"} {
		if v, ok := c[key]; !ok || v == "" || v == nil {
			t.Fatalf("result carriage does not explain %q: %+v", key, c)
		}
	}
}

// TestRS10SchemaRevisionRefused — a provider document declaring an unknown
// UR schema revision is refused, never coerced (WS-D-UR-01 Group A1).
func TestRS10SchemaRevisionRefused(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-r-schema", "realise understanding generation")
	out := echoOutput(t, ws, g, s)
	out.SchemaVersion = "ur-2"
	_, err := ValidateUnderstandingResult(out, s, g, ws)
	wantET1(t, err, "unknown schema revision")
	if !strings.Contains(err.Error(), "ur-2") || !strings.Contains(err.Error(), "ur-1") {
		t.Fatalf("refusal does not name both revisions: %v", err)
	}
}

// TestRS10VocabularyFloors — every class a provider emits must be a member
// of the strategy-declared vocabulary estate (WS-D-UR-01 constraint C6); no
// global taxonomy exists.
func TestRS10VocabularyFloors(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-r-vocab", "realise understanding generation")

	t.Run("finding class", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.Findings[0].Class = "Unclassified"
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "unknown finding class")
	})
	t.Run("proposal class", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.ProposedAssertions[0].Class = "Unclassified"
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "unknown proposal class")
	})
	t.Run("status recommendation", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.ProposedAssertions[0].StatusRecommendation = "Ratified"
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "unknown status recommendation")
		if !strings.Contains(err.Error(), "recommendation vocabulary, never a decision vocabulary") {
			t.Fatalf("refusal does not carry the recommendation posture: %v", err)
		}
	})
	t.Run("relationship type", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.ProposedRelationships = append(out.ProposedRelationships, ProviderRelationshipProposal{
			Ordinal: 0, Type: "Unrelated", SubjectEvidenceOrdinal: 0, ObjectEvidenceOrdinal: 0, Statement: "echo relationship",
		})
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "unknown relationship type")
	})
}

// TestRS10AnchoringFloors — evidence resolves to admitted working-set
// references only (a reference outside the working set is a visibility
// bypass and is refused, RAT-D-F7 posture), is quotation-only, never
// locator-bearing (INV-8-20), and every finding and proposal anchors to it.
func TestRS10AnchoringFloors(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-r-anchor", "realise understanding generation")

	t.Run("visibility bypass", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.Evidence = append(out.Evidence, ProviderEvidence{
			Ordinal:   len(out.Evidence),
			Reference: gen.RecordReference{TargetClass: "FA-ASSERTION", Identifier: "asrt-not-admitted"},
			Quote:     "quoted from outside the admitted estate",
		})
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "non-admitted evidence reference")
		if !strings.Contains(err.Error(), "visibility bypass") {
			t.Fatalf("refusal does not name the visibility bypass: %v", err)
		}
	})
	t.Run("quotation-only", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.Evidence[0].Quote = ""
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "blank evidence quotation")
	})
	t.Run("locator-bearing reference", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.Evidence[0].Reference.Locator = &gen.RecordLocator{}
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "locator-bearing evidence reference")
	})
	t.Run("unanchored finding", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.Findings[0].EvidenceOrdinals = nil
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "unanchored finding")
	})
	t.Run("out-of-range citation", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.Findings[0].EvidenceOrdinals = []int{99}
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "out-of-range evidence citation")
	})
}

// TestRS10OrdinalIntegrity — ordinals are 0-based contiguous in declared
// order (the WS-C-2 declared posture, C2-F3).
func TestRS10OrdinalIntegrity(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-r-ordinal", "realise understanding generation")

	t.Run("finding ordinal", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.Findings[0].Ordinal = 1
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "non-contiguous finding ordinal")
	})
	t.Run("evidence ordinal", func(t *testing.T) {
		out := echoOutput(t, ws, g, s)
		out.Evidence[0].Ordinal = 5
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "non-contiguous evidence ordinal")
	})
}

// TestRS10ReservedGovernanceKeysRefused — a provider recommendation naming a
// governance-decision surface is a provider attempt to create authority and
// is refused (WS-D-UR-01 UR-2; RAT-D-F1 posture).
func TestRS10ReservedGovernanceKeysRefused(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-r-authority", "realise understanding generation")
	for _, key := range []string{"Canonical Confidence", "Fact Status", "Visibility Classification", "Approval State", "Authority"} {
		out := echoOutput(t, ws, g, s)
		out.ConfidenceRecommendations = append(out.ConfidenceRecommendations,
			ProviderConfidenceRecommendation{Key: key, Recommendation: "0.99"})
		_, err := ValidateUnderstandingResult(out, s, g, ws)
		wantET1(t, err, "reserved governance key "+key)
		if !strings.Contains(err.Error(), "RAT-D-F1") {
			t.Fatalf("refusal for %q does not name the RAT-D-F1 posture: %v", key, err)
		}
	}
}

// TestRS10OptionalMeansOptionalConfidence — a producer confidence
// recommendation is optional-means-optional: absent remains absent, and a
// present-but-blank recommendation is refused (DP-DA-G/ACM-4 posture).
func TestRS10OptionalMeansOptionalConfidence(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-r-confidence", "realise understanding generation")
	out := echoOutput(t, ws, g, s)
	blank := ""
	out.ProposedAssertions[0].ProducerConfidenceRecommendation = &blank
	_, err := ValidateUnderstandingResult(out, s, g, ws)
	wantET1(t, err, "blank producer confidence recommendation")
}

// TestRS10EmptyResultDisclosed — a provider result with no findings and no
// proposals is a disclosed valid posture: the result records its emptiness
// and nothing is fabricated over it (RAT-D-D3).
func TestRS10EmptyResultDisclosed(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-r-empty", "realise understanding generation")
	r, err := ValidateUnderstandingResult(emptyOutput(), s, g, ws)
	if err != nil {
		t.Fatalf("validate empty result: %v", err)
	}
	if !r.Empty() {
		t.Fatalf("empty result not disclosed as empty")
	}
	if len(r.Output.ProposedAssertions) != 0 || len(r.Output.ProposedRelationships) != 0 {
		t.Fatalf("proposals fabricated over an empty interpretation")
	}
	if !strings.Contains(r.ValidationOutcome, "empty interpretation (disclosed") ||
		!strings.Contains(r.ValidationOutcome, "RAT-D-D3") {
		t.Fatalf("empty posture not disclosed in the validation outcome: %q", r.ValidationOutcome)
	}
}

// TestRS10ReplayReproduces — replay re-derives the validation and reproduces
// the pinned digest byte-identically; any divergence is a typed replay-drift
// refusal and no fabricated replay state is produced (UR-F3; RAT-D-F5/F6
// posture).
func TestRS10ReplayReproduces(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-r-replay", "realise understanding generation")
	out := echoOutput(t, ws, g, s)
	r, err := ValidateUnderstandingResult(out, s, g, ws)
	if err != nil {
		t.Fatalf("validate understanding result: %v", err)
	}

	r2, err := ReplayUnderstandingResult(out, s, g, ws, r.Digest)
	if err != nil {
		t.Fatalf("replay understanding result: %v", err)
	}
	if r2.Digest != r.Digest {
		t.Fatalf("replay drift: %s vs %s", r2.Digest, r.Digest)
	}

	_, err = ReplayUnderstandingResult(out, s, g, ws, "pinned-divergent-digest")
	wantET1(t, err, "replay drift")
	if !store.IsET1(err) || !strings.Contains(err.Error(), "replay drift") {
		t.Fatalf("drift refusal does not disclose the posture: %v", err)
	}
}
