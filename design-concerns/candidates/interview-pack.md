# Protected Concepts interview pack

- Generator: `docs-interview`, DOCS-INTERVIEW-SKILL-01 read directly from disk.
- Prepared: `2026-11-29T19:17:23.446+00:00`.
- Project: `/home/calum/dev/lattice`.
- Target category: **Protected Concepts**.
- Targets: **Topology**, **Tension**; both remain protected.
- Stage: question preparation only; no interview answers captured.
- State: **Candidate / Unresolved**; existing meanings remain Unknown.

The skill loader did not register the newly present skill. Its complete
on-disk specification and required contracts/principles were read directly.
The attached read-only interview-candidate file matches the on-disk five-field
template. It is a sample record shape, not a formal JSON Schema. The two JSON
packs retain its `id`, `type`, `reason`, `priority`, `questions` fields, with
structured unanswered questions inside the array.

## Discovery evidence

Only the two requested discovery documents supply the interview gaps:

- [Readiness report](../generated/discovery-readiness-report.md):
  protected missing definitions, canonical concept material and downstream
  readiness blockers.
- [Concept inventory](../generated/discovered-concepts.json):
  Topology at JSON pointer `/concepts/9`, Tension at `/concepts/12`.

Both records have `definition: null`, Candidate status, protected classification,
Missing definition/lexicon/diagram/example material and Unresolved meaning.
Their `related` fields are Candidate associations, not confirmed relationships.
Visual references are not canonical definitions.

No definitions, aliases, concept relationships, examples or outcomes are
proposed here. A source owner's Unknown, Missing, Unresolved or Disputed answer
is valid. Do not ask the owner to manufacture examples or graph links.

## Interview sequence

Both concepts have equal highest priority; discovery provides no evidence to
rank one above the other. Interview by readiness impact across both packs:

| Stage | Question IDs in each pack | Priority | Conditional readiness contribution |
|---|---|---|---|
| Existing wording, authority, refinement/replacement and protected compatibility | 01-04 | Highest | Lexicon, Graph, Documentation Generation |
| Boundaries and evidenced semantic relationships | 05-06 | High | Lexicon, Graph |
| Importance, misunderstandings, visual limits and existing examples | 07-11 | Medium | Lexicon, Documentation Generation |
| Evidenced audience needs | 12 | Medium | Lexicon, Journey, Documentation Generation |
| Existing approved diagram | 13 | Low | Lexicon, Documentation Generation |

Each question's exact readiness areas are stored in its JSON record. These
are possible evidence contributions after review, not rating upgrades.

## Source-owner question sets

- [Topology: 13 questions](./candidate-concepts/topology-interview.json).
- [Tension: 13 questions](./candidate-concepts/tension-interview.json).

Within each pack, ask 01-04 first. Do not treat an answer as canonical merely
because the interviewee supplied it. If wording is unavailable or disputed,
retain that state; subsequent answers cannot silently establish a definition.
Ask boundary questions without endorsing the inventory's candidate associations.
Ask for existing examples and diagrams rather than composing new ones.

## Answer capture and review

Use the [candidate concepts record](./candidate-concepts.md) for the capture
requirements. For every answer record the question ID, verbatim response,
state, supporting source, actual interview date, interview subject/role and
confidence basis. Unknown traceability fields must stay Unknown.

No interview date, source-owner identity, confidence or answer is fabricated.
Preparation time is not an interview date. Partially answered questions retain
their unanswered parts; disputed wording remains Disputed and Unresolved.
Human review and recorded source authority precede any lexicon change.

## Outputs and scope

- [Candidate concepts and capture requirements](./candidate-concepts.md).
- [Unresolved question register](./unresolved-questions.md).
- [Readiness impact analysis](./readiness-impact-analysis.md).
- [Pattern scope record](./candidate-patterns.md).
- [Journey scope record](./candidate-journeys.md).
- [Story scope record](./candidate-stories.md).
- [Audience scope record](./candidate-audiences.md).

The four non-concept candidate files satisfy the skill's required output list
and explicitly record exclusions. They do not contain invented candidates.
No source, discovery inventory, graph, readiness rating or website is modified.
No downstream skill, promotion or authority act is performed.

## Input fingerprints

Source revisions are captured as SHA-256 of the working-tree bytes consumed:

| Input | SHA-256 |
|---|---|
| discovery-readiness-report.md | `9ae01d7d7a9bdf9fb27b88a6e6033c4374e231b5ef299c0e00ae8f2775497f1e` |
| discovered-concepts.json | `6d5d62e20c620889291e492de9b3470828a9d11c7778796349d8d8a930f17891` |
| docs-interview/SKILL.md | `14b9e82b2aec995f5238e1d08c584dbf7356b042105b8319c07c225019b19a8e` |

Current project invariants, the three required contracts and four required
principles were read as governing policy. They do not supply missing Topology
or Tension meanings. Current shared resource amendments remain untouched.
