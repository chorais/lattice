package operator

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/repository"
	"github.com/chorais/lattice/internal/store"
	"github.com/chorais/lattice/internal/store/postgres"
	"github.com/chorais/lattice/internal/understandingevent"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

// WS-B-3 M-B3-6 Roles & Permissions Acceptance (AUTHORITY-ECOS-F-15-WS-B-3-
// COMMISSION-01 ADDENDUM-06 with the ADDENDUM-07 acceptance test matrix).
// The milestone introduces no new implementation, no new contract classes
// and no new governance mechanisms: this estate validates that the complete
// Option-C governance foundation — Role → Assignment → Authority Binding →
// Operation Permission → Participation Decision — behaves as a coherent
// whole, proven Golden (G1..G5), Dark (D1..D5), Failure (F1..F8) and
// Integration (I1..I5) using persisted records alone (AC-B3-6-1..10). The
// WS-S boundary is exercised at every category: no authentication, no user
// store, no identity-provider dependency, no trust mechanism and no
// requester-evaluated access path exists anywhere in the estate.

// mb36ForbiddenAuthenticationTerms are the credential-like surfaces whose
// presence in any persisted governance document would constitute
// authentication behaviour (RAT-B3-6-F5) — the WS-S boundary in words.
var mb36ForbiddenAuthenticationTerms = []string{
	"password", "credential", "capability token", "authenticate",
	"access token", "session token", "oauth", "openid", "api key",
}

// mb36ForbiddenTrustTerms are the trust-bearing surfaces whose presence in
// any persisted governance document would constitute trust evaluation
// (RAT-B3-6-F6) — trust exchange belongs to WS-S, never to the governance
// chain.
var mb36ForbiddenTrustTerms = []string{
	"trust verdict", "trust score", "trusted provider", "attestation",
	"trust exchange", "trust level", "trustworthiness",
}

// mb36ScanDocuments fails the test when any persisted governance document
// carries a forbidden surface term.
func mb36ScanDocuments(t *testing.T, s *Session, refs []store.RecordRef, terms []string, posture string) {
	t.Helper()
	for _, ref := range refs {
		doc := bytes.ToLower(mustDoc(t, s, ref))
		for _, term := range terms {
			if bytes.Contains(doc, []byte(term)) {
				t.Fatalf("persisted %s document carries forbidden %s surface %q (%s)",
					ref.Class, posture, term, posture)
			}
		}
	}
}

// mb36AssertActive verifies a chain hop is replayable as an ACTIVE current
// record from persisted records alone.
func mb36AssertActive(t *testing.T, s *Session, ref store.RecordRef, hop string) {
	t.Helper()
	if _, state, err := s.Layer.CurrentOf(ref); err != nil || state != repository.ChainActive {
		t.Fatalf("%s hop not replayable as ACTIVE: %v %v", hop, state, err)
	}
}

// mb36PGReachable reports whether the maintenance PostgreSQL server is
// reachable (R-1 posture: the postgres leg skips with the precondition
// recorded when the local server is down; no leg is silently excluded).
func mb36PGReachable(t *testing.T, base string) bool {
	t.Helper()
	cfg, err := pgx.ParseConfig(base)
	if err != nil {
		return false
	}
	conn, err := pgx.ConnectConfig(context.Background(), cfg)
	if err != nil {
		return false
	}
	_ = conn.Close(context.Background())
	return true
}

// --- Golden: RAT-B3-6-G1..G5 -------------------------------------------------

// TestMB36CompleteGovernanceChain pins RAT-B3-6-G1: the complete governance
// chain Role → Assignment → Authority Binding → Permission → Participation
// Decision is constructed and every hop is replayable (ACTIVE current record
// from persisted records), attributable (the acting principal is carried on
// each document) and auditable (the decision discloses the consulted chain).
func TestMB36CompleteGovernanceChain(t *testing.T) {
	s := openTestSession(t)
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(
		t, s, "g1", "Reviewer", "principal-reviewer", "Review")
	decision, err := s.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("participation evaluation: %v", err)
	}
	if decision.Outcome != AuthorityAuthorised {
		t.Fatalf("complete chain refused: %+v", decision)
	}

	// Every hop replayable: each of the five hops resolves to an ACTIVE
	// current record from persisted records alone.
	for hop, ref := range map[string]store.RecordRef{
		"role": roleRef, "assignment": assignmentRef,
		"binding": bindingRef, "permission": permissionRef,
	} {
		mb36AssertActive(t, s, ref, hop)
	}

	// Every hop attributable: the declaring/binding/permitting actor and the
	// assigned recipient are carried on the persisted documents.
	for _, carriage := range []struct {
		ref  store.RecordRef
		term string
	}{
		{roleRef, "Declared Basis"},
		{assignmentRef, "principal-reviewer"},
		{assignmentRef, "principal-officer"},
		{bindingRef, "principal-officer"},
		{permissionRef, "principal-officer"},
	} {
		if !bytes.Contains(mustDoc(t, s, carriage.ref), []byte(carriage.term)) {
			t.Fatalf("hop attribution %q missing from %s", carriage.term, carriage.ref.Class)
		}
	}

	// Auditable: the decision discloses the consulted governance chain.
	if decision.PermissionRef != permissionRef || decision.BindingRef != bindingRef ||
		decision.AssignmentRef != assignmentRef {
		t.Fatalf("decision does not disclose the consulted chain: %+v", decision)
	}
}

// TestMB36CrossProviderEquivalence pins RAT-B3-6-G2: equivalent governance
// outcomes across the Filesystem, SQLite and PostgreSQL store providers —
// the complete chain is imported into each estate and the participation
// decision is identical everywhere. The postgres leg records its
// precondition and skips when the local maintenance server is unreachable
// (R-1 posture).
func TestMB36CrossProviderEquivalence(t *testing.T) {
	// Compose the chain on the filesystem estate and capture its decision.
	fsSession := openTestSession(t)
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(
		t, fsSession, "g2", "Collection Owner", "principal-owner", "Approve")
	first, err := fsSession.EvaluateParticipation("principal-owner", "Approve")
	if err != nil {
		t.Fatalf("filesystem evaluation: %v", err)
	}
	if first.Outcome != AuthorityAuthorised {
		t.Fatalf("filesystem chain refused: %+v", first)
	}
	imported := map[string][]byte{
		ClassGovernanceRole:                mustDoc(t, fsSession, roleRef),
		ClassGovernanceRoleAssignment:      mustDoc(t, fsSession, assignmentRef),
		ClassGovernanceAuthorityBinding:    mustDoc(t, fsSession, bindingRef),
		ClassGovernanceOperationPermission: mustDoc(t, fsSession, permissionRef),
	}
	fsSession.Close()

	// SQLite leg.
	sqliteSession, err := Open(invocation.ProviderSpec{Name: "sqlite", Location: filepath.Join(t.TempDir(), "estate")})
	if err != nil {
		t.Fatalf("open sqlite session: %v", err)
	}
	for _, class := range []string{ClassGovernanceRole, ClassGovernanceRoleAssignment,
		ClassGovernanceAuthorityBinding, ClassGovernanceOperationPermission} {
		if _, _, err := sqliteSession.Import(class, imported[class]); err != nil {
			t.Fatalf("import %s into sqlite estate: %v", class, err)
		}
	}
	sqliteDecision, err := sqliteSession.EvaluateParticipation("principal-owner", "Approve")
	if err != nil {
		t.Fatalf("sqlite evaluation: %v", err)
	}
	sqliteSession.Close()
	if sqliteDecision != first {
		t.Fatalf("sqlite governance outcome diverged: %+v vs %+v", sqliteDecision, first)
	}

	// PostgreSQL leg (R-1: skip records the precondition).
	base := postgres.BaseDSN()
	if !mb36PGReachable(t, base) {
		t.Skipf("local PostgreSQL not reachable at maintenance DSN (start a local server or set %s): %s",
			postgres.BaseDSNEnv, base)
	}
	prov, name, err := postgres.ProvisionEphemeral(base)
	if err != nil {
		t.Fatalf("provision ephemeral certification database: %v", err)
	}
	t.Cleanup(func() {
		_ = prov.Close()
		if err := postgres.DropDatabase(base, name); err != nil {
			t.Logf("drop certification database %s: %v", name, err)
		}
	})
	cfg, err := pgx.ParseConfig(base)
	if err != nil {
		t.Fatalf("parse maintenance DSN: %v", err)
	}
	cfg.Database = name
	pgSession, err := Open(invocation.ProviderSpec{Name: "postgres", Location: stdlib.RegisterConnConfig(cfg)})
	if err != nil {
		t.Fatalf("open postgres session: %v", err)
	}
	for _, class := range []string{ClassGovernanceRole, ClassGovernanceRoleAssignment,
		ClassGovernanceAuthorityBinding, ClassGovernanceOperationPermission} {
		if _, _, err := pgSession.Import(class, imported[class]); err != nil {
			t.Fatalf("import %s into postgres estate: %v", class, err)
		}
	}
	pgDecision, err := pgSession.EvaluateParticipation("principal-owner", "Approve")
	if err != nil {
		t.Fatalf("postgres evaluation: %v", err)
	}
	pgSession.Close()
	if pgDecision != first {
		t.Fatalf("postgres governance outcome diverged: %+v vs %+v", pgDecision, first)
	}
}

// TestMB36GovernanceAuditReconstruction pins RAT-B3-6-G3: a complete
// governance decision is reconstructed — Role, Assignment, Binding,
// Permission and Decision are all recoverable from persisted records alone.
func TestMB36GovernanceAuditReconstruction(t *testing.T) {
	s := openTestSession(t)
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(
		t, s, "g3", "Governance Officer", "principal-officer", "Escalate")
	decision, err := s.EvaluateParticipation("principal-officer", "Escalate")
	if err != nil {
		t.Fatalf("evaluation: %v", err)
	}
	if decision.Outcome != AuthorityAuthorised {
		t.Fatalf("chain refused: %+v", decision)
	}

	// Hop 5 — the decision names the consulted assignment, binding and
	// permission records.
	if decision.Assignee != "principal-officer" || decision.Operation != "Escalate" {
		t.Fatalf("decision consulted pair diverged: %+v", decision)
	}

	// Hop 4 — the permission document names its binding, role and operation.
	perm, err := decodePermissionObject(mustDoc(t, s, permissionRef))
	if err != nil {
		t.Fatalf("permission decode: %v", err)
	}
	if perm.BindingID != bindingRef.ID || perm.Role != "Governance Officer" || perm.Operation != "Escalate" {
		t.Fatalf("permission hop not recoverable: %+v", perm)
	}

	// Hop 3 — the binding document names its declared role and operation.
	bind, err := decodeBindingObject(mustDoc(t, s, bindingRef))
	if err != nil {
		t.Fatalf("binding decode: %v", err)
	}
	if bind.Role != "Governance Officer" || bind.Operation != "Escalate" {
		t.Fatalf("binding hop not recoverable: %+v", bind)
	}

	// Hop 2 — the assignment document names its declared role and recipient.
	assign, err := decodeAssignmentObject(mustDoc(t, s, assignmentRef))
	if err != nil {
		t.Fatalf("assignment decode: %v", err)
	}
	if assign.Role != "Governance Officer" || assign.Assignee != "principal-officer" {
		t.Fatalf("assignment hop not recoverable: %+v", assign)
	}

	// Hop 1 — the declared role root carries its declaration basis.
	roleDoc := mustDoc(t, s, roleRef)
	if !bytes.Contains(roleDoc, []byte("Governance Officer")) || !bytes.Contains(roleDoc, []byte("Declared Basis")) {
		t.Fatalf("role hop not recoverable")
	}
}

// TestMB36ParticipationTrace pins RAT-B3-6-G4: why participation was allowed
// is reconstructable with no external state — the decision reason discloses
// the full chain in words and reproduces identically in a fresh session
// opened over the same persisted estate.
func TestMB36ParticipationTrace(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	buildFullGovernanceChain(t, s, "g4", "Approver", "principal-approver", "Approve")
	trace, err := s.EvaluateParticipation("principal-approver", "Approve")
	if err != nil {
		t.Fatalf("evaluation: %v", err)
	}
	if trace.Outcome != AuthorityAuthorised {
		t.Fatalf("chain refused: %+v", trace)
	}
	for _, term := range []string{"principal-approver", "Approver", "Approve", "ra-mb34-g4", "ab-mb34-g4", "op-mb35-g4"} {
		if !strings.Contains(trace.Reason, term) {
			t.Fatalf("participation trace does not disclose %q: %s", term, trace.Reason)
		}
	}
	s.Close()

	// No external state: the fresh session reconstructs the identical trace
	// from persisted records alone.
	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.EvaluateParticipation("principal-approver", "Approve")
	if err != nil {
		t.Fatalf("fresh evaluation: %v", err)
	}
	if replayed != trace {
		t.Fatalf("participation trace diverged under replay: %+v vs %+v", replayed, trace)
	}
}

// TestMB36ReplayEquivalence pins RAT-B3-6-G5: replay output equals original
// output — the authorised participation decision replays struct-identically
// in a fresh session, and a refused decision replays struct-identically too.
func TestMB36ReplayEquivalence(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	buildFullGovernanceChain(t, s, "g5", "Reviewer", "principal-reviewer", "Review")
	original, err := s.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("evaluation: %v", err)
	}
	if original.Outcome != AuthorityAuthorised {
		t.Fatalf("chain refused: %+v", original)
	}
	refused, err := s.EvaluateParticipation("principal-ghost", "Review")
	if err != nil {
		t.Fatalf("refused evaluation: %v", err)
	}
	if refused.Outcome != AuthorityRefused {
		t.Fatalf("unassigned principal authorised: %+v", refused)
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
	if replayed != original {
		t.Fatalf("authorised replay diverged: %+v vs %+v", replayed, original)
	}
	replayedRefusal, err := fresh.EvaluateParticipation("principal-ghost", "Review")
	if err != nil {
		t.Fatalf("fresh refused evaluation: %v", err)
	}
	if replayedRefusal != refused {
		t.Fatalf("refused replay diverged: %+v vs %+v", replayedRefusal, refused)
	}
}

// --- Dark: RAT-B3-6-D1..D5 ---------------------------------------------------

// TestMB36RetiredRoleReplay pins RAT-B3-6-D1: a retired role chain replays
// with retirement disclosed, the historical context remains preserved in the
// persisted documents, and the DEL-3 refusal surfaces for new craft against
// the retired role.
func TestMB36RetiredRoleReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID: "role-mb36-retrole", Role: "Reviewer",
		DeclaredBasis: map[string]any{"owning determination": "X"},
	})
	if err != nil {
		t.Fatalf("declare role: %v", err)
	}
	retireViaCarrier(t, s, ClassGovernanceRole,
		craftRoleObject(t, s, "role-mb36-retrole-tomb", "Reviewer"),
		roleRef.ID, "role-mb36-retrole-tomb")
	if _, state, err := s.Layer.CurrentOf(roleRef); err != nil || state != repository.ChainRetired {
		t.Fatalf("retirement not disclosed in-session: %v %v", state, err)
	}
	// Historical context preserved: the retired chain's tip document still
	// carries the full declared-role carriage.
	tip := mustDoc(t, s, roleRef)
	if !bytes.Contains(tip, []byte("Reviewer")) || !bytes.Contains(tip, []byte("Declared Basis")) {
		t.Fatalf("retired role historical context lost")
	}
	_, err = s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID: "ra-mb36-retrole", Role: "Reviewer", RoleRef: roleRef.ID, Assignee: "principal-reviewer",
		AssignedBy: "principal-officer", AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("assignment against retired role succeeded or is untyped: %v (DEL-3)", err)
	}
	if !strings.Contains(err.Error(), "retired role can no longer receive assignments") {
		t.Fatalf("retired-role refusal does not disclose DEL-3: %v", err)
	}
	s.Close()

	// Replay succeeds: retirement replays from persisted records alone.
	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	if _, state, err := fresh.Layer.CurrentOf(roleRef); err != nil || state != repository.ChainRetired {
		t.Fatalf("retired state did not replay: %v %v", state, err)
	}
}

// TestMB36RetiredAssignmentReplay pins RAT-B3-6-D2: a retired assignment
// replays with its historical context preserved — the assignment contributed
// no current record, participation refuses, and the refusal replays
// identically from persisted records alone.
func TestMB36RetiredAssignmentReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, assignmentRef, _, _ := buildFullGovernanceChain(t, s, "d2", "Governance Officer", "principal-officer", "Escalate")
	retireViaCarrier(t, s, ClassGovernanceRoleAssignment,
		craftAssignmentObject(t, s, "ra-mb34-d2-tomb", "Governance Officer", roleRef.ID, "principal-officer"),
		assignmentRef.ID, "ra-mb34-d2-tomb")
	if _, state, err := s.Layer.CurrentOf(assignmentRef); err != nil || state != repository.ChainRetired {
		t.Fatalf("assignment retirement not disclosed: %v %v", state, err)
	}
	// Historical context preserved: the retired assignment's tip document
	// still carries the full assignment carriage.
	tip := mustDoc(t, s, assignmentRef)
	if !bytes.Contains(tip, []byte("principal-officer")) {
		t.Fatalf("retired assignment historical context lost")
	}
	refused, err := s.EvaluateParticipation("principal-officer", "Escalate")
	if err != nil {
		t.Fatalf("evaluation after retirement: %v", err)
	}
	if refused.Outcome != AuthorityRefused {
		t.Fatalf("retired assignment still participates: %+v", refused)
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
		t.Fatalf("retired-assignment refusal replay diverged: %+v vs %+v", replayed, refused)
	}
}

// TestMB36RefusedParticipationReplay pins RAT-B3-6-D3: the refusal rationale
// is preserved — the role-standing-without-permission posture refuses with a
// recorded reason and the refusal rationale replays identically from
// persisted records alone.
func TestMB36RefusedParticipationReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	if _, _, _, err := buildPermissionChain(t, s, "d3", "Approver", "principal-approver", "Approve"); err != nil {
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
		t.Fatalf("refusal rationale diverged under replay: %+v vs %+v", replayed, refused)
	}
}

// TestMB36ExplicitNoneSurfaces pins RAT-B3-6-D4: replay of governance
// records with optional lineage absent preserves the absence — a refusal
// evaluated before any chain record was consulted discloses the absence in
// its reason, carries no fabricated record references and replays the
// absence identically; a governance estate carries no fabricated provider,
// confidence or authentication carriage where none was declared.
func TestMB36ExplicitNoneSurfaces(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	buildFullGovernanceChain(t, s, "d4", "Reviewer", "principal-reviewer", "Review")
	// Absent lineage: an unassigned principal is refused before any chain
	// record is consulted — the decision carries no fabricated references.
	absent, err := s.EvaluateParticipation("principal-ghost", "Review")
	if err != nil {
		t.Fatalf("evaluation: %v", err)
	}
	if absent.Outcome != AuthorityRefused {
		t.Fatalf("unexpected outcome for absent lineage: %+v", absent)
	}
	if absent.AssignmentRef != (store.RecordRef{}) || absent.BindingRef != (store.RecordRef{}) ||
		absent.PermissionRef != (store.RecordRef{}) {
		t.Fatalf("absent lineage fabricated references: %+v", absent)
	}
	if !strings.Contains(absent.Reason, "no active role assignment") {
		t.Fatalf("absence not disclosed: %s", absent.Reason)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	replayed, err := fresh.EvaluateParticipation("principal-ghost", "Review")
	if err != nil {
		t.Fatalf("fresh evaluation: %v", err)
	}
	if replayed != absent {
		t.Fatalf("absence did not replay identically: %+v vs %+v", replayed, absent)
	}

	// Declared absence preserved: the governance documents carry no
	// fabricated provider, confidence or authentication carriage where none
	// was declared.
	roleRef, _, _, permissionRef := buildFullGovernanceChain(t, fresh, "d4b", "Collection Owner", "principal-owner", "Review")
	for _, ref := range []store.RecordRef{roleRef, permissionRef} {
		doc := mustDoc(t, fresh, ref)
		for _, term := range []string{"Provider Identity", "provider-lattice", "Confidence"} {
			if bytes.Contains(doc, []byte(term)) {
				t.Fatalf("persisted %s fabricates absent %q carriage", ref.Class, term)
			}
		}
	}
}

// TestMB36HistoricalGovernanceChainReplay pins RAT-B3-6-D5: a historical
// governance chain replays and remains auditable — the complete chain
// reconstructed in a fresh session discloses the same hop lineage and the
// same participation decision as the original session.
func TestMB36HistoricalGovernanceChainReplay(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(
		t, s, "d5", "Knowledge Curator", "principal-curator", "Review")
	original, err := s.EvaluateParticipation("principal-curator", "Review")
	if err != nil {
		t.Fatalf("evaluation: %v", err)
	}
	if original.Outcome != AuthorityAuthorised {
		t.Fatalf("chain refused: %+v", original)
	}
	s.Close()

	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	// The historical chain remains fully auditable from persisted records.
	if decision, err := fresh.EvaluateParticipation("principal-curator", "Review"); err != nil {
		t.Fatalf("fresh evaluation: %v", err)
	} else if decision != original {
		t.Fatalf("historical decision diverged: %+v vs %+v", decision, original)
	}
	perm, err := decodePermissionObject(mustDoc(t, fresh, permissionRef))
	if err != nil {
		t.Fatalf("permission decode: %v", err)
	}
	if perm.BindingID != bindingRef.ID || perm.Role != "Knowledge Curator" {
		t.Fatalf("historical permission hop diverged: %+v", perm)
	}
	assign, err := decodeAssignmentObject(mustDoc(t, fresh, assignmentRef))
	if err != nil {
		t.Fatalf("assignment decode: %v", err)
	}
	if assign.Assignee != "principal-curator" || !bytes.Contains(mustDoc(t, fresh, roleRef), []byte("Knowledge Curator")) {
		t.Fatalf("historical chain hops diverged")
	}
}

// --- Failure: RAT-B3-6-F1..F8 ------------------------------------------------

// TestMB36FailureRoleFabrication pins RAT-B3-6-F1: a role without
// declaration is refused typed — an assignment against a declared-role
// reference that does not resolve in the estate refuses at the session
// boundary, never repaired or defaulted.
func TestMB36FailureRoleFabrication(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID: "ra-mb36-f1", Role: "Reviewer", RoleRef: "role-never-declared",
		Assignee: "principal-reviewer", AssignedBy: "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("assignment against undeclared role succeeded or is untyped: %v", err)
	}
	if !strings.Contains(err.Error(), "does not resolve in the estate") {
		t.Fatalf("role-fabrication refusal is not the declared-reference refusal: %v", err)
	}
}

// TestMB36FailureAssignmentFabrication pins RAT-B3-6-F2: an assignment
// without a role is refused typed — with the lineage reference blank the
// session-boundary guard defers to the craft hop, which refuses the absent
// Role carriage before any persistence occurs.
func TestMB36FailureAssignmentFabrication(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceRoleAssignment, CreateRequest{
		ID:       "ra-mb36-f2",
		Assignee: "principal-reviewer", AssignedBy: "principal-officer",
		AssignmentBasis: map[string]any{"outcome": "assigned"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("role-less assignment succeeded or is untyped: %v", err)
	}
	if !strings.Contains(err.Error(), "carries no Role") {
		t.Fatalf("assignment-fabrication refusal does not disclose the absent role: %v", err)
	}
}

// TestMB36FailureAuthorityFabrication pins RAT-B3-6-F3: authority without a
// binding is refused typed — a binding against an unresolved declared-role
// reference refuses at the session boundary, and the estate offers no
// mutation path that could fabricate authority from an empty estate.
func TestMB36FailureAuthorityFabrication(t *testing.T) {
	s := openTestSession(t)
	if decision, err := s.EvaluateAuthority("principal-ghost", "Review"); err != nil {
		t.Fatalf("evaluation: %v", err)
	} else if decision.Outcome != AuthorityRefused {
		t.Fatalf("authority fabricated from an empty estate: %+v", decision)
	}
	_, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID: "ab-mb36-f3", Role: "Reviewer", RoleRef: "role-never-declared", Operation: "Review",
		BoundBy: "principal-officer", BindingBasis: map[string]any{"outcome": "bound"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("binding against undeclared role succeeded or is untyped: %v", err)
	}
	if !strings.Contains(err.Error(), "does not resolve in the estate") {
		t.Fatalf("authority-fabrication refusal is not the declared-reference refusal: %v", err)
	}
}

// TestMB36FailurePermissionFabrication pins RAT-B3-6-F4: a permission
// without a governance chain is refused typed — a permission carrying no
// Authority Binding reference refuses at the craft hop, and a permission
// realising a binding that does not resolve refuses at the session boundary.
func TestMB36FailurePermissionFabrication(t *testing.T) {
	s := openTestSession(t)
	_, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID: "op-mb36-f4", Role: "Reviewer", RoleRef: "role-never-declared", Operation: "Review",
		PermittedBy: "principal-officer", PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("permission without a binding reference succeeded or is untyped: %v", err)
	}
	if !strings.Contains(err.Error(), "carries no Authority Binding reference") {
		t.Fatalf("permission-fabrication refusal does not disclose the absent binding: %v", err)
	}
	_, err = s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID: "op-mb36-f4b", Role: "Reviewer", RoleRef: "role-never-declared", BindingRef: "ab-never-declared",
		Operation: "Review", PermittedBy: "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err == nil || !store.IsET1(err) {
		t.Fatalf("permission against unresolved binding succeeded or is untyped: %v", err)
	}
	if !strings.Contains(err.Error(), "does not resolve in the estate") {
		t.Fatalf("permission-fabrication refusal is not the declared-reference refusal: %v", err)
	}
}

// TestMB36FailureAuthenticationBehaviour pins RAT-B3-6-F5: credential-like
// usage is refused — no persisted governance document carries authentication
// semantics, the only extra craft surfaces (provider identity, confidence)
// are refused fail-closed on the authority-bearing paths, and an evaluation
// never authenticates: an unauthenticated principal is refused, never
// granted standing.
func TestMB36FailureAuthenticationBehaviour(t *testing.T) {
	s := openTestSession(t)
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(
		t, s, "f5", "Administrator", "principal-root", "Role Assignment")
	mb36ScanDocuments(t, s, []store.RecordRef{roleRef, assignmentRef, bindingRef, permissionRef},
		mb36ForbiddenAuthenticationTerms, "authentication")
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID: "ab-mb36-f5", Role: "Administrator", RoleRef: roleRef.ID, Operation: "Role Assignment",
		BoundBy: "principal-officer", BindingBasis: map[string]any{"outcome": "bound"},
		ProviderIdentity: "provider-alpha",
	}); err == nil || !store.IsET1(err) {
		t.Fatalf("binding with provider identity succeeded or is untyped: %v", err)
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID: "op-mb36-f5", Role: "Administrator", RoleRef: roleRef.ID, BindingRef: bindingRef.ID,
		Operation: "Role Assignment", PermittedBy: "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"}, Confidence: "0.9",
	}); err == nil || !store.IsET1(err) {
		t.Fatalf("permission with confidence succeeded or is untyped: %v", err)
	}
	if decision, err := s.EvaluateParticipation("principal-ghost", "Role Assignment"); err != nil {
		t.Fatalf("evaluation: %v", err)
	} else if decision.Outcome != AuthorityRefused {
		t.Fatalf("unauthenticated principal granted standing: %+v", decision)
	}
}

// TestMB36FailureTrustInjection pins RAT-B3-6-F6: a trust verdict inside the
// governance chain is refused — no persisted governance document carries
// trust semantics, and the participation evaluation never consults trust:
// the outcome derives exclusively from the persisted role, assignment,
// binding and permission records.
func TestMB36FailureTrustInjection(t *testing.T) {
	s := openTestSession(t)
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(
		t, s, "f6", "Reviewer", "principal-reviewer", "Review")
	mb36ScanDocuments(t, s, []store.RecordRef{roleRef, assignmentRef, bindingRef, permissionRef},
		mb36ForbiddenTrustTerms, "trust")
	decision, err := s.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("evaluation: %v", err)
	}
	if decision.Outcome != AuthorityAuthorised {
		t.Fatalf("chain refused: %+v", decision)
	}
	// Trust never decides: a principal with identical trust posture but no
	// persisted governance chain is refused — the outcome tracks the records,
	// never an inferred trust verdict.
	if ghost, err := s.EvaluateParticipation("principal-ghost", "Review"); err != nil {
		t.Fatalf("ghost evaluation: %v", err)
	} else if ghost.Outcome != AuthorityRefused {
		t.Fatalf("trust-like standing fabricated for an unassigned principal: %+v", ghost)
	}
}

// TestMB36FailureProviderAuthorityLeakage pins RAT-B3-6-F7: provider
// identity used as authority is refused — the authority-bearing craft
// surfaces refuse the provider identity outright, and provider-declared
// provenance on the role record never enters the authority carriage or the
// evaluation outcome.
func TestMB36FailureProviderAuthorityLeakage(t *testing.T) {
	s := openTestSession(t)
	roleB, err := s.Create(ClassGovernanceRole, CreateRequest{
		ID: "role-mb36-f7-b", Role: "Knowledge Curator",
		DeclaredBasis: map[string]any{"owning determination": "X"}, ProviderIdentity: "provider-alpha",
	})
	if err != nil {
		t.Fatalf("declare role with provider: %v", err)
	}
	// A real governance chain provides the references the authority-bearing
	// surfaces are probed against.
	roleRef, _, bindingRef, _ := buildFullGovernanceChain(t, s, "f7", "Reviewer", "principal-reviewer", "Review")
	// Provider-declared provenance never enters the governance carriage.
	docB := mustDoc(t, s, roleB)
	if bytes.Contains(docB, []byte("provider-alpha")) {
		t.Fatalf("provider identity entered the role governance carriage")
	}
	// The authority-bearing surfaces refuse the provider identity outright.
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		ID: "ab-mb36-f7", Role: "Knowledge Curator", RoleRef: roleB.ID, Operation: "Review",
		BoundBy: "principal-officer", BindingBasis: map[string]any{"outcome": "bound"},
		ProviderIdentity: "provider-alpha",
	}); err == nil || !store.IsET1(err) {
		t.Fatalf("binding with provider identity succeeded or is untyped: %v", err)
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID: "op-mb36-f7", Role: "Reviewer", RoleRef: roleRef.ID, BindingRef: bindingRef.ID,
		Operation: "Review", PermittedBy: "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"}, ProviderIdentity: "provider-alpha",
	}); err == nil || !store.IsET1(err) {
		t.Fatalf("permission with provider identity succeeded or is untyped: %v", err)
	}
	// Equivalence: provider-declared provenance cannot manufacture standing —
	// the provider-declared role grants nothing by itself.
	if decision, err := s.EvaluateParticipation("principal-ghost", "Review"); err != nil {
		t.Fatalf("evaluation: %v", err)
	} else if decision.Outcome != AuthorityRefused {
		t.Fatalf("provider-declared provenance manufactured standing: %+v", decision)
	}
}

// TestMB36FailureConfidenceAuthorityLeakage pins RAT-B3-6-F8: confidence
// used as authority is refused — the authority-bearing craft surfaces refuse
// the confidence surface outright, and no persisted governance document
// carries confidence carriage.
func TestMB36FailureConfidenceAuthorityLeakage(t *testing.T) {
	s := openTestSession(t)
	roleRef, _, bindingRef, _ := buildFullGovernanceChain(t, s, "f8", "Collection Owner", "principal-owner", "Approve")
	if _, err := s.Create(ClassGovernanceAuthorityBinding, CreateRequest{
		// A distinct role/operation pair avoids the active-duplicate refusal so
		// the probe reaches the craft hop, where the confidence surface is
		// refused fail-closed.
		ID: "ab-mb36-f8", Role: "Collection Owner", RoleRef: roleRef.ID, Operation: "Review",
		BoundBy: "principal-officer", BindingBasis: map[string]any{"outcome": "bound"},
		Confidence: "0.97",
	}); err == nil || !store.IsET1(err) {
		t.Fatalf("binding with confidence succeeded or is untyped: %v", err)
	}
	if _, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID: "op-mb36-f8", Role: "Collection Owner", RoleRef: roleRef.ID, BindingRef: bindingRef.ID,
		Operation: "Approve", PermittedBy: "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"}, Confidence: "0.97",
	}); err == nil || !store.IsET1(err) {
		t.Fatalf("permission with confidence succeeded or is untyped: %v", err)
	}
	// High-confidence content in a basis map is recorded provenance, never
	// authority: the decision remains the governance evaluation of the
	// persisted chain, not a confidence-derived grant.
	decision, err := s.EvaluateParticipation("principal-owner", "Approve")
	if err != nil {
		t.Fatalf("evaluation: %v", err)
	}
	if decision.Outcome != AuthorityAuthorised {
		t.Fatalf("chain refused: %+v", decision)
	}
	if strings.Contains(strings.ToLower(decision.Reason), "confidence") {
		t.Fatalf("participation decision consults confidence: %s", decision.Reason)
	}
}

// --- Integration: RAT-B3-6-I1..I5 --------------------------------------------

// TestMB36FullGovernanceLifecycle pins RAT-B3-6-I1: the full governance
// lifecycle Role → Assigned → Bound → Permitted → Participated → Replayed is
// reconstructable — after the session closes, a fresh session replays every
// lifecycle hop and the identical participation decision from persisted
// records alone.
func TestMB36FullGovernanceLifecycle(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(
		t, s, "i1", "Reviewer", "principal-reviewer", "Review")
	participated, err := s.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("participation: %v", err)
	}
	if participated.Outcome != AuthorityAuthorised {
		t.Fatalf("lifecycle participation refused: %+v", participated)
	}
	s.Close()

	// Replayed: the fresh session reconstructs the entire lifecycle.
	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	for hop, ref := range map[string]store.RecordRef{
		"declared": roleRef, "assigned": assignmentRef,
		"bound": bindingRef, "permitted": permissionRef,
	} {
		mb36AssertActive(t, fresh, ref, hop)
	}
	replayed, err := fresh.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("replayed participation: %v", err)
	}
	if replayed != participated {
		t.Fatalf("lifecycle replay diverged: %+v vs %+v", replayed, participated)
	}
}

// TestMB36UnderstandingEventLinkage pins RAT-B3-6-I2: governance records
// associated with an Understanding Event, an Engram Candidate and its Replay
// retain the governance chain — the Understanding Event persists into the
// same estate, the engram candidate binds it by class and identifier, the
// event resolves and replays with provenance intact, and the governance
// chain evaluates identically alongside.
func TestMB36UnderstandingEventLinkage(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-mb36-link"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(
		t, s, "i2", "Reviewer", "principal-reviewer", "Review")
	governed, err := s.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("governance evaluation: %v", err)
	}
	if governed.Outcome != AuthorityAuthorised {
		t.Fatalf("governance chain refused: %+v", governed)
	}
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-mb36-link", Name: "Understanding linkage engram",
		UnderstandingEvent: eventID, Confidence: "0.88",
	}))
	if err != nil {
		t.Fatalf("craft linked engram candidate: %v", err)
	}
	m := decodeEngramDocument(t, mustDoc(t, s, ref))
	ue, ok := m["Understanding Event"].(map[string]any)
	if !ok {
		t.Fatalf("engram Understanding Event is not a mapping: %v", m["Understanding Event"])
	}
	if got, _ := ue["target_class"].(string); got != "FA-UNDERSTANDING-EVENT" || gotId(ue) != eventID {
		t.Fatalf("engram candidate event linkage broken: %v", ue)
	}

	// Governance chain retained: every hop remains addressable and the
	// decision re-evaluates identically alongside the event estate.
	mb36AssertActive(t, s, roleRef, "role")
	mb36AssertActive(t, s, assignmentRef, "assignment")
	mb36AssertActive(t, s, bindingRef, "binding")
	mb36AssertActive(t, s, permissionRef, "permission")
	again, err := s.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil {
		t.Fatalf("re-evaluation: %v", err)
	}
	if again != governed {
		t.Fatalf("governance chain diverged alongside the event estate: %+v vs %+v", again, governed)
	}

	// Replay: the event resolves and replays with provenance intact.
	resolved, err := understandingevent.Resolve(s.Store, eventID)
	if err != nil {
		t.Fatalf("resolve event: %v", err)
	}
	if resolved.Id != eventID {
		t.Fatalf("event replay identity diverged: %v", resolved.Id)
	}
	inputs, err := understandingevent.ReplayLoad(s.Store, eventID)
	if err != nil {
		t.Fatalf("replay load: %v", err)
	}
	if inputs.EventID != eventID || len(inputs.UnderstandingProvider) == 0 || len(inputs.DeterminismProfile) == 0 {
		t.Fatalf("event replay provenance incomplete: %+v", inputs)
	}
}

// TestMB36PromotionBoundary pins RAT-B3-6-I3: governance interaction with
// the promotion boundary is complete — the Promote operation carries a full
// governance chain (assignment, binding, permission, authorised decision
// disclosing the whole authority chain) and the promoted record's governance
// carriage (Reviewed By / Approved By) is persisted on the engram candidate.
func TestMB36PromotionBoundary(t *testing.T) {
	s := openTestSession(t)
	const eventID = "fa-understanding-event-mb36-promo"
	ec := completedAttributedEvent(t, eventID)
	if _, err := understandingevent.Persist(s.Store, ec, 1); err != nil {
		t.Fatalf("persist producing event: %v", err)
	}
	roleRef, assignmentRef, bindingRef, err := buildPermissionChain(t, s, "i3", "Approver", "principal-approver", "Promote")
	if err != nil {
		t.Fatalf("build Promote chain: %v", err)
	}
	permissionRef, err := s.Create(ClassGovernanceOperationPermission, CreateRequest{
		ID: "op-mb35-i3", Role: "Approver", RoleRef: roleRef.ID, BindingRef: bindingRef.ID,
		Operation: "Promote", PermittedBy: "principal-officer",
		PermissionBasis: map[string]any{"outcome": "permitted"},
	})
	if err != nil {
		t.Fatalf("craft Promote permission: %v", err)
	}
	decision, err := s.EvaluateParticipation("principal-approver", "Promote")
	if err != nil {
		t.Fatalf("promotion evaluation: %v", err)
	}
	if decision.Outcome != AuthorityAuthorised {
		t.Fatalf("promotion participation refused: %+v", decision)
	}
	// Governance chain complete: the decision discloses the full authority
	// chain for the promotion boundary.
	if decision.AssignmentRef != assignmentRef || decision.BindingRef != bindingRef ||
		decision.PermissionRef != permissionRef {
		t.Fatalf("promotion decision does not disclose the authority chain: %+v", decision)
	}
	// The promoted record carries its governance carriage.
	ref, err := s.Create(ClassEngram, attributedRequest(CreateRequest{
		ID: "engram-mb36-promo", Name: "Promotion boundary engram",
		UnderstandingEvent: eventID, Confidence: "0.9",
	}))
	if err != nil {
		t.Fatalf("craft promotion engram: %v", err)
	}
	m := decodeEngramDocument(t, mustDoc(t, s, ref))
	attr, _ := m["Attribution"].(map[string]any)
	if got, _ := attr["Reviewed By"].(string); got != "governance-review" {
		t.Fatalf("promotion governance carriage Reviewed By = %q", got)
	}
	if got, _ := attr["Approved By"].(string); got != "owning-system" {
		t.Fatalf("promotion governance carriage Approved By = %q", got)
	}
}

// TestMB36MultiActorGovernance pins RAT-B3-6-I4: requester, reviewer and
// approver are represented simultaneously — three attributed governance
// chains co-exist in one estate, every participation decision authorises for
// its own actor only, and the attribution survives replay identically.
func TestMB36MultiActorGovernance(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	buildFullGovernanceChain(t, s, "i4r", "Reviewer", "principal-reviewer", "Review")
	buildFullGovernanceChain(t, s, "i4a", "Approver", "principal-approver", "Approve")
	buildFullGovernanceChain(t, s, "i4p", "Collection Owner", "principal-owner", "Promote")
	review, err := s.EvaluateParticipation("principal-reviewer", "Review")
	if err != nil || review.Outcome != AuthorityAuthorised {
		t.Fatalf("reviewer participation: %v %+v", err, review)
	}
	approve, err := s.EvaluateParticipation("principal-approver", "Approve")
	if err != nil || approve.Outcome != AuthorityAuthorised {
		t.Fatalf("approver participation: %v %+v", err, approve)
	}
	promote, err := s.EvaluateParticipation("principal-owner", "Promote")
	if err != nil || promote.Outcome != AuthorityAuthorised {
		t.Fatalf("promoter participation: %v %+v", err, promote)
	}
	// Cross-actor isolation: no actor inherits another's standing.
	for _, probe := range []struct{ assignee, operation string }{
		{"principal-reviewer", "Approve"}, {"principal-approver", "Review"},
		{"principal-owner", "Review"}, {"principal-ghost", "Promote"},
	} {
		if decision, err := s.EvaluateParticipation(probe.assignee, probe.operation); err != nil {
			t.Fatalf("cross-actor evaluation: %v", err)
		} else if decision.Outcome != AuthorityRefused {
			t.Fatalf("cross-actor standing leaked: %s/%s %+v", probe.assignee, probe.operation, decision)
		}
	}
	s.Close()

	// Attribution survives replay.
	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)
	if replayed, err := fresh.EvaluateParticipation("principal-reviewer", "Review"); err != nil || replayed != review {
		t.Fatalf("reviewer attribution diverged under replay: %v %+v", err, replayed)
	}
	if replayed, err := fresh.EvaluateParticipation("principal-approver", "Approve"); err != nil || replayed != approve {
		t.Fatalf("approver attribution diverged under replay: %v %+v", err, replayed)
	}
	if replayed, err := fresh.EvaluateParticipation("principal-owner", "Promote"); err != nil || replayed != promote {
		t.Fatalf("promoter attribution diverged under replay: %v %+v", err, replayed)
	}
}

// TestMB36EndToEndAuditability pins RAT-B3-6-I5: an accepted operation can
// be audited from first declaration through replay — every hop of the
// accepted Review participation is walked in declaration order in a fresh
// session, with identity, attribution, timestamp and lineage disclosed at
// each hop, and the replayed decision matches the accepted one.
func TestMB36EndToEndAuditability(t *testing.T) {
	loc := t.TempDir()
	s, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open first session: %v", err)
	}
	roleRef, assignmentRef, bindingRef, permissionRef := buildFullGovernanceChain(
		t, s, "i5", "Collection Owner", "principal-owner", "Review")
	accepted, err := s.EvaluateParticipation("principal-owner", "Review")
	if err != nil {
		t.Fatalf("evaluation: %v", err)
	}
	if accepted.Outcome != AuthorityAuthorised {
		t.Fatalf("accepted operation refused: %+v", accepted)
	}
	s.Close()

	// Audit walk: first declaration through replay, in a fresh session.
	fresh, err := openSessionAt(loc)
	if err != nil {
		t.Fatalf("open fresh session: %v", err)
	}
	t.Cleanup(fresh.Close)

	// Hop 1 — first declaration: identity, declaration basis, declared-at
	// instant and attribution.
	roleDoc := mustDoc(t, fresh, roleRef)
	for _, term := range []string{"role-mb34-i5", "Collection Owner", "Declared Basis", declaredRoleCanonicalInstant} {
		if !bytes.Contains(roleDoc, []byte(term)) {
			t.Fatalf("audit hop 1 (declaration) missing %q", term)
		}
	}
	// Hop 2 — attribution: assignee, assigning actor, assigned-at and
	// declaration lineage.
	assignmentDoc := mustDoc(t, fresh, assignmentRef)
	for _, term := range []string{"principal-owner", "principal-officer", declaredRoleCanonicalInstant, "role-mb34-i5"} {
		if !bytes.Contains(assignmentDoc, []byte(term)) {
			t.Fatalf("audit hop 2 (attribution) missing %q", term)
		}
	}
	// Hop 3 — governance constraint: bound role, operation, bound-at.
	bindingDoc := mustDoc(t, fresh, bindingRef)
	for _, term := range []string{"Review", "principal-officer", declaredRoleCanonicalInstant, "role-mb34-i5"} {
		if !bytes.Contains(bindingDoc, []byte(term)) {
			t.Fatalf("audit hop 3 (binding) missing %q", term)
		}
	}
	// Hop 4 — participation constraint: realised binding, permission actor.
	permissionDoc := mustDoc(t, fresh, permissionRef)
	for _, term := range []string{"principal-officer", declaredRoleCanonicalInstant, "ab-mb34-i5"} {
		if !bytes.Contains(permissionDoc, []byte(term)) {
			t.Fatalf("audit hop 4 (permission) missing %q", term)
		}
	}
	// Hop 5 — replay: the accepted decision replays identically.
	replayed, err := fresh.EvaluateParticipation("principal-owner", "Review")
	if err != nil {
		t.Fatalf("replayed decision: %v", err)
	}
	if replayed != accepted {
		t.Fatalf("audit replay diverged: %+v vs %+v", replayed, accepted)
	}
}
