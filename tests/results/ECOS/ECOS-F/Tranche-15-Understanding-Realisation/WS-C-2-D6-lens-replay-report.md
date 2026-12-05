ECOS-F:15 · WS-C-2 Deliverable D6
Lens Replay Report
==================

Workstream:  WS-C-2 Lens Chain Execution & Initial Interpretive Synthesis
Parent act:  AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-09
Status:      COMPLETE · REVIEW-READY · UNCOMMITTED

Replay contract
---------------
Lens execution is replayable from persisted records alone (derived replay
posture, MC11-F4 carried forward): `Replay(provider, req, ws, exec, ev, pin)`
re-executes the declared chain over the same lineage inputs and compares the
outcome against the caller's `LensReplayPin` — an all-comparable pin over
(PerspectiveID, PerspectiveVersion, PerspectiveExecutionDigest,
WorkingSetDigest, EvaluationDigest, IESDigest, FlowType, Status, RequestedBy,
ExecutedBy, Provider, KnowledgeState, ReasoningGoal). Any divergence is a
typed ET-1 replay-drift refusal — no fabricated replay state is produced
(AC-C2-6).

Replay does not create records: the replayed execution is a condition, the
estate is untouched (estate-integrity assertions hold across the replay
tests).

Replay evidence (RAT-C2)
------------------------
  Objective                            | Evidence
  -------------------------------------+----------------------------------
  Replay reproduces a lens outcome     | RAT-C2-I2: replay against
                                       | le.ReplayPin() → equal Digest,
                                       | equal pin, equal divergent
                                       | posture outcome (alpha Relevance
                                       | Elevated).
  Replay drift refused                 | RAT-C2-I2 (mutated IESDigest →
                                       | ET-1) · RAT-C2-F5 (mutated Status
                                       | → ET-1).
  Replay participation honesty         | Stage records carry the lens's
                                       | participation posture; ineligible
                                       | lifecycles refuse (WS-C2-D1).
  Determinism under concurrent
  planning                             | RAT-C2-G4: two identical Parallel
                                       | executions produce equal digests
                                       | (race-detector clean — the
                                       | concurrency defect surfaced by
                                       | the -race gate was fixed;
                                       | verification report §defects).
  Historical posture fidelity          | RAT-C2-G6: substrate postures
                                       | replay-carried and disclosed as
                                       | substrate-decided.
  Explicit-None replay                 | RAT-C2-D4: the posture completes
                                       | with an empty stage register, no
                                       | fabricated lineage, synthesised
                                       | honestly.

Gate: every replay outcome is equivalent or refused — 100% PASS across the
replay-bearing tests (I2, F5, G4, G6, D4). No replay fabrication, mutation
or drift exists anywhere in the estate.
