package operator

import (
	"strings"
	"testing"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
	"github.com/chorais/lattice/internal/understandingevent"
	"gopkg.in/yaml.v3"
)

// attributedRequest fills the DP-ID-E attribution set (WS-B-2 M-B2-2) on a
// base craft request. Every engram craft that must succeed goes through
// this helper; refusal tests construct partial sets by hand.
// attributedRequest supplies the full DP-ID-E attribution set plus explicit
// lineage-bearing references (WS-B-5 M-B5-5 Option B refuse-and-require:
// craft refuses empty PerspectiveRef/KnowledgeRef, so the operator test
// estates supply them intentionally — test-perspective-811/test-assertion-811
// are dangling test references by design; existence is not an admission
// concern and only the Understanding Event reference must resolve (FF-4
// typed refusal, WS-B-5 M-B5-6 disposition)). Tests that set their own
// references keep them; tests pinning the missing-reference refusal clear
// the field after the helper.
func attributedRequest(base CreateRequest) CreateRequest {
	base.RequestedBy = "requested-by-principal"
	base.ExecutedBy = "understanding-runtime"
	base.ReviewedBy = "governance-review"
	base.ApprovedBy = "owning-system"
	base.ProviderIdentity = "provider-lattice"
	base.DeterminismProfile = "deterministic-replay"
	if base.PerspectiveRef == "" {
		base.PerspectiveRef = "test-perspective-811"
	}
	if base.KnowledgeRef == "" {
		base.KnowledgeRef = "test-assertion-811"
	}
	return base
}

// decodeEngramDocument decodes a stored engram document. Stored documents
// are envelope-wrapped ({Revision, Type, Object}); the object mapping is the
// contract surface (precedent: decodeEngramEvent in cutover_test.go).
func decodeEngramDocument(t *testing.T, doc []byte) map[string]any {
	t.Helper()
	var probe struct {
		Object map[string]any `yaml:"object"`
	}
	if err := yaml.Unmarshal(doc, &probe); err != nil {
		t.Fatalf("decode engram document: %v", err)
	}
	if probe.Object == nil {
		t.Fatalf("engram document has no object mapping")
	}
	return probe.Object
}

// RAT-B2-2-1..6 (operator surface): the six DP-ID-E fields persist on the
// crafted engram — the four roles into the Attribution mapping under the
// contract-fixed role names, provider identity and determinism profile into
// the Provenance mapping (DP-ID-C: provenance, never authority).
func TestMB22EngramAttributionCaptured(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the declared Understanding Event reference must
	// resolve in the session's estate — persist the producing event first.
	ec := completedAttributedEvent(t, "ue-attr-001")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-attr-001", Name: "Attributed engram", UnderstandingEvent: "ue-attr-001",
	}))
	if err != nil {
		t.Fatalf("craft attributed engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve attributed engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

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
			t.Fatalf("Attribution[%q] = %q, want %q (RAT-B2-2-1..4)", role, got, want)
		}
	}

	prov, ok := m["Provenance"].(map[string]any)
	if !ok {
		t.Fatalf("engram Provenance is not a mapping: %v", m["Provenance"])
	}
	if got, _ := prov["Provider Identity"].(string); got != "provider-lattice" {
		t.Fatalf("Provenance[Provider Identity] = %q, want provider-lattice (RAT-B2-2-5)", got)
	}
	if got, _ := prov["Determinism Profile"].(string); got != "deterministic-replay" {
		t.Fatalf("Provenance[Determinism Profile] = %q, want deterministic-replay (RAT-B2-2-6)", got)
	}

	// DP-ID-C / R-B2-M2-2: the provider identity is provenance only — it is
	// never rendered into the Authority mapping and never becomes authority.
	auth, _ := m["Authority"].(map[string]any)
	for k, v := range auth {
		if s, _ := v.(string); strings.Contains(s, "provider-lattice") || k == "Provider Identity" {
			t.Fatalf("provider identity leaked into Authority[%q]: %v", k, auth)
		}
	}
}

// ER-A4 / RAT-B2-2-9 (craft layer): anonymous, missing and invalid
// attribution are refused with typed ET-1 errors; nothing is persisted.
func TestMB22EngramAttributionRefusals(t *testing.T) {
	s := openTestSession(t)
	// The attribution refusals exercise the DP-ID-E mandate, so their event
	// references resolve (FF-4, WS-B-5 M-B5-6): one producing event serves
	// the whole refusal table.
	ec := completedAttributedEvent(t, "ue-attr-002")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}

	paths := []struct {
		name      string
		req       CreateRequest
		discloses string
	}{
		{
			name:      "anonymous creation",
			req:       CreateRequest{ID: "engram-attr-anon", Name: "Anonymous", UnderstandingEvent: "ue-attr-002"},
			discloses: "anonymous creation",
		},
		{
			name: "missing role",
			req: CreateRequest{ID: "engram-attr-part1", Name: "Partial", UnderstandingEvent: "ue-attr-002",
				RequestedBy: "requested-by-principal", ExecutedBy: "understanding-runtime",
				ApprovedBy: "owning-system", ProviderIdentity: "provider-lattice", DeterminismProfile: "deterministic-replay"},
			discloses: "Reviewed By",
		},
		{
			name: "provider without determinism profile",
			req: CreateRequest{ID: "engram-attr-part2", Name: "Partial", UnderstandingEvent: "ue-attr-002",
				RequestedBy: "requested-by-principal", ExecutedBy: "understanding-runtime",
				ReviewedBy: "governance-review", ApprovedBy: "owning-system", ProviderIdentity: "provider-lattice"},
			discloses: "determinism profile",
		},
		{
			name: "roles without provider provenance",
			req: CreateRequest{ID: "engram-attr-part3", Name: "Partial", UnderstandingEvent: "ue-attr-002",
				RequestedBy: "requested-by-principal", ExecutedBy: "understanding-runtime",
				ReviewedBy: "governance-review", ApprovedBy: "owning-system"},
			discloses: "provider identity and determinism profile",
		},
	}
	for _, p := range paths {
		t.Run(p.name, func(t *testing.T) {
			_, err := s.Create(ClassEngram, p.req)
			if err == nil || !store.IsET1(err) {
				t.Fatalf("%s: refusal is not typed ET-1: %v", p.name, err)
			}
			if !strings.Contains(err.Error(), p.discloses) {
				t.Fatalf("%s: refusal does not disclose %q: %v", p.name, p.discloses, err)
			}
			if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: p.req.ID}); present {
				t.Fatalf("%s: refused engram was persisted", p.name)
			}
		})
	}
}

// openEventProvider opens a filesystem event provider for continuity tests.
func openEventProvider(t *testing.T) store.Store {
	t.Helper()
	st, err := fs.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open event provider: %v", err)
	}
	return st
}

// completedAttributedEvent assembles a completed Understanding Event with
// the full DP-ID-E attribution set (event half of the continuity chain).
// Optional modifiers run before Complete (e.g. understanding confidence
// carriage, which guardMutable refuses post-completion).
func completedAttributedEvent(t *testing.T, id string, mods ...func(gen.UnderstandingEvent) (gen.UnderstandingEvent, error)) gen.UnderstandingEvent {
	t.Helper()
	e, err := understandingevent.NewEvent(id)
	if err != nil {
		t.Fatalf("new event: %v", err)
	}
	e, err = understandingevent.WithAttribution(e, understandingevent.Attribution{
		RequestedBy: "requested-by-principal",
		ExecutedBy:  "understanding-runtime",
		ReviewedBy:  "governance-review",
		ApprovedBy:  "owning-system",
	})
	if err != nil {
		t.Fatalf("attribution: %v", err)
	}
	e, err = understandingevent.WithUnderstandingProvider(e, map[string]any{"provider": "test-provider", "model-version": "1.0.0"})
	if err != nil {
		t.Fatalf("provider: %v", err)
	}
	e, err = understandingevent.WithDeterminismProfile(e, map[string]any{"profile": "deterministic-lens-chain"})
	if err != nil {
		t.Fatalf("determinism profile: %v", err)
	}
	e, err = understandingevent.WithReasoningGoal(e, map[string]any{"goal": "realise understanding capability", "version": "1.0.0"})
	if err != nil {
		t.Fatalf("reasoning goal: %v", err)
	}
	e, err = understandingevent.WithUnderstandingStrategy(e, map[string]any{"strategy": "specification-consumption", "version": "1.0.0"})
	if err != nil {
		t.Fatalf("understanding strategy: %v", err)
	}
	e, err = understandingevent.WithProvenance(e, map[string]any{"class": "System Initiated"})
	if err != nil {
		t.Fatalf("provenance: %v", err)
	}
	e, err = understandingevent.WithInputStateReference(e, "register-baseline-14")
	if err != nil {
		t.Fatalf("input state reference: %v", err)
	}
	e, err = understandingevent.WithReplayMetadataNonEmpty(e, map[string]any{"regime": "cand-0126"})
	if err != nil {
		t.Fatalf("replay metadata: %v", err)
	}
	for i, mod := range mods {
		e, err = mod(e)
		if err != nil {
			t.Fatalf("event modifier %d: %v", i, err)
		}
	}
	ec, err := understandingevent.Complete(e)
	if err != nil {
		t.Fatalf("complete event: %v", err)
	}
	return ec
}

// RAT-B2-2-10/12/13 (operator surface): the Event → Candidate → Engram
// lineage retains attribution at every hop — the completed Understanding
// Event keeps its own DP-ID-E attribution (resolved back from its own
// persistence layer), the crafted engram (candidate) carries its declared
// attribution, and the engram's event reference binds the chain.
func TestMB22AttributionContinuity(t *testing.T) {
	// The producing Understanding Event, persisted through its own event
	// layer into the session's estate — FF-4 (WS-B-5 M-B5-6) requires the
	// engram craft's declared event reference to resolve in that estate.
	s := openTestSession(t)
	const eventID = "fa-understanding-event-400"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}

	// The candidate/engram craft in the operator layer.
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-attr-cont", Name: "Continuity engram", UnderstandingEvent: eventID,
	}))
	if err != nil {
		t.Fatalf("craft continuity engram: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve continuity engram: %v", err)
	}
	m := decodeEngramDocument(t, doc)

	attr, ok := m["Attribution"].(map[string]any)
	if !ok {
		t.Fatalf("engram Attribution is not a mapping: %v", m["Attribution"])
	}
	if got, _ := attr["Requested By"].(string); got != "requested-by-principal" {
		t.Fatalf("candidate attribution not captured: Requested By = %q (RAT-B2-2-12)", got)
	}
	if got, _ := attr["Approved By"].(string); got != "owning-system" {
		t.Fatalf("candidate attribution not captured: Approved By = %q (RAT-B2-2-13)", got)
	}

	// The lineage hop: the engram's Understanding Event reference binds the
	// chain back to the attributed event (RAT-B2-2-10).
	ue, ok := m["Understanding Event"].(map[string]any)
	if !ok {
		t.Fatalf("engram Understanding Event is not a mapping: %v", m["Understanding Event"])
	}
	if got, _ := ue["identifier"].(string); got != eventID {
		t.Fatalf("lineage hop broken: engram event reference = %q, want %q", got, eventID)
	}

	// The producing event's own attribution is unchanged by the candidate.
	got, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("resolve producing event: %v", err)
	}
	if got.Attribution["Requested By"] != "requested-by-principal" {
		t.Fatalf("producing event attribution mutated: %v", got.Attribution)
	}
}
