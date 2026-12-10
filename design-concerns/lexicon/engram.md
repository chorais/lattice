---
title: Engram
category: lexicon
concept: engram
status: Draft
---

# Engram

## Definition

An Engram is a persistent understanding trace: the recorded outcome of an Understanding Event performed over one or more assertions, relationships or existing engrams, preserving the resulting understanding for future use. It is an Understanding-layer artefact — what was understood — distinct from assertions (what is known) and relationships (what is connected). Engrams reference rather than copy their sources: assertions remain authoritative within Lattice, and an engram must never become an independent source of truth. Divergence is expected — multiple engrams may reference the same assertion set while reaching different understandings, and Engram Conflict is not Assertion Conflict. An engram is a first-class, independently addressable, governable fabric artefact and a valid relationship participant.

## Why It Matters

Lattice needs the Engram because understanding — not just knowledge — must persist. The corpus places the engram as the answer to "What Was Understood", completing the chain Assertion = what is known, Relationship = what is connected, Engram = what is understood. Engrams make understanding retrievable: an Understanding Engine may retrieve engrams first rather than querying individual assertions, and materialised engrams act as an understanding cache or knowledge rollup. They also tame relationship sprawl: instead of thousands of low-level relationships, higher-order understanding relationships can be established between engrams. In the implementation estate the concept is realised (engram candidates built at generation stage RS-14, complete attribution required at craft, with only governance promoting a candidate).

## What It Is Not

- **Not Knowledge, an Assertion or a Relationship** — the ratified classification explicitly excludes each.
- **Not a Lens or a Perspective** — provenance and identity of lenses/perspectives may be recorded on the engram, but the engram is not itself an interpretation mechanism.
- **Not a derived view or a replacement store for Knowledge** — engrams reference rather than copy; they never become replacement stores for assertions or relationships.
- **Not an independent source of truth** — engrams should not introduce assertions that cannot be traced back to source knowledge or source understanding artefacts.
- **Not an aggregation of its inputs** — engram composition is an Understanding Event, not an aggregation event; combining engrams produces a new understanding trace, not a union.
- **Not automatically invalidated when a source assertion changes** — knowledge challenges and understanding challenges are separate concerns; a challenge to knowledge does not directly challenge the engram.

## Human Example

The shared-understanding corpus records a human-scale relationship example: a "Family Holiday Engram" supported by a "Travel Booking Engram" — one understanding of a family holiday supported by the narrower understanding of its bookings. Users may also discover engrams directly: the corpus offers "Family Holiday 2026" as a named understanding artefact useful independently of the assertions behind it.

## Organisational Example

At organisational scale the corpus records "Governance Engram contradicts Engineering Engram" — two understandings over the same fabric that diverge without either being wrong at the knowledge level — and "Provider Risk Analysis" and "Project Atlas Governance Review" as named, discoverable understanding artefacts. Engram-level relationship abstraction then lets an organisation model divergence explicitly instead of proliferating assertion-level links.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- assertion
- relationship
- understanding
- understanding-event
- understanding-artefact
- perspective

## Diagram

```mermaid
flowchart TD
    Engram["Engram"]
    Assertion["Assertion"]
    Relationship["Relationship"]
    Understanding["Understanding"]
    UnderstandingEvent["Understanding Event"]
    UnderstandingArtefact["Understanding Artefact"]
    Perspective["Perspective"]
    Engram -.-> Assertion
    Engram -.-> Relationship
    Engram -.-> Understanding
    Engram -.-> UnderstandingEvent
    Engram -.-> UnderstandingArtefact
    Engram -.-> Perspective
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class Engram self
    class Assertion,Relationship,Understanding,UnderstandingEvent,UnderstandingArtefact,Perspective concept
    click Assertion href "../../concepts/assertion.html"
    click Relationship href "../../concepts/relationship.html"
    click Understanding href "../../concepts/understanding.html"
    click UnderstandingEvent href "../../concepts/understanding-event.html"
    click UnderstandingArtefact href "../../concepts/understanding-artefact.html"
    click Perspective href "../../concepts/perspective.html"
```

## Evidence

| Claim | Source |
|---|---|
| Engram is a persistent understanding trace recording the outcome of an Understanding Event | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L76-78` |
| Ratified determination: Engram = Persistent Understanding Trace over Assertions, Relationships, existing Engrams | `chorais/docs/adr/ADR-0122-engram-model.md#L271-288` |
| Engrams represent "What Was Understood" | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L64-68` |
| Assertion = What Is Known, Engram = What Is Understood | `chorais/docs/adr/ADR-0122-engram-model.md#L312-314` |
| First-class, addressable, governable artefact; exclusion list (Knowledge, Assertion, Relationship, Lens/Perspective, derived view, replacement store) | `chorais/docs/adr/ADR-0122-engram-model.md#L290-307` |
| Engrams reference, not copy; not replacement stores; Engram Conflict is not Assertion Conflict; One Assertion, Many Interpretations | `chorais/docs/adr/ADR-0122-engram-model.md#L331-359` |
| Engram must not become an independent source of truth | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L215` |
| Composition is an Understanding Event, not an aggregation event | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L1479` |
| Challenge separation: knowledge challenges and understanding challenges are separate | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L1104-1112` |
| Understanding-first retrieval; engram as understanding cache | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L1238-1246` |
| Relationship sprawl reduction via engram-level relationships | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L948-964` |
| Human example: Family Holiday Engram supported_by Travel Booking Engram; Governance Engram contradicts Engineering Engram | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L876-894` |
| User-discoverable engrams: Family Holiday 2026, Project Atlas Governance Review, Provider Risk Analysis | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L1268-1281` |
| Engram construction transforms Understanding Results into Engram Candidates | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md#L701-705` |
| Understanding record structure contains no Engram construction/staging machinery (boundary) | `lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L60` |
| Engram carries exactly-one Understanding Event reference | `lattice/docs/contracts/generated/FA-ENGRAM.md#L30` |
| Every engram craft carries complete attribution; no anonymous creation | `lattice/internal/operator/attribution.go#L10-23` |
| RS-14 Engram Candidate Construction implemented | `lattice/docs/contracts/implementation-register.md#L74` |

## See Also

- `chorais/docs/adr/ADR-0122-engram-model.md` (Engram Model, Ratified)
- `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md` (F:5 Engram Model)
- `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md`
- `lattice/docs/contracts/generated/FA-ENGRAM.md`
- `lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md`
- `lattice/docs/contracts/implementation-register.md`
