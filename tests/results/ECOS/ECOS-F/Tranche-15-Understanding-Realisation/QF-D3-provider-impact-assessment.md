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
