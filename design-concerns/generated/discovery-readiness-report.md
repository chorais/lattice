# Lattice discovery readiness report

- Operation: `DOCS-DISCOVER-SKILL-01`, discovery only; pass 04 (`DOCS-DISCOVER-04`), a targeted delta refresh of pass 03.
- Request timestamp: `2026-12-09`.
- Project root: `/Users/calum.shaw-mackay/dev/lattice`.
- Website root: `/Users/calum.shaw-mackay/dev/website`.
- Provenance: [design-concerns summary](./design-concerns-summary.json).
- Inventory and method: [discovery report](./discovery-report.md).

Readiness is an evidence-based assessment, not approval or a lifecycle
transition. Ratings are exclusively **NONE, LOW, MEDIUM, HIGH, COMPLETE**.
Unknown evidence is described in findings rather than used as a rating.
This report carries the pass-03 readiness assessment forward and records only
the pass-04 delta: the closure of the recorded LRV-S10 authority-act absence
and the recording of run lessons on the two LRV observed-case stories. All
other readiness findings are preserved unchanged.

## Readiness summary

| Category | Rating | Basis and principal blockers |
|---|---|---|
| Lexicon Readiness | MEDIUM | 58 concepts / 50 Recorded with definitions; 30 anchored source descriptions; same 8 definitions Missing; dedicated lexicon Missing |
| Pattern Readiness | MEDIUM | 27 patterns, 16 Recorded repeated structures (up from 8); topology/diagram/example packages still incomplete |
| Journey Readiness | MEDIUM | 11 Recorded technical workflows (up from 5); no audience adoption journeys or complete staged coverage |
| Story Readiness | LOW | 9 Candidate titles including 2 evidence-backed LRV observed cases that now carry recorded run lessons; 0 complete project narratives; LRV-S10/S11 authority acts of record found (DISPOSITION-01/02 PASS); project adoption remains Unresolved |
| Interview Readiness | MEDIUM | 93 candidates; TOP retired, TEN closed, AUTH hold, SIG active, D-WSFS gate added; no interviews executed this pass |
| Reference Readiness | HIGH | 43 bounded surfaces, 39 Implemented; re-evaluation/lifecycle execution flipped to Implemented (demonstration CLIs); WS-F/WS-S Not Started |
| Graph Readiness | LOW | 9 explicit relationships unchanged; missing definitions and coverage/degree gates still block |
| Documentation Generation Readiness | MEDIUM | Bounded evidence-backed generation possible via the DOCS-V1 pipeline; complete standalone documentation generation is not established |
| Publication Readiness | LOW | Generated Lattice site subtree exists from earlier passes; regeneration from the pass-04 inventories, validation and publication evidence pending |

## Lexicon Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json). All 24 required
initial terms and all ten protected terms remain inventoried. Twenty concepts
were added from WS-B..WS-E and LRV evidence, bringing the inventory to 58
concepts: 50 Recorded with definitions or explicitly scoped discovery
summaries, 8 Candidate name-only records. Thirty concepts carry anchored
source descriptions; overall source-description count is unchanged at 30
because the new records are largely implementation-scoped summaries.

The eight definitions Missing since pass 02 remain: Topology, Cluster,
Narrative, Tension, Resolution, Belief, Signal and Consensus. Topology's
definition is still null and no confirmed relationships are recorded for it.

Safe use: retain source excerpts and scope/boundary evidence for later review;
use the new Recorded concepts as evidence-backed nodes for behaviour,
understanding-generation, governance-decision-execution, re-evaluation and LRV
content, keeping their implementation scope explicit.
Blocked: claiming a complete canonical lexicon, promoting Candidate records,
inventing definitions for the eight Missing terms, or treating
implementation-scoped summaries as universal meanings. The dedicated lexicon
entry directory remains Not Found.

## Pattern Readiness: MEDIUM

Evidence: [pattern inventory](./discovered-patterns.json). Sixteen patterns
are Recorded repeated structures/behaviours, up from eight. The eight new
patterns (Zero Grant Paths; Declared, Never Inferred; The Record Records,
Never Exercises; The Journal Is The Trust Surface; Candidate, Decision,
Execution Held Apart; Conditions Never Records; Addressability Is Not
Authority; Monotonic Narrowing) are supported by WS-D..WS-E implementation
evidence and strengthen the governance/behaviour narrative.

Safe use: carry found names and source structures as evidence; generate
pattern pages for Recorded patterns with their excerpts and boundaries.
Blocked: complete canonical pattern packages (topology, indicators, examples)
are still not established; name/example candidates must not be promoted;
shared illustrations do not settle project pattern meanings.

## Journey Readiness: MEDIUM

Evidence: [journey inventory](./discovered-journeys.json). Eleven Recorded
technical workflows (five preserved, two updated, six new) now expose steps,
observable outputs and limitations across behaviour dispatch, understanding
generation, governed re-evaluation, lifecycle progression, operator craft,
LRV corpus runs and fidelity/structural-absence assurance. The six inspiration
candidates remain Candidate with no audience mapping.

Safe use: generate technical workflow journeys from the recorded sequences;
preserve request/response behaviour and limitations.
Blocked: full audience adoption journeys. No journey has evidenced explicit
audience mapping, complete discovery/adoption/expansion/outcome stages, or
the required five-concept, three-pattern and two-story coverage. The shared
Researcher Journey remains an illustrative format example.

## Story Readiness: LOW

Evidence: [story inventory](./discovered-stories.json). Nine project story
titles are Candidate. The two observed-case candidates
(`story-lrv-golden-refusals`, `story-lrv-adversarial-inducement`) are grounded
in captured LRV test evidence and are materially stronger than the seven
preserved title-only records. Eighteen separate example-evidence records
(sixteen preserved, two new governance-record entries) support them. No
complete project narrative exists: the seven preserved titles carry no
narrative fields, and the two LRV observed cases remain Partial.

The pass-03 evidence gap is **closed**: Chorais files
`AUTHORITY-ECOS-F-15-LRV-S10-COMMISSION-01.md` (with ADDENDA-01/02) and
`AUTHORITY-ECOS-F-15-LRV-S10-DISPOSITION-01.md` — Disposition **PASS**, S10
**COMPLETE · ACCEPTED** — and `AUTHORITY-ECOS-F-15-LRV-S11-DISPOSITION-02.md`
records the S11 final disposition **PASS** with EX-L1..EX-L6 designated
Canonical Lattice Examples. The governance outcome of the LRV-S10 run is no
longer Unknown. Recorded run lessons (the PB-1 transport recommendation; the
AF-1/AF-5 adversarial findings and the structural-exclusion position) are now
carried on both stories with line-anchored sources. The stories remain
observed-case Candidates, not complete narratives or ratified case studies:
project narrative, audience mapping and project adoption remain genuinely
absent from every source.

Safe use: retain title and example evidence with provenance; reference the LRV
candidates as evidence-backed draft narratives.
Blocked: claiming project narrative readiness, fabricating participant
outcomes or lessons, or promoting stories without recorded authority.

## Interview Readiness: MEDIUM

Evidence: [interview candidates](./interview-candidates.json). Ninety-three
records: the 72-record pass-02 baseline is preserved (no reclassifications;
seven rationale updates) and 21 new `d3-` records cover WS-B..WS-E and LRV
evidence. Gate D-WSFS holds WS-F/WS-S interview work until programme Authority
starts those workstreams. Lifecycle gates: TOP capture complete (retired per
D-TOP), TEN closed at Level 2 (retired per D-TEN), AUTH Open - Active Hold
(D-HOLD), SIG Active (D-SIG).

Safe use: docs-interview can operate over the prioritised, gate-respecting
candidate set.
Blocked: no interviews were executed this pass; the `d3-` records have not
been reconciled into candidate programmes; the eight Missing definitions
still require source-owner decisions, most critically protected Topology and
Tension.

## Reference Readiness: HIGH

Evidence: [reference inventory](./discovered-reference-surfaces.json).
Forty-three bounded surfaces (25 preserved, 4 updated, 18 new): 39 Implemented
and 4 Recorded. Re-evaluation/lifecycle execution flipped from Unknown to
**Implemented (demonstration CLIs)**. New surfaces cover behaviour dispatch,
understanding generation, evolution/lifecycle machinery, governance decision
execution, confidence family registry, fidelity checks, structural absence,
operator craft and LRV.

Not COMPLETE: nine categories remain unestablished — seven Unknown or
Deferred (public REST/HTTP API, public SDK, webhooks/public event API,
production deployment guide, remote/distributed/mesh runtime,
provider update/delete/index/pagination/multi-record transactions, and
related deferred items) plus **WS-F (Services & Surfaces) and WS-S
(Security / Identity / Trust), recorded Not Started (Future Direction)** per
programme Authority. Live PostgreSQL certification was not run. Internal Go
APIs are not a public SDK, and Implemented is not fresh certification.

## Graph Readiness: LOW

Evidence: [explicit relationships and concepts](./discovered-concepts.json),
[constraints](./design-concerns-summary.json). The nine explicit
source-backed relationships are unchanged. The larger concept inventory
improves potential node coverage but does not add confirmed typed edges.

Safe use: retain the bounded evidence subset and its explicit relationships;
prepare node material for the 58 concepts.
Blocked: calling a full graph complete or valid. Missing definitions, journey
adoption/stage coverage, story completeness, degree >= 3 and absence of
orphans are not established. Inventory `related` associations are not typed
edges. No graph validation was performed by discovery.

## Documentation Generation Readiness: MEDIUM

Evidence: the seven inventories plus the evidence register provide
substantially more complete material than pass 02: 50 Recorded concepts with
definitions, 16 Recorded patterns, 11 technical journeys, 43 reference
surfaces (39 Implemented) and 72 direct excerpts. The existing DOCS-V1
generation pipeline can produce bounded, evidence-backed pages from this
material with explicit Candidate/Partial/pending states.

Blocked: full standalone documentation generation. The eight Missing
definitions, zero complete narratives, absent adoption journeys and nine
explicitly unestablished reference categories mean a complete documentation
set would still be placeholder-heavy. Generated content must remain a
projection of evidence, not authority, and must not claim WS-F, WS-S, mesh or
server capability.

## Publication Readiness: LOW

Evidence: `website/lattice/generated/` exists from earlier generation passes;
the pipeline is reproducible and owned-paths-only. Refreshed regeneration with
the pass-03 overlay, validation, navigation checks and publication evidence
are pending and are separate operations.

Blocked: publication approval. Content must be regenerated from the refreshed
inventories, validated for truthfulness (especially the WS-F/WS-S Future
Direction posture and the Candidate story states), and accompanied by
generation artifacts before any publication claim.

## Recommended Next Activity

1. Run the commissioned **source-owner documentation audit** (`DOCS-AUDIT-01`)
   over this evidence package, including the longitudinal pass-02 -> pass-03
   comparison.
2. Regenerate the Lattice site from the refreshed inventories via the DOCS-V1
   pipeline, with generated content in `website/lattice/generated/` only.
3. Keep WS-F and WS-S recorded as **Not Started (Future Direction)** in all
   generated content until programme Authority starts those workstreams.
4. Route the eight Missing definitions (especially protected Topology and
   Tension) to docs-interview / recorded source-owner decisions rather than
   discovery inference. The LRV-S10 authority gap recorded by pass 03 and
   DOCS-AUDIT-01 is closed by this pass.

## Recommended Next Skill

**`docs-audit`** (commissioned this cycle), then `docs-graph`/`docs-generate`
within the separately authorised DOCS-V1 pipeline. These are recommendations;
audit and generation were not executed by discovery.

## Blocked Activities

- Full contract-compliant graph promotion while definitions, narratives and
  meaningful degree/coverage evidence are Missing.
- Claiming WS-F, WS-S, mesh, server, SDK or event-delivery capability in any
  generated or published content.
- `docs-publish` before validated regenerated content and publication
  evidence.
- Source, governance or human-owned website mutation during discovery (the
  SIG evidence re-anchor is the sole recorded exception and is documented).

## Assessment limitations

Found means source evidence exists, not fresh runtime verification. Unknown/
Missing/Unresolved states are explicit, and Candidate records are not
canonical lifecycle acts. This report reports readiness; it does not perform
any authority act or execute another documentation skill.
