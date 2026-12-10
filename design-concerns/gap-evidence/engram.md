# Gap Evidence — Engram

**Concept:** engram
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical lexicon entry | ClosedCandidate | Candidate lexicon entry drafted from the ratified ADR-0122 determination and the F:5 corpus definition; canonical status remains with authority. | `lattice/design-concerns/lexicon/engram.md` |
| canonical diagram | ClosedCandidate | Candidate diagram (entry concept + recorded related concepts, dashed candidate edges only) included in the entry; no semantic edge promoted. | `lattice/design-concerns/lexicon/engram.md` |
| human and organisational example pair | EvidenceFound | Corpus examples existed but were not recorded as the concept's example pair: "Family Holiday Engram supported_by Travel Booking Engram" and "Governance Engram contradicts Engineering Engram" (human/organisational relationship examples), plus user-discoverable engrams "Family Holiday 2026", "Project Atlas Governance Review", "Provider Risk Analysis". Both are now described in the entry's Human/Organisational Example sections. Approval as canonical examples was not found and remains an authority matter. | `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L876-894`, `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L1268-1281`, `lattice/design-concerns/lexicon/engram.md` |

## Search Notes

Corpus files inspected for this concept:

- `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md` (F:5 — primary source)
- `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md` (F:1.9 Engram Divergence)
- `chorais/docs/adr/ADR-0122-engram-model.md` (ratified Engram Model)
- `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md` (§13 Engram Construction)
- `lattice/docs/contracts/generated/FA-ENGRAM.md`
- `lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md`
- `lattice/docs/contracts/implementation-register.md`
- `lattice/internal/operator/attribution.go`
- `lattice/internal/generation/doc.go`
- `chorais/docs/glossary.md` (no engram entry — checked for existing canonical wording)

Definition gap: none — the concept's `definition_state` is Found ("Engram = Persistent Understanding Trace", ADR-0122 Determination 1); no definition row is required.
