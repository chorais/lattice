ECOS-F:15 · WS-D · QF Addendum — Coercion & Precision Sweep
===========================================================

Addendum to:    QF-D1 Numeric Surface Inventory / QF-D6 Recommendations
                Register (AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-REVIEW-01)
Question:       Authority follow-up — are decimal/float-like values in
                LLM-type responses coerced, rounded, floor-ed or ceil-ed
                into integers anywhere, risking comparative context loss
                through rounding; and is the integer arithmetic precision
                sufficient?
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Sweep result — no coercion exists
---------------------------------

**No value in the runtime is ever rounded, floored, ceil-ed or
truncated into an integer.** Evidence, site by site:

1. **No rounding primitives exist.** `math.Floor`, `math.Ceil`,
   `math.Round`, `math.Trunc` (and the `math` import generally) appear
   **nowhere** in the non-generated runtime source.
2. **Provider-emitted ordinals cannot be truncated.** Provider ordinals
   decode via `json.Unmarshal` into typed `int` fields
   (`Finding.Ordinal`, `EvidenceOrdinals []int`,
   `SubjectEvidenceOrdinal`/`ObjectEvidenceOrdinal`, etc.). Empirically
   verified (decode probe): an integer literal decodes exactly; a
   fractional literal (`3.0`, `3.7`) **fails decoding with
   `UnmarshalTypeError`** — encoding/json refuses rather than truncates.
   A provider cannot silently floor an ordinal; a malformed one is a
   decode error, surfaced before any validation.
3. **Confidence-like values are never numeric-converted.** The wire
   contract carries no numeric measurement fields; provider confidence
   output is free-text recommendations. Declared canonical confidences
   parse into exact int64 numerators (`parseConfidenceDecimal`) — every
   non-conforming value is **refused with an ET-1 message disclosing the
   closed grammar**, never rounded to a nearest representable value.
   The parser accepts only the exact digit grammar: no sign, no
   exponent, no leading zeros, >6 fractional digits refused.
4. **No truncating integer casts.** A sweep for `int(...)` conversions
   across the generation/perspective/lens/understanding/query packages
   found only slice-copy constructs — no numeric truncation casts.
5. **The one float-based validation is non-coercing.**
   `operator/craft.go confidenceOf` uses `ParseFloat` purely as a
   range check and returns the **original string unchanged**. (An
   adjacent strictness observation is recorded below.)
6. **Derived-evaluation rendering is lossless.** `renderDerived`
   performs exact scale division (`num / 10¹²`, `num % 10¹²`) and trims
   trailing zeros only — canonical rendering, never rounding: two
   distinct derived values can never render identically.

Precision sufficiency of the integer arithmetic
-----------------------------------------------

- **Scales:** inputs exact at 10⁶ (six fractional digits); derived
  products exact at 10¹². Max intermediate value = 10⁶ × 10⁶ = 10¹².
- **int64 headroom:** max int64 ≈ 9.22 × 10¹⁸ → the arithmetic has
  ~9,200,000× headroom. Overflow would require operands with ~18
  fractional digits each — unreachable within the closed grammar by
  construction.
- **Comparative context is preserved exactly.** Ordering is a strict
  total order over exact 12-digit values; ties occur only when the true
  products are mathematically equal (e.g. 0.5×0.8 = 0.4×1.0), never
  through rounding collapse. Near-neighbours remain distinguishable:
  0.999999×w and 0.999998×w differ in the final derived digit.
- **Replay proof:** 75/75 live digest reproductions across Phases 1–3
  include confidence-bearing rows; the Confidence Explanation Matrix
  (RAT-C1-3-G4) reconstructs from exact renderings.

The two honest caveats (both already classified)
------------------------------------------------

1. **Query read-path comparator (QF-D1 row 7, R-3).**
   `compareValues` parses stored scalar strings to float64 for `> >= <
   <=` ordering. Two distinct stored decimals beyond ~17 significant
   digits can round to the same float64 and compare equal — a
   comparative-context loss class that exists only on the read path
   (execution-scoped, never persisted, never digest-bearing). Corpus
   values are 1–2 fractional digits; no observed case. Already
   recommended Consider (R-3).
2. **Operator craft validation strictness asymmetry (new observation
   QF-OB-1).** `confidenceOf` accepts via ParseFloat some spellings the
   evaluation estate later refuses (e.g. exponent notation `1e-2`,
   >6 fractional digits) — the string passes craft and is carried
   unchanged, but would be refused downstream at
   `parseConfidenceDecimal`. Not a precision loss (no value is altered)
   but a late-failure surface: the refusal surfaces at evaluation time
   rather than craft time. Classified Monitor; harmonising the craft
   validator to the closed grammar would be a separate Authority act.

Conclusion
----------

**Nothing is coerced, rounded, floored or ceil-ed into an integer, and
the integer arithmetic is exact with ~9.2-million-fold headroom at the
declared scales.** Comparative context is preserved bit-exactly on
every digest-bearing surface. The only comparative-precision caveat in
the runtime remains the execution-scoped query comparator (R-3),
unchanged from QF-D6.

Gate evidence: read-only sweep — no code changed; no verification
re-run triggered. Race battery NOT RE-RUN per the Authority's standing
directive.
