# Tension evidence report

Research only, 2026-11-30. Execution gate **CLOSED**.
No definition, relationship or interview answer is supplied.
The [complete question set](../tension-question-set.md) precedes this
supporting report in the review package.

## Method and source boundaries

All thirteen questions were researched across ADRs, Shared Understanding,
Ontology Material, Object Models, Design Concerns, Generated Documentation,
Historical Programme Material and Existing Candidate Concepts. Searches were
batched by overlapping terms rather than repeated identically for each
question. The [coverage matrix](../question-research-packs/tension-question-research.md#eight-corpus-coverage)
records each question's evidence in all eight categories.

Literal case-insensitive `tension` searches were followed by searches and
direct reads concerning conflict, contradiction, dissonance, divergence,
authority, ownership, approval, definitions, examples, audiences and
diagrams. ECOS-F history was searched recursively, including non-Markdown
JSON/YAML/text and diagram formats. No literal Tension hit was found in the
searched non-Markdown ECOS-F history. Diagram-format file discovery found
no SVG/Mermaid/PlantUML/drawio files in Lattice or the ECOS-F history root;
embedded textual diagrams do exist and were inspected.

ADRs outside ECOS-F with ordinary-language "tension" hits were not adopted
as Lattice semantic authority. Optional standalone audit/debt Markdown files
were not located in Lattice by filename search.

Source revisions and working-tree limitations are recorded in the
[interview pack](../tension-interview-pack.md#provenance-and-evidence-handling).
No tests or runtime certification were run: this is source research only.

### Classification and confidence

- **Confirmed:** the quoted proposition is directly recorded, within its
  stated source scope. A confirmed visual rule is not a semantic definition.
- **Candidate:** existing material may contribute to review, but its
  application to protected Tension or approval remains unestablished.
- **Unresolved:** required evidence was not established in the inspected
  material. This is not a global assertion of non-existence.
- **Unsupported:** a specific promotion/equivalence/authority reading lacks
  support or would overstep the cited source.

Confidence is research confidence, not a Lattice epistemic field. High means
the passage and scope are clear; Unknown means the proposed Tension meaning,
relationship or approval has no justified confidence. Source authority is
reported separately. No percentages or inferred source-owner confidence.

## Source passage catalogue

### E01. Tension is explicitly protected

**Source:** [DOCUMENTATION-INVARIANTS-01, section 16](../../../documentation-invariants.md#L345).

Authority: Canonical, Highest priority documentation invariants.
Classification: **Confirmed** protection; **Unresolved** semantic wording.
Confidence: High for protection; Unknown for missing meaning.
Questions: TEN-01, TEN-02, TEN-03, TEN-04, TEN-09, TEN-13.

> The generator may extend concepts.
>
> It may not redefine:

The intervening list includes Tension, Topology, Assertion, Evidence,
Confidence, Perspective, Lens, Engram, Relationship and Understanding.

> without updating the lexicon.

This is protection, not an assignment of a Tension steward, a definition or
approval workflow.

### E02. Explicit Tension visual treatment

**Source:** [LATTICE-THEME-01, Tension](../../../lattice-theme.md#L428).

Authority: Canonical visual specification, within documentation/website
scope. Classification: **Confirmed** presentation rule; **Unresolved**
canonical semantic meaning and illustration-specific approval.
Confidence: High for scoped rule.
Questions: TEN-01, TEN-04, TEN-05, TEN-06, TEN-08, TEN-09, TEN-13.

> ## Tension
>
> Represented through:
>
> ```text
> Visible Strain
>
> Competing Connections
>
> Topology Distortion
> ```
>
> not:
>
> ```text
> Error Indicators
> ```

The heading and "represented through" wording support representation, not
identity with strain, connections, topology distortion or errors.

### E03. Tension Amber has listed visual associations

**Source:** [LATTICE-THEME-01, Tension Amber](../../../lattice-theme.md#L292).

Authority: Canonical visual specification.
Classification: **Confirmed** colour associations; **Unresolved** semantic
equivalence between Tension and any associated concept.
Confidence: High for the recorded list.
Questions: TEN-01, TEN-05, TEN-06, TEN-08, TEN-09.

> Represents:
>
> ```text
> Conflict
>
> Contradiction
>
> Competing Views
>
> Unresolved Understanding
> ```

The subject is the colour Tension Amber. The list cannot silently become
four protected-concept semantic edges or a universal definition.

### E04. Cognitive Tension appears in a design narrative

**Source:** [LATTICE-THEME-01, Design Narrative](../../../lattice-theme.md#L110).

Authority: Canonical visual/design narrative.
Classification: **Confirmed** documentary sequence; **Unresolved** causation
or guaranteed product behaviour.
Confidence: High for the sequence's presence.
Questions: TEN-01, TEN-06, TEN-07, TEN-09.

> Many Assertions
>         ↓
>
> Connected Relationships
>         ↓
>
> Emerging Understanding
>         ↓
>
> Cognitive Tension
>         ↓
>
> Evolving Knowledge

The introduction says what the website should communicate. It does not
ratify a Tension process, state transition or automatic evolution trigger.

### E05. A Tension Indicator is specified, not demonstrated as implemented

**Source:** [repository-layout-spec.md, Tension Indicator](../../../repository-layout-spec.md#L624).

Authority: Documentation/layout specification.
Classification: **Confirmed** intended presentation; **Unresolved** semantic
scale, thresholds, implementation and observed use.
Confidence: High for the instruction.
Questions: TEN-05, TEN-06, TEN-07, TEN-08, TEN-09, TEN-13.

> ## Tension Indicator
>
> Shows:
>
> ```text
> Agreement
>
> Weak Conflict
>
> Strong Conflict
> ```
>
> without treating conflict as error.

No Tension metric or closed semantic enumeration is established.

### E06. "The tension" occurs in a story template

**Source:** [LATTICE-WEB-GEN-01, A.5 Story Template](../../../semantic-docs-generation.md#L759).

Authority: Semantic documentation template.
Classification: **Confirmed** narrative usage; **Unresolved** equivalence
with the protected concept.
Confidence: High for the template text.
Questions: TEN-01, TEN-05, TEN-08, TEN-10, TEN-11.

> ## Conflict
>
> The tension.

This labels the role of conflict in a story. A template phrase does not
ratify Tension = Conflict across the Knowledge Fabric.

### E07. Shared Understanding includes a concrete divergence example

**Source:** [knowledge-ontology.md, F:1.9](../../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L797).

Authority: Discovery Draft body; related divergence distinctions are later
ratified and reconciled, see E08/E11.
Classification: **Confirmed** recorded example and distinction;
**Candidate** relevance as a Tension example.
Confidence: High for the passage; Unknown for approved Tension application.
Questions: TEN-01, TEN-04, TEN-05, TEN-06, TEN-07, TEN-08, TEN-10, TEN-11.

> As a result, multiple Engrams may coexist over the same assertions while reaching different conclusions, priorities or interpretations.

> Divergence is therefore considered a natural and expected characteristic of a knowledge system rather than an error condition.

The source example contrasts a Governance Engram and an Engineering Engram
over Project Atlas's dependency upon ADR-0114. Governance sees compliance
and reduced risk; Engineering sees constraints and delivery complexity.
It is a recorded architectural illustration, not an observed organisational
deployment, and the passage does not call it protected Tension.

### E08. Controlled ontology amendment names Dissonance and its owner

**Source:** [knowledge-ontology.md, Addendum C, C-R4](../../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1194).

Authority: Controlled amendment under ACA-07 D-5/D-2, prevails over
conflicting historical body text.
Classification: **Confirmed** Dissonance semantics/ownership;
**Unsupported** transfer of that ownership or definition to Tension.
Confidence: High.
Questions: TEN-01, TEN-02, TEN-03, TEN-04, TEN-05, TEN-06, TEN-08.

> Dissonance represents divergence or conflict
> between understandings.
>
> Engram Lifecycle & Maturity (IA-08) owns
> Maturity and Dissonance.
> Knowledge Evolution (IA-07) provides
> Evidence, Signals and Inputs only.

The naming reconciliation equates historical Cognitive Dissonance with
Dissonance. It does not mention a rename to Tension.

### E09. Interpretation conflict has an existing ratified model

**Source:** [ADR-0121, Determination 6](../../../../../chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L387).

Authority: Ratified.
Classification: **Confirmed** interpretation-conflict boundary;
**Unresolved** Tension relationship.
Confidence: High for the boundary.
Questions: TEN-01, TEN-04, TEN-05, TEN-06, TEN-08.

> Conflict is an **interpretation event**, not a knowledge event (F:4.10).
> Resolution routes by conflict class.

> Interpretation conflict is
> distinct from Relationship Contradiction (ADR-0118 — relationship state,
> Synaptic-owned) and from Assertion Challenge

The five conflict classes and resolution modes are recorded in the ADR.
The record does not define Tension or assign Tension conflict-execution
semantics.

### E10. Contradiction is distinct from uncertainty

**Source:** [ADR-0118, Determination 6](../../../../../chorais/docs/adr/ADR-0118-relationship-model.md#L386).

Authority: Ratified.
Classification: **Confirmed** neighbouring distinction; **Unresolved**
Tension equivalence or participation.
Confidence: High.
Questions: TEN-04, TEN-05, TEN-06, TEN-08, TEN-10.

> **Contradiction differs from uncertainty** (F:3 §11):

> **Contradiction is evidence for review, never direct demotion**

**Additional source:** [synaptic-model.md, section 11](../../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/synaptic-model.md#L528).

The source contrasts "Photo may be Madrid" / "Photo may be Barcelona" with
incompatible accepted locations for the same photo. It is an existing
uncertainty/contradiction illustration, not a verified Tension example.

### E11. Engram conflict does not change canonical Assertions

**Source:** [ADR-0122, Determination 2](../../../../../chorais/docs/adr/ADR-0122-engram-model.md#L322).

Authority: Ratified, with later naming/assessed-dimension reconciliation.
Classification: **Confirmed** Engram boundary; **Unresolved** Tension edge.
Confidence: High.
Questions: TEN-04, TEN-05, TEN-06, TEN-08, TEN-11.

> Engram Conflict is not
> Assertion Conflict.

> Divergence between Engrams sharing source knowledge is a natural and
> expected characteristic of the fabric

**Additional source:** [ADR-0122 reconciliation annotations](../../../../../chorais/docs/adr/ADR-0122-engram-model.md#L1305).

Those annotations keep Maturity and Dissonance as assessed dimensions,
not lifecycle/validity states. They do not reconcile Tension with Dissonance.

### E12. An existing matrix is about Maturity and Dissonance

**Source:** [IA-08, sections 5.5-6](<../../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-08- engram-lifecycle-and-maturity-contract.md#L394>).

Authority: Source header Implementation Architecture Candidate; E08/E11
give the controlling ownership/assessed-dimension reconciliation.
Classification: **Confirmed** existing textual matrix; **Candidate** related
illustration, not an approved Tension diagram.
Confidence: High for existence and scope; Unknown for Tension approval.
Questions: TEN-04, TEN-08, TEN-09, TEN-13.

> Dissonance is independent from Maturity.

> High        Established       Established
>              Consensus          Conflict
>
> Low         Emerging          Emerging
>             Consensus         Conflict

The surrounding axes are Maturity and Dissonance. They cannot be relabelled
Tension without evidence. A highly mature Understanding may be contested.

### E13. The object schema is subordinate to semantic meaning

**Source:** [ADR-0140, Determination 1](../../../../../chorais/docs/adr/ADR-0140-canonical-lattice-object-schema.md#L316).

Authority: Ratified.
Classification: **Confirmed** contract/meaning boundary.
Confidence: High.
Questions: TEN-01, TEN-02, TEN-03, TEN-04, TEN-06, TEN-08, TEN-13.

> It
> is authoritative over what a Lattice object must structurally carry and how
> objects reference one another; it is subordinate to every semantic ADR over
> what an object means.

Object fields cannot be used to mint a Tension concept, edge or steward.

### E14. Dissonance record-class grants are explicitly bounded

**Source:** [ADR-0140, ACA-09 D-6 enhancement](../../../../../chorais/docs/adr/ADR-0140-canonical-lattice-object-schema.md#L1431).

Authority: Controlled enhancement citing canonical record-status grants.
Classification: **Confirmed** Dissonance grant; **Unsupported** applying
the grant to a Tension record class.
Confidence: High.
Questions: TEN-02, TEN-03, TEN-04, TEN-06.

> D-5  Dissonance Evidence, Dissonance Candidate —
>      ownership remaining IA-08 (Engram Lifecycle &
>      Maturity) as determined by ACA-07 D-2

No Tension class or Tension ownership is stated by this grant.

### E15. Generated Dissonance documentation corroborates different semantics

**Source:** [FF-DISSONANCE-EVIDENCE, invariants](../../../../docs/contracts/generated/FF-DISSONANCE-EVIDENCE.md#L36).

Authority: Generated from Canonical Contract Register revision 14,
subordinate to owning records.
Classification: **Confirmed** generated documentation content;
**Unsupported** treating it as Tension definition authority.
Confidence: High.
Questions: TEN-01, TEN-02, TEN-04, TEN-06, TEN-08, TEN-11, TEN-13.

> **INV-4** — No direct governance mutation — dissonance evidence and dissonance transitions never directly modify governance status without separate governance processes (IA-08.13; IA-08-AC16).

The Subject targets FA-ENGRAM and the contract carries Observed Conflict.
These are Dissonance Evidence fields, not demonstrated Tension fields.
No fresh implementation or runtime certification is claimed.

### E16. Generated Tension discovery is explicitly incomplete

**Source:** [discovered-concepts.json, Tension record](../../../generated/discovered-concepts.json#L473).

Authority: Generated discovery inventory.
Classification: **Confirmed** recorded discovery state; **Candidate**
Conflict/Understanding associations; **Unresolved** meaning.
Confidence: High for the record; Unknown for candidate relationships.
Questions: TEN-01 through TEN-13.

> "definition": null,
> "boundary": "Protected lexicon term; theme depicts contradiction, competing views and unresolved understanding. This visual association is not a canonical definition.",

The record lists Conflict and Understanding as related and explicitly states
that these are not confirmed semantic edges. It reports missing canonical
definition, lexicon entry, diagram and paired examples.

### E17. Readiness findings remain evidence gaps, not permission to invent

**Source:** [discovery-readiness-report.md, Lexicon and Story Readiness](../../../generated/discovery-readiness-report.md#L29).

Authority: Generated assessment, not an authority act.
Classification: **Confirmed** recorded gaps; **Unresolved** their closure.
Confidence: High for the recorded assessment.
Questions: TEN-01 through TEN-13.

> The amended theme is visual guidance, not
> definition authority.

The report records seven project story titles and no complete project
narratives. It separately records:

> A complete Two Architects Disagree narrative is Found in shared examples.
> It is a format demonstration; project adoption and authority are Unresolved.
> It is not counted as a completed Lattice story.

No existing rating is changed by this preparation.

### E18. Existing Tension questions contain no answers

**Source:** [tension-interview.json](../../candidate-concepts/tension-interview.json#L1).

Authority: Candidate planning pack.
Classification: **Confirmed** thirteen unresolved question records;
**Unresolved** source-owner evidence.
Confidence: High for planning state.
Questions: TEN-01 through TEN-13.

The JSON has thirteen question records, each with status Unresolved and
answer null. Those nulls
are pre-existing planning placeholders, not captured answers.
This preparation neither fills them nor infers owner confidence.

### E19. Shared story explicitly names Tension, but is a format example

**Source:** [Story Example: Two Architects Disagree](../../../../../chorais/.agents/skills/docs-shared/examples/story-example.md#L1).

Authority: Shared example with its own canonical-format metadata; explicitly
demonstrates expected story structure, not adopted Lattice project semantics.
Classification: **Confirmed** illustrative narrative; **Candidate** use
for Tension review; **Unresolved** project adoption and approval.
Confidence: High for existence; Unknown for approved Tension demonstration.
Questions: TEN-01, TEN-07, TEN-08, TEN-10, TEN-11, TEN-12.

> Both assertions appear valid.
>
> Evidence exists for both positions.
>
> The team experiences:
>
> ```text
> Tension
> ```
>
> rather than immediate consensus.

The two architects discuss scalability and operational complexity. The
story later selects limited service decomposition. Those are illustrative
story events, not observed Lattice deployment outcomes. The human and team
setting does not establish either required project example as approved.

### E20. Historical ordinary-language tension can denote an accepted risk

**Source:** [knowledge-foundations.md, Addendum C, C-R8](../../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-foundations.md#L750).

Authority: Controlled ACA-07 reconciliation; historical risk wording.
Classification: **Confirmed** recorded design-risk context; **Unresolved**
whether it exemplifies protected Tension.
Confidence: High for context.
Questions: TEN-01, TEN-02, TEN-03, TEN-07, TEN-08, TEN-11.

> Recorded as accepted design context: IA-06 §9 (lossy, loss-tolerant
> Stimulus delivery) is in tension with the evidence-auditability
> principles of IA-07 §17.3 and IA-08 (finding IA-08.14). This tension is
> acknowledged as an accepted design risk pending any future
> evidence-chain doctrine.

The authority act concerns this architectural risk, not Tension's protected
meaning or ownership. No present-day risk disposition is inferred.

### E21. A historical authority act resolves a specific doctrinal boundary

**Source:** [ECOS-F ACA-10, Background](../../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/ECOS-F-ACA-10-resolution-failure-doctrine-ar-02-authority-determination.md#L54).

Authority: Transcribed Authority Determination, 2026-11-18.
Classification: **Confirmed** specific authority/source context;
**Unsupported** treating that act as Tension semantic authority.
Confidence: High.
Questions: TEN-02, TEN-03, TEN-04, TEN-07, TEN-08, TEN-11.

> ACA-08 identified a continuing tension between:

> ACA-08 concluded that this is not an architectural contradiction but a doctrinal boundary requiring an explicit Authority determination.

The intervening discussion concerns fail-closed Discovery/Visibility and
graceful Reference/Address Resolution degradation. This is not an observed
human example or a definition of every use of tension.

### E22. General audience questions exist, but no Tension mapping is supplied

**Source:** [LATTICE-WEB-GEN-01, Audience Model](../../../semantic-docs-generation.md#L304).

Authority: Documentation generation specification.
Classification: **Confirmed** general audience questions; **Unresolved**
Tension-specific needs and mappings.
Confidence: High for general intent; Unknown for the mapping.
Questions: TEN-07, TEN-10, TEN-11, TEN-12.

> Architect
>
> Questions:
>
> How do viewpoints differ?
>
> Where does conflict exist?

A related Team Lead question asks about shared understanding. Neither
explicitly assigns the protected Tension concept to those audiences or
records user research/adoption.

### E23. Concept-package completeness requirements do not supply content

**Source:** [LATTICE-WEB-GEN-01, Lexicon Generation Rules](../../../semantic-docs-generation.md#L152).

Authority: Documentation generation specification.
Classification: **Confirmed** requirements; **Unresolved** satisfaction for
Tension. Confidence: High.
Questions: TEN-01, TEN-06, TEN-07, TEN-08, TEN-10, TEN-11, TEN-13.

> Human Example

> Organisational Example

> Canonical Diagram
>
> Required.

The same rules require relationships and a "What It Is Not" boundary.
Minimum counts never justify inventing relationships, examples or diagrams.

### E24. Consistency reports use tension as a review-category word

**Source:** [part1-consistency-report.md, CR-03/CR-04](../../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/part1-consistency-report.md#L109).

Authority: Historical consistency analysis, not a protected-concept lexicon.
Classification: **Confirmed** ordinary review usage; **Unresolved**
application to protected Tension.
Confidence: High.
Questions: TEN-01, TEN-02, TEN-03, TEN-04, TEN-07, TEN-08, TEN-11.

> Category:   Inter-PSU Tension

> Category:   PSU ↔ ADR Tension

Specific review issues and historical recommendations must retain their
dates/scopes; they do not prove that protected Tension is an issue class.

### E25. Generated patterns, journeys and stories are not missing content

**Source:** [discovered-patterns.json](../../../generated/discovered-patterns.json#L7).

Authority: Generated discovery.
Classification: **Confirmed** inventory limitations; **Unresolved**
Tension-specific patterns, journeys and project story bodies.
Confidence: High.
Questions: TEN-07, TEN-10, TEN-11, TEN-12, TEN-13.

> "policy": "Named pattern examples are not definitions or capabilities. Recorded patterns below summarise repeated source structures; no new behaviour is introduced.",

Also inspected:
[journeys](../../../generated/discovered-journeys.json#L7) and
[stories](../../../generated/discovered-stories.json#L7).
Named inspiration journeys are not observed adoption; story titles are not
completed narratives. This report does not reconstruct their missing bodies.

### E26. A Dissonance fixture is not a Tension human example

**Source:** [ass-positive-dissonance.yaml](../../../../tests/fixtures/assessment/ass-positive-dissonance.yaml#L1).

Authority: Test corpus with declared expectations, not an observed interview
or product outcome. Classification: **Confirmed** fixture existence;
**Unsupported** treating it as an approved Tension example.
Confidence: High.
Questions: TEN-06, TEN-10, TEN-11, TEN-13.

> proposals: 1
> proposal_types:
>   - DISSONANCE-ASSESSMENT-PROPOSAL
> governance_proposals: 0

The fixture concerns a Dissonance assessment over a seeded Engram. Its
register-revision and declared-expectation scope are retained; it was not
executed or recertified during this investigation.

### E27. Existing candidates do not provide Tension interview testimony

**Source:** [unresolved-questions.md, unresolved dependencies](../../unresolved-questions.md#L69).

Authority: Candidate interview tracking.
Classification: **Confirmed** recorded absence of a Tension response in
that register; **Unresolved** all Tension interview questions.
Confidence: High for the inspected record.
Questions: TEN-01 through TEN-13.

> Tension has no interview response.

Topology testimony and reports are not Tension answers. The older aggregate
register is not rewritten or treated as fresh authority by this preparation.

## Findings and limits

Confirmed material establishes protection, representation requirements,
existing neighbouring semantics, contextual examples and source authority
boundaries. It does **not** close the semantic meaning, typed relationships,
source-owner approval, formal workflow or example/diagram adoption gaps.

No independently sourced protected-Tension semantic edge was established.
No standalone authoritative Tension lexicon entry, Tension-specific steward
assignment or approved canonical Tension diagram was located in the
inspected material. This is a bounded search finding, not proof of absence.
There is no invented definition and no inferred synonym for Tension here.
