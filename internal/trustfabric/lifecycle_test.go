package trustfabric

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
)

// SEC2 population: lifecycle reconciliation and security posture —
// credential/session invalidation, principal suspension and deactivation,
// cross-principal confusion, disclosure boundaries and fail-closed
// behaviour on missing trust data (F18-2-E).

func TestSEC201PasswordResetInvalidatesPriorVerifier(t *testing.T) {
	// The Argon2id verifier is the complete password-derived
	// authentication state: there is no durable session artefact beside
	// it, so replacing the verifier invalidates all prior password
	// authentication (F18-2-E).
	v1, err := identity.HashPassword("original-passphrase", identity.DefaultPasswordParams)
	mustAccept(t, err, "hash original password")
	res, verifyErr := identity.VerifyPassword("original-passphrase", v1)
	mustAccept(t, verifyErr, "verify original password against v1")
	if !res.Verified {
		t.Fatalf("the current password must verify against its own current-params verifier")
	}
	if res.NeedsRehash {
		t.Fatalf("a current-params hash must not signal rehash")
	}

	// A password reset mints a new verifier with a fresh unique salt.
	v2, err := identity.HashPassword("reset-passphrase", identity.DefaultPasswordParams)
	mustAccept(t, err, "hash reset password")

	// The previous credential no longer verifies against the new verifier.
	res, verifyErr = identity.VerifyPassword("original-passphrase", v2)
	mustAccept(t, verifyErr, "verify old password against v2")
	if res.Verified {
		t.Fatalf("the pre-reset password must not verify after reset")
	}
	if res.NeedsRehash {
		t.Fatalf("a failed verification must not signal rehash")
	}
	res, verifyErr = identity.VerifyPassword("reset-passphrase", v2)
	mustAccept(t, verifyErr, "verify new password against v2")
	if !res.Verified {
		t.Fatalf("the reset password must verify")
	}
	if v1 == v2 {
		t.Fatalf("verifiers must differ: unique salts are mandatory (PW-01)")
	}
}

func TestSEC202CredentialRevocationInvalidatesDependentDelegation(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	cred, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-simple",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})

	_, err := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 secret,
		DelegationID:           "del-simple",
		DelegatorGrantedScopes: []string{"scope:read"},
		Now:                    matrixNow,
	})
	mustAccept(t, err, "delegated execution before credential revocation")

	// Revoking the calling credential kills every dependent delegated
	// execution (F18-2-E).
	mustAccept(t, is.RevokeCredential(cred.ID, "u-alice", matrixNow.Add(time.Minute)), "credential revocation")

	_, err = ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret:                 secret,
		DelegationID:           "del-simple",
		DelegatorGrantedScopes: []string{"scope:read"},
		Now:                    matrixNow.Add(2 * time.Minute),
	})
	mustET1Refusal(t, err, "delegated execution under a revoked credential")

	// The delegation record itself remains intact: revocation of the
	// credential must not mutate delegation history (provenance
	// preservation).
	d, err := ts.GetDelegation("del-simple")
	mustAccept(t, err, "delegation record remains readable")
	if d.Status != DelegationStatusActive {
		t.Fatalf("credential revocation must not mutate the delegation record, got status %q", d.Status)
	}
}

func TestSEC203SuspendedPrincipalFailsClosed(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	_, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-simple",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})

	// Suspend the calling service: both execution modes refuse.
	mustAccept(t, asError(is.SetPrincipalStatus("svc-alpha", identity.StatusSuspended, "u-alice")),
		"suspend calling service")
	_, err := ts.ResolveServiceExecution(is, ServiceExecutionRequest{
		Secret: secret, GrantedScopes: []string{"scope:read"}, Now: matrixNow})
	mustET1Refusal(t, err, "as-service execution for a suspended principal")
	_, err = ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret: secret, DelegationID: "del-simple",
		DelegatorGrantedScopes: []string{"scope:read"}, Now: matrixNow})
	mustET1Refusal(t, err, "delegated execution for a suspended principal")

	// A suspended delegator invalidates its chain.
	mustAccept(t, asError(is.SetPrincipalStatus("u-alice", identity.StatusSuspended, "u-alice")),
		"suspend delegator")
	_, err = EvaluateDelegationChain(ts, is, "del-simple", matrixNow)
	mustET1Refusal(t, err, "chain evaluation with a suspended delegator (CHAIN-07)")

	// Restoration restores only the recorded state; the chain is
	// evaluable again because every principal is active.
	mustAccept(t, asError(is.SetPrincipalStatus("u-alice", identity.StatusActive, "u-alice")),
		"restore delegator")
	mustAccept(t, asError(is.SetPrincipalStatus("svc-alpha", identity.StatusActive, "u-alice")),
		"restore calling service")
	_, err = EvaluateDelegationChain(ts, is, "del-simple", matrixNow)
	mustAccept(t, err, "chain evaluation after restoration")
}

func TestSEC204DeactivationIsTerminalWithProvenancePreserved(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	_, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-simple",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})

	mustAccept(t, asError(is.SetPrincipalStatus("svc-alpha", identity.StatusDeactivated, "u-alice")),
		"deactivate calling service")

	// Deactivation is terminal: no further lifecycle transition is
	// accepted for the principal.
	if err := asError(is.SetPrincipalStatus("svc-alpha", identity.StatusActive, "u-alice")); !store.IsET1(err) {
		t.Fatalf("deactivation must be terminal, got %v", err)
	}

	// The historical record remains readable for provenance (F18-1-A).
	p, err := is.GetPrincipal("svc-alpha")
	mustAccept(t, err, "deactivated principal record remains readable")
	if p.Status != identity.StatusDeactivated || p.ID != "svc-alpha" {
		t.Fatalf("deactivated principal identity must be preserved: %+v", p)
	}

	// Execution fails closed after deactivation.
	_, err = ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret: secret, DelegationID: "del-simple",
		DelegatorGrantedScopes: []string{"scope:read"}, Now: matrixNow})
	mustET1Refusal(t, err, "delegated execution for a deactivated principal")
}

func TestSEC205CrossPrincipalDelegationConfusionRefused(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	mkService(t, is, "svc-beta", "u-alice")
	_, credAlpha := mkCredential(t, is, "svc-alpha", []string{"scope:read"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-beta",
		DelegatorID: "u-alice", ActingID: "svc-beta", Capabilities: []string{"scope:read"}})

	// svc-alpha's credential cannot ride the delegation issued to
	// svc-beta: the acting principal of the delegation must be exactly the
	// credential's owning principal (SEC2-05, EXEC-03).
	_, err := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret: credAlpha, DelegationID: "del-beta",
		DelegatorGrantedScopes: []string{"scope:read"}, Now: matrixNow})
	mustET1Refusal(t, err, "cross-principal delegation confusion")
	if !strings.Contains(err.Error(), "delegated execution refused") {
		t.Fatalf("confusion refusal must be uniform and oracle-free: %v", err)
	}
}

func TestSEC206ForeignClassesAndSecretExcludedFromTrustStorage(t *testing.T) {
	// The trust store files only its closed class set; knowledge (FA-*),
	// governance (FB-*) and identity (ID-) classes are refused (SEC2-06).
	for _, foreign := range []string{"FA-KNOWLEDGE-ENGRAM", "FB-GOVERNANCE-ROLE", "ID-IDENTITY-PRINCIPAL", "ID-CREDENTIAL-VERIFIER"} {
		if err := refuseForeignClass(foreign); err == nil || !store.IsET1(err) {
			t.Fatalf("foreign class %s must be refused, got %v", foreign, err)
		}
	}
	for _, own := range []string{ClassDelegation, ClassTrust, ClassAttestation, ClassTrustPolicy} {
		if err := refuseForeignClass(own); err != nil {
			t.Fatalf("own class %s must be accepted, got %v", own, err)
		}
	}

	// The audit struct is closed: its JSON encoding admits only the fixed
	// attribution keys — there is no field a caller could use to smuggle
	// secret material into the audit stream.
	raw, err := json.Marshal(TrustAuditEvent{At: matrixNow, Op: "op", Outcome: "accepted"})
	mustAccept(t, err, "marshal audit event")
	var fields map[string]any
	mustAccept(t, json.Unmarshal(raw, &fields), "unmarshal audit event")
	for key := range fields {
		switch key {
		case "at", "op", "outcome", "actor", "principal", "record", "detail":
		default:
			t.Fatalf("unexpected audit field %q: the audit struct is closed", key)
		}
	}
}

func TestSEC207UniformOracleFreeRefusals(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")
	cred, secret := mkCredential(t, is, "svc-alpha", []string{"scope:read"})
	mkDelegation(t, ts, is, DelegationOptions{ID: "del-simple",
		DelegatorID: "u-alice", ActingID: "svc-alpha", Capabilities: []string{"scope:read"}})

	// An empty secret is refused by both execution modes.
	_, err := ts.ResolveServiceExecution(is, ServiceExecutionRequest{
		Secret: "", GrantedScopes: []string{"scope:read"}, Now: matrixNow})
	mustET1Refusal(t, err, "empty secret, as-service mode")
	_, emptyDelegated := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret: "", DelegationID: "del-simple",
		DelegatorGrantedScopes: []string{"scope:read"}, Now: matrixNow})
	mustET1Refusal(t, emptyDelegated, "empty secret, delegated mode")

	// Every delegated failure path folds into the one uniform typed
	// refusal: unknown secret, revoked credential, unknown delegation and
	// suspended caller are indistinguishable at the refusal surface.
	const uniform = "ET-1 execution-resolve [AT-DELEGATION]: delegated execution refused: the presented execution context is not accepted"
	_, unknownSecret := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret: identity.SecretPrefix + "bogus-secret-material", DelegationID: "del-simple",
		DelegatorGrantedScopes: []string{"scope:read"}, Now: matrixNow})
	mustET1Refusal(t, unknownSecret, "unknown secret")

	mustAccept(t, is.RevokeCredential(cred.ID, "u-alice", matrixNow.Add(time.Minute)), "revoke credential")
	_, revokedCred := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret: secret, DelegationID: "del-simple",
		DelegatorGrantedScopes: []string{"scope:read"}, Now: matrixNow})
	mustET1Refusal(t, revokedCred, "revoked credential")

	_, unknownDelegation := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret: secret, DelegationID: "del-unknown",
		DelegatorGrantedScopes: []string{"scope:read"}, Now: matrixNow})
	mustET1Refusal(t, unknownDelegation, "unknown delegation")

	mustAccept(t, asError(is.SetPrincipalStatus("svc-alpha", identity.StatusSuspended, "u-alice")),
		"suspend caller")
	_, suspendedCaller := ts.ResolveDelegatedExecution(is, DelegatedExecutionRequest{
		Secret: secret, DelegationID: "del-simple",
		DelegatorGrantedScopes: []string{"scope:read"}, Now: matrixNow})
	mustET1Refusal(t, suspendedCaller, "suspended caller")

	for name, err := range map[string]error{
		"empty secret":       emptyDelegated,
		"unknown secret":     unknownSecret,
		"revoked credential": revokedCred,
		"unknown delegation": unknownDelegation,
		"suspended caller":   suspendedCaller,
	} {
		if err.Error() != uniform {
			t.Fatalf("%s refusal is not the uniform delegated refusal: %q", name, err.Error())
		}
	}
}

func TestSEC208FailClosedOnMissingTrustData(t *testing.T) {
	is, ts := newStores(t)
	mkUser(t, is, "u-alice")
	mkService(t, is, "svc-alpha", "u-alice")

	// An unknown trust record can never produce a permitted decision:
	// missing trust data fails closed (SEC2-08, TRUST-02).
	d, err := ts.EvaluateTrust(is, TrustRequest{
		TrustID: "tr-absent", SubjectID: "svc-alpha", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true, Now: matrixNow})
	mustAccept(t, err, "missing-trust refusal is a valid outcome")
	if d.Overall != TrustRefused {
		t.Fatalf("missing trust data must refuse, got %q", d.Overall)
	}

	// An unknown trust subject also fails closed.
	mkTrust(t, ts, is, TrustOptions{ID: "tr-1",
		Kind: TrustKindService, SubjectID: "svc-alpha", IssuerID: "u-alice"})
	d, err = ts.EvaluateTrust(is, TrustRequest{
		TrustID: "tr-1", SubjectID: "svc-unknown", Kind: TrustKindService,
		CredentialVerified: true, GovernancePermitted: true, Now: matrixNow})
	mustAccept(t, err, "unknown-subject refusal is a valid outcome")
	if d.Overall != TrustRefused {
		t.Fatalf("unknown subject must refuse, got %q", d.Overall)
	}

	// Missing delegation data fails closed in chain evaluation (ET-2
	// absence degrades to the typed chain refusal, never to acceptance).
	_, err = EvaluateDelegationChain(ts, is, "del-absent", matrixNow)
	mustET1Refusal(t, err, "chain evaluation over an absent record (CHAIN-08)")
}

// asError adapts the two-value identity lifecycle calls to the single
// error the helper helpers accept.
func asError(_ identity.Principal, err error) error { return err }
