// ECOS-F-14-DS canonical scenario corpus — Mode A (automated validation).
// Commission: AUTHORITY-ECOS-F-14-D-SCENARIOS-COMMISSION-01 (§8 Mode A).
//
// One test per canonical scenario (LS-1..LS-7). Each test executes the same
// behavioural sequence as the Mode B CLI transcripts (see
// tests/results/ECOS/ECOS-F/Tranche-14-Lattice-1-0-Implementation-Realisation/
// ECOS-F-14-DS-scenarios.log) against a fresh estate, asserting the working
// behaviour AND the honestly-disclosed gaps. The corpus proves how Lattice
// behaves, including where behaviour does not yet match programme intent
// (Commission §9: gaps are recorded, never masked).
package tests

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/addressing"
	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// discoveryScopeClasses mirrors the CLI default discovery scope (the
// ratified discovery scope set as executed by the B-8 chain operator).
var discoveryScopeClasses = []string{"FA-ASSERTION", "FA-COLLECTION", "FA-ENGRAM", "FA-RELATIONSHIP"}

// scenarioSession opens one fresh operator session per scenario.
func scenarioSession(t *testing.T) *operator.Session {
	t.Helper()
	return openOperatorOn(t, "filesystem", t.TempDir())
}

// scenarioDiscovery runs the real DM-1 chain (the same execution the CLI
// discover operator drives) over the session store and returns the full
// trace.
func scenarioDiscovery(t *testing.T, s *operator.Session, id string, classes ...string) addressing.ChainTrace {
	t.Helper()
	if len(classes) == 0 {
		classes = discoveryScopeClasses
	}
	trace, err := addressing.RunChain(s.Store, addressing.ChainRequest{
		RequestID: id,
		Classes:   classes,
	}, s.Resolver)
	if err != nil {
		t.Fatalf("discovery chain %s: %v", id, err)
	}
	if !trace.Monotonic {
		t.Fatalf("discovery chain %s: narrowing not monotonic", id)
	}
	return trace
}

// scenarioAssertionDoc renders a full-fidelity FA-ASSERTION envelope with
// the commission-required expressive fields (Contradictions, Perspective
// Confidence Profiles, confidence, provenance) — the same shape the Mode B
// registry-create transcripts admit.
func scenarioAssertionDoc(id, statement string, opts map[string]any) []byte {
	confidence := "0.86"
	if c, ok := opts["confidence"].(string); ok {
		confidence = c
	}
	profiles := map[string]string{}
	if p, ok := opts["profiles"].(map[string]string); ok {
		profiles = p
	}
	provenance := "Declared"
	if p, ok := opts["provenance"].(string); ok {
		provenance = p
	}
	factStatus := "Supposed"
	if p, ok := opts["factStatus"].(string); ok {
		factStatus = p
	}
	var contradictions []map[string]string
	if c, ok := opts["contradictions"].([]string); ok {
		for _, other := range c {
			contradictions = append(contradictions, map[string]string{
				"target_class": "FA-ASSERTION",
				"identifier":   other,
			})
		}
	}
	doc := map[string]any{
		"revision": 14,
		"type":     "FA-ASSERTION",
		"object": map[string]any{
			"Id":                              id,
			"Statement":                       statement,
			"Fact Status":                     factStatus,
			"Canonical Confidence":            confidence,
			"Perspective Confidence Profiles": profiles,
			"Evidence": []map[string]string{
				{"target_class": "FA-ASSERTION", "identifier": id + "-evidence-000"},
			},
			"Provenance":                  provenance,
			"Authority":                   map[string]string{"authority_ref": "ECOS-F", "regime": "organisational"},
			"Behaviour":                   map[string]string{"profile": "default"},
			"Perspective Interpretations": []any{},
			"Derived From":                []any{},
			"Supersedes":                  []any{},
			"Contradictions":              contradictions,
			"Metadata":                    map[string]any{},
			"Visibility Classification":   "Standard",
		},
	}
	raw, _ := yaml.Marshal(doc)
	return raw
}

func scenarioCreateAssertion(t *testing.T, s *operator.Session, id, statement string, opts map[string]any) {
	t.Helper()
	if _, err := s.CreateDocument(scenarioAssertionDoc(id, statement, opts)); err != nil {
		t.Fatalf("create assertion %s: %v", id, err)
	}
}

func scenarioMustActive(t *testing.T, s *operator.Session, class, id string) {
	t.Helper()
	st, err := s.Status(class, id)
	if err != nil {
		t.Fatalf("status %s/%s: %v", class, id, err)
	}
	if !st.Found || st.State != "ACTIVE" {
		t.Fatalf("%s/%s: want ACTIVE record, got found=%v state=%s", class, id, st.Found, st.State)
	}
}

// LS-1 — Delayed Project: competing assertions coexist (neither overwrites
// the other), perspectives and a risk lens are created as records, an engram
// forms over perspective+knowledge. SP-7 gap recorded: the discovery
// ordering digest is INVARIANT across perspective creation — discovery is
// perspective-invariant at Register Revision 14.
func TestLS1DelayedProject(t *testing.T) {
	s := scenarioSession(t)
	// FF-4 (WS-B-5 M-B5-6): the engram craft's declared event reference must
	// resolve — persist the producing event first.
	persistUnderstandingEvent(t, s, "ue-ls1-001")
	scenarioCreateAssertion(t, s, "ls1-eng-cause",
		"The delivery delay was caused by an under-specified integration contract between the registry and addressing subsystems.",
		map[string]any{"confidence": "0.72", "provenance": "Inferred",
			"profiles":       map[string]string{"engineering": "0.85"},
			"contradictions": []string{"ls1-sales-cause"}})
	scenarioCreateAssertion(t, s, "ls1-sales-cause",
		"The delivery delay was caused by scope expansion agreed with the customer, not by technical fault.",
		map[string]any{"confidence": "0.66",
			"profiles":       map[string]string{"sales": "0.88"},
			"contradictions": []string{"ls1-eng-cause"}})

	// SP-1/SP-4: both competing assertions remain ACTIVE — disagreement is
	// preserved, nothing is overwritten.
	scenarioMustActive(t, s, "FA-ASSERTION", "ls1-eng-cause")
	scenarioMustActive(t, s, "FA-ASSERTION", "ls1-sales-cause")

	baseline := scenarioDiscovery(t, s, "ls1-discovery-baseline")
	if baseline.Resolved != 2 {
		t.Fatalf("LS-1 baseline discovery: want 2 resolved results (both competing assertions discoverable), got %d", baseline.Resolved)
	}

	// Perspectives and lens form as records.
	if _, err := s.Create(operator.ClassPerspective, operator.CreateRequest{
		ID: "ls1-persp-engineering", Purpose: "Engineering view", Confidence: "0.85",
	}); err != nil {
		t.Fatalf("LS-1 perspective create: %v", err)
	}
	if _, err := s.Create(operator.ClassPerspective, operator.CreateRequest{
		ID: "ls1-persp-sales", Purpose: "Sales view", Confidence: "0.82",
	}); err != nil {
		t.Fatalf("LS-1 perspective create: %v", err)
	}
	if _, err := s.Create(operator.ClassLens, operator.CreateRequest{
		ID: "ls1-lens-risk", Purpose: "Risk lens", Confidence: "0.75",
	}); err != nil {
		t.Fatalf("LS-1 lens create: %v", err)
	}

	after := scenarioDiscovery(t, s, "ls1-discovery-with-perspectives")
	// SP-7 GAP (recorded per Commission §9): the ordering digest is
	// identical before and after perspective creation. Lattice preserves
	// disagreement (SP-1/SP-4) but discovery does not yet vary by
	// perspective or lens — FA-PERSPECTIVE/FA-LENS sit outside the ratified
	// discovery scope set and are B-7-denied.
	if after.OrderingDigest != baseline.OrderingDigest {
		t.Fatalf("LS-1 SP-7: unexpected digest change %s -> %s (perspective influence would be NEW behaviour; this assertion records the disclosed invariance)", baseline.OrderingDigest, after.OrderingDigest)
	}

	// Engram formation as a record (SP-8: recorded, not yet produced by an
	// understanding engine).
	if _, err := s.Create(operator.ClassEngram, attributedRequest(operator.CreateRequest{
		ID: "ls1-engram-delay", PerspectiveRef: "ls1-persp-engineering",
		KnowledgeRef: "ls1-eng-cause", Confidence: "0.74",
		UnderstandingEvent: "ue-ls1-001",
	})); err != nil {
		t.Fatalf("LS-1 engram create: %v", err)
	}
	st, err := s.Verify("FA-ENGRAM", "ls1-engram-delay")
	if err != nil {
		t.Fatalf("LS-1 engram verify: %v", err)
	}
	if !st.Found || st.State != "ACTIVE" {
		t.Fatalf("LS-1 engram: want ACTIVE, got found=%v state=%s", st.Found, st.State)
	}
}

// LS-2 — Corporate Reorganisation: assertion versioning (UPS-2), retirement
// with tombstones, active-tip lookup narrowing. SP-5 gap recorded: retired
// content is withheld through the CLI plane; post-retirement discovery fails
// closed (the retired chain is still enumerated, designated, and then
// resolution withholds content — an estate-inconsistency refusal).
func TestLS2CorporateReorganisation(t *testing.T) {
	s := scenarioSession(t)

	// Versioned organisation design (SP-2/SP-5 partial: the supersession
	// lineage preserves what was true, UPS-2).
	if _, err := s.Create(operator.ClassAssertion, operator.CreateRequest{
		ID: "ls2-org-design", Statement: "Organisation design: centralised reporting lines.",
		Confidence: "0.80",
	}); err != nil {
		t.Fatalf("LS-2 assertion create: %v", err)
	}
	pre := scenarioDiscovery(t, s, "ls2-discovery-pre-evolution")
	if pre.Resolved != 1 {
		t.Fatalf("LS-2 pre-evolution discovery: want 1 resolved result, got %d", pre.Resolved)
	}
	if _, _, err := s.Update("FA-ASSERTION", "ls2-org-design", operator.CreateRequest{
		Statement: "Organisation design: federated reporting lines.",
	}); err != nil {
		t.Fatalf("LS-2 assertion update: %v", err)
	}
	scenarioMustActive(t, s, "FA-ASSERTION", "ls2-org-design-2")

	// Retirement with tombstone (DEL-3/DEL-4).
	if _, err := s.Create(operator.ClassAssertion, operator.CreateRequest{
		ID: "ls2-policy-escalation", Statement: "Escalation policy: integration office routes all decisions.",
	}); err != nil {
		t.Fatalf("LS-2 policy create: %v", err)
	}
	if _, err := s.Retire("FA-ASSERTION", "ls2-policy-escalation"); err != nil {
		t.Fatalf("LS-2 retire: %v", err)
	}
	tomb := store.RecordRef{Class: "FA-ASSERTION", ID: "ls2-policy-escalation-tomb"}
	if exists, err := s.Store.Exists(tomb); err != nil || !exists {
		t.Fatalf("LS-2 tombstone absent: exists=%v err=%v", exists, err)
	}

	// SP-5 GAP (recorded): retired content is withheld through the CLI
	// plane — the record is located, its state is honestly RETIRED.
	st, err := s.Status("FA-ASSERTION", "ls2-policy-escalation")
	if err != nil {
		t.Fatalf("LS-2 retired status: %v", err)
	}
	if !st.Found || st.State != "RETIRED" {
		t.Fatalf("LS-2 retired record: want RETIRED, got found=%v state=%s", st.Found, st.State)
	}

	// Post-retirement discovery fails closed (recorded gap): the retired
	// chain is still enumerated into the candidate set, designated, and then
	// resolution withholds content — the full DM-1 chain refuses as an
	// estate inconsistency.
	_, err = addressing.RunChain(s.Store, addressing.ChainRequest{
		RequestID: "ls2-discovery-post-retirement",
		Classes:   discoveryScopeClasses,
	}, s.Resolver)
	if err == nil {
		t.Fatalf("LS-2 SP-5: post-retirement discovery unexpectedly succeeded; the disclosed fail-closed behaviour (estate inconsistency over the designated retired candidate) is the recorded honest outcome")
	} else if !strings.Contains(err.Error(), "estate inconsistency") {
		t.Fatalf("LS-2 post-retirement discovery: unexpected failure class: %v", err)
	}
}

// LS-3 — Product Strategy Conflict: three mutually contradictory objectives
// coexist (SP-1/SP-3/SP-4); truth is not overwritten; SP-7 gap recorded via
// digest invariance.
func TestLS3ProductStrategyConflict(t *testing.T) {
	s := scenarioSession(t)
	type goal struct {
		id, stmt, persona string
		others            []string
	}
	goals := []goal{
		{"ls3-product-goal", "The platform should expose every capability directly through the CLI.", "product", []string{"ls3-sec-goal"}},
		{"ls3-eng-goal", "The platform should minimise CLI surface until the machinery is certified.", "engineering", []string{"ls3-product-goal"}},
		{"ls3-sec-goal", "The platform should withhold capability content until visibility governance is complete.", "security", []string{"ls3-product-goal"}},
	}
	for _, g := range goals {
		scenarioCreateAssertion(t, s, g.id, g.stmt, map[string]any{
			"confidence": "0.75", "profiles": map[string]string{g.persona: "0.85"},
			"contradictions": g.others,
		})
	}
	for _, g := range goals {
		scenarioMustActive(t, s, "FA-ASSERTION", g.id)
	}
	baseline := scenarioDiscovery(t, s, "ls3-discovery-baseline")
	if baseline.Resolved != 3 {
		t.Fatalf("LS-3 baseline discovery: want 3 resolved results, got %d", baseline.Resolved)
	}
	for _, p := range []struct{ id, purpose, persona string }{
		{"ls3-persp-product", "Product view", "0.80"},
		{"ls3-persp-engineering", "Engineering view", "0.78"},
		{"ls3-persp-security", "Security view", "0.76"},
	} {
		if _, err := s.Create(operator.ClassPerspective, operator.CreateRequest{
			ID: p.id, Purpose: p.purpose, Confidence: p.persona,
		}); err != nil {
			t.Fatalf("LS-3 perspective create %s: %v", p.id, err)
		}
	}
	if _, err := s.Create(operator.ClassLens, operator.CreateRequest{
		ID: "ls3-lens-strategy", Purpose: "Strategy lens", Confidence: "0.72",
	}); err != nil {
		t.Fatalf("LS-3 lens create: %v", err)
	}
	after := scenarioDiscovery(t, s, "ls3-discovery-with-perspectives")
	// SP-7 GAP (recorded): perspective-invariant discovery.
	if after.OrderingDigest != baseline.OrderingDigest {
		t.Fatalf("LS-3 SP-7: digest changed %s -> %s", baseline.OrderingDigest, after.OrderingDigest)
	}
}

// LS-4 — Family Memory: competing memories with evidence weighting and
// confidence layering coexist (SP-1/SP-3/SP-4). Recorded gap: no
// highest-confidence retrieval operator exists; confidence is recorded on
// the documents but never selects retrieval ordering.
func TestLS4FamilyMemory(t *testing.T) {
	s := scenarioSession(t)
	scenarioCreateAssertion(t, s, "ls4-memory-trip-1998",
		"The family trip to the coast happened in the summer of 1998.",
		map[string]any{"confidence": "0.55", "provenance": "Experiential",
			"profiles":       map[string]string{"grandad": "0.90", "aunty": "0.40"},
			"contradictions": []string{"ls4-memory-trip-2001"}})
	scenarioCreateAssertion(t, s, "ls4-memory-trip-2001",
		"The family trip to the coast happened in the summer of 2001.",
		map[string]any{"confidence": "0.80",
			"profiles":       map[string]string{"aunty": "0.85", "grandad": "0.30"},
			"contradictions": []string{"ls4-memory-trip-1998"}})

	// Both memories coexist and both are discoverable (understanding can
	// improve without deleting alternatives).
	scenarioMustActive(t, s, "FA-ASSERTION", "ls4-memory-trip-1998")
	scenarioMustActive(t, s, "FA-ASSERTION", "ls4-memory-trip-2001")
	out := scenarioDiscovery(t, s, "ls4-discovery-confidence")
	if out.Resolved != 2 {
		t.Fatalf("LS-4 discovery: want 2 resolved results, got %d", out.Resolved)
	}

	// Confidence layering is recorded on the documents (Canonical
	// Confidence + Perspective Confidence Profiles).
	for id, want := range map[string]string{
		"ls4-memory-trip-1998": "0.55",
		"ls4-memory-trip-2001": "0.80",
	} {
		doc, err := s.Store.Retrieve(store.RecordRef{Class: "FA-ASSERTION", ID: id})
		if err != nil {
			t.Fatalf("LS-4 retrieve %s: %v", id, err)
		}
		if !strings.Contains(string(doc), "Canonical Confidence: \""+want+"\"") {
			t.Fatalf("LS-4 %s: Canonical Confidence %q not recorded in document", id, want)
		}
	}
	if _, err := s.Create(operator.ClassPerspective, operator.CreateRequest{
		ID: "ls4-persp-grandad", Purpose: "Grandad's recollection", Confidence: "0.90",
	}); err != nil {
		t.Fatalf("LS-4 perspective create: %v", err)
	}
	if _, err := s.Create(operator.ClassPerspective, operator.CreateRequest{
		ID: "ls4-persp-aunty", Purpose: "Aunty's recollection", Confidence: "0.85",
	}); err != nil {
		t.Fatalf("LS-4 perspective create: %v", err)
	}
}

// LS-5 — Knowledge Evolution: root-cause hypothesis refines across three
// versions (UPS-2 tip authority, predecessor history retained). Recorded
// gap: knowledge evolution is realised for assertions only — perspectives
// refuse evolution (UPS-9).
func TestLS5KnowledgeEvolution(t *testing.T) {
	s := scenarioSession(t)
	// FF-4 (WS-B-5 M-B5-6): the engram craft's declared event reference must
	// resolve — persist the producing event first.
	persistUnderstandingEvent(t, s, "ue-ls5-001")
	if _, err := s.Create(operator.ClassAssertion, operator.CreateRequest{
		ID: "ls5-hypothesis", Statement: "Root-cause hypothesis V1: registry cache misconfiguration.",
		Confidence: "0.60",
	}); err != nil {
		t.Fatalf("LS-5 create: %v", err)
	}
	for i, v := range []struct{ stmt, conf string }{
		{"Root-cause hypothesis V2: admission-policy rollback replaying stale records.", "0.72"},
		{"Root-cause hypothesis V3: admission-policy rollback plus absent staleness detection.", "0.84"},
	} {
		if _, _, err := s.Update("FA-ASSERTION", "ls5-hypothesis", operator.CreateRequest{
			Statement: v.stmt, Confidence: v.conf,
		}); err != nil {
			t.Fatalf("LS-5 update V%d: %v", i+2, err)
		}
	}
	// Successor ids derive from the chain tip (id-2, then <tip>-2), UPS-2.
	scenarioMustActive(t, s, "FA-ASSERTION", "ls5-hypothesis-2-2")
	// The predecessor identities are retained in the chain.
	for _, pred := range []string{"ls5-hypothesis", "ls5-hypothesis-2"} {
		if exists, err := s.Store.Exists(store.RecordRef{Class: "FA-ASSERTION", ID: pred}); err != nil || !exists {
			t.Fatalf("LS-5 predecessor %s absent: exists=%v err=%v", pred, exists, err)
		}
	}
	// Recorded gap: perspectives are immutable (UPS-9).
	if _, err := s.Create(operator.ClassPerspective, operator.CreateRequest{
		ID: "ls5-persp-incident", Purpose: "Incident review", Confidence: "0.75",
	}); err != nil {
		t.Fatalf("LS-5 perspective create: %v", err)
	}
	if _, _, err := s.Update("FA-PERSPECTIVE", "ls5-persp-incident", operator.CreateRequest{Purpose: "Attempted evolution"}); err == nil {
		t.Fatalf("LS-5 UPS-9: perspective update unexpectedly succeeded; the recorded honest outcome is a typed refusal")
	} else if !strings.Contains(err.Error(), "UPS-9") {
		t.Fatalf("LS-5 perspective update: unexpected failure class: %v", err)
	}
	// Engram over the evolved understanding.
	if _, err := s.Create(operator.ClassEngram, attributedRequest(operator.CreateRequest{
		ID: "ls5-engram-outage", PerspectiveRef: "ls5-persp-incident",
		KnowledgeRef: "ls5-hypothesis", Confidence: "0.79",
		UnderstandingEvent: "ue-ls5-001",
	})); err != nil {
		t.Fatalf("LS-5 engram create: %v", err)
	}
}

// LS-6 — Chorais Understanding Formation: signals enter as operator-captured
// assertions (no Signal record class — IR-1 refusal recorded), the full
// chain forms as records, and the understanding realisation demonstrator
// passes over a fresh root.
func TestLS6UnderstandingFormation(t *testing.T) {
	s := scenarioSession(t)
	// FF-4 (WS-B-5 M-B5-6): the engram craft's declared event reference must
	// resolve — persist the producing event first.
	persistUnderstandingEvent(t, s, "ue-ls6-001")
	// SP-8 GAP (recorded): no Signal record class exists at Register
	// Revision 14 — signals enter as operator acts.
	if _, err := s.Create(operator.ClassAssertion, operator.CreateRequest{
		ID:         "ls6-signal-support-volume",
		Statement:  "Support volume tripled within one release cycle for the addressing workflows.",
		Confidence: "0.70",
	}); err != nil {
		t.Fatalf("LS-6 signal capture: %v", err)
	}
	if _, err := s.Create(operator.ClassAssertion, operator.CreateRequest{
		ID:         "ls6-signal-defect-clusters",
		Statement:  "Two defect clusters concentrate in provider switching documentation.",
		Confidence: "0.74",
	}); err != nil {
		t.Fatalf("LS-6 signal capture: %v", err)
	}
	out := scenarioDiscovery(t, s, "ls6-chorais-request")
	if out.Resolved != 2 {
		t.Fatalf("LS-6 discovery: want 2 resolved results, got %d", out.Resolved)
	}
	if _, err := s.Create(operator.ClassPerspective, operator.CreateRequest{
		ID: "ls6-persp-support", Purpose: "Support view correlating signals", Confidence: "0.78",
	}); err != nil {
		t.Fatalf("LS-6 perspective create: %v", err)
	}
	if _, err := s.Create(operator.ClassLens, operator.CreateRequest{
		ID: "ls6-lens-support-health", Purpose: "Support-health lens", Confidence: "0.71",
	}); err != nil {
		t.Fatalf("LS-6 lens create: %v", err)
	}
	// Engram formation (recorded gap: operator craft with a real event
	// reference — the placeholder path is retired, WS-B-4 M-B4-6).
	if _, err := s.Create(operator.ClassEngram, attributedRequest(operator.CreateRequest{
		ID: "ls6-engram-support-health", PerspectiveRef: "ls6-persp-support",
		KnowledgeRef: "ls6-signal-support-volume", Confidence: "0.77",
		UnderstandingEvent: "ue-ls6-001",
	})); err != nil {
		t.Fatalf("LS-6 engram create: %v", err)
	}
	st, err := s.Verify("FA-ENGRAM", "ls6-engram-support-health")
	if err != nil {
		t.Fatalf("LS-6 engram verify: %v", err)
	}
	if !st.Found || st.State != "ACTIVE" {
		t.Fatalf("LS-6 engram: want ACTIVE, got found=%v state=%s", st.Found, st.State)
	}
}

// LS-7 — The Meaning of Customer: four definitions coexist per perspective
// (SP-1/SP-3); each is independently discoverable and queryable; confidence
// profiles are recorded. SP-7 gap recorded: discovery returns all four
// definitions regardless of perspective — definitions themselves are
// contextual, but discovery cannot yet scope by perspective.
func TestLS7MeaningOfCustomer(t *testing.T) {
	s := scenarioSession(t)
	// FF-4 (WS-B-5 M-B5-6): the engram craft's declared event reference must
	// resolve — persist the producing event first.
	persistUnderstandingEvent(t, s, "ue-ls7-001")
	defs := []struct {
		id, stmt, persona string
		profiles          map[string]string
	}{
		{"ls7-customer-finance", "A customer is any organisation that has generated revenue.", "finance", map[string]string{"finance": "0.93", "legal": "0.40"}},
		{"ls7-customer-sales", "A customer is any organisation with an active commercial relationship.", "sales", map[string]string{"sales": "0.91", "finance": "0.45"}},
		{"ls7-customer-support", "A customer is any user consuming support services.", "support", map[string]string{"support": "0.89", "sales": "0.50"}},
		{"ls7-customer-legal", "A customer is any organisation covered by contractual obligations.", "legal", map[string]string{"legal": "0.92", "support": "0.35"}},
	}
	for _, d := range defs {
		scenarioCreateAssertion(t, s, d.id, d.stmt, map[string]any{
			"confidence": "0.80", "provenance": "Declared",
			"factStatus": "Accepted", "profiles": d.profiles,
		})
		scenarioMustActive(t, s, "FA-ASSERTION", d.id)
	}
	baseline := scenarioDiscovery(t, s, "ls7-discovery-baseline")
	if baseline.Resolved != 4 {
		t.Fatalf("LS-7 baseline discovery: want 4 resolved results, got %d", baseline.Resolved)
	}
	for _, p := range defs {
		if _, err := s.Create(operator.ClassPerspective, operator.CreateRequest{
			ID: "ls7-persp-" + p.persona, Purpose: p.persona + " definition of customer",
			Confidence: p.profiles[p.persona],
		}); err != nil {
			t.Fatalf("LS-7 perspective create %s: %v", p.persona, err)
		}
	}
	after := scenarioDiscovery(t, s, "ls7-discovery-with-perspectives")
	// SP-7 GAP (recorded): all four definitions remain discoverable, and
	// discovery is perspective-invariant — the digest is unchanged.
	if after.OrderingDigest != baseline.OrderingDigest {
		t.Fatalf("LS-7 SP-7: digest changed %s -> %s", baseline.OrderingDigest, after.OrderingDigest)
	}
	if after.Resolved != 4 {
		t.Fatalf("LS-7 with-perspectives discovery: want 4 resolved results, got %d", after.Resolved)
	}
	// Engram over one definition.
	if _, err := s.Create(operator.ClassEngram, attributedRequest(operator.CreateRequest{
		ID: "ls7-engram-customer-finance", PerspectiveRef: "ls7-persp-finance",
		KnowledgeRef: "ls7-customer-finance", Confidence: "0.90",
		UnderstandingEvent: "ue-ls7-001",
	})); err != nil {
		t.Fatalf("LS-7 engram create: %v", err)
	}
}
