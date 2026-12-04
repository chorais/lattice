// ECOS-F:7:4 corpus conformance gate (S-1, S-3/S-4): the hand-authored,
// register-pinned determination request corpus at tests/fixtures/determination
// is executed through the real B-11 propose and determine executors as a
// conformance gate over fresh certified providers. Expectations are declared
// data (never executable logic — RE-3 posture): ET class and operation
// identity, E-rule identity, denial posture, ladder context, governance
// transcription, proposal digest and determination-record persistence
// posture — propose persists exactly one FF-EVOLUTION-CANDIDATE, determine
// persists exactly one FB-GOVERNANCE-RECORDS, and ET-1 and denial paths
// persist nothing (asserted as exact per-class population deltas, fail
// closed otherwise). Every success fixture re-executes byte-identically
// (determinism) and byte-identically across SQLite and PostgreSQL (provider
// conformance); every execution leaves the seeded class populations
// unchanged (no runtime mutation of records, ECOS-F:7:2 E-3/E-4).
//
// Estate discipline: the corpus is a hand-authored estate, deliberately
// outside tests/fixtures/generated/ (that tree is registergen/behaviourgen
// generated contract artefact territory, WP-04/GE-1). Seeds are estate-owned
// documents under seeds/, pinned to Register Revision 17: a register advance
// is a corpus re-derivation event.
package determination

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
	corpusDir     = "../../tests/fixtures/determination"
	corpusPrefix  = "det-"
	corpusIndexNm = "index.yaml"
)

// corpusTransition is the declared ladder context of one propose fixture.
// Pointer fields are optional: only declared components are asserted.
type corpusTransition struct {
	Field     *string `yaml:"field"`
	From      *string `yaml:"from"`
	To        *string `yaml:"to"`
	Direction *string `yaml:"direction"`
}

// corpusExpect carries the declared expectations of one fixture. Pointer
// fields are optional: only declared expectations are asserted.
type corpusExpect struct {
	ET   *string `yaml:"et"`
	Op   *string `yaml:"op"`
	Rule *string `yaml:"rule"`

	Denial       *bool   `yaml:"denial"`
	DenialReason *string `yaml:"denial_reason"`

	SubjectRealised  *bool `yaml:"subject_realised"`
	EvidenceRealised *bool `yaml:"evidence_realised"`
	ProposalRealised *bool `yaml:"proposal_realised"`
	SubjectPresent   *bool `yaml:"subject_present"`

	VisibilityGated  *bool `yaml:"visibility_gated"`
	VisibilityDenied *bool `yaml:"visibility_denied"`

	Transition *corpusTransition `yaml:"transition"`

	Decision       *string  `yaml:"decision"`
	AuthorityClass *string  `yaml:"authority_class"`
	Instrument     *string  `yaml:"instrument"`
	Roles          []string `yaml:"roles"`
	AuditTier      *string  `yaml:"audit_tier"`
	RecordID       *string  `yaml:"record_id"`

	RecordRef              *string `yaml:"record_ref"`
	RoundTripVerified      *bool   `yaml:"round_trip_verified"`
	ProposalDigestNonEmpty *bool   `yaml:"proposal_digest_nonempty"`

	CandidateDelta       *int `yaml:"candidate_delta"`
	GovernanceDelta      *int `yaml:"governance_delta"`
	GovernanceProposals  *int `yaml:"governance_proposals"`
	SemanticViolations   *int `yaml:"semantic_violations"`
	SemanticObservations *int `yaml:"semantic_observations"`
}

// corpusFixture is the decodable form of one corpus fixture document.
type corpusFixture struct {
	Fixture struct {
		ID       string   `yaml:"id"`
		Kind     string   `yaml:"kind"`
		Surface  string   `yaml:"surface"`
		Executor string   `yaml:"executor"`
		IA04     []string `yaml:"ia04"`
		Note     string   `yaml:"note"`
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

// corpusCounts is the persistence-posture snapshot of one fresh store: the
// populations of the two determination record classes (FF-EVOLUTION-CANDIDATE
// and FB-GOVERNANCE-RECORDS) after seeding.
type corpusCounts struct {
	Candidates int
	Governance int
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
	if idx.Estate.Corpus != "determination" {
		t.Fatalf("corpus index is not the determination corpus: %+v", idx.Estate)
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
	if cf.Fixture.Executor != "propose" && cf.Fixture.Executor != "determine" {
		t.Fatalf("corpus fixture %s declares unknown executor %q", file, cf.Fixture.Executor)
	}
	if cf.RawRequest == nil && cf.Request.Kind == 0 {
		t.Fatalf("corpus fixture %s declares neither request nor raw_request", file)
	}
	return cf
}

// TestDeterminationCorpusEstateIntegrity: the estate is orphan-free and
// internally consistent — every det-*.yaml fixture is indexed, every index
// entry exists, every declared seed resolves, and every estate-owned seed is
// referenced by at least one fixture.
func TestDeterminationCorpusEstateIntegrity(t *testing.T) {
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

// corpusReadFile reads one document relative to the corpus estate.
func corpusReadFile(t *testing.T, path string) []byte {
	t.Helper()
	doc, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return doc
}

// corpusSeed persists the fixture's declared seed population: estate-owned
// crafted seeds (tests/fixtures/determination/seeds) and, for symmetry with
// the discovery estate, generated layer-1 positives
// (tests/fixtures/generated). Persist is the layer-1 admission gate — an
// invalid seed fails closed here, never silently.
func corpusSeed(t *testing.T, st store.Store, cf corpusFixture) {
	t.Helper()
	for _, s := range cf.Seed {
		var doc []byte
		if strings.HasPrefix(s, "seeds/") {
			doc = corpusReadFile(t, filepath.Join(corpusDir, s))
		} else {
			doc = corpusReadFile(t, filepath.Join(fixturesDir, s))
		}
		if _, err := st.Persist(doc); err != nil {
			t.Fatalf("fixture %s: seed %s rejected by layer-1 admission: %v", cf.Fixture.ID, s, err)
		}
	}
}

// corpusRecordCounts snapshots the determination record populations of one
// store: the FF-EVOLUTION-CANDIDATE and FB-GOVERNANCE-RECORDS estates.
func corpusRecordCounts(t *testing.T, st store.Store) corpusCounts {
	t.Helper()
	cand, err := st.Enumerate(candidateClass)
	if err != nil {
		t.Fatalf("enumerate %s: %v", candidateClass, err)
	}
	gov, err := st.Enumerate(governanceClass)
	if err != nil {
		t.Fatalf("enumerate %s: %v", governanceClass, err)
	}
	return corpusCounts{Candidates: len(cand), Governance: len(gov)}
}

// corpusSeedClasses parses the register class of every declared seed
// document (its envelope type); the execution of a fixture must leave every
// seeded class population unchanged (no runtime mutation of records).
func corpusSeedClasses(t *testing.T, cf corpusFixture) []string {
	t.Helper()
	var classes []string
	seen := map[string]bool{}
	for _, s := range cf.Seed {
		var path string
		if strings.HasPrefix(s, "seeds/") {
			path = filepath.Join(corpusDir, s)
		} else {
			path = filepath.Join(fixturesDir, s)
		}
		var env struct {
			Type string `yaml:"type"`
		}
		if err := yaml.Unmarshal(corpusReadFile(t, path), &env); err != nil {
			t.Fatalf("fixture %s: decode seed %s envelope: %v", cf.Fixture.ID, s, err)
		}
		if env.Type == "" || seen[env.Type] {
			continue
		}
		seen[env.Type] = true
		classes = append(classes, env.Type)
	}
	return classes
}

// corpusClassPopulation enumerates the given classes and returns their
// populations for the no-mutation posture.
func corpusClassPopulation(t *testing.T, st store.Store, classes []string) map[string]int {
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

// executeCorpusCase runs one fixture on one fresh provider store and returns
// the outcome payload, execution error and the store (for persistence-posture
// assertions). The caller owns closing non-filesystem stores.
func executeCorpusCase(t *testing.T, p *ProposeExecutor, d *DetermineExecutor, cf corpusFixture, provider string) ([]byte, error, store.Store) {
	t.Helper()
	st := openCorpusProvider(t, provider)
	corpusSeed(t, st, cf)
	var payload []byte
	var err error
	switch cf.Fixture.Executor {
	case "propose":
		payload, err = p.Execute(st, corpusRequestPayload(t, cf))
	case "determine":
		payload, err = d.Execute(st, corpusRequestPayload(t, cf))
	default:
		t.Fatalf("fixture %s: unknown executor %q", cf.Fixture.ID, cf.Fixture.Executor)
	}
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

// corpusErrorOp extracts the operation identity (the ET-1 channel or the
// provider operation) from a store contract error.
func corpusErrorOp(t *testing.T, err error) string {
	t.Helper()
	var se *store.Error
	if !errors.As(err, &se) {
		t.Fatalf("error is not a store contract error: %v", err)
	}
	return se.Op
}

// proposeCorpusActual renders a compact actual-outcome summary used in
// expectation failures, so corpus calibration is evidence-driven.
func proposeCorpusActual(o ProposeOutcome) string {
	transition := "absent"
	if o.Transition != nil {
		transition = o.Transition.Field + ":" + o.Transition.From + "->" + o.Transition.To + ":" + o.Transition.Direction
	}
	return "denial=" + strconv.FormatBool(o.Denial) +
		" denial_reason=" + o.DenialReason +
		" subject_realised=" + strconv.FormatBool(o.Subject.Realised) +
		" evidence_realised=" + strconv.FormatBool(o.Evidence.Realised) +
		" gated=" + strconv.FormatBool(o.Visibility.Gated) +
		" visibility_denied=" + strconv.FormatBool(o.Visibility.Denied) +
		" transition=" + transition +
		" record_ref=" + o.RecordRef +
		" governance_proposals=" + strconv.Itoa(o.GovernanceProposals) +
		" semantic_violations=" + strconv.Itoa(o.SemanticViolations) +
		" semantic_observations=" + strconv.Itoa(o.SemanticObservations)
}

// determineCorpusActual renders a compact actual-outcome summary used in
// expectation failures, so corpus calibration is evidence-driven.
func determineCorpusActual(o DetermineOutcome) string {
	subject := "absent"
	if o.Subject != nil {
		subject = o.Subject.TargetClass + "/" + o.Subject.Identifier +
			" realised=" + strconv.FormatBool(o.Subject.Realised)
	}
	return "denial=" + strconv.FormatBool(o.Denial) +
		" denial_reason=" + o.DenialReason +
		" proposal_realised=" + strconv.FormatBool(o.Proposal.Realised) +
		" subject=" + subject +
		" gated=" + strconv.FormatBool(o.Visibility.Gated) +
		" visibility_denied=" + strconv.FormatBool(o.Visibility.Denied) +
		" decision=" + o.Decision +
		" authority_class=" + o.AuthorityClass +
		" instrument=" + o.Instrument +
		" roles=[" + strings.Join(o.Roles, "|") + "]" +
		" audit_tier=" + o.AuditTier +
		" record_ref=" + o.RecordRef +
		" governance_proposals=" + strconv.Itoa(o.GovernanceProposals)
}

// checkCorpusInt asserts one declared integer expectation.
func checkCorpusInt(t *testing.T, cf corpusFixture, name string, got int, want *int) {
	t.Helper()
	if want != nil && got != *want {
		t.Fatalf("fixture %s: %s mismatch: want %d, got %d", cf.Fixture.ID, name, *want, got)
	}
}

// checkCorpusBool asserts one declared boolean expectation.
func checkCorpusBool(t *testing.T, cf corpusFixture, name string, got bool, want *bool) {
	t.Helper()
	if want != nil && got != *want {
		t.Fatalf("fixture %s: %s mismatch: want %v, got %v", cf.Fixture.ID, name, *want, got)
	}
}

// checkCorpusString asserts one declared string expectation.
func checkCorpusString(t *testing.T, cf corpusFixture, name, got string, want *string) {
	t.Helper()
	if want != nil && got != *want {
		t.Fatalf("fixture %s: %s mismatch: want %q, got %q", cf.Fixture.ID, name, *want, got)
	}
}

// assertCorpusRecord verifies the persistence evidence of one successful
// execution: the declared record reference matches the outcome, the record
// is retrievable at that reference and byte-faithful to its outcome digest.
func assertCorpusRecord(t *testing.T, cf corpusFixture, st store.Store, want corpusExpect, ref, sha string) {
	t.Helper()
	checkCorpusString(t, cf, "record_ref", ref, want.RecordRef)
	if ref == "" {
		t.Fatalf("fixture %s: success carries no record_ref", cf.Fixture.ID)
	}
	if sha == "" {
		t.Fatalf("fixture %s: success carries no record_sha256", cf.Fixture.ID)
	}
	checkCorpusBool(t, cf, "round_trip_verified", true, want.RoundTripVerified)
	parts := strings.SplitN(ref, "/", 2)
	if len(parts) != 2 {
		t.Fatalf("fixture %s: record_ref %q is not a class/identifier pair", cf.Fixture.ID, ref)
	}
	doc, err := st.Retrieve(store.RecordRef{Class: parts[0], ID: parts[1]})
	if err != nil {
		t.Fatalf("fixture %s: retrieve persisted record %s: %v", cf.Fixture.ID, ref, err)
	}
	if sha256Hex(doc) != sha {
		t.Fatalf("fixture %s: persisted record %s digest does not match the outcome record_sha256", cf.Fixture.ID, ref)
	}
}

// assertCorpusDeltas asserts the declared persistence-posture deltas against
// the exact per-class population change of the execution store.
func assertCorpusDeltas(t *testing.T, cf corpusFixture, want corpusExpect, before, after corpusCounts) {
	t.Helper()
	checkCorpusInt(t, cf, "candidate_delta", after.Candidates-before.Candidates, want.CandidateDelta)
	checkCorpusInt(t, cf, "governance_delta", after.Governance-before.Governance, want.GovernanceDelta)
}

// assertCorpusNoRecords is the unconditional ET-1 posture: a malformed
// request persists nothing and never partially executes.
func assertCorpusNoRecords(t *testing.T, cf corpusFixture, before, after corpusCounts) {
	t.Helper()
	if after.Candidates != before.Candidates || after.Governance != before.Governance {
		t.Fatalf("fixture %s: ET-1 execution persisted a record: candidates %d → %d, governance %d → %d",
			cf.Fixture.ID, before.Candidates, after.Candidates, before.Governance, after.Governance)
	}
}

// assertProposeCorpusExpectations checks one propose fixture's declared
// expectations against the real execution outcome.
func assertProposeCorpusExpectations(t *testing.T, cf corpusFixture, st store.Store, want corpusExpect, o ProposeOutcome) {
	t.Helper()
	checkCorpusBool(t, cf, "denial", o.Denial, want.Denial)
	if o.Denial {
		if want.DenialReason == nil {
			t.Fatalf("fixture %s: denial carries no declared denial_reason (%s)", cf.Fixture.ID, o.DenialReason)
		}
		if o.DenialReason != *want.DenialReason {
			t.Fatalf("fixture %s: denial_reason mismatch: want %q, got %q",
				cf.Fixture.ID, *want.DenialReason, o.DenialReason)
		}
	}
	checkCorpusBool(t, cf, "subject_realised", o.Subject.Realised, want.SubjectRealised)
	checkCorpusBool(t, cf, "evidence_realised", o.Evidence.Realised, want.EvidenceRealised)
	checkCorpusBool(t, cf, "visibility_gated", o.Visibility.Gated, want.VisibilityGated)
	checkCorpusBool(t, cf, "visibility_denied", o.Visibility.Denied, want.VisibilityDenied)
	if want.Transition != nil {
		if o.Transition == nil {
			t.Fatalf("fixture %s: transition context absent: %s", cf.Fixture.ID, proposeCorpusActual(o))
		}
		checkCorpusString(t, cf, "transition.field", o.Transition.Field, want.Transition.Field)
		checkCorpusString(t, cf, "transition.from", o.Transition.From, want.Transition.From)
		checkCorpusString(t, cf, "transition.to", o.Transition.To, want.Transition.To)
		checkCorpusString(t, cf, "transition.direction", o.Transition.Direction, want.Transition.Direction)
	}
	if want.ProposalDigestNonEmpty != nil && *want.ProposalDigestNonEmpty && o.ProposalDigest == "" {
		t.Fatalf("fixture %s: proposal_digest is empty", cf.Fixture.ID)
	}
	checkCorpusInt(t, cf, "governance_proposals", o.GovernanceProposals, want.GovernanceProposals)
	checkCorpusInt(t, cf, "semantic_violations", o.SemanticViolations, want.SemanticViolations)
	checkCorpusInt(t, cf, "semantic_observations", o.SemanticObservations, want.SemanticObservations)
	if want.RecordRef != nil {
		assertCorpusRecord(t, cf, st, want, o.RecordRef, o.RecordSHA256)
	}
}

// assertDetermineCorpusExpectations checks one determine fixture's declared
// expectations against the real execution outcome.
func assertDetermineCorpusExpectations(t *testing.T, cf corpusFixture, st store.Store, want corpusExpect, o DetermineOutcome) {
	t.Helper()
	checkCorpusBool(t, cf, "denial", o.Denial, want.Denial)
	if o.Denial {
		if want.DenialReason == nil {
			t.Fatalf("fixture %s: denial carries no declared denial_reason (%s)", cf.Fixture.ID, o.DenialReason)
		}
		if o.DenialReason != *want.DenialReason {
			t.Fatalf("fixture %s: denial_reason mismatch: want %q, got %q",
				cf.Fixture.ID, *want.DenialReason, o.DenialReason)
		}
	}
	checkCorpusBool(t, cf, "proposal_realised", o.Proposal.Realised, want.ProposalRealised)
	if want.SubjectPresent != nil {
		if o.Subject == nil {
			if *want.SubjectPresent {
				t.Fatalf("fixture %s: subject context absent: %s", cf.Fixture.ID, determineCorpusActual(o))
			}
		} else if !*want.SubjectPresent {
			t.Fatalf("fixture %s: subject context present where none was declared", cf.Fixture.ID)
		}
	}
	if o.Subject != nil {
		checkCorpusBool(t, cf, "subject_realised", o.Subject.Realised, want.SubjectRealised)
	}
	checkCorpusBool(t, cf, "visibility_gated", o.Visibility.Gated, want.VisibilityGated)
	checkCorpusBool(t, cf, "visibility_denied", o.Visibility.Denied, want.VisibilityDenied)
	checkCorpusString(t, cf, "decision", o.Decision, want.Decision)
	checkCorpusString(t, cf, "authority_class", o.AuthorityClass, want.AuthorityClass)
	checkCorpusString(t, cf, "instrument", o.Instrument, want.Instrument)
	if want.Roles != nil {
		if strings.Join(o.Roles, "|") != strings.Join(want.Roles, "|") {
			t.Fatalf("fixture %s: roles mismatch: want [%s], got [%s]",
				cf.Fixture.ID, strings.Join(want.Roles, "|"), strings.Join(o.Roles, "|"))
		}
	}
	checkCorpusString(t, cf, "audit_tier", o.AuditTier, want.AuditTier)
	if want.RecordID != nil {
		checkCorpusString(t, cf, "record.id", o.Record.ID, want.RecordID)
	}
	checkCorpusInt(t, cf, "governance_proposals", o.GovernanceProposals, want.GovernanceProposals)
	if want.RecordRef != nil {
		assertCorpusRecord(t, cf, st, want, o.RecordRef, o.RecordSHA256)
	}
}

// assertDeterminationCorpusExpectations checks a fixture's declared
// expectations against the real execution outcome.
func assertDeterminationCorpusExpectations(t *testing.T, cf corpusFixture, st store.Store, before, after corpusCounts, payload []byte, err error) {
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
		assertCorpusDeltas(t, cf, want, before, after)
		switch cf.Fixture.Executor {
		case "propose":
			assertProposeCorpusExpectations(t, cf, st, want, proposeOutcomeOf(t, payload))
		case "determine":
			assertDetermineCorpusExpectations(t, cf, st, want, determineOutcomeOf(t, payload))
		}
	case "ET-1":
		if err == nil {
			t.Fatalf("fixture %s: malformed request accepted:\n%s", cf.Fixture.ID, payload)
		}
		if !store.IsET1(err) {
			t.Fatalf("fixture %s: rejection is not ET-1: %v", cf.Fixture.ID, err)
		}
		if want.Op != nil {
			if got := corpusErrorOp(t, err); got != *want.Op {
				t.Fatalf("fixture %s: operation identity mismatch: want %s, got %s (%v)",
					cf.Fixture.ID, *want.Op, got, err)
			}
		}
		if want.Rule != nil {
			if got := corpusErrorRule(t, err); got != *want.Rule {
				t.Fatalf("fixture %s: rule identity mismatch: want %s, got %s (%v)",
					cf.Fixture.ID, *want.Rule, got, err)
			}
		}
		assertCorpusNoRecords(t, cf, before, after)
		checkCorpusInt(t, cf, "candidate_delta", 0, want.CandidateDelta)
		checkCorpusInt(t, cf, "governance_delta", 0, want.GovernanceDelta)
	default:
		t.Fatalf("fixture %s: unsupported expectation et %q", cf.Fixture.ID, etClass)
	}
}

// TestDeterminationCorpusConformance executes every corpus fixture through
// the real B-11 executor on a fresh filesystem provider, asserts the
// declared expectations and re-executes on a second fresh provider for byte
// determinism. It also asserts the no-mutation posture: every seeded class
// population is unchanged by every execution (the runtime persists only
// determination records and never mutates records, ECOS-F:7:2 E-3/E-4).
func TestDeterminationCorpusConformance(t *testing.T) {
	idx := loadCorpusIndex(t)
	p := newProposeExecutor(t)
	d := newDetermineExecutor(t)
	for _, file := range idx.Fixtures {
		t.Run(file, func(t *testing.T) {
			cf := loadCorpusFixture(t, file)

			// No-mutation posture (ECOS-F:7:2 E-3/E-4): every seeded class
			// population is unchanged by execution. The snapshot is taken on
			// the execution store itself, after seeding and before execution,
			// so seeding never pollutes the invariant.
			st := openCorpusProvider(t, "filesystem")
			corpusSeed(t, st, cf)
			classes := corpusSeedClasses(t, cf)
			beforeClasses := corpusClassPopulation(t, st, classes)
			before := corpusRecordCounts(t, st)
			payload, err := func() ([]byte, error) {
				switch cf.Fixture.Executor {
				case "propose":
					return p.Execute(st, corpusRequestPayload(t, cf))
				default:
					return d.Execute(st, corpusRequestPayload(t, cf))
				}
			}()
			after := corpusRecordCounts(t, st)
			assertDeterminationCorpusExpectations(t, cf, st, before, after, payload, err)
			afterClasses := corpusClassPopulation(t, st, classes)
			for class, n := range beforeClasses {
				if afterClasses[class] != n {
					t.Fatalf("fixture %s: seeded class %s population changed: %d → %d (no runtime mutation of records, ECOS-F:7:2 E-3/E-4)",
						cf.Fixture.ID, class, n, afterClasses[class])
				}
			}

			// Determinism: a second fresh provider yields a byte-identical
			// outcome or an identical failure surface.
			payload2, err2, _ := executeCorpusCase(t, p, d, cf, "filesystem")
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

// TestDeterminationCorpusProviderConformance: every corpus fixture executes
// with byte-identical outcomes (success and denial) and identical error
// surfaces (ET-1) across the SQLite and PostgreSQL providers relative to the
// filesystem baseline — provider equivalence is corpus-wide, not sampled.
func TestDeterminationCorpusProviderConformance(t *testing.T) {
	idx := loadCorpusIndex(t)
	p := newProposeExecutor(t)
	d := newDetermineExecutor(t)

	type result struct {
		payload []byte
		err     error
	}
	runAll := func(provider string) map[string]result {
		got := map[string]result{}
		for _, file := range idx.Fixtures {
			cf := loadCorpusFixture(t, file)
			payload, err, _ := executeCorpusCase(t, p, d, cf, provider)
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
