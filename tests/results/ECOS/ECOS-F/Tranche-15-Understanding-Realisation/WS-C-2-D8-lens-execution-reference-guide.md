# WS-C-2-D8 — Lens Execution Reference Guide

**Programme:** ECOS-F:15 Understanding Realisation
**Workstream:** WS-C-2 Lens Chain Execution & Initial Interpretive Synthesis
**Status:** EXECUTED · REVIEW-READY

This guide is the reference for consumers of the realised Lens layer — primarily WS-D Understanding Generation — and for anyone reading a historical lens execution.

---

## 1. What a Lens Is (as realised)

A Lens is a declared, versioned, identity-bearing record (`FA-LENS`) that **accretes interpretive posture without creating truth**. At execution time it contributes exactly:

1. **Declared adjustment rules** — closed dimensions {Relevance, Priority, Interpretive Weight, Narrative Importance, Selection Eligibility, Visibility} × closed postures {Unchanged, Elevated, Diminished, Eligible, Ineligible, Admitted, Suppressed}, selecting by class and/or identifier.
2. **Declared carriage** — Composition Mode (Additive / Override / Merge / Protected) and Unpacking (Opaque / Partial / Full), both REQUIRED.
3. **Governance values (Protected lenses only)** — Protected Conflict = Escalate | Abort in Governance Rules.
4. **Attribution** — lens id@version on every stage record and accretion.

What a Lens may never do (typed-refused, verified zero bypasses): carry confidence, visibility, assertion, authority, fact-status or knowledge-state surfaces (PC-2 reserved-token floor — NO exemptions for lenses), mutate canonical confidence, expand visibility, create records or knowledge, govern, or execute when its lifecycle is ineligible.

## 2. The Realised Execution Path

```text
RS-3 Perspective Execution ─┐
RS-4 Initial Working Set  ──┤  consumed exactly as produced by WS-C-1
M-C1-3 Weighted Evaluation ─┘   (optional; unweighted posture admitted)
    ↓  Request{Invocation, FlowType, Segments?, Constraints?, Rehydrated?}
Interpretive Eligibility Set (RS-6 formation) — six-dimension attribution
    state over every lens-admissible working-set item, IES order fixed
    ↓
Lens Chain Execution (RS-5) — declared flow over the declared chain;
    posture accretions, conflict records, stage records, governance
    constraint application after every stage
    ↓
Interpretive Synthesis (RS-6 synthesis) — rows, interpretation matrix,
    conflict summary, confidence interpretation, hand-off posture
    ↓  consumed by WS-D without transformation
```

Key semantics (all test-verified):

- **Flow is declared, never inferred** — Direct (1 position), Serial, Parallel (concurrent plans, sequential reconciliation — snapshot semantics), Federated (per class-partition, lens resolved once per stage), Engram Rehydration (substrate REQUIRED on the request, structurally validated), Hybrid (contiguous segments of segment-executable flows).
- **Conflicts resolve under strict class precedence** Governance > Threshold > Significance, with the six ratified modes (Override, Merge, Preserve, Escalate, Abort, Least Privilege).
- **Governance governs finally**: confidence constraints ride the Request, apply after every stage, impose the Ineligible floor below threshold, and never restore eligibility suppressed by interpretation.
- **Explicit None is honest**: no executed perspective → no chain, no flow, no fabrication.
- **Aborted chains synthesise nothing** — the event completes without an Engram.

## 3. The Explanation Surfaces

| Surface | Answers | Contract |
|---|---|---|
| **Interpretation Matrix** | Why does this entry hold this posture? Who decided it? | One row per entry×dimension: EntryIndex · Target · Dimension · FinalPosture · DecidedBy · ConflictIndex · ConflictMode · ConflictOutcome · Explanation |
| **Conflict register** | What conflicted, between which parties, resolved how? | Stage · Lens · Version · Dimension · Current · Declared · Class · Mode · Outcome · Escalated · Explanation |
| **Accretion registers** | Which stage set this posture? | Stage · Lens · Version · FlowType · Dimension · Posture · Source · Explanation |
| **Admission explanations** | Why is this item in the interpretive estate? | One row per working-set item, in declared corpus order |
| **HandOff posture** | What does WS-D consume, and how? | Eligible/ineligible counts + the no-transformation declaration |
| **Replay pin** | Can this execution be reproduced? | All-comparable lineage pin; divergence = typed ET-1 replay drift |

All surfaces are **derived from the execution and its consumed lineage alone**.

## 4. Replay Contract

`Replay(provider, req, ws, exec, ev, pin)` re-executes and compares against the `LensReplayPin` (all-comparable: identity, lineage digests, flow, status, attribution). Equal pins and equal digests = faithful replay; any divergence is a typed ET-1 replay-drift refusal. Replay writes nothing.

## 5. Silent Routings and Disclosed Interpretations (never silently assumed)

- Intra-lens rule conflict resolution (later rule → earlier rule → composition → later-wins) is an implementation interpretation of ADR-0123 D5.
- Governance-class conflict detection is limited to the adjusting-lens-Protected case; substrate origins never trigger Governance.
- Constraint conflicts are always Threshold class with unconditional Least Privilege.
- Met thresholds never restore eligibility suppressed by interpretation.
- Constraints re-apply after every stage (first-applicable per entry per stage).
- Parallel plans are computed from pre-chain state; conflicts surface at reconciliation (snapshot semantics).
- Federated over an empty IES emits one whole-set Partition-0 stage record.
- Preserve outcomes produce disclosure accretions (Posture = standing posture).
- Aborted chains keep the partial stage record; remaining stages carry no records; the aborting declaration does not apply.
- The IES formation digest is superseded by the terminal digest at chain completion.
- Accretions carry no rule index (stage-level designation only).
- Zero-selector constraints are allowed deliberately (whole-IES governance floor).
- Substrate validation is structural only; substrate authenticity vs the replay pin is WS-D/provider territory (DG-07 silent).
- Partitioned (Federated) / Rehydration binding is SILENT in DG-07 → WS-D.

## 6. WS-D Consumption Posture

The synthesis (rows, interpretation matrix, conflict summary, confidence interpretation, hand-off posture) is consumable **exactly as produced — no transformation is required** (AC-C2-12). WS-D owns provider execution, understanding generation, candidate generation, Engram generation and governance handoff; the lens runtime owns none of these and creates none of these.
