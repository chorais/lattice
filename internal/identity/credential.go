package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/store"
)

// Credential lifecycle of record (F18-1-C): cryptographically secure
// generation, verifier-only storage, reveal-once presentation, explicit
// scopes, mandatory governed expiry, attribution-preserving rotation with
// bounded overlap and fail-closed revocation. A credential authenticates
// its principal — it never independently grants authority (F18-1-E; WS-B-3:
// Identity = Declared. Attribution = Recorded. Authority = Governance
// Evaluated).
const (
	// CredentialStatusActive is the only status that authenticates.
	CredentialStatusActive = "active"
	// CredentialStatusRevoked is terminal and fails closed.
	CredentialStatusRevoked = "revoked"

	// SecretPrefix marks a Lattice API-key/PAT secret on the wire. The
	// prefix is non-secret identification; everything after it is the
	// 256-bit secret, revealed exactly once at creation.
	SecretPrefix = "latt_"

	// secretLength is the credential secret entropy in bytes (256-bit).
	secretLength = 32
)

// Credential record classes are within the identity store's closed class
// set: credential verifiers file as ClassCredentialVerifier.

// CredentialStatus values of record.
const credentialStatusActive = CredentialStatusActive

// CredentialRecord is the persisted credential. It stores only the SHA-256
// digest of the secret (the verifier): the plaintext secret is never
// recoverable from storage (KEY-02, SEC-04 posture).
type CredentialRecord struct {
	// ID is the credential record identifier, derived deterministically
	// from the verifier digest. Credential records are infrastructure
	// records, not knowledge records: their identity is derived from the
	// verifier rather than declared, which keeps them unguessable and
	// inseparable from the secret they verify.
	ID string
	// PrincipalID is the owning principal. A credential authenticates
	// exactly its principal (SA-02).
	PrincipalID string
	// Digest is the hex SHA-256 verifier of the secret.
	Digest string
	// Scopes are the explicit capability scopes carried by the credential.
	// Scopes constrain what the credential bearer may ask governance for;
	// they never expand authority (KEY-06).
	Scopes []string
	// Status is active or revoked.
	Status string
	// CreatedAt is the creation instant.
	CreatedAt time.Time
	// ExpiresAt is the mandatory expiry. A credential without an expiry in
	// the future is refused at creation (governed expiry, F18-1-C).
	ExpiresAt time.Time
	// RotatedFrom names the predecessor credential when this record was
	// produced by a governed rotation.
	RotatedFrom string
	// LastUsedAt is the most recent successful authentication instant.
	LastUsedAt time.Time
}

// CredentialOptions declare a new credential.
type CredentialOptions struct {
	// PrincipalID is the owning principal; it must exist and be active.
	PrincipalID string
	// Scopes are the credential scopes; non-empty and duplicate-free.
	Scopes []string
	// ExpiresAt is the mandatory expiry; it must lie after Now.
	ExpiresAt time.Time
	// Now is the evaluation instant (deterministic, injectable for tests).
	Now time.Time
}

// CreateCredential generates a credential for the owning principal and
// returns the persisted record together with the plaintext secret. The
// secret is revealed exactly once — it is returned here and nowhere
// retrievable afterwards (F18-1-C reveal-once). Refusals are typed ET-1.
func (s *IdentityStore) CreateCredential(opts CredentialOptions) (CredentialRecord, string, error) {
	if strings.TrimSpace(opts.PrincipalID) == "" {
		return CredentialRecord{}, "", store.ET1("credential-create", ClassCredentialVerifier, "PrincipalId", "a credential must name its owning principal")
	}
	if opts.Now.IsZero() {
		return CredentialRecord{}, "", store.ET1("credential-create", ClassCredentialVerifier, "Now", "credential creation requires a declared evaluation instant")
	}
	if opts.ExpiresAt.IsZero() {
		return CredentialRecord{}, "", store.ET1("credential-create", ClassCredentialVerifier, "ExpiresAt", "credential expiry is mandatory; unbounded credentials are refused (F18-1-C)")
	}
	if !opts.ExpiresAt.After(opts.Now) {
		return CredentialRecord{}, "", store.ET1("credential-create", ClassCredentialVerifier, "ExpiresAt", "credential expiry must lie after the declared evaluation instant")
	}
	if len(opts.Scopes) == 0 {
		return CredentialRecord{}, "", store.ET1("credential-create", ClassCredentialVerifier, "Scopes", "a credential must declare at least one explicit scope; unscoped credentials are refused")
	}
	seen := map[string]bool{}
	for _, scope := range opts.Scopes {
		if strings.TrimSpace(scope) == "" {
			return CredentialRecord{}, "", store.ET1("credential-create", ClassCredentialVerifier, "Scopes", "credential scopes must be non-empty")
		}
		if seen[scope] {
			return CredentialRecord{}, "", store.ET1("credential-create", ClassCredentialVerifier, "Scopes", "duplicate credential scope "+strconvQuote(scope))
		}
		seen[scope] = true
	}
	secret, err := NewSecret()
	if err != nil {
		return CredentialRecord{}, "", err
	}
	record := CredentialRecord{
		PrincipalID: opts.PrincipalID,
		Digest:      SecretDigest(secret),
		Scopes:      append([]string(nil), opts.Scopes...),
		Status:      CredentialStatusActive,
		CreatedAt:   opts.Now.UTC(),
		ExpiresAt:   opts.ExpiresAt.UTC(),
	}
	record.ID = CredentialIDFromDigest(record.Digest)

	s.mu.Lock()
	defer s.mu.Unlock()
	owner, err := s.getPrincipal(opts.PrincipalID)
	if err != nil {
		return CredentialRecord{}, "", store.ET1("credential-create", ClassCredentialVerifier, "PrincipalId",
			"credentials are issued only to existing, active principals in the identity store")
	}
	if owner.Status != StatusActive {
		return CredentialRecord{}, "", store.ET1("credential-create", ClassCredentialVerifier, "PrincipalId",
			"credentials are issued only to active principals; principal status is "+strconvQuote(owner.Status))
	}
	if err := refuseForeignClass(ClassCredentialVerifier); err != nil {
		return CredentialRecord{}, "", err
	}
	if err := writeJSON(s.credentialPath(record.ID), record); err != nil {
		return CredentialRecord{}, "", err
	}
	s.appendAuditLocked(AuditEvent{At: opts.Now.UTC(), Op: "credential-create", Outcome: auditOutcomeAccepted,
		Actor: opts.PrincipalID, PrincipalID: opts.PrincipalID, CredentialID: record.ID,
		Detail: "scopes=" + strings.Join(opts.Scopes, ",")})
	return record, secret, nil
}

// NewSecret generates a fresh 256-bit secret with the Lattice credential
// prefix. Generation failures are typed ET-1 refusals — a credential is
// never issued with weakened or absent entropy (KEY-01).
func NewSecret() (string, error) {
	buf := make([]byte, secretLength)
	if _, err := rand.Read(buf); err != nil {
		return "", store.ET1("credential-generate", ClassCredentialVerifier, "Secret", "cryptographically secure secret generation failed: "+err.Error())
	}
	return SecretPrefix + base64.RawURLEncoding.EncodeToString(buf), nil
}

// SecretDigest returns the hex SHA-256 verifier of a secret. The plaintext
// secret is not recoverable from the digest (KEY-02).
func SecretDigest(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// CredentialIDFromDigest derives the stable credential record identifier
// from its verifier digest.
func CredentialIDFromDigest(digest string) string {
	return "cred-" + digest[:16]
}

// GetCredential returns the credential record with the declared ID.
func (s *IdentityStore) GetCredential(id string) (CredentialRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getCredential(id)
}

func (s *IdentityStore) getCredential(id string) (CredentialRecord, error) {
	raw, err := os.ReadFile(s.credentialPath(id))
	if err != nil {
		if os.IsNotExist(err) {
			return CredentialRecord{}, store.ET2("credential-read", "no credential "+strconvQuote(id)+" is recorded")
		}
		return CredentialRecord{}, store.ET1("credential-read", ClassCredentialVerifier, "Id", "credential record is not readable: "+err.Error())
	}
	var c CredentialRecord
	if err := json.Unmarshal(raw, &c); err != nil {
		return CredentialRecord{}, store.ET1("credential-read", ClassCredentialVerifier, "Id", "credential record is malformed: "+err.Error())
	}
	return c, nil
}

// FindCredentialByDigest resolves the credential record matching the
// presented secret's verifier. Comparison is constant time over the hex
// digest. Absence is a typed ET-2 degradation; the authentication layer
// folds absence, expiry and revocation into one uniform fail-closed
// refusal so the failure surface discloses no credential-state oracle.
func (s *IdentityStore) FindCredentialByDigest(digest string) (CredentialRecord, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entries, err := os.ReadDir(s.credentialsDir())
	if err != nil {
		return CredentialRecord{}, store.ET1("credential-read", ClassCredentialVerifier, "", "credential estate is not readable: "+err.Error())
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		c, err := s.getCredential(strings.TrimSuffix(entry.Name(), ".json"))
		if err != nil {
			continue
		}
		if len(c.Digest) == len(digest) && subtle.ConstantTimeCompare([]byte(c.Digest), []byte(digest)) == 1 {
			return c, nil
		}
	}
	return CredentialRecord{}, store.ET2("credential-read", "no credential matches the presented verifier")
}

// RotateCredential performs governed rotation (F18-1-C): a successor
// credential is issued for the same principal and scopes with a fresh
// secret, and the predecessor's expiry is shortened to the declared
// bounded overlap — the predecessor remains valid only until
// Now+Overlap and never beyond its original expiry (KEY-05: rotation
// preserves only authorised overlap). Overlap must be non-negative; an
// overlap of zero retires the predecessor immediately. The plaintext
// successor secret is revealed exactly once.
func (s *IdentityStore) RotateCredential(credentialID string, newExpiresAt time.Time, overlap time.Duration, now time.Time) (CredentialRecord, string, error) {
	if now.IsZero() {
		return CredentialRecord{}, "", store.ET1("credential-rotate", ClassCredentialVerifier, "Now", "rotation requires a declared evaluation instant")
	}
	if newExpiresAt.IsZero() || !newExpiresAt.After(now) {
		return CredentialRecord{}, "", store.ET1("credential-rotate", ClassCredentialVerifier, "ExpiresAt", "successor credential expiry is mandatory and must lie after the declared evaluation instant")
	}
	if overlap < 0 {
		return CredentialRecord{}, "", store.ET1("credential-rotate", ClassCredentialVerifier, "Overlap", "rotation overlap must be non-negative; unbounded or negative overlap is refused (KEY-05)")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	pred, err := s.getCredential(credentialID)
	if err != nil {
		return CredentialRecord{}, "", err
	}
	if pred.Status != CredentialStatusActive {
		return CredentialRecord{}, "", store.ET1("credential-rotate", ClassCredentialVerifier, "Status",
			"only active credentials may be rotated; predecessor status is "+strconvQuote(pred.Status))
	}
	if !pred.ExpiresAt.After(now) {
		return CredentialRecord{}, "", store.ET1("credential-rotate", ClassCredentialVerifier, "Status",
			"the predecessor credential has already expired and cannot be rotated")
	}
	secret, err := NewSecret()
	if err != nil {
		return CredentialRecord{}, "", err
	}
	successor := CredentialRecord{
		PrincipalID: pred.PrincipalID,
		Digest:      SecretDigest(secret),
		Scopes:      append([]string(nil), pred.Scopes...),
		Status:      CredentialStatusActive,
		CreatedAt:   now.UTC(),
		ExpiresAt:   newExpiresAt.UTC(),
		RotatedFrom: pred.ID,
	}
	successor.ID = CredentialIDFromDigest(successor.Digest)

	// Bounded overlap: the predecessor may remain valid at most until
	// now+overlap and never beyond its own original expiry.
	bounded := now.Add(overlap)
	if bounded.After(pred.ExpiresAt) {
		bounded = pred.ExpiresAt
	}
	pred.ExpiresAt = bounded
	if err := writeJSON(s.credentialPath(pred.ID), pred); err != nil {
		return CredentialRecord{}, "", err
	}
	if err := writeJSON(s.credentialPath(successor.ID), successor); err != nil {
		return CredentialRecord{}, "", err
	}
	s.appendAuditLocked(AuditEvent{At: now.UTC(), Op: "credential-rotate", Outcome: auditOutcomeAccepted,
		Actor: pred.PrincipalID, PrincipalID: pred.PrincipalID, CredentialID: successor.ID,
		Detail: "rotated from " + pred.ID + "; predecessor overlap until " + bounded.UTC().Format(time.RFC3339)})
	return successor, secret, nil
}

// RevokeCredential revokes a credential fail closed (F18-1-C): revoked
// credentials never authenticate again, revocation is attributed to an
// acting principal, and double revocation is refused rather than silently
// absorbed.
func (s *IdentityStore) RevokeCredential(credentialID, actor string, now time.Time) error {
	if strings.TrimSpace(actor) == "" {
		return store.ET1("credential-revoke", ClassCredentialVerifier, "Actor", "revocation is attributed to an acting principal (F18-1-AC-15)")
	}
	if now.IsZero() {
		return store.ET1("credential-revoke", ClassCredentialVerifier, "Now", "revocation requires a declared evaluation instant")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c, err := s.getCredential(credentialID)
	if err != nil {
		return err
	}
	if c.Status == CredentialStatusRevoked {
		return store.ET1("credential-revoke", ClassCredentialVerifier, "Status",
			"credential "+strconvQuote(credentialID)+" is already revoked; revocation is terminal")
	}
	c.Status = CredentialStatusRevoked
	if err := writeJSON(s.credentialPath(credentialID), c); err != nil {
		return err
	}
	s.appendAuditLocked(AuditEvent{At: now.UTC(), Op: "credential-revoke", Outcome: auditOutcomeAccepted,
		Actor: actor, PrincipalID: c.PrincipalID, CredentialID: credentialID})
	return nil
}

// RecordCredentialUse attributes a successful authentication to the
// credential in the audit stream and records LastUsedAt.
func (s *IdentityStore) RecordCredentialUse(c CredentialRecord, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c.LastUsedAt = now.UTC()
	if err := writeJSON(s.credentialPath(c.ID), c); err != nil {
		// Use-attribution is best-effort bookkeeping; the authentication
		// decision already succeeded and the audit stream still records
		// the event. A persistence failure here is recorded in the audit
		// stream rather than failing an authenticated request.
		s.appendAuditLocked(AuditEvent{At: now.UTC(), Op: "credential-use", Outcome: auditOutcomeRefused,
			PrincipalID: c.PrincipalID, CredentialID: c.ID, Detail: "use-attribution persistence failed"})
		return
	}
	s.appendAuditLocked(AuditEvent{At: now.UTC(), Op: "credential-use", Outcome: auditOutcomeAccepted,
		PrincipalID: c.PrincipalID, CredentialID: c.ID})
}

func (s *IdentityStore) credentialsDir() string {
	return filepath.Join(s.root, dirCredentials)
}

func (s *IdentityStore) credentialPath(id string) string {
	return filepath.Join(s.credentialsDir(), id+".json")
}
