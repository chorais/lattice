---
title: Belief
category: lexicon
concept: belief
status: Draft
---

# Belief

## Definition

No canonical definition of Belief is recorded; the concept's definition_state is Missing and its meaning_state is Unresolved. The recorded boundary finds only that Belief is named in the narrative and lexicon list, and that Canonical Confidence records strength of belief.

> **Candidate synthesis — no canonical definition recorded:** A belief is a held position a person or system asserts — one of the things people hold in a world where knowledge is rarely singular. Lattice does not model Belief as an object class of its own: the strength of belief in a statement is recorded as the statement's Canonical Confidence, the Assertion's own confidence in its statement as made, which is distinct from Fact Status (the acceptance position — where the ecosystem stands). This entry records that carriage relationship and refuses to invent a standalone Belief definition from it.

## Why It Matters

Belief is why Lattice exists as a navigation structure rather than a single source of truth: people hold beliefs, and Lattice provides structure for navigating multiple understandings rather than collapsing them. The Fact Status/Canonical Confidence distinction matters operationally: high confidence with low status is possible (a strongly believed but formally unevaluated claim), and low confidence with high status is possible (a governance-authorised statement whose support has weakened) — both may influence one another, neither determines the other. The corpus exercises belief systems as first-class knowledge subjects, and the accepted validation estate includes "Show me Belief" as a journey of record.

## What It Is Not

- **Not Fact Status** — Fact Status is the acceptance position; Canonical Confidence is strength of belief; the two are related but distinct and neither determines the other.
- **Not an implemented object class** — the implementation scan found no independent realisation; canonical Confidence records belief strength, per the recorded boundary.
- **Not the same as Knowledge** — belief systems are carried as first-class knowledge subjects: held as belief systems of their holders, acted upon in practice, while the contradictions between them remain visible without reconciliation and no privileged belief is selected.
- **Not adjudicated by confidence** — no source records Belief as resolved or selected by confidence strength; the corpus preserves competing beliefs side by side.

## Human Example

The corpus example of record is **EX-B1, "Different Understandings Of The Afterlife"**: five competing accounts of what happens after death — the Egyptian journey to judgement, the Greek house of Hades, the Norse halls of the slain, the resurrection-and-judgement account and the cyclical rebirth account — each stand as a belief system of its holders, acted upon in cult, funerary practice and daily life, while the preserved contradictions between them remain visible without reconciliation and no privileged belief is selected.

## Organisational Example

**EX-B2, "What Is Justice?"** carries competing accounts of what justice is — giving each their due, repairing harm, producing the greatest welfare, divine command, and agreement among the governed — as separate evidence records held simultaneously without collapse, with the accounts practised in law, custom and court. The validation estate records the belief journey (J3) as accepted, pairing justification examples with the S7 belief estate.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- confidence
- assertion
- fact-status
- knowledge

## Diagram

```mermaid
flowchart TD
    Belief["Belief"]
    Confidence["Confidence"]
    Assertion["Assertion"]
    FactStatus["Fact Status"]
    Knowledge["Knowledge"]
    Belief -.-> Confidence
    Belief -.-> Assertion
    Belief -.-> FactStatus
    Belief -.-> Knowledge
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class Belief self
    class Confidence,Assertion,FactStatus,Knowledge concept
    click Confidence href "../../concepts/confidence.html"
    click Assertion href "../../concepts/assertion.html"
    click FactStatus href "../../concepts/fact-status.html"
    click Knowledge href "../../concepts/knowledge.html"
```

## Evidence

| Claim | Source |
|---|---|
| Beliefs listed among what people hold; knowledge is rarely singular | `lattice/design-concerns/repository-layout-spec.md#L36-46` |
| Canonical Confidence is the Assertion's own confidence; records strength of belief as made | `chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L429-435` |
| Fact Status = acceptance position; Canonical Confidence = strength of belief; neither determines the other | `chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L441-453` |
| Belief is a required initial lexicon term | `lattice/design-concerns/semantic-docs-generation.md#L231-250` |
| No independent realisation; canonical Confidence records belief strength | `lattice/docs/contracts/implementation-register.md#L122` |
| Human example: EX-B1 five afterlife accounts as belief systems, no privileged belief selected | `lattice/tests/descriptors/EX-B1.yaml#L43-58` |
| Organisational example: EX-B2 competing accounts of justice held without collapse | `lattice/tests/descriptors/EX-B2.yaml#L43-53` |
| CAN-4 (EX-P2) covers knowledge, belief, justification | `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L222` |
| J3 belief journey of record: justification examples + S7 estate EX-B1/EX-B2 | `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L277` |
| Corroborating corpus: S7 (EX-B1/B2/C1/C2) accepted | `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L232` |

## See Also

- `chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md` (Determination 7 — Canonical Confidence)
- `lattice/tests/descriptors/EX-B1.yaml`, `lattice/tests/descriptors/EX-B2.yaml`
- `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md`
- `lattice/design-concerns/repository-layout-spec.md` (Core Narrative)
