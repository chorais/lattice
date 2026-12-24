package service

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/trustfabric"
)

// SEC3-01..08: security-negative boundary behaviour. No request shape,
// header, path, query, body or setup failure may escalate privilege,
// bypass authentication or echo credential material at the edge.

// doRequest issues an arbitrary request against the fixture endpoint.
func doRequest(t *testing.T, method, endpoint string, headers map[string]string, body []byte) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, endpoint, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	return resp.StatusCode, raw
}

// TestSEC301AnonymousExecutionNeverAdmitted — SEC3-01: a request without
// the credential channel is refused even when governance would grant
// authority; no anonymous privileged execution exists.
func TestSEC301AnonymousExecutionNeverAdmitted(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	_, secret := mkUser(t, f, "user-sec301", []string{testScope})
	_ = secret

	code, body := get(t, f.endpoint, nil)
	if code != http.StatusUnauthorized || string(body) != uniform401 {
		t.Fatalf("anonymous request: status %d body %s", code, body)
	}
	// A credential smuggled on a non-credential header authenticates
	// nothing: the Lattice-Credential channel is the only credential
	// channel, and the request still folds into the uniform refusal.
	code, body = doRequest(t, http.MethodGet, f.endpoint, map[string]string{
		"Authorization":          "Bearer anything",
		"Lattice-Execution-Mode": "as-service"}, nil)
	if code != http.StatusUnauthorized || string(body) != uniform401 {
		t.Fatalf("smuggled credential channel: status %d body %s", code, body)
	}
}

// TestSEC302TestOnlyBypassInactiveInProduction — SEC3-02: profile
// integration is a test-only posture; production construction refuses it,
// and the production environment otherwise constructs normally.
func TestSEC302TestOnlyBypassInactiveInProduction(t *testing.T) {
	base := t.TempDir()
	is, err := identity.OpenIdentityStore(filepath.Join(base, "identity"))
	if err != nil {
		t.Fatalf("open identity store: %v", err)
	}
	ts, err := trustfabric.OpenTrustStore(filepath.Join(base, "trust"))
	if err != nil {
		t.Fatalf("open trust store: %v", err)
	}
	auditRoot := filepath.Join(base, "audit")

	_, err = New(Config{
		Environment:        EnvProduction,
		BindAddress:        "127.0.0.1:0",
		IdentityStore:      is,
		TrustStore:         ts,
		AuditRoot:          auditRoot,
		ProfileIntegration: true,
	})
	if err == nil {
		t.Fatalf("profile integration accepted in production mode")
	}
	if !strings.Contains(err.Error(), "ProfileIntegration") {
		t.Fatalf("production refusal does not name the profile-integration surface: %v", err)
	}

	svc, err := New(Config{
		Environment:   EnvProduction,
		BindAddress:   "127.0.0.1:0",
		IdentityStore: is,
		TrustStore:    ts,
		AuditRoot:     auditRoot,
	})
	if err != nil {
		t.Fatalf("production construction without profile integration refused: %v", err)
	}
	if svc == nil || svc.Handler() == nil {
		t.Fatalf("production service constructed without a handler")
	}
}

// TestSEC303CrossPrincipalCredentialConfusionRefused — SEC3-03: a service
// credential cannot ride a delegation issued to a different principal
// (SEC2-05 projection at the boundary).
func TestSEC303CrossPrincipalCredentialConfusionRefused(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-sec303", []string{testScope})
	_, otherSecret := mkService(t, f, "svc-other-sec303", "user-sec303", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-delegatee-sec303", "user-sec303", []string{testScope})
	mkDelegation(t, f, "del-sec303", "user-sec303", "svc-delegatee-sec303", []string{testScope}, time.Hour)

	// The delegatee credential itself succeeds, proving the refusal is the
	// principal mismatch and not a broken delegation.
	if code, body := dexRequest(t, f, svcSecret, "del-sec303"); code != http.StatusOK {
		t.Fatalf("delegatee credential refused (fixture broken): status %d body %s", code, body)
	}
	// svc-other-sec303's credential is valid and active but the delegation
	// acts as svc-delegatee-sec303; the mismatch must refuse closed.
	code, body := dexRequest(t, f, otherSecret, "del-sec303")
	if code != http.StatusForbidden || string(body) != `{"status":"refused","disposition":"execution-refused"}` {
		t.Fatalf("cross-principal delegation ride: status %d body %s", code, body)
	}
}

// TestSEC304PrivilegeEscalationViaAdmissionRefused — SEC3-04: undeclared
// execution modes and delegation identifiers confer nothing; every such
// request is refused without privilege movement.
func TestSEC304PrivilegeEscalationViaAdmissionRefused(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-sec304", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-sec304", "user-sec304", []string{testScope})

	// An undeclared mode is a bad request, never a privileged mode.
	for _, mode := range []string{"as-root", "admin", "AS-SERVICE", "service", "sudo"} {
		code, body := get(t, f.endpoint, map[string]string{
			"Lattice-Credential":     svcSecret,
			"Lattice-Execution-Mode": mode})
		if code != http.StatusBadRequest || string(body) != `{"status":"refused","disposition":"bad-request"}` {
			t.Fatalf("mode %q: status %d body %s", mode, code, body)
		}
	}
	// A delegation identifier naming no recorded delegation fails closed.
	code, body := dexRequest(t, f, svcSecret, "del-never-issued")
	if code != http.StatusForbidden || string(body) != `{"status":"refused","disposition":"execution-refused"}` {
		t.Fatalf("unknown delegation: status %d body %s", code, body)
	}
}

// TestSEC305TraversalToProtectedOperationsRefused — SEC3-05: the closed
// endpoint set admits exactly GET /v1/attribution; traversal, encoded and
// variant paths all fail closed as unknown-endpoint.
func TestSEC305TraversalToProtectedOperationsRefused(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	_, secret := mkUser(t, f, "user-sec305", []string{testScope})

	for _, p := range []struct{ path, raw string }{
		{"/v1/../identities", "/v1/%2e%2e/identities"},
		{"/v1/attribution/", ""},
		{"/v1/identities", ""},
		{"/v1/attribution/./extra", ""},
	} {
		req, err := http.NewRequest(http.MethodGet, f.endpoint, nil)
		if err != nil {
			t.Fatalf("new request: %v", err)
		}
		req.Header.Set("Lattice-Credential", secret)
		req.URL.Path = p.path
		if p.raw != "" {
			req.URL.RawPath = p.raw
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("request %s: %v", p.path, err)
		}
		raw, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			t.Fatalf("read response: %v", err)
		}
		if resp.StatusCode != http.StatusNotFound ||
			string(raw) != `{"status":"refused","disposition":"unknown-endpoint"}` {
			t.Fatalf("traversal path %s: status %d body %s", p.path, resp.StatusCode, raw)
		}
	}
}

// TestSEC306FailedSetupCannotFallBackToPrivilegedExecution — SEC3-06:
// undeclared boundaries refuse construction fail closed, and an
// empty governance evaluation admits nothing.
func TestSEC306FailedSetupCannotFallBackToPrivilegedExecution(t *testing.T) {
	base := t.TempDir()
	is, err := identity.OpenIdentityStore(filepath.Join(base, "identity"))
	if err != nil {
		t.Fatalf("open identity store: %v", err)
	}
	ts, err := trustfabric.OpenTrustStore(filepath.Join(base, "trust"))
	if err != nil {
		t.Fatalf("open trust store: %v", err)
	}
	auditRoot := filepath.Join(base, "audit")

	for name, cfg := range map[string]Config{
		"nil identity store": {Environment: EnvTest, BindAddress: "127.0.0.1:0",
			TrustStore: ts, AuditRoot: auditRoot},
		"nil trust store": {Environment: EnvTest, BindAddress: "127.0.0.1:0",
			IdentityStore: is, AuditRoot: auditRoot},
		"empty audit root": {Environment: EnvTest, BindAddress: "127.0.0.1:0",
			IdentityStore: is, TrustStore: ts, AuditRoot: " "},
	} {
		if _, err := New(cfg); err == nil {
			t.Fatalf("%s: construction admitted without its boundary of record", name)
		}
	}

	// An explicitly empty governance evaluation is fail closed too.
	f := newFixture(t, func(string) []string { return nil })
	_, secret := mkUser(t, f, "user-sec306", []string{testScope})
	code, body := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code != http.StatusForbidden || string(body) != `{"status":"refused","disposition":"execution-refused"}` {
		t.Fatalf("empty governance evaluation: status %d body %s", code, body)
	}
}

// TestSEC307SecretBearingRequestRejectedAndNeverEchoed — SEC3-07: the
// credential header is the only credential channel; secret-bearing query
// strings and bodies are bad requests whose responses never echo the
// secret.
func TestSEC307SecretBearingRequestRejectedAndNeverEchoed(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	_, secret := mkUser(t, f, "user-sec307", []string{testScope})

	// Query channel: refused before identity evaluation, never echoed.
	u, err := url.Parse(f.endpoint)
	if err != nil {
		t.Fatalf("parse endpoint: %v", err)
	}
	u.RawQuery = "credential=" + url.QueryEscape(secret)
	code, body := get(t, u.String(), map[string]string{"Lattice-Credential": secret})
	if code != http.StatusBadRequest || string(body) != `{"status":"refused","disposition":"bad-request"}` {
		t.Fatalf("query-channel credential: status %d body %s", code, body)
	}
	if strings.Contains(string(body), secret) {
		t.Fatalf("query refusal echoes credential material: %s", body)
	}

	// Body channel: refused, never echoed.
	code, body = doRequest(t, http.MethodGet, f.endpoint,
		map[string]string{"Lattice-Credential": secret}, []byte(`{"secret":"`+secret+`"}`))
	if code != http.StatusBadRequest || string(body) != `{"status":"refused","disposition":"bad-request"}` {
		t.Fatalf("body-bearing request: status %d body %s", code, body)
	}
	if strings.Contains(string(body), secret) {
		t.Fatalf("body refusal echoes credential material: %s", body)
	}
}

// TestSEC308MissingTrustDataFailsClosed — SEC3-08: a delegation that is
// absent, unknown or malformed on disk fails closed as execution-refused;
// no missing trust data degrades into privileged execution (DEL-08).
func TestSEC308MissingTrustDataFailsClosed(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkUser(t, f, "user-sec308", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-sec308", "user-sec308", []string{testScope})
	mkDelegation(t, f, "del-sec308", "user-sec308", "svc-sec308", []string{testScope}, time.Hour)

	// A malformed delegation record on disk is refused, not skipped.
	bad := filepath.Join(f.trustDir, "delegations", "del-corrupt.json")
	if err := os.WriteFile(bad, []byte("{not json"), 0o600); err != nil {
		t.Fatalf("write malformed record: %v", err)
	}
	code, body := dexRequest(t, f, svcSecret, "del-corrupt")
	if code != http.StatusForbidden || string(body) != `{"status":"refused","disposition":"execution-refused"}` {
		t.Fatalf("malformed delegation record: status %d body %s", code, body)
	}
}
