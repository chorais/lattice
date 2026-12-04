ECOS-F:15 · WS-B-3 · M-B3-4 Milestone Receipt
Operation Permissions
=============================================

Milestone: M-B3-4 Operation Permissions
Workstream: WS-B-3 Roles & Permissions Foundation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
Commissioning addendum: AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-ADDENDUM-04
Deliverables:  M-B3-4-D1 Operation Permission Catalogue · D2 Role →
               Permission Matrix · D3 Permission Evaluation Rules ·
               D4 Permission Replay Model · D5 Permission Audit Report ·
               D6 Permission Verification Report
Status:        COMPLETE · REVIEW-READY

Milestone posture
-----------------
M-B3-4 realises the final foundational element of the WS-B-3 Option-C
model:

  Role → Role Assignment → Authority Binding → Operation Permission

The adopted core constraint is the addendum's hard implementation rule:

  Permissions attach to operations. Permissions never attach to meaning.

The milestone completes the operation-permission foundation:

  answers exactly "may this assigned role participate in this governance
    operation?" — and nothing more (ADDENDUM-04 §4)
  is a declared, attributed, replayable and auditable governance record
    (INV-1; AC-B3-4-1..3), never credential-based, session-based or
    authentication-based (INV-3; AC-B3-4-8/9)
  realises a referenced ACTIVE authority binding (mandatory Authority
    Binding RecordReference; AC-B3-4-4) — a permission never stands alone
  never grants authority directly: authority remains governance-evaluated
    through the binding chain (INV-4; RAT-B3-4F-5)
  never influences meaning, confidence or interpretation (INV-5;
    AC-B3-4-5..7; BP-3, BP-4)
  introduces no requester-evaluated access path (AC-B3-4-10)

ACLs, capability tokens, authentication checks, passwords, user
directories, API keys, OAuth, OpenID and trust scores remain explicitly
out of scope (ADDENDUM-04 §7; WS-S per
AUTHORITY-ECOS-F-15-WS-S-SCOPING-DECLARATION-01).

Contract amendment (contracts/families/fb-governance-trust-bridge.yaml)
-----------------------------------------------------------------------
One class appended after FB-GOVERNANCE-AUTHORITY-BINDING:
FB-GOVERNANCE-OPERATION-PERMISSION (Governance Operation Permission),
status field-level-implemented, generation active, staging_ref
CCR-STAGE-46, family class_count_declared 10 → 11.

Class derivation traceability (declared in the class record itself):
  owning_adr:            ADR-0124 (Governance)
  owning_determination:  ADR-0124 role model (F:7 §5) with the ADR-0136
                         D-3/D-4 governance-record persistence posture
                         (R-2 pattern) and the recorded-posture doctrine
                         (ADR-0136 D-11); commissioned for realisation by
                         AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
                         ADDENDUM-04 (WS-B-3 M-B3-4 Operation Permissions)
  derivation_source:     ADR-0124 + ADR-0136 D-3/D-4 + ADR-0136 D-11 +
                         the WS-B-3 foundational principles BP-1..BP-4,
                         derived field-level by WS-B-3 M-B3-4; every field
                         traceable to the cited determinations and the
                         acceptance criteria AC-B3-4-1..10, no field
                         introduced beyond those surfaces
  classification:        derived-doctrine

Field surface (exactly-one, required):
  Id               Identifier — declared identity (IR-1; AC-B3-4-1)
  Role             ClosedEnumValue — the closed ADR-0124 set, transcribed
                   verbatim; must equal the declared Role of the
                   referenced declared role record AND of the referenced
                   authority binding (E-ENUM-MEMBERSHIP; AC-B3-2-5
                   lineage; binding-permission consistency AC-B3-4-4)
  Declared Role    RecordReference — typed_targets [FB-GOVERNANCE-ROLE];
                   the referenced record must resolve to an ACTIVE chain
                   at craft (permissions attach to live declarations,
                   never dangling or retired vocabulary; Declaration →
                   Binding → Permission lineage AC-B3-4-3)
  Authority Binding RecordReference — typed_targets
                   [FB-GOVERNANCE-AUTHORITY-BINDING]; the referenced
                   binding must resolve to an ACTIVE chain at craft and
                   its Role and Operation must equal the permission's
                   (AC-B3-4-4 — a permission realises a declared
                   governance constraint; it never stands alone)
  Operation        ClosedEnumValue — the closed 14-operation catalogue of
                   ADDENDUM-03 §6 (the M-B3-3 catalogue), transcribed
                   verbatim; the operation's declared category lives in
                   the catalogue, never re-declared per permission (D1)
  Permitted By     Identifier — declared identity of the permission actor
                   (AC-B3-4-2); provenance attribution, never an
                   authority grant, never an authentication record
  Permitted At     TemporalInstant — grounds the recorded posture
                   (ADR-0136 D-11); deterministic default (see D2)
  Permission Basis StructuredRecord — the governing determination or
                   instrument under which the role is permitted to
                   participate in the operation and the permission
                   outcome; the record records, never exercises
                   (AC-B3-4-3)
  Metadata         Metadata — structural carriage

Invariants INV-1..INV-7 transcribe the addendum's permission model:
declared operational permission, attributed/replayable/auditable (INV-1),
role/operation/binding consistency (INV-2), governance constraint only —
never credential/token/ACL/authentication/session/trust (INV-3),
distinction preservation — no direct authority grant, provider≠authority,
confidence≠authority, no requester-evaluated access surface (INV-4),
permissions never decide meaning (INV-5), lineage survives replay and
every participation decision is reconstructable from persisted records
(INV-6), single canonical identity IR-1 (INV-7).

Generated layer: gen.GovernanceOperationPermission struct + generated
validator produced mechanically by registergen; 9 generated fixtures
(tests/fixtures/generated/fb-governance-operation-permission-*.yaml:
positive-full, missing-required, unknown-field, enum-violation,
cardinality, malformed-value, ref-null, ref-designation-vocabulary,
yaml-profile-alias). No hand-edited generated fixture exists. All
generated contract documentation refreshed.

Register amendment (contracts/register.yaml): revision 17 → 18
--------------------------------------------------------------
revision: 18, revised 2026-12-04; revision note appended to the register
revision history (Revision 18: ECOS-F:15 WS-B-3 M-B3-4 realisation,
OPERATION PERMISSIONS); supported_revisions extended with 18. The
registergen derivation gate passes with an empty diff against the
register inputs (registergen -verify PASS); the behavioural corpus gate
passes with an empty diff and 0 orphans (behaviourgen -verify PASS),
after advancing the behaviourgen corpus revision edit script
(generate.go) from 17 to 18 and regenerating the behaviour fixtures. The
prior revision notes (including the restored Revision 17 note) remain
verbatim in the register revision history.

Revision-18 sweep disclosure (all pins advanced together, one estate):
  - RegisterRevision const pins: topology, discovery, registryseam,
    assessment, evolution, determination, registry, query — 18, plus the
    test-local registerRevision pin in
    internal/repository/layer_test.go (9th pin)
  - corpus pins, three surfaces (all enforced): 6 ×
    tests/fixtures/{repository,discovery,foundation,assessment,
    determination,query}/index.yaml pinned_register: 18 AND
    corpus_test.go PinnedRegister pins (≠ 18 fails); the repository index
    header prose reads "Register Revision 18"; the five remaining index
    header comments deliberately retain their historical "Pinned to
    Register Revision 14" prose as stable corpus baseline labels — the
    enforced pin is the pinned_register literal and the corpus_test
    literal, both at 18 (baseline-label prose is identifier, not a
    revision claim; carried posture from the revision-17 sweep)
  - hand-authored fixture corpus: 17 tests/fixtures/repository/rep-doc-*
    documents at revision 18 (rep-doc-stale-revision.yaml deliberately
    retained at 13 as the RM-1 dark document)
  - behaviourgen corpus revision edit script advanced 17 → 18; behaviour
    fixtures regenerated (corpus re-derivation comment "register
    revision 18")
  - semantic corpus counts re-derived from failure messages (never
    guessed): classes 49 → 50, implemented 48 → 49, determined 1
    (unchanged), invariants 341 → 348, DOCTRINE-BOUND 288 → 294,
    IDENTITY 39 → 40, direct-evaluated 53 → 54 (engine_test.go
    expectations advanced); behaviour integration corpus continuity
    50/49/1
  - registergen population pin: len(classes)+dispositioned == 50
    (49 → 50); platform packaging provenance pins at 18; certify report
    revision pin reads the register in force
  - addressing object-model and disclosure-prose pins carried at the
    register in force per the revision-17 sweep mapping; corpus index
    header baseline labels retained as disclosed above

Operator surface (internal/operator)
------------------------------------
ClassGovernanceOperationPermission registered in the operator class
vocabulary; SchemeForClass accepts "operation-permission" /
FB-GOVERNANCE-OPERATION-PERMISSION; CreateRequest gains PermittedBy /
PermittedAt / PermissionBasis / BindingRef (RoleRef, Role and Operation
already carried from M-B3-2/M-B3-3); craftGovernanceOperationPermission
implements the permission craft with typed, fail-closed refusals in
precedence order:

  empty/absent Role             ET-1 (permission discipline disclosed)
  role outside the closed set   ET-1 (E-ENUM-MEMBERSHIP; closed ADR-0124
                                taxonomy disclosed)
  empty/absent Operation        ET-1 (which-operation is unanswerable)
  operation outside catalogue   ET-1 (closed 14-op catalogue disclosed)
  non-empty ProviderIdentity    ET-1 — provider authority leakage refused
                                (RAT-B3-4F posture family; AC-B3-4-10;
                                INV-4)
  non-empty Confidence          ET-1 — confidence influence refused
                                (RAT-B3-4F-1; AC-B3-4-6)
  empty Permitted By            ET-1 (unattributed permission act)
  empty Permission Basis        ET-1 (the governing instrument is
                                unanswerable — why is unanswerable)
  empty Declared Role ref       ET-1 (lineage discipline AC-B3-4-3)
  empty Authority Binding ref   ET-1 (a permission never stands alone —
                                AC-B3-4-4)
  absent PermittedAt            defaults to the canonical corpus instant
                                (declaredRoleCanonicalInstant) —
                                deterministic craft, never wall-clock

The leakage checks deliberately precede the RoleRef/BindingRef carriage
checks so that a request carrying provider or confidence content is
refused for the leak itself, not for incidental missing carriage
(M-B3-3 precedent; RAT-B3-4F-1 reaches its dedicated refusal).

Session-boundary guard (Session.Create, after the authority-binding
block): operationPermissionGuard verifies permission lineage against the
declared role and authority-binding estate:

  blank Declared Role or
  Authority Binding ref      deferred to craft (craft refusal surface)
  unresolvable Declared Role
  ref                        ET-1 "does not resolve in the estate"
                             (FF-4 typed-refusal posture; AC-B3-4-3)
  retired role chain         ET-1 (DEL-3: retirement is terminal —
                             defence in depth, disclosed unreachable via
                             the operator surface; see D5)
  role consistency divergence
  (permission Role vs declared
  role record Role)          ET-1 (INV-2)
  unresolvable Authority
  Binding ref                ET-1 "does not resolve in the estate"
                             (FF-4 posture; AC-B3-4-3/AC-B3-4-4)
  retired binding chain      ET-1 (DEL-3 — defence in depth, disclosed
                             unreachable; see D5)
  binding-Role divergence    ET-1 (AC-B3-4-4; INV-2)
  binding-Operation
  divergence                 ET-1 (AC-B3-4-4; INV-2)
  second ACTIVE permission for
  the same (Role, Operation)
  pair                       ET-1 (requireNoActiveDuplicatePermission;
                             ADR-0133 D-9 — ambiguous determinations
                             deny); retired chains contribute no current
                             records and are skipped

craftObject gains the operation-permission case; craft.go mark()
registers the repository-retirement marker for the class (registry-mode
removal coherence, AQ-1 precedent). UPS-9 refusal is structural: the
class is not a gen.Assertion, so CraftSuccessor refuses non-Assertion
classes — Session.Update refuses with the disclosed UPS-9 rule.

Faithful carriage note: the generated Go struct types the Declared Role
and Authority Binding fields as scalar strings and therefore cannot
round-trip the contract's RecordReference mappings. The craft path
therefore renders through a local operationPermissionObject struct
(engramObject / roleAssignmentObject / authorityBindingObject precedent)
carrying gen.RecordReference — the persisted document is
contract-faithful; the generated type remains the register-alignment
artefact. Admission is decided exclusively by the certified pipeline.

Participation evaluation surface (internal/operator/permission.go)
------------------------------------------------------------------
D3 · Evaluation rules (EvaluateParticipation(assignee, operation)):
  unknown operation            typed ET-1 (outside the closed catalogue)
  no active role assignment    REFUSED — "no active role assignment …"
                               (RAT-B3-4D-2 posture: permission exists,
                               assignment missing; participation never
                               follows from a binding and permission
                               alone)
  assignment held, no ACTIVE
  permission realising an ACTIVE
  binding for (role, operation) REFUSED — "no active operation
                               permission …" (RAT-B3-4D-1 posture: role
                               exists, no permission; role standing and a
                               binding are necessary but never sufficient)
  assignment + binding + permission
  present (permission.BindingID ==
  binding.Ref.ID)              AUTHORISED, disclosing all three consulted
                               records — assignment, binding, permission
                               (RAT-B3-4-5 operation trace)

D4 · Decision model (ParticipationDecision):
  Outcome      AUTHORISED | REFUSED (shared governance decision
               vocabulary — a participation decision is a governance
               decision, never an authentication, capability or
               visibility decision)
  Reason       disclosed refusal or authorisation basis
  Assignee / Operation   the evaluated pair
  AssignmentRef / BindingRef / PermissionRef   the consulted governance
               records (empty when the posture refused before one was
               consulted)

The decision carries NO timestamp and reads no ambient state: it is a
pure function of the persisted estate, so a participation decision
replays byte-identically from persisted records alone (AC-B3-4-1,
AC-B3-4-3; INV-6). Refused decisions replay identically to authorised
ones (pinned).

EvaluateAuthority is deliberately UNCHANGED at this milestone: the M-B3-3
disposition pinned authority semantics on the assignment + binding chain
(Authority Replay OPERATIONAL), and the permission plane composes below
it. RAT-B3-4F-5 is pinned by demonstrating that with role standing
absent, BOTH EvaluateAuthority and EvaluateParticipation REFUSE despite
the permission existing — a permission never grants authority directly.

Design postures (disclosed for Authority review)
------------------------------------------------
D1 · The Governance Operation Catalogue is the single category carrier.
  The closed 14-operation catalogue is the M-B3-3 catalogue
  (governanceOperations): Governance Operations (Review, Approve,
  Promote, Reject, Retire, Escalate), Runtime Operations (Create Event,
  Create Candidate, Create Engram Candidate, Replay, Re-Evaluate),
  Administrative Operations (Role Assignment, Role Revocation, Role
  Retirement). ADDENDUM-04 §6 names the Administrative category as
  "Create Role, Assign Role, Revoke Role, Retire Role": the ratified
  catalogue wins — those administrative acts are carried by the
  catalogue operations Role Assignment / Role Revocation / Role
  Retirement, and this vocabulary mapping is disclosed rather than
  re-declared per permission (no category field exists in the contract;
  same posture as the M-B3-3 binding decision). Permissions attach to
  catalogue operations; the catalogue is the governed vocabulary.

D2 · Permitted At is deterministic.
  PermittedAt may be supplied explicitly; when omitted it defaults to
  the canonical corpus instant, so identical permissions render
  byte-identical documents apart from the declared identity (pinned
  determinism test) — no wall-clock injection, no ambient state
  (ADR-0136 D-11).

D3 · Participation evaluation is consultative and record-derived.
  EvaluateParticipation consults persisted assignment, binding and
  permission records only. It never consults authentication state (none
  exists — WS-S boundary), never consults provider identity or
  confidence (both refused at craft), and never evaluates a
  requester-supplied access request (no ACL surface — AC-B3-4-10). The
  permission is the declared participation constraint; the composition
  assignment → binding → permission is answered from persisted records
  alone (ADDENDUM-04 §2).

D4 · The participation decision is a replayable governance artefact.
  ParticipationDecision is timestamp-free and pure over the persisted
  estate; authorised and refused decisions both replay identically from
  persisted records (pinned ×3, plus the refused-decision replay pin).
  The decision discloses the consulted AssignmentRef, BindingRef and
  PermissionRef, so "why was this authorised?" is answerable from
  persisted records alone — the RAT-B3-4-5 operation trace.

D5 · Governance-chain retirement is not commissioned; the retired-chain
     refusals are defence in depth.
  Governance-role and authority-binding chains cannot be retired through
  the operator surface (M-B3-1 D4 / M-B3-3 D5 disclosures stand), so the
  guard's retired-role and retired-binding refusals (DEL-3 terminal
  posture) and the duplicate guard's skip of retired chains are
  untestable through the operator surface at M-B3-4. They are
  implemented and disclosed as defence in depth — not claimed as
  exercised coverage.

D6 · Binding-permission consistency is enforced at two hops.
  The permission Role is checked against the referenced declared role
  record's Role AND against the referenced authority binding's Role;
  the permission Operation is checked against the referenced binding's
  Operation. Both hops are exercised by the pinned consistency matrix:
  operation divergence refuses at the binding hop; role divergence
  refuses at the binding hop via a permission that references a
  binding bound to a different declared role record (the declared-role
  hop is exercised by the M-B3-2/M-B3-3 role-consistency refusals and
  by the guard's declared-role check preceding the binding checks).
  A permission therefore cannot realise a binding it does not match
  (AC-B3-4-4; INV-2).

D7 · DM-9 boundary (AC-B3-4-10 posture; AC-B3-5 carried forward).
  Operation-permission identifiers live only on the operator plane. The
  DM-9 protected access-path package set (behaviour / discovery / query /
  registryseam / authoritytrust) contains no permission identifier —
  verified by tests/dm9_access_alignment_test.go (AST scan; all subtests
  PASS, unchanged by this milestone). No requester-evaluated access path
  is introduced.

Verification matrix (internal/operator/operation_permission_test.go — 19 pinned tests)
--------------------------------------------------------------------------------------
Golden
  G1  declare role → assign with attribution → bind Review → permit →
      persisted document carries Id, Role, Declared Role reference,
      Authority Binding reference, Operation, Permitted By, Permitted At
      (canonical instant), Permission Basis and the
      FB-GOVERNANCE-OPERATION-PERMISSION type, retrievable by declared
      identity; EvaluateParticipation returns AUTHORISED disclosing all
      three consulted references; the same principal is REFUSED for an
      operation the chain does not govern (scope discipline)
      (RAT-B3-4-1 Role with permission may participate; AC-B3-4-1..4).
  G2  participation decisions replay identically ×3 — the decision is a
      pure function of the persisted estate (RAT-B3-4-2 Replay).
  G3  fresh-session estate reconstruction: the full decision outcome
      (including all three consulted references) is reconstructable from
      persisted records alone in a new session, and the persisted
      lineage Declaration → Binding → Permission is present in the
      persisted documents (RAT-B3-4-3 Audit; AC-B3-4-3).
  G4  binding-permission consistency: operation divergence refused typed
      at the binding hop; role divergence refused typed at the binding
      hop via a cross-role binding reference; nothing persisted on
      refusal (RAT-B3-4-4; AC-B3-4-4).
  G5  operation trace reconstructable from persisted documents alone:
      each persisted record names its predecessor and the decision
      discloses the consulted chain (RAT-B3-4-5).

Dark
  D1  role standing and binding exist but no ACTIVE permission → REFUSED
      with the no-permission disclosure, no permission reference
      disclosed (RAT-B3-4D-1 Role Exists, No Permission).
  D2  permission and binding exist but no active assignment → REFUSED
      with the no-assignment disclosure (RAT-B3-4D-2 Permission Exists,
      Assignment Missing).
  D3  refused participation replays identically from persisted records —
      refusal is as replayable as authorisation (RAT-B3-4D-3 Historic
      Permission Replay).
  D4  evaluation against an operation outside the closed catalogue →
      typed ET-1 (catalogue discipline).
  D5  permission against an unresolvable Declared Role ref → typed ET-1
      at the session boundary (FF-4 posture); nothing persisted.
  D6  permission realising an unresolvable Authority Binding ref → typed
      ET-1 at the session boundary (FF-4 posture); nothing persisted.
  D7  every missing carriage surface (Role, unknown Role, Operation,
      unknown Operation, ProviderIdentity, Confidence, Permitted By,
      Permission Basis, Declared Role ref, Authority Binding ref —
      10-case table) refused typed ET-1 at the craft hop; nothing
      persisted (PI-1).
  D8  second ACTIVE permission for the same (Role, Operation) pair →
      typed ET-1; a different operation under the same role is accepted
      (pair-scoped positive control) — participation standing stays
      unambiguous (ADR-0133 D-9).

Failure
  F1  non-empty Confidence on a permission request → typed ET-1 refusal;
      permissions never influence confidence (RAT-B3-4F-1; AC-B3-4-6).
  F2  persisted permission documents carry no interpretation-influencing
      content (interpret/classify truth/confidence/visibility/meaning/
      truth) — permissions attach to operations, never meaning
      (RAT-B3-4F-2; AC-B3-4-5..7; INV-5).
  F3  persisted permission documents carry no authentication, credential,
      token, capability or grant content, and no capability-token scheme
      is registered — authentication leakage and capability-grant
      behaviour are structurally absent (RAT-B3-4F-3, RAT-B3-4F-4;
      AC-B3-4-8; INV-3).
  F4  a permission never grants authority directly: with role standing
      absent, BOTH EvaluateAuthority and EvaluateParticipation REFUSE
      despite the permission existing (RAT-B3-4F-5; INV-4).
  F5  supersession of a permission via Session.Update is refused typed
      (UPS-9 — the class declares no Supersedes binding), pinned with a
      fully well-formed request (immutability of the participation
      constraint).
  F6  permission craft is deterministic: two identical requests (distinct
      identities) render byte-identical documents apart from the declared
      identity (no wall-clock injection, ADR-0136 D-11).

Absence proofs (AC-B3-4-1..AC-B3-4-10)
--------------------------------------
AC-B3-4-1   Permissions are replayable: permission records persist and
            read back verbatim; decisions replay identically from
            persisted records alone (G2, G3, D3; INV-6).
AC-B3-4-2   Permissions are attributable: Permitted By / Permission
            Basis / Permitted At are exactly-one required fields refused
            typed when absent (D7).
AC-B3-4-3   Permissions are auditable: every decision discloses the
            consulted AssignmentRef, BindingRef and PermissionRef; the
            Declaration → Binding → Permission chain is reconstructable
            from persisted records (G1, G3, G5).
AC-B3-4-4   Permissions remain operation-scoped and consistent with the
            realised binding: role and operation divergence refused
            typed at both hops (G4; INV-2).
AC-B3-4-5   Permissions never influence meaning: no meaning-bearing
            surface exists on the permission record (F2; INV-5).
AC-B3-4-6   Permissions never influence confidence: non-empty Confidence
            refused typed at craft (F1; INV-4/INV-5).
AC-B3-4-7   Permissions never influence interpretation: the persisted
            record carries no interpretive content (F2; INV-5).
AC-B3-4-8   Permissions remain separate from authentication: no
            authentication surface exists anywhere on the estate (F3
            forbidden-content scan; WS-S boundary preserved; INV-3).
AC-B3-4-9   Permissions remain separate from trust: no trust score,
            credential, capability token or session surface exists (F3;
            INV-3).
AC-B3-4-10  No requester-evaluated access path is introduced: no ACL
            surface exists (M-B3-1 structural absence stands); the DM-9
            AST scan passes unchanged (D7).

Gates (all GREEN at report time)
--------------------------------
  gofmt -l internal cmd tests          2 pre-existing flags only
                                       (latticecontracts_gen.go,
                                       harness.go — unchanged baseline)
  go vet ./...                         clean
  go test ./...                        all 38 packages PASS
  go test -race ./...                  PASS (full estate)
  go run ./cmd/registergen -verify     PASS (empty diff)
  go run ./cmd/behaviourgen -verify    PASS (empty diff, 0 orphans)
  go test ./tests/ -run TestDM9        PASS

Supporting deliverables
-----------------------
  WS-B-3-M-B3-4-D5-permission-audit-report.md
  WS-B-3-M-B3-4-D6-permission-verification-report.md
  (M-B3-2/M-B3-3 precedent: D1..D4 are documented in this receipt; D5/D6
  are filed as the separate audit and verification reports.)

Acceptance position
-------------------
AC-B3-4-1..AC-B3-4-4    SATISFIED (pinned golden + replay matrices).
AC-B3-4-5..AC-B3-4-9    SATISFIED BY ABSENCE / refusal-pinned (proofs
                        above).
AC-B3-4-10              SATISFIED (DM-9 AST scan unchanged; no ACL
                        surface).
Golden, dark and failure matrices complete; integration (Declared →
Assigned → Bound → Permitted → Evaluated → Replayed with full
attribution and consulted-lineage disclosure across the full Option-C
chain) exercised by the golden matrix. Replay and audit verification
across the whole role-and-permission estate remains M-B3-5 scope.

Status
------
M-B3-4 Operation Permissions
COMPLETE · REVIEW-READY

Awaiting Authority disposition before M-B3-5 Replay & Audit Verification.
