ECOS-F:15 · WS-C-2 Deliverable D3
Lens Conflict Model
===================

Workstream:  WS-C-2 Lens Chain Execution & Initial Interpretive Synthesis
Parent act:  AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-09
Doctrine:    ADR-0123 D5 conflict execution; DG-07 lens semantics
Source:      lattice/internal/lens/carriage.go · conflict.go
Status:      COMPLETE · REVIEW-READY · UNCOMMITTED

Lens carriage (the declared conflict surface)
---------------------------------------------
A lens declares its interpretive carriage in Configuration:

- Six adjustment dimensions over the closed posture set (WS-C-2-D2):
  Relevance, Priority, Interpretive Weight, Narrative Importance,
  Selection Eligibility, Visibility — each rule selecting by target class
  and/or identifier (every rule carries at least one selector; an implicit
  whole-set rule would be an undisclosed override).
- `Composition Mode` (REQUIRED): Additive | Override | Merge | Protected.
- `Unpacking` (REQUIRED): Opaque | Partial | Full.
- `Protected Conflict` (Governance Rules; REQUIRED iff Composition Mode is
  Protected, refused otherwise): Escalate | Abort — the declared governance
  values of a Protected lens.
- Per-rule `Resolution Mode`: Override | Merge | Preserve (field-level
  resolution declared by the rule itself).

Conflict classes (strict precedence)
------------------------------------
  Governance > Threshold > Significance

  Governance — a later party's declared posture meets a Protected lens's
    held posture; the Protected lens's declared governance value decides.
    Substrate origins never trigger Governance: governance-class detection
    is limited to the adjusting-lens-Protected case (disclosed
    interpretation — a rehydrated substrate posture is consumed, not
    governed).
  Threshold — a governance-scope confidence constraint meets a lens-held
    posture. Constraint conflicts are ALWAYS Threshold class with the
    Least-Privilege mode unconditional: governance governs finally, over
    Protected lenses (RAT-C2-G9 scenario 2).
  Significance — competing lens postures under ordinary carriage.

Resolution modes (the six ratified values, ADR-0123 D5)
-------------------------------------------------------
  Override   — the later declared posture stands.
  Merge      — the dimension's declared merged posture (Relevance merges
               to Unchanged).
  Preserve   — the standing posture stands; the divergence is disclosed
               through a dedicated accretion whose Posture is the standing
               posture (RAT-C2-D3).
  Escalate   — a Protected lens's declared governance value: the later
               posture applies and execution continues, with the
               escalation disclosed (Escalation prefix in the explanation).
  Abort      — a Protected lens's declared governance value: execution
               halts; the aborting declaration does NOT apply; a partial
               stage record is appended; remaining stages are skipped
               (no stage records); the chain stands Aborted and no
               synthesis is produced (RAT-C2-F4).
  Least Privilege — the unconditional governance-scope mode of threshold
               constraints (below-threshold floors impose Ineligible).

Inter-lens vs intra-lens resolution
-----------------------------------
- Inter-lens: the conflict class decides — Governance → the Protected
  party's declared value; Threshold → Least Privilege unconditional;
  Significance → the adjusting rule's declared mode, else the later lens's
  composition mode (Additive composes, Override overrides, Merge merges,
  Protected never conflicts outward — it holds).
- Intra-lens (two rules of one lens selecting the same entry×dimension):
  the later declared rule → the earlier declared rule → the composition
  mode mapping → later-wins.

  Disclosed interpretation: this intra-lens mode chain is an
  implementation interpretation of ADR-0123 D5 (which ratifies inter-party
  resolution); it is recorded here and in WS-C-2-D8, never silently
  assumed.

  Intra-lens conflicts are recorded even when the reduced posture equals
  the aggregate posture (no accretion is then produced — the conflict
  record alone carries the disclosure).

Conflict record
---------------
Every surfaced conflict appends a `ConflictRecord`:

  Stage · Lens · Version (empty for constraint-driven conflicts — the
  adjusting party is then the threshold constraint named in the
  Explanation) · Dimension · Current · Declared · Class · Mode · Outcome ·
  Escalated · Explanation

The Explanation is complete from persisted data alone: the parties, both
postures, the origin (originDescription over the posture-origin walk),
the class, the mode and the outcome — with the Escalate prefix and the
Abort halt suffix where applicable (verified: RAT-C2-G8, D2).

Constraints (governance scope, RT-7)
------------------------------------
`ConfidenceConstraint{Class, Identifier, Threshold}` rides the Request —
never lens carriage. Zero-selector constraints are allowed deliberately
(whole-IES governance floor). Thresholds parse at 1e6 scale; derived
evaluations compare exactly at 1e12. Application semantics (WS-C2-D4
carries the stage mechanics): a below-threshold evaluation imposes the
Ineligible governance floor with its binding text; a met threshold is
disclosed without state change and never restores eligibility suppressed
by interpretation (RAT-C2-G9).

Deliverable trace
-----------------
- AC-C2-4 (conflict handling operational): G8, D2, D3, F4, G9.
- AC-C2-11 (no governance bypass): F4, G9.
