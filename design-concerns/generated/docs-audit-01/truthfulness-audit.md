# Lattice truthfulness audit

- Audit: `DOCS-AUDIT-01` (first formal audit).
- Audit date: `2026-12-09`.
- Evidence: pass-03 inventories, SIG evidence re-anchor record, spot checks of the current generated site build, [discovery manifest](../docs-discover-03/discovery-manifest.json).

## Observations

1. **WS-F/WS-S posture is correctly recorded.** Services & Surfaces (WS-F) and
   Security / Identity / Trust (WS-S) are recorded **Not Started (Future
   Direction)** in the reference inventory, consistent with the programme
   Authority statement that the system is moving towards standalone
   completeness before mesh and server needs. No generated page claims mesh,
   server, public REST, SDK or webhook capability; spot checks found
   boundary-preserving wording ("No remote registry consultation or
   federation", "plugins:// has no local realised authority").
2. **Implemented is bounded.** Re-evaluation/lifecycle execution flipped to
   **Implemented (demonstration CLIs)** — explicitly demonstration-scoped, not
   production fitness. LRV surfaces are Recorded/Implemented as tooling, not
   certification. Live PostgreSQL certification was not claimed.
3. **Unknown is preserved, not laundered.** Topology definition null; LRV-S10
   governance outcome Unknown (no AUTHORITY record in Chorais); audience
   demand Unknown; zero complete narratives — all recorded as explicit
   Unknown/Missing/Candidate states rather than resolved.
4. **Definition integrity.** Zero definition drift across the 38 preserved
   concepts between passes; new concepts carry verbatim line-anchored
   excerpts (72 recorded in the evidence register).
5. **SIG comparative evidence re-anchor is documented.** Stale hashes were
   re-anchored on 2026-12-09 after source drift, with verbatim re-verification
   at the recorded lines and `previous_sha256` retained; the historical
   comparison manifest was left untouched. This is a disclosed mutation, not a
   silent rewrite.
6. **No capability inflation or marketing expansion detected** in concept,
   reference or gap pages of the current build.

## Risks

- **MEDIUM**: the LRV story candidates (`story-lrv-golden-refusals`,
  `story-lrv-adversarial-inducement`) rest on a run whose authority status is
  Unknown. If generated pages present them as observed case studies without
  the Candidate/Unknown qualifiers, the truthfulness posture degrades.
- **MEDIUM**: the risk surface grows with the programme: WS-F/WS-S Future
  Direction language must be maintained in every regeneration until Authority
  starts those workstreams.
- **LOW**: the nine unestablished reference categories are only visible via
  the gap register; surfacing them on the reference index would make the
  capability boundary visible at a glance.
- **INFO**: generated pages carry Draft/WorkingPosition lifecycle notices by
  construction; no Ratified escalation was found.

## Recommendations

1. Regenerate the site from the pass-03 inventories and re-run this audit's
   spot checks (grep for mesh/server/REST/SDK/webhook claims; verify WS-F/WS-S
   Future Direction wording) before any publication.
2. Never render the LRV stories as complete case studies; keep Candidate
   status and the LRV-S10 Unknown authority note visible on their pages.
3. Add the unestablished-categories section to the reference index.
4. Preserve the SIG re-anchor record as the model for future hash re-anchoring
   (verbatim verification + previous hash + note, no silent rewrite).
