// Shared deterministic helpers for the discovery pipeline.
package discovery

import (
	"crypto/sha256"
	"encoding/hex"

	gen "github.com/chorais/lattice/internal/contract/gen"
	"github.com/chorais/lattice/internal/store"
)

// sha256Hex hex-encodes the SHA-256 of the document.
func sha256Hex(doc []byte) string {
	sum := sha256.Sum256(doc)
	return hex.EncodeToString(sum[:])
}

// refStrings renders record references as canonical `Class/ID` strings. The
// slice is never nil: an empty result set renders as `[]` (a sequence,
// never null).
func refStrings(refs []store.RecordRef) []string {
	out := []string{}
	for _, r := range refs {
		out = append(out, r.String())
	}
	return out
}

// firstViolation renders the first layer-1 validation violation, if any.
func firstViolation(violations []gen.ValidationViolation) string {
	if len(violations) == 0 {
		return "no violation detail"
	}
	return violations[0].Error()
}
