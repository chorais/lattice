// ECOS-F:7:4 corpus conformance gate (S-1/S-3/S-4): the hand-authored,
// register-pinned assessment request corpus at tests/fixtures/assessment is
// executed through the real B-11 executor as a conformance gate over fresh
// certified providers. Expectations are declared data (never executable
// logic — RE-3 posture): ET class, E-rule identity, denial posture and
// reason, trust/visibility contexts, per-class signal tallies, proposal
// tallies and types, and the read-only persistence posture (assessment
// persists nothing, so every execution leaves every realised class
// population unchanged — strict zero-delta, Assessment Never Grants). Every
// fixture re-executes byte-identically (determinism) and byte-identically
// across SQLite and PostgreSQL (provider conformance).
//
// Estate discipline: the corpus is a hand-authored estate, deliberately
// outside tests/fixtures/generated/ (that tree is registergen/behaviourgen
// generated contract artefact territory, WP-04/GE-1). Seeds are pinned to
// Register Revision 13: a register advance is a corpus re-derivation event.
package assessment

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/store/sqlite"

	_ "github.com/jackc/pgx/v5/stdlib"
	"gopkg.in/yaml.v3"
)

const (
	corpusDir     = "../../tests/fixtures/assessment"
	corpusPrefix  = "ass-"
	corpusIndexNm = "index.yaml"
)

// corpusSignal is the declared per-class signal tally of one fixture.
type corpusSignal struct {
	Class      string `yaml:"class"`
	Enumerated int    `yaml:"enumerated"`
	Matched    int    `yaml:"matched"`
}

// corpusExpect carries the declared expectations of one fixture. Pointer
// fields are optional: only declared expectations are asserted.
type corpusExpect struct {
	ET          *string `yaml:"et"`
	Rule        *string `yaml:"rule"`
	OutcomeKind *string `yaml:"outcome_kind"`
	Denial      *bool   `yaml:"denial"`
	// DenialReason is the verbatim content-free denial sentence the outcome
	// carries; declared as data, compared exactly.
	DenialReason *string `yaml:"denial_reason"`

	TrustConsumed  *bool   `yaml:"trust_consumed"`
	TrustMatched   *int    `yaml:"trust_matched"`
	TrustResolved  *string `yaml:"trust_resolved"`
	TrustAmbiguous *bool   `yaml:"trust_ambiguous"`

	VisibilityGated  *bool `yaml:"visibility_gated"`
	VisibilityDenied *bool `yaml:"visibility_denied"`

	Signals       []corpusSignal `yaml:"signals"`
	Proposals     *int           `yaml:"proposals"`
	ProposalTypes []string       `yaml:"proposal_types"`

	GovernanceProposals *int  `yaml:"governance_proposals"`
	DigestPresent       *bool `yaml:"digest_present"`
	RecordPersisted     *bool `yaml:"record_persisted"`
}

// corpusFixture is the decodable form of one corpus fixture document.
type corpusFixture struct {
	Fixture struct {
		ID      string   `yaml:"id"`
		Kind    string   `yaml:"kind"`
		Surface string   `yaml:"surface"`
		IA04    []string `yaml:"ia04"`
		Note    string   `yaml:"note"`
	} `yaml:"fixture"`
	Seed       []string     `yaml:"seed"`
	RawRequest *string      `yaml:"raw_request"`
	Request    yaml.Node    `yaml:"request"`
	Expect     corpusExpect `yaml:"expect"`
}

// corpusIndex is the estate index: the authoritative fixture list.
type corpusIndex struct {
	Estate struct {
		Tranche        string `yaml:"tranche"`
		WorkUnit       string `yaml:"work_unit"`
		Corpus         string `yaml:"corpus"`
		PinnedRegister int    `yaml:"pinned_register"`
		Note           string `yaml:"note"`
	} `yaml:"estate"`
	Fixtures []string `yaml:"fixtures"`
}

func loadCorpusIndex(t *testing.T) corpusIndex {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(corpusDir, corpusIndexNm))
	if err != nil {
		t.Fatalf("read corpus index: %v", err)
	}
	var idx corpusIndex
	if err := yaml.Unmarshal(raw, &idx); err != nil {
		t.Fatalf("decode corpus index: %v", err)
	}
	if idx.Estate.Tranche != "ECOS-F:7" || idx.Estate.WorkUnit != "ECOS-F:7:4" {
		t.Fatalf("corpus index provenance mismatch: %+v", idx.Estate)
	}
	if idx.Estate.Corpus != "assessment" {
		t.Fatalf("corpus index names the wrong corpus: %+v", idx.Estate)
	}
	if idx.Estate.PinnedRegister != 14 {
		t.Fatalf("corpus index is not pinned to Register Revision 14: %+v", idx.Estate)
	}
	if len(idx.Fixtures) == 0 {
		t.Fatalf("corpus index lists no fixtures")
	}
	return idx
}

func loadCorpusFixture(t *testing.T, file string) corpusFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(corpusDir, file))
	if err != nil {
		t.Fatalf("read corpus fixture %s: %v", file, err)
	}
	var cf corpusFixture
	if err := yaml.Unmarshal(raw, &cf); err != nil {
		t.Fatalf("decode corpus fixture %s: %v", file, err)
	}
	if cf.Fixture.ID == "" || cf.Fixture.Surface == "" {
		t.Fatalf("corpus fixture %s lacks identity or surface", file)
	}
	if cf.Fixture.ID != strings.TrimSuffix(file, ".yaml") {
		t.Fatalf("corpus fixture %s identity %q does not match its filename", file, cf.Fixture.ID)
	}
	return cf
}

// TestAssessmentCorpusEstateIntegrity: the estate is orphan-free and
// internally consistent — every ass-*.yaml fixture is indexed, every index
// entry exists, every declared seed (generated or estate-owned) resolves,
// and every estate-owned seed is referenced by at least one fixture.
func TestAssessmentCorpusEstateIntegrity(t *testing.T) {
	idx := loadCorpusIndex(t)

	listed := map[string]bool{}
	for _, f := range idx.Fixtures {
		if !strings.HasPrefix(f, corpusPrefix) || !strings.HasSuffix(f, ".yaml") {
			t.Fatalf("index entry %s is not a %s*.yaml fixture", f, corpusPrefix)
		}
		if _, err := os.Stat(filepath.Join(corpusDir, f)); err != nil {
			t.Fatalf("index lists missing fixture %s: %v", f, err)
		}
		listed[f] = true
	}

	files := map[string]bool{}
	err := filepath.WalkDir(corpusDir, func(path string, d os.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(corpusDir, path)
		if rerr != nil {
			return rerr
		}
		if rel == corpusIndexNm {
			return nil
		}
		files[rel] = true
		return nil
	})
	if err != nil {
		t.Fatalf("walk corpus estate: %v", err)
	}

	seeded := map[string]bool{}
	for _, f := range idx.Fixtures {
		cf := loadCorpusFixture(t, f)
		for _, s := range cf.Seed {
			seeded[s] = true
			if strings.HasPrefix(s, "seeds/") {
				if _, serr := os.Stat(filepath.Join(corpusDir, s)); serr != nil {
					t.Fatalf("fixture %s declares missing estate seed %s: %v", f, s, serr)
				}
			} else {
				if _, serr := os.Stat(filepath.Join(fixturesDir, s)); serr != nil {
					t.Fatalf("fixture %s declares missing generated seed %s: %v", f, s, serr)
				}
			}
		}
		if cf.Fixture.ID != strings.TrimSuffix(f, ".yaml") {
			t.Fatalf("fixture %s identity does not match its filename", f)
		}
	}

	for rel := range files {
		if !strings.Contains(rel, string(filepath.Separator)) && strings.HasPrefix(rel, corpusPrefix) {
			if !listed[rel] {
				t.Fatalf("orphan fixture not indexed: %s", rel)
			}
		}
		if strings.HasPrefix(rel, "seeds/") && !seeded[rel] {
			t.Fatalf("orphan estate seed not referenced by any fixture: %s", rel)
		}
	}
}

// stripNodeComments clears yaml comment annotations so the rendered request
// payload carries fixture content only.
func stripNodeComments(n *yaml.Node) {
	n.HeadComment, n.LineComment, n.FootComment = "", "", ""
	for _, c := range n.Content {
		stripNodeComments(c)
	}
}

// corpusRequestPayload renders the declared request document: the raw
// payload when the fixture declares one (unparseable/empty/scalar negatives),
// otherwise the re-encoded request mapping with comments stripped.
func corpusRequestPayload(t *testing.T, cf corpusFixture) []byte {
	t.Helper()
	if cf.RawRequest != nil {
		return []byte(*cf.RawRequest)
	}
	node := cf.Request
	if node.Kind == 0 {
		t.Fatalf("fixture %s declares neither request nor raw_request", cf.Fixture.ID)
	}
	stripNodeComments(&node)
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&node); err != nil {
		t.Fatalf("fixture %s: render request: %v", cf.Fixture.ID, err)
	}
	if err := enc.Close(); err != nil {
		t.Fatalf("fixture %s: render request: %v", cf.Fixture.ID, err)
	}
	return buf.Bytes()
}

// readFileAt reads one document, failing the test on error.
func readFileAt(t *testing.T, path string) []byte {
	t.Helper()
	doc, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return doc
}

// seedCorpus persists the fixture's declared seed population: generated
// layer-1 positives (tests/fixtures/generated) and estate-owned crafted
// seeds (tests/fixtures/assessment/seeds). Persist is the layer-1 admission
// gate — an invalid seed fails closed here, never silently.
func seedCorpus(t *testing.T, st store.Store, cf corpusFixture) {
	t.Helper()
	for _, s := range cf.Seed {
		var doc []byte
		if strings.HasPrefix(s, "seeds/") {
			doc = readFileAt(t, filepath.Join(corpusDir, s))
		} else {
			doc = readFileAt(t, filepath.Join(fixturesDir, s))
		}
		if _, err := st.Persist(doc); err != nil {
			t.Fatalf("fixture %s: seed %s rejected by layer-1 admission: %v", cf.Fixture.ID, s, err)
		}
	}
}

// executeCorpusCase runs one fixture on one fresh provider store and returns
// the outcome payload and execution error. The caller owns closing
// non-filesystem stores.
func executeCorpusCase(t *testing.T, e *Executor, cf corpusFixture, provider string) ([]byte, error) {
	t.Helper()
	st := openCorpusProvider(t, provider)
	defer func() {
		if closer, ok := st.(interface{ Close() error }); ok && provider != "filesystem" {
			_ = closer.Close()
		}
	}()
	seedCorpus(t, st, cf)
	return e.Execute(st, corpusRequestPayload(t, cf))
}

// corpusServerReachable reports maintenance PostgreSQL availability; the
// postgres subtest skips with a clear directive rather than failing
// (ECOS-F:2:3 AC29 posture; R-1 availability is separately verified by the
// restart chain).
func corpusServerReachable(t *testing.T, base string) bool {
	t.Helper()
	db, err := sql.Open("pgx", base)
	if err != nil {
		return false
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return db.PingContext(ctx) == nil
}

func openCorpusProvider(t *testing.T, name string) store.Store {
	t.Helper()
	switch name {
	case "filesystem":
		return newTestStore(t)
	case "sqlite":
		st, err := sqlite.Open(t.TempDir())
		if err != nil {
			t.Fatalf("open sqlite: %v", err)
		}
		t.Cleanup(func() { _ = st.Close() })
		return st
	case "postgres":
		base := postgres.BaseDSN()
		if !corpusServerReachable(t, base) {
			t.Skip("no maintenance PostgreSQL server reachable (start one, then rerun; ECOS-F:2:3 AC29)")
		}
		st, dbName, err := postgres.ProvisionEphemeral(base)
		if err != nil {
			t.Fatalf("provision ephemeral postgres certification database: %v", err)
		}
		t.Cleanup(func() {
			_ = st.Close()
			_ = postgres.DropDatabase(base, dbName)
		})
		return st
	default:
		t.Fatalf("unknown corpus provider %q", name)
		return nil
	}
}

// corpusErrorRule extracts the E-rule identity from a store contract error.
func corpusErrorRule(t *testing.T, err error) string {
	t.Helper()
	var se *store.Error
	if !errors.As(err, &se) {
		t.Fatalf("error is not a store contract error: %v", err)
	}
	return se.Rule
}

// assertAssessmentCorpusExpectations checks a fixture's declared expectations
// against the real execution outcome.
func assertAssessmentCorpusExpectations(t *testing.T, cf corpusFixture, payload []byte, err error) {
	t.Helper()
	want := cf.Expect
	etClass := "none"
	if want.ET != nil {
		etClass = *want.ET
	}
	switch etClass {
	case "none":
		if err != nil {
			t.Fatalf("fixture %s: unexpected execution error: %v", cf.Fixture.ID, err)
		}
		o := outcomeOf(t, payload)
		if want.OutcomeKind != nil && o.Kind != *want.OutcomeKind {
			t.Fatalf("fixture %s: outcome kind mismatch: want %s, got %s", cf.Fixture.ID, *want.OutcomeKind, o.Kind)
		}
		if want.Denial != nil {
			if o.Denial != *want.Denial {
				t.Fatalf("fixture %s: denial posture mismatch: want %v, got %v", cf.Fixture.ID, *want.Denial, o.Denial)
			}
			if *want.Denial {
				if o.DenialReason == "" {
					t.Fatalf("fixture %s: denial carries no content-free reason", cf.Fixture.ID)
				}
				if len(o.Proposals) != 0 {
					t.Fatalf("fixture %s: denial carried proposals: %+v", cf.Fixture.ID, o.Proposals)
				}
			}
		}
		if want.DenialReason != nil && o.DenialReason != *want.DenialReason {
			t.Fatalf("fixture %s: denial reason mismatch: want %q, got %q",
				cf.Fixture.ID, *want.DenialReason, o.DenialReason)
		}
		checkCorpusBool(t, cf, "trust_consumed", o.Trust.Consumed, want.TrustConsumed)
		checkCorpusInt(t, cf, "trust_matched", o.Trust.Matched, want.TrustMatched)
		checkCorpusString(t, cf, "trust_resolved", o.Trust.Resolved, want.TrustResolved)
		checkCorpusBool(t, cf, "trust_ambiguous", o.Trust.Ambiguous, want.TrustAmbiguous)
		checkCorpusBool(t, cf, "visibility_gated", o.Visible.Gated, want.VisibilityGated)
		checkCorpusBool(t, cf, "visibility_denied", o.Visible.Denied, want.VisibilityDenied)
		if want.Signals != nil {
			got := make([]string, 0, len(o.Signals))
			for _, s := range o.Signals {
				got = append(got, s.Class+"="+strconv.Itoa(s.Enumerated)+"/"+strconv.Itoa(s.Matched))
			}
			wantS := make([]string, 0, len(want.Signals))
			for _, s := range want.Signals {
				wantS = append(wantS, s.Class+"="+strconv.Itoa(s.Enumerated)+"/"+strconv.Itoa(s.Matched))
			}
			if strings.Join(got, "|") != strings.Join(wantS, "|") {
				t.Fatalf("fixture %s: signals mismatch: want [%s], got [%s]",
					cf.Fixture.ID, strings.Join(wantS, "|"), strings.Join(got, "|"))
			}
		}
		checkCorpusInt(t, cf, "proposals", len(o.Proposals), want.Proposals)
		if want.ProposalTypes != nil {
			got := make([]string, 0, len(o.Proposals))
			for _, p := range o.Proposals {
				got = append(got, p.Type)
			}
			if strings.Join(got, "|") != strings.Join(want.ProposalTypes, "|") {
				t.Fatalf("fixture %s: proposal types mismatch: want [%s], got [%s]",
					cf.Fixture.ID, strings.Join(want.ProposalTypes, "|"), strings.Join(got, "|"))
			}
		}
		checkCorpusInt(t, cf, "governance_proposals", o.GovernanceProposals, want.GovernanceProposals)
		if want.DigestPresent != nil {
			present := o.AssessmentDigest != ""
			if present != *want.DigestPresent {
				t.Fatalf("fixture %s: assessment digest presence mismatch: want %v, got %v (%q)",
					cf.Fixture.ID, *want.DigestPresent, present, o.AssessmentDigest)
			}
		}
		// Assessment persists nothing under any input: a declared
		// record_persisted true is unlawful on this read-only surface.
		if want.RecordPersisted != nil && *want.RecordPersisted {
			t.Fatalf("fixture %s: record_persisted true is unlawful — assessment persists nothing", cf.Fixture.ID)
		}
	case "ET-1":
		if err == nil {
			t.Fatalf("fixture %s: malformed request accepted:\n%s", cf.Fixture.ID, payload)
		}
		if !store.IsET1(err) {
			t.Fatalf("fixture %s: rejection is not ET-1: %v", cf.Fixture.ID, err)
		}
		if want.Rule != nil {
			if got := corpusErrorRule(t, err); got != *want.Rule {
				t.Fatalf("fixture %s: rule identity mismatch: want %s, got %s (%v)",
					cf.Fixture.ID, *want.Rule, got, err)
			}
		}
	default:
		t.Fatalf("fixture %s: unsupported expectation et %q", cf.Fixture.ID, etClass)
	}
}

func checkCorpusInt(t *testing.T, cf corpusFixture, name string, got int, want *int) {
	t.Helper()
	if want != nil && got != *want {
		t.Fatalf("fixture %s: %s mismatch: want %d, got %d", cf.Fixture.ID, name, *want, got)
	}
}

func checkCorpusBool(t *testing.T, cf corpusFixture, name string, got bool, want *bool) {
	t.Helper()
	if want != nil && got != *want {
		t.Fatalf("fixture %s: %s mismatch: want %v, got %v", cf.Fixture.ID, name, *want, got)
	}
}

func checkCorpusString(t *testing.T, cf corpusFixture, name string, got string, want *string) {
	t.Helper()
	if want != nil && got != *want {
		t.Fatalf("fixture %s: %s mismatch: want %q, got %q", cf.Fixture.ID, name, *want, got)
	}
}

// TestAssessmentCorpusConformance executes every corpus fixture through the
// real B-11 executor on a fresh filesystem provider, asserts the declared
// expectations and re-executes on a second fresh provider for byte
// determinism. It also asserts the read-only population invariant: every
// execution leaves every realised register class unchanged (strict
// zero-delta — Assessment Never Grants, ECOS-F:7:1 E-1/E-2/E-7).
func TestAssessmentCorpusConformance(t *testing.T) {
	idx := loadCorpusIndex(t)
	e := newExecutor(t)
	for _, file := range idx.Fixtures {
		t.Run(file, func(t *testing.T) {
			cf := loadCorpusFixture(t, file)

			// Read-only population invariant: the snapshot is taken on the
			// execution store itself, after seeding and before execution, so
			// seeding never pollutes the invariant.
			st := openCorpusProvider(t, "filesystem")
			seedCorpus(t, st, cf)
			before := enumerationCounts(t, st)
			payload, err := e.Execute(st, corpusRequestPayload(t, cf))
			after := enumerationCounts(t, st)
			assertAssessmentCorpusExpectations(t, cf, payload, err)
			for class, n := range before {
				if after[class] != n {
					t.Fatalf("fixture %s: class %s population changed: %d → %d (assessment persists nothing)",
						cf.Fixture.ID, class, n, after[class])
				}
			}

			// Determinism: a second fresh provider yields a byte-identical
			// outcome or an identical failure surface.
			payload2, err2 := executeCorpusCase(t, e, cf, "filesystem")
			if (err == nil) != (err2 == nil) {
				t.Fatalf("fixture %s: determinism divergence in failure posture: %v vs %v", cf.Fixture.ID, err, err2)
			}
			if err != nil {
				if err.Error() != err2.Error() {
					t.Fatalf("fixture %s: failure surface diverged: %q vs %q", cf.Fixture.ID, err.Error(), err2.Error())
				}
			} else if !bytes.Equal(payload, payload2) {
				t.Fatalf("fixture %s: outcome payload diverged across identical executions:\nfirst:\n%s\nsecond:\n%s",
					cf.Fixture.ID, payload, payload2)
			}
		})
	}
}

// TestAssessmentCorpusProviderConformance: every corpus fixture executes with
// byte-identical outcomes (success and denial) and identical error surfaces
// (ET-1) across the SQLite and PostgreSQL providers relative to the
// filesystem baseline — provider equivalence is corpus-wide, not sampled.
func TestAssessmentCorpusProviderConformance(t *testing.T) {
	idx := loadCorpusIndex(t)
	e := newExecutor(t)

	type result struct {
		payload []byte
		err     error
	}
	runAll := func(provider string) map[string]result {
		got := map[string]result{}
		for _, file := range idx.Fixtures {
			cf := loadCorpusFixture(t, file)
			payload, err := executeCorpusCase(t, e, cf, provider)
			got[file] = result{payload: payload, err: err}
		}
		return got
	}

	reference := runAll("filesystem")
	for _, provider := range []string{"sqlite", "postgres"} {
		t.Run(provider, func(t *testing.T) {
			got := runAll(provider)
			for file, ref := range reference {
				g := got[file]
				if (ref.err == nil) != (g.err == nil) {
					t.Fatalf("%s: failure posture differs from the filesystem provider on %s: %v vs %v",
						provider, file, ref.err, g.err)
				}
				if ref.err != nil {
					if ref.err.Error() != g.err.Error() {
						t.Fatalf("%s: error surface differs from the filesystem provider on %s: %q vs %q",
							provider, file, ref.err.Error(), g.err.Error())
					}
					continue
				}
				if !bytes.Equal(ref.payload, g.payload) {
					t.Fatalf("%s: outcome payload differs from the filesystem provider on %s:\nfilesystem:\n%s\n%s:\n%s",
						provider, file, ref.payload, provider, g.payload)
				}
			}
		})
	}
}
