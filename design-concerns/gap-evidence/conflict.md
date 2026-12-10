# Gap Evidence — Conflict

**Concept:** conflict
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical lexicon entry | ClosedCandidate | Candidate lexicon entry drafted from the ratified ADR-0121 Determination 6 (interpretation-conflict model, five classes) and the ADR-0122 Engram/Assertion conflict distinction; canonical status remains with authority. | `lattice/design-concerns/lexicon/conflict.md` |
| canonical diagram | ClosedCandidate | Candidate diagram (entry concept + recorded related concepts, dashed candidate edges only) included in the entry; no semantic edge promoted. | `lattice/design-concerns/lexicon/conflict.md` |
| human and organisational example pair | EvidenceFound | The material existed in the accepted LRV estate but was not recorded as the concept's example pair: EX-L4 "How Does Lattice Handle Disagreement?" (CAN-10) carries human-scale preserved contradictions — C1 (gambler's-fallacy belief vs independence evidence, Disputed) and C2 (hot-hand vs stationary-distribution readings, Contested) — plus EX-C1 "Historical Dispute — Was Event X inevitable?" and EX-C2 "Scientific Disagreement — What caused the end-Cretaceous extinction?" in the S7 corroborating corpus. CAN-10's coverage of "Contradiction · fallacy · dissonance · conflict · governance under disagreement" is recorded as all-pass. Both examples are now described in the entry's Human/Organisational Example sections. | `lattice/tests/descriptors/EX-L4.yaml#L140-169`, `lattice/tests/descriptors/EX-C1.yaml#L45-47`, `lattice/tests/descriptors/EX-C2.yaml#L47-49`, `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L228`, `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L232`, `lattice/design-concerns/lexicon/conflict.md` |

## Search Notes

Corpus files inspected for this concept:

- `chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md` (Determination 6 — Conflict Model)
- `chorais/docs/adr/ADR-0122-engram-model.md` (Engram Conflict ≠ Assertion Conflict)
- `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md` (F:1.9 divergence)
- `lattice/design-concerns/repository-layout-spec.md` (conflict shown without treating conflict as error)
- `lattice/design-concerns/semantic-docs-generation.md` (Required Initial Lexicon)
- `lattice/tests/descriptors/EX-L4.yaml`, `lattice/tests/descriptors/EX-C1.yaml`, `lattice/tests/descriptors/EX-C2.yaml`
- `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md`
- `lattice/docs/contracts/implementation-register.md`

Definition gap: none — the concept's `definition_state` is Found ("Conflict is an interpretation event, not a knowledge event", ADR-0121 Determination 6); no definition row is required.
