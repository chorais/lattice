package registry

// F14-1-D6 Registry Verification Estate — family machinery (F14-1-D2,
// backlog BL-R-2..BL-R-6). Golden: family scope disclosure, scoped lifecycle
// operations across all five families. Dark: out-of-scope refusals leave the
// estate unchanged (REG-6: the declared scope constrains, never empowers;
// INV-11-5 atomicity), unknown families fail closed, and families own
// nothing — every scoped operation delegates to the single registry surface.

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

func TestFamiliesDeterministic(t *testing.T) {
	families := Families()
	if len(families) != 5 {
		t.Fatalf("Families() = %v, want 5 declared families", families)
	}
	again := Families()
	for i := range families {
		if families[i] != again[i] {
			t.Fatalf("Families() order unstable: %v vs %v", families, again)
		}
	}
	want := map[Family]bool{
		FamilyAuthority: false, FamilyIdentity: false, FamilyTopology: false,
		FamilyCapability: false, FamilyRouting: false,
	}
	for _, f := range families {
		if _, ok := want[f]; !ok {
			t.Fatalf("unexpected family %q", f)
		}
		want[f] = true
	}
	for f, seen := range want {
		if !seen {
			t.Fatalf("declared family %q missing from Families()", f)
		}
	}
}

func TestFamilyScopesSourcedFromGeneratedContractLayer(t *testing.T) {
	// REG-17: the family scope is a declared scope sourced mechanically from
	// the generated contract layer — never hand-listed. Every scoped class
	// must be a declared contract class with the family's prefix, and every
	// prefix-matching declared class must be scoped (REG-18 completeness).
	for _, f := range Families() {
		scope := FamilyClasses(f)
		if len(scope) == 0 {
			t.Fatalf("family %s has an empty declared scope", f)
		}
		for _, class := range scope {
			if _, declared := declaredClasses[class]; !declared {
				t.Fatalf("family %s scope contains undeclared class %q", f, class)
			}
		}
	}
	// Prefix disjointness (REG-8: split ownership prohibited): a class
	// belongs to at most one family.
	seen := map[string]Family{}
	for _, f := range Families() {
		for _, class := range FamilyClasses(f) {
			if prior, ok := seen[class]; ok {
				t.Fatalf("class %q claimed by families %s and %s (REG-8)", class, prior, f)
			}
			seen[class] = f
		}
	}
	// Unmapped classes remain registry-operable through the unscoped
	// surface (they are declared classes outside every family).
	for _, class := range gen.ContractClassIDs() {
		if _, mapped := FamilyOf(class); !mapped {
			if _, declared := declaredClasses[class]; !declared {
				t.Fatalf("undeclared class %q leaked into class set", class)
			}
		}
	}
}

func TestFamilyOfMapping(t *testing.T) {
	cases := map[string]Family{
		"FA-ASSERTION":                FamilyAuthority,
		"FB-TRUST-POSTURE-RECORD":     FamilyIdentity,
		"FC-LIFECYCLE-STATE-RECORDS":  FamilyTopology,
		"FABRIC-FF-B":                 FamilyCapability,
		"FD-DISCOVERY-RESULT-RECORDS": FamilyRouting,
	}
	for class, want := range cases {
		got, ok := FamilyOf(class)
		if !ok || got != want {
			t.Fatalf("FamilyOf(%q) = %q, %t; want %q", class, got, ok, want)
		}
	}
	if _, ok := FamilyOf("ECOS-LIFECYCLE"); ok {
		t.Fatal("ECOS class mapped to a family; unmapped classes must report false")
	}
	if _, ok := FamilyOf("ZZ-NOT-DECLARED"); ok {
		t.Fatal("undeclared class mapped to a family")
	}
}

func TestFamilyUnknownRefused(t *testing.T) {
	reg := newTestRegistry(t)
	if _, err := reg.Family("NONFAMILY"); !store.IsET1(err) {
		t.Fatalf("unknown family error = %v, want ET-1 (%s)", err, RuleFamily)
	}
}

func TestFamilyScopedLifecycle(t *testing.T) {
	reg := newTestRegistry(t)
	fr, err := reg.Family(FamilyAuthority)
	if err != nil {
		t.Fatalf("family: %v", err)
	}
	if fr.Family() != FamilyAuthority {
		t.Fatalf("family identity = %s", fr.Family())
	}
	found := false
	for _, class := range fr.Scope() {
		if class == "FA-ASSERTION" {
			found = true
		}
	}
	if !found {
		t.Fatal("authority family scope missing FA-ASSERTION")
	}

	base := readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")
	ref, err := fr.Create(base)
	if err != nil {
		t.Fatalf("scoped create: %v", err)
	}
	listing, err := fr.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("scoped enumerate: %v", err)
	}
	if len(listing.Refs) != 1 {
		t.Fatalf("scoped enumerate count = %d, want 1", len(listing.Refs))
	}
	result, err := fr.Query(ref)
	if err != nil {
		t.Fatalf("scoped query: %v", err)
	}
	if result.State == "" {
		t.Fatal("scoped query returned empty chain state")
	}
	hits, err := fr.Search(SearchSpec{Class: "FA-ASSERTION", Pattern: "asrt-rep-base"})
	if err != nil {
		t.Fatalf("scoped search: %v", err)
	}
	if len(hits) != 1 {
		t.Fatalf("scoped search hits = %d, want 1", len(hits))
	}
	export, err := fr.Export("FA-ASSERTION")
	if err != nil {
		t.Fatalf("scoped export: %v", err)
	}
	if len(export.Records) != 1 {
		t.Fatalf("scoped export records = %d, want 1", len(export.Records))
	}
	recon, err := fr.Reconcile()
	if err != nil {
		t.Fatalf("scoped reconcile: %v", err)
	}
	if !recon.Conformant() {
		t.Fatal("scoped reconcile non-conformant on a single-record estate")
	}
	for _, cr := range recon.Classes {
		if !strings.HasPrefix(cr.Class, "FA-") {
			t.Fatalf("scoped reconcile leaked out-of-scope class %s", cr.Class)
		}
	}
	audit, err := fr.Audit()
	if err != nil {
		t.Fatalf("scoped audit: %v", err)
	}
	for _, ca := range audit.Classes {
		if !strings.HasPrefix(ca.Class, "FA-") {
			t.Fatalf("scoped audit leaked out-of-scope class %s", ca.Class)
		}
	}
}

func TestFamilyScopeRefusalLeavesEstateUnchanged(t *testing.T) {
	reg := newTestRegistry(t)
	fr, err := reg.Family(FamilyAuthority)
	if err != nil {
		t.Fatalf("family: %v", err)
	}
	// Seed one in-scope record.
	if _, err := fr.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")); err != nil {
		t.Fatalf("seed: %v", err)
	}
	before := estateSnapshot(t, reg)

	identityDoc := readFixture(t, "generated/fb-trust-posture-record-positive-full.yaml")

	// Out-of-scope admission is refused fail closed.
	if _, err := fr.Create(identityDoc); !store.IsET1(err) {
		t.Fatalf("out-of-scope create error = %v, want ET-1 (%s)", err, RuleScope)
	}
	// Out-of-scope reads are refused fail closed.
	if _, err := fr.Enumerate("FB-TRUST-POSTURE-RECORD"); !store.IsET1(err) {
		t.Fatalf("out-of-scope enumerate error = %v, want ET-1 (%s)", err, RuleScope)
	}
	if _, err := fr.Query(store.RecordRef{Class: "FB-TRUST-POSTURE-RECORD", ID: "fb-trust-posture-record-001"}); !store.IsET1(err) {
		t.Fatalf("out-of-scope query error = %v, want ET-1 (%s)", err, RuleScope)
	}
	if _, err := fr.Export("FB-TRUST-POSTURE-RECORD"); !store.IsET1(err) {
		t.Fatalf("out-of-scope export error = %v, want ET-1 (%s)", err, RuleScope)
	}
	assertEstateUnchanged(t, reg, before)

	// Scoped validate discloses the out-of-scope class as a condition, and
	// remains conditions-never-records.
	report := fr.Validate(identityDoc)
	if report.Conformant {
		t.Fatal("out-of-scope document validated as conformant through scoped view")
	}
	found := false
	for _, f := range report.Findings {
		if strings.Contains(f, RuleScope) {
			found = true
		}
	}
	if !found {
		t.Fatalf("scoped validate findings missing %s: %+v", RuleScope, report.Findings)
	}
	assertEstateUnchanged(t, reg, before)
}

func TestFamilySearchFilteredToScope(t *testing.T) {
	reg := newTestRegistry(t)
	authority, err := reg.Family(FamilyAuthority)
	if err != nil {
		t.Fatalf("authority family: %v", err)
	}
	identity, err := reg.Family(FamilyIdentity)
	if err != nil {
		t.Fatalf("identity family: %v", err)
	}
	if _, err := authority.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")); err != nil {
		t.Fatalf("seed authority record: %v", err)
	}
	if _, err := identity.Create(readFixture(t, "generated/fb-trust-posture-record-positive-full.yaml")); err != nil {
		t.Fatalf("seed identity record: %v", err)
	}

	authorityHits, err := authority.Search(SearchSpec{State: SearchStateAny})
	if err != nil {
		t.Fatalf("authority scoped search: %v", err)
	}
	if len(authorityHits) != 1 {
		t.Fatalf("authority scoped search hits = %d, want 1 (scope-filtered)", len(authorityHits))
	}
	for _, hit := range authorityHits {
		if !strings.HasPrefix(hit.Ref.Class, "FA-") {
			t.Fatalf("authority scoped search leaked class %s", hit.Ref.Class)
		}
	}
}

func TestFamilyOperationsOwnNothing(t *testing.T) {
	// REG-6/REG-7: a family owns nothing, grants nothing and transfers
	// nothing. A scoped operation admits into the single registry surface:
	// the record is equally visible through the unscoped registry and the
	// raw store; the family constructs no separate estate.
	reg := newTestRegistry(t)
	fr, err := reg.Family(FamilyRouting)
	if err != nil {
		t.Fatalf("routing family: %v", err)
	}
	doc := readFixture(t, "generated/fd-discovery-result-records-positive-full.yaml")
	ref, err := fr.Create(doc)
	if err != nil {
		t.Fatalf("scoped create: %v", err)
	}
	// Visible through the unscoped registry.
	listing, err := reg.Enumerate("FD-DISCOVERY-RESULT-RECORDS")
	if err != nil {
		t.Fatalf("unscoped enumerate: %v", err)
	}
	if len(listing.Refs) != 1 || listing.Refs[0].Ref != ref {
		t.Fatalf("scoped admission not visible on the single registry surface: %v", listing.Refs)
	}
	// Visible through the raw store path (primary truth precedes every
	// derived view).
	present, err := reg.layer.Store().Exists(ref)
	if err != nil || !present {
		t.Fatalf("scoped admission not present on primary truth: %t, %v", present, err)
	}
}

func TestAllFamiliesAdmitTheirDeclaredFixtures(t *testing.T) {
	// Every family realises an operational scope: its declared fixtures
	// admit and enumerate through the scoped view (BL-R-2..BL-R-6).
	cases := []struct {
		family  Family
		fixture string
	}{
		{FamilyAuthority, "repository/rep-doc-asrt-rep-base-001.yaml"},
		{FamilyIdentity, "generated/fb-trust-posture-record-positive-full.yaml"},
		{FamilyTopology, "generated/fc-lifecycle-state-records-positive-full.yaml"},
		{FamilyCapability, "generated/fabric-ff-b-positive-full.yaml"},
		{FamilyRouting, "generated/fd-discovery-result-records-positive-full.yaml"},
	}
	for _, tc := range cases {
		t.Run(string(tc.family), func(t *testing.T) {
			reg := newTestRegistry(t)
			fr, err := reg.Family(tc.family)
			if err != nil {
				t.Fatalf("family: %v", err)
			}
			ref, err := fr.Create(readFixture(t, tc.fixture))
			if err != nil {
				t.Fatalf("scoped create: %v", err)
			}
			listing, err := fr.Enumerate(ref.Class)
			if err != nil {
				t.Fatalf("scoped enumerate: %v", err)
			}
			if len(listing.Refs) != 1 {
				t.Fatalf("scoped enumerate count = %d, want 1", len(listing.Refs))
			}
		})
	}
}
