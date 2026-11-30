# Topology evidence report

## Purpose and limits

Investigate whether existing Lattice design material already contributes to
the meaning of **Topology**, including passages that do not use that word.
This is an evidence report, not a lexicon entry, definition, proposal or
authority act. No final definition is synthesised.

- Prepared: 2026-11-29.
- Lattice source revision: `55c975954eb8d2247938973a74c2a40b26cb5e81`.
- Chorais architecture source revision:
  `e96ef5b40dad28914324f1980bfb4b34f6460d29`.
- Sources were read from the working trees. Lattice's
  [design-concerns directory](./design-concerns/) was untracked at inspection;
  its contents are not represented by the Lattice commit above.
- Generator: AI assistant using Copilot SDK in VS Code.

The architecture corpus is in sibling Chorais, as identified by the
[Lattice README](./README.md#L10). Its location does not imply a shared
deployment or implementation.

### Search coverage

| Requested corpus | Search and inspection |
|---|---|
| ADRs | Searched topology references across Chorais ADRs; focused on the Lattice/ECOS-F ADR-0115 through ADR-0144 corpus and inspected relevant determinations and reconciliation annotations. Other registry/memory topology hits were checked for scope rather than treated as definitions of the protected concept. |
| Shared Understanding | Searched all 13 ECOS-F shared-understanding Markdown documents, then inspected relevant passages in perspective, foundations, ontology, synaptic, engram, discovery, distributed-fabric and exchange material. |
| Knowledge Ontology | Inspected F:1's fabric, evidence, relationship and divergence passages, plus its controlled Addendum C and the corresponding ratified ontology material. |
| Object Model | Inspected ADR-0140's schema authority, artefact inventory and reference discipline; related Assertion, Relationship, Engram, Collection and Aggregate models; and the generated Relationship contract as subordinate corroboration. |
| Design Concerns | Read documentation invariants before theme material; inspected layout, graph requirements, concept protection and relevant visual passages. |
| Semantic Documentation Material | Inspected semantic generation requirements, pattern/template material, content-graph specifications, discovery findings and existing candidate interview provenance. |

Searches included case-insensitive `topolog`, and non-term searches for
connection, traversal, structure, perspective, confidence, reference,
lineage, divergence and evolution. This was a targeted conceptual
investigation, not a claim to have read every line of the design corpus.
Shared documentation-skill contracts and principles governed evidence
handling; they were not treated as Lattice-specific semantic evidence.

### Reading the evidence

- **Explicit usage**: the passage actually uses topology.
- **Implicit contribution**: the passage describes a relevant structure,
  connection, interpretation or change without defining Topology.
- **Boundary evidence**: the passage prevents an unsupported conflation.

These are report labels, not new Lattice concepts. Each explanation below
states only why the passage may be relevant; it does not promote the passage
into a definition.

**Authority distinctions:** ratified ADRs are identified as such. A Shared
Understanding passage's draft/candidate status is retained even where a later
ADR ratifies particular positions. Controlled amendments are distinguished
from historical body text. Design specifications govern documentation or
visualisation within their stated scope, not automatically ontology.
Generated findings and interview candidates are not independent semantic
authority.

## A. Shared Understanding and Knowledge Ontology

### E01. The corpus explicitly names an Understanding Topology

**Source:** [perspective-model.md, F:4.17, Understanding Topology](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/perspective-model.md#L3506).

**Standing:** Shared Understanding; F:4.17 is labelled Candidate Finding.
**Kind:** Explicit usage.

**Relevant excerpt:**

> Current relationship model:
>
> ```text
> Perspective
>         ↓
>
> Lens Chain
>         ↓
>
> Understanding
>         ↓
>
> Engram
> ```

**Why it may contribute:** Under the literal heading "Understanding
Topology", the source supplies a relationship model rather than a standalone
definition. This is direct evidence that topology language already occurs in
the conceptual architecture, not only in website imagery. The direct
Understanding-to-Engram sequence must be read with E18's later amendment.
It cannot be quoted unqualified as the current output model.

### E02. Knowledge Fabric is described through organisation and relationships

**Source:** [knowledge-ontology.md, section 12](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L586).

**Standing:** Discovery Draft body; the Knowledge Fabric wording is also
ratified in [ADR-0115, Determination 2](../chorais/docs/adr/ADR-0115-knowledge-ontology-stewardship-foundations.md#L208).
**Kind:** Implicit contribution.

**Relevant excerpt:**

> Knowledge Fabric is the combination of:
>
> ```text
> Assertions
>
> Relationships
> ```
>
> distributed and organised within Lattice.

**Why it may contribute:** The passage gives existing language for the
organisation of Assertions and Relationships. It is relevant to structural
meaning without equating Knowledge Fabric with Topology.

### E03. Relationships connect more than one abstraction level

**Source:** [knowledge-ontology.md, section 10](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L464).

**Standing:** Discovery Draft body; participation is subsequently ratified
by ADR-0118, examined in E11.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> Relationships connect knowledge structures.
>
> Relationships are distinct from Assertions.
>
> Relationships may connect:
>
> ```text
> Assertion ↔ Assertion
>
> Assertion ↔ Engram
>
> Engram ↔ Engram
> ```

**Why it may contribute:** This supplies explicit connection forms involving
both atomic Knowledge and Understanding artefacts. It cautions against
reducing relevant structure to Assertion-to-Assertion links.

### E04. Evidence can be Knowledge supporting other Knowledge

**Source:** [knowledge-ontology.md, section 13](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L622).

**Standing:** Discovery Draft body; ratified Evidence boundaries are
examined in E10.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> Evidence is itself a form of Knowledge.
>
> Evidence may support other Assertions.

**Why it may contribute:** Evidential support already has a place among
identified Knowledge structures; the passage does not require invention of
a separate kind of topology node or link. E10 distinguishes an Evidence
field from a traversable Relationship.

### E05. A relationship fabric is traversable across artefact classes

**Source:** [synaptic-model.md, sections 14-15](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/synaptic-model.md#L702).

**Standing:** Shared Understanding source material; current storage
invariants are examined in E26.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> The relationship fabric may itself be traversed.

> Relationship traversal is therefore not limited to atomic knowledge assertions.

**Why it may contribute:** The source describes navigable connectivity, not
merely a list of records. Its surrounding model includes Assertions,
Relationships and Engrams as first-class artefacts. This supports inspection
of connected structure without making every traversal result canonical
Knowledge.

### E06. Connections carry meaning, not merely adjacency

**Source:** [engram-model.md, F:5.8, Relationship Meaning](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/engram-model.md#L898).

**Standing:** F:5.8 is labelled Candidate Finding; compare ratified
Relationship semantics in E11-E12.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> A Relationship does not merely indicate that two things are connected.
>
> A Relationship describes:
>
> ```text
> Why
>
> and
>
> How
> ```
>
> two knowledge structures are connected.

**Why it may contribute:** Any investigation of connection structure needs
to retain the source's distinction between meaningful Relationships and
simple linkage. This is not authority to invent a topology-specific
relationship vocabulary.

### E07. Connection structure can change independently of Assertions

**Source:** [knowledge-ontology.md, section 11, Relationship Scope](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L578).

**Standing:** Discovery Draft body; lifecycle independence is ratified in
ADR-0118 Determination 3.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> Relationships exist independently from Assertions.
>
> An Assertion may remain unchanged while its Relationships evolve.

**Why it may contribute:** The source already distinguishes changes in
connections from changes in underlying statements. A report on structure
over time must not assume that every relationship change changes an
Assertion.

### E08. Perspective-dependent relationship structures share an Assertion

**Source:** [knowledge-foundations.md, F:2.8](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-foundations.md#L345).

**Standing:** Shared Understanding, provisionally complete foundations;
compare the more precise ratified Perspective Context boundary in E14.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> Relationships are perspective-dependent.
>
> Assertions are not.

> The shared assertion remains unchanged.
>
> Relationship structures vary.

**Why it may contribute:** The examples describe Governance, Engineering
and Risk interpretations of the same Assertion. This is existing evidence
for perspective-sensitive structure, but it does not settle whether
different interpretations constitute different Topologies or different
views of one Topology.

### E09. Divergent understandings coexist over the same Assertions

**Source:** [knowledge-ontology.md, F:1.9](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L797).

**Standing:** Discovery Draft body; core divergence and conflict distinctions
are retained by later ratified models and Addendum C.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> As a result, multiple Engrams may coexist over the same assertions while reaching different conclusions, priorities or interpretations.

> Engram Conflict
> ≠
> Assertion Conflict

**Why it may contribute:** Coexistence, overlap and divergence are already
described within the fabric. They may contribute to interpreting connected
Understanding structures, while preventing conflict between understandings
from being misreported as conflicting source Assertions.

## B. Ratified semantic and object-model evidence

### E10. Canonical Assertions, interpretations and evidence have distinct roles

**Source:** [ADR-0116, Determinations 2 and 5](../chorais/docs/adr/ADR-0116-knowledge-assertion-model.md#L169).

**Standing:** Ratified.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> **Assertions exist once. Perspectives do not duplicate Assertions.**

> **Evidence is itself Knowledge** (F:1 §13).

> Where evidential support is modelled as traversable fabric structure between
> Assertions, that structure is a Relationship and falls to CAND-0119.

**Why it may contribute:** These passages constrain how Assertions,
interpretations and evidential connections can be represented without
duplicating canonical Knowledge. The Evidence field is not automatically
identical to traversable relationship structure. Candidate numbers in the
ratified body are historical working labels, not a reason to downgrade the
ADR's standing.

### E11. Relationships are independently addressable, polymorphic artefacts

**Source:** [ADR-0118, Determinations 1-2](../chorais/docs/adr/ADR-0118-relationship-model.md#L251).

**Standing:** Ratified.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> An independent, first-class Knowledge Fabric artefact
> that represents meaning between two or more
> Knowledge Structures.

> Participants are **referenced, never embedded**.

**Why it may contribute:** The ratified object semantics identify a
connection as an artefact in its own right, not an embedded property.
Determination 2 ratifies Assertion/Assertion, Assertion/Engram and
Engram/Engram participation, and additionally permits Relationships
themselves as participants. Relevant structure therefore cannot safely be
assumed to be only a flat graph of binary Assertion edges.

### E12. Relationship Confidence and Strength are different dimensions

**Source:** [ADR-0118, Determinations 4-5](../chorais/docs/adr/ADR-0118-relationship-model.md#L337).

**Standing:** Ratified.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> **Relationship Strength** represents the importance, weight or significance of
> the connection within the fabric (Addendum B Strength; F:3 §7).

> *Confidence* is epistemic — how strongly the connection is believed.

> *Strength* is structural — how load-bearing the connection is in
> traversal, correlation and knowledge organisation.

**Why it may contribute:** The source expressly describes a structural
dimension of connections while keeping it separate from belief. This is
strong implicit evidence relevant to structure, but not a rule that Topology
must include a particular metric or weighting algorithm.

### E13. Assertion confidence is not acceptance position

**Source:** [ADR-0117, Determination 7](../chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L429).

**Standing:** Ratified.
**Kind:** Boundary evidence.

**Relevant excerpt:**

> **Canonical Confidence is the Assertion's own confidence in its statement.**
> It records **strength of belief** in the statement as made.

> **Both may influence one
> another; neither determines the other.**

**Why it may contribute:** The second excerpt concerns Canonical Confidence
and Fact Status. Any structure showing confidence must preserve this
distinction, along with the separate Relationship, Perspective,
Understanding and Governance confidence classes listed by the source.
Brightness or prominence in a diagram cannot establish truth or acceptance.

### E14. Lenses configure interpretation without modifying Knowledge state

**Source:** [ADR-0121, Determinations 3-5](../chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L288).

**Standing:** Ratified.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> **Thresholds select; they never modify.**

> **Preference is not knowledge state.**

> Perspective Context on a relationship record
> is a reference to the influencing Perspective (ADR-0120 Determination 2).
> It records influence; it stores no preference state and carries no
> interpretive authority.

**Why it may contribute:** The source supports different selection,
weighting and filtering of existing relationship types without assigning
those preferences to canonical records. This constrains interpretation of
E08 and visual layers: a changed view is not, by itself, a change in Knowledge
or Relationship state.

### E15. Engrams reference shared source structures rather than replacing them

**Source:** [ADR-0122, Determination 2](../chorais/docs/adr/ADR-0122-engram-model.md#L322).

**Standing:** Ratified.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> An Engram references Assertions,
> Relationships and existing Engrams.
> It does not copy them in situ
> as authoritative content.

> One Assertion, Many Interpretations
> remains valid: multiple Engrams may
> reference the same assertion set
> while reaching different
> understandings.

**Why it may contribute:** This supplies a ratified model of shared sources
and distinct connected Understanding artefacts. It supports E09 without
allowing an Engram to become a second canonical store.

### E16. Perspective attribution is singular when present, but may be absent

**Source:** [ADR-0122, Determination 3](../chorais/docs/adr/ADR-0122-engram-model.md#L368).

**Standing:** Ratified.
**Kind:** Boundary evidence.

**Relevant excerpt:**

> An Engram that carries perspective
> attribution belongs to exactly one
> Perspective.

> An Engram may exist without a
> Perspective.

**Why it may contribute:** This qualifies the earlier Shared Understanding
"exactly one Perspective" wording and the terse formulation in ADR-0121.
A topology investigation cannot require perspective attribution for every
Engram or treat contributing Perspectives as co-ownership.

### E17. The Engram object model records independent version and lineage

**Source:** [ADR-0122, Determination 5](../chorais/docs/adr/ADR-0122-engram-model.md#L493).

**Standing:** Ratified responsibility-grade object model.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> Version                   the Engram's own version;
>                           Engrams evolve independently
>                           of source Knowledge

> Lineage                   evolution history:
>                           Derived From, Evolved From,
>                           Expanded From, Reconstructed From
>
> Generated At              creation timestamp

**Why it may contribute:** The existing object model can account for
historical relationships and independently evolving Understanding
artefacts. It contributes time and lineage evidence, but does not establish
that Topology itself is a stored snapshot, versioned object or event.

### E18. Later authority changes the Understanding-to-Engram sequence

**Source:** [ADR-0123, ACA-09 reconciliation, Authoritative position](../chorais/docs/adr/ADR-0123-understanding-model.md#L1631).

**Standing:** Controlled authority reconciliation appended to a ratified
ADR; cites ACA-09 D-2, ACA-07 D-5 and IA-05.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> **Authoritative position.** An Understanding Event does not guarantee
> production of an Engram. An Understanding Event produces:
>
> ```text
> Understanding Results
> Understanding Candidates
> Understanding Signals
> ```

> Understanding Event
>     ↓
> Results / Candidates / Signals
>     ↓
> Engram Construction
>     ↓
> Zero To Many Engrams

**Why it may contribute:** This is necessary when interpreting E01's
explicitly named Understanding Topology. The historical chain cannot imply
one guaranteed immediate Engram. The amendment records intermediate outputs
and subsequent construction; it does not state whether those outputs belong
to the protected Topology concept.

### E19. Observations, evolution and assessed Understanding are distinguished

**Source:** [knowledge-ontology.md, Addendum C, C-R2 through C-R4](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1158).

**Standing:** Controlled amendment under ACA-07 D-5, executed 2026-11-18;
the addendum explicitly prevails over conflicting body text.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> Knowledge Statements remain stable.
> Knowledge Characteristics may evolve.
>
> Evolution is observation-driven, candidate-producing
> and policy-gated.

> Stimulus owns what happened.
> Stimulus does not own why it matters.

> Dissonance represents divergence or conflict
> between understandings.

**Why it may contribute:** These existing boundaries distinguish observed
change, interpretation and assessed divergence. They are relevant to claims
about changing or observable structure, but do not define Topology as
Stimulus, Evolution or Dissonance, or make observations authority acts.

### E20. Impact analysis uses reachability and degrees of separation

**Source:** [IA-09, section 10](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-09-registry-federation-and-mesh-resolution-contract.md#L613).

**Standing:** Implementation Architecture Candidate in the source header;
the controlled ontology amendment incorporates degree-based impact
re-evaluation by reference in C-R6. That does not make every IA-09 sentence
an independent ratified definition.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> Impact propagation is measured through Degrees Of Separation.

> Directly connected artefacts.

> Artefacts reachable through N relationship traversals.

**Why it may contribute:** Degree 0 is the initiating artefact; Degree 1
includes Relationships, Engrams and Evolution Artefacts referencing it.
The passage supplies an existing operational use of connectivity and
reachability. It does not prescribe a Topology metric or a universal
traversal limit.

### E21. Collections provide views without altering underlying relationships

**Source:** [ADR-0125, Determination 1](../chorais/docs/adr/ADR-0125-collection-model.md#L277).

**Standing:** Ratified.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> The human navigation role is ratified (F8-D6, F:8.5): collections
> provide hierarchical, purpose-driven, governance-aware views over the
> Knowledge Fabric without altering underlying knowledge relationships.

**Why it may contribute:** Organisation and navigation are existing views
over the fabric, not replacements for its relationships. A Collection
hierarchy cannot silently be equated with the entire structure under
investigation.

### E22. A controlled amendment rejects Collection ownership of Knowledge

**Source:** [knowledge-foundations.md, Addendum C, C-R1](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-foundations.md#L645).

**Standing:** Controlled ACA-07 ownership correction; declares the
collection-model finding F8-D3 authoritative where conflict exists.
**Kind:** Boundary evidence.

**Relevant excerpt:**

> Collections do not own Knowledge.

> which organise and expose relationships between artefacts. Collections
> may contain references to Assertions, Relationships, Engrams and other
> Collections, but are not themselves the authoritative owner of those
> artefacts.

**Why it may contribute:** It prevents the historical foundations model
from turning organisation into ownership or containment. Relevant structure
is expressed through references without transferring artefact authority.

### E23. The canonical schema governs structure, not meaning

**Source:** [ADR-0140, Determination 1](../chorais/docs/adr/ADR-0140-canonical-lattice-object-schema.md#L316).

**Standing:** Ratified canonical object-schema architecture.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> It
> is authoritative over what a Lattice object must structurally carry and how
> objects reference one another; it is subordinate to every semantic ADR over
> what an object means.

**Why it may contribute:** The Object Model is an authoritative source for
object and reference structure, which may contribute to a topology
investigation. Its express subordination means object shapes cannot by
themselves define the protected concept or broaden its scope to every
contracted class.

### E24. Object connections use canonical identity and typed references

**Source:** [ADR-0140, Determination 4, IR-3 through IR-6](../chorais/docs/adr/ADR-0140-canonical-lattice-object-schema.md#L569).

**Standing:** Ratified.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> IR-3  references never embeddings: a contracted object
>       refers to another object by typed reference;
>       content is never embedded in place of a reference
>       (ADR-0118 Determination 2; ADR-0120 Determination 8;
>       ADR-0139 Determination 3)

> IR-6  canonical records always win: where a derived
>       object's references disagree with canonical record
>       state, the canonical record is authoritative and
>       the derived object is stale

**Why it may contribute:** These rules establish how connections between
objects can be represented and which state governs when derived structures
disagree. A displayed or cached arrangement cannot override canonical
records.

### E25. Incoming/outgoing indexes are not authoritative connection structure

**Source:** [ADR-0139, Determinations 1 and 3](../chorais/docs/adr/ADR-0139-relationship-storage-representation-and-aggregates.md#L332).

**Standing:** Ratified.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> **A Relationship Aggregate is derived material: an operational
> optimisation structure maintained over canonical relationship records,
> realised as a materialised view attached to a participant artefact — it is
> not knowledge, not governance, not an observation construct, and it can
> never create authoritative state.**

> the reference sets are operational
> indexes; their content at any moment
> carries no completeness guarantee

**Why it may contribute:** Determination 3 records distinct Incoming and
Outgoing Relationship References. That is concrete adjacency-related object
structure, but its derived and potentially incomplete status prevents
equating an aggregate with authoritative Topology or treating aggregate
absence as absence of relationships.

### E26. Relationship traversal does not depend on local participant content

**Source:** [ADR-0120, Determination 8](../chorais/docs/adr/ADR-0120-relationship-storage-representation.md#L471).

**Standing:** Ratified.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> Residency or
> local presence of a participant is an operational/hydration concern, not
> a structural validity condition — the fabric traverses relationships
> independently of participant content (F3-D7).

**Why it may contribute:** Logical connectivity is distinguished from
physical residency and hydration. This is relevant when interpreting a
structure spanning unavailable or remote participants; local storage layout
cannot be assumed to determine logical relationship validity.

## C. Distinguishing deployment topology

### E27. Deployment topology must not change Knowledge Fabric semantics

**Source:** [ADR-0142, Determination 2, R-7](../chorais/docs/adr/ADR-0142-distributed-fabric-foundations.md#L472).

**Standing:** Ratified; explicitly ratifies F:10.10/F:10.26 by citation.
**Kind:** Explicit usage and boundary evidence.

**Relevant excerpt:**

> R-7  Topology awareness as agnosticism — the fabric is
>      topology-agnostic (F:10.10). Peer-to-peer, hub-and-spoke,
>      federated, delegated, edge-and-core and hybrid deployments
>      are all supported as operational selections; topology
>      selection and change are operational concerns that must
>      never alter the semantic behaviour of the Knowledge Fabric
>      (F:10.10, F:10.26, ratified by citation).

**Why it may contribute:** This is authoritative use of topology in an
explicitly operational/deployment sense. It is important boundary evidence,
not proof that deployment topology and the protected Topology concept have
the same meaning. The antecedent
[distributed-fabric-model.md, section 8](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/distributed-fabric-model.md#L1394)
likewise says topology selection must not alter Knowledge, Discovery,
Understanding or Governance semantics.

### E28. Topology does not grant exchange access

**Source:** [knowledge-exchange-model.md, F:11.1-F:11.2](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-exchange-model.md#L270).

**Standing:** Shared Understanding exchange source material.
**Kind:** Explicit usage and boundary evidence.

**Relevant excerpt:**

> Lattice boundaries, mesh boundaries and governance boundaries are independent concerns.

> Knowledge Exchange is controlled by governance.
>
> Topology alone never grants access.

**Why it may contribute:** Arrangement or connectivity is not access
authority. This prevents physical or organisational adjacency from being
treated as permission, trust or governance alignment.

## D. Design Concerns and semantic documentation material

### E29. Visualisation maps Assertions to nodes and Relationships to connections

**Source:** [lattice-theme.md, Knowledge Visualisation](./design-concerns/lattice-theme.md#L377).

**Standing:** Marked Canonical; authoritative visual specification within
its stated documentation/website scope.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> The website should visualise understanding.

> Represented as:
>
> ```text
> Nodes
> ```

> Represented as:
>
> ```text
> Connections
> ```
>
> between assertions.

**Why it may contribute:** The first representation belongs to Assertions,
the second to Relationships. This is explicit visual correspondence for
connected structure. It is not a complete object-model definition: E03/E11
also permit Engram-level and other participation.

### E30. Confidence, Perspective and Tension have visual structural treatments

**Source:** [lattice-theme.md, Confidence through Tension](./design-concerns/lattice-theme.md#L406).

**Standing:** Canonical visual specification, not definition authority.
**Kind:** Explicit usage and implicit contribution.

**Relevant excerpt:**

> Brightness
>
> Weight
>
> Prominence

> View Layers
>
> Filters
>
> Lenses

> Visible Strain
>
> Competing Connections
>
> Topology Distortion

**Why it may contribute:** These lists respectively describe Confidence,
Perspectives and Tension visualisation. They show that topology-related
imagery is richer than bare node placement. They do not establish that
Confidence, a Lens configuration or Tension is itself a structural object,
or supply a definition of Topology Distortion.

### E31. Connected understanding is grouped visually, not merely placed in menus

**Source:** [lattice-theme.md, Cognitive Clusters](./design-concerns/lattice-theme.md#L448).

**Standing:** Canonical visual specification.
**Kind:** Implicit contribution.

**Relevant excerpt:**

> Groups of highly-related understanding should form:
>
> ```text
> Knowledge Clusters
> ```
>
> rather than:
>
> ```text
> Menu Sections
> ```
>
> whenever practical.

**Why it may contribute:** The grouping criterion is relatedness of
Understanding, not a file tree or arbitrary menu partition. This contributes
visual organisation evidence but neither defines Cluster nor mandates a
clustering algorithm.

### E32. Pattern material uses topology for a visual shape

**Source:** [semantic-docs-generation.md, A.4 Pattern Template](./design-concerns/semantic-docs-generation.md#L699).

**Standing:** Semantic documentation generation specification/template.
**Kind:** Explicit usage.

**Relevant excerpt:**

> ## Topology
>
> Visual shape description.

> ## Diagram
>
> Topology visualisation.

**Why it may contribute:** In a pattern template, topology is associated with
shape and a diagram. The same specification says
[Patterns describe recurring structures](./design-concerns/semantic-docs-generation.md#L423).
This is evidence of the term's documentation usage, not enough to equate
pattern shape with the protected concept or to invent any named pattern's
missing topology.

### E33. The documentation graph has named topology requirements

**Source:** [content-graph-updates-spec.md, section 8](./design-concerns/content-graph-updates-spec.md#L384).

**Standing:** Canonical documentation-evolution specification.
**Kind:** Explicit usage.

**Relevant excerpt:**

> # 8. Knowledge Topology Requirements
>
> The graph should naturally form:

> Concepts connecting clusters.

> High-connectivity nodes.

**Why it may contribute:** The latter two excerpts are the source's
descriptions of Bridges and Hubs; the section also lists Clusters. This
supplies structural language for the **documentation graph**. Its degree
and connectivity requirements are documentation rules, not established
requirements for all Lattice Knowledge objects.

### E34. A website is a projection of connected documentation content

**Source:** [content-graph-updates-spec.md, sections 1-2](./design-concerns/content-graph-updates-spec.md#L11).

**Standing:** Canonical documentation-evolution specification.
**Kind:** Implicit contribution and boundary evidence.

**Relevant excerpt:**

> Lattice documentation is not a hierarchy of pages.

> The website is a projection of this graph.

> No content exists in isolation.

**Why it may contribute:** The source distinguishes the graph from its
website projection, and connects understanding through document
relationships. The
[layout specification](./design-concerns/repository-layout-spec.md#L69)
also uses "Living knowledge topology" rather than folders, documents or
pages. These are related documentation metaphors and requirements, not
independent proof of Knowledge Fabric semantics.

### E35. Topology is protected and cannot be redefined by generation

**Source:** [documentation-invariants.md, section 16](./design-concerns/documentation-invariants.md#L345).

**Standing:** Marked Canonical, Highest priority documentation invariants.
**Kind:** Explicit usage and boundary evidence.

**Relevant excerpt:**

> The generator may extend concepts.

> without updating the lexicon.

**Why it may contribute:** Between these excerpts, the source says the
generator may not redefine a list including Topology, Assertion, Evidence,
Confidence, Perspective, Lens, Engram, Relationship, Tension and
Understanding. This establishes protected status, not a supplied definition.
It is a reason to preserve the evidence and leave semantic completeness
unresolved.

## E. Subordinate material and provenance cautions

### S01. Generated contracts corroborate structure but are not new authority

**Source:** [FA-RELATIONSHIP.md, Field contracts and Invariants](./docs/contracts/generated/FA-RELATIONSHIP.md#L20).

**Standing:** Generated contract documentation; explicitly derived from
ADR-0118 and Canonical Contract Register revision 14.

**Relevant excerpt:**

> **INV-1** — References never embed — Participants, Evidence, Perspective Context, Derived From and Contradictions carry RecordReference mappings only (ADR-0118 D-2; IR-3).

**Why it may contribute:** The generated surface corroborates named
reference-bearing fields. It cannot redefine participation or decide which
fields belong to Topology. In particular, its Participants targets enumerate
FA-ASSERTION and FA-ENGRAM, while E11's ratified ADR additionally permits
Relationships as participants. This narrower generated target list must not
silently narrow the semantic evidence; no reconciliation is performed here.

### S02. Existing interview wording has unresolved canonical authority

**Source:** [topology-candidate.md, Captured owner material](./design-concerns/candidates/candidate-concepts/topology-candidate.md#L13).

**Standing:** Candidate interview material, explicitly not canonical.

**Relevant excerpt:**

> This is verbatim owner-supplied candidate material, not a generator-proposed
> definition. Its documentary provenance, authority and protection review
> remain outstanding.

**Why it may contribute:** There is already candidate wording in the working
tree, but the source does not establish that it was previously recorded in
the authoritative design corpus. It is not used as the definition, as an
authority upgrade, or as a checklist that the older sources must be made to
support. The investigation independently records older passages.

### S03. Previous discovery's missing-definition finding has narrower scope

**Source:** [discovery-readiness-report.md, Lexicon Readiness](./design-concerns/generated/discovery-readiness-report.md#L29).

**Standing:** Generated discovery assessment, not semantic authority.

**Relevant excerpt:**

> Dedicated
> lexicon entries, project diagrams and complete paired human/organisation
> examples remain Missing.

**Why it may contribute:** The existing assessment lists Topology among
missing definitions. That is evidence of an unresolved documentation gap,
not proof that no implicit meaning exists in the architecture. E01 and the
ratified passages demonstrate why a missing standalone entry cannot end the
investigation.

## Evidence status, without a definition

| Question | Evidence status |
|---|---|
| Does the older conceptual corpus explicitly use topology language? | **Found:** E01's Understanding Topology heading and relationship model. |
| Do multiple ratified sources contain potentially contributing structural semantics? | **Found:** canonical Assertions, meaningful independent Relationships, structural Strength, interpretive preferences, referential Engrams, Collection views and typed object references. Each remains within its owning source's scope. |
| Do documentation and visual specifications also use the term? | **Found:** E30, E32-E35, with documentation/visual authority boundaries. |
| Is every topology occurrence referring to the same protected concept? | **Not established:** E27-E28 use operational, deployment or exchange contexts; E32-E34 concern pattern/documentation structure. |
| Was an authoritative standalone Topology definition located? | **Not found in the inspected passages.** Existing generated discovery records likewise report a missing dedicated lexicon entry; candidate interview wording is not canonical authority. |
| Is a complete implicit definition already established across those sources? | **Unresolved.** Distributed contributing evidence is present, but the inspected sources do not explicitly establish that their combined scope is the protected concept's complete meaning. |

### Unresolved boundaries exposed by the passages

1. E01 names a process/relationship chain "Understanding Topology"; it does
   not establish whether that is the complete protected concept or one
   contextual usage.
2. E08 and E14 do not settle whether perspective differences denote different
   Topologies or different interpretations/selections of shared structures.
3. E12-E13 describe confidence and structural strength; they do not settle
   which state dimensions, if any, a canonical Topology account includes.
4. E17 supplies timestamps and lineage, but does not grant Topology
   first-class artefact, snapshot or version identity.
5. E18-E20 record Results, Candidates, Signals, observations and impact
   propagation. They do not establish their inclusion in, or exclusion from,
   Topology.
6. E23's schema inventory cannot determine Topology's scope: contract
   admission and object shape are expressly subordinate to semantic meaning.
7. E27's deployment neutrality and E32-E34's documentation graph must remain
   distinct from the protected concept unless an authoritative source
   establishes the connection.

### Historical wording that must remain qualified

- The immediate Understanding-to-Engram chain in E01 is qualified by E18 and
  [ontology Addendum C, C-R1](../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1129):
  Results/Candidates/Signals precede separate Engram Construction.
- Earlier exactly-one-Perspective wording must preserve E16's valid
  unattributed Engrams.
- Historical Collection ownership language is corrected by E22.
- Visual Assertion-node imagery does not supersede E11's broader
  participation model.
- Derived contract or aggregate representations cannot settle semantic
  boundaries; E23-E26 and S01 explicitly constrain that inference.

The evidence is retained for source/authority review. No lexicon, design
source, candidate wording, readiness rating, content graph or website was
modified by this investigation.
