# Lattice documentation discovery

- Operation: re-execution of `DOCS-DISCOVER-SKILL-01`, discovery only; pass 05 (`DOCS-DISCOVER-05`), an extended delta refresh of pass 04.
- Request timestamp: `2026-12-09`.
- Project root: `/Users/calum.shaw-mackay/dev/lattice`.
- Website root: `/Users/calum.shaw-mackay/dev/website`; publication context only.
- Lattice revision: `c071e980301bc976b4f409ac5c6687bd75deff5f` (working tree also carries uncommitted/untracked work; new excerpts were line-verified against the current working tree).
- Chorais revision: `16011025cf005a6de60b2965513cca634c654152`.
- Website revision: `e0da87ea314a877a6459a36f1c4201e005c30715`.

## Scope

This pass extends the `DOCS-DISCOVER-04` baseline with the ratified **S12
coverage-validation estate**: `LRV-S12-CV-all.md` (CV-D1 capability ledger,
CV-D2 density matrix, CV-D3 gap assessment, CV-D4 canonical corpus assessment,
CV-D5 user-journey coverage review, CV-D6 coverage validation report) and the
Authority disposition of record `AUTHORITY-ECOS-F-15-LRV-S12-DISPOSITION-01.md`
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

1. **Concept↔canonical-example associations (`example_evidence`) recorded for
   22 concepts**, under the canonical-support rule of record (S12 disclosure:
   canonical support = primary or explicit secondary subject of the accepted
   estate). Each association names the example, the ratified CAN designation,
   the relationship of record (primary subject / explicit secondary subject /
   runtime realisation / corroborating estate), a basis citing the CV-D1
   capability row and CV-D4 coverage row, and line-anchored sources. These are
   **candidate navigation associations, not confirmed semantic edges** and not
   canonical-example promotion.

2. **`journey-lrv-validation` gains `validation_evidence`**: the CV-D5
   ten-journey validation of record (Perspective, Knowledge, Belief, Evidence,
   Contradiction, Fallacy, Decision Support, Recovery, Governance, Lattice —
   all PASS; integrity 10/10), accepted by the S12 disposition.

3. **Evidence register extended E80..E147** (68 new line-verified
   verbatim excerpts): the canonical-support rule; the 12 ratified CAN rows
   (CV-D4); the corroborating-corpus line; the 10 validated journey rows
   (CV-D5); the 10/10 integrity line; 25 capability-ledger rows (A7, A8, A9,
   A13, A14, A15, A17, A18; B3..B10; B11..B18; B19) including the B9/B10 named
   deficiencies; the S12 disposition line; and 17 corpus descriptors of record
   from `tests/descriptors/`.

4. **Deliberate non-recording is itself recorded.** No `example_evidence` was
   attached to concepts whose canonical estates are genuinely absent: engram
   and identity (B9/B10 named deficiencies, PARTIALLY COVERED), the WS-E
   stimulus/behaviour layer (B11..B18, Go-verification estates only), and
   topology (no confirmed relationships of record). A8/A9 dedicated-subject
   absence is recorded as CV-D4 enrichment (MC-1/MC-2), not a deficiency.

5. **Concepts and journeys headers refreshed** to `DOCS-DISCOVER-05` at
   lattice `c071e980301bc976b4f409ac5c6687bd75deff5f`; coverage count
   `concepts_with_example_evidence: 22` recorded.

## Concept↔example mapping of record

| Concept | Example of record | Relationship |
|---|---|---|
| perspective | EX-SUN (CAN-1); EX-L3 (CAN-9) | primary subject of its accepted estate |
| perspective-execution | EX-L3 (CAN-9) | runtime realisation of record (B3) |
| lens | EX-SUN (CAN-1); EX-L3 (CAN-9) | primary subject of its accepted estate |
| lens-chain-execution | EX-SUN (CAN-1); EX-L3 (CAN-9) | runtime realisation of record (B4) |
| knowledge | EX-P2 (CAN-4) | primary subject of its accepted estate |
| belief | EX-P2 (CAN-4); EX-B1/EX-B2 (S7 corroborating estate) | primary subject of its accepted estate |
| evidence | EX-P4 (CAN-6) | primary subject of its accepted estate |
| evolution | EX-P5 (CAN-2) | primary subject of its accepted estate |
| fact-status | EX-P5 (CAN-2) | named in primary concept list (knowledge status) |
| confidence | EX-L3 (CAN-9) | explicit secondary subject of its accepted estate |
| confidence-family-registry | EX-L3 (CAN-9) | explicit secondary subject of its accepted estate |
| registry | EX-L3 (CAN-9) | explicit secondary subject of its accepted estate |
| conflict | EX-L4 (CAN-10); EX-C1/EX-C2 (S7 corroborating estate) | primary subject of its accepted estate |
| dissonance | EX-L4 (CAN-10) | primary subject of its accepted estate |
| understanding | EX-L2 (CAN-8) | primary subject of its accepted estate |
| understanding-generation | EX-L2 (CAN-8) | runtime realisation of record (B5) |
| understanding-event | EX-L2 (CAN-8) | runtime realisation of record (B8) |
| understanding-artefact | EX-L2 (CAN-8) | primary subject of its accepted estate |
| assertion | EX-L1 (CAN-7; assertion asrt-lrv-dec-1); EX-L2 (CAN-8) | primary subject of its accepted estate |
| determination-record | EX-L6 (CAN-12); EX-D1..D3 (S10 corroborating estate) | primary subject of its accepted estate |
| fidelity-check | EX-L5 (CAN-11) | explicit secondary subject of its accepted estate |
| lrv | EX-L1..EX-L6 (CAN-7..CAN-12) plus the full accepted corpus | primary subject of its accepted estate |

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
