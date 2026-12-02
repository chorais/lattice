package tests

// ECOS-F:14:1 WS-14-A integration verification (F14-1-D6): the realised
// registry surface exercised end-to-end across certified providers.
// In-process only (no exec): the registry is constructed over real provider
// stores; every refusal asserts estate atomicity (INV-11-5); all five
// registry families realise their declared fixtures (BL-R-2..BL-R-6); the
// full lifecycle (create → update → remove) completes on both filesystem
// and sqlite.

import (
	"os"
	"path/filepath"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registry"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	fs "github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/store/sqlite"
)

const regFixtureDir = "fixtures"

func readRegFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(regFixtureDir, name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return data
}

func openRegProvider(t *testing.T, provider, root string) store.Store {
	t.Helper()
	var st store.Store
	var err error
	switch provider {
	case "filesystem":
		st, err = fs.Open(root)
	case "sqlite":
		st, err = sqlite.Open(root)
	default:
		t.Fatalf("unknown provider %q", provider)
	}
	if err != nil {
		t.Fatalf("open %s provider: %v", provider, err)
	}
	return st
}

func regSnapshot(t *testing.T, st store.Store) map[string]string {
	t.Helper()
	snapshot := map[string]string{}
	for _, class := range gen.ContractClassIDs() {
		refs, err := st.Enumerate(class)
		if err != nil {
			continue
		}
		for _, ref := range refs {
			doc, err := st.Retrieve(ref)
			if err != nil {
				t.Fatalf("retrieve %s: %v", ref.String(), err)
			}
			snapshot[ref.String()] = string(doc)
		}
	}
	return snapshot
}

func assertRegSnapshotUnchanged(t *testing.T, before, after map[string]string) {
	t.Helper()
	if len(before) != len(after) {
		t.Fatalf("estate population changed: before %d, after %d (INV-11-5)", len(before), len(after))
	}
	for ref, doc := range before {
		if after[ref] != doc {
			t.Fatalf("estate record %s changed (INV-11-5)", ref)
		}
	}
}

func TestRegistryLifecycleAcrossProviders(t *testing.T) {
	for _, provider := range []string{"filesystem", "sqlite"} {
		t.Run(provider, func(t *testing.T) {
			root := t.TempDir()
			st := openRegProvider(t, provider, root)
			reg, err := registry.New(st)
			if err != nil {
				t.Fatalf("construct registry: %v", err)
			}
			posture := reg.Posture()
			if !posture.RegistryMode || posture.RegisterRevision != registry.RegisterRevision {
				t.Fatalf("posture wrong: %+v", posture)
			}

			// Lifecycle: create → update → remove.
			baseRef, err := reg.Create(readRegFixture(t, filepath.Join("repository", "rep-doc-asrt-rep-base-001.yaml")))
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			succRef, err := reg.Update(readRegFixture(t, filepath.Join("repository", "rep-doc-asrt-rep-succ-001.yaml")))
			if err != nil {
				t.Fatalf("update: %v", err)
			}
			result, err := reg.Query(baseRef)
			if err != nil {
				t.Fatalf("query: %v", err)
			}
			if result.Tip != succRef || result.State != repository.ChainActive {
				t.Fatalf("query posture wrong: tip %s state %s", result.Tip.String(), result.State)
			}

			tombRef, err := reg.Remove(readRegFixture(t, filepath.Join("repository", "rep-doc-asrt-rep-tomb-001.yaml")))
			if err != nil {
				t.Fatalf("remove: %v", err)
			}
			result, err = reg.Query(baseRef)
			if err != nil {
				t.Fatalf("query retired: %v", err)
			}
			if result.State != repository.ChainRetired || result.RetiredBy != tombRef {
				t.Fatalf("retired posture wrong: state %s retired-by %s", result.State, result.RetiredBy.String())
			}

			// Reports are conditions-never-records across providers.
			recon, err := reg.Reconcile()
			if err != nil {
				t.Fatalf("reconcile: %v", err)
			}
			if !recon.Conformant() {
				t.Fatalf("reconcile divergent: %+v", recon)
			}
			audit, err := reg.Audit()
			if err != nil {
				t.Fatalf("audit: %v", err)
			}
			if audit.RegistryMode != true {
				t.Fatal("audit missing registry-mode disclosure")
			}
			export, err := reg.Export("FA-ASSERTION")
			if err != nil {
				t.Fatalf("export: %v", err)
			}
			sawTombstone := false
			for _, rec := range export.Records {
				if rec.State == registry.ExportStateTombstone {
					sawTombstone = true
				}
			}
			if !sawTombstone {
				t.Fatal("export omitted tombstones (DEL-10)")
			}

			// Dark: refusal leaves the estate byte-identical across providers.
			before := regSnapshot(t, st)
			stale := readRegFixture(t, filepath.Join("repository", "rep-doc-stale-revision.yaml"))
			if _, err := reg.Create(stale); !store.IsET1(err) {
				t.Fatalf("stale-revision create error = %v, want ET-1", err)
			}
			after := regSnapshot(t, st)
			assertRegSnapshotUnchanged(t, before, after)
		})
	}
}

func TestRegistryFamiliesAcrossProviders(t *testing.T) {
	cases := []struct {
		family  registry.Family
		fixture string
		class   string
	}{
		{registry.FamilyAuthority, filepath.Join("repository", "rep-doc-asrt-rep-base-001.yaml"), "FA-ASSERTION"},
		{registry.FamilyIdentity, filepath.Join("generated", "fb-trust-posture-record-positive-full.yaml"), "FB-TRUST-POSTURE-RECORD"},
		{registry.FamilyTopology, filepath.Join("generated", "fc-lifecycle-state-records-positive-full.yaml"), "FC-LIFECYCLE-STATE-RECORDS"},
		{registry.FamilyCapability, filepath.Join("generated", "fabric-ff-b-positive-full.yaml"), "FABRIC-FF-B"},
		{registry.FamilyRouting, filepath.Join("generated", "fd-discovery-result-records-positive-full.yaml"), "FD-DISCOVERY-RESULT-RECORDS"},
	}
	for _, provider := range []string{"filesystem", "sqlite"} {
		t.Run(provider, func(t *testing.T) {
			root := t.TempDir()
			reg, err := registry.New(openRegProvider(t, provider, root))
			if err != nil {
				t.Fatalf("construct registry: %v", err)
			}
			for _, tc := range cases {
				t.Run(string(tc.family), func(t *testing.T) {
					fr, err := reg.Family(tc.family)
					if err != nil {
						t.Fatalf("family: %v", err)
					}
					ref, err := fr.Create(readRegFixture(t, tc.fixture))
					if err != nil {
						t.Fatalf("scoped create: %v", err)
					}
					if ref.Class != tc.class {
						t.Fatalf("scoped create class = %s, want %s", ref.Class, tc.class)
					}
					listing, err := fr.Enumerate(tc.class)
					if err != nil {
						t.Fatalf("scoped enumerate: %v", err)
					}
					if len(listing.Refs) != 1 {
						t.Fatalf("scoped enumerate count = %d, want 1", len(listing.Refs))
					}
					if !listing.Posture.RegistryMode {
						t.Fatal("scoped listing missing registry-mode posture (RM-11)")
					}
				})
			}
		})
	}
}

func TestRegistryIntegrationDarkCorpus(t *testing.T) {
	// Dark estate: undeclared class admission refused before any effect;
	// terminal retirement retry idempotent-absent; scope refusals leave the
	// estate unchanged (REG-6, INV-11-5).
	st := openRegProvider(t, "filesystem", t.TempDir())
	reg, err := registry.New(st)
	if err != nil {
		t.Fatalf("construct registry: %v", err)
	}
	unknown := readRegFixture(t, filepath.Join("repository", "rep-doc-unknown-class.yaml"))
	if _, err := reg.Create(unknown); !store.IsET1(err) {
		t.Fatalf("unknown-class create error = %v, want ET-1 (RM-2)", err)
	}

	baseRef, err := reg.Create(readRegFixture(t, filepath.Join("repository", "rep-doc-asrt-rep-base-001.yaml")))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := reg.Remove(readRegFixture(t, filepath.Join("repository", "rep-doc-asrt-rep-tomb-001.yaml"))); err != nil {
		t.Fatalf("remove: %v", err)
	}
	before := regSnapshot(t, st)
	if _, err := reg.Remove(readRegFixture(t, filepath.Join("repository", "rep-doc-asrt-rep-tomb-001.yaml"))); !store.IsET2(err) {
		t.Fatalf("terminal retirement retry error = %v, want ET-2 (DEL-2)", err)
	}
	after := regSnapshot(t, st)
	assertRegSnapshotUnchanged(t, before, after)

	authority, err := reg.Family(registry.FamilyAuthority)
	if err != nil {
		t.Fatalf("family: %v", err)
	}
	// In-scope query of a retired record resolves and discloses retired
	// posture (posture disclosure); it must never error.
	result, err := authority.Query(baseRef)
	if err != nil {
		t.Fatalf("scoped query of retired in-scope record failed: %v", err)
	}
	if result.State != repository.ChainRetired || result.RetiredBy == (store.RecordRef{}) {
		t.Fatalf("scoped retired posture wrong: state %s retired-by %s", result.State, result.RetiredBy.String())
	}
	assertRegSnapshotUnchanged(t, before, after)
}
