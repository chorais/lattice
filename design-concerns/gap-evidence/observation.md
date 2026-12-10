# Gap Evidence — Observation

**Concept:** observation
**Status:** Candidate (pending authority disposition)
**Method:** Closure scan against the shared-understanding corpus, implementation register, examples and interview sessions; every citation verified by line.

## Closure Register

| Recorded missing material | Closure state | Closure evidence | Sources |
|---|---|---|---|
| canonical lexicon entry | ClosedCandidate | Candidate lexicon entry drafted: recorded definition retained (ADR-0115 L153; knowledge-ontology L151), boundaries, examples, related concepts, diagram, evidence table | lattice/design-concerns/lexicon/observation.md |
| canonical diagram | ClosedCandidate | Candidate mermaid diagram included in the drafted entry (dashed candidate edges only; no promoted semantic edges) | lattice/design-concerns/lexicon/observation.md |
| human and organisational example pair | ClosedCandidate | Corpus example used for the human example (Image Observation: Alice / Madrid / Rain, knowledge-ontology.md#L158–L161); organisational example from the semantic-engine proposal/observation posture (internal/semantic/engine.go#L24) and the register's observation record classes (implementation-register.md#L115); both cited in the entry | lattice/design-concerns/lexicon/observation.md |

Definition state note: `definition_state: Found` — the recorded definition ("a specialised form of Information derived directly from content") and boundary were verified in ADR-0115 (L153–L155) and the knowledge ontology (L147–L165) and carried into the entry without alteration. No definition gap to close.

## Search Notes

Corpus and other files inspected for this concept:

- chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md (L145–L170)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md (L140–L170, L1130–L1215)
- lattice/internal/semantic/engine.go (L1–L25)
- lattice/internal/assessment/assessment.go (L30–L55)
- lattice/internal/understanding/evidence.go (keyword scan: FailurePathObservation record class)
- lattice/docs/contracts/implementation-register.md (L110–L116)
- chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-06-stimulus-surface-contract.md (checked to distinguish Observation from the Stimulus Event observation layer, knowledge-ontology.md#L1185)
- lattice/design-concerns/candidates/interview-sessions/ (keyword scan for "observation" — no dedicated observation interview session found)
