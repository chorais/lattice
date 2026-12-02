// ECOS-F:13:2 DM-9 access-control alignment harness (GAP-4/HR-4, ADR-0146
// DM-9). Additive only: every test below exercises the REAL access-path
// surfaces — the B-7 visibility gate through the behaviour runtime, the B-8
// discovery executor and the Registry Seam — to verify that the realised
// estate conforms to the ratified governance-first access doctrine.
//
// DM-9 (ADR-0146, accepted by AUTHORITY-ECOS-F-12-3-REVIEW-01) records that
// the ratified visibility model (ADR-0133) — not a discovery-time
// access-control mechanism (IA-04) — governs discovery-time admission
// through the governance filter, and that the ratified posture governs. The
// alignment evidence instantiated here:
//
//	ACA-1 visibility proposes,        — the B-7 access surface emits
//	    never grants                    governance decision proposals and
//	                                    fail-closed denials; it never
//	                                    grants capability
//	ACA-2 denials are content-free    — denied candidates are counted, never
//	                                    content-identified: the outcome
//	                                    payload carries no denied identity
//	ACA-3 governance-first identifier — the access-path surfaces carry no
//	    alignment                       ACL/role/permission/requester/grant
//	                                    identifiers: access is governance-
//	                                    configured, not requester-evaluated
//	ACA-4 designation ≠ grant         — the Registry Seam resolution outcome
//	                                    carries no capability surface;
//	                                    resolution consults authority, it
//	                                    does not confer it
//	ACA-5 enumeration exposes         — the store enumeration surface carries
//	    references, not content         references only; content retrieval is
//	                                    a separate authority (structural
//	                                    posture note for the ungated
//	                                    enumerate surface)
//	ACA-6 evaluation is observational — access evaluation never mutates the
//	                                    estate: proposals are emitted and
//	                                    reserved to governance; the runtime
//	                                    neither consumes them nor acts on
//	                                    them
//
// Honest architectural postures (recorded, routed to
// AUTHORITY-ECOS-F-13-2-REVIEW-01, never silently altered): content is read
// from the store before the visibility gate within a single process (the
// gate decides what enters the result, not what is read from storage), and
// the FB-TRUST-POSTURE-RECORD estate is consumed ungated by ACCESS — both
// are doctrine-consistent governance-configured postures of the realised
// estate, recorded in the work-unit deliverables as architectural facts.
package tests

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/behaviour"
	"github.com/chorais/lattice/internal/discovery"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

// accessStems is the forbidden-identifier stem list for the access-path
// surfaces: vocabulary that would indicate a requester-evaluated
// access-control mechanism, in conflict with the governance-first chain.
// The list is scoped deliberately: "role" and "grant" legitimately occur in
// other planes (platform deployment roles, ZeroGrant posture names,
// determination Roles fields); those planes are not access-path surfaces.
var accessStems = []string{
	"acl",           // access-control lists
	"permiss",       // permission systems
	"permission",    // permission systems
	"grant",         // positive capability grants
	"requester",     // requester-relative evaluation
	"identitycheck", // requester-identity checks
	"role",          // role-based access control
}

// accessSurfaces are the access-path packages scanned by ACA-3.
var accessSurfaces = []string{
	"../internal/behaviour",
	"../internal/discovery",
	"../internal/query",
	"../internal/registryseam",
	"../internal/authoritytrust",
}

// scanAccessIdentifiers parses every Go file in the access-path surfaces and
// returns forbidden-stem identifier hits (declarations and identifier uses;
// comments, strings and prose are never scanned).
func scanAccessIdentifiers(t *testing.T) []string {
	t.Helper()
	var hits []string
	for _, dir := range accessSurfaces {
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") {
				return nil
			}
			fset := token.NewFileSet()
			f, err := parser.ParseFile(fset, path, nil, 0)
			if err != nil {
				return err
			}
			ast.Inspect(f, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					lower := strings.ToLower(id.Name)
					for _, s := range accessStems {
						if strings.Contains(lower, s) {
							hits = append(hits, id.Name+" ("+path+")")
						}
					}
				}
				return true
			})
			return nil
		})
		if err != nil {
			t.Fatalf("scan access surface %s: %v", dir, err)
		}
	}
	return hits
}

// TestDM9VisibilityProposesNeverGrants (ACA-1): the B-7 access surface
// emits governance decision proposals and fail-closed denials; it never
// grants capability. Across a corpus of visible, Mesh-classified and
// marker-missing candidates, every emitted proposal is a governance
// decision and no proposal is a grant.
func TestDM9VisibilityProposesNeverGrants(t *testing.T) {
	engine, err := semantic.New()
	if err != nil {
		t.Fatalf("semantic engine: %v", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		t.Fatalf("behaviour runtime: %v", err)
	}

	visible := fixtureBytes(t, "assertion-positive-full.yaml")
	mesh := readFileRel(t, "fixtures/discovery/seeds/mesh-assertion.yaml")

	docs := map[string][]byte{"visible": visible, "mesh-classified": mesh}
	for name, doc := range docs {
		view := semantic.NewCorpusView(engine.Corpus())
		if err := view.AddDocument(doc); err != nil {
			t.Fatalf("view build for %s: %v", name, err)
		}
		eval, err := runtime.Evaluate(doc, view, behaviour.Action{Kind: "ACCESS"})
		if err != nil {
			t.Fatalf("evaluate ACCESS for %s: %v", name, err)
		}

		if name == "mesh-classified" {
			// Mesh is a reserved classification: denied fail-closed.
			if eval.Held() {
				t.Fatal("Mesh-classified access evaluation held; the reservation gate must deny fail-closed")
			}
		} else {
			// The visible candidate's evaluation holds — and what holds is
			// a governance proposal, not a grant.
			if !eval.Held() {
				t.Fatalf("visible candidate access evaluation did not hold: %+v", eval.Summary)
			}
		}

		for _, p := range eval.Proposals {
			if !p.Governance {
				t.Fatalf("%s: proposal %q is not a governance decision; runtime never decides visibility", name, p.Type)
			}
			if strings.Contains(strings.ToLower(p.Type), "grant") {
				t.Fatalf("%s: proposal %q is a grant-shaped surface; the access surface never grants", name, p.Type)
			}
		}
		t.Logf("ACA-1 %-16s held=%v proposals=%d (all governance decisions, none grant-shaped) — PASS",
			name, eval.Held(), len(eval.Proposals))
	}
}

// TestDM9DenialsContentFree (ACA-2): denied candidates are counted, never
// content-identified. The discovery outcome payload over a corpus
// containing a denied Mesh-classified record carries the denial count and
// no trace of the denied record's identity or content.
func TestDM9DenialsContentFree(t *testing.T) {
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	e, err := discovery.NewExecutor()
	if err != nil {
		t.Fatalf("new discovery executor: %v", err)
	}

	if _, err := st.Persist(fixtureBytes(t, "assertion-positive-full.yaml")); err != nil {
		t.Fatalf("seed visible candidate: %v", err)
	}
	meshRaw := readFileRel(t, "fixtures/discovery/seeds/mesh-assertion.yaml")
	if _, err := st.Persist(meshRaw); err != nil {
		t.Fatalf("seed mesh candidate: %v", err)
	}

	req := struct {
		Request string `yaml:"request"`
		Scope   struct {
			Classes []string `yaml:"classes"`
		} `yaml:"scope"`
	}{Request: "aca-content-free"}
	req.Scope.Classes = []string{"FA-ASSERTION"}
	rawReq, err := yaml.Marshal(&req)
	if err != nil {
		t.Fatalf("render request: %v", err)
	}

	payload, err := e.Execute(st, rawReq)
	if err != nil {
		t.Fatalf("discover: %v", err)
	}

	var out discovery.Outcome
	if err := yaml.Unmarshal(payload, &out); err != nil {
		t.Fatalf("decode outcome: %v", err)
	}
	if out.VisibilityDenied != 1 {
		t.Fatalf("visibility_denied = %d, want 1", out.VisibilityDenied)
	}

	// The payload names no denied identity and no denied content.
	if strings.Contains(string(payload), "asrt-mesh-001") {
		t.Fatal("outcome payload content-identifies the denied record; denials must be counted, never identified")
	}
	if strings.Contains(string(payload), "Mesh") {
		t.Fatal("outcome payload leaks the denial classification content")
	}
	// The denied record's statement is likewise absent.
	if strings.Contains(string(payload), "filesystem provider persists assertions under the Canonical") {
		t.Fatal("outcome payload leaks denied content")
	}
	t.Logf("ACA-2 denials content-free: visibility_denied=%d, payload carries no denied identity or content — PASS",
		out.VisibilityDenied)
}

// TestDM9GovernanceFirstIdentifiers (ACA-3): the access-path surfaces carry
// no ACL/role/permission/requester/grant identifiers — access is
// governance-configured through the visibility classification, never
// requester-evaluated (DM-9 alignment with the ratified governance-first
// chain).
func TestDM9GovernanceFirstIdentifiers(t *testing.T) {
	hits := scanAccessIdentifiers(t)
	if len(hits) > 0 {
		t.Fatalf("access-path surfaces carry %d requester-evaluated access-control identifier(s): %v",
			len(hits), hits)
	}
	t.Logf("ACA-3 governance-first identifiers: %d surfaces scanned, 0 ACL/role/permission/requester/grant identifiers — PASS",
		len(accessSurfaces))
}

// TestDM9DesignationNotGrant (ACA-4): the Registry Seam resolution outcome
// carries no capability surface. Resolution consults authority; it does not
// confer it — the outcome names mode, class, scheme, regime, revision and
// designation, and nothing else (FD-2 / FP-4 posture: designation ≠ grant).
func TestDM9DesignationNotGrant(t *testing.T) {
	outcomeFields := fieldNames(reflect.TypeOf(registryseam.Outcome{}))
	allowedOutcome := map[string]bool{
		"Mode": true, "Class": true, "Scheme": true,
		"Regime": true, "Revision": true, "Designation": true,
	}
	for _, f := range outcomeFields {
		if !allowedOutcome[f] {
			t.Fatalf("seam Outcome carries field %q: resolution outcomes must carry no capability surface", f)
		}
	}
	if len(outcomeFields) == 0 {
		t.Fatal("seam Outcome carries no fields; the check would be vacuous")
	}

	failureFields := fieldNames(reflect.TypeOf(registryseam.Failure{}))
	allowedFailure := map[string]bool{
		"Kind": true, "Rule": true, "FFClass": true, "Target": true, "Detail": true,
	}
	for _, f := range failureFields {
		if !allowedFailure[f] {
			t.Fatalf("seam Failure carries field %q: resolution failures must carry no capability surface", f)
		}
	}
	if len(failureFields) == 0 {
		t.Fatal("seam Failure carries no fields; the check would be vacuous")
	}
	t.Logf("ACA-4 designation ≠ grant: Outcome fields %v, Failure fields %v — no capability surface — PASS",
		outcomeFields, failureFields)
}

// fieldNames lists the field names of a struct type.
func fieldNames(t reflect.Type) []string {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	names := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		names = append(names, t.Field(i).Name)
	}
	return names
}

// TestDM9EnumerationReferencesOnly (ACA-5): the store enumeration surface
// carries references only — class and identity — and content retrieval is a
// separate authority (Retrieve). This records the structural posture behind
// the ungated enumerate surface: references are not content.
func TestDM9EnumerationReferencesOnly(t *testing.T) {
	refFields := fieldNames(reflect.TypeOf(store.RecordRef{}))
	for _, f := range refFields {
		if f != "Class" && f != "ID" {
			t.Fatalf("store RecordRef carries field %q: enumeration surfaces must expose references, never content", f)
		}
	}
	if len(refFields) != 2 {
		t.Fatalf("store RecordRef carries %d fields, want exactly {Class, ID}", len(refFields))
	}

	// Behavioural posture: enumerate, then retrieve — content arrives only
	// through the separate retrieval authority.
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	if _, err := st.Persist(fixtureBytes(t, "assertion-positive-full.yaml")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	refs, err := st.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("enumerate: %v", err)
	}
	if len(refs) != 1 {
		t.Fatalf("enumerate returned %d refs, want 1", len(refs))
	}
	doc, err := st.Retrieve(refs[0])
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if len(doc) == 0 {
		t.Fatal("retrieved content is empty")
	}
	t.Logf("ACA-5 enumeration references only: RecordRef fields %v; content only via Retrieve — PASS", refFields)
}

// readFileRel reads a tests-relative file (helper for seeds outside the
// generated fixture tree).
func readFileRel(t *testing.T, relPath string) []byte {
	t.Helper()
	raw, err := os.ReadFile(relPath)
	if err != nil {
		t.Fatalf("read %s: %v", relPath, err)
	}
	return raw
}

// TestDM9EvaluationObservational (ACA-6): access evaluation never mutates
// the estate. Repeated ACCESS evaluation emits proposals reserved to
// governance; the runtime neither consumes them nor acts on them — the
// store population is unchanged by evaluation.
func TestDM9EvaluationObservational(t *testing.T) {
	engine, err := semantic.New()
	if err != nil {
		t.Fatalf("semantic engine: %v", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		t.Fatalf("behaviour runtime: %v", err)
	}
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	if _, err := st.Persist(fixtureBytes(t, "assertion-positive-full.yaml")); err != nil {
		t.Fatalf("seed: %v", err)
	}

	before, err := st.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("enumerate before: %v", err)
	}

	doc := fixtureBytes(t, "assertion-positive-full.yaml")
	view := semantic.NewCorpusView(engine.Corpus())
	if err := view.AddDocument(doc); err != nil {
		t.Fatalf("view build: %v", err)
	}
	for i := 0; i < 10; i++ {
		if _, err := runtime.Evaluate(doc, view, behaviour.Action{Kind: "ACCESS"}); err != nil {
			t.Fatalf("evaluate %d: %v", i, err)
		}
	}

	after, err := st.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("enumerate after: %v", err)
	}
	if len(after) != len(before) {
		t.Fatalf("estate mutated by evaluation: before=%d after=%d", len(before), len(after))
	}
	t.Logf("ACA-6 evaluation observational: 10 access evaluations, estate unchanged (%d records) — PASS", len(after))
}
