ECOS-F:15 · WS-B-3 · M-B3-2 Milestone Receipt
Role Assignment Records
=============================================

Milestone: M-B3-2 Role Assignment Records
Workstream: WS-B-3 Roles & Permissions Foundation Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
Commissioning addendum: AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-ADDENDUM-02
Deliverables:  M-B3-2-D1 Role Assignment Contract · D2 Assignment
               Attribution Model · D3 Assignment Persistence · D4
               Assignment Replay · D5 Assignment Lineage Matrix · D6 Role
               Assignment Audit Report
Status:        COMPLETE · REVIEW-READY

Milestone posture
-----------------
M-B3-2 transforms Declared Governance Roles (M-B3-1) into Attributed
Governance Facts. A role assignment record:

  is a governance fact, attributed, replayable and auditable (BP-2,
    BP-2A; AC-B3-2-1..3)
  binds a declared role record through a typed RecordReference (BP-2B
    lineage: Declaration → Assignment reconstructable from persisted
    records alone, AC-B3-2-9)
  answers who assigned, who received, why and on what basis, and when —
    through persisted state alone (BP-2B)
  never creates authority, never authenticates a user and never issues an
    identity (AC-B3-2-6..8; C-B3-1..C-B3-4 caveats preserved)

Permission evaluation, authentication, identity providers, delegation and
capability grants remain explicitly out of scope (M-B3-3+ and WS-S).

Contract amendment (contracts/families/fb-governance-trust-bridge.yaml)
-----------------------------------------------------------------------
One class appended after FB-GOVERNANCE-ROLE: FB-GOVERNANCE-ROLE-ASSIGNMENT
(Governance Role Assignment), status field-level-implemented, generation
active, staging_ref CCR-STAGE-44, family class_count_declared 8 → 9.

Class derivation traceability (declared in the class record itself):
  owning_adr:            ADR-0124 (Governance)
  owning_determination:  ADR-0124 role model (F:7 §5) with the ADR-0136
                         D-3/D-4 governance-record persistence posture
                         (R-2 pattern) and the recorded-posture doctrine
                         (ADR-0136 D-11); commissioned for realisation by
                         AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
                         ADDENDUM-02 (BP-2, BP-2A, BP-2B)
  derivation_source:     ADR-0124 + ADR-0136 D-3/D-4 + ADR-0136 D-11,
                         derived field-level by WS-B-3 M-B3-2; every field
                         traceable, no field introduced beyond those
                         surfaces
  classification:        derived-doctrine

Field surface (exactly-one, required):
  Id               Identifier — declared identity (IR-1; AC-B3-2-2)
  Role             ClosedEnumValue — the closed ADR-0124 set, transcribed
                   verbatim; must equal the declared Role of the
                   referenced role record (E-ENUM-MEMBERSHIP; role
                   consistency AC-B3-2-5); vocabulary, never a credential
  Declared Role    RecordReference — typed_targets [FB-GOVERNANCE-ROLE];
                   the referenced record must resolve to an ACTIVE chain
                   at craft (assignment lineage BP-2B; AC-B3-2-9)
  Assignee         Identifier — declared identity of the principal holding
                   the role (BP-2B; never an authenticated principal,
                   never an issued identity — C-B3-3/C-B3-4)
  Assigned By      Identifier — declared identity of the assigning actor
                   (provenance attribution, never an authority grant,
                   never an authentication record)
  Assigned At      TemporalInstant — grounds the recorded posture
                   (ADR-0136 D-11); deterministic default (see D2)
  Assignment Basis StructuredRecord — the governing determination/instrument
                   under which the role is assigned and the outcome; the
                   record records, never exercises (read-only record
                   discipline; AC-B3-2-6)
  Metadata         Metadata — structural carriage

Invariants INV-1..INV-7 transcribe BP-2/2A/2B and the governance-record
discipline: attributed governance fact (INV-1), role/identity consistency
(INV-2), no authority side-effect (INV-3), roles never decide meaning
(INV-4), records never exercise (INV-5), lineage survives replay (INV-6),
single canonical identity IR-1 (INV-7).

Generated layer: gen.GovernanceRoleAssignment struct + generated validator
produced mechanically by registergen; 9 generated fixtures
(tests/fixtures/generated/fb-governance-role-assignment-*.yaml:
positive-full, missing-required, unknown-field, enum-violation,
cardinality, malformed-value, ref-null, version-violation,
yaml-profile-alias). No hand-edited generated fixture exists. All
generated contract documentation refreshed.

Register amendment (contracts/register.yaml): revision 15 → 16
---------------------------------------------------------------
revision: 16, revised 2026-12-04; revision note appended to the register
revision history; supported_revisions extended with 16. The registergen
derivation gate passes with an empty diff against the register inputs
(registergen -verify PASS).

Revision-16 sweep disclosure (all pins advanced together, one estate):
  - RegisterRevision const pins: topology, discovery, registryseam,
    assessment, evolution, determination, registry, query — 16
  - internal/understanding/evidence.go pinned_revision — 16 (including the
    RG-1 resolution_regime disclosure)
  - behaviourgen corpus revision edit + behaviour fixtures regenerated
    (behaviourgen -verify PASS, empty diff, 0 orphans)
  - hand-authored fixture corpus: tests/fixtures/repository/*.yaml
    document revisions 15 → 16 (rep-doc-stale-revision.yaml deliberately
    retained at 13 as the RM-1 dark document; index.yaml comment aligned
    to Revision 16)
  - corpus pins: 6 × tests/fixtures/{repository,discovery,foundation,
    assessment,determination,query}/index.yaml pinned_register: 16;
    6 × corpus_test.go PinnedRegister != 16
  - internal/repository/layer_test.go registerRevision const — 16;
    inline revision literals advanced (unknown-class document, divergent
    document, understandingevent negatives, scenarios_test estate block)
  - semantic corpus counts: classes 47 → 48, implemented 46 → 47,
    determined 1 (unchanged), invariants 327 → 334, DOCTRINE-BOUND
    276 → 282, IDENTITY 37 → 38, direct-evaluated 51 → 52, matrix rows
    327 → 334 (engine_test.go expectations advanced to the re-derived
    corpus); behaviour integration corpus continuity 48/47/1
  - addressing family counts: IDENTITY 8 → 9
  - registergen population pin 47 → 48; determination envelope
    expectations Revision 15 → 16; platform packaging provenance pins
    15 → 16; provenance chain identity pins @15 → @16; query header
    expectation 15 → 16
  - disclosure prose pins updated to Revision 16 where they describe the
    resolution regime or the register in force: internal/registergen
    (seam declaration comment), internal/understanding resolve/boundary/
    evidence, internal/fidelity (FID estate summary), internal/lifecycle
    artefact/admission comments, internal/understanding artefact,
    internal/reeval artefact/inputs, internal/assessment,
    internal/determination doc/corpus, internal/registry,
    internal/operator/exportimport (VG-2 refusal disclosure),
    internal/addressing/objectmodel (RM-12/CR-8 routing disclosure),
    cmd/understanding, cmd/lattice comments/tests, tests/scenarios_test.go
  - retained as stable corpus baseline labels (identifiers, not revision
    claims): the "register-baseline-14" input-state reference (M-B3-1
    disclosure stands)

Operator surface (internal/operator)
------------------------------------
ClassGovernanceRoleAssignment registered in the operator class vocabulary;
SchemeForClass accepts "role-assignment" / FB-GOVERNANCE-ROLE-ASSIGNMENT;
CreateRequest gains RoleRef / Assignee / AssignedBy / AssignedAt /
AssignmentBasis; craftGovernanceRoleAssignment implements the assignment
craft with typed, fail-closed refusals (PI-1 — the runtime never invents
an actor, a recipient, a basis, a role or a lineage reference):

  empty/absent Role            ET-1 (assignment discipline disclosed)
  role outside the closed set  ET-1 (E-ENUM-MEMBERSHIP; closed taxonomy
                               disclosed)
  empty Assignee               ET-1 (BP-2A: not an attributable fact)
  empty Assigned By            ET-1 (BP-2A: unattributed governance act)
  nil/empty Assignment Basis   ET-1 (BP-2B: why is unanswerable)
  empty Declared Role ref      ET-1 (BP-2B lineage discipline)
  absent AssignedAt            defaults to the canonical corpus instant
                               (2026-01-01T00:00:00Z) — deterministic
                               craft, never wall-clock

Session-boundary guard (Session.Create, before craft):
  roleAssignmentGuard verifies assignment lineage against the declared
  role estate:
    unresolvable Declared Role ref  ET-1 "does not resolve in the estate"
                                    (FF-4 typed-refusal posture; BP-2B,
                                    AC-B3-2-9)
    retired role chain              ET-1 (DEL-3: retirement is terminal)
    role consistency divergence     ET-1 (AC-B3-2-5)
  requireNoActiveDuplicateAssignment refuses a second ACTIVE assignment
  binding the same principal to the same role (dark posture: Duplicate
  Assignment; ADR-0133 D-9 — a duplicate would make standing ambiguous);
  retired chains contribute no current records and are skipped.

craftObject gains the assignment case; craft.go mark() registers the
repository-retirement marker for the class (registry-mode removal
coherence, AQ-1 precedent).

Faithful carriage note: the generated Go struct types the Declared Role
field as a scalar string and therefore cannot round-trip the contract's
RecordReference mapping. The craft path therefore renders through a local
roleAssignmentObject struct (engramObject precedent) carrying
gen.RecordReference — the persisted document is contract-faithful; the
generated type remains the register-alignment artefact. Admission is
decided exclusively by the certified pipeline (the certified fixtures and
the generated validator enforce the mapping shape; a scalar reference is
refused E-REF-TYPING).

Design postures (disclosed for Authority review)
------------------------------------------------
D1 · Assignment attribution is the record's substance.
  Unlike declared role records (M-B3-1 D1), assignment records carry
  attribution by mandate: Assignee/AssignedBy/AssignmentBasis are exactly-
  one required fields refused typed when absent. The shared CreateRequest
  attribution fields (RequestedBy/ExecutedBy/ReviewedBy/ApprovedBy/
  ProviderIdentity/DeterminismProfile) are not consumed for this class —
  attribution arrives through the assignment's own contract fields
  (BP-2A), keeping authority and attribution separable (AC-B3-9).

D2 · Assigned At is deterministic.
  AssignedAt may be supplied explicitly; when omitted it defaults to the
  canonical corpus instant, so identical assignments render byte-identical
  documents apart from the declared identity (pinned determinism test) —
  no wall-clock injection, no ambient state (ADR-0136 D-11).

D3 · Update/Supersedes is refused for assignments (UPS-9 typed path).
  FB-GOVERNANCE-ROLE-ASSIGNMENT declares no Supersedes binding, so
  Session.Update refuses with the disclosed UPS-9 rule — an immutable
  governance fact cannot be advanced as an authority-mutating successor
  surface (pinned). Standing changes enter as new governance facts through
  future commissioned surfaces (M-B3-3+ scope).

D4 · Role-chain retirement is not commissioned; the retired-role refusal
     is defence in depth.
  Session.Retire on a role record fails typed (M-B3-1 D4 disclosure
  stands), so the guard's Role Retired refusal (DEL-3 terminal posture) is
  untestable through the operator surface at M-B3-2. It is implemented
  and disclosed as defence in depth — not claimed as exercised coverage.
  The duplicate guard's skip of retired chains is disclosed identically.

D5 · Duplicate standing is refused, never re-declared.
  One ACTIVE assignment per (Assignee, Role). "Who currently holds role
  R?" is therefore always uniquely answerable from persisted records alone
  (ADR-0133 D-9: ambiguous determinations deny). Role standing changes
  will enter as new governance facts through future commissioned surfaces.

D6 · DM-9 boundary (AC-B3-2-10 posture; AC-B3-5 carried forward).
  Assignment identifiers live only on the operator plane. The DM-9
  protected access-path package set (behaviour / discovery / query /
  registryseam / authoritytrust) contains no assignment identifier —
  verified by tests/dm9_access_alignment_test.go (AST scan; all subtests
  PASS, unchanged by this milestone). No requester-evaluated access path
  is introduced.

Verification matrix (internal/operator/role_assignment_test.go — 10 pinned tests)
----------------------------------------------------------------------------------
Golden
  G1  declare role → assign with full attribution → persisted document
      carries Id, Role, Declared Role reference, Assignee, Assigned By,
      Assigned At, Assignment Basis and the FB-GOVERNANCE-ROLE-ASSIGNMENT
      type, retrievable by declared identity (AC-B3-2-1..4, AC-B3-2-9).
  G2  deterministic craft: identical assignments render byte-identical
      documents apart from the declared identity (D2).

Dark
  D1  unknown assigned role refused typed ET-1 with the closed-taxonomy
      disclosure; nothing persisted (E-ENUM-MEMBERSHIP).
  D2  assignment against an unresolvable declared role record refused
      typed ET-1 at the session boundary (Role Missing; FF-4 posture).
  D3  role consistency divergence refused typed ET-1 (AC-B3-2-5).
  D4  duplicate assignment (same principal, same role, ACTIVE) refused
      typed ET-1; nothing persisted.
  D5  every missing carriage field (Role, Assignee, Assigned By,
      Assignment Basis, Declared Role) refused typed ET-1 at the craft
      hop; nothing persisted (PI-1).

Failure
  F1  assignment records carry no authentication or issuance content
      (grant/credential/token/password/authenticate/capability/issuance
      absent from the persisted document — AC-B3-2-7, AC-B3-2-8; C-B3-3).
  F2  assignments create no authority: no Authority carriage on the
      persisted document, no consumption path exists, and supersession is
      refused typed (UPS-9 disclosure) — AC-B3-2-6.

Absence proofs (AC-B3-2-6..AC-B3-2-10)
---------------------------------------
AC-B3-2-6  Assignments never create authority automatically: INV-3;
           no Authority surface on the record (pinned); no evaluation
           engine reads assignment records (structural absence).
AC-B3-2-7  Assignments never authenticate users: no authentication
           behaviour exists anywhere on the surface (pinned forbidden-
           content scan; WS-S boundary preserved).
AC-B3-2-8  Assignments never issue identities: no issuance surface;
           Assignee/Assigned By record declared identity references only
           (INV-2; C-B3-4 attest-never-mint).
AC-B3-2-9  Assignment lineage survives replay: the Declaration →
           Assignment hop is carried on the document and read back
           verbatim from persisted records (pinned; full chain in
           WS-B-3-M-B3-2-D5-assignment-lineage-matrix.md).
AC-B3-2-10 No requester-evaluated access path is introduced: no ACL
           surface exists (M-B3-1 structural absence stands); the DM-9
           AST scan passes unchanged (D6).

AC-B3-2-1..4  SATISFIED (attributed, replayable, auditable, identity- and
role-consistent — pinned golden matrix).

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
  go test ./tests/ -run TestDM9        PASS

Supporting deliverables
-----------------------
  WS-B-3-M-B3-2-D5-assignment-lineage-matrix.md
  WS-B-3-M-B3-2-D6-assignment-audit-report.md

Acceptance position
-------------------
AC-B3-2-1..AC-B3-2-5   SATISFIED (pinned).
AC-B3-2-6..AC-B3-2-10  SATISFIED BY ABSENCE / pinned (proofs above).
Golden, dark and failure matrices complete; integration (Declared →
Assigned → Persisted → Replayed with full attribution) exercised by the
golden matrix. Replay/audit verification across the role estate as a
whole is M-B3-5 scope.

Status
------
M-B3-2 Role Assignment Records
COMPLETE · REVIEW-READY

Awaiting Authority disposition before M-B3-3 Authority Bindings.
