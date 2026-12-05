ECOS-F:15 · WS-C-2 Deliverable D2
Interpretive Eligibility Set Model
==================================

Workstream:  WS-C-2 Lens Chain Execution & Initial Interpretive Synthesis
Parent act:  AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-09
Runtime stage: DG-10 RS-6 Initial Interpretive Synthesis (formation surface)
Source:      lattice/internal/lens/ies.go
Status:      COMPLETE · REVIEW-READY · UNCOMMITTED

Posture
-------
The Interpretive Eligibility Set (IES) is the first runtime condition of
the lens chain: the six-dimension aggregate attribution state of every
lens-admissible item (IA-05 §4.4), formed from the RS-4 Initial Working Set
exactly as produced by WS-C-1. The IES is a condition, never a record: it
performs no store reads beyond the lineage surfaces it consumes and no
store writes of any kind.

Admission
---------
Admission classes are the certified literals FA-ASSERTION,
FA-RELATIONSHIP, FA-RELATIONSHIP-AGGREGATE and FA-ENGRAM. Every working-set
item of an admitted class enters the IES in working-set order (the IES
never reorders — verified: RAT-C2-G5). Items of classes with no register
carrier at revision 18 are disclosed through the admission surface
(`AdmissionExplanations()`) — never refused, never fabricated.

The six attribution dimensions (closed, declared order):

  Relevance · Priority · Interpretive Weight · Narrative Importance ·
  Selection Eligibility · Visibility

with the closed posture set {Unchanged, Elevated, Diminished, Eligible,
Ineligible, Admitted, Suppressed} and declared initial postures
(ranked dims → Unchanged; Selection Eligibility → Eligible; Visibility →
Admitted).

Accretion register
------------------
Every executed posture amendment appends an `Accretion`:

  Stage · Lens · Version · FlowType · Unpacking · Dimension · Posture ·
  Source (lens | threshold | substrate) · ConstraintIndex ·
  ConflictRecordIndex · Explanation

The register is the explainability substrate: the synthesis's DecidedBy
derivation walks it (WS-C-2-D5). Accretions carry no rule index — stage-
level designation only (disclosed interpretation; RAT-C2-I4).

Formation
---------
`FormInterpretiveEligibilitySet(ws, exec, ev)` — typed ET-1, fail closed:

- Attribution coherence req↔ws: the request carries exactly the
  attribution chain the working set was formed and evaluated under
  (DP-ID-E / DP-ID-C; one request produces one attribution chain across
  RS-3 → RS-4 → evaluation → RS-5/RS-6 — a disclosed interpretation).
- Lineage: an explicit-None working set binds no executed perspective and
  no weighted evaluation; otherwise the executed perspective must be
  exactly the perspective the working set was formed from (cross-perspective
  formation refused — RAT-C2-F5), and a present evaluation must bind the
  same perspective and the same working set.
- Substrate validation (`validateSubstrate`) is structural only — non-nil,
  digest non-empty, determinism profile non-empty. Substrate authenticity
  vs the replay pin is WS-D/provider territory (disclosed; DG-07 silent).
- Substrate entries are deep-copied, never aliased (the rehydrated estate
  cannot be mutated through the formed set).

Confidence binding
------------------
Each entry carries a `ConfidenceBinding` (initially Unbound). Governance
threshold constraints bind per entry on imposition or disclosure; the
binding text is the audit surface for the governance posture (RAT-C2-G9).

Provenance
----------
Every entry carries the working-set explanation it was formed from as its
provenance — attribution survives the RS-4 → RS-6 boundary byte-exactly
(verified: RAT-C2-I3).

Digests
-------
The IES digest is a deterministic SHA-256 over identity, lineage digests,
execution state and every entry (canonical rendering, sorted dimension
keys, ordered accretion register — no map-order dependence, PC-3).

  Disclosed interpretation: the digest computed at formation is superseded
  at chain terminalisation by the digest over the executed estate — the
  terminal `IESDigest` is the audit-relevant pin (RAT-C2-I1/I4 carry it).

Determinism profile
-------------------
`ExecutionState{FlowType, DeterminismProfile}` — the fixed determinism
profile is pinned at formation and carried through execution (verified:
RAT-C2-G1).

Deliverable trace
-----------------
- AC-C2-2 (IES operational): G1, G6.
- AC-C2-5 (synthesis operational): D5 deliverable, built over this estate.
- AC-C2-6/7 (replay/audit): the IES is the replayed estate (I2).
