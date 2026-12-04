package understandingevent

import (
	"reflect"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// WS-B-2 M-B2-2 verification estate (event half). The Understanding Event
// DP-ID-E attribution estate was realised across WS-B-4 (M-B4-1..M-B4-5);
// this suite pins the M-B2-2 evidence requirements explicitly: persist,
// reload, replay and equality across all six attribution surfaces, plus
// immutability and refusal postures.

// attributedProviderEvent assembles a completed event carrying the full
// DP-ID-E set with provider identity and determinism profile.
func attributedProviderEvent(t *testing.T, id string) gen.UnderstandingEvent {
	t.Helper()
	e := mustEvent(t)
	e.Id = id
	ec, err := Complete(e)
	if err != nil {
		t.Fatalf("complete event %s: %v", id, err)
	}
	return ec
}

// runMB22AttributionSuite executes the M-B2-2 event-half suite against one
// certified provider.
func runMB22AttributionSuite(t *testing.T, h persistenceHarness) {
	t.Helper()

	const id = "fa-understanding-event-500"
	ec := attributedProviderEvent(t, id)
	if err := attributionRoles(ec.Attribution).Validate(); err != nil {
		t.Fatalf("completed event carries an incomplete DP-ID-E role set: %v", err)
	}

	// ER-A1 / RAT-B2-2-1..6: every mandatory attribution field persists.
	ref, err := Persist(h.primary, ec, registerRev)
	if err != nil {
		t.Fatalf("persist attributed event: %v", err)
	}
	if ref.ID != id {
		t.Fatalf("persist ref = %s, want %s", ref.String(), id)
	}

	reloaded := h.reload(t)
	got, err := Resolve(reloaded, id)
	if err != nil {
		t.Fatalf("resolve attributed event after reload: %v", err)
	}
	wantAttr := fullAttribution.Record()
	if !reflect.DeepEqual(got.Attribution, wantAttr) {
		t.Fatalf("persisted attribution = %v, want %v (RAT-B2-2-1..4)", got.Attribution, wantAttr)
	}
	if len(got.UnderstandingProvider) == 0 {
		t.Fatalf("provider identity lost across persistence (RAT-B2-2-5)")
	}
	if len(got.DeterminismProfile) == 0 {
		t.Fatalf("determinism profile lost across persistence (RAT-B2-2-6)")
	}

	// ER-A3 / RAT-B2-2-7/8: provider identity and determinism profile
	// survive replay loading unchanged.
	inputs, err := ReplayLoad(h.primary, id)
	if err != nil {
		t.Fatalf("replay load attributed event: %v", err)
	}
	if !reflect.DeepEqual(inputs.Attribution.Record(), wantAttr) {
		t.Fatalf("replay attribution = %v, want %v (RAT-B2-2-11)", inputs.Attribution.Record(), wantAttr)
	}
	if !reflect.DeepEqual(inputs.UnderstandingProvider, got.UnderstandingProvider) {
		t.Fatalf("replay provider identity diverged (RAT-B2-2-7): %v vs %v", inputs.UnderstandingProvider, got.UnderstandingProvider)
	}
	if !reflect.DeepEqual(inputs.DeterminismProfile, got.DeterminismProfile) {
		t.Fatalf("replay determinism profile diverged (RAT-B2-2-8): %v vs %v", inputs.DeterminismProfile, got.DeterminismProfile)
	}

	// ER-A2: provider identity is immutable once the RS-12 boundary has
	// passed — post-completion mutation is a typed refusal, never a write.
	mutated, err := WithUnderstandingProvider(ec, map[string]any{"provider": "replaced"})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("post-completion provider mutation succeeded or is untyped: %v", err)
	}
	var _ = mutated
	_, err = WithDeterminismProfile(ec, map[string]any{"profile": "replaced"})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("post-completion determinism mutation succeeded or is untyped: %v", err)
	}

	// ER-A4: anonymous execution is refused at the attribution validation
	// layer — every DP-ID-E role is mandatory, fail closed and typed.
	anonymous := Attribution{}
	if err := anonymous.Validate(); err == nil || !store.IsET1(err) {
		t.Fatalf("anonymous attribution accepted or untyped: %v", err)
	}
	partial := Attribution{RequestedBy: "requested-by-principal", ExecutedBy: "understanding-runtime"}
	if err := partial.Validate(); err == nil || !store.IsET1(err) {
		t.Fatalf("partially attributed execution accepted or untyped: %v", err)
	}
}

// TestMB22AttributionProviderEquivalence runs the M-B2-2 event-half suite
// against each certified provider.
func TestMB22AttributionProviderEquivalence(t *testing.T) {
	for _, name := range []string{"filesystem", "sqlite", "postgres"} {
		name := name
		t.Run(name, func(t *testing.T) {
			runMB22AttributionSuite(t, openPersistenceHarness(t, name))
		})
	}
}
