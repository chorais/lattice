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
