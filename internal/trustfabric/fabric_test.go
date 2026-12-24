package trustfabric

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
)

// ECOS-F:18 F18-2 delegation and Trust Fabric — 48-case mandatory test
// matrix (AUTHORITY-ECOS-F-18-F18-2-TEST-MATRIX-01). Test functions are
// named for the matrix cases they disposition: DEL-01..08, CHAIN-01..08,
// EXEC-01..08, TRUST-01..08, SEC2-01..08. REG2-01..08 are dispositioned by
// the repository regression runs recorded in F18-2-D6.

var matrixNow = time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)

func newStores(t *testing.T) (*identity.IdentityStore, *TrustStore) {
	t.Helper()
	base := t.TempDir()
	idRoot := filepath.Join(base, "identity")
	trRoot := filepath.Join(base, "trustfabric")
	knRoot := filepath.Join(base, "knowledge")
	if err := identity.EnforceStorageSeparation(idRoot, knRoot); err != nil {
		t.Fatalf("identity/knowledge separation: %v", err)
	}
	if err := EnforceTrustStorageSeparation(trRoot, idRoot, knRoot); err != nil {
		t.Fatalf("trust/identity/knowledge separation: %v", err)
	}
	is, err := identity.OpenIdentityStore(idRoot)
	if err != nil {
		t.Fatalf("open identity store: %v", err)
	}
	ts, err := OpenTrustStore(trRoot)
	if err != nil {
		t.Fatalf("open trust store: %v", err)
	}
	return is, ts
}

func mkUser(t *testing.T, is *identity.IdentityStore, id string) {
	t.Helper()
	if _, err := is.CreatePrincipal(identity.Principal{ID: id, Kind: identity.KindUser}); err != nil {
		t.Fatalf("create user %s: %v", id, err)
	}
}

func mkService(t *testing.T, is *identity.IdentityStore, id, owner string) {
	t.Helper()
	if _, err := is.CreatePrincipal(identity.Principal{ID: id, Kind: identity.KindService,
		OwnerID: owner, Purpose: "bounded F18-2 test service"}); err != nil {
		t.Fatalf("create service %s: %v", id, err)
	}
}

func mkCredential(t *testing.T, is *identity.IdentityStore, principalID string, scopes []string) (identity.CredentialRecord, string) {
	t.Helper()
	rec, secret, err := is.CreateCredential(identity.CredentialOptions{
		PrincipalID: principalID,
		Scopes:      scopes,
		ExpiresAt:   matrixNow.Add(3 * time.Hour),
		Now:         matrixNow,
	})
	if err != nil {
		t.Fatalf("create credential for %s: %v", principalID, err)
	}
	return rec, secret
}

func mkDelegation(t *testing.T, ts *TrustStore, is *identity.IdentityStore, opts DelegationOptions) DelegationRecord {
	t.Helper()
	if opts.IssuedBy == "" {
		opts.IssuedBy = "issuer-of-record"
	}
	if opts.IssuedAt.IsZero() {
		opts.IssuedAt = matrixNow
	}
	if opts.ExpiresAt.IsZero() {
		opts.ExpiresAt = matrixNow.Add(2 * time.Hour)
	}
	d, err := ts.IssueDelegation(is, opts)
	if err != nil {
		t.Fatalf("issue delegation %s: %v", opts.ID, err)
	}
	return d
}

func readAudit(t *testing.T, ts *TrustStore) []TrustAuditEvent {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(ts.Root(), dirAudit, auditFile))
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatalf("read audit stream: %v", err)
	}
	var events []TrustAuditEvent
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line == "" {
			continue
		}
		var ev TrustAuditEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("audit line is not a TrustAuditEvent: %v", err)
		}
		events = append(events, ev)
	}
	return events
}

// craftDelegationRecord writes a delegation record directly onto disk,
// bypassing the issuance API. Used only where the matrix requires probing
// pre-existing malformed or cyclic state that the issuance contract makes
// impossible to create (CHAIN-03, CHAIN-08, DEL-08).
func craftDelegationRecord(t *testing.T, ts *TrustStore, rec DelegationRecord) {
	t.Helper()
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		t.Fatalf("marshal crafted record: %v", err)
	}
	if err := os.MkdirAll(ts.delegationsDir(), 0o700); err != nil {
		t.Fatalf("craft record directory: %v", err)
	}
	if err := os.WriteFile(ts.delegationPath(rec.ID), raw, 0o600); err != nil {
		t.Fatalf("write crafted record: %v", err)
	}
}

// writeFile corrupts or replaces a stored record with arbitrary bytes on
// disk. Used only where the matrix requires probing malformed stored state
// that the write APIs refuse to produce (DEL-08).
func writeFile(t *testing.T, path string, raw []byte) {
	t.Helper()
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatalf("write file %s: %v", path, err)
	}
}

func mustIssueRefusal(t *testing.T, ts *TrustStore, is *identity.IdentityStore, opts DelegationOptions, context string) {
	t.Helper()
	_, err := ts.IssueDelegation(is, opts)
	mustET1Refusal(t, err, context)
}

func mustET1Refusal(t *testing.T, err error, context string) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected a fail-closed refusal, got success", context)
	}
	if !store.IsET1(err) {
		t.Fatalf("%s: expected a typed ET-1 refusal, got %v", context, err)
	}
}

func mustAccept(t *testing.T, err error, context string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: expected acceptance, got %v", context, err)
	}
}
