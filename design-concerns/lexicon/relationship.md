---
title: Relationship
category: lexicon
concept: relationship
status: Draft
---

# Relationship

## Definition

A Relationship is an independent, first-class Knowledge Fabric artefact that represents meaning between two or more Knowledge Structures (chorais/docs/adr/ADR-0118-relationship-model.md#L251-L257). It is a fabric artefact, not a property of any other artefact (chorais/docs/adr/ADR-0118-relationship-model.md#L261). It is not an Assertion — it is not Knowledge, carries no Statement, and possesses no canonical Fact Status (chorais/docs/adr/ADR-0118-relationship-model.md#L262-L263). It is not a derived view: it persists as an independently addressable artefact with its own identity (chorais/docs/adr/ADR-0118-relationship-model.md#L264-L265). It has an independent lifecycle and may evolve while the Assertion remains unchanged (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L196-L205). Relationships may connect Assertion↔Assertion, Assertion↔Engram and Engram↔Engram (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L196-L198).

## Why It Matters

The Knowledge Fabric *is* dependent upon Relationships, unlike Knowledge itself: the Fabric is the combination of Assertions and Relationships distributed and organised within Lattice (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L208-L210). Relationships carry meaning between knowledge structures while Assertions carry knowledge, and this division lets an Assertion remain unchanged while its Relationships evolve (chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L204-L205). The F:6 foundational principle records the split plainly: Assertions represent Knowledge; Relationships represent Meaning (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L52-L62).

## What It Is Not

- Not an Assertion, not Knowledge: no Statement, no canonical Fact Status (chorais/docs/adr/ADR-0118-relationship-model.md#L262-L263).
- Not a derived view: independently addressable with its own identity (chorais/docs/adr/ADR-0118-relationship-model.md#L264-L265).
- Not under Lattice's mutation authority: Relationships are stewarded by Synaptic; Lattice remains the sole steward of Assertions, and no relationship act mutates an Assertion (chorais/docs/adr/ADR-0118-relationship-model.md#L266-L268).
- Not the same as a relationship *stated within* an Assertion: a Relationship may be stated within an Assertion's text — the statement is Assertion content, while relationship formation, classification and lifecycle arising from that content are Synaptic's responsibility (chorais/docs/adr/ADR-0118-relationship-model.md#L269-L273).
- Not necessarily explicitly stated: some relationships are asserted; others emerge through Synaptic correlation and may not be explicitly stated anywhere (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L484-L512).

## Human Example

The F:1 ontology gives a human-scale emergent relationship: a Family Holiday Engram relates_to a Tour Operator Engram — such relationships emerge through Synaptic correlation and may not be explicitly stated anywhere (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L504-L512).

## Organisational Example

"Project Atlas is governed by ADR-0114" states a relationship explicitly: the relationship exists within the assertion itself (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L490-L494). The statement remains Assertion content; relationship formation, classification and lifecycle from that content are Synaptic's responsibility (chorais/docs/adr/ADR-0118-relationship-model.md#L269-L273). The contract surface records the Relationship as a field-level-implemented class with lifecycle independence and referenced-never-embedded participants (lattice/contracts/families/fa-knowledge.yaml#L169-L182).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- assertion
- engram
- knowledge-fabric
- conflict
- provenance

## Diagram

```mermaid
flowchart TD
    Relationship["Relationship"]:::self
    Assertion["Assertion"]:::concept
    Engram["Engram"]:::concept
    KnowledgeFabric["Knowledge Fabric"]:::concept
    Conflict["Conflict"]:::concept
    Provenance["Provenance"]:::concept
    Relationship -.-> Assertion
    Relationship -.-> Engram
    Relationship -.-> KnowledgeFabric
    Relationship -.-> Conflict
    Relationship -.-> Provenance
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    click Assertion href "../../concepts/assertion.html"
    click Engram href "../../concepts/engram.html"
    click KnowledgeFabric href "../../concepts/knowledge-fabric.html"
    click Conflict href "../../concepts/conflict.html"
    click Provenance href "../../concepts/provenance.html"
```

## Evidence

| Claim | Source |
|---|---|
| Independent, first-class Knowledge Fabric artefact representing meaning between two or more Knowledge Structures | chorais/docs/adr/ADR-0118-relationship-model.md#L251-L257 |
| Fabric artefact, not a property of another artefact | chorais/docs/adr/ADR-0118-relationship-model.md#L261 |
| Not an Assertion: not Knowledge, no Statement, no canonical Fact Status | chorais/docs/adr/ADR-0118-relationship-model.md#L262-L263 |
| Not a derived view: independently addressable with own identity | chorais/docs/adr/ADR-0118-relationship-model.md#L264-L265 |
| Stewarded by Synaptic; no relationship act mutates an Assertion | chorais/docs/adr/ADR-0118-relationship-model.md#L266-L273 |
| Independent lifecycle; Assertion may remain unchanged while Relationships evolve | chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L196-L205 |
| Knowledge Fabric is dependent upon Relationships | chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L208-L210 |
| Human example: emergent Family Holiday ↔ Tour Operator relationship | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L504-L512 |
| Organisational example: asserted relationship within "Project Atlas is governed by ADR-0114" | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L490-L494 |

## See Also

- ADR-0118 — Relationship Model (`chorais/docs/adr/ADR-0118-relationship-model.md`)
- ADR-0115 — Knowledge Ontology Stewardship Foundations (`chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md`)
- F:1 Knowledge Ontology, §10 Relationships (`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md`)
- FA-Relationship contract (`lattice/docs/contracts/generated/FA-RELATIONSHIP.md`)
