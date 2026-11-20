# Filesystem Persistence Provider — Behaviour Documentation

**WP-05 D-1/D-2/D-9.** First operational Lattice storage provider.
Implementation: `internal/store/fs` (package `fs`). Shared provider pattern
and error classification: `internal/store` (package `store`).

---

## 1. Filesystem Layout (D-2)

```text
<root>/
  records/                       # authoritative contract-envelope documents
    FA-ASSERTION/
      <RecordId>.yaml            # one document per record, byte-preserved
  provider/                      # provider-owned, NON-authoritative data
                                 # (reserved in WP-05; currently empty)
```

- `records/` is **authoritative**: the document file itself is the record
  (IA-01 inline storage class, §6.2). Deleting a file destroys the record;
  nothing else does.
- `provider/` is derived or operational and is never authoritative
  (IA-01 §12.1 derived-never-authoritative discipline).
- No index exists in WP-05. IA-01 §12 makes indexes derived and rebuildable
  from authoritative records; the filesystem provider needs none for the
  first milestone. Future indexes (RecordType is implicit in the directory
  name) remain derived artefacts.
- Layout version: `Provider.LayoutVersion()` (currently 1). A layout change
  that breaks existing stores must increment it.

## 2. Persistence API (D-3) and Retrieval API (D-4)

```go
store.Store interface                    // internal/store
  Capabilities() Capabilities
  Persist(document []byte) (RecordRef, error)
  Retrieve(ref RecordRef) ([]byte, error)
  Exists(ref RecordRef) (bool, error)

fs.Provider
  Open(root string) (*Provider, error)
  PersistAssertion(a gen.Assertion, revision int) (RecordRef, error)   // typed path
```

- `Persist` is the **raw path**: it accepts any contract-envelope document,
  validates it against the generated contract layer, and persists it. The
  class comes from the document's `type` envelope field — no per-class
  provider logic.
- `PersistAssertion` is the **typed path**: it renders the generated
  `gen.Assertion` value into a canonical envelope document (contract field
  order, canonical YAML tags) and persists it through the same validated raw
  path. The revision argument is the Canonical Contract Register revision in
  force — callers source it from the Register, never invent it.
- `Retrieve` returns the **exact persisted bytes** (deterministic, SC-4).

## 3. Validation Model (D-5)

Admission and retrieval both validate through the generated layer-1
validator (`gen.ValidateLatticeDocument`) — the **only** validation
authority. The provider adds no semantic rules of its own (AC-2: consumes
generated artefacts without modification; AC-19: no provider-specific
contract variant; ADR-0140 D-5: Schema is not Governance).

```text
Admission:   validate → extract envelope identity → atomic write
Retrieval:   read → validate → return bytes
```

Normalisation in the typed path is rendering only: nil maps/slices render as
empty containers ("present at admission, may be empty" — ADR-0116 D-3). No
content is ever injected, defaulted or adapted (IA-01 §5.2: silent adaptation
prohibited).

## 4. Error Classification (D-6) — ET-1 / ET-2

Every provider error is a `store.Error` carrying a class (WP-02 §5; ACA-10
D-4/D-5/D-6):

| Condition | Class | Meaning |
|-----------|-------|---------|
| Document fails contract validation at admission | **ET-1** (`E-*` rule attached) | fail closed; nothing written |
| Envelope/identity extraction fails | **ET-1** | fail closed |
| Record already exists (duplicate `Id`) | **ET-1** | no silent overwrite (IA-01 §9.3) |
| Unsafe record reference (path traversal) | **ET-1** | fail closed |
| Stored record fails validation on retrieval | **ET-1** | corrupt records are never returned (AC-5, AC-9) |
| Atomic write / read I/O failure | **ET-1** | operation did not complete |
| Record absent on retrieval | **ET-2** | explicit degradation; type-distinguishable; payload is nil (AC-10) |

AC-9/AC-10 compliance: **no ET-2 path returns a success-shaped result** —
absence returns `(nil, ET-2 error)`; every ET-1 rejection leaves the store
unchanged.

## 5. Atomicity and Durability

- Writes are atomic per record: temp file in the target directory + rename
  (IA-01 §10.1 atomic create).
- Multi-record transactions are **not** supported and are declared false
  (IA-01 §10.2; `Capabilities`).
- Optimistic concurrency (IA-01 §9.3 version-conflict machinery) is deferred
  with the IA-01 Record Envelope (see §7): duplicates fail closed, and no
  update path exists in WP-05.

## 6. Determinism (SC-4)

Persist → retrieve is byte-identical. Documents are stored exactly as
validated; the provider performs no reformatting on the raw path.

## 7. Known Limitations (D-9)

1. **Identifier format.** The provider accepts any non-empty `Id` string the
   contract layer admits. IA-01 §2.2 mandates ULIDs; enforcing identifier
   format here would be a provider-side contract extension (AC-19 prohibits
   provider-specific contract variants). ULID discipline is an implementation
   concern for WP-06+ admission policy, not a WP-05 gate.
2. **IA-01 Record Envelope deferred.** IA-01 §4.1 defines a universal Record
   Envelope (RecordVersion, LifecycleState, StorageClass, CreatedAt,
   LastModifiedAt). WP-05 persists the WP-04 contract envelope document
   (contracted scope: directive A-7). The full Record Envelope is deferred to
   a later work package; identity stability (IA-01 §2.1/§2.3) is already
   honoured (identity = the record's `Id`, independent of location).
3. **No index.** Directory-per-class listing is the only discovery surface;
   ordering/pagination (IA-01 §8) is not implemented.
4. **Single node.** No sharding, replication, snapshots, backup, restore,
   compression or encryption — all declared false in `Capabilities`.
5. **No update/delete API.** WP-05 scope is create/read only. Duplicate
   admission fails closed.
6. **Trailing whitespace caveat.** The raw path stores the exact validated
   bytes; callers producing documents by hand must keep D-7 posture (the
   validator re-checks on retrieval, so drift is caught, not silent).
