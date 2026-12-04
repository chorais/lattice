# WS-B-4-D9 — IA-06 Unsupported Claim Report

**Programme:** ECOS-F:15 Understanding Realisation
**Workstream:** WS-B-4 Understanding Event Materialisation
**Deliverable:** WS-B-4-D9 (AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-ADDENDUM-06 §6)
**Date:** 2026-12-04

Purpose: identify every implementation proposal in M-B4-3 that claims support
for behaviour not explicitly provided by IA-06, and disclose it (AC-STIM-3).
Statuses: `SUPPORTED` / `IMPLICIT` / `UNSUPPORTED` / `CONTRADICTED` / `FUTURE_CONCERN`.

## 1. Claims Register

| # | Claim | Source | Supported by IA-06? | Status | Recommended Action |
|---|---|---|---|---|---|
| C-1 | **Signal Replay** — replayed Events re-project their carriage and re-dispatch envelopes, distinguished as `Replay` source | ADDENDUM-05 §10; DG-10 RO-1..5 | IA-06 is silent on replay of stimulus; §9 covers delivery tolerance only | **UNSUPPORTED (by IA-06) — F:15 extension** | Recorded in D10 (R-2). Replay is required by DG-10 replay doctrine; Historical/Replay source distinction preserves IA-06 §3.2 immutability and observation semantics. No IA-06 revision assumed. |
| C-2 | **Stimulus persistence** — signal carriage is persisted as part of FA-UNDERSTANDING-EVENT | DP-UE-C; ADDENDUM-05 §7 | IA-06 §9.5: the Stimulus Surface gives no durability guarantee; consumers own persistence | **IMPLICIT — PARTIAL** | The persistence claimed is the *emitter contract's* (Understanding Event), not the Stimulus Surface's. The surface itself remains durability-independent (AC12). No conflict; recorded in D10 (R-1) because IA-06-O3 leaves stimulus persistence implementation-defined. |
| C-3 | **Bounded-concurrency dispatcher durability** — outcomes of failed deliveries are returned to the caller for escalation/telemetry | ADDENDUM-04 §7; RET-4 | IA-06 requires loss tolerance, not outcome reporting | **IMPLICIT** | Outcome reporting strengthens loss tolerance (nothing silently dropped). Consumer escalation policy remains consumer-owned. No action. |
| C-4 | **Cancellation of delivery** — context cancellation produces explicit typed non-delivery | ADDENDUM-04 CXL-1..3 | IA-06 silent on cancellation | **IMPLICIT** | Consistent with advisory delivery; cancellation never invalidates persisted or historical records (CXL-2/3, RAT-B4-3-12). No action. |
| C-5 | **Envelope field extensions** — SignalID as event identity, RequestedBy/ExecutedBy/PerspectiveID/EngramID attribution fields, category-as-routing-key, `Metadata["carriage"]`/`carriage-position` lineage metadata | ADDENDUM-04 §9; DG-08; DG-06/07 | IA-06 §4 lists canonical + optional fields; extensions are permitted where justified | **SUPPORTED (additive extension)** | Justification: DG-08 attribution (no anonymous emission), DG-10 lineage (ER-S2), DP-UE-C lossless carriage. Additive only; IA-06 §4 semantics preserved (AC3 demonstrated). |
| C-6 | **Multi-emitter surface** — the dispatcher routes envelopes from any emitter (e.g. a non-Understanding "SensorFeed" source in RAT-B4-3-19) | IA-06 §2/§5 | **SUPPORTED** | IA-06 defines a general Stimulus Surface; the Understanding Runtime is one emitter (IA-06.5) | No action. The general surface is implemented in `internal/stimulus`, not inside the Understanding package, precisely to honour this. |
| C-7 | **Deterministic delivery order** — generation-order delivery and registration-order serial execution are guaranteed per Event | ADDENDUM-04 CONC-4 | IA-06 does not specify ordering | **IMPLICIT — F:15 strengthening** | Required by DG-10 determinism boundaries (DP-R4) and replay (RO-2). Cross-event ordering explicitly not guaranteed, matching ADDENDUM-04. Recorded in D10 (R-6) as an interpretation the Authority may wish to ratify. |
| C-8 | **Interpretation-family emissions** (`AssertionSelected`, `InterpretationSupport`, `RelationshipUsed`, `CoOccurrenceObserved`) | IA-06-AC7 | **UNSUPPORTED in M-B4-3 — FUTURE_CONCERN** | These are WS-D/WS-E deliverables; the surface carries them as labels when those workstreams emit (AC7/AC16 marked PARTIAL in D8). No silent claim made. |

## 2. Mandatory Review Areas (ADDENDUM-06 §6)

- **Stimulus Persistence:** reviewed — see C-2. The Surface guarantees
  nothing; the Understanding Event contract owns carriage persistence. IA-06
  O3 (implementation-defined) is honoured and registered in D10 R-1.
- **Signal Replay:** reviewed — see C-1. Replay of stimulus is an F:15
  extension, not an IA-06 capability. Registered in D10 R-2.
- **Signal Aggregation:** verified — aggregation, correlation, pattern
  analysis and Evolution State are absent from `internal/stimulus` (AC10,
  AC15, AC21–23 by absence). Owned by IA-07/Knowledge Evolution.
- **Signal-Derived Behaviour:** reviewed — no pathway from any handler or
  dispatcher outcome to confidence, trust, maturity, decay or promotion
  exists (RAT-B4-3-20); all such behaviour requires a separate governed
  process (SR-5, ADDENDUM-05 §6).

## 3. Contradicted Claims

None. No M-B4-3 implementation proposal contradicts an explicit IA-06
statement (AC-STIM-3/AC-STIM-4).
