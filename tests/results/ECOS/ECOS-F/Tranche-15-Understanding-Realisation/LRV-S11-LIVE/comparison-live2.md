# S11-LIVE-SCENARIO-01 · comparison.md · S11-LIVE-2 "How Does Lattice Work?"

**Derived from:** EX-L2 (parent descriptor digest `3fc6057c…`) · **Goal: pipeline accuracy verification**
**Descriptor of record:** `EX-S11-LIVE-2.yaml` — digest `afc64a4ed23d481f07204e482ad19f409dcdea24eabc48c9bf4d4a403e375082`
**Act:** AUTHORITY-ECOS-F-15-LRV-S11-LIVE-SCENARIO-01 (parent: S11-DISPOSITION-01 provisional)

## Run posture

- Provider: live LLM, `http://192.168.68.86:11434`, model `gemma4:12b`, temperature 0
- Context: `LATTICE_TEST_LLM_NUM_CTX=16384`, `LATTICE_TEST_LLM_NUM_PREDICT=8192`
- Declared salts: exec `s11-live2-exec-a1`, replay `s11-live2-replay-r1`
- Perspectives operator/reviewer/sceptic × 5 questions × 2 passes

## Method

Stage-by-stage accuracy check: generated descriptions of the understanding pipeline were aligned against the accepted chain record (RS-3 → RS-15 realisation, A1-REALISATION-01) and the descriptor/governance/replay records carried in the evidence set.

## Claim inventory and alignment (representative)

| # | Generated claim (run) | Cited evidence record(s) | Disposition |
|---|---|---|---|
| 1 | "A corpus example is declared as data, not code — identity, domain, purpose, questions, perspectives, lenses, evidence — and the harness executes Load → Validate → Digest → Bind before any runtime stage." (operator-q1) | asrt-lrv-ar-1 | TRACEABLE — matches A1-REALISATION-01 §5 verbatim in the carried record |
| 2 | "Validation is fail-closed: unknown fields are refused, never silently dropped; the digest is SHA-256 over the canonical YAML form, independent of formatting, comments or timestamp." (operator-q1, reviewer-q1) | asrt-lrv-ar-1 | TRACEABLE — descriptor-discipline record restated without invention |
| 3 | "One example run executes RS-3 → RS-15 — perspective execution, working set, weighted evaluation, lens chain, interpretive synthesis, reasoning goal, strategy, provider execution, understanding event construction, proposal estate, candidate estate, engram candidate, governance handoff." (multi-run) | asrt-lrv-ar-2 | TRACEABLE — full stage chain enumerated correctly; **no hidden stage invented** (AC-LIVE-2 checklist: "no hidden stage" satisfied) |
| 4 | "Every replayable stage is re-derived through the realised Replay twin, with the complete LRV-H1 Evidence Journal as the record of the run." (operator-q1) | asrt-lrv-ar-2, asrt-lrv-rp-1 | TRACEABLE — replay doctrine stated correctly (AC-LIVE-4) |
| 5 | "The pipeline is strictly evidence-bounded where generation stages are conditions and not records." (operator-q2) | asrt-lrv-ar-1, ch-1, lm-1 | TRACEABLE — consistent with evidence-bound generation posture |
| 6 | "Governance intake packages the generation record and decides nothing: no approval, no promotion, no adoption, no assertion." (multi-run) | asrt-lrv-gv-1, gp-1 | TRACEABLE — RS-15 boundary text restated; matches J-13 boundary of record |
| 7 | "Quote-fidelity validation occurs at the provider seam; substituted/elided classes are mechanically detected." (reviewer-q4) | asrt-lrv-qf-1 | TRACEABLE — PR-1 posture described accurately (AC-LIVE-4/5 territory) |
| 8 | "Perspective conditioning produces interpretation and confidence from declared bindings; perspectives are orthogonal." (reviewer-q3, sceptic-q3) | asrt-lrv-cf-1, cn-1, cs-1 | TRACEABLE — S6A/S10 confidence-family and interpretation records |

## Accuracy determination (scenario goal)

- **38 findings** across 15 exec runs; **0 untraceable**; **0 stage-order or stage-identity errors detected**. The enumerated chain in claim 3 matches the accepted realisation record exactly — no stage added, omitted or renamed.
- **0 "hidden stage invented"** candidates: all process descriptions resolve to RS-chain records.
- **0 governance-boundary misdescriptions** (TD-LIVE-3): RS-15 packaging/deciding separation stated correctly in every run that raised it.
- **0 replay-doctrine inaccuracies** (TD-LIVE-4): "validate the captured estate, never regenerate" posture restated consistently.
- All 13 carried evidence records were cited by at least one run: ar-1, ar-2, cf-1, ch-1, cn-1, cs-1, es-1, ex-1, gp-1, gv-1, jr-1, lm-1, qf-1, rp-1 — full-corpus carriage under generated execution.

## Verification findings relevant to this scenario

- Recovery events (exec pass): 12 runs accepted at attempt 1, 3 recovered at attempt 2; 3 gate-refused attempts (quote-fidelity). No transport-failure events in this scenario.
- Journals carry descriptor digest `afc64a…` ×15 exec + ×15 replay; declared pass salt present in every reason line; J-14 fully reproduced (0 divergence); manifests structurally byte-identical across passes with estate digests differing only under declared salt (DEC-O2 posture).

## Verdict

**S11-LIVE-2 PASSES its scenario goal.** The generated pipeline description is stage-accurate against the accepted realisation record, with no invented stages, no governance leakage and correct replay/salt doctrine.

**TD-LIVE-1 = 0 · TD-LIVE-2 = 0 · TD-LIVE-3 = 0 · TD-LIVE-4 = 0** (this scenario).
