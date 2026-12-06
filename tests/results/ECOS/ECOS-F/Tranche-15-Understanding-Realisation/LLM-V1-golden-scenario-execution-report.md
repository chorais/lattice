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
