package profile

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
	"gopkg.in/yaml.v3"
)

// ruleProfileConfig is the rule label carried by profile-package ET-1
// refusals. Profile metadata is configuration, not an identity-store
// record: it lives outside every identity store, so it is not filed under
// an identity record class (F18-1-A closed class set).
const ruleProfileConfig = "ID-PROFILE-CONFIG"

// ScopeTest is the single credential scope carried by CLI/CI-1 profiles.
// Profile credentials are minimum-permission by construction: there is no
// option to widen scopes at creation or rotation (CK-30, CI-SEC-02). A
// scope constrains what the bearer may later ask governance for; it never
// grants authority (F18-1 KEY-06, WS-B-3).
const ScopeTest = "lattice:test"

// DefaultEnvironment is the default explicit environment binding of a
// newly created profile. Every profile carries an environment label; it is
// recorded context, never a permission (TM-10, CI-SEC-03 posture).
const DefaultEnvironment = "test"

// DefaultExpiry is the default credential lifetime of a newly created
// profile. Every profile credential is bounded: unbounded credentials are
// refused by F18-1 and the profile layer never asks for one (CI-SEC-06,
// TM-08/TM-15).
const DefaultExpiry = 30 * 24 * time.Hour

// dirProfiles, dirIdentities and dirCredentials are the structural
// directories of the profile root. Metadata, identity records and secret
// material are deliberately separated: the metadata file carries no secret
// (CK-11), the secret file carries no metadata, and the identity store is
// a full F18-1 IdentityStore with its own closed record-class set.
const (
	dirProfiles    = "profiles"
	dirIdentities  = "identities"
	dirCredentials = "credentials"

	secretFileName = "secret"
	metadataExt    = ".yaml"
)

// namePattern is the closed profile-name grammar. Names are lowercase
// identifiers; path separators, dots, traversal fragments and anything
// that could escape the profile directories are refused (CK-16, NEG-09).
// A name is a label only: it selects an identity context and never implies
// or confers authority.
var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,62}$`)

// ValidateName refuses any name outside the closed grammar.
func ValidateName(name string) error {
	if !namePattern.MatchString(name) {
		return store.ET1("profile", ruleProfileConfig, "Name",
			"profile names must match [a-z0-9][a-z0-9_-]{0,62}; the name is a label that selects an identity context and never grants authority (CK-16, NEG-09)")
	}
	return nil
}

// Metadata is the non-secret profile record. It names the profile, binds
// the environment label, and references the identity records by identifier
// only — no credential material is ever present (CK-11, PROF-08, TM-07).
type Metadata struct {
	// Name is the profile label.
	Name string `yaml:"name"`
	// Environment is the explicit environment binding.
	Environment string `yaml:"environment"`
	// PrincipalID is the stable declared principal identifier (DP-ID-A).
	PrincipalID string `yaml:"principal_id"`
	// CredentialID references the current credential record in the
	// profile's identity store.
	CredentialID string `yaml:"credential_id"`
	// Scopes are the credential's explicit scopes.
	Scopes []string `yaml:"scopes"`
	// CreatedAt is the creation instant.
	CreatedAt time.Time `yaml:"created_at"`
	// UpdatedAt is the last lifecycle mutation instant.
	UpdatedAt time.Time `yaml:"updated_at"`
	// ExpiresAt is the profile expiry ceiling. Rotation can refresh the
	// secret but never extends validity beyond this instant (TM-15).
	ExpiresAt time.Time `yaml:"expires_at"`
}

// CreateOptions declare a new profile.
type CreateOptions struct {
	// Environment is the explicit environment binding; the default is
	// DefaultEnvironment.
	Environment string
	// ExpiresIn is the credential lifetime; it must be positive.
	ExpiresIn time.Duration
	// Now is the declared evaluation instant (no hidden clock).
	Now time.Time
}

// PrincipalID is the stable declared principal identifier for a profile.
// It is derived deterministically from the profile name so the identity is
// stable across local test runs (CK-34) while remaining confined to the
// profile's own identity store.
func PrincipalID(name string) string {
	return "lattice-profile-" + name
}

// Resolved is the outcome of successful profile resolution: the profile
// metadata plus the F18-1 identity AuthContext. AuthContext carries
// identity and credential attribution ONLY — never authority (WS-B-3,
// GOV-01): authority remains a separate governance evaluation.
type Resolved struct {
	Profile Metadata
	Auth    identity.AuthContext
}

// paths

func (r Root) profilesDir() string              { return filepath.Join(r.dir, dirProfiles) }
func (r Root) identitiesDir() string            { return filepath.Join(r.dir, dirIdentities) }
func (r Root) credentialsDir() string           { return filepath.Join(r.dir, dirCredentials) }
func (r Root) metadataPath(n string) string     { return filepath.Join(r.profilesDir(), n+metadataExt) }
func (r Root) identityStoreDir(n string) string { return filepath.Join(r.identitiesDir(), n) }
func (r Root) secretPath(n string) string {
	return filepath.Join(r.credentialsDir(), n, secretFileName)
}

// SecretPath returns the credential-file path of a profile's secret
// material. The path itself is safe to disclose to the local operator; the
// file's contents are not (PROF-08).
func (r Root) SecretPath(n string) string { return r.secretPath(n) }

// Create establishes a new profile with an independently generated
// developer test identity: one declared principal in a per-profile F18-1
// identity store, one minimum-permission credential with mandatory expiry,
// the reveal-once secret persisted to a 0600 credential file (the one case
// where local secret storage is unavoidable for later CLI authentication),
// and the non-secret metadata record written last so that a profile exists
// exactly when it is complete. Any failure after identity creation rolls
// the profile material back, because a half-created profile is itself a
// fail-closed hazard (CK-47, CI-SEC-12).
func (r Root) Create(name string, opts CreateOptions) (Metadata, error) {
	if err := ValidateName(name); err != nil {
		return Metadata{}, err
	}
	if opts.Now.IsZero() {
		return Metadata{}, store.ET1("profile-create", ruleProfileConfig, "Now", "profile creation requires a declared evaluation instant")
	}
	if opts.ExpiresIn <= 0 {
		return Metadata{}, store.ET1("profile-create", ruleProfileConfig, "ExpiresIn",
			"profile credentials are bounded: the requested lifetime must be positive (CI-SEC-06, PROF-05)")
	}
	if strings.TrimSpace(opts.Environment) == "" {
		opts.Environment = DefaultEnvironment
	}
	if _, err := os.Stat(r.metadataPath(name)); err == nil {
		return Metadata{}, store.ET1("profile-create", ruleProfileConfig, "Name",
			"profile "+strings.TrimSpace(name)+" already exists; creation never overwrites an existing profile")
	}
	if err := os.MkdirAll(r.profilesDir(), 0o700); err != nil {
		return Metadata{}, store.ET1("profile-create", ruleProfileConfig, "Root", "the profile root is not usable: "+err.Error())
	}
	if err := os.MkdirAll(filepath.Join(r.credentialsDir(), name), 0o700); err != nil {
		return Metadata{}, store.ET1("profile-create", ruleProfileConfig, "Root", "the credential directory is not usable: "+err.Error())
	}

	st, err := identity.OpenIdentityStore(r.identityStoreDir(name))
	if err != nil {
		return Metadata{}, err
	}
	principal, err := st.CreatePrincipal(identity.Principal{
		ID:     PrincipalID(name),
		Kind:   identity.KindUser,
		Status: identity.StatusActive,
	})
	if err != nil {
		r.rollback(name)
		return Metadata{}, err
	}
	credential, secret, err := st.CreateCredential(identity.CredentialOptions{
		PrincipalID: principal.ID,
		Scopes:      []string{ScopeTest},
		ExpiresAt:   opts.Now.Add(opts.ExpiresIn),
		Now:         opts.Now,
	})
	if err != nil {
		r.rollback(name)
		return Metadata{}, err
	}
	if err := writeSecretFile(r.secretPath(name), secret); err != nil {
		r.rollback(name)
		return Metadata{}, err
	}
	meta := Metadata{
		Name:         name,
		Environment:  opts.Environment,
		PrincipalID:  principal.ID,
		CredentialID: credential.ID,
		Scopes:       append([]string(nil), credential.Scopes...),
		CreatedAt:    opts.Now.UTC(),
		UpdatedAt:    opts.Now.UTC(),
		ExpiresAt:    credential.ExpiresAt,
	}
	if err := writeMetadataFile(r.metadataPath(name), meta); err != nil {
		r.rollback(name)
		return Metadata{}, err
	}
	return meta, nil
}

// rollback removes the material of a failed creation. Safe because a
// profile without a metadata record does not exist.
func (r Root) rollback(name string) {
	_ = os.RemoveAll(r.identityStoreDir(name))
	_ = os.RemoveAll(filepath.Join(r.credentialsDir(), name))
}

// Load reads the metadata record of an existing profile. A missing record
// is a fail-closed refusal with no fallback to any other profile
// (PROF-04, NEG-01); a malformed record is likewise refused (NEG-02).
func (r Root) Load(name string) (Metadata, error) {
	if err := ValidateName(name); err != nil {
		return Metadata{}, err
	}
	raw, err := os.ReadFile(r.metadataPath(name))
	if err != nil {
		if os.IsNotExist(err) {
			return Metadata{}, store.ET1("profile-load", ruleProfileConfig, "Name",
				"profile "+strings.TrimSpace(name)+" not found; profile resolution never falls back to another profile (PROF-04, NEG-01)")
		}
		return Metadata{}, store.ET1("profile-load", ruleProfileConfig, "Name", "the profile metadata is not readable: "+err.Error())
	}
	var meta Metadata
	if err := yaml.Unmarshal(raw, &meta); err != nil {
		return Metadata{}, store.ET1("profile-load", ruleProfileConfig, "Name",
			"the profile metadata is malformed and cannot be resolved (NEG-02): "+err.Error())
	}
	if meta.Name != name || strings.TrimSpace(meta.PrincipalID) == "" || strings.TrimSpace(meta.CredentialID) == "" {
		return Metadata{}, store.ET1("profile-load", ruleProfileConfig, "Name",
			"the profile metadata is incomplete and fails closed (NEG-02)")
	}
	return meta, nil
}

// List returns the metadata of every profile in the root, ordered by name.
// A malformed record is refused rather than silently skipped.
func (r Root) List() ([]Metadata, error) {
	entries, err := os.ReadDir(r.profilesDir())
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, store.ET1("profile-list", ruleProfileConfig, "Root", "the profile directory is not readable: "+err.Error())
	}
	var out []Metadata
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), metadataExt) {
			continue
		}
		meta, err := r.Load(strings.TrimSuffix(e.Name(), metadataExt))
		if err != nil {
			return nil, err
		}
		out = append(out, meta)
	}
	return out, nil
}

// Resolve resolves a profile against its own F18-1 identity store through
// the real Authenticate path — there is no mock, bypass or fallback. Every
// failure (unknown profile, unreadable or over-permissive secret material,
// expired, revoked, suspended, deactivated, unknown credential) fails
// closed. The uniform refusal of F18-1 is preserved: resolution discloses
// no credential or principal state oracle; the precise reason is recorded
// in the profile's audit stream for the local operator (CK-25-adjacent,
// TM-02/TM-16).
func (r Root) Resolve(name string, now time.Time) (Resolved, error) {
	meta, err := r.Load(name)
	if err != nil {
		return Resolved{}, err
	}
	secret, err := readSecretFile(r.secretPath(name))
	if err != nil {
		return Resolved{}, err
	}
	storeDir := r.identityStoreDir(name)
	if info, err := os.Stat(storeDir); err != nil || !info.IsDir() {
		return Resolved{}, store.ET1("profile-resolve", ruleProfileConfig, "Name",
			"the identity records of profile "+strings.TrimSpace(name)+" are not present; resolution fails closed (PROF-04)")
	}
	st, err := identity.OpenIdentityStore(storeDir)
	if err != nil {
		return Resolved{}, err
	}
	auth, err := st.Authenticate(secret, identity.ModeAsService, now)
	if err != nil {
		return Resolved{}, err
	}
	return Resolved{Profile: meta, Auth: auth}, nil
}

// Revoke revokes the profile credential fail closed. The profile material
// is kept so that the local operator can inspect the terminal state; any
// later resolution is refused (PROF-05, NEG-03). Double revocation is
// refused by the F18-1 store rather than silently absorbed.
func (r Root) Revoke(name string, now time.Time) error {
	meta, err := r.Load(name)
	if err != nil {
		return err
	}
	st, err := openExistingStore(r.identityStoreDir(name))
	if err != nil {
		return err
	}
	if _, err := st.GetCredential(meta.CredentialID); err != nil {
		return store.ET1("profile-revoke", ruleProfileConfig, "Credential",
			"the credential record referenced by profile "+strings.TrimSpace(name)+" is not present; the profile fails closed")
	}
	// Revocation always flows through the F18-1 store: a double revocation
	// propagates as a refusal rather than being silently absorbed.
	if err := st.RevokeCredential(meta.CredentialID, meta.PrincipalID, now); err != nil {
		return err
	}
	return nil
}

// Delete destroys a profile: revocation first (so an already-valid
// credential never outlives the delete decision), then removal of the
// secret file, metadata record and identity store — and nothing else
// (CK-14: unrelated profiles are untouched). Deletion is destructive and
// removes the local audit stream with it; Revoke is the auditable
// terminal alternative, and mandatory credential expiry remains the
// fail-safe bounding any cleanup failure (TM-08).
func (r Root) Delete(name string, now time.Time) error {
	// A profile that does not exist is refused, never silently absorbed.
	meta, err := r.Load(name)
	if err != nil {
		return err
	}
	// Revocation is best-effort: a store that is already gone has nothing
	// valid left to revoke, and the removal below must still complete.
	if st, err := openExistingStore(r.identityStoreDir(name)); err == nil {
		if credential, err := st.GetCredential(meta.CredentialID); err == nil &&
			credential.Status == identity.CredentialStatusActive {
			_ = st.RevokeCredential(credential.ID, meta.PrincipalID, now)
		}
	}
	_ = os.Remove(r.secretPath(name))
	_ = os.Remove(filepath.Join(r.credentialsDir(), name))
	_ = os.Remove(r.metadataPath(name))
	_ = os.RemoveAll(r.identityStoreDir(name))
	return nil
}

// Rotate performs governed rotation of the profile credential. The
// successor credential keeps the profile's scopes and expires no later
// than the profile expiry ceiling — rotation refreshes the secret, it
// never extends validity (PROF-07, TM-15). Overlap is zero by policy: the
// predecessor dies with the rotation, so no orphan valid secret survives a
// crashed rotation (the successor secret file is written atomically, and
// a failure leaves the profile expired-safe rather than doubly valid).
func (r Root) Rotate(name string, now time.Time) (Metadata, error) {
	meta, err := r.Load(name)
	if err != nil {
		return Metadata{}, err
	}
	st, err := openExistingStore(r.identityStoreDir(name))
	if err != nil {
		return Metadata{}, err
	}
	if !meta.ExpiresAt.After(now) {
		return Metadata{}, store.ET1("profile-rotate", ruleProfileConfig, "ExpiresAt",
			"the profile expiry ceiling has passed; rotation cannot extend validity — recreate the profile (PROF-07, TM-15)")
	}
	successor, secret, err := st.RotateCredential(meta.CredentialID, meta.ExpiresAt, 0, now)
	if err != nil {
		return Metadata{}, err
	}
	if err := writeSecretFileAtomic(r.secretPath(name), secret); err != nil {
		// The successor exists in the store; the metadata still points at
		// the predecessor. Fail closed: revoke the successor so no
		// credential outside the file system of record survives.
		_ = st.RevokeCredential(successor.ID, meta.PrincipalID, now)
		return Metadata{}, err
	}
	meta.CredentialID = successor.ID
	meta.UpdatedAt = now.UTC()
	if err := writeMetadataFile(r.metadataPath(name), meta); err != nil {
		_ = st.RevokeCredential(successor.ID, meta.PrincipalID, now)
		return Metadata{}, err
	}
	return meta, nil
}

// openExistingStore opens a profile identity store that must already
// exist. Unlike creation paths, resolution-side operations must never
// materialise an empty store as a side effect of a refusal.
func openExistingStore(dir string) (*identity.IdentityStore, error) {
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return nil, store.ET1("profile-store", ruleProfileConfig, "Root",
			"the identity records are not present; the operation fails closed (PROF-04)")
	}
	return identity.OpenIdentityStore(dir)
}
