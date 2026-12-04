package operator

// WS-B-4 M-B4-6 Runtime Cutover Complete — legacy craft-path retirement
// (IMP-D7; RAT-B4-7 / B4-E2E-7). Before the cutover, the operator engram
// craft path was the last active execution path emitting the retired
// placeholder identity fa-understanding-event-000. The cutover makes a
// real Understanding Event reference mandatory for engram craft (DP-UE-F:
// no Understanding Event = no Engram), refuses the retired identity
// explicitly (DP-UE-E) and makes retirement tombstones carry the retired
// record's own recorded event reference — real event references only, no
// legacy path executed.

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
	"gopkg.in/yaml.v3"
)

// cutoverEventRef is the real Understanding Event identity used by the
// cutover suite. The reference must resolve in the session estate (FF-4
// typed refusal, WS-B-5 M-B5-6 disposition) — the requirement is a real,
// resolvable event identity, never the retired placeholder.
const cutoverEventRef = "ue-cutover-001"

// persistCutoverEvent persists the cutover suite's producing event into the
// session estate through the event layer (FF-4, WS-B-5 M-B5-6).
func persistCutoverEvent(t *testing.T, s *Session) {
	t.Helper()
	ec := completedAttributedEvent(t, cutoverEventRef)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist cutover event: %v", err)
	}
}

// decodeEngramEvent extracts the Understanding Event reference from a
// stored engram document.
func decodeEngramEvent(t *testing.T, doc []byte) (targetClass, identifier string) {
	t.Helper()
	var probe struct {
		Object engramObject `yaml:"object"`
	}
	if err := yaml.Unmarshal(doc, &probe); err != nil {
		t.Fatalf("decode engram document: %v", err)
	}
	return probe.Object.UnderstandingEvent.TargetClass, probe.Object.UnderstandingEvent.Identifier
}

// TestMB46EngramCraftRequiresRealUnderstandingEvent proves the craft path
// refuses both the absent and the retired placeholder event references and
// accepts a real one (RAT-B4-7: no placeholder event id used; real Event id
// only).
func TestMB46EngramCraftRequiresRealUnderstandingEvent(t *testing.T) {
	s := openTestSession(t)
	persistCutoverEvent(t, s)

	t.Run("absent refused", func(t *testing.T) {
		_, err := s.Create(ClassEngram, CreateRequest{ID: "eng-cutover-absent", Name: "No event"})
		if err == nil {
			t.Fatalf("engram craft without an Understanding Event reference succeeded (DP-UE-F violation)")
		}
		if !strings.Contains(err.Error(), "DP-UE-F") {
			t.Fatalf("refusal does not disclose DP-UE-F: %v", err)
		}
		if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: "eng-cutover-absent"}); present {
			t.Fatalf("refused engram was persisted")
		}
	})

	t.Run("placeholder refused", func(t *testing.T) {
		_, err := s.Create(ClassEngram, CreateRequest{ID: "eng-cutover-ph", Name: "Placeholder", UnderstandingEvent: understandingevent.PlaceholderIdentity})
		if err == nil {
			t.Fatalf("engram craft with the retired placeholder succeeded (DP-UE-E violation)")
		}
		if !strings.Contains(err.Error(), understandingevent.PlaceholderIdentity) || !strings.Contains(err.Error(), "DP-UE-E") {
			t.Fatalf("refusal does not disclose the retired placeholder: %v", err)
		}
		if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: "eng-cutover-ph"}); present {
			t.Fatalf("refused engram was persisted")
		}
	})

	t.Run("real event accepted", func(t *testing.T) {
		ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{ID: "eng-cutover-real", Name: "Real event", UnderstandingEvent: cutoverEventRef}))
		if err != nil {
			t.Fatalf("engram craft with a real event reference: %v", err)
		}
		if ref.ID != "eng-cutover-real" {
			t.Fatalf("created ref %v is not the requested identity", ref)
		}
		st, err := s.Status(ClassEngram, "eng-cutover-real")
		if err != nil || !st.Found {
			t.Fatalf("status of crafted engram: found %v err %v", st.Found, err)
		}
		stored, err := s.Store.Retrieve(ref)
		if err != nil {
			t.Fatalf("retrieve crafted engram: %v", err)
		}
		targetClass, identifier := decodeEngramEvent(t, stored)
		if targetClass != "FA-UNDERSTANDING-EVENT" || identifier != cutoverEventRef {
			t.Fatalf("crafted engram carries event reference %s/%s, want FA-UNDERSTANDING-EVENT/%s", targetClass, identifier, cutoverEventRef)
		}
	})
}

// TestMB46EngramTombstoneCarriesRealEventReference proves the retirement
// path executed no legacy emission: the tombstone carries the retired
// record's own recorded event reference (provenance preserved, never
// fabricated, never the placeholder), and non-engram retirement is
// unaffected by the signature change.
func TestMB46EngramTombstoneCarriesRealEventReference(t *testing.T) {
	s := openTestSession(t)
	persistCutoverEvent(t, s)

	if _, err := s.Create(ClassEngram, attributedRequest(CreateRequest{ID: "eng-cutover-ret", Name: "To retire", UnderstandingEvent: cutoverEventRef})); err != nil {
		t.Fatalf("engram create: %v", err)
	}
	tombRef, err := s.Retire(ClassEngram, "eng-cutover-ret")
	if err != nil {
		t.Fatalf("engram retire: %v", err)
	}
	st, err := s.Status(ClassEngram, "eng-cutover-ret")
	if err != nil || !st.Found || st.State != "RETIRED" {
		t.Fatalf("retired engram state: %q found %v err %v", st.State, st.Found, err)
	}
	stored, err := s.Store.Retrieve(tombRef)
	if err != nil {
		t.Fatalf("retrieve tombstone: %v", err)
	}
	targetClass, identifier := decodeEngramEvent(t, stored)
	if targetClass != "FA-UNDERSTANDING-EVENT" || identifier != cutoverEventRef {
		t.Fatalf("tombstone carries event reference %s/%s, want the retired record's own FA-UNDERSTANDING-EVENT/%s", targetClass, identifier, cutoverEventRef)
	}
	if identifier == understandingevent.PlaceholderIdentity {
		t.Fatalf("tombstone carries the retired placeholder")
	}
	// WS-B-5 M-B5-5 (CA-25-1/CA-25-4): the tombstone also carries the
	// retired record's own recorded Perspective Contributor and Source
	// Knowledge references — provenance preserved, never substituted by
	// the retired corpus placeholders.
	tm := decodeEngramDocument(t, stored)
	tc0, ok := tm["Perspective Contributors"].([]any)
	if !ok || len(tc0) != 1 {
		t.Fatalf("tombstone perspective contributors: %v (CA-25-4)", tm["Perspective Contributors"])
	}
	c0, _ := tc0[0].(map[string]any)
	if got, _ := c0["identifier"].(string); got != "test-perspective-811" {
		t.Fatalf("tombstone perspective contributor = %q, want the retired record's recorded reference test-perspective-811 (CA-25-4)", got)
	}
	tk, ok := tm["Source Knowledge"].([]any)
	if !ok || len(tk) != 1 {
		t.Fatalf("tombstone source knowledge: %v (CA-25-4)", tm["Source Knowledge"])
	}
	k0, _ := tk[0].(map[string]any)
	if got, _ := k0["identifier"].(string); got != "test-assertion-811" {
		t.Fatalf("tombstone source knowledge = %q, want the retired record's recorded reference test-assertion-811 (CA-25-4)", got)
	}
	if got, _ := c0["identifier"].(string); got == "fa-perspective-000" {
		t.Fatalf("tombstone carries the retired corpus default (CA-25-1)")
	}

	// Non-engram retirement is unaffected (the tombstone signature change
	// must not regress DEL-1..4 for the other families).
	if _, err := s.Create(ClassPerspective, CreateRequest{ID: "persp-cutover-ret", Purpose: "To retire"}); err != nil {
		t.Fatalf("perspective create: %v", err)
	}
	if _, err := s.Retire(ClassPerspective, "persp-cutover-ret"); err != nil {
		t.Fatalf("perspective retire: %v", err)
	}

	// WS-B-5 M-B5-5 (CA-25-1): an engram tombstone without recorded
	// lineage references is refused — provenance is never substituted.
	if _, err := CraftTombstone(s.Revision(), ClassEngram, "eng-tomb-noref", "eng-anywhere", cutoverEventRef, "", ""); err == nil || !store.IsET1(err) {
		t.Fatalf("engram tombstone without recorded refs is not a typed ET-1 refusal: %v (CA-25-1)", err)
	}
	pst, err := s.Status(ClassPerspective, "persp-cutover-ret")
	if err != nil || !pst.Found || pst.State != "RETIRED" {
		t.Fatalf("retired perspective state: %q found %v err %v", pst.State, pst.Found, err)
	}
}
