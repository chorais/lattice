WS-B-3 · M-B3-5 · D3
Authority Binding Replay Verification Report
============================================

Milestone deliverable: WS-B-3-M5-D3 (AUTHORITY-ECOS-F-15-WS-B-3-
COMMISSION-ADDENDUM-05 §4)
Class: FB-GOVERNANCE-AUTHORITY-BINDING (Authority Binding Record)
Acceptance criteria: AC-B3-5-3 (authority replay complete)
Tests: RAT-B3-5-3 (golden), RAT-B3-5D-4 (dark — link severance),
RAT-B3-5F-2 (fabrication detection)

Replay verification
-------------------
TestMB35AuthorityBindingReplay (RAT-B3-5-3):

  An authority binding (Reviewer → Review, bound by principal-officer)
  is crafted, persisted and re-opened in a fresh session over the same
  estate:

  - the replayed document is byte-identical to the originally stored
    document
  - the replayed chain state is ACTIVE
  - the binding carriage — declared Role reference, Operation, Bound By,
    Binding Basis — is reconstructable from the persisted document alone

  AC-B3-5-3 SATISFIED: authority lineage replays from persisted records
  alone.

Link severance replay
---------------------
TestMB35MissingGovernanceLinkReplay (RAT-B3-5D-4):

  An active binding is retired through the repository tombstone carrier:

  - the permission whose governance link depends on the binding severs:
    the retired binding contributes no current record
  - participation is refused with the disclosed posture: no active
    operation permission realises an active authority binding binding
    any held role to the operation
  - the refusal replays identically in a fresh session over the same
    estate — severed-link state is a replayable governance fact
  - new craft of a permission against the retired binding is refused
    typed (ET-1) with the DEL-3 disclosure: "a retired binding can no
    longer be realised by an operation permission"

  Authority is never held by the binding in isolation: severing the
  binding severs the authority path end-to-end, and the severance is
  itself auditable.

Fabrication detection
---------------------
TestMB35FailureAuthorityFabricationDetected (RAT-B3-5F-2):

  An update to the persisted binding without a Supersedes declaration is
  refused typed (ET-1) with the UPS-9 disclosure. Authority lineage
  cannot be fabricated by in-place mutation of a binding; correction
  proceeds only through declared supersession.

Conclusion
----------
Authority bindings replay correctly, are attributable and auditable
(AC-B3-3-1..3, AC-B3-3-9); role assignment remains distinct from
authority and authority distinct from authentication and trust
(AC-B3-3-4..6 preserved through replay); provider identity never becomes
authority (RAT-B3-5F-5 shared posture); no requester-evaluated access
path exists (AC-B3-5-9). AC-B3-5-3 SATISFIED.
