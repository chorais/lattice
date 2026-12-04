package operator

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// WS-B-2 M-B2-5 verification estate (operator half). The Engram Candidate
// completes the provenance chain Event → Candidate → Engram Candidate →
// Promotion (ADDENDUM-04 PI-3): the candidate carries its own DP-ID-E
// attribution, provider/determinism provenance and confidence lineage, and
// binds back to the producing Understanding Event — with fabrication refused
// at every craft hop (RAT-B2-5D dark paths).

// TestMB25EngramCandidateProvenance (RAT-B2-5D golden path): a real,
// completed, attributed Understanding Event persisted through its own layer
// is bound into a crafted Engram Candidate whose attribution, provenance,
// confidence lineage and event reference all survive persistence.
func TestMB25EngramCandidateProvenance(t *testing.T) {
	// FF-4 (WS-B-5 M-B5-6): the engram craft's declared event reference must
	// resolve in the session's estate — persist the producing event into the
	// session store through its own event layer.
	s := openTestSession(t)
	const eventID = "fa-understanding-event-420"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}

	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-prov-420", Name: "Provenance engram", UnderstandingEvent: eventID, Confidence: "0.91",
	}))
	if err != nil {
		t.Fatalf("craft provenance engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve provenance engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	// Lineage anchor: the engram binds the producing Understanding Event by
	// class and identity — no reconstruction from external state (PI-3).
	ue, ok := m["Understanding Event"].(map[string]any)
	if !ok {
		t.Fatalf("engram Understanding Event is not a mapping: %v", m["Understanding Event"])
	}
	if got, _ := ue["target_class"].(string); got != "FA-UNDERSTANDING-EVENT" {
		t.Fatalf("engram event reference class = %q, want FA-UNDERSTANDING-EVENT (RAT-B2-5D)", got)
	}
	if got, _ := ue["identifier"].(string); got != eventID {
		t.Fatalf("engram event reference = %q, want %q (RAT-B2-5D)", got, eventID)
	}

	// Candidate attribution: the four DP-ID-E roles carried on the engram.
	attr, ok := m["Attribution"].(map[string]any)
	if !ok {
		t.Fatalf("engram Attribution is not a mapping: %v", m["Attribution"])
	}
	wantRoles := map[string]string{
		"Requested By": "requested-by-principal",
		"Executed By":  "understanding-runtime",
		"Reviewed By":  "governance-review",
		"Approved By":  "owning-system",
	}
	for role, want := range wantRoles {
		if got, _ := attr[role].(string); got != want {
			t.Fatalf("candidate Attribution[%q] = %q, want %q (RAT-B2-5D lineage)", role, got, want)
		}
	}

	// Provider lineage: provider identity and determinism profile carried as
	// provenance on the candidate (PI-5/PI-6).
	prov, ok := m["Provenance"].(map[string]any)
	if !ok {
		t.Fatalf("engram Provenance is not a mapping: %v", m["Provenance"])
	}
	if got, _ := prov["Provider Identity"].(string); got != "provider-lattice" {
		t.Fatalf("candidate Provider Identity = %q, want provider-lattice (RAT-B2-5D provider lineage)", got)
	}
	if got, _ := prov["Determinism Profile"].(string); got != "deterministic-replay" {
		t.Fatalf("candidate Determinism Profile = %q, want deterministic-replay (RAT-B2-5D provider lineage)", got)
	}
	// Provider remains provenance only — never rendered into Authority.
	auth, _ := m["Authority"].(map[string]any)
	for k, v := range auth {
		if s, _ := v.(string); strings.Contains(s, "provider-lattice") || k == "Provider Identity" {
			t.Fatalf("provider identity leaked into Authority[%q]: %v (PI-5)", k, auth)
		}
	}

	// Confidence lineage: the candidate carries its own bounded confidence.
	if got, _ := m["Engram Confidence"].(string); got != "0.91" {
		t.Fatalf("candidate Engram Confidence = %q, want 0.91 (RAT-B2-5D confidence lineage)", got)
	}

	// The producing event's own attribution is untouched by the candidate
	// (PI-4: no mutation path through lineage hops).
	got, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("resolve producing event: %v", err)
	}
	if got.Attribution["Requested By"] != "requested-by-principal" {
		t.Fatalf("producing event attribution mutated by candidate craft: %v (PI-4)", got.Attribution)
	}
}

// TestMB25ProvenanceFabricationRefusals (RAT-B2-5D-1/3/4 at the craft hop):
// a candidate cannot be fabricated without its provenance anchor — missing
// event reference, retired placeholder and incomplete attribution/provenance
// carriage are all refused typed, with nothing persisted (PI-1).
func TestMB25ProvenanceFabricationRefusals(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the incomplete-attribution refusals exercise the
	// DP-ID-E mandate, so their event references resolve — one producing
	// event serves both (the missing-anchor and placeholder pins are refused
	// before or without resolution).
	ec := completedAttributedEvent(t, "fa-understanding-event-421")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}

	paths := []struct {
		name      string
		req       CreateRequest
		discloses string
		typed     bool
	}{
		{
			// RAT-B2-5D-1: no Understanding Event reference — no candidate may
			// be fabricated in the absence of its provenance anchor (DP-UE-F).
			name:      "missing event anchor",
			req:       attributedRequest(CreateRequest{ID: "engram-prov-noev", Name: "Anchorless"}),
			discloses: "Understanding Event",
		},
		{
			// M-B4-6 cutover: the retired placeholder identity is refused at
			// the craft hop.
			name:      "retired placeholder anchor",
			req:       attributedRequest(CreateRequest{ID: "engram-prov-ph", Name: "Placeholder", UnderstandingEvent: understandingevent.PlaceholderIdentity}),
			discloses: "placeholder",
		},
		{
			// RAT-B2-5D-3: provider identity missing — attribution validation
			// fails typed.
			name: "missing provider identity",
			req: CreateRequest{ID: "engram-prov-noprov", Name: "Unprovenanced", UnderstandingEvent: "fa-understanding-event-421",
				RequestedBy: "requested-by-principal", ExecutedBy: "understanding-runtime",
				ReviewedBy: "governance-review", ApprovedBy: "owning-system"},
			discloses: "provider identity and determinism profile",
			typed:     true,
		},
		{
			// RAT-B2-5D-4: determinism profile missing — the craft refuses
			// rather than fabricating a posture (PI-6).
			name: "missing determinism profile",
			req: CreateRequest{ID: "engram-prov-nodet", Name: "Undeterministic", UnderstandingEvent: "fa-understanding-event-421",
				RequestedBy: "requested-by-principal", ExecutedBy: "understanding-runtime",
				ReviewedBy: "governance-review", ApprovedBy: "owning-system", ProviderIdentity: "provider-lattice"},
			discloses: "determinism profile",
			typed:     true,
		},
	}
	for _, p := range paths {
		t.Run(p.name, func(t *testing.T) {
			_, err := s.Create(ClassEngram, p.req)
			if err == nil {
				t.Fatalf("%s: fabrication accepted (RAT-B2-5D)", p.name)
			}
			if p.typed && !store.IsET1(err) {
				t.Fatalf("%s: refusal is not typed ET-1: %v", p.name, err)
			}
			if !strings.Contains(err.Error(), p.discloses) {
				t.Fatalf("%s: refusal does not disclose %q: %v", p.name, p.discloses, err)
			}
			if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: p.req.ID}); present {
				t.Fatalf("%s: refused engram was persisted (PI-1)", p.name)
			}
		})
	}
}

// TestMB55CraftRefusesDefaultProvenance pins the resolved posture (F-MB25-A
// determination, AUTHORITY-ECOS-F-15-WS-B-5-M-B5-5-DISPOSITION-01, Option B
// refuse-and-require): a craft that omits PerspectiveRef or KnowledgeRef is
// refused typed — the runtime never substitutes the retired corpus
// placeholders fa-perspective-000 / fa-assertion-000 (CA-25-1..3; PI-1:
// provenance is never invented; no third path is authorised).
func TestMB55CraftRefusesDefaultProvenance(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the lineage-reference refusals exercise the
	// Option B mandate, so the declared event reference resolves.
	ec := completedAttributedEvent(t, "fa-understanding-event-423")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	paths := []struct {
		name     string
		id       string
		clear    func(*CreateRequest)
		disclose string
	}{
		{
			name:     "missing PerspectiveRef",
			id:       "engram-prov-noref-p",
			clear:    func(r *CreateRequest) { r.PerspectiveRef = "" },
			disclose: "fa-perspective-000",
		},
		{
			name:     "missing KnowledgeRef",
			id:       "engram-prov-noref-k",
			clear:    func(r *CreateRequest) { r.KnowledgeRef = "" },
			disclose: "fa-assertion-000",
		},
	}
	for _, p := range paths {
		t.Run(p.name, func(t *testing.T) {
			req := attributedRequest(CreateRequest{
				ID: p.id, Name: "Refuse-and-require", UnderstandingEvent: "fa-understanding-event-423",
			})
			p.clear(&req)
			_, err := s.Create(ClassEngram, req)
			if err == nil || !store.IsET1(err) {
				t.Fatalf("%s: craft without an explicit reference is not a typed ET-1 refusal: %v", p.name, err)
			}
			if !strings.Contains(err.Error(), p.disclose) || !strings.Contains(err.Error(), "retired") {
				t.Fatalf("%s: refusal does not disclose the retired placeholder %q: %v", p.name, p.disclose, err)
			}
			if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: p.id}); present {
				t.Fatalf("%s: refused engram was persisted (PI-1; CA-25-4)", p.name)
			}
		})
	}
}
