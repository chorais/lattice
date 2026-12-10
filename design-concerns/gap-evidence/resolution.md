# Gap Evidence — Resolution

**Concept:** resolution
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical definition | StillOpen | Genuinely not closable as a unified definition: two different surfaces are recorded (interpretation conflict resolution modes — Override/Merge/Preserve/Abort/Escalate/Least Privilege as ratified lens configuration; and registry designation resolution under regime RG-1 — authority consultation of the pinned Canonical Contract Register). No inspected source unifies them, and the recorded boundary explicitly warns against conflating them into a single invented meaning. The lexicon entry records both surfaces in a labelled candidate synthesis and refuses unification. Searched: ADR-0121 (Determination 6), internal/registryseam/seam.go, internal/addressing/resolution.go, implementation register (both surfaces recorded as the concept's realisation), design-concerns specs, chorais/docs/glossary.md (no resolution entry). | `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L407-416`, `lattice/internal/registryseam/seam.go#L4-16`, `lattice/internal/addressing/resolution.go#L1-9`, `lattice/docs/contracts/implementation-register.md#L96`, `lattice/design-concerns/lexicon/resolution.md` |
| canonical lexicon entry | ClosedCandidate | Candidate lexicon entry drafted, presenting the two recorded surfaces as labelled candidate material with the non-conflation boundary stated; canonical status remains with authority. | `lattice/design-concerns/lexicon/resolution.md` |
| canonical diagram | ClosedCandidate | Candidate diagram (entry concept + recorded related concepts, dashed candidate edges only) included in the entry; no semantic edge promoted. Canonical status remains with authority. | `lattice/design-concerns/lexicon/resolution.md` |
| human and organisational example pair | StillOpen | Genuinely not closable from the four sources: no human-scale or organisational example of Resolution was found in the inspected sources — ADR-0121 records the modes as configuration semantics, the seam code records authority-consultation behaviour, and the LRV estate contains no Resolution example (the preserved-disagreement examples are examples of Conflict, not of Resolution). Only labelled candidate illustrations are provided. Searched: ADR-0121, ADR-0122, internal/registryseam, internal/addressing, LRV-S12-CV-all.md, tests/descriptors (EX-L4/EX-C1/EX-C2 are conflict examples), chorais/docs/glossary.md. | `lattice/design-concerns/lexicon/resolution.md` |

## Search Notes

Corpus files inspected for this concept:

- `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md` (Determination 6 — Conflict Model, resolution modes)
- `lattice/internal/registryseam/seam.go` (Registry Seam, RG-1 exact designation resolution)
- `lattice/internal/addressing/resolution.go` (Resolution Model / Resolution Engine)
- `chorais/docs/adr/ADR-0122-engram-model.md`
- `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md`
- `lattice/tests/descriptors/EX-L4.yaml`
- `chorais/docs/glossary.md` (no resolution entry)
- `lattice/docs/contracts/implementation-register.md`

Definition gap: `definition_state` is Missing — the lexicon entry records the two recorded surfaces as labelled candidate material only; the recorded boundary's non-conflation rule is preserved and nothing is promoted to canonical.
