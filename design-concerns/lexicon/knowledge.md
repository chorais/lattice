---
title: Knowledge
category: lexicon
concept: knowledge
status: Draft
---

# Knowledge

## Definition

Knowledge may exist as a single Assertion; Knowledge is not dependent upon Relationships (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L206-L207). Assertions are Knowledge — a single Assertion is valid Knowledge — while the Knowledge Fabric, the combination of Assertions and Relationships distributed and organised within Lattice, *is* dependent upon Relationships (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L164-L165, chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L208-L210). Knowledge is distinct from Content, Information, Understanding and Memory: Content is not knowledge (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L101); Understanding is not knowledge (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L203); Knowledge is not Memory — Knowledge may be stored, but is not Memory (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L690-L694). Evidence is itself a form of Knowledge (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L211-L212).

## Why It Matters

The whole ECOS-F ontology was built to establish a stable conceptual understanding of what knowledge is and what it is not before architecture progressed (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L7-L31). The implementation register records the recorded boundary directly: there is no independent Knowledge object, and that absence is *consistent with* the recorded boundary — "Knowledge may exist as a single Assertion" (lattice/docs/contracts/implementation-register.md#L112). The Knowledge journey of record (J2: evolution via CAN-2, concept via CAN-4) is validated with a PASS verdict (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L276).

## What It Is Not

- Not Content: content is raw material from which information may be extracted; Content is not knowledge (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L101-L105).
- Not Information: Information is the collection of observations and derivations available from content or existing knowledge — the broadest identified category, not knowledge itself (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L113-L115).
- Not Understanding: Understanding is a process; Understanding is not knowledge (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L201-L205).
- Not Memory: Knowledge may be stored, but is not Memory, and persistence does not redefine Engrams as Memory either (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L690-L694, L702-L704).
- Not dependent upon Relationships: only the Knowledge Fabric is (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L206-L210).
- Not a Fact object: a Fact is not a separate ontology object — Fact = Assertion + Fact Status (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L420-L430).

## Human Example

EX-P2 ("What Is Knowledge?", CAN-4) is the corpus exercise of the foundational distinction between belief and knowledge: belief without observation is distinguished from settled consensus; perception, interpretation, modelled knowledge and settled consensus coexist as distinct postures without collapse, and no account of knowledge is privileged by the runtime (lattice/tests/descriptors/EX-P2.yaml#L3-L9, L17-L24).

## Organisational Example

"Project Atlas is governed by ADR-0114" is a single concern and a single Assertion — and a single Assertion is valid Knowledge (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L18-L20, L164-L165; chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L375). Organisations organise this knowledge into Knowledge Collections — independently governed bodies such as Architecture, Governance, Research or Customer Knowledge (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-foundations.md#L35-L53).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- assertion
- knowledge-fabric
- information
- content
- memory
- understanding

## Diagram

```mermaid
flowchart TD
    Knowledge["Knowledge"]:::self
    Assertion["Assertion"]:::concept
    KnowledgeFabric["Knowledge Fabric"]:::concept
    Information["Information"]:::concept
    Content["Content"]:::concept
    Memory["Memory"]:::concept
    Understanding["Understanding"]:::concept
    Knowledge -.-> Assertion
    Knowledge -.-> KnowledgeFabric
    Knowledge -.-> Information
    Knowledge -.-> Content
    Knowledge -.-> Memory
    Knowledge -.-> Understanding
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    click Assertion href "../../concepts/assertion.html"
    click KnowledgeFabric href "../../concepts/knowledge-fabric.html"
    click Information href "../../concepts/information.html"
    click Content href "../../concepts/content.html"
    click Memory href "../../concepts/memory.html"
    click Understanding href "../../concepts/understanding.html"
```

## Evidence

| Claim | Source |
|---|---|
| Knowledge may exist as a single Assertion; not dependent on Relationships | chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L206-L207 |
| Knowledge Fabric is dependent upon Relationships | chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L208-L210 |
| A single Assertion is valid Knowledge; Assertions are Knowledge | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L164-L167 |
| Evidence is itself a form of Knowledge | chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L211-L212 |
| Content is not knowledge | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L101-L105 |
| Understanding is not knowledge; is a process | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L201-L205 |
| Knowledge is not Memory | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L690-L694 |
| Fact = Assertion + Fact Status, not a separate object | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L420-L430 |
| Implementation: no independent Knowledge object, consistent with boundary | lattice/docs/contracts/implementation-register.md#L112 |
| Human example: EX-P2 belief/knowledge distinction without privileging | lattice/tests/descriptors/EX-P2.yaml#L3-L9, L17-L24 |

## See Also

- ADR-0115 — Knowledge Ontology Stewardship Foundations (`chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md`)
- ADR-0116 — Knowledge Assertion Model (`chorais/docs/adr/ADR-0116-knowledge-assertion-model.md`)
- F:1 Knowledge Ontology (`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md`)
- F:2 Final Position / knowledge-foundations (`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-foundations.md`)
- EX-P2 — What Is Knowledge? (`lattice/tests/descriptors/EX-P2.yaml`)
