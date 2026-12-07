package behaviour

import (
	"fmt"

	"github.com/chorais/lattice/internal/stimulus/family"
)

// Verification sections of the runtime-level conformance report, alongside
// the WS-E-1 family sections carried through from family.Verify.
const (
	SectionRuntime  = "Runtime"
	SectionCoverage = "Coverage"
	SectionPolicy   = "Policy"
)

// Verification is the deterministic runtime-level conformance report
// (WS-E-2-D6 Handler Verification Report): the WS-E-1 family and contract
// verification of the runtime's registry and registered contracts, plus the
// runtime's own findings. Identical runtimes produce identical reports in
// identical order (determinism is asserted in test).
type Verification struct {
	Families      []family.Family
	Contracts     []family.HandlerContract
	Findings      []family.Finding
	LedgerEntries int
}

// Defects returns the findings that block acceptance (any defect kind).
func (v Verification) Defects() []family.Finding {
	var out []family.Finding
	for _, f := range v.Findings {
		if f.Kind != family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// Disclosures returns the declared acceptable differences.
func (v Verification) Disclosures() []family.Finding {
	var out []family.Finding
	for _, f := range v.Findings {
		if f.Kind == family.KindDisclosed {
			out = append(out, f)
		}
	}
	return out
}

// Verify produces the runtime conformance report. Findings compose, in
// deterministic order:
//
//  1. the family-layer report (family.Verify) over the registry and the
//     registered contracts;
//  2. registry identity: duplicate contract names would make the D5
//     registry of record ambiguous (review Condition C-1; registration
//     already refuses them — the check is independent defense);
//  3. outcome-class coverage: all four adopted classes must be represented
//     across registered contracts (AC-E2-8);
//  4. retention policy floors: RL-2 undershoot re-checked over the current
//     registry (AC-E2-5/AC-E2-9).
func Verify(rt *Runtime) Verification {
	rt.mu.Lock()
	defer rt.mu.Unlock()

	report := family.Verify(rt.reg, rt.contracts)
	findings := append([]family.Finding(nil), report.Findings...)

	// — Registry identity (review Condition C-1) —
	seen := map[string]bool{}
	for _, c := range rt.contracts {
		if seen[c.Name] {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionRuntime, Rule: "WS-E2-C1", Subject: c.Name,
				Detail: "duplicate handler contract name — the registry identity of record is ambiguous (WS-E-1-REVIEW-01 Condition C-1)",
			})
		}
		seen[c.Name] = true
	}

	// — Outcome-class coverage (AC-E2-8) —
	covered := map[family.OutcomeClass]bool{}
	for _, c := range rt.contracts {
		covered[c.OutcomeClass] = true
	}
	for _, class := range family.AllOutcomeClasses {
		if !covered[class] {
			findings = append(findings, family.Finding{
				Kind: family.KindConformanceDefect, Section: SectionCoverage, Rule: "AC-E2-8", Subject: string(class),
				Detail: fmt.Sprintf("no registered handler declares outcome class %s — WS-E-2 requires all four adopted outcome classes represented", class),
			})
		}
	}

	// — Retention policy floors (RL-2) —
	if err := rt.policy.Validate(rt.reg); err != nil {
		findings = append(findings, family.Finding{
			Kind: family.KindArchitectureDefect, Section: SectionPolicy, Rule: "RL-2", Subject: "RetentionPolicy",
			Detail: err.Error(),
		})
	}

	return Verification{
		Families:      report.Families,
		Contracts:     append([]family.HandlerContract(nil), rt.contracts...),
		Findings:      findings,
		LedgerEntries: len(rt.ledger.Entries()),
	}
}
