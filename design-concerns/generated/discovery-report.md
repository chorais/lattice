# Lattice documentation discovery

- Operation: re-execution of `DOCS-DISCOVER-SKILL-01`, discovery only.
- Request timestamp: `2026-11-29T00:00:52.138Z`.
- Project root: `/home/calum/dev/lattice`.
- Website root: `/home/calum/dev/website`; publication context only.
- Lattice revision: `55c975954eb8d2247938973a74c2a40b26cb5e81`.
- Website revision: `78cd7e77d7b6cc44ae143d27f4adab3b256df888`.
- External architecture/skill revision: `e96ef5b40dad28914324f1980bfb4b34f6460d29`.

Discovery completion and downstream readiness are separate findings. See the
[readiness report](./discovery-readiness-report.md) for all eight assessments,
blockers and recommendations.

## Scope and evidence discipline

Read the amended skill and all 30 shared resources: four contracts, five
principles, seven schemas, five examples, six enums and three ID specifications.
Read all five mandatory Lattice design concerns and their README. Discovery
followed **Invariants -> Theme -> Lexicon -> Audience Model -> Concepts ->
Patterns -> Journeys -> Stories -> References**.

The Lattice tracked revision is unchanged from the previous pass. The external
architecture/history evidence is unchanged between captured Chorais revisions;
amended shared resources and project design concerns were re-read. Important
architecture and implementation boundaries were rechecked directly. Prior
generated inventories were refreshed as evidence reports, not treated as
authority. Current source fingerprints are retained in the
[design-concerns summary](./design-concerns-summary.json).

Truthfulness findings are Found, Not Found or Unknown. Incomplete evidence is
additionally marked Missing, Unresolved or Candidate; no assumed meanings,
adoption outcomes, capabilities or semantic links were supplied.

## Inventory

| Inventory | Count | Qualification |
|---|---:|---|
| Concepts | 38 | 30 source descriptions; 8 Missing definitions/Unknown meanings |
| Initial required terms | 24 | All inventoried; 16 have source descriptions |
| Protected terms | 10 | All inventoried; 8 have source descriptions |
| Patterns | 19 | 8 repeated structures; 11 name/example candidates |
| Audiences | 9 | Explicit audience names/questions; separate goals remain Unknown |
| Journeys | 11 | 5 technical workflows; 6 inspiration candidates |
| Project story candidates | 7 | Titles only; 0 complete project narratives |
| Separate project example evidence | 8 | Architecture, test scenarios and executable demonstration source |
| Reference surfaces | 25 | Commands, internal APIs, schemas, providers, integration, tests and context |
| Documented record classes | 43 | Active generated classes; FABRIC-FF-A remains excluded/deferred |
| Unestablished reference categories | 7 | Explicit absence, Unknown or Deferred |
| Explicit relationship evidence | 9 | Source-backed statements; not a generated graph |

Shared examples are recorded separately: a Researcher Journey, a complete
Two Architects Disagree story and the Assertion concept format illustration.
They demonstrate format/quality. They are **not** project adoption evidence,
completed Lattice stories or a source of new canonical definitions.

## Amended theme and layout

[LATTICE-THEME-01](../lattice-theme.md) now independently specifies the visual
theme. Its metaphors are **A Living Cognitive Fabric** and **A Map Of Thought**.
The narrative is Many Assertions -> Connected Relationships -> Emerging
Understanding -> Cognitive Tension -> Evolving Knowledge.

Knowledge fields, synaptic structures, relationship networks, cognitive
clusters, perspective layers and understanding topologies are preferred.
Brains, robots, AI faces, hexagon grids, blockchain graphics and corporate
stock photography are excluded. Existing colour values and the Space
Grotesk/Inter/JetBrains Mono typography remain recorded in the summary.

Nodes represent Assertions; connections represent Relationships. Confidence
is represented through brightness, weight and prominence. Perspectives use
layers, filters and lenses. Tension is visible strain, not an error indicator.
Visuals must not imply One Truth, One Perspective or Absolute Certainty.
Permitted and forbidden motion are inventoried without claiming implementation.

The old byte-identical theme/layout finding is no longer current. Navigation
groups, inspiration journey titles and desired API/SDK/event headings remain
in [repository-layout-spec.md](../repository-layout-spec.md). Previous
citations for that content now point there, not into unrelated sections of
the amended visual theme.

## Meaning and capability boundaries

1. **ADR means Architecture Decision Record.** Architecture lineage is
   external to Lattice, in sibling Chorais; it is not a shared deployment.
2. **Assertion is atomic canonical Knowledge.** It exists once and admits
   multiple Perspective interpretations. Evidence is itself Knowledge.
   Relationship is a distinct first-class fabric artefact.
3. **Canonical Confidence is strength of belief**, not truth, authority,
   Fact Status or a substituted evidence score. Perspective is the interpretive
   stance; Lens is the configured mechanism. Shared simplified examples do
   not replace the project-specific definitions.
4. **Understanding is a governable reasoning process.** The controlled
   ontology amendment separates Results/Candidates/Signals from subsequent
   Engram construction. ECOS-UNDERSTANDING is a descriptive carrier,
   not the process itself and not FA-ENGRAM.
5. **Schema is not Governance.** Assessment is read-only; proposals do not
   grant status. Determination records transcribe externally supplied acts.
   Foundation records trigger events with `re_evaluation_executed: false`.
6. **Trust is evaluated at use; visibility at realised access surfaces.**
   Verdicts are not cached or propagated. ECOS-UNDERSTANDING has local
   Layer-B trust only. Registry resolution is exact, local and register-pinned.
7. **Current source existence is not fresh certification.** Historical
   pauses/provider notes/deferral prose retain milestone scope. Register
   revision 14 and current command/store implementations establish bounded
   implementation existence, not production fitness.
8. **Internal APIs and record contracts are not public services.** No public
   REST server, SDK, webhooks/event delivery, full mesh/federation runtime,
   remote registry or complete production deployment guide was established.
   The Understanding CLI uses an echo Producer demonstration, not an AI
   model integration.
9. **Persistence surfaces remain bounded.** Enumeration lists ordered
   references; it is not indexing or pagination. Typed Assertion supersession
   is not provider in-place update/delete. PostgreSQL certification needs a
   live server; skipped tests are not certification.

## Gaps, uncertainties and potential orphans

- A dedicated Lattice lexicon is **Missing**. The initial vocabulary list is
  not a set of complete canonical entries.
- Definitions remain **Missing**, and meanings **Unknown/Unresolved**, for
  Topology, Cluster, Narrative, Tension, Resolution, Belief, Signal and
  Consensus. New cluster/tension imagery does not author generic definitions.
- Pattern names and repeated source structures are found, but complete
  topology/diagram/example packages are **Missing**. Do not equate Emergence
  with Emergent Understanding or fill structure from illustrative names.
- Six inspiration journeys lack explicit audience mappings and complete
  stages. Their unsupported mappings were removed. Five technical workflows
  are source sequences, not audience adoption narratives or outcomes.
- All seven project story bodies are **Missing**. A shared complete story
  remains separately classified; fixture expectations are not authored stories.
- Canonical concept diagrams and paired human/organisation examples have
  not been established as complete project lexicon packages.
- Section 1 of [the invariants](../documentation-invariants.md) now agrees
  with Appendix E on `<project>/design-concerns/`, but line 41 still names
  `design-concerns/lattice/`. The nested directory is Missing; the residual
  inconsistency is **Unresolved**. Discovery uses the user-supplied existing root.
- Shared node schemas/enums, examples and graph-contract metadata require
  explicit downstream interpretation; discovery has not reconciled their
  differences or created a graph. No standalone Reference/Foundation or
  discovery-envelope schema was supplied.
- Existing discovery IDs are retained. `canonical_id` records their shared
  ID-format equivalents, not published nodes. Recorded/Implemented/Candidate
  are evidence states, not canonical content lifecycle promotions.
- `related` and audience associations are contextual inventory associations,
  not typed semantic edges. Only the nine explicit relationship evidence
  records are confirmed source statements. Sparse entries, including
  Consensus and Polarisation, are **potential orphans**, not validated graph
  orphans. No edges were invented to reach degree or narrative-density gates.

## Ownership and outputs

All nine required discovery artifacts are beneath this directory:

- [Design concerns, provenance and conflicts](./design-concerns-summary.json)
- [Concepts and explicit relationship evidence](./discovered-concepts.json)
- [Patterns](./discovered-patterns.json)
- [Audiences](./discovered-audiences.json)
- [Journeys](./discovered-journeys.json)
- [Stories and separate examples](./discovered-stories.json)
- [Reference surfaces](./discovered-reference-surfaces.json)
- [This discovery report](./discovery-report.md)
- [Separate readiness report](./discovery-readiness-report.md)

Appendix E reserves future website projection for
`/home/calum/dev/website/lattice/generated/`, human custom content for
`/home/calum/dev/website/lattice/custom/`, and root landing/index ownership
for humans. No Lattice website subtree exists. Existing Chorais-labelled
Just the Docs configuration was not changed.

No source/design-concern input, website content or governance state was
modified. No `docs-graph`, `docs-generate`, `docs-validate` or `docs-publish`
operation was executed. No graph, navigation model, coverage/generation
manifest or website pages were produced.

## Completion checks

Discovery gates are complete: mandatory inputs read; all inventories and both
reports produced; explicit missing/uncertain states retained; current
provenance captured. Package consistency checks cover JSON parsing, inventory
IDs/associations, source file/line anchors, fingerprints, counts, readiness
ratings and local report links.

These checks are artifact integrity checks, **not** execution of
`docs-validate`, graph validation, runtime tests, certification or publication
approval. The single-node schemas do not falsely validate incomplete
discovery evidence as complete downstream content.

Result: **PASS** for nine artifacts, seven JSON documents, 109 unique inventory
IDs, 266 valid evidence anchors, 125 unchanged source fingerprints, all 30
recorded shared resources, nine relationship-schema records and all eight
readiness categories/recommendations. Source and website worktree checks
confirm no tracked input changes; the website and shared-resource worktrees
remain clean.
