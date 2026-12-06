ECOS-F:15 · WS-D · WS-D-IV-D5 Cross-Lens Analysis
=================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01
                WS-D-IV-D5
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01 §INT-7;
                ordered by AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE3-DISPOSITION-01
                §6; directed to proceed by
                AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-DISPOSITION-01 §7
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Commission
----------
INT-7 — Multi-Lens Comparison: same corpus, same Perspective, different
Lens Chains, different Proposals. Three journeys (INT-7a/7b/7c) over the
shared three-item estate (asrt-chain-001..003; canonicals 0.86 / 0.75 /
0.91), differing only in the declared Lens Chain carriage.

What the comparison demonstrates
--------------------------------
The declared Lens Chain is the only configuration difference between the
three perspective documents — and it is **lineage-bearing**: the lens chain
changes the resolved reasoning goal, and the resolved goal changes the
generation lineage of every downstream artefact.

| Journey | Lens chain | Goal digest | Proposal estate digest | Engram digest | Handoff digest |
|---------|------------|-------------|------------------------|---------------|----------------|
| INT-7a | empty chain (Serial empty-chain posture) | 73d09bb9… | a988854d… | 12993bf7… | 4b16df31… |
| INT-7b | lens-iv-elevate (Interpretive Weight · FA-ASSERTION · Elevated) | 6a65cc9b… | 0f9c341d… | b3132f3d… | cd452700… |
| INT-7c | lens-iv-elevate + lens-iv-diminish (Interpretive Weight · asrt-chain-003 · Diminished) | dd34514e… | c879b87e… | 16d5d922… | ed1d0ad0… |

Identical corpus digest and identical working-set item sets across all
three journeys; all three goal digests and all three proposal-estate,
Engram and handoff digests are pairwise distinct (asserted in the harness
and recorded in `integration-validation/int-7/comparison.json`). All three
journeys reproduce every digest bit-identically on re-derivation.

The interpretation finding (disclosed honestly)
-----------------------------------------------
The **proposal statements are identical text** across the three journeys:
the deterministic echo posture over an identical admitted estate echoes the
same quotations and findings. The three journeys' artefacts are nonetheless
distinct artefacts — distinct goal, strategy, provider execution, result,
estate, candidate, Engram and handoff digests — because the lens chain is
carried in the lineage and changes the resolved goal. This is disclosed
plainly rather than claimed as divergent statement text: the runtime never
rewrote provider content, and the divergence is lineage-bearing, not
textual. A provider posture with lens-sensitive statement generation would
produce textually divergent output over the same lineage mechanism; the
lineage mechanism itself is what INT-7 validates.

Lens execution conformance
--------------------------
- The empty chain executes the Serial empty-chain posture (no lens
  execution, synthesis over the evaluation directly).
- lens-iv-elevate (Interpretive Weight, FA-ASSERTION, Elevated) executes and
  synthesises without altering the admitted estate; the derived evaluation
  ordering (gamma 0.91 > alpha 0.86 > beta 0.75) is unchanged and
  digest-bearing.
- The elevate + diminish chain (diminish scoped to asrt-chain-003) composes
  two steps without conflict rejection; the working set remains the same
  three items, and the estate is never rewritten.

Why governance is involved
--------------------------
Each handoff packages the complete lens lineage — chain, versions and the
resolved goal they produced — so governance can see not only what was
proposed but under which interpretive chain it was generated, without
external reconstruction.

Position
--------
The commissioned INT-7 property holds: same corpus, same perspective
posture, different lens chains, different (lineage-distinct) proposals —
with full replay, attribution and an honest account of what differs and
what does not. Nothing committed; acceptance is the Authority's alone.
