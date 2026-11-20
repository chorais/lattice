# Persistence Capability Inventory

| | |
|---|---|
| Work unit | ECOS-F:2:4 — Cross-Provider Certification & Equivalence Report |
| Deliverable | D-3 — Provider Capability Inventory |
| Tranche | ECOS-F:2 — Persistence Portability & Provider Validation |
| Generated | 2026-11-19 |
| Evidence | results artefacts in the ECOS-F:2 tranche results directory |

---

## 1. Purpose

Formal inventory of the persistence capabilities that are implemented and
certified at tranche scope, produced as part of the ECOS-F:2:4 persistence
architecture coverage review. The inventory covers the implemented provider
set and the implemented `store.Store` interface actions. Outstanding and
deferred capabilities are recorded separately in
`outstanding-persistence-capabilities.md` — nothing is silently implied
(ECOS-F:2:4-AC13).

## 2. Implemented provider set

| ID | Provider | Status | Implementation |
|---|---|---|---|
| P-1 | Filesystem Provider | Certified (ECOS-F:1 baseline; ECOS-F:2:1 D-7 tranche baseline) | `internal/store/fs` |
| P-2 | SQLite Provider | Certified (ECOS-F:2:2 D-2) | `internal/store/sqlite` |
| P-3 | PostgreSQL Provider | Certified (ECOS-F:2:3 D-2) | `internal/store/postgres` |

All three providers execute the complete generated fixture corpus (11
fixtures) through the provider-neutral conformance harness and agree
corpus-wide in verdict, error classification and rule identity (E2-R1;
see the ECOS-F:2:4 cross-provider equivalence report).

## 3. Implemented persistence interface actions

The following interface capabilities are implemented and certified across
the provider set.

| ID | Capability | Scope |
|---|---|---|
| IA-1 | Persist | contract-validated admission through `store.Store.Persist`; duplicate admission fails closed (ET-1) |
| IA-2 | Retrieve | validated retrieval through `store.Store.Retrieve`; absent records are ET-2 explicit degradation |
| IA-3 | Exists | existence probe through `store.Store.Exists` |
| IA-4 | Conformance execution | provider-neutral harness (`internal/harness`) executes the generated fixture corpus against any `store.Store` implementation |
| IA-5 | Provider equivalence verification | pairwise and multi-baseline corpus comparison (`harness.Compare`, `harness.CrossProviderReport`; `cmd/conformance -against`) |
| IA-6 | Provider certification | per-provider corpus certification with dedicated results artefacts (IC-5) |
| IA-7 | ET-1 classification | fail-closed structural error classification, uniform across providers |
| IA-8 | ET-2 classification | explicit degradation outcomes, uniform across providers |
| IA-9 | Rule identity verification | corpus-wide contracted rule-identity agreement between validator and every provider |
| IA-10 | Restart/revalidation readiness | implemented through provider architecture (validated persistence + retrieval integration); behavioural validation is scheduled as ECOS-F:2:5 (CA-1 Restart / Re-Read Validation) |

## 4. Certification substratum

| Layer | Artefact |
|---|---|
| Canonical Contract Register | `contracts/register.yaml` (frozen, E2-R3) |
| Generated types / validators / fixtures / index | `internal/contract/gen`, `tests/fixtures/generated` (regeneration gate passing) |
| Certification framework | `internal/certify`, `cmd/certify` (provider-parameterised via `Config.ProviderOpen`) |
| Conformance harness | `internal/harness`, `cmd/conformance` (`-provider`, `-against`) |
| Equivalence standard | `docs/providers/equivalence-specification.md` |

## 5. Boundary

This inventory states what is implemented and certified. It does not state
what is planned. Every persistence capability not listed in §2/§3 is either
recorded as outstanding in `outstanding-persistence-capabilities.md` or
outside the ECOS-F:2 tranche scope entirely; no capability is implied.

---

*ECOS-F:2:4 deliverable D-3. Certification posture: see the ECOS-F:2:4
cross-provider certification report in the tranche results directory.*
