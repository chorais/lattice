package registry

// F14-1-D6 Registry Verification Estate — golden lifecycle and dark
// (fail-closed) corpus for the registry core (F14-1-D1), query system
// (F14-1-D3) and validation surface (F14-1-D4). Documents are sourced from
// the byte-stable fixture corpora: the ECOS-F:11 repository capability
// corpus (tests/fixtures/repository) and the generated contract fixtures
// (tests/fixtures/generated). No fixture is edited by these tests.
//
// Dark-scenario discipline: every refusal asserts estate atomicity
// (INV-11-5) — the refused operation leaves the record population and
// document bytes unchanged. Every report operation asserts
// conditions-never-records (REG-10, RM-5): the report mutates nothing.

import (
	"os"
	"path/filepath"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	fs "github.com/chorais/lattice/internal/store/fs"
)

const fixturesDir = "../../tests/fixtures"

func readFixture(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixturesDir, path))
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	return data
}

func newTestRegistry(t *testing.T) *Registry {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	reg, err := New(st)
	if err != nil {
		t.Fatalf("construct registry: %v", err)
	}
	return reg
}

// estateSnapshot captures the full record population (refs plus document
// bytes via raw retrieval) for atomicity assertions.
func estateSnapshot(t *testing.T, reg *Registry) map[string]string {
	t.Helper()
	snapshot := map[string]string{}
	for _, class := range gen.ContractClassIDs() {
		refs, err := reg.layer.Store().Enumerate(class)
		if err != nil {
			continue
		}
		for _, ref := range refs {
			doc, err := reg.layer.Store().Retrieve(ref)
			if err != nil {
				t.Fatalf("retrieve %s: %v", ref.String(), err)
			}
			snapshot[ref.String()] = string(doc)
		}
	}
	return snapshot
}

func assertEstateUnchanged(t *testing.T, reg *Registry, before map[string]string) {
	t.Helper()
	after := estateSnapshot(t, reg)
	if len(after) != len(before) {
		t.Fatalf("estate population changed: before %d records, after %d records (INV-11-5)", len(before), len(after))
	}
	for ref, doc := range before {
		if after[ref] != doc {
			t.Fatalf("estate record %s changed after refused/report operation (INV-11-5)", ref)
		}
	}
}

func TestCreateEnumerateQueryLifecycle(t *testing.T) {
	reg := newTestRegistry(t)
	base := readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")

	ref, err := reg.Create(base)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if ref.String() != "FA-ASSERTION/asrt-rep-base-001" {
		t.Fatalf("create ref = %s, want FA-ASSERTION/asrt-rep-base-001", ref.String())
	}

	listing, err := reg.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("enumerate: %v", err)
	}
	if len(listing.Refs) != 1 {
		t.Fatalf("enumerate count = %d, want 1", len(listing.Refs))
	}
	if listing.Refs[0].Retired {
		t.Fatal("fresh record disclosed as retired")
	}
	if !listing.Posture.RegistryMode {
		t.Fatal("listing posture missing registry-mode disclosure (RM-11)")
	}
	if listing.Posture.RegisterRevision != RegisterRevision {
		t.Fatalf("listing posture revision = %d, want %d", listing.Posture.RegisterRevision, RegisterRevision)
	}

	result, err := reg.Query(ref)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	if result.State != repository.ChainActive {
		t.Fatalf("query state = %v, want ACTIVE", result.State)
	}
	if result.Tip != ref {
		t.Fatalf("query tip = %s, want %s", result.Tip.String(), ref.String())
	}
	if result.Document == nil {
		t.Fatal("active tip query missing document")
	}

	hits, err := reg.Search(SearchSpec{Class: "FA-ASSERTION", Pattern: "asrt-rep"})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(hits) != 1 || hits[0].Ref != ref {
		t.Fatalf("search hits = %v, want [%s]", hits, ref.String())
	}
}

func TestUpdateChainAdvancesAtTip(t *testing.T) {
	reg := newTestRegistry(t)
	base := readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")
	succ := readFixture(t, "repository/rep-doc-asrt-rep-succ-001.yaml")

	baseRef, err := reg.Create(base)
	if err != nil {
		t.Fatalf("create base: %v", err)
	}
	succRef, err := reg.Update(succ)
	if err != nil {
		t.Fatalf("update successor: %v", err)
	}

	result, err := reg.Query(baseRef)
	if err != nil {
		t.Fatalf("query base: %v", err)
	}
	if result.Tip != succRef {
		t.Fatalf("query tip = %s, want successor %s", result.Tip.String(), succRef.String())
	}
	if result.State != repository.ChainActive {
		t.Fatal("superseded record resolved to non-active chain state")
	}
	if result.Document == nil {
		t.Fatal("active tip query missing document")
	}
}

func TestRemoveRetiresTerminal(t *testing.T) {
	reg := newTestRegistry(t)
	base := readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")
	tomb := readFixture(t, "repository/rep-doc-asrt-rep-tomb-001.yaml")

	baseRef, err := reg.Create(base)
	if err != nil {
		t.Fatalf("create base: %v", err)
	}
	tombRef, err := reg.Remove(tomb)
	if err != nil {
		t.Fatalf("remove: %v", err)
	}

	listing, err := reg.Enumerate("FA-ASSERTION")
	if err != nil {
		t.Fatalf("enumerate: %v", err)
	}
	var sawBase, sawTomb bool
	for _, rs := range listing.Refs {
		switch rs.Ref {
		case baseRef:
			sawBase = true
			if !rs.Retired || rs.RetiredBy != tombRef {
				t.Fatalf("retired record posture wrong: %+v", rs)
			}
		case tombRef:
			sawTomb = true
			if rs.TombstoneFor != baseRef {
				t.Fatalf("tombstone disclosure wrong: %+v", rs)
			}
		}
	}
	if !sawBase || !sawTomb {
		t.Fatalf("enumerate missing retirement disclosure (sawBase=%t sawTomb=%t)", sawBase, sawTomb)
	}

	result, err := reg.Query(baseRef)
	if err != nil {
		t.Fatalf("query retired record: %v", err)
	}
	if result.State != repository.ChainRetired {
		t.Fatalf("retired query state = %v, want RETIRED", result.State)
	}
	if result.RetiredBy != tombRef {
		t.Fatalf("retired-by = %s, want %s", result.RetiredBy.String(), tombRef.String())
	}
	if result.Document != nil {
		t.Fatal("retired record query materialised a document; retired truth must not be served as current")
	}

	// Retirement is terminal: retrying the same retirement is
	// idempotent-absent (ET-2), never success-shaped.
	if _, err := reg.Remove(tomb); !store.IsET2(err) {
		t.Fatalf("terminal retirement retry error = %v, want ET-2 (DEL-2, INV-11-3)", err)
	}
}

func TestDarkRefusalsLeaveEstateUnchanged(t *testing.T) {
	cases := []struct {
		name     string
		via      string // create, update, remove
		document string
	}{
		{"stale revision (RM-1)", "create", "repository/rep-doc-stale-revision.yaml"},
		{"undeclared class (RM-2)", "create", "repository/rep-doc-unknown-class.yaml"},
		{"update without binding", "update", "repository/rep-doc-asrt-rep-succ-unbound-001.yaml"},
		{"update off tip (competing)", "update", "repository/rep-doc-asrt-rep-succ-003.yaml"},
		{"retirement carrier at raw admission", "create", "repository/rep-doc-asrt-rep-carrier-001.yaml"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			reg := newTestRegistry(t)
			if _, err := reg.Create(readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")); err != nil {
				t.Fatalf("seed base record: %v", err)
			}
			if _, err := reg.Create(readFixture(t, "repository/rep-doc-asrt-rep-succ-001.yaml")); err != nil {
				t.Fatalf("seed successor record: %v", err)
			}
			before := estateSnapshot(t, reg)

			document := readFixture(t, tc.document)
			var err error
			switch tc.via {
			case "create":
				_, err = reg.Create(document)
			case "update":
				_, err = reg.Update(document)
			case "remove":
				_, err = reg.Remove(document)
			}
			if !store.IsET1(err) {
				t.Fatalf("dark scenario %s: error = %v, want ET-1 (fail closed)", tc.name, err)
			}
			assertEstateUnchanged(t, reg, before)
		})
	}
}

func TestDarkUpdateAbsentPredecessorIsET2(t *testing.T) {
	reg := newTestRegistry(t)
	if _, err := reg.Update(readFixture(t, "repository/rep-doc-asrt-rep-succ-005.yaml")); !store.IsET2(err) {
		t.Fatalf("absent-predecessor update error = %v, want ET-2 (UPS-3)", err)
	}
}

func TestDarkRemoveAbsentTargetIsET2(t *testing.T) {
	reg := newTestRegistry(t)
	if _, err := reg.Remove(readFixture(t, "repository/rep-doc-asrt-rep-tomb-003.yaml")); !store.IsET2(err) {
		t.Fatalf("absent-target removal error = %v, want ET-2 (DEL-2)", err)
	}
}

func TestSearchDiscipline(t *testing.T) {
	reg := newTestRegistry(t)
	base := readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")
	baseRef, err := reg.Create(base)
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// Zero hits is a legitimate, deterministic empty success.
	hits, err := reg.Search(SearchSpec{Class: "FA-ASSERTION", Pattern: "no-such-record"})
	if err != nil {
		t.Fatalf("zero-hit search: %v", err)
	}
	if len(hits) != 0 {
		t.Fatalf("zero-hit search returned %d hits", len(hits))
	}

	// Case-insensitive substring matching.
	hits, err = reg.Search(SearchSpec{Pattern: "ASRT-REP-BASE"})
	if err != nil {
		t.Fatalf("case-insensitive search: %v", err)
	}
	if len(hits) != 1 || hits[0].Ref != baseRef {
		t.Fatalf("case-insensitive search hits = %v", hits)
	}

	// State filters.
	active, err := reg.Search(SearchSpec{Class: "FA-ASSERTION", State: SearchStateActive})
	if err != nil || len(active) != 1 {
		t.Fatalf("active search: %d hits, err %v", len(active), err)
	}
	retired, err := reg.Search(SearchSpec{Class: "FA-ASSERTION", State: SearchStateRetired})
	if err != nil || len(retired) != 0 {
		t.Fatalf("retired search on unretired estate: %d hits, err %v", len(retired), err)
	}

	// Unknown state is structural non-conformance.
	before := estateSnapshot(t, reg)
	if _, err := reg.Search(SearchSpec{State: "UNKNOWN"}); !store.IsET1(err) {
		t.Fatalf("unknown state error = %v, want ET-1 (%s)", err, RuleSearchState)
	}
	assertEstateUnchanged(t, reg, before)
}

func TestQueryAbsentReferenceIsET2(t *testing.T) {
	reg := newTestRegistry(t)
	absent := store.RecordRef{Class: "FA-ASSERTION", ID: "asrt-absent-001"}
	if _, err := reg.Query(absent); !store.IsET2(err) {
		t.Fatalf("absent query error = %v, want ET-2", err)
	}
}

func TestEnumerateRefusesUndeclaredClass(t *testing.T) {
	reg := newTestRegistry(t)
	before := estateSnapshot(t, reg)
	if _, err := reg.Enumerate("ZZ-NOT-DECLARED"); !store.IsET1(err) {
		t.Fatalf("undeclared class enumerate error = %v, want ET-1 (%s)", err, RuleClass)
	}
	assertEstateUnchanged(t, reg, before)
}

func TestValidateIsConditionsNeverRecords(t *testing.T) {
	reg := newTestRegistry(t)
	base := readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")
	stale := readFixture(t, "repository/rep-doc-stale-revision.yaml")
	unknown := readFixture(t, "repository/rep-doc-unknown-class.yaml")

	before := estateSnapshot(t, reg)

	if report := reg.Validate(base); !report.Conformant {
		t.Fatalf("conformant document rejected: violations %+v findings %+v", report.Violations, report.Findings)
	}
	if report := reg.Validate(stale); report.Conformant {
		t.Fatal("stale-revision document validated as conformant (RM-1)")
	} else {
		found := false
		for _, f := range report.Findings {
			if len(f) >= 4 && f[:4] == "RM-1" {
				found = true
			}
		}
		if !found {
			t.Fatalf("stale-revision findings missing RM-1: %+v", report.Findings)
		}
	}
	if report := reg.Validate(unknown); report.Conformant {
		t.Fatal("undeclared-class document validated as conformant (RM-2)")
	}

	assertEstateUnchanged(t, reg, before)
}

func TestReconcileAuditExportAreReadOnly(t *testing.T) {
	reg := newTestRegistry(t)
	base := readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")
	succ := readFixture(t, "repository/rep-doc-asrt-rep-succ-001.yaml")
	base2 := readFixture(t, "repository/rep-doc-asrt-rep-base-002.yaml")
	tomb := readFixture(t, "repository/rep-doc-asrt-rep-tomb-002.yaml")

	if _, err := reg.Create(base); err != nil {
		t.Fatalf("create base: %v", err)
	}
	if _, err := reg.Update(succ); err != nil {
		t.Fatalf("update: %v", err)
	}
	base2Ref, err := reg.Create(base2)
	if err != nil {
		t.Fatalf("create base2: %v", err)
	}
	if _, err := reg.Remove(tomb); err != nil {
		t.Fatalf("remove tomb-002: %v", err)
	}

	before := estateSnapshot(t, reg)

	recon, err := reg.Reconcile()
	if err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if !recon.Conformant() {
		for _, cr := range recon.Classes {
			if len(cr.Findings) > 0 {
				t.Fatalf("reconciliation finding in %s: %+v", cr.Class, cr.Findings)
			}
		}
	}
	for _, cr := range recon.Classes {
		if cr.Class != "FA-ASSERTION" {
			continue
		}
		if cr.Records != 4 {
			t.Fatalf("FA-ASSERTION records = %d, want 4 (base, succ, base2, tombstone)", cr.Records)
		}
		if cr.Tombstones != 1 {
			t.Fatalf("FA-ASSERTION tombstones = %d, want 1", cr.Tombstones)
		}
		if cr.Tips != 1 {
			t.Fatalf("FA-ASSERTION tips = %d, want 1 (succ-001; base-002 chain retired, tombstone contributes no tip)", cr.Tips)
		}
	}

	audit, err := reg.Audit()
	if err != nil {
		t.Fatalf("audit: %v", err)
	}
	if !audit.RegistryMode || audit.RegisterRevision != RegisterRevision {
		t.Fatalf("audit posture wrong: %+v", audit)
	}
	if audit.Records != 4 {
		t.Fatalf("audit records = %d, want 4", audit.Records)
	}

	export, err := reg.Export("FA-ASSERTION")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if export.RegisterRevision != RegisterRevision {
		t.Fatalf("export revision = %d, want %d", export.RegisterRevision, RegisterRevision)
	}
	var sawDoc, sawState bool
	for _, rec := range export.Records {
		if rec.Ref == base2Ref {
			sawDoc = rec.Document != nil
			sawState = rec.State == ExportStateRetired
		}
	}
	if !sawDoc || !sawState {
		t.Fatal("export missing document or lifecycle-state disclosure for retired record")
	}

	assertEstateUnchanged(t, reg, before)
}

func TestExportIncludesTombstones(t *testing.T) {
	reg := newTestRegistry(t)
	base := readFixture(t, "repository/rep-doc-asrt-rep-base-001.yaml")
	tomb := readFixture(t, "repository/rep-doc-asrt-rep-tomb-001.yaml")

	if _, err := reg.Create(base); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := reg.Remove(tomb); err != nil {
		t.Fatalf("remove: %v", err)
	}

	export, err := reg.Export("FA-ASSERTION")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	states := map[string]int{}
	for _, rec := range export.Records {
		states[rec.State]++
		if rec.Document == nil {
			t.Fatalf("export record %s missing document (tombstones are part of the estate, DEL-10)", rec.Ref.String())
		}
	}
	if states[ExportStateTombstone] == 0 {
		t.Fatalf("export omitted tombstones: states %v (DEL-10 disclosure)", states)
	}
}

func TestPostureDisclosesRegistryMode(t *testing.T) {
	reg := newTestRegistry(t)
	posture := reg.Posture()
	if !posture.RegistryMode {
		t.Fatal("registry posture missing Registry Mode disclosure (RM-4)")
	}
	if posture.RegisterRevision != RegisterRevision {
		t.Fatalf("posture revision = %d, want %d (RM-3)", posture.RegisterRevision, RegisterRevision)
	}
}
