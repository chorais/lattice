---
title: Consensus
category: lexicon
concept: consensus
status: Draft
---

# Consensus

## Definition

> **Candidate synthesis — no canonical definition recorded**

No canonical definition of Consensus is recorded in the shared-understanding corpus, the interviews, the ADRs or the implementation register. The recorded material places Consensus in two vocabularies: it is one of the required initial lexicon terms — "GitHub Copilot shall always generate documentation for: … Consensus" (lattice/design-concerns/semantic-docs-generation.md#L231) — and it is named as a **pattern**: "Patterns describe recurring structures" (semantic-docs-generation.md#L425), with Consensus among the examples (semantic-docs-generation.md#L429). Candidate synthesis from that placement only: Consensus, as a pattern name, labels a recurring structure in which independent understandings converge on a shared interpretation — labelled **Unknown in semantic content** until a canonical definition is recorded. The implementation register confirms the absence: "5 incidental refs in internal/confidence … Recorded boundary states no implemented consensus engine exists" (lattice/docs/contracts/implementation-register.md#L124).

## Why It Matters

Consensus is on the required initial lexicon list, so Lattice's documentation programme must produce an entry for it before generating additional concepts (lattice/design-concerns/semantic-docs-generation.md#L261). The term earns its place as a pattern: content-graph specification work expects Patterns to define "Recurring Shapes" with Consensus among the examples (lattice/design-concerns/content-graph-updates-spec.md#L141). Understanding a body of knowledge involves recognising when multiple readings agree — and equally, when they merely appear to agree. Naming the pattern lets the corpus talk about convergence as a shape without prematurely inventing an engine that produces it; the register records that no consensus engine is implemented (lattice/docs/contracts/implementation-register.md#L124), so the term currently carries vocabulary weight, not runtime weight.

## What It Is Not

- Consensus is **not a canonical concept with a recorded definition**. Its recorded boundary is "Initial lexicon term and pattern name, not a found canonical definition or implemented consensus engine" (recorded concept boundary; corroborated by absence of the term in all thirteen shared-understanding model documents).
- Consensus is **not an implemented engine**. The implementation scan found "5 incidental refs in internal/confidence" and records "no implemented consensus engine exists" (lattice/docs/contracts/implementation-register.md#L124).
- Consensus is **not a distributed-systems coordination protocol** in this corpus: the distributed discovery model explicitly excludes it — "no distributed databases, consensus mechanisms" (chorais/docs/adr/ADR-0129-distributed-discovery-model.md#L448).
- Consensus is **not the same shape as Conflict**: the pattern domain lists Consensus alongside Polarisation, Confidence Collapse, Knowledge Drift, Competing Narratives and Emergent Understanding (lattice/design-concerns/semantic-docs-generation.md#L429) — a family of recurring structures, each distinct.
- Consensus is **not adjudication**: the cognition-era material treats "cognitive consensus" as an engine-internal stage whose inertness was a recorded deficiency of that earlier system (chorais/docs/adr/ADR-0092-ownership-boundaries-and-cognition-delegation.md#L224), not a Lattice governance mechanism.

## Human Example

No attributable human example found in the corpus.

> **Illustration (candidate, not observed evidence):** After a storm, three neighbours who never speak to each other each report that they saw the same tree fall across the lane. Their independent accounts converge. If a fourth neighbour instead insists the tree is still standing, the neighbourhood now contains a divergence. The convergence shape is what the Consensus pattern name points at — it describes how the accounts came out, and by itself decides nothing about the tree.

## Organisational Example

No attributable organisational example found in the corpus.

> **Illustration (candidate, not observed evidence):** A documentation team watches several review sessions independently produce the same summary of a design. The recurring convergence across sessions is a pattern worth naming in the content graph — but until a canonical definition exists, the team can only record that the shape recurred, not claim that any mechanism ratified it (semantic-docs-generation.md#L425).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate). No recorded `related` list exists for this concept; the candidates below are co-listed with Consensus in the required lexicon and pattern-domain vocabularies (semantic-docs-generation.md#L235, semantic-docs-generation.md#L429) and carry no confirmed semantic edges.*

- conflict
- knowledge
- understanding
- confidence

## Diagram

```mermaid
flowchart TD
    CON[Consensus]
    CFT[Conflict]
    KNO[Knowledge]
    UND[Understanding]
    CNF[Confidence]
    CON -.-> CFT
    CON -.-> KNO
    CON -.-> UND
    CON -.-> CNF
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class CON self
    class CFT,KNO,UND,CNF concept
    click CFT href "../../concepts/conflict.html"
    click KNO href "../../concepts/knowledge.html"
    click UND href "../../concepts/understanding.html"
    click CNF href "../../concepts/confidence.html"
```

## Evidence

| Claim | Source |
|---|---|
| Consensus is a required initial lexicon term | lattice/design-concerns/semantic-docs-generation.md#L231 |
| Consensus appears in the term list to be documented | lattice/design-concerns/semantic-docs-generation.md#L256 |
| Patterns describe recurring structures; Consensus is an example pattern | lattice/design-concerns/semantic-docs-generation.md#L425 |
| Consensus listed as pattern example in content-graph specification | lattice/design-concerns/content-graph-updates-spec.md#L147 |
| No implemented consensus engine; only incidental refs | lattice/docs/contracts/implementation-register.md#L124 |
| Consensus mechanisms excluded from distributed discovery model | chorais/docs/adr/ADR-0129-distributed-discovery-model.md#L448 |
| "Inert consensus" recorded as a deficiency of the earlier cognition engine, not Lattice governance | chorais/docs/adr/ADR-0092-ownership-boundaries-and-cognition-delegation.md#L224 |

## See Also

- lattice/design-concerns/semantic-docs-generation.md
- lattice/design-concerns/content-graph-updates-spec.md
- lattice/docs/contracts/implementation-register.md
- chorais/docs/adr/ADR-0129-distributed-discovery-model.md
