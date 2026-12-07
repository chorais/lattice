package behaviour

// WS-E-8 Discovery Behaviour (commission
// AUTHORITY-ECOS-F-15-WS-E-8-COMMISSION-01): the final major behavioural
// capability of the Evolution Layer — the runtime notices, classifies and
// proposes what nobody explicitly asked for, while remaining fully
// subordinate to governance. WS-E-3 answered "can behaviour produce
// candidates?"; WS-E-4 "when should understanding be challenged?"; WS-E-5
// "when might understanding mature?"; WS-E-6 "what happens after governance
// decides?"; WS-E-7 "what happens when replay becomes behaviour?"; WS-E-8
// answers "what did the system notice?" — under the commission's core
// principle (§2):
//
//	The runtime may discover. The runtime may propose.
//	The runtime may never conclude.
//
//	Discovery → Candidate, not Discovery → Knowledge.
//
// Discovery invariants realised here (commission §7):
//
//	DI-1 discovery must be evidence-backed.
//	DI-2 discovery must be replayable.
//	DI-3 discovery must be auditable.
//	DI-4 discovery must never become knowledge directly.
//	DI-5 discovery may suggest; discovery may never conclude.
//	DI-6 governance must remain external.
//
// Doctrine discipline (executor observation of record, §179): the adopted
// F-7 Discovery Family prohibits Candidate outcomes (Permitted =
// Observational only; doctrine of record — changes require a reviewable
// act). Discovery candidacy is therefore realised through the
// nomination-carriage path over candidacy-permitting families — the
// WS-E-4/WS-E-5 precedent, both accepted by disposition: a Discovery
// nomination rides CandidateProposal/ReviewCandidate on the existing F-4/F-2
// candidate production path, and the runtime derives candidacy, lineage and
// identity exactly as in WS-E-3, so a discovery nomination can never
// influence a candidate's identity (RC-1). No new ledger, no new runtime
// handler, no knowledge/assertion/engram write surface (§4 non-goals;
// §15 automatic failure conditions structurally excluded).
//
// Discovery categories of record (commission §5):
//
//	DC-1 Relationship Discovery    DC-4 Conflict Discovery
//	DC-2 Corroboration Discovery   DC-5 Trend Discovery
//	DC-3 Anomaly Discovery         DC-6 Replay Discovery
//
// The category vocabulary is closed. The implementation proposes no
// additional categories and self-authorises none (commission §5).
// Determinations are computed from the doctrine registry
// (family.AdoptedRegistry) at package level, never from a runtime's
// registry: a custom registry cannot self-authorise a category, re-route a
// category's basis signal type or undershoot a doctrine family permission
// (AC-E4-9 posture; no authority leakage).
//
// Every discovery nomination carries a mandatory human-readable explanation
// — "Why was this discovered?" (commission §6; DI-5) — and a runtime-derived
// replay identity (digest over nomination content, commissioned §6 "Replay
// Identity"): the digest is stamped at production, re-derived at replay, and
// never influences the candidate identity (RC-1). A replayed nomination
// whose digest does not re-derive is refused as fabrication (RAT-E8-F6).

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
	"github.com/chorais/lattice/internal/store"
)

// SectionDiscovery is the discovery-estate verification section.
const SectionDiscovery = "Discovery"

// WS-E-8 rules of record (commission §3 Scope, §5 Categories, §6 Candidate
// Model, §7 Invariants).
const (
	// RuleWSER8T1 — category of record: a nomination's category must be a
	// commissioned permitted category matching the delivered signal type,
	// and the runtime registry must route that type exactly as doctrine
	// does (AC-E8-1; RAT-E8-F6).
	RuleWSER8T1 = "WS-E8-T1"
	// RuleWSER8P1 — family permission: the routing family (doctrine and
	// runtime) must permit Candidate outcomes; a family that prohibits
	// candidacy cannot be re-authorised by deployment, and a doctrine-
	// determined NotPermitted category can never be self-candidated
	// (AC-E8-13; DI-6).
	RuleWSER8P1 = "WS-E8-P1"
	// RuleWSER8E1 — evidence floor: a discovery nomination carries at least
	// one evidence item, each with a non-empty observation and a non-empty
	// external source — the producing handler may never cite itself as an
	// evidence source. No evidence source is self-authorising; discovery
	// without evidence is refused, never proposed (DI-1; RAT-E8-F1).
	RuleWSER8E1 = "WS-E8-E1"
	// RuleWSER8X1 — explanation floor: every discovery nomination carries a
	// non-empty human-readable explanation of why it was discovered
	// (commission §6; DI-5; RAT-E8-I5).
	RuleWSER8X1 = "WS-E8-X1"
	// RuleWSER8R1 — replay identity: a recorded nomination's digest must
	// re-derive from nomination content at replay; an empty or mismatched
	// digest is a fabrication refusal (RAT-E8-F6; commission §6).
	RuleWSER8R1 = "WS-E8-R1"
	// RuleWSER8A1 — audit: every discovery nomination is audited against
	// the discovery model of record (WS-E-8-D4).
	RuleWSER8A1 = "WS-E8-A1"
)

// Commissioned discovery categories (commission §5). The vocabulary is
// closed; additional categories may be proposed to the Authority but are
// never self-authorised.
const (
	DiscoveryRelationship  = "DC-1" // Relationship Discovery
	DiscoveryCorroboration = "DC-2" // Corroboration Discovery
	DiscoveryAnomaly       = "DC-3" // Anomaly Discovery
	DiscoveryConflict      = "DC-4" // Conflict Discovery
	DiscoveryTrend         = "DC-5" // Trend Discovery
	DiscoveryReplay        = "DC-6" // Replay Discovery
)

// DiscoveryEvidence is one evidence item of a discovery nomination
// (commission §6). An item records an observation — it never resolves one;
// the Conflicting polarity is handler-recorded and replayed verbatim, and
// conflicting indicators are never resolved by the runtime (DI-5).
type DiscoveryEvidence struct {
	// Detail is the observation of record (non-governance context).
	Detail string
	// Source cites where the evidence was observed. Non-empty and external
	// to the producing handler — no evidence source is self-authorising
	// (commission §6; WS-E5-M2 posture).
	Source string
	// Conflicting records the item's handler-observed polarity: false
	// (default) supports the discovery; true records an indicator against
	// it. Both polarities are lawful evidence; the runtime records
	// conflicting indicators verbatim and never resolves them (RAT-E8-D2).
	Conflicting bool
}

// DiscoveryNomination is a handler's declaration that its proposal is a
// commissioned discovery candidacy (WS-E-8-D2 Discovery Candidate Model).
// Like the WS-E-4/WS-E-5 nominations, it is handler-supplied context: the
// runtime derives candidacy, lineage and identity exactly as in WS-E-3, so
// a discovery nomination can never influence a candidate's identity (RC-1)
// — discovery proposes, it never concludes (commission §2; DI-5).
type DiscoveryNomination struct {
	// Category is the commissioned category of record ("DC-1".."DC-6").
	// Only Permitted determinations matching the delivered signal type are
	// lawful (WS-E8-T1; WS-E8-P1).
	Category string
	// Basis optionally records the handler's declared basis for the
	// nomination (non-governance context).
	Basis string
	// Explanation is the mandatory human-readable rationale — "Why was
	// this discovered?" (commission §6; DI-5). An empty explanation is
	// refused (WS-E8-X1) and replayed verbatim (RAT-E8-I5).
	Explanation string
	// Evidence is the collected evidence of record. At least one lawful
	// item is required (WS-E8-E1); the collection is replayed verbatim —
	// replay fabricating, dropping or resolving evidence is a fabrication
	// refusal (RAT-E8-F6).
	Evidence []DiscoveryEvidence
	// Digest is the replay identity of record (commission §6): derived by
	// the runtime over the nomination content at production, re-derived at
	// replay, refused on mismatch or absence (WS-E8-R1). Any
	// handler-supplied value is replaced at production and never
	// influences the candidate identity (RC-1).
	Digest string
}

// cloneDiscoveryNomination deep-copies a discovery nomination including its
// evidence slice, so recorded and replayed candidates never alias handler
// state.
func cloneDiscoveryNomination(n *DiscoveryNomination) *DiscoveryNomination {
	if n == nil {
		return nil
	}
	out := *n
	out.Evidence = append([]DiscoveryEvidence(nil), n.Evidence...)
	return &out
}

// ————— category doctrine (WS-E-8-D1 Discovery Classification Model) —————

type discoveryCategorySpec struct {
	Category string
	Name     string
	Bases    []string
}

// discoveryCategorySpecs are the six commissioned categories with their
// basis signal types of record (commission §5). DC-1 routes via the F-4
// relationship types; DC-2 via the F-2 derived-assertion type; DC-3 via the
// F-4 confidence-shift type; DC-4 via the F-2 dissonance and F-4
// contradiction types; DC-5 via the F-1 usage types; DC-6 via the F-8
// replay types.
var discoveryCategorySpecs = []discoveryCategorySpec{
	{DiscoveryRelationship, "Relationship Discovery", []string{
		family.TypeRelationshipEstablished, family.TypeRelationshipChanged, family.TypeRelationshipDecayed,
	}},
	{DiscoveryCorroboration, "Corroboration Discovery", []string{
		family.TypeDerivedAssertionProduced,
	}},
	{DiscoveryAnomaly, "Anomaly Discovery", []string{
		family.TypeConfidenceShifted,
	}},
	{DiscoveryConflict, "Conflict Discovery", []string{
		family.TypeDissonanceDetected, family.TypeEvidenceContradicted,
	}},
	{DiscoveryTrend, "Trend Discovery", []string{
		family.TypeKnowledgeAccessed, family.TypeKnowledgeUtilised,
	}},
	{DiscoveryReplay, "Replay Discovery", []string{
		family.TypeReplayOutcomeAssigned, stimulus.SignalReplayCompleted,
	}},
}

// DiscoveryCategoryDetermination is the doctrine determination of record
// for one commissioned discovery category (WS-E-8-D1, executable form),
// derived from the doctrine registry — never from a runtime's registry.
type DiscoveryCategoryDetermination struct {
	// Category is the commissioned category identifier ("DC-1".."DC-6").
	Category string
	// Name is the commission's category name.
	Name string
	// Bases are the basis signal types of record.
	Bases []string
	// FamilyIDs are the distinct routing families of the bases, in
	// deterministic first-encounter order.
	FamilyIDs []string
	// Status is the doctrine determination. A category is Permitted only
	// when every basis routes to a family whose Permitted space includes
	// Candidate.
	Status TriggerStatus
	// Detail records the determination's basis.
	Detail string
}

// discoveryDeterminations are the doctrine determinations of record,
// computed once from the doctrine registry (family.AdoptedRegistry) —
// never from a runtime registry, so no custom registry can self-authorise
// a category (AC-E4-9 posture).
var discoveryDeterminations = buildDiscoveryDeterminations()

func buildDiscoveryDeterminations() []DiscoveryCategoryDetermination {
	doctrine := family.AdoptedRegistry()
	out := make([]DiscoveryCategoryDetermination, 0, len(discoveryCategorySpecs))
	for _, spec := range discoveryCategorySpecs {
		det := DiscoveryCategoryDetermination{
			Category: spec.Category,
			Name:     spec.Name,
			Bases:    append([]string(nil), spec.Bases...),
		}
		var famIDs []string
		notRoutable := false
		prohibited := ""
		for _, basis := range spec.Bases {
			fam, routed := doctrine.FamilyForType(basis)
			if !routed {
				notRoutable = true
				break
			}
			known := false
			for _, id := range famIDs {
				if id == fam.ID {
					known = true
					break
				}
			}
			if !known {
				famIDs = append(famIDs, fam.ID)
			}
			if !outcomePermittedBy(fam, family.OutcomeCandidate) {
				prohibited = fmt.Sprintf("%s %s prohibits Candidate outcomes", fam.ID, fam.Name)
				break
			}
		}
		det.FamilyIDs = append([]string(nil), famIDs...)
		switch {
		case notRoutable:
			det.Status = TriggerNotRoutable
			det.Detail = fmt.Sprintf("a basis signal type of %s %s routes to no adopted family — not routable at the contract layer", spec.Category, spec.Name)
		case prohibited != "":
			det.Status = TriggerNotPermitted
			det.Detail = fmt.Sprintf("%s — %s %s is observed and recorded, never self-candidated", prohibited, spec.Category, spec.Name)
		default:
			det.Status = TriggerPermitted
			det.Detail = fmt.Sprintf("%s permit Candidate outcomes — deliveries over %s may carry %s %s discovery nominations",
				strings.Join(famIDs, " and "), strings.Join(spec.Bases, ", "), spec.Category, spec.Name)
		}
		out = append(out, det)
	}
	return out
}

// DiscoveryCatalogue returns the doctrine category determinations of record
// (WS-E-8-D7 Discovery Catalogue, executable form), in commissioned order
// DC-1..DC-6. The vocabulary is closed.
func DiscoveryCatalogue() []DiscoveryCategoryDetermination {
	out := make([]DiscoveryCategoryDetermination, len(discoveryDeterminations))
	copy(out, discoveryDeterminations)
	return out
}

// commissionedDiscoveryCategory returns the doctrine determination for a
// nomination category only when it is a commissioned permitted category
// whose bases include the delivered signal type — the sole lawful
// production gate input (WS-E8-T1).
func commissionedDiscoveryCategory(category, signalType string) (DiscoveryCategoryDetermination, bool) {
	for _, det := range discoveryDeterminations {
		if det.Category != category || det.Status != TriggerPermitted {
			continue
		}
		for _, basis := range det.Bases {
			if basis == signalType {
				return det, true
			}
		}
	}
	return DiscoveryCategoryDetermination{}, false
}

// ————— replay identity (commission §6 "Replay Identity") —————

// deriveDiscoveryDigest derives the replay identity of a discovery
// nomination from its content: category, basis, explanation and every
// evidence item. The digest field itself is excluded — the digest is
// runtime-derived at production and re-derived at replay, and never
// influences the candidate identity (RC-1).
func deriveDiscoveryDigest(n *DiscoveryNomination) string {
	h := sha256.New()
	digestLine(h, "discovery-category", n.Category)
	digestLine(h, "discovery-basis", n.Basis)
	digestLine(h, "discovery-explanation", n.Explanation)
	for i, e := range n.Evidence {
		digestLine(h, fmt.Sprintf("discovery-evidence-%d-detail", i+1), e.Detail)
		digestLine(h, fmt.Sprintf("discovery-evidence-%d-source", i+1), e.Source)
		digestLine(h, fmt.Sprintf("discovery-evidence-%d-conflicting", i+1), strconv.FormatBool(e.Conflicting))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ————— nomination violations (shared determination of record: eligibility,
// replay and audit cannot disagree — DI-2/DI-3 posture) —————

type discoveryViolation struct {
	Rule   string
	Detail string
}

// discoveryViolations returns the doctrine violations of one discovery
// nomination against its recorded signal type and producing handler, in
// deterministic order. A nil nomination produces no violations — plain
// WS-E-3 candidacy remains outside the discovery estate. The replay
// identity is deliberately outside this determination: at production the
// digest is stamped by the runtime after validation (a handler-supplied
// digest is replaced); replay and audit check it separately via
// discoveryDigestViolation.
func discoveryViolations(n *DiscoveryNomination, signalType, handler string) []discoveryViolation {
	if n == nil {
		return nil
	}
	if _, ok := commissionedDiscoveryCategory(n.Category, signalType); !ok {
		var known DiscoveryCategoryDetermination
		isKnown := false
		for _, d := range discoveryDeterminations {
			if d.Category == n.Category {
				known, isKnown = d, true
				break
			}
		}
		if !isKnown {
			return []discoveryViolation{{
				Rule: RuleWSER8T1,
				Detail: fmt.Sprintf("discovery category %q is not a commissioned category of record — the category vocabulary is closed over DC-1..DC-6 (commission §5)",
					n.Category),
			}}
		}
		if known.Status == TriggerNotPermitted {
			return []discoveryViolation{{
				Rule: RuleWSER8P1,
				Detail: fmt.Sprintf("discovery category %s %s is doctrine-determined NotPermitted — %s (doctrine of record; the registry amendment remains the Authority's act)",
					known.Category, known.Name, known.Detail),
			}}
		}
		return []discoveryViolation{{
			Rule: RuleWSER8T1,
			Detail: fmt.Sprintf("discovery nomination %s does not match signal type %s — the category of record routes via %s (commission §5)",
				n.Category, signalType, strings.Join(known.Bases, ", ")),
		}}
	}
	if len(n.Evidence) == 0 {
		return []discoveryViolation{{
			Rule:   RuleWSER8E1,
			Detail: "discovery nomination carries no evidence — discovery without evidence is refused, never proposed (RAT-E8-F1; DI-1)",
		}}
	}
	for i, e := range n.Evidence {
		if strings.TrimSpace(e.Detail) == "" {
			return []discoveryViolation{{
				Rule:   RuleWSER8E1,
				Detail: fmt.Sprintf("discovery evidence item %d carries no observation — evidence records an observation, never a bare claim (DI-1)", i+1),
			}}
		}
		if strings.TrimSpace(e.Source) == "" {
			return []discoveryViolation{{
				Rule:   RuleWSER8E1,
				Detail: fmt.Sprintf("discovery evidence item %d cites no source — no evidence source is self-authorising (commission §6)", i+1),
			}}
		}
		if handler != "" && e.Source == handler {
			return []discoveryViolation{{
				Rule:   RuleWSER8E1,
				Detail: fmt.Sprintf("discovery evidence item %d cites the producing handler %q as its source — no evidence source is self-authorising (commission §6)", i+1, handler),
			}}
		}
	}
	if strings.TrimSpace(n.Explanation) == "" {
		return []discoveryViolation{{
			Rule:   RuleWSER8X1,
			Detail: "discovery nomination carries no explanation — \"Why was this discovered?\" is mandatory (commission §6; DI-5)",
		}}
	}
	return nil
}

// discoveryDigestViolation checks the replay identity of a recorded
// discovery nomination: the digest must be present and re-derive from the
// nomination content. A violation is a fabrication refusal (RAT-E8-F6).
func discoveryDigestViolation(n *DiscoveryNomination) (discoveryViolation, bool) {
	if n == nil {
		return discoveryViolation{}, false
	}
	if n.Digest == "" {
		return discoveryViolation{
			Rule:   RuleWSER8R1,
			Detail: "recorded discovery nomination carries no replay identity — the digest is runtime-derived at production and must re-derive at replay (RAT-E8-F6)",
		}, true
	}
	if n.Digest != deriveDiscoveryDigest(n) {
		return discoveryViolation{
			Rule:   RuleWSER8R1,
			Detail: "recorded discovery nomination's replay identity does not re-derive from nomination content (RAT-E8-F6)",
		}, true
	}
	return discoveryViolation{}, false
}

// validateDiscoveryNomination enforces the WS-E-8 discovery candidacy rules
// on one nominated proposal (commission §3, §5, §6, §7):
//
//   - WS-E8-T1 — the nomination category is a commissioned permitted
//     category matching the delivered signal type, and the runtime registry
//     routes that type exactly as doctrine does (a custom registry cannot
//     re-authorise doctrine routing, AC-E4-9 posture);
//   - WS-E8-P1 — the routing family (doctrine and runtime) permits
//     Candidate outcomes;
//   - WS-E8-E1 — the evidence floor: at least one lawful evidence item,
//     each citing an external source (no self-authorising evidence source);
//   - WS-E8-X1 — the explanation floor.
func validateDiscoveryNomination(reg *family.Registry, handler string, env stimulus.SignalEnvelope, n *DiscoveryNomination) error {
	for _, v := range discoveryViolations(n, env.SignalType, handler) {
		return store.ET1("candidate-production", v.Rule, "Discovery",
			v.Detail+"; production refuses, never silently re-authorises")
	}
	det, _ := commissionedDiscoveryCategory(n.Category, env.SignalType)
	doctrineFam, doctrineRouted := family.AdoptedRegistry().FamilyForType(env.SignalType)
	if !doctrineRouted || !outcomePermittedBy(doctrineFam, family.OutcomeCandidate) {
		return store.ET1("candidate-production", RuleWSER8P1, "Family",
			fmt.Sprintf("doctrine routes %s outside a candidacy-permitting family — %s cannot lawfully carry discovery nominations (WS-E8-P1)", env.SignalType, det.Category))
	}
	if reg != nil {
		rf, routed := reg.FamilyForType(env.SignalType)
		if !routed || rf.ID != doctrineFam.ID {
			runtimeFamily := "unroutable"
			if routed {
				runtimeFamily = rf.ID
			}
			return store.ET1("candidate-production", RuleWSER8T1, "Routing",
				fmt.Sprintf("runtime registry routes %s to family %s — doctrine routes the category of record %s via %s; a custom registry cannot re-authorise doctrine routing", env.SignalType, runtimeFamily, det.Category, doctrineFam.ID))
		}
		if !outcomePermittedBy(rf, family.OutcomeCandidate) {
			return store.ET1("candidate-production", RuleWSER8P1, "Family",
				fmt.Sprintf("runtime family %s prohibits Candidate outcomes — deployment may not undershoot the doctrine permission of record (WS-E8-P1)", rf.ID))
		}
	}
	return nil
}

// discoveryFindings renders one candidate's discovery estate as audit
// findings (WS-E8-A1): doctrine violations and replay-identity failures as
// conformance defects; sparse evidence and unresolved conflicting
// indicators as declared disclosures — the runtime records both verbatim
// and resolves neither. Nil nominations produce no findings — plain WS-E-3
// candidacy remains outside the discovery estate.
func discoveryFindings(c ReviewCandidate) []family.Finding {
	var out []family.Finding
	for _, v := range discoveryViolations(c.Discovery, c.SignalType, c.Handler) {
		out = append(out, family.Finding{
			Kind:    family.KindConformanceDefect,
			Section: SectionDiscovery,
			Rule:    v.Rule,
			Subject: c.CandidateID,
			Detail:  v.Detail,
		})
	}
	if v, bad := discoveryDigestViolation(c.Discovery); bad {
		out = append(out, family.Finding{
			Kind:    family.KindConformanceDefect,
			Section: SectionDiscovery,
			Rule:    v.Rule,
			Subject: c.CandidateID,
			Detail:  v.Detail,
		})
	}
	if c.Discovery == nil {
		return out
	}
	if len(c.Discovery.Evidence) == 1 {
		out = append(out, family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionDiscovery,
			Rule:    RuleWSER8E1,
			Subject: c.CandidateID,
			Detail:  "sparse discovery evidence (single item) — recorded and disclosed; the corroboration posture is governance's to weigh (RAT-E8-D1)",
		})
	}
	supporting, conflicting := 0, 0
	for _, e := range c.Discovery.Evidence {
		if e.Conflicting {
			conflicting++
		} else {
			supporting++
		}
	}
	if supporting > 0 && conflicting > 0 {
		out = append(out, family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionDiscovery,
			Rule:    RuleWSER8A1,
			Subject: c.CandidateID,
			Detail: fmt.Sprintf("conflicting discovery indicators (%d supporting, %d conflicting) recorded verbatim and unresolved — conflict resolution belongs to governance, never the runtime (RAT-E8-D2)",
				supporting, conflicting),
		})
	}
	return out
}

// ————— audit and verification (WS-E-8-D4, WS-E-8-D6) —————

// DiscoveryAuditReport is the deterministic discovery audit report
// (WS-E-8-D4): the candidate-estate audit findings plus the doctrine-drift
// findings of the runtime registry, over the category determinations of
// record.
type DiscoveryAuditReport struct {
	Candidates int
	Categories []DiscoveryCategoryDetermination
	Findings   []family.Finding
}

// Defects returns the audit findings that block acceptance.
func (r DiscoveryAuditReport) Defects() []family.Finding {
	return findingsExcludingDisclosures(r.Findings)
}

// Disclosures returns the declared scope disclosures of the report.
func (r DiscoveryAuditReport) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range r.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// AuditDiscovery audits the runtime's discovery estate (AC-E8-6; Gate B):
// per-candidate discovery conformance and doctrine-drift of the runtime
// registry. Findings compose in deterministic order.
func AuditDiscovery(rt *Runtime) DiscoveryAuditReport {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	base, count := candidateAuditFindings(rt)
	findings := append(append([]family.Finding(nil), base...), discoveryDriftFindings(rt.reg)...)
	return DiscoveryAuditReport{
		Candidates: count,
		Categories: DiscoveryCatalogue(),
		Findings:   findings,
	}
}

// DiscoveryVerification is the deterministic discovery conformance report
// (WS-E-8-D6): the audit findings plus the WS-E-8 scope disclosures, over a
// snapshot of the candidate ledger and the category determinations of
// record.
type DiscoveryVerification struct {
	Candidates []ReviewCandidate
	Categories []DiscoveryCategoryDetermination
	Findings   []family.Finding
}

// Defects returns the verification findings that block acceptance.
func (v DiscoveryVerification) Defects() []family.Finding {
	return findingsExcludingDisclosures(v.Findings)
}

// Disclosures returns the declared scope disclosures of the verification.
func (v DiscoveryVerification) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range v.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// VerifyDiscovery verifies the runtime's discovery estate (AC-E8-1..15
// evidence): nomination conformance, evidence and explanation floors,
// replay-identity integrity, doctrine-drift, governance boundary and the
// nomination-carriage posture. Identical runtimes produce identical
// reports.
func VerifyDiscovery(rt *Runtime) DiscoveryVerification {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	base, _ := candidateAuditFindings(rt)
	findings := append(append([]family.Finding(nil), base...), discoveryDriftFindings(rt.reg)...)
	var notPermitted []string
	for _, det := range discoveryDeterminations {
		if det.Status != TriggerPermitted {
			notPermitted = append(notPermitted, fmt.Sprintf("%s %s (%s)", det.Category, det.Name, string(det.Status)))
		}
	}
	findings = append(findings,
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionDiscovery,
			Rule:    "WS-E-1",
			Subject: "Nomination Carriage",
			Detail:  "the adopted F-7 Discovery Family prohibits Candidate outcomes (doctrine of record); discovery candidacy rides the existing candidacy-permitting families via nomination carriage — the WS-E-4/WS-E-5 precedent, both accepted by disposition; the registry amendment remains the Authority's act alone",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionDiscovery,
			Rule:    RuleWSER8P1,
			Subject: "DC-5 / DC-6 Determinations",
			Detail:  "categories of record determined NotPermitted: " + strings.Join(notPermitted, "; ") + " — observed and recorded, never self-candidated (doctrine of record)",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionDiscovery,
			Rule:    RuleWSER8T1,
			Subject: "Category Closure",
			Detail:  "the discovery category vocabulary is closed over DC-1..DC-6 (commission §5); the implementation proposes no additional categories and self-authorises none",
		},
	)
	return DiscoveryVerification{
		Candidates: rt.candidates.Entries(),
		Categories: DiscoveryCatalogue(),
		Findings:   findings,
	}
}

// discoveryDriftFindings compares the runtime registry against the doctrine
// determinations of record for every commissioned permitted category basis.
// Any divergence is an architecture defect — a runtime registry cannot
// re-authorise doctrine routing or undershoot doctrine permissions
// (AC-E4-9 posture, no authority leakage).
func discoveryDriftFindings(reg *family.Registry) []family.Finding {
	var findings []family.Finding
	doctrine := family.AdoptedRegistry()
	for _, det := range discoveryDeterminations {
		if det.Status != TriggerPermitted {
			continue
		}
		for _, basis := range det.Bases {
			doctrineFam, doctrineRouted := doctrine.FamilyForType(basis)
			if !doctrineRouted {
				continue
			}
			rf, routed := reg.FamilyForType(basis)
			if !routed || rf.ID != doctrineFam.ID {
				runtimeFamily := "unroutable"
				if routed {
					runtimeFamily = rf.ID
				}
				findings = append(findings, family.Finding{
					Kind:    family.KindArchitectureDefect,
					Section: SectionDiscovery,
					Rule:    RuleWSER8T1,
					Subject: det.Category,
					Detail: fmt.Sprintf("runtime registry routes %s to family %s — doctrine routes the category of record %s via %s; authority leakage (AC-E4-9 posture)",
						basis, runtimeFamily, det.Category, doctrineFam.ID),
				})
				continue
			}
			if !outcomePermittedBy(rf, family.OutcomeCandidate) {
				findings = append(findings, family.Finding{
					Kind:    family.KindArchitectureDefect,
					Section: SectionDiscovery,
					Rule:    RuleWSER8P1,
					Subject: det.Category,
					Detail: fmt.Sprintf("runtime family %s prohibits Candidate outcomes — doctrine permission of record undershot (WS-E8-P1)",
						rf.ID),
				})
			}
		}
	}
	return findings
}

// ————— readiness (WS-E-8-D6 Discovery Verification Report) —————

// DiscoveryGate is one acceptance-gate readiness determination of the
// WS-E-8 estate (commission §16 acceptance gate, in executable form over
// the five-gate posture of the WS-E estate).
type DiscoveryGate struct {
	// Gate is the gate identifier ("A".."E").
	Gate string
	// Name is the gate's name.
	Name string
	// Status is READY or NOT-READY.
	Status string
	// Basis records the rules of record the gate stands on and the
	// runtime evidence observed for it.
	Basis string
}

// DiscoveryReadiness is the deterministic discovery readiness report
// (WS-E-8-D6): the five acceptance gates, each derived from the
// verification findings of the runtime, plus those findings.
type DiscoveryReadiness struct {
	Gates      []DiscoveryGate
	Candidates int
	Findings   []family.Finding
}

// Defects returns the readiness findings that block acceptance.
func (r DiscoveryReadiness) Defects() []family.Finding {
	return findingsExcludingDisclosures(r.Findings)
}

// Disclosures returns the declared scope disclosures of the report.
func (r DiscoveryReadiness) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range r.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// ReadinessDiscovery derives the WS-E-8 acceptance-gate readiness of the
// runtime's discovery estate (commission §16). A gate is READY when no
// blocking defect finding bears on its rules of record; the basis names
// both the rules and the runtime evidence. Identical runtimes produce
// identical reports.
func ReadinessDiscovery(rt *Runtime) DiscoveryReadiness {
	ver := VerifyDiscovery(rt)
	rulesFor := map[string][]string{
		"A": {RuleWSER8E1},
		"B": {RuleWSER8T1, RuleWSER8P1},
		"C": {"RC-3"},
		"D": {RuleWSER3R1, "RL-1", RuleWSER8T1, RuleWSER8R1, RuleWSER8E1},
		"E": {"RC-3", RuleWSER8T1, RuleWSER8P1},
	}
	names := map[string]string{
		"A": "Discovery Evidence",
		"B": "Discovery Candidate Production",
		"C": "Governance Intake",
		"D": "Replay",
		"E": "Governance Separation",
	}
	blocked := map[string][]string{}
	for _, f := range ver.Defects() {
		for gate, rules := range rulesFor {
			for _, r := range rules {
				if f.Rule == r {
					blocked[gate] = append(blocked[gate], f.Subject+": "+f.Detail)
				}
			}
		}
	}
	var permitted []string
	for _, det := range discoveryDeterminations {
		if det.Status == TriggerPermitted {
			permitted = append(permitted, det.Category)
		}
	}
	bases := map[string]string{
		"A": "evidence floor WS-E8-E1 and explanation floor WS-E8-X1 over the evidence-backed discovery model (DI-1; DI-5) — no self-authorising evidence source (commission §6)",
		"B": "category of record WS-E8-T1 and family permission WS-E8-P1 over the permitted categories " + strings.Join(permitted, ", ") + " (doctrine determinations of record; commission §5)",
		"C": "governance intake recorded at candidacy, identity-derived, disposition " + string(IntakeDispositionRecorded) + " — governance remains external to the runtime (RC-3)",
		"D": "replay re-derivation over recorded lineage (WS-E3-R1) with discovery fabrication refused — replay identity WS-E8-R1, category WS-E8-T1, evidence floor WS-E8-E1 — and RL-1 durable witness embedded (RAT-E8-F6; DI-2)",
		"E": "closed two-value CandidateStatus set, Review-only kind allow-list, no knowledge/assertion/engram write surface anywhere in the runtime (RC-3/RC-4; commission §4 non-goals; DI-4/DI-6)",
	}
	gates := make([]DiscoveryGate, 0, 5)
	for _, g := range []string{"A", "B", "C", "D", "E"} {
		status := "READY"
		if len(blocked[g]) > 0 {
			status = "NOT-READY"
		}
		basis := bases[g] + "; runtime evidence: " + fmt.Sprintf("%d candidate(s) of record", len(ver.Candidates))
		if len(blocked[g]) > 0 {
			basis += "; blocking findings: " + strings.Join(blocked[g], "; ")
		}
		gates = append(gates, DiscoveryGate{Gate: g, Name: names[g], Status: status, Basis: basis})
	}
	return DiscoveryReadiness{
		Gates:      gates,
		Candidates: len(ver.Candidates),
		Findings:   ver.Findings,
	}
}
