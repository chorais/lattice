// RL-2 Lens Conditioning Resolution verification suite
// (AUTHORITY-ECOS-F-16-LRV2-LENS-REALISATION-02, ADDENDUM-01 §2 RL2-P2):
// the resolved conditioning carriage is a deterministic canonical projection
// of the declared lens records of record (UR-F3), fail-closed over every
// declared surface (RL1 §13 posture carried forward), and vocabulary-gated so
// the structural-only posture of every recorded pre-RL-1 lens run is preserved
// byte-identically (RL1 §11 architecture protection).
package lens

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
)

// conditioningFixture builds loaded lens records directly over the declared
// surfaces of record — no store, no derivation: the declared record is the
// only input (condition, never record).
func conditioningFixture() []*Loaded {
	return []*Loaded{
		{Record: gen.Lens{
			Id:      "lens-governance",
			Version: "v1",
			Purpose: "Render governance concerns salient: authority, stewardship and lineage before performance.",
			Scope: map[string]any{
				"note":        "Scope",
				"stewardship": true,
				"authority":   true,
			},
			GovernanceRules: map[string]any{
				"note":    "Governance Rules",
				"lineage": true,
			},
			Vocabulary: []gen.RecordReference{
				{TargetClass: VocabularyTermTargetClass, Identifier: "authority"},
				{TargetClass: VocabularyTermTargetClass, Identifier: "stewardship"},
				{TargetClass: VocabularyTermTargetClass, Identifier: "lineage"},
			},
		}},
		{Record: gen.Lens{
			Id:      "lens-discovery",
			Version: "v2",
			Purpose: "Render discovery pathways salient: traversal and navigation before retention.",
			Scope:   map[string]any{"note": "Scope"},
			GovernanceRules: map[string]any{
				"note":       "Governance Rules",
				"navigation": true,
			},
			Vocabulary: []gen.RecordReference{
				{TargetClass: VocabularyTermTargetClass, Identifier: "traversal"},
				{TargetClass: VocabularyTermTargetClass, Identifier: "navigation"},
			},
		}},
	}
}

// TestRL2_ConditioningResolutionDeterministic — the resolved carriage and its
// digest are deterministic functions of the declared records alone (UR-F3):
// identical records resolve identical entries and an identical digest.
func TestRL2_ConditioningResolutionDeterministic(t *testing.T) {
	first, err := ResolveConditioning(conditioningFixture())
	if err != nil {
		t.Fatalf("resolve conditioning: %v", err)
	}
	second, err := ResolveConditioning(conditioningFixture())
	if err != nil {
		t.Fatalf("re-resolve conditioning: %v", err)
	}
	if len(first) != 2 || len(second) != 2 {
		t.Fatalf("expected two conditioning entries, got %d and %d", len(first), len(second))
	}
	for i := range first {
		if first[i].LensID != second[i].LensID || first[i].Version != second[i].Version ||
			first[i].ReasoningEmphasis != second[i].ReasoningEmphasis ||
			strings.Join(first[i].DomainSalience, "\x00") != strings.Join(second[i].DomainSalience, "\x00") ||
			strings.Join(first[i].ExplanationEmphasis, "\x00") != strings.Join(second[i].ExplanationEmphasis, "\x00") ||
			strings.Join(first[i].Concepts, "\x00") != strings.Join(second[i].Concepts, "\x00") {
			t.Fatalf("entry %d is not a deterministic projection of the declared record: %+v vs %+v", i, first[i], second[i])
		}
	}
	if ConditioningDigest(first) != ConditioningDigest(second) {
		t.Fatalf("conditioning digest is not deterministic over identical declared records")
	}
}

// TestRL2_ConditioningCanonicalProjection — every carriage field is the
// declared record surface consumed exactly as declared: Purpose verbatim
// (trimmed), Scope and GovernanceRules mapping keys canonically sorted, and
// vocabulary term identifiers in declared record order and declared term order
// — never re-ordered, defaulted or de-duplicated.
func TestRL2_ConditioningCanonicalProjection(t *testing.T) {
	entries, err := ResolveConditioning(conditioningFixture())
	if err != nil {
		t.Fatalf("resolve conditioning: %v", err)
	}
	g := entries[0]
	if g.LensID != "lens-governance" || g.Version != "v1" {
		t.Fatalf("identity of record not carried: %+v", g)
	}
	if g.ReasoningEmphasis != "Render governance concerns salient: authority, stewardship and lineage before performance." {
		t.Fatalf("declared Purpose not carried verbatim: %q", g.ReasoningEmphasis)
	}
	if strings.Join(g.DomainSalience, ",") != "authority,note,stewardship" {
		t.Fatalf("declared Scope mapping keys not canonically sorted: %v", g.DomainSalience)
	}
	if strings.Join(g.ExplanationEmphasis, ",") != "lineage,note" {
		t.Fatalf("declared GovernanceRules mapping keys not canonically sorted: %v", g.ExplanationEmphasis)
	}
	if strings.Join(g.Concepts, ",") != "authority,stewardship,lineage" {
		t.Fatalf("declared vocabulary terms not carried in declared order: %v", g.Concepts)
	}
	d := entries[1]
	if strings.Join(d.DomainSalience, ",") != "note" {
		t.Fatalf("singleton mapping key not carried: %v", d.DomainSalience)
	}
	if strings.Join(d.ExplanationEmphasis, ",") != "navigation,note" {
		t.Fatalf("declared GovernanceRules mapping keys not canonically sorted: %v", d.ExplanationEmphasis)
	}
	if strings.Join(d.Concepts, ",") != "traversal,navigation" {
		t.Fatalf("declared vocabulary terms not carried in declared order: %v", d.Concepts)
	}
}

// TestRL2_ConditioningVocabularyGating — a lens record with no declared
// Vocabulary contributes no carriage entry: the structural-only posture of
// every recorded pre-RL-1 lens run is preserved (RL1 §11 architecture
// protection), and a mixed chain resolves entries only for the
// vocabulary-carrying lenses in declared record order.
func TestRL2_ConditioningVocabularyGating(t *testing.T) {
	structuralOnly := &Loaded{Record: gen.Lens{
		Id:      "lens-iv-elevate",
		Version: "v1",
		Purpose: "Elevate structural compliance concerns.",
		Scope:   map[string]any{"note": "Scope"},
	}}
	entries, err := ResolveConditioning([]*Loaded{structuralOnly})
	if err != nil {
		t.Fatalf("resolve conditioning over structural-only lens: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("structural-only lens resolved a conditioning carriage — the recorded pre-RL-1 posture is not preserved (RL1 §11)")
	}
	if ConditioningDigest(entries) != ConditioningDigest(nil) {
		t.Fatalf("empty carriage digest differs from nil carriage digest")
	}
	mixed, err := ResolveConditioning(append([]*Loaded{structuralOnly}, conditioningFixture()...))
	if err != nil {
		t.Fatalf("resolve conditioning over mixed chain: %v", err)
	}
	if len(mixed) != 2 {
		t.Fatalf("mixed chain resolved %d entries; the structural-only lens must contribute none", len(mixed))
	}
	if mixed[0].LensID != "lens-governance" || mixed[1].LensID != "lens-discovery" {
		t.Fatalf("vocabulary-carrying entries not resolved in declared record order: %+v", mixed)
	}
}

// TestRL2_ConditioningFailClosed — every declared-surface defect is refused
// (RL1 §13 posture carried forward): a nil record, an empty declared Purpose
// on a conditioning-carrying lens, a vocabulary reference typed to any other
// target class, and an empty declared term are all CONDITIONING FAILURES —
// never repaired, defaulted or silently dropped.
func TestRL2_ConditioningFailClosed(t *testing.T) {
	if _, err := ResolveConditioning([]*Loaded{nil}); err == nil || !strings.Contains(err.Error(), "CONDITIONING FAILURE") {
		t.Fatalf("nil record accepted: %v", err)
	}
	vocab := []gen.RecordReference{{TargetClass: VocabularyTermTargetClass, Identifier: "authority"}}

	emptyPurpose := &Loaded{Record: gen.Lens{Id: "lens-x", Version: "v1", Vocabulary: vocab}}
	if _, err := ResolveConditioning([]*Loaded{emptyPurpose}); err == nil || !strings.Contains(err.Error(), "CONDITIONING FAILURE") {
		t.Fatalf("empty declared Purpose accepted: %v", err)
	}

	wrongClass := &Loaded{Record: gen.Lens{
		Id: "lens-x", Version: "v1", Purpose: "p",
		Vocabulary: []gen.RecordReference{{TargetClass: "FA-ASSERTION", Identifier: "authority"}},
	}}
	if _, err := ResolveConditioning([]*Loaded{wrongClass}); err == nil || !strings.Contains(err.Error(), "CONDITIONING FAILURE") {
		t.Fatalf("vocabulary reference typed outside %s accepted: %v", VocabularyTermTargetClass, err)
	}

	emptyTerm := &Loaded{Record: gen.Lens{
		Id: "lens-x", Version: "v1", Purpose: "p",
		Vocabulary: []gen.RecordReference{{TargetClass: VocabularyTermTargetClass, Identifier: "  "}},
	}}
	if _, err := ResolveConditioning([]*Loaded{emptyTerm}); err == nil || !strings.Contains(err.Error(), "CONDITIONING FAILURE") {
		t.Fatalf("empty declared term accepted: %v", err)
	}
}

// TestRL2_ConditioningDigestStabilityAndDivergence — the digest is stable over
// identical declared carriages and diverges over any changed declared surface:
// reasoning emphasis, domain salience, explanation emphasis and concepts each
// enter the digest as declared inputs (RL-2 §3 replay posture).
func TestRL2_ConditioningDigestStabilityAndDivergence(t *testing.T) {
	base, err := ResolveConditioning(conditioningFixture())
	if err != nil {
		t.Fatalf("resolve conditioning: %v", err)
	}
	baseDigest := ConditioningDigest(base)

	changedPurpose := conditioningFixture()
	changedPurpose[0].Record.Purpose = "Render operational concerns salient."
	entries, err := ResolveConditioning(changedPurpose)
	if err != nil {
		t.Fatalf("resolve changed-purpose conditioning: %v", err)
	}
	if ConditioningDigest(entries) == baseDigest {
		t.Fatalf("changed declared Purpose left the conditioning digest unchanged")
	}

	changedTerms := conditioningFixture()
	changedTerms[0].Record.Vocabulary[0].Identifier = "recovery"
	entries, err = ResolveConditioning(changedTerms)
	if err != nil {
		t.Fatalf("resolve changed-terms conditioning: %v", err)
	}
	if ConditioningDigest(entries) == baseDigest {
		t.Fatalf("changed declared vocabulary terms left the conditioning digest unchanged")
	}

	changedScope := conditioningFixture()
	changedScope[1].Record.Scope["recovery"] = true
	entries, err = ResolveConditioning(changedScope)
	if err != nil {
		t.Fatalf("resolve changed-scope conditioning: %v", err)
	}
	if ConditioningDigest(entries) == baseDigest {
		t.Fatalf("changed declared Scope surface left the conditioning digest unchanged")
	}

	if again := ConditioningDigest(base); again != baseDigest {
		t.Fatalf("conditioning digest is not stable over the resolved carriage")
	}
}
