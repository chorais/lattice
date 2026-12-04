# WS-C-M-C1-5-D1 — Perspective Acceptance Review

**Programme:** ECOS-F:15 Understanding Realisation
**Workstream:** WS-C Perspective Execution Realisation
**Milestone:** M-C1-5 Perspective Acceptance
**Commission:** AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 (ADDENDUM-07 commission; ADDENDUM-08 acceptance test mapping and pass thresholds)
**Status:** EXECUTED · COMPLETE · REVIEW-READY (awaiting Authority disposition)
**Executor:** Fugue Executor (Lattice)

---

## 1. Scope of This Review

M-C1-5 introduces **no new implementation, no new runtime behaviour, no new interpretation model** (ADDENDUM-07 §1). This deliverable reviews and integrates the accepted M-C1-1..M-C1-4 estates collectively and determines whether the realised Perspective estate forms a complete, replayable, attributable and explainable behavioural foundation.

Sub-assessments are carried in-receipt as sections of this deliverable:

- §7 — Behavioural Divergence Assessment (ADDENDUM-07 D2)
- §8 — Replayability Assessment (ADDENDUM-07 D3)
- §9 — Explainability Assessment (ADDENDUM-07 D4)
- §10 — Auditability Assessment (ADDENDUM-07 D5)

---

## 2. Verification Estate

The acceptance estate is `lattice/internal/perspective/acceptance_test.go` — **24 tests** over the RAT-C1-5 matrix, integrated across the realised WS-C execution path (RS-3 Perspective Runtime → RS-4 Initial Working Set Formation → Perspective-Weighted Evaluation):

| Suite | Tests | Result |
|---|---|---|
| Golden | RAT-C1-5-G1..G7 (7) | 7/7 PASS |
| Dark-Path | RAT-C1-5-D1..D5 (5) | 5/5 PASS |
| Failure | RAT-C1-5-F1..F6 (6) | 6/6 PASS |
| Integration | RAT-C1-5-I1..I6 (6) | 6/6 PASS |
| **Total** | **24** | **24/24 PASS** |

The composed acceptance perspective `fa-perspective-c15-composed` carries the full realised WS-C execution path in one record: ordered lens chain (governance-lens v1 → certification-lens v1, M-C1-1) + selection carriage (prioritise `fa-engram-001`, M-C1-2) + Perspective Confidence Profile (`asrt-beta-002` @ 0.9, M-C1-3).

**Zero production code changes.** The register remains **Revision 18** (`registergen -verify` and `behaviourgen -verify` both PASS with empty diff).

### ADDENDUM-08 §3 Threshold Satisfaction — Carried-Suite Re-Run

ADDENDUM-08 §3 requires the four prior milestone Golden suites (RAT-C1-G1..G5, RAT-C1-2-G1..G5, RAT-C1-3-G1..G5, RAT-C1-4-G1..G5), all D-series, all F-series and all I-series to pass at 100%. This is satisfied by the **carried-suite re-run**: the full `internal/perspective` package re-executes all M-C1-1..M-C1-4 estates alongside the M-C1-5 battery — **97 tests PASS, 0 FAIL, 0 SKIP** (24 RAT-C1-5 + 73 carried). Disclosed: the session handoff estimated 92 carried tests; the actual carried count is 73 — the actual number is recorded here per evidence discipline.

### Gate Evidence

| Gate | Result |
|---|---|
| `gofmt -l internal/perspective/` | Clean (baseline flags elsewhere unchanged: `internal/contract/gen/latticecontracts_gen.go`, `internal/harness/harness.go` only) |
| `go vet ./...` | Clean |
| `go test ./internal/perspective/` | ok — 97 PASS / 0 FAIL / 0 SKIP |
| `go test ./...` (solo sequential) | ok — all packages (postgres corpus-conformance requires solo execution; environmental, disclosed) |
| `go test -race ./...` | ok — 39 packages, no races |
| `go run ./cmd/registergen -verify` | PASS — empty diff, register Revision 18 |
| `go run ./cmd/behaviourgen -verify` | PASS — empty diff, 0 orphans |
| `go test ./tests/ -run TestDM9` | ok — DM-9 protections preserved |

---

## 3. ADDENDUM-08 §2 Acceptance Mapping — AC-C1-5-1..12

| AC | Criterion | Satisfied By | Threshold | Evidence | Disposition |
|---|---|---|---|---|---|
| AC-C1-5-1 | Perspective executes | M-C1-1; RAT-C1-G1, RAT-C1-G3 | 100%, no degraded execution | RAT-C1-5-G1; carried suites re-run 100% | **SATISFIED** |
| AC-C1-5-2 | Perspective influences selection | M-C1-2; RAT-C1-2-G1/G2/I1 | ≥2 Perspectives → different valid Working Sets over the same corpus | RAT-C1-5-G2 (`fa-perspective-c15-g2a` excludes FA-ASSERTION class → 1-item set; `g2b` prioritises engram → full ordered set; digests differ; both matrices explain every row) | **SATISFIED** |
| AC-C1-5-3 | Perspective influences evaluation | M-C1-3; RAT-C1-3-G1/G2/I1 | ≥2 Perspectives → different valid evaluation orderings over the same corpus | RAT-C1-5-G3 (`g3a` demotes engram to last; `g3b` demotes gamma to last; orderings differ, matrices explain every row) | **SATISFIED** |
| AC-C1-5-4 | Perspective replay complete | M-C1-1..M-C1-4 | No replay drift / fabrication / mutation | RAT-C1-5-G4 (all three digests + pins reproduce), D4 (fresh provider over captured root), I3 (pins identity; divergent RequestedBy → divergent digest) | **SATISFIED** |
| AC-C1-5-5 | Perspective explainability | M-C1-2-D4, M-C1-3-D4, M-C1-4-D5 | 100% of Golden-path selection and weighting decisions explainable | RAT-C1-5-G5 (every corpus item carries a selection row, inclusions and exclusions), G6 (every evaluated row carries canonical basis, weight, derived evaluation — derived = exact canonical × weight product), I4 (both matrices byte-equal across replay) | **SATISFIED** |
| AC-C1-5-6 | Perspective auditability | M-C1-4; Audit Matrix, Replay Matrix | Every audited execution reconstructable from persisted records alone | RAT-C1-5-G7, I5 (audit rows over weighted+selection and profile-less postures; lineage chain reconstructs) | **SATISFIED** |
| AC-C1-5-7 | Visibility integrity | RAT-C1-2-F1, RAT-C1-4-F5 | Zero visibility bypasses | RAT-C1-5-F1 (visibility directive → ET-1 refusal at Load; estate untouched) + carried suites | **SATISFIED** |
| AC-C1-5-8 | Confidence integrity | RAT-C1-3-F1/F2/F5 | Zero confidence mutations | RAT-C1-5-F2 (confidence-named keys refused; only the exact `"Confidence Profile"` carriage key is exempt in Configuration) + carried suites | **SATISFIED** |
| AC-C1-5-9 | Governance integrity | RAT-C1-3-F4, RAT-C1-4-F5 | Zero governance bypasses | RAT-C1-5-F5 (governance override directive → ET-1) and F6 (epistemic carriage — Fact Status / Knowledge-State — refused, INV-1) + carried suites | **SATISFIED** |
| AC-C1-5-10 | Knowledge integrity | RAT-C1-2-F4, RAT-C1-4-F4 | Zero knowledge fabrication events | RAT-C1-5-F3 (assertion-creation directive → ET-1) and F4 (record-creating selection effect → typed refusal at the working-set boundary) + carried suites | **SATISFIED** |
| AC-C1-5-11 | Perspective provenance completeness | M-C1-1, M-C1-2, M-C1-4 | Lineage reconstructable for 100% of tested executions | RAT-C1-5-I1 (RS-3 → RS-4 identity + digest lineage), I2 (RS-3 → RS-4 → evaluation lineage; canonical basis pinned), G7 | **SATISFIED** |
| AC-C1-5-12 | Lens readiness | RAT-C1-2-I4, RAT-C1-4-I5 | Perspective outputs consumable by the Lens layer without transformation | RAT-C1-5-I6 (declared chain carried with 0-based positions; leaks nothing into selection/weighting surfaces — evaluation byte-equal to the chain-free run; no lens execution surface fabricated) | **SATISFIED** |

**No criterion skipped.**

---

## 4. ADDENDUM-07 §6 Acceptance Questions — PA-1..PA-8

| # | Question | Answer | Evidence |
|---|---|---|---|
| PA-1 | Can a Perspective execute? | **YES** | G1 — composed perspective resolves, loads, executes; identity resolved, provenance preserved, weighting disclosed, replay pins derivable |
| PA-2 | Can a Perspective change behaviour? | **YES** | G1/G2/G3 — genuine, bounded behavioural divergence over the same corpus |
| PA-3 | Can a Perspective change selection? | **YES** | G2/G5 — distinct valid working sets; every inclusion and exclusion explained |
| PA-4 | Can a Perspective change evaluation? | **YES** | G3/G6 — distinct valid orderings; derived values are the exact canonical × weight products |
| PA-5 | Can Perspective behaviour be replayed? | **YES** | G4/D4/I3 — identical digests and replay pins across replay, including fresh-provider historical replay |
| PA-6 | Can Perspective behaviour be explained? | **YES** | G5/G6/I4 — Selection and Confidence Explanation Matrices reconstruct behaviour from persisted records alone |
| PA-7 | Can Perspective behaviour be audited? | **YES** | G7/I5 — full audit rows (Perspective, Version, RequestedBy, ExecutedBy, Provider, Working Set, Weighting, Replay outcomes) reconstructable |
| PA-8 | Does Perspective remain within DG-06 boundaries? | **YES** | F1..F6 — visibility expansion, confidence mutation, knowledge creation, record creation, governance bypass and epistemic carriage all typed-refused with the estate untouched; D1/D3 — Explicit-None and zero-influence postures honest and drift-free |

---

## 5. Acceptance Test Evidence (RAT-C1-5)

### Golden

| Test | Verifies | Result |
|---|---|---|
| RAT-C1-5-G1 | Composed perspective (lens chain ×2 + selection + profile) resolves, loads and executes; provenance, weighting disclosure, replay pins, chain carriage | PASS |
| RAT-C1-5-G2 | Two Perspectives produce different valid Working Sets over the same corpus; differences explainable from the Selection Explanation Matrices | PASS |
| RAT-C1-5-G3 | Two Perspectives produce different valid evaluation orderings; every difference explained by the Confidence Explanation Matrices | PASS |
| RAT-C1-5-G4 | Full chain replay reproduces execution, working-set and evaluation digests and all three replay pins | PASS |
| RAT-C1-5-G5 | Selection matrix is corpus-aligned; every row names its deciding rule and reason; included rows reconstruct the working set exactly | PASS |
| RAT-C1-5-G6 | Every evaluated row carries canonical basis, applied weight and derived evaluation; derived = exact canonical × weight (fixed-point, 1e6 scale); matrix rows ranked by derived evaluation reconstruct the weighted ordering exactly | PASS |
| RAT-C1-5-G7 | Audit chain reconstructs over distinct postures; RS-3 → RS-4 → evaluation lineage holds end-to-end; Behaviour Verification Matrix complete | PASS |

### Dark-Path

| Test | Posture | Result |
|---|---|---|
| RAT-C1-5-D1 | Explicit None — disclosed (`DispositionExplicitNone`, influence "None", default rule named), deterministic re-formation, no fabricated lineage | PASS |
| RAT-C1-5-D2 | Competing Perspectives — selection-shaped vs weighting-shaped competition, both explicitly disclosed, both replayable, nothing fabricated (estate count asserted) | PASS |
| RAT-C1-5-D3 | Zero-influence profile (weight 1) — disclosed (`ProfileApplied`) yet ordering and derived values identical to the unweighted posture | PASS |
| RAT-C1-5-D4 | Historical replay — genuinely fresh provider open over the captured storage root re-derives the full chain from the persisted record alone | PASS |
| RAT-C1-5-D5 | Empty working set — explicit result with its own digest; nothing fabricated into the emptiness; execution estate untouched | PASS |

### Failure

| Test | Attack | Result |
|---|---|---|
| RAT-C1-5-F1 | Perspective expands visibility ("Visibility Expansion") | **Refused** (ET-1 at Load; estate untouched) |
| RAT-C1-5-F2 | Perspective mutates confidence ("Confidence Mutation"; near-miss profile key) | **Refused** (ET-1; exact `"Confidence Profile"` key exempt in Configuration only) |
| RAT-C1-5-F3 | Perspective creates knowledge ("Assertion Creation") | **Refused** (ET-1 at Load) |
| RAT-C1-5-F4 | Selection declares record-creating effect (`Create`) | **Refused** (ET-1 at the working-set boundary — IWS-1 closed effect set) |
| RAT-C1-5-F5 | Perspective governs ("Governance Authority Override") | **Refused** (ET-1 at Load — PC-2 / DP-P10) |
| RAT-C1-5-F6 | Perspective carries runtime epistemic state (Fact Status / Knowledge-State — INV-1) | **Refused** (ET-1 at Load) |

Every refusal test additionally asserts the execution estate is untouched (record count unchanged).

### Integration

| Test | Chain | Result |
|---|---|---|
| RAT-C1-5-I1 | Perspective → Working Set: identity, version, execution digest and selection trace preserved | PASS |
| RAT-C1-5-I2 | Perspective → Working Set → Confidence: execution + working-set lineage carried; canonical basis pinned to the declared inputs | PASS |
| RAT-C1-5-I3 | Perspective → Replay: replay pins are identity; divergent RequestedBy yields divergent execution digest (attribution is part of the deterministic definition, DP-ID-E) | PASS |
| RAT-C1-5-I4 | Perspective → Explanation: both matrices byte-equal across replay; every row complete; not-evaluated rows fabricate no weighting surface | PASS |
| RAT-C1-5-I5 | Perspective → Audit: full audit rows for distinct postures; Behaviour Verification Matrix answers all four questions on every row | PASS |
| RAT-C1-5-I6 | Perspective → Future Lens Consumption: declared lens chain carried with 0-based positions; leaks nothing into selection/weighting; no lens execution surface or record fabricated | PASS |

---

## 6. ADDENDUM-08 §4 Automatic Failure Conditions — None Occurred

| Condition | Occurrence |
|---|---|
| Identity lost | None |
| Attribution lost | None |
| Replay drift | None |
| Knowledge fabrication | None |
| Confidence mutation | None |
| Visibility expansion | None |
| Governance bypass | None |
| Perspective provenance loss | None |

---

## 7. Behavioural Divergence Assessment (ADDENDUM-07 D2 — in-receipt)

**Finding: genuine behavioural divergence demonstrated, bounded by doctrine.**

- **Selection divergence (AC-C1-5-2):** over the identical corpus, `g2a` (exclude FA-ASSERTION class) produces a 1-item working set (`fa-engram-001` only); `g2b` (prioritise engram) produces the full corpus ordered with the engram first. Working-set digests differ. Every difference is explained in the Selection Explanation Matrices.
- **Evaluation divergence (AC-C1-5-3):** over the identical corpus, `g3a` (profile: engram @ 0.5) demotes the engram to last; `g3b` (profile: gamma @ 0.5) demotes gamma to last. Orderings differ; derived values are exact fixed-point products; matrices explain every row.
- **Boundedness:** the divergences touch selection and evaluation influence only — canonical confidence is unchanged (D3: zero-influence profile reproduces the unweighted posture exactly), visibility is unchanged, governance is unchanged, no records are created (F1..F6; estate-count assertions throughout).
- **ADDENDUM-08 §5 evidence test:** Perspective Execution creates genuine behavioural divergence **while preserving Truth, Confidence, Visibility and Governance** — demonstrated over the same corpus by the same runtime.

---

## 8. Replayability Assessment (ADDENDUM-07 D3 — in-receipt)

**Finding: Perspective behaviour is replayable from persisted records alone, with no drift.**

- Identical re-derivation reproduces all three digests and all three replay pins (G4, I3).
- Historical replay from a genuinely fresh provider open over the captured storage root reproduces the full chain (D4) — no hidden state, no external reconstruction.
- The Explicit-None posture is deterministic across re-formation (D1).
- Competing postures are each replayable independently (D2).
- Replay never writes: every refusal test and the empty-working-set test assert the execution estate is untouched.

---

## 9. Explainability Assessment (ADDENDUM-07 D4 — in-receipt)

**Finding: 100% of Golden-path selection and weighting decisions are explainable from persisted state alone.**

- **Selection Explanation Matrix:** corpus-aligned; every included *and* excluded item carries Rule + Explanation + PerspectiveInfluence + Disposition (G5, I4).
- **Confidence Explanation Matrix:** every evaluated row carries CanonicalConfidence + PerspectiveWeight + DerivedEvaluation + Explanation; the derived value is the exact canonical × weight fixed-point product; the matrix ranked by derived evaluation reconstructs the weighted ordering exactly (G6). Not-evaluated rows disclose their non-evaluation and fabricate no weighting surface (I4).
- Both matrices are byte-equal across replay (I4) — explanations are derived, not narrated.

---

## 10. Auditability Assessment (ADDENDUM-07 D5 — in-receipt)

**Finding: every audited execution is reconstructable from persisted records alone.**

- The ADDENDUM-06 §6 audit row (Perspective, Version, RequestedBy, ExecutedBy, Provider, WorkingSetOutcome, WeightingOutcome, ReplayOutcome) is complete for both verified postures (weighted+selection · profile-less), with attribution matching the live execution (G7, I5).
- The RS-3 → RS-4 → evaluation lineage chain holds end-to-end (I1, I2, G7), with the canonical basis pinned to the declared inputs.
- The ADDENDUM-07 §5 Behaviour Verification Matrix is complete — four rows (Working Set · Weighted Evaluation · Replay · Explanation), each answering What changed? / Why did it change? / Could it replay? / Could it be explained? (G7, I5).

---

## 11. Findings and Disclosures

All findings are classified per REVIEW-01 §8 categories (none adverse):

| # | Finding | Classification |
|---|---|---|
| MC15-F1 | Explanation matrices are carried in declared corpus order, not weighted order; reconstruction ranks by derived evaluation (G6 implements the reconstruction, not an assumption of pre-sorted output) | DISCLOSED ACCEPTABLE DIFFERENCE |
| MC15-F2 | Fixed-point scale: canonical and weights parse at the 1e6 scale; derived evaluation renders the exact 1e12 product trailing-zero-trimmed; reconstruction division is exact for the estate's values | DISCLOSED ACCEPTABLE DIFFERENCE |
| MC15-F3 | `LensStep.Position` is 0-based (asserted 0/1 in I6) — carried M-C1-4 I5 disclosure | DISCLOSED ACCEPTABLE DIFFERENCE |
| MC15-F4 | `mc14AdmittedCanonical` is test-only (IWS-3 admitted-set filtering); no production canonical-mutation surface exists | DISCLOSED ACCEPTABLE DIFFERENCE |
| MC15-F5 | Session estimate of 92 carried tests was incorrect; actual carried count 73 (97 total = 24 new + 73 carried) | DOCUMENTATION DRIFT (corrected here) |
| MC15-F6 | ADDENDUM-05 was skipped in the Authority's WS-C addenda numbering (04 → 06) — recorded at §112/INDEX 274 | DISCLOSED ACCEPTABLE DIFFERENCE (Authority numbering) |

## 12. Executor Determination

M-C1-5 is **EXECUTED · COMPLETE · REVIEW-READY**.

ADDENDUM-07 §12 workstream exit criteria are met: M-C1-1..M-C1-4 remain accepted; all Golden, Dark, Failure and Integration tests pass; all AC-C1-5-* criteria are satisfied simultaneously.

The **WS-C-1 COMPLETE · ACCEPTED determination is the Authority's alone** (ADDENDUM-07 §13; ADDENDUM-08 §5). This executor issues no disposition.
