# Gap Evidence — Assertion

**Concept:** assertion
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical lexicon entry | ClosedCandidate | Lexicon entry drafted with ADR-0116 D-1/D-2/D-6 definition, boundaries, Why-It-Matters and Evidence table; definition_state was already Found, so the entry seeds from the recorded definition without invention. | lattice/design-concerns/lexicon/assertion.md |
| canonical diagram | ClosedCandidate | Mermaid flowchart drafted inside the lexicon entry: Assertion plus six recorded related concepts, dashed candidate edges only, no promoted semantic edges. | lattice/design-concerns/lexicon/assertion.md |
| human and organisational example pair | ClosedCandidate | Human example drawn from EX-SUN (Ra belief vs modern-astronomy assertions preserved side by side, cited to descriptor lines); organisational example from the "Project Atlas is governed by ADR-0114" atomicity ruling. Both cited in the entry. | lattice/design-concerns/lexicon/assertion.md |

Note: the pack's `example_evidence` names EX-L1 (CAN-7, assertion `asrt-lrv-dec-1`) and EX-L2 (CAN-8) as primary-subject estates; the drafted entry cites EX-SUN (CAN-1) for the human example because that corpus carries subject-verb-object assertions in human terms, and cites the recorded CAN-7 support for why-it-matters. No example was invented.

## Search Notes

Corpus and source files actually inspected for this concept:

- chorais/docs/adr/ADR-0116-knowledge-assertion-model.md
- chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md
- lattice/docs/assertion-path.md
- lattice/docs/contracts/implementation-register.md (L62: `internal/assertion` implemented)
- lattice/contracts/families/fa-knowledge.yaml (FA-ASSERTION, INV-1..INV-4)
- lattice/tests/descriptors/EX-SUN.yaml, EX-L1.yaml, EX-L2.yaml
- chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md (L12, L32, L225-L226)
- lattice/design-concerns/candidates/interview-sessions/topology-session.md (L304-L309: Assertion listed among protected concepts that Topology does not replace)
