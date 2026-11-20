# Outstanding Persistence Capabilities

| | |
|---|---|
| Work unit | ECOS-F:2:4 — Cross-Provider Certification & Equivalence Report |
| Deliverable | D-5 — Outstanding Capability Register |
| Tranche | ECOS-F:2 — Persistence Portability & Provider Validation |
| Generated | 2026-11-19 |
| Status source | ECOS-F:2:4 commission — Persistence Architecture Coverage Review |

---

## 1. Purpose

Formal inventory of persistence capabilities that are **not** implemented
within the current certification scope. The classifications below are
copied verbatim from the ECOS-F:2:4 commission. Every capability is
explicitly recorded — none is silently implied (ECOS-F:2:4-AC12/AC13).

## 2. Register

| ID | Capability | Status |
|---|---|---|
| OP-1 | Update | not implemented |
| OP-2 | Delete | not implemented |
| OP-3 | Enumeration / Query | not implemented |
| OP-4 | Indexing | not implemented |
| OP-5 | Pagination | not implemented |
| OP-6 | Multi-Record Transactions | not exposed through the provider surface |
| OP-7 | Optimistic Concurrency | not implemented |
| OP-8 | Snapshot Management | not implemented |
| OP-9 | Backup / Restore | not implemented |
| OP-10 | Replication | not implemented |
| OP-11 | Sharding | not implemented |
| OP-12 | Externalised Storage Classes | not implemented |
| OP-13 | Lifecycle Management | deferred with the record-envelope programme |
| OP-14 | Record Envelope | deferred |
| OP-15 | Collection Persistence | deferred through IC-1 |
| OP-16 | Relationship Persistence | deferred through IC-1 |

## 3. Disposition rules

- Items marked **not implemented** are outside the `store.Store` surface as
  certified; implementing any of them requires separate authority and is
  outside the ECOS-F:2 contract freeze posture (E2-R3).
- Items marked **deferred** are routed to recorded destinations: OP-13/OP-14
  travel with the record-envelope programme; OP-15/OP-16 are deferred
  through inherited obligation IC-1 (CCR-STAGE-1..42) and may not silently
  lapse.
- This register is a statement of absence, not a plan. No work is authorised
  by its existence.

## 4. Implemented counterpart

The implemented provider set and interface actions (P-1..P-3, IA-1..IA-10)
are recorded in `persistence-capability-inventory.md`.

---

*ECOS-F:2:4 deliverable D-5. Out of scope for ECOS-F:2 unless separately
authorised (TA-11 D-5; E2-R4).*
