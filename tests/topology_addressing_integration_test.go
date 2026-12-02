// WS-14-B integration verification (F14-2-D6 Verification Estate,
// ECOS-F:14:2): topology derivation, node testing, addressing resolution
// and the discovery chain exercised end-to-end over BOTH certified
// providers (filesystem and sqlite), with identical corpus seeds, and the
// provider-shake property verified: identical derivations, identical
// verdicts, identical resolutions and identical chain traces regardless of
// the certified storage provider.
package tests

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/addressing"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	fsprovider "github.com/chorais/lattice/internal/store/fs"
	sqliteprovider "github.com/chorais/lattice/internal/store/sqlite"
	"github.com/chorais/lattice/internal/topology"
)

const integrationFixtures = "fixtures"

// shakeProviders are the certified providers exercised by the shake.
var shakeProviders = []string{"filesystem", "sqlite"}

// shakeProvider abstracts one certified provider instance.
type shakeProvider struct {
	name  string
	store store.Store
	close func()
}

func openShakeProvider(name, root string) (shakeProvider, error) {
	switch name {
	case "filesystem":
		st, err := fsprovider.Open(root)
		return shakeProvider{name: name, store: st}, err
	case "sqlite":
		st, err := sqliteprovider.Open(root)
		return shakeProvider{name: name, store: st, close: func() { _ = st.Close() }}, err
	default:
		return shakeProvider{}, fmt.Errorf("unknown provider %q", name)
	}
}

// openShake opens a provider, registers cleanup and seeds the standard
// two-record corpus (one visible, one visibility-denied).
func openShake(t *testing.T, name string) shakeProvider {
	t.Helper()
	p, err := openShakeProvider(name, t.TempDir())
	if err != nil {
		t.Fatalf("open %s provider: %v", name, err)
	}
	if p.close != nil {
		t.Cleanup(p.close)
	}
	pos := readIntegrationFixture(t, filepath.Join("generated", "assertion-positive-full.yaml"))
	if _, err := p.store.Persist(pos); err != nil {
		t.Fatalf("seed positive fixture: %v", err)
	}
	if _, err := p.store.Persist(meshDoc(t)); err != nil {
		t.Fatalf("seed mesh fixture: %v", err)
	}
	return p
}

// readIntegrationFixture reads a fixture from the tests fixture estate.
func readIntegrationFixture(t *testing.T, rel string) []byte {
	t.Helper()
	doc, err := os.ReadFile(filepath.Join(integrationFixtures, rel))
	if err != nil {
		t.Fatalf("read fixture %s: %v", rel, err)
	}
	return doc
}

// meshDoc crafts a Mesh-classified assertion from the positive fixture (a
// fresh chain root: the supersession claim is cleared so two active records
// never supersede the same predecessor, INV-11-2).
func meshDoc(t *testing.T) []byte {
	t.Helper()
	doc := string(readIntegrationFixture(t, filepath.Join("generated", "assertion-positive-full.yaml")))
	doc = strings.Replace(doc, "Id: asrt-positive-001", "Id: asrt-mesh-001", 1)
	doc = strings.Replace(doc, "Visibility Classification: Standard", "Visibility Classification: Mesh", 1)
	doc = strings.Replace(doc,
		"  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
		"  Supersedes: []", 1)
	if !strings.Contains(doc, "Visibility Classification: Mesh") || !strings.Contains(doc, "Supersedes: []") {
		t.Fatal("mesh craft failed")
	}
	return []byte(doc)
}

// TestProviderShakeTopologyDerivation verifies identical topology
// derivations across the filesystem and sqlite providers over an identical
// corpus.
func TestProviderShakeTopologyDerivation(t *testing.T) {
	var graphs []string
	for _, name := range shakeProviders {
		p := openShake(t, name)
		state, err := topology.Derive(p.store)
		if err != nil {
			t.Fatalf("%s topology derivation: %v", name, err)
		}
		if report := state.Validate(); !report.Conformant {
			t.Fatalf("%s topology derivation non-conformant", name)
		}
		if state.Domain.Designation != topology.CoreDesignation {
			t.Fatalf("%s domain designation = %q", name, state.Domain.Designation)
		}
		// Both records counted by the owning boundary.
		auth, ok := state.Boundary("AUTHORITY")
		if !ok || auth.Records != 2 || auth.Active != 2 {
			t.Fatalf("%s AUTHORITY boundary counts wrong: %+v", name, auth)
		}
		graphs = append(graphs, state.Graph())
	}
	if graphs[0] != graphs[1] {
		t.Fatal("topology graph derivation differs between providers")
	}
}

// TestProviderShakeNodeVerdicts verifies identical node-test verdicts
// across providers: the Core candidate qualifies over both; an
// implementation-only candidate is refused over both (N-2).
func TestProviderShakeNodeVerdicts(t *testing.T) {
	impl := topology.Candidate{Name: "impl-estate", Surfaces: []string{"filesystem", "sqlite"}}
	var coreRender, implRender string
	for _, name := range shakeProviders {
		p := openShake(t, name)
		state, err := topology.Derive(p.store)
		if err != nil {
			t.Fatal(err)
		}
		core := topology.EvaluateNodeTest(state, topology.CoreCandidate())
		if !core.Qualifies {
			t.Fatalf("provider %s: core candidate must qualify", name)
		}
		refused := topology.EvaluateNodeTest(state, impl)
		if refused.Qualifies {
			t.Fatalf("provider %s: implementation-only candidate must not qualify (N-2)", name)
		}
		if coreRender == "" {
			coreRender, implRender = topology.RenderVerdict(core), topology.RenderVerdict(refused)
		} else if topology.RenderVerdict(core) != coreRender || topology.RenderVerdict(refused) != implRender {
			t.Fatalf("provider %s: verdict rendering differs across providers", name)
		}
	}
}

// TestProviderShakeResolution verifies identical resolution outcomes across
// providers: delivery for the visible record, an honest VISIBILITY-DENIED
// for the Mesh record, UNRESOLVED for a nonexistent identity.
func TestProviderShakeResolution(t *testing.T) {
	for _, name := range shakeProviders {
		t.Run(name, func(t *testing.T) {
			p := openShake(t, name)
			res, err := addressing.NewResolver(p.store)
			if err != nil {
				t.Fatalf("new resolver: %v", err)
			}

			deliverable := res.Resolve("assertion://asrt-positive-001")
			if !deliverable.Deliverable() || deliverable.Class != "FA-ASSERTION" {
				t.Fatalf("visible record must deliver: %+v", deliverable.Failure)
			}

			denied := res.Resolve("assertion://asrt-mesh-001")
			if !denied.Found || denied.Visible || denied.Document != nil {
				t.Fatalf("mesh record must be located but withheld: found=%v visible=%v", denied.Found, denied.Visible)
			}
			if denied.Failure == nil || denied.Failure.Kind != addressing.FailureVisibilityDenied {
				t.Fatalf("failure = %v, want VISIBILITY-DENIED", denied.Failure)
			}

			missing := res.Resolve("assertion://no-such-assertion")
			if missing.Found || missing.Failure == nil || missing.Failure.Kind != addressing.FailureUnresolved {
				t.Fatalf("nonexistent identity must be honestly unresolved: %+v", missing.Failure)
			}

			locator := res.Resolve("lattice://core/domain")
			if locator.Failure != nil || !locator.Found {
				t.Fatalf("domain locator must resolve: %v", locator.Failure)
			}
		})
	}
}

// TestProviderShakeRetiredChain verifies the retired-chain posture over
// both providers: located, never materialised.
func TestProviderShakeRetiredChain(t *testing.T) {
	for _, name := range shakeProviders {
		t.Run(name, func(t *testing.T) {
			p, err := openShakeProvider(name, t.TempDir())
			if err != nil {
				t.Fatalf("open %s provider: %v", name, err)
			}
			if p.close != nil {
				t.Cleanup(p.close)
			}
			if _, err := p.store.Persist(readIntegrationFixture(t, filepath.Join("repository", "rep-doc-asrt-rep-base-002.yaml"))); err != nil {
				t.Fatalf("seed base: %v", err)
			}
			if _, err := p.store.Persist(readIntegrationFixture(t, filepath.Join("repository", "rep-doc-asrt-rep-tomb-002.yaml"))); err != nil {
				t.Fatalf("seed tombstone: %v", err)
			}

			res, err := addressing.NewResolver(p.store)
			if err != nil {
				t.Fatalf("new resolver: %v", err)
			}
			r := res.Resolve("assertion://asrt-rep-base-002")
			if !r.Found || r.State != repository.ChainRetired || r.Document != nil {
				t.Fatalf("retired chain posture wrong: found=%v state=%s", r.Found, r.State)
			}
		})
	}
}

// TestProviderShakeDiscoveryChain verifies identical chain traces across
// providers: same narrowing counts, same ordering digest, monotonic.
func TestProviderShakeDiscoveryChain(t *testing.T) {
	scope := []string{"FA-ASSERTION", "FA-COLLECTION", "FA-ENGRAM", "FA-RELATIONSHIP"}
	var digests []string
	for _, name := range shakeProviders {
		t.Run(name, func(t *testing.T) {
			p := openShake(t, name)
			res, err := addressing.NewResolver(p.store)
			if err != nil {
				t.Fatalf("new resolver: %v", err)
			}

			trace, err := addressing.RunChain(p.store, addressing.ChainRequest{
				RequestID: "chain-shake-" + name,
				Classes:   scope,
			}, res)
			if err != nil {
				t.Fatalf("chain execution: %v", err)
			}
			if trace.Enumerated != 2 || trace.GovernanceAdmitted != 1 || trace.Discovered != 1 || trace.Resolved != 1 {
				t.Fatalf("narrowing counts wrong: %d/%d/%d/%d", trace.Enumerated, trace.GovernanceAdmitted, trace.Discovered, trace.Resolved)
			}
			if !trace.Monotonic || trace.OrderingDigest == "" {
				t.Fatalf("monotonic=%t digest=%q", trace.Monotonic, trace.OrderingDigest)
			}
			if !trace.Resolutions[0].Deliverable() {
				t.Fatal("chain resolution must deliver content")
			}
			digests = append(digests, trace.OrderingDigest)
		})
	}
	if len(digests) == 2 && digests[0] != digests[1] {
		t.Fatalf("ordering digest differs between providers: %q vs %q", digests[0], digests[1])
	}
}
