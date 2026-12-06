ECOS-F:15 · WS-D · WS-D-IV-D6 End-to-End Runtime Assessment
===========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01
                WS-D-IV-D6
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01; ordered
                by AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE3-DISPOSITION-01 §6;
                directed to proceed by
                AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-DISPOSITION-01 §7
                with the QFG-1..QFG-5 gates in force
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------
Does the complete realised runtime — RS-2 Understanding Event through RS-15
Governance Handoff — behave coherently across realistic end-to-end journeys,
under the QFG-1..QFG-5 gates the FIDELITY-DISPOSITION directed into force?

Executive summary
-----------------
Yes. Ten commissioned journeys (INT-1..INT-7 with three-journey comparison
groups at INT-6 and INT-7) executed the complete chain RS-3 → RS-15 on the
deterministic local Echo posture, with:

- **10/10 journeys PASS** — every stage, every declared expectation, every
  commission integration question answered in the persisted artifacts.
- **70/70 replay checks reproduced** — provider determinism, RS-10 result
  replay, RS-11/13/14/15 digest re-derivation and full end-to-end digest
  re-derivation, bit-identical on every journey (WS-D-IV-D2).
- **50/50 QFG journey-gate results PASS** plus the two dedicated probes —
  QFG-4 precision (derived 0.8999991 vs 0.8999982, all digests distinct)
  and QFG-5 Absent ≠ 0.0 (typed-carriage contrast) (WS-D-IV-D3).
- **Zero fabrication, zero repair, zero defaulting, zero governance
  leakage** observed anywhere in the chain.

Capability matrix (what the runtime demonstrated per journey)
-------------------------------------------------------------

| Capability | Journeys demonstrating it |
|------------|---------------------------|
| Full chain RS-3 → RS-15 | all 10 |
| Selection carriage narrowing the working set (declared rules only) | INT-3, INT-6b, INT-6c |
| Multi-rule selection (first-applicable-rule-wins) | INT-3, INT-6c |
| Absent understanding confidence preserved (Absent ≠ 0.0) | INT-2, INT-6a, INT-6b, INT-6c (contrast probe in INT-2) |
| Present understanding confidence digest-bearing | INT-1 (probe), INT-3, INT-4, INT-5, INT-7a/b/c |
| Provider confidence recommendation carried as recommendation, never canonical | INT-4 (QFG-3) |
| Relationship proposals as proposals | INT-4 |
| Equal-weight conflicting evidence carried without fabricated resolution | INT-2 |
| Sparse single-item estate traverses the full chain | INT-5 |
| Cross-perspective divergence over one corpus | INT-6 group |
| Cross-lens lineage divergence over one corpus | INT-7 group |
| Near-neighbour precision through replay and generation | QFG-4 probe |

QF-OB-1 review (routed input — FIDELITY-DISPOSITION §4)
-------------------------------------------------------
QF-OB-1 recorded that the craft validator and the evaluation estate enforce
slightly different confidence acceptance boundaries. The commissioned
review question was whether the differing boundaries produce observable
runtime behaviour through INT-1..INT-7.

**Result: no observable divergence was produced by the journeys.** Every
confidence-bearing value declared or carried across all ten journeys (the
canonicals, the derived evaluations, the understanding confidences
including the present-zero contrast, and the INT-4 recommendation) conforms
to the closed confidence grammar on both surfaces, so the differing
acceptance boundaries were never exercised at their edge by the
commissioned estates. The harness probes both surfaces independently
(craft-validator admission for the crafted perspectives; evaluation-estate
acceptance for the canonical map) and both accepted every value used. This
is reported honestly: the journeys did not strain the boundary difference,
and per the FIDELITY-DISPOSITION the observation remains a validation
consistency issue with no precision, replay or digest impact — any
harmonisation remains unauthorised pending a separate Authority act. The
observation stays CARRIED.

Integration questions (commission) — answered per journey
---------------------------------------------------------
Each journey artifact records all seven answers under
`integration_questions`. In summary across the journeys:

- **Why was it selected?** Each journey is a commissioned scenario of
  AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01, declared in
  WS-D-IV-D1.
- **How was it interpreted?** Through the declared Perspective (selection
  carriage + Confidence Profile + Lens Chain) over the admitted estate, by
  the deterministic Echo posture (WS-D-UR-01 C5 — the Real-LLM hold does
  not fork the structure).
- **What meaning emerged?** Findings over quotation-only evidence in final
  selection order; equal-weight conflicts carried unresolved (INT-2);
  relationships as proposals (INT-4).
- **What proposal / candidate / Engram emerged?** One proposal per admitted
  item, one candidate per proposal, one Engram aggregating the complete
  chain — counts and digests in WS-D-IV-D3.
- **Why was governance involved?** RS-15 packaged the complete generation
  record into a Governance Handoff; the runtime decided nothing —
  governance consumes the package (Runtime ≠ Governance, structurally).

Gate evidence
-------------
- gofmt clean; `go vet ./internal/generation/` clean.
- `go test -count=1 -run TestWSDExpandedIntegrationValidation -v
  ./internal/generation/` — 10 journeys + QFG-4 probe, all PASS.
- Full solo suite `go test -count=1 -p 1 ./...` — all packages ok, zero
  failures (41-package baseline maintained).
- Race battery (`go test -race`): **NOT RE-RUN per the Authority's standing
  directive.**

Programme position
------------------
With this validation the WS-D Expanded Integration Validation is COMPLETE ·
REVIEW-READY · UNCOMMITTED:

- Foundation Layer (WS-B) — COMPLETE · ACCEPTED · PRESERVED
- Behaviour Layer (WS-C) — COMPLETE · ACCEPTED · PRESERVED
- Generation Layer (WS-D) — COMPLETE · ACCEPTED
- Real-LLM Validation (Phases 1–3) — COMPLETE · ACCEPTED
- Quantitative Fidelity Review — COMPLETE · ACCEPTED (no schema change)
- **Expanded Integration Validation (INT-1..INT-7 + QFG-1..5) — COMPLETE ·
  REVIEW-READY · UNCOMMITTED**

The runtime has now been exercised across realistic journeys, comparison
groups, absence postures, recommendation carriage and near-neighbour
precision — the practical-quality question the commission posed is answered
with executable evidence. The next governance activities are the Authority
disposition of this validation and the WS-D preservation package
(contents per session-log §147), then WS-E Behaviour Realisation.

Nothing committed; acceptance is the Authority's alone.
