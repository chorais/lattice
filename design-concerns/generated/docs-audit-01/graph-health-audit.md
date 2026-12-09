# Lattice graph health audit

- Audit: `DOCS-AUDIT-01` (first formal audit).
- Audit date: `2026-12-09`.
- Evidence: test-build content graph generated from the pass-03 inventories (154 nodes; `graph_health.orphan_nodes`), [concept inventory](../docs-discover-03/discovered-concepts.json), [generation contract](../../../../chorais/.agents/skills/docs-shared/contracts/content-graph-contract.md).

## Observations

1. **Node growth without edge growth.** The graph has 154 nodes (58 Concept,
   27 Pattern, 17 Journey, 43 Reference, 9 Story) but still exactly **9
   relationships**, identical to the pass-02 graph. Edge density is ~0.06
   edges per node and has fallen as nodes grew (pass-02: 9 edges / 103 nodes).
2. **Orphans increased.** 44 orphan nodes (28.6% of the graph), up from 24
   (23.3%). Orphans include protected and core concepts: `concept:topology`,
   `concept:tension`, `concept:knowledge`, `concept:confidence`,
   `concept:understanding`, `concept:engram`, plus the eight
   Missing-definition concepts and most WS-B..WS-E implementation concepts.
3. **Islands/dead ends.** The nine confirmed relationships form three small
   clusters (knowledge-assertion; understanding-engram-artefact;
   query/discovery-trust-visibility-register). There are no bridge edges
   between the semantic core and the WS-B..WS-E implementation concepts.
4. **Inventory associations are not edges.** Pattern/journey/story `related`
   lists provide contextual association (e.g. 24 of 27 patterns reference
   concepts), but only the nine explicit source-statement relationships are
   confirmed typed edges. This is a policy-bounded posture, recorded in
   `graph_health.connectivity_policy`, not silent neglect.
5. **Hub stability.** `assertion`, `perspective`, `relationship` and
   `understanding` participate in confirmed edges and are definition-stable;
   they are viable future hubs once edges expand.

## Risks

- **HIGH**: relationship stagnation while node count grows +50% means
  docs-graph cannot construct a meaningful, connected graph from current
  evidence. Without recorded relationship acts, the next graph build will
  produce an even thinner edge/node ratio and larger orphan set.
- **HIGH**: protected concepts (Topology, Tension) and core concepts
  (Knowledge, Confidence, Understanding) are graph orphans; conceptual
  navigation and story density gates cannot be met for them.
- **MEDIUM**: the semantic core and the implementation concepts live in
  disconnected clusters; cross-cluster bridges are Unestablished, not
  merely Missing.

## Recommendations

1. Before the next graph build, record source-backed relationship evidence
   for the WS-B..WS-E concepts (behaviour -> assertion, understanding
   generation -> understanding artefact, re-evaluation -> lifecycle
   machinery, LRV -> confidence family registry) as explicit relationship
   records, not inventory `related` entries.
2. Prioritise edges touching orphaned protected concepts once their
   definitions are recorded.
3. Keep the explicit-relationship-only policy; do not fabricate edges to
   satisfy degree gates. Track edge/node ratio and orphan percentage as
   longitudinal metrics in the next audit.
