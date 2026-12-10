# Lattice discovery readiness report

- Operation: `DOCS-DISCOVER-SKILL-01`, discovery only; pass 07 (`DOCS-DISCOVER-07`), the implementation-surface discovery refresh of pass 06.
- Request timestamp: `2026-12-10`.
- Project root: `/Users/calum.shaw-mackay/dev/lattice`.
- Website root: `/Users/calum.shaw-mackay/dev/website`.
- Provenance: [design-concerns summary](./design-concerns-summary.json); [implementation register of record](../../docs/contracts/implementation-register.md).
- Inventory and method: [discovery report](./discovery-report.md).

Readiness is an evidence-based assessment, not approval or a lifecycle
transition. Ratings are exclusively **NONE, LOW, MEDIUM, HIGH, COMPLETE**.
Unknown evidence is described in findings rather than used as a rating.
This report carries the pass-06 readiness assessment forward and records
the pass-07 delta: the implementation-surface discovery projection of the
dispositioned implementation register, with all cited code paths verified.
Nothing was promoted or invented.

## Readiness summary

| Category | Rating | Basis and principal blockers |
|---|---|---|
| Lexicon Readiness | MEDIUM | 58 concepts / 51 Recorded; 7 definitions Missing (unchanged from pass 06); nothing promoted |
| Pattern Readiness | MEDIUM | 27 patterns, 16 Recorded repeated structures; topology/diagram/example packages still incomplete; no pass-07 delta |
| Journey Readiness | MEDIUM | 17 journeys; S12 ten-journey validation evidence of record (10/10 PASS) from pass 05; audience adoption journeys still absent |
| Story Readiness | LOW | 9 Candidate titles incl. 2 evidence-backed LRV observed cases; 0 complete project narratives; adoption remains Unresolved |
| Interview Readiness | MEDIUM | 93 candidates; TEN/TENR2 closed, AUTH held, SIG active (unchanged); no interviews begun by this pass |
| Reference Readiness | HIGH | 43 bounded surfaces, 39 Implemented; WS-F/WS-S Not Started |
| Implementation Readiness | HIGH | NEW: the dispositioned register (45 Implemented / 6 Partial / 7 NotStarted) is now machine-verified against the working tree — every cited path exists; the register remains a re-verifiable claim of record, not a proof |
| Graph Readiness | MEDIUM | 14 candidate relationship edges of record (unchanged); missing definitions and the navigation-not-edge rule still block COMPLETE; implementation state travels as node fields this pass, not as new edge types |
| Documentation Generation Readiness | HIGH | UP within HIGH: concept pages can now render an "Implementation of record" section and the concepts index can carry the register disposition, totals and the NotStarted roadmap view with verbatim register citations; bounded by the 7 remaining missing definitions |
| Publication Readiness | MEDIUM | Regeneration from the pass-07 inventories is the remaining step (wiring + regeneration); pipeline itself validated at prior regenerations (AT-01..AT-16 pass) |

## Implementation Readiness: HIGH

NEW this pass. Evidence:
[discovered-implementation-surfaces](./discovered-implementation-surfaces.json);
[implementation register of record](../../docs/contracts/implementation-register.md).

The register of record is dispositioned (45 Implemented · 6 Partial · 7
NotStarted) and this build machine-verified its evidence rule: all
`90` code paths cited by non-`NotStarted` rows exist in
the lattice working tree, and `1` cited line references
fit their files. The projection carries each row verbatim with its register
line number, so generated pages can cite the register by exact line.

Safe use: render implementation state on concept pages and the concepts
index from the register rows, cite the register lines verbatim, and present
the 7 NotStarted concepts as the honest roadmap view. Blocked: claiming the
states as runtime proofs (they are re-verifiable claims), merging the
register with the LRV capability-coverage dispositions, inventing evidence
for NotStarted rows, or treating the Partial missing sides as resolved.

## Lexicon Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json). Preserved
byte-unchanged from pass 06: 58 concepts (51 Recorded, 7 Candidate
name-only); seven missing definitions remain: Topology, Cluster, Narrative,
Resolution, Belief, Signal, Consensus. Implementation state is orthogonal
to lexicon standing: a concept may be Implemented in code while its
definition remains Missing (e.g. Topology), and that combination is now
recordable honestly rather than collapsed into a single "Draft" badge.

## Pattern Readiness: MEDIUM

Evidence: [pattern inventory](./discovered-patterns.json). Preserved
byte-unchanged from pass 06. No pass-07 delta.

## Journey Readiness: MEDIUM

Evidence: [journey inventory](./discovered-journeys.json). Preserved
byte-unchanged from pass 06, including the `journey-lrv-validation`
validation_evidence recorded at pass 05. No pass-07 delta.

## Story Readiness: LOW

Evidence: [story inventory](./discovered-stories.json). Preserved
byte-unchanged. No pass-07 delta.

## Interview Readiness: MEDIUM

Evidence: [interview candidates](./interview-candidates.json). Preserved
byte-unchanged from pass 06. No interviews were begun by this pass.

## Reference Readiness: HIGH

Evidence: [reference surfaces](./discovered-reference-surfaces.json).
Preserved byte-unchanged: 43 bounded surfaces, 39 Implemented, 4 Recorded,
WS-F/WS-S Not Started (Future Direction); programme posture standalone
completeness before mesh and server needs.

## Graph Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json); [discovery
report](./discovery-report.md). Preserved from pass 06: 14 candidate
relationship edges of record, seven missing definitions, and the
navigation-not-edge rule still block COMPLETE. This pass adds no edges;
implementation state is carried as a node field sourced from the register,
per the amended docs-graph skill, keeping the graph contract unchanged.

## Documentation Generation Readiness: HIGH

Evidence: [manifest](./discovery-manifest.json). UP within HIGH. Every
concept now has a verbatim register row with a verified code-path evidence
set and a recorded line number, so the generator can render an
"Implementation of record" section per concept page, an implementation badge
distinct from the authority status badge, and a concepts-index summary
(register disposition, totals, Partial and NotStarted tables) — all with
byte-equal citations. The bound remains the 7 missing definitions and the
existing draft statuses, which are independent claims.

## Publication Readiness: MEDIUM

The publication pipeline (generator + validator) was proven at prior
regenerations (2410+ pages; acceptance tests AT-01..AT-16 pass). The
remaining steps are the generator wiring (docs-generate amendment 3) and
regeneration from the pass-07 inventories; until then the published subtree
reflects pass-06 records. No website generation was performed by this
discovery pass.

## Mutations of record

Nothing promoted, ratified, invented or executed by this pass: no canonical
definitions created, no semantic edges created, no concept semantically
promoted, no interviews begun, no graph or website generated, no runtime
tests executed, no approvals performed. The implementation states were
dispositioned by the Authority before this pass and are consumed here by
reference only. The recorded delta is the discovery-surface projection of
the register, with all cited paths verified, line-anchored sources only.
