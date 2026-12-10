---
title: Dissonance
category: lexicon
concept: dissonance
status: Draft
---

# Dissonance

## Definition

Dissonance represents divergence or conflict between understandings (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1204). It is one of two assessed dimensions of Understanding stability introduced alongside Maturity — "Maturity represents the stability of an Understanding over time … Dissonance represents divergence or conflict between understandings" (knowledge-ontology.md#L1201) — owned by the Engram Lifecycle & Maturity contract (IA-08), while Knowledge Evolution "provides Evidence, Signals and Inputs only" (knowledge-ontology.md#L1210). Dissonance is derived from evaluation evidence: "dissonance is derived from evaluation evidence; independent from maturity" (lattice/internal/assessment/assessment.go#L46).

## Why It Matters

A corpus that preserves competing understandings instead of collapsing them needs a way to record that they are in tension. Dissonance is that record: it names the divergence or conflict *between* understandings as an assessed dimension (knowledge-ontology.md#L1204), fed by inputs such as Challenge, Contradiction, Competing Engrams, Perspective Divergence, Review Conflict and Corroboration Disagreement (lattice/design-concerns/candidates/interview-sessions/tension-level-2-level-3-analysis.md#L234, citing IA-08 §5). Because it is derived from evaluation evidence and never grades or grants (lattice/internal/assessment/assessment.go#L46), it keeps the observation of disagreement separable from any decision about it. The canonical example demonstrates the value directly: the runtime is asked to explain disagreement — contradiction, competing explanations, cognitive dissonance, fallacy — without resolving it (lattice/tests/descriptors/EX-L4.yaml#L16).

## What It Is Not

- Dissonance is **never a relationship type**. "Dissonance is an IA-08-owned assessed dimension over Understandings and Engrams … Dissonance is never a relationship type" (chorais/docs/adr/ADR-0119-relationship-vocabulary.md#L644); the two operate "on different artefact planes: `contradicts` is an epistemic relation between Assertions; Dissonance is a degree of dispute assessed over an Understanding" (chorais/docs/adr/ADR-0119-relationship-vocabulary.md#L646).
- Dissonance is **not the same as mere perceived mismatch**. The interview proposal that "Dissonance contributes when elements that are expected to align instead remain misaligned" (lattice/design-concerns/candidates/interview-sessions/tension-response-003.md#L98) is Draft testimony; the reconciliation notes that generic expected-alignment/misalignment "is not established as an equivalent or authorised broader definition" of the recorded meaning (tension-response-003.md#L322).
- Dissonance is **not automatic Tension**. "A dissonance may be observed but be accepted" — the factor can exist while Tension does not (tension-response-003.md#L156); mismatch that is expected, tolerated, or where alignment is unnecessary does not create or increase Tension (tension-response-003.md#L255).
- Dissonance is **not independent of evidence**: "Dissonance shall be derived from evaluation evidence" (tension-level-2-level-3-analysis.md#L232); the assessment "consumes recorded evidence and does not grade or grant" (lattice/internal/assessment/assessment.go#L46).
- Dissonance is **not owned by Knowledge Evolution**: IA-08 owns Maturity and Dissonance; Knowledge Evolution provides "Evidence, Signals and Inputs only" (knowledge-ontology.md#L1210).
- Dissonance evidence is **not rewriteable**: Dissonance Evidence is durable and "the evidence record is never rewritten to match later assessments" (tension-level-2-level-3-analysis.md#L246).

## Human Example

The accepted canonical example is EX-L4 (CAN-10), the S11 runtime-self-demonstration of disagreement: it asks "can Lattice explain disagreement without resolving it?" (lattice/tests/descriptors/EX-L4.yaml#L18) and carries a preserved contradiction pair — C1 (belief contradiction, Disputed) and C2 (evidence contradiction, Contested) — "side by side without reconciliation" (EX-L4.yaml#L21). In coverage terms EX-L4 serves "Contradiction · fallacy · dissonance · conflict · governance under disagreement" (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L228).

> **Illustration (candidate, not observed evidence):** Two doctors read the same scan and reach different conclusions. The disagreement between their readings is real and worth recording even though nobody has yet decided who is right — and recording it does not pick a winner. That recorded-but-unadjudicated divergence is the dissonance posture the example preserves.

## Organisational Example

The same example is the organisational posture: the estate preserves, replays and governs five dissonance classes without adjudication — EX-L4 (CAN-10) is "primary subject of its accepted estate … five dissonance classes represented, preserved, replayed, governed" (chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L228). Operationally, the assessment surface realises dissonance from FF-DISSONANCE-EVIDENCE records against an engram subject, independent from maturity (lattice/internal/assessment/assessment.go#L44), and the Dissonance Candidate record class is field-level implemented under IA-08 ownership (lattice/contracts/families/ff-evolution-maturity-dissonance.yaml#L987).

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- understanding
- engram
- conflict
- maturity
- evidence

## Diagram

```mermaid
flowchart TD
    DIS[Dissonance]
    UND[Understanding]
    ENG[Engram]
    CFT[Conflict]
    MAT[Maturity]
    EVD[Evidence]
    DIS -.-> UND
    DIS -.-> ENG
    DIS -.-> CFT
    DIS -.-> MAT
    DIS -.-> EVD
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class DIS self
    class UND,ENG,CFT,MAT,EVD concept
    click UND href "../../concepts/understanding.html"
    click ENG href "../../concepts/engram.html"
    click CFT href "../../concepts/conflict.html"
    click MAT href "../../concepts/maturity.html"
    click EVD href "../../concepts/evidence.html"
```

## Evidence

| Claim | Source |
|---|---|
| Dissonance represents divergence or conflict between understandings | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1204 |
| Maturity and Dissonance are assessed dimensions owned by IA-08 | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1196 |
| Knowledge Evolution provides Evidence, Signals and Inputs only | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1210 |
| Dissonance is never a relationship type; different artefact plane from `contradicts` | chorais/docs/adr/ADR-0119-relationship-vocabulary.md#L644 |
| Dissonance derived from evaluation evidence, independent from maturity | lattice/internal/assessment/assessment.go#L46 |
| Draft interview proposal (perceived mismatch) is not an authorised broader definition | lattice/design-concerns/candidates/interview-sessions/tension-response-003.md#L322 |
| A dissonance may be observed but accepted — factor without Tension | lattice/design-concerns/candidates/interview-sessions/tension-response-003.md#L156 |
| EX-L4 asks for disagreement to be explained without resolution | lattice/tests/descriptors/EX-L4.yaml#L18 |
| Preserved contradiction pair carried without reconciliation | lattice/tests/descriptors/EX-L4.yaml#L21 |
| EX-L4 (CAN-10) primary subject; five dissonance classes preserved, replayed, governed | chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L228 |
| FF-DISSONANCE-CANDIDATE record class field-level implemented, IA-08 ownership | lattice/contracts/families/ff-evolution-maturity-dissonance.yaml#L987 |
| Dissonance evidence never rewritten to match later assessments | lattice/design-concerns/candidates/interview-sessions/tension-level-2-level-3-analysis.md#L246 |

## See Also

- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md
- chorais/docs/adr/ADR-0119-relationship-vocabulary.md
- lattice/tests/descriptors/EX-L4.yaml
- chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md
- lattice/design-concerns/candidates/interview-sessions/tension-response-003.md
- lattice/design-concerns/candidates/interview-sessions/tension-level-2-level-3-analysis.md
