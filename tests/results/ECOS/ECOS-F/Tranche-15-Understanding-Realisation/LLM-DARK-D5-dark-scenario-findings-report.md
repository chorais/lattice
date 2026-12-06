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
