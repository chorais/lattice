package operator

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// WS-B-3 M-B3-4 · AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-04 ·
// deliverables M-B3-4-D1..D4 Operation Permission Catalogue, Role →
// Permission Matrix, Permission Evaluation Rules and Permission Replay Model.
//
// The full Option-C chain is composed here:
//
//	Role → Role Assignment → Authority Binding → Operation Permission
//
// Golden RAT-B3-4-1 (Role with permission may participate in operation): a
// declared role, an attributed assignment, an authority binding and an
// operation permission compose into an AUTHORISED participation evaluation
// disclosing all three consulted records — assignment, binding, permission
// (RAT-B3-4-5 operation trace). Scope discipline: the same principal is NOT
// authorised for an operation the chain does not govern.
func TestMB34PermissionGoldenParticipation(t *testing.T) {
	s := openTestSession(t)
	role, assignment, binding, err := buildPermissionChain(t, s, "golden", "Reviewer", "principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("build chain: %v", err)
	}
	permission, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-golden",
		Role:            "Reviewer",
		RoleRef:         role.ID,
		BindingRef:      binding.ID,
		Operation:       "Review",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"owning determination": "AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-04", "outcome": "permitted"},
	})
	if err != nil {
		t.Fatalf("craft permission: %v", err)
	}
	decision, err := s.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("evaluate participation: %v", err)
	}
	if decision.Outcome != AuthorityAuthorised {
		t.Fatalf("participation outcome = %s (%s), want AUTHORISED", decision.Outcome, decision.Reason)
	}
	if decision.AssignmentRef != assignment || decision.BindingRef != binding || decision.PermissionRef != permission {
		t.Fatalf("decision discloses %s/%s/%s, want %s/%s/%s (RAT-B3-4-5 trace)",
			decision.AssignmentRef.String(), decision.BindingRef.String(), decision.PermissionRef.String(),
			assignment.String(), binding.String(), permission.String())
	}
	// Golden-doc carriage scan: the persisted permission document carries
	// the complete contract surface (D1 catalogue carriage floor).
	doc, err := s.Store.Retrieve(permission)
	if err != nil {
		t.Fatalf("retrieve permission: %v", err)
	}
	for _, want := range []string{
		"op-mb34-golden",
		"Reviewer",
		role.ID,
		binding.ID,
		"Review",
		"principal-officer",
		"2026-01-01T00:00:00Z",
		"AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-04",
		"FB-GOVERNANCE-OPERATION-PERMISSION",
		"Declared Role",
		"Authority Binding",
		"Permitted By",
		"Permitted At",
		"Permission Basis",
	} {
		if !strings.Contains(string(doc), want) {
			t.Fatalf("persisted permission document missing %q", want)
		}
	}
	// Scope discipline: the permission answers one role/operation pair and
	// nothing more (ADDENDUM-04 §4) — an ungoverned operation is REFUSED.
	other, err := s.EvaluateParticipation("principal-reviewer", "Approve")
	if err != nil {
		t.Fatalf("evaluate other operation: %v", err)
	}
	if other.Outcome != AuthorityRefused {
		t.Fatalf("ungoverned operation outcome = %s, want REFUSED (permission scope is one pair)", other.Outcome)
	}
}

// Golden RAT-B3-4-2 (Replay reproduces permission assignment): the
// participation evaluation is pure and replay-identical — repeated
// evaluation over the same persisted estate returns the same outcome,
// reason and disclosed records, with no wall-clock input (AC-B3-4-1;
// INV-6: lineage survives replay).
func TestMB34ParticipationReplayIdentical(t *testing.T) {
	s := openTestSession(t)
	if _, _, _, err := buildPermissionChain(t, s, "replay", "Governance Officer", "principal-officer", "Escalate"); err != nil {
		t.Fatalf("build chain: %v", err)
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-replay",
		Role:            "Governance Officer",
		RoleRef:         "role-mb34-replay",
		BindingRef:      "ab-mb34-replay",
		Operation:       "Escalate",
		PermittedBy:     "principal-root",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	}); err != nil {
		t.Fatalf("craft permission: %v", err)
	}
	first, err := s.EvaluateParticipation("principal-officer", "Escalate")
	if err != nil {
		t.Fatalf("first evaluation: %v", err)
	}
	for i := 0; i < 3; i++ {
		again, err := s.EvaluateParticipation("principal-officer", "Escalate")
		if err != nil {
			t.Fatalf("replay %d: %v", i, err)
		}
		if again.Outcome != first.Outcome || again.Reason != first.Reason ||
			again.AssignmentRef != first.AssignmentRef || again.BindingRef != first.BindingRef ||
			again.PermissionRef != first.PermissionRef {
			t.Fatalf("replay %d diverged: %+v vs %+v", i, again, first)
		}
	}
}

// Golden RAT-B3-4-3 (Audit reconstructs permission lineage): the
// participation decision is reconstructable from persisted records alone —
// a fresh session over the same estate (no in-memory state carried across)
// evaluates identically, and the persisted lineage Declaration → Binding →
// Permission is present in the persisted documents (AC-B3-4-3; INV-6).
func TestMB34ParticipationReconstructableFromEstate(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	if _, _, _, err := buildPermissionChain(t, s, "audit", "Collection Owner", "principal-owner", "Review"); err != nil {
		t.Fatalf("build chain: %v", err)
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-audit",
		Role:            "Collection Owner",
		RoleRef:         "role-mb34-audit",
		BindingRef:      "ab-mb34-audit",
		Operation:       "Review",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	}); err != nil {
		t.Fatalf("craft permission: %v", err)
	}
	first, err := s.EvaluateParticipation("principal-owner", "Review")
	if err != nil {
		t.Fatalf("first session evaluation: %v", err)
	}
	s.Close()
	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session over the same estate: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.EvaluateParticipation("principal-owner", "Review")
	if err != nil {
		t.Fatalf("fresh estate evaluation: %v", err)
	}
	if replayed.Outcome != first.Outcome || replayed.Reason != first.Reason ||
		replayed.AssignmentRef != first.AssignmentRef || replayed.BindingRef != first.BindingRef ||
		replayed.PermissionRef != first.PermissionRef {
		t.Fatalf("estate reconstruction diverged: %+v vs %+v", replayed, first)
	}
}

// Golden RAT-B3-4-4 (Authority binding and permission remain consistent):
// a permission whose Operation diverges from the referenced binding's
// Operation is refused typed, and a permission whose Role diverges from the
// referenced binding's Role is refused typed (AC-B3-4-4; ADDENDUM-04 INV-2).
// The declared-role hop is exercised first (permission Role vs declared role
// record Role); the binding hop is reachable because a permission may
// reference a binding bound to a different declared role record.
func TestMB34BindingPermissionConsistencyRefusals(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb34-cons",
		Role:          "Reviewer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb34-cons-approver",
		Role:          "Approver",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare approver role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-mb34-cons-approver",
		Role:         "Approver",
		RoleRef:      "role-mb34-cons-approver",
		Operation:    "Review",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	}); err != nil {
		t.Fatalf("bind approver role: %v", err)
	}
	// Operation divergence: the binding governs Review but the permission
	// declares Approve — refused at the binding-consistency hop.
	_, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-cons-op",
		Role:            "Approver",
		RoleRef:         "role-mb34-cons-approver",
		BindingRef:      "ab-mb34-cons-approver",
		Operation:       "Approve",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("operation divergence refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "diverges from the referenced authority binding") {
		t.Fatalf("operation divergence refusal does not disclose the consistency rule: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceOperationPermission, ID: "op-mb34-cons-op"}); present {
		t.Fatalf("refused operation-divergent permission was persisted")
	}
	// Role divergence through the declared-role hop: the permission names
	// Reviewer and references the Reviewer declared role record, but
	// realises the Approver binding — refused (AC-B3-4-4).
	_, err = s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-cons-role",
		Role:            "Reviewer",
		RoleRef:         "role-mb34-cons",
		BindingRef:      "ab-mb34-cons-approver",
		Operation:       "Review",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("role divergence refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "diverges from the referenced authority binding") {
		t.Fatalf("role divergence refusal does not disclose the consistency rule: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceOperationPermission, ID: "op-mb34-cons-role"}); present {
		t.Fatalf("refused role-divergent permission was persisted")
	}
}

// Golden RAT-B3-4-5 (Operation trace reconstructable): the full participation
// trace — which assignment, which binding, which permission decided — is
// reconstructable from the persisted documents alone, without any runtime
// state (AC-B3-4-3; INV-6).
func TestMB34OperationTraceReconstructable(t *testing.T) {
	s := openTestSession(t)
	role, assignment, binding, err := buildPermissionChain(t, s, "trace", "Knowledge Curator", "principal-curator", "Replay")
	if err != nil {
		t.Fatalf("build chain: %v", err)
	}
	permission, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-trace",
		Role:            "Knowledge Curator",
		RoleRef:         role.ID,
		BindingRef:      binding.ID,
		Operation:       "Replay",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err != nil {
		t.Fatalf("craft permission: %v", err)
	}
	roleDoc, err := s.Store.Retrieve(role)
	if err != nil {
		t.Fatalf("retrieve role: %v", err)
	}
	assignmentDoc, err := s.Store.Retrieve(assignment)
	if err != nil {
		t.Fatalf("retrieve assignment: %v", err)
	}
	bindingDoc, err := s.Store.Retrieve(binding)
	if err != nil {
		t.Fatalf("retrieve binding: %v", err)
	}
	permissionDoc, err := s.Store.Retrieve(permission)
	if err != nil {
		t.Fatalf("retrieve permission: %v", err)
	}
	// Each persisted document names its predecessor — the chain reads back
	// from the documents alone.
	for _, tc := range []struct {
		name string
		doc  []byte
		want []string
	}{
		{"role", roleDoc, []string{"role-mb34-trace", "Knowledge Curator", "FB-GOVERNANCE-ROLE"}},
		{"assignment", assignmentDoc, []string{"ra-mb34-trace", "role-mb34-trace", "principal-curator", "FB-GOVERNANCE-ROLE-ASSIGNMENT"}},
		{"binding", bindingDoc, []string{"ab-mb34-trace", "role-mb34-trace", "Replay", "FB-GOVERNANCE-AUTHORITY-BINDING"}},
		{"permission", permissionDoc, []string{"op-mb34-trace", "role-mb34-trace", "ab-mb34-trace", "Replay", "FB-GOVERNANCE-OPERATION-PERMISSION"}},
	} {
		for _, want := range tc.want {
			if !strings.Contains(string(tc.doc), want) {
				t.Fatalf("persisted %s document missing %q (RAT-B3-4-5 trace)", tc.name, want)
			}
		}
	}
	decision, err := s.EvaluateParticipation("principal-curator", "Replay")
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if decision.Outcome != AuthorityAuthorised || decision.PermissionRef != permission {
		t.Fatalf("trace decision = %s (%s), want AUTHORISED via %s", decision.Outcome, decision.Reason, permission.String())
	}
}

// Dark RAT-B3-4D-1 (Role exists but no permission): role standing and an
// authority binding without an operation permission is REFUSED — role
// standing and a binding are necessary but never sufficient (ADDENDUM-04 §2;
// AC-B3-4-3).
func TestMB34RefusedRoleExistsNoPermission(t *testing.T) {
	s := openTestSession(t)
	if _, _, _, err := buildPermissionChain(t, s, "d1", "Knowledge Curator", "principal-curator", "Review"); err != nil {
		t.Fatalf("build chain: %v", err)
	}
	decision, err := s.EvaluateParticipation("principal-curator", "Review")
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if decision.Outcome != AuthorityRefused {
		t.Fatalf("outcome = %s, want REFUSED", decision.Outcome)
	}
	if !strings.Contains(decision.Reason, "no active operation permission") {
		t.Fatalf("refusal does not disclose the permission-missing posture: %s", decision.Reason)
	}
	if decision.PermissionRef != (store.RecordRef{}) {
		t.Fatalf("refused decision discloses a permission %s, want none", decision.PermissionRef.String())
	}
}

// Dark RAT-B3-4D-2 (Permission exists but role assignment absent): a
// permission cannot authorise a principal who holds no attributed role
// standing — participation never follows from a binding and permission
// alone (BP-2; AC-B3-2-6).
func TestMB34RefusedPermissionExistsAssignmentMissing(t *testing.T) {
	s := openTestSession(t)
	role, binding, err := buildPermissionChainWithoutAssignment(t, s, "d2", "Reviewer", "Review")
	if err != nil {
		t.Fatalf("build chain: %v", err)
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-d2",
		Role:            "Reviewer",
		RoleRef:         role.ID,
		BindingRef:      binding.ID,
		Operation:       "Review",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	}); err != nil {
		t.Fatalf("craft permission: %v", err)
	}
	decision, err := s.EvaluateParticipation("principal-stranger", "Review")
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if decision.Outcome != AuthorityRefused {
		t.Fatalf("outcome = %s, want REFUSED", decision.Outcome)
	}
	if !strings.Contains(decision.Reason, "no active role assignment") {
		t.Fatalf("refusal does not disclose the assignment-missing posture: %s", decision.Reason)
	}
}

// Dark RAT-B3-4D-3 (Historic permission replay): a refused participation
// posture replays identically from the persisted estate in a fresh session
// — the refusal is a recorded governance evaluation, never ambient
// (AC-B3-4-1/3).
func TestMB34RefusedParticipationReplaysFromEstate(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open session: %v", err)
	}
	if _, _, _, err := buildPermissionChain(t, s, "d3", "Administrator", "principal-admin", "Role Assignment"); err != nil {
		t.Fatalf("build chain: %v", err)
	}
	// Role standing and a binding exist; no permission does — the refused
	// posture is the historic record under replay.
	refused, err := s.EvaluateParticipation("principal-admin", "Role Assignment")
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if refused.Outcome != AuthorityRefused {
		t.Fatalf("outcome = %s, want REFUSED", refused.Outcome)
	}
	s.Close()
	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.EvaluateParticipation("principal-admin", "Role Assignment")
	if err != nil {
		t.Fatalf("fresh evaluation: %v", err)
	}
	if replayed.Outcome != refused.Outcome || replayed.Reason != refused.Reason {
		t.Fatalf("refused decision did not replay identically: %+v vs %+v", replayed, refused)
	}
}

// Dark (E-ENUM-MEMBERSHIP): participation evaluation against an operation
// outside the closed ADDENDUM-03 §6 catalogue is refused typed —
// participation may only be evaluated against declared operations.
func TestMB34EvaluationRefusesUnknownOperation(t *testing.T) {
	s := openTestSession(t)
	_, err := s.EvaluateParticipation("principal-any", "Grant Capability")
	if err == nil || !store.IsET1(err) {
		t.Fatalf("unknown operation refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "closed") || !strings.Contains(err.Error(), "operation catalogue") {
		t.Fatalf("unknown operation refusal does not disclose the closed catalogue: %v", err)
	}
}

// Dark (permission lineage, FF-4 typed refusal): a permission against an
// unresolvable declared role record is refused typed at the session
// boundary — permission lineage (Declaration → Binding → Permission) must
// be reconstructable from persisted records alone (AC-B3-4-3).
func TestMB34PermissionRefusesMissingRoleRef(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-missing-001",
		Role:            "Reviewer",
		RoleRef:         "role-does-not-exist",
		BindingRef:      "ab-does-not-exist",
		Operation:       "Review",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("missing role ref refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "does not resolve in the estate") {
		t.Fatalf("missing role ref refusal does not disclose the lineage posture: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceOperationPermission, ID: "op-missing-001"}); present {
		t.Fatalf("refused missing-role-ref permission was persisted")
	}
}

// Dark (permission lineage, FF-4 typed refusal): a permission realising an
// unresolvable authority binding is refused typed — a permission realises a
// declared governance constraint and never stands alone (AC-B3-4-4).
func TestMB34PermissionRefusesMissingBindingRef(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb34-missing-binding",
		Role:          "Reviewer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	_, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-missing-002",
		Role:            "Reviewer",
		RoleRef:         "role-mb34-missing-binding",
		BindingRef:      "ab-does-not-exist",
		Operation:       "Review",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("missing binding ref refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "does not resolve in the estate") {
		t.Fatalf("missing binding ref refusal does not disclose the lineage posture: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceOperationPermission, ID: "op-missing-002"}); present {
		t.Fatalf("refused missing-binding-ref permission was persisted")
	}
}

// Dark (carriage): every missing permission field is refused typed at the
// craft hop and nothing is persisted — the runtime never invents a role, an
// operation, a permission actor, a basis or a lineage reference (PI-1).
// Verified through the certified craft path directly: the session-boundary
// guard (reference resolution, consistency, duplicate standing) fires before
// craft for well-formed carriage, so the craft-hop refusals are reachable
// here.
func TestMB34PermissionRefusesMissingCarriageFields(t *testing.T) {
	s := openTestSession(t)
	full := CreateRequest{
		Role:            "Reviewer",
		RoleRef:         "role-x",
		BindingRef:      "ab-x",
		Operation:       "Review",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	}
	cases := []struct {
		name    string
		mutate  func(*CreateRequest)
		wantMsg string
	}{
		{"missing role", func(r *CreateRequest) { r.Role = "" }, "carries no Role"},
		{"unknown role", func(r *CreateRequest) { r.Role = "Ratified" }, "closed ADR-0124 role model set"},
		{"missing operation", func(r *CreateRequest) { r.Operation = "" }, "carries no Operation"},
		{"unknown operation", func(r *CreateRequest) { r.Operation = "Grant Capability" }, "closed"},
		{"provider identity surface", func(r *CreateRequest) { r.ProviderIdentity = "provider-knowledge-corp" }, "never a provider authority grant"},
		{"confidence surface", func(r *CreateRequest) { r.Confidence = "0.86" }, "permissions never influence"},
		{"missing permitted by", func(r *CreateRequest) { r.PermittedBy = "" }, "carries no Permitted By"},
		{"missing permission basis", func(r *CreateRequest) { r.PermissionBasis = nil }, "carries no Permission Basis"},
		{"missing declared role ref", func(r *CreateRequest) { r.RoleRef = "" }, "carries no Declared Role reference"},
		{"missing authority binding ref", func(r *CreateRequest) { r.BindingRef = "" }, "carries no Authority Binding reference"},
	}
	for i, tc := range cases {
		req := full
		tc.mutate(&req)
		req.ID = "op-missing-" + string(rune('a'+i))
		_, err := CraftCreate(s.Revision(), ClassGovernanceOperationPermission, req)
		if err == nil || !store.IsET1(err) {
			t.Fatalf("%s: refusal is not typed ET-1: %v", tc.name, err)
		}
		if !strings.Contains(err.Error(), tc.wantMsg) {
			t.Fatalf("%s: refusal does not disclose the missing surface: %v", tc.name, err)
		}
		if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceOperationPermission, ID: req.ID}); present {
			t.Fatalf("%s: refused permission was persisted", tc.name)
		}
	}
}

// Dark (Duplicate Permission, ADR-0133 D-9): a second ACTIVE permission for
// the same declared role and operation pair is refused typed — permission
// standing changes are recorded as new governance facts, never silently
// re-declared. A different operation under the same role is a distinct
// governance evaluation and is admitted (pair-scoped posture).
func TestMB34PermissionRefusesDuplicatePermission(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb34-dup",
		Role:          "Governance Officer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-mb34-dup-review",
		Role:         "Governance Officer",
		RoleRef:      "role-mb34-dup",
		Operation:    "Review",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	}); err != nil {
		t.Fatalf("bind review: %v", err)
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-mb34-dup-escalate",
		Role:         "Governance Officer",
		RoleRef:      "role-mb34-dup",
		Operation:    "Escalate",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	}); err != nil {
		t.Fatalf("bind escalate: %v", err)
	}
	req := CreateRequest{
		Role:            "Governance Officer",
		RoleRef:         "role-mb34-dup",
		BindingRef:      "ab-mb34-dup-review",
		Operation:       "Review",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, withID(req, "op-dup-001")); err != nil {
		t.Fatalf("first permission: %v", err)
	}
	_, err := s.Create(ClassGovernanceOperationPermission, withID(req, "op-dup-002"))
	if err == nil || !store.IsET1(err) {
		t.Fatalf("duplicate permission refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate permission refusal does not disclose the standing rule: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceOperationPermission, ID: "op-dup-002"}); present {
		t.Fatalf("refused duplicate permission was persisted")
	}
	// A different operation under the same role is a distinct governance
	// evaluation and is admitted — the duplicate posture is pair-scoped.
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-dup-other-001",
		Role:            "Governance Officer",
		RoleRef:         "role-mb34-dup",
		BindingRef:      "ab-mb34-dup-escalate",
		Operation:       "Escalate",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	}); err != nil {
		t.Fatalf("distinct-operation permission refused: %v", err)
	}
}

// Failure RAT-B3-4F-1 (Permission attempts to influence confidence): a
// permission carrying a confidence surface is refused fail-closed —
// permissions never influence confidence (AC-B3-4-6; D13 posture).
func TestMB34PermissionRefusesConfidenceLeakage(t *testing.T) {
	s := openTestSession(t)
	_, err := CraftCreate(s.Revision(), ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-confidence-001",
		Role:            "Approver",
		Operation:       "Approve",
		PermittedBy:     "principal-officer",
		Confidence:      "0.86",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("confidence leakage refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "permissions never influence") {
		t.Fatalf("confidence leakage refusal does not disclose the confidence rule: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceOperationPermission, ID: "op-confidence-001"}); present {
		t.Fatalf("refused confidence-leakage permission was persisted")
	}
}

// Failure RAT-B3-4F-2 (Permission attempts to influence interpretation):
// the persisted permission record carries no meaning, interpretation,
// confidence, visibility or truth surface — permissions attach to operations
// and never to meaning (ADDENDUM-04 §3 hard implementation rule;
// AC-B3-4-5/6/7).
func TestMB34PermissionEmitsNoInterpretationInfluence(t *testing.T) {
	s := openTestSession(t)
	role, _, binding, err := buildPermissionChain(t, s, "interp", "Reviewer", "principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("build chain: %v", err)
	}
	permission, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-interp",
		Role:            "Reviewer",
		RoleRef:         role.ID,
		BindingRef:      binding.ID,
		Operation:       "Review",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err != nil {
		t.Fatalf("craft: %v", err)
	}
	doc, err := s.Store.Retrieve(permission)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	for _, forbidden := range []string{"interpret", "classify truth", "confidence", "visibility", "meaning", "truth"} {
		if strings.Contains(strings.ToLower(string(doc)), forbidden) {
			t.Fatalf("permission record carries interpretation-influencing content %q (AC-B3-4-5/6/7; RAT-B3-4F-2)", forbidden)
		}
	}
}

// Failure RAT-B3-4F-3 (Permission attempts to authenticate) and RAT-B3-4F-4
// (Capability-token behaviour emerges): the permission surface exposes no
// authentication behaviour and no capability/token grant behaviour — a
// permission is a declared, attributed operation-participation constraint,
// never a credential, capability token, authentication record or trust
// verdict (INV-3; AC-B3-4-8; C-B3-1).
func TestMB34PermissionEmitsNoAuthenticationOrCapabilityContent(t *testing.T) {
	s := openTestSession(t)
	role, _, binding, err := buildPermissionChain(t, s, "noauth", "Approver", "principal-approver", "Approve")
	if err != nil {
		t.Fatalf("build chain: %v", err)
	}
	permission, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-noauth",
		Role:            "Approver",
		RoleRef:         role.ID,
		BindingRef:      binding.ID,
		Operation:       "Approve",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err != nil {
		t.Fatalf("craft: %v", err)
	}
	doc, err := s.Store.Retrieve(permission)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	for _, forbidden := range []string{"grant", "credential", "token", "password", "authenticate", "capability"} {
		if strings.Contains(strings.ToLower(string(doc)), forbidden) {
			t.Fatalf("permission record carries authority-bearing content %q (AC-B3-4-8; INV-3; RAT-B3-4F-3/F-4)", forbidden)
		}
	}
	// Capability-grant behaviour is not implemented anywhere on the
	// permission surface: no capability family resolves through the operator
	// scheme (ADDENDUM-04 §7 explicit non-goals).
	if _, ok := SchemeForClass("capability-token"); ok {
		t.Fatalf("capability-token family resolves through the operator scheme (RAT-B3-4F-4: capability-grant behaviour must not exist)")
	}
}

// Failure RAT-B3-4F-5 (Permission grants authority directly): a permission
// never grants authority — with role standing absent, both the M-B3-3
// authority evaluation and the M-B3-4 participation evaluation REFUSE despite
// the permission existing; authority remains governance-evaluated through the
// binding chain (INV-4).
func TestMB34PermissionGrantsNoAuthorityDirectly(t *testing.T) {
	s := openTestSession(t)
	role, binding, err := buildPermissionChainWithoutAssignment(t, s, "f5", "Reviewer", "Review")
	if err != nil {
		t.Fatalf("build chain: %v", err)
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-f5",
		Role:            "Reviewer",
		RoleRef:         role.ID,
		BindingRef:      binding.ID,
		Operation:       "Review",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	}); err != nil {
		t.Fatalf("craft permission: %v", err)
	}
	authority, err := s.EvaluateAuthority("principal-stranger", "Review")
	if err != nil {
		t.Fatalf("evaluate authority: %v", err)
	}
	if authority.Outcome != AuthorityRefused {
		t.Fatalf("authority outcome = %s, want REFUSED (a permission never grants authority directly)", authority.Outcome)
	}
	participation, err := s.EvaluateParticipation("principal-stranger", "Review")
	if err != nil {
		t.Fatalf("evaluate participation: %v", err)
	}
	if participation.Outcome != AuthorityRefused {
		t.Fatalf("participation outcome = %s, want REFUSED (no role assignment)", participation.Outcome)
	}
}

// Permission records are immutable governance facts: supersession is refused
// via the supersession discipline (UPS-9: the class declares no Supersedes
// binding) — the permission cannot be advanced as an authority-mutating
// successor surface.
func TestMB34PermissionRefusesSupersession(t *testing.T) {
	s := openTestSession(t)
	role, _, binding, err := buildPermissionChain(t, s, "ups", "Approver", "principal-approver", "Approve")
	if err != nil {
		t.Fatalf("build chain: %v", err)
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb34-ups",
		Role:            "Approver",
		RoleRef:         role.ID,
		BindingRef:      binding.ID,
		Operation:       "Approve",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	}); err != nil {
		t.Fatalf("craft: %v", err)
	}
	_, _, err = s.Update(ClassGovernanceOperationPermission, "op-mb34-ups", CreateRequest{
		Role:            "Approver",
		RoleRef:         role.ID,
		BindingRef:      binding.ID,
		Operation:       "Approve",
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err == nil {
		t.Fatalf("permission update succeeded; the class declares no Supersedes binding (UPS-9)")
	}
	if !strings.Contains(err.Error(), "does not declare a Supersedes binding (UPS-9)") {
		t.Fatalf("permission update refusal does not disclose the UPS-9 rule: %v", err)
	}
}

// Permission craft is deterministic: two identical permission requests
// (distinct identities) render byte-identical documents apart from the
// declared identity — no wall-clock injection, no ambient state (PermittedAt
// defaults to the canonical corpus instant, recorded never ambient,
// ADR-0136 D-11).
func TestMB34PermissionDeterministic(t *testing.T) {
	s := openTestSession(t)
	mk := func(id string) CreateRequest {
		return CreateRequest{
			ID:              id,
			Role:            "Administrator",
			RoleRef:         "role-mb34-det",
			BindingRef:      "ab-mb34-det",
			Operation:       "Role Assignment",
			PermittedBy:     "principal-root",
			PermissionBasis: map[string]any{"owning determination": "ADDENDUM-04"},
		}
	}
	d1, err := CraftCreate(s.Revision(), ClassGovernanceOperationPermission, mk("op-det-001"))
	if err != nil {
		t.Fatalf("first permission craft: %v", err)
	}
	d2, err := CraftCreate(s.Revision(), ClassGovernanceOperationPermission, mk("op-det-002"))
	if err != nil {
		t.Fatalf("second permission craft: %v", err)
	}
	a1, a2 := string(d1), string(d2)
	a1 = strings.Replace(a1, "op-det-001", "ID", 1)
	a2 = strings.Replace(a2, "op-det-002", "ID", 1)
	if a1 != a2 {
		t.Fatalf("identical permissions rendered divergent documents:\n--- first ---\n%s\n--- second ---\n%s", a1, a2)
	}
}

// buildPermissionChain composes the declared-role, role-assignment and
// authority-binding predecessors of an operation permission, with suffix-
// scoped identities so tests cannot collide. It returns the persisted
// record references in chain order.
func buildPermissionChain(t *testing.T, s *Session, suffix, role, assignee, operation string) (store.RecordRef, store.RecordRef, store.RecordRef, error) {
	t.Helper()
	roleRef, bindingRef, err := buildPermissionChainWithoutAssignment(t, s, suffix, role, operation)
	if err != nil {
		return store.RecordRef{}, store.RecordRef{}, store.RecordRef{}, err
	}
	assignmentRef, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-mb34-" + suffix,
		Role:            role,
		RoleRef:         roleRef.ID,
		Assignee:        assignee,
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err != nil {
		return store.RecordRef{}, store.RecordRef{}, store.RecordRef{}, err
	}
	return roleRef, assignmentRef, bindingRef, nil
}

// buildPermissionChainWithoutAssignment composes the declared-role and
// authority-binding predecessors only (dark postures where role standing
// must be absent).
func buildPermissionChainWithoutAssignment(t *testing.T, s *Session, suffix, role, operation string) (store.RecordRef, store.RecordRef, error) {
	t.Helper()
	roleRef, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb34-" + suffix,
		Role:          role,
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err != nil {
		return store.RecordRef{}, store.RecordRef{}, err
	}
	bindingRef, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-mb34-" + suffix,
		Role:         role,
		RoleRef:      roleRef.ID,
		Operation:    operation,
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	})
	if err != nil {
		return store.RecordRef{}, store.RecordRef{}, err
	}
	return roleRef, bindingRef, nil
}
