package f18integration

import (
	"net/http"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/service"
	"github.com/chorais/lattice/internal/trustfabric"
)

// IA5: integrated identity-and-authority matrix over the real service
// boundary (F18-5). Every case drives one authenticated execution through
// the running HTTP foundation and asserts either the full attributed
// success envelope or the exact typed refusal disposition at its stage of
// record (401 unauthenticated at the authentication stage, 400 bad-request
// at the admission stage, 403 execution-refused at the execution/trust
// stage). Time posture follows the accepted F18-3 harnesses: transports
// evaluate at the process clock; valid credentials and delegations carry
// 48h expiries and expiry is exercised through near-future expiries plus a
// short real wait. No clock hook and no bypass exist (TM5 posture).

const (
	ia5AttributionAccepted = "accepted"

	ia5ScopeRead  = "lattice:read"
	ia5ScopeWrite = "lattice:write"
)

// ia5ExpectAccepted fatals unless the call produced the accepted
// attribution envelope of record.
func ia5ExpectAccepted(t *testing.T, attr *service.Attribution, ref *service.Refusal, err error, why string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: call failed: %v", why, err)
	}
	if ref != nil {
		t.Fatalf("%s: expected accepted execution, got refusal %+v", why, ref)
	}
	if attr == nil {
		t.Fatalf("%s: no attribution envelope returned", why)
	}
	if attr.Status != ia5AttributionAccepted {
		t.Fatalf("%s: expected attribution status %q, got %q", why, ia5AttributionAccepted, attr.Status)
	}
}

// ia5WaitPast sleeps (real clock, small increments) until the declared
// instant is safely past, mirroring the accepted F18-3 expiry posture.
func ia5WaitPast(t *testing.T, at time.Time) {
	t.Helper()
	for time.Now().UTC().Before(at.Add(50 * time.Millisecond)) {
		time.Sleep(5 * time.Millisecond)
	}
}

// ia5SameScopes asserts exact scope-set equality (order-insensitive).
func ia5SameScopes(t *testing.T, got, want []string, why string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: expected scopes %v, got %v", why, want, got)
	}
	counts := map[string]int{}
	for _, s := range want {
		counts[s]++
	}
	for _, s := range got {
		counts[s]--
		if counts[s] < 0 {
			t.Fatalf("%s: unexpected scope %q in %v", why, s, got)
		}
	}
}

// TestIA501ValidServiceCredentialAuthenticatesCorrectPrincipal — IA5-01:
// a valid service credential authenticates the correct service principal
// as-service, with the full attributed envelope and the delegation fields
// explicitly not applicable (empty, not absent).
func TestIA501ValidServiceCredentialAuthenticatesCorrectPrincipal(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	h.mkPrincipal(f, "ia5-owner-01", identity.KindUser, "")
	c, secret := h.mkService(f, "ia5-svc-01", "ia5-owner-01", []string{ia5ScopeRead, ia5ScopeWrite})
	h.grants["ia5-svc-01"] = []string{ia5ScopeRead, ia5ScopeWrite}

	attr, ref, err := callService(t, f, secret, service.ModeAsService, "")
	ia5ExpectAccepted(t, attr, ref, err, "IA5-01")

	if attr.ExecutionMode != string(service.ModeAsService) {
		t.Fatalf("IA5-01: expected execution mode %q, got %q", service.ModeAsService, attr.ExecutionMode)
	}
	if attr.CallingPrincipalID != "ia5-svc-01" {
		t.Fatalf("IA5-01: calling principal %q is not the service principal", attr.CallingPrincipalID)
	}
	if attr.CallingPrincipalKind != identity.KindService {
		t.Fatalf("IA5-01: calling principal kind %q is not %q", attr.CallingPrincipalKind, identity.KindService)
	}
	if attr.CredentialID != c.ID {
		t.Fatalf("IA5-01: credential id %q does not match the presented credential %q", attr.CredentialID, c.ID)
	}
	if attr.CredentialOwnerID != "ia5-svc-01" {
		t.Fatalf("IA5-01: credential owner %q is not the service principal", attr.CredentialOwnerID)
	}
	if attr.ActingPrincipalID != "ia5-svc-01" {
		t.Fatalf("IA5-01: acting principal %q is not the service principal", attr.ActingPrincipalID)
	}
	// Delegation fields are not applicable in as-service execution: they
	// are present-but-empty in the closed envelope, distinguishing
	// not-applicable from missing.
	if attr.DelegatingPrincipalID != "" || attr.DelegationID != "" {
		t.Fatalf("IA5-01: as-service attribution carries delegation fields (%q/%q)", attr.DelegatingPrincipalID, attr.DelegationID)
	}
	ia5SameScopes(t, attr.EffectiveScopes, []string{ia5ScopeRead, ia5ScopeWrite}, "IA5-01 effective scopes")
	ia5SameScopes(t, attr.GovernanceGrantsUsed, []string{ia5ScopeRead, ia5ScopeWrite}, "IA5-01 governance grants used")
}

// TestIA502UnknownCredentialRefused — IA5-02: a wrong or malformed secret
// is refused with the uniform unauthenticated envelope.
func TestIA502UnknownCredentialRefused(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	_, secret := h.mkService(f, "ia5-svc-02", "ia5-owner-02", []string{ia5ScopeRead})
	h.grants["ia5-svc-02"] = []string{ia5ScopeRead}
	_ = secret

	for _, bad := range []string{
		identity.SecretPrefix + "XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX", // well-formed but unknown
		"not-a-lattice-secret", // malformed
	} {
		attr, ref, err := callService(t, f, bad, service.ModeAsService, "")
		if err != nil {
			t.Fatalf("IA5-02 (%q): call failed: %v", bad, err)
		}
		if attr != nil {
			t.Fatalf("IA5-02 (%q): unknown credential must not attribute: %+v", bad, attr)
		}
		mustSvcRefusal(t, ref, http.StatusUnauthorized, "unauthenticated")
	}
}

// TestIA503ExpiredCredentialRefused — IA5-03: a credential whose expiry
// has passed is refused with the uniform unauthenticated envelope.
func TestIA503ExpiredCredentialRefused(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	h.mkPrincipal(f, "ia5-user-03", identity.KindUser, "")
	c, secret := h.mkCredential(f, "ia5-user-03", []string{ia5ScopeRead}, 300*time.Millisecond)
	ia5WaitPast(t, c.ExpiresAt)

	attr, ref, err := callService(t, f, secret, service.ModeAsService, "")
	if err != nil {
		t.Fatalf("IA5-03: call failed: %v", err)
	}
	if attr != nil {
		t.Fatalf("IA5-03: expired credential must not attribute: %+v", attr)
	}
	mustSvcRefusal(t, ref, http.StatusUnauthorized, "unauthenticated")
}

// TestIA504RevokedCredentialRefused — IA5-04: credential revocation takes
// effect on the next request (per-request resolution, no caching).
func TestIA504RevokedCredentialRefused(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	h.mkPrincipal(f, "ia5-owner-04", identity.KindUser, "")
	c, secret := h.mkService(f, "ia5-svc-04", "ia5-owner-04", []string{ia5ScopeRead})
	h.grants["ia5-svc-04"] = []string{ia5ScopeRead}

	attr, ref, err := callService(t, f, secret, service.ModeAsService, "")
	ia5ExpectAccepted(t, attr, ref, err, "IA5-04 pre-revocation")

	if err := f.is.RevokeCredential(c.ID, "ia5-owner-04", testNow()); err != nil {
		t.Fatalf("IA5-04: revoke credential: %v", err)
	}

	attr2, ref2, err2 := callService(t, f, secret, service.ModeAsService, "")
	if err2 != nil {
		t.Fatalf("IA5-04: post-revocation call failed: %v", err2)
	}
	if attr2 != nil {
		t.Fatalf("IA5-04: revoked credential must not attribute: %+v", attr2)
	}
	mustSvcRefusal(t, ref2, http.StatusUnauthorized, "unauthenticated")
}

// TestIA505SuspendedPrincipalRefused — IA5-05: suspending the principal
// fails authentication closed with the uniform unauthenticated envelope
// (SVC-06 posture of record).
func TestIA505SuspendedPrincipalRefused(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	h.mkPrincipal(f, "ia5-owner-05", identity.KindUser, "")
	_, secret := h.mkService(f, "ia5-svc-05", "ia5-owner-05", []string{ia5ScopeRead})
	h.grants["ia5-svc-05"] = []string{ia5ScopeRead}

	attr, ref, err := callService(t, f, secret, service.ModeAsService, "")
	ia5ExpectAccepted(t, attr, ref, err, "IA5-05 pre-suspension")

	if _, err := f.is.SetPrincipalStatus("ia5-svc-05", identity.StatusSuspended, "ia5-owner-05"); err != nil {
		t.Fatalf("IA5-05: suspend principal: %v", err)
	}

	attr2, ref2, err2 := callService(t, f, secret, service.ModeAsService, "")
	if err2 != nil {
		t.Fatalf("IA5-05: post-suspension call failed: %v", err2)
	}
	if attr2 != nil {
		t.Fatalf("IA5-05: suspended principal must not attribute: %+v", attr2)
	}
	mustSvcRefusal(t, ref2, http.StatusUnauthorized, "unauthenticated")
}

// TestIA506ValidDelegatedExecutionSucceeds — IA5-06: a user delegation to
// a service principal executes on-behalf-of-user with the full delegated
// attribution: the service principal calls, the user delegates, the
// delegation of record is named, and the effective scopes are the
// intersection of record.
func TestIA506ValidDelegatedExecutionSucceeds(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	_, _ = h.mkUser(f, "ia5-user-06", []string{ia5ScopeRead, ia5ScopeWrite})
	c, svcSecret := h.mkService(f, "ia5-svc-06", "ia5-user-06", []string{ia5ScopeRead, ia5ScopeWrite})
	h.mkDelegation(f, "ia5-del-06", "ia5-user-06", "ia5-svc-06", []string{ia5ScopeRead, ia5ScopeWrite}, 48*time.Hour)
	h.grants["ia5-user-06"] = []string{ia5ScopeRead, ia5ScopeWrite}

	attr, ref, err := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "ia5-del-06")
	ia5ExpectAccepted(t, attr, ref, err, "IA5-06")

	if attr.ExecutionMode != string(service.ModeOnBehalfOfUser) {
		t.Fatalf("IA5-06: expected execution mode %q, got %q", service.ModeOnBehalfOfUser, attr.ExecutionMode)
	}
	if attr.CallingPrincipalID != "ia5-svc-06" {
		t.Fatalf("IA5-06: calling principal %q is not the service principal", attr.CallingPrincipalID)
	}
	if attr.CallingPrincipalKind != identity.KindService {
		t.Fatalf("IA5-06: calling principal kind %q is not %q", attr.CallingPrincipalKind, identity.KindService)
	}
	if attr.ActingPrincipalID != "ia5-svc-06" {
		t.Fatalf("IA5-06: acting principal %q is not the acting service principal", attr.ActingPrincipalID)
	}
	if attr.DelegatingPrincipalID != "ia5-user-06" {
		t.Fatalf("IA5-06: delegating principal %q is not the delegating user", attr.DelegatingPrincipalID)
	}
	if attr.DelegationID != "ia5-del-06" {
		t.Fatalf("IA5-06: delegation id %q is not the declared delegation", attr.DelegationID)
	}
	if attr.CredentialID != c.ID {
		t.Fatalf("IA5-06: credential id %q does not match the presented credential %q", attr.CredentialID, c.ID)
	}
	ia5SameScopes(t, attr.EffectiveScopes, []string{ia5ScopeRead, ia5ScopeWrite}, "IA5-06 effective scopes")
	ia5SameScopes(t, attr.GovernanceGrantsUsed, []string{ia5ScopeRead, ia5ScopeWrite}, "IA5-06 governance grants used")
}

// TestIA507MissingDelegationRefused — IA5-07: on-behalf-of-user mode
// without a declared delegation identity is a bad request, never an
// anonymous as-user execution (DEX-02 posture of record).
func TestIA507MissingDelegationRefused(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	h.mkPrincipal(f, "ia5-user-07", identity.KindUser, "")
	_, svcSecret := h.mkService(f, "ia5-svc-07", "ia5-user-07", []string{ia5ScopeRead})
	h.grants["ia5-user-07"] = []string{ia5ScopeRead}

	attr, ref, err := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "")
	if err != nil {
		t.Fatalf("IA5-07: call failed: %v", err)
	}
	if attr != nil {
		t.Fatalf("IA5-07: delegated mode without a delegation identity must not attribute: %+v", attr)
	}
	mustSvcRefusal(t, ref, http.StatusBadRequest, "bad-request")
}

// TestIA508ExpiredDelegationRefused — IA5-08: a delegation whose expiry
// has passed blocks delegated execution while the credential itself is
// still valid (per-request chain resolution, DEX-03 posture of record).
func TestIA508ExpiredDelegationRefused(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	_, _ = h.mkUser(f, "ia5-user-08", []string{ia5ScopeRead})
	_, svcSecret := h.mkService(f, "ia5-svc-08", "ia5-user-08", []string{ia5ScopeRead})
	d := h.mkDelegation(f, "ia5-del-08", "ia5-user-08", "ia5-svc-08", []string{ia5ScopeRead}, 1500*time.Millisecond)
	h.grants["ia5-user-08"] = []string{ia5ScopeRead}

	attr, ref, err := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "ia5-del-08")
	ia5ExpectAccepted(t, attr, ref, err, "IA5-08 pre-expiry")
	ia5WaitPast(t, d.ExpiresAt)

	attr2, ref2, err2 := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "ia5-del-08")
	if err2 != nil {
		t.Fatalf("IA5-08: post-expiry call failed: %v", err2)
	}
	if attr2 != nil {
		t.Fatalf("IA5-08: expired delegation must not attribute: %+v", attr2)
	}
	mustSvcRefusal(t, ref2, http.StatusForbidden, "execution-refused")
}

// TestIA509RevokedDelegationRefused — IA5-09: delegation revocation blocks
// delegated execution on the next request (DEX-04 posture of record).
func TestIA509RevokedDelegationRefused(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	_, _ = h.mkUser(f, "ia5-user-09", []string{ia5ScopeRead})
	_, svcSecret := h.mkService(f, "ia5-svc-09", "ia5-user-09", []string{ia5ScopeRead})
	h.mkDelegation(f, "ia5-del-09", "ia5-user-09", "ia5-svc-09", []string{ia5ScopeRead}, 48*time.Hour)
	h.grants["ia5-user-09"] = []string{ia5ScopeRead}

	attr, ref, err := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "ia5-del-09")
	ia5ExpectAccepted(t, attr, ref, err, "IA5-09 pre-revocation")

	if err := f.ts.RevokeDelegation("ia5-del-09", "ia5-user-09", testNow()); err != nil {
		t.Fatalf("IA5-09: revoke delegation: %v", err)
	}

	attr2, ref2, err2 := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "ia5-del-09")
	if err2 != nil {
		t.Fatalf("IA5-09: post-revocation call failed: %v", err2)
	}
	if attr2 != nil {
		t.Fatalf("IA5-09: revoked delegation must not attribute: %+v", attr2)
	}
	mustSvcRefusal(t, ref2, http.StatusForbidden, "execution-refused")
}

// TestIA510BrokenDelegationChainRefused — IA5-10: a leaf delegation whose
// chain parent is revoked fails the chain closed: the delegated execution
// is refused even though the leaf itself is active and unexpired.
func TestIA510BrokenDelegationChainRefused(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	_, _ = h.mkUser(f, "ia5-user-10", []string{ia5ScopeRead})
	h.mkPrincipal(f, "ia5-mid-10", identity.KindService, "ia5-user-10")
	_, svcSecret := h.mkService(f, "ia5-svc-10", "ia5-user-10", []string{ia5ScopeRead})
	h.mkDelegation(f, "ia5-del-10-root", "ia5-user-10", "ia5-mid-10", []string{ia5ScopeRead}, 48*time.Hour)
	now := testNow()
	if _, err := f.ts.IssueDelegation(f.is, trustfabric.DelegationOptions{
		ID:            "ia5-del-10-child",
		DelegatorID:   "ia5-mid-10",
		ActingID:      "ia5-svc-10",
		Capabilities:  []string{ia5ScopeRead},
		ChainParentID: "ia5-del-10-root",
		IssuedBy:      "ia5-mid-10",
		IssuedAt:      now,
		ExpiresAt:     now.Add(48 * time.Hour),
	}); err != nil {
		t.Fatalf("IA5-10: issue child delegation: %v", err)
	}
	h.grants["ia5-user-10"] = []string{ia5ScopeRead}

	attr, ref, err := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "ia5-del-10-child")
	ia5ExpectAccepted(t, attr, ref, err, "IA5-10 pre-revocation")
	if attr.DelegatingPrincipalID != "ia5-user-10" {
		t.Fatalf("IA5-10: chain root delegator %q is not the original user", attr.DelegatingPrincipalID)
	}

	if err := f.ts.RevokeDelegation("ia5-del-10-root", "ia5-user-10", testNow()); err != nil {
		t.Fatalf("IA5-10: revoke chain parent: %v", err)
	}

	attr2, ref2, err2 := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "ia5-del-10-child")
	if err2 != nil {
		t.Fatalf("IA5-10: post-revocation call failed: %v", err2)
	}
	if attr2 != nil {
		t.Fatalf("IA5-10: broken delegation chain must not attribute: %+v", attr2)
	}
	mustSvcRefusal(t, ref2, http.StatusForbidden, "execution-refused")
}

// TestIA511EffectiveAuthorityIntersectionEnforced — IA5-11: the effective
// authority of delegated execution is exactly the intersection of the
// delegator's governance grants, the delegation capabilities and the
// credential scopes; a credential carrying scopes outside the grants can
// never widen the result beyond that intersection.
func TestIA511EffectiveAuthorityIntersectionEnforced(t *testing.T) {
	const (
		scAlpha = "lattice:alpha"
		scBeta  = "lattice:beta"
		scGamma = "lattice:gamma"
		scZeta  = "lattice:zeta" // carried by the escalation credential only
	)
	h := newHarness(t)
	f := h.newService(nil)

	// Three deliberately different sets: grants {alpha,beta,gamma},
	// capabilities {beta,gamma}, credential {alpha,beta}.
	_, _ = h.mkUser(f, "ia5-user-11", []string{scAlpha, scBeta})
	_, baseSecret := h.mkService(f, "ia5-svc-11", "ia5-user-11", []string{scAlpha, scBeta})
	h.mkDelegation(f, "ia5-del-11", "ia5-user-11", "ia5-svc-11", []string{scBeta, scGamma}, 48*time.Hour)
	h.grants["ia5-user-11"] = []string{scAlpha, scBeta, scGamma}

	attr, ref, err := callService(t, f, baseSecret, service.ModeOnBehalfOfUser, "ia5-del-11")
	ia5ExpectAccepted(t, attr, ref, err, "IA5-11 base intersection")
	ia5SameScopes(t, attr.EffectiveScopes, []string{scBeta}, "IA5-11 effective scopes")
	ia5SameScopes(t, attr.GovernanceGrantsUsed, []string{scAlpha, scBeta, scGamma}, "IA5-11 governance grants used")

	// Escalation attempt: a wider credential carrying a scope outside the
	// delegator's grants never widens the effective authority past the
	// intersection.
	cWide, wideSecret := h.mkCredential(f, "ia5-svc-11", []string{scAlpha, scBeta, scZeta}, 48*time.Hour)
	_ = cWide
	attr2, ref2, err2 := callService(t, f, wideSecret, service.ModeOnBehalfOfUser, "ia5-del-11")
	ia5ExpectAccepted(t, attr2, ref2, err2, "IA5-11 escalation attempt")
	ia5SameScopes(t, attr2.EffectiveScopes, []string{scBeta}, "IA5-11 escalation effective scopes")
}

// TestIA512GovernanceRefusalOverridesAuthenticationAndTrust — IA5-12
// (WS-B-3 precedence): with valid credentials and a valid delegation, a
// governance refusal (no grants at all) overrides authentication and
// trust: every execution is execution-refused, in both modes.
func TestIA512GovernanceRefusalOverridesAuthenticationAndTrust(t *testing.T) {
	h := newHarness(t)
	f := h.newService(nil)

	_, _ = h.mkUser(f, "ia5-user-12", []string{ia5ScopeRead})
	_, svcSecret := h.mkService(f, "ia5-svc-12", "ia5-user-12", []string{ia5ScopeRead})
	h.mkDelegation(f, "ia5-del-12", "ia5-user-12", "ia5-svc-12", []string{ia5ScopeRead}, 48*time.Hour)
	h.grants["ia5-user-12"] = []string{ia5ScopeRead}
	h.grants["ia5-svc-12"] = []string{ia5ScopeRead}

	attr, ref, err := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "ia5-del-12")
	ia5ExpectAccepted(t, attr, ref, err, "IA5-12 pre-narrowing")

	// Governance refuses: narrow the delegator's grants to nothing.
	h.grants["ia5-user-12"] = nil

	attr2, ref2, err2 := callService(t, f, svcSecret, service.ModeOnBehalfOfUser, "ia5-del-12")
	if err2 != nil {
		t.Fatalf("IA5-12: post-narrowing delegated call failed: %v", err2)
	}
	if attr2 != nil {
		t.Fatalf("IA5-12: governance refusal must not attribute: %+v", attr2)
	}
	mustSvcRefusal(t, ref2, http.StatusForbidden, "execution-refused")

	// The same precedence holds for as-service execution: narrowing the
	// calling principal's grants refuses a valid credential too.
	h.grants["ia5-svc-12"] = nil
	attr3, ref3, err3 := callService(t, f, svcSecret, service.ModeAsService, "")
	if err3 != nil {
		t.Fatalf("IA5-12: post-narrowing as-service call failed: %v", err3)
	}
	if attr3 != nil {
		t.Fatalf("IA5-12: governance refusal (as-service) must not attribute: %+v", attr3)
	}
	mustSvcRefusal(t, ref3, http.StatusForbidden, "execution-refused")
}
