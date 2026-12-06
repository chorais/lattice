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
