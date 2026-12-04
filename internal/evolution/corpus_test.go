// ECOS-F:7:4 corpus conformance gate: the hand-authored, register-pinned
// re-evaluation foundation request corpus at tests/fixtures/foundation is
// executed through the real ECOS-F:7:3 foundation executor as a conformance
// gate over fresh certified providers. Expectations are declared data (never
// executable logic — RE-3 posture): ET class, E-rule identity, denial
// posture, trust resolution, linkage determinations, transition presence,
// assessment digest, foundation-record posture and the exact persisted
// class-count delta (every register class unchanged except the FD
// trigger-event class, which gains exactly the declared count — the
// zero-grant-path posture). Every success fixture re-executes byte-identically
// (determinism) and byte-identically across SQLite and PostgreSQL (provider
// conformance); every denial persists nothing (nothing is ever persisted for
// a denied execution); every ET-1 persists nothing.
//
// Estate discipline: the corpus is a hand-authored estate, deliberately
// outside tests/fixtures/generated/ (that tree is registergen/behaviourgen
// generated contract artefact territory, WP-04/GE-1). Seeds are pinned to
// Register Revision 13: a register advance is a corpus re-derivation event.
package evolution

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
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
	fndCorpusDir     = "../../tests/fixtures/foundation"
	fndCorpusPrefix  = "fnd-"
	fndCorpusIndexNm = "index.yaml"
)

// fndCorpusExpect carries the declared expectations of one fixture. Pointer
// fields are optional: only declared expectations are asserted.
type fndCorpusExpect struct {
	ET               *string  `yaml:"et"`
	Rule             *string  `yaml:"rule"`
	Denial           *bool    `yaml:"denial"`
	VisibilityDenied *bool    `yaml:"visibility_denied"`
	TrustResolved    *string  `yaml:"trust_resolved"`
	TrustMatched     *int     `yaml:"trust_matched"`
	Transition       *bool    `yaml:"transition_present"`
	AssessmentDigest *bool    `yaml:"assessment_digest"`
	LinkageDet       *int     `yaml:"linkage_determinations"`
	LinkageRefs      []string `yaml:"linkage_refs"`
	FoundationRecord *bool    `yaml:"foundation_record"`
	RecordClass      *string  `yaml:"record_class"`
	RoundTrip        *bool    `yaml:"round_trip_verified"`
	FDRecords        *int     `yaml:"fd_records"`
}

// fndCorpusFixture is the decodable form of one corpus fixture document.
type fndCorpusFixture struct {
	Fixture struct {
		ID      string   `yaml:"id"`
		Kind    string   `yaml:"kind"`
		Surface string   `yaml:"surface"`
		IA04    []string `yaml:"ia04"`
		Note    string   `yaml:"note"`
	} `yaml:"fixture"`
	Seed       []string  `yaml:"seed"`
	RawRequest *string   `yaml:"raw_request"`
	Request    yaml.Node `yaml:"request"`
	Expect     fndCorpusExpect
}

// fndCorpusIndex is the estate index: the authoritative fixture list.
type fndCorpusIndex struct {
	Estate struct {
		Tranche        string `yaml:"tranche"`
		WorkUnit       string `yaml:"work_unit"`
		Corpus         string `yaml:"corpus"`
		PinnedRegister int    `yaml:"pinned_register"`
		Note           string `yaml:"note"`
	} `yaml:"estate"`
	Fixtures []string `yaml:"fixtures"`
}

func loadFndCorpusIndex(t *testing.T) fndCorpusIndex {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fndCorpusDir, fndCorpusIndexNm))
	if err != nil {
		t.Fatalf("read corpus index: %v", err)
	}
	var idx fndCorpusIndex
	if err := yaml.Unmarshal(raw, &idx); err != nil {
		t.Fatalf("decode corpus index: %v", err)
	}
	if idx.Estate.Tranche != "ECOS-F:7" || idx.Estate.WorkUnit != "ECOS-F:7:4" ||
		idx.Estate.Corpus != "foundation" {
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

func loadFndCorpusFixture(t *testing.T, file string) fndCorpusFixture {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(fndCorpusDir, file))
	if err != nil {
		t.Fatalf("read corpus fixture %s: %v", file, err)
	}
	var cf fndCorpusFixture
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

// TestFoundationCorpusEstateIntegrity: the estate is orphan-free and
// internally consistent — every fnd-*.yaml fixture is indexed, every index
// entry exists, every declared seed (generated or estate-owned) resolves,
// and every estate-owned seed is referenced by at least one fixture.
func TestFoundationCorpusEstateIntegrity(t *testing.T) {
	idx := loadFndCorpusIndex(t)

	listed := map[string]bool{}
	for _, f := range idx.Fixtures {
		if !strings.HasPrefix(f, fndCorpusPrefix) || !strings.HasSuffix(f, ".yaml") {
			t.Fatalf("index entry %s is not a %s*.yaml fixture", f, fndCorpusPrefix)
		}
		if _, err := os.Stat(filepath.Join(fndCorpusDir, f)); err != nil {
			t.Fatalf("index lists missing fixture %s: %v", f, err)
		}
		listed[f] = true
	}

	files := map[string]bool{}
	err := filepath.WalkDir(fndCorpusDir, func(path string, d os.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		if d.IsDir() {
			return nil
		}
		rel, rerr := filepath.Rel(fndCorpusDir, path)
		if rerr != nil {
			return rerr
		}
		if rel == fndCorpusIndexNm {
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
		cf := loadFndCorpusFixture(t, f)
		for _, s := range cf.Seed {
			seeded[s] = true
			if strings.HasPrefix(s, "seeds/") {
				if _, serr := os.Stat(filepath.Join(fndCorpusDir, s)); serr != nil {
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
		if !strings.Contains(rel, string(filepath.Separator)) && strings.HasPrefix(rel, fndCorpusPrefix) {
			if !listed[rel] {
				t.Fatalf("orphan fixture not indexed: %s", rel)
			}
		}
		if strings.HasPrefix(rel, "seeds/") && !seeded[rel] {
			t.Fatalf("orphan estate seed not referenced by any fixture: %s", rel)
		}
	}
}

// stripFndNodeComments clears yaml comment annotations so the rendered request
// payload carries fixture content only.
func stripFndNodeComments(n *yaml.Node) {
	n.HeadComment, n.LineComment, n.FootComment = "", "", ""
	for _, c := range n.Content {
		stripFndNodeComments(c)
	}
}

// fndCorpusRequestPayload renders the declared request document: the raw
// payload when the fixture declares one (unparseable/empty/scalar/duplicate
// negatives), otherwise the re-encoded request body wrapped in the closed
// single-key root envelope `request`, comments stripped.
func fndCorpusRequestPayload(t *testing.T, cf fndCorpusFixture) []byte {
	t.Helper()
	if cf.RawRequest != nil {
		return []byte(*cf.RawRequest)
	}
	body := cf.Request
	if body.Kind == 0 {
		t.Fatalf("fixture %s declares neither request nor raw_request", cf.Fixture.ID)
	}
	stripFndNodeComments(&body)
	root := &yaml.Node{Kind: yaml.MappingNode}
	root.Content = append(root.Content,
		&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "request"}, &body)
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		t.Fatalf("fixture %s: render request: %v", cf.Fixture.ID, err)
	}
	if err := enc.Close(); err != nil {
		t.Fatalf("fixture %s: render request: %v", cf.Fixture.ID, err)
	}
	return buf.Bytes()
}

// seedFndCorpus persists the fixture's declared seed population: generated
// layer-1 positives (tests/fixtures/generated) and estate-owned crafted
// seeds (tests/fixtures/foundation/seeds). Persist is the layer-1 admission
// gate — an invalid seed fails closed here, never silently.
func seedFndCorpus(t *testing.T, st store.Store, cf fndCorpusFixture) {
	t.Helper()
	for _, s := range cf.Seed {
		var doc []byte
		if strings.HasPrefix(s, "seeds/") {
			doc = readFileAt(t, filepath.Join(fndCorpusDir, s))
		} else {
			doc = readFileAt(t, filepath.Join(fixturesDir, s))
		}
		if _, err := st.Persist(doc); err != nil {
			t.Fatalf("fixture %s: seed %s rejected by layer-1 admission: %v", cf.Fixture.ID, s, err)
		}
	}
}

// readFileAt reads one file or fails the test.
func readFileAt(t *testing.T, path string) []byte {
	t.Helper()
	doc, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return doc
}

// executeFndCorpusCase runs one fixture on one fresh provider store and
// returns the outcome payload, execution error and the store (for persistence
// posture assertions). The caller owns closing non-filesystem stores.
func executeFndCorpusCase(t *testing.T, e *FoundationExecutor, cf fndCorpusFixture, provider string) ([]byte, error, store.Store) {
	t.Helper()
	st := openFndCorpusProvider(t, provider)
	seedFndCorpus(t, st, cf)
	payload, err := e.Execute(st, fndCorpusRequestPayload(t, cf))
	return payload, err, st
}

// fndCorpusServerReachable reports maintenance PostgreSQL availability; the
// postgres subtest skips with a clear directive rather than failing
// (ECOS-F:2:3 AC29 posture; R-1 availability is separately verified by the
// restart chain).
func fndCorpusServerReachable(t *testing.T, base string) bool {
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

func openFndCorpusProvider(t *testing.T, name string) store.Store {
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
		if !fndCorpusServerReachable(t, base) {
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

// fndCorpusErrorRule extracts the E-rule identity from a store contract error.
func fndCorpusErrorRule(t *testing.T, err error) string {
	t.Helper()
	var se *store.Error
	if !errors.As(err, &se) {
		t.Fatalf("error is not a store contract error: %v", err)
	}
	return se.Rule
}

// fndCorpusFDRecords enumerates the persisted FD trigger-event record
// population as canonical ref strings.
func fndCorpusFDRecords(t *testing.T, st store.Store) []string {
	t.Helper()
	refs, err := st.Enumerate(fdClass)
	if err != nil {
		t.Fatalf("enumerate %s: %v", fdClass, err)
	}
	ids := make([]string, 0, len(refs))
	for _, r := range refs {
		ids = append(ids, r.String())
	}
	return ids
}

// assertFndCorpusExpectations checks a fixture's declared expectations
// against the real execution outcome and the store's persistence posture.
func assertFndCorpusExpectations(t *testing.T, cf fndCorpusFixture, st store.Store, payload []byte, err error) {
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
		o := foundationOutcomeOf(t, payload)
		if want.Denial != nil {
			if o.Denial != *want.Denial {
				t.Fatalf("fixture %s: denial posture mismatch: want %v, got %v (reason %q)",
					cf.Fixture.ID, *want.Denial, o.Denial, o.DenialReason)
			}
			if *want.Denial && o.DenialReason == "" {
				t.Fatalf("fixture %s: denial carries no content-free reason", cf.Fixture.ID)
			}
		}
		if want.VisibilityDenied != nil && o.Visibility.Denied != *want.VisibilityDenied {
			t.Fatalf("fixture %s: visibility denial mismatch: want %v, got %v",
				cf.Fixture.ID, *want.VisibilityDenied, o.Visibility.Denied)
		}
		if want.TrustResolved != nil && o.Trust.Resolved != *want.TrustResolved {
			t.Fatalf("fixture %s: trust resolution mismatch: want %s, got %s",
				cf.Fixture.ID, *want.TrustResolved, o.Trust.Resolved)
		}
		if want.TrustMatched != nil && o.Trust.Matched != *want.TrustMatched {
			t.Fatalf("fixture %s: trust matched mismatch: want %d, got %d",
				cf.Fixture.ID, *want.TrustMatched, o.Trust.Matched)
		}
		if want.Transition != nil && (o.Transition != nil) != *want.Transition {
			t.Fatalf("fixture %s: transition presence mismatch: want %v", cf.Fixture.ID, *want.Transition)
		}
		if want.AssessmentDigest != nil {
			if *want.AssessmentDigest && (o.Assessment == nil || o.Assessment.Digest == "") {
				t.Fatalf("fixture %s: assessment digest absent where required", cf.Fixture.ID)
			}
		}
		if want.LinkageDet != nil {
			if o.Linkage == nil || o.Linkage.Determinations != *want.LinkageDet {
				t.Fatalf("fixture %s: linkage determinations mismatch: want %d, got %+v",
					cf.Fixture.ID, *want.LinkageDet, o.Linkage)
			}
		}
		if want.LinkageRefs != nil {
			if o.Linkage == nil || strings.Join(o.Linkage.Refs, "|") != strings.Join(want.LinkageRefs, "|") {
				t.Fatalf("fixture %s: linkage refs mismatch: want [%s], got %+v",
					cf.Fixture.ID, strings.Join(want.LinkageRefs, "|"), o.Linkage)
			}
		}
		if want.FoundationRecord != nil && (o.FoundationRecord != nil) != *want.FoundationRecord {
			t.Fatalf("fixture %s: foundation record presence mismatch: want %v", cf.Fixture.ID, *want.FoundationRecord)
		}
		if o.FoundationRecord != nil {
			if want.RecordClass != nil && o.FoundationRecord.RecordClass != *want.RecordClass {
				t.Fatalf("fixture %s: record class mismatch: want %s, got %s",
					cf.Fixture.ID, *want.RecordClass, o.FoundationRecord.RecordClass)
			}
			if want.RoundTrip != nil && o.FoundationRecord.RoundTripVerified != *want.RoundTrip {
				t.Fatalf("fixture %s: round-trip verification mismatch: want %v",
					cf.Fixture.ID, *want.RoundTrip)
			}
		}

		// Record-persistence posture: a successful foundation execution
		// persists exactly the declared number of FD trigger-event records;
		// denials persist none. The persisted record is retrievable and
		// byte-faithful to its digest (S-6 round-trip, per fixture).
		fdWant := 0
		if want.FDRecords != nil {
			fdWant = *want.FDRecords
		}
		refs := fndCorpusFDRecords(t, st)
		if len(refs) != fdWant {
			t.Fatalf("fixture %s: FD record population mismatch: want %d, got %v",
				cf.Fixture.ID, fdWant, refs)
		}
		if o.FoundationRecord != nil && fdWant > 0 {
			if refs[0] != o.FoundationRecord.Ref {
				t.Fatalf("fixture %s: persisted record %s does not match outcome ref %s",
					cf.Fixture.ID, refs[0], o.FoundationRecord.Ref)
			}
			rec, rerr := st.Retrieve(store.RecordRef{
				Class: fdClass, ID: strings.TrimPrefix(refs[0], fdClass+"/"),
			})
			if rerr != nil {
				t.Fatalf("fixture %s: retrieve foundation record: %v", cf.Fixture.ID, rerr)
			}
			if sha256Hex(rec) != o.FoundationRecord.SHA256 {
				t.Fatalf("fixture %s: persisted record digest mismatch", cf.Fixture.ID)
			}
		}
	case "ET-1":
		if err == nil {
			t.Fatalf("fixture %s: malformed request accepted:\n%s", cf.Fixture.ID, payload)
		}
		if !store.IsET1(err) {
			t.Fatalf("fixture %s: rejection is not ET-1: %v", cf.Fixture.ID, err)
		}
		if want.Rule != nil {
			if got := fndCorpusErrorRule(t, err); got != *want.Rule {
				t.Fatalf("fixture %s: rule identity mismatch: want %s, got %s (%v)",
					cf.Fixture.ID, *want.Rule, got, err)
			}
		}
		if refs := fndCorpusFDRecords(t, st); len(refs) != 0 {
			t.Fatalf("fixture %s: ET-1 execution persisted a record: %v", cf.Fixture.ID, refs)
		}
	default:
		t.Fatalf("fixture %s: unsupported expectation et %q", cf.Fixture.ID, etClass)
	}
}

// TestFoundationCorpusConformance executes every corpus fixture through the
// real foundation executor on a fresh filesystem provider, asserts the
// declared expectations and re-executes on a second fresh provider for byte
// determinism. It also asserts the zero-grant-path posture: the population of
// every register class is unchanged by execution except the FD
// trigger-event class, which gains exactly the declared count.
func TestFoundationCorpusConformance(t *testing.T) {
	idx := loadFndCorpusIndex(t)
	e := newFoundationExecutor(t)
	for _, file := range idx.Fixtures {
		t.Run(file, func(t *testing.T) {
			cf := loadFndCorpusFixture(t, file)

			// Zero-grant-path posture: the class-count snapshot is taken on
			// the execution store itself, after seeding and before execution,
			// so seeding never pollutes the invariant.
			st := openFndCorpusProvider(t, "filesystem")
			seedFndCorpus(t, st, cf)
			before := enumerationCounts(t, st)
			payload, err := e.Execute(st, fndCorpusRequestPayload(t, cf))
			after := enumerationCounts(t, st)
			assertFndCorpusExpectations(t, cf, st, payload, err)
			fdDelta := 0
			if cf.Expect.FDRecords != nil {
				fdDelta = *cf.Expect.FDRecords
			}
			for class, n := range before {
				want := n
				if class == fdClass {
					want = n + fdDelta
				}
				if after[class] != want {
					t.Fatalf("fixture %s: register class %s population delta violated: %d → %d (want delta %d)",
						cf.Fixture.ID, class, n, after[class], want-n)
				}
			}

			// Determinism: a second fresh provider yields a byte-identical
			// outcome or an identical failure surface.
			payload2, err2, _ := executeFndCorpusCase(t, e, cf, "filesystem")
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

// TestFoundationCorpusProviderConformance: every corpus fixture executes with
// byte-identical outcomes (success and denial) and identical error surfaces
// (ET-1) across the SQLite and PostgreSQL providers relative to the
// filesystem baseline — provider equivalence is corpus-wide, not sampled.
func TestFoundationCorpusProviderConformance(t *testing.T) {
	idx := loadFndCorpusIndex(t)
	e := newFoundationExecutor(t)

	type result struct {
		payload []byte
		err     error
	}
	runAll := func(provider string) map[string]result {
		got := map[string]result{}
		for _, file := range idx.Fixtures {
			cf := loadFndCorpusFixture(t, file)
			payload, err, _ := executeFndCorpusCase(t, e, cf, provider)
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

// TestFoundationCorpusReExecutionCollision: the re-execution identity
// boundary, executed at the corpus level against the corpus's own positive
// fixture — a foundation request whose record identity is already persisted
// executes fully once (exactly one FD record) and then collides fail-closed
// (ET-1) on re-execution against the same store; the persisted FD record is
// never overwritten. The executor pipeline performs all thirteen stages
// again and fails at the record-identity admission gate (S-6 fail-closed).
func TestFoundationCorpusReExecutionCollision(t *testing.T) {
	cf := loadFndCorpusFixture(t, "fnd-positive-assertion.yaml")
	st := newTestStore(t)
	seedFndCorpus(t, st, cf)
	e := newFoundationExecutor(t)
	payload := fndCorpusRequestPayload(t, cf)

	if _, err := e.Execute(st, payload); err != nil {
		t.Fatalf("first execution: %v", err)
	}
	recorded := fndCorpusFDRecords(t, st)
	if len(recorded) != 1 {
		t.Fatalf("first execution must persist exactly one FD record: %v", recorded)
	}
	before, err := st.Retrieve(store.RecordRef{
		Class: fdClass, ID: strings.TrimPrefix(recorded[0], fdClass+"/"),
	})
	if err != nil {
		t.Fatalf("retrieve recorded FD record: %v", err)
	}

	_, err = e.Execute(st, payload)
	requireRecordIdentityCollision(t, err)

	after, err := st.Retrieve(store.RecordRef{
		Class: fdClass, ID: strings.TrimPrefix(recorded[0], fdClass+"/"),
	})
	if err != nil {
		t.Fatalf("retrieve FD record after collision: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatalf("FD record was overwritten by the colliding re-execution")
	}
	if refs := fndCorpusFDRecords(t, st); len(refs) != 1 {
		t.Fatalf("colliding re-execution changed the FD record population: %v", refs)
	}
}
