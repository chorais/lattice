WS-B-3 · M-B3-5 · D2
Role Assignment Replay Verification Report
==========================================

Milestone deliverable: WS-B-3-M5-D2 (AUTHORITY-ECOS-F-15-WS-B-3-
COMMISSION-ADDENDUM-05 §4)
Class: FB-GOVERNANCE-ROLE-ASSIGNMENT (Role Assignment Record)
Acceptance criteria: AC-B3-5-2 (assignment replay complete)
Tests: RAT-B3-5-2 (golden), RAT-B3-5D-2 (dark), RAT-B3-5D-3 (refused
participation replay — assignment consult), RAT-B3-5F-4 (mutation
detection)

Replay verification
-------------------
TestMB35AssignmentReplay (RAT-B3-5-2):

  An attributed role assignment (Reviewer → principal-reviewer, assigned
  by principal-officer) is crafted, persisted and re-opened in a fresh
  session over the same estate:

  - the replayed document is byte-identical to the originally stored
    document
  - the replayed chain state is ACTIVE
  - the full attribution carriage — Assignee, Assigned By, Assigned At,
    Assignment Basis, Declared Role reference — is reconstructable from
    the persisted document alone

  AC-B3-5-2 SATISFIED: assignment lineage replays from persisted
  records alone; the assignment answers who assigned this, who received
  it, why and on what basis (BP-2B) without external state.

Retirement replay
-----------------
TestMB35RetiredAssignmentReplay (RAT-B3-5D-2):

  An active assignment is retired through the repository tombstone
  carrier:

  - the retired state replays as RETIRED from persisted records alone
  - participation evaluation for the assignee is refused (the retired
    assignment contributes no role standing)
  - the refusal is identical in a fresh session over the same estate —
    the refused ParticipationDecision replays byte-for-byte

Refused-participation replay
----------------------------
TestMB35RefusedParticipationReplay (RAT-B3-5D-3, RAT-B3-4D-1 posture):

  A principal holds a role with an authority binding but no operation
  permission:

  - participation is refused with the disclosed posture: role standing
    and a binding are necessary but never sufficient — the permission
    record is the declared participation constraint
  - the refused decision replays identically from persisted records
    alone in a fresh session

  Refusal is itself an auditable, replayable governance outcome.

Mutation detection
------------------
TestMB35FailureAssignmentMutationDetected (RAT-B3-5F-4):

  An update to the persisted assignment without a Supersedes declaration
  is refused typed (ET-1) with the UPS-9 disclosure. Assignment lineage
  cannot be mutated in place; correction proceeds only through declared
  supersession.

Failure posture (shared)
------------------------
RAT-B3-5F-5 (shared estate): the persisted assignment document carries
no forbidden authentication/credential/capability content, and provider
identity never enters the attribution carriage (byte-identical crafts
modulo declared identity, RAT-B3-5-7).

Conclusion
----------
Assignments are attributable, replayable and auditable (AC-B3-2-1..3,
AC-B3-2-9); assignment lineage survives replay; no mutation path exists
without supersession; no authentication behaviour (AC-B3-5-2
SATISFIED).
