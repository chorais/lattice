package tension

import (
	"fmt"
	"sort"
	"strings"
)

// The side namespace of record — closed per derivation revision r1 (TDI-D6
// derivation matrix enforcement). A side outside the namespace is a typed
// refusal at assessment time; a derivation surface cannot introduce a side
// the matrix has not declared. The understanding family completes the r1
// matrix: TDI-D6 always authorised the understanding axis (Input 6); this
// namespace makes its side family first-class alongside the relationship
// families already realised.
const (
	// Contradiction entity sides: the left and right claim of a surfaced
	// contradiction artefact (A1 contradiction model).
	SideContradictionLeft  = "contradiction:left"
	SideContradictionRight = "contradiction:right"
	// Support/opposition balance sides: the affirm family versus the oppose
	// and negation family of the governed relationship vocabulary.
	SideBalanceAffirm = "balance:affirm"
	SideBalanceOppose = "balance:oppose"
	// Confidence reversal sides: the standing (prior) confidence versus the
	// challenger (revised) confidence of one claim (A1 CE-3).
	SideReversalPrior   = "reversal:prior"
	SideReversalRevised = "reversal:revised"
	// Provenance divergence prefix: one side per declared source actor over
	// the same claim (A1 CE-7). The actor is the side discriminator — the
	// namespace member is "provenance:<actor>", and the actor may never be
	// empty (no provenance is never a side).
	SidePrefixProvenance = "provenance:"
	// Understanding divergence prefix: one side per divergence-of-record
	// over the same formation scope. The discriminator is the divergence
	// digest — the namespace member is "understanding:<divergence-digest>".
	// Every formed outcome that competes within one formation scope carries
	// its own divergence digest, so each digest is one side and the competing
	// digests are the opposing sides of the understanding axis.
	SidePrefixUnderstanding = "understanding:"
)

// ValidateSide refuses any side outside the declared namespace of record.
// Matrix enforcement is deliberate: the primitive does not trust derivation
// surfaces to widen the side vocabulary, and an unknown side can never
// silently participate in scoring.
func ValidateSide(side string) error {
	switch side {
	case SideContradictionLeft, SideContradictionRight,
		SideBalanceAffirm, SideBalanceOppose,
		SideReversalPrior, SideReversalRevised:
		return nil
	}
	if strings.HasPrefix(side, SidePrefixProvenance) {
		if actor := strings.TrimPrefix(side, SidePrefixProvenance); actor != "" {
			return nil
		}
		return fmt.Errorf("tension: side %q carries an empty provenance actor — no provenance is never a side of record", side)
	}
	if strings.HasPrefix(side, SidePrefixUnderstanding) {
		if digest := strings.TrimPrefix(side, SidePrefixUnderstanding); digest != "" {
			return nil
		}
		return fmt.Errorf("tension: side %q carries an empty understanding divergence digest — no divergence is never a side of record", side)
	}
	return fmt.Errorf("tension: side %q is outside the declared side namespace of revision %q (TDI-D6 matrix enforcement)", side, DefaultPolicy().Revision)
}

// hasContradictionSide reports whether any contribution derives from a
// contradiction entity. A contradiction contributor scope carries a band
// floor of MODERATE (TDI-D6): a surfaced conflict is never assessed below the
// band that makes it visible.
func hasContradictionSide(contribs []TensionContributor) bool {
	for _, c := range contribs {
		if strings.HasPrefix(c.Side, "contradiction:") {
			return true
		}
	}
	return false
}

// isProvenanceOnly reports whether every contribution derives from provenance
// divergence alone. A provenance-only scope carries a band ceiling of
// MODERATE (TDI-D6): provenance divergence informs, it never escalates.
func isProvenanceOnly(contribs []TensionContributor) bool {
	if len(contribs) == 0 {
		return false
	}
	for _, c := range contribs {
		if !strings.HasPrefix(c.Side, SidePrefixProvenance) {
			return false
		}
	}
	return true
}

// sideWeightSum is one side's aggregated influence magnitude.
type sideWeightSum struct {
	side string
	sum  float64
}

// sideWeightSums aggregates contributor weights per side and returns the sums
// in deterministic order: sum descending, side ascending on ties. The
// aggregation is a pure function of the contributor multiset — ordering of
// the input never matters (TIT-2).
func sideWeightSums(contribs []TensionContributor) []sideWeightSum {
	sums := map[string]float64{}
	for _, c := range contribs {
		sums[c.Side] += c.Weight
	}
	out := make([]sideWeightSum, 0, len(sums))
	for side, sum := range sums {
		out = append(out, sideWeightSum{side: side, sum: sum})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].sum != out[j].sum {
			return out[i].sum > out[j].sum
		}
		return out[i].side < out[j].side
	})
	return out
}

// dedupeContributors collapses exact contributor tuples — same record, same
// digest, same side, same weight, same driver — keeping the first occurrence
// of each. Two derivation passes may lawfully resolve the same fact twice
// (for example a lineage rule and a claim-group rule meeting on one record
// pair); the contributor set of record is the set, not the multiset.
func dedupeContributors(contribs []TensionContributor) []TensionContributor {
	seen := make(map[string]bool, len(contribs))
	out := make([]TensionContributor, 0, len(contribs))
	for _, c := range contribs {
		key := strings.Join([]string{
			c.RecordType, c.RecordID, c.Digest, c.Side, c.Driver,
			fmt.Sprintf("%v", c.Weight),
		}, "\x00")
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, c)
	}
	return out
}

// sortContributors orders the contributor set of record: RecordType,
// RecordID, Side, Driver, Digest — a total deterministic order, so identical
// contributor sets always render identical assessments and identities.
func sortContributors(contribs []TensionContributor) {
	sort.Slice(contribs, func(i, j int) bool {
		a, b := contribs[i], contribs[j]
		if a.RecordType != b.RecordType {
			return a.RecordType < b.RecordType
		}
		if a.RecordID != b.RecordID {
			return a.RecordID < b.RecordID
		}
		if a.Side != b.Side {
			return a.Side < b.Side
		}
		if a.Driver != b.Driver {
			return a.Driver < b.Driver
		}
		return a.Digest < b.Digest
	})
}
