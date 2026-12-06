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
func (p *EchoProvider) Execute(req ProviderRequest) (ProviderOutput, error) {
	if req.Goal == nil || req.Strategy == nil || req.WorkingSet == nil {
		return ProviderOutput{}, store.ET1("echo-provider", "", "Request",
			"the echo provider executes over the pinned intent and admitted estate only — RS-9 consumes RS-7/RS-8/RS-4 exactly as produced (DG-10)")
	}
	items := req.WorkingSet.Items
	vocab := req.Strategy.Vocabularies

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
