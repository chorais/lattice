// B-8 Discovery unit tests (ECOS-F:6:2 T-1..T-8, T-13..T-15): request
// parsing, register-derived scope, pipeline execution over the filesystem
// provider, visibility gating, denial postures, evaluation-at-access
// discipline and canonical-ordering determinism.
package discovery

import (
	"os"
	"strings"
	"testing"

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
// fixture: a fresh identity with Visibility Classification Mesh. Mesh is a
// valid layer-1 classification marker (membership is not a closed set) and
// the B-7 Mesh reservation gate denies its access fail-closed.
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

// requestDoc renders a discovery request document.
func requestDoc(t *testing.T, id string, classes ...string) []byte {
	t.Helper()
	var b strings.Builder
	b.WriteString("request: " + id + "\n")
	b.WriteString("scope:\n  classes:\n")
	for _, c := range classes {
		b.WriteString("    - " + c + "\n")
	}
	return []byte(b.String())
}

// outcomeOf decodes an execution outcome payload.
func outcomeOf(t *testing.T, payload []byte) Outcome {
	t.Helper()
	var o Outcome
	if err := yaml.Unmarshal(payload, &o); err != nil {
		t.Fatalf("decode outcome: %v", err)
	}
	return o
}

// discoveryEnumeration returns the persisted discovery records.
func discoveryEnumeration(t *testing.T, st store.Store) []store.RecordRef {
	t.Helper()
	refs, err := st.Enumerate(discoveryRecordClass)
	if err != nil {
		t.Fatalf("enumerate discovery records: %v", err)
	}
	return refs
}

// newExecutor builds the executor or fails the test.
func newExecutor(t *testing.T) *Executor {
	t.Helper()
	e, err := NewExecutor()
	if err != nil {
		t.Fatalf("new discovery executor: %v", err)
	}
	return e
}

// --- T-1: request parsing -------------------------------------------------

func TestRequestParseValid(t *testing.T) {
	req, err := parseRequest(requestDoc(t, "disc-req-001", "FA-ASSERTION", "FA-COLLECTION"), map[string]bool{"Transient": true, "Persisted": true})
	if err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}
	if req.ID != "disc-req-001" || len(req.Classes) != 2 || req.Materialisation != "Transient" {
		t.Fatalf("parsed request mismatch: %+v", req)
	}
	req, err = parseRequest([]byte("request: disc-req-002\nscope:\n  classes:\n    - FA-ASSERTION\nmaterialisation: Persisted\n"), map[string]bool{"Persisted": true})
	if err != nil {
		t.Fatalf("valid request with materialisation rejected: %v", err)
	}
	if req.Materialisation != "Persisted" {
		t.Fatalf("materialisation default/override mismatch: %+v", req)
	}
}

func TestRequestParseMalformed(t *testing.T) {
	cases := []struct {
		name    string
		payload string
	}{
		{"not yaml", ":\n\t[[["},
		{"empty", ""},
		{"root not mapping", "just a scalar"},
		{"missing request", "scope:\n  classes:\n    - FA-ASSERTION\n"},
		{"empty request identity", "request: \"\"\nscope:\n  classes:\n    - FA-ASSERTION\n"},
		{"null request identity", "request: null\nscope:\n  classes:\n    - FA-ASSERTION\n"},
		{"unsafe request identity", "request: ../escape\nscope:\n  classes:\n    - FA-ASSERTION\n"},
		{"missing scope", "request: disc-req-003\n"},
		{"scope not mapping", "request: disc-req-003\nscope: classes\n"},
		{"scope empty classes", "request: disc-req-003\nscope:\n  classes: []\n"},
		{"classes not sequence", "request: disc-req-003\nscope:\n  classes: FA-ASSERTION\n"},
		{"empty class entry", "request: disc-req-003\nscope:\n  classes:\n    - \"\"\n"},
		{"duplicate class", "request: disc-req-003\nscope:\n  classes:\n    - FA-ASSERTION\n    - FA-ASSERTION\n"},
		{"duplicate request key", "request: a\nrequest: b\nscope:\n  classes:\n    - FA-ASSERTION\n"},
		{"duplicate scope key", "request: a\nscope:\n  classes:\n    - FA-ASSERTION\n  classes:\n    - FA-COLLECTION\n"},
		{"unknown key", "request: a\nscope:\n  classes:\n    - FA-ASSERTION\nextra: x\n"},
		{"unknown scope key", "request: a\nscope:\n  classes:\n    - FA-ASSERTION\n  from: x\n"},
		{"ia-04 from clause", "request: a\nfrom: FA-ASSERTION\nscope:\n  classes:\n    - FA-ASSERTION\n"},
		{"ia-04 using clause", "request: a\nusing: x\nscope:\n  classes:\n    - FA-ASSERTION\n"},
		{"ia-04 where clause", "request: a\nwhere: x\nscope:\n  classes:\n    - FA-ASSERTION\n"},
		{"bad materialisation", "request: a\nmaterialisation: Forever\nscope:\n  classes:\n    - FA-ASSERTION\n"},
		{"null materialisation", "request: a\nmaterialisation: null\nscope:\n  classes:\n    - FA-ASSERTION\n"},
	}
	enum := map[string]bool{"Transient": true}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseRequest([]byte(tc.payload), enum)
			if err == nil {
				t.Fatalf("malformed request accepted")
			}
			if !store.IsET1(err) {
				t.Fatalf("malformed request error is not ET-1: %v", err)
			}
		})
	}
}

// --- T-2: register-derived construction -----------------------------------

func TestExecutorDerivedFromRegister(t *testing.T) {
	e := newExecutor(t)
	want := map[string]bool{"FA-ASSERTION": true, "FA-RELATIONSHIP": true, "FA-ENGRAM": true, "FA-COLLECTION": true}
	if len(e.scopeSet) != len(want) {
		t.Fatalf("derived scope set %v does not match the ratified typed targets", e.scopeSet)
	}
	for c := range want {
		if !e.scopeSet[c] {
			t.Fatalf("scope set missing ratified target %s", c)
		}
	}
	for i := 1; i < len(e.scopeClasses); i++ {
		if e.scopeClasses[i-1] >= e.scopeClasses[i] {
			t.Fatalf("scope classes not canonically sorted: %v", e.scopeClasses)
		}
	}
	for _, m := range []string{"Transient", "Session", "Persisted", "Collection"} {
		if !e.materialisationEnum[m] {
			t.Fatalf("materialisation enum missing ratified value %s", m)
		}
	}
}

// --- T-2/T-3: end-to-end pipeline over the filesystem provider -------------

func TestDiscoveryEndToEnd(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedFixture(t, st, "fa-collection-positive-full.yaml")
	e := newExecutor(t)

	payload, err := e.Execute(st, requestDoc(t, "disc-e2e-001", "FA-COLLECTION", "FA-ASSERTION"))
	if err != nil {
		t.Fatalf("discovery execution: %v", err)
	}
	o := outcomeOf(t, payload)
	if o.Kind != "discovery" || o.Request != "disc-e2e-001" {
		t.Fatalf("outcome identity mismatch: %+v", o)
	}
	if o.Enumerated != 2 || o.Results != 2 || o.Evaluated != 2 || o.VisibilityDenied != 0 {
		t.Fatalf("outcome tallies mismatch: %+v", o)
	}
	if !o.RoundTripVerified {
		t.Fatalf("round-trip not verified")
	}
	// Canonical order: the requested classes were submitted out of order;
	// the results and the scope must still be canonical.
	want := []string{"FA-ASSERTION/asrt-positive-001", "FA-COLLECTION/fa-collection-001"}
	if len(o.ResultRefs) != 2 || o.ResultRefs[0] != want[0] || o.ResultRefs[1] != want[1] {
		t.Fatalf("result refs not in canonical order: %v", o.ResultRefs)
	}
	if len(o.ScopeClasses) != 2 || o.ScopeClasses[0] != "FA-ASSERTION" || o.ScopeClasses[1] != "FA-COLLECTION" {
		t.Fatalf("scope classes not canonically sorted: %v", o.ScopeClasses)
	}
	if o.OrderingDigest != OrderingDigest([]store.RecordRef{
		{Class: "FA-ASSERTION", ID: "asrt-positive-001"},
		{Class: "FA-COLLECTION", ID: "fa-collection-001"},
	}) {
		t.Fatalf("ordering digest does not match the canonical recomputation")
	}
	if o.RecordRef != "FD-DISCOVERY-RESULT-RECORDS/disc-e2e-001" {
		t.Fatalf("record ref mismatch: %s", o.RecordRef)
	}
	if o.GovernanceProposals < 1 {
		t.Fatalf("visibility governance proposals not tallied: %+v", o)
	}
	if o.SemanticObservations < 1 {
		t.Fatalf("semantic observations not tallied: %+v", o)
	}

	// The discovery record is a persisted runtime artefact: enumerable,
	// retrievable, byte-identical to the recorded digest and layer-1 valid.
	refs := discoveryEnumeration(t, st)
	if len(refs) != 1 || refs[0].String() != o.RecordRef {
		t.Fatalf("discovery record enumeration mismatch: %v", refs)
	}
	rec, err := st.Retrieve(refs[0])
	if err != nil {
		t.Fatalf("retrieve discovery record: %v", err)
	}
	if sha256Hex(rec) != o.RecordSHA256 {
		t.Fatalf("record sha mismatch")
	}
	if !strings.Contains(string(rec), "Materialisation Policy: Transient") {
		t.Fatalf("record missing default materialisation policy:\n%s", rec)
	}
	if !strings.Contains(string(rec), "discipline: VIS-EVAL-AT-ACCESS") ||
		!strings.Contains(string(rec), "Match Basis: scoped-enumeration") {
		t.Fatalf("record missing visibility/provenance surfaces:\n%s", rec)
	}
}

// --- T-5/T-6: visibility denial postures -----------------------------------

func TestDiscoveryVisibilityDenialMesh(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	if _, err := st.Persist(meshAssertionDoc(t)); err != nil {
		t.Fatalf("seed mesh assertion: %v", err)
	}
	e := newExecutor(t)

	payload, err := e.Execute(st, requestDoc(t, "disc-mesh-001", "FA-ASSERTION"))
	if err != nil {
		t.Fatalf("discovery execution: %v", err)
	}
	o := outcomeOf(t, payload)
	if o.Enumerated != 2 || o.VisibilityDenied != 1 || o.Results != 1 || o.Evaluated != 1 {
		t.Fatalf("mesh denial tallies mismatch: %+v", o)
	}
	if len(o.ResultRefs) != 1 || o.ResultRefs[0] != "FA-ASSERTION/asrt-positive-001" {
		t.Fatalf("admitted refs mismatch: %v", o.ResultRefs)
	}
	if o.Denial {
		t.Fatalf("per-record denial must not be a request denial")
	}
	// The denial is counted in the record's provenance filter trail,
	// content-free: the denied content is never identified.
	rec, err := st.Retrieve(store.RecordRef{Class: discoveryRecordClass, ID: "disc-mesh-001"})
	if err != nil {
		t.Fatalf("retrieve discovery record: %v", err)
	}
	if !strings.Contains(string(rec), "visibility_denied: 1") {
		t.Fatalf("record filter trail missing denial count:\n%s", rec)
	}
	if strings.Contains(string(rec), "asrt-mesh-001") {
		t.Fatalf("record identifies denied content:\n%s", rec)
	}
}

func TestDiscoveryGateRefusalDenied(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "fa-relationship-positive-full.yaml")
	seedFixture(t, st, "fa-engram-positive-full.yaml")
	e := newExecutor(t)

	for _, class := range []string{"FA-RELATIONSHIP", "FA-ENGRAM"} {
		payload, err := e.Execute(st, requestDoc(t, "disc-refusal-"+class, class))
		if err != nil {
			t.Fatalf("discovery execution (%s): %v", class, err)
		}
		o := outcomeOf(t, payload)
		if o.Enumerated != 1 || o.VisibilityDenied != 1 || o.Results != 0 || o.Evaluated != 0 {
			t.Fatalf("%s gate-refusal tallies mismatch: %+v", class, o)
		}
		if len(o.ResultRefs) != 0 {
			t.Fatalf("%s refused content admitted: %v", class, o.ResultRefs)
		}
	}
}

// --- T-5: out-of-scope content-free denial record ---------------------------

func TestDiscoveryOutOfScopeContentFreeDenial(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newExecutor(t)

	for _, tc := range []struct {
		name    string
		classes []string
	}{
		{"unknown class", []string{"FA-NOSUCH"}},
		{"unsafe class", []string{"../escape"}},
		{"mixed scope", []string{"FA-ASSERTION", "FA-RANKING-SELECTION-RECORDS"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload, err := e.Execute(st, requestDoc(t, "disc-denial-"+strings.ReplaceAll(tc.name, " ", "-"), tc.classes...))
			if err != nil {
				t.Fatalf("out-of-scope execution: %v", err)
			}
			o := outcomeOf(t, payload)
			if !o.Denial || o.DenialReason == "" {
				t.Fatalf("out-of-scope request not denied: %+v", o)
			}
			if o.Enumerated != 0 || o.Results != 0 || o.VisibilityDenied != 0 {
				t.Fatalf("denied request touched content: %+v", o)
			}
			if len(o.ResultRefs) != 0 {
				t.Fatalf("denial carried results: %v", o.ResultRefs)
			}
			rec, err := st.Retrieve(store.RecordRef{Class: discoveryRecordClass, ID: o.Request})
			if err != nil {
				t.Fatalf("retrieve denial record: %v", err)
			}
			if !strings.Contains(string(rec), "denial: content-free") {
				t.Fatalf("denial record missing content-free visibility context:\n%s", rec)
			}
			if !strings.Contains(string(rec), "Provenance: {}") {
				t.Fatalf("denial record provenance not content-free:\n%s", rec)
			}
		})
	}
}

// --- T-6: malformed request never persists ---------------------------------

func TestDiscoveryMalformedRequestNoRecord(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)
	_, err := e.Execute(st, []byte("request: disc-bad-001\nwhere: x\n"))
	if err == nil || !store.IsET1(err) {
		t.Fatalf("malformed request not ET-1: %v", err)
	}
	if refs := discoveryEnumeration(t, st); len(refs) != 0 {
		t.Fatalf("malformed request persisted a record: %v", refs)
	}
}

// --- T-7: identity collision posture ----------------------------------------

func TestDiscoveryIdentityCollision(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newExecutor(t)

	payload := requestDoc(t, "disc-collide-001", "FA-ASSERTION")
	if _, err := e.Execute(st, payload); err != nil {
		t.Fatalf("first execution: %v", err)
	}
	_, err := e.Execute(st, payload)
	if err == nil {
		t.Fatalf("re-execution of the same request identity did not collide")
	}
	if !store.IsET1(err) {
		t.Fatalf("identity collision is not ET-1: %v", err)
	}
	if refs := discoveryEnumeration(t, st); len(refs) != 1 {
		t.Fatalf("record population changed after collision: %v", refs)
	}
}

// --- T-8: evaluation at access, never cached --------------------------------

func TestDiscoveryEvaluationAtAccessNoCache(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	e := newExecutor(t)

	// Run 1: only the Standard assertion exists and is admitted.
	payload, err := e.Execute(st, requestDoc(t, "disc-nocache-001", "FA-ASSERTION"))
	if err != nil {
		t.Fatalf("run 1: %v", err)
	}
	o1 := outcomeOf(t, payload)
	if o1.Enumerated != 1 || o1.Results != 1 || o1.VisibilityDenied != 0 {
		t.Fatalf("run 1 tallies mismatch: %+v", o1)
	}

	// Runtime-state change: a NEW Mesh-classified assertion appears after
	// run 1. The executor holds no visibility state between executions, so
	// run 2 must evaluate the newly appeared record at access and deny it
	// fail-closed — evaluation at access, never cached (ADR-0133 D-3).
	if _, err := st.Persist(meshAssertionDoc(t)); err != nil {
		t.Fatalf("seed mesh assertion between runs: %v", err)
	}
	payload, err = e.Execute(st, requestDoc(t, "disc-nocache-002", "FA-ASSERTION"))
	if err != nil {
		t.Fatalf("run 2: %v", err)
	}
	o2 := outcomeOf(t, payload)
	if o2.Enumerated != 2 || o2.VisibilityDenied != 1 || o2.Results != 1 {
		t.Fatalf("run 2 did not evaluate the newly appeared record at access: %+v", o2)
	}
	if len(o2.ResultRefs) != 1 || o2.ResultRefs[0] != "FA-ASSERTION/asrt-positive-001" {
		t.Fatalf("run 2 admitted refs mismatch: %v", o2.ResultRefs)
	}
}

// --- T-13/T-14/T-15: canonical ordering determinism --------------------------

func TestDiscoveryDeterminism(t *testing.T) {
	st := newTestStore(t)
	seedFixture(t, st, "assertion-positive-full.yaml")
	seedFixture(t, st, "fa-collection-positive-full.yaml")
	seedFixture(t, st, "fa-relationship-positive-full.yaml")
	seedFixture(t, st, "fa-engram-positive-full.yaml")
	e := newExecutor(t)

	var first Outcome
	for i, id := range []string{"disc-det-001", "disc-det-002", "disc-det-003"} {
		payload, err := e.Execute(st, requestDoc(t, id, "FA-COLLECTION", "FA-ASSERTION", "FA-ENGRAM", "FA-RELATIONSHIP"))
		if err != nil {
			t.Fatalf("determinism run %d: %v", i+1, err)
		}
		o := outcomeOf(t, payload)
		if o.Enumerated != 4 || o.VisibilityDenied != 2 || len(o.ResultRefs) != 2 {
			t.Fatalf("run %d tallies mismatch: enumerated=%d denied=%d results=%v",
				i+1, o.Enumerated, o.VisibilityDenied, o.ResultRefs)
		}
		for j := 1; j < len(o.ResultRefs); j++ {
			if o.ResultRefs[j-1] >= o.ResultRefs[j] {
				t.Fatalf("run %d results not canonically ordered: %v", i+1, o.ResultRefs)
			}
		}
		if i == 0 {
			first = o
			continue
		}
		if o.OrderingDigest != first.OrderingDigest {
			t.Fatalf("run %d ordering digest diverged: %s vs %s", i+1, o.OrderingDigest, first.OrderingDigest)
		}
		if strings.Join(o.ResultRefs, "|") != strings.Join(first.ResultRefs, "|") {
			t.Fatalf("run %d result refs diverged: %v vs %v", i+1, o.ResultRefs, first.ResultRefs)
		}
		if o.VisibilityDenied != first.VisibilityDenied || o.SemanticObservations != first.SemanticObservations {
			t.Fatalf("run %d tallies diverged: %+v vs %+v", i+1, o, first)
		}
	}
}

func TestDiscoveryEmptyScopeResults(t *testing.T) {
	st := newTestStore(t)
	e := newExecutor(t)
	// No records seeded: an empty enumeration is a legitimate deterministic
	// outcome; the record persists with an empty (never null) result set.
	payload, err := e.Execute(st, requestDoc(t, "disc-empty-001", "FA-ASSERTION"))
	if err != nil {
		t.Fatalf("empty-scope execution: %v", err)
	}
	o := outcomeOf(t, payload)
	if o.Enumerated != 0 || o.Results != 0 || len(o.ResultRefs) != 0 {
		t.Fatalf("empty-scope tallies mismatch: %+v", o)
	}
	rec, err := st.Retrieve(store.RecordRef{Class: discoveryRecordClass, ID: "disc-empty-001"})
	if err != nil {
		t.Fatalf("retrieve empty-result record: %v", err)
	}
	if !strings.Contains(string(rec), "Result References: []") {
		t.Fatalf("empty result set not rendered as a sequence:\n%s", rec)
	}
}

// --- outcome digest helper ---------------------------------------------------

func TestOrderingDigestStability(t *testing.T) {
	empty := OrderingDigest(nil)
	if empty == "" || empty != OrderingDigest([]store.RecordRef{}) {
		t.Fatalf("empty digest unstable: %q vs %q", empty, OrderingDigest(nil))
	}
	refs := []store.RecordRef{{Class: "B", ID: "2"}, {Class: "A", ID: "1"}}
	sorted := append([]store.RecordRef{}, refs...)
	store.SortRecordRefs(sorted)
	if OrderingDigest(refs) == OrderingDigest(sorted) {
		t.Fatalf("digest does not depend on input order")
	}
	if OrderingDigest(sorted) != OrderingDigest([]store.RecordRef{{Class: "A", ID: "1"}, {Class: "B", ID: "2"}}) {
		t.Fatalf("digest not a function of the reference sequence")
	}
}
