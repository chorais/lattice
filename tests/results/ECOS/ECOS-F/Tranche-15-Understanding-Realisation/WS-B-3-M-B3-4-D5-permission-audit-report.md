ECOS-F:15 · WS-B-3 · M-B3-4 · WS-B-3-M4-D5
Permission Audit Report
=============================================

Milestone: M-B3-4 Operation Permissions
Workstream: WS-B-3 Roles & Permissions Foundation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
Commissioning addendum: AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-ADDENDUM-04
Deliverable:   M-B3-4-D5 Permission Audit Report
Status:        COMPLETE · REVIEW-READY

Scope
-----
This report audits the implemented operation-permission path — contract
class FB-GOVERNANCE-OPERATION-PERMISSION, operator craft surface
(craftGovernanceOperationPermission), session-boundary guard
(operationPermissionGuard + requireNoActiveDuplicatePermission), the
participation evaluation surface (EvaluateParticipation /
ParticipationDecision, internal/operator/permission.go) and the pinned
verification estate (internal/operator/operation_permission_test.go,
19 tests) — against the addendum's permission disciplines. Every
finding below is evidenced by an executable pin or by structural
absence.

Audit determinations
--------------------

A1 · No fabrication.
  The runtime never invents a permission surface: Role (closed ADR-0124
  set), Operation (closed 14-op catalogue), Permitted By, Permission
  Basis, the Declared Role reference and the Authority Binding
  reference are all exactly-one required fields refused typed when
  absent (PI-1). Neither reference is substituted, inferred or
  defaulted — empty refuses typed at craft; unresolvable refuses typed.
  PermittedAt, when omitted, defaults to the canonical corpus instant —
  a deterministic posture, not an invented fact (ADR-0136 D-11).
  Pinned: TestMB34PermissionRefusesMissingCarriageFields (10-case
  table), TestMB34PermissionRefusesMissingRoleRef,
  TestMB34PermissionRefusesMissingBindingRef,
  TestMB34EvaluationRefusesUnknownOperation.

A2 · No mutation.
  Operation permissions are immutable governance facts. The class
  declares no Supersedes binding, so Session.Update refuses typed
  (UPS-9 disclosure) — pinned with a fully well-formed request so the
  refusal surfaces at UPS-9 and not at carriage
  (TestMB34PermissionRefusesSupersession). In-place mutation paths do
  not exist (repository Update is provenance-monotonic supersession
  only; DEL-3 retirement is terminal). Permission-standing changes
  enter as new governance facts through commissioned craft only.

A3 · No evaluation fabrication.
  EvaluateParticipation is consultative only: it reads persisted
  assignment, binding and permission records and never grants
  participation that the assignment → binding → permission composition
  does not declare. An operation outside the closed catalogue refuses
  typed; a role held without an ACTIVE permission realising an ACTIVE
  binding for the (role, operation) pair is REFUSED (RAT-B3-4D-1); a
  permission without an active role assignment is REFUSED
  (RAT-B3-4D-2). The evaluation cannot authorise by inference, by
  possession, or by absence of refusal — authorisation requires all
  consulted records to be present and ACTIVE. EvaluateAuthority is
  deliberately unchanged (M-B3-3 pinned): a permission alone grants no
  authority — both evaluations refuse without an active assignment
  (TestMB34PermissionGrantsNoAuthorityDirectly, RAT-B3-4F-5).
  Pinned: TestMB34RefusedRoleExistsNoPermission,
  TestMB34RefusedPermissionExistsAssignmentMissing,
  TestMB34EvaluationRefusesUnknownOperation,
  TestMB34PermissionGoldenParticipation (positive composition scope).

A4 · No decision mutation.
  ParticipationDecision is timestamp-free and pure over the persisted
  estate. Decisions cannot drift between evaluation and replay:
  authorised and refused decisions both replay identically from
  persisted records in fresh sessions (AC-B3-4-1; INV-6). Pinned:
  TestMB34ParticipationReplayIdentical (×3),
  TestMB34RefusedParticipationReplaysFromEstate,
  TestMB34ParticipationReconstructableFromEstate,
  TestMB34PermissionDeterministic.

A5 · No provider authority leakage.
  A permission request carrying non-empty ProviderIdentity is refused
  typed ET-1 ("never a provider authority grant") before the
  RoleRef/BindingRef carriage checks — the provider remains provenance
  only (F-MB25 posture lineage; AC-B3-4-8 adjacency; INV-4). The
  refusal precedence places the leakage checks ahead of the reference
  carriage checks so the leak itself is the refused condition.
  Pinned: within TestMB34PermissionRefusesMissingCarriageFields
  ("provider identity surface" case).

A6 · No confidence leakage.
  A permission request carrying non-empty Confidence is refused typed
  ET-1 ("permissions never influence") under the same precedence
  discipline (AC-B3-4-6; INV-4; D13 doctrine — confidence remains
  participatory, influential and non-governing).
  Pinned: TestMB34PermissionRefusesConfidenceLeakage; the same posture
  is additionally carried inside the carriage table ("confidence
  surface" case).

A7 · No authentication or capability behaviour.
  No authentication surface exists anywhere on the estate (WS-S
  boundary per AUTHORITY-ECOS-F-15-WS-S-SCOPING-DECLARATION-01):
  persisted permission documents carry no grant/credential/token/
  password/authenticate/capability content (forbidden-content scan),
  no capability-token scheme is registered in the operator vocabulary,
  and no requester-evaluated access path exists (AC-B3-4-8,
  AC-B3-4-10). Pinned:
  TestMB34PermissionEmitsNoAuthenticationOrCapabilityContent;
  tests/dm9_access_alignment_test.go (DM-9 AST scan) passes unchanged.

A8 · No duplicate-permission ambiguity.
  One ACTIVE permission per (declared role, operation) pair: a second
  ACTIVE permission for the same pair is refused typed (ADR-0133 D-9 —
  ambiguous determinations deny). "Which roles may participate in
  operation O?" is therefore always uniquely answerable from the
  persisted permission matrix alone. A different operation under the
  same role is accepted — the constraint is pair-scoped, verified with
  a positive control. Pinned:
  TestMB34PermissionRefusesDuplicatePermission.

A9 · No meaning authority (BP-3, BP-4).
  Permissions attach participation to catalogue operations, never to
  meaning: no permission surface interprets, classifies, promotes
  truth, modifies confidence or governs visibility (INV-5). The
  operation vocabulary is closed and procedural; no semantic or
  interpretive operation exists in the catalogue (structural absence —
  the 14 operations of the M-B3-3 catalogue are the entire vocabulary).
  Pinned: TestMB34PermissionEmitsNoInterpretationInfluence.

A10 · Lineage integrity.
  Every permission names its governance chain through typed
  RecordReferences (Declared Role → FB-GOVERNANCE-ROLE; Authority
  Binding → FB-GOVERNANCE-AUTHORITY-BINDING) and every decision
  discloses the consulted AssignmentRef, BindingRef and PermissionRef.
  Binding-permission consistency is enforced at two hops — the
  permission's Role is checked against both the declared role record
  and the referenced binding's Role, and its Operation against the
  binding's Operation — so a permission cannot realise a binding it
  does not match. The chain Assignment + Binding + Permission →
  Participation Decision is reconstructable from persisted records
  alone (AC-B3-4-3, AC-B3-4-1; INV-1, INV-6). Pinned:
  TestMB34BindingPermissionConsistencyRefusals,
  TestMB34OperationTraceReconstructable,
  TestMB34ParticipationReconstructableFromEstate.

Role-chain retirement disclosure
--------------------------------
Governance roles and authority bindings cannot be retired through the
operator surface (M-B3-1 D4 / M-B3-3 D5 disclosures stand), so the
guard's retired-chain refusals (DEL-3) and the duplicate guard's
retired-chain skip are implemented as defence in depth and are not
exercisable coverage at M-B3-4. They are disclosed, not claimed.

Audit conclusion
----------------
No permission fabrication, no decision mutation, no evaluation
fabrication, no provider leakage, no confidence leakage, no
authentication or capability behaviour, no duplicate-matrix ambiguity
and no meaning authority were identified within the audited estate.
The operation-permission path is honest, fail-closed and
replay-faithful.

Status
------
M-B3-4-D5 Permission Audit Report
COMPLETE · REVIEW-READY
