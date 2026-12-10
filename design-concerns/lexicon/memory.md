---
title: Memory
category: lexicon
concept: memory
status: Draft
---

# Memory

## Definition

Memory is recorded in two forms: **Runtime Memory**, the execution state of a running system, and **Storage Memory**, the persistent storage and retrieval capability (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L213). The definition carries its boundary inside it: "Knowledge is distinct from Memory: Knowledge may be stored, but is not Memory, and persistence does not redefine Engrams as Memory" (ADR-0115-knowledge-ontology-stewardship-foundations.md#L215). Memory is thus a capability of the system — holding and retrieving state — not a category of knowledge, and persisting an understanding artefact does not convert it into memory.

## Why It Matters

A system that understands must both hold state while it works and retrieve what it has held before — but conflating those capabilities with knowledge would quietly redefine what knowledge is. The ontology makes the separation explicit: "Knowledge is distinct from Memory. Knowledge may be stored. Knowledge is not Memory" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L690), and "Persistence does not redefine them as Memory" for Engrams (knowledge-ontology.md#L704). The motivation side of the programme records why the capability matters at all: "AI Memory — Provide durable knowledge for AI systems" (lattice/design-concerns/repository-layout-spec.md#L466). The implementation register shows the split is real rather than decorative: runtime ledgers (memory candidate/decision/execution/replay ledgers) in the stimulus behaviour layer, persistent storage in the store layer, with the note that "No unified Memory object" spans the two (lattice/docs/contracts/implementation-register.md#L114).

## What It Is Not

- Memory is **not Knowledge**. "Knowledge is distinct from Memory. Knowledge may be stored. Knowledge is not Memory" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L690).
- Persistence does **not make Engrams into Memory**. "Persistence does not redefine them as Memory" (knowledge-ontology.md#L704); equally at definition level, "persistence does not redefine Engrams as Memory" (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L216).
- "AI Memory" is **not proof of an AI memory product**. It appears in the repository layout as a motivation label for providing durable knowledge for AI systems (lattice/design-concerns/repository-layout-spec.md#L466) — an inspiration label, not a recorded product boundary.
- Memory is **not a single unified object in the implementation**: runtime ledgers and persistent storage are separate, and the register explicitly notes no unified Memory object spans the Runtime/Storage distinction (lattice/docs/contracts/implementation-register.md#L114).
- Memory is **not a truth carrier**: what is remembered can be wrong; only knowledge statements carry the facthood machinery, and remembering is distinct from knowing (knowledge-ontology.md#L694).

## Human Example

No attributable human example found in the corpus.

> **Illustration (candidate, not observed evidence):** A person can remember a dinner conversation word for word without the remembered words being true — memory may faithfully retain a claim that was mistaken. And a well-read person's knowledge of a subject is not the same as their working memory of tonight's shopping list: one is settled understanding, the other is transient execution state. Keeping the two distinct is exactly what the corpus insists on (knowledge-ontology.md#L690).

## Organisational Example

The same distinction organises an implementation estate: while a run executes, candidate, decision, execution and replay ledgers hold runtime memory in the stimulus behaviour layer; between runs, persistence and retrieval live in the store layer (lattice/docs/contracts/implementation-register.md#L114). An organisation relying on this system must not read a persisted engram's existence as a new kind of memory claim — persistence is a storage fact, not a semantic promotion (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L704).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- knowledge
- engram
- understanding

## Diagram

```mermaid
flowchart TD
    MEM[Memory]
    KNO[Knowledge]
    ENG[Engram]
    UND[Understanding]
    MEM -.-> KNO
    MEM -.-> ENG
    MEM -.-> UND
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class MEM self
    class KNO,ENG,UND concept
    click KNO href "../../concepts/knowledge.html"
    click ENG href "../../concepts/engram.html"
    click UND href "../../concepts/understanding.html"
```

## Evidence

| Claim | Source |
|---|---|
| Memory is Runtime Memory (execution state) and Storage Memory (persistent storage and retrieval capability) | chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L213 |
| Knowledge distinct from Memory; persistence does not redefine Engrams as Memory | chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L215 |
| Knowledge is not Memory | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L694 |
| Persistence does not redefine Engrams as Memory | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L704 |
| AI Memory motivation: provide durable knowledge for AI systems | lattice/design-concerns/repository-layout-spec.md#L466 |
| Implementation: runtime ledgers + persistent store; no unified Memory object | lattice/docs/contracts/implementation-register.md#L114 |

## See Also

- chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md
- lattice/design-concerns/repository-layout-spec.md
- lattice/docs/contracts/implementation-register.md
