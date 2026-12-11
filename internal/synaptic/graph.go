// graph.go — Stage 4 of the Synaptic pipeline: deduplication and conflict
// classification over the existing relationship graph of record
// (AUTHORITY-ECOS-F-17-WS-G-SERVICE-REALISATION-IMPLEMENTATION-05 Stage 3;
// A1 Part I edge cases CE-1..CE-8).
//
// Determinism posture: the classifier is a pure function of the submission,
// the canonical predicate resolution and the in-memory graph view loaded at
// Open (updated after every persist within a batch, so a mass import sees its
// own earlier records — CE-8). Comparison keys are declared, never inferred:
// participants compare as an unordered set of {class, identifier} pairs, types
// compare as canonical vocabulary members, confidence compares as declared
// decimals, provenance compares as declared source actors.
package synaptic

import (
	"fmt"
	"sort"
	"strings"

	gen "github.com/chorais/lattice/internal/contract/gen"
)

// classifyAgainstGraph classifies the submission against the existing
// relationship graph. It returns:
//
//	duplicateID       — exact-duplicate existing relationship (DUPLICATE RECORDED)
//	conflicts         — surfaced conflicts (escalation envelope)
//	temporalDistinct  — disjoint declared windows over the same claim (CE-4)
//	revisionID        — existing same-claim relationship (revision candidate)
func (p *Pipeline) classifyAgainstGraph(sub Submission, canonical string, known bool) (duplicateID string, conflicts []Conflict, temporalDistinct bool, revisionID string, err error) {
	subParticipants := submissionParticipantSet(sub)

	// Lifecycle-rung reduction (F3-FC1 posture): the candidate, assertion and
	// accepted records of one claim chain are ONE claim at three lifecycle
	// rungs, not three competing claims. Conflict classification therefore
	// runs against the authoritative Accepted rung of a claim when one exists;
	// lower rungs of the same claim are never separately contradicted, so a
	// single conflict surfaces exactly one contradiction entity of record.
	acceptedClaims := map[string]bool{}
	for _, entry := range p.graph {
		if entry.Rel.RelationshipAcceptanceState == RungAccepted {
			acceptedClaims[claimKey(entry.Rel)] = true
		}
	}

	for _, entry := range p.graph {
		rel := entry.Rel
		if rel.RelationshipAcceptanceState != RungAccepted && acceptedClaims[claimKey(rel)] {
			// A lower lifecycle rung of a claim whose Accepted record stands in
			// the graph: the accepted record speaks for the claim.
			continue
		}

		// Submitter-declared contradiction (rule R-C1): the submission
		// declares conflict with an existing relationship by identifier.
		// Surfaced regardless of participant overlap; never silently
		// dropped (F:3 §11).
		declared := false
		for _, dc := range sub.DeclaredContradicts {
			if dc == rel.Id {
				declared = true
			}
		}
		if declared {
			conflicts = append(conflicts, Conflict{
				Type:       ConflictSemantic,
				Severity:   conflictSeverity(rel),
				ExistingID: rel.Id,
				Explanation: fmt.Sprintf(
					"submitter-declared contradiction with existing relationship %s (rule R-C1): both claims are retained and governance classification is required — conflict is surfaced, never suppressed (F:3 §11; WSG-SYNP4)",
					rel.Id),
			})
			continue
		}

		// Participant-set comparison (unordered).
		existing := relationshipParticipantSet(rel)
		if !participantSetsEqual(subParticipants, existing) {
			continue
		}

		existingType := strings.TrimSpace(rel.Type)
		if known && existingType == canonical {
			// Same claim (same participants, same canonical type).
			sameActor := provenanceString(rel, "source_actor") == sub.SourceActor

			// Temporal distinction (A1 CE-4): disjoint declared validity
			// windows over the same claim are temporally distinct claims,
			// not contradictions. Requires BOTH sides to declare a window;
			// an absent window never implies one.
			distinct, err := temporallyDistinct(rel, sub)
			if err != nil {
				return "", nil, false, "", err
			}
			if distinct {
				temporalDistinct = true
				continue
			}

			if !sameActor {
				// CE-7 provenance conflict: identical claim, different
				// declared source actors. Both records retained, no
				// provenance collapse.
				conflicts = append(conflicts, Conflict{
					Type:       ConflictSource,
					Severity:   conflictSeverity(rel),
					ExistingID: rel.Id,
					Explanation: fmt.Sprintf(
						"provenance conflict: an existing relationship %s of the same type over the same participants carries declared source actor %q while this submission declares %q — provenance chains are retained in full, no provenance collapse (A1 CE-7)",
						rel.Id, provenanceString(rel, "source_actor"), sub.SourceActor),
				})
				continue
			}

			existingConf, err := parseConfidence(rel.Confidence)
			if err != nil {
				// An existing record whose declared confidence does not
				// parse is not silently coerced into a comparison bucket —
				// the pair enters review for a human decision.
				revisionID = rel.Id
				continue
			}
			newConf, _ := parseConfidence(sub.Confidence)
			delta := existingConf - newConf
			if delta < 0 {
				delta = -delta
			}
			switch {
			case delta < ExactDuplicateDelta:
				// Exact duplicate (Stage 3 deduplication): same claim,
				// same actor, equivalent declared confidence.
				duplicateID = rel.Id
			case delta >= ReversalDelta:
				// CE-3 confidence reversal: existing confidence materially
				// contradicted by new declared confidence. Escalation;
				// confidence history preserved, never overwritten.
				conflicts = append(conflicts, Conflict{
					Type:       ConflictSource,
					Severity:   "high",
					ExistingID: rel.Id,
					Explanation: fmt.Sprintf(
						"confidence reversal: existing relationship %s carries declared confidence %.2f while this submission declares %.2f (delta %.2f at or above the reversal delta %.2f of %s) — governance review is invoked and the confidence history of both records is preserved, never overwritten (A1 CE-3)",
						rel.Id, existingConf, newConf, delta, ReversalDelta, PolicyOfRecord),
				})
			default:
				// Revision candidate: new declared evidence or confidence
				// about an existing claim. The successor enters review; the
				// existing record is never overwritten (ADR-0118 D-7/D-8).
				if revisionID == "" {
					revisionID = rel.Id
				}
			}
			continue
		}

		if known && crossesFamilyBoundaries(canonical, existingType) {
			// A1 CE-2 / CE-5: explicit negation pair (Logical) or
			// support/oppose family crossing (Semantic) over the same
			// participants.
			conflictType := ConflictSemantic
			if NegationOf(canonical, existingType) {
				conflictType = ConflictLogical
			}
			conflicts = append(conflicts, Conflict{
				Type:       conflictType,
				Severity:   conflictSeverity(rel),
				ExistingID: rel.Id,
				Explanation: fmt.Sprintf(
					"%s conflict: this submission declares %q while existing relationship %s over the same participants declares %q — competing claims are both retained, conflict surfaced, governance classification required (A1 CE-2/CE-5; no silent winner, no last-writer-wins)",
					strings.ToLower(conflictType), canonical, rel.Id, existingType),
			})
			continue
		}

		if known && existingType != canonical {
			// Similar match: same participants, different (non-conflicting)
			// type — ambiguity about the meaning of the connection. Enters
			// review as a revision candidate (Stage 3 similar match), never
			// auto-accepted over an existing interpretation.
			if revisionID == "" {
				revisionID = rel.Id
			}
		}
	}

	// Deterministic conflict order (sorted by existing id, then type) so
	// batch evidence is stable across runs.
	sort.SliceStable(conflicts, func(i, j int) bool {
		if conflicts[i].ExistingID != conflicts[j].ExistingID {
			return conflicts[i].ExistingID < conflicts[j].ExistingID
		}
		return conflicts[i].Type < conflicts[j].Type
	})
	return duplicateID, conflicts, temporalDistinct, revisionID, nil
}

// conflictSeverity assigns the declared severity of a conflict: high when the
// existing counterparty stands at the Accepted rung (an accepted meaning is
// being challenged), medium otherwise.
func conflictSeverity(rel gen.Relationship) string {
	if rel.RelationshipAcceptanceState == RungAccepted {
		return "high"
	}
	return "medium"
}

// submissionParticipantSet renders the submission's participant set as the
// unordered comparison key of record.
func submissionParticipantSet(sub Submission) []string {
	return []string{
		strings.ToLower(sub.SubjectClass) + "|" + sub.Subject,
		strings.ToLower(sub.ObjectClass) + "|" + sub.Object,
	}
}

// relationshipParticipantSet renders an existing relationship's participant
// set as the same comparison key.
func relationshipParticipantSet(rel gen.Relationship) []string {
	out := make([]string, 0, len(rel.Participants))
	for _, pr := range rel.Participants {
		out = append(out, strings.ToLower(pr.TargetClass)+"|"+pr.Identifier)
	}
	sort.Strings(out)
	return out
}

func participantSetsEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	as := append([]string(nil), a...)
	bs := append([]string(nil), b...)
	sort.Strings(as)
	sort.Strings(bs)
	for i := range as {
		if as[i] != bs[i] {
			return false
		}
	}
	return true
}

// temporallyDistinct implements the A1 CE-4 rule: two claims of the same type
// over the same participants are temporally distinct — not contradictory —
// when both declare validity windows that do not overlap. Window absence never
// implies a window: if either side declares no window the pair is NOT
// temporally distinct and falls through to the ordinary claim comparison.
func temporallyDistinct(rel gen.Relationship, sub Submission) (bool, error) {
	eFrom, eTo := relWindow(rel)
	if eFrom == "" || eTo == "" || sub.EffectiveFrom == "" || sub.EffectiveTo == "" {
		return false, nil
	}
	// Windows are ISO-8601 dates of record; disjoint when one ends strictly
	// before the other begins. Lexicographic comparison is exact for the
	// declared date form; a non-comparable window is a typed failure, never
	// a silent mismatch.
	for _, w := range []struct{ from, to string }{{eFrom, eTo}, {sub.EffectiveFrom, sub.EffectiveTo}} {
		if w.from > w.to {
			return false, fmt.Errorf("invalid temporal window: declared from %q is after declared to %q — the window is not a valid validity interval", w.from, w.to)
		}
	}
	return eTo < sub.EffectiveFrom || sub.EffectiveTo < eFrom, nil
}

// claimKey is the claim identity of record for lifecycle-rung reduction: the
// declared type and the unordered participant set of a relationship record.
// All rungs of one claim chain share it.
func claimKey(rel gen.Relationship) string {
	parts := relationshipParticipantSet(rel)
	return strings.ToLower(strings.TrimSpace(rel.Type)) + "#" + strings.Join(parts, ";")
}

// relWindow reads an existing relationship's declared validity window. The
// declared carriage of the submission fields is Provenance
// (effective_from / effective_to); a Metadata declaration takes precedence
// when present. Window absence never implies a window (A1 CE-4).
func relWindow(rel gen.Relationship) (from, to string) {
	from, to = provenanceString(rel, "effective_from"), provenanceString(rel, "effective_to")
	if rel.Metadata != nil {
		if v, ok := rel.Metadata["effective_from"].(string); ok {
			from = v
		}
		if v, ok := rel.Metadata["effective_to"].(string); ok {
			to = v
		}
	}
	return from, to
}

// provenanceString reads a declared provenance field from an existing record.
func provenanceString(rel gen.Relationship, key string) string {
	if rel.Provenance == nil {
		return ""
	}
	if v, ok := rel.Provenance[key].(string); ok {
		return v
	}
	return ""
}
