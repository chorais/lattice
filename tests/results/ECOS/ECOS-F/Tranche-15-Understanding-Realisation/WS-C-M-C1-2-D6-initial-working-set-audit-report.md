ECOS-F:15 · WS-C · M-C1-2 · WS-C-M2-D6
Initial Working Set Audit Report
=============================================

Milestone: M-C1-2 Initial Working Set Formation
Workstream: WS-C Perspective Execution Realisation
Parent act:    AUTHORITY-ECOS-F-15-WS-C-COMMISSION-01
Addenda:       ADDENDUM-01 · ADDENDUM-02 · ADDENDUM-03 (M-C1-2 commission)
Deliverable:   WS-C-M2-D6 Initial Working Set Audit Report
Companion:     WS-C-M-C1-2-perspective-selection-verification.md (WS-C-M2-D5)
Status:        COMPLETE · REVIEW-READY · UNCOMMITTED

Audit scope
-----------
This report audits the M-C1-2 Initial Working Set stage (DG-10 RS-4,
internal/perspective/workingset.go + workingset_test.go, with the additive
invoke.go changes) against the boundary surfaces mandated by ADDENDUM-03
§§2-3 and the carried M-C1-1 / WS-B boundary disciplines. Every proof below
is executable evidence (a named pinned test), not an assertion.

1. Store boundary — the stage performs zero store access
--------------------------------------------------------
The working set is a condition, never a record (MC11-F4 derived-replay
posture carried). FormInitialWorkingSet takes an *Execution, an Invocation
and a declared corpus and returns a *WorkingSet; it holds no store
reference of any kind and performs no read and no write. Proof:

  - G4, I1, I5: record counts enumerated before and after formation are
    identical across the perspective, engram and understanding-event
    estates.
  - The entire happy-path and refusal estate runs against stores whose
    record counts are asserted unchanged wherever formation is exercised.
  - The WorkingSet type carries no store handle and no locator-bearing
    field; nothing it produces can be persisted without a consumer act.

Consequence: no second truth source exists. The stage cannot discover,
re-derive or widen its selection universe — IWS-2 ("all selected items must
exist in the visible corpus before selection") holds by construction.

2. Visibility boundary — no visibility expansion (DG-09)
--------------------------------------------------------
The stage consumes the caller-declared visible corpus as given; DG-09 is
consumed-never-determined. Proof:

  - The corpus is a declared parameter; there is no field, parameter or
    carriage by which the stage could widen it.
  - F1: a perspective carrying a "Visibility Expansion" directive is
    refused typed at Load — it never becomes executable, let alone
    selection-bearing.
  - The corpus reference boundary refuses locator-bearing items (INV-8-20):
    no linkage that could resolve outside the declared universe enters the
    runtime.

3. Confidence boundary — no canonical-confidence mutation (DP-P6, PC-2)
-----------------------------------------------------------------------
The M-C1-2 stage has no confidence surface of any kind. Proof:

  - The Weight/Weighting selection effects are refused typed at the
    working-set boundary, citing M-C1-3 / DP-P6 (Weight pin) — no premature
    confidence behaviour enters the runtime (MC11-F3 posture carried).
  - F2: a perspective carrying a "Confidence Weight" directive is refused
    typed at Load.
  - Canonical confidence is untouched by construction: no confidence value
    is read, written or carried on WorkingSet, WorkingSetItem or
    SelectionExplanation.

4. Knowledge boundary — no record or knowledge creation (DP-P3, IWS-1/4)
------------------------------------------------------------------------
Selection may include, exclude or prioritise corpus items; it may never
create them. Proof:

  - F3: a selection carriage declaring a "Create" effect is refused typed
    at the working-set boundary — the closed effect set {Include, Exclude,
    Prioritise} structurally admits no creation surface.
  - F4: a perspective carrying an "Assertion Creation" directive is refused
    typed at Load.
  - I5: after the full pipeline, Enumerate over the FA-ENGRAM and
    FA-UNDERSTANDING-EVENT estates returns zero records and the perspective
    estate is unchanged — engram/event provenance remains a future consumer
    concern (ADDENDUM-03 §11: provenance only, no Engram creation).
  - The selection carriage is a closed surface: undeclared keys are refused
    typed (boundary pin), so no configuration key can smuggle a creation
    directive into the carriage.

5. Governance boundary — no authority or governance override (DP-P10)
---------------------------------------------------------------------
A perspective is provenance and posture, never governance. Proof:

  - F5: a perspective whose governance rules carry an authority directive
    is refused typed at Load.
  - The stage has no governance parameter: selection decides what the
    working set contains, never what is permitted, visible or true.
  - The default posture is the only whole-corpus posture and is disclosed
    as such; an implicit whole-corpus selection rule (an undisclosed
    override) is refused typed (boundary pin).

6. Attribution completeness (DG-08 DP-ID-E / DP-ID-C)
-----------------------------------------------------
No anonymous working set can exist. Proof:

  - The shared invocation floor (invocationFloors) is enforced on RS-4
    identically to RS-3: Requested By / Executed By mandatory, provider
    designation mandatory as provenance-only carriage, knowledge-state
    replay pin mandatory (boundary pin covers each missing floor).
  - G4 / I3: attribution, provenance, replay pins and reasoning goal are
    carried unchanged from the invocation through the execution onto the
    working set and its ReplayPin.
  - The provider designation is carried as provenance only, never as
    authority (DG-08 DP-ID-C) — no authority field exists anywhere on the
    working-set surface.

7. Replay integrity (PC-3)
--------------------------
  - G3 / I2 / D5: identical inputs reproduce identical items, matrices and
    digests; the digest is a canonical SHA-256 with no timestamps and no
    ambient state; the declared corpus order is a pinned replay input.
  - D5: selection is reproduced through a genuinely fresh provider open
    over the same storage; a superseded record retains its full selection
    carriage (INV-3) while execution remains refused typed (ADR-0121 D-9).
  - No replay fabrication: the explicit-None posture forms the disclosed
    default posture and nothing else (D1); an empty corpus yields an
    explicit empty result (D3).

8. Execution-digest contract stability (M-C1-1 carry)
-----------------------------------------------------
The additive Execution.Configuration carriage is deliberately excluded from
the execution digest (the ConfigurationDigest line already pins the
configuration canonically). The full carried M-C1-1 battery — including the
G1 execution-digest determinism pin — re-runs green unchanged.

9. WS-S boundary
----------------
No authentication, identity-provider, trust-exchange, delegation or
encryption functionality exists in the implementation estate (WS-S-SCOPING-
DECLARATION-01 posture, carried from WS-B and M-C1-1). No requester-
evaluated access path exists. The stage exposes no security surface of any
kind; roles remain separate from authority (AC-B3-6-9 posture carried).

10. DM-9 alignment
------------------
The DM-9 alignment scan (tests/dm9_access_alignment_test.go, AST scan)
passes unchanged — the working-set stage introduces no access-path coupling
and no authority-bearing content emission.

Audit determination
-------------------
The M-C1-2 Initial Working Set stage is boundary-clean on every audited
surface: zero store access, no visibility expansion, no confidence
mutation, no record or knowledge creation, no governance override,
attribution complete, replay deterministic, execution-digest contract
stable, WS-S boundary preserved, DM-9 unchanged.

  M-C1-2 Initial Working Set Formation
  COMPLETE · REVIEW-READY · UNCOMMITTED

All evidence is committed-record-backed test estate (UNCOMMITTED, riding
the next preservation grant). No commit has been made.
