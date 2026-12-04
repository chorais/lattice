WS-B-3 · M-B3-5 · D1
Role Replay Verification Report
===============================

Milestone deliverable: WS-B-3-M5-D1 (AUTHORITY-ECOS-F-15-WS-B-3-
COMMISSION-ADDENDUM-05 §4)
Class: FB-GOVERNANCE-ROLE (Declared Governance Role)
Acceptance criteria: AC-B3-5-1 (role replay complete)
Tests: RAT-B3-5-1 (golden), RAT-B3-5D-1 (dark), RAT-B3-5F-5 (failure,
shared estate)

Replay verification
-------------------
TestMB35RoleReplay (RAT-B3-5-1):

  A declared governance role (Governance Officer) is crafted, persisted
  and re-opened in a fresh session over the same estate:

  - the replayed document is byte-identical to the originally stored
    document (persisted-record replay, not regeneration)
  - the replayed chain state is ACTIVE (repository ChainActive)
  - the replayed Status (found / state / resolved record reference /
    canonical address) is identical to the first session's

  AC-B3-5-1 SATISFIED: role lineage replays from persisted records
  alone.

Retirement replay
-----------------
TestMB35RetiredRoleReplay (RAT-B3-5D-1):

  A declared role is retired through the repository tombstone carrier
  (Layer.Retire — the sole retirement path, DEL-1; operator retire
  surface does not supply governance carriage for the governance
  classes, M-B3-1 D4 disclosure standing):

  - the role chain state is RETIRED immediately after retirement
  - in a fresh session over the same estate, the retired state replays
    from persisted records alone (RETIRED, no re-derivation)
  - new craft against the retired role is refused typed (ET-1) with the
    DEL-3 disclosure: "a retired role can no longer receive
    assignments (DEL-3)"

  Retirement is a replayable governance fact, not transient runtime
  state.

Failure posture (shared)
------------------------
TestMB35FailureAuthenticationSemanticsRefused (RAT-B3-5F-5) verifies the
persisted role document carries no forbidden authentication, credential
or capability content (password, credential, capability token,
authenticate, access token, session token, oauth, openid, api key) and
that the role attribution carriage is provider-invariant (RAT-B3-5-7:
two role crafts differing only in ProviderIdentity render byte-identical
documents apart from the declared identity — provider identity never
enters the attribution carriage).

Conclusion
----------
Declared role records are declared, addressable and replayable
(AC-B3-1); retirement replays and DEL-3 holds (AC-B3-5-1 SATISFIED). No
lineage gap, no authentication surface, no authority side-effect.
