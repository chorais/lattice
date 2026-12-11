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
	"sort"
	"strconv"
	"strings"

	"github.com/chorais/lattice/internal/lens"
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

// Deterministic declares the echo provider's deterministic execution posture
// (DESIGN-04 D04-A4; IMPLEMENTATION-04 ADDENDUM-02 §11): the echo participates
// in Tier R1 replay (re-execution with byte-identity expectation) and its
// request-identity digest is re-derivable (TD-SYN-7A).
func (p *EchoProvider) Deterministic() bool { return true }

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
	if cond.MixedPosture() {
		return ProviderOutput{}, store.ET1("echo-provider", "", "Conditioning",
			"the conditioning bundle combines a declared single perspective with a declared perspective set — the mixed posture is refused, never composed implicitly; a formation is either single-perspective (PC-02) or multi-perspective (MPV-RL-1), never both (MPV-RL-1 §5)")
	}
	if cond.MultiPerspective() {
		return p.executeMultiPerspective(req, cond)
	}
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
	// D-4 dereference carriage (IMPLEMENTATION-04 D4-I1): the RD-1 trace line
	// discloses the dereference carriage exactly when dereferenced content is
	// carried. With a nil Evidence the trace is unchanged — every recorded
	// unconditioned posture of record stays byte-identical (RL1 §11 additive-nil
	// protection; no invariant shift).
	if req.Evidence != nil {
		out.ReasoningTrace = append(out.ReasoningTrace, dereferenceCarriageTrace(req.Evidence))
	}

	for i, item := range items {
		quote := item.Explanation
		if !trimNonEmpty(quote) {
			quote = "Disposition " + item.Disposition
		}
		contentStamp := ""
		if req.Evidence != nil {
			if block, ok := dereferenceBlockFor(req.Evidence, item.Reference); ok {
				// D-4 content-aware posture: the evidence quote becomes the
				// dereferenced statement and the finding carries the content stamp —
				// the understanding reasons over knowledge content, not identity
				// (CF-SYN-1 closure). Without a block for this reference the legacy
				// quote is kept defensively — nothing is fabricated over an absent
				// dereference.
				quote = block.Statement
				contentStamp = contentStampSuffix(block)
			}
		}
		out.Evidence = append(out.Evidence, ProviderEvidence{
			Ordinal:   i,
			Reference: item.Reference,
			Quote:     quote,
		})
		out.Findings = append(out.Findings, ProviderFinding{
			Ordinal: i,
			Class:   vocab.FindingClasses[i%len(vocab.FindingClasses)],
			Statement: fmt.Sprintf("Echo finding over admitted item %s/%s (disposition %s): %s%s",
				item.Reference.TargetClass, item.Reference.Identifier, item.Disposition, quote, contentStamp),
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
//
// LV-1 (RL-1): when the conditioning additionally carries a declared lens
// vocabulary carriage, the vocabulary enters the document as actual
// generation content — the carriage is disclosed on the reasoning trace and
// each finding/proposal discloses which declared vocabulary terms its
// admitted item's declared basis matches, so what the understanding notices
// varies with the declared lens vocabulary and never with example-specific
// branching (AC-RL-1 posture). With no carriage present the derivation is
// unchanged: byte-identical to every recorded PC-02 conditioned run (RL1 §11
// architecture protection).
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
	if len(cond.LensVocabularies) > 0 {
		carriage := make([]string, 0, len(cond.LensVocabularies))
		for _, v := range cond.LensVocabularies {
			carriage = append(carriage, v.LensID+" ("+strings.Join(v.Terms, ", ")+")")
		}
		out.ReasoningTrace = append(out.ReasoningTrace,
			"LV-1 lens vocabulary carriage: "+strings.Join(carriage, "; "))
	}
	// LV-2 conditioning carriage (RL-2): what each declared lens conditioning
	// projects into generation as declared inputs — reasoning emphasis, domain
	// salience and explanation emphasis — disclosed on the trace so an
	// independent reviewer can explain the carriage from the declared lens
	// records alone (AC-RL-7 posture). With no carriage present the derivation
	// below is unchanged (RL1 §11 architecture protection).
	if len(cond.LensConditionings) > 0 {
		carriage := make([]string, 0, len(cond.LensConditionings))
		for _, c := range cond.LensConditionings {
			carriage = append(carriage, c.LensID+" (reasoning emphasis: "+c.ReasoningEmphasis+
				"; domain salience: "+strings.Join(c.DomainSalience, ", ")+
				"; explanation emphasis: "+strings.Join(c.ExplanationEmphasis, ", ")+")")
		}
		out.ReasoningTrace = append(out.ReasoningTrace,
			"LV-2 lens conditioning carriage: "+strings.Join(carriage, "; "))
	}
	// D-4 dereference carriage (IMPLEMENTATION-04 D4-I1): the RD-1 trace line
	// discloses the dereference carriage exactly when dereferenced content is
	// carried; every recorded conditioned run without dereference stays
	// byte-identical (RL1 §11 additive-nil protection; no invariant shift).
	if req.Evidence != nil {
		out.ReasoningTrace = append(out.ReasoningTrace, dereferenceCarriageTrace(req.Evidence))
	}

	for _, r := range ordered {
		i, item := r.rank, r.item
		key := item.Reference.TargetClass + "/" + item.Reference.Identifier
		quote := item.Explanation
		if !trimNonEmpty(quote) {
			quote = "Disposition " + item.Disposition
		}
		// LV-1 vocabulary notice: what the lens vocabulary causes the
		// understanding to notice on this item, computed deterministically over
		// the declared carriage (AC-RL-1). The declared basis of record is the
		// item's full declared identity and selection basis — the compound
		// reference (target class / declared identifier) plus the declared
		// selection explanation — both of which are disclosed verbatim in the
		// statements below, so the notice is explainable from the declared
		// inputs alone (AC-RL-7). With no carriage present the note is empty
		// and the statements below are byte-identical to the recorded PC-02
		// conditioned posture.
		declaredBasis := key + " " + quote
		vocabNote := ""
		if len(cond.LensVocabularies) > 0 {
			notices := lensVocabularyNotices(cond.LensVocabularies, declaredBasis)
			if len(notices) > 0 {
				vocabNote = " through lens vocabulary notice " + strings.Join(notices, "; ")
			} else {
				vocabNote = " with no declared lens vocabulary match (absence disclosed)"
			}
		}
		// LV-2 conditioning salience note (RL-2): which declared conditioning
		// concepts this item's declared basis matches, ranked by matched-concept
		// count descending (declared order as tie-break) — the deterministic
		// salience ranking that enters generation as a declared input (AC-RL2-1
		// posture). With no carriage present the note is empty and the
		// statements below are byte-identical to every recorded run.
		condNote := ""
		if len(cond.LensConditionings) > 0 {
			salience := lensConditioningSalience(cond.LensConditionings, declaredBasis)
			if len(salience) > 0 {
				condNote = " under lens conditioning salience " + strings.Join(salience, "; ")
			} else {
				condNote = " with no lens conditioning salience match (absence disclosed)"
			}
		}
		// D-4 dereference carriage (IMPLEMENTATION-04 D4-I1): the evidence quote
		// and the finding content substitute the dereferenced statement exactly
		// when dereferenced content is carried — the declared basis of record
		// (above) stays computed from the ORIGINAL selection basis, so the LV-1
		// and LV-2 notices stay stable with the content carriage. With a nil
		// Evidence both substitutions are inert: byte-identical to every recorded
		// conditioned run (RL1 §11 additive-nil protection; no invariant shift).
		evidenceQuote := quote
		contentStamp := ""
		if req.Evidence != nil {
			if block, ok := dereferenceBlockFor(req.Evidence, item.Reference); ok {
				evidenceQuote = block.Statement
				contentStamp = contentStampSuffix(block)
			}
		}
		out.Evidence = append(out.Evidence, ProviderEvidence{
			Ordinal:   i,
			Reference: item.Reference,
			Quote:     evidenceQuote,
		})
		out.Findings = append(out.Findings, ProviderFinding{
			Ordinal: i,
			Class:   vocab.FindingClasses[i%len(vocab.FindingClasses)],
			Statement: fmt.Sprintf("Conditioned echo finding [priority %d] under perspective %s%s%s over admitted item %s (disposition %s): %s%s",
				i, cond.DeclaredPerspective, vocabNote, condNote, key, item.Disposition, evidenceQuote, contentStamp),
			EvidenceOrdinals: []int{i},
		})
		recommendation := vocab.StatusRecommendationClasses[i%len(vocab.StatusRecommendationClasses)]
		ap := ProviderAssertionProposal{
			Ordinal: i,
			Class:   vocab.ProposalClasses[i%len(vocab.ProposalClasses)],
			Statement: fmt.Sprintf("Conditioned Derived Assertion Proposal [priority %d] under perspective %s%s%s over admitted item %s — perspective-conditioned echo posture; a recommendation, never a decision.",
				i, cond.DeclaredPerspective, vocabNote, condNote, key),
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
	// LV-2 explanation disclosure (RL-2): the explanation names the
	// conditioning carriage as a declared input of record — the runtime can
	// explain what the lens changed (the carriage, the salience ranking) and
	// that it remains a conditioning, never a governance surface (AC-RL2-6/7
	// posture). With no carriage present the explanation is unchanged.
	if len(cond.LensConditionings) > 0 {
		out.Explanation += " Lens conditioning carriage (LV-2): reasoning emphasis, domain salience, explanation emphasis and concept salience ranking entered generation as declared inputs — a conditioning, never a governance surface."
	}
	return out, nil
}

// lensVocabularyNotices computes the LV-1 vocabulary notice for one admitted
// item over the declared carriage: for each declared lens vocabulary in
// declared order, the declared terms matched by the item's declared basis of
// record — the compound reference (target class / declared identifier) and
// the declared selection explanation, both disclosed verbatim in the emitted
// statements — matched case-insensitively, in declared term order. A
// vocabulary whose terms match nothing contributes no notice — absence is
// disclosed, never fabricated (AC-RL-7 posture: an independent reviewer can
// explain exactly why two lens executions differ by comparing the declared
// vocabularies and the declared basis of record alone).
func lensVocabularyNotices(vocab []lens.LensVocabulary, basis string) []string {
	notices := make([]string, 0, len(vocab))
	lowered := strings.ToLower(basis)
	for _, v := range vocab {
		matched := make([]string, 0, len(v.Terms))
		for _, term := range v.Terms {
			if term != "" && strings.Contains(lowered, strings.ToLower(term)) {
				matched = append(matched, term)
			}
		}
		if len(matched) > 0 {
			notices = append(notices, v.LensID+":"+strings.Join(matched, "|"))
		}
	}
	return notices
}

// lensConditioningSalience computes the LV-2 conditioning salience notice for
// one admitted item over the declared conditioning carriage: for each declared
// lens conditioning, the declared concepts matched by the item's declared basis
// of record — the compound reference (target class / declared identifier) and
// the declared selection explanation, both disclosed verbatim in the emitted
// statements — matched case-insensitively, in declared concept order. Entries
// are ranked by matched-concept count descending with declared order preserved
// as the tie-break (a stable sort over the declared-order input): the salience
// ranking is therefore a deterministic function of the declared conditioning
// and the declared basis alone (AC-RL2-1; AC-RL-7 posture). A conditioning
// whose concepts match nothing contributes no notice — absence is disclosed,
// never fabricated.
func lensConditioningSalience(cond []lens.LensConditioning, basis string) []string {
	type salienceEntry struct {
		notice  string
		matched int
	}
	lowered := strings.ToLower(basis)
	entries := make([]salienceEntry, 0, len(cond))
	for _, c := range cond {
		matched := make([]string, 0, len(c.Concepts))
		for _, term := range c.Concepts {
			if term != "" && strings.Contains(lowered, strings.ToLower(term)) {
				matched = append(matched, term)
			}
		}
		if len(matched) > 0 {
			entries = append(entries, salienceEntry{
				notice:  c.LensID + ":" + strings.Join(matched, "|"),
				matched: len(matched),
			})
		}
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].matched > entries[j].matched })
	notices := make([]string, 0, len(entries))
	for _, e := range entries {
		notices = append(notices, e.notice)
	}
	return notices
}

// executeMultiPerspective derives the multi-perspective-conditioned echo
// document (MPV-RL-1A/1B, AUTHORITY-ECOS-F-16-MPV-RL-1): a declared
// perspective set — multiple declared perspectives simultaneously conditioning
// ONE understanding formation — with its declared conflict strategy consumed
// exactly as declared. The derivation is a deterministic function of the
// declared set, the declared strategy and the admitted estate — no
// example-specific branch exists (AC-PCX-4 posture carried forward).
//
// Every declared member, its weight and the declared strategy enter generation
// as actual inputs (AC-MPV-RL-1 posture); attribution is computed
// deterministically per admitted item over the declared basis of record and
// disclosed per the declared strategy (AC-MPV-RL-2..4; TD-MPV-RL-1/2 posture:
// contributions attributable, conflicts classified, nothing silently
// collapsed). The PI-4 fail-closed walk below is identical to the
// single-perspective path: the declared prioritisation is consumed exactly as
// declared, never repaired.
func (p *EchoProvider) executeMultiPerspective(req ProviderRequest, cond *Conditioning) (ProviderOutput, error) {
	const op = "echo-provider"
	vocab := req.Strategy.Vocabularies
	set := cond.PerspectiveSet
	strategy := cond.ConflictStrategy

	// — MPV fail-closed validation (MPV-RL-1 §5: no implicit conflict behaviour
	// permitted): the declared set and strategy are consumed exactly as
	// declared — every refusal below is a typed CONDITIONING FAILURE, never a
	// repair, default or silent coercion.
	if len(set) == 0 {
		return ProviderOutput{}, store.ET1(op, "", "Perspective Set",
			"a multi-perspective execution declares an empty perspective set — the declared set is consumed exactly as declared; an empty set is a conditioning failure and is refused (MPV-RL-1 §5)")
	}
	seenMembers := make(map[string]bool, len(set))
	for i, m := range set {
		name := strings.TrimSpace(m.Name)
		if name == "" {
			return ProviderOutput{}, store.ET1(op, "", "Perspective Set",
				fmt.Sprintf("declared perspective-set member %d carries an empty name — perspective identity cannot be attributed; the declared set is consumed exactly as declared (MPV-RL-1A)", i+1))
		}
		if seenMembers[strings.ToLower(name)] {
			return ProviderOutput{}, store.ET1(op, "", "Perspective Set",
				fmt.Sprintf("declared perspective-set member %s collides with a previously declared member — perspective identities would collapse; the declared set is consumed exactly as declared (MPV-RL-1A)", name))
		}
		seenMembers[strings.ToLower(name)] = true
		if m.Weight < 0 {
			return ProviderOutput{}, store.ET1(op, "", "Perspective Set",
				fmt.Sprintf("declared perspective-set member %s declares a negative weight — weights are declared inputs, never repaired or coerced (MPV-RL-1A)", name))
		}
	}
	if strings.TrimSpace(strategy) == "" {
		return ProviderOutput{}, store.ET1(op, "", "Conflict Strategy",
			"a multi-perspective execution declares no conflict strategy — no implicit conflict behaviour is permitted (MPV-RL-1 §5); the default-of-record posture is \"visibility\" but it must be explicitly declared")
	}
	if !ConflictStrategyMember(strategy) {
		return ProviderOutput{}, store.ET1(op, "", "Conflict Strategy",
			fmt.Sprintf("declared conflict strategy %q is not a member of the conflict-strategy vocabulary of record %v — strategies are consumed exactly as declared, never repaired or coerced (MPV-RL-1 §4/§5)", strategy, ConflictStrategyVocabulary))
	}
	if strategy == "weighted" {
		for _, m := range set {
			if m.Weight <= 0 {
				return ProviderOutput{}, store.ET1(op, "", "Conflict Strategy",
					fmt.Sprintf("declared conflict strategy \"weighted\" requires every declared member to carry a positive weight; member %s declares no positive weight (MPV-RL-1 §4)", m.Name))
			}
		}
	}

	// — PI-4 fail-closed walk: identical to the single-perspective path (the
	// declared prioritisation is consumed exactly as declared; an unadmitted or
	// duplicated reference is a fail-closed SELECTION FAILURE).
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

	// — MPV-1 set carriage trace: every declared member in declared order,
	// with its declared weight (or the disclosed absence of one) and its
	// declared explanation — the attribution of record is explainable from the
	// declared inputs alone (AC-MPV-RL-10).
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
	out := ProviderOutput{
		SchemaVersion: URSchemaVersion,
		Summary: fmt.Sprintf("Multi-perspective-conditioned echo interpretation: %d prioritised items under understanding strategy %s/%s resolving the question %q from within the declared perspective set {%s} under declared conflict strategy %q.",
			len(ordered), req.Strategy.ID, req.Strategy.Version, cond.ReasoningQuestion, strings.Join(setNames, ", "), strategy),
		ReasoningTrace: []string{
			"MPV-1 perspective set carriage (" + strconv.Itoa(len(set)) + " members, declared order): " + strings.Join(setTrace, "; "),
			"MPV-2 conflict strategy: " + strategy + " (" + ConflictStrategyPosture(strategy) + ")",
			"MPV-3 attribution: each finding and proposal discloses which declared perspective(s) its admitted item's declared basis matches, resolved under the declared conflict strategy — nothing is silently collapsed (AC-MPV-RL-2/3)",
			"PI-2 lens chain: " + lensPosture,
			"PI-3 reasoning question: " + cond.ReasoningQuestion,
			fmt.Sprintf("PI-4 evidence prioritisation: %d admitted references in declared order (working set digest %s)", len(ordered), req.WorkingSet.Digest),
			"Multi-perspective posture: every declared perspective conditions one understanding formation; each perspective truth model is kept distinct and contradictions are never silently reconciled (MPV-RL-1 §2; AC-MPV-RL-8)",
		},
		Explanation: "Multi-perspective-conditioned echo posture (MPV-RL-1): the prioritised estate is echoed from within the declared perspective set {" + strings.Join(setNames, ", ") +
			"} under the declared conflict strategy \"" + strategy + "\" — the set, its weights and explanations, the strategy, the lens chain, the question and the evidence prioritisation entered generation as declared inputs (AC-MPV-RL-1 posture). Attribution is disclosed per admitted item under the declared strategy; no perspective is silently dropped, no conflict is silently resolved. A recommendation, never a decision.",
	}
	if len(cond.LensVocabularies) > 0 {
		carriage := make([]string, 0, len(cond.LensVocabularies))
		for _, v := range cond.LensVocabularies {
			carriage = append(carriage, v.LensID+" ("+strings.Join(v.Terms, ", ")+")")
		}
		out.ReasoningTrace = append(out.ReasoningTrace,
			"LV-1 lens vocabulary carriage: "+strings.Join(carriage, "; "))
	}
	if len(cond.LensConditionings) > 0 {
		carriage := make([]string, 0, len(cond.LensConditionings))
		for _, c := range cond.LensConditionings {
			carriage = append(carriage, c.LensID+" (reasoning emphasis: "+c.ReasoningEmphasis+
				"; domain salience: "+strings.Join(c.DomainSalience, ", ")+
				"; explanation emphasis: "+strings.Join(c.ExplanationEmphasis, ", ")+")")
		}
		out.ReasoningTrace = append(out.ReasoningTrace,
			"LV-2 lens conditioning carriage: "+strings.Join(carriage, "; "))
	}
	// D-4 dereference carriage (IMPLEMENTATION-04 D4-I1): the RD-1 trace line
	// discloses the dereference carriage exactly when dereferenced content is
	// carried; the conditioned derivation stays reference-based otherwise — the
	// declared-basis-of-record doctrine pins attribution (disclosed posture;
	// every recorded conditioned run without dereference stays byte-identical,
	// RL1 §11 additive-nil protection).
	if req.Evidence != nil {
		out.ReasoningTrace = append(out.ReasoningTrace, dereferenceCarriageTrace(req.Evidence))
	}

	for _, r := range ordered {
		i, item := r.rank, r.item
		key := item.Reference.TargetClass + "/" + item.Reference.Identifier
		quote := item.Explanation
		if !trimNonEmpty(quote) {
			quote = "Disposition " + item.Disposition
		}
		declaredBasis := key + " " + quote
		// MPV-3 attribution note: which declared perspective(s) this item's
		// declared basis matches, resolved under the declared conflict strategy
		// — a deterministic function of the declared set, strategy and basis
		// alone (AC-MPV-RL-2/3/7; contested classification feeds TD-MPV-RL-2).
		mpvNote := perspectiveAttributionNote(set, strategy, declaredBasis)
		vocabNote := ""
		if len(cond.LensVocabularies) > 0 {
			notices := lensVocabularyNotices(cond.LensVocabularies, declaredBasis)
			if len(notices) > 0 {
				vocabNote = " through lens vocabulary notice " + strings.Join(notices, "; ")
			} else {
				vocabNote = " with no declared lens vocabulary match (absence disclosed)"
			}
		}
		condNote := ""
		if len(cond.LensConditionings) > 0 {
			salience := lensConditioningSalience(cond.LensConditionings, declaredBasis)
			if len(salience) > 0 {
				condNote = " under lens conditioning salience " + strings.Join(salience, "; ")
			} else {
				condNote = " with no lens conditioning salience match (absence disclosed)"
			}
		}
		// D-4 dereference carriage (IMPLEMENTATION-04 D4-I1): the MPV derivation
		// stays reference-based with the RD-1 trace disclosure above — the
		// declared-basis-of-record doctrine pins attribution; the carriage into
		// formation is disclosed on the reasoning trace and through the
		// materialised request render (MR-1), never silently substituted here
		// (disclosed posture; every recorded MPV run without dereference stays
		// byte-identical, RL1 §11 additive-nil protection).
		out.Evidence = append(out.Evidence, ProviderEvidence{
			Ordinal:   i,
			Reference: item.Reference,
			Quote:     quote,
		})
		out.Findings = append(out.Findings, ProviderFinding{
			Ordinal: i,
			Class:   vocab.FindingClasses[i%len(vocab.FindingClasses)],
			Statement: fmt.Sprintf("Multi-perspective-conditioned echo finding [priority %d] under perspective set {%s}%s%s%s over admitted item %s (disposition %s): %s",
				i, strings.Join(setNames, ", "), mpvNote, vocabNote, condNote, key, item.Disposition, quote),
			EvidenceOrdinals: []int{i},
		})
		recommendation := vocab.StatusRecommendationClasses[i%len(vocab.StatusRecommendationClasses)]
		ap := ProviderAssertionProposal{
			Ordinal: i,
			Class:   vocab.ProposalClasses[i%len(vocab.ProposalClasses)],
			Statement: fmt.Sprintf("Multi-perspective-conditioned Derived Assertion Proposal [priority %d] under perspective set {%s}%s%s%s over admitted item %s — multi-perspective-conditioned echo posture; a recommendation, never a decision.",
				i, strings.Join(setNames, ", "), mpvNote, vocabNote, condNote, key),
			EvidenceOrdinals:     []int{i},
			StatusRecommendation: recommendation,
		}
		if family, ok := cond.ConfidenceFamilies[key]; ok && trimNonEmpty(family) {
			ap.ConfidenceFamily = family
		}
		out.ProposedAssertions = append(out.ProposedAssertions, ap)
	}
	out.Explanation += " Perspective set carriage (MPV-1..MPV-3): the declared set, the declared conflict strategy and per-item attribution entered generation as declared inputs — a conditioning, never a governance surface."
	return out, nil
}

// perspectiveAttribution computes which declared perspective-set members match
// one admitted item's declared basis of record (the compound reference and the
// declared selection explanation, both disclosed verbatim in the emitted
// statements): a member matches when its lowered trimmed name is a substring
// of the lowered basis, or when any whitespace-field token of its lowered
// explanation of four or more runes is a substring. Matches are returned in
// declared order — a deterministic function of the declared set and basis
// alone (AC-MPV-RL-2/3/7 posture).
func perspectiveAttribution(set []PerspectiveCarriage, basis string) []int {
	lowered := strings.ToLower(basis)
	matches := make([]int, 0, len(set))
	for i, m := range set {
		name := strings.ToLower(strings.TrimSpace(m.Name))
		matched := name != "" && strings.Contains(lowered, name)
		if !matched {
			for _, field := range strings.Fields(strings.ToLower(m.Explanation)) {
				if len([]rune(field)) >= 4 && strings.Contains(lowered, field) {
					matched = true
					break
				}
			}
		}
		if matched {
			matches = append(matches, i)
		}
	}
	return matches
}

// perspectiveAttributionNote renders the MPV-3 attribution note for one
// admitted item under the declared conflict strategy: which declared
// perspective(s) the item's declared basis matches and how the strategy
// resolves them. Zero matches disclose the absence (never fabricated); a
// contested match (two or more members) is classified per strategy —
// visibility attributes all matches with no winner, priority and ordered
// disclose the overridden/later-ordered members, weighted ranks by declared
// weight with declared-order ties, and hybrid falls back to visibility when
// all contested matches share the top declared weight. The note is a
// deterministic function of the declared set, strategy and basis alone.
func perspectiveAttributionNote(set []PerspectiveCarriage, strategy, basis string) string {
	matches := perspectiveAttribution(set, basis)
	if len(matches) == 0 {
		return " with perspective attribution unattributed (absence disclosed)"
	}
	names := make([]string, len(matches))
	for j, idx := range matches {
		names[j] = set[idx].Name
	}
	if len(matches) == 1 {
		return " attributed to declared perspective " + names[0]
	}
	// — Contested attribution (≥ 2 matches): resolved per the declared
	// strategy, never silently collapsed (TD-MPV-RL-2/3 posture).
	switch strategy {
	case "visibility":
		return " contested between declared perspectives " + strings.Join(names, ", ") + " (visibility strategy: all matches attributed, no winner selected)"
	case "priority":
		winner := set[matches[0]].Name
		note := " attributed to declared perspective " + winner + " over " + strings.Join(names[1:], ", ")
		return note + " (priority strategy: first declared-order match wins; overridden matches disclosed)"
	case "ordered":
		winner := set[matches[0]].Name
		note := " attributed to declared perspective " + winner + " with later-ordered matches " + strings.Join(names[1:], ", ")
		return note + " (ordered strategy: declared-order precedence; later-ordered matches disclosed)"
	case "weighted":
		winner, others := weightedWinner(set, matches)
		note := " attributed to declared perspective " + winner.Name + " (weight " + strconv.FormatFloat(winner.Weight, 'f', -1, 64) + ")"
		if len(others) > 0 {
			weights := make([]string, 0, len(others))
			for _, m := range others {
				weights = append(weights, m.Name+" (weight "+strconv.FormatFloat(m.Weight, 'f', -1, 64)+")")
			}
			note += " over " + strings.Join(weights, ", ")
		}
		return note + " (weighted strategy: weight-ranked, declared-order tie-break)"
	case "hybrid":
		topWeight := set[matches[0]].Weight
		equalTop := true
		for _, idx := range matches {
			if set[idx].Weight != topWeight {
				equalTop = false
				break
			}
		}
		if equalTop {
			return " contested between declared perspectives " + strings.Join(names, ", ") + " (hybrid strategy: equal declared weights fall back to visibility — all matches attributed, no winner selected)"
		}
		winner, others := weightedWinner(set, matches)
		note := " attributed to declared perspective " + winner.Name + " (weight " + strconv.FormatFloat(winner.Weight, 'f', -1, 64) + ")"
		if len(others) > 0 {
			weights := make([]string, 0, len(others))
			for _, m := range others {
				weights = append(weights, m.Name+" (weight "+strconv.FormatFloat(m.Weight, 'f', -1, 64)+")")
			}
			note += " over " + strings.Join(weights, ", ")
		}
		return note + " (hybrid strategy: weight-ranked, equal declared weights fall back to visibility)"
	default:
		// Unreachable through executeMultiPerspective (membership is validated
		// fail-closed before derivation); disclosed, never fabricated.
		return " contested between declared perspectives " + strings.Join(names, ", ") + " (undeclared strategy — attribution disclosed without resolution)"
	}
}

// weightedWinner resolves the weight-ranked winner over the given matches:
// stable weight-descending order over declared order (a stable sort over the
// declared-order input preserves declared-order ties, AC-MPV-RL-3 posture).
func weightedWinner(set []PerspectiveCarriage, matches []int) (PerspectiveCarriage, []PerspectiveCarriage) {
	type entry struct {
		index  int
		member PerspectiveCarriage
	}
	entries := make([]entry, len(matches))
	for j, idx := range matches {
		entries[j] = entry{index: idx, member: set[idx]}
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].member.Weight > entries[j].member.Weight })
	winner := entries[0].member
	others := make([]PerspectiveCarriage, 0, len(entries)-1)
	for _, e := range entries[1:] {
		others = append(others, e.member)
	}
	return winner, others
}
