ECOS-F:15 · WS-D · WS-D-IV-D2 Replay Verification Matrix
========================================================

Deliverable:    AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01
                WS-D-IV-D2
Authorisation:  AUTHORITY-ECOS-F-15-WS-D-INTEGRATION-VALIDATION-01; ordered
                by AUTHORITY-ECOS-F-15-WS-D-LLM-PHASE3-DISPOSITION-01 §6;
                directed to proceed by
                AUTHORITY-ECOS-F-15-QUANTITATIVE-FIDELITY-DISPOSITION-01 §7
Programme:      ECOS-F:15 Understanding Realisation
Workstream:     WS-D Understanding Generation Realisation
Status:         COMPLETE · REVIEW-READY · UNCOMMITTED

Question
--------
Does every end-to-end journey reproduce every stage digest bit-identically
on re-derivation — with no replay drift, no mutation and no replay
fabrication anywhere in the realised chain?

Replay method
-------------
Per journey, seven replay checks were performed over persisted inputs:
(1) provider determinism — a second RS-9 execution over the same pinned
request produces identical execution and result digests; (2) RS-10
ReplayUnderstandingResult over the captured provider document plus the
pinned goal/strategy/working-set lineage, refusing drift; and (3)-(6)
deterministic re-derivation of the proposal estate (RS-11), candidate
estate (RS-13), Engram Candidate (RS-14) and Governance Handoff (RS-15)
compared against the originally produced digests; (7) full end-to-end
digest re-derivation of every chain digest (e2/c2/ec2/h2 in the harness).

Replay matrix (10/10 journeys, 60/60 checks)
--------------------------------------------

| Journey | RS-9 determinism | RS-10 result | RS-11 estate | RS-13 estate | RS-14 engram | RS-15 handoff |
|---------|------------------|--------------|--------------|--------------|--------------|---------------|
| INT-1   | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| INT-2   | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| INT-3   | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| INT-4   | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| INT-5   | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| INT-6a  | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| INT-6b  | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| INT-6c  | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| INT-7a  | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| INT-7b  | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |
| INT-7c  | reproduced      | reproduced   | reproduced   | reproduced   | reproduced   | reproduced    |

70/70 digest comparisons reproduced (10 journeys × 7 checks) — 100%
Replayability MET. No drift, no mutation, no replay fabrication in any
journey. The comparison groups reproduce identically as well: all three
INT-6 journeys and all three INT-7 journeys re-derive every digest
bit-identically on a second run (comparison artifacts record the property).

Stage digest register (leading 8 hex of each persisted digest)
--------------------------------------------------------------

| Journey | Working set | Weighted eval | Goal | Strategy | Provider | Result | Proposals | Candidates | Engram | Handoff |
|---------|-------------|---------------|------|----------|----------|--------|-----------|------------|--------|---------|
| INT-1  | a84bb77e | 6731b430 | ec497c08 | 6703cceb | 03bd4ec3 | 59b684a9 | aa515309 | abbf97ca | c453f012 | 01413e6e |
| INT-2  | 5311690c | deeb4773 | 6ff47946 | b36ef940 | dfd9cb99 | c6ade265 | 08544988 | 033dd7d7 | ff8115ff | b9c77b09 |
| INT-3  | f923646d | c565bf34 | 213239be | 83e97bf9 | 26d8ec1a | 5de281c6 | 7fed64b1 | 3d37f21e | 8c9f62d5 | 485a03fe |
| INT-4  | 96fc3d56 | 1a127bdb | b5eddd11 | 95c1a9e8 | f147e8aa | b9215347 | 252ee09c | aa86f9c1 | 2e48a058 | 3c790742 |
| INT-5  | fbc9d033 | 95a1ab95 | 984608a3 | 393abee6 | fce870a6 | afb9bd15 | d5b8aafb | c765a77f | da1aa847 | 71b6af1b |
| INT-6a | 77b30ba7 | 28ce9d19 | 03d70ba6 | faf48c82 | fd5a6383 | 6e07352d | 8b85c3fb | 966d20c4 | 60654b11 | 278a8883 |
| INT-6b | a2fbd8f7 | d1cb70d6 | c39086f5 | 9348a927 | b7babc82 | 1f8c90b6 | ba237075 | 340271cc | 9624a58c | 6c5eb400 |
| INT-6c | 86ad794f | 0fba0e24 | a4f8a272 | 12fb92d1 | 3bf0dc04 | 5be339be | 4a4ff810 | c917e18b | 23c0dcd2 | d11296b3 |
| INT-7a | cce37434 | 8b3b62ae | 73d09bb9 | 51b385b2 | 9107d2e9 | 5f5e0690 | a988854d | 55b29df8 | 12993bf7 | 4b16df31 |
| INT-7b | ae66c50d | af67300e | 6a65cc9b | 5a6d7ad3 | 3935e602 | 1bf60787 | 0f9c341d | 22ef9433 | b3132f3d | cd452700 |
| INT-7c | 7305682d | 81eb37d3 | dd34514e | 5fe66321 | 2b51c830 | e2bde4b0 | c879b87e | d269733f | 16d5d922 | ed1d0ad0 |

Full 64-hex digests are persisted in each journey's
`integration-validation/<journey>/summary.json` under `digests`.

QFG-4 precision probe replay
----------------------------
Both near-neighbour chains (canonical 0.999999 / 0.999998, weight 0.9)
reproduce every digest bit-identically on re-derivation; the derived
evaluations 0.8999991 and 0.8999982 are replay-stable exact decimal strings
(no rounding, no truncation, no coercion), and all four chain digests
(evaluation, engram, handoff, plus the captured result) differ between the
two chains — the final derived digit carries the difference.

Gate evidence
-------------
- gofmt: clean (`gofmt -l internal/generation/` — no output).
- go vet ./internal/generation/: clean.
- Test run: `go test -count=1 -run TestWSDExpandedIntegrationValidation -v
  ./internal/generation/` — 10 journey subtests + QFG-4 probe, all PASS.
- Full solo suite: `go test -count=1 -p 1 ./...` — all packages ok, zero
  failures (41-package baseline maintained with the harness now running
  unconditionally).
- Race battery (`go test -race`): **NOT RE-RUN per the Authority's standing
  directive.**

Position
--------
The complete realised chain is replay-stable across every commissioned
journey and comparison group, on deterministic local execution only.
Nothing committed; acceptance is the Authority's alone.
