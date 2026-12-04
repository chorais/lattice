// B-9 Query unit tests (ECOS-F:6:3 T-1..T-15, T-18, T-23..T-27): IA-04
// document parsing and validation, query pipeline execution over the
// filesystem provider, filter/operator semantics, sorting and LIMIT, AS
// materialisations, visibility-gated query, trust consumption at use with
// fail-closed resolution, the §11/§12 no-op non-mutation evidence and
// deterministic outcome emission.
package query

import (
	"os"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

const fixturesDir = "../../tests/fixtures/generated"

// newTestStore opens a fresh filesystem provider.
func newTestStore(t *testing.T) store.Store {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return st
}

// seedFixture persists one generated fixture document.
func seedFixture(t *testing.T, st store.Store, file string) store.RecordRef {
	t.Helper()
	doc := readFixture(t, file)
	ref, err := st.Persist(doc)
	if err != nil {
		t.Fatalf("seed %s: %v", file, err)
	}
	return ref
}

func readFixture(t *testing.T, file string) []byte {
	t.Helper()
	return readFileAt(t, fixturesDir+"/"+file)
}

func readFileAt(t *testing.T, path string) []byte {
	t.Helper()
	doc, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return doc
}

// meshAssertionDoc crafts a Mesh-classified assertion from the positive
// fixture: a fresh identity with Visibility Classification Mesh. The B-7
// Mesh reservation gate denies its access fail-closed.
func meshAssertionDoc(t *testing.T) []byte {
	t.Helper()
	doc := readFixture(t, "assertion-positive-full.yaml")
	out := strings.Replace(string(doc), "Id: asrt-positive-001", "Id: asrt-mesh-001", 1)
	out = strings.Replace(out, "Visibility Classification: Standard", "Visibility Classification: Mesh", 1)
	if !strings.Contains(out, "Visibility Classification: Mesh") {
		t.Fatalf("mesh assertion craft failed: classification marker not replaced")
	}
	return []byte(out)
}

// secondAssertionDoc crafts a second assertion identity from the positive
// fixture so sorting, LIMIT and conjunctive narrowing have multi-candidate
// corpora. The crafted identity is distinct from every fixture identity
// (no case-twin IDs are ever crafted).
func secondAssertionDoc(t *testing.T) []byte {
	t.Helper()
	doc := readFixture(t, "assertion-positive-full.yaml")
	out := strings.Replace(string(doc), "Id: asrt-positive-001", "Id: asrt-positive-002", 1)
	if !strings.Contains(out, "Id: asrt-positive-002") {
		t.Fatalf("second assertion craft failed: identity not replaced")
	}
	return []byte(out)
}

// trustPostureDoc crafts a trust posture document from the positive fixture:
// a fresh identity directed at the given subject, with the given trust
// level, lineage availability class and posture status. An empty lineage
// argument keeps the fixture's class-free lineage (no availability class
// recorded — the fail-closed posture).
func trustPostureDoc(t *testing.T, id, subject, level, lineage, status string) []byte {
	t.Helper()
	doc := string(readFixture(t, "fb-trust-posture-record-positive-full.yaml"))
	out := strings.Replace(doc, "Id: fb-trust-posture-record-001", "Id: "+id, 1)
	out = strings.Replace(out, "Holder: fb-trust-posture-record-001", "Holder: "+id, 1)
	out = strings.Replace(out, "Subject: fb-trust-posture-record-001", "Subject: "+subject, 1)
	out = strings.Replace(out, "Trust Level: None", "Trust Level: "+level, 1)
	if lineage != "" {
		out = strings.Replace(out, "    note: Lineage", "    availability: "+lineage, 1)
	}
	out = strings.Replace(out, "Posture Status: Active", "Posture Status: "+status, 1)
	if !strings.Contains(out, "Subject: "+subject) || !strings.Contains(out, "Trust Level: "+level) {
		t.Fatalf("trust posture craft failed: replacement missing")
	}
	return []byte(out)
}

// outcomeDoc is the decodable outcome surface for tests. The production
// Outcome struct decodes identically; the results sequence is decoded as
// raw nodes so per-shape structure can be inspected.
type outcomeDoc struct {
	Kind                string   `yaml:"kind"`
	QuerySHA256         string   `yaml:"query_sha256"`
	As                  string   `yaml:"as"`
	Classes             []string `yaml:"classes"`
	Count               int      `yaml:"count"`
	Enumerated          int      `yaml:"enumerated"`
	GovernanceProposals int      `yaml:"governance_proposals"`
	Visibility          struct {
		Discipline string `yaml:"discipline"`
		Evaluated  int    `yaml:"evaluated"`
		Denied     int    `yaml:"denied"`
	} `yaml:"visibility"`
	Trust struct {
		Discipline  string `yaml:"discipline"`
		Consumed    bool   `yaml:"consumed"`
		Matched     int    `yaml:"matched"`
		Evaluations int    `yaml:"evaluations"`
	} `yaml:"trust"`
	Results []yaml.Node `yaml:"results"`
}

func outcomeOf(t *testing.T, payload []byte) outcomeDoc {
	t.Helper()
	var o outcomeDoc
	if err := yaml.Unmarshal(payload, &o); err != nil {
		t.Fatalf("decode outcome: %v", err)
	}
	return o
}

func newExecutor(t *testing.T) *Executor {
	t.Helper()
	e, err := NewExecutor()
	if err != nil {
		t.Fatalf("new query executor: %v", err)
	}
	return e
}

func executeOK(t *testing.T, e *Executor, st store.Store, payload []byte) outcomeDoc {
	t.Helper()
	out, err := e.Execute(st, payload)
	if err != nil {
		t.Fatalf("query execution: %v\npayload:\n%s", err, payload)
	}
	return outcomeOf(t, out)
}

func mustFailET1(t *testing.T, e *Executor, st store.Store, payload []byte) {
	t.Helper()
	out, err := e.Execute(st, payload)
	if err == nil {
		t.Fatalf("malformed query accepted:\n%s\noutcome:\n%s", payload, out)
	}
	if !store.IsET1(err) {
		t.Fatalf("malformed query error is not ET-1: %v", err)
	}
}

// --- T-1: document parsing --------------------------------------------------

func TestQueryParseValid(t *testing.T) {
	e := newExecutor(t)
	q, err := e.parse([]byte(strings.Join([]string{
		"from:",
		"  - FA-COLLECTION",
		"  - FA-ASSERTION",
		"  - FA-ASSERTION",
		"where:",
		"  - fact status=Evidenced",
		"  - Canonical Confidence>0.7",
		"sort:",
		"  - id asc",
		"limit: 5",
		"as: ids",
	}, "\n")))
	if err != nil {
		t.Fatalf("valid query rejected: %v", err)
	}
	// FROM union resolves, deduplicates and sorts canonically.
	if len(q.Classes) != 2 || q.Classes[0] != "FA-ASSERTION" || q.Classes[1] != "FA-COLLECTION" {
		t.Fatalf("FROM classes not canonical: %v", q.Classes)
	}
	// Filter fields resolve to register-canonical names (no lowercase
	// alias is invented; case-insensitive matching is the field authority).
	if len(q.Filters) != 2 || q.Filters[0].Field != "Fact Status" || q.Filters[1].Field != "Canonical Confidence" {
		t.Fatalf("filter resolution mismatch: %+v", q.Filters)
	}
	if len(q.Sort) != 1 || q.Sort[0].Field != "id" || q.Sort[0].Desc {
		t.Fatalf("sort resolution mismatch: %+v", q.Sort)
	}
	if q.Limit != 5 || q.As != "ids" || q.TrustUsed {
		t.Fatalf("parsed query mismatch: %+v", q)
	}
	// Capability advertisement covers register-declared fields, the
	// intrinsic surfaces and the realised computed surface.
	for _, field := range []string{"statement", "canonical confidence", "id", "type", "trust", "lifecycle"} {
		if _, ok := q.advertisement[field]; !ok {
			t.Fatalf("advertisement missing field %s", field)
		}
	}

	// Trust in WHERE flags the computed surface and requires USING.
	q, err = e.parse([]byte("from:\n  - FA-ASSERTION\nusing:\n  - viewer://ecos-f\nwhere:\n  - trust=None\n"))
	if err != nil {
		t.Fatalf("trust query rejected: %v", err)
	}
	if !q.TrustUsed || q.Filters[0].Field != "trust" {
		t.Fatalf("trust query parse mismatch: %+v", q)
	}

	// Default AS is references (§15.4 posture).
	q, err = e.parse([]byte("from:\n  - FA-ASSERTION\n"))
	if err != nil {
		t.Fatalf("minimal query rejected: %v", err)
	}
	if q.As != defaultAs || q.Limit != -1 {
		t.Fatalf("default AS/LIMIT mismatch: %+v", q)
	}
}

func TestQueryParseMalformed(t *testing.T) {
	e := newExecutor(t)
	st := newTestStore(t)
	cases := []struct {
		name    string
		payload string
	}{
		{"not yaml", ":\n\t[[["},
		{"empty", ""},
		{"root not mapping", "just a scalar"},
		{"missing from", "where:\n  - id=asrt-positive-001\n"},
		{"chaining keyword into", "from:\n  - FA-ASSERTION\ninto: somewhere\n"},
		{"chaining keyword let", "from:\n  - FA-ASSERTION\nlet: x=1\n"},
		{"chaining keyword pipeline", "from:\n  - FA-ASSERTION\npipeline:\n  - step\n"},
		{"duplicate key", "from:\n  - FA-ASSERTION\nfrom:\n  - FA-COLLECTION\n"},
		{"unknown key", "from:\n  - FA-ASSERTION\nextra: x\n"},
		{"from not sequence", "from: FA-ASSERTION\n"},
		{"from empty entry", "from:\n  - \"\"\n"},
		{"from unknown class", "from:\n  - FA-NOSUCH\n"},
		{"from unknown scheme", "from:\n  - nosuch://**\n"},
		{"from bad path", "from:\n  - assertion://nested/path\n"},
		{"from registry mode", "from:\n  - chorais://lattice\n"},
		{"from plugins mode", "from:\n  - plugins://all\n"},
		{"using not sequence", "from:\n  - FA-ASSERTION\nusing: viewer://x\n"},
		{"using unknown scheme", "from:\n  - FA-ASSERTION\nusing:\n  - context://x\n"},
		{"where not sequence", "from:\n  - FA-ASSERTION\nwhere: id=x\n"},
		{"where empty entry", "from:\n  - FA-ASSERTION\nwhere:\n  - \"\"\n"},
		{"where no operator", "from:\n  - FA-ASSERTION\nwhere:\n  - id asrt-positive-001\n"},
		{"where boolean and", "from:\n  - FA-ASSERTION\nwhere:\n  - id=asrt-positive-001 AND type=FA-ASSERTION\n"},
		{"where boolean or", "from:\n  - FA-ASSERTION\nwhere:\n  - OR id=x\n"},
		{"where unknown escape", "from:\n  - FA-ASSERTION\nwhere:\n  - Statement=The Lattice \\n provider\n"},
		{"where trailing escape", "from:\n  - FA-ASSERTION\nwhere:\n  - Statement=Lattice\\"},
		{"where membership not bracketed", "from:\n  - FA-ASSERTION\nwhere:\n  - Fact Status in Evidenced\n"},
		{"where unadvertised field", "from:\n  - FA-ASSERTION\nwhere:\n  - Lifecycle=Draft\n"},
		{"sort no direction", "from:\n  - FA-ASSERTION\nsort:\n  - id\n"},
		{"sort bad direction", "from:\n  - FA-ASSERTION\nsort:\n  - id sideways\n"},
		{"sort unadvertised field", "from:\n  - FA-ASSERTION\nsort:\n  - Lifecycle asc\n"},
		{"limit not integer", "from:\n  - FA-ASSERTION\nlimit: many\n"},
		{"limit negative", "from:\n  - FA-ASSERTION\nlimit: -1\n"},
		{"limit float", "from:\n  - FA-ASSERTION\nlimit: 1.5\n"},
		{"as unknown scope", "from:\n  - FA-ASSERTION\nas: everything\n"},
		{"as empty", "from:\n  - FA-ASSERTION\nas: \"\"\n"},
		{"trust without using", "from:\n  - FA-ASSERTION\nwhere:\n  - trust=None\n"},
		{"sort trust without using", "from:\n  - FA-ASSERTION\nsort:\n  - trust asc\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mustFailET1(t, e, st, []byte(tc.payload))
		})
	}
}

// --- T-2/T-3: end-to-end pipeline -------------------------------------------

func TestQueryEndToEnd(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedFixture(t, st, "fa-collection-positive-full.yaml")
	e := newExecutor(t)

	payload, err := e.Execute(st, []byte(strings.Join([]string{
		"from:",
		"  - FA-COLLECTION",
		"  - FA-ASSERTION",
		"as: references",
	}, "\n")))
	if err != nil {
		t.Fatalf("query execution: %v", err)
	}
	o := outcomeOf(t, payload)
	if o.Kind != "query" || o.QuerySHA256 == "" {
		t.Fatalf("outcome identity mismatch: kind=%s sha=%q", o.Kind, o.QuerySHA256)
	}
	// FROM union is canonical; the requested order was reversed.
	if len(o.Classes) != 2 || o.Classes[0] != "FA-ASSERTION" || o.Classes[1] != "FA-COLLECTION" {
		t.Fatalf("outcome classes not canonical: %v", o.Classes)
	}
	if o.Enumerated != 2 || o.Count != 2 || o.Visibility.Denied != 0 || o.Visibility.Evaluated != 2 {
		t.Fatalf("outcome tallies mismatch: %+v", o)
	}
	if o.Visibility.Discipline != visibilityDiscipline {
		t.Fatalf("visibility discipline missing: %+v", o.Visibility)
	}
	if o.Trust.Consumed {
		t.Fatalf("trust consumed without a trust query: %+v", o.Trust)
	}
	if o.GovernanceProposals < 1 {
		t.Fatalf("visibility governance proposals not tallied: %+v", o)
	}
	// Canonical result order: the store comparator is the singular
	// ordering authority when no SORT is declared.
	if len(o.Results) != 2 ||
		o.Results[0].Content[3].Value != "asrt-positive-001" ||
		o.Results[1].Content[3].Value != "fa-collection-001" {
		t.Fatalf("references not canonical: %v", o.Results)
	}
}

// TestQueryFromSchemes covers the knowledge FROM forms: URI targets resolve
// to register classes, the union deduplicates, and the resolution is
// identical whether the class is named by ID or by scheme.
func TestQueryFromSchemes(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newExecutor(t)

	byClass := "from:\n  - FA-ASSERTION\nas: ids\n"
	byScheme := "from:\n  - assertion://**\nas: ids\n"
	bySchemeStar := "from:\n  - assertion://*\nas: ids\n"

	p1, err := e.Execute(st, []byte(byClass))
	if err != nil {
		t.Fatalf("class-FROM execution: %v", err)
	}
	for _, doc := range []string{byScheme, bySchemeStar} {
		p2, err := e.Execute(st, []byte(doc))
		if err != nil {
			t.Fatalf("scheme-FROM execution: %v", err)
		}
		if string(stripQueryDigest(p1)) != string(stripQueryDigest(p2)) {
			t.Fatalf("scheme-FROM outcome diverged from class-FROM:\n%s\nvs\n%s", p1, p2)
		}
	}
	o := outcomeOf(t, p1)
	if o.Count != 1 || o.Results[0].Value != "asrt-positive-001" {
		t.Fatalf("assertion scheme-FROM results mismatch: %+v", o)
	}

	// Deduplication: the same class named twice yields one enumeration.
	dup := "from:\n  - FA-ASSERTION\n  - assertion://**\nas: count\n"
	o = executeOK(t, e, st, []byte(dup))
	if len(o.Classes) != 1 || o.Count != 1 || o.Enumerated != 1 {
		t.Fatalf("FROM deduplication mismatch: %+v", o)
	}
}

// stripQueryDigest removes the request-identity digest line so two outcomes
// for identical queries with different request digests compare equal.
func stripQueryDigest(payload []byte) []byte {
	lines := strings.Split(string(payload), "\n")
	var kept []string
	for _, l := range lines {
		if strings.HasPrefix(l, "query_sha256:") {
			continue
		}
		kept = append(kept, l)
	}
	return []byte(strings.Join(kept, "\n"))
}

// --- T-4..T-7: filter algebra, operators, sorting, LIMIT ---------------------

func TestQueryFilterOperators(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newExecutor(t)
	from := "from:\n  - FA-ASSERTION\nas: ids\n"

	cases := []struct {
		name   string
		filter string
		want   int
	}{
		{"equality intrinsic", "where:\n  - id=asrt-positive-001", 1},
		{"equality register field", "where:\n  - fact status=Evidenced", 1},
		{"inequality", "where:\n  - fact status!=Evidenced", 0},
		{"numeric greater", "where:\n  - canonical confidence>0.7", 1},
		{"numeric less", "where:\n  - canonical confidence<0.5", 0},
		{"numeric greater-equal", "where:\n  - canonical confidence>=0.86", 1},
		{"numeric less-equal boundary", "where:\n  - canonical confidence<=0.86", 1},
		{"substring", "where:\n  - statement~=Lattice filesystem", 1},
		{"prefix", "where:\n  - provenance^=Decl", 1},
		{"suffix", "where:\n  - statement$=envelope.", 1},
		{"membership hit", "where:\n  - fact status in [Evidenced,Declined]", 1},
		{"membership miss", "where:\n  - fact status in [Declined,Superseded]", 0},
		{"classification", "where:\n  - visibility classification=Standard", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			o := executeOK(t, e, st, []byte(from+tc.filter+"\n"))
			if o.Count != tc.want {
				t.Fatalf("filter %q count %d, want %d: %+v", tc.filter, o.Count, tc.want, o)
			}
		})
	}

	// Conjunctive narrowing: two filters both apply (§5.2).
	o := executeOK(t, e, st, []byte(from+"where:\n  - fact status=Evidenced\n  - canonical confidence>0.9\n"))
	if o.Count != 0 {
		t.Fatalf("conjunctive narrowing failed: %+v", o)
	}
	o = executeOK(t, e, st, []byte(from+"where:\n  - fact status=Evidenced\n  - canonical confidence>0.7\n"))
	if o.Count != 1 {
		t.Fatalf("conjunctive satisfaction failed: %+v", o)
	}
}

func TestQuerySortAndLimit(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	if _, err := st.Persist(secondAssertionDoc(t)); err != nil {
		t.Fatalf("seed second assertion: %v", err)
	}
	seedFixture(t, st, "fa-collection-positive-full.yaml")
	e := newExecutor(t)

	// Multi-level SORT (§13): first key primary; ties fall through to the
	// second key; full ties fall through to the canonical comparator.
	ids := func(t *testing.T, doc string) []string {
		o := executeOK(t, e, st, []byte(doc))
		var got []string
		for _, n := range o.Results {
			got = append(got, n.Value)
		}
		return got
	}

	got := ids(t, "from:\n  - FA-COLLECTION\n  - FA-ASSERTION\nsort:\n  - type asc\n  - id desc\nas: ids\n")
	want := []string{"asrt-positive-002", "asrt-positive-001", "fa-collection-001"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("multi-level sort asc mismatch: %v", got)
	}

	got = ids(t, "from:\n  - FA-COLLECTION\n  - FA-ASSERTION\nsort:\n  - type desc\nas: ids\n")
	want = []string{"fa-collection-001", "asrt-positive-001", "asrt-positive-002"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("sort desc mismatch: %v", got)
	}

	// No SORT declared: the canonical enumeration order stands.
	got = ids(t, "from:\n  - FA-COLLECTION\n  - FA-ASSERTION\nas: ids\n")
	want = []string{"asrt-positive-001", "asrt-positive-002", "fa-collection-001"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("no-sort canonical order mismatch: %v", got)
	}

	// LIMIT (§14): applied after ordering; 0 is a legitimate empty result.
	got = ids(t, "from:\n  - FA-ASSERTION\nsort:\n  - id asc\nlimit: 1\nas: ids\n")
	if strings.Join(got, "|") != "asrt-positive-001" {
		t.Fatalf("limit exact mismatch: %v", got)
	}
	o := executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nlimit: 0\nas: ids\n"))
	if o.Count != 0 || len(o.Results) != 0 {
		t.Fatalf("limit 0 mismatch: %+v", o)
	}
	// LIMIT above the corpus size is a no-op, never an error.
	o = executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nlimit: 99\nas: ids\n"))
	if o.Count != 2 {
		t.Fatalf("limit over corpus mismatch: %+v", o)
	}
}

// --- T-8..T-10: AS materialisations ------------------------------------------

func TestQueryResultShapes(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newExecutor(t)

	// count omits the results key entirely.
	payload, err := e.Execute(st, []byte("from:\n  - FA-ASSERTION\nas: count\n"))
	if err != nil {
		t.Fatalf("count execution: %v", err)
	}
	if strings.Contains(string(payload), "results") {
		t.Fatalf("count scope emitted a results key:\n%s", payload)
	}
	o := outcomeOf(t, payload)
	if o.Count != 1 {
		t.Fatalf("count mismatch: %+v", o)
	}

	// Empty results render as a sequence ([]), never null.
	payload, err = e.Execute(st, []byte("from:\n  - FA-ASSERTION\nwhere:\n  - id=nosuch\nas: ids\n"))
	if err != nil {
		t.Fatalf("empty execution: %v", err)
	}
	o = outcomeOf(t, payload)
	if o.Count != 0 || len(o.Results) != 0 {
		t.Fatalf("empty results mismatch: %+v", o)
	}
	if !strings.Contains(string(payload), "results: []") {
		t.Fatalf("empty results did not render as []:\n%s", payload)
	}

	// ids: scalar identity nodes.
	o = executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nas: ids\n"))
	if len(o.Results) != 1 || o.Results[0].Kind != yaml.ScalarNode || o.Results[0].Value != "asrt-positive-001" {
		t.Fatalf("ids shape mismatch: %v", o.Results)
	}

	// references: target_class/identifier pairs.
	o = executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nas: references\n"))
	ref := o.Results[0]
	if ref.Kind != yaml.MappingNode || len(ref.Content) != 4 ||
		ref.Content[0].Value != "target_class" || ref.Content[1].Value != "FA-ASSERTION" ||
		ref.Content[2].Value != "identifier" || ref.Content[3].Value != "asrt-positive-001" {
		t.Fatalf("references shape mismatch: %v", ref)
	}

	// headers: revision/type/id.
	o = executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nas: headers\n"))
	h := o.Results[0]
	if h.Kind != yaml.MappingNode || len(h.Content) != 6 ||
		h.Content[0].Value != "revision" || h.Content[1].Value != "18" ||
		h.Content[2].Value != "type" || h.Content[3].Value != "FA-ASSERTION" ||
		h.Content[4].Value != "id" || h.Content[5].Value != "asrt-positive-001" {
		t.Fatalf("headers shape mismatch: %v", h)
	}

	// records / hydrated: the stored envelope document (revision/type/object).
	for _, as := range []string{"records", "hydrated"} {
		o = executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nas: "+as+"\n"))
		rec := o.Results[0]
		if rec.Kind != yaml.MappingNode || len(rec.Content) != 6 ||
			rec.Content[0].Value != "revision" || rec.Content[4].Value != "object" {
			t.Fatalf("%s shape mismatch: %v", as, rec)
		}
		obj := rec.Content[5]
		if obj.Kind != yaml.MappingNode || len(obj.Content) == 0 {
			t.Fatalf("%s object missing: %v", as, obj)
		}
	}

	// payloads: the object mapping only.
	o = executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nas: payloads\n"))
	p := o.Results[0]
	if p.Kind != yaml.MappingNode || len(p.Content) == 0 || p.Content[0].Value != "Id" {
		t.Fatalf("payloads shape mismatch: %v", p)
	}
}

// --- T-5..T-8 (T-12..T-14 posture): visibility gating -------------------------

func TestQueryVisibilityGateMeshDenial(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	if _, err := st.Persist(meshAssertionDoc(t)); err != nil {
		t.Fatalf("seed mesh assertion: %v", err)
	}
	e := newExecutor(t)

	o := executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nas: ids\n"))
	if o.Enumerated != 2 || o.Count != 1 || o.Visibility.Denied != 1 || o.Visibility.Evaluated != 1 {
		t.Fatalf("mesh denial tallies mismatch: %+v", o)
	}
	if len(o.Results) != 1 || o.Results[0].Value != "asrt-positive-001" {
		t.Fatalf("mesh record not excluded: %v", o.Results)
	}
	// Denials are content-free: the denied identity never enters the
	// outcome payload.
	payload, err := e.Execute(st, []byte("from:\n  - FA-ASSERTION\nas: records\n"))
	if err != nil {
		t.Fatalf("records execution: %v", err)
	}
	if strings.Contains(string(payload), "asrt-mesh-001") {
		t.Fatalf("denied content identified in outcome:\n%s", payload)
	}

	// Gate-refusal posture: classes outside the chartered ACCESS surface
	// deny uniformly (ADR-0133 D-9).
	seedFixture(t, st, "fa-relationship-positive-full.yaml")
	o = executeOK(t, e, st, []byte("from:\n  - FA-RELATIONSHIP\nas: count\n"))
	if o.Enumerated != 1 || o.Count != 0 || o.Visibility.Denied != 1 {
		t.Fatalf("gate-refusal denial mismatch: %+v", o)
	}
}

// TestQueryVisibilityEvaluationAtAccess (T-6 no-cache posture): the gate is
// re-evaluated per execution. A Mesh record persisted between two identical
// executions is denied in the second, proving no visibility outcome was
// cached across executions.
func TestQueryVisibilityEvaluationAtAccess(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newExecutor(t)
	doc := []byte("from:\n  - FA-ASSERTION\nas: ids\n")

	first := executeOK(t, e, st, doc)
	if first.Visibility.Denied != 0 || first.Count != 1 {
		t.Fatalf("first execution mismatch: %+v", first)
	}
	if _, err := st.Persist(meshAssertionDoc(t)); err != nil {
		t.Fatalf("seed mesh between executions: %v", err)
	}
	second := executeOK(t, e, st, doc)
	if second.Visibility.Denied != 1 || second.Count != 1 || second.Enumerated != 2 {
		t.Fatalf("second execution mismatch: %+v", second)
	}
}

// --- T-15..T-17 posture (S-8): trust consumption ------------------------------

const trustQueryDoc = "from:\n  - FA-ASSERTION\nusing:\n  - viewer://ecos-f\nwhere:\n  - trust=Moderate\nas: ids\n"

func TestQueryTrustConsumption(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	if _, err := st.Persist(trustPostureDoc(t, "fb-trust-posture-t1", "asrt-positive-001", "Moderate", "Full", "Active")); err != nil {
		t.Fatalf("seed trust posture: %v", err)
	}
	e := newExecutor(t)

	// Baseline without trust: proposals come from the visibility gate only.
	baseline := executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nas: ids\n"))

	o := executeOK(t, e, st, []byte(trustQueryDoc))
	if !o.Trust.Consumed || o.Trust.Matched != 1 || o.Trust.Evaluations != 1 {
		t.Fatalf("trust context mismatch: %+v", o.Trust)
	}
	if o.Trust.Discipline != trustDiscipline {
		t.Fatalf("trust discipline missing: %+v", o.Trust)
	}
	if o.Count != 1 || len(o.Results) != 1 || o.Results[0].Value != "asrt-positive-001" {
		t.Fatalf("trust=Moderate result mismatch: %+v", o)
	}
	// The positive trust assessment proposed a governance decision
	// (Engines Propose, Governance Decides) — proposals grew.
	if o.GovernanceProposals <= baseline.GovernanceProposals {
		t.Fatalf("trust proposals not tallied: baseline %d, trust %d",
			baseline.GovernanceProposals, o.GovernanceProposals)
	}

	// trust=None excludes the positively-resolved candidate.
	o = executeOK(t, e, st, []byte(strings.Replace(trustQueryDoc, "trust=Moderate", "trust=None", 1)))
	if o.Count != 0 {
		t.Fatalf("trust=None should exclude the Moderate candidate: %+v", o)
	}

	// The trust field is sortable (§9.4/§13): sorting by trust keeps the
	// corpus intact and the resolution per execution.
	o = executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nusing:\n  - viewer://ecos-f\nsort:\n  - trust asc\nas: ids\n"))
	if o.Trust.Consumed && o.Count != 1 {
		t.Fatalf("trust sort mismatch: %+v", o)
	}
}

func TestQueryTrustNoCache(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	if _, err := st.Persist(trustPostureDoc(t, "fb-trust-posture-nc1", "asrt-positive-001", "Moderate", "Full", "Active")); err != nil {
		t.Fatalf("seed trust posture: %v", err)
	}
	e := newExecutor(t)

	first := executeOK(t, e, st, []byte(trustQueryDoc))
	if first.Count != 1 || first.Trust.Matched != 1 {
		t.Fatalf("first trust execution mismatch: %+v", first)
	}
	// Persist a divergent posture for the same subject between executions:
	// re-evaluation at use must resolve the ambiguity fail-closed to None
	// (a cached Moderate resolution would keep the candidate matched).
	if _, err := st.Persist(trustPostureDoc(t, "fb-trust-posture-nc2", "asrt-positive-001", "Limited", "Full", "Active")); err != nil {
		t.Fatalf("seed divergent posture: %v", err)
	}
	second := executeOK(t, e, st, []byte(trustQueryDoc))
	if second.Count != 0 || second.Trust.Matched != 2 || second.Trust.Evaluations != 2 {
		t.Fatalf("divergent trust resolution mismatch: %+v", second)
	}
}

func TestQueryTrustFailClosedBoundaries(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newExecutor(t)
	noneDoc := strings.Replace(trustQueryDoc, "trust=Moderate", "trust=None", 1)

	cases := []struct {
		name    string
		posture []byte
	}{
		{"suspended", trustPostureDoc(t, "fb-trust-posture-b1", "asrt-positive-001", "Moderate", "Full", "Suspended")},
		{"terminated", trustPostureDoc(t, "fb-trust-posture-b2", "asrt-positive-001", "Moderate", "Full", "Terminated")},
		{"lineage partial", trustPostureDoc(t, "fb-trust-posture-b3", "asrt-positive-001", "Moderate", "Partial", "Active")},
		{"lineage unrecorded", trustPostureDoc(t, "fb-trust-posture-b4", "asrt-positive-001", "Moderate", "", "Active")},
		{"level none", trustPostureDoc(t, "fb-trust-posture-b5", "asrt-positive-001", "None", "Full", "Active")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st := newTestStore(t)
			seedFixture(t, st, "assertion-positive-full.yaml")
			if _, err := st.Persist(tc.posture); err != nil {
				t.Fatalf("seed posture: %v", err)
			}
			o := executeOK(t, e, st, []byte(noneDoc))
			if o.Count != 1 || o.Trust.Matched != 1 || o.Trust.Evaluations != 1 {
				t.Fatalf("fail-closed boundary mismatch: %+v", o)
			}
			// The candidate resolved None; no positive capability posture
			// was reached, so trust=Moderate excludes it.
			o = executeOK(t, e, st, []byte(trustQueryDoc))
			if o.Count != 0 {
				t.Fatalf("fail-closed boundary matched Moderate: %+v", o)
			}
		})
	}
}

// --- T-16/T-17 posture: registry-mode resolution (PL-5 Registry Seam) ---------

// TestQueryRegistrySurfaceFailClosed: registry-mode designations that cannot
// resolve still fail closed — now with a TYPED FF-4 resolution-failure
// surface (PL-5; formerly the E-REGISTRY-SURFACE refusal; behavioural delta
// D-2/D-3 in D-REAL-LAT-15).
func TestQueryRegistrySurfaceFailClosed(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)
	for _, target := range []string{"chorais://lattice", "plugins://all"} {
		out, err := e.Execute(st, []byte("from:\n  - "+target+"\nas: count\n"))
		if err == nil {
			t.Fatalf("registry-mode designation %s accepted:\n%s", target, out)
		}
		if !store.IsET1(err) {
			t.Fatalf("registry-mode designation %s error is not ET-1: %v", target, err)
		}
		if rule := store.ViolationRule(err); rule != registryseam.FF4 {
			t.Fatalf("registry-mode designation %s failed with rule %q, want the typed FF-4 surface", target, rule)
		}
	}
}

// normaliseRequestDigest replaces the served-request digest so two payloads
// that differ only verbatim can be compared on every other outcome surface.
func normaliseRequestDigest(out string) string {
	lines := strings.Split(out, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "query_sha256:") {
			lines[i] = "query_sha256: <request-bound>"
		}
	}
	return strings.Join(lines, "\n")
}

// TestQueryRegistryModeResolutionEquivalence (PL-5 operational evidence): a
// registry-mode exact designation resolves under RG-1 and executes
// identically to the equivalent exact-class designation on every outcome
// surface except the served-request digest (which is payload-bound by
// design) — the seam consults the pinned register, never copies or widens
// it: same class set, same capability advertisement, same results, same
// governance/visibility/trust surfaces (delta D-1 in D-REAL-LAT-15).
func TestQueryRegistryModeResolutionEquivalence(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)
	seedFixture(t, st, "assertion-positive-full.yaml")

	for _, as := range []string{"ids", "references", "headers", "records", "count"} {
		registryPayload := []byte("from:\n  - chorais://FA-ASSERTION\nas: " + as + "\n")
		classPayload := []byte("from:\n  - FA-ASSERTION\nas: " + as + "\n")
		registryOut, err := e.Execute(st, registryPayload)
		if err != nil {
			t.Fatalf("registry-mode execution (%s): %v", as, err)
		}
		classOut, err := e.Execute(st, classPayload)
		if err != nil {
			t.Fatalf("class-mode execution (%s): %v", as, err)
		}
		if normaliseRequestDigest(string(registryOut)) != normaliseRequestDigest(string(classOut)) {
			t.Fatalf("registry-mode outcome (%s) differs from the exact-class outcome:\nregistry:\n%s\nclass:\n%s", as, registryOut, classOut)
		}
	}

	// The capability advertisement of a registry-mode FROM is exactly the
	// resolved class's advertisement — no registry metadata capability is
	// invented (§18.3 posture preserved).
	registryQ, err := e.parse([]byte("from:\n  - chorais://FA-ASSERTION\nas: ids\n"))
	if err != nil {
		t.Fatalf("registry-mode parse: %v", err)
	}
	classQ, err := e.parse([]byte("from:\n  - FA-ASSERTION\nas: ids\n"))
	if err != nil {
		t.Fatalf("class-mode parse: %v", err)
	}
	if len(registryQ.advertisement) != len(classQ.advertisement) {
		t.Fatalf("registry-mode advertisement size %d differs from the class-mode advertisement size %d",
			len(registryQ.advertisement), len(classQ.advertisement))
	}
	for field, name := range classQ.advertisement {
		if got, ok := registryQ.advertisement[field]; !ok || got != name {
			t.Fatalf("registry-mode advertisement diverges on field %q: %q vs %q", field, got, name)
		}
	}

	// Knowledge-scheme resolution is unchanged: the scheme path and the
	// exact-class path remain byte-identical too (preservation evidence).
	schemeOut, err := e.Execute(st, []byte("from:\n  - assertion://**\nas: ids\n"))
	if err != nil {
		t.Fatalf("scheme execution: %v", err)
	}
	classOut, err := e.Execute(st, []byte("from:\n  - FA-ASSERTION\nas: ids\n"))
	if err != nil {
		t.Fatalf("class execution: %v", err)
	}
	if normaliseRequestDigest(string(schemeOut)) != normaliseRequestDigest(string(classOut)) {
		t.Fatalf("knowledge-scheme outcome differs from the exact-class outcome:\nscheme:\n%s\nclass:\n%s", schemeOut, classOut)
	}
}

// --- §11/§12 no-op dispositions: execution is non-mutating ---------------------

// TestQueryNonMutation (§11/§12 evidence): query execution — including the
// trust stage, which enumerates and retrieves posture records — leaves the
// store population of every register class unchanged. No projection
// artefact, shadow field or record is ever created.
func TestQueryNonMutation(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedFixture(t, st, "fa-collection-positive-full.yaml")
	if _, err := st.Persist(trustPostureDoc(t, "fb-trust-posture-nm1", "asrt-positive-001", "Moderate", "Full", "Active")); err != nil {
		t.Fatalf("seed trust posture: %v", err)
	}
	e := newExecutor(t)

	before := map[string]int{}
	for class := range e.classFields {
		refs, err := st.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s: %v", class, err)
		}
		before[class] = len(refs)
	}

	for _, doc := range []string{
		"from:\n  - FA-ASSERTION\n  - FA-COLLECTION\nas: records\n",
		trustQueryDoc,
		"from:\n  - assertion://**\nwhere:\n  - fact status=Evidenced\nsort:\n  - id desc\nlimit: 0\nas: payloads\n",
	} {
		if _, err := e.Execute(st, []byte(doc)); err != nil {
			t.Fatalf("query execution: %v", err)
		}
	}

	for class, n := range before {
		refs, err := st.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s: %v", class, err)
		}
		if len(refs) != n {
			t.Fatalf("class %s population changed across query execution: %d → %d", class, n, len(refs))
		}
	}
}

// --- determinism (T-11 posture) ------------------------------------------------

// TestQueryDeterminism: identical requests over identical corpora render
// byte-identical payloads (the outcome carries no timestamp and no
// execution-identity field beyond the request digest).
func TestQueryDeterminism(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	if _, err := st.Persist(secondAssertionDoc(t)); err != nil {
		t.Fatalf("seed second assertion: %v", err)
	}
	seedFixture(t, st, "fa-collection-positive-full.yaml")
	e := newExecutor(t)
	doc := []byte(strings.Join([]string{
		"from:",
		"  - FA-COLLECTION",
		"  - FA-ASSERTION",
		"where:",
		"  - fact status=Evidenced",
		"sort:",
		"  - type asc",
		"  - id desc",
		"limit: 2",
		"as: references",
	}, "\n"))

	first, err := e.Execute(st, doc)
	if err != nil {
		t.Fatalf("first execution: %v", err)
	}
	for i := 0; i < 3; i++ {
		again, err := e.Execute(st, doc)
		if err != nil {
			t.Fatalf("repeat execution: %v", err)
		}
		if string(first) != string(again) {
			t.Fatalf("query outcome not deterministic:\n%s\nvs\n%s", first, again)
		}
	}
}

// TestQueryEmptyCorpus: an empty provider yields a deterministic empty
// outcome — count 0, results [], no denial (nothing was evaluated).
func TestQueryEmptyCorpus(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)
	o := executeOK(t, e, st, []byte("from:\n  - FA-ASSERTION\nas: references\n"))
	if o.Enumerated != 0 || o.Count != 0 || o.Visibility.Denied != 0 || len(o.Results) != 0 {
		t.Fatalf("empty corpus mismatch: %+v", o)
	}
}
