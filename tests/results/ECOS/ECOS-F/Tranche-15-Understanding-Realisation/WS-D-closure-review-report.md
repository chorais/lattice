# WS-D Understanding Generation Realisation Closure Review Report

**Review:** AUTHORITY-ECOS-F-15-WS-D-CLOSURE-REVIEW-01 (COMMISSIONED — Generation Layer Review)
**Programme:** ECOS (ECOS-ecosystem-expansion) · Tranche ECOS-F:15 — Understanding Realisation
**Executor:** Fugue executor session (evidence-driven review activity only)
**Status:** EXECUTED · REVIEW-READY — disposition reserved to the ECOS Authority
**Date:** 2026-12-05
**Supersedes:** the RS15-DISPOSITION §10 preparation draft of this review (same evidence estate, restructured to the commissioned deliverable set)

> This report is review activity under the commissioned closure review. It
> grants no authority, closes nothing, and determines nothing. The Authority
> alone may accept or refuse the recommendation in DR-D5. Separately: the
> Real-LLM hold position is governed by AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01
> (received after this review's commission); the Option B recommendation in
> `WS-D-LLM-validation-readiness-review.md` remains advisory.

## 0. Review Inputs (Required Inputs — verified)

All WS-D authority acts filed verbatim in
`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/`:

| Commission §3 Required Input | Status | Evidence |
|---|---|---|
| WS-D-UR-01 | APPROVED · fixed input | `AUTHORITY-ECOS-F-15-WS-D-UR-01-DISPOSITION-01.md` (PASS; nine-section contract adopted; PD-1..PD-5 + UR-1..UR-4 mandatory preconditions); report `WS-D-UR-01-understanding-result-structure-review.md` |
| RS-7 Acceptance | COMPLETE · ACCEPTED | `AUTHORITY-ECOS-F-15-WS-D-RS7-RS8-DISPOSITION-01.md` §2 (AC-D-1); report `WS-D-RS7-RS8-goal-strategy-resolution-verification.md` |
| RS-8 Acceptance | COMPLETE · ACCEPTED | RS7-RS8-DISPOSITION-01 §2 (AC-D-2) |
| RS-9 Acceptance | COMPLETE · ACCEPTED | `AUTHORITY-ECOS-F-15-WS-D-RS9-RS10-DISPOSITION-01.md` §2 (AC-D-3); report `WS-D-RS9-RS10-provider-execution-understanding-result-verification.md` |
| RS-10 Acceptance | COMPLETE · ACCEPTED | RS9-RS10-DISPOSITION-01 §2 (AC-D-4); §3 RS-10 Golden Verification PASS |
| RS-11 Acceptance | COMPLETE · ACCEPTED | `AUTHORITY-ECOS-F-15-WS-D-RS11-DISPOSITION-01.md` (PASS; AC-RS11-1..10); report `WS-D-RS11-proposal-generation-verification.md` |
| RS-13 Acceptance | COMPLETE · ACCEPTED | `AUTHORITY-ECOS-F-15-WS-D-RS13-DISPOSITION-01.md` (PASS; Gates A–E; AC-RS13-1..10); report `WS-D-RS13-candidate-construction-verification.md` |
| RS-14 Acceptance | COMPLETE · ACCEPTED | `AUTHORITY-ECOS-F-15-WS-D-RS14-DISPOSITION-01.md` (PASS; Gates A–E; AC-RS14-1..12); report `WS-D-RS14-engram-candidate-construction-verification.md` |
| RS-15 Acceptance | COMPLETE · ACCEPTED | `AUTHORITY-ECOS-F-15-WS-D-RS15-DISPOSITION-01.md` (PASS; Gates A–E; AC-RS15-1..12); report `WS-D-RS15-governance-handoff-verification.md` |
| Real-LLM Readiness Review | EXECUTED · REVIEW-READY | `WS-D-LLM-validation-readiness-review.md` + `WS-D-LLM-validation-prompts.md` (WS-D-LLM-D1..D6 complete; D6 recommends Option B — advisory) |

Governing acts: AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01 with addendum chain
01 → 03 → 04 → 05 → 06 → 07 → 08 → 09 → 10. ADDENDUM-02 was not issued and
the RS-12 runtime-stage numbering is unpopulated — both gaps disclosed,
standing, **no inference**. Excluded concerns per commission §1 (Real-LLM
Validation · Governance Decisions · Maturity · Re-Evaluation) are not
assessed here.

Fresh gate evidence (this execution, 2026-12-05, lattice estate):

| Gate | Result |
|---|---|
| `gofmt -l internal/generation tests` | clean |
| `go vet ./...` | clean |
| `go test -count=1 ./internal/generation/` | PASS (111 pinned tests) |
| `go test -count=1 -p 1 ./...` (solo sequential) | PASS (41 packages, zero failures) |
| `go run ./cmd/registergen -verify` | PASS (empty diff — register revision 18 held) |
| `go run ./cmd/behaviourgen -verify` | PASS (empty diff, 0 orphans) |
| `go test -race -p 1 ./...` | **NOT RE-RUN — stands per the Authority's standing directive** |

## DR-D1 — Generation Capability Matrix

Upstream runtime stages consumed as fixed inputs, not re-implemented:
RS-2 Understanding Event · RS-3 Perspective Execution · RS-4 Initial Working
Set · RS-5 Lens Chain Execution · RS-6 Initial Interpretive Synthesis —
delivered by WS-C (COMPLETE · ACCEPTED · PRESERVED under
AUTHORITY-ECOS-F-15-WS-C-PRESERVATION-01; lattice commit `2c89bc6` and chorais
commit `e272e4d9`, both `ECOS-F-15 WS-C behaviour layer realised`, refresh 289).

WS-D generation stages against commission §5 closure criteria (all citations
`chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/`):

| # | Stage | Closure criterion | Posture | Realisation evidence |
|---|---|---|---|---|
| RS-7 | Reasoning Goal Resolution | Reasoning Goal = Realised | **Realised** | RS7-RS8-DISPOSITION-01 §2 (AC-D-1 SATISFIED — generated, attributed, replayable, explainable) · §3 RAT-D-G1 PASS |
| RS-8 | Understanding Strategy Resolution | Strategy = Realised | **Realised** | RS7-RS8-DISPOSITION-01 §2 (AC-D-2 SATISFIED — resolved, attributed, replayable, auditable) · §3 RAT-D-G2 PASS |
| RS-9 | Provider Execution | Provider Execution = Realised | **Realised** | RS9-RS10-DISPOSITION-01 §2 (AC-D-3 SATISFIED — provider identity/version/posture, deterministic execution, no provider authority) · §3 RAT-D-G3 PASS |
| RS-10 | Understanding Result | Understanding Result = Realised | **Realised** | RS9-RS10-DISPOSITION-01 §2 (AC-D-4 SATISFIED — conforms to approved WS-D-UR-01 nine-section structure; §3 RS-10 Golden Verification PASS) |
| RS-11 | Derived Assertion Proposal Generation | Proposal Generation = Realised | **Realised** | RS11-DISPOSITION-01 §2 (AC-RS11-1..10 all SATISFIED; Golden/Dark/Failure/Integration suites PASS) |
| RS-13 | Derived Assertion Candidate Construction | Candidate Construction = Realised | **Realised** | RS13-DISPOSITION-01 §2 (Gates A–E PASS) · §3 (AC-RS13-1..10 all SATISFIED) · §4 (all suites PASS) |
| RS-14 | Engram Candidate Construction | Engram Candidate Construction = Realised | **Realised** | RS14-DISPOSITION-01 §2 (Gates A–E PASS) · §3 (AC-RS14-1..12 all SATISFIED) · §4 (all suites PASS) |
| RS-15 | Governance Handoff | Governance Handoff = Realised | **Realised** | RS15-DISPOSITION-01 §2 (Gates A–E PASS) · §3 (AC-RS15-1..12 all SATISFIED) · §4 (all suites PASS) |

Matrix result: **all eight commission §5 closure criteria hold — every
generation stage Realised.**

Commission §7 success criteria (AC-D-1..15) — all SATISFIED, mapped:

| Criterion | Posture | Evidence |
|---|---|---|
| AC-D-1 Reasoning Goal Resolution operational | SATISFIED | RS7-RS8-DISPOSITION-01 §2 |
| AC-D-2 Understanding Strategy Resolution operational | SATISFIED | RS7-RS8-DISPOSITION-01 §2 |
| AC-D-3 Provider Execution operational | SATISFIED | RS9-RS10-DISPOSITION-01 §2 |
| AC-D-4 Understanding Results operational | SATISFIED | RS9-RS10-DISPOSITION-01 §2 |
| AC-D-5 Proposal generation operational | SATISFIED | RS11-DISPOSITION-01 §2 (AC-RS11-1) |
| AC-D-6 Candidate generation operational | SATISFIED | RS13-DISPOSITION-01 §3 (AC-RS13-1, AC-RS13-6) |
| AC-D-7 Engram Candidate generation operational | SATISFIED | RS14-DISPOSITION-01 §3 (AC-RS14-1, AC-RS14-6) |
| AC-D-8 Governance Handoff operational | SATISFIED | RS15-DISPOSITION-01 §3 (AC-RS15-1) |
| AC-D-9 Generation replayable | SATISFIED | Replay suites PASS at every stage; deterministic no-wall-clock byte-identical posture (RS910-F3, RS78-F2, RS13-F4, RS14-F4) |
| AC-D-10 Generation attributable | SATISFIED | RS9-RS10-DISPOSITION-01 §2 (AC-D-10); DG-08 lineage chain throughout (AC-RS11-3, AC-RS13-3, AC-RS14-3, AC-RS15-3) |
| AC-D-11 Generation explainable | SATISFIED | RS9-RS10-DISPOSITION-01 §2 (AC-D-11); AC-RS14-11 full explainability |
| AC-D-12 Proposal ≠ Candidate ≠ Assertion preserved | SATISFIED | Structural enforcement (RS11-F2, RS13-F1/F2 ACCEPTED; RAT-RS11-F2/F3/F4, RAT-RS13-F2/F3, RAT-RS14-F2/F3, RAT-RS15-F3 all PASS) |
| AC-D-13 Provider ≠ Authority preserved | SATISFIED | Reserved-governance-key refusal model (RAT-D-F1 PASS; RAT-RS11-F5, RAT-RS13-F4, RAT-RS14-F6, RAT-RS15-F6 all PASS) |
| AC-D-14 No governance bypass exists | SATISFIED | Gate E PASS at RS-13, RS-14, RS-15; runtime/governance separation structurally enforced (RS15-F2) |
| AC-D-15 No replay fabrication exists | SATISFIED | Replay fabrication floors at every stage (RAT-RS11 failure suite, RAT-RS13-F5, RAT-RS14-F5, RAT-RS15-F5 all PASS) |

Disclosures (standing, no inference): **RS-12 numbering gap** (no RS-12 stage
exists in the runtime); **RS-16 remains the governance boundary** — outside
the runtime, per Commission §2; **conditions, not records** — every generation
stage produces runtime conditions, no new record class introduced (RS11-F3,
RS13-F3, RS14-F3, RS910-F3 all ACCEPTED).

## DR-D2 — Generation Chain Matrix

**Fixed inputs consumed — no closed determination reopened:**

| Dependency | Posture | Evidence |
|---|---|---|
| DG-01..DG-10 | CLOSED | WS-B closure review BR-D2 (ten of ten CLOSED); WS-B-1..WS-B-5 dispositions |
| WS-B Foundation Layer | COMPLETE · ACCEPTED · PRESERVED | WS-B preservation acts; Foundation Validation PASS (FV-D1..FV-D10) |
| WS-C Behaviour Layer | COMPLETE · ACCEPTED · PRESERVED | WS-C Preservation Package executed (refresh 289; lattice `2c89bc6`, chorais `e272e4d9`) |
| WS-D-UR-01 Understanding Result structure | APPROVED · fixed input | UR-01-DISPOSITION-01 §7 (fixed input for RS-7 onward) |

**Commission §4 acceptance criteria against the chain:**

| Criterion | Posture | Evidence |
|---|---|---|
| AC-DR-1 Generation chain complete | SATISFIED | Provider Output → Understanding Result → Proposal → Candidate → Engram Candidate → Governance Handoff realised end-to-end: RAT-RS11-I1..I5 PASS · RAT-RS13-I1..I6 PASS · RAT-RS14-I1..I6 PASS · **RAT-RS15-I6 (Event → Goal → Strategy → Result → Proposal → Candidate → Engram Candidate → Governance Handoff) PASS** |
| AC-DR-2 Replay chain complete | SATISFIED | Replay suites PASS at every stage; historical replay equivalent (RAT-RS11-D4, RAT-RS13-D3, RAT-RS14-D3, RAT-RS15-D3); RAT-RS13-I5 / RAT-RS14-I3 replay-through-chain PASS |
| AC-DR-3 Audit chain complete | SATISFIED | Audit reconstruction from persisted artefacts alone at every stage (AC-RS11-5, AC-RS13-5, AC-RS14-5, AC-RS15-5); end-to-end audit chains RAT-RS11-I5 · RAT-RS14-I6 · RAT-RS15-I6 PASS |
| AC-DR-4 Proposal ≠ Candidate ≠ Assertion preserved | SATISFIED | Structural (RS11-F2, RS13-F1/F2 ACCEPTED); self-promotion and automatic assertion creation refused (RAT-RS11-F2/F3/F4 · RAT-RS13-F2/F3 · RAT-RS14-F2/F3 · RAT-RS15-F3 all PASS) |
| AC-DR-5 Provider ≠ Authority preserved | SATISFIED | Reserved-governance-key refusal model (RAT-D-F1 PASS); provider authority leakage refused (RAT-RS11-F5 · RAT-RS13-F4 · RAT-RS14-F6 · RAT-RS15-F6 all PASS) |
| AC-DR-6 Governance boundary preserved | SATISFIED | Gate E PASS at RS-13, RS-14, RS-15; no approval/promotion/adoption/assertion semantics in the runtime (RS15-F2 ACCEPTED) |
| AC-DR-7 No replay fabrication exists | SATISFIED | Replay fabrication refused at every stage (RAT-RS11 failure suite · RAT-RS13-F5 · RAT-RS14-F5 · RAT-RS15-F5 all PASS); no replay mutation observed in any disposition |
| AC-DR-8 Governance consumes the package without reconstruction | SATISFIED | AC-RS15-12 SATISFIED; RS15-F3 Handoff Sufficiency ACCEPTED — governance requires no external runtime context |

**No re-derivation** occurs anywhere in the chain (ADDENDUM-08 §4 prohibition
honoured; RS14-F1 Engram Candidate Completeness ACCEPTED — full aggregation
without re-derivation).

## DR-D3 — Outstanding Concerns Register

No unresolved **generation blocker** identified. Recorded open items, all
non-blocking for the closure recommendation, with routing:

| # | Item | Class | Status | Routing |
|---|---|---|---|---|
| OC-D-1 | Real-LLM hold — PARTIALLY LIFTED by AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden only; LLM-D1..D5 · A1..A5 remain held) | Governance decision | Authority-controlled under the hold-lift act; Phase 2 requires a separate act | ECOS Authority |
| OC-D-2 | WS-D preservation — every WS-D disposition routes its artefacts into the future WS-D Understanding Generation Preservation Package | Preservation debt | PENDING — records act, not implementation debt | Next preservation grant |
| OC-D-3 | Standing invariants — Proposal ≠ Candidate ≠ Assertion; Provider ≠ Authority; Understanding Proposes / Governance Decides; no-re-derivation rule | Standing doctrine | IN FORCE — must not be silently altered by future work | Standing |
| OC-D-4 | Register revision 18 in force | Standing rule | IN FORCE — no new contract classes/mechanisms without separate act | Standing |
| OC-D-5 | Uncommitted estate — all WS-D implementation (`internal/generation/`), verification reports, readiness review, prompt corpus and chorais propagation records (§§127–143, INDEX to refresh 305) ride UNCOMMITTED | Records posture | DISCLOSED — rides the next preservation grant | Next preservation grant |
| OC-D-6 | RS-12 numbering gap + absent ADDENDUM-02 | Disclosed gaps | DISCLOSED · standing — no inference | Standing |
| OC-D-7 | RS-16 governance boundary — outside the runtime; its realisation is not a WS-D deliverable | Boundary posture | DISCLOSED · standing | Governance-side workstream |

## DR-D4 — WS-D Closure Assessment

**DR-1 — Did WS-D realise the generation half of the runtime?** YES. All
eight generation stages (RS-7, RS-8, RS-9, RS-10, RS-11, RS-13, RS-14,
RS-15) are COMPLETE · ACCEPTED and Realised (DR-D1); all eight commission §5
closure criteria hold.

**DR-2 — Can the runtime answer *What does this mean?* through executable
evidence?** YES. The chain Provider Output → Understanding Result → Proposal
→ Candidate → Engram Candidate → Governance Handoff is implemented and
verified end-to-end (RAT-RS15-I6 PASS); the runtime produces attributable,
replayable, auditable Understanding Results conforming to the approved
WS-D-UR-01 nine-section structure (RS9-RS10-DISPOSITION-01 §2; RS10-F2
ACCEPTED).

**DR-3 — Can generated understanding be replayed?** YES. Replay suites PASS
at every stage; replay is deterministic under pinned inputs, byte-identical
where pinned, and refuses drift and fabrication (AC-DR-2, AC-DR-7).

**DR-4 — Can generated understanding be audited?** YES. Audit reconstruction
succeeds from persisted artefacts alone at every stage, with end-to-end audit
chains through the Engram Candidate and Governance Handoff (AC-DR-3;
RAT-RS11-I5 · RAT-RS14-I6 · RAT-RS15-I6 PASS).

**DR-5 — Can governance consume generated understanding without
reconstruction?** YES. AC-RS15-12 SATISFIED; RS15-F3 Handoff Sufficiency
ACCEPTED — governance receives the complete generation record with no hidden
lineage and requires no external runtime context (AC-DR-8).

**DR-6 — Do any unresolved generation blockers remain?** NO generation
blocker (DR-D3). OC-D-1..OC-D-7 are governance decisions, standing doctrine
and records acts — none is implementation debt.

Commission §6 acceptance criteria AC-DR-1..8: all SATISFIED (DR-D2).
Commission §5 closure criteria: all hold (DR-D1). No automatic failure
condition (ADDENDUM-07 §7, ADDENDUM-10 §12) was ever triggered; the runtime
stayed within its authority at every stage — no self-promotion, no assertion
creation, no governance semantics, no provider authority, no replay
fabrication.

Assessment: **WS-D may be recommended for formal closure.**

## DR-D5 — Authority Recommendation

**RECOMMENDATION: CLOSE WS-D.**

Basis: the eight commission §5 closure criteria all hold (DR-D1); the
commission §6 acceptance criteria AC-DR-1..8 are all SATISFIED (DR-D2); and
no unresolved generation blocker remains (DR-D3, DR-D4 DR-6).

Recommended closure sequence for the Authority:

1. **Disposition this closure review** (Authority act — disposition
   reserved).
2. **Phase 1 Golden Scenario Validation** under
   AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (preconditions satisfied: WS-D-LLM-D1..D5 complete; this closure review executed) — evidence only;
   Phase 2 requires a separate act.
3. **WS-D Understanding Generation Preservation Package** — commit lattice
   implementation, tests, verification reports, readiness review, prompt
   corpus and the chorais propagation records under an explicit grant
   carrying a commit message and approved refresh number (per the
   preservation-alignment sections of every WS-D disposition).

This recommendation is advisory. The determination, closure and preservation
of WS-D remain reserved to the ECOS Authority.
