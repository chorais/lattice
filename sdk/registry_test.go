// Registry read-surface acceptance tests (AT-6 stewardship: the SDK
// registry facade is read-only by construction — no write method exists to
// call; register posture disclosure matches the CLI; F14-1 family and
// scope governance refusals hold; validation, reconciliation, export and
// audit are deterministic read outcomes).
package sdk

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// TestSDKRegistryAuditPosture — AT-6: the audit discloses the governing
// register posture (registry mode engaged, the register revision of
// record) and a per-class posture that matches the estate fixture.
func TestSDKRegistryAuditPosture(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	reg, err := s.Registry("")
	if err != nil {
		t.Fatalf("sdk registry: %v", err)
	}

	audit, err := reg.Audit()
	if err != nil {
		t.Fatalf("sdk registry audit: %v", err)
	}
	if !audit.RegistryMode {
		t.Fatalf("AT-6: the register must disclose registry mode: %+v", audit)
	}
	if audit.RegisterRevision <= 0 {
		t.Fatalf("audit must disclose the register revision: %+v", audit)
	}
	if audit.Records < 3 || audit.Active < 3 {
		t.Fatalf("estate fixture must disclose its assertion posture: %+v", audit)
	}
	var assertionAudit *RegistryClassAudit
	for i := range audit.Classes {
		if audit.Classes[i].Class == "FA-ASSERTION" {
			assertionAudit = &audit.Classes[i]
		}
	}
	if assertionAudit == nil || assertionAudit.Active < 3 || assertionAudit.Retired != 0 || assertionAudit.Tombstones != 0 {
		t.Fatalf("assertion class posture must match the fresh estate: %+v", assertionAudit)
	}
}

// TestSDKRegistryFamiliesAndScope — the declared family vocabulary is
// disclosed exactly as the registry declares it: five families, and the
// AUTHORITY family scope contains FA-ASSERTION.
func TestSDKRegistryFamiliesAndScope(t *testing.T) {
	fams := Families()
	if len(fams) != 5 {
		t.Fatalf("registry families = %v, want five declared families", fams)
	}
	found := false
	for _, f := range fams {
		if f == FamilyAuthority {
			found = true
		}
	}
	if !found {
		t.Fatalf("AUTHORITY family must be declared: %v", fams)
	}
	classes := FamilyClasses(FamilyAuthority)
	hasAssertion := false
	for _, c := range classes {
		if c == "FA-ASSERTION" {
			hasAssertion = true
		}
	}
	if !hasAssertion {
		t.Fatalf("AUTHORITY family scope must contain FA-ASSERTION: %v", classes)
	}

	// A family-scoped registry discloses its declared scope.
	root := newEstate(t)
	s := openSession(t, root)
	reg, err := s.Registry(FamilyAuthority)
	if err != nil {
		t.Fatalf("sdk registry (AUTHORITY): %v", err)
	}
	if reg.FamilyName() != FamilyAuthority {
		t.Fatalf("family name disclosure = %q", reg.FamilyName())
	}
	scope := reg.Scope()
	scoped := false
	for _, c := range scope {
		if c == "FA-ASSERTION" {
			scoped = true
		}
	}
	if !scoped {
		t.Fatalf("scoped registry must disclose FA-ASSERTION in scope: %v", scope)
	}
}

// TestSDKRegistryEnumerateQuery — AT-1: family-scoped enumeration and
// query disclose the same posture the register holds: the estate's three
// assertions enumerate as non-retired entries, and the query resolves one
// identity to its ACTIVE tip with its document delivered.
func TestSDKRegistryEnumerateQuery(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	reg, err := s.Registry(FamilyAuthority)
	if err != nil {
		t.Fatalf("sdk registry: %v", err)
	}

	listing, err := reg.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("sdk registry enumerate: %v", err)
	}
	if listing.RegisterRevision <= 0 || !listing.RegistryMode {
		t.Fatalf("enumeration must carry register posture: %+v", listing)
	}
	if len(listing.Entries) < 3 {
		t.Fatalf("fresh estate must enumerate its assertions: %+v", listing)
	}
	ids := map[string]bool{}
	for _, e := range listing.Entries {
		if e.Ref.Class != "FA-ASSERTION" {
			t.Fatalf("enumeration returned a foreign class: %s", e.Ref)
		}
		if e.Retired || e.TombstoneFor.Class != "" {
			t.Fatalf("fresh estate must have no tombstones: %+v", e)
		}
		ids[e.Ref.ID] = true
	}
	for _, id := range []string{"A1", "A2", "A3"} {
		if !ids[id] {
			t.Fatalf("enumeration must list %s: %v", id, ids)
		}
	}

	q, err := reg.Query("FA-ASSERTION", "A1")
	if err != nil {
		t.Fatalf("sdk registry query: %v", err)
	}
	if q.Ref.Class != "FA-ASSERTION" || q.Ref.ID != "A1" || q.State != "ACTIVE" {
		t.Fatalf("registry query posture = %+v", q)
	}
	if q.Tip.Class == "" || len(q.Document) == 0 {
		t.Fatalf("registry query must resolve the tip and deliver the document: %+v", q)
	}
}

// TestSDKRegistryScopeRefusals — AT-3: family governance holds through the
// SDK: an unknown family refuses (F14-1-FAMILY) and an out-of-scope class
// operation refuses (F14-1-SCOPE) — never silently widened.
func TestSDKRegistryScopeRefusals(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)

	if _, err := s.Registry("NO-SUCH-FAMILY"); err == nil || !IsET1(err) {
		t.Fatalf("unknown family must refuse ET-1: %v", err)
	} else if !strings.Contains(err.Error(), "F14-1-FAMILY") {
		t.Fatalf("unknown family refusal must carry the family rule: %v", err)
	}

	// IDENTITY is a declared family but FA-ASSERTION is outside its scope.
	reg, err := s.Registry(FamilyIdentity)
	if err != nil {
		t.Fatalf("declared family must open: %v", err)
	}
	_, err = reg.Enumerate("FA-ASSERTION")
	if err == nil || !IsET1(err) {
		t.Fatalf("out-of-scope enumeration must refuse ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "F14-1-SCOPE") {
		t.Fatalf("scope refusal must carry the scope rule: %v", err)
	}

	// The unscoped registry refuses an undeclared class (fail closed).
	all, err := s.Registry("")
	if err != nil {
		t.Fatalf("unscoped registry must open: %v", err)
	}
	if _, err := all.Enumerate("FA-NO-SUCH-CLASS"); err == nil || !IsET1(err) {
		t.Fatalf("undeclared class must refuse ET-1: %v", err)
	}
}

// TestSDKRegistrySearch — the search surface is deterministic and
// state-bearing: ACTIVE search over the fresh estate yields the three
// assertion tips; zero hits is a legitimate empty success.
func TestSDKRegistrySearch(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	reg, err := s.Registry(FamilyAuthority)
	if err != nil {
		t.Fatalf("sdk registry: %v", err)
	}

	hits, err := reg.Search(RegistrySearchSpec{Class: "FA-ASSERTION", State: SearchStateActive})
	if err != nil {
		t.Fatalf("sdk registry search: %v", err)
	}
	if len(hits) != 3 {
		t.Fatalf("ACTIVE search over the fresh estate = %d hits, want 3: %+v", len(hits), hits)
	}
	for _, h := range hits {
		if h.Ref.Class != "FA-ASSERTION" || h.Retired {
			t.Fatalf("unexpected hit posture: %+v", h)
		}
	}

	// Pattern search narrows deterministically.
	pattern, err := reg.Search(RegistrySearchSpec{Class: "FA-ASSERTION", Pattern: "A2", State: SearchStateActive})
	if err != nil {
		t.Fatalf("sdk registry search (pattern): %v", err)
	}
	if len(pattern) != 1 || pattern[0].Ref.ID != "A2" {
		t.Fatalf("pattern search must narrow to A2: %+v", pattern)
	}

	// An unknown search state refuses (the SDK adds no tolerance).
	if _, err := reg.Search(RegistrySearchSpec{Class: "FA-ASSERTION", State: "SOMEDAY"}); err == nil || !IsET1(err) {
		t.Fatalf("unknown search state must refuse ET-1: %v", err)
	}
}

// TestSDKRegistryValidateReconcileExport — the read-only conformance and
// snapshot surfaces: a conformant document validates clean, a malformed
// document yields disclosed violations (never a silent pass), the whole
// register reconciles conformant over the fresh estate, and the class
// export carries every record with its document.
func TestSDKRegistryValidateReconcileExport(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	reg, err := s.Registry(FamilyAuthority)
	if err != nil {
		t.Fatalf("sdk registry: %v", err)
	}

	q, err := reg.Query("FA-ASSERTION", "A1")
	if err != nil {
		t.Fatalf("registry query: %v", err)
	}
	report := reg.Validate(q.Document)
	if !report.Conformant || len(report.Violations) != 0 {
		t.Fatalf("the estate's own document must validate conformant: %+v", report)
	}
	if report.RegisterRevision <= 0 {
		t.Fatalf("validation must disclose the register revision: %+v", report)
	}

	bad := reg.Validate([]byte("not: a\nconformance: document\n"))
	if bad.Conformant || len(bad.Violations) == 0 {
		t.Fatalf("a malformed document must produce disclosed violations: %+v", bad)
	}

	recon, err := reg.Reconcile()
	if err != nil {
		t.Fatalf("sdk registry reconcile: %v", err)
	}
	if !recon.Conformant() {
		t.Fatalf("AT-6: the fresh estate must reconcile conformant: %+v", recon)
	}

	export, err := reg.Export("FA-ASSERTION")
	if err != nil {
		t.Fatalf("sdk registry export: %v", err)
	}
	if export.Class != "FA-ASSERTION" || len(export.Records) != 3 {
		t.Fatalf("class export must carry the three estate records: %+v", export)
	}
	for _, r := range export.Records {
		if r.Ref.Class != "FA-ASSERTION" || len(r.Document) == 0 || r.State == "" {
			t.Fatalf("export record must carry ref, state and document: %+v", r)
		}
	}
	if export.RegisterRevision != recon.RegisterRevision {
		t.Fatalf("read surfaces must disclose one register posture: %d vs %d",
			export.RegisterRevision, recon.RegisterRevision)
	}
}

// TestSDKRegistryReadOnlyByConstruction — AT-6/AC-SDK-R7: the registry
// facade exposes no write method at all: the stewardship boundary is a
// compile-time property, not a runtime guard the caller could bypass.
func TestSDKRegistryReadOnlyByConstruction(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	reg, err := s.Registry(FamilyAuthority)
	if err != nil {
		t.Fatalf("sdk registry: %v", err)
	}

	typ := reflect.TypeOf(reg)
	for _, name := range []string{"Create", "Update", "Remove", "Persist", "Retire", "Delete", "Write"} {
		if _, ok := typ.MethodByName(name); ok {
			t.Fatalf("AT-6: the read-only registry facade must not expose %s", name)
		}
	}
	// The surface inventory of record: exactly the declared read methods.
	for _, name := range []string{"Enumerate", "Search", "Query", "Resolve", "ResolveRevision", "ResolveLineage", "Validate", "Reconcile", "Export", "Audit"} {
		if _, ok := typ.MethodByName(name); !ok {
			t.Fatalf("the registry facade must expose the read surface %s", name)
		}
	}
}

// sdkResolveAssertionDoc returns the generated positive assertion fixture
// with a standalone identity for registry-plane admission: Supersedes
// stripped (Create admits a new chain) and the identifier substituted.
func sdkResolveAssertionDoc(t *testing.T, id string) []byte {
	t.Helper()
	doc := string(assertionDocFixture(t, id))
	doc = strings.Replace(doc, "  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000\n", "  Supersedes: []\n", 1)
	if !strings.Contains(doc, "  Supersedes: []") {
		t.Fatalf("assertion fixture supersedes strip failed")
	}
	return []byte(doc)
}

// resolveAmbiguousEstate builds an estate holding the same identifier in
// two declared classes: an FA-ASSERTION (admitted through the registry
// write plane) and an FA-PERSPECTIVE (admitted through the perspective
// import path).
func resolveAmbiguousEstate(t *testing.T, id string) string {
	t.Helper()
	root := newEstate(t)
	docPath := filepath.Join(t.TempDir(), id+"-assertion.yaml")
	if err := os.WriteFile(docPath, sdkResolveAssertionDoc(t, id), 0o644); err != nil {
		t.Fatalf("write resolve assertion document: %v", err)
	}
	mustCLI(t, "registry", "create", "--provider", "filesystem", "--location", root, "--file", docPath)
	importActivePerspective(t, root, id)
	return root
}

// TestSDKRegistryResolve — the SDK resolve surface mirrors the internal
// verdict model: qualified and bare identifiers resolve FOUND with revision
// disclosure and lineage; an absent identifier resolves the definitive
// NOT_FOUND verdict (not an error); an invalid identifier refuses typed;
// an ambiguous identifier discloses its sorted candidates without a silent
// winner (RR-8, RRT-8).
func TestSDKRegistryResolve(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	reg, err := s.Registry("")
	if err != nil {
		t.Fatalf("sdk registry: %v", err)
	}

	res, err := reg.Resolve("FA-ASSERTION/A1")
	if err != nil {
		t.Fatalf("sdk resolve: %v", err)
	}
	if res.Verdict != ResolveFound || res.State != "ACTIVE" || res.Superseded {
		t.Fatalf("resolve posture = %+v", res)
	}
	if res.Ref.Class != "FA-ASSERTION" || res.Ref.ID != "A1" || res.Current != res.Ref {
		t.Fatalf("resolve target = %+v", res)
	}
	if res.RegisterRevision <= 0 {
		t.Fatalf("resolve must disclose the register revision (SP-4): %+v", res)
	}
	if len(res.Lineage) != 1 || res.Lineage[0] != res.Ref {
		t.Fatalf("fresh-record lineage = %v", res.Lineage)
	}
	if len(res.Document) == 0 {
		t.Fatal("active tip must deliver its document")
	}

	// Bare identifier classification.
	bare, err := reg.Resolve("A2")
	if err != nil || bare.Verdict != ResolveFound || bare.Ref.ID != "A2" {
		t.Fatalf("bare resolve = %+v err=%v", bare, err)
	}

	// Absent identifier: definitive verdict without content.
	absent, err := reg.Resolve("no-such-record")
	if err != nil {
		t.Fatalf("NOT_FOUND must be a verdict, not an error: %v", err)
	}
	if absent.Verdict != ResolveNotFound || len(absent.Candidates) != 0 || len(absent.Document) != 0 {
		t.Fatalf("NOT_FOUND posture = %+v", absent)
	}

	// Invalid identifier: typed refusal.
	if _, err := reg.Resolve("A/B/C"); err == nil || !IsET1(err) {
		t.Fatalf("invalid identifier must refuse ET-1: %v", err)
	}

	// Ambiguous identifier: sorted candidates, no silent winner.
	ambRoot := resolveAmbiguousEstate(t, "PX")
	amb, err := openSession(t, ambRoot).Registry("")
	if err != nil {
		t.Fatalf("sdk registry (ambiguous estate): %v", err)
	}
	got, err := amb.Resolve("PX")
	if err != nil {
		t.Fatalf("ambiguous resolve: %v", err)
	}
	if got.Verdict != ResolveAmbiguous || len(got.Candidates) != 2 {
		t.Fatalf("ambiguous posture = %+v", got)
	}
	if got.Candidates[0].Class != "FA-ASSERTION" || got.Candidates[1].Class != "FA-PERSPECTIVE" {
		t.Fatalf("candidates must be canonically sorted: %+v", got.Candidates)
	}
	// Qualification disambiguates; it never falls back.
	qualified, err := amb.Resolve("FA-PERSPECTIVE/PX")
	if err != nil || qualified.Verdict != ResolveFound || qualified.Ref.Class != "FA-PERSPECTIVE" {
		t.Fatalf("qualified resolve = %+v err=%v", qualified, err)
	}
}

// TestSDKRegistryResolveRevisionLineage — RR-8 named contracts: the
// revision and lineage disclosures resolve through their dedicated
// surface, and NOT_FOUND/AMBIGUOUS refuse typed so the caller knows which
// failure occurred (RR-4).
func TestSDKRegistryResolveRevisionLineage(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	reg, err := s.Registry(FamilyAuthority)
	if err != nil {
		t.Fatalf("sdk registry: %v", err)
	}
	rev, state, superseded, err := reg.ResolveRevision("FA-ASSERTION/A1")
	if err != nil {
		t.Fatalf("resolve revision: %v", err)
	}
	if rev <= 0 || state != "ACTIVE" || superseded {
		t.Fatalf("revision disclosure = %d/%s/%v", rev, state, superseded)
	}
	lineage, derived, err := reg.ResolveLineage("A1")
	if err != nil {
		t.Fatalf("resolve lineage: %v", err)
	}
	if len(lineage) != 1 || lineage[0].ID != "A1" || len(derived) != 0 {
		t.Fatalf("lineage disclosure = %v/%v", lineage, derived)
	}
	// Verdict-not-found refusals are typed through the named contracts.
	if _, _, _, err := reg.ResolveRevision("no-such-record"); err == nil {
		t.Fatal("NOT_FOUND must refuse through ResolveRevision")
	}
	if _, _, err := reg.ResolveLineage("no-such-record"); err == nil {
		t.Fatal("NOT_FOUND must refuse through ResolveLineage")
	}
}

// TestSDKRegistryResolveCLIParity — RRV-9/RRT-8: the SDK and the command
// surface report equivalent resolution outcomes for the same identifier
// against the same estate.
func TestSDKRegistryResolveCLIParity(t *testing.T) {
	root := newEstate(t)
	s := openSession(t, root)
	reg, err := s.Registry("")
	if err != nil {
		t.Fatalf("sdk registry: %v", err)
	}
	res, err := reg.Resolve("FA-ASSERTION/A1")
	if err != nil {
		t.Fatalf("sdk resolve: %v", err)
	}
	out := mustCLI(t, "registry", "resolve", "--provider", "filesystem", "--location", root, "FA-ASSERTION/A1")
	wantVerdict := "REGISTRY: RESOLVE FA-ASSERTION/A1 — " + res.Verdict + " (register revision " + itoa(res.RegisterRevision) + ")"
	if !strings.Contains(out, wantVerdict) {
		t.Fatalf("CLI banner must match SDK verdict/revision:\n want %q\n got %q", wantVerdict, out)
	}
	if !strings.Contains(out, "state: "+res.State) || !strings.Contains(out, "current: "+res.Current.String()) {
		t.Fatalf("CLI posture must match SDK posture:\n got %q", out)
	}
	// Dark parity: the same absent identifier fails closed with the same
	// verdict on both surfaces.
	if _, _, code := runCLI(t, "registry", "resolve", "--provider", "filesystem", "--location", root, "no-such-record"); code != 1 {
		t.Fatalf("CLI NOT_FOUND must exit 1, got %d", code)
	}
	if _, err := reg.Resolve("no-such-record"); err != nil {
		t.Fatalf("SDK NOT_FOUND must be a verdict: %v", err)
	}
}

// itoa keeps the parity assertion dependency-free.
func itoa(n int) string { return strings.TrimSpace(strings.Replace(fmt.Sprint(n), " ", "", -1)) }
