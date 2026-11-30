# DOCS-DISCOVER-02 - Interview Discovery Refresh

Status: Completed discovery commission. Recommendations are non-authoritative.
Date: 2026-11-30.

No interviews were begun or commissioned by this refresh. No definitions,
semantic relationships, examples, diagrams, owners or governance structures
were created or approved.

## Deliverables

| Deliverable | Register/report |
|---|---|
| A - Updated interview candidate register | [Interview candidates](./interview-candidates.json) |
| B - Pattern register | [Discovered patterns](./discovered-patterns.json) |
| C - Audience register | [Discovered audiences](./discovered-audiences.json) |
| D - Journey register | [Discovered journeys](./discovered-journeys.json) |
| E - Story register | [Discovered stories](./discovered-stories.json) |
| F - Recommendations | [Discovery recommendations](#discovery-recommendations) |

Supporting material: [evidence register](./evidence-register.json),
[readiness assessment](./discovery-readiness-report.md),
[design-concerns summary](./design-concerns-summary.json),
[reference carry-forward](./discovered-reference-surfaces.json) and
[scope/provenance manifest](./discovery-manifest.json).

Use this versioned register for the refreshed queue. Historical baseline files
and interview source records remain unchanged; this run does not silently
rewrite their original observations.

## Programme state and discovery boundaries

- **TOP:** question capture complete. Remaining semantic, authority,
  relationship, example and diagram validation is not a missing interview
  round. See the [TOP session](../../candidates/interview-sessions/topology-session.md).
- **TEN:** closed with recorded unresolved outcomes. Level 2 remains the
  accepted working position, Level 3 is deferred and semantic outputs remain
  Draft. See [INTERVIEW-CLOSURE-TEN-01](../../candidates/interview-sessions/INTERVIEW-CLOSURE-TEN-01.md).
- **AUTH:** Open - Active Hold. AUTH-R001 remains Draft; this discovery run
  neither lifts the hold nor enters closure assessment. See
  [AUTH-HOLD-01](../../candidates/auth-01/interview-sessions/AUTH-HOLD-01.md).

The [historical unresolved register](../../candidates/unresolved-questions.md)
still says TEN was not interviewed. That scheduling statement is stale.
Similarly, the [original interview pack](../../candidates/interview-pack.md)
is a preparation snapshot, not the current lifecycle record. Neither is used
to justify repeat TOP/TEN interviews.

The project's invariant protects ten named concepts, including Topology and
Tension. Belief and Signal are **not added** to that list on the strength of
illustrative skill examples.

## Method and coverage

The five required design specifications and shared contracts/principles were
read before discovery. The refresh used the existing inventories, then traced
the requested concepts and domain material through:

| Source family | Evidence contribution |
|---|---|
| ADRs | Scoped belief/confidence, interpretation and registry resolution, Assertion identity, lifecycle records and governance representation |
| Shared Understanding / Knowledge Ontology | Controlled Understanding output reconciliation; superseded passages kept subordinate |
| Implementation architecture / object-contract material | IA-05 signal descriptions and generated Understanding, governance and evolution record fields |
| Design concerns | Required vocabulary, intended audiences/questions, pattern/story names, inspiration uses, visual and graph guidance |
| Generated documentation and implementation | Repeated technical structures, provider patterns and reference workflows; no promotion to semantic authority |
| Historical programme material | ECOS source lineage and external-pattern analysis; architectural adoption distinguished from human product adoption |
| Existing interviews/candidates | TOP capture, TEN closure, AUTH hold, Draft findings and old aggregate scheduling assumptions |
| Shared examples and tests | Format illustrations and synthetic/technical examples, explicitly separated from observed events |

The evidence register contains **62 exact excerpt anchors in 51 distinct
files**, with authority qualifications. IDs such as E11 refer to those
records, not new authorities. This is a complete inventory of material
identified in the declared discovery pass, **not** a line-by-line adjudication
of every historical file or a search of unavailable external user research.
"Not Found" is bounded to inspected sources; it is not proof of non-existence.

No dedicated lexicon entry directory was found in the inspected design/docs
paths. A required term, navigation slot or page template is not an existing
definition, actual need, journey or narrative.

## Inventory totals

| Material | Refreshed inventory |
|---|---|
| Theme | One project theme; visual guidance is not semantic authority |
| Concepts | Six requested candidates reassessed; original 38-record baseline retained |
| Patterns | 22 main records: 11 thin names, 10 source-backed structures, one reference convention |
| Additional pattern context | 12 historical external-pattern families, dependencies only |
| Audiences | Nine intended roles; four entry contexts separately recorded |
| Journeys | Six inspiration titles and five technical workflows; one shared format illustration separately recorded |
| Stories | Seven project design titles; nine non-story examples; two shared story/concept illustrations |
| References | 25 baseline surfaces carried forward; seven unestablished/deferred categories retained |

The candidate register has **72 records**, not 72 proposed interview
programmes: **22 Active Candidate, 25 Weak Candidate, 22 Dependency Only and
three Retire**. It includes portfolio dispositions, evidence dependencies and
historical context. Four domain-level assessments summarise these records
without duplicating them.

## D-01 / D-02 - Concept refresh and evidence density

No generic concept definition is supplied below. The quoted fragments are
existing source statements used to assess whether clarification is justified.

| Candidate | Source evidence and qualification | Disposition |
|---|---|---|
| **Cluster** | E01 requires the term; E02 says "Groups of highly-related understanding should form:"; E03 gives documentation cluster examples. These establish visual/grouping uses, not independent generic semantics. No attributable case found. | **Weak Candidate / Low. Obtain evidence first.** Do not merge unrelated deployment/persona clusters into it. |
| **Narrative** | E01 requires the term, E04 uses it in a graph bridge example, E05 names Competing Narratives. Neither a generic semantic account nor an attributable event narrative follows. | **Weak Candidate / Low. Obtain evidence first**, alongside story/pattern source gathering. |
| **Resolution** | E12: "Resolution routes by conflict class." E13 begins "Resolution = authority consultation producing a" in the distinct ratified registry model. Architectural modes and local consultation examples exist; a universal meaning does not follow. | **Active Candidate / High scoped density.** Source-led disambiguation is justified, not renegotiation of ratified models or TEN re-entry. |
| **Belief** | E11: "It records **strength of belief** in the statement as made." The subject is Canonical Confidence. ADR-0117 provides contrasting confidence/status illustrations, not a separate Belief object or generic definition. | **Active Candidate / Moderate.** Clarify the intended lexicon boundary while preserving Confidence/Assertion semantics. |
| **Signal** | E15: "Signals describe observations about understanding execution." E14/E16 control the older guaranteed-Engram wording. E17 says signals "drive review candidacy"; E18 is generated descriptive carriage. IA-05 names examples but keeps the catalogue open. | **Active Candidate / High scoped density.** Clarify recorded scopes and consumers; do not infer amplification, mutation or a stimulus delivery runtime. |
| **Consensus** | Required vocabulary and pattern name; shared illustrative context exists. No project-specific generic definition, demonstrated consensus mechanism or attributable case was found. Distributed-system consensus is not automatically this concept. | **Dependency Only / Low.** Merge evidence acquisition with the same-named pattern, not their meanings. |

Direct source passages:
[ADR-0117 D7](../../../../chorais/docs/adr/ADR-0117-fact-status-and-behaviour-profiles.md#L429),
[ADR-0121 D6](../../../../chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L387),
[ADR-0153 D1](../../../../chorais/docs/adr/ADR-0153-registry-resolution-model.md#L309),
[IA-05 signals](../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-05-understanding-and-evaluation-contract.md#L602).
The concept register separately records authoritative references, explanatory
references, examples, relationship evidence and unresolved concerns.

### Stale, merged and newly indexed material

- TOP and TEN are **Retire from the routine interview queue**, never retired
  concepts or erased evidence gaps.
- AUTH is **Dependency Only** for this refresh; it remains open and held.
  The earlier [evidence search](../../candidates/auth-01/authority-evidence-reports/AUTH-EVIDENCE-SEARCH-01.md)
  and ADR-0141 qualify old architectural deferrals but do not appoint people
  or populate estate policy bindings.
- Consensus concept/pattern source acquisition can share one effort.
  **No semantic identity or alias is established.**
- Emergence and Emergent Understanding remain separate names; no merger is
  justified by present evidence.
- The Persistence Provider Pattern, R-2 governance-act record pattern and
  common-contract metadata pattern are newly **indexed existing material**,
  not newly created concepts.
- Twelve external-pattern families in the historical
  [Concept Adoption Register](../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/ECOS-F-ACA-11-lattice-feasibility-external-concepts-future-capability-review.md#L193)
  are reference/context dependencies, not twelve new semantic programmes.
- No additional standalone concept interview is established by this pass.
  That is not a claim that the full corpus contains no other vocabulary.

## D-03 - Pattern inventory

### Thin named candidates - evidence first

Consensus; Polarisation; Confidence Collapse; Knowledge Drift; Competing
Narratives; Emergent Understanding; Emergence; Signal Amplification; Evidence
Cascading; Perspective Shift; Conflict.

Eleven records remain weak. Conflict has adjacent architectural and shared
illustrative material, but that does not supply a complete generic Pattern
account. Pattern names do not establish indicators, mechanisms, participating
semantic edges or real consumers.

### Source-backed structures - scoped clarification is feasible

| Existing record | Source basis / boundary |
|---|---|
| One Assertion, Many Interpretations | ADR-0116: shared Assertion identity; derived interpretations, not duplicates |
| References Never Embed | Persisted references and explicit unresolved-target handling; not a canonical Topology diagram |
| Contract to Persistence to Validated Retrieval | Documented contract/admission/readback chain; not semantic approval |
| Engines Propose, Governance Decides | Proposal/observation outputs and clerical recording of external acts; not appointment evidence |
| Trust at Use, Visibility at Access | Explicit consumer boundaries and trust disposal; not cached verdict propagation |
| Immutable Supersession and Preserved Lineage | Successor introduction and retained predecessor; not in-place update |
| Fail Closed and Explicit Degradation | Typed refusal/degradation and no silent registry fallback |
| Pinned Inputs and Deterministic Replay | Pins, digests and declared refusal cases; source tests were not run |
| Lattice Persistence Provider Pattern | Explicitly named common provider pattern with three documented backends; historical reports remain tranche-scoped |
| R-2 governance-act record pattern | ADR-0136 and generated act records: recording never exercises authority; earlier shorthand provenance remains a qualification |

The **common-contract metadata pattern** is an additional dependency-only
reference convention; combine its explanation with contract/admission work.

The pattern register supplies descriptions only where sources support them,
participating source terms, known examples, boundaries, technical consumers
and unresolved concerns. Actual human consumers and pattern demand remain
Unknown.

### Historical external-pattern context - not separate interviews

The register also indexes all twelve families in the inspected historical
table: statement-with-metadata; contextual knowledge spaces; relationship
typing; graph traversal; memory-system signals; partial event-sourcing-style
immutability; policy-as-data/RBAC; contract-first schema design; partial
computational argumentation; fail-closed safety doctrine; federation/trust
boundaries; registry/federation membership.

These are the historical review's architectural comparisons, not independent
semantic ratification, runtime deployment evidence or permission to create
relationships. Planning consolidation targets are recorded individually.
Provider recipes/test strata and open `FrequentUsage` example values are
accounted for without inventing additional knowledge patterns.

## D-04 - Audience inventory

Nine intended roles remain grounded discovery candidates:
**Individual, Researcher, Engineer, Architect, Team Lead, Executive,
Governance, AI Builder and Integrator**.

Their complete specification-authored questions are preserved in the
[audience register](./discovered-audiences.json). For example, "What evidence
exists?" is an intended Researcher question; it is **not** an observed question
from an identified user.

The four contexts **For Me, For My Team, For My Organisation and Develop**
remain separate. Baseline role-to-entry associations are not carried forward
as confirmed mappings. The Develop entry explicitly addresses Builders; that
does not identify actual users. Operator and governance role labels likewise
do not establish additional observed audiences.

Actual users, actual questions asked, demonstrated decision needs, outcomes,
audience-specific terminology and evidence of demand are **Missing/Unknown**
in the inspected material. Needs discovery is justified by design intent,
but execution first requires attributable representatives. It must not be
framed as validation of presumed demand.

## D-05 - Journey inventory

**Inspiration candidates:** Research Mapping; Architecture Reasoning; Risk
Understanding; Product Knowledge; Knowledge Archaeology; AI Memory.
Each has a documented title/goal, but initiation events, entry conditions,
actual audience, progression, expansion, maturity, observed outcome and
failure path remain unavailable. All six are weak, evidence-first candidates.

**Technical workflows:** Assertion persistence; provider conformance; scoped
discovery/query; proposal/determination; Understanding lifecycle.
Their source-backed sequences and technical refusal conditions are retained
as dependencies/reference evidence, **not human adoption stages**.

The shared Researcher Journey's Discovery/Adoption/Expansion/Outcome sequence
is a **format illustration**, not a history of Lattice use. Similarly,
historical concept adoption and technical convergence options concern
architecture/migration, not observed product adoption.

## D-06 - Story inventory

The seven project design titles are:

1. Confidence Is Not Truth.
2. The Strongly Supported Mistake.
3. Growing Confidence Over Time.
4. The Architect And The Operator.
5. The Executive And The Researcher.
6. The Same Facts Different Conclusions.
7. Two Architects Disagree.

The first six need attributable events before dedicated story execution.
The seventh already has a shared illustrative narrative reviewed in TEN:
retain it as a format dependency, but retire a routine repeat interview
against the same material. A materially new real case would be different
evidence, not automatically a reopening of TEN.

The story register separately records **nine non-story examples**:
Project Atlas support; seeded discovery; full-section query; maturity
assessment; clerical determination; trigger-event foundation; Understanding
replay/boundaries; corrupt/unresolved fabric overlays; immutable supersession.
It preserves their actual source content and declared outcomes without
inventing human actors or observed events.

The shared Two Architects narrative has actors, assertions, additional
evidence and a chosen Limited Service Decomposition resolution. It does not
establish observed project events, approved-example status or the
post-resolution state of active pulls. Shared Assertion vignettes are also
illustrations, not observed outcomes or replacement Assertion semantics.

**No attributable observed human, organisational or adoption/change
narrative was found in the inspected material.** Programme authority acts
remain documentary governance events; they are not silently converted into
user stories. Missing provenance is an explicit finding.

## D-07 - Dependencies and overlaps

The candidate register distinguishes scope prerequisites, evidence gaps,
subject availability, authority dependencies, lifecycle gates and overlaps.
They are not semantic relationships.

| Dependency | Effect |
|---|---|
| D-SCOPE | Future planning must state which source sense is being explored and preserve neighbouring protected meanings. |
| D-ATTR | Actual user/event claims require attribution; representatives/accounts must be identified before execution. |
| D-PATTERN | Complete pattern accounts require supported recognition, boundaries, indicators, participants, examples and consumers. |
| D-JOURNEY | Actual audience and event evidence precede adoption-stage/outcome claims; technical workflows are not substitutes. |
| D-STORY | Titles/fixtures do not establish real actors, events or outcomes. |
| D-AUTH | Review/approval ownership remains unresolved. It gates canonical approval/promotion, **not all evidence collection or non-authoritative interviewing**. |
| D-CONSENSUS | One evidence-gathering scope can cover both name uses without aliasing them. |
| D-TOP / D-TEN | No routine repeat interviews; retain existing follow-up and reopening gates. |
| D-HOLD | AUTH cannot be resumed merely because architecture represents authority or fixture roles exist. |
| D-REF | Technical source scope and historical certification limitations must survive reuse. |

Known overlaps are consolidation opportunities only: Consensus/pattern
Consensus; Narrative/Competing Narratives/story source acquisition;
Signal/Signal Amplification scope checks; Resolution's distinct recorded
senses; source-backed patterns/their technical workflows; audience evidence
and any later real journeys/stories. None establishes a new semantic edge or
an audience-to-workflow mapping.

## Discovery recommendations

The candidate register gives an individual action and rationale for every
record. In aggregate:

1. **Proceed to interview preparation, subject to a separate execution
   decision:** Signal, Resolution and Belief have enough scoped source
   evidence for useful clarification. Preserve ratified source meanings;
   do not seek universal synthesis or TEN closure changes.
2. **Proceed conditionally with audience needs discovery:** the nine intended
   roles justify investigation, but identify attributable representatives
   first. Use the existing design questions as hypotheses about information
   needs, not evidence that users asked them.
3. **Proceed selectively with source-backed pattern clarification:** ten
   structures have concrete material for recognition/boundary/consumer
   discussion. They do not require ten separate programmes, and interviews
   must not disguise AUTH appointment questions or repeat TEN/TOP.
4. **Obtain evidence first:** Cluster, Narrative, eleven thin pattern
   candidates, six inspiration journeys and six as-yet title-only story
   targets. Seek attributable uses/events, not invented examples to fill
   templates.
5. **Merge planning/evidence work:** Consensus with pattern Consensus;
   common-contract metadata with contract/admission explanation; five
   technical workflows with related pattern/needs work; twelve historical
   external-pattern families with their recorded context targets. These
   19 consolidations create no semantic aliases or confirmed user mappings.
6. **Retire stale routine targets:** TOP, TEN and the already reviewed shared
   Two Architects illustration. Preserve all unresolved outcomes and
   evidence-triggered re-entry conditions.
7. **Keep AUTH held:** obtain material governance assignment/binding evidence
   within its existing commission. Architecture form, generated contracts
   and synthetic role attribution do not establish actual appointments.

There are **22 conditional proceed recommendations, 28 evidence-first,
19 planning merges and three retirements**. Proceed is discovery advice,
not authorisation to interview. This run asks no questions and captures no
answers.

## Gaps, potential orphans and downstream limits

- Cluster and Narrative remain weakly grounded vocabulary candidates.
- Eleven named patterns lack complete recognition/example/consumer packages;
  Emergence and Emergent Understanding must not be silently aliased.
- The intended role list has no attributable actual-demand evidence.
- Inspiration journeys lack real initiation/progression/outcome provenance.
- Story titles have no observed-event provenance; shared examples and tests
  cannot fill that gap.
- Source-backed patterns have technical consumers, not demonstrated human
  consumers or canonical illustrations.
- AUTH owner/reviewer/approver appointments remain unresolved separately.
- No new canonical diagram, approved example, generic definition or semantic
  relationship follows from this inventory.

Discovery completeness here is an inventory/evidence result, not semantic
closure, graph readiness, documentation generation approval or publication.
