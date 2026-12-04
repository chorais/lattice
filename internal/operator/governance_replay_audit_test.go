package operator

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/fs"
)

// WS-B-3 M-B3-5 Replay & Audit Verification (AUTHORITY-ECOS-F-15-WS-B-3-
// COMMISSION-ADDENDUM-05). The milestone introduces no new contract, no new
// runtime behaviour and no new governance mechanism: this estate verifies
// that the complete Option-C governance chain — Role → Assignment →
// Authority Binding → Operation Permission → Participation Decision — is
// replayable, auditable, attributable, deterministic and governable using
// persisted records alone (AC-B3-5-1..10).

// buildFullGovernanceChain composes the complete four-record Option-C chain
// with suffix-scoped identities: declared role, role assignment, authority
// binding and the operation permission realising the binding.
func buildFullGovernanceChain(t *testing.T, s *Session, suffix, role, assignee, operation string) (store.RecordRef, store.RecordRef, store.RecordRef, store.RecordRef) {
	t.Helper()
	roleRef, assignmentRef, bindingRef, err := buildPermissionChain(t, s, suffix, role, assignee, operation)
	if err != nil {
		t.Fatalf("build governance chain %s: %v", suffix, err)
	}
	permissionRef, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID:              "op-mb35-" + suffix,
		Role:            role,
		RoleRef:         roleRef.ID,
		BindingRef:      bindingRef.ID,
		Operation:       operation,
		PermittedBy:     "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err != nil {
		t.Fatalf("craft permission %s: %v", suffix, err)
	}
	return roleRef, assignmentRef, bindingRef, permissionRef
}

// retireViaCarrier retires a governance chain through the repository
// tombstone carrier (Layer.Retire — the sole retirement path, DEL-1). The
// operator retire surface does not supply governance carriage for the
// governance classes (M-B3-1 D4 disclosure), so the tombstone document is
// crafted with the target class's full carriage and carries the typed
// repository-retirement marker naming its target. This is the existing
// runtime surface exercised at test level — no new runtime behaviour.
func retireViaCarrier(t *testing.T, s *Session, class string, obj any, targetID, tombstoneID string) store.RecordRef {
	t.Helper()
	mark(obj, map[string]any{"target_class": class, "target_id": targetID})
	doc, err := document(s.Revision(), class, obj)
	if err != nil {
		t.Fatalf("craft tombstone document %s/%s: %v", class, tombstoneID, err)
	}
	ref, err := s.Layer.Retire(doc)
	if err != nil {
		t.Fatalf("retire %s/%s through the tombstone carrier: %v", class, tombstoneID, err)
	}
	return ref
}

// craftRoleObject crafts a declared role object without persisting it.
func craftRoleObject(t *testing.T, s *Session, id, role string) any {
	t.Helper()
	obj, err := craftGovernanceRole(CreateRequest{
		ID:            id,
		Role:          role,
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err != nil {
		t.Fatalf("craft role object %s: %v", id, err)
	}
	return obj
}

// craftAssignmentObject crafts a role assignment object without persisting
// it (the tombstone carries the full assignment carriage).
func craftAssignmentObject(t *testing.T, s *Session, id, role, roleRefID, assignee string) any {
	t.Helper()
	obj, err := craftGovernanceRoleAssignment(CreateRequest{
		ID:              id,
		Role:            role,
		RoleRef:         roleRefID,
		Assignee:        assignee,
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err != nil {
		t.Fatalf("craft assignment object %s: %v", id, err)
	}
	return obj
}

// craftBindingObject crafts an authority binding object without persisting
// it.
func craftBindingObject(t *testing.T, s *Session, id, role, roleRefID, operation string) any {
	t.Helper()
	obj, err := craftGovernanceAuthorityBinding(CreateRequest{
		ID:           id,
		Role:         role,
		RoleRef:      roleRefID,
		Operation:    operation,
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	})
	if err != nil {
		t.Fatalf("craft binding object %s: %v", id, err)
	}
	return obj
}

// --- Golden: RAT-B3-5-1..4 (per-record replay) ------------------------------

// TestMB35RoleReplay pins RAT-B3-5-1 (role replay): a declared governance
// role persists, reloads and replays byte-identically from persisted records
// alone — a fresh session over the same estate retrieves the identical
// document and the identical status (AC-B3-5-1).
func TestMB35RoleReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb35-replay",
		Role:          "Governance Officer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err != nil {
		t.Fatalf("declare role: %v", err)
	}
	stored, err := s.Store.Retrieve(roleRef)
	if err != nil {
		t.Fatalf("retrieve role: %v", err)
	}
	firstStatus, err := s.Status(ClassGovernanceRole, roleRef.ID)
	if err != nil {
		t.Fatalf("first status: %v", err)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.Store.Retrieve(roleRef)
	if err != nil {
		t.Fatalf("fresh retrieval: %v", err)
	}
	if !bytes.Equal(replayed, stored) {
		t.Fatalf("role replay diverged:\n--- first ---\n%s\n--- replayed ---\n%s", stored, replayed)
	}
	_, state, err := fresh.Layer.CurrentOf(roleRef)
	if err != nil || state != repository.ChainActive {
		t.Fatalf("fresh chain state: %v %v", state, err)
	}
	freshStatus, err := fresh.Status(ClassGovernanceRole, roleRef.ID)
	if err != nil {
		t.Fatalf("fresh status: %v", err)
	}
	if freshStatus.Found != firstStatus.Found || freshStatus.State != firstStatus.State ||
		freshStatus.Ref != firstStatus.Ref || freshStatus.Address != firstStatus.Address {
		t.Fatalf("status replay diverged: found %v/%v state %q/%q ref %v/%v",
			freshStatus.Found, firstStatus.Found, freshStatus.State, firstStatus.State, freshStatus.Ref, firstStatus.Ref)
	}
}

// TestMB35AssignmentReplay pins RAT-B3-5-2 (assignment replay): an
// attributed role assignment persists, reloads and replays byte-identically,
// with the full attribution carriage (Assigned By / Assigned At / Assignment
// Basis / Declared Role reference) reconstructable from the persisted
// document alone (AC-B3-5-2).
func TestMB35AssignmentReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb35-areplay",
		Role:          "Reviewer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err != nil {
		t.Fatalf("declare role: %v", err)
	}
	assignmentRef, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:              "ra-mb35-areplay",
		Role:            "Reviewer",
		RoleRef:         roleRef.ID,
		Assignee:        "principal-reviewer",
		AssignedBy:      "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err != nil {
		t.Fatalf("craft assignment: %v", err)
	}
	stored, err := s.Store.Retrieve(assignmentRef)
	if err != nil {
		t.Fatalf("retrieve assignment: %v", err)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.Store.Retrieve(assignmentRef)
	if err != nil {
		t.Fatalf("fresh retrieval: %v", err)
	}
	if !bytes.Equal(replayed, stored) {
		t.Fatalf("assignment replay diverged:\n--- first ---\n%s\n--- replayed ---\n%s", stored, replayed)
	}
	for _, carriage := range []string{"principal-reviewer", "principal-officer", "Assigned By", "Assigned At", "Assignment Basis"} {
		if !bytes.Contains(replayed, []byte(carriage)) {
			t.Fatalf("persisted assignment document lost attribution carriage %q", carriage)
		}
	}
}

// TestMB35AuthorityBindingReplay pins RAT-B3-5-3 (authority binding replay):
// an authority binding persists, reloads and replays byte-identically, with
// the binding constraint carriage (Role / Operation / Bound By / Binding
// Basis / Declared Role reference) reconstructable from the persisted
// document alone (AC-B3-5-3).
func TestMB35AuthorityBindingReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb35-breplay",
		Role:          "Approver",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err != nil {
		t.Fatalf("declare role: %v", err)
	}
	bindingRef, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID:           "ab-mb35-breplay",
		Role:         "Approver",
		RoleRef:      roleRef.ID,
		Operation:    "Approve",
		BoundBy:      "principal-officer",
		BindingBasis: map[string]any{"outcome": "bound"},
	})
	if err != nil {
		t.Fatalf("craft binding: %v", err)
	}
	stored, err := s.Store.Retrieve(bindingRef)
	if err != nil {
		t.Fatalf("retrieve binding: %v", err)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.Store.Retrieve(bindingRef)
	if err != nil {
		t.Fatalf("fresh retrieval: %v", err)
	}
	if !bytes.Equal(replayed, stored) {
		t.Fatalf("binding replay diverged:\n--- first ---\n%s\n--- replayed ---\n%s", stored, replayed)
	}
	for _, carriage := range []string{"Approver", "Approve", "principal-officer", "Bound By", "Bound At", "Binding Basis"} {
		if !bytes.Contains(replayed, []byte(carriage)) {
			t.Fatalf("persisted binding document lost constraint carriage %q", carriage)
		}
	}
}

// TestMB35PermissionReplay pins RAT-B3-5-4 (permission replay): an
// operation permission persists, reloads and replays byte-identically, with
// the permission carriage (Role / Operation / Permitted By / Permission
// Basis / Declared Role and Authority Binding references) reconstructable
// from the persisted document alone (AC-B3-5-4).
func TestMB35PermissionReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	_, _, _, permissionRef := buildFullGovernanceChain(t, s, "preplay", "Collection Owner", "principal-owner", "Review")
	stored, err := s.Store.Retrieve(permissionRef)
	if err != nil {
		t.Fatalf("retrieve permission: %v", err)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.Store.Retrieve(permissionRef)
	if err != nil {
		t.Fatalf("fresh retrieval: %v", err)
	}
	if !bytes.Equal(replayed, stored) {
		t.Fatalf("permission replay diverged:\n--- first ---\n%s\n--- replayed ---\n%s", stored, replayed)
	}
	for _, carriage := range []string{"Collection Owner", "Review", "principal-officer", "Permitted By", "Permitted At", "Permission Basis"} {
		if !bytes.Contains(replayed, []byte(carriage)) {
			t.Fatalf("persisted permission document lost carriage %q", carriage)
		}
	}
}

// --- Golden: RAT-B3-5-5..6 (decision and full-chain replay) -----------------

// TestMB35ParticipationDecisionReplay pins RAT-B3-5-5 (participation
// decision replay): the participation decision is timestamp-free and pure
// over the persisted estate — a fresh session over the same estate replays
// the decision identically, three times (AC-B3-5-5).
func TestMB35ParticipationDecisionReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	buildFullGovernanceChain(t, s, "dcreplay", "Governance Officer", "principal-officer", "Escalate")
	first, err := s.EvaluateParticipation("principal-officer", "Escalate")
	if err != nil {
		t.Fatalf("first evaluation: %v", err)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	for i := 0; i < 3; i++ {
		replayed, err := fresh.EvaluateParticipation("principal-officer", "Escalate")
		if err != nil {
			t.Fatalf("replay %d: %v", i, err)
		}
		if replayed != first {
			t.Fatalf("decision replay %d diverged: %+v vs %+v", i, replayed, first)
		}
	}
}

// TestMB35GovernanceChainReplay pins RAT-B3-5-6 (governance chain replay):
// the complete four-record chain replays from persisted records alone —
// every record byte-identical, every chain state ACTIVE and the
// participation decision identical in a fresh session (AC-B3-5-1..5
// collectively).
func TestMB35GovernanceChainReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(t, s, "chainreplay", "Administrator", "principal-root", "Role Assignment")
	docs := make(map[store.RecordRef][]byte, 4)
	for _, ref := range []store.RecordRef{roleRef, assignmentRef, bindingRef, permissionRef} {
		doc, err := s.Store.Retrieve(ref)
		if err != nil {
			t.Fatalf("retrieve %s: %v", ref, err)
		}
		docs[ref] = doc
	}
	first, err := s.EvaluateParticipation("principal-root", "Role Assignment")
	if err != nil {
		t.Fatalf("first evaluation: %v", err)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	for _, ref := range []store.RecordRef{roleRef, assignmentRef, bindingRef, permissionRef} {
		replayed, err := fresh.Store.Retrieve(ref)
		if err != nil {
			t.Fatalf("fresh retrieval %s: %v", ref, err)
		}
		if !bytes.Equal(replayed, docs[ref]) {
			t.Fatalf("chain record %s replay diverged", ref)
		}
		if _, state, err := fresh.Layer.CurrentOf(ref); err != nil || state != repository.ChainActive {
			t.Fatalf("fresh chain state %s: %v %v", ref, state, err)
		}
	}
	replayed, err := fresh.EvaluateParticipation("principal-root", "Role Assignment")
	if err != nil {
		t.Fatalf("fresh evaluation: %v", err)
	}
	if replayed != first {
		t.Fatalf("chain replay decision diverged: %+v vs %+v", replayed, first)
	}
}

// --- Golden: RAT-B3-5-7 (cross-provider replay equivalence) -----------------

// TestMB35CrossProviderReplayEquivalence pins RAT-B3-5-7: governance replay
// is provider-invariant. Provider identity is provenance, never authority
// (DP-ID-C): it is refused at the authority-bearing craft surfaces
// (binding, permission), never enters the attribution carriage (role,
// assignment — two crafts differing only in ProviderIdentity render
// byte-identical documents), and the complete chain replays identically
// when the estate is carried across store providers (filesystem → sqlite),
// with the participation decision identical in the imported estate
// (AC-B3-5-10 adjacency).
func TestMB35CrossProviderReplayEquivalence(t *testing.T) {
	s := openTestSession(t)

	// Provider identity never enters the attribution carriage: two role
	// declarations differing only in ProviderIdentity render byte-identical
	// documents apart from the declared identity.
	roleA, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID: "role-mb35-prov-a", Role: "Knowledge Curator",
		DeclaredBasis: map[string]any{"owning determination": "X"}, ProviderIdentity: "provider-alpha",
	})
	if err != nil {
		t.Fatalf("craft role with provider identity: %v", err)
	}
	roleB, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID: "role-mb35-prov-b", Role: "Knowledge Curator",
		DeclaredBasis: map[string]any{"owning determination": "X"}, ProviderIdentity: "provider-beta",
	})
	if err != nil {
		t.Fatalf("craft role with provider identity: %v", err)
	}
	docA, docB := mustDoc(t, s, roleA), mustDoc(t, s, roleB)
	if bytes.Contains(docA, []byte("provider-alpha")) || bytes.Contains(docB, []byte("provider-beta")) {
		t.Fatalf("provider identity entered the governance carriage")
	}
	normalise(docA, roleA.ID)
	normalise(docB, roleB.ID)
	if !bytes.Equal(docA, docB) {
		t.Fatalf("role carriage is provider-dependent:\n--- alpha ---\n%s\n--- beta ---\n%s", docA, docB)
	}

	// Provider identity is refused at the authority-bearing surfaces.
	if _, _, _, err := buildPermissionChain(t, s, "prov", "Knowledge Curator", "principal-curator", "Review"); err != nil {
		t.Fatalf("build chain: %v", err)
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID: "ab-mb35-prov", Role: "Knowledge Curator", RoleRef: "role-mb34-prov", Operation: "Review",
		BoundBy: "principal-officer", BindingBasis: map[string]any{"outcome": "bound"},
		ProviderIdentity: "provider-alpha",
	}); err == nil || !store.IsET1(err) {
		t.Fatalf("binding with provider identity succeeded or is untyped: %v (RAT-B3-3F-1 posture)", err)
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID: "op-mb35-prov", Role: "Knowledge Curator", RoleRef: "role-mb34-prov", BindingRef: "ab-mb34-prov",
		Operation: "Review", PermittedBy: "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"}, ProviderIdentity: "provider-alpha",
	}); err == nil || !store.IsET1(err) {
		t.Fatalf("permission with provider identity succeeded or is untyped: %v (AC-B3-4-10 posture)", err)
	}

	// The complete chain replays identically across store providers: the
	// filesystem estate is imported into a sqlite estate and the
	// participation decision is identical.
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(t, s, "crossprov", "Reviewer", "principal-reviewer", "Review")
	first, err := s.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("filesystem evaluation: %v", err)
	}
	imported := map[string][]byte{
		ClassGovernanceRole:                mustDoc(t, s, roleRef),
		ClassGovernanceRoleAssignment:      mustDoc(t, s, assignmentRef),
		ClassGovernanceAuthorityBinding:    mustDoc(t, s, bindingRef),
		ClassGovernanceOperationPermission: mustDoc(t, s, permissionRef),
	}
	s.Close()

	sqliteSession, err := Open(invocation.ProviderSpec{Name: "sqlite", Location: filepath.Join(t.TempDir(), "estate")})
	if err != nil {
		t.Fatalf("open sqlite session: %v", err)
	}
	t.Cleanup(sqliteSession.Close)
	for _, class := range []string{ClassGovernanceRole, ClassGovernanceRoleAssignment, ClassGovernanceAuthorityBinding, ClassGovernanceOperationPermission} {
		if _, _, err := sqliteSession.Import(class, imported[class]); err != nil {
			t.Fatalf("import %s into sqlite estate: %v", class, err)
		}
	}
	carried, err := sqliteSession.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("sqlite evaluation: %v", err)
	}
	if carried != first {
		t.Fatalf("cross-provider replay diverged: %+v vs %+v", carried, first)
	}
}

// --- Golden: RAT-B3-5-8 (governance lineage reconstruction) -----------------

// TestMB35GovernanceLineageReconstruction pins RAT-B3-5-8 and executes the
// ADDENDUM-05 §5 Governance Trace Matrix: the chain Role → Assignment →
// Authority Binding → Operation Permission → Participation Decision is
// reconstructed from persisted records alone, and every hop discloses
// identity, attribution, timestamp and lineage (AC-B3-5-6, AC-B3-5-7).
func TestMB35GovernanceLineageReconstruction(t *testing.T) {
	s := openTestSession(t)
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(t, s, "trace", "Collection Owner", "principal-owner", "Review")
	decision, err := s.EvaluateParticipation("principal-owner", "Review")
	if err != nil {
		t.Fatalf("evaluation: %v", err)
	}
	if decision.Outcome != AuthorityAuthorised {
		t.Fatalf("trace chain did not authorise: %+v", decision)
	}

	// Hop 5 → 4/3/2: the decision discloses the consulted persisted records.
	if decision.PermissionRef != permissionRef || decision.BindingRef != bindingRef || decision.AssignmentRef != assignmentRef {
		t.Fatalf("decision consulted-lineage does not match the persisted chain: %+v", decision)
	}

	// Hop 4 → 3 + 1: the permission document names its binding and its
	// declared role.
	permissionDoc := mustDoc(t, s, permissionRef)
	perm, err := decodePermissionObject(permissionDoc)
	if err != nil {
		t.Fatalf("permission decode: %v", err)
	}
	if perm.BindingID != bindingRef.ID || perm.Role != "Collection Owner" || perm.Operation != "Review" {
		t.Fatalf("permission hop lineage diverged: %+v", perm)
	}
	if !bytes.Contains(permissionDoc, []byte("principal-officer")) {
		t.Fatalf("permission hop attribution (Permitted By) missing")
	}
	if !bytes.Contains(permissionDoc, []byte(declaredRoleCanonicalInstant)) {
		t.Fatalf("permission hop timestamp (Permitted At) missing")
	}

	// Hop 3 → 1: the binding document names its declared role.
	bindingDoc := mustDoc(t, s, bindingRef)
	bind, err := decodeBindingObject(bindingDoc)
	if err != nil {
		t.Fatalf("binding decode: %v", err)
	}
	if bind.Role != "Collection Owner" || bind.Operation != "Review" {
		t.Fatalf("binding hop lineage diverged: %+v", bind)
	}
	if !bytes.Contains(bindingDoc, []byte("role-mb34-trace")) {
		t.Fatalf("binding hop lineage (Declared Role reference) missing")
	}

	// Hop 2 → 1: the assignment document names its declared role and its
	// full attribution.
	assignmentDoc := mustDoc(t, s, assignmentRef)
	assign, err := decodeAssignmentObject(assignmentDoc)
	if err != nil {
		t.Fatalf("assignment decode: %v", err)
	}
	if assign.Role != "Collection Owner" || assign.Assignee != "principal-owner" {
		t.Fatalf("assignment hop lineage diverged: %+v", assign)
	}
	for _, carriage := range []string{"principal-officer", "role-mb34-trace"} {
		if !bytes.Contains(assignmentDoc, []byte(carriage)) {
			t.Fatalf("assignment hop carriage %q missing", carriage)
		}
	}

	// Hop 1: the declared role root of the chain.
	roleDoc := mustDoc(t, s, roleRef)
	if !bytes.Contains(roleDoc, []byte("Collection Owner")) || !bytes.Contains(roleDoc, []byte("Declared Basis")) {
		t.Fatalf("role hop carriage missing")
	}
}

// --- Dark: RAT-B3-5D-1..4 ----------------------------------------------------

// TestMB35RetiredRoleReplay pins RAT-B3-5D-1 (retired role replay): a
// retired role chain replays as retired from persisted records alone, and
// the DEL-3 refusal surfaces — a retired role can no longer receive
// assignments.
func TestMB35RetiredRoleReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID:            "role-mb35-retrole",
		Role:          "Reviewer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err != nil {
		t.Fatalf("declare role: %v", err)
	}
	retireViaCarrier(t, s, ClassGovernanceRole, craftRoleObject(t, s, "role-mb35-retrole-tomb", "Reviewer"), roleRef.ID, "role-mb35-retrole-tomb")
	if _, state, err := s.Layer.CurrentOf(roleRef); err != nil || state != repository.ChainRetired {
		t.Fatalf("role chain state after retirement: %v %v", state, err)
	}
	_, err = s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID: "ra-mb35-retrole", Role: "Reviewer", RoleRef: roleRef.ID, Assignee: "principal-reviewer",
		AssignedBy: "principal-officer", AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("assignment against retired role succeeded or is untyped: %v (DEL-3)", err)
	}
	if !strings.Contains(err.Error(), "retired role can no longer receive assignments") {
		t.Fatalf("retired-role refusal does not disclose DEL-3: %v", err)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	if _, state, err := fresh.Layer.CurrentOf(roleRef); err != nil || state != repository.ChainRetired {
		t.Fatalf("fresh retired state: %v %v — retirement must replay from persisted records alone", state, err)
	}
}

// TestMB35RetiredAssignmentReplay pins RAT-B3-5D-2 (retired assignment
// replay): a retired assignment contributes no current record —
// participation is refused and the refusal replays identically from
// persisted records alone.
func TestMB35RetiredAssignmentReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, assignmentRef, _, _ := buildFullGovernanceChain(t, s, "retassign", "Governance Officer", "principal-officer", "Escalate")
	retireViaCarrier(t, s, ClassGovernanceRoleAssignment,
		craftAssignmentObject(t, s, "ra-mb35-retassign-tomb", "Governance Officer", roleRef.ID, "principal-officer"),
		assignmentRef.ID, "ra-mb35-retassign-tomb")
	refused, err := s.EvaluateParticipation("principal-officer", "Escalate")
	if err != nil {
		t.Fatalf("evaluation after assignment retirement: %v", err)
	}
	if refused.Outcome != AuthorityRefused {
		t.Fatalf("retired assignment still participates: %+v", refused)
	}
	if _, state, err := s.Layer.CurrentOf(assignmentRef); err != nil || state != repository.ChainRetired {
		t.Fatalf("assignment chain state after retirement: %v %v", state, err)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.EvaluateParticipation("principal-officer", "Escalate")
	if err != nil {
		t.Fatalf("fresh evaluation: %v", err)
	}
	if replayed != refused {
		t.Fatalf("refused decision replay diverged: %+v vs %+v", replayed, refused)
	}
}

// TestMB35RefusedParticipationReplay pins RAT-B3-5D-3 (refused
// participation replay): role standing with a binding but no permission —
// the RAT-B3-4D-1 posture — refuses, and the refusal replays identically
// from persisted records alone.
func TestMB35RefusedParticipationReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	if _, _, _, err := buildPermissionChain(t, s, "refpart", "Approver", "principal-approver", "Approve"); err != nil {
		t.Fatalf("build chain: %v", err)
	}
	refused, err := s.EvaluateParticipation("principal-approver", "Approve")
	if err != nil {
		t.Fatalf("evaluation: %v", err)
	}
	if refused.Outcome != AuthorityRefused || !strings.Contains(refused.Reason, "no active operation permission") {
		t.Fatalf("unexpected refusal posture: %+v", refused)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.EvaluateParticipation("principal-approver", "Approve")
	if err != nil {
		t.Fatalf("fresh evaluation: %v", err)
	}
	if replayed != refused {
		t.Fatalf("refusal replay diverged: %+v vs %+v", replayed, refused)
	}
}

// TestMB35MissingGovernanceLinkReplay pins RAT-B3-5D-4 (missing governance
// link replay): a retired binding severs the permission's governance link —
// the link contributes no current record, participation is refused and the
// refusal replays identically from persisted records alone; the DEL-3
// refusal also surfaces for new craft against the retired binding.
func TestMB35MissingGovernanceLinkReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, _, bindingRef, _ := buildFullGovernanceChain(t, s, "missinglink", "Reviewer", "principal-reviewer", "Review")
	retireViaCarrier(t, s, ClassGovernanceAuthorityBinding,
		craftBindingObject(t, s, "ab-mb35-missinglink-tomb", "Reviewer", roleRef.ID, "Review"),
		bindingRef.ID, "ab-mb35-missinglink-tomb")
	refused, err := s.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("evaluation after binding retirement: %v", err)
	}
	if refused.Outcome != AuthorityRefused {
		t.Fatalf("severed link still participates: %+v", refused)
	}
	_, err = s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID: "op-mb35-missinglink-new", Role: "Reviewer", RoleRef: roleRef.ID, BindingRef: bindingRef.ID,
		Operation: "Review", PermittedBy: "principal-officer", PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("permission against retired binding succeeded or is untyped: %v (DEL-3)", err)
	}
	if !strings.Contains(err.Error(), "retired binding can no longer be realised") {
		t.Fatalf("retired-binding refusal does not disclose DEL-3: %v", err)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("fresh evaluation: %v", err)
	}
	if replayed != refused {
		t.Fatalf("missing-link refusal replay diverged: %+v vs %+v", replayed, refused)
	}
}

// --- Failure: RAT-B3-5F-1..5 -------------------------------------------------

// TestMB35FailureLineageCorruptionRefusesReplay pins RAT-B3-5F-1: lineage
// corruption — two retirement records binding one governance identity, seeded
// through the raw certified store surface outside the layer
// (TestReadPathConflictDetection precedent) — is detected at replay: session
// construction over the corrupted estate refuses typed (topology enumeration)
// and the corrupted read itself refuses typed rather than resolving
// arbitrarily.
func TestMB35FailureLineageCorruptionRefusesReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, assignmentRef, _, _ := buildFullGovernanceChain(t, s, "corrupt", "Reviewer", "principal-reviewer", "Review")

	// Raw-store lineage corruption: two retirement records binding one
	// identity (INV-11-3 posture), seeded against the assignment chain.
	// Each tombstone carries the target class's own carriage plus the typed
	// repository-retirement marker.
	for i := 1; i <= 2; i++ {
		obj := craftAssignmentObject(t, s, "ra-mb35-corrupt-tomb-"+assignmentRef.ID+"-"+string(rune('0'+i)), "Reviewer", roleRef.ID, "principal-reviewer")
		mark(obj, map[string]any{"target_class": assignmentRef.Class, "target_id": assignmentRef.ID})
		doc, err := document(s.Revision(), assignmentRef.Class, obj)
		if err != nil {
			t.Fatalf("craft corruption document: %v", err)
		}
		if _, err := s.Layer.Store().Persist(doc); err != nil {
			t.Fatalf("raw corruption seed: %v", err)
		}
	}
	rev := s.Revision()
	s.Close()

	// Detection tier 1 — session construction: topology enumeration over
	// the corrupted estate refuses typed rather than resolving arbitrarily
	// (INV-11-3).
	_, err = openSessionAt(loc)
	if err == nil || !store.IsET1(err) {
		t.Fatalf("session over corrupted lineage resolved or is untyped: %v (RAT-B3-5F-1)", err)
	}
	if !strings.Contains(err.Error(), "F11-DEL-CONFLICT") {
		t.Fatalf("session-open refusal does not disclose INV-11-3: %v", err)
	}

	// Detection tier 2 — the corrupted read itself: a repository layer built
	// directly over the raw estate refuses the current-of read typed
	// (TestReadPathConflictDetection posture). Governance evaluation consults
	// this same read, so its refusal follows deterministically.
	rawStore, err := fs.Open(loc)
	if err != nil {
		t.Fatalf("open raw estate: %v", err)
	}
	l, err := repository.New(rawStore, rev)
	if err != nil {
		t.Fatalf("layer over corrupted estate: %v", err)
	}
	_, _, err = l.CurrentOf(assignmentRef)
	if err == nil || !store.IsET1(err) {
		t.Fatalf("corrupted assignment chain resolved or is untyped: %v (RAT-B3-5F-1)", err)
	}
	if !strings.Contains(err.Error(), "F11-DEL-CONFLICT") {
		t.Fatalf("read-path refusal does not disclose INV-11-3: %v", err)
	}
}

// TestMB35FailureAuthorityFabricationDetected pins RAT-B3-5F-2: authority
// fabrication is detected — with no persisted governance chain both
// evaluations refuse, an unbound operation refuses, and the estate offers no
// mutation path that could fabricate authority (UPS-9).
func TestMB35FailureAuthorityFabricationDetected(t *testing.T) {
	s := openTestSession(t)
	if decision, err := s.EvaluateAuthority("principal-ghost", "Review"); err != nil {
		t.Fatalf("evaluation: %v", err)
	} else if decision.Outcome != AuthorityRefused {
		t.Fatalf("authority fabricated from an empty estate: %+v", decision)
	}
	if decision, err := s.EvaluateParticipation("principal-ghost", "Review"); err != nil {
		t.Fatalf("evaluation: %v", err)
	} else if decision.Outcome != AuthorityRefused {
		t.Fatalf("participation fabricated from an empty estate: %+v", decision)
	}
	roleRef, _, _, _ := buildFullGovernanceChain(t, s, "fab", "Reviewer", "principal-reviewer", "Review")
	if decision, err := s.EvaluateAuthority("principal-reviewer", "Promote"); err != nil {
		t.Fatalf("evaluation: %v", err)
	} else if decision.Outcome != AuthorityRefused {
		t.Fatalf("authority fabricated for an unbound operation: %+v", decision)
	}
	if _, _, err := s.Update(ClassGovernanceAuthorityBinding, "ab-mb34-fab", CreateRequest{
		Role: "Reviewer", RoleRef: roleRef.ID, Operation: "Promote",
		BoundBy: "principal-officer", BindingBasis: map[string]any{"outcome": "bound"},
	}); err == nil || !strings.Contains(err.Error(), "does not declare a Supersedes binding (UPS-9)") {
		t.Fatalf("binding update succeeded or does not disclose UPS-9: %v", err)
	}
}

// TestMB35FailurePermissionMutationDetected pins RAT-B3-5F-3: permission
// mutation is detected and refused — the class declares no Supersedes
// binding, so Session.Update refuses typed (UPS-9) even for a fully
// well-formed request.
func TestMB35FailurePermissionMutationDetected(t *testing.T) {
	s := openTestSession(t)
	roleRef, _, bindingRef, _ := buildFullGovernanceChain(t, s, "pmut", "Collection Owner", "principal-owner", "Review")
	_, _, err := s.Update(ClassGovernanceOperationPermission, "op-mb35-pmut", CreateRequest{
		Role: "Collection Owner", RoleRef: roleRef.ID, BindingRef: bindingRef.ID, Operation: "Review",
		PermittedBy: "principal-officer", PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err == nil || !strings.Contains(err.Error(), "does not declare a Supersedes binding (UPS-9)") {
		t.Fatalf("permission mutation succeeded or does not disclose UPS-9: %v", err)
	}
}

// TestMB35FailureAssignmentMutationDetected pins RAT-B3-5F-4: role
// assignment mutation is detected and refused — the class declares no
// Supersedes binding, so Session.Update refuses typed (UPS-9) even for a
// fully well-formed request.
func TestMB35FailureAssignmentMutationDetected(t *testing.T) {
	s := openTestSession(t)
	roleRef, _, _, _ := buildFullGovernanceChain(t, s, "amut", "Governance Officer", "principal-officer", "Escalate")
	_, _, err := s.Update(ClassGovernanceRoleAssignment, "ra-mb34-amut", CreateRequest{
		Role: "Governance Officer", RoleRef: roleRef.ID, Assignee: "principal-officer",
		AssignedBy: "principal-officer", AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err == nil || !strings.Contains(err.Error(), "does not declare a Supersedes binding (UPS-9)") {
		t.Fatalf("assignment mutation succeeded or does not disclose UPS-9: %v", err)
	}
}

// TestMB35FailureAuthenticationSemanticsRefused pins RAT-B3-5F-5:
// authentication semantics appear nowhere in the governance estate — the
// persisted documents of all four governance classes carry no
// authentication, credential or capability content, and the
// provider-identity and confidence surfaces are refused at the
// authority-bearing craft surfaces.
func TestMB35FailureAuthenticationSemanticsRefused(t *testing.T) {
	s := openTestSession(t)
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(t, s, "authn", "Administrator", "principal-root", "Role Assignment")
	forbidden := []string{"password", "credential", "capability token", "authenticate", "access token", "session token", "oauth", "openid", "api key"}
	for _, ref := range []store.RecordRef{roleRef, assignmentRef, bindingRef, permissionRef} {
		doc := mustDoc(t, s, ref)
		lower := bytes.ToLower(doc)
		for _, term := range forbidden {
			if bytes.Contains(lower, []byte(term)) {
				t.Fatalf("persisted %s document carries forbidden authentication semantics %q", ref.Class, term)
			}
		}
	}
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID: "ab-mb35-authn", Role: "Administrator", RoleRef: roleRef.ID, Operation: "Role Assignment",
		BoundBy: "principal-officer", BindingBasis: map[string]any{"outcome": "bound"}, ProviderIdentity: "provider-alpha",
	}); err == nil || !store.IsET1(err) {
		t.Fatalf("binding with provider identity succeeded or is untyped: %v", err)
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID: "op-mb35-authn", Role: "Administrator", RoleRef: roleRef.ID, BindingRef: "ab-mb34-authn",
		Operation: "Role Assignment", PermittedBy: "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"}, Confidence: "0.9",
	}); err == nil || !store.IsET1(err) {
		t.Fatalf("permission with confidence succeeded or is untyped: %v", err)
	}
}

// mustDoc retrieves a persisted document, failing the test on error.
func mustDoc(t *testing.T, s *Session, ref store.RecordRef) []byte {
	t.Helper()
	doc, err := s.Store.Retrieve(ref)
	if err != nil {
		t.Fatalf("retrieve %s: %v", ref, err)
	}
	return doc
}

// normalise rewrites the declared record identity in place so that two
// documents differing only in their identity can be compared byte-for-byte.
func normalise(doc []byte, id string) {
	copy(doc, []byte(strings.Replace(string(doc), id, "ID", 1)))
}
