# Lattice documentation audit summary

- Audit: `DOCS-AUDIT-01` (first formal audit).
- Audit date: `2026-12-09`.
- Auditor: `docs-audit` (DOCS-AUDIT-SKILL-01).
- Evidence base: `DOCS-DISCOVER-03` refresh against the `DOCS-DISCOVER-02`
  baseline (lattice `55c9759` -> `eceb301`), the existing generated site, and
  the test-build graph from the pass-03 inventories.
- Baseline context: WS-F (Services & Surfaces) and WS-S (Security / Identity /
  Trust) are **Not Started**; the programme is moving towards **standalone
  completeness before mesh and server needs**.

## Headline answer

**Is the documentation ecosystem healthy?** Moderately — evidence growth is
strong and truthful, but the graph and narrative layers have not kept pace.

- **Evidence and truthfulness: strong.** Zero definition drift across 38
  preserved concepts; 20 anchored new concepts; 72 verbatim excerpts; WS-F/
  WS-S correctly recorded Not Started (Future Direction); no capability
  inflation found in generated content.
- **Graph: structurally thin.** 9 relationships unchanged while nodes grew
  103 -> 154; 44 orphans (28.6%), including protected Topology and Tension and
  core concepts (Knowledge, Confidence, Understanding).
- **Narratives: weakest layer.** 9 Candidate stories, 0 complete narratives;
  no concept meets the 3-story minimum; the two best stories rest on a run
  with an Unknown authority status.

## Documentation health scores (advisory only; observations take precedence)

| Domain | Score (0-100) | Direction vs pass-02 posture | Basis |
|---|---:|---|---|
| Concept health | 68 | Up | 0 drift, +20 anchored concepts, but 8 definitions Missing (2 protected) and 0 dedicated lexicon entries |
| Graph health | 42 | Down (density/orphan ratio) | 9 edges / 154 nodes; 44 orphans (28.6%), up from 23.3%; no semantic-core <-> implementation bridges |
| Audience health | 61 | Up slightly | 9/9 audiences; Engineer/Governance strong; Executive (3), Team Lead (4), Individual (6) thin; goals Unknown |
| Story health | 30 | Up from near-zero | 2 evidence-backed observed-case candidates (scenario+conflict) but 0 complete narratives, no resolutions |
| Truthfulness health | 88 | Strong | WS-F/WS-S Not Started preserved; Unknowns explicit; re-anchor disclosed; no inflation found |
| **Overall health** | **58** | Growth outpacing connective tissue | Evidence-led growth with graph/narrative debt |

Scores are advisory. They must never replace the observations and risks
recorded in the domain reports.

## Longitudinal comparison (pass-02 -> pass-03)

| Metric | Pass 02 | Pass 03 | Change | Assessment |
|---|---:|---:|---|---|
| Concepts | 38 | 58 | +53% | Healthy growth; all source-anchored; no renames/removals |
| Patterns | 19 (8 Recorded) | 27 (16 Recorded) | +42% | Healthy; governance patterns reinforced |
| Journeys | 11 (5 technical) | 17 (11 technical) | +55% | Healthy; adoption journeys still absent |
| Stories | 7 titles | 9 titles (2 evidenced) | +2 | Improved; still 0 complete narratives |
| Reference surfaces | 25 | 43 (39 Implemented) | +72% | Fastest growth; boundaries preserved |
| Direct excerpts | 62 | 72 | +16% | Healthy |
| Interview candidates | 72 | 93 | +29% | Healthy; d3- records unreconciled |
| Explicit relationships | 9 | 9 | 0% | **Stagnant — principal instability signal** |
| Graph orphans | 24/103 (23.3%) | 44/154 (28.6%) | +5.3pp | Deteriorating ratio as nodes grow |

**Diagnosis**: healthy evidence growth (no concept explosion — additions are
all anchored and none removed), paired with **connective stagnation**: the
relationship, narrative and audience-goal layers did not move while the
evidence layers roughly doubled. This is the expected shape of an
implementation-heavy programme phase (WS-B..WS-E, LRV) recorded before
documentation consolidation, not a decay pattern.

## Findings by risk category

| Category | Finding |
|---|---|
| CRITICAL | None |
| HIGH | 1. Relationship stagnation blocks a meaningful docs-graph build (9 edges / 154 nodes; bridges Unestablished). 2. Zero complete narratives; no concept meets the 3-story minimum; LRV story authority Unknown. |
| MEDIUM | 3. Eight Missing definitions (incl. protected Topology, Tension) — three passes old. 4. LRV-S10 run has no recorded AUTHORITY act in Chorais. 5. 21 `d3-` interview records unreconciled. 6. Audience goals Unknown; Executive/Team Lead/Individual thin. 7. WS-F/WS-S Future Direction posture must be maintained in every regeneration until Authority starts the workstreams. |
| LOW | 8. Unestablished reference categories (incl. Not Started WS-F/WS-S) not surfaced on the reference index. 9. Invariant line 41 `design-concerns/lattice/` residual unresolved. 10. 8 Candidate concepts and 11 Candidate patterns at promotion risk if lifecycle states are not rendered. 11. 15 concepts without any pattern/story/journey participation. |
| INFO | Concepts remain primary over reference content (978 vs 709 avg words/page). Pattern growth tracked concept growth; no pattern explosion or redundancy. Evidence corpus dominance is by design (traceability). |

## Is understanding improving?

Yes, measurably: every evidence layer grew with anchored, truthfulness-checked
material, and the governance narrative was *strengthened* by the eight new
patterns. Understanding is not yet *connected*: relationships, resolutions and
audience goals are the choke points for the next documentation phase.

## Required recommendations (consolidated)

1. **Record relationship evidence** for WS-B..WS-E concepts as explicit
   relationship records before the next graph build; prioritise edges touching
   orphaned protected concepts.
2. **Close the LRV-S10 authority gap** (record the AUTHORITY decision or
   explicitly mark the run unratified) and add resolutions to the two LRV
   stories.
3. **Route the eight Missing definitions** (Topology, Tension first) through
   docs-interview or recorded source-owner decisions.
4. **Reconcile the 21 `d3-` interview records** into candidate programmes.
5. **Regenerate the site** from the pass-03 inventories and re-run
   truthfulness spot checks (WS-F/WS-S Future Direction wording; no mesh/
   server/REST/SDK/webhook capability claims) before publication.
6. **Surface the nine unestablished reference categories** on the reference
   index in the next generation iteration.
7. Keep concept-primary density, edge/node ratio, orphan percentage and
   stories-per-concept as standing longitudinal metrics for DOCS-AUDIT-02.

## Audit limitations

This audit analysed the declared evidence corpus (design concerns, generated
inventories, generated site, Chorais history/ADRs). It did not run runtime
tests, execute downstream skills, modify content, or perform authority acts.
Found means source evidence exists; Unknown/Not Started states are recorded
absences in the inspected corpus, not exhaustive proofs.
