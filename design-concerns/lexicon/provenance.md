---
title: Provenance
category: lexicon
concept: provenance
status: Draft
---

# Provenance

## Definition

Provenance records the origin class of an Assertion: **Declared, Inferred, Correlated, Experiential, External** (chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L206). At the Assertion level it answers "where did this claim come from" — the field is architecturally Lattice-owned, with its detailed governance refined by a later ADR (ADR-0116-knowledge-assertion-model.md#L198). A later, separate structure — the six-element canonical provenance chain — carries "authority origin, authority domain, lineage, evidence, delegation, integrity context" across authority boundaries, while "trust, verdicts and acceptance decisions never travel as provenance" (chorais/docs/adr/ADR-0157-registry-trust-and-provenance-model.md#L83).

## Why It Matters

Every claim in a knowledge system has an origin, and pretending otherwise hides the difference between a user's declaration, an inference, a correlation and an external import. Recording provenance as an origin class makes that difference inspectable: the Assertion model reserves a dedicated field for it (ADR-0116-knowledge-assertion-model.md#L206). The doctrine goes further — provenance explains, it does not vouch. The chain resolution "never evaluates meaning, never scores or weighs answers, and never becomes trust" (lattice/internal/provenance/chain.go#L9), and Understanding records carry provenance "consumed read-only … never [carrying] a trust verdict, grant, interpretation or acceptance decision" (lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L32). Without this separation, lineage records would quietly masquerade as judgements of truth.

## What It Is Not

- Provenance is **not trust**. "Provenance is evaluated read-only and never converts into a trust posture" (lattice/internal/provenance/chain.go#L9); "trust, verdicts and acceptance decisions never travel as provenance. Provenance federates; trust remains local" (chorais/docs/adr/ADR-0157-registry-trust-and-provenance-model.md#L87).
- Provenance is **not an acceptance decision**. Carried provenance in an Understanding record is "append-only … consumed read-only (INV-8-10); never [carries] a trust verdict, grant, interpretation or acceptance decision (INV-8-8)" (lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L32).
- The five origin classes are **not the six-element chain**. The Assertion provenance field (Declared/Inferred/Correlated/Experiential/External, ADR-0116-knowledge-assertion-model.md#L206) is quoted scope; the six-element chain (authority origin, domain, lineage, evidence, delegation, integrity context) is a separate structured answering obligation (chorais/docs/adr/ADR-0157-registry-trust-and-provenance-model.md#L83).
- Provenance is **not a rewrite log**: it is append-only lineage, not a mutable record that can be edited to match later conclusions (lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L32).
- Provenance is **not interpretation**: discovery-level provenance "explains why artefacts appeared within candidate sets" (chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/discovery-model.md#L956) rather than deciding what those artefacts mean.

## Human Example

No attributable human example found in the corpus.

> **Illustration (candidate, not observed evidence):** When a colleague says "the server outage was caused by a bad deploy," it matters whether they personally saw the deploy (experiential), were told by the on-call engineer (declared/external), or pieced it together from timing (correlated). Writing the claim down with its origin lets the next reader judge what weight to give it — the origin note explains the claim without endorsing it.

## Organisational Example

An organisation that answers questions from AI-assisted systems owes its readers an account of where each answer came from. The record model enforces this structurally: provenance is a non-empty structured field, "complete and answerable at admission (V-2)", carrying the PR-2..PR-6 chain elements, with any unanswerable floor element failing the record (lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L32). The implementation resolves this chain mechanically and read-only over authority-claim documents, one question per element: is the element answerable from the register-declared surfaces as received (lattice/internal/provenance/chain.go#L5)?

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- assertion
- evidence
- identity
- trust
- understanding-artefact

## Diagram

```mermaid
flowchart TD
    PRO[Provenance]
    ASS[Assertion]
    EVD[Evidence]
    IDN[Identity]
    TRS[Trust]
    UAR[Understanding Artefact]
    PRO -.-> ASS
    PRO -.-> EVD
    PRO -.-> IDN
    PRO -.-> TRS
    PRO -.-> UAR
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class PRO self
    class ASS,EVD,IDN,TRS,UAR concept
    click ASS href "../../concepts/assertion.html"
    click EVD href "../../concepts/evidence.html"
    click IDN href "../../concepts/identity.html"
    click TRS href "../../concepts/trust.html"
    click UAR href "../../concepts/understanding-artefact.html"
```

## Evidence

| Claim | Source |
|---|---|
| Provenance is the origin class of the Assertion: Declared, Inferred, Correlated, Experiential, External | chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L206 |
| Provenance federates; trust, verdicts and acceptance decisions never travel as provenance | chorais/docs/adr/ADR-0157-registry-trust-and-provenance-model.md#L83 |
| Six-element chain elements enumerated | chorais/docs/adr/ADR-0157-registry-trust-and-provenance-model.md#L84 |
| Provenance resolution is read-only and never becomes trust | lattice/internal/provenance/chain.go#L9 |
| Carried provenance is append-only, read-only, never a trust verdict or acceptance decision | lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md#L32 |
| Implementation: canonical six-element provenance chain resolver | lattice/internal/provenance/chain.go#L1 |
| Implementation register: provenance realised in internal/provenance | lattice/docs/contracts/implementation-register.md#L90 |
| Discovery provenance explains why artefacts appeared in candidate sets | chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/discovery-model.md#L956 |

## See Also

- chorais/docs/adr/ADR-0116-knowledge-assertion-model.md
- chorais/docs/adr/ADR-0157-registry-trust-and-provenance-model.md
- lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md
- lattice/internal/provenance/chain.go
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/discovery-model.md
