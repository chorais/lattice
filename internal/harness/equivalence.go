package harness

import "fmt"

// EquivalenceReport captures a cross-provider equivalence comparison per
// tranche ruling E2-R1 (ECOS-F:2:2 deliverable D-4; the comparison primitive
// for ECOS-F:2:4 cross-provider certification). The baseline is the
// certified filesystem provider; the comparison provider must agree with it
// corpus-wide on verdict, error class and rule identity — any divergence is
// a conformance defect, never a provider characteristic.
type EquivalenceReport struct {
	// Baseline is the certified baseline provider name (ECOS-F:1
	// filesystem).
	Baseline string `yaml:"baseline"`
	// Comparison is the provider being measured against the baseline.
	Comparison string `yaml:"comparison"`
	// Agree reports whether the two runs are equivalent per E2-R1.
	Agree bool `yaml:"agree"`
	// Detail carries the agreement verdict or the first divergence found.
	Detail string `yaml:"detail"`
	// BaselineRun and ComparisonRun are the full corpus runs compared.
	BaselineRun   RunResult `yaml:"baseline_run"`
	ComparisonRun RunResult `yaml:"comparison_run"`
}

// Compare executes an E2-R1 comparison between two full-corpus runs. The
// runs must already have been produced by RunCorpus against the same
// generated fixture corpus.
func Compare(baseline, comparison RunResult) EquivalenceReport {
	agree, detail := Agree(baseline, comparison)
	return EquivalenceReport{
		Baseline:      baseline.Provider,
		Comparison:    comparison.Provider,
		Agree:         agree,
		Detail:        detail,
		BaselineRun:   baseline,
		ComparisonRun: comparison,
	}
}

// Pass reports whether the comparison succeeded and both runs passed their
// corpus conformance.
func (r EquivalenceReport) Pass() bool {
	return r.Agree && r.BaselineRun.Pass && r.ComparisonRun.Pass
}

func (r EquivalenceReport) String() string {
	verdict := "FAIL"
	if r.Pass() {
		verdict = "PASS"
	}
	return fmt.Sprintf("EQUIVALENCE %s vs %s: %s — %s", r.Baseline, r.Comparison, verdict, r.Detail)
}

// CrossProviderReport captures a multi-baseline equivalence comparison: a
// subject provider measured against every certified baseline provider over
// the same corpus (ECOS-F:2:3 deliverable D-4; the comparison primitive for
// ECOS-F:2:4 cross-provider certification). Each entry is an ordinary E2-R1
// EquivalenceReport; the subject must agree with every certified baseline.
type CrossProviderReport struct {
	// Subject is the provider being measured.
	Subject string `yaml:"subject"`
	// Comparisons holds one EquivalenceReport per certified baseline.
	Comparisons []EquivalenceReport `yaml:"comparisons"`
}

// Pass reports whether every baseline comparison succeeded.
func (r CrossProviderReport) Pass() bool {
	for _, c := range r.Comparisons {
		if !c.Pass() {
			return false
		}
	}
	return len(r.Comparisons) > 0
}

func (r CrossProviderReport) String() string {
	verdict := "FAIL"
	if r.Pass() {
		verdict = "PASS"
	}
	s := fmt.Sprintf("CROSS-PROVIDER EQUIVALENCE %s vs %d baseline(s): %s", r.Subject, len(r.Comparisons), verdict)
	for _, c := range r.Comparisons {
		s += "\n  " + c.String()
	}
	return s
}
