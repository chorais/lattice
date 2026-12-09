# Lattice audience health report

- Audit: `DOCS-AUDIT-01` (first formal audit).
- Audit date: `2026-12-09`.
- Evidence: [audience inventory](../docs-discover-03/discovered-audiences.json), concept/journey audience associations in the pass-03 inventories.

## Observations

1. **All nine required audiences are inventoried** (Individual, Researcher,
   Engineer, Architect, Team Lead, Executive, Governance, AI Builder,
   Integrator) with questions and entry-group evidence preserved from pass 02.
2. **Association balance (concepts):** Engineer 23, Governance 22, AI Builder
   16, Researcher 15, Architect 14, Integrator 11, Individual 6, Team Lead 4,
   Executive 3. Journeys map only to Engineer 10, Governance 7, Integrator 5,
   AI Builder 4.
3. **Actual audience demand remains Unknown.** The recorded posture is that
   intended questions and navigation do not establish observed users.
4. **Coverage improved on technical audiences**: WS-B..WS-E evidence
   strengthened Engineer/Governance/AI Builder associations; four audience
   records were extended this pass.
5. **No audience has goals evidence**: `goals_state` remains Missing/Unknown
   across the inventory; audience pages can only be generated from questions,
   not from documented goals.

## Risks

- **MEDIUM**: Executive (3), Team Lead (4) and Individual (6) concept
  associations are thin, and no journeys map to them at all. Executive and
  Team Lead pages would be question-only.
- **MEDIUM**: audience goals are Unknown, so audience health cannot be
  assessed against user needs — only against inventory balance.
- **INFO**: Engineer/Governance dominance reflects the programme's current
  standalone-completeness posture; it is expected, not a defect, while
  WS-F/WS-S (integration-facing surfaces) are Not Started.

## Recommendations

1. When WS-F work starts, revisit Integrator/Executive coverage; until then
   mark those audiences explicitly as future-facing in generated pages.
2. Capture audience goals through docs-interview for the three thinnest
   audiences before any audience-targeted navigation work.
3. Keep audience association counts as a longitudinal balance metric.
