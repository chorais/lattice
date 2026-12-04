ECOS-F:15 · WS-B-5 · M-B5-4 Milestone Receipt
Engram Provenance Completion
=============================================

Milestone: M-B5-4 Engram Provenance Completion
Workstream: WS-B-5 Engram Contract Completion
Parent act: AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-01
Mandate:    AUTHORITY-ECOS-F-15-WS-B-5-COMMISSION-ADDENDUM-03
Scope:      WS-B-5-M4 (Event · Perspective · Lens · Provider · Promotion ·
            Signal · Confidence provenance across the Engram contract)
Status:     COMPLETE · REVIEW-READY

Milestone posture
-----------------
M-B5-4 is a verification milestone. The Engram contract already carries the
complete provenance estate — event lineage (WS-B-4 M-B4-6), lens chain and
evidence references (M-B5-1), derived assertion candidates and promotion
linkage (M-B5-2), understanding confidence (M-B5-3), attribution and
provider/determinism provenance (WS-B-2 M-B2-2/-4). The mandate's posture is
verify · trace · prove · do not duplicate: this milestone proves the full
mandatory chain reconstructs from persisted records alone — no external
reconstruction, no fabrication, no loss, no rewrite.

Register change
---------------
NONE. No contract, family, invariant or generated artefact changed.
`registergen -verify` reports PASS (empty diff); the corpus invariant count
remains 321 with DOCTRINE-BOUND 271 (pinned expectations unchanged and
re-run green). M4-D1 (Engram Provenance Contract) is satisfied by
verification of the existing contract surface, not by extension — no new
record class, no new attribution class, no new governance surface was
authorised or introduced.

Verification estate
-------------------
`internal/operator/engramlineage_test.go` (operator half):

  TestMB54GoldenFullChain              RAT-B5-4-1 · -2 · -3 · -4
  TestMB54DarkMissingPerspective       RAT-B5-4D-1
  TestMB54DarkMissingLensLineage       RAT-B5-4D-2
  TestMB54DarkMissingEventLineage      RAT-B5-4D-3
  TestMB54DarkMissingSignalProvenance  RAT-B5-4D-5
  TestMB54FailureFabricatedProvenance  RAT-B5-4F-1
  TestMB54FailureConflictingProvenance RAT-B5-4F-2 (groundwork)
  TestMB54FailureMutatedProvenance     RAT-B5-4F-3
  TestMB54FailureProviderAuthorityLeakage RAT-B5-4F-4
  TestMB54FailureGovernanceProvenanceLoss RAT-B5-4F-5

`internal/behaviour/engramlineage_test.go` (behaviour half):

  TestMB54DarkBrokenPromotionChain     RAT-B5-4D-4

WS-B-5-M4-D6 — Engram Provenance Matrix
---------------------------------------
Mandatory chain, hop by hop, every hop reconstructable from persisted
records alone:

  Understanding Event
    → engram binds the producing event by class + identity
      (FA-UNDERSTANDING-EVENT reference); the event resolves from session
      state. Evidence: TestMB54GoldenFullChain hop 1.
  Perspective
    → event Driving Perspective survives persistence (FA-PERSPECTIVE ref);
      engram Perspective Contributors declare the same driving Perspective;
      declared contributors replay exactly (no mutation).
      Evidence: TestMB54GoldenFullChain hop 2. Missing-perspective dark
      path: RAT-B5-4D-1 below.
  Lens Chain
    → consumptive copy DeepEqual the event's declared chain (stages,
      versions, ordering, composition modes, flow types); the event copy is
      unchanged through consumption. Evidence: TestMB54GoldenFullChain
      hop 3; missing lineage dark path RAT-B5-4D-2 below.
  Signals
    → EVENT-SIDE carriage (DP-UE-C=A): Signal Carriage lives on the
      producing event and replays verbatim; the FA-ENGRAM contract carries
      no signal field, so the hop reconstructs through the event reference
      rather than being duplicated engram-side. Evidence:
      TestMB54GoldenFullChain hop 4; disclosed absence dark path
      RAT-B5-4D-5 below.
  Derived Assertion Candidates
    → contained candidates carry source-event lineage ("Understanding
      Event" in Lineage), producer attribution and evidence references;
      Event → Candidate → Engram trace intact; containment addressing only
      (DP-DA-B), no new identity class.
      Evidence: TestMB54GoldenFullChain hop 5.
  Understanding Confidence
    → consumptive copy equals the event's authoritative value; the source
      value is reconstructable via ConfidenceOf on the resolved event.
      Evidence: TestMB54GoldenFullChain hop 6.
  Engram Candidate
    → candidates addressed by the containing engram's identity; full
      DP-ID-E attribution, provider and determinism provenance carried.
      Evidence: TestMB54GoldenFullChain hop 7 + provider lineage checks.
  Promotion Boundary
    → LINKAGE, NOT EXECUTION (M-B5-2-F3; promotion machinery is WS-E
      scope). Governance attribution (four DP-ID-E roles) and
      provider/determinism provenance remain reconstructable at the
      boundary (PI-E6); candidates remain candidates — no authority action
      is taken against a container. The promotion-surface refusal is
      re-pinned behaviour-side (RAT-B5-4D-4). Reconstruction of promotion
      REQUESTS/DECISIONS themselves is the M-B2-5 estate
      (TestMB25PromotionProvenance, FS-PROMOTION-LAWFUL detail carries
      actor · reason · Evidenced → Authorised) — verified, not duplicated.
      Evidence: TestMB54GoldenFullChain hop 8 +
      TestMB54DarkBrokenPromotionChain.
  Replay
    → repeated retrieval of the persisted record is DeepEqual-identical;
      fresh craft re-consumes identical values from the event, never from
      the prior engram. Replay uses recorded provenance, invents nothing,
      drops nothing, mutates nothing.
      Evidence: TestMB54GoldenFullChain hop 9;
      TestMB54FailureMutatedProvenance.

WS-B-5-M4-D7 — Engram Provenance Audit Report (embedded)
--------------------------------------------------------
Invariant audit (PI-E1..PI-E6), evidence per invariant:

  PI-E1 No Provenance Fabrication
    Fabricated Lens Chain / fabricated Understanding Confidence injected
    through the craft request are overwritten with the event-authoritative
    values at the session boundary and never reach persistence
    (TestMB54FailureFabricatedProvenance). Missing-perspective dark path
    invents no perspective record — the certified default fa-perspective-000
    is declared carriage, not a persisted FA-PERSPECTIVE record
    (TestMB54DarkMissingPerspective, Exists check). Missing-signal dark path
    fabricates nothing (TestMB54DarkMissingSignalProvenance).

  PI-E2 No Provenance Loss
    All nine hops verified present after Persist → Reload
    (TestMB54GoldenFullChain). Signal Carriage renders present-but-empty on
    the event record when absent ("Signal Carriage: []"), never omitted.
    Zero-or-more engram carriage renders present-but-empty (M-B5-1 estate,
    unchanged).

  PI-E3 No Provenance Rewrite
    Repeated retrievals DeepEqual (TestMB54GoldenFullChain hop 9). A second
    craft consuming the same event never rewrites the first record
    (TestMB54FailureMutatedProvenance). Event-side perspective contributors
    and lens chain are unchanged through consumption.

  PI-E4 No Promotion Without Provenance
    PROMOTE against the candidate container fails closed at the behaviour
    gate with no LADDER-PROMOTION proposal
    (TestMB54DarkBrokenPromotionChain); governed promotion provenance
    reconstruction is the M-B2-5 estate (FS-PROMOTION-LAWFUL actor · reason
    detail).

  PI-E5 Replay Uses Provenance, Not Reconstruction
    Every hop reconstructs from persisted records alone: event resolvable
    from session state, consumptive copies re-derived from the event on a
    fresh craft, no external state consulted (TestMB54GoldenFullChain,
    TestMB54FailureMutatedProvenance).

  PI-E6 Governance Provenance Preserved
    Attribution (Requested By · Executed By · Reviewed By · Approved By)
    and Provenance (Provider Identity · Determinism Profile) complete and
    unchanged across retrievals (TestMB54FailureGovernanceProvenanceLoss;
    TestMB54GoldenFullChain hop 8).

Dark and failure path audit:

  RAT-B5-4D-1 Missing Perspective
    PASS. Explicit-None event posture preserved (DrivingPerspective nil);
    the engram carries the disclosed certified default fa-perspective-000;
    no FA-PERSPECTIVE record fabricated. The default posture is the carried
    finding F-MB25-A (MINOR · DISCLOSED · TEST-PINNED); its disposition —
    disclosed default vs refuse-and-require — is M-B5-5's determination,
    explicitly NOT taken at this milestone.

  RAT-B5-4D-2 Missing Lens Lineage
    PASS. Dangling event reference yields a present-but-empty Lens Chain
    and disclosed-absence Understanding Confidence (FF-4 posture, M-B5-1-F2
    re-pin). No silent repair.

  RAT-B5-4D-3 Missing Event Lineage
    PASS. Anchorless engram craft refused, disclosing the Understanding
    Event reference requirement (DP-UE-F); nothing persisted.

  RAT-B5-4D-4 Broken Promotion Chain
    PASS. PROMOTE against the engram fails closed (BEHAVIOUR-GATE-ACTION);
    no promotion proposal emitted.

  RAT-B5-4D-5 Missing Signal Provenance
    PASS. Disclosed present-but-empty absence on the event record; nothing
    fabricated at any hop.

  RAT-B5-4F-1 Fabricated Provenance
    PASS. Operator-injected Lens Chain and Understanding Confidence
    neutralised at the session boundary; event-authoritative values
    persisted.

  RAT-B5-4F-2 Conflicting Provenance
    PASS (groundwork). Two events with divergent authoritative values each
    propagate only their own values to their own engram — single-source by
    construction. Cross-chain conflict SURFACING during replay is WS-D
    replay-interpretation scope (disclosed); no silent reconciliation
    exists to refuse.

  RAT-B5-4F-3 Mutated Provenance
    PASS. Historical record unchanged by later consumption (PI-E3); fresh
    craft re-consumes from the event (PI-E5).

  RAT-B5-4F-4 Provider Authority Leakage
    PASS. Provider identity appears EXACTLY ONCE in the persisted record —
    inside Provenance only; absent from Attribution and Authority
    (DP-ID-C absence-proof, M-B2-4-F1 posture). Behaviour-side complement:
    the promotion ladder contains no provider rule, and the engram is not
    an addressable promotion subject.

  RAT-B5-4F-5 Governance Provenance Loss
    PASS. Full governance attribution + provider/determinism provenance
    complete and DeepEqual-stable across retrievals.

Design postures (disclosed for Authority review)
------------------------------------------------
D1 · Signal provenance is event-side carriage.
  DP-UE-C=A places Signal Carriage on the Understanding Event; FA-ENGRAM
  carries no signal field. The Signals hop of the mandatory chain
  reconstructs through the engram's event reference — the event is
  authoritative — rather than through duplicated engram-side carriage.
  No engram-side signal surface was added (a new carriage would be a
  contract change outside this verification milestone's authorisation).

D2 · Promotion Boundary hop is linkage, not execution.
  Promotion machinery remains WS-E scope (M-B5-2-F3). The operator estate
  proves governance attribution and provenance are reconstructable at the
  boundary; the refusal posture is re-pinned behaviour-side. Promotion
  request/decision reconstruction itself is the already-governed M-B2-5
  estate (TestMB25PromotionProvenance), verified — not duplicated.

D3 · Cross-chain conflict surfacing remains WS-D.
  RAT-B5-4F-2 is pinned as groundwork: the chain is single-source by
  construction (each engram carries only its own event's authoritative
  values). Surface conflicts across one chain during replay interpretation
  are WS-D scope — no conflict surface was created here.

D4 · F-MB25-A placeholder posture unchanged.
  The certified craft defaults fa-perspective-000 / fa-assertion-000 remain
  disclosed, pinned (TestMB25CraftDefaultProvenanceDisclosure) and
  re-asserted under RAT-B5-4D-1. No behavioural change was made; the
  disclosed-default vs refuse-and-require question is M-B5-5's
  determination.

D5 · Provider provenance exactly-once.
  Whole-record single-occurrence scan for the provider value
  (RAT-B5-4F-4): once, inside Provenance; never in Attribution, Authority,
  Metadata or Lineage. Determinism Profile remains distinct from provider
  identity and is provenance, never a quality or promotion signal.

Acceptance question (ADDENDUM-03 §9)
------------------------------------
Can an Engram explain — Why it exists? How it was produced? What evidence
contributed? Which interpretation path existed? What governance occurred? —
without consulting external state?

The verification estate answers: YES.
  Why it exists        → the Understanding Event reference (hop 1)
  How it was produced  → perspective, lens chain, signals, candidates,
                         confidence hops (hops 2-6)
  What evidence        → evidence references, supporting artefacts, input
  contributed            provenance, source lineage (M-B5-1 estate,
                         re-verified green) and candidate lineage evidence
                         references (hop 5)
  Which interpretation → lens chain + perspective lineage (hops 2-3)
  path existed
  What governance      → four-role attribution + provider/determinism
  occurred               provenance + candidate governance linkage
                         (hops 7-8)
All from persisted records alone (PI-E5) — demonstrated by
TestMB54GoldenFullChain.

Gates
-----
  gofmt:                    edited files clean (no output)
  go vet ./internal/...:    clean
  go test -race ./internal/operator/ ./internal/behaviour/: PASS
  go test ./...:            38 packages, ALL GREEN
  registergen -verify:      PASS (empty diff — no register change)

Recommendation
--------------
PASS. All deliverables complete (M4-D1 by verification; M4-D2..D7 filed or
embedded above); the mandatory chain is reconstructable at every hop; all
golden, dark and failure paths pass; all invariants PI-E1..PI-E6 hold
simultaneously. M-B5-4 is COMPLETE · REVIEW-READY and awaits the Authority
disposition.
