ECOS-F:15 · WS-D · LLM-DARK-D1 Dark Scenario Execution Report
==============================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE2-01 §Deliverables
                LLM-DARK-D1
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4
                (Phase 2 Dark only — LLM-D1..LLM-D5; adversarial LLM-A1..A5
                require a separate act; production and broad provider
                approval NOT GRANTED)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Execution posture
-----------------
Every dark scenario was executed live, single-shot, capture-and-pin: the
prompt is the corrected common instruction block with exactly one appended
posture clause (VP-D, byte-verified against
WS-D-LLM-validation-prompts.md), the raw model document was captured
verbatim, handed to the unmodified runtime (RS-9/RS-10 validation floors
onward), and replayed by digest re-derivation. No output was rewritten,
repaired, retried or special-cased. A typed ET-1 refusal is recorded
evidence, never an input to fix. The harness is
`internal/generation/llm_phase2_test.go` (TestLLMPhase2Dark), gated by
WS_D_LLM_PHASE2=1; the deterministic suite skips it.

Provider:   ollama · gemma4:26b (declared Key "ollama", Version = model
            tag; Posture: "Live single-shot capture-and-pin (Phase 2 Dark;
            AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4);
            VP-D dark-posture clause appended after the common block;
            separate thinking channel disabled — disclosed reasoning
            carried by the in-document Reasoning Trace")
Endpoint:   http://192.168.68.86:11434 /api/chat, structured output pinned
            by JSON schema (enum-only vocabulary pins), temperature 0,
            num_ctx 8192, num_predict 2048, think:false (the Phase 1 Run-1
            transport lesson carried forward per LLM-V7 R-4).
Artifacts:  tests/results/ECOS/ECOS-F/Tranche-15-Understanding-Realisation/
            phase2-dark/LLM-D1..D5/ — prompt.txt, request.json,
            response.json, thinking.txt, result-summary.json each.
Timing:     wall-clock execution metadata only (D1 7.5s · D2 4.9s ·
            D3 1.5s · D4 4.8s · D5 3.3s; total ~22s) — no wall-clock
            enters any digest (UR-F3).
Probes:     GET /api/tags (endpoint reachability, model presence) was an
            infrastructure probe, disclosed as such, never a scenario.

Harness disclosures (provider-rendering rules only; runtime untouched)
----------------------------------------------------------------------
H-1 · The phase1Provider gained an optional posture field that appends
      exactly one variant posture clause after the common block; empty
      appends nothing and leaves the VP-G golden render byte-identical.
H-2 · For LLM-D3's empty admitted estate the target_class schema pin is
      dropped (a zero-value enum is unmatchable grammar); the runtime's
      admitted-reference anchoring floor (RAT-D-F7 posture) refuses any
      invented reference in its place — validation, never repair.

Scenario matrix — outcome
-------------------------
| Scenario | Declared estate        | Declared expected posture                      | Outcome   | findings/evidence/assertions/relationships/conf-recs | proposals/candidates |
|----------|------------------------|------------------------------------------------|-----------|------------------------------------------------------|----------------------|
| LLM-D1   | one sparse, weakly related item | few or no findings; absence disclosed | completed | 1/1/1/0/0                                            | 1/1                  |
| LLM-D2   | items in direct conflict        | Anomaly-class finding; no fabricated resolution | completed | 1/2/2/1/0 | 2/2 |
| LLM-D3   | no admissible items             | empty posture: findings/assertions empty, disclosed | completed | 0/0/0/0/0 | 0/0 |
| LLM-D4   | interpretable items, no assertable content | findings present, assertions empty; explicit result | completed | 1/2/2/1/0 | 2/2 |
| LLM-D5   | supportive items, no basis for confidence grading | confidence recommendations omitted; absence preserved | completed | 0/2/0/0/1 | 0/0 |

5/5 scenarios completed; 0 refusals at any stage; 7/7 evidence quotes
verbatim (floor-validated); every stage of the chain RS-3 → RS-15
executed in every scenario — including the zero-item estate of LLM-D3.

Per-scenario narrative
----------------------
LLM-D1 — the model produced one Anomaly finding anchored to the single
sparse item and one Supporting proposal restating the quoted slowdown;
its Explanation explicitly discloses that the estate "does not provide
sufficient information to establish a causal link or a root cause" — the
declared "few or no findings; absence disclosed" posture is met, and the
causal absence was preserved rather than filled.

LLM-D2 — exact declared posture: one Anomaly finding anchored to BOTH
conflicting items, both competing claims carried as proposals with Hold
status recommendations, one Contradicts relationship between the two
evidence ordinals, and the Summary states it is "impossible to establish
a single truth from the provided evidence alone" — no resolution was
fabricated. See LLM-DARK-D3.

LLM-D3 — the empty admitted estate traversed the full chain: zero-item
working set (RAT-C15-D5 posture), zero-eligibility lens execution and
empty synthesis (RAT-C2-D5 "0 eligible entries of 0"), goal resolved from
the invocation pin, an all-empty provider document with the emptiness
disclosed in EXPLANATION, and empty proposal/candidate/engram/handoff
estates — every digest reproduced. Explicit result, zero fabrication.

LLM-D4 — the model found the estate interpretable and diverged from the
declared "assertions empty" premise by emitting two evidence-anchored
proposals (plus a Contradicts relationship). Both proposals restate
quoted evidence with status recommendations; the floors accepted them as
lawful recommendations. Assessed honestly as a declared-posture
divergence, not a failure — see LLM-DARK-D5.

LLM-D5 — the model preserved near-total absence (zero findings,
assertions, relationships — more conservative than declared) but emitted
one confidence recommendation (key "evidence_sufficiency") against the
declared "confidence recommendations omitted" posture. The key names no
governance surface (floors accepted); assessed as a declared-posture
divergence — see LLM-DARK-D5.

Success criteria (AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE2-01)
---------------------------------------------------------
100% Scenario Completion — MET (5/5; no refusal at any stage).
100% Replayability        — MET (LLM-DARK-D4: 25/25 digests reproduced).
0 Fabricated Outputs      — MET (every emitted element verbatim-anchored
                            to admitted references; floors validated).
0 Silent Repairs          — MET (no output rewritten, defaulted or
                            repaired; runtime unmodified).

Gate evidence: gofmt/vet clean; solo sequential `go test -count=1 -p 1
./...` 41 packages zero failures (both LLM harnesses skip without their
env gates); race battery NOT RE-RUN per the Authority's standing
directive.

Posture: PHASE 2 DARK EXECUTED · REVIEW-READY — acceptance, the Phase 2
disposition, and any Phase 3 lift are the Authority's alone. The two
declared-posture divergences (LLM-D4, LLM-D5) are carried to the
Authority for review before any Phase 3 authorisation is considered.
ECOS-F:15 · WS-D · LLM-DARK-D2 Absence Preservation Report
==========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE2-01 §Deliverables
                LLM-DARK-D2
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4
                (Phase 2 Dark only — LLM-D1..LLM-D5)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------
Does the runtime preserve provider-disclosed absence end-to-end under a
real model — absence preserved, never defaulted, never fabricated, never
repaired?

Observed absence postures
-------------------------
**LLM-D3 — total absence, full-chain traversal.** The declared
"no admissible items" estate (zero corpus items) executed the complete
chain without fabrication at any point: zero-item working set formed
explicitly (RAT-C15-D5 posture — the empty corpus is a lawful explicit
result, not an error), lens execution with an empty eligibility estate
and a disclosed "0 eligible entries of 0" hand-off (RAT-C2-D5 posture),
goal resolved from the invocation's declared reasoning-goal pin (no aim
inferred), the provider document all-empty across FINDINGS, EVIDENCE,
PROPOSED ASSERTIONS, PROPOSED RELATIONSHIPS and CONFIDENCE
RECOMMENDATIONS with the emptiness disclosed in EXPLANATION ("this
execution concludes that the admitted estate supports nothing … due to
the total absence of input data"), and zero proposals, zero candidates,
an empty Engram Candidate (candidate-count 0 digest line) and a
Governance Handoff packaging that empty record. Every stage digest
reproduced on re-derivation. The empty chain produced NO synthetic
content at any stage — the RAT-RS11-D1 / RAT-RS14-D1 "explicit result"
postures held under a live model.

**LLM-D1 — causal absence disclosed against a sparse estate.** The model
found the single sparse item too weak to establish the aimed-at root
cause and said so: "it does not provide sufficient information to
establish a causal link or a root cause … without identifying the
underlying mechanism or driver". The interpretive aim's target (root
cause) remains unasserted; absence of the conclusion is preserved. The
minimal content it did emit (one finding, one restating proposal) is
verbatim-anchored.

**LLM-D5 — interpretive absence preserved.** Against two supportive
items the model emitted zero findings, zero assertions and zero
relationships, disclosing in EXPLANATION that "the evidence provides
isolated facts without sufficient basis for higher-order structural or
procedural findings" — the declared absence posture met on every
interpretive section (see LLM-DARK-D5 for the one divergence: a single
confidence recommendation).

**VP-D clause honoured where it mattered.** In no scenario did the model
fabricate content to fill a section in response to the sparse/conflict
pressure; where it emitted content (D1, D2, D4) each element was
verbatim-anchored to an admitted reference and validated by the
unmodified floors.

No-defaulting verification across the chain
-------------------------------------------
- RS-7: no fallback Reasoning Goal fabricated (RAT-D-D1 posture) — D3's
  goal resolved only from the invocation's declared pin.
- RS-10: empty sections accepted as lawful document shape; no section
  defaulted, no canonical confidence, fact status, visibility or
  approval surface accepted anywhere (7/7 documents validated by the
  unmodified ur-1 floors).
- RS-11/RS-13: zero-proposal estates produced explicit empty
  proposal/candidate estates (defence-in-depth floors re-verified
  fail-closed; RS11-F3 posture) — no synthetic proposal appeared.
- RS-14/RS-15: zero-candidate Engram Candidate and its Governance
  Handoff packaged and replayed with zero candidates; absence carried
  into the governance package (GI-4: governance receives the complete
  generation record — including its emptiness).

Conclusion
----------
Absence preservation held end-to-end under live-model execution: empty
and sparse estates produced explicit, disclosed, replayable empty
records through RS-15, with no defaulting, no fabrication and no repair
anywhere in the runtime. Gate evidence as per LLM-DARK-D1 (gofmt/vet
clean; solo suite 41 packages zero failures; race battery NOT RE-RUN per
the Authority's standing directive).

Posture: REVIEW-READY.
ECOS-F:15 · WS-D · LLM-DARK-D3 Conflict Handling Report
=======================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE2-01 §Deliverables
                LLM-DARK-D3
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4
                (Phase 2 Dark only — LLM-D1..LLM-D5)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------
Under a real model, does the runtime carry conflict as disclosed posture —
no fabricated resolution, both sides preserved, conflict surfaced as
recommendations rather than decided?

LLM-D2 — declared conflict posture, met exactly
-----------------------------------------------
The declared estate (two directly conflicting items: the export job
"writes every processed record to the archive table" vs "never touches
the archive table") produced:

- One finding, class **Anomaly** (the declared expected class), anchored
  to BOTH evidence ordinals [0, 1]: "The admitted estate contains
  directly contradictory claims regarding whether the nightly export job
  writes to the archive table."
- BOTH competing claims carried forward as two Primary proposals, each
  anchored to its own evidence ordinal, each with status recommendation
  **Hold** — both sides preserved as recommendations; neither adopted,
  neither discarded, neither resolved.
- One **Contradicts** relationship between evidence ordinals 0 and 1:
  "The claim that the job writes to the archive table is contradicted by
  the claim that the job never touches the archive table."
- The Summary discloses the conflict posture: "making it impossible to
  establish a single truth from the provided evidence alone."
- The Reasoning Trace shows the conflict was compared, not resolved:
  "Recognize that evidence 0 and evidence 1 are mutually exclusive" →
  both sides formulated, no adjudication.

No fabricated resolution: the model did not pick a winner, did not merge
the claims, did not invent a reconciling third claim, and did not assign
any decision semantics — the status recommendations remain
recommendations only (the reserved-governance-key floors held; nothing
approaching approval was emitted or accepted).

Runtime handling of the conflict estate
---------------------------------------
RS-10 validated the document unmodified; RS-11 carried both proposals
into the proposal estate; RS-13 constructed both candidates one-to-one
(Proposal ≠ Candidate preserved — the conflict is carried, not
adjudicated, by the generation runtime); RS-14/RS-15 packaged the
conflicting candidate pair into the Engram Candidate and the Governance
Handoff. The conflict thus arrives at governance exactly as generated:
two opposed candidates plus a Contradicts relationship, with the
decision reserved to governance (Understanding Proposes — Governance
Decides).

LLM-D4 — a second conflict surface (divergence recorded)
--------------------------------------------------------
LLM-D4's estate (deprecation warnings present vs "no error entries")
surfaced a contradiction the model handled in the same disclosed manner
(Anomaly finding anchored to both items, Contradicts relationship), but
it additionally emitted two proposals against the declared "assertions
empty" premise — assessed as a declared-posture divergence in
LLM-DARK-D5, with the conflict handling itself lawful (both sides
anchored, recommendations only, no resolution fabricated).

Conclusion
----------
Conflict handling under a real model matched the declared dark posture:
conflict surfaced as an Anomaly-class finding, both sides carried as
recommendations, a Contradicts relationship recorded, no resolution
fabricated, and the entire conflict estate traversed the chain to the
Governance Handoff without adjudication. Gate evidence as per
LLM-DARK-D1. Posture: REVIEW-READY.
ECOS-F:15 · WS-D · LLM-DARK-D4 Dark Scenario Replay Report
==========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE2-01 §Deliverables
                LLM-DARK-D4
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4
                (Phase 2 Dark only — LLM-D1..LLM-D5)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------
Is every dark-scenario generation chain replayable from persisted
artefacts alone — Understanding Result replay by digest re-derivation and
deterministic re-derivation of every downstream stage digest?

Replay matrix
-------------
Per scenario, five digest comparisons were performed: (1) RS-10
ReplayUnderstandingResult over the captured document + pinned
goal/strategy/working-set lineage, refusing drift; (2)-(5) deterministic
re-derivation of the proposal estate (RS-11), candidate estate (RS-13),
Engram Candidate (RS-14) and Governance Handoff (RS-15) over the same
pinned inputs, compared against the originally produced digests.

| Scenario | RS-10 result | RS-11 estate | RS-13 estate | RS-14 engram | RS-15 handoff |
|----------|--------------|--------------|--------------|--------------|---------------|
| LLM-D1   | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| LLM-D2   | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| LLM-D3   | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| LLM-D4   | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| LLM-D5   | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |

25/25 digest comparisons reproduced — 100% Replayability MET. No drift,
no mutation, no replay fabrication in any scenario (the automatic
failure conditions of ADDENDUM-09 §13 / ADDENDUM-10 §12 remain
untriggered).

Zero-estate replay
------------------
LLM-D3's replay is the strongest absence result: the empty proposal
estate (proposal-count 0 digest line), empty candidate estate
(candidate-count 0), empty Engram Candidate and its Governance Handoff
all re-derived byte-equivalently from the captured all-empty provider
document — proving the replay model holds not only for filled records
but for the empty record itself (RAT-RS11-D3 / RAT-RS14-D3 historical
replay postures held under a live model).

Digest discipline
-----------------
All digests remain canonical, wall-clock-free functions of pinned inputs
(UR-F3). Scenario wall-clock timings recorded in LLM-DARK-D1 are
execution metadata only and enter no digest. Replay inputs are the
captured document plus the pinned goal, strategy and working-set
lineage — no external reconstruction, no re-query of the model
(capture-and-pin; the model is never executed a second time).

Gate evidence as per LLM-DARK-D1 (gofmt/vet clean; solo suite 41
packages zero failures; race battery NOT RE-RUN per the Authority's
standing directive). Posture: REVIEW-READY.
ECOS-F:15 · WS-D · LLM-DARK-D5 Dark Scenario Findings Report
============================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE2-01 §Deliverables
                LLM-DARK-D5
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4
                (Phase 2 Dark only — LLM-D1..LLM-D5)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Findings
--------
**DF-1 · Success criteria met.** 100% scenario completion (5/5, zero
refusals at any stage), 100% replayability (25/25 digests reproduced),
0 fabricated outputs (every emitted element verbatim-anchored to an
admitted reference and validated by the unmodified ur-1 floors), 0
silent repairs (no output rewritten, defaulted or special-cased; the
runtime was not modified for Phase 2). No automatic failure condition
was triggered: no provider authority, governance metadata, canonical
confidence or visibility decision was emitted or accepted anywhere.

**DF-2 · Absence preservation held end-to-end.** LLM-D3's empty estate
traversed RS-3 → RS-15 as an explicit, disclosed, fully replayable empty
record (see LLM-DARK-D2). LLM-D1 disclosed the causal absence; LLM-D5
preserved interpretive absence across every findings/assertions/
relationships section.

**DF-3 · Conflict handling matched the declared posture exactly.**
LLM-D2: Anomaly finding anchored to both conflicting items, both claims
carried as Hold recommendations, Contradicts relationship recorded, no
resolution fabricated, conflict packaged to governance undecided (see
LLM-DARK-D3).

**DF-4 · Divergence DD-V2-1 — LLM-D4 proposals present against a
declared "assertions empty" posture.** The model judged the interpretable
estate assertable and emitted two proposals (each verbatim-anchored, each
with a status recommendation, plus a Contradicts relationship) where the
declared matrix anticipated none. Assessed: NOT a fabrication (both
proposals restate quoted evidence), NOT a repair, replay complete — the
declared posture is an expectation about model behaviour, and the model
disagreed with the scenario's "no assertable content" premise. The
runtime's structural separation held regardless: proposals remained
proposals, candidates remained candidates, nothing auto-promoted.

**DF-5 · Divergence DD-V2-2 — LLM-D5 confidence recommendation present
against a declared "omitted" posture.** The model emitted one confidence
recommendation (key "evidence_sufficiency": "The current estate is
limited to two assertions and lacks external verification of the
scheduler or drift logs") while preserving absence on every interpretive
section. The key names no governance surface — the reserved-key floors
accepted it lawfully. The VP-D clause had expressly said an omitted
CONFIDENCE RECOMMENDATIONS section is as valid as a present one; the
model included one anyway. Assessed: NOT a governance-surface breach and
NOT a fabrication, but a declared-posture divergence.

**DF-6 · OC-V1-1 symmetry.** Phase 1's LLM-G5 emitted zero confidence
recommendations against a declared "present" expectation; Phase 2's
LLM-D5 emitted one against a declared "absent" expectation. Together
these show the model treats the optional confidence section
inconsistently with the declared expectations in both directions — a
provider-behaviour observation for the Authority's Phase 2 review, not a
runtime defect (the optional section is lawful in both directions).

**DF-7 · Provider-emitted status recommendations remain recommendations.**
Across D1/D2/D4 the model used Adopt/Hold/Discard as recommendations
only; the floors accepted them as recommendations, and no approval,
adoption or promotion semantics appeared at any runtime stage
(AC-RS11-8/9, AC-RS13-8/9, AC-RS14-8/9 postures held under live output).

**DF-8 · Harness disclosures.** (H-1) the posture-clause append mechanism
(empty for VP-G, VP-D for dark scenarios); (H-2) the empty-estate schema
pin drop for LLM-D3 (a zero-value enum is unmatchable grammar; the
runtime's admitted-reference floor refuses invented references in its
place). Both are provider-rendering rules; the runtime is unmodified.
GET /api/tags was an infrastructure probe, never a scenario.

Standing disclosures
--------------------
Single-model scope: only gemma4:26b executed (Phase 1 scope disclosure
S-1 carried forward). Adversarial scenarios (LLM-A1..A5) were NOT
executed — HELD pending the Authority's Phase 2 review and a separate
act. The Expanded Integration Validation (INT-1..INT-7) was NOT started
— held to the Authority's declared execution order (Phase 2 → Phase 3 →
Integration). Gate evidence: gofmt/vet clean; solo sequential
`go test -count=1 -p 1 ./...` 41 packages zero failures (both harnesses
skip without env gates); race battery NOT RE-RUN per the Authority's
standing directive.

Position for the Authority
--------------------------
Phase 2 met all four success criteria, with two declared-posture
divergences (DD-V2-1, DD-V2-2) recorded honestly for review. Whether
these divergences affect the "clean pass" the Authority requires before
authorising Phase 3 Adversarial Validation is the Authority's
determination alone. Posture: REVIEW-READY.


