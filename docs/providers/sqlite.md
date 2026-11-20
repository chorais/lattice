# SQLite Persistence Provider — Behaviour Documentation

**ECOS-F:2:2 D-5.** Second operational Lattice storage provider and the
first portability proof of the persistence architecture (ECOS-F:2 —
Persistence Portability & Provider Validation). Implementation:
`internal/store/sqlite` (package `sqlite`). Shared provider pattern and
error classification: `internal/store` (package `store`). Reference
baseline: `internal/store/fs` (WP-05 filesystem provider, ECOS-F:2:1
certified).

---

## 1. Purpose and Architectural Position

The provider's purpose is not merely to persist records in SQLite. It
demonstrates that the persistence abstraction remains valid when the
underlying storage technology changes: the same generated contracts,
validators and fixtures govern SQLite behaviour exactly as they govern the
filesystem baseline, with no SQLite-specific contract interpretation
(ECOS-F:2:2-AC12; tranche ruling E2-R1). Equivalence with the certified
filesystem baseline is corpus-wide and mechanically measured (§7).

## 2. Storage Layout and Schema (D-2)

```text
<root>/
  records.db                     # the provider database (SQLite, WAL mode)
```

Schema (schema version 1, recorded in `schema_meta`):

```sql
schema_meta(key TEXT PRIMARY KEY, value TEXT NOT NULL)   -- provider-owned,
                                                         -- non-authoritative
records(class TEXT NOT NULL, id TEXT NOT NULL,
        document BLOB NOT NULL,
        PRIMARY KEY (class, id))                         -- authoritative
```

- `records` is **authoritative**: the `document` column holds the exact
  persisted bytes (IA-01 inline storage class, §6.2). Deleting the row
  destroys the record; nothing else does.
- `schema_meta` is derived/operational bookkeeping and is never
  authoritative (IA-01 §12.1 derived-never-authoritative discipline).
- The primary key is `(class, id)` — contract class plus record identity
  (IR-1 identity). The reference mapping mirrors the filesystem baseline's
  path mapping: empty components or identity shapes that cannot be storage
  keys (`/`, `\`, `..`, leading `.`) are ET-1 structural failures.
- **No wall-clock columns.** Record content is exactly what the contract
  layer admitted, nothing more — the determinism discipline established in
  ECOS-F:1 (TA-04 D-2). Byte identity of the persist→retrieve round trip is
  a conformance requirement (E2-R1 measured surface), so no normalisation,
  re-encoding or annotation of documents takes place.
- Layout/schema version: `Provider.SchemaVersion()` (currently 1). `Open`
  adopts an existing database only when the recorded version matches; a
  schema change that breaks existing stores must increment it.

## 3. Persistence API and Retrieval API

```go
store.Store interface                    // internal/store
  Capabilities() Capabilities
  Persist(document []byte) (RecordRef, error)
  Retrieve(ref RecordRef) ([]byte, error)
  Exists(ref RecordRef) (bool, error)

sqlite.Provider
  Open(root string) (*Provider, error)   // <root>/records.db; WAL; one connection
  Close() error
  SchemaVersion() int
```

- `Persist` is the **raw path** (the only path): it validates the document
  against the generated contract layer and, only if conformant, extracts the
  envelope identity (`store.ParseEnvelope`) and inserts the record keyed by
  `(class, id)`. The class comes from the document's `type` envelope field —
  no per-class provider logic, and no SQLite-specific contract variant.
- `Retrieve` returns the **exact persisted bytes** (byte identity, E2-R1
  surface 2.4).
- `Exists` reports presence only, without validation — presence is a
  resolution concern, not a conformance concern (mirroring the baseline).
- Driver: `modernc.org/sqlite` (pure Go, no cgo), registered as `"sqlite"`;
  journal mode WAL; a single connection (`SetMaxOpenConns(1)`) — the provider
  surface is single-record atomic, and one connection avoids SQLITE_BUSY
  contention.

## 4. Validation Model

Admission and retrieval both validate through the generated layer-1
validator (`gen.ValidateLatticeDocument`) — the **only** validation
authority. The provider adds no semantic rules of its own (ADR-0140 D-5:
Schema is not Governance; IA-01 §5.2: silent adaptation prohibited).

```text
Admission:   validate → extract envelope identity → check (class, id) free → insert
Retrieval:   read → validate → return bytes
```

Retrieval revalidation means a stored record that no longer conforms is
**never returned** — drift is caught, not silent.

## 5. Error Classification — ET-1 / ET-2

Every provider error is a `store.Error` carrying a class:

| Condition | Class | Meaning |
|-----------|-------|---------|
| Document fails contract validation at admission | **ET-1** (`E-*` rule attached — first violation) | fail closed; nothing written |
| Envelope/identity extraction fails | **ET-1** | fail closed |
| Record already exists (duplicate `(class, id)`) | **ET-1** | no silent overwrite (IA-01 §9.3) |
| Empty root / open or schema failure | **ET-1** | operation did not complete |
| Unsafe record reference component | **ET-1** | fail closed |
| Stored record fails validation on retrieval | **ET-1** | corrupt records are never returned |
| SQL read/insert/query failure | **ET-1** | operation did not complete |
| Record absent on retrieval | **ET-2** | explicit degradation; type-distinguishable; payload is nil |

No ET-2 path returns a success-shaped result: absence returns
`(nil, ET-2 error)`, and every ET-1 rejection leaves the store unchanged.

## 6. Atomicity, Durability and Capabilities

- Persist is atomic per record (single `INSERT`, IA-01 §10.1). Multi-record
  transactions are not supported and are declared false: the engine supports
  transactions, but the **provider surface** is single-record atomic only
  (IA-01 §10.2 not exposed) — matching the filesystem baseline's declared
  surface so equivalence comparison is not confused by capability drift.
- `Capabilities()` declares all extended capabilities false (snapshots,
  backup, restore, replication, externalised storage, sharding, compression,
  encryption, optimistic concurrency) — honest declaration per IA-01 §14,
  never implication.

## 7. Certification and Equivalence

- Full corpus execution: `go run ./cmd/conformance -provider sqlite`
  (11/11 PASS — 1 accepted, 10 rejected, all ET-1 with correct rule
  identities).
- Cross-provider equivalence (E2-R1):
  `go run ./cmd/conformance -provider sqlite -against filesystem`
  — verdict, error class and rule identity agree corpus-wide with the
  certified filesystem baseline (`harness.Compare` /
  `EquivalenceReport.Pass()`).
- Test strata (Addendum A T-1..T-6) live in
  `internal/store/sqlite/sqlite_test.go`: unit, integration (including
  close → reopen → byte-identical retrieve), golden (generated-index
  expectations), dark (storage-level corruption/tamper/injection), conformance
  (harness vs real SQLite) and equivalence tests.
- ECOS-F:1 certification framework passes with the provider bound through
  `certify.Config.ProviderOpen` / the `certify` provider registry.

## 8. Known Limitations

1. **Identifier format.** The provider accepts any non-empty `Id` string the
   contract layer admits; enforcing ULID format here would be a provider-side
   contract extension (prohibited — no provider-specific contract variants).
2. **IA-01 Record Envelope deferred** — unchanged from the filesystem
   baseline; identity stability (identity = the record's `Id`, independent of
   storage location) is honoured via the `(class, id)` key.
3. **No index.** `Exists`/`Retrieve` by identity are the only resolution
   surfaces; ordering/pagination (IA-01 §8) is not implemented.
4. **Single node.** No sharding, replication, snapshots, backup, restore,
   compression or encryption — all declared false in `Capabilities`.
5. **No update/delete API.** Scope is create/read only; duplicate admission
   fails closed.
6. **Schema versioning is provider-owned.** `schema_meta.schema_version` is
   a migration seam, not a record-attribute system; no migration machinery
   exists beyond adopt-or-refuse-at-open.
