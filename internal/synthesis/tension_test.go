// Understanding Tension derivation-surface tests
// (AUTHORITY-ECOS-F-17-WS-G-UNDERSTANDING-TENSION-REALISATION-01 + Addendum
// A1): the UTT-1..12 acceptance battery and the UTT-N1..N5 negative battery,
// exercised against the certified estate — the fs provider and the Registry
// Seam are consumed exactly as certified; the identities are deterministic
// canonical ULIDs (identity issuance remains out of scope, IA-01 §15). The
// fixture posture mirrors the certified reeval test corpus verbatim.
package synthesis

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	storefs "github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/tension"
	understanding "github.com/chorais/lattice/internal/understanding"
)

const registerRev = registryseam.RegisterRevision

const classAssertionRef = "FA-ASSERTION"

// ulidBase/ulidAlphabet/testULID mirror the certified test posture:
// deterministic canonical ULIDs for test identities.
const ulidBase = "01ARZ3NDEKTSV4RRFFQ69G5F"

const ulidAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

func testULID(n int) string {
	return ulidBase + string(ulidAlphabet[(n/32)%32]) + string(ulidAlphabet[n%32])
}

// fixtureUnderstanding builds a valid Understanding Artefact candidate
// (V-1..V-9 satisfied once the digest is computed) — mirrored verbatim from
// the certified reeval fixture posture.
func fixtureUnderstanding(n int) gen.Understanding {
	a := gen.Understanding{
		Id:        testULID(n),
		Namespace: understanding.NamespaceUnderstanding,
		Name:      "test-understanding",
		Version:   "1.0.0",
		UnderstandingResults: []map[string]any{
			{"result": "descriptive observation", "detail": "the demonstration content"},
		},
		UnderstandingCandidates: []map[string]any{
			{"candidate": "descriptive candidate content"},
		},
		UnderstandingSignals: []map[string]any{
			{"signal": "descriptive signal content"},
		},
		Authority: "Programme Authority (ECOS charter lineage)",
		Provenance: map[string]any{
			"producing-event":   testULID(n + 100),
			"domain":            "ECOS",
			"authority-posture": "direct authority under the Programme Authority charter lineage",
		},
		DerivedFrom: []gen.RecordReference{
			{TargetClass: understanding.ClassUnderstanding, Identifier: testULID(n + 1)},
		},
		SourceKnowledge: []gen.RecordReference{
			{TargetClass: classAssertionRef, Identifier: testULID(n + 2)},
		},
		ReplayPins: map[string]any{
			"knowledge-state":  "register-baseline-14",
			"perspective":      "programme-authority",
			"lens-chain":       []any{"governance-lens", "certification-lens"},
			"reasoning-goal":   "realise understanding capability",
			"strategy":         "specification-consumption",
			"provider":         "test-provider",
			"provider-version": "1.0.0",
			"model-version":    "1.0.0",
			"context":          "ECOS-F:8:9 demonstration",
		},
		CanonicalInputDigests: map[string]any{
			"knowledge-state": "sha256:" + strings.Repeat("aa", 32),
		},
	}
	return a
}

// withUnderstandingDigest computes and sets the canonical production digest
// (PR-6 carriage) for the candidate as assembled.
func withUnderstandingDigest(a gen.Understanding) gen.Understanding {
	digest, err := understanding.ComputeDigest(a)
	if err != nil {
		panic(err) // test fixture: the candidate is well-formed by construction
	}
	a.CanonicalProductionDigest = digest
	return a
}

// withResults varies the formed outcome of record (the divergence axis of
// record: the formed results and signals are the divergence-digest input).
func withResults(a gen.Understanding, detail string) gen.Understanding {
	a.UnderstandingResults = []map[string]any{
		{"result": "descriptive observation", "detail": detail},
	}
	return a
}

// withSignals varies the formed signals of record (a divergence scenario
// distinct from a results divergence).
func withSignals(a gen.Understanding, signal string) gen.Understanding {
	a.UnderstandingSignals = []map[string]any{
		{"signal": signal},
	}
	return a
}

// withGoal varies the declared formation scope of record (the reasoning-goal
// replay pin — the question of record).
func withGoal(a gen.Understanding, goal string) gen.Understanding {
	a.ReplayPins["reasoning-goal"] = goal
	return a
}

// withOpposition declares recorded conceptual opposition (UT-2): the marker
// is a single identifier or a sequence of identifiers.
func withOpposition(a gen.Understanding, targets ...string) gen.Understanding {
	if a.Metadata == nil {
		a.Metadata = map[string]any{}
	}
	if len(targets) == 1 {
		a.Metadata["conceptual-opposition"] = targets[0]
	} else {
		seq := make([]any, 0, len(targets))
		for _, t := range targets {
			seq = append(seq, t)
		}
		a.Metadata["conceptual-opposition"] = seq
	}
	return a
}

// admitUnderstanding admits a fixture Understanding Artefact, optionally
// carrying Supersedes lineage (the UTT-N5 supersession posture).
func admitUnderstanding(t *testing.T, upath *understanding.Path, a gen.Understanding) gen.Understanding {
	t.Helper()
	a = withUnderstandingDigest(a)
	if _, err := upath.Admit(a); err != nil {
		t.Fatalf("admit understanding fixture: %v", err)
	}
	return a
}

// newTensionFixture constructs the certified-estate fixture: an fs provider
// over a temp root (whose path is returned for estate-bytes evidence) and the
// Understanding persistence path over the same provider.
func newTensionFixture(t *testing.T) (store.Store, *understanding.Path, string) {
	t.Helper()
	root := t.TempDir()
	provider, err := storefs.Open(root)
	if err != nil {
		t.Fatalf("open fs provider: %v", err)
	}
	upath, err := understanding.New(provider, registerRev)
	if err != nil {
		t.Fatalf("new understanding path: %v", err)
	}
	return provider, upath, root
}

// estateDigest walks the estate root and digests every file's bytes — the
// estate-bytes witness used for the write-freedom evidence (UT-7..UT-10) and
// the rehydration evidence (UTT-12).
func estateDigest(t *testing.T, root string) string {
	t.Helper()
	var paths []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		paths = append(paths, path)
		return nil
	})
	if err != nil {
		t.Fatalf("walk estate: %v", err)
	}
	sort.Strings(paths)
	sum := sha256.New()
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			t.Fatalf("read estate file %s: %v", p, err)
		}
		sum.Write([]byte(p))
		sum.Write(data)
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// copyEstate copies the estate root byte-for-byte — the RH-1 current-state
// rehydration posture used for the UTT-12 cross-estate determinism evidence.
func copyEstate(t *testing.T, root string) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy estate: %v", err)
	}
	return dst
}

// assessmentKeys renders a comparable identity of an assessment set: scope,
// revision, axis, score, band, identity and the contributor tuples — the
// variance-NONE comparison surface for UTT-4/UTT-5/UTT-12.
func assessmentKeys(assessments []tension.TensionAssessment) []string {
	keys := make([]string, 0, len(assessments))
	for _, a := range assessments {
		parts := []string{a.Revision, a.Scope, a.Axis, string(a.Band)}
		parts = append(parts, floatKey(float64(a.Score)), a.Identity)
		for _, c := range a.Contributors {
			parts = append(parts, c.RecordType, c.RecordID, c.Digest, c.Side, c.Driver, floatKey(c.Weight))
		}
		keys = append(keys, strings.Join(parts, "\x00"))
	}
	sort.Strings(keys)
	return keys
}

func floatKey(f float64) string {
	return hex.EncodeToString([]byte{byte(int(f*1000) >> 16), byte(int(f*1000) >> 8), byte(int(f * 1000))})
}

// ---------------------------------------------------------------------------
// Revision participation (TDI-D1).
// ---------------------------------------------------------------------------

// TestUnderstandingDerivationRevisionPinned pins the Synthesis derivation
// revision of record to the primitive's policy revision: the two declarations
// are one revision of record, and a drift between them is a test failure,
// never a silent re-interpretation.
func TestUnderstandingDerivationRevisionPinned(t *testing.T) {
	if UnderstandingDerivationRevision != tension.DefaultPolicy().Revision {
		t.Fatalf("derivation revision drift: synthesis declares %q, the primitive policy declares %q", UnderstandingDerivationRevision, tension.DefaultPolicy().Revision)
	}
}

// ---------------------------------------------------------------------------
// Matrix enforcement lives in the plane (A-5 posture): the provider constructs
// signals; the plane refuses unknown sides and drivers.
// ---------------------------------------------------------------------------

// TestMatrixRefusesUnknownDriverAndSide proves the TDI-D6 matrix enforcement
// is plane-level: a signal carrying an undeclared driver or an undeclared side
// (including an understanding side with an empty divergence discriminator) is
// a typed refusal at assessment time — never a silent acceptance (UTT-N3 and
// the namespace negative arm).
func TestMatrixRefusesUnknownDriverAndSide(t *testing.T) {
	policy := tension.Policy{Revision: UnderstandingDerivationRevision}
	sig := tension.TensionSignal{
		Scope: "ECOS-UNDERSTANDING-SCOPE:test",
		Axis:  tension.AxisUnderstanding,
		Contributors: []tension.TensionContributor{{
			RecordType: understanding.ClassUnderstanding,
			RecordID:   testULID(1),
			Digest:     strings.Repeat("ab", 32),
			Side:       tension.SidePrefixUnderstanding + strings.Repeat("cd", 32),
			Weight:     UnderstandingDivergenceWeight,
			Driver:     "engram-resonance",
		}},
	}
	if _, err := tension.Assess(policy, sig); err == nil {
		t.Fatalf("plane accepted an undeclared driver — matrix enforcement failed")
	}
	sig.Contributors[0].Driver = tension.DriverUnderstandingDivergence
	sig.Contributors[0].Side = "digestion:unknown-family"
	if _, err := tension.Assess(policy, sig); err == nil {
		t.Fatalf("plane accepted an undeclared side — matrix enforcement failed")
	}
	sig.Contributors[0].Side = tension.SidePrefixUnderstanding
	if _, err := tension.Assess(policy, sig); err == nil {
		t.Fatalf("plane accepted an understanding side with an empty divergence discriminator")
	}
}

// ---------------------------------------------------------------------------
// Fail-closed derivation inputs.
// ---------------------------------------------------------------------------

// TestDeriveRefusesMissingReasoningGoal proves the formation-scope input of
// record is fail-closed: an understanding carrying no reasoning-goal replay
// pin has no question of record and cannot participate in divergence
// derivation — the derivation refuses in full, never silently scopes.
func TestDeriveRefusesMissingReasoningGoal(t *testing.T) {
	provider, upath, _ := newTensionFixture(t)
	a := fixtureUnderstanding(1)
	delete(a.ReplayPins, "reasoning-goal")
	admitUnderstanding(t, upath, a)
	b := withResults(fixtureUnderstanding(2), "the competing formed outcome")
	admitUnderstanding(t, upath, b)
	if _, err := DeriveUnderstandingTensionSignals(provider); err == nil {
		t.Fatalf("derivation proceeded over an understanding with no reasoning-goal pin — the formation-scope input is not fail-closed")
	} else if !strings.Contains(err.Error(), "reasoning-goal") {
		t.Fatalf("typed refusal does not name the failed input of record: %v", err)
	}
}

// ---------------------------------------------------------------------------
// UTT-1 — Understanding equivalence: equivalent formed outcomes never compete.
// ---------------------------------------------------------------------------

// TestUTT1EquivalenceProducesNoTension admits two understandings with
// identical divergence content but distinct record identities and proves no
// tension arises: the divergence digest excludes record identity, so
// equivalent formed outcomes are duplicates — certainty, never competition
// (TDI-D6 rejected inputs).
func TestUTT1EquivalenceProducesNoTension(t *testing.T) {
	provider, upath, _ := newTensionFixture(t)
	first := admitUnderstanding(t, upath, fixtureUnderstanding(1))
	second := admitUnderstanding(t, upath, fixtureUnderstanding(2))
	d1, err := DivergenceDigest(first)
	if err != nil {
		t.Fatalf("divergence digest: %v", err)
	}
	d2, err := DivergenceDigest(second)
	if err != nil {
		t.Fatalf("divergence digest: %v", err)
	}
	if d1 != d2 {
		t.Fatalf("equivalent formed outcomes carry distinct divergence digests — the divergence input surface is not identity-free")
	}
	if first.CanonicalProductionDigest == second.CanonicalProductionDigest {
		t.Fatalf("distinct records carry identical canonical production digests — record identity has collapsed")
	}
	assessments, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(assessments) != 0 {
		t.Fatalf("equivalent understandings produced %d assessments — duplicates are certainty, never opposing influence", len(assessments))
	}
}

// ---------------------------------------------------------------------------
// UTT-2 — Understanding divergence: competing formed outcomes over one
// formation scope signal, at the HIGH band of record.
// ---------------------------------------------------------------------------

// TestUTT2CompetingUnderstandingsSignal admits two understandings formed over
// the same reasoning-goal with divergent formed outcomes and proves exactly
// one formation-scope assessment stands: band HIGH, score 0.6 (two canonical
// sides at the uniform declared weight), driver understanding-divergence,
// axis understanding, two distinct divergence sides.
func TestUTT2CompetingUnderstandingsSignal(t *testing.T) {
	provider, upath, _ := newTensionFixture(t)
	admitUnderstanding(t, upath, fixtureUnderstanding(1))
	admitUnderstanding(t, upath, withResults(fixtureUnderstanding(2), "the competing formed outcome"))
	assessments, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(assessments) != 1 {
		t.Fatalf("expected exactly one formation-scope assessment, got %d", len(assessments))
	}
	a := assessments[0]
	if a.Scope != "ECOS-UNDERSTANDING-SCOPE:realise understanding capability" {
		t.Fatalf("formation scope of record mismatched: %q", a.Scope)
	}
	if a.Axis != tension.AxisUnderstanding {
		t.Fatalf("axis of record mismatched: %q", a.Axis)
	}
	if a.Band != tension.BandHigh {
		t.Fatalf("band of record: got %s, want HIGH (canonical two-way competition at the uniform weight)", a.Band)
	}
	if float64(a.Score) != 0.6 {
		t.Fatalf("score of record: got %v, want 0.6", a.Score)
	}
	if len(a.Drivers) != 1 || a.Drivers[0] != tension.DriverUnderstandingDivergence {
		t.Fatalf("drivers of record: %v", a.Drivers)
	}
	if len(a.Contributors) != 2 {
		t.Fatalf("contributor count: got %d, want 2", len(a.Contributors))
	}
	sides := map[string]bool{}
	for _, c := range a.Contributors {
		if c.RecordType != understanding.ClassUnderstanding {
			t.Fatalf("contributor record class: %q", c.RecordType)
		}
		if c.Weight != UnderstandingDivergenceWeight {
			t.Fatalf("contributor weight: got %v, want the uniform declared weight %v", c.Weight, UnderstandingDivergenceWeight)
		}
		if !strings.HasPrefix(c.Side, tension.SidePrefixUnderstanding) {
			t.Fatalf("contributor side %q is outside the understanding family", c.Side)
		}
		sides[c.Side] = true
	}
	if len(sides) != 2 {
		t.Fatalf("distinct sides: got %d, want 2", len(sides))
	}
}

// ---------------------------------------------------------------------------
// UT-G1 divergence scenarios — at least three divergence drivers of variation
// plus the volume posture, and the equivalence arm.
// ---------------------------------------------------------------------------

// TestUTG1DivergenceScenarios proves the declared divergence scenarios of
// record: (a) a results divergence, (b) a signals divergence — same results,
// different signals — and (c) the recorded-opposition posture each produce a
// standing assessment, while the equivalence arm produces none, and the
// volume posture (two records on one side, one on the other) still assesses
// HIGH with two distinct sides.
func TestUTG1DivergenceScenarios(t *testing.T) {
	// — Scenario (a): results divergence (exercised in full by UTT-2).
	// — Scenario (b): signals divergence, same results.
	provider, upath, _ := newTensionFixture(t)
	admitUnderstanding(t, upath, fixtureUnderstanding(1))
	admitUnderstanding(t, upath, withSignals(fixtureUnderstanding(2), "the divergent signal content"))
	assessments, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(assessments) != 1 || assessments[0].Band != tension.BandHigh {
		t.Fatalf("signals divergence did not signal at the HIGH band: %d assessments", len(assessments))
	}

	// — Scenario (c): recorded conceptual opposition across formation scopes.
	provider2, upath2, _ := newTensionFixture(t)
	admitUnderstanding(t, upath2, withGoal(fixtureUnderstanding(1), "the holder question of record"))
	target := admitUnderstanding(t, upath2, withGoal(withResults(fixtureUnderstanding(2), "the opposed formed outcome"), "the target question of record"))
	marker := admitUnderstanding(t, upath2, withOpposition(withGoal(withResults(fixtureUnderstanding(3), "the holder formed outcome"), "the holder question of record"), target.Id))
	// The marker-bearing record and the first record share one formation
	// scope — that scope's posture is assessed separately; the marker pair
	// is assessed on its own pair scope of record.
	assessments2, err := AssessUnderstandingTension(provider2)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	found := false
	for _, a := range assessments2 {
		want := pairScopeOf(marker.Id, target.Id)
		if a.Scope == want {
			found = true
			if a.Axis != tension.AxisUnderstanding || a.Band != tension.BandHigh {
				t.Fatalf("opposition pair posture: axis %q band %s", a.Axis, a.Band)
			}
			if len(a.Contributors) != 2 {
				t.Fatalf("opposition pair contributors: got %d, want 2", len(a.Contributors))
			}
		}
	}
	if !found {
		t.Fatalf("no assessment stands over the recorded-opposition pair scope; assessments: %v", scopesOf(assessments2))
	}

	// — Volume posture: two records on one divergence side, one on the other.
	provider3, upath3, _ := newTensionFixture(t)
	admitUnderstanding(t, upath3, fixtureUnderstanding(1))
	admitUnderstanding(t, upath3, fixtureUnderstanding(2))
	admitUnderstanding(t, upath3, withResults(fixtureUnderstanding(3), "the competing formed outcome"))
	assessments3, err := AssessUnderstandingTension(provider3)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(assessments3) != 1 {
		t.Fatalf("volume posture: got %d assessments, want 1", len(assessments3))
	}
	if assessments3[0].Band != tension.BandHigh {
		t.Fatalf("volume posture band: got %s, want HIGH", assessments3[0].Band)
	}
	if len(assessments3[0].Contributors) != 3 {
		t.Fatalf("volume posture contributors: got %d, want 3", len(assessments3[0].Contributors))
	}

	// — Equivalence arm: duplicates at volume never signal.
	provider4, upath4, _ := newTensionFixture(t)
	admitUnderstanding(t, upath4, fixtureUnderstanding(1))
	admitUnderstanding(t, upath4, fixtureUnderstanding(2))
	assessments4, err := AssessUnderstandingTension(provider4)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(assessments4) != 0 {
		t.Fatalf("equivalence arm signalled: %v", scopesOf(assessments4))
	}
}

// pairScopeOf builds the recorded-opposition pair scope of record: the
// understanding class prefixes both sides, so the scope is class-qualified
// across the whole arrow, not just its first side.
func pairScopeOf(a, b string) string {
	arrowed := sortPair(a, b)
	first, second, _ := strings.Cut(arrowed, "->")
	return understanding.ClassUnderstanding + ":" + first + "->" + understanding.ClassUnderstanding + ":" + second
}

func sortPair(a, b string) string {
	if b < a {
		return b + "->" + a
	}
	return a + "->" + b
}

func scopesOf(assessments []tension.TensionAssessment) []string {
	out := make([]string, 0, len(assessments))
	for _, a := range assessments {
		out = append(out, a.Scope)
	}
	return out
}

// ---------------------------------------------------------------------------
// UTT-3/UTT-4/UTT-5 — replay consistency and variance NONE.
// ---------------------------------------------------------------------------

// TestUTT4ReplayConsistencyVarianceNone derives the assessment set twice and
// proves byte-equivalence of record, then replays every assessment through
// the primitive's R1 Deterministic Recompute repeatedly: identity, score and
// band match with variance NONE (UTT-3/UTT-4/UTT-5).
func TestUTT4ReplayConsistencyVarianceNone(t *testing.T) {
	provider, upath, _ := newTensionFixture(t)
	admitUnderstanding(t, upath, withGoal(fixtureUnderstanding(1), "the holder question of record"))
	target := admitUnderstanding(t, upath, withGoal(withResults(fixtureUnderstanding(2), "the opposed formed outcome"), "the target question of record"))
	admitUnderstanding(t, upath, withOpposition(withGoal(fixtureUnderstanding(3), "realise understanding capability"), target.Id))
	admitUnderstanding(t, upath, withResults(fixtureUnderstanding(4), "the competing formed outcome"))

	first, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(first) < 2 {
		t.Fatalf("fixture must produce at least a formation-scope and an opposition assessment; got %d", len(first))
	}
	second, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess again: %v", err)
	}
	if !reflect.DeepEqual(assessmentKeys(first), assessmentKeys(second)) {
		t.Fatalf("repeated derivation diverged — the derivation is not a pure function of the estate bytes")
	}
	policy := tension.Policy{Revision: UnderstandingDerivationRevision}
	for _, a := range first {
		for i := 0; i < 3; i++ {
			report, err := tension.Replay(policy, a)
			if err != nil {
				t.Fatalf("replay of scope %q: %v", a.Scope, err)
			}
			if !report.Match() {
				t.Fatalf("replay of scope %q diverged: %v", a.Scope, report.Divergences)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// UTT-6 — visibility integrity; UTT-7..UTT-10 — advisory integrity.
// ---------------------------------------------------------------------------

// TestUTT7AdvisoryIntegrity proves the advisory-integrity posture of record
// with runtime evidence: (a) visibility — divergent understandings are
// surfaced at a non-NONE band; (b) estate write-freedom — the estate bytes
// are identical before and after derivation (UTT-7/UTT-8: no corpus or
// selection state is touched); (c) derivation purity — repeated derivation
// is identical (no wall clock, no randomness, no environment dependence);
// (d) the structural argument — the derivation consumes a store.Store and
// returns assessments; no formation, governance or conditioning input or
// output exists on its surface, so decision influence is structurally
// impossible, not merely unexercised (UT-3).
func TestUTT7AdvisoryIntegrity(t *testing.T) {
	provider, upath, root := newTensionFixture(t)
	admitUnderstanding(t, upath, fixtureUnderstanding(1))
	admitUnderstanding(t, upath, withResults(fixtureUnderstanding(2), "the competing formed outcome"))

	before := estateDigest(t, root)
	first, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(first) != 1 || first[0].Band == tension.BandNone {
		t.Fatalf("visibility integrity: divergent understandings must surface at a non-NONE band")
	}
	second, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess again: %v", err)
	}
	after := estateDigest(t, root)
	if before != after {
		t.Fatalf("estate bytes changed under derivation — the advisory surface wrote to the estate")
	}
	if !reflect.DeepEqual(assessmentKeys(first), assessmentKeys(second)) {
		t.Fatalf("derivation is not pure — repeated derivation diverged")
	}
}

// ---------------------------------------------------------------------------
// UTT-11 — lineage preservation; UTT-N2 — no fabricated lineage.
// ---------------------------------------------------------------------------

// TestUTT11LineagePreservation proves lineage is preserved and explanatory
// only: competing understandings carry their Derived From references intact
// after derivation; the derivation succeeds over declared lineage references
// that do not resolve in the estate (structural references of record), and
// the assessment drivers of record never include a lineage driver — lineage
// contributes to explanation and disclosure, never to derivation (UT-6;
// UTT-N2: disclosure is partial and never fabricated).
func TestUTT11LineagePreservation(t *testing.T) {
	provider, upath, _ := newTensionFixture(t)
	// Fixtures 1 and 3 carry declared Derived From references to ULIDs 2 and
	// 4, which are deliberately not admitted — the declared lineage of record
	// is structural and unresolved in this scenario.
	admitUnderstanding(t, upath, fixtureUnderstanding(1))
	admitUnderstanding(t, upath, withResults(fixtureUnderstanding(3), "the competing formed outcome"))
	assessments, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(assessments) != 1 {
		t.Fatalf("expected the formation-scope assessment, got %d", len(assessments))
	}
	a := assessments[0]
	for _, d := range a.Drivers {
		if d != tension.DriverUnderstandingDivergence {
			t.Fatalf("unexpected driver of record %q — lineage is never a derivation driver", d)
		}
	}
	for _, c := range a.Contributors {
		rec, err := upath.Retrieve(c.RecordID)
		if err != nil {
			t.Fatalf("retrieve contributing understanding: %v", err)
		}
		if len(rec.DerivedFrom) == 0 {
			t.Fatalf("contributing understanding %s lost its declared lineage", c.RecordID)
		}
		// The declared references are structural records of record: the
		// derivation succeeds over them without requiring resolution, and the
		// derivation discloses them verbatim rather than fabricating resolved
		// ancestors (UTT-N2).
		for _, ref := range rec.DerivedFrom {
			exists, err := upath.Exists(ref.Identifier)
			if err != nil {
				t.Fatalf("exists: %v", err)
			}
			if exists {
				t.Fatalf("fixture invariant broken: lineage target %s resolves; the scenario requires a declared, unresolved reference", ref.Identifier)
			}
		}
	}
}

// ---------------------------------------------------------------------------
// UTT-12 — Iceberg compatibility: recreatable across rehydrated estates.
// ---------------------------------------------------------------------------

// TestUTT12IcebergCompatibility proves the derivation is compatible with the
// accepted rehydration and replay obligations: the assessment set derived
// over the estate of record is identical to the assessment set derived over a
// byte-for-byte rehydrated copy (RH-1 current-state rehydration posture), and
// every assessment replays with variance NONE (RP obligations; R1
// Deterministic Recompute). The derivation consumes nothing but the estate
// bytes, so rehydration is sufficient for full recreation.
func TestUTT12IcebergCompatibility(t *testing.T) {
	provider, upath, root := newTensionFixture(t)
	holder := admitUnderstanding(t, upath, withGoal(fixtureUnderstanding(1), "the holder question of record"))
	target := admitUnderstanding(t, upath, withGoal(withResults(fixtureUnderstanding(2), "the opposed formed outcome"), "the target question of record"))
	admitUnderstanding(t, upath, withOpposition(withGoal(fixtureUnderstanding(3), "realise understanding capability"), target.Id))
	admitUnderstanding(t, upath, withResults(fixtureUnderstanding(4), "the competing formed outcome"))
	_ = holder

	original, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	if len(original) < 2 {
		t.Fatalf("fixture must produce at least two assessments; got %d", len(original))
	}
	rehydrated, err := storefs.Open(copyEstate(t, root))
	if err != nil {
		t.Fatalf("open rehydrated estate: %v", err)
	}
	again, err := AssessUnderstandingTension(rehydrated)
	if err != nil {
		t.Fatalf("assess over rehydrated estate: %v", err)
	}
	if !reflect.DeepEqual(assessmentKeys(original), assessmentKeys(again)) {
		t.Fatalf("rehydrated estate produced a divergent assessment set — the derivation is not recreatable from the estate bytes")
	}
	policy := tension.Policy{Revision: UnderstandingDerivationRevision}
	for _, a := range again {
		report, err := tension.Replay(policy, a)
		if err != nil {
			t.Fatalf("replay of scope %q: %v", a.Scope, err)
		}
		if !report.Match() {
			t.Fatalf("replay of scope %q diverged: %v", a.Scope, report.Divergences)
		}
	}
}

// ---------------------------------------------------------------------------
// Negative battery.
// ---------------------------------------------------------------------------

// TestUTTN1CorruptReplayMetadata corrupts a stored record's canonical
// production digest and proves the derivation refuses in full: derivation
// proceeds only over verified replay metadata of record; corrupt metadata is
// a typed failure, never a derivation over unverified state (UTT-N1).
func TestUTTN1CorruptReplayMetadata(t *testing.T) {
	provider, upath, root := newTensionFixture(t)
	admitUnderstanding(t, upath, fixtureUnderstanding(1))
	admitUnderstanding(t, upath, withResults(fixtureUnderstanding(2), "the competing formed outcome"))
	corruptDigestField(t, root, testULID(1))
	if _, err := DeriveUnderstandingTensionSignals(provider); err == nil {
		t.Fatalf("derivation proceeded over a record whose carried digest does not verify — replay metadata is not fail-closed")
	} else if !strings.Contains(err.Error(), "digest") {
		t.Fatalf("typed refusal does not name the digest verification of record: %v", err)
	}
}

// corruptDigestField rewrites the Canonical Production Digest field of the
// stored record document in the estate — the persisted bytes of record are
// the corruption surface (the estate is the durable state).
func corruptDigestField(t *testing.T, root, id string) {
	t.Helper()
	corrupted := false
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !strings.Contains(string(data), "Id: "+id) || !strings.Contains(string(data), "Canonical Production Digest:") {
			return nil
		}
		idx := strings.Index(string(data), "Canonical Production Digest: ")
		if idx < 0 {
			return nil
		}
		digestStart := idx + len("Canonical Production Digest: ")
		digest := string(data[digestStart : digestStart+64])
		if len(digest) != 64 {
			return nil
		}
		flipped := "ff" + digest[2:]
		if flipped == digest {
			flipped = "ee" + digest[2:]
		}
		patched := append([]byte{}, data[:digestStart]...)
		patched = append(patched, []byte(flipped+string(data[digestStart+64:]))...)
		if err := os.WriteFile(path, patched, 0o644); err != nil {
			return err
		}
		corrupted = true
		return nil
	})
	if err != nil {
		t.Fatalf("corrupt digest field: %v", err)
	}
	if !corrupted {
		t.Fatalf("no stored record document found for %s — the corruption surface was not exercised", id)
	}
}

// TestUTTN4MutualOppositionDeduplicates admits a mutual recorded-opposition
// pair (A declares B, B declares A) over disjoint formation scopes and proves
// exactly one assessment stands over the single unordered pair scope — the
// declarations dedupe by scope, no traversal occurs, and both sides stand
// once (UTT-N4).
func TestUTTN4MutualOppositionDeduplicates(t *testing.T) {
	provider, upath, _ := newTensionFixture(t)
	// Deterministic identities let the declarations be written before their
	// targets are admitted: each record declares opposition against the
	// other — a genuinely mutual recorded-opposition pair.
	second := admitUnderstanding(t, upath, withOpposition(withGoal(withResults(fixtureUnderstanding(2), "the opposed formed outcome"), "the second question of record"), testULID(1)))
	first := admitUnderstanding(t, upath, withOpposition(withGoal(fixtureUnderstanding(1), "the first question of record"), testULID(2)))
	assessments, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	want := pairScopeOf(first.Id, second.Id)
	count := 0
	for _, a := range assessments {
		if a.Scope == want {
			count++
			if len(a.Contributors) != 2 {
				t.Fatalf("mutual pair contributors: got %d, want 2 — each side stands once", len(a.Contributors))
			}
		}
	}
	if count != 1 {
		t.Fatalf("mutual declarations produced %d assessments over the pair scope — declarations dedupe by scope, never traverse", count)
	}
}

// TestUTTN5SupersededChainExcluded admits a competing pair and then a
// superseding understanding, and proves the accepted current-truth posture:
// the superseded understanding stands in no derivation (supersession is the
// resolution of record), the formation scope that held only it and its peer
// signals nothing once the peer alone stands, an opposition declaration
// against the superseded target produces no contributors, and the superseded
// record itself remains in the estate — supersession closes, nothing is
// deleted (IPD-PD-10: historical truth is preserved forever and disclosed;
// current truth alone is served).
func TestUTTN5SupersededChainExcluded(t *testing.T) {
	provider, upath, _ := newTensionFixture(t)
	admitUnderstanding(t, upath, fixtureUnderstanding(1))
	challenger := admitUnderstanding(t, upath, withResults(fixtureUnderstanding(2), "the competing formed outcome"))
	before, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess before supersession: %v", err)
	}
	if len(before) != 1 {
		t.Fatalf("fixture invariant: the competing pair must signal before supersession; got %d", len(before))
	}
	// — The superseding understanding resolves the competition: it carries a
	// distinct formed outcome over the same formation scope, so the scope's
	// standing posture is singular afterwards.
	successor := withResults(fixtureUnderstanding(3), "the resolving formed outcome")
	successor.Supersedes = []gen.RecordReference{{TargetClass: understanding.ClassUnderstanding, Identifier: challenger.Id}}
	admitUnderstanding(t, upath, successor)
	after, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess after supersession: %v", err)
	}
	for _, a := range after {
		if strings.Contains(a.Scope, challenger.Id) {
			t.Fatalf("superseded understanding participates in an assessment: %q", a.Scope)
		}
	}
	// The standing peer's scope still carries the successor's divergence —
	// current truth is served.
	found := false
	for _, a := range after {
		if a.Scope == before[0].Scope {
			found = true
			for _, c := range a.Contributors {
				if c.RecordID == challenger.Id {
					t.Fatalf("superseded challenger contributed after supersession")
				}
			}
		}
	}
	if !found {
		t.Fatalf("the standing formation scope vanished after supersession — current truth was not served")
	}
	// — An opposition declaration against the superseded target produces no
	// contributors: a superseded target does not stand.
	provider2, upath2, _ := newTensionFixture(t)
	target := admitUnderstanding(t, upath2, withGoal(fixtureUnderstanding(1), "the target question of record"))
	superseding := withResults(fixtureUnderstanding(2), "the resolving formed outcome")
	superseding.Supersedes = []gen.RecordReference{{TargetClass: understanding.ClassUnderstanding, Identifier: target.Id}}
	admitUnderstanding(t, upath2, superseding)
	declare := admitUnderstanding(t, upath2, withOpposition(withGoal(fixtureUnderstanding(3), "the declarer question of record"), target.Id))
	assessments, err := AssessUnderstandingTension(provider2)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	pairScope := pairScopeOf(declare.Id, target.Id)
	for _, a := range assessments {
		if a.Scope == pairScope {
			t.Fatalf("an opposition pair against a superseded target assessed — a superseded target does not stand")
		}
	}
	// — Retirement deletes nothing: the superseded record remains in the
	// estate and remains retrievable.
	exists, err := upath.Exists(target.Id)
	if err != nil {
		t.Fatalf("exists: %v", err)
	}
	if !exists {
		t.Fatalf("the superseded record vanished from the estate — supersession closed, it did not delete")
	}
}

// TestUTTN3UnknownDriverRefused is the provider-arm companion to the plane
// matrix test: the derivation surface of record emits only the
// understanding-divergence driver — there is no code path that constructs a
// contributor under any other driver, so the unknown-driver refusal is
// structurally guaranteed and additionally proven at the plane (see
// TestMatrixRefusesUnknownDriverAndSide).
func TestUTTN3UnknownDriverRefused(t *testing.T) {
	provider, upath, _ := newTensionFixture(t)
	admitUnderstanding(t, upath, fixtureUnderstanding(1))
	admitUnderstanding(t, upath, withResults(fixtureUnderstanding(2), "the competing formed outcome"))
	signals, err := DeriveUnderstandingTensionSignals(provider)
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	for _, sig := range signals {
		for _, c := range sig.Contributors {
			if c.Driver != tension.DriverUnderstandingDivergence {
				t.Fatalf("derivation emitted driver %q — the understanding surface emits only the understanding-divergence driver of record", c.Driver)
			}
		}
	}
}

// TestOppositionMarkerFailClosed proves the declared opposition input is
// fail-closed: a malformed marker (an empty target, a non-string element, an
// undeclared marker type) is a typed refusal — never a silently dropped
// declaration; and an empty marker sequence declares nothing.
func TestOppositionMarkerFailClosed(t *testing.T) {
	a := fixtureUnderstanding(1)
	a.Metadata = map[string]any{"conceptual-opposition": ""}
	if _, err := oppositionTargets(a); err == nil {
		t.Fatalf("empty opposition target accepted")
	}
	a.Metadata = map[string]any{"conceptual-opposition": []any{"target-id", 7}}
	if _, err := oppositionTargets(a); err == nil {
		t.Fatalf("non-string opposition element accepted")
	}
	a.Metadata = map[string]any{"conceptual-opposition": 7}
	if _, err := oppositionTargets(a); err == nil {
		t.Fatalf("undeclared opposition marker type accepted")
	}
	a.Metadata = map[string]any{"conceptual-opposition": []any{}}
	targets, err := oppositionTargets(a)
	if err != nil || len(targets) != 0 {
		t.Fatalf("an empty marker sequence declares nothing; got %v, %v", targets, err)
	}
}

// TestOppositionRefusesDanglingTarget proves the declared opposition target
// of record must resolve in the estate: a declaration against a record that
// does not exist is a typed refusal, never a phantom pair (fail-closed
// posture mirroring the contradiction pair of record).
func TestOppositionRefusesDanglingTarget(t *testing.T) {
	provider, upath, _ := newTensionFixture(t)
	admitUnderstanding(t, upath, withOpposition(withGoal(fixtureUnderstanding(1), "the declarer question of record"), testULID(999)))
	if _, err := DeriveUnderstandingTensionSignals(provider); err == nil {
		t.Fatalf("derivation accepted a phantom opposition target")
	} else if !strings.Contains(err.Error(), "does not resolve") {
		t.Fatalf("typed refusal does not name the unresolvable target: %v", err)
	}
}

// TestEqualDivergenceOppositionProducesNoContributors proves the
// divergence-of-record governance of opposition: a declaration of opposition
// between two formed outcomes carrying equal divergence digests produces no
// contributors and no assessment — divergence of record governs, never the
// declaration alone (the negative arm of the opposition pass).
func TestEqualDivergenceOppositionProducesNoContributors(t *testing.T) {
	provider, upath, _ := newTensionFixture(t)
	first := admitUnderstanding(t, upath, withGoal(fixtureUnderstanding(1), "the first question of record"))
	second := admitUnderstanding(t, upath, withOpposition(withGoal(fixtureUnderstanding(2), "the second question of record"), first.Id))
	assessments, err := AssessUnderstandingTension(provider)
	if err != nil {
		t.Fatalf("assess: %v", err)
	}
	pairScope := pairScopeOf(first.Id, second.Id)
	for _, a := range assessments {
		if a.Scope == pairScope {
			t.Fatalf("opposition between equal divergence digests assessed — divergence of record governs")
		}
	}
}
