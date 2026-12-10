# Gap Evidence — Belief

**Concept:** belief
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical definition | StillOpen | Genuinely not closable as a standalone definition: no inspected source defines Belief independently. The recorded material is (1) Beliefs listed among what people hold in the core narrative, (2) Canonical Confidence "records strength of belief in the statement as made" — a carriage relationship, not a Belief definition — and (3) the implementation scan's "no independent realisation; canonical Confidence records belief strength, per the recorded boundary". The lexicon entry records a labelled candidate synthesis (belief as the held position a statement expresses, with strength carried by Canonical Confidence) and refuses to promote it. Searched: ADR-0117 (Determination 7), ADR-0116 (no belief definition), all 13 ECOS-F shared-understanding model docs (grep for "belief": no definitional hits in knowledge-foundations/understanding-model), design-concerns specs, chorais/docs/glossary.md (no belief entry). | `lattice/design-concerns/repository-layout-spec.md#L36-46`, `chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L429-453`, `lattice/docs/contracts/implementation-register.md#L122`, `lattice/design-concerns/lexicon/belief.md` |
| canonical lexicon entry | ClosedCandidate | Candidate lexicon entry drafted; definition section states explicitly that no canonical definition is recorded and presents a labelled candidate synthesis restricted to the recorded carriage relationship (Canonical Confidence records strength of belief; distinct from Fact Status); boundaries cited. | `lattice/design-concerns/lexicon/belief.md` |
| canonical diagram | ClosedCandidate | Candidate diagram (entry concept + recorded related concepts, dashed candidate edges only) included in the entry; no semantic edge promoted. Canonical status remains with authority. | `lattice/design-concerns/lexicon/belief.md` |
| human and organisational example pair | EvidenceFound | The material existed in the accepted S7 estate but no dedicated canonical example pair was recorded: EX-B1 "Different Understandings Of The Afterlife" (five competing afterlife accounts as belief systems of their holders, no privileged belief selected) and EX-B2 "What Is Justice?" (competing accounts of justice held without collapse, practised in law, custom and court) are accepted corpus material, and the validation estate records J3 "Show me Belief" as an accepted journey pairing justification examples with the S7 belief estate. Both are now described in the entry's Human/Organisational Example sections; nothing is promoted beyond the accepted estate. | `lattice/tests/descriptors/EX-B1.yaml#L43-58`, `lattice/tests/descriptors/EX-B2.yaml#L43-53`, `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L222`, `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L277`, `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L232`, `lattice/design-concerns/lexicon/belief.md` |

## Search Notes

Corpus files inspected for this concept:

- `chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md` (Determination 7 — Canonical Confidence)
- `lattice/design-concerns/repository-layout-spec.md` (Core Narrative)
- `lattice/design-concerns/semantic-docs-generation.md` (Required Initial Lexicon)
- all 13 files under `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/` (grep for "belief"; no definitional hits)
- `chorais/docs/glossary.md` (no belief entry)
- `lattice/tests/descriptors/EX-B1.yaml`, `lattice/tests/descriptors/EX-B2.yaml`
- `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md`
- `lattice/docs/contracts/implementation-register.md`

Definition gap: `definition_state` is Missing — the lexicon entry records only a labelled candidate synthesis of the strength-of-belief carriage material; nothing is promoted to canonical.
