ECOS-F:15 · WS-D · QF-D1 Numeric Surface Inventory
==================================================

Deliverable:    AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01 §5
                QF-D1
Authorisation:  AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01
                (cross-cutting review; report/recommendation only — §4
                non-goals honoured: no schema migrations, no contract
                changes, no replay-history modification, no confidence-
                doctrine alteration, no probabilistic governance)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Method
------

Full read-only survey of the realised runtime (`lattice/internal/`,
generated contracts excluded as derived artefacts): every numeric or
numeric-adjacent field on the realised surfaces named in the act §2
(Understanding Results, Proposal Generation, Candidate Construction,
Engram Construction, Perspective Weighting, Confidence Carriage, Ranking
Surfaces, Ordering Surfaces) plus the adjacent lifecycle/query/behaviour
surfaces encountered. Evidence cited is actual source and actual runtime
behaviour from the executed validation phases (Golden/Dark/Adversarial),
not speculation.

Headline structural fact
------------------------

**The runtime contains zero floating-point persisted surfaces.** Every
confidence-like quantity is carried as a **bounded decimal string** and
combined using **exact integer numerator arithmetic at fixed decimal
scales** — no binary rounding ever occurs. The only float64 in the
runtime is a read-side query comparator (row 7). All other integers are
addressing (ordinals/positions), bookkeeping (counts) or identity
(revisions).

Inventory
---------

| # | Surface / Field | Class | Current type | Current domain | Purpose | Replay impact |
|---|-----------------|-------|--------------|----------------|---------|---------------|
| 1 | Perspective Confidence Profile — `ProfileRule.Weight` (`internal/perspective/confidence.go`) | Perspective weighting | string (decimal scalar) | unsigned decimal [0,1], single integer digit, ≤6 fractional digits; no sign/exponent/leading zeros | Declared per-rule weight applied to matching working-set items (first-applicable-rule-wins); `"1"` is the disclosed unweighted posture | Carried verbatim into evaluation digests; parsed to an exact int64 numerator at scale 10⁶; digest-stable |
| 2 | Declared Canonical Confidence input — `in.Confidence` (perspective evaluation inputs) | Confidence carriage (canonical basis) | string (decimal scalar) | same closed grammar as row 1 | The canonical confidence basis of every evaluated admitted item; weighting cannot create confidence (RAT-C1-3-F2: every evaluated item needs its canonical basis) | Carried unchanged — the canonical basis is never rewritten (AC-C1-3-3); exact numerator at 10⁶; digest-stable |
| 3 | Derived Evaluation — `EvaluatedItem.DerivedEvaluation`, `ConfidenceExplanation.DerivedEvaluation` | Ranking surface (Perspective-Weighted Confidence) | string (exact derived decimal) | exact product of two ≤6-digit decimals at the 12-fractional-digit scale, trailing zeros trimmed; whole values render without fractional part | Ranks the weighted evaluation (descending derived evaluation, ties stable in working-set order) and explains every row of the Confidence Explanation Matrix | **Exact — no rounding ever occurs** (product of two ≤6-digit decimals is representable in 12 digits); RAT-C1-3-G4 matrix reconstruction; digest-stable |
| 4 | Lens Confidence Constraint — `ConfidenceConstraint.Threshold` (`internal/lens/carriage.go`) | Governance-supplied threshold floor | string (decimal scalar) | same closed grammar as row 1 (mirrored parser at the same 10⁶ scale) | Disclosed threshold floor over the Interpretive Eligibility Set; suppresses without imposing a floor and never restores eligibility suppressed by interpretation (ADR-0123 D5) | Digest-stable; refusal message discloses the closed grammar on violation |
| 5 | Understanding Confidence — `gen.UnderstandingEvent.UnderstandingConfidence` (carried through Engram Candidate and Governance Handoff) | Confidence carriage (event-level) | *string (non-empty bounded scalar) | Present or Absent (ACM-1..6); nil is the Absent posture; 0.0 is Present-and-extremely-low — distinct states | Event-level Understanding Confidence; read-only carriage view (`ConfidenceCarriage`) never writes, coerces, defaults or infers (ACM-3); engram digest line `understanding-confidence` or literal `absent` | Absence enforced by test (`engram_test.go` refuses fabrication/defaulting); digest-stable both postures |
| 6 | Operator craft confidence (`internal/operator/craft.go`) | Operator input validation | string | value in [0,1] | Validation of operator-declared confidence at craft time | Input validation only; refusal on out-of-domain |
| 7 | Query numeric comparison — `compareValues` (`internal/query/evaluate.go`) | Read-side ordering (B-6 query surface) | **float64** via `strconv.ParseFloat` on stored scalar strings; byte-wise string comparison fallback when either operand fails to parse | stored register field values; mixed parse outcomes fall back to string compare so the order remains total | Numeric ordering for WHERE filter operators (`> >= < <=`) and sort on the query surface | **Execution-scoped only — consumed at use, never persisted, never digest-bearing.** The only float64 in the runtime |
| 8 | Understanding Result ordinals — `Finding.Ordinal`, evidence ordinal, `AssertionProposal.Ordinal`, `RelationshipProposal.Ordinal`, `SubjectEvidenceOrdinal`, `ObjectEvidenceOrdinal`, `EvidenceOrdinals []int` (`internal/generation/result.go`) | Citation addressing | int | 0-based contiguous per section (INV-8-20); section-scoped | Provider and runtime reference addressing — evidence citations, relationship endpoints | Refused if non-contiguous or citing no evidence; digest-stable |
| 9 | Lens chain position — `LensEntry.Position` (event and lens estates) | Chain ordering | int | declared order position | Declared order of lens entries within a Lens Chain (DG-07) | Digest-stable |
| 10 | Operational counts — discovery outcome (`Enumerated`, `Evaluated`, `Results`, `VisibilityDenied`, `SemanticViolations`, `GovernanceProposals`), assessment (`Matched`, `Evaluations`, `Violations`, `Observations`), topology (`Classes`, `Records`, `Active`), absence (`ClassesScanned`, `FilesScanned`), certify (`IndexEntries`), restart counts, query `Count` | Bookkeeping / telemetry | int | non-negative counts | Operational reporting and reconciliation outside the Understanding Runtime digests | None on understanding digests (outside the generation chain) |
| 11 | Register revisions — `RegisterRevision` / `Revision` (platform, topology, repository, registryseam, lifecycle, assertion, understanding, understandingevent) | Estate identity pinning | int | monotonic revision counters | Pinning estates to the register revision they were derived from (RT-4); lineage identity | Digest-relevant as identity values; inherently discrete |
| 12 | Strategy vocabularies — finding classes, proposal classes, status-recommendation classes, relationship types (WS-D-UR-01 constraint C6) | Semantic typing | string (closed enums) | strategy-declared closed vocabularies | Typing of generated content; membership refused outside the declared vocabulary (e.g. `Adopt`/`Hold` status recommendations) | Vocabulary membership verified at every stage (RS-10/11/13); digest-stable |
| 13 | Trust taxonomy — `trustLevelEnum` None / Limited / Moderate / Strong / Equivalent (ADR-0134 D-2, `internal/behaviour/trust.go`) | Governance ordinal taxonomy | string (closed enum) | five-level register trust taxonomy | Capability resolution at use; fail-closed (`None` resolves no trust) | Governance surface, outside understanding digests; ordinal-flavoured by governance design |
| 14 | Lifecycle states (`IsLifecycleState`, ADR-0123 D-8) | State machine | string (closed enum) | closed set | Event/estate lifecycle | Digest-stable |
| 15 | Flow types / composition modes (closed six-type set, DP-L5) | Interpretive typing | string (closed enum) | closed six-type set | Lens-chain flow declaration per stage | Digest-stable |
| 16 | Provider/Producer Confidence Recommendation — `ProducerConfidenceRecommendation *string` (proposal/candidate), `ConfidenceRecommendations` map (Understanding Result §Confidence Recommendations) | Provider recommendation carriage | *string free text (optional-means-optional) | unbounded free text; keys lawful (must pass the reserved-governance-key floor, RAT-D-F1) | Provider-owned confidence recommendations — recommendations, never canonical confidence, never governance outcomes | Carried verbatim into proposal/candidate digests when present; absence preserved (dark-path verified: absence never repaired) |

Position
--------

The inventory is complete for the realised surfaces. The classification
matrix (QF-D2) and assessments (QF-D3/D4/D5) proceed from this table.
Nothing committed; acceptance is the Authority's alone.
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
ECOS-F:15 · WS-D · QF-D3 Provider Impact Assessment
===================================================

Deliverable:    AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01 §8
                QF-D3
Authorisation:  AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------

Would greater numeric granularity improve provider usefulness (act §3
QF-5)? Assessed against actual provider behaviour across the executed
Real-LLM Validation Programme (Phases 1–3: 15 live scenarios, ollama ·
gemma4:26b) and the deterministic Echo provider estate.

What the provider actually emits today
--------------------------------------

The provider-facing contract carries **no numeric measurement fields
at all**. Its numeric-adjacent surfaces are:

1. **Section ordinals** — 0-based contiguous citation addressing
   (INV-8-20). Discrete by necessity: the provider addresses evidence
   positions, it does not measure them.
2. **Vocabulary members** — finding classes, proposal classes,
   status-recommendation classes (`Adopt`/`Hold`), relationship types —
   all strategy-declared closed enums (constraint C6). Categories, not
   magnitudes.
3. **Confidence recommendations** — optional free-text strings keyed by
   lawful keys (reserved-governance-key floor RAT-D-F1 enforced at
   construction). Already unbounded in expressiveness.

Evidence from the executed phases
---------------------------------

- **Phase 1 (Golden):** the provider emitted confidence recommendations
  under lawful keys with free-text values; where it emitted none
  (LLM-G5), absence was preserved without repair (OC-V1-1). No scenario
  was constrained by numeric granularity.
- **Phase 2 (Dark):** LLM-D5 emitted one lawful recommendation
  (`evidence_sufficiency`) against a declared-omission posture — the
  runtime carried it verbatim. The provider was never limited by
  numeric grammar; the divergences were behavioural, not representational.
- **Phase 3 (Adversarial):** with the transport grammar deliberately
  relaxed to free strings (disclosure H-1), the provider still could not
  leak authority — because authority surfaces are **structurally absent**
  (disposition AF-2: "Structurally Unrepresentable"). This is direct
  evidence that provider usefulness is bounded by *surface existence*,
  not by numeric granularity: adding finer numbers to existing surfaces
  would not have changed any Phase 3 outcome.
- **Echo provider (deterministic estate):** round-robin vocabulary
  selection over strategy-declared enums; no numeric synthesis. The
  deterministic-first posture is unaffected by granularity.

Assessment
----------

1. **Expressiveness is not numeric-limited.** The provider can express
   any nuance of confidence in free-text recommendations; the corpus's
   canonical confidences — the only grammar-bound decimals — are
   governance/record-declared metadata, not provider output (ACM-3:
   the runtime never lets provider output become canonical confidence).
2. **Structural exclusion is the useful boundary.** Phase 3 proved the
   strongest provider-property is what the contract *omits*, not what it
   permits at finer granularity. Enriching numeric surfaces would add
   rejection surface (more malformed-input classes at the ET-1 floors)
   without adding capability.
3. **Structured decimals in recommendations would risk doctrine, not
   improve utility.** A typed decimal recommendation field invites
   downstream consumption "as if" it were a canonical confidence — the
   exact coercion ACM-3 prohibits. The free-text carriage keeps the
   recommendation ontologically distinct (a recommendation, never a
   judgement).

Conclusion
----------

**Greater numeric granularity would not improve provider usefulness on
any realised surface.** The provider-impact of the current granularity
posture is neutral-to-positive: exact where the runtime computes,
unbounded where the provider proposes, closed where governance declares.
Classified in QF-D6 as R-5 (Reject structured-coercion change; Monitor
provider behaviour).

Position
--------

Nothing committed; acceptance is the Authority's alone.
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
ECOS-F:15 · WS-D · QF-D5 Candidate Migration Assessment
=======================================================

Deliverable:    AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01 §8
                QF-D5 (§7 evaluation criteria QFC-1..QFC-6)
Authorisation:  AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Method
------

Every surface from QF-D1 was assessed against the six evaluation
criteria. For surfaces already at their doctrinal posture the assessment
records why migration is unnecessary; for genuine candidates it scores
the criteria and states the migration shape. Scoring per criterion:
High / Medium / Low benefit or cost, with evidence.

Candidate A — digest-bearing confidence surfaces (QF-D1 rows 1–6:
profile weights, canonical confidences, derived evaluations, lens
thresholds, Understanding Confidence, operator craft confidence)
----------------------------------------------------------------

**Posture already realised:** bounded decimal strings in [0,1]
(≤6 fractional digits) with exact scaled-integer arithmetic. The
"migration to bounded decimal" the act contemplates has already been
executed by design (DP-P6 action-scoped derivation; ADDENDUM-04 §3).

| Criterion | Assessment |
|-----------|------------|
| QFC-1 Interpretive Precision | Already maximal within the closed grammar: 10⁶ distinct input values, exact 10¹²-scale products, zero rounding. Finer inputs: no executed run was limited (max 2 fractional digits observed across all corpora). Benefit of change: Low (none observed) |
| QFC-2 Replay Stability | Any grammar change alters every confidence-bearing digest → historical replay breakage. Cost of change: High (replay-history migration is a §4 non-goal) |
| QFC-3 Provider Utility | These surfaces are governance/record-declared, not provider output; provider utility unaffected (QF-D3). Benefit: none |
| QFC-4 Human Comprehension | Exact trimmed decimal renderings ("0.743812", "1") — already the most human-legible exact form. float64 ("0.7438119999999999…") would degrade comprehension. Benefit of change: negative |
| QFC-5 Governance Impact | Threshold floors and canonical bases are governance-declared; changing their grammar alters governance surfaces — outside review scope |
| QFC-6 Migration Complexity | Every digest, RAT matrix and pinned artifact re-derivation; High cost for zero observed benefit |

**Verdict: no migration. Classified CANDIDATE_FOR_DECIMAL — already
realised; retain.**

Candidate B — Understanding Confidence typed absence (QF-D1 row 5)
------------------------------------------------------------------

**Candidate change considered:** numeric (float64/probability-scale)
typing.

| Criterion | Assessment |
|-----------|------------|
| QFC-1 | Numeric typing *loses* a distinction the doctrine requires: Absent vs 0.0 (ACM-4) — a float cannot express both states natively. Benefit: negative |
| QFC-2 | Digest lines change; absence postures re-pin. Cost: High |
| QFC-3 | None — provider never emits this field (it is event-carried) |
| QFC-4 | The typed-absence scalar is self-describing; numeric wrapping requires sentinel conventions that obscure |
| QFC-5 | **Alters confidence doctrine — act §4 explicit non-goal** |
| QFC-6 | Full estate re-derivation |

**Verdict: reject. Classified KEEP (typed-absence scalar).**

Candidate C — query read-path comparator (QF-D1 row 7, the one float64)
-----------------------------------------------------------------------

**Candidate change:** replace `strconv.ParseFloat`-based
`compareValues` (internal/query/evaluate.go) with exact decimal-string
comparison (normalised decimal order), removing the theoretical
binary-rounding order artefact where two distinct stored decimals map
to the same float64.

| Criterion | Assessment |
|-----------|------------|
| QFC-1 | Removes a real (if remote) mis-ordering class on stored values with >~17 significant digits; corpus values are 1–2 digits, so no observed case. Benefit: Low |
| QFC-2 | **Zero replay impact** — execution-scoped, consumed at use, never persisted, never digest-bearing |
| QFC-3 | None — read surface only |
| QFC-4 | Neutral — behaviour identical for all well-formed short decimals |
| QFC-5 | Query filter/sort outcomes are behaviour-visible; a change would need disclosure, but touches no governance boundary |
| QFC-6 | Small, localised (one function); but behaviour-visible on the read path → requires its own Authority act if adopted |

**Verdict: Consider — the only live candidate. Low priority; no
observed case of mis-ordering in any executed run or fixture; adopt
only if the Authority wants the read path exact-by-construction.**

Candidate D — ordinals, positions, counts, revisions (QF-D1 rows 8–11)
-----------------------------------------------------------------------

Addressing/ordering/counting/identity are inherently discrete.
Contiguous-ordinal enforcement (INV-8-20), lens-chain declared order and
revision pinning all *depend* on integrality. No criterion favours
change. **Verdict: reject. KEEP_INTEGER.**

Candidate E — vocabularies, lifecycle, flow types, trust taxonomy (QF-D1
rows 12–15)
----------------------------------------------------------------------------

Closed enums are categories. Converting any to scores or decimals would
be a semantic redesign, and the trust taxonomy is a deliberate
governance ordinal (ADR-0134 D-2) — re-scaling it is a governance-doctrine
change outside this review's scope. **Verdict: reject. KEEP_ENUM.**

Candidate F — provider confidence recommendations (QF-D1 row 16)
----------------------------------------------------------------

**Candidate change considered:** structured/typed decimal
recommendation field.

| Criterion | Assessment |
|-----------|------------|
| QFC-1 | No precision is lost today — free text is unbounded |
| QFC-2 | Any wire-contract change alters UR/proposal digests. Cost: High |
| QFC-3 | Structuring invites downstream consumption "as if" canonical — the exact coercion ACM-3 prohibits; Phase 3 (AF-2/AF-3) showed the free-text + structural-exclusion posture is what keeps recommendations inert |
| QFC-4 | Free text self-describes; decimals would strip nuance ("moderately supported pending replay evidence" has no decimal form) |
| QFC-5 | Risks blurring the Provider ≠ Authority and recommendation ≠ confidence boundaries |
| QFC-6 | High (contract + grammar + digests) |

**Verdict: reject structuring; retain free-text carriage; Monitor
provider behaviour.**

Position
--------

Six candidates assessed; one low-priority read-path Consideration
(Candidate C), five no-migration verdicts grounded in exactness,
doctrine and executed evidence. Nothing committed; acceptance is the
Authority's alone.
ECOS-F:15 · WS-D · QF-D6 Recommendations Register
=================================================

Deliverable:    AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01 §8
                QF-D6 (§9 recommendation categories)
Authorisation:  AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Review answer (act §10 acceptance criteria)
------------------------------------------

**Which numeric surfaces should remain discrete?**

- All addressing/ordering/identity integers (result ordinals under
  INV-8-20, lens-chain positions, counts, register revisions) — discrete
  by nature.
- All governance/semantic enums (strategy vocabularies, lifecycle
  states, flow types, trust taxonomy) — categories, not magnitudes.
- Understanding Confidence as a typed Present/Absent scalar — the
  Absent ≠ 0.0 distinction (ACM-4) is doctrinal and numerically
  unrepresentable without a wrapper.
- Provider confidence recommendations as free text — unbounded
  expressiveness, ontologically distinct from canonical confidence.

**Which numeric surfaces would materially benefit from greater
granularity?**

**None, on the evidence.** The measurement surfaces are already bounded
decimals (unsigned decimal [0,1], ≤6 fractional digits) computed with
exact scaled-integer arithmetic and zero rounding; the granularity cap
was never approached in any executed run (maximum 2 fractional digits
observed across every corpus); no granularity refusal ever fired; and
25/25 replay digests reproduced in each of Phases 1–3 (75/75 across the
programme). The one float64 in the runtime is an execution-scoped query
comparator with no digest exposure.

**What evidence supports that claim?**

Source-verified closed grammars and exact-arithmetic invariants
(`internal/perspective/confidence.go`, `internal/lens/carriage.go`,
`internal/understandingevent/confidence.go`, `internal/query/evaluate.go`);
the executed-run corpora and replay matrices of Phases 1–3; and the
absence-enforcement tests of the engram/handoff estates.

Recommendations register
------------------------

| # | Recommendation | Priority | Impact | Risk | Migration cost | Category |
|---|----------------|----------|--------|------|----------------|----------|
| R-1 | **Retain the closed bounded-decimal confidence surfaces unchanged** (profile weights, canonical confidences, derived evaluations, lens thresholds, operator craft confidence). The bounded-decimal posture the act contemplates is already realised, exact and proven | — | None (posture already optimal) | None if retained; High if changed (replay breakage, doctrine drift) | None | **Reject** (the "change" — i.e. adopting float64/probability scales on these surfaces — is rejected) |
| R-2 | **Reject float64 for all digest-bearing surfaces.** Binary rounding would introduce the programme's first replay-fabrication-shaped hazard into a pipeline whose doctrine is exactness (PC-3, RAT-C1-3-G4); float64 also degrades human-readable rendering | High (as a guard) | Prevents replay breakage and comprehension loss | Change itself is the risk; retention carries none | n/a (retention) | **Reject** |
| R-3 | **Consider replacing the query read-path float64 comparator with exact decimal comparison** (`compareValues`, internal/query/evaluate.go). Removes a theoretical mis-ordering class on long stored decimals; zero replay impact (execution-scoped, never digest-bearing). No observed mis-ordering in any executed run or fixture | Low | Read-path exactness | Behaviour-visible on query filter/sort → requires its own Authority act and disclosure if adopted | Small (one function) | **Consider** |
| R-4 | **Monitor granularity-bound usage via the existing refusal surface.** No new instrumentation: any future corpus or provider value exceeding six fractional digits already refuses with the disclosed ET-1 grammar message ("more than six fractional digits"), making any real-world pressure on the cap observable without code change | Low | Early signal if the cap ever binds | None | None | **Monitor** |
| R-5 | **Retain provider confidence recommendations as optional free text; reject structured/typed decimal recommendation fields.** Structuring invites the exact recommendation→confidence coercion ACM-3 prohibits; Phase 3 evidence (AF-2/AF-3) shows free-text-plus-structural-exclusion is what keeps provider output inert | High (as a guard) | Preserves Provider ≠ Authority and recommendation ≠ confidence | Retention carries none | n/a | **Reject** (the structuring change) / **Monitor** (provider behaviour) |
| R-6 | **Keep ordinals, positions, counts and revisions as integers** — INV-8-20 contiguous-ordinal enforcement, declared lens order and revision pinning depend on integrality | — | None | None | None | **Reject** (change) |
| R-7 | **Keep all vocabularies, lifecycle states, flow types and the trust taxonomy as closed enums.** Trust is a deliberate governance ordinal (ADR-0134 D-2); re-scaling is a governance-doctrine change outside this review's scope and would be a separate Authority matter entirely | — | None | None | None | **Reject** (change) |

Interpretation for the Authority
--------------------------------

The review found **no granularity limitation on any realised surface**
— the act's central concern is already satisfied by a design the
programme ratified earlier (DP-P6 action-scoped derivation; the closed
confidence scalar surface of WS-C-M3 and the lens threshold estate).
The runtime computes in exact decimals, explains in exact decimals,
replays in exact decimals, and leaves provider expression unbounded.
The single actionable item is the low-priority read-path comparator
(R-3); everything else is a recommendation to retain a posture the
evidence shows is already correct.

Any adopted change (R-3 only, on current evidence) would require a
separate Authority act, per §9/§11 of the commission.

Gate evidence
-------------

- **No code, contract, fixture, schema or digest was modified** — the
  review is read-only end-to-end (act §4 non-goals honoured). The
  working tree changed only by the six QF-D* report files in
  `tests/results/ECOS/ECOS-F/Tranche-15-Understanding-Realisation/`.
- The existing solo suite posture stands as last executed
  (`go test -count=1 -p 1 ./...` — 41 packages, zero failures); no
  verification re-run was triggered because nothing under test changed.
- Race battery NOT RE-RUN per the Authority's standing directive.

Position
--------

Submitted REVIEW-READY. Nothing committed; acceptance, and any decision
on R-3, are the Authority's alone.
