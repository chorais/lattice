ECOS-F:15 · WS-D · WS-D-IV-D3 Generation Consistency Report
===========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01
                WS-D-IV-D3
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01; ordered
                by AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE3-DISPOSITION-01 §6;
                directed to proceed by
                AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-DISPOSITION-01 §7
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------
Is the generation chain internally consistent across every journey — the
same estate producing the same proposal, candidate, Engram and handoff
shape, every stage consuming exactly its declared inputs, no repair, no
defaulting, no fabricated structure — and do the QFG-1..QFG-5 gates hold on
every journey?

Generation counts across the journeys
--------------------------------------

| Journey | Working set | Evidence | Findings | Proposals | Relationships | Candidates | Confidence recommendations | Understanding confidence |
|---------|-------------|----------|----------|-----------|---------------|------------|----------------------------|--------------------------|
| INT-1  | 3 | 3 | 3 | 3 | 0 | 3 | 0 | 0.86 |
| INT-2  | 2 | 2 | 2 | 2 | 0 | 2 | 0 | ABSENT |
| INT-3  | 2 | 2 | 2 | 2 | 0 | 2 | 0 | 0.91 |
| INT-4  | 3 | 3 | 3 | 3 | 2 | 3 | 1 | 0.75 |
| INT-5  | 1 | 1 | 1 | 1 | 0 | 1 | 0 | 0.75 |
| INT-6a | 4 | 4 | 4 | 4 | 0 | 4 | 0 | ABSENT |
| INT-6b | 3 | 3 | 3 | 3 | 0 | 3 | 0 | ABSENT |
| INT-6c | 3 | 3 | 3 | 3 | 0 | 3 | 0 | ABSENT |
| INT-7a | 3 | 3 | 3 | 3 | 0 | 3 | 0 | 0.86 |
| INT-7b | 3 | 3 | 3 | 3 | 0 | 3 | 0 | 0.86 |
| INT-7c | 3 | 3 | 3 | 3 | 0 | 3 | 0 | 0.86 |

Consistency properties observed (every journey)
-----------------------------------------------
- **One quotation-only evidence entry, one finding, one proposal per
  admitted item** — the echo posture over the admitted estate in final
  selection order; the counts track the working set exactly in all ten
  journeys.
- **Zero fabricated structure** — no assertion, no governance key, no
  canonical confidence and no visibility decision appears anywhere in any
  provider document or downstream artefact; the only confidence-bearing
  surfaces remain the declared canonicals, the derived evaluations, the
  understanding confidence and (INT-4) one provider *recommendation*
  carried as a recommendation.
- **No repair, no defaulting, no silent correction** — the runtime consumed
  each provider document exactly as produced, including the Absent
  confidence posture (INT-2, INT-6a/b/c) and the recommendation-bearing
  document (INT-4).
- **Handoff completeness** — every Governance Handoff carried the complete
  generation record; RS-15 packaged, governance decided nothing (the
  runtime remained generative, never governative).
- **Every journey answered all seven commission integration questions** in
  its artifact (`integration-validation/<journey>/summary.json`,
  `integration_questions`).

QFG gate results (FIDELITY-DISPOSITION §5 — mandatory gates)
------------------------------------------------------------

| Journey | QFG-1 grammar consistency | QFG-2 digest preservation | QFG-3 recommendation isolation | QFG-4 precision | QFG-5 absence preservation |
|---------|---------------------------|---------------------------|-------------------------------|-----------------|----------------------------|
| INT-1  | PASS | PASS (incl. present-vs-absent engram digest probe) | PASS (nil recs asserted) | PASS (dedicated probe) | PASS (present carriage) |
| INT-2  | PASS | PASS | PASS | PASS | PASS (**Absent ≠ 0.0 contrast probe**) |
| INT-3  | PASS | PASS | PASS | PASS | PASS (present carriage) |
| INT-4  | PASS | PASS | PASS (**rec ≠ every canonical surface**) | PASS | PASS (present carriage) |
| INT-5  | PASS | PASS | PASS | PASS | PASS (present carriage) |
| INT-6a | PASS | PASS | PASS | PASS | PASS (Absent carriage preserved) |
| INT-6b | PASS | PASS | PASS | PASS | PASS (Absent carriage preserved) |
| INT-6c | PASS | PASS | PASS | PASS | PASS (Absent carriage preserved) |
| INT-7a | PASS | PASS | PASS | PASS | PASS (present carriage) |
| INT-7b | PASS | PASS | PASS | PASS | PASS (present carriage) |
| INT-7c | PASS | PASS | PASS | PASS | PASS (present carriage) |

50/50 journey-gate results PASS (10 journeys × 5 gates), plus the two
dedicated probes: the QFG-4 near-neighbour probe (derived 0.8999991 vs
0.8999982 — every digest distinct, both chains replay bit-identically) and
the QFG-5 present-zero contrast probe inside INT-2 (a "0.0" carriage
produces a distinct Engram digest from the Absent carriage — Absent ≠ 0.0
by the typed carriage, ACM-4).

Gate detail worth recording
---------------------------
- **QFG-1**: the understanding confidence is byte-identical through the
  Understanding Event, the Engram Candidate and the Governance Handoff on
  every present-confidence journey; canonical and derived values are
  unmutated at evaluation and remain so downstream; the INT-4 producer
  recommendation is carried verbatim from proposal to candidate.
- **QFG-2**: the weighted-evaluation digest is stable on re-derivation; the
  INT-1 probe proves understanding confidence is digest-bearing (the
  present and absent engram digests differ for the otherwise-identical
  chain shape).
- **QFG-3**: on every echo journey the provider recommendation set is nil
  and asserted nil; on INT-4 the single recommendation never equals any
  canonical or understanding confidence value and never enters a canonical
  surface.

Position
--------
The generation chain is consistent, complete and repair-free across all
commissioned journeys under the QFG gates in force. Nothing committed;
acceptance is the Authority's alone.
