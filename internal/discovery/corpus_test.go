// ECOS-F:6:4 corpus conformance gate (S-1/S-3/S-4, T-1..T-4, T-15..T-19): the
// hand-authored, register-pinned discovery request corpus at
// tests/fixtures/discovery is executed through the real B-8 executor as a
// conformance gate over fresh certified providers. Expectations are declared
// data (never executable logic — RE-3 posture): ET class, E-rule identity,
// outcome tallies, canonical result/scope ordering, denial posture and
// discovery-record persistence posture. Every success fixture re-executes
// byte-identically (determinism) and byte-identically across SQLite and
// PostgreSQL (provider conformance); every execution leaves the knowledge
// class population unchanged (B8-9 non-mutation — discovery adds only
// FD-DISCOVERY-RESULT-RECORDS records).
//
// Estate discipline: the corpus is a hand-authored estate, deliberately
// outside tests/fixtures/generated/ (that tree is registergen/behaviourgen
// generated contract artefact territory, WP-04/GE-1). Seeds are pinned to
// Register Revision 13: a register advance is a corpus re-derivation event.
package discovery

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
	corpusDir     = "../../tests/fixtures/discovery"
	corpusPrefix  = "dis-"
	corpusIndexNm = "index.yaml"
)

// corpusExpect carries the declared expectations of one fixture. Pointer
// fields are optional: only declared expectations are asserted.
type corpusExpect struct {
	ET               *string  `yaml:"et"`
	Rule             *string  `yaml:"rule"`
	Denial           *bool    `yaml:"denial"`
	Enumerated       *int     `yaml:"enumerated"`
	VisibilityDenied *int     `yaml:"visibility_denied"`
	Evaluated        *int     `yaml:"evaluated"`
	Results          *int     `yaml:"results"`
	ResultRefs       []string `yaml:"result_refs"`
	ScopeClasses     []string `yaml:"scope_classes"`
	RecordPersisted  *bool    `yaml:"record_persisted"`

	GovernanceProposals  *int `yaml:"governance_proposals"`
	SemanticViolations   *int `yaml:"semantic_violations"`
	SemanticObservations *int `yaml:"semantic_observations"`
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
	if idx.Estate.Tranche != "ECOS-F:6" || idx.Estate.WorkUnit != "ECOS-F:6:4" {
		t.Fatalf("corpus index provenance mismatch: %+v", idx.Estate)
	}
	if idx.Estate.PinnedRegister != 18 {
		t.Fatalf("corpus index is not pinned to Register Revision 17: %+v", idx.Estate)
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

// TestDiscoveryCorpusEstateIntegrity: the estate is orphan-free and
// internally consistent — every dis-*.yaml fixture is indexed, every index
// entry exists, every declared seed (generated or estate-owned) resolves,
// and every estate-owned seed is referenced by at least one fixture.
func TestDiscoveryCorpusEstateIntegrity(t *testing.T) {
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

// seedCorpus persists the fixture's declared seed population: generated
// layer-1 positives (tests/fixtures/generated) and estate-owned crafted
// seeds (tests/fixtures/discovery/seeds). Persist is the layer-1 admission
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
// the outcome payload, execution error and the store (for persistence-posture
// assertions). The caller owns closing non-filesystem stores.
func executeCorpusCase(t *testing.T, e *Executor, cf corpusFixture, provider string) ([]byte, error, store.Store) {
	t.Helper()
	st := openCorpusProvider(t, provider)
	seedCorpus(t, st, cf)
	payload, err := e.Execute(st, corpusRequestPayload(t, cf))
	return payload, err, st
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

// corpusActual renders a compact actual-outcome summary used in expectation
// failures, so corpus calibration is evidence-driven.
func corpusActual(o Outcome) string {
	return "enumerated=" + strconv.Itoa(o.Enumerated) +
		" visibility_denied=" + strconv.Itoa(o.VisibilityDenied) +
		" evaluated=" + strconv.Itoa(o.Evaluated) +
		" results=" + strconv.Itoa(o.Results) +
		" result_refs=[" + strings.Join(o.ResultRefs, "|") + "]" +
		" scope_classes=[" + strings.Join(o.ScopeClasses, "|") + "]" +
		" governance_proposals=" + strconv.Itoa(o.GovernanceProposals) +
		" semantic_violations=" + strconv.Itoa(o.SemanticViolations) +
		" semantic_observations=" + strconv.Itoa(o.SemanticObservations) +
		" denial=" + strconv.FormatBool(o.Denial)
}

// assertDiscoveryCorpusExpectations checks a fixture's declared expectations
// against the real execution outcome.
func assertDiscoveryCorpusExpectations(t *testing.T, cf corpusFixture, st store.Store, payload []byte, err error) {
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
		if !o.RoundTripVerified {
			t.Fatalf("fixture %s: outcome lacks round-trip verification: %+v", cf.Fixture.ID, o)
		}
		if want.Denial != nil {
			if o.Denial != *want.Denial {
				t.Fatalf("fixture %s: denial posture mismatch: want %v, got %v (%s)",
					cf.Fixture.ID, *want.Denial, o.Denial, corpusActual(o))
			}
			if *want.Denial {
				if o.DenialReason == "" {
					t.Fatalf("fixture %s: denial carries no content-free reason", cf.Fixture.ID)
				}
				if len(o.ResultRefs) != 0 {
					t.Fatalf("fixture %s: denial carried results: %v", cf.Fixture.ID, o.ResultRefs)
				}
			}
		}
		checkCorpusInt(t, cf, "enumerated", o.Enumerated, want.Enumerated)
		checkCorpusInt(t, cf, "visibility_denied", o.VisibilityDenied, want.VisibilityDenied)
		checkCorpusInt(t, cf, "evaluated", o.Evaluated, want.Evaluated)
		checkCorpusInt(t, cf, "results", o.Results, want.Results)
		checkCorpusInt(t, cf, "governance_proposals", o.GovernanceProposals, want.GovernanceProposals)
		checkCorpusInt(t, cf, "semantic_violations", o.SemanticViolations, want.SemanticViolations)
		checkCorpusInt(t, cf, "semantic_observations", o.SemanticObservations, want.SemanticObservations)
		checkCorpusStrings(t, cf, "result_refs", o.ResultRefs, want.ResultRefs)
		checkCorpusStrings(t, cf, "scope_classes", o.ScopeClasses, want.ScopeClasses)

		// Record-persistence posture: success and denial executions persist
		// exactly one discovery record (identity = request identity); ET-1
		// executions persist none. The persisted record is retrievable and
		// byte-faithful to its digest (B8-3 round-trip, per fixture).
		persisted := true
		if want.RecordPersisted != nil {
			persisted = *want.RecordPersisted
		}
		refs := discoveryEnumeration(t, st)
		if persisted {
			if len(refs) != 1 {
				t.Fatalf("fixture %s: discovery record population mismatch: %v", cf.Fixture.ID, refs)
			}
			if refs[0].String() != o.RecordRef {
				t.Fatalf("fixture %s: persisted record %s does not match outcome ref %s",
					cf.Fixture.ID, refs[0].String(), o.RecordRef)
			}
			rec, rerr := st.Retrieve(refs[0])
			if rerr != nil {
				t.Fatalf("fixture %s: retrieve discovery record: %v", cf.Fixture.ID, rerr)
			}
			if sha256Hex(rec) != o.RecordSHA256 {
				t.Fatalf("fixture %s: persisted record digest mismatch", cf.Fixture.ID)
			}
		} else if len(refs) != 0 {
			t.Fatalf("fixture %s: record persisted where none was expected: %v", cf.Fixture.ID, refs)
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
		if refs := discoveryEnumeration(t, st); len(refs) != 0 {
			t.Fatalf("fixture %s: ET-1 execution persisted a record: %v", cf.Fixture.ID, refs)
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

func checkCorpusStrings(t *testing.T, cf corpusFixture, name string, got, want []string) {
	t.Helper()
	if want == nil {
		return
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("fixture %s: %s mismatch: want [%s], got [%s]", cf.Fixture.ID, name, strings.Join(want, "|"), strings.Join(got, "|"))
	}
}

// TestDiscoveryCorpusConformance executes every corpus fixture through the
// real B-8 executor on a fresh filesystem provider, asserts the declared
// expectations and re-executes on a second fresh provider for byte
// determinism. It also asserts the B8-9 non-mutation posture: the
// knowledge-class population is unchanged by every execution (discovery
// adds only discovery records).
func TestDiscoveryCorpusConformance(t *testing.T) {
	idx := loadCorpusIndex(t)
	e := newExecutor(t)
	for _, file := range idx.Fixtures {
		t.Run(file, func(t *testing.T) {
			cf := loadCorpusFixture(t, file)

			// Non-mutation posture (B8-9): the knowledge-class population
			// is unchanged by execution — discovery persists only
			// FD-DISCOVERY-RESULT-RECORDS records. The snapshot is taken on
			// the execution store itself, after seeding and before execution,
			// so seeding never pollutes the invariant.
			st := openCorpusProvider(t, "filesystem")
			seedCorpus(t, st, cf)
			before := corpusKnowledgePopulation(t, st, e.scopeClasses)
			payload, err := e.Execute(st, corpusRequestPayload(t, cf))
			after := corpusKnowledgePopulation(t, st, e.scopeClasses)
			assertDiscoveryCorpusExpectations(t, cf, st, payload, err)
			for class, n := range before {
				if after[class] != n {
					t.Fatalf("fixture %s: knowledge class %s population changed: %d → %d (B8-9)",
						cf.Fixture.ID, class, n, after[class])
				}
			}

			// Determinism: a second fresh provider yields a byte-identical
			// outcome or an identical failure surface.
			payload2, err2, _ := executeCorpusCase(t, e, cf, "filesystem")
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

// corpusKnowledgePopulation enumerates the given register classes (the
// ratified discovery scope set, register-derived — never hardcoded here) and
// returns their populations for the B8-9 non-mutation posture.
func corpusKnowledgePopulation(t *testing.T, st store.Store, classes []string) map[string]int {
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

// TestDiscoveryCorpusProviderConformance: every corpus fixture executes with
// byte-identical outcomes (success and denial) and identical error surfaces
// (ET-1) across the SQLite and PostgreSQL providers relative to the
// filesystem baseline — provider equivalence is corpus-wide, not sampled.
func TestDiscoveryCorpusProviderConformance(t *testing.T) {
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
			payload, err, _ := executeCorpusCase(t, e, cf, provider)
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
