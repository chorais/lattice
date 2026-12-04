# WS-B-4 · M-B4-5 · Replay Readiness Verification

**Programme:** ECOS-F:15 Understanding Realisation
**Workstream:** WS-B-4 Understanding Event Materialisation
**Milestone:** M-B4-5 Replay Complete (deliverable WS-B-4-IMP-D6 / WS-B-4-D6)
**Authority basis:** AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-01 ADDENDUM-01; DG-10 Understanding Runtime determination pack (DP-R3, DP-R4, DP-R5, DP-R9, §13); M-B4-3 ratification RAT-B; M-B4-4 disposition (F-MB44-A/B accepted)
**Status:** COMPLETE · REVIEW-READY
**Date:** 2026-12-04

## 1. Scope delivered

Replay loading, replay reconstruction and replay provenance retrieval —
**without full replay execution** (WS-D owns stage re-execution RS-3..RS-11
and outcome assignment).

| Surface | File | Function |
|---|---|---|
| Replay outcome vocabulary (RO-1..RO-5, closed set) | `internal/understandingevent/replay.go` | `ReplayOutcomes`, `IsReplayOutcome` |
| Replay loading | `replay.go` | `ReplayLoad(provider, id)` — resolve + DP-R3 completed-record gate + `ReplayPrepare` |
| Replay reconstruction | `replay.go` | `Reconstruct(inputs)` → `ReplayContext` with the DP-R4 determinism boundary explicit (deterministic lens chain / stage ordering vs non-deterministic provider surface); ordering-verified chain |
| Replay provenance retrieval | `replay.go` | `ReplayProvenanceOf(inputs)` → `ReplayProvenance` (identity · attribution · lens chain · flow types · provider · determinism profile · signal lineage source · confidence carriage · unassigned outcome) |
| Anchor composition | `replay.go` | `ReplayRecordOf(e)` — load → anchor pair (B4-E2E-6) |

## 2. Doctrine anchors honoured

- **DP-R3** — the completed Understanding Event is the replay record: `ReplayLoad` and `Reconstruct` refuse every non-Completed lifecycle (typed ET-1). Replay reconstructs transient state from recorded inputs alone (no external reconstruction). Replay never mutates history: no function in this surface writes to any provider (proved by enumeration before/after loads).
- **DP-R4** — Lens Chain, Perspective Selection and Stage Ordering are deterministic; provider execution may be non-deterministic. `ReplayContext` separates the deterministic surfaces (ordering-verified lens chain, declared flow types) from the provider surface; `verifyChainOrder` enforces contiguous declared positions (0..n-1) so a reconstructed replay runs the chain exactly as declared. Divergence is classifiable (RO-3), never hidden.
- **DP-R5** — provider identity remains provenance (`ReplayProvenance.Provider`) and never becomes authority.
- **DP-R9** — nothing in the replay foundation creates an Event; re-evaluation re-enters through RS-1, replay does not.
- **DG-10 §13** — RO-1 Reproduced · RO-2 Equivalent · RO-3 Diverged · RO-4 Failed · RO-5 Escalated form the closed outcome set; outcomes are assigned only at replay execution (WS-D) and are never fabricated at the record surface (`ReplayProvenance.ReplayOutcome` is empty until WS-D assigns one).
- **RAT-B / ADDENDUM-05 §10** — the recorded signal lineage is stamped **Historical Observation** (`stimulus.SourceHistorical`); a replay execution re-projects signals as **Replay Observation** via the existing `SignalEnvelopes(e, stimulus.SourceReplay)` surface and never rewrites historical observation (impossible by construction: completed records are immutable, M-B4-4).

## 3. Acceptance evidence

### RAT-B4-6 / B4-E2E-6 (replay contract complete)

`TestMB45ReplayFoundationProviderEquivalence` — filesystem · SQLite ·
PostgreSQL (`internal/understandingevent/replay_test.go`):

- **Replay Load Completeness** — a completed Present-confidence record loads with identity, lifecycle, perspective, ordering-verified lens chain, per-stage flow types ("Serial", "Hybrid"), confidence ("0.86"), signal carriage and full DP-ID-E attribution recoverable from the record alone.
- **Absent confidence replays as Absent** — the completed Absent-confidence record loads with `ConfidencePresent == false`; replay never infers confidence (ACM-5).
- **DP-R3 gate** — persisted Created, Executing and Failed records are typed-refused on every load path.
- **Unknown identity** — typed ET-2 retrieval refusal (fail-closed).
- **ReplayLoad never mutates history** — record enumeration unchanged across loads.
- **Reconstruction and provenance** — `Reconstruct` returns the DP-R4 boundary explicitly with the recorded inputs preserved bit-for-bit; `ReplayProvenanceOf` carries flow types in chain order, Historical signal source, exact confidence carriage, provider and determinism profile, and no fabricated outcome; construction-time vs reloaded provenance are identical (no information lost across persistence).

### Vocabulary and reconstruction refusals

- `TestMB45ReplayOutcomeVocabulary` — closed set pinned in RO order; non-members refused.
- `TestMB45ReconstructRefusals` — non-completed lifecycles, empty identity and non-contiguous stage orderings (gaps, reorderings) are typed ET-1 refusals; contiguous ordering accepted.

### Replay fixtures

Completed Present-confidence (`fa-understanding-event-105`) and Absent-confidence (`fa-understanding-event-106`) records; pre-boundary Created / Executing / Failed records (`fa-understanding-event-107/108/109`) for the DP-R3 negative path — all exercised per provider with independent storage.

## 4. Verification

- `go test -race ./internal/understandingevent/ ./internal/stimulus/` — **PASS**
- `go test ./...` — **38 packages, ALL GREEN, zero failures** (PostgreSQL provider parity executed against the maintenance server)
- `go run ./cmd/registergen -verify` — **PASS (empty diff; no register edits in M-B4-5)**

## 5. Interpretation disclosures

1. **Completed-only replay sources (DP-R3).** `ReplayLoad` accepts Completed records only. A `Failed` record is a distinct terminal posture (F-MB44-A, M-B4-4 disposition) and is **not a commissioned replay source**; post-mortem replay of Failed executions would require an Authority determination. Candidate future concern, not a blocker.
2. **Outcome assignment deferred to WS-D.** The RO-1..RO-5 vocabulary and the unassigned-outcome slot exist here; no replay execution or classification occurs in WS-B-4. RS-12 "operational" continues to mean record-surface operational (standing M-B4-2 interpretation note).
3. **Replay Observation stamping is pre-wired, not exercised.** Replay executions will stamp re-projected signals `Replay Observation` via the existing projection surface; WS-B-4 exercises only the Historical stamping of recorded lineage.
4. **Stage-ordering strictness.** `verifyChainOrder` requires declared positions exactly 0..n-1 in chain order. All existing fixtures satisfy this; no registered path constructs a non-contiguous chain (lens chain construction validates per-entry structure; ordering was previously unconstrained at the record surface). If the Authority intends to permit sparse positions, that is a doctrine clarification for a future act — none is assumed here.
5. **No new signal taxonomy, no contract changes.** The register, generated types and fixtures are untouched (`registergen -verify` empty diff).

## 6. Findings

- **New:** none.
- **Resolved:** none this milestone (F-MB42-A/B closed by the M-B4-4 disposition).
- **Carried:** none.

## 7. Milestone receipt recommendation

**PASS** — replay inputs recoverable, replay state reconstructable, replay provenance retrievable, provider parity demonstrated, DP-R3/DP-R4/DP-R5/DP-R9 honoured, RO vocabulary established without fabrication.
