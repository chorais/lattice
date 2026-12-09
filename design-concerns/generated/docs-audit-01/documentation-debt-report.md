# Lattice documentation debt report

- Audit: `DOCS-AUDIT-01` (first formal audit).
- Audit date: `2026-12-09`.
- Evidence: pass-03 inventories under [docs-discover-03](../docs-discover-03/), readiness ratings in the [readiness report](../docs-discover-03/discovery-readiness-report.md).

## Observations

1. **Concept debt.** 58 concepts; 8 definitions Missing (Topology, Cluster,
   Narrative, Tension, Resolution, Belief, Signal, Consensus); 0 dedicated
   lexicon entries; 8 Candidate name-only records.
2. **Narrative debt.** 9 story titles, 0 complete project narratives. Seven
   preserved titles have no scenario/conflict/evolution/resolution fields.
   The two LRV observed-case candidates have scenario and conflict evidence
   but no resolution and no recorded authority act.
3. **Journey debt.** 17 journeys: 11 Recorded technical workflows (steps and
   limitations present) and 6 inspiration candidates with no audience
   mapping. No journey has audience adoption/expansion/outcome stages.
4. **Coverage debt.** 15 concepts are referenced by no pattern, story or
   journey (Cluster, Tension, Belief, Observation, Collection, Knowledge
   Fabric, Content, Information, Lifecycle Machinery, Operator Estate,
   Stimulus Surface, Behaviour Handler Framework, Perspective Execution,
   Confidence Family Registry, Structural Absence).
5. **Reference debt.** Nine unestablished reference categories: seven Unknown
   or Deferred, plus **WS-F (Services & Surfaces)** and **WS-S (Security /
   Identity / Trust)** recorded **Not Started (Future Direction)**.
6. **Debt reduction this cycle.** Compared with pass 02: story candidates
   7 -> 9 (two with real evidence), technical workflows 5 -> 11, reference
   surfaces 25 -> 43, patterns 16 Recorded structures, direct excerpts 62 ->
   72. The debt is now better *exposed*, not larger in kind.

## Risks

- **HIGH**: narrative and journey debt block docs-generate from producing
  story/journey content beyond technical workflow and draft-marked pages;
  publication usefulness for non-engineer audiences stays thin.
- **MEDIUM**: coverage debt on 15 concepts (including protected Tension)
  leaves them without any narrative or pattern context in generated pages.
- **MEDIUM**: WS-F/WS-S reference categories will stay Not Started until
  programme Authority starts those workstreams; documentation must not drift
  ahead of the standalone-completeness posture.
- **LOW**: invariant line 41 `design-concerns/lattice/` residual remains
  Unresolved across all three passes.

## Recommendations

1. Record narratives for the two LRV observed-case stories first (resolution
   fields plus a recorded authority decision on LRV-S10); they are the only
   stories with scenario/conflict evidence.
2. Map the 11 technical workflows to explicit audiences (engineer,
   governance, integrator) and add adoption/outcome evidence only where
   source records exist.
3. Sequence WS-F/WS-S reference discovery behind the programme workstreams;
   keep Future Direction labels in all generated content.
