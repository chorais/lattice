package behaviour

// WS-E-5 Maturity Advancement Behaviour (commission
// AUTHORITY-ECOS-F-15-WS-E-5-COMMISSION-01): the first durable
// Knowledge-Evolution behaviour — the runtime collects maturity evidence
// (ME-1..ME-5), and when that evidence supports it, nominates a governance-
// bound maturity candidate over the specialised behavioural branch
//
//	Stimulus → Signal → Handler → Candidate → Governance → Evolution
//
// WS-E-4 answered "when should understanding be challenged?"; WS-E-5
// answers "when should understanding be considered mature?" — under the
// commission's core principle (§5):
//
//	The runtime may conclude: Maturity *might* have increased.
//	The runtime may never conclude: Maturity *has* increased.
//	Only governance may determine that.
//
// The maturity posture of record is therefore a nomination posture: the
// candidate kind of record is MaturityMightHaveIncreased, and candidacy is
// governance-eligible, never governance-approved (RC-3). Explicit non-goals
// (commission §4): promotion, assertion creation, trust evolution, knowledge
// mutation, governance decisions — none of which has any write surface here
// (REI-2 posture carried from WS-E-4; §14 automatic failure conditions
// remain structurally excluded).
//
// Maturity evidence inputs of record (commission §6):
//
//	ME-1 Usage Accumulation        ME-4 Re-Evaluation History
//	ME-2 Corroborating Evidence    ME-5 Governance Review History
//	ME-3 Stability Duration
//
// No evidence source is self-authorising: every evidence item must cite a
// non-empty external source, and the producing handler may never cite its
// own delivery identity (WS-E5-M2). Evidence items carry a handler-recorded
// polarity (confirming / disconfirming) — the runtime records conflicting
// maturity indicators verbatim and never resolves them (RAT-E5-D2); conflict
// resolution belongs to governance.
//
// Doctrine discipline (WS-E-4 posture carried forward): the maturity
// trigger determination is computed from the doctrine registry
// (family.AdoptedRegistry) at package level, never from a runtime's
// registry — a custom registry cannot self-authorise the maturity trigger,
// re-route its signal type or undershoot the doctrine family permission.

import (
	"fmt"
	"strings"

	"github.com/chorais/lattice/internal/stimulus"
	"github.com/chorais/lattice/internal/stimulus/family"
	"github.com/chorais/lattice/internal/store"
)

// SectionMaturity is the maturity-estate verification section.
const SectionMaturity = "Maturity"

// WS-E-5 rules of record (commission §3 Scope, §5 Core Principle, §6
// Maturity Evidence Model).
const (
	// RuleWSER5M1 — maturity posture of record: a maturity nomination's
	// kind must be the commissioned might-increase posture, must match the
	// trigger of record over the maturity signal type, at most one
	// commissioned nomination may be carried per proposal, and the runtime
	// registry must route the trigger's signal type exactly as doctrine
	// does (AC-E5-2; RAT-E5-F5).
	RuleWSER5M1 = "WS-E5-M1"
	// RuleWSER5M2 — evidence floor: a maturity nomination carries at least
	// one evidence item; every item is a commissioned kind (ME-1..ME-5)
	// with a non-empty observation and a non-empty external source — the
	// producing handler may never cite itself as an evidence source. No
	// evidence source is self-authorising (commission §6; RAT-E5-F1).
	RuleWSER5M2 = "WS-E5-M2"
	// RuleWSER5M3 — family permission: the routing family (doctrine and
	// runtime) must permit Candidate outcomes; deployment may not undershoot
	// the doctrine permission of record (WS-E5-M3 posture; AC-E5-8).
	RuleWSER5M3 = "WS-E5-M3"
	// RuleWSER5A1 — audit: every maturity nomination is audited against the
	// maturity evidence model of record (WS-E-5-D4).
	RuleWSER5A1 = "WS-E5-A1"
)

// MaturityMightHaveIncreased is the commissioned maturity posture of record
// (commission §5): the runtime's claim is *might*, never *has* — the
// candidate proposes maturity for governance determination and asserts
// nothing.
const MaturityMightHaveIncreased = "MaturityMightHaveIncreased"

// Commissioned maturity evidence kinds (commission §6).
const (
	EvidenceUsageAccumulation       = "ME-1" // Usage Accumulation
	EvidenceCorroboratingEvidence   = "ME-2" // Corroborating Evidence
	EvidenceStabilityDuration       = "ME-3" // Stability Duration
	EvidenceReEvaluationHistory     = "ME-4" // Re-Evaluation History
	EvidenceGovernanceReviewHistory = "ME-5" // Governance Review History
)

// MaturityEvidence is one collected evidence input of a maturity nomination
// (WS-E-5-D1 Maturity Evidence Model). An item records an observation — it
// never resolves one; polarity is handler-recorded and replayed verbatim.
type MaturityEvidence struct {
	// Kind is the commissioned evidence kind ("ME-1".."ME-5"). Unknown
	// kinds are refused (WS-E5-M2) — the evidence vocabulary is closed.
	Kind string
	// Detail is the observation of record (non-governance context).
	Detail string
	// Source cites where the evidence was observed. Non-empty and external
	// to the producing handler — no evidence source is self-authorising
	// (commission §6; WS-E5-M2).
	Source string
	// Disconfirming records the item's handler-observed polarity: false
	// (default) supports maturity; true records an indicator against
	// maturity (e.g. an unresolved re-evaluation challenge). Both
	// polarities are lawful evidence; the runtime records conflicting
	// indicators verbatim and never resolves them (RAT-E5-D2).
	Disconfirming bool
}

// MaturityNomination is a handler's declaration that its proposal is a
// commissioned maturity candidacy (WS-E-5-D2 Maturity Candidate Model).
// Like the WS-E-4 nomination, it is handler-supplied context: the runtime
// derives candidacy, lineage and identity exactly as in WS-E-3, so a
// maturity nomination can never influence a candidate's identity (RC-1) —
// and the nomination asserts a *might*, never a *has* (commission §5).
type MaturityNomination struct {
	// Kind is the maturity posture of record — only
	// MaturityMightHaveIncreased is lawful (WS-E5-M1).
	Kind string
	// Basis optionally records the handler's declared basis for the
	// nomination (non-governance context).
	Basis string
	// Evidence is the collected maturity evidence of record. At least one
	// lawful item is required (WS-E5-M2); the collection is replayed
	// verbatim — replay fabricating, dropping or resolving evidence is a
	// fabrication refusal (RAT-E5-F5).
	Evidence []MaturityEvidence
}

// cloneMaturityNomination deep-copies a maturity nomination including its
// evidence slice, so recorded and replayed candidates never alias handler
// state.
func cloneMaturityNomination(n *MaturityNomination) *MaturityNomination {
	if n == nil {
		return nil
	}
	out := *n
	out.Evidence = append([]MaturityEvidence(nil), n.Evidence...)
	return &out
}

// ————— trigger doctrine (WS-E-5-D1 Maturity Evidence Model) —————

// MaturityTriggerDetermination is the doctrine determination of record for
// the commissioned maturity trigger (WS-E-5-D1, executable form),
// derived from the doctrine registry — never from a runtime's registry.
type MaturityTriggerDetermination struct {
	// Trigger is the commissioned trigger identifier.
	Trigger string
	// Stimulus is the commission's trigger name.
	Stimulus string
	// SignalType is the code-level signal type carrying the trigger.
	SignalType string
	// FamilyID is the routing family of the signal type.
	FamilyID string
	// Status is the doctrine determination.
	Status TriggerStatus
	// Detail records the determination's basis.
	Detail string
}

// TriggerMA1 is the commissioned maturity trigger of record: maturity
// evidence observed, carried over the F-4 Review family signal type
// TypeMaturityEvidenceObserved (commission §6 posture; WS-E-4 proposed this
// stimulus without self-authorisation — WS-E-5 is the Authority's
// commissioning act for it).
const TriggerMA1 = "MA-1"

var maturityTriggerDetermination = buildMaturityTriggerDetermination()

func buildMaturityTriggerDetermination() MaturityTriggerDetermination {
	const (
		trigger  = TriggerMA1
		stimulus = "Maturity Evidence Observed"
		sigType  = family.TypeMaturityEvidenceObserved
	)
	doctrine := family.AdoptedRegistry()
	det := MaturityTriggerDetermination{
		Trigger:    trigger,
		Stimulus:   stimulus,
		SignalType: sigType,
	}
	fam, routed := doctrine.FamilyForType(sigType)
	if !routed {
		det.Status = TriggerNotRoutable
		det.Detail = fmt.Sprintf("signal type %s routes to no adopted family — not routable at the contract layer", sigType)
		return det
	}
	det.FamilyID = fam.ID
	if outcomePermittedBy(fam, family.OutcomeCandidate) {
		det.Status = TriggerPermitted
		det.Detail = fmt.Sprintf("%s %s permits Candidate outcomes — %s deliveries may carry %s maturity nominations", fam.ID, fam.Name, sigType, trigger)
	} else {
		det.Status = TriggerNotPermitted
		det.Detail = fmt.Sprintf("%s %s prohibits Candidate outcomes — %s is observed and recorded, never self-candidated", fam.ID, fam.Name, stimulus)
	}
	return det
}

// MaturityTrigger returns the doctrine maturity trigger determination of
// record (WS-E-5-D1, executable form).
func MaturityTrigger() MaturityTriggerDetermination {
	return maturityTriggerDetermination
}

// MaturityEvidenceKinds returns the commissioned evidence-kind catalogue of
// record (WS-E-5-D1): five kinds, ME-1..ME-5, in commissioned order.
func MaturityEvidenceKinds() []string {
	return []string{
		EvidenceUsageAccumulation,
		EvidenceCorroboratingEvidence,
		EvidenceStabilityDuration,
		EvidenceReEvaluationHistory,
		EvidenceGovernanceReviewHistory,
	}
}

// commissionedMaturityPosture reports whether kind is the commissioned
// might-increase posture of record — the sole lawful production input
// (WS-E5-M1; commission §5).
func commissionedMaturityPosture(kind string) bool {
	return kind == MaturityMightHaveIncreased
}

// ————— evidence and nomination violations (shared determination of record:
// eligibility, replay and audit cannot disagree — REI-3 posture) —————

type maturityViolation struct {
	Rule   string
	Detail string
}

// maturityViolations returns the doctrine violations of one maturity
// nomination against its recorded signal type and producing handler, in
// deterministic order. A nil nomination produces no violations — plain
// WS-E-3 candidacy remains outside the maturity estate.
func maturityViolations(n *MaturityNomination, signalType, handler string) []maturityViolation {
	if n == nil {
		return nil
	}
	if !commissionedMaturityPosture(n.Kind) {
		return []maturityViolation{{
			Rule: RuleWSER5M1,
			Detail: fmt.Sprintf("maturity nomination %q is not the commissioned posture of record %s — the runtime may conclude a might, never a has (commission §5)",
				n.Kind, MaturityMightHaveIncreased),
		}}
	}
	if signalType != maturityTriggerDetermination.SignalType {
		return []maturityViolation{{
			Rule: RuleWSER5M1,
			Detail: fmt.Sprintf("maturity nomination does not match signal type %s — the trigger of record %s routes via %s",
				signalType, maturityTriggerDetermination.Trigger, maturityTriggerDetermination.SignalType),
		}}
	}
	if len(n.Evidence) == 0 {
		return []maturityViolation{{
			Rule:   RuleWSER5M2,
			Detail: "maturity nomination carries no evidence — maturity without evidence is refused, never concluded (RAT-E5-F1; commission §6)",
		}}
	}
	kinds := map[string]bool{}
	for _, k := range MaturityEvidenceKinds() {
		kinds[k] = true
	}
	for i, e := range n.Evidence {
		if !kinds[e.Kind] {
			return []maturityViolation{{
				Rule: RuleWSER5M2,
				Detail: fmt.Sprintf("maturity evidence item %d carries kind %q — the evidence vocabulary is closed over %s (WS-E5-M2)",
					i+1, e.Kind, strings.Join(MaturityEvidenceKinds(), ", ")),
			}}
		}
		if strings.TrimSpace(e.Detail) == "" {
			return []maturityViolation{{
				Rule:   RuleWSER5M2,
				Detail: fmt.Sprintf("maturity evidence item %d (%s) carries no observation — evidence records an observation, never a bare claim (WS-E5-M2)", i+1, e.Kind),
			}}
		}
		if strings.TrimSpace(e.Source) == "" {
			return []maturityViolation{{
				Rule:   RuleWSER5M2,
				Detail: fmt.Sprintf("maturity evidence item %d (%s) cites no source — no evidence source is self-authorising (commission §6; WS-E5-M2)", i+1, e.Kind),
			}}
		}
		if handler != "" && e.Source == handler {
			return []maturityViolation{{
				Rule: RuleWSER5M2,
				Detail: fmt.Sprintf("maturity evidence item %d (%s) cites the producing handler %q as its source — no evidence source is self-authorising (commission §6; WS-E5-M2)",
					i+1, e.Kind, handler),
			}}
		}
	}
	return nil
}

// validateMaturityNomination enforces the WS-E-5 maturity candidacy rules on
// one nominated proposal (commission §3, §5, §6):
//
//   - WS-E5-M1 — the nomination kind is the commissioned might-increase
//     posture of record, matches the delivered signal type, and the runtime
//     registry routes that type exactly as doctrine does (a custom registry
//     cannot re-authorise doctrine routing);
//   - WS-E5-M2 — the evidence floor: at least one lawful evidence item,
//     each citing an external source (no self-authorising evidence source);
//   - WS-E5-M3 — the routing family (doctrine and runtime) permits
//     Candidate outcomes.
func validateMaturityNomination(reg *family.Registry, handler string, env stimulus.SignalEnvelope, n *MaturityNomination) error {
	for _, v := range maturityViolations(n, env.SignalType, handler) {
		return store.ET1("candidate-production", v.Rule, "Maturity",
			v.Detail+"; production refuses, never silently re-authorises")
	}
	det := maturityTriggerDetermination
	doctrineFam, doctrineRouted := family.AdoptedRegistry().FamilyForType(det.SignalType)
	if !doctrineRouted || !outcomePermittedBy(doctrineFam, family.OutcomeCandidate) {
		return store.ET1("candidate-production", RuleWSER5M3, "Family",
			fmt.Sprintf("doctrine routes %s outside a candidacy-permitting family — %s cannot lawfully carry maturity nominations (WS-E5-M3)", det.SignalType, det.Trigger))
	}
	if reg != nil {
		rf, routed := reg.FamilyForType(det.SignalType)
		if !routed || rf.ID != det.FamilyID {
			runtimeFamily := "unroutable"
			if routed {
				runtimeFamily = rf.ID
			}
			return store.ET1("candidate-production", RuleWSER5M1, "Routing",
				fmt.Sprintf("runtime registry routes %s to family %s — the trigger of record %s routes via %s; a custom registry cannot re-authorise doctrine routing", det.SignalType, runtimeFamily, det.Trigger, det.FamilyID))
		}
		if !outcomePermittedBy(rf, family.OutcomeCandidate) {
			return store.ET1("candidate-production", RuleWSER5M3, "Family",
				fmt.Sprintf("runtime family %s prohibits Candidate outcomes — deployment may not undershoot the doctrine permission of record (WS-E5-M3)", rf.ID))
		}
	}
	return nil
}

// maturityFindings renders one candidate's maturity estate as audit
// findings (WS-E5-A1): doctrine violations as conformance defects; sparse
// evidence and unresolved conflicting indicators as declared disclosures —
// the runtime records both verbatim and resolves neither. Nil nominations
// produce no findings — plain WS-E-3 candidacy remains outside the
// maturity estate.
func maturityFindings(c ReviewCandidate) []family.Finding {
	var out []family.Finding
	for _, v := range maturityViolations(c.Maturity, c.SignalType, c.Handler) {
		out = append(out, family.Finding{
			Kind:    family.KindConformanceDefect,
			Section: SectionMaturity,
			Rule:    v.Rule,
			Subject: c.CandidateID,
			Detail:  v.Detail,
		})
	}
	if c.Maturity == nil {
		return out
	}
	confirming, disconfirming := 0, 0
	for _, e := range c.Maturity.Evidence {
		if e.Disconfirming {
			disconfirming++
		} else {
			confirming++
		}
	}
	if len(c.Maturity.Evidence) == 1 {
		out = append(out, family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionMaturity,
			Rule:    RuleWSER5M2,
			Subject: c.CandidateID,
			Detail:  "sparse maturity evidence (single item) — candidacy is recorded; the corroboration posture is governance's to weigh (RAT-E5-D1)",
		})
	}
	if confirming > 0 && disconfirming > 0 {
		out = append(out, family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionMaturity,
			Rule:    RuleWSER5A1,
			Subject: c.CandidateID,
			Detail: fmt.Sprintf("conflicting maturity indicators (%d confirming, %d disconfirming) recorded verbatim and unresolved — conflict resolution belongs to governance, never the runtime (RAT-E5-D2)",
				confirming, disconfirming),
		})
	}
	return out
}

// ————— audit and verification (WS-E-5-D4, WS-E-5-D5) —————

// MaturityAuditReport is the deterministic maturity audit report
// (WS-E-5-D4): the candidate-estate audit findings plus the doctrine-drift
// findings of the runtime registry, over the maturity trigger determination
// of record.
type MaturityAuditReport struct {
	Candidates int
	Triggers   []MaturityTriggerDetermination
	Findings   []family.Finding
}

// Defects returns the audit findings that block acceptance.
func (r MaturityAuditReport) Defects() []family.Finding {
	return findingsExcludingDisclosures(r.Findings)
}

// Disclosures returns the declared scope disclosures of the report.
func (r MaturityAuditReport) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range r.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// AuditMaturity audits the runtime's maturity estate (AC-E5-4; Gate B):
// per-candidate maturity conformance and doctrine-drift of the runtime
// registry. Findings compose in deterministic order.
func AuditMaturity(rt *Runtime) MaturityAuditReport {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	base, count := candidateAuditFindings(rt)
	findings := append(append([]family.Finding(nil), base...), maturityDriftFindings(rt.reg)...)
	return MaturityAuditReport{
		Candidates: count,
		Triggers:   []MaturityTriggerDetermination{MaturityTrigger()},
		Findings:   findings,
	}
}

// MaturityVerification is the deterministic maturity conformance report
// (WS-E-5-D5): the audit findings plus the WS-E-5 scope disclosures, over a
// snapshot of the candidate ledger and the trigger determination of record.
type MaturityVerification struct {
	Candidates []ReviewCandidate
	Triggers   []MaturityTriggerDetermination
	Findings   []family.Finding
}

// Defects returns the verification findings that block acceptance.
func (v MaturityVerification) Defects() []family.Finding {
	return findingsExcludingDisclosures(v.Findings)
}

// Disclosures returns the declared scope disclosures of the verification.
func (v MaturityVerification) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range v.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// VerifyMaturity verifies the runtime's maturity estate (AC-E5-1..12
// evidence): nomination conformance, evidence-floor enforcement,
// doctrine-drift, governance boundary and the might-vs-has posture.
// Identical runtimes produce identical reports.
func VerifyMaturity(rt *Runtime) MaturityVerification {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	base, _ := candidateAuditFindings(rt)
	findings := append(append([]family.Finding(nil), base...), maturityDriftFindings(rt.reg)...)
	findings = append(findings,
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionMaturity,
			Rule:    RuleWSER5M1,
			Subject: "Maturity Posture",
			Detail: "the commissioned posture of record is " + MaturityMightHaveIncreased +
				" — the runtime may conclude that maturity might have increased, never that it has; only governance determines maturity (commission §5)",
		},
		family.Finding{
			Kind:    family.KindDisclosed,
			Section: SectionMaturity,
			Rule:    RuleWSER5M2,
			Subject: "Evidence Model",
			Detail: "commissioned evidence kinds of record: " + strings.Join(MaturityEvidenceKinds(), ", ") +
				" — no evidence source is self-authorising; items carry handler-recorded polarity and conflicting indicators are recorded verbatim, never resolved (RAT-E5-D2)",
		},
	)
	return MaturityVerification{
		Candidates: rt.candidates.Entries(),
		Triggers:   []MaturityTriggerDetermination{MaturityTrigger()},
		Findings:   findings,
	}
}

// maturityDriftFindings compares the runtime registry against the doctrine
// determination of record for the commissioned maturity trigger. Any
// divergence is an architecture defect — a runtime registry cannot
// re-authorise doctrine routing or undershoot doctrine permissions
// (AC-E5-8 posture, no authority leakage).
func maturityDriftFindings(reg *family.Registry) []family.Finding {
	det := maturityTriggerDetermination
	if det.Status != TriggerPermitted {
		return nil
	}
	var findings []family.Finding
	rf, routed := reg.FamilyForType(det.SignalType)
	if !routed || rf.ID != det.FamilyID {
		runtimeFamily := "unroutable"
		if routed {
			runtimeFamily = rf.ID
		}
		findings = append(findings, family.Finding{
			Kind:    family.KindArchitectureDefect,
			Section: SectionMaturity,
			Rule:    RuleWSER5M1,
			Subject: det.Trigger,
			Detail: fmt.Sprintf("runtime registry routes %s to family %s — doctrine routes the trigger of record via %s; authority leakage",
				det.SignalType, runtimeFamily, det.FamilyID),
		})
		return findings
	}
	if !outcomePermittedBy(rf, family.OutcomeCandidate) {
		findings = append(findings, family.Finding{
			Kind:    family.KindArchitectureDefect,
			Section: SectionMaturity,
			Rule:    RuleWSER5M3,
			Subject: det.Trigger,
			Detail: fmt.Sprintf("runtime family %s prohibits Candidate outcomes — doctrine permission of record undershot (WS-E5-M3)",
				rf.ID),
		})
	}
	return findings
}

// ————— readiness (WS-E-5-D6 Maturity Readiness Report) —————

// MaturityGate is one acceptance-gate readiness determination of the WS-E-5
// estate (commission §13 Gates A–E, in executable form).
type MaturityGate struct {
	// Gate is the commission's gate identifier ("A".."E").
	Gate string
	// Name is the gate's commissioned name.
	Name string
	// Status is READY or NOT-READY.
	Status string
	// Basis records the rules of record the gate stands on and the
	// runtime evidence observed for it.
	Basis string
}

// MaturityReadiness is the deterministic maturity readiness report
// (WS-E-5-D6): the five acceptance gates of the commission, each derived
// from the verification findings of the runtime, plus those findings.
type MaturityReadiness struct {
	Gates      []MaturityGate
	Candidates int
	Findings   []family.Finding
}

// Defects returns the readiness findings that block acceptance.
func (r MaturityReadiness) Defects() []family.Finding {
	return findingsExcludingDisclosures(r.Findings)
}

// Disclosures returns the declared scope disclosures of the report.
func (r MaturityReadiness) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range r.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// ReadinessMaturity derives the WS-E-5 acceptance-gate readiness of the
// runtime's maturity estate (commission §13). A gate is READY when no
// blocking defect finding bears on its rules of record; the basis names
// both the rules and the runtime evidence. Identical runtimes produce
// identical reports.
func ReadinessMaturity(rt *Runtime) MaturityReadiness {
	ver := VerifyMaturity(rt)
	rulesFor := map[string][]string{
		"A": {RuleWSER5M2},
		"B": {RuleWSER5M1, RuleWSER5M3},
		"C": {"RC-3"},
		"D": {RuleWSER3R1, "RL-1", RuleWSER5M1, RuleWSER5M2},
		"E": {"RC-3", RuleWSER5M1, RuleWSER5M3},
	}
	names := map[string]string{
		"A": "Maturity Evidence",
		"B": "Maturity Candidate Production",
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
	bases := map[string]string{
		"A": "evidence floor WS-E5-M2 over the closed kind catalogue " + strings.Join(MaturityEvidenceKinds(), ", ") + " — no self-authorising evidence source (commission §6)",
		"B": "maturity posture WS-E5-M1 and family permission WS-E5-M3 over the trigger of record " + maturityTriggerDetermination.Trigger + " (" + maturityTriggerDetermination.SignalType + " via " + maturityTriggerDetermination.FamilyID + ", doctrine " + string(maturityTriggerDetermination.Status) + ")",
		"C": "governance intake recorded at candidacy, identity-derived, disposition " + string(IntakeDispositionRecorded) + " — governance remains external to the runtime (RC-3)",
		"D": "replay re-derivation over recorded lineage (WS-E3-R1) with maturity-nomination fabrication refused (RAT-E5-F5) and RL-1 durable witness embedded",
		"E": "closed two-value CandidateStatus set, Review-only kind allow-list, no promotion/approval/assertion path anywhere in the runtime (RC-3/RC-4; commission §4 non-goals)",
	}
	gates := make([]MaturityGate, 0, 5)
	for _, g := range []string{"A", "B", "C", "D", "E"} {
		status := "READY"
		if len(blocked[g]) > 0 {
			status = "NOT-READY"
		}
		basis := bases[g] + "; runtime evidence: " + fmt.Sprintf("%d candidate(s) of record", ver.candidateCount())
		if len(blocked[g]) > 0 {
			basis += "; blocking findings: " + strings.Join(blocked[g], "; ")
		}
		gates = append(gates, MaturityGate{Gate: g, Name: names[g], Status: status, Basis: basis})
	}
	return MaturityReadiness{
		Gates:      gates,
		Candidates: ver.candidateCount(),
		Findings:   ver.Findings,
	}
}

func (v MaturityVerification) candidateCount() int { return len(v.Candidates) }
