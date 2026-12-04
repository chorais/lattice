ECOS-F:15 · WS-C · M-C1-1 Milestone Receipt
Perspective Runtime Infrastructure
=============================================

Milestone: M-C1-1 Perspective Runtime Infrastructure
Workstream: WS-C Perspective Execution Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01
Addenda:       ADDENDUM-01 (milestone acceptance gates) · ADDENDUM-02
               (verification test matrix)
Runtime stage: DG-10 RS-3 Perspective Execution (owner WS-C-1)
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Milestone posture
-----------------
M-C1-1 realises the first execution-time interpretive surface of the
Understanding Layer: the perspective runtime. The runtime loads and resolves
FA-PERSPECTIVE records from the certified store and executes them as bounded
interpretive capability — Perspective = Why (DG-06 DP-P1). This is the first
behaviour milestone of ECOS-F:15 (WS-B answered how understanding is stored;
WS-C answers why understanding happens the way it does).

Implementation estate (all UNCOMMITTED, riding the next preservation grant):

  internal/perspective/runtime.go
      Package discipline header; FA-PERSPECTIVE class constant; the
      six-state lifecycle closed set (ADR-0121 D-7 pos 1); Loaded (record +
      typed reference + revision); Executable() governance floor; Validate()
      contract-surface conformance; Load(); Resolve(); envelope decode.
  internal/perspective/invoke.go
      Invocation (typed execution request); LensStep / lens-chain carriage;
      Execution (condition, never a record); Invoke(); reserved-directive
      scan (PC-2); ReplayPin; deterministic configuration / execution
      digests (PC-3).
  internal/perspective/perspective_test.go
      The executed M-C1-1 subset of the RAT-C1 matrix (12 pinned tests) plus
      the contract-conformance pin.

Doctrine consumed as fixed (no closed DG determination reopened):

  DG-06  PC-1..PC-3, DP-P1..DP-P10 — perspective semantics and prohibitions
  DG-07  lens semantics (DP-L3 designation, DP-L10 provenance posture)
  DG-08  identity & attribution (DP-ID-A declared identity, DP-ID-C provider
         identity is provenance never authority, DP-ID-E mandatory
         requester/executor attribution)
  DG-09  visibility consumed, never determined
  DG-10  runtime mapping — RS-3 (and RS-4 successor scope) owned by WS-C-1
  ADR-0121  D-2 perspective data model, D-7 six-state lifecycle,
            D-9 transitions are governance acts
  ADR-0123  D-6 explicit-None posture
  Register revision 18 standing rule — no new contract classes; the runtime
  consumes existing FA-PERSPECTIVE records exclusively
  INV-1  no epistemic properties on perspectives
  INV-3  superseded versions immutable, retained for replay
  INV-8-20  locator-bearing references never resolve

Design decision disclosures
---------------------------
The following implementation postures are disclosed for Authority review:

  D1 · Explicit None resolves at Resolve, not Load (DG-06 DP-P9; ADR-0123
    D-6). Resolve(provider, nil) returns (nil, nil) — absence is handled
    honestly, nothing is fabricated. Invoke(nil, …) is refused typed.

  D2 · Only an Active perspective is executable (governance floor, ADR-0121
    D-9). Draft/Review/Approved are pre-governance states; Superseded/
    Archived are retired but retained immutable for replay and audit
    (INV-3) — exactly the historical-replay posture RAT-C1-D5 exercises.
    Executing outside the governance-released state would bypass D-9 and is
    refused typed, never coerced.

  D3 · The Execution outcome is a condition, never a record. Invoke
    performs no store writes — the execution estate is untouched by
    construction, and every refusal/execution test asserts record counts
    are unchanged. Perspective materialisation into Understanding Events is
    a consumer act (exercised by I1 through the certified understandingevent
    surface), not a runtime act.

  D4 · WeightingPresent is false in every M-C1-1 execution. No confidence
    surface exists on this runtime (PC-2; DP-P6 — perspective confidence
    influences evaluation, never rewrites stored confidence). The field
    exists so the absence is explicit and testable (RAT-C1-D4: canonical
    behaviour retained). The ratified action-scoped confidence surface is
    M-C1-3 scope.

  D5 · The reserved directive token list is a conservative M-C1-1 floor:
    {confidence, visibility, assertion, authority, fact-status,
    knowledge-state}, matched as substrings of normalised
    Configuration/GovernanceRules keys. The ratified perspective
    configuration vocabulary is deferred (contract deferral note;
    CAND-0118/CAND-0126), so any configuration key naming a PC-2 surface is
    refused rather than silently honoured. Later milestones may refine this
    floor only under Authority review (WS-C Commission §7).

  D6 · The "Lens Chain" Configuration carriage key is an implementation
    posture, not ratified vocabulary (vocabulary deferred;
    CAND-0118/CAND-0126). Element keys mirror the certified LensEntry
    carriage (lens / version); position is the declared order index
    (ADR-0121 D-2 pos 5; F:4.4 composition order). Absence of the carriage
    key is a legitimate posture: the perspective executes with an explicit
    empty chain — never inferred or defaulted.

  D7 · Failure-suite refusal semantics (F2..F5): refusal occurs at the
    earliest structural boundary — Validate/Load — not at Invoke. A record
    carrying a prohibited directive is refused at load with a typed ET-1
    and Load returns nil (a refused record is never returned loaded); the
    execution estate is additionally asserted untouched. Invoke retains the
    identical scan as a defence-in-depth floor.

  D8 · Replay support is derived, not recorded: ReplayPin and the execution
    digest are canonical functions of the persisted FA-PERSPECTIVE record
    and the invocation inputs alone (sorted-key recursive canonical
    rendering, SHA-256; no timestamps, no ambient state, no map-order
    dependence). RAT-C1-D5 proves the context survives a genuinely fresh
    provider open over the same storage (fs.Open on the captured root), not
    an in-memory handle.

Acceptance criteria mapping (Addendum-01 §2, M-C1-1)
----------------------------------------------------
Acceptance question: Can a Perspective be loaded, resolved, attributed and
executed?

  AC · Perspective identity resolved — SATISFIED
    DP-ID-A non-empty identity floor on Validate/Load/Resolve (G1, G4).
  AC · Perspective runtime loaded — SATISFIED
    Load over the certified store through the canonical revision/type/
    object envelope; contract-surface Validate (identity, version, purpose,
    Configuration/Governance Rules/Scope non-empty, closed lifecycle set,
    INV-1 + PC-2 floors) (G1, contract-conformance pin).
  AC · Perspective provenance preserved — SATISFIED
    Full DP-ID-E attribution (Requested By / Executed By mandatory — no
    anonymous execution), provider designation as provenance-only carriage
    (DP-ID-C), knowledge-state replay pin, optional reasoning-goal pin
    (DP-P8); the typed locator-free RecordReference is carried back from
    the runtime for downstream lineage (G4, I1).
  AC · Replay support present — SATISFIED
    ReplayPin reconstructable from the persisted record alone; execution
    digest deterministic across repeated invocations (G1); historical
    context retained across a fresh provider open (D5).
  AC · No DG-06 prohibition violated — SATISFIED
    Structural absence: the Invocation type exposes no confidence,
    visibility, knowledge or governance parameter; reserved-directive scan
    refuses prohibited carriage typed (F2..F5); runtime performs no store
    writes (D4/D4-count assertions; D3).

RAT-C1 verification traceability (Addendum-02, M-C1-1 executed subset)
----------------------------------------------------------------------
  Golden
    RAT-C1-G1  Perspective runtime resolution          PASS
    RAT-C1-G2  Working set selection                   DEFERRED → M-C1-2
    RAT-C1-G3  Perspective replay                      DEFERRED → M-C1-4
    RAT-C1-G4  Perspective attribution                 PASS
    RAT-C1-G5  Perspective explanation                 DEFERRED → M-C1-2
  Dark
    RAT-C1-D1  Explicit None perspective               PASS
    RAT-C1-D2  Competing perspectives                  DEFERRED → M-C1-2/3
    RAT-C1-D3  Empty working set                       DEFERRED → M-C1-2
    RAT-C1-D4  Perspective with no weighting           PASS
    RAT-C1-D5  Historical replay                       PASS
  Failure
    RAT-C1-F1  Missing perspective (typed refusal)     PASS
    RAT-C1-F2  Perspective mutates confidence          PASS (refused)
    RAT-C1-F3  Perspective expands visibility          PASS (refused)
    RAT-C1-F4  Perspective creates knowledge           PASS (refused)
    RAT-C1-F5  Perspective governs                     PASS (refused)
  Integration
    RAT-C1-I1  Perspective → Understanding Event       PASS
    RAT-C1-I2  Perspective → Working Set               DEFERRED → M-C1-2
    RAT-C1-I3  Perspective → Confidence (PWC)          DEFERRED → M-C1-3
    RAT-C1-I4  Perspective → Engram                    DEFERRED → M-C1-2..4
    RAT-C1-I5  Perspective → full Replay chain         DEFERRED → M-C1-4

Executed estate: 12 pinned tests in internal/perspective
(TestRATC1G1PerspectiveRuntimeResolution, TestRATC1G4PerspectiveAttribution,
TestRATC1D1ExplicitNonePerspective, TestRATC1D4NoWeightingCanonicalRetained,
TestRATC1D5HistoricalReplayContextRetained,
TestRATC1F1MissingPerspectiveTypedRefusal,
TestRATC1F2PerspectiveMutatesConfidenceRefused,
TestRATC1F3PerspectiveExpandsVisibilityRefused,
TestRATC1F4PerspectiveCreatesKnowledgeRefused,
TestRATC1F5PerspectiveGovernsRefused,
TestRATC1I1PerspectiveLineageReachesUnderstandingEvent,
TestRuntimeValidationContractConformance) — all PASS.

Deferral rationale: the deferred items are genuine behaviours of the
successor milestones — working-set formation is M-C1-2 (RS-4), perspective
confidence application is M-C1-3, full replay equivalence and audit is
M-C1-4. Nothing deferred is a partial failure of an executed criterion; the
M-C1-1 gate ("Can a Perspective be loaded, resolved, attributed and
executed?") is satisfied in full by the executed subset.

Boundary proofs (WS-S boundary; DM-9)
-------------------------------------
No authentication, identity-provider, trust-exchange, delegation or
encryption functionality exists in the implementation estate (WS-S-SCOPING-
DECLARATION-01 posture, carried from the WS-B boundary). No requester-
evaluated access path is introduced. The runtime consumes visibility as
given (DG-09) and never determines it; no visibility surface exists on the
Invocation or Execution types. The DM-9 alignment scan
(tests/dm9_access_alignment_test.go, AST scan) passes unchanged — the
perspective runtime introduces no access-path coupling and no authority-
bearing content emission.

Gates (all GREEN at report time)
--------------------------------
  gofmt -l internal cmd tests          2 pre-existing flags only
                                       (latticecontracts_gen.go, harness.go
                                       — unchanged baseline);
                                       internal/perspective gofmt-clean
  go vet ./...                         clean
  go test ./...                        all 39 test packages PASS
                                       (52 importable packages; the new
                                       internal/perspective package makes
                                       38 → 39)
  go test -race ./internal/operator/
           ./internal/behaviour/ ./internal/perspective/
           ./tests/ ./cmd/lattice/     PASS
  go run ./cmd/registergen -verify     PASS (empty diff)
  go run ./cmd/behaviourgen -verify    PASS (empty diff, 0 orphans)
  go test ./tests/ -run TestDM9        PASS

Environmental note (disclosed, not a regression):
TestQueryCorpusProviderConformance/postgres fails if the full suite is run
concurrently with another suite against the shared postgres instance (two
suite processes contending for the same database state). In a solo
sequential run — the gate posture above — it passes. This behaviour is
pre-existing provider-test topology, not introduced by this milestone.

Acceptance position
-------------------
M-C1-1 Perspective Runtime Infrastructure
COMPLETE · REVIEW-READY · UNCOMMITTED

Awaiting the Authority's disposition. On PASS, M-C1-2 (Initial Working Set
Formation, RS-4) is the next authorised milestone. No commit has been made;
the entire estate (implementation, tests, this report and all propagation
records) rides the next preservation grant.
