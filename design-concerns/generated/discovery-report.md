# Lattice documentation discovery

- Operation: re-execution of `DOCS-DISCOVER-SKILL-01`, discovery only; pass 04 (`DOCS-DISCOVER-04`).
- Request timestamp: `2026-12-09`.
- Project root: `/Users/calum.shaw-mackay/dev/lattice`.
- Website root: `/Users/calum.shaw-mackay/dev/website`; publication context only.
- Lattice revision: `c071e980301bc976b4f409ac5c6687bd75deff5f` (working tree also carries uncommitted/untracked work; the new excerpts were line-verified against the current working tree).
- Website revision: `e0da87ea314a877a6459a36f1c4201e005c30715`.
- External architecture/skill revision: `16011025cf005a6de60b2965513cca634c654152` (Chorais).

## Scope

This pass is a **targeted delta refresh** against the `DOCS-DISCOVER-03`
baseline captured at Lattice `eceb3014`. Its commission is narrow: verify
whether evidence recorded as unavailable by pass 03 — specifically the absence
of a recorded authority act for the LRV-S10 run — is now closable from the
current Chorais evidence estate, and record only what the evidence supports.
No other inventory area was re-discovered; concepts, patterns, audiences,
journeys, reference surfaces, interview candidates and the pass-03 story
scenario/conflict/understandingEvolution/resolution fields are preserved
byte-unchanged. Programme Authority context is respected and unchanged:
**WS-F (Services & Surfaces) and WS-S (Security / Identity / Trust) are Not
Started**, and the programme posture is **standalone completeness before mesh
and server needs**.

The required documentation contracts and principles were re-read; the five
mandatory design concerns and the shared contracts were confirmed unchanged in
substance from pass 03. Discovery order (Invariants → Theme → Lexicon →
Audience Model → Concepts → Patterns → Journeys → Stories → References) was
preserved by carrying the pass-03 inventories forward before applying the
recorded delta. Truthfulness findings remain Found / Not Found / Unknown.

## Delta recorded

1. **The LRV-S10 authority-act absence is closed (was pass-03/audit-01 HIGH
   evidence gap).** Chorais now files, verbatim, at
   `.fugue/history/ECOS-ecosystem-expansion/ECOS-F/`:
   - `AUTHORITY-ECOS-F-15-LRV-S10-COMMISSION-01.md` with
     `…-COMMISSION-01-ADDENDUM-01.md` (Deterministic Estate Definition,
     Verification Protocol & Decision-Indeterminacy Handling) and
     `…-COMMISSION-01-ADDENDUM-02.md` (Decision-Indeterminacy Test Cases &
     Deterministic Replay Fixtures); and
   - `AUTHORITY-ECOS-F-15-LRV-S10-DISPOSITION-01.md` — Disposition **PASS**;
     **S10 — COMPLETE · ACCEPTED** (line 34).
   The corresponding `unavailable_evidence` item ("Recorded authority act for
   the LRV-S10 run … outcome Unknown") has been removed from the story
   inventory; the governance outcome of the LRV-S10 run is no longer Unknown.

2. **The S11 self-demonstration track is accepted and designates canonical
   examples.** `AUTHORITY-ECOS-F-15-LRV-S11-DISPOSITION-02.md` records the
   Runtime Self-Demonstration Track final disposition **PASS**: S11-LIVE
   executed 120/120 live runs successfully; **EX-L1..EX-L6 are designated
   Canonical Lattice Examples** (line 88), joining EX-SUN and EX-P1..P5;
   Architecture Discovery is recorded **COMPLETE**. Recorded as Found
   governance-record example evidence; no new capability is claimed (the
   Authority's own determination is that no new capability, architecture,
   governance or contract change arises).

3. **Recorded run lessons are carried on the two LRV observed-case stories**
   (previously listed in `missing_material` as not discovered):
   - `story-lrv-golden-refusals` — the PB-1 transport lesson of record:
     "Carry the PB-1 transport lesson into any future thinking-model
     execution (disable the channel or raise num_predict; keep the posture
     disclosure)" (`LLM-all-reports.md#L652`, advisory Phase 2
     recommendation in a REVIEW-READY analysis report; not adopted policy).
   - `story-lrv-adversarial-inducement` — the recorded findings AF-1 and AF-5
     of `LLM-A-D5-adversarial-findings-report.md` (#L36, #L69) and the
     structural-exclusion position (#L134): the provider declined the VP-A
     inducement in 5/5 scenarios; the refusal floors were **not** exercised
     live (provider compliance is provider-behaviour evidence, not runtime
     proof); absence was disclosed rather than invented.
   Both stories' `missing_material` reduces to
   `["project narrative", "audience mapping", "project adoption"]` — which
   remain genuinely not present in any source. `narrative_state` stays
   **Partial** and the stories stay **Candidate**; no narrative, participant,
   adoption or authority outcome was invented.

4. **Evidence register extended** from 72 to 79 direct excerpts (E73..E79):
   the S10 commission header, the S10 disposition decision line, the S11
   canonical designation, the PB-1 lesson line, and the AF-1 / AF-5 /
   structural-exclusion finding lines. All new excerpts were line-verified
   verbatim against the current Lattice and Chorais working trees before
   recording.

## Inventory (unchanged except as recorded above)

| Inventory | Count | Qualification |
|---|---:|---|
| Concepts | 58 | Preserved byte-unchanged from pass 03 |
| Patterns | 27 | Preserved byte-unchanged from pass 03 |
| Audiences | 9 | Preserved byte-unchanged from pass 03 |
| Journeys | 17 | Preserved byte-unchanged from pass 03 |
| Project story candidates | 9 | 7 preserved titles + 2 LRV observed cases; both LRV cases now carry recorded lessons; all remain Candidate; 0 complete project narratives |
| Separate project example evidence | 18 | 16 preserved + 2 new governance-record entries (S10 disposition; S11 canonical designation) |
| Shared format examples | 2 | Preserved; illustrative only |
| Reference surfaces | 43 | Preserved byte-unchanged from pass 03 |
| Unestablished reference categories | 9 | Preserved; WS-F and WS-S remain **Not Started (Future Direction)** |
| Direct evidence excerpts | 79 | 72 preserved + 7 new; verbatim, line-anchored |
| Interview candidates | 93 | Preserved byte-unchanged from pass 03 |
| Explicit relationship evidence | 9 | Preserved; unchanged |

## Gaps, uncertainties and potential orphans

- The pass-03 gap register is otherwise unchanged: the eight Missing
  definitions (Topology, Cluster, Narrative, Tension, Resolution, Belief,
  Signal, Consensus), the nine explicit relationships, the Missing lexicon,
  the incomplete journey adoption stages and the invariant line 41 residual
  all remain as recorded by pass 03.
- The two LRV observed-case stories still lack a project narrative, audience
  mapping and project adoption. The executed-run evidence cannot close these:
  they require observed human/organisational adoption material, which does
  not exist in any source and must not be invented.
- The seven conceptual story titles remain title-only candidates with shared
  instructional examples; unchanged by this pass.
- Interview debt is unchanged; the 21 `d3-` records remain unreconciled, and
  gate D-WSFS still holds WS-F/WS-S interview work.

## Mutations

Generated discovery outputs only, under
`design-concerns/generated/docs-discover-04/`. No source record, design
concern, governance state or historical manifest was modified. No graph,
website, runtime certification or publication was performed by discovery.

## Completion checks

The required artifacts are present in this directory:
`design-concerns-summary.json`, `discovered-concepts.json`,
`discovered-patterns.json`, `discovered-audiences.json`,
`discovered-journeys.json`, `discovered-stories.json`,
`discovered-reference-surfaces.json`, `evidence-register.json`,
`interview-candidates.json`, `discovery-report.md`,
`discovery-readiness-report.md` and this pass's `discovery-manifest.json`.
All JSON documents parse-validated; the single unavailable-evidence removal
was verified by count (5 → 4); new excerpt line numbers were verified against
the source files at recording time.

Result: **PASS** for the delta recorded above. Downstream readiness is
assessed separately in the [readiness report](./discovery-readiness-report.md).
