package tension

import (
	"math/rand"
	"strings"
	"testing"
)

// fixtureContributor builds a valid contributor with caller-overridden fields.
func fixtureContributor(side, digest string, weight float64) TensionContributor {
	return TensionContributor{
		RecordType: "FA-RELATIONSHIP",
		RecordID:   "rel-" + side + "-" + digest[:8],
		Digest:     digest,
		Side:       side,
		Weight:     weight,
		Driver:     DriverBalance,
	}
}

// fixtureSignal builds a two-sided signal over the declared scope.
func fixtureSignal(scope string, left, right TensionContributor) TensionSignal {
	return TensionSignal{
		Scope:        scope,
		Axis:         AxisRelationship,
		Contributors: []TensionContributor{left, right},
	}
}

const testScope = "fa-assertion|asrt-a->fa-assertion|asrt-b"

func TestBandMappingOfRecord(t *testing.T) {
	cases := []struct {
		score TensionScore
		band  TensionBand
	}{
		{0, BandNone},
		{0.0001, BandLow},
		{0.20, BandLow},
		{0.2001, BandModerate},
		{0.50, BandModerate},
		{0.5001, BandHigh},
		{0.75, BandHigh},
		{0.7501, BandCritical},
		{1, BandCritical},
	}
	for _, c := range cases {
		if got := BandFor(c.score); got != c.band {
			t.Fatalf("BandFor(%v) = %s, want %s (TDI-D7 band edges of record)", c.score, got, c.band)
		}
	}
}

func TestAssessScoreFormulaOfRecord(t *testing.T) {
	// score = 2*W2/(W1+W2) * min(1, (W1+W2)/2) over the top-two side sums.
	cases := []struct {
		name      string
		w1, w2    float64
		wantScore TensionScore
		wantBand  TensionBand
	}{
		{"equal 1.0/1.0", 1.0, 1.0, 1.0, BandCritical},
		{"equal 0.5/0.5", 0.5, 0.5, 0.5, BandModerate},
		{"equal 0.2/0.2", 0.2, 0.2, 0.2, BandLow},
		{"dominant 0.9/0.1", 0.9, 0.1, 0.1, BandLow},
		{"asymmetric 0.75/0.25", 0.75, 0.25, 0.25, BandModerate},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			sig := fixtureSignal(testScope,
				fixtureContributor(SideBalanceAffirm, "digest-w1", c.w1),
				fixtureContributor(SideBalanceOppose, "digest-w2", c.w2))
			a, err := Assess(DefaultPolicy(), sig)
			if err != nil {
				t.Fatalf("assess: %v", err)
			}
			if a.Score != c.wantScore {
				t.Fatalf("score = %v, want %v", a.Score, c.wantScore)
			}
			if a.Band != c.wantBand {
				t.Fatalf("band = %s, want %s", a.Band, c.wantBand)
			}
		})
	}
}

func TestAssessSingleSideIsNotTension(t *testing.T) {
	// Agreement, however loud, is not unresolved opposing influence.
	sig := TensionSignal{
		Scope: testScope,
		Axis:  AxisRelationship,
		Contributors: []TensionContributor{
			fixtureContributor(SideBalanceAffirm, "digest-a", 1.0),
			fixtureContributor(SideBalanceAffirm, "digest-b", 1.0),
		},
	}
	a, err := Assess(DefaultPolicy(), sig)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if a.Score != 0 || a.Band != BandNone {
		t.Fatalf("single-sided scope assessed %v/%s — fewer than two distinct sides is not tension", a.Score, a.Band)
	}
}

func TestAssessContradictionBandFloor(t *testing.T) {
	// A contradiction contributor scope may never assess below MODERATE
	// (TDI-D6) — even when the raw score lands in LOW. The score itself is
	// never altered: the adjustment is band-level.
	sig := TensionSignal{
		Scope: testScope,
		Axis:  AxisRelationship,
		Contributors: []TensionContributor{
			fixtureContributor(SideContradictionLeft, "digest-l", 0.05),
			fixtureContributor(SideContradictionRight, "digest-r", 0.05),
		},
	}
	for i := range sig.Contributors {
		sig.Contributors[i].Driver = DriverContradiction
	}
	a, err := Assess(DefaultPolicy(), sig)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if a.Score != 0.05 {
		t.Fatalf("score = %v, want 0.05 — the band floor never alters the score", a.Score)
	}
	if a.Band != BandModerate {
		t.Fatalf("band = %s, want MODERATE — contradiction contributor scope carries a MODERATE band floor", a.Band)
	}
}

func TestAssessProvenanceOnlyBandCeiling(t *testing.T) {
	// A provenance-divergence-only scope may never assess above MODERATE
	// (TDI-D6) — provenance divergence informs, it never escalates.
	sig := TensionSignal{
		Scope: testScope,
		Axis:  AxisRelationship,
		Contributors: []TensionContributor{
			fixtureContributor(SidePrefixProvenance+"actor-alpha", "digest-a", 1.0),
			fixtureContributor(SidePrefixProvenance+"actor-beta", "digest-b", 1.0),
		},
	}
	for i := range sig.Contributors {
		sig.Contributors[i].Driver = DriverProvenance
	}
	a, err := Assess(DefaultPolicy(), sig)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if a.Score != 1.0 {
		t.Fatalf("score = %v, want 1.0 — the band ceiling never alters the score", a.Score)
	}
	if a.Band != BandModerate {
		t.Fatalf("band = %s, want MODERATE — provenance-only scope carries a MODERATE band ceiling", a.Band)
	}
}

func TestAssessDriverDisclosure(t *testing.T) {
	sig := TensionSignal{
		Scope: testScope,
		Axis:  AxisRelationship,
		Contributors: []TensionContributor{
			fixtureContributor(SideContradictionLeft, "digest-l", 0.9),
			fixtureContributor(SideContradictionRight, "digest-r", 0.9),
			fixtureContributor(SideBalanceAffirm, "digest-a", 0.9),
			fixtureContributor(SideBalanceOppose, "digest-o", 0.3),
			fixtureContributor(SidePrefixProvenance+"actor-alpha", "digest-pa", 0.8),
			fixtureContributor(SidePrefixProvenance+"actor-beta", "digest-pb", 0.2),
		},
	}
	// Drivers follow the sides of record per contributor.
	sig.Contributors[0].Driver = DriverContradiction
	sig.Contributors[1].Driver = DriverContradiction
	sig.Contributors[4].Driver = DriverProvenance
	sig.Contributors[5].Driver = DriverProvenance
	a, err := Assess(DefaultPolicy(), sig)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	want := []string{DriverContradiction, DriverProvenance, DriverBalance}
	if len(a.Drivers) != len(want) {
		t.Fatalf("drivers = %v, want %v", a.Drivers, want)
	}
	for i := range want {
		if a.Drivers[i] != want[i] {
			t.Fatalf("drivers = %v, want %v", a.Drivers, want)
		}
	}
}

// TIT-1 — Identity Determinism: same contributors, same digests, same
// revision → same identity, every execution.
func TestTIT1IdentityDeterminism(t *testing.T) {
	sig := fixtureSignal(testScope,
		fixtureContributor(SideBalanceAffirm, "digest-affirm", 0.9),
		fixtureContributor(SideBalanceOppose, "digest-oppose", 0.4))
	a1, err := Assess(DefaultPolicy(), sig)
	if err != nil {
		t.Fatalf("assess run 1: %v", err)
	}
	for run := 2; run <= 5; run++ {
		a2, err := Assess(DefaultPolicy(), sig)
		if err != nil {
			t.Fatalf("assess run %d: %v", run, err)
		}
		if a1.Identity != a2.Identity || a1.Score != a2.Score || a1.Band != a2.Band {
			t.Fatalf("execution %d diverged: identity %s vs %s (acceptable variance: none)", run, a1.Identity, a2.Identity)
		}
	}
	if len(a1.Identity) != 64 {
		t.Fatalf("identity %q is not a sha256 hex digest of record", a1.Identity)
	}
}

// TIT-2 — Ordering Invariance: contributor order randomly permuted → score,
// band and identity unchanged, every permutation.
func TestTIT2OrderingInvariance(t *testing.T) {
	base := []TensionContributor{
		fixtureContributor(SideBalanceAffirm, "digest-affirm", 0.9),
		fixtureContributor(SideBalanceOppose, "digest-oppose", 0.4),
		fixtureContributor(SideReversalPrior, "digest-prior", 0.92),
		fixtureContributor(SideReversalRevised, "digest-revised", 0.12),
		fixtureContributor(SidePrefixProvenance+"actor-alpha", "digest-pa", 0.8),
		fixtureContributor(SidePrefixProvenance+"actor-beta", "digest-pb", 0.55),
	}
	base[2].Driver = DriverReversal
	base[3].Driver = DriverReversal
	base[4].Driver = DriverProvenance
	base[5].Driver = DriverProvenance

	pinned, err := Assess(DefaultPolicy(), TensionSignal{Scope: testScope, Axis: AxisRelationship, Contributors: base})
	if err != nil {
		t.Fatalf("assess pinned: %v", err)
	}
	rng := rand.New(rand.NewSource(7))
	for perm := 0; perm < 100; perm++ {
		shuffled := append([]TensionContributor(nil), base...)
		rng.Shuffle(len(shuffled), func(i, j int) { shuffled[i], shuffled[j] = shuffled[j], shuffled[i] })
		a, err := Assess(DefaultPolicy(), TensionSignal{Scope: testScope, Axis: AxisRelationship, Contributors: shuffled})
		if err != nil {
			t.Fatalf("assess permutation %d: %v", perm, err)
		}
		if a.Identity != pinned.Identity || a.Score != pinned.Score || a.Band != pinned.Band {
			t.Fatalf("permutation %d diverged: identity %s vs %s (TIT-2: ordering invariance)", perm, pinned.Identity, a.Identity)
		}
	}
}

// TIT-3 — Replay Consistency: R1 replay over equivalent inputs matches with
// zero divergence, and any mutation of the witness is disclosed.
func TestTIT3ReplayConsistency(t *testing.T) {
	sig := fixtureSignal(testScope,
		fixtureContributor(SideBalanceAffirm, "digest-affirm", 0.9),
		fixtureContributor(SideBalanceOppose, "digest-oppose", 0.4))
	pinned, err := Assess(DefaultPolicy(), sig)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	report, err := Replay(DefaultPolicy(), pinned)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if !report.Match() {
		t.Fatalf("R1 replay diverged over equivalent inputs: %v (acceptable variance: none)", report.Divergences)
	}

	// Witnessed mutation: a weight change is a divergence of record, never a
	// silent reconciliation.
	tampered := pinned
	tampered.Contributors = append([]TensionContributor(nil), pinned.Contributors...)
	tampered.Contributors[0].Weight = 0.31
	report, err = Replay(DefaultPolicy(), tampered)
	if err != nil {
		t.Fatalf("replay tampered: %v", err)
	}
	if report.Match() {
		t.Fatalf("a tampered contributor weight replayed clean — divergence posture of record violated")
	}
	if len(report.Divergences) == 0 {
		t.Fatalf("tampered replay carries no disclosed divergence lines")
	}
}

func TestReplayDisclosesRevisionDrift(t *testing.T) {
	sig := fixtureSignal(testScope,
		fixtureContributor(SideBalanceAffirm, "digest-affirm", 0.9),
		fixtureContributor(SideBalanceOppose, "digest-oppose", 0.4))
	pinned, err := Assess(Policy{Revision: "tension-derivation-r0"}, sig)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	report, err := Replay(DefaultPolicy(), pinned)
	if err != nil {
		t.Fatalf("replay: %v", err)
	}
	if report.Match() {
		t.Fatalf("a derivation-revision drift replayed clean — revision participation is a contract requirement (TDI-D1)")
	}
	found := false
	for _, d := range report.Divergences {
		if strings.Contains(d, "revision divergence") {
			found = true
		}
	}
	if !found {
		t.Fatalf("revision drift not disclosed: %v", report.Divergences)
	}
}

func TestAssessContributorDeduplication(t *testing.T) {
	c := fixtureContributor(SideBalanceAffirm, "digest-affirm", 0.9)
	sig := fixtureSignal(testScope, c, fixtureContributor(SideBalanceOppose, "digest-oppose", 0.4))
	sig.Contributors = append(sig.Contributors, c)
	a, err := Assess(DefaultPolicy(), sig)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(a.Contributors) != 2 {
		t.Fatalf("assessment carries %d contributors, want 2 — the contributor set of record is a set, not a multiset", len(a.Contributors))
	}
}

func TestAssessFailClosedRefusals(t *testing.T) {
	valid := fixtureSignal(testScope,
		fixtureContributor(SideBalanceAffirm, "digest-affirm", 0.9),
		fixtureContributor(SideBalanceOppose, "digest-oppose", 0.4))

	cases := []struct {
		name   string
		mutate func(s *TensionSignal)
	}{
		{"unknown side namespace", func(s *TensionSignal) { s.Contributors[0].Side = "mood:skeptical" }},
		{"empty provenance actor", func(s *TensionSignal) { s.Contributors[0].Side = SidePrefixProvenance }},
		{"unknown driver", func(s *TensionSignal) { s.Contributors[0].Driver = "vibes" }},
		{"zero weight", func(s *TensionSignal) { s.Contributors[0].Weight = 0 }},
		{"overweight", func(s *TensionSignal) { s.Contributors[0].Weight = 1.01 }},
		{"empty digest", func(s *TensionSignal) { s.Contributors[0].Digest = "" }},
		{"empty scope", func(s *TensionSignal) { s.Scope = "" }},
		{"empty axis", func(s *TensionSignal) { s.Axis = "" }},
		{"no contributors", func(s *TensionSignal) { s.Contributors = nil }},
		{"empty revision", func(s *TensionSignal) {}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			policy := DefaultPolicy()
			sig := fixtureSignal(valid.Scope, valid.Contributors[0], valid.Contributors[1])
			c.mutate(&sig)
			if c.name == "empty revision" {
				policy.Revision = ""
			}
			if _, err := Assess(policy, sig); err == nil {
				t.Fatalf("a %s was assessed — fail-closed posture of record violated", c.name)
			}
		})
	}
}

func TestWitnessDisclosureDeterminism(t *testing.T) {
	sig := TensionSignal{
		Scope: testScope,
		Axis:  AxisRelationship,
		Contributors: []TensionContributor{
			fixtureContributor(SideContradictionLeft, "digest-left", 0.95),
			fixtureContributor(SideContradictionRight, "digest-right", 0.95),
		},
	}
	sig.Contributors[0].Driver = DriverContradiction
	sig.Contributors[1].Driver = DriverContradiction
	a, err := Assess(DefaultPolicy(), sig)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	w1, w2 := Witness(a), Witness(a)
	if w1 != w2 {
		t.Fatalf("two witness disclosures of one assessment diverge — R2 disclosure is deterministic of record")
	}
	if !strings.Contains(w1, "tension-witness revision=tension-derivation-r1") {
		t.Fatalf("witness header missing the derivation revision of record:\n%s", w1)
	}
	for _, digest := range []string{"digest-left", "digest-right"} {
		if !strings.Contains(w1, digest) {
			t.Fatalf("witness missing contributor digest %s:\n%s", digest, w1)
		}
	}
}

// The derivation revision of record is pinned by test: DefaultPolicy and the
// synaptic derivation surface (synaptic.TensionDerivationRevision) declare the
// identical revision — enforced at the synaptic test plane.
func TestDefaultPolicyRevisionOfRecord(t *testing.T) {
	if DefaultPolicy().Revision != "tension-derivation-r1" {
		t.Fatalf("default policy revision drifted: %q", DefaultPolicy().Revision)
	}
}
