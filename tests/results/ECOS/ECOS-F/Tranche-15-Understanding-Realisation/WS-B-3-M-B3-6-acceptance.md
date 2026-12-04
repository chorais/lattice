ECOS-F:15 · WS-B-3 · M-B3-6 Milestone Receipt
Roles & Permissions Acceptance
=============================================

Milestone: M-B3-6 Roles & Permissions Acceptance
Workstream: WS-B-3 Roles & Permissions Foundation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
Commissioning addendum: AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-ADDENDUM-06
Acceptance matrix:      AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-ADDENDUM-07
Deliverables:  WS-B-3-M6-D1 Roles & Permissions Acceptance Review ·
               D2 Governance Explainability Assessment ·
               D3 Governance Replayability Assessment ·
               D4 Governance Auditability Assessment ·
               D5 WS-B-3 Closure Report ·
               D6 Roles & Permission Estate Reference
Status:        COMPLETE · REVIEW-READY

Milestone posture
-----------------
M-B3-6 is the workstream acceptance milestone of WS-B-3. Per ADDENDUM-06
§1 it introduces:

  No new implementation
  No new contract classes
  No new governance mechanisms

Its purpose is to validate that the complete Option-C governance
foundation — Role → Role Assignment → Authority Binding → Operation
Permission → Participation Decision — behaves as a coherent whole across
four verification categories (ADDENDUM-07 §2): Golden, Dark, Failure and
Integration, using persisted records alone (AC-B3-6-1..10).

Acceptance questions (ADDENDUM-06 §3)
--------------------------------------
B36-Q1  Can the governance estate answer "What roles exist?" from
        persisted records alone?              YES — TestMB36CompleteGovernanceChain,
        TestMB36GovernanceAuditReconstruction (role hop resolved as an
        ACTIVE current record; TestMB35RetiredRoleReplay carries the
        retirement disclosure forward)
B36-Q2  Can it answer "Who holds a role?" from persisted records alone?
                                               YES — TestMB36GovernanceAuditReconstruction,
        TestMB36MultiActorGovernance (assignment hop attributed, replayed
        identically in a fresh session)
B36-Q3  Can it answer "Which governance actions may a role participate
        in?" from persisted records alone?     YES — TestMB36ParticipationTrace,
        TestMB36RefusedParticipationReplay (the disclosed chain carries
        binding + permission references in the decision reason)
B36-Q4  Can it answer "Why was participation allowed?" from persisted
        records alone?                         YES — TestMB36ParticipationTrace,
        TestMB36ReplayEquivalence (reason discloses
        principal/role/operation/assignment/binding/permission and
        reproduces struct-identically under replay)
B36-Q5  Can the entire governance chain be replayed and audited?
                                               YES — TestMB36CompleteGovernanceChain,
        TestMB36HistoricalGovernanceChainReplay, TestMB36EndToEndAuditability,
        TestMB36FullGovernanceLifecycle
B36-Q6  Has the WS-S boundary been preserved?  YES — TestMB36FailureAuthenticationBehaviour,
        TestMB36FailureTrustInjection, TestMB36FailureProviderAuthorityLeakage,
        TestMB36FailureConfidenceAuthorityLeakage (F5/F6/F7/F8); no
        authentication, user store, identity-provider, trust or
        requester-evaluated access surface exists anywhere in the estate

Acceptance test estate (ADDENDUM-07 §3-6)
------------------------------------------
internal/operator/governance_acceptance_test.go — 23 test functions, one
per mandated acceptance test. All PASS:

  Golden
  RAT-B3-6-G1  TestMB36CompleteGovernanceChain             PASS
  RAT-B3-6-G2  TestMB36CrossProviderEquivalence           PASS
               (Filesystem + SQLite + PostgreSQL legs all executed —
               the postgres leg recorded no skip precondition)
  RAT-B3-6-G3  TestMB36GovernanceAuditReconstruction      PASS
  RAT-B3-6-G4  TestMB36ParticipationTrace                 PASS
  RAT-B3-6-G5  TestMB36ReplayEquivalence                  PASS
  Dark
  RAT-B3-6-D1  TestMB36RetiredRoleReplay                  PASS
  RAT-B3-6-D2  TestMB36RetiredAssignmentReplay            PASS
  RAT-B3-6-D3  TestMB36RefusedParticipationReplay         PASS
  RAT-B3-6-D4  TestMB36ExplicitNoneSurfaces               PASS
  RAT-B3-6-D5  TestMB36HistoricalGovernanceChainReplay    PASS
  Failure
  RAT-B3-6-F1  TestMB36FailureRoleFabrication             PASS (typed refusal)
  RAT-B3-6-F2  TestMB36FailureAssignmentFabrication       PASS (typed refusal)
  RAT-B3-6-F3  TestMB36FailureAuthorityFabrication        PASS (typed refusal)
  RAT-B3-6-F4  TestMB36FailurePermissionFabrication       PASS (typed refusal)
  RAT-B3-6-F5  TestMB36FailureAuthenticationBehaviour     PASS (refused)
  RAT-B3-6-F6  TestMB36FailureTrustInjection              PASS (refused)
  RAT-B3-6-F7  TestMB36FailureProviderAuthorityLeakage    PASS (refused)
  RAT-B3-6-F8  TestMB36FailureConfidenceAuthorityLeakage  PASS (refused)
  Integration
  RAT-B3-6-I1  TestMB36FullGovernanceLifecycle            PASS
  RAT-B3-6-I2  TestMB36UnderstandingEventLinkage          PASS
  RAT-B3-6-I3  TestMB36PromotionBoundary                  PASS
  RAT-B3-6-I4  TestMB36MultiActorGovernance               PASS
  RAT-B3-6-I5  TestMB36EndToEndAuditability               PASS

Failure-test postures (ADDENDUM-07 §5)
--------------------------------------
  F-1  Role without declaration: session-boundary refusal, typed, never
       repaired or defaulted.
  F-2  Assignment without role: guard defers to the craft hop, which
       refuses the absent Role carriage before persistence.
  F-3  Authority without binding: binding against an unresolved role
       reference refuses at the session boundary; no mutation path can
       fabricate authority from an empty estate.
  F-4  Permission without governance chain: absent Authority Binding
       reference refuses at the craft hop; realising an unresolvable
       binding refuses at the session boundary.
  F-5  Authentication behaviour: no persisted governance document
       carries credential-like surfaces (forbidden-term scan);
       provider-identity and confidence craft surfaces refuse
       fail-closed; evaluation never authenticates — an unauthenticated
       principal is refused, never granted standing.
  F-6  Trust injection: no persisted governance document carries trust
       semantics; the participation outcome derives exclusively from
       the persisted role/assignment/binding/permission records.
  F-7  Provider authority leakage: provider identity refused outright at
       the authority-bearing craft surfaces (binding, permission); the
       F7 probe avoids the duplicate-role refusal by using a
       Collection Owner / Review chain distinct from the F8 probe.
  F-8  Confidence authority leakage: confidence refused outright at the
       authority-bearing craft surfaces; no persisted governance
       document carries confidence carriage.

Separation guarantees (ADDENDUM-07 §8)
--------------------------------------
  Role ≠ Authority          binding required; role alone never decides
  Authority ≠ Authentication   F5; no credential surfaces in any document
  Authority ≠ Trust         F6; evaluation consults governance records only
  Authority ≠ Confidence    F8; confidence refused and absent from carriage
  Permission ≠ Meaning      permissions operation-scoped (M-B3-4 posture
                            carried forward; no meaning/confidence/
                            interpretation surface consulted)

Acceptance criteria (ADDENDUM-06 §10)
--------------------------------------
AC-B3-6-1   The governance chain is replayable.           SATISFIED (G1, G5, D5, I1)
AC-B3-6-2   The governance chain is auditable.            SATISFIED (G3, I5, D4)
AC-B3-6-3   The governance chain is attributable.         SATISFIED (G1, I4 —
            attribution survives replay identically)
AC-B3-6-4   No requester-evaluated access path exists.    SATISFIED (evaluation is
            consultative role standing; F5 posture; DM-9 ACA-3 scan PASS)
AC-B3-6-5   No authority fabrication exists.              SATISFIED (F3; UPS-9
            mutation postures carried forward from M-B3-5)
AC-B3-6-6   No authentication functionality exists.       SATISFIED (F5)
AC-B3-6-7   No user-provider functionality exists.        SATISFIED (no provider
            surface anywhere in the governance estate)
AC-B3-6-8   No trust-exchange functionality exists.       SATISFIED (F6)
AC-B3-6-9   Roles remain separate from authority.         SATISFIED (role-only
            probes refuse: role-without-binding postures carried forward
            from RAT-B3-3D-1 and RAT-B3-4D-1)
AC-B3-6-10  The governance estate is suitable for WS-C and WS-D
            consumption.                                  SATISFIED (D6 estate
            reference; I2/I3 prove linkage with Understanding Event,
            Engram Candidate, Replay and the promotion boundary)

Verification gates (Technical Preservation Checklist posture)
-------------------------------------------------------------
  go vet ./...                                  PASS
  gofmt -l .                                    2 baseline flags only
                                                (internal/contract/gen/
                                                latticecontracts_gen.go,
                                                internal/harness/harness.go)
  go test ./... (all packages)                  PASS
  go test -race ./...                           PASS
  go test ./tests/ -run TestDM9                 PASS (ACA-3: 5 access-path
                                                surfaces scanned, 0
                                                governance-first identifiers)
  go run ./cmd/registergen -verify              PASS (empty diff)
  go run ./cmd/behaviourgen -verify             PASS (empty diff, 0 orphans)

No contract amendment was made: the register remains at revision 18 and
no registergen/behaviourgen regeneration was required or performed. No
generated fixture was hand-edited. M-B3-6 introduces no new contract
classes and no new runtime behaviour — the acceptance estate is test-only
(internal/operator/governance_acceptance_test.go).

Workstream position
-------------------
Within WS-B-3 the Authority-facing position is now:

  M-B3-1  Declared Role Records        COMPLETE · ACCEPTED
  M-B3-2  Role Assignment Records      COMPLETE · ACCEPTED
  M-B3-3  Authority Bindings           COMPLETE · ACCEPTED
  M-B3-4  Operation Permissions        COMPLETE · ACCEPTED
  M-B3-5  Replay & Audit Verification  COMPLETE · ACCEPTED
  M-B3-6  Roles & Permissions Acceptance  COMPLETE · REVIEW-READY

The estate is submitted for Authority disposition. On acceptance WS-B-3
reaches COMPLETE · ACCEPTED and becomes eligible for the WS-B-3
Preservation Package.

Companion filings
-----------------
  WS-B-3-M-B3-6-D1-acceptance-review.md
      Acceptance review, governance chain matrix and the verification
      trace matrix (every AC-B3-6-* criterion mapped to its covering
      verification category per ADDENDUM-07 §7)
  WS-B-3-M-B3-6-D2-governance-explainability-assessment.md
  WS-B-3-M-B3-6-D3-governance-replayability-assessment.md
  WS-B-3-M-B3-6-D4-governance-auditability-assessment.md
  WS-B-3-M-B3-6-D5-ws-b3-closure-report.md
  WS-B-3-M-B3-6-D6-roles-permission-estate-reference.md
