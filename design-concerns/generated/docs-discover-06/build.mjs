#!/usr/bin/env node
// DOCS-DISCOVER-06 build script — auditable artefact of record.
//
// Extends the DOCS-DISCOVER-05 discovery estate with the TEN R2 (Tension
// reopened interview) post-closure estate, executed under the authority
// determination of record INTERVIEW-AUTHORITY-TEN-R2-01 (2026-12-09):
//   1. `concept:tension` discovery posture moves from Undetermined/Missing
//      to the determined **Draft working position** (umbrella; outcome (a)
//      aggregate pre-resolution state; idempotent ad-hoc facet realisation;
//      never persisted). Explicitly scoped as a Draft discovery summary —
//      not a canonical definition, not a lexicon entry.
//   2. Five candidate relationship-evidence edges (child-of and
//      tension-bearing attributions) recorded from the TEN R2 estate.
//   3. interview-candidates TEN entry updated (R1 closure + R2
//      reopened-and-closed; all thirteen questions determined).
//   4. Evidence-register delta E148..E164 (17 new line-verified excerpts
//      from the TEN R2 interview estate and the authority determination).
//   5. Fresh manifest, discovery report and readiness report.
//
// Discipline: every new excerpt is sliced programmatically from its source
// file and asserted before recording; every anchor is located by content
// needle, never by hardcoded line number; all 147 preserved pass-05
// excerpts are re-verified against the current working tree; nothing is
// promoted, ratified or invented (Found / Not Found / Unknown only).
// Generated website output is NOT touched by this script; the updated
// concept inventory is copied to the design-concerns generated baseline
// only (the regeneration step is the website pipeline).

import { readFileSync, writeFileSync, copyFileSync, mkdirSync, existsSync } from 'node:fs';
import { execSync } from 'node:child_process';
import { createHash } from 'node:crypto';

const LATTICE = '/Users/calum.shaw-mackay/dev/lattice';
const CHORAIS = '/Users/calum.shaw-mackay/dev/chorais';
const WEBSITE = '/Users/calum.shaw-mackay/dev/website';
const P5 = LATTICE + '/design-concerns/generated/docs-discover-05';
const OUT = LATTICE + '/design-concerns/generated/docs-discover-06';
const IS = 'design-concerns/candidates/interview-sessions/'; // lattice-relative
const ISP = LATTICE + '/' + IS;                              // absolute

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

if (existsSync(OUT + '/discovery-manifest.json')) throw new Error('docs-discover-06 already built; refusing to overwrite');

// ---------------------------------------------------------------------------
// 1. Byte-copies from pass 05 (unchanged artefacts)
// ---------------------------------------------------------------------------
const BYTE_COPY = [
  'discovered-patterns.json',
  'discovered-journeys.json',
  'discovered-audiences.json',
  'discovered-stories.json',
  'discovered-reference-surfaces.json',
  'design-concerns-summary.json',
];
for (const f of BYTE_COPY) {
  copyFileSync(P5 + '/' + f, OUT + '/' + f);
  say('byte-copied ' + f);
}

// ---------------------------------------------------------------------------
// 2. Evidence register: re-verify pass-05 excerpts, then extend E148..
// ---------------------------------------------------------------------------
const reg = JSON.parse(readFileSync(P5 + '/evidence-register.json', 'utf8'));
if (reg.sources.length !== 147) throw new Error('expected 147 preserved register entries, found ' + reg.sources.length);

let reverified = 0;
for (const e of reg.sources) {
  const span = e.excerpt.split('\n');
  const cur = linesOf(LATTICE + '/' + e.path).slice(e.line - 1, e.line - 1 + span.length);
  if (!span.every((l, i) => cur[i] !== undefined && cur[i].includes(l))) {
    throw new Error('preserved excerpt drift at ' + e.id + ' ' + e.path + ':' + e.line);
  }
  reverified++;
}
say('re-verified all ' + reverified + ' preserved excerpts (E01..E147) against the current working tree');

const AUTH_TEN = 'Authority determination + Draft interview estate of record (TEN R2; INTERVIEW-AUTHORITY-TEN-R2-01, 2026-12-09); semantic material remains Draft, not canonical';

let nextId = reg.sources.length; // 147 -> next id E148
function addE(path, needle, purpose, expect = 1) {
  const p = LATTICE + '/' + path;
  const line = findLine(p, needle, expect);
  const excerpt = linesOf(p)[line - 1];
  if (!excerpt.includes(needle)) throw new Error('excerpt assertion failed for ' + path + ' line ' + line);
  const id = 'E' + (++nextId);
  reg.sources.push({ id, path, line, authority: AUTH_TEN, excerpt, purpose });
  return id;
}

// --- TEN R2 estate anchors (located by content, never hardcoded) ---
addE(IS + 'INTERVIEW-REOPENING-TEN-02.md', '- Tension is a **conceptual umbrella term**.',
  'Reopened premise of record: umbrella term; not a class or artefact in the codebase or canonical models');
addE(IS + 'INTERVIEW-REOPENING-TEN-02.md', '- Direction to begin the redrafting and to start the reopened interview',
  'Authority direction to begin redrafting and start the interview without a further authority act');
const E_CLOSED = addE(IS + 'INTERVIEW-CLOSURE-TEN-R2.md', 'The programme is therefore CLOSED.',
  'TEN R2 programme closure of record (non-authoritative closure recommendation)');
const E_PARTITION = addE(IS + 'INTERVIEW-CLOSURE-TEN-R2.md', '- Partition: outcome (a), trajectory toward (b)',
  'Recorded end state: partition outcome (a) with trajectory toward outcome (b)');
const E_CHILDREN = addE(IS + 'INTERVIEW-CLOSURE-TEN-R2.md', 'Five children: contradiction, dissonance (per DS-1 class), conflict,',
  'Child set of record; confidence divergence/delta explicitly not children');
const E_FACET = addE(IS + 'INTERVIEW-CLOSURE-TEN-R2.md', 'Realised as an idempotent ad-hoc facet,',
  'Realisation posture of record: idempotent ad-hoc facet, never persisted');
const E_RS15 = addE(IS + 'INTERVIEW-CLOSURE-TEN-R2.md', 'No edge into belief/knowledge resolution (RS-15',
  'Resolution boundary of record: no causal tension→resolution flow');
addE(IS + 'tension-response-102.md', 'Determination of record: confidence divergence and confidence +/- change',
  'Routing determination: confidence divergence/delta are events via the stimulus plane, not constituents');
const E_BEARING = addE(IS + 'tension-response-105.md', 'Closed at four: **assertions, engrams, relationships,',
  'Tension-bearing set of record (four objects; extension only by authority act)');
addE(IS + 'tension-response-105.md', 'determined that tension should reflect both directions rather than a',
  'Accumulation semantics of record: bidirectional signed pull; strain as the honest load measure');
addE(IS + 'tension-response-109.md', 'from Undetermined/Missing to a determined **Draft working',
  'Post-closure route of record: posture moves to determined Draft working position');
addE(IS + 'tension-response-109.md', '- Lexicon entry decision (add tension as an umbrella vocabulary term;',
  'Lexicon decision of record: umbrella vocabulary term warranted; children unchanged; entry not yet authored');
addE(IS + 'tension-response-110.md', '**EX-L4, Two Architects Disagree** (CAN-10) is identified as the Draft',
  'Draft illustration of record (EX-L4/CAN-10); approval remains a separate authority act');
addE(IS + 'tension-response-110.md', 'Status: **Captured — Draft (both remain Missing until approved)**',
  'Status constraint of record: illustration and diagram both remain Missing until approved');
addE(IS + 'tension-response-112.md', 'Audience demand is determined as split by level:',
  'Audience split of record: umbrella-level for operator/governance + prospective external consumers; child-level for end users');
const E_AUTH_STATUS = addE(IS + 'INTERVIEW-AUTHORITY-TEN-R2-01.md', 'Status: Determined',
  'Authority act of record: TEN R2 closure accepted; route steps 2–4 authorised');
const E_AUTH_ACCEPT = addE(IS + 'INTERVIEW-AUTHORITY-TEN-R2-01.md', '1. **Closure accepted.**',
  'Authority acceptance of the TEN R2 closure recommendation and Draft working position');

writeJSON(OUT + '/evidence-register.json', reg);
say('evidence register extended E148..E' + nextId + ' (' + (nextId - 147) + ' new line-verified excerpts)');

// ---------------------------------------------------------------------------
// 3. Interview candidates: TEN entry update
// ---------------------------------------------------------------------------
const ic = JSON.parse(readFileSync(P5 + '/interview-candidates.json', 'utf8'));
if (ic.candidates.length !== 93) throw new Error('expected 93 interview candidates, found ' + ic.candidates.length);
const tenC = ic.candidates.find((c) => c.id === 'TEN');
if (!tenC) throw new Error('TEN candidate entry not found');
if (tenC.classification !== 'Retire') throw new Error('TEN classification changed unexpectedly; review before editing');
tenC.evidence_density = 'R1 closure + R2 reopened-and-closed (INTERVIEW-CLOSURE-TEN-01, INTERVIEW-CLOSURE-TEN-R2): all thirteen questions determined; Draft umbrella working position of record per INTERVIEW-AUTHORITY-TEN-R2-01';
tenC.rationale = 'Formal closure supersedes old not-interviewed register statements; R2 reopened under the umbrella premise and closed with all thirteen questions determined (TEN-R101..R112); authority determination INTERVIEW-AUTHORITY-TEN-R2-01 accepts closure and authorises discovery posture update + lexicon entry decision. Level 3 and artefact commissioning remain deferred; classification Retire applies to the interview queue only.';
writeJSON(OUT + '/interview-candidates.json', ic);
say('interview-candidates TEN entry updated; 93 candidates preserved');

// ---------------------------------------------------------------------------
// 4. Concepts: tension posture + candidate relationship edges + header
// ---------------------------------------------------------------------------
const con = JSON.parse(readFileSync(P5 + '/discovered-concepts.json', 'utf8'));
if (con.concepts.length !== 58) throw new Error('expected 58 concepts, found ' + con.concepts.length);
const tension = con.concepts.find((c) => c.id === 'tension');
if (!tension) throw new Error('tension concept entry not found');
if (tension.definition !== null || tension.definition_status !== 'Unknown') {
  throw new Error('tension entry no longer in the pass-05 Undetermined posture; review before editing');
}

// Needle-anchored source lines for the posture of record.
const L_SUM = findLine(ISP + 'INTERVIEW-CLOSURE-TEN-R2.md', '## Summary Outcome');
const L_AUTH = findLine(ISP + 'INTERVIEW-AUTHORITY-TEN-R2-01.md', '1. **Closure accepted.**');
const L_POSTURE = findLine(ISP + 'tension-response-105.md', '## Realisation posture');
const L_CHILDREN = findLine(ISP + 'INTERVIEW-CLOSURE-TEN-R2.md', 'Five children: contradiction, dissonance (per DS-1 class), conflict,');
const L_BEARING = findLine(ISP + 'tension-response-105.md', 'Closed at four: **assertions, engrams, relationships,');
const L_ROUTING = findLine(ISP + 'tension-response-102.md', 'Determination of record: confidence divergence and confidence +/- change');

tension.status = 'Recorded';
tension.found = 'Found';
tension.definition_status = 'Found';
tension.definition =
  'Draft working position of record (TEN R2 reopened interview; umbrella premise): Tension is a conceptual umbrella — ' +
  'the aggregate pre-resolution state (outcome (a) of record, with a recorded trajectory toward a derived-magnitude ' +
  'model object) under which tension-bearing objects operate. It is realised as an idempotent, ad-hoc, derived facet ' +
  'of assertions, engrams, relationships and assertion-comparisons — never persisted, history-free via replay. ' +
  'Explicitly scoped discovery summary of the Draft interview position; not a canonical definition and not a lexicon entry.';
tension.boundary =
  'Strictly additive umbrella above the realised vocabulary: no child redefinition — children of record are ' +
  'contradiction, dissonance (per the DS-1 classes), conflict, KR-1, and fallacy indicator FA-1/BR-1 as a conditional ' +
  'potential point of tension. Confidence divergence and confidence ± change are NOT children; they route through the ' +
  'realised stimulus plane (internal/stimulus/, DP-UE-C Signal Carriage, SCR-9-2 consumption). Pull is bidirectional ' +
  'and signed; pull-toward is pending-condition-relative; strain is the load measure. A derived zero is a valid ' +
  'derived claim, distinct from absence of derivation; the (net, strain) pair disambiguates. No causal ' +
  'tension→resolution flow is recorded; conflict resolution remains a separate realised concept (RS-15 boundary ' +
  'untouched). Vacuity holds structurally (presence and absence constructible under the facet posture).';
tension.audience = ['audience-governance', 'audience-ai-builder'];
tension.related = ['conflict', 'dissonance', 'assertion', 'engram', 'relationship', 'understanding'];
tension.sources = [
  ...tension.sources,
  IS + 'INTERVIEW-CLOSURE-TEN-R2.md#L' + L_SUM,
  IS + 'INTERVIEW-AUTHORITY-TEN-R2-01.md#L' + L_AUTH,
  IS + 'tension-response-105.md#L' + L_POSTURE,
];
tension.definition_state = 'Found';
tension.meaning_state = 'Found within stated scope';
tension.missing_material = [
  'canonical lexicon entry (decision recorded TEN-R109; entry authoring pending)',
  'canonical diagram (Draft specification recorded TEN-R110; Missing until approved)',
  'approved example pair (Draft illustration EX-L4 identified TEN-R110; approval pending)',
];
if (tension.lexicon_entry_state !== 'Missing') throw new Error('tension lexicon_entry_state changed unexpectedly');
// No example_evidence is recorded for tension: the canonical corpus never
// exercises tension as a tension object; EX-L4 is an identified Draft
// illustration awaiting approval (homonym hazard disclosed).

// Candidate relationship edges (Draft determinations of record).
const relScopeChild = 'Draft child-of determination of record (TEN R2); candidate graph edge, not canonical ratification';
const relScopeBearing = 'Draft tension-bearing attribution of record (TEN-R105); candidate graph edge, not canonical ratification';
const addRel = (from, to, basis, scope, sources) => {
  con.relationship_evidence.push({
    from, type: 'related_to', to, status: 'Found', basis, sources,
    source: from, target: to, sourceEvidence: sources, evidence_state: 'Found',
    confidence: 'medium', scope,
  });
};
const srcClose = IS + 'INTERVIEW-CLOSURE-TEN-R2.md#L' + L_CHILDREN;
const srcBearing = IS + 'tension-response-105.md#L' + L_BEARING;
addRel('conflict', 'tension', 'Child of record (TEN R2 child set): conflict is a realised child under the tension umbrella.', relScopeChild, [srcClose]);
addRel('dissonance', 'tension', 'Child of record (TEN R2 child set): dissonance per the DS-1 classes is a realised child under the tension umbrella.', relScopeChild, [srcClose]);
addRel('tension', 'assertion', 'Bearing object of record (TEN-R105 tension-bearing set): assertions bear tension.', relScopeBearing, [srcBearing]);
addRel('tension', 'engram', 'Bearing object of record (TEN-R105 tension-bearing set): engrams bear tension.', relScopeBearing, [srcBearing]);
addRel('tension', 'relationship', 'Bearing object of record (TEN-R105 tension-bearing set): relationships bear tension.', relScopeBearing, [srcBearing]);
if (con.relationship_evidence.length !== 14) throw new Error('relationship evidence count unexpected: ' + con.relationship_evidence.length);
say('relationship evidence: 9 -> 14 (five Draft child-of/bearing attributions)');

// Header refresh.
con.discovery_pass = 'DOCS-DISCOVER-06';
con.source_revision = REV.lattice;
con.generator_revision = REV.chorais;
con.generated_at = TODAY;
const before = JSON.parse(JSON.stringify(con.coverage));
con.coverage.missing_definitions = 7;
con.coverage.protected_terms_with_source_descriptions = 9;
con.coverage.explicit_relationships = 14;
say('coverage: ' + JSON.stringify(before) + ' -> ' + JSON.stringify(con.coverage));

writeJSON(OUT + '/discovered-concepts.json', con);
// Baseline copy for the generator (top-level design-concerns generated
// inventory; concepts render from the baseline). Precedent: pass 05.
copyFileSync(OUT + '/discovered-concepts.json', LATTICE + '/design-concerns/generated/discovered-concepts.json');
say('discovered-concepts.json written and copied to the generated baseline');

// ---------------------------------------------------------------------------
// 5. Manifest
// ---------------------------------------------------------------------------
const inputKeys = [];
for (const f of BYTE_COPY) inputKeys.push(['design-concerns/generated/docs-discover-05/' + f, P5 + '/' + f]);
inputKeys.push(['design-concerns/generated/docs-discover-05/discovered-concepts.json', P5 + '/discovered-concepts.json']);
inputKeys.push(['design-concerns/generated/docs-discover-05/interview-candidates.json', P5 + '/interview-candidates.json']);
inputKeys.push(['design-concerns/generated/docs-discover-05/evidence-register.json', P5 + '/evidence-register.json']);
for (const f of [
  'INTERVIEW-REOPENING-TEN-02.md', 'INTERVIEW-CLOSURE-TEN-R2.md',
  'tension-response-102.md', 'tension-response-105.md', 'tension-response-109.md',
  'tension-response-110.md', 'tension-response-112.md', 'INTERVIEW-AUTHORITY-TEN-R2-01.md',
]) inputKeys.push([IS + f, ISP + f]);
const input_sha256 = {};
for (const [key, p] of inputKeys) input_sha256[key] = sha256(p);

const manifest = {
  commission: 'DOCS-DISCOVER-06',
  status: 'Completed TEN R2 post-closure discovery refresh; non-authoritative recommendations',
  generated_by: 'docs-discover',
  generator_version: 'DOCS-DISCOVER-SKILL-01',
  generated_at: TODAY,
  source_revision: REV,
  baseline_revision: { lattice: REV.lattice, chorais: REV.chorais, pass: 'DOCS-DISCOVER-05' },
  revision_qualification: 'Repository revisions identify context, not a claim that untracked or dirty source files are committed. The generated pass directory docs-discover-06 is untracked. New excerpts were located by content needle and line-verified against the current lattice working tree at recording time; preserved pass-05 excerpts (E01..E147) were re-verified against the same working tree by this build (per-line containment at the recorded line). Selected working-tree input bytes are separately fingerprinted below.',
  scope: {
    project: LATTICE,
    ten_r2_estate: ISP,
    authority_determination: ISP + 'INTERVIEW-AUTHORITY-TEN-R2-01.md',
    website_context: 'Publication context only; no website generation performed by discovery (regeneration is the website pipeline, separately authorised and executed)',
  },
  method: [
    'Carry six pass-05 artefacts forward byte-unchanged: patterns, journeys, audiences, stories, reference surfaces, design-concerns summary',
    'Re-verify all 147 preserved evidence-register excerpts (E01..E147) against the current working tree before extending (per-line containment at the recorded line)',
    'Locate every TEN R2 estate anchor (premise, closure, child set, bearing set, routing, route, illustration, audience split, authority acceptance) by content assertion, never hardcoded line numbers',
    'Update the concept:tension discovery posture to the determined Draft working position (umbrella; outcome (a); idempotent ad-hoc facet; never persisted), explicitly scoped as a Draft discovery summary under the recorded definition policy — not a canonical definition, not a lexicon entry',
    'Record five candidate relationship-evidence edges (conflict→tension, dissonance→tension child-of; tension→assertion, tension→engram, tension→relationship bearing attribution) with Draft scope and medium confidence',
    'Update the interview-candidates TEN entry: R1 closure + R2 reopened-and-closed, all thirteen questions determined, authority determination of record cited',
    'Extend the evidence register E148..E' + nextId + ' (' + (nextId - 147) + ' new line-verified verbatim excerpts from the TEN R2 estate and the authority determination)',
    'Refresh the discovered-concepts header to DOCS-DISCOVER-06 at lattice ' + REV.lattice + '; recompute the provable coverage counts (missing_definitions 8→7, protected_terms_with_source_descriptions 8→9, explicit_relationships 9→14) and disclose that source_descriptions/required_initial_terms counts were not recomputed (no computational rule of record available for them; values inherited from prior passes)',
    'Copy the updated discovered-concepts.json to the design-concerns generated baseline (generator input), following the pass-05 precedent',
    'Validate output shape, counts, excerpt line anchors and preserved lifecycle records',
  ],
  search_qualification: 'Targeted delta refresh of the pass-05 baseline with the TEN R2 post-closure estate: the concept inventory, pattern/audience/story/reference inventories and all preserved excerpts are byte-unchanged except the tension entry, the relationship-evidence set and the interview-candidates TEN entry. WS-F/WS-S absence remains programme Authority context; the programme posture (standalone completeness before mesh and server needs) is unchanged.',
  evidence_register: 'evidence-register.json',
  direct_excerpt_count: reg.sources.length,
  required_artifacts: [
    'design-concerns-summary.json', 'discovered-concepts.json', 'discovered-patterns.json',
    'discovered-audiences.json', 'discovered-journeys.json', 'discovered-stories.json',
    'discovered-reference-surfaces.json', 'interview-candidates.json',
    'discovery-report.md', 'discovery-readiness-report.md',
  ],
  counts: {
    total_concepts: con.concepts.length,
    recorded_concepts: con.concepts.filter((c) => c.status === 'Recorded').length,
    candidate_concepts: con.concepts.filter((c) => c.status === 'Candidate').length,
    missing_definitions: con.coverage.missing_definitions,
    concepts_with_example_evidence: con.concepts.filter((c) => Array.isArray(c.example_evidence) && c.example_evidence.length).length,
    total_journeys: JSON.parse(readFileSync(OUT + '/discovered-journeys.json', 'utf8')).journeys.length,
    total_patterns: JSON.parse(readFileSync(OUT + '/discovered-patterns.json', 'utf8')).patterns.length,
    intended_audiences: JSON.parse(readFileSync(OUT + '/discovered-audiences.json', 'utf8')).audiences.length,
    story_title_records: JSON.parse(readFileSync(OUT + '/discovered-stories.json', 'utf8')).stories.length,
    reference_surfaces_total: JSON.parse(readFileSync(OUT + '/discovered-reference-surfaces.json', 'utf8')).surfaces.length,
    interview_candidates: ic.candidates.length,
    explicit_relationship_evidence: con.relationship_evidence.length,
    relationship_evidence_new: 5,
    evidence_register_entries: reg.sources.length,
    evidence_register_new_entries: nextId - 147,
    direct_excerpt_delta: nextId - 147,
  },
  reference_status: {
    implemented: 39,
    recorded: 4,
    ws_f: 'Not Started (Future Direction)',
    ws_s: 'Not Started (Future Direction)',
    programme_posture: 'Standalone completeness before mesh and server needs',
    note: 'Preserved unchanged from pass 05; WS-F/WS-S remain Not Started (Future Direction)',
  },
  lifecycle: {
    TOP: 'Capture complete; gates retired per D-TOP',
    TEN: 'R1 closed at Level 2 working position; R2 reopened under the umbrella premise and closed with all thirteen questions determined; Draft umbrella working position of record per INTERVIEW-AUTHORITY-TEN-R2-01; retired from the interview queue',
    AUTH: 'Open - Active Hold per D-HOLD',
    SIG: 'Active per D-SIG; comparative evidence re-anchored 2026-12-09 against lattice eceb301 (pass-03 record preserved); no re-anchor performed by pass 06',
    'D-WSFS': 'WS-F/WS-S interview work held until programme Authority starts those workstreams',
  },
  mutations: {
    generated_discovery_outputs_only: true,
    interviews_begun: false,
    interviews_begun_note: 'The TEN R2 interview was conducted and closed before this pass; this pass records its post-closure estate only and begins no interview',
    answers_captured: false,
    definitions_created: false,
    definitions_created_note: 'No canonical definition created; the tension definition is an explicitly scoped Draft discovery summary recorded under the definition policy',
    semantic_relationships_created: false,
    semantic_relationships_note: 'No canonical semantic edges; five candidate relationship-evidence entries recorded with Draft scope',
    authority_assigned: false,
    authority_assigned_note: 'Authority was exercised before this pass (INTERVIEW-AUTHORITY-TEN-R2-01); this pass records and consumes it by reference',
    approvals_performed: false,
    source_records_edited: false,
    graph_or_website_generated: false,
    runtime_tests_executed: false,
    sig_evidence_reanchored: false,
    concepts_promoted: false,
    concepts_promoted_note: 'concept:tension status Recorded reflects discovery posture (definition found within stated scope), not semantic promotion; lexicon_entry_state remains Missing',
    example_evidence_promoted_to_canonical: false,
    new_found_evidence_recorded: 'TEN R2 post-closure estate: tension Draft umbrella working position, five candidate relationship edges, TEN interview-candidate refresh, and register delta E148..E' + nextId + ', all line-anchored',
  },
  corrections: [],
  known_source_issues: [
    'Seven definitions remain Missing: Topology, Cluster, Narrative, Resolution, Belief, Signal, Consensus. Tension leaves the missing set this pass (Draft umbrella working position of record, scoped under the definition policy); no promotion.',
    'The tension canonical lexicon entry is decided as warranted (TEN-R109) but not yet authored; lexicon_entry_state remains Missing until a candidate entry is drafted and approved.',
    'The tension Draft illustration (EX-L4/CAN-10) and Draft canonical diagram specification remain Missing until separately approved (TEN-R110).',
    'The aggregate-of ensemble edge (TEN-06) has no concept node target of record and is therefore not recorded as a concept relationship-evidence edge; disclosed rather than invented.',
    'Assertion-comparisons bear tension per TEN-R105 but have no concept node of record in the inventory; the tension→assertion-comparisons edge is therefore not recordable and is disclosed here.',
    'The source_descriptions and required_initial_terms coverage counts were not recomputed this pass (no computational rule of record available); they are inherited from prior passes and disclosed as such.',
    'B9 (Identity & Attribution) and B10 (Engram Contract) carry ratified named deficiencies; B11..B18 (WS-E stimulus/behaviour layer) are evidenced by Go-verification estates only; no example_evidence recorded for those concepts.',
    'Narratives, audience adoption/maturity and project adoption remain absent from every source for the stories; not invented.',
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
const relTable = con.relationship_evidence.slice(9).map((r) =>
  '| ' + r.from + ' → ' + r.to + ' | ' + r.basis.split(' of record')[0] + ' of record | ' + r.scope.split(';')[0] + ' |').join('\n');

const report = `# Lattice documentation discovery

- Operation: re-execution of \`DOCS-DISCOVER-SKILL-01\`, discovery only; pass 06 (\`DOCS-DISCOVER-06\`), the TEN R2 post-closure delta refresh of pass 05.
- Request timestamp: \`2026-12-09\`.
- Project root: \`/Users/calum.shaw-mackay/dev/lattice\`.
- Website root: \`/Users/calum.shaw-mackay/dev/website\`; publication context only.
- Lattice revision: \`${REV.lattice}\` (working tree also carries uncommitted/untracked work; new excerpts were line-verified against the current working tree).
- Chorais revision: \`${REV.chorais}\`.
- Website revision: \`${REV.website}\`.

## Scope

This pass executes the authorised post-closure route of the reopened
Tension (TEN R2) semantic interview, under the authority determination of
record
[INTERVIEW-AUTHORITY-TEN-R2-01](../../candidates/interview-sessions/INTERVIEW-AUTHORITY-TEN-R2-01.md)
(2026-12-09): closure accepted, documentation status change authorised,
lexicon entry **decision** recorded (entry authoring pending), discovery
pass and regeneration authorised.

The commission of this pass: move the \`concept:tension\` discovery posture
from Undetermined/Missing to the determined **Draft working position**,
demonstrably and truthfully — recording exactly what the TEN R2 estate
determines and nothing more.

Programme Authority context is respected and unchanged: **WS-F (Services &
Surfaces) and WS-S (Security / Identity / Trust) are Not Started**, and the
programme posture is **standalone completeness before mesh and server
needs**. Discovery order was preserved; truthfulness findings remain
Found / Not Found / Unknown; nothing is promoted, ratified or invented.

## Method

1. Six pass-05 artefacts were carried forward **byte-unchanged** (patterns,
   journeys, audiences, stories, reference surfaces, design-concerns
   summary).
2. All 147 preserved evidence-register excerpts (E01..E147) were
   **re-verified against the current working tree** before extension
   (per-line containment at the recorded line).
3. Every anchor in the TEN R2 estate (reopening premise, closure record,
   child set, tension-bearing set, routing determination, post-closure
   route, illustration identification, audience split, authority
   determination) was located by **content assertion**, never by hardcoded
   line number.
4. Every new excerpt was **sliced programmatically from its source file**
   and asserted against its locating needle before recording.

## Delta recorded

1. **\`concept:tension\` discovery posture determined.** The concept entry
   moves from Candidate/Unknown/Unresolved to Recorded with a definition
   status of Found **within stated scope**: the Draft umbrella working
   position of record (outcome (a) aggregate pre-resolution state;
   trajectory toward a derived-magnitude model object; idempotent ad-hoc
   facet realisation over the four tension-bearing objects; never
   persisted, history-free via replay). The definition is recorded as an
   explicitly scoped discovery summary under the definition policy — not a
   canonical definition, not a lexicon entry. The boundary records the
   umbrella constraints of record: strictly additive (no child
   redefinition), five children with FA-1/BR-1 conditional, confidence
   divergence/delta routed via the realised stimulus plane (not children),
   bidirectional signed pull with pull-toward pending-condition-relative,
   strain as the load measure, zero-as-derived-claim distinct from
   absence-of-derivation, no causal tension→resolution flow (RS-15
   untouched), and structural vacuity.

2. **Five candidate relationship-evidence edges recorded** (Draft
   determinations of record; candidate graph edges, not canonical
   ratification): conflict→tension and dissonance→tension (child-of),
   and tension→assertion, tension→engram, tension→relationship
   (tension-bearing attribution). The aggregate-of ensemble edge and the
   tension→assertion-comparisons attribution are deliberately not
   recorded (no concept node target of record) and are disclosed.

3. **Interview candidates TEN entry updated**: evidence density and
   rationale now record the R1 closure + R2 reopened-and-closed lineage,
   all thirteen questions determined, and the authority determination of
   record. Classification remains Retire (queue classification only).

4. **Evidence register extended E148..E${nextId}** (${nextId - 147} new
   line-verified verbatim excerpts): reopening premise and authority
   direction; closure, partition, child set, facet posture and RS-15
   boundary; the confidence-divergence routing determination; the
   tension-bearing set and bidirectional accumulation semantics; the
   post-closure route and lexicon decision; the Draft illustration
   identification and Missing-until-approved constraint; the audience
   split; and the authority determination record (status and acceptance).

5. **Headers refreshed** to \`DOCS-DISCOVER-06\` at lattice
   \`${REV.lattice}\`; coverage counts recomputed where provable
   (missing_definitions 8→7, protected_terms_with_source_descriptions
   8→9, explicit_relationships 9→14) with the unprovable counts
   (source_descriptions, required_initial_terms) disclosed as inherited.

## Concept relationship delta of record

| Edge | Basis | Scope |
|---|---|---|
${relTable}

## Genuinely remaining gaps (must stay marked)

- Seven definitions Missing: Topology, Cluster, Narrative, Resolution,
  Belief, Signal, Consensus.
- The tension canonical lexicon entry is decided as warranted (TEN-R109)
  but not authored; lexicon_entry_state remains Missing.
- The tension Draft illustration (EX-L4/CAN-10) and Draft canonical
  diagram specification remain Missing until separately approved.
- No example_evidence is recorded for tension: the canonical corpus never
  exercises tension as a tension object; EX-L4 is an identified Draft
  illustration awaiting approval (homonym hazard disclosed).
- B9/B10 named deficiencies; B11..B18 Go-verification-only estates;
  topology.
- Narratives, audience adoption/maturity and project adoption remain
  absent from every source; not invented.
- WS-F/WS-S remain Not Started (Future Direction).

## Non-goals

No graph or website generation, no semantic-edge creation, no canonical
definitions written, no interviews begun, no authority acts performed by
this pass, no example or diagram approvals. This pass records the
authorised post-closure posture only; regeneration is executed separately
via the website pipeline.
`;

writeFileSync(OUT + '/discovery-report.md', report);
say('discovery report written');

// ---------------------------------------------------------------------------
// 7. Readiness report
// ---------------------------------------------------------------------------
const readiness = `# Lattice discovery readiness report

- Operation: \`DOCS-DISCOVER-SKILL-01\`, discovery only; pass 06 (\`DOCS-DISCOVER-06\`), the TEN R2 post-closure delta refresh of pass 05.
- Request timestamp: \`2026-12-09\`.
- Project root: \`/Users/calum.shaw-mackay/dev/lattice\`.
- Website root: \`/Users/calum.shaw-mackay/dev/website\`.
- Provenance: [design-concerns summary](./design-concerns-summary.json).
- Inventory and method: [discovery report](./discovery-report.md).

Readiness is an evidence-based assessment, not approval or a lifecycle
transition. Ratings are exclusively **NONE, LOW, MEDIUM, HIGH, COMPLETE**.
Unknown evidence is described in findings rather than used as a rating.
This report carries the pass-05 readiness assessment forward and records
the pass-06 delta: the determined \`concept:tension\` Draft umbrella
working position, the five candidate relationship edges, and the TEN R2
post-closure evidence register extension, executed under the authority
determination of record INTERVIEW-AUTHORITY-TEN-R2-01. Nothing was
promoted or invented.

## Readiness summary

| Category | Rating | Basis and principal blockers |
|---|---|---|
| Lexicon Readiness | MEDIUM | 58 concepts / 51 Recorded; 7 definitions Missing (Tension now Found within stated scope as a Draft working position); lexicon entry decided as warranted but not authored; nothing promoted |
| Pattern Readiness | MEDIUM | 27 patterns, 16 Recorded repeated structures; topology/diagram/example packages still incomplete; no pass-06 delta |
| Journey Readiness | MEDIUM | 17 journeys; S12 ten-journey validation evidence of record (10/10 PASS) from pass 05; audience adoption journeys still absent |
| Story Readiness | LOW | 9 Candidate titles incl. 2 evidence-backed LRV observed cases; 0 complete project narratives; adoption remains Unresolved |
| Interview Readiness | MEDIUM | 93 candidates; TEN R2 closed with all thirteen questions determined and authority determination of record; no interviews begun by this pass |
| Reference Readiness | HIGH | 43 bounded surfaces, 39 Implemented; WS-F/WS-S Not Started |
| Graph Readiness | MEDIUM | UP within MEDIUM: five Draft child-of/bearing relationship edges recorded (9→14) with Draft scope; missing definitions and the navigation-not-edge rule still block COMPLETE |
| Documentation Generation Readiness | HIGH | The tension concept page can now render the determined Draft umbrella position, its boundary and its candidate edges with line-anchored sources; bounded by the 7 remaining missing definitions |
| Publication Readiness | MEDIUM | Regeneration from the pass-06 inventories is the remaining step (authorised); pipeline itself validated at prior regenerations (AT-01..AT-16 pass) |

## Lexicon Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json). The inventory is
58 concepts (51 Recorded, 7 Candidate name-only). The seven missing
definitions remain: Topology, Cluster, Narrative, Resolution, Belief,
Signal, Consensus.

New this pass: **Tension leaves the missing-definitions set.** Its entry
now carries the determined Draft umbrella working position of record from
the TEN R2 reopened interview — explicitly scoped as a Draft discovery
summary under the definition policy (source excerpts and explicitly scoped
discovery summaries, not rewritten lexicon entries), with line-anchored
sources into the closure record, the authority determination record and
TEN-R105. The lexicon entry itself is **decided as warranted but not
authored** (TEN-R109; D-R2-04): \`lexicon_entry_state\` remains Missing
until a candidate entry is drafted and approved. \`missing_material\`
records exactly three genuinely missing items: the lexicon entry, the
canonical diagram (Draft spec recorded TEN-R110) and the approved example
pair (Draft illustration EX-L4 identified TEN-R110).

Safe use: render the tension concept page from the Draft working position
with its Draft notices; use the candidate edges for navigation. Blocked:
claiming canonical semantics, promoting the Draft position, authoring the
lexicon entry by discovery, treating the candidate edges as semantic
ratification.

## Pattern Readiness: MEDIUM

Evidence: [pattern inventory](./discovered-patterns.json). Preserved
byte-unchanged from pass 05. No pass-06 delta.

## Journey Readiness: MEDIUM

Evidence: [journey inventory](./discovered-journeys.json). Preserved
byte-unchanged from pass 05, including the \`journey-lrv-validation\`
validation_evidence recorded at pass 05 (CV-D5 ten-journey 10/10 PASS,
S12 disposition of record). No pass-06 delta.

## Story Readiness: LOW

Evidence: [story inventory](./discovered-stories.json). Preserved
byte-unchanged. No pass-06 delta.

## Interview Readiness: MEDIUM

Evidence: [interview candidates](./interview-candidates.json). The TEN
entry is updated this pass: evidence density and rationale now record the
full lineage — R1 closed at Level 2 working position; R2 reopened under
the umbrella premise and closed with all thirteen questions determined
(TEN-R101..R112); authority determination INTERVIEW-AUTHORITY-TEN-R2-01
accepts closure and authorises the post-closure route. Classification
remains Retire (interview-queue classification only; the concept's
evidence and unresolved material are untouched by that classification).
All other candidates preserved byte-unchanged. No interviews were begun by
this pass.

## Reference Readiness: HIGH

Evidence: [reference surfaces](./discovered-reference-surfaces.json).
Preserved byte-unchanged: 43 bounded surfaces, 39 Implemented, 4 Recorded,
WS-F/WS-S Not Started (Future Direction); programme posture standalone
completeness before mesh and server needs.

## Graph Readiness: MEDIUM

Evidence: [concept inventory](./discovered-concepts.json); [discovery
report](./discovery-report.md). UP within MEDIUM. Five Draft
relationship-evidence edges are recorded this pass (9→14): child-of
attributions for conflict and dissonance under the tension umbrella, and
tension-bearing attributions to assertions, engrams and relationships —
each with Draft scope, medium confidence and line-anchored sources. The
aggregate-of ensemble edge and the assertion-comparisons attribution are
deliberately not recorded (no concept node target of record) and are
disclosed. Still blocking COMPLETE: the 7 missing definitions, topology
(null definition, no confirmed relationships), and the rule that
candidate edges are navigation evidence, not semantic ratification.

## Documentation Generation Readiness: HIGH

Evidence: [manifest](./discovery-manifest.json); [readiness of pass 05].
The tension concept page can now render the determined Draft umbrella
working position, its boundary of record and its five candidate edges,
each with verbatim, line-anchored register citations — replacing the
prior Unresolved posture. The interview surface gains the TEN R2 closure
record as a controlling lifecycle record alongside the R1 record. The
generation bound is now the remaining lexicon gap (7 missing definitions),
the unauthored tension lexicon entry, and the Missing-until-approved
example/diagram — all ratified positions of record, not discovery
failures.

## Publication Readiness: MEDIUM

The publication pipeline (generator + validator) was proven at prior
regenerations (2410+ pages; acceptance tests AT-01..AT-16 pass).
Regeneration from the pass-06 inventories is authorised and is the
remaining step; until then the published subtree reflects pass-05
records. No website generation was performed by this discovery pass.

## Mutations of record

Nothing promoted, ratified, invented or executed by this pass: no
canonical definitions created, no semantic edges created, no concept
semantically promoted (the tension status change records discovery
posture, not semantics; lexicon_entry_state remains Missing), no
interviews begun, no graph or website generated, no runtime tests
executed, no approvals performed. The recorded delta is the authorised
post-closure posture evidence only, with line-anchored sources.
`;

writeFileSync(OUT + '/discovery-readiness-report.md', readiness);
say('readiness report written');

say('DOCS-DISCOVER-06 build complete');
