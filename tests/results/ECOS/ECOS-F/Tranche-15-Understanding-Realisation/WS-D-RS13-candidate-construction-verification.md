ECOS-F:15 · WS-D · RS-13 Execution Receipt
Derived Assertion Candidate Construction
=============================================

Milestone:     WS-D generation stage RS-13 (deterministic, local)
Workstream:    WS-D Understanding Generation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01
Addenda:       ADDENDUM-01 (WS-D Verification Matrix) · ADDENDUM-03
               (Real LLM Validation & Prompt Discipline — hold) ·
               ADDENDUM-04 (Understanding Result Structure & LLM Output
               Contract) · ADDENDUM-06 (RS-13 Derived Assertion Candidate
               Construction — this stage's commission) · ADDENDUM-07
               (RS-13 Acceptance Gates) · ADDENDUM-08 (RS-13
               Implementation Authorisation — this stage's authorisation)
Fixed input:   RS-7/RS-8 COMPLETE · ACCEPTED
               (AUTHORITY-ECOS-F-15-WS-D-RS7-RS8-DISPOSITION-01) ·
               RS-9/RS-10 COMPLETE · ACCEPTED (Authority acceptance
               recorded in session — no formal disposition act supplied,
               disclosed) · RS-11 COMPLETE · ACCEPTED
               (AUTHORITY-ECOS-F-15-WS-D-RS11-DISPOSITION-01) ·
               WS-D-UR-01 APPROVED (WS-D-UR-01-DISPOSITION-01) — the
               ADDENDUM-08 §2 readiness gate is recorded SATISFIED
Runtime stage: DG-10 RS-13 Derived Assertion Candidate Construction (owner
               WS-D); RS-14/RS-15 remain out of RS-13 scope (ADDENDUM-08
               §3 authorises no additional scope)
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Stage posture
-------------
RS-13 is the first runtime stage that produces Candidate Knowledge
Artefacts, and is therefore held to the ADDENDUM-07 high-scrutiny gates
(A–E) rather than routine transformation verification. RS-13 owns exactly
one transform: Derived Assertion Proposal → Derived Assertion Candidate.
The candidate is Constructed — never Invented (ADDENDUM-08 §5): every
field traces to proposal content, result content, lineage, attribution or
evidence through a deterministic transform, and no re-derivation,
re-classification or re-interpretation of upstream data is performed
(ADDENDUM-08 §4). All RS-11 floors are re-verified fail-closed at RS-13
(defence in depth, consistent with the accepted RS11-F3 posture).

The governing invariant remains structural, not conventional:

  Proposal ≠ Candidate ≠ Assertion (CI-4/CI-5) — DerivedAssertionCandidate
  and CandidateEstate declare no governance-decision surface and expose no
  promotion path; the candidate carriage carries Content (proposal
  Statement verbatim), Status (the ratified WS-B-5-D3 field, populated
  with the proposal's StatusRecommendation as a recommendation — never a
  decision), optional Producer Confidence Recommendation (absent remains
  absent), Lineage (Understanding Event, Produced By, Evidence References
  — CI-2), attribution and digests; the estate carriage names only
  lineage, attribution, the disclosed boundary and the consumed proposal
  estate digest; the register is untouched (assertNoEstateWrites across
  the suite — no FA-ASSERTION, no FA-ENGRAM, no FA-UNDERSTANDING-EVENT).
  Candidates enter Engram construction (RS-14) and the governance handoff
  (RS-15) unchanged, and only governance promotes. This boundary is
  carried on every estate (CandidateGovernanceBoundary) — visible,
  replayable, enforceable (Gate E).

Implementation estate (all UNCOMMITTED, riding the next grant):

  internal/generation/candidate.go
      RS-13. CandidateGovernanceBoundary (disclosed boundary constant).
      CandidateEvidence — Ordinal, Reference (resolved from the result's
      admitted §Evidence entries — consumed, never re-derived), Quote.
      CandidateLineage — Understanding Event, Produced By, Evidence
      References (CI-2). DerivedAssertionCandidate condition — Ordinal
      (0-based contiguous), Content (Statement verbatim), Status
      (recommendation carrier), optional ProducerConfidenceRecommendation
      (optional-means-optional), Lineage, Result/Goal/Strategy/
      WorkingSetDigest pins, RequestedBy/ExecutedBy attribution, Digest;
      Carriage() (self-explaining audit mapping — Gate D).
      CandidateEstate condition — candidates, consumed ProposalEstateDigest,
      lineage pins, attribution, GovernanceBoundary, Digest; Empty()
      (disclosed no-candidates posture); Carriage().
      GenerateCandidates() — nil floors, estate-boundary floor
      (RAT-RS13-F4), lineage-match floors across estate↔strategy↔
      execution↔result (RAT-RS13-F1), estate digest self-reproduction and
      per-proposal digest reproduction (tamper floors), event floors
      (event Id, event-carried Result/Goal/Working Set digests and
      Strategy digest must match the consumed chain), per-proposal RS-11
      floors re-verified (ordinals, vocabularies, statement, PCR
      optional-means-optional, evidence-range anchoring).
      ReplayCandidates() — drift refusal, never silent re-generation
      (RAT-RS13-F5; AC-RS13-10).
  internal/generation/candidate_test.go
      The executed RAT-RS13 golden/dark/failure estate (13 pinned tests).
  internal/generation/acceptance_test.go (RS-13 section)
      The executed RAT-RS13-I1..I6 integration estate (6 pinned tests).
  internal/generation/doc.go
      Package discipline header updated — realised stage chain RS-2..RS-13
      and the RS-13 verification estate.

Doctrine consumed as fixed (no closed DG determination reopened):

  DG-04 / WS-B-5 / M-B5-2  the already-ratified candidate representation —
         the derived assertion candidate shape, carriage fields and the
         "Status" recommendation carrier (ADDENDUM-06 §1); no new
         candidate representation invented
  DG-08  identity & attribution — one attribution chain inherited from
         the resolved intent through proposal into candidate
  DG-09  visibility — evidence references resolve only to the result's
         admitted §Evidence entries; no visibility expansion
  DG-10  runtime mapping — RS-13 owned by WS-D; RS-14 (Engram Candidate
         Construction) and RS-15 (Governance Handoff) remain future
         stage scope
  WS-D-UR-01  nine-section contract consumed as validated; no wall clock;
         byte-identical replay; Proposal ≠ Candidate ≠ Assertion
  ADDENDUM-06  candidate invariants CI-1..CI-5
  ADDENDUM-07  acceptance Gates A–E; automatic failure conditions
  ADDENDUM-08  constructed-never-invented rule; fixed-inputs-exactly rule;
         no additional scope
  Register revision 18  no new contract classes; candidates are
         conditions, never records

Verification estate (ADDENDUM-06 §8–§11 / ADDENDUM-07 mapping)
--------------------------------------------------------------
Gates A–E (ADDENDUM-07 §3):
  Gate A  Candidate Construction — RAT-RS13-G1/G6
  Gate B  Candidate Lineage — RAT-RS13-G2/G3 (event, provider, evidence
          lineage complete)
  Gate C  Candidate Replay — RAT-RS13-G4/D3 (no fabrication, no mutation)
  Gate D  Candidate Audit — RAT-RS13-G5/D4
  Gate E  Governance Boundary — RAT-RS13-F2/F3/F4

Golden
  RAT-RS13-G1  Proposal produces candidate — one candidate per proposal,
               constructed never invented, content carried verbatim,
               ordinals 0-based contiguous (TestRS13CandidatesGolden)
  RAT-RS13-G2  Candidate lineage complete — Understanding Event / Produced
               By / Evidence References per candidate (CI-2), plus
               Result/Goal/Strategy/WorkingSet digests per candidate and
               per estate (TestRS13CandidatesGolden)
  RAT-RS13-G3  Candidate attribution complete — attribution carried
               through the generation chain
               (TestRS13CandidatesGolden)
  RAT-RS13-G4  Candidate replay complete — deterministic regeneration and
               ratified replay reproduce the pinned digest byte-identically
               (TestRS13CandidateReplayGolden)
  RAT-RS13-G5  Candidate audit reconstruction complete — the persisted
               event carriage plus the candidate carriage reconstruct the
               chain without external state (Gate D)
               (TestRS13CandidateAuditReconstruction)
  RAT-RS13-G6  Proposal → Candidate mapping complete — Content =
               Statement, Status = StatusRecommendation (as
               recommendation), lineage mapped one-to-one
               (TestRS13ProposalCandidateMappingComplete)

Dark-path
  RAT-RS13-D1  No candidates produced → explicit empty estate: Empty()
               disclosed, deterministic digest, replayable; nothing
               fabricated (TestRS13D1NoCandidatesExplicitResult)
  RAT-RS13-D2  Candidate with confidence recommendation absent → absence
               preserved, never defaulted; carriage discloses "absent"
               (TestRS13D2ConfidenceAbsentPreserved)
  RAT-RS13-D3  Historical candidate replay → equivalent reconstruction;
               divergent pinned digest refused as replay drift
               (TestRS13D3HistoricalReplay)
  RAT-RS13-D4  Candidate with minimal lawful lineage → one admitted item,
               one evidence entry, one proposal — replay and audit succeed
               at the CI-2 minimum (TestRS13D4MinimalLawfulLineage)

Failure
  RAT-RS13-F1  Candidate fabricates lineage → refused fail-closed — five
               vectors exercised: tampered estate digest; fabricated
               proposal digest with recomputed estate digest;
               lineage-mismatched estate; alien event carrying foreign
               digests; anonymous event — all refused
               (TestRS13F1FabricatedLineageRefused)
  RAT-RS13-F2  Candidate self-promotes → structurally refused — no
               governance-decision surface exists on the candidate or
               estate carriage; the reserved-key scan (canonical
               confidence / fact status / visibility / approval / authority
               / promotion) is clean; Status is the ratified WS-B-5-D3
               recommendation carrier, not a decision
               (TestRS13F2SelfPromotionRefused)
  RAT-RS13-F3  Candidate becomes assertion automatically → structurally
               refused — no assertion surface on the carriage, no register
               writes (zero FA-ASSERTION/FA-ENGRAM), boundary names the
               assertion posture
               (TestRS13F3NoAutomaticAssertion)
  RAT-RS13-F4  Governance information injected → refused fail-closed — an
               estate whose GovernanceBoundary has been mutated to carry
               provider-assigned governance semantics is refused
               (TestRS13F4GovernanceInjectionRefused)
  RAT-RS13-F5  Replay fabricates candidate data → refused — replay against
               a divergent pinned digest refuses as replay drift, never
               silently regenerates
               (TestRS13F5ReplayFabricationRefused)

Integration
  RAT-RS13-I1  Perspective → Result → Proposal → Candidate — one working-
               set digest pinned by goal, execution, proposal estate and
               candidate estate; generation lineage identical across both
               estates (TestRATRS13I1PerspectiveToResultToProposalToCandidate)
  RAT-RS13-I2  Event → Proposal → Candidate — the persisted event carriage
               pins the generation chain; every candidate pins the source
               event (TestRATRS13I2EventToProposalToCandidate)
  RAT-RS13-I3  Replay → Proposal → Candidate — both replay entries
               byte-identical over a fresh replay pass
               (TestRATRS13I3ReplayToProposalToCandidate)
  RAT-RS13-I4  Proposal → Candidate Consumption Boundary — one-to-one
               consumption, register untouched, boundary disclosed
               (TestRATRS13I4ProposalToCandidateConsumptionBoundary)
  RAT-RS13-I5  Event → Result → Proposal → Candidate → Audit Chain — the
               candidate carriage reconstructs the chain from the
               persisted event carriage and the consumed proposal estate
               alone (TestRATRS13I5EventToResultToProposalToCandidateAuditChain)
  RAT-RS13-I6  Candidate → Future Engram Candidate Consumption (boundary
               verification only, ADDENDUM-06 §11) — every candidate
               carries the ratified WS-B-5-D3 consumption fields (Content,
               Status, Producer Confidence Recommendation, Understanding
               Event, Produced By, Evidence References) with evidence
               references as complete mappings
               (TestRATRS13I6EngramConsumptionBoundary)

Deliverables note (ADDENDUM-06 §5): WS-D-RS13-D1 (construction model) and
D2 (validation rules) are realised in candidate.go; D3 (replay model) is
ReplayCandidates + the determinism estate; D4 (lineage matrix) is the
lineage pinning and carriage mappings exercised by RAT-RS13-G2/G3/I2/I5;
D5 (audit report) is the carriage audit reconstruction exercised by
RAT-RS13-G5/D4/I5; D6 (this verification report) completes the set. No
separate reference guide was commissioned for RS-13 (§5 lists D1..D6 only).

Gates (all GREEN at report time)
--------------------------------
  gofmt                            internal/generation gofmt-clean
  go vet ./internal/generation/    clean
  go test ./internal/generation/   PASS (67 pinned tests; 19 RS-13: 13
                                   golden/dark/failure + 6 integration)
  go test -count=1 -p 1 ./...      all packages PASS (solo sequential run;
                                   postgres corpus collides only under
                                   package concurrency — pre-existing
                                   provider-test topology, not introduced
                                   by this stage)
  go test -race -p 1 ./...         NOT RE-RUN — stands per the Authority's
                                   standing directive; no concurrency
                                   surfaces have been introduced by any
                                   generation stage (single-threaded
                                   deterministic execution, no goroutines,
                                   no shared mutable state)
  go run ./cmd/registergen -verify   PASS (empty diff — register revision
                                   18 held; RS-13 introduces no record
                                   classes — conditions only)
  go run ./cmd/behaviourgen -verify  PASS (empty diff, 0 orphans)
  AB-3 absence gate                clean — no identifier in
                                   internal/generation/ contains
                                   federat / collaborat / crossestate /
                                   crossboundary

Disclosures
-----------
  D1 · RS-13 holds conditions, never records. The candidate estate enters
    no register; no store access exists in any stage signature; the suite
    asserts zero estate writes (no FA-ASSERTION, no FA-ENGRAM, no
    FA-UNDERSTANDING-EVENT) across generation, replay and integration
    paths.

  D2 · The Generation/Governance boundary is a carried disclosure, not an
    implied one: CandidateGovernanceBoundary is pinned in every estate and
    its digest, and neither the candidate nor the estate carriage names a
    governance-decision surface (Gate E).

  D3 · The ratified candidate field "Status" is the WS-B-5-D3
    recommendation carrier, populated with the proposal's
    StatusRecommendation as a recommendation. It is not a governance
    decision and is therefore lawfully excluded from the reserved-key
    scan (the reserved tokens "fact status", "approval state", "authority"
    and friends are scanned independently).

  D4 · RS-13 re-verifies the RS-11 floors (vocabulary, statement,
    evidence anchoring, optional-means-optional confidence) and the
    lineage chain fail-closed — defence in depth, not duplication: a
    tampered or mis-pinned lineage cannot reach the candidate estate
    (RAT-RS13-F1/F4).

  D5 · RS-14 (Engram Candidate Construction) is NOT started. ADDENDUM-08
    §3 authorises RS-13 scope only ("No additional scope is authorised");
    RS-14 awaits its own commission detail. The RS-13 → RS-14 surface is
    verified at the consumption boundary only (RAT-RS13-I6).

  D6 · RS-12 numbering gap stands as previously disclosed (no inference).

Real-LLM hold
-------------
The ADDENDUM-03 §2 and ADDENDUM-04 §2 execution holds REMAIN IN FORCE and
were honored throughout: no provider execution against a real model, no
prompt executed against a real model, no external provider contact.
WS-D-LLM-D1..D5 remain HELD for the validation phase, pending explicit
Authority confirmation immediately prior to execution. RS-13 is a
deterministic local transform over the validated proposal estate; it
required no provider surface beyond the disclosed echo posture.

Acceptance position
-------------------
WS-D RS-13 Derived Assertion Candidate Construction
COMPLETE · REVIEW-READY · UNCOMMITTED

All ADDENDUM-07 Gates A–E pass, all Golden/Dark/Failure/Integration suites
pass, and no automatic failure condition (ADDENDUM-07 §7) has occurred.
The realised runtime chain is now RS-2 → RS-13: Understanding Event,
Perspective Execution, Initial Working Set, Lens Chain Execution,
Interpretive Synthesis, Reasoning Goal Resolution, Understanding Strategy
Resolution, Provider Execution, Understanding Result, Derived Assertion
Proposal Generation, Derived Assertion Candidate Construction — with
RS-14 (Engram Candidate Construction) and RS-15 (Governance Handoff) the
remaining WS-D stage scope. Awaiting the Authority's disposition. No
commit has been made; the entire estate (implementation, tests, this
report and all propagation records) rides the next preservation grant.
