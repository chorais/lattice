// Addressing package tests (WS-14-B F14-2-D2 Addressing Core, F14-2-D3
// Discovery Realisation): identity discipline, address parsing and the
// AA-1 designation boundary, resolution engine outcomes (delivery,
// visibility denial, unresolved, no-authority, retired), locator-plane
// renderings, and the executable DM-1 discovery chain.
package addressing

import (
	"os"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store/fs"
)

const fixturesDir = "../../tests/fixtures/generated"
const repositoryDir = "../../tests/fixtures/repository"

// newAddressingStore opens a fresh filesystem provider.
func newAddressingStore(t *testing.T) *fs.Provider {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return st
}

// readDoc reads a fixture document.
func readDoc(t *testing.T, dir, file string) []byte {
	t.Helper()
	doc, err := os.ReadFile(dir + "/" + file)
	if err != nil {
		t.Fatalf("read %s/%s: %v", dir, file, err)
	}
	return doc
}

// persistDoc persists a document into the store.
func persistDoc(t *testing.T, st *fs.Provider, doc []byte) {
	t.Helper()
	if _, err := st.Persist(doc); err != nil {
		t.Fatalf("persist fixture: %v", err)
	}
}

// meshAssertionDoc crafts a Mesh-classified assertion from the positive
// fixture (same craft as the discovery corpus seeds): Mesh is a valid
// layer-1 classification marker and the B-7 gate denies its access
// fail-closed.
func meshAssertionDoc(t *testing.T) []byte {
	t.Helper()
	doc := readDoc(t, fixturesDir, "assertion-positive-full.yaml")
	out := strings.Replace(string(doc), "Id: asrt-positive-001", "Id: asrt-mesh-001", 1)
	out = strings.Replace(out, "Visibility Classification: Standard", "Visibility Classification: Mesh", 1)
	// Clear the supersession claim: the mesh record is a fresh chain root,
	// and two active records superseding the same predecessor is an
	// INV-11-2 estate conflict that fail-closed derivation must refuse.
	supersedes := "  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000"
	out = strings.Replace(out, supersedes, "  Supersedes: []", 1)
	if !strings.Contains(out, "Visibility Classification: Mesh") || !strings.Contains(out, "Supersedes: []") {
		t.Fatalf("mesh assertion craft failed: classification or supersession marker not replaced")
	}
	return []byte(out)
}

// seededResolver persists the standard corpus (one visible assertion, one
// mesh-denied assertion) and constructs the resolver over the seeded store.
func seededResolver(t *testing.T) (*fs.Provider, *Resolver) {
	t.Helper()
	st := newAddressingStore(t)
	persistDoc(t, st, readDoc(t, fixturesDir, "assertion-positive-full.yaml"))
	persistDoc(t, st, meshAssertionDoc(t))
	res, err := NewResolver(st)
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	return st, res
}

// --- Identity discipline -------------------------------------------------

func TestIdentityRoundTrip(t *testing.T) {
	id, err := ParseIdentity("asrt-positive-001")
	if err != nil {
		t.Fatalf("parse opaque identity: %v", err)
	}
	if !id.Opaque() || !id.Local() || id.Namespace != "" || id.Name != "asrt-positive-001" {
		t.Fatalf("opaque identity parsed wrong: %+v", id)
	}
	if id.String() != "asrt-positive-001" {
		t.Fatalf("identity round trip = %q", id.String())
	}

	id, err = ParseIdentity("core/asrt-positive-001")
	if err != nil {
		t.Fatalf("parse designated identity: %v", err)
	}
	if id.Namespace != LocalDesignation || !id.Local() || id.Opaque() {
		t.Fatalf("designated identity parsed wrong: %+v", id)
	}
	if id.String() != "core/asrt-positive-001" {
		t.Fatalf("designated identity round trip = %q", id.String())
	}

	id, err = ParseIdentity("ns/name@v2")
	if err != nil {
		t.Fatalf("parse versioned identity: %v", err)
	}
	if id.Version != "v2" {
		t.Fatalf("version = %q", id.Version)
	}
	// The version is never rendered: the register declares no version
	// dimension (record-model fidelity).
	if id.String() != "ns/name" {
		t.Fatalf("versioned identity rendered as %q, want version omitted", id.String())
	}

	for _, bad := range []string{"", "ns/", "/name", "a/b/c", "name@"} {
		if _, err := ParseIdentity(bad); err == nil {
			t.Fatalf("identity %q must be refused", bad)
		}
	}
}

// --- Address parsing ------------------------------------------------------

func TestParseAddressValid(t *testing.T) {
	addr, fail := ParseAddress("assertion://asrt-positive-001")
	if fail != nil {
		t.Fatalf("opaque object address refused: %s", fail.Detail)
	}
	if addr.Kind != KindObject || addr.Scheme != "assertion" || addr.Plane != "KNOWLEDGE" {
		t.Fatalf("opaque object address classified wrong: %+v", addr)
	}
	if addr.Identity.Name != "asrt-positive-001" || addr.Identity.Namespace != "" {
		t.Fatalf("object identity parsed wrong: %+v", addr.Identity)
	}

	addr, fail = ParseAddress("assertion://core/asrt-positive-001")
	if fail != nil {
		t.Fatalf("designated object address refused: %s", fail.Detail)
	}
	if addr.Designation != LocalDesignation {
		t.Fatalf("designation = %q, want %q", addr.Designation, LocalDesignation)
	}

	addr, fail = ParseAddress("chorais://FA-ASSERTION")
	if fail != nil {
		t.Fatalf("registry-mode address refused: %s", fail.Detail)
	}
	if addr.Kind != KindRegistryMode || addr.Class != "FA-ASSERTION" || addr.Plane != "REGISTRY" {
		t.Fatalf("registry-mode address classified wrong: %+v", addr)
	}

	addr, fail = ParseAddress("lattice://core/scope/AUTHORITY")
	if fail != nil {
		t.Fatalf("locator address refused: %s", fail.Detail)
	}
	if addr.Kind != KindLocator || addr.Locator != LocatorScope || addr.LocatorRest != "AUTHORITY" || addr.Plane != "LOCATOR" {
		t.Fatalf("locator address classified wrong: %+v", addr)
	}
}

// TestParseAddressForeignDesignation verifies AA-1: an address naming a
// foreign designation is refused at parse, before any consultation.
func TestParseAddressForeignDesignation(t *testing.T) {
	for _, raw := range []string{"assertion://foreign/id", "lattice://foreign/node/x"} {
		_, fail := ParseAddress(raw)
		if fail == nil {
			t.Fatalf("address %q must be refused (AA-1)", raw)
		}
		if fail.Kind != FailureAuthorityBoundary || fail.Rule != RuleAA1 {
			t.Fatalf("address %q refused with %s (%s), want AUTHORITY-BOUNDARY (AA-1)", raw, fail.Kind, fail.Rule)
		}
	}
}

func TestParseAddressRefusals(t *testing.T) {
	for _, raw := range []string{
		"",
		"no-scheme-separator",
		"chorais://FA-ASSERTION/extra",
		"lattice://core/unknown-kind/x",
		"lattice://core/scope/",
		"://id",
	} {
		if _, fail := ParseAddress(raw); fail == nil {
			t.Fatalf("address %q must be refused as invalid", raw)
		}
	}
}

func TestSchemeForClass(t *testing.T) {
	for _, tc := range []struct{ class, want string }{
		{"FA-ASSERTION", "assertion"},
		{"FB-GOVERNANCE-RECORDS", "governance-records"},
		{"FC-LATTICE", "lattice"},
		{"FD-ROUTE", "route"},
		{"FABRIC-FF-B", "ff-b"},
		{"ECOS-LIFECYCLE-X", "lifecycle-x"},
		{"FF-UNKNOWN", "unknown"},
	} {
		if got := SchemeForClass(tc.class); got != tc.want {
			t.Fatalf("SchemeForClass(%s) = %q, want %q", tc.class, got, tc.want)
		}
	}
}

// --- Resolution engine ----------------------------------------------------

// TestResolveDelivers verifies content delivery through the full staged
// procedure: authority consultation, registry lookup, chain state,
// revalidation and the B-7 gate (VG-2).
func TestResolveDelivers(t *testing.T) {
	_, res := seededResolver(t)

	for _, raw := range []string{"assertion://asrt-positive-001", "assertion://core/asrt-positive-001"} {
		r := res.Resolve(raw)
		if !r.Deliverable() {
			t.Fatalf("resolve %s: not deliverable: %+v", raw, r.Failure)
		}
		if r.Kind != ResolutionObject || r.Class != "FA-ASSERTION" {
			t.Fatalf("resolve %s: kind=%s class=%s", raw, r.Kind, r.Class)
		}
		if r.State != repository.ChainActive || !r.Found || !r.Visible {
			t.Fatalf("resolve %s: found=%v visible=%v state=%s", raw, r.Found, r.Visible, r.State)
		}
		if len(r.Document) == 0 || len(r.Trace) == 0 {
			t.Fatalf("resolve %s: document and trace must be present", raw)
		}
	}
}

// TestResolveDeterministic verifies resolution is deterministic and
// repeatable: identical requests produce identical traces and content.
func TestResolveDeterministic(t *testing.T) {
	_, res := seededResolver(t)
	a := res.Resolve("assertion://asrt-positive-001")
	b := res.Resolve("assertion://asrt-positive-001")
	if a.Deliverable() != b.Deliverable() || string(a.Document) != string(b.Document) {
		t.Fatal("resolution is not deterministic across identical requests")
	}
	if len(a.Trace) != len(b.Trace) {
		t.Fatalf("trace lengths differ: %d vs %d", len(a.Trace), len(b.Trace))
	}
	for i := range a.Trace {
		if a.Trace[i] != b.Trace[i] {
			t.Fatalf("trace step %d differs: %q vs %q", i, a.Trace[i], b.Trace[i])
		}
	}
}

// TestResolveVisibilityDenied verifies the VG-2 fail-closed plane: a Mesh
// record is located (Found) but its content is withheld with a typed,
// honest denial — never fabricated as delivery.
func TestResolveVisibilityDenied(t *testing.T) {
	_, res := seededResolver(t)
	r := res.Resolve("assertion://asrt-mesh-001")
	if !r.Found {
		t.Fatal("mesh record must be located (visibility is not existence)")
	}
	if r.Visible || r.Document != nil || r.Deliverable() {
		t.Fatal("denied record must not deliver content")
	}
	if r.Failure == nil || r.Failure.Kind != FailureVisibilityDenied {
		t.Fatalf("failure kind = %v, want VISIBILITY-DENIED", r.Failure)
	}
}

func TestResolveUnresolved(t *testing.T) {
	_, res := seededResolver(t)
	r := res.Resolve("assertion://no-such-assertion")
	if r.Found || r.Deliverable() {
		t.Fatal("nonexistent identity must not resolve")
	}
	if r.Failure == nil || r.Failure.Kind != FailureUnresolved {
		t.Fatalf("failure kind = %v, want UNRESOLVED", r.Failure)
	}
}

// TestResolveNoAuthority verifies that the plugins mode carries no
// authority in the single-estate posture and refuses with a typed failure.
func TestResolveNoAuthority(t *testing.T) {
	_, res := seededResolver(t)
	r := res.Resolve("plugins://anything")
	if r.Failure == nil || r.Failure.Kind != FailureNoAuthority {
		t.Fatalf("failure kind = %v, want NO-AUTHORITY", r.Failure)
	}
}

func TestResolveRegistryMode(t *testing.T) {
	_, res := seededResolver(t)

	r := res.Resolve("chorais://FA-ASSERTION")
	if r.Failure != nil {
		t.Fatalf("registry mode refused: %s", r.Failure.Detail)
	}
	if r.Kind != ResolutionRegistryMode || !r.Found || r.Class != "FA-ASSERTION" {
		t.Fatalf("registry mode classified wrong: kind=%s found=%v class=%s", r.Kind, r.Found, r.Class)
	}

	r = res.Resolve("chorais://NO-SUCH-CLASS")
	if r.Failure == nil {
		t.Fatal("undeclared class designation must be refused")
	}
}

// TestResolveLocators verifies every declared locator-plane rendering
// resolves against the derived topology state, and undeclared renderings
// refuse loudly (AM-6).
func TestResolveLocators(t *testing.T) {
	_, res := seededResolver(t)

	happy := []struct {
		raw  string
		kind ResolutionKind
	}{
		{"lattice://core/domain", ResolutionLocatorDomain},
		{"lattice://core/node/core", ResolutionLocatorNode},
		{"lattice://core/scope/AUTHORITY", ResolutionLocatorScope},
		{"lattice://core/boundary/ROUTING", ResolutionLocatorBndry},
		{"lattice://core/route/**", ResolutionLocatorRoute},
		{"lattice://core/class/FA-ASSERTION", ResolutionLocatorClass},
	}
	for _, tc := range happy {
		r := res.Resolve(tc.raw)
		if r.Failure != nil {
			t.Fatalf("resolve %s: refused: %s", tc.raw, r.Failure.Detail)
		}
		if r.Kind != tc.kind || !r.Found {
			t.Fatalf("resolve %s: kind=%s found=%v", tc.raw, r.Kind, r.Found)
		}
		if r.LocatorNote == "" {
			t.Fatalf("resolve %s: locator-plane disclosure missing (TD-7R/SL-1)", tc.raw)
		}
	}

	refused := []struct{ raw, rule string }{
		{"lattice://core/node/other", "DT-6"},
		{"lattice://core/scope/NOPE", "TD-7R"},
		{"lattice://core/boundary/NOPE", "N-5"},
		{"lattice://core/route/concrete-route", "AM-6"},
	}
	for _, tc := range refused {
		r := res.Resolve(tc.raw)
		if r.Failure == nil {
			t.Fatalf("locator %s must be refused", tc.raw)
		}
		if r.Failure.Kind != FailureUnresolved || !strings.Contains(r.Failure.Rule, tc.rule) {
			t.Fatalf("locator %s refused with %s (%s), want UNRESOLVED (%s)", tc.raw, r.Failure.Kind, r.Failure.Rule, tc.rule)
		}
	}
}

// TestResolveRetiredChain verifies the registry query discipline: a retired
// chain is located but its content is never materialised.
func TestResolveRetiredChain(t *testing.T) {
	st := newAddressingStore(t)
	persistDoc(t, st, readDoc(t, repositoryDir, "rep-doc-asrt-rep-base-002.yaml"))
	persistDoc(t, st, readDoc(t, repositoryDir, "rep-doc-asrt-rep-tomb-002.yaml"))
	res, err := NewResolver(st)
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}

	r := res.Resolve("assertion://asrt-rep-base-002")
	if !r.Found {
		t.Fatal("retired chain must be located")
	}
	if r.State != repository.ChainRetired {
		t.Fatalf("chain state = %s, want RETIRED", r.State)
	}
	if r.Document != nil || r.Deliverable() {
		t.Fatal("retired chain content must never be materialised")
	}
}

// --- Discovery chain (DM-1 executable) ------------------------------------

// chainScope is the full discovery-effective scope of the realised estate.
var chainScope = []string{"FA-ASSERTION", "FA-COLLECTION", "FA-ENGRAM", "FA-RELATIONSHIP"}

// TestChainEndToEnd executes the full DM-1 chain over the seeded corpus and
// verifies every stage: governance filter (with an honest content-free
// visibility denial), discovery delegation, designation handoff, and
// resolution delivery — with monotonic narrowing throughout.
func TestChainEndToEnd(t *testing.T) {
	st, res := seededResolver(t)

	trace, err := RunChain(st, ChainRequest{RequestID: "chain-e2e-001", Classes: chainScope}, res)
	if err != nil {
		t.Fatalf("chain execution: %v", err)
	}
	if trace.Enumerated != 2 {
		t.Fatalf("enumerated = %d, want 2 (visible + mesh candidates)", trace.Enumerated)
	}
	if trace.GovernanceAdmitted != 1 {
		t.Fatalf("governance admitted = %d, want 1 (mesh denied)", trace.GovernanceAdmitted)
	}
	if trace.VisibilityDenied != 1 {
		t.Fatalf("visibility denials = %d, want 1 (content-free)", trace.VisibilityDenied)
	}
	if trace.Collected != 1 || trace.Discovered != 1 || trace.Designated != 1 || trace.Resolved != 1 {
		t.Fatalf("narrowing counts wrong: collected %d, discovered %d, designated %d, resolved %d",
			trace.Collected, trace.Discovered, trace.Designated, trace.Resolved)
	}
	if !trace.Monotonic {
		t.Fatal("monotonic narrowing must hold")
	}
	if trace.OrderingDigest == "" || trace.DiscoveryRecord == "" {
		t.Fatal("ordering digest and discovery record must be disclosed")
	}
	if len(trace.Stages) != 6 {
		t.Fatalf("stages = %d, want 6", len(trace.Stages))
	}
	if len(trace.Resolutions) != 1 || !trace.Resolutions[0].Deliverable() {
		t.Fatalf("chain resolution must deliver content: %+v", trace.Resolutions)
	}
	rendered := trace.Render()
	if !strings.Contains(rendered, "monotonic true") {
		t.Fatalf("rendered trace missing narrowing disclosure:\n%s", rendered)
	}
}

// TestChainRequestIdentityCollision verifies the discovery identity
// discipline: the discovery record identity is the request identity
// verbatim; a collision fails closed.
func TestChainRequestIdentityCollision(t *testing.T) {
	st, res := seededResolver(t)
	req := ChainRequest{RequestID: "chain-collision-001", Classes: chainScope}
	if _, err := RunChain(st, req, res); err != nil {
		t.Fatalf("first execution: %v", err)
	}
	if _, err := RunChain(st, req, res); err == nil {
		t.Fatal("repeated request identity must fail closed (discovery record identity collision)")
	}
}

// TestChainDeterministicOrdering verifies the canonical ordering digest is
// stable across independent executions over an identical corpus.
func TestChainDeterministicOrdering(t *testing.T) {
	st, res := seededResolver(t)
	a, err := RunChain(st, ChainRequest{RequestID: "chain-order-a", Classes: chainScope}, res)
	if err != nil {
		t.Fatalf("first execution: %v", err)
	}
	b, err := RunChain(st, ChainRequest{RequestID: "chain-order-b", Classes: chainScope}, res)
	if err != nil {
		t.Fatalf("second execution: %v", err)
	}
	if a.OrderingDigest == "" || a.OrderingDigest != b.OrderingDigest {
		t.Fatalf("ordering digest not deterministic: %q vs %q", a.OrderingDigest, b.OrderingDigest)
	}
}

// TestChainCollectionFilterIsSubsetOnly verifies the DM-8 accelerator
// narrows, never widens: a filter class outside the requested scope is
// refused.
func TestChainCollectionFilterIsSubsetOnly(t *testing.T) {
	st, res := seededResolver(t)
	_, err := RunChain(st, ChainRequest{
		RequestID:        "chain-filter-001",
		Classes:          chainScope,
		CollectionFilter: []string{"FA-LENS"},
	}, res)
	if err == nil || !strings.Contains(err.Error(), "narrows, never widens") {
		t.Fatalf("out-of-scope collection filter must be refused: %v", err)
	}
}

// TestChainOutOfScopeDenial verifies the honest, terminal content-free
// discovery denial when the requested scope includes a class outside the
// discovery-effective estate: the chain discloses the denial and never
// fabricates results.
func TestChainOutOfScopeDenial(t *testing.T) {
	st, res := seededResolver(t)
	trace, err := RunChain(st, ChainRequest{
		RequestID: "chain-deny-001",
		Classes:   []string{"FA-ASSERTION", "FA-LENS"},
	}, res)
	if err != nil {
		t.Fatalf("content-free denial must not be an error: %v", err)
	}
	if trace.Discovered != 0 {
		t.Fatalf("denied discovery must yield no results: %d", trace.Discovered)
	}
	if !trace.Monotonic {
		t.Fatal("monotonic narrowing must hold across a denial")
	}
	found := false
	for _, s := range trace.Stages {
		for _, line := range s.Lines {
			if strings.Contains(line, "DISCOVERY DENIAL") {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("denial trace must be disclosed loudly")
	}
}

// TestChainRefusals verifies fail-closed request validation.
func TestChainRefusals(t *testing.T) {
	st, res := seededResolver(t)
	if _, err := RunChain(st, ChainRequest{Classes: chainScope}, res); err == nil {
		t.Fatal("empty request identity must be refused")
	}
	if _, err := RunChain(st, ChainRequest{RequestID: "chain-x"}, res); err == nil {
		t.Fatal("empty scope must be refused")
	}
}
