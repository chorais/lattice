package service

import (
	"net/http"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
)

// SVC-01..06: service-principal authentication projects the F18-1
// contracts across the boundary unchanged; every failure cause folds into
// the one uniform unauthenticated envelope (AC-04, AC-05, AC-06).

// TestSVC01ValidServiceCredentialAuthenticatesPrincipal — SVC-01.
func TestSVC01ValidServiceCredentialAuthenticatesPrincipal(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	_, ownerSecret := mkUser(t, f, "user-svc01", []string{testScope})
	_, svcSecret := mkService(t, f, "svc-svc01", "user-svc01", []string{testScope})
	_ = ownerSecret

	code, body := get(t, f.endpoint, map[string]string{"Lattice-Credential": svcSecret})
	if code != http.StatusOK {
		t.Fatalf("valid service credential refused: status %d body %s", code, body)
	}
	if !contains(body, `"calling_principal_id":"svc-svc01"`) ||
		!contains(body, `"calling_principal_kind":"service"`) ||
		!contains(body, `"execution_mode":"as-service"`) {
		t.Fatalf("attribution does not identify the service principal: %s", body)
	}
}

// TestSVC02UnknownPrincipalFailsClosed — SVC-02: a credential that
// verifies nothing is refused with the uniform envelope.
func TestSVC02UnknownPrincipalFailsClosed(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	code, body := get(t, f.endpoint, map[string]string{
		"Lattice-Credential": identity.SecretPrefix + "CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCC"})
	if code != http.StatusUnauthorized || string(body) != uniform401 {
		t.Fatalf("unknown credential: status %d body %s", code, body)
	}
}

// TestSVC03InvalidCredentialFailsClosed — SVC-03: a malformed secret is
// refused with the uniform envelope.
func TestSVC03InvalidCredentialFailsClosed(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	for _, bad := range []string{"", "not-a-lattice-secret", identity.SecretPrefix} {
		code, body := get(t, f.endpoint, map[string]string{"Lattice-Credential": bad})
		if code != http.StatusUnauthorized || string(body) != uniform401 {
			t.Fatalf("invalid credential %q: status %d body %s", bad, code, body)
		}
	}
	// An empty header is the missing-header cause (no credential channel).
	code, body := get(t, f.endpoint, map[string]string{"Lattice-Credential": ""})
	if code != http.StatusUnauthorized || string(body) != uniform401 {
		t.Fatalf("empty credential header: status %d body %s", code, body)
	}
}

// TestSVC04ExpiredCredentialFailsClosed — SVC-04.
func TestSVC04ExpiredCredentialFailsClosed(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	mkPrincipal(t, f, "user-svc04", identity.KindUser, "")
	c, secret := mkCredential(t, f, "user-svc04", []string{testScope}, time.Millisecond)
	for time.Now().UTC().Before(c.ExpiresAt.Add(50 * time.Millisecond)) {
		time.Sleep(5 * time.Millisecond)
	}
	code, body := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code != http.StatusUnauthorized || string(body) != uniform401 {
		t.Fatalf("expired credential: status %d body %s", code, body)
	}
}

// TestSVC05RevokedCredentialFailsClosed — SVC-05: revocation takes effect
// for subsequent requests (AC-09 projection at the authentication stage).
func TestSVC05RevokedCredentialFailsClosed(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	c, secret := mkUser(t, f, "user-svc05", []string{testScope})

	code, _ := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code != http.StatusOK {
		t.Fatalf("credential refused before revocation: status %d", code)
	}
	if err := f.is.RevokeCredential(c.ID, "user-svc05", time.Now().UTC()); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	code, body := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code != http.StatusUnauthorized || string(body) != uniform401 {
		t.Fatalf("revoked credential accepted: status %d body %s", code, body)
	}
}

// TestSVC06SuspendedPrincipalFailsClosed — SVC-06.
func TestSVC06SuspendedPrincipalFailsClosed(t *testing.T) {
	f := newFixture(t, func(string) []string { return []string{testScope} })
	_, secret := mkUser(t, f, "user-svc06", []string{testScope})

	code, _ := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code != http.StatusOK {
		t.Fatalf("principal refused before suspension: status %d", code)
	}
	if _, err := f.is.SetPrincipalStatus("user-svc06", identity.StatusSuspended, "user-svc06"); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	code, body := get(t, f.endpoint, map[string]string{"Lattice-Credential": secret})
	if code != http.StatusUnauthorized || string(body) != uniform401 {
		t.Fatalf("suspended principal accepted: status %d body %s", code, body)
	}
}
