---
title: Evidence
category: lexicon
concept: evidence
status: Draft
---

# Evidence

## Definition

Evidence is itself Knowledge (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L259, chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L626). An Assertion may support another Assertion while remaining a first-class Assertion — "ADR-0114 exists" is Knowledge, and may act as evidence for "Project Atlas is governed by ADR-0114", which is also Knowledge (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L259-L262). The Evidence field records the Assertion's supporting basis and must maintain traceability: evidence entries resolve to identified artefacts, preserving the chain from statement to basis (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L264-L266). Evidence evaluation contributes to Fact Status and authority assessment; it does not assign them (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L267-L269).

## Why It Matters

Evidence gives every knowledge statement an inspectable chain from statement to basis (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L264-L266). The corpus exercises this directly: the "What Is Evidence?" example (EX-P4, CAN-6) is the canonical exercise of the distinction between evidence and assertion — what makes something evidence rather than assertion, and whether the same evidence can support competing claims (lattice/tests/descriptors/EX-P4.yaml#L1-L7). The Evidence journey of record is validated against the accepted S6A/S7 estates (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L278), and the evidence capability carries canonical support at strength E5 (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L25).

## What It Is Not

- Not a status-assigner: evidence contributes to Fact Status and authority assessment but does not assign either — status assignment and authority are separate concerns of record (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L267-L269).
- Not a Relationship: where evidential support is modelled as traversable fabric structure between Assertions, that structure is a Relationship and falls to the Relationship model; the Evidence field itself remains the Assertion-recorded basis (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L271-L276).
- Not outside Knowledge: evidence supports Knowledge while remaining Knowledge itself (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L648-L650).
- Not one collapsed family: evidence of many confidence families — observed, measured, testimonial, anecdotal, statistical, experimental, documentary, modelled — stands side by side, each a distinct evidential posture, none collapsed into another (lattice/tests/descriptors/EX-P4.yaml#L8-L11).

## Human Example

The Sun corpus records a human-scale evidence record: "Direct observation: the Sun rises in the east, arcs across the sky and sets in the west" — these are recorded observations of what happens; they record no cause, no mechanism and no identity (lattice/tests/descriptors/EX-SUN.yaml#L59-L64). The same observations stand beneath competing accounts — the geocentric model and modern astronomy — preserved side by side without reconciliation (lattice/tests/descriptors/EX-SUN.yaml#L118-L125). The philosophy track further asks whether the same evidence can support competing claims (underdetermination) and whether anecdote or statistics is evidence of what — both preserved with the Disputed confidence family (lattice/tests/descriptors/EX-P4.yaml#L29-L31).

## Organisational Example

"ADR-0114 exists" is Knowledge, and may act as evidence for "Project Atlas is governed by ADR-0114", which is also Knowledge (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L259-L262). The F:1 ontology records the same pair: the first assertion may act as Evidence for the second, so evidence supports Knowledge while remaining Knowledge itself (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L632-L650).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- assertion
- knowledge
- confidence
- fact-status
- provenance

## Diagram

```mermaid
flowchart TD
    Evidence["Evidence"]:::self
    Assertion["Assertion"]:::concept
    Knowledge["Knowledge"]:::concept
    Confidence["Confidence"]:::concept
    FactStatus["Fact Status"]:::concept
    Provenance["Provenance"]:::concept
    Evidence -.-> Assertion
    Evidence -.-> Knowledge
    Evidence -.-> Confidence
    Evidence -.-> FactStatus
    Evidence -.-> Provenance
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    click Assertion href "../../concepts/assertion.html"
    click Knowledge href "../../concepts/knowledge.html"
    click Confidence href "../../concepts/confidence.html"
    click FactStatus href "../../concepts/fact-status.html"
    click Provenance href "../../concepts/provenance.html"
```

## Evidence

| Claim | Source |
|---|---|
| Evidence is itself Knowledge | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L259; chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L626 |
| An Assertion may support another while remaining Knowledge | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L259-L262 |
| Traceability: entries resolve to identified artefacts, preserving statement-to-basis chain | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L264-L266 |
| Contributes to assessment; does not assign Fact Status or authority | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L267-L269 |
| Traversable support structure is a Relationship, not the Evidence field | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L271-L276 |
| Human example: direct observation records what happens, no cause or identity | lattice/tests/descriptors/EX-SUN.yaml#L59-L64 |
| Same evidence beneath competing claims; underdetermination preserved | lattice/tests/descriptors/EX-P4.yaml#L29-L31; lattice/tests/descriptors/EX-SUN.yaml#L118-L125 |
| Organisational example: "ADR-0114 exists" as evidence | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L632-L650 |

## See Also

- ADR-0116 — Knowledge Assertion Model, Determination 5 (`chorais/docs/adr/ADR-0116-knowledge-assertion-model.md`)
- F:1 Knowledge Ontology, §13 Evidence (`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md`)
- EX-P4 — What Is Evidence? (`lattice/tests/descriptors/EX-P4.yaml`)
- FA-Knowledge family contract, Evidence field (`lattice/contracts/families/fa-knowledge.yaml#L86-L95`)
