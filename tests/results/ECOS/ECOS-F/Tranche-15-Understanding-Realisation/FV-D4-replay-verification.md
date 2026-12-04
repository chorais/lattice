ECOS-F:15 · Foundation Validation · FV-D4
Replay Verification Report
=============================================

Commission: AUTHORITY-ECOS-F-15-FOUNDATION-VALIDATION-COMMISSION-01
Category:   D — Replay Verification (RO-1 .. RO-5)
Questions:  Replay reproducible? Replay auditable? Replay deterministic where
            required?
Status:     COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:       2026-12-04

Verification posture
--------------------
RO-1..RO-5 are the closed replay outcome vocabulary realised in
internal/understandingevent/replay.go (DG-10 disposition §13):

  RO-1 Reproduced · RO-2 Equivalent · RO-3 Diverged · RO-4 Failed · RO-5 Escalated

The set is closed — ReplayOutcomes() returns the declared order and
IsReplayOutcome() admits nothing else — so classification can never silently
widen. Pinned by TestMB45ReplayOutcomeVocabulary (internal/understandingevent/
replay_test.go).

Replay machinery verified (fresh run this session)
--------------------------------------------------
- ReplayLoad(provider, id) assembles ReplayInputs from persisted state
  (internal/understandingevent/replay.go:92) — replay uses recorded provenance,
  not reconstruction (PI-E5 / invariant posture from M-B5-4).
- ReplayProvenanceOf(inputs) derives the provenance view of a replay anchor
  (replay.go:207) — the audit surface for replay attribution.
- TestMB45ReplayFoundationProviderEquivalence — replay foundation is
  provider-equivalent across Filesystem / SQLite / Postgres.
- TestMB45ReconstructRefusals — reconstruction without recorded state is
  refused (no replay fabrication).
- TestMB25ProvenanceEquivalence / TestMB25ProvenanceIntegrity — event
  attribution equals replay attribution; Persist → Reload → ReplayPrepare →
  Replay preserves provenance without mutation.
- TestMB54* engram-lineage estate — full-chain replay (TestMB54GoldenFullChain),
  dark paths (missing perspective / lens / event / signal provenance),
  failure paths (fabricated, conflicting, mutated provenance; provider
  authority leakage; governance provenance loss).
- TestMB45CompletedEventReplayReadiness (completion_test.go) — completed
  events are replay-ready; post-completion mutation refused.
- Dangling-event posture: present-but-empty disclosure (FF-4), pinned
  (TestMB51DarkDanglingEventEmptyChain, TestMB53DarkDanglingEvent) — disclosed
  absence, never silent repair (revisit scheduled at M-B5-6).

Question-by-question verdict
----------------------------
Q1 · Replay reproducible?  PASS. Replay inputs come exclusively from persisted
  records via ReplayLoad; the RO vocabulary classifies outcomes deterministically
  from those inputs; provider equivalence is pinned.
Q2 · Replay auditable?  PASS. ReplayProvenanceOf exposes attribution, perspective,
  lens, provider, determinism and governance lineage from persisted records alone
  — the M-B5-5 provenance chain Event → Replay → Candidate → Engram → Promotion
  is reconstructable without external state.
Q3 · Replay deterministic where required?  PASS. Behaviour determinism is pinned
  across the machine estates (TestMachineDeterminism, TestRelationshipDeterminism,
  TestCollectionDeterminism, TestLadderDeterminism in internal/behaviour/
  behaviour_test.go); race detector clean on operator + behaviour (fresh run);
  determinism profile persists and replays without mutation (M-B2-5 estates).

No replay fabrication · no replay mutation
------------------------------------------
AC-FV-2 and the replay half of AC-FV-6 are evidenced by the refusal estates
(TestMB45ReconstructRefusals, TestMB25ProvenanceFabricationRefusals,
TestMB54FailureFabricatedProvenance, TestMB54FailureMutatedProvenance) and by
the FF-4 disclosed-absence posture (no healing). Replay remains provenance
recovery only; replay *interpretation* remains WS-D scope and is disclosed as
routing, not implemented.

No new tests were required.
