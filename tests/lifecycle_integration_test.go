// WS-14-C integration verification (F14-3B-D8, F14-3-D10; CG-C-5,
// CG-C-9, AC-CLI-12): the lifecycle operator surface exercised over BOTH
// path-rooted certified providers (filesystem and sqlite) at the operator
// session level, the registry/addressability integration gate (created
// objects become registered, discoverable, addressable and resolvable) and
// the cross-provider behavioural-equivalence digest: identical operator
// inputs produce identical operator-visible outcomes regardless of the
// certified storage provider.
package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
)

// openOperatorOn opens one operator session over the named certified
// provider at the given storage root and registers cleanup.
func openOperatorOn(t *testing.T, provider, root string) *operator.Session {
	t.Helper()
	s, err := operator.Open(invocation.ProviderSpec{Name: provider, Location: root})
	if err != nil {
		t.Fatalf("open %s operator session at %s: %v", provider, root, err)
	}
	t.Cleanup(s.Close)
	return s
}

// lifecycleTranscript executes the commissioned lifecycle sequence on one
// operator session and returns the operator-visible transcript: one line
// per outcome, in order. The sequence covers the full commissioned surface:
// create across all four lifecycle families, supersede (UPS-1), verify
// (ACTIVE), retire (DEL-1..4), verify (RETIRED), export and import round
// trip into a fresh estate (E2E-10).
func lifecycleTranscript(t *testing.T, provider string) []string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "estate")
	s := openOperatorOn(t, provider, root)

	// FF-4 (WS-B-5 M-B5-6): the engram craft's declared Understanding Event
	// reference must resolve in the session's estate — persist the producing
	// event through its own event layer first.
	persistUnderstandingEvent(t, s, "ue-lc-001")

	var tr []string
	note := func(format string, args ...any) {
		tr = append(tr, fmt.Sprintf(format, args...))
	}

	// Lifecycle creates across the four realised families (AC-B3-1).
	ref, err := s.Create(operator.ClassAssertion, operator.CreateRequest{
		ID:        "lc-assertion",
		Statement: "Integration equivalence assertion.",
	})
	if err != nil {
		t.Fatalf("%s assertion create: %v", provider, err)
	}
	note("CREATE %s", ref)
	if _, err := s.Create(operator.ClassPerspective, operator.CreateRequest{ID: "lc-perspective"}); err != nil {
		t.Fatalf("%s perspective create: %v", provider, err)
	}
	note("CREATE %s/%s", operator.ClassPerspective, "lc-perspective")
	if _, err := s.Create(operator.ClassLens, operator.CreateRequest{ID: "lc-lens"}); err != nil {
		t.Fatalf("%s lens create: %v", provider, err)
	}
	note("CREATE %s/%s", operator.ClassLens, "lc-lens")
	ref, err = s.Create(operator.ClassEngram, attributedRequest(operator.CreateRequest{
		ID:                 "lc-engram",
		PerspectiveRef:     "lc-perspective",
		KnowledgeRef:       "lc-assertion",
		UnderstandingEvent: "ue-lc-001",
	}))
	if err != nil {
		t.Fatalf("%s engram create: %v", provider, err)
	}
	note("CREATE %s", ref)

	// Supersede the assertion chain (UPS-1): the tip advances.
	ref, outcome, err := s.Update(operator.ClassAssertion, "lc-assertion",
		operator.CreateRequest{Statement: "The successor statement."})
	if err != nil || outcome != operator.OutcomeSuperseded {
		t.Fatalf("%s assertion update: outcome %v err %v", provider, outcome, err)
	}
	note("UPDATE %s %s", outcome, ref)

	// Verify the active chains (E2E-6 posture).
	for _, tc := range []struct{ class, id string }{
		{operator.ClassAssertion, "lc-assertion"},
		{operator.ClassEngram, "lc-engram"},
	} {
		st, err := s.Verify(tc.class, tc.id)
		if err != nil || !st.Found || st.State != string(repository.ChainActive) {
			t.Fatalf("%s verify %s/%s: state %q found %v err %v", provider, tc.class, tc.id, st.State, st.Found, err)
		}
		note("VERIFY %s/%s %s", tc.class, tc.id, st.State)
	}

	// Retire the lens (DEL-1..4): terminal, tombstone-carrying.
	tomb, err := s.Retire(operator.ClassLens, "lc-lens")
	if err != nil {
		t.Fatalf("%s lens retire: %v", provider, err)
	}
	note("RETIRE %s", tomb)
	st, err := s.Verify(operator.ClassLens, "lc-lens")
	if err != nil || st.State != string(repository.ChainRetired) {
		t.Fatalf("%s lens verify after retire: state %q err %v", provider, st.State, err)
	}
	note("VERIFY %s/%s %s", operator.ClassLens, "lc-lens", st.State)

	// Export the current assertion (chain tip) and import it into a fresh
	// estate: CREATED first, PRESENT-IDENTICAL on re-import (E2E-10).
	env, err := s.Export(operator.ClassAssertion, "lc-assertion")
	if err != nil {
		t.Fatalf("%s export: %v", provider, err)
	}
	note("EXPORT %s", env.ID)
	other := openOperatorOn(t, provider, filepath.Join(t.TempDir(), "other-estate"))
	ref, outcome, err = other.Import(operator.ClassAssertion, []byte(env.Document))
	if err != nil || outcome != operator.OutcomeCreated {
		t.Fatalf("%s import into fresh estate: outcome %v err %v", provider, outcome, err)
	}
	note("IMPORT %s %s", outcome, ref)
	_, outcome, err = other.Import(operator.ClassAssertion, []byte(env.Document))
	if err != nil || outcome != operator.OutcomePresentIdentical {
		t.Fatalf("%s re-import: outcome %v err %v", provider, outcome, err)
	}
	note("IMPORT %s", outcome)

	return tr
}

// TestLifecycleProviderEquivalence verifies behavioural equivalence
// (CG-C-9, AC-CLI-12, AC-B3-11): the identical lifecycle sequence produces
// the identical operator-visible transcript on filesystem and sqlite.
func TestLifecycleProviderEquivalence(t *testing.T) {
	fs := lifecycleTranscript(t, "filesystem")
	sql := lifecycleTranscript(t, "sqlite")
	fsDigest := transcriptDigest(fs)
	sqlDigest := transcriptDigest(sql)
	if fsDigest != sqlDigest {
		t.Fatalf("provider divergence:\nfilesystem:\n%s\nsqlite:\n%s",
			strings.Join(fs, "\n"), strings.Join(sql, "\n"))
	}
	if len(fs) == 0 {
		t.Fatal("empty lifecycle transcript")
	}
}

func transcriptDigest(lines []string) string {
	h := sha256.Sum256([]byte(strings.Join(lines, "\n")))
	return hex.EncodeToString(h[:])
}

// TestRegistryIntegrationGate realises CG-C-5 (AC-B3-3, AC-B3-4): objects
// created through the lifecycle operator become registered, addressable,
// resolvable and registry-discoverable on the same estate — including the
// superseded chain tip and with retired identities excluded from discovery.
func TestRegistryIntegrationGate(t *testing.T) {
	s := openOperatorOn(t, "filesystem", filepath.Join(t.TempDir(), "estate"))

	if _, err := s.Create(operator.ClassAssertion, operator.CreateRequest{
		ID:        "gate-assertion",
		Statement: "Registry integration gate.",
	}); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, _, err := s.Update(operator.ClassAssertion, "gate-assertion",
		operator.CreateRequest{Statement: "The successor."}); err != nil {
		t.Fatalf("update: %v", err)
	}
	tip := "gate-assertion-2"

	// Addressable + resolvable (AC-B3-3): the canonical address resolves
	// through the certified engine onto the current chain tip.
	res := s.Resolver.Resolve("assertion://gate-assertion")
	if !res.Found {
		t.Fatalf("resolve assertion://gate-assertion: not found; trace %v", res.Trace)
	}
	if res.State != repository.ChainActive {
		t.Fatalf("resolve state = %s, want ACTIVE", res.State)
	}
	if res.Ref.ID != tip {
		t.Fatalf("resolved ref = %s, want tip %s", res.Ref, tip)
	}
	if len(res.Document) == 0 {
		t.Fatal("resolution delivered no document for an ACTIVE record")
	}

	// Registry-discoverable (AC-B3-4): the created family appears in the
	// addressability enumeration with the correct family and scheme.
	recs, err := s.Resolver.LookupAddresses(operator.ClassAssertion, "assertion")
	if err != nil {
		t.Fatalf("lookup addresses: %v", err)
	}
	found := false
	for _, r := range recs {
		if r.Ref.ID == tip {
			found = true
			if r.Family == "" || r.Scheme != "assertion" {
				t.Fatalf("enumerated record %s family %q scheme %q", r.Ref, r.Family, r.Scheme)
			}
			if r.State != repository.ChainActive {
				t.Fatalf("enumerated record %s state = %s", r.Ref, r.State)
			}
		}
	}
	if !found {
		t.Fatalf("created assertion tip %s absent from registry enumeration (%d records)", tip, len(recs))
	}

	// Retirement removes the identity from active discovery (DEL-3) while
	// the chain remains addressable with its RETIRED state disclosed.
	if _, err := s.Retire(operator.ClassAssertion, "gate-assertion"); err != nil {
		t.Fatalf("retire: %v", err)
	}
	res = s.Resolver.Resolve("assertion://gate-assertion")
	if !res.Found {
		t.Fatal("retired chain became unaddressable (retirement is a state, not an absence)")
	}
	if res.State != repository.ChainRetired {
		t.Fatalf("retired resolution state = %s, want RETIRED", res.State)
	}
	recs, err = s.Resolver.LookupAddresses(operator.ClassAssertion, "assertion")
	if err != nil {
		t.Fatalf("lookup after retire: %v", err)
	}
	for _, r := range recs {
		if strings.HasPrefix(r.Ref.ID, "gate-assertion") {
			t.Fatalf("retired chain still enumerated as current: %s state %s", r.Ref, r.State)
		}
	}
}

// TestImportRegistryDiscoverable realises AC-B3-5: imported objects become
// queryable and registry-discoverable in the importing estate.
func TestImportRegistryDiscoverable(t *testing.T) {
	src := openOperatorOn(t, "filesystem", filepath.Join(t.TempDir(), "src"))
	dst := openOperatorOn(t, "filesystem", filepath.Join(t.TempDir(), "dst"))

	if _, err := src.Create(operator.ClassAssertion, operator.CreateRequest{
		ID:        "imported-assertion",
		Statement: "Imported and discoverable.",
	}); err != nil {
		t.Fatalf("create: %v", err)
	}
	env, err := src.Export(operator.ClassAssertion, "imported-assertion")
	if err != nil {
		t.Fatalf("export: %v", err)
	}
	if _, outcome, err := dst.Import(operator.ClassAssertion, []byte(env.Document)); err != nil || outcome != operator.OutcomeCreated {
		t.Fatalf("import: outcome %v err %v", outcome, err)
	}

	st, err := dst.Status(operator.ClassAssertion, "imported-assertion")
	if err != nil || !st.Found || st.State != string(repository.ChainActive) {
		t.Fatalf("imported object queryable: found %v state %q err %v", st.Found, st.State, err)
	}
	res := dst.Resolver.Resolve("assertion://imported-assertion")
	if !res.Found || res.Ref != (store.RecordRef{Class: operator.ClassAssertion, ID: "imported-assertion"}) {
		t.Fatalf("imported object resolvable: found %v ref %s", res.Found, res.Ref)
	}
	recs, err := dst.Resolver.LookupAddresses(operator.ClassAssertion, "assertion")
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	for _, r := range recs {
		if r.Ref.ID == "imported-assertion" {
			return // discoverable — gate holds
		}
	}
	t.Fatalf("imported perspective absent from registry enumeration (%d records)", len(recs))
}
