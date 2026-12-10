---
title: Confidence
category: lexicon
concept: confidence
status: Draft
---

# Confidence

## Definition

Canonical Confidence is the Assertion's own confidence in its statement (chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L434). It records strength of belief in the statement as made (chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L435). It is Assertion semantics — a property of the canonical Assertion itself, not of any evaluation of it — and is Lattice-owned, carried on the Assertion and maintained with its lifecycle (chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L437-L440). This definition is specifically Canonical Confidence: Perspective, Relationship, Understanding and Governance Confidence are distinct derived or structural classes, each belonging to its own steward (chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L455-L473). Confidence is neither truth nor Fact Status; the orthogonality rule holds Confidence Family and Confidence Value as independent, never-coerced dimensions (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md#L78, L87).

## Why It Matters

Confidence and Fact Status are related but distinct: high confidence with low status is possible (a strongly believed but formally unevaluated claim), and low confidence with high status is possible (a governance-authorised statement whose support has weakened); both may influence one another and neither determines the other, and both contribute to challenge thresholds (chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L443-L453). The confidence-family registry of record is ratified at exactly fifty families, with any further addition requiring a new Authority act (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md#L126), and confidence records appear in all corpus journals and are reproduced in replay (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L27).

## What It Is Not

- Not Fact Status: Fact Status is the acceptance position — where the ecosystem stands; Canonical Confidence is strength of belief — how strongly the statement is believed (chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L443-L447).
- Not a derived evaluation of the same Assertion: Perspective Confidence, Relationship Confidence, Understanding Confidence and Governance Confidence are each reserved to their own steward and ADR; only Canonical Confidence is Assertion semantics (chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L455-L473).
- Not collapsible: a Historical-Belief 0.95 and a Scientific-Model 0.95 remain distinguishable — family, value, evidence basis and knowledge status are four independent dimensions, never collapsed (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md#L78); unknown families are refused, never coerced (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md#L87).
- Not a decision-maker: the governance boundary of record holds that Understanding Proposes — Governance Decides; every perspective journal carries the J-13 boundary and a journal without it is refused (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-PE-D6-perspective-execution-verification-report.md#L20).

## Human Example

The philosophy track declares distinct confidence families for distinct human evidential postures — Observed, Measured, Historical-Belief, Hypothesis, Scientific-Model and more (lattice/tests/descriptors/EX-P2.yaml#L31-L32). A held belief and a measured result can each carry a strength of belief without either being promoted over the other: a Historical-Belief 0.95 and a Scientific-Model 0.95 remain distinguishable (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md#L78). EX-L3 (CAN-9) explains confidence as a concept and why perspectives produce materially different outcomes from the same evidence (lattice/tests/descriptors/EX-L3.yaml#L5-L7).

## Organisational Example

A governance-authorised statement whose support has weakened carries high status with low confidence, while a strongly believed but formally unevaluated claim carries the reverse — both configurations are legitimate under the ratified independence rule (chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L449-L451). The fifty-family registry is the organisational surface of record: classification and strength never merge (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md#L78, L126).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- assertion
- belief
- confidence-family-registry
- evidence
- fact-status
- perspective

## Diagram

```mermaid
flowchart TD
    Confidence["Confidence"]:::self
    Assertion["Assertion"]:::concept
    Belief["Belief"]:::concept
    CFR["Confidence Family Registry"]:::concept
    Evidence["Evidence"]:::concept
    FactStatus["Fact Status"]:::concept
    Perspective["Perspective"]:::concept
    Confidence -.-> Assertion
    Confidence -.-> Belief
    Confidence -.-> CFR
    Confidence -.-> Evidence
    Confidence -.-> FactStatus
    Confidence -.-> Perspective
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    click Assertion href "../../concepts/assertion.html"
    click Belief href "../../concepts/belief.html"
    click CFR href "../../concepts/confidence-family-registry.html"
    click Evidence href "../../concepts/evidence.html"
    click FactStatus href "../../concepts/fact-status.html"
    click Perspective href "../../concepts/perspective.html"
```

## Evidence

| Claim | Source |
|---|---|
| Canonical Confidence is the Assertion's own confidence in its statement | chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L434-L435 |
| Assertion semantics; Lattice-owned, carried on the Assertion | chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L437-L440 |
| Fact Status = acceptance position; Confidence = strength of belief | chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L443-L447 |
| Both influence one another; neither determines the other; both feed challenge thresholds | chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L449-L453 |
| Distinct from Perspective/Relationship/Understanding/Governance Confidence | chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L455-L473 |
| Orthogonality rule; families distinguishable; never collapsed | chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md#L78 |
| Unknown families refused, never coerced | chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md#L87 |
| Registry ratified at fifty families | chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md#L126 |
| Understanding proposes, governance decides | chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-PE-D6-perspective-execution-verification-report.md#L20 |
| Human example: ten declared confidence families in EX-P2 | lattice/tests/descriptors/EX-P2.yaml#L31-L32 |

## See Also

- ADR-0117 — Fact Status and Behaviour Profiles, Determination 7 (`chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md`)
- LRV-REGISTER-ACT-02 — Confidence Family Registry (`chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md`)
- EX-L3 — What Is A Perspective? (`lattice/tests/descriptors/EX-L3.yaml`)
- EX-P2 — What Is Knowledge? (`lattice/tests/descriptors/EX-P2.yaml`)
