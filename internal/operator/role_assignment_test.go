package operator

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// WS-B-3 M-B3-2 · AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-02 ·
// deliverables M-B3-2-D1..D4 Role Assignment Contract, Attribution Model,
// Persistence and Replay.
//
// Golden: Declared → Assigned → Persisted → Replayed with full attribution.
// An assignment is an attributed governance fact (BP-2/2A): it binds a
// declared role record (RoleRef, BP-2B lineage), names the recipient and
// the assigning actor, records the governing basis and answers to its
// declared identity after persistence — replayable from persisted records
// alone (AC-B3-2-9).
func TestMB32RoleAssignmentDeclaredAttributedReplayable(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb32-001",
		Role:          "Reviewer",
		DeclaredBasis: map[string]any{"owning determination": "AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	ref, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:         "ra-mb32-001",
		Role:       "Reviewer",
		RoleRef:    "role-mb32-001",
		Assignee:   "principal-curator",
		AssignedBy: "principal-officer",
		AssignmentBasis: map[string]any{
			"owning determination": "AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-02",
			"outcome":              "assigned",
		},
	})
	if err != nil {
		t.Fatalf("craft role assignment: %v", err)
	}
	if ref.ID != "ra-mb32-001" || ref.Class != ClassGovernanceRoleAssignment {
		t.Fatalf("craft ref = %s, want %s/ra-mb32-001", ref.String(), ClassGovernanceRoleAssignment)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve assignment by declared identity: %v", err)
	}
	for _, want := range []string{
		"ra-mb32-001",
		"Reviewer",
		"role-mb32-001",
		"principal-curator",
		"principal-officer",
		"AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-02",
		"FB-GOVERNANCE-ROLE-ASSIGNMENT",
		"Assigned By",
		"Assigned At",
		"Assignment Basis",
	} {
		if !strings.Contains(string(doc), want) {
			t.Fatalf("persisted assignment document missing %q", want)
		}
	}
}

// Assignment craft is deterministic: two identical assignment requests
// (distinct identities) render byte-identical documents apart from the
// declared identity — no wall-clock injection, no ambient state (AssignedAt
// defaults to the canonical corpus instant, recorded never ambient,
// ADR-0136 D-11). Crafted directly through the certified craft path: the
// session duplicate guard refuses same-(Assignee, Role) standing, which is
// the correct governance posture and must not be bypassed for this pin.
func TestMB32RoleAssignmentDeterministic(t *testing.T) {
	s := openTestSession(t)
	mk := func(id string) CreateRequest {
		return CreateRequest{
			ID:         id,
			Role:       "Administrator",
			RoleRef:    "role-mb32-det",
			Assignee:   "principal-admin",
			AssignedBy: "principal-officer",
			AssignmentBasis: map[string]any{
				"owning determination": "AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-02",
			},
		}
	}
	d1, err := CraftCreate(s.Revision(), ClassGovernanceRoleAssignment, mk("ra-det-001"))
	if err != nil {
		t.Fatalf("first assignment craft: %v", err)
	}
	d2, err := CraftCreate(s.Revision(), ClassGovernanceRoleAssignment, mk("ra-det-002"))
	if err != nil {
		t.Fatalf("second assignment craft: %v", err)
	}
	a1, a2 := string(d1), string(d2)
	a1 = strings.Replace(a1, "ra-det-001", "ID", 1)
	a2 = strings.Replace(a2, "ra-det-002", "ID", 1)
	if a1 != a2 {
		t.Fatalf("identical assignments rendered divergent documents:\n--- first ---\n%s\n--- second ---\n%s", a1, a2)
	}
}

// Dark (E-ENUM-MEMBERSHIP): an assigned role outside the closed ADR-0124
// role model set is refused typed — assignments bind declared vocabulary
// only, and no new role may be introduced by any consumer (BP-1). The
// refusal is exercised at the craft hop with an empty lineage reference:
// with a resolvable reference the session-boundary guard fires first
// (missing-reference or role-consistency refusal, pinned above), and a
// declared role record can never carry an unknown role for the guard's
// consistency check to pass — the closed taxonomy is therefore enforced on
// every reachable path.
func TestMB32CraftRefusesUnknownAssignedRole(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-unknown-001",
		Role:            "Ratified",
		Assignee:        "principal-x",
		AssignedBy:      "principal-y",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("unknown assigned role refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "closed ADR-0124 role model set") {
		t.Fatalf("unknown assigned role refusal does not disclose the closed taxonomy: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceRoleAssignment, ID: "ra-unknown-001"}); present {
		t.Fatalf("refused unknown-role assignment was persisted")
	}
}

// Dark (Role Missing): assignment against an unresolvable declared role
// record is refused typed at the session boundary — assignment lineage
// (Declaration → Assignment) must be reconstructable from persisted records
// alone (BP-2B, AC-B3-2-9); the runtime never repairs or substitutes a
// dangling reference (FF-4 typed refusal posture, WS-B-5 M-B5-6).
func TestMB32AssignmentRefusesMissingRoleRef(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-missing-001",
		Role:            "Reviewer",
		RoleRef:         "role-does-not-exist",
		Assignee:        "principal-curator",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("missing role ref refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "does not resolve in the estate") {
		t.Fatalf("missing role ref refusal does not disclose the lineage posture: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceRoleAssignment, ID: "ra-missing-001"}); present {
		t.Fatalf("refused missing-role-ref assignment was persisted")
	}
}

// Dark (role consistency, AC-B3-2-5): an assignment whose Role diverges
// from the declared role record's declared Role is refused typed — a
// binding that names one role and declares another would corrupt
// assignment lineage.
func TestMB32AssignmentRefusesRoleConsistencyDivergence(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb32-cons",
		Role:          "Reviewer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	_, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-diverge-001",
		Role:            "Approver",
		RoleRef:         "role-mb32-cons",
		Assignee:        "principal-curator",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("role consistency refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "diverges from the declared role record") {
		t.Fatalf("role consistency refusal does not disclose the consistency rule: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceRoleAssignment, ID: "ra-diverge-001"}); present {
		t.Fatalf("refused divergent assignment was persisted")
	}
}

// Dark (Duplicate Assignment): a second ACTIVE assignment binding the same
// principal to the same role is refused typed — role standing changes are
// recorded as new governance facts, never silently re-declared; a duplicate
// would make "who currently holds this role?" ambiguous (ADR-0133 D-9).
func TestMB32AssignmentRefusesDuplicateAssignment(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb32-dup",
		Role:          "Knowledge Curator",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	req := CreateRequest{
		Role:            "Knowledge Curator",
		RoleRef:         "role-mb32-dup",
		Assignee:        "principal-curator",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	}
	if _, err := s.Create(ClassGovernanceRoleAssignment, withID(req, "ra-dup-001")); err != nil {
		t.Fatalf("first assignment: %v", err)
	}
	_, err := s.Create(ClassGovernanceRoleAssignment, withID(req, "ra-dup-002"))
	if err == nil || !store.IsET1(err) {
		t.Fatalf("duplicate assignment refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate assignment refusal does not disclose the standing rule: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceRoleAssignment, ID: "ra-dup-002"}); present {
		t.Fatalf("refused duplicate assignment was persisted")
	}
}

// Dark (carriage): every missing attribution/lineage field is refused typed
// at the craft hop and nothing is persisted — the runtime never invents an
// actor, a recipient, a basis, a role or a lineage reference (PI-1;
// BP-2A/2B). Verified through the certified craft path directly: the
// session-boundary guard (missing reference, role consistency, duplicate
// standing) fires before craft for well-formed carriage and is pinned by
// its own tests above; these pins cover the craft-hop refusal precedence.
func TestMB32AssignmentRefusesMissingCarriageFields(t *testing.T) {
	s := openTestSession(t)
	full := CreateRequest{
		Role:            "Reviewer",
		RoleRef:         "role-mb32-001",
		Assignee:        "principal-curator",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	}
	cases := []struct {
		name    string
		mutate  func(*CreateRequest)
		wantMsg string
	}{
		{"missing role", func(r *CreateRequest) { r.Role = "" }, "carries no Role"},
		{"missing assignee", func(r *CreateRequest) { r.Assignee = "" }, "carries no Assignee"},
		{"missing assigned by", func(r *CreateRequest) { r.AssignedBy = "" }, "carries no Assigned By"},
		{"missing assignment basis", func(r *CreateRequest) { r.AssignmentBasis = nil }, "carries no Assignment Basis"},
		{"missing declared role ref", func(r *CreateRequest) { r.RoleRef = "" }, "carries no Declared Role"},
	}
	for i, tc := range cases {
		req := full
		tc.mutate(&req)
		req.ID = "ra-missing-" + string(rune('a'+i))
		_, err := CraftCreate(s.Revision(), ClassGovernanceRoleAssignment, req)
		if err == nil || !store.IsET1(err) {
			t.Fatalf("%s: refusal is not typed ET-1: %v", tc.name, err)
		}
		if !strings.Contains(err.Error(), tc.wantMsg) {
			t.Fatalf("%s: refusal does not disclose the missing field: %v", tc.name, err)
		}
		if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceRoleAssignment, ID: req.ID}); present {
			t.Fatalf("%s: refused assignment was persisted", tc.name)
		}
	}
}

// Failure (AC-B3-2-7): the assignment surface exposes no authentication
// behaviour and (AC-B3-2-8) no identity issuance — the record carries
// attribution only (who held, who assigned, why), never credential,
// capability or authentication content (BP-2A; C-B3-3: attributed, never
// authenticated).
func TestMB32AssignmentEmitsNoAuthenticationOrIssuanceContent(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb32-noauth",
		Role:          "Governance Officer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	ref, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-noauth-001",
		Role:            "Governance Officer",
		RoleRef:         "role-mb32-noauth",
		Assignee:        "principal-curator",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err != nil {
		t.Fatalf("craft: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	for _, forbidden := range []string{"grant", "credential", "token", "password", "authenticate", "capability", "issuance"} {
		if strings.Contains(strings.ToLower(string(doc)), forbidden) {
			t.Fatalf("assignment record carries authentication/issuance content %q (AC-B3-2-7/AC-B3-2-8; C-B3-3)", forbidden)
		}
	}
}

// Failure (AC-B3-2-6): an assignment never creates authority
// automatically — the persisted record carries no Authority surface and the
// runtime exposes no consumption path that would convert standing into
// authority. The refusal of supersession (UPS-9: the class declares no
// Supersedes binding) keeps assignments immutable governance facts rather
// than an authority-mutating surface.
func TestMB32AssignmentCreatesNoAuthority(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb32-noauthz",
		Role:          "Approver",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	ref, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-noauthz-001",
		Role:            "Approver",
		RoleRef:         "role-mb32-noauthz",
		Assignee:        "principal-curator",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err != nil {
		t.Fatalf("craft: %v", err)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if strings.Contains(string(doc), "Authority") {
		t.Fatalf("assignment record carries an Authority surface (AC-B3-2-6: assignments never create authority)")
	}
	// Supersession refusal: an immutable governance fact cannot be advanced
	// as an authority-mutating successor surface. The request is well-formed
	// so the refusal surfaces at the supersession discipline (UPS-9: the
	// class declares no Supersedes binding), not at craft carriage.
	_, _, err = s.Update(ClassGovernanceRoleAssignment, "ra-noauthz-001", CreateRequest{
		Role:            "Approver",
		RoleRef:         "role-mb32-noauthz",
		Assignee:        "principal-curator",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err == nil {
		t.Fatalf("assignment update succeeded; the class declares no Supersedes binding (UPS-9)")
	}
	if !strings.Contains(err.Error(), "does not declare a Supersedes binding (UPS-9)") {
		t.Fatalf("assignment update refusal does not disclose the UPS-9 rule: %v", err)
	}
}

// withID copies an assignment request under a new declared identity.
func withID(r CreateRequest, id string) CreateRequest {
	r.ID = id
	return r
}
