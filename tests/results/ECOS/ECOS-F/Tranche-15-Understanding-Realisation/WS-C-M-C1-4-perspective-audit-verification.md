ECOS-F:15 · WS-C · M-C1-4 Deliverable D2 — Perspective Audit Verification Report
Perspective Replay & Audit — Audit Verification (WS-C-M4-D2)
=====================================================

Milestone: M-C1-4 Perspective Replay & Audit
Workstream: WS-C Perspective Execution Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01
Addenda:       ADDENDUM-01 · ADDENDUM-02 · ADDENDUM-03 · ADDENDUM-04 ·
               ADDENDUM-06 (M-C1-4 commission)
Scope posture: ADDENDUM-06 §2 — validation of the realised WS-C stages under
               replay and audit conditions; NO new selection behaviour, NO
               new confidence behaviour, NO new runtime stages
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

D2 — Audit verification findings
--------------------------------

Audit chain reconstruction (G5):
  The ADDENDUM-06 §6 Perspective Audit Matrix is constructed over three
  postures — a weighted+selection perspective, a profile-less perspective
  and an explicit-None evaluation — and every row is complete: perspective
  identity and version, Requested By, Executed By, provider designation, the
  working-set outcome, the weighting outcome and the replay outcome. The
  lineage chain reconstructs in BOTH the original and the replayed runs:
  execution digest == working-set PerspectiveExecutionDigest == evaluation
  PerspectiveExecutionDigest, and working-set digest == evaluation
  WorkingSetDigest.

Attribution audit (G5, G1, I3):
  Every audited execution carries the full DP-ID-E attribution (Requested
  By / Executed By — no anonymous execution), the DP-ID-C provider
  designation (provenance, never authority) and the mandatory knowledge-state
  replay pin — onto the execution, the working set, the evaluation and all
  three ReplayPin surfaces. Attribution is part of the replay identity: a
  different requester yields a different execution digest (I3) — replay
  cannot silently re-attribute.

Bounded audit (F1–F5):
  The audit surface refuses fabrication, mutation, rewrite, knowledge
  creation and governance bypass — every refusal is typed ET-1 (or the ET-2
  explicit degradation for a missing perspective) and every refusal test
  additionally asserts the execution estate is untouched.

D5 — Perspective Explanation Audit (carried in-receipt, WS-B-3 precedent)
-------------------------------------------------------------------------
The explanation surfaces reconstruct the behaviour from persisted records
alone — B14-Q5 answered without external reconstruction (G4):

Selection explanation (WS-C-M2-D4 surface, re-audited under replay):
  | Item (declared order)      | Included | Influence | Explanation (verbatim row text asserted by G4) |
  |----------------------------|----------|-----------|------------------------------------------------|
  | asrt-alpha-001 (FA-ASSERTION) | yes   | None      | "included by the default selection posture — no Perspective rule decided this item" |
  | asrt-beta-002 (FA-ASSERTION)  | no    | exclude   | "absent — excluded by Perspective selection rule 1 (Identifier=asrt-beta-002); the record itself is untouched in the corpus" |
  | asrt-gamma-003 (FA-ASSERTION) | yes   | None      | "included by the default selection posture — no Perspective rule decided this item" |
  | fa-engram-001 (FA-ENGRAM)     | yes   | None      | "included by the default selection posture — no Perspective rule decided this item" |

  The matrix is byte-equal across the replay runs and every row carries a
  non-empty explanation — both inclusions and exclusions are explained.

Confidence explanation (WS-C-M3-D4 surface, re-audited under replay):
  | Item (declared order)      | Evaluated | Canonical | Weight | Derived | Explanation (asserted) |
  |----------------------------|-----------|-----------|--------|---------|------------------------|
  | asrt-alpha-001             | yes       | 0.86      | 0.8    | 0.688   | "weighted by Perspective confidence profile rule 1 (weight 0.8): derived evaluation = canonical 0.86 × 0.8 = 0.688 (action-scoped derivation; canonical confidence unchanged — ADDENDUM-04 §2)" |
  | asrt-beta-002              | no        | —         | —      | —       | "not evaluated — excluded by selection; the declared corpus member is outside the admitted working set and confidence weighting is not applied (IWS-3)" |
  | asrt-gamma-003             | yes       | 0.91      | 1 (unweighted) | 0.91 | "no profile rule matched — the canonical confidence 0.91 is carried unweighted (weight 1; profile absence is never inferred into influence — DP-P6)" |
  | fa-engram-001              | yes       | 0.98      | 1 (unweighted) | 0.98 | "no profile rule matched — … (DP-P6)" |

  The derivation recomputes exactly from the row values alone (M-C1-3 G4
  posture, re-verified under replay).

Explicit-None explanation audit (D1):
  Every evaluation row discloses "explicit-None posture — no Perspective
  executed; the canonical confidence … is carried unweighted and canonical
  ordering is retained (DG-06 DP-P9; ADDENDUM-04 §9 D1)"; every selection
  row carries the DispositionExplicitNone disposition and the
  explicit-None default-selection-posture explanation. The honest posture is
  preserved through replay — nothing substituted, nothing fabricated.

ADDENDUM-06 §6 Perspective Audit Matrix (as constructed by G5)
--------------------------------------------------------------
| Perspective | Requested By | Executed By | Provider | Working Set Outcome | Weighting Outcome | Replay Outcome |
|-------------|--------------|-------------|----------|---------------------|-------------------|----------------|
| fa-perspective-c14-g5-weighted v1 | requested-by | executed-by | test-provider | 3 of 4 corpus items admitted (asrt-beta-002 excluded) | weighted — Perspective confidence profile applied (action-scoped derivation) | reproduced — execution, working-set and evaluation digests equal across replay |
| fa-perspective-c14-g5-plain v1    | requested-by | executed-by | test-provider | 4 of 4 corpus items admitted (default posture) | unweighted — no profile declared (DP-P6: profile absence is never inferred into influence) | reproduced — unweighted evaluation deterministic over the persisted record |
| explicit-None (no Perspective executed) | requested-by | executed-by | test-provider | explicit-None disclosed — the declared visible corpus is carried unmodified | unweighted — explicit-None posture; canonical confidence carried unweighted | reproduced — working-set and evaluation digests equal across replay |

  Every field of every row is complete (asserted by the test); the lineage
  chain reconstructs in both runs (asserted per run).

Audit refusal estate (F1–F5, typed outcomes)
--------------------------------------------
| Refusal surface | Test | Typed outcome | Estate untouched |
|-----------------|------|---------------|------------------|
| Replay fabrication — missing perspective | F1 | ET-2 explicit degradation (nothing substituted) | yes |
| Replay fabrication — cross-perspective evaluation | F1 | ET-1 lineage (RS-3 → RS-4 → evaluation) | yes |
| Replay fabrication — fabricated execution lineage on the working set | F1 | ET-1 lineage | yes |
| Replay mutation — mutated execution digest | F2 | ET-1 lineage | yes |
| Replay mutation — locator-bearing corpus linkage | F2 | ET-1 INV-8-20 | yes |
| Confidence rewrite — locator-bearing canonical input | F3 | ET-1 INV-8-20 | yes |
| Confidence rewrite — duplicated canonical basis | F3 | ET-1 (one basis per item) | yes |
| Confidence rewrite — input outside the admitted set | F3 | ET-1 (IWS-2) | yes |
| Confidence rewrite — mutated canonical value | F3 | disclosed by divergence (different CanonicalInputsDigest + evaluation digest) — never absorbed | yes |
| Replay creates knowledge — full replay battery | F4 | no FA-ENGRAM, no FA-UNDERSTANDING-EVENT fabricated; perspective estate unchanged | yes |
| Replay bypasses governance — non-Active (Superseded) execution | F5 | ET-1 governance floor (ADR-0121 D-9); historical context retained for audit | yes |
| Replay bypasses governance — PC-2 reserved directive (visibility expansion) | F5 | ET-1 at the earliest boundary (Validate / Load floor) | yes |

Gates
-----
  gofmt -l .                        PASS (only the 2 baseline flags)
  go vet ./...                      PASS (clean)
  go test ./...                     PASS (run SOLO — environmental posture
                                    disclosed per precedent)
  go test -race ./...               PASS (full)
  registergen -verify               PASS (empty diff — register stays
                                    revision 18)
  behaviourgen -verify              PASS (empty diff, 0 orphans)
  TestDM9 (tests/)                  PASS (all six DM-9 protections verified)

Disclosures
-----------
  1. ADDENDUM-05 was not issued for WS-C (04 → 06) — the Authority's act
     numbering; disclosed in session-log §112 and INDEX refresh 274.
  2. All audit-matrix row text in this report mirrors the verbatim
     explanation strings asserted by the test estate; the estate pins the
     substrings, the report pins the structure.
  3. ZERO production code changes — the audit surfaces audited here are the
     realised M-C1-1..M-C1-3 surfaces (SelectionMatrix, ExplanationMatrix,
     ReplayPin × 3), re-verified under replay and audit conditions per
     ADDENDUM-06 §2.

Status: D2 COMPLETE · REVIEW-READY. The M-C1-4 disposition remains the
Authority's act — not drafted or self-issued here.
