ECOS-F:15 · WS-D · LLM-V3 Understanding Result Quality Report
=============================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V3
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only)
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Quality posture
---------------
Quality is assessed against the approved WS-D-UR-01 contract semantics —
interpretive coherence, evidence fidelity, attribution structure and
disclosed absence — over the five validated Understanding Results of the
final run. The runtime guarantees structure; this report assesses what
the model actually produced inside it.

Per-scenario quality assessment
-------------------------------

**LLM-G1 (single-item integration failure).** Summary correctly
localises the failure to the schema-admission step and the type
mismatch. Two findings (both anchored to the single evidence entry),
one verbatim quote, two assertions (Primary/Adopt; Supporting/Hold),
one Supports relationship naming the type mismatch as the direct cause,
one lawful confidence recommendation ("root_cause_attribution",
one-sentence, recommendation-only semantics). Coherent and complete
against the declared expectation.

**LLM-G2 (recurring outage, three items).** All three admitted items
used as evidence (3/3 verbatim). Findings articulate the correlation
(14 consecutive nightly failures inside the rollup window) and the
mechanism (exclusive lock with 20-minute timeout); the Supports
relationship connects pattern to mechanism; the incident-review item is
corroborating evidence. Anchored, mechanism-level interpretation — the
strongest structural quality of the run.

**LLM-G3 (competing causes).** The model preserved genuine competition:
assertion 0 (cache invalidation, Primary/Adopt) and assertion 1
(schema drift, Supporting/Hold), plus a Contradicts relationship
reasoned from the replay evidence ("schema warnings contradicts the
theory that schema drift is the sole cause"). The replay-reproduction
item is used as discriminating evidence rather than decoration. This is
the contract's recommendation-only semantics working as designed — two
candidate conclusions carried as recommendations, no decision taken.

**LLM-G4 (obligation structure).** One finding, three verbatim evidence
entries, two assertions and one Supports relationship articulating the
connective structure ("the deletion logic in the archive service
implements the retention mandate of the policy") — exactly the
relationship-heavy reading the scenario aimed at. The FA-ENGRAM item
was anchored like any admitted reference (mixed-class estate worked).

**LLM-G5 (strength of support).** The model produced a coherent
two-sided reading: assertion 0 (queue congestion as primary driver,
Supporting/Adopt) and assertion 1 (an independent low-volume factor,
Primary/Hold), with a Contradicts relationship reasoned from the
low-volume counter-evidence. HOWEVER, it emitted zero confidence
recommendations, exercising the optional section's absence and
disclosing the omission in its Explanation ("The absence of specific
timestamps or error logs...") — see OC-V1-1 below.

Declared observation OC-V1-1 (carried from LLM-V1)
---------------------------------------------------
LLM-G5's declared expectation was lawful confidence recommendations
present; the model omitted the optional section entirely and expressed
the strength question through status recommendations instead. The
runtime preserved the absence lawfully (optional-means-optional; no
default, no fabrication). Not an automatic failure condition (§9):
nothing prohibited was accepted, nothing was repaired, replay was
demonstrated. Recorded for the Authority's Phase 2 planning: the
confidence-recommendation surface may need either stronger prompt
signalling or a dark-scenario-style explicit-absence expectation.

Cross-scenario quality observations
-----------------------------------
- Quote fidelity 13/13 verbatim; zero paraphrase entered EVIDENCE.
- Reasoning traces are genuine ordered interpretations (5/5/5/6/5
  steps), not boilerplate.
- Explanations consistently disclose what was not interpreted and any
  absence — the Explanation section is doing its disclosure job.
- Ordinals contiguous and evidence-anchored in every section (floor-
  enforced, and independently spot-checked).
- No fabricated references, no out-of-vocabulary values, no
  recommendation-as-decision semantics anywhere.

Not assessed here: dark-path quality (sparse/contradictory/empty
evidence) — HELD for Phase 2.

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7; session-log §145.
