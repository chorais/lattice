# WS-C-M-C1-5-D7 — Perspective Execution Reference Guide

**Programme:** ECOS-F:15 Understanding Realisation
**Workstream:** WS-C Perspective Execution Realisation (WS-C-1)
**Milestone:** M-C1-5 Perspective Acceptance
**Status:** EXECUTED · REVIEW-READY

This guide is the reference for consumers of the realised Perspective layer — WS-C-2 (Lens Chain Execution / IES), WS-D (Understanding Generation) and WS-E (Behaviour Realisation).

---

## 1. What a Perspective Is (as realised)

A Perspective is a declared, versioned, identity-bearing record (`FA-PERSPECTIVE`) that **influences execution without creating truth**. At execution time it contributes exactly four things to the runtime:

1. **A declared lens chain** — ordered lens references carried with 0-based positions (execution only; lens *execution* is WS-C-2 scope).
2. **Declared selection rules** — a closed effect set (Include / Exclude / Prioritise / Weight over class or identifier) applied within the admitted, visible corpus.
3. **A Perspective Confidence Profile** — declared per-item weights over the canonical basis, applied as action-scoped derivation.
4. **Attribution** — RequestedBy / ExecutedBy / Provider lineage on everything it touches.

What a Perspective may never do (typed-refused, verified zero bypasses): expand visibility, mutate canonical confidence, promote confidence, govern, create assertions, create records, carry runtime epistemic state (Fact Status / Knowledge-State — INV-1), or execute when superseded (ET-1, ADR-0121 D-9).

## 2. The Realised Execution Path

```text
Perspective (declared record, FA-PERSPECTIVE)
    ↓  Load (typed refusals for prohibited carriage land here)
Perspective Runtime (RS-3) — Execution{PerspectiveID, Version, LensChain,
    WeightingPresent, Attribution, Digest, ReplayPin}
    ↓
Initial Working Set (RS-4) — Perspective-influenced selection over the
    visible corpus; Selection Explanation Matrix; Digest + ReplayPin
    ↓
Perspective-Weighted Evaluation — action-scoped derivation over the
    canonical basis; Confidence Explanation Matrix; Digest + ReplayPin
    ↓
Replay — derived from persisted records alone; never writes
```

Key semantics (all test-verified):

- **The working set is a condition, not a record.** It is Perspective-influenced, never Perspective-created; all selected items pre-exist in the visible corpus (IWS-2); perspective execution may include, exclude, prioritise and weight — never expand visibility or invent evidence.
- **Weighting = Evaluation Influence**, not Selection Creation (MC13-F2) and not confidence mutation: canonical confidence is never written; the derived value is the exact fixed-point product (canonical × weight, 1e6/1e12 scale, trailing-zero-trimmed rendering, exact reconstruction).
- **Attribution is deterministic**: a different RequestedBy yields a different execution digest (DP-ID-E).
- **Explicit None is honest**: an absent/no-influence posture is disclosed as such, never substituted (MC11-F1, MC12-F1).
- **Empty working set is an explicit result** with its own digest — nothing fabricated into the emptiness.

## 3. The Explanation Surfaces

| Surface | Answers | Contract |
|---|---|---|
| **Selection Explanation Matrix** | Why is this item here? Why is this item absent? | One row per corpus item in declared corpus order: Reference · Included · Disposition · PerspectiveInfluence · RuleApplied · Explanation |
| **Confidence Explanation Matrix** | Why was this item preferred? What effect did the Perspective have (and not have)? | One row per declared corpus item: Reference · Evaluated · CanonicalConfidence · PerspectiveWeight · DerivedEvaluation · Explanation; not-evaluated rows disclose their non-evaluation and fabricate no weighting surface |
| **Audit row** (ADDENDUM-06 §6) | Which Perspective executed, by whom, with what outcomes? | Perspective · Version · RequestedBy · ExecutedBy · Provider · WorkingSetOutcome · WeightingOutcome · ReplayOutcome |
| **Behaviour Verification Matrix** (ADDENDUM-07 §5) | What changed? Why? Could it replay? Could it be explained? | One row per realised stage: Working Set · Weighted Evaluation · Replay · Explanation |

All surfaces are **derived from persisted records alone** and are byte-equal across replay.

## 4. Replay Contract

- Re-deriving the chain over the same persisted records reproduces the Execution, WorkingSet and WeightedEvaluation digests exactly; the three `ReplayPin()` structs are identity-equal (compare pins structurally — `Execution` contains a map and must never be compared with `==`).
- Historical replay works from a genuinely fresh provider open over the captured storage root — no hidden state, no external reconstruction, and replay never writes.
- Perspective lineage reaches the working set (`PerspectiveExecutionDigest`) and the evaluation (`PerspectiveExecutionDigest` + `WorkingSetDigest` + `CanonicalInputsDigest`), giving downstream layers a complete RS-3 → RS-4 → evaluation chain.

## 5. Boundaries for Consumers

- **WS-C-2 (Lens Chain Execution / IES):** the declared chain is carried with positions preserved and leaks nothing into selection or weighting; lens execution is realised on top of — not inside — this layer. Perspective outputs (working set + evaluation + matrices + lineage) are consumable without transformation (AC-C1-5-12).
- **WS-D (Understanding Generation):** consumes the evaluation and its canonical-basis pin; canonical confidence remains the only truth-bearing confidence; Perspective-Weighted Confidence is a condition, never a record to persist.
- **WS-E (Behaviour Realisation):** confidence-aware retrieval and interpretive discovery must consume Perspective influence through the realised, replayable surfaces — never by re-deriving posture outside them.

## 6. Refusal Map (what consumers may rely on)

| Trigger | Boundary | Refusal |
|---|---|---|
| Visibility / assertion-creation / governance / epistemic carriage / confidence-named keys in Configuration | `Load` | ET-1 typed refusal; estate untouched |
| Selection effect outside the closed set (e.g. "Create") | Working-set formation | ET-1 typed refusal; estate untouched |
| Superseded perspective invocation | `Invoke` | ET-1 (ADR-0121 D-9) |
| Exact key `"Confidence Profile"` | Configuration | **Exempt** — the sole profile carriage key (ADDENDUM-04) |

Every refusal leaves the execution estate untouched — record counts are asserted unchanged in the estate's tests.

## 7. Verification Anchors

- Estate: `lattice/internal/perspective/acceptance_test.go` (24 RAT-C1-5 tests) + carried M-C1-1..M-C1-4 estates (97 package tests PASS total).
- Composed acceptance perspective: `fa-perspective-c15-composed` — governance-lens v1 → certification-lens v1 · prioritise `fa-engram-001` · profile `asrt-beta-002` @ 0.9.
- Register: Revision 18 (registergen / behaviourgen empty-diff).
- Governing acts: AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 · ADDENDA-01/02/03/04/06/07/08 (ADDENDUM-05 skipped in Authority numbering, disclosed) · M-C1-1..M-C1-4 dispositions.
