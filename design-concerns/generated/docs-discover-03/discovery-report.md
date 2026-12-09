# Lattice documentation discovery

- Operation: re-execution of `DOCS-DISCOVER-SKILL-01`, discovery only; pass 03 (`DOCS-DISCOVER-03`).
- Request timestamp: `2026-12-09`.
- Project root: `/Users/calum.shaw-mackay/dev/lattice`.
- Website root: `/Users/calum.shaw-mackay/dev/website`; publication context only.
- Lattice revision: `eceb3014ab9d0892de714928a1c3dc0753571627` (working tree also carries uncommitted and untracked implementation work, including `cmd/lrv/`, `internal/confidence/`, `internal/descriptor/` and `internal/journal/`).
- Website revision: `e0da87ea314a877a6459a36f1c4201e005c30715`.
- External architecture/skill revision: `611318a8f8cca3e31c86311977f42327e6c70b5f` (Chorais).

This pass is a delta refresh against the `DOCS-DISCOVER-02` baseline captured at
Lattice `55c975954eb8d2247938973a74c2a40b26cb5e81`, refreshed to Lattice
`eceb3014ab9d0892de714928a1c3dc0753571627`. It covers the work realised under
WS-B (Behaviour), WS-C (Behaviour layer), WS-D (Understanding generation) and
WS-E (Evolution layer), plus the untracked Lattice Realisation Validation (LRV)
tooling. Discovery completion and downstream readiness are separate findings;
see the [readiness report](./discovery-readiness-report.md).

## Scope and evidence discipline

The amended skill and shared contracts/principles were re-read; all five
mandatory Lattice design concerns and their README were read. Discovery
followed **Invariants -> Theme -> Lexicon -> Audience Model -> Concepts ->
Patterns -> Journeys -> Stories -> References**, preserving the pass-02
baseline inventories and recording only evidence-supported additions and
updates. Programmatic programme context recorded by Authority was respected:
**WS-F (Services & Surfaces) and WS-S (Security / Identity / Trust) are Not
Started**, and the programme posture is **standalone completeness before mesh
and server needs**.

Truthfulness findings are Found, Not Found or Unknown. Incomplete evidence is
additionally marked Missing, Unresolved or Candidate. No definitions, semantic
edges, stories, journey stages or capabilities were created by discovery.

## Inventory

| Inventory | Count | Qualification |
|---|---:|---|
| Concepts | 58 | 38 baseline preserved, 20 new; 50 Recorded, 8 Candidate; 30 anchored source descriptions; 8 definitions Missing |
| Initial required terms | 24 | All inventoried; 16 have source descriptions |
| Protected terms | 10 | All inventoried; 8 have source descriptions; Topology definition remains null |
| Patterns | 27 | 19 preserved (5 extended), 8 new; 16 Recorded repeated structures, 11 name/example candidates |
| Audiences | 9 | Preserved; 4 records extended with WS-B..WS-E evidence; actual audience demand remains Unknown |
| Journeys | 17 | 11 Recorded technical workflows (5 preserved, 2 updated, 6 new); 6 inspiration candidates preserved |
| Project story candidates | 9 | 7 preserved titles plus 2 new observed-case candidates (`story-lrv-golden-refusals`, `story-lrv-adversarial-inducement`); all Candidate; 0 complete project narratives |
| Separate project example evidence | 16 | 8 preserved plus 8 new LRV/test-evidence records |
| Shared format examples | 2 | Researcher Journey and Two Architects Disagree remain illustrative only |
| Reference surfaces | 43 | 25 preserved (4 updated), 18 new; 39 Implemented, 4 Recorded |
| Unestablished reference categories | 9 | 7 Unknown, plus WS-F and WS-S recorded **Not Started (Future Direction)** |
| Direct evidence excerpts | 72 | `evidence-register.json`; verbatim, line-anchored |
| Interview candidates | 93 | 72 pass-02 baseline preserved + 21 new `d3-` records; gate D-WSFS added |
| Explicit relationship evidence | 9 | Unchanged; source-backed statements, not a generated graph |

The 20 new concepts are: Addressing, Behaviour Handler Framework, Confidence
Family Registry, Determination Record, Discovery Chain, Fidelity Check (C-12),
Governance Decision Execution, Governance Role Foundation, Lattice Realisation
Validation (LRV), Lens Chain Execution, Lifecycle Machinery (ECOS-LIFECYCLE),
Operator Estate, Perspective Execution, Platform Surface, Re-Evaluation
(RE-EVALUATE), Registry (WS-14-A Realisation), Repository Layer, Stimulus
Surface, Structural Absence and Understanding Generation. The 8 new patterns
are: Addressability Is Not Authority; Candidate, Decision, Execution Held
Apart; Conditions Never Records; Declared, Never Inferred; Monotonic
Narrowing; The Journal Is The Trust Surface; The Record Records, Never
Exercises; and Zero Grant Paths. The 6 new journeys cover Fidelity and
Structural-Absence Assurance, Governed Re-Evaluation Execution, LRV Corpus
Run, Lifecycle Machinery and Progression, Operator Craft Session and Stimulus
Dispatch and Behaviour Execution.

## Meaning and capability boundaries

1. **Programme boundary is authoritative.** WS-F (Services & Surfaces) and
   WS-S (Security / Identity / Trust) are **Not Started** per programme
   Authority. They are recorded as Future Direction only. No public REST
   server, SDK, webhooks/event delivery, identity provider or trust
   federation capability exists. Mesh and server needs are explicitly
   deferred behind standalone completeness.
2. **WS-B..WS-E evidence is bounded implementation existence.** Behaviour
   handlers, understanding generation, evolution/lifecycle machinery,
   governance decision execution, re-evaluation, confidence family registry,
   fidelity checks, structural absence and LRV tooling are Recorded/Implemented
   as bounded surfaces. Implemented is not fresh certification, production
   fitness or public service exposure.
3. **Re-evaluation/lifecycle execution flipped to Implemented** via
   demonstration CLIs only. Enumeration and demonstration are not indexing,
   pagination, distributed execution or provider in-place update/delete.
4. **Governance semantics unchanged and reinforced.** New pattern evidence
   (Zero Grant Paths, Declared Never Inferred, The Record Records Never
   Exercises, The Journal Is The Trust Surface, Candidate Decision Execution
   Held Apart, Addressability Is Not Authority) confirms that engines propose,
   records transcribe, and the journal records rather than exercises.
5. **LRV stories are observed-case Candidates.** The `story-lrv-*` records
   are grounded in captured test evidence, but the LRV-S10 results directory
   has no corresponding AUTHORITY record found in Chorais; its governance
   outcome is **Unknown**. These are not complete project narratives.
6. **SIG comparative evidence was re-anchored on 2026-12-09** against Lattice
   `eceb301` after source drift (`d165421`). Excerpts were re-verified
   verbatim at the recorded lines; `previous_sha256` and re-anchor notes were
   added. The historical `comparison-manifest.json` was left untouched.
7. **Carried-forward boundaries.** Assertion remains atomic canonical
   Knowledge; Confidence is strength of belief, not truth or authority;
   Understanding separates Results/Candidates/Signals from Engram
   construction; schema is not governance; trust is evaluated at use;
   persistence surfaces remain bounded. Internal Go APIs are not a public SDK.

## Gaps, uncertainties and potential orphans

- A dedicated Lattice lexicon is still **Missing**. Eight definitions remain
  Missing with meanings Unknown/Unresolved: Topology, Cluster, Narrative,
  Tension, Resolution, Belief, Signal and Consensus. Topology remains null
  with no confirmed relationships despite the completed TOP capture.
- New concept records are Recorded evidence entries with anchored excerpts;
  they are not lifecycle promotions, and several are name-scoped
  implementation summaries rather than universal definitions.
- All 9 project stories remain Candidate with no complete narrative. The two
  new LRV candidates carry example evidence but no recorded authority act.
- No journey has explicit audience adoption mapping, complete stages, or the
  required concept/pattern/story coverage. The 11 technical workflows are
  source sequences, not adoption narratives.
- Unestablished reference categories grew to 9 because WS-F and WS-S were
  explicitly recorded **Not Started (Future Direction)** alongside the seven
  previously Unknown/Deferred categories.
- The invariant line 41 `design-concerns/lattice/` residual inconsistency
  remains **Unresolved**, unchanged from pass 02.
- Inventory `related`/audience associations remain contextual associations,
  not typed semantic edges. Only the nine explicit relationship evidence
  records are confirmed source statements. Sparse concepts (e.g. Consensus,
  Polarisation) remain **potential orphans**; no edges were invented.
- Interview candidates: 93 records now exist. Gate D-WSFS was added so that
  WS-F/WS-S interview work is held until programme Authority starts those
  workstreams. The large aggregate register's `d3-` records have not been
  reconciled into candidate programmes.

## Ownership and outputs

All required discovery artifacts are beneath this directory:

- [Design concerns, provenance and conflicts](./design-concerns-summary.json)
- [Concepts and explicit relationship evidence](./discovered-concepts.json)
- [Patterns](./discovered-patterns.json)
- [Audiences](./discovered-audiences.json)
- [Journeys](./discovered-journeys.json)
- [Stories and separate examples](./discovered-stories.json)
- [Reference surfaces](./discovered-reference-surfaces.json)
- [Direct evidence excerpts](./evidence-register.json)
- [Interview candidates](./interview-candidates.json)
- [This discovery report](./discovery-report.md)
- [Separate readiness report](./discovery-readiness-report.md)
- [Discovery manifest](./discovery-manifest.json)

No source/design-concern input, governance state or historical manifest was
modified, except the SIG evidence re-anchor recorded above. No graph,
website, runtime certification or publication was performed by discovery.

## Completion checks

Discovery gates are complete: mandatory inputs read; all inventories, the
evidence register, interview candidates and both reports produced; explicit
missing/uncertain states retained; current provenance captured in the
[design-concerns summary](./design-concerns-summary.json).

These checks are artifact integrity checks, **not** execution of
`docs-validate`, graph validation, runtime tests or publication approval.

Result: **PASS** for the twelve artifacts above; nine JSON documents
parse-validated; inventory IDs unique within each inventory; counts consistent
with the manifest; readiness ratings within the allowed set; report links
resolve locally. Source worktree checks confirm the tracked inputs match the
pass-03 refresh state; the untracked implementation work and the generated
baseline directory are recorded in the manifest revision qualification.
