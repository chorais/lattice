// RS-8 Understanding Strategy Resolution verification suite — Golden
// behaviour, Dark disclosed failures and refusal postures (WS-D Verification
// Matrix, AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-01).
package generation

import (
	"fmt"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/understandingevent"
)

// TestRS8StrategyResolutionGolden — Golden (RAT-D-G2): the strategy resolves
// over exactly one resolved RS-7 goal, pins the canonical UR schema revision
// and the declared vocabularies in sorted canonical order, inherits the
// generation attribution, and digests deterministically (UR-F3).
func TestRS8StrategyResolutionGolden(t *testing.T) {
	_, goal := resolveGoalOverChain(t, "fa-perspective-d-g2", "realise understanding generation")
	decl := testStrategyDeclaration()

	s, err := ResolveStrategy(goal, decl)
	if err != nil {
		t.Fatalf("resolve strategy: %v", err)
	}
	if s.ID != decl.ID || s.Version != decl.Version {
		t.Fatalf("strategy identity rewritten: %s@%s", s.ID, s.Version)
	}
	if s.SchemaVersion != URSchemaVersion {
		t.Fatalf("strategy schema revision not pinned to %s: %s", URSchemaVersion, s.SchemaVersion)
	}
	// Vocabularies pinned as sorted membership sets (constraint C6).
	if got := fmt.Sprint(s.Vocabularies.FindingClasses); got != "[Anomaly Procedural Structural]" {
		t.Fatalf("finding classes not canonically pinned: %s", got)
	}
	if got := fmt.Sprint(s.Vocabularies.StatusRecommendationClasses); got != "[Adopt Discard Hold]" {
		t.Fatalf("status-recommendation classes not canonically pinned: %s", got)
	}
	// Declared order is not mutated in the declaration itself.
	if decl.Vocabularies.FindingClasses[0] != "Structural" {
		t.Fatalf("resolution mutated the declaration: %v", decl.Vocabularies.FindingClasses)
	}
	if s.GoalDigest != goal.Digest {
		t.Fatalf("strategy does not pin the consumed goal digest: %s vs %s", s.GoalDigest, goal.Digest)
	}
	if s.RequestedBy != goal.RequestedBy || s.ExecutedBy != goal.ExecutedBy || s.Provider != goal.Provider || s.KnowledgeState != goal.KnowledgeState {
		t.Fatalf("strategy attribution not inherited from the goal: %+v", s)
	}
	if s.Digest == "" {
		t.Fatalf("strategy digest empty")
	}

	// Determinism: identical inputs reproduce the identical digest (UR-F3).
	again, err := ResolveStrategy(goal, decl)
	if err != nil {
		t.Fatalf("re-resolve strategy: %v", err)
	}
	if again.Digest != s.Digest {
		t.Fatalf("strategy digest not deterministic: %s vs %s", again.Digest, s.Digest)
	}

	// Replay: the pinned digest replays without drift; divergence refuses.
	if _, err := ReplayStrategy(goal, decl, s.Digest); err != nil {
		t.Fatalf("strategy replay refused a faithful resolution: %v", err)
	}
	_, err = ReplayStrategy(goal, decl, s.Digest+"ff")
	wantET1(t, err, "strategy replay drift")
	if !strings.Contains(err.Error(), "replay drift") {
		t.Fatalf("replay drift refusal undisclosed: %v", err)
	}
}

// TestRS8D2MissingStrategyDisclosedFailure — Dark D2 (WS-D ADDENDUM-01 §5):
// an undeclared strategy is a disclosed typed failure — generation runs
// under a pinned strategy only, and nothing is defaulted or inferred.
func TestRS8D2MissingStrategyDisclosedFailure(t *testing.T) {
	_, goal := resolveGoalOverChain(t, "fa-perspective-d-d2", "realise understanding generation")

	_, err := ResolveStrategy(goal, StrategyDeclaration{})
	wantET1(t, err, "missing strategy")
	if !strings.Contains(err.Error(), "RAT-D-D2") || !strings.Contains(err.Error(), "never a default") {
		t.Fatalf("missing-strategy refusal not disclosed as such: %v", err)
	}

	decl := testStrategyDeclaration()
	decl.Version = ""
	_, err = ResolveStrategy(goal, decl)
	wantET1(t, err, "unversioned strategy")
}

// TestRS8NilGoalRefused — RS-8 consumes RS-7 exactly as produced; no goal,
// no strategy.
func TestRS8NilGoalRefused(t *testing.T) {
	_, err := ResolveStrategy(nil, testStrategyDeclaration())
	wantET1(t, err, "nil goal")
}

// TestRS8UnknownSchemaRevisionRefused — only the canonical UR schema
// revision is admitted; unknown revisions are refused, never coerced
// (WS-D-UR-01 Group A1).
func TestRS8UnknownSchemaRevisionRefused(t *testing.T) {
	_, goal := resolveGoalOverChain(t, "fa-perspective-d-schema", "realise understanding generation")
	decl := testStrategyDeclaration()
	decl.SchemaVersion = "ur-2"
	_, err := ResolveStrategy(goal, decl)
	wantET1(t, err, "unknown schema revision")
	if !strings.Contains(err.Error(), URSchemaVersion) || !strings.Contains(err.Error(), "never coerced") {
		t.Fatalf("schema-revision refusal not disclosed: %v", err)
	}
}

// TestRS8VocabularyFloors — the vocabulary estate must be a closed,
// unambiguous membership set: every class declared, every member non-empty,
// no duplicates (constraint C6; RAT-D-D2 lineage).
func TestRS8VocabularyFloors(t *testing.T) {
	_, goal := resolveGoalOverChain(t, "fa-perspective-d-vocab", "realise understanding generation")

	cases := []struct {
		name   string
		mutate func(*StrategyVocabularies)
	}{
		{"no finding classes", func(v *StrategyVocabularies) { v.FindingClasses = nil }},
		{"no proposal classes", func(v *StrategyVocabularies) { v.ProposalClasses = nil }},
		{"no status-recommendation classes", func(v *StrategyVocabularies) { v.StatusRecommendationClasses = nil }},
		{"no relationship types", func(v *StrategyVocabularies) { v.RelationshipTypes = nil }},
		{"blank member", func(v *StrategyVocabularies) { v.FindingClasses = []string{"Structural", "   "} }},
		{"duplicate member", func(v *StrategyVocabularies) { v.ProposalClasses = []string{"Primary", "Primary"} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decl := testStrategyDeclaration()
			tc.mutate(&decl.Vocabularies)
			_, err := ResolveStrategy(goal, decl)
			wantET1(t, err, tc.name)
			if !strings.Contains(err.Error(), "Vocabularies") {
				t.Fatalf("%s refusal does not name the vocabulary estate: %v", tc.name, err)
			}
		})
	}
}

// TestRS8CarriageIntoEvent — the resolved strategy enters a Understanding
// Event only through the ratified constructor; the carried mapping is
// exactly the strategy's carriage, and a nil strategy refuses typed.
func TestRS8CarriageIntoEvent(t *testing.T) {
	_, goal := resolveGoalOverChain(t, "fa-perspective-d-carry-s", "realise understanding generation")
	s, err := ResolveStrategy(goal, testStrategyDeclaration())
	if err != nil {
		t.Fatalf("resolve strategy: %v", err)
	}

	e, err := understandingevent.NewEvent("fa-understanding-event-d-carry-s")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	e, err = CarryStrategy(e, s)
	if err != nil {
		t.Fatalf("carry strategy: %v", err)
	}
	if len(e.UnderstandingStrategy) != len(s.Carriage()) {
		t.Fatalf("carried strategy mapping mismatch: %d keys", len(e.UnderstandingStrategy))
	}
	for k, v := range s.Carriage() {
		if k == "Vocabularies" {
			carried, ok := e.UnderstandingStrategy[k].(map[string]any)
			if !ok || len(carried) != 4 {
				t.Fatalf("carried vocabulary estate mismatch: %+v", e.UnderstandingStrategy[k])
			}
			want := v.(map[string]any)
			for vk, vv := range want {
				if fmt.Sprint(carried[vk]) != fmt.Sprint(vv) {
					t.Fatalf("carried vocabulary class %q diverges: %v vs %v", vk, carried[vk], vv)
				}
			}
			continue
		}
		if e.UnderstandingStrategy[k] != v {
			t.Fatalf("carried strategy key %q diverges: %v vs %v", k, e.UnderstandingStrategy[k], v)
		}
	}

	// Nil strategy refuses typed — nothing empty is carried.
	_, err = CarryStrategy(e, nil)
	wantET1(t, err, "nil strategy carriage")
}
