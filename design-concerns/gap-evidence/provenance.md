# Gap Evidence — Provenance

**Concept:** provenance
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical lexicon entry | ClosedCandidate | Candidate lexicon entry drafted: recorded definition retained (ADR-0116 L206: origin class Declared/Inferred/Correlated/Experiential/External), boundaries (not trust; not acceptance; five classes ≠ six-element chain), related concepts, diagram, evidence table | lattice/design-concerns/lexicon/provenance.md |
| canonical diagram | ClosedCandidate | Candidate mermaid diagram included in the drafted entry (dashed candidate edges only; no promoted semantic edges) | lattice/design-concerns/lexicon/provenance.md |
| human and organisational example pair | ClosedCandidate | No attributable human example found in the corpus — the entry states this and provides a labelled candidate illustration; the organisational example is drawn from the verified record-contract admission floor and the read-only chain resolver (ECOS-UNDERSTANDING.md#L32; internal/provenance/chain.go#L5) | lattice/design-concerns/lexicon/provenance.md |

Definition state note: `definition_state: Found` — the recorded definition (Assertion origin class) was verified at ADR-0116-knowledge-assertion-model.md#L206 and the six-element chain boundary at ADR-0157-registry-trust-and-provenance-model.md#L83 and lattice/internal/provenance/chain.go#L1. No definition gap to close.

## Search Notes

Corpus and other files inspected for this concept:

- chorais/docs/adr/ADR-0116-knowledge-assertion-model.md (L195–L215)
- chorais/docs/adr/ADR-0157-registry-trust-and-provenance-model.md (L1–L110)
- lattice/docs/contracts/generated/ECOS-UNDERSTANDING.md (L25–L45)
- lattice/internal/provenance/chain.go (L1–L20)
- lattice/docs/contracts/implementation-register.md (L88–L92)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/discovery-model.md (Discovery Provenance sections, L918–L960, L1148, L1378, L1987)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md, engram-model.md, distributed-fabric-model.md (keyword scans for provenance mentions)
- lattice/design-concerns/candidates/interview-sessions/topology-session.md (TOP-02 formal-provenance deferrals — documentary provenance of interview records, a distinct use; no Assertion-level provenance interview session found)
