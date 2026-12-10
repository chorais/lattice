# Gap Evidence — Lens

**Concept:** lens
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical lexicon entry | ClosedCandidate | Lexicon entry drafted from ADR-0121 Decision and Determinations 1/3/4 (how vs why; thresholds select never modify; vocabulary references registry identities); definition_state was already Found. | lattice/design-concerns/lexicon/lens.md |
| canonical diagram | ClosedCandidate | Mermaid flowchart drafted inside the lexicon entry: Lens plus five recorded related concepts, dashed candidate edges only. | lattice/design-concerns/lexicon/lens.md |
| human and organisational example pair | ClosedCandidate | Human example from EX-SUN ptolemaic vs modern lens divergence (CAN-1, per the recorded basis); organisational example from ADR-0121 threshold-selection boundaries over a multi-family evidence corpus (EX-P4). Both cited in the entry. | lattice/design-concerns/lexicon/lens.md |

Note: the pack's `example_evidence` names EX-SUN (CAN-1) for lens divergence (ptolemaic vs modern astronomy) and CAN-9 for lens-chain canonical support; the entry cites the descriptor lines and the CV-D1 B4 line directly.

## Search Notes

Corpus and source files actually inspected for this concept:

- chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md (Decision L204-L209; Determination 1 L211-L237; Determination 3 L310-L325; Determination 4 L327-L345)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/perspective-model.md (L133-L135; L3905-L3913)
- lattice/docs/contracts/generated/FA-LENS.md (field contracts, L22-L33)
- lattice/docs/contracts/implementation-register.md (L82: `internal/lens`; L83 lens-chain-execution)
- lattice/tests/descriptors/EX-SUN.yaml (lens chain declaration; M1/K1 divergence records)
- chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md (L48, L104, L219, L227)
- lattice/design-concerns/candidates/interview-sessions/topology-session.md (L149, L304: Lens among protected concepts; Topology↔Lens edges Unresolved)
