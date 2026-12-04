package operator

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/understandingevent"
	"gopkg.in/yaml.v3"
)

// WS-B-2 M-B2-4 verification estate (operator half). The engram craft
// provider surfaces were realised with the WS-B-2 attribution subsystem;
// this suite pins the M-B2-4 evidence requirements explicitly: provider
// identity and determinism profile are recorded as craft provenance
// (DP-ID-C — provenance only, never authority), appear nowhere outside the
// Provenance mapping, and the craft provenance stays intact alongside
// event↔replay provider equivalence (RAT-B2-4 / RAT-B2-4A).

// RAT-B2-4 (operator surface): the crafted engram records provider identity
// and determinism profile in its Provenance mapping, and a whole-object scan
// confirms those values appear only under Provenance — never Authority,
// Attribution, Metadata or Lineage.
func TestMB24ProviderProvenanceRecorded(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the declared event reference must resolve —
	// persist the producing event first.
	ec := completedAttributedEvent(t, "ue-prov-001")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-prov-001", Name: "Provider provenance engram", UnderstandingEvent: "ue-prov-001",
	}))
	if err != nil {
		t.Fatalf("craft provider-provenance engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve provider-provenance engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	prov, ok := m["Provenance"].(map[string]any)
	if !ok {
		t.Fatalf("engram Provenance is not a mapping: %v", m["Provenance"])
	}
	if got, _ := prov["Provider Identity"].(string); got != "provider-lattice" {
		t.Fatalf("Provenance[Provider Identity] = %q, want provider-lattice (RAT-B2-4)", got)
	}
	if got, _ := prov["Determinism Profile"].(string); got != "deterministic-replay" {
		t.Fatalf("Provenance[Determinism Profile] = %q, want deterministic-replay (RAT-B2-4)", got)
	}

	// Whole-object scan: the provider value appears exactly once in the
	// stored document — under Provenance[Provider Identity] — and the
	// determinism value exactly once under Provenance[Determinism Profile].
	full, err := yaml.Marshal(m)
	if err != nil {
		t.Fatalf("marshal engram document: %v", err)
	}
	fullDoc := string(full)
	for _, probe := range []string{"provider-lattice", "deterministic-replay"} {
		if n := strings.Count(fullDoc, probe); n != 1 {
			t.Fatalf("value %q appears %d times in the stored document, want exactly 1 (provenance-only carriage)", probe, n)
		}
	}
	if !strings.Contains(fullDoc, "Provenance") {
		t.Fatal("stored document does not carry a Provenance mapping")
	}

	// Explicit leak check on the named non-provenance surfaces.
	for _, name := range []string{"Authority", "Attribution", "Metadata", "Lineage"} {
		v, present := m[name]
		if !present || v == nil {
			continue
		}
		rendered := fmt.Sprintf("%v", v)
		if strings.Contains(rendered, "provider-lattice") || strings.Contains(rendered, "deterministic-replay") {
			t.Fatalf("provider value leaked into the %q mapping (DP-ID-C provenance-only violation): %v", name, v)
		}
	}
}

// RAT-B2-4A (operator surface): an engram crafted against a real persisted
// Understanding Event keeps its own craft provider provenance while the
// producing event's provider identity and determinism profile survive
// resolve and replay unchanged. The craft request values are intentionally
// distinct from the event's execution values — the engram's provenance
// describes its own craft, never the event's execution provider.
func TestMB24ProviderReplayCraftProvenance(t *testing.T) {
	// The producing Understanding Event, persisted through its own event
	// layer into the session's estate — FF-4 (WS-B-5 M-B5-6) requires the
	// engram craft's declared event reference to resolve in that estate.
	s := openTestSession(t)
	const eventID = "fa-understanding-event-410"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}

	// The craft against that event in the operator layer.
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-prov-replay", Name: "Provider replay engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft provider-replay engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve provider-replay engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)
	prov, ok := m["Provenance"].(map[string]any)
	if !ok {
		t.Fatalf("engram Provenance is not a mapping: %v", m["Provenance"])
	}
	if got, _ := prov["Provider Identity"].(string); got != "provider-lattice" {
		t.Fatalf("craft provider provenance lost: Provenance[Provider Identity] = %q (RAT-B2-4A)", got)
	}
	if got, _ := prov["Determinism Profile"].(string); got != "deterministic-replay" {
		t.Fatalf("craft determinism provenance lost: Provenance[Determinism Profile] = %q (RAT-B2-4A)", got)
	}

	// Event ↔ replay provider equivalence: the resolved record and the
	// replay-loaded inputs carry identical provider identity and determinism
	// profile, and both are the event's execution values, not the craft's.
	got, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("resolve producing event: %v", err)
	}
	inputs, err := understandingevent.ReplayLoad(s.Store, eventID)
	if err != nil {
		t.Fatalf("replay load producing event: %v", err)
	}
	if !reflect.DeepEqual(inputs.UnderstandingProvider, got.UnderstandingProvider) {
		t.Fatalf("replay provider identity diverged (RAT-B2-4A): %v vs %v", inputs.UnderstandingProvider, got.UnderstandingProvider)
	}
	if !reflect.DeepEqual(inputs.DeterminismProfile, got.DeterminismProfile) {
		t.Fatalf("replay determinism profile diverged (RAT-B2-4A): %v vs %v", inputs.DeterminismProfile, got.DeterminismProfile)
	}
	if got.UnderstandingProvider["provider"] != "test-provider" {
		t.Fatalf("producing event provider identity = %v, want the event's own execution provider", got.UnderstandingProvider)
	}
	if got.DeterminismProfile["profile"] != "deterministic-lens-chain" {
		t.Fatalf("producing event determinism profile = %v, want the event's own execution profile", got.DeterminismProfile)
	}
}
