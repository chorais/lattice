ECOS-F:15 · WS-D · QF-D4 Replay Impact Assessment
=================================================

Deliverable:    AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01 §8
                QF-D4
Authorisation:  AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------

How does the current granularity posture affect replay, and what would
any granularity change do to replay (act §3 QF-6; §7 criterion QFC-2
Replay Stability, QFC-6 Migration Complexity)?

Current posture — replay is exact, and proven so
------------------------------------------------

1. **No rounding exists anywhere in the confidence pipeline.** Inputs
   parse to exact int64 numerators at the 10⁶ scale; the derived
   evaluation is the exact product at the 10¹² scale; rendering trims
   trailing zeros only. The source states the invariant directly:
   "the product of two ≤6-fractional-digit decimals is representable in
   twelve fractional digits, so no rounding ever occurs (PC-3
   determinism; RAT-C1-3-G4 matrix reconstruction)".
2. **Digest stability across every replayed estate.** The live
   programme's replay matrix: Phase 1, Phase 2 and Phase 3 each
   reproduced **25/25 digests** (RS-10 Understanding Result + proposal
   estate + candidate estate + engram candidate + governance handoff,
   × 5 scenarios per phase) — 75/75 across the programme — with zero
   replay drift, including confidence-bearing rows and absence postures
   (`understanding-confidence` vs literal `absent`).
3. **Confidence explanations reconstruct without external state.** The
   Confidence Explanation Matrix answers "why was this item preferred?"
   from declared canonical confidence × applied weight → derived
   evaluation alone; the ranking order (descending derived evaluation,
   ties stable in working-set order) is a deterministic function of
   exact decimals — replay explains, it never re-derives differently.
4. **Absence survives replay as absence.** ACM-5 (replay preserves
   Present/Absent exactly; replay never infers confidence) is enforced
   by test (`engram_test.go` refuses fabricated/defaulted confidence).

What a granularity change would do to replay
--------------------------------------------

Any change to the closed scalar grammar — wider fractional capacity
(>6 digits), float64 representation, or probability-scale re-typing —
would:

1. **Change every confidence-bearing digest**: profile weights, canonical
   confidences, derived evaluations, thresholds, engram and handoff
   confidence lines all render into digests. Historical artifacts
   (Phase 1–3 pinned corpora) would no longer re-derive equivalently —
   a replay-fabrication-shaped hazard the programme has spent three
   phases eliminating.
2. **Break RAT reconstruction matrices** (RAT-C1-3-G4 et al.) that pin
   exact decimal renderings.
3. **Require replay-history migration**, which act §4 names an explicit
   non-goal ("Modify replay history").
4. **Introduce rounding into a pipeline whose doctrine is exactness**
   (float64): binary-representable decimals are a strict subset of
   decimal strings, so float64 carriage would be a *coarsening* dressed
   as refinement — the opposite trade to the one the act contemplates.

The one surface with zero replay impact
---------------------------------------

The query read-path comparator (inventory row 7) is execution-scoped,
consumed at use, never persisted and never digest-bearing. Changing it
affects query filter/sort outcomes on the read path only — no replay
consequence. This is why it is the sole surface classified
CANDIDATE_FOR_DECIMAL with a live (if low-priority) recommendation
(QF-D5/R-3).

Conclusion
----------

**The current granularity posture is the replay-optimal posture: exact,
digest-stable, absence-preserving, proven across 75/75 live digest
reproductions.** Any digest-bearing granularity change would break
replay equivalence and violate the act's own non-goals. Replay impact
of the recommended posture (no change to digest-bearing surfaces) is
nil; the single read-path consideration carries no replay risk.

Position
--------

Nothing committed; acceptance is the Authority's alone.
