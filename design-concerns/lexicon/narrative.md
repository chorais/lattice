---
title: Narrative
category: lexicon
concept: narrative
status: Draft
---

# Narrative

## Definition

No canonical definition of Narrative is recorded; the concept's definition_state is Missing and its meaning_state is Unresolved. The concept is recorded as a named lexicon requirement, a competing-narratives pattern and a graph bridge example.

> **Candidate synthesis — no canonical definition recorded:** A Narrative is a connected, story-like account that runs through the knowledge graph — a bridge concept joining clusters of understanding so that the fabric can be traversed as a story rather than read as sections. The recorded sources use the term in exactly three ways: as a required lexicon term, as "Competing Narratives" among the named patterns (recurring structures the documentation must describe), and as an example of a bridge connecting clusters. No source defines Narrative as a canonical object class, and this entry does not promote any of those usages to a definition.

## Why It Matters

Narrative names how understanding is traversed and communicated: the documentation model requires that "each journey should feel like a story", and the pattern domain requires patterns (including Competing Narratives) to be described with indicators, examples and associated concepts. As a bridge example, Narrative is one of the recorded ways clusters connect — meaning between groups of understanding, not just content within them. Documentation generation for the concept is mandated by the required initial lexicon.

## What It Is Not

- **Not a canonical object class** — no definition was found in the shared-understanding corpus, the design-concerns specifications, or the registry; the implementation scan found only 3 incidental references with "no canonical definition found in the registry; no code".
- **Not a Pattern itself** — patterns are recurring structures the documentation must describe; "Competing Narratives" is one named pattern in that domain, not the definition of Narrative.
- **Not a winner-selection mechanism** — the pattern domain lists Competing Narratives alongside Consensus and Polarisation as structures to describe, not outcomes to adjudicate; no source records Narrative as resolving anything.
- **Not a synonym for documentation prose** — the recorded usages are a lexicon requirement, a pattern name and a bridge example; none of them equates Narrative with the act of writing documents.

## Human Example

No attributable human example found in the corpus; the recorded sources use Narrative only structurally (pattern list, bridge example, lexicon requirement).

> **Illustration (candidate, not observed evidence):** the same events can be told as two coherent stories — "the project was rescued" and "the project was lucky" — each internally consistent, each tracing to real evidence, with neither account selected as the true one; the coexistence of both accounts in the fabric is what "Competing Narratives" describes.

## Organisational Example

No attributable organisational example found in the corpus.

> **Illustration (candidate, not observed evidence):** two teams reading the same knowledge fabric each assemble a different connected account of why a release failed — the accounts are bridges between the same clusters of evidence, and governance inspects both rather than collapsing them into one approved story.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- understanding
- relationship
- cluster

## Diagram

```mermaid
flowchart TD
    Narrative["Narrative"]
    Understanding["Understanding"]
    Relationship["Relationship"]
    Cluster["Cluster"]
    Narrative -.-> Understanding
    Narrative -.-> Relationship
    Narrative -.-> Cluster
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class Narrative self
    class Understanding,Relationship,Cluster concept
    click Understanding href "../../concepts/understanding.html"
    click Relationship href "../../concepts/relationship.html"
    click Cluster href "../../concepts/cluster.html"
```

## Evidence

| Claim | Source |
|---|---|
| Narrative is a required initial lexicon term | `lattice/design-concerns/semantic-docs-generation.md#L231-246` |
| Patterns describe recurring structures; Competing Narratives is a named pattern | `lattice/design-concerns/semantic-docs-generation.md#L423-437` |
| Each journey should feel like a story | `lattice/design-concerns/semantic-docs-generation.md#L395` |
| Bridges connect clusters; Narrative is a bridge example alongside Understanding and Relationship | `lattice/design-concerns/content-graph-updates-spec.md#L406-417` |
| No canonical definition in registry; 3 incidental refs; no code | `lattice/docs/contracts/implementation-register.md#L127` |
| Shared-understanding corpus contains no "Narrative" matches (searched all 13 model docs) | Search note in `lattice/design-concerns/gap-evidence/narrative.md` |

## See Also

- `lattice/design-concerns/semantic-docs-generation.md` (Required Initial Lexicon; Patterns Domain)
- `lattice/design-concerns/content-graph-updates-spec.md` (Bridges)
- `lattice/docs/contracts/implementation-register.md`
- `lattice/design-concerns/gap-evidence/narrative.md` (search notes)
