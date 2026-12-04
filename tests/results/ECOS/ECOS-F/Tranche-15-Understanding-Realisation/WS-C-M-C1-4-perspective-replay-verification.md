ECOS-F:15 · WS-C · M-C1-4 Deliverable D1 — Perspective Replay Verification Report
Perspective Replay & Audit — Replay Verification (WS-C-M4-D1)
=====================================================

Milestone: M-C1-4 Perspective Replay & Audit
Workstream: WS-C Perspective Execution Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01
Addenda:       ADDENDUM-01 (milestone acceptance gates) · ADDENDUM-02
               (verification test matrix) · ADDENDUM-03 (M-C1-2 commission)
               · ADDENDUM-04 (M-C1-3 commission) · ADDENDUM-06 (M-C1-4
               commission)
Scope posture: ADDENDUM-06 §2 — validation of the realised WS-C stages under
               replay and audit conditions; NO new selection behaviour, NO
               new confidence behaviour, NO new runtime stages
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Milestone posture
-----------------
M-C1-1 proved that a Perspective executes. M-C1-2 proved that a Perspective
influences selection. M-C1-3 proved that a Perspective influences
evaluation. M-C1-4 proves that Perspective behaviour can be trusted: the
realised WS-C execution path (RS-3 Perspective Runtime → RS-4 Initial
Working Set Formation → Perspective-Weighted Evaluation) is replayed and
audited under the ADDENDUM-06 conditions, and a reviewer can answer "why did
this Perspective produce this outcome?" from persisted records alone —
without hidden state, external reconstruction or implementation intuition
(ADDENDUM-06 §14).

Implementation estate (all UNCOMMITTED, riding the next preservation grant):

  internal/perspective/replayaudit_test.go
      The full RAT-C1-4 matrix — all 19 mandated tests (Golden G1–G5, Dark
      D1–D4, Failure F1–F5, Integration I1–I5), all PASS. ZERO production
      code changes: the milestone is verification-only over the realised
      M-C1-1..M-C1-3 estates (invoke.go, workingset.go, confidence.go,
      runtime.go are untouched). Register stays revision 18; registergen
      -verify and behaviourgen -verify both PASS with empty diff.

Doctrine consumed as fixed (no closed DG determination reopened):

  DG-01  D13 (confidence participates / influences / proposes / never decides)
  DG-06  DP-P6 (action-scoped confidence), DP-P8 (intent), DP-P9 (explicit
         None first-class), PC-1..PC-3
  DG-08  DP-ID-A declared identity, DP-ID-C provider provenance never
         authority, DP-ID-E mandatory requester/executor attribution
  DG-09  visibility consumed, never determined
  DG-10  RS-3 → RS-4 → evaluation, owner WS-C-1; the working set and the
         weighted evaluation remain runtime conditions, never records
         (MC12-F3, MC13-F4 carried)
  ADR-0121  D-2 perspective data model, D-9 governance-released lifecycle
  ADR-0123  D-6 explicit-None posture
  INV-8-20  locator-bearing references never resolve and never enter the
            runtime
  Register revision 18 standing rule — replay fabricates nothing; the
  replay battery is a condition, never a record.

D1 — Replay verification findings
---------------------------------

RS-3 Perspective Runtime replay (G1, D4, D5-posture):
  Re-loading the persisted FA-PERSPECTIVE record and re-invoking with
  identical attribution reproduces the execution digest byte-for-byte, the
  ReplayPin struct exactly, the declared ordered lens chain deep-equal
  (positions preserved per the declared composition order), the
  WeightingPresent disclosure, and the ConfigurationDigest pin. Over a
  captured storage root (D4), a genuinely fresh provider open re-derives the
  FULL chain — execution, working set, evaluation — from the persisted
  record alone, with all three stage digests identical and all three replay
  pins structurally equal. Replay is derived, never stored (MC11-F4).

RS-4 Initial Working Set replay (G2):
  Re-deriving the working set from the replayed execution over the same
  declared corpus reproduces the working-set digest, the admitted items, the
  selection explanation matrix and the WorkingSetReplayPin exactly. The
  selection is a function of (persisted perspective, invocation attribution,
  declared corpus) — all three are replay-required inputs carried in
  persistable state.

Perspective-Weighted Evaluation replay (G3, D3):
  Re-evaluating the replayed working set reproduces the evaluation digest,
  the weighted items, the confidence explanation matrix and the
  EvaluationReplayPin exactly. A zero-influence profile (all weights 1) is
  disclosed as applied yet produces zero behavioural drift — the ordering
  equals the profile-less evaluation (the RAT-C1-3-D2 posture, replayed) —
  and the replay reproduces it exactly.

Posture replay (D1, D2):
  The explicit-None posture replays faithfully: both stage digests
  reproduce, the posture stays disclosed (ExplicitNone on the working set
  and the evaluation), the canonical ordering is retained, every item is
  carried unweighted with the explicit-None explanation, and the selection
  matrix rows carry the DispositionExplicitNone posture. The empty working
  set replays faithfully too: zero items, empty matrices, non-empty digests,
  reproduced exactly — nothing is fabricated into the emptiness.

D3 — Selection Replay Matrix (carried in-receipt, WS-B-3 / M-C1-2 precedent)
----------------------------------------------------------------------------
Every verified replay path, in the ADDENDUM-06 §5 shape — each row answers
what happened, why, whether it is reconstructable, and whether it replays:

| Path | Perspective carriage | Working Set | Weighting | Replay |
|------|----------------------|-------------|-----------|--------|
| G1  runtime | selection + profile + lens chain | n/a (RS-3 only) | disclosed (WeightingPresent) | Execution digest + ReplayPin + LensChain + ConfigurationDigest reproduced |
| G2  working set | selection exclude (beta) | 3 of 4 admitted; matrix in declared order | n/a | WS digest + items + selection matrix + WorkingSetReplayPin reproduced |
| G3  confidence | profile (beta × 0.9) | 4 of 4 admitted | weighted, descending derived | Evaluation digest + items + matrix + EvaluationReplayPin reproduced |
| G4  explanation | exclude beta + profile alpha × 0.8 | 3 of 4 admitted | alpha weighted, others unweighted | Selection matrix + confidence matrix byte-equal across runs |
| D1  explicit None | none (nil execution) | explicit-None, 4 of 4 unmodified | unweighted, canonical order | Both stage digests + posture reproduced |
| D2  empty corpus | plain (no carriage) | 0 items, empty matrices | n/a | Both stage digests reproduced — nothing fabricated |
| D3  zero-influence | profile all-weights-1 | 4 of 4 admitted | applied, zero drift | Ordering equals profile-less run; digest + pin reproduced |
| D4  historical | selection + profile + lens chain | 4 of 4 admitted (prioritised first) | alpha weighted | Fresh provider over captured root: all three stage digests identical |
| I1  chain RS-3→RS-4 | exclude beta + profile | 3 of 4 admitted | n/a (I1 stops at RS-4) | Digests + selection matrix equal; lineage holds both runs |
| I2  chain +evaluation | profile beta × 0.9 | 4 of 4 admitted | weighted | Digests + matrix equal; ws/ev lineage holds both runs |
| I3  attribution | profile beta × 0.9 | 4 of 4 admitted | weighted | All three ReplayPins struct-equal; different requester → different digest |
| I4  event provenance | profile beta × 0.9 | via event lineage | weighted | Re-resolved from the event's Driving Perspective → digest equals the event-carried digest |
| I5  lens consumption | selection + profile + 2-step lens chain | 4 of 4 admitted (engram prioritised) | weighted | Chain replayed, positions preserved; evaluation equals the chain-free run |

D4 — Confidence Replay Matrix (carried in-receipt, WS-B-3 / M-C1-3 precedent)
-----------------------------------------------------------------------------
Each row: the declared canonical basis, the replayed weighting, and the
reconstruction status — from persisted state alone:

| Path | Declared canonical basis | Replayed weighting | Reconstruction |
|------|--------------------------|--------------------|----------------|
| G3 | alpha 0.86, beta 0.75, gamma 0.91, engram 0.98 | beta × 0.9 = 0.675; descending derived order | Evaluation digest + ExplanationMatrix + EvaluationReplayPin equal across runs |
| G4 | alpha 0.86 (× 0.8 = 0.688), gamma 0.91, engram 0.98; beta excluded — not evaluated | alpha weighted; gamma/engram unweighted (DP-P6 posture) | Matrix rows byte-equal across runs; exclusion row disclosed |
| D1 | alpha 0.86, beta 0.75, gamma 0.91, engram 0.98 | all unweighted; explicit-None posture disclosed | Digest + posture + canonical ordering reproduced |
| D2 | none (empty admitted set) | none | Empty matrix reproduced; digest non-empty |
| D3 | alpha 0.86, beta 0.75, gamma 0.91, engram 0.98 | all × 1 — applied, zero drift | Ordering equals profile-less run; digest + pin reproduced |
| D4 | alpha 0.86 (× 0.8), beta 0.75, gamma 0.91, engram 0.98 | alpha weighted | Evaluation digest identical over a fresh provider open |
| F3 | rewrite disclosed, never absorbed: mutated canonical 0.86 → 0.80 yields a different CanonicalInputsDigest and a different evaluation digest | n/a | Divergence disclosed — the rewrite is never absorbed by the replay |
| I2 | alpha 0.86, beta 0.75, gamma 0.91, engram 0.98 | beta × 0.9 = 0.675 | ws/ev lineage holds in both runs |
| I5 | alpha 0.86, beta 0.75, gamma 0.91, engram 0.98 | beta × 0.9 = 0.675 | Evaluation byte-equal to the chain-free run — the lens carriage leaks nothing |

Gates
-----
  gofmt -l .                        PASS (only the 2 baseline flags:
                                    internal/contract/gen/latticecontracts_gen.go,
                                    internal/harness/harness.go)
  go vet ./...                      PASS (clean)
  go test ./...                     PASS (run SOLO — the postgres
                                    corpus-conformance suite collides under
                                    concurrent suites; environmental posture,
                                    disclosed per precedent)
  go test -race ./...               PASS (full)
  registergen -verify               PASS (empty diff — register stays
                                    revision 18)
  behaviourgen -verify              PASS (empty diff, 0 orphans)
  TestDM9 (tests/)                  PASS (all six DM-9 protections verified)

Disclosures
-----------
  1. ADDENDUM-05 was not issued for WS-C (the sequence runs 04 → 06) — the
     Authority's act numbering; already disclosed in session-log §112 and
     INDEX refresh 274.
  2. LensStep.Position is the 0-based declared composition order index — an
     implementation posture disclosed here (the declared order is fully
     pinned; the index base carries no semantic standing).
  3. The test helper mc14AdmittedCanonical filters the declared canonical
     basis to the admitted working set (IWS-3: weighting lives within the
     admitted corpus only) — it mirrors the M-C1-3 mc13Evaluated posture and
     adds no production surface.
  4. All digests are SHA-256 over the canonical digest line format; this
     report records structural equivalence (digest equality across runs),
     not hex literals — the test estate pins the equality assertions
     themselves.

Status: D1 COMPLETE · REVIEW-READY. The M-C1-4 disposition remains the
Authority's act — not drafted or self-issued here.
