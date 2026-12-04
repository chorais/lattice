ECOS-F:15 · WS-C · M-C1-2 Milestone Receipt
Perspective Selection — Initial Working Set Formation
=============================================

Milestone: M-C1-2 Initial Working Set Formation
Workstream: WS-C Perspective Execution Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01
Addenda:       ADDENDUM-01 (milestone acceptance gates) · ADDENDUM-02
               (verification test matrix) · ADDENDUM-03 (M-C1-2 commission)
Runtime stage: DG-10 RS-4 Initial Working Set (owner WS-C-1)
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Milestone posture
-----------------
M-C1-2 is the first behavioural milestone of ECOS-F:15. M-C1-1 demonstrated
that a Perspective can execute; M-C1-2 demonstrates that a Perspective
matters (ADDENDUM-03 §1). The Initial Working Set stage (RS-4) realises
Perspective Selection Influence: differing Perspectives may legitimately
produce differing Initial Working Sets over the same visible corpus — while
remaining replayable, attributable, explainable and bounded, and without
changing truth, visibility, confidence or governance (ADDENDUM-03 §14).

Core principle (ADDENDUM-03 §3; DG-06 DP-P2 P-1):

  Perspective influences selection.
  Perspective does not create truth.

  The working set may change; the underlying record corpus may not.

Implementation estate (all UNCOMMITTED, riding the next preservation grant):

  internal/perspective/workingset.go
      The RS-4 stage: selection carriage ("Selection" Configuration key,
      closed surface {Effect, Class, Identifier}, closed effect set
      {Include, Exclude, Prioritise}); first-applicable-rule-wins selection
      over the caller-declared visible corpus; WorkingSetItem /
      SelectionExplanation / WorkingSet / WorkingSetReplayPin;
      SelectionMatrix() (deliverable WS-C-M2-D4); FormInitialWorkingSet();
      canonical corpus and working-set digests (PC-3).
  internal/perspective/invoke.go
      Shared invocationFloors(inv) (DP-ID-E attribution / DP-ID-C provider
      provenance / knowledge-state pin) factored out of Invoke for RS-4
      reuse; Execution gained the additive read-only Configuration carriage
      so RS-4 consumes the declared selection carriage from the execution
      outcome itself. Configuration is deliberately NOT part of the
      execution digest (the ConfigurationDigest line already pins the
      configuration canonically), so the M-C1-1 digest contract is
      unchanged — verified below (gate G3 determinism + the M-C1-1 battery).
  internal/perspective/workingset_test.go
      The full RAT-C1-2 matrix (all 15 mandated tests) plus the M-C1-2
      form-boundary floor pins — 22 tests, all PASS.

Doctrine consumed as fixed (no closed DG determination reopened):

  DG-06  DP-P2 (Option A: Initial Working Set is influence surface P-1),
         DP-P4 (no discovery-scope expansion → DG-09), DP-P6 (confidence
         action-scoped — Weight refused until M-C1-3), DP-P8, DP-P9
         (explicit None first-class), PC-1..PC-3
  DG-08  DP-ID-A declared identity, DP-ID-C provider provenance never
         authority, DP-ID-E mandatory requester/executor attribution
  DG-09  visibility consumed, never determined
  DG-10  runtime mapping — RS-3 → RS-4, owner WS-C-1
  ADR-0121  D-2 perspective data model, D-9 governance-released lifecycle
  ADR-0123  D-6 explicit-None posture
  Register revision 18 standing rule — no new contract classes; the working
  set is a condition, never a record; nothing is persisted
  INV-3  superseded versions immutable, retained for replay
  INV-8-20  locator-bearing references never enter the runtime

Milestone deliverables (ADDENDUM-03 §4)
---------------------------------------
Filed in-receipt per the WS-B-3 precedent (single milestone receipt carrying
the model deliverables), with the D6 audit report filed alongside:

  WS-C-M2-D1  Initial Working Set Construction Model
      selectionCarriage (closed-surface parsing) + FormInitialWorkingSet
      (first-applicable-rule-wins over the declared corpus). Closed effect
      set {Include, Exclude, Prioritise}; closed rule key set {Effect,
      Class, Identifier}; every rule carries at least one selector (an
      implicit whole-corpus rule would be an undisclosed override of the
      default posture — the default posture is the only whole-corpus
      posture, disclosed as such). Absence of the carriage key is a
      legitimate posture: no selection influence, full corpus carried —
      never inferred or defaulted.
  WS-C-M2-D2  Working Set Attribution Model
      The shared invocation floor (DP-ID-E requester/executor — no
      anonymous execution; DP-ID-C provider provenance-only; knowledge-state
      replay pin; reasoning-goal pin) is carried from the forming invocation
      onto every WorkingSet and its ReplayPin, together with the perspective
      lineage (ID, version, RS-3 execution digest) and the corpus digest
      pinning the declared selection universe (R-2 replay-required input).
  WS-C-M2-D3  Working Set Replay Model
      WorkingSetReplayPin — every element recoverable from the persisted
      FA-PERSPECTIVE record, the invocation inputs and the declared corpus
      alone (derived replay posture, MC11-F4 carried). workingSetDigest is
      a canonical SHA-256 over lineage, explicit-None posture, attribution,
      corpus digest and the final ordered selection — deterministic, no
      timestamps, no ambient state, no map-order dependence (PC-3).
      corpusDigest is canonical over the declared corpus order, which is
      therefore a replay input in its own right.
  WS-C-M2-D4  Selection Explanation Matrix
      SelectionMatrix() — one row per declared corpus item, in declared
      order, covering included AND excluded items. Worked example (the
      G5/G2 estate — corpus: alpha, beta, gamma, engram; declared rules:
      rule 1 Prioritise Identifier=fa-engram-001, rule 2 Exclude
      Identifier=asrt-beta-002):

      | Item (declared order) | Included? | Disposition | Perspective influence | Rule applied | Explanation |
      |-----------------------|-----------|-------------|-----------------------|--------------|-------------|
      | asrt-alpha-001 (FA-ASSERTION) | yes | Default | None | Default posture (no selection rule matched — the visible corpus is carried unmodified) | included by the default selection posture — no Perspective rule decided this item |
      | asrt-beta-002 (FA-ASSERTION) | no | Exclude | Exclude | Rule 2 (Exclude; Identifier=asrt-beta-002) | absent — excluded by Perspective selection rule 2; the record itself is untouched in the corpus |
      | asrt-gamma-003 (FA-ASSERTION) | yes | Default | None | Default posture | included by the default selection posture — no Perspective rule decided this item |
      | fa-engram-001 (FA-ENGRAM) | yes | Prioritise | Prioritise | Rule 1 (Prioritise; Identifier=fa-engram-001) | included and prioritised by Perspective selection rule 1 |

      Replay can answer "why is this item here?" and "why is this item
      absent?" from the matrix alone, without external reconstruction
      (ADDENDUM-03 §5) — pinned by G5.
  WS-C-M2-D5  Perspective Selection Verification Report
      This receipt.
  WS-C-M2-D6  Initial Working Set Audit Report
      WS-C-M-C1-2-D6-initial-working-set-audit-report.md (filed alongside).

Final selection order: prioritised items first (stable, in declared corpus
order), then the remaining included items (declared corpus order). The
matrix stays in declared corpus order.

Design decision disclosures
---------------------------
The following implementation postures are disclosed for Authority review:

  D1 · The visible corpus is caller-declared; the stage performs zero store
    reads and zero store writes (IWS-2 by construction: the declared corpus
    is the selection universe, so every selected item exists in the visible
    corpus before selection; DG-09 consumed-never-determined; no second
    truth source). Every test asserts the execution estate is untouched by
    record count. The working set is a condition, never a record (MC11-F4
    derived-replay posture carried).

  D2 · Execution.Configuration is an additive read-only carriage enabling
    RS-4 to consume the selection carriage from the execution outcome. It is
    deliberately NOT added to the execution digest (the ConfigurationDigest
    line already pins the configuration canonically), so the M-C1-1 G1
    determinism pin is unaffected — re-verified by the full M-C1-1 battery.

  D3 · The "Selection" Configuration carriage is an implementation posture —
    the ratified perspective configuration vocabulary is deferred (contract
    deferral note; CAND-0118/CAND-0126). The carriage is a closed surface
    {Effect, Class, Identifier} with a closed effect set {Include, Exclude,
    Prioritise}; refinement only under Authority review (WS-C Commission
    §7).

  D4 · Weight is deliberately absent from the effect set and refused typed
    if declared, citing M-C1-3 / DP-P6 (AC-C1-2-7: no Perspective mutates
    canonical confidence). No premature confidence behaviour enters the
    runtime (the M-C1-1 MC11-F3 posture carried).

  D5 · Every selection rule must carry at least one selector (Class or
    Identifier). An implicit whole-corpus rule would be an undisclosed
    override of the default posture; the default posture is the only
    whole-corpus posture, and it is disclosed as such (D4 dark path).

  D6 · First-applicable-rule-wins: a corpus item's disposition is decided by
    the first declared rule whose selectors match it; unmatched items carry
    the default posture — the full visible corpus, unprioritised, in
    declared order (canonical behaviour retained, RAT-C1-2-D4).

  D7 · Explicit None (exec == nil) resolves to the same default posture,
    disclosed as such: matrix rows carry the Explicit None disposition, the
    rule-applied cell names the posture and cites DG-06 DP-P9 / ADR-0123
    D-6, and nothing is fabricated (RAT-C1-2-D1). The Explicit None
    disposition is disclosed in the matrix axis (per the closed disposition
    set on SelectionExplanation), while WorkingSetItem dispositions remain
    in the closed item set {Default, Include, Prioritise} — items describe
    what the working set contains, the matrix describes why.

  D8 · Working-set digests are canonical with no timestamps (PC-3). The
    declared corpus order is a replay input: corpusDigest is computed in
    declared order, so identical declared inputs always reproduce the
    identical working set and matrix (RAT-C1-2-G3/D5/I2).

  D9 · D5 dark-path reading, disclosed: "historical replay — selection
    reproduced" is exercised as (a) selection reproduced through a genuinely
    fresh provider open over the same storage under Active governance, and
    (b) a superseded record retaining its full selection carriage (INV-3)
    while its execution remains refused typed (ADR-0121 D-9; the M-C1-1 D5
    posture). Interpretation offered for Authority confirmation.

  D10 · Failure-suite refusals land at the earliest structural boundary,
    re-pinned within the M-C1-2 estate per the addendum mandate: F1/F2/F4/F5
    are refused at Load/Validate (the M-C1-1 D7 posture — a PC-2 directive
    surface never becomes executable), and F3 (record creation) is refused
    at the working-set boundary itself, because the selection carriage is an
    M-C1-2 implementation posture unknown to the contract layer: the record
    persists and executes, and the formation stage refuses the
    record-creating effect typed. The closed effect set structurally admits
    no creation surface.

  D11 · The Selection carriage is not scanned by the PC-2 reserved-token
    floor (that floor matches Configuration/GovernanceRules keys; the
    carriage's PC-2 defence is structural — the closed effect and key sets).
    Defence-in-depth is retained: a prohibited directive key anywhere in
    Configuration (including adjacent to the carriage) is still refused at
    Load (F1/F2/F4 prove this with directive keys alongside the carriage).

Acceptance criteria mapping (ADDENDUM-03 §8)
--------------------------------------------
  AC-C1-2-1  Different Perspectives may produce different working sets
    SATISFIED — G1: exclusion carriage vs no carriage over the same corpus
    yields different item sets and digests; D2: competing carriages differ
    in exactly the rows their rules decide.
  AC-C1-2-2  Differences are explainable
    SATISFIED — the matrix records disposition, perspective influence, rule
    applied and explanation for every row (G1, D2, G5).
  AC-C1-2-3  Differences are replayable
    SATISFIED — identical inputs reproduce identical items + digest (G3);
    full-pipeline replay (I2); fresh-provider-open historical replay (D5).
  AC-C1-2-4  Differences are attributable
    SATISFIED — DP-ID-E/DP-ID-C floor carried onto the working set and the
    replay pin; perspective lineage + execution digest carried (G4, I1, I3).
  AC-C1-2-5  Working-set creation respects visibility boundaries
    SATISFIED — the corpus is consumed as declared; no store reads exist by
    which visibility could be widened (D1); visibility directives refused
    at Load (F1).
  AC-C1-2-6  Working-set creation respects governance boundaries
    SATISFIED — zero store access; no governance surface exists; authority
    directives refused at Load (F5); perspectives never govern (DP-P10).
  AC-C1-2-7  No Perspective mutates canonical confidence
    SATISFIED — Weight/Weighting effects refused typed citing M-C1-3/DP-P6
    (Weight pin); confidence directives refused at Load (F2); the stage has
    no confidence surface of any kind.
  AC-C1-2-8  No Perspective creates knowledge
    SATISFIED — assertion-creation directives refused at Load (F4);
    record-creating effects refused at the working-set boundary (F3); the
    stage mints no records (I5).
  AC-C1-2-9  No Perspective bypasses DG-09 visibility posture
    SATISFIED — the stage consumes the caller-declared visible corpus as
    given and structurally cannot widen it (D1, F1).
  AC-C1-2-10  No Perspective bypasses DG-10 runtime boundaries
    SATISFIED — RS-4 consumes the RS-3 execution outcome and the invocation
    inputs only; locator-bearing references never enter the corpus
    (INV-8-20 pin); the lens carriage stays on the Execution (RS-3) and
    never leaks into the working set (I4).

RAT-C1-2 verification traceability (ADDENDUM-02/03 — full matrix mandated
this milestone; all 15 pass)
----------------------------------------------------------------------
  Golden
    RAT-C1-2-G1  Perspective A and B produce different valid working sets
                                                                 PASS
    RAT-C1-2-G2  All included items explain their inclusion      PASS
    RAT-C1-2-G3  Replaying the same Perspective recreates the
                 working set                                     PASS
    RAT-C1-2-G4  Working-set attribution preserved               PASS
    RAT-C1-2-G5  Selection Explanation Matrix reconstructs every
                 selection                                       PASS
  Dark
    RAT-C1-2-D1  Perspective = Explicit None — default selection
                 posture disclosed                               PASS
    RAT-C1-2-D2  Competing Perspectives — selection differences
                 explicit                                        PASS
    RAT-C1-2-D3  Empty Working Set — no fabrication              PASS
    RAT-C1-2-D4  Weighting absent — canonical behaviour retained PASS
    RAT-C1-2-D5  Historical Perspective Replay — selection
                 reproduced                                      PASS
  Failure
    RAT-C1-2-F1  Perspective expands visibility   PASS (refused)
    RAT-C1-2-F2  Perspective mutates confidence   PASS (refused)
    RAT-C1-2-F3  Perspective creates records      PASS (refused)
    RAT-C1-2-F4  Perspective creates knowledge    PASS (refused)
    RAT-C1-2-F5  Perspective bypasses governance  PASS (refused)
  Integration
    RAT-C1-2-I1  Perspective → Working Set (lineage)             PASS
    RAT-C1-2-I2  Perspective → Working Set → Replay              PASS
    RAT-C1-2-I3  Perspective → Working Set → Attribution         PASS
    RAT-C1-2-I4  Perspective → Working Set → Future Lens
                 Consumption                                     PASS
    RAT-C1-2-I5  Perspective → Working Set → Engram Provenance
                 (provenance only, no Engram creation)           PASS

M-C1-2 form-boundary floor pins (beyond the matrix):
  TestRATC12WeightEffectRefusedUntilMC13  PASS (Weight/Weighting refused
    typed citing M-C1-3/DP-P6)
  TestRATC12CarriageAndCorpusBoundaryRefusals  PASS (carriage not a
    sequence; rule not a mapping; rule without selectors; undeclared key;
    effect outside the closed set; corpus item with locator INV-8-20;
    untyped corpus item; anonymous corpus item; each missing invocation
    floor)

Carried M-C1-1 estate: all 12 M-C1-1 pins re-run green unchanged — in
particular the M-C1-1 G1 execution-digest determinism pin is unaffected by
the additive Configuration carriage (D2).

Executed estate: 34 tests in internal/perspective (22 new M-C1-2 + 12
carried M-C1-1) — all PASS.

Success criteria evidence (WS-C Commission §8 / ADDENDUM-03)
------------------------------------------------------------
  SC-C-1  A Perspective changes the Initial Working Set — G1, D2.
  SC-C-2  A Perspective changes interpretation outcomes — seeded here via
    the selection surface; full interpretation change is M-C1-3/M-C1-4
    scope (disclosed; no claim made beyond selection).
  SC-C-3  Perspective execution is replayable — G3, I2, D5 (and the carried
    M-C1-1 replay estate).
  SC-C-4  Perspective provenance is preserved — G4, I1, I3.
  SC-C-5  Perspective confidence remains action-scoped — Weight refused
    until M-C1-3; no confidence surface exists (D4 pin, F2).
  SC-C-6  No DG-06 prohibition violated — F1..F5 + the closed-surface
    carriage + zero-store-access construction.
  SC-C-7  The runtime can explain why this Perspective produced this
    Working Set — the Selection Explanation Matrix alone answers "why is
    this item here / absent" (G5; worked example above).

Boundary proofs (WS-S boundary; DM-9)
-------------------------------------
No authentication, identity-provider, trust-exchange, delegation or
encryption functionality exists in the implementation estate (WS-S-SCOPING-
DECLARATION-01 posture, carried from the WS-B boundary and from M-C1-1). No
requester-evaluated access path is introduced. The stage consumes visibility
as given (DG-09) and never determines it; no visibility surface exists on
the WorkingSet type or the formation call. The DM-9 alignment scan
(tests/dm9_access_alignment_test.go, AST scan) passes unchanged — the
working-set stage introduces no access-path coupling and no authority-
bearing content emission.

Gates (all GREEN at report time)
--------------------------------
  gofmt -l internal cmd tests          2 pre-existing flags only
                                       (latticecontracts_gen.go, harness.go
                                       — unchanged baseline);
                                       internal/perspective gofmt-clean
  go vet ./...                         clean
  go test ./...                        all 39 test packages PASS
                                       (solo sequential run)
  go test -race ./internal/operator/
           ./internal/behaviour/ ./internal/perspective/
           ./tests/ ./cmd/lattice/     PASS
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
M-C1-2 Initial Working Set Formation
COMPLETE · REVIEW-READY · UNCOMMITTED

Awaiting the Authority's disposition against ADDENDUM-03 §13 (the milestone
may only transition to COMPLETE · ACCEPTED with all Golden, Dark, Failure
and Integration tests passing and all AC-C1-2-* satisfied — both conditions
are evidenced above). On PASS, M-C1-3 (Perspective Confidence Application)
is the next authorised milestone. No commit has been made; the entire estate
(implementation, tests, this report, the D6 audit report and all propagation
records) rides the next preservation grant.
