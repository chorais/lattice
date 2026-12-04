package operator

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
)

// WS-B-3 M-B3-1 · AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 (Option C
// Foundation-Only) · deliverable WS-B3-D1 Declared Role Model.
//
// AC-B3-1: roles are declared, addressable and replayable. A declared role
// record persists under the identity the caller declared (DG-08 DP-ID-A),
// carries the closed ADR-0124 role vocabulary (BP-1) and a recorded
// declaration basis, and answers to its declared identity after
// persistence — replayable from persisted records alone.
func TestMB31GovernanceRoleDeclaredAddressableReplayable(t *testing.T) {
	s := openTestSession(t)
	for _, id := range []string{"role-declared-001", "01JZK4M8Q9VW2XRYB3N5ACD6EH"} {
		ref, err := s.Create(ClassGovernanceRole, CreateRequest{
			ID:   id,
			Role: "Reviewer",
			DeclaredBasis: map[string]any{
				"owning determination": "AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01",
				"outcome":              "declared",
			},
		})
		if err != nil {
			t.Fatalf("craft declared role %q: %v", id, err)
		}
		if ref.ID != id || ref.Class != ClassGovernanceRole {
			t.Fatalf("craft ref = %s, want %s/%s", ref.String(), ClassGovernanceRole, id)
		}
		// Addressability + replay: the persisted record answers to the
		// declared identity and carries the declared vocabulary and basis.
		doc, err := s.Store.Retrieve(store.RecordRef{Class: ClassGovernanceRole, ID: id})
		if err != nil {
			t.Fatalf("retrieve declared role %q by declared identity: %v", id, err)
		}
		for _, want := range []string{id, "Reviewer", "AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01", "FB-GOVERNANCE-ROLE"} {
			if !strings.Contains(string(doc), want) {
				t.Fatalf("persisted role document missing %q", want)
			}
		}
	}
}

// BP-1 (roles are declared, never issued) with the closed ADR-0124 role
// model: an unknown role name is refused typed (E-ENUM-MEMBERSHIP posture;
// the taxonomy is closed and no new role may be introduced by any
// consumer). Nothing is persisted.
func TestMB31CraftRefusesUnknownRole(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-unknown-001",
		Role:          "Ratified",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("unknown role refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "closed ADR-0124 role model set") {
		t.Fatalf("unknown role refusal does not disclose the closed taxonomy: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceRole, ID: "role-unknown-001"}); present {
		t.Fatalf("refused unknown role was persisted")
	}
}

// BP-1: a role record without a declared Role is a fabrication attempt
// against the declaration discipline and is refused typed — the runtime
// never invents a role (PI-1).
func TestMB31CraftRefusesEmptyRole(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-empty-001",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("empty role refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "declared, never issued") {
		t.Fatalf("empty role refusal does not disclose the declaration discipline: %v", err)
	}
}

// A declaration without a recorded basis is an unattributed governance act
// and is refused typed (BP-1; ADR-0136 D-3/D-11 recorded-posture doctrine).
func TestMB31CraftRefusesMissingDeclaredBasis(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:   "role-nobasis-001",
		Role: "Approver",
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("missing declared basis refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "Declared Basis") {
		t.Fatalf("missing basis refusal does not disclose the missing field: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceRole, ID: "role-nobasis-001"}); present {
		t.Fatalf("refused basis-less declaration was persisted")
	}
}

// Duplicate declared identity is refused (WS-B-2 M-B2-3, R-B2-2: one
// identity, one owner) — two role records claiming one identity would make
// role standing ambiguous. The refusal is typed ET-1 and fails closed.
func TestMB31CraftRefusesDuplicateRoleIdentity(t *testing.T) {
	s := openTestSession(t)
	req := CreateRequest{
		ID:            "role-duplicate-001",
		Role:          "Governance Officer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}
	if _, err := s.Create(ClassGovernanceRole, req); err != nil {
		t.Fatalf("first declaration: %v", err)
	}
	_, err := s.Create(ClassGovernanceRole, req)
	if err == nil || !store.IsET1(err) {
		t.Fatalf("duplicate identity refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "one identity, one owner") {
		t.Fatalf("duplicate refusal does not disclose the ownership rule: %v", err)
	}
}

// The retired Understanding Event placeholder is refused as a declared role
// identity (DP-UE-E/DP-UE-F; the placeholder is retired for every
// identity-bearing record class).
func TestMB31CraftRefusesRetiredPlaceholderIdentity(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            identity.RetiredUnderstandingEventPlaceholder,
		Role:          "Knowledge Curator",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("retired placeholder refusal is not typed ET-1: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceRole, ID: identity.RetiredUnderstandingEventPlaceholder}); present {
		t.Fatalf("refused placeholder identity was persisted")
	}
}

// AC-B3-9 (authority and attribution remain separable) at the declared-role
// surface: role craft carries no attribution mandate — a role record is a
// declared vocabulary record, never an attributed governance fact (role
// assignment attribution is M-B3-2 scope). Supplied attribution fields are
// ignored, never carried: the persisted document renders no Attribution
// content from them.
func TestMB31RoleCraftIgnoresAttribution(t *testing.T) {
	s := openTestSession(t)
	ref, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:                 "role-attrib-001",
		Role:               "Collection Owner",
		DeclaredBasis:      map[string]any{"owning determination": "X"},
		RequestedBy:        "requester-1",
		ExecutedBy:         "executor-1",
		ReviewedBy:         "reviewer-1",
		ApprovedBy:         "approver-1",
		ProviderIdentity:   "provider-1",
		DeterminismProfile: "profile-1",
	})
	if err != nil {
		t.Fatalf("craft with supplied attribution fields: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	for _, forbidden := range []string{"requester-1", "executor-1", "reviewer-1", "approver-1", "provider-1", "profile-1"} {
		if strings.Contains(string(doc), forbidden) {
			t.Fatalf("role record carries attribution content %q (authority and attribution must remain separable, AC-B3-9)", forbidden)
		}
	}
}

// Role craft is deterministic: two identical declarations (distinct
// identities) render byte-identical documents apart from the declared
// identity — no wall-clock injection, no ambient state (deterministic
// craft posture).
func TestMB31RoleCraftDeterministic(t *testing.T) {
	s := openTestSession(t)
	mk := func(id string) CreateRequest {
		return CreateRequest{
			ID:            id,
			Role:          "Administrator",
			DeclaredBasis: map[string]any{"owning determination": "X", "outcome": "declared"},
		}
	}
	first, err := s.Create(ClassGovernanceRole, mk("role-det-001"))
	if err != nil {
		t.Fatalf("first declaration: %v", err)
	}
	second, err := s.Create(ClassGovernanceRole, mk("role-det-002"))
	if err != nil {
		t.Fatalf("second declaration: %v", err)
	}
	d1, err := s.Store.Retrieve(first)
	if err != nil {
		t.Fatalf("retrieve first: %v", err)
	}
	d2, err := s.Store.Retrieve(second)
	if err != nil {
		t.Fatalf("retrieve second: %v", err)
	}
	a1, a2 := string(d1), string(d2)
	a1 = strings.Replace(a1, "role-det-001", "ID", 1)
	a2 = strings.Replace(a2, "role-det-002", "ID", 1)
	if a1 != a2 {
		t.Fatalf("identical declarations rendered divergent documents:\n--- first ---\n%s\n--- second ---\n%s", a1, a2)
	}
}

// Absence posture (AC-B3-5): the role surface exposes no role identifier
// into the DM-9 access-path package set — verified at the registration
// boundary by tests/dm9_access_alignment_test.go (AST scan over the
// behaviour/discovery/query/registryseam/authoritytrust planes). This pin
// confirms the operator-plane role surface does not leak into behaviour
// consumption: the role class is not part of the discovery scope defaults
// and role craft emits no capability or authority content.
func TestMB31RoleCraftEmitsNoAuthorityContent(t *testing.T) {
	s := openTestSession(t)
	ref, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-noauthority-001",
		Role:          "Approver",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err != nil {
		t.Fatalf("craft: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	for _, forbidden := range []string{"grant", "credential", "token", "password", "authenticate", "capability"} {
		if strings.Contains(strings.ToLower(string(doc)), forbidden) {
			t.Fatalf("role record carries authority-bearing content %q (BP-1: roles are never credential-bearing)", forbidden)
		}
	}
}
