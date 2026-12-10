---
title: Assertion
category: lexicon
concept: assertion
status: Draft
---

# Assertion

## Definition

A Knowledge Assertion is the smallest authoritative unit of Knowledge stored within Lattice: a single concern expressed as a subject-verb-object statement (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L14-L16). Assertions are atomic — one Assertion represents one knowledge concern, and concerns are never bundled into compound assertions (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L18-L20). Assertions are canonical: they exist once, and Perspectives do not duplicate them — the ratified model is One Assertion, Many Interpretations (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L171-L176). A single Assertion is valid Knowledge, and Knowledge is not dependent upon Relationships (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L164-L165). An Assertion is not a Relationship, a Fact, an Engram, a Perspective or Lens, a Collection, or Understanding (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L280-L303). The typed persistence path enforces canonical ULID identity; raw provider admission is a separate surface (lattice/docs/assertion-path.md#L25).

## Why It Matters

The canonical-assertion model prevents fact drift, knowledge divergence, update inconsistency and lifecycle fragmentation — the four failure modes of duplicating one fact into many copies (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L179-L183). Assertions are the first identified canonical output representation of Lattice (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L307-L308). The ECOS-F ontology work was undertaken precisely to establish a stable conceptual foundation on which later architecture could be built (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L29-L31), and every corpus run admits its knowledge through the assertion estate: the decision-support capability's canonical support is the assertion `asrt-lrv-dec-1` (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L32).

## What It Is Not

Every boundary below is a ratified ruling of ADR-0116 Determination 6:

- Not **a Relationship** — relationships connect knowledge structures with an independent lifecycle; a relationship may be *stated within* an Assertion's text, but relationship formation from that content belongs to Synaptic (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L282-L288).
- Not **a Fact** — a Fact is an Assertion together with an assigned Fact Status, not a separate object (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L289-L291).
- Not **an Engram** — Engrams are understanding traces derived from Assertions; they never replace Assertions as the authoritative knowledge source (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L292-L294).
- Not **a Perspective or Lens** — perspectives interpret Assertions and are Registry Artefacts, never Knowledge Fabric artefacts (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L295-L297).
- Not **a Collection** — membership and visibility are Collection Model concerns (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L298-L300).
- Not **Understanding** — Understanding is a process, never an artefact (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L301-L303).

## Human Example

The Sun corpus (EX-SUN, canonical designation CAN-1) records human-scale assertions side by side: "the Sun is Ra, the solar deity and king of the gods" is held as belief, while "the Sun is a star, an enormous sphere of hot plasma in which hydrogen fuses into helium" is settled knowledge; the contradiction between them is preserved without reconciliation (lattice/tests/descriptors/EX-SUN.yaml#L74-L80, lattice/tests/descriptors/EX-SUN.yaml#L99-L105, lattice/tests/descriptors/EX-SUN.yaml#L127-L133). Each is one subject-verb-object concern — exactly one Assertion each, never merged.

## Organisational Example

"Project Atlas is governed by ADR-0114" is a single concern and a single Assertion; the supporting statement "ADR-0114 exists" is itself a separate Assertion that may act as evidence for the first (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L19-L20, chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L259-L262). The same example appears in the F:1 ontology as a canonical atomicity illustration (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L407-L412).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- knowledge
- evidence
- confidence
- fact-status
- perspective
- relationship

## Diagram

```mermaid
flowchart TD
    Assertion["Assertion"]:::self
    Knowledge["Knowledge"]:::concept
    Evidence["Evidence"]:::concept
    Confidence["Confidence"]:::concept
    FactStatus["Fact Status"]:::concept
    Perspective["Perspective"]:::concept
    Relationship["Relationship"]:::concept
    Assertion -.-> Knowledge
    Assertion -.-> Evidence
    Assertion -.-> Confidence
    Assertion -.-> FactStatus
    Assertion -.-> Perspective
    Assertion -.-> Relationship
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    click Knowledge href "../../concepts/knowledge.html"
    click Evidence href "../../concepts/evidence.html"
    click Confidence href "../../concepts/confidence.html"
    click FactStatus href "../../concepts/fact-status.html"
    click Perspective href "../../concepts/perspective.html"
    click Relationship href "../../concepts/relationship.html"
```

## Evidence

| Claim | Source |
|---|---|
| Assertion = smallest authoritative unit of Knowledge; single subject-verb-object concern | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L14-L16 |
| Atomic: one Assertion, one concern, no bundling | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L18-L20 |
| Canonical: exist once; One Assertion, Many Interpretations | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L171-L176 |
| A single Assertion is valid Knowledge; not dependent on Relationships | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L164-L165 |
| Not a Relationship / Fact / Engram / Perspective or Lens / Collection / Understanding | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L280-L303 |
| Typed path enforces canonical ULID identity | lattice/docs/assertion-path.md#L25 |
| Prevents fact drift, divergence, update inconsistency, lifecycle fragmentation | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L179-L183 |
| First identified canonical output representation of Lattice | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L307-L308 |
| Human example: Ra belief and modern-astronomy assertions preserved side by side | lattice/tests/descriptors/EX-SUN.yaml#L74-L80; lattice/tests/descriptors/EX-SUN.yaml#L99-L105; lattice/tests/descriptors/EX-SUN.yaml#L127-L133 |
| Organisational example: "Project Atlas is governed by ADR-0114" atomicity | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L407-L412 |

## See Also

- ADR-0116 — Knowledge Assertion Model (`chorais/docs/adr/ADR-0116-knowledge-assertion-model.md`)
- ADR-0115 — Knowledge Ontology Stewardship Foundations (`chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md`)
- Lattice Assertion Persistence Path (`lattice/docs/assertion-path.md`)
- F:1 Knowledge Ontology (`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md`)
- FA-Knowledge family contract (`lattice/contracts/families/fa-knowledge.yaml`)
