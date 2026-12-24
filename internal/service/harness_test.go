package service

import (
	"bytes"
	"net"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/trustfabric"
)

// F18-3 P5-R secure service foundation — 46-case mandatory test matrix
// (AUTHORITY-ECOS-F-18-F18-3-TEST-MATRIX-01). Test functions are named
// for the matrix cases they disposition: ADM-01..06, SVC-01..06,
// DEX-01..06, EFF-01..04, ATTR-01..04, SEC3-01..08. INT-01..06 and the
// CLI/CI-2 discharges of TS-15 and CLI-T02 are dispositioned in
// cmd/lattice. REG3-01..06 are dispositioned by the repository regression
// runs recorded in F18-3-D6.
//
// Unlike the F18-2 suites, the service boundary uses the real process
// clock: revocation and expiry are exercised by mutating store state
// between requests, which is exactly the per-request resolution posture
// under test (AC-09). Credential expiries are therefore declared relative
// to the current time.

// testFixture is one running service foundation over real stores.
type testFixture struct {
	svc         *Service
	is          *identity.IdentityStore
	ts          *trustfabric.TrustStore
	endpoint    string // full attribution endpoint URL
	identityDir string
	trustDir    string
	auditDir    string
}

// newFixture starts a service on 127.0.0.1:0 over fresh identity, trust
// and audit roots, exercising the real HTTP listener (ADM-02 posture).
// grants is the per-test governance evaluation; nil means every execution
// is refused.
func newFixture(t *testing.T, grants func(principalID string) []string) *testFixture {
	t.Helper()
	base := t.TempDir()
	identityDir := filepath.Join(base, "identity")
	trustDir := filepath.Join(base, "trust")
	auditDir := filepath.Join(base, "audit")
	is, err := identity.OpenIdentityStore(identityDir)
	if err != nil {
		t.Fatalf("open identity store: %v", err)
	}
	ts, err := trustfabric.OpenTrustStore(trustDir)
	if err != nil {
		t.Fatalf("open trust store: %v", err)
	}
	svc, err := New(Config{
		Environment:      EnvTest,
		BindAddress:      "127.0.0.1:0",
		IdentityStore:    is,
		TrustStore:       ts,
		GovernanceGrants: grants,
		AuditRoot:        auditDir,
	})
	if err != nil {
		t.Fatalf("new service: %v", err)
	}
	ln, err := net.Listen("tcp", svc.BindAddress())
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := &http.Server{Handler: svc.Handler()}
	go srv.Serve(ln)
	t.Cleanup(func() { srv.Close() })
	f := &testFixture{
		svc:         svc,
		is:          is,
		ts:          ts,
		endpoint:    "http://" + ln.Addr().String() + PathAttribution,
		identityDir: identityDir,
		trustDir:    trustDir,
		auditDir:    auditDir,
	}
	return f
}

// mkPrincipal declares a principal of the given kind.
func mkPrincipal(t *testing.T, f *testFixture, id, kind, owner string) {
	t.Helper()
	p := identity.Principal{ID: id, Kind: kind, Status: identity.StatusActive}
	if kind == identity.KindService {
		p.OwnerID = owner
		p.Purpose = "F18-3 service-boundary test principal"
	}
	if _, err := f.is.CreatePrincipal(p); err != nil {
		t.Fatalf("create principal %s: %v", id, err)
	}
}

// mkCredential mints a credential and returns the reveal-once secret.
func mkCredential(t *testing.T, f *testFixture, principalID string, scopes []string, expiresIn time.Duration) (identity.CredentialRecord, string) {
	t.Helper()
	now := time.Now().UTC()
	c, secret, err := f.is.CreateCredential(identity.CredentialOptions{
		PrincipalID: principalID,
		Scopes:      scopes,
		ExpiresAt:   now.Add(expiresIn),
		Now:         now,
	})
	if err != nil {
		t.Fatalf("create credential for %s: %v", principalID, err)
	}
	return c, secret
}

// mkUser builds a user principal with a scoped credential. It returns the
// credential record (for its ID) and the reveal-once secret.
func mkUser(t *testing.T, f *testFixture, id string, scopes []string) (identity.CredentialRecord, string) {
	t.Helper()
	mkPrincipal(t, f, id, identity.KindUser, "")
	return mkCredential(t, f, id, scopes, time.Hour)
}

// mkService builds a service principal with an accountable owner and a
// scoped credential.
func mkService(t *testing.T, f *testFixture, id, ownerID string, scopes []string) (identity.CredentialRecord, string) {
	t.Helper()
	mkPrincipal(t, f, id, identity.KindService, ownerID)
	return mkCredential(t, f, id, scopes, time.Hour)
}

// mkDelegation issues a governed user-to-service delegation.
func mkDelegation(t *testing.T, f *testFixture, id, delegatorID, actingID string, capabilities []string, expiresIn time.Duration) trustfabric.DelegationRecord {
	t.Helper()
	now := time.Now().UTC()
	d, err := f.ts.IssueDelegation(f.is, trustfabric.DelegationOptions{
		ID:           id,
		DelegatorID:  delegatorID,
		ActingID:     actingID,
		Capabilities: capabilities,
		IssuedBy:     delegatorID,
		IssuedAt:     now,
		ExpiresAt:    now.Add(expiresIn),
	})
	if err != nil {
		t.Fatalf("issue delegation %s: %v", id, err)
	}
	return d
}

const testScope = "lattice:test"

// contains reports whether the response body carries the given marker.
func contains(body []byte, substr string) bool {
	return bytes.Contains(body, []byte(substr))
}
