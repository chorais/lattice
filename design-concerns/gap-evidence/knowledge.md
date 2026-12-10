# Gap Evidence — Knowledge

**Concept:** knowledge
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical lexicon entry | ClosedCandidate | Lexicon entry drafted from ADR-0115's Knowledge/Knowledge Fabric definitions plus F:1 §3/§6/§14 "not" statements; definition_state was already Found. | lattice/design-concerns/lexicon/knowledge.md |
| canonical diagram | ClosedCandidate | Mermaid flowchart drafted inside the lexicon entry: Knowledge plus six recorded related concepts, dashed candidate edges only. | lattice/design-concerns/lexicon/knowledge.md |
| human and organisational example pair | ClosedCandidate | Human example from EX-P2 (belief vs settled consensus; no privileged account); organisational example from the "Project Atlas is governed by ADR-0114" single-Assertion knowledge and the Knowledge Collections of F:2.2. Both cited in the entry. | lattice/design-concerns/lexicon/knowledge.md |

Note: the pack records implementation state **Partial** (no independent Knowledge object). The implementation register itself resolves this as *consistent with* the recorded boundary (lattice/docs/contracts/implementation-register.md#L112); the entry records that explicitly rather than treating it as a gap.

## Search Notes

Corpus and source files actually inspected for this concept:

- chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md (L196-L216, L220-L230)
- chorais/docs/adr/ADR-0116-knowledge-assertion-model.md (Determination 1, L14-L28; Determination 7, L305-L320)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md (§3 Content, §4 Information, §6 Understanding, §8 Assertions, §9 Facts, §14 Memory)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-foundations.md (F:2.2 Knowledge Collections, L35-L53)
- lattice/docs/contracts/implementation-register.md (L112: knowledge Partial)
- lattice/tests/descriptors/EX-P2.yaml
- chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md (L23, L100, L222, L238, L276)
- lattice/design-concerns/candidates/interview-sessions/topology-session.md (L304-L309: Understanding vs Topology boundary; concepts not replaced)
