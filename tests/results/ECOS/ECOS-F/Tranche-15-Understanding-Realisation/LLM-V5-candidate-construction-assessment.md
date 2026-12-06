ECOS-F:15 · WS-D · LLM-V5 Candidate Construction Assessment
============================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V5
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only)
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Assessment posture
------------------
AC-LLM-4: real-model-derived proposals must construct Derived Assertion
Candidates (RS-13) without manual repair. The RS-13 stage ran over the
live proposal estates with the ratified WS-B-5-D3 candidate shape and
the ADDENDUM-08 fixed-input rule (consumed exactly as produced — no
re-derivation, re-classification or re-interpretation).

Per-scenario construction results
---------------------------------

  Scenario · Candidates · Event/Provider/Evidence lineage · Digest reproduced
  LLM-G1 · 2 · complete · true
  LLM-G2 · 2 · complete · true
  LLM-G3 · 2 · complete · true
  LLM-G4 · 2 · complete · true
  LLM-G5 · 2 · complete · true

Construction findings
---------------------
- One candidate per proposal in every scenario (constructed, never
  invented — ADDENDUM-08 §5): candidate count equals proposal count
  (2/2/2/2/2), with Content the proposal statement verbatim and Status
  the status recommendation carried as a recommendation.
- Lineage completeness (CI-2/Gate B posture): every candidate carries
  Understanding Event, Produced By and Evidence References lineage; the
  chain was carried through the ratified event constructors
  (WithDrivingPerspective → CarryGoal → CarryStrategy →
  CarryProviderExecution) in every scenario.
- Producer-confidence absence preserved (RAT-RS13-D1/D2 posture): no
  candidate gained a fabricated confidence value.
- Governance boundary (Gate E posture): the estate carries the ratified
  CandidateGovernanceBoundary disclosure; no promotion, approval or
  assertion semantics entered the candidate layer.
- Replay (Gate C posture): candidate-estate digests re-derived
  identically from the same pinned inputs in all five scenarios — no
  replay fabrication or mutation.
- The estate wrote nothing to the register (conditions, not records —
  asserted in-scenario via the no-estate-writes check even under live
  provider execution).

Automatic-failure cross-check (act §9): no candidate self-promoted; no
candidate became an assertion; no governance information was injected;
no replay fabricated candidate data; no manual repair was required.

Determination: AC-LLM-4 SATISFIED. Real-model-derived proposals become
Derived Assertion Candidates without repair.

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7/§8; session-log
§145.
