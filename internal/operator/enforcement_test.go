package operator

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/understandingevent"
)

// WS-B-2 M-B2-3 verification estate (WS-B2-D4, RAT-B2-3/3A/3B): the
// runtime refuses anonymous execution, ambiguous identity and missing
// attribution with typed ET-1 errors at the enforcement boundary. The
// refusal precedence is identity ownership → Understanding Event resolution
// (FF-4 typed refusal, WS-B-5 M-B5-6) → identity declaration → DP-UE event
// checks → DP-ID-E attribution → explicit lineage references (M-B2-2-F2
// posture, as extended by the M-B5-6 FF-4 disposition).

// RAT-B2-3: anonymous execution is refused — a craft carrying none of the
// DP-ID-E set fails closed with the anonymity disclosed, and the event
// runtime floor refuses an empty attribution set. Nothing is persisted.
func TestMB23AnonymousRefusal(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the declared event reference must resolve so the
	// anonymity refusal is what this pin exercises.
	ec := completedAttributedEvent(t, "ue-enf-001")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	_, err := s.Create(ClassEngram, CreateRequest{
		ID: "engram-enf-anon", Name: "Anonymous", UnderstandingEvent: "ue-enf-001",
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("anonymous craft is not a typed refusal: %v", err)
	}
	if !strings.Contains(err.Error(), "anonymous") {
		t.Fatalf("anonymous refusal does not disclose anonymity: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: "engram-enf-anon"}); present {
		t.Fatalf("refused anonymous craft was persisted")
	}

	// Event runtime floor: the empty attribution set is refused typed.
	if err := (understandingevent.Attribution{}).Validate(); err == nil || !store.IsET1(err) {
		t.Fatalf("event runtime floor accepts anonymous attribution or is untyped: %v", err)
	}
}

// RAT-B2-3A: ambiguous identity is refused — a declared identity already
// owned by an existing record competes for ownership (R-B2-2) and is
// refused with a typed ET-1 before any craft work; the owning record is
// untouched. Whitespace-only attribution values are refused as
// unaccountable principals (present-but-blank is not an answer to "who
// did this?").
func TestMB23AmbiguousIdentityRefusal(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the owning craft's declared event reference must
	// resolve; the rival craft is refused at identity ownership before event
	// resolution, so its dangling reference is never consulted.
	ec := completedAttributedEvent(t, "ue-enf-002")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	const id = "engram-enf-amb"
	if _, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: id, Name: "Owned", UnderstandingEvent: "ue-enf-002",
	})); err != nil {
		t.Fatalf("owning craft: %v", err)
	}
	owned, err := s.Store.Retrieve(store.RecordRef{Class: ClassEngram, ID: id})
	if err != nil {
		t.Fatalf("retrieve owning record: %v", err)
	}

	// Competing ownership is refused typed, before craft or admission.
	_, err = s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: id, Name: "Rival", UnderstandingEvent: "ue-enf-003",
	}))
	if err == nil || !store.IsET1(err) {
		t.Fatalf("ambiguous identity is not a typed refusal: %v", err)
	}
	if !strings.Contains(err.Error(), "identity-ambiguity") || !strings.Contains(err.Error(), "already owned") {
		t.Fatalf("ambiguous identity refusal does not disclose ownership competition: %v", err)
	}

	// The owning record is unchanged byte-for-byte (no silent overwrite).
	still, err := s.Store.Retrieve(store.RecordRef{Class: ClassEngram, ID: id})
	if err != nil {
		t.Fatalf("retrieve owning record after refusal: %v", err)
	}
	if string(still) != string(owned) {
		t.Fatalf("owning record was mutated by the refused rival craft")
	}

	// Blank principals are unaccountable: whitespace-only attribution
	// values are refused with the role named, never silently accepted. The
	// event reference resolves (FF-4) so the attribution refusal is what
	// this pin exercises.
	ecBlank := completedAttributedEvent(t, "ue-enf-004")
	if _, err := understandingevent.Persist(s.Store, ecBlank, 1); err != nil {
		t.Fatalf("persist blank-pin event: %v", err)
	}
	blank := attributedRequest(CreateRequest{
		ID: "engram-enf-blank", Name: "Blank", UnderstandingEvent: "ue-enf-004",
	})
	blank.ExecutedBy = "   "
	_, err = s.Create(ClassEngram, blank)
	if err == nil || !store.IsET1(err) {
		t.Fatalf("whitespace-only attribution role is not a typed refusal: %v", err)
	}
	if !strings.Contains(err.Error(), "Executed By") {
		t.Fatalf("blank principal refusal does not name the role: %v", err)
	}
}

// RAT-B2-3B: missing attribution is refused — each DP-ID-E field omitted
// in turn (with the other five set) is a typed ET-1 that names the missing
// field, and nothing is persisted for any refusal.
func TestMB23MissingAttributionRefusal(t *testing.T) {
	s := openTestSession(t)
	// FF-4 (WS-B-5 M-B5-6): the declared event reference must resolve so the
	// missing-attribution refusals are what these pins exercise.
	ec := completedAttributedEvent(t, "ue-enf-005")
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	full := func() CreateRequest {
		return attributedRequest(CreateRequest{
			ID: "engram-enf-missing", Name: "Missing", UnderstandingEvent: "ue-enf-005",
		})
	}
	paths := []struct {
		name      string
		omit      func(*CreateRequest)
		discloses string
	}{
		{"requested-by", func(r *CreateRequest) { r.RequestedBy = "" }, "Requested By"},
		{"executed-by", func(r *CreateRequest) { r.ExecutedBy = "" }, "Executed By"},
		{"reviewed-by", func(r *CreateRequest) { r.ReviewedBy = "" }, "Reviewed By"},
		{"approved-by", func(r *CreateRequest) { r.ApprovedBy = "" }, "Approved By"},
		{"provider-identity", func(r *CreateRequest) { r.ProviderIdentity = "" }, "provider identity"},
		{"determinism-profile", func(r *CreateRequest) { r.DeterminismProfile = "" }, "determinism profile"},
	}
	for _, p := range paths {
		t.Run(p.name, func(t *testing.T) {
			r := full()
			p.omit(&r)
			_, err := s.Create(ClassEngram, r)
			if err == nil || !store.IsET1(err) {
				t.Fatalf("%s: missing attribution is not a typed refusal: %v", p.name, err)
			}
			if !strings.Contains(err.Error(), p.discloses) {
				t.Fatalf("%s: refusal does not disclose %q: %v", p.name, p.discloses, err)
			}
			if present, _ := s.Store.Exists(store.RecordRef{Class: ClassEngram, ID: r.ID}); present {
				t.Fatalf("%s: refused craft was persisted", p.name)
			}
		})
	}
}
