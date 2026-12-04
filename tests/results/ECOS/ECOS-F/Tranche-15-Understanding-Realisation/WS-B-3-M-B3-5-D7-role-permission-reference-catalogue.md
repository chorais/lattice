WS-B-3 · M-B3-5 · D7
Role & Permission Reference Catalogue
=====================================

Milestone deliverable: WS-B-3-M5-D7 — Role & Permission Reference
Catalogue (AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-ADDENDUM-05 §10).
Status: CANONICAL REFERENCE for all later WS-C, WS-D, WS-E and WS-S work.

Catalogue posture
-----------------
This catalogue describes the realised WS-B-3 Option-C governance
foundation:

  Role → Role Assignment → Authority Binding → Operation Permission →
  Participation Decision

It is descriptive of persisted governance records and the closed
vocabularies they carry. It is not configuration: the runtime declares
no default role/permission matrix, invents no binding surface and grants
no authority. Authority exists only after governance evaluation over
declared records (ADDENDUM-03 §3; RAT-B3-3D-1/-2 and RAT-B3-5D-3/-4
pinned refusals).

Section A — Governance Roles
----------------------------
The realised role vocabulary is the closed ADR-0124 set (E-ENUM-MEMBERSHIP
pinned; roles enter only via contract amendment — see Section D).

  Role                 Purpose                          Governing determination        Typical use
  -------------------  -------------------------------  -----------------------------  -------------------------------------------
  Knowledge Curator    Stewardship of knowledge         ADR-0124 role model (F:7 §5);   Curation-side review participation;
                       artefacts under governance       M-B3-1 declared vocabulary      operations bound to curation duties
  Reviewer             Review participation             ADR-0124; M-B3-1                Review operation against candidates/
                       governance                                                       assertions under declared bindings
  Approver             Approval participation           ADR-0124; M-B3-1                Approve operation in governance
                       governance                                                       workflows
  Collection Owner     Ownership-side governance        ADR-0124; M-B3-1                Governance participation scoped to a
                       for a collection                                                 collection's estate
  Governance Officer   Cross-cutting governance         ADR-0124; M-B3-1                Escalation, review and administrative
                       administration                                                   governance operations
  Administrator        Estate administration            ADR-0124; M-B3-1                Administrative operations (role
                                                                                        assignment, revocation, retirement)

Every realised role record is: declared (BP-1 — not issued, not
authenticated, not credential-bearing), addressable (single canonical
identity, IR-1), attributed (Declared Basis carriage) and replayable
(AC-B3-1; RAT-B3-5-1, RAT-B3-5D-1).

Section B — Operation Permissions
---------------------------------
The realised operation catalogue is the closed 14-operation set of
ADDENDUM-03 §6 (the M-B3-3 catalogue). Permissions attach to these
operations and never to meaning (ADDENDUM-04 §1 hard rule; BP-3).

  Permission            Operation                Category        Description                                            Governance impact
  --------------------  -----------------------  --------------  -----------------------------------------------------  -------------------------------------------
  review                Review                   Governance      Participate in review of governance objects            Consulted before review decisions are
                                                                                                                                 attributed
  approve               Approve                  Governance      Participate in approval of governance objects          Consulted before approval decisions
  promote               Promote                  Governance      Participate in promotion decisions                     Consulted before promotion (assertion-
                                                                                                                                 boundary) decisions
  reject                Reject                   Governance      Participate in rejection of governance objects         Consulted before rejection decisions
  retire                Retire                   Governance      Participate in retirement of governance objects        Consulted before retirement (DEL-path)
                                                                                                                                 decisions
  escalate              Escalate                 Governance      Participate in escalation                              Consulted before escalation decisions
  create-event          Create Event             Runtime         Create an Understanding Event                          Runtime operation gated by governance
                                                                                                                                 standing
  create-candidate      Create Candidate         Runtime         Create a Derived Assertion Candidate                   Runtime operation gated by governance
                                                                                                                                 standing
  create-engram-cand.   Create Engram Candidate  Runtime         Create an Engram Candidate                             Runtime operation gated by governance
                                                                                                                                 standing
  replay                Replay                   Runtime         Replay persisted lineage                               Runtime operation gated by governance
                                                                                                                                 standing
  re-evaluate           Re-Evaluate              Runtime         Re-evaluate persisted understanding                    Runtime operation gated by governance
                                                                                                                                 standing
  role-assignment       Role Assignment          Administrative  Assign a declared role to a principal                  Administrative operation; produces an
                                                                                                                                 attributed governance fact (BP-2)
  role-revocation       Role Revocation          Administrative  Revoke an active role assignment                       Administrative operation; governed
                                                                                                                                 correction of standing
  role-retirement       Role Retirement          Administrative  Retire a declared role or assignment                   Administrative operation; DEL-path
                                                                                                                                 governance

Every realised permission record is: declared, attributed (Permitted By
/ Permitted At / Permission Basis), replayable and auditable
(AC-B3-4-1..3), operation-scoped (AC-B3-4-4), and realises a referenced
ACTIVE authority binding — it never stands alone. Permissions never
influence meaning, confidence or interpretation (AC-B3-4-5..7) and are
separate from authentication and trust (AC-B3-4-8/9). No
requester-evaluated access path exists (AC-B3-4-10).

Section C — Role → Permission Matrix
------------------------------------
Realised posture disclosure: bindings and permissions are per-pair
governance records authored by governance acts, not static runtime
configuration. The runtime declares no default matrix; the cells below
state the default posture governance may realise by declaring a binding
(Role, Operation) and its realising permission. Cells exercised in the
M-B3-5 verification estate are marked.

  Role                  Granted (default posture)                    Denied                                     Conditional
  --------------------  -------------------------------------------  -----------------------------------------  ---------------------------
  Knowledge Curator     Governance operations as bound (verified:    Nothing by default — every operation       None realised
                        role participates only where a binding +      requires its own binding + permission
                        permission pair exists)                       pair
  Reviewer              Review (exercised: RAT-B3-5 chains)          All unbound operations                     None realised
  Approver              Approve (exercised: binding realised)        All unbound operations                     None realised
  Collection Owner      Review (exercised: RAT-B3-5-4/-5-8 chains)   All unbound operations                     None realised
  Governance Officer    Escalate (exercised: RAT-B3-5 chains)        All unbound operations                     None realised
  Administrator         Role Assignment (exercised: RAT-B3-5F-5      All unbound operations                     None realised
                        estate)

Universal negatives (hard boundaries, pinned):
  - No role is granted authority directly: authority is governance-
    evaluated through the binding chain (RAT-B3-3F-1..4, RAT-B3-5F-2)
  - No role is granted influence over meaning, confidence,
    interpretation, truth or visibility (AC-B3-4-5..7; BP-4; C-B3-2)
  - No role record is a credential, capability token or authentication
    surface (C-B3-1, C-B3-3; RAT-B3-5F-5)
  - No operation consults requester-supplied decision inputs
    (AC-B3-5-9): evaluation is consultative over persisted governance
    records alone

Section D — New Role Creation Guide
-----------------------------------
Roles are a CLOSED vocabulary (ADR-0124). The runtime cannot invent a
role: the Role field is a ClosedEnumValue and unknown members are
refused typed (E-ENUM-MEMBERSHIP, pinned in the M-B3-1 estate). A new
governance role therefore enters the system without modifying
foundational contracts at runtime — through the declared-vocabulary
process:

Step 1 — Vocabulary amendment (contract level)
  A new role value enters the FB-GOVERNANCE-ROLE enum through a register
  revision (registergen) under commissioned governance. This is the only
  path by which the role vocabulary grows. It is a contract amendment,
  not runtime invention; until it lands, craft of the new role is
  refused typed.

Step 2 — Declaration (M-B3-1 surface)
  Declare the role record: Session.Create(ClassGovernanceRole, ...).
  Mandatory carriage: Id, Role (enum member from Step 1), Declared Basis
  (the governing determination). Replayable requirement: the declared
  record must persist and replay byte-identically from persisted records
  alone (RAT-B3-5-1). Auditable requirement: Declared Basis names the
  governing determination (hop 1, D5 matrix).

Step 3 — Assignment (M-B3-2 surface)
  Assign the role: Session.Create(ClassGovernanceRoleAssignment, ...).
  Mandatory carriage: Id, Role (must equal the declared role's Role),
  Declared Role RecordReference (ACTIVE chain; unresolvable or retired
  refuses — DEL-3), Assignee, Assigned By, Assignment Basis. Assignments
  never create authority automatically (AC-B3-2-6) and never
  authenticate (AC-B3-2-7/-8). Replayable requirement: full attribution
  carriage reconstructable from the persisted document (RAT-B3-5-2);
  assignment lineage survives replay (AC-B3-2-9). Auditable requirement:
  who assigned, who received, why, on what basis (BP-2B; hop 2, D5
  matrix).

Step 4 — Authority binding (M-B3-3 surface)
  Bind the role to operations:
  Session.Create(ClassGovernanceAuthorityBinding, ...). Mandatory
  carriage: Id, Role (consistent with the declaration), Declared Role
  RecordReference (ACTIVE), Operation (closed 14-op catalogue), Bound By,
  Binding Basis. Replayable requirement: bindings replay from persisted
  records alone (RAT-B3-5-3). Auditable requirement: hop 3 of the D5
  matrix. A binding is a governance constraint, never credential
  possession (ADDENDUM-03 §3).

Step 5 — Operation permission (M-B3-4 surface)
  Realise the binding:
  Session.Create(ClassGovernanceOperationPermission, ...). Mandatory
  carriage: Id, Role (must equal the binding's Role), Declared Role
  RecordReference (ACTIVE), Authority Binding RecordReference (ACTIVE;
  Role and Operation must match the binding), Operation, Permitted By,
  Permitted At (defaults to the canonical instant), Permission Basis.
  Replayable requirement: permission lineage replays from persisted
  records alone (RAT-B3-5-4). Auditable requirement: hop 4 of the D5
  matrix.

Step 6 — Verification obligations for the new role (whatever it is)
  Every new role inherits the same mandatory replay/audit surfaces:
    - declaration, assignment, binding and permission must replay
      byte-identically from persisted records alone (RAT-B3-5-1..4
      posture)
    - participation decisions consulting the new role must be
      reconstructable from persisted records alone, including refusals
      (RAT-B3-5-5, RAT-B3-5D-3 posture)
    - refusal paths must hold: role without binding refused; binding
      without assignment refused; binding without permission refused;
      retired records refuse new craft (DEL-3)
    - no authentication, credential, capability, trust or identity-
      provider semantics may enter any carriage (RAT-B3-5F-5 posture)
    - no requester-evaluated access path may be introduced
      (AC-B3-5-9)

Future-work alignment
---------------------
Future WS-C, WS-D, WS-E and WS-S work introduces new governance roles
through this declared-vocabulary process — never by runtime invention
and never by modifying foundational contracts outside a register
revision. WS-S consumes Declared Principal, Role Assignment and
Authority Binding from WS-B-3 and shall not require breaking contract
changes, identity rewrites, replay rewrites or Engram rewrites
(AUTHORITY-ECOS-F-15-WS-S-SCOPING-DECLARATION-01 §5).
