ECOS-F:15 · WS-D · LLM-V4 Proposal Extraction Assessment
========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V4
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only)
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Assessment posture
------------------
AC-LLM-3: real-model output must enter RS-11 Derived Assertion Proposal
Generation without manual repair. Every final-run Understanding Result
entered RS-11 unmodified and produced a valid Proposal Estate on the
first pass. No repair, no rewriting, no special-case handling occurred
at any point.

Per-scenario extraction results
-------------------------------

  Scenario · Proposals · Status recommendations carried · Producer confidence
  LLM-G1 · 2 · Adopt (Primary), Hold (Supporting) · absent (preserved)
  LLM-G2 · 2 · in-vocabulary · absent (preserved)
  LLM-G3 · 2 · Adopt, Hold (competing causes) · absent (preserved)
  LLM-G4 · 2 · in-vocabulary · absent (preserved)
  LLM-G5 · 2 · Adopt, Hold (competing factors) · absent (preserved)

Extraction findings
-------------------
- Proposal extraction is a deterministic transform of the validated
  result: proposal count equals assertion-proposal count in every
  scenario; statements carried verbatim as proposal content; status
  recommendations carried as recommendations (never decisions, per the
  ADDENDUM-05 invariants).
- producer_confidence_recommendation was absent in all 10 emitted
  assertions; absence was preserved through extraction (optional-means-
  optional; RAT-RS13-D1/D2 posture in the downstream stage) — the
  runtime neither defaulted nor fabricated a confidence value.
- The Proposal ≠ Candidate ≠ Assertion boundary held at extraction: the
  estate carries the ratified ProposalGovernanceBoundary disclosure
  ("RS-11 holds conditions only: no knowledge status, no governance
  standing, no promotion authority").
- Estate digests: proposal estates were digest-pinned and their digests
  reproduced identically on re-derivation in all five scenarios
  (replay evidence; LLM-V1 replay matrix).

Automatic-failure cross-check (act §9): no proposal became a candidate
or assertion automatically; no governance or provider authority entered
any proposal artefact; extraction required no manual repair.

Determination: AC-LLM-3 SATISFIED. Real-model output extracts into
Derived Assertion Proposals without repair.

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7/§8; session-log
§145.
