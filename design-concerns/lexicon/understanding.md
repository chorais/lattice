---
title: Understanding
category: lexicon
concept: understanding
status: Draft
---

# Understanding

## Definition

Understanding is a governable reasoning process (chorais/docs/adr/ADR-0123-understanding-model.md#L299-L308, chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L100). It is a process/capability, not Knowledge and not an artefact (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L201-L205). Understanding consumes Knowledge, Meaning and Context and applies one or more Perspectives, Lenses and Reasoning Goals to derive Understanding (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L102); it answers "given this information and this perspective, what is meaningful?" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L224-L231). The controlled amendment of record establishes Results, Candidates and Signals as synthesis outputs, with Engram construction a separate, subsequent stage; an Understanding Result is not an Engram (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1129-L1149). The realised generation stages write nothing — they are conditions, never records (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L50).

## Why It Matters

Understanding is how Lattice turns stored knowledge into derived meaning under governance: the pipeline of record — descriptor, evidence, understanding, proposal, candidate, governance — is exercised by the runtime explaining its own pipeline through that same pipeline (lattice/tests/descriptors/EX-L2.yaml#L1-L12, L35-L40). The process is governable at its boundary: Understanding proposes, governance decides — a boundary carried verbatim in every perspective journal and reproduced in replay, with zero violations of record (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L36). Understanding remains a process, not an artefact, under the reconciliation addendum (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1151-L1156).

## What It Is Not

- Not Knowledge: Understanding is not knowledge (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L203).
- Not an artefact: Understanding is a process; only its outputs are candidate artefacts, and even those are staged (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L205, L1140-L1149).
- Not directly an Engram: the earlier position "the output of Understanding is an Engram" is superseded — Understanding produces Results, Candidates and Signals; Engram construction is a separate subsequent stage; an Understanding Result is not an Engram (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1131-L1149).
- Not a creator of Knowledge: Understanding does not create Knowledge; it creates Interpretation, Significance, Explanation, Prioritisation and Synthesis (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L108-L122).
- Not a governor: generators never execute governance — the RS-15 handoff is intake only, and the boundary is reproduced in replay (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L51).

## Human Example

Given one information set — Alice, Bob, Madrid, June, Rain — the Family Perspective finds Alice, Bob and Madrid most significant, while the Meteorological Perspective finds Madrid, June and Rain most significant (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L233-L283). This is the corpus's own human-scale picture of understanding: the same information under a different perspective yields different meaning, and the process decides what is meaningful (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L224-L231).

## Organisational Example

EX-L2 (CAN-8) walks the organisational pipeline of record: a descriptor is loaded, validated, digested and bound; declared evidence conditions generation; the understanding chain produces perspective-conditioned understanding, proposals and candidates, ending at the governance handoff (lattice/tests/descriptors/EX-L2.yaml#L35-L40, L10-L12). Proposals and candidates are conditions, never records (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L50).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- engram
- lens
- perspective
- signal
- understanding-event
- context

## Diagram

```mermaid
flowchart TD
    Understanding["Understanding"]:::self
    Engram["Engram"]:::concept
    Lens["Lens"]:::concept
    Perspective["Perspective"]:::concept
    Signal["Signal"]:::concept
    UnderstandingEvent["Understanding Event"]:::concept
    Context["Context"]:::concept
    Understanding -.-> Engram
    Understanding -.-> Lens
    Understanding -.-> Perspective
    Understanding -.-> Signal
    Understanding -.-> UnderstandingEvent
    Understanding -.-> Context
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    click Engram href "../../concepts/engram.html"
    click Lens href "../../concepts/lens.html"
    click Perspective href "../../concepts/perspective.html"
    click Signal href "../../concepts/signal.html"
    click UnderstandingEvent href "../../concepts/understanding-event.html"
    click Context href "../../concepts/context.html"
```

## Evidence

| Claim | Source |
|---|---|
| Understanding = a governable reasoning process | chorais/docs/adr/ADR-0123-understanding-model.md#L299-L308 |
| Consumes Knowledge, Meaning, Context; applies Perspectives, Lenses, Reasoning Goals | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L100-L102 |
| Process, not knowledge, not artefact | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L201-L205 |
| Results, Candidates, Signals; Engram construction separate; Result ≠ Engram | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1129-L1156 |
| Does not create Knowledge; creates interpretation/significance/explanation/prioritisation/synthesis | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md#L108-L122 |
| Understanding proposes, governance decides; 0 violations | chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L36, L51 |
| Generation stages write nothing — conditions, never records | chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L50 |
| Human example: family vs meteorological significance | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L224-L283 |
| Organisational example: EX-L2 pipeline walk | lattice/tests/descriptors/EX-L2.yaml#L10-L12, L35-L40 |

## See Also

- ADR-0123 — Understanding Model (`chorais/docs/adr/ADR-0123-understanding-model.md`)
- F:6 Understanding Model (`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md`)
- F:1 Addendum C — ACA-07 Reconciliation Addendum, C-R1 (`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1129`)
- EX-L2 — How Does Understanding Work? (`lattice/tests/descriptors/EX-L2.yaml`)
- FA-UNDERSTANDING generated contract (`lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md`)
