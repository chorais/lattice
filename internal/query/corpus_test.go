// ECOS-F:6:4 corpus conformance gate (S-2/S-3/S-4, T-5..T-14, T-15..T-19):
// the hand-authored, register-pinned IA-04 query corpus at
// tests/fixtures/query is executed through the real B-9 executor as a
// conformance gate over fresh certified providers. Expectations are declared
// data (never executable logic — RE-3 posture): ET class, E-rule identity,
// outcome tallies, canonical class ordering, result identities, §15 shape
// posture, visibility/trust governance context and the results-key
// emission posture. Every success fixture re-executes byte-identically
// (determinism) and byte-identically across SQLite and PostgreSQL (provider
// conformance). Every execution leaves the knowledge-class population
// unchanged — the corpus gate enumerates the deduplicated classScheme
// values (real register class IDs) before and after every fixture,
// superseding the vacuous invariant observed in OBS-6:4-A.
//
// Estate discipline: the corpus is a hand-authored estate, deliberately
// outside tests/fixtures/generated/ (that tree is registergen/behaviourgen
// generated contract artefact territory, WP-04/GE-1). Seeds are pinned to
// Register Revision 11: a register advance is a corpus re-derivation event.
package query

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"sort"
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
	queryCorpusDir     = "../../tests/fixtures/query"
	queryCorpusPrefix  = "qry-"
	queryCorpusIndexNm = "index.yaml"
)

// queryCorpusExpect carries the declared expectations of one fixture.
// Pointer fields are optional: only declared expectations are asserted.
type queryCorpusExpect struct {
	ET                  *string  `yaml:"et"`
	Rule                *string  `yaml:"rule"`
	As                  *string  `yaml:"as"`
	Classes             []string `yaml:"classes"`
	Count               *int     `yaml:"count"`
	Enumerated          *int     `yaml:"enumerated"`
	GovernanceProposals *int     `yaml:"governance_proposals"`
	VisibilityEvaluated *int     `yaml:"visibility_evaluated"`
	VisibilityDenied    *int     `yaml:"visibility_denied"`
	TrustConsumed       *bool    `yaml:"trust_consumed"`
	TrustMatched        *int     `yaml:"trust_matched"`
	TrustEvaluations    *int     `yaml:"trust_evaluations"`
	ResultIDs           []string `yaml:"result_ids"`
	ResultsOmitted      *bool    `yaml:"results_omitted"`
}

// queryCorpusFixture is the decodable form of one corpus fixture document.
type queryCorpusFixture struct {
	Fixture struct {
		ID      string   `yaml:"id"`
		Kind    string   `yaml:"kind"`
		Surface string   `yaml:"surface"`
		IA04    []string `yaml:"ia04"`
		Note    string   `yaml:"note"`
	} `yaml:"fixture"`
	Seed       []string          `yaml:"seed"`
	RawRequest *string           `yaml:"raw_request"`
	Request    yaml.Node         `yaml:"request"`
	Expect     queryCorpusExpect `yaml:"expect"`
}

// queryCorpusIndex is the estate index: the authoritative fixture list.
type queryCorpusIndex struct {
	Estate struct {
		Tranche        string `yaml:"tranche"`
		WorkUnit       string `yaml:"work_unit"`
		Corpus         string `yaml:"corpus"`
		PinnedRegister int    `yaml:"pinned_register"`
		Note           string `yaml:"note"`
	} `yaml:"estate"`
	Fixtures []string `yaml:"fixtures"`
}

func loadQueryCorpusIndex(t *testing.T) queryCorpusIndex {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(queryCorpusDir, queryCorpusIndexNm))
	if err != nil {
		t.Fatalf("read corpus index: %v", err)
	}
	var idx queryCorpusIndex
	if err := yaml.Unmarshal(raw, &idx); err != nil {
		t.Fatalf("decode corpus index: %v", err)
	}
	if idx.Estate.Tranche != "ECOS-F:6" || idx.Estate.WorkUnit != "ECOS-F:6:4" {
		t.Fatalf("corpus index provenance mismatch: %+v", idx.Estate)
	}
	if idx.Estate.PinnedRegister != 11 {
		t.Fatalf("corpus index is not pinned to Register Revision 11: %+v", idx.Estate)
	}
	if len(idx.Fixtures) == 0 {
		t.Fatalf("corpus index lists no fixtures")
	}
	return idx
}

func loadQueryCorpusFixture(t *testing.T, file string) queryCorpusFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(queryCorpusDir, file))
	if err != nil {
		t.Fatalf("read corpus fixture %s: %v", file, err)
	}
	var cf queryCorpusFixture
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

// TestQueryCorpusEstateIntegrity: the estate is orphan-free and internally
// consistent — every qry-*.yaml fixture is indexed, every index entry
// exists, every declared seed (generated or estate-owned) resolves, and
// every estate-owned seed is referenced by at least one fixture.
func TestQueryCorpusEstateIntegrity(t *testing.T) {
	idx := loadQueryCorpusIndex(t)

	listed := map[string]bool{}
	for _, f := range idx.Fixtures {
		if !strings.HasPrefix(f, queryCorpusPrefix) || !strings.HasSuffix(f, ".yaml") {
			t.Fatalf("index entry %s is not a %s*.yaml fixture", f, queryCorpusPrefix)
		}
		if _, err := os.Stat(filepath.Join(queryCorpusDir, f)); err != nil {
			t.Fatalf("index lists missing fixture %s: %v", f, err)
		}
		listed[f] = true
	}

	files := map[string]bool{}
	err := filepath.WalkDir(queryCorpusDir, func(path string, d os.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(queryCorpusDir, path)
		if rerr != nil {
			return rerr
		}
		if rel == queryCorpusIndexNm {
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
		cf := loadQueryCorpusFixture(t, f)
		for _, s := range cf.Seed {
			seeded[s] = true
			if strings.HasPrefix(s, "seeds/") {
				if _, serr := os.Stat(filepath.Join(queryCorpusDir, s)); serr != nil {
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
		if !strings.Contains(rel, string(filepath.Separator)) && strings.HasPrefix(rel, queryCorpusPrefix) {
			if !listed[rel] {
				t.Fatalf("orphan fixture not indexed: %s", rel)
			}
		}
		if strings.HasPrefix(rel, "seeds/") && !seeded[rel] {
			t.Fatalf("orphan estate seed not referenced by any fixture: %s", rel)
		}
	}
}

// TestQueryCorpusIA04Coverage (S-3/T-9..T-11): every IA-04 §1–§18 clause
// carries at least one corpus fixture tag. Coverage is traceability, not a
// percentage (CD-6).
func TestQueryCorpusIA04Coverage(t *testing.T) {
	idx := loadQueryCorpusIndex(t)
	re := regexp.MustCompile(`§(\d+)`)
	covered := map[int]bool{}
	for _, f := range idx.Fixtures {
		cf := loadQueryCorpusFixture(t, f)
		for _, tag := range cf.Fixture.IA04 {
			if m := re.FindStringSubmatch(tag); m != nil {
				var n int
				if _, err := strconv.Atoi(m[1]); err != nil {
					t.Fatalf("fixture %s: malformed IA-04 tag %q", f, tag)
				}
				n, _ = strconv.Atoi(m[1])
				covered[n] = true
			}
		}
	}
	for clause := 1; clause <= 18; clause++ {
		if !covered[clause] {
			t.Fatalf("IA-04 §%d carries no corpus fixture coverage", clause)
		}
	}
}

// stripNodeComments clears yaml comment annotations so the rendered request
// payload carries fixture content only.
func stripQueryNodeComments(n *yaml.Node) {
	n.HeadComment, n.LineComment, n.FootComment = "", "", ""
	for _, c := range n.Content {
		stripQueryNodeComments(c)
	}
}

// queryCorpusRequestPayload renders the declared request document: the raw
// payload when the fixture declares one (unparseable/empty/scalar negatives),
// otherwise the re-encoded request mapping with comments stripped.
func queryCorpusRequestPayload(t *testing.T, cf queryCorpusFixture) []byte {
	t.Helper()
	if cf.RawRequest != nil {
		return []byte(*cf.RawRequest)
	}
	node := cf.Request
	if node.Kind == 0 {
		t.Fatalf("fixture %s declares neither request nor raw_request", cf.Fixture.ID)
	}
	stripQueryNodeComments(&node)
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

// seedQueryCorpus persists the fixture's declared seed population: generated
// layer-1 positives (tests/fixtures/generated) and estate-owned crafted
// seeds (tests/fixtures/query/seeds). Persist is the layer-1 admission
// gate — an invalid seed fails closed here, never silently.
func seedQueryCorpus(t *testing.T, st store.Store, cf queryCorpusFixture) {
	t.Helper()
	for _, s := range cf.Seed {
		var doc []byte
		if strings.HasPrefix(s, "seeds/") {
			doc = readFileAt(t, filepath.Join(queryCorpusDir, s))
		} else {
			doc = readFileAt(t, filepath.Join(fixturesDir, s))
		}
		if _, err := st.Persist(doc); err != nil {
			t.Fatalf("fixture %s: seed %s rejected by layer-1 admission: %v", cf.Fixture.ID, s, err)
		}
	}
}

// executeQueryCorpusCase runs one fixture on one fresh provider store and
// returns the outcome payload, execution error and the store. The caller
// owns closing non-filesystem stores.
func executeQueryCorpusCase(t *testing.T, e *Executor, cf queryCorpusFixture, provider string) ([]byte, error, store.Store) {
	t.Helper()
	st := openQueryCorpusProvider(t, provider)
	seedQueryCorpus(t, st, cf)
	payload, err := e.Execute(st, queryCorpusRequestPayload(t, cf))
	return payload, err, st
}

// queryCorpusServerReachable reports maintenance PostgreSQL availability;
// the postgres subtest skips with a clear directive rather than failing
// (ECOS-F:2:3 AC29 posture; R-1 availability is separately verified by the
// restart chain).
func queryCorpusServerReachable(t *testing.T, base string) bool {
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

func openQueryCorpusProvider(t *testing.T, name string) store.Store {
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
		if !queryCorpusServerReachable(t, base) {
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

// queryCorpusErrorRule extracts the E-rule identity from a store contract
// error.
func queryCorpusErrorRule(t *testing.T, err error) string {
	t.Helper()
	var se *store.Error
	if !errors.As(err, &se) {
		t.Fatalf("error is not a store contract error: %v", err)
	}
	return se.Rule
}

// queryCorpusActual renders a compact actual-outcome summary used in
// expectation failures, so corpus calibration is evidence-driven.
func queryCorpusActual(payload []byte, o outcomeDoc) string {
	return "count=" + strconv.Itoa(o.Count) +
		" enumerated=" + strconv.Itoa(o.Enumerated) +
		" visibility_evaluated=" + strconv.Itoa(o.Visibility.Evaluated) +
		" visibility_denied=" + strconv.Itoa(o.Visibility.Denied) +
		" trust_consumed=" + strconv.FormatBool(o.Trust.Consumed) +
		" trust_matched=" + strconv.Itoa(o.Trust.Matched) +
		" trust_evaluations=" + strconv.Itoa(o.Trust.Evaluations) +
		" governance_proposals=" + strconv.Itoa(o.GovernanceProposals) +
		" as=" + o.As +
		" classes=[" + strings.Join(o.Classes, "|") + "]" +
		" results=" + strconv.Itoa(len(o.Results)) +
		"\npayload:\n" + string(payload)
}

// assertQueryCorpusExpectations checks a fixture's declared expectations
// against the real execution outcome.
func assertQueryCorpusExpectations(t *testing.T, cf queryCorpusFixture, payload []byte, err error) {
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

		// Governance provenance: every outcome carries the doctrine
		// disciplines (B-7 evaluated at access; B-6 consumed at use).
		if o.Visibility.Discipline != visibilityDiscipline {
			t.Fatalf("fixture %s: visibility discipline missing: %+v", cf.Fixture.ID, o.Visibility)
		}
		if o.Trust.Discipline != trustDiscipline {
			t.Fatalf("fixture %s: trust discipline missing: %+v", cf.Fixture.ID, o.Trust)
		}

		if want.As != nil && o.As != *want.As {
			t.Fatalf("fixture %s: as mismatch: want %s, got %s (%s)",
				cf.Fixture.ID, *want.As, o.As, queryCorpusActual(payload, o))
		}
		checkQueryCorpusStrings(t, cf, "classes", o.Classes, want.Classes)
		checkQueryCorpusInt(t, cf, "count", o.Count, want.Count)
		checkQueryCorpusInt(t, cf, "enumerated", o.Enumerated, want.Enumerated)
		checkQueryCorpusInt(t, cf, "governance_proposals", o.GovernanceProposals, want.GovernanceProposals)
		checkQueryCorpusInt(t, cf, "visibility_evaluated", o.Visibility.Evaluated, want.VisibilityEvaluated)
		checkQueryCorpusInt(t, cf, "visibility_denied", o.Visibility.Denied, want.VisibilityDenied)
		if want.TrustConsumed != nil && o.Trust.Consumed != *want.TrustConsumed {
			t.Fatalf("fixture %s: trust_consumed mismatch: want %v, got %v (%s)",
				cf.Fixture.ID, *want.TrustConsumed, o.Trust.Consumed, queryCorpusActual(payload, o))
		}
		checkQueryCorpusInt(t, cf, "trust_matched", o.Trust.Matched, want.TrustMatched)
		checkQueryCorpusInt(t, cf, "trust_evaluations", o.Trust.Evaluations, want.TrustEvaluations)

		// Results-key emission posture (§15): count omits the results key
		// entirely; every other scope renders the key (empty as []).
		if want.ResultsOmitted != nil {
			contains := strings.Contains(string(payload), "results")
			if *want.ResultsOmitted && contains {
				t.Fatalf("fixture %s: results key emitted where omission declared:\n%s", cf.Fixture.ID, payload)
			}
			if !*want.ResultsOmitted && !contains {
				t.Fatalf("fixture %s: results key missing where emission declared:\n%s", cf.Fixture.ID, payload)
			}
		}
		if o.As != "count" && len(o.Results) != o.Count {
			t.Fatalf("fixture %s: results length %d does not match count %d (%s)",
				cf.Fixture.ID, len(o.Results), o.Count, queryCorpusActual(payload, o))
		}

		// Result identities: the ids shape carries scalar identity nodes.
		if want.ResultIDs != nil {
			var got []string
			for _, n := range o.Results {
				if n.Kind != yaml.ScalarNode {
					t.Fatalf("fixture %s: result node is not a scalar identity: %v", cf.Fixture.ID, n)
				}
				got = append(got, n.Value)
			}
			checkQueryCorpusStrings(t, cf, "result_ids", got, want.ResultIDs)
		}

	case "ET-1":
		if err == nil {
			t.Fatalf("fixture %s: malformed query accepted:\n%s", cf.Fixture.ID, payload)
		}
		if !store.IsET1(err) {
			t.Fatalf("fixture %s: rejection is not ET-1: %v", cf.Fixture.ID, err)
		}
		if want.Rule != nil {
			if got := queryCorpusErrorRule(t, err); got != *want.Rule {
				t.Fatalf("fixture %s: rule identity mismatch: want %s, got %s (%v)",
					cf.Fixture.ID, *want.Rule, got, err)
			}
		}
	default:
		t.Fatalf("fixture %s: unsupported expectation et %q", cf.Fixture.ID, etClass)
	}
}

func checkQueryCorpusInt(t *testing.T, cf queryCorpusFixture, name string, got int, want *int) {
	t.Helper()
	if want != nil && got != *want {
		t.Fatalf("fixture %s: %s mismatch: want %d, got %d", cf.Fixture.ID, name, *want, got)
	}
}

func checkQueryCorpusStrings(t *testing.T, cf queryCorpusFixture, name string, got, want []string) {
	t.Helper()
	if want == nil {
		return
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("fixture %s: %s mismatch: want [%s], got [%s]", cf.Fixture.ID, name, strings.Join(want, "|"), strings.Join(got, "|"))
	}
}

// queryCorpusClasses returns the deduplicated, canonically sorted FROM
// class IDs (classScheme values — real register class IDs, never scheme
// keys). The corpus population invariant enumerates exactly these.
func queryCorpusClasses(e *Executor) []string {
	seen := map[string]bool{}
	var out []string
	for _, id := range e.classScheme {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// queryCorpusPopulation enumerates the given register class IDs and returns
// their populations for the §11/§12 non-mutation posture.
func queryCorpusPopulation(t *testing.T, st store.Store, classes []string) map[string]int {
	t.Helper()
	pop := map[string]int{}
	for _, c := range classes {
		refs, err := st.Enumerate(c)
		if err != nil {
			t.Fatalf("enumerate %s: %v", c, err)
		}
		pop[c] = len(refs)
	}
	return pop
}

// TestQueryCorpusConformance executes every corpus fixture through the real
// B-9 executor on a fresh filesystem provider, asserts the declared
// expectations and re-executes on a second fresh provider for byte
// determinism. It also asserts the §11/§12 non-mutation posture over the
// full knowledge-class surface (classScheme values): query execution —
// including the trust stage — creates, mutates and deletes nothing.
func TestQueryCorpusConformance(t *testing.T) {
	idx := loadQueryCorpusIndex(t)
	e := newExecutor(t)
	classes := queryCorpusClasses(e)
	for _, file := range idx.Fixtures {
		t.Run(file, func(t *testing.T) {
			cf := loadQueryCorpusFixture(t, file)

			// Non-mutation posture (§11/§12): the knowledge-class population
			// is unchanged by execution — query persists nothing. The
			// snapshot is taken on the execution store itself, after seeding
			// and before execution, so seeding never pollutes the invariant.
			st := openQueryCorpusProvider(t, "filesystem")
			seedQueryCorpus(t, st, cf)
			before := queryCorpusPopulation(t, st, classes)
			payload, err := e.Execute(st, queryCorpusRequestPayload(t, cf))
			after := queryCorpusPopulation(t, st, classes)
			assertQueryCorpusExpectations(t, cf, payload, err)
			for class, n := range before {
				if after[class] != n {
					t.Fatalf("fixture %s: knowledge class %s population changed: %d → %d (§11/§12)",
						cf.Fixture.ID, class, n, after[class])
				}
			}

			// Determinism: a second fresh provider yields a byte-identical
			// outcome or an identical failure surface.
			payload2, err2, _ := executeQueryCorpusCase(t, e, cf, "filesystem")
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

// TestQueryCorpusProviderConformance: every corpus fixture executes with
// byte-identical outcomes (success) and identical error surfaces (ET-1)
// across the SQLite and PostgreSQL providers relative to the filesystem
// baseline — provider equivalence is corpus-wide, not sampled.
func TestQueryCorpusProviderConformance(t *testing.T) {
	idx := loadQueryCorpusIndex(t)
	e := newExecutor(t)

	type result struct {
		payload []byte
		err     error
	}
	runAll := func(provider string) map[string]result {
		got := map[string]result{}
		for _, file := range idx.Fixtures {
			cf := loadQueryCorpusFixture(t, file)
			payload, err, _ := executeQueryCorpusCase(t, e, cf, provider)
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
