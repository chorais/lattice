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
