ECOS-F:15 · Foundation Validation · FV-D3
Understanding Event Verification Report
=============================================

Commission: AUTHORITY-ECOS-F-15-FOUNDATION-VALIDATION-COMMISSION-01
Category:   C — Understanding Event Verification (M-B4-1 .. M-B4-6)
Questions:  Identity valid? Persistence valid? Replay valid? Placeholder
            retired? Signal carriage valid? Confidence carriage valid?
Status:     COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:       2026-12-04

Verification posture
--------------------
The M-B4-1..M-B4-6 governed estates were re-run fresh in this session and are
all green. No new tests were required.

Estate inventory (all PASS, fresh run this session)
---------------------------------------------------
- internal/understandingevent/event_test.go — TestClassContractDefinitions,
  TestGeneratedFixturesCarryAmendment, TestConstructFullEvent,
  TestStructRenderedEnvelopeValidates, TestConstructionFloor,
  TestFlowTypeVocabulary, TestLifecycleVocabulary, TestEnvelopeDecodeTypedRefusals,
  and the 21-field pin (lines 215-216: 19-field baseline + Signal Carriage +
  Understanding Confidence).
- internal/understandingevent/cutover_test.go — TestMB46CutoverPlaceholderRefusalSweep,
  TestMB46ExclusiveRealEventOperation, TestMB46NoPlaceholderEmissionFromRealPath.
- internal/operator/cutover_test.go — TestMB46EngramCraftRequiresRealUnderstandingEvent,
  TestMB46EngramTombstoneCarriesRealEventReference.
- internal/understandingevent/completion_test.go — TestRATB45CompletionBoundary,
  TestRATB45PostCompletionMutationRefused, TestRATB45CompletionReachability,
  TestRATB45PreCompletionMutationAllowed, TestRATB45CompletedEventReplayReadiness.
- internal/understandingevent/replay_test.go — TestMB45ReplayOutcomeVocabulary,
  TestMB45ReplayFoundationProviderEquivalence, TestMB45ReconstructRefusals.
- internal/understandingevent/identity_test.go / attribution_test.go /
  enforcement_test.go / provenance_test.go (see FV-D2).
- internal/operator/acceptance_test.go + internal/understandingevent/
  acceptance_test.go + internal/behaviour/acceptance_test.go — TestMB26* E2E
  nominal/candidate/engram/promotion traces.

Question-by-question verdict
----------------------------
Q1 · Identity valid?  PASS — declared identity, placeholder single-sourced,
  provider-equivalent (FV-D2 Q1).
Q2 · Persistence valid?  PASS — envelope construct/decode round-trips; typed
  refusals on malformed envelopes; fixtures validate positive and negative
  (tests/contracts_test.go TestPositiveFixturesAccepted /
  TestNegativeFixturesRejected).
Q3 · Replay valid?  PASS — ReplayLoad / ReplayProvenanceOf are operational
  (internal/understandingevent/replay.go); RO-1..RO-5 outcome vocabulary is a
  closed set pinned by TestMB45ReplayOutcomeVocabulary; provider-equivalent
  replay foundation (TestMB45ReplayFoundationProviderEquivalence).
Q4 · Placeholder retired?  PASS — the MB46 cutover sweep refuses placeholders
  at every surface (cutover placeholder refusal sweep, exclusive real-event
  operation, no placeholder emission from the real path; Engram craft requires
  a real Understanding Event). AC-FV-6 (no placeholder execution path remains)
  is evidenced here. See FV-D10 finding on craft-default provenance placeholders
  fa-perspective-000 / fa-assertion-000 — those are provenance *defaults*
  inside attributed craft, disclosed and pinned, NOT the retired identity
  placeholder; they are routed to M-B5-5, not a cutover defect.
Q5 · Signal carriage valid?  PASS — Signal Carriage is one of the two
  post-baseline fields in the pinned 21-field contract (event_test.go:215-216);
  vocabulary and construction-floor tests pin carriage shape. Carriage is
  event-side only by DP-UE-C=A determination (DISCLOSED ACCEPTABLE DIFFERENCE).
Q6 · Confidence carriage valid?  PASS — Understanding Confidence is the second
  post-baseline field; Event copy authoritative, Engram copy consumptive,
  nil = Absent, 0.0 ≠ Absent (ACM-4), never operator-supplied
  (TestMB53* estates; see FV-D5).

Gates supporting this verdict (fresh this session)
--------------------------------------------------
go test ./internal/understandingevent/ ./internal/operator/ → ok;
registergen -verify → PASS (empty diff); full go test ./... → all ok.

Understanding Event as a foundation artefact
--------------------------------------------
AC-FV-8 (replayable and attributable) is satisfied: the Event is a 21-field
amended contract whose identity, attribution, signals, confidence, lineage and
completion boundary are all pinned by executable evidence, with completion
post-mutation refused (TestRATB45PostCompletionMutationRefused) and completed
events replay-ready (TestRATB45CompletedEventReplayReadiness). The Event is a
valid foundation artefact for WS-C / WS-D acceleration.
