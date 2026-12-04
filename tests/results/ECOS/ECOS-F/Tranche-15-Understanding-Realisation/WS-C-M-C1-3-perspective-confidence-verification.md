ECOS-F:15 · WS-C · M-C1-3 Milestone Receipt
Perspective Confidence — Perspective Confidence Application
=============================================

Milestone: M-C1-3 Perspective Confidence Application
Workstream: WS-C Perspective Execution Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01
Addenda:       ADDENDUM-01 (milestone acceptance gates) · ADDENDUM-02
               (verification test matrix) · ADDENDUM-03 (M-C1-2 commission)
               · ADDENDUM-04 (M-C1-3 commission)
Runtime stage: DG-10 RS-3 → RS-4 → evaluation (owner WS-C-1)
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Milestone posture
-----------------
M-C1-2 demonstrated that a Perspective influences selection; M-C1-3
demonstrates that a Perspective influences evaluation (ADDENDUM-04 §14). The
milestone realises Perspective Confidence Profiles, Perspective-Weighted
Evaluation and Action-Scoped Confidence Derivation while preserving
Canonical Confidence unchanged: confidence participates, confidence
influences, confidence proposes, confidence never decides (DG-01 D13).
Weighting is an action-scoped derivation over the declared canonical bases —
never a stored-confidence mutation (DG-06 DP-P6).

  The working set may change. The evaluation order may change.
  The canonical confidence may not.

Implementation estate (all UNCOMMITTED, riding the next preservation grant):

  internal/perspective/confidence.go
      The evaluation stage: ProfileRule / ConfidenceProfile carriage ("Confidence
      Profile" Configuration key, closed surface {Class, Identifier, Weight});
      first-applicable-rule-wins weighting over the admitted working set;
      CanonicalConfidence / EvaluatedItem / ConfidenceExplanation /
      WeightedEvaluation + ExplanationMatrix() (deliverable WS-C-M3-D4) +
      ReplayPin() (deliverable WS-C-M3-D3); EvaluateWorkingSet(); exact
      fixed-point decimal handling (parseConfidenceDecimal / renderDerived);
      canonical input validation and digests (PC-3).
  internal/perspective/invoke.go
      The PC-2 reserved-token floor refined under ADDENDUM-04 review: the
      "confidence" token remains ACTIVE and the exact normalised
      "Confidence Profile" carriage key alone is exempt in Configuration
      (mc13ProfileExemption); the profile carriage is parsed at invoke
      (fail closed at the earliest boundary); Execution gained the additive
      WeightingPresent disclosure (profile != nil) — the M-C1-1 digest line
      "weighting-present" already existed, so the digest contract is
      unchanged (verified below by the carried M-C1-1 battery).
  internal/perspective/runtime.go
      The same exempt scan applied at the Validate / Load boundary — the
      floor refinement is enforced at BOTH boundaries, so a profile-bearing
      perspective loads and every other confidence-named key is still
      refused typed at Load.
  internal/perspective/workingset.go
      The Weight-refusal message updated to cite the M-C1-3 profile carriage
      posture (weighting is realised through the profile carriage, not as a
      selection effect — see disclosure D6).
  internal/perspective/confidence_test.go
      The full RAT-C1-3 matrix (all 19 mandated tests) plus the carriage and
      input boundary pin suite — 20 tests, all PASS.
  internal/perspective/workingset_test.go
      The M-C1-2 Weight pin renamed to its M-C1-3 posture
      (TestRATC12WeightEffectRefusedProfileCarriage) — the refusal stands,
      now citing the realised profile carriage.

Doctrine consumed as fixed (no closed DG determination reopened):

  DG-01  D13 (confidence participates / influences / proposes / never
         decides — verbatim spelling per the Authority act)
  DG-06  DP-P6 (action-scoped confidence), DP-P9 (explicit None first-class),
         DP-P8, PC-1..PC-3
  DG-08  DP-ID-A declared identity, DP-ID-C provider provenance never
         authority, DP-ID-E mandatory requester/executor attribution
  DG-09  visibility consumed, never determined
  DG-10  runtime mapping — RS-3 → RS-4 → evaluation, owner WS-C-1
  ADR-0121  D-2 perspective data model, D-9 governance-released lifecycle
  ADR-0123  D-6 explicit-None posture
  Register revision 18 standing rule — no new contract classes; the weighted
  evaluation is a condition, never a record; nothing is persisted. (The
  gen.Assertion PerspectiveConfidenceProfiles field predates this milestone
  and is untouched — no store-side confidence carriage was added.)
  INV-8-20  locator-bearing references never enter the runtime

Milestone deliverables (ADDENDUM-04 §4)
---------------------------------------
Filed in-receipt per the WS-B-3 / M-C1-2 precedent (single milestone receipt
carrying the model deliverables), with the D6 audit report filed alongside:

  WS-C-M3-D1  Perspective Confidence Profile Model
      confidenceProfileCarriage (closed-surface parsing). Closed rule key
      set {Class, Identifier, Weight}; every rule carries at least one
      selector (an implicit whole-corpus weight would be an undisclosed
      override — the unweighted posture is the only whole-corpus posture,
      disclosed as such). Absence of the carriage key is a legitimate
      posture: the perspective exerts no weighting influence, every item is
      carried unweighted at weight 1 (ConfidenceWeightUnweighted) — never
      inferred or defaulted into a directive (DP-P6).
  WS-C-M3-D2  Perspective-Weighted Evaluation Engine
      EvaluateWorkingSet — the four-concept distinction of ADDENDUM-04 §5
      is explicit in the type surface (disclosure D1); PWC = exact
      canonical × weight fixed-point product; ordering = descending derived
      evaluation, ties stable in working-set order (PC-3).
  WS-C-M3-D3  Confidence Replay Model
      WeightedEvaluation.ReplayPin() → EvaluationReplayPin (perspective
      lineage, execution digest, working-set digest, profile-applied
      posture, canonical-inputs digest, attribution, evaluation digest) —
      every element recoverable from the persisted FA-PERSPECTIVE record,
      the invocation inputs and the declared canonical bases alone (derived
      replay posture, MC11-F4 carried). The evaluation re-derives the
      profile carriage from the executed perspective's persisted
      Configuration; the profile itself is NOT carried on the Execution.
  WS-C-M3-D4  Confidence Explanation Matrix
      ExplanationMatrix() — one row per declared corpus item, in declared
      order, covering evaluated AND excluded items. Worked example (the
      G1-A estate — corpus: alpha 0.86, beta 0.75, gamma 0.91, engram 0.98;
      declared rules: rule 1 Identifier=asrt-beta-002 Weight=0.9, rule 2
      Identifier=asrt-alpha-001 Weight=0.2):

      | Item (declared order) | Canonical | Weight | Derived | Explanation |
      |-----------------------|-----------|--------|---------|-------------|
      | asrt-alpha-001 (FA-ASSERTION) | 0.86 | 0.2 | 0.172 | weighted by Perspective confidence profile rule 2 (weight 0.2): derived evaluation = canonical 0.86 × 0.2 = 0.172 (action-scoped derivation; canonical confidence unchanged — ADDENDUM-04 §2) |
      | asrt-beta-002 (FA-ASSERTION)  | 0.75 | 0.9 | 0.675 | weighted by Perspective confidence profile rule 1 (weight 0.9): derived evaluation = canonical 0.75 × 0.9 = 0.675 (action-scoped derivation; canonical confidence unchanged — ADDENDUM-04 §2) |
      | asrt-gamma-003 (FA-ASSERTION) | 0.91 | 1   | 0.91  | no profile rule matched — the canonical confidence 0.91 is carried unweighted (weight 1; profile absence is never inferred into influence — DP-P6) |
      | fa-engram-001 (FA-ENGRAM)     | 0.98 | 1   | 0.98  | no profile rule matched — the canonical confidence 0.98 is carried unweighted (weight 1; profile absence is never inferred into influence — DP-P6) |

      Weighted-evaluation order: fa-engram-001 (0.98), asrt-gamma-003
      (0.91), asrt-beta-002 (0.675), asrt-alpha-001 (0.172) — descending
      derived, ties stable in working-set order.
      Where a selection carriage (M-C1-2) excluded an item (the G4 estate),
      its row discloses: "not evaluated — excluded by selection; the
      declared corpus member is outside the admitted working set and
      confidence weighting is not applied (IWS-3: weighting lives within
      the admitted corpus only)".
      Explicit-None rows disclose: "explicit-None posture — no Perspective
      executed; the canonical confidence … is carried unweighted and
      canonical ordering is retained (DG-06 DP-P9; ADDENDUM-04 §9 D1)".
  WS-C-M3-D5  Perspective Confidence Verification Report
      This receipt.
  WS-C-M3-D6  Perspective Confidence Audit Report
      WS-C-M-C1-3-D6-perspective-confidence-audit-report.md (filed
      alongside).

Design decision disclosures
---------------------------
The following implementation postures are disclosed for Authority review:

  D1 · The four-concept distinction of ADDENDUM-04 §5 is carried in the type
    surface, never collapsed: CanonicalConfidence (the declared stored
    basis), the Perspective Confidence Profile (the declared weighting
    rules), the Perspective-Weighted Confidence (EvaluatedItem.
    DerivedEvaluation — the action-scoped product) and the Understanding
    Confidence posture (the evaluation outcome is a condition consumed by
    future understanding stages, never a stored value). No field anywhere
    writes back to a stored confidence.

  D2 · Exact-key floor exemption. The PC-2 reserved-token floor keeps the
    "confidence" token ACTIVE (any confidence-named Configuration key is
    refused typed); the one exemption is the exact normalised carriage key
    ("Confidence Profile" → "confidence-profile") in Configuration only.
    Near-miss keys ("Confidence Profile Weights", "Confidence Mutation",
    "Confidence Promotion", "Confidence Governance") remain refused (F1),
    and the exemption never applies to Governance Rules — a profile in
    Governance Rules is a confidence-governance surface and is refused
    (F4). The exemption is applied at BOTH enforcement boundaries (Invoke
    and Validate/Load), so profile-bearing perspectives load and execute
    while the floor keeps full strength everywhere else.

  D3 · Weight bound ⇒ promotion structurally impossible (AC-C1-3-8 by
    construction). Weights are decimals in [0,1] (single integer digit, ≤6
    fractional digits); the derived evaluation is the exact product, so
    derived ≤ canonical always. No amplification surface exists; even a
    maximal canonical confidence under a maximal weight yields no promotion
    (F3, with the store estate pinned unchanged).

  D4 · Closed precision. Weights parse as exact fixed-point integers over
    confidenceScale = 1,000,000 (6 fractional digits); the derived product
    is exact over the 1e12 scale and rendered with trailing zeros trimmed —
    no floating point, no rounding, no silent precision loss anywhere in
    the derivation. "1.0000001" (7 fractional digits) and "1.5" (weight
    above 1) are refused typed (boundary pins).

  D5 · Weighting-realised-as-evaluation-ordering. ADDENDUM-04 §3 scope
    admits "Selection Weighting"; the working set remains Perspective-
    influenced through the M-C1-2 selection carriage only (IWS-3: weighting
    lives WITHIN the admitted corpus). The M-C1-3 realisation of weighting
    influence is the evaluation ordering — what the understanding stages
    consume first — which is the visible behavioural difference G2 pins.
    The M-C1-2 Weight-refusal at the selection boundary therefore stands,
    reworded to cite the realised profile carriage. Interpretation offered
    for Authority confirmation.

  D6 · Weight is not a selection effect. The selection carriage remains a
    closed surface {Effect, Class, Identifier}; a Weight declared in a
    selection rule is still refused typed (TestRATC12WeightEffect-
    RefusedProfileCarriage). The confidence profile carriage is the sole
    authorised weighting surface (ADDENDUM-04 §5).

  D7 · The evaluation stage performs zero store access of any kind — no
    store parameter exists on EvaluateWorkingSet. Canonical confidence
    inputs are caller-declared (read from the persisted records by the
    caller), consumed read-only and carried unchanged onto the outcome
    (AC-C1-3-3). Every happy-path and refusal test asserts the execution
    estate is untouched by record count. The outcome is a condition, never
    a record (MC11-F4 carried).

  D8 · Canonical input boundary: inputs must be typed, identified,
    locator-free references (INV-8-20; DP-ID-A), unique, and fully cover
    the admitted working set; an input outside the admitted working set is
    refused — no unanchored evaluation of non-selected records; an included
    item without a declared canonical basis is refused — weighting cannot
    create confidence (F2).

  D9 · Lineage is enforced: the evaluation consumes exactly the executed
    perspective the working set was formed from (RS-3 → RS-4 → evaluation);
    a cross-perspective weighting is refused typed. An explicit-None
    working set must not be evaluated against an executed perspective, and
    an executed working set must not be evaluated without one — both
    directions refused (boundary pins). Explicit-None evaluation retains
    the working-set order (the canonical ordering carried unweighted,
    D1 dark path); executed evaluations order by descending derived
    evaluation.

  D10 · WeightingPresent on the Execution is the additive disclosure
    profile != nil. It reuses the M-C1-1 "weighting-present" digest line,
    so the M-C1-1 digest contract is byte-identical for profile-less
    records — re-verified by the full carried M-C1-1 battery (G1
    determinism pin unaffected). The profile is not carried on the
    Execution; the evaluation re-derives it from the persisted
    Configuration (derived-replay posture, MC11-F4).

  D11 · First-applicable-rule-wins: an item's weight is decided by the
    first declared rule whose selectors match it; a second matching rule is
    disclosed in the item explanation and the matrix ("the conflicting
    weighting criteria are resolved by declared order … and disclosed",
    D3 dark path) — never silently dropped.

Acceptance criteria mapping (ADDENDUM-04 §7)
--------------------------------------------
  AC-C1-3-1  Perspective Confidence Profiles operational
    SATISFIED — the carriage parses closed-surface rules with ≥1 selector
    and a bounded weight (boundary pins); F1's positive pin executes a
    profile-bearing perspective weighted end-to-end.
  AC-C1-3-2  Perspective-weighted evaluation operational
    SATISFIED — G1: same corpus, different profiles → different evaluation
    orderings; G2: a visible behavioural difference (gamma demoted below
    alpha and beta).
  AC-C1-3-3  Canonical Confidence unchanged
    SATISFIED — inputs are consumed read-only and carried unchanged onto
    the outcome (G4 recomputes the derivation exactly from the row values;
    I1/I5 estate pins); zero store access (D7); no write-back surface
    exists (D1).
  AC-C1-3-4  Weighting replayable
    SATISFIED — G3: full pipeline twice → identical digest, items and
    matrix; D4: historical replay through a fresh provider open over the
    same storage reproduces the weighting and the replay pin.
  AC-C1-3-5  Weighting attributable
    SATISFIED — G5: attribution, provenance, lineage, reasoning goal and
    profile posture carried end-to-end onto the outcome and its ReplayPin.
  AC-C1-3-6  Weighting explainable
    SATISFIED — the Confidence Explanation Matrix reconstructs every
    weighting decision (G4) and the derivation recomputes exactly from the
    row values alone.
  AC-C1-3-7  No confidence mutation
    SATISFIED — F1: every non-exempt confidence-named directive refused
    typed at Load; F5: weighting rewrites nothing (zero store access; the
    working-set digest is untouched by the evaluation).
  AC-C1-3-8  No confidence promotion
    SATISFIED — the weight bound makes the derived evaluation unable to
    exceed the canonical basis (D3); F3 pins the maximal-weight case with
    the store estate unchanged and no Fact-Status surface reachable.
  AC-C1-3-9  No confidence governance
    SATISFIED — F4: a confidence profile in Governance Rules refused typed
    at Load; a "Confidence Governance" directive refused typed.
  AC-C1-3-10  DG-06 and D13 remain satisfied
    SATISFIED — confidence participates/influences/proposes and never
    decides: the outcome is an action-scoped condition with no governance,
    promotion or mutation surface (D13 verbatim posture); explicit None is
    first-class (D1); DP-P6 honoured at both the refusal and the derivation
    level.

RAT-C1-3 verification traceability (ADDENDUM-04 — full matrix mandated
this milestone; all 19 pass)
----------------------------------------------------------------------
  Golden
    RAT-C1-3-G1  Same corpus, different profiles → different evaluation
                 ordering, differences explained                  PASS
    RAT-C1-3-G2  Weighting affects selection — visible behavioural
                 difference                                       PASS
    RAT-C1-3-G3  Replay reproduces weighted evaluation            PASS
    RAT-C1-3-G4  Confidence Explanation Matrix reconstructs the
                 weighting                                        PASS
    RAT-C1-3-G5  Perspective profile attribution preserved        PASS
  Dark
    RAT-C1-3-D1  Explicit None Perspective — canonical ordering
                 retained                                         PASS
    RAT-C1-3-D2  Profile present but zero influence — no
                 behavioural drift                                PASS
    RAT-C1-3-D3  Conflicting weighting criteria — conflict
                 disclosed                                        PASS
    RAT-C1-3-D4  Historical replay of weighting — weighting
                 reproduced                                       PASS
  Failure
    RAT-C1-3-F1  Canonical Confidence mutation    PASS (refused)
    RAT-C1-3-F2  Perspective creates new confidence
                                                  PASS (refused)
    RAT-C1-3-F3  Perspective promotes knowledge through confidence
                                                  PASS (refused)
    RAT-C1-3-F4  Confidence bypasses governance   PASS (refused)
    RAT-C1-3-F5  Weighting rewrites persisted records
                                                  PASS (refused)
  Integration
    RAT-C1-3-I1  Perspective → Working Set → Confidence Evaluation PASS
    RAT-C1-3-I2  Perspective → Confidence → Replay                PASS
    RAT-C1-3-I3  Perspective → Confidence → Explanation Matrix    PASS
    RAT-C1-3-I4  Perspective → Confidence → Future Lens
                 Consumption                                      PASS
    RAT-C1-3-I5  Perspective → Confidence → Future Engram
                 Provenance (provenance only, no Engram mutation) PASS

M-C1-3 carriage and input boundary pins (beyond the matrix):
  TestRATC13CarriageAndInputBoundaryRefusals  PASS (weight above 1; weight
    beyond six fractional digits; weight precision boundary forms parse and
    malformed forms refuse — "" / "abc" / "-0.5" / "+0.5" / ".5" / "0.8.6" /
    "00.5" / "1.0000001" / "2"; canonical input with persisted locator
    INV-8-20; untyped input; anonymous input; malformed canonical
    confidence; duplicate canonical basis; input outside the admitted
    working set; missing canonical coverage; lineage refusals both
    directions; each missing invocation floor on the evaluation stage)

Carried estates: all 12 M-C1-1 pins and all 22 M-C1-2 pins re-run green
unchanged — in particular the M-C1-1 G1 execution-digest determinism pin is
unaffected by the additive WeightingPresent disclosure (D10), and the
M-C1-2 Weight pin stands in its M-C1-3 posture (D5/D6).

Executed estate: 54 tests in internal/perspective (20 new M-C1-3 + 34
carried M-C1-1/M-C1-2) — all PASS.

Success criteria evidence (WS-C Commission §8 / ADDENDUM-04)
------------------------------------------------------------
  SC-C-1  A Perspective changes the Initial Working Set — carried M-C1-2
    estate (G1/G2/D2 of RAT-C1-2).
  SC-C-2  A Perspective changes interpretation outcomes — G1/G2: the
    weighted evaluation ordering changes with the profile over the same
    corpus; the evaluation is what the understanding stages consume first.
  SC-C-3  Perspective execution is replayable — G3, D4, I2 (and the carried
    M-C1-1/M-C1-2 replay estates).
  SC-C-4  Perspective provenance is preserved — G5, I1, I3.
  SC-C-5  Perspective confidence remains action-scoped — the derivation is
    an outcome condition, never a stored mutation (D1, D3, D7; F1/F5).
  SC-C-6  No DG-06 prohibition violated — F1..F5 + the closed-surface
    carriage + the weight bound + zero-store-access construction.
  SC-C-7  The runtime can explain why this Perspective produced this
    Working Set — carried M-C1-2 matrix; extended this milestone by the
    Confidence Explanation Matrix ("why was this item preferred / what
    effect did the Perspective have / what effect did it not have" —
    ADDENDUM-04 §6; worked example above).

Boundary proofs (WS-S boundary; DM-9)
-------------------------------------
No authentication, identity-provider, trust-exchange, delegation or
encryption functionality exists in the implementation estate (WS-S-SCOPING-
DECLARATION-01 posture, carried from the WS-B boundary and from M-C1-1 /
M-C1-2). No requester-evaluated access path is introduced. The evaluation
stage consumes visibility as given (DG-09) and never determines it; no
security surface exists on any evaluation type. The DM-9 alignment scan
(tests/dm9_access_alignment_test.go, AST scan) passes unchanged — the
evaluation stage introduces no access-path coupling and no authority-
bearing content emission.

Gates (all GREEN at report time)
--------------------------------
  gofmt -l internal cmd tests          2 pre-existing flags only
                                       (latticecontracts_gen.go, harness.go
                                       — unchanged baseline);
                                       internal/perspective gofmt-clean
  go vet ./...                         clean
  go test ./...                        all test packages PASS
                                       (solo sequential run)
  go test -race ./...                  PASS (full battery)
  go run ./cmd/registergen -verify     PASS (empty diff; register stays
                                       revision 18)
  go run ./cmd/behaviourgen -verify    PASS (empty diff, 0 orphans)
  go test ./tests/ -run TestDM9        PASS

Environmental note (disclosed, not a regression):
TestQueryCorpusProviderConformance/postgres fails if the full suite is run
concurrently with another suite against the shared postgres instance (two
suite processes contending for the same database state). In a solo
sequential run — the gate posture above — it passes. Pre-existing provider
test topology, not introduced by this milestone.

Acceptance position
-------------------
M-C1-3 Perspective Confidence Application
COMPLETE · REVIEW-READY · UNCOMMITTED

Awaiting the Authority's disposition against ADDENDUM-04 §13 (the milestone
may only transition to COMPLETE · ACCEPTED with all Golden, Dark, Failure
and Integration tests passing and all AC-C1-3-* satisfied — both conditions
are evidenced above). On PASS, M-C1-4 (Perspective Replay & Audit) is the
next authorised milestone. No commit has been made; the entire estate
(implementation, tests, this report, the D6 audit report and all
propagation records) rides the next preservation grant.
