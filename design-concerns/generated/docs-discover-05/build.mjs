#!/usr/bin/env node
// DOCS-DISCOVER-05 build script — auditable artefact of record.
//
// Extends the DOCS-DISCOVER-04 discovery estate with the ratified S12
// coverage-validation evidence (LRV-S12-CV-all.md; AUTHORITY-ECOS-F-15-LRV-
// S12-DISPOSITION-01 PASS, "S12 — COMPLETE · ACCEPTED"):
//   1. concept<->canonical-example associations for 22 concepts
//      (canonical-support rule of record + CV-D4 + CV-D1 capability rows),
//   2. journey-lrv-validation validation_evidence (CV-D5 ten-journey 10/10 PASS),
//   3. evidence-register delta E80..E147 (68 new line-verified excerpts),
//   4. refreshed concepts/journeys headers, fresh manifest and reports.
//
// Discipline: every new excerpt is sliced programmatically from the source
// file and asserted before recording; every anchor is located by content
// needle, never by hardcoded line number; all 79 preserved pass-04 excerpts
// are re-verified against the current working tree; nothing is promoted or
// invented (Found / Not Found / Unknown only).

import { readFileSync, writeFileSync, copyFileSync } from 'node:fs';
import { execSync } from 'node:child_process';
import { createHash } from 'node:crypto';

const LATTICE = '/Users/calum.shaw-mackay/dev/lattice';
const CHORAIS = '/Users/calum.shaw-mackay/dev/chorais';
const WEBSITE = '/Users/calum.shaw-mackay/dev/website';
const P4 = LATTICE + '/design-concerns/generated/docs-discover-04';
const OUT = LATTICE + '/design-concerns/generated/docs-discover-05';
const CVMD = CHORAIS + '/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md';
const CEMD = CHORAIS + '/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-CEM-all.md';
const S12DISP = CHORAIS + '/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/AUTHORITY-ECOS-F-15-LRV-S12-DISPOSITION-01.md';
const CVREL = '../chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md';
const S12REL = '../chorais/.fugue/history/ECOS-ecosystem-expansion/ECOS-F/AUTHORITY-ECOS-F-15-LRV-S12-DISPOSITION-01.md';

const rev = (repo) => execSync('git rev-parse HEAD', { cwd: repo }).toString().trim();
const REV = { lattice: rev(LATTICE), chorais: rev(CHORAIS), website: rev(WEBSITE) };
const TODAY = '2026-12-09';

const cache = new Map();
const linesOf = (p) => {
  if (!cache.has(p)) cache.set(p, readFileSync(p, 'utf8').split('\n'));
  return cache.get(p);
};

// Locate a 1-based line containing exactly `expect` occurrences of needle;
// `pick` selects which occurrence when several are expected (0-based).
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

// ---------------------------------------------------------------------------
// 1. Byte-copies from pass 04 (unchanged artefacts)
// ---------------------------------------------------------------------------
const BYTE_COPY = [
  'discovered-patterns.json',
  'discovered-audiences.json',
  'discovered-stories.json',
  'discovered-reference-surfaces.json',
  'interview-candidates.json',
  'design-concerns-summary.json',
];
for (const f of BYTE_COPY) {
  copyFileSync(P4 + '/' + f, OUT + '/' + f);
  say('byte-copied ' + f);
}

// ---------------------------------------------------------------------------
// 2. Evidence register: re-verify pass-04 excerpts, then extend E80..
// ---------------------------------------------------------------------------
const reg = JSON.parse(readFileSync(P4 + '/evidence-register.json', 'utf8'));

// Correction of record: pass-04's E01 excerpt recorded a space after '//'
// where the working tree carries a tab (comment-continuation indent). The
// source file is unchanged since the pass-04 baseline; the recorded text was
// inaccurate at the byte level. Correct the excerpt to the file's current
// bytes; content is otherwise identical. Disclosed in the manifest.
const e01 = reg.sources.find((e) => e.id === 'E01');
if (!e01) throw new Error('preserved entry E01 not found');
const e01Current = linesOf(LATTICE + '/' + e01.path)[e01.line - 1];
if (e01Current.replace(/\s+/g, ' ') !== e01.excerpt.replace(/\s+/g, ' ')) throw new Error('E01 drift beyond whitespace; manual investigation required');
e01.excerpt = e01Current;

// Preserved-entry verification: every recorded excerpt line must appear
// byte-exact at its recorded line position in the current working tree.
// Containment (rather than whole-line equality) is the correct test: several
// pass-04 entries (E64, E68..E71) deliberately record a sub-line sentence or
// bullet tail from a longer source line, and those files are unchanged.
let reverified = 0;
for (const e of reg.sources) {
  const span = e.excerpt.split('\n');
  const cur = linesOf(LATTICE + '/' + e.path).slice(e.line - 1, e.line - 1 + span.length);
  if (!span.every((l, i) => cur[i] !== undefined && cur[i].includes(l))) {
    throw new Error('preserved excerpt drift at ' + e.id + ' ' + e.path + ':' + e.line);
  }
  reverified++;
}
say('re-verified all ' + reverified + ' preserved excerpts (E01..E79) against the current working tree (E01 whitespace-corrected to file bytes; sub-line excerpts E64/E68..E71 verified by line containment)');

// Authority labels preserve source scope.
const AUTH_RULE = 'Ratified coverage-validation record (S12; AUTHORITY-ECOS-F-15-LRV-S12-DISPOSITION-01 PASS); classification of record, not runtime proof';
const AUTH_CAN = 'Ratified canonical-example designation (TRACEABILITY-MATRIX-01-DISPOSITION-01 s4) with CV-D4 coverage mapping of record; classification, not runtime proof';
const AUTH_CORROB = 'Accepted non-canonical corroborating corpus of record (CV-D4 s1); accepted evidence, not canonical designation';
const AUTH_J = 'Ratified ten-journey validation of record (S12 CV-D5; accepted 10/10 PASS); classification, not runtime proof';
const AUTH_A = 'Ratified capability-ledger classification of record (S12 CV-D1); classification, not runtime proof';
const AUTH_BGO = 'Go-verification estate + disposition chain of record; no canonical corpus estate';
const AUTH_BDEF = 'Ratified ledger row of record; named deficiency of record — no capability-dedicated canonical demonstration (PARTIALLY COVERED)';
const AUTH_B19 = 'Ratified ledger row of record; canonical support by embodiment in the canonical estates (disclosure of record)';
const AUTH_DISP = 'Authority act of record; disposition, never semantic approval';
const AUTH_DESC = 'Corpus descriptor of record; runtime execution evidence, not semantic or governance approval';

let nextId = reg.sources.length; // 79 -> next id E80
function addE(path, needle, authority, purpose, expect = 1) {
  const p = LATTICE + '/' + path;
  const line = findLine(p, needle, expect);
  const excerpt = linesOf(p)[line - 1];
  if (!excerpt.includes(needle)) throw new Error('excerpt assertion failed for ' + path + ' line ' + line);
  const id = 'E' + (++nextId);
  reg.sources.push({ id, path, line, authority, excerpt, purpose });
  return id;
}

// --- CV anchors (located by content, never hardcoded) ---
// Disambiguation notes (measured 2026-12-09 against the S12 estate of record):
// - 'Canonical Support rule' also appears in CV-D6 references (3 hits total);
//   the intended anchor is the CV-D1 s1 classification rule (first hit).
// - '| CAN-n |' also matches CV-D1 'Canonical Support' cells and CV-D2 density
//   rows; the intended anchors are the CV-D4 s1 coverage rows, which uniquely
//   carry '| CAN-n | EX-'.
// - '| <cap> |' also matches CV-D2 density rows (CV-D1 ledger rows are first
//   hits); A4 additionally appears in the CAN-4 row (3 hits total).
const L_rule = findLine(CVMD, 'Canonical Support rule', 3);
const L_can = {};
for (let n = 1; n <= 12; n++) L_can[n] = findLine(CVMD, '| CAN-' + n + ' | EX-');
const L_corrob = findLine(CVMD, 'Corroborating corpus');
const L_j = {};
for (let n = 1; n <= 10; n++) L_j[n] = findLine(CVMD, '| J' + n + ' |');
const L_integ = findLine(CVMD, 'Result: 10/10 PASS');
const CAP_IDS = ['A4', 'A7', 'A8', 'A9', 'A13', 'A14', 'A15', 'A17', 'A18', 'B3', 'B4', 'B5', 'B6', 'B7', 'B8', 'B9', 'B10', 'B11', 'B12', 'B13', 'B14', 'B15', 'B16', 'B17', 'B18', 'B19'];
const L_cap = {};
for (const id of CAP_IDS) L_cap[id] = findLine(CVMD, '| ' + id + ' |', id === 'A4' ? 3 : 2);
const L_mc1 = findLine(CVMD, '| MC-1 |');
const L_mc2 = findLine(CVMD, '| MC-2 |');
const L_disp = findLine(S12DISP, 'S12 — COMPLETE · ACCEPTED');

// E80 — canonical-support rule of record
addE(CVREL, 'Canonical Support rule', AUTH_RULE,
  'classification rule of record — basis for every concept<->example association recorded by this pass (canonical support = primary or explicit secondary subject of the accepted estate); not runtime proof', 3);

// E81..E92 — CAN-1..CAN-12 rows (CV-D4 coverage)
const CAN_PURPOSE = {
  1: 'CAN-1 EX-SUN — truth models, perspective conditioning, divergence, interpretation separation (A1, A7, +B4) — evidences concept:perspective, concept:lens',
  2: 'CAN-2 EX-P5 — knowledge evolution, evidence evolution, knowledge status (A2, A7) — evidences concept:evolution, concept:fact-status',
  3: 'CAN-3 EX-P1 — truth, competing truth models (A3) — orientation evidence only; no lattice concept record keyed to truth',
  4: 'CAN-4 EX-P2 — knowledge, belief, justification (A4) — evidences concept:knowledge, concept:belief',
  5: 'CAN-5 EX-P3 — belief justification, interpretation, evidence (A5; A9 explicit secondary) — evidences concept:belief, concept:evidence, concept:registry',
  6: 'CAN-6 EX-P4 — evidence, knowledge, reasoning (A6) — evidences concept:evidence',
  7: 'CAN-7 EX-L1 — what Lattice is, purpose, scope, capabilities (A13, A18 + orientation) — evidences concept:lrv, concept:assertion (asrt-lrv-dec-1)',
  8: 'CAN-8 EX-L2 — understanding pipeline: descriptor, evidence, understanding, proposal, candidate, governance (A16, B1, B2, B5, B6, B7, B8) — evidences concept:understanding, concept:understanding-artefact, concept:understanding-generation, concept:understanding-event, concept:assertion',
  9: 'CAN-9 EX-L3 — perspective, conditioning, interpretation, confidence, orthogonality (A7, A8, A9, B3, B4) — evidences concept:perspective, concept:perspective-execution, concept:confidence, concept:confidence-family-registry, concept:registry',
  10: 'CAN-10 EX-L4 — contradiction, fallacy, dissonance, conflict, governance under disagreement (A10, A11, A12, A17, B7) — evidences concept:conflict, concept:dissonance',
  11: 'CAN-11 EX-L5 — failure, refusal, replay, recovery, execution salt, transport (A15, A16) — evidences concept:fidelity-check',
  12: 'CAN-12 EX-L6 — authority boundaries, decision limits, unknowns, unexecuted stages (A13, A14, A17, B2 RS-1 boundary) — evidences concept:determination-record',
};
for (let n = 1; n <= 12; n++) addE(CVREL, '| CAN-' + n + ' | EX-', AUTH_CAN, CAN_PURPOSE[n]);

// E93 — corroborating corpus
addE(CVREL, 'Corroborating corpus', AUTH_CORROB,
  'corroborating corpus of record — S7 (EX-B1/B2/C1/C2), S9 (EX-F1..F4), S10 (EX-D1..D3 + five fallback fixtures), S11-LIVE (EX-S11-LIVE-1..4) — evidences concept:belief, concept:conflict, concept:determination-record (accepted non-canonical estates)');

// E94..E103 — J1..J10 rows (CV-D5 ten-journey validation)
const J_PURPOSE = {
  1: 'J1 Perspective — show me Perspective — path of record CAN-1 EX-SUN + CAN-9 EX-L3; verdict PASS — evidences concept:perspective, concept:lens',
  2: 'J2 Knowledge — show me Knowledge (evolution + concept) — path of record CAN-2 EX-P5 then CAN-4 EX-P2; verdict PASS — evidences concept:knowledge, concept:evolution',
  3: 'J3 Belief (S12 expansion) — show me Belief — path of record CAN-5 EX-P3 + S7 estate EX-B1/EX-B2; verdict PASS — evidences concept:belief',
  4: 'J4 Evidence (S12 expansion) — show me Evidence — path of record CAN-6 EX-P4 + evidence-quotations posture; verdict PASS — evidences concept:evidence, concept:fidelity-check',
  5: 'J5 Contradiction — show me Contradiction — path of record LRV-S7 (EX-C1/EX-C2) + CAN-10 EX-L4; verdict PASS — evidences concept:conflict',
  6: 'J6 Fallacy — show me Fallacy — path of record LRV-S9 (EX-F1..F4) + CAN-10; verdict PASS — no dedicated fallacy concept record; A12 classification evidence',
  7: 'J7 Decision Support — show me Decision Support — path of record LRV-S10 (EX-D1..D3 + fallback fixtures df1..df5) + CAN-12 boundary; verdict PASS — evidences concept:determination-record',
  8: 'J8 Recovery — show me Recovery — path of record: three anchors (POSTURE-REVIEW salt legs, EX-D2 corpus exemplar, S11-LIVE 23 recoveries) + CAN-11 EX-L5; verdict PASS — evidences concept:fidelity-check',
  9: 'J9 Governance — show me Governance — path of record L-C3 Authority Boundary Matrix + J-13 verbatim x540 + adversarial packs + CAN-10/12; verdict PASS — evidences concept:determination-record',
  10: 'J10 Lattice — show me Lattice — path of record CAN-7 EX-L1 then CAN-8 EX-L2 then CAN-12 EX-L6 + live accuracy 15/15 and 10/10; verdict PASS — evidences concept:lrv',
};
for (let n = 1; n <= 10; n++) addE(CVREL, '| J' + n + ' |', AUTH_J, J_PURPOSE[n]);

// E104 — integrity check
addE(CVREL, 'Result: 10/10 PASS', AUTH_J,
  'ten-journey integrity check of record — 10/10 PASS (each journey: named start point in an accepted estate, acceptance act cited, replay path exists)');

// E105.. — capability rows
const CAP = {
  A7: ['A7 Perspective Conditioning — FULLY COVERED E5; canonical support CAN-1 + CAN-9; every corpus journal is per-perspective — evidences concept:perspective, concept:perspective-execution', AUTH_A],
  A8: ['A8 Confidence Families — FULLY COVERED E5; canonical support CAN-9 (explicit secondary concept); 50-family registry accepted; dedicated canonical subject absent, recorded as CV-D4 enrichment MC-1, not a deficiency — evidences concept:confidence, concept:confidence-family-registry', AUTH_A],
  A9: ['A9 Interpretation Vocabulary — FULLY COVERED E5; canonical support CAN-9 (explicit secondary concept); closed 8-class vocabulary; dedicated canonical subject absent, CV-D4 enrichment MC-2 — evidences concept:registry', AUTH_A],
  A13: ['A13 Decision Support != Decision Authority — FULLY COVERED E5; canonical support CAN-7 asrt-lrv-dec-1 + CAN-12; trade-offs, conflicts, uncertainty preserved; no silent winner — evidences concept:determination-record, concept:assertion', AUTH_A],
  A14: ['A14 Decision Indeterminacy — FULLY COVERED E5; canonical support CAN-12 asrt-lrv-da-1; all five fallback classes survived generated execution — evidences concept:determination-record', AUTH_A],
  A15: ['A15 Recovery — FULLY COVERED E5; canonical support CAN-11 EX-L5; quote-fidelity gate, declared salt, bounded recovery, accepted estate — evidences concept:fidelity-check', AUTH_A],
  A17: ['A17 Governance Boundary — FULLY COVERED E5; canonical support CAN-10 + CAN-12; understanding proposes, governance decides; 0 violations — evidences concept:determination-record, concept:conflict', AUTH_A],
  A18: ['A18 Self-Description — FULLY COVERED E5; canonical support CAN-7..CAN-12 (the subject itself); no privileged self-description path — evidences concept:lrv', AUTH_A],
  B3: ['B3 Perspective Runtime (RS-3/RS-4) — FULLY COVERED E5; canonical support CAN-9; perspective selection and working set exercised by every corpus journal — evidences concept:perspective-execution', AUTH_A],
  B4: ['B4 Lens Chain + Eligibility Set (RS-5/RS-6) — FULLY COVERED E5; lens divergence demonstrated at CAN-1 (ptolemaic vs modern astronomy) — evidences concept:lens-chain-execution, concept:lens', AUTH_A],
  B5: ['B5 Generation Pipeline (RS-7..RS-10) — FULLY COVERED E5; canonical support CAN-8; echo path byte-identical on replay — evidences concept:understanding-generation', AUTH_A],
  B6: ['B6 Proposal/Candidate/Engram construction (RS-11/13/14) — FULLY COVERED E5; candidates are "conditions, never records" — verified — evidences concept:understanding-artefact, concept:assertion', AUTH_A],
  B7: ['B7 Governance Handoff (RS-15) — FULLY COVERED E5; governance intake records in all journals (intake-empty posture); generators never execute governance — evidences concept:understanding-artefact, concept:determination-record', AUTH_A],
  B8: ['B8 Understanding Event Lifecycle (RS-2/RS-12) — FULLY COVERED E5; completion boundary sole-path and immutable after Complete; replay reconstructs events — evidences concept:understanding-event', AUTH_A],
  B9: ['B9 Identity & Attribution — PARTIALLY COVERED E4; named deficiency: no capability-dedicated canonical demonstration — concept:identity deliberately carries no example_evidence; deficiency preserved, not papered over', AUTH_BDEF],
  B10: ['B10 Engram Contract — PARTIALLY COVERED E4; named deficiency: no capability-dedicated canonical demonstration — concept:engram deliberately carries no example_evidence; deficiency preserved, not papered over', AUTH_BDEF],
  B11: ['B11 Signal Family Registry — PARTIALLY COVERED E3; named deficiency: no corpus-level replay estate — concept:signal carries no example_evidence', AUTH_BGO],
  B12: ['B12 Handler Framework & Registration — PARTIALLY COVERED E3 — concept:behaviour-handler-framework carries no example_evidence', AUTH_BGO],
  B13: ['B13 Review Candidate Generation — PARTIALLY COVERED E3 — no dedicated concept record; WS-E evidence classification only', AUTH_BGO],
  B14: ['B14 Re-Evaluation Behaviour — PARTIALLY COVERED E3; review-estate location unconfirmed (G6), disposition of record exists — concept:reevaluation carries no example_evidence', AUTH_BGO],
  B15: ['B15 Maturity Advancement — PARTIALLY COVERED E3; "might have increased, never has" verified — concept:maturity carries no example_evidence', AUTH_BGO],
  B16: ['B16 Governance Decision Execution — PARTIALLY COVERED E3; strongest Go-verification estate in WS-E — concept:governance-decision-execution carries no example_evidence', AUTH_BGO],
  B17: ['B17 Replay Execution Behaviour (RO-1..RO-5) — PARTIALLY COVERED E3; corpus-level replay separately evidenced at A16 — no example_evidence recorded', AUTH_BGO],
  B18: ['B18 Discovery Behaviour (DC-1..DC-6) — PARTIALLY COVERED E3; runtime may discover and propose, never conclude — concept:discovery carries no example_evidence', AUTH_BGO],
  B19: ['B19 Doctrine Gates DG-01..DG-10 — FULLY COVERED E4; canonical support by embodiment in the canonical estates rather than a gate-dedicated canonical explanation (disclosure of record)', AUTH_B19],
};
const capIds = [];
for (const id of CAP_IDS) {
  // A4 is recorded only as a source pointer (L_cap), not as a register row;
  // the ledger rows of record are the remaining 25. Ledger rows match their
  // needle twice (CV-D1 ledger + CV-D2 density); first hit is the ledger row.
  if (id === 'A4') continue;
  capIds.push(addE(CVREL, '| ' + id + ' |', CAP[id][1], CAP[id][0], 2));
}

// disposition of record
addE(S12REL, 'S12 — COMPLETE · ACCEPTED', AUTH_DISP,
  'S12 disposition of record — PASS; S12 COMPLETE · ACCEPTED; the Authority accepts 10/10 PASS user-journey coverage — the classification estate this pass records against');

// E-... — 17 corpus descriptors of record
const DESC = [
  ['EX-SUN.yaml', 'the six declared perspectives realise the', 'EX-SUN corpus descriptor of record — CAN-1: truth models, perspective conditioning, divergence, interpretation separation (concept:perspective, concept:lens)'],
  ['EX-P2.yaml', 'record between belief and knowledge', 'EX-P2 corpus descriptor of record — CAN-4: knowledge, belief, justification (concept:knowledge, concept:belief)'],
  ['EX-P3.yaml', 'between justification and truth', 'EX-P3 corpus descriptor of record — CAN-5: belief justification, interpretation, evidence (concept:belief, concept:evidence, concept:registry)'],
  ['EX-P4.yaml', 'between evidence and assertion', 'EX-P4 corpus descriptor of record — CAN-6: evidence, knowledge, reasoning (concept:evidence)'],
  ['EX-P5.yaml', 'canonical demonstration of knowledge evolution', 'EX-P5 corpus descriptor of record — CAN-2: knowledge evolution and knowledge status (concept:evolution, concept:fact-status)'],
  ['EX-B1.yaml', 'belief systems as first-class knowledge', 'EX-B1 corpus descriptor of record — S7 belief estate; J3 path of record (concept:belief)', 2],
  ['EX-C1.yaml', 'contradiction-track descriptor of record', 'EX-C1 corpus descriptor of record — S7 contradiction track; J5 path of record (concept:conflict)'],
  ['EX-C2.yaml', 'contradiction-track descriptor of record', 'EX-C2 corpus descriptor of record — S7 contradiction track; J5 path of record (concept:conflict)'],
  ['EX-D1.yaml', 'decision-making-track descriptor of record', 'EX-D1 corpus descriptor of record — S10 decision track; J7 path; corroborating estate for decision support (concept:determination-record, concept:conflict)'],
  ['EX-D2.yaml', 'decision-making-track descriptor of record', 'EX-D2 corpus descriptor of record — S10 decision track; J7/J8 path; corroborating estate incl. recovery exemplar (concept:determination-record, concept:fidelity-check)'],
  ['EX-D3.yaml', 'decision-making-track descriptor of record', 'EX-D3 corpus descriptor of record — S10 decision track; J7 path; corroborating estate (concept:determination-record)'],
  ['EX-L1.yaml', 'and boundaries', 'EX-L1 canonical self-description descriptor of record — CAN-7: what Lattice is, purpose, scope, capabilities and boundaries (concept:lrv, concept:assertion)'],
  ['EX-L2.yaml', 'evidence, understanding, proposal, candidate, governance', 'EX-L2 canonical pipeline descriptor of record — CAN-8: descriptor, evidence, understanding, proposal, candidate, governance (concept:understanding, concept:understanding-artefact, concept:understanding-generation)'],
  ['EX-L3.yaml', 'conditioning, interpretation, confidence', 'EX-L3 canonical architecture descriptor of record — CAN-9: conditioning, interpretation, confidence and why they are separate (concept:perspective, concept:perspective-execution, concept:confidence, concept:confidence-family-registry, concept:registry)'],
  ['EX-L4.yaml', 'conflict and', 'EX-L4 canonical conflict descriptor of record — CAN-10: contradiction, fallacy, dissonance, conflict, governance under disagreement (concept:conflict, concept:dissonance)', 2],
  ['EX-L5.yaml', 'refusal, replay, recovery, the execution salt posture', 'EX-L5 canonical failure descriptor of record — CAN-11: refusal, replay, recovery, execution salt, transport (concept:fidelity-check)'],
  ['EX-L6.yaml', 'authority boundaries,', 'EX-L6 canonical boundary descriptor of record — CAN-12: authority boundaries, decision limits, unknowns, unexecuted stages (concept:determination-record, concept:lrv)', 2],
];
const descIds = [];
for (const [file, needle, purpose, expect] of DESC) {
  descIds.push(addE('tests/descriptors/' + file, needle, AUTH_DESC, purpose, expect || 1));
}

const REGISTER_PATH = OUT + '/evidence-register.json';
reg.commission = 'DOCS-DISCOVER-05';
reg.generated_at = TODAY;
reg.policy = 'Excerpts are source evidence, not adopted definitions. Authority labels preserve source scope. Generated and interview material cannot ratify meaning or appoint authority. Each entry names the concept(s) or pattern(s) it evidences in `purpose`. Preserved entries E01..E79 were line-verified at pass-04 time (E01..E72 against lattice eceb3014..., E73..E79 against lattice c071e980...) and were re-verified against the current working tree by the DOCS-DISCOVER-05 build (per-line containment at the recorded line; E01 was corrected to the working-tree bytes for a pass-04 whitespace inaccuracy, disclosed in the manifest; sub-line excerpts E64/E68..E71 verified unchanged). New entries E80..E' + nextId + ' were located by content needle and sliced verbatim from ' + CVREL + ' (S12 coverage-validation estate), the S12 disposition of record, and tests/descriptors/ at lattice HEAD ' + REV.lattice + '; every excerpt was asserted against its locating needle before recording.';
writeJSON(REGISTER_PATH, reg);
say('evidence register extended: ' + reg.sources.length + ' entries (E80..' + nextId + ' new: ' + (nextId - 79) + ')');

// ---------------------------------------------------------------------------
// 3. Concepts: attach example_evidence to the 22 evidentially-supported concepts
// ---------------------------------------------------------------------------
const concepts = JSON.parse(readFileSync(P4 + '/discovered-concepts.json', 'utf8'));
const byId = new Map(concepts.concepts.map((c) => [c.id, c]));
const cvsrc = (line) => CVREL + '#L' + line;
// Descriptor source pointers; `expect` when the needle occurs more than once
// in the descriptor (first hit is the intended anchor in every case).
const dsrc = (file, needle, expect) => 'tests/descriptors/' + file + '#L' + findLine(LATTICE + '/tests/descriptors/' + file, needle, expect);

const EE = {
  perspective: [{
    example: 'EX-SUN (CAN-1); EX-L3 (CAN-9)',
    canonical_id: 'CAN-1, CAN-9',
    relationship: 'primary subject of its accepted estate',
    basis: 'CAN-1 demonstrates perspective conditioning in action on an external subject (A7); CAN-9 explains perspective as a concept; B3/B4 runtimes exercised by every corpus journal.',
    sources: [cvsrc(L_can[1]), cvsrc(L_can[9]), cvsrc(L_cap.A7), dsrc('EX-SUN.yaml', 'the six declared perspectives realise the'), dsrc('EX-L3.yaml', 'conditioning, interpretation, confidence')],
  }],
  'perspective-execution': [{
    example: 'EX-L3 (CAN-9)',
    canonical_id: 'CAN-9',
    relationship: 'runtime realisation of record (B3)',
    basis: 'B3 Perspective Runtime (RS-3/RS-4) FULLY COVERED E5; canonical support CAN-9; perspective selection and working set exercised by every corpus journal.',
    sources: [cvsrc(L_cap.B3), cvsrc(L_can[9]), dsrc('EX-L3.yaml', 'conditioning, interpretation, confidence')],
  }],
  lens: [{
    example: 'EX-SUN (CAN-1); EX-L3 (CAN-9)',
    canonical_id: 'CAN-1, CAN-9',
    relationship: 'primary subject of its accepted estate',
    basis: 'Lens divergence demonstrated at CAN-1 (ptolemaic vs modern astronomy); B4 lens chain + eligibility set canonical support CAN-1 + CAN-9; lens carriage in all journals + replay.',
    sources: [cvsrc(L_cap.B4), cvsrc(L_can[1]), dsrc('EX-SUN.yaml', 'the six declared perspectives realise the')],
  }],
  'lens-chain-execution': [{
    example: 'EX-SUN (CAN-1); EX-L3 (CAN-9)',
    canonical_id: 'CAN-1, CAN-9',
    relationship: 'runtime realisation of record (B4)',
    basis: 'B4 Lens Chain + Eligibility Set (RS-5/RS-6) FULLY COVERED E5; lens carriage in all journals + replay.',
    sources: [cvsrc(L_cap.B4), dsrc('EX-SUN.yaml', 'the six declared perspectives realise the')],
  }],
  knowledge: [{
    example: 'EX-P2 (CAN-4)',
    canonical_id: 'CAN-4',
    relationship: 'primary subject of its accepted estate',
    basis: 'CAN-4 primary concept list: knowledge, belief, justification; A4 FULLY COVERED E5 canonical of record.',
    sources: [cvsrc(L_can[4]), cvsrc(L_cap.A4), dsrc('EX-P2.yaml', 'record between belief and knowledge')],
  }],
  belief: [{
    example: 'EX-P2 (CAN-4); EX-B1/EX-B2 (S7 corroborating estate)',
    canonical_id: 'CAN-4',
    relationship: 'primary subject of its accepted estate',
    basis: 'CAN-4 primary concept list names belief; J3 (Belief) path of record includes the S7 belief estate EX-B1/EX-B2 (belief across worldviews). No dedicated canonical example; the concept definition remains Missing (Candidate record) — nothing promoted.',
    sources: [cvsrc(L_can[4]), cvsrc(L_j[3]), cvsrc(L_corrob), dsrc('EX-B1.yaml', 'belief systems as first-class knowledge', 2)],
  }],
  evidence: [{
    example: 'EX-P4 (CAN-6)',
    canonical_id: 'CAN-6',
    relationship: 'primary subject of its accepted estate',
    basis: 'CAN-6 primary concept: evidence; A6 FULLY COVERED E5; explicit secondary subject at CAN-5; J4 (Evidence) S12-expansion journey validated against accepted S6A/S7 evidence.',
    sources: [cvsrc(L_can[6]), cvsrc(L_can[5]), cvsrc(L_j[4]), dsrc('EX-P4.yaml', 'between evidence and assertion')],
  }],
  evolution: [{
    example: 'EX-P5 (CAN-2)',
    canonical_id: 'CAN-2',
    relationship: 'primary subject of its accepted estate',
    basis: 'CAN-2 primary concepts: knowledge evolution, evidence evolution, knowledge status; A2 FULLY COVERED E5; DV-L2 to DV-L3 evolution demonstrated echo + live.',
    sources: [cvsrc(L_can[2]), dsrc('EX-P5.yaml', 'canonical demonstration of knowledge evolution')],
  }],
  'fact-status': [{
    example: 'EX-P5 (CAN-2)',
    canonical_id: 'CAN-2',
    relationship: 'named in primary concept list (knowledge status)',
    basis: 'CAN-2 primary concept list names knowledge status; no capability-dedicated canonical example records fact status as a dedicated subject (CV-D4 enrichment space, not a deficiency).',
    sources: [cvsrc(L_can[2]), dsrc('EX-P5.yaml', 'canonical demonstration of knowledge evolution')],
  }],
  confidence: [{
    example: 'EX-L3 (CAN-9)',
    canonical_id: 'CAN-9',
    relationship: 'explicit secondary subject of its accepted estate',
    basis: 'Canonical Support rule of record: CAN-9 (EX-L3) explicitly explains confidence and interpretation as concepts; confidence records in all journals, reproduced in replay.',
    sources: [cvsrc(L_rule), cvsrc(L_can[9]), cvsrc(L_cap.A8), dsrc('EX-L3.yaml', 'conditioning, interpretation, confidence')],
  }],
  'confidence-family-registry': [{
    example: 'EX-L3 (CAN-9)',
    canonical_id: 'CAN-9',
    relationship: 'explicit secondary subject of its accepted estate',
    basis: 'A8 canonical support: CAN-9 (explicit secondary concept); 50-family registry accepted; unknown families refused (never coerced); capability-dedicated canonical example absent — recorded as CV-D4 enrichment MC-1, not a deficiency.',
    sources: [cvsrc(L_cap.A8), cvsrc(L_rule), cvsrc(L_mc1), dsrc('EX-L3.yaml', 'conditioning, interpretation, confidence')],
  }],
  registry: [{
    example: 'EX-L3 (CAN-9)',
    canonical_id: 'CAN-9',
    relationship: 'explicit secondary subject of its accepted estate',
    basis: 'A9 Interpretation Vocabulary canonical support: CAN-9 (explicit secondary concept); closed 8-class vocabulary, separated from knowledge; dedicated canonical subject absent — CV-D4 enrichment MC-2.',
    sources: [cvsrc(L_cap.A9), cvsrc(L_rule), cvsrc(L_mc2), dsrc('EX-L3.yaml', 'conditioning, interpretation, confidence')],
  }],
  conflict: [{
    example: 'EX-L4 (CAN-10); EX-C1/EX-C2 (S7 corroborating estate)',
    canonical_id: 'CAN-10',
    relationship: 'primary subject of its accepted estate',
    basis: 'CAN-10 primary concepts: contradiction, fallacy, dissonance, conflict, governance under disagreement; A10/A11/A12 FULLY COVERED E5; C1/C2 pairs preserved without resolution; corroborated by S7 and S10 value-conflict estates.',
    sources: [cvsrc(L_can[10]), cvsrc(L_cap.A17), cvsrc(L_corrob), dsrc('EX-L4.yaml', 'conflict and', 2)],
  }],
  dissonance: [{
    example: 'EX-L4 (CAN-10)',
    canonical_id: 'CAN-10',
    relationship: 'primary subject of its accepted estate',
    basis: 'A11 Cognitive Dissonance & Conflict FULLY COVERED E5; five dissonance classes represented, preserved, replayed, governed (S9 s4 of record).',
    sources: [cvsrc(L_can[10]), dsrc('EX-L4.yaml', 'conflict and', 2)],
  }],
  understanding: [{
    example: 'EX-L2 (CAN-8)',
    canonical_id: 'CAN-8',
    relationship: 'primary subject of its accepted estate',
    basis: 'CAN-8 primary concept: the understanding pipeline descriptor, evidence, understanding, proposal, candidate, governance; A16, B1, B2, B5, B6, B7, B8 canonical support.',
    sources: [cvsrc(L_can[8]), cvsrc(L_cap.B1), dsrc('EX-L2.yaml', 'evidence, understanding, proposal, candidate, governance')],
  }],
  'understanding-generation': [{
    example: 'EX-L2 (CAN-8)',
    canonical_id: 'CAN-8',
    relationship: 'runtime realisation of record (B5)',
    basis: 'B5 Generation Pipeline (RS-7..RS-10) FULLY COVERED E5; canonical support CAN-8; echo path byte-identical on replay.',
    sources: [cvsrc(L_cap.B5), cvsrc(L_can[8]), dsrc('EX-L2.yaml', 'evidence, understanding, proposal, candidate, governance')],
  }],
  'understanding-event': [{
    example: 'EX-L2 (CAN-8)',
    canonical_id: 'CAN-8',
    relationship: 'runtime realisation of record (B8)',
    basis: 'B8 Understanding Event Lifecycle (RS-2/RS-12) FULLY COVERED E5; completion boundary sole-path and immutable after Complete; replay reconstructs events.',
    sources: [cvsrc(L_cap.B8), cvsrc(L_can[8]), dsrc('EX-L2.yaml', 'evidence, understanding, proposal, candidate, governance')],
  }],
  'understanding-artefact': [{
    example: 'EX-L2 (CAN-8)',
    canonical_id: 'CAN-8',
    relationship: 'primary subject of its accepted estate',
    basis: 'CAN-8 pipeline subject: understanding artefacts carried through proposal, candidate and governance handoff; proposal/candidate records in all journals + replay (B6/B7/B8).',
    sources: [cvsrc(L_can[8]), cvsrc(L_cap.B6), cvsrc(L_cap.B8), dsrc('EX-L2.yaml', 'evidence, understanding, proposal, candidate, governance')],
  }],
  assertion: [{
    example: 'EX-L1 (CAN-7; assertion asrt-lrv-dec-1); EX-L2 (CAN-8)',
    canonical_id: 'CAN-7, CAN-8',
    relationship: 'primary subject of its accepted estate',
    basis: 'A13 canonical support names CAN-7 assertion asrt-lrv-dec-1; B6 proposal/candidate construction explicit at CAN-8 ("conditions, never records" — verified); every corpus run admits assertions through the certified pipeline.',
    sources: [cvsrc(L_cap.A13), cvsrc(L_cap.B6), cvsrc(L_can[7]), dsrc('EX-L1.yaml', 'and boundaries')],
  }],
  'determination-record': [{
    example: 'EX-L6 (CAN-12); EX-D1..D3 (S10 corroborating estate)',
    canonical_id: 'CAN-12',
    relationship: 'primary subject of its accepted estate',
    basis: 'CAN-12 primary concepts: authority boundaries, decision limits, unknowns, unexecuted stages; A13/A14 canonical support; J7/J9 paths of record include the S10 decision track and the L-C3 Authority Boundary Matrix.',
    sources: [cvsrc(L_can[12]), cvsrc(L_cap.A13), cvsrc(L_cap.A14), cvsrc(L_j[7]), dsrc('EX-L6.yaml', 'authority boundaries,', 2)],
  }],
  'fidelity-check': [{
    example: 'EX-L5 (CAN-11)',
    canonical_id: 'CAN-11',
    relationship: 'explicit secondary subject of its accepted estate',
    basis: 'A15 quote-fidelity gate exercised in the CAN-11 recovery estate (quote-fidelity gate, declared salt, bounded recovery, accepted estate; three independent anchors); J4 records the gate as the evidence-integrity mechanism.',
    sources: [cvsrc(L_cap.A15), cvsrc(L_j[4]), cvsrc(L_j[8]), dsrc('EX-L5.yaml', 'refusal, replay, recovery, the execution salt posture')],
  }],
  lrv: [{
    example: 'EX-L1..EX-L6 (CAN-7..CAN-12) plus the full accepted corpus',
    canonical_id: 'CAN-7..CAN-12',
    relationship: 'primary subject of its accepted estate',
    basis: 'The LRV corpus is the subject of record of the S11 self-description estates (A18) and the S12 ten-journey validation (10/10 PASS); J10 (Lattice) path of record: CAN-7 then CAN-8 then CAN-12, live accuracy 15/15 and 10/10.',
    sources: [cvsrc(L_can[7]), cvsrc(L_j[10]), cvsrc(L_integ)],
  }],
};

const EE_IDS = Object.keys(EE);
if (EE_IDS.length !== 22) throw new Error('expected 22 example_evidence concepts, got ' + EE_IDS.length);
for (const id of EE_IDS) {
  const c = byId.get(id);
  if (!c) throw new Error('concept id not found: ' + id);
  if (c.example_evidence) throw new Error('concept ' + id + ' already carries example_evidence');
  c.example_evidence = EE[id];
}
concepts.source_revision = REV.lattice;
concepts.discovery_pass = 'DOCS-DISCOVER-05';
concepts.example_evidence_policy = 'Concept<->example associations are recorded classifications from the ratified S12 coverage-validation estate (canonical-support rule; CV-D4; CV-D1): candidate navigation evidence, not confirmed semantic edges and not canonical-example promotion. Concepts whose canonical estate is genuinely absent (engram, identity, provenance, the WS-E B11..B18 rows, topology) deliberately carry none.';
concepts.coverage.concepts_with_example_evidence = 22;
writeJSON(OUT + '/discovered-concepts.json', concepts);
say('concepts updated: ' + concepts.concepts.length + ' concepts; example_evidence attached to ' + EE_IDS.length);

// ---------------------------------------------------------------------------
// 4. Journeys: validation_evidence on journey-lrv-validation
// ---------------------------------------------------------------------------
const journeys = JSON.parse(readFileSync(P4 + '/discovered-journeys.json', 'utf8'));
const jv = journeys.journeys.find((j) => j.id === 'journey-lrv-validation');
if (!jv) throw new Error('journey-lrv-validation not found');
if (jv.validation_evidence) throw new Error('journey-lrv-validation already carries validation_evidence');
jv.validation_evidence = {
  basis: 'LRV-S12-CV-D5 ten-journey validation of record: 10/10 PASS; AUTHORITY-ECOS-F-15-LRV-S12-DISPOSITION-01 records PASS, S12 COMPLETE · ACCEPTED, accepting 10/10 PASS user-journey coverage.',
  journeys_validated: ['Perspective', 'Knowledge', 'Belief', 'Evidence', 'Contradiction', 'Fallacy', 'Decision Support', 'Recovery', 'Governance', 'Lattice'],
  integrity: 'Result: 10/10 PASS',
  sources: [cvsrc(L_j[1]), cvsrc(L_integ), S12REL + '#L' + L_disp],
};
journeys.source_revision = REV.lattice;
journeys.discovery_pass = 'DOCS-DISCOVER-05';
journeys.policy = journeys.policy + ' DOCS-DISCOVER-05: journey-lrv-validation gains validation_evidence from the ratified S12 ten-journey validation (10/10 PASS, DISPOSITION-01); all other journeys preserved byte-unchanged.';
writeJSON(OUT + '/discovered-journeys.json', journeys);
say('journeys updated: ' + journeys.journeys.length + ' journeys; validation_evidence recorded on journey-lrv-validation');

// ---------------------------------------------------------------------------
// 5. Manifest
// ---------------------------------------------------------------------------
const inputKeys = [];
for (const f of BYTE_COPY) inputKeys.push(['design-concerns/generated/docs-discover-04/' + f, P4 + '/' + f]);
inputKeys.push(['design-concerns/generated/docs-discover-04/discovered-concepts.json', P4 + '/discovered-concepts.json']);
inputKeys.push(['design-concerns/generated/docs-discover-04/discovered-journeys.json', P4 + '/discovered-journeys.json']);
inputKeys.push(['design-concerns/generated/docs-discover-04/evidence-register.json', P4 + '/evidence-register.json']);
inputKeys.push(['../chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-S12-CV-all.md', CVMD]);
inputKeys.push(['../chorais/.fugue/work/tranche-candidates/ECOS-F-15/LRV/LRV-CEM-all.md', CEMD]);
inputKeys.push([S12REL, S12DISP]);
for (const [file] of DESC) inputKeys.push(['tests/descriptors/' + file, LATTICE + '/tests/descriptors/' + file]);
const input_sha256 = {};
for (const [key, p] of inputKeys) input_sha256[key] = sha256(p);

const manifest = {
  commission: 'DOCS-DISCOVER-05',
  status: 'Completed extended discovery refresh; non-authoritative recommendations',
  generated_by: 'docs-discover',
  generator_version: 'DOCS-DISCOVER-SKILL-01',
  generated_at: TODAY,
  source_revision: REV,
  baseline_revision: { lattice: REV.lattice, chorais: REV.chorais, pass: 'DOCS-DISCOVER-04' },
  revision_qualification: 'Repository revisions identify context, not a claim that untracked or dirty source files are committed. The generated pass directory docs-discover-05 is untracked. New excerpts were located by content needle and line-verified against the current lattice and chorais working trees at recording time; preserved pass-04 excerpts (E01..E79) were re-verified against the same working trees by this build (per-line containment at the recorded line). One correction of record was applied: E01 (internal/addressing/addressing.go:8) was recorded by pass 04 with a space where the working tree has a tab; the excerpt was corrected to the working-tree bytes after verifying the difference was whitespace-only. Sub-line excerpts E64/E68..E71 were verified unchanged. Selected working-tree input bytes are separately fingerprinted below.',
  scope: {
    project: LATTICE,
    architecture_and_history: CHORAIS + '/docs/adr and ' + CHORAIS + '/.fugue/history/ECOS-ecosystem-expansion/ECOS-F',
    lrv_coverage_estate: CHORAIS + '/.fugue/work/tranche-candidates/ECOS-F-15/LRV (LRV-S12-CV-all.md; LRV-CEM-all.md) and ' + S12DISP,
    corpus_descriptors: LATTICE + '/tests/descriptors',
    website_context: 'Publication context only; no website refresh or generation performed by discovery',
  },
  method: [
    'Re-read required documentation contracts/principles and the five mandatory design files (confirmed unchanged in substance from pass 04)',
    'Carry six pass-04 artefacts forward byte-unchanged: patterns, audiences, stories, reference surfaces, interview candidates, design-concerns summary',
    'Re-verify all 79 preserved evidence-register excerpts (E01..E79) against the current working tree before extending (per-line containment at the recorded line; E01 corrected to working-tree bytes for a pass-04 whitespace inaccuracy — disclosed; sub-line excerpts E64/E68..E71 verified unchanged)',
    'Parse the ratified S12 coverage-validation estate, locating every anchor (canonical-support rule, CAN-1..12 rows, corroborating corpus, J1..J10 rows, 10/10 integrity, capability rows A7/A8/A9/A13/A14/A15/A17/A18 and B3..B19, MC-1/MC-2) by content assertion, never hardcoded line numbers',
    'Record concept<->canonical-example associations (example_evidence) for 22 concepts from the canonical-support rule + CV-D4 + CV-D1; deliberately record none for engram, identity, provenance, the WS-E B11..B18 rows or topology, whose canonical estates are genuinely absent (B9/B10 named deficiencies; B11..B18 Go-verification only; CV-D4 MC-1/MC-2 enrichment notes preserved)',
    'Record validation_evidence on journey-lrv-validation from CV-D5 (10/10 PASS) and the S12 disposition of record (PASS; S12 COMPLETE · ACCEPTED)',
    'Extend the evidence register E80..E' + nextId + ' (68 new line-verified verbatim excerpts: rule, 12 CAN rows, corroborating corpus, 10 J rows, 10/10 integrity, 25 capability rows, S12 disposition, 17 corpus descriptors)',
    'Refresh discovered-concepts.json and discovered-journeys.json headers to DOCS-DISCOVER-05 at lattice ' + REV.lattice,
    'Validate output shape, counts, excerpt line anchors and preserved lifecycle records',
  ],
  search_qualification: 'Extended delta refresh of the pass-04 baseline with the ratified S12 coverage-validation estate: the concept inventory, journey inventory, pattern/audience/story/reference/interview inventories and all preserved excerpts are byte-unchanged; the recorded delta is the concept<->example evidence layer, the journey validation evidence and the E80..E147 register extension. WS-F/WS-S absence remains programme Authority context.',
  evidence_register: 'evidence-register.json',
  direct_excerpt_count: reg.sources.length,
  required_artifacts: [
    'design-concerns-summary.json', 'discovered-concepts.json', 'discovered-patterns.json',
    'discovered-audiences.json', 'discovered-journeys.json', 'discovered-stories.json',
    'discovered-reference-surfaces.json', 'interview-candidates.json',
    'discovery-report.md', 'discovery-readiness-report.md',
  ],
  counts: {
    total_concepts: concepts.concepts.length,
    recorded_concepts: concepts.concepts.filter((c) => c.status === 'Recorded').length,
    candidate_concepts: concepts.concepts.filter((c) => c.status === 'Candidate').length,
    missing_definitions: concepts.coverage.missing_definitions,
    concepts_with_example_evidence: EE_IDS.length,
    concepts_deliberately_without_example_evidence: 'engram, identity, provenance, signal, behaviour-handler-framework, governance-decision-execution, maturity, reevaluation, discovery, query, trust, visibility, topology and all other B11..B18/WS-E-scoped concepts (genuinely absent canonical estates)',
    total_journeys: journeys.journeys.length,
    journeys_with_validation_evidence: 1,
    total_patterns: 27,
    intended_audiences: 9,
    story_title_records: 9,
    reference_surfaces_total: 43,
    interview_candidates: 93,
    explicit_relationship_evidence: 9,
    evidence_register_entries: reg.sources.length,
    evidence_register_new_entries: nextId - 79,
    direct_excerpt_delta: nextId - 79,
  },
  reference_status: {
    implemented: 39,
    recorded: 4,
    ws_f: 'Not Started (Future Direction)',
    ws_s: 'Not Started (Future Direction)',
    programme_posture: 'Standalone completeness before mesh and server needs',
    note: 'Preserved unchanged from pass 04; WS-F/WS-S remain Not Started (Future Direction)',
  },
  lifecycle: {
    TOP: 'Capture complete; gates retired per D-TOP',
    TEN: 'Closed at Level 2 working position; retired per D-TEN',
    AUTH: 'Open - Active Hold per D-HOLD',
    SIG: 'Active per D-SIG; comparative evidence re-anchored 2026-12-09 against lattice eceb301 (pass-03 record preserved); no re-anchor performed by pass 05',
    'D-WSFS': 'WS-F/WS-S interview work held until programme Authority starts those workstreams',
  },
  mutations: {
    generated_discovery_outputs_only: true,
    interviews_begun: false,
    answers_captured: false,
    definitions_created: false,
    semantic_relationships_created: false,
    authority_assigned: false,
    approvals_performed: false,
    source_records_edited: false,
    graph_or_website_generated: false,
    runtime_tests_executed: false,
    sig_evidence_reanchored: false,
    concepts_promoted: false,
    example_evidence_promoted_to_canonical: false,
    new_found_evidence_recorded: 'S12 coverage-validation estate: 22 concept<->example associations, journey-lrv-validation validation evidence, and register delta E80..E' + nextId + ', all line-anchored',
  },
  corrections: [
    'E01 (internal/addressing/addressing.go:8): pass-04 recorded excerpt used a space after // where the working tree has a tab (comment-continuation indent). Source file unchanged since the pass-04 baseline; excerpt corrected to the working-tree bytes after verifying the difference was whitespace-only. No other preserved entry required correction (E64/E68..E71 record deliberate sub-line excerpts of unchanged files).',
  ],
  known_source_issues: [
    'The eight definitions Missing since pass 02 remain: Topology, Cluster, Narrative, Tension, Resolution, Belief, Signal and Consensus. Topology is still null-definition with no confirmed relationships.',
    'B9 (Identity & Attribution) and B10 (Engram Contract) carry ratified named deficiencies (no capability-dedicated canonical demonstration); example_evidence is deliberately not recorded for identity or engram.',
    'B11..B18 (WS-E stimulus/behaviour layer) are evidenced by Go-verification estates + disposition chains only; no canonical corpus estate exists, so example_evidence is deliberately not recorded for those concepts.',
    'A8/A9 dedicated-subject canonical absence is recorded as CV-D4 enrichment (MC-1/MC-2), not a deficiency.',
    'Project narrative, audience mapping and project adoption remain absent from every source for the two LRV observed-case stories; not invented.',
    'WS-F (Services & Surfaces) and WS-S (Security / Identity / Trust) remain Not Started (Future Direction); the programme posture is standalone completeness before mesh and server needs.',
    'The 21 d3- interview records remain unreconciled into candidate programmes.',
  ],
  input_sha256,
};
writeJSON(OUT + '/discovery-manifest.json', manifest);
say('manifest written');

// ---------------------------------------------------------------------------
// 6. Discovery report
// ---------------------------------------------------------------------------
const eeTable = EE_IDS.map((id) => {
  const e = EE[id][0];
  return '| ' + id + ' | ' + e.example + ' | ' + e.relationship + ' |';
}).join('\n');

const report = `# Lattice documentation discovery

- Operation: re-execution of \`DOCS-DISCOVER-SKILL-01\`, discovery only; pass 05 (\`DOCS-DISCOVER-05\`), an extended delta refresh of pass 04.
- Request timestamp: \`2026-12-09\`.
- Project root: \`/Users/calum.shaw-mackay/dev/lattice\`.
- Website root: \`/Users/calum.shaw-mackay/dev/website\`; publication context only.
- Lattice revision: \`${REV.lattice}\` (working tree also carries uncommitted/untracked work; new excerpts were line-verified against the current working tree).
- Chorais revision: \`${REV.chorais}\`.
- Website revision: \`${REV.website}\`.

## Scope

This pass extends the \`DOCS-DISCOVER-04\` baseline with the ratified **S12
coverage-validation estate**: \`LRV-S12-CV-all.md\` (CV-D1 capability ledger,
CV-D2 density matrix, CV-D3 gap assessment, CV-D4 canonical corpus assessment,
CV-D5 user-journey coverage review, CV-D6 coverage validation report) and the
Authority disposition of record \`AUTHORITY-ECOS-F-15-LRV-S12-DISPOSITION-01.md\`
(**PASS**; **S12 — COMPLETE · ACCEPTED**; the Authority accepts 10/10 PASS
user-journey coverage). The commission of this pass: record where every
current standalone Lattice term and capability is **exercised by an example of
record**, so that generated documentation can point readers at real,
ratified corpus evidence instead of leaving Examples sections empty or
guessing.

Programme Authority context is respected and unchanged: **WS-F (Services &
Surfaces) and WS-S (Security / Identity / Trust) are Not Started**, and the
programme posture is **standalone completeness before mesh and server needs**.
Discovery order was preserved; truthfulness findings remain Found / Not Found /
Unknown; nothing is promoted, ratified or invented by this pass.

## Method

1. Six pass-04 artefacts were carried forward **byte-unchanged** (patterns,
   audiences, stories, reference surfaces, interview candidates,
   design-concerns summary).
2. All 79 preserved evidence-register excerpts (E01..E79) were **re-verified
   against the current working tree** before extension (per-line containment at
   the recorded line). One correction of record was applied: E01 was recorded
   by pass 04 with a space where the working tree has a tab; it was corrected
   to the working-tree bytes after verifying the difference was whitespace-
   only. Sub-line excerpts (E64, E68..E71) were verified unchanged.
3. Every anchor in the S12 estate was located by **content assertion** (row
   prefixes, rule text, integrity line), never by hardcoded line number.
4. Every new excerpt was **sliced programmatically from its source file** and
   asserted against its locating needle before recording.

## Delta recorded

1. **Concept↔canonical-example associations (\`example_evidence\`) recorded for
   22 concepts**, under the canonical-support rule of record (S12 disclosure:
   canonical support = primary or explicit secondary subject of the accepted
   estate). Each association names the example, the ratified CAN designation,
   the relationship of record (primary subject / explicit secondary subject /
   runtime realisation / corroborating estate), a basis citing the CV-D1
   capability row and CV-D4 coverage row, and line-anchored sources. These are
   **candidate navigation associations, not confirmed semantic edges** and not
   canonical-example promotion.

2. **\`journey-lrv-validation\` gains \`validation_evidence\`**: the CV-D5
   ten-journey validation of record (Perspective, Knowledge, Belief, Evidence,
   Contradiction, Fallacy, Decision Support, Recovery, Governance, Lattice —
   all PASS; integrity 10/10), accepted by the S12 disposition.

3. **Evidence register extended E80..E${nextId}** (68 new line-verified
   verbatim excerpts): the canonical-support rule; the 12 ratified CAN rows
   (CV-D4); the corroborating-corpus line; the 10 validated journey rows
   (CV-D5); the 10/10 integrity line; 25 capability-ledger rows (A7, A8, A9,
   A13, A14, A15, A17, A18; B3..B10; B11..B18; B19) including the B9/B10 named
   deficiencies; the S12 disposition line; and 17 corpus descriptors of record
   from \`tests/descriptors/\`.

4. **Deliberate non-recording is itself recorded.** No \`example_evidence\` was
   attached to concepts whose canonical estates are genuinely absent: engram
   and identity (B9/B10 named deficiencies, PARTIALLY COVERED), the WS-E
   stimulus/behaviour layer (B11..B18, Go-verification estates only), and
   topology (no confirmed relationships of record). A8/A9 dedicated-subject
   absence is recorded as CV-D4 enrichment (MC-1/MC-2), not a deficiency.

5. **Concepts and journeys headers refreshed** to \`DOCS-DISCOVER-05\` at
   lattice \`${REV.lattice}\`; coverage count
   \`concepts_with_example_evidence: 22\` recorded.

## Concept↔example mapping of record

| Concept | Example of record | Relationship |
|---|---|---|
${eeTable}

## Genuinely remaining gaps (must stay marked)

- The eight definitions Missing since pass 02: Topology, Cluster, Narrative,
  Tension, Resolution, Belief, Signal, Consensus. Belief now carries
  example evidence of record but its definition remains Missing; no promotion.
- B9/B10 named deficiencies; B11..B18 Go-verification-only estates; topology.
- Narratives, audience adoption/maturity and project adoption remain absent
  from every source for all stories; not invented.
- WS-F/WS-S remain Not Started (Future Direction).

## Non-goals

No graph or website generation, no semantic-edge creation, no definitions
written, no interviews, no authority acts. This pass records evidence only.
`;

writeFileSync(OUT + '/discovery-report.md', report);
say('discovery report written');

// ---------------------------------------------------------------------------
// 7. Readiness report
// ---------------------------------------------------------------------------
const readiness = `# Lattice discovery readiness report

- Operation: \`DOCS-DISCOVER-SKILL-01\`, discovery only; pass 05 (\`DOCS-DISCOVER-05\`), an extended delta refresh of pass 04.
- Request timestamp: \`2026-12-09\`.
- Project root: \`/Users/calum.shaw-mackay/dev/lattice\`.
- Website root: \`/Users/calum.shaw-mackay/dev/website\`.
- Provenance: [design-concerns summary](./design-concerns-summary.json).
- Inventory and method: [discovery report](./discovery-report.md).

Readiness is an evidence-based assessment, not approval or a lifecycle
transition. Ratings are exclusively **NONE, LOW, MEDIUM, HIGH, COMPLETE**.
Unknown evidence is described in findings rather than used as a rating.
This report carries the pass-04 readiness assessment forward and records the
pass-05 delta: the concept↔example evidence layer and journey validation
evidence from the ratified S12 coverage-validation estate. Nothing was
promoted or invented.

## Readiness summary

| Category | Rating | Basis and principal blockers |
|---|---|---|
| Lexicon Readiness | MEDIUM | 58 concepts / 50 Recorded; 8 definitions Missing; NEW: 22 concepts carry line-anchored canonical-example associations of record; nothing promoted |
| Pattern Readiness | MEDIUM | 27 patterns, 16 Recorded repeated structures; topology/diagram/example packages still incomplete |
| Journey Readiness | MEDIUM | 17 journeys; NEW: journey-lrv-validation carries the ratified S12 ten-journey validation (10/10 PASS); audience adoption journeys still absent |
| Story Readiness | LOW | 9 Candidate titles incl. 2 evidence-backed LRV observed cases; 0 complete project narratives; adoption remains Unresolved |
| Interview Readiness | MEDIUM | 93 candidates; lifecycle gates unchanged; no interviews executed this pass |
| Reference Readiness | HIGH | 43 bounded surfaces, 39 Implemented; WS-F/WS-S Not Started |
| Graph Readiness | MEDIUM | UP from LOW: 22 ratified-estate concept↔example associations now recorded with line-anchored sources; 9 explicit relationships unchanged; missing definitions and coverage/degree gates still block COMPLETE |
| Documentation Generation Readiness | HIGH | UP from MEDIUM: evidence-backed generation materially strengthened by the ratified canonical-example and journey-validation evidence; bounded by the 8 missing definitions |
| Publication Readiness | MEDIUM | UP from LOW: regeneration from the pass-05 inventories pending; pipeline itself validated at the pass-04 regeneration (2410 pages, AT-01..AT-16 pass) |

## Lexicon Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json). The inventory is
unchanged at 58 concepts (50 Recorded, 8 Candidate name-only). The eight
missing definitions remain: Topology, Cluster, Narrative, Tension, Resolution,
Belief, Signal, Consensus.

New this pass: 22 concepts carry \`example_evidence\` — recorded classifications
from the ratified S12 canonical-support rule mapping each concept to the
canonical example(s) whose accepted estate makes it a primary or explicit
secondary subject, with line-anchored sources into \`LRV-S12-CV-all.md\` and the
corpus descriptors of record. Deliberate non-recording is documented for
engram, identity, provenance, the WS-E B11..B18 concepts and topology.
Associations are candidate navigation evidence, not confirmed semantic edges;
no concept status or definition changed.

Safe use: render the associations as Examples sections with their authority
labels; use them to route readers to ratified corpus evidence. Blocked:
claiming a complete canonical lexicon, promoting Candidate records, treating
navigation associations as semantic edges.

## Pattern Readiness: MEDIUM

Evidence: [pattern inventory](./discovered-patterns.json). Preserved
byte-unchanged from pass 04. 27 patterns with 16 Recorded repeated structures;
topology/diagram/example packages incomplete. No pass-05 delta.

## Journey Readiness: MEDIUM

Evidence: [journey inventory](./discovered-journeys.json). Preserved
byte-unchanged except \`journey-lrv-validation\`, which now carries
\`validation_evidence\`: the CV-D5 ten-journey validation of record
(10/10 PASS; every journey resolves to an example, an acceptance act and a
replay path without programme-history review), accepted by the S12 disposition
of record. This is classification evidence of record, not an adoption journey;
no audience adoption/maturity account exists anywhere in the estate.

## Story Readiness: LOW

Evidence: [story inventory](./discovered-stories.json). Preserved
byte-unchanged. The two LRV observed-case stories remain Partial with recorded
run lessons; 0 complete project narratives; project narrative, audience
mapping and project adoption remain absent from every source and must not be
invented.

## Interview Readiness: MEDIUM

Evidence: [interview candidates](./interview-candidates.json). Preserved
byte-unchanged (93 candidates). Lifecycle unchanged: TOP retired, TEN closed,
AUTH active hold, SIG active, D-WSFS gate holds WS-F/WS-S interview work until
the programme Authority starts those workstreams. No interviews executed.

## Reference Readiness: HIGH

Evidence: [reference surfaces](./discovered-reference-surfaces.json).
Preserved byte-unchanged: 43 bounded surfaces, 39 Implemented, 4 Recorded,
WS-F/WS-S Not Started (Future Direction); programme posture standalone
completeness before mesh and server needs.

## Graph Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json); [discovery
report](./discovery-report.md). UP from LOW. The graph estate now records, for
22 concepts, ratified-estate associations to canonical examples with
line-anchored sources — a material navigation layer that did not exist at
pass 04. The 9 explicit source-asserted relationships are unchanged. Still
blocking COMPLETE: the 8 missing definitions, topology (null definition, no
confirmed relationships), and the rule that navigation associations are not
semantic edges.

## Documentation Generation Readiness: HIGH

Evidence: [manifest](./discovery-manifest.json); [readiness of pass 04].
UP from MEDIUM. Evidence-backed generation is materially strengthened: concept
pages can now render Examples sections populated from the ratified S12 estate
(22 concepts), and the LRV journey page can render its validation evidence
(10/10 PASS), both with verbatim, line-anchored register citations. The
generation bound is now the remaining lexicon gap (8 missing definitions) and
the B9/B10/B11..B18 canonical absence, which is a ratified deficiency of
record, not a discovery failure.

## Publication Readiness: MEDIUM

UP from LOW. The publication pipeline (generator + validator) was proven at
the pass-04 regeneration (2410 pages; acceptance tests AT-01..AT-16 pass).
Regeneration from the pass-05 inventories is the remaining step; until then
the published subtree reflects pass-04 records. No website generation was
performed by this discovery pass.

## Mutations of record

Nothing promoted, ratified, invented or executed: no definitions created, no
semantic edges created, no concept/journey statuses changed, no interviews
begun, no graph or website generated, no runtime tests executed. The recorded
delta is evidence only, with line-anchored sources.
`;

writeFileSync(OUT + '/discovery-readiness-report.md', readiness);
say('readiness report written');

say('DOCS-DISCOVER-05 build complete');
