# PostgreSQL Persistence Provider — Behaviour Documentation

**ECOS-F:2:3 D-5.** Third operational Lattice storage provider and the
second portability proof of the persistence architecture (ECOS-F:2 —
Persistence Portability & Provider Validation). Implementation:
`internal/store/postgres` (package `postgres`). Shared provider pattern and
error classification: `internal/store` (package `store`). Reference
baselines: `internal/store/fs` (WP-05 filesystem provider, ECOS-F:2:1
certified) and `internal/store/sqlite` (ECOS-F:2:2 certified).

---

## 1. Purpose and Architectural Position

The provider's purpose is not merely to persist records in PostgreSQL. It
demonstrates that the persistence architecture remains valid when moved to a
network-capable relational persistence engine: the same generated contracts,
validators and fixtures govern PostgreSQL behaviour exactly as they govern
the filesystem baseline and the SQLite provider, with no PostgreSQL-specific
contract interpretation (ECOS-F:2:3-AC14; tranche ruling E2-R1). Equivalence
with both certified baselines is corpus-wide and mechanically measured (§7).

Unlike the file-based providers, the storage location of this provider is a
**database, not a directory**: `Open` takes a PostgreSQL connection string,
and the provider root is that connection string. Location-independence of
identity (IA-01 §2.1) is unaffected — identity remains `(class, id)` from
the contract envelope, independent of where the bytes live.

## 2. Storage Layout and Schema (D-2)

The provider owns one PostgreSQL database per store. Schema (schema version
1, recorded in `schema_meta`):

```sql
schema_meta(key TEXT PRIMARY KEY, value TEXT NOT NULL)   -- provider-owned,
                                                         -- non-authoritative
records(class TEXT NOT NULL, id TEXT NOT NULL,
        document BYTEA NOT NULL,
        PRIMARY KEY (class, id))                         -- authoritative
```

- `records` is **authoritative**: the `document` column holds the exact
  persisted bytes as `BYTEA` (IA-01 inline storage class, §6.2). Deleting
  the row destroys the record; nothing else does.
- `schema_meta` is derived/operational bookkeeping and is never
  authoritative (IA-01 §12.1 derived-never-authoritative discipline).
- The primary key is `(class, id)` — contract class plus record identity
  (IR-1 identity). The reference mapping mirrors the file-based providers:
  empty components or identity shapes that cannot be storage keys
  (`/`, `\`, `..`, leading `.`) are ET-1 structural failures.
- **No wall-clock columns.** Record content is exactly what the contract
  layer admitted, nothing more — the determinism discipline established in
  ECOS-F:1 (TA-04 D-2). Byte identity of the persist→retrieve round trip is
  a conformance requirement (E2-R1 measured surface), so no normalisation,
  re-encoding or annotation of documents takes place. `BYTEA` round-trips
  `[]byte` exactly.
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

postgres.Provider
  Open(dsn string) (*Provider, error)    // adopts/initialises one database
  Close() error
  SchemaVersion() int
```

- `Persist` is the **raw path** (the only path): it validates the document
  against the generated contract layer and, only if conformant, extracts the
  envelope identity (`store.ParseEnvelope`) and inserts the record keyed by
  `(class, id)`. The class comes from the document's `type` envelope field —
  no per-class provider logic, and no PostgreSQL-specific contract variant.
- `Retrieve` returns the **exact persisted bytes** (byte identity, E2-R1
  surface 2.4).
- `Exists` reports presence only, without validation — presence is a
  resolution concern, not a conformance concern (mirroring the baselines).
- Driver: `github.com/jackc/pgx/v5` (pure Go), registered as `"pgx"`.
  Connection strings are parsed with `pgx.ParseConfig`; `stdlib.RegisterConnConfig`
  binds a parsed config to a driver DSN — `sql.Open("pgx", registered)` is
  the supported pattern (`sql.OpenDB` on a raw `*pgx.ConnConfig` does not
  satisfy `driver.Connector` and is not used).

## 4. Provider-Owned Certification Database Lifecycle (AC3 / AC29)

The ECOS-F:2:3 Technical Environment Note requires provider-owned,
reproducible, disposable, non-authoritative test databases. The provider
exposes a first-class lifecycle for this:

```go
Provision(baseDSN, name string) (*Provider, error)
  // CREATE DATABASE name (from the maintenance connection), connect, apply
  // schema. name must be a safe identifier with the lattice_cert_ prefix.

ProvisionEphemeral(baseDSN string) (*Provider, string, error)
  // Provision with a crypto/rand-generated name (lattice_cert_<16 hex>).

DropDatabase(baseDSN, name string) error
  // DROP DATABASE IF EXISTS name WITH (FORCE) — terminates remaining
  // connections (PostgreSQL 13+).
```

- The maintenance connection comes from the environment variable
  `LATTICE_PG_BASE_DSN`, defaulting to
  `postgres://127.0.0.1:5432/postgres?sslmode=disable` (a plain local
  installation with trust auth; maintenance database `postgres`).
- Database names are enforced safe: `lattice_cert_` prefix, no quotes,
  semicolons, backslashes or whitespace (`checkDBName` → ET-1 otherwise).
  Provisioned databases are **disposable and non-authoritative**: they are
  never an implicit dependency for future execution.
- Reproducing the certification environment from an empty local PostgreSQL
  install (macOS, Homebrew `postgresql@15`):

```sh
/opt/homebrew/opt/postgresql@15/bin/initdb -D /opt/homebrew/var/postgresql@15
/opt/homebrew/opt/postgresql@15/bin/pg_ctl \
  -D /opt/homebrew/var/postgresql@15 \
  -l /opt/homebrew/var/log/postgresql@15-test.log start
/opt/homebrew/opt/postgresql@15/bin/pg_isready -h 127.0.0.1 -p 5432
# ... run the suite / harness ...
/opt/homebrew/opt/postgresql@15/bin/pg_ctl -D /opt/homebrew/var/postgresql@15 stop
```

  Any other PostgreSQL 13+ installation reachable at the maintenance DSN
  (or at `LATTICE_PG_BASE_DSN`) works unchanged. When no server is
  reachable, `internal/store/postgres` tests **skip with a directive**
  rather than fail — the standard repository test run remains green
  (ECOS-F:2:3-AC27); certification evidence must be captured against a live
  server.

## 5. Validation Model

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

## 6. Error Classification — ET-1 / ET-2

Every provider error is a `store.Error` carrying a class:

| Condition | Class | Meaning |
|-----------|-------|---------|
| Document fails contract validation at admission | **ET-1** (`E-*` rule attached — first violation) | fail closed; nothing written |
| Envelope/identity extraction fails | **ET-1** | fail closed |
| Record already exists (duplicate `(class, id)`) | **ET-1** | no silent overwrite (IA-01 §9.3) |
| Empty DSN / open, schema or version-mismatch failure | **ET-1** | operation did not complete |
| Unsafe record reference component | **ET-1** | fail closed |
| Stored record fails validation on retrieval | **ET-1** | corrupt records are never returned |
| SQL create/connect/read/insert/query failure | **ET-1** | operation did not complete |
| Unsafe certification database name | **ET-1** | provider-owned names only |
| Record absent on retrieval | **ET-2** | explicit degradation; type-distinguishable; payload is nil |

No ET-2 path returns a success-shaped result: absence returns
`(nil, ET-2 error)`, and every ET-1 rejection leaves the store unchanged.

## 7. Atomicity, Durability and Capabilities

- Persist is atomic per record (single `INSERT`, IA-01 §10.1). Multi-record
  transactions are not supported and are declared false: the engine supports
  transactions, but the **provider surface** is single-record atomic only
  (IA-01 §10.2 not exposed) — matching the filesystem and SQLite providers'
  declared surface so equivalence comparison is not confused by capability
  drift.
- `Capabilities()` declares all extended capabilities false (snapshots,
  backup, restore, replication, externalised storage, sharding, compression,
  encryption, optimistic concurrency) — honest declaration per IA-01 §14,
  never implication.

## 8. Certification and Equivalence

- Full corpus execution: `go run ./cmd/conformance -provider postgres`
  (11/11 PASS — 1 accepted, 10 rejected, all ET-1 with correct rule
  identities). Each run provisions a fresh ephemeral certification database
  and drops it after the run (§4).
- Cross-provider equivalence (E2-R1), multi-baseline:
  `go run ./cmd/conformance -provider postgres -against filesystem,sqlite`
  — verdict, error class and rule identity agree corpus-wide with both
  certified baselines (`harness.Compare` /
  `harness.CrossProviderReport.Pass()`; ECOS-F:2:3-AC12/AC13).
- Test strata (Addendum A pattern T-1..T-6) live in
  `internal/store/postgres/postgres_test.go`: unit, integration (including
  close → reopen via rebuilt DSN → byte-identical retrieve), golden
  (generated-index expectations), dark (storage-level corruption, identity
  tamper, direct invalid-document injection via SQL), conformance (harness
  vs a real PostgreSQL database) and equivalence tests (both certified
  baseline pairs).
- ECOS-F:1 certification framework passes with the provider bound through
  `certify.Config.ProviderOpen` / the `certify` provider registry.

## 9. Known Limitations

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
7. **No connection-pool tuning.** `database/sql` defaults apply; the provider
   surface is single-record atomic and does not expose transaction or
   batch behaviour.
