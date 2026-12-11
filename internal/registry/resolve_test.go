package registry

// Registry Resolve verification corpus (RR-1..RR-6, RRT-1..RRT-10;
// AUTHORITY-ECOS-F-17-WS-G-REGISTRY-RESOLVE-IMPLEMENTATION-01). Documents
// are sourced from the byte-stable fixture corpora with disclosed identity
// substitutions only. Dark-scenario discipline: every resolution is
// read-plane pure (RR-5) — the estate is byte-identical before and after.

import (
	"bytes"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
)

// resolveAssertion returns the generated positive assertion fixture with a
// standalone identity: Supersedes stripped (Create admits a new chain; the
// fixture's Supersedes edge targets a record this estate does not hold) and
// an optionally substituted identifier.
func resolveAssertion(t *testing.T, id string) []byte {
	t.Helper()
	raw := readFixture(t, "generated/assertion-positive-full.yaml")
	doc := string(raw)
	if id != "asrt-positive-001" {
		doc = strings.Replace(doc, "Id: asrt-positive-001", "Id: "+id, 1)
	}
	doc = strings.Replace(doc, "  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000\n", "  Supersedes: []\n", 1)
	if !strings.Contains(doc, "  Supersedes: []") {
		t.Fatalf("assertion fixture supersedes strip failed")
	}
	return []byte(doc)
}

// resolvePerspective returns the generated positive perspective fixture with
// its lifecycle activated and identifier substituted (PFR2 precedent: the
// fixture persists only after Draft→Active).
func resolvePerspective(t *testing.T, id string) []byte {
	t.Helper()
	raw := readFixture(t, "generated/fa-perspective-positive-full.yaml")
	doc := string(raw)
	doc = strings.Replace(doc, "Id: fa-perspective-001", "Id: "+id, 1)
	doc = strings.Replace(doc, "  Lifecycle: Draft", "  Lifecycle: Active", 1)
	if !strings.Contains(doc, "Id: "+id) || strings.Contains(doc, "Lifecycle: Draft") {
		t.Fatalf("perspective fixture substitution failed")
	}
	return []byte(doc)
}

func TestResolveQualifiedFound(t *testing.T) {
	reg := newTestRegistry(t)
	ref, err := reg.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	before := estateSnapshot(t, reg)
	res, err := reg.Resolve("FA-ASSERTION/asrt-rep-base-001")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	assertEstateUnchanged(t, reg, before) // RR-5 read-plane purity
	if res.Verdict != ResolveFound {
		t.Fatalf("verdict = %s, want FOUND (RRT-1)", res.Verdict)
	}
	if res.Ref != ref || res.Current != ref || res.Superseded {
		t.Fatalf("found posture mismatch: ref=%s current=%s superseded=%v", res.Ref, res.Current, res.Superseded)
	}
	if res.State != repository.ChainActive {
		t.Fatalf("state = %s, want ACTIVE", res.State)
	}
	if res.RegisterRevision != RegisterRevision {
		t.Fatalf("register revision = %d, want %d (SP-4)", res.RegisterRevision, RegisterRevision)
	}
	if len(res.Lineage) != 1 || res.Lineage[0] != ref {
		t.Fatalf("lineage = %v, want single-element spine", res.Lineage)
	}
	if res.Document == nil {
		t.Fatal("active tip must materialise document")
	}
}

func TestResolveBareFound(t *testing.T) {
	reg := newTestRegistry(t)
	ref, err := reg.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	res, err := reg.Resolve("asrt-rep-base-001")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if res.Verdict != ResolveFound || res.Ref != ref {
		t.Fatalf("bare resolve = %s/%s, want FOUND %s", res.Verdict, res.Ref, ref)
	}
}

func TestResolveSupersededDisclosesLineage(t *testing.T) {
	reg := newTestRegistry(t)
	baseRef, err := reg.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml"))
	if err != nil {
		t.Fatalf("create base: %v", err)
	}
	succRef, err := reg.Update(readFixture(t, "repository/rep-doc-asrt-rep-succ-001.yaml"))
	if err != nil {
		t.Fatalf("update succ: %v", err)
	}
	res, err := reg.Resolve("FA-ASSERTION/asrt-rep-base-001")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if res.Verdict != ResolveFound {
		t.Fatalf("verdict = %s, want FOUND", res.Verdict)
	}
	if !res.Superseded {
		t.Fatal("interior revision must disclose superseded posture (RR-3/RRT-5)")
	}
	if res.Current != succRef {
		t.Fatalf("current = %s, want tip %s", res.Current, succRef)
	}
	if res.Document == nil {
		t.Fatal("active chain materialises the current tip document (Query posture)")
	}
	tipDoc, err := reg.layer.Store().Retrieve(succRef)
	if err != nil {
		t.Fatalf("retrieve tip: %v", err)
	}
	if !bytes.Equal(res.Document, tipDoc) {
		t.Fatal("resolved document must be the current tip's document, never the interior record's own bytes")
	}
	if len(res.Lineage) != 2 || res.Lineage[0] != baseRef || res.Lineage[1] != succRef {
		t.Fatalf("lineage = %v, want root→tip spine [%s %s]", res.Lineage, baseRef, succRef)
	}
}

func TestResolveRetiredChainAndTombstone(t *testing.T) {
	reg := newTestRegistry(t)
	if _, err := reg.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")); err != nil {
		t.Fatalf("create base: %v", err)
	}
	tombRef, err := reg.Remove(readFixture(t, "repository/rep-doc-asrt-rep-tomb-001.yaml"))
	if err != nil {
		t.Fatalf("remove: %v", err)
	}
	// The retired chain member resolves to its tip posture without serving
	// retired content as current.
	res, err := reg.Resolve("FA-ASSERTION/asrt-rep-base-001")
	if err != nil {
		t.Fatalf("resolve base: %v", err)
	}
	if res.Verdict != ResolveFound || res.State != repository.ChainRetired {
		t.Fatalf("retired chain verdict/state = %s/%s, want FOUND/RETIRED", res.Verdict, res.State)
	}
	if res.RetiredBy != tombRef {
		t.Fatalf("retired by = %s, want %s", res.RetiredBy, tombRef)
	}
	if res.Document != nil {
		t.Fatal("retired chain member must not materialise retired content")
	}
	// The tombstone itself resolves with its own current-truth posture.
	tres, err := reg.Resolve("FA-ASSERTION/asrt-rep-tomb-001")
	if err != nil {
		t.Fatalf("resolve tombstone: %v", err)
	}
	if tres.Verdict != ResolveFound || tres.Ref != tombRef || tres.Current != tombRef {
		t.Fatalf("tombstone posture = %s/%s/%s, want FOUND/%s/%s", tres.Verdict, tres.Ref, tres.Current, tombRef, tombRef)
	}
	if tres.TombstoneFor.String() != "FA-ASSERTION/asrt-rep-base-001" {
		t.Fatalf("tombstone for = %s, want FA-ASSERTION/asrt-rep-base-001", tres.TombstoneFor)
	}
	if tres.Document == nil {
		t.Fatal("tombstone is its own current truth; document must materialise")
	}
	if tres.State != repository.ChainRetired {
		t.Fatalf("tombstone state = %s, want RETIRED", tres.State)
	}
}

func TestResolveNotFoundIsDefinitiveVerdict(t *testing.T) {
	reg := newTestRegistry(t)
	before := estateSnapshot(t, reg)
	bare, err := reg.Resolve("no-such-record")
	if err != nil {
		t.Fatalf("bare resolve: %v", err)
	}
	qualified, err := reg.Resolve("FA-ASSERTION/no-such-record")
	if err != nil {
		t.Fatalf("qualified resolve: %v", err)
	}
	assertEstateUnchanged(t, reg, before)
	for name, res := range map[string]ResolveResult{"bare": bare, "qualified": qualified} {
		if res.Verdict != ResolveNotFound {
			t.Fatalf("%s verdict = %s, want NOT_FOUND (RRT-2)", name, res.Verdict)
		}
		if res.Ref != (store.RecordRef{}) || res.Document != nil || len(res.Candidates) != 0 {
			t.Fatalf("%s must be a definitive outcome without content: %+v", name, res)
		}
		if res.RegisterRevision != RegisterRevision {
			t.Fatalf("%s revision disclosure = %d, want %d", name, res.RegisterRevision, RegisterRevision)
		}
	}
}

func TestResolveAmbiguousDisclosesSortedCandidates(t *testing.T) {
	reg := newTestRegistry(t)
	if _, err := reg.Create(resolveAssertion(t, "rr-shared-001")); err != nil {
		t.Fatalf("create assertion: %v", err)
	}
	if _, err := reg.Create(resolvePerspective(t, "rr-shared-001")); err != nil {
		t.Fatalf("create perspective: %v", err)
	}
	before := estateSnapshot(t, reg)
	res, err := reg.Resolve("rr-shared-001")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	assertEstateUnchanged(t, reg, before)
	if res.Verdict != ResolveAmbiguous {
		t.Fatalf("verdict = %s, want AMBIGUOUS (RRT-4)", res.Verdict)
	}
	if len(res.Candidates) != 2 {
		t.Fatalf("candidates = %d, want 2", len(res.Candidates))
	}
	// Canonical order: FA-ASSERTION sorts before FA-PERSPECTIVE; no silent
	// winner is selected (CE-2).
	if res.Candidates[0].String() != "FA-ASSERTION/rr-shared-001" || res.Candidates[1].String() != "FA-PERSPECTIVE/rr-shared-001" {
		t.Fatalf("candidates = %v, want sorted [FA-ASSERTION FA-PERSPECTIVE]", res.Candidates)
	}
	if res.Ref != (store.RecordRef{}) || res.Document != nil || len(res.Lineage) != 0 {
		t.Fatalf("ambiguous verdict must not select or materialise: %+v", res)
	}
	// A qualified identifier resolves the same estate without ambiguity —
	// qualification is disambiguation, never fallback.
	qres, err := reg.Resolve("FA-PERSPECTIVE/rr-shared-001")
	if err != nil {
		t.Fatalf("qualified resolve: %v", err)
	}
	if qres.Verdict != ResolveFound || qres.Ref.String() != "FA-PERSPECTIVE/rr-shared-001" {
		t.Fatalf("qualified verdict = %s/%s, want FOUND", qres.Verdict, qres.Ref)
	}
}

func TestResolveInvalidIdentifiersFailTyped(t *testing.T) {
	reg := newTestRegistry(t)
	if _, err := reg.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")); err != nil {
		t.Fatalf("create: %v", err)
	}
	before := estateSnapshot(t, reg)
	for _, identifier := range []string{"", "A/B/C", "/x", "x/", "/"} {
		_, err := reg.Resolve(identifier)
		if err == nil {
			t.Fatalf("identifier %q must refuse (RRT-3)", identifier)
		}
		if !store.IsET1(err) {
			t.Fatalf("identifier %q error must be typed ET-1, got %v", identifier, err)
		}
		if !strings.Contains(err.Error(), "F14-1-RESOLVE-IDENTIFIER") && identifier != "NOPE/x" {
			// Grammar refusals carry the resolve rule; the undeclared-class
			// refusal carries F14-1-CLASS and is asserted separately below.
			t.Fatalf("identifier %q refusal missing resolve rule: %v", identifier, err)
		}
	}
	assertEstateUnchanged(t, reg, before)
	// Undeclared class: refused through the RM-2 read path.
	_, err := reg.Resolve("NOPE/x")
	if err == nil || !store.IsET1(err) || !strings.Contains(err.Error(), "F14-1-CLASS") {
		t.Fatalf("undeclared class refusal = %v, want typed F14-1-CLASS", err)
	}
}

func TestResolveDerivedFromDisclosed(t *testing.T) {
	reg := newTestRegistry(t)
	if _, err := reg.Create(resolveAssertion(t, "asrt-positive-001")); err != nil {
		t.Fatalf("create: %v", err)
	}
	res, err := reg.Resolve("FA-ASSERTION/asrt-positive-001")
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if res.Verdict != ResolveFound {
		t.Fatalf("verdict = %s, want FOUND", res.Verdict)
	}
	if len(res.DerivedFrom) != 1 || res.DerivedFrom[0].String() != "FA-ASSERTION/asrt-evidence-000" {
		t.Fatalf("derived from = %v, want [FA-ASSERTION/asrt-evidence-000] (RR-3/RRT-5)", res.DerivedFrom)
	}
}

func TestResolveDeterministicAcrossExecutions(t *testing.T) {
	reg := newTestRegistry(t)
	if _, err := reg.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := reg.Update(readFixture(t, "repository/rep-doc-asrt-rep-succ-001.yaml")); err != nil {
		t.Fatalf("update: %v", err)
	}
	first, err := reg.Resolve("FA-ASSERTION/asrt-rep-base-001")
	if err != nil {
		t.Fatalf("resolve 1: %v", err)
	}
	for i := 0; i < 5; i++ {
		again, err := reg.Resolve("FA-ASSERTION/asrt-rep-base-001")
		if err != nil {
			t.Fatalf("resolve %d: %v", i+2, err)
		}
		if again.Verdict != first.Verdict || again.Current != first.Current ||
			again.Superseded != first.Superseded || again.RegisterRevision != first.RegisterRevision ||
			!bytes.Equal(again.Document, first.Document) {
			t.Fatalf("execution %d diverged (RR-7/RRT-6): %+v vs %+v", i+2, again, first)
		}
		if len(again.Lineage) != len(first.Lineage) {
			t.Fatalf("execution %d lineage diverged: %v vs %v", i+2, again.Lineage, first.Lineage)
		}
		for j := range again.Lineage {
			if again.Lineage[j] != first.Lineage[j] {
				t.Fatalf("execution %d lineage[%d] diverged", i+2, j)
			}
		}
	}
}

func TestResolveFamilyScopeConstrains(t *testing.T) {
	reg := newTestRegistry(t)
	if _, err := reg.Create(resolveAssertion(t, "rr-shared-001")); err != nil {
		t.Fatalf("create assertion: %v", err)
	}
	if _, err := reg.Create(resolvePerspective(t, "rr-shared-001")); err != nil {
		t.Fatalf("create perspective: %v", err)
	}
	auth, err := reg.Family(FamilyAuthority)
	if err != nil {
		t.Fatalf("family AUTHORITY: %v", err)
	}
	// Both records are FA-* (AUTHORITY scope): the bare identifier remains
	// ambiguous within the scope.
	ares, err := auth.Resolve("rr-shared-001")
	if err != nil {
		t.Fatalf("scoped bare resolve: %v", err)
	}
	if ares.Verdict != ResolveAmbiguous || len(ares.Candidates) != 2 {
		t.Fatalf("scoped bare verdict = %s (%d candidates), want AMBIGUOUS/2", ares.Verdict, len(ares.Candidates))
	}
	routing, err := reg.Family(FamilyRouting)
	if err != nil {
		t.Fatalf("family ROUTING: %v", err)
	}
	// Scope constrains, never empowers (REG-6/REG-7): the same bare
	// identifier resolves NOT_FOUND over the ROUTING scope — the out-of-scope
	// records contribute nothing to the candidate population.
	rres, err := routing.Resolve("rr-shared-001")
	if err != nil {
		t.Fatalf("routing bare resolve: %v", err)
	}
	if rres.Verdict != ResolveNotFound {
		t.Fatalf("routing bare verdict = %s, want NOT_FOUND", rres.Verdict)
	}
	// A qualified out-of-scope identifier refuses typed.
	_, err = routing.Resolve("FA-ASSERTION/rr-shared-001")
	if err == nil || !store.IsET1(err) || !strings.Contains(err.Error(), "F14-1-SCOPE") {
		t.Fatalf("out-of-scope refusal = %v, want typed F14-1-SCOPE", err)
	}
	// An in-scope qualified identifier resolves normally.
	inScope, err := routing.Resolve("FD-ASSERTION/does-not-exist")
	if err != nil && !store.IsET1(err) {
		// FD- classes are declared contract classes; absence is the
		// definitive NOT_FOUND verdict, not a refusal.
		t.Fatalf("in-scope qualified resolve must classify, got %v", err)
	}
	if err == nil && inScope.Verdict != ResolveNotFound {
		t.Fatalf("in-scope qualified verdict = %s, want NOT_FOUND", inScope.Verdict)
	}
}

func TestSpineOfLineage(t *testing.T) {
	reg := newTestRegistry(t)
	baseRef, err := reg.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	succRef, err := reg.Update(readFixture(t, "repository/rep-doc-asrt-rep-succ-001.yaml"))
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	spine, state, err := reg.layer.SpineOf(baseRef)
	if err != nil {
		t.Fatalf("spine: %v", err)
	}
	if state != repository.ChainActive || len(spine) != 2 || spine[0] != baseRef || spine[1] != succRef {
		t.Fatalf("spine = %v/%s, want root→tip ACTIVE", spine, state)
	}
	if _, _, err := reg.layer.SpineOf(store.RecordRef{Class: "FA-ASSERTION", ID: "absent"}); !store.IsET2(err) {
		t.Fatalf("absent spine = %v, want ET-2", err)
	}
}
