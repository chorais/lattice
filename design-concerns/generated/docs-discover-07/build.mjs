#!/usr/bin/env node
// DOCS-DISCOVER-07 build script — auditable artefact of record.
//
// Extends the DOCS-DISCOVER-06 discovery estate with implementation-surface
// discovery (docs-discover Phase 8, amended 2026-12-10):
//   1. Nine pass-06 artefacts carried forward byte-unchanged (concepts,
//      patterns, journeys, audiences, stories, reference surfaces,
//      design-concerns summary, evidence register, interview candidates).
//   2. All 164 preserved evidence-register excerpts (E01..E164) re-verified
//      against the current working tree.
//   3. The dispositioned implementation register
//      (docs/contracts/implementation-register.md) parsed mechanically:
//      its three tables (45 Implemented, 6 Partial, 7 NotStarted) and its
//      States table are carried verbatim with their recorded line numbers.
//   4. Every code path cited in a non-NotStarted register row is verified to
//      exist in the lattice working tree before it is recorded as evidence;
//      any missing path is a register defect and fails this build.
//   5. discovered-implementation-surfaces.json emitted: candidate states only
//      — the dispositioned register remains the recorded source of truth.
//   6. Fresh manifest, discovery report and readiness report.
//
// Discipline: nothing is promoted, ratified or invented. The register's
// states are the states of record; this pass records their discovery-surface
// projection (with verified evidence paths) for the generation pipeline, and
// adds no state of its own. Generated website output is NOT touched by this
// script (regeneration is the website pipeline). The updated concept
// inventory is copied to the design-concerns generated baseline byte-for-byte
// (precedent: passes 05 and 06).

import { readFileSync, writeFileSync, copyFileSync, existsSync } from 'node:fs';
import { execSync } from 'node:child_process';
import { createHash } from 'node:crypto';

const LATTICE = '/Users/calum.shaw-mackay/dev/lattice';
const CHORAIS = '/Users/calum.shaw-mackay/dev/chorais';
const WEBSITE = '/Users/calum.shaw-mackay/dev/website';
const P6 = LATTICE + '/design-concerns/generated/docs-discover-06';
const OUT = LATTICE + '/design-concerns/generated/docs-discover-07';
const REG_REL = 'docs/contracts/implementation-register.md'; // lattice-relative
const REG = LATTICE + '/' + REG_REL;

const rev = (repo) => execSync('git rev-parse HEAD', { cwd: repo }).toString().trim();
const REV = { lattice: rev(LATTICE), chorais: rev(CHORAIS), website: rev(WEBSITE) };
const TODAY = '2026-12-10';

const cache = new Map();
const linesOf = (p) => {
  if (!cache.has(p)) cache.set(p, readFileSync(p, 'utf8').split('\n'));
  return cache.get(p);
};

function findLine(p, needle, expect = 1, pick = 0) {
  const hits = [];
  linesOf(p).forEach((l, i) => { if (l.includes(needle)) hits.push(i + 1); });
  if (hits.length !== expect) {
    throw new Error('needle ' + JSON.stringify(needle) + ' in ' + p + ': expected ' + expect + ' occurrence(s), found ' + hits.length + ' at ' + hits.join(','));
  }
  if (pick < 0 || pick >= hits.length) throw new Error('pick out of range for needle ' + JSON.stringify(needle) + ' in ' + p);
  return hits[pick];
}

const sha256 = (p) => createHash('sha256').update(readFileSync(p)).digest('hex');
const writeJSON = (p, o) => writeFileSync(p, JSON.stringify(o, null, 2) + '\n');
const say = (m) => console.log('[build] ' + m);

if (existsSync(OUT + '/discovery-manifest.json')) throw new Error('docs-discover-07 already built; refusing to overwrite');

// ---------------------------------------------------------------------------
// 0. Revision qualification
// ---------------------------------------------------------------------------
if (!REV.lattice.startsWith('c071e980')) {
  throw new Error('lattice HEAD is ' + REV.lattice + '; this pass was qualified against c071e980 — re-run the mechanical scan before building at a new revision');
}
say('revision qualification: lattice ' + REV.lattice + ' (matches the register scan revision c071e980..)');

// ---------------------------------------------------------------------------
// 1. Byte-copies from pass 06 (unchanged artefacts)
// ---------------------------------------------------------------------------
const BYTE_COPY = [
  'discovered-concepts.json',
  'discovered-patterns.json',
  'discovered-journeys.json',
  'discovered-audiences.json',
  'discovered-stories.json',
  'discovered-reference-surfaces.json',
  'design-concerns-summary.json',
  'evidence-register.json',
  'interview-candidates.json',
];
for (const f of BYTE_COPY) {
  copyFileSync(P6 + '/' + f, OUT + '/' + f);
  say('byte-copied ' + f);
}

// ---------------------------------------------------------------------------
// 2. Evidence register: re-verify all preserved excerpts (E01..E164)
// ---------------------------------------------------------------------------
const reg = JSON.parse(readFileSync(OUT + '/evidence-register.json', 'utf8'));
if (reg.sources.length !== 164) throw new Error('expected 164 preserved register entries, found ' + reg.sources.length);
let reverified = 0;
for (const e of reg.sources) {
  const span = e.excerpt.split('\n');
  const cur = linesOf(LATTICE + '/' + e.path).slice(e.line - 1, e.line - 1 + span.length);
  if (!span.every((l, i) => cur[i] !== undefined && cur[i].includes(l))) {
    throw new Error('preserved excerpt drift at ' + e.id + ' ' + e.path + ':' + e.line);
  }
  reverified++;
}
say('re-verified all ' + reverified + ' preserved excerpts (E01..E164) against the current working tree');

// ---------------------------------------------------------------------------
// 3. Parse the dispositioned implementation register
// ---------------------------------------------------------------------------
const regSha = sha256(REG);
const statusStart = findLine(REG, '**Status:**');
if (!linesOf(REG)[statusStart - 1].includes('dispositioned by the Authority on 2026-12-10')) {
  throw new Error('register status line is not the recorded disposition of record; review before building');
}
if (!linesOf(REG)[2].length) throw new Error('unexpected register layout: status paragraph not on line 3');

// Locally mirror the generator's matrix parsing (header needle -> rows with
// recorded line numbers, verbatim row text).
function parseTable(headerNeedle) {
  const start = findLine(REG, headerNeedle);
  const lines = linesOf(REG);
  let cursor = start + 1;
  while (cursor < lines.length && /^\|\s*-/.test(lines[cursor])) cursor++;
  const headers = lines[start].split('|').slice(1, -1).map(c => c.trim());
  const rows = [];
  while (cursor < lines.length && lines[cursor].trimStart().startsWith('|')) {
    const cells = lines[cursor].split('|').slice(1, -1).map(c => c.trim());
    if (cells.length !== headers.length) throw new Error('register table row cell-count mismatch at line ' + (cursor + 1));
    rows.push({ line: cursor + 1, cells, text: lines[cursor] });
    cursor++;
  }
  if (!rows.length) throw new Error('register table has no rows: ' + headerNeedle);
  return { header_line: start, headers, rows };
}

const statesTable = parseTable('| State | Meaning |');
const tImplemented = parseTable('| Concept | Evidence |');
const tPartial = parseTable('| Concept | Present | Missing / scoped |');
const tNotStarted = parseTable('| Concept | Scan finding | Note |');
if (tImplemented.rows.length !== 45) throw new Error('expected 45 Implemented rows, found ' + tImplemented.rows.length);
if (tPartial.rows.length !== 6) throw new Error('expected 6 Partial rows, found ' + tPartial.rows.length);
if (tNotStarted.rows.length !== 7) throw new Error('expected 7 NotStarted rows, found ' + tNotStarted.rows.length);

const states = Object.fromEntries(statesTable.rows.map(r => [r.cells[0].replace(/`/g, ''), r.cells[1]]));
if (Object.keys(states).join(',') !== 'Implemented,Partial,NotStarted') {
  throw new Error('unexpected States table: ' + Object.keys(states).join(','));
}

const totalsLine = findLine(REG, '**Totals:** 58 concepts');
if (!linesOf(REG)[totalsLine - 1].includes('45 Implemented · 6 Partial · 7 NotStarted')) {
  throw new Error('register totals line does not carry the recorded 45/6/7 split');
}

// Concept-id agreement with the concept inventory (both directions).
const con = JSON.parse(readFileSync(OUT + '/discovered-concepts.json', 'utf8'));
if (con.concepts.length !== 58) throw new Error('expected 58 concepts in the inventory, found ' + con.concepts.length);
const inventoryIDs = new Set(con.concepts.map(c => c.id));
const registerIDs = [
  ...tImplemented.rows.map(r => r.cells[0]),
  ...tPartial.rows.map(r => r.cells[0]),
  ...tNotStarted.rows.map(r => r.cells[0]),
];
if (new Set(registerIDs).size !== 58) throw new Error('register rows do not cover 58 distinct concepts');
for (const id of registerIDs) if (!inventoryIDs.has(id)) throw new Error('register concept not in the inventory: ' + id);
for (const id of inventoryIDs) if (!registerIDs.includes(id)) throw new Error('inventory concept missing from the register: ' + id);
say('register parsed: 45 Implemented, 6 Partial, 7 NotStarted; concept sets agree with the inventory in both directions');

// ---------------------------------------------------------------------------
// 4. Evidence paths: extract, verify, fail loudly on any register defect
// ---------------------------------------------------------------------------
// A token is a candidate path when it contains '/' or ends in a code/file
// extension; trailing ':1052,1076' line suffixes and trailing '/' are
// stripped for verification and recording (the verbatim cell text is carried
// separately, untouched).
const PATHY = /\/|\.(?:go|py|ya?ml|json|md|txt)$/;
function pathTokens(cell) {
  const out = [];
  for (const m of cell.matchAll(/`([^`]+)`/g)) {
    const raw = m[1];
    if (!PATHY.test(raw)) continue;
    const tok = raw.replace(/:\d+(?:,\d+)*$/, '').replace(/\/+$/, '');
    if (!tok) continue;
    if (!out.some(e => e.tok === tok)) out.push({ raw, tok });
  }
  return out;
}

let verifiedPaths = 0, verifiedLineRefs = 0;
function verifyPaths(tokens, context) {
  const verified = [];
  for (const { raw, tok } of tokens) {
    const abs = LATTICE + '/' + tok;
    if (!existsSync(abs)) throw new Error('REGISTER DEFECT (' + context + '): cited path does not exist: ' + tok);
    verified.push(tok);
    verifiedPaths++;
    const suffix = raw.slice(tok.length);
    const ref = suffix.startsWith(':') ? suffix.slice(1) : null;
    if (ref) {
      const lines = linesOf(abs).length;
      const max = Math.max(...ref.split(',').map(Number));
      if (lines < max) throw new Error('REGISTER DEFECT (' + context + '): cited line ' + max + ' beyond file length ' + lines + ': ' + raw);
      verifiedLineRefs++;
    }
  }
  return verified;
}

const surfaces = [];
const addSurface = (state, row, extra) => {
  surfaces.push({ concept: row.cells[0], state, register_line: row.line, ...extra });
};

for (const row of tImplemented.rows) {
  const cell = row.cells[1];
  addSurface('Implemented', row, { evidence: verifyPaths(pathTokens(cell), 'Implemented/' + row.cells[0]), evidence_text: cell });
}
for (const row of tPartial.rows) {
  const presentCell = row.cells[1];
  addSurface('Partial', row, { evidence: verifyPaths(pathTokens(presentCell), 'Partial/' + row.cells[0]), evidence_text: presentCell, present: presentCell, missing: row.cells[2] });
}
for (const row of tNotStarted.rows) {
  const cell = row.cells[1];
  verifyPaths(pathTokens(cell), 'NotStarted/' + row.cells[0]);
  // No evidence paths recorded for NotStarted: the scan-finding paths are
  // incidental-match locations, not realisations, and must not read as
  // evidence of implementation.
  addSurface('NotStarted', row, { evidence: [], evidence_text: cell, scan_finding: cell, note: row.cells[2] });
}
say('verified ' + verifiedPaths + ' cited paths and ' + verifiedLineRefs + ' cited line refs against the working tree; no register defects');

// ---------------------------------------------------------------------------
// 5. Emit discovered-implementation-surfaces.json
// ---------------------------------------------------------------------------
const surfacesDoc = {
  commission: 'DOCS-DISCOVER-07',
  status: 'Candidate implementation states from the mechanical scan, projected for the generation pipeline; the dispositioned register (docs/contracts/implementation-register.md) remains the recorded source of truth',
  generated_by: 'docs-discover',
  generator_version: 'DOCS-DISCOVER-SKILL-01',
  generated_at: TODAY,
  source_revision: REV,
  register: {
    source_id: REG_REL,
    sha256: regSha,
    revision: REV.lattice,
    status_line: linesOf(REG)[statusStart - 1],
    disposition_date: '2026-12-10',
    states,
    totals: { total: 58, Implemented: 45, Partial: 6, NotStarted: 7, register_line: totalsLine },
  },
  surfaces,
};
writeJSON(OUT + '/discovered-implementation-surfaces.json', surfacesDoc);
say('discovered-implementation-surfaces.json written (' + surfaces.length + ' surfaces)');

// Baseline copy of the concept inventory for the generator (unchanged bytes;
// pass-07 refreshes patterns/journeys only in the generator, concepts render
// from the baseline). Precedent: passes 05 and 06.
copyFileSync(OUT + '/discovered-concepts.json', LATTICE + '/design-concerns/generated/discovered-concepts.json');
if (sha256(LATTICE + '/design-concerns/generated/discovered-concepts.json') !== sha256(OUT + '/discovered-concepts.json')) {
  throw new Error('baseline concept-inventory copy is not byte-identical');
}
say('discovered-concepts.json copied to the generated baseline (byte-identical)');

// ---------------------------------------------------------------------------
// 6. Manifest
// ---------------------------------------------------------------------------
const p6Manifest = JSON.parse(readFileSync(P6 + '/discovery-manifest.json', 'utf8'));
const inputKeys = [];
for (const f of BYTE_COPY) inputKeys.push(['design-concerns/generated/docs-discover-06/' + f, P6 + '/' + f]);
inputKeys.push([REG_REL, REG]);
const input_sha256 = {};
for (const [key, p] of inputKeys) input_sha256[key] = sha256(p);

const manifest = {
  commission: 'DOCS-DISCOVER-07',
  status: 'Completed implementation-surface discovery refresh; candidate states only — the recorded states of record remain the dispositioned implementation register',
  generated_by: 'docs-discover',
  generator_version: 'DOCS-DISCOVER-SKILL-01',
  generated_at: TODAY,
  source_revision: REV,
  baseline_revision: { lattice: REV.lattice, chorais: REV.chorais, pass: 'DOCS-DISCOVER-06' },
  revision_qualification: 'Repository revisions identify context, not a claim that untracked or dirty source files are committed. The generated pass directory docs-discover-07 is untracked. The implementation register itself records that its scan ran at lattice c071e980 with disclosed uncommitted working-tree changes; this build asserted lattice HEAD starts with c071e980, re-verified all 164 preserved evidence excerpts against the current working tree, and verified every code path cited by a non-NotStarted register row against the same working tree. Selected working-tree input bytes are separately fingerprinted below.',
  scope: {
    project: LATTICE,
    implementation_register: REG_REL,
    implementation_register_absolute: REG,
    website_context: 'Publication context only; no website generation performed by discovery (regeneration is the website pipeline, separately authorised and executed)',
  },
  method: [
    'Carry nine pass-06 artefacts forward byte-unchanged: concepts, patterns, journeys, audiences, stories, reference surfaces, design-concerns summary, evidence register, interview candidates',
    'Re-verify all 164 preserved evidence-register excerpts (E01..E164) against the current working tree before extending (per-line containment at the recorded line)',
    'Parse the dispositioned implementation register mechanically: the States table carried verbatim, and the three register tables (Implemented 45, Partial 6, NotStarted 7) with each row\'s recorded line number',
    'Assert the register\'s recorded totals line (58 concepts — 45 Implemented · 6 Partial · 7 NotStarted) and the concept-id agreement with the discovered-concepts inventory in both directions',
    'Extract every backticked code path from non-NotStarted register rows (stripping :line refs and trailing slashes for verification only), verify each path exists in the lattice working tree, verify any cited line numbers fit their file, and fail the build on any register defect',
    'Emit discovered-implementation-surfaces.json: per-concept state, verbatim evidence/present/missing/scan-finding/note cells, register line numbers, and evidence arrays of verified lattice-relative paths; NotStarted rows carry no evidence paths (incidental-match locations are not realisations)',
    'Copy the unchanged discovered-concepts.json to the design-concerns generated baseline (generator input), following the pass-05/06 precedent, and assert byte-identity',
    'Validate output shape, counts, excerpt line anchors and preserved lifecycle records',
  ],
  search_qualification: 'Targeted delta refresh of the pass-06 baseline with implementation-surface discovery (docs-discover Phase 8, amended 2026-12-10): all nine pass-06 artefacts are byte-unchanged. The delta is the parsed projection of the already-dispositioned implementation register plus its path verification; no new concept, pattern, journey, audience, story or reference state is asserted, and no definition, edge or lifecycle state changes.',
  evidence_register: 'evidence-register.json',
  direct_excerpt_count: reg.sources.length,
  required_artifacts: [
    'design-concerns-summary.json', 'discovered-concepts.json', 'discovered-patterns.json',
    'discovered-audiences.json', 'discovered-journeys.json', 'discovered-stories.json',
    'discovered-reference-surfaces.json', 'discovered-implementation-surfaces.json',
    'interview-candidates.json', 'discovery-report.md', 'discovery-readiness-report.md',
  ],
  counts: {
    total_concepts: con.concepts.length,
    recorded_concepts: con.concepts.filter((c) => c.status === 'Recorded').length,
    candidate_concepts: con.concepts.filter((c) => c.status === 'Candidate').length,
    implementation_surfaces_total: surfaces.length,
    implementation_Implemented: tImplemented.rows.length,
    implementation_Partial: tPartial.rows.length,
    implementation_NotStarted: tNotStarted.rows.length,
    verified_evidence_paths: verifiedPaths,
    verified_line_references: verifiedLineRefs,
    register_defects: 0,
    total_journeys: JSON.parse(readFileSync(OUT + '/discovered-journeys.json', 'utf8')).journeys.length,
    total_patterns: JSON.parse(readFileSync(OUT + '/discovered-patterns.json', 'utf8')).patterns.length,
    intended_audiences: JSON.parse(readFileSync(OUT + '/discovered-audiences.json', 'utf8')).audiences.length,
    story_title_records: JSON.parse(readFileSync(OUT + '/discovered-stories.json', 'utf8')).stories.length,
    reference_surfaces_total: JSON.parse(readFileSync(OUT + '/discovered-reference-surfaces.json', 'utf8')).surfaces.length,
    interview_candidates: JSON.parse(readFileSync(OUT + '/interview-candidates.json', 'utf8')).candidates.length,
    explicit_relationship_evidence: con.relationship_evidence.length,
    evidence_register_entries: reg.sources.length,
    evidence_register_new_entries: 0,
    direct_excerpt_delta: 0,
  },
  reference_status: p6Manifest.reference_status,
  lifecycle: p6Manifest.lifecycle,
  mutations: {
    generated_discovery_outputs_only: true,
    interviews_begun: false,
    answers_captured: false,
    definitions_created: false,
    semantic_relationships_created: false,
    authority_assigned: false,
    authority_assigned_note: 'The register states were dispositioned by the Authority before this pass (register status of record, 2026-12-10); this pass records and consumes that disposition by reference',
    approvals_performed: false,
    source_records_edited: false,
    graph_or_website_generated: false,
    runtime_tests_executed: false,
    sig_evidence_reanchored: false,
    concepts_promoted: false,
    concepts_promoted_note: 'Implementation states are discovery-surface projections of the dispositioned register, not semantic promotions; concept definition, boundary, status and lexicon standing are untouched',
    example_evidence_promoted_to_canonical: false,
    new_found_evidence_recorded: 'Implementation-surface discovery: candidate states for 58 concepts (45 Implemented, 6 Partial, 7 NotStarted) parsed from the dispositioned register with ' + verifiedPaths + ' cited paths verified against the working tree; no new states asserted',
  },
  corrections: [],
  known_source_issues: [
    'Implementation states are only as current as the register\'s scan: the register records that internal/ or cmd/ shape changes require a re-run of the mechanical scan; this build asserted the lattice revision matches the register scan revision (c071e980..) and verified all cited paths exist.',
    'Six Partial concepts carry recorded present/missing splits carried verbatim; the missing sides are recorded gaps, not new findings of this pass.',
    'Seven NotStarted concepts carry scan findings and notes verbatim; incidental word matches recorded there must never be read as realisations.',
    'The register and the LRV capability-coverage matrices are different claims by design (register: named concepts exist in code; CEM/CV: capability coverage with evidence chains); they are not merged.',
    'All preserved pass-06 findings remain: seven missing definitions, the unauthored tension lexicon entry, the Missing-until-approved example/diagram, B9/B10 named deficiencies, WS-F/WS-S Not Started, and the unreconciled d3- interview records.',
  ],
  input_sha256,
};
writeJSON(OUT + '/discovery-manifest.json', manifest);
say('manifest written');

// ---------------------------------------------------------------------------
// 7. Discovery report
// ---------------------------------------------------------------------------
const report = `# Lattice documentation discovery

- Operation: re-execution of \`DOCS-DISCOVER-SKILL-01\`, discovery only; pass 07 (\`DOCS-DISCOVER-07\`), the implementation-surface discovery refresh of pass 06.
- Request timestamp: \`2026-12-10\`.
- Project root: \`/Users/calum.shaw-mackay/dev/lattice\`.
- Website root: \`/Users/calum.shaw-mackay/dev/website\`; publication context only.
- Lattice revision: \`${REV.lattice}\` (the register scan revision c071e980.. asserted; working tree also carries disclosed uncommitted work — cited paths verified against the current working tree).
- Chorais revision: \`${REV.chorais}\`.
- Website revision: \`${REV.website}\`.

## Scope

This pass executes Phase 8 of the amended docs-discover skill
(implementation-surface discovery, amended 2026-12-10) against the
**dispositioned implementation register** of record
[\`${REG_REL}\`](../../${REG_REL}) (2026-12-10).

The commission of this pass: project the register's recorded implementation
states onto the discovery estate — demonstrably and truthfully — so the
generation pipeline can distinguish drafted-but-unbuilt concepts from
implemented ones. Discovery emits candidate projections only; the register
remains the recorded source, and its evidence rule (a non-\`NotStarted\`
state must cite paths that exist) was machine-verified by this build.

Programme Authority context is respected and unchanged: **WS-F (Services &
Surfaces) and WS-S (Security / Identity / Trust) are Not Started**, and the
programme posture is **standalone completeness before mesh and server
needs**. Truthfulness findings remain Found / Not Found / Unknown; nothing
is promoted, ratified or invented.

## Method

1. Nine pass-06 artefacts were carried forward **byte-unchanged** (concepts,
   patterns, journeys, audiences, stories, reference surfaces,
   design-concerns summary, evidence register, interview candidates).
2. All 164 preserved evidence-register excerpts (E01..E164) were
   **re-verified against the current working tree** (per-line containment at
   the recorded line).
3. The register was parsed **mechanically**: the States table and the three
   register tables (45 Implemented, 6 Partial, 7 NotStarted) carried
   verbatim with each row's recorded line number; the recorded totals line
   asserted; concept-id agreement with the inventory asserted in both
   directions.
4. Every backticked code path cited by a non-\`NotStarted\` row was
   **verified to exist** in the lattice working tree (\`${verifiedPaths}\`
   paths, \`${verifiedLineRefs}\` cited line refs); any missing path would be
   a register defect and fails the build. No defects found.

## Delta recorded

1. **\`discovered-implementation-surfaces.json\` emitted**: one surface per
   concept — state of record (\`Implemented\` / \`Partial\` /
   \`NotStarted\`), verbatim evidence/present/missing/scan-finding/note
   cells, register line numbers for verbatim citation, and (for
   Implemented/Partial) evidence arrays of verified lattice-relative code
   paths. NotStarted rows deliberately carry **no evidence paths**: the
   incidental-match locations recorded in the scan findings are not
   realisations.
2. **Totals of record**: 58 concepts — 45 Implemented · 6 Partial · 7
   NotStarted. The 7 NotStarted concepts (belief, cluster, consensus,
   content, information, narrative, tension) form the honest roadmap view
   the amended docs-generate skill will render on the concepts index.
3. **No concept, pattern, journey, audience, story, reference, definition,
   edge or lifecycle state changed.** The implementation register is a
   different claim from the LRV capability-coverage matrices by design;
   the two dispositions stay independent.

## Genuinely remaining gaps (must stay marked)

- Implementation states are only as current as the register's scan; the
  register requires a re-run of the mechanical scan whenever \`internal/\`
  or \`cmd/\` changes shape. This build asserted the revision of record and
  verified all cited paths, but the states remain re-verifiable claims, not
  proofs.
- Six Partial concepts carry recorded missing sides (fact-status, knowledge,
  maturity, memory, observation, signal); these stay recorded gaps.
- All preserved pass-06 gaps remain: seven missing definitions (Topology,
  Cluster, Narrative, Resolution, Belief, Signal, Consensus); the unauthored
  tension lexicon entry; the Missing-until-approved tension example/diagram;
  B9/B10 named deficiencies; WS-F/WS-S Not Started; the unreconciled d3-
  interview records.

## Non-goals

No graph or website generation, no semantic-edge creation, no canonical
definitions written, no interviews begun, no authority acts performed by
this pass, no example or diagram approvals. This pass records the
discovery-surface projection of the dispositioned register only; generation
wiring (docs-generate amendment 3: implementation badge/section, schema
property, concepts-index summary) is executed separately via the website
pipeline.
`;

writeFileSync(OUT + '/discovery-report.md', report);
say('discovery report written');

// ---------------------------------------------------------------------------
// 8. Readiness report
// ---------------------------------------------------------------------------
const readiness = `# Lattice discovery readiness report

- Operation: \`DOCS-DISCOVER-SKILL-01\`, discovery only; pass 07 (\`DOCS-DISCOVER-07\`), the implementation-surface discovery refresh of pass 06.
- Request timestamp: \`2026-12-10\`.
- Project root: \`/Users/calum.shaw-mackay/dev/lattice\`.
- Website root: \`/Users/calum.shaw-mackay/dev/website\`.
- Provenance: [design-concerns summary](./design-concerns-summary.json); [implementation register of record](../../${REG_REL}).
- Inventory and method: [discovery report](./discovery-report.md).

Readiness is an evidence-based assessment, not approval or a lifecycle
transition. Ratings are exclusively **NONE, LOW, MEDIUM, HIGH, COMPLETE**.
Unknown evidence is described in findings rather than used as a rating.
This report carries the pass-06 readiness assessment forward and records
the pass-07 delta: the implementation-surface discovery projection of the
dispositioned implementation register, with all cited code paths verified.
Nothing was promoted or invented.

## Readiness summary

| Category | Rating | Basis and principal blockers |
|---|---|---|
| Lexicon Readiness | MEDIUM | 58 concepts / 51 Recorded; 7 definitions Missing (unchanged from pass 06); nothing promoted |
| Pattern Readiness | MEDIUM | 27 patterns, 16 Recorded repeated structures; topology/diagram/example packages still incomplete; no pass-07 delta |
| Journey Readiness | MEDIUM | 17 journeys; S12 ten-journey validation evidence of record (10/10 PASS) from pass 05; audience adoption journeys still absent |
| Story Readiness | LOW | 9 Candidate titles incl. 2 evidence-backed LRV observed cases; 0 complete project narratives; adoption remains Unresolved |
| Interview Readiness | MEDIUM | 93 candidates; TEN/TENR2 closed, AUTH held, SIG active (unchanged); no interviews begun by this pass |
| Reference Readiness | HIGH | 43 bounded surfaces, 39 Implemented; WS-F/WS-S Not Started |
| Implementation Readiness | HIGH | NEW: the dispositioned register (45 Implemented / 6 Partial / 7 NotStarted) is now machine-verified against the working tree — every cited path exists; the register remains a re-verifiable claim of record, not a proof |
| Graph Readiness | MEDIUM | 14 candidate relationship edges of record (unchanged); missing definitions and the navigation-not-edge rule still block COMPLETE; implementation state travels as node fields this pass, not as new edge types |
| Documentation Generation Readiness | HIGH | UP within HIGH: concept pages can now render an "Implementation of record" section and the concepts index can carry the register disposition, totals and the NotStarted roadmap view with verbatim register citations; bounded by the 7 remaining missing definitions |
| Publication Readiness | MEDIUM | Regeneration from the pass-07 inventories is the remaining step (wiring + regeneration); pipeline itself validated at prior regenerations (AT-01..AT-16 pass) |

## Implementation Readiness: HIGH

NEW this pass. Evidence:
[discovered-implementation-surfaces](./discovered-implementation-surfaces.json);
[implementation register of record](../../${REG_REL}).

The register of record is dispositioned (45 Implemented · 6 Partial · 7
NotStarted) and this build machine-verified its evidence rule: all
\`${verifiedPaths}\` code paths cited by non-\`NotStarted\` rows exist in
the lattice working tree, and \`${verifiedLineRefs}\` cited line references
fit their files. The projection carries each row verbatim with its register
line number, so generated pages can cite the register by exact line.

Safe use: render implementation state on concept pages and the concepts
index from the register rows, cite the register lines verbatim, and present
the 7 NotStarted concepts as the honest roadmap view. Blocked: claiming the
states as runtime proofs (they are re-verifiable claims), merging the
register with the LRV capability-coverage dispositions, inventing evidence
for NotStarted rows, or treating the Partial missing sides as resolved.

## Lexicon Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json). Preserved
byte-unchanged from pass 06: 58 concepts (51 Recorded, 7 Candidate
name-only); seven missing definitions remain: Topology, Cluster, Narrative,
Resolution, Belief, Signal, Consensus. Implementation state is orthogonal
to lexicon standing: a concept may be Implemented in code while its
definition remains Missing (e.g. Topology), and that combination is now
recordable honestly rather than collapsed into a single "Draft" badge.

## Pattern Readiness: MEDIUM

Evidence: [pattern inventory](./discovered-patterns.json). Preserved
byte-unchanged from pass 06. No pass-07 delta.

## Journey Readiness: MEDIUM

Evidence: [journey inventory](./discovered-journeys.json). Preserved
byte-unchanged from pass 06, including the \`journey-lrv-validation\`
validation_evidence recorded at pass 05. No pass-07 delta.

## Story Readiness: LOW

Evidence: [story inventory](./discovered-stories.json). Preserved
byte-unchanged. No pass-07 delta.

## Interview Readiness: MEDIUM

Evidence: [interview candidates](./interview-candidates.json). Preserved
byte-unchanged from pass 06. No interviews were begun by this pass.

## Reference Readiness: HIGH

Evidence: [reference surfaces](./discovered-reference-surfaces.json).
Preserved byte-unchanged: 43 bounded surfaces, 39 Implemented, 4 Recorded,
WS-F/WS-S Not Started (Future Direction); programme posture standalone
completeness before mesh and server needs.

## Graph Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json); [discovery
report](./discovery-report.md). Preserved from pass 06: 14 candidate
relationship edges of record, seven missing definitions, and the
navigation-not-edge rule still block COMPLETE. This pass adds no edges;
implementation state is carried as a node field sourced from the register,
per the amended docs-graph skill, keeping the graph contract unchanged.

## Documentation Generation Readiness: HIGH

Evidence: [manifest](./discovery-manifest.json). UP within HIGH. Every
concept now has a verbatim register row with a verified code-path evidence
set and a recorded line number, so the generator can render an
"Implementation of record" section per concept page, an implementation badge
distinct from the authority status badge, and a concepts-index summary
(register disposition, totals, Partial and NotStarted tables) — all with
byte-equal citations. The bound remains the 7 missing definitions and the
existing draft statuses, which are independent claims.

## Publication Readiness: MEDIUM

The publication pipeline (generator + validator) was proven at prior
regenerations (2410+ pages; acceptance tests AT-01..AT-16 pass). The
remaining steps are the generator wiring (docs-generate amendment 3) and
regeneration from the pass-07 inventories; until then the published subtree
reflects pass-06 records. No website generation was performed by this
discovery pass.

## Mutations of record

Nothing promoted, ratified, invented or executed by this pass: no canonical
definitions created, no semantic edges created, no concept semantically
promoted, no interviews begun, no graph or website generated, no runtime
tests executed, no approvals performed. The implementation states were
dispositioned by the Authority before this pass and are consumed here by
reference only. The recorded delta is the discovery-surface projection of
the register, with all cited paths verified, line-anchored sources only.
`;

writeFileSync(OUT + '/discovery-readiness-report.md', readiness);
say('readiness report written');

say('DOCS-DISCOVER-07 build complete');
