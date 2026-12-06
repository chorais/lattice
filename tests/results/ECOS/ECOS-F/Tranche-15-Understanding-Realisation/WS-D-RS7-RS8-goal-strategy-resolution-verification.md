ECOS-F:15 · WS-D · RS-7 / RS-8 Execution Receipt
Reasoning Goal Resolution & Understanding Strategy Resolution
=============================================

Milestone:     WS-D deterministic generation stages RS-7 + RS-8
Workstream:    WS-D Understanding Generation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01
Addenda:       ADDENDUM-01 (WS-D Verification Matrix) · ADDENDUM-03
               (Real LLM Validation & Prompt Discipline — hold) ·
               ADDENDUM-04 (Understanding Result Structure & LLM Output
               Contract)
Fixed input:   WS-D-UR-01 Understanding Result Structure — APPROVED by
               AUTHORITY-ECOS-F-15-WS-D-UR-01-DISPOSITION-01, which
               authorised RS-7/RS-8 implementation with the canonical UR
               structure as fixed input
Runtime stage: DG-10 RS-7 Reasoning Goal Resolution · RS-8 Understanding
               Strategy Resolution (owner WS-D)
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Stage posture
-------------
RS-7/RS-8 open the generation half of DG-10. RS-7 resolves the Reasoning
Goal from the RS-6 interpretive synthesis (Why does this understanding
effort exist?); RS-8 resolves the Understanding Strategy from that goal,
pinning the canonical Understanding Result schema revision (`ur-1`) and the
strategy-declared vocabularies that constrain every downstream provider
output (WS-D-UR-01 C6). Both stages are executed deterministically, before
any provider surface exists, under the Real-LLM execution hold (ADDENDUM-03
§2, ADDENDUM-04 §2) — which remains in force and was honored throughout:
no provider execution, no prompt against a real model, no external provider
contact.

Implementation estate (all UNCOMMITTED, riding the next grant):

  internal/generation/doc.go
      Package discipline header — generation stages hold conditions, never
      records; no store access in any stage signature; deterministic
      digests; carriage only via ratified understandingevent constructors.
  internal/generation/goal.go
      RS-7. ResolvedReasoningGoal condition (Aim resolved from the RS-6
      synthesis interpretive-aim carriage under the Declared Pin posture,
      DG-06 DP-P8; lineage digests Synthesis/Execution/WorkingSet; mandatory
      requester/executor attribution; Digest). ResolveReasoningGoal();
      ReplayReasoningGoal() — replay-drift refusal, never silent
      re-resolution.
  internal/generation/strategy.go
      RS-8. URSchemaVersion = "ur-1" (WS-D-UR-01 pinned schema revision).
      StrategyVocabularies / StrategyDeclaration / ResolvedStrategy;
      ResolveStrategy() pins schema revision plus the four vocabulary
      membership sets (FindingClasses · ProposalClasses ·
      StatusRecommendationClasses · RelationshipTypes) — all mandatory,
      sorted, unique, non-blank; ReplayStrategy() with drift refusal.
  internal/generation/carriage.go
      CarryGoal() / CarryStrategy() — event carriage exclusively via the
      ratified understandingevent.WithReasoningGoal /
      WithUnderstandingStrategy constructors. No new record classes
      (register revision 18 standing rule), no direct event mutation.
  internal/generation/helpers.go
      trimNonEmpty(); writeDigestLine() — same NUL-key digest-line
      convention as the lens/perspective packages.
  internal/generation/helpers_test.go
      Full-chain construction helpers via exported APIs only: fs.Open
      provider; FA-PERSPECTIVE envelope revision 18;
      perspective.Load / Invoke / FormInitialWorkingSet / EvaluateWorkingSet;
      lens.Execute (Serial flow); lens.Synthesise;
      testStrategyDeclaration() with vocabularies Anomaly/Procedural/
      Structural, Primary/Supporting, Adopt/Hold/Discard, Supports/
      Contradicts.
  internal/generation/goal_test.go · strategy_test.go · acceptance_test.go
      The executed RS-7/RS-8 subset of the RAT-D matrix (16 pinned tests).

Doctrine consumed as fixed (no closed DG determination reopened):

  DG-06  perspective semantics (DP-P8 declared pin; DP-P9 explicit-None)
  DG-07  lens semantics — RS-6 synthesis consumed exactly as produced by
         WS-C-2
  DG-08  identity & attribution — mandatory requester/executor attribution
         on both resolved conditions
  DG-10  runtime mapping — RS-7/RS-8 owned by WS-D; RS-9..RS-15 remain
         future WS-D stage scope
  WS-D-UR-01  four-group UR field model; nine-section provider output
         contract; strategy-declared vocabularies (C6); no-wall-clock,
         byte-identical replay posture; Proposal ≠ Candidate ≠ Assertion
  Register revision 18  no new contract classes; generation stages hold
         conditions, never records

Verification estate (ADDENDUM-01 mapping)
-----------------------------------------
Golden
  RAT-D-G1  Reasoning Goal Resolution — Working Set → Goal, goal
            explainable and carriage keys complete
            (TestRATDG1WorkingSetToGoalExplainable,
            TestRS7GoalResolutionGolden, TestRS7CarriageIntoEvent)
  RAT-D-G2  Strategy Resolution — Goal → Strategy, strategy attributable,
            GoalDigest pinned, vocabularies pinned sorted
            (TestRATDG2StrategyAttributable, TestRS8StrategyResolutionGolden,
            TestRS8CarriageIntoEvent)

Dark-path
  RAT-D-D1  Missing Reasoning Goal → disclosed refusal, ET1, naming
            RAT-D-D1, never defaulted (TestRS7D1MissingGoalDisclosedFailure)
  RAT-D-D2  Missing Strategy → disclosed refusal
            (TestRS8D2MissingStrategyDisclosedFailure)

Refusal postures (fail-closed, fail-early)
  Aborted synthesis chain resolves nothing (TestRS7AbortedChainResolvesNothing)
  Nil synthesis refused (TestRS7NilSynthesisRefused)
  Lineage/attribution floors on goal resolution
    (TestRS7LineageAndAttributionFloors)
  Nil goal refused (TestRS8NilGoalRefused)
  Unknown UR schema revision ("ur-2") refused — schema is pinned, never
    invented (TestRS8UnknownSchemaRevisionRefused)
  Empty / duplicate / blank vocabulary members refused
    (TestRS8VocabularyFloors)
  Replay drift refused on both stages (ReplayReasoningGoal /
    ReplayStrategy digest mismatch paths)

Integration
  RAT-D-I1  Perspective → Working Set → Lens → Synthesis → Goal →
            Strategy → Event carriage; replay byte-identical; no estate
            writes (assertNoEstateWrites)
            (TestRATDI1PerspectiveToGoalIntegration)
  Explicit-None posture — RS-7/RS-8 resolve over an explicit-None chain;
            explicit-None lens execution requires an empty FlowType
            (refused otherwise, DP-P9 posture, disclosed)
            (TestRATDI1ExplicitNonePerspectiveIntegration)

Deferred to successor WS-D stages (not partial failures of RS-7/RS-8):
  RAT-D-G3..G8 (provider execution RS-9, Understanding Result RS-10,
  proposal/candidate/engram construction RS-11/13/14, governance handoff
  RS-15, full-chain replay), RAT-D-D3..D6, RAT-D-F1..F8, RAT-D-I2..I8.
  These are genuine behaviours of RS-9 onward; the RS-7/RS-8 gate ("Can
  the runtime resolve What and How-to-answer, deterministically and
  replayably, from the realised behaviour layer?") is satisfied in full.

Gates (all GREEN at report time)
--------------------------------
  gofmt                            internal/generation gofmt-clean
  go vet ./internal/generation/    clean
  go test ./internal/generation/   PASS (16 pinned tests)
  go test -p 1 ./...               all packages PASS (solo sequential run;
                                   postgres corpus collides only under
                                   package concurrency — pre-existing
                                   provider-test topology, not introduced
                                   by this stage)
  go test -race -p 1 ./...         PASS — full race battery, every package,
                                   including internal/generation (1.539s),
                                   internal/lens, internal/perspective,
                                   all store backends and the tests harness
                                   (22.504s). No races, no hangs.
  go run ./cmd/registergen -verify   PASS (empty diff — register revision
                                   18 held; generation introduces no
                                   record classes)
  go run ./cmd/behaviourgen -verify  PASS (empty diff)
  AB-3 absence gate                clean — no identifier in
                                   internal/generation/ contains
                                   federat / collaborat / crossestate /
                                   crossboundary

Disclosures
-----------
  D1 · RS-7/RS-8 hold conditions, never records. Both resolved artefacts
    are runtime conditions digested into event carriage via ratified
    constructors; no store write exists in any stage signature, and the
    integration tests assert zero estate writes.

  D2 · Explicit-None lens execution refuses a declared FlowType (empty
    FlowType required, DP-P9 posture carried from WS-C). The explicit-None
    integration test exercises the empty-FlowType execution path.

  D3 · Vocabulary sets are pinned sorted in the strategy digest. Membership
    order is normalised (sorted copy) before digest and carriage so replay
    is order-insensitive at declaration and order-stable at pin.

  D4 · RS-12 numbering gap stands as previously disclosed (no inference).

Real-LLM hold
-------------
The ADDENDUM-03 §2 and ADDENDUM-04 §2 execution holds REMAIN IN FORCE and
were honored throughout: no provider execution, no prompt executed against
a real model, no external provider contact. WS-D-LLM-D1 (Prompt Review
Matrix) and WS-D-LLM-D2 (Prompt Correction Report) remain HELD for the
validation phase, pending explicit Authority confirmation. RS-7/RS-8 are
deterministic stages and required no provider surface.

Acceptance position
-------------------
WS-D RS-7 Reasoning Goal Resolution + RS-8 Understanding Strategy Resolution
COMPLETE · REVIEW-READY · UNCOMMITTED

Awaiting the Authority's disposition. On PASS, RS-9 (Provider Execution) and
RS-10 (Understanding Result) are the next authorised WS-D stages — both
remain under the Real-LLM hold; the deterministic-first echo-provider
lineage precedes any external model execution. No commit has been made; the
entire estate (implementation, tests, this report and all propagation
records) rides the next preservation grant.
