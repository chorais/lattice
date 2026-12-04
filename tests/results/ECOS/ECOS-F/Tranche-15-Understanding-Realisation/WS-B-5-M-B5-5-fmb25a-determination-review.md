ECOS-F:15 · WS-B-5 · M-B5-5 Milestone Receipt
F-MB25-A Determination
=============================================

Milestone: M-B5-5 F-MB25-A Determination
Workstream: WS-B-5 Engram Contract Completion
Parent act: AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01
Mandate:    AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-ADDENDUM-04
            (transmitted header read ADDENDUM-03 — numbering collision with
            the executed M-B5-4 commission; filed as ADDENDUM-04, flagged for
            Authority confirmation)
Scope:      F-MB25-A Craft Default Provenance — disposition package
Status:     COMPLETE · REVIEW-READY
Date:       2026-12-04
Posture:    UNCOMMITTED (rides the next WS-B-5 preservation grant)

Milestone posture
-----------------
M-B5-5 is a determination milestone: it produces the fully evidenced package
from which the Authority can decide whether provenance defaults remain,
are governed, or are removed. No behavioural change was made, no register
amendment occurred, no contract changed, no test was re-pinned. The existing
defaults remain lawful, disclosed, test-pinned carried behaviour until the
Authority determines otherwise (no silent behavioural change — WS-B-5
commission §5).

Deliverables filed (this directory)
-----------------------------------
- WS-B-5-M5-D1-craft-default-provenance-survey.md — exhaustive location
  inventory: the production defaults are exactly two sites
  (internal/operator/craft.go:462 PerspectiveRef → fa-perspective-000;
  craft.go:466 KnowledgeRef → fa-assertion-000), rendering into
  PerspectiveContributors / SourceKnowledge. Adjacent surface classified
  (placeholder note maps, empty lineage maps, refusal-gated DP-ID-E set,
  retired identity placeholder out of scope) plus non-production sample
  occurrences (restart seeds, behaviourgen edit base, generated fixtures,
  test corpora). No hidden default path exists.
- WS-B-5-M5-D2-provenance-default-usage-matrix.md — usage surfaces
  (Session.Create single choke point · CLI optional flags · dark posture
  RAT-B5-4D-1) mapped to values, mechanisms and test pins
  (TestMB25CraftDefaultProvenanceDisclosure; engramlineage_test.go:305-310
  incl. the dangling-by-design Store.Exists == false pin). Test estates
  relying on the defaults enumerated; explicit-ref posture already proven
  in-repo (engramlineage_test.go:101).
- WS-B5-M5-D3-pi1-impact-assessment.md — DA-25-2: no PI-1 violation as
  disclosed (explicit attributable governance carve-out satisfied; residual
  per-act-vs-per-artefact tension identified). DA-25-3: placeholders, not
  provenance. Audit impact: persisted records cannot distinguish declared
  from defaulted references.
- WS-B-5-M5-D4-migration-impact-assessment.md — options A Remain / B
  Refuse-And-Require / C Govern-Limit assessed across replay, contract,
  migration, audit and risk. Option B: zero contract change, zero new
  semantics, minimal migration (no persisted estate exists — lifetime-minimum
  cost now), consistent with M-B2-3 refusal posture and M-B4-6 precedent.
- WS-B-5-M5-D5-authority-determination-proposal.md — DA-25-1..5 answered;
  AC-25-1..6 satisfied; recommendation: REMOVE the craft defaults
  (refuse-and-require), implementation only after the Authority's
  determination act.

Acceptance criteria
-------------------
AC-25-1..AC-25-6: all SATISFIED (detail in M5-D5 §Acceptance criteria
position). The Authority can adopt, amend or remove the defaults without
ambiguity.

Gates (fresh this session)
--------------------------
No register or code change was made, so the gates from this session's
foundation validation remain the operative evidence; re-confirmed key facts
by inspection: grep inventory (craft.go sole production occurrence),
engramlineage_test.go:310 dangling pin, CLI flag optionality
(cmd/lattice/lifecycle.go:112-113), craftProvenanceOf refusal gating.

Awaiting the Authority's determination of M-B5-5 (adopt / amend / remove).
Until determined, F-MB25-A remains MINOR · DISCLOSED · TEST-PINNED, carried.
