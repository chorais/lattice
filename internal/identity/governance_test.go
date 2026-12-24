package identity_test

// ECOS-F:18 F18-1 governance-linkage tests (external package: the operator
// package imports identity, so the WS-B-3 linkage cannot live inside the
// identity package test binary). These tests disposition the governance
// halves of matrix cases ID-04, GOV-01 and GOV-02: authentication
// establishes identity; governance evaluates authority — and the two never
// collapse into each other.

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/invocation"
	"github.com/chorais/lattice/internal/operator"
	"github.com/chorais/lattice/internal/store"
)

var governanceNow = time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)

func openStores(t *testing.T) (*identity.IdentityStore, string, string) {
	t.Helper()
	base := t.TempDir()
	identityRoot := filepath.Join(base, "identity")
	knowledgeRoot := filepath.Join(base, "knowledge")
	if err := identity.EnforceStorageSeparation(identityRoot, knowledgeRoot); err != nil {
		t.Fatalf("storage separation: %v", err)
	}
	s, err := identity.OpenIdentityStore(identityRoot)
	if err != nil {
		t.Fatalf("open identity store: %v", err)
	}
	return s, identityRoot, knowledgeRoot
}

func createPrincipal(t *testing.T, s *identity.IdentityStore, id string) {
	t.Helper()
	if _, err := s.CreatePrincipal(identity.Principal{ID: id, Kind: identity.KindUser}); err != nil {
		t.Fatalf("create principal %s: %v", id, err)
	}
}

func createCredential(t *testing.T, s *identity.IdentityStore, principalID, scope string) string {
	t.Helper()
	_, secret, err := s.CreateCredential(identity.CredentialOptions{
		PrincipalID: principalID,
		Scopes:      []string{scope},
		ExpiresAt:   governanceNow.Add(time.Hour),
		Now:         governanceNow,
	})
	if err != nil {
		t.Fatalf("create credential for %s: %v", principalID, err)
	}
	return secret
}

func openSession(t *testing.T, knowledgeRoot string) *operator.Session {
	t.Helper()
	session, err := operator.Open(invocation.ProviderSpec{Name: "filesystem", Location: knowledgeRoot})
	if err != nil {
		t.Fatalf("open operator session: %v", err)
	}
	t.Cleanup(session.Close)
	return session
}

// ID-04 (governance half) · Authority assignments cannot be inferred from
// knowledge or identity: an identity principal with no ACTIVE role
// assignment holds no authority, and governance evaluation consults only
// persisted governance records.
func TestID04AuthorityNotInferredFromIdentityOrKnowledge(t *testing.T) {
	s, _, knowledgeRoot := openStores(t)
	createPrincipal(t, s, "principal-infer-01")
	session := openSession(t, knowledgeRoot)
	decision, err := session.EvaluateAuthority("principal-infer-01", "Review")
	if err != nil {
		t.Fatalf("evaluate authority: %v", err)
	}
	if decision.Outcome != operator.AuthorityRefused {
		t.Fatalf("identity existence must never imply authority: %+v", decision)
	}
}

// GOV-01 · Authentication does not bypass governance: the authenticated
// context carries identity and attribution only, and governance still
// refuses an authenticated principal holding no role assignment.
func TestGOV01AuthenticationDoesNotBypassGovernance(t *testing.T) {
	s, _, knowledgeRoot := openStores(t)
	createPrincipal(t, s, "principal-gov01-01")
	secret := createCredential(t, s, "principal-gov01-01", "knowledge:read")
	ctx, err := s.Authenticate(secret, identity.ModeAsService, governanceNow)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	// The context carries identity and attribution only — there is no
	// authority, permission or grant field on AuthContext to consult.
	if ctx.PrincipalID == "" || ctx.CredentialID == "" || ctx.Kind != identity.KindUser {
		t.Fatalf("authenticated context must attribute identity: %+v", ctx)
	}
	if len(ctx.Scopes) != 1 || ctx.Scopes[0] != "knowledge:read" {
		t.Fatalf("context carries the credential scopes as restrictions, not grants: %+v", ctx)
	}
	session := openSession(t, knowledgeRoot)
	decision, err := session.EvaluateAuthority(ctx.PrincipalID, "Review")
	if err != nil {
		t.Fatalf("evaluate authority: %v", err)
	}
	if decision.Outcome != operator.AuthorityRefused {
		t.Fatalf("authentication must never bypass governance evaluation: %+v", decision)
	}
}

// GOV-04 · Credential material absent from knowledge records: a real
// knowledge session shares nothing with the identity store — the knowledge
// tree never contains credential material, and the identity store never
// files knowledge classes (the class-guard half is dispositioned in the
// internal package's ID-03/ID-04 tests).
func TestGOV04CredentialMaterialAbsentFromKnowledgeRecords(t *testing.T) {
	s, _, knowledgeRoot := openStores(t)
	createPrincipal(t, s, "principal-gov04-01")
	secret := createCredential(t, s, "principal-gov04-01", "test:read")
	digest := identity.SecretDigest(secret)
	openSession(t, knowledgeRoot)
	err := filepath.WalkDir(knowledgeRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, forbidden := range []string{secret, digest, identity.ClassCredentialVerifier} {
			if strings.Contains(string(raw), forbidden) {
				t.Errorf("knowledge file %s contains credential material %q", path, forbidden)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk knowledge tree: %v", err)
	}
	// The audit stream of the identity store carries no credential material
	// either (GOV-03 half already covered internally); here the credential
	// record itself is verified to hold only the verifier.
	events := readAuditEvents(t, s)
	for _, ev := range events {
		if strings.Contains(ev.Detail, secret) || strings.Contains(ev.Detail, digest) {
			t.Fatalf("audit event must never carry credential material: %+v", ev)
		}
	}
}

// readAuditEvents decodes the identity store's append-only audit stream.
func readAuditEvents(t *testing.T, s *identity.IdentityStore) []identity.AuditEvent {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(s.Root(), "audit", "audit.jsonl"))
	if err != nil {
		t.Fatalf("read audit stream: %v", err)
	}
	var events []identity.AuditEvent
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line == "" {
			continue
		}
		var ev identity.AuditEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("malformed audit line %q: %v", line, err)
		}
		events = append(events, ev)
	}
	return events
}

// GOV-02 · Insufficient authority produces governance refusal: no ACTIVE
// assignment exists for the authenticated principal, so every governance
// operation refuses regardless of the credential scopes.
func TestGOV02InsufficientAuthorityProducesGovernanceRefusal(t *testing.T) {
	s, _, knowledgeRoot := openStores(t)
	createPrincipal(t, s, "principal-gov02-01")
	secret := createCredential(t, s, "principal-gov02-01", "knowledge:write")
	ctx, err := s.Authenticate(secret, identity.ModeAsService, governanceNow)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	session := openSession(t, knowledgeRoot)
	for _, op := range []string{"Review", "Promote", "Escalate"} {
		decision, err := session.EvaluateAuthority(ctx.PrincipalID, op)
		if err != nil {
			t.Fatalf("evaluate %s: %v", op, err)
		}
		if decision.Outcome != operator.AuthorityRefused {
			t.Fatalf("insufficient authority must produce REFUSED for %s: %+v", op, decision)
		}
	}
	if _, err := session.EvaluateAuthority(ctx.PrincipalID, "Undefined-Operation"); err == nil || !store.IsET1(err) {
		t.Fatalf("evaluation against an undeclared operation must refuse, got %v", err)
	}
}
