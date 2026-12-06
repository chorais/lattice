ECOS-F:15 · WS-D · QF-D2 Granularity Assessment
===============================================

Deliverable:    AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01 §8
                QF-D2 (against §3 Core Questions QF-1..QF-6 and §6
                Classification Matrix)
Authorisation:  AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

QF-1 — Where are integers currently used?
------------------------------------------

Integers are used exclusively for **addressing, ordering, counting and
identity** — never for measurement:

- **Addressing ordinals** (inventory rows 8–9): Understanding Result
  section ordinals (0-based contiguous, INV-8-20), evidence citations,
  relationship endpoints, lens-chain positions. Discrete by nature: an
  ordinal addresses a position in a sequence.
- **Bookkeeping counts** (row 10): discovery/assessment/topology/absence/
  restart/query counters — operational reconciliation outside the
  understanding digests.
- **Estate identity** (row 11): register revisions pinning estates to the
  truth they were derived from (RT-4).
- **Exact-arithmetic numerators** (rows 1–4): int64 numerators at fixed
  decimal scales (10⁶ input, 10¹² derived) — these are the *internal
  representation* of bounded decimals, not exposed integers.

QF-2 — Where are ordinal scales currently used?
-----------------------------------------------

Two distinct kinds:

- **Semantic enums, not ordinal scales** (rows 12, 14, 15): finding/
  proposal/relationship classes, status-recommendation classes,
  lifecycle states, flow types — closed vocabularies whose members are
  categories, not positions on a magnitude.
- **One genuinely ordinal-flavoured taxonomy** (row 13): the register
  trust taxonomy (None / Limited / Moderate / Strong / Equivalent,
  ADR-0134 D-2) — a governance capability taxonomy by deliberate design,
  fail-closed at `None`. It is a governance surface, not an
  understanding measurement.

QF-3 — Do those representations lose meaning?
---------------------------------------------

**No observed loss on any realised surface.** The evidence:

1. **Confidence granularity is already decimal, and exact.** The closed
   scalar grammar (unsigned decimal [0,1], single integer digit, ≤6
   fractional digits) is *not* an integer scale: it distinguishes
   1,000,000 distinct values on [0,1]. Products are computed at the
   exact 12-fractional-digit scale with **no rounding ever** — the
   rendering is lossless by construction (`renderDerived`:
   "the product of two ≤6-fractional-digit decimals is representable in
   twelve fractional digits, so no rounding ever occurs").
2. **The granularity bound was never approached in any executed run.**
   Declared canonical confidences across the golden/dark/adversarial
   corpora used at most two fractional digits (0.5, 0.75, 0.86, 0.91,
   0.98, 1). No ET-1 granularity refusal ("more than six fractional
   digits") ever fired across 15 live scenarios and the full RAT estate.
3. **Absence is a typed state, not a number.** The ACM doctrine
   (Absent ≠ 0.0, ACM-4) is carried by a nilable string — a numeric
   representation would *destroy* this distinction without a wrapper.
4. **Provider expressiveness is already unbounded.** The provider-facing
   recommendation surfaces (row 16) are free text — the provider can
   already express any granularity or nuance; Phases 1–3 showed providers
   emitting lawful recommendations (`failure_localization`,
   `evidence_sufficiency`) without any numeric constraint.

The only surfaces where "meaning could be lost" are (a) the 6-digit cap
itself — never hit; and (b) the query read-path float64 comparison
(row 7) — where float64 rounding of stored decimal strings could in
principle order two distinct long decimals equal (below ~17 significant
digits this cannot occur for well-formed corpus values; the surface is
execution-scoped and digest-free).

QF-4 — Would a bounded decimal scale produce better understanding outcomes?
---------------------------------------------------------------------------

**The understanding surfaces already are bounded decimals.** The
question therefore reduces to whether *finer* than six fractional digits
would improve outcomes. No evidence supports it: no executed scenario,
RAT test or dark-path posture was limited by the cap; the derived scale
is already exact at twelve digits; and ranking is a strict total order
(descending derived evaluation, stable ties) that six input digits
resolve without collisions in every executed corpus. Finer granularity
would change every confidence-bearing digest (replay-history breakage —
a §4 non-goal) for zero observed benefit.

QF-5 — Would greater granularity improve provider usefulness?
--------------------------------------------------------------

**No — the provider-facing numeric surfaces are already free text.** The
wire contract's confidence-recommendation values are optional strings
with unbounded expressiveness; the only grammar-bound numeric surface
(`status_recommendation`, classes, types) was deliberately *relaxed*
during Phase 3 (disclosure H-1) and the boundary still held — evidence
that the transport grammar is not the useful expressiveness boundary.
The declared canonical confidence grammar binds **governance-declared
corpus metadata**, not provider output. A provider that wished to
express a 9-digit confidence can already do so in its recommendation
prose; what it cannot do — by ratified doctrine — is convert a
recommendation into canonical confidence (ACM-3; Provider ≠ Authority).

QF-6 — Would greater granularity improve replay explainability?
----------------------------------------------------------------

**No — explainability is already exact.** The Confidence Explanation
Matrix reconstructs why an item was preferred (RAT-C1-3-G4) from exact
decimal renderings; the engram/handoff digests carry the confidence
lineage verbatim ("understanding-confidence" or literal "absent"); 25/25
replay digests reproduced in every live phase, and the RAT replay
reconstructions succeeded, at the current granularity. Greater
granularity would make explanation strings longer, not more
explainable.

Classification matrix (per §6, inventory row ↔ classification)
--------------------------------------------------------------

| Row | Surface | Classification | Justification |
|-----|---------|----------------|---------------|
| 1–4 | Profile weights, canonical confidences, derived evaluations, lens thresholds | **CANDIDATE_FOR_DECIMAL — already realised; retain unchanged** | These surfaces *are* bounded decimals with exact scaled-integer arithmetic; the "migration" is already complete by design (DP-P6). float64 would introduce binary rounding and break PC-3/RAT-C1-3-G4 exactness |
| 5 | Understanding Confidence (event/engram/handoff) | **KEEP (typed-absence scalar)** | ACM-1..6 typed absence (nil vs "0.0") is doctrinal; no numeric type preserves Present/Absent + extreme-low distinction without a wrapper. float64/probability-scale would alter confidence doctrine — a §4 non-goal |
| 6 | Operator craft confidence | **CANDIDATE_FOR_DECIMAL — already realised** | Same closed grammar as rows 1–4 |
| 7 | Query `compareValues` | **CANDIDATE_FOR_DECIMAL** | The one genuine float64; exact decimal comparison would remove a theoretical order artefact — see QF-D5/R-3 |
| 8–9 | Result ordinals, lens positions | **KEEP_INTEGER** | Addressing is inherently discrete; INV-8-20 contiguous-ordinal enforcement depends on integrality |
| 10–11 | Counts, register revisions | **KEEP_INTEGER** | Bookkeeping and monotonic identity; no magnitude semantics |
| 12, 14, 15 | Strategy vocabularies, lifecycle states, flow types | **KEEP_ENUM** | Categories, not magnitudes; converting to scores would be a semantic redesign, not a granularity change |
| 13 | Trust taxonomy | **KEEP_ENUM** | Deliberate governance ordinal (ADR-0134 D-2); re-scaling would alter governance doctrine — outside review scope |
| 16 | Provider/producer confidence recommendations | **KEEP (free-text recommendation carriage)** | Unbounded expressiveness already; structuring/typing risks coercing a recommendation toward confidence — ACM-3 territory |

Position
--------

Every core question is answered from source and executed-run evidence:
the runtime already realises the bounded-decimal posture the act
contemplates, exactness is proven by construction and by 25/25 live
replay, and the single float64 is an execution-scoped read comparator.
Nothing committed; acceptance is the Authority's alone.
