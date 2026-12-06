// Understanding Strategy Resolution — the RS-8 surface of the WS-D
// Understanding Generation runtime (AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01;
// DG-10 runtime architecture), authorised by
// AUTHORITY-ECOS-F-15-WS-D-UR-01-DISPOSITION-01 with the canonical
// Understanding Result structure (WS-D-UR-01) as fixed input.
//
// RS-8 resolves the Understanding Strategy that governs a generation
// execution. The strategy pins, per execution:
//
//   - the canonical Understanding Result schema revision (WS-D-UR-01 Group
//     A1) — only the Authority-approved revision `ur-1` is admitted; any
//     other declared revision is refused typed, never coerced;
//   - the strategy-declared vocabularies (WS-D-UR-01 constraint C6):
//     finding classes, proposal classes, status-recommendation classes and
//     relationship types. The UR invents no global taxonomy — vocabulary
//     governance remains with the strategy configuration estate, and the
//     declared membership sets are pinned so that RS-9/RS-10 validation and
//     RS-11/RS-13 candidate construction consume a closed, replayable
//     vocabulary estate.
//
// The strategy is a condition, never a record: no store access, no record
// fields of its own (UR-F1; register revision 18). Fail-closed posture
// (RAT-D-D2): an absent or under-specified strategy declaration is a
// disclosed failure — generation runs under a pinned strategy only, and
// nothing is defaulted or inferred. Determinism (UR-F3): the resolution
// digest is a canonical function of the declared strategy identity, schema
// revision, vocabulary membership sets, the consumed RS-7 goal digest and
// the inherited attribution — no wall-clock time, no ambient state.
package generation

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strconv"

	"github.com/chorais/lattice/internal/store"
)

// URSchemaVersion is the canonical Understanding Result schema revision
// (WS-D-UR-01 Group A1; Authority-approved by
// AUTHORITY-ECOS-F-15-WS-D-UR-01-DISPOSITION-01 §3). The strategy pins this
// revision per execution; unknown revisions are refused, never coerced.
const URSchemaVersion = "ur-1"

// StrategyVocabularies is the strategy-declared vocabulary estate (WS-D-UR-01
// constraint C6). Every class is mandatory, non-empty and unique — a
// strategy that declares no vocabulary cannot validate provider output, and
// a duplicate member would make vocabulary membership ambiguous; both are
// refused typed rather than defaulted or silently deduplicated.
type StrategyVocabularies struct {
	// FindingClasses enumerates the permitted finding classes of the
	// provider §Findings section.
	FindingClasses []string
	// ProposalClasses enumerates the permitted proposal classes of the
	// provider §Proposed Assertions section (the Derived Assertion Proposal
	// payload).
	ProposalClasses []string
	// StatusRecommendationClasses enumerates the permitted status-class
	// recommendations — a recommendation vocabulary, never a decision
	// vocabulary (RAT-D-F2/F3 posture).
	StatusRecommendationClasses []string
	// RelationshipTypes enumerates the permitted relationship types of the
	// provider §Proposed Relationships section.
	RelationshipTypes []string
}

// StrategyDeclaration is the caller-declared strategy the runtime resolves:
// identity, pinned UR schema revision and the declared vocabulary estate.
// The declaration carries no authority: it is configuration consumed by the
// runtime, validated fail-closed before it can govern a generation
// execution.
type StrategyDeclaration struct {
	// ID / Version identify the strategy (declared, never inferred).
	ID      string
	Version string
	// SchemaVersion must name the canonical UR schema revision (URSchemaVersion).
	SchemaVersion string
	// Vocabularies is the declared vocabulary estate (constraint C6).
	Vocabularies StrategyVocabularies
}

// ResolvedStrategy is the RS-8 resolution condition: the pinned strategy
// that governs a generation execution, resolved over a resolved RS-7 goal
// and carried into the Understanding Event through the ratified constructor.
// A condition, never a record.
type ResolvedStrategy struct {
	// ID / Version / SchemaVersion are the pinned strategy identity and UR
	// schema revision.
	ID            string
	Version       string
	SchemaVersion string
	// Vocabularies carries the declared vocabulary estate pinned in sorted
	// canonical order (membership sets; sorted order is part of the digest).
	Vocabularies StrategyVocabularies
	// GoalDigest is the RS-7 → RS-8 lineage pin: the strategy resolves over
	// exactly one resolved reasoning goal (RAT-D-I1).
	GoalDigest string
	// RequestedBy / ExecutedBy / Provider / KnowledgeState are the DP-ID-E
	// attribution and DG-08 DP-ID-C provenance inherited from the consumed
	// goal — one attribution across the generation chain.
	RequestedBy    string
	ExecutedBy     string
	Provider       string
	KnowledgeState string
	// Digest is the canonical resolution digest (UR-F3 determinism).
	Digest string
}

// Carriage renders the strategy into the mapping carried into a
// Understanding Event through understandingevent.WithUnderstandingStrategy —
// the ratified carriage boundary. No key here names a governance-decision
// surface: the strategy pins schema and vocabulary configuration, never
// authority.
func (s *ResolvedStrategy) Carriage() map[string]any {
	return map[string]any{
		"Strategy ID":     s.ID,
		"Version":         s.Version,
		"Schema Version":  s.SchemaVersion,
		"Vocabularies":    vocabularyCarriage(s.Vocabularies),
		"Goal Digest":     s.GoalDigest,
		"Requested By":    s.RequestedBy,
		"Executed By":     s.ExecutedBy,
		"Provider":        s.Provider,
		"Knowledge State": s.KnowledgeState,
		"Digest":          s.Digest,
	}
}

// vocabularyCarriage renders the vocabulary estate in canonical (sorted)
// order — the pinned membership sets, in the order the digest consumed.
func vocabularyCarriage(v StrategyVocabularies) map[string]any {
	return map[string]any{
		"Finding Classes":               stringSlice(v.FindingClasses),
		"Proposal Classes":              stringSlice(v.ProposalClasses),
		"Status Recommendation Classes": stringSlice(v.StatusRecommendationClasses),
		"Relationship Types":            stringSlice(v.RelationshipTypes),
	}
}

// ResolveStrategy resolves the RS-8 Understanding Strategy from a declared
// strategy over a resolved RS-7 reasoning goal. The goal is consumed exactly
// as resolved — RS-8 never re-derives, re-resolves or reopens RS-7.
//
// Refusals (all typed ET-1, fail-closed):
//
//   - nil goal — RS-8 consumes RS-7 exactly as produced (RAT-D-I1).
//   - undeclared identity — a strategy without identity cannot be pinned or
//     attributed (RAT-D-D2 disclosed failure).
//   - unknown schema revision — only the canonical revision is admitted.
//   - empty, blank or duplicate vocabulary members — the vocabulary estate
//     must be a closed, unambiguous membership set.
func ResolveStrategy(goal *ResolvedReasoningGoal, decl StrategyDeclaration) (*ResolvedStrategy, error) {
	if goal == nil {
		return nil, store.ET1("strategy", "", "Reasoning Goal",
			"understanding strategy resolution requires a resolved reasoning goal — RS-8 consumes RS-7 exactly as produced (DG-10; RAT-D-I1)")
	}
	if !trimNonEmpty(decl.ID) {
		return nil, store.ET1("strategy", "", "ID",
			"no understanding strategy is declared — generation runs under a pinned strategy only; the absence is a disclosed failure, never a default (RAT-D-D2)")
	}
	if !trimNonEmpty(decl.Version) {
		return nil, store.ET1("strategy", "", "Version",
			"the declared understanding strategy carries no version — an unpinned strategy cannot be attributed or replayed")
	}
	if decl.SchemaVersion != URSchemaVersion {
		return nil, store.ET1("strategy", "", "Schema Version",
			"the declared UR schema revision "+decl.SchemaVersion+" is not the canonical revision "+URSchemaVersion+
				" (WS-D-UR-01 Group A1) — unknown revisions are refused, never coerced")
	}
	if err := validateVocabularies(decl.Vocabularies); err != nil {
		return nil, err
	}

	s := &ResolvedStrategy{
		ID:             decl.ID,
		Version:        decl.Version,
		SchemaVersion:  decl.SchemaVersion,
		Vocabularies:   pinVocabularies(decl.Vocabularies),
		GoalDigest:     goal.Digest,
		RequestedBy:    goal.RequestedBy,
		ExecutedBy:     goal.ExecutedBy,
		Provider:       goal.Provider,
		KnowledgeState: goal.KnowledgeState,
	}
	s.Digest = strategyDigest(s)
	return s, nil
}

// ReplayStrategy replays a resolved strategy from its declaration and the
// consumed goal: the resolution is re-derived and compared against the
// pinned digest — any divergence is a typed ET-1 replay-drift refusal and
// no fabricated replay state is produced (INV-8 posture; UR-F3).
func ReplayStrategy(goal *ResolvedReasoningGoal, decl StrategyDeclaration, pinnedDigest string) (*ResolvedStrategy, error) {
	s, err := ResolveStrategy(goal, decl)
	if err != nil {
		return nil, err
	}
	if s.Digest != pinnedDigest {
		return nil, store.ET1("strategy-replay", "", "Digest",
			"the replayed understanding strategy does not reproduce the pinned resolution — replay drift is refused; no fabricated replay state is produced (INV-8; UR-F3)")
	}
	return s, nil
}

// validateVocabularies enforces the closed vocabulary estate: every class
// declared, every member non-empty, no duplicates.
func validateVocabularies(v StrategyVocabularies) error {
	for _, vc := range []struct {
		name    string
		members []string
	}{
		{"finding-class", v.FindingClasses},
		{"proposal-class", v.ProposalClasses},
		{"status-recommendation-class", v.StatusRecommendationClasses},
		{"relationship-type", v.RelationshipTypes},
	} {
		if len(vc.members) == 0 {
			return store.ET1("strategy", "", "Vocabularies",
				"the "+vc.name+" vocabulary is undeclared — a strategy that pins no vocabulary cannot validate provider output; the absence is a disclosed failure, never a default (WS-D-UR-01 constraint C6; RAT-D-D2)")
		}
		seen := map[string]bool{}
		for i, m := range vc.members {
			if !trimNonEmpty(m) {
				return store.ET1("strategy", "", "Vocabularies",
					"the "+vc.name+" vocabulary declares an empty member at declared position "+strconv.Itoa(i)+" — blank members are refused, never skipped")
			}
			if seen[m] {
				return store.ET1("strategy", "", "Vocabularies",
					"the "+vc.name+" vocabulary declares duplicate member "+m+" — vocabulary membership sets must be unambiguous; duplicates are refused, never silently deduplicated")
			}
			seen[m] = true
		}
	}
	return nil
}

// pinVocabularies pins the declared vocabulary estate in sorted canonical
// order (membership-set semantics; the sorted order is part of the digest).
func pinVocabularies(v StrategyVocabularies) StrategyVocabularies {
	return StrategyVocabularies{
		FindingClasses:              sortedCopy(v.FindingClasses),
		ProposalClasses:             sortedCopy(v.ProposalClasses),
		StatusRecommendationClasses: sortedCopy(v.StatusRecommendationClasses),
		RelationshipTypes:           sortedCopy(v.RelationshipTypes),
	}
}

// strategyDigest derives the canonical resolution digest: a SHA-256 over the
// pinned identity, schema revision, sorted vocabulary membership sets, the
// consumed goal digest and the inherited attribution — deterministic,
// wall-clock-free (UR-F3).
func strategyDigest(s *ResolvedStrategy) string {
	h := sha256.New()
	writeDigestLine(h, "strategy-id", s.ID)
	writeDigestLine(h, "version", s.Version)
	writeDigestLine(h, "schema-version", s.SchemaVersion)
	for _, vc := range []struct {
		key     string
		members []string
	}{
		{"finding-class", s.Vocabularies.FindingClasses},
		{"proposal-class", s.Vocabularies.ProposalClasses},
		{"status-recommendation-class", s.Vocabularies.StatusRecommendationClasses},
		{"relationship-type", s.Vocabularies.RelationshipTypes},
	} {
		for _, m := range vc.members {
			writeDigestLine(h, vc.key, m)
		}
	}
	writeDigestLine(h, "goal-digest", s.GoalDigest)
	writeDigestLine(h, "requested-by", s.RequestedBy)
	writeDigestLine(h, "executed-by", s.ExecutedBy)
	writeDigestLine(h, "provider", s.Provider)
	writeDigestLine(h, "knowledge-state", s.KnowledgeState)
	return hex.EncodeToString(h.Sum(nil))
}

// sortedCopy returns a sorted copy of the declared members.
func sortedCopy(members []string) []string {
	out := append([]string(nil), members...)
	sort.Strings(out)
	return out
}

// stringSlice renders a vocabulary as a []any carriage sequence.
func stringSlice(members []string) []any {
	out := make([]any, len(members))
	for i, m := range members {
		out[i] = m
	}
	return out
}
