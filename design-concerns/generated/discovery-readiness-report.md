# Lattice discovery readiness report

- Operation: `DOCS-DISCOVER-SKILL-01`, discovery only.
- Request timestamp: `2026-11-29T00:00:52.138Z`.
- Project root: `/home/calum/dev/lattice`.
- Website root: `/home/calum/dev/website`.
- Provenance: [design-concerns summary](./design-concerns-summary.json).
- Inventory and method: [discovery report](./discovery-report.md).

Readiness is an evidence-based assessment, not approval or a lifecycle
transition. Ratings are exclusively **NONE, LOW, MEDIUM, HIGH, COMPLETE**.
Unknown evidence is described in findings rather than used as a rating.
Successful discovery does not imply readiness for a full graph, generation
or publication.

## Readiness summary

| Category | Rating | Basis and principal blockers |
|---|---|---|
| Lexicon Readiness | MEDIUM | 38 concepts/30 source descriptions; 8 definitions Missing, dedicated lexicon Missing |
| Pattern Readiness | LOW | 19 names/structures; no complete project topology/diagram/example packages |
| Journey Readiness | LOW | 6 inspiration candidates and 5 technical workflows; no complete audience adoption journeys |
| Story Readiness | NONE | 7 project titles, 0 complete project narratives; shared illustrative story is separate |
| Reference Readiness | HIGH | 25 bounded surfaces and 43 record classes; public/distributed/deployment gaps remain |
| Graph Readiness | LOW | 9 explicit relationships; semantics, content coverage and degree gates are not established |
| Documentation Generation Readiness | LOW | Substantial reference evidence, but accepted graph and required complete content are Missing |
| Publication Readiness | NONE | No Lattice site subtree, generated content, validated graph/navigation or publication evidence |

## Lexicon Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json). All 24 required
initial terms and all ten protected terms are inventoried. Sixteen initial
terms and eight protected terms have anchored source descriptions. Overall,
30 of 38 concepts have source descriptions; eight definitions remain
Missing: Topology, Cluster, Narrative, Tension, Resolution, Belief, Signal
and Consensus.

Canonical Assertion/Confidence/Perspective/Lens/Understanding/Engram boundaries
are supported by Architecture Decision Records and the controlled ontology
amendment. Some inventory descriptions are explicitly scoped implementation
summaries, not universal definitions.

Safe use: retain source excerpts and scope/boundary evidence for later review.
Blocked: claiming a complete canonical lexicon, replacing ratified meanings
with shared examples, or promoting entries with Unknown meaning. Dedicated
lexicon entries, project diagrams and complete paired human/organisation
examples remain Missing. The amended theme is visual guidance, not
definition authority.

## Pattern Readiness: LOW

Evidence: [pattern inventory](./discovered-patterns.json). Eleven records are
name/example candidates; eight are recorded repeated structures/behaviours.
Repeated admission/retrieval, immutable supersession, reference boundaries,
proposal/governance separation, trust/visibility and replay structures are
supported by architecture or implementation evidence.

Safe use: carry found names and source structures as evidence.
Blocked: complete pattern pages or canonical topology promotion. Topology
fields remain null/Missing rather than invented. Complete project diagrams,
indicators and narrative example packages are not established. Shared
illustrations do not settle project pattern meanings or aliases.

## Journey Readiness: LOW

Evidence: [journey inventory](./discovered-journeys.json). Six layout
inspiration candidates and five technical workflows are Found. The
technical workflows expose steps, observable outputs and limitations.
They do not supply documented human adoption, expansion, maturity or
organisational outcomes.

Safe use: preserve technical sequences and distinguish request/response
behaviour from adoption claims.
Blocked: full audience journeys. The six inspiration items have no explicit
audience mapping, and unsupported mappings have been removed. No journey
has evidenced complete stages plus the required five-concept,
three-pattern and two-story coverage. The shared Researcher Journey is
an illustrative format example, not observed Lattice adoption.

## Story Readiness: NONE

Evidence: [story inventory](./discovered-stories.json). Seven project story
titles are Found, but zero complete project narratives were discovered.
Scenario/conflict/evolution/resolution fields remain null/Missing.
Eight project architectural/test/demonstration examples are separately
classified.

A complete Two Architects Disagree narrative is Found in shared examples.
It is a format demonstration; project adoption and authority are Unresolved.
It is not counted as a completed Lattice story.

Safe use: retain title evidence, fixtures and illustrative examples with their
provenance. Blocked: claiming project narrative readiness, adopting the shared
story as canonical without source-owner evidence, or fabricating participant
outcomes/lessons. Required story concept coverage and three stories per
significant concept are not established.

## Reference Readiness: HIGH

Evidence: [reference inventory](./discovered-reference-surfaces.json).
Twenty-five bounded surfaces include build/module context, CLIs, provider
configuration, internal APIs, schema/register families, local integration,
tests and architecture lineage. Forty-three generated record classes are
inventoried; FABRIC-FF-A remains excluded/deferred.

Safe use: evidence-grounded current command/internal API/provider reference
planning, preserving documented errors and capability boundaries. Internal
Go APIs must not be described as a public SDK. Implementation found does
not mean freshly tested or certified.

Not COMPLETE: seven categories remain unestablished or Deferred, including
public REST/SDK/event delivery, complete production deployment,
re-evaluation execution, remote/distributed runtime and provider
update/delete/index/pagination. Live PostgreSQL certification was not run.
No standalone shared Reference schema was supplied.

## Graph Readiness: LOW

Evidence: [explicit relationships and concepts](./discovered-concepts.json),
[constraints/model distinctions](./design-concerns-summary.json).
Nine explicit source statements have source/target/type/confidence/evidence.
These can be preserved without reinterpreting source meaning.

Inventory `related`/audience associations are not confirmed typed edges.
Stable discovery IDs and shared-format `canonical_id` equivalents are
provided without creating nodes or promoting lifecycle status. The shared
contract's required categories and the enum's additional audience category
are recorded distinctly; no graph-model reconciliation is claimed.

Safe use: retain a bounded evidence subset and its explicit relationships.
Blocked: calling a full graph complete or valid. Missing definitions,
pattern structure, journey/story coverage, degree >= 3 and absence of
orphans are not established. Single-node schemas do not make incomplete
discovery records complete content. No graph/navigation/coverage artifact
was produced, and no graph validation was performed.

## Documentation Generation Readiness: LOW

Evidence: the seven inventories provide useful source material, especially
for bounded technical reference. They do not provide an accepted semantic
graph, complete canonical concept packages, complete patterns, audience
journeys or project story coverage.

Safe use: generation preparation and gap triage only.
Blocked: full documentation generation, schema-shaped placeholder content,
new meanings/outcomes or automatic adoption of illustrative examples.
Resolve the remaining source-root reference and preserve generated/custom/
root ownership before a later, separately authorised generation operation.

## Publication Readiness: NONE

Evidence: the requested website root exists as a Chorais-labelled Just the
Docs site; no Lattice subtree exists. Appendix E defines future generated
and human-owned custom roots, not proof of published pages.

Blocked: publication. Generated content, graph/navigation validity,
semantic truthfulness validation, useful audience coverage, meaningful
relationships, story/journey coverage and publication artifacts are Missing
or unverified. No website build, downstream validation or deployment was
performed. Theme completeness is not publication readiness.

## Recommended Next Activity

Perform a targeted **source-owner documentation audit**, using this evidence
package to:

1. Resolve the residual `design-concerns/lattice/` reference at invariant
   line 41 without silently rewriting authority.
2. Confirm how shared graph metadata, IDs/types and schema requirements are
   applied to project content; keep illustrative examples non-authoritative.
3. Resolve the eight Missing definitions, especially protected Topology and
   Tension, through recorded source decisions rather than discovery inference.
4. Record missing canonical concept packages, pattern topology/examples,
   audience goals/mappings, adoption journeys and project story narratives
   in authoritative source material.
5. Resolve stale capability prose by milestone scope and retain precise
   current implementation limits.

After new source evidence or decisions are recorded, re-run discovery.
Only then undertake full graph construction once the missing semantic,
narrative and connectivity evidence permits it. A separately requested
scoped evidence graph must retain all exclusions and must not be presented
as full documentation readiness.

## Recommended Next Skill

**`docs-audit`** for targeted evidence/authority gap assessment.
This is a recommendation only; it was not executed.

Subsequent conditional skills: `docs-discover` after source amendments,
then `docs-graph` when sufficient evidence exists. Later generation,
validation and publication remain separate operations.

## Blocked Activities

- Full contract-compliant graph promotion while definitions, narratives
  and meaningful degree/coverage evidence are Missing.
- `docs-generate` before sufficient content and an accepted semantic graph.
- `docs-validate` as a substitute for absent evidence or invented content.
- `docs-publish` before validated content/navigation, audience usefulness
  and publication evidence.
- Source, governance or human-owned website mutation during discovery.

## Assessment limitations

Found means source evidence exists, not fresh runtime verification.
Unknown/Missing/Unresolved states are explicit, and Candidate records are
not canonical lifecycle acts. This report reports readiness; it does not
perform any authority act or execute another documentation skill.
