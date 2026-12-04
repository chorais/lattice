ECOS-F:15 · WS-B-2 · M-B2-4 Milestone Receipt
=============================================

Milestone: M-B2-4 Provider Integration Complete
Workstream: WS-B-2 Identity & Attribution Realisation
Parent act: AUTHORITY-ECOS-F-15-WS-B-2-COMMISSION-01 (+ ADDENDUM-01, ADDENDUM-02)
Scope: WS-B2-D5 Provider Identity Integration
Status: COMPLETE · REVIEW-READY

Deliverables
------------
D5 Provider Identity .................... PASS
   Provider identity is recorded as provenance on both execution
   surfaces. Event half: the Understanding Provider mapping carries the
   execution provider ({"provider": "test-provider", "model-version":
   "1.0.0"} in the verification estate) and persists through all three
   certified providers (filesystem · sqlite · postgres). Operator half:
   the crafted engram records Provider Identity into its Provenance
   mapping (internal/operator/attribution.go, craftProvenanceOf —
   M-B2-2 estate, now pinned as milestone evidence).

D5 Provider Provenance .................. PASS
   Provider identity and determinism profile are provenance-only
   carriage (DP-ID-C). A whole-document scan proves the provider value
   appears exactly once in the rendered envelope — inside the
   Understanding Provider block — and the determinism value exactly
   once inside the Determinism Profile block. Struct-level sweep: no
   other carriage surface (Attribution · Provenance · Replay Metadata ·
   Metadata · Conflict Record · Reasoning Goal · Understanding Strategy
   · Lens Chain · Signal Carriage) carries either value. Operator whole-
   object scan: the craft provider value appears only under
   Provenance[Provider Identity] — never Authority, Attribution,
   Metadata or Lineage. No provider authority surface exists; the
   provider is never rendered into Authority.

D5 Provider Determinism ................. PASS
   The determinism profile is carried, persisted and replayable: it
   survives Persist → Resolve and ReplayLoad unchanged across every
   certified provider, and the craft request's determinism profile is
   recorded in the engram's Provenance mapping.

Acceptance Tests
----------------
RAT-B2-4    Provider Provenance ......... PASS
   TestMB24ProviderProvenanceEquivalence (event half): per certified
   provider (filesystem · sqlite · postgres), a completed event with
   full DP-ID-E attribution persists → resolves back → its rendered
   envelope carries the provider value exactly once and the determinism
   value exactly once (provenance-only carriage), with the struct-level
   leak sweep clean.
   TestMB24ProviderProvenanceRecorded (operator half): attributed engram
   craft → stored document (envelope decode) → Provenance carries
   "Provider Identity"/"Determinism Profile"; whole-object single-
   occurrence scan passes; explicit leak check over Authority ·
   Attribution · Metadata · Lineage is clean.

RAT-B2-4A   Provider Replay .............. PASS
   TestMB24ProviderReplay (event half): ReplayLoad returns the same
   provider identity and determinism profile as the persisted record
   (DeepEqual, per provider), with the execution identity (Executed By)
   carried in replay attribution.
   TestMB24ProviderReplayCraftProvenance (operator half): an engram
   crafted against a real persisted Understanding Event keeps its own
   craft provider provenance ({"provider-lattice", "deterministic-
   replay"}) intact on its surface while the producing event's execution
   provider and determinism profile survive Resolve + ReplayLoad
   unchanged ({"test-provider" · "deterministic-lens-chain"}). The two
   value sets are intentionally distinct: the engram's provenance
   describes its own craft, never the event's execution provider.

Gates
-----
go vet ./ ................................................. PASS
go test -race (understandingevent · operator) ............. PASS
go test ./ ................................................ PASS — 38 packages ALL GREEN
registergen -verify ....................................... PASS (empty diff)
   No register, contract or digest change: provider identity and
   determinism profile are existing contract mappings; M-B2-4 pins
   their provenance-only posture with explicit verification, adding no
   field, class or algorithm.

Evidence (file references)
--------------------------
internal/understandingevent/provider_test.go
   (TestMB24ProviderProvenanceEquivalence — RAT-B2-4 event half:
   provenance-only whole-envelope scan + struct-level leak sweep;
   TestMB24ProviderReplay via ReplayLoad equivalence — RAT-B2-4A)
internal/operator/provider_test.go
   (TestMB24ProviderProvenanceRecorded — RAT-B2-4 operator half:
   Provenance capture + whole-object single-occurrence scan + named-
   surface leak check; TestMB24ProviderReplayCraftProvenance — RAT-B2-4A:
   craft provenance intact alongside event↔replay provider equivalence)
internal/understandingevent/construct.go
   (WithUnderstandingProvider / WithDeterminismProfile — non-empty
   mapping guards; DP-ID-E carriage)
internal/understandingevent/persistence.go
   (ReplayInputs.UnderstandingProvider · DeterminismProfile — replay
   carriage; ReplayPrepare propagation)
internal/understandingevent/replay.go
   (ReplayLoad completed-only gate; ReplayProvenanceOf provider +
   determinism carriage)
internal/operator/attribution.go
   (craftProvenanceOf — operator provider provenance capture, M-B2-2
   estate)

Findings
--------
New findings: none.
Resolved findings: none.
Carried findings: none.

Disclosed postures:
  1. Verify-not-duplicate: the provider surfaces themselves were
     realised within the already-governed WS-B-4 and WS-B-2 M-B2-2
     estates; M-B2-4 pins them as milestone evidence with explicit
     verification (provenance-only scans, replay equivalence) rather
     than reimplementing them — consistent with the accepted M-B2-2
     event-side posture (M-B2-2-F3).
  2. Distinct value sets by design: the operator verification estate
     uses craft-provider values ("provider-lattice" · "deterministic-
     replay") that differ from the event's execution values
     ("test-provider" · "deterministic-lens-chain"). The suite asserts
     each surface carries its OWN values and never equality across
     surfaces — the engram's provenance describes its craft, the
     event's provenance describes its execution (DG-08 DP-ID-C;
     M-B2-2-F4 lineage-bound continuity).
  3. Provenance-only enforcement posture: the DP-ID-C guarantee is
     verified by absence-proof (single-occurrence whole-document scan
     plus named-surface leak checks) rather than by any code path that
     could elevate provider values into authority carriage — there is
     no provider authority surface to test (commission §3: no provider
     authority surface authorised).
  4. Replay provenance: ReplayProvenanceOf carries the provider and
     determinism profile into the replay provenance surface; provider
     identity remains provenance-only in replay (DG-08/DG-10 provider
     doctrine), consistent with the M-B4-5 replay dispositions.
  5. Tombstone craft remains attribution-exempt per M-B2-2-F1; the
     provider mandate is not extended to it in this milestone.

Recommendation: PASS
--------------------
Exit criteria met: provider provenance preserved (RAT-B2-4 — both
execution surfaces, all three certified providers) · provider never
becomes authority (whole-document single-occurrence scans; no provider
authority surface) · provider identity and determinism profile survive
replay exactly (RAT-B2-4A — DeepEqual event↔replay on both surfaces) ·
no register or contract change · `go test ./...` 38 packages ALL GREEN.
WS-B2-D5 exit criteria satisfied. Next authorised milestone: M-B2-5
Replay Attribution Complete (WS-B2-D3).

Doctrine compliance: DG-08 (DP-ID-C provider provenance-only · DP-ID-E
attribution continuity · DP-ID-A identity precedence untouched) ·
DG-03 (DP-UE event carriage unchanged) · DG-10 (RS-12 completion
boundary respected — provider carriage is post-completion immutable;
RS-14 candidate chain provenance-bound). No authority leakage, no
semantic drift, no provider elevation.
