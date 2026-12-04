# WS-B-4-M3-D6 — Signal / Confidence Audit Report

**Programme:** ECOS-F:15 Understanding Realisation
**Workstream:** WS-B-4 Understanding Event Materialisation
**Milestone:** M-B4-3 Signal and Confidence Complete
**Deliverable:** WS-B-4-M3-D6 (ADDENDUM-03 §5)
**Date:** 2026-12-04
**Status:** COMPLETE — evidence for the M-B4-3 Milestone Receipt

---

## 1. Scope of the Audit

This report audits the M-B4-3 implementation estate against the binding
doctrine:

- **ADDENDUM-03** — signal carriage and Understanding Confidence carriage as
  first-class runtime artefacts (persisted, validated, replayable, auditable,
  contract-enforced).
- **ADDENDUM-04** — signal runtime, bounded concurrency, cancellation, retry
  and handler model (SRP-1..4, CONC-1..4, CXL-1..3, RET-1..4, HM-1..4).
- **ADDENDUM-05** — Stimulus Surface conformance; signals are Stimulus
  Surface artefacts, not an independent runtime event model.
- **ADDENDUM-06** — IA-06 traceability (D8/D9/D10 are filed alongside this
  report).
- **DG-03 DP-UE-C/DP-UE-D** and the **Explicit Absence Model** (ACM-1..ACM-6,
  ADDENDUM-02 §3, ratified by PREREQUISITE-DISPOSITION-01).

## 2. Implementation Estate

| Element | Location | Notes |
|---|---|---|
| Stimulus Surface engine | `lattice/internal/stimulus/` (envelope.go, dispatch.go) | General, emitter-agnostic surface: envelope, handler, retry, dispatcher. The Understanding Runtime is one first-class emitter (IA-06.5); IA-06 casts a wider net and nothing in the package claims Understanding ownership of the surface. |
| Understanding projection | `lattice/internal/understandingevent/signals.go` | `SignalEnvelopes(e, source)` — lossless projection of Understanding Event signal carriage into stimulus envelopes; carriage records pass through uninterpreted (DP-UE-C). |
| Confidence surface | `lattice/internal/understandingevent/confidence.go` | `ConfidenceOf` / `ConfidenceCarriage` — ACM-1..ACM-6 read-only view over the authoritative Event copy; `RequireValue` refuses absence with a typed ET-1 rather than fabricating a default. |
| Candidate copy | `lattice/internal/understandingevent/persistence.go` | `CandidateConfidenceCopy` — consumptive copy, distinct storage; the Event copy remains authoritative (DP-UE-D=C). |
| Persistence | `lattice/internal/understandingevent/persistence.go` | Signal carriage and confidence survive Persist/Resolve/ReplayPrepare across filesystem, SQLite and PostgreSQL (RAT-B4-2 suite extended by the M-B4-3 provider suite). |

## 3. Deliverable Verification (ADDENDUM-03 §4)

| Deliverable | Result | Evidence |
|---|---|---|
| M3-D1 Signal Carriage Implementation | PASS | `signals.go` projection; carriage keys optional, never inferred; fixture with untyped record exercises no-inference (RAT-B4-3-2). |
| M3-D2 Signal Handler Interface Model | PASS | `stimulus.SignalHandler` / `HandlerFunc` / `RetryHandler` / `Dispatcher` interface; registration explicit with typed refusals (HM-1..4). |
| M3-D3 Signal Persistence Verification | PASS | RAT-B4-3-1/2/3 across filesystem, SQLite, PostgreSQL. |
| M3-D4 Understanding Confidence Implementation | PASS | `confidence.go` view + `WithUnderstandingConfidence` construction + `CandidateConfidenceCopy`; ACM enforced by validator and view (RAT-B4-3-6/7/8/9). |
| M3-D5 Understanding Confidence Replay Verification | PASS | RAT-B4-3-10: replay reproduces signal and confidence state exactly; Absent replays as Absent (ACM-5). |
| M3-D6 Signal / Confidence Audit Report | PASS | This document. |

## 4. Evidence Register (ADDENDUM-03 §5)

| Evidence | Proof | Test evidence (file references) |
|---|---|---|
| ER-S1 Signal persistence proof | Persist → Reload → Replay of carried signals | `signals_test.go` `RAT-B4-3-1`, `RAT-B4-3-2`, `RAT-B4-3-3` (provider-parameterised: filesystem / sqlite / postgres) |
| ER-S2 Signal lineage proof | Event → Signal → Replay relationship retained | `signals_test.go` `RAT-B4-3-2` (EventID anchor, verbatim carriage under `Metadata["carriage"]`, carriage-position) and `RAT-B4-3-10` (replay equality) |
| ER-S3 Signal-handler proof | Multiple handlers attached, independent execution, no runtime modification | `stimulus_test.go` `TestRATB434MultipleHandlersExecuteCorrectly` (registration-scoped names `type#n`, independent outcomes) |
| ER-C1 Confidence persistence proof | Present value survives round-trip | `signals_test.go` `RAT-B4-3-6` |
| ER-C2 Confidence absence proof | Absent survives round-trip | `signals_test.go` `RAT-B4-3-7` |
| ER-C3 0.0 distinction proof | 0.0 and Absent remain distinct after Persist/Reload/ReplayPrepare | `signals_test.go` `RAT-B4-3-8`; construction-time distinction additionally pinned in the RAT-B4-2 suite |
| ER-C4 Authority copy proof | Event confidence authoritative; candidate copy consumptive | `signals_test.go` `RAT-B4-3-9`; aliasing refused, candidate-copy mutation never reaches the Event copy |

## 5. Interpretation Disclosures

The following interpretations of ADDENDUM-03/-04 language were adopted and
are disclosed for Authority visibility:

1. **"Concurrent, Asynchronous, Deterministic persistence — simultaneously"
   (ADDENDUM-03 §3).** Reconciled as: dispatch is synchronous **per
   envelope** (generation order preserved, CONC-4) while handlers of one
   envelope execute **concurrently under a bounded per-Dispatch semaphore**
   (CONC-1). Asynchrony with respect to emitters is achieved because emitters
   hand envelopes to the dispatcher and are never blocked by consumer
   behaviour (SRP-2: "unless explicitly configured" — the serial mode is that
   explicit configuration). Consumer slowness surfaces as latency with
   cancellation as the explicit relief valve — never silent drop (CONC-2).
   Persistence remains deterministic: only the Event contract writes storage.
2. **Delivery mode "Serial" (SR-4).** Implemented as strict
   registration-order, zero-goroutine execution with per-attempt cancellation
   checks. Concurrent mode is the default; serial exists for deterministic
   replay and test postures.
3. **Signal types are routing labels, not registry classes** (DP-UE-C, no
   taxonomy expansion): the M-B4-3 work introduced no registry classes; the
   ADDENDUM-04 §8 families and ADDENDUM-05 §8 categories are label constants
   only. The Understanding Runtime's emitted types in M-B4-3 are the Runtime
   family (UnderstandingStarted/Completed/Failed, ReplayRequested/
   ReplayCompleted) carried as carriage labels; interpretation-family types
   (AssertionSelected etc.) arrive with WS-D/WS-E emissions.
4. **The Stimulus Surface lives in its own package** (`internal/stimulus`),
   per the emitter-agnostic reading of IA-06: `understandingevent` is a
   client (projection + confidence carriage), not the owner of the surface.

## 6. Findings

**Resolved findings**

- **F-MB42-A — RESOLVED.** Resolution Note appended verbatim below (required
  by AUTHORITY-ECOS-F-15-WS-B-4-CORRECTION-PLAN-01 to accompany this
  milestone's evidence package).

> F-MB42-A was identified during M-B4-2 prerequisite review as a
> contract fidelity issue affecting: Singular RecordReference
> derivation; Explicit absence handling for non-ExactlyOne fields.
> The Authority classified the issue as a **Contract Fidelity
> Correction** rather than a semantic or architectural concern.
> Resolution adopted: **Option B** — cardinal-aware derivation
> (Non-ExactlyOne RecordReference → `*RecordReference`; ExactlyOne
> RecordReference → existing canonical carriage) and validator
> support for Present/Absent states on non-ExactlyOne scalar and
> structured values. The correction introduced no doctrinal, identity,
> replay-model or governance change and exists solely to align
> generated implementation behaviour with previously ratified contract
> semantics. The finding is therefore considered **RESOLVED** upon
> successful completion of CP-1 through CP-6 and FCA-1 through FCA-8.

**New findings**

- **F-MB43-A (MINOR) — Engine serial-mode cancellation gap, closed in-milestone.**
  The first compiled dispatcher executed serial-mode handlers without the
  cancellation pre-check that concurrent mode performed. Detected by
  RAT-B4-3-12 (provider suites) before any receipt; fixed in
  `internal/stimulus/dispatch.go`; all suites re-run green. No persisted
  record was affected. Recorded for completeness, not carried.

**Carried findings**

- None. F-MB41-A and F-MB41-B are RESOLVED (PREREQUISITE-DISPOSITION-01);
  F-MB42-A is RESOLVED (CORRECTION-PLAN-01).

## 7. Verification Posture

- `go test -race ./internal/stimulus/ ./internal/understandingevent/` — PASS
  (filesystem, SQLite and PostgreSQL provider suites executed; PostgreSQL
  ephemeral certification database provisioned per ECOS-F:2:3 AC29 posture).
- `go test ./...` — 37 packages, zero failures.
- `go run ./cmd/registergen -verify` — REGENERATION GATE: PASS (empty diff).
- No registry, contract or fixture files were modified in M-B4-3 (DP-UE-C:
  no signal taxonomy expansion).

## 8. Conclusion

Signals and Understanding Confidence are first-class runtime carriage with
demonstrated persistence, replayability, bounded concurrency and auditability.
The Understanding Runtime is a first-class Stimulus emitter onto a general,
emitter-agnostic Stimulus Surface; it is not a replacement for the surface.
The milestone is recommended **PASS WITH CONDITIONS** solely on the
disclosures in §5 — in particular interpretation (1), which the Authority may
wish to ratify explicitly.
