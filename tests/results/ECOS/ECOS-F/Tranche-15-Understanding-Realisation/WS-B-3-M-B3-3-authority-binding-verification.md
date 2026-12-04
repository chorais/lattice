ECOS-F:15 · WS-B-3 · M-B3-3 Milestone Receipt
Authority Bindings
=============================================

Milestone: M-B3-3 Authority Bindings
Workstream: WS-B-3 Roles & Permissions Foundation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
Commissioning addendum: AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-ADDENDUM-03
Deliverables:  M-B3-3-D1 Governance Operation Catalogue · D2 Role
               Authority Binding Matrix · D3 Authority Evaluation Rules ·
               D4 Replayable Authority Decision Model · D5 Authority Audit
               Report · D6 Authority Binding Verification Report
Status:        COMPLETE · REVIEW-READY

Milestone posture
-----------------
M-B3-3 binds Declared Governance Roles (M-B3-1) and Attributed Role
Assignment Records (M-B3-2) to governing operational authority. The
adopted core principle is:

  Authority = Governance Constraint, never Credential Possession.

The milestone continues the established separation chain:

  Provider ≠ Authority · Confidence ≠ Authority · Identity ≠ Authority
  · Role ≠ Authority

An authority binding record:

  answers which role may perform which operation — and nothing more
    (ADDENDUM-03 §4); it never answers who may see information, who is
    authenticated, who is trusted or who owns identity
  is a declared, attributed, replayable and auditable governance record
    (INV-1; AC-B3-3-1..3)
  carries a Declaration → Binding lineage reconstructable from persisted
    records alone (INV-6; AC-B3-3-9)
  never becomes a credential, capability token, permission grant,
    authentication record or trust verdict (INV-3; AC-B3-3-5, AC-B3-3-6)
  never lets provider identity or confidence become authority (INV-4;
    AC-B3-3-7, AC-B3-3-8) and never attaches authority to meaning
    (INV-5; BP-3, BP-4)

Authentication, authorisation tokens, user stores, credentials, session
management, delegation and capability grants remain explicitly out of
scope (WS-S per AUTHORITY-ECOS-F-15-WS-S-SCOPING-DECLARATION-01).

Contract amendment (contracts/families/fb-governance-trust-bridge.yaml)
-----------------------------------------------------------------------
One class appended after FB-GOVERNANCE-ROLE-ASSIGNMENT:
FB-GOVERNANCE-AUTHORITY-BINDING (Governance Authority Binding), status
field-level-implemented, generation active, staging_ref CCR-STAGE-45,
family class_count_declared 9 → 10.

Class derivation traceability (declared in the class record itself):
  owning_adr:            ADR-0124 (Governance)
  owning_determination:  ADR-0124 role model (F:7 §5) with the ADR-0136
                         D-3/D-4 governance-record persistence posture
                         (R-2 pattern) and the recorded-posture doctrine
                         (ADR-0136 D-11); commissioned for realisation by
                         AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
                         ADDENDUM-03 (Authority = Governance Constraint)
  derivation_source:     ADR-0124 + ADR-0136 D-3/D-4 + ADR-0136 D-11 +
                         the WS-B-3 foundational principles BP-1..BP-4,
                         derived field-level by WS-B-3 M-B3-3; every field
                         traceable, no field introduced beyond those
                         surfaces
  classification:        derived-doctrine

Field surface (exactly-one, required):
  Id               Identifier — declared identity (IR-1; AC-B3-3-1)
  Role             ClosedEnumValue — the closed ADR-0124 set, transcribed
                   verbatim; must equal the declared Role of the
                   referenced role record (E-ENUM-MEMBERSHIP; AC-B3-2-5
                   lineage posture); vocabulary under governance
                   evaluation, never a credential and never authority by
                   possession (BP-1; ADDENDUM-03 §3)
  Declared Role    RecordReference — typed_targets [FB-GOVERNANCE-ROLE];
                   the referenced record must resolve to an ACTIVE chain
                   at craft (bindings bind live declarations, never
                   dangling or retired vocabulary; Declaration → Binding
                   lineage AC-B3-3-9)
  Operation        ClosedEnumValue — the closed 14-operation catalogue of
                   ADDENDUM-03 §6, transcribed verbatim; the operation's
                   declared category (Governance, Runtime or
                   Administrative) is carried by the governance operation
                   catalogue, never re-declared per binding (D1)
  Bound By         Identifier — declared identity of the binding actor
                   (AC-B3-3-2); provenance attribution, never an authority
                   grant, never an authentication record (AC-B3-3-5)
  Bound At         TemporalInstant — grounds the recorded posture
                   (ADR-0136 D-11); deterministic default (see D2)
  Binding Basis    StructuredRecord — the governing determination or
                   instrument under which the role is bound to the
                   operation and the binding outcome; the record records,
                   never exercises (AC-B3-3-3)
  Metadata         Metadata — structural carriage

Invariants INV-1..INV-7 transcribe the addendum's authority-binding model:
declared governance constraint, attributed/replayable/auditable (INV-1),
role/operation/identity consistency (INV-2), governance constraint only —
never credential/token/grant/authentication/trust (INV-3), distinction
preservation — assignment≠authority, provider≠authority, confidence≠
authority, no requester-evaluated access surface (INV-4), roles never
decide meaning (INV-5), lineage survives replay and every authority
decision is reconstructable from persisted records (INV-6), single
canonical identity IR-1 (INV-7).

Design decision recorded in the contract: NO Operation-Category contract
field exists. The category classification (ADDENDUM-03 §6) lives in the
governance operation catalogue (D1) and prose — the binding answers
"which role may perform which operation, and nothing more" (§4), so the
category is not a binding-level fact.

Generated layer: gen.GovernanceAuthorityBinding struct + generated
validator produced mechanically by registergen; 9 generated fixtures
(tests/fixtures/generated/fb-governance-authority-binding-*.yaml:
positive-full, missing-required, unknown-field, enum-violation,
cardinality, malformed-value, ref-null, version-violation,
yaml-profile-alias). No hand-edited generated fixture exists. All
generated contract documentation refreshed.

Register amendment (contracts/register.yaml): revision 16 → 17
---------------------------------------------------------------
revision: 17, revised 2026-12-04; revision note appended to the register
revision history; supported_revisions extended with 17. The registergen
derivation gate passes with an empty diff against the register inputs
(registergen -verify PASS); the behavioural corpus gate passes with an
empty diff and 0 orphans (behaviourgen -verify PASS), after advancing the
behaviourgen corpus revision edit script (generate.go) from 16 to 17 and
regenerating the behaviour fixtures.

Revision-17 sweep disclosure (all pins advanced together, one estate):
  - RegisterRevision const pins: topology, discovery, registryseam,
    assessment, evolution, determination, registry, query — 17, plus the
    test-local registerRevision pin in
    internal/repository/layer_test.go (9th pin)
  - corpus pins, three surfaces each (all three enforced): 6 ×
    tests/fixtures/{repository,discovery,foundation,assessment,
    determination,query}/index.yaml pinned_register: 17 AND header prose
    "Register Revision 17"; 6 × corpus_test.go PinnedRegister != 17
  - hand-authored fixture corpus: tests/fixtures/repository/rep-doc-*.yaml
    document revisions 16 → 17 (rep-doc-stale-revision.yaml deliberately
    retained at 13 as the RM-1 dark document)
  - inline revision literals: layer_test unknown-class document,
    understandingevent ×2, session_test divergent document, scenarios_test
    estate block ("revision": 17), determination_test ×3, platform_test
    ×2, provenance/chain_test revision+identity pins @17, query_test
    header expectation 17
  - semantic corpus counts re-derived from failure messages (never
    guessed): classes 48 → 49, implemented 47 → 48, determined 1
    (unchanged), invariants 334 → 341, DOCTRINE-BOUND 282 → 288,
    IDENTITY 38 → 39, direct-evaluated 52 → 53, matrix rows 334 → 341
    (engine_test.go expectations advanced); behaviour integration corpus
    continuity 49/48/1
  - addressing object-model pin: objectmodel_test IDENTITY 9 → 10 with
    the FB-class comment 8 → 9
  - registergen population pin 48 → 49; platform packaging provenance
    pins 16 → 17
  - disclosure prose pins advanced to Revision 17 where they describe the
    register in force or the resolution regime: internal/lifecycle
    artefact/admission, internal/understanding resolve (FF4Only constant)
    /artefact/boundary/evidence (pinned_revision, seam comment and the
    RG-1 resolution_regime observation), internal/reeval artefact/inputs,
    internal/fidelity (estate summary and FID prose), internal/assessment,
    internal/determination (doc), internal/registry, internal/addressing
    objectmodel (RM-12/CR-8 routing disclosure),
    internal/operator/exportimport (VG-2 refusal disclosure),
    internal/registergen (seam declaration comment),
    cmd/understanding (RG-1 resolve comment), cmd/lattice operator tests,
    tests/scenarios_test.go (SP-8 GAP comment), lifecycle_test comment
  - retained as stable corpus baseline labels (identifiers, not revision
    claims): the "register-baseline-14" input-state reference (M-B3-1
    disclosure stands); CFG-16, DEP-1..DEP-16 and T-16 identifier tokens
    are untouched

Operator surface (internal/operator)
------------------------------------
ClassGovernanceAuthorityBinding registered in the operator class
vocabulary; SchemeForClass accepts "authority-binding" /
FB-GOVERNANCE-AUTHORITY-BINDING; CreateRequest gains Operation / BoundBy /
BoundAt / BindingBasis (RoleRef already carried from M-B3-2);
craftGovernanceAuthorityBinding implements the binding craft with typed,
fail-closed refusals in precedence order:

  empty/absent Role             ET-1 (binding discipline disclosed)
  role outside the closed set   ET-1 (E-ENUM-MEMBERSHIP; closed ADR-0124
                                taxonomy disclosed)
  empty/absent Operation        ET-1 (which-operation is unanswerable)
  operation outside catalogue   ET-1 (closed 14-op catalogue disclosed)
  non-empty ProviderIdentity    ET-1 — provider authority leakage refused
                                (RAT-B3-3F-1; AC-B3-3-7)
  non-empty Confidence          ET-1 — confidence authority leakage
                                refused (RAT-B3-3F-2; AC-B3-3-8)
  empty Bound By                ET-1 (unattributed binding act)
  empty Binding Basis           ET-1 (the governing instrument is
                                unanswerable — why is unanswerable)
  empty Declared Role ref       ET-1 (lineage discipline)
  absent BoundAt                defaults to the canonical corpus instant
                                (declaredRoleCanonicalInstant) —
                                deterministic craft, never wall-clock

The leakage checks deliberately precede the RoleRef carriage check so
that a request carrying provider or confidence content is refused for the
leak itself, not for incidental missing carriage (RAT-B3-3F-1/F-2 reach
their dedicated refusals).

Session-boundary guard (Session.Create, after the role-assignment block):
  authorityBindingGuard verifies binding lineage against the declared
  role estate:
    blank Declared Role ref     deferred to craft (craft refusal surface)
    unresolvable Declared Role
    ref                         ET-1 "does not resolve in the estate"
                                (FF-4 typed-refusal posture; INV-6)
    retired role chain          ET-1 (DEL-3: retirement is terminal —
                                defence in depth, disclosed unreachable
                                via the operator surface; see D5)
    role consistency divergence ET-1 (INV-2)
  requireNoActiveDuplicateBinding refuses a second ACTIVE binding for the
  same (Role, Operation) pair (ADR-0133 D-9 — a duplicate would make the
  binding matrix ambiguous); retired chains contribute no current records
  and are skipped.

craftObject gains the authority-binding case; craft.go mark() registers
the repository-retirement marker for the class (registry-mode removal
coherence, AQ-1 precedent).

Faithful carriage note: the generated Go struct types the Declared Role
field as a scalar string and therefore cannot round-trip the contract's
RecordReference mapping. The craft path therefore renders through a local
authorityBindingObject struct (engramObject / roleAssignmentObject
precedent) carrying gen.RecordReference — the persisted document is
contract-faithful; the generated type remains the register-alignment
artefact. Admission is decided exclusively by the certified pipeline.

Authority evaluation surface (internal/operator/authority.go)
-------------------------------------------------------------
D3 · Evaluation rules (EvaluateAuthority(assignee, operation)):
  unknown operation            typed ET-1 (outside the closed catalogue)
  no active role assignment    REFUSED — "no active role assignment …"
                               (RAT-B3-3D-2 posture: binding exists,
                               assignment missing)
  assignment held, no ACTIVE
  binding for (role, operation) REFUSED — "no active authority binding …"
                               (RAT-B3-3D-1 posture: role exists, no
                               binding)
  assignment + binding present AUTHORISED, disclosing both the assignment
                               and binding record references (Consulted
                               lineage)

D4 · Decision model (AuthorityDecision):
  Outcome      AUTHORISED | REFUSED
  Reason       disclosed refusal or authorisation basis
  Assignee / Operation   the evaluated pair
  AssignmentRef / BindingRef   the consulted governance records
  Consulted    the consulted lineage

The decision carries NO timestamp and reads no ambient state: it is a
pure function of the persisted estate, so an authority decision replays
byte-identically from persisted records alone (AC-B3-3-9; INV-6). Refused
decisions replay identically to authorised ones (pinned).

Update/Supersedes is refused for authority bindings (UPS-9 typed path):
the class declares no Supersedes binding, so Session.Update refuses with
the disclosed UPS-9 rule — pinned with a fully well-formed request so the
refusal surfaces at UPS-9, not at carriage.

Design postures (disclosed for Authority review)
------------------------------------------------
D1 · The Governance Operation Catalogue is the single category carrier.
  The closed 14-operation catalogue is transcribed verbatim from
  ADDENDUM-03 §6 into the operator (governanceOperations): Governance
  Operations (Review, Approve, Promote, Reject, Retire, Escalate),
  Runtime Operations (Create Event, Create Candidate, Create Engram
  Candidate, Replay, Re-Evaluate), Administrative Operations (Role
  Assignment, Role Revocation, Role Retirement). Categories are carried
  by the catalogue and prose, never re-declared per binding (contract
  decision above). Bindings attach to catalogue operations; the catalogue
  is the governed vocabulary.

D2 · Bound At is deterministic.
  BoundAt may be supplied explicitly; when omitted it defaults to the
  canonical corpus instant, so identical bindings render byte-identical
  documents apart from the declared identity (pinned determinism test) —
  no wall-clock injection, no ambient state (ADR-0136 D-11).

D3 · Authority evaluation is consultative and record-derived.
  EvaluateAuthority consults persisted assignment and binding records
  only. It never consults authentication state (none exists — WS-S
  boundary), never consults provider identity or confidence (both
  refused at craft), and never evaluates a requester-supplied access
  request (no ACL surface — AC-B3-3-10). Authority exists only after
  governance evaluation (ADDENDUM-03 §3).

D4 · The authority decision is a replayable governance artefact.
  AuthorityDecision is timestamp-free and pure over the persisted estate;
  authorised and refused decisions both replay identically from persisted
  records (pinned ×3, plus the refused-decision replay pin). The decision
  discloses the consulted AssignmentRef and BindingRef, so "why was this
  authorised?" is answerable from persisted records alone.

D5 · Role-chain retirement is not commissioned; the retired-role refusal
     is defence in depth.
  Session.Retire on a role record fails typed (M-B3-1 D4 disclosure
  stands) and roles cannot be retired through the operator surface, so
  the guard's Role Retired refusal (DEL-3 terminal posture) and the
  duplicate guard's skip of retired chains are untestable through the
  operator surface at M-B3-3. They are implemented and disclosed as
  defence in depth — not claimed as exercised coverage.

D6 · DM-9 boundary (AC-B3-3-10 posture; AC-B3-5 carried forward).
  Authority-binding identifiers live only on the operator plane. The
  DM-9 protected access-path package set (behaviour / discovery / query /
  registryseam / authoritytrust) contains no binding identifier —
  verified by tests/dm9_access_alignment_test.go (AST scan; all subtests
  PASS, unchanged by this milestone). No requester-evaluated access path
  is introduced.

Verification matrix (internal/operator/authority_binding_test.go — 17 pinned tests)
------------------------------------------------------------------------------------
Golden
  G1  declare role → assign with attribution → bind Review → persisted
      document carries Id, Role, Declared Role reference, Operation,
      Bound By, Bound At, Binding Basis and the
      FB-GOVERNANCE-AUTHORITY-BINDING type, retrievable by declared
      identity; EvaluateAuthority returns AUTHORISED disclosing the
      consulted assignment and binding references
      (RAT-B3-3-1 Valid Governance Operation · RAT-B3-3-2 Valid Review
      Decision; AC-B3-3-1..3, AC-B3-3-9).
  G2  Approver bound to Promote evaluates AUTHORISED, and the same role
      is REFUSED for an operation it holds no binding for — governance
      authority composes per binding, not per role identity
      (RAT-B3-3-3 Valid Promotion Decision).
  G3  authority decisions replay identically ×3 — the decision is a pure
      function of the persisted estate (RAT-B3-3-4 Authority Replay).
  G4  fresh-session estate reconstruction: the full decision outcome
      (including consulted references) is reconstructable from persisted
      records alone in a new session (RAT-B3-3-5 Audit Reconstruction).

Dark
  D1  role assigned but no ACTIVE binding for the operation → REFUSED
      with the no-binding disclosure, nothing fabricated
      (RAT-B3-3D-1 Role Exists, No Binding).
  D2  binding exists but no active assignment → REFUSED with the
      no-assignment disclosure (RAT-B3-3D-2 Binding Exists, Assignment
      Missing).
  D3  refused decisions replay identically from persisted records —
      refusal is as replayable as authorisation (RAT-B3-3D-3 Historic
      Authority Replay).
  D4  evaluation against an operation outside the closed catalogue →
      typed ET-1 (catalogue discipline).
  D5  binding against an unresolvable Declared Role ref → typed ET-1 at
      the session boundary (FF-4 posture).
  D6  role consistency divergence between binding Role and the declared
      Role of the referenced record → typed ET-1 (INV-2).
  D7  second ACTIVE binding for the same (Role, Operation) pair → typed
      ET-1; a different pair under the same role is accepted (pair-
      scoped positive control) — the binding matrix stays unambiguous
      (ADR-0133 D-9).
  D8  every missing carriage field (Role, Operation, Bound By, Binding
      Basis, Declared Role — 7-case table) refused typed ET-1 at the
      craft hop; nothing persisted (PI-1).

Failure
  F1  non-empty ProviderIdentity on a binding request → typed ET-1
      refusal; provider identity never becomes authority
      (RAT-B3-3F-1; AC-B3-3-7).
  F2  non-empty Confidence on a binding request → typed ET-1 refusal;
      confidence never becomes authority (RAT-B3-3F-2; AC-B3-3-8).
  F3  persisted binding documents carry no authentication, credential,
      token, capability or grant content, and no capability-token scheme
      is registered — authentication leakage and capability-grant
      behaviour are structurally absent (RAT-B3-3F-3, RAT-B3-3F-4;
      AC-B3-3-5, AC-B3-3-6).
  F4  supersession of a binding via Session.Update is refused typed
      (UPS-9), pinned with a fully well-formed request (immutability of
      the governance constraint).

Absence proofs (AC-B3-3-1..AC-B3-3-10)
---------------------------------------
AC-B3-3-1   Authority bindings replay correctly: binding records persist
            and read back verbatim; decisions replay identically from
            persisted records alone (G3/G4, D3).
AC-B3-3-2   Bindings are attributable: Bound By / Binding Basis /
            Bound At are exactly-one required fields refused typed when
            absent (D8).
AC-B3-3-3   Bindings are auditable: every decision discloses the
            consulted AssignmentRef and BindingRef (G1, G4).
AC-B3-3-4   Role assignment remains distinct from authority: assignment
            records create no authority (M-B3-2 proof stands); authority
            exists only after EvaluateAuthority consults both records
            (D3).
AC-B3-3-5   Authority remains distinct from authentication: no
            authentication surface exists anywhere on the estate (F3
            forbidden-content scan; WS-S boundary preserved).
AC-B3-3-6   Authority remains distinct from trust: no trust verdict,
            capability token or grant surface exists (F3; INV-3).
AC-B3-3-7   Provider identity never becomes authority: refused typed at
            craft (F1; INV-4).
AC-B3-3-8   Confidence never becomes authority: refused typed at craft
            (F2; INV-4).
AC-B3-3-9   Authority decisions are reconstructable from persisted
            records: the timestamp-free, pure decision model replays
            byte-identically in fresh sessions (G3, G4, D3; INV-6).
AC-B3-3-10  No requester-evaluated access path is introduced: no ACL
            surface exists (M-B3-1 structural absence stands); the DM-9
            AST scan passes unchanged (D6).

Gates (all GREEN at report time)
--------------------------------
  gofmt -l internal cmd tests          2 pre-existing flags only
                                       (latticecontracts_gen.go, harness.go
                                       — unchanged baseline)
  go vet ./...                         clean
  go test ./...                        all 38 packages PASS
  go test -race ./...                  PASS (full estate)
  go run ./cmd/registergen -verify     PASS (empty diff)
  go run ./cmd/behaviourgen -verify    PASS (empty diff, 0 orphans)
  go test ./tests/ -run TestDM9        PASS

Supporting deliverables
-----------------------
  WS-B-3-M-B3-3-D5-authority-audit-report.md
  WS-B-3-M-B3-3-D6-authority-binding-verification-report.md
  (M-B3-2 precedent: D1..D4 are documented in this receipt; D5/D6 are
  filed as the separate audit and verification reports.)

Acceptance position
-------------------
AC-B3-3-1..AC-B3-3-4    SATISFIED (pinned golden + replay matrices).
AC-B3-3-5..AC-B3-3-8    SATISFIED BY ABSENCE / refusal-pinned (proofs
                        above).
AC-B3-3-9               SATISFIED (timestamp-free pure decision model,
                        pinned replay-identical).
AC-B3-3-10              SATISFIED (DM-9 AST scan unchanged; no ACL
                        surface).
Golden, dark and failure matrices complete; integration (Declared →
Assigned → Bound → Evaluated → Replayed with full attribution and
consulted-lineage disclosure) exercised by the golden matrix. Replay and
audit verification across the whole role estate remains M-B3-5 scope.

Status
------
M-B3-3 Authority Bindings
COMPLETE · REVIEW-READY

Awaiting Authority disposition before M-B3-4 Operation Permissions.
