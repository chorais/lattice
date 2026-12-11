package synaptic

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/tension"
)

// tension_test.go — the Synaptic relationship-tension derivation surface of
// record (TI-4, TI-6, TI-7 of AUTHORITY-ECOS-F-17-WS-G-TENSION-IMPLEMENTATION-01).
//
// The suite exercises the mandatory acceptance tests over the real pipeline:
// every scenario is built through the certified admission path (candidate →
// assertion → governance classification → promotion / escalation), never from
// hand-crafted estate bytes, so the derivation is always proven against the
// estate the service actually produces (A1 Part II posture).
//
// Derivation posture asserted throughout (TENSION-DEFINITION-01 DISPOSITION-01;
// TENSION-IMPLEMENTATION-DESIGN-01 DISPOSITION-01; binding, never reopened):
//
//   - Derived Only: derivation is read-only — no FA-TENSION record class, no
//     write of any kind, no governance state change (TIT-8/TIT-10/TIT-14).
//   - Determinism: equivalent estates produce equivalent signals, assessments
//     and identities; acceptable variance is none (TIT-8).
//   - Lifecycle-rung reduction (F3-FC1 posture): a claim chain is one claim at
//     three rungs; the Accepted rung speaks for the claim, and a lower rung
//     stands only when it carries a divergent declared confidence — the CE-3
//     challenger posture.

// policyOfTest is the derivation policy of record under test.
func policyOfTest() tension.Policy {
	return tension.Policy{Revision: TensionDerivationRevision}
}

// TestTensionDerivationRevisionPinned pins the Synaptic derivation revision to
// the primitive's DefaultPolicy revision (TDI-D1 revision participation): the
// two declarations are one revision of record, and a drift between them is a
// test failure, never a silent re-interpretation.
func TestTensionDerivationRevisionPinned(t *testing.T) {
	if TensionDerivationRevision != tension.DefaultPolicy().Revision {
		t.Fatalf("derivation revision drift: synaptic %q, primitive default %q — the two declarations are one revision of record (TDI-D1)",
			TensionDerivationRevision, tension.DefaultPolicy().Revision)
	}
}

// TestBalanceSideOfRecord pins the balance-side resolution of record over the
// governed vocabulary: the support family affirms, the oppose family and the
// governed negation spellings oppose, and a neutral (or pending-vocabulary)
// type declares no balance side at all.
func TestBalanceSideOfRecord(t *testing.T) {
	cases := []struct {
		relType string
		want    string
	}{
		{"Causes", tension.SideBalanceAffirm},
		{"Supports", tension.SideBalanceAffirm},
		{"Corroborates", tension.SideBalanceAffirm},
		{"Influences", tension.SideBalanceAffirm},
		{"Depends-On", tension.SideBalanceAffirm},
		{"Derived-From", tension.SideBalanceAffirm},
		{"Contradicts", tension.SideBalanceOppose},
		{"Challenges", tension.SideBalanceOppose},
		{"Does-Not-Cause", tension.SideBalanceOppose},
		{"Does-Not-Support", tension.SideBalanceOppose},
		{"Does-Not-Depend-On", tension.SideBalanceOppose},
		// Neutral members of the governed vocabulary: no opposing influence.
		{"Related-To", ""},
		{"Contains", ""},
		{"References", ""},
		{"Governs", ""},
		{"Supersedes", ""},
		// Pending-vocabulary spelling: no side, never an invented one.
		{"weirdly_related_to", ""},
		{"", ""},
	}
	for _, tc := range cases {
		if got := balanceSide(tc.relType); got != tc.want {
			t.Errorf("balanceSide(%q) = %q, want %q", tc.relType, got, tc.want)
		}
	}
}

// TestSeverityBaseOfRecord pins the contradiction severity base weights of
// record and the fail-closed posture: an undeclared severity is a typed
// refusal, never a silent default.
func TestSeverityBaseOfRecord(t *testing.T) {
	for _, tc := range []struct {
		severity string
		want     float64
	}{
		{"high", 0.9},
		{"medium", 0.6},
		{"low", 0.3},
	} {
		got, err := severityBase(tc.severity)
		if err != nil {
			t.Fatalf("severityBase(%q): %v", tc.severity, err)
		}
		if got != tc.want {
			t.Errorf("severityBase(%q) = %v, want %v", tc.severity, got, tc.want)
		}
	}
	if _, err := severityBase("extreme"); err == nil {
		t.Fatal("severityBase(\"extreme\") accepted an undeclared severity — unknown severity is a typed failure, never a silent default")
	}
}

// TestRelationshipScopeOfRecord pins the scope identity of record: the sorted
// class-qualified participant pair — the assessment identity anchor. Fewer
// than two participants is a typed failure, never a silent scope.
func TestRelationshipScopeOfRecord(t *testing.T) {
	rel := gen.Relationship{
		Id: "rel-test",
		Participants: []gen.RecordReference{
			{TargetClass: "FA-ASSERTION", Identifier: "asrt-sun-001"},
			{TargetClass: "FA-ASSERTION", Identifier: "asrt-heat-001"},
		},
	}
	scope, err := relationshipScope(rel)
	if err != nil {
		t.Fatalf("relationshipScope: %v", err)
	}
	want := "fa-assertion|asrt-heat-001->fa-assertion|asrt-sun-001"
	if scope != want {
		t.Fatalf("scope = %q, want %q (sorted class-qualified pair)", scope, want)
	}

	partial := gen.Relationship{Id: "rel-partial", Participants: rel.Participants[:1]}
	if _, err := relationshipScope(partial); err == nil {
		t.Fatal("relationshipScope accepted a single-participant relationship — fewer than two participants is a typed failure")
	}
}

// escalationSubmitter builds a trusted submission over the base fixture pair
// with the declared overrides applied — the shared escalation posture builder.
func escalationSubmitter(mutate func(*Submission)) Submission {
	sub := baseSub()
	mutate(&sub)
	return sub
}

// expectOneAssessment asserts the derivation produced exactly one assessment
// for the single escalated scope and returns it.
func expectOneAssessment(t *testing.T, st store.Store) tension.TensionAssessment {
	t.Helper()
	asses, err := AssessRelationshipTension(st)
	if err != nil {
		t.Fatalf("assess relationship tension: %v", err)
	}
	if len(asses) != 1 {
		t.Fatalf("assessments = %d, want 1 (one escalated scope)", len(asses))
	}
	return asses[0]
}

// TIT-4 (A1 CE-2) — Competing trusted sources. Two trusted sources submit
// opposing claims over the same pair: both assertions retained, conflict
// exposed, no silent winner, no last-writer-wins. The surfaced contradiction
// entity drives the contradiction sides; the accepted claim affirms and the
// competing negation claim opposes. The scope assesses HIGH, driven by
// contradiction and support/opposition balance — and by nothing else: the
// competing sources submitted different relationship types, so the per-type
// provenance groups each carry one actor and no provenance divergence fires.
func TestTIT4CompetingTrustedSources(t *testing.T) {
	st := openTestEstate(t)

	out1 := run(t, st, baseSub())
	wantClassification(t, out1, AutoAccept)

	sub2 := escalationSubmitter(func(s *Submission) {
		s.Predicate = "Does-Not-Cause"
		s.SourceActor = "doc:EX-MOON"
	})
	out2 := run(t, st, sub2)
	wantClassification(t, out2, EscalationRequired)
	if len(out2.Contradictions) != 1 {
		t.Fatalf("contradiction entities = %d, want 1 — the competing claim surfaces exactly one conflict of record", len(out2.Contradictions))
	}
	if out2.Contradictions[0].ConflictType != ConflictLogical {
		t.Fatalf("conflict type = %q, want %q (explicit negation pair)", out2.Contradictions[0].ConflictType, ConflictLogical)
	}

	a := expectOneAssessment(t, st)
	if a.Band != tension.BandHigh {
		t.Fatalf("band = %s, want HIGH — accepted affirm claim versus double-weighted oppose claims with surfaced contradiction", a.Band)
	}
	if a.Score <= 0.5 || a.Score > 0.75 {
		t.Fatalf("score %v outside the HIGH band range (0.5, 0.75]", a.Score)
	}
	wantDrivers := []string{tension.DriverContradiction, tension.DriverBalance}
	if !reflect.DeepEqual(a.Drivers, wantDrivers) {
		t.Fatalf("drivers = %v, want %v — no provenance divergence: the competing claims are different types, each provenance group carries one actor", a.Drivers, wantDrivers)
	}
	sides := map[string]bool{}
	for _, c := range a.Contributors {
		sides[c.Side] = true
	}
	for _, want := range []string{
		tension.SideContradictionLeft, tension.SideContradictionRight,
		tension.SideBalanceAffirm, tension.SideBalanceOppose,
	} {
		if !sides[want] {
			t.Errorf("contributor side %q missing — the contradiction pair and both balance sides must stand in the assessment witness", want)
		}
	}
}

// TIT-5 (A1 CE-4) — Temporal distinction. Two disjoint declared validity
// windows over the same claim are temporally distinct claims, not
// contradictions: no opposing influence exists between them, so the derivation
// produces no signal and no assessment. The derivation is window-blind by
// design — the temporal doctrine is executed by the governance classifier
// (REVIEW REQUIRED), and equal declared confidences give the reversal claim
// group no spread to derive from.
func TestTIT5TemporalDistinctNotOpposing(t *testing.T) {
	st := openTestEstate(t)

	first := escalationSubmitter(func(s *Submission) {
		s.Predicate = "Depends-On"
		s.EffectiveFrom = "2023-01-01"
		s.EffectiveTo = "2025-12-31"
	})
	out1 := run(t, st, first)
	wantClassification(t, out1, AutoAccept)

	second := escalationSubmitter(func(s *Submission) {
		s.Predicate = "Depends-On"
		s.EffectiveFrom = "2026-01-01"
		s.EffectiveTo = "2027-12-31"
	})
	out2 := run(t, st, second)
	wantClassification(t, out2, ReviewRequired)

	signals, err := DeriveRelationshipTensionSignals(st)
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	if len(signals) != 0 {
		t.Fatalf("signals = %d, want 0 — temporally distinct claims with equal confidence carry no unresolved opposing influence", len(signals))
	}
	asses, err := AssessRelationshipTension(st)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(asses) != 0 {
		t.Fatalf("assessments = %d, want 0", len(asses))
	}
}

// TIT-6 (A1 CE-3) — Confidence reversal. A trusted 0.92 claim is auto-accepted;
// the same actor resubmits at 0.12: governance review is invoked, the
// confidence history of both records is preserved, never overwritten, and the
// derivation surfaces the reversal as the challenger posture of record — the
// divergent lower rungs stand beside the accepted rung and the scope assesses
// CRITICAL, driven by (among others) confidence-reversal.
func TestTIT6ConfidenceReversal(t *testing.T) {
	st := openTestEstate(t)

	base := baseSub()
	base.Confidence = "0.92"
	out1 := run(t, st, base)
	wantClassification(t, out1, AutoAccept)

	resub := baseSub()
	resub.Confidence = "0.12"
	out2 := run(t, st, resub)
	wantClassification(t, out2, EscalationRequired)

	a := expectOneAssessment(t, st)
	if a.Band != tension.BandCritical {
		t.Fatalf("band = %s, want CRITICAL — a 0.92-versus-0.12 reversal over one claim is unresolved opposing influence at full magnitude", a.Band)
	}
	if a.Score <= 0.75 {
		t.Fatalf("score %v at or below the CRITICAL threshold 0.75", a.Score)
	}
	hasReversal := false
	for _, d := range a.Drivers {
		if d == tension.DriverReversal {
			hasReversal = true
		}
	}
	if !hasReversal {
		t.Fatalf("drivers %v omit %q — the confidence reversal must participate in the derivation", a.Drivers, tension.DriverReversal)
	}
	// The accepted rung speaks for the agreeing lower rungs; only the
	// divergent challenger rungs stand beside it: three affirm contributions
	// (accepted 0.92, challenger candidate 0.12, challenger assertion 0.12).
	affirm := 0.0
	for _, c := range a.Contributors {
		if c.Side == tension.SideBalanceAffirm {
			affirm += c.Weight
		}
	}
	if affirm < 1.15 || affirm > 1.17 {
		t.Fatalf("balance:affirm weight sum %v, want 0.92 + 0.12 + 0.12 — lifecycle rungs agreeing with the accepted rung must not inflate the claim, divergent challengers must stand", affirm)
	}
}

// TIT-7 (A1 CE-7) — Provenance divergence. Identical claim, different declared
// source actors: provenance chains are retained in full — no provenance
// collapse — and the divergence derives the provenance contributor sides over
// the scope, driving the assessment to CRITICAL alongside the surfaced Source
// conflict and the balance of the competing claims.
func TestTIT7ProvenanceDivergence(t *testing.T) {
	st := openTestEstate(t)

	out1 := run(t, st, baseSub())
	wantClassification(t, out1, AutoAccept)

	sub2 := escalationSubmitter(func(s *Submission) {
		s.SourceActor = "doc:EX-MOON"
	})
	out2 := run(t, st, sub2)
	wantClassification(t, out2, EscalationRequired)
	if len(out2.Contradictions) != 1 || out2.Contradictions[0].ConflictType != ConflictSource {
		t.Fatalf("conflict of record = %+v, want one %q conflict", out2.Contradictions, ConflictSource)
	}

	// No provenance collapse: both provenance chains still stand in the estate.
	if !exists(t, st, store.RecordRef{Class: "FA-RELATIONSHIP", ID: out1.RelationshipID}) {
		t.Fatalf("accepted relationship %s missing — provenance collapse (A1 CE-7 failure posture)", out1.RelationshipID)
	}
	if !exists(t, st, store.RecordRef{Class: "FA-RELATIONSHIP", ID: out2.AssertionID}) {
		t.Fatalf("competing assertion %s missing — provenance collapse (A1 CE-7 failure posture)", out2.AssertionID)
	}

	a := expectOneAssessment(t, st)
	if a.Band != tension.BandCritical {
		t.Fatalf("band = %s, want CRITICAL — tripled affirm weight against doubled provenance opposition and surfaced contradiction", a.Band)
	}
	wantDrivers := []string{tension.DriverContradiction, tension.DriverProvenance, tension.DriverBalance}
	if !reflect.DeepEqual(a.Drivers, wantDrivers) {
		t.Fatalf("drivers = %v, want %v", a.Drivers, wantDrivers)
	}
	provActors := map[string]float64{}
	for _, c := range a.Contributors {
		if actor, ok := strings.CutPrefix(c.Side, tension.SidePrefixProvenance); ok {
			provActors[actor] += c.Weight
		}
	}
	if len(provActors) != 2 {
		t.Fatalf("provenance sides = %v, want two distinct declared source actors — no provenance collapse", provActors)
	}
	for actor, weight := range provActors {
		if weight <= 0 || weight > 2 {
			t.Errorf("provenance actor %q weight sum %v outside the declared posture (first source 0.90, competing chain 1.80)", actor, weight)
		}
	}
}

// TIT-8 — derivation determinism and read-only surfacing. Deriving and
// assessing twice over an unchanged estate yields identical signals and
// assessments (acceptable variance is none), and the estate is untouched by
// derivation: the FA-RELATIONSHIP and FB-GOVERNANCE-RECORDS enumerations are
// byte-identical before and after. No FA-TENSION record class exists; no
// governance state is written (Derived Only; advisory signal).
func TestTIT8DerivationDeterminismAndReadOnly(t *testing.T) {
	st := openTestEstate(t)

	base := baseSub()
	base.Confidence = "0.92"
	run(t, st, base)
	resub := baseSub()
	resub.Confidence = "0.12"
	run(t, st, resub)

	enumRel := func() []store.RecordRef {
		t.Helper()
		refs, err := st.Enumerate("FA-RELATIONSHIP")
		if err != nil {
			t.Fatalf("enumerate FA-RELATIONSHIP: %v", err)
		}
		return refs
	}
	enumGov := func() []store.RecordRef {
		t.Helper()
		refs, err := st.Enumerate("FB-GOVERNANCE-RECORDS")
		if err != nil {
			t.Fatalf("enumerate FB-GOVERNANCE-RECORDS: %v", err)
		}
		return refs
	}

	relBefore, govBefore := enumRel(), enumGov()

	signals1, err := DeriveRelationshipTensionSignals(st)
	if err != nil {
		t.Fatalf("derive 1: %v", err)
	}
	asses1, err := AssessRelationshipTension(st)
	if err != nil {
		t.Fatalf("assess 1: %v", err)
	}
	signals2, err := DeriveRelationshipTensionSignals(st)
	if err != nil {
		t.Fatalf("derive 2: %v", err)
	}
	asses2, err := AssessRelationshipTension(st)
	if err != nil {
		t.Fatalf("assess 2: %v", err)
	}

	if len(signals1) == 0 {
		t.Fatal("signals = 0 — the CE-3 estate must carry at least one signalling scope for the determinism proof")
	}
	if !reflect.DeepEqual(signals1, signals2) {
		t.Fatal("signal derivation diverged between equivalent runs — acceptable variance is none (TIT-8)")
	}
	if !reflect.DeepEqual(asses1, asses2) {
		t.Fatal("assessment derivation diverged between equivalent runs — acceptable variance is none (TIT-8)")
	}
	for _, a := range asses1 {
		if a.Band == tension.BandCritical {
			// A CRITICAL assessment exists in this estate: governance
			// independence is exactly the read-only posture asserted below.
			_ = a
		}
	}

	relAfter, govAfter := enumRel(), enumGov()
	if !reflect.DeepEqual(relBefore, relAfter) {
		t.Fatalf("FA-RELATIONSHIP enumeration changed across derivation (%d -> %d records) — derivation wrote to the estate (Derived Only violated)", len(relBefore), len(relAfter))
	}
	if !reflect.DeepEqual(govBefore, govAfter) {
		t.Fatalf("FB-GOVERNANCE-RECORDS enumeration changed across derivation (%d -> %d records) — derivation touched governance state (advisory signal violated)", len(govBefore), len(govAfter))
	}
}

// TIT-13 (A1 CE-8) — Mass contradiction event. A 1000-relationship import is
// fully accepted; 50 negation submissions over accepted pairs each surface a
// Logical conflict and escalate. Conflicts are surfaced, the non-conflicting
// remainder continues processing, the batch is never wholesale rejected — and
// derivation over the mass estate stays deterministic and replay-consistent at
// scale: 50 scopes, all HIGH, every replay matching with zero divergence.
func TestTIT13MassContradictionEvent(t *testing.T) {
	st := openTestEstate(t)

	for i := 0; i < 50; i++ {
		id := fmt.Sprintf("asrt-mass-%03d", i)
		if _, err := st.Persist(fixtureAssertionDoc(id, fmt.Sprintf("Mass fixture statement %03d.", i))); err != nil {
			t.Fatalf("persist assertion %s: %v", id, err)
		}
	}

	// pairsOfRecord enumerates the import domain as 1000 distinct UNORDERED
	// fixture pairs in deterministic triangular order. Unordered distinctness
	// is load-bearing: the claim key of record compares participants as an
	// unordered set, so a reversed pair is the same claim and a reversed
	// redeclaration would classify as a duplicate of its own twin rather than
	// a fresh import relationship (CE-8: the non-conflicting import continues
	// processing; nothing silently collapses into a duplicate). Never
	// reflexive, always inside the 50 fixture assertions.
	pairs := make([][2]int, 0, 1000)
	{
		a, b := 0, 1
		for len(pairs) < 1000 {
			pairs = append(pairs, [2]int{a, b})
			b++
			if b == 50 {
				a++
				b = a + 1
			}
		}
	}
	pairFor := func(i int) (a, b int) {
		return pairs[i][0], pairs[i][1]
	}

	massSub := func(predicate string, i int) Submission {
		a, b := pairFor(i)
		return Submission{
			Subject:      fmt.Sprintf("asrt-mass-%03d", a),
			SubjectClass: "FA-ASSERTION",
			Object:       fmt.Sprintf("asrt-mass-%03d", b),
			ObjectClass:  "FA-ASSERTION",
			Predicate:    predicate,
			Evidence:     []string{"asrt-orbit-001"},
			Confidence:   "0.90",
			Strength:     "strong",
			Source:       "User Created",
			SourceActor:  "doc:EX-SUN",
			Trusted:      true,
		}
	}

	subs := make([]Submission, 0, 1050)
	for i := 0; i < 1000; i++ {
		subs = append(subs, massSub("Causes", i))
	}
	for j := 0; j < 50; j++ {
		// j*7 lands on distinct accepted Causes pairs: every negation
		// submission targets a standing accepted claim and escalates.
		subs = append(subs, massSub("Does-Not-Cause", j*7))
	}

	p, err := Open(st, Inputs{RequestedBy: "test", ExecutedBy: "test"})
	if err != nil {
		t.Fatalf("open pipeline: %v", err)
	}
	report, err := p.RelateBatch(subs)
	if err != nil {
		t.Fatalf("relate batch: %v", err)
	}
	if report.AutoAccepted != 1000 {
		t.Fatalf("auto-accepted = %d, want 1000 — the non-conflicting import continues processing (CE-8)", report.AutoAccepted)
	}
	if report.EscalationRequired != 50 {
		t.Fatalf("escalations = %d, want 50 — every negation over an accepted pair surfaces (CE-8)", report.EscalationRequired)
	}
	if report.Duplicates != 0 || report.AutoRejected != 0 {
		t.Fatalf("duplicates = %d, auto-rejects = %d, want 0/0 — the mass import carries no silent collapse", report.Duplicates, report.AutoRejected)
	}

	signals1, err := DeriveRelationshipTensionSignals(st)
	if err != nil {
		t.Fatalf("derive 1: %v", err)
	}
	signals2, err := DeriveRelationshipTensionSignals(st)
	if err != nil {
		t.Fatalf("derive 2: %v", err)
	}
	if !reflect.DeepEqual(signals1, signals2) {
		t.Fatal("mass-estate signal derivation diverged between equivalent runs — acceptable variance is none (TIT-13)")
	}
	if len(signals1) != 50 {
		t.Fatalf("signals = %d, want 50 — one signalling scope per surfaced contradiction", len(signals1))
	}

	asses, err := AssessRelationshipTension(st)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(asses) != 50 {
		t.Fatalf("assessments = %d, want 50", len(asses))
	}
	policy := policyOfTest()
	for _, a := range asses {
		if a.Band != tension.BandHigh {
			t.Fatalf("scope %s band = %s, want HIGH — contradiction sides at 0.95 against the accepted affirm 0.90 and doubled oppose 1.80", a.Scope, a.Band)
		}
		rep, err := tension.Replay(policy, a)
		if err != nil {
			t.Fatalf("replay scope %s: %v", a.Scope, err)
		}
		if !rep.Match() {
			t.Fatalf("replay of scope %s diverged: %v — replay consistency at mass scale (TIT-13/TIT-3)", a.Scope, rep.Divergences)
		}
	}
}

// TIT-14 — read-only surfacing over an empty relationship estate: derivation
// and assessment produce nothing, touch nothing, and leave the estate exactly
// as found. No assessment is fabricated from silence; no write occurs.
func TestTIT14EmptyEstateReadOnlySurfacing(t *testing.T) {
	st := openTestEstate(t)

	before, err := st.Enumerate("FA-RELATIONSHIP")
	if err != nil {
		t.Fatalf("enumerate before: %v", err)
	}

	signals, err := DeriveRelationshipTensionSignals(st)
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	if len(signals) != 0 {
		t.Fatalf("signals = %d, want 0 — silence derives nothing", len(signals))
	}
	asses, err := AssessRelationshipTension(st)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(asses) != 0 {
		t.Fatalf("assessments = %d, want 0", len(asses))
	}

	after, err := st.Enumerate("FA-RELATIONSHIP")
	if err != nil {
		t.Fatalf("enumerate after: %v", err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("estate enumeration changed across derivation over an empty graph — read-only surfacing violated (TIT-14)")
	}
}

// --- TI-5A governance independence: TIT-20, TIT-23, TI-R11 --------------------
//
// The TI-5A amendment binds tension to the advisory role: CRITICAL tension
// creates visibility obligations only — never governance obligations
// (TDI-PD-5; PT-5/PT-6 prohibited). The battery below proves the posture
// behaviourally: governance outcomes over an estate that has carried CRITICAL
// derived tension are identical, record for record, to outcomes over the
// identical estate that never carried a derivation.

// twinGovernanceEstates builds two identical CE-7 posture estates: each
// carries the accepted base claim and the escalated divergent-actor competing
// chain, so CRITICAL relationship tension is derivable on both. Every estate
// write flows through the certified admission path and is digest-derived and
// deterministic — cross-estate equality of outcomes and enumerations is a
// behavioural proof, never an accident of construction.
func twinGovernanceEstates(t *testing.T) (e1, e2 store.Store) {
	t.Helper()
	build := func() store.Store {
		st := openTestEstate(t)
		wantClassification(t, run(t, st, baseSub()), AutoAccept)
		wantClassification(t, run(t, st, escalationSubmitter(func(s *Submission) {
			s.SourceActor = "doc:EX-MOON"
		})), EscalationRequired)
		return st
	}
	return build(), build()
}

// TestTIT20GovernanceIndependenceBehavioural (TI-5A TIT-20, strengthening
// TIT-8 by proving behaviour, not merely observing outcomes): a battery of
// trusted, untrusted and negation submissions produces identical, fully
// deterministic outcomes on two identical estates — one of which has carried
// a derived CRITICAL assessment, one of which never has. No governance branch
// is conditioned on tension: the primitive is invisible to classification,
// routing and escalation.
func TestTIT20GovernanceIndependenceBehavioural(t *testing.T) {
	e1, e2 := twinGovernanceEstates(t)

	// Derive CRITICAL tension on e1 only — the proof of record is that
	// governance behaviour is identical whether or not a CRITICAL assessment
	// has been derived over the estate.
	a := expectOneAssessment(t, e1)
	if a.Band != tension.BandCritical {
		t.Fatalf("band = %s, want CRITICAL — the CE-7 posture must assess CRITICAL for the independence proof to bind", a.Band)
	}

	// The three governance postures of the acceptance battery, each exercised
	// over a fresh claim so no posture interferes with another.
	battery := []struct {
		name string
		sub  Submission
		want string
	}{
		{"trusted unrelated claim", func() Submission {
			s := baseSub()
			s.Subject, s.Object = "asrt-heat-001", "asrt-orbit-001"
			return s
		}(), AutoAccept},
		{"untrusted new claim", func() Submission {
			s := baseSub()
			s.Subject, s.Object = "asrt-sun-001", "asrt-orbit-001"
			s.Evidence = []string{"asrt-heat-001"}
			s.Trusted = false
			s.SourceActor = "doc:UNTRUSTED"
			return s
		}(), ReviewRequired},
		{"trusted negation over the accepted pair", func() Submission {
			s := baseSub()
			s.Predicate = "Does-Not-Cause"
			return s
		}(), EscalationRequired},
	}

	for _, tc := range battery {
		outA := run(t, e1, tc.sub)
		outB := run(t, e2, tc.sub)
		wantClassification(t, outA, tc.want)
		wantClassification(t, outB, tc.want)
		if !reflect.DeepEqual(outA, outB) {
			t.Fatalf("%s: outcomes diverged between the tension-derived and derivation-free estates — governance coupled to tension (TIT-20 violation):\nA: %+v\nB: %+v", tc.name, outA, outB)
		}
	}
}

// TestTIT23NoHiddenGovernanceCoupling (TI-5A TIT-23): injecting CRITICAL
// tension during the review and escalation postures leaves the review process
// unchanged — classifications identical, routing payloads byte-equal,
// contradiction classifications and severities identical, and the estate
// enumerations equal across the twins (the derivation wrote nothing and the
// identical submissions wrote identical records).
func TestTIT23NoHiddenGovernanceCoupling(t *testing.T) {
	e1, e2 := twinGovernanceEstates(t)

	// CRITICAL tension is derived over e1 only.
	a := expectOneAssessment(t, e1)
	if a.Band != tension.BandCritical {
		t.Fatalf("band = %s, want CRITICAL — no hidden coupling can be proven against a posture that is not CRITICAL", a.Band)
	}

	review := escalationSubmitter(func(s *Submission) {
		s.Subject, s.Object = "asrt-sun-001", "asrt-orbit-001"
		s.Evidence = []string{"asrt-heat-001"}
		s.Trusted = false
		s.SourceActor = "doc:UNTRUSTED"
	})
	escalate := escalationSubmitter(func(s *Submission) {
		s.Predicate = "Does-Not-Cause"
	})

	aReview, bReview := run(t, e1, review), run(t, e2, review)
	wantClassification(t, aReview, ReviewRequired)
	if aReview.Classification != bReview.Classification {
		t.Fatalf("review classification diverged under derived CRITICAL tension: %s vs %s (PT-5 prohibited)", aReview.Classification, bReview.Classification)
	}
	if aReview.Routing == nil || bReview.Routing == nil {
		t.Fatalf("review routing payload missing — the coupling proof requires the routing surface: A=%v B=%v", aReview.Routing, bReview.Routing)
	}
	if !reflect.DeepEqual(aReview.Routing, bReview.Routing) {
		t.Fatalf("review routing diverged under derived CRITICAL tension — governance routing consumed tension (TIT-23 violation):\nA: %v\nB: %v", aReview.Routing, bReview.Routing)
	}

	aEsc, bEsc := run(t, e1, escalate), run(t, e2, escalate)
	wantClassification(t, aEsc, EscalationRequired)
	if aEsc.Classification != bEsc.Classification {
		t.Fatalf("escalation classification diverged under derived CRITICAL tension (PT-5 prohibited)")
	}
	if len(aEsc.Contradictions) != 1 || len(bEsc.Contradictions) != 1 {
		t.Fatalf("contradiction entities = %d/%d, want 1/1", len(aEsc.Contradictions), len(bEsc.Contradictions))
	}
	if aEsc.Contradictions[0].ConflictType != bEsc.Contradictions[0].ConflictType ||
		aEsc.Contradictions[0].Severity != bEsc.Contradictions[0].Severity {
		t.Fatalf("contradiction classification diverged under derived CRITICAL tension: %s/%s vs %s/%s",
			aEsc.Contradictions[0].ConflictType, aEsc.Contradictions[0].Severity,
			bEsc.Contradictions[0].ConflictType, bEsc.Contradictions[0].Severity)
	}

	// The estate enumerations are equal across the twins: the derivation
	// wrote nothing (Derived Only) and the identical submissions wrote
	// identical records — no hidden write, no hidden governance state.
	for _, class := range []string{"FA-RELATIONSHIP", "FB-GOVERNANCE-RECORDS", "FA-ASSERTION"} {
		refs1, err := e1.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s on e1: %v", class, err)
		}
		refs2, err := e2.Enumerate(class)
		if err != nil {
			t.Fatalf("enumerate %s on e2: %v", class, err)
		}
		if !reflect.DeepEqual(refs1, refs2) {
			t.Fatalf("%s enumeration diverged across the twins — the derivation or the tension carriage wrote estate or governance state", class)
		}
	}
}

// TestTIR11AdvisoryIntegrity (TI-R11 release gate): derived, replayable,
// non-authoritative — simultaneously. CRITICAL relationship tension is
// derivable from the CE-7 posture; every assessment replays under the policy
// of record with zero divergence (R1 deterministic recompute); and the estate
// and governance enumerations are untouched by the derivation (no FA-TENSION,
// no governance write). Visibility of record is proven at the surface report
// (cmd TIT-15); the primitive here proves it can be derived and replayed
// without ever becoming authoritative.
func TestTIR11AdvisoryIntegrity(t *testing.T) {
	st := openTestEstate(t)
	wantClassification(t, run(t, st, baseSub()), AutoAccept)
	wantClassification(t, run(t, st, escalationSubmitter(func(s *Submission) {
		s.SourceActor = "doc:EX-MOON"
	})), EscalationRequired)

	enumRel := func() []store.RecordRef {
		t.Helper()
		refs, err := st.Enumerate("FA-RELATIONSHIP")
		if err != nil {
			t.Fatalf("enumerate FA-RELATIONSHIP: %v", err)
		}
		return refs
	}
	enumGov := func() []store.RecordRef {
		t.Helper()
		refs, err := st.Enumerate("FB-GOVERNANCE-RECORDS")
		if err != nil {
			t.Fatalf("enumerate FB-GOVERNANCE-RECORDS: %v", err)
		}
		return refs
	}
	relBefore, govBefore := enumRel(), enumGov()

	// Derivable: the CRITICAL assessment is derived from the estate of record.
	asses, err := AssessRelationshipTension(st)
	if err != nil {
		t.Fatalf("assess relationship tension: %v", err)
	}
	critical := 0
	for _, a := range asses {
		if a.Band == tension.BandCritical {
			critical++
		}
		// Replayable: every assessment replays under the policy of record
		// with zero divergence (R1 deterministic recompute).
		r, err := tension.Replay(policyOfTest(), a)
		if err != nil {
			t.Fatalf("replay of scope %q: %v", a.Scope, err)
		}
		if !r.Match() {
			t.Fatalf("replay of scope %q diverged — tension is not recreatable (TI-R11 violation): %v", a.Scope, r.Divergences)
		}
	}
	if critical == 0 {
		t.Fatalf("no CRITICAL assessment derivable — the advisory-integrity gate requires the CRITICAL posture: %d assessments", len(asses))
	}

	// Non-authoritative: no estate or governance write, no FA-TENSION.
	relAfter, govAfter := enumRel(), enumGov()
	if !reflect.DeepEqual(relBefore, relAfter) {
		t.Fatalf("FA-RELATIONSHIP enumeration changed across derivation — tension became authoritative (TI-R11 violation)")
	}
	if !reflect.DeepEqual(govBefore, govAfter) {
		t.Fatalf("FB-GOVERNANCE-RECORDS enumeration changed across derivation — tension touched governance state (TI-R11 violation)")
	}
}
