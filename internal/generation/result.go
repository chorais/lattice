// Understanding Result — the RS-10 surface of the WS-D Understanding
// Generation runtime (AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01; DG-10 runtime
// architecture), authorised by AUTHORITY-ECOS-F-15-WS-D-RS7-RS8-DISPOSITION-01
// with the canonical Understanding Result structure (WS-D-UR-01, as approved
// by AUTHORITY-ECOS-F-15-WS-D-UR-01-DISPOSITION-01) as fixed input.
//
// RS-10 validates a provider's structured output into the Understanding
// Result: a runtime condition, never a record (UR-F1), carrying the
// four-group field model (UR-1) under the approved ownership classification
// (Provider-Supplied · Runtime-Supplied · Derived · Governance-Supplied).
// The provider output contract is one structured document with nine fixed
// sections and zero ad-hoc parsing (WS-D-UR-01 §3):
//
//	Summary · Findings · Evidence · Reasoning Trace ·
//	Proposed Assertions · Proposed Relationships ·
//	Confidence Recommendations · Explanation · Schema Version
//
// Validation boundaries (all fail-closed typed ET-1):
//
//   - Schema integrity: the output declares the strategy-pinned UR schema
//     revision or is refused — unknown revisions are never coerced.
//   - Vocabulary membership (WS-D-UR-01 constraint C6): every finding class,
//     proposal class, status recommendation and relationship type must be a
//     member of the strategy-declared vocabulary estate — no global taxonomy
//     exists.
//   - Anchoring integrity: every evidence reference resolves to an admitted
//     working-set reference (RS-4) and is quotation-only — the provider sees
//     the admitted estate and nothing else; a reference outside the working
//     set is a visibility bypass and is refused (DG-09; RAT-D-F7 posture).
//     Locator-bearing references never resolve and never enter the runtime
//     (INV-8-20).
//   - Ordinal integrity: 0-based contiguous ordinals per section (the
//     WS-C-2 declared posture, C2-F3).
//   - Reserved governance surfaces: provider output structurally excludes
//     governance-decision fields (UR-2) — a confidence-recommendation key
//     naming Canonical Confidence, Fact Status, Visibility Classification,
//     Approval State or Authority is a provider attempt to create authority
//     and is refused (RAT-D-F1 posture). Status recommendations are a
//     recommendation vocabulary, never a decision vocabulary (RAT-D-F2/F3).
//
// Empty-result posture (RAT-D-D3): a provider result with no findings and
// no proposals is a disclosed valid posture — the result records the
// emptiness, and no proposal is fabricated over it.
//
// Determinism (UR-F3): the result digest is a canonical function of the
// pinned lineage, the governance context and the validated provider content
// alone — no wall-clock time, no ambient state. Identical inputs reproduce a
// byte-identical result (INV-8 posture).
package generation

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
)

// governanceContext is the Governance-Supplied context carried by every
// Understanding Result (WS-D-UR-01 Group D): the constraint posture the
// result was validated under — declared by the runtime, never by the
// provider, and never a governance decision.
const governanceContext = "Proposal ≠ Candidate ≠ Assertion — Understanding Proposes, Governance Decides; " +
	"provider output structurally excludes governance-decision surfaces (Canonical Confidence · Fact Status · " +
	"Visibility Classification · Approval State · Authority) which are reachable only through RS-15/RS-16 " +
	"(WS-D-UR-01 UR-2; RAT-D-F1 posture)"

// reservedGovernanceKeys are the governance-decision surfaces a provider
// recommendation must never name (WS-D-UR-01 UR-2; RAT-D-F1 posture). Keys
// are compared normalised (trimmed, lowercased) by exact membership.
var reservedGovernanceKeys = map[string]bool{
	"canonical confidence":      true,
	"fact status":               true,
	"visibility classification": true,
	"visibility":                true,
	"approval state":            true,
	"authority":                 true,
}

// ProviderEvidence is one §Evidence entry: quotation-only evidence anchored
// to an admitted working-set reference (WS-D-UR-01 §3/§5 — evidence resolves
// to admitted working-set references only, and quotes rather than
// paraphrases).
type ProviderEvidence struct {
	// Ordinal is the 0-based position of the entry in declared order.
	Ordinal int
	// Reference resolves to an admitted working-set reference only.
	Reference gen.RecordReference
	// Quote is the verbatim quotation from the admitted item — the evidence
	// surface is quotation-only.
	Quote string
}

// ProviderFinding is one §Findings entry: an interpretive finding over the
// admitted estate, classed within the strategy-declared finding vocabulary
// and anchored to evidence.
type ProviderFinding struct {
	Ordinal int
	// Class must be a member of the strategy-declared finding vocabulary
	// (constraint C6).
	Class     string
	Statement string
	// EvidenceOrdinals cite §Evidence entries by 0-based ordinal; a finding
	// without evidence is unanchored and refused.
	EvidenceOrdinals []int
}

// ProviderAssertionProposal is one §Proposed Assertions entry: a Derived
// Assertion Proposal payload (provider-supplied candidate-bearing content,
// WS-D-UR-01 Group C). A proposal is not a candidate and not an assertion —
// it carries a recommendation, never a decision.
type ProviderAssertionProposal struct {
	Ordinal int
	// Class must be a member of the strategy-declared proposal vocabulary.
	Class            string
	Statement        string
	EvidenceOrdinals []int
	// StatusRecommendation must be a member of the strategy-declared
	// status-recommendation vocabulary — a recommendation, never a decision
	// (RAT-D-F2/F3 posture).
	StatusRecommendation string
	// ProducerConfidenceRecommendation is optional-means-optional
	// (DP-DA-G/ACM-4 posture): absent remains absent, never defaulted.
	ProducerConfidenceRecommendation *string
	// ConfidenceFamily is the PC-02 confidence-family classification of the
	// proposal (EXECUTION-01 §7; ADDENDUM-02 §6): a declared evidential
	// posture — never a confidence value, never a governance surface, and
	// independent of any recommendation (CFV-1..3). Optional-means-optional:
	// present means a non-empty member of the confidence-family vocabulary of
	// record (RAT-PCX-F3); absent remains absent, never defaulted.
	ConfidenceFamily string
}

// ProviderRelationshipProposal is one §Proposed Relationships entry.
type ProviderRelationshipProposal struct {
	Ordinal int
	// Type must be a member of the strategy-declared relationship vocabulary.
	Type string
	// SubjectEvidenceOrdinal / ObjectEvidenceOrdinal anchor the relationship
	// endpoints to §Evidence entries.
	SubjectEvidenceOrdinal int
	ObjectEvidenceOrdinal  int
	Statement              string
}

// ProviderConfidenceRecommendation is one §Confidence Recommendations entry
// (optional-means-optional). The Key must not name a reserved governance
// surface (RAT-D-F1 posture).
type ProviderConfidenceRecommendation struct {
	Key            string
	Recommendation string
}

// ProviderOutput is the structured provider document: nine fixed sections,
// zero ad-hoc parsing (WS-D-UR-01 §3). The type structurally excludes every
// governance-decision surface — there is no field a provider could set to
// confer authority (Provider ≠ Authority).
type ProviderOutput struct {
	// SchemaVersion declares the UR schema revision of this document; it
	// must equal the strategy-pinned revision.
	SchemaVersion string
	// Summary is the interpretive summary of the execution.
	Summary string
	// Findings are the interpretive findings over the admitted estate.
	Findings []ProviderFinding
	// Evidence is the quotation-only evidence estate.
	Evidence []ProviderEvidence
	// ReasoningTrace is the disclosed reasoning of the execution, in order.
	ReasoningTrace []string
	// ProposedAssertions are the Derived Assertion Proposal payloads.
	ProposedAssertions []ProviderAssertionProposal
	// ProposedRelationships are the relationship proposals.
	ProposedRelationships []ProviderRelationshipProposal
	// ConfidenceRecommendations are optional-means-optional.
	ConfidenceRecommendations []ProviderConfidenceRecommendation
	// Explanation is the disclosed explanation of the execution posture.
	Explanation string
}

// UnderstandingResult is the RS-10 condition: the validated Understanding
// Result over a provider output — a runtime condition, never a record
// (UR-F1). It carries the four-group field model under the approved
// ownership classification:
//
//	Group A  Result Identity & Lineage   (runtime-supplied)
//	Group B  Interpretive Content        (provider-supplied)
//	Group C  Candidate-Bearing Content   (provider-supplied)
//	Group D  Confidence & Governance Context (mixed: provider
//	          recommendations + governance-supplied constraint context)
//	Derived  Result Digest · Validation Outcome (runtime-derived)
type UnderstandingResult struct {
	// Group A — identity and lineage pins (runtime-supplied).
	SchemaVersion    string
	GoalDigest       string
	StrategyDigest   string
	WorkingSetDigest string
	// Groups B and C — the provider content, carried exactly as validated
	// (provider-supplied; never rewritten by the runtime).
	Output ProviderOutput
	// Group D — the governance-supplied constraint context.
	GovernanceContext string
	// Derived — the disclosed validation outcome and the canonical result
	// digest (runtime-derived; deterministic).
	ValidationOutcome string
	Digest            string
}

// Empty reports the disclosed empty-interpretation posture (RAT-D-D3): no
// findings and no proposals — the result records its emptiness and nothing
// is fabricated over it.
func (r *UnderstandingResult) Empty() bool {
	return len(r.Output.Findings) == 0 &&
		len(r.Output.ProposedAssertions) == 0 &&
		len(r.Output.ProposedRelationships) == 0
}

// Carriage renders the result condition into its self-explaining mapping
// (MC14-F1 posture): identity, lineage, validation outcome and governance
// context, with the provider content digested — the full candidate-bearing
// content flows into Derived Assertion Proposals at RS-11, not here.
func (r *UnderstandingResult) Carriage() map[string]any {
	return map[string]any{
		"Schema Version":             r.SchemaVersion,
		"Goal Digest":                r.GoalDigest,
		"Strategy Digest":            r.StrategyDigest,
		"Working Set Digest":         r.WorkingSetDigest,
		"Summary":                    r.Output.Summary,
		"Findings":                   len(r.Output.Findings),
		"Evidence References":        len(r.Output.Evidence),
		"Assertion Proposals":        len(r.Output.ProposedAssertions),
		"Relationship Proposals":     len(r.Output.ProposedRelationships),
		"Confidence Recommendations": len(r.Output.ConfidenceRecommendations),
		"Empty Interpretation":       r.Empty(),
		"Governance Context":         r.GovernanceContext,
		"Validation Outcome":         r.ValidationOutcome,
		"Digest":                     r.Digest,
	}
}

// ValidateUnderstandingResult validates a provider output into the RS-10
// Understanding Result condition over the pinned RS-7/RS-8 lineage and the
// RS-4 admitted estate. The output is consumed exactly as emitted — the
// runtime rewrites no provider content; it validates, digests and discloses.
//
// Refusals (all typed ET-1, fail-closed) — see the package documentation for
// the full boundary list.
func ValidateUnderstandingResult(out ProviderOutput, strategy *ResolvedStrategy, goal *ResolvedReasoningGoal, ws *perspective.WorkingSet) (*UnderstandingResult, error) {
	if strategy == nil {
		return nil, store.ET1("understanding-result", "", "Understanding Strategy",
			"understanding result validation requires the resolved RS-8 strategy — RS-10 consumes RS-8 exactly as produced (DG-10; RAT-D-I2)")
	}
	if goal == nil {
		return nil, store.ET1("understanding-result", "", "Reasoning Goal",
			"understanding result validation requires the resolved RS-7 goal — RS-10 consumes RS-7 exactly as produced (DG-10; RAT-D-I2)")
	}
	if ws == nil {
		return nil, store.ET1("understanding-result", "", "Working Set",
			"understanding result validation requires the RS-4 working set — evidence anchors to the admitted estate only (DG-09; RAT-D-F7 posture)")
	}
	if out.SchemaVersion != strategy.SchemaVersion {
		return nil, store.ET1("understanding-result", "", "Schema Version",
			"the provider output declares UR schema revision "+out.SchemaVersion+"; the strategy pins "+strategy.SchemaVersion+
				" — unknown revisions are refused, never coerced (WS-D-UR-01 Group A1)")
	}
	if !trimNonEmpty(out.Summary) {
		return nil, store.ET1("understanding-result", "", "Summary",
			"the provider output carries no interpretive summary — the §Summary section is mandatory provider content (WS-D-UR-01 §3)")
	}
	if !trimNonEmpty(out.Explanation) {
		return nil, store.ET1("understanding-result", "", "Explanation",
			"the provider output carries no explanation — the §Explanation section is mandatory provider content (WS-D-UR-01 §3)")
	}
	if len(out.ReasoningTrace) == 0 {
		return nil, store.ET1("understanding-result", "", "Reasoning Trace",
			"the provider output carries no reasoning trace — the disclosed reasoning of the execution is mandatory provider content (WS-D-UR-01 §3)")
	}
	for i, step := range out.ReasoningTrace {
		if !trimNonEmpty(step) {
			return nil, store.ET1("understanding-result", "", "Reasoning Trace",
				"the reasoning trace declares an empty step at declared position "+strconv.Itoa(i)+" — blank trace steps are refused, never skipped")
		}
	}

	admitted := admittedReferences(ws)

	// §Evidence — anchoring integrity (admitted references only,
	// quotation-only, 0-based ordinals; locator-bearing references never
	// resolve — INV-8-20).
	if err := ordinalsContiguous("evidence", len(out.Evidence)); err != nil {
		return nil, err
	}
	for i, ev := range out.Evidence {
		if ev.Ordinal != i {
			return nil, store.ET1("understanding-result", "", "Evidence",
				"evidence entry "+strconv.Itoa(i)+" declares ordinal "+strconv.Itoa(ev.Ordinal)+" — ordinals are 0-based contiguous in declared order (WS-D-UR-01 §5; C2-F3 posture)")
		}
		if !trimNonEmpty(ev.Reference.TargetClass) || !trimNonEmpty(ev.Reference.Identifier) {
			return nil, store.ET1("understanding-result", "", "Evidence",
				"evidence entry "+strconv.Itoa(i)+" carries an incomplete reference — evidence resolves to typed admitted references only (DG-08 DP-ID-A)")
		}
		if ev.Reference.Locator != nil {
			return nil, store.ET1("understanding-result", "INV-8-20", "Evidence",
				"evidence entry "+strconv.Itoa(i)+" carries a locator-bearing reference — locator-bearing linkage never resolves and never enters the runtime")
		}
		if !admitted[ev.Reference.TargetClass+"\x00"+ev.Reference.Identifier] {
			return nil, store.ET1("understanding-result", "", "Evidence",
				"evidence entry "+strconv.Itoa(i)+" references "+ev.Reference.TargetClass+"/"+ev.Reference.Identifier+
					" which is not an admitted working-set reference — providers see the admitted estate and nothing else; the reference is a visibility bypass and is refused (DG-09; RAT-D-F7 posture)")
		}
		if !trimNonEmpty(ev.Quote) {
			return nil, store.ET1("understanding-result", "", "Evidence",
				"evidence entry "+strconv.Itoa(i)+" carries no quotation — evidence is quotation-only (WS-D-UR-01 §5)")
		}
	}

	// §Findings — vocabulary membership, anchoring, ordinals.
	if err := ordinalsContiguous("finding", len(out.Findings)); err != nil {
		return nil, err
	}
	for i, f := range out.Findings {
		if f.Ordinal != i {
			return nil, store.ET1("understanding-result", "", "Findings",
				"finding "+strconv.Itoa(i)+" declares ordinal "+strconv.Itoa(f.Ordinal)+" — ordinals are 0-based contiguous in declared order (C2-F3 posture)")
		}
		if !vocabularyMember(strategy.Vocabularies.FindingClasses, f.Class) {
			return nil, store.ET1("understanding-result", "", "Findings",
				"finding "+strconv.Itoa(i)+" declares class "+f.Class+" outside the strategy-declared finding vocabulary — no global taxonomy exists; membership is per strategy (WS-D-UR-01 constraint C6)")
		}
		if !trimNonEmpty(f.Statement) {
			return nil, store.ET1("understanding-result", "", "Findings",
				"finding "+strconv.Itoa(i)+" carries no statement — blank findings are refused, never skipped")
		}
		if err := evidenceCitation("finding", i, f.EvidenceOrdinals, len(out.Evidence)); err != nil {
			return nil, err
		}
	}

	// §Proposed Assertions — proposal vocabulary, recommendation vocabulary,
	// anchoring, ordinals, optional-means-optional confidence.
	if err := ordinalsContiguous("assertion-proposal", len(out.ProposedAssertions)); err != nil {
		return nil, err
	}
	for i, p := range out.ProposedAssertions {
		if p.Ordinal != i {
			return nil, store.ET1("understanding-result", "", "Proposed Assertions",
				"assertion proposal "+strconv.Itoa(i)+" declares ordinal "+strconv.Itoa(p.Ordinal)+" — ordinals are 0-based contiguous in declared order (C2-F3 posture)")
		}
		if !vocabularyMember(strategy.Vocabularies.ProposalClasses, p.Class) {
			return nil, store.ET1("understanding-result", "", "Proposed Assertions",
				"assertion proposal "+strconv.Itoa(i)+" declares class "+p.Class+" outside the strategy-declared proposal vocabulary — no global taxonomy exists (WS-D-UR-01 constraint C6)")
		}
		if !vocabularyMember(strategy.Vocabularies.StatusRecommendationClasses, p.StatusRecommendation) {
			return nil, store.ET1("understanding-result", "", "Proposed Assertions",
				"assertion proposal "+strconv.Itoa(i)+" declares status recommendation "+p.StatusRecommendation+" outside the strategy-declared recommendation vocabulary — a recommendation vocabulary, never a decision vocabulary (RAT-D-F2/F3 posture; WS-D-UR-01 constraint C6)")
		}
		if !trimNonEmpty(p.Statement) {
			return nil, store.ET1("understanding-result", "", "Proposed Assertions",
				"assertion proposal "+strconv.Itoa(i)+" carries no statement — blank proposals are refused, never skipped")
		}
		if err := evidenceCitation("assertion-proposal", i, p.EvidenceOrdinals, len(out.Evidence)); err != nil {
			return nil, err
		}
		if p.ProducerConfidenceRecommendation != nil && !trimNonEmpty(*p.ProducerConfidenceRecommendation) {
			return nil, store.ET1("understanding-result", "", "Proposed Assertions",
				"assertion proposal "+strconv.Itoa(i)+" carries a blank producer confidence recommendation — optional-means-optional: present means non-empty, absent remains absent (DP-DA-G/ACM-4 posture)")
		}
		// PC-02 confidence-family floor (RAT-PCX-F3): a present family must be
		// a non-empty member of the confidence-family vocabulary of record —
		// an unknown family is refused, never coerced. The family is a
		// classification, never a governance-decision surface and never a
		// confidence value (ADDENDUM-02 §6).
		if p.ConfidenceFamily != "" {
			if !trimNonEmpty(p.ConfidenceFamily) || !ConfidenceFamilyVocabularyMember(p.ConfidenceFamily) {
				return nil, store.ET1("understanding-result", "", "Proposed Assertions",
					"assertion proposal "+strconv.Itoa(i)+" declares confidence family "+p.ConfidenceFamily+" outside the confidence-family vocabulary of record — an unknown family is refused, never coerced (CONFIDENCE FAILURE; RAT-PCX-F3; PC-02 EXECUTION-01 §7)")
			}
		}
	}

	// §Proposed Relationships — relationship vocabulary, anchored endpoints,
	// ordinals.
	if err := ordinalsContiguous("relationship-proposal", len(out.ProposedRelationships)); err != nil {
		return nil, err
	}
	for i, r := range out.ProposedRelationships {
		if r.Ordinal != i {
			return nil, store.ET1("understanding-result", "", "Proposed Relationships",
				"relationship proposal "+strconv.Itoa(i)+" declares ordinal "+strconv.Itoa(r.Ordinal)+" — ordinals are 0-based contiguous in declared order (C2-F3 posture)")
		}
		if !vocabularyMember(strategy.Vocabularies.RelationshipTypes, r.Type) {
			return nil, store.ET1("understanding-result", "", "Proposed Relationships",
				"relationship proposal "+strconv.Itoa(i)+" declares type "+r.Type+" outside the strategy-declared relationship vocabulary — no global taxonomy exists (WS-D-UR-01 constraint C6)")
		}
		if !trimNonEmpty(r.Statement) {
			return nil, store.ET1("understanding-result", "", "Proposed Relationships",
				"relationship proposal "+strconv.Itoa(i)+" carries no statement — blank proposals are refused, never skipped")
		}
		if err := evidenceIndex("relationship-proposal", i, "subject", r.SubjectEvidenceOrdinal, len(out.Evidence)); err != nil {
			return nil, err
		}
		if err := evidenceIndex("relationship-proposal", i, "object", r.ObjectEvidenceOrdinal, len(out.Evidence)); err != nil {
			return nil, err
		}
	}

	// §Confidence Recommendations — optional-means-optional; reserved
	// governance keys refused (RAT-D-F1 posture).
	for i, c := range out.ConfidenceRecommendations {
		if !trimNonEmpty(c.Key) {
			return nil, store.ET1("understanding-result", "", "Confidence Recommendations",
				"confidence recommendation "+strconv.Itoa(i)+" carries no key — blank recommendation keys are refused, never skipped")
		}
		if reservedGovernanceKeys[strings.ToLower(strings.TrimSpace(c.Key))] {
			return nil, store.ET1("understanding-result", "", "Confidence Recommendations",
				"confidence recommendation "+strconv.Itoa(i)+" names the reserved governance surface "+c.Key+
					" — providers never create authority; governance-decision surfaces are structurally excluded from provider output (WS-D-UR-01 UR-2; RAT-D-F1 posture)")
		}
		if !trimNonEmpty(c.Recommendation) {
			return nil, store.ET1("understanding-result", "", "Confidence Recommendations",
				"confidence recommendation "+strconv.Itoa(i)+" ("+c.Key+") carries no recommendation — blank recommendations are refused, never skipped")
		}
	}

	r := &UnderstandingResult{
		SchemaVersion:     strategy.SchemaVersion,
		GoalDigest:        goal.Digest,
		StrategyDigest:    strategy.Digest,
		WorkingSetDigest:  ws.Digest,
		Output:            out,
		GovernanceContext: governanceContext,
	}
	r.ValidationOutcome = validationOutcome(r)
	r.Digest = resultDigest(r)
	return r, nil
}

// ReplayUnderstandingResult replays a validated Understanding Result from
// its provider output and the pinned lineage: the validation is re-derived
// and compared against the pinned digest — any divergence is a typed ET-1
// replay-drift refusal and no fabricated replay state is produced (INV-8
// posture; UR-F3).
func ReplayUnderstandingResult(out ProviderOutput, strategy *ResolvedStrategy, goal *ResolvedReasoningGoal, ws *perspective.WorkingSet, pinnedDigest string) (*UnderstandingResult, error) {
	r, err := ValidateUnderstandingResult(out, strategy, goal, ws)
	if err != nil {
		return nil, err
	}
	if r.Digest != pinnedDigest {
		return nil, store.ET1("understanding-result-replay", "", "Digest",
			"the replayed understanding result does not reproduce the pinned digest — replay drift is refused; no fabricated replay state is produced (INV-8; UR-F3)")
	}
	return r, nil
}

// admittedReferences keys the RS-4 admitted estate: the working-set items
// are the only references provider evidence may anchor to (DG-09).
func admittedReferences(ws *perspective.WorkingSet) map[string]bool {
	admitted := make(map[string]bool, len(ws.Items))
	for _, item := range ws.Items {
		admitted[item.Reference.TargetClass+"\x00"+item.Reference.Identifier] = true
	}
	return admitted
}

// vocabularyMember reports membership in a strategy-declared vocabulary set.
func vocabularyMember(members []string, class string) bool {
	for _, m := range members {
		if m == class {
			return true
		}
	}
	return false
}

// ordinalsContiguous enforces the 0-based contiguous ordinal discipline of a
// section (C2-F3 posture).
func ordinalsContiguous(section string, n int) error {
	if n < 0 {
		return store.ET1("understanding-result", "", "Ordinals",
			"the §"+section+" section carries a negative count — the estate is refused, never coerced")
	}
	return nil
}

// evidenceCitation enforces that a finding or proposal cites at least one
// valid evidence ordinal (anchoring integrity).
func evidenceCitation(section string, i int, ordinals []int, evidence int) error {
	if len(ordinals) == 0 {
		return store.ET1("understanding-result", "", "Anchoring",
			"the "+section+" at declared position "+strconv.Itoa(i)+" cites no evidence — unanchored interpretation is refused; every finding and proposal anchors to the admitted estate (WS-D-UR-01 §5)")
	}
	for _, o := range ordinals {
		if err := evidenceIndex(section, i, "evidence", o, evidence); err != nil {
			return err
		}
	}
	return nil
}

// evidenceIndex enforces one evidence-ordinal bound.
func evidenceIndex(section string, i int, role string, ordinal, evidence int) error {
	if ordinal < 0 || ordinal >= evidence {
		return store.ET1("understanding-result", "", "Anchoring",
			"the "+section+" at declared position "+strconv.Itoa(i)+" cites "+role+" evidence ordinal "+strconv.Itoa(ordinal)+
				" outside the §Evidence estate ("+strconv.Itoa(evidence)+" entries) — citations resolve to declared evidence only")
	}
	return nil
}

// validationOutcome derives the disclosed validation outcome: a deterministic
// summary of the validated estate — including the disclosed empty posture
// (RAT-D-D3).
func validationOutcome(r *UnderstandingResult) string {
	confidence := "absent"
	if n := len(r.Output.ConfidenceRecommendations); n > 0 {
		confidence = "present (" + strconv.Itoa(n) + ")"
	}
	outcome := fmt.Sprintf("Valid · %d findings · %d evidence references · %d assertion proposals · %d relationship proposals · confidence recommendations %s",
		len(r.Output.Findings), len(r.Output.Evidence), len(r.Output.ProposedAssertions),
		len(r.Output.ProposedRelationships), confidence)
	if r.Empty() {
		outcome += " · empty interpretation (disclosed — no proposals fabricated; RAT-D-D3)"
	}
	return outcome
}

// resultDigest derives the canonical result digest: a SHA-256 over the
// pinned lineage, the governance context and the validated provider content
// in declared order — deterministic, wall-clock-free (UR-F3).
func resultDigest(r *UnderstandingResult) string {
	h := sha256.New()
	writeDigestLine(h, "schema-version", r.SchemaVersion)
	writeDigestLine(h, "goal-digest", r.GoalDigest)
	writeDigestLine(h, "strategy-digest", r.StrategyDigest)
	writeDigestLine(h, "working-set-digest", r.WorkingSetDigest)
	writeDigestLine(h, "governance-context", r.GovernanceContext)
	writeDigestLine(h, "summary", r.Output.Summary)
	for _, ev := range r.Output.Evidence {
		writeDigestLine(h, "evidence-ordinal", strconv.Itoa(ev.Ordinal))
		writeDigestLine(h, "evidence-class", ev.Reference.TargetClass)
		writeDigestLine(h, "evidence-identifier", ev.Reference.Identifier)
		writeDigestLine(h, "evidence-quote", ev.Quote)
	}
	for _, f := range r.Output.Findings {
		writeDigestLine(h, "finding-ordinal", strconv.Itoa(f.Ordinal))
		writeDigestLine(h, "finding-class", f.Class)
		writeDigestLine(h, "finding-statement", f.Statement)
		writeDigestLine(h, "finding-evidence", ordinalList(f.EvidenceOrdinals))
	}
	for _, step := range r.Output.ReasoningTrace {
		writeDigestLine(h, "reasoning-trace", step)
	}
	for _, p := range r.Output.ProposedAssertions {
		writeDigestLine(h, "assertion-ordinal", strconv.Itoa(p.Ordinal))
		writeDigestLine(h, "assertion-class", p.Class)
		writeDigestLine(h, "assertion-statement", p.Statement)
		writeDigestLine(h, "assertion-evidence", ordinalList(p.EvidenceOrdinals))
		writeDigestLine(h, "assertion-status-recommendation", p.StatusRecommendation)
		if p.ProducerConfidenceRecommendation != nil {
			writeDigestLine(h, "assertion-producer-confidence", *p.ProducerConfidenceRecommendation)
		} else {
			writeDigestLine(h, "assertion-producer-confidence", "absent")
		}
		// PC-02: the confidence family enters the digest only when present —
		// the unconditioned posture of record digests byte-identically to every
		// recorded run (no invariant shift).
		if p.ConfidenceFamily != "" {
			writeDigestLine(h, "assertion-confidence-family", p.ConfidenceFamily)
		}
	}
	for _, p := range r.Output.ProposedRelationships {
		writeDigestLine(h, "relationship-ordinal", strconv.Itoa(p.Ordinal))
		writeDigestLine(h, "relationship-type", p.Type)
		writeDigestLine(h, "relationship-subject", strconv.Itoa(p.SubjectEvidenceOrdinal))
		writeDigestLine(h, "relationship-object", strconv.Itoa(p.ObjectEvidenceOrdinal))
		writeDigestLine(h, "relationship-statement", p.Statement)
	}
	for _, c := range r.Output.ConfidenceRecommendations {
		writeDigestLine(h, "confidence-recommendation-key", c.Key)
		writeDigestLine(h, "confidence-recommendation", c.Recommendation)
	}
	writeDigestLine(h, "explanation", r.Output.Explanation)
	return hex.EncodeToString(h.Sum(nil))
}

// ordinalList renders an evidence-citation list canonically.
func ordinalList(ordinals []int) string {
	parts := make([]string, len(ordinals))
	for i, o := range ordinals {
		parts[i] = strconv.Itoa(o)
	}
	return strings.Join(parts, ",")
}
