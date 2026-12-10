---
title: Conflict
category: lexicon
concept: conflict
status: Draft
---

# Conflict

## Definition

Conflict is an interpretation event, not a knowledge event. Five conflict classes are ratified: Vocabulary Conflict (competing or ambiguous vocabulary configuration across lenses), Significance Conflict (competing significance or priority judgements), Threshold Conflict (competing fact or confidence threshold settings), Relationship Preference Conflict (competing preferences or weightings over the same relationship types) and Governance Conflict (competing governance directives or participation constraints). Resolution routes by conflict class. Engram conflict and Assertion conflict remain distinct — the underlying assertions may remain entirely valid while the interpretation, significance or weighting differs — and disagreement never automatically invalidates Knowledge.

## Why It Matters

Conflict is where Lattice's honesty about disagreement is decided. The Knowledge Preservation Principle constrains what interpretation may do under conflict: it may prioritise, weight, rank, suppress, hide, promote or deprioritise knowledge, but may never remove, invalidate, demote or destroy it. Contradiction discipline is untouched: a lens that surfaces a contradiction contributes evidence; it does not demote, invalidate or change Fact Status. At the runtime boundary, the preserved-disagreement estate shows the posture end to end: conflict may be detected, recorded, explained and escalated — never silently resolved — and understanding proposes while governance decides.

## What It Is Not

- **Not a knowledge event** — conflict is an interpretation event; the knowledge underneath remains whole and addressable.
- **Not Relationship Contradiction** — that is a relationship state owned by Synaptic under the Relationship Model.
- **Not Assertion Challenge** — challenge routes to review, never direct demotion; surfacing a contradiction does not change Fact Status.
- **Not error** — the visual language shows agreement through strong conflict, without treating conflict as error.
- **Not automatically invalidating** — suppression is a view constraint on the interpretation, never a change to the knowledge; composition accumulates constraints rather than filtering knowledge out of the fabric.

## Human Example

The corpus example of record is **EX-L4, "How Does Lattice Handle Disagreement?"** (CAN-10). Its preserved belief-class contradiction pairs a gambler's-fallacy belief ("four reds make black due") against base-rate evidence that the trials are independent and the wheel has no memory: the belief is not rewritten, the evidence is not discarded, the conflict remains visible at every surface, and no adjudication, weighting or correction is performed — the disagreement is the evidence. The S7 corpus adds **EX-C1, "Historical Dispute — Was Event X inevitable?"** as a preserved human-scale disagreement.

## Organisational Example

The same example carries the evidence-class contradiction **C2**: a hot-hand reading of a shooter's recent successes against a stationary-distribution reading of the same observed sequence — both visible side by side with their sources and confidence families, the runtime recording the contestation rather than selecting a winner. At organisational scale, the ratified Governance Conflict class covers competing governance directives or participation constraints — an organisational disagreement the model names explicitly.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- perspective
- lens
- resolution
- engram
- dissonance

## Diagram

```mermaid
flowchart TD
    Conflict["Conflict"]
    Perspective["Perspective"]
    Lens["Lens"]
    Resolution["Resolution"]
    Engram["Engram"]
    Dissonance["Dissonance"]
    Conflict -.-> Perspective
    Conflict -.-> Lens
    Conflict -.-> Resolution
    Conflict -.-> Engram
    Conflict -.-> Dissonance
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class Conflict self
    class Perspective,Lens,Resolution,Engram,Dissonance concept
    click Perspective href "../../concepts/perspective.html"
    click Lens href "../../concepts/lens.html"
    click Resolution href "../../concepts/resolution.html"
    click Engram href "../../concepts/engram.html"
    click Dissonance href "../../concepts/dissonance.html"
```

## Evidence

| Claim | Source |
|---|---|
| Conflict is an interpretation event, not a knowledge event; resolution routes by class | `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L387-390` |
| Five ratified conflict classes | `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L394-406` |
| Knowledge Preservation Principle: interpretation never removes, invalidates, demotes or destroys knowledge | `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L417-420` |
| Contradiction discipline untouched: distinct from Relationship Contradiction and Assertion Challenge | `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L433-438` |
| Engram Conflict is not Assertion Conflict; underlying assertions may remain valid | `chorais/docs/adr/ADR-0122-engram-model.md#L99-101` |
| Composition accumulates constraints; underlying knowledge remains whole | `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L421-424` |
| Conflict shown without treating conflict as error | `lattice/design-concerns/repository-layout-spec.md#L626-636` |
| Human example: C1 belief contradiction (gambler's fallacy vs independence) preserved without reconciliation | `lattice/tests/descriptors/EX-L4.yaml#L140-154` |
| Organisational example: C2 evidence contradiction (hot-hand vs stationary) recorded without winner | `lattice/tests/descriptors/EX-L4.yaml#L155-169` |
| EX-C1 historical dispute example | `lattice/tests/descriptors/EX-C1.yaml#L45-47` |
| CAN-10 (EX-L4) covers contradiction, fallacy, dissonance, conflict, governance under disagreement | `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L228` |
| Governance boundary FULLY COVERED via CAN-10 + CAN-12; understanding proposes, governance decides | `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L36` |
| Implementation: `internal/lens/conflict.go`, `internal/lens/synthesis.go` | `lattice/docs/contracts/implementation-register.md#L68` |

## See Also

- `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md` (Determination 6 — Conflict Model)
- `chorais/docs/adr/ADR-0122-engram-model.md` (Engram Conflict vs Assertion Conflict)
- `lattice/tests/descriptors/EX-L4.yaml`, `lattice/tests/descriptors/EX-C1.yaml`, `lattice/tests/descriptors/EX-C2.yaml`
- `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md`
- `lattice/design-concerns/repository-layout-spec.md`
