WS-B-5 · M-B5-7 · D3 — Engram Replayability Assessment
======================================================

Milestone: M-B5-7 Engram Contract Acceptance (ADDENDUM-06)
Workstream: WS-B-5 Engram Contract Completion
Status: COMPLETE · REVIEW-READY

Purpose: determine whether every persisted Engram is REPLAYABLE — whether
replay, replay provenance, replay confidence and replay lineage are complete
without coercion, fabrication, mutation or external reconstruction (EA-6).

1. Replay complete
------------------
Replay remains auditable, deterministic where required, non-fabricating and
non-mutating (Foundation Validation FV-4, unchanged since):

- Reconstruction without recorded state is refused — no replay fabrication
  (TestMB45ReconstructRefusals).
- Replay machinery (internal/understandingevent) untouched by the M-B5-5 and
  FF-4 implementations; TestMB25ProvenanceEquivalence and
  TestMB25ProvenanceIntegrity green throughout.
- RO-1..RO-5 replay review vocabulary closed; recorded-provenance-only
  posture (PI-E5) — replay uses provenance, never reconstruction (M-B5-6 D3).

2. Replay provenance complete
-----------------------------
- The full provenance chain survives Persist → Reload → ReplayPrepare →
  Replay without drift (M-B2-5 acceptance; M-B5-4 RAT-B5-4-8 replay
  provenance PASS).
- Replay provenance is reconstructable from persisted records alone — no
  external provenance reconstruction is required anywhere (M-B5-4-F2).
- Provider provenance is replay-stable and provider-equivalent across
  filesystem / SQLite / Postgres estates (TestMB24ProviderReplayCraft-
  Provenance; TestFilesystemEndToEnd / TestSQLiteEndToEnd /
  TestPostgresEndToEnd; TestProviderEquivalence refusal-identical
  transcripts).

3. Replay confidence complete
-----------------------------
- Present remains Present, Absent remains Absent, 0.0 remains 0.0 — no
  coercion, substitution or fabrication (RAT-B5-3-6, RAT-B5-3-3; ACM-4).
- The authoritative/consumptive copy model is preserved across replay: the
  producing Event remains authoritative; the Engram copy remains derived
  (M-B5-3-F1; D13).
- Confidence lineage (source event, source confidence) remains
  reconstructable after replay (RAT-B5-3-7).

4. Replay lineage complete
--------------------------
- Lens lineage (chain, versions, ordering, flow types, composition modes)
  remains replayable and traceable intact (RAT-B5-3; M-B5-1).
- Candidate structure survives retrieval and replay without mutation
  (RAT-B5-2-6).
- No contract-information loss during Persist → Reload → Replay (RAT-B5-9;
  RAT-B5-2-6).
- The FF-4 posture is replay-safe by construction: creation refuses
  unresolvable event references (TestMB56Dark*), so no new present-but-empty
  records can enter the estate; the disclosure posture remains only for
  already-admitted records (none exist in the programme estate).

5. Failure-path replay behaviour
--------------------------------
Replay after corruption fails explicitly (RAT-B2-F-1 estate); replay against
incomplete provenance is refused (RAT-B2-D-4 estate); lineage corruption
fails closed (TestFidelityWalkIntegrityRejectsNonConformantRecord). All green
in the fresh full-suite run for this execution.

Conclusion
----------
Replay = complete; replay provenance = complete; replay confidence =
complete; replay lineage = complete. Replayability = SATISFIED.

UNCOMMITTED — rides the next WS-B-5 preservation grant.
