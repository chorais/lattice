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
