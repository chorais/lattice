// Shared derivation helpers of the generation package: the digest-line
// convention (identical to the perspective and lens runtime convention) and
// the non-empty floor used across the RS-7/RS-8 refusals.
package generation

import (
	"strings"
)

// trimNonEmpty reports whether s carries non-whitespace content.
func trimNonEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}

// writeDigestLine writes one canonical digest line: key, NUL, value, NUL —
// the same convention the perspective (RS-3/RS-4) and lens (RS-5/RS-6)
// runtimes use, so generation digests derive identically.
func writeDigestLine(h interface{ Write([]byte) (int, error) }, key, value string) {
	_, _ = h.Write([]byte(key))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(value))
	_, _ = h.Write([]byte{0})
}
