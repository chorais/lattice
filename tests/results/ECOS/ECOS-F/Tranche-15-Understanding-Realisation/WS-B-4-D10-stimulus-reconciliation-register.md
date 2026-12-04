# WS-B-4-D10 — Stimulus Reconciliation Register

**Programme:** ECOS-F:15 Understanding Realisation
**Workstream:** WS-B-4 Understanding Event Materialisation
**Deliverable:** WS-B-4-D10 (AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-ADDENDUM-06 §7)
**Date:** 2026-12-04

Purpose: capture unsupported claims, future concerns, deferred questions and
cross-contract tensions arising from M-B4-3 stimulus work, for future
Authority review (AC-STIM-5). Entries are register-only; nothing here is
resolved by this document.

| # | Topic | Tension / Open Question | Source | Suggested Future Owner |
|---|---|---|---|---|
| R-1 | **Stimulus Persistence** | IA-06-O3 leaves stimulus persistence implementation-defined. F:15 persists Understanding *signal carriage* via the Understanding Event contract; whether *stimulus observations themselves* (the surface-level events) require surface-owned persistence — and with what retention/forgetting posture — is open. | IA-06 §9.5/O3; ADDENDUM-06 §7 | Future reconciliation commission; interacts with WS-E maturity/re-evaluation |
| R-2 | **Stimulus Replay as IA-06 Extension** | Replay of stimulus (re-projected carriage re-dispatched with `Replay` source) is an F:15 extension beyond IA-06. Whether IA-06 should be revised to recognise replay observations as first-class stimulus sources is open. | D9 C-1; DG-10 RO-1..5 | IA-06 revision commission |
| R-3 | **Stimulus Federation** | IA-06-FC1: cross-system stimulus convergence is a declared future concern. The surface is Lattice-internal (AC18); federation, cross-system event convergence and external emitter identity are unaddressed and out of scope for F:15. | IA-06 FC1 | Cross-system convergence programme |
| R-4 | **Envelope Field Extensions** | The envelope extends IA-06 §4 with SignalID identity, DG-08 attribution fields, perspective/engram provenance and carriage-lineage metadata. Whether these extensions should be folded back into the IA-06 canonical field list (or remain F:15-local) is open. | D9 C-5 | IA-06 revision commission |
| R-5 | **Family Hierarchy Shape** | AC5 accepts "inheritance or equivalent composition". The label-based composition realisation is disclosed (D8 §3). Whether a future family explosion justifies a structural base-contract change is open. | D8 AC5 | WS-D/WS-E when interpretation-family emissions land |
| R-6 | **Determinism Guarantee Semantics** | F:15 guarantees per-Event generation-order delivery and registration-order serial execution; IA-06 specifies no ordering. The scope of the guarantee (per-Event only, cross-event unordered) and whether it should be doctrine or configuration is open. | D9 C-7; ADDENDUM-04 CONC-4 | Authority ratification alongside the M-B4-3 receipt disclosures |
| R-7 | **Interpretation-Family Emission Timing** | AC7/AC16 observation types cannot exist before interpretation executes. The deferral to WS-D/WS-E is recorded; the Authority may wish to pin the exact emission set and provenance obligations when WS-D-1 commissions. | D9 C-8 | WS-D commission |
| R-8 | **Surface-Level Backpressure Policy** | CONC-2 requires explicit behaviour for slow/unavailable consumers; the current realisation surfaces latency and cancellation, with retry owned by handlers. Whether a surface-level backpressure policy (e.g. admission control, shedding taxonomy) should exist is open. | ADDENDUM-04 §3 | WS-D/WS-F runtime integration |

## Register Notes

- No entry above alters any closed gate (DG-01..DG-10 remain fixed inputs).
- Entries R-1, R-2, R-3 correspond to IA-06 O3, the replay extension, and
  FC1 respectively — the register makes them Authority-visible per
  ADDENDUM-06 §7.
- The register is complete for M-B4-3 scope (AC-STIM-5); new entries are
  appended by later workstreams rather than amending these rows.

## Future Authority Review Register (FAR)

Elevated by **AUTHORITY-ECOS-F-15-WS-B-4-M-B4-3-RATIFICATION-REQUEST-01**
as non-blocking future Authority review concerns:

| ID | Concern | Source | Current Status | Question |
|---|---|---|---|---|
| FAR-1 | Stimulus Replay Doctrine | R-2 | F:15 Extension | Should replay become a formal IA-06 capability? |
| FAR-2 | Stimulus Family Hierarchy Shape | R-5 | Composition Model | Should future event-family growth remain label-driven, or require a formal hierarchy? |
| FAR-3 | Deterministic Ordering Scope | R-6 | Per-event ordering guaranteed; cross-event ordering unspecified | Should ordering remain an implementation constraint, or become Authority doctrine? |

**Adoption note (2026-12-04):** FAR-1..3 adopted by the Authority as
standing OPEN review items via
**AUTHORITY-ECOS-F-15-WS-B-4-M-B4-3-RATIFICATION-DISPOSITION-01** —
ownership: FAR-1 → Future IA-06 Reconciliation · FAR-2 → Future
Stimulus Architecture Review · FAR-3 → Future Runtime Review.
RAT-A (per-event ordering guaranteed / cross-event not guaranteed —
runtime implementation constraint, no IA-06 modification), RAT-B
(replayable stimulus = legitimate F:15 extension; Historical vs
Replay Observation mandatory distinctions; replay never rewrites
historical observation) and RAT-C (composition + typed labels satisfy
IA-06; no inheritance hierarchy required; R-5 preserved) all
**APPROVED**. M-B4-3 determined **COMPLETE · ACCEPTED**.

**Review-criteria cross-reference:** FAR-1 ↔ FC-R2 (R-2) · FAR-2 ↔
FC-R5 (R-5) · FAR-3 ↔ FC-R6 (R-6) — the review criteria below are the
closure evidence for these standing items.

## Review Criteria (AUTHORITY-ECOS-F-15-OPENING-COMMISSION-ADDENDUM-07)

Appended to the existing register entries per ADDENDUM-07 (not a
separate register). Each entry below extends its R-row in place: every
future concern now carries Concern · Owner · Review Trigger · Review
Questions · Closure Evidence as recorded governance state.

### FC-R1 — extends R-1 Stimulus Persistence

- **Owner:** future reconciliation commission; interacts with WS-E
  maturity / re-evaluation.
- **Review trigger:** review when WS-E Maturity or WS-E Re-Evaluation
  begins implementation.
- **Review questions:** Should Stimulus remain transient? Should
  Stimulus acquire persistence? Should persistence remain
  consumer-owned? What retention model is required?
- **Closure evidence:** Stimulus retention model documented;
  persistence ownership documented; replay interaction documented.

### FC-R2 — extends R-2 Stimulus Replay Doctrine (FAR-1)

- **Owner:** IA-06 revision commission (FAR-1 owner: Future IA-06
  Reconciliation).
- **Review trigger:** review after WS-D Replay Implementation reaches
  acceptance.
- **Review questions:** Should Replay become a first-class IA-06
  concern? Should Replay remain a runtime extension? Does Replay
  remain observation-only?
- **Closure evidence:** replay execution examples; replay provenance
  examples; replay audit examples.

### FC-R3 — extends R-3 Stimulus Federation

- **Owner:** cross-system convergence programme.
- **Review trigger:** review only upon Mesh/Federation realisation or
  successor-tranche commissioning.
- **Review questions:** Can Stimulus cross systems? What trust model
  applies? What identity model applies? How is provenance preserved?

### FC-R4 — extends R-4 Envelope Field Extensions

- **Owner:** IA-06 revision commission.
- **Review trigger:** review at IA-06 revision or major runtime
  revision.
- **Review questions:** Should attribution fields become canon? Should
  Perspective/Engram references become canon? Should carriage metadata
  become canon?
- **Closure evidence:** canonical schema recommendation; backward
  compatibility analysis.

### FC-R5 — extends R-5 Family Hierarchy Shape (FAR-2)

- **Owner:** WS-D/WS-E when interpretation-family emissions land
  (FAR-2 owner: Future Stimulus Architecture Review).
- **Review trigger:** review when interpretation-family emissions, or
  more than 10 sustained event families, exist.
- **Review questions:** Does label-only remain sufficient? Is
  hierarchy beneficial? Does hierarchy improve discoverability? Does
  hierarchy improve governance?
- **Closure evidence:** family inventory; routing analysis; governance
  impact analysis.

### FC-R6 — extends R-6 Deterministic Ordering Scope (FAR-3)

- **Owner:** Future Runtime Review (FAR-3 owner per ratification
  disposition).
- **Review trigger:** review after WS-D Runtime Implementation and
  Replay Acceptance complete.
- **Review questions:** Should ordering become doctrine? Should
  ordering remain configuration? Should cross-event ordering exist?
  What replay guarantees require ordering?
- **Closure evidence:** replay outcome data; ordering failure
  examples; runtime telemetry.
- **F-MB45-C cross-reference (2026-12-04):** the M-B4-5 disposition
  accepted the contiguous 0..n-1 stage-ordering posture as
  implementation behaviour (MINOR, carried forward) and referred it
  to FAR-3 / this entry — replay stage-ordering strictness is now
  part of the FC-R6 evidence surface.

### FC-R7 — extends R-7 Interpretation-Family Emission Timing

- **Owner:** WS-D commission.
- **Review trigger:** review at WS-D Understanding Generation and WS-E
  Behaviour Realisation completion.
- **Review questions:** AssertionSelected · InterpretationSupport ·
  RelationshipUsed · CoOccurrenceObserved — which become mandatory?
  What provenance is required? What lifecycle applies?
- **Closure evidence:** implemented emission catalogue; replay
  examples; stimulus examples.

### FC-R8 — extends R-8 Surface-Level Backpressure Policy

- **Owner:** WS-D/WS-F runtime integration.
- **Review trigger:** review when WS-F Services or high-volume runtime
  testing begins.
- **Review questions:** Should admission control exist? Should
  shedding policies exist? Should queue limits be configurable? How
  are slow consumers handled?
- **Closure evidence:** load testing; failure testing; operational
  guidance.
