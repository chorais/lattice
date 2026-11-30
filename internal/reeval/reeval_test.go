// Path tests for the ECOS-F:9:4 RE-EVALUATE Engine realisation
// (AUTHORITY-ECOS-F-9-4-COMMISSION-01): the test corpora T-GOLD-1..3,
// T-DARK-1..5 and T-INT-1..5 exercised against the certified estate — the fs
// provider and the Registry Seam are consumed exactly as certified; the
// identities are deterministic canonical ULIDs (identity issuance remains
// out of scope, IA-01 §15).
package reeval

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	assertion "github.com/chorais/lattice/internal/assertion"
	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/registergen"
	"github.com/chorais/lattice/internal/registryseam"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	understanding "github.com/chorais/lattice/internal/understanding"

	"gopkg.in/yaml.v3"
)

const registerRev = registryseam.RegisterRevision

// ulidBase/ulidAlphabet/testULID mirror the certified test posture:
// deterministic canonical ULIDs for test identities.
const ulidBase = "01ARZ3NDEKTSV4RRFFQ69G5F"

const ulidAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

func testULID(n int) string {
	return ulidBase + string(ulidAlphabet[(n/32)%32]) + string(ulidAlphabet[n%32])
}

// deterministicProducer is the deterministic test producer (the understanding
// Producer interface model, mirroring the certified Understanding test
// posture): the same pinned inputs always yield the fixture output.
type deterministicProducer struct {
	results    []map[string]any
	candidates []map[string]any
	signals    []map[string]any
}

func (p *deterministicProducer) Identity() understanding.ProviderIdentity {
	return understanding.ProviderIdentity{Provider: "test-provider", ProviderVer: "1.0.0", ModelVersion: "1.0.0"}
}

func (p *deterministicProducer) Produce(in understanding.ProductionInput) (understanding.ProductionOutput, error) {
	return understanding.ProductionOutput{Results: p.results, Candidates: p.candidates, Signals: p.signals}, nil
}

// newEngineFixture constructs the certified-estate fixtures: an fs provider
// over a temp root, the engine over it, and the Understanding and assertion
// persistence paths over the same provider (for estate seeding).
func newEngineFixture(t *testing.T) (*Engine, *understanding.Path, *assertion.Path) {
	t.Helper()
	provider, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open fs provider: %v", err)
	}
	eng, err := NewEngine(provider, registerRev)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}
	upath, err := understanding.New(provider, registerRev)
	if err != nil {
		t.Fatalf("new understanding path: %v", err)
	}
	apath, err := assertion.New(provider, registerRev)
	if err != nil {
		t.Fatalf("new assertion path: %v", err)
	}
	return eng, upath, apath
}

// newSeamResolver constructs the Registry Seam resolver (used by T-INT-5 for
// the certified understanding replay compatibility demonstration).
func newSeamResolver(t *testing.T) *understanding.Resolver {
	t.Helper()
	src, err := registergen.LoadContractSource()
	if err != nil {
		t.Fatalf("load contract source: %v", err)
	}
	seam, err := registryseam.New(src)
	if err != nil {
		t.Fatalf("construct seam: %v", err)
	}
	resolver, err := understanding.NewResolver(seam)
	if err != nil {
		t.Fatalf("new resolver: %v", err)
	}
	return resolver
}

// ---------------------------------------------------------------------------
// Understanding estate fixtures (mirroring the certified understanding test
// posture verbatim; the understanding package's fixtures are unexported).
// ---------------------------------------------------------------------------

// fixtureUnderstanding builds a valid Understanding Artefact candidate
// (V-1..V-9 satisfied once the digest is computed).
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
			{TargetClass: ClassAssertionRef, Identifier: testULID(n + 2)},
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

// admitUnderstanding admits a fixture Understanding Artefact, optionally
// carrying Supersedes lineage (the E1 successor-detection surface).
func admitUnderstanding(t *testing.T, upath *understanding.Path, n int, supersedes []gen.RecordReference) gen.Understanding {
	t.Helper()
	a := fixtureUnderstanding(n)
	if supersedes != nil {
		a.Supersedes = supersedes
	}
	a = withUnderstandingDigest(a)
	if _, err := upath.Admit(a); err != nil {
		t.Fatalf("admit understanding fixture: %v", err)
	}
	return a
}

// trustInputs returns complete, denial-free D-3 evaluation inputs.
func trustInputs() understanding.EvaluationInputs {
	return understanding.EvaluationInputs{
		CurrentContext: map[string]any{"frame": "use"},
		Policy:         map[string]any{"posture": "local-sovereign"},
		Access:         map[string]any{"scope": "demonstration"},
		Compatibility:  map[string]any{"surface": "path"},
		AuthorityTrust: map[string]any{"basis": "use-time evaluation"},
	}
}

// refusedInputs returns D-3 evaluation inputs carrying a denial condition
// (the realised denial vocabulary of the certified trust estate).
func refusedInputs() understanding.EvaluationInputs {
	in := trustInputs()
	in.Policy = map[string]any{"decision": "refused"}
	return in
}

// ---------------------------------------------------------------------------
// Assertion estate fixture (the generated positive fixture with ULID
// identity substitution, mirroring the certified assertion test posture).
// ---------------------------------------------------------------------------

// repoRoot resolves the Lattice repository root regardless of test working
// directory.
func repoRoot(t *testing.T) string {
	t.Helper()
	_, thisFile, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(filepath.Dir(thisFile)))
}

// fixtureAssertion decodes the generated positive assertion fixture into the
// generated contract type and substitutes the assertion identity (and every
// referenced identity) with distinct canonical ULIDs.
func fixtureAssertion(t *testing.T, n int) gen.Assertion {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), "tests", "fixtures", "generated", "assertion-positive-full.yaml"))
	if err != nil {
		t.Fatalf("read generated fixture: %v", err)
	}
	var env struct {
		Revision int           `yaml:"revision"`
		Type     string        `yaml:"type"`
		Object   gen.Assertion `yaml:"object"`
	}
	if err := yaml.Unmarshal(data, &env); err != nil {
		t.Fatalf("decode fixture envelope: %v", err)
	}
	if env.Type != ClassAssertionRef {
		t.Fatalf("fixture is not an assertion: %s", env.Type)
	}
	a := env.Object
	a.Id = testULID(n)
	sub := func(refs []gen.RecordReference) []gen.RecordReference {
		out := make([]gen.RecordReference, len(refs))
		for i, r := range refs {
			r.Identifier = testULID(n + 1 + i)
			out[i] = r
		}
		return out
	}
	a.Evidence = sub(a.Evidence)
	a.DerivedFrom = sub(a.DerivedFrom)
	a.Supersedes = sub(a.Supersedes)
	a.Contradictions = sub(a.Contradictions)
	return a
}

// ---------------------------------------------------------------------------
// FB-GOVERNANCE-RECORDS / FF-EVOLUTION-CANDIDATE estate fixtures
// (hand-constructed envelope documents persisted directly through the
// provider's validated path; the gen types for these classes cannot carry
// the wire reference mappings — CR-9 delta register).
// ---------------------------------------------------------------------------

func governanceEnvelope(id string) []byte {
	return []byte(fmt.Sprintf(`revision: %d
type: FB-GOVERNANCE-RECORDS
object:
  Id: %s
  Governance Act:
    note: recorded governance act for the re-evaluation demonstration
  Authority Class: Acceptance
  Governing Instrument: Visibility
  Roles: []
  Attribution:
    note: programme authority attribution
  Audit Tier: No Audit
  Act Recorded At: 2026-01-01T00:00:00Z
  Metadata: {}
`, registerRev, id))
}

func evolutionEnvelope(id, subjectID, evidenceID string) []byte {
	return []byte(fmt.Sprintf(`revision: %d
type: FF-EVOLUTION-CANDIDATE
object:
  Id: %s
  Subject:
    target_class: FA-ASSERTION
    identifier: %s
  Change Type: change-type
  Evidence:
    target_class: FF-EVOLUTION-EVIDENCE
    identifier: %s
  Suggested Change:
    note: evolution candidate for the re-evaluation demonstration
  Generated At: 2026-01-01T00:00:00Z
  Metadata: {}
`, registerRev, id, subjectID, evidenceID))
}

// persistEnvelope persists a hand-constructed envelope document directly
// through the provider's validated path.
func persistEnvelope(t *testing.T, eng *Engine, data []byte) store.RecordRef {
	t.Helper()
	ref, err := eng.store.Persist(data)
	if err != nil {
		t.Fatalf("persist hand-built envelope: %v", err)
	}
	return ref
}

// ---------------------------------------------------------------------------
// Shared assertion helpers.
// ---------------------------------------------------------------------------

func wantTyped(t *testing.T, err error, class string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected typed failure %s, got nil", class)
	}
	if store.ViolationRule(err) != class {
		t.Fatalf("typed failure = %v (%s), want %s", err, store.ViolationRule(err), class)
	}
}

// reevalCount reports the number of persisted ECOS-REEVAL records.
func reevalCount(t *testing.T, eng *Engine) int {
	t.Helper()
	recs, err := eng.reeval.Enumerate()
	if err != nil {
		t.Fatalf("enumerate reeval records: %v", err)
	}
	return len(recs)
}

// demoScope returns a marker-clean requested scope.
func demoScope() map[string]any {
	return map[string]any{
		"surface": "determinations",
		"frame":   "re-evaluation demonstration",
	}
}

// reviewScope returns a marker-clean requested scope carrying a review-due
// element (the E2 surface).
func reviewScope(review string) map[string]any {
	s := demoScope()
	s["review"] = review
	return s
}

// ---------------------------------------------------------------------------
// T-GOLD-1 — Golden Path Corpus: valid requests across RI-1..RI-3 and RI-6
// exercising outcomes RO-1..RO-5 with at least three independent examples
// per outcome class. RO-1/RO-3/RO-4/RO-5 through engine execution; RO-2 —
// the record carriage itself (CR-9 delta register: Outcome Class token
// decision) — through direct admission of RO-2-classed records at admission
// grade.
// ---------------------------------------------------------------------------

func TestGoldOneOutcomeCorpus(t *testing.T) {
	eng, upath, apath := newEngineFixture(t)

	// Estate: three Understanding successor pairs (the E1 surface), an
	// assertion, a governance record and an evolution candidate.
	var outcomes []Outcome
	for i := 0; i < 3; i++ {
		prior := admitUnderstanding(t, upath, 10+i, nil)
		successor := admitUnderstanding(t, upath, 20+i,
			[]gen.RecordReference{{TargetClass: ClassUnderstandingRef, Identifier: prior.Id}})
		out, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: successor.Id},
			Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: prior.Id}},
			Scope:   demoScope(),
		}, trustInputs())
		if err != nil {
			t.Fatalf("RO-1 scenario %d: %v", i, err)
		}
		if out.Class != RO1 {
			t.Fatalf("RO-1 scenario %d: outcome = %s, want RO-1", i, out.Class)
		}
		if out.Record.EvaluationBasis["successor"] != ClassUnderstandingRef+":"+successor.Id {
			t.Fatalf("RO-1 scenario %d: evaluation basis names the wrong successor: %v", i, out.Record.EvaluationBasis["successor"])
		}
		outcomes = append(outcomes, out)
	}

	// RI-2 successor detection through the certified assertion path.
	priorAssertion := fixtureAssertion(t, 200)
	if _, err := apath.Persist(priorAssertion); err != nil {
		t.Fatalf("persist prior assertion: %v", err)
	}
	successorAssertion := fixtureAssertion(t, 202)
	successorAssertion.Supersedes = []gen.RecordReference{{TargetClass: ClassAssertionRef, Identifier: priorAssertion.Id}}
	if _, err := apath.Supersede(priorAssertion.Id, successorAssertion); err != nil {
		t.Fatalf("supersede assertion: %v", err)
	}
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassAssertionRef, Identifier: priorAssertion.Id}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("assertion successor scenario: %v", err)
	}
	if out.Class != RO1 {
		t.Fatalf("assertion successor scenario: outcome = %s, want RO-1", out.Class)
	}
	outcomes = append(outcomes, out)

	// FB-GOVERNANCE-RECORDS and FF-EVOLUTION-CANDIDATE fixtures (RI-3, RI-6).
	fbRef := persistEnvelope(t, eng, governanceEnvelope(testULID(300)))
	ffRef := persistEnvelope(t, eng, evolutionEnvelope(testULID(400), testULID(401), testULID(402)))

	// RO-3 ×3 — the default no-reconsideration finding over FB (RI-3), FF
	// (RI-6) and an Understanding input with no successor.
	ro3Requests := []Request{
		{Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs: []Reference{{Class: ClassGovernanceRecordsRef, Identifier: fbRef.ID}}, Scope: demoScope()},
		{Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs: []Reference{{Class: ClassEvolutionCandidateRef, Identifier: ffRef.ID}}, Scope: demoScope()},
		{Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs: []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(30)}}, Scope: demoScope()},
	}
	admitUnderstanding(t, upath, 30, nil)
	for i, req := range ro3Requests {
		out, err := eng.Evaluate(req, trustInputs())
		if err != nil {
			t.Fatalf("RO-3 scenario %d: %v", i, err)
		}
		if out.Class != RO3 {
			t.Fatalf("RO-3 scenario %d: outcome = %s, want RO-3", i, out.Class)
		}
		outcomes = append(outcomes, out)
	}

	// RO-4 ×3 — the review-due lifecycle routing recommendation.
	ro4Scopes := []map[string]any{
		reviewScope("determination-review-surface"),
		reviewScope("assessment-review-surface"),
		reviewScope("lifecycle-state-review-surface"),
	}
	for i, scope := range ro4Scopes {
		req := Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: ClassGovernanceRecordsRef, Identifier: fbRef.ID}},
			Scope:   scope,
		}
		out, err := eng.Evaluate(req, trustInputs())
		if err != nil {
			t.Fatalf("RO-4 scenario %d: %v", i, err)
		}
		if out.Class != RO4 {
			t.Fatalf("RO-4 scenario %d: outcome = %s, want RO-4", i, out.Class)
		}
		outcomes = append(outcomes, out)
	}

	// RO-5 ×3 — the typed evaluation failure as a first-class outcome:
	// dangling trigger (A-1), dangling pinned input (A-1), pause-gated scope
	// vocabulary (A-7).
	ro5Requests := []Request{
		{Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(900)},
			Inputs: []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}}, Scope: demoScope()},
		{Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs: []Reference{{Class: ClassAssertionRef, Identifier: testULID(901)}}, Scope: demoScope()},
		{Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs: []Reference{{Class: ClassGovernanceRecordsRef, Identifier: fbRef.ID}},
			Scope:  map[string]any{"surface": "determinations", "cluster activation posture": "review"}},
	}
	for i, req := range ro5Requests {
		out, err := eng.Evaluate(req, trustInputs())
		if err != nil {
			t.Fatalf("RO-5 scenario %d: %v", i, err)
		}
		if out.Class != RO5 {
			t.Fatalf("RO-5 scenario %d: outcome = %s, want RO-5", i, out.Class)
		}
		if out.Deficiency == nil || out.Deficiency.Code == "" {
			t.Fatalf("RO-5 scenario %d: no typed deficiency carried", i)
		}
		outcomes = append(outcomes, out)
	}

	// RO-2 ×3 — the record carriage outcome, demonstrated at admission grade
	// through direct Path.Admit of RO-2-classed records (CR-9 delta register:
	// the RO-2 token remains a member of the closed outcome space and the
	// record itself is its :9:4 realisation).
	for i, scope := range []map[string]any{demoScope(), reviewScope("carriage-review"), {"surface": "lifecycle-states"}} {
		req := Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: ClassGovernanceRecordsRef, Identifier: fbRef.ID}},
			Scope:   scope,
		}
		basis := evaluationBasis{
			trigger:   renderTriggerOrigin(req.Trigger),
			inputs:    renderInputs(req.Inputs),
			scope:     req.Scope,
			rule:      "RO-2-record-carriage",
			rationale: "the durable record carriage is the RO-2 realisation at ECOS-F:9:4",
		}
		rec, err := eng.construct(req, RO2, basis, nil)
		if err != nil {
			t.Fatalf("RO-2 scenario %d construct: %v", i, err)
		}
		if _, err := eng.reeval.Admit(rec); err != nil {
			t.Fatalf("RO-2 scenario %d admit: %v", i, err)
		}
		if rec.OutcomeClass != RO2 {
			t.Fatalf("RO-2 scenario %d: outcome class = %s, want RO-2", i, rec.OutcomeClass)
		}
	}

	// Corpus completeness: at least three independent examples per outcome
	// class, and every executed outcome admitted exactly one durable record.
	counts := map[string]int{}
	for _, o := range outcomes {
		counts[o.Class]++
	}
	// The three direct RO-2 admits are the RO-2 corpus examples (admission
	// grade; CR-9 delta register).
	counts[RO2] += 3
	for _, class := range outcomeClasses {
		if counts[class] < 3 {
			t.Fatalf("T-GOLD-1: outcome class %s has %d examples, want at least 3", class, counts[class])
		}
	}
	if got := reevalCount(t, eng); got < len(outcomes) {
		t.Fatalf("T-GOLD-1: persisted records = %d, want at least %d", got, len(outcomes))
	}
}

// ---------------------------------------------------------------------------
// T-GOLD-2 — Deterministic Replay Corpus: equivalent requests with identical
// pinned inputs produce byte-identical outcomes across fresh roots.
// ---------------------------------------------------------------------------

func TestGoldTwoDeterministicReplay(t *testing.T) {
	// Root A and root B: identical estate, identical request.
	build := func(t *testing.T) gen.Reeval {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		out, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
			Scope:   demoScope(),
		}, trustInputs())
		if err != nil {
			t.Fatalf("evaluate: %v", err)
		}
		rec, err := eng.reeval.Retrieve(out.Record.Id)
		if err != nil {
			t.Fatalf("retrieve: %v", err)
		}
		return rec
	}
	a := build(t)
	b := build(t)
	ab, err := yaml.Marshal(a)
	if err != nil {
		t.Fatalf("marshal A: %v", err)
	}
	bb, err := yaml.Marshal(b)
	if err != nil {
		t.Fatalf("marshal B: %v", err)
	}
	if string(ab) != string(bb) {
		t.Fatalf("T-GOLD-2: records across fresh roots are not byte-identical:\nA:\n%s\nB:\n%s", ab, bb)
	}
	if a.CanonicalEvaluationDigest != b.CanonicalEvaluationDigest {
		t.Fatalf("T-GOLD-2: digests diverge across fresh roots")
	}
	if !reflect.DeepEqual(a.ReplayContext, b.ReplayContext) {
		t.Fatalf("T-GOLD-2: replay contexts diverge across fresh roots")
	}

	// The duplicate posture: re-evaluating the identical request against the
	// unchanged estate in the same root resolves to the certified ET-1
	// duplicate refusal — the intended fail-closed posture (CR-9 delta
	// register).
	eng, upath, _ := newEngineFixture(t)
	admitUnderstanding(t, upath, 10, nil)
	req := Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   demoScope(),
	}
	if _, err := eng.Evaluate(req, trustInputs()); err != nil {
		t.Fatalf("first evaluation: %v", err)
	}
	if _, err := eng.Evaluate(req, trustInputs()); err == nil {
		t.Fatalf("duplicate evaluation succeeded; want the certified ET-1 duplicate refusal")
	}
}

// ---------------------------------------------------------------------------
// T-GOLD-3 — Governance Safety Corpus: zero direct grant paths, zero direct
// reconsideration paths, zero authority mutation paths.
// ---------------------------------------------------------------------------

func TestGoldThreeGovernanceSafety(t *testing.T) {
	eng, upath, apath := newEngineFixture(t)
	prior := admitUnderstanding(t, upath, 10, nil)
	successor := admitUnderstanding(t, upath, 20,
		[]gen.RecordReference{{TargetClass: ClassUnderstandingRef, Identifier: prior.Id}})
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: successor.Id},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: prior.Id}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}

	// Every outcome carries a routing record naming the certified governance
	// path destination, with grants/executes false and executed false.
	var outcomes []Outcome
	outcomes = append(outcomes, out)
	item, err := ZeroGrantEvidenceEV9X4(outcomes)
	if err != nil {
		t.Fatalf("EV-9-X-4: %v", err)
	}
	if item.Observation["grant_paths"] != 0 || item.Observation["reconsideration_paths"] != 0 ||
		item.Observation["authority_mutation_paths"] != 0 {
		t.Fatalf("T-GOLD-3: zero-grant observation carries non-zero paths: %v", item.Observation)
	}
	if item.Observation["routing_executed"] != false {
		t.Fatalf("T-GOLD-3: routing executed flag is not false")
	}
	for _, key := range []string{"grants", "executes", "executed"} {
		if v := out.Record.GovernanceRoutingRecord[key]; v != false {
			t.Fatalf("T-GOLD-3: routing record %s = %v, want false", key, v)
		}
	}

	// The engine persisted no governance record and no status mutation: the
	// FB-GOVERNANCE-RECORDS enumeration is unchanged by evaluation.
	fbBefore, err := eng.store.Enumerate(ClassGovernanceRecordsRef)
	if err != nil {
		t.Fatalf("enumerate governance records: %v", err)
	}
	if _, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: successor.Id},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: prior.Id}},
		Scope:   demoScope(),
	}, trustInputs()); err == nil {
		t.Fatalf("duplicate evaluation unexpectedly succeeded")
	}
	fbAfter, err := eng.store.Enumerate(ClassGovernanceRecordsRef)
	if err != nil {
		t.Fatalf("enumerate governance records: %v", err)
	}
	if len(fbBefore) != len(fbAfter) {
		t.Fatalf("T-GOLD-3: governance record estate changed across evaluation")
	}

	// Structural: no exported engine surface mutates status, determination,
	// lifecycle or governance state — the engine exposes Evaluate, Replay and
	// read-only estate consumption only (verified by the compiled API surface;
	// assertion Supersede remains an assertion-path act, never an engine act).
	_ = apath
}

// ---------------------------------------------------------------------------
// T-DARK-1 — Invalid Input Corpus: all A-1..A-7 failure paths, in both
// admissibility grades (grade-2 → typed error, nothing persisted; grade-1 →
// RO-5 record admitted with a typed deficiency).
// ---------------------------------------------------------------------------

func TestDarkOneAdmissibilityCorpus(t *testing.T) {
	t.Run("A-5 grade-2 zero pinned inputs", func(t *testing.T) {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		_, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Scope:   demoScope(),
		}, trustInputs())
		wantTyped(t, err, ff9)
		if got := reevalCount(t, eng); got != 0 {
			t.Fatalf("grade-2 refusal persisted %d records; want 0", got)
		}
	})

	t.Run("A-2 grade-2 untyped reference", func(t *testing.T) {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		_, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: "", Identifier: testULID(10)}},
			Scope:   demoScope(),
		}, trustInputs())
		wantTyped(t, err, ff8)
		if got := reevalCount(t, eng); got != 0 {
			t.Fatalf("grade-2 refusal persisted %d records; want 0", got)
		}
	})

	t.Run("A-2 grade-2 class outside the closed typed target set", func(t *testing.T) {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		_, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: "ECOS-NOSUCHCLASS", Identifier: testULID(10)}},
			Scope:   demoScope(),
		}, trustInputs())
		wantTyped(t, err, ff8)
	})

	t.Run("A-2 grade-2 discovery-expression identifier", func(t *testing.T) {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		_, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: "understanding-*"}},
			Scope:   demoScope(),
		}, trustInputs())
		wantTyped(t, err, ff8)
	})

	t.Run("grade-2 empty requested scope", func(t *testing.T) {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		_, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
			Scope:   map[string]any{},
		}, trustInputs())
		wantTyped(t, err, ff9)
	})

	t.Run("A-3 grade-2 trust vocabulary in scope keys", func(t *testing.T) {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		scope := demoScope()
		scope["trust verdict posture"] = "recorded"
		_, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
			Scope:   scope,
		}, trustInputs())
		wantTyped(t, err, ff9)
		if got := reevalCount(t, eng); got != 0 {
			t.Fatalf("grade-2 refusal persisted %d records; want 0", got)
		}
	})

	t.Run("A-6 grade-2 machinery vocabulary in scope keys", func(t *testing.T) {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		scope := demoScope()
		scope["scheduler posture"] = "active"
		_, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
			Scope:   scope,
		}, trustInputs())
		wantTyped(t, err, ff8)
	})

	t.Run("A-1 grade-1 dangling pinned input resolves to RO-5", func(t *testing.T) {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		out, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(901)}},
			Scope:   demoScope(),
		}, trustInputs())
		if err != nil {
			t.Fatalf("grade-1 A-1: %v", err)
		}
		if out.Class != RO5 || out.Deficiency == nil || out.Deficiency.Code != DefA1Existence {
			t.Fatalf("grade-1 A-1: outcome = %v deficiency = %v, want RO-5 with %s", out.Class, out.Deficiency, DefA1Existence)
		}
		if got := reevalCount(t, eng); got != 1 {
			t.Fatalf("grade-1 A-1: persisted %d records; want exactly the RO-5 record", got)
		}
	})

	t.Run("A-7 grade-1 pause-gated scope vocabulary resolves to RO-5", func(t *testing.T) {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		scope := demoScope()
		scope["cluster activation posture"] = "review"
		out, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
			Scope:   scope,
		}, trustInputs())
		if err != nil {
			t.Fatalf("grade-1 A-7: %v", err)
		}
		if out.Class != RO5 || out.Deficiency == nil || out.Deficiency.Code != DefA7Pause {
			t.Fatalf("grade-1 A-7: outcome = %v deficiency = %v, want RO-5 with %s", out.Class, out.Deficiency, DefA7Pause)
		}
		if got := reevalCount(t, eng); got != 1 {
			t.Fatalf("grade-1 A-7: persisted %d records; want exactly the RO-5 record", got)
		}
	})

	t.Run("A-4 read-only consumption across evaluation", func(t *testing.T) {
		eng, upath, _ := newEngineFixture(t)
		admitUnderstanding(t, upath, 10, nil)
		before, err := upath.Enumerate()
		if err != nil {
			t.Fatalf("enumerate understanding: %v", err)
		}
		if _, err := eng.Evaluate(Request{
			Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
			Scope:   demoScope(),
		}, trustInputs()); err != nil {
			t.Fatalf("evaluate: %v", err)
		}
		after, err := upath.Enumerate()
		if err != nil {
			t.Fatalf("enumerate understanding: %v", err)
		}
		if len(before) != len(after) {
			t.Fatalf("A-4 violated: the input estate changed across evaluation")
		}
	})
}

// ---------------------------------------------------------------------------
// T-DARK-2 — Replay Corruption Corpus: invalid/missing replay context, the
// pinned nil-resolver posture (VL-9) and inconsistent pinned inputs.
// ---------------------------------------------------------------------------

func TestDarkTwoReplayCorruption(t *testing.T) {
	eng, upath, _ := newEngineFixture(t)
	admitUnderstanding(t, upath, 10, nil)
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	rec := out.Record

	// Missing resolver-state pin → FM-1, never approximated.
	missing := rec
	missing.ReplayContext = map[string]any{}
	for k, v := range rec.ReplayContext {
		missing.ReplayContext[k] = v
	}
	delete(missing.ReplayContext, "resolver-state")
	if _, err := eng.Replay(missing, trustInputs()); err == nil || store.ViolationRule(err) != FM1 {
		t.Fatalf("missing resolver-state = %v, want FM-1", err)
	}

	// Missing scope-content pin → FM-1.
	missingScope := rec
	missingScope.ReplayContext = map[string]any{}
	for k, v := range rec.ReplayContext {
		missingScope.ReplayContext[k] = v
	}
	delete(missingScope.ReplayContext, "scope-content")
	if _, err := eng.Replay(missingScope, trustInputs()); err == nil || store.ViolationRule(err) != FM1 {
		t.Fatalf("missing scope-content = %v, want FM-1", err)
	}

	// The pinned nil-resolver posture (VL-9): the literal "nil" resolver
	// state is a valid pinned value and replay proceeds to a digest match.
	if rec.ReplayContext["resolver-state"] != "nil" {
		t.Fatalf("engine did not pin the nil-resolver posture: %v", rec.ReplayContext["resolver-state"])
	}
	report, err := eng.Replay(rec, trustInputs())
	if err != nil {
		t.Fatalf("nil-resolver replay: %v", err)
	}
	if !report.DigestMatch {
		t.Fatalf("nil-resolver replay did not match the carried digest")
	}
	if !report.TrustReevaluatedAtReplayUsePoint {
		t.Fatalf("replay did not re-evaluate trust at the replay use point")
	}

	// Inconsistent pinned inputs → FM-2: the re-derived record diverges from
	// the carried digest-input surface (RO-5-classed divergence posture).
	inconsistent := rec
	inconsistent.PinnedInputs = append(append([]gen.RecordReference{}, rec.PinnedInputs...),
		gen.RecordReference{TargetClass: ClassUnderstandingRef, Identifier: testULID(20)})
	if _, err := eng.Replay(inconsistent, trustInputs()); err == nil || store.ViolationRule(err) != FM2 {
		t.Fatalf("inconsistent pinned inputs = %v, want FM-2", err)
	}

	// A corrupted trigger origin carriage → FM-1.
	corrupt := rec
	corrupt.TriggerOrigin = "not-a-typed-reference"
	if _, err := eng.Replay(corrupt, trustInputs()); err == nil || store.ViolationRule(err) != FM1 {
		t.Fatalf("corrupt trigger origin = %v, want FM-1", err)
	}
}

// ---------------------------------------------------------------------------
// T-DARK-3 — Trust Violation Corpus: trust caching, persistence, propagation
// and scheduler-driven trust all fail; a denial at the use point persists
// nothing.
// ---------------------------------------------------------------------------

func TestDarkThreeTrustViolationCorpus(t *testing.T) {
	eng, upath, _ := newEngineFixture(t)
	admitUnderstanding(t, upath, 10, nil)
	before := reevalCount(t, eng)

	// Denial at the evaluation use point → FF-10; nothing is persisted.
	_, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   demoScope(),
	}, refusedInputs())
	wantTyped(t, err, understanding.FF10)
	if got := reevalCount(t, eng); got != before {
		t.Fatalf("trust-refused evaluation persisted %d records; want %d (nothing persisted, INV-9-8)", got, before)
	}

	// Trust persistence vocabulary is refused at grade 2 (A-6 posture).
	scope := demoScope()
	scope["trust persistence posture"] = "enabled"
	_, err = eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   scope,
	}, trustInputs())
	wantTyped(t, err, ff8)

	// Trust caching vocabulary is refused at grade 2.
	scope = demoScope()
	scope["trust cache"] = "enabled"
	_, err = eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   scope,
	}, trustInputs())
	wantTyped(t, err, ff8)

	// Scheduler-driven trust vocabulary is refused at grade 2.
	scope = demoScope()
	scope["scheduling engine authority"] = "trust"
	_, err = eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   scope,
	}, trustInputs())
	wantTyped(t, err, ff8)

	// Snapshot after all refusal runs (the successful evaluation below
	// persists its own record; the refusal posture is measured against the
	// pre-success count).
	refusedCount := reevalCount(t, eng)

	// Trust refusal at the replay use point → FM-4.
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if _, err := eng.Replay(out.Record, refusedInputs()); err == nil || store.ViolationRule(err) != FM4 {
		t.Fatalf("replay-time trust refusal = %v, want FM-4", err)
	}

	// EV-9-C-2: the trust-separation evidence builder witnesses the refused
	// posture from the executed behaviour.
	item, err := TrustSeparationEvidenceEV9C2(1, before, refusedCount)
	if err != nil {
		t.Fatalf("EV-9-C-2: %v", err)
	}
	if item.Observation["records_persisted_by_refusal"] != 0 {
		t.Fatalf("EV-9-C-2: refusal persisted records: %v", item.Observation)
	}
}

// ---------------------------------------------------------------------------
// T-DARK-4 — Boundary Violation Corpus: SR-1 (re-evaluation never grants),
// SR-3 (trust is use-time only), SR-4 (provenance monotonicity) and SR-5
// (canonical boundary identifiers) all hold under attempted violation.
// ---------------------------------------------------------------------------

func TestDarkFourBoundaryCorpus(t *testing.T) {
	eng, upath, _ := newEngineFixture(t)
	prior := admitUnderstanding(t, upath, 10, nil)
	successor := admitUnderstanding(t, upath, 20,
		[]gen.RecordReference{{TargetClass: ClassUnderstandingRef, Identifier: prior.Id}})

	// SR-1 — re-evaluation never grants: the RO-1 outcome is routing data
	// only; nothing is executed, granted or enacted (verified through the
	// zero-grant evidence builder over the executed outcome).
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: successor.Id},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: prior.Id}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if _, err := ZeroGrantEvidenceEV9X4([]Outcome{out}); err != nil {
		t.Fatalf("SR-1 violated: %v", err)
	}

	// SR-3 — trust is use-time only: trust-carrying scope content is refused
	// and persists nothing (exercised in depth by T-DARK-3; the boundary
	// corpus witnesses the refusal posture once more).
	scope := demoScope()
	scope["trust state"] = "carried"
	if _, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: successor.Id},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: prior.Id}},
		Scope:   scope,
	}, trustInputs()); err == nil || store.ViolationRule(err) != ff9 {
		t.Fatalf("SR-3: trust-carrying scope accepted: %v", err)
	}

	// SR-4 — provenance monotonicity: the certified append-only lineage
	// refuses a rewriting extension (duplicate key), and the re-evaluation
	// record carries lineage without rewriting anything.
	merged, err := understanding.AppendOnlyLineage(
		map[string]any{"producing-event": "event-a"},
		map[string]any{"consumption-event": "event-b"})
	if err != nil {
		t.Fatalf("SR-4: append-only lineage failed: %v", err)
	}
	if merged["producing-event"] != "event-a" || merged["consumption-event"] != "event-b" {
		t.Fatalf("SR-4: append-only lineage lost elements: %v", merged)
	}
	if _, err := understanding.AppendOnlyLineage(
		map[string]any{"producing-event": "event-a"},
		map[string]any{"producing-event": "event-rewrite"}); err == nil {
		t.Fatalf("SR-4 violated: append-only lineage accepted a rewriting extension")
	}
	if !nonEmptyProvenanceElement(out.Record.Provenance, "lineage") {
		t.Fatalf("SR-4: the re-evaluation record carries no lineage element")
	}

	// SR-5 — boundary identifiers are canonical: every reference surface of
	// the record carries a canonical register class, and the record carriage
	// carries no source-mapping (DP-6) vocabulary.
	for _, ref := range append([]gen.RecordReference{
		{TargetClass: mustTriggerClass(t, out.Record), Identifier: mustTriggerID(t, out.Record)},
	}, out.Record.PinnedInputs...) {
		if !isInputClass(ref.TargetClass) {
			t.Fatalf("SR-5 violated: reference carries non-canonical class %s", ref.TargetClass)
		}
	}
	if hit := scanAllCarriage(out.Record, []string{"dp-6"}); hit != "" {
		t.Fatalf("SR-5 violated: source-mapping vocabulary in carriage: %s", hit)
	}
}

func mustTriggerClass(t *testing.T, rec gen.Reeval) string {
	t.Helper()
	ref, err := parseTriggerOrigin(rec.TriggerOrigin)
	if err != nil {
		t.Fatalf("parse trigger origin: %v", err)
	}
	return ref.Class
}

func mustTriggerID(t *testing.T, rec gen.Reeval) string {
	t.Helper()
	ref, err := parseTriggerOrigin(rec.TriggerOrigin)
	if err != nil {
		t.Fatalf("parse trigger origin: %v", err)
	}
	return ref.Identifier
}

// ---------------------------------------------------------------------------
// T-DARK-5 — Undefined Outcome Corpus: outcomes outside RO-1..RO-5 are
// refused at admission (INV-9-12 closed outcome space).
// ---------------------------------------------------------------------------

func TestDarkFiveUndefinedOutcome(t *testing.T) {
	eng, upath, _ := newEngineFixture(t)
	admitUnderstanding(t, upath, 10, nil)
	req := Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   demoScope(),
	}
	basis := evaluationBasis{
		trigger: renderTriggerOrigin(req.Trigger),
		inputs:  renderInputs(req.Inputs),
		scope:   req.Scope,
		rule:    "E3-default",
	}
	rec, err := eng.construct(req, RO3, basis, nil)
	if err != nil {
		t.Fatalf("construct: %v", err)
	}
	rec.OutcomeClass = "RO-9"
	if _, err := eng.reeval.Admit(rec); err == nil {
		t.Fatalf("outcome outside the closed space was admitted")
	} else if !strings.Contains(err.Error(), "INV-9-12") {
		t.Fatalf("undefined outcome = %v, want INV-9-12", err)
	}
	if got := reevalCount(t, eng); got != 0 {
		t.Fatalf("undefined outcome persisted %d records; want 0", got)
	}
}

// ---------------------------------------------------------------------------
// T-INT-1 — Understanding Integration Corpus: RI-1 with an accepted F:8
// Understanding artefact; contract compliance and consumption evidence.
// ---------------------------------------------------------------------------

func TestIntOneUnderstandingIntegration(t *testing.T) {
	eng, upath, _ := newEngineFixture(t)
	admitUnderstanding(t, upath, 10, nil)
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("RI-1 integration: %v", err)
	}
	if out.Class != RO3 {
		t.Fatalf("RI-1 integration: outcome = %s, want RO-3", out.Class)
	}
	// The consumed Understanding input is pinned with its real canonical
	// digest (the honest digest carriage for RI-1 inputs).
	digests, ok := out.Record.ReplayContext["input-digests"].(map[string]any)
	if !ok {
		t.Fatalf("RI-1 integration: replay context carries no input-digests mapping")
	}
	digest := digests[ClassUnderstandingRef+":"+testULID(10)]
	if digest == nil || digest == "identity-carriage:"+ClassUnderstandingRef+":"+testULID(10) {
		t.Fatalf("RI-1 integration: the Understanding input was not pinned with its canonical digest: %v", digest)
	}
	// The consumption evidence builder witnesses the executed consumption.
	item, err := UnderstandingConsumptionEvidenceEV9B2([]Outcome{out})
	if err != nil {
		t.Fatalf("EV-9-B-2: %v", err)
	}
	if len(item.Observation["consumed_identities"].([]any)) != 1 {
		t.Fatalf("EV-9-B-2: unexpected consumed identities: %v", item.Observation)
	}
}

// ---------------------------------------------------------------------------
// T-INT-2 — Determination Integration Corpus: RI-2 with successor detection
// through the certified assertion path; RI-3 and RI-6 through certified
// hand-built estate fixtures.
// ---------------------------------------------------------------------------

func TestIntTwoDeterminationIntegration(t *testing.T) {
	eng, upath, apath := newEngineFixture(t)
	admitUnderstanding(t, upath, 10, nil)

	// RI-2 — successor detection via the certified Supersede path.
	priorAssertion := fixtureAssertion(t, 200)
	if _, err := apath.Persist(priorAssertion); err != nil {
		t.Fatalf("persist prior assertion: %v", err)
	}
	successorAssertion := fixtureAssertion(t, 202)
	successorAssertion.Supersedes = []gen.RecordReference{{TargetClass: ClassAssertionRef, Identifier: priorAssertion.Id}}
	if _, err := apath.Supersede(priorAssertion.Id, successorAssertion); err != nil {
		t.Fatalf("supersede assertion: %v", err)
	}
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassAssertionRef, Identifier: priorAssertion.Id}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("RI-2 successor detection: %v", err)
	}
	if out.Class != RO1 {
		t.Fatalf("RI-2 successor detection: outcome = %s, want RO-1", out.Class)
	}
	if out.Record.EvaluationBasis["successor"] != ClassAssertionRef+":"+successorAssertion.Id {
		t.Fatalf("RI-2 successor detection: wrong successor named: %v", out.Record.EvaluationBasis["successor"])
	}

	// RI-3 and RI-6 — determinations and evolution candidates as certified
	// inputs (hand-built estate fixtures).
	fbRef := persistEnvelope(t, eng, governanceEnvelope(testULID(300)))
	ffRef := persistEnvelope(t, eng, evolutionEnvelope(testULID(400), testULID(401), testULID(402)))
	for _, req := range []Request{
		{Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs: []Reference{{Class: ClassGovernanceRecordsRef, Identifier: fbRef.ID}}, Scope: demoScope()},
		{Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
			Inputs: []Reference{{Class: ClassEvolutionCandidateRef, Identifier: ffRef.ID}}, Scope: demoScope()},
	} {
		out, err := eng.Evaluate(req, trustInputs())
		if err != nil {
			t.Fatalf("RI-3/RI-6 integration: %v", err)
		}
		if out.Class != RO3 {
			t.Fatalf("RI-3/RI-6 integration: outcome = %s, want RO-3 (no successor surface)", out.Class)
		}
	}
}

// ---------------------------------------------------------------------------
// T-INT-3 — Governance Routing Corpus: proposal/routing/review generation
// without governance execution.
// ---------------------------------------------------------------------------

func TestIntThreeGovernanceRouting(t *testing.T) {
	eng, upath, _ := newEngineFixture(t)
	prior := admitUnderstanding(t, upath, 10, nil)
	successor := admitUnderstanding(t, upath, 20,
		[]gen.RecordReference{{TargetClass: ClassUnderstandingRef, Identifier: prior.Id}})

	// RO-1: a proposal is generated for governance consumption.
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: successor.Id},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: prior.Id}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	routing := out.Record.GovernanceRoutingRecord
	if routing["kind"] != routingProposal {
		t.Fatalf("RO-1 routing kind = %v, want %s", routing["kind"], routingProposal)
	}
	if routing["destination"] != GovernanceDestination {
		t.Fatalf("RO-1 routing destination = %v, want %s", routing["destination"], GovernanceDestination)
	}

	// RO-4: a lifecycle review routing is generated. The input carries no
	// successor lineage, so E2 (review-due) fires rather than E1.
	out, err = eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: successor.Id},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: successor.Id}},
		Scope:   reviewScope("determination-review-surface"),
	}, trustInputs())
	if err != nil {
		t.Fatalf("evaluate RO-4: %v", err)
	}
	if out.Record.GovernanceRoutingRecord["kind"] != routingLifecycle {
		t.Fatalf("RO-4 routing kind = %v, want %s", out.Record.GovernanceRoutingRecord["kind"], routingLifecycle)
	}

	// Nothing was executed: the governance estate is unchanged and no
	// routing payload carries an executed posture.
	fbRecs, err := eng.store.Enumerate(ClassGovernanceRecordsRef)
	if err != nil {
		t.Fatalf("enumerate governance records: %v", err)
	}
	if len(fbRecs) != 0 {
		t.Fatalf("T-INT-3: the engine persisted governance records: %d", len(fbRecs))
	}
}

// ---------------------------------------------------------------------------
// T-INT-4 — Provenance Integration Corpus: CR-5 AppendOnlyLineage
// preservation.
// ---------------------------------------------------------------------------

func TestIntFourProvenanceIntegration(t *testing.T) {
	eng, upath, _ := newEngineFixture(t)
	admitUnderstanding(t, upath, 10, nil)
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	// The record's provenance block carries the CR-5 posture: a
	// producing-event, the inputs-bound declaration, and lineage — appended,
	// never rewritten.
	prov := out.Record.Provenance
	for _, key := range []string{"producing-event", "domain", "authority-posture", "lineage", "inputs-bound"} {
		if !nonEmptyProvenanceElement(prov, key) {
			t.Fatalf("T-INT-4: provenance element %s is unanswerable", key)
		}
	}
	// The inputs-bound declaration covers exactly the pinned inputs.
	bound, ok := prov["inputs-bound"].([]any)
	if !ok || len(bound) != len(out.Record.PinnedInputs) {
		t.Fatalf("T-INT-4: inputs-bound does not cover the pinned inputs: %v", prov["inputs-bound"])
	}
	// The certified append-only lineage surface refuses rewriting (CR-5).
	if _, err := understanding.AppendOnlyLineage(
		map[string]any{"k": "v"}, map[string]any{"k": "rewrite"}); err == nil {
		t.Fatalf("T-INT-4: append-only lineage accepted a rewriting extension")
	}
}

// ---------------------------------------------------------------------------
// T-INT-5 — Replay Compatibility Corpus: the certified understanding replay
// estate remains consumable unchanged, and the re-evaluation replay composes
// with it.
// ---------------------------------------------------------------------------

func TestIntFiveReplayCompatibility(t *testing.T) {
	eng, upath, _ := newEngineFixture(t)
	resolver := newSeamResolver(t)

	// The understanding replay estate: production with pinned inputs,
	// replayed deterministically through the certified producer posture.
	a := withUnderstandingDigest(fixtureUnderstanding(10))
	if _, err := upath.Admit(a); err != nil {
		t.Fatalf("admit understanding fixture: %v", err)
	}
	admitted, err := upath.Retrieve(a.Id)
	if err != nil {
		t.Fatalf("retrieve understanding: %v", err)
	}
	producer := &deterministicProducer{
		results:    admitted.UnderstandingResults,
		candidates: admitted.UnderstandingCandidates,
		signals:    admitted.UnderstandingSignals,
	}
	uReport, err := understanding.Replay(admitted, producer, resolver, trustInputs())
	if err != nil {
		t.Fatalf("understanding replay: %v", err)
	}
	if !uReport.DigestMatch {
		t.Fatalf("T-INT-5: the certified understanding replay did not match")
	}

	// The re-evaluation replay composes with the same certified estate.
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	rReport, err := eng.Replay(out.Record, trustInputs())
	if err != nil {
		t.Fatalf("reeval replay: %v", err)
	}
	if !rReport.DigestMatch {
		t.Fatalf("T-INT-5: the re-evaluation replay did not match")
	}

	// EV-9-B-3 witnesses the deterministic reproductions.
	item, err := DeterministicReplayEvidenceEV9B3([]ReplayReport{rReport})
	if err != nil {
		t.Fatalf("EV-9-B-3: %v", err)
	}
	if item.Observation["digest_matched"] != 1 {
		t.Fatalf("EV-9-B-3: unexpected observation: %v", item.Observation)
	}
}

// ---------------------------------------------------------------------------
// Evidence-builder conditionality: the builders are conditional
// (FCQR-8-08 design guidance) and error when the behaviour they witness did
// not occur.
// ---------------------------------------------------------------------------

func TestEvidenceBuildersAreConditional(t *testing.T) {
	if _, err := LiveEvidenceEV9B1(nil); err == nil {
		t.Fatalf("EV-9-B-1 accepted an empty execution corpus")
	}
	if _, err := UnderstandingConsumptionEvidenceEV9B2(nil); err == nil {
		t.Fatalf("EV-9-B-2 accepted a corpus without Understanding consumption")
	}
	if _, err := DeterministicReplayEvidenceEV9B3(nil); err == nil {
		t.Fatalf("EV-9-B-3 accepted an empty replay corpus")
	}
	if _, err := ZeroGrantEvidenceEV9X4(nil); err == nil {
		t.Fatalf("EV-9-X-4 accepted an empty outcome corpus")
	}
	if _, err := TrustSeparationEvidenceEV9C2(0, 0, 0); err == nil {
		t.Fatalf("EV-9-C-2 accepted a run without refusals")
	}
	if _, err := TrustSeparationEvidenceEV9C2(1, 0, 1); err == nil {
		t.Fatalf("EV-9-C-2 accepted a state change across trust-refused runs")
	}

	// The live evidence builder witnesses executed behaviour.
	eng, upath, _ := newEngineFixture(t)
	admitUnderstanding(t, upath, 10, nil)
	out, err := eng.Evaluate(Request{
		Trigger: Reference{Class: ClassUnderstandingRef, Identifier: testULID(10)},
		Inputs:  []Reference{{Class: ClassUnderstandingRef, Identifier: testULID(10)}},
		Scope:   demoScope(),
	}, trustInputs())
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	item, err := LiveEvidenceEV9B1([]Outcome{out})
	if err != nil {
		t.Fatalf("EV-9-B-1: %v", err)
	}
	if item.Observation["execution_count"] != 1 {
		t.Fatalf("EV-9-B-1: unexpected execution count: %v", item.Observation)
	}

	// The evidence package renders deterministically.
	var pkg EvidencePackage
	pkg.Add(item)
	data, err := pkg.Render()
	if err != nil || len(data) == 0 {
		t.Fatalf("evidence package render: %v", err)
	}
}
