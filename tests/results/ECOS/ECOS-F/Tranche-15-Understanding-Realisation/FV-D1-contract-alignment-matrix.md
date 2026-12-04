ECOS-F:15 · Foundation Validation · FV-D1
Contract Alignment Matrix
=============================================

Commission: AUTHORITY-ECOS-F-15-FOUNDATION-VALIDATION-COMMISSION-01
Category:   A — Contract Verification
Scope:      FA-UNDERSTANDING-EVENT · FA-ENGRAM · modified family contracts
Question:   Contract → Generated Types → Validation → Runtime remain aligned?
Status:     COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:       2026-12-04

Verification posture
--------------------
Verification, not redesign. No contract was amended, no fixture was hand-edited,
no semantics were introduced. All evidence below is fresh gate output from this
session unless marked as a pinned expectation.

Mechanical alignment gate
-------------------------
go run ./cmd/registergen -verify → REGENERATION GATE: PASS (empty diff).

An empty diff is the strongest alignment statement available in this codebase:
the committed generated layer (internal/contract/gen/latticecontracts_gen.go,
tests/fixtures/generated/*) is byte-exact against the committed register. Any
unreviewed contract divergence — field drift, ordering drift, vocabulary drift —
would fail this gate. It did not fail.

Alignment matrix
----------------

| Contract surface | Generated types | Validation | Runtime | Verdict |
|---|---|---|---|---|
| FA-UNDERSTANDING-EVENT — 21 fields (19-field baseline + Signal Carriage + Understanding Confidence), field order pinned | UnderstandingEvent struct in latticecontracts_gen.go carries all 21 fields in register order | event_test.go:215 pins len(class.Fields) == 21 with the amendment comment; negative fixtures reject malformed events | understandingevent/construct.go builds the full envelope; session runtime resolves event documents by identity | ALIGNED |
| FA-UNDERSTANDING-EVENT — Understanding Confidence (DP-UE-D Option C: Event copy authoritative; nil = Absent; 0.0 ≠ Absent per ACM-4) | ConfidenceValue field with validator carriage (nil-or-string, no coercion) | confidence carriage pinned in M-B5-3 estate (TestMB53ConsumptiveCopy, TestMB53AbsentAndZero) | operator session.go resolves engramUnderstandingConfidence from the producing event only — never operator-supplied | ALIGNED |
| FA-UNDERSTANDING-EVENT — Signal Carriage (DP-UE-C) | Signals field on event struct; vocabulary validator | event_test.go vocabulary + construction-floor pins | signals are event-side carriage only; Engram deliberately carries no signal field (DISCLOSED ACCEPTABLE DIFFERENCE, DP-UE-C=A) | ALIGNED (with disclosed boundary) |
| FA-ENGRAM — engramObject mirror incl. Derived Assertions, Understanding Confidence (*string), Lens lineage, Evidence References, Provenance | Engram struct mirrors the family contract; no new record class anywhere in the corpus | fa-engram fixtures (15) validate through TestPositiveFixturesAccepted / TestNegativeFixturesRejected | operator craft (Session.Create) resolves Lens Chain, Understanding Confidence, Provider, Determinism from the producing event before admission | ALIGNED |
| FA-ENGRAM — Supersedes | Supersedes bindings exist only where the register grants them (e.g. TypedTargets ECOS-REEVAL / ECOS-UNDERSTANDING / FA-ASSERTION); no Engram Supersedes binding exists (UPS-9) | Session.Update refuses bindingless-family mutation (TestUpdateBindinglessFamiliesRefused) | no successor path for Engram anywhere in runtime; absence-proof pinned | ALIGNED |
| FA-ASSERTION — Provenance ClosedEnum [Declared, Inferred, Correlated, Experiential, External] | Typed enum in generated layer | negative fixture coverage | not provider metadata — distinct from provider provenance (M-B2-4-F2 separation) | ALIGNED |
| Family contracts modified during F:15 (FA-ENGRAM contract fields: Lens lineage, Evidence, Derived Assertions, Confidence, Provenance) | all regenerated mechanically via registergen during their milestones | registergen -verify PASS (empty diff) — no drift since | runtime surfaces implemented per milestone | ALIGNED |

Key evidence artefacts
----------------------
- registergen -verify: PASS, empty diff (fresh, this session).
- internal/understandingevent/event_test.go:215-216 — 21-field pin with
  amendment rationale comment (19 baseline + Signal Carriage + Understanding
  Confidence).
- internal/behaviour/integration_test.go:172-173 — corpus invariants pinned at
  321; internal/semantic/engine_test.go:73-82,108-109 — 321 invariants and 271
  DOCTRINE-BOUND rows pinned. No invariant drift occurred across WS-B-2..WS-B-5
  (carriage fields add no invariants — verified posture, not coincidence).
- internal/operator/session.go — runtime resolution of engramLensChain /
  engramUnderstandingConfidence from the producing Understanding Event.

Divergences found
-----------------
None. No undocumented divergence exists. Disclosed, previously-accepted
differences (Engram carries no signal field; craft-default provenance
fa-perspective-000 / fa-assertion-000 pinned pending M-B5-5) are registered in
FV-D10 §Findings as DISCLOSED ACCEPTABLE DIFFERENCE — they are contract-level
decisions already dispositioned by the Authority, not unreviewed divergence.
