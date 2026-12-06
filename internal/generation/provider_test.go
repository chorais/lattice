// RS-9 Provider Execution verification suite: the provider boundaries of the
// WS-D generation runtime (ECOS-F:15 WS-D;
// AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-01 §4/§6), under the
// Authority execution posture of AUTHORITY-ECOS-F-15-WS-D-RS7-RS8-DISPOSITION-01
// §8 — deterministic and local implementations only, Real-LLM hold in force.
//
// Covered: the golden execution posture (RAT-D-G3 — provider provenance
// preserved, lineage pinned, deterministic digest, ratified event carriage),
// the nil-intent floors (RS-9 consumes RS-7/RS-8/RS-4 exactly as produced),
// the disclosed provider-failure posture (nothing fabricated), the disclosed
// empty-result posture (RAT-D-D3) and the provider-authority refusal
// (RAT-D-F1 posture).
package generation

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/perspective"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// resolveGenerationIntent resolves the full generation intent over a real
// perspective chain: RS-4 working set, RS-7 goal, RS-8 strategy — the pinned
// request ExecuteProvider consumes.
func resolveGenerationIntent(t *testing.T, id, goal string) (store.Store, *perspective.WorkingSet, *ResolvedReasoningGoal, *ResolvedStrategy) {
	t.Helper()
	provider := openProvider(t)
	craftPerspective(t, provider, basePerspective(id, map[string]any{"note": "Configuration"}))
	exec, ws, ev := chainOf(t, provider, id, goal)
	le := executeLens(t, provider, goal, ws, exec, ev)
	s := synthesiseLens(t, le, ev)
	g, err := ResolveReasoningGoal(s)
	if err != nil {
		t.Fatalf("resolve reasoning goal: %v", err)
	}
	strategy, err := ResolveStrategy(g, testStrategyDeclaration())
	if err != nil {
		t.Fatalf("resolve strategy: %v", err)
	}
	return provider, ws, g, strategy
}

// stubProvider is a declared provider with pre-set behaviour for the refusal
// and disclosure postures.
type stubProvider struct {
	key     string
	version string
	posture string
	out     ProviderOutput
	err     error
}

func (p *stubProvider) Key() string     { return p.key }
func (p *stubProvider) Version() string { return p.version }
func (p *stubProvider) Posture() string { return p.posture }
func (p *stubProvider) Execute(req ProviderRequest) (ProviderOutput, error) {
	if p.err != nil {
		return ProviderOutput{}, p.err
	}
	return p.out, nil
}

// TestRS9ProviderExecutionGolden — Golden G3: provider execution over the
// pinned intent and admitted estate preserves provider provenance (identity,
// version, posture), pins the RS-7/RS-8/RS-4 lineage, is deterministic
// (identical intent and estate, identical digest — UR-F3), and enters the
// Understanding Event only through the ratified constructor (RAT-D-G3). The
// execution writes nothing to the estate (conditions, not records).
func TestRS9ProviderExecutionGolden(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-golden", "realise understanding generation")
	echo := NewEchoProvider("generation-echo", "v1")

	x, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute provider: %v", err)
	}
	if x.ProviderKey != "generation-echo" || x.ProviderVersion != "v1" || x.Posture == "" {
		t.Fatalf("provider provenance not preserved: %s/%s/%s", x.ProviderKey, x.ProviderVersion, x.Posture)
	}
	if x.GoalDigest != g.Digest || x.StrategyDigest != s.Digest || x.WorkingSetDigest != ws.Digest {
		t.Fatalf("execution lineage unpinned: %s/%s/%s", x.GoalDigest, x.StrategyDigest, x.WorkingSetDigest)
	}
	if x.RequestedBy != "requested-by" || x.ExecutedBy != "executed-by" || x.KnowledgeState == "" {
		t.Fatalf("execution attribution incomplete: %+v", x)
	}
	if x.Result == nil || x.Result.Digest == "" {
		t.Fatalf("execution carries no validated result")
	}

	// Determinism: identical intent and estate reproduce a byte-identical
	// execution.
	x2, err := ExecuteProvider(echo, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("re-execute provider: %v", err)
	}
	if x2.Digest != x.Digest || x2.Result.Digest != x.Result.Digest {
		t.Fatalf("provider execution is not deterministic: %s vs %s", x2.Digest, x.Digest)
	}

	// Ratified carriage into a Understanding Event (RAT-D-G3).
	e, err := understandingevent.NewEvent("fa-understanding-event-d-p-golden")
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	e, err = CarryProviderExecution(e, x)
	if err != nil {
		t.Fatalf("carry provider execution: %v", err)
	}
	for k, v := range x.Carriage() {
		if e.UnderstandingProvider[k] != v {
			t.Fatalf("carried provider key %q diverges: %v vs %v", k, e.UnderstandingProvider[k], v)
		}
	}
	if e.UnderstandingProvider["Result Digest"] != x.Result.Digest {
		t.Fatalf("carried execution does not pin the validated result")
	}

	// Nil execution refuses typed — nothing empty is carried.
	_, err = CarryProviderExecution(e, nil)
	wantET1(t, err, "nil provider execution carriage")

	// Conditions, not records: the estate is untouched.
	assertNoEstateWrites(t, providerStore)
}

// TestRS9NilIntentFloors — provider execution requires the declared provider
// and the pinned intent; RS-9 consumes RS-7/RS-8/RS-4 exactly as produced and
// never defaults a component (RAT-D-I2 posture).
func TestRS9NilIntentFloors(t *testing.T) {
	_, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-floors", "realise understanding generation")
	echo := NewEchoProvider("generation-echo", "v1")

	_, err := ExecuteProvider(nil, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	wantET1(t, err, "nil provider")

	_, err = ExecuteProvider(echo, ProviderRequest{})
	wantET1(t, err, "nil request components")
}

// TestRS9ProviderFailureDisclosed — a failing provider is a disclosed
// failure: the typed error propagates and nothing is fabricated over it
// (RAT-D-D3 lineage).
func TestRS9ProviderFailureDisclosed(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-failure", "realise understanding generation")
	stub := &stubProvider{
		key: "generation-stub", version: "v1",
		posture: "Stub (disclosed failure posture)",
		err:     store.ET1("stub-provider", "", "Failure", "the provider failed deterministically"),
	}
	x, err := ExecuteProvider(stub, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err == nil || x != nil {
		t.Fatalf("provider failure not propagated: %+v", x)
	}
	if !store.IsET1(err) || !strings.Contains(err.Error(), "failed deterministically") {
		t.Fatalf("provider failure not disclosed typed: %v", err)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS9EmptyResultDisclosed — a provider whose result interprets nothing
// yields a disclosed empty Understanding Result: no proposal is fabricated
// over it (RAT-D-D3).
func TestRS9EmptyResultDisclosed(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-empty", "realise understanding generation")
	stub := &stubProvider{
		key: "generation-stub", version: "v1",
		posture: "Stub (disclosed empty posture)",
		out:     emptyOutput(),
	}
	x, err := ExecuteProvider(stub, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	if err != nil {
		t.Fatalf("execute empty provider: %v", err)
	}
	if !x.Result.Empty() {
		t.Fatalf("empty execution not disclosed as empty")
	}
	if !strings.Contains(x.Result.ValidationOutcome, "empty interpretation (disclosed") {
		t.Fatalf("empty posture not disclosed: %q", x.Result.ValidationOutcome)
	}
	assertNoEstateWrites(t, providerStore)
}

// TestRS9ProviderAuthorityRefused — a provider attempting to create
// authority through a reserved governance surface is refused; providers
// never govern (WS-D-UR-01 UR-2; RAT-D-F1 posture).
func TestRS9ProviderAuthorityRefused(t *testing.T) {
	providerStore, ws, g, s := resolveGenerationIntent(t, "fa-perspective-d-p-authority", "realise understanding generation")
	out := emptyOutput()
	out.ConfidenceRecommendations = []ProviderConfidenceRecommendation{
		{Key: "Canonical Confidence", Recommendation: "0.99"},
	}
	stub := &stubProvider{
		key: "generation-stub", version: "v1",
		posture: "Stub (authority-attempt posture)",
		out:     out,
	}
	_, err := ExecuteProvider(stub, ProviderRequest{Goal: g, Strategy: s, WorkingSet: ws})
	wantET1(t, err, "provider authority attempt")
	if !strings.Contains(err.Error(), "RAT-D-F1") {
		t.Fatalf("authority refusal does not name the posture: %v", err)
	}
	assertNoEstateWrites(t, providerStore)
}
