ECOS-F:15 · WS-B-5 · M-B5-5 · M5-D5
Authority Determination Proposal
=============================================

Milestone: M-B5-5 F-MB25-A Determination
Mandate:   AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-ADDENDUM-04
Status:    COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:      2026-12-04

Posture
-------
This proposal makes no behavioural change and pre-empts no Authority decision.
Per the WS-B-5 commission §5: "No silent behavioural change is authorised."
Implementation follows only upon an Authority determination act.

Answers to the mandatory questions
----------------------------------
DA-25-1 · Are craft defaults still architecturally justified?
  NO LONGER SUFFICIENTLY. The original justification (pre-Understanding-chain
  craft ergonomics) has been superseded by the enforcement posture the
  defaults now sit beside: DG-08 refusals (M-B2-3), the M-B4-6 placeholder
  cutover precedent at the same craft boundary, and M-B5-4's determination
  that the Engram is an Explainable Understanding Record. Not unlawful — but
  anomalous in its company (M5-D3).

DA-25-2 · Do defaults violate PI-1?
  NO, as currently disclosed. The exemption rests on an explicit, attributable
  governance act (M-B2-5 disposition §4; reaffirmed FD-1 by the Foundation
  Validation disposition) and is test-pinned with pins labelled "F-MB25-A
  evidence". Residual tension: the exemption is per-act while its effect is
  per-artefact — every future default-crafted Engram inherits it without an
  individual governance action, and auditors cannot distinguish declared from
  defaulted references in a persisted record.

DA-25-3 · Are defaults provenance, or placeholders?
  PLACEHOLDERS. Fixed well-known identifiers substituted into lineage-shaped
  surfaces (PerspectiveContributors · SourceKnowledge), pointing at records
  that do not exist (dangling by design, pinned at engramlineage_test.go:310).
  They are not provenance: the DP-ID-E provenance set (Provider Identity ·
  Determinism Profile) is refusal-gated and cannot be defaulted by
  construction (PL-5).

DA-25-4 · Should defaults remain, be removed, be governed, or be limited?
  PROPOSED: REMOVED — refuse-and-require. Empty PerspectiveRef /
  KnowledgeRef refused typed (ET-1) at the single craft choke point; explicit
  declaration mandatory. Rationale: eliminates the PI-1 residual tension and
  the audit ambiguity at zero contract cost, zero new semantics, minimal
  migration cost that is at its lifetime minimum now (no persisted programme
  estate exists), and restores doctrine consistency with the M-B2-3 refusal
  posture and the M-B4-6 precedent. Options A (remain) and C (govern/limit)
  assessed and not recommended (M5-D4 risk table).

DA-25-5 · What migration implications exist?
  BOUNDED AND MINIMAL, and time-boxed by the growth of the persisted estate:
  no data migration (no persisted Engrams in programme records); two refusal
  branches at craft.go PL-1/PL-2; CLI `--perspective` / `--knowledge` become
  required (operator-visible, disclosed); operator test estates set explicit
  refs mechanically via existing helpers; TestMB25CraftDefaultProvenanceDisclosure
  and the RAT-B5-4D-1 dark posture re-pinned from disclosed-default to
  typed-refusal; FV-D7/FV-D8 matrix rows updated. registergen -verify expected
  empty-diff (no contract change). Replay machinery unchanged.

Acceptance criteria position
----------------------------
AC-25-1 all defaults located — SATISFIED (M5-D1: PL-1/PL-2 exhaustive;
  PL-3..PL-10 classified).
AC-25-2 all defaults classified — SATISFIED (M5-D1 §Classification summary).
AC-25-3 replay impacts understood — SATISFIED (M5-D4 §Replay: machinery
  unchanged; dark posture re-pin disclosed).
AC-25-4 migration impacts understood — SATISFIED (M5-D4 §Migration).
AC-25-5 no hidden provenance-default paths remain — SATISFIED (single choke
  point; DP-ID-E refusal-gated; Session.Update closed by UPS-9).
AC-25-6 the Authority can adopt, amend or remove without ambiguity —
  SATISFIED by this proposal (options, impacts, recommendation all evidenced).

Proposal to the Authority
-------------------------
RECOMMENDED DETERMINATION: F-MB25-A is dispositioned by REMOVING the craft
defaults — provenance and lineage references at Engram craft become
explicit-or-refused, aligned with the DG-08 enforcement posture:

  "Every execution must answer: Who did this?
   Every lineage must answer: Who declared this?"

Implementation would be executed as a follow-on milestone activity after the
Authority's determination act (typed refusals, test re-pins, CLI change,
matrix updates), then evidenced and receipted. Until that act, the defaults
remain lawful, disclosed, test-pinned carried behaviour — unchanged.

If the Authority instead determines REMAIN or GOVERN, the finding would be
closed at M-B5-6 Contract Fidelity Review with its disclosure elevated from
"carried" to "adopted as permanent disclosed posture" — also fully evidenced
by this package.
