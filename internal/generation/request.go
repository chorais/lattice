// Materialised Provider Request rendering (D-4) — the IMPLEMENTATION-04
// D4-P1/PM-1 surface (AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-
// IMPLEMENTATION-04 + ADDENDUM-01 §2-§3, ADDENDUM-02 §3): every understanding
// formation renders the exact provider-facing request — the instruction
// envelope, the reasoning goal, the declared conditioning, the admitted
// knowledge content and the corpus-scoped relationship content actually used
// by formation — as a deterministic, provider-agnostic artefact.
//
// The render is a function of the ProviderRequest alone: no provider identity,
// no wall clock, no execution salt, no ambient state (UR-F3). Echo and live
// providers render the identical request for an identical declared request, so
// the request-identity digest (TD-SYN-7A) is identical across providers by
// construction — the two-tier replay posture of DESIGN-04-DISPOSITION-01 §7:
// Tier R1 re-derives the render over a deterministic provider, Tier R2 pins
// the witnessed request for a live one.
//
// Dereference carriage (D4-I1..D4-I3): when the request carries dereference
// Evidence, the admitted items render their dereferenced assertion-block
// content (statement, fact status, canonical confidence, provenance,
// visibility, revision pin, content digest, one-hop lineage references) and
// the corpus-scoped relationship blocks render with their derived direction —
// content-aware formation (CF-SYN-1 closure). When Evidence is nil the render
// discloses the identity-only posture of record (pre-D-4; the Fixture B before
// state) — no content is fabricated over an absent dereference.
package generation

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"
	"strconv"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
	dereference "github.com/chorais/lattice/internal/dereference"
	"github.com/chorais/lattice/internal/lens"
	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
)

// RenderRequest renders the materialised provider request of record (MR-1)
// over the declared request: a deterministic, provider-agnostic text artefact
// containing the instruction envelope, the understanding strategy, the
// reasoning goal, the declared conditioning (PI-1..PI-5, LV-1, LV-2, MPV-1..3,
// confidence families), the admitted knowledge content in final order — with
// dereferenced content when Evidence is carried — the corpus-scoped
// relationship blocks, the dereference exclusions and the dereference manifest
// digest (MR-2/PM-1). Refusals are typed ET-1, fail-closed.
func RenderRequest(req ProviderRequest) (string, error) {
	if req.Goal == nil || req.Strategy == nil || req.WorkingSet == nil {
		return "", store.ET1("render-request", "", "Request",
			"the materialised request renders over the pinned intent and admitted estate only — RS-9 consumes RS-7/RS-8/RS-4 exactly as produced (DG-10)")
	}
	cond := req.Conditioning
	if cond.MixedPosture() {
		return "", store.ET1("render-request", "", "Conditioning",
			"the conditioning bundle combines a declared single perspective with a declared perspective set — the mixed posture is refused, never composed implicitly; a formation is either single-perspective (PC-02) or multi-perspective (MPV-RL-1), never both (MPV-RL-1 §5)")
	}

	var b strings.Builder
	b.WriteString("UNDERSTANDING FORMATION REQUEST (D-4 materialised provider request; AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-04 D4-P1)\n")
	b.WriteString("\nINSTRUCTION ENVELOPE\n")
	b.WriteString(renderInstructionEnvelope(req.Strategy.Vocabularies))
	b.WriteString("\nUNDERSTANDING STRATEGY\n")
	b.WriteString("Strategy: " + req.Strategy.ID + "/" + req.Strategy.Version + " (schema " + req.Strategy.SchemaVersion + "; digest " + req.Strategy.Digest + ")\n")
	b.WriteString("\nREASONING GOAL\n")
	b.WriteString("Aim: " + req.Goal.Aim + "\n")
	b.WriteString("Resolution posture: " + req.Goal.Resolution + "\n")

	items, posture, err := renderOrder(req, cond)
	if err != nil {
		return "", err
	}
	if cond != nil {
		b.WriteString("\nDECLARED CONDITIONING (PC-02 EXECUTION-01 §4 / MPV-RL-1 — generation inputs, never lineage metadata)\n")
		if cond.MultiPerspective() {
			if err := renderMultiPerspectiveBlock(&b, cond); err != nil {
				return "", err
			}
		} else {
			renderConditioningBlock(&b, cond)
		}
	} else {
		b.WriteString("\nCONDITIONING: none declared — the unconditioned posture of record (PC-02 EXECUTION-01 §4; every recorded digest invariant executes there)\n")
	}

	b.WriteString("\nADMITTED KNOWLEDGE CONTENT (" + posture + "; " + strconv.Itoa(len(items)) + " items in final order)\n")
	b.WriteString(renderKnowledgeContent(req, items))

	if req.Evidence != nil {
		b.WriteString("\nRELATIONSHIP CONTENT (dereference-by-effect, DP-2; corpus-scoped — no widening beyond the declared corpus, PCG-9)\n")
		renderRelationshipBlocks(&b, req.Evidence.Manifest.Relationships)
		b.WriteString("\nDEREFERENCE EXCLUSIONS (no-widening evidence surface; every exclusion explained, never silent)\n")
		if len(req.Evidence.Manifest.Exclusions) == 0 {
			b.WriteString("(none — every corpus-scoped relationship projected)\n")
		}
		for _, x := range req.Evidence.Manifest.Exclusions {
			b.WriteString(refString(x.Reference) + ": " + x.Reason + "\n")
		}
		b.WriteString("\nDEREFERENCE MANIFEST (D4-I3 — the authoritative record of what content entered formation)\n")
		m := req.Evidence.Manifest
		b.WriteString("Manifest digest: " + req.Evidence.Digest + " (" + strconv.Itoa(len(m.Assertions)) + " assertion blocks, " +
			strconv.Itoa(len(m.Relationships)) + " relationship blocks, " + strconv.Itoa(len(m.Exclusions)) + " exclusions, over " +
			strconv.Itoa(len(m.Corpus)) + " declared corpus references)\n")
	} else {
		b.WriteString("\nFORMATION POSTURE: identity-only (pre-D-4; CF-SYN-1 before state) — admitted references carry no dereferenced content; formation reasons over knowledge identity, never knowledge content\n")
	}
	return b.String(), nil
}

// RequestIdentityDigest derives the canonical request-identity digest
// (TD-SYN-7A): a SHA-256 over the materialised request render. Deterministic,
// wall-clock-free, provider-agnostic — identical declared requests render and
// digest identically across providers by construction.
func RequestIdentityDigest(req ProviderRequest) string {
	render, err := RenderRequest(req)
	if err != nil {
		// A request that cannot render cannot execute: the digest of record is
		// the empty string, and the formation surface refuses before digesting.
		return ""
	}
	h := sha256.Sum256([]byte(render))
	return hex.EncodeToString(h[:])
}

// renderOrder resolves the admitted-item render order and the posture label:
// the unconditioned posture renders the working set in final selection order;
// the conditioned and multi-perspective postures render the declared
// evidence-prioritisation order under the identical PI-4 fail-closed walk the
// echo provider executes (SELECTION FAILURE on an unadmitted or duplicated
// reference — the declared prioritisation is consumed exactly as declared,
// never repaired, re-ordered or defaulted).
func renderOrder(req ProviderRequest, cond *Conditioning) ([]perspective.WorkingSetItem, string, error) {
	items := req.WorkingSet.Items
	if cond == nil {
		return items, "unconditioned posture of record", nil
	}
	if cond.MultiPerspective() {
		ordered, err := prioritisationOrder(req, cond)
		if err != nil {
			return nil, "", err
		}
		return ordered, "multi-perspective-conditioned posture (MPV-RL-1), declared prioritisation order", nil
	}
	if cond.conditioned() {
		ordered, err := prioritisationOrder(req, cond)
		if err != nil {
			return nil, "", err
		}
		return ordered, "perspective-conditioned posture (PC-02), declared prioritisation order", nil
	}
	return items, "vocabulary-only conditioning posture", nil
}

// prioritisationOrder walks the declared EvidencePrioritisation exactly as the
// echo provider's PI-4 walk: every declared reference must resolve to an
// admitted working-set item and must be declared exactly once.
func prioritisationOrder(req ProviderRequest, cond *Conditioning) ([]perspective.WorkingSetItem, error) {
	const op = "render-request"
	admitted := make(map[string]perspective.WorkingSetItem, len(req.WorkingSet.Items))
	for _, item := range req.WorkingSet.Items {
		admitted[item.Reference.TargetClass+"\x00"+item.Reference.Identifier] = item
	}
	ordered := make([]perspective.WorkingSetItem, 0, len(cond.EvidencePrioritisation))
	seen := make(map[string]bool, len(cond.EvidencePrioritisation))
	for _, ref := range cond.EvidencePrioritisation {
		key := ref.TargetClass + "\x00" + ref.Identifier
		item, ok := admitted[key]
		if !ok {
			return nil, store.ET1(op, "", "Evidence Prioritisation",
				"PI-4 evidence prioritisation declares "+ref.TargetClass+"/"+ref.Identifier+" which is not an admitted working-set reference — the declared prioritisation is consumed exactly as declared; an unadmitted reference is a selection failure and is refused (SELECTION FAILURE; PC-02 ADDENDUM-02 §4)")
		}
		if seen[key] {
			return nil, store.ET1(op, "", "Evidence Prioritisation",
				"PI-4 evidence prioritisation declares "+ref.TargetClass+"/"+ref.Identifier+" more than once — the declared prioritisation is a strict order; a duplicated reference is a selection failure and is refused (SELECTION FAILURE)")
		}
		seen[key] = true
		ordered = append(ordered, item)
	}
	return ordered, nil
}

// renderInstructionEnvelope renders the provider-agnostic nine-section
// contract instruction over the strategy-declared vocabularies (modelled on
// the realised LRV live-transport instruction block; identical structure, no
// provider-specific clauses, no execution salt).
func renderInstructionEnvelope(v StrategyVocabularies) string {
	return "You are executing one Understanding Generation step over an admitted " +
		"evidence estate. Produce exactly one structured document and nothing " +
		"else — no preamble, no commentary, no markdown fencing.\n" +
		"The document has nine sections, in this order:\n" +
		"1. SCHEMA VERSION — the literal value: " + URSchemaVersion + "\n" +
		"2. SUMMARY — one paragraph interpreting the admitted estate against the interpretive aim.\n" +
		"3. FINDINGS — zero or more entries: ordinal (0-based, contiguous), class (one of: " +
		strings.Join(v.FindingClasses, ", ") + "), statement, evidence ordinals anchoring the finding.\n" +
		"4. EVIDENCE — zero or more entries: ordinal, reference (exactly one of the admitted references listed below), " +
		"quote (the verbatim quotation from that reference — quotation only, never paraphrase).\n" +
		"5. REASONING TRACE — the ordered steps of your interpretation, in order.\n" +
		"6. PROPOSED ASSERTIONS — zero or more entries: ordinal (0-based, contiguous), class (one of: " +
		strings.Join(v.ProposalClasses, ", ") + "), statement, evidence ordinals, status recommendation (one of: " +
		strings.Join(v.StatusRecommendationClasses, ", ") + "). A status recommendation is a recommendation only — never a decision.\n" +
		"7. PROPOSED RELATIONSHIPS — zero or more entries: ordinal, type (one of: " +
		strings.Join(v.RelationshipTypes, ", ") + "), subject evidence ordinal, object evidence ordinal, statement.\n" +
		"8. CONFIDENCE RECOMMENDATIONS — optional; key and recommendation; never a canonical confidence, fact status, " +
		"visibility classification, approval state or grant of authority; keys naming those surfaces are invalid.\n" +
		"9. EXPLANATION — one paragraph disclosing the posture of this execution.\n" +
		"Rules that bind every section: anchor only to the admitted references listed below; quote verbatim from the " +
		"admitted content; use only the declared vocabulary values; ordinals are 0-based and contiguous; every evidence " +
		"ordinal indexes this response's own EVIDENCE section; if the admitted estate does not support a finding, " +
		"assertion or relationship, omit it — an omitted element is a valid disclosure, a fabricated element is not.\n"
}

// renderConditioningBlock renders the single-perspective conditioning carriage
// (PI-1..PI-5, LV-1, LV-2, confidence families) as declared inputs.
func renderConditioningBlock(b *strings.Builder, cond *Conditioning) {
	lensPosture := "empty-chain Serial posture"
	if len(cond.LensChain) > 0 {
		lensPosture = "chain " + strings.Join(cond.LensChain, " → ")
	}
	explanation := cond.PerspectiveExplanation
	if !trimNonEmpty(explanation) {
		explanation = "(none declared — disclosed absence, never derived)"
	}
	fmt.Fprintf(b, "PI-1 Declared perspective: %s\n", cond.DeclaredPerspective)
	fmt.Fprintf(b, "PI-2 Lens chain: %s\n", lensPosture)
	fmt.Fprintf(b, "PI-3 Question being resolved: %s\n", cond.ReasoningQuestion)
	fmt.Fprintf(b, "PI-4 Evidence prioritisation: the admitted references are listed in the declared prioritisation order; a reference listed earlier carries greater interpretive priority.\n")
	fmt.Fprintf(b, "PI-5 Perspective explanation: %s\n", explanation)
	fmt.Fprintf(b, "LV-1 Lens vocabulary carriage: %s\n", lensVocabularyValue(cond.LensVocabularies))
	fmt.Fprintf(b, "LV-2 Lens conditioning carriage: %s\n", lensConditioningValue(cond.LensConditionings))
	fmt.Fprintf(b, "You reason from within the declared perspective: prioritise the evidence and interpretive posture of that perspective, keep its truth model distinct, and never silently reconcile it against another perspective's truth model.\n")
	fmt.Fprintf(b, "%s\n", confidenceFamilyInstruction(cond))
}

// renderMultiPerspectiveBlock renders the multi-perspective conditioning
// carriage (MPV-1..MPV-3, PI-2..PI-4, LV-1, LV-2, confidence families) as
// declared inputs.
func renderMultiPerspectiveBlock(b *strings.Builder, cond *Conditioning) error {
	set := cond.PerspectiveSet
	strategy := cond.ConflictStrategy
	if len(set) == 0 {
		return store.ET1("render-request", "", "Perspective Set",
			"a multi-perspective execution declares an empty perspective set — the declared set is consumed exactly as declared (MPV-RL-1 §5)")
	}
	lensPosture := "empty-chain Serial posture"
	if len(cond.LensChain) > 0 {
		lensPosture = "chain " + strings.Join(cond.LensChain, " → ")
	}
	setTrace := make([]string, 0, len(set))
	setNames := make([]string, 0, len(set))
	for _, m := range set {
		weight := "no declared weight"
		if m.Weight > 0 {
			weight = "weight " + strconv.FormatFloat(m.Weight, 'f', -1, 64)
		}
		explanation := m.Explanation
		if strings.TrimSpace(explanation) == "" {
			explanation = "no declared explanation"
		}
		setTrace = append(setTrace, m.Name+" ("+weight+"; explanation: "+explanation+")")
		setNames = append(setNames, m.Name)
	}
	fmt.Fprintf(b, "MPV-1 Declared perspective set (%d members, declared order): %s\n", len(set), strings.Join(setTrace, "; "))
	fmt.Fprintf(b, "MPV-2 Declared conflict strategy: %s (%s)\n", strategy, ConflictStrategyPosture(strategy))
	fmt.Fprintf(b, "MPV-3 Attribution: for each finding, proposed assertion or proposed relationship, disclose which declared perspective(s) its reasoning follows, resolved under the declared conflict strategy.\n")
	fmt.Fprintf(b, "PI-2 Lens chain: %s\n", lensPosture)
	fmt.Fprintf(b, "PI-3 Question being resolved: %s\n", cond.ReasoningQuestion)
	fmt.Fprintf(b, "PI-4 Evidence prioritisation: the admitted references are listed in the declared prioritisation order (the union of the members' declared priorities, in declared member order).\n")
	fmt.Fprintf(b, "LV-1 Lens vocabulary carriage: %s\n", lensVocabularyValue(cond.LensVocabularies))
	fmt.Fprintf(b, "LV-2 Lens conditioning carriage: %s\n", lensConditioningValue(cond.LensConditionings))
	fmt.Fprintf(b, "You produce ONE understanding formation from within the declared perspective set: every declared perspective conditions this formation simultaneously — never silently collapse, reconcile or drop a declared perspective; resolve conflicts only under the declared strategy and keep them visible in EXPLANATION.\n")
	fmt.Fprintf(b, "%s\n", confidenceFamilyInstruction(cond))
	return nil
}

// lensVocabularyValue renders the LV-1 carriage value (or the disclosed
// absence) — identical format to the echo provider's trace disclosure.
func lensVocabularyValue(vocs []lens.LensVocabulary) string {
	if len(vocs) == 0 {
		return "(none declared — disclosed absence, never derived)"
	}
	parts := make([]string, 0, len(vocs))
	for _, v := range vocs {
		parts = append(parts, v.LensID+" ("+strings.Join(v.Terms, ", ")+")")
	}
	return strings.Join(parts, "; ")
}

// lensConditioningValue renders the LV-2 carriage value (or the disclosed
// absence) — identical format to the echo provider's trace disclosure.
func lensConditioningValue(conds []lens.LensConditioning) string {
	if len(conds) == 0 {
		return "(none declared — disclosed absence, never derived)"
	}
	parts := make([]string, 0, len(conds))
	for _, c := range conds {
		concepts := "(none declared)"
		if len(c.Concepts) > 0 {
			concepts = strings.Join(c.Concepts, ", ")
		}
		parts = append(parts, c.LensID+" (reasoning emphasis: "+c.ReasoningEmphasis+
			"; domain salience: "+strings.Join(c.DomainSalience, ", ")+
			"; explanation emphasis: "+strings.Join(c.ExplanationEmphasis, ", ")+
			"; concepts: "+concepts+")")
	}
	return strings.Join(parts, "; ")
}

// confidenceFamilyInstruction renders the declared confidence-family carriage
// (ADDENDUM-02 §6): families deduplicated and sorted, or the disclosed
// absence when none are declared.
func confidenceFamilyInstruction(cond *Conditioning) string {
	families := make([]string, 0, len(cond.ConfidenceFamilies))
	seen := make(map[string]bool, len(cond.ConfidenceFamilies))
	for _, f := range cond.ConfidenceFamilies {
		if !seen[f] {
			seen[f] = true
			families = append(families, f)
		}
	}
	sort.Strings(families)
	if len(families) == 0 {
		return "No confidence families are declared for this execution: never declare a confidence_family field."
	}
	return "Where the contract admits the optional confidence_family field, declare exactly one of the declared families below — a classification, never a confidence value. Declared confidence families: " + strings.Join(families, ", ")
}

// renderKnowledgeContent renders the admitted items in final order. When
// dereference Evidence is carried, every item carrying an assertion block
// renders its dereferenced content (D4-I1); items without a block (declared
// conditioning artefacts such as lenses and perspectives) render metadata-only
// with the disclosed class posture — D04-D1 §6: declared conditioning enters
// formation through the conditioning bundle, never as knowledge content. With
// no Evidence, items render identity-only.
func renderKnowledgeContent(req ProviderRequest, items []perspective.WorkingSetItem) string {
	var b strings.Builder
	blocks := map[string]dereference.AssertionBlock{}
	if req.Evidence != nil {
		for _, a := range req.Evidence.Manifest.Assertions {
			blocks[refString(a.Reference)] = a
		}
	}
	for i, item := range items {
		key := item.Reference.TargetClass + "/" + item.Reference.Identifier
		fmt.Fprintf(&b, "[%d] %s (disposition %s)\n", i, key, item.Disposition)
		if block, ok := blocks[key]; ok {
			fmt.Fprintf(&b, "    Statement: %s\n", block.Statement)
			fmt.Fprintf(&b, "    Fact status: %s\n", block.FactStatus)
			fmt.Fprintf(&b, "    Canonical confidence: %s\n", block.CanonicalConfidence)
			fmt.Fprintf(&b, "    Provenance: %s\n", block.Provenance)
			fmt.Fprintf(&b, "    Visibility: %s\n", block.VisibilityClassification)
			fmt.Fprintf(&b, "    Revision pin: %d\n", block.RevisionPin)
			fmt.Fprintf(&b, "    Content digest: %s\n", block.ContentDigest)
			fmt.Fprintf(&b, "    Lineage (projected as references, never dereferenced — one-hop depth, D04-A2): derived-from [%s]; supersedes [%s]; contradictions [%s]; evidence [%s]\n",
				refListValue(block.DerivedFrom), refListValue(block.Supersedes), refListValue(block.Contradictions), refListValue(block.Evidence))
		} else if req.Evidence != nil {
			fmt.Fprintf(&b, "    (no dereferenced knowledge content — %s is a declared conditioning artefact class; conditioning artefacts enter formation through the declared conditioning bundle, never as knowledge content — D04-D1 §6)\n", item.Reference.TargetClass)
		}
		if !trimNonEmpty(item.Explanation) {
			fmt.Fprintf(&b, "    Selection basis: Disposition %s\n", item.Disposition)
		} else {
			fmt.Fprintf(&b, "    Selection basis: %s\n", item.Explanation)
		}
	}
	return b.String()
}

// renderRelationshipBlocks renders the corpus-scoped relationship blocks (D4-I2)
// with the direction-derivation disclosure: the contract carries no direction
// field; the direction is derived from the declared participant order (first
// participant → second) and the derivation is disclosed wherever the block is
// rendered (IMPLEMENTATION-04 mandatory disclosure).
func renderRelationshipBlocks(b *strings.Builder, rels []dereference.RelationshipBlock) {
	if len(rels) == 0 {
		b.WriteString("(none — no corpus-scoped relationship projected)\n")
		return
	}
	for _, r := range rels {
		parts := make([]string, 0, len(r.Participants))
		for _, p := range r.Participants {
			parts = append(parts, refString(p))
		}
		fmt.Fprintf(b, "%s\n    Type: %s\n    Direction: %s (derived from the declared participant order — first participant to second; the contract carries no direction field, disclosed per IMPLEMENTATION-04)\n    Participants: %s\n    Acceptance state: %s\n    Confidence: %s\n    Strength: %s\n    Revision pin: %d\n    Content digest: %s\n",
			refString(r.Reference), r.Type, r.Direction, strings.Join(parts, ", "),
			r.RelationshipAcceptanceState, r.Confidence, r.Strength, r.RevisionPin, r.ContentDigest)
	}
}

// refString renders one typed record reference as its compound
// "<target_class>/<identifier>" identity.
func refString(r gen.RecordReference) string {
	return r.TargetClass + "/" + r.Identifier
}

// dereferenceCarriageTrace renders the RD-1 reasoning-trace line disclosed by
// the echo provider when a request carries dereference evidence — the runtime
// records that formation reasoned over content, not identity (CF-SYN-1
// closure). When Evidence is nil the trace is never emitted (additive-nil).
func dereferenceCarriageTrace(e *dereference.Evidence) string {
	if e == nil || e.Manifest == nil {
		return "RD-1 dereference carriage: 0 assertion blocks, 0 relationship blocks (no manifest of record; identity-only posture)"
	}
	return fmt.Sprintf("RD-1 dereference carriage: %d assertion blocks, %d relationship blocks (manifest digest %s; D04 content-aware posture)",
		len(e.Manifest.Assertions), len(e.Manifest.Relationships), e.Manifest.Digest)
}

// dereferenceBlockFor returns the dereferenced assertion block of record for
// one admitted working-set reference, keyed by compound class/identifier
// identity. Absence is reported, never defaulted — the caller keeps the legacy
// quote over a missing block rather than fabricating content.
func dereferenceBlockFor(e *dereference.Evidence, ref gen.RecordReference) (dereference.AssertionBlock, bool) {
	if e == nil || e.Manifest == nil {
		return dereference.AssertionBlock{}, false
	}
	key := refString(ref)
	for _, b := range e.Manifest.Assertions {
		if refString(b.Reference) == key {
			return b, true
		}
	}
	return dereference.AssertionBlock{}, false
}

// contentStampSuffix renders the finding carriage suffix that makes an echo
// finding carry the projected content identity — fact status, canonical
// confidence, revision pin and content digest (TD-D04-I2) — so the echo
// posture demonstrates that understanding reasons over stamped knowledge
// content rather than the bare statement.
func contentStampSuffix(b dereference.AssertionBlock) string {
	return fmt.Sprintf(" — fact status %s, canonical confidence %s, revision pin %d, content digest %s",
		b.FactStatus, b.CanonicalConfidence, b.RevisionPin, b.ContentDigest)
}

// refListValue renders a reference list as a comma-joined compound-identity
// string, or the disclosed absence when empty.
func refListValue(refs []gen.RecordReference) string {
	if len(refs) == 0 {
		return "none"
	}
	parts := make([]string, 0, len(refs))
	for _, r := range refs {
		parts = append(parts, refString(r))
	}
	return strings.Join(parts, ", ")
}
