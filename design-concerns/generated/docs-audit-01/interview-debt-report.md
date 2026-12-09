# Lattice interview debt report

- Audit: `DOCS-AUDIT-01` (first formal audit).
- Audit date: `2026-12-09`.
- Evidence: [interview candidates](../docs-discover-03/interview-candidates.json), [discovery manifest](../docs-discover-03/discovery-manifest.json).

## Observations

1. **93 interview candidates**: the 72-record pass-02 baseline is preserved
   unchanged in classification (7 rationale updates), plus 21 new `d3-`
   records covering WS-B..WS-E and LRV evidence.
2. **Lifecycle gates are coherent**: TOP capture complete (gates retired per
   D-TOP), TEN closed at Level 2 (retired per D-TEN), AUTH Open - Active Hold
   (D-HOLD), SIG Active (D-SIG). A new gate **D-WSFS** correctly holds WS-F/
   WS-S interview work until programme Authority starts those workstreams.
3. **Definition debt routes to interviews**: eight Missing definitions
   (Topology, Cluster, Narrative, Tension, Resolution, Belief, Signal,
   Consensus) remain interview-suitable candidates; protected Topology and
   Tension are the highest priority.
4. **Narrative debt routes to interviews**: seven title-only stories need
   source-owner witnesses or explicit retirement; the two LRV stories need a
   resolution plus the LRV-S10 authority decision.
5. **Audience knowledge debt**: audience goals are Unknown for all nine
   audiences; Executive, Team Lead and Individual have the thinnest
   associations.

## Risks

- **MEDIUM**: the 21 `d3-` records are not yet reconciled into candidate
  programmes (recommendations, merges, evidence dependencies), so their
  interview-readiness is unassessed.
- **MEDIUM**: no interviews were executed in pass 03; the interview debt
  total is unchanged in kind since pass 02 despite the evidence growth.
- **LOW**: the D-WSFS gate prevents premature WS-F/WS-S interviews but also
  means the integrator-facing knowledge gap will persist until the
  workstreams start; it should be recorded as deferred, not forgotten.

## Recommendations

1. Reconcile the 21 `d3-` records into candidate programmes before the next
   interview session.
2. Prioritise interview sessions for: protected Topology and Tension
   definitions; LRV-S10 authority confirmation; the seven title-only stories.
3. Keep D-WSFS enforced in any docs-interview run; WS-F/WS-S candidates stay
   held until programme Authority acts.
