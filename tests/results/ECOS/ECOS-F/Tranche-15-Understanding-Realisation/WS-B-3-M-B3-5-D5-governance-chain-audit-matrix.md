WS-B-3 · M-B3-5 · D5
Governance Chain Audit Matrix
=============================

Milestone deliverable: WS-B-3-M5-D5 (AUTHORITY-ECOS-F-15-WS-B-3-
COMMISSION-ADDENDUM-05 §4); executes ADDENDUM-05 §5 Governance Trace
Matrix.
Acceptance criteria: AC-B3-5-6 (governance chain auditable), AC-B3-5-7
(no lineage gaps)
Evidence: TestMB35GovernanceLineageReconstruction (RAT-B3-5-8); replay
determinism TestMB35GovernanceChainReplay (RAT-B3-5-6) and
TestMB35ParticipationDecisionReplay (RAT-B3-5-5); provider invariance
TestMB35CrossProviderReplayEquivalence (RAT-B3-5-7).

Method
------
A complete Option-C chain is built in a live session (suffix "trace",
Reviewer-class role "Collection Owner", assignee principal-owner,
operation Review):

  role-mb34-trace → ra-mb34-trace → ab-mb34-trace → op-mb35-trace →
  participation decision (AUTHORISED)

The chain is then reconstructed from persisted documents alone — no
in-memory state, no external reconstruction. Each hop below states what
the persisted record discloses for the five mandated matrix dimensions
(ADDENDUM-05 §5): Identity, Attribution, Timestamp, Lineage, Source
Determination. "Verified" marks what
TestMB35GovernanceLineageReconstruction asserts mechanically.

Governance Trace Matrix
-----------------------
Hop 5 — Participation Decision
  Identity              The evaluated principal (principal-owner) and
                        operation (Review); the decision record discloses
                        the consulted lineage (verified: PermissionRef =
                        op-mb35-trace, BindingRef = ab-mb34-trace,
                        AssignmentRef = ra-mb34-trace)
  Attribution           The evaluated principal; outcome AUTHORISED
  Timestamp             Evaluation-time consult (runtime evaluation, not
                        a persisted record — every element of the
                        decision is reconstructable from the persisted
                        hops below)
  Lineage               Consulted-record references for hops 4, 3 and 2
                        (verified struct-equal against the persisted
                        chain)
  Source determination  Consultative governance evaluation
                        (ADDENDUM-04 §5: assignment + binding +
                        permission = participation); reconstructed by
                        TestMB35ParticipationDecisionReplay

Hop 4 — Operation Permission (FB-GOVERNANCE-OPERATION-PERMISSION,
        op-mb35-trace)
  Identity              op-mb35-trace (verified via decode)
  Attribution           Permitted By: principal-officer (verified present
                        in the persisted document)
  Timestamp             Permitted At: the deterministic canonical
                        instant (verified present in the persisted
                        document)
  Lineage               Authority Binding reference (ab-mb34-trace),
                        declared Role ("Collection Owner") and Operation
                        ("Review") — all verified equal to the
                        referenced binding and role
  Source determination  Governance constraint under
                        AUTHORITY-...-ADDENDUM-04 §4 (permissions attach
                        to operations, never to meaning)

Hop 3 — Authority Binding (FB-GOVERNANCE-AUTHORITY-BINDING,
        ab-mb34-trace)
  Identity              ab-mb34-trace (verified via decode)
  Attribution           Bound By: principal-officer (carriage)
  Timestamp             Bound At: deterministic canonical instant
                        (carriage)
  Lineage               Declared Role reference role-mb34-trace
                        (verified present) and Operation "Review"
                        (verified equal to the permission's operation)
  Source determination  Governance constraint under
                        AUTHORITY-...-ADDENDUM-03 §3 (authority =
                        governance constraint, never credential
                        possession)

Hop 2 — Role Assignment (FB-GOVERNANCE-ROLE-ASSIGNMENT, ra-mb34-trace)
  Identity              ra-mb34-trace (verified via decode)
  Attribution           Assigned By: principal-officer (verified
                        present); Assignee: principal-owner (verified)
  Timestamp             Assigned At: deterministic canonical instant
                        (carriage)
  Lineage               Declared Role reference role-mb34-trace
                        (verified present); assignment basis carriage
  Source determination  Governance fact under ADDENDUM-02 (BP-2, BP-2A,
                        BP-2B: who assigned, who received, why, on what
                        basis)

Hop 1 — Declared Role (FB-GOVERNANCE-ROLE, role-mb34-trace)
  Identity              role-mb34-trace (root of the chain)
  Attribution           Declaration basis carriage (verified: Declared
                        Basis present in the persisted document)
  Timestamp             Declared At: deterministic canonical instant
                        (carriage)
  Lineage               Root — the closed ADR-0124 governance vocabulary
                        ("Collection Owner" verified present)
  Source determination  Declared governance vocabulary under
                        AUTHORITY-...-M-B3-1-DISPOSITION-01 (BP-1: roles
                        are declared, not issued, not credential-bearing)

Chain-level audit invariants
----------------------------
  Determinism      The reconstructed participation decision is
                   struct-equal to the original evaluation
                   (RAT-B3-5-5/-6); replay from a fresh session over the
                   same estate produces identical decisions.
  Provider
  invariance       The decision is identical when the estate is carried
                   across store providers (filesystem → sqlite import;
                   RAT-B3-5-7); provider identity never enters the
                   carriage and is refused at authority-bearing surfaces.
  Refusal
  auditability     Refused decisions (no permission; severed binding;
                   retired role/assignment) replay identically from
                   persisted records alone (RAT-B3-5D-2/-3/-4) — refusals
                   are auditable governance outcomes.
  Fail-closed      Corruption (two retirement records binding one
                   identity) is detected at two tiers — session
                   construction and the read path — refusing typed
                   F11-DEL-CONFLICT, never resolving arbitrarily
                   (RAT-B3-5F-1).
  Immutability     No in-place mutation path exists for any governance
                   record: updates without a Supersedes declaration are
                   refused typed with the UPS-9 disclosure
                   (RAT-B3-5F-2/-3/-4).

Audit conclusion
----------------
Every hop of the governance chain discloses identity, attribution,
timestamp and lineage from persisted records alone, with the governing
source determination recorded in the record's basis carriage and the
commissioning acts. The chain is fully auditable without external state
(AC-B3-5-6) and contains no lineage gaps (AC-B3-5-7).
