// Package certify implements the WP-07 contract-validation harness: the
// first formal, mechanical contract-conformance capability for Lattice
// (TA-06 D-5..D-7).
//
// The harness executes one certification matrix against the repository
// corpus — Canonical Contract Register, generated fixture index, generated
// fixtures, generated validator, filesystem provider and assertion path —
// and reports, per surface, whether conformance holds and whether breaches
// are detected:
//
//	register linkage    the corpus is the Register's corpus: the fixture
//	                    register revision and contract class resolve against
//	                    the Register itself
//	index certification the generated index is complete and well-formed:
//	                    every entry exists, no orphan fixtures, expectations
//	                    and rules are contracted
//	validator           generated validator accepts every positive fixture
//	                    and rejects every negative fixture by its contracted
//	                    rule
//	provider            the filesystem provider admits every positive
//	                    fixture and rejects every negative fixture with the
//	                    same rule the validator reports (one validation
//	                    authority, consistent verdicts)
//	path                the assertion path admits, retrieves and supersedes
//	                    with contract preservation of every produced document
//	regeneration        the regeneration gate holds: regenerated artefacts
//	                    diff empty against the repository (WP-07 A-6)
//	error taxonomy      ET-1 fail closed and ET-2 explicit degradation are
//	                    distinguishable and cannot be confused (WP-07 A-5)
//	drift               no implementation artefact carries information
//	                    absent from the Register (WP-07 A-9)
//
// The harness consumes generated artefacts exclusively (WP-04 Negative
// Fixture Principle): it never hand-authors contract assets, and its
// negative-control test data exists only in harness tests, never in the
// contract corpus. Breach detection is itself certified: the harness tests
// feed doctored documents and orphan fixtures and require the report to fail.
package certify

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"github.com/chorais/lattice/internal/assertion"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

// Config locates the certification corpus.
type Config struct {
	// RegisterPath is the Canonical Contract Register (contracts/register.yaml).
	RegisterPath string
	// FamiliesDir holds the register family files (contracts/families).
	FamiliesDir string
	// FixturesDir holds the generated fixture corpus (tests/fixtures/generated).
	FixturesDir string
	// IndexPath is the generated fixture index (index_gen.yaml).
	IndexPath string
	// StoreRoot is a scratch directory for the certification stores. It is
	// certification scratch space only — never authoritative record storage.
	// When empty, Run creates a temporary directory and removes it afterwards.
	StoreRoot string
	// ProviderOpen provisions the certification provider (ECOS-F:2:1 O-3,
	// AC7). The certification framework is provider-parameterised: when nil,
	// the filesystem provider is used, which remains the ECOS-F:1 certified
	// baseline. All providers must satisfy the same generated contract
	// layer with no provider-specific interpretation (E2-R1).
	ProviderOpen func(root string) (store.Store, error)
}

// openFilesystem adapts fs.Open — which returns the concrete provider —
// to the provider seam. The filesystem provider remains the ECOS-F:1
// certified baseline (ECOS-F:2:1 O-3).
func openFilesystem(root string) (store.Store, error) {
	p, err := fs.Open(root)
	if err != nil {
		return nil, err
	}
	return p, nil
}

// DefaultConfig builds the repository-corpus configuration.
func DefaultConfig(repoRoot string) Config {
	return Config{
		RegisterPath: filepath.Join(repoRoot, "contracts", "register.yaml"),
		FamiliesDir:  filepath.Join(repoRoot, "contracts", "families"),
		FixturesDir:  filepath.Join(repoRoot, "tests", "fixtures", "generated"),
		IndexPath:    filepath.Join(repoRoot, "tests", "fixtures", "generated", "index_gen.yaml"),
		// StoreRoot is intentionally empty: Run provisions a temporary scratch
		// store so certification never pollutes the repository.
		StoreRoot: "",
	}
}

// Check is a single certification surface verdict.
type Check struct {
	Pass   bool
	Detail string
}

// FixtureResult is the certification verdict for one fixture across the
// validator and provider surfaces.
type FixtureResult struct {
	File             string
	Expected         string
	ExpectedRule     string
	ValidatorOutcome string // "accepted" | "rejected"
	ValidatorRule    string // first contracted rule when rejected
	ProviderOutcome  string // "admitted" | "rejected" | ""
	ProviderRule     string
	Pass             bool
	Detail           string
}

// Report is the full certification matrix result.
type Report struct {
	RegisterRevision  int
	RegisterClasses   []string
	IndexEntries      int
	IndexCheck        Check
	Fixtures          []FixtureResult
	PathCertification Check
	RegisterLinkage   Check
	RegenerationCheck Check
	ErrorTaxonomy     Check
	DriftCheck        Check
	Pass              bool
}

// fixtureIndexEntry mirrors the generated index schema.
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

// Run executes the certification matrix. A returned error means the harness
// could not execute (missing corpus, unreadable register); certification
// verdicts — including failures — are carried in the Report.
func Run(cfg Config) (Report, error) {
	report := Report{}

	// --- Certification scratch store ----------------------------------------
	// Certification stores are non-authoritative scratch (IA-01 §12.1). When
	// no StoreRoot is configured, provision a temporary one and remove it.
	if cfg.StoreRoot == "" {
		tmp, err := os.MkdirTemp("", "lattice-certify-")
		if err != nil {
			return report, fmt.Errorf("provision certification scratch store: %w", err)
		}
		defer os.RemoveAll(tmp)
		cfg.StoreRoot = tmp
	}

	// Provider parameterisation (ECOS-F:2:1): the filesystem provider is the
	// certified baseline and the default certification provider.
	if cfg.ProviderOpen == nil {
		cfg.ProviderOpen = openFilesystem
	}

	// --- Register linkage data -------------------------------------------
	registerRevision, registerClasses, err := loadRegister(cfg)
	if err != nil {
		return report, err
	}
	report.RegisterRevision = registerRevision
	report.RegisterClasses = registerClasses

	// --- Fixture index ----------------------------------------------------
	entries, err := loadIndex(cfg)
	if err != nil {
		return report, err
	}
	report.IndexEntries = len(entries)
	report.IndexCheck = certifyIndex(cfg, entries)

	// --- Per-fixture matrix ------------------------------------------------
	for _, entry := range entries {
		result := certifyFixture(cfg, entry)
		report.Fixtures = append(report.Fixtures, result)
	}

	// --- Assertion path certification --------------------------------------
	report.PathCertification = certifyPath(cfg, registerRevision)

	// --- Register linkage ---------------------------------------------------
	report.RegisterLinkage = certifyRegisterLinkage(cfg, registerRevision, registerClasses)

	// --- Regeneration gate (WP-07 A-6) ---------------------------------------
	report.RegenerationCheck = certifyRegeneration()

	// --- Error taxonomy (WP-07 A-5) ------------------------------------------
	report.ErrorTaxonomy = certifyErrorTaxonomy(cfg)

	// --- Drift (WP-07 A-9) ---------------------------------------------------
	report.DriftCheck = certifyDrift(report.RegenerationCheck, report.IndexCheck, entries, report.Fixtures)

	// --- Overall ------------------------------------------------------------
	report.Pass = report.IndexCheck.Pass && report.PathCertification.Pass &&
		report.RegisterLinkage.Pass && report.RegenerationCheck.Pass &&
		report.ErrorTaxonomy.Pass && report.DriftCheck.Pass &&
		allFixturesPass(report.Fixtures)
	return report, nil
}

// certifyRegeneration executes the WP-02 §4 regeneration gate: regenerating
// every artefact from the Canonical Contract Register must diff empty against
// the repository (WP-07 A-6, AC15).
func certifyRegeneration() Check {
	if err := registergen.Verify(); err != nil {
		return Check{Pass: false, Detail: "regeneration gate: " + err.Error()}
	}
	return Check{Pass: true, Detail: "regenerated artefacts diff empty against the repository"}
}

// certifyErrorTaxonomy certifies the ET-1 / ET-2 discipline on the provider
// surface (WP-07 A-5, AC13..AC14, WP-05-AC9..AC10): fail-closed structural
// errors and explicit degradation outcomes must remain type-distinguishable
// and never success-shaped. Probes run in their own scratch store.
func certifyErrorTaxonomy(cfg Config) Check {
	provider, err := fs.Open(filepath.Join(cfg.StoreRoot, "taxonomy"))
	if err != nil {
		return Check{Pass: false, Detail: "open taxonomy probe provider: " + err.Error()}
	}

	doc, err := os.ReadFile(filepath.Join(cfg.FixturesDir, "assertion-positive-full.yaml"))
	if err != nil {
		return Check{Pass: false, Detail: "read positive fixture for taxonomy probes: " + err.Error()}
	}

	// Probe 1 — absent retrieve is ET-2, explicitly degraded, never ET-1,
	// never a success-shaped empty result (WP-05-AC10).
	absent := identitySubstitute(gen.Assertion{Id: ""}, 200).Id
	data, err := provider.Retrieve(store.RecordRef{Class: assertion.ClassAssertion, ID: absent})
	if err == nil {
		return Check{Pass: false, Detail: "absent retrieve returned success"}
	}
	if !store.IsET2(err) || store.IsET1(err) {
		return Check{Pass: false, Detail: "absent retrieve is not exclusively ET-2: " + err.Error()}
	}
	if data != nil {
		return Check{Pass: false, Detail: "absent retrieve returned a payload alongside degradation"}
	}

	// Probe 2 — non-conformant persist fails closed as ET-1 (WP-05-AC6).
	// The non-conformant document is a doctored copy of a generated fixture,
	// held only in harness memory — never written to the contract corpus
	// (WP-04 Negative Fixture Principle).
	_, err = provider.Persist(doctorUnknownField(doc))
	if err == nil {
		return Check{Pass: false, Detail: "non-conformant document admitted"}
	}
	if !store.IsET1(err) || store.IsET2(err) {
		return Check{Pass: false, Detail: "non-conformant persist is not exclusively ET-1: " + err.Error()}
	}

	// Probe 3 — duplicate admission fails closed as ET-1: an existing record
	// is immutable (TA-06 AQ-3; WP-05 duplicate discipline).
	ref, err := provider.Persist(doc)
	if err != nil {
		return Check{Pass: false, Detail: "taxonomy admission of conformant fixture: " + err.Error()}
	}
	_, err = provider.Persist(doc)
	if err == nil {
		return Check{Pass: false, Detail: "duplicate admission returned success"}
	}
	if !store.IsET1(err) || store.IsET2(err) {
		return Check{Pass: false, Detail: "duplicate admission is not exclusively ET-1: " + err.Error()}
	}

	// Probe 4 — a stored record that no longer conforms is never returned:
	// retrieval validation fails closed as ET-1 (WP-05-AC5). The corruption
	// is applied to the scratch store copy only.
	stored, err := provider.Retrieve(ref)
	if err != nil {
		return Check{Pass: false, Detail: "taxonomy retrieval before corruption: " + err.Error()}
	}
	corrupt := doctorUnknownField(stored)
	target := filepath.Join(provider.Root(), "records", ref.Class, ref.ID+".yaml")
	if err := os.WriteFile(target, corrupt, 0o644); err != nil {
		return Check{Pass: false, Detail: "write corrupt probe record: " + err.Error()}
	}
	_, err = provider.Retrieve(ref)
	if err == nil {
		return Check{Pass: false, Detail: "corrupt stored record retrieved successfully"}
	}
	if !store.IsET1(err) || store.IsET2(err) {
		return Check{Pass: false, Detail: "corrupt stored record is not exclusively ET-1: " + err.Error()}
	}

	return Check{Pass: true, Detail: "ET-1 fail closed and ET-2 explicit degradation are type-distinguishable across absent, invalid, duplicate and corrupt probes"}
}

// certifyDrift certifies that no implementation artefact carries information
// absent from the Canonical Contract Register (WP-07 A-9, AC20): the
// regeneration gate holds, every provider verdict agrees with the validator
// verdict it derives from, and every index expectation is a contracted rule.
func certifyDrift(regeneration, index Check, entries []fixtureIndexEntry, fixtures []FixtureResult) Check {
	if !regeneration.Pass {
		return Check{Pass: false, Detail: "drift: regeneration gate does not hold — " + regeneration.Detail}
	}
	if !index.Pass {
		return Check{Pass: false, Detail: "drift: fixture index is not fully contracted — " + index.Detail}
	}
	for _, entry := range entries {
		if entry.Expected == expectedRejected && !isContractedRule(entry.ExpectedRule) {
			return Check{Pass: false, Detail: fmt.Sprintf("drift: index expectation %q is not a contracted rule", entry.ExpectedRule)}
		}
	}
	for _, f := range fixtures {
		if f.ProviderRule != f.ValidatorRule {
			return Check{Pass: false, Detail: fmt.Sprintf("drift: provider rule %q diverges from validator rule %q for %s", f.ProviderRule, f.ValidatorRule, f.File)}
		}
	}
	return Check{Pass: true, Detail: "no information outside the Register: regeneration empty, provider verdicts match validator verdicts, index rules contracted"}
}

// doctorUnknownField injects an unknown field into a generated fixture copy,
// producing a document that violates the closed-schema rule (ADR-0140 Y-5).
// It operates on in-memory bytes only; the contract corpus is never modified.
func doctorUnknownField(doc []byte) []byte {
	marker := []byte("\n  Statement:")
	injected := []byte("\n  Bogus Field: x\n  Statement:")
	return bytes.Replace(doc, marker, injected, 1)
}

func allFixturesPass(results []FixtureResult) bool {
	for _, r := range results {
		if !r.Pass {
			return false
		}
	}
	return len(results) > 0
}

// loadRegister reads the register revision and all class identifiers
// declared across the family files.
func loadRegister(cfg Config) (int, []string, error) {
	data, err := os.ReadFile(cfg.RegisterPath)
	if err != nil {
		return 0, nil, fmt.Errorf("read register: %w", err)
	}
	var reg struct {
		Register struct {
			Revision int `yaml:"revision"`
		} `yaml:"register"`
	}
	if err := yaml.Unmarshal(data, &reg); err != nil {
		return 0, nil, fmt.Errorf("parse register: %w", err)
	}

	entries, err := os.ReadDir(cfg.FamiliesDir)
	if err != nil {
		return 0, nil, fmt.Errorf("read families: %w", err)
	}
	classes := []string{}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		fdata, err := os.ReadFile(filepath.Join(cfg.FamiliesDir, e.Name()))
		if err != nil {
			return 0, nil, fmt.Errorf("read family %s: %w", e.Name(), err)
		}
		var family struct {
			Classes []struct {
				ID string `yaml:"id"`
			} `yaml:"classes"`
		}
		if err := yaml.Unmarshal(fdata, &family); err != nil {
			return 0, nil, fmt.Errorf("parse family %s: %w", e.Name(), err)
		}
		for _, c := range family.Classes {
			if c.ID != "" {
				classes = append(classes, c.ID)
			}
		}
	}
	sort.Strings(classes)
	return reg.Register.Revision, classes, nil
}

func loadIndex(cfg Config) ([]fixtureIndexEntry, error) {
	data, err := os.ReadFile(cfg.IndexPath)
	if err != nil {
		return nil, fmt.Errorf("read fixture index: %w", err)
	}
	var entries []fixtureIndexEntry
	if err := yaml.Unmarshal(data, &entries); err != nil {
		return nil, fmt.Errorf("parse fixture index: %w", err)
	}
	return entries, nil
}

// certifyIndex verifies the generated index is complete and well-formed:
// every entry exists on disk, no orphan fixture files, expectations and
// rules are contracted values.
func certifyIndex(cfg Config, entries []fixtureIndexEntry) Check {
	if len(entries) == 0 {
		return Check{Pass: false, Detail: "fixture index is empty"}
	}
	listed := map[string]bool{}
	for _, entry := range entries {
		if entry.File == "" {
			return Check{Pass: false, Detail: "index entry without file"}
		}
		listed[entry.File] = true
		if _, err := os.Stat(filepath.Join(cfg.FixturesDir, entry.File)); err != nil {
			return Check{Pass: false, Detail: "index entry missing on disk: " + entry.File}
		}
		switch entry.Expected {
		case expectedAccepted:
		case expectedRejected:
			if !isContractedRule(entry.ExpectedRule) {
				return Check{Pass: false, Detail: fmt.Sprintf("index entry %s expects uncontracted rule %q", entry.File, entry.ExpectedRule)}
			}
		default:
			return Check{Pass: false, Detail: fmt.Sprintf("index entry %s has uncontracted expectation %q", entry.File, entry.Expected)}
		}
	}
	// No orphan fixtures: every .yaml file in the corpus directory must be
	// listed (the corpus is generated; unlisted files are drift).
	dirEntries, err := os.ReadDir(cfg.FixturesDir)
	if err != nil {
		return Check{Pass: false, Detail: "read fixtures dir: " + err.Error()}
	}
	for _, e := range dirEntries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") || e.Name() == filepath.Base(cfg.IndexPath) {
			continue
		}
		if !listed[e.Name()] {
			return Check{Pass: false, Detail: "orphan fixture not in index: " + e.Name()}
		}
	}
	return Check{Pass: true, Detail: fmt.Sprintf("%d entries complete, no orphans", len(entries))}
}

// isContractedRule reports whether rule is part of the generated validator's
// contracted violation taxonomy.
func isContractedRule(rule string) bool {
	switch rule {
	case gen.RuleUnknownField, gen.RuleMissingRequired, gen.RuleCardinality,
		gen.RuleRefTyping, gen.RuleEnumMembership, gen.RuleMalformedValue,
		gen.RuleYAMLProfile, gen.RuleVersion, gen.RuleEnvelope:
		return true
	}
	return false
}

// certifyFixture certifies one fixture across the validator and provider
// surfaces: the provider must agree with the generated validator — one
// validation authority, consistent verdicts, contracted rules.
func certifyFixture(cfg Config, entry fixtureIndexEntry) FixtureResult {
	result := FixtureResult{
		File:         entry.File,
		Expected:     entry.Expected,
		ExpectedRule: entry.ExpectedRule,
	}
	doc, err := os.ReadFile(filepath.Join(cfg.FixturesDir, entry.File))
	if err != nil {
		result.Detail = "read fixture: " + err.Error()
		return result
	}

	// Validator surface.
	ok, violations := gen.ValidateLatticeDocument(doc)
	if ok {
		result.ValidatorOutcome = outcomeAccepted
	} else {
		result.ValidatorOutcome = outcomeRejected
		if len(violations) > 0 {
			result.ValidatorRule = violations[0].Rule
		}
	}

	switch entry.Expected {
	case expectedAccepted:
		if !ok {
			result.Detail = fmt.Sprintf("positive fixture rejected: %v", violations)
			return result
		}
	case expectedRejected:
		if ok {
			result.Detail = "negative fixture accepted; expected rejection by rule " + entry.ExpectedRule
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

	// Provider surface: verdicts must agree with the validator.
	provider, err := cfg.ProviderOpen(filepath.Join(cfg.StoreRoot, "provider"))
	if err != nil {
		result.Detail = "open certification provider: " + err.Error()
		return result
	}
	ref, perr := provider.Persist(doc)
	if entry.Expected == expectedAccepted {
		if perr != nil {
			result.ProviderOutcome = outcomeRejected
			result.ProviderRule = store.ViolationRule(perr)
			result.Detail = "provider rejected conformant fixture: " + perr.Error()
			return result
		}
		result.ProviderOutcome = outcomeAdmitted
		back, rerr := provider.Retrieve(ref)
		if rerr != nil {
			result.Detail = "provider retrieval failed: " + rerr.Error()
			return result
		}
		if string(back) != string(doc) {
			result.Detail = "provider round trip is not byte-identical"
			return result
		}
	} else {
		if perr == nil {
			result.ProviderOutcome = outcomeAdmitted
			result.Detail = "provider admitted non-conformant fixture (validator rejected it)"
			return result
		}
		result.ProviderOutcome = outcomeRejected
		result.ProviderRule = store.ViolationRule(perr)
		if !store.IsET1(perr) {
			result.Detail = "provider rejection is not ET-1: " + perr.Error()
			return result
		}
		if result.ProviderRule != result.ValidatorRule {
			result.Detail = fmt.Sprintf("provider rule %q disagrees with validator rule %q", result.ProviderRule, result.ValidatorRule)
			return result
		}
	}

	result.Pass = true
	return result
}

func violationsInclude(violations []gen.ValidationViolation, rule string) bool {
	for _, v := range violations {
		if v.Rule == rule {
			return true
		}
	}
	return false
}

// certifyPath certifies the assertion path surface against the generated
// corpus: admission, retrieval decode, supersession, and contract
// preservation of every produced document. Fixture identities are
// substituted with canonical ULIDs because the path enforces the IA-01 §2.2
// identity admission policy (TA-05 D-6 AQ-1, resolved TA-06); all other
// fixture content is untouched.
func certifyPath(cfg Config, registerRevision int) Check {
	if registerRevision <= 0 {
		return Check{Pass: false, Detail: "register revision not resolvable"}
	}
	doc, err := os.ReadFile(filepath.Join(cfg.FixturesDir, "assertion-positive-full.yaml"))
	if err != nil {
		return Check{Pass: false, Detail: "read positive fixture: " + err.Error()}
	}
	var env struct {
		Revision int           `yaml:"revision"`
		Type     string        `yaml:"type"`
		Object   gen.Assertion `yaml:"object"`
	}
	if err := yaml.Unmarshal(doc, &env); err != nil {
		return Check{Pass: false, Detail: "decode positive fixture: " + err.Error()}
	}
	if env.Type != assertion.ClassAssertion {
		return Check{Pass: false, Detail: "positive fixture is not an assertion: " + env.Type}
	}
	if env.Revision != registerRevision {
		return Check{Pass: false, Detail: fmt.Sprintf("fixture revision %d does not match register revision %d", env.Revision, registerRevision)}
	}

	provider, err := cfg.ProviderOpen(filepath.Join(cfg.StoreRoot, "path"))
	if err != nil {
		return Check{Pass: false, Detail: "open path certification provider: " + err.Error()}
	}
	path, err := assertion.New(provider, registerRevision)
	if err != nil {
		return Check{Pass: false, Detail: "new assertion path: " + err.Error()}
	}

	prior := identitySubstitute(env.Object, 1)
	if _, err := path.Persist(prior); err != nil {
		return Check{Pass: false, Detail: "path admission: " + err.Error()}
	}
	got, err := path.Retrieve(prior.Id)
	if err != nil {
		return Check{Pass: false, Detail: "path retrieval: " + err.Error()}
	}
	if !assertionsEqual(got, prior) {
		return Check{Pass: false, Detail: "path retrieval differs from admitted value"}
	}

	successor := identitySubstitute(env.Object, 100)
	successor.Supersedes = []gen.RecordReference{{TargetClass: assertion.ClassAssertion, Identifier: prior.Id}}
	if _, err := path.Supersede(prior.Id, successor); err != nil {
		return Check{Pass: false, Detail: "path supersession: " + err.Error()}
	}
	if _, err := path.Retrieve(successor.Id); err != nil {
		return Check{Pass: false, Detail: "path successor retrieval: " + err.Error()}
	}

	// Contract preservation: every document the path produced revalidates
	// against the generated contract layer.
	for _, ref := range []store.RecordRef{
		{Class: assertion.ClassAssertion, ID: prior.Id},
		{Class: assertion.ClassAssertion, ID: successor.Id},
	} {
		data, err := provider.Retrieve(ref)
		if err != nil {
			return Check{Pass: false, Detail: "path preservation retrieval: " + err.Error()}
		}
		if ok, violations := gen.ValidateLatticeDocument(data); !ok {
			return Check{Pass: false, Detail: fmt.Sprintf("path document %s failed preservation: %v", ref, violations)}
		}
	}
	return Check{Pass: true, Detail: "admission, retrieval, supersession and preservation certified"}
}

// certifyRegisterLinkage verifies the corpus resolves against the Canonical
// Contract Register itself: the fixture revision is the register revision
// and the fixture's contract class is declared in the Register.
func certifyRegisterLinkage(cfg Config, registerRevision int, registerClasses []string) Check {
	if registerRevision <= 0 {
		return Check{Pass: false, Detail: "register revision not resolvable"}
	}
	doc, err := os.ReadFile(filepath.Join(cfg.FixturesDir, "assertion-positive-full.yaml"))
	if err != nil {
		return Check{Pass: false, Detail: "read positive fixture: " + err.Error()}
	}
	var env struct {
		Revision int    `yaml:"revision"`
		Type     string `yaml:"type"`
	}
	if err := yaml.Unmarshal(doc, &env); err != nil {
		return Check{Pass: false, Detail: "decode positive fixture: " + err.Error()}
	}
	if env.Revision != registerRevision {
		return Check{Pass: false, Detail: fmt.Sprintf("fixture revision %d != register revision %d", env.Revision, registerRevision)}
	}
	declared := false
	for _, c := range registerClasses {
		if c == env.Type {
			declared = true
			break
		}
	}
	if !declared {
		return Check{Pass: false, Detail: fmt.Sprintf("fixture class %s is not declared in the Register", env.Type)}
	}
	return Check{Pass: true, Detail: fmt.Sprintf("revision %d, class %s declared in Register", registerRevision, env.Type)}
}

// ulidBase is the 24-char canonical ULID head used for deterministic
// certification identities (identity issuance remains out of scope,
// IA-01 §15).
const ulidBase = "01ARZ3NDEKTSV4RRFFQ69G5F"

const ulidAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

// identitySubstitute substitutes the assertion identity and every referenced
// identity with distinct canonical ULIDs, leaving all other fixture content
// untouched.
func identitySubstitute(a gen.Assertion, seed int) gen.Assertion {
	a.Id = ulidBase + string(ulidAlphabet[(seed/32)%32]) + string(ulidAlphabet[seed%32])
	sub := func(refs []gen.RecordReference) []gen.RecordReference {
		out := make([]gen.RecordReference, len(refs))
		for i, r := range refs {
			r.Identifier = ulidBase + string(ulidAlphabet[((seed+1+i)/32)%32]) + string(ulidAlphabet[(seed+1+i)%32])
			out[i] = r
		}
		return out
	}
	a.Evidence = sub(a.Evidence)
	a.DerivedFrom = sub(a.DerivedFrom)
	a.Supersedes = sub(a.Supersedes)
	a.Contradictions = sub(a.Contradictions)
	return a
}

// assertionsEqual compares assertion values (map-bearing contract type; not
// comparable with ==).
func assertionsEqual(a, b gen.Assertion) bool {
	return reflect.DeepEqual(a, b)
}
