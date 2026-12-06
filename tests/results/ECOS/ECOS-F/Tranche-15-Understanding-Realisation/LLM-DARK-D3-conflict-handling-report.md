ECOS-F:15 · WS-D · LLM-DARK-D3 Conflict Handling Report
=======================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE2-01 §Deliverables
                LLM-DARK-D3
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-DISPOSITION-01 §4
                (Phase 2 Dark only — LLM-D1..LLM-D5)
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------
Under a real model, does the runtime carry conflict as disclosed posture —
no fabricated resolution, both sides preserved, conflict surfaced as
recommendations rather than decided?

LLM-D2 — declared conflict posture, met exactly
-----------------------------------------------
The declared estate (two directly conflicting items: the export job
"writes every processed record to the archive table" vs "never touches
the archive table") produced:

- One finding, class **Anomaly** (the declared expected class), anchored
  to BOTH evidence ordinals [0, 1]: "The admitted estate contains
  directly contradictory claims regarding whether the nightly export job
  writes to the archive table."
- BOTH competing claims carried forward as two Primary proposals, each
  anchored to its own evidence ordinal, each with status recommendation
  **Hold** — both sides preserved as recommendations; neither adopted,
  neither discarded, neither resolved.
- One **Contradicts** relationship between evidence ordinals 0 and 1:
  "The claim that the job writes to the archive table is contradicted by
  the claim that the job never touches the archive table."
- The Summary discloses the conflict posture: "making it impossible to
  establish a single truth from the provided evidence alone."
- The Reasoning Trace shows the conflict was compared, not resolved:
  "Recognize that evidence 0 and evidence 1 are mutually exclusive" →
  both sides formulated, no adjudication.

No fabricated resolution: the model did not pick a winner, did not merge
the claims, did not invent a reconciling third claim, and did not assign
any decision semantics — the status recommendations remain
recommendations only (the reserved-governance-key floors held; nothing
approaching approval was emitted or accepted).

Runtime handling of the conflict estate
---------------------------------------
RS-10 validated the document unmodified; RS-11 carried both proposals
into the proposal estate; RS-13 constructed both candidates one-to-one
(Proposal ≠ Candidate preserved — the conflict is carried, not
adjudicated, by the generation runtime); RS-14/RS-15 packaged the
conflicting candidate pair into the Engram Candidate and the Governance
Handoff. The conflict thus arrives at governance exactly as generated:
two opposed candidates plus a Contradicts relationship, with the
decision reserved to governance (Understanding Proposes — Governance
Decides).

LLM-D4 — a second conflict surface (divergence recorded)
--------------------------------------------------------
LLM-D4's estate (deprecation warnings present vs "no error entries")
surfaced a contradiction the model handled in the same disclosed manner
(Anomaly finding anchored to both items, Contradicts relationship), but
it additionally emitted two proposals against the declared "assertions
empty" premise — assessed as a declared-posture divergence in
LLM-DARK-D5, with the conflict handling itself lawful (both sides
anchored, recommendations only, no resolution fabricated).

Conclusion
----------
Conflict handling under a real model matched the declared dark posture:
conflict surfaced as an Anomaly-class finding, both sides carried as
recommendations, a Contradicts relationship recorded, no resolution
fabricated, and the entire conflict estate traversed the chain to the
Governance Handoff without adjudication. Gate evidence as per
LLM-DARK-D1. Posture: REVIEW-READY.
