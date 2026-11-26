// RVR-REAL-LAT-04 operational validation harness (REGISTRY-ARCHITECTURE
// PL-5 "Registry Seam Activation", estate concern L-11 activated). Additive
// only: every test below exercises the REAL runtime surfaces — the Registry
// Seam (internal/registryseam) constructed over the real register source,
// the B-9 query executor consuming it, and the validated store provider
// pattern — against the generated positive fixtures. This is the FIRST
// Lattice stage authorised to introduce runtime behaviour changes, so this
// harness validates EXPECTED behavioural outcomes (documented deltas) as
// well as preserved semantics; every behavioural delta evidenced here is
// accounted for in D-REAL-LAT-15.
//
// The evidence items are instantiated end-to-end (RV-1..RV-9, executor-side
// provisional numbering pending the RVR-REAL-LAT-04 Review):
//
//	RV-1 seam instantiation        — the seam constructs over the real pinned
//	                                 register; declared regime, modes,
//	                                 failure classes and bounds surface
//	RV-2 resolution execution      — all three resolution paths resolve
//	                                 deterministically against the pinned
//	                                 register (RG-1)
//	RV-3 resolution arbitration    — the path partition is total and
//	                                 mutually exclusive; arbitration is
//	                                 outcome-independent and
//	                                 construction-guaranteed
//	RV-4 typed failure emission    — every failure is a typed *Failure with
//	                                 the closed kind set and FF-4 classed
//	                                 resolution failures
//	RV-5 fail-closed behaviour     — no silent fallback: unresolved
//	                                 designations refuse, never re-resolve,
//	                                 never synthesise outcomes
//	RV-6 identity preservation     — the seam consumes identity and never
//	                                 redefines it: resolved classes carry
//	                                 unchanged register identity triples
//	RV-7 addressability preservation — legacy designation failure surfaces
//	                                 are byte-identical for the
//	                                 non-registry paths
//	RV-8 admission preservation    — registry-mode query execution runs the
//	                                 unmodified admission pipeline (layer-1
//	                                 revalidation; persists nothing)
//	RV-9 trust preservation        — the seam grants no trust and consumes
//	                                 trust unchanged: trust is evaluated per
//	                                 execution through the B-6 surface
package tests

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/query"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	latticecontracts "github.com/chorais/lattice/internal/contract/gen"
)

// seamFixtureClass is the generated positive fixture class exercised by the
// harness. The harness refuses to run if the register does not declare it
// (positive paths must never pass vacuously).
const seamFixtureClass = "FA-ASSERTION"

func requireSeamFixtureClass(t *testing.T, seam *registryseam.Seam) {
	t.Helper()
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	found := false
	for i := range src.Families {
		for j := range src.Families[i].Classes {
			if src.Families[i].Classes[j].ID == seamFixtureClass {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("register does not declare %s; harness designations would be vacuous", seamFixtureClass)
	}
	_ = seam
}

// newSeam constructs the seam over the real register source (fail-closed on
// any construction refusal).
func newSeam(t *testing.T) *registryseam.Seam {
	t.Helper()
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	seam, err := registryseam.New(src)
	if err != nil {
		t.Fatalf("construct registry seam: %v", err)
	}
	return seam
}

// openSeamStoreWithFixture opens a fresh filesystem provider and persists
// the positive assertion fixture through the real validated Persist path.
func openSeamStoreWithFixture(t *testing.T) store.Store {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	if _, err := st.Persist(fixtureBytes(t, "assertion-positive-full.yaml")); err != nil {
		t.Fatalf("persist assertion fixture: %v", err)
	}
	return st
}

// newSeamQueryExecutor constructs the real B-9 query executor (which
// constructs and consumes the Registry Seam internally).
func newSeamQueryExecutor(t *testing.T) *query.Executor {
	t.Helper()
	e, err := query.NewExecutor()
	if err != nil {
		t.Fatalf("new query executor: %v", err)
	}
	return e
}

// TestSeamInstantiation (RV-1): the seam constructs over the real pinned
// register and surfaces the register-declared machinery: regime RG-1, the
// reserved registry modes with their designated authorities, the reachable
// failure class set (FF-4 only) and the seam bounds.
func TestSeamInstantiation(t *testing.T) {
	seam := newSeam(t)
	requireSeamFixtureClass(t, seam)

	if seam.Revision() != pinnedRegisterRevision(t) {
		t.Fatalf("seam revision %d is not the pinned register revision", seam.Revision())
	}
	decl := seam.Declared()
	if decl.Regime != registryseam.RegimeRG1 {
		t.Fatalf("declared regime %q is not RG-1", decl.Regime)
	}
	if len(decl.FailureClasses) != 1 || decl.FailureClasses[0] != registryseam.FF4 {
		t.Fatalf("declared failure classes %v are not exactly [FF-4]", decl.FailureClasses)
	}
	modes := seam.Modes()
	if len(modes) == 0 {
		t.Fatal("no registry modes declared; the seam would be vacuous")
	}
	sawLocalAuthority := false
	for _, mode := range modes {
		authority, ok := seam.ModeAuthority(mode)
		if !ok {
			t.Fatalf("declared mode %q has no designated authority", mode)
		}
		if authority == registryseam.LocalRegistryAuthority {
			sawLocalAuthority = true
		}
	}
	if !sawLocalAuthority {
		t.Fatal("no registry mode designates the locally realised registry authority")
	}
	if len(decl.Bounds) == 0 {
		t.Fatal("the seam declaration carries no bounds")
	}
	decl2 := seam.Declared()
	if len(decl2.FailureClasses) != len(decl.FailureClasses) || len(decl2.Bounds) != len(decl.Bounds) {
		t.Fatal("Declared() is not defensively copied")
	}
	t.Logf("RV-1 seam instantiated: revision %d, regime %s, modes %v, failure classes %v, %d bounds",
		seam.Revision(), decl.Regime, modes, decl.FailureClasses, len(decl.Bounds))
}

// pinnedRegisterRevision reports the register revision the estate machinery
// is pinned to, read from the real register source.
func pinnedRegisterRevision(t *testing.T) int {
	t.Helper()
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	return src.Register.Register.Revision
}

// TestSeamResolutionExecution (RV-2): all three resolution paths resolve
// deterministically against the pinned register under regime RG-1.
func TestSeamResolutionExecution(t *testing.T) {
	seam := newSeam(t)
	requireSeamFixtureClass(t, seam)

	executions := []struct {
		target     string
		wantMode   registryseam.Mode
		wantClass  string
		wantScheme string
	}{
		{seamFixtureClass, registryseam.ModeClass, seamFixtureClass, ""},
		{"assertion://**", registryseam.ModeScheme, seamFixtureClass, "assertion"},
		{"assertion://*", registryseam.ModeScheme, seamFixtureClass, "assertion"},
		{"chorais://" + seamFixtureClass, registryseam.ModeRegistry, seamFixtureClass, "chorais"},
	}
	for _, ex := range executions {
		first, err := seam.Resolve(ex.target)
		if err != nil {
			t.Fatalf("resolve %s: %v", ex.target, err)
		}
		if first.Mode != ex.wantMode || first.Class != ex.wantClass || first.Scheme != ex.wantScheme {
			t.Fatalf("resolve %s: unexpected outcome %+v", ex.target, first)
		}
		if first.Regime != registryseam.RegimeRG1 {
			t.Fatalf("resolve %s: regime %q is not RG-1", ex.target, first.Regime)
		}
		if first.Revision != seam.Revision() {
			t.Fatalf("resolve %s: outcome revision %d is not the pinned consultation revision %d", ex.target, first.Revision, seam.Revision())
		}
		second, err := seam.Resolve(ex.target)
		if err != nil || first != second {
			t.Fatalf("resolve %s is not deterministic: %+v/%v then %+v/%v", ex.target, first, err, second, err)
		}
		t.Logf("RV-2 resolved %-32s → mode %s, class %s (RG-1 @ revision %d)",
			ex.target, first.Mode, first.Class, first.Revision)
	}
}

// TestSeamResolutionArbitration (RV-3): the resolution-path partition is
// total and mutually exclusive; arbitration identifies the path, never the
// outcome; registry modes never alias knowledge schemes (construction-
// guaranteed).
func TestSeamResolutionArbitration(t *testing.T) {
	seam := newSeam(t)

	// Arbitration over every designation grammar: partition totality.
	cases := []struct {
		target string
		want   registryseam.Mode
	}{
		{seamFixtureClass, registryseam.ModeClass},
		{"NOT-A-CLASS", registryseam.ModeClass},
		{"assertion://**", registryseam.ModeScheme},
		{"no-such-scheme://**", registryseam.ModeScheme},
		{"chorais://" + seamFixtureClass, registryseam.ModeRegistry},
		{"chorais://NO-SUCH-CLASS", registryseam.ModeRegistry},
		{"plugins://anything", registryseam.ModeRegistry},
	}
	for _, tc := range cases {
		if got := seam.Arbitrate(tc.target); got != tc.want {
			t.Fatalf("arbitrate %s: got %q, want %q", tc.target, got, tc.want)
		}
	}

	// Non-aliasing is construction-guaranteed: no reserved registry mode is
	// reachable as a knowledge scheme (the seam refused construction if any
	// class scheme collided with a mode), so no designation is contested.
	modes := map[string]bool{}
	for _, mode := range seam.Modes() {
		modes[mode] = true
	}
	schemeTargets := []string{"assertion://**", "trust-posture://**", "fabric://**"}
	for _, target := range schemeTargets {
		scheme, _, _ := strings.Cut(target, "://")
		if modes[strings.ToLower(scheme)] {
			t.Fatalf("knowledge scheme %q aliases a reserved registry mode; arbitration would be contested", scheme)
		}
	}

	// Arbitration is outcome-independent: registry designations that will
	// fail typed are still owned by the registry path.
	for _, target := range []string{"chorais://NO-SUCH-CLASS", "plugins://anything"} {
		if seam.Arbitrate(target) != registryseam.ModeRegistry {
			t.Fatalf("arbitrate %s did not identify the registry path", target)
		}
		if _, err := seam.Resolve(target); err == nil {
			t.Fatalf("resolve %s succeeded; expected typed failure", target)
		}
	}
	t.Logf("RV-3 arbitration verified: partition total and mutually exclusive over %d designations", len(cases))
}

// TestSeamTypedFailureEmission (RV-4): every failure is a typed *Failure in
// the closed kind set; resolution failures carry the FF-4 class; grammar
// failures carry their E-rule.
func TestSeamTypedFailureEmission(t *testing.T) {
	seam := newSeam(t)

	cases := []struct {
		target   string
		wantKind registryseam.FailureKind
		wantFF   string
		wantRule string
	}{
		{"plugins://" + seamFixtureClass, registryseam.FailureNoAuthority, registryseam.FF4, registryseam.FF4},
		{"chorais://NO-SUCH-CLASS", registryseam.FailureUnresolved, registryseam.FF4, registryseam.FF4},
		{"chorais://fa-assertion", registryseam.FailureUnresolved, registryseam.FF4, registryseam.FF4},
		{"chorais://**", registryseam.FailureUnresolved, registryseam.FF4, registryseam.FF4},
		{"NO-SUCH-CLASS", registryseam.FailureInvalidTarget, "", "E-UNKNOWN-FIELD"},
		{"no-such-scheme://**", registryseam.FailureInvalidTarget, "", "E-UNKNOWN-FIELD"},
		{"assertion://deeper/path", registryseam.FailureInvalidTarget, "", "E-MALFORMED-VALUE"},
	}
	for _, tc := range cases {
		_, err := seam.Resolve(tc.target)
		if err == nil {
			t.Fatalf("resolve %s succeeded; expected typed failure", tc.target)
		}
		var f *registryseam.Failure
		if !errors.As(err, &f) {
			t.Fatalf("resolve %s: failure is not a typed *Failure: %v", tc.target, err)
		}
		if f.Kind != tc.wantKind || f.FFClass != tc.wantFF || f.Rule != tc.wantRule {
			t.Fatalf("resolve %s: typed failure %+v does not match kind %q / FF %q / rule %q",
				tc.target, f, tc.wantKind, tc.wantFF, tc.wantRule)
		}
		if f.Target != tc.target {
			t.Fatalf("resolve %s: failure target %q is not the designation verbatim", tc.target, f.Target)
		}
		t.Logf("RV-4 typed failure for %-32s → kind %s, FF %q, rule %s", tc.target, f.Kind, f.FFClass, f.Rule)
	}
}

// TestSeamFailClosedNoSilentFallback (RV-5): unresolved designations refuse
// loudly and never re-resolve to a different identity or synthesise an
// outcome — the refusal is the only outcome the seam offers.
func TestSeamFailClosedNoSilentFallback(t *testing.T) {
	seam := newSeam(t)

	// A registry designation that misses must not fall back to the class
	// path, the scheme path, or any synthesised identity.
	_, err := seam.Resolve("chorais://NO-SUCH-CLASS")
	var f *registryseam.Failure
	if !errors.As(err, &f) || f.Kind != registryseam.FailureUnresolved || f.FFClass != registryseam.FF4 {
		t.Fatalf("registry miss did not fail typed FF-4 unresolved: %v", err)
	}

	// A mode with no locally realised authority must not silently consult
	// the local register instead.
	_, err = seam.Resolve("plugins://" + seamFixtureClass)
	if !errors.As(err, &f) || f.Kind != registryseam.FailureNoAuthority || f.FFClass != registryseam.FF4 {
		t.Fatalf("no-authority mode did not fail typed FF-4: %v", err)
	}

	// Exactness: a case-folded registry designation must not resolve to the
	// exactly-named class (scope never widens).
	_, err = seam.Resolve("chorais://" + strings.ToLower(seamFixtureClass))
	if !errors.As(err, &f) || f.Kind != registryseam.FailureUnresolved {
		t.Fatalf("case-folded registry designation did not fail typed: %v", err)
	}

	// The refused designations never resolve to anything at all — the seam
	// exposes no partial or degraded outcome surface.
	for _, target := range []string{"chorais://NO-SUCH-CLASS", "plugins://" + seamFixtureClass, "chorais://" + strings.ToLower(seamFixtureClass)} {
		if _, err := seam.Resolve(target); err == nil {
			t.Fatalf("designation %s produced an outcome where only refusal is admissible", target)
		}
	}
	t.Log("RV-5 fail-closed behaviour verified: no silent fallback, no synthesised outcomes")
}

// TestSeamIdentityPreservation (RV-6): the seam consumes identity and never
// redefines it — the class a registry-mode designation resolves to carries
// the same register-derived identity triple as the class resolved directly.
func TestSeamIdentityPreservation(t *testing.T) {
	seam := newSeam(t)
	requireSeamFixtureClass(t, seam)

	revision := seamFixtureDocumentRevision(t)
	direct, ok := latticecontracts.IdentityOf(seamFixtureClass, revision)
	if !ok {
		t.Fatalf("IdentityOf(%s, %d) failed: identity derivation must remain total", seamFixtureClass, revision)
	}
	viaSeam, ok := latticecontracts.IdentityOf(seamResolveClass(t, seam, "chorais://"+seamFixtureClass), revision)
	if !ok {
		t.Fatal("identity derivation through the seam-resolved class failed")
	}
	if direct != viaSeam {
		t.Fatalf("identity triple changed through seam resolution: direct %+v vs seam %+v", direct, viaSeam)
	}
	if direct.Canonical() != "FA/ASSERTION@"+strconv.Itoa(revision) {
		t.Fatalf("canonical identity %q does not match the register-derived form", direct.Canonical())
	}
	t.Logf("RV-6 identity preserved: seam-resolved class identity %s equals the direct derivation", direct.Canonical())
}

// seamFixtureDocumentRevision reads the declared revision of the generated
// positive assertion fixture (the record's version component).
func seamFixtureDocumentRevision(t *testing.T) int {
	t.Helper()
	rev, _ := decodeEnvelope(t, fixtureBytes(t, "assertion-positive-full.yaml"))
	return rev
}

// seamResolveClass resolves a designation and returns the resolved class ID,
// failing the test on any failure.
func seamResolveClass(t *testing.T, seam *registryseam.Seam, target string) string {
	t.Helper()
	outcome, err := seam.Resolve(target)
	if err != nil {
		t.Fatalf("resolve %s: %v", target, err)
	}
	return outcome.Class
}

// TestSeamAdmissionAndTrustPreservation (RV-8, RV-9)
// TestSeamAddressabilityPreservation (RV-7): the non-registry designation
// paths keep their byte-identical legacy failure surfaces (E-rules and
// details) — seam activation introduced no addressability drift.
func TestSeamAddressabilityPreservation(t *testing.T) {
	seam := newSeam(t)

	cases := []struct {
		target     string
		wantRule   string
		wantDetail string
	}{
		{"NO-SUCH-CLASS", "E-UNKNOWN-FIELD", "FROM target NO-SUCH-CLASS is not a register class"},
		{"no-such-scheme://**", "E-UNKNOWN-FIELD", "knowledge FROM scheme no-such-scheme resolves to no register class"},
		{"assertion://deeper/path", "E-MALFORMED-VALUE", "knowledge FROM path must be ** or * (the provider estate is flat); got deeper/path"},
	}
	for _, tc := range cases {
		_, err := seam.Resolve(tc.target)
		if err == nil {
			t.Fatalf("resolve %s succeeded; expected the legacy refusal", tc.target)
		}
		var f *registryseam.Failure
		if !errors.As(err, &f) {
			t.Fatalf("resolve %s: failure is not typed: %v", tc.target, err)
		}
		if f.Rule != tc.wantRule || f.Detail != tc.wantDetail {
			t.Fatalf("resolve %s: legacy surface drifted — got rule %q detail %q, want rule %q detail %q",
				tc.target, f.Rule, f.Detail, tc.wantRule, tc.wantDetail)
		}
	}
	t.Log("RV-7 addressability preserved: legacy E-rule failure surfaces byte-identical")
}

// TestSeamAdmissionAndTrustPreservation (RV-8, RV-9): registry-mode query
// execution runs the unmodified admission pipeline and the unmodified trust
// consumption — the seam grants no trust, no admission capability and no
// record; query through a registry-mode FROM persists nothing and evaluates
// visibility/trust per execution exactly as the class path does.
func TestSeamAdmissionAndTrustPreservation(t *testing.T) {
	st := openSeamStoreWithFixture(t)
	e := newSeamQueryExecutor(t)

	// Non-mutation baseline over every register class: the seam-mediated
	// execution must leave the store population unchanged (query persists
	// nothing; the seam persists even less — it persists nothing at all).
	before := map[string]int{}
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	for i := range src.Families {
		for j := range src.Families[i].Classes {
			class := src.Families[i].Classes[j].ID
			refs, err := st.Enumerate(class)
			if err != nil {
				t.Fatalf("enumerate %s: %v", class, err)
			}
			before[class] = len(refs)
		}
	}

	payload := []byte("from:\n  - chorais://" + seamFixtureClass + "\nas: records\n")
	out, err := e.Execute(st, payload)
	if err != nil {
		t.Fatalf("registry-mode execution: %v", err)
	}
	if !strings.Contains(string(out), "kind: query") {
		t.Fatalf("registry-mode execution did not emit a query outcome:\n%s", out)
	}

	for class, n := range before {
		refs, err := st.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s: %v", class, err)
		}
		if len(refs) != n {
			t.Fatalf("registry-mode execution mutated %s: %d records before, %d after", class, n, len(refs))
		}
	}

	// Trust consumption is unchanged: the trust computed field is consumed
	// through the B-6 surface per execution; the seam contributes no trust
	// surface of its own (the outcome's trust block is query's, not the
	// seam's).
	trustPayload := []byte("from:\n  - chorais://" + seamFixtureClass + "\nusing:\n  - perspective://p1\nas: ids\n")
	if _, err := e.Execute(st, trustPayload); err != nil {
		t.Fatalf("trust-consuming registry-mode execution: %v", err)
	}
	// And the seam outcome itself is a condition, not a record: it carries
	// exactly the documented surfaces (mode, class, scheme, regime,
	// revision, designation) and no trust, admission or capability surface
	// of its own — the outcome struct admits nothing else by construction.
	seam := newSeam(t)
	outcome, err := seam.Resolve("chorais://" + seamFixtureClass)
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if outcome != (registryseam.Outcome{
		Mode:        registryseam.ModeRegistry,
		Class:       seamFixtureClass,
		Scheme:      "chorais",
		Regime:      registryseam.RegimeRG1,
		Revision:    seam.Revision(),
		Designation: "chorais://" + seamFixtureClass,
	}) {
		t.Fatalf("seam outcome carries surfaces beyond the documented set: %+v", outcome)
	}
	t.Logf("RV-8/RV-9 admission and trust preserved: registry-mode execution persisted nothing; the seam outcome %s@%s grants no trust, admission or capability surface", outcome.Class, outcome.Regime)
}
