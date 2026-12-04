WS-B-3 · M-B3-5 · D4
Permission Replay Verification Report
=====================================

Milestone deliverable: WS-B-3-M5-D4 (AUTHORITY-ECOS-F-15-WS-B-3-
COMMISSION-ADDENDUM-05 §4)
Class: FB-GOVERNANCE-OPERATION-PERMISSION (Governance Operation
Permission)
Acceptance criteria: AC-B3-5-4 (permission replay complete), AC-B3-5-5
(participation decisions replayable)
Tests: RAT-B3-5-4, RAT-B3-5-5, RAT-B3-5-6 (golden), RAT-B3-5D-3 (dark),
RAT-B3-5F-3 (mutation detection)

Replay verification
-------------------
TestMB35PermissionReplay (RAT-B3-5-4):

  An operation permission (Collection Owner → Review, realising an
  active authority binding, permitted by principal-officer) is crafted,
  persisted and re-opened in a fresh session over the same estate:

  - the replayed document is byte-identical to the originally stored
    document
  - the replayed chain state is ACTIVE
  - the permission carriage — Role, Operation, Authority Binding
    reference, Permitted By, Permitted At, Permission Basis — is
    reconstructable from the persisted document alone

  AC-B3-5-4 SATISFIED: permission lineage replays from persisted
  records alone.

Participation decision replay
-----------------------------
TestMB35ParticipationDecisionReplay (RAT-B3-5-5):

  The full chain (role → assignment → binding → permission) is built,
  participation is evaluated, and the estate is re-opened in a fresh
  session:

  - the authorised ParticipationDecision replays identically
    (struct-equal: outcome, reason, assignee, operation, and the
    consulted AssignmentRef / BindingRef / PermissionRef)

TestMB35GovernanceChainReplay (RAT-B3-5-6):

  The complete chain replays end-to-end from persisted records alone in
  a fresh session, with the participation decision identical to the
  original evaluation. No decision state is cached outside the estate.

  AC-B3-5-5 SATISFIED: participation decisions are reconstructable from
  persisted records alone, including the consulted-record lineage.

Mutation detection
------------------
TestMB35FailurePermissionMutationDetected (RAT-B3-5F-3):

  An update to the persisted permission without a Supersedes declaration
  is refused typed (ET-1) with the UPS-9 disclosure. Permission lineage
  cannot be mutated in place.

Refusal replay
--------------
TestMB35RefusedParticipationReplay (RAT-B3-5D-3): the refused
participation posture (binding without permission — RAT-B3-4D-1)
replays identically from persisted records alone. Refusals are
first-class replayable governance outcomes.

Conclusion
----------
Permissions replay correctly, are attributable and auditable, remain
operation-scoped and separate from authentication, trust and confidence
(AC-B3-4-1..10 carried through replay). Evaluation remains consultative
and deterministic: assignment + binding + permission = participation,
reconstructed from persisted records alone. AC-B3-5-4 and AC-B3-5-5
SATISFIED.
