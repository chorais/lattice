# Lattice discovery readiness report

- Operation: `DOCS-DISCOVER-SKILL-01`, discovery only; pass 05 (`DOCS-DISCOVER-05`), an extended delta refresh of pass 04.
- Request timestamp: `2026-12-09`.
- Project root: `/Users/calum.shaw-mackay/dev/lattice`.
- Website root: `/Users/calum.shaw-mackay/dev/website`.
- Provenance: [design-concerns summary](./design-concerns-summary.json).
- Inventory and method: [discovery report](./discovery-report.md).

Readiness is an evidence-based assessment, not approval or a lifecycle
transition. Ratings are exclusively **NONE, LOW, MEDIUM, HIGH, COMPLETE**.
Unknown evidence is described in findings rather than used as a rating.
This report carries the pass-04 readiness assessment forward and records the
pass-05 delta: the concept↔example evidence layer and journey validation
evidence from the ratified S12 coverage-validation estate. Nothing was
promoted or invented.

## Readiness summary

| Category | Rating | Basis and principal blockers |
|---|---|---|
| Lexicon Readiness | MEDIUM | 58 concepts / 50 Recorded; 8 definitions Missing; NEW: 22 concepts carry line-anchored canonical-example associations of record; nothing promoted |
| Pattern Readiness | MEDIUM | 27 patterns, 16 Recorded repeated structures; topology/diagram/example packages still incomplete |
| Journey Readiness | MEDIUM | 17 journeys; NEW: journey-lrv-validation carries the ratified S12 ten-journey validation (10/10 PASS); audience adoption journeys still absent |
| Story Readiness | LOW | 9 Candidate titles incl. 2 evidence-backed LRV observed cases; 0 complete project narratives; adoption remains Unresolved |
| Interview Readiness | MEDIUM | 93 candidates; lifecycle gates unchanged; no interviews executed this pass |
| Reference Readiness | HIGH | 43 bounded surfaces, 39 Implemented; WS-F/WS-S Not Started |
| Graph Readiness | MEDIUM | UP from LOW: 22 ratified-estate concept↔example associations now recorded with line-anchored sources; 9 explicit relationships unchanged; missing definitions and coverage/degree gates still block COMPLETE |
| Documentation Generation Readiness | HIGH | UP from MEDIUM: evidence-backed generation materially strengthened by the ratified canonical-example and journey-validation evidence; bounded by the 8 missing definitions |
| Publication Readiness | MEDIUM | UP from LOW: regeneration from the pass-05 inventories pending; pipeline itself validated at the pass-04 regeneration (2410 pages, AT-01..AT-16 pass) |

## Lexicon Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json). The inventory is
unchanged at 58 concepts (50 Recorded, 8 Candidate name-only). The eight
missing definitions remain: Topology, Cluster, Narrative, Tension, Resolution,
Belief, Signal, Consensus.

New this pass: 22 concepts carry `example_evidence` — recorded classifications
from the ratified S12 canonical-support rule mapping each concept to the
canonical example(s) whose accepted estate makes it a primary or explicit
secondary subject, with line-anchored sources into `LRV-S12-CV-all.md` and the
corpus descriptors of record. Deliberate non-recording is documented for
engram, identity, provenance, the WS-E B11..B18 concepts and topology.
Associations are candidate navigation evidence, not confirmed semantic edges;
no concept status or definition changed.

Safe use: render the associations as Examples sections with their authority
labels; use them to route readers to ratified corpus evidence. Blocked:
claiming a complete canonical lexicon, promoting Candidate records, treating
navigation associations as semantic edges.

## Pattern Readiness: MEDIUM

Evidence: [pattern inventory](./discovered-patterns.json). Preserved
byte-unchanged from pass 04. 27 patterns with 16 Recorded repeated structures;
topology/diagram/example packages incomplete. No pass-05 delta.

## Journey Readiness: MEDIUM

Evidence: [journey inventory](./discovered-journeys.json). Preserved
byte-unchanged except `journey-lrv-validation`, which now carries
`validation_evidence`: the CV-D5 ten-journey validation of record
(10/10 PASS; every journey resolves to an example, an acceptance act and a
replay path without programme-history review), accepted by the S12 disposition
of record. This is classification evidence of record, not an adoption journey;
no audience adoption/maturity account exists anywhere in the estate.

## Story Readiness: LOW

Evidence: [story inventory](./discovered-stories.json). Preserved
byte-unchanged. The two LRV observed-case stories remain Partial with recorded
run lessons; 0 complete project narratives; project narrative, audience
mapping and project adoption remain absent from every source and must not be
invented.

## Interview Readiness: MEDIUM

Evidence: [interview candidates](./interview-candidates.json). Preserved
byte-unchanged (93 candidates). Lifecycle unchanged: TOP retired, TEN closed,
AUTH active hold, SIG active, D-WSFS gate holds WS-F/WS-S interview work until
the programme Authority starts those workstreams. No interviews executed.

## Reference Readiness: HIGH

Evidence: [reference surfaces](./discovered-reference-surfaces.json).
Preserved byte-unchanged: 43 bounded surfaces, 39 Implemented, 4 Recorded,
WS-F/WS-S Not Started (Future Direction); programme posture standalone
completeness before mesh and server needs.

## Graph Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json); [discovery
report](./discovery-report.md). UP from LOW. The graph estate now records, for
22 concepts, ratified-estate associations to canonical examples with
line-anchored sources — a material navigation layer that did not exist at
pass 04. The 9 explicit source-asserted relationships are unchanged. Still
blocking COMPLETE: the 8 missing definitions, topology (null definition, no
confirmed relationships), and the rule that navigation associations are not
semantic edges.

## Documentation Generation Readiness: HIGH

Evidence: [manifest](./discovery-manifest.json); [readiness of pass 04].
UP from MEDIUM. Evidence-backed generation is materially strengthened: concept
pages can now render Examples sections populated from the ratified S12 estate
(22 concepts), and the LRV journey page can render its validation evidence
(10/10 PASS), both with verbatim, line-anchored register citations. The
generation bound is now the remaining lexicon gap (8 missing definitions) and
the B9/B10/B11..B18 canonical absence, which is a ratified deficiency of
record, not a discovery failure.

## Publication Readiness: MEDIUM

UP from LOW. The publication pipeline (generator + validator) was proven at
the pass-04 regeneration (2410 pages; acceptance tests AT-01..AT-16 pass).
Regeneration from the pass-05 inventories is the remaining step; until then
the published subtree reflects pass-04 records. No website generation was
performed by this discovery pass.

## Mutations of record

Nothing promoted, ratified, invented or executed: no definitions created, no
semantic edges created, no concept/journey statuses changed, no interviews
begun, no graph or website generated, no runtime tests executed. The recorded
delta is evidence only, with line-anchored sources.
