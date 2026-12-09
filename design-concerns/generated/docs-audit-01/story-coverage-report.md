# Lattice story coverage report

- Audit: `DOCS-AUDIT-01` (first formal audit).
- Audit date: `2026-12-09`.
- Evidence: [story inventory](../docs-discover-03/discovered-stories.json), [interview candidates](../docs-discover-03/interview-candidates.json).

## Observations

1. **Nine story records, all Candidate; zero complete narratives.** The
   required minimum of 3 stories per major concept is unmet for every concept
   in the inventory.
2. **Quality split.** Seven preserved titles (`story-confidence-is-not-truth`,
   `story-strongly-supported-mistake`, `story-growing-confidence`,
   `story-architect-and-operator`, `story-executive-and-researcher`,
   `story-same-facts-different-conclusions`, `story-two-architects-disagree`)
   have single-concept `related` lists and null
   scenario/conflict/resolution fields.
3. **Two evidence-backed candidates.** `story-lrv-golden-refusals` (6 related
   concepts) and `story-lrv-adversarial-inducement` (5 related concepts) have
   scenario and conflict fields populated from captured LRV test evidence;
   both still lack resolution fields. Sixteen example-evidence records back
   the collection (8 preserved + 8 new).
4. **Authority gap.** The LRV-S10 run has no corresponding AUTHORITY record in
   Chorais; the governance outcome of the run backing the two LRV stories is
   Unknown. The stories are recorded as observed-case Candidates, not
   ratified case studies.
5. **Stories without concepts / duplicates.** No orphan stories detected
   (every story has at least one related concept); no duplicate narratives
   detected. The shared Two Architects Disagree format example remains
   non-authoritative and is not double-counted.

## Risks

- **HIGH**: zero complete narratives means no concept meets the 3-story
  minimum; story-driven navigation and publication usefulness cannot be
  claimed.
- **MEDIUM**: the two LRV stories rest on a run whose authority status is
  Unknown; promoting them without a recorded authority act would be a
  truthfulness violation.
- **LOW**: the seven title-only stories risk becoming permanent placeholders
  if they are not either evidenced or explicitly retired.

## Recommendations

1. Record a resolution and an authority decision for LRV-S10 (or explicitly
   mark the run unratified in the story records) before generating story
   pages that present it as an observed case.
2. Route the seven title-only stories to docs-interview with source-owner
   witnesses, or record their retirement.
3. Track stories-per-concept as the headline narrative metric for the next
   audit; currently the maximum is 1 (title-only records) and 2 concepts per
   evidence-backed story.
