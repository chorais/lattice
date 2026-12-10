# Gap Evidence — Confidence

**Concept:** confidence
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical lexicon entry | ClosedCandidate | Lexicon entry drafted from ADR-0117 Determination 7 (Canonical Confidence) plus the orthogonality rule and the J-13 governance boundary; definition_state was already Found. | lattice/design-concerns/lexicon/confidence.md |
| canonical diagram | ClosedCandidate | Mermaid flowchart drafted inside the lexicon entry: Confidence plus six recorded related concepts, dashed candidate edges only. | lattice/design-concerns/lexicon/confidence.md |
| human and organisational example pair | ClosedCandidate | Human example from EX-P2's ten declared confidence families and the Historical-Belief 0.95 vs Scientific-Model 0.95 distinction; organisational example from the ADR-0117 high/low status-confidence independence pair. Both cited in the entry. | lattice/design-concerns/lexicon/confidence.md |

Note: the pack's `example_evidence` names EX-L3 (CAN-9) as the explicit-secondary-subject estate ("CAN-9 explicitly explains confidence and interpretation as concepts"); the entry cites EX-L3 directly at its header lines and EX-P2 for the family taxonomy. The capability ledger records that no capability-dedicated canonical example exists for confidence families as primary subject (MC-1, LRV-S12-CV-all.md#L249) — the drafted entry closes the lexicon-entry gap only, not that enrichment item.

## Search Notes

Corpus and source files actually inspected for this concept:

- chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md (Determination 7, L429-L473)
- chorais/docs/adr/ADR-0116-knowledge-assertion-model.md (Canonical Confidence field, L203; L185-L189)
- lattice/docs/contracts/implementation-register.md (L66: `internal/confidence`)
- lattice/contracts/families/fa-knowledge.yaml (Canonical Confidence field, L76-L80)
- lattice/tests/descriptors/EX-L3.yaml, EX-P2.yaml
- chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-REGISTER-ACT-02-confidence-family-registry.md (L78, L87, L126)
- chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-CONFIDENCE-FAMILY-REGISTRY-01-registry-review.md (L184, L205)
- chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-PE-D6-perspective-execution-verification-report.md (L20)
- chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md (L12, L27, L104, L227, L249)
- lattice/design-concerns/candidates/interview-sessions/topology-session.md (L304: Confidence among protected concepts Topology does not replace)
