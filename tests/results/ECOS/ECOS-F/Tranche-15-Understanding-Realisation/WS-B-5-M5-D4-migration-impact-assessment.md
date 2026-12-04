ECOS-F:15 · WS-B-5 · M-B5-5 · M5-D4
Migration Impact Assessment (DA-25-5 · ER-25-3 Replay · ER-25-4 Contract · ER-25-5 Migration)
=============================================

Milestone: M-B5-5 F-MB25-A Determination
Status:    COMPLETE · REVIEW-READY (UNCOMMITTED)
Date:      2026-12-04

Options assessed (DA-25-4)
--------------------------
Option A — REMAIN: defaults stay as disclosed carried behaviour.
Option B — REFUSE-AND-REQUIRE: empty PerspectiveRef / KnowledgeRef refused
  typed (ET-1); explicit refs mandatory at Engram craft.
Option C — GOVERN/LIMIT: defaults retained but rendered with an explicit
  placeholder marker, or configurable.

Replay impact analysis (ER-25-3)
--------------------------------
- Option A: unchanged. Replay reads recorded lineage; dangling default
  references surface as resolution absence (FF-4-adjacent, disclosed).
- Option B: no change to replay machinery (ReplayLoad / ReplayProvenanceOf
  read recorded values and are indifferent to how they got there). No
  persisted programme estate contains default references — the programme is
  at foundation phase; only ephemeral test corpora exist. Post-change, replay
  of any record is unaffected; new records simply cannot contain dangling
  defaults. Dark posture RAT-B5-4D-1 changes semantics: "missing perspective
  carries the disclosed default" becomes "missing perspective refused at
  craft" — the dark-path estate would be re-pinned to the refusal, which is
  strictly stronger (the disclosed posture exists only because the default
  exists).
- Option C: replay must interpret the placeholder marker — new semantics, in
  tension with the non-goal of no new semantics (Foundation Validation
  commission NG-10 posture; WS-D owns interpretation).

Contract impact analysis (ER-25-4)
----------------------------------
- Options A and B: NO contract change. The FA-ENGRAM record shape
  (PerspectiveContributors · SourceKnowledge as record-reference sets) is
  unchanged; only the craft-side population rule changes. registergen would
  show an empty diff for Option B (no register amendment).
- Option C: requires a contract-level marker field or vocabulary — a register
  amendment, new invariant pressure, and a new concept ("placeholder marker")
  that the three-way confidence separation precedent (M-B5-3-F2) warns against
  proliferating.
- Generated fixtures (PL-9) are unaffected under all options: fixture sample
  identifiers are independent of the craft default.

Migration impact analysis (ER-25-5)
-----------------------------------
- Persisted estate: NONE exists in programme records (foundation phase). No
  data migration is required under any option. This is the decisive migration
  fact — the cost of Option B is at its lifetime minimum now and rises with
  every future persisted Engram.
- Code: Option B is two refusal branches at the existing choke point
  (craft.go PL-1/PL-2 sites) plus CLI help-text updates. The explicit-ref
  posture is already proven in-repo (engramlineage_test.go:101).
- Tests: operator estates that omit PerspectiveRef/KnowledgeRef would set
  explicit values (mechanical, bounded — attributedRequest / completedAttributedEvent
  helpers can set them once). TestMB25CraftDefaultProvenanceDisclosure and the
  RAT-B5-4D-1 posture in engramlineage_test.go would be re-pinned from
  "disclosed default carriage" to "typed refusal". behaviour/engramlineage
  and FV-D7/FV-D8 matrix rows updated accordingly.
- CLI: `lattice engram create` would require --perspective and --knowledge
  (currently optional). Operator-visible breaking change — bounded, disclosed
  in release notes of the implementing act.
- Audit: Option B strictly improves auditability (M5-D3 §Audit impact).

Risk comparison
---------------
| Risk | A Remain | B Refuse | C Govern/Limit |
|---|---|---|---|
| PI-1 residual tension persists | Yes (per-act exemption covers unbounded future artefacts) | Eliminated | Partial (marker semantics new) |
| Audit ambiguity declared-vs-default | Persists | Eliminated | Reduced (marker visible) |
| Migration cost | None | Minimal now, rising over time | Contract + machinery cost now |
| Doctrine consistency (M-B2-3 refusal posture · M-B4-6 precedent) | Anomalous | Consistent | Partial |
| New semantics | None | None | Some (WS-D tension) |

Recommendation
--------------
Option B (Refuse-And-Require) — lowest long-term cost, zero contract change,
no new semantics, consistent with the established DG-08 refusal posture and
the M-B4-6 cutover precedent. Migration must occur while no persisted
programme estate exists. If the Authority prefers to preserve operator
ergonomics, Option C is viable but carries contract and semantics cost that
the foundation findings do not justify. Option A leaves the only carried
provenance finding permanently unresolved.
