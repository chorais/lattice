package profile

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/chorais/lattice/internal/identity"
	"github.com/chorais/lattice/internal/store"
)

// The credential secret file is the one case where local credential
// persistence is unavoidable: a developer test profile must present the
// same credential across local runs, and the F18-1 identity store of
// record keeps only the verifier. The file therefore holds exactly the
// reveal-once secret, is created 0600 inside a 0700 directory, and is
// refused at read time if its permissions have been loosened (CK-12).

// writeSecretFile creates the secret file exclusively with restrictive
// permissions. O_EXCL guarantees an existing secret file is never silently
// overwritten by creation.
func writeSecretFile(path, secret string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return store.ET1("profile-credential", ruleProfileConfig, "Root",
			"the credential directory is not usable: "+err.Error())
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return store.ET1("profile-credential", ruleProfileConfig, "Root",
			"the credential file could not be created exclusively: "+err.Error())
	}
	if _, err := f.WriteString(secret + "\n"); err != nil {
		f.Close()
		return store.ET1("profile-credential", ruleProfileConfig, "Root",
			"the credential file could not be written: "+err.Error())
	}
	if err := f.Close(); err != nil {
		return store.ET1("profile-credential", ruleProfileConfig, "Root",
			"the credential file could not be closed: "+err.Error())
	}
	return nil
}

// writeSecretFileAtomic replaces the secret file by writing a 0600
// temporary file in the same directory and renaming it into place, so a
// reader never observes a partially written secret and a crash never
// leaves an empty credential file.
func writeSecretFileAtomic(path, secret string) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".secret-*")
	if err != nil {
		return store.ET1("profile-credential", ruleProfileConfig, "Root",
			"the rotated credential file could not be staged: "+err.Error())
	}
	tmpName := tmp.Name()
	defer func() {
		_ = os.Remove(tmpName)
	}()
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return store.ET1("profile-credential", ruleProfileConfig, "Root",
			"the rotated credential file could not be restricted: "+err.Error())
	}
	if _, err := tmp.WriteString(secret + "\n"); err != nil {
		tmp.Close()
		return store.ET1("profile-credential", ruleProfileConfig, "Root",
			"the rotated credential file could not be written: "+err.Error())
	}
	if err := tmp.Close(); err != nil {
		return store.ET1("profile-credential", ruleProfileConfig, "Root",
			"the rotated credential file could not be closed: "+err.Error())
	}
	if err := os.Rename(tmpName, path); err != nil {
		return store.ET1("profile-credential", ruleProfileConfig, "Root",
			"the rotated credential file could not be installed: "+err.Error())
	}
	return nil
}

// readSecretFile reads the profile credential secret, refusing a missing,
// empty, malformed or over-permissive file (CK-12, PROF-05 posture).
func readSecretFile(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", store.ET1("profile-resolve", ruleProfileConfig, "Credential",
				"the credential material of the profile is not present; resolution fails closed (PROF-04)")
		}
		return "", store.ET1("profile-resolve", ruleProfileConfig, "Credential",
			"the credential material of the profile is not readable: "+err.Error())
	}
	if info.Mode().Perm()&0o077 != 0 {
		return "", store.ET1("profile-resolve", ruleProfileConfig, "Credential",
			"the credential file permissions are too open; credential material must be owner-only (CK-12, CI-SEC-05 posture)")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", store.ET1("profile-resolve", ruleProfileConfig, "Credential",
			"the credential material of the profile is not readable: "+err.Error())
	}
	secret := strings.TrimSpace(string(raw))
	if !strings.HasPrefix(secret, identity.SecretPrefix) || len(secret) <= len(identity.SecretPrefix) {
		return "", store.ET1("profile-resolve", ruleProfileConfig, "Credential",
			"the credential material of the profile is malformed; resolution fails closed (NEG-02)")
	}
	return secret, nil
}

// writeMetadataFile writes the non-secret metadata record with
// restrictive permissions.
func writeMetadataFile(path string, meta Metadata) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return store.ET1("profile-metadata", ruleProfileConfig, "Root",
			"the profile directory is not usable: "+err.Error())
	}
	raw, err := marshalMetadata(meta)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return store.ET1("profile-metadata", ruleProfileConfig, "Root",
			"the profile metadata could not be written: "+err.Error())
	}
	return nil
}
