# Address-Resolution Investigation — Reproduction Sequence (EV-5, 2026-12-09)

Finding investigated during EV-5: `lookup`/`query`/`export` on
`assertion://asrt-positive-002` resolve to the record
`FA-ASSERTION/asrt-positive-003`, and `lookup asrt` discloses the 003 row
twice. Investigation performed read-only against evidence estates and
throwaway /tmp estates; no evidence estate was mutated.

## Step 1 — Live estate (postgres lrv2_ouv1_estate)

`lookup asrt` → rows: `001→001`, `003→003`, `003→003`; the 002 address
resolves to tip 003. Captured: `pg-lookup-asrt.txt`.
`query assertion://asrt-positive-002` → `ref=FA-ASSERTION/asrt-positive-003`.
`verify` discloses the succession explicitly: "chain located
FA-ASSERTION/asrt-positive-002 … tip FA-ASSERTION/asrt-positive-003",
resolve-twice determinism PASS. Captured: `pg-verify-002.txt`.

## Step 2 — OUV-1 control estate (fs, contains 001+002 only, no 003)

`lookup asrt` → `001→001`, `002→002` — CORRECT. Captured:
`ouv1-fs-lookup-asrt.txt`. Conclusion: the condition does not predate OUV-2;
it arises when a record declaring a `Supersedes` edge to an existing estate
record is persisted.

## Step 3 — Minimal reproduction (throwaway /tmp/addr-repro fs estate)

- persist 001 → lookup: `001→001` correct
- persist 002 → lookup: `001→001`, `002→002` correct
- persist 003 (fixture declares `Supersedes: asrt-positive-002`) → lookup:
  `001→001`, `003→003`, `003→003` — the 002 row is no longer disclosed and
  the 002 address resolves to tip 003. Deterministically reproduced.

Variant B (persist 001 then 003, no 002) → lookup correct (`001→001`,
`003→003`). The condition is specific to persisting a record whose
`Supersedes` edge targets an existing estate record.

## Step 4 — Root cause (source read, internal/repository/chains.go)

- `Persist` and `Supersede` share one admission path
  (internal/assertion/path.go: both call `p.persist(a)` →
  `p.store.Persist(data)`); the repository graph derives chain succession
  from each document's declared `Supersedes` reference at read time.
- `CurrentOf(ref)` (chains.go L197) returns the chain **tip** containing
  `ref` (UPS-7): for `asrt-positive-002` the successor spine reaches 003.
- `LookupAddresses` (internal/addressing/objectmodel.go L130) walks every
  class ref and discloses `CurrentOf` per ref, so a two-length chain lists
  its tip twice (001, 003, 003) — a disclosure-level artifact, not a second
  record.

## Step 5 — Classification

EXPLAINED OPERATIONAL BEHAVIOUR, not a stop condition:

- The address `assertion://asrt-positive-002` names a chain identity; under
  the machinery's UPS-7 chain doctrine its resolution returns the chain's
  current record. Attributable to accepted Tranche-15 machinery (UPS-7
  current-record resolution; TA-05 supersession discipline: admitted
  assertions are immutable; an update is a NEW record whose Supersedes
  reference binds the prior; the prior is never mutated or destroyed).
- Record immutability verified byte-exact: pg documents of 001 and 002 hash
  identically to their OUV-1 fs-estate copies (`8c155f4c…`, `df0d39e4…`);
  see `immutability-pg-sha256.txt`. No SC-1 unexplained mutation (the only
  estate deltas are six persisted records), no SC-2 lineage break (lineage
  is intact and richer: 003 is a declared successor of 002), no SC-3/4/5.
- Honest finding of record for the run: EV-1 as executed did not introduce
  an independent new assertion; because the EV-1 fixture declared
  `Supersedes: asrt-positive-002`, the persist constituted an
  update/succession claim under TA-05 semantics and 003 became the chain
  successor of 002. Fixture-declared lineage was applied as chain doctrine;
  the fixture intent ("lineage edges bind only to realised records") did not
  anticipate the chain-succession consequence.

Machinery observation routed to the design-concern surface (non-blocking,
disclosure-level): `LookupAddresses` double-lists the tip of multi-length
chains, and `export` writes a JSON container (class/id/document) whose
embedded document is byte-exact while the container file itself is not the
raw record. Governance-plane classes (FB/FD) are export-ineligible
(export is lifecycle-realised schemes only: assertion, perspective, lens,
engram) and are VISIBILITY-DENIED through the B-7 gate on the address
surface while remaining content-evidenced at persist time.
