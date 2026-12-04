ECOS-F:15 · WS-B-3 · M-B3-6 · D6
Roles & Permission Estate Reference
====================================

Deliverable: WS-B-3-M6-D6
Milestone:   M-B3-6 Roles & Permissions Acceptance
Parent act:  AUTHORITY-ECOS-F-15-WS-B-3-COMMISSION-01
Status:      COMPLETE · REVIEW-READY
Audience:    WS-C · WS-D · WS-E · WS-S consumers

Purpose
-------
This is the consolidated governance reference for the accepted WS-B-3
estate. It extends the M-B3-5 D7 Role & Permission Reference Catalogue
(catalogue detail baseline, retained as filed) with the acceptance-stage
coherence evidence of M-B3-6 and the model summaries below. Consumers
should read this document first and the D7 catalogue for per-record
detail.

1. Governance Chain Model
--------------------------
  Declared Governance Role
      ↓ (attribution)
  Role Assignment
      ↓ (realisation)
  Authority Binding
      ↓ (realisation)
  Operation Permission
      ↓ (consultative evaluation)
  Participation Decision

Chain invariants (all pinned by the M-B3-6 acceptance estate):
  - Every hop is a persisted, addressable, attributed, replayable,
    auditable record (G1, G3, I5)
  - Evaluation is consultative: the outcome derives exclusively from
    the persisted chain (F5/F6/F7/F8 exclude authentication, trust,
    provider identity and confidence as inputs)
  - Decisions, refusals, retirements and absences all replay
    struct-identically (G5, D1-D4)
  - The chain is provider-independent: identical outcomes across
    Filesystem, SQLite and PostgreSQL estates (G2)
  - The chain survives linkage into understanding semantics: Understanding
    Event, Engram Candidate, Replay and the promotion boundary retain it
    (I2, I3)
  - No hop is a credential, token, grant or authentication surface
    (F5; C-B3-1)

2. Role Catalogue
-----------------
Closed ADR-0124 vocabulary (E-ENUM-MEMBERSHIP pinned; new roles enter
only via contract amendment — see the D7 catalogue Section D guide):

  Knowledge Curator · Reviewer · Approver · Collection Owner ·
  Governance Officer · Administrator

Each role record is: declared (BP-1), addressable (IR-1), attributed
(Declared Basis carriage), replayable (AC-B3-1). Roles are not
credentials, never authenticated, and never decide meaning (BP-4,
C-B3-1..C-B3-4).

3. Role Assignment Model
-------------------------
An assignment is a governance fact (BP-2): attributed (who assigned,
who received, why, on what basis — BP-2B), replayable (BP-2A) and
auditable. It never creates authority automatically (AC-B3-2-6), never
authenticates (AC-B3-2-7) and never issues identity (AC-B3-2-8).
Duplicate active assignments refuse typed (ADR-0133 D-9 posture).
Retired assignments preserve historical context and refuse current
participation (D2).

4. Authority Binding Model
---------------------------
A binding answers exactly: which role may participate in which
operation (ADDENDUM-03 §4). It never answers visibility, authentication,
trust or ownership. Authority = governance evaluation over declared
records, never possession:

  Provider ≠ Authority · Confidence ≠ Authority ·
  Identity ≠ Authority · Role ≠ Authority · Trust ≠ Authority

Bindings are attributable (Bound By / Bound At / Binding Basis),
replayable (AC-B3-3-1) and reconstructable (AC-B3-3-9). A retired role
can no longer receive assignments, bindings or permissions (DEL-3).

5. Permission Catalogue
------------------------
Closed 14-operation catalogue (ADDENDUM-03 §6):

  Governance      Review · Approve · Promote · Reject · Retire · Escalate
  Runtime         Create Event · Create Candidate · Create Engram
                  Candidate · Replay · Re-Evaluate
  Administrative  Role Assignment · Role Revocation · Role Retirement

Permissions attach to operations and never to meaning (BP-3 hard rule).
A permission realises a referenced ACTIVE binding and never stands
alone; it is declared, attributed (Permitted By / Permitted At /
Permission Basis), replayable, auditable and operation-scoped
(AC-B3-4-1..10).

Role → Permission matrix: no default runtime matrix exists — bindings
and permissions are per-pair governance records authored by governance
acts. Universal negative: every operation requires its own binding +
permission pair. See the D7 catalogue Section C for the exercised-cell
posture.

6. Evaluation Model (consumer contract)
----------------------------------------
EvaluateParticipation(principal, operation) → ParticipationDecision:
  - resolves the principal's ACTIVE assignments (role standing)
  - requires an ACTIVE binding (role, operation)
  - requires an ACTIVE permission realising that binding
  - returns an authorised or refused decision whose Reason discloses
    principal, role, operation and the consulted record references
  - refusal is a first-class, replayable outcome with its rationale
    preserved (D3); unassigned principals are refused before any chain
    record is consulted, disclosing the absence (D4)

Consumers (WS-C/WS-D/WS-E) consult governance standing via this
surface; they never implement their own ACL, never consult
requester-supplied inputs and never gate meaning with role state.

7. WS-S consumption contract
-----------------------------
Future security mechanisms shall consume Declared Principal, Role
Assignment and Authority Binding from this estate and shall attest,
never grant authority (WS-S Scoping Declaration §4-5). No WS-B-3
contract change, replay rewrite, engram rewrite or identity rewrite is
required for WS-S operation: the boundary was verified at acceptance
(F5-F8; DM-9 ACA-3 scan PASS).

8. Coherence evidence (M-B3-6)
-------------------------------
The consolidated estate was proven coherent as a whole — not per-hop —
by the 23-test acceptance estate (Golden G1-G5, Dark D1-D5, Failure
F1-F8, Integration I1-I5) with all gates PASS. Filing receipts:
WS-B-3-M-B3-6-acceptance.md and D1-D5 companion assessments in this
directory.
