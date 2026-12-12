// Acceptance tests for the Pathfinder SDK read-plane closure (P3-2, P3-6 —
// AUTHORITY-ECOS-F-17-WS-G-OPERATOR-SURFACES-SERVICES-REALISATION-01).
//
// Every test exercises AT-1 (CLI result = SDK result) against the real built
// binaries over the same declared estate. Discovery doctrine of record is
// preserved without amendment: these tests assert the accepted Pathfinder
// semantics only — no test introduces, relies upon or verifies discovery
// influence (P3T-6).
package sdk

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// persistCollection persists the generated positive FA-COLLECTION fixture
// through the CLI persist surface and returns the collection identity of
// record.
func persistCollection(t *testing.T, root string) string {
	t.Helper()
	fixture, err := filepath.Abs(filepath.Join("..", "tests", "fixtures", "generated", "fa-collection-positive-full.yaml"))
	if err != nil {
		t.Fatalf("resolve collection fixture: %v", err)
	}
	mustCLI(t, "persist", "-provider", "filesystem", "-location", root, "-file", fixture)
	return "fa-collection-001"
}

// sprintfCount renders the CLI count-disclosure line of record for the
// declared survey totals.
func sprintfCount(total, shown int) string {
	return fmt.Sprintf("relationships involving the target: %d · shown after the declared filter: %d", total, shown)
}

// TestSDKPathfinderCollectionsCLIParity closes the collections parity gap:
// the SDK enumeration and the CLI rendering agree on the declared
// collections, their stewardship scope and their declared members — a
// zero-member collection discloses zero members on both surfaces, never a
// silent omission.
func TestSDKPathfinderCollectionsCLIParity(t *testing.T) {
	root := newEstate(t)
	colID := persistCollection(t, root)

	s := openSession(t, root)
	p, err := s.Pathfinder()
	if err != nil {
		t.Fatalf("sdk pathfinder open: %v", err)
	}
	cols, err := p.Collections()
	if err != nil {
		t.Fatalf("sdk pathfinder collections: %v", err)
	}
	if len(cols) != 1 {
		t.Fatalf("sdk collections = %d, want 1", len(cols))
	}
	cs := cols[0]
	if cs.Ref.Class != "FA-COLLECTION" || cs.Ref.ID != colID {
		t.Fatalf("collection ref = %s, want FA-COLLECTION/%s", cs.Ref, colID)
	}
	if cs.Collection.Scope != "Personal" {
		t.Fatalf("collection scope = %q, want Personal", cs.Collection.Scope)
	}
	if len(cs.Members) != 0 {
		t.Fatalf("zero-member collection disclosed %d members, want 0", len(cs.Members))
	}

	out := mustCLI(t, "pathfinder", "collections", "-provider", "filesystem", "-location", root)
	for _, want := range []string{
		"collections determined: 1",
		"collection FA-COLLECTION/" + colID,
		"members: 0",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("CLI pathfinder collections missing %q (output:\n%s)", want, out)
		}
	}
}

// TestSDKPathfinderTraverseCLIParity closes the traverse parity gap: the SDK
// traversal and the CLI rendering disclose the same hop set with the same
// relationship identity and the same termination posture. The dark cases
// demonstrate fail-closed refusal on both surfaces for an unknown start node
// and for an undeclared depth bound.
func TestSDKPathfinderTraverseCLIParity(t *testing.T) {
	root := newEstate(t)
	relID := mustRelate(t, root, "A1", "Supports", "A2")

	s := openSession(t, root)
	p, err := s.Pathfinder()
	if err != nil {
		t.Fatalf("sdk pathfinder open: %v", err)
	}
	// The declared depth of three exceeds the estate's single accepted edge,
	// so the frontier must terminate as a disclosed dead end before the
	// declared bound is exhausted.
	out, err := p.Traverse(TraversalRequest{StartID: "A1", Depth: 3})
	if err != nil {
		t.Fatalf("sdk pathfinder traverse: %v", err)
	}
	if len(out.Hops) != 1 {
		t.Fatalf("sdk traversal hops = %d, want 1", len(out.Hops))
	}
	hop := out.Hops[0]
	if hop.Relationship.Class != "FA-RELATIONSHIP" || hop.Relationship.ID != relID {
		t.Fatalf("hop relationship = %s, want FA-RELATIONSHIP/%s", hop.Relationship, relID)
	}
	if hop.From.String() != "FA-ASSERTION/A1" || hop.To.String() != "FA-ASSERTION/A2" {
		t.Fatalf("hop endpoints = %s to %s, want FA-ASSERTION/A1 to FA-ASSERTION/A2", hop.From, hop.To)
	}
	if hop.Rel.Type != "Supports" || hop.Reason == "" {
		t.Fatalf("hop disclosure incomplete: type %q reason %q", hop.Rel.Type, hop.Reason)
	}
	if !out.DeadEnd {
		t.Fatalf("frontier of a single-edge estate under a deeper declared bound must terminate as a dead end: %+v", out)
	}
	if out.DepthBound {
		t.Fatalf("declared depth 3 was not exhausted by a single-edge estate: %+v", out)
	}

	cliOut := mustCLI(t, "pathfinder", "traverse", "-provider", "filesystem", "-location", root, "-from", "A1", "-depth", "3")
	if !strings.Contains(cliOut, "hop [0] via FA-RELATIONSHIP/"+relID) {
		t.Fatalf("CLI traverse missing hop disclosure (output:\n%s)", cliOut)
	}
	if !strings.Contains(cliOut, "DEAD END") {
		t.Fatalf("CLI traverse missing dead-end termination disclosure (output:\n%s)", cliOut)
	}

	// Dark case: an unknown start node fails closed on both surfaces.
	if _, err := p.Traverse(TraversalRequest{StartID: "fa-assertion-never-persisted", Depth: 3}); err == nil {
		t.Fatalf("sdk traverse of unknown start must fail closed")
	}
	_, _, code := runCLI(t, "pathfinder", "traverse", "-provider", "filesystem", "-location", root, "-from", "fa-assertion-never-persisted", "-depth", "3")
	if code == 0 {
		t.Fatalf("CLI traverse of unknown start must exit non-zero")
	}

	// Dark case: an undeclared depth bound is refused fail-closed on both
	// surfaces (unbounded traversal is refused by design).
	if _, err := p.Traverse(TraversalRequest{StartID: "A1", Depth: 0}); err == nil {
		t.Fatalf("sdk traverse without a declared depth must fail closed")
	}
	_, _, code = runCLI(t, "pathfinder", "traverse", "-provider", "filesystem", "-location", root, "-from", "A1", "-depth", "0")
	if code == 0 {
		t.Fatalf("CLI traverse without a declared depth must exit non-zero")
	}
}

// TestSDKPathfinderExploreCLIParity closes the explore parity gap: the
// open-ended posture defaults the depth to the disclosed default of two and
// discloses the defaulting on both surfaces — never silently.
func TestSDKPathfinderExploreCLIParity(t *testing.T) {
	root := newEstate(t)
	mustRelate(t, root, "A1", "Supports", "A2")

	s := openSession(t, root)
	p, err := s.Pathfinder()
	if err != nil {
		t.Fatalf("sdk pathfinder open: %v", err)
	}
	out, err := p.Explore(ExploreRequest{SeedID: "A1"})
	if err != nil {
		t.Fatalf("sdk pathfinder explore: %v", err)
	}
	if !out.DepthDefaulted || out.Depth != 2 {
		t.Fatalf("explore defaulting = defaulted %v depth %d, want defaulted true depth 2", out.DepthDefaulted, out.Depth)
	}
	if out.Seed.String() != "FA-ASSERTION/A1" {
		t.Fatalf("explore seed = %s, want FA-ASSERTION/A1", out.Seed)
	}
	if out.Traversal == nil {
		t.Fatalf("explore disclosed no executed traversal")
	}

	cliOut := mustCLI(t, "pathfinder", "explore", "-provider", "filesystem", "-location", root, "-seed", "A1")
	if !strings.Contains(cliOut, "depth defaulted to 2") {
		t.Fatalf("CLI explore missing defaulting disclosure (output:\n%s)", cliOut)
	}
}

// TestSDKPathfinderSurveyCLIParity closes the relationships-survey parity
// gap: the SDK survey and the CLI rendering agree on the target, the total
// and shown counts, and the vocabulary grouping. Filtering discloses the
// shown-count delta on both surfaces and an outside-vocabulary filter value
// is refused fail-closed on both.
func TestSDKPathfinderSurveyCLIParity(t *testing.T) {
	root := newEstate(t)
	relID := mustRelate(t, root, "A1", "Supports", "A2")

	s := openSession(t, root)
	p, err := s.Pathfinder()
	if err != nil {
		t.Fatalf("sdk pathfinder open: %v", err)
	}
	survey, err := p.SurveyRelationships("A1", nil)
	if err != nil {
		t.Fatalf("sdk pathfinder relationships: %v", err)
	}
	if survey.Target.String() != "FA-ASSERTION/A1" {
		t.Fatalf("survey target = %s, want FA-ASSERTION/A1", survey.Target)
	}
	if survey.TotalCount == 0 || survey.TotalCount != survey.ShownCount {
		t.Fatalf("unfiltered survey counts = total %d shown %d, want shown == total > 0", survey.TotalCount, survey.ShownCount)
	}
	// The accepted relationship of record is disclosed under its declared
	// type, alongside the candidate and assertion chain records the relate
	// stewardship chain persisted.
	foundRel := false
	for _, g := range survey.Groups {
		for _, sr := range g.Relationships {
			if sr.Ref.ID == relID {
				foundRel = true
				if g.Type != "Supports" {
					t.Fatalf("relationship %s disclosed under type %q, want Supports", relID, g.Type)
				}
			}
		}
	}
	if !foundRel {
		t.Fatalf("survey groups %+v do not disclose the accepted relationship %s", survey.Groups, relID)
	}

	// Declared vocabulary filter: the filtered-out relationship is disclosed
	// through the shown-count delta, never silently dropped.
	filtered, err := p.SurveyRelationships("A1", []string{"Challenges"})
	if err != nil {
		t.Fatalf("sdk pathfinder relationships (filtered): %v", err)
	}
	if filtered.TotalCount != survey.TotalCount || filtered.ShownCount != 0 {
		t.Fatalf("filtered survey counts = total %d shown %d, want total %d shown 0", filtered.TotalCount, filtered.ShownCount, survey.TotalCount)
	}

	cliOut := mustCLI(t, "pathfinder", "relationships", "-provider", "filesystem", "-location", root, "-target", "A1")
	for _, want := range []string{
		"target: FA-ASSERTION/A1",
		"type Supports:",
		"FA-RELATIONSHIP/" + relID,
	} {
		if !strings.Contains(cliOut, want) {
			t.Fatalf("CLI pathfinder relationships missing %q (output:\n%s)", want, cliOut)
		}
	}
	// The CLI count disclosure and the SDK count disclosure agree.
	if !strings.Contains(cliOut, sprintfCount(survey.TotalCount, survey.ShownCount)) {
		t.Fatalf("CLI pathfinder relationships count disclosure disagrees with SDK counts %d/%d (output:\n%s)", survey.TotalCount, survey.ShownCount, cliOut)
	}

	filteredOut := mustCLI(t, "pathfinder", "relationships", "-provider", "filesystem", "-location", root, "-target", "A1", "-type", "Challenges")
	if !strings.Contains(filteredOut, sprintfCount(filtered.TotalCount, filtered.ShownCount)) {
		t.Fatalf("CLI filtered relationships count disclosure disagrees with SDK counts %d/%d (output:\n%s)", filtered.TotalCount, filtered.ShownCount, filteredOut)
	}

	// Dark case: an undeclared filter value refuses fail-closed on both
	// surfaces.
	if _, err := p.SurveyRelationships("A1", []string{"NoSuch"}); err == nil {
		t.Fatalf("sdk relationships survey with undeclared filter value must fail closed")
	}
	_, _, code := runCLI(t, "pathfinder", "relationships", "-provider", "filesystem", "-location", root, "-target", "A1", "-type", "NoSuch")
	if code == 0 {
		t.Fatalf("CLI relationships survey with undeclared filter value must exit non-zero")
	}
}

// TestSDKPathfinderExplainCLIParity closes the explain parity gap: the SDK
// reconstruction and the CLI rendering of one discovery session record agree
// on the session identity, the record-of-record reference and the result
// set. The record is never rewritten by either surface (VR-4). The dark case
// demonstrates fail-closed behaviour on both surfaces.
func TestSDKPathfinderExplainCLIParity(t *testing.T) {
	root := newEstate(t)
	sessionID := "pf-sdk-explain-001"
	mustCLI(t, "pathfinder", "discover", "-provider", "filesystem", "-location", root, "-id", sessionID)

	s := openSession(t, root)
	p, err := s.Pathfinder()
	if err != nil {
		t.Fatalf("sdk pathfinder open: %v", err)
	}
	ex, err := p.Explain(sessionID)
	if err != nil {
		t.Fatalf("sdk pathfinder explain: %v", err)
	}
	if ex.SessionID != sessionID {
		t.Fatalf("explained session = %q, want %q", ex.SessionID, sessionID)
	}
	if ex.Ref.Class != "FD-DISCOVERY-RESULT-RECORDS" || ex.Ref.ID != sessionID {
		t.Fatalf("record of record = %s, want FD-DISCOVERY-RESULT-RECORDS/%s", ex.Ref, sessionID)
	}
	if ex.Results != len(ex.Record.ResultReferences) {
		t.Fatalf("explained results = %d, record carries %d result references", ex.Results, len(ex.Record.ResultReferences))
	}
	if ex.Enumerated < ex.Results {
		t.Fatalf("enumerated %d < results %d — the enumeration of record can never undercount its results", ex.Enumerated, ex.Results)
	}

	cliOut := mustCLI(t, "pathfinder", "explain", "-provider", "filesystem", "-location", root, "-session", sessionID)
	for _, want := range []string{
		"session: " + sessionID,
		"record of record: FD-DISCOVERY-RESULT-RECORDS/" + sessionID,
	} {
		if !strings.Contains(cliOut, want) {
			t.Fatalf("CLI pathfinder explain missing %q (output:\n%s)", want, cliOut)
		}
	}
	if n := strings.Count(cliOut, "result ["); n != len(ex.Record.ResultReferences) {
		t.Fatalf("CLI explain renders %d results, record carries %d (output:\n%s)", n, len(ex.Record.ResultReferences), cliOut)
	}

	// Dark case: an unknown session identity fails closed on both surfaces.
	if _, err := p.Explain("pf-never-discovered"); err == nil {
		t.Fatalf("sdk explain of unknown session must fail closed")
	}
	_, _, code := runCLI(t, "pathfinder", "explain", "-provider", "filesystem", "-location", root, "-session", "pf-never-discovered")
	if code == 0 {
		t.Fatalf("CLI pathfinder explain of unknown session must exit non-zero")
	}
}
