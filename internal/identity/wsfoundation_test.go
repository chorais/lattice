package identity

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// ECOS-F:18 F18-1 identity, credential and service-account foundations —
// 28-case mandatory test matrix (AUTHORITY-ECOS-F-18-F18-1-ACCEPTANCE-
// CHECKLIST-01 §8). Each test is named for the matrix case it dispositions:
// ID-01..05, PW-01..05, KEY-01..06, SA-01..04, GOV-01..05. REG-01..02 are
// dispositioned by the repository regression runs recorded in F18-1-D6 and
// REG-03 lives with the transport configuration tests in cmd/lrv.

var matrixNow = time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)

func newTestStore(t *testing.T) *IdentityStore {
	t.Helper()
	s, err := OpenIdentityStore(filepath.Join(t.TempDir(), "identity"))
	if err != nil {
		t.Fatalf("open identity store: %v", err)
	}
	return s
}

func createUser(t *testing.T, s *IdentityStore, id string) Principal {
	t.Helper()
	p, err := s.CreatePrincipal(Principal{ID: id, Kind: KindUser})
	if err != nil {
		t.Fatalf("create user principal %s: %v", id, err)
	}
	return p
}

func createService(t *testing.T, s *IdentityStore, id, owner string) Principal {
	t.Helper()
	p, err := s.CreatePrincipal(Principal{ID: id, Kind: KindService, OwnerID: owner,
		Purpose: "bounded F18-1 test service"})
	if err != nil {
		t.Fatalf("create service principal %s: %v", id, err)
	}
	return p
}

func createCredential(t *testing.T, s *IdentityStore, principalID string, scopes []string) (CredentialRecord, string) {
	t.Helper()
	rec, secret, err := s.CreateCredential(CredentialOptions{
		PrincipalID: principalID,
		Scopes:      scopes,
		ExpiresAt:   matrixNow.Add(time.Hour),
		Now:         matrixNow,
	})
	if err != nil {
		t.Fatalf("create credential for %s: %v", principalID, err)
	}
	return rec, secret
}

func mustAuthenticate(t *testing.T, s *IdentityStore, secret string) AuthContext {
	t.Helper()
	ctx, err := s.Authenticate(secret, ModeAsService, matrixNow)
	if err != nil {
		t.Fatalf("authenticate: %v", err)
	}
	return ctx
}

func mustRefuseAuthentication(t *testing.T, s *IdentityStore, secret string, mode ExecutionMode) {
	t.Helper()
	_, err := s.Authenticate(secret, mode, matrixNow)
	if err == nil || !store.IsET1(err) {
		t.Fatalf("authentication must fail closed with a typed ET-1 refusal, got %v", err)
	}
	if !strings.Contains(err.Error(), "authentication refused") {
		t.Fatalf("refusal must carry the uniform fail-closed detail, got %q", err.Error())
	}
}

// --- Identity and storage ----------------------------------------------

// ID-01 · User principal creation and stable identity.
func TestID01UserPrincipalCreationAndStableIdentity(t *testing.T) {
	s := newTestStore(t)
	p := createUser(t, s, "principal-alice-01")
	if p.Status != StatusActive || p.Kind != KindUser {
		t.Fatalf("created principal drifted: %+v", p)
	}
	again, err := s.GetPrincipal("principal-alice-01")
	if err != nil || again.ID != "principal-alice-01" || again.Kind != KindUser {
		t.Fatalf("principal identity is not stable: %+v %v", again, err)
	}
	// Declared identity is never re-minted: duplicate creation refuses.
	if _, err := s.CreatePrincipal(Principal{ID: "principal-alice-01", Kind: KindUser}); err == nil || !store.IsET1(err) {
		t.Fatalf("duplicate principal creation must refuse fail closed, got %v", err)
	}
}

// ID-02 · Service principal creation and stable identity.
func TestID02ServicePrincipalCreationAndStableIdentity(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-owner-01")
	p := createService(t, s, "principal-svc-01", "principal-owner-01")
	if p.Kind != KindService || p.OwnerID != "principal-owner-01" {
		t.Fatalf("service principal drifted: %+v", p)
	}
	again, err := s.GetPrincipal("principal-svc-01")
	if err != nil || again.ID != "principal-svc-01" || again.Kind != KindService || again.OwnerID != "principal-owner-01" {
		t.Fatalf("service principal identity is not stable: %+v %v", again, err)
	}
	if _, err := s.CreatePrincipal(Principal{ID: "principal-svc-01", Kind: KindService,
		OwnerID: "principal-owner-01", Purpose: "again"}); err == nil || !store.IsET1(err) {
		t.Fatalf("duplicate service principal creation must refuse fail closed, got %v", err)
	}
}

// ID-03 · Identity and knowledge storage separation.
func TestID03IdentityAndKnowledgeStorageSeparation(t *testing.T) {
	base := t.TempDir()
	identityRoot := filepath.Join(base, "identity")
	knowledgeRoot := filepath.Join(base, "knowledge")
	if err := os.MkdirAll(knowledgeRoot, 0o700); err != nil {
		t.Fatalf("prepare knowledge root: %v", err)
	}
	if err := EnforceStorageSeparation(identityRoot, knowledgeRoot); err != nil {
		t.Fatalf("distinct roots must separate cleanly: %v", err)
	}
	for _, bad := range []struct{ id, kn string }{
		{knowledgeRoot, knowledgeRoot},                     // coincide
		{identityRoot, filepath.Dir(identityRoot)},         // knowledge nests identity
		{filepath.Join(identityRoot, "sub"), identityRoot}, // identity nests knowledge
	} {
		if err := EnforceStorageSeparation(bad.id, bad.kn); err == nil || !store.IsET1(err) {
			t.Fatalf("overlapping roots %s/%s must refuse fail closed, got %v", bad.id, bad.kn, err)
		}
	}
	s, err := OpenIdentityStore(identityRoot)
	if err != nil {
		t.Fatalf("open identity store: %v", err)
	}
	createUser(t, s, "principal-sep-01")
	_, secret := createCredential(t, s, "principal-sep-01", []string{"test:read"})
	// The knowledge root never contains identity or credential material.
	err = filepath.WalkDir(knowledgeRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if strings.Contains(string(raw), secret) || strings.Contains(string(raw), SecretDigest(secret)) {
			t.Errorf("knowledge storage file %s contains credential material", path)
		}
		if strings.Contains(string(raw), ClassCredentialVerifier) || strings.Contains(string(raw), ClassIdentityPrincipal) {
			t.Errorf("knowledge storage file %s contains identity record classes", path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk knowledge root: %v", err)
	}
	// Knowledge and governance classes never enter the identity store.
	for _, foreign := range []string{"FA-ENGRAM", "FA-UNDERSTANDING-EVENT", "FB-GOVERNANCE-ROLE-ASSIGNMENT", "FB-GOVERNANCE-AUTHORITY-BINDING"} {
		if err := refuseForeignClass(foreign); err == nil || !store.IsET1(err) {
			t.Fatalf("identity store must refuse foreign class %s, got %v", foreign, err)
		}
	}
	if !IsIdentityRecordClass(ClassCredentialVerifier) || !IsIdentityRecordClass(ClassIdentityPrincipal) {
		t.Fatal("identity class set of record drifted")
	}
}

// ID-04 · Authority assignments cannot be inferred from knowledge.
// The governance-evaluation half of this case (an existing identity
// principal holds no authority without an ACTIVE role assignment) is
// dispositioned by TestID04 in the external identity_test package, which
// links the identity store to operator.EvaluateAuthority without an import
// cycle. The identity-store half is dispositioned here: governance records
// cannot be smuggled into the identity store.
func TestID04GovernanceRecordsCannotEnterIdentityStore(t *testing.T) {
	for _, foreign := range []string{"FB-GOVERNANCE-ROLE-ASSIGNMENT", "FB-GOVERNANCE-AUTHORITY-BINDING", "FA-ENGRAM", "FA-UNDERSTANDING-EVENT"} {
		if err := refuseForeignClass(foreign); err == nil || !store.IsET1(err) {
			t.Fatalf("identity store must refuse foreign class %s, got %v", foreign, err)
		}
	}
}

// ID-05 · Deactivated principal cannot authenticate.
func TestID05DeactivatedPrincipalCannotAuthenticate(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-dead-01")
	_, secret := createCredential(t, s, "principal-dead-01", []string{"test:read"})
	if _, err := s.SetPrincipalStatus("principal-dead-01", StatusDeactivated, "principal-admin-01"); err != nil {
		t.Fatalf("deactivate principal: %v", err)
	}
	mustRefuseAuthentication(t, s, secret, ModeAsService)
	// Deactivation is terminal: identifiers are preserved, never reactivated.
	if _, err := s.SetPrincipalStatus("principal-dead-01", StatusActive, "principal-admin-01"); err == nil || !store.IsET1(err) {
		t.Fatalf("deactivation must be terminal, got %v", err)
	}
	if _, err := s.GetPrincipal("principal-dead-01"); err != nil {
		t.Fatalf("deactivated principal identifier must remain resolvable for provenance: %v", err)
	}
}

// --- Password security ---------------------------------------------------

// PW-01 · Identical passwords produce different salted hashes.
func TestPW01IdenticalPasswordsProduceDifferentSaltedHashes(t *testing.T) {
	low := PasswordParams{MemoryKiB: 8 * 1024, TimeCost: 1, Parallelism: 1}
	h1, err := HashPassword("correct horse battery staple", low)
	if err != nil {
		t.Fatalf("hash 1: %v", err)
	}
	h2, err := HashPassword("correct horse battery staple", low)
	if err != nil {
		t.Fatalf("hash 2: %v", err)
	}
	if h1 == h2 {
		t.Fatal("identical passwords must never produce identical stored verifiers (unique salts)")
	}
}

// PW-02 · Correct password verifies.
func TestPW02CorrectPasswordVerifies(t *testing.T) {
	low := PasswordParams{MemoryKiB: 8 * 1024, TimeCost: 1, Parallelism: 1}
	encoded, err := HashPassword("correct horse battery staple", low)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	res, err := VerifyPassword("correct horse battery staple", encoded)
	if err != nil || !res.Verified {
		t.Fatalf("correct password must verify: %+v %v", res, err)
	}
}

// PW-03 · Incorrect password fails.
func TestPW03IncorrectPasswordFails(t *testing.T) {
	low := PasswordParams{MemoryKiB: 8 * 1024, TimeCost: 1, Parallelism: 1}
	encoded, err := HashPassword("correct horse battery staple", low)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	res, err := VerifyPassword("incorrect horse battery staple", encoded)
	if err != nil || res.Verified {
		t.Fatalf("incorrect password must fail: %+v %v", res, err)
	}
	if res.NeedsRehash {
		t.Fatal("a failed verification must not signal rehash")
	}
	if _, err := VerifyPassword("", encoded); err == nil || !store.IsET1(err) {
		t.Fatalf("empty password must refuse fail closed, got %v", err)
	}
}

// PW-04 · Password reset invalidates the previous verifier; legacy-hash
// migration signal is surfaced.
func TestPW04PasswordResetInvalidatesPreviousVerifier(t *testing.T) {
	low := PasswordParams{MemoryKiB: 8 * 1024, TimeCost: 1, Parallelism: 1}
	old, err := HashPassword("the-old-password", low)
	if err != nil {
		t.Fatalf("hash old: %v", err)
	}
	// A governed reset replaces the stored verifier with a fresh hash; the
	// previous password no longer verifies against the new material.
	fresh, err := HashPassword("the-new-password", low)
	if err != nil {
		t.Fatalf("hash new: %v", err)
	}
	if res, _ := VerifyPassword("the-old-password", fresh); res.Verified {
		t.Fatal("previous password must not verify after reset")
	}
	if res, _ := VerifyPassword("the-new-password", fresh); !res.Verified {
		t.Fatal("reset password must verify")
	}
	// Legacy migration: a verifier produced under weaker factors than the
	// current of record still verifies and independently signals needsRehash.
	res, err := VerifyPassword("the-old-password", old)
	if err != nil || !res.Verified {
		t.Fatalf("legacy verifier must still verify: %+v %v", res, err)
	}
	if !res.NeedsRehash {
		t.Fatal("a verifier below the work factors of record must signal needsRehash")
	}
}

// PW-05 · Hash parameters are versioned and migration-compatible.
func TestPW05HashParametersVersionedAndMigrationCompatible(t *testing.T) {
	low := PasswordParams{MemoryKiB: 8 * 1024, TimeCost: 1, Parallelism: 1}
	encoded, err := HashPassword("parameter-probe", low)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	// The encoded form records the algorithm, version and full work factors
	// that produced it — verifiers stay verifiable across migrations.
	for _, want := range []string{"$argon2id$", "v=19", "m=8192", "t=1", "p=1"} {
		if !strings.Contains(encoded, want) {
			t.Fatalf("encoded verifier missing %q: %s", want, encoded)
		}
	}
	// Unsupported algorithm or version material is refused fail closed,
	// never silently accepted.
	for _, bad := range []string{
		"$argon2i$v=19$m=8192,t=1,p=1$AAAA$AAAA",
		"$argon2id$v=18$m=8192,t=1,p=1$AAAA$AAAA",
		"$argon2id$v=19$m=8192,t=1$AAAA$AAAA",
		"not-phc-material",
	} {
		if _, err := VerifyPassword("parameter-probe", bad); err == nil || !store.IsET1(err) {
			t.Fatalf("malformed verifier %q must refuse fail closed, got %v", bad, err)
		}
	}
}

// --- API keys and PATs ---------------------------------------------------

// KEY-01 · Generated secrets are cryptographically random.
func TestKEY01GeneratedSecretsAreCryptographicallyRandom(t *testing.T) {
	s1, err := NewSecret()
	if err != nil {
		t.Fatalf("generate secret 1: %v", err)
	}
	s2, err := NewSecret()
	if err != nil {
		t.Fatalf("generate secret 2: %v", err)
	}
	if s1 == s2 {
		t.Fatal("two generated secrets must never collide")
	}
	if !strings.HasPrefix(s1, SecretPrefix) {
		t.Fatalf("secret must carry the Lattice credential prefix: %q", s1[:5])
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(s1, SecretPrefix))
	if err != nil || len(raw) != secretLength {
		t.Fatalf("secret entropy of record is %d bytes: %v", len(raw), err)
	}
}

// KEY-02 · Plaintext secret is not recoverable from storage.
func TestKEY02PlaintextSecretNotRecoverableFromStorage(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-key02-01")
	rec, secret := createCredential(t, s, "principal-key02-01", []string{"test:read"})
	raw, err := os.ReadFile(filepath.Join(s.Root(), dirCredentials, rec.ID+".json"))
	if err != nil {
		t.Fatalf("read persisted credential: %v", err)
	}
	doc := string(raw)
	if strings.Contains(doc, secret) {
		t.Fatal("plaintext secret must never be persisted")
	}
	if !strings.Contains(doc, rec.Digest) {
		t.Fatal("persisted credential must carry the verifier digest")
	}
	if rec.Digest == strings.TrimPrefix(secret, SecretPrefix) {
		t.Fatal("digest must not be the secret itself")
	}
	// Reveal-once: the store cannot hand the secret back.
	got, err := s.GetCredential(rec.ID)
	if err != nil {
		t.Fatalf("get credential: %v", err)
	}
	if strings.Contains(jsonMarshalKey02(got), secret) {
		t.Fatal("credential record must not disclose the secret")
	}
}

// jsonMarshalKey02 renders a credential record for the reveal-once probe.
func jsonMarshalKey02(c CredentialRecord) string {
	raw, _ := json.Marshal(c)
	return string(raw)
}

// KEY-03 · Expired credential fails.
func TestKEY03ExpiredCredentialFails(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-key03-01")
	_, secret := createCredential(t, s, "principal-key03-01", []string{"test:read"})
	mustAuthenticate(t, s, secret) // valid at matrixNow
	later := matrixNow.Add(2 * time.Hour)
	if _, err := s.Authenticate(secret, ModeAsService, later); err == nil || !store.IsET1(err) {
		t.Fatalf("expired credential must fail closed, got %v", err)
	}
	// Creation refuses an expiry that is not in the future.
	if _, _, err := s.CreateCredential(CredentialOptions{PrincipalID: "principal-key03-01",
		Scopes: []string{"test:read"}, ExpiresAt: matrixNow.Add(-time.Minute), Now: matrixNow}); err == nil || !store.IsET1(err) {
		t.Fatalf("past expiry must refuse, got %v", err)
	}
	if _, _, err := s.CreateCredential(CredentialOptions{PrincipalID: "principal-key03-01",
		Scopes: []string{"test:read"}, Now: matrixNow}); err == nil || !store.IsET1(err) {
		t.Fatalf("unbounded credential (no expiry) must refuse, got %v", err)
	}
}

// KEY-04 · Revoked credential fails.
func TestKEY04RevokedCredentialFails(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-key04-01")
	rec, secret := createCredential(t, s, "principal-key04-01", []string{"test:read"})
	mustAuthenticate(t, s, secret)
	if err := s.RevokeCredential(rec.ID, "principal-admin-01", matrixNow); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	mustRefuseAuthentication(t, s, secret, ModeAsService)
	// Revocation is terminal; double revocation refuses rather than absorbing.
	if err := s.RevokeCredential(rec.ID, "principal-admin-01", matrixNow); err == nil || !store.IsET1(err) {
		t.Fatalf("double revocation must refuse, got %v", err)
	}
}

// KEY-05 · Rotation preserves only authorised overlap.
func TestKEY05RotationPreservesOnlyAuthorisedOverlap(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-key05-01")
	pred, predSecret := createCredential(t, s, "principal-key05-01", []string{"test:read"})

	// Governed rotation issues a successor with a fresh secret and shortens
	// the predecessor's validity to the declared bounded overlap.
	successor, succSecret, err := s.RotateCredential(pred.ID, matrixNow.Add(24*time.Hour), time.Hour, matrixNow)
	if err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if successor.RotatedFrom != pred.ID || successor.PrincipalID != pred.PrincipalID {
		t.Fatalf("successor drifted: %+v", successor)
	}
	if succSecret == predSecret {
		t.Fatal("rotation must mint a fresh secret")
	}
	mustAuthenticate(t, s, succSecret)
	// During the overlap window the predecessor remains authorised.
	if _, err := s.Authenticate(predSecret, ModeAsService, matrixNow.Add(30*time.Minute)); err != nil {
		t.Fatalf("predecessor must remain valid inside the overlap window: %v", err)
	}
	// Beyond the overlap window the predecessor fails closed.
	if _, err := s.Authenticate(predSecret, ModeAsService, matrixNow.Add(2*time.Hour)); err == nil || !store.IsET1(err) {
		t.Fatalf("predecessor must fail closed beyond the overlap window, got %v", err)
	}
	if _, err := s.Authenticate(succSecret, ModeAsService, matrixNow.Add(2*time.Hour)); err != nil {
		t.Fatalf("successor must remain valid: %v", err)
	}
	// The overlap is bounded by the predecessor's own original expiry.
	soon := matrixNow.Add(30 * time.Minute)
	pred2, pred2Secret := createCredential(t, s, "principal-key05-01", []string{"test:read"})
	if _, _, err := s.RotateCredential(pred2.ID, matrixNow.Add(24*time.Hour), 10*time.Hour, soon); err != nil {
		t.Fatalf("rotate 2: %v", err)
	}
	got, err := s.GetCredential(pred2.ID)
	if err != nil {
		t.Fatalf("get predecessor: %v", err)
	}
	if !got.ExpiresAt.Equal(pred2.ExpiresAt) {
		t.Fatalf("overlap must never extend the predecessor beyond its original expiry: %v > %v", got.ExpiresAt, pred2.ExpiresAt)
	}
	if _, err := s.Authenticate(pred2Secret, ModeAsService, matrixNow.Add(2*time.Hour)); err == nil || !store.IsET1(err) {
		t.Fatalf("bounded predecessor must fail closed past original expiry, got %v", err)
	}
	// Negative overlap is refused.
	if _, _, err := s.RotateCredential(pred2.ID, matrixNow.Add(24*time.Hour), -time.Minute, matrixNow); err == nil || !store.IsET1(err) {
		t.Fatalf("negative overlap must refuse, got %v", err)
	}
}

// KEY-06 · Credential scope cannot exceed principal authority.
func TestKEY06CredentialScopeCannotExceedPrincipalAuthority(t *testing.T) {
	credentialScopes := []string{"knowledge:read", "knowledge:write", "engram:link"}
	grantedByGovernance := []string{"knowledge:read"} // governance granted only this
	got := EffectiveScopes(credentialScopes, grantedByGovernance)
	if len(got) != 1 || got[0] != "knowledge:read" {
		t.Fatalf("effective scopes must be the governance intersection, got %v", got)
	}
	if got := EffectiveScopes(credentialScopes, nil); len(got) != 0 {
		t.Fatalf("no granted authority means no effective scope, got %v", got)
	}
	// The credential never expands what governance grants: the request-side
	// scope set is a restriction, not a grant (F18-1-C binding limitation).
	if got := EffectiveScopes(nil, grantedByGovernance); len(got) != 0 {
		t.Fatalf("credential without scopes cannot act at all, got %v", got)
	}
}

// --- Service accounts -----------------------------------------------------

// SA-01 · Service principal has explicit owner (and explicit purpose).
func TestSA01ServicePrincipalHasExplicitOwner(t *testing.T) {
	s := newTestStore(t)
	for _, bad := range []Principal{
		{ID: "principal-svc-bad-1", Kind: KindService},                                 // no owner
		{ID: "principal-svc-bad-2", Kind: KindService, OwnerID: "principal-svc-bad-2"}, // self-owner
		{ID: "principal-svc-bad-3", Kind: KindService, OwnerID: "principal-owner-02"},  // no purpose
		{ID: "principal-svc-bad-4", Kind: "daemon", OwnerID: "x", Purpose: "p"},        // unknown kind
	} {
		if _, err := s.CreatePrincipal(bad); err == nil || !store.IsET1(err) {
			t.Fatalf("service principal %+v must refuse, got %v", bad, err)
		}
	}
	createUser(t, s, "principal-owner-02")
	createService(t, s, "principal-svc-ok-01", "principal-owner-02")
}

// SA-02 · Service credential authenticates only its principal.
func TestSA02ServiceCredentialAuthenticatesOnlyItsPrincipal(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-owner-03")
	createService(t, s, "principal-svc-03", "principal-owner-03")
	createUser(t, s, "principal-other-03")
	_, secret := createCredential(t, s, "principal-svc-03", []string{"svc:operate"})
	ctx := mustAuthenticate(t, s, secret)
	if ctx.PrincipalID != "principal-svc-03" || ctx.Kind != KindService {
		t.Fatalf("service credential must authenticate its own service principal, got %+v", ctx)
	}
	if ctx.PrincipalID == "principal-owner-03" || ctx.PrincipalID == "principal-other-03" {
		t.Fatal("a service credential must never authenticate as a different principal")
	}
}

// SA-03 · Suspended service account fails closed.
func TestSA03SuspendedServiceAccountFailsClosed(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-owner-04")
	createService(t, s, "principal-svc-04", "principal-owner-04")
	_, secret := createCredential(t, s, "principal-svc-04", []string{"svc:operate"})
	if _, err := s.SetPrincipalStatus("principal-svc-04", StatusSuspended, "principal-owner-04"); err != nil {
		t.Fatalf("suspend service principal: %v", err)
	}
	mustRefuseAuthentication(t, s, secret, ModeAsService)
}

// SA-04 · Service key cannot impersonate arbitrary users.
func TestSA04ServiceKeyCannotImpersonateArbitraryUsers(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-owner-05")
	createService(t, s, "principal-svc-05", "principal-owner-05")
	createUser(t, s, "principal-victim-05")
	_, secret := createCredential(t, s, "principal-svc-05", []string{"svc:operate"})
	// Delegated as-user execution is F18-2 scope: the mode is refused
	// everywhere in F18-1, so a service credential can never act as an
	// arbitrary user (no partially governed impersonation pathway).
	mustRefuseAuthentication(t, s, secret, ModeOnBehalfOfUser)
	// The refusal is recorded with precise attribution in the audit stream.
	events := readAudit(t, s)
	found := false
	for _, ev := range events {
		if ev.Op == "authenticate" && ev.Outcome == auditOutcomeRefused &&
			ev.PrincipalID == "principal-svc-05" && strings.Contains(ev.Detail, "F18-2") {
			found = true
		}
	}
	if !found {
		t.Fatalf("impersonation refusal must be audited: %+v", events)
	}
}

// --- Governance and disclosure --------------------------------------------

// GOV-03 · Secrets absent from logs and error payloads.
func TestGOV03SecretsAbsentFromLogsAndErrorPayloads(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-gov03-01")
	_, secret := createCredential(t, s, "principal-gov03-01", []string{"test:read"})
	// Unknown/invalid secrets are refused without echoing the presented
	// material into the error payload.
	bogus := SecretPrefix + "Zm9yZWlnbi1tYXRlcmlhbC1kZW5pZWQhISE"
	if _, err := s.Authenticate(bogus, ModeAsService, matrixNow); err == nil {
		t.Fatal("unknown secret must refuse")
	} else if strings.Contains(err.Error(), bogus) {
		t.Fatalf("refusal must not echo the presented secret: %q", err.Error())
	}
	mustRefuseAuthentication(t, s, bogus, ModeAsService)
	// The audit stream carries no secret material.
	raw, err := os.ReadFile(filepath.Join(s.Root(), dirAudit, auditFile))
	if err != nil {
		t.Fatalf("read audit stream: %v", err)
	}
	if strings.Contains(string(raw), secret) || strings.Contains(string(raw), bogus) ||
		strings.Contains(string(raw), SecretDigest(secret)) {
		t.Fatal("audit stream must never contain secret material")
	}
}

// GOV-04 · Credential material absent from knowledge records.
// This case uses a real knowledge session (operator.Open) and is therefore
// dispositioned by TestGOV04 in the external identity_test package.

// GOV-05 · Actor and credential attribution preserved.
func TestGOV05ActorAndCredentialAttributionPreserved(t *testing.T) {
	s := newTestStore(t)
	createUser(t, s, "principal-gov05-admin")
	createUser(t, s, "principal-gov05-01")
	rec, _ := createCredential(t, s, "principal-gov05-01", []string{"test:read"})
	if _, _, err := s.RotateCredential(rec.ID, matrixNow.Add(24*time.Hour), time.Hour, matrixNow); err != nil {
		t.Fatalf("rotate: %v", err)
	}
	if err := s.RevokeCredential(rec.ID, "principal-gov05-admin", matrixNow); err != nil {
		t.Fatalf("revoke: %v", err)
	}
	if _, err := s.SetPrincipalStatus("principal-gov05-01", StatusSuspended, "principal-gov05-admin"); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	events := readAudit(t, s)
	sawCreate, sawRotate, sawRevoke, sawStatus := false, false, false, false
	for _, ev := range events {
		switch ev.Op {
		case "credential-create":
			sawCreate = true
			if ev.PrincipalID != "principal-gov05-01" || ev.CredentialID == "" {
				t.Errorf("credential-create must attribute principal and credential: %+v", ev)
			}
		case "credential-rotate":
			sawRotate = true
			if ev.CredentialID == "" || !strings.Contains(ev.Detail, "rotated from "+rec.ID) {
				t.Errorf("credential-rotate must attribute predecessor and successor: %+v", ev)
			}
		case "credential-revoke":
			sawRevoke = true
			if ev.Actor != "principal-gov05-admin" || ev.CredentialID != rec.ID {
				t.Errorf("credential-revoke must attribute actor and credential: %+v", ev)
			}
		case "principal-status":
			sawStatus = true
			if ev.Actor != "principal-gov05-admin" || ev.PrincipalID != "principal-gov05-01" {
				t.Errorf("principal-status must attribute actor and principal: %+v", ev)
			}
		}
	}
	if !sawCreate || !sawRotate || !sawRevoke || !sawStatus {
		t.Fatalf("lifecycle audit events missing: create=%v rotate=%v revoke=%v status=%v",
			sawCreate, sawRotate, sawRevoke, sawStatus)
	}
}

// --- helpers --------------------------------------------------------------

func readAudit(t *testing.T, s *IdentityStore) []AuditEvent {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(s.Root(), dirAudit, auditFile))
	if err != nil {
		t.Fatalf("read audit stream: %v", err)
	}
	var events []AuditEvent
	for _, line := range strings.Split(strings.TrimSpace(string(raw)), "\n") {
		if line == "" {
			continue
		}
		var ev AuditEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			t.Fatalf("malformed audit line %q: %v", line, err)
		}
		events = append(events, ev)
	}
	return events
}
