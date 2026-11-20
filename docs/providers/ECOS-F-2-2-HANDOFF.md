# ECOS-F:2:2 Handoff — SQLite Persistence Provider

| | |
|---|---|
| From | ECOS-F:2:1 — Provider Conformance Harness & Equivalence Specification |
| To | ECOS-F:2:2 — SQLite Persistence Provider |
| Tranche | ECOS-F:2 — Persistence Portability & Provider Validation |
| Basis | ECOS-F:2 charter §6; tranche rulings E2-R1..E2-R4 |

---

## 1. What ECOS-F:2:1 established

The provider-neutral conformance harness is complete and certified against
the filesystem baseline. SQLite implementation proceeds against a **stable
equivalence specification** — no criteria need to be redefined
(ECOS-F:2:1 AC20).

Delivered artefacts:

```text
internal/harness            provider-neutral conformance harness
internal/harness.RunCorpus  full-corpus execution against one Opener
internal/harness.Agree      E2-R1 pairwise equivalence comparison
internal/certify            certification framework, provider-parameterised
                            via Config.ProviderOpen
cmd/conformance             conformance CLI (-provider, -report)
docs/providers/equivalence-specification.md
                            the authoritative equivalence standard
```

---

## 2. What ECOS-F:2:2 shall implement

A SQLite-backed persistence provider satisfying `store.Store`:

```go
Capabilities() store.Capabilities
Persist(doc []byte) (store.RecordRef, error)
Retrieve(ref store.RecordRef) ([]byte, error)
Exists(ref store.RecordRef) (bool, error)
```

Requirements:

- **R-1 Contract consumption unchanged.** The provider consumes the generated
  contract layer (types, validators, fixtures) exactly as delivered. No
  SQLite-specific contract variants (E2-R1; ECOS-F:2:1 AC4 pattern).
- **R-2 ET-1 fail closed.** Every structural violation rejects with ET-1 and
  the same first rule identity the generated validator reports.
- **R-3 Byte identity.** Retrieved documents are byte-for-byte identical to
  persisted documents.
- **R-4 Registration name.** The provider registers as `"sqlite"` in
  `cmd/conformance` and the certification framework provider registry.
- **R-5 Opener seam conformance.** The provider exposes an opener compatible
  with `harness.Opener` / `certify.Config.ProviderOpen`:
  `func(root string) (store.Store, error)`.

Excluded (unchanged from tranche scope): contract amendments, register
expansion, envelope changes, discovery/collections/relationships/understanding
capability domains.

---

## 3. Certification expectations (definition of done)

ECOS-F:2:2 is certified when:

1. `go run ./cmd/conformance -provider sqlite` executes the full generated
   fixture corpus and passes.
2. `harness.Agreed(filesystemRun, sqliteRun)` holds corpus-wide: identical
   verdict, error class and rule identity for every fixture (E2-R1).
3. The certification framework passes with `Config.ProviderOpen` bound to the
   SQLite opener.
4. The regeneration gate remains passing; no contract drift is introduced.
5. Build, vet and test verification pass.
6. Dedicated results artefacts are captured per IC-5 discipline.
7. Cross-provider equivalence evidence is recorded against the filesystem
   baseline.

---

## 4. Harness entry points

```go
// Full corpus run against the SQLite provider
corpus := harness.Corpus{
    FixturesDir: filepath.Join(repoRoot, "tests", "fixtures", "generated"),
    IndexPath:   filepath.Join(repoRoot, "tests", "fixtures", "generated", "index_gen.yaml"),
}
run, err := harness.RunCorpus(corpus, "sqlite", sqliteOpener)
```

```go
// Certification framework, provider-parameterised
cfg := certify.DefaultConfig(repoRoot)
cfg.ProviderOpen = sqliteOpener
report, err := certify.Run(cfg)
```

Scratch roots passed to the opener are certification scratch space only —
never authoritative record storage.

---

## 5. Pointers

- Equivalence standard: `docs/providers/equivalence-specification.md`
- Filesystem provider reference implementation: `internal/store/fs`
- Store surface contract: `internal/store`
- ECOS-F:1 certification framework: `internal/certify`, `cmd/certify`

---

*ECOS-F:2:1 deliverable D-6 (SQLite Provider Handoff Package).*
