---
title: Cluster
category: lexicon
concept: cluster
status: Draft
---

# Cluster

## Definition

No canonical definition of Cluster is recorded; the concept's definition_state is Missing and its meaning_state is Unresolved. The concept is recorded as a named lexicon requirement and a graph/visual grouping motif, not a discovered canonical object class.

> **Candidate synthesis — no canonical definition recorded:** A Cluster is a grouping of highly-related understanding within the knowledge topology — the graph-level shape in which related concepts, assertions and engrams come to sit near one another. In the recorded sources the term appears as a documentation-design and visualisation requirement (the graph "should naturally form" clusters; highly-related understanding should form Knowledge Clusters) with example clusters named by theme. No source defines Cluster as a canonical object class, and this entry does not promote the grouping motif to one.

## Why It Matters

Cluster names the organisational layer of the knowledge fabric: without it, the documentation experience collapses into menu sections rather than connected understanding. The content-graph specification requires that the graph naturally form clusters (with bridges and hubs alongside), and the theme requires groups of highly-related understanding to form Knowledge Clusters rather than menu sections. Documentation generation for the concept is mandated by the required initial lexicon.

## What It Is Not

- **Not a canonical object class** — no discovered source defines Cluster as a discoverable or addressable artefact class; the implementation scan found zero identifier references ("graph/visual grouping motif only, per the recorded boundary").
- **Not a menu section** — the theme explicitly requires Knowledge Clusters *rather than* menu sections.
- **Not the same as the Knowledge Fabric** — the fabric is the combination of assertions and relationships distributed and organised within Lattice; clusters are a grouping motif within that organisation, not its definition.
- **Not every corpus use of "cluster"** — contextual usages exist, e.g. "Engram Processing Clusters" in the distributed-fabric model is a deployment-capability usage and must not be conflated with the lexicon concept.

## Human Example

No attributable human example found in the corpus; the recorded sources name example clusters only at theme level (Confidence Cluster, Evidence Cluster, Perspective Cluster, Engram Cluster).

> **Illustration (candidate, not observed evidence):** a person studying a question in Lattice finds that the material they need is gathered — the confidence-bearing material sits together, the evidence sits together — so they navigate a neighbourhood of related understanding instead of a flat list of documents.

## Organisational Example

No attributable organisational example found in the corpus; the implementation register records the concept as NotStarted with zero code references.

> **Illustration (candidate, not observed evidence):** an organisation's governance understanding and engineering understanding each gather into their own dense neighbourhoods, with bridges where they touch — reviewers can see at a glance where understanding is grouped and where it is disconnected.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- topology
- knowledge-fabric
- understanding

## Diagram

```mermaid
flowchart TD
    Cluster["Cluster"]
    Topology["Topology"]
    KnowledgeFabric["Knowledge Fabric"]
    Understanding["Understanding"]
    Cluster -.-> Topology
    Cluster -.-> KnowledgeFabric
    Cluster -.-> Understanding
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class Cluster self
    class Topology,KnowledgeFabric,Understanding concept
    click Topology href "../../concepts/topology.html"
    click KnowledgeFabric href "../../concepts/knowledge-fabric.html"
    click Understanding href "../../concepts/understanding.html"
```

## Evidence

| Claim | Source |
|---|---|
| Cluster is a required initial lexicon term | `lattice/design-concerns/semantic-docs-generation.md#L231-245` |
| The graph should naturally form Clusters; example clusters (Confidence, Evidence, Perspective, Engram) | `lattice/design-concerns/content-graph-updates-spec.md#L384-402` |
| Groups of highly-related understanding form Knowledge Clusters rather than Menu Sections | `lattice/design-concerns/lattice-theme.md#L448-460` |
| No canonical object class: 0 identifier refs, "graph/visual grouping motif only, per the recorded boundary" | `lattice/docs/contracts/implementation-register.md#L123` |
| Knowledge Fabric definition (assertions + relationships distributed and organised) | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L586-598` |
| Contextual "Engram Processing Clusters" deployment usage | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/distributed-fabric-model.md#L4630-4640` |
| Definition Missing / meaning Unresolved (recorded state, pack input) | `lattice/design-concerns/lexicon/cluster.md` (record boundary per `/tmp/lattice-lexicon/packs/cluster.json`) |

## See Also

- `lattice/design-concerns/content-graph-updates-spec.md` (Knowledge Topology Requirements)
- `lattice/design-concerns/lattice-theme.md` (Cognitive Clusters)
- `lattice/design-concerns/semantic-docs-generation.md` (Required Initial Lexicon)
- `lattice/docs/contracts/implementation-register.md`
