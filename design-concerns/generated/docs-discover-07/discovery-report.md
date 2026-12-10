# Lattice documentation discovery

- Operation: re-execution of `DOCS-DISCOVER-SKILL-01`, discovery only; pass 07 (`DOCS-DISCOVER-07`), the implementation-surface discovery refresh of pass 06.
- Request timestamp: `2026-12-10`.
- Project root: `/Users/calum.shaw-mackay/dev/lattice`.
- Website root: `/Users/calum.shaw-mackay/dev/website`; publication context only.
- Lattice revision: `c071e980301bc976b4f409ac5c6687bd75deff5f` (the register scan revision c071e980.. asserted; working tree also carries disclosed uncommitted work — cited paths verified against the current working tree).
- Chorais revision: `9ada56292b2f3b657ae8bee04fb9f0016ebb8d72`.
- Website revision: `4bd366e0254d44871d2d0ec155d927eda01c610a`.

## Scope

This pass executes Phase 8 of the amended docs-discover skill
(implementation-surface discovery, amended 2026-12-10) against the
**dispositioned implementation register** of record
[`docs/contracts/implementation-register.md`](../../docs/contracts/implementation-register.md) (2026-12-10).

The commission of this pass: project the register's recorded implementation
states onto the discovery estate — demonstrably and truthfully — so the
generation pipeline can distinguish drafted-but-unbuilt concepts from
implemented ones. Discovery emits candidate projections only; the register
remains the recorded source, and its evidence rule (a non-`NotStarted`
state must cite paths that exist) was machine-verified by this build.

Programme Authority context is respected and unchanged: **WS-F (Services &
Surfaces) and WS-S (Security / Identity / Trust) are Not Started**, and the
programme posture is **standalone completeness before mesh and server
needs**. Truthfulness findings remain Found / Not Found / Unknown; nothing
is promoted, ratified or invented.

## Method

1. Nine pass-06 artefacts were carried forward **byte-unchanged** (concepts,
   patterns, journeys, audiences, stories, reference surfaces,
   design-concerns summary, evidence register, interview candidates).
2. All 164 preserved evidence-register excerpts (E01..E164) were
   **re-verified against the current working tree** (per-line containment at
   the recorded line).
3. The register was parsed **mechanically**: the States table and the three
   register tables (45 Implemented, 6 Partial, 7 NotStarted) carried
   verbatim with each row's recorded line number; the recorded totals line
   asserted; concept-id agreement with the inventory asserted in both
   directions.
4. Every backticked code path cited by a non-`NotStarted` row was
   **verified to exist** in the lattice working tree (`90`
   paths, `1` cited line refs); any missing path would be
   a register defect and fails the build. No defects found.

## Delta recorded

1. **`discovered-implementation-surfaces.json` emitted**: one surface per
   concept — state of record (`Implemented` / `Partial` /
   `NotStarted`), verbatim evidence/present/missing/scan-finding/note
   cells, register line numbers for verbatim citation, and (for
   Implemented/Partial) evidence arrays of verified lattice-relative code
   paths. NotStarted rows deliberately carry **no evidence paths**: the
   incidental-match locations recorded in the scan findings are not
   realisations.
2. **Totals of record**: 58 concepts — 45 Implemented · 6 Partial · 7
   NotStarted. The 7 NotStarted concepts (belief, cluster, consensus,
   content, information, narrative, tension) form the honest roadmap view
   the amended docs-generate skill will render on the concepts index.
3. **No concept, pattern, journey, audience, story, reference, definition,
   edge or lifecycle state changed.** The implementation register is a
   different claim from the LRV capability-coverage matrices by design;
   the two dispositions stay independent.

## Genuinely remaining gaps (must stay marked)

- Implementation states are only as current as the register's scan; the
  register requires a re-run of the mechanical scan whenever `internal/`
  or `cmd/` changes shape. This build asserted the revision of record and
  verified all cited paths, but the states remain re-verifiable claims, not
  proofs.
- Six Partial concepts carry recorded missing sides (fact-status, knowledge,
  maturity, memory, observation, signal); these stay recorded gaps.
- All preserved pass-06 gaps remain: seven missing definitions (Topology,
  Cluster, Narrative, Resolution, Belief, Signal, Consensus); the unauthored
  tension lexicon entry; the Missing-until-approved tension example/diagram;
  B9/B10 named deficiencies; WS-F/WS-S Not Started; the unreconciled d3-
  interview records.

## Non-goals

No graph or website generation, no semantic-edge creation, no canonical
definitions written, no interviews begun, no authority acts performed by
this pass, no example or diagram approvals. This pass records the
discovery-surface projection of the dispositioned register only; generation
wiring (docs-generate amendment 3: implementation badge/section, schema
property, concepts-index summary) is executed separately via the website
pipeline.
