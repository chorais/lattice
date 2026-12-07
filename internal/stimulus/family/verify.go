package family

import (
	"fmt"
	"sort"
)

// FindingKind classifies a conformance finding per ADDENDUM-01 §2: every
// finding is an ARCHITECTURE DEFECT, a CONFORMANCE DEFECT, a DOCUMENTATION
// DEFECT, or a DISCLOSED ACCEPTABLE DIFFERENCE.
type FindingKind string

const (
	KindArchitectureDefect  FindingKind = "ARCHITECTURE_DEFECT"
	KindConformanceDefect   FindingKind = "CONFORMANCE_DEFECT"
	KindDocumentationDefect FindingKind = "DOCUMENTATION_DEFECT"
	// KindDisclosed — a known, declared acceptable difference (e.g. F-3's
	// missing code-level type labels), never silently accepted.
	KindDisclosed FindingKind = "DISCLOSED_ACCEPTABLE_DIFFERENCE"
)

var kindOrder = map[FindingKind]int{
	KindArchitectureDefect:  0,
	KindConformanceDefect:   1,
	KindDocumentationDefect: 2,
	KindDisclosed:           3,
}

// Verification sections of the WS-E-1-D6 Conformance Verification Report
// (ADDENDUM-01 §2).
const (
	SectionGovernance    = "Governance"
	SectionReplay        = "Replay"
	SectionRetention     = "Retention"
	SectionHandlers      = "Handlers"
	SectionCrossArtefact = "CrossArtefact"
	SectionBoundary      = "Boundary"
)

var sectionOrder = map[string]int{
	SectionGovernance:    0,
	SectionReplay:        1,
	SectionRetention:     2,
	SectionHandlers:      3,
	SectionCrossArtefact: 4,
	SectionBoundary:      5,
}

// Finding is one classified conformance finding. Findings are deterministic:
// identical inputs produce identical findings in identical order (AC-E1-10 —
// the conformance model is replayable and auditable).
type Finding struct {
	Kind    FindingKind
	Section string
	Rule    string // doctrine or acceptance rule (AC-E1-*, HR-*, RL-*, RAT-E1-*)
	Subject string // family ID, handler name, or signal type
	Detail  string
}

// sectionOrdering returns a stable order for an unknown section.
func (f Finding) sectionOrder() int {
	if o, ok := sectionOrder[f.Section]; ok {
		return o
	}
	return len(sectionOrder)
}

// kindOrdering returns a stable order for an unknown kind.
func (f Finding) kindOrder() int {
	if o, ok := kindOrder[f.Kind]; ok {
		return o
	}
	return len(kindOrder)
}

// Report is the deterministic conformance verification report over a family
// registry and a set of handler contracts — the executable form of
// WS-E-1-D6.
type Report struct {
	Families  []Family
	Contracts []HandlerContract
	Findings  []Finding
}

// Defects returns the findings that block acceptance (any defect kind).
func (r Report) Defects() []Finding {
	return r.findingsOfKind(KindArchitectureDefect, KindConformanceDefect, KindDocumentationDefect)
}

// Disclosures returns the declared acceptable differences.
func (r Report) Disclosures() []Finding {
	return r.findingsOfKind(KindDisclosed)
}

func (r Report) findingsOfKind(kinds ...FindingKind) []Finding {
	wanted := make(map[FindingKind]struct{}, len(kinds))
	for _, k := range kinds {
		wanted[k] = struct{}{}
	}
	var out []Finding
	for _, f := range r.Findings {
		if _, ok := wanted[f.Kind]; ok {
			out = append(out, f)
		}
	}
	return out
}

// Verify produces the conformance report for a registry and handler
// contract set. Verification is read-only and deterministic.
func Verify(reg *Registry, contracts []HandlerContract) Report {
	var findings []Finding
	fams := reg.Families()

	for _, f := range fams {
		findings = append(findings, validateFamily(f)...)
	}
	for _, c := range contracts {
		findings = append(findings, validateContract(reg, c)...)
	}
	findings = append(findings, crossArtefactFindings(fams, contracts)...)
	findings = append(findings, boundaryFindings(fams)...)

	return Report{
		Families:  append([]Family(nil), fams...),
		Contracts: append([]HandlerContract(nil), contracts...),
		Findings:  sortedFindings(findings),
	}
}

// validateFamily checks one family's Outcome Space (Governance), Retention
// (Retention) and Replay Guarantee (Replay) declarations.
func validateFamily(f Family) []Finding {
	var findings []Finding
	defect := func(kind FindingKind, section, rule, field, detail string) {
		findings = append(findings, Finding{Kind: kind, Section: section, Rule: rule, Subject: f.ID, Detail: detail})
	}

	// — Governance: outcome space (AC-E1-1, Closure invariant) —
	permitted, bad, err := newOutcomeSet(f.Permitted)
	if err != nil {
		defect(KindArchitectureDefect, SectionGovernance, "AC-E1-9", "Permitted",
			fmt.Sprintf("permitted set invalid at %q: %s", bad, err.Error()))
		permitted = outcomeSet{}
	}
	prohibited, bad, err := newOutcomeSet(f.Prohibited)
	if err != nil {
		defect(KindArchitectureDefect, SectionGovernance, "AC-E1-9", "Prohibited",
			fmt.Sprintf("prohibited set invalid at %q: %s", bad, err.Error()))
		prohibited = outcomeSet{}
	}
	required, bad, err := newOutcomeSet(f.Required)
	if err != nil {
		defect(KindArchitectureDefect, SectionGovernance, "AC-E1-1", "Required",
			fmt.Sprintf("required set invalid at %q: %s", bad, err.Error()))
		required = outcomeSet{}
	}
	for c := range required {
		if permitted.contains(c) {
			continue
		}
		defect(KindArchitectureDefect, SectionGovernance, "AC-E1-1", "Required",
			fmt.Sprintf("required outcome %s is not permitted", c))
	}
	for c := range permitted {
		if prohibited.contains(c) {
			defect(KindArchitectureDefect, SectionGovernance, "AC-E1-1", "Permitted",
				fmt.Sprintf("outcome %s is both permitted and prohibited", c))
		}
	}
	for _, c := range AllOutcomeClasses {
		if permitted.contains(c) || prohibited.contains(c) {
			continue
		}
		defect(KindArchitectureDefect, SectionGovernance, "CLOSURE", "OutcomeSpace",
			fmt.Sprintf("outcome class %s is neither permitted nor prohibited — the family outcome space is not closed", c))
	}

	// — Retention: declarations and floors (AC-E1-2, RT-4 ambiguity rule) —
	if _, err := ParseRetentionClass(string(f.DefaultRetention)); err != nil {
		defect(KindArchitectureDefect, SectionRetention, "AC-E1-2", "DefaultRetention", err.Error())
	}
	keys := make([]string, 0, len(f.RetentionByOutcome))
	for k := range f.RetentionByOutcome {
		keys = append(keys, string(k))
	}
	sort.Strings(keys)
	for _, k := range keys {
		outcome, ret := OutcomeClass(k), f.RetentionByOutcome[OutcomeClass(k)]
		if !outcome.IsValid() {
			defect(KindArchitectureDefect, SectionRetention, "AC-E1-2", "RetentionByOutcome",
				fmt.Sprintf("retention override declared for unknown outcome class %q", k))
			continue
		}
		if _, err := ParseRetentionClass(string(ret)); err != nil {
			defect(KindArchitectureDefect, SectionRetention, "AC-E1-2", "RetentionByOutcome", err.Error())
			continue
		}
		if retentionRank[ret] < retentionRank[DurableFloor(outcome)] {
			defect(KindConformanceDefect, SectionRetention, "RL-1", "RetentionByOutcome",
				fmt.Sprintf("retention override %s for outcome %s falls below the durable floor %s", ret, outcome, DurableFloor(outcome)))
		}
	}
	for _, c := range []OutcomeClass{OutcomeCandidate, OutcomeGoverned} {
		if !permitted.contains(c) {
			continue
		}
		if f.RetentionFor(c) != RetentionAuthoritative {
			defect(KindArchitectureDefect, SectionRetention, "RT-4", "Retention",
				fmt.Sprintf("family permits %s outcomes but does not retain them at RET-4 (RT-4 ambiguity rule, ADOPTION-01 §5)", c))
		}
	}

	// — Replay: guarantee capability (AC-E1-3, RL-2) —
	if _, err := ParseReplayGuarantee(string(f.Replay)); err != nil {
		defect(KindArchitectureDefect, SectionReplay, "AC-E1-3", "Replay", err.Error())
	} else if _, err := ParseSatisfactionMechanism(string(f.Satisfaction)); err != nil {
		defect(KindArchitectureDefect, SectionReplay, "AC-E1-3", "Satisfaction", err.Error())
	} else if _, err := ParseRetentionClass(string(f.EffectiveReplayRetention())); err != nil {
		defect(KindArchitectureDefect, SectionReplay, "AC-E1-3", "ReplayRetention", err.Error())
	} else if err := CheckFloor(f.Replay, f.EffectiveReplayRetention(), f.Satisfaction); err != nil {
		defect(KindArchitectureDefect, SectionReplay, "RL-2", "ReplayGuarantee", err.Error())
	}

	// — Types and disclosures —
	if len(f.Types) == 0 && len(f.Disclosures) == 0 {
		defect(KindDocumentationDefect, SectionGovernance, "FAMILY-TYPES", "Types",
			"family declares no signal types and no disclosure — type routing or an explicit acceptable difference is required")
	}
	return findings
}

// validateContract checks one handler contract (Handlers section).
func validateContract(reg *Registry, c HandlerContract) []Finding {
	var findings []Finding
	defect := func(kind FindingKind, rule, field, detail string) {
		findings = append(findings, Finding{Kind: kind, Section: SectionHandlers, Rule: rule, Subject: c.Name, Detail: detail})
	}

	if c.Name == "" {
		defect(KindConformanceDefect, "WS-E-1-D5", "Name", "handler contract has an empty name")
		return findings
	}
	if _, err := ParseHandlerClass(string(c.Class)); err != nil {
		defect(KindConformanceDefect, "WS-E-1-D5", "HandlerClass", err.Error())
	}
	if len(c.Families) == 0 {
		defect(KindConformanceDefect, "AC-E1-5", "Families", "handler serves no family")
		return findings
	}
	var served []Family
	for _, id := range c.Families {
		fam, ok := reg.Family(id)
		if !ok {
			defect(KindConformanceDefect, "AC-E1-5", "Family", fmt.Sprintf("serves unknown family %q", id))
			continue
		}
		served = append(served, fam)
	}
	if len(served) == 0 {
		return findings
	}

	// Signal-type routing (AC-E1-5): every consumed type must belong to a
	// served family; no orphan types.
	for _, t := range c.SignalTypes {
		if t == "" {
			defect(KindConformanceDefect, "WS-E-1-D5", "SignalTypes", "declares an empty signal type")
			continue
		}
		fam, ok := reg.FamilyForType(t)
		if !ok {
			defect(KindConformanceDefect, "AC-E1-5", "SignalType", fmt.Sprintf("consumes unroutable signal type %q (no family owns it)", t))
			continue
		}
		if !c.servesFamily(fam.ID) {
			defect(KindConformanceDefect, "AC-E1-5", "SignalType", fmt.Sprintf("consumes signal type %q owned by family %s, which it does not serve", t, fam.ID))
		}
	}
	if len(c.SignalTypes) == 0 {
		for _, fam := range served {
			if len(fam.Types) > 0 {
				defect(KindConformanceDefect, "WS-E-1-D5", "SignalTypes",
					fmt.Sprintf("declares no signal types but served family %s owns routed types", fam.ID))
			}
		}
	}

	// Outcome classification (AC-E1-4/5, HR-3).
	outcome, err := ParseOutcomeClass(string(c.OutcomeClass))
	if err != nil {
		defect(KindConformanceDefect, "AC-E1-9", "OutcomeClass", err.Error()+" (RAT-E1-F4)")
		return findings
	}
	for _, fam := range served {
		if !outcomeSetOf(fam.Permitted).contains(outcome) {
			defect(KindConformanceDefect, "AC-E1-1", "OutcomeClass",
				fmt.Sprintf("emits outcome %s, prohibited by family %s (RAT-E1-F1)", outcome, fam.ID))
		}
	}

	// Closed handling (HR-1): explicit typed failure path required.
	if !c.ExplicitFailure {
		defect(KindConformanceDefect, "HR-1", "ExplicitFailure",
			"declares no typed failure path — silent termination (RAT-E1-F5)")
	}

	// Durable outcome discipline (RL-1, RL-2).
	if c.DurableOutcomes {
		if !containsAll(c.LineageFields, RL1MinimumIdentifiers) {
			defect(KindConformanceDefect, "RL-1", "LineageFields",
				fmt.Sprintf("produces durable outcomes without the RL-1 minimum identifiers %v (RAT-E1-F3)", RL1MinimumIdentifiers))
		}
		req, err := ParseReplayGuarantee(string(c.ReplayRequirement))
		if err != nil {
			defect(KindConformanceDefect, "RL-2", "ReplayRequirement", err.Error())
		} else {
			for _, fam := range served {
				if guaranteeRank[req] < guaranteeRank[fam.Replay] {
					defect(KindConformanceDefect, "RL-2", "ReplayRequirement",
						fmt.Sprintf("requires replay %s, undershooting family %s guarantee %s (RAT-E1-F2)", req, fam.ID, fam.Replay))
				}
			}
		}
	}

	// Declared HR surfaces (HR-5, HR-6, HR-8).
	if c.Attribution == "" {
		defect(KindDocumentationDefect, "HR-5", "Attribution", "declares no attribution discipline")
	}
	if c.ReplaySemantics == "" {
		defect(KindDocumentationDefect, "HR-6", "ReplaySemantics", "declares no idempotent replay semantics")
	}
	if c.Escalation == "" {
		defect(KindDocumentationDefect, "HR-8", "Escalation", "declares no escalation discipline")
	}
	return findings
}

// crossArtefactFindings checks the ADDENDUM-01 §3 mappings: family→handler
// coverage and required-outcome reachability.
func crossArtefactFindings(fams []Family, contracts []HandlerContract) []Finding {
	var findings []Finding
	for _, f := range fams {
		servedBy := -1
		covered := make(map[OutcomeClass]bool)
		for i, c := range contracts {
			if !c.servesFamily(f.ID) {
				continue
			}
			if servedBy < 0 {
				servedBy = i
			}
			if oc, err := ParseOutcomeClass(string(c.OutcomeClass)); err == nil {
				covered[oc] = true
			}
		}
		if servedBy < 0 {
			if len(f.Disclosures) > 0 {
				findings = append(findings, Finding{
					Kind: KindDisclosed, Section: SectionCrossArtefact, Rule: "WS-E-1-D1", Subject: f.ID,
					Detail: "family is served by no handler contract — declared acceptable difference: " + f.Disclosures[0],
				})
			} else {
				findings = append(findings, Finding{
					Kind: KindDocumentationDefect, Section: SectionCrossArtefact, Rule: "WS-E-1-D1", Subject: f.ID,
					Detail: "orphan family: registered with no handler contract and no disclosure",
				})
			}
		}
		// AC-E1-8: no silent outcome path — every Required outcome class
		// must be reachable through at least one contract of the family.
		for _, req := range f.Required {
			if !covered[req] {
				findings = append(findings, Finding{
					Kind: KindConformanceDefect, Section: SectionCrossArtefact, Rule: "AC-E1-8", Subject: f.ID,
					Detail: fmt.Sprintf("required outcome %s is unreachable: no registered handler contract of the family declares it — a silent outcome path", req),
				})
			}
		}
	}
	return findings
}

// boundaryFindings checks the ADDENDUM-01 §4 boundary invariants.
func boundaryFindings(fams []Family) []Finding {
	var findings []Finding
	// Behaviour boundary: the four outcome classes are pairwise distinct
	// (Candidate ≠ Governed, Operational ≠ Candidate, Observational ≠
	// Candidate — the enum is the boundary).
	for i, a := range AllOutcomeClasses {
		for _, b := range AllOutcomeClasses[i+1:] {
			if a == b {
				findings = append(findings, Finding{
					Kind: KindArchitectureDefect, Section: SectionBoundary, Rule: "BEHAVIOUR-BOUNDARY", Subject: string(a),
					Detail: "outcome classes are not pairwise distinct",
				})
			}
		}
	}
	// Governance boundary: Governed outcomes always reflect decisions and
	// are retained RET-4 (ADOPTION-01 §5); runtime families must prohibit
	// candidacy and governance outright (validated per family).
	for _, f := range fams {
		for _, c := range []OutcomeClass{OutcomeCandidate, OutcomeGoverned} {
			if !outcomeSetOf(f.Permitted).contains(c) {
				continue
			}
			if f.RetentionFor(c) != RetentionAuthoritative {
				findings = append(findings, Finding{
					Kind: KindArchitectureDefect, Section: SectionBoundary, Rule: "GOVERNANCE-BOUNDARY", Subject: f.ID,
					Detail: fmt.Sprintf("family permits %s outcomes without RET-4 retention — governed outcomes and candidates are always RT-4 under ambiguity", c),
				})
			}
		}
	}
	return findings
}
