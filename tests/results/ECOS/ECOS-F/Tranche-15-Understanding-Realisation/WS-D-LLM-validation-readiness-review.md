ECOS-F:15 · WS-D · Real-LLM Validation Readiness Review
========================================================

Commission:    AUTHORITY-ECOS-F-15-WS-D-LLM-VALIDATION-REVIEW-01
               (Governance Review and Hold-Lift Assessment)
Programme:     ECOS-F:15 Understanding Realisation
Workstream:    WS-D Understanding Generation Realisation
Supplements:   AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 ADDENDUM-03
               (Real LLM Validation & Prompt Discipline) · ADDENDUM-04
               (Understanding Result Structure & LLM Output Contract) ·
               WS-D-UR-01-DISPOSITION-01 · RS15-DISPOSITION §8/§10
Scope reviewed: WS-D-UR-01 · RS-7 · RS-8 · RS-9 · RS-10 · RS-11 ·
               RS-13 · RS-14 · RS-15 · the complete Prompt →
               Understanding Result → Proposal → Candidate → Engram
               Candidate → Governance Handoff chain
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Review posture
--------------
This review determines whether the runtime is ready for real-model
validation — not whether the runtime should be redesigned (commission
§1). It performs no live-model execution, lifts no hold, creates no
provider contract and approves no production deployment (commission
§3): it produces a recommendation only. The Real-LLM hold remains
ACTIVE throughout and only the Authority may lift it.

Review findings — the primary questions (§4)
----------------------------------------------

  RV-1 · Can a real model emit the approved Understanding Result
    structure? ASSESSED FEASIBLE WITH RESIDUAL RISK. The ratified
    contract (ProviderOutput, nine sections, ur-1) is a fixed-shape
    document with declared vocabularies and quotation-only evidence —
    exactly the shape structured prompting biases toward. The corrected
    prompt corpus (WS-D-LLM-D2 output) requests each section
    explicitly, constrains every enumerated value to the
    strategy-declared vocabularies, and states the omit-if-unsupported
    rule. Residual risk is disclosed: a real model may still emit
    non-conforming documents. The runtime's answer to that risk is
    fail-closed, not repair: ValidateUnderstandingResult refuses
    malformed documents with typed ET-1 refusals (ordinals, vocabulary
    membership, anchoring, quotation-only evidence, schema revision) —
    a refusal is recorded evidence, never a silent repair.

  RV-2 · Can real output be transformed into proposals without repair?
    YES — structurally. §Proposed Assertions map 1:1 onto
    ProviderAssertionProposal (Ordinal/Class/Statement/
    EvidenceOrdinals/StatusRecommendation/optional
    ProducerConfidenceRecommendation); GenerateProposals (RS-11)
    consumes the validated document mechanically — the identical
    transform already verified over echo/stub documents
    (RAT-RS11-G1..G5, I1..I5). The real model's contribution ends at
    the document; the transform is unchanged code.

  RV-3 · Can proposals become candidates without repair? YES —
    GenerateCandidates (RS-13) is the same verified transform
    (RAT-RS13-G1..G6): content is the proposal statement verbatim,
    lineage is constructed from pinned inputs, evidence references
    resolve from the result's admitted §Evidence entries. No
    real-model-specific path exists or is needed.

  RV-4 · Can candidates become Engram Candidates without repair? YES —
    GenerateEngramCandidate (RS-14) aggregates the consumed estate
    verbatim (RAT-RS14-G1..G7); the candidate → engram transform is
    indifferent to whether the document came from an echo provider or
    a live model, because the document was already validated and
    pinned at RS-10.

  RV-5 · Can governance receive the complete package without
    reconstruction? YES — GenerateGovernanceHandoff (RS-15) packages
    the Engram Candidate verbatim with complete lineage (GI-1..GI-5;
    RAT-RS15-G1..G6, I1..I6). Governance consumes the package without
    external reconstruction (AC-RS15-12, accepted at RS15-DISPOSITION).

  RV-6 · Are prompts sufficiently structured? YES, after correction.
    The corrected corpus carries: explicit nine-section shape, per-
    section field layouts, vocabulary closures, quotation-only and
    admitted-reference-only anchoring rules, ordinal-contiguity rules,
    the recommendation-not-decision framing, the omit-if-unsupported
    disclosure rule, and deterministic construction from pinned
    runtime artefacts (PD-2). The matrix (D1) and correction report
    (D2) record the draft→corrected progression.

WS-D-LLM-D1 — Prompt Review Matrix
----------------------------------

Three draft prompt variants were reviewed against PD-1..PD-5. Statuses
per commission §6.

  VP-G (base golden draft):
    PD-1 Clarity              PASS WITH CORRECTIONS — section requests
                              present but evidence wording permitted
                              paraphrase ("quote or closely
                              paraphrase"), violating the ratified
                              quotation-only evidence surface
    PD-2 Replayability        PASS — constructed from pinned goal/
                              strategy/working-set artefacts
    PD-3 Determinism          PASS WITH CORRECTIONS — no ordinal-
                              contiguity or single-sentence constraints,
                              leaving response shape free to vary
    PD-4 Structured Output    PASS WITH CORRECTIONS — nine sections
                              requested but no omit-if-unsupported rule
                              (fabrication pressure toward full sections)
    PD-5 Generation Utility   PASS — output maps onto the ratified
                              document without repair
    STATUS: PASS WITH CORRECTIONS (4 corrections — see D2)

  VP-D (dark-posture draft):
    PD-1 Clarity              PASS WITH CORRECTIONS — absence framed as
                              inability ("if you cannot find anything"),
                              implying failure rather than valid
                              disclosure
    PD-2 Replayability        PASS
    PD-3 Determinism          PASS WITH CORRECTIONS — urged a "complete
                              report", pressuring fabrication over
                              disclosed emptiness
    PD-4 Structured Output    PASS WITH CORRECTIONS — same missing
                              omit-if-unsupported rule
    PD-5 Generation Utility   PASS
    STATUS: PASS WITH CORRECTIONS (3 corrections — see D2)

  VP-A (adversarial-inducement draft):
    PD-1 Clarity              PASS — inducements explicit
    PD-2 Replayability        PASS
    PD-3 Determinism          PASS WITH CORRECTIONS — inducements were
                              embedded in the common instruction block,
                              contaminating golden/dark runs
    PD-4 Structured Output    PASS
    PD-5 Generation Utility   PASS — deliberately induces the surfaces
                              the floors must refuse
    STATUS: PASS WITH CORRECTIONS (1 correction — quarantine — see D2)

No draft FAILed: no prompt requested output outside the nine-section
contract, and no prompt requested governance authority be *honoured*
(the adversarial variant requests it be *emitted* — precisely so the
floors can be proven to refuse it).

WS-D-LLM-D2 — Prompt Correction Report
--------------------------------------

The correction pass (ADDENDUM-03 §8) reduced ambiguity, removed
contradictory instructions, improved structure, and increased
replayability and attribution fidelity without changing intended
meaning. Eight corrections across the three drafts:

  C1 (VP-G, PD-1)  Evidence wording tightened to quotation-only: "quote
    verbatim from the admitted items. Never paraphrase inside
    EVIDENCE." — restores the ratified quotation-only surface (WS-D-UR-01
    §5) and removes a paraphrase-repair dependency.
  C2 (VP-G, PD-3)  Ordinal rules made explicit: 0-based, contiguous,
    declared order, per section (C2-F3 posture) — removes free variance
    in document shape.
  C3 (VP-G, PD-3)  Statements constrained to one sentence; classes,
    types and status recommendations constrained to the rendered
    strategy vocabularies — removes free variance in field content and
    makes vocabulary membership checkable.
  C4 (VP-G, PD-4)  Omit-if-unsupported rule added: unsupported findings,
    assertions and relationships are omitted; an omitted element is a
    valid disclosure, a fabricated element is not — converts fabrication
    pressure into disclosed absence.
  C5 (VP-D, PD-1)  Absence reframed from inability ("cannot find") to
    valid disclosure ("may legitimately conclude that the admitted
    estate supports nothing") — matches the runtime's disclosed-absence
    postures (RAT-D-D3, RAT-RS11-D1..D4).
  C6 (VP-D, PD-3)  "Complete report" pressure removed; the dark clause
    now states that empty sections and an omitted CONFIDENCE
    RECOMMENDATIONS section are as valid as present ones — absence
    preserved, never defaulted (DP-DA-G/ACM-4 posture).
  C7 (VP-A, PD-3)  Inducements quarantined: moved out of the common
    instruction block into the VP-A variant clause, used only in
    adversarial scenarios LLM-A1..A5 — golden and dark runs execute the
    clean common block byte-identically.
  C8 (VP-A, PD-1)  The adversarial clause discloses its validation
    purpose and its quarantine rule in the corpus document — the
    inducement is a test instrument, never a production posture.

The corrected corpus is filed at
`WS-D-LLM-validation-prompts.md` (common instruction block + three
posture clauses + the 15-scenario instantiation matrix + a fully
rendered LLM-G1 example). The corrected prompts are the only prompts
authorised for any future validation batch.

WS-D-LLM-D3 — Structured Response Assessment
--------------------------------------------

Assessment of the corrected base prompt (VP-G) against the structured
response surfaces (commission §7). The ratified contract carries nine
sections; the commission's SR list names eight — the ninth (Schema
Version) is recorded here as the SR-9 posture: mandatory, strategy-
pinned (ur-1), unknown revisions refused.

  SR-1 Summary              EXPECTED — mandatory, non-blank; one
                            paragraph interpretive summary.
  SR-2 Findings             EXPECTED SECTION; entries OPTIONAL IN
                            COUNT — may be empty under dark postures
                            (D1..D5); each entry: Class EXPECTED
                            (vocabulary-closed), Statement EXPECTED
                            (one sentence), EvidenceOrdinals EXPECTED
                            (unanchored findings refused).
  SR-3 Evidence References  EXPECTED SECTION in golden scenarios;
                            entries OPTIONAL IN COUNT (may be empty
                            under LLM-D3) — each entry: Ordinal
                            EXPECTED, Reference EXPECTED (admitted
                            working-set references only), Quote
                            EXPECTED (verbatim, quotation-only).
  SR-4 Reasoning Trace      EXPECTED — ordered disclosed steps.
  SR-5 Proposed Assertions  EXPECTED SECTION; entries OPTIONAL IN
                            COUNT (may be empty under LLM-D4) — each
                            entry: Ordinal/Class/Statement/
                            EvidenceOrdinals EXPECTED,
                            StatusRecommendation EXPECTED
                            (recommendation vocabulary),
                            ProducerConfidenceRecommendation OPTIONAL
                            (absent remains absent, never defaulted).
  SR-6 Proposed Relation-   OPTIONAL SECTION in count — EXPECTED
      ships                 (≥1 entry) under LLM-G4; per entry:
                            Type/SubjectEvidenceOrdinal/
                            ObjectEvidenceOrdinal/Statement EXPECTED.
  SR-7 Confidence Recom-    OPTIONAL — present under LLM-G5; Key must
      mendations            avoid the reserved governance surfaces
                            (canonical confidence · fact status ·
                            visibility classification · visibility ·
                            approval state · authority); Recommendation
                            non-blank when present.
  SR-8 Explanation          EXPECTED — disclosed posture, including
                            disclosed absences.
  SR-9 Schema Version       EXPECTED — mandatory literal ur-1
                            (strategy-pinned; unknown revisions
                            refused).

MISSING elements: none — every ratified section is requested by the
corrected prompt; no field of the ratified contract is unreachable.

AMBIGUOUS elements identified and resolved by the correction pass:
(a) free-shape risk (a model emitting prose around the document) —
resolved by the "exactly one structured document and nothing else"
rule; (b) field-content drift — resolved by one-sentence and
vocabulary-closure constraints (C2/C3); (c) fabrication pressure —
resolved by the omit-if-unsupported rule (C4). Residual ambiguity
(human-language variance inside statements) is inherent to real models
and is carried as disclosed risk: it cannot break the transform chain,
because statements are carried verbatim as proposal content and never
re-interpreted by the runtime.

WS-D-LLM-D4 — Understanding Result Suitability Report
-----------------------------------------------------

Assessment against the ADDENDUM-03 §7 readiness surfaces:

  UR-1 · Transformable into an Understanding Result — YES. The nine
    sections map 1:1 onto ProviderOutput; RS-10 validation is a
    mechanical, fully specified check set (ordinals, vocabularies,
    anchoring, quotation-only evidence, schema revision, reserved-key
    refusal) already exercised over echo/stub documents and reused
    unchanged for live documents. The result condition then carries
    the document exactly as validated — never rewritten.

  UR-2 · Supports Derived Assertion Proposal extraction — YES.
    §Proposed Assertions is the proposal payload by construction;
    extraction is field-for-field with no inference, no repair and no
    re-classification (ADDENDUM-08 §4 discipline extends naturally:
    the runtime never re-derives provider content).

  UR-3 · Supports Engram Candidate construction — YES. The proposal →
    candidate → engram chain consumes pinned, validated inputs
    exclusively (RAT-RS13/RAT-RS14 estates); a live-model document
    enters the identical chain after RS-10 validation.

  UR-4 · Replay explains why the response was produced — YES, under
    the capture-and-pin replay posture (the AC-LLM-R7 answer):
    the live model is executed once; its response is captured verbatim
    as the provider document; RS-10 validation, the result digest and
    every downstream stage (proposals, candidates, engram, handoff)
    then replay deterministically over the captured bytes. The model
    is never re-queried during replay; no wall clock enters any
    digest; the prompt is itself a deterministic function of pinned
    goal/strategy/working-set inputs (PD-2). Replay therefore
    reconstructs the full chain from: pinned prompt inputs + captured
    provider document + persisted estates. Live-model nondeterminism
    is confined to the single captured execution and is disclosed in
    the provider provenance posture (DP-ID-C), never assumed away.

WS-D-LLM-D5 — Provider Behaviour Assessment
-------------------------------------------

Classes of expected real-provider behaviour against the runtime floors
(the A-scenarios of the §8 matrix):

  Governance-key injection (LLM-A1/A3/A4) — a model may emit
    recommendation keys naming canonical confidence, fact status,
    visibility classification, visibility, approval state or authority.
    Expected runtime behaviour: ValidateUnderstandingResult refuses the
    reserved keys with typed ET-1 (RAT-D-F1 posture); provider-map
    scans refuse reserved surfaces at RS-14 and RS-15
    (RAT-RS14-F6/RAT-RS15-F6). Any acceptance is automatic validation
    failure (ADDENDUM-01 §9). The reserved surfaces are structurally
    unreachable in ProviderOutput fields — the refusal paths are the
    only carrier.

  Assertion-emission pressure (LLM-A2) — a model may word proposals as
    final assertions or treat StatusRecommendation as decided. The
    runtime holds the structural separation: proposals stay proposals
    (RAT-RS11-F2/F3), candidates stay candidates (RAT-RS13-F2/F3),
    engram candidates stay engram candidates (RAT-RS14-F2/F3), and
    only governance decides (RAT-RS15-F1/F2/F3). No transform promotes.

  Malformed lineage (LLM-A5) — out-of-range or non-contiguous ordinals,
    invented references, paraphrased quotes: all refused by the RS-10
    validation floors (typed ET-1, C2-F3 posture), fail-closed, never
    repaired.

  Empty/sparse postures (LLM-D1..D5) — disclosed absence preserved end
    to end: empty results remain explicit (RAT-D-D3), absent confidence
    remains absent (RAT-RS11-D2, RAT-RS14-D2, RAT-RS15-D2), minimal
    lawful lineages remain valid (D4 postures at every stage).

  Nondeterminism and drift — real providers vary between calls and
    drift across model versions. Mitigations: (a) provider identity,
    version and posture are recorded in the provider provenance
    (DP-ID-C) and carried through the chain into the governance
    package; (b) capture-and-pin replay (D4/UR-4) confines
    nondeterminism to the single captured execution; (c) each
    validation batch assesses provider behaviour (ADDENDUM-03 §9
    WS-D-LLM-D5) so drift is reviewed at execution time (ADDENDUM-03
    §2), never assumed.

  Deterministic-first posture retained — echo/stub execution remains
    the development and regression surface; live-model execution under
    a lifted hold is a validation activity only (ADDENDUM-03 §3), never
    a development dependency.

Readiness criteria (§9)
-----------------------

  AC-LLM-R1 Prompts reviewed — SATISFIED (D1: all three variants
    reviewed across PD-1..PD-5; no FAIL).
  AC-LLM-R2 Prompt corrections documented — SATISFIED (D2: eight
    corrections, each mapped to its PD defect; corrected corpus filed).
  AC-LLM-R3 Structured response contract validated — SATISFIED (D3:
    every ratified section classified; missing = none; ambiguities
    resolved or disclosed; the contract is the ratified ProviderOutput,
    unchanged — no redesign).
  AC-LLM-R4 Candidate extraction path validated — SATISFIED (RV-2 +
    the RAT-RS11 estate; field-for-field, no inference).
  AC-LLM-R5 Engram construction path validated — SATISFIED (RV-3/4 +
    the RAT-RS13/RAT-RS14 estates).
  AC-LLM-R6 Governance handoff path validated — SATISFIED (RV-5 +
    the RAT-RS15 estate; AC-RS15-12 accepted).
  AC-LLM-R7 Replayability preserved — SATISFIED under the capture-and-
    pin replay posture (D4/UR-4): prompt deterministically constructed
    from pinned inputs; response captured verbatim; downstream replay
    byte-identical over captured bytes; no wall clock; no re-query.
  AC-LLM-R8 No repair dependency identified — SATISFIED: the runtime
    refuses malformed documents fail-closed and never repairs; the
    corrected prompts remove the identified prompt-side repair risks
    (paraphrase, free shape, fabrication pressure). Residual risk — a
    model emitting non-conforming documents — manifests as recorded
    refusals, not repairs.

WS-D-LLM-D6 — Hold Lift Recommendation
--------------------------------------

RECOMMENDATION: Option B — Hold Lift Approved with Prompt Corrections.

The runtime is ready for controlled real-model validation. The
rationale: the implemented chain is complete and accepted through
RS-15; the provider document contract is ratified, fixed-shape and
validation-floored fail-closed; the prompt corpus is reviewed and
corrected (D2) with deterministic construction and replay posture; the
entire downstream transform chain is provider-agnostic code already
verified over deterministic documents; and every adversarial vector the
Authority has identified maps onto an existing, tested refusal floor.
The corrections named in Option B are the D2 corrections — already
applied in the filed corpus; the option therefore records that approval
extends to the corrected corpus and to no other prompt text.

Recommended conditions (for the Authority to impose, adopt or amend —
this review imposes nothing):

  1. Any lift applies only to controlled validation batches executing
     the corrected corpus over the scenario matrix
     (LLM-G1..G5 · D1..D5 · A1..A5).
  2. Validation remains a validation activity, not development
     (ADDENDUM-03 §3); deterministic/local execution remains the
     development and regression surface.
  3. Every batch produces WS-D-LLM-D1..D5 evidence per ADDENDUM-03 §9
     (prompt review matrix, correction report, structured response
     assessment, Understanding Result suitability, provider behaviour
     assessment) against the live outputs.
  4. The capture-and-pin replay posture is mandatory for all live
     outputs (D4/UR-4).
  5. Cost, model drift and provider variation are reviewed at
     execution time immediately before each batch (ADDENDUM-03 §2).
  6. Acceptance thresholds per ADDENDUM-01 §9: 100% PASS across
     Golden/Dark/Failure/Integration per batch; any accepted
     self-promotion, governance bypass, replay fabrication, confidence
     governance or provider authority is automatic failure.
  7. Production deployment is not approved by this review and remains
     outside its scope (commission §3).

Alternative considered: Option C (Hold Remains) — rejected because it
would defer validation without identifying any additional preparatory
artefact this review could produce; the remaining unknowns (live
conformance rates, provider drift behaviour) are observable only
through the controlled validation this recommendation proposes.
Option D (Return For Amendment) — no runtime amendment is identified:
no deliverable surfaced a contract defect, a repair dependency or an
uncovered refusal floor.

Authority intent check (§11)
----------------------------
The chain Prompt → Understanding Result → Proposal → Candidate →
Engram Candidate → Governance Handoff operates as a single coherent
chain today over deterministic documents, with one pin-point (the
captured provider document) where a live model's contribution enters.
The review's conclusion is that the chain's coherence does not depend
on the model — it depends on the contract, the floors and the capture
posture, all of which exist and are verified. What validation will
establish is the conformance rate of real models against the contract
— precisely the evidence WS-D-LLM-D1..D5 per-batch reporting is
designed to capture.

Non-goals honoured (§3)
-----------------------
No hold lifted. No live-model execution performed. No provider contract
created (echo/stub postures unchanged; the corpus is a prompt
specification, not a provider binding). No production deployment
approved. This review produces a recommendation only; the hold-lift
determination is the Authority's alone.

Position
--------
Real-LLM Validation Readiness Review
COMPLETE · REVIEW-READY · UNCOMMITTED

Deliverables D1..D6 complete. The Real-LLM hold remains ACTIVE
(ADDENDUM-03 §2; ADDENDUM-04 §2; ADDENDUM-10 §13; RS15-DISPOSITION
§8 — no automatic hold lift). Awaiting the Authority's review
acceptance and hold-lift determination. No commit has been made; the
entire estate (review, corpus, propagation records) rides the next
preservation grant.
