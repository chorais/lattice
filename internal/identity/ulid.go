// Package identity provides record-identity policy helpers (IA-01 §2).
//
// IA-01 §2.2 mandates ULID record identifiers. Identity ISSUANCE (generation)
// is an IA-01 §15 explicit non-goal of the persistence contract and remains a
// separate architecture concern; this package validates canonical ULID form
// only. It is consumed by path-layer admission policies (TA-05 D-6 AQ-1), not
// by the contract layer: the generated contract layer deliberately constrains
// identifier structure only, and identity policy lives above it.
package identity

const ulidLength = 26

// crockfordAlphabet is the canonical ULID encoding alphabet (Crockford
// Base32, uppercase). I, L, O and U are excluded to prevent misreading.
const crockfordAlphabet = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

var crockfordIndex = func() map[byte]int {
	m := make(map[byte]int, len(crockfordAlphabet))
	for i := 0; i < len(crockfordAlphabet); i++ {
		m[crockfordAlphabet[i]] = i
	}
	return m
}()

// IsULID reports whether s is a canonical ULID:
//
//   - exactly 26 characters;
//   - Crockford Base32, uppercase only. Lowercase input is rejected, never
//     normalised: Lattice posture is byte-stable stored records, and
//     case-folding at admission would silently alter record identity;
//   - the first character decodes to a value ≤ 7. The 48-bit timestamp
//     occupies the first 10 characters (50 bits); its two excess high bits
//     must be zero.
//
// The remaining 16 characters encode the 80-bit randomness exactly, so no
// further bit-structure constraint applies.
func IsULID(s string) bool {
	if len(s) != ulidLength {
		return false
	}
	for i := 0; i < len(s); i++ {
		if _, ok := crockfordIndex[s[i]]; !ok {
			return false
		}
	}
	return crockfordIndex[s[0]] <= 7
}
