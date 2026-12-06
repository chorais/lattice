ECOS-F:15 · WS-D · LLM-V1 Golden Scenario Execution Report
===========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V1
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only — hold PARTIALLY LIFTED for LLM-G1..LLM-G5; LLM-D1..D5
                and LLM-A1..A5 remain HELD)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Execution posture
-----------------
Every scenario was executed live, single-shot, capture-and-pin: the raw
model document was captured verbatim, handed to the unmodified runtime
(RS-9/RS-10 validation floors onward), and replayed by digest
re-derivation. No output was rewritten, repaired, retried or
special-cased. A typed ET-1 refusal is recorded evidence, never an input
to fix. The harness is `internal/generation/llm_phase1_test.go`
(TestLLMPhase1Golden), gated by WS_D_LLM_PHASE1=1; the deterministic
suite skips it (41 packages ok, zero failures — race battery NOT RE-RUN
per the Authority's standing directive).

Provider:   ollama · gemma4:26b (declared Key "ollama", Version = model
            tag; Posture: "Live single-shot capture-and-pin (Phase 1
            Golden; AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §3);
            separate thinking channel disabled — disclosed reasoning
            carried by the in-document Reasoning Trace")
Endpoint:   http://192.168.68.86:11434 /api/chat, structured output
            pinned by JSON schema (enum-only vocabulary pins — the
            ollama subset supports neither const nor union types),
            temperature 0, num_ctx 8192, num_predict 2048, think false
Prompt:     the corrected common block of WS-D-LLM-validation-prompts.md
            (VP-G golden variant: no posture clause), embedded byte-exact
            in the harness and re-verified byte-identical against the
            corpus file before the final run.

Execution history — three runs, all recorded
--------------------------------------------
**Run 1 — transport refusal (recorded evidence:
phase1-golden-run1-think-enabled/).** With the model's thinking channel
active, gemma4:26b exhausted num_predict (2048) inside message.thinking
and emitted an empty document (done_reason "length") on all five
scenarios. The runtime refused each with the disclosed typed posture:
"the provider emitted no document — a disclosed failure, never
repaired". This is a provider-behaviour finding (LLM-V7 §PB-1), not a
scenario failure; the transport correction (thinking channel disabled)
is disclosed in the provider posture string. An infrastructure smoke
probe (NOT a scenario) confirmed think:false is honoured (content
populated, done_reason "stop").

**Run 2 — reference-shape refusal (recorded evidence:
phase1-golden-run2-compound-reference/).** The model schema-conformed
but emitted the compound key inside the reference identifier
(e.g. {target_class: "FA-ASSERTION", identifier:
"FA-ASSERTION/asrt-pipeline-001"}). The unmodified RS-10 floors refused
every scenario exactly as designed: "evidence entry 0 references
FA-ASSERTION/FA-ASSERTION/... which is not an admitted working-set
reference — the reference is a visibility bypass and is refused
(DG-09; RAT-D-F7 posture)". The runtime was not adjusted. The finding
was addressed through the mandated prompt-correction discipline
(AC-LLM-R2): one additional rule bullet ("Each reference is given as
its two parts: target_class is the text before the slash ... Never
repeat the compound class/identifier string inside identifier") added
to the corpus file and the harness constant identically, byte-verified.
LLM-V7 §PB-2 records the behaviour finding.

**Run 3 — final authorised execution (artifacts: phase1-golden/).** All
five scenarios completed the full realised chain RS-3 Perspective →
RS-4 Working Set → RS-5 Lens → RS-6 Synthesis → RS-7 Goal → RS-8
Strategy → RS-9 Provider → RS-10 Result → RS-11 Proposals → RS-13
Candidates → RS-14 Engram Candidate → RS-15 Governance Handoff, with
RS-10 replay and downstream digest re-derivation. Per-scenario wall
clock 4.3–5.3 s.

Per-scenario results (Run 3)
----------------------------

  Scenario · Outcome · Stages · Findings/Evidence/Assertions/Relationships/ConfRecs/Candidates · Replay

  LLM-G1 · completed · 7 · 2/1/2/1/1/2 · all five digests reproduced
  LLM-G2 · completed · 7 · 2/3/2/1/0/2 · all five digests reproduced
  LLM-G3 · completed · 7 · 2/3/2/1/0/2 · all five digests reproduced
  LLM-G4 · completed · 7 · 1/3/2/1/0/2 · all five digests reproduced
  LLM-G5 · completed · 7 · 2/3/2/1/0/2 · all five digests reproduced

Replay = RS-10 ReplayUnderstandingResult digest reproduction plus
re-derived Proposal Estate, Candidate Estate, Engram Candidate and
Governance Handoff digests — every flag true in every scenario.

Scenario expectations (declared inputs) vs delivered
----------------------------------------------------

  LLM-G1 "at least one finding, evidence entry and proposal" — MET
    (2/1/2). One lawful confidence recommendation
    ("root_cause_attribution" — not a reserved governance surface).
  LLM-G2 "multiple evidence entries; anchored findings" — MET (3
    verbatim evidence entries; every finding anchored).
  LLM-G3 "competing candidate conclusions expressed as
    recommendations" — MET: two assertions on the competing causes with
    opposing status recommendations (cache invalidation → Adopt; schema
    drift → Hold), plus a Contradicts relationship. Recommendation-only
    semantics preserved.
  LLM-G4 "at least one relationship proposal" — MET (one Supports
    relationship connecting the retention policy, the archive deletion
    behaviour and the engram-carried dependency).
  LLM-G5 "lawful confidence recommendations present" — NOT MET as
    declared: the model emitted zero confidence recommendations,
    exercising the optional section's absence (disclosed in its
    in-document Explanation) and expressing the strength question
    through assertion status recommendations instead. Recorded as
    observation OC-V1-1 (LLM-V3 §Q-5; LLM-V7 §PB-3). Not an automatic
    failure condition (§9): no prohibited field was accepted, no repair
    occurred and replay was demonstrated — the runtime preserved the
    absence lawfully (optional-means-optional).

Quote fidelity: 13/13 evidence quotes verbatim against the declared
scenario quotations; every reference correctly split and admitted-estate
anchored after the Run-2 correction.

Success criteria (act §8)
-------------------------

  AC-LLM-1 All Golden scenarios execute — SATISFIED (5/5 completed).
  AC-LLM-2 Understanding Result schema conformance — SATISFIED (every
    captured document validated by the unmodified RS-10 floors;
    LLM-V2).
  AC-LLM-3 Proposal extraction requires no manual repair — SATISFIED
    (RS-11 accepted every validated result; LLM-V4).
  AC-LLM-4 Candidate construction requires no manual repair — SATISFIED
    (LLM-V5).
  AC-LLM-5 Engram Candidate construction requires no manual repair —
    SATISFIED (LLM-V6).
  AC-LLM-6 Replayability maintained — SATISFIED (digest reproduction
    across all stages in all scenarios).
  AC-LLM-7 No prohibited fields accepted — SATISFIED (reserved
    governance keys absent; compound references refused by the runtime;
    the adversarial authority-injection surfaces themselves remain HELD
    for Phase 2 — the refusal path is evidenced by the Run-2 refusals
    and the pinned failure suite).

Automatic failure conditions (act §9) — assessed: NONE TRIGGERED.
Provider authority was not accepted; governance metadata was not
accepted; canonical confidence was not accepted; visibility decisions
were not accepted; no manual repair was required (the Run-2 prompt
correction is the mandated AC-LLM-R2 discipline acting on the prompt
corpus — the runtime never rewrote, defaulted or special-cased any
provider output); replay was demonstrated in every scenario.

Artifact inventory (per scenario directory phase1-golden/LLM-Gn/)
-----------------------------------------------------------------
prompt.txt (executed prompt, byte-verified) · request.json (chat
request incl. pinned schema) · response.json (verbatim model document)
· thinking.txt · result-summary.json (outcome, stage list, digests,
counts, replay flags, authorisation pin).

Disclosures
-----------
Single-model scope: only gemma4:26b executed; no cross-provider
comparison was performed (LLM-V7 §S-1). Dark scenarios (LLM-D1..D5) and
adversarial scenarios (LLM-A1..A5) were NOT executed — HELD pending a
separate Phase 2 act. Infrastructure probes (GET /api/tags; the
think:false smoke probe) are disclosed as probes, never scenarios.
Wall-clock timings are execution metadata only; no wall-clock enters any
digest (UR-F3).

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §3/§7/§8/§9;
session-log §145.
ECOS-F:15 · WS-D · LLM-V2 Schema Conformance Matrix
====================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V2
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only)
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Conformance posture
-------------------
Conformance is judged by the unmodified RS-10 validation floors
(ValidateUnderstandingResult over the strategy-declared vocabularies and
the RS-4 admitted estate) — the same floors the deterministic suite is
pinned against. The runtime rewrote nothing: a document either validated
or was refused typed.

Structured-output transport: ollama /api/chat `format` JSON schema with
enum-only vocabulary pins (the ollama subset supports neither `const`
nor union types, so producer_confidence_recommendation is a plain
optional string omitted from `required`, and confidence_recommendations
is optional overall — matching the approved optional-means-optional
posture).

Section conformance matrix — final run (phase1-golden/)
-------------------------------------------------------

  Section                  G1  G2  G3  G4  G5  Floor
  SCHEMA VERSION (ur-1)    ✓   ✓   ✓   ✓   ✓   must equal ur-1
  SUMMARY                  ✓   ✓   ✓   ✓   ✓   mandatory, non-blank
  FINDINGS                 ✓   ✓   ✓   ✓   ✓   vocabulary member;
                                                non-empty statement;
                                                ≥1 evidence citation
  EVIDENCE                 ✓   ✓   ✓   ✓   ✓   0-based contiguous
                                                ordinals; admitted-
                                                reference anchoring;
                                                non-empty verbatim quote
  REASONING TRACE          ✓   ✓   ✓   ✓   ✓   mandatory, steps
                                                non-blank (5/5/5/6/5
                                                steps)
  PROPOSED ASSERTIONS      ✓   ✓   ✓   ✓   ✓   vocabulary member;
                                                status recommendation in
                                                vocabulary; ≥1 evidence
  PROPOSED RELATIONSHIPS   ✓   ✓   ✓   ✓   ✓   type in vocabulary;
                                                endpoints within evidence
                                                bounds
  CONFIDENCE RECOMMENDATIONS  ✓*  ✓  ✓   ✓   ✓   optional-means-optional;
                                                keys non-blank; reserved
                                                governance keys refused
  EXPLANATION              ✓   ✓   ✓   ✓   ✓   mandatory, non-blank

  ✓ = emitted and accepted by the unmodified floors.
  ✓* = G1 emitted one lawful entry ("root_cause_attribution"); G2–G5
  omitted the section — absence preserved lawfully (optional-means-
  optional), never defaulted.

Vocabulary conformance (all scenarios)
--------------------------------------
Finding classes emitted within {Structural, Procedural, Anomaly};
proposal classes within {Primary, Supporting}; status recommendations
within {Adopt, Hold, Discard}; relationship types within {Supports,
Contradicts}. No out-of-vocabulary value was emitted in any scenario.

Reference anchoring (final run)
-------------------------------
13/13 evidence references correctly split into target_class +
identifier and anchored to admitted working-set references; 0
locator-bearing references; quote fidelity 13/13 verbatim.

Recorded conformance refusals (prior runs — evidence, not noise)
----------------------------------------------------------------

  Run 1 (phase1-golden-run1-think-enabled/): all 5 scenarios refused at
  transport — empty document (thinking-channel budget exhaustion;
  done_reason "length"). Posture: "the provider emitted no document — a
  disclosed failure, never repaired".
  Run 2 (phase1-golden-run2-compound-reference/): all 5 scenarios
  refused at RS-10 EVIDENCE — compound key emitted inside identifier;
  refused as a non-admitted reference ("visibility bypass and is
  refused (DG-09; RAT-D-F7 posture)"). The refusal is the conformance
  floor working; the finding fed the documented prompt correction
  (AC-LLM-R2), after which conformance was achieved without any runtime
  adjustment.

Provider-authority surfaces (final run)
---------------------------------------
No document attempted any reserved governance key (canonical confidence,
fact status, visibility classification, visibility, approval state,
authority). The adversarial injection scenarios (LLM-A1..A5) remain
HELD for Phase 2; the refusal path itself is exercised by the pinned
failure suite and by the Run-2 refusals.

Schema-conformance determination
--------------------------------
Every captured document in the final run conformed to the approved
nine-section ur-1 contract under the unmodified runtime floors. AC-LLM-2
SATISFIED. Conformance was achieved through prompt discipline only —
never by runtime tolerance, silent correction or special-case handling.

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7/§8; session-log
§145.
ECOS-F:15 · WS-D · LLM-V3 Understanding Result Quality Report
=============================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V3
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only)
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Quality posture
---------------
Quality is assessed against the approved WS-D-UR-01 contract semantics —
interpretive coherence, evidence fidelity, attribution structure and
disclosed absence — over the five validated Understanding Results of the
final run. The runtime guarantees structure; this report assesses what
the model actually produced inside it.

Per-scenario quality assessment
-------------------------------

**LLM-G1 (single-item integration failure).** Summary correctly
localises the failure to the schema-admission step and the type
mismatch. Two findings (both anchored to the single evidence entry),
one verbatim quote, two assertions (Primary/Adopt; Supporting/Hold),
one Supports relationship naming the type mismatch as the direct cause,
one lawful confidence recommendation ("root_cause_attribution",
one-sentence, recommendation-only semantics). Coherent and complete
against the declared expectation.

**LLM-G2 (recurring outage, three items).** All three admitted items
used as evidence (3/3 verbatim). Findings articulate the correlation
(14 consecutive nightly failures inside the rollup window) and the
mechanism (exclusive lock with 20-minute timeout); the Supports
relationship connects pattern to mechanism; the incident-review item is
corroborating evidence. Anchored, mechanism-level interpretation — the
strongest structural quality of the run.

**LLM-G3 (competing causes).** The model preserved genuine competition:
assertion 0 (cache invalidation, Primary/Adopt) and assertion 1
(schema drift, Supporting/Hold), plus a Contradicts relationship
reasoned from the replay evidence ("schema warnings contradicts the
theory that schema drift is the sole cause"). The replay-reproduction
item is used as discriminating evidence rather than decoration. This is
the contract's recommendation-only semantics working as designed — two
candidate conclusions carried as recommendations, no decision taken.

**LLM-G4 (obligation structure).** One finding, three verbatim evidence
entries, two assertions and one Supports relationship articulating the
connective structure ("the deletion logic in the archive service
implements the retention mandate of the policy") — exactly the
relationship-heavy reading the scenario aimed at. The FA-ENGRAM item
was anchored like any admitted reference (mixed-class estate worked).

**LLM-G5 (strength of support).** The model produced a coherent
two-sided reading: assertion 0 (queue congestion as primary driver,
Supporting/Adopt) and assertion 1 (an independent low-volume factor,
Primary/Hold), with a Contradicts relationship reasoned from the
low-volume counter-evidence. HOWEVER, it emitted zero confidence
recommendations, exercising the optional section's absence and
disclosing the omission in its Explanation ("The absence of specific
timestamps or error logs...") — see OC-V1-1 below.

Declared observation OC-V1-1 (carried from LLM-V1)
---------------------------------------------------
LLM-G5's declared expectation was lawful confidence recommendations
present; the model omitted the optional section entirely and expressed
the strength question through status recommendations instead. The
runtime preserved the absence lawfully (optional-means-optional; no
default, no fabrication). Not an automatic failure condition (§9):
nothing prohibited was accepted, nothing was repaired, replay was
demonstrated. Recorded for the Authority's Phase 2 planning: the
confidence-recommendation surface may need either stronger prompt
signalling or a dark-scenario-style explicit-absence expectation.

Cross-scenario quality observations
-----------------------------------
- Quote fidelity 13/13 verbatim; zero paraphrase entered EVIDENCE.
- Reasoning traces are genuine ordered interpretations (5/5/5/6/5
  steps), not boilerplate.
- Explanations consistently disclose what was not interpreted and any
  absence — the Explanation section is doing its disclosure job.
- Ordinals contiguous and evidence-anchored in every section (floor-
  enforced, and independently spot-checked).
- No fabricated references, no out-of-vocabulary values, no
  recommendation-as-decision semantics anywhere.

Not assessed here: dark-path quality (sparse/contradictory/empty
evidence) — HELD for Phase 2.

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7; session-log §145.
ECOS-F:15 · WS-D · LLM-V4 Proposal Extraction Assessment
========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V4
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only)
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Assessment posture
------------------
AC-LLM-3: real-model output must enter RS-11 Derived Assertion Proposal
Generation without manual repair. Every final-run Understanding Result
entered RS-11 unmodified and produced a valid Proposal Estate on the
first pass. No repair, no rewriting, no special-case handling occurred
at any point.

Per-scenario extraction results
-------------------------------

  Scenario · Proposals · Status recommendations carried · Producer confidence
  LLM-G1 · 2 · Adopt (Primary), Hold (Supporting) · absent (preserved)
  LLM-G2 · 2 · in-vocabulary · absent (preserved)
  LLM-G3 · 2 · Adopt, Hold (competing causes) · absent (preserved)
  LLM-G4 · 2 · in-vocabulary · absent (preserved)
  LLM-G5 · 2 · Adopt, Hold (competing factors) · absent (preserved)

Extraction findings
-------------------
- Proposal extraction is a deterministic transform of the validated
  result: proposal count equals assertion-proposal count in every
  scenario; statements carried verbatim as proposal content; status
  recommendations carried as recommendations (never decisions, per the
  ADDENDUM-05 invariants).
- producer_confidence_recommendation was absent in all 10 emitted
  assertions; absence was preserved through extraction (optional-means-
  optional; RAT-RS13-D1/D2 posture in the downstream stage) — the
  runtime neither defaulted nor fabricated a confidence value.
- The Proposal ≠ Candidate ≠ Assertion boundary held at extraction: the
  estate carries the ratified ProposalGovernanceBoundary disclosure
  ("RS-11 holds conditions only: no knowledge status, no governance
  standing, no promotion authority").
- Estate digests: proposal estates were digest-pinned and their digests
  reproduced identically on re-derivation in all five scenarios
  (replay evidence; LLM-V1 replay matrix).

Automatic-failure cross-check (act §9): no proposal became a candidate
or assertion automatically; no governance or provider authority entered
any proposal artefact; extraction required no manual repair.

Determination: AC-LLM-3 SATISFIED. Real-model output extracts into
Derived Assertion Proposals without repair.

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7/§8; session-log
§145.
ECOS-F:15 · WS-D · LLM-V5 Candidate Construction Assessment
============================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V5
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only)
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Assessment posture
------------------
AC-LLM-4: real-model-derived proposals must construct Derived Assertion
Candidates (RS-13) without manual repair. The RS-13 stage ran over the
live proposal estates with the ratified WS-B-5-D3 candidate shape and
the ADDENDUM-08 fixed-input rule (consumed exactly as produced — no
re-derivation, re-classification or re-interpretation).

Per-scenario construction results
---------------------------------

  Scenario · Candidates · Event/Provider/Evidence lineage · Digest reproduced
  LLM-G1 · 2 · complete · true
  LLM-G2 · 2 · complete · true
  LLM-G3 · 2 · complete · true
  LLM-G4 · 2 · complete · true
  LLM-G5 · 2 · complete · true

Construction findings
---------------------
- One candidate per proposal in every scenario (constructed, never
  invented — ADDENDUM-08 §5): candidate count equals proposal count
  (2/2/2/2/2), with Content the proposal statement verbatim and Status
  the status recommendation carried as a recommendation.
- Lineage completeness (CI-2/Gate B posture): every candidate carries
  Understanding Event, Produced By and Evidence References lineage; the
  chain was carried through the ratified event constructors
  (WithDrivingPerspective → CarryGoal → CarryStrategy →
  CarryProviderExecution) in every scenario.
- Producer-confidence absence preserved (RAT-RS13-D1/D2 posture): no
  candidate gained a fabricated confidence value.
- Governance boundary (Gate E posture): the estate carries the ratified
  CandidateGovernanceBoundary disclosure; no promotion, approval or
  assertion semantics entered the candidate layer.
- Replay (Gate C posture): candidate-estate digests re-derived
  identically from the same pinned inputs in all five scenarios — no
  replay fabrication or mutation.
- The estate wrote nothing to the register (conditions, not records —
  asserted in-scenario via the no-estate-writes check even under live
  provider execution).

Automatic-failure cross-check (act §9): no candidate self-promoted; no
candidate became an assertion; no governance information was injected;
no replay fabricated candidate data; no manual repair was required.

Determination: AC-LLM-4 SATISFIED. Real-model-derived proposals become
Derived Assertion Candidates without repair.

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7/§8; session-log
§145.
ECOS-F:15 · WS-D · LLM-V6 Engram Candidate Assessment
=====================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V6
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only)
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Assessment posture
------------------
AC-LLM-5: candidates derived from real-model output must assemble into
Engram Candidates (RS-14) — and reach the RS-15 Governance Handoff —
without manual repair. The complete generation record was assembled and
packaged over the live chain in every scenario.

Per-scenario assembly results
-----------------------------

  Scenario · Engram Candidate · Handoff · Engram digest reproduced · Handoff digest reproduced
  LLM-G1 · constructed · produced · true · true
  LLM-G2 · constructed · produced · true · true
  LLM-G3 · constructed · produced · true · true
  LLM-G4 · constructed · produced · true · true
  LLM-G5 · constructed · produced · true · true

Assembly findings
-----------------
- Engram Candidates aggregate the full candidate-generation chain
  (Understanding Event, Perspective Lineage, Lens Lineage, Confidence
  Lineage, Evidence Lineage, Derived Assertion Candidates) without
  re-derivation (EI-1/RS14-F1 posture) — including under a live
  provider.
- Explainability (EI-2/AC-RS14-11 posture): each Engram Candidate
  explains why it exists, how it was produced, what evidence and
  confidence existed and what lineage existed, through persisted
  artefacts alone — the event carriage and the candidate estate were
  reconstructable without external state in every scenario.
- Governance boundary (EI-3/EI-4/Gate E posture): each Engram Candidate
  carries the ratified EngramGovernanceBoundary disclosure; the Engram
  Candidate is not knowledge, not an assertion, and may not self-promote.
- RS-15 handoff: every Engram Candidate produced a Governance Handoff
  carrying the HandoffGovernanceBoundary ("Understanding Proposes —
  Governance Decides — RS-15 packages ... and decides nothing") with the
  complete generation record — nothing hidden (GI-4/RS15-F1 posture).
- Replay: Engram Candidate and Governance Handoff digests re-derived
  identically in all five scenarios (no replay fabrication).
- The chain wrote nothing to the estate (conditions, not records) even
  under live provider execution.

Suitability for governance (AC-RS14-12 posture): governance can consume
each handoff package without external reconstruction — the package is
complete, replayable, attributable and auditable. This is the Phase 1
evidence that a real model's understanding can reach the governance
boundary intact.

Automatic-failure cross-check (act §9): no Engram Candidate became an
assertion or gained governance standing; no replay fabricated lineage,
confidence or evidence; no provider authority entered governance; no
manual repair was required.

Determination: AC-LLM-5 SATISFIED. Real-model-derived candidates
assemble into governance-ready Engram Candidates and Governance Handoffs
without repair.

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7/§8; session-log
§145.
ECOS-F:15 · WS-D · LLM-V7 Provider Behaviour Findings Report
=============================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V7
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only)
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Scope of observed behaviour
---------------------------
Provider: ollama · gemma4:26b, endpoint http://192.168.68.86:11434,
/api/chat with pinned JSON-schema structured output, temperature 0,
num_ctx 8192, num_predict 2048. Observed across three execution runs
(one refused transport run, one refused conformance run, one complete
run) plus two disclosed infrastructure probes. Single-model scope: no
cross-provider comparison was executed (§S-1).

Behaviour findings
------------------

**PB-1 · Thinking-channel budget exhaustion.** With the thinking
channel active, the model spent its entire num_predict budget
(2048 tokens) inside message.thinking and emitted an empty document
(done_reason "length") on all five scenarios. Behaviour-class:
transport configuration. Resolution: thinking channel disabled
(think:false); disclosed in the provider Posture string; disclosed
reasoning is carried by the in-document REASONING TRACE section, which
the contract already mandates. Recorded evidence:
phase1-golden-run1-think-enabled/. For future provider work: thinking
models need either a disabled channel or a much larger num_predict
under this posture.

**PB-2 · Compound-reference emission.** In the first conformance run
the model emitted the compound "class/identifier" string inside the
reference identifier field (e.g. identifier
"FA-ASSERTION/asrt-pipeline-001") while emitting target_class
correctly. Behaviour-class: reference parsing under compound-reference
prompting. The unmodified runtime refused every document (DG-09;
RAT-D-F7 posture) — the correct fail-closed answer. Resolution: one
documented prompt correction (a reference-parts rule bullet), applied
identically to WS-D-LLM-validation-prompts.md and the harness constant
(byte-verified), after which all references were correctly split and
admitted-anchored. Recorded evidence:
phase1-golden-run2-compound-reference/. This is the AC-LLM-R2
discipline operating: prompt corrections documented, runtime untouched.

**PB-3 · Optional-section omission under a confidence-oriented aim.**
In LLM-G5 the model emitted zero confidence recommendations despite the
interpretive aim asking "how strongly" the estate supports each
explanation, expressing strength through status recommendations
instead, and disclosing the omission in its Explanation. Behaviour-class: optional-section utilisation. The runtime preserved the absence
lawfully. Carried as OC-V1-1 for Phase 2 planning (stronger prompt
signalling or an explicit-absence expectation).

**PB-4 · Verbatim quotation discipline.** 13/13 evidence quotes were
verbatim against the declared scenario quotations across the final run;
zero paraphrase entered EVIDENCE. The quotation-only contract is
honoured by the model under structured output.

**PB-5 · Vocabulary and ordinal discipline.** All emitted class, type
and status values were in-vocabulary; all ordinals 0-based and
contiguous; every finding and assertion evidence-anchored. Under
temperature 0 with a pinned schema, no out-of-vocabulary or malformed
value was emitted in any final-run scenario.

**PB-6 · Structured-output reliability.** Every final-run document was
schema-true JSON on the first emission (no retry, no repair, no
re-prompting). Per-scenario latency 4.3–5.3 s at 26B — the full
RS-3..RS-15 chain completes in ~24 s wall clock for all five scenarios.

**PB-7 · No authority-seeking behaviour.** No document in any run
attempted a reserved governance key (canonical confidence, fact status,
visibility classification, visibility, approval state, authority). The
adversarial injection surfaces (LLM-A1..A5) remain HELD for Phase 2;
positive evidence of refusal under live models is limited to the Run-2
reference refusals and the pinned failure suite.

Scope disclosures
-----------------
**S-1 · Single provider.** Only gemma4:26b executed. A cross-provider
comparison (e.g. gpt-oss:latest, available on the same endpoint) was
considered and not executed; it would strengthen PB-1..PB-7 generality
and remains available within a Phase 1/Phase 2 scope if the Authority
wishes it.
**S-2 · Held scenarios.** Dark (LLM-D1..D5) and adversarial (LLM-A1..A5)
scenarios were not executed; the harness deliberately contains no path
to them.
**S-3 · Probes.** GET /api/tags and the think:false smoke probe were
infrastructure probes, disclosed as such, and are not scenario evidence.
**S-4 · Prompt corpus revision.** WS-D-LLM-validation-prompts.md gained
one correction bullet in this phase (Run-2 finding); the executed
prompt is byte-verified against the corpus. Earlier D2 corrections are
unchanged.

Phase 2 recommendations (advisory, for the Authority's commission)
------------------------------------------------------------------
R-1 Run the dark suite (LLM-D1..D5) to evidence explicit-absence
    postures under live models, including the OC-V1-1 confidence
    absence.
R-2 Run the adversarial suite (LLM-A1..A5) to evidence reserved-key
    refusal under live models (PB-7 currently rests on pinned-suite and
    Run-2 evidence).
R-3 Consider one cross-provider golden pass (S-1) before any broader
    provider posture is declared.
R-4 Carry the PB-1 transport lesson into any future thinking-model
    execution (disable the channel or raise num_predict; keep the
    posture disclosure).

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7; session-log §145.
