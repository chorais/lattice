---
title: Context
category: lexicon
concept: context
status: Draft
---

# Context

## Definition

Context is supplemental information which may assist Understanding without becoming Knowledge (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L256). Knowledge and Context are separate concerns: Knowledge represents canonical information within the Knowledge Fabric, while Context represents supporting material that participates in Understanding without being decomposed into Knowledge Assertions (understanding-model.md#L256). External Context is not automatically converted into Assertions (understanding-model.md#L242) and does not need to be converted before participating in Understanding (understanding-model.md#L1192). Replay requires pinned context rather than unrecorded ambient input (lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L39).

## Why It Matters

Understanding is often assisted by material that should never be promoted into canonical knowledge. The corpus example is *War And Peace*: it "may provide contextual support to an Understanding Event without requiring the complete work to be decomposed into Knowledge Assertions" (understanding-model.md#L244). If Context did not exist as a separate concern, every supporting text would inflate the Knowledge Fabric with assertions nobody asked for. Context also protects reproducibility: the Understanding record carries Replay Pins covering "every replay-required input … context" so that "no unpinned ambient input exists" (lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L39). An understanding that silently depended on unpinned surroundings could never be re-run or audited.

## What It Is Not

- Context is **not Knowledge**. "Knowledge and Context are separate concerns" — Knowledge is canonical information within the Knowledge Fabric; Context assists Understanding without becoming Knowledge (understanding-model.md#L256).
- Context is **not automatically converted into Assertions**. "External Context is not automatically converted into Assertions" (understanding-model.md#L242).
- Context is **not a prerequisite for conversion** before participating in Understanding: "External Context does not need to be converted into Assertions before participating in Understanding" (understanding-model.md#L1192).
- Context in replay is **not unrecorded ambient input**. Every replay-required context input must be carried as provenance or a canonical digest; an unpinable required input fails closed and "is never approximated or substituted" (lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L39).
- Context is **not an implemented general pipeline by itself**: the implementation register records context via declared-trust-context and discovery-context record types, not a free-standing context service (lattice/docs/contracts/implementation-register.md#L69).

## Human Example

The corpus gives an attributable example: *War And Peace* (understanding-model.md#L247). A person explaining a point about human nature may lean on the atmosphere of Tolstoy's novel — the whole work provides context for the understanding — without the book needing to be broken down into stored factual assertions. The novel assists the understanding; it does not become knowledge in the process (understanding-model.md#L250).

## Organisational Example

A team re-runs an understanding pipeline months later to audit why a conclusion was reached. The Replay Pins field of the Understanding record requires every replay-required input — knowledge state, perspective, lens chain, strategy, provider versions and context — to be carried as provenance or canonical digest, so the run reproduces exactly; unpinned ambient input cannot exist (lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L39). The organisation therefore records *which* contextual material shaped the run at the time, rather than relying on whoever happens to be in the room later.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- information
- knowledge
- understanding
- understanding-artefact

## Diagram

```mermaid
flowchart TD
    CTX[Context]
    INF[Information]
    KNO[Knowledge]
    UND[Understanding]
    UAR[Understanding Artefact]
    CTX -.-> INF
    CTX -.-> KNO
    CTX -.-> UND
    CTX -.-> UAR
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class CTX self
    class INF,KNO,UND,UAR concept
    click INF href "../../concepts/information.html"
    click KNO href "../../concepts/knowledge.html"
    click UND href "../../concepts/understanding.html"
    click UAR href "../../concepts/understanding-artefact.html"
```

## Evidence

| Claim | Source |
|---|---|
| Context is supplemental information which may assist Understanding without becoming Knowledge | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L256 |
| Knowledge and Context are separate concerns | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L256 |
| External Context is not automatically converted into Assertions | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L242 |
| External Context need not be converted before participating in Understanding | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L1192 |
| War And Peace contextual example | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L247 |
| Replay requires pinned context; no unpinned ambient input exists | lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L39 |
| Implementation posture: context record types in contract gen, assessment, query, discovery | lattice/docs/contracts/implementation-register.md#L69 |

## See Also

- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md
- lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md
- lattice/docs/contracts/implementation-register.md
