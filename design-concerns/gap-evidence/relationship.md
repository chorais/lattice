# Gap Evidence — Relationship

**Concept:** relationship
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical lexicon entry | ClosedCandidate | Lexicon entry drafted from ADR-0118 Determination 1 (definition and first-class independence) plus ADR-0115 F:1 definitions; definition_state was already Found. | lattice/design-concerns/lexicon/relationship.md |
| canonical diagram | ClosedCandidate | Mermaid flowchart drafted inside the lexicon entry: Relationship plus five recorded related concepts, dashed candidate edges only. | lattice/design-concerns/lexicon/relationship.md |
| human and organisational example pair | ClosedCandidate | Human example from F:1 §10 emergent relationship (Family Holiday Engram relates_to Tour Operator Engram); organisational example from F:1 §10 asserted relationship ("Project Atlas is governed by ADR-0114") with the ADR-0118 stated-within boundary. Both cited in the entry. | lattice/design-concerns/lexicon/relationship.md |

Note: unlike the other seven concepts, this pack carried no `example_evidence` block — but corpus examples for both asserted and emergent relationships exist in F:1 §10 and were not previously recorded against the concept; they are now cited in the drafted entry. Recorded pack basis "Knowledge Fabric depends on Relationships; single-Assertion Knowledge does not" is corroborated at ADR-0115#L206-L210.

## Search Notes

Corpus and source files actually inspected for this concept:

- chorais/docs/adr/ADR-0118-relationship-model.md (Determination 1, L249-L277; Determination 2, L279-L290)
- chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md (L196-L216)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md (§10, L464-L539)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md (foundational principle, L50-L62)
- lattice/docs/contracts/implementation-register.md (L94: Relationship contract types and behaviour tests)
- lattice/contracts/families/fa-knowledge.yaml (FA-RELATIONSHIP, L169-L182)
- lattice/docs/contracts/generated/FA-RELATIONSHIP.md (existence verified)
- lattice/design-concerns/candidates/interview-sessions/topology-session.md (L149, L304: Relationship among protected concepts; Topology↔Relationship edges Unresolved)
