---
title: Lens
category: lexicon
concept: lens
status: Draft
---

# Lens

## Definition

Lens = how — the configured mechanism of understanding (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L215). Lenses are canonical, versioned Registry Artefacts that own preference and interpretive context, never meaning and never knowledge (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L206-L208). Thresholds select and weight interpretation; they never modify: Fact and Confidence Thresholds are selection criteria over which Assertions an interpretation attends to, and neither ever modifies, assigns or demotes Fact Status, any confidence class, or Relationship Acceptance State (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L310-L314). Lens vocabulary is references to registry identities, never the creation of meaning: the Vocabulary field stores references to registry entry identities and does not embed semantics (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L327-L337). A Lens does not create Knowledge; a Lens influences Understanding (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/perspective-model.md#L133-L135).

## Why It Matters

Lenses are how interpretation is shaped without mutating what is known: within the boundary, lenses may prioritise, weight, filter, rank and suppress the *interpretation* of referenced types without altering the types themselves (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L338-L340). One Lens serves many Perspectives; lenses are reused across Perspectives without coupling — reuse creates no ownership, dependency or lifecycle coupling (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L234-L237). Lens chain execution with an eligibility set is a realised runtime capability, canonically supported by CAN-1 and CAN-9, with lens carriage in all journals and replay (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L48).

## What It Is Not

- Not a Knowledge Artefact and not an Understanding: a Lens may be persisted, versioned, governed, shared and composed without becoming knowledge (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L223-L225).
- Not an Assertion, Relationship or Engram: Lenses do not become knowledge artefacts of any class (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/perspective-model.md#L3905-L3911).
- Not a modifier: thresholds select; they never modify, assign or demote Fact Status, confidence or Relationship Acceptance State (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L310-L314).
- Not a definer of meaning: a lens can never create, rename, redefine or approve a vocabulary entry — new types enter solely through the registry supplier pipeline with Governance acceptance (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L341-L345).
- Not knowledge state: preference state on a lens has no epistemic authority and never appears as a field on Assertions, Relationships or Engrams (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L319-L322).

## Human Example

In the Sun corpus, the ptolemaic-medieval interpretive model and modern astronomy are two interpretive mechanisms over the same recorded sky: the geocentric record asserts the Sun circles the Earth, the modern record asserts the Earth orbits the Sun; both are recorded side by side and no reconciliation is forced (lattice/tests/descriptors/EX-SUN.yaml#L90-L96, L118-L125). The lens-divergence demonstration of record is exactly this ptolemaic vs modern contrast at CAN-1 (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L48).

## Organisational Example

A lens's thresholds determine which Assertions an interpretation attends to — selection boundaries over Fact Status and confidence values — without modifying them (chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L310-L314). An organisational corpus may therefore hold evidence of many families side by side — observed, measured, testimonial, statistical, documentary, modelled, none collapsed into another (lattice/tests/descriptors/EX-P4.yaml#L8-L11) — while a lens weights which of them an interpretation prioritises, and the corpus itself remains unchanged.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- perspective
- understanding
- conflict
- resolution
- knowledge

## Diagram

```mermaid
flowchart TD
    Lens["Lens"]:::self
    Perspective["Perspective"]:::concept
    Understanding["Understanding"]:::concept
    Conflict["Conflict"]:::concept
    Resolution["Resolution"]:::concept
    Knowledge["Knowledge"]:::concept
    Lens -.-> Perspective
    Lens -.-> Understanding
    Lens -.-> Conflict
    Lens -.-> Resolution
    Lens -.-> Knowledge
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    click Perspective href "../../concepts/perspective.html"
    click Understanding href "../../concepts/understanding.html"
    click Conflict href "../../concepts/conflict.html"
    click Resolution href "../../concepts/resolution.html"
    click Knowledge href "../../concepts/knowledge.html"
```

## Evidence

| Claim | Source |
|---|---|
| Lens = how; the configured mechanism of understanding | chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L211-L219 |
| Registry Artefacts owning preference and interpretive context, never meaning or knowledge | chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L206-L208 |
| Thresholds select; they never modify | chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L310-L314 |
| Vocabulary references registry identities, never creates meaning | chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L327-L340 |
| Lenses may not extend or self-accept vocabulary | chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L341-L345 |
| A Lens does not create Knowledge; influences Understanding | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/perspective-model.md#L133-L135 |
| Lenses do not become Assertions, Relationships or Engrams | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/perspective-model.md#L3905-L3911 |
| Human example: ptolemaic vs modern divergence at CAN-1 | lattice/tests/descriptors/EX-SUN.yaml#L90-L96, L118-L125; chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L48 |

## See Also

- ADR-0121 — Perspective and Lens Registry Model (`chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md`)
- F:4 Perspective Model (`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/perspective-model.md`)
- EX-SUN — What Is The Sun? (`lattice/tests/descriptors/EX-SUN.yaml`)
- FA-Lens generated contract (`lattice/docs/contracts/generated/FA-LENS.md`)
