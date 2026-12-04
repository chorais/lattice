package operator

import (
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/store"
)

// WS-B-3 M-B3-3 · AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-03 ·
// deliverables M-B3-3-D1..D4 Governance Operation Catalogue, Role Authority
// Binding Matrix, Authority Evaluation Rules and Replayable Authority
// Decision Model.
//
// Golden RAT-B3-3-1 (Valid Governance Operation) and RAT-B3-3-2 (Valid
// Review Decision): a declared role, an attributed assignment and an
// authority binding compose into an AUTHORISED governance evaluation. The
// binding binds which role may perform which operation — and nothing more
// (ADDENDUM-03 §4) — and the evaluation is reconstructable from persisted
// records alone (AC-B3-3-9).
func TestMB33AuthorityBindingGoldenGovernanceOperation(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-001",
		Role:          "Reviewer",
		DeclaredBasis: map[string]any{"owning determination": "AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:         "ra-mb33-001",
		Role:       "Reviewer",
		RoleRef:    "role-mb33-001",
		Assignee:   "principal-reviewer",
		AssignedBy: "principal-officer",
		AssignmentBasis: map[string]any{
			"owning determination": "AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-02",
			"outcome":              "assigned",
		},
	}); err != nil {
		t.Fatalf("assign role: %v", err)
	}
	ref, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:        "ab-mb33-001",
		Role:      "Reviewer",
		RoleRef:   "role-mb33-001",
		Operation: "Review",
		BoundBy:   "principal-officer",
		BindingBasis: map[string]any{
			"owning determination": "AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-03",
			"outcome":              "bound",
		},
	})
	if err != nil {
		t.Fatalf("craft authority binding: %v", err)
	}
	if ref.ID != "ab-mb33-001" || ref.Class != ClassGovernanceAuthorityBinding {
		t.Fatalf("craft ref = %s, want %s/ab-mb33-001", ref.String(), ClassGovernanceAuthorityBinding)
	}
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve binding by declared identity: %v", err)
	}
	for _, want := range []string{
		"ab-mb33-001",
		"Reviewer",
		"role-mb33-001",
		"Review",
		"principal-officer",
		"AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01 ADDENDUM-03",
		"FB-GOVERNANCE-AUTHORITY-BINDING",
		"Bound By",
		"Bound At",
		"Binding Basis",
	} {
		if !strings.Contains(string(doc), want) {
			t.Fatalf("persisted binding document missing %q", want)
		}
	}
	decision, err := s.EvaluateAuthority("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("evaluate authority: %v", err)
	}
	if decision.Outcome != AuthorityAuthorised {
		t.Fatalf("authority outcome = %s (%s), want AUTHORISED", decision.Outcome, decision.Reason)
	}
	if decision.AssignmentRef != (store.RecordRef{Class: ClassGovernanceRoleAssignment, ID: "ra-mb33-001"}) {
		t.Fatalf("decision discloses assignment %s, want ra-mb33-001", decision.AssignmentRef.String())
	}
	if decision.BindingRef != (store.RecordRef{Class: ClassGovernanceAuthorityBinding, ID: "ab-mb33-001"}) {
		t.Fatalf("decision discloses binding %s, want ab-mb33-001", decision.BindingRef.String())
	}
}

// Golden RAT-B3-3-3 (Valid Promotion Decision): an Approver bound to the
// Promote operation evaluates AUTHORISED — governance operations compose
// per binding, not per role identity (INV-2: the catalogue operation is the
// governed surface).
func TestMB33AuthorityBindingGoldenPromotionDecision(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-prom",
		Role:          "Approver",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-mb33-prom",
		Role:            "Approver",
		RoleRef:         "role-mb33-prom",
		Assignee:        "principal-approver",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	}); err != nil {
		t.Fatalf("assign role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-mb33-prom",
		Role:         "Approver",
		RoleRef:      "role-mb33-prom",
		Operation:    "Promote",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	}); err != nil {
		t.Fatalf("bind operation: %v", err)
	}
	decision, err := s.EvaluateAuthority("principal-approver", "Promote")
	if err != nil {
		t.Fatalf("evaluate authority: %v", err)
	}
	if decision.Outcome != AuthorityAuthorised {
		t.Fatalf("authority outcome = %s (%s), want AUTHORISED", decision.Outcome, decision.Reason)
	}
	// Scope discipline: the same principal is NOT authorised for an
	// operation the binding does not govern — the binding answers one
	// role/operation pair and nothing more (ADDENDUM-03 §4).
	other, err := s.EvaluateAuthority("principal-approver", "Replay")
	if err != nil {
		t.Fatalf("evaluate other operation: %v", err)
	}
	if other.Outcome != AuthorityRefused {
		t.Fatalf("unbinded operation outcome = %s, want REFUSED (binding scope is one pair)", other.Outcome)
	}
}

// Golden RAT-B3-3-4 (Authority Replay): the evaluation is pure and
// replay-identical — repeated evaluation over the same persisted estate
// returns the same outcome, reason and disclosed records, with no
// wall-clock input (AC-B3-3-9: authority decisions are reconstructable
// from persisted records; INV-6: lineage survives replay).
func TestMB33AuthorityDecisionReplayIdentical(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-replay",
		Role:          "Governance Officer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-mb33-replay",
		Role:            "Governance Officer",
		RoleRef:         "role-mb33-replay",
		Assignee:        "principal-officer",
		AssignedBy:      "principal-root",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	}); err != nil {
		t.Fatalf("assign role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-mb33-replay",
		Role:         "Governance Officer",
		RoleRef:      "role-mb33-replay",
		Operation:    "Escalate",
		BoundBy:      "principal-root",
		BindingBasis: map[string]any{"outcome": "bound"},
	}); err != nil {
		t.Fatalf("bind operation: %v", err)
	}
	first, err := s.EvaluateAuthority("principal-officer", "Escalate")
	if err != nil {
		t.Fatalf("first evaluation: %v", err)
	}
	for i := 0; i < 3; i++ {
		again, err := s.EvaluateAuthority("principal-officer", "Escalate")
		if err != nil {
			t.Fatalf("replay %d: %v", i, err)
		}
		if again.Outcome != first.Outcome || again.Reason != first.Reason ||
			again.AssignmentRef != first.AssignmentRef || again.BindingRef != first.BindingRef {
			t.Fatalf("replay %d diverged: %+v vs %+v", i, again, first)
		}
	}
}

// Golden RAT-B3-3-5 (Audit Reconstruction): the authority decision is
// reconstructable from persisted records alone — a fresh session over the
// same estate (no in-memory state carried across) evaluates identically
// (AC-B3-3-9; INV-6).
func TestMB33AuthorityDecisionReconstructableFromEstate(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-audit",
		Role:          "Collection Owner",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-mb33-audit",
		Role:            "Collection Owner",
		RoleRef:         "role-mb33-audit",
		Assignee:        "principal-owner",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	}); err != nil {
		t.Fatalf("assign role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-mb33-audit",
		Role:         "Collection Owner",
		RoleRef:      "role-mb33-audit",
		Operation:    "Review",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	}); err != nil {
		t.Fatalf("bind operation: %v", err)
	}
	first, err := s.EvaluateAuthority("principal-owner", "Review")
	if err != nil {
		t.Fatalf("first session evaluation: %v", err)
	}
	s.Close()
	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session over the same estate: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.EvaluateAuthority("principal-owner", "Review")
	if err != nil {
		t.Fatalf("fresh estate evaluation: %v", err)
	}
	if replayed.Outcome != first.Outcome || replayed.Reason != first.Reason ||
		replayed.AssignmentRef != first.AssignmentRef || replayed.BindingRef != first.BindingRef {
		t.Fatalf("estate reconstruction diverged: %+v vs %+v", replayed, first)
	}
}

// Dark RAT-B3-3D-1 (Role Exists, No Binding): role standing without an
// authority binding is REFUSED — role standing alone is never authority
// (assignments never create authority automatically, AC-B3-2-6; BP-3).
func TestMB33AuthorityRefusedRoleExistsNoBinding(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-d1",
		Role:          "Knowledge Curator",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-mb33-d1",
		Role:            "Knowledge Curator",
		RoleRef:         "role-mb33-d1",
		Assignee:        "principal-curator",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	}); err != nil {
		t.Fatalf("assign role: %v", err)
	}
	decision, err := s.EvaluateAuthority("principal-curator", "Review")
	if err != nil {
		t.Fatalf("evaluate: %v", err)
	}
	if decision.Outcome != AuthorityRefused {
		t.Fatalf("outcome = %s, want REFUSED", decision.Outcome)
	}
	if !strings.Contains(decision.Reason, "no active authority binding") {
		t.Fatalf("refusal does not disclose the binding-missing posture: %s", decision.Reason)
	}
}

// Dark RAT-B3-3D-2 (Binding Exists, Assignment Missing): an authority
// binding cannot authorise a principal who holds no attributed role
// standing — authority never follows from a binding alone (BP-2/2A; AC-B3-2-6).
func TestMB33AuthorityRefusedBindingExistsAssignmentMissing(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-d2",
		Role:          "Reviewer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-mb33-d2",
		Role:         "Reviewer",
		RoleRef:      "role-mb33-d2",
		Operation:    "Review",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	}); err != nil {
		t.Fatalf("bind operation: %v", err)
	}
	decision, err := s.EvaluateAuthority("principal-stranger", "Review")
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

// Dark RAT-B3-3D-3 (Historic Authority Replay): a refusal is as
// reconstructable as an authorisation — the refused posture replays
// identically from the persisted estate in a fresh session (AC-B3-3-9;
// the refusal is a recorded governance evaluation, never ambient).
func TestMB33RefusedDecisionReplaysFromEstate(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open session: %v", err)
	}
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-d3",
		Role:          "Administrator",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-mb33-d3",
		Role:            "Administrator",
		RoleRef:         "role-mb33-d3",
		Assignee:        "principal-admin",
		AssignedBy:      "principal-root",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	}); err != nil {
		t.Fatalf("assign role: %v", err)
	}
	// Role standing exists; no binding does — the refused posture is the
	// historic record under replay.
	refused, err := s.EvaluateAuthority("principal-admin", "Role Assignment")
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
	replayed, err := fresh.EvaluateAuthority("principal-admin", "Role Assignment")
	if err != nil {
		t.Fatalf("fresh evaluation: %v", err)
	}
	if replayed.Outcome != refused.Outcome || replayed.Reason != refused.Reason {
		t.Fatalf("refused decision did not replay identically: %+v vs %+v", replayed, refused)
	}
}

// Dark (E-ENUM-MEMBERSHIP): evaluation against an operation outside the
// closed ADDENDUM-03 §6 catalogue is refused typed — authority may only be
// evaluated against declared operations.
func TestMB33EvaluationRefusesUnknownOperation(t *testing.T) {
	s := openTestSession(t)
	_, err := s.EvaluateAuthority("principal-any", "Grant Capability")
	if err == nil || !store.IsET1(err) {
		t.Fatalf("unknown operation refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "closed") || !strings.Contains(err.Error(), "operation catalogue") {
		t.Fatalf("unknown operation refusal does not disclose the closed catalogue: %v", err)
	}
}

// Dark (binding lineage, FF-4 typed refusal): a binding against an
// unresolvable declared role record is refused typed at the session
// boundary — binding lineage (Declaration → Binding) must be
// reconstructable from persisted records alone (AC-B3-3-9).
func TestMB33BindingRefusesMissingRoleRef(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-missing-001",
		Role:         "Reviewer",
		RoleRef:      "role-does-not-exist",
		Operation:    "Review",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("missing role ref refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "does not resolve in the estate") {
		t.Fatalf("missing role ref refusal does not disclose the lineage posture: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceAuthorityBinding, ID: "ab-missing-001"}); present {
		t.Fatalf("refused missing-role-ref binding was persisted")
	}
}

// Dark (role consistency, INV-2): a binding whose Role diverges from the
// declared role record's declared Role is refused typed — a binding that
// names one role and declares another would corrupt binding lineage.
func TestMB33BindingRefusesRoleConsistencyDivergence(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-cons",
		Role:          "Reviewer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	_, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-diverge-001",
		Role:         "Approver",
		RoleRef:      "role-mb33-cons",
		Operation:    "Approve",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("role consistency refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "diverges from the declared role record") {
		t.Fatalf("role consistency refusal does not disclose the consistency rule: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceAuthorityBinding, ID: "ab-diverge-001"}); present {
		t.Fatalf("refused divergent binding was persisted")
	}
}

// Dark (Duplicate Binding, ADR-0133 D-9): a second ACTIVE binding for the
// same role/operation pair is refused typed — binding standing changes are
// recorded as new governance facts, never silently re-declared.
func TestMB33BindingRefusesDuplicateBinding(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-dup",
		Role:          "Governance Officer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	req := CreateRequest{
		Role:         "Governance Officer",
		RoleRef:      "role-mb33-dup",
		Operation:    "Review",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, withID(req, "ab-dup-001")); err != nil {
		t.Fatalf("first binding: %v", err)
	}
	_, err := s.Create(ClassGovernanceAuthorityBinding, withID(req, "ab-dup-002"))
	if err == nil || !store.IsET1(err) {
		t.Fatalf("duplicate binding refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate binding refusal does not disclose the standing rule: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceAuthorityBinding, ID: "ab-dup-002"}); present {
		t.Fatalf("refused duplicate binding was persisted")
	}
	// A different operation under the same role is a distinct governance
	// evaluation and is admitted — the duplicate posture is pair-scoped.
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-dup-other-001",
		Role:         "Governance Officer",
		RoleRef:      "role-mb33-dup",
		Operation:    "Escalate",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	}); err != nil {
		t.Fatalf("distinct-operation binding refused: %v", err)
	}
}

// Dark (carriage): every missing binding field is refused typed at the
// craft hop and nothing is persisted — the runtime never invents a role, an
// operation, a binding actor, a basis or a lineage reference (PI-1).
// Verified through the certified craft path directly: the session-boundary
// guard (missing reference, role consistency, duplicate standing) fires
// before craft for well-formed carriage, so the craft-hop refusals are
// reachable here with blank lineage references.
func TestMB33BindingRefusesMissingCarriageFields(t *testing.T) {
	s := openTestSession(t)
	full := CreateRequest{
		Role:         "Reviewer",
		RoleRef:      "",
		Operation:    "Review",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	}
	cases := []struct {
		name    string
		mutate  func(*CreateRequest)
		wantMsg string
	}{
		{"missing role", func(r *CreateRequest) { r.Role = "" }, "carries no Role"},
		{"missing operation", func(r *CreateRequest) { r.Operation = "" }, "carries no Operation"},
		{"missing bound by", func(r *CreateRequest) { r.BoundBy = "" }, "carries no Bound By"},
		{"missing binding basis", func(r *CreateRequest) { r.BindingBasis = nil }, "carries no Binding Basis"},
		{"missing declared role ref", func(r *CreateRequest) { r.RoleRef = "" }, "carries no Declared Role"},
		{"unknown role", func(r *CreateRequest) { r.Role = "Ratified" }, "closed ADR-0124 role model set"},
		{"unknown operation", func(r *CreateRequest) { r.Operation = "Grant Capability" }, "closed"},
	}
	for i, tc := range cases {
		req := full
		tc.mutate(&req)
		req.ID = "ab-missing-" + string(rune('a'+i))
		_, err := CraftCreate(s.Revision(), ClassGovernanceAuthorityBinding, req)
		if err == nil || !store.IsET1(err) {
			t.Fatalf("%s: refusal is not typed ET-1: %v", tc.name, err)
		}
		if !strings.Contains(err.Error(), tc.wantMsg) {
			t.Fatalf("%s: refusal does not disclose the missing field: %v", tc.name, err)
		}
		if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceAuthorityBinding, ID: req.ID}); present {
			t.Fatalf("%s: refused binding was persisted", tc.name)
		}
	}
}

// Failure RAT-B3-3F-1 (Provider Authority Leakage): a binding carrying a
// provider identity surface is refused fail-closed — provider identity is
// provenance, never authority (DP-ID-C; AC-B3-3-7; INV-4).
func TestMB33BindingRefusesProviderAuthorityLeakage(t *testing.T) {
	s := openTestSession(t)
	_, err := CraftCreate(s.Revision(), ClassGovernanceAuthorityBinding, CreateRequest{
		ID:               "ab-provider-001",
		Role:             "Reviewer",
		Operation:        "Review",
		BoundBy:          "principal-officer",
		ProviderIdentity: "provider-knowledge-corp",
		BindingBasis:     map[string]any{"outcome": "bound"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("provider authority leakage refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "never authority") {
		t.Fatalf("provider leakage refusal does not disclose the provenance rule: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceAuthorityBinding, ID: "ab-provider-001"}); present {
		t.Fatalf("refused provider-leakage binding was persisted")
	}
}

// Failure RAT-B3-3F-2 (Confidence Authority Leakage): a binding carrying a
// confidence surface is refused fail-closed — confidence never becomes
// authority (D13; AC-B3-3-8; INV-4).
func TestMB33BindingRefusesConfidenceAuthorityLeakage(t *testing.T) {
	s := openTestSession(t)
	_, err := CraftCreate(s.Revision(), ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-confidence-001",
		Role:         "Approver",
		Operation:    "Approve",
		BoundBy:      "principal-officer",
		Confidence:   "0.86",
		BindingBasis: map[string]any{"outcome": "bound"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("confidence authority leakage refusal is not typed ET-1: %v", err)
	}
	if !strings.Contains(err.Error(), "never becomes authority") {
		t.Fatalf("confidence leakage refusal does not disclose the D13 rule: %v", err)
	}
	if present, _ := s.Store.Exists(store.RecordRef{Class: ClassGovernanceAuthorityBinding, ID: "ab-confidence-001"}); present {
		t.Fatalf("refused confidence-leakage binding was persisted")
	}
}

// Failure RAT-B3-3F-3 (Authentication Leakage) and RAT-B3-3F-4
// (Capability-Grant Behaviour): the binding surface exposes no
// authentication behaviour and no capability/token grant behaviour — a
// binding is a governance constraint, never a credential, capability token,
// permission grant, authentication record or trust verdict (INV-3;
// AC-B3-3-5/6; C-B3-1: roles are not credentials).
func TestMB33BindingEmitsNoAuthenticationOrCapabilityContent(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-noauth",
		Role:          "Approver",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	ref, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-noauth-001",
		Role:         "Approver",
		RoleRef:      "role-mb33-noauth",
		Operation:    "Approve",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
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
			t.Fatalf("binding record carries authority-bearing content %q (AC-B3-3-5/6; INV-3; RAT-B3-3F-3/F-4)", forbidden)
		}
	}
	// Capability-grant behaviour is not implemented anywhere on the binding
	// surface: no capability family resolves through the operator scheme
	// (ADDENDUM-03 §7 explicit non-goals).
	if _, ok := SchemeForClass("capability-token"); ok {
		t.Fatalf("capability-token family resolves through the operator scheme (RAT-B3-3F-4: capability-grant behaviour must not exist)")
	}
}

// Binding records are immutable governance facts: supersession is refused
// via the supersession discipline (UPS-9: the class declares no Supersedes
// binding) — the binding cannot be advanced as an authority-mutating
// successor surface.
func TestMB33BindingRefusesSupersession(t *testing.T) {
	s := openTestSession(t)
	if _, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb33-ups",
		Role:          "Approver",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	}); err != nil {
		t.Fatalf("declare role: %v", err)
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-ups-001",
		Role:         "Approver",
		RoleRef:      "role-mb33-ups",
		Operation:    "Approve",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	}); err != nil {
		t.Fatalf("craft: %v", err)
	}
	_, _, err := s.Update(ClassGovernanceAuthorityBinding, "ab-ups-001", CreateRequest{
		Role:         "Approver",
		RoleRef:      "role-mb33-ups",
		Operation:    "Approve",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	})
	if err == nil {
		t.Fatalf("binding update succeeded; the class declares no Supersedes binding (UPS-9)")
	}
	if !strings.Contains(err.Error(), "does not declare a Supersedes binding (UPS-9)") {
		t.Fatalf("binding update refusal does not disclose the UPS-9 rule: %v", err)
	}
}

// Binding craft is deterministic: two identical binding requests (distinct
// identities) render byte-identical documents apart from the declared
// identity — no wall-clock injection, no ambient state (BoundAt defaults to
// the canonical corpus instant, recorded never ambient, ADR-0136 D-11).
func TestMB33BindingDeterministic(t *testing.T) {
	s := openTestSession(t)
	mk := func(id string) CreateRequest {
		return CreateRequest{
			ID:           id,
			Role:         "Administrator",
			RoleRef:      "role-mb33-det",
			Operation:    "Role Assignment",
			BoundBy:      "principal-root",
			BindingBasis: map[string]any{"owning determination": "ADDENDUM-03"},
		}
	}
	d1, err := CraftCreate(s.Revision(), ClassGovernanceAuthorityBinding, mk("ab-det-001"))
	if err != nil {
		t.Fatalf("first binding craft: %v", err)
	}
	d2, err := CraftCreate(s.Revision(), ClassGovernanceAuthorityBinding, mk("ab-det-002"))
	if err != nil {
		t.Fatalf("second binding craft: %v", err)
	}
	a1, a2 := string(d1), string(d2)
	a1 = strings.Replace(a1, "ab-det-001", "ID", 1)
	a2 = strings.Replace(a2, "ab-det-002", "ID", 1)
	if a1 != a2 {
		t.Fatalf("identical bindings rendered divergent documents:\n--- first ---\n%s\n--- second ---\n%s", a1, a2)
	}
}

// openSessionAt opens a filesystem-provider session over an existing
// location (estate reconstruction and replay pins).
func openSessionAt(loc string) (*Session, error) {
	return Open(invocation.ProviderSpec{Name: "filesystem", Location: loc})
}
