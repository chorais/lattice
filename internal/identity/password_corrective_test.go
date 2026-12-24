package identity

// Corrective test matrix PWX-01..PWX-10
// (AUTHORITY-ECOS-F-18-F18-2-PASSWORD-VERIFICATION-CORRECTIVE-RELEASE-01 §5).
// The pre-corrective F18-1 password tests (PW-02/03/04) hashed with reduced
// work factors, which masked the verification/rehash conflation in
// VerifyPassword. This population pins the corrected contract at the
// production-default work factors of record; no reduced-work-factor
// substitution is used as sole evidence for production-default correctness.

import (
	"testing"

	"github.com/chorais/lattice/internal/store"
)

// PWX-01 · Correct password, default parameters.
func TestPWX01CorrectPasswordDefaultParams(t *testing.T) {
	encoded, err := HashPassword("pwx01-passphrase", DefaultPasswordParams)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	res, err := VerifyPassword("pwx01-passphrase", encoded)
	if err != nil || !res.Verified {
		t.Fatalf("correct password under production defaults must verify: %+v %v", res, err)
	}
}

// PWX-02 · Incorrect password, default parameters.
func TestPWX02IncorrectPasswordDefaultParams(t *testing.T) {
	encoded, err := HashPassword("pwx02-passphrase", DefaultPasswordParams)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	res, err := VerifyPassword("not-the-passphrase", encoded)
	if err != nil || res.Verified {
		t.Fatalf("incorrect password under production defaults must fail: %+v %v", res, err)
	}
	if res.NeedsRehash {
		t.Fatal("a failed verification must not signal rehash")
	}
}

// PWX-03 · Correct password, weaker legacy parameters.
func TestPWX03CorrectPasswordWeakerLegacyParams(t *testing.T) {
	low := PasswordParams{MemoryKiB: 8 * 1024, TimeCost: 1, Parallelism: 1}
	encoded, err := HashPassword("pwx03-passphrase", low)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	res, err := VerifyPassword("pwx03-passphrase", encoded)
	if err != nil || !res.Verified {
		t.Fatalf("correct password under weaker legacy parameters must verify: %+v %v", res, err)
	}
}

// PWX-04 · Incorrect password, weaker legacy parameters.
func TestPWX04IncorrectPasswordWeakerLegacyParams(t *testing.T) {
	low := PasswordParams{MemoryKiB: 8 * 1024, TimeCost: 1, Parallelism: 1}
	encoded, err := HashPassword("pwx04-passphrase", low)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	res, err := VerifyPassword("not-the-passphrase", encoded)
	if err != nil || res.Verified {
		t.Fatalf("incorrect password under weaker legacy parameters must fail: %+v %v", res, err)
	}
	if res.NeedsRehash {
		t.Fatal("a failed verification must not signal rehash")
	}
}

// PWX-05 · Correct password, current parameters, no rehash.
func TestPWX05CorrectPasswordCurrentParamsNoRehash(t *testing.T) {
	encoded, err := HashPassword("pwx05-passphrase", DefaultPasswordParams)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	res, err := VerifyPassword("pwx05-passphrase", encoded)
	if err != nil || !res.Verified || res.NeedsRehash {
		t.Fatalf("a current-params correct password must verify without rehash: %+v %v", res, err)
	}
}

// PWX-06 · Correct password, weaker parameters, rehash required.
func TestPWX06CorrectPasswordWeakerParamsRehashRequired(t *testing.T) {
	low := PasswordParams{MemoryKiB: 8 * 1024, TimeCost: 1, Parallelism: 1}
	encoded, err := HashPassword("pwx06-passphrase", low)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	res, err := VerifyPassword("pwx06-passphrase", encoded)
	if err != nil || !res.Verified || !res.NeedsRehash {
		t.Fatalf("a weaker-params correct password must verify with rehash required: %+v %v", res, err)
	}
}

// PWX-07 · Malformed PHC verifier rejected.
func TestPWX07MalformedPHCVerifierRejected(t *testing.T) {
	for _, bad := range []string{
		"not-phc-material",
		"$argon2id$v=19$m=8192,t=1$AAAA$AAAA",  // missing p axis
		"$argon2id$v=19$m=8192,t=1,p=1$AAAA",   // missing digest
		"$argon2id$v=19$m=0,t=1,p=1$AAAA$AAAA", // zero work factor
		"",                                     // empty material
	} {
		res, err := VerifyPassword("parameter-probe", bad)
		if err == nil || !store.IsET1(err) {
			t.Fatalf("malformed verifier %q must refuse fail closed, got %v", bad, err)
		}
		if res.Verified || res.NeedsRehash {
			t.Fatalf("malformed verifier %q must produce the zero fail-closed result, got %+v", bad, res)
		}
	}
}

// PWX-08 · Unsupported algorithm/version rejected.
func TestPWX08UnsupportedAlgorithmVersionRejected(t *testing.T) {
	for _, bad := range []string{
		"$argon2i$v=19$m=8192,t=1,p=1$AAAA$AAAA",
		"$argon2id$v=18$m=8192,t=1,p=1$AAAA$AAAA",
		"$bcrypt$v=19$m=8192,t=1,p=1$AAAA$AAAA",
	} {
		res, err := VerifyPassword("parameter-probe", bad)
		if err == nil || !store.IsET1(err) {
			t.Fatalf("unsupported verifier %q must refuse fail closed, got %v", bad, err)
		}
		if res.Verified || res.NeedsRehash {
			t.Fatalf("unsupported verifier %q must produce the zero fail-closed result, got %+v", bad, res)
		}
	}
}

// PWX-09 · Password reset invalidates previous verifier.
func TestPWX09PasswordResetInvalidatesPreviousVerifier(t *testing.T) {
	old, err := HashPassword("pwx09-old", DefaultPasswordParams)
	if err != nil {
		t.Fatalf("hash old: %v", err)
	}
	fresh, err := HashPassword("pwx09-new", DefaultPasswordParams)
	if err != nil {
		t.Fatalf("hash new: %v", err)
	}
	if res, _ := VerifyPassword("pwx09-old", fresh); res.Verified {
		t.Fatal("the pre-reset password must not verify against the reset verifier")
	}
	if res, _ := VerifyPassword("pwx09-new", fresh); !res.Verified {
		t.Fatal("the reset password must verify against the reset verifier")
	}
	if old == fresh {
		t.Fatal("reset verifiers must differ: unique salts are mandatory (PW-01)")
	}
	// The superseded verifier remains structurally intact and the old
	// password still verifies against its own material — reset invalidates
	// by replacement, not by corruption.
	if res, err := VerifyPassword("pwx09-old", old); err != nil || !res.Verified {
		t.Fatalf("the old password must still verify against its own superseded verifier: %+v %v", res, err)
	}
}

// PWX-10 · Reset password verifies under current parameters.
func TestPWX10ResetPasswordVerifiesUnderCurrentParams(t *testing.T) {
	encoded, err := HashPassword("pwx10-reset", DefaultPasswordParams)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	res, err := VerifyPassword("pwx10-reset", encoded)
	if err != nil || !res.Verified {
		t.Fatalf("the reset password must verify under current parameters: %+v %v", res, err)
	}
	if res.NeedsRehash {
		t.Fatal("a current-params verifier must not signal rehash")
	}
}
