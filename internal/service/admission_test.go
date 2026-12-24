package service

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
)

// get performs one request against the running fixture and returns the
// status code and body bytes.
func get(t *testing.T, endpoint string, headers map[string]string) (int, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp.StatusCode, body
}

// uniform401 is the one closed unauthenticated envelope of record.
const uniform401 = `{"status":"refused","disposition":"unauthenticated"}`

// TestADM01UndeclaredListenerFailsClosed — ADM-01: an undeclared
// endpoint/bind address fails closed with a typed refusal naming the
// undeclared listener surface (R-1 posture).
func TestADM01UndeclaredListenerFailsClosed(t *testing.T) {
	_, err := New(Config{Environment: EnvTest})
	if err == nil {
		t.Fatal("undeclared listener admitted: admission must fail closed")
	}
	if !strings.Contains(err.Error(), "listener") {
		t.Fatalf("refusal does not name the undeclared listener surface: %v", err)
	}
}

// TestADM01bNonLoopbackListenerRefused — ADM-01 companion (AC-03, R-1): a
// non-loopback bind address is refused at admission.
func TestADM01bNonLoopbackListenerRefused(t *testing.T) {
	for _, addr := range []string{"0.0.0.0:8080", "192.168.1.10:8080", ":8080", "example.com:8080"} {
		_, err := New(Config{Environment: EnvTest, BindAddress: addr})
		if err == nil {
			t.Fatalf("non-loopback bind %q admitted", addr)
		}
		if !strings.Contains(err.Error(), "loopback") {
			t.Fatalf("refusal for %q does not state the loopback posture: %v", addr, err)
		}
	}
}

// TestADM02ExplicitDeclaredBindingHonoured — ADM-02: an explicitly
// declared loopback binding is honoured and serves real requests.
func TestADM02ExplicitDeclaredBindingHonoured(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	_, secret := mkUser(t, f, "user-adm02", []string{testScope})
	code, body := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code != http.StatusOK {
		t.Fatalf("declared binding not honoured: status %d body %s", code, body)
	}
	if !bytes.Contains(body, []byte(`"status":"accepted"`)) {
		t.Fatalf("accepted envelope missing: %s", body)
	}
}

// TestADM03UnauthenticatedRequestRefusedTyped — ADM-03: an unauthenticated
// request receives the controlled typed refusal disposition.
func TestADM03UnauthenticatedRequestRefusedTyped(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	code, body := get(t, f.endpoint, nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated request not refused: status %d", code)
	}
	if string(body) != uniform401 {
		t.Fatalf("refusal envelope not the typed closed disposition: %s", body)
	}
}

// TestADM04EdgeRefusalExcludesInternalReason — ADM-04: the 401 envelope is
// byte-identical for every unauthenticated cause — missing header,
// unknown credential, expired credential, revoked credential, suspended
// principal — and no internal failure reason is disclosed at the edge.
func TestADM04EdgeRefusalExcludesInternalReason(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })

	wrongPrefixSecret := identity.SecretPrefix + "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB"

	revokedC, revokedSecret := mkUser(t, f, "user-adm04-revoked", []string{testScope})
	if err := f.is.RevokeCredential(revokedC.ID, "user-adm04-revoked", time.Now().UTC()); err != nil {
		t.Fatalf("revoke credential: %v", err)
	}

	suspendedC, suspendedSecret := mkUser(t, f, "user-adm04-suspended", []string{testScope})
	_ = suspendedC
	if _, err := f.is.SetPrincipalStatus("user-adm04-suspended", identity.StatusSuspended, "user-adm04-suspended"); err != nil {
		t.Fatalf("suspend principal: %v", err)
	}
	_ = suspendedC

	_, missingBody := get(t, f.endpoint, nil)
	_, unknownBody := get(t, f.endpoint, map[string]string{"Lattice-Credential": wrongPrefixSecret})
	_, revokedBody := get(t, f.endpoint, map[string]string{"Lattice-Credential": revokedSecret})
	_, suspendedBody := get(t, f.endpoint, map[string]string{"Lattice-Credential": suspendedSecret})

	if string(missingBody) != uniform401 || string(unknownBody) != uniform401 ||
		string(revokedBody) != uniform401 || string(suspendedBody) != uniform401 {
		t.Fatalf("401 envelopes are not byte-identical across causes:\nmissing:  %s\nunknown:  %s\nrevoked:  %s\nsuspended: %s",
			missingBody, unknownBody, revokedBody, suspendedBody)
	}
}

// TestADM04bExpiredCredentialUniformRefusal — ADM-04 companion (SVC-04):
// an expired credential receives the same uniform 401 envelope.
func TestADM04bExpiredCredentialUniformRefusal(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	// Mint directly with the shortest positive lifetime allowed and wait
	// just past it against the real clock.
	mkPrincipal(t, f, "user-adm04b", identity.KindUser, "")
	c, secret := mkCredential(t, f, "user-adm04b", []string{testScope}, time.Millisecond)
	deadline := c.ExpiresAt.Add(50 * time.Millisecond)
	for time.Now().UTC().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	code, body := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code != http.StatusUnauthorized || string(body) != uniform401 {
		t.Fatalf("expired credential: status %d body %s", code, body)
	}
}

// TestADM05AdmissionPrecedesDispatch — ADM-05: identity evaluation
// precedes capability dispatch; unauthenticated requests to ANY path
// (including unknown endpoints) never advance the dispatch counter.
func TestADM05AdmissionPrecedesDispatch(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	_, secret := mkUser(t, f, "user-adm05", []string{testScope})

	before := f.svc.DispatchCount()
	for _, path := range []string{f.endpoint, strings.TrimSuffix(f.endpoint, PathAttribution) + "/admin",
		strings.TrimSuffix(f.endpoint, PathAttribution) + "/v1/attribution/../admin"} {
		code, _ := get(t, path, nil)
		if code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated request to %s: status %d, want 401", path, code)
		}
	}
	if got := f.svc.DispatchCount(); got != before {
		t.Fatalf("dispatch counter advanced on unauthenticated requests: %d -> %d", before, got)
	}

	code, _ := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code != http.StatusOK {
		t.Fatalf("authenticated request refused: status %d", code)
	}
	if got := f.svc.DispatchCount(); got != before+1 {
		t.Fatalf("dispatch counter did not advance on the authenticated dispatch: %d -> %d", before, got)
	}
}

// TestADM06NoDefaultNetworkBinding — ADM-06: the zero-value configuration
// admits nothing; there is no default network binding.
func TestADM06NoDefaultNetworkBinding(t *testing.T) {
	svc, err := New(Config{})
	if err == nil {
		t.Fatal("zero-value configuration admitted a service")
	}
	if svc != nil {
		t.Fatal("zero-value configuration returned a service")
	}
	if !strings.Contains(err.Error(), "undeclared") {
		t.Fatalf("zero-value refusal does not name the undeclared surface: %v", err)
	}
}
