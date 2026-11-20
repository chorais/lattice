# ECOS-F:2:3 Handoff — PostgreSQL Persistence Provider

| | |
|---|---|
| From | ECOS-F:2:2 — SQLite Persistence Provider (first portability proof) |
| To | ECOS-F:2:3 — PostgreSQL Persistence Provider |
| Tranche | ECOS-F:2 — Persistence Portability & Provider Validation |
| Basis | ECOS-F:2 charter §6; tranche rulings E2-R1..E2-R4; ECOS-F:2:2 execution record |

---

## 1. What ECOS-F:2:2 established

SQLite satisfies the same contract-derived persistence behaviour as the
certified filesystem baseline — corpus-wide, mechanically measured. The
persistence architecture has its **first portability proof**: equivalence is
not an architectural claim but a repeatable measurement.

Delivered artefacts:

```text
internal/store/sqlite           SQLite provider (schema v1, D-1/D-2)
internal/harness/equivalence.go EquivalenceReport / Compare (E2-R1 primitive)
cmd/conformance -against        cross-provider equivalence mode (D-3/D-4)
docs/providers/sqlite.md        provider behaviour documentation (D-5)
results/ECOS-F-2-2-sqlite-conformance.yaml       conformance run (11/11 PASS)
results/ECOS-F-2-2-equivalence-report.yaml       filesystem vs sqlite: agree
results/ECOS-F-2-2-certification-report.yaml     ECOS-F:1 framework PASS
```

Verification posture at handoff: build/vet/test PASS; sqlite conformance
11/11 PASS (1 accepted, 10 rejected, correct rule identities); equivalence
`filesystem vs sqlite: PASS — verdict, error class and rule identity agree
corpus-wide`; `cmd/certify` PASS (regeneration gate + ECOS-F:1 framework
intact).

---

## 2. What ECOS-F:2:3 shall implement

A PostgreSQL-backed persistence provider satisfying `store.Store`:

```go
Capabilities() store.Capabilities
Persist(doc []byte) (store.RecordRef, error)
Retrieve(ref store.RecordRef) ([]byte, error)
Exists(ref store.RecordRef) (bool, error)
```

Requirements (unchanged pattern from ECOS-F:2:2 R-1..R-5):

- **R-1 Contract consumption unchanged.** Consume the generated contract
  layer (types, validators, fixtures) exactly as delivered. No
  PostgreSQL-specific contract variants (E2-R1; ECOS-F:2:2-AC12 pattern).
- **R-2 ET-1 fail closed.** Every structural violation rejects with ET-1 and
  the same first rule identity the generated validator reports; absent
  records are ET-2 explicit degradation — never success-shaped.
- **R-3 Byte identity.** Retrieved documents are byte-for-byte identical to
  persisted documents (store documents as `bytea`; no re-encoding, no
  wall-clock columns — determinism discipline).
- **R-4 Registration name.** Register as `"postgres"` in `cmd/conformance`
  and the certification framework provider registry.
- **R-5 Opener seam conformance.** Expose an opener compatible with
  `harness.Opener` / `certify.Config.ProviderOpen`:
  `func(root string) (store.Store, error)`.

Schema guidance (mirror the SQLite provider's storage model, `internal/store/sqlite`):

- `records`-equivalent table keyed by `(class, id)` — contract class plus
  record identity (IR-1); `document` column holds exact bytes.
- Provider-owned, **non-authoritative** bookkeeping table (schema-meta
  pattern, IA-01 §12.1) carrying a schema version adopted-or-refused at
  open.
- Reference validation mirroring the baseline path-safety rules (empty
  components, separators, traversal shapes → ET-1).
- Duplicate `(class, id)` admission → ET-1 (IA-01 §9.3); retrieval
  revalidation (invalid stored records never returned).

Excluded (unchanged from tranche scope): contract amendments, register
expansion, envelope changes, discovery/collections/relationships/understanding
capability domains (E2-R3, E2-R4).

---

## 3. Certification expectations (definition of done)

ECOS-F:2:3 is certified when:

1. `go run ./cmd/conformance -provider postgres` executes the full generated
   fixture corpus and passes (11/11 — 1 accepted, 10 rejected with correct
   rule identities).
2. `harness.Compare(filesystemRun, postgresRun)` holds corpus-wide: identical
   verdict, error class and rule identity for every fixture (E2-R1). The
   `-against` equivalence mode exists for exactly this measurement.
3. The certification framework passes with `Config.ProviderOpen` bound to the
   PostgreSQL opener.
4. The regeneration gate remains passing; no contract drift is introduced.
5. Build, vet and test verification pass.
6. Dedicated results artefacts are captured per IC-5 discipline.
7. Cross-provider equivalence evidence is recorded against the filesystem
   baseline (and, per charter §6 sequence, feeding ECOS-F:2:4 cross-provider
   certification).

Test strata per the ECOS-F:2:2 Addendum A pattern (T-1 unit, T-2 integration
against a real PostgreSQL backend, T-3 golden against the generated index,
T-4 dark/adversarial, T-5 conformance, T-6 equivalence) apply to the
implemented surface; absence of a category must be justified in the
execution record.

---

## 4. Harness entry points

```go
// Full corpus run against the PostgreSQL provider
corpus := harness.Corpus{
    FixturesDir: filepath.Join(repoRoot, "tests", "fixtures", "generated"),
    IndexPath:   filepath.Join(repoRoot, "tests", "fixtures", "generated", "index_gen.yaml"),
}
run, err := harness.RunCorpus(corpus, "postgres", postgresOpener)
```

```go
// Cross-provider equivalence against the certified filesystem baseline
report := harness.Compare(filesystemRun, postgresRun)   // report.Pass() per E2-R1
```

```go
// Certification framework, provider-parameterised
cfg := certify.DefaultConfig(repoRoot)
cfg.ProviderOpen = postgresOpener
report, err := certify.Run(cfg)
```

Scratch roots passed to the opener are certification scratch space only —
never authoritative record storage.

---

## 5. Pointers

- Equivalence standard: `docs/providers/equivalence-specification.md`
- Certified filesystem baseline: `internal/store/fs`
- Reference portability implementation (follow its storage model and error
  classification): `internal/store/sqlite` + `docs/providers/sqlite.md`
- Store surface contract: `internal/store`
- ECOS-F:1 certification framework: `internal/certify`, `cmd/certify`
- Conformance CLI (including `-against` equivalence mode): `cmd/conformance`

---

*ECOS-F:2:2 deliverable D-6 (PostgreSQL Handoff Package). Commissioning of
ECOS-F:2:3 requires separate Authority direction (E2-R2 serial discipline).*
