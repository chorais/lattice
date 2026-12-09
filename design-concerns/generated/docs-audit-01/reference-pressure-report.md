# Lattice reference pressure report

- Audit: `DOCS-AUDIT-01` (first formal audit).
- Audit date: `2026-12-09`.
- Evidence: [reference inventory](../docs-discover-03/discovered-reference-surfaces.json), page/word distribution of the current generated site build.

## Observations

1. **Concepts remain primary.** Generated page density: concepts 59 pages /
   ~978 words average; reference 44 pages / ~709 words average; patterns 28 /
   ~810; journeys 18 / ~939; stories 10 / ~875. Concept pages are the largest
   and most numerous content type.
2. **Reference inventory grew fastest** (25 -> 43 surfaces, +72%) versus
   concepts (+53%), reflecting WS-B..WS-E implementation work. 39 of 43
   surfaces are Implemented; 4 are Recorded.
3. **Implementation bias is not detected.** Reference pages describe bounded
   internal APIs, CLIs, schemas and registers with capability boundaries
   (e.g. "No remote registry consultation or federation; plugins:// has no
   local realised authority"). Internal Go APIs are labelled as internal, not
   a public SDK.
4. **Evidence corpus dominance is by design.** The evidence/ section (2,144
   source pages) dwarfs all content sections; it is the traceability corpus
   required by the generation contract, not reference inflation.
5. **Unestablished categories are under-surfaced.** The nine unestablished
   reference categories — including the two **Not Started (Future
   Direction)** WS-F/WS-S records — appear in gap/evidence records but are
   not rendered on the reference index page itself.

## Risks

- **LOW**: as WS-F/WS-S and LRV tooling land, the reference inventory could
  outgrow concept coverage; the ratio (concepts 58 vs surfaces 43) should be
  watched, though the current direction is healthy.
- **LOW**: readers of the reference index cannot currently see which
  categories are Not Started/Unknown without visiting the gap register; a
  surfaced "unestablished categories" section would improve truthfulness at
  a glance.

## Recommendations

1. Keep concept-primary page density as a release metric; re-run this
   pressure check after WS-F/WS-S discovery passes.
2. Surface the nine unestablished reference categories (with their
   Unknown/Not Started states) on the reference index during the next
   generation iteration.
3. Continue labelling internal APIs as internal and demonstration CLIs as
   demonstration scope in all generated reference pages.
