# ECOS-F:2:5 Handoff — CA-1 Restart / Re-Read Validation

| | |
|---|---|
| From | ECOS-F:2:4 — Cross-Provider Certification & Equivalence Report |
| To | ECOS-F:2:5 — CA-1 Restart / Re-Read Validation |
| Tranche | ECOS-F:2 — Persistence Portability & Provider Validation |
| Basis | ECOS-F:2 charter §6 (ECOS-F:2:5); charter §9 (CA-1 dispositioned at this work unit's close); TA-11 D-4; ECOS-F:2:4 execution record |

---

## 1. What ECOS-F:2:4 established

The implemented persistence architecture is **certified, characterised and
bounded** at tranche scope. All three certified providers (filesystem,
sqlite, postgres) execute the complete generated fixture corpus through the
provider-neutral conformance harness and agree corpus-wide in verdict,
error classification and rule identity (E2-R1) — 3/3 pairs, 0 divergences —
with byte-identity holding for the persisted positive record on every
provider.

Delivered artefacts:

```text
results/ECOS-F-2-4-filesystem-conformance.yaml       conformance run (11/11 PASS)
results/ECOS-F-2-4-sqlite-conformance.yaml           conformance run (11/11 PASS)
results/ECOS-F-2-4-postgres-conformance.yaml         conformance run (11/11 PASS)
results/ECOS-F-2-4-equivalence-filesystem-sqlite.yaml filesystem vs sqlite: agree
results/ECOS-F-2-4-equivalence-cross-report.yaml     postgres vs filesystem AND
                                                     sqlite: agree (both pairs)
results/ECOS-F-2-4-cross-provider-equivalence-report.yaml      D-2 (derived)
results/ECOS-F-2-4-cross-provider-certification-report.yaml    D-1 (derived)
results/ECOS-F-2-4-certification-report.yaml         ECOS-F:1 framework PASS
docs/providers/persistence-capability-inventory.md             D-3 (IA-1..IA-10)
docs/providers/persistence-architecture-assessment.md          D-4
docs/providers/outstanding-persistence-capabilities.md         D-5 (OP-1..OP-16)
```

Verification posture at handoff: build/vet/test PASS (postgres suite
executed live against a real local PostgreSQL 15 server); `cmd/certify`
PASS (regeneration gate + ECOS-F:1 framework intact); zero contract
artefact changes (E2-R3); no provider modifications required (AC19).

---

## 2. What ECOS-F:2:5 shall validate

CA-1 — **Restart / Re-Read Validation** (inherited capability assessment
item accepted at TA-11 D-4; converted into ECOS-F:2:5 by charter §9).

The behavioural property to prove, per provider:

```text
Persist
  -> process/store lifetime ends (fresh provider instance, fresh process)
  -> Reopen
  -> Retrieve
  -> byte-identical document
  -> revalidates against the generated validator
```

for all three certified providers:

```text
filesystem    internal/store/fs
sqlite        internal/store/sqlite
postgres      internal/store/postgres
```

The claim being tested is restart-persistence: records survive process
boundaries and re-validate identically after re-read, on every provider,
without provider-specific handling. IA-10 (restart/revalidation readiness)
is implemented through provider architecture; ECOS-F:2:5 converts that
readiness into measured behaviour and closes CA-1 with a dedicated results
artefact.

Scope discipline: ECOS-F:2:5 introduces no new provider code and no
contract changes (E2-R3/E2-R4). The outstanding capabilities register
(OP-1..OP-16) is unaffected.

---

## 3. Certification expectations (definition of done)

1. Restart/re-read behaviour measured on all three providers: persist,
   close, reopen, retrieve byte-identical, revalidate against the
   generated validator.
2. Dedicated results artefacts captured per IC-5 discipline.
3. The regeneration gate remains passing; no contract drift is introduced.
4. Build, vet and test verification pass.
5. CA-1 dispositioned at the work unit's close (charter §9).

---

## 4. Entry points and provider lifecycle

```go
// Restart/re-read sequence sketch (per provider)
s1, _ := opener(root)                 // filesystem/sqlite: fs.Open / sqlite.Open
ref, _ := s1.Persist(doc)             // conformant generated fixture
// ... lifetime ends (drop s1; for postgres the certification DB may be
//     reused or reprovisioned from LATTICE_PG_BASE_DSN)
s2, _ := opener(root)                 // fresh provider instance / process
back, _ := s2.Retrieve(ref)           // must be byte-identical
ok, _ := gen.ValidateLatticeDocument(back)   // must revalidate
```

```sh
# Conformance CLI (already restart-ready via fresh scratch roots per run)
go run ./cmd/conformance -provider filesystem -report <path>
go run ./cmd/conformance -provider sqlite    -report <path>
go run ./cmd/conformance -provider postgres  -report <path>
```

PostgreSQL lifecycle (standing directive SD-1): the server is execution
infrastructure, not authoritative programme state. Start it only when
PostgreSQL-backed evidence is required:

```sh
pg_ctl -D /opt/homebrew/var/postgresql@15 \
       -l /opt/homebrew/var/log/postgresql@15-test.log start
# provider-owned certification DBs: Provision / ProvisionEphemeral /
# DropDatabase (lattice_cert_ prefix enforced; LATTICE_PG_BASE_DSN override)
pg_ctl -D /opt/homebrew/var/postgresql@15 stop -m fast
```

Existing integration tests in `internal/store/fs`, `internal/store/sqlite`
and `internal/store/postgres` already exercise persist → close → reopen →
retrieve sequences and anticipate CA-1; ECOS-F:2:5 shall elevate this into
dedicated, results-captured validation across the corpus or a defined
restart-validation set.

---

## 5. Pointers

- ECOS-F:2:4 execution record (tranche directory) — certification posture
  and AC evidence for the certified provider set
- Equivalence standard: `docs/providers/equivalence-specification.md`
- Capability inventory: `docs/providers/persistence-capability-inventory.md`
- Outstanding capabilities: `docs/providers/outstanding-persistence-capabilities.md`
- Certified providers: `internal/store/fs`, `internal/store/sqlite`,
  `internal/store/postgres` + `docs/providers/{filesystem,sqlite,postgres}.md`
- Store surface contract: `internal/store`
- Conformance CLI: `cmd/conformance` — certification framework: `cmd/certify`

---

*ECOS-F:2:4 deliverable D-6 (CA-1 Handoff Package). Commissioning of
ECOS-F:2:5 requires separate Authority direction (E2-R2 serial
discipline).*
