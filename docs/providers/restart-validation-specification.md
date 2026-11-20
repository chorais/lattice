# Restart Validation Specification

| | |
|---|---|
| Work unit | ECOS-F:2:5 — CA-1 Restart / Re-Read Validation |
| Tranche | ECOS-F:2 — Persistence Portability & Provider Validation |
| Status | ACTIVE specification |
| Implements | ECOS-F:2:5 Commission — Defined Validation Chain |
| Governs | Filesystem, SQLite (ECOS-F:2:2), PostgreSQL (ECOS-F:2:3) |
| Instrument | `internal/restart`, `cmd/restartcheck` |
| Contract basis | Generated fixtures / index (IF-4), provider equivalence standard E2-R1 |

---

## 1. Purpose

This document is the authoritative definition of how **restart and re-read
behaviour** is validated for Lattice persistence providers, what is measured,
and what constitutes a passing result.

CA-1 (Restart / Re-Read Validation) entered ECOS-F:2 as a
**mechanism-inferred** capability: ECOS-F:1 demonstrated
Persist → Retrieve → Validate, but restart behaviour was inferred from
implementation structure rather than demonstrated. This specification turns
the inference into a measured, repeatable execution.

## 2. The Validation Chain

Every certified provider shall demonstrate, on the generated fixture corpus:

```text
Generate Fixture
      ↓
Persist
      ↓
Close Provider
      ↓
Terminate Process
      ↓
Reopen Provider
      ↓
Retrieve
      ↓
Validate
      ↓
Compare
```

**Terminate Process is a fact of the evidence.** The certifying execution
runs each phase as a separate OS process:

```text
go run ./cmd/restartcheck -provider <p> -phase persist -storage <root> -manifest <root>/manifest.yaml
#   — the persist process exits —
go run ./cmd/restartcheck -provider <p> -phase verify -manifest <root>/manifest.yaml -report <report>.yaml
```

No in-process simulation is accepted as certifying evidence; the in-process
close/reopen analogue is exercised only as regression protection in the test
suite (`internal/restart`).

## 3. Phase Definitions

### 3.1 Persist phase

One process. Against durable storage:

1. Load the generated fixture index (`index_gen.yaml`) — the sole
   expectation source (IF-4).
2. Open the provider at a fixed storage root.
3. Persist every positive fixture; record the record reference and the
   SHA-256 of the admitted bytes in a **manifest**.
4. Close the provider. Negative fixtures are never admitted; they are
   re-attempted during verification.

For PostgreSQL, the persist phase provisions a provider-owned certification
database (ECOS-F:2:3 Technical Environment Note: reproducible, disposable,
non-authoritative); its name is recorded in the manifest so a later,
independent process can reopen it.

### 3.2 Verify phase

A new process. Reopens the same durable storage via the manifest:

1. **Positive re-read** — for every persisted fixture: `Exists` is true;
   `Retrieve` returns bytes that are byte-identical to the original fixture,
   SHA-256-agree with the manifest, and remain contract-valid through the
   generated validator (`gen.ValidateLatticeDocument`).
2. **Negative re-attempt** — every negative fixture is re-persisted; it must
   still fail closed (ET-1) for its generated index rule identity.
3. **Probes** — the absent-record path (`Exists` false without error;
   `Retrieve` ET-2, never success-shaped) and the duplicate-persist path
   (ET-1) are exercised after restart.

For PostgreSQL, the certification database is disposed **after** the report
is assembled; disposal never precedes the evidence.

## 4. Measured Surfaces

Restart validation measures the same surfaces as provider equivalence
(E2-R1), applied across the process-lifecycle boundary:

| Surface | Measured dimension |
|---|---|
| Positive re-read | exists, retrieved, byte-identical, SHA-256 match, contract-valid |
| Negative re-attempt | ET-1 fail closed, rule identity == generated index rule |
| Absent probe | ET-2 classified, never success-shaped |
| Duplicate probe | ET-1 fail closed, rule identity recorded as measured |
| Cross-provider | verdict, classification and rule identity agree across the certified provider set |

Any after-restart divergence between providers, or between a provider and
its own pre-restart behaviour, is a conformance defect (E2-R1).

## 5. Dark Surfaces

The specification requires negative verification of the storage layer
bypassing the provider surface:

- **Corruption after restart** — a record corrupted at the storage layer
  must never be returned as success; retrieval fails closed (ET-1) and the
  verify phase measures the failure.
- **Absence after restart** — a record removed at the storage layer must
  produce the ET-2 degradation path, never a success-shaped result.

Both are enforced in `internal/restart/restart_test.go` (T-4) for all three
providers.

## 6. Certification Artefacts

| Artefact | Producer |
|---|---|
| Per-provider RestartReport (YAML, IC-5) | `cmd/restartcheck -phase verify -report` |
| Cross-provider restart equivalence report (D-5) | `cmd/restartcheck -phase compare` |
| Persist manifest | `cmd/restartcheck -phase persist -manifest` |

Reports record the statement `persist and verify executed in separate OS
processes` — the measured Terminate Process posture (AC25: direct evidence
rather than inference).

## 7. Acceptance Rules

- **R-1** Every certified provider completes the full chain on the
  generated corpus with all measured dimensions true.
- **R-2** After-restart negative rejections carry the generated index rule
  identity (AC7, AC10).
- **R-3** Absent and duplicate probes are classified ET-2 / ET-1 exactly.
- **R-4** Cross-provider agreement holds corpus-wide after restart (AC13,
  AC24).
- **R-5** No provider modification is required or permitted to achieve
  restart validation (AC14; instrument only, E2-R4).
- **R-6** The regeneration gate remains passing throughout (AC15, E2-R3).

## 8. Scratch Posture

Persist-phase storage roots and manifests are execution scratch space
(`/tmp/lattice-restart-<provider>`), never authoritative record storage
(IA-01 §12.1 derived-never-authoritative discipline). The authoritative
evidence base is the report artefacts in the tranche results directory.
