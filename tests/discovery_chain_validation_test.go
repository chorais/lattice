// ECOS-F:13:2 discovery-chain verification harness (GAP-3/HR-3, ADR-0146
// DM-1). Additive only: every test below walks the REAL ratified discovery
// chain end-to-end — the admission pipeline, the B-7 visibility surface
// consumed through the behaviour runtime, the B-8 discovery executor, the
// discovery record persistence path and the Registry Seam — against the
// generated positive fixtures and the estate-owned discovery seeds. No
// production behaviour is added or changed; no contract, register or ADR
// input is modified.
//
// DM-1 (ADR-0146, accepted by AUTHORITY-ECOS-F-12-3-REVIEW-01 RF-12-3-7)
// fixes the discovery chain and its ordering — Governance ↓ Visibility ↓
// Discovery ↓ Addressing / Resolution — as FIXED and NON-REORDERABLE:
//
//	Step 1  GOVERNANCE FILTER          (visibility evaluation, ADR-0133)
//	Step 2  COLLECTION FILTER          (optional pre-discovery filter)
//	Step 3  DISCOVERY EXECUTION        (within discovery scopes)
//	Step 4  RANKED CANDIDATE SET       (monotonic narrowing, remove only)
//	Step 5  CANDIDATE→RESOLUTION       (provenance → locator authority
//	        HANDOFF                     designation, ADR-0152 D-J)
//	Step 6  REFERENCE RESOLUTION       (ADR-0152 D-D; failure classes
//	                                    FR-CAN-1 only)
//
// The evidence items are instantiated end-to-end (DCV-1..DCV-7, executor-
// side provisional numbering pending the AUTHORITY-ECOS-F-13-2-REVIEW-01):
//
//	DCV-1 Step 1 governance filter     — visibility governs admission into
//	                                   the discovery estate: a Mesh-
//	                                   classified candidate is denied by the
//	                                   B-7 gate, counted content-free, and
//	                                   never enters the evaluated set or
//	                                   the results
//	DCV-2 Step 3 scope gate            — an out-of-scope request never
//	                                   enumerates and never evaluates
//	                                   content: the content-free denial
//	                                   record is produced and persisted
//	DCV-3 Step 4 monotonic narrowing + — the outcome is ONE logical artefact
//	    outcome persistence            — the discovery record — with the
//	                                   tallies bound; re-execution of the
//	                                   same request identity collides
//	                                   fail-closed and never overwrites
//	DCV-4 Step 5 handoff               — candidate provenance in the
//	                                   discovery record resolves as locator
//	                                   authority designation through the
//	                                   Registry Seam
//	DCV-5 Step 6 resolution failures   — resolution failures are typed and
//	                                   closed-set (FF-4 only); unresolved
//	                                   designations refuse, never
//	                                   re-resolve, never fall back
//	DCV-6 gate-before-estate           — a Layer-A refused record never
//	                                   persists, hence never becomes
//	                                   discoverable: the admission gate
//	                                   precedes the discovery estate
//	DCV-7 visibility-without-discovery — the B-7 access surface evaluates
//	                                   independently of the discovery
//	                                   executor (DM-4 posture): the
//	                                   governance proposal is emitted at
//	                                   access, never consumed by runtime
package tests

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/behaviour"
	"github.com/chorais/lattice/internal/discovery"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/semantic"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"

	"gopkg.in/yaml.v3"
)

// chainSeedFile persists a seed document from a tests-relative path through
// the real validated Persist path (the layer-1 admission gate — an invalid
// seed fails closed here, never silently).
func chainSeedFile(t *testing.T, st store.Store, relPath string) store.RecordRef {
	t.Helper()
	raw, err := os.ReadFile(relPath)
	if err != nil {
		t.Fatalf("read seed %s: %v", relPath, err)
	}
	ref, err := st.Persist(raw)
	if err != nil {
		t.Fatalf("seed %s rejected by admission: %v", relPath, err)
	}
	return ref
}

// chainStore opens a fresh filesystem provider for one chain test.
func chainStore(t *testing.T) store.Store {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	return st
}

// chainExecutor constructs the real B-8 discovery executor (fail-closed on
// any construction refusal, including register-revision drift).
func chainExecutor(t *testing.T) *discovery.Executor {
	t.Helper()
	e, err := discovery.NewExecutor()
	if err != nil {
		t.Fatalf("new discovery executor: %v", err)
	}
	return e
}

// chainRequest renders a discovery request document.
func chainRequest(t *testing.T, id string, classes ...string) []byte {
	t.Helper()
	doc := struct {
		Request string `yaml:"request"`
		Scope   struct {
			Classes []string `yaml:"classes"`
		} `yaml:"scope"`
	}{Request: id}
	doc.Scope.Classes = classes
	raw, err := yaml.Marshal(&doc)
	if err != nil {
		t.Fatalf("render request %s: %v", id, err)
	}
	return raw
}

// chainOutcome decodes an execution outcome payload.
func chainOutcome(t *testing.T, payload []byte) discovery.Outcome {
	t.Helper()
	var out discovery.Outcome
	if err := yaml.Unmarshal(payload, &out); err != nil {
		t.Fatalf("decode discovery outcome: %v", err)
	}
	return out
}

// TestDiscoveryChainGovernanceFilter (DCV-1): Step 1 governs admission into
// the discovery estate. A Mesh-classified candidate is denied by the B-7
// gate at access, counted content-free, excluded from the evaluated set and
// from the results, while the visible candidate flows through — the
// governance filter precedes discovery and the ordering is non-reorderable
// (ADR-0133 Det.7; DM-2 visibility-first sequencing).
func TestDiscoveryChainGovernanceFilter(t *testing.T) {
	st := chainStore(t)
	e := chainExecutor(t)

	// Seed the visible candidate (generated layer-1 positive) and the
	// Mesh-classified candidate (estate-owned seed).
	chainSeedFile(t, st, "fixtures/generated/assertion-positive-full.yaml")
	chainSeedFile(t, st, "fixtures/discovery/seeds/mesh-assertion.yaml")

	payload, err := e.Execute(st, chainRequest(t, "dcv-governance-filter", "FA-ASSERTION"))
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	out := chainOutcome(t, payload)

	if out.Enumerated != 2 {
		t.Fatalf("enumerated = %d, want 2 (both candidates were enumerated; the gate governs admission, not enumeration)", out.Enumerated)
	}
	if out.VisibilityDenied != 1 {
		t.Fatalf("visibility_denied = %d, want 1 (the Mesh-classified candidate must be denied by Step 1)", out.VisibilityDenied)
	}
	if out.Evaluated != 1 || out.Results != 1 {
		t.Fatalf("evaluated=%d results=%d, want 1/1 — the denied candidate must be excluded from evaluation and results", out.Evaluated, out.Results)
	}
	if len(out.ResultRefs) != 1 || out.ResultRefs[0] != "FA-ASSERTION/asrt-positive-001" {
		t.Fatalf("result_refs = %v, want only the visible candidate", out.ResultRefs)
	}
	if !out.RoundTripVerified {
		t.Fatal("discovery record round-trip not verified")
	}
	t.Logf("DCV-1 Step 1 governance filter: enumerated=%d visibility_denied=%d evaluated=%d results=%d — PASS",
		out.Enumerated, out.VisibilityDenied, out.Evaluated, out.Results)
}

// TestDiscoveryChainScopeGate (DCV-2): Step 3 executes within discovery
// scopes. An out-of-scope request never enumerates and never evaluates
// content: it produces the content-free denial record (DM-6 posture) and
// the denial record is persisted.
func TestDiscoveryChainScopeGate(t *testing.T) {
	st := chainStore(t)
	e := chainExecutor(t)

	// Seed one visible candidate: the denial must be scope-driven, not
	// content-driven.
	chainSeedFile(t, st, "fixtures/generated/assertion-positive-full.yaml")

	payload, err := e.Execute(st, chainRequest(t, "dcv-scope-denial", "NOT-A-REGISTER-CLASS"))
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	out := chainOutcome(t, payload)

	if !out.Denial {
		t.Fatal("out-of-scope request must produce a denial outcome")
	}
	if out.Enumerated != 0 || out.Results != 0 {
		t.Fatalf("enumerated=%d results=%d, want 0/0 — the denied request never touches content", out.Enumerated, out.Results)
	}
	if out.RecordRef == "" || !out.RoundTripVerified {
		t.Fatal("the content-free denial record must be persisted and round-trip verified")
	}
	if !strings.Contains(out.DenialReason, "outside the ratified discovery scope set") {
		t.Fatalf("denial_reason %q is not the content-free scope statement", out.DenialReason)
	}
	t.Logf("DCV-2 Step 3 scope gate: denial record %s persisted, enumerated=%d results=%d — PASS",
		out.RecordRef, out.Enumerated, out.Results)
}

// TestDiscoveryChainMonotonicNarrowing (DCV-3): Step 4's output is ONE
// logical artefact — the persisted discovery record — whose tallies bind the
// narrowing; and the deterministic re-execution posture holds: re-executing
// the same request identity collides fail-closed at persistence and the
// record is never overwritten (DM-5/DM-7 posture).
func TestDiscoveryChainMonotonicNarrowing(t *testing.T) {
	st := chainStore(t)
	e := chainExecutor(t)
	chainSeedFile(t, st, "fixtures/generated/assertion-positive-full.yaml")
	chainSeedFile(t, st, "fixtures/discovery/seeds/mesh-assertion.yaml")

	payload, err := e.Execute(st, chainRequest(t, "dcv-monotonic", "FA-ASSERTION"))
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	out := chainOutcome(t, payload)
	if out.RecordRef == "" || !out.RoundTripVerified {
		t.Fatal("discovery record must be persisted with round-trip verification")
	}

	// The record exists as a retrievable artefact.
	parts := strings.SplitN(out.RecordRef, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		t.Fatalf("record ref %q does not carry class/identity", out.RecordRef)
	}
	ref := store.RecordRef{Class: parts[0], ID: parts[1]}
	back, err := st.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve discovery record: %v", err)
	}
	if string(back) == "" {
		t.Fatal("discovery record is empty")
	}

	// Re-execution of the same request identity collides fail-closed.
	_, err = e.Execute(st, chainRequest(t, "dcv-monotonic", "FA-ASSERTION"))
	if err == nil {
		t.Fatal("re-execution of the same request identity was admitted; the record must never be overwritten")
	}
	t.Logf("DCV-3 Step 4 narrowing + persistence: record %s, re-execution refused (%v) — PASS",
		out.RecordRef, err)
}

// TestDiscoveryChainResolutionHandoff (DCV-4): Step 5 converts candidate
// provenance into locator authority designation at resolution entry. The
// discovery record's result references name class identities that resolve
// deterministically through the Registry Seam (ADR-0152 D-J posture).
func TestDiscoveryChainResolutionHandoff(t *testing.T) {
	st := chainStore(t)
	e := chainExecutor(t)
	chainSeedFile(t, st, "fixtures/generated/assertion-positive-full.yaml")

	payload, err := e.Execute(st, chainRequest(t, "dcv-handoff", "FA-ASSERTION"))
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	out := chainOutcome(t, payload)
	if len(out.ResultRefs) != 1 {
		t.Fatalf("result_refs = %v, want one candidate", out.ResultRefs)
	}

	// The result reference names class/identity; the class component is the
	// provenance handed off to resolution.
	parts := strings.SplitN(out.ResultRefs[0], "/", 2)
	if len(parts) != 2 || parts[1] == "" {
		t.Fatalf("result reference %q does not carry class/identity provenance", out.ResultRefs[0])
	}
	class := parts[0]

	seam := newSeam(t)
	resolved, err := seam.Resolve(class)
	if err != nil {
		t.Fatalf("seam resolve %s: %v", class, err)
	}
	if resolved.Mode != registryseam.ModeClass || resolved.Class != class {
		t.Fatalf("seam resolve %s: unexpected outcome %+v", class, resolved)
	}
	if resolved.Revision != seam.Revision() {
		t.Fatalf("seam resolve %s: outcome revision %d is not the pinned consultation revision", class, resolved.Revision)
	}

	// The scheme designation for the same class resolves to the same class:
	// provenance → designation conversion is stable across designation
	// grammars.
	schemeResolved, err := seam.Resolve("assertion://**")
	if err != nil {
		t.Fatalf("seam resolve assertion://**: %v", err)
	}
	if schemeResolved.Class != class {
		t.Fatalf("scheme designation resolves to class %q, want %q", schemeResolved.Class, class)
	}
	t.Logf("DCV-4 Step 5 handoff: %s → class %s (ModeClass, RG-1 @ revision %d); assertion://** → same class — PASS",
		out.ResultRefs[0], resolved.Class, resolved.Revision)
}

// TestDiscoveryChainResolutionFailures (DCV-5): Step 6 resolution failures
// are typed and closed-set — FF-4 is the only resolution failure class
// reachable through the local seam; unresolved designations refuse, never
// re-resolve, never fall back (ADR-0152 D-D; DM-1 Step 6).
func TestDiscoveryChainResolutionFailures(t *testing.T) {
	seam := newSeam(t)

	cases := []struct {
		target     string
		wantKind   registryseam.FailureKind
		wantFF     string
		wantDetail string
	}{
		{
			// Registry-mode designation that does not exactly name a
			// register class: FF-4 (exactness; scope never widens).
			target:     "chorais://NOT-A-CLASS",
			wantKind:   registryseam.FailureUnresolved,
			wantFF:     registryseam.FF4,
			wantDetail: "does not exactly name",
		},
		{
			// Registry mode whose designated authority is not realised
			// locally: the consultation cannot complete — FF-4, never
			// silent, never fallback.
			target:     "plugins://FA-ASSERTION",
			wantKind:   registryseam.FailureNoAuthority,
			wantFF:     registryseam.FF4,
			wantDetail: "not realised locally",
		},
		{
			// Wildcard registry designation: scope never widens — FF-4.
			target:     "chorais://FA-ASSERTION/**",
			wantKind:   registryseam.FailureUnresolved,
			wantFF:     registryseam.FF4,
			wantDetail: "exactness",
		},
	}
	for _, tc := range cases {
		_, err := seam.Resolve(tc.target)
		if err == nil {
			t.Fatalf("resolve %s succeeded; unresolved designations must refuse", tc.target)
		}
		var f *registryseam.Failure
		if !errors.As(err, &f) {
			t.Fatalf("resolve %s: error is not a typed seam failure: %v", tc.target, err)
		}
		if f.Kind != tc.wantKind {
			t.Fatalf("resolve %s: failure kind %q, want %q", tc.target, f.Kind, tc.wantKind)
		}
		if f.FFClass != tc.wantFF {
			t.Fatalf("resolve %s: failure class %q, want %q (FF-4 is the only resolution failure class)", tc.target, f.FFClass, tc.wantFF)
		}
		if !strings.Contains(f.Detail, tc.wantDetail) {
			t.Fatalf("resolve %s: failure detail %q does not carry the refusal posture", tc.target, f.Detail)
		}
		t.Logf("DCV-5 Step 6 refusal: %-28s → %s (%s, FF-4) — refused without fallback", tc.target, f.Kind, f.Detail)
	}
}

// TestDiscoveryChainAdmissionInvisibility (DCV-6): a record refused by the
// Layer-A authority gate never persists, hence never becomes discoverable.
// The admission gate precedes the discovery estate: no refused claim can
// enter the candidate source, whatever its visibility classification.
func TestDiscoveryChainAdmissionInvisibility(t *testing.T) {
	st := chainStore(t)
	e := chainExecutor(t)

	// Seed the admitted candidate.
	chainSeedFile(t, st, "fixtures/generated/assertion-positive-full.yaml")

	// Attempt to admit a layer-1-valid claim whose provenance chain is
	// unanswerable (FF-9): refused fail-closed, nothing written.
	refused := replaceLayerA(t, fixtureBytes(t, "assertion-positive-full.yaml"),
		"  Evidence:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
		"  Evidence: []")
	if _, err := st.Persist(refused); err == nil {
		t.Fatal("FF-9 claim was admitted; the Layer-A gate must refuse it")
	}

	// Discovery sees only the admitted estate.
	payload, err := e.Execute(st, chainRequest(t, "dcv-admission-invisibility", "FA-ASSERTION"))
	if err != nil {
		t.Fatalf("discover: %v", err)
	}
	out := chainOutcome(t, payload)
	if out.Enumerated != 1 || out.Results != 1 {
		t.Fatalf("enumerated=%d results=%d, want 1/1 — refused claims must be invisible to discovery", out.Enumerated, out.Results)
	}
	if len(out.ResultRefs) != 1 || out.ResultRefs[0] != "FA-ASSERTION/asrt-positive-001" {
		t.Fatalf("result_refs = %v, want only the admitted record", out.ResultRefs)
	}
	t.Logf("DCV-6 gate-before-estate: refused claim never persisted; discovery enumerated=%d results=%d — PASS",
		out.Enumerated, out.Results)
}

// TestDiscoveryChainVisibilityWithoutDiscovery (DCV-7): the B-7 access
// surface evaluates independently of the discovery executor (DM-4 posture:
// visibility exists without discovery). The governance decision is proposed
// at access and reserved to governance authority — never consumed or
// decided by runtime.
func TestDiscoveryChainVisibilityWithoutDiscovery(t *testing.T) {
	engine, err := semantic.New()
	if err != nil {
		t.Fatalf("semantic engine: %v", err)
	}
	runtime, err := behaviour.New(engine)
	if err != nil {
		t.Fatalf("behaviour runtime: %v", err)
	}

	doc := fixtureBytes(t, "assertion-positive-full.yaml")
	view := semantic.NewCorpusView(engine.Corpus())
	if err := view.AddDocument(doc); err != nil {
		t.Fatalf("view build: %v", err)
	}

	eval, err := runtime.Evaluate(doc, view, behaviour.Action{Kind: "ACCESS"})
	if err != nil {
		t.Fatalf("evaluate ACCESS: %v", err)
	}
	if !eval.Held() {
		t.Fatal("the visible candidate's access evaluation must hold")
	}

	// The governance proposal is emitted at access, reserved to governance
	// authority. Runtime proposes; governance decides — no runtime grant.
	sawDecision := false
	for _, p := range eval.Proposals {
		if p.Type == "VISIBILITY-ACCESS-DECISION" {
			sawDecision = true
			if !p.Governance {
				t.Fatal("VISIBILITY-ACCESS-DECISION must be a governance decision proposal")
			}
		}
	}
	if !sawDecision {
		t.Fatalf("no VISIBILITY-ACCESS-DECISION proposal emitted; proposals: %+v", eval.Proposals)
	}
	t.Logf("DCV-7 visibility-without-discovery: access evaluation held, %d proposal(s), governance decision proposed at access — PASS",
		len(eval.Proposals))
}
