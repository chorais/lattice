# C-12 Implementation-Grade Fidelity Contract

Tranche: ECOS-F:13 — Integration, Hardening and Certification
Work Unit: ECOS-F:13:2 — Conformance Remediation and Hardening (Work Package D)
Contract Realisation: `internal/fidelity` · `cmd/fidelitycheck` · `tests/fidelity_validation_test.go`
Doctrine Inputs: ADR-0150 LD-3.3 · ECOS-F-12-8-d5-c12-determination.md (CX-1)

Status: REVIEW-READY — INEFFECTIVE UNTIL AUTHORITY-ECOS-F-13-2-REVIEW-01

---

## 1. Purpose

C-12 was dispositioned at the architectural layer (AUTHORITY-ECOS-F-12-8-REVIEW-01
AD-12-8-R2) as not a contradiction but a design obligation spanning:

- Stimulus Delivery
- Evidence-Derived Maturity

ECOS-F:13:1 recorded that the implementation-grade fidelity contract binding
these two obligations remained unspecified (RR-13-2 / GAP-5 / HR-5). This
document is that contract. It is a realisation of accepted doctrine, not new
doctrine: every obligation below is derived from an accepted F:12
determination and imposes no new architectural surface.

## 2. The Fidelity Obligation

The obligation the contract discharges is: a claim record that asserts or
carries maturity semantics must be able to demonstrate, at the record level
and by machine check, that

1. the evidence it cites exists in the same estate,
2. its own provenance posture is present where its ratified contract
   declares one,
3. it carries no trust vocabulary masquerading as provenance,
4. its evidence relationships are append-only under admission,
5. and all of the above is checked against a closed, register-bounded walk
   scope.

Stimulus Delivery supplies the claims; Evidence-Derived Maturity consumes
them. The fidelity contract is the seam discipline between the two: no
maturity claim may rest on evidence that cannot be resolved, and no claim
may smuggle trust semantics through its provenance carriage.

## 3. Contract Clauses

### FID-1 — Evidence-Path Resolution Floor

Every reference carried by an **evidence-path field** of a walked claim
record must resolve to an existing record in the same store.

Evidence-path fields are the fields whose ratified contract type is
`RecordReferenceSet` and whose semantics are evidential (they cite the
supporting estate of a claim). Designation references (identity pointers
consulting authority at read time) are explicitly NOT existence-checked —
see FID-2.

A reference that does not resolve is a **typed orphan finding**: fail-closed,
naming the record, field and target reference. FID-1 never repairs, never
silently skips and never degrades: an orphan is a finding for review.

Realisation: check `FID-1:<class>` per walked class.

### FID-2 — Designation References Are Not Existence-Checked

Designation references (e.g. `Subject` on the FF maturity/dissonance claim
classes, `Trigger Origin` on ECOS-REEVAL) are identity pointers whose
resolution consults authority at read time, not evidential citations. Their
existence is not a fidelity obligation of the claim record.

FID-2 counts designation-shaped references encountered during the walk and
reports them informationally. It never fails on a phantom designation
target: doing so would elevate addressing into existence-assertion,
contrary to the accepted authority-axis doctrine (addressability ≠
authority; ADR-0146).

Realisation: report counter `designation_references_informational`.

### FID-3 — Provenance Presence Where Declared

For a walked claim record whose ratified contract declares a `Provenance`
field, the record's decoded object must carry a present, non-nil Provenance
value.

Within the closed walk scope this binds ECOS-UNDERSTANDING and ECOS-REEVAL
(their generated contracts declare `Provenance`, type `StructuredRecord`,
exactly-one). The FF maturity/dissonance claim classes declare no Provenance
field in the ratified register; FID-3 imposes none — the contract adds no
field the register does not carry (FID-6).

Layering note (honest posture): the generated contract layer already
enforces Provenance presence at admission (exactly-one, layer-1 ET-1).
FID-3 is defence-in-depth at the fidelity plane: it re-verifies decoded
presence for estates assembled outside this admission pipeline and for
walk-scope drift. A record that bypasses admission cannot reach the decoded
object at all — it fails retrieval revalidation first and is surfaced by
FID-WALK (§5).

Realisation: check `FID-3`.

### FID-4 — No Trust Carriage in Claim Provenance

The provenance carriage of walked claim records must carry no trust
vocabulary: no key within the Provenance or Metadata maps may carry trust
verdicts, authority grants, trust interpretations or acceptance decisions
masquerading as provenance.

The scan vocabulary is the closed must-not-travel marker set realised by the
understanding admission gate (V-4 / INV-8-8,
`internal/understanding/admission.go`). The vocabulary is replicated here —
closed and identical, substring match on lowercased keys, recursive over
nested map values — rather than exported from the understanding package,
keeping that accepted gate untouched (F:13:2 restriction §13).

Realisation: check `FID-4`.

### FID-5 — Append-Only Evidence Relationships

Evidence relationships are append-only: an evidence-path reference chain
cannot be silently rewritten after admission. This clause is **carried, not
re-implemented**: it is enforced by the admission identity-collision
discipline (persist of an existing record identity fails closed — IA-01
§9.3), proven at the discovery chain by the re-execution identity-collision
evidence of Work Package B (DCV-3,
`tests/discovery_chain_validation_test.go`). The fidelity validator is
read-only and asserts nothing here; the clause is recorded so the contract
is complete and its enforcement locus explicit.

### FID-6 — Closed Walk Scope

The fidelity walk is bounded by a closed class list. The walk claims no
record outside it, introduces no class, amends no register and creates no
typed-target edge; it rides the register as data at Register Revision 14.

The walked claim classes and their evidence-path fields:

| Class | Evidence-path fields (FID-1) | Designation fields (FID-2, informational) |
|---|---|---|
| FF-MATURITY-CANDIDATE | Supporting Evidence | Subject |
| FF-MATURITY-EVIDENCE | Supporting Evolution Evidence | Subject |
| FF-DISSONANCE-CANDIDATE | Supporting Evidence | Subject |
| FF-DISSONANCE-EVIDENCE | Supporting Evolution Evidence; Supporting Engrams | Subject |
| ECOS-UNDERSTANDING | Evidence; Source Knowledge | — |
| ECOS-REEVAL | Pinned Inputs | Trigger Origin |

Realisation: check `FID-6` — a machine check that (a) every walked class is
a declared register contract class, (b) every walked class carries the
register identity field `Id`, (c) the mapped generated contract type exists
and declares each evidence-path field by canonical name, (d) each mapped
class's generated type declares Provenance exactly where FID-3 claims it
does. Scope drift between this contract, the walk table and the generated
contract layer is a failing check, never an assumption.

## 4. Check Surface

`internal/fidelity` produces a report of machine-checkable verdicts:

| Check | Clause | Fails when |
|---|---|---|
| FID-6 | Closed walk scope | Walk table diverges from register / generated contracts |
| FID-WALK | Walk integrity | A walked record fails retrieval revalidation, or its envelope type does not match the walked class |
| FID-1:<class> | Evidence-path resolution | Any evidence-path reference of any record of the class does not resolve (typed orphan) |
| FID-3 | Provenance presence | A record of a Provenance-declaring class lacks present, non-nil Provenance |
| FID-4 | No trust carriage | A trust marker key appears in the Provenance or Metadata carriage of a walked record |

Report counters (informational): classes walked, records walked, references
checked, designation references (FID-2), trust carriage surfaces scanned.

The validator is read-only: it opens the store, enumerates the closed walk
scope, retrieves and verifies. It persists nothing, mutates nothing and
repairs nothing.

## 5. Execution Errors vs Findings

- A check that evaluates and fails is a **finding** (report Pass = false).
- An operational failure of the store surface itself (open failure,
  enumeration ET-2/ET-1 on the provider surface) is an **execution error**
  (CLI exit 2), not a finding.

## 6. Non-Responsibilities

This contract does not:

- impose Provenance on classes whose ratified contracts declare none,
- existence-check designation references (FID-2),
- evaluate trust or grant authority (the scan is vocabulary-based, V-4
  posture — it never evaluates trust semantics),
- amend the register, the generated contract layer or any accepted
  determination,
- repair orphans or trust carriage (fail-closed findings route to review),
- extend the walk scope beyond the closed class list without a new
  contract revision.

## 7. Verification

- `tests/fidelity_validation_test.go` — integration: golden evidence chain
  through real admission (all six classes, all references resolving), dark
  orphan via real admission, walk-integrity dark via raw record injection,
  scope-discipline assertions, empty-estate posture.
- `internal/fidelity/fidelity_test.go` — unit: provenance-presence and
  trust-carriage dark paths against synthetic decoded objects (the dark
  paths are unreachable through a conforming store, which is itself the
  layering evidence recorded in FID-3).
- `go run ./cmd/fidelitycheck -store <root>` — CLI execution surface,
  exit 0 (pass) / 1 (findings) / 2 (execution error), optional `-report`
  machine-readable output.
