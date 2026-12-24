package identity

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"

	"github.com/chorais/lattice/internal/store"
)

// Password hashing of record (F18-1-B): Argon2id with unique
// cryptographically random salts and versioned parameters. Passwords are
// never stored reversibly, never logged and never accepted empty. The
// encoded form is the standard PHC string format:
//
//	$argon2id$v=19$m=<KiB>,t=<time>,p=<threads>$<salt-b64>$<hash-b64>
const (
	phcAlgorithmArgon2id = "argon2id"
	phcVersionArgon2     = 19

	// passwordSaltLength is the unique per-hash salt length in bytes.
	passwordSaltLength = 16
	// passwordHashLength is the derived verifier length in bytes.
	passwordHashLength = 32
)

// PasswordParams are the versioned Argon2id work factors. Parameters are
// recorded inside every encoded hash so historical verifiers stay
// verifiable across work-factor migrations, and VerifyPassword reports
// needsRehash when a stored hash was produced under parameters weaker than
// the current of record (safe legacy-hash migration signal, F18-1-B).
type PasswordParams struct {
	MemoryKiB   uint32
	TimeCost    uint32
	Parallelism uint8
}

// Version identifies the password-hashing parameter generation of record.
// A future migration to stronger factors raises this version together with
// DefaultPasswordParams; encoded hashes carry the version that produced
// them.
const PasswordParamsVersion = 1

// DefaultPasswordParams are the production work factors of record.
// Deliberately conservative-but-modern for F18-1 foundations; raising them
// is a versioned migration, not an in-place edit.
var DefaultPasswordParams = PasswordParams{
	MemoryKiB:   64 * 1024,
	TimeCost:    3,
	Parallelism: 2,
}

// HashPassword derives an Argon2id verifier for password and returns its
// PHC encoding. Every call draws a fresh cryptographically random salt, so
// identical passwords never produce identical stored verifiers (PW-01,
// SEC-02). Empty passwords are refused fail closed. The password is never
// retained, logged or otherwise disclosed by this function.
func HashPassword(password string, params PasswordParams) (string, error) {
	if password == "" {
		return "", store.ET1("password-hash", ClassIdentityPrincipal, "Password", "password must be non-empty; empty credentials are refused fail closed")
	}
	if params.MemoryKiB == 0 || params.TimeCost == 0 || params.Parallelism == 0 {
		return "", store.ET1("password-hash", ClassIdentityPrincipal, "Params", "Argon2id work factors must be declared in full; zero-valued parameters are refused")
	}
	salt := make([]byte, passwordSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", store.ET1("password-hash", ClassIdentityPrincipal, "Salt", "cryptographically random salt generation failed: "+err.Error())
	}
	key := argon2.IDKey([]byte(password), salt, params.TimeCost, params.MemoryKiB, params.Parallelism, passwordHashLength)
	b64 := base64.RawStdEncoding
	return fmt.Sprintf("$%s$v=%d$m=%d,t=%d,p=%d$%s$%s",
		phcAlgorithmArgon2id, phcVersionArgon2, params.MemoryKiB, params.TimeCost, params.Parallelism,
		b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

// PasswordVerificationResult is the outcome of a password verification.
// Verification success and the legacy-rehash signal are separate fields:
// a correct password must never be reported as incorrect merely because
// its hash parameters are current, and the rehash requirement is
// independently reported (F18-1-B legacy migration; separation mandated
// by AUTHORITY-ECOS-F-18-F18-2-PASSWORD-VERIFICATION-CORRECTIVE-RELEASE-01).
// The zero value is fail closed: unverified, no rehash.
type PasswordVerificationResult struct {
	// Verified reports whether the presented password is correct.
	Verified bool
	// NeedsRehash reports, for a verified password, that the stored verifier
	// was produced under parameters weaker than the current of record and
	// should be migrated on next successful authentication.
	NeedsRehash bool
}

// VerifyPassword verifies password against an encoded PHC hash and reports
// the outcome as a PasswordVerificationResult. Outcomes:
//
//   - structural problems (empty password, unsupported algorithm or
//     version, malformed encoding) are typed ET-1 refusals carrying the
//     zero result — fail closed, never a silent accept;
//   - a wrong password returns ({Verified: false, NeedsRehash: false}, nil):
//     an ordinary verification failure, not a structural fault, and never
//     a rehash signal;
//   - a correct password returns ({Verified: true, NeedsRehash: <weaker
//     than current>}, nil), where NeedsRehash reports that the stored hash
//     was produced under parameters weaker than the current of record and
//     should be migrated on next successful authentication.
//
// Comparison is constant time. The password is never retained or logged.
func VerifyPassword(password, encoded string) (PasswordVerificationResult, error) {
	if password == "" {
		return PasswordVerificationResult{}, store.ET1("password-verify", ClassIdentityPrincipal, "Password", "password must be non-empty; empty credentials are refused fail closed")
	}
	params, salt, want, err := parsePHC(encoded)
	if err != nil {
		return PasswordVerificationResult{}, err
	}
	got := argon2.IDKey([]byte(password), salt, params.TimeCost, params.MemoryKiB, params.Parallelism, uint32(len(want)))
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return PasswordVerificationResult{}, nil
	}
	return PasswordVerificationResult{Verified: true, NeedsRehash: params.weakerThan(DefaultPasswordParams)}, nil
}

// weakerThan reports whether the recorded work factors are weaker than the
// current of record on any axis.
func (p PasswordParams) weakerThan(current PasswordParams) bool {
	return p.MemoryKiB < current.MemoryKiB || p.TimeCost < current.TimeCost || p.Parallelism < current.Parallelism
}

// parsePHC parses and validates an encoded Argon2id PHC hash, returning the
// recorded parameters, salt and verifier. Anything that is not exactly the
// supported format is a typed ET-1 refusal (unsupported password hash
// material is never silently accepted — SEC-01 posture).
func parsePHC(encoded string) (PasswordParams, []byte, []byte, error) {
	fields := strings.Split(encoded, "$")
	// fields[0] is empty (leading '$'); expect algorithm, version, params,
	// salt, hash — six fields total.
	if len(fields) != 6 || fields[0] != "" {
		return PasswordParams{}, nil, nil, store.ET1("password-verify", ClassIdentityPrincipal, "Encoded", "stored password verifier is not well-formed PHC material")
	}
	if fields[1] != phcAlgorithmArgon2id {
		return PasswordParams{}, nil, nil, store.ET1("password-verify", ClassIdentityPrincipal, "Encoded", "unsupported password hash algorithm "+strconv.Quote(fields[1])+"; only Argon2id of record is accepted")
	}
	var version int
	if _, err := fmt.Sscanf(fields[2], "v=%d", &version); err != nil || version != phcVersionArgon2 {
		return PasswordParams{}, nil, nil, store.ET1("password-verify", ClassIdentityPrincipal, "Encoded", "unsupported password hash version; only Argon2id v=19 is accepted")
	}
	params, err := parsePHCParams(fields[3])
	if err != nil {
		return PasswordParams{}, nil, nil, err
	}
	b64 := base64.RawStdEncoding
	salt, err := b64.DecodeString(fields[4])
	if err != nil || len(salt) == 0 {
		return PasswordParams{}, nil, nil, store.ET1("password-verify", ClassIdentityPrincipal, "Encoded", "stored password verifier salt is malformed")
	}
	want, err := b64.DecodeString(fields[5])
	if err != nil || len(want) != passwordHashLength {
		return PasswordParams{}, nil, nil, store.ET1("password-verify", ClassIdentityPrincipal, "Encoded", "stored password verifier digest is malformed")
	}
	return params, salt, want, nil
}

func parsePHCParams(field string) (PasswordParams, error) {
	var params PasswordParams
	parts := strings.Split(field, ",")
	if len(parts) != 3 {
		return params, store.ET1("password-verify", ClassIdentityPrincipal, "Encoded", "stored password verifier parameters are malformed")
	}
	parsers := []struct {
		prefix string
		dst    *uint32
	}{
		{"m=", &params.MemoryKiB},
		{"t=", &params.TimeCost},
	}
	for i, p := range parsers {
		if !strings.HasPrefix(parts[i], p.prefix) {
			return params, store.ET1("password-verify", ClassIdentityPrincipal, "Encoded", "stored password verifier parameters are malformed")
		}
		v, err := strconv.ParseUint(strings.TrimPrefix(parts[i], p.prefix), 10, 32)
		if err != nil || v == 0 {
			return params, store.ET1("password-verify", ClassIdentityPrincipal, "Encoded", "stored password verifier work factor is malformed")
		}
		*p.dst = uint32(v)
	}
	if !strings.HasPrefix(parts[2], "p=") {
		return params, store.ET1("password-verify", ClassIdentityPrincipal, "Encoded", "stored password verifier parameters are malformed")
	}
	v, err := strconv.ParseUint(strings.TrimPrefix(parts[2], "p="), 10, 8)
	if err != nil || v == 0 {
		return params, store.ET1("password-verify", ClassIdentityPrincipal, "Encoded", "stored password verifier work factor is malformed")
	}
	params.Parallelism = uint8(v)
	return params, nil
}
