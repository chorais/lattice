# Persistence Architecture Assessment

| | |
|---|---|
| Work unit | ECOS-F:2:4 — Cross-Provider Certification & Equivalence Report |
| Deliverable | D-4 — Persistence Architecture Assessment |
| Tranche | ECOS-F:2 — Persistence Portability & Provider Validation |
| Generated | 2026-11-19 |
| Evidence | results artefacts in the ECOS-F:2 tranche results directory |

---

## 1. Purpose

Assess the implemented persistence architecture against the ECOS-F:2
tranche objectives, the store-abstraction intent (IA-01) and the provider
equivalence model — determining whether the architecture has progressed
from architectural claim to demonstrated multi-provider capability, and
bounding what remains.

## 2. Assessment against the ECOS-F:2 objective

Tranche objective (TA-11 D-2): **Persistence Portability & Provider
Validation** — determine whether Filesystem, SQLite and PostgreSQL all
satisfy

```text
Canonical Contract Register
  -> Generated Types
  -> Generated Validators
  -> Generated Fixtures
  -> Certification Framework
```

without provider-specific interpretation.

| Element | Finding |
|---|---|
| Filesystem satisfies the chain | Yes — certified ECOS-F:1 baseline, re-certified through the harness (11/11) |
| SQLite satisfies the chain | Yes — certified ECOS-F:2:2, re-certified (11/11) |
| PostgreSQL satisfies the chain | Yes — certified ECOS-F:2:3, re-certified (11/11) |
| Provider-specific interpretation | None detected (E2-R3 contract freeze intact; drift check PASS; rule identities agree corpus-wide) |
| Cross-provider equivalence | All three pairs agree corpus-wide (verdict, ET class, rule identity); aggregate 3/3 pairs, 0 divergences |

Verdict: the tranche objective is **demonstrated at the implemented
provider set**. The persistence architecture is no longer an architectural
claim: three independent storage technologies execute one contract-derived
behaviour through one seam.

## 3. Store abstraction intent (IA-01)

The store abstraction intent is that persistence is a seam
(`store.Store`: `Capabilities`, `Persist`, `Retrieve`, `Exists`), not a
technology. Evidence at tranche scope:

1. **One validation authority.** Every provider derives its verdicts from
   the generated validator — no provider carries contract logic; the
   certification framework's drift check verifies provider rule identities
   match validator rule identities per fixture.
2. **One conformance surface.** The same harness (`internal/harness`) runs
   the same corpus against every provider through the `Opener` seam — the
   providers are interchangeable in measurement, not merely in claim.
3. **One equivalence standard.** E2-R1 (verdict, error class, rule
   identity corpus-wide) is enforced mechanically (`harness.Compare`,
   `harness.CrossProviderReport`); any divergence is a conformance defect,
   never a provider characteristic.
4. **Provider-owned lifecycle.** PostgreSQL provisioning/dropping
   (`Provision`/`ProvisionEphemeral`/`DropDatabase`, `lattice_cert_`
   prefix) keeps certification state disposable and non-authoritative.

Weaknesses honestly recorded:

- The `certify` taxonomy probe surface is filesystem-mechanism-specific
  (byte-level corruption probing) and is not reattributed to other
  providers; per-provider ET discipline for sqlite/postgres is evidenced
  by provider test suites and the corpus, not by the corruption probe.
- `store.Store` is a narrow write/retrieve surface (see outstanding
  capabilities register): update, delete, enumeration, transactions and
  concurrency remain outside it.

## 4. Provider equivalence model

For every generated fixture, all providers produce identical verdict,
error classification and rule identity, and the persisted positive record
round-trips byte-identically on every provider (E2-R1 plus the ECOS-F:2:4
byte-identity scope). Equivalence is measured, not asserted: three
machine-produced equivalence artefacts cover all three pairs.

## 5. Architecture completeness and bounds

The architecture is certified, characterised and bounded:

- Certified: three providers, one corpus, one standard (see the ECOS-F:2:4
  cross-provider certification report).
- Characterised: implemented capabilities inventoried in
  `persistence-capability-inventory.md` (IA-1..IA-10).
- Bounded: every absent or deferred capability is explicit in
  `outstanding-persistence-capabilities.md` (OP-1..OP-16) — nothing is
  silently implied.

The strongest remaining implementation surface is no longer equivalence —
it is the breadth of the store interface itself (update/delete/query/
transactions) and restart/re-read behaviour (ECOS-F:2:5, CA-1), both
explicitly bounded and recorded.

---

*ECOS-F:2:4 deliverable D-4. Companion documents:
`persistence-capability-inventory.md`,
`outstanding-persistence-capabilities.md`.*
