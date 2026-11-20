# WP-05 Handoff Package

**From:** WP-04 — ADR-0140 Contract Foundation
**To:** WP-05 — Filesystem Persistence Provider
**Status:** WP-04 foundation complete; handoff package produced per WP-04 D-10.

---

## What WP-05 consumes

### 1. Generated contract types

- Package: `internal/contract/gen/latticecontracts` (import path
  `github.com/chorais/lattice/internal/contract/gen`, package name `latticecontracts`).
- Types: `Assertion` (all FA-ASSERTION fields, canonical YAML tags verbatim,
  including spaced names such as `` `yaml:"Fact Status"` ``) and
  `RecordReference` (`target_class` + `identifier`).
- The package is **generated** — never edit it. To change contracts, amend the
  owning record, then the Canonical Contract Register, then regenerate.

### 2. Generated validator

- Entry point: `latticecontracts.ValidateLatticeDocument(data []byte) (bool, []ValidationViolation)`.
- Validates the full interchange document — envelope `{revision, type, object}`
  plus the object — at **layer 1 only** (ADR-0140 D-5): YAML posture, envelope
  conformance, known fields, required presence at admission, cardinality,
  reference typing (IR-1..IR-8), closed-set membership, value shape.
- Rule identifiers are exported constants (`RuleUnknownField` … `RuleVersion`);
  each `ValidationViolation` carries `Rule`, `Field`, `Detail`.
- Layer 1 is Schema, **never Governance**: the validator never evaluates
  meaning (ADR-0140 D-5). WP-05 must not layer semantic decisions onto it.

### 3. Generated fixtures

- Directory: `tests/fixtures/generated/`, indexed by `index_gen.yaml`
  (`file` / `expected` / `expected_rule` per entry).
- 1 positive fixture; 10 negative fixtures covering every contracted negative
  class: unknown field (including the forbidden `Referenced By Engrams`),
  missing required, cardinality, reference untyped / wrong type / embedding,
  closed-set violation, malformed value, YAML profile (anchor+alias), and
  unsupported register revision.
- Fixtures are **generated artefacts**, not hand-authored test assets.

### 4. Envelope contract (binding for the persistence path)

Every persisted interchange document carries:

```yaml
revision: 1        # Canonical Contract Register revision in force
type: FA-ASSERTION # contract class identifier
object:            # the record itself
```

- Unknown envelope keys → `E-ENVELOPE`; unsupported revision → `E-VERSION`
  (fail-closed per ACA-10 D-4/D-5: degraded or non-conforming states remain
  explicitly identifiable, never silently interpreted).
- WP-05 should persist documents in this envelope and validate on both write
  and read.

### 5. Error-handling alignment (WP-02 §5, ACA-10)

- **ET-1 fail-closed:** non-conformance at admission MUST reject the record;
  no partial admission of invalid assertions.
- **ET-2 type-distinguishable degradation:** resolution/retrieval shortfalls
  (record absent, reference unresolvable) are distinguishable outcomes, not
  validation failures. Dangling `RecordReference` identifiers are **valid at
  layer 1** (references identify; resolution is an availability concern) —
  do not make the filesystem provider enforce reference existence.

---

## Provenance and regeneration

- All artefacts derive exclusively from the Canonical Contract Register
  (`contracts/register.yaml` + `contracts/families/*.yaml`), register
  revision 1 (2026-11-18).
- Regenerate: `go run ./cmd/registergen`.
- Regeneration gate: `go run ./cmd/registergen -verify` — must produce an
  **empty diff**; enforced in CI by `tests/contracts_test.go::TestRegenerationGate`.
- Generated artefacts carry **no wall-clock timestamps** (byte-determinism);
  this WP-04 deviation from WP-02 §4.2 `generated-at` is recorded in the WP-04
  execution record.

## Contract reference

- Class documentation: `docs/contracts/generated/FA-ASSERTION.md`
- Manifest: `docs/contracts/generated/manifest.md`
- Crosswalk (class ↔ owning record ↔ derivation source): `docs/contracts/generated/crosswalk.md`

## Standing deferrals WP-05 must respect

- Only **FA-ASSERTION** has generated types. No other class may be persisted
  through generated surfaces until its register entry is promoted to
  field-level implementation (CCR-STAGE-* register; TA-01 D-7 exclusions and
  standing pauses remain in force).
- `Behaviour` and `Visibility Classification` carry structure/reference only —
  membership is deferred (CAND-0118 / ADR-0127) and must not be invented at the
  persistence layer.
- `Metadata` is operational/carrying only, never semantic, and may be empty.
