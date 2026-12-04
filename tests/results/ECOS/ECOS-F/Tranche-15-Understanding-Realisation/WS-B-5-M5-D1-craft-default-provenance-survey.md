ECOS-F:15 · WS-B-5 · M-B5-5 · M5-D1
Craft Default Provenance Survey (ER-25-1 Location Inventory)
=============================================

Milestone: M-B5-5 F-MB25-A Determination
Mandate:   AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-ADDENDUM-04
Finding:   F-MB25-A Craft Default Provenance
Status:    COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:      2026-12-04

Survey method
-------------
Exhaustive repository search for the certified default values
(fa-perspective-000 · fa-assertion-000) plus a sweep of the adjacent default
surface named in the addendum scope (default lineage values · default
provenance values · craft-generated provenance). Production (non-test,
non-fixture) locations are distinguished from fixture/sample occurrences.

Location inventory
------------------

PL-1 · Engram craft perspective default — PRODUCTION DEFAULT
  internal/operator/craft.go:462
  When CreateRequest.PerspectiveRef == "", the craft path substitutes the
  fixed constant "fa-perspective-000", rendered as PerspectiveContributors[0]
  (record reference, class FA-PERSPECTIVE) on the engramObject.

PL-2 · Engram craft source-knowledge default — PRODUCTION DEFAULT
  internal/operator/craft.go:466
  When CreateRequest.KnowledgeRef == "", the craft path substitutes the fixed
  constant "fa-assertion-000", rendered as SourceKnowledge[0] (record
  reference, class FA-ASSERTION) on the engramObject.

These are the ONLY production occurrences of either value in the entire
repository (verified: grep excluding tests, fixtures, restart seeds and
behaviourgen edit-base yields craft.go alone).

Adjacent default surface (in scope per the addendum; classified)

PL-3 · Non-attribution craft placeholder surfaces — STRUCTURAL CARRIAGE
  internal/operator/craft.go:489-490
  A craft that carries no attribution renders
  Attribution = {"note": "Attribution"} and Provenance = {"note": "Provenance"}
  — Layer-1 structural note maps, not values. An attribution-bearing craft
  renders the full DP-ID-E set. No values are defaulted here.

PL-4 · Empty lineage maps — STRUCTURAL CARRIAGE
  internal/operator/craft.go:431,448
  Perspective/Lens craft render Lineage = map[string]any{} (empty, honest
  absence). Engram lineage is never defaulted — it arrives consumptively from
  the producing Understanding Event (M-B5-4, PI-E5).

PL-5 · Provenance proper (Provider Identity · Determinism Profile) — NO
  DEFAULT POSSIBLE
  internal/operator/attribution.go craftProvenanceOf: blank provider identity
  or determinism profile is refused typed (ET-1, ER-A4). The DP-ID-E
  provenance set is refusal-gated; the F-MB25-A defaults cannot reach it.

PL-6 · Retired identity placeholder — NOT IN SCOPE (dispositioned)
  The Understanding Event placeholder (understandingevent.PlaceholderIdentity)
  is a retired IDENTITY placeholder, refused at craft since M-B4-6. It is not
  a provenance default.

Non-production occurrences (sample/fixture identifiers, NOT defaults)

PL-7 · restart/determination.go — restart determination seed documents use
  fa-assertion-000 / fa-perspective-000 as sample record identifiers in
  embedded YAML seeds.
PL-8 · behaviourgen/generate.go:407 — the behaviour generation matrix rewrites
  "identifier: fa-assertion-000" → "asrt-ghost-target-001" when deriving the
  ghost-target fixture from the shared fixture base.
PL-9 · tests/fixtures/generated/* — generated contract fixtures use the two
  values as sample identifiers (fa-understanding-event-positive-full,
  fa-engram-*, fc-*, fd-*). Regen-owned; never hand-edited.
PL-10 · Test corpora (stimulus, assessment, evolution, determination, behaviour,
  understandingevent, tests/fidelity) — sample subject identifiers in test
  estates.

Classification summary (AC-25-2)
--------------------------------
| Location | Value | Class |
|---|---|---|
| PL-1 craft.go:462 | fa-perspective-000 | PRODUCTION DEFAULT (lineage reference) |
| PL-2 craft.go:466 | fa-assertion-000 | PRODUCTION DEFAULT (lineage reference) |
| PL-3 craft.go:489-490 | note maps | Structural carriage — not a value |
| PL-4 craft.go:431,448 | empty map | Honest absence — not a value |
| PL-5 attribution.go | — | Refusal-gated; no default exists |
| PL-6..PL-10 | various | Sample/fixture identifiers — not defaults |

No hidden provenance-default path exists beyond PL-1/PL-2 (AC-25-5): every
value-bearing default in the craft estate is accounted for, and the DP-ID-E
provenance set cannot be defaulted by construction.
