# Lattice Assertion Persistence Path (WP-06)

**Status:** Delivered under TA-05 D-5. Consumes the WP-05 filesystem provider
without contract reinterpretation.

---

## 1. Purpose and layering

`internal/assertion` is the typed FA-ASSERTION record lifecycle over a
persistence provider. It completes the Tranche A first-milestone chain:

```text
contract → generated type → provider → persist → retrieve →
identity behaviour → update behaviour → contract preservation
```

Layering (ADR-0140 D-5 discipline):

| Layer | Package | Responsibility |
|-------|---------|----------------|
| Contract | `internal/contract/gen` | Only conformance authority |
| Provider | `internal/store`, `internal/store/fs` | Storage, ET-1/ET-2 taxonomy |
| Path | `internal/assertion` | Assertion lifecycle policies |
| Identity | `internal/identity` | Canonical ULID form validation |

The path adds **no contract semantics**. Its admission policies are
operational lifecycle policies, dispositioned under TA-05 D-6 (AQ-1..AQ-3).

## 2. API

```go
path, err := assertion.New(provider, registerRevision) // revision sourced from contracts/register.yaml

ref, err := path.Persist(a gen.Assertion)        // admit a new assertion
a, err    := path.Retrieve(id string)            // resolve + decode
ok, err   := path.Exists(id string)              // presence only (no validation)
ref, err  := path.Supersede(priorID, successor)  // update via supersession
```

All errors are `store.Error` values in the WP-05 taxonomy
(`store.IsET1` / `store.IsET2` / `store.ViolationRule`; `errors.As` gives
access to `Field`/`Rule`/`Detail`).

## 3. Admission policy

1. **Identity admission (AQ-1).** The assertion identity and every record
   identity it references (Evidence, Derived From, Supersedes, Contradictions)
   must be a canonical ULID (IA-01 §2.2): 26 characters, Crockford Base32,
   uppercase, timestamp head ≤ 7. Lowercase is rejected, never folded.
   Non-conformance is ET-1 (fail closed). This is a **path-layer policy**: the
   generated contract layer constrains identifier structure only, and the
   WP-04 fixture identities (e.g. `asrt-positive-001`) are conformance
   placeholders that remain admissible at the provider surface.
2. **Contract conformance.** Enforced exclusively by
   `gen.ValidateLatticeDocument` inside the provider admission gate. The path
   adds no validator rules.
3. **Duplicate identity.** Fail closed (IA-01 §9.3, provider discipline).

## 4. Update semantics (AQ-3 disposition)

Admitted assertions are **immutable**. An update is expressed as a new
assertion record whose `Supersedes` reference includes the prior record:

```go
successor.Supersedes = []gen.RecordReference{
    {TargetClass: "FA-ASSERTION", Identifier: priorID},
}
path.Supersede(priorID, successor)
```

- Prior record absent → **ET-2** (degradation; never success-shaped).
- Successor not referencing the prior → **ET-1** (field `Supersedes`).
- Successor identity already exists → **ET-1** (duplicate, provider).
- The prior record is never mutated or destroyed (IA-01 §11.1 historical
  preservation).

## 5. IA-01 Record Envelope (AQ-2 disposition)

The full IA-01 §4.1 Record Envelope (RecordVersion, LifecycleState,
StorageClass, timestamps) is **deliberately not introduced** in WP-06. The
WP-04 canonical interchange envelope has **closed envelope keys** — the
generated validator rejects unknown keys (`E-ENVELOPE`) — so envelope-level
extension is a contract-surface amendment (Canonical Contract Register
revision), which WP-06 is not authorised to perform. Consequences recorded:

- RecordVersion-based optimistic concurrency (IA-01 §9.2) is deferred with
  the envelope introduction.
- The contract envelope already carries identity (`object.Id`, IR-1), type
  (`type`), and register revision (`revision`); the IA-01 envelope extends
  rather than replaces it.

## 6. Error mapping

| Condition | Class | Op |
|-----------|-------|----|
| Non-ULID record identity or referenced identity | ET-1 | `admit` |
| Contract non-conformance | ET-1 | `persist` (provider rule) |
| Duplicate record identity | ET-1 | `persist` |
| Prior record absent at supersession | ET-2 | `supersede` |
| Successor missing `Supersedes` link | ET-1 | `supersede` |
| Record absent at retrieval | ET-2 | `retrieve` |
| Stored record undecodable / non-assertion | ET-1 | `decode` |
| Stored record fails revalidation | ET-1 | `retrieve` (provider rule) |

No degradation is ever returned as a success-shaped result (ACA-10 D-5).

## 7. Known limitations (owned, not lapsed)

- Identity **issuance** (ULID generation) is out of scope (IA-01 §15); only
  canonical-form validation is implemented in `internal/identity`.
- RecordVersion / optimistic concurrency deferred with the IA-01 Record
  Envelope (§5 above).
- In-place update and delete do not exist; supersession is the only update
  path.
- Provider-level limitations carry through unchanged (see
  `docs/providers/filesystem.md`).

## 8. Verification

- `go build ./... && go vet ./... && go test ./...` — pass.
- `internal/assertion` includes `TestTA05D7MilestoneChain` (the full TA-05
  D-7 chain) and `TestPathRenderingMatchesProviderTypedPath` (cross-surface
  byte-equality guard against envelope-rendering drift).
- Regeneration gate passes empty: no contract artefact was modified.
