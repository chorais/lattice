ECOS-F:15 · WS-D · WS-D-IV-D1 Scenario Catalogue
================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01
                WS-D-IV-D1
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01; ordered
                by AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE3-DISPOSITION-01 §6;
                directed to proceed by
                AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-DISPOSITION-01 §7
                with the QFG-1..QFG-5 gates in force (§5)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Commission
----------
Seven end-to-end journeys (INT-1..INT-7) over the complete realised runtime
chain RS-3 → RS-15, each answering the commission's integration questions:
why the journey was selected, how the estate was interpreted, what meaning
emerged, what proposal, candidate and Engram emerged, and why governance was
involved. All execution is deterministic and local — the Echo provider
posture (WS-D-UR-01 constraint C5); no live model is invoked and none is
required. Every journey additionally ran the five QFG gates of the
FIDELITY-DISPOSITION §5 and wrote its evidence to
`integration-validation/<journey>/summary.json`.

Harness: `internal/generation/integration_validation_test.go`
(`TestWSDExpandedIntegrationValidation`, deterministic, not env-gated).

Scenario catalogue
------------------

| Journey | Title | Estate | Selection carriage | Lens chain | Understanding confidence | Provider posture |
|---------|-------|--------|--------------------|------------|--------------------------|------------------|
| INT-1 | Technical Incident Analysis | 3 × FA-ASSERTION (asrt-incident-001..003; canonicals 0.86 / 0.75 / 0.91) | default posture | empty | present "0.86" | echo (generation-echo/v1) |
| INT-2 | Contradictory Evidence Investigation | 2 × FA-ASSERTION (asrt-export-001/002; both canonical 0.80 — equal weight, no fabricated resolution) | default posture | empty | **Absent** (QFG-5 posture, with present-zero contrast probe) | echo |
| INT-3 | Policy Interpretation | 2 × FA-ASSERTION (asrt-policy-001/002; 0.91 / 0.88) **+ 1 × FA-ENGRAM (fa-engram-iv-001)** — 3-item corpus | two-rule carriage: Include FA-ASSERTION, then Exclude FA-ENGRAM (first-applicable-rule-wins) | empty | present "0.91" | echo |
| INT-4 | Relationship Discovery | 3 × FA-ASSERTION (asrt-behaviour-001..003; 0.86 / 0.75 / 0.91) | default posture | empty | present "0.75" | relationship-echo (integration-relationship-echo/v1): 2 relationship proposals + 1 provider confidence recommendation (`evidence_sufficiency`) — recommendation semantics only, never canonical confidence (QFG-3) |
| INT-5 | Sparse Evidence Assessment | 1 × FA-ASSERTION (asrt-sparse-001; 0.75) | default posture | empty | present "0.75" | echo |
| INT-6a | Multi-Perspective Comparison — default posture | shared 4-item estate (testCorpus: asrt-alpha-001 0.86, asrt-beta-002 0.75, asrt-gamma-003 0.91, fa-engram-001 0.98) | default posture | empty | Absent | echo |
| INT-6b | Multi-Perspective Comparison — excluding perspective | same corpus | Exclude Identifier asrt-beta-002 | empty | Absent | echo |
| INT-6c | Multi-Perspective Comparison — class-scoped perspective | same corpus | two-rule carriage: Include FA-ASSERTION, then Exclude FA-ENGRAM | empty | Absent | echo |
| INT-7a | Multi-Lens Comparison — empty chain | shared 3-item estate (asrt-chain-001..003; 0.86 / 0.75 / 0.91) | default posture | empty chain | present "0.86" | echo |
| INT-7b | Multi-Lens Comparison — single elevate lens | same corpus | default posture | lens-iv-elevate (Interpretive Weight · FA-ASSERTION · Elevated) | present "0.86" | echo |
| INT-7c | Multi-Lens Comparison — elevate and diminish chain | same corpus | default posture | lens-iv-elevate + lens-iv-diminish (Interpretive Weight · asrt-chain-003 · Diminished) | present "0.86" | echo |

Comparison groups
-----------------
INT-6 and INT-7 are comparison groups: three journeys each over a
deliberately shared estate, per the commission — "Same corpus. Different
Perspectives. Different Working Sets. Different Proposals." (INT-6) and
"Same corpus. Same Perspective. Different Lens Chains. Different Proposals."
(INT-7). Group-level evidence is filed as `integration-validation/int-6/comparison.json`
and `integration-validation/int-7/comparison.json` and analysed in
WS-D-IV-D4 and WS-D-IV-D5 respectively.

Declared-posture correction (disclosed)
---------------------------------------
The initially declared INT-3 / INT-6c posture (a lone Include FA-ASSERTION
rule) does **not** narrow the working set: under the ratified IWS-1 default
posture, items no rule decided are carried unmodified — Include never
excludes. The harness was corrected to declare the two-rule carriage
(Include FA-ASSERTION, Exclude FA-ENGRAM) so that the declared rules do the
excluding, exactly as the journeys' expectations state: the engram corpus
item is excluded by the declared rule, never by the runtime. This is
disclosed as a scenario-declaration correction, not a runtime defect — the
runtime behaved correctly throughout (perspective influences selection,
never creates it; DG-06 DP-P2).

Supplementary probes
--------------------
- **QFG-4 precision probe** (`qfg4-precision-probe/precision-probe.json`):
  two full chains over near-neighbour canonicals 0.999999 vs 0.999998 under
  a Confidence Profile weight of 0.9 — derived evaluations 0.8999991 vs
  0.8999982, all digests distinct, each chain replaying bit-identically.
- **QFG-5 present-zero contrast probe** (inside INT-2's gate evidence): a
  companion chain carrying understanding confidence "0.0" produces a
  distinct Engram digest from the Absent chain — Absent ≠ 0.0 by the typed
  carriage (ACM-4).

Position
--------
Ten journeys declared, ten journeys executed, zero failures. Every journey
answered all seven commission questions in its artifact. Nothing committed;
acceptance is the Authority's alone.
