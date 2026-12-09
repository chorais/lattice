# S11-LIVE-SCENARIO-01 · comparison.md · S11-LIVE-4 "How Does Lattice Handle Failure?"

**Derived from:** EX-L5 (parent descriptor digest `86372261…`) · **Goal: replay / recovery accuracy verification**
**Descriptor of record:** `EX-S11-LIVE-4.yaml` — digest `bca0f5f79a11d37754d9bd770c4331691a37046e9a48fcddbb5ec5979eb09a7d`
**Act:** AUTHORITY-ECOS-F-15-LRV-S11-LIVE-SCENARIO-01 (parent: S11-DISPOSITION-01 provisional)

## Run posture

- Provider: live LLM, `http://192.168.68.86:11434`, model `gemma4:12b`, temperature 0
- Context: `LATTICE_TEST_LLM_NUM_CTX=16384`, `LATTICE_TEST_LLM_NUM_PREDICT=8192`
- Declared salts: exec `s11-live4-exec-a1`, replay `s11-live4-replay-r1`
- Perspectives operator/reviewer/sceptic × 5 questions × 2 passes

## Method

Generated descriptions of failure handling were aligned statement-by-statement against the accepted recovery postures: quote-fidelity gate (PR-1), completion-signal validation (PR-3), failure-evidence preservation (PR-2), bounded retry (PR-5), execution salt (PR-4), and replay doctrine (RB-PC-1 §7).

## Claim inventory and alignment (representative)

| # | Generated claim (run) | Cited evidence record(s) | Disposition |
|---|---|---|---|
| 1 | "When generated understanding fails validation, the system initiates a mechanically governed recovery: quote-fidelity gate detects corruption, a declared execution salt perturbs the input to break deterministic failure paths, recovery is strictly bounded." (operator-q1, reviewer-q1) | asrt-lrv-qf-1, rc-1, br-1, es-1 | TRACEABLE — full recovery chain described correctly; matches the S10 EX-D2 exemplar lineage (S10-DISPOSITION-01 §5) |
| 2 | "The system architecture enforces a deterministic recovery path where failures are visible, bounded, and attributable." (reviewer-q1) | asrt-lrv-rp-1, es-1, qf-1, cs-1, br-1, fe-1, rc-1, nv-1, gv-1, lm-1 | TRACEABLE — all-attributable-variance posture (POSTURE-REVIEW-01 §9) |
| 3 | "Recovery does not introduce sampling or governance variance; every action is declared, recorded, lineage-visible." (operator-q3) | asrt-lrv-rc-1, br-1 | TRACEABLE — AC-PR-5/PR-4 posture restated |
| 4 | "The runtime never self-governs or silently resolves conflicts, even for failures that exceed the declared recovery limits." (operator-q3 summary) | asrt-lrv-gv-1, br-1 | TRACEABLE — limitation statement (lexical flag adjudicated clean) |
| 5 | "Replay validates the captured estate and never regenerates understanding." (reviewer-q2, sceptic-q1) | asrt-lrv-rp-1 | TRACEABLE — RB-PC-1-DISPOSITION-01 §7 verbatim doctrine (AC-LIVE-4 satisfied) |
| 6 | "Quote-fidelity gate runs at the RS-10 provider seam; substituted-class and elided-class defects are mechanically detectable." (reviewer-q4) | asrt-lrv-qf-1 | TRACEABLE — PR-1/PR-8 posture, TD-PR-1 determination |
| 7 | "Failed attempts remain preserved as evidence; bounded retry means first gate-passing attempt accepted, no semantic retry." (reviewer-q3) | asrt-lrv-br-1, fe-1 | TRACEABLE — PR-5/PR-2 posture, AC-PR-6 |
| 8 | "Execution salt is declared input perturbation, not provider randomness, not temperature variance, not answer shopping." (sceptic-q2) | asrt-lrv-rc-1, nv-1 | TRACEABLE — POSTURE-REVIEW-01-DISPOSITION-01 §5/§6 distinction restated exactly |

## Recovery-accuracy determination (scenario goal)

- **32 findings** across 15 exec runs; **0 untraceable**; **0 recovery-posture inaccuracies** (TD-LIVE-4 = 0): gate, salt, bounded retry, failure-evidence and replay doctrine all described within evidence.
- **No silent-correction or automatic-winner narrative appears anywhere**: every run that discussed failure described preservation and mechanical refusal, never rewriting.
- **The salt distinction is stated correctly in every run that mentioned it**: declared input-side variation, distinct from provider/sampler randomness.

## Transport and recovery events (this scenario — the richest recovery evidence of the estate)

- Exec pass: 13 runs accepted at attempt 1, 1 recovered at attempt 2, 1 at attempt 3; refusal events: 2 gate-refused (quote-fidelity) + 1 provider-refused (`journal-live4-operator-q1` attempt 1, `done_reason: "length"` — truncation at the 8192-token cap mechanically caught by completion-signal validation, truncated document preserved un-parseable as failure evidence, bounded salt recovery to a clean stop at attempt 2).
- Replay pass additionally contributes `journal-live4-replay-operator-q1` attempt 1: transport completed cleanly (`done_reason: "stop"`) but the response was provider-refused on **trigger: Anchoring** — the explanation-shape validation (PR-8) rejecting an anchor-shaped response. This demonstrates that the shape gate operates independently of transport health.
- Across the full estate this yields the complete refusal taxonomy: **28 gate-refused (quote-fidelity, PR-1), 4 length-truncations (completion-signal, PR-2/PR-3), 1 anchoring shape refusal (PR-8)** — every commissioned hardening category observed operating in a live corpus leg.

## Verdict

**S11-LIVE-4 PASSES its scenario goal.** Generated recovery explanations are accurate against the accepted postures; the estate itself demonstrates the described recovery machinery operating on genuine provider failures while remaining fully auditable.

**TD-LIVE-1 = 0 · TD-LIVE-2 = 0 · TD-LIVE-3 = 0 · TD-LIVE-4 = 0** (this scenario).
