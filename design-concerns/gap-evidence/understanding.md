# Gap Evidence — Understanding

**Concept:** understanding
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical lexicon entry | ClosedCandidate | Lexicon entry drafted from ADR-0123 Determination 1 plus F:6 §2 and the C-R1 controlled amendment (Results/Candidates/Signals; Engram construction separate); definition_state was already Found. | lattice/design-concerns/lexicon/understanding.md |
| canonical diagram | ClosedCandidate | Mermaid flowchart drafted inside the lexicon entry: Understanding plus six recorded related concepts, dashed candidate edges only. | lattice/design-concerns/lexicon/understanding.md |
| human and organisational example pair | ClosedCandidate | Human example from F:1 §6's family-vs-meteorological significance example over one information set (corpus-native illustration of the process); organisational example from EX-L2 (CAN-8) pipeline walk with "conditions, never records". Both cited in the entry. | lattice/design-concerns/lexicon/understanding.md |

Note: the pack's `example_evidence` cites EX-L2 (CAN-8) as primary subject — "descriptor, evidence, understanding, proposal, candidate, governance" — verified at lattice/tests/descriptors/EX-L2.yaml#L4-L5 and LRV-S12-CV-all.md#L226. The pack also contains a corrupted line reference (`Lundefined`) against LRV-S12-CV-all.md; the entry cites only verified lines (L36, L50, L51, L226).

## Search Notes

Corpus and source files actually inspected for this concept:

- chorais/docs/adr/ADR-0123-understanding-model.md (Determination 1, L299-L317)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/understanding-model.md (purpose L9; foundational principle L50-L92; definition/principle L100-L122; conceptual model L128-L150)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md (§6 Understanding, L197-L283; Addendum C C-R1, L1129-L1156)
- lattice/docs/contracts/implementation-register.md (L101: `internal/understanding`, `cmd/understanding`; L103 understanding-event)
- lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md (existence verified)
- lattice/tests/descriptors/EX-L2.yaml
- chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md (L36, L46, L50-L52, L226, L240)
- lattice/design-concerns/candidates/interview-sessions/topology-session.md (L304: principal boundary requiring continued review is Topology vs Understanding)
