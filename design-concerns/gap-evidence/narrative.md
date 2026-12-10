# Gap Evidence — Narrative

**Concept:** narrative
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical definition | StillOpen | Genuinely not closable: no canonical definition of Narrative exists in any inspected source. The term appears only as (1) a required initial lexicon term, (2) the "Competing Narratives" pattern name in the Patterns Domain, and (3) a bridge example connecting clusters. The implementation scan found 3 incidental references with "no canonical definition found in the registry; no code". A grep across all 13 ECOS-F shared-understanding model docs returned zero matches for "narrative"/"Narrative". The lexicon entry records a labelled candidate synthesis only. Searched: all 13 shared-understanding model docs (grep), semantic-docs-generation.md, content-graph-updates-spec.md, repository-layout-spec.md, lattice-theme.md, chorais/docs/glossary.md (no narrative entry). | `lattice/design-concerns/semantic-docs-generation.md#L231-246`, `lattice/design-concerns/semantic-docs-generation.md#L423-437`, `lattice/design-concerns/content-graph-updates-spec.md#L406-417`, `lattice/docs/contracts/implementation-register.md#L127`, `lattice/design-concerns/lexicon/narrative.md` |
| canonical lexicon entry | ClosedCandidate | Candidate lexicon entry drafted; definition section states explicitly that no canonical definition is recorded and presents a labelled candidate synthesis restricted to the three recorded usages; boundaries cited. | `lattice/design-concerns/lexicon/narrative.md` |
| canonical diagram | ClosedCandidate | Candidate diagram (entry concept + recorded related concepts, dashed candidate edges only) included in the entry; no semantic edge promoted. Canonical status remains with authority. | `lattice/design-concerns/lexicon/narrative.md` |
| human and organisational example pair | StillOpen | Genuinely not closable from the four sources: no human-scale or organisational example of a Narrative was found in the corpus, LRV estate, design-concerns specs or interviews. Only labelled candidate illustrations are provided. Searched: semantic-docs-generation.md (story/journey material is documentation guidance, not a recorded example), content-graph-updates-spec.md, shared-understanding corpus (zero matches), LRV-S12-CV-all.md (journey table names no Narrative example), implementation register (NotStarted). | `lattice/design-concerns/semantic-docs-generation.md#L395`, `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md#L273-284`, `lattice/design-concerns/lexicon/narrative.md` |

## Search Notes

Corpus files inspected for this concept:

- `lattice/design-concerns/semantic-docs-generation.md` (Required Initial Lexicon; Story Generation Rules; Patterns Domain)
- `lattice/design-concerns/content-graph-updates-spec.md` (Bridges)
- `lattice/design-concerns/lattice-theme.md`
- `lattice/design-concerns/repository-layout-spec.md` (Core Narrative — note: this heading is about Lattice's core narrative, not the Narrative concept)
- all 13 files under `chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/` (grep for "narrative": zero matches)
- `chorais/docs/glossary.md` (no narrative entry)
- `chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md`
- `lattice/docs/contracts/implementation-register.md`

Definition gap: `definition_state` is Missing — the lexicon entry records only a labelled candidate synthesis; nothing is promoted to canonical.
