ECOS-F:15 · WS-C-2 Deliverable D5
Interpretive Synthesis Model
============================

Workstream:  WS-C-2 Lens Chain Execution & Initial Interpretive Synthesis
Parent act:  AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01 ADDENDUM-09
Runtime stage: DG-10 RS-6 Initial Interpretive Synthesis (synthesis surface)
Source:      lattice/internal/lens/synthesis.go
Status:      COMPLETE · REVIEW-READY · UNCOMMITTED

Posture
-------
The Synthesis is the RS-6 interpretive surface WS-D Understanding Generation
consumes: the interpretation of the executed estate, derived entirely from
the execution and the (optional) weighted evaluation — no hidden state, no
external reconstruction (MC14-F1 posture). It is a condition, never a
record (DG-10).

Admission (fail closed, ET-1)
-----------------------------
- `le == nil` → refused: nothing has been executed to synthesise.
- Non-Completed status → refused: an aborted chain completes without a
  synthesis — the event completes without an Engram; the executed chain
  stands Aborted and nothing is fabricated over it (RAT-C2-F4).
- Lineage binding: a carried weighted evaluation must bind the executed
  chain's lineage EXACTLY (evaluation digest, perspective id@version,
  perspective execution digest, working-set digest — RAT-C2-F5 forged
  lineage refused at execution/formation; the synthesis re-pins the same
  posture). The evaluation is nil only when the chain rode no evaluation
  (`EvaluationDigest == ""`) — the unweighted posture is a legitimate
  disclosed posture (explicit-None execution, RAT-C2-D4).

Structure
---------
  Lineage        — PerspectiveID/Version, PerspectiveExecutionDigest,
                   WorkingSetDigest, EvaluationDigest, IESDigest,
                   ExecutionDigest, FlowType, Status.
  Attribution    — RequestedBy, ExecutedBy, Provider, KnowledgeState,
                   ReasoningGoal.
  Rows           — one SynthesisRow per eligibility entry, in IES order
                   (never reordered): final postures over the six
                   dimensions, ConfidenceBinding, Provenance, and the
                   read-only CanonicalConfidence / PerspectiveWeight /
                   DerivedEvaluation paired from the evaluation by
                   reference (unpaired entries carry the empty disclosed
                   posture — never a fabricated value).
  Conflicts      — the ordered conflict register, carried read-only.
  Summary        — ConflictSummary{Total, Escalations, ByClass sorted}.
  ConfidenceInterpretation — the disclosed confidence posture, joined
                   read-only from the evaluation: canonical confidence is
                   consumed, never mutated, never promoted (AC-C2-10).
  HandOff        — the disclosed WS-D/Lens-consumption posture (AC-C2-12):
                   eligible/ineligible counts over the estate and the
                   no-transformation declaration.
  Digest         — canonical SHA-256 over lineage, rows, interpretation
                   matrix, conflict summary, confidence interpretation and
                   hand-off posture (PC-3 deterministic).

Interpretation Matrix (the explainability surface)
--------------------------------------------------
`InterpretationMatrix()` — one row per entry×dimension, in IES entry order
and declared dimension order:

  EntryIndex · Target · Dimension · FinalPosture · DecidedBy ·
  ConflictIndex · ConflictMode · ConflictOutcome · Explanation

DecidedBy derivation (walking the entry's accretion register; the last
posture-changing accretion of the dimension decides):

  lens accretion    → "lens <id>@<version> stage <N>"
  threshold accretion → "threshold constraint <K>"
  rehydrated substrate posture (Rehydration flow, no accretion) →
                      "rehydrated substrate"
  otherwise         → "initial posture" with the declared-initial
                      explanation

  Disclosed interpretation: DecidedBy carries NO rule index — accretions
  carry no rule index (stage-level designation only, WS-C2-D2); the
  conflict row cross-references restore rule-grade detail where a conflict
  decided the posture (verified: RAT-C2-I4, G6, D1, D4).

What the synthesis may never do
-------------------------------
- Fabricate a decider, a posture, a confidence value or a conflict.
- Mutate canonical confidence (read-only pairing surface).
- Synthesise over an aborted chain.
- Create records (provenance only — RAT-C2-I5).

Deliverable trace
-----------------
- AC-C2-5 (interpretive synthesis operational): I4, D1, D4, G6.
- AC-C2-12 (Lens execution suitable for WS-D consumption): HandOff
  posture, I4, I5.
