ECOS-F:15 · WS-D · RS-14 Execution Receipt
Engram Candidate Construction
=============================================

Milestone:     WS-D generation stage RS-14 (deterministic, local)
Workstream:    WS-D Understanding Generation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-D-COMMISSION-01
Addenda:       ADDENDUM-01 (WS-D Verification Matrix) · ADDENDUM-03
               (Real LLM Validation & Prompt Discipline — hold) ·
               ADDENDUM-04 (Understanding Result Structure & LLM Output
               Contract) · ADDENDUM-09 (RS-14 Engram Candidate
               Construction — this stage's commission)
Fixed input:   RS-7/RS-8 COMPLETE · ACCEPTED
               (AUTHORITY-ECOS-F-15-WS-D-RS7-RS8-DISPOSITION-01) ·
               RS-9/RS-10 COMPLETE · ACCEPTED
               (AUTHORITY-ECOS-F-15-WS-D-RS9-RS10-DISPOSITION-01) ·
               RS-11 COMPLETE · ACCEPTED
               (AUTHORITY-ECOS-F-15-WS-D-RS11-DISPOSITION-01) ·
               RS-13 COMPLETE · ACCEPTED
               (AUTHORITY-ECOS-F-15-WS-D-RS13-DISPOSITION-01 — §9
               authorises RS-14 under the existing WS-D commission) ·
               WS-D-UR-01 APPROVED (WS-D-UR-01-DISPOSITION-01) — the
               ADDENDUM-09 readiness posture is recorded SATISFIED
Runtime stage: DG-10 RS-14 Engram Candidate Construction (owner WS-D);
               RS-15 remains out of RS-14 scope (ADDENDUM-09 §3 — RS-14
               owns Candidate → Engram Candidate only; RAT-RS14-I5 is
               boundary verification only and no RS-15 commission exists)
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Stage posture
-------------
RS-14 is the final generation stage before RS-15 Governance Handoff and
therefore establishes the complete governance-ready Understanding
artefact (ADDENDUM-09 §1). RS-14 owns exactly one transform: Derived
Assertion Candidate → Engram Candidate. One Engram Candidate condition
is assembled per generation chain, aggregating the whole consumed RS-13
CandidateEstate (EI-1 lists candidates plural). The Engram Candidate is
Constructed — never Invented: the fixed inputs (ADDENDUM-09 §4) are
consumed exactly as produced, without re-derivation — the Understanding
Event supplies the Perspective, Lens, Signal and Confidence lineage and
the Provider Provenance; the estate supplies the Derived Assertion
Candidates and the lineage pins.

The governing invariant remains structural, not conventional:

  Candidate ≠ Engram Candidate ≠ Assertion (EI-3/EI-4) — EngramCandidate
  declares no governance-decision surface and exposes no promotion path.
  The disclosed boundary is carried on every condition
  (EngramGovernanceBoundary): "Candidate != Engram Candidate !=
  Assertion — RS-14 assembles Engram Candidates only: no knowledge
  status, no assertion semantics, no promotion path; the Engram
  Candidate enters the governance handoff (RS-15) unchanged, and only
  governance promotes." The register is untouched (assertNoEstateWrites
  across the suite — no FA-ENGRAM, no FA-ASSERTION, no
  FA-UNDERSTANDING-EVENT); the Understanding Event's OutputEngram
  surface is untouched (this is a condition stage; FA-ENGRAM
  materialisation remains governance-side). The Engram Candidate enters
  the RS-15 governance handoff unchanged, and only governance promotes
  (Gate E).

Implementation estate (all UNCOMMITTED, riding the next grant):

  internal/generation/engram.go
      RS-14. EngramGovernanceBoundary (disclosed boundary constant).
      EngramPerspectiveLineage — Driving Perspective (nil = the
      explicit-None posture, ADR-0123 D-6, preserved never inferred),
      Perspective Contributors. EngramCandidate condition —
      UnderstandingEvent, PerspectiveLineage, LensLineage (event-carried
      Lens Chain consumed verbatim — the disclosed Serial empty-chain
      posture is carried as carried), SignalLineage, UnderstandingConfidence
      (absent remains absent; producer confidence recommendations ride
      the consumed candidates verbatim), EvidenceLineage (union of the
      consumed candidates' evidence references in candidate-then-citation
      order — consumed, never re-derived or de-duplicated;
      de-duplication would be re-derivation), DerivedAssertionCandidates
      (carried verbatim), ProviderProvenance, CandidateEstateDigest,
      Result/Goal/Strategy/WorkingSetDigest pins, RequestedBy/ExecutedBy
      attribution, KnowledgeState, GovernanceBoundary, Digest;
      Empty() (disclosed no-candidates posture — RAT-RS14-D1);
      Carriage() (self-explaining audit mapping — Gate D).
      GenerateEngramCandidate() — nil-estate floor; estate-boundary
      floor (RAT-RS14-F4); estate attribution floors (RequestedBy/
      ExecutedBy non-blank); estate digest self-reproduction and
      per-candidate digest reproduction (tamper floors, RAT-RS14-F1);
      event floors (non-anonymous event Id; event provider mapping pins
      Result/Goal/WorkingSet digests plus strategy digest match —
      RAT-RS14-F1); governance-injection floor (event attribution
      carrying "Reviewed By"/"Approved By" refused — RAT-RS14-F4);
      provider-authority floor (provider mapping keys scanned against
      the reserved governance keys — RAT-RS14-F6); blank
      UnderstandingConfidence refused.
      ReplayEngramCandidate() — drift refusal, never silent
      re-generation (RAT-RS14-F5; AC-RS14-10).
  internal/generation/engram_test.go
      The executed RAT-RS14 golden/dark/failure estate (16 pinned
      tests).
  internal/generation/acceptance_test.go (RS-14 section)
      The executed RAT-RS14-I1..I6 integration estate (6 pinned tests).
  internal/generation/doc.go
      Package discipline header updated — realised stage chain
      RS-2..RS-14 and the RS-14 verification estate.

Doctrine consumed as fixed (no closed DG determination reopened):

  WS-B-5   the accepted Engram Contract — the Engram Candidate consumes
           the ratified candidate shape and enters the handoff unchanged
           (ADDENDUM-09 §1)
  WS-B-2   identity & attribution — one attribution chain inherited
           from the resolved intent through proposal, candidate and
           engram candidate
  WS-B-4   the Understanding Event as the lineage source
  DG-08    identity & attribution — provider provenance is provenance,
           never authority (RAT-RS14-F6)
  DG-09    visibility — evidence lineage is the union of the consumed
           candidates' evidence references (already admitted at RS-10/
           RS-11/RS-13); no visibility expansion
  DG-10    runtime mapping — RS-14 owned by WS-D; RS-15 (Governance
           Handoff) remains the final WS-D stage
  WS-D-UR-01  nine-section contract consumed as validated; no wall
           clock; byte-identical replay
  ADDENDUM-09  engram invariants EI-1..EI-5; acceptance Gates A–E;
           automatic failure conditions; Real-LLM hold §14
  Register revision 18  no new contract classes; the Engram Candidate
           is a condition, never a record

Verification estate (ADDENDUM-09 §8–§12 mapping)
------------------------------------------------
Gates A–E (ADDENDUM-09 §12):
  Gate A  Construction — RAT-RS14-G1/G6
  Gate B  Lineage — RAT-RS14-G2/G7 (event, perspective, lens,
          confidence, evidence lineage complete and explainable)
  Gate C  Replay — RAT-RS14-G4/D3 (no fabrication, no mutation)
  Gate D  Audit — RAT-RS14-G5/I6
  Gate E  Governance Boundary — RAT-RS14-F2/F3/F4

Golden
  RAT-RS14-G1  Candidate produces Engram Candidate — one engram
               condition per generation chain aggregating the consumed
               estate, constructed never invented
               (TestRS14EngramCandidateGolden)
  RAT-RS14-G2  Engram lineage complete — Understanding Event,
               Perspective Lineage (driving + contributors), Lens
               Lineage, Signal Lineage, Confidence Lineage, Evidence
               Lineage, Derived Assertion Candidates, Provider
               Provenance and the full digest pin set per EI-1/EI-5
               (TestRS14EngramCandidateGolden)
  RAT-RS14-G3  Engram attribution complete — attribution carried
               through the generation chain
               (TestRS14EngramCandidateGolden)
  RAT-RS14-G4  Engram replay complete — deterministic regeneration and
               ratified replay reproduce the pinned digest
               byte-identically (TestRS14EngramReplayGolden)
  RAT-RS14-G5  Engram audit reconstruction complete — the engram
               carriage reconstructs the chain without external state
               (Gate D) (TestRS14EngramAuditReconstruction)
  RAT-RS14-G6  Candidate → Engram mapping complete — per-key carriage
               comparison against the consumed candidate carriages
               (TestRS14CandidateEngramMappingComplete)
  RAT-RS14-G7  Engram explainability complete — the carriage answers
               why it exists, how it was produced, what evidence and
               confidence existed and what lineage carried it (AC-RS14-11)
               (TestRS14EngramExplainability)

Dark-path
  RAT-RS14-D1  No candidates present → explicit empty posture: Empty()
               disclosed, deterministic digest, replayable; nothing
               fabricated (TestRS14D1NoCandidatesExplicitResult)
  RAT-RS14-D2  Confidence absent → absence preserved, never defaulted;
               the carriage discloses "absent" for both the
               Understanding Confidence lineage and per-candidate
               producer confidence recommendations
               (TestRS14D2ConfidenceAbsentPreserved)
  RAT-RS14-D3  Historical engram replay → equivalent reconstruction;
               divergent pinned digest refused as replay drift
               (TestRS14D3HistoricalReplay)
  RAT-RS14-D4  Minimal lawful lineage → one admitted item, one evidence
               entry, one candidate — replay and audit succeed at the
               EI-5 minimum (TestRS14D4MinimalLawfulLineage)
  RAT-RS14-D5  Explicit-None Perspective lineage → the nil driving
               perspective is preserved as disclosed absence, never
               inferred (ADR-0123 D-6); replay and audit succeed
               (TestRS14D5ExplicitNonePerspective)

Failure
  RAT-RS14-F1  Engram fabricates lineage → refused fail-closed — four
               vectors exercised: tampered estate digest; fabricated
               candidate digest with recomputed estate digest; alien
               event carrying foreign lineage pins; anonymous event —
               all refused (TestRS14F1FabricatedLineageRefused)
  RAT-RS14-F2  Engram self-promotes → structurally refused — no
               governance-decision surface exists on the engram
               carriage; the reserved-key scan (canonical confidence /
               fact status / visibility / approval state / authority /
               promotion) is clean; the boundary constant names the
               promotion posture explicitly
               (TestRS14F2SelfPromotionRefused)
  RAT-RS14-F3  Engram becomes assertion automatically → structurally
               refused — no assertion surface on the carriage, no
               register writes (zero FA-ASSERTION/FA-ENGRAM), boundary
               names the assertion posture (TestRS14F3NoAutomaticAssertion)
  RAT-RS14-F4  Governance information injected → refused fail-closed —
               a mutated estate boundary is refused, and an event
               attribution carrying governance roles (Reviewed By /
               Approved By) is refused
               (TestRS14F4GovernanceInjectionRefused)
  RAT-RS14-F5  Replay fabricates engram data → refused — replay against
               a divergent pinned digest refuses as replay drift, never
               silently regenerates
               (TestRS14F5ReplayFabricationRefused)
  RAT-RS14-F6  Provider authority leakage → refused fail-closed — a
               provider provenance mapping naming a reserved governance
               surface ("Authority") is refused; providers remain
               execution surfaces, never authority surfaces
               (TestRS14F6ProviderAuthorityLeakage)

Integration
  RAT-RS14-I1  Perspective → Result → Proposal → Candidate → Engram
               Candidate — one working-set digest pinned by execution,
               proposal estate, candidate estate and engram candidate;
               generation lineage identical across all three estates
               (TestRATRS14I1PerspectiveToResultToProposalToCandidateToEngram)
  RAT-RS14-I2  Event → Proposal → Candidate → Engram Candidate — the
               persisted event carriage pins the generation chain; the
               engram and every consumed candidate pin the source event
               (TestRATRS14I2EventToProposalToCandidateToEngram)
  RAT-RS14-I3  Replay → Proposal → Candidate → Engram Candidate — the
               complete replay chain (ReplayProposals →
               ReplayCandidates → ReplayEngramCandidate) is
               byte-identical over a fresh replay pass (UR-F3)
               (TestRATRS14I3FullReplayChain)
  RAT-RS14-I4  Confidence → Candidate → Engram Candidate — a provider
               producer confidence recommendation is carried verbatim
               proposal → candidate → engram carriage while the
               Understanding Confidence lineage surface is disclosed
               independently; the recommendation is never canonical
               confidence (TestRATRS14I4ConfidenceLineageAcrossChain)
  RAT-RS14-I5  Engram Candidate → Future Governance Handoff (boundary
               verification only, ADDENDUM-09 §11) — the carriage
               carries the complete governance-ready surface and names
               no governance-decision surface; the boundary discloses
               the RS-15 handoff posture
               (TestRATRS14I5GovernanceHandoffBoundary)
  RAT-RS14-I6  End-to-End Audit Chain: Event → Result → Proposal →
               Candidate → Engram Candidate — the engram carriage
               reconstructs the chain from the persisted event carriage
               and the consumed candidate estate alone; every consumed
               candidate digest and the evidence lineage reconstruct
               per-key (Gate D) (TestRATRS14I6EndToEndAuditChain)

Deliverables note (ADDENDUM-09 §6): WS-D-RS14-D1 (construction model)
and the D2 lineage matrix surfaces are realised in engram.go; D3 (replay
model) is ReplayEngramCandidate + the determinism estate; D4
(attribution) and D5 (audit) are the attribution carriage and the audit
reconstruction exercised by RAT-RS14-G3/G5/I6; D6 (this verification
report) completes the set. No separate reference guide was commissioned
for RS-14 (§6 lists D1..D6 only).

Gates (all GREEN at report time)
--------------------------------
  gofmt                            internal/generation gofmt-clean
  go vet ./internal/generation/    clean
  go test ./internal/generation/   PASS (89 pinned tests; 22 RS-14: 16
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
                                   18 held; RS-14 introduces no record
                                   classes — conditions only)
  go run ./cmd/behaviourgen -verify  PASS (empty diff, 0 orphans)
  AB-3 absence gate                clean — no identifier in
                                   internal/generation/ contains
                                   federat / collaborat / crossestate /
                                   crossboundary

Disclosures
-----------
  D1 · RS-14 holds conditions, never records. The Engram Candidate
    enters no register; no store access exists in any stage signature;
    the suite asserts zero estate writes (no FA-ENGRAM, no
    FA-ASSERTION, no FA-UNDERSTANDING-EVENT) across generation, replay
    and integration paths. The Understanding Event's OutputEngram
    surface is untouched — this is a condition stage; FA-ENGRAM
    materialisation remains governance-side (RS-15 and beyond).

  D2 · The Generation/Governance boundary is a carried disclosure, not
    an implied one: EngramGovernanceBoundary is pinned in every
    condition and its digest, and the engram carriage names no
    governance-decision surface (Gate E). The boundary names the RS-15
    handoff explicitly: the Engram Candidate enters governance
    unchanged, and only governance promotes.

  D3 · The engram carriage key "Derived Assertion Candidates" is the
    ratified EI-1 field name (ADDENDUM-09 §5), not a governance
    surface, and is therefore lawfully excluded from the reserved-key
    scan (as RS-13's "Status" was under WS-B-5-D3). The reserved tokens
    ("canonical confidence", "fact status", "visibility",
    "visibility classification", "approval state", "authority") are
    scanned independently (RAT-RS14-F2/F6; RAT-RS14-I5).

  D4 · Evidence lineage is consumed without de-duplication: the union
    of the consumed candidates' evidence references in
    candidate-then-citation order. De-duplication would be
    re-derivation, which ADDENDUM-09 §4 prohibits.

  D5 · Lens lineage is carried verbatim over the disclosed Serial
    empty-chain posture: the WS-C-2 lens helpers are package-internal
    to internal/lens, and non-empty lens chains require FA-LENS
    records, so the exercised chain carries the disclosed empty-chain
    posture as carried. Absence is preserved, never fabricated; no
    re-derivation is performed.

  D6 · The explicit-None Perspective posture is preserved through the
    Engram Candidate (RAT-RS14-D5): a nil driving perspective is
    carried as disclosed absence per ADR-0123 D-6 — never inferred,
    never defaulted.

  D7 · RS-12 numbering gap stands as previously disclosed (no
    inference).

  D8 · RS-15 (Governance Handoff) is NOT started. ADDENDUM-09
    authorises RS-14 scope only; RAT-RS14-I5 verifies the handoff
    boundary only; no RS-15 commission detail exists yet. The Engram
    Candidate awaits its commission unchanged.

Real-LLM hold
-------------
The ADDENDUM-03 §2 and ADDENDUM-04 §2 execution holds REMAIN IN FORCE
and were honored throughout — the ADDENDUM-09 §14 hold is likewise
ACTIVE and unchanged: no provider execution against a real model, no
prompt executed against a real model, no external provider contact.
WS-D-LLM-D1..D5 remain HELD for the validation phase, pending explicit
Authority confirmation immediately prior to execution. RS-14 is a
deterministic local transform over the validated candidate estate; it
required no provider surface beyond the disclosed echo/stub postures.

Acceptance position
-------------------
WS-D RS-14 Engram Candidate Construction
COMPLETE · REVIEW-READY · UNCOMMITTED

All ADDENDUM-09 Gates A–E pass, all Golden/Dark/Failure/Integration
suites pass, and no automatic failure condition (ADDENDUM-09 §13) has
occurred. The realised runtime chain is now RS-2 → RS-14:
Understanding Event, Perspective Execution, Initial Working Set, Lens
Chain Execution, Interpretive Synthesis, Reasoning Goal Resolution,
Understanding Strategy Resolution, Provider Execution, Understanding
Result, Derived Assertion Proposal Generation, Derived Assertion
Candidate Construction, Engram Candidate Construction — with RS-15
(Governance Handoff) the remaining WS-D stage scope. Awaiting the
Authority's disposition. No commit has been made; the entire estate
(implementation, tests, this report and all propagation records) rides
the next preservation grant.
