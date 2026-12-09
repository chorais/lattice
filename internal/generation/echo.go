// The deterministic local echo provider — the RS-9 provider implementation
// posture authorised by AUTHORITY-ECOS-F-15-WS-D-RS7-RS8-DISPOSITION-01 §8:
// provider execution proceeds through deterministic and local
// implementations only, and the Real-LLM hold (ADDENDUM-03 §2; ADDENDUM-04
// §2) remains in force.
//
// The echo provider implements the identical nine-section output contract
// (WS-D-UR-01 constraint C5 — the hold does not fork the structure): it
// echoes the RS-4 admitted estate, in final selection order, into the
// contract — one quotation-only evidence entry, one finding and one echo
// Derived Assertion Proposal per admitted item, with vocabulary membership
// selected deterministically from the strategy-declared vocabularies
// (constraint C6). It fabricates no interpretation beyond the echo, proposes
// no relationship, and carries no confidence recommendation — optional means
// optional, absent remains absent (DP-DA-G/ACM-4 posture).
//
// Everything the echo provider emits is a deterministic function of the
// declared request: identical intent and estate reproduce a byte-identical
// document and digest (UR-F3). Its identity is provenance, never authority
// (DP-ID-C).
package generation

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
)

// EchoProvider is the deterministic local generation provider: the
// Real-LLM-hold execution posture of RS-9.
type EchoProvider struct {
	key     string
	version string
}

// NewEchoProvider declares an echo provider under the given identity.
func NewEchoProvider(key, version string) *EchoProvider {
	return &EchoProvider{key: key, version: version}
}

// Key is the declared provider identity (provenance, never authority).
func (p *EchoProvider) Key() string { return p.key }

// Version is the declared provider version.
func (p *EchoProvider) Version() string { return p.version }

// Posture is the disclosed execution posture.
func (p *EchoProvider) Posture() string {
	return "Local Deterministic Echo (WS-D-UR-01 constraint C5 — the Real-LLM hold does not fork the structure)"
}

// Execute produces the echo document over the declared request: the admitted
// estate echoed verbatim into the nine-section contract.
//
// PC-02 conditioning (AUTHORITY-ECOS-F-15-LRV-PERSPECTIVE-CONDITIONING-02
// EXECUTION-01 §4): when the request carries a present Conditioning, the echo
// derives a perspective-conditioned document — PI-1..PI-5 enter the §Summary,
// §Reasoning Trace and §Explanation as actual generation content, the §Evidence
// estate is iterated in the declared evidence-prioritisation order (fail-closed
// SELECTION FAILURE otherwise), and per-item class/recommendation selection
// runs over the conditioning rank. A nil Conditioning executes the unconditioned
// posture of record: the derivation below is byte-identical to every recorded
// run (no invariant shifts).
func (p *EchoProvider) Execute(req ProviderRequest) (ProviderOutput, error) {
	if req.Goal == nil || req.Strategy == nil || req.WorkingSet == nil {
		return ProviderOutput{}, store.ET1("echo-provider", "", "Request",
			"the echo provider executes over the pinned intent and admitted estate only — RS-9 consumes RS-7/RS-8/RS-4 exactly as produced (DG-10)")
	}
	items := req.WorkingSet.Items
	vocab := req.Strategy.Vocabularies

	// — PC-02 conditioned posture: the prioritised estate replaces the raw
	// admitted order and PI-1..PI-5 enter the document. Every refusal here is
	// a fail-closed SELECTION FAILURE (ADDENDUM-02 §4): the declared
	// prioritisation is consumed exactly as declared — never repaired,
	// re-ordered or defaulted.
	cond := req.Conditioning
	if cond.conditioned() {
		return p.executeConditioned(req, cond)
	}

	out := ProviderOutput{
		SchemaVersion: URSchemaVersion,
		Summary: fmt.Sprintf("Echo interpretation of the admitted working set: %d items under understanding strategy %s/%s for aim %q.",
			len(items), req.Strategy.ID, req.Strategy.Version, req.Goal.Aim),
		ReasoningTrace: []string{
			"RS-9 echo execution over working set digest " + req.WorkingSet.Digest,
			strconv.Itoa(len(items)) + " admitted items echoed in final selection order",
			"Vocabulary membership per strategy " + req.Strategy.ID + " " + req.Strategy.Version + " (WS-D-UR-01 constraint C6)",
		},
		Explanation: "Deterministic echo posture (WS-D-UR-01 constraint C5): the admitted estate is echoed verbatim into the " +
			"Understanding Result contract; no interpretation beyond the echo is fabricated, no relationship is proposed, and no " +
			"confidence recommendation is carried — optional means optional, absent remains absent (DP-DA-G/ACM-4 posture).",
	}

	for i, item := range items {
		quote := item.Explanation
		if !trimNonEmpty(quote) {
			quote = "Disposition " + item.Disposition
		}
		out.Evidence = append(out.Evidence, ProviderEvidence{
			Ordinal:   i,
			Reference: item.Reference,
			Quote:     quote,
		})
		out.Findings = append(out.Findings, ProviderFinding{
			Ordinal: i,
			Class:   vocab.FindingClasses[i%len(vocab.FindingClasses)],
			Statement: fmt.Sprintf("Echo finding over admitted item %s/%s (disposition %s): %s",
				item.Reference.TargetClass, item.Reference.Identifier, item.Disposition, quote),
			EvidenceOrdinals: []int{i},
		})
		recommendation := vocab.StatusRecommendationClasses[i%len(vocab.StatusRecommendationClasses)]
		out.ProposedAssertions = append(out.ProposedAssertions, ProviderAssertionProposal{
			Ordinal: i,
			Class:   vocab.ProposalClasses[i%len(vocab.ProposalClasses)],
			Statement: fmt.Sprintf("Echo Derived Assertion Proposal over admitted item %s/%s — echo posture; a recommendation, never a decision.",
				item.Reference.TargetClass, item.Reference.Identifier),
			EvidenceOrdinals:     []int{i},
			StatusRecommendation: recommendation,
		})
	}
	return out, nil
}

// executeConditioned derives the perspective-conditioned echo document: the
// PC-02 posture in which PI-1..PI-5 are actual generation inputs (EXECUTION-01
// §4) rather than lineage metadata (ADDENDUM-02 §7). The derivation is a
// deterministic function of the conditioning bundle and the admitted estate —
// no example-specific branch exists (AC-PCX-4 posture).
func (p *EchoProvider) executeConditioned(req ProviderRequest, cond *Conditioning) (ProviderOutput, error) {
	const op = "echo-provider"
	vocab := req.Strategy.Vocabularies

	// PI-4 — the declared prioritisation is consumed exactly as declared:
	// every prioritised reference must resolve to an admitted working-set item
	// and must be declared exactly once (fail-closed SELECTION FAILURE).
	admitted := make(map[string]perspective.WorkingSetItem, len(req.WorkingSet.Items))
	for _, item := range req.WorkingSet.Items {
		admitted[item.Reference.TargetClass+"\x00"+item.Reference.Identifier] = item
	}
	type ranked struct {
		rank int
		item perspective.WorkingSetItem
	}
	ordered := make([]ranked, 0, len(cond.EvidencePrioritisation))
	seen := make(map[string]bool, len(cond.EvidencePrioritisation))
	for i, ref := range cond.EvidencePrioritisation {
		key := ref.TargetClass + "\x00" + ref.Identifier
		item, ok := admitted[key]
		if !ok {
			return ProviderOutput{}, store.ET1(op, "", "Evidence Prioritisation",
				"PI-4 evidence prioritisation declares "+ref.TargetClass+"/"+ref.Identifier+" which is not an admitted working-set reference — the declared prioritisation is consumed exactly as declared; an unadmitted reference is a selection failure and is refused (SELECTION FAILURE; PC-02 ADDENDUM-02 §4)")
		}
		if seen[key] {
			return ProviderOutput{}, store.ET1(op, "", "Evidence Prioritisation",
				"PI-4 evidence prioritisation declares "+ref.TargetClass+"/"+ref.Identifier+" more than once — the declared prioritisation is a strict order; a duplicated reference is a selection failure and is refused (SELECTION FAILURE)")
		}
		seen[key] = true
		ordered = append(ordered, ranked{rank: i, item: item})
	}

	lensChain := cond.LensChain
	lensPosture := "empty-chain Serial posture"
	if len(lensChain) > 0 {
		lensPosture = "chain " + strings.Join(lensChain, " → ")
	}
	explanation := cond.PerspectiveExplanation
	if !trimNonEmpty(explanation) {
		explanation = "none declared — the absence is disclosed, never fabricated"
	}

	out := ProviderOutput{
		SchemaVersion: URSchemaVersion,
		Summary: fmt.Sprintf("Perspective-conditioned echo interpretation: %d prioritised items under understanding strategy %s/%s resolving the question %q from within the declared perspective %q.",
			len(ordered), req.Strategy.ID, req.Strategy.Version, cond.ReasoningQuestion, cond.DeclaredPerspective),
		ReasoningTrace: []string{
			"PI-1 declared perspective: " + cond.DeclaredPerspective,
			"PI-2 lens chain: " + lensPosture,
			"PI-3 reasoning question: " + cond.ReasoningQuestion,
			fmt.Sprintf("PI-4 evidence prioritisation: %d admitted references in declared order (working set digest %s)", len(ordered), req.WorkingSet.Digest),
			"PI-5 perspective explanation: " + explanation,
			"Conditioned posture: the document is derived from within the declared perspective; the perspective truth model is kept distinct and no contradiction is silently reconciled (PC-02 EXECUTION-01 §4; ADDENDUM-02 §7)",
		},
		Explanation: "Perspective-conditioned echo posture (PC-02 EXECUTION-01 §4): the prioritised estate is echoed from within the declared perspective \"" + cond.DeclaredPerspective +
			"\" — perspective, lens chain, question, evidence prioritisation and perspective explanation entered generation as inputs (AC-PCX-1..3 posture). No interpretation beyond the conditioned echo is fabricated, no relationship is proposed, and no confidence value is carried; a declared confidence family is carried as a classification, independent of any value (ADDENDUM-02 §6). A recommendation, never a decision.",
	}

	for _, r := range ordered {
		i, item := r.rank, r.item
		key := item.Reference.TargetClass + "/" + item.Reference.Identifier
		quote := item.Explanation
		if !trimNonEmpty(quote) {
			quote = "Disposition " + item.Disposition
		}
		out.Evidence = append(out.Evidence, ProviderEvidence{
			Ordinal:   i,
			Reference: item.Reference,
			Quote:     quote,
		})
		out.Findings = append(out.Findings, ProviderFinding{
			Ordinal: i,
			Class:   vocab.FindingClasses[i%len(vocab.FindingClasses)],
			Statement: fmt.Sprintf("Conditioned echo finding [priority %d] under perspective %s over admitted item %s (disposition %s): %s",
				i, cond.DeclaredPerspective, key, item.Disposition, quote),
			EvidenceOrdinals: []int{i},
		})
		recommendation := vocab.StatusRecommendationClasses[i%len(vocab.StatusRecommendationClasses)]
		ap := ProviderAssertionProposal{
			Ordinal: i,
			Class:   vocab.ProposalClasses[i%len(vocab.ProposalClasses)],
			Statement: fmt.Sprintf("Conditioned Derived Assertion Proposal [priority %d] under perspective %s over admitted item %s — perspective-conditioned echo posture; a recommendation, never a decision.",
				i, cond.DeclaredPerspective, key),
			EvidenceOrdinals:     []int{i},
			StatusRecommendation: recommendation,
		}
		// A declared confidence family is carried as a classification from the
		// declared basis — never invented, never a confidence value, and
		// independent of the status recommendation (ADDENDUM-02 §6; CFV-1..3).
		if family, ok := cond.ConfidenceFamilies[key]; ok && trimNonEmpty(family) {
			ap.ConfidenceFamily = family
		}
		out.ProposedAssertions = append(out.ProposedAssertions, ap)
	}
	return out, nil
}
