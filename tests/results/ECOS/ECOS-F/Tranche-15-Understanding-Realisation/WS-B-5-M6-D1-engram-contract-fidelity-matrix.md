WS-B-5 · M-B5-6 · D1 — Engram Contract Fidelity Matrix
======================================================

Milestone: M-B5-6 Contract Fidelity Review (ADDENDUM-05)
Workstream: WS-B-5 Engram Contract Completion
Review scope: M-B5-1..M-B5-4 accepted estates vs DG-03 · DG-04 · DG-08 · DG-10 · D13 · MUT-8
Status: REVIEW COMPLETE — NO UNDOCUMENTED DIVERGENCE

This matrix maps every FA-ENGRAM contract surface realised in the
implementation estate to its governing doctrine, its mandatory fidelity
review (CFR-1..5) and its executable pin. All gates run fresh on
2026-12-04 (see receipt): gofmt pre-existing flags only · vet clean ·
`go test ./...` ALL GREEN · `-race` ok · `registergen -verify` PASS
empty-diff · invariants 321 / DOCTRINE-BOUND 271 stable.

Contract surface (internal/operator/craft.go, engramObject, L384-412)
---------------------------------------------------------------------

  Contract field            Doctrine            CFR      Executable pin (PASS)
  ------------------------  ------------------  -------  ------------------------------
  Understanding Event       DG-03 · DP-UE-E/F   CFR-5    TestMB54GoldenFullChain;
  (RecordReference,                                    TestMB46 tombstone carriage;
  ExactlyOne, typed)                                   TestMB54DarkMissingEventLineage
  Perspective Contributors  DG-08 · DP-ID       CFR-5    TestMB55CraftRefusesDefault-
  (refuse-and-require)                          Provenance (CA-25-2 typed ET-1);
                                                       TestMB54DarkMissingPerspective
  Source Knowledge          DG-08 · DP-ID       CFR-5    TestMB55CraftRefusesDefault-
  (refuse-and-require)                          Provenance (CA-25-3 typed ET-1)
  Lens Chain (consumptive   DG-03 · DG-07 ·     CFR-1    TestMB51LensLineageConsumed;
  event-authoritative copy) D13                          TestMB51DarkDanglingEvent-
                                                         EmptyChain (FF-4 posture)
  Evidence References /     DG-03 · INV-1       CFR-2    TestMB51EvidenceCarriage
  Supporting Artefacts /                                 (reference-oriented, no
  Input Provenance /                                     embedding)
  Source Lineage
  Derived Assertions        DG-04 · DP-DA       CFR-3    TestMB52CandidateEncapsulation;
  (Proposal ≠ Candidate ≠   (no new class)               TestMB52DarkMissingEventLineage;
  Assertion; containment)                                behaviour: TestMB52Promotion-
                                                         WithoutCandidateRefused;
                                                         TestMB52CandidateNeverSelf-
                                                         Promotes; TestMB52NoIdentity-
                                                         ClassExpansion
  Understanding Confidence  D13 · DP-UE-D ·     CFR-4    TestMB53ConsumptiveCopy;
  (Event copy authoritative ACM-1..6                     TestMB53AbsentAndZero
  ; Engram copy consumptive)                            (0.0 ≠ Absent); TestMB53Replay-
                                                         Fidelity; TestMB53Lineage-
                                                         Reconstructable
  Engram Confidence         D13 (three-way      CFR-4    TestMB53ConsumptiveCopy
  (consumptive)             separation F2)
  Provenance / Attribution  DG-08 · DP-ID-C/E   CFR-5    TestMB25EngramCandidate-
  (Provider Identity;                                    Provenance; TestMB25Provenance-
  Determinism Profile;                                   FabricationRefusals;
  four roles)                                            TestMB54Failure* suites
  Engram Acceptance State   DG-04 · governance  CFR-3    behaviour: TestMB52Candidate-
  / Approval State /                                     NeverSelfPromotes
  Authority
  Preservation Mode /       MUT-8               CFR-5    TestMB54FailureMutated-
  Reconstructability /                                   Provenance (immutability
  Validity                                               posture)
  Lineage / Metadata        DG-10 · PI-E1..E6   CFR-5    TestMB54GoldenFullChain

CFR verdicts
------------
  CFR-1 Lens        Represented · replayable · traceable · auditable. Event
                    copy authoritative, Engram copy consumptive (M-B5-1-F1
                    accepted). PASS.
  CFR-2 Evidence    Persisted · auditable · reconstructable; INV-1 no-
                    embedding preserved; evidence references remain
                    reference-oriented mappings (IR-3 validation at craft).
                    PASS.
  CFR-3 Derived     Proposal ≠ Candidate ≠ Assertion preserved; candidates
                    addressable-by-containment; promotion linkage present,
                    promotion executor out of scope (WS-E, FD-7). PASS.
  CFR-4 Confidence  Three-way separation preserved (Understanding ≠ Engram ≠
                    Producer Recommendation, M-B5-3-F2 foundational);
                    0.0 ≠ Absent; Present/Absent/0.0 survive replay without
                    coercion. PASS.
  CFR-5 Provenance  Complete (event · perspective · lens · provider ·
                    governance · replay), immutable, chainable; full
                    mandatory chain reconstructable from persisted records
                    alone. PASS.

Primary review questions
------------------------
  CF-1  The contract faithfully represents Understanding output. YES.
  CF-2  An Engram explains Why / How / Evidence / Confidence / Governance
        without external reconstruction. YES (M-B5-4-F1, re-verified).
  CF-3  Every persisted field whose meaning implies lineage is traceable.
        YES — no lineage-implying field without a reconstruction path.
  CF-4  Proposal ≠ Candidate ≠ Assertion faithfully implemented. YES.
  CF-5  Replay preserves all contract meaning. YES (see D3).

Divergence findings
-------------------
NONE of class IMPLEMENTATION DEFECT · CONTRACT DEFECT · GENERATION DEFECT ·
SEMANTIC DRIFT · DOCUMENTATION DRIFT. One DISCLOSED ACCEPTABLE DIFFERENCE
carried into D4: the FF-4 dangling-event posture (present-but-empty lens
chain disclosure), reviewed explicitly with a recommendation — no behaviour
altered by this review.

UNCOMMITTED — rides the next WS-B-5 preservation grant.
