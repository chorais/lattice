package understandingevent

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

// WS-B-2 M-B2-4 verification estate (event half). The Understanding Event
// provider surfaces were realised across WS-B-4 (M-B4-1..M-B4-5); this suite
// pins the M-B2-4 evidence requirements explicitly: provider identity and
// determinism profile are provenance-only carriage (DP-ID-C — never
// authority), persist through every certified provider, and survive replay
// unchanged (RAT-B2-4 / RAT-B2-4A).

const (
	mb24ProviderValue  = "test-provider"
	mb24ProfileValue   = "deterministic-lens-chain"
	mb24ProviderKey    = "Understanding Provider"
	mb24DeterminismKey = "Determinism Profile"
)

// runMB24ProviderSuite executes the M-B2-4 event-half suite against one
// certified provider.
func runMB24ProviderSuite(t *testing.T, h persistenceHarness) {
	t.Helper()

	const id = "fa-understanding-event-510"
	ec := attributedProviderEvent(t, id)

	// RAT-B2-4: the provider identity and determinism profile persist.
	if _, err := Persist(h.primary, ec, registerRev); err != nil {
		t.Fatalf("persist provider-carriage event: %v", err)
	}

	reloaded := h.reload(t)
	got, err := Resolve(reloaded, id)
	if err != nil {
		t.Fatalf("resolve provider-carriage event after reload: %v", err)
	}
	if got.UnderstandingProvider["provider"] != mb24ProviderValue {
		t.Fatalf("provider identity lost across persistence: %v", got.UnderstandingProvider)
	}
	if got.DeterminismProfile["profile"] != mb24ProfileValue {
		t.Fatalf("determinism profile lost across persistence: %v", got.DeterminismProfile)
	}

	// DP-ID-C / RAT-B2-4: the provider value appears exactly once in the
	// rendered envelope — inside the Understanding Provider block, and the
	// determinism value exactly once inside the Determinism Profile block.
	// Any second occurrence would mean provider values leaking into other
	// carriage surfaces.
	doc, err := RenderEnvelope(got, registerRev)
	if err != nil {
		t.Fatalf("render envelope: %v", err)
	}
	document := string(doc)
	if n := strings.Count(document, mb24ProviderValue); n != 1 {
		t.Fatalf("provider identity value appears %d times in the envelope, want exactly 1 (provenance-only carriage)", n)
	}
	if n := strings.Count(document, mb24ProfileValue); n != 1 {
		t.Fatalf("determinism profile value appears %d times in the envelope, want exactly 1 (provenance-only carriage)", n)
	}
	if !strings.Contains(document, mb24ProviderKey) || !strings.Contains(document, mb24DeterminismKey) {
		t.Fatalf("envelope does not carry the %s / %s blocks", mb24ProviderKey, mb24DeterminismKey)
	}

	// Struct-level sweep: no carriage surface other than the two provider
	// mappings carries the provider or determinism values.
	for name, m := range map[string]map[string]any{
		"Attribution":            got.Attribution,
		"Provenance":             got.Provenance,
		"Replay Metadata":        got.ReplayMetadata,
		"Metadata":               got.Metadata,
		"Conflict Record":        got.ConflictRecord,
		"Reasoning Goal":         got.ReasoningGoal,
		"Understanding Strategy": got.UnderstandingStrategy,
	} {
		if m == nil {
			continue
		}
		if name == mb24ProviderKey || name == mb24DeterminismKey {
			continue
		}
		rendered := fmt.Sprintf("%v", m)
		if strings.Contains(rendered, mb24ProviderValue) || strings.Contains(rendered, mb24ProfileValue) {
			t.Fatalf("provider/determinism value leaked into the %s mapping (DP-ID-C provenance-only violation): %v", name, m)
		}
	}
	for _, slice := range [][]map[string]any{got.LensChain, got.SignalCarriage} {
		for _, entry := range slice {
			rendered := fmt.Sprintf("%v", entry)
			if strings.Contains(rendered, mb24ProviderValue) || strings.Contains(rendered, mb24ProfileValue) {
				t.Fatalf("provider/determinism value leaked into list carriage (DP-ID-C provenance-only violation): %v", entry)
			}
		}
	}

	// RAT-B2-4A: replay load returns the same provider identity and
	// determinism profile as the persisted record, with the execution
	// identity carried in replay attribution.
	inputs, err := ReplayLoad(h.primary, id)
	if err != nil {
		t.Fatalf("replay load provider-carriage event: %v", err)
	}
	if !reflect.DeepEqual(inputs.UnderstandingProvider, got.UnderstandingProvider) {
		t.Fatalf("replay provider identity diverged (RAT-B2-4A): %v vs %v", inputs.UnderstandingProvider, got.UnderstandingProvider)
	}
	if !reflect.DeepEqual(inputs.DeterminismProfile, got.DeterminismProfile) {
		t.Fatalf("replay determinism profile diverged (RAT-B2-4A): %v vs %v", inputs.DeterminismProfile, got.DeterminismProfile)
	}
	if got, _ := inputs.Attribution.Record()["Executed By"].(string); got != "understanding-runtime" {
		t.Fatalf("replay attribution does not carry the execution identity: %v (RAT-B2-4A)", inputs.Attribution)
	}
}

// TestMB24ProviderProvenanceEquivalence runs the M-B2-4 event-half suite
// against each certified provider.
func TestMB24ProviderProvenanceEquivalence(t *testing.T) {
	for _, name := range []string{"filesystem", "sqlite", "postgres"} {
		name := name
		t.Run(name, func(t *testing.T) {
			runMB24ProviderSuite(t, openPersistenceHarness(t, name))
		})
	}
}
