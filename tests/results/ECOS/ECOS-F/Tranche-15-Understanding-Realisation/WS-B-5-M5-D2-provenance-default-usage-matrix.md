ECOS-F:15 · WS-B-5 · M-B5-5 · M5-D2
Provenance Default Usage Matrix (ER-25-2 Usage Inventory)
=============================================

Milestone: M-B5-5 F-MB25-A Determination
Status:    COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:      2026-12-04

Usage matrix — PL-1/PL-2 (the production defaults)
--------------------------------------------------

| # | Usage surface | Mechanism | Value | Test pin |
|---|---|---|---|---|
| U-1 | Session.Create — Engram (operator runtime) | craft.go:462 PerspectiveRef=="" → constant | fa-perspective-000 → PerspectiveContributors[0] | TestMB25CraftDefaultProvenanceDisclosure (engram_provenance_test.go:199-200) pins the rendered identifier, labelled "F-MB25-A evidence" |
| U-2 | Session.Create — Engram (operator runtime) | craft.go:466 KnowledgeRef=="" → constant | fa-assertion-000 → SourceKnowledge[0] | TestMB25CraftDefaultProvenanceDisclosure (engram_provenance_test.go:207-208) pins the rendered identifier |
| U-3 | CLI `lattice engram create` | `--perspective` / `--knowledge` flags optional, default "" (cmd/lattice/lifecycle.go:112-113) → flows into CreateRequest → U-1/U-2 choke point | same | same (single choke point) |
| U-4 | Dark posture RAT-B5-4D-1 | Engram without PerspectiveRef carries the disclosed default; the target record must NOT exist in the store | fa-perspective-000 | engramlineage_test.go:305-306 pins the default carriage; :310 pins Store.Exists(ClassPerspective, fa-perspective-000) == false — dangling by design, disclosed |
| U-5 | MB54 chain documentation | estate doc comments describe the certified defaults as the F-MB25-A posture | both | engramlineage_test.go:39, 270 (doc-level pins) |

Key structural facts about the usage surface:
- The default applies at a SINGLE choke point (Session.Create engram craft);
  Session.Update refuses Engram mutation (UPS-9 — no Supersedes binding), so
  no second write surface exists.
- The CLI flags are optional with empty defaults, so operator invocation via
  `lattice engram create` without `--perspective` / `--knowledge` silently
  receives PL-1/PL-2.
- The defaults render into record REFERENCES on lineage-shaped surfaces
  (PerspectiveContributors · SourceKnowledge) — not into the DP-ID-E
  provenance set (Provider Identity · Determinism Profile), which is
  refusal-gated (ER-A4; craftProvenanceOf).
- The default target records do not exist: the rendered references are
  dangling by design (U-4), disclosed and pinned.

Usage matrix — test estates relying on the defaults (migration-relevant)
------------------------------------------------------------------------
- Most operator test estates construct Engram craft requests WITHOUT explicit
  PerspectiveRef/KnowledgeRef, relying on PL-1/PL-2 (attribution, confidence,
  derivedassertion, engram_provenance, contractcompletion, cutover, acceptance
  estates; helpers attributedRequest / completedAttributedEvent do not set
  the refs).
- The explicit-ref posture already exists and is exercised:
  engramlineage_test.go:101 passes PerspectiveRef "fa-perspective-810"
  explicitly. The migration target posture is therefore already proven
  in-repo.
- understandingevent/behaviour estates are unaffected (event-side; no
  PerspectiveRef/KnowledgeRef).
- Generated fixtures (PL-9) are independent of the craft default — their
  sample identifiers come from fixture templates, not craft.go.

Usage matrix — non-default occurrences (context only)
-----------------------------------------------------
| # | Surface | Role |
|---|---|---|
| N-1 | restart/determination.go seed docs | Sample identifiers in restart determination seeds |
| N-2 | behaviourgen/generate.go:407 | Edit base rewritten to asrt-ghost-target-001 in the derived fixture |
| N-3 | tests/fixtures/generated/* | Regen-owned sample identifiers |
| N-4 | misc test corpora | Sample subject IDs |

None of N-1..N-4 are produced by the runtime craft path; none constitute
provenance defaults. AC-25-5 is satisfiable with PL-1/PL-2 alone in scope.
