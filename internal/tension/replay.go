package tension

import (
	"fmt"
	"strconv"
	"strings"
)

// ReplayReport is the R1 Deterministic Recompute evidence of one replay: the
// pinned assessment, the recomputed assessment, and the per-field match
// posture. Replay is evidence, never repair — a divergence is disclosed, never
// silently reconciled (the runtime divergence posture of record).
type ReplayReport struct {
	// Pinned is the assessment under replay.
	Pinned TensionAssessment
	// Replayed is the deterministic recomputation from the pinned
	// assessment's contributor set.
	Replayed TensionAssessment
	// IdentityMatch / ScoreMatch / BandMatch report the accepted-variance-
	// none posture per field: equivalent inputs must produce equivalent
	// outputs (TIT-3). Any false is a divergence of record.
	IdentityMatch bool
	ScoreMatch    bool
	BandMatch     bool
	// Divergences are the disclosed divergence lines — empty exactly when
	// the replay matches.
	Divergences []string
}

// Match reports whether the replay carries zero divergence.
func (r ReplayReport) Match() bool { return len(r.Divergences) == 0 }

// Replay realises R1 Deterministic Recompute: the pinned assessment's
// contributor set is re-assessed under the declared policy and compared field
// by field. The recomputation reuses Assess — replay is the same derivation,
// never a second implementation of it.
func Replay(policy Policy, pinned TensionAssessment) (ReplayReport, error) {
	replayed, err := Assess(policy, TensionSignal{
		Scope:        pinned.Scope,
		Axis:         pinned.Axis,
		Contributors: pinned.Contributors,
	})
	if err != nil {
		return ReplayReport{}, fmt.Errorf("tension: replay of scope %q failed closed: %w", pinned.Scope, err)
	}

	report := ReplayReport{
		Pinned:        pinned,
		Replayed:      replayed,
		IdentityMatch: pinned.Identity == replayed.Identity,
		ScoreMatch:    pinned.Score == replayed.Score,
		BandMatch:     pinned.Band == replayed.Band,
	}
	if pinned.Revision != replayed.Revision {
		report.Divergences = append(report.Divergences, fmt.Sprintf(
			"revision divergence: pinned %q, replayed %q — derivation revision participation of record (TDI-D1)",
			pinned.Revision, replayed.Revision))
	}
	if !report.IdentityMatch {
		report.Divergences = append(report.Divergences, fmt.Sprintf(
			"identity divergence: pinned %s, replayed %s — acceptable variance is none (TIT-3)",
			pinned.Identity, replayed.Identity))
	}
	if !report.ScoreMatch {
		report.Divergences = append(report.Divergences, fmt.Sprintf(
			"score divergence: pinned %v, replayed %v — acceptable variance is none (TIT-3)",
			pinned.Score, replayed.Score))
	}
	if !report.BandMatch {
		report.Divergences = append(report.Divergences, fmt.Sprintf(
			"band divergence: pinned %s, replayed %s — acceptable variance is none (TIT-3)",
			pinned.Band, replayed.Band))
	}
	return report, nil
}

// Witness renders the R2 Witnessed Disclosure of an assessment: a
// deterministic, human-readable disclosure carrying the full derivation
// witness — revision, scope, axis, band, score, identity and every
// contributor's record, digest, side, weight and driver. Two disclosures of
// equivalent assessments are byte-identical.
func Witness(a TensionAssessment) string {
	var b strings.Builder
	fmt.Fprintf(&b, "tension-witness revision=%s scope=%s axis=%s band=%s score=%s identity=%s\n",
		a.Revision, a.Scope, a.Axis, a.Band,
		strconv.FormatFloat(float64(a.Score), 'f', -1, 64), a.Identity)
	for _, c := range a.Contributors {
		fmt.Fprintf(&b, "  contributor record=%s/%s digest=%s side=%s weight=%s driver=%s\n",
			c.RecordType, c.RecordID, c.Digest, c.Side,
			strconv.FormatFloat(c.Weight, 'f', -1, 64), c.Driver)
	}
	return b.String()
}
