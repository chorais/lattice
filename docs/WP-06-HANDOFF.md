# WP-06 Handoff Package

**From:** WP-05 — Filesystem Persistence Provider
**To:** WP-06 — Assertion Persistence Path
**Status:** WP-05 complete; handoff produced per WP-05 D-10.

---

## What WP-06 consumes

### 1. Provider surface

- Interface: `internal/store` — `store.Store` (`Persist`, `Retrieve`,
  `Exists`, `Capabilities`), `store.RecordRef`, `store.Capabilities`.
- Implementation: `internal/store/fs` — `fs.Open(root)`, raw path
  `Persist(document []byte)`, typed path
  `PersistAssertion(a gen.Assertion, revision int)`.
- Capabilities are declared, not implied (IA-01 §14): single-node, inline,
  atomic single-record operations only.

### 2. Error classification (binding)

- `store.Error{Class, Op, Rule, Field, Detail}`; helpers
  `store.IsET1 / store.IsET2 / store.ViolationRule`.
- **ET-1** (fail closed): validation rejection at admission or retrieval
  (with the `E-*` rule), duplicate identity, unsafe reference, I/O failure.
- **ET-2** (explicit degradation): record absent. Payload nil; never
  success-shaped.
- WP-06 must preserve this taxonomy when building the assertion persistence
  path on top; no degradation may be returned as success.

### 3. Storage contract

- Layout: `<root>/records/<Class>/<Id>.yaml` (authoritative documents);
  `<root>/provider/` (non-authoritative, reserved). Layout version 1 —
  `fs.Provider.LayoutVersion()`.
- Persist → retrieve is byte-identical (deterministic).
- Duplicates fail closed (IA-01 §9.3); no update/delete API exists in WP-05.

### 4. Validation authority (unchanged)

- `gen.ValidateLatticeDocument` remains the **only** validation authority.
  WP-06 must not add provider-level semantic rules (AC-19 carries forward).
- Identifier format (ULID, IA-01 §2.2) was deliberately **not** gated in
  WP-05 (would be a provider-side contract extension). If WP-06's
  assertion persistence path enforces ULID admission, that decision belongs
  to the path layer and should be surfaced in the WP-06 record.

### 5. Deferred items surfaced by WP-05 (owned, not lapsed)

| Item | Disposition |
|------|-------------|
| IA-01 Record Envelope (RecordVersion, LifecycleState, StorageClass, timestamps) | deferred beyond WP-05; WP-06 may need RecordVersion for update semantics |
| ULID admission policy | WP-06 decision surface |
| Ordering / pagination (IA-01 §8) | not implemented; directory listing only |
| Update / delete operations | not implemented; duplicate admission fails closed |
| Multi-record transactions (IA-01 §10.2) | not supported, declared false |

## Verification performed at WP-05

- `go build ./...`, `go vet ./...`, `go test ./...` — all pass.
- Regeneration gate passes empty (WP-04 artefacts unchanged — WP-05-AC18).
- Full generated fixture corpus executed against the provider:
  positive fixture admitted + byte-identical round trip + retrieval
  validation; all 10 negative fixtures rejected ET-1 with their contracted
  rule; absent record retrieval is ET-2; duplicate persist fails ET-1;
  corrupt stored record fails closed with `E-UNKNOWN-FIELD`.

## Provider behaviour documentation

- `docs/providers/filesystem.md` — layout, APIs, validation model, ET-1/ET-2
  mapping, atomicity, determinism, known limitations.
