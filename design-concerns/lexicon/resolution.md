---
title: Resolution
category: lexicon
concept: resolution
status: Draft
---

# Resolution

## Definition

No canonical definition of Resolution is recorded; the concept's definition_state is Missing and its meaning_state is Unresolved. The recorded boundary finds **two different surfaces** and explicitly warns they must not be conflated into a single invented meaning.

> **Candidate synthesis — no canonical definition recorded:** Resolution names two recorded surfaces. **(1) Interpretation conflict resolution:** Override, Merge, Preserve, Abort, Escalate and Least Privilege are ratified as configurable lens/perspective properties selecting how a composition or interpretation responds to conflict — configuration, whose execution belongs to Understanding and whose escalation policy belongs to Governance. **(2) Registry designation resolution:** the Registry Seam owns designation resolution for FROM-target grammars — resolution as authority consultation of the pinned Canonical Contract Register under regime RG-1 (exact), turning resolution outcomes into typed surfaces. This entry records both surfaces and refuses to unify them into one definition.

## Why It Matters

Both recorded surfaces are load-bearing. Conflict outcomes must be routed: the conflict model ratifies the classes and modes and routes perspective-conflict outcomes — conflict execution during understanding to one owner, escalation and governance-directed resolution policy to another. Designation resolution is the architectural resolution point between identity, addressability, admission and trust: every resolution consults the pinned register, and a designation is a name that references authority, never confers it. The implementation register records both surfaces as realised.

## What It Is Not

- **Not one concept** — the recorded boundary explicitly forbids conflating the interpretation-conflict modes with registry designation resolution; no source unifies them.
- **Not authority conferral** — the seam never grants authority, capability or trust; a designation references authority, never confers it.
- **Not silent fallback** — a designation that cannot resolve under the exact-designation rule yields a typed, classified failure; the seam never re-resolves to a different identity, never synthesises an outcome and never degrades silently.
- **Not ambiguity-resolving by choice** — ambiguity is structurally eliminated rather than resolved: duplicate schemes and collisions are refused at construction, so no resolution ever silently picks between competing candidates.
- **Not a change to knowledge** — resolution modes are lens configuration on the interpretation; suppression under conflict is a view constraint, never a change to the knowledge.

## Human Example

No attributable human example found in the corpus; the recorded sources present Resolution only as configuration semantics and seam behaviour.

> **Illustration (candidate, not observed evidence):** a reader whose two favourite lenses disagree over how to weight evidence is shown both readings (Preserve) or one reading with the other recorded as set aside (Override) — the choice belongs to the lens configuration, and nothing underneath is altered.

## Organisational Example

No attributable organisational example found in the corpus.

> **Illustration (candidate, not observed evidence):** a service asking for a record class by name gets exactly the register-declared identity under the pinned register revision — or a typed refusal — never a guess, and never an authority it did not already have.

## Related Concepts

*Candidate associations — recorded as related/audience associations, not confirmed semantic edges (association_state: Candidate).*

- conflict
- lens
- identity
- canonical-contract-register

## Diagram

```mermaid
flowchart TD
    Resolution["Resolution"]
    Conflict["Conflict"]
    Lens["Lens"]
    Identity["Identity"]
    CanonicalContractRegister["Canonical Contract Register"]
    Resolution -.-> Conflict
    Resolution -.-> Lens
    Resolution -.-> Identity
    Resolution -.-> CanonicalContractRegister
    classDef concept fill:#0e1a2b,stroke:#4fd1e0,color:#e6edf3
    classDef self fill:#0e1a2b,stroke:#8b7ff0,color:#e6edf3
    class Resolution self
    class Conflict,Lens,Identity,CanonicalContractRegister concept
    click Conflict href "../../concepts/conflict.html"
    click Lens href "../../concepts/lens.html"
    click Identity href "../../concepts/identity.html"
    click CanonicalContractRegister href "../../concepts/canonical-contract-register.html"
```

## Evidence

| Claim | Source |
|---|---|
| Resolution modes ratified as lens configuration (Override, Merge, Preserve, Abort, Escalate, Least Privilege); execution and escalation routed | `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L407-416` |
| Perspective conflict routing: model ratified, outcomes routed to owners | `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L425-432` |
| Registry Seam owns designation resolution; resolution is authority consultation under RG-1; designation references, never confers, authority | `lattice/internal/registryseam/seam.go#L4-16` |
| No silent fallback; ambiguity structurally eliminated; exactness | `lattice/internal/registryseam/seam.go#L20-31` |
| Address resolution consults authority first, order non-reorderable | `lattice/internal/addressing/resolution.go#L1-9` |
| Resolution type and conflict resolution modes recorded as the two realised surfaces | `lattice/docs/contracts/implementation-register.md#L96` |
| Suppression is a view constraint, never a change to the knowledge | `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L417-420` |
| Definition Missing / meaning Unresolved (recorded state, pack input) | `lattice/design-concerns/lexicon/resolution.md` (record boundary per `/tmp/lattice-lexicon/packs/resolution.json`) |

## See Also

- `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md` (Determination 6 — Conflict Model)
- `lattice/internal/registryseam/seam.go` (Registry Seam, RG-1)
- `lattice/internal/addressing/resolution.go` (Resolution Model / Resolution Engine)
- `lattice/docs/contracts/implementation-register.md`
