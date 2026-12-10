---
title: Evolution
category: lexicon
concept: evolution
status: Draft
---

# Evolution

## Definition

Evolution is the first-class ontological position that knowledge can change without being rewritten: "Knowledge may evolve. Knowledge Statements remain stable. Knowledge Characteristics may evolve. Evolution is observation-driven, candidate-producing and policy-gated. Evolution does not determine Knowledge truth" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1170). Its artefacts — Evolution State, Evolution Evidence, Evolution Candidates — are first-class fabric artefacts alongside Knowledge and Relationships (knowledge-ontology.md#L1176). The foundation runtime "assembles re-evaluation inputs and records the trigger event. It never executes re-evaluation" (lattice/internal/evolution/doc.go#L9).

## Why It Matters

Understanding changes: evidence accumulates, interpretations shift, and a knowledge fabric that could only rewrite itself would destroy its own history. Evolution answers this by splitting the movement from the truth — statements stay stable while characteristics evolve, and the change is "observation-driven, candidate-producing and policy-gated" (knowledge-ontology.md#L1170), never self-executing and never truth-determining. The runtime separation is enforced in code: "Engines Propose, Governance Decides — the runtime assembles inputs and persists a trigger-event record; it grants nothing and decides nothing" (lattice/internal/evolution/doc.go#L17). When governance has decided, a separate execution layer realises the consequence — "Understanding Proposes · Governance Decides · Execution Realises" — with the runtime recording decisions it "never decide[s]" (lattice/internal/stimulus/behaviour/execution.go#L22). Evolution is therefore how a knowledge system stays corrigible without becoming unstable.

## What It Is Not

- Evolution **does not determine Knowledge truth**. "Evolution does not determine Knowledge truth" (knowledge-ontology.md#L1173).
- Evolution does **not rewrite Knowledge statements**: "Knowledge Statements remain stable. Knowledge Characteristics may evolve" (knowledge-ontology.md#L1167).
- Evolution is **not self-executing**. The foundation runtime "assembles re-evaluation inputs and records the trigger event. It never executes re-evaluation" and every persisted record "carries re_evaluation_executed: false in its provenance" (lattice/internal/evolution/doc.go#L9); the RE-EVALUATE engine resolves each request "to exactly one outcome in the closed outcome space (INV-9-11)" (lattice/internal/reeval/engine.go#L15).
- Evolution is **not a governance decision itself**: the runtime "records decisions made by the governance plane; it never decides" and "Decision ≠ Execution — a decision may never carry its own execution outcome" (lattice/internal/stimulus/behaviour/execution.go#L13).
- Evolution is **not the owner of Maturity or Dissonance**: Knowledge Evolution "may provide Evidence, Signals and Inputs to Maturity evaluation only, and shall not own Maturity" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-06-stimulus-surface-contract.md#L560); the proposal runtime produces one STATUS-EVOLUTION-PROPOSAL persisted as an FF-EVOLUTION-CANDIDATE — "a proposal … then persisted", denials persist nothing (lattice/internal/determination/doc.go#L9).

## Human Example

The accepted canonical example is EX-P5 (CAN-2), "What Causes Disease?": "historical belief (humoral theory), historical interpretation (miasma theory), settled scientific consensus (germ theory) and the contemporary scientific model (systems biology) coexist as distinct truth models without collapse" (lattice/tests/descriptors/EX-P5.yaml#L4). A person learning medicine today still meets all four explanations; each belongs to its era, none was erased. In coverage terms EX-P5 serves "Knowledge evolution · evidence evolution · knowledge status" (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L220).

## Organisational Example

The same example is the organisational posture: evolution is demonstrated "echo + live" from DV-L2 to DV-L3 within CAN-2's accepted estate (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L220). In the implemented runtime, a realised subject and evidence record are consumed at use and one proposal is produced and persisted as an FF-EVOLUTION-CANDIDATE — with denials persisting nothing (lattice/internal/determination/doc.go#L9) — and only GD-1 Accepted decisions execute, "every class … recorded — a retained decision is never silently dropped" (lattice/internal/stimulus/behaviour/execution.go#L29). The organisation therefore sees evolution as a recorded, gated pipeline: observation, proposal, decision, execution, outcome.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- determination-record
- dissonance
- evidence
- observation
- reevaluation
- understanding

## Diagram

```mermaid
flowchart TD
    EVO[Evolution]
    DET[Determination Record]
    DIS[Dissonance]
    EVD[Evidence]
    OBS[Observation]
    REE[Reevaluation]
    UND[Understanding]
    EVO -.-> DET
    EVO -.-> DIS
    EVO -.-> EVD
    EVO -.-> OBS
    EVO -.-> REE
    EVO -.-> UND
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class EVO self
    class DET,DIS,EVD,OBS,REE,UND concept
    click DET href "../../concepts/determination-record.html"
    click DIS href "../../concepts/dissonance.html"
    click EVD href "../../concepts/evidence.html"
    click OBS href "../../concepts/observation.html"
    click REE href "../../concepts/reevaluation.html"
    click UND href "../../concepts/understanding.html"
```

## Evidence

| Claim | Source |
|---|---|
| Evolution is observation-driven, candidate-producing, policy-gated; does not determine Knowledge truth | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1170 |
| Knowledge Statements remain stable; Characteristics may evolve | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1167 |
| Evolution Artefacts are first-class fabric artefacts | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1176 |
| Runtime assembles inputs and records trigger event; never executes re-evaluation | lattice/internal/evolution/doc.go#L9 |
| Engines Propose, Governance Decides doctrine | lattice/internal/evolution/doc.go#L17 |
| RE-EVALUATE resolves exactly one outcome in closed outcome space | lattice/internal/reeval/engine.go#L15 |
| Runtime records governance decisions, never decides; Decision ≠ Execution | lattice/internal/stimulus/behaviour/execution.go#L13 |
| Understanding Proposes · Governance Decides · Execution Realises | lattice/internal/stimulus/behaviour/execution.go#L22 |
| Only GD-1 Accepted decisions execute; every class recorded | lattice/internal/stimulus/behaviour/execution.go#L29 |
| Propose runtime persists one FF-EVOLUTION-CANDIDATE; denials persist nothing | lattice/internal/determination/doc.go#L9 |
| Knowledge Evolution shall not own Maturity | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-06-stimulus-surface-contract.md#L560 |
| EX-P5 (CAN-2): disease theories coexist as distinct truth models | lattice/tests/descriptors/EX-P5.yaml#L4 |
| EX-P5 (CAN-2) coverage: knowledge evolution, evidence evolution, knowledge status | chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L220 |
| Implementation register: evolution realised in internal/evolution | lattice/docs/contracts/implementation-register.md#L76 |

## See Also

- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md
- lattice/tests/descriptors/EX-P5.yaml
- chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md
- lattice/internal/evolution/doc.go
- lattice/internal/stimulus/behaviour/execution.go
- lattice/docs/contracts/implementation-register.md
