---
title: Perspective
category: lexicon
concept: perspective
status: Draft
---

# Perspective

## Definition

Perspective = why — the interpretive stance or purpose (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L214). A Perspective defines what is important, relevant or significant; the same information may produce different outcomes when viewed through different perspectives; a Perspective does not create knowledge — it determines significance (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L173-L193). A Perspective is a canonical, versioned Registry Artefact registered as an executable representation assembling an ordered Lens Chain, with identity, purpose, governance rules, scope, lifecycle, lineage and metadata; the composition order is part of the deterministic definition (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L228-L233). Perspectives do not duplicate Assertions: Assertions exist once, and perspective interpretations are derived — One Assertion, Many Interpretations (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L171-L176). Composition, not structural inheritance, is ratified (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L234-L237).

## Why It Matters

The One Assertion, Many Interpretations principle prevents fact drift, knowledge divergence, update inconsistency and lifecycle fragmentation while allowing many legitimate readings of the same canonical statement (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L174-L183). Perspective conditioning is the widest-evidence capability in the programme: every corpus journal is per-perspective, with closure act and execution packs verified and replayed (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L26). EX-SUN (CAN-1) demonstrates perspective conditioning in action on an external subject, and CAN-9 explains perspective as a concept — an intentional pedagogy pair, not duplication (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L219, L239).

## What It Is Not

- Not Knowledge: a Lens is not a Knowledge Artefact and not an Understanding; no lens or perspective state ever acquires Fact Status, Canonical Confidence or any ADR-0117 epistemic property (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L223-L227). A Perspective does not create knowledge (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L191-L193).
- Not an owner of duplicated Assertions: Perspectives do not duplicate Assertions; perspective interpretations are derived and may be invalidated and recomputed when an Assertion changes (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L171-L176, L185-L189).
- Not a Knowledge Fabric artefact: perspectives are Registry Artefacts stewarded by RegistryHub (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L295-L297).
- Not replaced by Topology: perspectives *interpret* topology; the protected concept itself remains unchanged (lattice/design-concerns/candidates/interview-sessions/topology-session.md#L304).

## Human Example

The Sun corpus asks "What is the Sun?" and holds the ancient-Egyptian perspective's answer — the Sun is Ra, the solar deity and king of the gods — beside the modern-astronomy perspective's answer — the Sun is a star powered by hydrogen fusion; the two assertions assign the Sun incompatible identities, both recorded side by side, with no reconciliation forced by the corpus (lattice/tests/descriptors/EX-SUN.yaml#L74-L80, L99-L105, L127-L133).

## Organisational Example

Given one information set — Alice, Bob, Madrid, June, Rain — the Family Perspective finds Alice, Bob and Madrid most significant, while the Meteorological Perspective finds Madrid, June and Rain most significant (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L233-L283). The same information, different perspectives, different significance — and the underlying information is not duplicated or altered.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- lens
- assertion
- understanding
- engram
- conflict

## Diagram

```mermaid
flowchart TD
    Perspective["Perspective"]:::self
    Lens["Lens"]:::concept
    Assertion["Assertion"]:::concept
    Understanding["Understanding"]:::concept
    Engram["Engram"]:::concept
    Conflict["Conflict"]:::concept
    Perspective -.-> Lens
    Perspective -.-> Assertion
    Perspective -.-> Understanding
    Perspective -.-> Engram
    Perspective -.-> Conflict
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    click Lens href "../../concepts/lens.html"
    click Assertion href "../../concepts/assertion.html"
    click Understanding href "../../concepts/understanding.html"
    click Engram href "../../concepts/engram.html"
    click Conflict href "../../concepts/conflict.html"
```

## Evidence

| Claim | Source |
|---|---|
| Perspective = why; Lens = how; Assertion = what is known | chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L211-L219 |
| Perspective defines significance; does not create knowledge | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L173-L193 |
| Registry artefact assembling an ordered Lens Chain; composition order deterministic | chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L228-L233 |
| No duplicated Assertions; interpretations derived and recomputable | chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L171-L176, L185-L189 |
| No epistemic property ever | chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L223-L227 |
| Not a Knowledge Fabric artefact | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L295-L297 |
| Human example: Ra vs star under two perspectives, contradiction preserved | lattice/tests/descriptors/EX-SUN.yaml#L74-L80, L99-L105, L127-L133 |
| Organisational example: family vs meteorological significance over one information set | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L233-L283 |

## See Also

- ADR-0121 — Perspective and Lens Registry Model (`chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md`)
- F:1 Knowledge Ontology, §5 Perspective (`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md`)
- F:4 Perspective Model (`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/perspective-model.md`)
- EX-SUN — What Is The Sun? (`lattice/tests/descriptors/EX-SUN.yaml`)
- EX-L3 — What Is A Perspective? (`lattice/tests/descriptors/EX-L3.yaml`)
