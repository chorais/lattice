---
title: Signal
category: lexicon
concept: signal
status: Draft
---

# Signal

## Definition

> **Candidate synthesis — no canonical definition recorded**

The recorded corpus defines *Understanding Signals* — a scoped form of Signal — as observations about understanding execution: "Signals describe observations about understanding execution" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md#L606), and Understanding produces "Results / Candidates / Signals" as separate outputs (chorais/docs/adr/ADR-0123-understanding-model.md#L1631). As a candidate synthesis from that scoped evidence: a Signal is a recorded, descriptive output of an execution — observed, carried and replayed — which expresses usage, prominence, reference, co-occurrence and attribution, and never mutation (IA-05-understanding-and-evaluation-contract.md#L642). No generic canonical definition of Signal beyond the Understanding-Signal scope is recorded; the implementation records that the Stimulus Surface "carries signals — observed, replayed, never directly governing" (lattice/internal/stimulus/envelope.go#L19).

## Why It Matters

Understanding must be able to report what happened during execution — which assertions were selected, which engrams were referenced — without those reports changing anything (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1144). Signals are how an Understanding Event "produces: Understanding Results, Understanding Candidates, Understanding Signals" with Engram Construction as a separate, subsequent stage (chorais/docs/adr/ADR-0123-understanding-model.md#L1631). The separation matters because the alternative — signals that directly act — would collapse observation into mutation. The Stimulus Surface instead enforces that "Signals are observed, carried and replayed; they do not directly govern" (lattice/internal/stimulus/envelope.go#L19), and interpretation of Signals "belongs to Stimulus surfaces, Policy engines, Governance processes … not Understanding" (IA-05-understanding-and-evaluation-contract.md#L689).

## What It Is Not

- Signal is **not mutation**. "Signals express: Usage, Prominence, Reference, Co-occurrence, Attribution — not: Mutation" (IA-05-understanding-and-evaluation-contract.md#L642); "Signals do not directly modify Knowledge" (IA-05-understanding-and-evaluation-contract.md#L614).
- Signal is **not an Understanding Result and not an Engram**. Understanding produces Results, Candidates and Signals as distinct outputs; "An Understanding Result is not an Engram" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1148).
- Signal is **not a governing instrument**. "Signals are observed, carried and replayed; they do not directly govern (SRP-1)" — no handler may create Assertions, Engrams, or promote Knowledge except through a separate governed process (lattice/internal/stimulus/envelope.go#L19).
- Signal is **not silently droppable traffic**. Envelopes with no registered handler are "reported explicitly (Unrouted) — nothing is silently dropped (CONC-2)" (lattice/internal/stimulus/envelope.go#L32), and emitted envelopes "are immutable … never in-place mutation" (lattice/internal/stimulus/envelope.go#L55).
- Signal is **not a stimulus event**. Stimulus is the ontological observation layer — "A Stimulus Event is an immutable observation" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1185) — while Understanding Signals defined in IA-05 are emitted *through* the Stimulus Surface (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-06-stimulus-surface-contract.md#L423); the generic Signal concept itself has no recorded canonical definition (lattice/docs/contracts/implementation-register.md#L116).

## Human Example

No attributable human example found in the corpus.

> **Illustration (candidate, not observed evidence):** A patient-monitoring ward clerk notes on a whiteboard "Dr A consulted scan X this morning." The note records that something happened and may prompt others to act, but the note itself does not change the scan, the diagnosis or anyone's authority — it is a signal, observed and carried, awaiting interpretation by whoever is authorised to act.

## Organisational Example

The corpus records example Understanding Signals emitted during understanding execution: "AssertionSelected, AssertionUsed, AssertionCentralToInterpretation, RelationshipUsed, RelationshipCentralToInterpretation, EngramReferenced, EngramExpanded, CoOccurrenceObserved, InterpretationSupport" (IA-05-understanding-and-evaluation-contract.md#L622). An organisation reading these can see which knowledge was used — without the act of reporting promoting, demoting or mutating any of it (IA-05-understanding-and-evaluation-contract.md#L614). Interview evidence records the routing posture: confidence divergence and confidence change "travel through the stimulus/signals/events plane and are actioned by handlers", with no such signal type routed today (lattice/design-concerns/candidates/interview-sessions/tension-response-102.md#L29).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- evolution
- stimulus-surface
- understanding
- understanding-artefact

## Diagram

```mermaid
flowchart TD
    SIG[Signal]
    EVO[Evolution]
    STS[Stimulus Surface]
    UND[Understanding]
    UAR[Understanding Artefact]
    SIG -.-> EVO
    SIG -.-> STS
    SIG -.-> UND
    SIG -.-> UAR
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class SIG self
    class EVO,STS,UND,UAR concept
    click EVO href "../../concepts/evolution.html"
    click STS href "../../concepts/stimulus-surface.html"
    click UND href "../../concepts/understanding.html"
    click UAR href "../../concepts/understanding-artefact.html"
```

## Evidence

| Claim | Source |
|---|---|
| Understanding Signals describe observations about understanding execution | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md#L606 |
| Understanding produces Results / Candidates / Signals | chorais/docs/adr/ADR-0123-understanding-model.md#L1631 |
| Signals express usage/prominence/reference/co-occurrence/attribution, not mutation | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md#L642 |
| Signals do not directly modify Knowledge | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md#L614 |
| Interpretation of Signals belongs outside Understanding | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md#L689 |
| Signals observed, replayed, never directly governing; no handler mutation path | lattice/internal/stimulus/envelope.go#L19 |
| Unrouted envelopes reported explicitly; envelopes immutable | lattice/internal/stimulus/envelope.go#L32 |
| Understanding Signals are descriptive signal content only (record contract) | lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L30 |
| No generic canonical Signal object; recorded boundary notes descriptive outputs only | lattice/docs/contracts/implementation-register.md#L116 |
| Confidence divergence routed via stimulus/signals/events plane (interview determination) | lattice/design-concerns/candidates/interview-sessions/tension-response-102.md#L29 |
| Signal listed in required initial lexicon | lattice/design-concerns/semantic-docs-generation.md#L252 |

## See Also

- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-06-stimulus-surface-contract.md
- chorais/docs/adr/ADR-0123-understanding-model.md
- lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md
- lattice/design-concerns/candidates/interview-sessions/tension-response-102.md
