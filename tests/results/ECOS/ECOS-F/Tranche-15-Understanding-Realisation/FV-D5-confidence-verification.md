ECOS-F:15 · Foundation Validation · FV-D5
Confidence Verification Report
=============================================

Commission: AUTHORITY-ECOS-F-15-FOUNDATION-VALIDATION-COMMISSION-01
Category:   E — Confidence Verification (DG-01 · WS-B-1 · M-B5-3)
Questions:  0.0 ≠ Absent? Authoritative copy honoured? Consumptive copy
            honoured? Confidence never decides?
Status:     COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:       2026-12-04

Verification posture
--------------------
The D13 confidence doctrine is closed (commission non-goal: no re-opening).
This report verifies its implementation posture only.

Estate inventory (all PASS, fresh run this session)
---------------------------------------------------
- internal/operator/confidence_test.go — TestMB53ConsumptiveCopy,
  TestMB53AbsentAndZero, TestMB53ReplayFidelity, TestMB53LineageReconstructable,
  TestMB53DarkDanglingEvent, TestMB53DarkSingleSource.
- internal/behaviour/confidence_test.go — TestMB53ConfidenceNeverDecides.
- internal/operator/derivedassertion_test.go — TestMB52ConfidenceAbsenceDisclosed.
- Contract carriage: FA-ENGRAM Understanding Confidence ConfidenceValue
  zero-or-one field (nil = Absent per ACM-1..6; carried "0.0" is a judgement,
  never absence per ACM-4), inserted after Derived Assertions before Provenance
  during M-B5-3; FA-UNDERSTANDING-EVENT carries the authoritative Event copy as
  one of the two post-baseline fields in the pinned 21-field contract
  (event_test.go:215-216).

Question-by-question verdict
----------------------------
Q1 · 0.0 ≠ Absent?  PASS. TestMB53AbsentAndZero pins the three-state model:
  Present · Absent · 0.0 remain distinguishable; no coercion or inference
  collapses them.
Q2 · Authoritative copy honoured?  PASS. Only the producing Event supplies the
  authoritative value; the Engram copy is runtime-consumed verbatim from that
  Event via engramUnderstandingConfidence (internal/operator/session.go) — never
  operator-supplied, never derived, never repaired (PI-1 posture, M-B5-3-F1).
Q3 · Consumptive copy honoured?  PASS. TestMB53ConsumptiveCopy verifies the
  Engram copy is derived from the Event copy; TestMB53ReplayFidelity proves
  Present remains Present, Absent remains Absent, 0.0 remains 0.0 across
  Persist → Reload → Replay with no drift; TestMB53LineageReconstructable proves
  the confidence lineage Event → Confidence → Candidate → Promotion → Replay is
  traceable from persisted records.
Q4 · Confidence never decides?  PASS (absence-proof). TestMB53ConfidenceNeverDecides
  pins the behaviour-side refusal of confidence as a governance input; no
  confidence evaluation, promotion, authorisation or governance surface exists
  anywhere in the corpus (verified by registergen -verify empty diff — no such
  field or behaviour could exist unregistered). Distinction preserved:
  Understanding Confidence ≠ Engram Confidence ≠ Producer Confidence
  Recommendation (DP-DA-G), per M-B5-3-F2.

Related disclosure
------------------
The promotion ladder is confidence-blind and carries no provider rule — this is
a disclosed, pinned posture (see FV-D10 findings register: DISCLOSED ACCEPTABLE
DIFFERENCE), consistent with D13: confidence participates, influences, proposes;
it never decides, promotes, authorises or governs.

No confidence fabrication (AC-FV-5) is evidenced by the refusal/disclosure
estates above plus the closed-register mechanical gate. No new tests were
required.
