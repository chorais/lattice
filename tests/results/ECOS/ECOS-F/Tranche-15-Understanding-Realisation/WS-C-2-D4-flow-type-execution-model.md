ECOS-F:15 · WS-C-2 Deliverable D4
Flow-Type Execution Model
=========================

Workstream:  WS-C-2 Lens Chain Execution & Initial Interpretive Synthesis
Parent act:  AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-09
Runtime stage: DG-10 RS-5 Lens Chain Execution
Source:      lattice/internal/lens/flows.go · execute.go
Status:      COMPLETE · REVIEW-READY · UNCOMMITTED

The closed six-type flow set
----------------------------
  Direct · Serial · Parallel · Federated · Engram Rehydration · Hybrid

Flow types are DECLARED, never inferred (DG-07): the Request carries the
flow type; the runtime refuses to invent one. Validation (`validateFlow`):

  Direct     — exactly one chain position.
  Serial     — every position in declared order.
  Parallel   — every position; stage plans computed concurrently, then
               reconciled sequentially.
  Federated  — every position; per class-partition execution.
  Engram Rehydration — requires a rehydrated substrate on the Request
               (a plain request without substrate refuses: "the runtime
               reads, never invents").
  Hybrid     — declared segments covering the chain contiguously; segment
               flows must be segment-executable members {Direct, Serial,
               Parallel, Federated}; Rehydration and Hybrid are refused as
               segment flows (mid-chain substrate source is undefined in
               DG-07 — routing disclosed, not assumed).

Execution mechanics (chain executor)
------------------------------------
- Plans: each stage plan is a pure function of the lens's declared rules
  and the entry targets (snapshot-independent intra-lens reduction).
  Under the Parallel flow the plans are computed concurrently (each
  goroutine writes its own distinct result slot; the map is joined after
  the WaitGroup — race-detector clean) and reconciled sequentially.

  Disclosed interpretation (snapshot semantics): plans under Parallel are
  computed from pre-chain state; conflicts surface at reconciliation.
  Verified deterministic: two identical Parallel executions produce equal
  digests (RAT-C2-G4).

- Federated (value-carried flow type; the executor implements partitioned
  execution): the eligibility set is partitioned by target class in
  first-appearance order; the lens resolves once per stage and is reused
  across partitions; one stage record is kept per partition. Entries never
  reorder (RAT-C2-G5). A Federated execution over an empty IES emits one
  whole-set Partition-0 stage record (disclosed).

- Hybrid: each declared segment executes under its segment flow, in
  segment order; every stage record rides its segment's flow (RAT-C2-G7).

- Engram Rehydration: the rehydrated substrate replaces the formed
  eligibility entries before the chain executes (structural validation
  only — WS-C2-D2); substrate postures are carried and disclosed in the
  interpretation matrix as substrate-decided (RAT-C2-G6).

- Stage records: one per executed position (or per partition), carrying
  Position (0-based), Stage (1-based), lens id@version, composition mode,
  unpacking, participation posture, adjustments applied, conflict indices,
  threshold floors, partition and effective flow. Skipped stages carry no
  records.

Constraint application (governance governs finally)
---------------------------------------------------
Confidence constraints apply AFTER EVERY STAGE (governance governs
finally), first-applicable per entry per stage in declared order; the
binding text is updated at each application. A below-threshold derived
evaluation imposes the Ineligible governance floor — cleanly at the
initial posture, or through a Threshold-class Least-Privilege conflict
against a lens-held posture. A met threshold is disclosed without state
change and never restores eligibility suppressed by interpretation
(RAT-C2-G9 both scenarios).

Explicit-None execution
-----------------------
With no executed perspective (RS-3 explicit None, DG-06 DP-P9): no chain
executes, no flow is declared (FlowType "" — a declared flow under the
posture refuses), the eligibility set still forms over the working set,
the execution completes with an empty stage register and nothing is
fabricated (RAT-C2-D4).

Terminalisation and statuses
----------------------------
- Completed — the chain rode to its end (including empty chains and the
  explicit-None posture).
- Aborted — a Governance Abort resolution halted the chain; the aborting
  declaration does not apply; remaining stages carry no records.
- Terminalisation sets the IES FlowType and recomputes the terminal IES
  digest (the formation digest is superseded — WS-C2-D2 disclosure).

Deliverable trace
-----------------
- AC-C2-1 (lens execution operational): G3–G7, D1.
- AC-C2-3 (flow types operational): G3 Serial, G4 Parallel, G5 Federated,
  G6 Rehydration, G7 Hybrid; Direct pinned by validateFlow (single-
  position chains in G7's Direct segment).
- AC-C2-4 (conflict handling operational): G8, G9, F4.
