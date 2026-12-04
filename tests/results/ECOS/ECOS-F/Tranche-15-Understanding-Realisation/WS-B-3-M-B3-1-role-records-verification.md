ECOS-F:15 · WS-B-3 · M-B3-1 Milestone Receipt
Declared Role Records
=============================================

Milestone: M-B3-1 Declared Role Records
Workstream: WS-B-3 Roles & Permissions Foundation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
Adopted scope: Option C Foundation-Only Implementation
Deliverable:   WS-B3-D1 Declared Role Model
Status:        COMPLETE · REVIEW-READY

Milestone posture
-----------------
M-B3-1 realises the declared role record as a first-class contract class and
an operator craft surface. A declared role record:

  is declared, never issued (BP-1)
  carries a closed ADR-0124 role vocabulary
  carries a recorded declaration basis
  is addressable by its declared identity and replayable from
    persisted records alone (AC-B3-1)

The milestone implements the declared role record only. Role assignment
(attribution) is M-B3-2 scope; authority bindings, operation permissions and
replay/audit verification are M-B3-3..M-B3-5 scope. Authentication, identity
providers, user stores, delegation, trust exchange and encryption are
explicitly out of scope (WS-S boundary, AUTHORITY-ECOS-F-15-WS-S-SCOPING-
DECLARATION-01) and no such surface exists — absence proofs below.

Contract amendment (contracts/families/fb-governance-trust-bridge.yaml)
-----------------------------------------------------------------------
One class inserted: FB-GOVERNANCE-ROLE (Governance Role), status
field-level-implemented, generation active, family class_count_declared
7 → 8.

Class derivation traceability (declared in the class record itself):
  owning_adr:            ADR-0124 (Governance) — role model, F:7 §5
  owning_determination:  ADR-0124 ratified role taxonomy, commissioned for
                         realisation by AUTHORITY-ECOS-F-15-WS-B-3-
                         COMMISSION-01 (M-B3-1, WS-B3-D1) under Option C
                         foundation-only scope; BP-1..BP-4 transcribed as
                         invariants
  derivation_source:     ADR-0124 role taxonomy + ADR-0136 D-3/D-4
                         governance-record persistence posture + ADR-0136
                         D-11 recorded-posture doctrine; every field
                         traceable, no field introduced beyond those
                         surfaces
  classification:        derived-doctrine

Field surface (exactly-one, required):
  Id             Identifier — declared identity (IR-1; DG-08 DP-ID-A;
                 AC-B3-1 declared / addressable / replayable)
  Role           ClosedEnumValue — enum [Knowledge Curator, Reviewer,
                 Approver, Collection Owner, Governance Officer,
                 Administrator], transcribed verbatim from the ADR-0124
                 role model (F:7 §5); E-ENUM-MEMBERSHIP; closed set, no
                 consumer may introduce a new role (BP-1); role vocabulary,
                 never a credential or authority grant (AC-B3-9)
  Declared Basis StructuredRecord — non-empty mapping naming the governing
                 determination/instrument under which the role is declared
                 and the declaration outcome; a declaration without a
                 recorded basis would be an unattributed governance act
                 (BP-1; ADR-0136 D-3/D-11)
  Declared At    TemporalInstant — declaration timestamp; deterministic
                 craft (see D3)
  Metadata       map — structural carriage

Invariants INV-1..INV-6 transcribe BP-1..BP-4 and the declaration
discipline: roles are declared never issued, never credential-bearing;
the role set is closed; a declaration must carry its recorded basis; roles
never decide meaning; permissions never attach to meaning (BP-3 hard
workstream boundary).

Generated layer: gen.GovernanceRole struct + generated validator produced
mechanically by registergen; 8 new generated fixtures
(tests/fixtures/generated/fb-governance-role-*.yaml: positive-full,
missing-required, unknown-field, enum-violation, cardinality, malformed-
value, version-violation, yaml-profile-alias). No hand-edited generated
fixture exists. All generated contract documentation refreshed.

Register amendment (contracts/register.yaml): revision 14 → 15
---------------------------------------------------------------
revision: 15, revised 2026-12-04; revision note appended to the register
revision history; supported_revisions extended with 15. The registergen
derivation gate passes with an empty diff against the committed register
inputs (registergen -verify PASS).

Revision-15 sweep disclosure (all pins advanced together, one estate):
  - RegisterRevision const pins: topology, discovery, registryseam,
    assessment, evolution, determination, registry, query — 15
  - internal/understanding/evidence.go pinned_revision — 15
  - behaviourgen corpus revision edit + behaviour fixtures regenerated
    (behaviourgen -verify PASS, empty diff, 0 orphans)
  - hand-authored fixture corpus: tests/fixtures/repository/*.yaml
    document revisions 14 → 15 (rep-doc-stale-revision.yaml deliberately
    retained at 13 as the RM-1 dark document; index.yaml comment aligned
    to Revision 15)
  - corpus pins: 6 × tests/fixtures/{repository,discovery,foundation,
    assessment,determination,query}/index.yaml pinned_register: 15;
    6 × corpus_test.go PinnedRegister != 15
  - internal/repository/layer_test.go registerRevision const — 15
  - semantic corpus counts: classes 46 → 47, implemented 45 → 46,
    determined 1 (unchanged), invariants 321 → 327, DOCTRINE-BOUND
    271 → 276, IDENTITY 36 → 37, direct-evaluated 50 → 51, matrix rows
    321 → 327 (engine_test.go expectations advanced to the re-derived
    corpus); behaviour integration corpus continuity 47/46/1
  - addressing family counts: IDENTITY 7 → 8
  - disclosure prose pins updated to Revision 15 where they describe the
    resolution regime or the register in force:
    internal/understanding/resolve.go (FF-3 unreachability note),
    internal/understanding/evidence.go (RG-1 resolution_regime disclosure),
    internal/understanding/boundary.go, internal/fidelity/fidelity.go
    (FID estate summary), internal/operator/exportimport.go (VG-2 refusal
    disclosure), internal/addressing/objectmodel.go (RM-12/CR-8 routing
    disclosure), internal/lifecycle artefact/admission comments,
    internal/reeval artefact/inputs comments, internal/assessment,
    internal/determination doc/corpus comments, internal/registry,
    cmd/understanding, cmd/lattice comments, tests/scenarios_test.go
    comments
  - retained as stable corpus baseline labels (identifiers, not revision
    claims; consistent across producers and consumers): the
    "register-baseline-14" input-state reference used by the
    understandingevent corpus fixtures and the demonstration commands
    (cmd/lifecycle, cmd/understanding, cmd/reeval, cmd/lattice lifecycle
    demonstration, and their tests). These name the historical baseline
    artefact; renaming them would be a label change with no semantic
    effect and is not required by the register advance.

Operator surface (internal/operator)
------------------------------------
ClassGovernanceRole registered in the operator class vocabulary;
SchemeForClass accepts "role" / FB-GOVERNANCE-ROLE; CreateRequest gains
Role / DeclaredBasis / DeclaredAt; craftGovernanceRole implements the
declared-role craft with typed, fail-closed refusals (PI-1 — the runtime
never invents a role, a basis or a declaration posture):

  empty/absent Role            ET-1 (declaration discipline disclosed)
  role outside the closed set  ET-1 (E-ENUM-MEMBERSHIP; closed taxonomy
                               disclosed)
  absent/empty Declared Basis  ET-1 (unattributed governance act)
  absent DeclaredAt            defaults to the canonical corpus instant
                               (2026-01-01T00:00:00Z) — deterministic
                               craft, never wall-clock

Design postures (disclosed for Authority review)
------------------------------------------------
D1 · Role craft carries no attribution mandate.
  A declared role record is a declared vocabulary record, not an
  attributed governance fact. CreateRequest attribution fields
  (RequestedBy/ExecutedBy/ReviewedBy/ApprovedBy/ProviderIdentity/
  DeterminismProfile) are accepted by the shared craft request shape and
  deliberately ignored for this class: the pinned test proves none of the
  supplied attribution values reach the persisted document. Role
  assignment attribution is M-B3-2 scope (BP-2). This keeps authority and
  attribution separable at the declared-role surface (AC-B3-9).

D2 · Declared Basis is mandatory; DeclaredAt is deterministic.
  A nil/empty Declared Basis refuses typed (D-refusal above). DeclaredAt
  may be supplied explicitly; when omitted it defaults to the canonical
  corpus instant, so identical declarations render byte-identical
  documents apart from the declared identity (pinned determinism test) —
  no wall-clock injection, no ambient state.

D3 · Update/Supersedes is refused for roles (UPS-9 typed path).
  FB-GOVERNANCE-ROLE declares no Supersedes binding, so Session.Update
  refuses with the disclosed UPS-9 rule — honest posture, never silently
  degraded. Role revision is M-B3-2+ governance scope if commissioned.

D4 · Session.Retire on a role record fails typed.
  The tombstone craft path requires Role/Declared Basis fields that the
  retirement surface does not supply for roles; role lifecycle (retirement,
  deprecation) is not commissioned at M-B3-1. The refusal is the existing
  typed fail-closed posture. The repository-plane removal marker case
  (craft.go mark()) is registered for the class so registry-mode removal
  semantics remain coherent for future commissioned surfaces. Disclosed as
  honest-refusal posture, not a silent degradation.

D5 · DM-9 boundary (AC-B3-5).
  Role identifiers live only on the operator plane. The DM-9 protected
  access-path package set (behaviour / discovery / query / registryseam /
  authoritytrust) contains no role identifier — verified by
  tests/dm9_access_alignment_test.go (AST scan; all subtests PASS). The
  operator-plane pin additionally proves role craft emits no capability,
  credential or authority-bearing content.

Verification matrix (internal/operator/role_test.go — 9 pinned tests)
---------------------------------------------------------------------
Golden
  G1  declared role craft persists under the declared identity (both
      opaque and ULID-form identities); persisted document carries the
      declared identity, Role, Declared Basis owning determination and the
      FB-GOVERNANCE-ROLE type — AC-B3-1 declared/addressable/replayable.
  G2  deterministic craft: identical declarations render byte-identical
      documents apart from the declared identity (D2).

Dark
  D1  unknown role name refused typed ET-1 with the closed-taxonomy
      disclosure; nothing persisted.
  D2  empty Role refused typed ET-1 (declaration discipline disclosed).
  D3  missing Declared Basis refused typed ET-1; nothing persisted.
  D4  duplicate declared identity refused typed ET-1 (one identity, one
      owner — WS-B-2 M-B2-3 R-B2-2 posture).
  D5  retired Understanding Event placeholder identity refused typed
      (DP-UE-E/DP-UE-F; the placeholder is retired for every
      identity-bearing record class).

Failure
  F1  role craft with supplied attribution fields persists no attribution
      content (AC-B3-9 separation proof; authority/attribution remain
      separable).
  F2  role craft emits no authority-bearing content (grant/credential/
      token/password/authenticate/capability absent from the persisted
      document — BP-1: roles are never credential-bearing).

Absence proofs (AC-B3-4..AC-B3-8)
---------------------------------
AC-B3-4  No requester-evaluated ACL model is introduced: no ACL surface
         exists anywhere in the estate. Absence is structural — no ACL
         type, no ACL evaluation path, no ACL fixture was created by this
         milestone; the only new permission-relevant surface is the
         declared role record, which carries no permission semantics
         (BP-3: permissions attach to operations, never meaning — the
         operation permission model is M-B3-4 scope).
AC-B3-5  No role identifier appears inside the DM-9 protected access-path
         package set — verified by AST scan (tests/
         dm9_access_alignment_test.go, PASS) plus the operator-plane pin
         (no authority content emitted). Disclosed in D5.
AC-B3-6  No authentication surface exists: no password, token, API key,
         certificate, mTLS or credential verification path was created;
         the failure-matrix pin proves the role record cannot carry
         credential-bearing content. All such concerns are WS-S scope by
         declaration.
AC-B3-7  No user store exists: no user record, user lookup or provider
         resolution path was created. Role craft carries no attribution
         mandate (D1) — there is no principal to store.
AC-B3-8  Roles never influence confidence, interpretation, visibility or
         meaning: the role class has no fields or invariants touching
         confidence, interpretation, visibility or meaning surfaces; no
         evaluation engine reads role records (no consumption path exists
         outside the operator plane); the DM-9 boundary scan confirms no
         access-path coupling.

AC-B3-10 (replay) — declared role records round-trip: the persisted
document answers to its declared identity after persistence (retrieved
from the store by declared identity), carries the full declared surface,
and survives the registered repository removal-marker path. Full role
replay/audit verification is M-B3-5 scope.

Gates (all GREEN at report time)
--------------------------------
  gofmt -l internal cmd tests          2 pre-existing flags only
                                       (latticecontracts_gen.go, harness.go
                                       — unchanged baseline)
  go vet ./internal/... ./cmd/... ./tests/...    clean
  go test ./...                        all 38 packages PASS
  go test -race ./internal/operator/ ./internal/behaviour/ ./tests/
           ./cmd/lattice/              PASS
  go run ./cmd/registergen -verify     PASS (empty diff)
  go run ./cmd/behaviourgen -verify    PASS (empty diff, 0 orphans)
  go test ./tests/ -run TestDM9 -v     all subtests PASS

Acceptance position
-------------------
AC-B3-1  SATISFIED (declared, addressable, replayable — pinned).
AC-B3-2..AC-B3-3  NOT IN SCOPE at M-B3-1 (assignment attribution and
         governance-operation consultation are M-B3-2/M-B3-3/M-B3-4).
AC-B3-4..AC-B3-8  SATISFIED BY ABSENCE (structural absence proofs above).
AC-B3-9  SATISFIED (pinned separation test; authority and attribution
         remain separable).
AC-B3-10 SATISFIED at the declared-record surface (full replay/audit
         verification is M-B3-5).

Status
------
M-B3-1 Declared Role Records
COMPLETE · REVIEW-READY

Awaiting Authority disposition before M-B3-2 Role Assignment Records
(attributed governance facts, BP-2).
