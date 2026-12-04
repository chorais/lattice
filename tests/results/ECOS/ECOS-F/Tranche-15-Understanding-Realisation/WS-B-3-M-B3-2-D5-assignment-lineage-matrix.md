ECOS-F:15 · WS-B-3 · M-B3-2 · WS-B-3-M-B3-2-D5
Role Assignment Lineage Matrix
=============================================

Milestone: M-B3-2 Role Assignment Records
Workstream: WS-B-3 Roles & Permissions Foundation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
Commissioning addendum: AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-ADDENDUM-02
Deliverable:   M-B3-2-D5 Assignment Lineage Matrix
Status:        COMPLETE · REVIEW-READY

Purpose
-------
BP-2B requires that role assignment answer who assigned, who received, why
and on what basis — through persisted state alone (AC-B3-2-9: assignment
lineage survives replay). This matrix traces the mandatory lineage chain
and records, hop by hop, the persisted record from which each hop is
reconstructable. No hop relies on external state, ambient configuration or
runtime inference.

Lineage chain
-------------

  Governing Acts (AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
                  + ADDENDUM-02)
        │  preserved in the chorais authority-act estate; named verbatim
        │  inside each record's Assignment Basis / Declared Basis
        ▼
  Declared Role Record (FB-GOVERNANCE-ROLE)
        │  persisted under its declared identity; declares Role
        │  (closed ADR-0124 set) + Declared Basis (M-B3-1 estate)
        ▼
  Role Assignment Record (FB-GOVERNANCE-ROLE-ASSIGNMENT)
        │  Declared Role field: RecordReference mapping typed
        │  [FB-GOVERNANCE-ROLE] — the Declaration → Assignment hop is
        │  carried ON the assignment document itself (BP-2B; INV-6)
        ▼
  Attribution (BP-2A)
        │  Assignee (who received) · Assigned By (who assigned) ·
        │  Assigned At (when; deterministic default, never wall-clock) ·
        │  Assignment Basis (why and on what governing basis)
        ▼
  Replay
        │  the persisted document answers to its declared identity
        │  (retrieved by declared identity from the certified store);
        │  every lineage field above is read back verbatim from the
        │  persisted record — no reconstruction, no repair, no fabrication

Hop reconstruction (persisted-source discipline)
------------------------------------------------

Hop 1 · Commission → Class.
  FB-GOVERNANCE-ROLE-ASSIGNMENT declares its owning_adr (ADR-0124),
  owning_determination and derivation_source naming ADDENDUM-02 verbatim
  in contracts/families/fb-governance-trust-bridge.yaml. Reconstructable
  from the register input alone (registergen -verify PASS).

Hop 2 · Declaration → Assignment.
  The assignment's Declared Role field is a typed RecordReference mapping
  {target_class: FB-GOVERNANCE-ROLE, identifier: <role-id>}. The runtime
  refuses to substitute or infer this reference: an empty reference is
  refused typed at craft (ET-1) and an unresolvable reference is refused
  typed at the session boundary (FF-4 posture). Every persisted assignment
  therefore names its declaration explicitly.

Hop 3 · Assignment consistency.
  The assignment Role must equal the referenced declared role record's
  declared Role (AC-B3-2-5). The check reads the persisted role document;
  divergence is refused typed. No silent reconciliation exists.

Hop 4 · Attribution carriage.
  Assignee, Assigned By, Assigned At and Assignment Basis are exactly-one
  required contract fields. All four are refused typed when absent (PI-1:
  the runtime never invents an actor, a recipient, a basis or an instant).
  Deterministic craft: AssignedAt defaults to the canonical corpus instant
  (2026-01-01T00:00:00Z), so identical assignments render byte-identical
  documents apart from the declared identity (pinned).

Hop 5 · Replay.
  Persisted documents are the replay medium (no replay-time synthesis).
  The pinned golden test retrieves the persisted record by declared
  identity and verifies every lineage field verbatim. Duplicate assignment
  refusal (one ACTIVE assignment per (Assignee, Role)) preserves the
  unambiguity of the reconstructed standing.

Standing reconstruction
-----------------------
"Who currently holds role R?" is answerable from persisted records alone:
enumerate FB-GOVERNANCE-ROLE-ASSIGNMENT chains, take ACTIVE tips, read
Assignee + Role. The runtime refuses a second ACTIVE assignment for the
same (Assignee, Role), so the answer is always unique. Retired chains
contribute no current records (repository chain state; DEL-3 terminal
discipline).

Disclosures
-----------
  · Role-chain retirement is not commissioned at M-B3-2 (M-B3-1 D4
    disclosure stands: Session.Retire on a role record fails typed). The
    assignment guard nonetheless implements the retired-role refusal
    (Role Retired, DEL-3 terminal posture) as defence in depth; it is
    untestable through the operator surface today and is disclosed as
    implemented-but-unreachable, not as fabricated coverage.
  · FB-GOVERNANCE-ROLE-ASSIGNMENT declares no Supersedes binding: update
    is refused typed (UPS-9). Assignment standing changes enter as new
    governance facts through future commissioned surfaces (M-B3-3+
    scope), never as in-place mutation.

Status
------
WS-B-3-M-B3-2-D5
COMPLETE · REVIEW-READY
