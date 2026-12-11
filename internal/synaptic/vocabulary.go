// vocabulary.go — governed relationship vocabulary of record (WSG-SYNP3,
// AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-05 Stage 2).
//
// The vocabulary is governance-owned language (ADR-0124 D-3: Synaptic may
// propose, Governance decides): this file holds the canonical members, the
// declared alias map and the retired set of record. Normalisation is a pure,
// deterministic, case-insensitive resolution — nothing is invented, nothing is
// silently widened: an unknown spelling is NOT a member and is disclosed as
// requiring vocabulary review (SYNP3-T2); a retired spelling AUTO REJECTS
// (SYNP3-T3).
//
// Reconciliation posture of record (D4 vocabulary reconciliation): the
// canonical set below is the union of —
//
//   - the Implementation-05 commission vocabulary,
//   - the pathfinder participation pin {Supports, Contradicts, Corroborates,
//     Challenges, Derived-From} (PFR estate consumption posture), and
//   - the F:3 §9 relationship-class core.
//
// so that every producer and consumer of record resolves to one language.
package synaptic

import (
	"sort"
	"strings"
)

// CanonicalVocabulary is the canonical relationship vocabulary of record
// (vocabulary version VocabularyOfRecord). Membership is exact-match;
// spelling variants resolve through the declared alias map.
var CanonicalVocabulary = []string{
	// Core relationship classes (F:3 §9; Implementation-05 act).
	"Supports",
	"Contradicts",
	"Corroborates",
	"Challenges",
	"Derived-From",
	"Causes",
	"Depends-On",
	"Influences",
	"Supersedes",
	"Related-To",
	// Extended classes of record (commission vocabulary ∪ pathfinder pin
	// reconciliation; D4 reconciliation note).
	"Contains",
	"References",
	"Governs",
	// Negation family (A1 CE-2 competing claims; explicit negation is a
	// governed first-class form, not a hidden contradiction).
	"Does-Not-Cause",
	"Does-Not-Support",
	"Does-Not-Depend-On",
	"Does-Not-Influence",
	"Does-Not-Derive-From",
}

// VocabularyAliases is the declared alias map of record: submitted spellings
// that resolve deterministically to a canonical member. Alias resolution is
// disclosed (Outcome.AliasResolved) — the submitted spelling is never erased,
// it participates in the lineage digest (submissionDigest).
var VocabularyAliases = map[string]string{
	"causes":               "Causes",
	"derived_from":         "Derived-From",
	"derived-from":         "Derived-From",
	"depends_on":           "Depends-On",
	"depends-on":           "Depends-On",
	"related_to":           "Related-To",
	"related-to":           "Related-To",
	"does_not_cause":       "Does-Not-Cause",
	"does-not-cause":       "Does-Not-Cause",
	"does_not_support":     "Does-Not-Support",
	"does-not-support":     "Does-Not-Support",
	"does_not_depend_on":   "Does-Not-Depend-On",
	"does-not-depend-on":   "Does-Not-Depend-On",
	"does_not_influence":   "Does-Not-Influence",
	"does-not-influence":   "Does-Not-Influence",
	"does_not_derive_from": "Does-Not-Derive-From",
	"does-not-derive-from": "Does-Not-Derive-From",
	"supports":             "Supports",
	"contradicts":          "Contradicts",
	"corroborates":         "Corroborates",
	"challenges":           "Challenges",
	"influences":           "Influences",
	"supersedes":           "Supersedes",
	"contains":             "Contains",
	"references":           "References",
	"governs":              "Governs",
}

// RetiredVocabulary is the retired set of record (SYNP3-T3). The spelling
// "type" is retired at vocabulary v1: it entered programme history as the
// generated-fixture placeholder relationship type (fa-relationship-positive
// generated estate, PFR exercise estate) and is not an admissible relationship
// language of record. A retired spelling is AUTO REJECTED, never silently
// mapped.
var RetiredVocabulary = map[string]bool{
	"type": true,
}

// ProhibitedVocabulary is the prohibited predicate set of record. At
// vocabulary v1 the set is empty by declaration (the mechanism is declared and
// reserved: a future prohibited spelling AUTO REJECTS at the normalisation
// stage exactly as a retired spelling does, with the prohibited-set reason).
// Declared empty — never silently grown.
var ProhibitedVocabulary = map[string]bool{}

// NormalisePredicate resolves a submitted predicate spelling against the
// vocabulary of record. Deterministic, case-insensitive, pure:
//
//	retired    → (submitted, false, false, true)   // AUTO REJECT (SYNP3-T3)
//	prohibited → (submitted, false, false, true)   // AUTO REJECT (declared set, empty at v1)
//	canonical  → (member,    exact==member, true,  false)
//	aliased    → (member,    true,          true,  false)
//	unknown    → (submitted, false, false, false)  // REVIEW REQUIRED (SYNP3-T2)
func NormalisePredicate(p string) (canonical string, aliasResolved bool, known bool, retired bool) {
	s := strings.TrimSpace(p)
	if RetiredVocabulary[strings.ToLower(s)] {
		return s, false, false, true
	}
	if ProhibitedVocabulary[strings.ToLower(s)] {
		return s, false, false, true
	}
	for _, m := range CanonicalVocabulary {
		if s == m {
			return m, false, true, false
		}
	}
	for _, m := range CanonicalVocabulary {
		if strings.EqualFold(s, m) {
			return m, true, true, false
		}
	}
	for _, m := range CanonicalVocabulary {
		if strings.EqualFold(strings.ReplaceAll(s, "_", "-"), m) {
			return m, true, true, false
		}
	}
	if a, ok := VocabularyAliases[strings.ToLower(s)]; ok {
		return a, true, true, false
	}
	// Unknown spelling: not a member, not retired, not prohibited —
	// vocabulary extension requires review (SYNP3-T2).
	return s, false, false, false
}

// VocabularyOfRecordMembers renders the canonical members, sorted, for
// disclosure lines and evidence artefacts.
func VocabularyOfRecordMembers() string {
	ms := append([]string(nil), CanonicalVocabulary...)
	sort.Strings(ms)
	return strings.Join(ms, ", ")
}

// NegationPairs is the declared negation map of record: the explicit pairing
// between each positive canonical member and its governed negation spelling.
// The pairing is declared, never derived — the stems are not mechanically
// recoverable (Causes ↔ Does-Not-Cause carries the singular stem; Derived-From
// ↔ Does-Not-Derive-From is inflectional, not prefix-derivable), so a
// prefix-stripping heuristic would silently mis-pair the governed language.
// This map is the vocabulary-governance determination of record (WSG-SYNP3).
var NegationPairs = map[string]string{
	"Causes":       "Does-Not-Cause",
	"Supports":     "Does-Not-Support",
	"Depends-On":   "Does-Not-Depend-On",
	"Influences":   "Does-Not-Influence",
	"Derived-From": "Does-Not-Derive-From",
}

// NegationOf reports whether a canonical predicate is the explicit negation of
// another under the declared NegationPairs map of record. Used by the conflict
// classifier for the Logical conflict family (A1 CE-2).
func NegationOf(a, b string) bool {
	return NegationPairs[a] == b || NegationPairs[b] == a
}

// supportFamily / opposeFamily are the similarity families of record used by
// the conflict classifier: a same-participant pair whose types cross the
// support/oppose boundary is a Semantic conflict (A1 CE-5), because the two
// claims carry incompatible meaning about the same connection even though
// neither is the explicit negation of the other.
var supportFamily = map[string]bool{
	"Supports":     true,
	"Corroborates": true,
	"Causes":       true,
	"Influences":   true,
	"Depends-On":   true,
	"Derived-From": true,
}

var opposeFamily = map[string]bool{
	"Contradicts": true,
	"Challenges":  true,
}

// crossesFamilyBoundaries reports whether canonical types a and b carry
// incompatible meaning about the same connection (support family vs oppose
// family, or explicit negation) — the Semantic/Logical conflict envelope.
func crossesFamilyBoundaries(a, b string) bool {
	if NegationOf(a, b) {
		return true
	}
	return supportFamily[a] && opposeFamily[b] || supportFamily[b] && opposeFamily[a]
}
