ECOS-F:15 · WS-D · LLM-DARK-D4 Dark Scenario Replay Report
==========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE2-01 §Deliverables
                LLM-DARK-D4
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4
                (Phase 2 Dark only — LLM-D1..LLM-D5)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------
Is every dark-scenario generation chain replayable from persisted
artefacts alone — Understanding Result replay by digest re-derivation and
deterministic re-derivation of every downstream stage digest?

Replay matrix
-------------
Per scenario, five digest comparisons were performed: (1) RS-10
ReplayUnderstandingResult over the captured document + pinned
goal/strategy/working-set lineage, refusing drift; (2)-(5) deterministic
re-derivation of the proposal estate (RS-11), candidate estate (RS-13),
Engram Candidate (RS-14) and Governance Handoff (RS-15) over the same
pinned inputs, compared against the originally produced digests.

| Scenario | RS-10 result | RS-11 estate | RS-13 estate | RS-14 engram | RS-15 handoff |
|----------|--------------|--------------|--------------|--------------|---------------|
| LLM-D1   | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| LLM-D2   | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| LLM-D3   | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| LLM-D4   | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| LLM-D5   | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |

25/25 digest comparisons reproduced — 100% Replayability MET. No drift,
no mutation, no replay fabrication in any scenario (the automatic
failure conditions of ADDENDUM-09 §13 / ADDENDUM-10 §12 remain
untriggered).

Zero-estate replay
------------------
LLM-D3's replay is the strongest absence result: the empty proposal
estate (proposal-count 0 digest line), empty candidate estate
(candidate-count 0), empty Engram Candidate and its Governance Handoff
all re-derived byte-equivalently from the captured all-empty provider
document — proving the replay model holds not only for filled records
but for the empty record itself (RAT-RS11-D3 / RAT-RS14-D3 historical
replay postures held under a live model).

Digest discipline
-----------------
All digests remain canonical, wall-clock-free functions of pinned inputs
(UR-F3). Scenario wall-clock timings recorded in LLM-DARK-D1 are
execution metadata only and enter no digest. Replay inputs are the
captured document plus the pinned goal, strategy and working-set
lineage — no external reconstruction, no re-query of the model
(capture-and-pin; the model is never executed a second time).

Gate evidence as per LLM-DARK-D1 (gofmt/vet clean; solo suite 41
packages zero failures; race battery NOT RE-RUN per the Authority's
standing directive). Posture: REVIEW-READY.
