# CA-1 Closure Recommendation

| | |
|---|---|
| Work unit | ECOS-F:2:5 — CA-1 Restart / Re-Read Validation |
| Tranche | ECOS-F:2 — Persistence Portability & Provider Validation |
| Item | CA-1 — Restart / Re-Read Validation (inherited from ECOS-F:1) |
| Status | RECOMMENDATION — closure authority rests with the tranche disposition |
| Deliverable | D-6 of the ECOS-F:2:5 Commission |

---

## 1. Recommendation

The Authority is recommended to determine CA-1 (Restart / Re-Read
Validation) as:

```text
DEMONSTRATED
CERTIFIED
CLOSED
```

on the evidence produced under ECOS-F:2:5.

## 2. Basis

CA-1 entered ECOS-F:2 with status `Mechanism-Inferred` (inherited capability
assessment from ECOS-F:1). The ECOS-F:2:5 commission required the capability
to be transformed into demonstrated, certified status through direct
execution against the certified provider set, per the defined validation
chain.

## 3. Evidence

| Evidence | Outcome |
|---|---|
| Filesystem restart report (`ECOS-F-2-5-filesystem-restart-report.yaml`) | PASS — executed as two separate OS processes |
| SQLite restart report (`ECOS-F-2-5-sqlite-restart-report.yaml`) | PASS — executed as two separate OS processes |
| PostgreSQL restart report (`ECOS-F-2-5-postgres-restart-report.yaml`) | PASS — executed as two separate OS processes |
| Cross-provider restart equivalence (`ECOS-F-2-5-cross-provider-restart-equivalence.yaml`) | PASS — all three pairs agree after restart |
| Certification report (`ECOS-F-2-5-certification-report.yaml`) | PASS — regeneration gate, register linkage, error taxonomy, path, drift |
| Restart Validation Specification (`docs/providers/restart-validation-specification.md`) | ACTIVE — the measured standard |
| Instrument (`internal/restart`, `cmd/restartcheck`) | Provider-neutral; zero provider modifications (AC14, E2-R4) |

Measured posture across all three certified providers:

```text
Positive re-read after restart:
    exists, retrieved, byte-identical,
    SHA-256 agreement, contract validity — all true

Negative re-attempt after restart:
    10/10 ET-1 fail closed for the generated index rule identities

Probes after restart:
    absent  → ET-2 classified, never success-shaped
    duplicate → ET-1 fail closed

Cross-provider after-restart agreement:
    filesystem ↔ sqlite    AGREE
    filesystem ↔ postgres  AGREE
    sqlite     ↔ postgres  AGREE
```

The Terminate Process step is honoured as execution fact: each provider's
persist and verify phases ran as independent `go run ./cmd/restartcheck`
processes, with the manifest as the sole handoff between them.

## 4. Closure Conditions Met

- CA-1 is no longer inferred; it is supported by direct evidence (AC25).
- Restart behaviour is demonstrated and repeatable (AC1–AC3, AC4–AC13).
- Certified providers remain equivalent after restart (AC13, AC24).
- No provider modification was required (AC14).
- Results artefacts exist in compliance with IC-5 (AC17).

## 5. Residual Scope

Closure applies to the certified corpus and the implemented provider
surface (Persist / Retrieve / Exists + conformance). Deferred persistence
capabilities (OP-1 through OP-16, `docs/providers/outstanding-persistence-capabilities.md`)
are unaffected and remain explicitly bounded.

## 6. Requested Determination

The disposition is requested to:

1. Accept the ECOS-F:2:5 execution evidence.
2. Determine CA-1 status as `Demonstrated`, `Certified`, `Closed`.
3. Record that the final inherited inferred capability from ECOS-F:1 has
   been discharged.
