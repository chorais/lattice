# Gap Evidence — Consensus

**Concept:** consensus
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical definition | StillOpen | No canonical definition exists in any of the four source classes. Searched: all 13 shared-understanding model documents (keyword "consensus" — zero hits across the corpus); chorais/docs/adr/ (only incidental or negative mentions: ADR-0092 L224 "Inert consensus" as a recorded deficiency of the earlier cognition engine; ADR-0130 L247/L1144 and ADR-0129 L448 explicitly excluding consensus mechanisms from the discovery/federation models); all interview sessions (keyword "consensus" — zero hits); implementation register (L124: "5 incidental refs in internal/confidence … Recorded boundary states no implemented consensus engine exists"); chorais examples and tests/descriptors (zero hits). What the corpus does record is placement: Consensus as a required initial lexicon term (semantic-docs-generation.md#L256) and as a pattern example ("Patterns describe recurring structures", L425; content-graph-updates-spec.md#L147). The entry therefore carries only a labelled candidate synthesis and marks the semantic content Unknown | lattice/design-concerns/lexicon/consensus.md |
| canonical lexicon entry | ClosedCandidate | Candidate lexicon entry drafted with the definition explicitly labelled "Candidate synthesis — no canonical definition recorded"; boundaries, related concepts, diagram and evidence table present | lattice/design-concerns/lexicon/consensus.md |
| canonical diagram | ClosedCandidate | Candidate mermaid diagram included in the drafted entry (dashed candidate edges only; no promoted semantic edges; related concepts justified by co-listing in the recorded vocabularies, not invented) | lattice/design-concerns/lexicon/consensus.md |
| human and organisational example pair | ClosedCandidate | No attributable examples exist anywhere in the corpus — the entry states absence for both and provides labelled candidate illustrations for each; absence is evidenced in the Search Notes below | lattice/design-concerns/lexicon/consensus.md |

Definition state note: `definition_state: Missing` and `meaning_state: Unresolved` per the recorded graph. The canonical-definition row above records that gap as StillOpen; it is not closable because the term exists in the corpus only as vocabulary placement (lexicon list and pattern examples), never as semantic content.

## Search Notes

Corpus and other files inspected for this concept:

- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/ — all 13 model documents (knowledge-ontology.md, knowledge-foundations.md, understanding-model.md, engram-model.md, perspective-model.md, synaptic-model.md, collection-model.md, discovery-model.md, governance-model.md, operational-model.md, distributed-fabric-model.md, knowledge-exchange-model.md, service-nomenclature-and-stewardship-model.md) — keyword "consensus": zero hits
- chorais/docs/adr/ — keyword "consensus": ADR-0092, ADR-0093, ADR-0129, ADR-0130 only (incidental/negative)
- lattice/design-concerns/semantic-docs-generation.md (L231–L262, L423–L440)
- lattice/design-concerns/content-graph-updates-spec.md (L112–L155)
- lattice/docs/contracts/implementation-register.md (L118–L126)
- lattice/design-concerns/candidates/interview-sessions/ — all session files, keyword "consensus": zero hits
- chorais/examples/, lattice/tests/descriptors/ — keyword "consensus": zero hits
