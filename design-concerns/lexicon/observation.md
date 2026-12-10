---
title: Observation
category: lexicon
concept: observation
status: Draft
---

# Observation

## Definition

Observation is a specialised form of Information derived directly from content (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L153). "An Observation is information derived directly from content" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L151). Observations are inputs into Understanding and are not automatically Knowledge (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L154); "Observations should not automatically be considered Knowledge. Observations are inputs into Understanding" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L163). As derived material, observations sit inside Information — the broadest ontology category, not necessarily accepted as true and possibly incomplete, uncertain or provisional (knowledge-ontology.md#L141).

## Why It Matters

Understanding needs raw material that is honest about its own status. Observations record what content directly presents — nothing more — and keep that record distinct from knowledge acceptance. The corpus is explicit that "Observations should not automatically be considered Knowledge" (knowledge-ontology.md#L163): an image showing that Alice, Madrid and rain appear present is an observation about appearance, not a fact that any of it is so. Keeping the two apart protects the Knowledge Fabric from silently absorbing every perceived thing. The implementation posture mirrors this: "every outcome is a proposal or observation. The engine grants no governance outcome, changes no status" (lattice/internal/semantic/engine.go#L24). Evolution, too, is "observation-driven, candidate-producing and policy-gated" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1170) — without observations feeding it, knowledge could never be reconsidered.

## What It Is Not

- Observation is **not automatically Knowledge**. "Observations are inputs into Understanding and are not automatically Knowledge" (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L154).
- Observation is **not a grant of authority**. The semantic engine records that "every outcome is a proposal or observation. The engine grants no governance outcome, changes no status, confers no trust" (lattice/internal/semantic/engine.go#L24); runtime observation/proposal outcomes do not grant authority.
- Observation is **not broader than Information**: it is "a specialised form of Information derived directly from content" (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L153) — Information may also arise from knowledge derivation, external systems or user declaration (ADR-0115-knowledge-ontology-stewardship-foundations.md#L149).
- Observation is **not a Stimulus Event**. The stimulus layer is the separate ontological observation plane: "A Stimulus Event is an immutable observation. Stimulus owns what happened. Stimulus does not own why it matters" (knowledge-ontology.md#L1185) — a different concept with its own contract.
- Observation has **no general implemented content pipeline**: the register records only specific observation record classes (drift, analytics, aggregate, failure-path) and notes "No general observation pipeline from content (the concept's recorded input path)" (lattice/docs/contracts/implementation-register.md#L115).

## Human Example

The corpus gives an attributable example, the Image Observation: "Alice appears present. Madrid appears present. Rain appears present." (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L158). Looking at a photograph, a person can report what appears in it — a woman, a city sign, wet pavement — while remaining careful that appearance is not the same as verified fact. The report is the observation; deciding it is true would be a further step the observation itself never performs (knowledge-ontology.md#L163).

## Organisational Example

A content-processing organisation treats what its tools see as observations feeding understanding, not as admissions to the fact base. When its semantic engine evaluates meaning over realised records, "every outcome is a proposal or observation. The engine grants no governance outcome, changes no status, confers no trust" (lattice/internal/semantic/engine.go#L24) — proposals, data awaiting governance, "never a determination" (lattice/internal/assessment/assessment.go#L49). The observation record classes implemented today (drift, analytics, aggregate, failure-path observations) follow the same posture (lattice/docs/contracts/implementation-register.md#L115).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- information
- content
- understanding
- evolution

## Diagram

```mermaid
flowchart TD
    OBS[Observation]
    INF[Information]
    CON[Content]
    UND[Understanding]
    EVO[Evolution]
    OBS -.-> INF
    OBS -.-> CON
    OBS -.-> UND
    OBS -.-> EVO
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class OBS self
    class INF,CON,UND,EVO concept
    click INF href "../../concepts/information.html"
    click CON href "../../concepts/content.html"
    click UND href "../../concepts/understanding.html"
    click EVO href "../../concepts/evolution.html"
```

## Evidence

| Claim | Source |
|---|---|
| Observation is a specialised form of Information derived directly from content | chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L153 |
| Observations are inputs into Understanding, not automatically Knowledge | chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L154 |
| Observations should not automatically be considered Knowledge | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L163 |
| Information may be incomplete, uncertain or provisional | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L141 |
| Image Observation corpus example | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L158 |
| Engine outcomes are proposals or observations; grants nothing | lattice/internal/semantic/engine.go#L24 |
| Evolution is observation-driven, candidate-producing and policy-gated | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1170 |
| Stimulus Event is a separate immutable observation | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1185 |
| Implementation posture: only specific observation record classes; no general pipeline | lattice/docs/contracts/implementation-register.md#L115 |

## See Also

- chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md
- lattice/docs/contracts/implementation-register.md
