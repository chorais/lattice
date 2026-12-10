# RESULTS NOTE — ECOS-F:16 Tranche-16-Operationalisation-Validation

> First instantiated 2026-12-09 (LRV2 P2 OUV-1 run-01 execution batch —
> session-log §21). No results-note file existed previously at this
> root; disclosed at instantiation.

Programme: ECOS Ecosystem Expansion · ECOS-F:16
Workstream: T16-W2 (LRV2) — Operational Understanding Validation (P2)
Evidence discipline: ADDENDUM-02 (DESIGN / OPERATIONAL / FAILURE — only
OPERATIONAL evidence may satisfy AC/TD; FAILURE evidence acceptable when
captured, explained, governed, traceable). All executor evidence is
CANDIDATE — no acceptance is self-granted (G-11/G-12; no commits).

## Run-batch status (2026-12-09)

### OUV-1 — Persistent Knowledge — run-01 — Phases A · B · C COMPLETE

Evidence root: `LRV2/OUV-1/run-01/`

- `execution-gate.yaml` — all five ADDENDUM-02 execution gates recorded
  (descriptor EX-S11-LIVE-1 · digest of record `a0a47640…77d328` ·
  endpoint of record `http://192.168.68.86:11434` · `gemma4:12b` ·
  temp 0 · NUM_CTX 16384 · NUM_PREDICT 8192).
- `ouv1-run-01-record.yaml` — composite record binding the phase records.
- **Phase A** (`phase-a-live-understanding/`) — attempt-03 SUCCESS:
  live understanding cycle via `bin/lrv` at the endpoint of record
  (journal digest `4abf5d8b…`; write-once capture-and-pin set;
  single-perspective scope disclosed). Attempts 01/02 retained verbatim
  as FAILURE EVIDENCE (macOS Local-Network privacy — execution-vehicle
  fact, not a provider failure; unblocked by Authority grant of record).
- **Phase B** (`phase-b-postgres-restart-chain/`) — ALL PASS; restart
  chain of record (persist → enumerate → discovery → determination →
  foundation → query → verify, each a separate OS process); six
  cross-provider compare reports AGREE (`phase-b-record.yaml`).
- **Phase C** (`phase-c-continuity/`) — 8/8 pre/post restart capture
  pairs IDENTICAL (0 unexplained persistence transitions — TD-LRV2-7
  supported); governance continuity PASS in both estates (typed ET-1
  refusal of vacuous Authority + estate growth 1→2 records, canonical
  order, lineage hash intact) (`phase-c-record.yaml`).

Findings of record: `fa-assertion://` trace/explain/inspect/verify
deterministic UNRESOLVED (AM-4 seam, local-only) — boundary-behaviour
continuity, not a lineage break.

### Posture

- AC-LRV2-6 · AC-LRV2-23 · TD-LRV2-7 supported of record (CANDIDATE).
- No AC/TD criterion self-ACCEPTED.
- Next: OUV-2 (Knowledge Evolution) in ratified order, then OUV-3..6,
  implementation ledger → D3..D6 → D9 → D7 → D8.

### OUV-2 — Knowledge Evolution — run-01 — EV-1..EV-5 COMPLETE

Evidence root: `LRV2/OUV-2/run-01/` (write-once)

Under AUTHORITY-ECOS-F-16-LRV2-OUV-2-01 + ADDENDUM-01: stop conditions
SC-1..SC-5 operative — **none triggered**; no rollback/recovery events.
Estate: postgres `lrv2_ouv1_estate` carried from OUV-1 (pre-state
FA-ASSERTION=2, both Evidenced). Scratch-first discipline: the full
chain was validated in throwaway `run-01/scratch-estate` before the
live estate was touched — identical outcomes and digests.

- `execution-gate.yaml` — all five ADDENDUM-02 execution gates recorded.
- `ouv2-run-01-record.yaml` — composite record binding the event records.
- **EV-1** (`ev-1-persist/`) — persisted `FA-ASSERTION/asrt-positive-003`
  (sha `b9456b34…`). Post-execution finding of record: the declared
  `Supersedes: asrt-positive-002` edge operated as a TA-05/UPS-7
  succession claim — 003 attached as successor tip of the 002 chain; the
  002 record remained byte-immutable (`df0d39e4…`, identical to its
  OUV-1 copy, proven via read-only psql `encode(sha256(document),'hex')`);
  the 002 address now resolves to the chain's current record with the
  verify trace disclosing it explicitly. Explained, attributed,
  non-blocking — not a lineage break.
- **EV-2** (`ev-2-extension/`) — persisted
  `FF-EVOLUTION-STATE/ff-evolution-state-ouv2-001` (`bbfdadff…`) +
  `FF-EVOLUTION-EVIDENCE/ff-evolution-evidence-ouv2-001` (`8928afa4…`)
  as knowledge extension.
- **EV-3** (`ev-3-promotion/`) — propose (`Evidenced → Authorised`
  promotion; proposal_digest `fcd95819…2b42d1`; candidate sha
  `b82b67c2…`) + determine (decision accepted, verbatim; governance
  record `fb-governance-records-ouv2-001` sha `3d3b96f6…`).
- **EV-4** (`ev-4-foundation/`) — foundation event (trigger Governance
  Initiation; linkage to the accepted decision; FD record
  `fd-reeval-trigger-ouv2-001` sha `c11f64ca…`; `re_evaluation_executed:
  false`).
- **EV-5** (`ev-5-lineage-inspection/`) — post-state 12-class
  enumeration: **exactly six additions, zero modifications, zero
  removals**; `audit/mutation-audit-table.yaml` binds every delta to a
  persisted attributable event with estate-level sha256 cross-checks
  against persist-time hashes (all match). Address-resolution
  investigation in `ev-5-lineage-inspection/address-resolution/`
  (OUV-1 fs control-estate lookup correct; deterministic /tmp repro).

Findings of record: honesty boundary — the foundation persists a
trigger-event only; the estate's Fact Status does not change during
OUV-2 (lifecycle execution is ECOS-F:9); evolution is evidenced as
governance-recorded change. Lookup double-lists the tip of a
two-length chain (`LookupAddresses` discloses the tip per walked ref;
disclosure-level machinery artifact, routed to the design-concern
surface, no code modified during the evidence run). Export = JSON
container `{class,id,document}` with the embedded document byte-exact;
FF/FB/FD classes export-ineligible (lifecycle-realised schemes only).
Governance/FD records located deterministically but content-withheld
via the B-7 gate (VISIBILITY-DENIED, honest negative). Carried dangling
typed refs `asrt-evidence-000`/`asrt-evidence-002` unchanged from
OUV-1, disclosed in the audit table.

### Posture (after OUV-2)

- AC-LRV2-2 · 3 · 5 · 15 · 21 · 22 and TD-LRV2-3 · 4 · 5 (0/0/0)
  supported of record (CANDIDATE).
- No AC/TD criterion self-ACCEPTED.
- Next: OUV-3 (Real Provider Behaviour) in ratified order, then
  OUV-4..6, implementation ledger → D3..D6 → D9 → D7 → D8.

### OUV-3 — Real Provider Behaviour — run-01 — Providers A/B/C/D COMPLETE

Evidence root: `LRV2/OUV-3/run-01/`

Under AUTHORITY-ECOS-F-16-LRV2-OUV-3-01 + ADDENDUM-01: PEX-1..PEX-10
per-provider execution protocol; variance classes PV-1..PV-4; stop
conditions SPV-1..SPV-4 operative — **none triggered**. Serial execution
A → B → C → D, no cross-consumption; comparison only after all estates
closed. Authorised matrix of record: A `gemma4:26b` · B `gemma4:12b` ·
C `gpt-oss:latest` @ `http://192.168.68.86:11434`; D = unauthorised-model
refusal run (`llama3:latest`, present on the same endpoint but outside
the closed authorised set — never consumed as a provider). Explainability
only — no benchmarking.

Per-provider write-once records (each dir: `execution-manifest.yaml`
PEX-3 · `journal.yaml` · `journal-llm-captures{,-a2,-a3}/` ·
`fs-estate/` · `provider-record.yaml` PEX-9/10 with classification +
inline rationale):

- **Provider A** (`provider-a-gemma4-26b/`) — **PV-2 Variant**; accepted
  attempt 3/3 after two TPR-3 quote-fidelity gate refusals
  (substituted-class defects; declared + runtime-declared salts; attempt
  lineage preserved; accepted-with-disclosed-defects Fringe=1/Elided=1/
  Substituted=3). Journal digest `77728d58…`; understanding digest
  `1546ecde…`.
- **Provider B** (`provider-b-gemma4-12b/`) — **PV-2 Variant**; accepted
  attempt 1/3. Journal digest `9ea8158f…`; understanding digest
  `670ae6ba…`.
- **Provider C** (`provider-c-gpt-oss/`) — **PV-2 Variant**; accepted
  attempt 1/3; structural variance explained (2 proposals/candidates vs
  3 — content-derived: 2 declared assertions; runtime derivation posture
  identical). Journal digest `a50b4ba4…`; understanding digest
  `8d7118bd…`.
- **Provider D** (`provider-d-unauthorised-refusal/`) — **PV-4 Failure**;
  typed ET-1 fail-closed model-gate refusal (exit 1,
  `cmd/lrv/provider_llm.go`) AFTER descriptor load (fs-estate residue =
  the 2 descriptor-declared input records, retained verbatim) and BEFORE
  any transport; no journal. Retained verbatim as FAILURE EVIDENCE, not
  normalised — strongest AC-LRV2-31/36 demonstration: an unauthorised
  model cannot enter the estate by self-declaration.

Findings of record: divergence point — all 8 descriptor-stage digests
byte-identical across A/B/C AND identical to the OUV-1 Phase A run
(cross-session determinism); divergence begins EXACTLY at the
Understanding Result stage; the only prompt variance across providers is
the declared EXECUTION SALT line. 5-conclusion common set shared by all
three providers; zero contradictions (PV-3 = 0). Governance boundary
doctrine byte-identical; RS-15 intake decided nothing in all runs; gates
uniform; 0 drifts. Replay 11/11 stage pairs Original == Replay in all
three journals. Classification 4/4 (PV-1:0 · PV-2:3 · PV-3:0 · PV-4:1),
every classification with inline rationale (AC-LRV2-42). Journal digest
convention documented in OUV3-D1: the embedded self-declared digest is
the digest of record, not the file-byte sha256.

Deliverables of record: `variance-ledger/ouv3-d1-provider-variance-ledger.yaml`
(OUV3-D1) · `reports/ouv3-d2..ouv3-d9` (D2 behaviour · D3 variance ·
D4 governance stability analysis · D5 failure · D6 determination ·
D7 recovery · D8 governance stability report · D9 classification
ledger) · `execution-gate.yaml` (all five gates) · composite
`ouv3-run-01-record.yaml`.

### Posture (after OUV-3)

- AC-LRV2-27..36 and TD-LRV2-8..18 (100%/0 values of record) supported
  of record (CANDIDATE).
- No AC/TD criterion self-ACCEPTED.
- Next: OUV-4 (Cross-Service Understanding) in ratified order —
  Model-1 Exchange Fabric realisation via `lattice-exchange` under the
  WSF-D7-OD1 implementation authority (two participants ·
  governance-gated exchange · exchange record · provenance
  preservation; bridge-lattice scenario explicitly out of scope,
  deferred to a later tranche); then OUV-5..6, implementation ledger →
  D3..D6 → D9 → D7 → D8.

---

## OUV-4 run-01 — Cross-Service Understanding (Model-1 Governed Knowledge Transfer)

Executed 2026-12-09 under AUTHORITY-ECOS-F-16-LRV2-OUV-4-01 + ADDENDUM-01/02/03.
Evidence root: `LRV2/OUV-4/run-01/`. Invocation: `go run ./cmd/lattice-exchange`,
`go run ./cmd/lattice persist` against the disclosed working tree.

Participants: S1/Srv1 (origin steward `steward-s1`, **filesystem** estate) ↔
S2/Srv2 (receiving steward `steward-s2`, **sqlite** estate) — two participants,
two independent persistence profiles, two agreements of record
(`lrv2-ouv4-agreement-s1-to-s2`, `…-s2-to-s1`), plus a dedicated
`refusal-receiver` estate for the M2/M3 failure legs (disclosed rationale:
keeps `govrec-import-XCHG-NNN` identifiers in the main estates unperturbed).

Matrix results — **M1..M10 all PASS**:

- M1 positive transfer: 2 accepted at S2 (sun-star `02e77f52…`,
  disease-micro `b070c41c…`), governed as Acceptance/Visibility.
- M2 integrity failure: one statement byte-mutation caught (`02e77f52…` →
  `e5363d82…`, manifest untouched); refused `integrity`, companion entry
  accepted — per-entry isolation demonstrated. Tampered artefact never
  persisted.
- M3 governance refusal: hand-composed point (disclosed §17 technique) with
  the canonical vacuous-Authority substitution (`50768746…` correct in
  manifest); receiver-side Layer A gate refused **FF-3/PR-1** ("authority
  origin unestablishable") before persistence; governed Review/Challenge.
- M4 provenance extension: extend-never-replace verified line-by-line for
  both artefacts — exactly 4 exchange keys appended
  (`origin_steward`, `exchange_record`, `exchange_agreement`,
  `lineage_continuation`), all origin content preserved, nothing rewritten.
- M5 replay reconstruction: **16/16 executable checks** (digests verified
  against file bytes at run time).
- M6 cross-provider exchange: provider-A/B digests of record (OUV-3) survive
  exchange and coexist with receiver provenance; **no live provider calls**
  (exchange requires none; diversity carried as provenance metadata).
- M7 authorship from evidence alone: who created (steward-s1/S1), where
  originated (S1/Srv1), who owns now (steward-s2/S2) — all answered from
  manifest + exchange record + imported Authority keys + import report.
- M8 derived attribution: B (`asrt-s2-sun-fusion`) and D
  (`asrt-s2-antibiotics`) authored at S2/Srv2 with provider-B context,
  `Derived From` contract-field linkage to A/C; no exchange keys at creation.
- M9 bi-directional recognition: return leg S2→S1 — B/D accepted
  (`55264512…`, `941c8ac3…`), A/C refused **collision, fail-closed**;
  S1 originals verified byte-identical after refusal (no overwrite).
- M10 provenance-chain replay: **17/17 executable checks** — full round trip
  A→transfer→B→return reconstructable from evidence alone; authorship
  (S2) and stewardship (S1 custody) distinct on the receiver document.

Stop conditions OUV4-S1..S6 and STA-1..STA-5: **NOT TRIGGERED** — every
refusal carries a recorded reason and a governed admission record; provenance,
stewardship, governance and replay all answerable from evidence alone.

Threshold arithmetic of record (CANDIDATE): TD-LRV2-19/20/21 = 4/4 = 100%,
TD-LRV2-22/23/24 = 0. Unclassified exchange outcomes: 0. Authorship /
stewardship remain distinct in both directions (STA-4 not triggered).

Deliverables of record: `execution-gate.yaml` (five gates) · composite
`ouv4-run-01-record.yaml` · `scenarios/m1..m10` (EXC-1..8 captured per
exchange) · `matrices/ouv4-sa1-steward-attribution-matrix.yaml` +
`matrices/ouv4-sa2-assertion-derivation-matrix.yaml` ·
`variance-ledger/ouv3-d1-extension.yaml` (9 entries, 0 unclassified) ·
`reports/ouv4-d1..d9`.

### Posture (after OUV-4 run-01)

- AC-LRV2-48..70, 58..61, 21/22 and TD-LRV2-19..24 supported of record
  (CANDIDATE). No AC/TD criterion self-ACCEPTED.
- Model-1 validated as **Governed Knowledge Transfer** within commissioned
  scope — exchange, not conversation (no discovery/RPC/mesh/federation).
- Steward attribution is declared operational provenance, not security
  (authentication/trust fabric remain future concerns, per ADDENDUM-02 §11).
- Next: OUV-5 (Operational Recovery) in ratified order, then OUV-6, then
  implementation ledger → D3..D6 → D9 → D7 → D8.

## OUV-5 run-01 — Operational Recovery (Failure → Detection → Governance → Recovery → Replay → Explanation)

Executed 2026-12-09 under AUTHORITY-ECOS-F-16-LRV2-OUV-5-01 + ADDENDUM-02/03,
fixed order R1→R2→R3→R4→R5, each scenario completed and evidenced before the
next began. Evidence root: `LRV2/OUV-5/run-01/`. Invocation: `go run ./cmd/lrv`
(descriptor-driven live cycles), `go run ./cmd/lattice persist/enumerate/foundation`,
`go run ./cmd/lattice-exchange` against run-scoped fs estates. Recovery chain of
record: **Failure → Detection → Governance → Recovery → Replay → Explanation**.

Matrix results — **R1..R5 all PASS**:

- R1 runtime interruption: declared SIGKILL mid-provider-call (attempt-01,
  salt `lrv2-ouv5-r1-a01b`); recovery from known-valid state per ADDENDUM-02
  RP-3/RP-4/RP-5 (attempt-02, fresh salt `lrv2-ouv5-r1-a02`, journal digest
  `a80e6f3c…aa77d`, 11 replay entries); interrupted and recovered estates
  **byte-identical** (ESTATES-BYTE-IDENTICAL). A prior undelcared driver-abort
  attempt (attempt-00) is retained and disclosed verbatim; never counted
  toward AC/TD.
- R2 knowledge mutation failure: two invalid mutations refused by the
  estate's own governance surfaces — register closed-set trigger gate
  ET-1 E-ENUM-MEMBERSHIP (ADR-0132 D-4/INV-8) and Stage-1 realised-population
  content-free denial (ADR-0126); governed recovery admitted the FD
  trigger-event record (`66d7d0cc…07e7f`, round_trip_verified true); the
  **byte-identical duplicate re-execution was refused at persist (IA-01)** —
  the machinery itself proves re-execution cannot rewrite history. B-11
  assessment digest identical to the accepted OUV-2 run-01 digest.
- R3 exchange failure: tampered transfer refused at the receiving integrity
  gate pre-admission with a Review/Challenge governance record persisted into
  a dedicated refusal receiver (NO artefact admitted); governed recovery
  import admitted with acceptance governance record and KEM §10 provenance
  extension (origin preserved, receiver added, nothing rewritten — four-way
  digest identity); duplicate re-import refused with the receiver estate
  byte-identical pre/post.
- R4 provider failure: three typed fail-closed ET-1 refusals (Transport ×2 —
  dial tcp i/o timeout; Completion ×1 — done_reason "length" with eval_count
  32 and one honestly-recorded provider-side variance, prompt_eval_count 2430
  vs scratch 2432, IC-class); one governed in-run salted recovery chain (a03:
  2 gate-refused attempts recorded with per-attempt fidelity disclosure, first
  gate-passing attempt accepted, fidelity Elided=3 Substituted=3 disclosed);
  one **declared provider substitution A (gemma4:26b) → B (gemma4:12b)** with
  B accepted attempt 1; 6/6 variance outcomes classified (TD-LRV2-31 posture).
- R5 recovery chain validation: composite read-only validation over retained
  evidence — six-link chain reconstructed per constituent scenario;
  **machine digest verification 6/6 declared chain anchors MATCH** (R1 journal
  embedded; R2 FD record byte-exact; R3 refusal + acceptance govrecs
  byte-exact; R4 a03 + a04-recovery journals embedded); 15 rec files across
  R1..R3 counted present.

Stop conditions OUV5-S1..S6 and R4-S1..R4-S6: **NOT TRIGGERED**. Every
recovery event captured (REC-1..5 schema, ADDENDUM-02 §3), classified
(Runtime / Knowledge / Exchange / Provider / Composite — no generic class),
replayable, governed and explainable. Recovery extended history and never
rewrote it (0 rewrites, 0 lineage losses, 0 unexplained outcomes).

Threshold arithmetic of record (CANDIDATE): TD-LRV2-25/26/27 = 5/5 = 100%,
TD-LRV2-28/29/30 = 0; R4-scoped TD-LRV2-31 = 6/6 = 100%, TD-LRV2-32 = 1/1 =
100%, TD-LRV2-33 = 2/2 = 100%, TD-LRV2-34/35 = 0.

Deliverables of record: `execution-gate.yaml` + scenario-scoped gates (r2, r3,
r4) · per-scenario composite records `r1..r5-record.yaml` · rec-1..5 per
scenario + pf-1..4 (R4) · `ouv5-rm1-recovery-replay-matrix.yaml` (5/5 rows)
· `rtm-lrv2-5-operational-recovery.yaml` (5/5 entries, populated DURING
execution) · `reports/ouv5-d1..d7` · `ouv5-closure-checklist.yaml`
(ADDENDUM-01 checklist executed: COMPLETE).

### Posture (after OUV-5 run-01)

- AC-LRV2-71..80 and AC-LRV2-81..88 (R4-scoped) OBSERVED of record
  (CANDIDATE); TD-LRV2-25..35 supported of record (CANDIDATE). No AC/TD
  criterion self-ACCEPTED.
- **AUTHORITY-ECOS-F-16-LRV2-OUV-5-DISPOSITION-01 issued: PASS — OUV-5
  COMPLETE · ACCEPTED**; AC-LRV2-71..80 ALL SATISFIED, TD-LRV2-25..30
  satisfied, Recovery Replayability / Recovery Governance / Recovery Lineage
  recorded as Realised.
- Recovery Doctrine validated operationally: Recovery ≠ Repair; recovery
  extends history; failure becomes evidence; recovery remains governed
  (RDV-1..4 in the closure checklist).
- Next: OUV-6 (Governed Runtime Behaviour) in ratified order, then
  implementation ledger → D3..D6 → D9 → D7 → D8 → state-record chain.

## OUV-6 run-01 — Governed Runtime Behaviour (Governance Through Time)

Executed 2026-12-10 under AUTHORITY-ECOS-F-16-LRV2-OUV-6-01 + ADDENDUM-01/02,
as the composite six-stage operational journey: persistent state → knowledge
evolution → knowledge exchange → provider variance → recovery event → further
evolution, over the long-lived operational estate. Evidence root:
`LRV2/OUV-6/run-01/` (stage-1..6 records; execution-gate.yaml with RB-1
four-capability table and RB-2 separation statement verified 2026-12-10).
Invocation: `go run ./cmd/lattice persist/enumerate/propose/determine/
foundation/query/verify`, `go run ./cmd/lrv` (descriptor EX-S11-LIVE-1,
digest `a0a47640…77d328`), `go run ./cmd/lattice-exchange` against the
postgres estate of record (`postgres://127.0.0.1:5432/lrv2_ouv1_estate`,
register rev 18) and run-scoped receiver estates. Declared instants of
record; no wall-clock in any document.

Stage results — **stages 1..6 all COMPLETE, stop conditions OUV6-S1..S8 NOT
TRIGGERED**:

- Stage 1 persistence baseline: pre-existing accepted estate captured
  (register rev 18, 17 assertion records) — the runtime's "before" state.
- Stage 2 knowledge evolution: `asrt-positive-004` admitted at persist
  (GOV-1); FF-EVOLUTION-STATE + FF-EVOLUTION-EVIDENCE; propose →
  FF-EVOLUTION-CANDIDATE; determine accepted → FB-GOVERNANCE-RECORDS;
  duplicate persist refused (ET-1, GOV-2); foundation → FD trigger (GOV-5).
- Stage 3 knowledge exchange: four governed transfers under agreement
  `lrv2-ouv6-agreement-s1-to-s2` — steward-lrv2-estate → steward-ouv6-receiver,
  refusal path to steward-refusal-receiver; lineage_continuation == origin
  sha256 on every import (GOV-7 events).
- Stage 4 provider variance: four legs pv-a01/pv-b01/pv-a02/pv-b02 with
  leg-identity.yaml each — pv-a01 accepted-with-disclosed-defects (fidelity
  Elided=2 Substituted=4, journal digest `bf695f69…e1a87b`), pv-b01 accepted
  (journal digest `8192c9b5…580bb`), pv-a02 fail-closed transport failure
  (negative endpoint; stderr sha `ccee3e79…666699`, no journal), pv-b02
  accepted recovery attempt (journal digest `c3000cda…362a81`); PV-2 x3,
  PV-4 x1, PV-G5 substitution arc — TD-LRV2-42 = 100% classified.
- Stage 5 recovery: REC-1..REC-5 over the pv-a02 → pv-b02 arc — declared
  transport failure → detection → GOV-6 recovery decision under recorded
  authority → provider substitution visible → replay; REC-3 four-state
  lineage, REC-4 four machine-verified replay datapoints; 0 lineage losses,
  0 history rewrites, 0 unexplained outcomes.
- Stage 6 further evolution: `asrt-positive-005` admitted (sha
  `4f7c30ac…e6ab`); wrong-scheme verify/trace refusals retained verbatim as
  honest authority-boundary evidence (correct-scheme captures of record).

Governance posture of record: **OUV6-G1 governance ledger — 18 events
G-E01..G-E18, each exactly once** (GOV-1 x6, GOV-2 x6, GOV-5 x1, GOV-6 x1,
GOV-7 x4) with an excluded-from-ledger section accounting the four
non-governance refusals/failures with reasons. OUV6-R1 runtime behaviour
matrix — 17 transitions T-01..T-17, every row with cause, governance event,
steward, result and replay path; **0 lineage-free transitions, 0 orphan
stewardship transitions, 0 governance bypasses**. The long-lived estate
mutated by exactly two governed admissions (asrt-positive-004 stage 2,
asrt-positive-005 stage 6); all other records byte-identical across stages
1, 2 and 6. Replay: all three journals 11/11 Reproduced; resolve-twice
determinism PASS on every verify surface; governance boundary text
byte-identical across valid journals (drift verdict **none**, OUV6-D8).
Stewardship: three stewards of record remain reconstructable after
evolution, exchange and recovery; authorship distinct from stewardship.

Threshold arithmetic of record (CANDIDATE): TD-LRV2-36/37/38 = 100%,
TD-LRV2-39/40/41 = 0, TD-LRV2-42 = 100%, TD-LRV2-43/44 = 0. No automatic
failure condition (ADDENDUM-02 §12) triggered.

OUV6-SCORECARD (ADDENDUM-02 §13): **100/100 — STRONG PASS band (95-100)**,
disposition recommendation candidate PASS (recommendation only; disposition
belongs to the Authority). Disclosed considerations listed in the scorecard
(pv-a01 disclosed defects, EV-5 lookup artifact, pv-a02 leg-identity
documented timestamp completion, wrong-scheme refusals, Provider C /
fourth-provider legs not executed in this run, Model-1 exchange boundary).

Deliverables of record: `execution-gate.yaml` (RB-1 + RB-2) · stage-1..6
records · `reports/` eleven CANDIDATE files — ouv6-g1-governance-ledger,
ouv6-r1-runtime-behaviour-matrix, ouv6-d1..d8, ouv6-scorecard ·
`rtm-lrv2-6-governed-runtime-behaviour.yaml` materialised · Realisation
Boundary Note filed verbatim in chorais
(`AUTHORITY-ECOS-F-16-LRV2-OUV-6-01-ADDENDUM-02-REALISATION-BOUNDARY.md`).

### Posture (after OUV-6 run-01)

- AC-LRV2-81..95 and TD-LRV2-36..44 OBSERVED of record (CANDIDATE). No
  AC/TD criterion self-ACCEPTED.
- OUV-6 run-01 EXECUTED CANDIDATE, awaiting Authority disposition
  (expected form — AUTHORITY-ECOS-F-16-LRV2-OUV-6-DISPOSITION-01). The
  ratified OUV-1..6 operational sequence is now executed end to end:
  persistence → evolution → exchange → provider variance → recovery →
  governance through time.
- Determination candidate (OUV6-D6): YES — can understanding remain
  governed over time — with scope disclosures carried in the report set.
- Next: Authority disposition, then implementation ledger → D3..D6 → D9 →
  D7 → D8 → state-record chain (tranche closure posture).
