# LRV2-MPV-RL1 run-01 — Results Note

Programme: ECOS-F:16 Operationalisation, Applications & Successor Validation
Commission: AUTHORITY-ECOS-F-16-MPV-RL-1 (Multi-Perspective Conditioning Realisation)
Run root: `tests/results/ECOS/ECOS-F/Tranche-16-Operationalisation-Validation/LRV2-MPV-RL1/run-01/` (write-once)
Date of record: 2026-12-10

## 1. Binary & Toolchain State

| Item | Value |
|---|---|
| Go toolchain | go1.26.2 darwin/arm64 |
| `bin/lattice` | built 2026-12-10 15:18 local (`go build -o bin/lattice ./cmd/lattice`) |
| `bin/lrv` | built 2026-12-10 15:18 local (`go build -o bin/lrv ./cmd/lrv`) |
| Full suite | `go test ./...` exit=0 (48 packages), including the postgres query-conformance package this run |

Increment-of-record source digests (sha256):

| File | sha256 |
|---|---|
| `internal/generation/multiperspective_test.go` | `b32e2ff63237fa2b30b8000d723aa9b751e0e62378708fab41e812e88b253ee8` |
| `internal/generation/provider.go` | `680fbf2e1875c96ea0ac955c45a650e945439a595f6956f680dd8ea552b9a5f3` |
| `internal/generation/echo.go` | `875de6e3bfb7a34b9ed86c310bd7c36e55d689f64e6a4dd5e3ad95178a49cedf` |
| `cmd/lattice/understand.go` | `9a3886d239e586718cb6ce48b097a6c6e896244ce4f86327dc8a0cf28aab3f92` |

## 2. Runtime-Level Test Suite of Record

`go test ./internal/generation/ -run 'TestMPV' -count=1 -v` → **9/9 PASS** (re-executed this session; full `./...` also exit=0 this session):

- TestMPV_SinglePostureByteIdentity
- TestMPV_CompositionDivergesDigests
- TestMPV_OrderingDivergesDigests
- TestMPV_StrategyDivergesDigests
- TestMPV_AttributionDeterministicAndDisclosed
- TestMPV_ContestedAttributionPerStrategy
- TestMPV_RefusalPostures
- TestMPV_SetDigestCarriageKey
- TestMPV_CarriedThroughProposalAndCandidateEstates

## 3. Execution Posture of Record

- **Provider**: deterministic generation-echo v1 (Local Deterministic Echo; WS-D-UR-01 constraint C5 — the Real-LLM hold does not fork the structure). **Salt-free**: no execution salt is consumed on the deterministic path; the echo posture is a deterministic function of declared inputs alone.
- **Fixed execution timestamp**: all `lrv` craft and differential journal runs declare `-executed-at 2026-12-10T00:00:00Z` (visible in every journal's J-1 `Execution Timestamp`).
- **Write-once root**: files added; no existing artifact modified after capture. Commands of record are byte-identical to executed commands (`command.txt` → executed via `sh -c "$(cat command.txt)"`).
- **Uncommitted work disclosure**: implementation A–F plus the `cmd/lattice/understand.go` `-perspective-explanations` increment (G-11 increment of record, Complete+Verified) remain uncommitted per G-12 (no commit/merge/tag forms part of evidence). Build-on-top posture; nothing reverted.

## 4. Increment of Record — `cmd/lattice/understand.go` `-perspective-explanations`

The understand operational surface previously rendered no perspective explanations; contested attribution wording (MPV-3) was therefore unreachable on any rendered surface (journals carry digests only). This session added `-perspective-explanations` (MPV-RL-1C):

- Mirrors `-perspective-weights`: refused without `-perspective-set` (exit=2), member-count mismatch refused (exit=1), empty entry refused via the RAW comma split (`splitCommaList` silently drops empties, so the emptiness check runs on the raw split; exit=1).
- Single-member set: degrade clears the flag (single-perspective posture preserved).
- Absence of the flag: byte-identical output posture preserved (verified by diff against the pre-increment capture and by `TestMPV_SinglePostureByteIdentity`).
- `gofmt`/`go vet` clean on the increment; not reformatted generated files untouched.

The three new refusal postures are captured at `o1-operational/refusals/` (explanations-without-set exit=2; explanations-count-mismatch exit=1; explanations-empty-entry exit=1), alongside the ten pre-existing classes at `d4-differential/refusals/`.

## 5. Evidence Inventory (this run)

| Family | Arms | Location |
|---|---|---|
| d4-differential composition (degrade + set-visibility) | 4 | `d4-differential/composition/` |
| d4-differential ordering (ordered-shr, ordered-rhs, visibility-rhs) | 3 | `d4-differential/ordering/` |
| d4-differential conflict (priority, weighted-211, ordered, visibility, hybrid-211, hybrid-111) | 6 | `d4-differential/conflict/` |
| d4-differential refusal postures | 10 | `d4-differential/refusals/` |
| o1-operational estate craft (8 MPV descriptors of record) | 8 | `o1-operational/estate-*/` |
| o1-operational understand set arms (13) | 13 | `o1-operational/understand-*.txt` |
| o1-operational attribution arms (13, with declared `-perspective-explanations`) | 13 | `o1-operational/attribution/` |
| o1-operational refusal postures (3, new) | 3 | `o1-operational/refusals/` |
| Evidence ledger (all of the above, digested) | — | `mpv-rl-d4-evidence-ledger.json` |

Ledger invariants verified: **0 replay divergences** across all 13 d4 journal arms (J-14 replay transcripts, all `Replayed: Reproduced`); the conflict-family `visibility` journal is **byte-identical** to the composition-family `set-visibility` journal (same `journal_sha256` `7672c79b…` and same `result_digest` `24b4881a…`) — a determinism cross-check across separately executed command families.

## 6. Attribution Finding of Record (MPV-3)

Empirical determination made this session, recorded honestly (no descriptor edits, no matching-semantics edits):

- With **no** `-perspective-explanations` declared, attribution proceeds by member-name substring only: own-stem items read `attributed to declared perspective <name>`; unmatched items (the neutral posture record) read `unattributed (absence disclosed)`. The R2/R5/I3 "clean corpus" design (EX-MPV-R2-CLIMATE header: explanation tokens anchored to own records) **holds on this path**.
- With **full declared explanations**, every corpus — including the "clean" corpora — shows **contested-everywhere** attribution under the visibility strategy (e.g. R2: all 8 items `contested between declared perspectives scientific, economic, policy`). Root cause, established from `internal/generation/echo.go` `perspectiveAttribution`: a member matches on any ≥4-rune whitespace token of its explanation that is a substring of the item basis; the item basis quote on this surface is the default selection explanation — *"included by the default selection posture — no Perspective rule decided this item"* — which contains the word **"perspective"**, and every declared prose explanation contains "perspective". Generic prose vocabulary therefore universalises matching. The R2 scientific explanation's "transition" token (vs the economic record id `CARBON-PRICE-TRANSITION-01`) is a secondary instance of the same permissiveness.
- Ordering, priority, weighted and hybrid-211 strategies resolve the universal contest deterministically with declared precedence fully disclosed (e.g. R1 ordered-rhs: `attributed to declared perspective religious with later-ordered matches historical, scientific`); hybrid-111 (equal declared weights) falls back to visibility wording, as designed.

Classification: this is a finding about **prose-token attribution permissiveness on the deterministic path**, not a failure of the conflict-strategy surface. Attribution remains a deterministic, replayable, disclosed function of the declared set, strategy and basis (AC-MPV-RL-2/3/7 posture holds). The contested-everywhere wording materially strengthens the contested-attribution evidence corpus (AC-MPV-RL-4/5) while the "clean corpus" expectation of the R2/R5/I3 descriptor headers is shown to be path-dependent. This boundary is carried to MPV-RL-D3 for analysis and to the Authority for disposition; no claims beyond the evidence are made.

## 7. Live LLM Stage (executed)

The live corpus (8 runs, R1–R5 and I1–I3) was executed this session against ollama `http://192.168.68.86:11434`, model `gemma4:12b`, salt `EXECUTION-SALT-MPV-RL1-2026-12-10`, declared `-conflict-strategy visibility` (default-of-record posture, explicitly declared on every run). Canary check passed: `MPV-1` verified present in every arm's `prompt.txt` (8/8) before and after batching — the provider_llm early-return silent-failure trap was not hit.

| Arm | Estate | Perspective Set | Provider | Replay Entries | Diverged |
|---|---|---|---|---|---|
| `live-llm/r1-visibility` | EX-MPV-R1-DISEASE | scientific, historical, religious | ollama | 11 | 0 |
| `live-llm/r2-visibility` | EX-MPV-R2-CLIMATE | scientific, economic, policy | ollama | 11 | 0 |
| `live-llm/r3-visibility` | EX-MPV-R3-NUCLEAR | engineering, governance, environmental | ollama | 11 | 0 |
| `live-llm/r4-visibility` | EX-MPV-R4-HOSPITAL | clinical, financial, patient | ollama | 11 | 0 |
| `live-llm/r5-visibility` | EX-MPV-R5-CITY | historical, economic, cultural | ollama | 11 | 0 |
| `live-llm/i1-visibility` | EX-MPV-I1-RECOVERY | operational, governance, preservation | ollama | 11 | 0 |
| `live-llm/i2-visibility` | EX-MPV-I2-EVOLUTION | evolution, preservation, governance | ollama | 11 | 0 |
| `live-llm/i3-visibility` | EX-MPV-I3-EXCHANGE | stewardship, governance, operational | ollama | 11 | 0 |

Every live journal carries the full MPV carriage of record: J-section `Declared Perspective Set Member` entries (MPV-1, one per member with its declared explanation verbatim), the MPV-2 conflict-strategy posture, `Provider: ollama`, and complete result/event/proposal/candidate/engram/governance digests with J-14 replay transcripts (11/11 `Reproduced`, 0 diverged). LLM capture directories (`*-llm-captures/`: prompt.txt, request.json, response.json, completion.json, document.json, thinking.txt) are sha256-recorded per arm in the evidence ledger (`live_llm` family).

Each live arm ran over the same fixed evidence estate and question as its deterministic counterpart; the live result digests are distinct per arm and distinct from the deterministic echo digests — the LLM provider produced a genuinely formed understanding under the declared perspective set, not an echo.

No macOS Local-Network prompt blockage occurred in this run; no failure evidence was generated.

## 8. Claims Boundary

- Evidence of record covers: perspective-set carriage (MPV-RL-1A/1B), conflict-strategy surface (priority, weighted, ordered, visibility, hybrid), attribution disclosure (MPV-RL-1C), replay (J-14), operational-surface carriage (`lattice understand`), live LLM formation (8/8 estates).
- **Not claimed**: governance acceptance of MPV-RL-1 (the determination is the Authority's act); LRV2 assessment acceptance (ASSESSMENT-01 remains HELD per MPV-01 disposition §9); conflict-strategy weighting beyond the declared surfaces; perspective-explanation token-matching semantics beyond what is recorded in §6.
