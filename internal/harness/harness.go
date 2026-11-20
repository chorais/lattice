// Package harness implements the ECOS-F:2 provider-neutral conformance
// harness (ECOS-F:2:1). It drives the full generated fixture corpus against
// any store.Store implementation and measures provider equivalence per
// tranche ruling E2-R1:
//
//	for every fixture in the generated corpus, every implemented provider
//	shall produce the same verdict (admit/reject), the same error class
//	(ET-1 or ET-2) and the same rule identity as the generated validators
//	and as every other provider. Any divergence is a conformance breach,
//	not a provider characteristic.
//
// The harness is contract-driven: fixtures, expected verdicts and expected
// rule identities come exclusively from the generated artefacts (IF-4) —
// never from provider code. The provider is consumed through the store.Store
// surface only; the harness contains no provider-specific logic
// (ECOS-F:2:1 AC4). Providers are provisioned through an Opener seam so the
// certification framework is provider-parameterised, not
// filesystem-specific.
//
// Scratch roots passed to an Opener are certification scratch space only
// (IA-01 §12.1) — never authoritative record storage.
package harness

import (
	"fmt"
	"os"
	"path/filepath"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"

	"gopkg.in/yaml.v3"
)

// Opener provisions a provider store rooted at dir. Implementations must
// return a store whose behaviour is identical for identical documents,
// independent of storage location (IA-01 §2.1). The harness provisions a
// fresh scratch root per run.
type Opener func(root string) (store.Store, error)

// Corpus locates the generated fixture corpus.
type Corpus struct {
	// FixturesDir holds the generated fixture documents.
	FixturesDir string
	// IndexPath is the generated fixture index (index_gen.yaml).
	IndexPath string
}

// Outcome is the classified verdict of one surface (validator or provider)
// for one fixture.
type Outcome struct {
	// Verdict is "accepted"/"rejected" (validator) or "admitted"/"rejected"
	// (provider); empty when the surface was not reached.
	Verdict string
	// Class is the provider error class ("ET-1"/"ET-2") for rejections;
	// empty otherwise. Rule identity and error class are reported
	// separately so equivalence can compare both (E2-R1).
	Class string
	// Rule is the first contracted rule identity (E-*) for rejections.
	Rule string
}

// FixtureResult is the conformance verdict for one fixture across the
// validator and provider surfaces.
type FixtureResult struct {
	File         string  `yaml:"file"`
	Expected     string  `yaml:"expected"`
	ExpectedRule string  `yaml:"expected_rule,omitempty"`
	Validator    Outcome `yaml:"validator"`
	Provider     Outcome `yaml:"provider"`
	// ByteIdentical records that the admitted document round-trips
	// byte-for-byte through the provider (ECOS-F:1 byte-identity rule).
	// True is required for every admitted fixture; false is a failure.
	ByteIdentical bool   `yaml:"byte_identical"`
	Pass          bool   `yaml:"pass"`
	Detail        string `yaml:"detail,omitempty"`
}

// RunResult is the full-corpus conformance outcome for one provider.
type RunResult struct {
	// Provider is the registered provider name (e.g. "filesystem").
	Provider string          `yaml:"provider"`
	Results  []FixtureResult `yaml:"results"`
	Pass     bool            `yaml:"pass"`
	// Summary counts, for the dedicated results artefacts (IC-5).
	Total    int `yaml:"total"`
	Accepted int `yaml:"positive_accepted"`
	Rejected int `yaml:"negative_rejected"`
	Failed   int `yaml:"failed"`
}

// fixtureIndexEntry mirrors the generated index schema (index_gen.yaml).
// The index is generated (lattice-registergen) and is the sole source of
// expected verdicts and rule identities.
type fixtureIndexEntry struct {
	File         string `yaml:"file"`
	Expected     string `yaml:"expected"`
	ExpectedRule string `yaml:"expected_rule"`
}

const (
	expectedAccepted = "accepted"
	expectedRejected = "rejected"

	outcomeAccepted = "accepted"
	outcomeRejected = "rejected"
	outcomeAdmitted = "admitted"
)

// RunCorpus executes the full generated fixture corpus against one provider
// provisioned through open, under a fresh scratch root. A returned error
// means the harness could not execute (missing corpus, unreadable index);
// conformance verdicts — including failures — are carried in RunResult.
func RunCorpus(c Corpus, provider string, open Opener) (RunResult, error) {
	run := RunResult{Provider: provider}

	entries, err := loadIndex(c)
	if err != nil {
		return run, err
	}

	root, err := os.MkdirTemp("", "lattice-conformance-"+provider+"-")
	if err != nil {
		return run, fmt.Errorf("provision conformance scratch root: %w", err)
	}
	defer os.RemoveAll(root)

	st, err := open(root)
	if err != nil {
		return run, fmt.Errorf("open conformance provider %q: %w", provider, err)
	}

	for _, entry := range entries {
		result := runFixture(st, c, entry)
		run.Results = append(run.Results, result)
		run.Total++
		switch {
		case !result.Pass:
			run.Failed++
		case entry.Expected == expectedAccepted:
			run.Accepted++
		default:
			run.Rejected++
		}
	}

	run.Pass = run.Failed == 0
	return run, nil
}

// Agree reports whether two full-corpus runs are equivalent per E2-R1:
// identical per-fixture verdict, error class and rule identity. It is the
// comparison primitive for cross-provider certification (ECOS-F:2:4) and is
// exercised here against the filesystem baseline (ECOS-F:2:1 O-4).
func Agree(a, b RunResult) (bool, string) {
	if len(a.Results) != len(b.Results) {
		return false, fmt.Sprintf("corpus size differs: %s ran %d fixtures, %s ran %d", a.Provider, len(a.Results), b.Provider, len(b.Results))
	}
	for i, ra := range a.Results {
		rb := b.Results[i]
		if ra.File != rb.File {
			return false, fmt.Sprintf("corpus order differs at %d: %q vs %q", i, ra.File, rb.File)
		}
		if ra.Validator.Verdict != rb.Validator.Verdict || ra.Validator.Rule != rb.Validator.Rule {
			return false, fmt.Sprintf("%s: validator surface diverges: %s vs %s", ra.File, ra.Validator.Verdict+"/"+ra.Validator.Rule, rb.Validator.Verdict+"/"+rb.Validator.Rule)
		}
		if ra.Provider.Verdict != rb.Provider.Verdict {
			return false, fmt.Sprintf("%s: provider verdict diverges: %s=%s vs %s=%s", ra.File, a.Provider, ra.Provider.Verdict, b.Provider, rb.Provider.Verdict)
		}
		if ra.Provider.Class != rb.Provider.Class {
			return false, fmt.Sprintf("%s: provider error class diverges: %s=%q vs %s=%q", ra.File, a.Provider, ra.Provider.Class, b.Provider, rb.Provider.Class)
		}
		if ra.Provider.Rule != rb.Provider.Rule {
			return false, fmt.Sprintf("%s: provider rule identity diverges: %s=%q vs %s=%q", ra.File, a.Provider, ra.Provider.Rule, b.Provider, rb.Provider.Rule)
		}
	}
	return true, "verdict, error class and rule identity agree corpus-wide"
}

// loadIndex reads the generated fixture index.
func loadIndex(c Corpus) ([]fixtureIndexEntry, error) {
	data, err := os.ReadFile(c.IndexPath)
	if err != nil {
		return nil, fmt.Errorf("read fixture index: %w", err)
	}
	var entries []fixtureIndexEntry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("decode fixture index: %w", err)
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("fixture index %s is empty", c.IndexPath)
	}
	return entries, nil
}

// runFixture measures one fixture across the validator and provider surfaces
// and judges conformance against the generated index expectations.
func runFixture(s store.Store, c Corpus, entry fixtureIndexEntry) FixtureResult {
	result := FixtureResult{
		File:         entry.File,
		Expected:     entry.Expected,
		ExpectedRule: entry.ExpectedRule,
	}

	doc, err := os.ReadFile(filepath.Join(c.FixturesDir, entry.File))
	if err != nil {
		result.Detail = "read fixture: " + err.Error()
		return result
	}

	// Validator surface — the generated contract layer is the only
	// validation authority (ADR-0140 D-5 layer allocation).
	ok, violations := gen.ValidateLatticeDocument(doc)
	if ok {
		result.Validator.Verdict = outcomeAccepted
	} else {
		result.Validator.Verdict = outcomeRejected
		if len(violations) > 0 {
			result.Validator.Rule = violations[0].Rule
		}
	}

	// Conformance of the validator surface itself against the generated
	// index.
	switch entry.Expected {
	case expectedAccepted:
		if !ok {
			result.Detail = fmt.Sprintf("positive fixture rejected by validator: %v", violations)
			return result
		}
	case expectedRejected:
		if ok {
			result.Detail = "negative fixture accepted by validator; expected rejection by rule " + entry.ExpectedRule
			return result
		}
		if !violationsInclude(violations, entry.ExpectedRule) {
			result.Detail = fmt.Sprintf("expected rule %s, got %v", entry.ExpectedRule, violations)
			return result
		}
	default:
		result.Detail = "uncontracted expectation: " + entry.Expected
		return result
	}

	// Provider surface — verdict, error class and rule identity must agree
	// with the validator (E2-R1). The provider is consumed through
	// store.Store only.
	ref, perr := s.Persist(doc)
	if entry.Expected == expectedAccepted {
		if perr != nil {
			result.Provider = providerOutcome(perr, outcomeRejected)
			result.Detail = "provider rejected conformant fixture: " + perr.Error()
			return result
		}
		result.Provider.Verdict = outcomeAdmitted
		back, rerr := s.Retrieve(ref)
		if rerr != nil {
			result.Detail = "provider retrieval failed: " + rerr.Error()
			return result
		}
		result.ByteIdentical = string(back) == string(doc)
		if !result.ByteIdentical {
			result.Detail = "provider round trip is not byte-identical"
			return result
		}
	} else {
		if perr == nil {
			result.Provider.Verdict = outcomeAdmitted
			result.Detail = "provider admitted non-conformant fixture (validator rejected it)"
			return result
		}
		result.Provider = providerOutcome(perr, outcomeRejected)
		if !store.IsET1(perr) {
			result.Detail = "provider rejection is not ET-1 (fail closed): " + perr.Error()
			return result
		}
		if result.Provider.Rule != result.Validator.Rule {
			result.Detail = fmt.Sprintf("provider rule %q disagrees with validator rule %q", result.Provider.Rule, result.Validator.Rule)
			return result
		}
	}

	result.Pass = true
	return result
}

// providerOutcome extracts the classified outcome from a provider error.
func providerOutcome(err error, verdict string) Outcome {
	return Outcome{
		Verdict: verdict,
		Class:   errorClass(err),
		Rule:    store.ViolationRule(err),
	}
}

func errorClass(err error) string {
	switch {
	case store.IsET1(err):
		return string(store.ClassET1Structural)
	case store.IsET2(err):
		return string(store.ClassET2Degradation)
	default:
		return ""
	}
}

func violationsInclude(violations []gen.ValidationViolation, rule string) bool {
	for _, v := range violations {
		if v.Rule == rule {
			return true
		}
	}
	return false
}

