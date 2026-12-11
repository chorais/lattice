// Package pathfinder realises the Pathfinder discovery stewardship service
// (AUTHORITY-ECOS-F-17-WS-G-PATHFINDER-REALISATION-01, WS-G Phase-2
// realisation). Pathfinder stewards discovery, navigation, traversal,
// collection-aware scoping and discovery explanation over the operational
// runtime — without owning understanding formation (internal/perspective,
// internal/lens, internal/generation), governance decisions (the behaviour
// runtime and the registry seam) or registry stewardship.
//
// Layering discipline of record: every estate-facing capability composes
// over the accepted runtime instruments — the DM-1 discovery chain
// (internal/addressing), the B-7 visibility evaluation at access
// (internal/behaviour + internal/semantic), the certified store contract
// (internal/store) and the generated contract layer
// (internal/contract/gen). Pathfinder adds no runtime semantics of its own:
// goal ranking, membership narrowing and traversal are deterministic,
// disclosed, fail-closed narrowings and orderings over governed candidate
// sets. Nothing here bypasses admission, visibility evaluation, governance
// attribution or evidence lineage.
package pathfinder

// Versioning identities of record (VR-1..VR-4,
// AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-02 ADDENDUM-02 §3): every
// Pathfinder surface records which version generated the answer. The
// identities are pinned, declared constants — never derived, never defaulted
// and never silently bumped. A change to any identity is a declared
// interpretation change of the Pathfinder service.
const (
	// DiscoveryVersion (VR-1) identifies the Pathfinder discovery
	// interpretation in force: goal ranking and membership narrowing over
	// the governed DM-1 chain candidate set.
	DiscoveryVersion = "PF-DV-1"

	// RuntimeVersion (VR-1) identifies the Pathfinder runtime surface
	// generation of record.
	RuntimeVersion = "PF-RV-1"

	// TraversalVersion (VR-2) identifies the traversal semantics in force:
	// depth-bounded deterministic breadth-first traversal over admissible
	// FA-RELATIONSHIP participants.
	TraversalVersion = "PF-TR-1"

	// RelationshipInterpretationVersion (VR-2) identifies the relationship
	// participation interpretation in force — the participation vocabulary
	// and hop-admissibility rules below.
	RelationshipInterpretationVersion = "PF-RIV-1"

	// ScopeVersion (VR-3) identifies the collection-scope and
	// membership-determination interpretation in force.
	ScopeVersion = "PF-SV-1"

	// ExplanationVersion (VR-4) identifies the explanation reconstruction
	// interpretation in force.
	ExplanationVersion = "PF-EV-1"
)

// RegisterRevision is the register revision in force on every realised
// estate of record (the pinned rev-18 baseline; the discovery executor
// enforces the same revision fail-closed).
const RegisterRevision = 18

// ParticipationVocabulary is the relationship-type participation vocabulary
// of record (PF-RIV-1; G-3). No register-declared relationship-type
// vocabulary exists yet: the FA-RELATIONSHIP Type field is validated only as
// a non-empty scalar (ADR-0118 as realised), and relationship-type
// vocabulary generation remains deferred. The vocabulary of record is
// therefore pinned and versioned here, derived deterministically from the
// two accepted code vocabularies of the runtime — the generation strategy
// vocabulary {Supports, Contradicts} (internal/generation, pinned in
// ValidateUnderstandingResult) united with the lens vocabulary {supports,
// contradicts, corroborates, challenges, derived-from} (the accepted lens
// corpus vocabulary) — canonicalised to title case. Membership in this
// vocabulary is enforced at the Pathfinder boundary: traversal hops of a
// type outside the vocabulary are rejected with a disclosed explanation, and
// relationship-type filter values outside the vocabulary are refused
// (PF-E101). A future register-declared vocabulary supersedes this pin
// through a declared relationship-interpretation version change — never a
// silent widening.
var ParticipationVocabulary = []string{
	"Supports",
	"Contradicts",
	"Corroborates",
	"Challenges",
	"Derived-From",
}

// VocabularyVersion discloses the derivation basis of the participation
// vocabulary of record.
const VocabularyVersion = "strategy-vocabulary ∪ lens-vocabulary, canonicalised (PF-RIV-1)"

// MaxTraversalDepth is the traversal depth bound of record: unbounded
// traversal is refused by design (PF-E105 beyond this bound).
const MaxTraversalDepth = 8

// canonicalRelationshipType reports the canonical participation-vocabulary
// entry matching a declared relationship type case-insensitively, or "" when
// the type is outside the vocabulary of record.
func canonicalRelationshipType(t string) string {
	for _, v := range ParticipationVocabulary {
		if equalFoldASCII(v, t) {
			return v
		}
	}
	return ""
}

// equalFoldASCII is a case-insensitive ASCII comparison (deterministic, no
// locale dependence).
func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if 'A' <= ca && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if 'A' <= cb && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
