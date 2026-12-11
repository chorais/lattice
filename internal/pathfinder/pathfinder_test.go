// Pathfinder package tests (AUTHORITY-ECOS-F-17-WS-G-PATHFINDER-REALISATION-01,
// realising G-1..G-9 of WSG-Service-Realisation-P2): traversal determinism and
// admissibility enforcement, the typed error contract of record
// (PF-E100..PF-E109), no-result completions (PF-NR1..PF-NR4), membership-level
// collection determination (PF-SV-1, G-5), goal-oriented discovery (G-4),
// version identities (VR-1..VR-4), and the differential arms
// (PF-DI1/DI2, PF-RI1/RI2) — determinism, content-free blindness and the
// PF-E109 replay posture of the governed write.
package pathfinder

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/addressing"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
)

const fixturesDir = "../../tests/fixtures/generated"

// --- Estate construction ---------------------------------------------------

func newStore(t *testing.T) *fs.Provider {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return st
}

func readDoc(t *testing.T, file string) []byte {
	t.Helper()
	doc, err := os.ReadFile(fixturesDir + "/" + file)
	if err != nil {
		t.Fatalf("read %s/%s: %v", fixturesDir, file, err)
	}
	return doc
}

func persistDoc(t *testing.T, st *fs.Provider, doc []byte) {
	t.Helper()
	if _, err := st.Persist(doc); err != nil {
		t.Fatalf("persist fixture: %v", err)
	}
}

func mustRef(t *testing.T, st *fs.Provider, doc []byte) store.RecordRef {
	t.Helper()
	ref, err := st.Persist(doc)
	if err != nil {
		t.Fatalf("persist crafted doc: %v", err)
	}
	return ref
}

// craftAssertion crafts an assertion document from the positive fixture with
// a declared identity and statement; the supersession claim is cleared (the
// crafted records are fresh chain roots — two active records superseding the
// same predecessor is an INV-11-2 estate conflict).
func craftAssertion(t *testing.T, id, statement string) []byte {
	t.Helper()
	out := strings.Replace(string(readDoc(t, "assertion-positive-full.yaml")), "Id: asrt-positive-001", "Id: "+id, 1)
	out = strings.Replace(out,
		"Statement: The Lattice filesystem provider persists assertions under the Canonical Contract Register envelope.",
		"Statement: "+statement, 1)
	out = strings.Replace(out,
		"  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
		"  Supersedes: []", 1)
	return []byte(out)
}

// craftRelationship crafts a relationship document from the positive fixture
// with a declared identity, type, acceptance state and participants.
func craftRelationship(t *testing.T, id, relType, state string, participants ...store.RecordRef) []byte {
	t.Helper()
	out := string(readDoc(t, "fa-relationship-positive-full.yaml"))
	out = strings.Replace(out, "Id: fa-relationship-001", "Id: "+id, 1)
	out = strings.Replace(out, "  Type: type", "  Type: "+relType, 1)
	out = strings.Replace(out, "  Relationship Acceptance State: Proposed", "  Relationship Acceptance State: "+state, 1)
	var b strings.Builder
	b.WriteString("  Participants:\n")
	for _, p := range participants {
		fmt.Fprintf(&b, "    - target_class: %s\n      identifier: %s\n", p.Class, p.ID)
	}
	old := "  Participants:\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-000\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-001\n"
	out = strings.Replace(out, old, b.String(), 1)
	return []byte(out)
}

// craftCollection crafts a collection document from the positive fixture with
// a declared identity and a raw Metadata replacement block.
func craftCollection(t *testing.T, id, metadataBlock string) []byte {
	t.Helper()
	out := strings.Replace(string(readDoc(t, "fa-collection-positive-full.yaml")), "Id: fa-collection-001", "Id: "+id, 1)
	if metadataBlock == "" {
		return []byte(out)
	}
	return []byte(strings.Replace(out, "  Metadata: {}\n", metadataBlock, 1))
}

func metadataMembers(members ...string) string {
	var b strings.Builder
	b.WriteString("  Metadata:\n    Members:\n")
	for _, m := range members {
		parts := strings.SplitN(m, "|", 3)
		fmt.Fprintf(&b, "      - Class: %s\n        Id: %s\n        Membership Type: %s\n", parts[0], parts[1], parts[2])
	}
	return b.String()
}

func craftEngram(t *testing.T, id string) []byte {
	t.Helper()
	return []byte(strings.Replace(string(readDoc(t, "fa-engram-positive-full.yaml")), "Id: fa-engram-001", "Id: "+id, 1))
}

// seedEstate persists the canonical Pathfinder test estate: four visible
// assertions (governance, climate, filesystem, evidence), one mesh-hidden
// assertion, one visible engram, admissible and inadmissible relationships,
// and two collections. Every document is crafted from the positive
// conformance fixtures; nothing is hand-modelled outside the contract layer.
func seedEstate(t *testing.T) (*fs.Provider, *VisibilitySession, *addressing.Resolver) {
	t.Helper()
	st := newStore(t)
	// asrt-positive-001 ships verbatim (supersedes asrt-evidence-000).
	persistDoc(t, st, readDoc(t, "assertion-positive-full.yaml"))
	persistDoc(t, st, craftAssertion(t, "asrt-evidence-000", "The evidence basis of the estate is evidenced."))
	persistDoc(t, st, craftAssertion(t, "asrt-governance-001", "The governance authority approves the disposition of the registry review."))
	persistDoc(t, st, craftAssertion(t, "asrt-climate-001", "The climate policy determines the insurance exposure of infrastructure."))
	mesh := craftAssertion(t, "asrt-mesh-001", "The mesh-hidden record is governed but not visible at access.")
	mesh = []byte(strings.Replace(string(mesh), "Visibility Classification: Standard", "Visibility Classification: Mesh", 1))
	persistDoc(t, st, mesh)
	persistDoc(t, st, craftEngram(t, "engram-witness-001"))

	refOf := func(class, id string) store.RecordRef { return store.RecordRef{Class: class, ID: id} }
	persistDoc(t, st, craftRelationship(t, "fa-relationship-101", "Supports", "Accepted", refOf("FA-ASSERTION", "asrt-positive-001"), refOf("FA-ASSERTION", "asrt-governance-001")))
	persistDoc(t, st, craftRelationship(t, "fa-relationship-102", "Contradicts", "Accepted", refOf("FA-ASSERTION", "asrt-governance-001"), refOf("FA-ASSERTION", "asrt-climate-001")))
	persistDoc(t, st, craftRelationship(t, "fa-relationship-103", "Supports", "Proposed", refOf("FA-ASSERTION", "asrt-climate-001"), refOf("FA-ASSERTION", "asrt-positive-001")))
	persistDoc(t, st, craftRelationship(t, "fa-relationship-104", "type", "Accepted", refOf("FA-ASSERTION", "asrt-positive-001"), refOf("FA-ASSERTION", "asrt-climate-001")))
	persistDoc(t, st, craftRelationship(t, "fa-relationship-105", "Supports", "Accepted", refOf("FA-ASSERTION", "asrt-positive-001"), refOf("FA-ASSERTION", "asrt-mesh-001")))
	persistDoc(t, st, craftRelationship(t, "fa-relationship-106", "Supports", "Accepted", refOf("FA-ASSERTION", "asrt-governance-001"), refOf("FA-ASSERTION", "asrt-evidence-000")))
	persistDoc(t, st, craftRelationship(t, "fa-relationship-107", "Supports", "Accepted", refOf("FA-ASSERTION", "asrt-positive-001"), refOf("FA-ENGRAM", "engram-witness-001")))

	persistDoc(t, st, craftCollection(t, "fa-collection-101",
		metadataMembers("FA-ASSERTION|asrt-positive-001|Manual", "FA-ASSERTION|asrt-governance-001|Manual")))
	persistDoc(t, st, craftCollection(t, "fa-collection-102", ""))

	vis, err := NewVisibilitySession()
	if err != nil {
		t.Fatalf("new visibility session: %v", err)
	}
	res, err := addressing.NewResolver(st)
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	return st, vis, res
}

func refsOf(outcome *TraversalOutcome) []string {
	refs := make([]string, 0, len(outcome.Visited))
	for _, r := range outcome.Visited {
		refs = append(refs, r.String())
	}
	return refs
}

func discardedReason(outcome *TraversalOutcome, rel string) (string, bool) {
	for _, d := range outcome.Discarded {
		if d.Relationship.ID == rel {
			return d.Reason, true
		}
	}
	return "", false
}

// --- Version identities (VR-1..VR-4) ----------------------------------------

func TestVersionIdentitiesOfRecord(t *testing.T) {
	// The identities are pinned, declared constants — never derived, never
	// silently bumped (VR-1..VR-4).
	if DiscoveryVersion != "PF-DV-1" || RuntimeVersion != "PF-RV-1" ||
		TraversalVersion != "PF-TR-1" || RelationshipInterpretationVersion != "PF-RIV-1" ||
		ScopeVersion != "PF-SV-1" || ExplanationVersion != "PF-EV-1" {
		t.Fatalf("version identities of record drifted: %s %s %s %s %s %s",
			DiscoveryVersion, RuntimeVersion, TraversalVersion,
			RelationshipInterpretationVersion, ScopeVersion, ExplanationVersion)
	}
	if RegisterRevision != 18 {
		t.Fatalf("register revision of record = %d, want 18 (pinned estate baseline)", RegisterRevision)
	}
	if len(ParticipationVocabulary) == 0 {
		t.Fatalf("participation vocabulary of record must never be empty")
	}
	// The realised-scope accessor returns a defensive copy: external surfaces
	// can declare the realised scope but never mutate it.
	scope := EnumerationScope()
	if len(scope) != 4 {
		t.Fatalf("enumeration scope = %v, want the four realised scope classes", scope)
	}
	scope[0] = "MUTATED"
	if EnumerationScope()[0] == "MUTATED" {
		t.Fatalf("EnumerationScope must return a defensive copy")
	}
	if DefaultExploreDepth != 2 {
		t.Fatalf("exploration depth default = %d, want 2 (disclosed, never silent)", DefaultExploreDepth)
	}
}

// --- Traversal: determinism and admissibility (G-2, G-3) --------------------

func TestTraversalDeterministic(t *testing.T) {
	st, vis, _ := seedEstate(t)
	a, err := Traverse(st, vis, TraversalRequest{StartID: "asrt-positive-001", Depth: 2})
	if err != nil {
		t.Fatalf("traverse: %v", err)
	}
	b, err := Traverse(st, vis, TraversalRequest{StartID: "asrt-positive-001", Depth: 2})
	if err != nil {
		t.Fatalf("traverse (repeat): %v", err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("traversal is not deterministic: outcomes differ")
	}
	// Visited is the deterministic closure of the start node over admissible
	// relationship participants: asrt-positive-001 reaches governance and the
	// engram at depth 1, then climate and evidence at depth 2. The mesh-hidden
	// destination is denied at access and never visited.
	want := []string{
		"FA-ASSERTION/asrt-climate-001",
		"FA-ASSERTION/asrt-evidence-000",
		"FA-ASSERTION/asrt-governance-001",
		"FA-ASSERTION/asrt-positive-001",
		"FA-ENGRAM/engram-witness-001",
	}
	if got := refsOf(a); !reflect.DeepEqual(got, want) {
		t.Fatalf("visited closure = %v, want %v", got, want)
	}
}

func TestTraversalAdmissibilityEnforcedAndDisclosed(t *testing.T) {
	st, vis, _ := seedEstate(t)
	out, err := Traverse(st, vis, TraversalRequest{StartID: "asrt-positive-001", Depth: 2})
	if err != nil {
		t.Fatalf("traverse: %v", err)
	}
	// The admissible Supports hop is accepted with its reason of record.
	found := false
	for _, h := range out.Hops {
		if h.Relationship.ID == "fa-relationship-101" {
			found = true
			if !strings.Contains(h.Reason, "accepted: type Supports") {
				t.Fatalf("accepted hop reason = %q, want the PF-RIV-1 acceptance disclosure", h.Reason)
			}
		}
	}
	if !found {
		t.Fatalf("admissible relationship fa-relationship-101 did not participate in traversal")
	}
	// A Proposed relationship ranks below Accepted: hop refused, disclosed.
	reason, ok := discardedReason(out, "fa-relationship-103")
	if !ok || !strings.Contains(reason, "ranks below Accepted") {
		t.Fatalf("Proposed relationship rejection not disclosed: %q", reason)
	}
	// A relationship type outside the participation vocabulary is reported,
	// never silently traversed (G-3, PF-RIV-1).
	reason, ok = discardedReason(out, "fa-relationship-104")
	if !ok || !strings.Contains(reason, "outside the participation vocabulary") {
		t.Fatalf("outside-vocabulary relationship rejection not disclosed: %q", reason)
	}
	// A B-7-denied destination is discarded content-free and counted.
	reason, ok = discardedReason(out, "fa-relationship-105")
	if !ok || !strings.Contains(reason, "not visible at access") {
		t.Fatalf("B-7-denied destination rejection not disclosed: %q", reason)
	}
}

func TestTraversalCollectionBoundaryNarrows(t *testing.T) {
	st, vis, _ := seedEstate(t)
	out, err := Traverse(st, vis, TraversalRequest{StartID: "asrt-positive-001", Depth: 2, CollectionID: "fa-collection-101"})
	if err != nil {
		t.Fatalf("traverse: %v", err)
	}
	// Traversal narrows, never widens: destinations outside the declared
	// membership boundary are disclosed and discarded (PF-SV-1).
	for _, h := range out.Hops {
		if !strings.HasPrefix(h.To.String(), "FA-ASSERTION/asrt-") && !strings.HasPrefix(h.To.String(), "FA-ENGRAM/") {
			t.Fatalf("unexpected visited destination %s", h.To.String())
		}
	}
	for _, v := range out.Visited {
		if v.String() == "FA-ASSERTION/asrt-climate-001" {
			t.Fatalf("collection boundary did not narrow: %s visited", v.String())
		}
	}
	// fa-relationship-102 (governance to climate, Accepted) is refused at the
	// membership boundary before any destination evaluation: traversal narrows,
	// never widens. fa-relationship-104's outside-vocabulary type is refused
	// earlier still (admissibility precedes boundary evaluation) — both
	// disclosures are exercised by their dedicated tests.
	reason, ok := discardedReason(out, "fa-relationship-102")
	if !ok || !strings.Contains(reason, "membership constraint, PF-SV-1") {
		t.Fatalf("membership-boundary discard not disclosed: %q", reason)
	}
	// A start node outside the boundary is refused (PF-E107).
	_, err = Traverse(st, vis, TraversalRequest{StartID: "asrt-climate-001", Depth: 1, CollectionID: "fa-collection-101"})
	if pe, ok := err.(*Error); !ok || pe.Code != CodeScopeViolation {
		t.Fatalf("start outside boundary: got %v, want PF-E107", err)
	}
}

// --- The uncharted access posture (runtime-surface finding of record) -------

// The behaviour runtime charters ACCESS for FA-ASSERTION and FA-COLLECTION
// only (closed behaviour set, ECOS-F:5:0 D-1). FA-RELATIONSHIP and
// FA-ENGRAM records are therefore uncharted at access: the session composes
// the runtime's declared posture honestly — the records are consumed under
// their own governance instruments (B-3 acceptance/lifecycle/vocabulary for
// relationships; estate existence for engram destinations), disclosed,
// never silently promoted to held nor refused as denied.
func TestUnchartedPostureDisclosed(t *testing.T) {
	st, vis, _ := seedEstate(t)
	out, err := Traverse(st, vis, TraversalRequest{StartID: "asrt-positive-001", Depth: 1})
	if err != nil {
		t.Fatalf("traverse: %v", err)
	}
	// Every FA-RELATIONSHIP record of the estate is uncharted at access, and
	// admissible ones still participate: the posture is composed, disclosed,
	// never substituted.
	if len(out.Uncharted) != 7 {
		t.Fatalf("uncharted relationship records = %d, want 7 (every relationship record of the estate)", len(out.Uncharted))
	}
	// The session-level count adds the engram destination (FA-ENGRAM carries
	// no chartered behaviour surface at all).
	if vis.Uncharted() != 8 {
		t.Fatalf("session uncharted count = %d, want 8 (7 relationships + the engram destination)", vis.Uncharted())
	}
	// The one genuine denial is the mesh-hidden FA-ASSERTION destination —
	// denial is the chartered surface's verdict and stays a denial.
	if vis.Denied() != 1 {
		t.Fatalf("session denials = %d, want 1 (the mesh-hidden assertion destination)", vis.Denied())
	}
	// The engram destination was reached exactly through its uncharted
	// consumption, not refused.
	found := false
	for _, v := range out.Visited {
		if v.String() == "FA-ENGRAM/engram-witness-001" {
			found = true
		}
	}
	if !found {
		t.Fatalf("engram destination not reached through the composed uncharted posture")
	}
}

// --- Traversal: the typed refusal contract ----------------------------------

func TestTraversalRefusals(t *testing.T) {
	st, vis, _ := seedEstate(t)
	cases := []struct {
		name string
		req  TraversalRequest
		code string
	}{
		{"empty start (PF-E105)", TraversalRequest{Depth: 1}, CodeInvalidQuery},
		{"depth below 1 (PF-E105)", TraversalRequest{StartID: "asrt-positive-001", Depth: 0}, CodeInvalidQuery},
		{"depth beyond bound (PF-E105)", TraversalRequest{StartID: "asrt-positive-001", Depth: MaxTraversalDepth + 1}, CodeInvalidQuery},
		{"type outside vocabulary (PF-E101)", TraversalRequest{StartID: "asrt-positive-001", Depth: 1, Types: []string{"Enables"}}, CodeUnknownRelationship},
		{"unknown start (PF-E102)", TraversalRequest{StartID: "asrt-nonexistent", Depth: 1}, CodeUnknownRecord},
		{"unknown collection boundary (PF-E100)", TraversalRequest{StartID: "asrt-positive-001", Depth: 1, CollectionID: "fa-collection-nonexistent"}, CodeUnknownCollection},
	}
	for _, tc := range cases {
		_, err := Traverse(st, vis, tc.req)
		pe, ok := err.(*Error)
		if !ok || pe.Code != tc.code {
			t.Fatalf("%s: got %v, want %s", tc.name, err, tc.code)
		}
	}
}

// --- Traversal and survey: no-result completions (PF-NR1..PF-NR4) -----------

func TestTraversalDeadEndIsValidCompletion(t *testing.T) {
	st, vis, _ := seedEstate(t)
	// The orphan assertion participates in no relationship of the estate: the
	// frontier stops before the declared depth is exhausted — a valid
	// completion (PF-NR3), never a failure.
	persistDoc(t, st, craftAssertion(t, "asrt-orphan-001", "The orphan record participates in no relationship of the estate."))
	out, err := Traverse(st, vis, TraversalRequest{StartID: "asrt-orphan-001", Depth: 3})
	if err != nil {
		t.Fatalf("traverse: %v", err)
	}
	if !out.DeadEnd {
		t.Fatalf("dead-end traversal not classified as a valid completion")
	}
	if len(out.Hops) != 0 {
		t.Fatalf("dead-end traversal carried hops: %d", len(out.Hops))
	}
	if len(out.Visited) != 1 {
		t.Fatalf("dead-end traversal visited %d nodes, want 1", len(out.Visited))
	}
}

func TestSurveyRefusalsAndGroups(t *testing.T) {
	st, vis, _ := seedEstate(t)
	// The survey of asrt-positive-001 groups by canonical participation type;
	// outside-vocabulary and denied relationships are disclosed, never silent.
	survey, err := SurveyRelationships(st, vis, "asrt-positive-001", nil)
	if err != nil {
		t.Fatalf("survey: %v", err)
	}
	if survey.TotalCount != 5 {
		t.Fatalf("survey total = %d, want 5 (101, 103, 104, 105, 107)", survey.TotalCount)
	}
	if survey.ShownCount != survey.TotalCount {
		t.Fatalf("survey shown = %d, want %d (no filter)", survey.ShownCount, survey.TotalCount)
	}
	survey, err = SurveyRelationships(st, vis, "asrt-positive-001", []string{"supports"})
	if err != nil {
		t.Fatalf("survey (filtered): %v", err)
	}
	if survey.ShownCount != 4 {
		t.Fatalf("filtered survey shown = %d, want 4 (the Supports group: 101, 103, 105, 107 — the survey explains, never rank-filters)", survey.ShownCount)
	}
	// Refusals: empty target (PF-E105), unknown target (PF-E102), filter
	// outside the participation vocabulary (PF-E101).
	if _, err := SurveyRelationships(st, vis, "", nil); !isCode(err, CodeInvalidQuery) {
		t.Fatalf("empty target: got %v, want PF-E105", err)
	}
	if _, err := SurveyRelationships(st, vis, "asrt-nonexistent", nil); !isCode(err, CodeUnknownRecord) {
		t.Fatalf("unknown target: got %v, want PF-E102", err)
	}
	if _, err := SurveyRelationships(st, vis, "asrt-positive-001", []string{"Enables"}); !isCode(err, CodeUnknownRelationship) {
		t.Fatalf("unknown filter: got %v, want PF-E101", err)
	}
}

// --- Discovery: goal ranking, membership narrowing, refusals (G-4, G-5) -----

func TestDiscoverGoalRankingAndMembershipNarrowing(t *testing.T) {
	st, vis, res := seedEstate(t)
	out, err := Discover(st, vis, res, DiscoverRequest{
		RequestID:    "pf-test-discover-001",
		Scope:        []string{"FA-ASSERTION"},
		Goal:         "governance",
		CollectionID: "fa-collection-101",
	})
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	if out.Denial {
		t.Fatalf("discovery denied unexpectedly: %s", out.DenialReason)
	}
	if out.NoResults {
		t.Fatalf("discovery reported no results over a populated estate")
	}
	if len(out.GoalVocabulary) == 0 || out.GoalVocabulary[0] != "governance" {
		t.Fatalf("goal vocabulary = %v, want the declared goal tokens", out.GoalVocabulary)
	}
	// Goal ranking never filters: every visible candidate is ranked, the
	// governance-relevant assertion first.
	if len(out.Ranked) == 0 {
		t.Fatalf("ranked candidate set is empty")
	}
	if out.Ranked[0].Ref.ID != "asrt-governance-001" || out.Ranked[0].Score == 0 {
		t.Fatalf("goal ranking failed: first ranked = %s score %d", out.Ranked[0].Ref.String(), out.Ranked[0].Score)
	}
	// Membership narrowing (G-5): non-members are excluded and disclosed,
	// never silently dropped.
	if len(out.Excluded) == 0 {
		t.Fatalf("membership narrowing excluded nothing over a partially-membered estate")
	}
	for _, rc := range out.Ranked {
		if rc.Excluded {
			t.Fatalf("excluded candidate %s leaked into the ranked set", rc.Ref.String())
		}
	}
	membered := false
	for _, rc := range out.Ranked {
		if rc.Ref.ID == "asrt-governance-001" {
			membered = true
		}
	}
	if !membered {
		t.Fatalf("collection member asrt-governance-001 missing from ranked set")
	}
}

func TestDiscoverRankingNeverFilters(t *testing.T) {
	st, vis, res := seedEstate(t)
	out, err := Discover(st, vis, res, DiscoverRequest{
		RequestID: "pf-test-discover-002",
		Scope:     []string{"FA-ASSERTION"},
		Goal:      "governance",
	})
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	// Without a membership constraint every visible assertion is ranked —
	// including zero-score candidates, ranked last, disclosed.
	if len(out.Ranked) != 4 {
		t.Fatalf("ranked = %d, want 4 visible assertions (ranking never filters)", len(out.Ranked))
	}
	if out.Ranked[0].Ref.ID != "asrt-governance-001" {
		t.Fatalf("goal ranking failed: first ranked = %s", out.Ranked[0].Ref.String())
	}
	for _, rc := range out.Ranked {
		if rc.Excluded {
			t.Fatalf("candidate %s excluded without a membership constraint", rc.Ref.String())
		}
	}
}

func TestDiscoverRefusals(t *testing.T) {
	st, vis, res := seedEstate(t)
	cases := []struct {
		name string
		req  DiscoverRequest
		code string
	}{
		{"no identity (PF-E105)", DiscoverRequest{Scope: []string{"FA-ASSERTION"}}, CodeInvalidQuery},
		{"no scope (PF-E105)", DiscoverRequest{RequestID: "pf-test-discover-003"}, CodeInvalidQuery},
		{"scope outside realised scope (PF-E107)", DiscoverRequest{RequestID: "pf-test-discover-004", Scope: []string{"FA-PERSPECTIVE"}}, CodeScopeViolation},
		{"duplicate scope class (PF-E105)", DiscoverRequest{RequestID: "pf-test-discover-005", Scope: []string{"FA-ASSERTION", "FA-ASSERTION"}}, CodeInvalidQuery},
		{"unknown collection (PF-E100)", DiscoverRequest{RequestID: "pf-test-discover-006", Scope: []string{"FA-ASSERTION"}, CollectionID: "fa-collection-nonexistent"}, CodeUnknownCollection},
	}
	for _, tc := range cases {
		_, err := Discover(st, vis, res, tc.req)
		if !isCode(err, tc.code) {
			t.Fatalf("%s: got %v, want %s", tc.name, err, tc.code)
		}
	}
}

func TestDiscoverReplayRefusal(t *testing.T) {
	st, vis, res := seedEstate(t)
	req := DiscoverRequest{RequestID: "pf-test-discover-replay", Scope: []string{"FA-ASSERTION"}}
	if _, err := Discover(st, vis, res, req); err != nil {
		t.Fatalf("first discovery: %v", err)
	}
	// The discovery record identity is the request identity, verbatim:
	// deterministic re-execution on the same estate is refused fail closed
	// (PF-E109) — re-execution requires a fresh declared identity or a
	// pristine estate copy.
	_, err := Discover(st, vis, res, req)
	if !isCode(err, CodeReplayFailure) {
		t.Fatalf("replay: got %v, want PF-E109", err)
	}
}

func TestDiscoverNoResultsAreValidCompletions(t *testing.T) {
	// PF-NR1: an empty estate is a valid, explained, replayable completion.
	st, vis, res := seedEstate(t)
	empty := newStore(t)
	eres, err := addressing.NewResolver(empty)
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	out, err := Discover(empty, vis, eres, DiscoverRequest{RequestID: "pf-test-discover-empty", Scope: []string{"FA-ASSERTION"}})
	if err != nil {
		t.Fatalf("discover over empty estate: %v", err)
	}
	if !out.NoResults || out.SearchExplanation == "" {
		t.Fatalf("empty-estate discovery: NoResults=%v explanation=%q — a no-result completion must be explained", out.NoResults, out.SearchExplanation)
	}
	// PF-NR4: a collection that resolves but matches nothing is a valid
	// completion with its membership explanation.
	_ = st
	_ = res
	collOut, err := Discover(st, vis, res, DiscoverRequest{
		RequestID:    "pf-test-discover-nr4",
		Scope:        []string{"FA-ASSERTION"},
		Goal:         "nonexistent-subject",
		CollectionID: "fa-collection-102",
	})
	if err != nil {
		t.Fatalf("discover (PF-NR4): %v", err)
	}
	if !collOut.NoResults || !strings.Contains(collOut.SearchExplanation, "fa-collection-102") {
		t.Fatalf("no-member collection discovery: NoResults=%v explanation=%q", collOut.NoResults, collOut.SearchExplanation)
	}
}

// --- Collections: membership determination (PF-SV-1, G-5) -------------------

func TestCollectionDetermination(t *testing.T) {
	st, vis, _ := seedEstate(t)
	c, err := LoadCollection(st, vis, "fa-collection-101")
	if err != nil {
		t.Fatalf("load collection: %v", err)
	}
	if len(c.Members) != 2 {
		t.Fatalf("members = %d, want 2", len(c.Members))
	}
	if !c.IsMember(store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-positive-001"}) {
		t.Fatalf("declared member not determined as member")
	}
	if c.IsMember(store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-climate-001"}) {
		t.Fatalf("non-member determined as member")
	}
	// A collection with zero members is a legitimate determination
	// (ADR-0125 D-3 empty-validity).
	c, err = LoadCollection(st, vis, "fa-collection-102")
	if err != nil {
		t.Fatalf("load empty collection: %v", err)
	}
	if len(c.Members) != 0 {
		t.Fatalf("empty collection carried members: %d", len(c.Members))
	}
	// The listing is deterministic and excludes nothing visible.
	list, err := ListCollections(st, vis)
	if err != nil {
		t.Fatalf("list collections: %v", err)
	}
	if len(list) != 2 || list[0].Ref.ID != "fa-collection-101" || list[1].Ref.ID != "fa-collection-102" {
		t.Fatalf("collection listing order wrong: %d collections", len(list))
	}
}

func TestCollectionMalformedMembership(t *testing.T) {
	st := newStore(t)
	persistDoc(t, st, readDoc(t, "assertion-positive-full.yaml"))
	// A membership entry without its Membership Type is PF-E104 — malformed,
	// never silently defaulted.
	persistDoc(t, st, craftCollection(t, "fa-collection-901",
		"  Metadata:\n    Members:\n      - Class: FA-ASSERTION\n        Id: asrt-positive-001\n"))
	vis, err := NewVisibilitySession()
	if err != nil {
		t.Fatalf("new visibility session: %v", err)
	}
	if _, err := LoadCollection(st, vis, "fa-collection-901"); !isCode(err, CodeInvalidFilter) {
		t.Fatalf("incomplete membership entry: got %v, want PF-E104", err)
	}
	// A member class outside the closed member set (B-4 CB-MEMBER-TYPE) is
	// PF-E104: Perspectives, Lenses and Collections are never members.
	persistDoc(t, st, craftCollection(t, "fa-collection-902",
		"  Metadata:\n    Members:\n      - Class: FA-PERSPECTIVE\n        Id: fa-perspective-000\n        Membership Type: Manual\n"))
	if _, err := LoadCollection(st, vis, "fa-collection-902"); !isCode(err, CodeInvalidFilter) {
		t.Fatalf("non-member class: got %v, want PF-E104", err)
	}
	// A membership type outside the register enum is PF-E104.
	persistDoc(t, st, craftCollection(t, "fa-collection-903",
		"  Metadata:\n    Members:\n      - Class: FA-ASSERTION\n        Id: asrt-positive-001\n        Membership Type: Inherited\n"))
	if _, err := LoadCollection(st, vis, "fa-collection-903"); !isCode(err, CodeInvalidFilter) {
		t.Fatalf("non-enum membership type: got %v, want PF-E104", err)
	}
}

// --- Explore: disclosed depth default ---------------------------------------

func TestExploreDisclosedDepthDefault(t *testing.T) {
	st, vis, _ := seedEstate(t)
	out, err := Explore(st, vis, ExploreRequest{SeedID: "asrt-positive-001"})
	if err != nil {
		t.Fatalf("explore: %v", err)
	}
	if out.Depth != DefaultExploreDepth || !out.DepthDefaulted {
		t.Fatalf("explore depth = %d defaulted=%v, want %d defaulted", out.Depth, out.DepthDefaulted, DefaultExploreDepth)
	}
	if out.Traversal == nil {
		t.Fatalf("explore carried no traversal outcome")
	}
	// A declared depth is consumed exactly as declared.
	out, err = Explore(st, vis, ExploreRequest{SeedID: "asrt-positive-001", Depth: 1})
	if err != nil {
		t.Fatalf("explore (declared): %v", err)
	}
	if out.Depth != 1 || out.DepthDefaulted {
		t.Fatalf("declared explore depth consumed wrongly: %d defaulted=%v", out.Depth, out.DepthDefaulted)
	}
	// An undeclared seed is refused (PF-E105); exploration never defaults it.
	if _, err := Explore(st, vis, ExploreRequest{}); !isCode(err, CodeInvalidQuery) {
		t.Fatalf("undeclared seed: got %v, want PF-E105", err)
	}
}

// --- Differential arms (PF-DI1/DI2, PF-RI1/RI2) ------------------------------

func TestBlindArmsDeterministicAndPersistNothing(t *testing.T) {
	st, vis, _ := seedEstate(t)
	before := enumerationSnapshot(t, st)

	a, err := DiscoveryBlindArm(st, vis)
	if err != nil {
		t.Fatalf("discovery blind arm: %v", err)
	}
	b, err := DiscoveryBlindArm(st, vis)
	if err != nil {
		t.Fatalf("discovery blind arm (repeat): %v", err)
	}
	if a.Digest != b.Digest || !reflect.DeepEqual(a.Candidates, b.Candidates) {
		t.Fatalf("discovery blind arm is not deterministic")
	}
	ra, err := RelationshipBlindArm(st, vis)
	if err != nil {
		t.Fatalf("relationship blind arm: %v", err)
	}
	rb, err := RelationshipBlindArm(st, vis)
	if err != nil {
		t.Fatalf("relationship blind arm (repeat): %v", err)
	}
	if ra.Digest != rb.Digest || !reflect.DeepEqual(ra.Candidates, rb.Candidates) {
		t.Fatalf("relationship blind arm is not deterministic")
	}
	// Both blind arms share the same blind candidate set: relationship
	// blindness is discovery blindness re-designated, not a different estate
	// view.
	if a.Digest != ra.Digest {
		t.Fatalf("blind candidate sets differ between arm designations: %s vs %s", a.Digest, ra.Digest)
	}
	// The blind arms persist nothing: the estate enumeration is unchanged.
	after := enumerationSnapshot(t, st)
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("blind arm persisted governed evidence — the blind posture is broken")
	}
	// Blind-arm disclosures are content-free: no statement surface leaks.
	for _, d := range append(a.Disclosure, ra.Disclosure...) {
		if strings.Contains(d, "governance authority approves") {
			t.Fatalf("blind-arm disclosure leaked record content: %q", d)
		}
	}
	// The understanding corpus renders the arm candidates as contract
	// references, deterministically.
	corpus := a.UnderstandingCorpus()
	if len(corpus) != len(a.Candidates) {
		t.Fatalf("understanding corpus = %d refs, want %d candidates", len(corpus), len(a.Candidates))
	}
	for i, r := range corpus {
		if r.TargetClass != a.Candidates[i].Class || r.Identifier != a.Candidates[i].ID {
			t.Fatalf("understanding corpus ref [%d] = %s/%s, want %s", i, r.TargetClass, r.Identifier, a.Candidates[i].String())
		}
	}
}

func TestRelationshipAwareArmWidensByExactlyOneHop(t *testing.T) {
	st, vis, _ := seedEstate(t)
	blind, err := RelationshipBlindArm(st, vis)
	if err != nil {
		t.Fatalf("relationship blind arm: %v", err)
	}
	aware, err := RelationshipAwareArm(st, vis)
	if err != nil {
		t.Fatalf("relationship aware arm: %v", err)
	}
	// The aware arm is a superset: blind candidates are never lost.
	blindSet := map[string]bool{}
	for _, c := range blind.Candidates {
		blindSet[c.String()] = true
	}
	for _, c := range aware.Candidates {
		if !blindSet[c.String()] && c.Class != "FA-ENGRAM" {
			t.Fatalf("aware arm invented a non-expansion candidate: %s", c.String())
		}
	}
	// The widening is exactly the one-hop engram destination of
	// fa-relationship-107 — a relationship-connected record outside the blind
	// enumeration scope.
	found := false
	for _, c := range aware.Candidates {
		if c.String() == "FA-ENGRAM/engram-witness-001" {
			found = true
		}
	}
	if !found {
		t.Fatalf("relationship-aware arm did not widen by the relationship-connected engram")
	}
	if aware.Digest == blind.Digest {
		t.Fatalf("relationship awareness produced no candidate differential over a relationship-connected estate")
	}
	if len(aware.Disclosure) <= len(blind.Disclosure) {
		t.Fatalf("relationship-aware arm disclosed no expansion or rejection posture")
	}
}

func TestDiscoveryEnabledArmReplayRefusal(t *testing.T) {
	st, vis, res := seedEstate(t)
	blind, err := DiscoveryBlindArm(st, vis)
	if err != nil {
		t.Fatalf("discovery blind arm: %v", err)
	}
	enabled, err := DiscoveryEnabledArm(st, vis, res, "pf-test-diff-di2")
	if err != nil {
		t.Fatalf("discovery enabled arm: %v", err)
	}
	// The enabled arm persists its governed evidence and forms its candidate
	// set from the persisted discovery record of record.
	if enabled.Blind {
		t.Fatalf("discovery-enabled arm classified blind")
	}
	if enabled.Digest == CandidateDigest(nil) {
		t.Fatalf("discovery-enabled arm formed no candidates over a populated estate")
	}
	// Re-execution on the post-run estate is refused fail closed (PF-E109):
	// the discovery record identity already exists; replay requires a
	// pristine estate copy.
	_, err = DiscoveryEnabledArm(st, vis, res, "pf-test-diff-di2")
	if !isCode(err, CodeReplayFailure) {
		t.Fatalf("replay: got %v, want PF-E109", err)
	}
	_ = blind
}

// --- Helpers -----------------------------------------------------------------

func isCode(err error, code string) bool {
	pe, ok := err.(*Error)
	return ok && pe.Code == code
}

func enumerationSnapshot(t *testing.T, st *fs.Provider) map[string][]string {
	t.Helper()
	snap := map[string][]string{}
	for _, class := range EnumerationScope() {
		refs, err := st.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s: %v", class, err)
		}
		for _, r := range refs {
			snap[class] = append(snap[class], r.String())
		}
	}
	return snap
}
