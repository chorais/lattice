# ECOS-F:2:4 Handoff — Cross-Provider Certification & Equivalence Report

| | |
|---|---|
| From | ECOS-F:2:3 — PostgreSQL Persistence Provider (second portability proof) |
| To | ECOS-F:2:4 — Cross-Provider Certification & Equivalence Report |
| Tranche | ECOS-F:2 — Persistence Portability & Provider Validation |
| Basis | ECOS-F:2 charter §6; tranche rulings E2-R1..E2-R4; ECOS-F:2:3 execution record |

---

## 1. What ECOS-F:2:3 established

PostgreSQL satisfies the same contract-derived persistence behaviour as the
certified filesystem baseline **and** the certified SQLite provider —
corpus-wide, mechanically measured. The persistence architecture now has its
**second portability proof**, and all three charter-named providers
(filesystem, SQLite, PostgreSQL) are implemented and certified.

Delivered artefacts:

```text
internal/store/postgres         PostgreSQL provider (schema v1, D-1/D-2)
                                + provider-owned certification DB lifecycle
                                  (Provision / ProvisionEphemeral / DropDatabase)
internal/harness/equivalence.go EquivalenceReport / Compare (E2-R1 primitive)
                                + CrossProviderReport (multi-baseline, D-4 primitive)
cmd/conformance                 "postgres" registered; -against accepts a
                                comma-separated baseline list (D-3)
docs/providers/postgres.md      provider behaviour documentation (D-5)
results/ECOS-F-2-3-postgres-conformance.yaml              conformance run (11/11 PASS)
results/ECOS-F-2-3-cross-provider-equivalence-report.yaml filesystem vs postgres AND
                                                          sqlite vs postgres: agree
results/ECOS-F-2-3-certification-report.yaml              ECOS-F:1 framework PASS
```

Verification posture at handoff: build/vet/test PASS (postgres suite executed
live against a real local PostgreSQL 15 server, not skipped); postgres
conformance 11/11 PASS (1 accepted, 10 rejected, correct rule identities);
cross-provider equivalence `CROSS-PROVIDER EQUIVALENCE postgres vs 2
baseline(s): PASS` with both pairs agreeing corpus-wide in verdict, error
class and rule identity; `cmd/certify` PASS (regeneration gate + ECOS-F:1
framework intact).

---

## 2. What ECOS-F:2:4 shall produce

The tranche-level cross-provider certification and equivalence report: the
consolidated statement that Filesystem, SQLite and PostgreSQL all satisfy the
canonical chain

```text
Canonical Contract Register → Generated Types → Generated Validators →
Generated Fixtures → Certification Framework
```

without provider-specific interpretation — completing the ECOS-F:2 tranche
objective (Persistence Portability & Provider Validation).

Expected inputs (all existing, no new implementation required):

- `harness.Compare(a, b)` / `EquivalenceReport` — pairwise E2-R1 comparison.
- `harness.CrossProviderReport` — subject vs every certified baseline
  (`Pass()` requires all comparisons to pass).
- The three certified providers, each executing the full corpus through the
  conformance harness.
- `cmd/certify` — the ECOS-F:1 certification framework, provider-parameterised
  (E2-R1 conformance of the corpus itself).

Requirements:

- **R-1 Equivalence matrix.** Measure all three provider pairs:
  filesystem ↔ sqlite, filesystem ↔ postgres, sqlite ↔ postgres — corpus-wide
  verdict, error class and rule identity per E2-R1. Any divergence is a
  conformance defect, never a provider characteristic.
- **R-2 Certification coverage.** Bind the certification framework to each
  provider and record per-provider certification outcomes.
- **R-3 Results discipline.** Produce dedicated results artefacts per IC-5
  (execution record, equivalence matrix, certification report).
- **R-4 No new provider code.** ECOS-F:2:4 is a certification and reporting
  work unit; provider implementations are frozen as certified.

Excluded (unchanged from tranche scope): contract amendments, register
expansion, envelope changes, discovery/collections/relationships/understanding
capability domains (E2-R3, E2-R4).

---

## 3. Certification expectations (definition of done)

ECOS-F:2:4 is certified when:

1. The equivalence matrix covers all three pairs with `Pass()` outcomes.
2. Per-provider certification reports exist and pass.
3. The regeneration gate remains passing; no contract drift is introduced.
4. Build, vet and test verification pass.
5. Dedicated results artefacts are captured per IC-5 discipline.
6. The consolidated equivalence report is written to the tranche results
   directory and forms the closure evidence for the ECOS-F:2 tranche
   objective.

---

## 4. Harness entry points

```go
// Pairwise E2-R1 comparison between any two certified providers
report := harness.Compare(fsRun, pgRun)   // report.Pass() per E2-R1
```

```go
// Multi-baseline comparison (subject vs every certified baseline)
cross := harness.CrossProviderReport{Subject: "postgres", Comparisons: []harness.EquivalenceReport{...}}
cross.Pass()   // true iff every comparison passes
```

```sh
# CLI equivalents (each run provisions/disposes provider-owned state)
go run ./cmd/conformance -provider postgres -against filesystem,sqlite -report <path>
go run ./cmd/conformance -provider sqlite   -against filesystem        -report <path>
```

Provider-owned scratch state: filesystem/sqlite runs use harness scratch
roots; postgres runs provision ephemeral `lattice_cert_*` databases and drop
them after the run — all non-authoritative.

---

## 5. Pointers

- Equivalence standard: `docs/providers/equivalence-specification.md`
- Certified filesystem baseline: `internal/store/fs` + `docs/providers/filesystem.md`
- Certified SQLite provider: `internal/store/sqlite` + `docs/providers/sqlite.md`
- Certified PostgreSQL provider: `internal/store/postgres` + `docs/providers/postgres.md`
- Store surface contract: `internal/store`
- ECOS-F:1 certification framework: `internal/certify`, `cmd/certify`
- Conformance CLI (including multi-baseline `-against`): `cmd/conformance`

---

*ECOS-F:2:3 deliverable D-6 (Cross-Provider Certification Handoff Package).
Commissioning of ECOS-F:2:4 requires separate Authority direction (E2-R2
serial discipline).*
