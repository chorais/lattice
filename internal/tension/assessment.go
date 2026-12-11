package tension

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Assess derives the TensionAssessment of record for one signal — the pure
// deterministic core of the primitive (TI-2). Assess consumes no wall clock,
// no randomness, no environment state and no provider interaction: the output
// is a pure function of (policy, signal).
//
// Assessment posture of record (TDI-D1/D4/D6/D7, accepted without amendment):
//
//   - scoring: the two largest side weight-sums W1, W2 of the scope yield
//     score = 2*W2/(W1+W2) * min(1, (W1+W2)/2); a scope with fewer than two
//     distinct sides carries no unresolved opposing influence and scores 0.
//   - banding: BandFor over the score, then the TDI-D6 adjustments — a
//     contradiction contributor scope carries a band floor of MODERATE, a
//     provenance-only scope a band ceiling of MODERATE. The adjustments are
//     band-level: the score itself is never altered by them.
//   - identity: sha256 over revision, scope, axis and the sorted, deduplicated
//     contributor set — content-scoped, revision-participating, ordering-
//     invariant. No serial identities exist.
//   - fail-closed validation: an unknown side, an unknown driver, a weight
//     outside (0, 1] or an empty required field is a typed refusal, never a
//     silent coercion.
func Assess(policy Policy, sig TensionSignal) (TensionAssessment, error) {
	if strings.TrimSpace(policy.Revision) == "" {
		return TensionAssessment{}, fmt.Errorf("tension: assessment policy carries no derivation revision — revision participation is a contract requirement of record (TDI-D1)")
	}
	if strings.TrimSpace(sig.Scope) == "" {
		return TensionAssessment{}, fmt.Errorf("tension: signal carries an empty scope — scope is the assessment identity anchor of record")
	}
	if strings.TrimSpace(sig.Axis) == "" {
		return TensionAssessment{}, fmt.Errorf("tension: signal %q carries an empty axis — the taxonomy axis of record is declared, never inferred", sig.Scope)
	}
	if len(sig.Contributors) == 0 {
		return TensionAssessment{}, fmt.Errorf("tension: signal %q declares no contributors — an empty contributor set is not an assessment, it is nothing", sig.Scope)
	}
	for i, c := range sig.Contributors {
		if err := validateContributor(c); err != nil {
			return TensionAssessment{}, fmt.Errorf("tension: signal %q contributor [%d]: %w", sig.Scope, i, err)
		}
	}

	contribs := dedupeContributors(sig.Contributors)
	sortContributors(contribs)

	// — Scoring of record.
	score := scoreOf(contribs)

	// — Banding of record: the declared mapping, then the TDI-D6 floor and
	// ceiling adjustments. Band-level only — the score stands as derived.
	band := BandFor(score)
	if hasContradictionSide(contribs) {
		band = bandFloor(band, BandModerate)
	}
	if isProvenanceOnly(contribs) {
		band = bandCeiling(band, BandModerate)
	}

	// — Drivers of record: the distinct derivation drivers, sorted.
	drivers := distinctDrivers(contribs)

	return TensionAssessment{
		Revision:     policy.Revision,
		Scope:        sig.Scope,
		Axis:         sig.Axis,
		Score:        score,
		Band:         band,
		Identity:     identityOf(policy, sig, contribs),
		Contributors: contribs,
		Drivers:      drivers,
	}, nil
}

// validateContributor refuses any contributor outside the declared contract:
// every field required and non-empty, side within the namespace, driver
// within the closed set, weight within (0, 1].
func validateContributor(c TensionContributor) error {
	for field, v := range map[string]string{
		"RecordType": c.RecordType,
		"RecordID":   c.RecordID,
		"Digest":     c.Digest,
		"Side":       c.Side,
		"Driver":     c.Driver,
	} {
		if strings.TrimSpace(v) == "" {
			return fmt.Errorf("%s is required — a contributor without %s is not a fact about a record of record", field, field)
		}
	}
	if err := ValidateSide(c.Side); err != nil {
		return err
	}
	if !driverOfRecord(c.Driver) {
		return fmt.Errorf("driver %q is outside the closed derivation-driver set of record (TDI-D6)", c.Driver)
	}
	if c.Weight <= 0 || c.Weight > 1 {
		return fmt.Errorf("weight %v is outside the declared range (0.0, 1.0]", c.Weight)
	}
	return nil
}

// scoreOf derives the score of record over the contributor set:
//
//	score = 2*W2/(W1+W2) * min(1, (W1+W2)/2)
//
// where W1, W2 are the two largest side weight-sums. The first factor is the
// balance of unresolved opposition between the leading sides; the second
// factors in the overall magnitude of the opposing influence. Fewer than two
// distinct sides — agreement, however loud — is not tension: score 0.
func scoreOf(contribs []TensionContributor) TensionScore {
	sums := sideWeightSums(contribs)
	if len(sums) < 2 {
		return 0
	}
	w1, w2 := sums[0].sum, sums[1].sum
	total := w1 + w2
	if total <= 0 {
		return 0
	}
	score := (2 * w2 / total) * math.Min(1, total/2)
	if score < 0 {
		score = 0
	}
	if score > 1 {
		score = 1
	}
	return TensionScore(score)
}

// distinctDrivers renders the sorted distinct derivation drivers of the
// contributor set.
func distinctDrivers(contribs []TensionContributor) []string {
	seen := map[string]bool{}
	out := make([]string, 0, 4)
	for _, c := range contribs {
		if !seen[c.Driver] {
			seen[c.Driver] = true
			out = append(out, c.Driver)
		}
	}
	sortStrings(out)
	return out
}

// identityOf derives the content-scoped identity of record: sha256 over the
// derivation revision, the scope, the axis and the sorted contributor set
// (recordType, recordID, digest, side, weight — weight rendered at full
// decimal precision so identity participates in every weight digit).
// Revision participation is deliberate: a derivation-revision change is a
// change of record, not a silent re-interpretation (TDI-D1).
func identityOf(policy Policy, sig TensionSignal, contribs []TensionContributor) string {
	parts := make([]string, 0, 5*len(contribs)+3)
	parts = append(parts, policy.Revision, sig.Scope, sig.Axis)
	for _, c := range contribs {
		parts = append(parts,
			c.RecordType, c.RecordID, c.Digest, c.Side,
			strconv.FormatFloat(c.Weight, 'f', -1, 64))
	}
	sum := sha256.Sum256([]byte(strings.Join(parts, "\x00")))
	return hex.EncodeToString(sum[:])
}

// sortStrings is a tiny local helper so assessment.go need not import sort
// twice alongside derive.go's package-level use.
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
