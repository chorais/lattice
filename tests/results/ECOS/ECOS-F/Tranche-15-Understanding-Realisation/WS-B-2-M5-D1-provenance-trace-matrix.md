ECOS-F:15 · WS-B-2 · M-B2-5 · WS-B-2-M5-D1
Provenance Trace Matrix
==========================================

Parent act: AUTHORITY-ECOS-F-15-WS-B-2-COMMISSION-01
Constraint addenda: ADDENDUM-03 (M-B2-5 commission) · ADDENDUM-04 (PI-1..PI-8, NG-1..NG-10)
Status: COMPLETE · REVIEW-READY

Provenance invariants verified throughout: PI-1 never invented · PI-2
replayable · PI-3 chainable · PI-4 immutable · PI-5 provider is
provenance · PI-6 determinism is provenance · PI-7 promotion provenance
mandatory · PI-8 identity stable.

Matrix (Artefact × Provenance Surface)
--------------------------------------

| Row | Artefact | Requested By | Executed By | Reviewed By | Approved By | Provider Identity | Determinism Profile |
|-----|----------|--------------|-------------|-------------|-------------|-------------------|---------------------|
| PT-1 | Understanding Event | CARRIED (DP-ID-E, RAT-B2-5) | CARRIED (RAT-B2-5) | CARRIED (RAT-B2-5) | CARRIED (RAT-B2-5) | CARRIED (Understanding Provider mapping; M-B2-4) | CARRIED (Determinism Profile mapping; M-B2-4) |
| PT-2 | Replay Context | CARRIED (ReplayInputs.Attribution — event attribution equals replay attribution) | CARRIED (same set, DeepEqual) | CARRIED (same set) | CARRIED (same set) | CARRIED (ReplayInputs.UnderstandingProvider; ReplayProvenanceOf.Provider) | CARRIED (ReplayInputs.DeterminismProfile; ReplayProvenanceOf.DeterminismProfile) |
| PT-3 | Derived Assertion Candidate | VIA EVENT (CandidateOutputs record references on the producing Event) | VIA EVENT (lineage-bound; no separate candidate execution surface yet) | VIA EVENT | VIA EVENT | VIA EVENT (engram-as-candidate carries craft provenance) | VIA EVENT (engram-as-candidate carries determinism provenance) |
| PT-4 | Engram Candidate | CARRIED (Attribution["Requested By"]) | CARRIED (Attribution["Executed By"]) | CARRIED (Attribution["Reviewed By"]) | CARRIED (Attribution["Approved By"]) | CARRIED (Provenance["Provider Identity"] — provenance only, never Authority) | CARRIED (Provenance["Determinism Profile"] — provenance only) |
| PT-5 | Promotion Request | CARRIED (Action.Actor recorded in FS-PROMOTION-LAWFUL outcome detail; reason recorded) | CARRIED (runtime evaluation, deterministic) | N/A at request stage | N/A at request stage | N/A (no provider participates in ladder evaluation) | N/A (deterministic evaluation, no profile surface) |
| PT-6 | Promotion Decision | RESERVED (proposal LADDER-PROMOTION, Governance=true, Subject=record identity; runtime proposes only — NG-7) | RESERVED (same) | RESERVED (governance authority assigns) | RESERVED (governance authority assigns) | N/A | N/A |

Row postures (disclosed, evidence-bound)
----------------------------------------

PT-1 Understanding Event. Full DP-ID-E carriage verified per certified
provider (filesystem · sqlite · postgres): Persist → Resolve → ReplayLoad
preserves all six surfaces exactly (TestMB25ProvenanceEquivalence —
RAT-B2-5, ER-P1). Identity stable across the chain (PI-8).

PT-2 Replay Context. ReplayInputs carries the complete recorded set;
RAT-B2-5 asserts event attribution equals replay attribution (DeepEqual).
Perspective (RAT-B2-5A) and lens (RAT-B2-5B) provenance replay exactly.
The replay provenance retrieval surface (ReplayProvenanceOf) exposes
attribution, lens chain, flow types, provider, determinism profile,
signal source (Historical), confidence carriage and the unassigned replay
outcome — never a fabricated outcome (PI-1).

PT-3 Derived Assertion Candidate. No separate candidate record class is
realised yet; candidate carriage exists as CandidateOutputs record
references on the producing Event, and as the engram-as-candidate
operator surface (PT-4). No new identity or attribution classes were
authorised by ADDENDUM-03 ("no new identity classes are authorised; no
new attribution classes are authorised") — the matrix records this
lineage-bound posture rather than fabricating a candidate record.

PT-4 Engram Candidate. Crafted against a real, persisted, attributed
Understanding Event (RAT-B2-5D): the candidate binds the producing event
by class and identity (FA-UNDERSTANDING-EVENT reference), carries the
four DP-ID-E roles in Attribution, provider identity and determinism
profile in Provenance (provenance only — authority leak scan clean,
PI-5/PI-6), and its own bounded Engram Confidence (confidence lineage).
The producing event's attribution is untouched by the craft (PI-4).

PT-5 Promotion Request. RAT-B2-5C: a lawful promotion (Evidenced →
Authorised, actor human-reviewer) records the governing actor and the
recorded reason in the FS-PROMOTION-LAWFUL outcome detail, and the rung
transition in the LADDER-PROMOTION proposal detail — all reconstructable
from the persisted evaluation records alone (PI-7: no external
reconstruction).

PT-6 Promotion Decision. The runtime proposes; it never decides (NG-7).
The promotion proposal carries Subject = record identity and
Governance = true, reserving the decision to governance authority.
Decision provenance is realised at the moment a governance authority
acts; the runtime surface correctly refuses to fabricate one (PI-1).

Chain traceability (PI-3)
-------------------------

Event (PT-1) → Replay (PT-2) → Candidate/Engram (PT-3/PT-4) →
Promotion request (PT-5) → Promotion decision (PT-6, reserved to
governance) — every realised hop demonstrates traceable provenance
carriage; the unrealised hop (PT-3 separate record class; PT-6 decision
act) is disclosed as lineage-bound/reserved, never fabricated.

Evidence
--------
internal/understandingevent/provenance_test.go   (PT-1, PT-2)
internal/operator/engram_provenance_test.go      (PT-4, PT-3 posture)
internal/behaviour/provenance_test.go            (PT-5, PT-6)
internal/understandingevent/persistence.go       (ReplayPrepare · ReplayInputs)
internal/understandingevent/replay.go            (ReplayProvenanceOf · Reconstruct)
internal/behaviour/ladder.go                     (ladderPromote proposal + outcome)
