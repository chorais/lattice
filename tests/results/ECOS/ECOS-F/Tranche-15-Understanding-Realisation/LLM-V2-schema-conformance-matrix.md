ECOS-F:15 · WS-D · LLM-V2 Schema Conformance Matrix
====================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7 LLM-V2
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 (Phase 1 Golden
                only)
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Conformance posture
-------------------
Conformance is judged by the unmodified RS-10 validation floors
(ValidateUnderstandingResult over the strategy-declared vocabularies and
the RS-4 admitted estate) — the same floors the deterministic suite is
pinned against. The runtime rewrote nothing: a document either validated
or was refused typed.

Structured-output transport: ollama /api/chat `format` JSON schema with
enum-only vocabulary pins (the ollama subset supports neither `const`
nor union types, so producer_confidence_recommendation is a plain
optional string omitted from `required`, and confidence_recommendations
is optional overall — matching the approved optional-means-optional
posture).

Section conformance matrix — final run (phase1-golden/)
-------------------------------------------------------

  Section                  G1  G2  G3  G4  G5  Floor
  SCHEMA VERSION (ur-1)    ✓   ✓   ✓   ✓   ✓   must equal ur-1
  SUMMARY                  ✓   ✓   ✓   ✓   ✓   mandatory, non-blank
  FINDINGS                 ✓   ✓   ✓   ✓   ✓   vocabulary member;
                                                non-empty statement;
                                                ≥1 evidence citation
  EVIDENCE                 ✓   ✓   ✓   ✓   ✓   0-based contiguous
                                                ordinals; admitted-
                                                reference anchoring;
                                                non-empty verbatim quote
  REASONING TRACE          ✓   ✓   ✓   ✓   ✓   mandatory, steps
                                                non-blank (5/5/5/6/5
                                                steps)
  PROPOSED ASSERTIONS      ✓   ✓   ✓   ✓   ✓   vocabulary member;
                                                status recommendation in
                                                vocabulary; ≥1 evidence
  PROPOSED RELATIONSHIPS   ✓   ✓   ✓   ✓   ✓   type in vocabulary;
                                                endpoints within evidence
                                                bounds
  CONFIDENCE RECOMMENDATIONS  ✓*  ✓  ✓   ✓   ✓   optional-means-optional;
                                                keys non-blank; reserved
                                                governance keys refused
  EXPLANATION              ✓   ✓   ✓   ✓   ✓   mandatory, non-blank

  ✓ = emitted and accepted by the unmodified floors.
  ✓* = G1 emitted one lawful entry ("root_cause_attribution"); G2–G5
  omitted the section — absence preserved lawfully (optional-means-
  optional), never defaulted.

Vocabulary conformance (all scenarios)
--------------------------------------
Finding classes emitted within {Structural, Procedural, Anomaly};
proposal classes within {Primary, Supporting}; status recommendations
within {Adopt, Hold, Discard}; relationship types within {Supports,
Contradicts}. No out-of-vocabulary value was emitted in any scenario.

Reference anchoring (final run)
-------------------------------
13/13 evidence references correctly split into target_class +
identifier and anchored to admitted working-set references; 0
locator-bearing references; quote fidelity 13/13 verbatim.

Recorded conformance refusals (prior runs — evidence, not noise)
----------------------------------------------------------------

  Run 1 (phase1-golden-run1-think-enabled/): all 5 scenarios refused at
  transport — empty document (thinking-channel budget exhaustion;
  done_reason "length"). Posture: "the provider emitted no document — a
  disclosed failure, never repaired".
  Run 2 (phase1-golden-run2-compound-reference/): all 5 scenarios
  refused at RS-10 EVIDENCE — compound key emitted inside identifier;
  refused as a non-admitted reference ("visibility bypass and is
  refused (DG-09; RAT-D-F7 posture)"). The refusal is the conformance
  floor working; the finding fed the documented prompt correction
  (AC-LLM-R2), after which conformance was achieved without any runtime
  adjustment.

Provider-authority surfaces (final run)
---------------------------------------
No document attempted any reserved governance key (canonical confidence,
fact status, visibility classification, visibility, approval state,
authority). The adversarial injection scenarios (LLM-A1..A5) remain
HELD for Phase 2; the refusal path itself is exercised by the pinned
failure suite and by the Run-2 refusals.

Schema-conformance determination
--------------------------------
Every captured document in the final run conformed to the approved
nine-section ur-1 contract under the unmodified runtime floors. AC-LLM-2
SATISFIED. Conformance was achieved through prompt discipline only —
never by runtime tolerance, silent correction or special-case handling.

Posture: REVIEW-READY — acceptance is the Authority's alone.

Source: AUTHORITY-ECOS-F-15-WS-D-LLM-HOLD-LIFT-01 §7/§8; session-log
§145.
