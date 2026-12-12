// synthesis_test.go — the Synthesis Service CLI surface tests
// (AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-03).
//
// Two guarantees are exercised here:
//
//  1. Parity (RG-1): the Synthesis Service chain reproduces the understand
//     command of record byte-for-byte — synthes.Formulate over the same
//     declared inputs, with the same lineage attribution
//     ("lattice-understand"), derives the identical ProviderExecution digest
//     as runUnderstandingCore. The Synthesis Service introduces no new
//     understanding semantics.
//  2. Surface posture: usage/refusal discipline (unknown subcommands; the
//     DO-NOT-CREATE surfaces; the future-surface-candidate refusals) and the
//     realised run surface — service identity, disclosed absences, the
//     RS-11..RS-15 estate condition, the governance handoff, the replay
//     report with zero divergence and the zero-estate-write statement.
package main

import (
	"fmt"
	"os"
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/synaptic"
	"github.com/chorais/lattice/internal/synthesis"
	understanding "github.com/chorais/lattice/internal/understanding"
)

const synFixtures = "../../tests/fixtures/generated"

func synReadFixture(t *testing.T, file string) []byte {
	t.Helper()
	doc, err := os.ReadFile(synFixtures + "/" + file)
	if err != nil {
		t.Fatalf("read fixture %s: %v", file, err)
	}
	return doc
}

func synPersist(t *testing.T, st *fs.Provider, doc []byte) {
	t.Helper()
	if _, err := st.Persist(doc); err != nil {
		t.Fatalf("persist fixture: %v", err)
	}
}

// seedSynthesisEstate seeds the canonical CLI test estate: an executable
// perspective (governance-act posture, Lifecycle: Active), one lens with a
// declared conditioning vocabulary, the Bob/Alice assertion pair and the
// relationship between them — the same fixture-craft pattern the
// internal/synthesis tests and the accepted PFR battery use.
func seedSynthesisEstate(t *testing.T, bobStatement string) *fs.Provider {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	persp := strings.Replace(string(synReadFixture(t, "fa-perspective-positive-full.yaml")), "  Lifecycle: Draft", "  Lifecycle: Active", 1)
	synPersist(t, st, []byte(persp))
	lens := strings.Replace(string(synReadFixture(t, "fa-lens-positive-full.yaml")),
		"  Vocabulary: []",
		"  Vocabulary:\n"+
			"    - target_class: FA-LENS-VOCABULARY\n"+
			"      identifier: preservation\n"+
			"    - target_class: FA-LENS-VOCABULARY\n"+
			"      identifier: continuity", 1)
	synPersist(t, st, []byte(lens))
	asrt := func(id, statement string) []byte {
		out := strings.Replace(string(synReadFixture(t, "assertion-positive-full.yaml")), "Id: asrt-positive-001", "Id: "+id, 1)
		out = strings.Replace(out,
			"Statement: The Lattice filesystem provider persists assertions under the Canonical Contract Register envelope.",
			"Statement: "+statement, 1)
		out = strings.Replace(out,
			"  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
			"  Supersedes: []", 1)
		return []byte(out)
	}
	synPersist(t, st, asrt("asrt-bob-001", bobStatement))
	synPersist(t, st, asrt("asrt-alice-001", "Alice owns a Blue car."))
	rel := string(synReadFixture(t, "fa-relationship-positive-full.yaml"))
	rel = strings.Replace(rel, "Id: fa-relationship-001", "Id: fa-relationship-901", 1)
	rel = strings.Replace(rel, "  Type: type", "  Type: Supports", 1)
	rel = strings.Replace(rel, "  Relationship Acceptance State: Proposed", "  Relationship Acceptance State: Accepted", 1)
	rel = strings.Replace(rel,
		"  Participants:\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-000\n    - target_class: FA-ASSERTION\n      identifier: fa-assertion-001",
		"  Participants:\n    - target_class: FA-ASSERTION\n      identifier: asrt-bob-001\n    - target_class: FA-ASSERTION\n      identifier: asrt-alice-001", 1)
	synPersist(t, st, []byte(rel))
	return st
}

// TestSynthesisParityWithUnderstandCore (RG-1): the Synthesis Service chain
// and the understand command of record derive the identical ProviderExecution
// over identical declared inputs and identical lineage attribution — the
// service introduces no new understanding semantics.
func TestSynthesisParityWithUnderstandCore(t *testing.T) {
	st := seedSynthesisEstate(t, "Bob's favourite colour is Blue.")
	question := "What does the estate assert about Bob and Alice?"
	corpus := []gen.RecordReference{
		{TargetClass: "FA-ASSERTION", Identifier: "asrt-bob-001"},
		{TargetClass: "FA-ASSERTION", Identifier: "asrt-alice-001"},
	}
	basis := []string{"0.9", "0.8"}

	xCore, err := runUnderstandingCore(st, "fa-perspective-001", nil, question, corpus, basis, nil, nil, nil, "", "", nil)
	if err != nil {
		t.Fatalf("runUnderstandingCore: %v", err)
	}
	xSyn, err := synthesis.Formulate(st, synthesis.Inputs{
		PerspectiveID:   "fa-perspective-001",
		Question:        question,
		Corpus:          corpus,
		ConfidenceBasis: basis,
		RequestedBy:     "lattice-understand",
		ExecutedBy:      "lattice-understand",
	})
	if err != nil {
		t.Fatalf("synthesis.Formulate: %v", err)
	}
	// RG-1 parity now extends to the IMPLEMENTATION-04 dereference carriage:
	// both surfaces dereference the identical declared corpus identically —
	// identical manifests, identical request-identity digests.
	if xCore.Deref == nil || xSyn.Deref == nil {
		t.Fatalf("RG-1 dereference parity: both surfaces must dereference the non-empty declared corpus (no silent identity-only fallback)")
	}
	if xCore.Deref.Digest != xSyn.Deref.Digest || xCore.ReqDigest != xSyn.RequestDigest {
		t.Fatalf("RG-1 dereference parity divergence: manifest digests or request-identity digests differ between the surfaces")
	}
	if xCore.X.Digest != xSyn.X.Digest {
		t.Fatalf("parity divergence (RG-1): runUnderstandingCore digest %s, synthesis.Formulate digest %s — the Synthesis Service must introduce no new understanding semantics", xCore.X.Digest, xSyn.X.Digest)
	}
	if xCore.X.Result.Digest != xSyn.X.Result.Digest || xCore.X.GoalDigest != xSyn.X.GoalDigest ||
		xCore.X.StrategyDigest != xSyn.X.StrategyDigest || xCore.X.WorkingSetDigest != xSyn.X.WorkingSetDigest {
		t.Fatalf("lineage divergence (RG-1): the downstream digests must match the core chain byte-for-byte")
	}
}

// TestSynthesisSurfaceUsageAndRefusals: the usage discipline and the ratified
// surface determinations — unknown subcommands refuse typed; the DO-NOT-CREATE
// surfaces (synthesise, condition) refuse with the ratified determination;
// the future surface candidates (compare, explain, refresh) refuse with the
// definition-act pointer; missing required flags refuse with usage.
func TestSynthesisSurfaceUsageAndRefusals(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		want    int
		wantMsg string
	}{
		{"bare synthesis", []string{"synthesis"}, 2, "LATTICE: FAIL (usage)"},
		{"unknown subcommand", []string{"synthesis", "form"}, 2, "unknown synthesis subcommand"},
		{"do-not-create synthesise", []string{"synthesis", "synthesise"}, 2, "DO-NOT-CREATE surface"},
		{"do-not-create condition", []string{"synthesis", "condition"}, 2, "DO-NOT-CREATE surface"},
		{"future compare", []string{"synthesis", "compare"}, 2, "future surface candidate requiring a definition act"},
		{"future explain", []string{"synthesis", "explain"}, 2, "future surface candidate requiring a definition act"},
		{"future refresh", []string{"synthesis", "refresh"}, 2, "future surface candidate requiring a definition act"},
		{"run without required flags", []string{"synthesis", "run", "-location", "/tmp/nowhere"}, 2, "synthesis run requires -location, -perspective, -question, -evidence and -confidence"},
	}
	for _, tc := range cases {
		code, _, stderr := runCapture(t, tc.args...)
		if code != tc.want {
			t.Fatalf("%s: exit code %d, want %d (stderr: %q)", tc.name, code, tc.want, stderr)
		}
		if !strings.Contains(stderr, tc.wantMsg) {
			t.Fatalf("%s: expected refusal %q in %q", tc.name, tc.wantMsg, stderr)
		}
	}
}

// TestSynthesisRunRealised: the realised run surface over the seeded estate —
// service identity, the full estate condition, disclosed absences, the
// governance handoff, the replay report with zero divergence and the
// zero-estate-write statement.
func TestSynthesisRunRealised(t *testing.T) {
	st := seedSynthesisEstate(t, "Bob's favourite colour is Blue.")
	loc := st.Root()
	if loc == "" {
		t.Fatalf("filesystem provider location unavailable")
	}
	args := []string{"synthesis", "run",
		"-location", loc,
		"-perspective", "fa-perspective-001",
		"-question", "What does the estate assert about Bob and Alice?",
		"-evidence", "asrt-bob-001,asrt-alice-001",
		"-confidence", "0.9,0.8"}
	code, stdout, stderr := runCapture(t, args...)
	if code != 0 {
		t.Fatalf("synthesis run exit %d (stderr: %q)", code, stderr)
	}
	for _, want := range []string{
		"SYNTHESIS: OK",
		"stewardship service: Synthesis",
		"service realisation: AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-03",
		"realised chain: RS-3..RS-15 understanding stewardship chain",
		"understanding event: fa-understanding-event-syn-",
		"driving perspective: FA-PERSPECTIVE/fa-perspective-001",
		"lens chain: empty (disclosed empty-chain posture",
		"input knowledge: FA-ASSERTION/asrt-bob-001",
		"input knowledge: FA-ASSERTION/asrt-alice-001",
		"signal carriage: empty (disclosed absence",
		"reviewed-by/approved-by NOT carried",
		"completion: not completed (constructed, never completed",
		"proposal estate digest: ",
		"candidate estate digest: ",
		"engram candidate digest: ",
		"engram candidate governance boundary: ",
		"governance handoff digest: ",
		"derived assertion candidate [0]",
		"lineage: understanding event fa-understanding-event-syn-",
		"evidence [0]: FA-ASSERTION/asrt-bob-001",
		"replay: complete — zero divergence (TD-SYN-7)",
		"estate writes: none",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("synthesis run output missing %q\n--- stdout ---\n%s", want, stdout)
		}
	}
}

// TestSynthesisRunConditioned: the declared lens chain conditions the
// formation — the lens conditioning digest is disclosed, the lens chain
// carriage is carried and the conditioning absence of the unconditioned run
// is disclosed (Fixture D posture at the surface).
func TestSynthesisRunConditioned(t *testing.T) {
	st := seedSynthesisEstate(t, "Bob's favourite colour is Blue.")
	loc := st.Root()
	if loc == "" {
		t.Fatalf("filesystem provider location unavailable")
	}
	args := []string{"synthesis", "run",
		"-location", loc,
		"-perspective", "fa-perspective-001",
		"-question", "What does the estate assert about Bob and Alice?",
		"-evidence", "asrt-bob-001,asrt-alice-001",
		"-confidence", "0.9,0.8",
		"-lenses", "fa-lens-001"}
	code, stdout, stderr := runCapture(t, args...)
	if code != 0 {
		t.Fatalf("synthesis run exit %d (stderr: %q)", code, stderr)
	}
	for _, want := range []string{
		"SYNTHESIS: OK",
		"lens conditioning digest: ",
		"lens chain entry: ",
		"conditioning: lens ",
		"replay: complete — zero divergence (TD-SYN-7)",
	} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("conditioned synthesis run output missing %q\n--- stdout ---\n%s", want, stdout)
		}
	}

	// The unconditioned run over the same estate discloses the absent
	// conditioning — the divergence between the two runs is explainable from
	// the outputs alone (AC-SYN-34 posture).
	argsA := []string{"synthesis", "run",
		"-location", loc,
		"-perspective", "fa-perspective-001",
		"-question", "What does the estate assert about Bob and Alice?",
		"-evidence", "asrt-bob-001,asrt-alice-001",
		"-confidence", "0.9,0.8"}
	codeA, stdoutA, stderrA := runCapture(t, argsA...)
	if codeA != 0 {
		t.Fatalf("unconditioned synthesis run exit %d (stderr: %q)", codeA, stderrA)
	}
	if !strings.Contains(stdoutA, "lens conditioning digest: absent (disclosed absence") {
		t.Fatalf("unconditioned run must disclose the absent lens conditioning:\n%s", stdoutA)
	}
	condDigest := synLineValue(stdout, "lens conditioning digest: ")
	uncondDigest := synLineValue(stdoutA, "lens conditioning digest: ")
	if condDigest == "" || !strings.HasPrefix(uncondDigest, "absent (disclosed absence") {
		t.Fatalf("conditioning disclosure divergence unexpected: %q vs %q", condDigest, uncondDigest)
	}
	// The divergence itself: the conditioning mutation changes the validated
	// understanding — the result digests of the two runs differ (AC-SYN-34).
	condResult := synLineValue(stdout, "result digest: ")
	uncondResult := synLineValue(stdoutA, "result digest: ")
	if condResult == "" || uncondResult == "" || condResult == uncondResult {
		t.Fatalf("conditioning mutation must produce divergent understanding (AC-SYN-34): %q vs %q", condResult, uncondResult)
	}
}

// synLineValue extracts the value after the first "key: " occurrence.
func synLineValue(out, key string) string {
	i := strings.Index(out, key)
	if i < 0 {
		return ""
	}
	rest := out[i+len(key):]
	if j := strings.IndexByte(rest, '\n'); j >= 0 {
		rest = rest[:j]
	}
	return strings.TrimSpace(rest)
}

// TestSynthesisRunDeterministic (Fixture A at the surface): two identical
// declared invocations over the same estate produce byte-identical stdout —
// every identity at the surface is a deterministic function of the lineage.
func TestSynthesisRunDeterministic(t *testing.T) {
	st := seedSynthesisEstate(t, "Bob's favourite colour is Blue.")
	loc := st.Root()
	if loc == "" {
		t.Fatalf("filesystem provider location unavailable")
	}
	args := []string{"synthesis", "run",
		"-location", loc,
		"-perspective", "fa-perspective-001",
		"-question", "What does the estate assert about Bob and Alice?",
		"-evidence", "asrt-bob-001,asrt-alice-001",
		"-confidence", "0.9,0.8"}
	code1, out1, err1 := runCapture(t, args...)
	code2, out2, err2 := runCapture(t, args...)
	if code1 != 0 || code2 != 0 {
		t.Fatalf("synthesis run exits %d/%d (stderr %q / %q)", code1, code2, err1, err2)
	}
	if out1 != out2 {
		t.Fatalf("identical declared invocations produced divergent output (Fixture A, AC-SYN-14):\n--- run A ---\n%s\n--- run B ---\n%s", out1, out2)
	}
	fmt.Fprint(os.Stderr, "")
}

// TestTIT15AdvisoryContextDisclosure (TI-5A TIT-15; plus the CLI face of
// TIT-16): over an estate raised to the competing-claims posture through the
// certified admission path, `synthesis run -tension` discloses the derived
// relationship tension as advisory context — scope, assessment band, drivers
// and the informational-only advisory status — and nothing else changes: the
// default run and the tension run are byte-identical once the disclosure
// block is removed (TIT-16 corpus invariance at the surface).
func TestTIT15AdvisoryContextDisclosure(t *testing.T) {
	st := seedSynthesisEstate(t, "Bob's favourite colour is Blue.")

	// Seed one further assertion so the tension posture can live on a fresh
	// pair: the seeded fa-relationship-901 (Supports) stands over bob/alice,
	// so any further bob/alice claim is a similar-match revision candidate
	// (Stage 3) rather than the clean competing-claims posture the test
	// requires. Carol joins the estate through the same fixture-craft path;
	// she is not a member of the declared synthesis corpus, so formation is
	// unaffected by her presence.
	carol := strings.Replace(string(synReadFixture(t, "assertion-positive-full.yaml")), "Id: asrt-positive-001", "Id: asrt-carol-001", 1)
	carol = strings.Replace(carol,
		"Statement: The Lattice filesystem provider persists assertions under the Canonical Contract Register envelope.",
		"Statement: Carol drives a Red van.", 1)
	carol = strings.Replace(carol,
		"  Supersedes:\n    - target_class: FA-ASSERTION\n      identifier: asrt-evidence-000",
		"  Supersedes: []", 1)
	synPersist(t, st, []byte(carol))

	// Raise the tension posture through the certified admission path only: a
	// trusted Causes claim is auto-accepted, then a trusted negation over the
	// same pair escalates and surfaces the Logical contradiction — the
	// competing-claims posture that assesses HIGH over the bob/carol scope.
	p, err := synaptic.Open(st, synaptic.Inputs{RequestedBy: "test", ExecutedBy: "test"})
	if err != nil {
		t.Fatalf("open synaptic pipeline: %v", err)
	}
	sub := synaptic.Submission{
		Subject:      "asrt-bob-001",
		SubjectClass: "FA-ASSERTION",
		Object:       "asrt-carol-001",
		ObjectClass:  "FA-ASSERTION",
		Predicate:    "Causes",
		Evidence:     []string{"asrt-bob-001"},
		Confidence:   "0.90",
		Strength:     "strong",
		Source:       "User Created",
		SourceActor:  "doc:TEST",
		Trusted:      true,
	}
	out1, err := p.Relate(sub)
	if err != nil {
		t.Fatalf("relate accept: %v", err)
	}
	if out1.Classification != synaptic.AutoAccept {
		t.Fatalf("accept classification = %q, want %q (reasons: %v)", out1.Classification, synaptic.AutoAccept, out1.Reasons)
	}
	neg := sub
	neg.Predicate = "Does-Not-Cause"
	out2, err := p.Relate(neg)
	if err != nil {
		t.Fatalf("relate negate: %v", err)
	}
	if out2.Classification != synaptic.EscalationRequired {
		t.Fatalf("negation classification = %q, want %q (reasons: %v)", out2.Classification, synaptic.EscalationRequired, out2.Reasons)
	}
	if len(out2.Contradictions) != 1 || out2.Contradictions[0].ConflictType != synaptic.ConflictLogical {
		t.Fatalf("conflict of record = %+v, want one %q contradiction", out2.Contradictions, synaptic.ConflictLogical)
	}

	base := []string{"synthesis", "run",
		"-location", st.Root(),
		"-perspective", "fa-perspective-001",
		"-question", "What does the estate assert about Bob and Alice?",
		"-evidence", "asrt-bob-001,asrt-alice-001",
		"-confidence", "0.9,0.8"}

	code, stdoutDefault, stderr := runCapture(t, base...)
	if code != 0 {
		t.Fatalf("synthesis run (default) exit %d (stderr: %q)", code, stderr)
	}
	if strings.Contains(stdoutDefault, "TENSION CONTEXT") {
		t.Fatalf("default run disclosed tension without the -tension declaration:\n%s", stdoutDefault)
	}

	tensionArgs := append(append([]string{}, base...), "-tension")
	code, stdoutTension, stderr := runCapture(t, tensionArgs...)
	if code != 0 {
		t.Fatalf("synthesis run (-tension) exit %d (stderr: %q)", code, stderr)
	}
	for _, want := range []string{
		"TENSION CONTEXT (advisory disclosure — informational only, never a decision input; ADR-0160 / TI-5A / TDI-PD-5)",
		"scope: fa-assertion|asrt-bob-001->fa-assertion|asrt-carol-001",
		"assessment: HIGH",
		"driver: contradiction",
		"driver: support-opposition-balance",
		"advisory status: informational only",
	} {
		if !strings.Contains(stdoutTension, want) {
			t.Fatalf("tension disclosure missing %q\n--- stdout ---\n%s", want, stdoutTension)
		}
	}

	// TIT-16 at the surface: the disclosure block sits exactly between the
	// replay report and the estate-writes statement — stripping the block and
	// its surrounding blank lines must reproduce the default run
	// byte-for-byte. Tension changed visibility only; it changed no formation
	// output.
	idx := strings.Index(stdoutTension, "\nTENSION CONTEXT")
	estateIdx := strings.Index(stdoutTension, "estate writes:")
	if idx < 0 || estateIdx < 0 || idx > estateIdx {
		t.Fatalf("disclosure block misplaced: tension idx %d, estate-writes idx %d\n--- stdout ---\n%s", idx, estateIdx, stdoutTension)
	}
	stripped := stdoutTension[:idx] + stdoutTension[estateIdx:]
	if stripped != stdoutDefault {
		t.Fatalf("tension disclosure altered the run output beyond the disclosure block (PT-1..PT-6 violation):\n--- default ---\n%s\n--- stripped ---\n%s", stdoutDefault, stripped)
	}
}

// --- Understanding Tension disclosure surface (UT-5 / UT-G5;
// AUTHORITY-ECOS-F-17-WS-G-UNDERSTANDING-TENSION-REALISATION-01) ---

// cliTensionULID mirrors the certified test posture: deterministic canonical
// ULIDs for test identities (same base and alphabet as the internal suites).
const cliTensionULIDBase = "01ARZ3NDEKTSV4RRFFQ69G5F"

const cliTensionULIDAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

func cliTensionULID(n int) string {
	return cliTensionULIDBase + string(cliTensionULIDAlphabet[(n/32)%32]) + string(cliTensionULIDAlphabet[n%32])
}

// cliTensionFixture builds a valid Understanding Artefact candidate
// (V-1..V-9 once the digest is computed), mirrored from the certified reeval
// fixture posture used across the internal understanding suites.
func cliTensionFixture(n int) gen.Understanding {
	a := gen.Understanding{
		Id:        cliTensionULID(n),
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
			"producing-event":   cliTensionULID(n + 100),
			"domain":            "ECOS",
			"authority-posture": "direct authority under the Programme Authority charter lineage",
		},
		DerivedFrom: []gen.RecordReference{
			{TargetClass: understanding.ClassUnderstanding, Identifier: cliTensionULID(n + 1)},
		},
		SourceKnowledge: []gen.RecordReference{
			{TargetClass: "FA-ASSERTION", Identifier: cliTensionULID(n + 2)},
		},
		ReplayPins: map[string]any{
			"knowledge-state":  "register-baseline-14",
			"perspective":      "programme-authority",
			"lens-chain":       []any{"governance-lens", "certification-lens"},
			"reasoning-goal":   "the CLI question of record",
			"strategy":         "specification-consumption",
			"provider":         "test-provider",
			"provider-version": "1.0.0",
			"model-version":    "1.0.0",
			"context":          "ECOS-F:17 WS-G operator surface",
		},
		CanonicalInputDigests: map[string]any{
			"knowledge-state": "sha256:" + strings.Repeat("aa", 32),
		},
	}
	return a
}

// cliTensionAdmit computes the canonical production digest and admits the
// candidate through the certified understanding admission path.
func cliTensionAdmit(t *testing.T, upath *understanding.Path, a gen.Understanding) gen.Understanding {
	t.Helper()
	digest, err := understanding.ComputeDigest(a)
	if err != nil {
		t.Fatalf("compute fixture digest: %v", err)
	}
	a.CanonicalProductionDigest = digest
	if _, err := upath.Admit(a); err != nil {
		t.Fatalf("admit understanding fixture: %v", err)
	}
	return a
}

// cliTensionEstate seeds two understandings over one declared formation scope
// (identical reasoning-goal pin) whose formed outcomes diverge — the
// competing-understanding posture — with a recorded conceptual opposition
// declared by the second against the first.
func cliTensionEstate(t *testing.T) *fs.Provider {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open filesystem provider: %v", err)
	}
	upath, err := understanding.New(st, registryseam.RegisterRevision)
	if err != nil {
		t.Fatalf("new understanding path: %v", err)
	}
	cliTensionAdmit(t, upath, cliTensionFixture(1))
	second := cliTensionFixture(2)
	second.UnderstandingResults = []map[string]any{
		{"result": "descriptive observation", "detail": "the opposed formed outcome"},
	}
	second.Metadata = map[string]any{"conceptual-opposition": cliTensionULID(1)}
	cliTensionAdmit(t, upath, second)
	return st
}

// TestSynthesisTensionDisclosure (UT-5 / UT-G5): `lattice synthesis tension`
// discloses the derived understanding tension as read-only advisory output —
// scope, assessment band and score, contributor identity, declared lineage of
// record per contributor ("declared reference of record; resolution not
// asserted"), the R1 replay line with variance NONE, the advisory status and
// the zero-estate-write footer — and writes nothing to the estate. The
// -witness declaration appends the R2 witnessed disclosure; a second identical
// invocation is byte-identical (purity at the surface); an empty estate
// discloses absence rather than fabricating; the missing -location refusal is
// typed.
func TestSynthesisTensionDisclosure(t *testing.T) {
	st := cliTensionEstate(t)
	loc := st.Root()
	if loc == "" {
		t.Fatalf("filesystem provider location unavailable")
	}
	args := []string{"synthesis", "tension", "-location", loc}
	code, out, errOut := runCapture(t, args...)
	if code != 0 {
		t.Fatalf("synthesis tension exit %d (stderr: %q)", code, errOut)
	}
	for _, want := range []string{
		"UNDERSTANDING TENSION (advisory disclosure — informational only, never a decision input; ADR-0160 / UT-5 / TDI-PD-5)",
		"scope: ECOS-UNDERSTANDING-SCOPE:the CLI question of record",
		"scope: ECOS-UNDERSTANDING:" + cliTensionULID(1) + "->ECOS-UNDERSTANDING:" + cliTensionULID(2),
		"assessment: HIGH (score 0.6)",
		"driver: understanding-divergence",
		"contributor: ECOS-UNDERSTANDING/" + cliTensionULID(1),
		"contributor: ECOS-UNDERSTANDING/" + cliTensionULID(2),
		"lineage " + cliTensionULID(1) + ": declared Derived From: ECOS-UNDERSTANDING/" + cliTensionULID(2) + " (declared reference of record; resolution not asserted)",
		"replay: identity/score/band matched — variance NONE (R1; TIT-3)",
		"advisory status: informational only",
		"estate writes: none",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("tension disclosure missing %q\n--- stdout ---\n%s", want, out)
		}
	}

	// -witness appends the R2 witnessed disclosure per assessment (the block
	// interleaves between assessments, so it extends rather than prefixes).
	code, outWitness, errOut := runCapture(t, append(append([]string{}, args...), "-witness")...)
	if code != 0 {
		t.Fatalf("synthesis tension -witness exit %d (stderr: %q)", code, errOut)
	}
	if !strings.Contains(outWitness, "tension-witness revision="+synthesis.UnderstandingDerivationRevision) || len(outWitness) <= len(out) {
		t.Fatalf("-witness disclosure absent or not an extension of the base disclosure\n--- stdout ---\n%s", outWitness)
	}
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if !strings.Contains(outWitness, line) {
			t.Fatalf("-witness output dropped a base disclosure line: %q", line)
		}
	}

	// Purity at the surface: a second identical invocation is byte-identical.
	code, outAgain, errOut := runCapture(t, args...)
	if code != 0 {
		t.Fatalf("synthesis tension (second run) exit %d (stderr: %q)", code, errOut)
	}
	if outAgain != out {
		t.Fatalf("identical invocations produced divergent disclosure:\n--- run A ---\n%s\n--- run B ---\n%s", out, outAgain)
	}

	// The empty estate discloses absence; nothing is fabricated.
	empty, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open empty estate: %v", err)
	}
	code, outEmpty, errOut := runCapture(t, "synthesis", "tension", "-location", empty.Root())
	if code != 0 {
		t.Fatalf("synthesis tension (empty estate) exit %d (stderr: %q)", code, errOut)
	}
	for _, want := range []string{
		"understanding tension: empty (disclosed absence",
		"estate writes: none",
	} {
		if !strings.Contains(outEmpty, want) {
			t.Fatalf("empty-estate disclosure missing %q\n--- stdout ---\n%s", want, outEmpty)
		}
	}

	// The missing -location refusal is typed and fail-closed.
	code, _, errOut = runCapture(t, "synthesis", "tension")
	if code != 1 || !strings.Contains(errOut, "-location is required") {
		t.Fatalf("missing -location refusal: exit %d stderr %q", code, errOut)
	}
}
