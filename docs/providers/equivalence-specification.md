# Provider Equivalence Specification

| | |
|---|---|
| Work unit | ECOS-F:2:1 — Provider Conformance Harness & Equivalence Specification |
| Tranche | ECOS-F:2 — Persistence Portability & Provider Validation |
| Status | ACTIVE specification |
| Implements | Tranche ruling E2-R1 |
| Governs | Filesystem, SQLite (ECOS-F:2:2), PostgreSQL (ECOS-F:2:3) |
| Contract basis | ADR-0140 → Canonical Contract Register → Generated Types → Generated Validators → Generated Fixtures |

---

## 1. Purpose

This document is the authoritative definition of what **provider equivalence**
means for Lattice persistence providers, how equivalence is **measured**, and
how it is **certified**.

Tranche ruling E2-R1 states the standard:

> For every generated fixture, Filesystem, SQLite and PostgreSQL shall
> ultimately produce identical verdict, error classification and rule
> identity when evaluated against the same contract corpus. Any divergence
> constitutes a conformance defect.

This specification makes E2-R1 operational. It is written once, before
additional provider implementation, so that provider portability claims are
tested against a stable standard rather than defined after the fact.

---

## 2. Measured Surfaces

For each fixture in the generated corpus, equivalence is measured across four
surfaces. Every surface must agree for every provider.

### 2.1 Verdict

Whether the fixture is accepted or rejected.

```text
Validator surface:  accepted | rejected
Provider surface:   admitted  | rejected
```

A conformant provider admits every fixture the generated validator accepts
and rejects every fixture the generated validator rejects. A provider
admitting a validator-rejected fixture, or rejecting a validator-accepted
fixture, is an equivalence breach.

### 2.2 Error classification

For every rejection, the ET class of the failure:

```text
ET-1   structural violation — fail closed
ET-2   explicit degradation — explicitly identifiable
```

ET-1 and ET-2 must remain distinguishable across providers. A provider that
reports a structural violation as degradation (or silently degrades) breaches
equivalence. ET-2 outcomes must never be confusable with successful outcomes.

### 2.3 Rule identity

For every ET-1 rejection, the first contracted rule identity (`E-*`) reported
by the provider must be identical to the rule identity reported by the
generated validator for the same document:

```text
E-UNKNOWN-FIELD
E-MISSING-REQUIRED
E-CARDINALITY
E-REF-TYPING
E-ENUM-MEMBERSHIP
E-MALFORMED-VALUE
E-YAML-PROFILE
E-VERSION
```

Rule identity is compared per fixture, not corpus-wide in aggregate.

### 2.4 Byte identity

For every admitted fixture, the document retrieved from the provider must be
byte-for-byte identical to the document persisted (ECOS-F:1 byte-identity
rule, preserved throughout ECOS-F:2).

---

## 3. Measurement Procedure

Equivalence is measured mechanically through the provider conformance
harness (`internal/harness`):

1. The harness loads the generated fixture index (`index_gen.yaml`) — the
   sole source of expected verdicts and expected rule identities.
2. The harness provisions one provider through an `Opener` seam
   (`func(root string) (store.Store, error)`) under a fresh scratch root.
   Scratch roots are certification scratch space only, never authoritative
   record storage.
3. The harness consumes each provider exclusively through the `store.Store`
   surface (`Capabilities`, `Persist`, `Retrieve`, `Exists`). No provider is
   measured through provider-specific interfaces.
4. For each fixture the harness measures: validator verdict and rule, provider
   verdict, provider error class, provider rule identity, and byte-identity of
   the round trip.
5. Cross-provider equivalence is decided by `harness.Agree(a, b)`: corpus
   order, validator surface, provider verdict, provider error class and
   provider rule identity must be identical pairwise.

The harness contains no provider-specific contract logic. Contract
expectations come exclusively from the generated artefacts
(IF-1 Canonical Contract Register, IF-3 Generated Validators, IF-4 Generated
Fixtures) — never from provider code.

---

## 4. Certification Rules

### C-1 Single validation authority

The generated contract layer (`gen.ValidateLatticeDocument`) is the only
validation authority (ADR-0140 D-5). Providers validate admission against it;
no provider carries its own contract semantics.

### C-2 Divergence is a conformance defect

Any divergence between providers on any measured surface is a conformance
defect. It is never recorded as a provider characteristic, limitation or
extension. Providers may not reinterpret contract semantics to accommodate
storage constraints.

### C-3 Fail closed

All ET-1 outcomes fail closed. A provider that cannot honour the contract
surface for an operation must reject with ET-1 rather than degrade silently.

### C-4 ET-2 remains explicit

ET-2 outcomes remain explicitly identifiable and can never be presented as
success or as ET-1.

### C-5 Contract freeze

No contract amendment, register expansion or envelope change is authorised
during ECOS-F:2 provider validation (E2-R3). Equivalence is measured against
the frozen ECOS-F:1 contract foundation.

### C-6 Regeneration gate

The regeneration gate must remain passing throughout ECOS-F:2. Generated
artefacts remain derivable solely from the Canonical Contract Register.

---

## 5. Certified Baseline

The filesystem provider is the certified baseline provider:

```text
Filesystem Provider
    established WP-05 (ECOS-F:1)
    certified WP-07 (ECOS-F:1)
    demonstrated M-01 (ECOS-F:1)
    re-certified through the conformance harness under ECOS-F:2:1
```

Successor providers (SQLite, PostgreSQL) must agree with the filesystem
baseline corpus-wide under `harness.Agree`, and with the generated validator
surface, to be certified equivalent.

---

## 6. Boundaries

- Equivalence applies to the implemented contract scope. Contract families
  beyond the generated fixture corpus enter equivalence measurement only when
  their fixtures are generated through register expansion (tracked separately
  as IC-1).
- Equivalence does not compare performance, concurrency behaviour or storage
  layout. It compares contract conformance.
- Equivalence does not authorise provider-specific schema interpretation.
  Provider storage schema is an implementation concern; contract semantics
  are not.

---

## 7. Tooling

```text
go run ./cmd/conformance                        # filesystem baseline corpus run
go run ./cmd/conformance -provider sqlite       # once ECOS-F:2:2 lands
go run ./cmd/conformance -report out.yaml       # machine-readable RunResult artefact
```

Cross-provider agreement is asserted in the certification framework
(`internal/certify`, provider-parameterised via `Config.ProviderOpen`) and in
harness tests against `harness.Agree`.

---

*ECOS-F:2:1 deliverable D-2. Executed under the ECOS-F:2 charter, tranche
rulings E2-R1..E2-R4.*
