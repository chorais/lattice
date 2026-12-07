package behaviour

// WS-E-4 Re-Evaluation Behaviour (commission
// AUTHORITY-ECOS-F-15-WS-E-4-COMMISSION-01): the first genuine evolution
// behaviour — the runtime produces Review Candidates in response to
// qualifying stimuli, operationalising the doctrine that understanding is
// not static, knowledge may be challenged, review may be required, and
// governance decides ("understanding proposes, governance decides").
//
// WS-E-4 realises the specialised behavioural branch
//
//	Stimulus → Signal → Handler → Candidate → Governance → Evolution
//
// for the first commissioned triggers, while the governing universal law
//
//	Stimulus → Signal → Handler → Classified Outcome
//
// remains preserved (WS-E-ARCHITECTURE-ADOPTION-01 §2; WS-E-3 DISPOSITION
// §6). A re-evaluation candidate is governance-eligible, never
// governance-approved (RC-3); no stimulus may alter Knowledge, mutate
// Assertions, Engrams or Confidence directly (REI-2).
//
// Re-Evaluation invariants realised here (commission §8):
//
//	REI-1 re-evaluation produces Candidates, never decisions.
//	REI-2 no stimulus mutates the knowledge plane directly.
//	REI-3 all re-evaluation outcomes remain replayable, attributable,
//	      auditable.
//	REI-4 every re-evaluation candidate satisfies RL-1 (durable witness)
//	      and RL-2 (replay floor) via the WS-E-3 candidate machinery.
//
// Commission §6 discipline: the implementation evaluates the six
// commissioned stimuli RE-1..RE-6 against the frozen WS-E-1 family
// matrices and proposes — but does not self-authorise — additional
// stimuli. Determinations are computed from the doctrine registry
// (family.AdoptedRegistry) at package level, never from a runtime's
// registry: a custom registry cannot self-authorise a trigger, re-route a
// trigger's signal type or undershoot a doctrine family permission
// (AC-E4-9, no authority leakage).

import (
	"fmt"
	"strings"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
	"github.com/chorais/lattice/internal/store"
)

// SectionReEvaluation is the re-evaluation-estate verification section.
const SectionReEvaluation = "ReEvaluation"

// WS-E-4 rules of record (commission §5 Candidate Eligibility, §8
// Invariants; verification act E4-RQ posture).
const (
	// RuleWSER4T1 — trigger of record: a nomination's kind must be a
	// commissioned permitted trigger, must match the delivered signal type,
	// and the runtime registry must route that type exactly as doctrine
	// does (AC-E4-9; RAT-E4-F6).
	RuleWSER4T1 = "WS-E4-T1"
	// RuleWSER4P1 — family permission: the routing family (doctrine and
	// runtime) must permit Candidate outcomes; a family that prohibits
	// candidacy cannot be re-authorised by deployment (WS-E4-P1).
	RuleWSER4P1 = "WS-E4-P1"
	// RuleWSER4C1 — confidence carriage: ConfidenceObserved may be carried
	// only by RE-3 nominations; absence is preserved, never fabricated as
	// a value (RAT-E4-D5).
	RuleWSER4C1 = "WS-E4-C1"
	// RuleWSER4A1 — audit: every nomination is audited against the doctrine
	// determinations of record (WS-E-4-D5; E4-RQ posture).
	RuleWSER4A1 = "WS-E4-A1"
)

// Commissioned re-evaluation stimulus identifiers (commission §6).
const (
	TriggerRE1 = "RE-1" // New Evidence Observed
	TriggerRE2 = "RE-2" // Evidence Contradicted
	TriggerRE3 = "RE-3" // Confidence Shift
	TriggerRE4 = "RE-4" // Relationship Changed
	TriggerRE5 = "RE-5" // Governance Act Observed
	TriggerRE6 = "RE-6" // Lifecycle Transition Observed
)

// TriggerStatus is the doctrine determination of one commissioned stimulus
// against the frozen WS-E-1 family matrices.
type TriggerStatus string

const (
	// TriggerPermitted — the signal routes to a family whose Permitted
	// space includes Candidate; the trigger may carry re-evaluation
	// nominations.
	TriggerPermitted TriggerStatus = "Permitted"
	// TriggerNotPermitted — the routing family prohibits Candidate
	// outcomes; the stimulus is observed, never self-candidated.
	TriggerNotPermitted TriggerStatus = "NotPermitted"
	// TriggerNotRoutable — the stimulus routes to machinery that declares
	// no code-level signal type labels; not routable at the contract layer.
	TriggerNotRoutable TriggerStatus = "NotRoutable"
)

// TriggerDetermination is the doctrine determination of record for one
// commissioned stimulus (WS-E-4-D1 Re-Evaluation Trigger Catalogue, in
// executable form). Determinations derive from the doctrine registry, never
// from a runtime's registry.
type TriggerDetermination struct {
	// Trigger is the commissioned stimulus identifier ("RE-1".."RE-6").
	Trigger string
	// Stimulus is the commission's stimulus name.
	Stimulus string
	// SignalType is the code-level signal type carrying the stimulus
	// (empty where the machinery declares no code-level labels).
	SignalType string
	// FamilyID is the routing family of the signal type.
	FamilyID string
	// Status is the doctrine determination.
	Status TriggerStatus
	// Detail records the determination's basis.
	Detail string
}

// ReEvaluationNomination is a handler's declaration that its proposal is a
// commissioned re-evaluation trigger (WS-E-4-D2 Re-Evaluation Candidate
// Model). The nomination is handler-supplied context; everything lawful
// about it is validated against the doctrine determinations — the runtime
// derives candidacy, lineage and identity exactly as in WS-E-3, so a
// nomination can never influence a candidate's identity (RC-1).
type ReEvaluationNomination struct {
	// Kind is the commissioned trigger of record ("RE-1".."RE-6"). Only
	// Permitted determinations are lawful (WS-E4-T1).
	Kind string
	// Basis optionally records the handler's declared basis for the
	// nomination (non-governance context).
	Basis string
	// ConfidenceObserved optionally carries the confidence observed at
	// nomination time. Lawful only on RE-3 (WS-E4-C1). A nil value is a
	// preserved absence — never fabricated as a value (RAT-E4-D5; QF
	// doctrine: Absent ≠ 0.0).
	ConfidenceObserved *float64
}

// cloneNomination deep-copies a nomination, including the confidence
// pointer, so recorded and replayed candidates never alias handler state.
func cloneNomination(n *ReEvaluationNomination) *ReEvaluationNomination {
	if n == nil {
		return nil
	}
	out := *n
	if n.ConfidenceObserved != nil {
		c := *n.ConfidenceObserved
		out.ConfidenceObserved = &c
	}
	return &out
}

// ————— trigger doctrine (WS-E-4-D1 Re-Evaluation Trigger Catalogue) —————

type triggerSpec struct {
	Trigger    string
	Stimulus   string
	SignalType string
}

// triggerSpecs are the six stimuli the commission directs the
// implementation to evaluate (commission §6). RE-6 carries no code-level
// signal type: ST-9 lifecycle machinery is SIF-9-1..6-typed (WS-E-1 C-2
// routing disclosure).
var triggerSpecs = []triggerSpec{
	{TriggerRE1, "New Evidence Observed", family.TypeDerivedAssertionProduced},
	{TriggerRE2, "Evidence Contradicted", family.TypeEvidenceContradicted},
	{TriggerRE3, "Confidence Shift", family.TypeConfidenceShifted},
	{TriggerRE4, "Relationship Changed", family.TypeRelationshipChanged},
	{TriggerRE5, "Governance Act Observed", family.TypeGovernanceActObserved},
	{TriggerRE6, "Lifecycle Transition Observed", ""},
}

// proposedNotCommissioned are additional stimuli the implementation
// proposes but does not self-authorise (commission §6: "may propose
// additional stimuli but shall not self-authorise them"). Production
// refuses nominations over these signal types (WS-E4-T1).
var proposedNotCommissioned = []string{
	family.TypeDissonanceDetected,
	family.TypeKnowledgeStaleObserved,
	family.TypeMaturityEvidenceObserved,
	family.TypeRelationshipEstablished,
	family.TypeRelationshipDecayed,
}

// reEvaluationDeterminations are the doctrine determinations of record,
// computed once from the doctrine registry (family.AdoptedRegistry) —
// never from a runtime registry, so no custom registry can self-authorise
// a trigger (AC-E4-9).
var reEvaluationDeterminations = buildReEvaluationDeterminations()

func buildReEvaluationDeterminations() []TriggerDetermination {
	doctrine := family.AdoptedRegistry()
	out := make([]TriggerDetermination, 0, len(triggerSpecs))
	for _, spec := range triggerSpecs {
		det := TriggerDetermination{
			Trigger:    spec.Trigger,
			Stimulus:   spec.Stimulus,
			SignalType: spec.SignalType,
		}
		if spec.SignalType == "" {
			det.FamilyID = "F-3"
			det.Status = TriggerNotRoutable
			det.Detail = "ST-9 lifecycle machinery is SIF-9-1..6-typed; F-3 declares no code-level signal type labels (WS-E-1 C-2 routing disclosure) — not routable at the contract layer"
			out = append(out, det)
			continue
		}
		fam, routed := doctrine.FamilyForType(spec.SignalType)
		if !routed {
			det.Status = TriggerNotRoutable
			det.Detail = fmt.Sprintf("signal type %s routes to no adopted family — not routable at the contract layer", spec.SignalType)
			out = append(out, det)
			continue
		}
		det.FamilyID = fam.ID
		if outcomePermittedBy(fam, family.OutcomeCandidate) {
			det.Status = TriggerPermitted
			det.Detail = fmt.Sprintf("%s %s permits Candidate outcomes — %s deliveries may carry %s re-evaluation nominations", fam.ID, fam.Name, spec.SignalType, spec.Trigger)
		} else {
			det.Status = TriggerNotPermitted
			det.Detail = fmt.Sprintf("%s %s prohibits Candidate outcomes — %s is observed and recorded, never self-candidated", fam.ID, fam.Name, spec.Stimulus)
		}
		out = append(out, det)
	}
	return out
}

// ReEvaluationTriggers returns the doctrine trigger determinations of
// record (WS-E-4-D1, executable form), in commissioned-stimulus order.
func ReEvaluationTriggers() []TriggerDetermination {
	return append([]TriggerDetermination(nil), reEvaluationDeterminations...)
}

// commissionedTrigger returns the doctrine determination for a nomination
// kind only when it is a commissioned permitted trigger — the sole lawful
// production gate input (WS-E4-T1).
func commissionedTrigger(kind string) (TriggerDetermination, bool) {
	for _, det := range reEvaluationDeterminations {
		if det.Trigger == kind && det.Status == TriggerPermitted {
			return det, true
		}
	}
	return TriggerDetermination{}, false
}

// outcomePermittedBy reports whether the family's Permitted space contains
// the outcome class.
func outcomePermittedBy(f family.Family, outcome family.OutcomeClass) bool {
	for _, o := range f.Permitted {
		if o == outcome {
			return true
		}
	}
	return false
}

// ————— production eligibility (WS-E-4-D3 Eligibility Determination Rules) —————

// validateNominatedTrigger enforces the WS-E-4 candidate eligibility rules
// on one nominated proposal (commission §5; REI-1..REI-4):
//
//   - WS-E4-T1 — the nomination kind is a commissioned permitted trigger
//     matching the delivered signal type, and the runtime registry routes
//     that type exactly as doctrine does (a custom registry cannot
//     re-authorise doctrine routing, AC-E4-9);
//   - WS-E4-P1 — the routing family (doctrine and runtime) permits
//     Candidate outcomes;
//   - WS-E4-C1 — observed confidence is carried by RE-3 nominations only.
func validateNominatedTrigger(reg *family.Registry, env stimulus.SignalEnvelope, n *ReEvaluationNomination) error {
	det, ok := commissionedTrigger(n.Kind)
	if !ok {
		return store.ET1("candidate-production", RuleWSER4T1, "Trigger",
			fmt.Sprintf("re-evaluation nomination %q is not a commissioned permitted trigger (commission §6); production refuses, never silently re-authorises", n.Kind))
	}
	if env.SignalType != det.SignalType {
		return store.ET1("candidate-production", RuleWSER4T1, "Trigger",
			fmt.Sprintf("re-evaluation nomination %s does not match signal type %s — the trigger of record is %s over %s", n.Kind, env.SignalType, det.Trigger, det.SignalType))
	}
	doctrineFam, doctrineRouted := family.AdoptedRegistry().FamilyForType(det.SignalType)
	if !doctrineRouted || !outcomePermittedBy(doctrineFam, family.OutcomeCandidate) {
		return store.ET1("candidate-production", RuleWSER4P1, "Family",
			fmt.Sprintf("doctrine routes %s outside a candidacy-permitting family — %s cannot lawfully carry re-evaluation nominations (WS-E4-P1)", det.SignalType, det.Trigger))
	}
	if reg != nil {
		rf, routed := reg.FamilyForType(det.SignalType)
		if !routed || rf.ID != det.FamilyID {
			runtimeFamily := "unroutable"
			if routed {
				runtimeFamily = rf.ID
			}
			return store.ET1("candidate-production", RuleWSER4T1, "Routing",
				fmt.Sprintf("runtime registry routes %s to family %s — the trigger of record %s routes via %s; a custom registry cannot re-authorise doctrine routing (AC-E4-9)", det.SignalType, runtimeFamily, det.Trigger, det.FamilyID))
		}
		if !outcomePermittedBy(rf, family.OutcomeCandidate) {
			return store.ET1("candidate-production", RuleWSER4P1, "Family",
				fmt.Sprintf("runtime family %s prohibits Candidate outcomes — deployment may not undershoot the doctrine permission of record (WS-E4-P1, AC-E4-9)", rf.ID))
		}
	}
	if n.ConfidenceObserved != nil && n.Kind != TriggerRE3 {
		return store.ET1("candidate-production", RuleWSER4C1, "Confidence",
			fmt.Sprintf("re-evaluation nomination %s carries observed confidence — confidence carriage is lawful only on %s (WS-E4-C1)", n.Kind, TriggerRE3))
	}
	return nil
}

// nominationViolations returns the doctrine violations of one nomination
// against its recorded signal type, in deterministic order. Replay and
// audit share this single determination of record (REI-3).
func nominationViolations(n *ReEvaluationNomination, signalType string) []nominationViolation {
	if n == nil {
		return nil
	}
	det, ok := commissionedTrigger(n.Kind)
	if !ok {
		return []nominationViolation{{
			Rule:   RuleWSER4T1,
			Detail: fmt.Sprintf("re-evaluation nomination %q is not a commissioned permitted trigger (commission §6)", n.Kind),
		}}
	}
	if signalType != det.SignalType {
		return []nominationViolation{{
			Rule:   RuleWSER4T1,
			Detail: fmt.Sprintf("re-evaluation nomination %s does not match signal type %s — the trigger of record is %s over %s", n.Kind, signalType, det.Trigger, det.SignalType),
		}}
	}
	if n.ConfidenceObserved != nil && n.Kind != TriggerRE3 {
		return []nominationViolation{{
			Rule:   RuleWSER4C1,
			Detail: fmt.Sprintf("re-evaluation nomination %s carries observed confidence — confidence carriage is lawful only on %s (WS-E4-C1)", n.Kind, TriggerRE3),
		}}
	}
	return nil
}

type nominationViolation struct {
	Rule   string
	Detail string
}

// nominationFindings renders the doctrine violations of one candidate's
// nomination as audit findings (WS-E4-A1). Nil nominations produce no
// findings — plain WS-E-3 candidacy remains outside the re-evaluation
// estate.
func nominationFindings(c ReviewCandidate) []family.Finding {
	var out []family.Finding
	for _, v := range nominationViolations(c.ReEvaluation, c.SignalType) {
		out = append(out, family.Finding{
			Kind:    family.KindConformanceDefect,
			Section: SectionReEvaluation,
			Rule:    v.Rule,
			Subject: c.CandidateID,
			Detail:  v.Detail,
		})
	}
	return out
}

// ————— audit and verification (WS-E-4-D5, WS-E-4-D6) —————

// ReEvaluationAuditReport is the deterministic re-evaluation audit report
// (WS-E-4-D5): the candidate-estate audit findings plus the doctrine-drift
// findings of the runtime registry, over the trigger determinations of
// record.
type ReEvaluationAuditReport struct {
	Candidates int
	Triggers   []TriggerDetermination
	Findings   []family.Finding
}

// Defects returns the audit findings that block acceptance.
func (r ReEvaluationAuditReport) Defects() []family.Finding {
	return findingsExcludingDisclosures(r.Findings)
}

// Disclosures returns the declared scope disclosures of the report.
func (r ReEvaluationAuditReport) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range r.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// AuditReEvaluation audits the runtime's re-evaluation estate (AC-E4-5;
// Gate B): per-candidate nomination conformance and doctrine-drift of the
// runtime registry. Findings compose in deterministic order.
func AuditReEvaluation(rt *Runtime) ReEvaluationAuditReport {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	base, count := candidateAuditFindings(rt)
	findings := append(append([]family.Finding(nil), base...), reEvaluationDriftFindings(rt.reg)...)
	return ReEvaluationAuditReport{
		Candidates: count,
		Triggers:   ReEvaluationTriggers(),
		Findings:   findings,
	}
}

// ReEvaluationVerification is the deterministic re-evaluation conformance
// report (WS-E-4-D6): the audit findings plus the WS-E-4 scope
// disclosures, over a snapshot of the candidate ledger and the trigger
// determinations of record.
type ReEvaluationVerification struct {
	Candidates []ReviewCandidate
	Triggers   []TriggerDetermination
	Findings   []family.Finding
}

// Defects returns the verification findings that block acceptance.
func (v ReEvaluationVerification) Defects() []family.Finding {
	return findingsExcludingDisclosures(v.Findings)
}

// Disclosures returns the declared scope disclosures of the verification.
func (v ReEvaluationVerification) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range v.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// VerifyReEvaluation verifies the runtime's re-evaluation estate (AC-E4-1
// ..12 evidence): nomination conformance, doctrine-drift, governance
// boundary and the commissioned-vs-proposed stimulus posture. Identical
// runtimes produce identical reports.
func VerifyReEvaluation(rt *Runtime) ReEvaluationVerification {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	base, _ := candidateAuditFindings(rt)
	findings := append(append([]family.Finding(nil), base...), reEvaluationDriftFindings(rt.reg)...)
	findings = append(findings,
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionReEvaluation,
			Rule:    RuleWSER4T1,
			Subject: "Proposed Stimuli",
			Detail: "additional re-evaluation stimuli are proposed but not commissioned (commission §6 — no self-authorisation): " +
				strings.Join(proposedNotCommissioned, ", ") + " — production refuses nominations over these signal types",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionReEvaluation,
			Rule:    "WS-E-1",
			Subject: "RE-5 / RE-6 Determinations",
			Detail:  "RE-5 is NotPermitted (F-6 prohibits Candidate outcomes — governance acts are observed, never self-candidated); RE-6 is NotRoutable (F-3 declares no code-level signal type labels, SIF-9-1..6)",
		},
	)
	return ReEvaluationVerification{
		Candidates: rt.candidates.Entries(),
		Triggers:   ReEvaluationTriggers(),
		Findings:   findings,
	}
}

// reEvaluationDriftFindings compares the runtime registry against the
// doctrine determinations of record for every commissioned permitted
// trigger. Any divergence is an architecture defect — a runtime registry
// cannot re-authorise doctrine routing or undershoot doctrine permissions
// (AC-E4-9, no authority leakage).
func reEvaluationDriftFindings(reg *family.Registry) []family.Finding {
	var findings []family.Finding
	for _, det := range reEvaluationDeterminations {
		if det.Status != TriggerPermitted {
			continue
		}
		rf, routed := reg.FamilyForType(det.SignalType)
		if !routed || rf.ID != det.FamilyID {
			runtimeFamily := "unroutable"
			if routed {
				runtimeFamily = rf.ID
			}
			findings = append(findings, family.Finding{
				Kind:    family.KindArchitectureDefect,
				Section: SectionReEvaluation,
				Rule:    RuleWSER4T1,
				Subject: det.Trigger,
				Detail: fmt.Sprintf("runtime registry routes %s to family %s — doctrine routes the trigger of record via %s; authority leakage (AC-E4-9)",
					det.SignalType, runtimeFamily, det.FamilyID),
			})
			continue
		}
		if !outcomePermittedBy(rf, family.OutcomeCandidate) {
			findings = append(findings, family.Finding{
				Kind:    family.KindArchitectureDefect,
				Section: SectionReEvaluation,
				Rule:    RuleWSER4P1,
				Subject: det.Trigger,
				Detail: fmt.Sprintf("runtime family %s prohibits Candidate outcomes — doctrine permission of record undershot (WS-E4-P1, AC-E4-9)",
					rf.ID),
			})
		}
	}
	return findings
}
