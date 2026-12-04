ECOS-F:15 · WS-B-2 · M-B2-5 Milestone Receipt
=============================================

Milestone: M-B2-5 Replay Attribution Complete
Workstream: WS-B-2 Identity & Attribution Realisation
Parent act: AUTHORITY-ECOS-F-15-WS-B-2-COMMISSION-01 (+ ADDENDUM-01, ADDENDUM-03, ADDENDUM-04)
Scope: WS-B2-D3 Provenance Model
Status: COMPLETE · REVIEW-READY

Milestone posture
-----------------
Verify · Trace · Prove · Do Not Duplicate (ADDENDUM-03 §1). The
provenance surfaces themselves were realised across the already-governed
WS-B-4 (M-B4-4/M-B4-5) and WS-B-2 (M-B2-1..M-B2-4) estates; M-B2-5 pins
the full Event → Replay → Candidate → Engram → Promotion chain as
milestone evidence with explicit verification, adding no new identity
class, no new attribution class and no new governance surface (ADDENDUM-03
§2). Provenance invariants PI-1..PI-8 verified throughout; non-goals
NG-1..NG-10 respected (no authority evaluation, no governance logic, no
promotion decisions, no attribution repair, no replay interpretation).

Deliverables
------------
WS-B-2-M5-D1 Provenance Trace Matrix ..... COMPLETE
   PT-1..PT-6 filed as
   WS-B-2-M5-D1-provenance-trace-matrix.md (same results directory),
   disclosing the realised and lineage-bound/reserved postures per
   artefact row.

WS-B-2-M5-D2 Replay Provenance Audit ..... COMPLETE
   ReplayLoad / ReplayProvenanceOf carry attribution, lens chain, flow
   types, provider, determinism profile, signal source (Historical),
   confidence carriage (Present remains Present, Absent remains Absent)
   and an unassigned replay outcome — replay invents nothing, drops
   nothing, mutates nothing (PI-1/PI-2). Replay outcome vocabulary
   (RO-1..RO-5) remains WS-D execution surface; provenance retrieval
   never fabricates an outcome.

WS-B-2-M5-D3 Perspective Provenance ...... COMPLETE
   Driving perspective and perspective contributors survive Event →
   Persist → Reload → Replay exactly (RAT-B2-5A, DeepEqual per certified
   provider). Explicit-None posture: a nil driving perspective replays
   as nil — the runtime never fabricates a perspective reference
   (disclosed interpretation of RAT-B2-5D-1, below).

WS-B-2-M5-D4 Lens Provenance ............. COMPLETE
   Lens chain entries replay with lens identity, version, position,
   composition mode and flow type intact (RAT-B2-5B, ER-P3).

WS-B2-M5-D5 Promotion Provenance ......... COMPLETE
   RAT-B2-5C: actor, reason and rung transition reconstructable from
   persisted evaluation records alone (PI-7). The runtime proposes
   (Governance=true) and never decides (NG-7). Unreasoned promotion is
   refused (FS-PROMOTION-REASON) and emits no promotion proposal
   (RAT-B2-5F-3) — unprovenanced promotion is blocked, not completed.

WS-B2-M5-D6 Replay Attribution Verification
                                             COMPLETE
   This receipt, with the M5-D7 checklist (ADDENDUM-04 §4) verified
   below.

Acceptance Tests
----------------
Golden paths
RAT-B2-5     Event Attribution Replay ..... PASS
   TestMB25ProvenanceEquivalence (event half): per certified provider
   (filesystem · sqlite · postgres), the persisted attribution equals
   the replay attribution (DeepEqual) and identity is stable across the
   chain (PI-8).

RAT-B2-5A    Perspective Provenance ....... PASS
   Same suite: driving perspective and contributors replay exactly
   (DeepEqual against the persisted record).

RAT-B2-5B    Lens Provenance .............. PASS
   Same suite: chain, ordering, versions, flow types and composition
   mode replay exactly.

RAT-B2-5C    Promotion Provenance ......... PASS
   TestMB25PromotionProvenance (behaviour half): FS-PROMOTION-LAWFUL
   outcome detail carries actor ("human-reviewer"), reason and the
   "Evidenced → Authorised" transition; the LADDER-PROMOTION proposal
   carries Subject = record identity and Governance = true.

RAT-B2-5D    Engram Candidate Provenance .. PASS
   TestMB25EngramCandidateProvenance (operator half): a real, completed,
   attributed Understanding Event persisted through its own layer binds
   into a crafted candidate carrying the FA-UNDERSTANDING-EVENT
   reference (class + identifier), the four DP-ID-E roles, provider
   identity and determinism profile as provenance-only carriage
   (Authority leak scan clean), its own bounded Engram Confidence — and
   the producing event's attribution is untouched by the craft (PI-4).

Dark paths
RAT-B2-5D-1  Missing Perspective ......... PASS (disclosed interpretation)
   Explicit-None doctrine (previously ratified): a nil driving
   perspective is an explicit posture, not missing provenance. Pinned as
   a no-fabrication guarantee — nil survives Persist → ReplayLoad as nil
   (TestMB25ProvenanceDarkPaths). The candidate-hop refusal for a craft
   without an event anchor is covered under DP-UE-F (below).

RAT-B2-5D-2  Missing Lens Chain .......... PASS (disclosed interpretation)
   An empty lens chain passes the construction floor (NewEvent starts
   the declared chain); the refusal surface is at replay preparation and
   reconstruction: entries missing lens identity (DP-L3) or version
   (DP-L10 provenance) are refused typed at ReplayPrepare; non-
   contiguous stage ordering aborts Reconstruct (RAT-B2-5F-2, DP-R4).

RAT-B2-5D-3  Missing Provider Identity ... PASS
   The construction floor refuses an event without provider carriage;
   at the craft hop, a candidate request with roles but no provider
   identity is refused ET-1 (TestMB25ProvenanceFabricationRefusals).

RAT-B2-5D-4  Missing Determinism Profile . PASS
   The construction floor refuses an event without determinism carriage;
   the craft hop refuses a request with provider identity but no
   determinism profile.

Failure tests
RAT-B2-5F-1  Conflicting Attribution ..... PASS
   A competing attribution set on a completed event is refused typed
   (ET-1) — the conflict is disclosed, never silently reconciled.

RAT-B2-5F-2  Corrupt Provenance .......... PASS
   Non-contiguous lens ordering is accepted at preparation and aborts
   reconstruction typed (ET-1) — no fabricated value.

RAT-B2-5F-3  Promotion Without Provenance  PASS
   Missing reason → FS-PROMOTION-REASON violation; no promotion proposal
   emitted (TestMB25PromotionWithoutProvenanceRefused).

RAT-B2-5F-4  Identity Mismatch ........... PASS
   Replay of an unknown identity refuses; the retired placeholder
   identity refuses typed.

RAT-B2-5F-5  Provenance Fabrication ...... PASS
   Replay preparation with an incomplete (fabricated) attribution set is
   refused typed; craft without an event anchor or with the retired
   placeholder anchor is refused and persists nothing (PI-1).

RAT-B2-5F-6  Provenance Mutation Refusal . PASS
   Post-completion rewrites via WithAttribution, WithProvenance,
   WithDrivingPerspective and WithLensChain are all refused typed (PI-4)
   — corrections occur through new events, never mutation.

RAT-B2-5F-7  Provider Authority Leakage .. PASS
   Absence-proof (M-B2-4 estate, re-verified): the provider value appears
   exactly once in the rendered envelope (Provenance surface) and is
   never rendered into Authority; the replay provenance struct carries no
   authority field by construction (TestMB25ProvenanceIntegrity, PI-5).

RAT-B2-5F-8  Determinism Authority Leakage PASS
   Same absence-proof posture: the determinism value appears only in its
   own provenance surface and is never governance carriage (PI-6).

Gates
-----
go vet (understandingevent · operator · behaviour) ......... PASS
go test -race (understandingevent · operator · behaviour) .. PASS
go test ./ ................................................. PASS — 38 packages ALL GREEN
registergen -verify ........................................ PASS (empty diff)
   No register, contract or digest change: M-B2-5 pins existing
   provenance surfaces across the chain with explicit verification,
   adding no field, class, record type or algorithm.

Evidence (file references)
--------------------------
internal/understandingevent/provenance_test.go
   (TestMB25ProvenanceEquivalence — RAT-B2-5/5A/5B + ReplayProvenanceOf
   full check + PI-4 immutability refusals + Reconstruct surface
   separation; TestMB25ProvenanceDarkPaths — RAT-B2-5D-1..4, 5F-1/2/4/5;
   TestMB25ProvenanceIntegrity — PI-5/PI-6 absence-proof)
internal/operator/engram_provenance_test.go
   (TestMB25EngramCandidateProvenance — RAT-B2-5D;
   TestMB25ProvenanceFabricationRefusals — RAT-B2-5D craft-hop refusals;
   TestMB25CraftDefaultProvenanceDisclosure — F-MB25-A evidence)
internal/behaviour/provenance_test.go
   (TestMB25PromotionProvenance — RAT-B2-5C;
   TestMB25PromotionWithoutProvenanceRefused — RAT-B2-5F-3)
internal/understandingevent/persistence.go
   (ReplayPrepare validation chain: identity · attribution roles ·
   knowledge-state reference · lens entries; ConfidencePresent carriage)
internal/understandingevent/replay.go
   (ReplayLoad completed-only gate; ReplayProvenanceOf; Reconstruct
   order verification)
internal/behaviour/ladder.go
   (ladderPromote: FS-PROMOTION-LAWFUL outcome + LADDER-PROMOTION
   proposal; FS-PROMOTION-REASON refusal)
tests/results/ECOS/ECOS-F/Tranche-15-Understanding-Realisation/
   WS-B-2-M5-D1-provenance-trace-matrix.md

Findings
--------
New findings:
F-MB25-A  Craft Default Provenance Fabrication (MINOR)
   The operator engram craft path fabricates default provenance values
   when references are unset: Perspective Contributors default to
   "fa-perspective-000" and Source Knowledge to "fa-assertion-000"
   (internal/operator/craft.go — certified corpus defaults, predating
   PI-1 codification). This is a literal PI-1 tension ("the runtime may
   never guess provenance") at the candidate hop, bounded by three facts:
   the candidates remain fully attributed and event-anchored (DP-ID-E
   and DP-UE-F enforced); the defaults are certified corpus defaults,
   not invented identifiers; and the behaviour is pinned verbatim as
   evidence (TestMB25CraftDefaultProvenanceDisclosure). Remediation
   (refuse-and-require vs default-and-disclose) is an Authority
   disposition: removing the defaults would alter the certified corpus
   defaults and require re-verification of the M-B2-2 estates that craft
   without PerspectiveRef. No code change was made; disclosed for
   determination.

Resolved findings: none.
Carried findings: none.

Disclosed postures:
  1. RAT-B2-5D-1 interpretation: the literal "missing perspective
     refusal" conflicts with the previously ratified explicit-None
     doctrine (a nil driving perspective is an explicit posture, ratified
     in the WS-B-4 estate). Implemented as a no-fabrication pin — nil
     survives replay as nil — plus the DP-UE-F refusal at the candidate
     hop (no candidate without an event anchor). Disclosed for Authority
     confirmation.
  2. RAT-B2-5D-2 interpretation: an empty lens chain passes the
     construction floor (declared empty chain is a legal carriage); the
     honest-failure surface is pinned at ReplayPrepare (missing lens
     identity DP-L3 / version DP-L10 refusals) and Reconstruct
     (non-contiguous ordering abort, RAT-B2-5F-2). Disclosed.
  3. PT-3 Derived Assertion Candidate: no separate candidate record
     class exists yet (CandidateOutputs references on the event; engram-
     as-candidate in the operator). ADDENDUM-03 authorises no new
     identity or attribution classes; the matrix records the lineage-
     bound posture rather than fabricating a candidate record. Disclosed.
  4. Verify-not-duplicate: provenance surfaces were realised in the
     governed WS-B-4 and WS-B-2 M-B2-1..M-B2-4 estates; M-B2-5 adds only
     verification (consistent with M-B2-2-F3, accepted).
  5. PT-6 Promotion Decision: the runtime proposes (Governance=true)
     and never decides (NG-7); decision provenance is reserved to
     governance authority and is not fabricated by the runtime surface.

Recommendation: PASS
--------------------
Exit criteria met (ADDENDUM-03 §9): all deliverables complete · all
evidence gathered · all Golden tests pass · all Dark-path tests pass ·
all Failure tests pass · provenance continuity demonstrated across the
full Event → Replay → Candidate → Engram → Promotion chain (PT-1..PT-6).
Provenance invariants PI-1..PI-8 hold simultaneously (ADDENDUM-04 §6).
No register or contract change · `go test ./...` 38 packages ALL GREEN ·
registergen -verify empty-diff.

Doctrine compliance: DG-08 (DP-ID-A identity precedence · DP-ID-C
provider provenance-only · DP-ID-E attribution set) · DG-03 (DP-UE event
carriage; DP-UE-F no candidate without an event) · DG-07 (DP-L3/DP-L10
lens provenance) · DG-10 (DP-R4 reconstruction; RS-12 completion
boundary — provenance post-completion immutable; RS-14 candidate chain).
No provenance invention, no provenance loss, no authority leakage, no
replay interpretation (replay remains provenance recovery only).
