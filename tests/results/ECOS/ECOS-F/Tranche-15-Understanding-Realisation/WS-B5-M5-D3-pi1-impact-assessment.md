ECOS-F:15 · WS-B-5 · M-B5-5 · M5-D3
PI-1 Impact Assessment (DA-25-2 · DA-25-3 · ER-25-6 Audit Impact)
=============================================

Milestone: M-B5-5 F-MB25-A Determination
Status:    COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:      2026-12-04

The invariant
-------------
PI-1 (Provenance Must Never Be Invented): the runtime may carry, persist and
replay provenance; it may never infer, generate, guess or repair provenance
without an explicit, attributable governance action.

Assessment against PL-1/PL-2
----------------------------
The certified defaults are fixed constants substituted at craft when the
operator omits PerspectiveRef / KnowledgeRef. Assessment:

1. Not inference. No value is derived from data, context or heuristics — the
   substitution is deterministic and value-independent. PI-1's "infer" and
   "guess" clauses do not apply.

2. Generation — the live question. The runtime does *generate* reference
   values into lineage-shaped surfaces (PerspectiveContributors ·
   SourceKnowledge). Whether this is "provenance generation" depends on what
   those surfaces are:

   DA-25-3 answer: the defaults are PLACEHOLDERS carried in provenance-shaped
   lineage surfaces — not provenance. They are:
   - references to records that do not exist (engramlineage_test.go:310 pins
     Store.Exists == false — dangling by design),
   - fixed well-known identifiers whose meaning is "no perspective/knowledge
     was declared here",
   - distinct in kind from the DP-ID-E provenance set (Provider Identity ·
     Determinism Profile), which is refusal-gated with no default possible
     (PL-5).

3. Governance posture — why this is not currently a violation. The defaults
   were adopted through an explicit, attributable governance act: the M-B2-5
   disposition (§4 F-MB25-A, severity MINOR, CARRIED FORWARD, "disclosed ·
   pinned · tested and therefore does not represent silent provenance
   fabrication"), reaffirmed by the Foundation Validation disposition (FD-1,
   explicitly retained, route M-B5-5). The posture is test-pinned with the
   pin itself labelled "F-MB25-A evidence", and the disclosure is documented
   in the estate. PI-1's carve-out — "without an explicit, attributable
   governance action" — is therefore satisfied for the adopted behaviour.

4. DA-25-2 answer: the defaults do NOT violate PI-1 as currently disclosed —
   but the exemption is per-act, not per-instance: every future default-crafted
   Engram inherits the exemption without an individual governance action. The
   disclosure covers the mechanism, not each artefact produced by it. This is
   the residual PI-1 tension and the reason the finding was carried rather
   than closed.

Audit impact (ER-25-6)
----------------------
- An auditor reading a persisted Engram cannot distinguish "perspective was
  declared as fa-perspective-000" from "perspective was omitted and the
  runtime substituted the default" — the rendered surface is identical
  either way. This is the audit-quality cost of the current posture.
- Consumers CAN detect the dangling reference (the target record does not
  exist), so the condition is discoverable — but only by resolution failure,
  not by a marker in the record.
- Under a refusal posture, the ambiguity disappears: every lineage reference
  in a persisted Engram would be operator/runtime-declared and resolvable, so
  the audit question "who chose this reference?" always has the answer "the
  attributed crafter" (RequestedBy/ExecutedBy are mandatory under DG-08).

DA-25-1 (architectural justification)
-------------------------------------
The defaults were justified when the Understanding chain did not yet exist and
craft ergonomics required viable lineage shapes. That justification has been
superseded by the estate the defaults now sit beside:
- DG-08 enforcement posture: anonymous execution, ambiguous ownership and
  missing attribution are refused (M-B2-3) — an omission-and-default posture
  on lineage references is anomalous in that company.
- M-B4-6 cutover precedent: the Understanding Event placeholder was retired
  with refuse-and-require semantics at the same craft boundary.
- M-B5-4: the Engram is now a Replayable · Attributable · Explainable ·
  Auditable Understanding Record — "explainable" argues against
  runtime-substituted lineage values.

The justification is assessed as no longer sufficient, though not unlawful
(see DA-25-2 above).

Verdict
-------
- DA-25-2: No violation as disclosed (governance carve-out satisfied).
- DA-25-3: Placeholders, not provenance.
- Residual tension: per-act governance covers an unbounded class of future
  artefacts; audit ambiguity between declared and defaulted references.
- Architectural justification: superseded by the surrounding enforcement
  posture (M-B2-3, M-B4-6, M-B5-4).
