ECOS-F:15 · WS-B-3 · M-B3-5 Milestone Receipt
Replay & Audit Verification
=============================================

Milestone: M-B3-5 Replay & Audit Verification
Workstream: WS-B-3 Roles & Permissions Foundation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
Commissioning addendum: AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-ADDENDUM-05
Deliverables:  WS-B-3-M5-D1 Role Replay Verification Report ·
               D2 Role Assignment Replay Verification Report ·
               D3 Authority Binding Replay Verification Report ·
               D4 Permission Replay Verification Report ·
               D5 Governance Chain Audit Matrix ·
               D6 WS-B-3 Replay & Audit Report ·
               D7 Role & Permission Reference Catalogue
Status:        COMPLETE · REVIEW-READY

Milestone posture
-----------------
M-B3-5 is the final technical verification milestone of WS-B-3. Per
ADDENDUM-05 §2 it introduces:

  No New Contract
  No New Runtime Behaviour
  No New Governance Mechanism

It verifies that the complete Option-C governance chain

  Role → Role Assignment → Authority Binding → Operation Permission →
  Participation Decision

is replayable, auditable, attributable, deterministic and governable
using persisted records alone (AC-B3-5-1..10).

Core questions (ADDENDUM-05 §3)
-------------------------------
B35-Q1  Can role lineage be replayed?             YES — TestMB35RoleReplay,
        TestMB35RetiredRoleReplay (D1)
B35-Q2  Can assignment lineage be replayed?       YES — TestMB35AssignmentReplay,
        TestMB35RetiredAssignmentReplay (D2)
B35-Q3  Can authority lineage be replayed?        YES —
        TestMB35AuthorityBindingReplay, severance replayed in
        TestMB35MissingGovernanceLinkReplay (D3)
B35-Q4  Can permission lineage be replayed?       YES —
        TestMB35PermissionReplay, TestMB35RefusedParticipationReplay (D4)
B35-Q5  Can governance participation decisions be reconstructed from
        persisted records alone?                  YES —
        TestMB35ParticipationDecisionReplay,
        TestMB35GovernanceChainReplay,
        TestMB35CrossProviderReplayEquivalence,
        TestMB35GovernanceLineageReconstruction
B35-Q6  Can the entire governance chain be audited without external
        state?                                    YES — D5 audit matrix,
        reconstructed hop-by-hop in
        TestMB35GovernanceLineageReconstruction from persisted documents
        alone (identity, attribution, timestamp, lineage and source
        determination per hop)

Test estate
-----------
internal/operator/governance_replay_audit_test.go — 17 test functions,
one per mandated acceptance test (ADDENDUM-05 §6-8). All PASS:

  RAT-B3-5-1  TestMB35RoleReplay                        PASS
  RAT-B3-5-2  TestMB35AssignmentReplay                  PASS
  RAT-B3-5-3  TestMB35AuthorityBindingReplay            PASS
  RAT-B3-5-4  TestMB35PermissionReplay                  PASS
  RAT-B3-5-5  TestMB35ParticipationDecisionReplay       PASS
  RAT-B3-5-6  TestMB35GovernanceChainReplay             PASS
  RAT-B3-5-7  TestMB35CrossProviderReplayEquivalence    PASS
  RAT-B3-5-8  TestMB35GovernanceLineageReconstruction   PASS
  RAT-B3-5D-1 TestMB35RetiredRoleReplay                 PASS
  RAT-B3-5D-2 TestMB35RetiredAssignmentReplay           PASS
  RAT-B3-5D-3 TestMB35RefusedParticipationReplay        PASS
  RAT-B3-5D-4 TestMB35MissingGovernanceLinkReplay       PASS
  RAT-B3-5F-1 TestMB35FailureLineageCorruptionRefusesReplay        PASS
  RAT-B3-5F-2 TestMB35FailureAuthorityFabricationDetected        PASS
  RAT-B3-5F-3 TestMB35FailurePermissionMutationDetected          PASS
  RAT-B3-5F-4 TestMB35FailureAssignmentMutationDetected          PASS
  RAT-B3-5F-5 TestMB35FailureAuthenticationSemanticsRefused      PASS

Failure-test postures (ADDENDUM-05 §8):
  F-1  Lineage corruption (two retirement records binding one identity,
       seeded through the raw certified store outside the layer,
       TestReadPathConflictDetection precedent): detected at two tiers —
       session construction (topology enumeration) refuses typed
       F11-DEL-CONFLICT, and the corrupted read itself (repository layer
       CurrentOf over the raw estate) refuses typed F11-DEL-CONFLICT.
       Replay never resolves arbitrarily.
  F-2  Authority fabrication (binding update without a Supersedes
       declaration): refused typed, UPS-9 disclosed.
  F-3  Permission mutation (update without a Supersedes declaration):
       refused typed, UPS-9 disclosed.
  F-4  Role assignment mutation (update without a Supersedes
       declaration): refused typed, UPS-9 disclosed.
  F-5  Authentication semantics: the persisted documents of all four
       governance classes carry no forbidden authentication, credential
       or capability content; provider identity is refused at the
       authority-bearing craft surfaces (binding, permission) and never
       enters the attribution carriage (role, assignment — two crafts
       differing only in ProviderIdentity render byte-identical
       documents); confidence is refused at the permission surface.

Acceptance criteria (ADDENDUM-05 §9)
------------------------------------
AC-B3-5-1   Role replay complete.                        SATISFIED (RAT-B3-5-1, D1)
AC-B3-5-2   Assignment replay complete.                  SATISFIED (RAT-B3-5-2, D2)
AC-B3-5-3   Authority replay complete.                   SATISFIED (RAT-B3-5-3, D3)
AC-B3-5-4   Permission replay complete.                  SATISFIED (RAT-B3-5-4, D4)
AC-B3-5-5   Participation decisions replayable.          SATISFIED (RAT-B3-5-5/-6/-7)
AC-B3-5-6   Governance chain auditable.                  SATISFIED (RAT-B3-5-8, D5)
AC-B3-5-7   No lineage gaps.                             SATISFIED (RAT-B3-5-8 hop
            evidence: every hop's identity, attribution, timestamp and
            lineage present in persisted records)
AC-B3-5-8   No authority fabrication.                    SATISFIED (RAT-B3-5F-2;
            authority remains governance-evaluated through the binding
            chain — RAT-B3-4D-1/2 postures re-verified through the
            replayed refusals)
AC-B3-5-9   No requester-evaluated access path.          SATISFIED (evaluation is
            consultative role-standing evaluation against persisted
            governance records; no requester-supplied decision inputs)
AC-B3-5-10  WS-S boundary remains intact.                SATISFIED (RAT-B3-5F-5; no
            authentication, identity-provider, trust, encryption,
            capability-grant or delegation behaviour anywhere in the
            estate)

Verification gates (Technical Preservation Checklist posture)
-------------------------------------------------------------
  go vet ./...                                  PASS
  gofmt -l internal cmd tests                   2 baseline flags only
                                                (internal/contract/gen/
                                                latticecontracts_gen.go,
                                                internal/harness/harness.go)
  go test ./... (38 packages)                   PASS
  go test -race ./...                           PASS
  go test ./tests/ -run TestDM9                 PASS
  go run ./cmd/registergen -verify              PASS (empty diff)
  go run ./cmd/behaviourgen -verify             PASS (empty diff, 0 orphans)

No contract amendment was made: the register remains at revision 18 and
no registergen/behaviourgen regeneration was required or performed. No
generated fixture was hand-edited.

Disclosure — retirement carrier at test level
---------------------------------------------
The dark-path tests RAT-B3-5D-1 and RAT-B3-5D-2 (retired role, retired
assignment) and RAT-B3-5D-4 (severed link) exercise retirement through
the repository tombstone carrier (Layer.Retire) with the target class's
full governance carriage: the operator retire surface does not supply
governance carriage for the governance classes, per the M-B3-1 D4
disclosure, which stands unchanged. This is the existing runtime surface
exercised at test level — no new runtime behaviour was introduced. The
retirement semantics verified (chain RETIRED state replays from
persisted records alone; DEL-3 refusals against retired records; link
severance) are the repository's own INV-11 and DEL-3 disciplines.

Disclosure — lineage-corruption seeding mechanism
-------------------------------------------------
RAT-B3-5F-1 seeds corruption through the raw certified store surface
(s.Layer.Store().Persist) outside the layer, the documented
TestReadPathConflictDetection precedent (internal/repository/
layer_test.go). The layer's own admission surface (Layer.Persist)
refuses retirement markers (DEL carrier rule); the asymmetry between
the raw store and the layer is precisely what the repository read-path
conflict detection exists to catch, and it does.

Deliverables index
------------------
  D1  WS-B-3-M-B3-5-D1-role-replay-verification-report.md
  D2  WS-B-3-M-B3-5-D2-assignment-replay-verification-report.md
  D3  WS-B-3-M-B3-5-D3-authority-binding-replay-verification-report.md
  D4  WS-B-3-M-B3-5-D4-permission-replay-verification-report.md
  D5  WS-B-3-M-B3-5-D5-governance-chain-audit-matrix.md
  D6  WS-B-3-M-B3-5-D6-replay-and-audit-report.md
  D7  WS-B-3-M-B3-5-D7-role-permission-reference-catalogue.md

Status: COMPLETE · REVIEW-READY. The milestone awaits Authority
disposition (M-B3-5 → M-B3-6 Roles & Permissions Acceptance).
