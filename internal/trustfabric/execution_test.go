package trustfabric

import (
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
)

// EXEC population: direct (execute-as-service) and delegated
// (execute-on-behalf-of-user) execution resolution, attribution and the
// binding authority-intersection rule (F18-2-C).

func TestEXEC01ExecuteAsServiceUsesServiceAuthority(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	_, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read", "scope:write", "scope:sign"})

	// Governance grants the service only read and write: the credential's
	// extra scope:sign cannot survive the intersection.
	attr, err := ts.ResolveServiceExecution(is, ServiceExecutionRequest{
		Secret:        secret,
		GrantedScopes: []string{"scope:read", "scope:write"},
		Now:           matrixNow,
	})
	mustAccept(t, err, "as-service execution")
	if attr.ExecutionMode != identity.ModeAsService {
		t.Fatalf("mode must be as-service, got %q", attr.ExecutionMode)
	}
	if len(attr.EffectiveScopes) != 2 || attr.EffectiveScopes[0] != "scope:read" || attr.EffectiveScopes[1] != "scope:write" {
		t.Fatalf("effective scopes must be the credential∩grant intersection, got %v", attr.EffectiveScopes)
	}
	if attr.ActingPrincipalID != "svc-alpha" || attr.CallingPrincipalID != "svc-alpha" {
		t.Fatalf("as-service execution acts under the service's own authority: %+v", attr)
	}
	if attr.DelegatingPrincipalID != "" || attr.DelegationID != "" {
		t.Fatalf("as-service execution must carry no delegation attribution: %+v", attr)
	}
}

func TestEXEC02ValidDelegatedExecutionSucceeds(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	_, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read", "scope:write"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-simple",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read", "scope:write"}})

	attr, err := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 secret,
		DelegationID:           "del-simple",
		DelegatorGrantedScopes: []string{"scope:read", "scope:write"},
		Now:                    matrixNow,
	})
	mustAccept(t, err, "valid delegated execution")
	if attr.ExecutionMode != identity.ModeOnBehalfOfUser {
		t.Fatalf("mode must be on-behalf-of-user, got %q", attr.ExecutionMode)
	}
	if attr.DelegatingPrincipalID != "u-alice" || attr.DelegationID != "del-simple" {
		t.Fatalf("delegation attribution not preserved: %+v", attr)
	}
	if attr.ActingPrincipalID != "svc-alpha" {
		t.Fatalf("acting principal must be the calling service: %+v", attr)
	}
	if len(attr.EffectiveScopes) != 2 {
		t.Fatalf("effective scopes must survive the intersection, got %v", attr.EffectiveScopes)
	}
}

func TestEXEC03ServiceKeyAloneCannotImpersonate(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	_, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-simple",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})

	// A service credential with no declared delegation never impersonates.
	_, err := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 secret,
		DelegatorGrantedScopes: []string{"scope:read"},
		Now:                    matrixNow,
	})
	mustET1Refusal(t, err, "delegated resolution without a declared delegation")

	// An unknown delegation identifier is refused fail closed.
	_, err = ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 secret,
		DelegationID:           "del-never-existed",
		DelegatorGrantedScopes: []string{"scope:read"},
		Now:                    matrixNow,
	})
	mustET1Refusal(t, err, "delegated resolution with an unknown delegation")

	// The refusals are oracle-free: both fold into the one uniform outcome.
	const uniformDelegatedRefusal = "delegated execution refused: the presented execution context is not accepted"
	if !strings.HasSuffix(err.Error(), uniformDelegatedRefusal) {
		t.Fatalf("delegated refusal must be uniform, got %q", err.Error())
	}
}

func TestEXEC04ExpiredDelegationBlocksExecution(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	_, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-short",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"},
		ExpiresAt: matrixNow.Add(time.Hour)})

	// The delegation expires before the credential: resolving after the
	// delegation's expiry fails closed.
	_, err := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 secret,
		DelegationID:           "del-short",
		DelegatorGrantedScopes: []string{"scope:read"},
		Now:                    matrixNow.Add(2 * time.Hour),
	})
	mustET1Refusal(t, err, "delegated execution past delegation expiry")
	if !strings.Contains(err.Error(), "delegated execution refused") {
		t.Fatalf("delegated refusal must be uniform: %v", err)
	}
}

func TestEXEC05RevokedDelegationBlocksExecution(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	_, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-revoked",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})

	mustAccept(t, ts.RevokeDelegation("del-revoked", "u-alice", matrixNow.Add(time.Minute)), "revocation")

	_, err := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 secret,
		DelegationID:           "del-revoked",
		DelegatorGrantedScopes: []string{"scope:read"},
		Now:                    matrixNow.Add(2 * time.Minute),
	})
	mustET1Refusal(t, err, "delegated execution under a revoked delegation")
	if !strings.Contains(err.Error(), "delegated execution refused") {
		t.Fatalf("delegated refusal must be uniform: %v", err)
	}
}

func TestEXEC06ActingPrincipalAndServiceBothAttributed(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	_, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-simple",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})

	attr, err := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 secret,
		DelegationID:           "del-simple",
		DelegatorGrantedScopes: []string{"scope:read"},
		Now:                    matrixNow,
	})
	mustAccept(t, err, "attributed delegated execution")
	// Complete attribution chain (F18-2-AC-09): calling service, credential,
	// credential owner, acting principal, delegating principal, delegation.
	if attr.CallingPrincipalID != "svc-alpha" || attr.ActingPrincipalID != "svc-alpha" {
		t.Fatalf("calling and acting attribution incomplete: %+v", attr)
	}
	if attr.CredentialID == "" || attr.CredentialOwnerID != "svc-alpha" {
		t.Fatalf("credential attribution incomplete: %+v", attr)
	}
	if attr.DelegatingPrincipalID != "u-alice" || attr.DelegationID != "del-simple" {
		t.Fatalf("delegation attribution incomplete: %+v", attr)
	}
	if attr.CallingPrincipalKind != identity.KindService {
		t.Fatalf("calling principal kind must be attributed: %q", attr.CallingPrincipalKind)
	}

	// The accepted execution is audited with actor and delegation identity.
	events := readAudit(t, ts)
	var audited bool
	for _, ev := range events {
		if ev.Op == "execution-resolve" && ev.Outcome == "accepted" && ev.RecordID == "del-simple" {
			audited = true
			if ev.Actor != "svc-alpha" || ev.PrincipalID != "u-alice" {
				t.Fatalf("execution audit attribution incomplete: %+v", ev)
			}
		}
	}
	if !audited {
		t.Fatalf("accepted delegated execution must be audited")
	}
}

func TestEXEC07CredentialScopeLimitsDelegatedAuthority(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-beta", "u-alice")
	_, credSecret := mkCredential(t, is, "svc-beta", []string{"scope:read"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-beta",
		DelegatorID: "u-alice", ActingID: "svc-beta", Capabilities: []string{"scope:read", "scope:write"}})

	// The delegator's grants and the delegation both cover read and write,
	// but the credential only carries scope:read: the credential scope
	// binds the delegated authority (F18-2-B).
	attr, err := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 credSecret,
		DelegationID:           "del-beta",
		DelegatorGrantedScopes: []string{"scope:read", "scope:write"},
		Now:                    matrixNow,
	})
	mustAccept(t, err, "credential-scoped delegated execution")
	if len(attr.EffectiveScopes) != 1 || attr.EffectiveScopes[0] != "scope:read" {
		t.Fatalf("effective scopes must be limited to the credential's scope:read, got %v", attr.EffectiveScopes)
	}
}

func TestEXEC08ResourcePolicyRefusalPreserved(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	_, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read", "scope:write"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-restricted",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read", "scope:write"},
		ResourceRestrictions: []string{"scope:write"}})

	// A restriction removes scope:write from the effective intersection.
	attr, err := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 secret,
		DelegationID:           "del-restricted",
		DelegatorGrantedScopes: []string{"scope:read", "scope:write"},
		Now:                    matrixNow,
	})
	mustAccept(t, err, "restricted delegated execution")
	if len(attr.EffectiveScopes) != 1 || attr.EffectiveScopes[0] != "scope:read" {
		t.Fatalf("resource restriction must remove scope:write, got %v", attr.EffectiveScopes)
	}
	if len(attr.EffectiveResourceRestrictions) != 1 || attr.EffectiveResourceRestrictions[0] != "scope:write" {
		t.Fatalf("effective restrictions must be attributed: %v", attr.EffectiveResourceRestrictions)
	}

	// A restriction that removes every scope leaves no effective authority
	// and fails closed.
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-fully-restricted",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read", "scope:write"},
		ResourceRestrictions: []string{"scope:read", "scope:write"}})
	_, err = ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 secret,
		DelegationID:           "del-fully-restricted",
		DelegatorGrantedScopes: []string{"scope:read", "scope:write"},
		Now:                    matrixNow,
	})
	mustET1Refusal(t, err, "fully restricted delegated execution")
	if !store.IsET1(err) || !strings.Contains(err.Error(), "delegated execution refused") {
		t.Fatalf("empty intersection refusal must be uniform and typed: %v", err)
	}
}
