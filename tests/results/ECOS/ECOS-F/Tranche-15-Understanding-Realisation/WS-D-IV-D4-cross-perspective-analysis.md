ECOS-F:15 · WS-D · WS-D-IV-D4 Cross-Perspective Analysis
========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01
                WS-D-IV-D4
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01 §INT-6;
                ordered by AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE3-DISPOSITION-01
                §6; directed to proceed by
                AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-DISPOSITION-01 §7
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Commission
----------
INT-6 — Multi-Perspective Comparison: same corpus, different Perspectives,
different Working Sets, different Proposals. Three journeys (INT-6a/6b/6c)
over the shared four-item estate (testCorpus: asrt-alpha-001 0.86,
asrt-beta-002 0.75, asrt-gamma-003 0.91, fa-engram-001 0.98), differing
only in the declared Perspective and its selection carriage.

What the comparison demonstrates
--------------------------------
Three distinct perspectives over one identical corpus produced three
distinct working sets, three distinct proposal estates, three distinct
Engram Candidates and three distinct Governance Handoffs — while every
artefact remains fully replayable and attributable. Perspective influences
selection, never creates it (DG-06 DP-P2 P-1).

| Journey | Selection carriage | Working set (items) | Working set digest | Proposal estate digest | Engram digest | Handoff digest |
|---------|--------------------|---------------------|--------------------|------------------------|---------------|----------------|
| INT-6a | default posture | 4 — alpha, beta, gamma, engram | 77b30ba7… | 8b85c3fb… | 60654b11… | 278a8883… |
| INT-6b | Exclude Identifier asrt-beta-002 | 3 — alpha, gamma, engram | a2fbd8f7… | ba237075… | 9624a58c… | 6c5eb400… |
| INT-6c | Include FA-ASSERTION + Exclude FA-ENGRAM | 3 — alpha, beta, gamma | 86ad794f… | 4a4ff810… | 23c0dcd2… | d11296b3… |

All three working-set digests, proposal-estate digests, Engram digests and
handoff digests are pairwise distinct (asserted in the harness and recorded
in `integration-validation/int-6/comparison.json`). All three journeys
reproduce every digest bit-identically on re-derivation.

The declared-posture finding (disclosed honestly)
-------------------------------------------------
The comparison surfaced a posture-semantics fact that the harness initially
misdeclared and the runtime correctly enforced:

- **Include never excludes.** A lone Include FA-ASSERTION rule affirmatively
  includes the three assertion items and leaves the unmatched FA-ENGRAM
  item to the default posture, which carries it — the working set stayed at
  four items, not the three the scenario initially expected. The runtime
  refused nothing and invented nothing; it applied the ratified IWS-1
  semantics exactly (first-applicable-rule-wins over the declared corpus;
  unmatched items carried unmodified).
- **The correction.** INT-6c (and INT-3, same pattern) was redeclared with a
  two-rule carriage — Include FA-ASSERTION, then Exclude FA-ENGRAM — so the
  declared rules do the excluding. The engram item is then excluded by the
  declared rule, never by the runtime, and the journey exercises multi-rule
  carriage and rule ordering as commissioned.
- **Classification: scenario-declaration correction, not a runtime defect.**
  The runtime's behaviour was correct before and after the correction. The
  observation is recorded as provider-configuration-behaviour evidence for
  the selection carriage (consistent with the programme's distinction
  between provider behaviour and runtime enforcement, cf. Phase-3 AF-3).

Why governance is involved
--------------------------
Each journey's handoff packages the complete generation record for
governance consumption without external reconstruction; the three distinct
handoff digests demonstrate that governance receives a perspective-shaped
generation record — the perspective's selection carriage is visible in the
lineage, not silently absorbed.

Position
--------
The commissioned INT-6 property holds: same corpus, different perspectives,
different working sets, different proposals — with full replay, attribution
and a disclosed, honest account of the Include/Exclude semantics. Nothing
committed; acceptance is the Authority's alone.
