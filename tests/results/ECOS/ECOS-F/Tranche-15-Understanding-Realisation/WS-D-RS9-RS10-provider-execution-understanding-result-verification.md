ECOS-F:15 · WS-D · RS-9 / RS-10 Execution Receipt
Provider Execution & Understanding Result
=============================================

Milestone:     WS-D generation stages RS-9 + RS-10 (deterministic-first,
               local providers only)
Workstream:    WS-D Understanding Generation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01
Addenda:       ADDENDUM-01 (WS-D Verification Matrix) · ADDENDUM-03
               (Real LLM Validation & Prompt Discipline — hold) ·
               ADDENDUM-04 (Understanding Result Structure & LLM Output
               Contract)
Fixed input:   WS-D-UR-01 Understanding Result Structure — APPROVED by
               AUTHORITY-ECOS-F-15-WS-D-UR-01-DISPOSITION-01; RS-7/RS-8
               COMPLETE · ACCEPTED by
               AUTHORITY-ECOS-F-15-WS-D-RS7-RS8-DISPOSITION-01, which
               authorised RS-9/RS-10 under deterministic and local
               implementations only
Runtime stage: DG-10 RS-9 Provider Execution · RS-10 Understanding Result
               (owner WS-D); RS-11 onward remains future WS-D scope
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Stage posture
-------------
RS-9/RS-10 are the first provider-facing stages of the Understanding
Runtime. RS-9 executes a declared provider over the pinned generation
intent (RS-7 goal + RS-8 strategy + RS-4 working set, consumed exactly as
produced — RAT-D-I2 lineage pinning) and validates the emitted document
into RS-10. RS-10 validates the provider's nine-section structured output
(WS-D-UR-01) into the four-group Understanding Result condition: schema
revision floor (`ur-1`), content floors, evidence anchoring to the RS-4
admitted estate only (quotation-only, DG-09 — locator-bearing references
refused as visibility bypass, RAT-D-F7), 0-based contiguous evidence
ordinals, strategy-declared vocabulary floors (WS-D-UR-01 C6) and the
reserved-governance-key refusal (providers never supply authority,
governance decisions, canonical confidence, fact status or visibility
decisions — RAT-D-F1 posture, WS-D-UR-01 UR-2).

Both stages are executed deterministically under the Real-LLM execution
hold (ADDENDUM-03 §2, ADDENDUM-04 §2), which REMAINS IN FORCE and was
honored throughout: the only realised provider is the disclosed
local-deterministic Echo provider (UR-01 C5 posture — the hold does not
fork the structure); no live-model execution, no prompt against a real
model, no external provider contact.

Implementation estate (all UNCOMMITTED, riding the next grant):

  internal/generation/result.go
      RS-10. ProviderOutput — the nine-section contract (SchemaVersion,
      Summary, Findings, Evidence, ReasoningTrace, ProposedAssertions,
      ProposedRelationships, ConfidenceRecommendations, Explanation) with
      ProviderEvidence (ordinal/reference/quote), ProviderFinding,
      ProviderAssertionProposal (producer confidence recommendations are
      optional strings — optional means optional, never inferred),
      ProviderRelationshipProposal and ProviderConfidenceRecommendation.
      governanceContext declaration and the reservedGovernanceKeys
      refusal set. UnderstandingResult — the four-group condition
      (identity/lineage, interpretive, candidate-bearing,
      confidence/governance context) with Empty() and Carriage();
      resultDigest() via writeDigestLine (no wall clock, byte-identical
      replay — UR-F3). ValidateUnderstandingResult(); ReplayUnderstandingResult()
      — replay-drift refusal, never silent re-validation.
  internal/generation/provider.go
      RS-9. ProviderRequest (pinned intent + admitted estate); Provider
      interface (Key/Version/Posture/Execute) — the execution seam the
      Real-LLM validation phase will later plug into under explicit
      Authority confirmation only. ProviderExecution condition with
      Carriage() into understandingevent.WithUnderstandingProvider (the
      ratified carriage boundary). ExecuteProvider() — nil-intent floors
      (RS-9 consumes RS-7/RS-8/RS-4 exactly as produced), identity/posture
      floors (anonymous providers refused, DG-08), provider-error
      propagation as disclosed failure (nothing fabricated, RAT-D-D3),
      result validation and deterministic execution digest.
  internal/generation/echo.go
      EchoProvider — the disclosed local deterministic provider posture:
      the admitted estate echoed verbatim into the nine-section contract
      in working-set selection order (one Evidence + one Finding + one
      AssertionProposal per admitted item; no relationships; no producer
      confidence recommendations; deterministic Summary/Trace/
      Explanation). No store access; no estate writes.
  internal/generation/doc.go
      Package discipline header updated — realised stage chain RS-2..RS-10,
      verification estate and the RS-9 hold posture.
  internal/generation/result_test.go · provider_test.go ·
  acceptance_test.go
      The executed RS-9/RS-10 subset of the RAT-D matrix (16 pinned tests)
      plus the RAT-D-I2 integration extensions of the acceptance suite.

Doctrine consumed as fixed (no closed DG determination reopened):

  DG-08  identity & attribution — declared provider identity/version/
         posture floors; requester/executor attribution inherited from the
         resolved intent
  DG-09  visibility — provider evidence may anchor only to RS-4 admitted
         references (quotation-only); locator-bearing references refused
         as visibility bypass
  DG-10  runtime mapping — RS-9/RS-10 owned by WS-D; RS-11..RS-15 remain
         future WS-D stage scope
  WS-D-UR-01  nine-section output contract; four-group UR field model;
         Provider-Supplied / Runtime-Supplied / Derived /
         Governance-Supplied ownership; reserved governance keys; no
         wall clock; byte-identical replay; Proposal ≠ Candidate ≠
         Assertion
  Register revision 18  no new contract classes; provider execution and
         the Understanding Result are runtime conditions, never records

Verification estate (ADDENDUM-01 mapping)
-----------------------------------------
Golden
  RAT-D-G3  Provider Execution — Strategy → Provider → Result; provider
            provenance preserved (key/version/posture), intent lineage
            pinned (Goal/Strategy/WorkingSet digests), attribution
            complete, deterministic (identical intent + estate →
            identical digests, UR-F3), ratified event carriage
            (TestRS9ProviderExecutionGolden)
  RS-10 result golden — the nine-section echo document validates into the
            four-group condition; carriage complete; replay reproduces
            byte-identical (TestRS10ResultGolden, TestRS10ReplayReproduces)

Dark-path
  RAT-D-D3  Provider result = empty → disclosed empty posture, no
            fabricated proposal, ET1 naming RAT-D-D3
            (TestRS10EmptyResultDisclosed, TestRS9EmptyResultDisclosed)
  Provider failure → typed error propagates as disclosed failure; nothing
            is fabricated over it (TestRS9ProviderFailureDisclosed)
  Optional means optional — absent producer confidence recommendations
            remain absent, never inferred
            (TestRS10OptionalMeansOptionalConfidence)

Refusal postures (fail-closed, fail-early)
  RAT-D-F1  provider creates authority — every reserved governance key
            refused (canonical confidence, fact status, visibility
            classification, visibility, approval state, authority)
            (TestRS10ReservedGovernanceKeysRefused)
  RAT-D-F7  visibility bypass — locator-bearing evidence references
            refused; anchoring limited to the admitted estate; quotation
            floor enforced; unknown admitted references refused
            (TestRS10AnchoringFloors)
  Schema revision floor — unknown/empty schema revision refused, never
            invented (TestRS10SchemaRevisionRefused)
  Vocabulary floors — finding class, assertion class, status
            recommendation and relationship type must be strategy-declared
            members (WS-D-UR-01 C6) (TestRS10VocabularyFloors)
  Ordinal integrity — 0-based contiguous evidence ordinals; unknown
            ordinals refused (TestRS10OrdinalIntegrity)
  Nil intent floors — nil provider/request components refused; RS-9 never
            defaults or re-derives (TestRS9NilIntentFloors)
  Nil execution carriage refused (TestRS9ProviderExecutionGolden)

Integration
  RAT-D-I2  Goal → Strategy → Provider → Result over the real runtime
            surfaces; replay byte-identical against the pinned digest;
            carriage through the ratified constructor; zero estate writes
            (TestRATDI2GoalToStrategyToProviderResult)
  Explicit-None posture — the WS-C disclosed dark posture carried through
            the generation entry: explicit-None working set → lens →
            synthesis → goal → strategy → provider execution resolves
            without fabrication
            (TestRATDI2ExplicitNoneProviderIntegration)

Deferred to successor WS-D stages (not partial failures of RS-9/RS-10):
  RAT-D-G4..G8 (proposal production RS-11, candidate construction RS-13,
  Engram candidate construction RS-14, governance handoff RS-15, full
  replay chain), RAT-D-D1/D2/D4/D5/D6 (already covered at RS-7/RS-8 where
  applicable — D1/D2 passed there; D4..D6 are candidate-era postures),
  RAT-D-F2..F4/F6/F8 (proposal/candidate self-promotion, confidence
  governance, replay mutation, governance bypass — candidate-era and
  replay-chain postures), RAT-D-I1 (passed in the RS-7/RS-8 estate),
  RAT-D-I3..I8. These are genuine behaviours of RS-11 onward; the RS-9/
  RS-10 gate ("Can the runtime execute a declared provider deterministically
  and validate its output into a replayable, attributable, bounded
  Understanding Result?") is satisfied in full.

Gates (all GREEN at report time)
--------------------------------
  gofmt                            internal/generation gofmt-clean
  go vet ./internal/generation/    clean
  go test ./internal/generation/   PASS (16 pinned RS-9/RS-10 tests +
                                   RS-7/RS-8 suite; 32 pass entries incl.
                                   subtests)
  go test -p 1 ./...               all 41 packages PASS (solo sequential
                                   run; postgres corpus collides only under
                                   package concurrency — pre-existing
                                   provider-test topology, not introduced
                                   by this stage)
  go test -race -p 1 ./...         NOT RE-RUN — the race battery passed in
                                   full at the RS-7/RS-8 gate and the
                                   Authority directed it stand; no new
                                   concurrency surfaces were introduced by
                                   RS-9/RS-10 (single-threaded deterministic
                                   execution, no goroutines, no shared
                                   mutable state)
  go run ./cmd/registergen -verify   PASS (empty diff — register revision
                                   18 held; RS-9/RS-10 introduce no record
                                   classes — conditions only)
  go run ./cmd/behaviourgen -verify  PASS (empty diff)
  AB-3 absence gate                clean — no identifier in
                                   internal/generation/ contains
                                   federat / collaborat / crossestate /
                                   crossboundary

Disclosures
-----------
  D1 · RS-9/RS-10 hold conditions, never records. The ProviderExecution
    and UnderstandingResult are runtime conditions digested into event
    carriage via the ratified understandingevent.WithUnderstandingProvider
    constructor; no store write exists in any stage signature, and the
    integration tests assert zero estate writes.

  D2 · The Echo provider is a disclosed deterministic posture (UR-01 C5):
    the admitted estate echoed verbatim in selection order. It is the
    execution-seam occupant under the hold, not a claim of interpretive
    capability. Real-LLM validation will occupy the same Provider
    interface under explicit Authority confirmation only.

  D3 · Evidence anchoring is quotation-only over the admitted estate;
    locator-bearing references are refused as a visibility bypass
    (RAT-D-F7 posture) — the provider cannot reach beyond what the
    perspective layer admitted (DG-09).

  D4 · Producer confidence recommendations are optional strings carried
    verbatim from the provider document; absent means absent, never
    inferred, and they are recommendations only — never canonical
    confidence (WS-D-UR-01 UR-2).

  D5 · RS-12 numbering gap stands as previously disclosed (no inference).

Real-LLM hold
-------------
The ADDENDUM-03 §2 and ADDENDUM-04 §2 execution holds REMAIN IN FORCE and
were honored throughout: no provider execution against a real model, no
prompt executed against a real model, no external provider contact.
WS-D-LLM-D1 (Prompt Review Matrix), WS-D-LLM-D2 (Prompt Correction Report),
WS-D-LLM-D3 (Structured Response Assessment), WS-D-LLM-D4 (Understanding
Result Suitability Report) and WS-D-LLM-D5 (Provider Behaviour Assessment)
remain HELD for the validation phase, pending explicit Authority
confirmation immediately prior to execution. The Provider interface is the
declared seam for that phase; the Echo provider demonstrates the contract
without touching it.

Acceptance position
-------------------
WS-D RS-9 Provider Execution + RS-10 Understanding Result
COMPLETE · REVIEW-READY · UNCOMMITTED

The realised runtime chain is now RS-2 → RS-10: Understanding Event,
Perspective Execution, Initial Working Set, Lens Chain Execution,
Interpretive Synthesis, Reasoning Goal Resolution, Understanding Strategy
Resolution, Provider Execution, Understanding Result — with RS-11 onward
(proposal, candidate, Engram candidate construction and governance
handoff) the next WS-D stage scope. Awaiting the Authority's disposition.
No commit has been made; the entire estate (implementation, tests, this
report and all propagation records) rides the next preservation grant.
