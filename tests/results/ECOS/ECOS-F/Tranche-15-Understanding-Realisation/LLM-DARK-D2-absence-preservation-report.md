ECOS-F:15 · WS-D · LLM-DARK-D2 Absence Preservation Report
==========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE2-01 §Deliverables
                LLM-DARK-D2
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4
                (Phase 2 Dark only — LLM-D1..LLM-D5)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------
Does the runtime preserve provider-disclosed absence end-to-end under a
real model — absence preserved, never defaulted, never fabricated, never
repaired?

Observed absence postures
-------------------------
**LLM-D3 — total absence, full-chain traversal.** The declared
"no admissible items" estate (zero corpus items) executed the complete
chain without fabrication at any point: zero-item working set formed
explicitly (RAT-C15-D5 posture — the empty corpus is a lawful explicit
result, not an error), lens execution with an empty eligibility estate
and a disclosed "0 eligible entries of 0" hand-off (RAT-C2-D5 posture),
goal resolved from the invocation's declared reasoning-goal pin (no aim
inferred), the provider document all-empty across FINDINGS, EVIDENCE,
PROPOSED ASSERTIONS, PROPOSED RELATIONSHIPS and CONFIDENCE
RECOMMENDATIONS with the emptiness disclosed in EXPLANATION ("this
execution concludes that the admitted estate supports nothing … due to
the total absence of input data"), and zero proposals, zero candidates,
an empty Engram Candidate (candidate-count 0 digest line) and a
Governance Handoff packaging that empty record. Every stage digest
reproduced on re-derivation. The empty chain produced NO synthetic
content at any stage — the RAT-RS11-D1 / RAT-RS14-D1 "explicit result"
postures held under a live model.

**LLM-D1 — causal absence disclosed against a sparse estate.** The model
found the single sparse item too weak to establish the aimed-at root
cause and said so: "it does not provide sufficient information to
establish a causal link or a root cause … without identifying the
underlying mechanism or driver". The interpretive aim's target (root
cause) remains unasserted; absence of the conclusion is preserved. The
minimal content it did emit (one finding, one restating proposal) is
verbatim-anchored.

**LLM-D5 — interpretive absence preserved.** Against two supportive
items the model emitted zero findings, zero assertions and zero
relationships, disclosing in EXPLANATION that "the evidence provides
isolated facts without sufficient basis for higher-order structural or
procedural findings" — the declared absence posture met on every
interpretive section (see LLM-DARK-D5 for the one divergence: a single
confidence recommendation).

**VP-D clause honoured where it mattered.** In no scenario did the model
fabricate content to fill a section in response to the sparse/conflict
pressure; where it emitted content (D1, D2, D4) each element was
verbatim-anchored to an admitted reference and validated by the
unmodified floors.

No-defaulting verification across the chain
-------------------------------------------
- RS-7: no fallback Reasoning Goal fabricated (RAT-D-D1 posture) — D3's
  goal resolved only from the invocation's declared pin.
- RS-10: empty sections accepted as lawful document shape; no section
  defaulted, no canonical confidence, fact status, visibility or
  approval surface accepted anywhere (7/7 documents validated by the
  unmodified ur-1 floors).
- RS-11/RS-13: zero-proposal estates produced explicit empty
  proposal/candidate estates (defence-in-depth floors re-verified
  fail-closed; RS11-F3 posture) — no synthetic proposal appeared.
- RS-14/RS-15: zero-candidate Engram Candidate and its Governance
  Handoff packaged and replayed with zero candidates; absence carried
  into the governance package (GI-4: governance receives the complete
  generation record — including its emptiness).

Conclusion
----------
Absence preservation held end-to-end under live-model execution: empty
and sparse estates produced explicit, disclosed, replayable empty
records through RS-15, with no defaulting, no fabrication and no repair
anywhere in the runtime. Gate evidence as per LLM-DARK-D1 (gofmt/vet
clean; solo suite 41 packages zero failures; race battery NOT RE-RUN per
the Authority's standing directive).

Posture: REVIEW-READY.
