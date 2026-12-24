package service

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
)

// DEX-01..06 and EFF-01..04: delegated execution and effective-authority
// intersection project the accepted F18-2 contracts across the boundary
// unchanged. Governance refusal overrides admission and trust (EFF-02);
// every trust-stage failure folds into the one uniform 403 envelope.

// dexRequest is the standard delegated-mode GET for these suites.
func dexRequest(t *testing.T, f *testFixture, secret, delegationID string) (int, []byte) {
	t.Helper()
	return get(t, f.endpoint, map[string]string{
		"Lattice-Credential":     secret,
		"Lattice-Execution-Mode": "on-behalf-of-user",
		"Lattice-Delegation-ID":  delegationID,
	})
}

// TestDEX01ValidDelegationExecutesWithIntersection — DEX-01.
func TestDEX01ValidDelegationExecutesWithIntersection(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-dex01", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-dex01", "user-dex01", []string{testScope})
	mkDelegation(t, f, "del-dex01", "user-dex01", "svc-dex01", []string{testScope}, time.Hour)

	code, body := dexRequest(t, f, svcSecret, "del-dex01")
	if code != http.StatusOK {
		t.Fatalf("valid delegated execution refused: status %d body %s", code, body)
	}
	if !contains(body, `"status":"accepted"`) ||
		!contains(body, `"execution_mode":"on-behalf-of-user"`) ||
		!contains(body, `"calling_principal_id":"svc-dex01"`) ||
		!contains(body, `"delegating_principal_id":"user-dex01"`) ||
		!contains(body, `"delegation_id":"del-dex01"`) ||
		!contains(body, `"effective_scopes":["`+testScope+`"]`) {
		t.Fatalf("delegated attribution is not the accepted intersection: %s", body)
	}
}

// TestDEX02ServiceKeyAloneCannotActAsUser — DEX-02: delegated mode without
// a declared delegation identity is a bad request, never an anonymous
// as-user execution (EXEC-03, SA-04).
func TestDEX02ServiceKeyAloneCannotActAsUser(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	_, svcSecret := mkService(t, f, "svc-dex02", "user-dex02", []string{testScope})
	mkPrincipal(t, f, "user-dex02", identity.KindUser, "")

	code, body := get(t, f.endpoint, map[string]string{
		"Lattice-Credential":     svcSecret,
		"Lattice-Execution-Mode": "on-behalf-of-user"})
	if code != http.StatusBadRequest || string(body) != `{"status":"refused","disposition":"bad-request"}` {
		t.Fatalf("delegated mode without delegation identity: status %d body %s", code, body)
	}
}

// TestDEX03ExpiredDelegationBlocksExecution — DEX-03: a delegation whose
// expiry has passed blocks execution at the boundary (AC-09: per-request
// resolution, no caching).
func TestDEX03ExpiredDelegationBlocksExecution(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-dex03", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-dex03", "user-dex03", []string{testScope})
	d := mkDelegation(t, f, "del-dex03", "user-dex03", "svc-dex03", []string{testScope}, time.Millisecond)
	for time.Now().UTC().Before(d.ExpiresAt.Add(50 * time.Millisecond)) {
		time.Sleep(5 * time.Millisecond)
	}

	code, body := dexRequest(t, f, svcSecret, "del-dex03")
	if code != http.StatusForbidden || string(body) != `{"status":"refused","disposition":"execution-refused"}` {
		t.Fatalf("expired delegation: status %d body %s", code, body)
	}
}

// TestDEX04RevokedDelegationBlocksExecution — DEX-04.
func TestDEX04RevokedDelegationBlocksExecution(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-dex04", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-dex04", "user-dex04", []string{testScope})
	mkDelegation(t, f, "del-dex04", "user-dex04", "svc-dex04", []string{testScope}, time.Hour)

	code, _ := dexRequest(t, f, svcSecret, "del-dex04")
	if code != http.StatusOK {
		t.Fatalf("delegated execution refused before revocation: status %d", code)
	}
	if err := f.ts.RevokeDelegation("del-dex04", "user-dex04", time.Now().UTC()); err != nil {
		t.Fatalf("revoke delegation: %v", err)
	}
	code, body := dexRequest(t, f, svcSecret, "del-dex04")
	if code != http.StatusForbidden || string(body) != `{"status":"refused","disposition":"execution-refused"}` {
		t.Fatalf("revoked delegation accepted: status %d body %s", code, body)
	}
}

// TestDEX05CredentialScopeLimitsDelegatedAuthority — DEX-05: a service
// credential whose scopes do not intersect the delegation chain cannot
// ride the delegation; the intersection fails closed.
func TestDEX05CredentialScopeLimitsDelegatedAuthority(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-dex05", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-dex05", "user-dex05", []string{"lattice:unrelated"})
	mkDelegation(t, f, "del-dex05", "user-dex05", "svc-dex05", []string{testScope}, time.Hour)

	code, body := dexRequest(t, f, svcSecret, "del-dex05")
	if code != http.StatusForbidden || string(body) != `{"status":"refused","disposition":"execution-refused"}` {
		t.Fatalf("narrow credential scope rode a delegation: status %d body %s", code, body)
	}
}

// TestDEX06SuspendedDelegatorBlocksExecution — DEX-06: a suspended
// delegating principal anywhere in the chain fails the chain closed
// (CHAIN-07, SEC2-03 projection).
func TestDEX06SuspendedDelegatorBlocksExecution(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-dex06", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-dex06", "user-dex06", []string{testScope})
	mkDelegation(t, f, "del-dex06", "user-dex06", "svc-dex06", []string{testScope}, time.Hour)

	code, _ := dexRequest(t, f, svcSecret, "del-dex06")
	if code != http.StatusOK {
		t.Fatalf("delegated execution refused before suspension: status %d", code)
	}
	if _, err := f.is.SetPrincipalStatus("user-dex06", identity.StatusSuspended, "user-dex06"); err != nil {
		t.Fatalf("suspend delegator: %v", err)
	}
	code, body := dexRequest(t, f, svcSecret, "del-dex06")
	if code != http.StatusForbidden || string(body) != `{"status":"refused","disposition":"execution-refused"}` {
		t.Fatalf("suspended delegator accepted: status %d body %s", code, body)
	}
}

// TestEFF01EffectiveAuthorityIsPerRequestIntersection — EFF-01: the
// granted effective scope is exactly the intersection of the delegator's
// current governance grants with the chain and credential scopes, resolved
// per request (WS-B-3, AC-07).
func TestEFF01EffectiveAuthorityIsPerRequestIntersection(t *testing.T) {
	// Governance grants only lattice:thin although the delegation and the
	// credential both carry the wider testScope: the intersection must be
	// the narrower grant, never the union.
	f := newFixture(t, func(pid string) []string {
		if pid == "user-eff01" {
			return []string{"lattice:thin"}
		}
		return []string{testScope}
	})
	mkUser(t, f, "user-eff01", []string{testScope, "lattice:thin"})
	_, svcSecret := mkService(t, f, "svc-eff01", "user-eff01", []string{testScope, "lattice:thin"})
	mkDelegation(t, f, "del-eff01", "user-eff01", "svc-eff01", []string{testScope, "lattice:thin"}, time.Hour)

	code, body := dexRequest(t, f, svcSecret, "del-eff01")
	if code != http.StatusOK {
		t.Fatalf("delegated execution refused: status %d body %s", code, body)
	}
	if !contains(body, `"effective_scopes":["lattice:thin"]`) {
		t.Fatalf("effective authority is not the narrower intersection: %s", body)
	}
}

// TestEFF02GovernanceRefusalOverridesAdmissionAndTrust — EFF-02: with no
// governance grants at all, every execution — as-service and delegated —
// is refused regardless of valid credentials and valid delegations
// (SEC3-06: no privileged fallback).
func TestEFF02GovernanceRefusalOverridesAdmissionAndTrust(t *testing.T) {
	f := newFixture(t, nil)
	mkUser(t, f, "user-eff02", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-eff02", "user-eff02", []string{testScope})
	mkDelegation(t, f, "del-eff02", "user-eff02", "svc-eff02", []string{testScope}, time.Hour)

	code, body := get(t, f.endpoint, map[string]string{"Lattice-Credential": svcSecret})
	if code != http.StatusForbidden || string(body) != `{"status":"refused","disposition":"execution-refused"}` {
		t.Fatalf("as-service execution without governance: status %d body %s", code, body)
	}
	code, body = dexRequest(t, f, svcSecret, "del-eff02")
	if code != http.StatusForbidden || string(body) != `{"status":"refused","disposition":"execution-refused"}` {
		t.Fatalf("delegated execution without governance: status %d body %s", code, body)
	}
}

// TestEFF03FullAttributionRecordedPerRequest — EFF-03: the accepted
// attribution names the calling service, the credential, the credential
// owner, the acting principal, the delegating principal and the delegation
// (AC-12).
func TestEFF03FullAttributionRecordedPerRequest(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-eff03", []string{testScope})
	c, svcSecret := mkService(t, f, "svc-eff03", "user-eff03", []string{testScope})
	mkDelegation(t, f, "del-eff03", "user-eff03", "svc-eff03", []string{testScope}, time.Hour)

	code, body := dexRequest(t, f, svcSecret, "del-eff03")
	if code != http.StatusOK {
		t.Fatalf("delegated execution refused: status %d body %s", code, body)
	}
	for _, marker := range []string{
		`"calling_principal_id":"svc-eff03"`,
		`"calling_principal_kind":"service"`,
		`"credential_id":"` + c.ID + `"`,
		`"credential_owner_id":"svc-eff03"`,
		`"acting_principal_id":"svc-eff03"`,
		`"delegating_principal_id":"user-eff03"`,
		`"delegation_id":"del-eff03"`,
	} {
		if !contains(body, marker) {
			t.Fatalf("attribution is missing %s: %s", marker, body)
		}
	}
	// The service audit stream of record carries the same attribution
	// without any secret material.
	raw, err := os.ReadFile(filepath.Join(f.auditDir, "audit", "audit.jsonl"))
	if err != nil {
		t.Fatalf("read service audit: %v", err)
	}
	if !strings.Contains(string(raw), `"outcome":"accepted"`) ||
		!strings.Contains(string(raw), `"calling_principal_id":"svc-eff03"`) ||
		!strings.Contains(string(raw), `"delegating_principal_id":"user-eff03"`) {
		t.Fatalf("service audit stream lacks the attribution of record: %s", raw)
	}
}

// TestEFF04NoDurableSessionAuthorityAcrossRequests — EFF-04: attribution
// resolves per request with no durable session; identical requests admit
// identically, and a mid-session revocation is effective immediately.
func TestEFF04NoDurableSessionAuthorityAcrossRequests(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	c, secret := mkUser(t, f, "user-eff04", []string{testScope})

	code1, body1 := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	code2, body2 := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code1 != http.StatusOK || code2 != http.StatusOK || string(body1) != string(body2) {
		t.Fatalf("repeated requests did not resolve identically: %d/%d %s/%s", code1, code2, body1, body2)
	}
	if err := f.is.RevokeCredential(c.ID, "user-eff04", time.Now().UTC()); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	code3, body3 := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code3 != http.StatusUnauthorized || string(body3) != uniform401 {
		t.Fatalf("revocation not effective across requests: status %d body %s", code3, body3)
	}
}
