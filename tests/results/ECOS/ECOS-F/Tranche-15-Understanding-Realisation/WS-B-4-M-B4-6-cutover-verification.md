# ECOS-F:15 · WS-B-4 · M-B4-6 Runtime Cutover Complete — Cutover Verification

Authority reference: AUTHORITY-ECOS-F-15-WS-B-4-COMMISSION-01 (§4 WS-B-4-D7 /
IMP-D7, §5 RAT-B4-7, §6) · ADDENDUM-01 (§2 IMP-D7 required outputs: migration
checks, runtime checks, regression tests; §3 M-B4-6; §4 B4-E2E-7; §5 sign-off
criteria) · M-B4-5 DISPOSITION-01 (next authorised activity).

## Scope executed

The placeholder identity `fa-understanding-event-000` (DP-UE-E) is retired
from every active execution path; engram operation is bound to real
Understanding Event references (DP-UE-F: no Understanding Event = no Engram).

### 1. Legacy craft-path retirement (`internal/operator/craft.go`)

The operator engram craft path was the last runtime emission point of the
placeholder. Post-cutover:

- `CreateRequest.UnderstandingEvent` carries the engram's Understanding Event
  reference. It is **mandatory for engram craft**: an empty reference is
  refused disclosing DP-UE-F; the retired placeholder identity is refused
  explicitly disclosing DP-UE-E. Other families ignore the field.
- `craftObject` (engram branch) emits `ref("FA-UNDERSTANDING-EVENT",
  r.UnderstandingEvent)` — the caller-supplied real identity, never a
  craft-time default.
- The `fa-perspective-000` / `fa-assertion-000` fallbacks are **retained**:
  they are reference-lattice placeholders of the certified positive corpus
  (reference existence is not an admission concern), not the retired event
  placeholder. DP-UE-E/DP-UE-F do not bind them.

### 2. Tombstone provenance (`internal/operator/session.go`)

`CraftTombstone` gained an event-reference parameter. `Session.Retire`
extracts the target record's own recorded Understanding Event reference from
the stored document (`understandingEventOf`; shape-tolerant — mapping
`target_class`/`identifier` or generated scalar rendering) and the tombstone
carries that same real reference. Retirement therefore preserves the
retired record's event provenance: never fabricated, never the placeholder.
Non-engram retirement is unchanged.

### 3. CLI surface (`cmd/lattice/lifecycle.go`)

`lattice engram create|update` gained the required `--event` flag, wired into
both craft requests.

### 4. Runtime checks (`internal/understandingevent`)

The placeholder prohibition already enforced since M-B4-2 (construction
`NewEvent`/`ValidateConstruction`; addressing `Resolve`/`Query`/`Enumerate`
via the shared ref guard; `ReplayPrepare`/`ReplayLoad`) is completed with one
new runtime check: `SignalEnvelopes` now refuses a placeholder-carrier
before any stimulus envelope is projected — the placeholder cannot reach the
Stimulus Surface through any path, including hand-built record structs.

## Regression tests

`internal/understandingevent/cutover_test.go`:

- `TestMB46CutoverPlaceholderRefusalSweep` — typed ET-1 refusal on every
  surface: construction, validation, persist, resolve, query, replay-prepare,
  replay-load, replay-record, signal-projection.
- `TestMB46ExclusiveRealEventOperation` — a real event identity flows
  exclusively through create → persist → resolve → query → replay load →
  replay record → provenance → signal projection; every downstream identity
  stamp (record ref, resolved record, replay inputs, provenance, stimulus
  envelopes) carries the real id; the event estate enumerates only real
  identities.
- `TestMB46NoPlaceholderEmissionFromRealPath` — real-event replay paths
  never surface the placeholder.

`internal/operator/cutover_test.go`:

- `TestMB46EngramCraftRequiresRealUnderstandingEvent` — absent reference
  refused (DP-UE-F disclosed, nothing persisted); placeholder refused
  (DP-UE-E disclosed, nothing persisted); real reference accepted and the
  stored document carries `FA-UNDERSTANDING-EVENT/<real id>`.
- `TestMB46EngramTombstoneCarriesRealEventReference` — retirement executes
  no legacy emission: the tombstone carries the retired record's own real
  event reference; non-engram retirement (perspective) unaffected.

## Verification

- `go test -race ./internal/understandingevent/ ./internal/stimulus/
  ./internal/operator/` — PASS.
- `go test ./...` — **38 packages ALL GREEN** (filesystem · SQLite ·
  PostgreSQL end-to-end included; PostgreSQL executed against the
  maintenance server).
- `go run ./cmd/registergen -verify` — **PASS (empty diff)**; no register or
  contract edits were made in M-B4-6.

## Disclosed postures

1. **Generated engram contract fixtures** (`tests/fixtures/generated/
   fa-engram-*.yaml`) carry reference identifiers synthesised by the
   registergen fixture generator under its generic convention
   `kebab(targetClass) + "-000"` — the same convention that produces
   `fa-perspective-000`, `asrt-evidence-000`, `engram-000`. These are
   synthetic validation-corpus identities, not runtime placeholders; the
   convention is generator-owned, changing it would regenerate the certified
   fixture corpus and was not commissioned in WS-B-4. Runtime sources contain
   the placeholder identity only inside `internal/understandingevent` as the
   named prohibition constant and its doctrine documentation.
2. **Tombstone provenance**: a tombstone retires an existing record and
   carries that record's own recorded event reference. A record persisted
   before the cutover keeps its recorded provenance — history is never
   rewritten; new tombstones cannot introduce the placeholder because new
   records cannot carry it.
3. **Legacy-estate migration**: estates containing pre-cutover engrams whose
   stored event reference is the placeholder keep it on retrieval and
   retirement (provenance preservation); no data migration was commissioned
   (M-B4-6 required outputs are migration *checks* — the refusal sweep is
   the check; a migration pass would be a separate Authority act).
4. **CLI breaking change**: `lattice engram create|update` without `--event`
   now fails. This is the commissioned posture (no anonymous Engram);
   the golden and equivalence CLI tests were updated accordingly.
5. **No register, contract or digest change**: verify gate empty-diff;
   DP-UE-A..G, ACM-1..6, REQ-9-08, idempotency and replay identity untouched
   (PR-1 preserved).

## Sign-off

- Technical: contract implemented (prior milestones); all acceptance tests
  pass; provider verification passes (38 packages); replay verification
  passes (M-B4-5); **no placeholder references remain in runtime paths**;
  all negative tests pass.
- Runtime: DG-03 fully implemented; DG-08 fully honoured; DG-10 stage
  ownership satisfied (RS-2, RS-12 operational; standing note: record-surface
  operational); RS-2 operational; RS-12 operational.
- Governance: no semantic drift; no doctrine violations; DP-UE-A..G
  satisfied; audit evidence complete; traceability complete.
