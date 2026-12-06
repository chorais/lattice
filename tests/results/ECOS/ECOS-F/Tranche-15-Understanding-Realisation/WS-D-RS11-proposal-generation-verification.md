ECOS-F:15 · WS-D · RS-11 Execution Receipt
Derived Assertion Proposal Generation
=============================================

Milestone:     WS-D generation stage RS-11 (deterministic, local)
Workstream:    WS-D Understanding Generation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01
Addenda:       ADDENDUM-01 (WS-D Verification Matrix) · ADDENDUM-03
               (Real LLM Validation & Prompt Discipline — hold) ·
               ADDENDUM-04 (Understanding Result Structure & LLM Output
               Contract) · ADDENDUM-05 (RS-11 Derived Assertion Proposal
               Generation — this stage's commission)
Fixed input:   RS-7/RS-8 COMPLETE · ACCEPTED
               (AUTHORITY-ECOS-F-15-WS-D-RS7-RS8-DISPOSITION-01) ·
               RS-9/RS-10 COMPLETE · ACCEPTED (Authority acceptance
               recorded in session — no formal disposition act supplied,
               disclosed) · WS-D-UR-01 APPROVED
               (AUTHORITY-ECOS-F-15-WS-D-UR-01-DISPOSITION-01) — the
               ADDENDUM-05 §11 readiness gate is satisfied
Runtime stage: DG-10 RS-11 Derived Assertion Proposal Generation (owner
               WS-D); RS-13/RS-14/RS-15 remain out of RS-11 scope
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Stage posture
-------------
RS-11 is the first stage in the Understanding Runtime capable of producing
candidate knowledge artefacts, and therefore the stage where the
Generation/Governance boundary is established and enforced (ADDENDUM-05
§12). RS-11 owns exactly one transform: Understanding Result → Derived
Assertion Proposals. The provider content flows verbatim from the validated
RS-10 result into the proposal estate; the runtime derives only ordinals,
lineage pins, attribution and digests. Every RS-10 validation floor is
re-verified fail-closed at RS-11 (defence in depth).

The boundary is structural, not conventional:

  Proposal ≠ Candidate ≠ Assertion (PI-P2) — DerivedAssertionProposal and
  ProposalEstate declare no governance-decision surface and expose no
  promotion path; the estate carriage names only lineage, attribution,
  the disclosed boundary and per-proposal digests; the register is
  untouched (assertNoEstateWrites across the suite — no FA-ASSERTION, no
  FA-ENGRAM). Promotion occurs only through RS-13..RS-15 under governance,
  and the boundary stating this is carried on every estate
  (ProposalGovernanceBoundary) — visible, replayable, enforceable.

Implementation estate (all UNCOMMITTED, riding the next grant):

  internal/generation/proposal.go
      RS-11. ProposalGovernanceBoundary (disclosed boundary constant).
      DerivedAssertionProposal condition — Ordinal (0-based contiguous),
      Class (strategy-declared), Statement (verbatim), EvidenceOrdinals
      (result-anchored), StatusRecommendation (recommendation, never a
      decision), optional ProducerConfidenceRecommendation
      (optional-means-optional), lineage pins (Result/Goal/Strategy/
      WorkingSet digests — PI-P4), DP-ID-E attribution, Digest.
      ProposalEstate condition — proposals, lineage, attribution,
      GovernanceBoundary, Digest; Empty() (disclosed no-proposals
      posture); Carriage() (self-explaining audit mapping, RAT-RS11-G5).
      GenerateProposals() — nil floors, lineage-mismatch floors
      (RAT-RS11-F1), vocabulary re-verification (C6; RAT-RS11-F5), blank
      statement/confidence floors, evidence-range anchoring (DG-09).
      ReplayProposals() — drift refusal, never silent re-generation
      (RAT-RS11-D4; AC-RS11-10; UR-F3).
  internal/generation/proposal_test.go
      The executed RAT-RS11 golden/dark/failure estate (11 pinned tests).
  internal/generation/acceptance_test.go (RS-11 section)
      The executed RAT-RS11-I1..I5 integration estate (5 pinned tests).
  internal/generation/doc.go
      Package discipline header updated — realised stage chain RS-2..RS-11
      and the RS-11 verification estate.

Doctrine consumed as fixed (no closed DG determination reopened):

  DG-08  identity & attribution — one DP-ID-E attribution across the
         generation chain, inherited from the resolved intent
  DG-09  visibility — proposals anchor to the result's admitted evidence
         only (DG-09 anchoring enforced at RS-10, re-verified at RS-11)
  DG-10  runtime mapping — RS-11 owned by WS-D; RS-13/RS-14/RS-15 remain
         future WS-D stage scope
  WS-D-UR-01  nine-section contract consumed as validated; strategy-
         declared vocabularies (C6); optional-means-optional producer
         confidence; no wall clock; byte-identical replay; Proposal ≠
         Candidate ≠ Assertion
  ADDENDUM-05  proposal invariants PI-P1..P4; the Generation/Governance
         boundary visible, replayable and enforceable
  Register revision 18  no new contract classes; proposals are conditions,
         never records

Verification estate (ADDENDUM-05 mapping)
-----------------------------------------
Golden
  RAT-RS11-G1  Understanding Result produces proposals — one proposal per
               result assertion, content carried verbatim, ordinals
               0-based contiguous (TestRS11ProposalsGolden)
  RAT-RS11-G2  Proposal lineage complete — Result/Goal/Strategy/
               WorkingSet digests pinned per proposal and per estate
               (PI-P4) (TestRS11ProposalsGolden)
  RAT-RS11-G3  Proposal attribution complete — DP-ID-E across the chain
               (TestRS11ProposalsGolden)
  RAT-RS11-G4  Proposal replay complete — deterministic regeneration and
               ratified replay reproduce the pinned digest byte-identically
               (UR-F3) (TestRS11ProposalReplayGolden)
  RAT-RS11-G5  Proposal audit reconstruction complete — the persisted event
               carriage plus the estate carriage reconstruct the chain
               without external state (MC14-F1 posture)
               (TestRS11ProposalAuditReconstruction)

Dark-path
  RAT-RS11-D1  No proposals generated → explicit empty estate: Empty()
               disclosed, deterministic digest, replayable; nothing
               fabricated (TestRS11D1NoProposalsExplicitResult)
  RAT-RS11-D2  Proposal confidence absent → absence preserved, never
               defaulted (DP-DA-G/ACM-4)
               (TestRS11D2ConfidenceAbsentPreserved)
  RAT-RS11-D3  Proposal with no recommendation → replay complete; absence
               is part of the digested content
               (TestRS11D3NoRecommendationReplays)
  RAT-RS11-D4  Historical proposal replay → equivalent reconstruction;
               divergent pinned digest refused as replay drift
               (TestRS11D4HistoricalReplay)

Failure
  RAT-RS11-F1  Proposal fabricates lineage → refused — strategy/execution/
               result must pin one identical lineage; mismatch anywhere
               refuses the estate (TestRS11F1FabricatedLineageRefused)
  RAT-RS11-F2  Proposal self-promotes → structurally refused — the proposal
               and estate surfaces name no governance-decision field; the
               status recommendation is carried as a recommendation
               (TestRS11F2SelfPromotionRefused)
  RAT-RS11-F3/F4  Proposal becomes candidate/assertion automatically →
               structurally refused — no promotion path exists, no register
               writes (zero FA-ASSERTION/FA-ENGRAM), no candidate/assertion
               consumption surface on the estate; the boundary names
               RS-13..RS-15 as the only promotion path
               (TestRS11F3F4NoAutomaticPromotion)
  RAT-RS11-F5  Provider injects authority → refused fail-closed —
               vocabulary-external proposal class and status recommendation
               refused at RS-11 even though RS-10 already enforced
               membership (defence in depth)
               (TestRS11F5ProviderAuthorityRefused)

Integration
  RAT-RS11-I1  Perspective → Result → Proposal — one working-set digest
               pinned by the goal, the execution and the estate
               (TestRATRS11I1PerspectiveToResultToProposal)
  RAT-RS11-I2  Lens → Result → Proposal — lens synthesis digest pinned by
               the goal; goal digest pinned by execution and estate
               (TestRATRS11I2LensToResultToProposal)
  RAT-RS11-I3  Result → Proposal → Replay — replay entry byte-identical;
               cross-stage determinism over a fresh provider execution
               (TestRATRS11I3ResultToProposalToReplay)
  RAT-RS11-I4  Proposal → Candidate Consumption Boundary — conditions only,
               register untouched, boundary disclosed
               (TestRATRS11I4CandidateConsumptionBoundary)
  RAT-RS11-I5  Event → Result → Proposal → Audit Chain — event carriage
               pins goal/strategy/result digests; estate pins the same
               lineage; reconstructable from persisted records alone
               (TestRATRS11I5EventToResultToProposalAuditChain)

Deliverables note (ADDENDUM-05 §4): WS-D-RS11-D1 (generation model) and
D2 (validation rules) are realised in proposal.go; D3 (replay model) is
ReplayProposals + the determinism estate; D4 (attribution report) and D5
(audit report) are the estate Carriage() mappings exercised by
RAT-RS11-G3/G5/I5; D6 (this verification report) completes the set. No
separate reference guide was commissioned for RS-11 (§4 lists D1..D6 only).

Gates (all GREEN at report time)
--------------------------------
  gofmt                            internal/generation gofmt-clean
  go vet ./internal/generation/    clean
  go test ./internal/generation/   PASS (42 pinned tests; 16 RS-11)
  go test -count=1 -p 1 ./...      all 41 packages PASS (solo sequential
                                   run; postgres corpus collides only under
                                   package concurrency — pre-existing
                                   provider-test topology, not introduced
                                   by this stage)
  go test -race -p 1 ./...         NOT RE-RUN — stands per the Authority's
                                   directive; passed in full at the RS-7/RS-8
                                   gate and no concurrency surfaces have been
                                   introduced by any generation stage since
                                   (single-threaded deterministic execution,
                                   no goroutines, no shared mutable state)
  go run ./cmd/registergen -verify   PASS (empty diff — register revision
                                   18 held; RS-11 introduces no record
                                   classes — conditions only)
  go run ./cmd/behaviourgen -verify  PASS (empty diff)
  AB-3 absence gate                clean — no identifier in
                                   internal/generation/ contains
                                   federat / collaborat / crossestate /
                                   crossboundary

Disclosures
-----------
  D1 · RS-11 holds conditions, never records. The proposal estate enters
    no register; no store access exists in any stage signature; the suite
    asserts zero estate writes (no FA-ASSERTION, no FA-ENGRAM) across
    generation, replay and integration paths.

  D2 · The Generation/Governance boundary is a carried disclosure, not an
    implied one: ProposalGovernanceBoundary is pinned in every estate and
    its digest, and the carriage names no governance-decision surface.

  D3 · RS-11 re-verifies the RS-10 floors (vocabulary, statement, evidence
    anchoring, optional-means-optional confidence) fail-closed — defence in
    depth, not duplication: a tampered or mis-pinned lineage cannot reach
    the proposal estate (RAT-RS11-F1/F5).

  D4 · RS-9/RS-10 acceptance was communicated by the Authority in session
    without a formal disposition act document; the acceptance is recorded
    in the programme record (session-log §134) and disclosed here as the
    fixed-input basis for the ADDENDUM-05 §11 readiness gate.

  D5 · RS-12 numbering gap stands as previously disclosed (no inference).

Real-LLM hold
-------------
The ADDENDUM-03 §2 and ADDENDUM-04 §2 execution holds REMAIN IN FORCE and
were honored throughout: no provider execution against a real model, no
prompt executed against a real model, no external provider contact.
WS-D-LLM-D1..D5 remain HELD for the validation phase, pending explicit
Authority confirmation immediately prior to execution. RS-11 is a
deterministic local transform over the validated result; it required no
provider surface beyond the disclosed echo posture.

Acceptance position
-------------------
WS-D RS-11 Derived Assertion Proposal Generation
COMPLETE · REVIEW-READY · UNCOMMITTED

The realised runtime chain is now RS-2 → RS-11: Understanding Event,
Perspective Execution, Initial Working Set, Lens Chain Execution,
Interpretive Synthesis, Reasoning Goal Resolution, Understanding Strategy
Resolution, Provider Execution, Understanding Result, Derived Assertion
Proposal Generation — with RS-13 (Derived Assertion Candidate
Construction), RS-14 (Engram Candidate Construction) and RS-15 (Governance
Handoff) the next WS-D stage scope. Awaiting the Authority's disposition.
No commit has been made; the entire estate (implementation, tests, this
report and all propagation records) rides the next preservation grant.
