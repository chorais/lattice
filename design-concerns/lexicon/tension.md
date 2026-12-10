---
title: Tension
category: lexicon
concept: tension
status: Draft
---

# Tension

## Definition

The recorded position is a **Draft working position of record** (TEN R2 reopened interview; authority accepted as Draft), not a canonical definition: Tension is a conceptual umbrella — the aggregate pre-resolution state under which tension-bearing objects operate. It is realised as an idempotent, ad-hoc, derived **facet** of four tension-bearing objects (assertions, engrams, relationships, assertion-comparisons) — never persisted, history-free via replay. Pull is bidirectional and signed; strain is the load measure; a derived zero is a valid derived claim, distinct from absence of derivation. The umbrella is strictly additive above its children (contradiction, dissonance per the DS-1 classes, conflict, KR-1, and the fallacy indicator FA-1/BR-1 as a conditional potential point of tension) — no child is redefined, and no canonical lexicon entry or ratification exists yet.

## Why It Matters

The reopened interview's work test records what no child vocabulary supplies: the **attribution map** (which pending conditions bear on which object — nothing else in the realised estate maps conditions to the objects they pull on), the **per-object accumulation site** (tension is a property of an object, not of the system), and **direction and strain** (equal and opposite pulls give zero net and maximum strain — an object can be maximally contested while near-zero net). The authority record scopes umbrella-level material for operator/governance and prospective external consumers. The visual language expresses tension through visible strain, competing connections and topology distortion — explicitly *not* error indicators.

## What It Is Not

- **Not a record class** — no tension record, storage schema or independent identity exists; tension is a derived facet, never persisted, and tension-at-time-T is reconstructible by replay.
- **Not a redefinition of its children** — the umbrella is strictly additive; contradiction, dissonance, conflict and KR-1 keep their own realised vocabulary.
- **Not confidence divergence or confidence change** — those are explicitly *not* children; they route through the realised stimulus plane.
- **Not an error indicator** — the visual language represents tension through visible strain and competing connections, not error markers.
- **Not absence-of-derivation when zero** — a derived zero is a valid derived claim; the (net, strain) pair disambiguates zero tension from no derivation.
- **Not a resolution flow** — no causal tension→resolution flow is recorded; conflict resolution remains a separate realised concept, and the runtime never adjudicates.

## Human Example

The interview identified **EX-L4, "Two Architects Disagree" (CAN-10)** as the Draft illustration of the umbrella position: it exhibits attributed, opposed, pending pull on a named tension-bearing object, with the dispute preserved (the C1/C2 posture) rather than silently resolved. Its approved-example status remains an authority act pending separately — until then the illustration is corpus-identified Draft material, not an approved canonical example.

## Organisational Example

No approved organisational example exists; the closure record notes only that presence and absence are constructible for the organisational example, and the authority record does not approve any example.

> **Illustration (candidate, not observed evidence):** two teams' engrams over the same assertion set pull in opposite directions — governance reads, and governance reads on a named artefact — while equal and opposite pull leaves that object maximally contested at maximum strain even though its net pull is near zero.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- conflict
- dissonance
- assertion
- engram
- relationship
- understanding

## Diagram

```mermaid
flowchart TD
    Tension["Tension"]
    Conflict["Conflict"]
    Dissonance["Dissonance"]
    Assertion["Assertion"]
    Engram["Engram"]
    Relationship["Relationship"]
    Understanding["Understanding"]
    Tension -.-> Conflict
    Tension -.-> Dissonance
    Tension -.-> Assertion
    Tension -.-> Engram
    Tension -.-> Relationship
    Tension -.-> Understanding
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class Tension self
    class Conflict,Dissonance,Assertion,Engram,Relationship,Understanding concept
    click Conflict href "../../concepts/conflict.html"
    click Dissonance href "../../concepts/dissonance.html"
    click Assertion href "../../concepts/assertion.html"
    click Engram href "../../concepts/engram.html"
    click Relationship href "../../concepts/relationship.html"
    click Understanding href "../../concepts/understanding.html"
```

## Evidence

| Claim | Source |
|---|---|
| Draft working position of record accepted; umbrella posture; realisation as derived facet; zero vs absence; audience split | `lattice/design-concerns/candidates/interview-sessions/INTERVIEW-AUTHORITY-TEN-R2-01.md#L29-55` |
| Lexicon entry warranted but not yet authored; example and diagram remain Missing until separately approved | `lattice/design-concerns/candidates/interview-sessions/INTERVIEW-AUTHORITY-TEN-R2-01.md#L66-71`, `#L84-87` |
| Partition outcome (a); idempotent ad-hoc derived facet of four bearing objects; never persisted | `lattice/design-concerns/candidates/interview-sessions/INTERVIEW-CLOSURE-TEN-R2.md#L42-49` |
| Work test: attribution map, accumulation site, direction and strain | `lattice/design-concerns/candidates/interview-sessions/tension-response-105.md#L11-29` |
| Realisation posture: derivable and recreatable idempotently; facet of models, not a model; no record class | `lattice/design-concerns/candidates/interview-sessions/tension-response-105.md#L33-48` |
| Tension-bearing set closed at four; bidirectional signed pull; strain as load measure | `lattice/design-concerns/candidates/interview-sessions/tension-response-105.md#L54-68` |
| EX-L4 "Two Architects Disagree" (CAN-10) identified as Draft illustration; approval pending authority act | `lattice/design-concerns/candidates/interview-sessions/tension-response-110.md#L9-16` |
| Canonical diagram Draft specification recorded; Missing until approved | `lattice/design-concerns/candidates/interview-sessions/tension-response-110.md#L18-39` |
| Tension shown through Visible Strain / Competing Connections / Topology Distortion, not Error Indicators | `lattice/design-concerns/lattice-theme.md#L428-444` |
| Implementation: 0 refs; draft umbrella working position; children implemented | `lattice/docs/contracts/implementation-register.md#L128` |

## See Also

- `lattice/design-concerns/candidates/interview-sessions/INTERVIEW-AUTHORITY-TEN-R2-01.md` (authority determination)
- `lattice/design-concerns/candidates/interview-sessions/INTERVIEW-CLOSURE-TEN-R2.md` (closure record)
- `lattice/design-concerns/candidates/interview-sessions/tension-response-105.md` (TEN-07 work test)
- `lattice/design-concerns/candidates/interview-sessions/tension-response-110.md` (illustration + diagram spec)
- `lattice/design-concerns/lattice-theme.md` (Tension visual language)
- `lattice/tests/descriptors/EX-L4.yaml` (Draft illustration corpus example)
