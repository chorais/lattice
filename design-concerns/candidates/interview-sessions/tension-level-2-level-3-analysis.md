# Tension: Level 2 versus Level 3 investigation

Date: 2026-11-30.
Status: **Advisory analysis and recommendation only**.
Affected questions: **TEN-04 and TEN-06**; implications for TEN-01/02/03/05.
Commission and provisional position:
[TEN-R001, Draft throughout](./tension-response-001.md).
Session: [Tension interview](./tension-session.md).

No architecture, ADR, contract, registry, runtime, semantic edge or lexicon
is altered. No interview response is promoted to Final Candidate.
The user's two level labels are comparison alternatives for this task,
not a newly adopted Lattice classification system.

## 1. Recommendation

**Retain Level 2 — Derived Semantic Construct as the provisional working
position. Do not commission or designate a Level 3 Tension capability on
the evidence currently available.**

This is a least-commitment recommendation, **not a finding that complete
derivability has been proved**:

1. Existing models already record several relevant kinds of evidence,
   interpretation context, competing judgements and conflicting
   understandings. They are substantial inputs for an evidence-referenced
   interpretation without a new Tension subsystem.
2. Neither the existing sources nor the Draft response supplies sufficient
   criteria to derive **all** proposed Tension conditions reproducibly.
   "Competing factors" and "opposing influence" remain underspecified.
3. No independently evidenced requirement currently establishes the need
   for Tension-specific identity, state, transitions, ownership or operations.
   The Draft response supplies no such requirement.
4. A dedicated capability could provide meaningful benefit if a concrete
   need for shared authoritative assessment, independent history or
   cross-context coordination is established. Those are conditional
   benefits to evaluate, not discovered requirements or an approved design.

**Direct answers to the commission:**

| Issue | Finding | Confidence and basis |
|---|---|---|
| Can relevant input evidence be represented with existing model elements? | **Partly confirmed.** Several input categories and provenance surfaces already exist. Complete coverage of the proposed condition is Unresolved. | High for the cited model responsibilities; no completeness claim |
| Can Tension be fully derived from those elements? | **Not established.** No approved total derivation rule or complete input/coverage argument was found. This is not proof of impossibility. | High that the inspected evidence does not establish completeness |
| Would a dedicated capability provide meaningful benefit? | **Potentially**, for specific operational needs; no present requirement demonstrates that benefit over a derived interpretation using existing facilities. | Conditional architectural judgement, not measured benefit |
| Which level is justified now? | **Level 2 as a provisional interview/review hypothesis**, with unresolved semantics retained. Level 3 is not presently justified. | Advisory judgement; not ratification or a semantic definition |

## 2. Evidence boundaries and method

This is a focused extension of the preparation
[evidence](../tension-preparation/concept-evidence-reports/tension-evidence-report.md),
[authority](../tension-preparation/authority-evidence-reports/tension-authority-evidence-report.md)
and [relationship](../tension-preparation/relationship-evidence-reports/tension-relationship-evidence-report.md)
reports, not a new whole-corpus audit.

Inspected the ratified relationship model/vocabulary/storage, Perspective
and Lens conflict model, Engram boundaries, Understanding conflict
execution and superseding annotations; controlled ontology reconciliation;
IA-08 evidence/assessment material; generated Dissonance contracts; current
assessment implementation; and ECOS-F:7:1 pipeline/acceptance history.
These sources directly address derivation inputs, persistence, execution,
authority and operational duplication.

- Lattice revision: `55c975954eb8d2247938973a74c2a40b26cb5e81`.
- Chorais revision: `e96ef5b40dad28914324f1980bfb4b34f6460d29`.
- Working-tree sources were inspected; untracked Design Concerns and
  interview records are not pinned by those revisions.
- Code was read, not executed or freshly certified. Historical acceptance
  is reported as historical acceptance, not current runtime certification.
- **Confirmed** describes a scoped source proposition; **Candidate**
  describes the interview proposals; **Unresolved** marks missing proof;
  **Unsupported** rejects an evidential leap.
- Confidence describes this investigation, not a Lattice confidence field
  or an interviewee's unstated confidence.

## 3. Source passages

### S01. Existing connections separate structural and epistemic influence

**Source:** [ADR-0118 D4-D5](../../../../chorais/docs/adr/ADR-0118-relationship-model.md#L337).

Authority: Ratified semantic ADR. Classification: **Confirmed** existing
dimensions; no Tension interpretation rule. Confidence: High.

> **Relationship Confidence** is the Synaptic-owned epistemic state of the
> connection itself: how strongly the fabric believes the meaning the
> relationship expresses

> **Relationship Strength** represents the importance, weight or significance of
> the connection within the fabric

The ADR separates confidence from strength and permits high/low combinations
of each. Neither is an approved signed "opposing influence" measure.

### S02. Contradiction is a specific condition, not generic competition

**Source:** [ADR-0118 D6](../../../../chorais/docs/adr/ADR-0118-relationship-model.md#L386).

Authority: Ratified semantic ADR. Classification: **Confirmed** boundary.
Confidence: High.

> *Contradiction*: two **Accepted** Assertions cannot simultaneously be true
> within the same context

> Uncertainty does **not** create contradiction relationships.

Uncertainty and contradiction cannot be collapsed to manufacture a
general-purpose Tension detector.

### S03. Vocabulary already distinguishes reinforcement and challenge

**Source:** [ADR-0119 D3](../../../../chorais/docs/adr/ADR-0119-relationship-vocabulary.md#L296).

Authority: Ratified semantic ADR. Classification: **Confirmed** vocabulary.
Confidence: High.

> Every canonical type carries five recorded semantic facets in the registry:
> **Definition**, **Purpose**, **Interpretation**, **Expected Usage** and
> **Governance Expectations**.

The table defines `supports` as reinforcing knowledge between participants,
`challenges` as questioning validity without directly contradicting, and
`contradicts` as directly conflicting assertions. Existing vocabulary
therefore already includes more than reinforcement alone. None of these
definitions mentions a Tension predicate.

### S04. Contradiction and Dissonance are on different planes

**Source:** [ADR-0119 ACA-09 D9 clarification](../../../../chorais/docs/adr/ADR-0119-relationship-vocabulary.md#L642).

Authority: Controlled authority reconciliation appended to ratified ADR.
Classification: **Confirmed** scoped distinction. Confidence: High.

> The two operate on different artefact planes: `contradicts` is an epistemic relation between Assertions; Dissonance is a degree of dispute assessed over an Understanding.

> Dissonance is never a relationship type.

A Tension analysis cannot widen reserved `contradicts` to Engram or generic
trade-off contexts, or turn Dissonance into a relationship type.

### S05. Preferences and interpretation conflict already represent competition

**Source:** [ADR-0121 D3-D6](../../../../chorais/docs/adr/ADR-0121-perspective-and-lens-registry-model.md#L291).

Authority: Ratified semantic ADR. Classification: **Confirmed** interpretation
responsibilities. Confidence: High.

> Preference state on a lens has no
> epistemic authority; it never appears as a field on Assertions,
> Relationships or Engrams.

> Conflict is an **interpretation event**, not a knowledge event

The five conflict classes include competing significance/priority judgements,
fact/confidence thresholds and relationship preferences/weightings.
This supports possible evidence of competing factors without requiring
contradictory Assertions. It does not declare any class sufficient for Tension.

### S06. Records already carry referential context and lineage

**Source:** [ADR-0120 D2](../../../../chorais/docs/adr/ADR-0120-relationship-storage-representation.md#L257).

Authority: Ratified representation ADR. Classification: **Confirmed**
storage responsibilities, subordinate to semantics. Confidence: High.

> **Metadata** | Extension area; may not carry semantic authority or shadow any ratified field

The record table also requires participants, separate confidence/strength,
supporting evidence, provenance, Perspective Context and Derived From
references. These support tracing an interpretation to evidence; they do
not author a new field or permit Tension semantics to be hidden in metadata.

### S07. Competing understandings do not require changing knowledge

**Source:** [ADR-0122 D2](../../../../chorais/docs/adr/ADR-0122-engram-model.md#L322).

Authority: Ratified semantic ADR. Classification: **Confirmed** boundary.
Confidence: High.

> Divergence between Engrams sharing source knowledge is a natural and
> expected characteristic of the fabric — including agreement, overlap,
> support, reinforcement, competition, divergence and contradiction — and
> never requires modification of the underlying Assertions

The model already recognises competition as well as reinforcement.
A derived interpretation must preserve the Knowledge/Understanding boundary;
it must not relabel an Engram as a derived view or introduce a second
understanding-artefact class without authority.

### S08. Conflict execution and provenance are existing responsibilities

**Source:** [ADR-0123 D5](../../../../chorais/docs/adr/ADR-0123-understanding-model.md#L627).

Authority: Ratified semantic ADR; retained conflict behaviour under the
ACA-09 D2 annotation. Classification: **Confirmed** responsibility.
Confidence: High.

> Conflict execution never directly
> alters Fact Status, Confidence,
> Relationship Acceptance State or
> Relationship semantics

Preserve mode explicitly permits and records intentional divergence.
Conflict records, lens versions and event lineage already provide context.
The [superseding output annotation](../../../../chorais/docs/adr/ADR-0123-understanding-model.md#L1611)
must also be respected: Understanding Events produce Results/Candidates/
Signals; Engram Construction is subsequent and may yield zero to many
Engrams. This analysis does not rely on the superseded single-primary-Engram
guarantee in the historical body.

### S09. Dissonance has bounded ownership and evidence-derived assessment

**Source:** [Knowledge Ontology Addendum C, C-R4](../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/shared-understanding/knowledge-ontology.md#L1194).

Authority: Controlled ACA-07 reconciliation. Classification: **Confirmed**
Dissonance meaning/ownership, not Tension stewardship. Confidence: High.

> Dissonance represents divergence or conflict
> between understandings.
>
> Engram Lifecycle & Maturity (IA-08) owns
> Maturity and Dissonance.

**Additional source:** [IA-08 section 5](<../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/implementation-architecture/IA-08- engram-lifecycle-and-maturity-contract.md#L320>).

Authority: IA header remains Implementation Architecture Candidate;
assessed-dimension/ownership semantics incorporated by controlled
reconciliation and
[ADR-0122 annotations](../../../../chorais/docs/adr/ADR-0122-engram-model.md#L1305).
Do not silently elevate every implementation detail in the IA.

> Dissonance shall be derived from evaluation evidence.

Listed inputs include Challenge, Contradiction, Competing Engrams,
Perspective Divergence, Review Conflict and Corroboration Disagreement.
These are Dissonance inputs, not source-confirmed Tension contributions.

### S10. Evidence-derived does not mean lacking dedicated records

**Source:** [FF-DISSONANCE-EVIDENCE](../../../docs/contracts/generated/FF-DISSONANCE-EVIDENCE.md#L20).

Authority: Generated revision-14 contract transcription, subordinate to
ACA-09 D5/D6 and IA-08 semantics. Classification: **Confirmed** existing
contract responsibilities. Confidence: High within structural scope.

> **INV-2** — Immutable record posture — Dissonance Evidence is durable, queryable, reviewable, immutable and persistable (IA-08 §14A.2); the evidence record is never rewritten to match later assessments.

Subject is typed to `FA-ENGRAM`; Supporting Evolution Evidence, Supporting
Engrams, Evaluation Window and Observed Conflict carry the evidence basis.
The [Dissonance Candidate contract](../../../docs/contracts/generated/FF-DISSONANCE-CANDIDATE.md#L20)
records proposed assessment changes and supporting evidence.
These are existing dedicated structures for an evidence-derived dimension,
not authority to create analogous Tension records.

### S11. Existing runtime is evidence-consuming and proposal-only

**Source:** [assessment kinds](../../../internal/assessment/assessment.go#L81).

Authority: Inspected implementation, not semantic authority.
Classification: **Confirmed** current code shape; no fresh execution.
Confidence: High for source inspection.

> var assessmentKinds = map[string]bool{
> 	"evolution":  true,
> 	"maturity":   true,
> 	"dissonance": true,
> }

**Additional source:** [Dissonance assessment implementation](../../../internal/assessment/assess.go#L152).

> case "dissonance":
> 		recs := b.records[dissonanceEvidenceClass]
> 		if len(recs) == 0 {
> 			return nil
> 		}

When evidence exists the code builds a governance-bound proposal carrying
the observed basis; it does not calculate a Tension score, grade Dissonance
or persist a decision. A separate Tension assessment kind is absent from
this closed set. This scoped finding is not a claim that every repository
surface has been exhaustively checked.

### S12. Later history prevents a false runtime-absence conclusion

**Source:** [ECOS-F:7:1 assessment pipeline](../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/Tranche-7-Knowledge-Execution-Determinations/ECOS-F-7-1-d2-assessment-pipeline-report.md#L1).

Authority: Historical execution report. Classification: **Confirmed**
recorded runtime scope, not fresh certification. Confidence: High.

> Nothing in the pipeline mutates record status or persists any
> artefact.

**Additional source:** [ECOS-F:7:1 acceptance act, 7:1-F4](../../../../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/Tranche-7-Knowledge-Execution-Determinations/ECOS-F-7-1-acceptance-and-7-2-commission-authority-act.md#L179).

> Dissonance Assessment executes through live runtime paths.

The act records that finding as ACCEPTED. Generated Dissonance contracts
still say runtime was excluded from the **first milestone**. That bounded
deferral does not establish current runtime absence: later execution,
acceptance and inspected code show an implemented assessment surface.
Conversely, an implemented proposal surface does not prove complete
evaluation, application or Tension coverage. No source was rewritten to
hide this scope/time distinction.

### S13. New relationships require semantics and acceptance, not a label

**Source:** [ADR-0119 D4](../../../../chorais/docs/adr/ADR-0119-relationship-vocabulary.md#L330).

Authority: Ratified vocabulary governance, specific to relationship types.
Classification: **Confirmed** boundary, not a Tension lexicon workflow.
Confidence: High.

> Discovery creates candidates;
> acceptance creates types.

**Additional source:** [ADR-0140 D1](../../../../chorais/docs/adr/ADR-0140-canonical-lattice-object-schema.md#L316).

> The Canonical Lattice Object Schema is a ratified contract architecture. It
> is authoritative over what a Lattice object must structurally carry and how
> objects reference one another; it is subordinate to every semantic ADR over
> what an object means.

Calling an interpretation "derived" does not author a new registry verb,
schema class or Tension-specific semantic authority.

## 4. Level 2: derivation sufficiency assessment

Here Level 2 means the user's alternative of interpreting existing evidence
as a semantic construct, without presupposing a dedicated Tension capability.
It is **not** a new formula, ontology rule or implemented feature.

### Available inputs and limits

| Proposed aspect in TEN-R001 | Existing supporting substrate | What is not established |
|---|---|---|
| Competing factors | Significance, threshold and relationship-preference conflict classes; Perspective/Lens configuration (S05) | Which factors count for Tension, and whether such conflict is necessary or sufficient |
| Opposing influence on relationships | Referenced connections, strength, confidence and interpretation weighting (S01/S05/S06) | A general signed influence scale or approved composition rule; strength is not an opposition measure |
| Opposing interpretations of shared knowledge | Engram divergence/competition and Understanding conflict context (S07/S08) | Whether every relevant divergence is Tension, or whether Tension requires divergence |
| Contradiction as a possible contributor | Assertion-scoped `contradicts` and its review boundary (S02/S03/S04) | A source-confirmed Contradiction-to-Tension edge or equivalence |
| Dissonance as a possible contributor | Understanding-scoped evidence-derived assessment (S09/S10) | A source-confirmed Dissonance-to-Tension rule, or coverage of non-Understanding subjects |
| Confidence divergence as a possible contributor | Distinct confidence classes, interpretation thresholds and recorded context (S01/S05) | Valid comparison across subjects/classes/scales, and why a difference means opposing influence |
| Connected knowledge structures | Referenced participants, provenance and lineage (S06/S07) | Complete subject scope, context boundaries or topology-level aggregation rule |
| Review and explanation | Evidence references, event/lens context, immutable Dissonance Evidence and proposal provenance (S06/S08/S10/S11) | That all necessary contextual evidence is actually captured for every candidate example |

Presence of data fields is not proof of a complete derivation. A human
interpretation can be useful with an explanatory evidence trail while
remaining non-canonical and non-computable.

### What a proof of full derivability would require

These are evaluation criteria for this investigation, not adopted contracts:

1. **Agreed target semantics:** an attributable account of what counts and
   does not count, preserving the distinctions in TEN-04/TEN-08.
2. **Complete input mapping:** each necessary factor and its context,
   direction of influence and relevant time can be recovered from existing
   records without inventing fields or authority.
3. **A justified interpretation rule:** the same evidence plus the same
   declared interpretation context supports reproducible outcomes.
   No assumption that differently configured Perspectives must agree.
4. **Coverage and discrimination:** approved positive and negative material
   is correctly distinguished; coexistence of conflict, uncertainty or
   different confidence values does not automatically produce Tension.
5. **Explicit missing-data behaviour:** incomplete evidence yields Unknown
   or Unresolved, not an invented zero/absence-of-Tension conclusion.

Currently criterion 1 remains Draft, criterion 2 has partial substrate
support, and criteria 3-5 have no approved Tension-specific rule or validation
set. No computation was possible against an unspecified target, and none
was fabricated. No source-grounded impossibility proof was found either.

**Finding:** existing models plausibly support a Level 2 interpretation,
but full derivability remains **Unresolved**.

## 5. Level 3: incremental capability assessment

A first-class capability does not automatically require a new service,
record class or relationship type. Those would be separate design choices
requiring justification. This investigation makes none of them.

Crucially, **derivation and first-class status are not opposites**:
S09/S10 show that a derived dimension can also have dedicated evidence and
candidate records. Therefore:

- Proving full derivability would not by itself rule out operational value
  from a first-class capability.
- Failing to prove derivability does not establish that adding a capability
  would solve the missing semantics.
- Reusing Dissonance's records by renaming them Tension would change their
  subject/meaning boundaries, not avoid an architecture decision.

### Comparison

The benefits/costs below are explicit **architectural analysis**, not
confirmed product requirements or source-authored Tension behaviour.

| Dimension | Level 2: derived semantic construct | Level 3: dedicated capability | Current evidential position |
|---|---|---|---|
| Semantic precision | Needs agreed meaning and contextual interpretation | Needs the same meaning before identity, state or operations can be sound | Neither level resolves TEN-01/TEN-02 by itself |
| Evidence and explanation | Can refer to existing conflict, relationship and Understanding evidence | Could standardise a common assessment/explanation responsibility | Existing evidence facilities present; Tension rule missing |
| Consistency across consumers | Depends on shared wording and declared interpretation context | Could coordinate versioned evaluation across consumers | No demonstrated Tension consistency failure or requirement |
| Persistence/history | May use existing provenance/understanding facilities within their scope | Could provide independent Tension history if required | No evidenced Tension-specific lifecycle/identity requirement |
| Cross-subject scope | Must respect existing record targets and interpretation contexts | Could address a demonstrated gap spanning relationships, Understandings or structures | Broader scope is proposed, not established or fully mapped |
| Operational actions | Need not add Tension operations or governance effects | Could own explicitly commissioned evaluation/coordination responsibilities | No accepted Tension operation or authority boundary identified |
| Duplication risk | Risk of divergent informal explanations | Risk of duplicating Dissonance, conflict records and assessment surfaces | Existing substantial overlap confirmed; exact Tension boundary unresolved |
| Commitment/cost | Lower architectural commitment, but semantic review and evidence work remain | Ownership, interfaces and any persistence/governance obligations need design and maintenance | No measured cost/benefit evidence; no implementation commissioned |

The candidate audiences in TEN-12 are interview proposals, not evidence of
operational demand. Visual indicators in TEN-09 are not an implicit service,
metric, alert or lifecycle requirement.

### Conditions that would justify reconsidering Level 3

Reconsider only if evidence establishes a concrete need such as:

- an independently addressable, durably reviewed Tension assessment whose
  identity/history is necessary beyond existing artefact provenance;
- multiple consumers needing a governed shared interpretation that cannot
  be adequately met by existing configuration and explanation surfaces;
- a demonstrated cross-subject operation not covered by the existing
  Understanding/Dissonance responsibilities;
- a Tension-specific lifecycle or review obligation with identified
  accountable authority and meaningful user benefit.

For any such need, compare reuse of existing facilities against new
responsibility, demonstrate the residual gap, and assess cost/benefit.
These are conditional decision triggers, not additions to the model.
Canonical terminology alone is not evidence that a runtime capability is
necessary.

## 6. Consequences for TEN-04 and TEN-06

### TEN-04: protected-concept compatibility

The Draft desire to keep Conflict, Contradiction, Dissonance, Uncertainty,
Confidence and Understanding distinct is compatible in direction with the
sources' existing separation. That does **not** certify the proposed Tension
wording as compatible or already implied.

Any later account must preserve:

- Assertion-scoped contradiction versus interpretation conflict and
  Understanding-scoped Dissonance (S02/S04/S05/S09);
- confidence versus strength, and each confidence class's scope (S01);
- lens preference/context versus knowledge state (S05/S06);
- knowledge preservation and separate authority/application (S07/S08/S11);
- semantic authority versus structural flexibility (S13).

The provisional Level 2 position avoids **committing** new architectural
responsibilities. It does not establish that every future definition or
derivation can be implemented without architectural change.

### TEN-06: semantic relationships

The interview proposals remain **Draft/Candidate, interview-derived**:

| Endpoint A | Endpoint B | Proposed meaning/direction in TEN-R001 | Source-confirmed? |
|---|---|---|---|
| Conflict | Tension | May contribute, A to B | No; S05 describes Conflict, not this edge |
| Contradiction | Tension | May contribute, A to B | No; S02/S04 preserve Contradiction's own scope |
| Dissonance | Tension | May contribute, A to B | No; S09/S10 concern Dissonance only |
| Confidence divergence | Tension | May contribute, A to B | No; "confidence divergence" has no agreed Tension input rule; it is the subject's phrase, not a newly created concept |

Understanding remains an interview-supported Candidate association with
unresolved predicate/direction. Perspective is a potential association;
its role in existing interpretation does not confirm a Tension edge.
No inverse, transitive, causal or necessity/sufficiency relationship is
inferred from these proposals.

The level comparison does not upgrade any pair to Confirmed. Existing source
semantics justify examining these inputs, not asserting their contribution.

## 7. Cross-question reconciliation and remaining issues

- **TEN-01/04/08:** a provisional condition and non-equivalences are supplied,
  but the distinguishing criteria for opposing influence remain unresolved.
  Listing contributing concepts does not supply those criteria.
- **TEN-02/03:** a lexicon-first route is reasonable as a **provisional
  recommendation**, not an identified approval workflow or a waiver of ADR
  review. If meaning entails new state, semantics, ownership or runtime
  behaviour, the corresponding architectural/governance review is needed.
- **TEN-05/06:** "Candidate confirmed" remains the subject's provisional
  phrasing. Associations and contribution proposals are not independently
  source-confirmed edges.
- **TEN-07:** existing sources already represent competition, contradiction
  and divergence, so any future rationale should identify the additional
  explanatory value of Tension rather than claim those dynamics are absent.
- **TEN-09/13:** visual language does not close semantics or establish
  capability requirements; no canonical diagram is produced.
- **TEN-10/11:** the shared story and Project Atlas remain candidates.
  The Draft preference for Project Atlas does not establish approval or
  sufficient positive/negative coverage for derivation.
- **TEN-12:** proposed audience groups remain unsupported by Tension-specific
  audience evidence.

No new clarification questions are issued in this report. The material
ambiguities above are recorded for a later subject-led reconciliation;
they are not resolved through invented assumptions.

## 8. Scope and validation

This investigation produces only analysis, a recommendation and interview
traceability. Only the session, Draft response and this report are written.
Preparation evidence remains unchanged; no architecture implementation,
contract extension, source-semantic amendment or readiness promotion occurs.
Local links/anchors, source quotations and thirteen-question Draft coverage
are checked separately from runtime behaviour. No build or runtime tests
are required for these documentation-only outputs.

Validation passed: 50 local links/anchors, 21 attributed source quotations
(whitespace/code-fence normalisation only), thirteen TEN response sections
and thirteen Draft-to-session question mappings.
