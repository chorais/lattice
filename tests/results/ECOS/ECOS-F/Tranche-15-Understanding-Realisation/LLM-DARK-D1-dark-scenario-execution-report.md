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
